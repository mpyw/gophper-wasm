//go:build !arm64 && !amd64

package p90

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p89"
	"unsafe"
)

func Fn570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, j, T, U, V, W, X, aI, aJ, Y, aK, aL, aM, s, aN int32
	var aO, aP, aQ, g, Z, aa, ab, ac, aR, aS, ad, aT, aU, aV, t, aW int32
	var aX, aY, aZ, k, ae, a0, af, a1, ag, a2, ah, D, a3, ai, a4, a5 int32
	var h, u, a6, e, a7, a8, a9, aj, ba, bb, bc, ak, bd, be, bf, al int32
	var bg, am, an, bh, bi, bj, E, bk, bl, bm, v, F, p, bn, ao, bo int32
	var bp, G, H, B, bq, br, bs, I, bt, l, bu, ap, n, bv, bw, bx int32
	var by, bz, bA, bB, bC, aq, ar, bD, bE, w, x, y, bF, bG, z, J int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, as, bP, bQ, bR, C, d, bS, at int32
	var bT, au, bU, av, K, aw, L, ax, N, O, bV, bW, bX, bY, P, b int32
	var bZ, b0, b1, b2, ay, az, b3, q, A, b4, b5, r, b6, Q, b7, b8 int32
	var b9, aA, o, ca, cb, cc, cd, ce, cf, cg, R, ch, ci, cj, ck, cl int32
	var S, cm, aB, aC, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, aD int32
	var aE, cy, aF, cz, cA, cB, cC, cD, cE, aG, cF, cG, cH, cI, aH, cJ int32
	var cK, cL, cM, cN, i int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bz, bH, bJ, b7, ce, ci, cp, cr, ct, cv, cA, cH, cJ, cM
	c = 0
	f = m.G0
	j = f + -64
	m.G0 = j
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if U != 0 {
		goto o
	}
	ae = c
p:
	a0 = *(*int32)(unsafe.Add(a, _consts[0]))
	af = Fn11250(m, a0, 8829996, 14)
	a = m.M
	if af == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(a1+20)))
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	if ag != 0 {
		goto r
	}
	ah = a2
s:
	D = ah
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if a3 != 0 {
		goto u
	}
	ai = 0
v:
	C = ae
	d = ai
h:
	if C != 0 {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	at = Fn11250(m, bS, 8737755, 14)
	a = m.M
	if at == 0 {
		goto x
	}
	bT = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(bT+20)))
	bU = *(*int32)(unsafe.Add(a, _consts[1]))
	if au != 0 {
		goto y
	}
	av = bU
z:
	K = av
A:
	aw = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if aw != 0 {
		goto B
	}
	L = 0
C:
	ax = base.B2i32(d != 0)
	if d != 0 {
		N = ax
		O = L
		goto i
	}
	if aw == 0 {
		goto D
	}
	N = ax
	O = L
i:
	bV = Fn13522(m, l0, d, O)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto b
	}
	Fn14946(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = 0
	b = Fn9264(m, d, 8990680, P, P, P)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if b == 0 {
		goto E
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if b2 == 0 {
		goto F
	}
	aF = 0
	Fn9216(m, b, aF, 2, 1, 17, 8544044, aF)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = Fn9230(m, b, 3)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	i = -1
c:
	m.G0 = j - -64
	return i
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(T)+60))
	if a4 != 0 {
		C = k
		d = g
		goto h
	}
	a5 = m.G0
	h = a5 - 16
	m.G0 = h
	u = Fn14229(m, 23329300)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	e = Fn15732(m, 9039, 9040)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if e != 0 {
		goto H
	}
I:
	if g == 0 {
		goto J
	}
	if e == 0 {
		goto K
	}
	if u == 0 {
		goto L
	}
	am = 0
	an = Fn17031(m, am, am)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	if an == 0 {
		goto M
	}
	bl = Fn14237(m, u, 108, 3, g)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if 0 < bl {
		goto N
	}
	v = 0
d:
	w = 0
	x = v
	y = c
e:
	Fn16987(m, x)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn16460(m, w, 9020)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	z = 0
	J = y
j:
	bH = Fn15760(m, J)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn14230(m, u)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn17028(m, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15734(m, e)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if z != 0 {
		goto O
	}
P:
	m.G0 = h + 16
	if z == 0 {
		goto Q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Fn16460(m, bQ, 9020)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = z
	C = k
	d = g
	goto h
o:
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if V == 0 {
		g = c
		goto g
	}
	W = 8702339
	X = 8830045
	aI = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aJ = Fn27955(m, W)
	a = m.M
	Y = Fn11250(m, aI, W, aJ)
	a = m.M
	if Y == 0 {
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	aL = Fn27955(m, X)
	a = m.M
	aM = Fn11250(m, aK, X, aL)
	a = m.M
	s = aM
S:
	if s == 0 {
		g = c
		goto g
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aN != 6 {
		goto T
	}
U:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	g = aQ + 16
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if Z == 0 {
		k = c
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if aa == 0 {
		k = c
		goto f
	}
	ab = 8702339
	ac = 8737763
	aR = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	aS = Fn27955(m, ab)
	a = m.M
	ad = Fn11250(m, aR, ab, aS)
	a = m.M
	if ad == 0 {
		goto V
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ad)))
	aU = Fn27955(m, ac)
	a = m.M
	aV = Fn11250(m, aT, ac, aU)
	a = m.M
	t = aV
W:
	if t == 0 {
		k = c
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aW != 6 {
		goto X
	}
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	k = aZ + 16
f:
	if g != 0 {
		goto G
	}
	ae = k
	goto p
R:
	s = 0
	goto S
T:
	aO = Fn11640(m, s)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = c
		goto g
	}
	goto U
a:
	return 0
V:
	t = 0
	goto W
X:
	aX = Fn11640(m, t)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		k = c
		goto f
	}
	goto Y
q:
	D = 0
	goto t
r:
	ah = ag
	goto s
u:
	ai = D + 16
	goto v
H:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 9044
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 9043
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 9041
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 9042
	goto I
N:
	F = 0
	p = Fn15760(m, F)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ao = 0
	bo = Fn16151(m, u, h+12, ao, ao)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		z = F
		J = p
		goto j
	}
	G = F
	H = 0
Z:
	if G != 0 {
		l = G
		goto k
	}
	B = Fn16444(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if B != 0 {
		goto aa
	}
ab:
	if B != 0 {
		l = B
		goto k
	}
	Fn14959(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn14960(m, 8975150, 812, 8420338)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 20, 524303, I, I)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	w = I
	x = H
	y = p
	goto e
J:
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8975150, 784, 8420338)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aj = 0
	Fn14961(m, 20, 786690, aj, aj)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	v = c
	goto d
K:
	Fn14959(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn14960(m, 8975150, 788, 8420338)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ak = 0
	Fn14961(m, 20, 524303, ak, ak)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	v = c
	goto d
L:
	Fn14959(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn14960(m, 8975150, 792, 8420338)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	al = 0
	Fn14961(m, 20, 524320, al, al)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	v = c
	goto d
M:
	Fn14959(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn14960(m, 8975150, 798, 8420338)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 20, 524299, E, E)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	v = E
	goto d
ac:
	z = l
	J = p
	goto j
k:
	bu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(bu)+40))
	if ap == 0 {
		w = l
		x = H
		y = p
		goto e
	}
	n = Fn16988(m, ap)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if n == 0 {
		goto ad
	}
	bw = Fn15738(m, e, n)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw != 0 {
		goto ae
	}
	bz = Fn15736(m, e, n)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn16457(m, l, n)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		w = l
		x = n
		y = p
		goto e
	}
	aq = n
af:
	ar = 0
	bD = Fn16151(m, u, h+12, ar, ar)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		G = l
		H = aq
		goto Z
	}
	goto ac
aa:
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = 9038
	goto ab
ad:
	w = l
	x = 0
	y = p
	goto e
ae:
	Fn16987(m, n)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aq = 0
	goto af
O:
	Fn14946(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto P
Q:
	as = 0
	Fn9216(m, l1, as, 2, 1, 71, 8830011, as)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	i = -1
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = 319
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 1
	i = 0
	goto c
l:
	if aH != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = d
	Fn9216(m, b, 0, 2, 1, 70, 9264816, f+-16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = Fn9230(m, b, 3)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	i = -1
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	Fn9216(m, b, 0, 2, 1, 70, 9264816, f+-48)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn9230(m, b, 3)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	i = -1
	goto c
D:
	cC = *(*int32)(unsafe.Add(a, uint32(T)+60))
	if cC == 0 {
		goto b
	}
	cD = Fn13521(m, l0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD != 0 {
		goto b
	}
	aG = 0
	Fn9216(m, l1, aG, 2, 1, 60, 8930367, aG)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	i = -1
	goto c
w:
	N = base.B2i32(d != 0)
	O = C
	goto i
x:
	K = 0
	goto A
y:
	av = au
	goto z
B:
	L = K + 16
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	Fn11863(m, 2, 9260490, j)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	i = -1
	goto c
F:
	ay = 0
	az = Fn9244(m, b, ay, ay, f+-4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if az == 0 {
		goto ah
	}
	q = az
	A = 0
m:
	b4 = Fn27948(m, q, 9343106)
	a = m.M
	if b4 != 0 {
		goto ai
	}
aj:
	r = Fn14229(m, 23329356)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Q = q
ak:
	b7 = Fn14245(m, r, Q)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn9438(m, Q)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aA = 0
	o = Fn9244(m, b, aA, aA, f+-4)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if o == 0 {
		goto al
	}
	cb = Fn27948(m, o, 9225727)
	a = m.M
	if cb == 0 {
		goto n
	}
	cc = Fn27948(m, o, 9343135)
	a = m.M
	if cc == 0 {
		goto n
	}
	cd = Fn27948(m, o, 9350715)
	a = m.M
	if cd != 0 {
		Q = o
		goto ak
	}
n:
	ce = Fn14245(m, r, o)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn9438(m, o)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	R = Fn550(m, r)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn14230(m, r)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if R != 0 {
		goto am
	}
	S = A
an:
	Fn17028(m, R)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aB = 0
	aC = Fn9244(m, b, aB, aB, f+-4)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aC != 0 {
		q = aC
		A = S
		goto m
	}
	aH = S
	goto l
ao:
	aH = A
	goto l
ap:
	Fn9438(m, q)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aD = 0
	aE = Fn9244(m, b, aD, aD, f+-4)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if aE != 0 {
		q = aE
		goto m
	}
	goto ao
ai:
	b5 = Fn27948(m, q, 9350685)
	a = m.M
	if b5 != 0 {
		goto ap
	}
	goto aj
al:
	if A == 0 {
		goto aq
	}
	ct = Fn9230(m, b, 3)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn14230(m, r)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto b
am:
	ck = Fn16863(m, bY, R)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	S = A + base.B2i32(ck != 0)
	goto an
aq:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = d
	Fn9216(m, b, 0, 2, 1, 70, 9264816, f+-32)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = Fn9230(m, b, 3)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = Fn14230(m, r)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	i = -1
	goto c
ag:
	cJ = Fn9230(m, b, 3)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	al = Fn27947(m, l2, ak)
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
	an = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if an != 0 {
		goto q
	}
	aq = l1
r:
	F = aq
	G = 0
f:
	bS = Fn27806(m, G)
	a = m.M
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bU = Fn27806(m, bT)
	a = m.M
	if bS-bU != 0 {
		goto s
	}
	aw = 16
t:
	h = Fn9264(m, aw+l1, l2, l3|48, l4, l5)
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
	b1 = Fn9138(m, h, 1, c+12, 8)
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
	c4 = Fn9230(m, bK, 3)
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
	Fn9217(m, l0, l5, 8, 36, 9288060, 0)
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
	Z = 9214089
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
	bQ = Fn27806(m, p)
	a = m.M
	bR = Fn27806(m, ab)
	a = m.M
	if bQ != bR {
		F = o
		G = p
		goto f
	}
	goto y
s:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if ar != 0 {
		goto z
	}
	au = l1
A:
	H = au
	I = 0
h:
	bX = Fn27806(m, I)
	a = m.M
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bZ = Fn27806(m, bY)
	a = m.M
	if bX-bZ != 0 {
		goto B
	}
	av = 5
C:
	aw = av
	goto t
z:
	ad = 9157929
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
	bV = Fn27806(m, r)
	a = m.M
	bW = Fn27806(m, af)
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
	i = Fn9457(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b5 = Fn12034(m, b4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ax = Fn13307(m, b5, l2)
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
	Fn9438(m, bG)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn9217(m, bD, bH, bF, 21, 8924807, 0)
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
	ay = 8991601
	az = 8713665
	b8 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	b9 = Fn27955(m, ay)
	a = m.M
	aA = Fn11250(m, b8, ay, b9)
	a = m.M
	if aA == 0 {
		goto J
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aA)))
	cb = Fn27955(m, az)
	a = m.M
	cc = Fn11250(m, ca, az, cb)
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
	J = Fn11630(m, s, c+11)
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
	Fn13308(m, d, L, L)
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
	cs = Fn13316(m, d)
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
	Fn9217(m, x, y, 8, 2, 8713638, 0)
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
	W = Fn9228(m, 9896832, n, 0, B)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if W != 0 {
		goto G
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	c0 = Fn13306(m, cZ)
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
		aF = 8710061
	}
af:
	f = aF
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Fn9217(m, l0, l5, 8, 64, 8678322, c)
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
	aF = 8704188
	goto af
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	f = 8493834
	goto b
ad:
	f = 8894789
	goto b
ac:
	f = 8890053
	goto b
W:
	f = 8414624
	goto b
ab:
	f = 8837936
	goto b
aa:
	f = 8838188
	goto b
Y:
	f = 8868385
	goto b
V:
	f = 8757634
	goto b
U:
	f = 8493975
	goto b
T:
	f = 8459706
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
	cx = Fn13317(m, d, 5)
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
	cI = Fn13281(m, j, 5)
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
	cF = *(*int32)(unsafe.Add(a, uint32(cE*aG)+uint32(_consts[4])))
	cG = *(*int32)(unsafe.Add(a, uint32(t*aG)+uint32(_consts[4])))
	if cF == cG {
		goto l
	}
	goto am
an:
	if aH != 0 {
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 0
as:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	P = t * 12
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[7]))))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cT
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[8]))))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cU
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[9]))))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cV
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(P)+uint32(_consts[10]))))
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 1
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
func Fn2219(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, bG, w, U, x, aq, n, y, ar, z, A, as, b, j, k, B int32
	var C, V, D, W, at, E, X, au, F, Y, l, av, aw, o, G, ax int32
	var Z, H, ay, az int32
	var I, aa, ab, ac, s, q, t, J, bH, bI, aA, aB, aC, aD, aE, bJ int64
	var aF, aG, aH, aI, aJ, K, L, N, O, p, e, c, d, ad, ae, aK int64
	var aL, aM, aN, af, aO, aP, aQ, aR, aS, ag, aT, aU, aV, aW, aX, aY int64
	var ah, aZ, a0, a1, a2, a3, a4, a5, ai, a6, a7, a8, a9, ba, bb, aj int64
	var ak, bc, bd, be, bf, bg, bh, bi, al, am, bj, bk, bl, bm, an, bn int64
	var bo, bp, bq, ao, br, f, g, h, i, u, r, v, P, bK, bL, bs int64
	var bt, bu, bv, bw, bM, bx, by, bz, bA, bB, Q, R, S, T, bC, bD int64
	var bE, bF int64
	ap = 0
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bG + l2
	w = l0 + 16
	I = *(*int64)(unsafe.Add(a, uint32(w)+8))
	U = base.I32_wrap_i64(I) & 15
	aa = *(*int64)(unsafe.Add(a, uint32(w)))
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	x = (ap - l1) & 7
	if x == ap {
		b = l1
		j = l2
		p = I
		e = aa
		c = ab
		k = U
		d = ac
		goto b
	}
	if l2 < x {
		b = l1
		j = l2
		p = I
		e = aa
		c = ab
		k = U
		d = ac
		goto b
	}
	aq = x
	n = l1
	s = I
	q = aa
	t = ab
	y = U
	J = ac
g:
	switch y {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto h
	case 8, 9, 10, 11, 12, 13, 14:
		goto i
	case 15:
		goto j
	default:
		z = n
		K = s
		L = q
		N = t
		A = y
		O = J
	}
c:
	as = aq - 1
	if as != 0 {
		aq = as
		n = z
		s = K
		q = L
		t = N
		y = A
		J = O
		goto g
	}
	b = z
	j = l2 - x
	p = K
	e = L
	c = N
	k = A
	d = O
b:
	B = b + j&-16
	if 7 <= uint32(k-1) {
		goto k
	}
	if j < 16 {
		l = b
		f = p
		g = e
		h = c
		i = d
		goto a
	}
	at = k << 3
	a3 = base.I64_extend_i32_u(at)
	a4 = base.I64_extend_i32_u(64 - at)
	E = b
	a5 = e
	ai = c
	a6 = d
l:
	a7 = *(*int64)(unsafe.Add(a, uint32(E)))
	a8 = a7<<(uint(a3)%64) | int64(uint64(a5)>>(uint(a4)%64))
	a9 = -8663945395140668459
	ba = 5545529020109919103
	bb = 5
	aj = (base.I64_rotl((int64(uint64(a8*a9)>>33)|a8*-8601547726154366976)*ba^a6, int64(27))+ai)*bb + 1390208809
	ak = *(*int64)(unsafe.Add(a, uint32(E+8)))
	bc = ak<<(uint(a3)%64) | int64(uint64(a7)>>(uint(a4)%64))
	bd = 31
	be = (int64(uint64(bc*ba)>>(uint(bd)%64)) | bc*5659660229084708864) * a9
	bf = (aj+base.I64_rotl(be^ai, bd))*bb + 944331445
	X = E + 16
	if uint32(X) < uint32(B) {
		E = X
		a5 = ak
		ai = bf
		a6 = aj
		goto l
	}
	l = X
	f = be
	g = ak
	h = bf
	i = aj
a:
	av = j & 15
	if av != 0 {
		goto m
	}
	bC = f
	bD = g
	bE = h
	az = k
	bF = i
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	*(*int64)(unsafe.Add(a, uint32(w))) = bD
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_s(az) | bC&-256
	return
d:
	ar = 1
	z = n + ar
	K = aI
	L = aJ
	N = t
	A = y + ar
	O = J
	goto c
j:
	aA = -8663945395140668459
	aB = 5545529020109919103
	aC = (q*-8601547726154366976 | int64(uint64(q*aA)>>33)) * aB
	aD = 5
	aE = (base.I64_rotl(aC^J, int64(27))+t)*aD + 1390208809
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	aF = bJ<<56 | int64(uint64(s)>>8)
	aG = 31
	aH = (int64(uint64(aF*aB)>>(uint(aG)%64)) | aF*5659660229084708864) * aA
	z = n + 1
	K = aH
	L = aC
	N = (aE+base.I64_rotl(aH^t, aG))*aD + 944331445
	A = 0
	O = aE
	goto c
i:
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	aI = bI<<56 | int64(uint64(s)>>8)
	aJ = q
	goto d
h:
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	aI = s
	aJ = bH<<56 | int64(uint64(q)>>8)
	goto d
o:
	if j < 16 {
		l = b
		f = p
		g = e
		h = c
		i = d
		goto a
	}
	au = k << 3
	bg = base.I64_extend_i32_u(au + -64)
	bh = base.I64_extend_i32_u(128 - au)
	F = b
	bi = p
	al = e
	am = c
	bj = d
p:
	bk = -8663945395140668459
	bl = 5545529020109919103
	bm = 5
	an = (base.I64_rotl((al*-8601547726154366976|int64(uint64(al*bk)>>33))*bl^bj, int64(27))+am)*bm + 1390208809
	bn = *(*int64)(unsafe.Add(a, uint32(F)))
	bo = bn<<(uint(bg)%64) | int64(uint64(bi)>>(uint(bh)%64))
	bp = 31
	bq = (an+base.I64_rotl((int64(uint64(bo*bl)>>(uint(bp)%64))|bo*5659660229084708864)*bk^am, bp))*bm + 944331445
	ao = *(*int64)(unsafe.Add(a, uint32(F+8)))
	br = ao<<(uint(bg)%64) | int64(uint64(bn)>>(uint(bh)%64))
	Y = F + 16
	if uint32(Y) < uint32(B) {
		F = Y
		bi = ao
		al = br
		am = bq
		bj = an
		goto p
	}
	l = Y
	f = ao
	g = br
	h = bq
	i = an
	goto a
k:
	switch k {
	case 0:
	default:
		goto o
	case 8:
		goto q
	}
	if j < 16 {
		l = b
		f = p
		g = e
		h = c
		i = d
		goto a
	}
	D = b
	ag = c
	aT = d
r:
	aU = *(*int64)(unsafe.Add(a, uint32(D)))
	aV = -8663945395140668459
	aW = 5545529020109919103
	aX = (int64(uint64(aU*aV)>>33) | aU*-8601547726154366976) * aW
	aY = 5
	ah = (base.I64_rotl(aX^aT, int64(27))+ag)*aY + 1390208809
	aZ = *(*int64)(unsafe.Add(a, uint32(D+8)))
	a0 = 31
	a1 = (int64(uint64(aZ*aW)>>(uint(a0)%64)) | aZ*5659660229084708864) * aV
	a2 = (ah+base.I64_rotl(a1^ag, a0))*aY + 944331445
	W = D + 16
	if uint32(W) < uint32(B) {
		D = W
		ag = a2
		aT = ah
		goto r
	}
	l = W
	f = a1
	g = aX
	h = a2
	i = ah
	goto a
q:
	if j < 16 {
		l = b
		f = p
		g = e
		h = c
		i = d
		goto a
	}
	C = b
	ad = e
	ae = c
	aK = d
s:
	aL = -8663945395140668459
	aM = 5545529020109919103
	aN = 5
	af = (base.I64_rotl((ad*-8601547726154366976|int64(uint64(ad*aL)>>33))*aM^aK, int64(27))+ae)*aN + 1390208809
	aO = *(*int64)(unsafe.Add(a, uint32(C)))
	aP = 31
	aQ = (int64(uint64(aO*aM)>>(uint(aP)%64)) | aO*5659660229084708864) * aL
	aR = (af+base.I64_rotl(aQ^ae, aP))*aN + 944331445
	aS = *(*int64)(unsafe.Add(a, uint32(C+8)))
	V = C + 16
	if uint32(V) < uint32(B) {
		C = V
		ad = aS
		ae = aR
		aK = af
		goto s
	}
	l = V
	f = aQ
	g = aS
	h = aR
	i = af
	goto a
m:
	aw = av
	o = l
	u = f
	r = g
	v = h
	G = k
	P = i
t:
	switch G {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto u
	case 8, 9, 10, 11, 12, 13, 14:
		goto v
	case 15:
		goto w
	default:
		Z = o
		Q = u
		R = r
		S = v
		H = G
		T = P
	}
e:
	ay = aw - 1
	if ay != 0 {
		aw = ay
		o = Z
		u = Q
		r = R
		v = S
		G = H
		P = T
		goto t
	}
	bC = Q
	bD = R
	bE = S
	az = H
	bF = T
	goto n
f:
	ax = 1
	Z = o + ax
	Q = bA
	R = bB
	S = v
	H = G + ax
	T = P
	goto e
w:
	bs = -8663945395140668459
	bt = 5545529020109919103
	bu = (r*-8601547726154366976 | int64(uint64(r*bs)>>33)) * bt
	bv = 5
	bw = (base.I64_rotl(bu^P, int64(27))+v)*bv + 1390208809
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	bx = bM<<56 | int64(uint64(u)>>8)
	by = 31
	bz = (int64(uint64(bx*bt)>>(uint(by)%64)) | bx*5659660229084708864) * bs
	Z = o + 1
	Q = bz
	R = bu
	S = (bw+base.I64_rotl(bz^v, by))*bv + 944331445
	H = 0
	T = bw
	goto e
v:
	bL = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	bA = bL<<56 | int64(uint64(u)>>8)
	bB = r
	goto f
u:
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	bA = u
	bB = bK<<56 | int64(uint64(r)>>8)
	goto f
}
func Fn3369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, aL, b, Z, aa, B, ab, ac, g, C, ad, o, aM, ae, aN, D int32
	var af, aO, ag, E, ah, h, F, ai, p, aP, aj, aQ, ak, G, q, e int32
	var r, i, j, H, al, s, aR, am, aS, I, an, k, J, ao, t, aT int32
	var ap, aU, K, aq, ar, u, as, L, aV, at, au, av, N, aw, l, O int32
	var ax, v, aW, ay, aX, az, P, w, aY, Q, aZ, a0, aA, aB, a1, a2 int32
	var aC, a3, a4, a5, R, a6, a7, a8, aD, a9, ba, d, bb, bc, bd, aE int32
	var S, aF, x, be, y, bf, bg, bh, bi, z, T, bj, U, V, aG, W int32
	var n, X, aH, A, bk, aI, bl, Y, aJ, c, bm int32
	var bn, f int64
	_ = aV
	aK = m.G0
	m.G0 = aK - 32
	aL = m.G0
	if aL < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto e
	}
	b = l1
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch Z {
	case 0:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		z = b
		goto c
	case 13:
		goto h
	default:
	}
	switch Z - 45 {
	case 0:
		goto i
	default:
		z = b
	case 15:
		goto j
	}
c:
	T = z + 1
	if T != l2 {
		b = T
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = T
	V = bj
k:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = U - V
	if uint32(aG) < uint32(W+n) {
		goto l
	}
	Y = W
	aJ = V
m:
	if n != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = n + Y
	c = U
a:
	bm = m.G0
	m.G0 = bm + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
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
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
e:
	U = l1
	V = l1
	goto k
g:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = b - aw
	if uint32(av) < uint32(N+l) {
		goto w
	}
	az = aw
	P = N
x:
	if l != 0 {
		goto y
	}
z:
	w = l + P
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = w
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aY == 1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aE) < uint32(w+3) {
		goto B
	}
	y = w
C:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(bf)
	bg = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y + 3
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bh, b, 45)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	z = b
	goto c
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = b + 1
	if uint32(l2) <= uint32(i) {
		goto D
	}
	k = i - r
	if uint32(q) < uint32(e+k) {
		goto E
	}
	K = e
	aq = r
F:
	if k != 0 {
		goto G
	}
H:
	ar = K + k
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ar
	u = 10
	*(*uint8)(unsafe.Add(a, uint32(ar-1))) = uint8(u)
	as = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = as
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aV = base.B2i32(L == u)
	if L == u {
		goto I
	}
	at = i
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = at
	if L == u {
		goto K
	}
	au = b
L:
	z = au
	goto c
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = b - 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = b - ah
	if uint32(ag) < uint32(E+h) {
		goto M
	}
	ak = ah
	G = E
N:
	if h != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2520
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h + G
	c = b + 1
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ab = b + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	g = ab - ac
	if uint32(aa) < uint32(B+g) {
		goto Q
	}
	D = B
	af = ac
R:
	if g != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2519
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g + D
	c = ab
	goto a
Q:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ad = g + aa - C + 4096
	o = Fn3530(m, C, ad)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o
	if o == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o + ad
	ae = o + (B - C)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ae
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	D = ae
	af = aN
	goto R
b:
	return 0
S:
	base.MemoryCopy(m, D, af, g)
	goto T
M:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = h + ag - F + 4096
	p = Fn3530(m, F, ai)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	if p == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p + ai
	aj = p + (E - F)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aj
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ak = aQ
	G = aj
	goto N
O:
	base.MemoryCopy(m, G, ak, h)
	goto P
D:
	j = b - r
	if uint32(q) < uint32(e+j) {
		goto U
	}
	I = e
	an = r
V:
	if j != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2517
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j + I
	c = i
	goto a
U:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	al = j + q - H + 4096
	s = Fn3530(m, H, al)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + al
	am = s + (e - H)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = am
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	I = am
	an = aS
	goto V
W:
	base.MemoryCopy(m, I, an, j)
	goto X
E:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ao = k + q - J + 4096
	t = Fn3530(m, J, ao)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + ao
	ap = t + (e - J)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = ap
	aq = aU
	goto F
G:
	base.MemoryCopy(m, K, aq, k)
	goto H
I:
	at = as
	goto J
K:
	au = i
	goto L
w:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ax = l + av - O + 4096
	v = Fn3530(m, O, ax)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + ax
	ay = v + (N - O)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ay
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	az = aX
	P = ay
	goto x
y:
	base.MemoryCopy(m, P, az, l)
	goto z
A:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aZ == 0 {
		goto Y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aA
	aB = aA
Z:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, a1, aB, 13)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bn = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = bn
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a3&16 == 0 {
		goto aa
	}
	R = aC
ab:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+44)))
	if a6&1 != 0 {
		goto ac
	}
	aD = R
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l0, aD, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto ae
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bd
	c = l2
	goto a
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aB = a0
	goto Z
aa:
	Fn3365(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = a5
	goto ab
ac:
	Fn3366(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aD = a8
	goto ad
ae:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bc == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto a
	}
	c = l2
	goto a
B:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aF = aE - S + 4099
	x = Fn3530(m, S, aF)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aF + x
	y = x + (w - S)
	goto C
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aH = n + aG - X + 4096
	A = Fn3530(m, X, aH)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = A
	if A == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aH + A
	aI = A + (W - X)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aI
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Y = aI
	aJ = bl
	goto m
n:
	base.MemoryCopy(m, Y, aJ, n)
	goto o
}
func Fn3414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, aM, b, aa, ab, C, ac, ad, h, D, ae, p, aN, af, aO, E int32
	var ag, ah, F, ai, aj, i, G, ak, q, aP, al, aQ, am, H, aR, r int32
	var e, s, j, k, I, an, t, aS, ao, aT, J, ap, l, K, aq, u int32
	var aU, ar, aV, L, as, at, v, au, N, aW, av, aw, ax, O, ay, n int32
	var P, az, w, aX, aA, aY, Q, aB, x, aZ, a0, a1, a2, f, aC, aD int32
	var a3, a4, a5, a6, R, a7, a8, a9, aE, ba, bb, S, bc, bd, d, be int32
	var aF, T, aG, y, bf, z, bg, bh, bi, bj, A, U, bk, V, W, aH int32
	var X, o, Y, aI, B, bl, aJ, bm, Z, aK, c, bn int32
	var g int64
	_ = aW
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
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	V = U
	W = bk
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
	bn = m.G0
	m.G0 = bn + 32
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
	Q = O
	aB = ay
y:
	if n != 0 {
		goto z
	}
A:
	x = n + Q
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aZ == 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aF) < uint32(x+3) {
		goto C
	}
	z = x
D:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(bg)
	bh = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bh)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z + 3
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bi, b, 45)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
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
	aW = base.B2i32(N == v)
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
	am = aj
	H = F
O:
	if i != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + H
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2561
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = b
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2565
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h + E
	c = ac
	goto a
R:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = h + ab - D + 4096
	p = Fn3530(m, D, ae)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	if p == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ae + p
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
	q = Fn3530(m, G, ak)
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
	am = aQ
	H = al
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
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2562
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k + J
	c = j
	goto a
V:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = k + r - I + 4096
	t = Fn3530(m, I, an)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + an
	ao = t + (e - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = ao
	ap = aT
	goto W
X:
	base.MemoryCopy(m, J, ap, k)
	goto Y
F:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aq = l + r - K + 4096
	u = Fn3530(m, K, aq)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + aq
	ar = u + (e - K)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ar
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	L = ar
	as = aV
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
	w = Fn3530(m, P, az)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = az + w
	aA = w + (O - P)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aA
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Q = aA
	aB = aY
	goto y
z:
	base.MemoryCopy(m, Q, aB, n)
	goto A
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, a0, a1, 15)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 2
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aD
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a3
	if aC == aD {
		d = f
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a4&16 == 0 {
		goto Z
	}
	R = f
aa:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+44)))
	if a7&1 != 0 {
		goto ab
	}
	aE = R
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = S
	if S != 0 {
		d = S
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bd != 0 {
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
	be = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = be
	c = l2
	goto a
Z:
	Fn3365(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = a6
	goto aa
ab:
	Fn3366(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = a9
	goto ac
ad:
	c = l2
	goto a
C:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = aF - T + 4099
	y = Fn3530(m, T, aG)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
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
	B = Fn3530(m, Y, aI)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = B
	if B == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aI + B
	aJ = B + (X - Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aJ
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = aJ
	aK = bm
	goto n
o:
	base.MemoryCopy(m, Z, aK, o)
	goto p
}
func Fn3419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(bf)
	bg = int32(*(*uint16)(unsafe.Add(a, _consts[12])))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(bg)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = z + 3
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, bh, b, 45)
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
	p = Fn3530(m, D, ae)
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
	q = Fn3530(m, G, ak)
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
	t = Fn3530(m, I, an)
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
	u = Fn3530(m, K, aq)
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
	w = Fn3530(m, P, az)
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
	Fn3114(m, aZ, a0, 15)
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
	Fn3365(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = a5
	goto aa
ab:
	Fn3366(m, l0)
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
	y = Fn3530(m, T, aG)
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
	B = Fn3530(m, Y, aI)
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
func Fn4213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, Q, q, R, i, b, S, r, s, T, j, t, u, U, k, v int32
	var V, W, w, x, X, y, Y, g, Z, l, aa, ab, z, ac, ad, A int32
	var n, B, ae, af, ag, ah, ai, aj, o, C, ak, p, D, E, F, al int32
	var G, H, am, I, an, e, h, ao, J, ap, K, aq, f, ar, as, L int32
	var at, c, au, av, N, aw, ax, ay, az, aA, aB, O, d int32
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if P != 2 {
		goto i
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ah&128 == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[13]))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+264)))
	if aj != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	if o == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if C <= 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	p = ak
	D = C
j:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(l0) < uint32(F) {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(F+al) <= uint32(l0) {
		goto e
	}
	H = 1
k:
	if H == 0 {
		goto c
	}
	Fn4231(m, l0, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return l0
b:
	return d
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if Q&2 == 0 {
		goto l
	}
	q = Fn11325(m, 25543944, base.I32_rotl(l0, int32(29)))
	a = m.M
	if q == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	i = R
n:
	if i != 0 {
		d = i
		goto b
	}
	b = Fn4226(m, l0, 92)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		goto f
	}
	s = Fn11325(m, 25543944, base.I32_rotl(r, int32(29)))
	a = m.M
	if s == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	j = T
p:
	if j != 0 {
		goto q
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t == 0 {
		goto g
	}
	u = Fn11325(m, 25543944, base.I32_rotl(t, int32(29)))
	a = m.M
	if u == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	k = U
t:
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto f
	}
	if v != l1 {
		d = b
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if V&16 != 0 {
		d = b
		goto b
	}
f:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if W&4 != 0 {
		goto u
	}
	af = Fn11877(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	return b
l:
	return l0
m:
	i = 0
	goto n
a:
	return 0
o:
	j = 0
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	goto r
s:
	k = 0
	goto t
u:
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	if uint32(w) < uint32(x) {
		goto v
	}
	y = x + 4096
	*(*int32)(unsafe.Add(a, _consts[16])) = y
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	g = Fn9436(m, (Y+y)<<2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	if l != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, _consts[18])) = g
	ac = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[19])) = g + ac<<2 - 1
	ad = *(*int32)(unsafe.Add(a, _consts[15]))
	A = g
	n = ad
y:
	B = A + n&4095<<2
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = n + 1
	ae = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B - ae
	return b
v:
	X = *(*int32)(unsafe.Add(a, _consts[18]))
	A = X
	n = w
	goto y
w:
	aa = *(*int32)(unsafe.Add(a, _consts[16]))
	ab = *(*int32)(unsafe.Add(a, _consts[20]))
	z = (aa+ab)<<2 - 16384
	if z != 0 {
		goto z
	}
A:
	Fn27978(m, l)
	a = m.M
	goto x
z:
	base.MemoryCopy(m, g+16384, l, z)
	goto A
c:
	I = Fn11325(m, 25543944, base.I32_rotl(l0, int32(29)))
	a = m.M
	if I == 0 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	e = an
C:
	if e != 0 {
		goto D
	}
	c = Fn4226(m, l0, 156)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn4217(m, c, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if N&128 == 0 {
		d = c
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw | 128
	if N&8 != 0 {
		goto E
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = O
	d = c
	goto b
d:
	H = 0
	goto k
e:
	G = D - 1
	if G != 0 {
		p = p + 4
		D = G
		goto j
	}
	goto d
B:
	e = 0
	goto C
D:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if h == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	J = ao - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto h
	}
	Fn9438(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
h:
	K = Fn11325(m, 25543944, base.I32_rotl(e+8, int32(29)))
	a = m.M
	if K == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	f = aq
G:
	if f == 0 {
		d = e
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ar&64 != 0 {
		d = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	L = as - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		d = e
		goto b
	}
	Fn9438(m, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return e
F:
	f = 0
	goto G
E:
	ax = Fn11877(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ax
	az = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if az == 0 {
		d = c
		goto b
	}
	aA = Fn11877(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aA
	return c
}
func Fn4493(m *base.Module, l0 int32) int32 {
	a := m.M
	var aW, c, b, d, R, aX, aY, aZ, a0, a1, S, a2, a3, w, a4, a5 int32
	var x, a6, a7, T, a8, a9, ba, U, bb, V, W, bc, bd, be, bf, bg int32
	var bh, bi, bj, X, bk, y, Y, bl, bm, Z, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, aa, z, ab, k, bx, A, by, ac, bz, ad, bA, bB int32
	var ae, bC, af, bD, B, bE, bF, C, ag, bG, ah, ai, bH, bI, bJ, bK int32
	var aj, D, ak, l, bL, h, bM, bN, bO, al, bP, bQ, bR, n, am, bS int32
	var bT, an, o, bU, ao, bV, bW, bX, bY, bZ, b0, b1, ap, b2, b3, b4 int32
	var b5, b6, b7, b8, aq, ar, b9, ca, cb, cc, cd, ce, p, as, at, cf int32
	var cg, au, ch, ci, cj, ck, cl, cm, av, cn, co, cp, cq, cr, f, cs int32
	var ct, q, cu, cv, cw, e, E, cx, aw, cy, cz, cA, cB, cC, ax, cD int32
	var cE, cF, cG, cH, cI, ay, cJ, F, cK, i, az, r, cL, aA, aB, s int32
	var cM, G, cN, aC, cO, H, cP, cQ, cR, I, cS, cT, t, j, J, aD int32
	var aE, aF, cU, aG, aH, aI, aJ, aK, K, aL, aM, aN, aO, cV, aP, L int32
	var aQ, cW, cX, cY, cZ, aR, N, aS, c0, c1, c2, c3, c4, c5, u, O int32
	var c6, P, Q, c7, v, aT, c8, aU, c9, da, aV, g int32
	_, _ = bc, bo
	aW = m.G0
	c = aW - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+56))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if a1 != 1 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if S == 0 {
		goto f
	}
	Fn4492(m, S, 2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
f:
	Fn4492(m, b, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ac != 0 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if bS&12 == 4 {
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aq = b8 + 16
	ar = 1
	if am&ar != 0 {
		goto s
	}
	cb = Fn27097(m, n, aq)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	f = ar
d:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = b
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if cs == 0 {
		goto t
	}
	if f == 0 {
		goto u
	}
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(cw)
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < E {
		goto v
	}
	if e == 0 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+260))
	if cC != 1 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+320))
	if ax == 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1 < uint32(cD) {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+680))
	if cE != 0 {
		goto b
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+684)))
	if cF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = 1
	cG = 257
	*(*uint16)(unsafe.Add(a, uint32(e)+280)) = uint16(cG)
b:
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ay = Fn27096(m, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	F = ay
w:
	if F == 0 {
		goto x
	}
	cK = *(*int32)(unsafe.Add(a, uint32(F)+28))
	i = cK
y:
	if int32(1)<<(uint(i)%32)&4614 != 0 {
		goto z
	}
	az = 0
A:
	if az == 0 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aC == 0 {
		goto C
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	H = cO
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = H
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cP == 0 {
		goto E
	}
F:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == 1 {
		goto G
	}
	if I == 0 {
		goto H
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	aR = cZ
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aR
J:
	N = 1
	if aZ == 0 {
		g = N
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+56))
	c2 = m.T0[c1].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 != 0 {
		g = N
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	u = *(*int32)(unsafe.Add(a, uint32(c5)+36))
	if u == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if O == 0 {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	P = c6 << 1 & 8
	Q = 24
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	v = c7 + ((Q-P)*O + P) - Q
	aT = O
K:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	if c8 == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if c9 < 0 {
		goto h
	}
	Fn11499(m, aU)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
h:
	aV = aT - 1
	if aV != 0 {
		v = v + (P - Q)
		aT = aV
		goto K
	}
g:
	g = N
e:
	m.G0 = c + 32
	return g
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if a4 == 1 {
		goto L
	}
	U = w
M:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	V = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bb + V
	W = 0
	bc = Fn11843(m, c+28, W, 8569122, c+V)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = Fn27097(m, be, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	bi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn9438(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X == 0 {
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(X)+28))
	y = bk
O:
	Y = 1
	if uint32(y-Y) <= uint32(Y) {
		goto P
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = 0
	if aa == z {
		A = z
		goto i
	}
	ab = aa + 132
Q:
	k = *(*int32)(unsafe.Add(a, uint32(ab)))
	if k == 0 {
		A = z
		goto i
	}
	bx = int32(*(*int8)(unsafe.Add(a, uint32(k)+4)))
	if 67 != bx {
		ab = k
		goto Q
	}
	A = k + 5
i:
	Fn4465(m, bw, l0, y, A, 0, 8975566, 316)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	g = W
	goto e
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	x = Fn27105(m, a5, w)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if x == 0 {
		goto R
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	T = a7
S:
	if T == 1 {
		goto T
	}
U:
	Fn27076(m, x)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = ba
	goto M
R:
	T = 7
	goto S
T:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(a8)
	goto U
N:
	y = 7
	goto O
P:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27076(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(Z)
	bn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	bo = Fn11843(m, c+28, 0, 8569225, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bs = Fn27097(m, bq, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn9438(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	f = Z
	goto d
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if cf == 1 {
		goto V
	}
	if p != 0 {
		goto W
	}
	av = 0
X:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	co = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cq = Fn27102(m, at, as, av, cn, co, cp)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cq
	f = 1
	goto d
k:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4465(m, cd, l0, C, h, 0, 8975566, 372)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	g = 0
	goto e
q:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bz != 0 {
		goto j
	}
	ad = ac
Y:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae != 0 {
		goto Z
	}
	af = 0
aa:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = Fn27101(m, bA, ad, bB+16, af, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	if B == 0 {
		goto ab
	}
	bF = *(*int32)(unsafe.Add(a, uint32(B)+28))
	C = bF
ac:
	ag = 1
	if uint32(C-ag) <= uint32(ag) {
		goto ad
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = 0
	if aj == D {
		h = D
		goto l
	}
	ak = aj + 132
ae:
	l = *(*int32)(unsafe.Add(a, uint32(ak)))
	if l == 0 {
		h = D
		goto l
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(l)+4)))
	if 67 != bL {
		ak = l
		goto ae
	}
	h = l + 5
l:
	if h == 0 {
		goto k
	}
	bM = Fn27948(m, h, 9176349)
	a = m.M
	if bM != 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = Fn27104(m, bN, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if al != 0 {
		goto af
	}
ag:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = bR
	goto Y
Z:
	bC = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	af = bC
	goto aa
ab:
	C = 7
	goto ac
ad:
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(bG)
	ah = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ah != 0 {
		goto ah
	}
ai:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27076(m, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto j
ah:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bH = Fn27955(m, ai)
	a = m.M
	Fn11298(m, ah, ai, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto ai
af:
	Fn27076(m, al)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ag
r:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = bT + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am&1 != 0 {
		goto aj
	}
	if o != 0 {
		goto ak
	}
	ap = 0
al:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b6 = Fn27100(m, n, an, ap, b2, b3, b4, b5)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	f = 1
	goto d
aj:
	if o != 0 {
		goto am
	}
	ao = 0
an:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bZ = Fn27088(m, n, an, ao, bV, bW, bX, bY)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	f = bZ
	goto d
am:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+24))
	ao = bU
	goto an
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	ap = b1
	goto al
s:
	b9 = Fn27083(m, n, aq)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	f = b9
	goto d
V:
	if p != 0 {
		goto ao
	}
	au = 0
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ck = Fn27092(m, at, as, au, ch, ci, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	f = ck
	goto d
ao:
	cg = *(*int32)(unsafe.Add(a, uint32(p)+24))
	au = cg
	goto ap
W:
	cm = *(*int32)(unsafe.Add(a, uint32(p)+24))
	av = cm
	goto X
t:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = ct
	goto w
u:
	q = 0
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4465(m, cu, l0, q, q, q, 8975566, 429)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	g = q
	goto e
v:
	if e == 0 {
		goto c
	}
	if E <= 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(e)+260))
	if cx != 1 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+320))
	if aw == 0 {
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1 < uint32(cy) {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)+680))
	if cz != 0 {
		goto c
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+684)))
	if cA != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+284)) = E
	cB = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+280)) = uint16(cB)
c:
	goto b
x:
	i = 7
	goto y
z:
	az = base.B2i32(uint32(i) <= 12)
	goto A
B:
	r = 0
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aA == r {
		G = r
		goto m
	}
	aB = aA + 132
aq:
	s = *(*int32)(unsafe.Add(a, uint32(aB)))
	if s == 0 {
		G = r
		goto m
	}
	cM = int32(*(*int8)(unsafe.Add(a, uint32(s)+4)))
	if 67 != cM {
		aB = s
		goto aq
	}
	G = s + 5
m:
	Fn4465(m, cL, l0, i, G, 0, 8975566, 452)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	g = r
	goto e
C:
	H = 0
	goto D
E:
	cQ = Fn9493(m, H, 4)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cQ
	goto F
G:
	cS = Fn27120(m, I)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	t = cS
n:
	j = t + 1
	J = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	aD = J & 255
	if aD == 32 {
		t = j
		goto n
	}
	if 4294967290 < uint32(J-14) {
		t = j
		goto n
	}
	aE = 1
	switch aD - 43 {
	case 0:
		aF = aE
		goto o
	default:
	case 2:
		goto ar
	}
	aG = j - 1
	aH = J
	aI = aE
as:
	aJ = 0
	aK = aH - 48
	if uint32(aK) <= 9 {
		goto at
	}
	L = aJ
au:
	if aI != 0 {
		goto av
	}
	aQ = L
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aQ
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cX = Fn27119(m, cW)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cX
	goto J
o:
	cU = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	aG = j
	aH = cU
	aI = aF
	goto as
ar:
	aF = 0
	goto o
at:
	K = aG + 1
	aL = aK
	aM = aJ
ax:
	aN = 10
	aO = aM*aN - aL
	cV = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	aP = cV - 48
	if uint32(aP) < uint32(aN) {
		K = K + 1
		aL = aP
		aM = aO
		goto ax
	}
	L = aO
	goto au
av:
	aQ = 0 - L
	goto aw
H:
	aR = 0
	goto I
}
func Fn4848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, W, X, b, Y, Z, c, aa, ab, d, ac, ad, e, ae, af, f int32
	var ag, ah, g, ai, aj, h, ak, al, i, am, an, j, ao, ap, k, aq int32
	var ar, l, as, at, n, au, av, o, aw, ax, p, ay, az, q, aA, aB int32
	var r, aC, aD, s, aE, aF, t, aG, aH, u, aI, aJ, v, aK, aL, w int32
	var aM, aN, x, aO, aP, y, aQ, aR, z, aS, aT, A, aU, aV, B, aW int32
	var aX, C, aY, aZ, D, a0, a1, E, a2, a3, F, a4, a5, G, a6, a7 int32
	var H, a8, a9, I, ba, bb, J, bc, bd, K, be, bf, L, bg, bh, N int32
	var bi, bj, O, bk, bl, P, bm, bn, Q, bo, bp, R, bq, br, S, bs int32
	var bt, T, bu, bv, U, bw, bx, by, bz, bA, bB int32
	Fn9256(m, 8620901)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[21]))
	if W == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[22]))
	b = Fn11250(m, X, 8684660, 5)
	a = m.M
	if b == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(Y)+56)) = Z
b:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = c
	aa = *(*int32)(unsafe.Add(a, _consts[23]))
	if aa == c {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[22]))
	d = Fn11250(m, ab, 8502737, 17)
	a = m.M
	if d == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = ad
c:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = e
	ae = *(*int32)(unsafe.Add(a, _consts[24]))
	if ae == e {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[22]))
	f = Fn11250(m, af, 8830176, 7)
	a = m.M
	if f == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = ah
d:
	g = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = g
	ai = *(*int32)(unsafe.Add(a, _consts[25]))
	if ai == g {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[22]))
	h = Fn11250(m, aj, 8721372, 7)
	a = m.M
	if h == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	al = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(ak)+56)) = al
e:
	i = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = i
	am = *(*int32)(unsafe.Add(a, _consts[26]))
	if am == i {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, _consts[22]))
	j = Fn11250(m, an, 8594091, 6)
	a = m.M
	if j == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = ap
f:
	k = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = k
	aq = *(*int32)(unsafe.Add(a, _consts[27]))
	if aq == k {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, _consts[22]))
	l = Fn11250(m, ar, 8593936, 7)
	a = m.M
	if l == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(as)+56)) = at
g:
	n = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = n
	au = *(*int32)(unsafe.Add(a, _consts[28]))
	if au == n {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, _consts[22]))
	o = Fn11250(m, av, 8499723, 11)
	a = m.M
	if o == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(aw)+56)) = ax
h:
	p = 0
	*(*int32)(unsafe.Add(a, _consts[28])) = p
	ay = *(*int32)(unsafe.Add(a, _consts[29]))
	if ay == p {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, _consts[22]))
	q = Fn11250(m, az, 8528225, 9)
	a = m.M
	if q == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(aA)+56)) = aB
i:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = r
	aC = *(*int32)(unsafe.Add(a, _consts[30]))
	if aC == r {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, _consts[22]))
	s = Fn11250(m, aD, 8850659, 9)
	a = m.M
	if s == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	aF = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(aE)+56)) = aF
j:
	t = 0
	*(*int32)(unsafe.Add(a, _consts[30])) = t
	aG = *(*int32)(unsafe.Add(a, _consts[31]))
	if aG == t {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	u = Fn11250(m, aH, 8772213, 8)
	a = m.M
	if u == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	aJ = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(aI)+56)) = aJ
k:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = v
	aK = *(*int32)(unsafe.Add(a, _consts[32]))
	if aK == v {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, _consts[22]))
	w = Fn11250(m, aL, 8602687, 9)
	a = m.M
	if w == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	aN = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(aM)+56)) = aN
l:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[32])) = x
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	if aO == x {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, _consts[22]))
	y = Fn11250(m, aP, 8624039, 9)
	a = m.M
	if y == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	aR = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+56)) = aR
m:
	z = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = z
	aS = *(*int32)(unsafe.Add(a, _consts[34]))
	if aS == z {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, _consts[22]))
	A = Fn11250(m, aT, 8819545, 9)
	a = m.M
	if A == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	aV = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(aU)+56)) = aV
n:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = B
	aW = *(*int32)(unsafe.Add(a, _consts[35]))
	if aW == B {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, _consts[22]))
	C = Fn11250(m, aX, 8819282, 9)
	a = m.M
	if C == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	aZ = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(aY)+56)) = aZ
o:
	D = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = D
	a0 = *(*int32)(unsafe.Add(a, _consts[36]))
	if a0 == D {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[22]))
	E = Fn11250(m, a1, 8819535, 9)
	a = m.M
	if E == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	a3 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(a2)+56)) = a3
p:
	F = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = F
	a4 = *(*int32)(unsafe.Add(a, _consts[37]))
	if a4 == F {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[22]))
	G = Fn11250(m, a5, 8807479, 8)
	a = m.M
	if G == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	a7 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(a6)+56)) = a7
q:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = H
	a8 = *(*int32)(unsafe.Add(a, _consts[38]))
	if a8 == H {
		goto r
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[22]))
	I = Fn11250(m, a9, 8836268, 11)
	a = m.M
	if I == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	bb = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(ba)+56)) = bb
r:
	J = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = J
	bc = *(*int32)(unsafe.Add(a, _consts[39]))
	if bc == J {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, _consts[22]))
	K = Fn11250(m, bd, 8840634, 11)
	a = m.M
	if K == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	bf = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(be)+56)) = bf
s:
	L = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = L
	bg = *(*int32)(unsafe.Add(a, _consts[40]))
	if bg == L {
		goto t
	}
	bh = *(*int32)(unsafe.Add(a, _consts[22]))
	N = Fn11250(m, bh, 8836126, 13)
	a = m.M
	if N == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	bj = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(bi)+56)) = bj
t:
	O = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = O
	bk = *(*int32)(unsafe.Add(a, _consts[41]))
	if bk == O {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, _consts[22]))
	P = Fn11250(m, bl, 8493640, 5)
	a = m.M
	if P == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	bn = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(bm)+56)) = bn
u:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = Q
	bo = *(*int32)(unsafe.Add(a, _consts[42]))
	if bo == Q {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, _consts[22]))
	R = Fn11250(m, bp, 8493691, 4)
	a = m.M
	if R == 0 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	br = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(bq)+56)) = br
v:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = S
	bs = *(*int32)(unsafe.Add(a, _consts[43]))
	if bs == S {
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	T = Fn11250(m, bt, 8829951, 8)
	a = m.M
	if T == 0 {
		goto w
	}
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	bv = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(bu)+56)) = bv
w:
	U = 0
	*(*uint8)(unsafe.Add(a, _consts[44])) = uint8(U)
	*(*int32)(unsafe.Add(a, _consts[43])) = U
	bw = *(*int32)(unsafe.Add(a, _consts[45]))
	if bw == 3685 {
		goto y
	}
z:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if by == 1 {
		goto A
	}
x:
	Fn11406(m, l1, l0)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		return 0
	}
a:
	return 0
y:
	bx = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bx
	goto z
A:
	Fn11312(m, 25545656)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn11312(m, 25545612)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn5626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = Fn9626(m, ab, o, o, o, o, o)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	p = Fn9485(m, l2&-8+24)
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
	aX = Fn10029(m, ae, ab, c+16, 1, c)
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
	Fn11795(m, a4)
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
	Fn11795(m, a8)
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
	by = Fn9626(m, ax, e, e, e, e, e)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 1
	t = Fn9485(m, l2&-8+24)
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
	bC = Fn10029(m, aA, ax, d+16, 1, d)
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
	Fn11795(m, bI)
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
	Fn11795(m, bM)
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
	Fn9438(m, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	j = e
	goto b
m:
	U = 123
	V = Fn27947(m, l1, U)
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
	k = Fn9485(m, l2&-8+24)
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
	n = Fn9485(m, l&-8+24)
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
	Y = Fn27947(m, W, X)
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
	Fn8924(m, ac, 1, 8651852, ac)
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
	Fn9438(m, b)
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
	g = Fn2297(m, aj)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+40))
	w = Fn9485(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)+32))
	F = Fn9485(m, be)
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
	Fn9438(m, F)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn9438(m, w)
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
	br = *(*int32)(unsafe.Add(a, uint32((bq^I)&ap<<(uint(J)%32))+uint32(_consts[48])))
	aq = 8
	ar = br ^ int32(uint32(I)>>(uint(aq)%32))
	bs = *(*int32)(unsafe.Add(a, uint32((bp^ar)&ap<<(uint(J)%32))+uint32(_consts[48])))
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
	bu = *(*int32)(unsafe.Add(a, uint32((bt^L)&255<<2)+uint32(_consts[48])))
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
	Fn8924(m, ay, 1, 8651816, ay)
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
	Fn27978(m, b)
	a = m.M
	j = e
	goto b
K:
	Fn27978(m, b)
	a = m.M
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	goto M
}
func Fn6076(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ac = Fn9542(m, I, ab)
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
	Fn9525(m, ae, af, 0, ag, ad)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	return
g:
	Fn9533(m, 2, 8491194, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
e:
	bN = *(*int32)(unsafe.Add(a, _consts[49]))
	Fn9536(m, bN, 1, 8826468, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	P = q - 32
	v = Fn11699(m, O, c)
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
	bk = *(*int32)(unsafe.Add(a, _consts[50]))
	if p != bk {
		goto c
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(v)))
	if bQ != 7308057374787985247 {
		goto c
	}
	av = Fn9816(m, l)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if av == 0 {
		goto c
	}
	Fn11796(m, P)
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
	Fn9438(m, v)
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
	bg = *(*int32)(unsafe.Add(a, _consts[51]))
	if at != 0 {
		goto B
	}
	au = bg
C:
	bh = Fn9569(m, l1, au)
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
	L = Fn10037(m, b)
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
	Fn9438(m, b)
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
	n = Fn27941(m, u, 58, ai-1-u)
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
	o = Fn9485(m, j&-8+24)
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
	X = Fn9542(m, D, W)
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
	Fn9525(m, E, G, 0, H, F)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
M:
	Fn11863(m, 8192, 8947119, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn9524(m, R, 2)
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
	U = Fn9542(m, s, T)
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
	Fn9524(m, Z, Z)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[52]))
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
	Fn9438(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	a9 = *(*int32)(unsafe.Add(a, _consts[49]))
	ba = Fn10001(m, a9, 0, 8440587, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto S
T:
	Fn27978(m, b)
	a = m.M
	goto b
E:
	Fn27978(m, b)
	a = m.M
	goto f
B:
	au = at
	goto C
c:
	aw = Fn11250(m, p+44, v, c)
	a = m.M
	if aw == 0 {
		goto U
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aw)))
	Fn11796(m, P)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	w = bw
	aB = 0
	goto t
U:
	Fn9438(m, v)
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
	bs = *(*int32)(unsafe.Add(a, _consts[49]))
	bt = Fn10001(m, bs, aA, 8440494, d+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if uint32(Q) < 32769 {
		goto b
	}
	Fn9438(m, g)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
V:
	bp = Fn9485(m, Q)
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
	Fn11796(m, bE+32)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11796(m, bG+48)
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
	Fn9438(m, y)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
o:
	Fn11569(m, x)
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
func Fn6554(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, f, c, at, au, av, aw, ax, D, K, L, N, ay, k, O, az int32
	var aA, v, aB, aC, q, r, aD, P, aE, aF, Q, aG, aH, aI, d, aJ int32
	var aK, aL, R, aM, aN, aO, aP, aQ, E, i, aR, S, e, T, aS, aT int32
	var U, aU, b, w, l, aV, aW, V, aX, s, o, aY, x, aZ, a0, a1 int32
	var W, a2, a3, X, a4, a5, a6, F, a7, a8, a9, ba, bb, h, bc, bd int32
	var t, p, be, y, bf, bg, bh, Y, z, bi, bj, bk, Z, bl, bm, bn int32
	var aa, bo, bp, bq, ab, br, bs, bt, ac, bu, bv, bw, ad, bx, by, bz int32
	var ae, bA, bB, bC, af, bD, bE, bF, ag, G, u, bG, ah, ai, bH, A int32
	var aj, ak, bI, al, am, bJ, an, ao, ap, bK, g, H, B, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, aq, bX, ar, bY, bZ, b0, b1 int32
	var b2, as, b3 int32
	var n, I, j, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, J int64
	_ = b1
	C = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(f+-44))) = f + -28
	*(*int32)(unsafe.Add(a, uint32(f+-48))) = f + -32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + -8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f + -36
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + -12
	*(*int32)(unsafe.Add(a, uint32(c))) = f + -4
	au = Fn9560(m, at, 8702225, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == -1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if K == 10 {
		goto d
	}
	k = D
	O = K
e:
	if O&255 != 6 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aB != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(v)+12))
	r = Fn9485(m, q&-8+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	P = r + 16
	if q != 0 {
		goto i
	}
j:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(q+P))) = uint8(aE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aF != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 262
	aH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	d = aI
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ != 52 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 4294967255 <= uint32(R) {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 256 <= uint32(aO) {
		goto p
	}
	E = R + 17
	i = Fn9485(m, E&-8+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	S = 16
	e = d + S
	T = i + S
	aS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	n = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(c)+32)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	aU = m.G0
	b = aU - 384
	m.G0 = b
	w = f + -24
	if w != 0 {
		goto q
	}
r:
	if uint64(n) < 4294967279 {
		goto s
	}
	Fn27482(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c - -64
	return
a:
	return
c:
	aw = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6476(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
d:
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	N = L + 8
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = N
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	k = N
	O = ay
	goto e
f:
	az = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn9536(m, az, 1, 8789120, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
g:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(aC) < 2 {
		d = v
		goto m
	}
	goto h
i:
	base.MemoryCopy(m, P, v+16, q)
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aG - 1
	goto l
n:
	aK = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn9536(m, aK, 1, 8735886, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
o:
	aM = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn9536(m, aM, 2, 8746140, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
p:
	aP = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn9536(m, aP, 4, 9175439, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
t:
	J = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(uint64(J) <= uint64(base.I64_extend_i32_u(E)))&base.B2i32(18446744069414584345 < uint64(J-4294967271)) == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	as = base.I32_wrap_i64(J)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = as
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(T+as))) = uint8(b3)
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto r
s:
	l = d + 48
	Fn27450(m, b+16, l, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn27387(m, b+80, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	V = 16
	aX = m.G0
	s = aX - V
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b + V
	o = 0
v:
	aY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+o))) = uint8(x)
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(aZ+o+1))) = uint8(x)
	a0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(a0+o+2))) = uint8(x)
	a1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(a1+o+3))) = uint8(x)
	W = o + 4
	if 64 != W {
		o = W
		goto v
	}
	Fn27388(m, b+80, aT, I)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn27388(m, b+80, 24455600, (0-I)&15)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(U)
	X = b + 16
	Fn27452(m, X, X, 64, l, 1, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn27388(m, b+80, b+16, 64)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(a6)
	F = i + 17
	Fn27452(m, F, aS, n, l, 2, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn27388(m, b+80, F, n)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn27388(m, b+80, 24455600, n&15)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn27388(m, b+80, b+8, 8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n - -64
	Fn27388(m, b+80, b+8, 8)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	h = F + base.I32_wrap_i64(n)
	Fn27389(m, b+80, h)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = m.G0
	t = bd - 16
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b + 80
	p = 0
w:
	be = *(*int32)(unsafe.Add(a, uint32(t)+12))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(be+p))) = uint8(y)
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(bf+p+1))) = uint8(y)
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(bg+p+2))) = uint8(y)
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(bh+p+3))) = uint8(y)
	Y = p + 4
	if 256 != Y {
		p = Y
		goto w
	}
	z = d + 52
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bk = bi ^ bj
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bk)
	Z = d + 53
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	bn = bl ^ bm
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bn)
	aa = d + 54
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	bq = bo ^ bp
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bq)
	ab = d + 55
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	bt = br ^ bs
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bt)
	ac = d + 56
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	bw = bu ^ bv
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bw)
	ad = d + 57
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	bz = bx ^ by
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bz)
	ae = d + 58
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	bC = bA ^ bB
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bC)
	af = d + 59
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(h+7))))
	bF = bD ^ bE
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bF)
	ag = 1
	G = 0
x:
	u = l + G
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ah = ag + bG
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ah)
	ai = u + 1
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	A = 8
	aj = bH + int32(uint32(ah)>>(uint(A)%32))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aj)
	ak = u + 2
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	al = bI + int32(uint32(aj)>>(uint(A)%32))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(al)
	am = u + 3
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = bJ + int32(uint32(al)>>(uint(A)%32))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	ao = G + 4
	if 4 != ao {
		ag = int32(uint32(an) >> (uint(A) % 32))
		G = ao
		goto x
	}
	if U&2 == 0 {
		goto y
	}
z:
	b4 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b8
	ar = b + 336
	Fn27453(m, ar, ar, l, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(e))) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(z))) = cd
A:
	if w != 0 {
		goto B
	}
C:
	m.G0 = b + 384
	goto t
y:
	ap = 0
	bK = m.G0
	g = bK - 16
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(ap)
	H = ap
D:
	B = l + H
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	bN = bL | bM
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(B+1))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	bQ = bO | bP
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(bQ)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(B+2))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	bT = bR | bS
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(bT)
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(B+3))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	bW = bU | bV
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(bW)
	aq = H + 4
	if 4 != aq {
		H = aq
		goto D
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if int32(uint32(bX-1)>>31) == 0 {
		goto A
	}
	goto z
B:
	*(*int64)(unsafe.Add(a, uint32(w))) = n + 17
	goto C
u:
	Fn9438(m, i)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[53]))
	b1 = Fn9980(m, b0, 8424405, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6556(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, h, c, aJ, aK, aL, aM, aN, J, U, V, W, aO, k, X, aP int32
	var aQ, x, aR, aS, q, r, aT, Y, aU, aV, Z, aW, aX, aY, d, aZ int32
	var a0, a1, a2, aa, K, i, a3, ab, e, ac, y, L, a4, a5, b, z int32
	var a6, ad, l, a7, a8, a9, s, n, ba, A, bb, bc, bd, ae, be, bf int32
	var bg, af, bh, ag, bi, bj, N, bk, bl, bm, bn, bo, bp, t, o, bq int32
	var B, br, bs, bt, ah, ai, bu, f, C, bv, bw, aj, bx, by, ak, bz int32
	var bA, bB, al, bC, bD, bE, am, bF, an, bG, u, p, bH, D, bI, bJ int32
	var bK, ao, bL, E, bM, bN, bO, ap, bP, bQ, bR, aq, bS, bT, bU, ar int32
	var bV, bW, bX, as, bY, bZ, b0, at, b1, b2, b3, au, b4, b5, b6, av int32
	var b7, b8, b9, aw, O, v, ca, ax, ay, cb, F, az, aA, cc, aB, aC int32
	var cd, aD, aE, aF, ce, g, P, G, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, aG, cr, aH, Q, H, cs, ct, cu, cv, cw, cx, aI int32
	var cy, cz, cA, cB, cC, cD int32
	var I, R, w, j, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, S int64
	_, _ = a1, cw
	T = 0
	h = m.G0
	c = h + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = T
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(h+-48))) = h + -28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + -8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h + -32
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h + -12
	*(*int32)(unsafe.Add(a, uint32(c))) = h + -4
	aK = Fn9560(m, aJ, 8495944, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == -1 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if U == 10 {
		goto e
	}
	k = J
	X = U
f:
	if X&255 != 6 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aR != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	r = Fn9485(m, q&-8+24)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	Y = r + 16
	if q != 0 {
		goto j
	}
k:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(q+Y))) = uint8(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aV != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 262
	aX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	d = aY
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aZ != 52 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if uint32(aa) <= 16 {
		goto p
	}
	K = aa - 17
	i = Fn9485(m, K&-8+24)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	ab = 16
	e = d + ab
	ac = i + ab
	y = h + -33
	L = *(*int32)(unsafe.Add(a, uint32(c)+52))
	I = int64(*(*uint32)(unsafe.Add(a, uint32(c)+32)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	R = int64(*(*uint32)(unsafe.Add(a, uint32(c)+36)))
	a5 = m.G0
	b = a5 - 400
	m.G0 = b
	z = h + -24
	if z != 0 {
		goto q
	}
r:
	if y != 0 {
		goto s
	}
t:
	ad = -1
	if uint64(I) < 17 {
		H = ad
		goto c
	}
	w = I - 17
	if 4294967279 <= uint64(w) {
		goto u
	}
	l = d + 48
	Fn27450(m, b+32, l, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn27387(m, b+96, b+32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = m.G0
	s = a9 - 16
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b + 32
	n = 0
v:
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(ba+n))) = uint8(A)
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(bb+n+1))) = uint8(A)
	bc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(bc+n+2))) = uint8(A)
	bd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(bd+n+3))) = uint8(A)
	ae = n + 4
	if 64 != ae {
		n = ae
		goto v
	}
	Fn27388(m, b+96, a4, R)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn27388(m, b+96, 24455600, (0-R)&15)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bg)
	af = b + 32
	Fn27452(m, af, af, 64, l, 1, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(bi)
	Fn27388(m, b+96, b+32, 64)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	N = L + 1
	Fn27388(m, b+96, N, w)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn27388(m, b+96, 24455600, (I-1)&15)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	Fn27388(m, b+96, b+24, 8)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I + 47
	Fn27388(m, b+96, b+24, 8)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn27389(m, b+96, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = m.G0
	t = bp - 16
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b + 96
	o = 0
w:
	bq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(bq+o))) = uint8(B)
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(br+o+1))) = uint8(B)
	bs = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(bs+o+2))) = uint8(B)
	bt = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(bt+o+3))) = uint8(B)
	ah = o + 4
	if 256 != ah {
		o = ah
		goto w
	}
	ai = 0
	bu = m.G0
	f = bu - 16
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N + base.I32_wrap_i64(w)
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(ai)
	C = ai
x:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = bw + C
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = by + C
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bA = bv | (bx ^ bz)
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(bA)
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	al = 1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aj+al))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ak+al))))
	bE = bB | (bC ^ bD)
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(bE)
	am = C + 2
	if 16 != am {
		C = am
		goto x
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	an = 1
	if int32(uint32(bF-an)>>31)-an != 0 {
		goto y
	}
	Fn27452(m, ac, N, w, l, 2, e)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	E = d + 52
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bO = bM ^ bN
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bO)
	ap = d + 53
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bR = bP ^ bQ
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bR)
	aq = d + 54
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bU = bS ^ bT
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bU)
	ar = d + 55
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	bX = bV ^ bW
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bX)
	as = d + 56
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	b0 = bY ^ bZ
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(b0)
	at = d + 57
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b3 = b1 ^ b2
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(b3)
	au = d + 58
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	b6 = b4 ^ b5
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(b6)
	av = d + 59
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	b9 = b7 ^ b8
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(b9)
	aw = 1
	O = 0
z:
	v = l + O
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ax = aw + ca
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ax)
	ay = v + 1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	F = 8
	az = cb + int32(uint32(ax)>>(uint(F)%32))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(az)
	aA = v + 2
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aB = cc + int32(uint32(az)>>(uint(F)%32))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(aB)
	aC = v + 3
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = cd + int32(uint32(aB)>>(uint(F)%32))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aD)
	aE = O + 4
	if 4 != aE {
		aw = int32(uint32(aD) >> (uint(F) % 32))
		O = aE
		goto z
	}
	if ag&2 == 0 {
		goto A
	}
B:
	cE = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cI
	aH = b + 352
	Fn27453(m, aH, aH, l, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+48))) = 1
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(e))) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(E))) = cN
C:
	if z != 0 {
		goto D
	}
E:
	Q = 0
	if y == Q {
		H = Q
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ag)
	H = Q
c:
	m.G0 = b + 400
	if H != 0 {
		goto F
	}
	S = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if base.B2i32(uint64(S) <= 4294967270)&base.B2i32(uint64(S) <= uint64(base.I64_extend_i32_u(K))) == 0 {
		goto G
	}
	aI = base.I32_wrap_i64(S)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aI
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+aI))) = uint8(cy)
	cz = Fn11253(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cz
	Fn9591(m, l1, i)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	Fn9586(m, l1, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	return
a:
	return
d:
	aM = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6476(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
e:
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	W = V + 8
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = W
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	k = W
	X = aO
	goto f
g:
	aP = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn9536(m, aP, 1, 8789120, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
h:
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(aS) < 2 {
		d = x
		goto n
	}
	goto i
j:
	base.MemoryCopy(m, Y, x+16, q)
	goto k
l:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aW - 1
	goto m
o:
	a0 = *(*int32)(unsafe.Add(a, _consts[53]))
	a1 = Fn9980(m, a0, 8736657, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	goto r
s:
	a6 = 255
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(a6)
	goto t
u:
	Fn27482(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bG = m.G0
	u = bG - 16
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b
	p = 0
H:
	bH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(bH+p))) = uint8(D)
	bI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(bI+p+1))) = uint8(D)
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(bJ+p+2))) = uint8(D)
	bK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(bK+p+3))) = uint8(D)
	ao = p + 4
	if 16 != ao {
		p = ao
		goto H
	}
	H = ad
	goto c
A:
	aF = 0
	ce = m.G0
	g = ce - 16
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(aF)
	P = aF
I:
	G = l + P
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	ch = cf | cg
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(ch)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	ck = ci | cj
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(ck)
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(G+2))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	cn = cl | cm
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(G+3))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	cq = co | cp
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(cq)
	aG = P + 4
	if 4 != aG {
		P = aG
		goto I
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if int32(uint32(cr-1)>>31) == 0 {
		goto C
	}
	goto B
D:
	*(*int64)(unsafe.Add(a, uint32(z))) = w
	goto E
F:
	Fn9438(m, i)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
G:
	Fn9438(m, i)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, _consts[53]))
	cw = Fn9980(m, cv, 8424405, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7790(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, l, j, 0, k, i)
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	Fn9208(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if s != 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, _consts[56]))
	if al != 0 {
		f = al
		goto h
	}
	am = Fn9266(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = am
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
	Fn9209(m, f)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn9533(m, 5, 8709673, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
m:
	Fn9524(m, 4, 6)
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
	aR = Fn9548(m, H, b+28, ad)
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
	aU = Fn9548(m, I, b+24, ag)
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
	aY = *(*int32)(unsafe.Add(a, _consts[57]))
	aZ = Fn11503(m, s, 8435288, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	f = aZ
	goto h
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = Fn7791(m, a2, b+8236, b+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	K = a3
	goto F
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = Fn7791(m, a5, b+4136, b+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	L = a6 + K
	goto H
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = Fn7791(m, a8, b+36, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	an = a9 + L
	goto J
K:
	Fn9209(m, f)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn11873(m, 8914153, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
L:
	Fn8975(m, z)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn9209(m, f)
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
	aD = Fn12025(m, T+1, b+8236, b+4136, b+36, as)
	a = m.M
	Fn9209(m, f)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aD != -1 {
		goto S
	}
	U = *(*int32)(unsafe.Add(a, _consts[58]))
	aE = *(*int32)(unsafe.Add(a, _consts[59]))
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
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<1)+uint32(_consts[60]))))
	bL = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	bM = Fn27816(m, bK+24457136, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	Fn8924(m, 0, 2, 9240085, b)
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = base.I64_extend_i32_u(ap + ar)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = base.I64_extend_i32_u(A - ar*aq)
	as = b + 12336
	goto P
X:
	Fn9209(m, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn9533(m, 4, 9211118, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
Y:
	Fn9209(m, f)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn9533(m, 5, 9211118, 0)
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
	Fn11796(m, c)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	Fn9209(m, f)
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
	B = Fn11256(m, bm)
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
	Fn11314(m, B)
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
	bu = *(*int32)(unsafe.Add(a, _consts[63]))
	bv = *(*int32)(unsafe.Add(a, _consts[64]))
	O = Fn11504(m, E, 8701267, bu, bv)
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
	bB = Fn11285(m, B, D, E)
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
	bz = Fn11302(m, B, ax, E)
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
	aF = 25709480
	*(*int32)(unsafe.Add(a, _consts[59])) = aF
	aG = aF
	goto U
V:
	aH = U
	goto W
af:
	Fn11796(m, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(d))) = 23159960
	goto ag
ah:
	Fn11796(m, e)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(e))) = 23159960
	goto ai
Z:
	Fn7792(m, c, b+8236)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto aa
ab:
	Fn7792(m, d, b+4136)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto ac
ad:
	Fn7792(m, e, b+36)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn8130(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var at, P, au, B, av, G, aw, ax, Q, ay, az, H, C, e, aA, I int32
	var D, aB, R, aC, J, K, S, T, U, E, V, F, W, aD, aE, L int32
	var aF, aG, aH, N, c, d, aI, X, aJ, f, aK, aL, aM, aN, n, o int32
	var aO, Y, aP, Z, aQ, aR, aS, aT, aa, aU, ab, g, aV, aW, aX, aY int32
	var p, q, aZ, ac, a0, ad, a1, a2, a3, a4, ae, a5, O, h, a6, a7 int32
	var a8, a9, ba, bb, bc, r, s, bd, af, be, ag, bf, bg, bh, bi, bj int32
	var ah, bk, i, bl, bm, bn, bo, t, u, bp, ai, bq, aj, br, bs, ak int32
	var bt, j, al, bu, bv, bw, bx, v, w, by, am, bz, an, bA, bB, bC int32
	var k, bD, bE, bF, bG, x, y, bH, ao, bI, ap, bJ, bK, aq, bL, l int32
	var bM, bN, bO, bP, z, A, bQ, ar, bR, as, bS, bT, b, bU, bV, bW int32
	_, _, _ = a6, bh, bV
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if at != 2 {
		goto f
	}
	G = l0 + 48
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aw == 6 {
		goto g
	}
	Q = Fn9542(m, G, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if Q != 0 {
		H = Q
		goto e
	}
	Fn9525(m, 9, 1, 0, 4, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return
f:
	P = 2
	Fn9524(m, P, P)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = 0
	Fn9525(m, 1, B, B, B, B)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		return
	}
a:
	return
e:
	C = l0 - -64
	e = *(*int32)(unsafe.Add(a, _consts[65]))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aA == 8 {
		goto h
	}
	L = e
i:
	if L == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn9525(m, 3, 2, aG+16, 0, C)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	return
g:
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ax
	goto e
c:
	c = H + 16
	d = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(N-8)))
	switch aI - 3 {
	case 0:
		goto k
	case 1:
		goto l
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
	default:
	}
	X = 0
	aJ = m.G0
	f = aJ - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	aK = *(*int32)(unsafe.Add(a, _consts[66]))
	aL = Fn3571(m, c, d, f+8, aK, 32, X)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto s
	}
	Z = X
t:
	aQ = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn2992(m, f+8, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	m.G0 = f + 16
	b = Z
b:
	if b == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	if e == 0 {
		N = I
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if D == e {
		N = I
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aB&1 != 0 {
		goto v
	}
	U = D
w:
	E = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = base.B2i32(E == e)
	if E == e {
		F = V
		goto d
	}
	if E != 0 {
		U = E
		goto w
	}
	F = V
d:
	W = F
x:
	if W != 0 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, _consts[65]))
	L = aE
	goto i
v:
	R = *(*int32)(unsafe.Add(a, uint32(D)+272))
	if R == 0 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)+288))
	J = aC
	K = R - 1
A:
	S = *(*int32)(unsafe.Add(a, uint32(J)))
	T = base.B2i32(S == e)
	if S == e {
		F = T
		goto d
	}
	if K != 0 {
		J = J + 4
		K = K - 1
		goto A
	}
	F = T
	goto d
z:
	W = 0
	goto x
y:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	N = aD
	goto c
j:
	Fn9525(m, 9, 2, 0, 18, C)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return
r:
	aq = 0
	bL = m.G0
	l = bL - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	bM = *(*int32)(unsafe.Add(a, _consts[66]))
	bN = Fn3571(m, c, d, l+8, bM, 2, aq)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		goto B
	}
	as = aq
C:
	bS = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn2992(m, l+8, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	m.G0 = l + 16
	b = as
	goto b
q:
	bC = m.G0
	k = bC - 16
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	bD = *(*int32)(unsafe.Add(a, _consts[66]))
	bE = Fn3571(m, c, d, k+8, bD, 128, 1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto D
	}
	ap = 0
E:
	bJ = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn2992(m, k+8, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.G0 = k + 16
	b = ap
	goto b
p:
	ak = 0
	bt = m.G0
	j = bt - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	al = 8
	bu = *(*int32)(unsafe.Add(a, _consts[66]))
	bv = Fn3571(m, c, d, j+al, bu, al, ak)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto F
	}
	an = ak
G:
	bA = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn2992(m, j+8, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.G0 = j + 16
	b = an
	goto b
o:
	ah = 0
	bk = m.G0
	i = bk - 16
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	bl = *(*int32)(unsafe.Add(a, _consts[66]))
	bm = Fn3571(m, c, d, i+8, bl, 4, ah)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto H
	}
	aj = ah
I:
	br = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn2992(m, i+8, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	m.G0 = i + 16
	b = aj
	goto b
n:
	ae = 0
	a5 = m.G0
	O = 16
	h = a5 - O
	m.G0 = h
	a6 = 25632287
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	a8 = a7 | O
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(a8)
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[66]))
	ba = Fn3571(m, c, d, h+8, a9, O, ae)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto J
	}
	ag = ae
K:
	bf = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn2992(m, h+8, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = 25632287
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	bj = bi & 239
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(bj)
	m.G0 = h + 16
	b = ag
	goto b
m:
	a3 = Fn8189(m, c, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	b = a3
	goto b
l:
	aa = 0
	aU = m.G0
	ab = 16
	g = aU - ab
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	aV = *(*int32)(unsafe.Add(a, _consts[66]))
	aW = Fn3571(m, c, d, g+8, aV, ab, aa)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto L
	}
	ad = aa
M:
	a1 = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn2992(m, g+8, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	m.G0 = g + 16
	b = ad
	goto b
k:
	aS = Fn8189(m, c, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	b = aS
	goto b
s:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = Fn9485(m, n&-8+24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	Y = o + 16
	if n != 0 {
		goto N
	}
O:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(n+Y))) = uint8(aP)
	Z = o
	goto t
N:
	base.MemoryCopy(m, Y, aN, n)
	goto O
L:
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = Fn9485(m, p&-8+24)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	ac = q + 16
	if p != 0 {
		goto P
	}
Q:
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(p+ac))) = uint8(a0)
	ad = q
	goto M
P:
	base.MemoryCopy(m, ac, aY, p)
	goto Q
J:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = Fn9485(m, r&-8+24)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	af = s + 16
	if r != 0 {
		goto R
	}
S:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(r+af))) = uint8(be)
	ag = s
	goto K
R:
	base.MemoryCopy(m, af, bc, r)
	goto S
H:
	bo = *(*int32)(unsafe.Add(a, uint32(i)+8))
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = Fn9485(m, t&-8+24)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	ai = u + 16
	if t != 0 {
		goto T
	}
U:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(t+ai))) = uint8(bq)
	aj = u
	goto I
T:
	base.MemoryCopy(m, ai, bo, t)
	goto U
F:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = Fn9485(m, v&-8+24)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	am = w + 16
	if v != 0 {
		goto V
	}
W:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(v+am))) = uint8(bz)
	an = w
	goto G
V:
	base.MemoryCopy(m, am, bx, v)
	goto W
D:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	y = Fn9485(m, x&-8+24)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	ao = y + 16
	if x != 0 {
		goto X
	}
Y:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(x+ao))) = uint8(bI)
	ap = y
	goto E
X:
	base.MemoryCopy(m, ao, bG, x)
	goto Y
B:
	bP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = Fn9485(m, z&-8+24)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	ar = A + 16
	if z != 0 {
		goto Z
	}
aa:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(z+ar))) = uint8(bR)
	as = A
	goto C
Z:
	base.MemoryCopy(m, ar, bP, z)
	goto aa
u:
	bU = *(*int32)(unsafe.Add(a, _consts[68]))
	bV = Fn9980(m, bU, 8436926, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	return
}
func Fn9097(m *base.Module) int32 {
	a := m.M
	var Z, aH, b, aI, aJ, aK, aL, z, aM, n, d, A, aN, B, C, aO int32
	var aa, ab, D, g, E, h, F, aP, aQ, G, ac, ad, ae, s, t, aR int32
	var aS, aT, af, H, aU, I, aV, ag, J, K, aW, c, i, ah, o, aX int32
	var aY, ai, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, aj, L int32
	var bb, u, bc, N, bd, be, O, f, bf, p, bg, bh, ak, bi, bj, bk int32
	var bl, j, bm, al, bn, bo, bp, bq, am, an, br, bs, P, bt, bu, ao int32
	var bv, bw, ap, bx, by, bz, bA, bB, bC, bD, aq, Q, bE, q, e, R int32
	var bF, S, T, bG, ar, as, U, k, V, l, W, bH, bI, X, at, au int32
	var av, v, w, bJ, bK, bL, aw, ax, bM, ay, Y, bN, az, aA, bO, aB int32
	var x, aC, bP, bQ, bR, bS, bT, bU, bV, bW, bX, r, aD, bY, y, bZ int32
	var aE, b0 int32
	var b1, b2, b3, aF, aG, b4, b5, b6, b7 int64
	_, _, _ = a7, a8, a9
	Z = 0
	aH = m.G0
	b = aH - 320
	m.G0 = b
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if aI != 0 {
		y = Z
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if aJ&1 != 0 {
		y = Z
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if aK == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, _consts[72]))
	if aL == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	if z == 0 {
		goto p
	}
	aM = Fn27955(m, z)
	a = m.M
	n = z
	d = aM
q:
	A = *(*int32)(unsafe.Add(a, _consts[74]))
	if A == 0 {
		goto r
	}
	aN = Fn27955(m, A)
	a = m.M
	B = A
	C = aN
s:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aO == 0 {
		goto i
	}
	aa = 9212259
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ab != 0 {
		goto t
	}
	ae = aa
u:
	s = ae
	t = 0
d:
	aR = Fn27806(m, t)
	a = m.M
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aT = Fn27806(m, aS)
	a = m.M
	if aR-aT != 0 {
		goto i
	}
	af = d + C
	H = Fn9485(m, af+11)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if d != 0 {
		goto v
	}
w:
	I = d + H
	aV = int32(*(*uint16)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(I)+8)) = uint16(aV)
	b1 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(I))) = b1
	ag = C + 1
	if ag != 0 {
		goto x
	}
y:
	c = af + 10
	i = H
j:
	if i == 0 {
		goto k
	}
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = i
	ah = c + 14
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if 4294967282 <= uint32(c) {
		goto z
	}
	if ah == -1 {
		goto A
	}
	o = Fn9485(m, c+15)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(o)+6)) = b2
	b3 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(o))) = b3
	if c != 0 {
		goto B
	}
C:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(c+o+14))) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	ai = *(*int32)(unsafe.Add(a, _consts[80]))
	if ai != 0 {
		goto D
	}
E:
	Fn11514(m, 25634384, b+48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
l:
	a5 = 0
	*(*uint8)(unsafe.Add(a, _consts[71])) = uint8(a5)
h:
	a6 = *(*int32)(unsafe.Add(a, _consts[81]))
	if a6 == 0 {
		goto b
	}
	a7 = 25634660
	aF = *(*int64)(unsafe.Add(a, _consts[81]))
	aG = 0
	*(*int64)(unsafe.Add(a, _consts[81])) = aG
	a8 = 25634668
	b4 = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, _consts[82])) = aG
	a9 = 25634676
	ba = *(*int32)(unsafe.Add(a, _consts[83]))
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	L = base.I32_wrap_i64(aF)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(L)+6)))
	if bb&4 == aj {
		goto F
	}
	u = Fn9469(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.MemoryCopy(m, u, L, int32(156))
	N = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if bd&64 != 0 {
		O = u
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = be + 1
	O = u
m:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p = 0
	Fn10032(m, O, f, bf, p, p, p, p, p)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = bh - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak == 0 {
		goto G
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bj&-1008 != 0 {
		goto e
	}
	Fn11207(m, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
e:
	Fn9622(m, b+48)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if j == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	al = bm - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al == 0 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bo&-1008 != 0 {
		goto b
	}
	Fn11207(m, j)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
b:
	bq = 1
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(bq)
	am = *(*int32)(unsafe.Add(a, _consts[72]))
	if am == 0 {
		goto n
	}
	an = -1
	br = m.T0[am].(func(*base.Module, int32) int32)(m, 25634384)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	switch br - 1 {
	case 0:
		goto I
	case 1:
		goto n
	case 2:
		goto J
	default:
		r = an
	}
f:
	aD = *(*int32)(unsafe.Add(a, _consts[84]))
	if aD == 0 {
		y = r
		goto c
	}
	Fn9438(m, aD)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = 0
	y = r
c:
	m.G0 = b + 320
	return y
A:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967295
	Fn11865(m, aE, 9228203, b+16)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = 60129542145
	Fn11865(m, 1, 9228203, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	n = 8708630
	d = 9
	goto q
r:
	B = 9164328
	C = 5
	goto s
i:
	J = d + 1
	K = Fn9485(m, J)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if J == 0 {
		c = d
		i = K
		goto j
	}
	base.MemoryCopy(m, K, n, J)
	c = d
	i = K
	goto j
t:
	D = n + 1
	g = aa
	E = 4
	h = ab
K:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F == 0 {
		s = g
		t = h
		goto d
	}
	if E == 0 {
		s = g
		t = h
		goto d
	}
	if h != F {
		goto L
	}
M:
	G = 1
	ac = g + G
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ad != 0 {
		D = D + G
		g = ac
		E = E - G
		h = ad
		goto K
	}
	ae = ac
	goto u
L:
	aP = Fn27806(m, h)
	a = m.M
	aQ = Fn27806(m, F)
	a = m.M
	if aP != aQ {
		s = g
		t = h
		goto d
	}
	goto M
a:
	return 0
v:
	base.MemoryCopy(m, H, n, d)
	goto w
x:
	base.MemoryCopy(m, I+10, B, ag)
	goto y
k:
	Fn9438(m, i)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto l
B:
	base.MemoryCopy(m, o+14, i, c)
	goto C
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9438(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto l
D:
	aZ = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, b+48, 1, 25634384)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ&1 == 0 {
		goto N
	}
	goto E
F:
	O = L
	goto m
G:
	Fn11591(m, f)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto e
H:
	Fn11591(m, j)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
J:
	bX = 0
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(bX)
	r = an
	goto f
n:
	P = *(*int32)(unsafe.Add(a, _consts[84]))
	if P != 0 {
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bu
	ao = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ao
	bv = Fn9109(m, ao, 255, 9014864, b+32)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ap = bv
P:
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ap
	bx = *(*int32)(unsafe.Add(a, _consts[86]))
	by = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[by].(func(*base.Module, int32, int32))(m, b+312, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, _consts[87]))
	bB = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn11520(m, 25634384, bA, bB)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if bD != 0 {
		goto Q
	}
R:
	bU = *(*int32)(unsafe.Add(a, _consts[86]))
	bV = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[bV].(func(*base.Module, int32, int32))(m, 0, bU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	r = 0
	goto f
I:
	r = 0
	goto f
O:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = P
	bt = Fn27955(m, P)
	a = m.M
	ap = bt
	goto P
Q:
	aq = b + 48
	Q = *(*int32)(unsafe.Add(a, _consts[73]))
	if Q == 0 {
		goto S
	}
	bE = Fn27955(m, Q)
	a = m.M
	q = Q
	e = bE
T:
	R = *(*int32)(unsafe.Add(a, _consts[74]))
	if R == 0 {
		goto U
	}
	bF = Fn27955(m, R)
	a = m.M
	S = R
	T = bF
V:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bG == 0 {
		goto o
	}
	ar = 9212259
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if as != 0 {
		goto W
	}
	av = ar
X:
	v = av
	w = 0
g:
	bJ = Fn27806(m, w)
	a = m.M
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bL = Fn27806(m, bK)
	a = m.M
	if bJ-bL != 0 {
		goto o
	}
	aw = T + e
	ax = Fn9485(m, aw+25)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ay = ax + 14
	if e != 0 {
		goto Y
	}
Z:
	Y = e + ay
	bN = int32(*(*uint16)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(Y)+8)) = uint16(bN)
	b5 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(Y))) = b5
	az = T + 1
	if az != 0 {
		goto aa
	}
ab:
	x = ax
	aC = aw + 24
ac:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aq))) = x
	b6 = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(x))) = b6
	b7 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(x)+6)) = b7
	bP = *(*int32)(unsafe.Add(a, _consts[86]))
	bQ = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[bQ].(func(*base.Module, int32, int32))(m, b+48, bP)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9438(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto R
S:
	q = 8708630
	e = 9
	goto T
U:
	S = 9164328
	T = 5
	goto V
o:
	aA = Fn9485(m, e+15)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aB = e + 1
	if aB != 0 {
		goto ad
	}
ae:
	x = aA
	aC = e + 14
	goto ac
W:
	U = q + 1
	k = ar
	V = 4
	l = as
af:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if W == 0 {
		v = k
		w = l
		goto g
	}
	if V == 0 {
		v = k
		w = l
		goto g
	}
	if l != W {
		goto ag
	}
ah:
	X = 1
	at = k + X
	au = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if au != 0 {
		U = U + X
		k = at
		V = V - X
		l = au
		goto af
	}
	av = at
	goto X
ag:
	bH = Fn27806(m, l)
	a = m.M
	bI = Fn27806(m, W)
	a = m.M
	if bH != bI {
		v = k
		w = l
		goto g
	}
	goto ah
Y:
	base.MemoryCopy(m, ay, q, e)
	goto Z
aa:
	base.MemoryCopy(m, Y+10, S, az)
	goto ab
ad:
	base.MemoryCopy(m, aA+14, q, aB)
	goto ae
}
func Fn9478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aT, f, l, e, w, p, aU, x, y, z, A, h, i, B, C, aa int32
	var ab, ac, s, t, D, g, ad, E, F, G, ae, af, ag, ah, H, ai int32
	var u, n, aV, aj, ak, al, am, an, o, aW, aX, aY, I, ao, J, aZ int32
	var ap, aq, a0, a1, K, ar, a2, L, a3, a4, a5, as, N, at, O, P int32
	var au, av, aw, ax, a6, a7, a8, a9, ba, bb, ay, bc, az, bd, be, bf int32
	var aA, bg, Q, bh, R, aB, aC, c, aD, aE, aF, bi, S, aG, bj, bk int32
	var bl, T, b, d, j, k, q, aH, bm, U, bn, bo, bp, bq, aI, aJ int32
	var aK, r, V, v, aL, aM, br, aN, bs, aO, aP, W, X, Y, Z, aQ int32
	var aR, bt, aS, bu, bv, bw, bx, by, bz, bA int32
	_, _ = aV, ba
	aT = m.G0
	f = aT - 32
	m.G0 = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	e = l
	w = 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(p) < uint32(l1) {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+368))
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = 0
	z = e + 372
	A = aU
	h = -1
	i = 512
j:
	if A != -1 {
		goto k
	}
	B = y
	C = z
l:
	if B == 480 {
		goto m
	}
	aa = B + 32
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	ac = C + 4
	if ab == -1 {
		B = aa
		C = ac
		goto l
	}
	s = aa
	t = ab
	D = ac
n:
	g = s + base.I32_ctz(t^-1)
	ad = (t + 1) & t
	if ad != 0 {
		goto o
	}
	E = s
	F = D
p:
	G = E + 32
	if base.B2i32(E != 480)&base.B2i32(uint32(G) < uint32(x)) == 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	ah = F + 4
	if ag == 0 {
		E = G
		F = ah
		goto p
	}
	H = G
	ai = ah
	u = ag
r:
	n = base.I32_ctz(u) - g + H
	if uint32(l1) <= uint32(n) {
		goto s
	}
	al = h
	am = i
t:
	y = H
	z = ai
	A = u - 1 | u
	h = al
	i = am
	goto j
u:
	Fn9435(m, 8903246)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn9435(m, 8903246)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	goto v
x:
	e = an
	w = w + 1
	goto i
d:
	Fn9445(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn9444(m, l0, 2097152)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn9435(m, 8903246)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn9435(m, 8903246)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn9435(m, 8903246)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = f + 32
	return aS
b:
	if 7 < uint32(l1) {
		goto f
	}
	if uint32(w) < 3 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if bm != b {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if bn != b {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aH
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q - l1
	aI = b + 368
	if l1 == 1 {
		goto C
	}
	aJ = d & 31
	aK = 5
	r = int32(uint32(d) >> (uint(aK) % 32))
	V = l1 + d - 1
	v = int32(uint32(V) >> (uint(aK) % 32))
	if r != v {
		goto D
	}
	W = -1
	X = r
	Y = j
	Z = W << (uint(aJ) % 32) & int32(uint32(W)>>(uint(V^W)%32))
g:
	aQ = 2
	aR = aI + X<<(uint(aQ)%32)
	bt = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bt | Z
	*(*int32)(unsafe.Add(a, uint32(b+d<<(uint(aQ)%32))+432)) = l1 | 1073741824
	if d == Y {
		goto E
	}
F:
	aS = b + d<<12
	goto e
c:
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if an != l {
		goto x
	}
G:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if o != 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(uint32(aq) <= uint32(ap))&base.B2i32(2097151 < uint32(ap-aq)) == 0 {
		goto I
	}
J:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N == 0 {
		goto K
	}
	ay = 2097152
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	az = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, N, ay, ay)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if az != 0 {
		Q = az
		goto h
	}
L:
	be = Fn9439(m, l0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		goto d
	}
	aA = Fn9479(m, l0, 2097152)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if aA == 0 {
		goto d
	}
	Q = aA
h:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	R = bh + 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = R
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(R) < uint32(aB) {
		goto M
	}
	aC = R
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = aC
	c = Q
O:
	aD = 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aF = aE + aD
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aF
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if bi <= aE {
		goto P
	}
Q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	aG = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aG
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967807
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+24))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = 1073741825
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bl + T
	b = c
	d = T
	j = aD
	k = S
	q = 511
	goto b
k:
	s = y
	t = A
	D = z
	goto n
m:
	if h <= 0 {
		goto c
	}
	b = e
	d = h
	j = x
	k = l
	q = p
	goto b
o:
	H = s
	ai = D
	u = ad
	goto r
q:
	ae = 512 - g
	if uint32(ae) < uint32(l1) {
		goto R
	}
	if !(uint32(i) <= uint32(ae)) {
		af = l1 + g
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = af
		b = e
		d = g
		j = af
		k = l
		q = p
		goto b
	}
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	if h <= 0 {
		goto c
	}
	b = e
	d = h
	j = g
	k = l
	q = p
	goto b
s:
	if l1 == n {
		b = e
		d = g
		j = x
		k = l
		q = p
		goto b
	}
	aV = base.B2i32(uint32(n) < uint32(i))
	if uint32(n) < uint32(i) {
		goto S
	}
	aj = i
T:
	if uint32(n) < uint32(i) {
		goto U
	}
	ak = h
V:
	al = ak
	am = aj
	goto t
S:
	aj = n
	goto T
U:
	ak = g
	goto V
H:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = aW - 1
	if o&2097151 != 0 {
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = aX ^ (aY ^ (o + 12))
	ao = 8
	J = int32(uint32((I^base.I32_rotr(I, int32(16)))&-16711936)>>(uint(ao)%32)) ^ base.I32_rotr(I, ao)
	if J&2097151 != 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aZ != J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = J
	c = o
	goto O
I:
	a0 = Fn9439(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(ar&1 == 0)&base.B2i32(uint32(a2-L) <= 2097151) != 0 {
		goto y
	}
	if base.B2i32(2097151 < uint32(K-L))&base.B2i32(uint32(L) <= uint32(K)) == 0 {
		goto W
	}
X:
	if a0 != 0 {
		goto G
	}
	goto J
a:
	return 0
W:
	a3 = *(*int32)(unsafe.Add(a, _consts[88]))
	if a3 != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = K
	Fn9442(m, f+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	as = a5
Z:
	if as&255 != 0 {
		aS = 0
		goto e
	}
	goto X
Y:
	as = ar
	goto Z
K:
	at = 2097152
	O = Fn27982(m, at, at)
	a = m.M
	if O != 0 {
		base.MemoryFill(m, O, int32(0), int32(2097152))
		Q = O
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[58]))
	au = *(*int32)(unsafe.Add(a, _consts[59]))
	if au == 0 {
		goto aa
	}
	aw = au
ab:
	if uint32(P) <= 76 {
		goto ac
	}
	ax = 0
ad:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[60]))))
	a7 = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	a8 = Fn27816(m, a6+24457136, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	a9 = *(*int32)(unsafe.Add(a, _consts[89]))
	ba = Fn27900(m, a9, 9311865, f)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto L
aa:
	av = 25709480
	*(*int32)(unsafe.Add(a, _consts[59])) = av
	aw = av
	goto ab
ac:
	ax = P
	goto ad
M:
	aC = aB
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = aF
	goto Q
C:
	X = int32(uint32(d) >> 5)
	Y = j
	Z = int32(1) << (uint(d) % 32)
	goto g
D:
	aL = r << 2
	aM = aI + aL
	br = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = int32(int64(br) | int64(int32(-1)<<(uint(aJ)%32)))
	if v != r+1 {
		goto ae
	}
	aO = j
af:
	aP = -1
	X = v
	Y = aO
	Z = int32(uint32(aP) >> (uint(V^aP) % 32))
	goto g
ae:
	aN = (v + (r ^ -1)) << 2
	if aN != 0 {
		goto ag
	}
ah:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = bs
	goto af
ag:
	base.MemoryFill(m, b+aL+372, int32(255), aN)
	goto ah
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1 + d
	goto F
}
func Fn9705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	bq = Fn11736(m, l0, s, 0)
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
	Fn9688(m, l0, cw+8, l2, l3)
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
	cu = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn11739(m, l0, cy, cu, 1)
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
	bT = Fn11736(m, l0, J, 0)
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
	cp = Fn11736(m, p, ad, 0)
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
	Fn9708(m, l0, bP)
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
	bL = Fn11736(m, l0, G, 0)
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
	bC = Fn11736(m, l0, y, 0)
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
	bv = Fn11736(m, l0, v, 0)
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
	by = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	*(*uint8)(unsafe.Add(a, uint32(as)+20)) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, _consts[92]))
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
	Fn9708(m, l0, k)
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
	ci = Fn11736(m, l0, aa, 0)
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
	Fn9705(m, l0, d, bf, l3)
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
	b3 = Fn11736(m, l0, Q, 0)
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
	cd = Fn11736(m, l0, X, 0)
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
func Fn9887(m *base.Module, l0 int32) {
	a := m.M
	var bZ, c, k, g, aK, aL, b0, aM, aN, b1, aO, aP, b2, G, H, b3 int32
	var b4, s, b5, aQ, b6, I, aR, b7, d, aS, l, b8, b9, J, K, L int32
	var t, ca, aT, u, aU, n, o, cb, aV, cc, cd, ce, cf, b, cg, ch int32
	var aW, ci, v, w, N, x, cj, aX, p, aY, O, h, y, P, ck, Q int32
	var R, aZ, cl, a0, cm, a1, S, a2, T, a3, e, U, q, cn, a4, V int32
	var W, X, a5, a6, a7, Y, a8, Z, a9, ba, aa, ab, bb, co, bc, cp int32
	var bd, ac, be, ad, cq, bf, bg, bh, ae, af, bi, cr, bj, cs, bk, ag int32
	var bl, ah, ai, bm, aj, ct, bn, ak, al, am, bo, bp, bq, an, br, ao int32
	var z, cu, cv, cw, bs, f, cx, r, ap, aq, ar, cy, cz, bt, bu, cA int32
	var cB, bv, cC, cD, bw, bx, cE, cF, as, at, cG, by, au, bz, A, B int32
	var cH, bA, cI, cJ, bB, av, bC, aw, C, cK, i, cL, bD, ax, ay, bE int32
	var cM, bF, cN, bG, az, bH, aA, cO, bI, cP, cQ, aB, aC, cR, bJ, aD int32
	var bK, D, E, cS, bL, cT, cU, bM, aE, bN, aF, F, cV, j, cW, bO int32
	var bP, bQ, aG, aH, bR, cX, bS, cY, bT, aI, bU, aJ, cZ, c0, c1, bV int32
	var c2, c3, c4, c5, c6, bW, c7, c8, c9, bX, da, bY, db, dc, dd, de int32
	var df, dg, dh, di int32
	_, _, _ = b6, cE, cP
	bZ = m.G0
	c = bZ - 112
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[93]))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	switch g - 2 {
	case 0:
		goto H
	case 1:
		goto k
	case 2:
		goto I
	default:
	}
	aK = *(*int32)(unsafe.Add(a, _consts[94]))
	if aK != 0 {
		s = aK
		goto e
	}
	aL = Fn9462(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = aL
	G = aL
	H = 25635752
l:
	Fn11252(m, G, 8, 7411, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	s = b4
e:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b5 != 0 {
		goto J
	}
K:
	m.G0 = c + 112
	return
k:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aO = *(*int32)(unsafe.Add(a, _consts[95]))
	if aO != 0 {
		s = aO
		goto e
	}
	aP = Fn9462(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = aP
	G = aP
	H = 25635760
	goto l
H:
	aM = *(*int32)(unsafe.Add(a, _consts[96]))
	if aM != 0 {
		s = aM
		goto e
	}
	aN = Fn9462(m)
	a = m.M
	b1 = m.ExcPending
	if b1 == 0 {
		*(*int32)(unsafe.Add(a, _consts[96])) = aN
		G = aN
		H = 25635756
		goto l
	}
a:
	return
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bV
	dh = *(*int32)(unsafe.Add(a, uint32((g-1)&65535<<2)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c))) = dh
	Fn11865(m, 64, 8796761, c)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	df = *(*int32)(unsafe.Add(a, uint32((g-1)&65535<<2)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = df
	Fn11865(m, 64, 8796761, c+16)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	dd = *(*int32)(unsafe.Add(a, uint32((g-1)&65535<<2)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dd
	Fn11865(m, 64, 8796761, c+32)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d
	Fn11865(m, 64, 8825422, c - -64)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	aQ = k + 16
	b6 = 25635764
	I = 0
N:
	aR = *(*int32)(unsafe.Add(a, uint32(l0+12+I<<2)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if aS != 0 {
		goto O
	}
	J = d + 16
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = 0
	if K == L {
		u = L
		goto o
	}
	t = K
P:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(t+(J-1)))))
	if 92 != ca {
		goto Q
	}
	u = J + t - 1
o:
	if u != 0 {
		goto R
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cd&64 == 0 {
		goto S
	}
T:
	if k != 0 {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	Fn11863(m, 2, 8492803, c+80)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	b = d
b:
	if base.B2i32(g != 4) == 0 {
		goto U
	}
	aW = Fn11703(m, b, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if g != 1 {
		e = aW
		goto f
	}
	v = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = 0
	if w == N {
		p = N
		goto p
	}
	x = w
V:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(x+(v-1)))))
	if 92 != cj {
		goto W
	}
	p = v + x - 1
p:
	aY = p + 1
	if p != 0 {
		goto X
	}
	O = v
Y:
	if p != 0 {
		goto Z
	}
	h = w
aa:
	y = 23141208
	P = 8704188
ab:
	ck = *(*int32)(unsafe.Add(a, uint32(y-4)))
	if ck == h {
		goto ac
	}
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a3 != 0 {
		y = y + 8
		P = a3
		goto ab
	}
	e = aW
f:
	U = *(*int32)(unsafe.Add(a, _consts[98]))
	if b == U {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if q == cn {
		goto ae
	}
af:
	if q == 3 {
		goto ag
	}
	bf = q
ah:
	if bf != 2 {
		goto c
	}
	bg = b + 16
	bh = 8534897
	if bg == bh {
		goto ai
	}
	ae = bg
	af = bh
	bi = 2
aj:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[99]))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[99]))))
	if bj == bk {
		goto ak
	}
	ah = bj - bk
q:
	if ah != 0 {
		goto c
	}
g:
	if g != 2 {
		goto al
	}
	ai = *(*int32)(unsafe.Add(a, _consts[98]))
	if b == ai {
		goto c
	}
	bm = 9173685
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aj != ct {
		z = bm
		goto d
	}
	bn = 16
	ak = 0
	if aj == ak {
		ao = ak
		goto r
	}
	al = b + bn
	am = ai + bn
	bo = aj
am:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bp == bq {
		goto an
	}
	ao = bp - bq
r:
	if ao != 0 {
		z = bm
		goto d
	}
c:
	if k != 0 {
		goto ao
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bI == 0 {
		goto ap
	}
	aB = bI
aq:
	aC = *(*int32)(unsafe.Add(a, _consts[100]))
	cR = *(*int32)(unsafe.Add(a, _consts[101]))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC+(cR|aB)<<2)))
	if bJ == -1 {
		goto ar
	}
	aD = bJ + aC
	bK = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if bK == e {
		aF = aD
		goto s
	}
	D = aD
	E = bK
as:
	cS = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cS != aB {
		goto h
	}
	if E == 0 {
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bL != cT {
		goto h
	}
	cU = Fn27942(m, E+16, e+16, bL)
	a = m.M
	if cU == 0 {
		aF = D
		goto s
	}
h:
	bM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bM == -1 {
		goto at
	}
	aE = bM + aC
	bN = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if bN != e {
		D = aE
		E = bN
		goto as
	}
	aF = aE
s:
	F = aF
t:
	if F == 0 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(F)))
	if cV&g == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j != cW {
		goto m
	}
	bO = 16
	bP = d + bO
	bQ = e + bO
	if bP == bQ {
		goto au
	}
	if j == 0 {
		goto u
	}
	aG = bP
	aH = bQ
	bR = j
av:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[99]))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[99]))))
	if bS == bT {
		goto aw
	}
	aJ = bS - bT
v:
	if aJ != 0 {
		goto m
	}
i:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cZ&64 == 0 {
		goto ax
	}
ay:
	c1 = *(*int32)(unsafe.Add(a, _consts[102]))
	bV = m.T0[c1].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bV
	c3 = Fn11283(m, s, e, c+96)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto L
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if c5&64 != 0 {
		goto w
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		goto w
	}
	Fn9438(m, e)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
w:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if c8&64 != 0 {
		goto x
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)))
	bX = c9 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	if bX != 0 {
		goto x
	}
	Fn9438(m, b)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
x:
	bY = I + 1
	db = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(bY) < uint32(db) {
		I = bY
		goto N
	}
	goto K
O:
	l = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if b8&64 != 0 {
		b = l
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b9 + 1
	b = l
	goto b
Q:
	aT = t - 1
	if aT != 0 {
		t = aT
		goto P
	}
	u = L
	goto o
R:
	aU = u + 1
	n = J + K - aU
	o = Fn9485(m, n&-8+24)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	aV = o + 16
	if n != 0 {
		goto az
	}
aA:
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(n+aV))) = uint8(cc)
	b = o
	goto b
az:
	base.MemoryCopy(m, aV, aU, n)
	goto aA
S:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ce + 1
	goto T
U:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cg&64 != 0 {
		e = b
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ch + 1
	e = b
	goto f
W:
	aX = x - 1
	if aX != 0 {
		x = aX
		goto V
	}
	p = N
	goto p
X:
	O = aY
	goto Y
Z:
	h = v + w - aY
	goto aa
ac:
	if O == P {
		goto aB
	}
	if h == 0 {
		goto y
	}
	Q = O
	R = P
	aZ = h
aC:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[99]))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[99]))))
	if a0 == a1 {
		goto aD
	}
	T = a0 - a1
z:
	if T == 0 {
		goto M
	}
	goto ad
aB:
	T = 0
	goto z
y:
	T = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto z
aD:
	S = 1
	a2 = aZ - S
	if a2 != 0 {
		Q = Q + S
		R = R + S
		aZ = a2
		goto aC
	}
	goto y
ae:
	a4 = 16
	V = 0
	if q == V {
		Z = V
		goto A
	}
	W = b + a4
	X = U + a4
	a5 = q
aE:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a6 == a7 {
		goto aF
	}
	Z = a6 - a7
A:
	if Z == 0 {
		goto g
	}
	goto af
aF:
	Y = 1
	a8 = a5 - Y
	if a8 != 0 {
		W = W + Y
		X = X + Y
		a5 = a8
		goto aE
	}
	Z = V
	goto A
ag:
	a9 = b + 16
	ba = 8483757
	if a9 == ba {
		goto aG
	}
	aa = a9
	ab = ba
	bb = 3
aH:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[99]))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+uint32(_consts[99]))))
	if bc == bd {
		goto aI
	}
	ad = bc - bd
B:
	if ad == 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bf = cq
	goto ah
aG:
	ad = 0
	goto B
aJ:
	ad = 0
	goto B
aI:
	ac = 1
	be = bb - ac
	if be != 0 {
		aa = aa + ac
		ab = ab + ac
		bb = be
		goto aH
	}
	goto aJ
ai:
	ah = 0
	goto q
aK:
	ah = 0
	goto q
ak:
	ag = 1
	bl = bi - ag
	if bl != 0 {
		ae = ae + ag
		af = af + ag
		bi = bl
		goto aj
	}
	goto aK
d:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	Fn11863(m, 8192, z, c+48)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto c
aL:
	z = 9173630
	goto d
al:
	switch g - 1 - 1 {
	case 0, 1:
		goto k
	case 2:
		goto aL
	default:
		z = 8911806
		goto d
	}
an:
	an = 1
	br = bo - an
	if br != 0 {
		al = al + an
		am = am + an
		bo = br
		goto am
	}
	ao = ak
	goto r
ao:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bs = cv + cw + 1
	f = Fn9485(m, bs&-8+24)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bs
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	r = f + 16
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ap != 0 {
		goto aM
	}
aN:
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(r+ap))) = uint8(cA)
	cB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bv = r + cB
	cC = 92
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bw = cD + 1
	if bw != 0 {
		goto aO
	}
aP:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bx == 0 {
		goto aQ
	}
	as = bx
aR:
	at = *(*int32)(unsafe.Add(a, _consts[100]))
	cG = *(*int32)(unsafe.Add(a, _consts[101]))
	by = *(*int32)(unsafe.Add(a, uint32(at+(cG|as)<<2)))
	if by == -1 {
		goto aS
	}
	au = by + at
	bz = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if bz == f {
		aw = au
		goto C
	}
	A = au
	B = bz
aT:
	cH = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if cH != as {
		goto j
	}
	if B == 0 {
		goto j
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bA != cI {
		goto j
	}
	cJ = Fn27942(m, B+16, f+16, bA)
	a = m.M
	if cJ == 0 {
		aw = A
		goto C
	}
j:
	bB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bB == -1 {
		goto aU
	}
	av = bB + at
	bC = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if bC != f {
		A = av
		B = bC
		goto aT
	}
	aw = av
C:
	C = aw
D:
	if C == 0 {
		goto E
	}
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	if cK&g == 0 {
		goto E
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i != cL {
		goto n
	}
	bD = d + 16
	if bD == r {
		goto aV
	}
	if i == 0 {
		goto F
	}
	ax = bD
	ay = r
	bE = i
aW:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[99]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[99]))))
	if bF == bG {
		goto aX
	}
	aA = bF - bG
G:
	if aA != 0 {
		goto n
	}
E:
	Fn9438(m, f)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto i
aM:
	aq = aQ
	ar = r
aY:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+uint32(_consts[99]))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cz)
	bt = 1
	bu = aq + bt
	if uint32(bu) < uint32(aQ+ap) {
		aq = bu
		ar = ar + bt
		goto aY
	}
	goto aN
aO:
	base.MemoryCopy(m, bv+1, e+16, bw)
	goto aP
aQ:
	cE = Fn11765(m, f)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = cF
	goto aR
aS:
	C = 0
	goto D
aU:
	C = 0
	goto D
aV:
	aA = 0
	goto G
F:
	aA = base.B2i32(uint32(i) < uint32(i)) - base.B2i32(uint32(i) < uint32(i))
	goto G
aX:
	az = 1
	bH = bE - az
	if bH != 0 {
		ax = ax + az
		ay = ay + az
		bE = bH
		goto aW
	}
	goto F
ap:
	cP = Fn11765(m, e)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = cQ
	goto aq
ar:
	F = 0
	goto t
at:
	F = 0
	goto t
au:
	aJ = 0
	goto v
u:
	aJ = base.B2i32(uint32(j) < uint32(j)) - base.B2i32(uint32(j) < uint32(j))
	goto v
aw:
	aI = 1
	bU = bR - aI
	if bU != 0 {
		aG = aG + aI
		aH = aH + aI
		bR = bU
		goto av
	}
	goto u
ax:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c0 + 1
	goto ay
}
func Fn10889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, v, S, T, a1, a2, t, a3, b, f, U, l, a4, a5, a6 int32
	var V, W, a7, w, X, Y, a8, a9, p, u, D, Z, ba, aa, bb, q int32
	var E, bc, bd, be, ab, ac, F, ad, ae, bf, x, af, bg, ag, bh, ah int32
	var ai, i, bi, bj, y, aj, bk, ak, bl, h, bm, al, bn, bo, bp, bq int32
	var br, bs, bt, am, bu, an, bv, bw, ao, ap, aq, bx, ar, as, by, bz int32
	var bA, at, d, bB, bC, bD, z, au, av, aw, bE, ax, ay, bF, bG, bH int32
	var az, e, bI, g, bJ, bK, bL, G, bM, aA, bN, aB, bO, bP, bQ, bR int32
	var aC, bS, bT, bU, r, aD, bV, bW, bX, bY, bZ, b0, H, b1, b2, aE int32
	var b3, b4, aF, aG, aH, b5, b6, j, b7, aI, b8, b9, aJ, n, I, A int32
	var ca, J, K, s, aK, L, aL, N, aM, O, aN, aO, aP, P, cb, aQ int32
	var Q, aR, aS, B, cc, o, cd, C, ce, cf, cg, aT, ch, aU, ci, cj int32
	var ck, cl, cm, cn, co, aV, cp, aW, cq, cr, cs, aX, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, R, cF, aY, cG, aZ, cH, cI, cJ int32
	var a0 int32
	var cK int64
	_, _, _ = bo, bS, ce
	k = m.G0
	c = k + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if S&6 != 0 {
		goto q
	}
	switch S - 1 {
	case 0:
		goto r
	default:
		t = 0
	case 7:
		goto s
	}
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0+a3)))
	f = t
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if U != 7 {
		goto u
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if a4&4 == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a5 != 0 {
		goto v
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if V == 0-W {
		goto d
	}
	Fn11269(m, b, V+W, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if X != 0 {
		goto x
	}
	x = w
	af = w
y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg + (x - af)
d:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if cD&6 == 0 {
		goto h
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = l0 + cE
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if cF == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	cG = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cG - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		goto h
	}
	cH = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn11795(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
h:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = cJ + 28
z:
	m.G0 = c - -64
	return a0
q:
	t = l0 + v
	goto g
s:
	T = l0 + v
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if a1 != 0 {
		t = T
		goto g
	}
	Fn10097(m, v, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	t = 25636024
	goto g
r:
	t = v
	goto g
a:
	return 0
A:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	if z != 0 {
		goto B
	}
C:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if av == 10 {
		goto D
	}
	ax = f
	ay = av
E:
	switch ay&255 - 2 {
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
		az = 8710061
	}
U:
	e = az
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	Fn11871(m, 8681204, k+-48)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto d
V:
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	f = bC + 8
	goto t
W:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ap == 10 {
		goto X
	}
	ar = f
	as = ap
Y:
	switch as&255 - 2 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto ae
	case 6:
		goto af
	case 7:
		goto ag
	case 8, 9, 13, 15:
		goto ah
	case 10:
		goto ai
	case 11:
		goto aj
	case 12:
		goto ak
	case 14:
		goto al
	case 16:
		goto am
	case 17:
		goto an
	default:
		at = 8710061
	}
ao:
	d = at
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn11869(m, 0, 8681204, c)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto d
u:
	switch U - 8 {
	case 0:
		goto A
	default:
		goto W
	case 2:
		goto V
	}
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ag == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ah = 0
	ai = ag
	i = bh
ap:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bi&4 != 0 {
		goto aq
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	y = bj
	aj = i + 24
ar:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch bk {
	case 0:
		goto i
	default:
		h = i
	case 10:
		goto as
	}
n:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bm != 0 {
		goto at
	}
au:
	if y != 0 {
		goto av
	}
	bq = Fn11300(m, b, h)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto i
	}
	Fn10086(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bt == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bu - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto d
v:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a6&4 == 0 {
		goto m
	}
	goto w
x:
	Y = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = a8
	u = a9 + w<<(uint(Y)%32)
	D = w
	Z = X << (uint(Y) % 32)
aw:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	switch ba {
	case 0:
		ac = u
		F = D
		goto ax
	default:
		q = p
	case 10:
		goto ay
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if bc != 0 {
		goto az
	}
	ab = E
aA:
	cK = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = cK
	*(*int32)(unsafe.Add(a, uint32(u))) = ab
	ac = u + 16
	F = D + 1
ax:
	ad = 16
	ae = Z - ad
	if ae != 0 {
		p = p + ad
		u = ac
		D = F
		Z = ae
		goto aw
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	x = F
	af = bf
	goto y
ay:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bb != 1 {
		q = p
		goto o
	}
	q = aa + 8
	goto o
az:
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bd + 1
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = be
	goto aA
aq:
	y = ah
	aj = i + 16
	goto ar
i:
	ao = ai - 1
	if ao != 0 {
		ah = y
		ai = ao
		i = aj
		goto ap
	}
	goto d
as:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bl != 1 {
		h = i
		goto n
	}
	h = ak + 8
	goto n
at:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	bn = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bn + 1
	goto au
av:
	bo = Fn11285(m, b, y, h)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto i
am:
	at = 8704188
	goto ao
aa:
	d = 8779819
	goto c
Z:
	d = 8799752
	goto c
ah:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	d = 8493834
	goto c
al:
	d = 8894789
	goto c
ak:
	d = 8890053
	goto c
ae:
	d = 8414624
	goto c
aj:
	d = 8837936
	goto c
ai:
	d = 8838188
	goto c
ag:
	d = 8868385
	goto c
ad:
	d = 8757634
	goto c
ac:
	d = 8493975
	goto c
ab:
	d = 8459706
	goto c
af:
	by = *(*int32)(unsafe.Add(a, uint32(ar)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	d = bA + 16
	goto c
X:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	ar = aq + 8
	as = bx
	goto Y
aB:
	g = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, z, f, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if g == 0 {
		goto aC
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aD != 0 {
		goto aD
	}
aE:
	bW = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bX = m.T0[bW].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[52]))
	if bZ != 0 {
		goto e
	}
aF:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	H = m.T0[b0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[52]))
	if b2 != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aE != 0 {
		goto aG
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aG
	aH = aG
aH:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if b5 == 10 {
		goto aI
	}
	j = H
aJ:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if b7 != 0 {
		goto aK
	}
	aJ = aH
aL:
	if aJ&255 != 6 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+48))
	I = int32(*(*int8)(unsafe.Add(a, uint32(n)+16)))
	if 57 < I {
		C = n
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if I <= 47 {
		goto aM
	}
aN:
	J = n + 16
	K = k + -20
	s = 0
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	L = base.B2i32(aK == 45)
	aL = J + L
	N = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if base.B2i32(N == 48)&base.B2i32(2 <= uint32(A)) != 0 {
		o = s
		goto f
	}
	aM = A - L
	if 10 < aM {
		o = s
		goto f
	}
	if base.B2i32(aM == 10)&base.B2i32(51 <= N) != 0 {
		o = s
		goto f
	}
	O = N - 48
	*(*int32)(unsafe.Add(a, uint32(K))) = O
	if aK == 45 {
		goto aO
	}
	aN = 1
aP:
	if A != aN {
		goto aQ
	}
	B = O
aR:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cc == 45 {
		goto aS
	}
	if B < 0 {
		o = s
		goto f
	}
aT:
	o = 1
f:
	if o != 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	C = cd
j:
	ce = Fn11285(m, b, C, j)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if cg == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ch = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = ch - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aU != 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Fn9438(m, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
k:
	cv = *(*int32)(unsafe.Add(a, uint32(r)+16))
	m.T0[cv].(func(*base.Module, int32))(m, g)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, _consts[52]))
	if cx != 0 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto e
	}
	cB = *(*int32)(unsafe.Add(a, _consts[52]))
	if cB == 0 {
		goto aF
	}
e:
	Fn11459(m, g)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto d
B:
	au = *(*int32)(unsafe.Add(a, uint32(z)+256))
	if au != 0 {
		goto aB
	}
	goto C
S:
	az = 8704188
	goto U
G:
	e = 8779819
	goto b
F:
	e = 8799752
	goto b
N:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	e = 8493834
	goto b
R:
	e = 8894789
	goto b
Q:
	e = 8890053
	goto b
K:
	e = 8414624
	goto b
P:
	e = 8837936
	goto b
O:
	e = 8838188
	goto b
M:
	e = 8868385
	goto b
J:
	e = 8757634
	goto b
I:
	e = 8493975
	goto b
H:
	e = 8459706
	goto b
L:
	bF = *(*int32)(unsafe.Add(a, uint32(ax)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	e = bH + 16
	goto b
D:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	ax = aw + 8
	ay = bE
	goto E
aC:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if bK&6 == 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = l0 + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bM == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	bN = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bN - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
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
	bQ = *(*int32)(unsafe.Add(a, _consts[52]))
	if bQ == 0 {
		goto aU
	}
aV:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = bU
	goto z
aU:
	bR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bR
	aC = 0
	bS = Fn10001(m, aC, aC, 8586347, k+-32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto aV
aD:
	m.T0[aD].(func(*base.Module, int32))(m, g)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto aE
aW:
	aX = 0
	Fn11869(m, aX, 8760654, aX)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn11796(m, k+-16)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto e
aG:
	m.T0[aE].(func(*base.Module, int32, int32))(m, g, k+-16)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[52]))
	if b4 != 0 {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	switch aF - 4 {
	case 0, 2:
		aH = aF
		goto aH
	default:
		goto aW
	}
aI:
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	j = b6 + 8
	goto aJ
p:
	Fn11796(m, k+-16)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = Fn11300(m, b, j)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto k
	}
	Fn10086(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if co == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	cp = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cp - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	if aW != 0 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn11459(m, g)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto d
aK:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = b8 + 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	aJ = b9
	goto aL
aM:
	if I != 45 {
		C = n
		goto j
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if uint32((ca-58)&255) < 246 {
		C = n
		goto j
	}
	goto aN
aO:
	aN = 2
	goto aP
aQ:
	aO = L ^ -1 + A
	aP = O
	P = aL + 1
aX:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aQ = (cb - 48) & 255
	if 9 < uint32(aQ) {
		o = s
		goto f
	}
	Q = aP*10 + aQ
	*(*int32)(unsafe.Add(a, uint32(K))) = Q
	aR = 1
	aS = aO - aR
	if aS != 0 {
		aO = aS
		aP = Q
		P = P + aR
		goto aX
	}
	B = Q
	goto aR
aS:
	if B-1 < 0 {
		o = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0 - B
	goto aT
}
func Fn11564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, e, L, b, d, N, a6, a7, a8, a9, as, at, ba, bb, O, P int32
	var bc, au, Q, av, w, x, bd, aw, be, bf, ax, R, ay, S, y, bg int32
	var bh, bi, q, r, az, aA, T, U, V, bj, aB, W, f, bk, z, aC int32
	var A, aD, X, bl, bm, i, Y, bn, bo, Z, aE, aF, B, aG, C, aa int32
	var aH, h, ab, bp, bq, br, bs, ac, aI, u, ad, k, aJ, bt, D, ae int32
	var aK, aL, bu, bv, aM, af, bw, bx, l, aN, by, E, bz, n, aO, s int32
	var bA, g, j, F, bB, bC, bD, bE, bF, ag, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, o, bO, aP, bP, bQ, bR, G, bS, aQ, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, aR, aS, b3, ah, b4, b5, b6, b7, b8, ai, b9 int32
	var aT, aU, ca, aj, cb, cc, cd, ce, cf, ak, cg, ch, ci, aV, t, aW int32
	var cj, aX, ck, al, aY, cl, cm, am, an, cn, aZ, ao, a0, H, I, co int32
	var a1, cp, cq, a2, ap, a3, aq, J, cr, cs, ct, cu, cv, ar, cw, cx int32
	var p, cy, cz, cA, K, cB, a4, cC, cD, cE, a5, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, c int32
	_, _, _ = ba, cl, cJ
	v = m.G0
	e = v + -64
	m.G0 = e
	L = 25636040
	b = l0
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if l3 == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d != a6 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = a7
	ad = a8
F:
	if 16 <= u {
		n = ad
		aO = u
		goto n
	}
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto f
	}
	k = ad
o:
	aJ = 0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if bt&2 != 0 {
		c = aJ
		goto a
	}
	D = 1
	ae = *(*int32)(unsafe.Add(a, _consts[103]))
	if ae == 0 {
		l = D
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if aK == 0 {
		l = D
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	if aL == 0 {
		l = D
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	if bu != bv {
		l = D
		goto d
	}
	aM = 0
	af = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if af == b {
		l = aM
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if bw&-1073741824 == 1073741824 {
		goto G
	}
H:
	l = 1
d:
	if l != 0 {
		c = aJ
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	by = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if by&33554431 != 0 {
		n = k
		aO = aN
		goto n
	}
	E = b + aN
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bz != 0 {
		goto I
	}
	g = 0
	j = E
	F = E + 8
J:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+200))
	if bC == 0 {
		goto p
	}
	bD = Fn11547(m, b, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if bF&1 != 0 {
		goto p
	}
	ag = 0
	if g == ag {
		c = ag
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bG&1 == 0 {
		c = ag
		goto a
	}
p:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bH) < 1073741824 {
		goto q
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if bI&4 == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+200))
	if bK != 0 {
		goto K
	}
	aP = Fn11492(m, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	if aP != 0 {
		b = aP
		goto c
	}
	c = L
a:
	m.G0 = e - -64
	return c
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if a5&8192 != 0 {
		goto M
	}
	if a5&32768 != 0 {
		goto r
	}
	cG = Fn11558(m, b, l1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	if cG != 0 {
		goto r
	}
	c = 25636040
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(K))) = a4 | 1
	cC = Fn11564(m, p, l1, l2, l3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = cE & -2
	c = cC
	goto a
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t != 0 {
		goto O
	}
P:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+200))
	if cs != 0 {
		goto Q
	}
R:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(cw) < 1073741824 {
		goto L
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ar)+200))
	p = Fn11492(m, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	if p == 0 {
		goto S
	}
	if cx == 0 {
		b = p
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+19)))
	if cA&64 == 0 {
		b = p
		goto c
	}
	K = Fn11547(m, p, l1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a4&1 != 0 {
		b = p
		goto c
	}
	goto N
i:
	if l3 == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto e
f:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+200))
	if ci != 0 {
		goto T
	}
	aV = 25636040
U:
	c = aV
	goto a
s:
	if N != 0 {
		goto f
	}
	Fn11544(m, q, d, l1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	goto f
g:
	c = 0
	goto a
V:
	if n == 0 {
		goto W
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aT&7296 == 0 {
		goto X
	}
	if aT&128 != 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, _consts[104]))
	if aU == 0 {
		goto Y
	}
	aj = aU
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aj == cb {
		goto aa
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if cc&8 == 0 {
		goto ab
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+20))
	cf = Fn11543(m, ce, aj)
	a = m.M
	ak = cf
t:
	if ak != 0 {
		c = s
		goto a
	}
	goto g
n:
	s = b + aO
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bA != 0 {
		goto V
	}
	g = n
	j = s
	F = s + 8
	goto J
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if a9 != 0 {
		goto ac
	}
ad:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bg != 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bh == 0 {
		goto i
	}
	if N != 0 {
		goto f
	}
	Fn11541(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	goto f
ae:
	q = *(*int32)(unsafe.Add(a, uint32(y)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if r&14 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, _consts[104]))
	if az == 0 {
		goto af
	}
	f = az
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bk == f {
		goto j
	}
	if r&8 != 0 {
		goto ah
	}
ai:
	if r&4 != 0 {
		goto aj
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if f == 0 {
		goto ak
	}
	aE = 1
	if Z == f {
		aa = aE
		goto u
	}
	aF = Z
al:
	B = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if B != 0 {
		goto am
	}
an:
	if B != 0 {
		aa = aE
		goto u
	}
	aG = f
ao:
	C = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if Z != C {
		goto ap
	}
aq:
	aa = base.B2i32(C != 0)
u:
	aH = aa
ar:
	if aH == 0 {
		goto s
	}
j:
	h = q
	ab = r
v:
	if ab&16 != 0 {
		goto as
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if br != 0 {
		goto at
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bs&33554431 != 0 {
		goto au
	}
	ac = 0
av:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if l3 != 0 {
		goto aw
	}
ax:
	u = aI
	ad = ac
	goto F
ac:
	as = d + 88
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if at == 0 {
		goto ay
	}
	O = at
az:
	P = *(*int32)(unsafe.Add(a, uint32(as)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = *(*int32)(unsafe.Add(a, uint32(P+(bc|O)<<2)))
	if au == -1 {
		goto aA
	}
	Q = au + P
	av = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if av == l1 {
		S = Q
		goto w
	}
	w = Q
	x = av
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bd != O {
		goto k
	}
	if x == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aw != be {
		goto k
	}
	bf = Fn27942(m, x+16, l1+16, aw)
	a = m.M
	if bf == 0 {
		S = w
		goto w
	}
k:
	ax = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ax == -1 {
		goto aC
	}
	R = ax + P
	ay = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if ay != l1 {
		w = R
		x = ay
		goto aB
	}
	S = R
w:
	y = S
x:
	if y != 0 {
		goto ae
	}
	goto ad
ay:
	ba = Fn11765(m, l1)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = bb
	goto az
aA:
	y = 0
	goto x
aC:
	y = 0
	goto x
b:
	return 0
af:
	aA = *(*int32)(unsafe.Add(a, _consts[103]))
	if aA != 0 {
		goto aD
	}
aE:
	W = 0
y:
	f = W
	goto ag
aD:
	T = aA
aF:
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if U != 0 {
		goto aG
	}
aH:
	aB = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if aB != 0 {
		T = aB
		goto aF
	}
	goto aE
aG:
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bj != 1 {
		W = V
		goto y
	}
	if V != 0 {
		W = V
		goto y
	}
	goto aH
ah:
	z = 0
	if f == z {
		i = z
		goto h
	}
	if f == d {
		i = z
		goto h
	}
	aC = d
aI:
	A = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if A != 0 {
		goto aJ
	}
aK:
	if A == 0 {
		i = z
		goto h
	}
	aD = Fn11323(m, f+88, l1)
	a = m.M
	if aD == 0 {
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(aD)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if bl&4 == 0 {
		goto z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if bm == f {
		i = X
		goto h
	}
z:
	i = 0
h:
	if i != 0 {
		goto aL
	}
aM:
	if r&1 != 0 {
		goto j
	}
	goto ai
aJ:
	if f != A {
		aC = A
		goto aI
	}
	goto aK
aL:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if r&16 != 0 {
		h = i
		ab = Y
		goto v
	}
	if Y&16 == 0 {
		h = i
		ab = Y
		goto v
	}
	goto aM
aj:
	bn = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bn != d {
		goto i
	}
	goto s
ak:
	aH = 0
	goto ar
am:
	if f != B {
		aF = B
		goto al
	}
	goto an
ap:
	if C != 0 {
		aG = C
		goto ao
	}
	goto aq
as:
	if N != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bp
	Fn11863(m, 8, 8968118, v+-16)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	goto e
at:
	if l3 == 0 {
		k = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	k = h
	goto o
au:
	ac = h
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	goto ax
G:
	bx = Fn11489(m, af)
	a = m.M
	if bx == b {
		l = aM
		goto d
	}
	goto H
I:
	c = E
	goto a
q:
	if l2 == 2 {
		goto aN
	}
	if g == 0 {
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aR&7296 != 0 {
		goto aO
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if b9&33554431 == 0 {
		goto A
	}
	c = j
	goto a
aP:
	if bN&1 == 0 {
		b = o
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+19)))
	if bR&64 == 0 {
		b = o
		goto c
	}
	G = Fn11547(m, o, l1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aQ&1 != 0 {
		b = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aQ | 1
	bT = Fn11564(m, o, l1, l2, l3)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bV & -2
	c = bT
	goto a
K:
	bL = Fn11547(m, b, l1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bL)))
	o = Fn11492(m, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if o != 0 {
		goto aP
	}
	c = L
	goto a
aN:
	if g != 0 {
		goto aQ
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b0
	Fn11863(m, 2, 9032131, v+-48)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b2 != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	c = j
	goto a
aQ:
	bW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bX
	Fn11869(m, 0, 8656385, v+-32)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	c = 25636040
	goto a
aR:
	c = j
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	c = j
	goto a
aO:
	if aR&128 != 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, _consts[104]))
	if aS == 0 {
		goto aS
	}
	ah = aS
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if ah == b4 {
		goto aU
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if b5&8 == 0 {
		goto aV
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	b8 = Fn11543(m, b7, ah)
	a = m.M
	ai = b8
B:
	if ai != 0 {
		c = j
		goto a
	}
	goto g
aS:
	b3 = Fn10026(m)
	a = m.M
	ah = b3
	goto aT
aU:
	ai = 1
	goto B
aV:
	ai = 0
	goto B
W:
	c = s
	goto a
X:
	c = s
	goto a
Y:
	ca = Fn10026(m)
	a = m.M
	aj = ca
	goto Z
aa:
	ak = 1
	goto t
ab:
	ak = 0
	goto t
T:
	aV = 0
	goto U
O:
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 2 <= uint32(aW) {
		goto aW
	}
	al = t
aX:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aY == 0 {
		goto aY
	}
	am = aY
aZ:
	an = *(*int32)(unsafe.Add(a, uint32(al)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(an+(cn|am)<<2)))
	if aZ == -1 {
		goto a0
	}
	ao = aZ + an
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if a0 == l1 {
		aq = ao
		goto C
	}
	H = ao
	I = a0
a1:
	co = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if co != am {
		goto l
	}
	if I == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a1 != cp {
		goto l
	}
	cq = Fn27942(m, I+16, l1+16, a1)
	a = m.M
	if cq == 0 {
		aq = H
		goto C
	}
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if a2 == -1 {
		goto a2
	}
	ap = a2 + an
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	if a3 != l1 {
		H = ap
		I = a3
		goto a1
	}
	aq = ap
C:
	J = aq
D:
	if J != 0 {
		c = J
		goto a
	}
	goto P
aW:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if cj&64 == 0 {
		goto a3
	}
a4:
	aX = Fn11278(m, t)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	al = aX
	goto aX
a3:
	*(*int32)(unsafe.Add(a, uint32(t))) = aW - 1
	goto a4
aY:
	cl = Fn11765(m, l1)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = cm
	goto aZ
a0:
	J = 0
	goto D
a2:
	J = 0
	goto D
Q:
	ct = Fn11547(m, b, l1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if cv&1 == 0 {
		c = 0
		goto a
	}
	goto R
S:
	c = L
	goto a
M:
	Fn11557(m, ar, l1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	c = 25636040
	goto a
r:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cI == 0 {
		goto a5
	}
a6:
	if l2 == 2 {
		goto a7
	}
E:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cP = Fn11283(m, cO, l1, 25636024)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	c = cP
	goto a
a5:
	cJ = Fn11534(m, b)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	goto a6
a7:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	Fn11863(m, 2, 9032131, e)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	goto E
	goto E
}
func Fn12851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, b, q, O, P, f, d, r, Q, R, s, j, t, u, S int32
	var v, T, w, x, U, V, W, X, y, k, z, A, B, l, C, D int32
	var g, Y, E, Z, aa, F, ab, c, e, ac, ad, ae, af, ag, ah, G int32
	var n, o, H, I, p, J, ai, K, h, i, aj int32
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto n
	}
	if l1 == 0 {
		goto o
	}
	b = l1
p:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	switch q - 4 {
	case 0, 16:
		goto q
	default:
		G = q
		n = 0
	}
r:
	o = G + 1
	if 21 < uint32(o) {
		h = n
		goto b
	}
	if o != 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I != 0 {
		b = I
		goto p
	}
	i = -1
d:
	aj = m.G0
	m.G0 = aj + 32
	return i
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i = -1
	goto d
b:
	i = h
	goto d
i:
	h = 0
	goto b
t:
	p = H
u:
	J = Fn12851(m, l0, p)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto j
	}
	if J != 0 {
		h = J
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if K != 0 {
		p = K
		goto u
	}
	goto i
q:
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < 0 {
		goto v
	}
	f = -1
	if b == 0 {
		c = f
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != 4 {
		goto w
	}
	if d&192 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s == 0 {
		goto e
	}
	j = s
x:
	t = Fn12862(m, j)
	a = m.M
	if t == 1 {
		goto y
	}
	if t != 0 {
		goto e
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	x = S&-193 | 128
z:
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(x)
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U != 0 {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = base.B2i32(V != 0)
c:
	ac = m.G0
	m.G0 = ac + 32
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if ad&64 == 0 {
		goto k
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if ae == 65511 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	af = Fn12863(m, l0, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto j
	}
	i = af
	goto d
v:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = c
	goto c
f:
	c = 1
	goto a
l:
	ab = F | 64
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(ab)
	goto f
g:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	F = aa
	goto l
m:
	Z = E | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(Z)
	e = 0
	goto c
h:
	switch g {
	case 0:
		goto B
	case 1:
		goto g
	default:
		c = g
		goto a
	}
C:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == 0 {
		c = f
		goto a
	}
	l = B
D:
	C = Fn12862(m, l)
	a = m.M
	if C != 1 {
		g = C
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if D != 0 {
		l = D
		goto D
	}
	goto g
E:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if W == 65516 {
		goto f
	}
	X = 65516
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(X)
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y == 0 {
		c = f
		goto a
	}
	k = y
F:
	z = Fn12862(m, k)
	a = m.M
	if z != 1 {
		g = z
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if A != 0 {
		k = A
		goto F
	}
	goto g
w:
	if d&64 != 0 {
		goto f
	}
	if d&128 != 0 {
		goto G
	}
	switch r + 1 {
	case 0:
		goto H
	case 1, 4:
		F = d
		goto l
	case 2, 3, 6, 7, 8, 9, 10, 20:
		E = d
		goto m
	default:
		c = f
		goto a
	case 11, 15, 16, 17, 18, 19, 21:
		goto C
	case 12, 13, 14:
		goto E
	}
G:
	e = 0
	goto c
H:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	R = Fn12862(m, Q)
	a = m.M
	g = R
	goto h
I:
	v = 128
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if T&v != 0 {
		goto J
	}
	w = 64
K:
	x = w
	goto z
y:
	u = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if u != 0 {
		j = u
		goto x
	}
	goto I
J:
	w = v
	goto K
A:
	e = 0
	goto c
B:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	E = Y
	goto m
k:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	G = ah
	n = e
	goto r
j:
	return 0
s:
	if int32(1)<<(uint(o)%32)&1050622 != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H != 0 {
		goto t
	}
	h = n
	goto b
}
func Fn12863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, aL, aM, b, I, aN, aO, k, e, J, aP, aQ, K, q, L, N int32
	var aR, O, aS, P, Q, aT, aU, aV, aW, R, r, S, T, U, s, V int32
	var W, l, aX, X, aY, aZ, Y, a0, d, f, a1, a2, a3, a4, a5, Z int32
	var g, a6, a7, aa, a8, t, u, a9, ba, ab, bb, v, bc, ac, bd, ad int32
	var be, bf, bg, bh, bi, ae, af, bj, bk, bl, bm, bn, bo, ag, bp, bq int32
	var br, ah, h, bs, bt, ai, bu, w, x, bv, bw, aj, bx, y, by, bz int32
	var ak, bA, bB, bC, bD, bE, bF, bG, al, am, an, z, bH, bI, ao, bJ int32
	var ap, bK, bL, bM, bN, bO, n, bP, aq, A, bQ, bR, ar, bS, as, bT int32
	var bU, bV, bW, bX, bY, at, au, B, bZ, b0, av, C, aw, D, b1, b2 int32
	var ax, b3, o, E, b4, b5, b6, b7, b8, b9, ay, ca, F, i, az, cb int32
	var cc, cd, ce, cf, cg, G, aA, aB, aC, aD, aE, H, aF, ch, aG, p int32
	var ci, cj, aH, ck, cl, cm, cn, co, aI, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, aJ, cy, cz, aK, cA, cB, c, cC int32
	_, _, _, _, _, _, _, _, _, _, _, _ = a9, bv, bH, bL, bQ, bU, bZ, b1, b5, cf, cm, cp
	j = 0
	aL = m.G0
	m.G0 = aL - 32
	aM = m.G0
	if aM < j {
		goto q
	}
	if l1 == 0 {
		goto r
	}
	b = l1
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	switch I + 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2, 3, 6, 7, 8, 9, 10, 20:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 11, 12, 13, 14, 19:
		goto y
	case 15:
		goto z
	case 16:
		goto A
	case 17:
		goto B
	case 18:
		goto C
	case 21:
		goto D
	default:
		p = j
	}
e:
	c = p
b:
	cC = m.G0
	m.G0 = cC + 32
	return c
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c = -1
	goto b
j:
	cA = Fn12851(m, l0, b)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aK
	c = cA
	goto b
v:
	aJ = 0
	cy = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[105])))
	Fn12845(m, l0, aJ, 1, 9311381, cy, aJ)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	c = 0
	goto b
u:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	cw = Fn12811(m, cu, cv, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = cw
	c = 0
	goto b
w:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aH = Fn12811(m, ci, cj, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aH
	cl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cm = Fn12863(m, l0, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	cp = Fn12805(m, co, aI, aI, 8435960)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	cs = Fn12811(m, cr, aH, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = cs
	c = 0
	goto b
y:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE == 0 {
		goto E
	}
	H = aE
F:
	aF = Fn12863(m, l0, H)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if aF != 0 {
		p = aF
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if aG != 0 {
		H = aG
		goto F
	}
	c = 0
	goto b
C:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ay != 0 {
		goto G
	}
	aB = j
H:
	aC = aB
	aD = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aC
	c = aD
	goto b
B:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if at == 0 {
		goto J
	}
	B = at
K:
	bZ = Fn12863(m, l0, B)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if av != 0 {
		B = av
		goto K
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aw == 0 {
		o = C
		E = C
		goto k
	}
	D = aw
L:
	b1 = Fn12863(m, l0, D)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if ax != 0 {
		D = ax
		goto L
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	o = C
	E = b3
k:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	b5 = Fn12811(m, b4, E, o)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	b8 = Fn12811(m, b7, o, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = b8
	c = 0
	goto b
A:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	n = Fn12811(m, bN, bO, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = n
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aq != 0 {
		goto M
	}
	as = n
N:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bU = Fn12811(m, bT, as, n)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bX = Fn12811(m, bW, n, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bX
	c = 0
	goto b
z:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an != 0 {
		goto O
	}
	ap = am
P:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bL = Fn12811(m, bK, am, ap)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c = 0
	goto b
Q:
	c = -1
	goto b
t:
	al = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if al != 0 {
		b = al
		goto s
	}
	goto Q
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ae == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bl = Fn12808(m, ae, bj, 0, af, bk, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = bl
l:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if bn&64 == 0 {
		goto R
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if bp == 65511 {
		aK = ag
		goto j
	}
	bq = 65511
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bq)
	br = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = Fn12796(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = h
	if h == 0 {
		p = -1
		goto e
	}
	if h != 0 {
		goto S
	}
T:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ai == 0 {
		goto U
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	w = bu
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = w
	if ah != 0 {
		goto W
	}
	y = w
X:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if by == 0 {
		goto m
	}
	if y == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 2
m:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ak = Fn12815(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	bB = Fn12791(m, ak)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		goto Y
	}
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Fn12800(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = br
	c = 0
	goto b
D:
	aN = m.G0
	m.G0 = aN - 32
	aO = m.G0
	if aO < 0 {
		goto aa
	}
	k = -1
	if b == 0 {
		d = k
		goto c
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J != 4 {
		goto ab
	}
	if e&192 != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K == 0 {
		goto f
	}
	q = K
ac:
	L = Fn12862(m, q)
	a = m.M
	if L == 1 {
		goto ad
	}
	if L != 0 {
		goto f
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	Q = aR&-193 | 128
ae:
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(Q)
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aT != 0 {
		goto af
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = base.B2i32(aU != 0)
d:
	a1 = m.G0
	m.G0 = a1 + 32
	if f != 1 {
		goto ag
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if a2 == 65511 {
		goto ah
	}
	a3 = 65511
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = Fn12796(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = g
	if g == 0 {
		p = -1
		goto e
	}
	if g != 0 {
		goto ai
	}
aj:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aa == 0 {
		goto ak
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	t = a8
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = t
	if Z != 0 {
		goto am
	}
	v = t
an:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if bc == 0 {
		goto n
	}
	if v == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 2
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ac != 0 {
		goto ao
	}
	ad = -1
ap:
	if ad != 0 {
		goto aq
	}
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Fn12800(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = a5
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = a4
	c = 0
	goto b
aa:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = d
	goto d
g:
	d = 1
	goto c
o:
	a0 = Y | 64
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(a0)
	goto g
h:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	Y = aZ
	goto o
p:
	aY = X | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(aY)
	f = 0
	goto d
i:
	switch l {
	case 0:
		goto as
	case 1:
		goto h
	default:
		d = l
		goto c
	}
at:
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if U == 0 {
		d = k
		goto c
	}
	s = U
au:
	V = Fn12862(m, s)
	a = m.M
	if V != 1 {
		l = V
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if W != 0 {
		s = W
		goto au
	}
	goto h
av:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if aV == 65516 {
		goto g
	}
	aW = 65516
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(aW)
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if R == 0 {
		d = k
		goto c
	}
	r = R
aw:
	S = Fn12862(m, r)
	a = m.M
	if S != 1 {
		l = S
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if T != 0 {
		r = T
		goto aw
	}
	goto h
ab:
	if e&64 != 0 {
		goto g
	}
	if e&128 != 0 {
		goto ax
	}
	switch J + 1 {
	case 0:
		goto ay
	case 1, 4:
		Y = e
		goto o
	case 2, 3, 6, 7, 8, 9, 10, 20:
		X = e
		goto p
	default:
		d = k
		goto c
	case 11, 15, 16, 17, 18, 19, 21:
		goto at
	case 12, 13, 14:
		goto av
	}
ax:
	f = 0
	goto d
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aQ = Fn12862(m, aP)
	a = m.M
	l = aQ
	goto i
az:
	O = 128
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
	if aS&O != 0 {
		goto aA
	}
	P = 64
aB:
	Q = P
	goto ae
ad:
	N = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if N != 0 {
		q = N
		goto ac
	}
	goto az
aA:
	P = O
	goto aB
af:
	f = 0
	goto d
as:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	X = aX
	goto p
ag:
	c = 0
	goto b
ah:
	c = 0
	goto b
a:
	return 0
ai:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = a7 | 1
	goto aj
ak:
	t = 0
	goto al
am:
	u = Z
aC:
	a9 = Fn12863(m, l0, u)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if ab != 0 {
		u = ab
		goto aC
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	v = bb
	goto an
ao:
	bd = Fn12795(m, ac)
	a = m.M
	ad = bd
	goto ap
aq:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bf = Fn12815(m, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	goto ar
R:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aK = bo
	goto j
S:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = bt | 1
	goto T
U:
	w = 0
	goto V
W:
	x = ah
aD:
	bv = Fn12863(m, l0, x)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if aj != 0 {
		x = aj
		goto aD
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	y = bx
	goto X
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12801(m, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto Z
O:
	z = an
aE:
	bH = Fn12863(m, l0, z)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if ao != 0 {
		z = ao
		goto aE
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ap = bJ
	goto P
M:
	A = aq
aF:
	bQ = Fn12863(m, l0, A)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if ar != 0 {
		A = ar
		goto aF
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	as = bS
	goto N
J:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	o = au
	E = au
	goto k
G:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	F = ay
	i = j
aG:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = ca
	az = Fn12863(m, l0, F)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if az != 0 {
		aC = i
		aD = az
		goto I
	}
	if i == 0 {
		goto aH
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	cf = Fn12811(m, cd, ce, i)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	G = i
aI:
	aA = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if aA != 0 {
		F = aA
		i = G
		goto aG
	}
	aB = G
	goto H
aH:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	G = cc
	goto aI
E:
	c = 0
	goto b
}
func Fn13302(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	if b != 0 {
		goto l
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = h
	I = d + 65526
	if 10 <= h {
		goto p
	}
	by = int32(int64(H) | int64(I<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(by)
	i = h + 7
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = i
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
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	Q = j
	k = aZ
x:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	S = int32(int64(a0) | int64(R<<(uint(k)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(S)
	t = int32(*(*uint16)(unsafe.Add(a, uint32(P)+2)))
	if 16-t < k {
		goto y
	}
	u = k + t
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = u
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
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))))
	*(*uint8)(unsafe.Add(a, uint32(V+a2))) = uint8(a3)
	W = 16
	X = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	a4 = int32(uint32(R) >> (uint(W-X) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(a4)
	u = X + t - W
	goto z
l:
	if r == b {
		goto A
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	Z = L + b<<2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	ab = int32(int64(a5) | int64(aa<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(ab)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+2)))
	if 16-v < c {
		goto B
	}
	w = v + c
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = w
	l = w
	ah = d
D:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	x = int32(int64(ba) | int64(ai<<(uint(l)%32)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-y < l {
		goto E
	}
	f = y + l
	z = x
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = f
	A = ah + 65533
	if 15 <= f {
		goto G
	}
	bi = int32(int64(z) | int64(A<<(uint(f)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(bi)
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
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))))
	*(*uint8)(unsafe.Add(a, uint32(ae+a7))) = uint8(a8)
	af = 16
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	a9 = int32(uint32(aa) >> (uint(af-ag) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(a9)
	w = v + ag - af
	goto C
E:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(x)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aj + ak
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aj+bb))) = uint8(x)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = al + ak
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))))
	*(*uint8)(unsafe.Add(a, uint32(al+bc))) = uint8(bd)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	an = 16
	f = y + am - an
	z = int32(uint32(ai) >> (uint(an-am) % 32))
	goto F
G:
	ao = int32(int64(z) | int64(A<<(uint(f)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ap + aq
	be = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ap+be))) = uint8(ao)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar + aq
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))))
	*(*uint8)(unsafe.Add(a, uint32(ar+bf))) = uint8(bg)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	bh = int32(uint32(A&65535) >> (uint(16-as) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(bh)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = g
	E = d + 65534
	if 14 <= g {
		goto J
	}
	bq = int32(int64(D) | int64(E<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(bq)
	i = g + 3
	goto a
H:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(B)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = av + aw
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(av+bj))) = uint8(B)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ax + aw
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))))
	*(*uint8)(unsafe.Add(a, uint32(ax+bk))) = uint8(bl)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	az = 16
	g = C + ay - az
	D = int32(uint32(au) >> (uint(az-ay) % 32))
	goto I
J:
	aA = int32(int64(D) | int64(E<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB + aC
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aB+bm))) = uint8(aA)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aD + aC
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))))
	*(*uint8)(unsafe.Add(a, uint32(aD+bn))) = uint8(bo)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	bp = int32(uint32(E&65535) >> (uint(16-aE) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(bp)
	i = aE - 13
	goto a
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(F)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aG + aH
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aG+br))) = uint8(F)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aI + aH
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))))
	*(*uint8)(unsafe.Add(a, uint32(aI+bs))) = uint8(bt)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	aK = 16
	h = G + aJ - aK
	H = int32(uint32(aF) >> (uint(aK-aJ) % 32))
	goto o
p:
	aL = int32(int64(H) | int64(I<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aM + aN
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aM+bu))) = uint8(aL)
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aO + aN
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[108]))))
	*(*uint8)(unsafe.Add(a, uint32(aO+bv))) = uint8(bw)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	bx = int32(uint32(I&65535) >> (uint(16-aP) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[107]))) = uint16(bx)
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
func Fn13976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, bc, b, q, bd, V, be, bf, W, bg, r, X, Y, Z, aa, bh int32
	var bi, bj, A, bk, f, B, bl, bm, bn, bo, ab, bp, bq, br, bs, ac int32
	var bt, bu, C, bv, ad, ae, af, ag, bw, bx, by, bz, bA, bB, ah, bC int32
	var D, ai, bD, bE, aj, ak, al, am, bF, bG, E, bH, bI, bJ, bK, an int32
	var bL, bM, bN, ao, bO, ap, aq, ar, bP, bQ, F, bR, G, bS, bT, as int32
	var j, s, bU, bV, H, bW, at, bX, bY, I, bZ, e, k, b0, b1, t int32
	var u, au, l, J, b2, av, b3, aw, b4, v, K, b5, ax, b6, b7, ay int32
	var b8, b9, ca, cb, cc, cd, az, ce, aA, g, cf, aB, aC, n, i, aD int32
	var aE, cg, aF, ch, aG, ci, L, N, cj, aH, aI, aJ, aK, O, P, aL int32
	var ck, Q, aM, R, aN, aO, h, o, aP, aQ, aR, cl, cm, aS, aT, cn int32
	var aU, co, aV, aW, cp, aX, cq, S, w, cr, aY, cs, aZ, a0, a1, a2 int32
	var x, y, a3, ct, cu, T, a4, p, a5, a6, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, U, cE, cF, cG, cH, cI, cJ, cK, a7, cL, cM, a8, cN int32
	var cO, a9, cP, ba, c, d, cQ, cR, cS, cT, cU int32
	var cV, cW, bb, cX, cY int64
	_ = cR
	z = 0
	bc = m.G0
	b = bc - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = z
	q = Fn15015(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	if q == V {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+668))
	if Y != 0 {
		f = Y
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(X)+672))
	if Z != 0 {
		goto n
	}
o:
	Fn14959(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn14960(m, 8987079, 456, 8404321)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	A = 0
	Fn13931(m, l0, 80, 786691, A, A)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c = 0
	d = A
b:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	cR = Fn14230(m, cQ)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 0
	Fn15016(m, q)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn15841(m, c, 8987079, 598)
	a = m.M
	cU = m.ExcPending
	if cU == 0 {
		m.G0 = b + 272
		return d
	}
a:
	return 0
m:
	Fn14959(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn14960(m, 8987079, 450, 8404321)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	W = 0
	Fn13931(m, l0, 80, 524294, W, W)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c = 0
	d = z
	goto b
h:
	B = 0
	bl = Fn13424(m, f, B, r)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto p
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+116))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+40)))
	if bs&2 != 0 {
		goto q
	}
	by = Fn13639(m, l0, f)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn14960(m, 8987079, 479, 8404321)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ah = 0
	Fn13931(m, l0, 80, 333, ah, ah)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	c = 0
	d = B
	goto b
n:
	aa = Fn16834(m, Z)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if aa != 0 {
		f = aa
		goto h
	}
	goto o
p:
	Fn14959(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn14960(m, 8987079, 462, 8404321)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ab = 0
	Fn13931(m, l0, 47, 220, ab, ab)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c = 0
	d = B
	goto b
e:
	ba = 0
	c = ba
	d = ba
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	ai = b + 268
	if D != 0 {
		goto r
	}
s:
	al = 0
t:
	am = al
u:
	if am == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+116))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+40)))
	if bK&2 != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if an == 64 {
		goto w
	}
	ao = an
x:
	if ao != 128 {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if bO != 980 {
		goto f
	}
j:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap + aq
	e = ap
	k = aq
y:
	b0 = Fn13975(m, l0, b+96, b+260, b+264)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		goto e
	}
	t = b + 32
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = 8668689
	u = b + 52
	au = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if au != 0 {
		goto z
	}
	v = u
A:
	K = b + 12
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 0
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(K))) = bb
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = b5
	cX = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(v))) = cY
	ax = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ax != 0 {
		goto B
	}
	ay = 0
C:
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+672))
	ca = Fn15478(m, q, b+92, ay, b8, b9, f, b+32)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca <= 0 {
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aA-979) < 2 {
		goto k
	}
	if aA == 811 {
		goto k
	}
	p = 0
	a5 = k
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	if a6 == 0 {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if cv != 912 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cx = Fn16395(m, cw, 6)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if 0 < cx {
		goto F
	}
G:
	Fn14959(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn14960(m, 8987079, 565, 8404321)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	U = 0
	Fn13931(m, l0, 80, 524294, U, U)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	c = p
	d = U
	goto b
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ac) <= 1 {
		goto H
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	af = 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad + af
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac - af
	ag = 8
	bw = Fn13643(m, l0, (ae<<(uint(ag)%32)|int32(uint32(ae)>>(uint(ag)%32)))&65535, f)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if 0 < bw {
		goto i
	}
	goto e
H:
	Fn14959(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn14960(m, 8987079, 470, 8404321)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	C = 0
	Fn13931(m, l0, 50, 240, C, C)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c = 0
	d = C
	goto b
l:
	if ai == 0 {
		al = 1
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak
	am = 1
	goto u
r:
	bD = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bD == 0 {
		goto I
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aj = Fn13430(m, r, bE)
	a = m.M
	if aj != 0 {
		ak = aj
		goto l
	}
	goto s
I:
	ak = 0
	goto l
v:
	Fn14959(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn14960(m, 8987079, 484, 8404321)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 80, 786691, E, E)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c = 0
	d = E
	goto b
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ar) <= 1 {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	as = 2
	j = ar - as
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1))) = G + as
	s = bS | bT<<8
	if uint32(j) < uint32(s) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j - s
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at + s
	if s == j {
		e = j
		k = at
		goto y
	}
	Fn14959(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14960(m, 8987079, 517, 8404321)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	I = 0
	Fn13931(m, l0, 50, 159, I, I)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	c = 0
	d = I
	goto b
w:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if bL == 811 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if bM == 979 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = bN
	goto x
J:
	Fn14959(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn14960(m, 8987079, 508, 8404321)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	F = 0
	Fn13931(m, l0, 50, 159, F, F)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	c = 0
	d = F
	goto b
K:
	Fn14959(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn14960(m, 8987079, 513, 8404321)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	H = 0
	Fn13931(m, l0, 50, 159, H, H)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	c = 0
	d = H
	goto b
z:
	l = b + 12
	J = Fn15109(m, au)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	av = 0
	if J == av {
		aw = av
		goto L
	}
	b3 = Fn27955(m, J)
	a = m.M
	aw = b3
L:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = 8445505
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = b4
	cV = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(u))) = cW
	v = b + 72
	goto A
B:
	b6 = Fn15109(m, ax)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ay = b6
	goto C
D:
	Fn14959(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn14960(m, 8987079, 543, 8404321)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	az = 0
	Fn13931(m, l0, 80, 524294, az, az)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	c = 0
	d = 0
	goto b
k:
	g = Fn15838(m, e, 8987079, 552)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	if k != 0 {
		goto M
	}
	R = int32(uint32(e) >> 1)
	if R == 0 {
		goto c
	}
	aN = R & 3
	aO = g + e
	if 8 <= uint32(e) {
		goto N
	}
	a1 = g
	a2 = aO
O:
	x = a1
	y = a2 - 1
	a3 = aN
P:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cu)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ct)
	T = 1
	a4 = a3 - T
	if a4 != 0 {
		x = x + T
		y = y - T
		a3 = a4
		goto P
	}
c:
	p = g
	a5 = g
	goto E
M:
	if e == 0 {
		goto c
	}
	aB = e & 3
	aC = g + e
	if 4 <= uint32(e) {
		goto Q
	}
	aJ = aC
	aK = k
R:
	O = aJ - 1
	P = aK
	aL = aB
S:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ck)
	Q = 1
	aM = aL - Q
	if aM != 0 {
		O = O - Q
		P = P + Q
		aL = aM
		goto S
	}
	goto c
Q:
	n = aC
	i = k
	aD = e & -4
T:
	aE = 1
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(n-aE))) = uint8(cg)
	aF = 2
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i+aE))))
	*(*uint8)(unsafe.Add(a, uint32(n-aF))) = uint8(ch)
	aG = 3
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i+aF))))
	*(*uint8)(unsafe.Add(a, uint32(n-aG))) = uint8(ci)
	L = 4
	N = n - L
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i+aG))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cj)
	aH = i + L
	aI = aD - L
	if aI != 0 {
		n = N
		i = aH
		aD = aI
		goto T
	}
	if aB == 0 {
		goto c
	}
	aJ = N
	aK = aH
	goto R
N:
	h = g
	o = aO
	aP = R & 2147483644
U:
	aQ = 1
	aR = o - aQ
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cm)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cl)
	aS = 2
	aT = o - aS
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = h + aQ
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(co)
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(cn)
	aV = 3
	aW = o - aV
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = h + aS
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(cq)
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(cp)
	S = 4
	w = o - S
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aY = h + aV
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cs)
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(cr)
	aZ = h + S
	a0 = aP - S
	if a0 != 0 {
		h = aZ
		o = w
		aP = a0
		goto U
	}
	if aN == 0 {
		goto c
	}
	a1 = aZ
	a2 = w
	goto O
g:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+260))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+264))
	cH = Fn15485(m, q, a5, e, cF, cG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if cH <= 0 {
		goto V
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if cM != 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(a8)+116))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+40)))
	if cO&8 != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 < 772 {
		goto d
	}
	if a9 == 65536 {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if cP == 1 {
		c = p
		d = 2
		goto b
	}
d:
	c = p
	d = 3
	goto b
F:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cA = Fn16400(m, cz, -1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if 0 < cA {
		goto g
	}
	goto G
V:
	Fn14959(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn14960(m, 8987079, 577, 8404321)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	a7 = 0
	Fn13931(m, l0, 51, 123, a7, a7)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	c = p
	d = 0
	goto b
}
func Fn14395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ci, nv, q, cj, nw, nx, ny, fX, nz, nA, nB, nC, t, nD, r, nE int32
	var fY, nF, fZ, nG, nH, nI, aG, nJ, nK, nL, f0, nM, nN, ai, nO, nP int32
	var f1, nQ, nR, nS, nT, f2, nU, ck, nV, i, f3, f4, aH, aI, nW, nX int32
	var S, T, u, cl, f5, cm, f6, aj, ak, f7, f8, cn, f9, ga, co, gb int32
	var gc, gd, ge, gf, aJ, nY, gg, cp, gh, cq, gi, cr, gj, gk, gl, gm int32
	var gn, aK, gp, nZ, aL, gq, gr, cs, ct, aM, gs, gt, n0, aN, gu, gv int32
	var n1, aO, gw, gx, gy, gz, al, gA, n2, aP, gB, cu, cv, aQ, gC, gD int32
	var n3, aR, gE, gF, n4, aS, gG, gH, gI, J, gJ, cw, aT, n5, n6, n7 int32
	var n8, n9, am, cx, cy, cz, H, cA, cB, cC, an, cD, aU, cE, cF, aV int32
	var oa, ob, oc, od, oe, of, og, oh, gK, oi, aW, gL, oj, ok, C, aX int32
	var gM, ol, om, on, oo, cG, op, cH, oq, j, gN, gO, aY, aZ, or, os int32
	var U, V, v, cI, gP, cJ, gQ, ao, ap, gR, gS, cK, gT, gU, cL, gV int32
	var gW, gX, gY, gZ, a0, ot, g0, cM, g1, cN, g2, cO, g3, g4, g5, g6 int32
	var g7, a1, g8, ou, a2, g9, ha, cP, cQ, a3, hb, hc, ov, a4, hd, he int32
	var ow, a5, hf, hg, hh, hi, aq, hj, ox, a6, hk, cR, cS, a7, hl, hm int32
	var oy, a8, hn, ho, oz, a9, hp, hq, hr, K, hs, oA, oB, oC, oD, ht int32
	var oE, oF, f, oG, e, oH, w, oI, g, oJ, oK, oL, s, oM, D, oN int32
	var hu, oO, b, oP, oQ, hv, oR, oS, oT, oU, hw, oV, cT, oW, k, hx int32
	var hy, ba, bb, oX, oY, W, X, x, cU, hz, cV, hA, ar, as, hB, hC int32
	var cW, hD, hE, cX, hF, hG, hH, hI, hJ, bc, oZ, hK, cY, hL, cZ, hM int32
	var c0, hN, hO, hP, hQ, hR, bd, hS, o0, be, hT, hU, c1, c2, bf, hV int32
	var hW, o1, bg, hX, hY, o2, bh, hZ, h0, h1, h2, at, h3, o3, bi, h4 int32
	var c3, c4, bj, h5, h6, o4, bk, h7, h8, o5, bl, h9, ia, ib, L, ic int32
	var o6, o7, o8, o9, pa, id, c5, c6, c7, pb, ie, pc, c8, bm, ig, ih int32
	var ii, c9, ij, ik, da, db, il, im, dc, dd, in, de, df, io, dg, dh int32
	var ip, iq, ir, is, it, iu, iv, iw, pd, di, ix, iy, dj, iz, dk, dl int32
	var iA, dm, dn, iB, do, dp, iC, iD, dq, pe, I, dr, iE, pf, pg, ph int32
	var ds, pi, pj, pk, iF, pl, pm, pn, po, pp, pq, N, dt, iG, pr, ps int32
	var pt, du, pu, pv, pw, iH, px, py, pz, pA, pB, pC, dv, pD, l, iI int32
	var iJ, bn, bo, pE, pF, Y, Z, y, dw, iK, dx, iL, au, av, iM, iN int32
	var dy, iO, iP, dz, iQ, iR, iS, iT, iU, bp, pG, iV, dA, iW, dB, iX int32
	var dC, iY, iZ, i0, i1, i2, bq, i3, pH, br, i4, i5, dD, dE, bs, i6 int32
	var i7, pI, bt, i8, i9, pJ, bu, ja, jb, jc, jd, aw, je, pK, bv, jf int32
	var dF, dG, bw, jg, jh, pL, bx, ji, jj, pM, by, jk, jl, jm, O, jn int32
	var pN, pO, pP, pQ, pR, pS, pT, pU, jo, pV, pW, F, dH, bz, dI, h int32
	var dJ, d, dK, G, dL, dM, dN, dO, dP, dQ, pX, jp, pY, dR, bA, jq int32
	var jr, js, dS, jt, ju, dT, dU, jv, jw, dV, dW, jx, dX, dY, jy, dZ int32
	var d0, jz, jA, jB, jC, jD, jE, jF, jG, pZ, d1, jH, jI, d2, jJ, d3 int32
	var d4, jK, d5, d6, jL, d7, d8, jM, jN, d9, ea, eb, ec, p0, jO, p1 int32
	var ed, bB, jP, jQ, jR, ee, jS, jT, ef, eg, jU, jV, eh, ei, jW, ej int32
	var ek, jX, el, em, jY, jZ, j0, j1, j2, j3, j4, j5, p2, en, j6, j7 int32
	var eo, j8, ep, eq, j9, er, es, ka, et, eu, kb, kc, ev, p3, p4, p5 int32
	var p6, ew, ex, ey, p7, kd, p8, ez, bC, ke, kf, kg, eA, kh, ki, eB int32
	var eC, kj, kk, eD, eE, kl, eF, eG, km, eH, eI, kn, ko, kp, kq, kr int32
	var ks, kt, ku, p9, eJ, kv, kw, eK, kx, eL, eM, ky, eN, eO, kz, eP int32
	var eQ, kA, kB, eR, eS, eT, eU, qa, kC, qb, eV, bD, kD, kE, kF, eW int32
	var kG, kH, eX, eY, kI, kJ, eZ, e0, kK, e1, e2, kL, e3, e4, kM, kN int32
	var kO, kP, kQ, kR, kS, kT, qc, e5, kU, kV, e6, kW, e7, e8, kX, e9 int32
	var fa, kY, fb, fc, kZ, k0, fd, qd, qe, fe, qf, n, k1, k2, bE, bF int32
	var qg, qh, aa, ab, z, ff, k3, fg, k4, ax, ay, k5, k6, fh, k7, k8 int32
	var fi, k9, la, lb, lc, ld, bG, qi, le, fj, lf, fk, lg, fl, lh, li int32
	var lj, lk, ll, bH, lm, qj, bI, ln, lo, fm, fn, bJ, lp, lq, qk, bK int32
	var lr, ls, ql, bL, lt, lu, lv, lw, az, lx, qm, bM, ly, fo, fp, bN int32
	var lz, lA, qn, bO, lB, lC, qo, bP, lD, lE, lF, P, lG, qp, qq, qr int32
	var qs, qt, qu, qv, qw, fq, qx, o, lH, lI, bQ, bR, qy, qz, ac, ad int32
	var A, fr, lJ, fs, lK, aA, aB, lL, lM, ft, lN, lO, fu, lP, lQ, lR int32
	var lS, lT, bS, qA, lU, fv, lV, fw, lW, fx, lX, lY, lZ, l5, l6, bT int32
	var l7, qB, bU, l8, l9, fy, fz, bV, ma, mb, qC, bW, mc, md, qD, bX int32
	var me, mf, mg, mh, aC, mi, qE, bY, mj, fA, fB, bZ, mk, ml, qF, b0 int32
	var mm, mn, qG, b1, mo, mp, mq, Q, mr, qH, qI, qJ, qK, qL, qM, qN int32
	var qO, ms, qP, qQ, qR, qS, fC, qT, qU, mt, mu, qV, qW, qX, mv, qY int32
	var qZ, mw, mx, q0, q1, q2, my, q3, q4, q5, q6, q7, q8, q9, ra, rb int32
	var rc, rd, re, rf, mz, rg, mA, b2, rh, ri, b3, E, mB, rj, rk, rl int32
	var rm, fD, rn, fE, ro, p, mC, mD, b4, b5, rp, rq, ae, af, B, fF int32
	var mE, fG, mF, aD, aE, mG, mH, fH, mI, mJ, fI, mK, mL, mM, mN, mO int32
	var b6, rr, mP, fJ, mQ, fK, mR, fL, mS, mT, mU, mV, mW, b7, mX, rs int32
	var b8, mY, mZ, fM, fN, b9, m0, m1, rt, ca, m2, m3, ru, cb, m4, m5 int32
	var m6, m7, aF, m8, rv, cc, m9, fO, fP, cd, na, nb, rw, ce, nc, nd int32
	var rx, cf, ne, nf, ng, R, nh, ry, rz, rA, rB, c, ni, rC, ag, ah int32
	var nj, rD, nk, fQ, rE, cg, nl, ch, fR, fS, nm, nn, rF, rG, fT, fU int32
	var fV, no, rH, rI, fW, rJ, rK, np, nq, nr, ns int32
	var nt, rL, rM, nu, rN, rO int64
	ci = 0
	nv = m.G0
	q = nv - 32
	m.G0 = q
	cj = 1
	nw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if nw == cj {
		goto P
	}
Q:
	fX = 0
R:
	if fX == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	nr = ci
	ns = q
U:
	m.G0 = ns + 32
	return nr
V:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	nA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if nA&4 == 0 {
		goto W
	}
X:
	Fn14317(m, l3)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	t = Fn14319(m, l3)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	r = Fn14319(m, l3)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	fY = Fn14319(m, l3)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	fZ = Fn14319(m, l3)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	nH = Fn14319(m, l3)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	aG = Fn14319(m, l3)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	nK = Fn14319(m, l3)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	if nK != 0 {
		goto Y
	}
	ht = ci
Z:
	if l0 != 0 {
		ag = 0
		ah = q
		goto k
	}
	Fn14339(m, ht)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
n:
	ag = 0
	ah = q
k:
	if l3 != 0 {
		goto aa
	}
o:
	nr = ag
	ns = ah
	goto U
P:
	nx = *(*int32)(unsafe.Add(a, uint32(l2)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	if ny == cj {
		fX = cj
		goto R
	}
	goto Q
S:
	nz = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if base.B2i32(nz == 0) == 0 {
		goto V
	}
	goto T
ab:
	Fn14317(m, l3)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	f = Fn14319(m, l3)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	e = Fn14319(m, l3)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	w = Fn14319(m, l3)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	g = Fn14319(m, l3)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	oK = Fn14319(m, l3)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	s = Fn14319(m, l3)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	D = Fn14319(m, l3)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	if D == 0 {
		c = ci
		goto b
	}
	if l0 != 0 {
		b = l0
		goto p
	}
	hu = Fn14340(m)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	if hu != 0 {
		b = hu
		goto p
	}
	ni = 0
ac:
	Fn14339(m, ni)
	a = m.M
	rC = m.ExcPending
	if rC != 0 {
		goto a
	}
	goto n
W:
	nB = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if nB&4 == 0 {
		goto ab
	}
	goto X
a:
	return 0
Y:
	if l0 != 0 {
		ai = l0
		goto q
	}
	f0 = Fn14340(m)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	if f0 != 0 {
		ai = f0
		goto q
	}
	Fn14339(m, 0)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	goto n
q:
	nO = Fn14348(m, fY, 1)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	if nO == 0 {
		goto c
	}
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = f1
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = f1
	nQ = Fn14344(m, r, l1)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	if nQ == 0 {
		goto c
	}
	nS = Fn14344(m, t, l2)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	if nS == 0 {
		goto c
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f2
	nU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if nU == f2 {
		goto ad
	}
ae:
	cw = q + 12
	*(*int32)(unsafe.Add(a, uint32(cw)+16)) = 0
	nt = 0
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = nt
	*(*int64)(unsafe.Add(a, uint32(cw))) = nt
	aT = q + 12
	rL = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(aT))) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = rM
	n5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	n6 = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = n5&-4 | (n6&1 | 4) | 2
	n7 = Fn14384(m, r, q+12, t, l3)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	if n7 == 0 {
		goto c
	}
af:
	n9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if n9 == 0 {
		goto ag
	}
	cx = fY
	cz = aG
	cA = t
	cC = -1
	cD = r
	cE = nH
	am = cx
	cy = cz
	H = cA
	cB = cC
	an = cD
	aU = cE
ah:
	cF = q + 12
	*(*int32)(unsafe.Add(a, uint32(cF)+16)) = 0
	nu = 0
	*(*int64)(unsafe.Add(a, uint32(cF)+8)) = nu
	*(*int64)(unsafe.Add(a, uint32(cF))) = nu
	aV = q + 12
	rN = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = rN
	rO = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = rO
	oa = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ob = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	*(*int32)(unsafe.Add(a, uint32(aV)+16)) = oa&-4 | (ob&1 | 4) | 2
	oc = Fn14329(m, fZ, aU, q+12, an, l3)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	if oc == 0 {
		goto c
	}
	oe = Fn14413(m, H, fZ, am, l3)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	if oe == 0 {
		goto c
	}
	og = Fn14380(m, H, H, cy)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	if og == 0 {
		goto c
	}
	gK = 0
	oi = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if base.B2i32(oi == gK) == 0 {
		cx = H
		cz = am
		cA = an
		cC = gK - cB
		cD = aU
		cE = cy
		am = cx
		cy = cz
		H = cA
		cB = cC
		an = cD
		aU = cE
		goto ah
	}
	if cB <= 0 {
		C = am
		aX = an
		goto ai
	}
	aW = am
	gL = an
aj:
	oj = Fn14383(m, aW, l2, aW)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	if oj == 0 {
		goto c
	}
	C = aW
	aX = gL
ai:
	gM = 0
	ol = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if ol != 1 {
		cG = gM
		goto r
	}
	om = *(*int32)(unsafe.Add(a, uint32(aX)))
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	if on != 1 {
		cG = gM
		goto r
	}
	oo = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	cG = base.B2i32(oo == 0)
r:
	if cG != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
c:
	ht = ai
	goto Z
ad:
	ck = 0
	nV = m.G0
	i = nV - 16
	if t != 0 {
		goto al
	}
	f3 = ck
am:
	if f3 == 0 {
		goto an
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if nW&4 == 0 {
		goto ao
	}
ap:
	S = *(*int32)(unsafe.Add(a, uint32(r)+4))
	T = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if S < T {
		goto aq
	}
	u = T
ar:
	if u <= 0 {
		aK = ck
		goto as
	}
	cl = aI
	f5 = ck
	cm = aH
	f6 = u
at:
	aj = *(*int32)(unsafe.Add(a, uint32(cl)))
	ak = *(*int32)(unsafe.Add(a, uint32(cm)))
	f7 = aj ^ ak
	f8 = 31
	cn = (aj - ak ^ ak | f7 ^ aj) >> (uint(f8) % 32)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cn
	f9 = -1
	ga = cn ^ f9
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ga
	co = (ak ^ (aj ^ (ak - aj) | f7)) >> (uint(f8) % 32)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = co
	gb = co ^ f9
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gb
	gc = 1
	gd = gb&(cn|f5&ga) | co&gc
	ge = 4
	gf = f6 - gc
	if gf != 0 {
		cl = cl + ge
		f5 = gd
		cm = cm + ge
		f6 = gf
		goto at
	}
	aK = gd
as:
	if S <= T {
		al = aK
		goto s
	}
	gp = S - u
	if gp&1 != 0 {
		goto au
	}
	cs = aK
	ct = u
av:
	if gp == 1 {
		al = cs
		goto s
	}
	aM = aI + ct<<2
	gs = S - ct
	gt = cs
aw:
	n0 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if n0 != 0 {
		goto ax
	}
	aN = -1
ay:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aN
	gu = -1
	gv = aN ^ gu
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gv
	n1 = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	if n1 != 0 {
		goto az
	}
	aO = gu
aA:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aO
	gw = aO ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gw
	gx = 1
	gy = gw&gx | aO&(gv&gx|gt&aN)
	gz = gs - 2
	if gz != 0 {
		aM = aM + 8
		gs = gz
		gt = gy
		goto aw
	}
	al = gy
s:
	if T <= S {
		J = al
		goto d
	}
	gA = T - u
	if gA&1 != 0 {
		goto aB
	}
	cu = al
	cv = u
aC:
	if gA == 1 {
		J = cu
		goto d
	}
	aQ = aH + cv<<2
	gC = T - cv
	gD = cu
aD:
	n3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if n3 != 0 {
		goto aE
	}
	aR = -1
aF:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aR
	gE = -1
	gF = aR ^ gE
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gF
	n4 = *(*int32)(unsafe.Add(a, uint32(aQ+4)))
	if n4 != 0 {
		goto aG
	}
	aS = gE
aH:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aS
	gG = aS ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gG
	gH = gG | aS&(gF|gD&aR)
	gI = gC - 2
	if gI != 0 {
		aQ = aQ + 8
		gC = gI
		gD = gH
		goto aD
	}
	J = gH
d:
	gJ = J
aI:
	if gJ < 0 {
		goto af
	}
	goto ae
al:
	f3 = r
	goto am
an:
	f4 = 0
	gJ = base.B2i32(t == f4) - base.B2i32(r == f4)
	goto aI
aJ:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gg = aJ - nY
	if gg != 0 {
		J = gg
		goto d
	}
	cp = 0
	if aJ <= cp {
		J = cp
		goto d
	}
	gh = aJ<<2 - 4
	cq = gh + aH
	gi = aJ + 1
	cr = aI + gh
aK:
	gj = *(*int32)(unsafe.Add(a, uint32(cr)))
	gk = *(*int32)(unsafe.Add(a, uint32(cq)))
	if gj == gk {
		goto aL
	}
	if uint32(gk) < uint32(gj) {
		goto aM
	}
	gn = -1
aN:
	J = gn
	goto d
ao:
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if nX&4 == 0 {
		goto aJ
	}
	goto ap
aq:
	u = S
	goto ar
aL:
	gl = 4
	gm = gi - 1
	if 2 <= gm {
		cq = cq - gl
		gi = gm
		cr = cr - gl
		goto aK
	}
	J = cp
	goto d
aM:
	gn = 1
	goto aN
au:
	nZ = *(*int32)(unsafe.Add(a, uint32(aI+u<<2)))
	if nZ != 0 {
		goto aO
	}
	aL = -1
aP:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aL
	gq = aL ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gq
	gr = 1
	cs = gq&gr | aL&aK
	ct = u + gr
	goto av
aO:
	aL = 0
	goto aP
ax:
	aN = 0
	goto ay
az:
	aO = 0
	goto aA
aB:
	n2 = *(*int32)(unsafe.Add(a, uint32(aH+u<<2)))
	if n2 != 0 {
		goto aQ
	}
	aP = -1
aR:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aP
	gB = aP ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gB
	cu = gB | aP&al
	cv = u + 1
	goto aC
aQ:
	aP = 0
	goto aR
aE:
	aR = 0
	goto aF
aG:
	aS = 0
	goto aH
ag:
	aW = aG
	gL = t
	goto aj
ak:
	op = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if op != 0 {
		goto t
	}
	cH = 0
	oq = m.G0
	j = oq - 16
	if l2 != 0 {
		goto aS
	}
	gN = cH
aT:
	if gN == 0 {
		goto aU
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if or&4 == 0 {
		goto aV
	}
aW:
	U = *(*int32)(unsafe.Add(a, uint32(C)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if U < V {
		goto aX
	}
	v = V
aY:
	if v <= 0 {
		a1 = cH
		goto aZ
	}
	cI = aZ
	gP = cH
	cJ = aY
	gQ = v
a0:
	ao = *(*int32)(unsafe.Add(a, uint32(cI)))
	ap = *(*int32)(unsafe.Add(a, uint32(cJ)))
	gR = ao ^ ap
	gS = 31
	cK = (ao - ap ^ ap | gR ^ ao) >> (uint(gS) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cK
	gT = -1
	gU = cK ^ gT
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gU
	cL = (ap ^ (ao ^ (ap - ao) | gR)) >> (uint(gS) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cL
	gV = cL ^ gT
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gV
	gW = 1
	gX = gV&(cK|gP&gU) | cL&gW
	gY = 4
	gZ = gQ - gW
	if gZ != 0 {
		cI = cI + gY
		gP = gX
		cJ = cJ + gY
		gQ = gZ
		goto a0
	}
	a1 = gX
aZ:
	if U <= V {
		aq = a1
		goto u
	}
	g8 = U - v
	if g8&1 != 0 {
		goto a1
	}
	cP = a1
	cQ = v
a2:
	if g8 == 1 {
		aq = cP
		goto u
	}
	a3 = aZ + cQ<<2
	hb = U - cQ
	hc = cP
a3:
	ov = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ov != 0 {
		goto a4
	}
	a4 = -1
a5:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a4
	hd = -1
	he = a4 ^ hd
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = he
	ow = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if ow != 0 {
		goto a6
	}
	a5 = hd
a7:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a5
	hf = a5 ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = hf
	hg = 1
	hh = hf&hg | a5&(he&hg|hc&a4)
	hi = hb - 2
	if hi != 0 {
		a3 = a3 + 8
		hb = hi
		hc = hh
		goto a3
	}
	aq = hh
u:
	if V <= U {
		K = aq
		goto e
	}
	hj = V - v
	if hj&1 != 0 {
		goto a8
	}
	cR = aq
	cS = v
a9:
	if hj == 1 {
		K = cR
		goto e
	}
	a7 = aY + cS<<2
	hl = V - cS
	hm = cR
ba:
	oy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if oy != 0 {
		goto bb
	}
	a8 = -1
bc:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a8
	hn = -1
	ho = a8 ^ hn
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ho
	oz = *(*int32)(unsafe.Add(a, uint32(a7+4)))
	if oz != 0 {
		goto bd
	}
	a9 = hn
be:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a9
	hp = a9 ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = hp
	hq = hp | a9&(ho|hm&a8)
	hr = hl - 2
	if hr != 0 {
		a7 = a7 + 8
		hl = hr
		hm = hq
		goto ba
	}
	K = hq
e:
	hs = K
bf:
	if 0 <= hs {
		goto t
	}
	oA = Fn14344(m, ai, C)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	if oA == 0 {
		goto c
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	ag = ai
	ah = q
	goto k
t:
	oC = Fn14384(m, ai, C, l2, l3)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	if oC == 0 {
		goto c
	}
	goto bg
aS:
	gN = C
	goto aT
aU:
	gO = 0
	hs = base.B2i32(l2 == gO) - base.B2i32(C == gO)
	goto bf
bh:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ot = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g0 = a0 - ot
	if g0 != 0 {
		K = g0
		goto e
	}
	cM = 0
	if a0 <= cM {
		K = cM
		goto e
	}
	g1 = a0<<2 - 4
	cN = g1 + aY
	g2 = a0 + 1
	cO = aZ + g1
bi:
	g3 = *(*int32)(unsafe.Add(a, uint32(cO)))
	g4 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if g3 == g4 {
		goto bj
	}
	if uint32(g4) < uint32(g3) {
		goto bk
	}
	g7 = -1
bl:
	K = g7
	goto e
aV:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if os&4 == 0 {
		goto bh
	}
	goto aW
aX:
	v = U
	goto aY
bj:
	g5 = 4
	g6 = g2 - 1
	if 2 <= g6 {
		cN = cN - g5
		g2 = g6
		cO = cO - g5
		goto bi
	}
	K = cM
	goto e
bk:
	g7 = 1
	goto bl
a1:
	ou = *(*int32)(unsafe.Add(a, uint32(aZ+v<<2)))
	if ou != 0 {
		goto bm
	}
	a2 = -1
bn:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2
	g9 = a2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g9
	ha = 1
	cP = g9&ha | a2&a1
	cQ = v + ha
	goto a2
bm:
	a2 = 0
	goto bn
a4:
	a4 = 0
	goto a5
a6:
	a5 = 0
	goto a7
a8:
	ox = *(*int32)(unsafe.Add(a, uint32(aY+v<<2)))
	if ox != 0 {
		goto bo
	}
	a6 = -1
bp:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a6
	hk = a6 ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = hk
	cR = hk | a6&aq
	cS = v + 1
	goto a9
bo:
	a6 = 0
	goto bp
bb:
	a8 = 0
	goto bc
bd:
	a9 = 0
	goto be
b:
	if l0 != 0 {
		ag = 0
		ah = q
		goto k
	}
	ni = c
	goto ac
p:
	oP = Fn14348(m, w, 1)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	if oP == 0 {
		c = b
		goto b
	}
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = hv
	oR = Fn14344(m, e, l1)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	if oR == 0 {
		c = b
		goto b
	}
	oT = Fn14344(m, f, l2)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto a
	}
	if oT == 0 {
		c = b
		goto b
	}
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = hw
	oV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if oV == hw {
		goto bq
	}
br:
	o6 = Fn14384(m, e, e, f, l3)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if o6 == 0 {
		c = b
		goto b
	}
bs:
	o8 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if o8 <= 0 {
		goto bt
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	id = pa & 1
bu:
	if id == 0 {
		goto v
	}
	c5 = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c7 = c6 - 1
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if pb&4 != 0 {
		goto bv
	}
	if c6 == 0 {
		goto bw
	}
	pd = *(*int32)(unsafe.Add(a, uint32(l2)))
	di = *(*int32)(unsafe.Add(a, uint32(pd+c7<<2)))
	ix = 0
	iy = 16
	dj = int32(uint32(di) >> (uint(iy) % 32))
	if dj != 0 {
		goto bx
	}
	iz = ix
by:
	if dj != 0 {
		goto bz
	}
	dk = di
bA:
	dl = int32(uint32(dk) >> 8)
	if dl != 0 {
		goto bB
	}
	iA = 0
bC:
	if dl != 0 {
		goto bD
	}
	dm = dk
bE:
	dn = int32(uint32(dm) >> 4)
	if dn != 0 {
		goto bF
	}
	iB = 0
bG:
	if dn != 0 {
		goto bH
	}
	do = dm
bI:
	dp = int32(uint32(do) >> 2)
	if dp != 0 {
		goto bJ
	}
	iC = 0
bK:
	if dp != 0 {
		goto bL
	}
	iD = do
bM:
	dq = c7<<5 | base.B2i32(di != ix) | iz | iA | iB | iC + base.B2i32(1 < uint32(iD))
w:
	if 2048 < dq {
		goto v
	}
	pe = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if pe == 0 {
		goto x
	}
	I = 0
y:
	dr = 0
	if I < dr {
		ds = dr
		goto z
	}
	iE = int32(uint32(I) >> 5)
	pf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if pf <= iE {
		ds = dr
		goto z
	}
	pg = *(*int32)(unsafe.Add(a, uint32(e)))
	ph = *(*int32)(unsafe.Add(a, uint32(pg+iE<<2)))
	ds = int32(uint32(ph)>>(uint(I)%32)) & 1
z:
	if ds == 0 {
		goto bN
	}
	if I != 0 {
		goto bO
	}
bP:
	N = 0
bQ:
	dt = 0
	if N < dt {
		du = dt
		goto A
	}
	iG = int32(uint32(N) >> 5)
	pr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if pr <= iG {
		du = dt
		goto A
	}
	ps = *(*int32)(unsafe.Add(a, uint32(f)))
	pt = *(*int32)(unsafe.Add(a, uint32(ps+iG<<2)))
	du = int32(uint32(pt)>>(uint(N)%32)) & 1
A:
	if du == 0 {
		goto bR
	}
	if N != 0 {
		goto bS
	}
bT:
	dv = 0
	pD = m.G0
	l = pD - 16
	if f != 0 {
		goto bU
	}
	iI = dv
bV:
	if iI == 0 {
		goto bW
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if pE&4 == 0 {
		goto bX
	}
bY:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Y < Z {
		goto bZ
	}
	y = Z
b0:
	if y <= 0 {
		bq = dv
		goto b1
	}
	dw = bo
	iK = dv
	dx = bn
	iL = y
b2:
	au = *(*int32)(unsafe.Add(a, uint32(dw)))
	av = *(*int32)(unsafe.Add(a, uint32(dx)))
	iM = au ^ av
	iN = 31
	dy = (au - av ^ av | iM ^ au) >> (uint(iN) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dy
	iO = -1
	iP = dy ^ iO
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iP
	dz = (av ^ (au ^ (av - au) | iM)) >> (uint(iN) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dz
	iQ = dz ^ iO
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iQ
	iR = 1
	iS = iQ&(dy|iK&iP) | dz&iR
	iT = 4
	iU = iL - iR
	if iU != 0 {
		dw = dw + iT
		iK = iS
		dx = dx + iT
		iL = iU
		goto b2
	}
	bq = iS
b1:
	if Y <= Z {
		aw = bq
		goto B
	}
	i3 = Y - y
	if i3&1 != 0 {
		goto b3
	}
	dD = bq
	dE = y
b4:
	if i3 == 1 {
		aw = dD
		goto B
	}
	bs = bo + dE<<2
	i6 = Y - dE
	i7 = dD
b5:
	pI = *(*int32)(unsafe.Add(a, uint32(bs)))
	if pI != 0 {
		goto b6
	}
	bt = -1
b7:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bt
	i8 = -1
	i9 = bt ^ i8
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i9
	pJ = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	if pJ != 0 {
		goto b8
	}
	bu = i8
b9:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bu
	ja = bu ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ja
	jb = 1
	jc = ja&jb | bu&(i9&jb|i7&bt)
	jd = i6 - 2
	if jd != 0 {
		bs = bs + 8
		i6 = jd
		i7 = jc
		goto b5
	}
	aw = jc
B:
	if Z <= Y {
		O = aw
		goto f
	}
	je = Z - y
	if je&1 != 0 {
		goto ca
	}
	dF = aw
	dG = y
cb:
	if je == 1 {
		O = dF
		goto f
	}
	bw = bn + dG<<2
	jg = Z - dG
	jh = dF
cc:
	pL = *(*int32)(unsafe.Add(a, uint32(bw)))
	if pL != 0 {
		goto cd
	}
	bx = -1
ce:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bx
	ji = -1
	jj = bx ^ ji
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = jj
	pM = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	if pM != 0 {
		goto cf
	}
	by = ji
cg:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = by
	jk = by ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = jk
	jl = jk | by&(jj|jh&bx)
	jm = jg - 2
	if jm != 0 {
		bw = bw + 8
		jg = jm
		jh = jl
		goto cc
	}
	O = jl
f:
	jn = O
ch:
	if 0 <= jn {
		goto ci
	}
	pR = Fn14382(m, s, s, w)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	if pR == 0 {
		c = b
		goto b
	}
	pT = Fn14381(m, f, f, e)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	if pT == 0 {
		c = b
		goto b
	}
cj:
	jo = 0
	pV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if base.B2i32(pV == jo) == 0 {
		I = jo
		goto y
	}
x:
	mA = f
	b2 = s
ck:
	rh = Fn14383(m, b2, l2, b2)
	a = m.M
	ri = m.ExcPending
	if ri != 0 {
		goto a
	}
	if rh == 0 {
		c = b
		goto b
	}
	b3 = mA
	E = b2
cl:
	mB = 0
	rj = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if rj != 1 {
		fD = mB
		goto C
	}
	rk = *(*int32)(unsafe.Add(a, uint32(b3)))
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	if rl != 1 {
		fD = mB
		goto C
	}
	rm = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	fD = base.B2i32(rm == 0)
C:
	if fD != 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = b
	goto b
bq:
	cT = 0
	oW = m.G0
	k = oW - 16
	if f != 0 {
		goto cn
	}
	hx = cT
co:
	if hx == 0 {
		goto cp
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if oX&4 == 0 {
		goto cq
	}
cr:
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if W < X {
		goto cs
	}
	x = X
ct:
	if x <= 0 {
		bd = cT
		goto cu
	}
	cU = bb
	hz = cT
	cV = ba
	hA = x
cv:
	ar = *(*int32)(unsafe.Add(a, uint32(cU)))
	as = *(*int32)(unsafe.Add(a, uint32(cV)))
	hB = ar ^ as
	hC = 31
	cW = (ar - as ^ as | hB ^ ar) >> (uint(hC) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cW
	hD = -1
	hE = cW ^ hD
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hE
	cX = (as ^ (ar ^ (as - ar) | hB)) >> (uint(hC) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cX
	hF = cX ^ hD
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hF
	hG = 1
	hH = hF&(cW|hz&hE) | cX&hG
	hI = 4
	hJ = hA - hG
	if hJ != 0 {
		cU = cU + hI
		hz = hH
		cV = cV + hI
		hA = hJ
		goto cv
	}
	bd = hH
cu:
	if W <= X {
		at = bd
		goto D
	}
	hS = W - x
	if hS&1 != 0 {
		goto cw
	}
	c1 = bd
	c2 = x
cx:
	if hS == 1 {
		at = c1
		goto D
	}
	bf = bb + c2<<2
	hV = W - c2
	hW = c1
cy:
	o1 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if o1 != 0 {
		goto cz
	}
	bg = -1
cA:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bg
	hX = -1
	hY = bg ^ hX
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hY
	o2 = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	if o2 != 0 {
		goto cB
	}
	bh = hX
cC:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bh
	hZ = bh ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hZ
	h0 = 1
	h1 = hZ&h0 | bh&(hY&h0|hW&bg)
	h2 = hV - 2
	if h2 != 0 {
		bf = bf + 8
		hV = h2
		hW = h1
		goto cy
	}
	at = h1
D:
	if X <= W {
		L = at
		goto g
	}
	h3 = X - x
	if h3&1 != 0 {
		goto cD
	}
	c3 = at
	c4 = x
cE:
	if h3 == 1 {
		L = c3
		goto g
	}
	bj = ba + c4<<2
	h5 = X - c4
	h6 = c3
cF:
	o4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if o4 != 0 {
		goto cG
	}
	bk = -1
cH:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bk
	h7 = -1
	h8 = bk ^ h7
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h8
	o5 = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	if o5 != 0 {
		goto cI
	}
	bl = h7
cJ:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bl
	h9 = bl ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h9
	ia = h9 | bl&(h8|h6&bk)
	ib = h5 - 2
	if ib != 0 {
		bj = bj + 8
		h5 = ib
		h6 = ia
		goto cF
	}
	L = ia
g:
	ic = L
cK:
	if ic < 0 {
		goto bs
	}
	goto br
cn:
	hx = e
	goto co
cp:
	hy = 0
	ic = base.B2i32(f == hy) - base.B2i32(e == hy)
	goto cK
cL:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hK = bc - oZ
	if hK != 0 {
		L = hK
		goto g
	}
	cY = 0
	if bc <= cY {
		L = cY
		goto g
	}
	hL = bc<<2 - 4
	cZ = hL + ba
	hM = bc + 1
	c0 = bb + hL
cM:
	hN = *(*int32)(unsafe.Add(a, uint32(c0)))
	hO = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if hN == hO {
		goto cN
	}
	if uint32(hO) < uint32(hN) {
		goto cO
	}
	hR = -1
cP:
	L = hR
	goto g
cq:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if oY&4 == 0 {
		goto cL
	}
	goto cr
cs:
	x = W
	goto ct
cN:
	hP = 4
	hQ = hM - 1
	if 2 <= hQ {
		cZ = cZ - hP
		hM = hQ
		c0 = c0 - hP
		goto cM
	}
	L = cY
	goto g
cO:
	hR = 1
	goto cP
cw:
	o0 = *(*int32)(unsafe.Add(a, uint32(bb+x<<2)))
	if o0 != 0 {
		goto cQ
	}
	be = -1
cR:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = be
	hT = be ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hT
	hU = 1
	c1 = hT&hU | be&bd
	c2 = x + hU
	goto cx
cQ:
	be = 0
	goto cR
cz:
	bg = 0
	goto cA
cB:
	bh = 0
	goto cC
cD:
	o3 = *(*int32)(unsafe.Add(a, uint32(ba+x<<2)))
	if o3 != 0 {
		goto cS
	}
	bi = -1
cT:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bi
	h4 = bi ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h4
	c3 = h4 | bi&at
	c4 = x + 1
	goto cE
cS:
	bi = 0
	goto cT
cG:
	bk = 0
	goto cH
cI:
	bl = 0
	goto cJ
v:
	pW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if pW == 0 {
		goto x
	}
	dH = w
	dI = s
	dJ = e
	dK = f
	dL = oK
	dN = -1
	F = dH
	bz = dI
	h = dJ
	d = dK
	G = dL
	dM = dN
cU:
	dO = 0
	dP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dQ = dP - 1
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if pX&4 != 0 {
		goto cV
	}
	if dP == 0 {
		goto cW
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(d)))
	d1 = *(*int32)(unsafe.Add(a, uint32(pZ+dQ<<2)))
	jH = 0
	jI = 16
	d2 = int32(uint32(d1) >> (uint(jI) % 32))
	if d2 != 0 {
		goto cX
	}
	jJ = jH
cY:
	if d2 != 0 {
		goto cZ
	}
	d3 = d1
c0:
	d4 = int32(uint32(d3) >> 8)
	if d4 != 0 {
		goto c1
	}
	jK = 0
c2:
	if d4 != 0 {
		goto c3
	}
	d5 = d3
c4:
	d6 = int32(uint32(d5) >> 4)
	if d6 != 0 {
		goto c5
	}
	jL = 0
c6:
	if d6 != 0 {
		goto c7
	}
	d7 = d5
c8:
	d8 = int32(uint32(d7) >> 2)
	if d8 != 0 {
		goto c9
	}
	jM = 0
da:
	if d8 != 0 {
		goto db
	}
	jN = d7
dc:
	d9 = dQ<<5 | base.B2i32(d1 != jH) | jJ | jK | jL | jM + base.B2i32(1 < uint32(jN))
E:
	ea = 0
	eb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ec = eb - 1
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if p0&4 != 0 {
		goto dd
	}
	if eb == 0 {
		goto de
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(h)))
	en = *(*int32)(unsafe.Add(a, uint32(p2+ec<<2)))
	j6 = 0
	j7 = 16
	eo = int32(uint32(en) >> (uint(j7) % 32))
	if eo != 0 {
		goto df
	}
	j8 = j6
dg:
	if eo != 0 {
		goto dh
	}
	ep = en
di:
	eq = int32(uint32(ep) >> 8)
	if eq != 0 {
		goto dj
	}
	j9 = 0
dk:
	if eq != 0 {
		goto dl
	}
	er = ep
dm:
	es = int32(uint32(er) >> 4)
	if es != 0 {
		goto dn
	}
	ka = 0
do:
	if es != 0 {
		goto dp
	}
	et = er
dq:
	eu = int32(uint32(et) >> 2)
	if eu != 0 {
		goto dr
	}
	kb = 0
ds:
	if eu != 0 {
		goto dt
	}
	kc = et
du:
	ev = ec<<5 | base.B2i32(en != j6) | j8 | j9 | ka | kb + base.B2i32(1 < uint32(kc))
F:
	if d9 == ev {
		goto dv
	}
	ew = 0
	ex = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ey = ex - 1
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if p7&4 != 0 {
		goto dw
	}
	if ex == 0 {
		goto dx
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(d)))
	eJ = *(*int32)(unsafe.Add(a, uint32(p9+ey<<2)))
	kv = 0
	kw = 16
	eK = int32(uint32(eJ) >> (uint(kw) % 32))
	if eK != 0 {
		goto dy
	}
	kx = kv
dz:
	if eK != 0 {
		goto dA
	}
	eL = eJ
dB:
	eM = int32(uint32(eL) >> 8)
	if eM != 0 {
		goto dC
	}
	ky = 0
dD:
	if eM != 0 {
		goto dE
	}
	eN = eL
dF:
	eO = int32(uint32(eN) >> 4)
	if eO != 0 {
		goto dG
	}
	kz = 0
dH:
	if eO != 0 {
		goto dI
	}
	eP = eN
dJ:
	eQ = int32(uint32(eP) >> 2)
	if eQ != 0 {
		goto dK
	}
	kA = 0
dL:
	if eQ != 0 {
		goto dM
	}
	kB = eP
dN:
	eR = ey<<5 | base.B2i32(eJ != kv) | kx | ky | kz | kA + base.B2i32(1 < uint32(kB))
G:
	eS = 0
	eT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eU = eT - 1
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if qa&4 != 0 {
		goto dO
	}
	if eT == 0 {
		goto dP
	}
	qc = *(*int32)(unsafe.Add(a, uint32(h)))
	e5 = *(*int32)(unsafe.Add(a, uint32(qc+eU<<2)))
	kU = 0
	kV = 16
	e6 = int32(uint32(e5) >> (uint(kV) % 32))
	if e6 != 0 {
		goto dQ
	}
	kW = kU
dR:
	if e6 != 0 {
		goto dS
	}
	e7 = e5
dT:
	e8 = int32(uint32(e7) >> 8)
	if e8 != 0 {
		goto dU
	}
	kX = 0
dV:
	if e8 != 0 {
		goto dW
	}
	e9 = e7
dX:
	fa = int32(uint32(e9) >> 4)
	if fa != 0 {
		goto dY
	}
	kY = 0
dZ:
	if fa != 0 {
		goto d0
	}
	fb = e9
d1:
	fc = int32(uint32(fb) >> 2)
	if fc != 0 {
		goto d2
	}
	kZ = 0
d3:
	if fc != 0 {
		goto d4
	}
	k0 = fb
d5:
	fd = eU<<5 | base.B2i32(e5 != kU) | kW | kX | kY | kZ + base.B2i32(1 < uint32(k0))
H:
	if eR == fd+1 {
		goto d6
	}
	qN = Fn14329(m, g, G, d, h, l3)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	if qN == 0 {
		c = b
		goto b
	}
l:
	ms = 0
	qP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if qP != 1 {
		fC = ms
		goto I
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(g)))
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if qR != 1 {
		fC = ms
		goto I
	}
	qS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fC = base.B2i32(qS == 0)
I:
	if fC != 0 {
		goto d7
	}
	mt = 2
	mu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if mu == 1 {
		goto d8
	}
d9:
	mv = base.B2i32(mt|mu == 0)
ea:
	if mv != 0 {
		goto eb
	}
	mw = 4
	mx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if mx == 1 {
		goto ec
	}
ed:
	my = base.B2i32(mw|mx == 0)
ee:
	if my != 0 {
		goto ef
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q5 == 1 {
		goto eg
	}
	rc = Fn14413(m, d, g, F, l3)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
	if rc == 0 {
		c = b
		goto b
	}
m:
	re = Fn14380(m, d, d, bz)
	a = m.M
	rf = m.ExcPending
	if rf != 0 {
		goto a
	}
	if re == 0 {
		c = b
		goto b
	}
eh:
	mz = 0
	rg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if base.B2i32(rg == mz) == 0 {
		dH = d
		dI = F
		dJ = G
		dK = h
		dL = bz
		dN = mz - dM
		F = dH
		bz = dI
		h = dJ
		d = dK
		G = dL
		dM = dN
		goto cU
	}
	if dM <= 0 {
		b3 = h
		E = F
		goto cl
	}
	mA = h
	b2 = F
	goto ck
bt:
	id = 0
	goto bu
bv:
	ie = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < ie {
		goto ei
	}
	iv = c5
ej:
	if c6 != 0 {
		goto ek
	}
	iw = 0
el:
	dq = iw
	goto w
ei:
	pc = *(*int32)(unsafe.Add(a, uint32(l2)))
	c8 = pc
	bm = c7
	ig = c5
	ih = ie
	ii = c5
em:
	if bm != 0 {
		goto en
	}
	c9 = -1
eo:
	ij = 0
	ik = 16
	da = *(*int32)(unsafe.Add(a, uint32(c8)))
	db = int32(uint32(da) >> (uint(ik) % 32))
	if db != 0 {
		goto ep
	}
	il = ij
eq:
	im = 0
	if db != 0 {
		goto er
	}
	dc = da
es:
	dd = int32(uint32(dc) >> 8)
	if dd != 0 {
		goto et
	}
	in = im
eu:
	if dd != 0 {
		goto ev
	}
	de = dc
ew:
	df = int32(uint32(de) >> 4)
	if df != 0 {
		goto ex
	}
	io = 0
ey:
	if df != 0 {
		goto ez
	}
	dg = de
eA:
	dh = int32(uint32(dg) >> 2)
	if dh != 0 {
		goto eB
	}
	ip = 0
eC:
	if dh != 0 {
		goto eD
	}
	iq = dg
eE:
	if bm != 0 {
		goto eF
	}
	ir = il | base.B2i32(da != im) | in | io | ip + base.B2i32(1 < uint32(iq))
eG:
	is = (c9^-1)&32 + ig + ir
	it = 1
	iu = ih - it
	if iu != 0 {
		c8 = c8 + 4
		bm = bm - it
		ig = is
		ih = iu
		ii = c9
		goto em
	}
	iv = is
	goto ej
en:
	c9 = ii
	goto eo
ep:
	il = ik
	goto eq
er:
	dc = db
	goto es
et:
	in = 8
	goto eu
ev:
	de = dd
	goto ew
ex:
	io = 4
	goto ey
ez:
	dg = df
	goto eA
eB:
	ip = 2
	goto eC
eD:
	iq = dh
	goto eE
eF:
	ir = ij
	goto eG
ek:
	iw = iv
	goto el
bw:
	dq = 0
	goto w
bx:
	iz = iy
	goto by
bz:
	dk = dj
	goto bA
bB:
	iA = 8
	goto bC
bD:
	dm = dl
	goto bE
bF:
	iB = 4
	goto bG
bH:
	do = dn
	goto bI
bJ:
	iC = 2
	goto bK
bL:
	iD = dp
	goto bM
bN:
	pi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if pi <= 0 {
		goto eH
	}
	pj = *(*int32)(unsafe.Add(a, uint32(w)))
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	iF = pk & 1
eI:
	if iF != 0 {
		goto eJ
	}
eK:
	pn = Fn14418(m, w, w)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	if pn != 0 {
		I = I + 1
		goto y
	}
	c = b
	goto b
eH:
	iF = 0
	goto eI
eJ:
	pl = Fn14382(m, w, w, l2)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	if pl == 0 {
		c = b
		goto b
	}
	goto eK
bO:
	pp = Fn14421(m, e, e, I)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	if pp == 0 {
		c = b
		goto b
	}
	goto bP
bR:
	pu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if pu <= 0 {
		goto eL
	}
	pv = *(*int32)(unsafe.Add(a, uint32(s)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	iH = pw & 1
eM:
	if iH != 0 {
		goto eN
	}
eO:
	pz = Fn14418(m, s, s)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	if pz != 0 {
		N = N + 1
		goto bQ
	}
	c = b
	goto b
eL:
	iH = 0
	goto eM
eN:
	px = Fn14382(m, s, s, l2)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	if px == 0 {
		c = b
		goto b
	}
	goto eO
bS:
	pB = Fn14421(m, f, f, N)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	if pB == 0 {
		c = b
		goto b
	}
	goto bT
bU:
	iI = e
	goto bV
bW:
	iJ = 0
	jn = base.B2i32(f == iJ) - base.B2i32(e == iJ)
	goto ch
eP:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iV = bp - pG
	if iV != 0 {
		O = iV
		goto f
	}
	dA = 0
	if bp <= dA {
		O = dA
		goto f
	}
	iW = bp<<2 - 4
	dB = iW + bn
	iX = bp + 1
	dC = bo + iW
eQ:
	iY = *(*int32)(unsafe.Add(a, uint32(dC)))
	iZ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if iY == iZ {
		goto eR
	}
	if uint32(iZ) < uint32(iY) {
		goto eS
	}
	i2 = -1
eT:
	O = i2
	goto f
bX:
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if pF&4 == 0 {
		goto eP
	}
	goto bY
bZ:
	y = Y
	goto b0
eR:
	i0 = 4
	i1 = iX - 1
	if 2 <= i1 {
		dB = dB - i0
		iX = i1
		dC = dC - i0
		goto eQ
	}
	O = dA
	goto f
eS:
	i2 = 1
	goto eT
b3:
	pH = *(*int32)(unsafe.Add(a, uint32(bo+y<<2)))
	if pH != 0 {
		goto eU
	}
	br = -1
eV:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = br
	i4 = br ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i4
	i5 = 1
	dD = i4&i5 | br&bq
	dE = y + i5
	goto b4
eU:
	br = 0
	goto eV
b6:
	bt = 0
	goto b7
b8:
	bu = 0
	goto b9
ca:
	pK = *(*int32)(unsafe.Add(a, uint32(bn+y<<2)))
	if pK != 0 {
		goto eW
	}
	bv = -1
eX:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bv
	jf = bv ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = jf
	dF = jf | bv&aw
	dG = y + 1
	goto cb
eW:
	bv = 0
	goto eX
cd:
	bx = 0
	goto ce
cf:
	by = 0
	goto cg
ci:
	pN = Fn14382(m, w, w, s)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	if pN == 0 {
		c = b
		goto b
	}
	pP = Fn14381(m, e, e, f)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	if pP != 0 {
		goto cj
	}
	c = b
	goto b
cV:
	jp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < jp {
		goto eY
	}
	jF = dO
eZ:
	if dP != 0 {
		goto e0
	}
	jG = 0
e1:
	d9 = jG
	goto E
eY:
	pY = *(*int32)(unsafe.Add(a, uint32(d)))
	dR = pY
	bA = dQ
	jq = dO
	jr = jp
	js = dO
e2:
	if bA != 0 {
		goto e3
	}
	dS = -1
e4:
	jt = 0
	ju = 16
	dT = *(*int32)(unsafe.Add(a, uint32(dR)))
	dU = int32(uint32(dT) >> (uint(ju) % 32))
	if dU != 0 {
		goto e5
	}
	jv = jt
e6:
	jw = 0
	if dU != 0 {
		goto e7
	}
	dV = dT
e8:
	dW = int32(uint32(dV) >> 8)
	if dW != 0 {
		goto e9
	}
	jx = jw
fa:
	if dW != 0 {
		goto fb
	}
	dX = dV
fc:
	dY = int32(uint32(dX) >> 4)
	if dY != 0 {
		goto fd
	}
	jy = 0
fe:
	if dY != 0 {
		goto ff
	}
	dZ = dX
fg:
	d0 = int32(uint32(dZ) >> 2)
	if d0 != 0 {
		goto fh
	}
	jz = 0
fi:
	if d0 != 0 {
		goto fj
	}
	jA = dZ
fk:
	if bA != 0 {
		goto fl
	}
	jB = jv | base.B2i32(dT != jw) | jx | jy | jz + base.B2i32(1 < uint32(jA))
fm:
	jC = (dS^-1)&32 + jq + jB
	jD = 1
	jE = jr - jD
	if jE != 0 {
		dR = dR + 4
		bA = bA - jD
		jq = jC
		jr = jE
		js = dS
		goto e2
	}
	jF = jC
	goto eZ
e3:
	dS = js
	goto e4
e5:
	jv = ju
	goto e6
e7:
	dV = dU
	goto e8
e9:
	jx = 8
	goto fa
fb:
	dX = dW
	goto fc
fd:
	jy = 4
	goto fe
ff:
	dZ = dY
	goto fg
fh:
	jz = 2
	goto fi
fj:
	jA = d0
	goto fk
fl:
	jB = jt
	goto fm
e0:
	jG = jF
	goto e1
cW:
	d9 = 0
	goto E
cX:
	jJ = jI
	goto cY
cZ:
	d3 = d2
	goto c0
c1:
	jK = 8
	goto c2
c3:
	d5 = d4
	goto c4
c5:
	jL = 4
	goto c6
c7:
	d7 = d6
	goto c8
c9:
	jM = 2
	goto da
db:
	jN = d8
	goto dc
dd:
	jO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < jO {
		goto fn
	}
	j4 = ea
fo:
	if eb != 0 {
		goto fp
	}
	j5 = 0
fq:
	ev = j5
	goto F
fn:
	p1 = *(*int32)(unsafe.Add(a, uint32(h)))
	ed = p1
	bB = ec
	jP = ea
	jQ = jO
	jR = ea
fr:
	if bB != 0 {
		goto fs
	}
	ee = -1
ft:
	jS = 0
	jT = 16
	ef = *(*int32)(unsafe.Add(a, uint32(ed)))
	eg = int32(uint32(ef) >> (uint(jT) % 32))
	if eg != 0 {
		goto fu
	}
	jU = jS
fv:
	jV = 0
	if eg != 0 {
		goto fw
	}
	eh = ef
fx:
	ei = int32(uint32(eh) >> 8)
	if ei != 0 {
		goto fy
	}
	jW = jV
fz:
	if ei != 0 {
		goto fA
	}
	ej = eh
fB:
	ek = int32(uint32(ej) >> 4)
	if ek != 0 {
		goto fC
	}
	jX = 0
fD:
	if ek != 0 {
		goto fE
	}
	el = ej
fF:
	em = int32(uint32(el) >> 2)
	if em != 0 {
		goto fG
	}
	jY = 0
fH:
	if em != 0 {
		goto fI
	}
	jZ = el
fJ:
	if bB != 0 {
		goto fK
	}
	j0 = jU | base.B2i32(ef != jV) | jW | jX | jY + base.B2i32(1 < uint32(jZ))
fL:
	j1 = (ee^-1)&32 + jP + j0
	j2 = 1
	j3 = jQ - j2
	if j3 != 0 {
		ed = ed + 4
		bB = bB - j2
		jP = j1
		jQ = j3
		jR = ee
		goto fr
	}
	j4 = j1
	goto fo
fs:
	ee = jR
	goto ft
fu:
	jU = jT
	goto fv
fw:
	eh = eg
	goto fx
fy:
	jW = 8
	goto fz
fA:
	ej = ei
	goto fB
fC:
	jX = 4
	goto fD
fE:
	el = ek
	goto fF
fG:
	jY = 2
	goto fH
fI:
	jZ = em
	goto fJ
fK:
	j0 = jS
	goto fL
fp:
	j5 = j4
	goto fq
de:
	ev = 0
	goto F
df:
	j8 = j7
	goto dg
dh:
	ep = eo
	goto di
dj:
	j9 = 8
	goto dk
dl:
	er = eq
	goto dm
dn:
	ka = 4
	goto do
dp:
	et = es
	goto dq
dr:
	kb = 2
	goto ds
dt:
	kc = eu
	goto du
dv:
	p3 = Fn14348(m, g, 1)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	if p3 == 0 {
		c = b
		goto b
	}
	p5 = Fn14383(m, G, d, h)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	if p5 != 0 {
		goto l
	}
	c = b
	goto b
dw:
	kd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < kd {
		goto fM
	}
	kt = ew
fN:
	if ex != 0 {
		goto fO
	}
	ku = 0
fP:
	eR = ku
	goto G
fM:
	p8 = *(*int32)(unsafe.Add(a, uint32(d)))
	ez = p8
	bC = ey
	ke = ew
	kf = kd
	kg = ew
fQ:
	if bC != 0 {
		goto fR
	}
	eA = -1
fS:
	kh = 0
	ki = 16
	eB = *(*int32)(unsafe.Add(a, uint32(ez)))
	eC = int32(uint32(eB) >> (uint(ki) % 32))
	if eC != 0 {
		goto fT
	}
	kj = kh
fU:
	kk = 0
	if eC != 0 {
		goto fV
	}
	eD = eB
fW:
	eE = int32(uint32(eD) >> 8)
	if eE != 0 {
		goto fX
	}
	kl = kk
fY:
	if eE != 0 {
		goto fZ
	}
	eF = eD
f0:
	eG = int32(uint32(eF) >> 4)
	if eG != 0 {
		goto f1
	}
	km = 0
f2:
	if eG != 0 {
		goto f3
	}
	eH = eF
f4:
	eI = int32(uint32(eH) >> 2)
	if eI != 0 {
		goto f5
	}
	kn = 0
f6:
	if eI != 0 {
		goto f7
	}
	ko = eH
f8:
	if bC != 0 {
		goto f9
	}
	kp = kj | base.B2i32(eB != kk) | kl | km | kn + base.B2i32(1 < uint32(ko))
ga:
	kq = (eA^-1)&32 + ke + kp
	kr = 1
	ks = kf - kr
	if ks != 0 {
		ez = ez + 4
		bC = bC - kr
		ke = kq
		kf = ks
		kg = eA
		goto fQ
	}
	kt = kq
	goto fN
fR:
	eA = kg
	goto fS
fT:
	kj = ki
	goto fU
fV:
	eD = eC
	goto fW
fX:
	kl = 8
	goto fY
fZ:
	eF = eE
	goto f0
f1:
	km = 4
	goto f2
f3:
	eH = eG
	goto f4
f5:
	kn = 2
	goto f6
f7:
	ko = eI
	goto f8
f9:
	kp = kh
	goto ga
fO:
	ku = kt
	goto fP
dx:
	eR = 0
	goto G
dy:
	kx = kw
	goto dz
dA:
	eL = eK
	goto dB
dC:
	ky = 8
	goto dD
dE:
	eN = eM
	goto dF
dG:
	kz = 4
	goto dH
dI:
	eP = eO
	goto dJ
dK:
	kA = 2
	goto dL
dM:
	kB = eQ
	goto dN
dO:
	kC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < kC {
		goto gb
	}
	kS = eS
gc:
	if eT != 0 {
		goto gd
	}
	kT = 0
ge:
	fd = kT
	goto H
gb:
	qb = *(*int32)(unsafe.Add(a, uint32(h)))
	eV = qb
	bD = eU
	kD = eS
	kE = kC
	kF = eS
gf:
	if bD != 0 {
		goto gg
	}
	eW = -1
gh:
	kG = 0
	kH = 16
	eX = *(*int32)(unsafe.Add(a, uint32(eV)))
	eY = int32(uint32(eX) >> (uint(kH) % 32))
	if eY != 0 {
		goto gi
	}
	kI = kG
gj:
	kJ = 0
	if eY != 0 {
		goto gk
	}
	eZ = eX
gl:
	e0 = int32(uint32(eZ) >> 8)
	if e0 != 0 {
		goto gm
	}
	kK = kJ
gn:
	if e0 != 0 {
		goto gp
	}
	e1 = eZ
gq:
	e2 = int32(uint32(e1) >> 4)
	if e2 != 0 {
		goto gr
	}
	kL = 0
gs:
	if e2 != 0 {
		goto gt
	}
	e3 = e1
gu:
	e4 = int32(uint32(e3) >> 2)
	if e4 != 0 {
		goto gv
	}
	kM = 0
gw:
	if e4 != 0 {
		goto gx
	}
	kN = e3
gy:
	if bD != 0 {
		goto gz
	}
	kO = kI | base.B2i32(eX != kJ) | kK | kL | kM + base.B2i32(1 < uint32(kN))
gA:
	kP = (eW^-1)&32 + kD + kO
	kQ = 1
	kR = kE - kQ
	if kR != 0 {
		eV = eV + 4
		bD = bD - kQ
		kD = kP
		kE = kR
		kF = eW
		goto gf
	}
	kS = kP
	goto gc
gg:
	eW = kF
	goto gh
gi:
	kI = kH
	goto gj
gk:
	eZ = eY
	goto gl
gm:
	kK = 8
	goto gn
gp:
	e1 = e0
	goto gq
gr:
	kL = 4
	goto gs
gt:
	e3 = e2
	goto gu
gv:
	kM = 2
	goto gw
gx:
	kN = e4
	goto gy
gz:
	kO = kG
	goto gA
gd:
	kT = kS
	goto ge
dP:
	fd = 0
	goto H
dQ:
	kW = kV
	goto dR
dS:
	e7 = e6
	goto dT
dU:
	kX = 8
	goto dV
dW:
	e9 = e8
	goto dX
dY:
	kY = 4
	goto dZ
d0:
	fb = fa
	goto d1
d2:
	kZ = 2
	goto d3
d4:
	k0 = fc
	goto d5
d6:
	qd = Fn14417(m, D, h)
	a = m.M
	qe = m.ExcPending
	if qe != 0 {
		goto a
	}
	if qd == 0 {
		c = b
		goto b
	}
	fe = 0
	qf = m.G0
	n = qf - 16
	if D != 0 {
		goto gB
	}
	k1 = fe
gC:
	if k1 == 0 {
		goto gD
	}
	bE = *(*int32)(unsafe.Add(a, uint32(D)))
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if qg&4 == 0 {
		goto gE
	}
gF:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aa < ab {
		goto gG
	}
	z = ab
gH:
	if z <= 0 {
		bH = fe
		goto gI
	}
	ff = bF
	k3 = fe
	fg = bE
	k4 = z
gJ:
	ax = *(*int32)(unsafe.Add(a, uint32(ff)))
	ay = *(*int32)(unsafe.Add(a, uint32(fg)))
	k5 = ax ^ ay
	k6 = 31
	fh = (ax - ay ^ ay | k5 ^ ax) >> (uint(k6) % 32)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = fh
	k7 = -1
	k8 = fh ^ k7
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k8
	fi = (ay ^ (ax ^ (ay - ax) | k5)) >> (uint(k6) % 32)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = fi
	k9 = fi ^ k7
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k9
	la = 1
	lb = k9&(fh|k3&k8) | fi&la
	lc = 4
	ld = k4 - la
	if ld != 0 {
		ff = ff + lc
		k3 = lb
		fg = fg + lc
		k4 = ld
		goto gJ
	}
	bH = lb
gI:
	if aa <= ab {
		az = bH
		goto J
	}
	lm = aa - z
	if lm&1 != 0 {
		goto gK
	}
	fm = bH
	fn = z
gL:
	if lm == 1 {
		az = fm
		goto J
	}
	bJ = bF + fn<<2
	lp = aa - fn
	lq = fm
gM:
	qk = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if qk != 0 {
		goto gN
	}
	bK = -1
gO:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bK
	lr = -1
	ls = bK ^ lr
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ls
	ql = *(*int32)(unsafe.Add(a, uint32(bJ+4)))
	if ql != 0 {
		goto gP
	}
	bL = lr
gQ:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bL
	lt = bL ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = lt
	lu = 1
	lv = lt&lu | bL&(ls&lu|lq&bK)
	lw = lp - 2
	if lw != 0 {
		bJ = bJ + 8
		lp = lw
		lq = lv
		goto gM
	}
	az = lv
J:
	if ab <= aa {
		P = az
		goto h
	}
	lx = ab - z
	if lx&1 != 0 {
		goto gR
	}
	fo = az
	fp = z
gS:
	if lx == 1 {
		P = fo
		goto h
	}
	bN = bE + fp<<2
	lz = ab - fp
	lA = fo
gT:
	qn = *(*int32)(unsafe.Add(a, uint32(bN)))
	if qn != 0 {
		goto gU
	}
	bO = -1
gV:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bO
	lB = -1
	lC = bO ^ lB
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = lC
	qo = *(*int32)(unsafe.Add(a, uint32(bN+4)))
	if qo != 0 {
		goto gW
	}
	bP = lB
gX:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bP
	lD = bP ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = lD
	lE = lD | bP&(lC|lA&bO)
	lF = lz - 2
	if lF != 0 {
		bN = bN + 8
		lz = lF
		lA = lE
		goto gT
	}
	P = lE
h:
	lG = P
gY:
	if lG < 0 {
		goto gZ
	}
	qt = Fn14383(m, G, d, D)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	if qt == 0 {
		c = b
		goto b
	}
	qv = Fn14380(m, g, D, h)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	if qv == 0 {
		c = b
		goto b
	}
	fq = 0
	qx = m.G0
	o = qx - 16
	if g != 0 {
		goto g0
	}
	lH = fq
g1:
	if lH == 0 {
		goto g2
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if qy&4 == 0 {
		goto g3
	}
g4:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ac < ad {
		goto g5
	}
	A = ad
g6:
	if A <= 0 {
		bT = fq
		goto g7
	}
	fr = bR
	lJ = fq
	fs = bQ
	lK = A
g8:
	aA = *(*int32)(unsafe.Add(a, uint32(fr)))
	aB = *(*int32)(unsafe.Add(a, uint32(fs)))
	lL = aA ^ aB
	lM = 31
	ft = (aA - aB ^ aB | lL ^ aA) >> (uint(lM) % 32)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ft
	lN = -1
	lO = ft ^ lN
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = lO
	fu = (aB ^ (aA ^ (aB - aA) | lL)) >> (uint(lM) % 32)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = fu
	lP = fu ^ lN
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = lP
	lQ = 1
	lR = lP&(ft|lJ&lO) | fu&lQ
	lS = 4
	lT = lK - lQ
	if lT != 0 {
		fr = fr + lS
		lJ = lR
		fs = fs + lS
		lK = lT
		goto g8
	}
	bT = lR
g7:
	if ac <= ad {
		aC = bT
		goto K
	}
	l7 = ac - A
	if l7&1 != 0 {
		goto g9
	}
	fy = bT
	fz = A
ha:
	if l7 == 1 {
		aC = fy
		goto K
	}
	bV = bR + fz<<2
	ma = ac - fz
	mb = fy
hb:
	qC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if qC != 0 {
		goto hc
	}
	bW = -1
hd:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bW
	mc = -1
	md = bW ^ mc
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = md
	qD = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	if qD != 0 {
		goto he
	}
	bX = mc
hf:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bX
	me = bX ^ -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = me
	mf = 1
	mg = me&mf | bX&(md&mf|mb&bW)
	mh = ma - 2
	if mh != 0 {
		bV = bV + 8
		ma = mh
		mb = mg
		goto hb
	}
	aC = mg
K:
	if ad <= ac {
		Q = aC
		goto i
	}
	mi = ad - A
	if mi&1 != 0 {
		goto hg
	}
	fA = aC
	fB = A
hh:
	if mi == 1 {
		Q = fA
		goto i
	}
	bZ = bQ + fB<<2
	mk = ad - fB
	ml = fA
hi:
	qF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if qF != 0 {
		goto hj
	}
	b0 = -1
hk:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b0
	mm = -1
	mn = b0 ^ mm
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = mn
	qG = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	if qG != 0 {
		goto hl
	}
	b1 = mm
hm:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b1
	mo = b1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = mo
	mp = mo | b1&(mn|ml&b0)
	mq = mk - 2
	if mq != 0 {
		bZ = bZ + 8
		mk = mq
		ml = mp
		goto hi
	}
	Q = mp
i:
	mr = Q
hn:
	if mr < 0 {
		goto ho
	}
	qJ = Fn14348(m, g, 3)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	if qJ == 0 {
		c = b
		goto b
	}
	qL = Fn14383(m, G, G, h)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	if qL != 0 {
		goto l
	}
	c = b
	goto b
gB:
	k1 = d
	goto gC
gD:
	k2 = 0
	lG = base.B2i32(D == k2) - base.B2i32(d == k2)
	goto gY
hp:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(D)+4))
	le = bG - qi
	if le != 0 {
		P = le
		goto h
	}
	fj = 0
	if bG <= fj {
		P = fj
		goto h
	}
	lf = bG<<2 - 4
	fk = lf + bE
	lg = bG + 1
	fl = bF + lf
hq:
	lh = *(*int32)(unsafe.Add(a, uint32(fl)))
	li = *(*int32)(unsafe.Add(a, uint32(fk)))
	if lh == li {
		goto hr
	}
	if uint32(li) < uint32(lh) {
		goto hs
	}
	ll = -1
ht:
	P = ll
	goto h
gE:
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if qh&4 == 0 {
		goto hp
	}
	goto gF
gG:
	z = aa
	goto gH
hr:
	lj = 4
	lk = lg - 1
	if 2 <= lk {
		fk = fk - lj
		lg = lk
		fl = fl - lj
		goto hq
	}
	P = fj
	goto h
hs:
	ll = 1
	goto ht
gK:
	qj = *(*int32)(unsafe.Add(a, uint32(bF+z<<2)))
	if qj != 0 {
		goto hu
	}
	bI = -1
hv:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bI
	ln = bI ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ln
	lo = 1
	fm = ln&lo | bI&bH
	fn = z + lo
	goto gL
hu:
	bI = 0
	goto hv
gN:
	bK = 0
	goto gO
gP:
	bL = 0
	goto gQ
gR:
	qm = *(*int32)(unsafe.Add(a, uint32(bE+z<<2)))
	if qm != 0 {
		goto hw
	}
	bM = -1
hx:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bM
	ly = bM ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ly
	fo = ly | bM&az
	fp = z + 1
	goto gS
hw:
	bM = 0
	goto hx
gU:
	bO = 0
	goto gV
gW:
	bP = 0
	goto gX
gZ:
	qp = Fn14348(m, g, 1)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	if qp == 0 {
		c = b
		goto b
	}
	qr = Fn14383(m, G, d, h)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	if qr != 0 {
		goto l
	}
	c = b
	goto b
g0:
	lH = d
	goto g1
g2:
	lI = 0
	mr = base.B2i32(g == lI) - base.B2i32(d == lI)
	goto hn
hy:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lU = bS - qA
	if lU != 0 {
		Q = lU
		goto i
	}
	fv = 0
	if bS <= fv {
		Q = fv
		goto i
	}
	lV = bS<<2 - 4
	fw = lV + bQ
	lW = bS + 1
	fx = bR + lV
hz:
	lX = *(*int32)(unsafe.Add(a, uint32(fx)))
	lY = *(*int32)(unsafe.Add(a, uint32(fw)))
	if lX == lY {
		goto hA
	}
	if uint32(lY) < uint32(lX) {
		goto hB
	}
	l6 = -1
hC:
	Q = l6
	goto i
g3:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if qz&4 == 0 {
		goto hy
	}
	goto g4
g5:
	A = ac
	goto g6
hA:
	lZ = 4
	l5 = lW - 1
	if 2 <= l5 {
		fw = fw - lZ
		lW = l5
		fx = fx - lZ
		goto hz
	}
	Q = fv
	goto i
hB:
	l6 = 1
	goto hC
g9:
	qB = *(*int32)(unsafe.Add(a, uint32(bR+A<<2)))
	if qB != 0 {
		goto hD
	}
	bU = -1
hE:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bU
	l8 = bU ^ -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l8
	l9 = 1
	fy = l8&l9 | bU&bT
	fz = A + l9
	goto ha
hD:
	bU = 0
	goto hE
hc:
	bW = 0
	goto hd
he:
	bX = 0
	goto hf
hg:
	qE = *(*int32)(unsafe.Add(a, uint32(bQ+A<<2)))
	if qE != 0 {
		goto hF
	}
	bY = -1
hG:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bY
	mj = bY ^ -1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = mj
	fA = mj | bY&aC
	fB = A + 1
	goto hh
hF:
	bY = 0
	goto hG
hj:
	b0 = 0
	goto hk
hl:
	b1 = 0
	goto hm
ho:
	qH = Fn14348(m, g, 2)
	a = m.M
	qI = m.ExcPending
	if qI != 0 {
		goto a
	}
	if qH != 0 {
		goto l
	}
	c = b
	goto b
d7:
	qT = Fn14380(m, d, F, bz)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	if qT != 0 {
		goto eh
	}
	c = b
	goto b
hH:
	qX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	mv = base.B2i32(qX == 0)
	goto ea
d8:
	qV = *(*int32)(unsafe.Add(a, uint32(g)))
	qW = *(*int32)(unsafe.Add(a, uint32(qV)))
	if qW == mt {
		goto hH
	}
	goto d9
eb:
	qY = Fn14417(m, d, F)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	if qY != 0 {
		goto m
	}
	c = b
	goto b
hI:
	q2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	my = base.B2i32(q2 == 0)
	goto ee
ec:
	q0 = *(*int32)(unsafe.Add(a, uint32(g)))
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	if q1 == mw {
		goto hI
	}
	goto ed
ef:
	q3 = Fn14419(m, d, F, 2)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	if q3 != 0 {
		goto m
	}
	c = b
	goto b
eg:
	q6 = Fn14344(m, d, F)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	if q6 == 0 {
		c = b
		goto b
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(g)))
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = Fn14431(m, d, q9)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	if ra != 0 {
		goto m
	}
	c = b
	goto b
cm:
	rn = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if rn != 0 {
		goto L
	}
	fE = 0
	ro = m.G0
	p = ro - 16
	if l2 != 0 {
		goto hJ
	}
	mC = fE
hK:
	if mC == 0 {
		goto hL
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if rp&4 == 0 {
		goto hM
	}
hN:
	ae = *(*int32)(unsafe.Add(a, uint32(E)+4))
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if ae < af {
		goto hO
	}
	B = af
hP:
	if B <= 0 {
		b7 = fE
		goto hQ
	}
	fF = b5
	mE = fE
	fG = b4
	mF = B
hR:
	aD = *(*int32)(unsafe.Add(a, uint32(fF)))
	aE = *(*int32)(unsafe.Add(a, uint32(fG)))
	mG = aD ^ aE
	mH = 31
	fH = (aD - aE ^ aE | mG ^ aD) >> (uint(mH) % 32)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = fH
	mI = -1
	mJ = fH ^ mI
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = mJ
	fI = (aE ^ (aD ^ (aE - aD) | mG)) >> (uint(mH) % 32)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = fI
	mK = fI ^ mI
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = mK
	mL = 1
	mM = mK&(fH|mE&mJ) | fI&mL
	mN = 4
	mO = mF - mL
	if mO != 0 {
		fF = fF + mN
		mE = mM
		fG = fG + mN
		mF = mO
		goto hR
	}
	b7 = mM
hQ:
	if ae <= af {
		aF = b7
		goto M
	}
	mX = ae - B
	if mX&1 != 0 {
		goto hS
	}
	fM = b7
	fN = B
hT:
	if mX == 1 {
		aF = fM
		goto M
	}
	b9 = b5 + fN<<2
	m0 = ae - fN
	m1 = fM
hU:
	rt = *(*int32)(unsafe.Add(a, uint32(b9)))
	if rt != 0 {
		goto hV
	}
	ca = -1
hW:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ca
	m2 = -1
	m3 = ca ^ m2
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = m3
	ru = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	if ru != 0 {
		goto hX
	}
	cb = m2
hY:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cb
	m4 = cb ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = m4
	m5 = 1
	m6 = m4&m5 | cb&(m3&m5|m1&ca)
	m7 = m0 - 2
	if m7 != 0 {
		b9 = b9 + 8
		m0 = m7
		m1 = m6
		goto hU
	}
	aF = m6
M:
	if af <= ae {
		R = aF
		goto j
	}
	m8 = af - B
	if m8&1 != 0 {
		goto hZ
	}
	fO = aF
	fP = B
h0:
	if m8 == 1 {
		R = fO
		goto j
	}
	cd = b4 + fP<<2
	na = af - fP
	nb = fO
h1:
	rw = *(*int32)(unsafe.Add(a, uint32(cd)))
	if rw != 0 {
		goto h2
	}
	ce = -1
h3:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ce
	nc = -1
	nd = ce ^ nc
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = nd
	rx = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	if rx != 0 {
		goto h4
	}
	cf = nc
h5:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cf
	ne = cf ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ne
	nf = ne | cf&(nd|nb&ce)
	ng = na - 2
	if ng != 0 {
		cd = cd + 8
		na = ng
		nb = nf
		goto h1
	}
	R = nf
j:
	nh = R
h6:
	if 0 <= nh {
		goto L
	}
	ry = Fn14344(m, b, E)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
	if ry == 0 {
		c = b
		goto b
	}
	ag = b
	ah = q
	goto k
L:
	rA = Fn14384(m, b, E, l2, l3)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	if rA == 0 {
		c = b
		goto b
	}
	ag = b
	ah = q
	goto k
hJ:
	mC = E
	goto hK
hL:
	mD = 0
	nh = base.B2i32(l2 == mD) - base.B2i32(E == mD)
	goto h6
h7:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	rr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	mP = b6 - rr
	if mP != 0 {
		R = mP
		goto j
	}
	fJ = 0
	if b6 <= fJ {
		R = fJ
		goto j
	}
	mQ = b6<<2 - 4
	fK = mQ + b4
	mR = b6 + 1
	fL = b5 + mQ
h8:
	mS = *(*int32)(unsafe.Add(a, uint32(fL)))
	mT = *(*int32)(unsafe.Add(a, uint32(fK)))
	if mS == mT {
		goto h9
	}
	if uint32(mT) < uint32(mS) {
		goto ia
	}
	mW = -1
ib:
	R = mW
	goto j
hM:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if rq&4 == 0 {
		goto h7
	}
	goto hN
hO:
	B = ae
	goto hP
h9:
	mU = 4
	mV = mR - 1
	if 2 <= mV {
		fK = fK - mU
		mR = mV
		fL = fL - mU
		goto h8
	}
	R = fJ
	goto j
ia:
	mW = 1
	goto ib
hS:
	rs = *(*int32)(unsafe.Add(a, uint32(b5+B<<2)))
	if rs != 0 {
		goto ic
	}
	b8 = -1
id:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b8
	mY = b8 ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = mY
	mZ = 1
	fM = mY&mZ | b8&b7
	fN = B + mZ
	goto hT
ic:
	b8 = 0
	goto id
hV:
	ca = 0
	goto hW
hX:
	cb = 0
	goto hY
hZ:
	rv = *(*int32)(unsafe.Add(a, uint32(b4+B<<2)))
	if rv != 0 {
		goto ie
	}
	cc = -1
ig:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cc
	m9 = cc ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = m9
	fO = m9 | cc&aF
	fP = B + 1
	goto h0
ie:
	cc = 0
	goto ig
h2:
	ce = 0
	goto h3
h4:
	cf = 0
	goto h5
aa:
	nj = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if nj != 0 {
		goto ih
	}
	rD = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	nk = rD - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = nk
	fQ = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	rE = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(rE+nk<<2)))
	if uint32(fQ) <= uint32(cg) {
		goto N
	}
	nl = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ch = fQ - cg
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = nl - ch
	fR = 1
	fS = (nl - fR) & 15
	if ch&fR == 0 {
		fT = ch
		fU = fS
		goto O
	}
	nm = 1
	nn = ch - nm
	if fS != 0 {
		fT = nn
		fU = fS - nm
		goto O
	}
	rF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = rG
	fT = nn
	fU = 15
O:
	if fQ == cg+fR {
		goto N
	}
	fV = fU
	no = fT
ii:
	if fV == 0 {
		goto ij
	}
	fW = fV - 1
ik:
	if fW != 0 {
		goto il
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = rK
	np = 15
im:
	nq = no - 2
	if nq != 0 {
		fV = np
		no = nq
		goto ii
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = cg
	goto o
ih:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = nj - 1
	goto o
ij:
	rH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = rI
	fW = 15
	goto ik
il:
	np = fW - 1
	goto im
}
func Fn14575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, ay, g, h, r, az, n, aA, aB, aC, N, aD, O, aE, aF, aG int32
	var aH, aI, P, aJ, aK, A, aL, aM, aN, Q, aO, aP, aQ, aR, aS, ac int32
	var aT, ad, R, aU, aV, aW, ae, aX, b, aY, aZ, a0, S, a1, B, i int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, af, bb, T, bc, bd, ag, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, U, bp, ah, V, ai, bq int32
	var t, aj, br, W, y, e, bs, C, o, bt, D, X, ak, bu, u, al int32
	var bv, v, am, bw, Y, bx, by, bz, bA, bB, an, ao, bC, ap, bD, bE int32
	var bF, bG, bH, bI, s, aq, bJ, bK, bL, z, bM, ar, as, f, bN, w int32
	var Z, at, bO, p, E, bP, c, bQ, au, bR, bS, bT, bU, bV, bW, aa int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, F, q, b7, x, b8, b9 int32
	var ab, ca, cb, cc, cd, ce, av, aw, j, k, l, ax, G, H, I, J int32
	var K, cf, cg, ch, ci, L int32
	_, _ = aQ, a4
	d = 0
	ay = m.G0
	g = ay - 80
	m.G0 = g
	if l0 != 0 {
		goto m
	}
	h = d
n:
	r = Fn14543(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aA == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if O != 0 {
		goto p
	}
q:
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8981858, 333, 8452661)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 46, 179, P, P)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	L = P
f:
	m.G0 = g + 80
	return L
m:
	h = l0 + 8
	goto n
a:
	return 0
o:
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8981858, 327, 8452661)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 46, 178, N, N)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	L = N
	goto f
r:
	aK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	A = Fn14072(m, 23328664, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if A == 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	aQ = Fn16076(m, g+16, 50, aP, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if h == 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	ac = aS
u:
	if h == 0 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = aT
w:
	R = Fn15078(m, ac, g+16, ad)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if R == 0 {
		goto x
	}
	b = Fn15058(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if b == 0 {
		goto y
	}
	B = 0
	i = 1
	a2 = Fn15060(m, b, R, B, B, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		j = B
		k = b
		l = i
		goto b
	}
	a4 = Fn15073(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a7 = Fn15097(m, b, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 <= 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if T == 0 {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(T)))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bl = Fn15122(m, bf, bg, bh, bi, b, l2, bj, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto B
	}
	if l2 != 0 {
		goto C
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	z = Fn15838(m, bL, 8981858, 403)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	bN = m.G0
	w = bN - 16
	m.G0 = w
	Z = 0
	if b == Z {
		p = Z
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if at == 0 {
		p = Z
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	p = bO
i:
	if p < 4 {
		x = d
		goto e
	}
	if f < 0 {
		x = d
		goto e
	}
	E = p << 1
	if uint32(f) < uint32(E) {
		x = d
		goto e
	}
	bP = base.I32_rem_u_s(f, p)
	if bP != 0 {
		x = d
		goto e
	}
	c = Fn15838(m, f, 8981858, 219)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if c == 0 {
		x = d
		goto e
	}
	au = c + f
	bR = Fn15066(m, b, au-E, w+12, f+as-E, E)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		q = d
		goto c
	}
	bT = Fn15066(m, b, c, w+12, au-p, p)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		q = d
		goto c
	}
	bV = Fn15066(m, b, c, w+12, as, f-p)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		q = d
		goto c
	}
	aa = 0
	bX = Fn15071(m, b, aa, aa, aa)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		q = d
		goto c
	}
	bZ = Fn15066(m, b, c, w+12, c, f)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		q = d
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if (b1^b2)&(b3^b4)&(b5^b6) != 255 {
		q = d
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(f) < uint32(F+4) {
		q = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = F
	if F != 0 {
		goto D
	}
E:
	q = 1
c:
	Fn15843(m, c, f, 8981858, 252)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	x = q
e:
	m.G0 = w + 16
	if x == 0 {
		goto F
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(r)+20))
	Fn15843(m, cb, cc, 8981858, 414)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = z
	ce = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ce
	av = z
	aw = f
G:
	G = 1
	H = av
	I = b
	J = aw
	K = 0
h:
	Fn15057(m, R)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15059(m, I)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if K != 0 {
		goto H
	}
j:
	Fn14172(m, A)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	L = G
	goto f
p:
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	aF = Fn16077(m, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 893 {
		goto r
	}
	goto q
s:
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8981858, 341, 8452661)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 46, 176, Q, Q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	L = Q
	goto f
b:
	ax = 0
	G = j
	H = ax
	I = k
	J = ax
	K = l
	goto h
t:
	ac = 0
	goto u
v:
	ad = 0
	goto w
x:
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14960(m, 8981858, 350, 8452661)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = 0
	Fn14961(m, 46, 148, ae, ae)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	j = 0
	k = d
	l = 1
	goto b
y:
	Fn14959(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn14960(m, 8981858, 356, 8452661)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	S = 0
	Fn14961(m, 46, 524294, S, S)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	j = 0
	k = S
	l = 1
	goto b
z:
	Fn14959(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn14960(m, 8981858, 364, 8452661)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	af = 0
	Fn14961(m, 46, 102, af, af)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	j = B
	k = b
	l = i
	goto b
A:
	Fn14959(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn14960(m, 8981858, 373, 8452661)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 46, 176, 8697246, ag)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	j = ag
	k = b
	l = i
	goto b
B:
	Fn14959(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn14960(m, 8981858, 381, 8452661)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 46, 524294, U, U)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	j = U
	k = b
	l = i
	goto b
g:
	j = 0
	k = b
	l = i
	goto b
C:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+20))
	V = 0
	if b == V {
		t = V
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai == 0 {
		t = V
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	t = bq
k:
	if t == 0 {
		goto g
	}
	aj = t + ah + 3
	br = base.I32_rem_u_s(aj, t)
	W = 0
	if 255 < uint32(ah) {
		j = W
		k = b
		l = i
		goto b
	}
	y = aj - br
	if uint32(y) < uint32(t<<1) {
		j = W
		k = b
		l = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	e = Fn15838(m, y, 8981858, 392)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)+16))
	o = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bt = m.G0
	D = bt - 16
	m.G0 = D
	X = 0
	if b == X {
		u = X
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak == 0 {
		u = X
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	u = bu
l:
	if u == 0 {
		goto I
	}
	al = u + o + 3
	bv = base.I32_rem_u_s(al, u)
	if 255 < uint32(o) {
		goto J
	}
	v = al - bv
	if uint32(v) < uint32(u<<1) {
		goto K
	}
	if e != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = v
	s = 1
d:
	m.G0 = D + 16
	if s == 0 {
		G = W
		H = e
		I = b
		J = y
		K = i
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = e
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bJ
	av = e
	aw = y
	goto G
I:
	s = 0
	goto d
J:
	s = 0
	goto d
K:
	s = 0
	goto d
L:
	am = 4
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(o)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	Y = -1
	bx = bw ^ Y
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bx)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	bz = by ^ Y
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bz)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	bB = bA ^ Y
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bB)
	an = e + am
	if o != 0 {
		goto N
	}
O:
	if uint32(o+am) < uint32(v) {
		goto P
	}
Q:
	bF = Fn15065(m, b, e, D+12, e, v)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto R
	}
	bH = Fn15065(m, b, e, D+12, e, v)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		s = 0
		goto d
	}
	goto M
N:
	base.MemoryCopy(m, an, C, o)
	goto O
P:
	ao = 0
	if h == ao {
		goto S
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = bC
T:
	bD = Fn16293(m, ap, o+an, v-o-4, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD <= 0 {
		s = ao
		goto d
	}
	goto Q
S:
	ap = 0
	goto T
R:
	s = 0
	goto d
D:
	base.MemoryCopy(m, z, c+4, F)
	goto E
F:
	Fn14959(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn14960(m, 8981858, 410, 8452661)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 46, 180, ab, ab)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	G = ab
	H = z
	I = b
	J = f
	K = i
	goto h
H:
	Fn15843(m, H, J, 8981858, 426)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn14825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, C, cf, fA, fB, fC, cg, fD, fE, ch, ci, fF, fG, cj, fH, fI int32
	var fJ, fK, fL, ck, fM, D, fN, fO, cl, fP, t, fQ, fR, cm, fS, fT int32
	var fU, cn, fV, fW, fX, E, au, av, aw, fY, co, fZ, ax, O, cp, cq int32
	var cr, ay, cs, ct, az, aA, cu, cv, aB, aC, cw, aD, aE, cx, aF, aG int32
	var cy, cz, cA, cB, cC, cD, cE, cF, f0, aH, cG, cH, aI, cI, aJ, aK int32
	var cJ, aL, aM, cK, aN, aO, cL, cM, aP, F, aQ, cN, f1, f2, cO, f3 int32
	var f4, aR, f5, cP, c, f6, l, f7, g, f8, cQ, f9, ga, u, aS, gb int32
	var e, cR, cS, P, Q, gc, gd, v, w, h, aT, cT, aU, cU, G, H int32
	var cV, cW, aV, cX, cY, aW, cZ, c0, c1, c2, c3, R, ge, c4, aX, c5 int32
	var aY, c6, aZ, c7, c8, c9, da, db, S, dc, gf, T, dd, de, a0, a1 int32
	var U, df, dg, gg, V, dh, di, gh, W, dj, dk, dl, dm, I, dn, gi int32
	var X, do, a2, a3, Y, dp, dq, gj, Z, dr, ds, gk, aa, dt, du, dv int32
	var r, dw, gl, gm, dx, gn, dy, gp, gq, gr, gs, x, a4, gt, f, dz int32
	var dA, ab, ac, gu, gv, y, z, i, a5, dB, a6, dC, J, K, dD, dE int32
	var a7, dF, dG, a8, dH, dI, dJ, dK, dL, ad, gw, dM, a9, dN, ba, dO int32
	var bb, dP, dQ, dR, dS, dT, ae, dU, gx, af, dV, dW, bc, bd, ag, dX int32
	var dY, gy, ah, dZ, d0, gz, ai, d1, d2, d3, d4, L, d5, gA, aj, d6 int32
	var be, bf, ak, d7, d8, gB, al, d9, ea, gC, am, eb, ec, ed, s, ee int32
	var gD, gE, ef, gF, gG, gH, gI, eg, gJ, gK, eh, gL, gM, gN, n, ei int32
	var gO, ej, bg, gP, an, ek, ao, bh, bi, el, em, gQ, gR, bj, bk, bl int32
	var en, gS, gT, bm, gU, gV, eo, ep, gW, o, gX, gY, eq, gZ, A, g0 int32
	var g1, er, g2, B, g3, g4, es, g5, g6, g7, et, g8, g9, ha, bn, hb int32
	var N, bo, eu, hc, hd, ev, he, bp, hf, ew, b, hg, k, hh, p, hi int32
	var ap, hj, ex, hk, hl, bq, br, bs, hm, ey, hn, bt, aq, ez, eA, eB int32
	var bu, eC, eD, bv, bw, eE, eF, bx, by, eG, bz, bA, eH, bB, bC, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, ho, bD, eQ, eR, bE, eS, bF, bG, eT int32
	var bH, bI, eU, bJ, bK, eV, eW, bL, hp, hq, eX, hr, eY, hs, ht, hu int32
	var hv, bM, bN, bO, hw, eZ, hx, bP, ar, e0, e1, e2, bQ, e3, e4, bR int32
	var bS, e5, e6, bT, bU, e7, bV, bW, e8, bX, bY, e9, fa, fb, fc, fd int32
	var fe, ff, fg, hy, bZ, fh, fi, b0, fj, b1, b2, fk, b3, b4, fl, b5 int32
	var b6, fm, fn, b7, hz, hA, fo, hB, hC, hD, hE, fp, hF, hG, hH, hI int32
	var hJ, hK, hL, hM, fq, hN, hO, fr, hP, hQ, hR, j, fs, hS, ft, b8 int32
	var hT, as, fu, at, b9, ca, fv, fw, hU, hV, cb, cc, cd, fx, hW, hX int32
	var ce, hY, hZ, fy, fz, h0, q, h1, h2 int32
	d = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	cf = *(*int32)(unsafe.Add(a, uint32(C)+80))
	if cf != 0 {
		goto j
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if fA&1 != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	Fn14960(m, 8976546, 114, 8457462)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	cg = 0
	Fn14961(m, 16, 786689, cg, cg)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	return 0
j:
	fE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fE == C {
		goto E
	}
F:
	Fn14959(m)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	Fn14960(m, 8976546, 118, 8457462)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cj = 0
	Fn14961(m, 16, 101, cj, cj)
	a = m.M
	fH = m.ExcPending
	if fH == 0 {
		return 0
	}
a:
	return 0
h:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if fI&1 != 0 {
		goto G
	}
	h1 = m.T0[cf].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	return h1
E:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ch == 0 {
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ci == 0 {
		goto h
	}
	if ch == ci {
		goto h
	}
	goto F
G:
	fJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if fJ == 406 {
		goto H
	}
	if l3 == 0 {
		goto I
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if uint32(A) < 4 {
		goto k
	}
	if A&252 == 4 {
		goto k
	}
	Fn14959(m)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	Fn14960(m, 8976565, 289, 8457432)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	er = 0
	Fn14961(m, 16, 102, er, er)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	q = 0
d:
	return q
H:
	if l3 == 0 {
		goto J
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if uint32(D) < 4 {
		goto l
	}
	if D&252 == 4 {
		goto l
	}
	Fn14959(m)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	Fn14960(m, 8976526, 294, 8457403)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	cl = 0
	Fn14961(m, 16, 102, cl, cl)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	o = 0
e:
	return o
J:
	Fn14959(m)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	Fn14960(m, 8976526, 285, 8457403)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	ck = 0
	Fn14961(m, 16, 100, ck, ck)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	o = 0
	goto e
l:
	t = D & 254
	if base.B2i32(t != 0)&base.B2i32(t != 4) != 0 {
		goto m
	}
	if D&1 == 0 {
		goto m
	}
	Fn14959(m)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	Fn14960(m, 8976526, 298, 8457403)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	cm = 0
	Fn14961(m, 16, 102, cm, cm)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	o = 0
	goto e
m:
	if t == 0 {
		goto K
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aw = av - 1
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if fY&4 != 0 {
		goto L
	}
	if av == 0 {
		goto M
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(E)))
	aH = *(*int32)(unsafe.Add(a, uint32(f0+aw<<2)))
	cG = 0
	cH = 16
	aI = int32(uint32(aH) >> (uint(cH) % 32))
	if aI != 0 {
		goto N
	}
	cI = cG
O:
	if aI != 0 {
		goto P
	}
	aJ = aH
Q:
	aK = int32(uint32(aJ) >> 8)
	if aK != 0 {
		goto R
	}
	cJ = 0
S:
	if aK != 0 {
		goto T
	}
	aL = aJ
U:
	aM = int32(uint32(aL) >> 4)
	if aM != 0 {
		goto V
	}
	cK = 0
W:
	if aM != 0 {
		goto X
	}
	aN = aL
Y:
	aO = int32(uint32(aN) >> 2)
	if aO != 0 {
		goto Z
	}
	cL = 0
aa:
	if aO != 0 {
		goto ab
	}
	cM = aN
ac:
	aP = aw<<5 | base.B2i32(aH != cG) | cI | cJ | cK | cL + base.B2i32(1 < uint32(cM))
n:
	F = base.I32_div_s(aP+7, int32(8))
	aQ = 1
	if t == 2 {
		goto ad
	}
	cN = F<<(uint(aQ)%32) | aQ
ae:
	if cN != l3 {
		goto af
	}
	if l4 != 0 {
		cP = 0
		c = l4
		goto o
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aR = Fn14312(m, f4)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if aR != 0 {
		cP = aR
		c = aR
		goto o
	}
	o = 0
	goto e
K:
	if l3 != 1 {
		goto ag
	}
	fW = Fn14804(m, l0, l1)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	o = fW
	goto e
ag:
	Fn14959(m)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	Fn14960(m, 8976526, 304, 8457403)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	cn = 0
	Fn14961(m, 16, 102, cn, cn)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	o = 0
	goto e
L:
	co = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if 0 < co {
		goto ah
	}
	cE = au
ai:
	if av != 0 {
		goto aj
	}
	cF = 0
ak:
	aP = cF
	goto n
ah:
	fZ = *(*int32)(unsafe.Add(a, uint32(E)))
	ax = fZ
	O = aw
	cp = au
	cq = co
	cr = au
al:
	if O != 0 {
		goto am
	}
	ay = -1
an:
	cs = 0
	ct = 16
	az = *(*int32)(unsafe.Add(a, uint32(ax)))
	aA = int32(uint32(az) >> (uint(ct) % 32))
	if aA != 0 {
		goto ao
	}
	cu = cs
ap:
	cv = 0
	if aA != 0 {
		goto aq
	}
	aB = az
ar:
	aC = int32(uint32(aB) >> 8)
	if aC != 0 {
		goto as
	}
	cw = cv
at:
	if aC != 0 {
		goto au
	}
	aD = aB
av:
	aE = int32(uint32(aD) >> 4)
	if aE != 0 {
		goto aw
	}
	cx = 0
ax:
	if aE != 0 {
		goto ay
	}
	aF = aD
az:
	aG = int32(uint32(aF) >> 2)
	if aG != 0 {
		goto aA
	}
	cy = 0
aB:
	if aG != 0 {
		goto aC
	}
	cz = aF
aD:
	if O != 0 {
		goto aE
	}
	cA = cu | base.B2i32(az != cv) | cw | cx | cy + base.B2i32(1 < uint32(cz))
aF:
	cB = (ay^-1)&32 + cp + cA
	cC = 1
	cD = cq - cC
	if cD != 0 {
		ax = ax + 4
		O = O - cC
		cp = cB
		cq = cD
		cr = ay
		goto al
	}
	cE = cB
	goto ai
am:
	ay = cr
	goto an
ao:
	cu = ct
	goto ap
aq:
	aB = aA
	goto ar
as:
	cw = 8
	goto at
au:
	aD = aC
	goto av
aw:
	cx = 4
	goto ax
ay:
	aF = aE
	goto az
aA:
	cy = 2
	goto aB
aC:
	cz = aG
	goto aD
aE:
	cA = cs
	goto aF
aj:
	cF = cE
	goto ak
M:
	aP = 0
	goto n
N:
	cI = cH
	goto O
P:
	aJ = aI
	goto Q
R:
	cJ = 8
	goto S
T:
	aL = aK
	goto U
V:
	cK = 4
	goto W
X:
	aN = aM
	goto Y
Z:
	cL = 2
	goto aa
ab:
	cM = aO
	goto ac
ad:
	cN = F + aQ
	goto ae
af:
	Fn14959(m)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	Fn14960(m, 8976526, 315, 8457403)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	cO = 0
	Fn14961(m, 16, 102, cO, cO)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	o = 0
	goto e
o:
	Fn14317(m, c)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	l = Fn14319(m, c)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	g = Fn14319(m, c)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if g == 0 {
		n = d
		goto c
	}
	cQ = l2 + 1
	f9 = Fn14349(m, cQ, F, l)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if f9 == 0 {
		n = d
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aS = 0
	gb = m.G0
	e = gb - 16
	if u != 0 {
		goto aG
	}
	cR = aS
aH:
	if cR == 0 {
		goto aI
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if gc&4 == 0 {
		goto aJ
	}
aK:
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v < w {
		goto aL
	}
	h = w
aM:
	if h <= 0 {
		S = aS
		goto aN
	}
	aT = Q
	cT = aS
	aU = P
	cU = h
aO:
	G = *(*int32)(unsafe.Add(a, uint32(aT)))
	H = *(*int32)(unsafe.Add(a, uint32(aU)))
	cV = G ^ H
	cW = 31
	aV = (G - H ^ H | cV ^ G) >> (uint(cW) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aV
	cX = -1
	cY = aV ^ cX
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cY
	aW = (H ^ (G ^ (H - G) | cV)) >> (uint(cW) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aW
	cZ = aW ^ cX
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cZ
	c0 = 1
	c1 = cZ&(aV|cT&cY) | aW&c0
	c2 = 4
	c3 = cU - c0
	if c3 != 0 {
		aT = aT + c2
		cT = c1
		aU = aU + c2
		cU = c3
		goto aO
	}
	S = c1
aN:
	if v <= w {
		I = S
		goto p
	}
	dc = v - h
	if dc&1 != 0 {
		goto aP
	}
	a0 = S
	a1 = h
aQ:
	if dc == 1 {
		I = a0
		goto p
	}
	U = Q + a1<<2
	df = v - a1
	dg = a0
aR:
	gg = *(*int32)(unsafe.Add(a, uint32(U)))
	if gg != 0 {
		goto aS
	}
	V = -1
aT:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	dh = -1
	di = V ^ dh
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = di
	gh = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if gh != 0 {
		goto aU
	}
	W = dh
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = W
	dj = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dj
	dk = 1
	dl = dj&dk | W&(di&dk|dg&V)
	dm = df - 2
	if dm != 0 {
		U = U + 8
		df = dm
		dg = dl
		goto aR
	}
	I = dl
p:
	if w <= v {
		r = I
		goto f
	}
	dn = w - h
	if dn&1 != 0 {
		goto aW
	}
	a2 = I
	a3 = h
aX:
	if dn == 1 {
		r = a2
		goto f
	}
	Y = P + a3<<2
	dp = w - a3
	dq = a2
aY:
	gj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if gj != 0 {
		goto aZ
	}
	Z = -1
a0:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Z
	dr = -1
	ds = Z ^ dr
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ds
	gk = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if gk != 0 {
		goto a1
	}
	aa = dr
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	dt = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dt
	du = dt | aa&(ds|dq&Z)
	dv = dp - 2
	if dv != 0 {
		Y = Y + 8
		dp = dv
		dq = du
		goto aY
	}
	r = du
f:
	dw = r
a3:
	if 0 <= dw {
		goto a4
	}
	dy = D & 1
	if t == 2 {
		goto a5
	}
	gr = Fn14349(m, cQ+F, F, g)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	if gr == 0 {
		n = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = 0
	gt = m.G0
	f = gt - 16
	if x != 0 {
		goto a6
	}
	dz = a4
a7:
	if dz == 0 {
		goto a8
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if gu&4 == 0 {
		goto a9
	}
ba:
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y < z {
		goto bb
	}
	i = z
bc:
	if i <= 0 {
		ae = a4
		goto bd
	}
	a5 = ac
	dB = a4
	a6 = ab
	dC = i
be:
	J = *(*int32)(unsafe.Add(a, uint32(a5)))
	K = *(*int32)(unsafe.Add(a, uint32(a6)))
	dD = J ^ K
	dE = 31
	a7 = (J - K ^ K | dD ^ J) >> (uint(dE) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a7
	dF = -1
	dG = a7 ^ dF
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dG
	a8 = (K ^ (J ^ (K - J) | dD)) >> (uint(dE) % 32)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a8
	dH = a8 ^ dF
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dH
	dI = 1
	dJ = dH&(a7|dB&dG) | a8&dI
	dK = 4
	dL = dC - dI
	if dL != 0 {
		a5 = a5 + dK
		dB = dJ
		a6 = a6 + dK
		dC = dL
		goto be
	}
	ae = dJ
bd:
	if y <= z {
		L = ae
		goto q
	}
	dU = y - i
	if dU&1 != 0 {
		goto bf
	}
	bc = ae
	bd = i
bg:
	if dU == 1 {
		L = bc
		goto q
	}
	ag = ac + bd<<2
	dX = y - bd
	dY = bc
bh:
	gy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if gy != 0 {
		goto bi
	}
	ah = -1
bj:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	dZ = -1
	d0 = ah ^ dZ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d0
	gz = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if gz != 0 {
		goto bk
	}
	ai = dZ
bl:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ai
	d1 = ai ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d1
	d2 = 1
	d3 = d1&d2 | ai&(d0&d2|dY&ah)
	d4 = dX - 2
	if d4 != 0 {
		ag = ag + 8
		dX = d4
		dY = d3
		goto bh
	}
	L = d3
q:
	if z <= y {
		s = L
		goto g
	}
	d5 = z - i
	if d5&1 != 0 {
		goto bm
	}
	be = L
	bf = i
bn:
	if d5 == 1 {
		s = be
		goto g
	}
	ak = ab + bf<<2
	d7 = z - bf
	d8 = be
bo:
	gB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if gB != 0 {
		goto bp
	}
	al = -1
bq:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	d9 = -1
	ea = al ^ d9
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ea
	gC = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if gC != 0 {
		goto br
	}
	am = d9
bs:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = am
	eb = am ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eb
	ec = eb | am&(ea|d8&al)
	ed = d7 - 2
	if ed != 0 {
		ak = ak + 8
		d7 = ed
		d8 = ec
		goto bo
	}
	s = ec
g:
	ee = s
bt:
	if 0 <= ee {
		goto bu
	}
	if t != 6 {
		goto r
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if gG <= 0 {
		goto bv
	}
	gH = *(*int32)(unsafe.Add(a, uint32(g)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	eg = gI & 1
bw:
	if eg == dy {
		goto r
	}
	Fn14959(m)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	Fn14960(m, 8976526, 350, 8457403)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	eh = 0
	Fn14961(m, 16, 102, eh, eh)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	n = d
c:
	if c != 0 {
		goto bx
	}
s:
	Fn14316(m, cP)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	o = n
	goto e
aG:
	cR = l
	goto aH
aI:
	cS = 0
	dw = base.B2i32(u == cS) - base.B2i32(l == cS)
	goto a3
by:
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c4 = R - ge
	if c4 != 0 {
		r = c4
		goto f
	}
	aX = 0
	if R <= aX {
		r = aX
		goto f
	}
	c5 = R<<2 - 4
	aY = c5 + P
	c6 = R + 1
	aZ = Q + c5
bz:
	c7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if c7 == c8 {
		goto bA
	}
	if uint32(c8) < uint32(c7) {
		goto bB
	}
	db = -1
bC:
	r = db
	goto f
aJ:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if gd&4 == 0 {
		goto by
	}
	goto aK
aL:
	h = v
	goto aM
bA:
	c9 = 4
	da = c6 - 1
	if 2 <= da {
		aY = aY - c9
		c6 = da
		aZ = aZ - c9
		goto bz
	}
	r = aX
	goto f
bB:
	db = 1
	goto bC
aP:
	gf = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	if gf != 0 {
		goto bD
	}
	T = -1
bE:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	dd = T ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = dd
	de = 1
	a0 = dd&de | T&S
	a1 = h + de
	goto aQ
bD:
	T = 0
	goto bE
aS:
	V = 0
	goto aT
aU:
	W = 0
	goto aV
aW:
	gi = *(*int32)(unsafe.Add(a, uint32(P+h<<2)))
	if gi != 0 {
		goto bF
	}
	X = -1
bG:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	do = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = do
	a2 = do | X&I
	a3 = h + 1
	goto aX
bF:
	X = 0
	goto bG
aZ:
	Z = 0
	goto a0
a1:
	aa = 0
	goto a2
a4:
	Fn14959(m)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	Fn14960(m, 8976526, 334, 8457403)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	dx = 0
	Fn14961(m, 16, 102, dx, dx)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	n = d
	goto c
t:
	n = 1
	goto c
a5:
	gp = Fn14823(m, l0, l1, l, dy, c)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if gp != 0 {
		goto t
	}
	n = d
	goto c
a6:
	dz = g
	goto a7
a8:
	dA = 0
	ee = base.B2i32(x == dA) - base.B2i32(g == dA)
	goto bt
bH:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dM = ad - gw
	if dM != 0 {
		s = dM
		goto g
	}
	a9 = 0
	if ad <= a9 {
		s = a9
		goto g
	}
	dN = ad<<2 - 4
	ba = dN + ab
	dO = ad + 1
	bb = ac + dN
bI:
	dP = *(*int32)(unsafe.Add(a, uint32(bb)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if dP == dQ {
		goto bJ
	}
	if uint32(dQ) < uint32(dP) {
		goto bK
	}
	dT = -1
bL:
	s = dT
	goto g
a9:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if gv&4 == 0 {
		goto bH
	}
	goto ba
bb:
	i = y
	goto bc
bJ:
	dR = 4
	dS = dO - 1
	if 2 <= dS {
		ba = ba - dR
		dO = dS
		bb = bb - dR
		goto bI
	}
	s = a9
	goto g
bK:
	dT = 1
	goto bL
bf:
	gx = *(*int32)(unsafe.Add(a, uint32(ac+i<<2)))
	if gx != 0 {
		goto bM
	}
	af = -1
bN:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = af
	dV = af ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = dV
	dW = 1
	bc = dV&dW | af&ae
	bd = i + dW
	goto bg
bM:
	af = 0
	goto bN
bi:
	ah = 0
	goto bj
bk:
	ai = 0
	goto bl
bm:
	gA = *(*int32)(unsafe.Add(a, uint32(ab+i<<2)))
	if gA != 0 {
		goto bO
	}
	aj = -1
bP:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aj
	d6 = aj ^ -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d6
	be = d6 | aj&L
	bf = i + 1
	goto bn
bO:
	aj = 0
	goto bP
bp:
	al = 0
	goto bq
br:
	am = 0
	goto bs
bu:
	Fn14959(m)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	Fn14960(m, 8976526, 345, 8457403)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	ef = 0
	Fn14961(m, 16, 102, ef, ef)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	n = d
	goto c
r:
	gM = Fn14805(m, l0, l1, l, g, c)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM != 0 {
		goto t
	}
	n = d
	goto c
bv:
	eg = 0
	goto bw
bx:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ei != 0 {
		goto bQ
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ej = gO - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ej
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = *(*int32)(unsafe.Add(a, uint32(gP+ej<<2)))
	if uint32(bg) <= uint32(an) {
		goto u
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = bg - an
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ek - ao
	bh = 1
	bi = (ek - bh) & 15
	if ao&bh == 0 {
		bj = ao
		bk = bi
		goto v
	}
	el = 1
	em = ao - el
	if bi != 0 {
		bj = em
		bk = bi - el
		goto v
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gR
	bj = em
	bk = 15
v:
	if bg == an+bh {
		goto u
	}
	bl = bk
	en = bj
bR:
	if bl == 0 {
		goto bS
	}
	bm = bl - 1
bT:
	if bm != 0 {
		goto bU
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gV
	eo = 15
bV:
	ep = en - 2
	if ep != 0 {
		bl = eo
		en = ep
		goto bR
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an
	goto s
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ei - 1
	goto s
bS:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gT
	bm = 15
	goto bT
bU:
	eo = bm - 1
	goto bV
I:
	Fn14959(m)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	Fn14960(m, 8976565, 268, 8457432)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	eq = 0
	Fn14961(m, 16, 100, eq, eq)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	q = 0
	goto d
k:
	B = A & 254
	if base.B2i32(B != 0)&base.B2i32(B != 4) != 0 {
		goto w
	}
	if A&1 == 0 {
		goto w
	}
	Fn14959(m)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	Fn14960(m, 8976565, 293, 8457432)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	es = 0
	Fn14961(m, 16, 102, es, es)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	q = 0
	goto d
w:
	if B == 0 {
		goto bW
	}
	bn = Fn14801(m, l0)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	N = base.I32_div_s(bn+7, int32(8))
	bo = 1
	if B == 2 {
		goto bX
	}
	eu = N<<(uint(bo)%32) | bo
bY:
	if eu != l3 {
		goto bZ
	}
	if l4 != 0 {
		ew = 0
		b = l4
		goto x
	}
	bp = Fn14313(m)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if bp != 0 {
		ew = bp
		b = bp
		goto x
	}
	q = 0
	goto d
bW:
	if l3 != 1 {
		goto b0
	}
	g9 = Fn14804(m, l0, l1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	q = g9
	goto d
b0:
	Fn14959(m)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	Fn14960(m, 8976565, 300, 8457432)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	et = 0
	Fn14961(m, 16, 102, et, et)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	q = 0
	goto d
bX:
	eu = N + bo
	goto bY
bZ:
	Fn14959(m)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	Fn14960(m, 8976565, 312, 8457432)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	ev = 0
	Fn14961(m, 16, 102, ev, ev)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	q = 0
	goto d
x:
	Fn14317(m, b)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	k = Fn14319(m, b)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	p = Fn14319(m, b)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	ap = Fn14319(m, b)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	if ap == 0 {
		j = d
		goto b
	}
	ex = l2 + 1
	hk = Fn14349(m, ex, N, k)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if hk == 0 {
		j = d
		goto b
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bs = br - 1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if hm&4 != 0 {
		goto b1
	}
	if br == 0 {
		goto b2
	}
	ho = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = *(*int32)(unsafe.Add(a, uint32(ho+bs<<2)))
	eQ = 0
	eR = 16
	bE = int32(uint32(bD) >> (uint(eR) % 32))
	if bE != 0 {
		goto b3
	}
	eS = eQ
b4:
	if bE != 0 {
		goto b5
	}
	bF = bD
b6:
	bG = int32(uint32(bF) >> 8)
	if bG != 0 {
		goto b7
	}
	eT = 0
b8:
	if bG != 0 {
		goto b9
	}
	bH = bF
ca:
	bI = int32(uint32(bH) >> 4)
	if bI != 0 {
		goto cb
	}
	eU = 0
cc:
	if bI != 0 {
		goto cd
	}
	bJ = bH
ce:
	bK = int32(uint32(bJ) >> 2)
	if bK != 0 {
		goto cf
	}
	eV = 0
cg:
	if bK != 0 {
		goto ch
	}
	eW = bJ
ci:
	bL = bs<<5 | base.B2i32(bD != eQ) | eS | eT | eU | eV + base.B2i32(1 < uint32(eW))
y:
	if bn < bL {
		goto cj
	}
	eY = A & 1
	if B == 2 {
		goto ck
	}
	hu = Fn14349(m, ex+N, N, p)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu == 0 {
		j = d
		goto b
	}
	bM = 0
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bO = bN - 1
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if hw&4 != 0 {
		goto cl
	}
	if bN == 0 {
		goto cm
	}
	hy = *(*int32)(unsafe.Add(a, uint32(p)))
	bZ = *(*int32)(unsafe.Add(a, uint32(hy+bO<<2)))
	fh = 0
	fi = 16
	b0 = int32(uint32(bZ) >> (uint(fi) % 32))
	if b0 != 0 {
		goto cn
	}
	fj = fh
co:
	if b0 != 0 {
		goto cp
	}
	b1 = bZ
cq:
	b2 = int32(uint32(b1) >> 8)
	if b2 != 0 {
		goto cr
	}
	fk = 0
cs:
	if b2 != 0 {
		goto ct
	}
	b3 = b1
cu:
	b4 = int32(uint32(b3) >> 4)
	if b4 != 0 {
		goto cv
	}
	fl = 0
cw:
	if b4 != 0 {
		goto cx
	}
	b5 = b3
cy:
	b6 = int32(uint32(b5) >> 2)
	if b6 != 0 {
		goto cz
	}
	fm = 0
cA:
	if b6 != 0 {
		goto cB
	}
	fn = b5
cC:
	b7 = bO<<5 | base.B2i32(bZ != fh) | fj | fk | fl | fm + base.B2i32(1 < uint32(fn))
z:
	if bn < b7 {
		goto cD
	}
	if B != 6 {
		goto i
	}
	hC = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if hC == 0 {
		goto cE
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l0)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+136))
	hI = m.T0[hH].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, ap, p, k, b)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	if hI == 0 {
		j = d
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if hK <= 0 {
		goto cF
	}
	hL = *(*int32)(unsafe.Add(a, uint32(ap)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	fq = hM & 1
cG:
	if fq == eY {
		goto i
	}
	Fn14959(m)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	Fn14960(m, 8976565, 363, 8457432)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	fr = 0
	Fn14961(m, 16, 102, fr, fr)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	j = d
b:
	if b != 0 {
		goto cH
	}
A:
	Fn14316(m, ew)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	q = j
	goto d
b1:
	ey = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < ey {
		goto cI
	}
	eO = bq
cJ:
	if br != 0 {
		goto cK
	}
	eP = 0
cL:
	bL = eP
	goto y
cI:
	hn = *(*int32)(unsafe.Add(a, uint32(k)))
	bt = hn
	aq = bs
	ez = bq
	eA = ey
	eB = bq
cM:
	if aq != 0 {
		goto cN
	}
	bu = -1
cO:
	eC = 0
	eD = 16
	bv = *(*int32)(unsafe.Add(a, uint32(bt)))
	bw = int32(uint32(bv) >> (uint(eD) % 32))
	if bw != 0 {
		goto cP
	}
	eE = eC
cQ:
	eF = 0
	if bw != 0 {
		goto cR
	}
	bx = bv
cS:
	by = int32(uint32(bx) >> 8)
	if by != 0 {
		goto cT
	}
	eG = eF
cU:
	if by != 0 {
		goto cV
	}
	bz = bx
cW:
	bA = int32(uint32(bz) >> 4)
	if bA != 0 {
		goto cX
	}
	eH = 0
cY:
	if bA != 0 {
		goto cZ
	}
	bB = bz
c0:
	bC = int32(uint32(bB) >> 2)
	if bC != 0 {
		goto c1
	}
	eI = 0
c2:
	if bC != 0 {
		goto c3
	}
	eJ = bB
c4:
	if aq != 0 {
		goto c5
	}
	eK = eE | base.B2i32(bv != eF) | eG | eH | eI + base.B2i32(1 < uint32(eJ))
c6:
	eL = (bu^-1)&32 + ez + eK
	eM = 1
	eN = eA - eM
	if eN != 0 {
		bt = bt + 4
		aq = aq - eM
		ez = eL
		eA = eN
		eB = bu
		goto cM
	}
	eO = eL
	goto cJ
cN:
	bu = eB
	goto cO
cP:
	eE = eD
	goto cQ
cR:
	bx = bw
	goto cS
cT:
	eG = 8
	goto cU
cV:
	bz = by
	goto cW
cX:
	eH = 4
	goto cY
cZ:
	bB = bA
	goto c0
c1:
	eI = 2
	goto c2
c3:
	eJ = bC
	goto c4
c5:
	eK = eC
	goto c6
cK:
	eP = eO
	goto cL
b2:
	bL = 0
	goto y
b3:
	eS = eR
	goto b4
b5:
	bF = bE
	goto b6
b7:
	eT = 8
	goto b8
b9:
	bH = bG
	goto ca
cb:
	eU = 4
	goto cc
cd:
	bJ = bI
	goto ce
cf:
	eV = 2
	goto cg
ch:
	eW = bK
	goto ci
cj:
	Fn14959(m)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	Fn14960(m, 8976565, 334, 8457432)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	eX = 0
	Fn14961(m, 16, 102, eX, eX)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	j = d
	goto b
B:
	j = 1
	goto b
ck:
	hs = Fn14823(m, l0, l1, k, eY, b)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs != 0 {
		goto B
	}
	j = d
	goto b
cl:
	eZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 < eZ {
		goto c7
	}
	ff = bM
c8:
	if bN != 0 {
		goto c9
	}
	fg = 0
da:
	b7 = fg
	goto z
c7:
	hx = *(*int32)(unsafe.Add(a, uint32(p)))
	bP = hx
	ar = bO
	e0 = bM
	e1 = eZ
	e2 = bM
db:
	if ar != 0 {
		goto dc
	}
	bQ = -1
dd:
	e3 = 0
	e4 = 16
	bR = *(*int32)(unsafe.Add(a, uint32(bP)))
	bS = int32(uint32(bR) >> (uint(e4) % 32))
	if bS != 0 {
		goto de
	}
	e5 = e3
df:
	e6 = 0
	if bS != 0 {
		goto dg
	}
	bT = bR
dh:
	bU = int32(uint32(bT) >> 8)
	if bU != 0 {
		goto di
	}
	e7 = e6
dj:
	if bU != 0 {
		goto dk
	}
	bV = bT
dl:
	bW = int32(uint32(bV) >> 4)
	if bW != 0 {
		goto dm
	}
	e8 = 0
dn:
	if bW != 0 {
		goto do
	}
	bX = bV
dp:
	bY = int32(uint32(bX) >> 2)
	if bY != 0 {
		goto dq
	}
	e9 = 0
dr:
	if bY != 0 {
		goto ds
	}
	fa = bX
dt:
	if ar != 0 {
		goto du
	}
	fb = e5 | base.B2i32(bR != e6) | e7 | e8 | e9 + base.B2i32(1 < uint32(fa))
dv:
	fc = (bQ^-1)&32 + e0 + fb
	fd = 1
	fe = e1 - fd
	if fe != 0 {
		bP = bP + 4
		ar = ar - fd
		e0 = fc
		e1 = fe
		e2 = bQ
		goto db
	}
	ff = fc
	goto c8
dc:
	bQ = e2
	goto dd
de:
	e5 = e4
	goto df
dg:
	bT = bS
	goto dh
di:
	e7 = 8
	goto dj
dk:
	bV = bU
	goto dl
dm:
	e8 = 4
	goto dn
do:
	bX = bW
	goto dp
dq:
	e9 = 2
	goto dr
ds:
	fa = bY
	goto dt
du:
	fb = e3
	goto dv
c9:
	fg = ff
	goto da
cm:
	b7 = 0
	goto z
cn:
	fj = fi
	goto co
cp:
	b1 = b0
	goto cq
cr:
	fk = 8
	goto cs
ct:
	b3 = b2
	goto cu
cv:
	fl = 4
	goto cw
cx:
	b5 = b4
	goto cy
cz:
	fm = 2
	goto cA
cB:
	fn = b6
	goto cC
cD:
	Fn14959(m)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	Fn14960(m, 8976565, 345, 8457432)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	fo = 0
	Fn14961(m, 16, 102, fo, fo)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	j = d
	goto b
i:
	hQ = Fn14805(m, l0, l1, k, p, b)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	if hQ == 0 {
		j = d
		goto b
	}
	goto B
cE:
	if A&1 == 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	Fn14960(m, 8976565, 356, 8457432)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	fp = 0
	Fn14961(m, 16, 102, fp, fp)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	j = d
	goto b
cF:
	fq = 0
	goto cG
cH:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if fs != 0 {
		goto dw
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ft = hS - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ft
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	as = *(*int32)(unsafe.Add(a, uint32(hT+ft<<2)))
	if uint32(b8) <= uint32(as) {
		goto C
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = b8 - as
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fu - at
	b9 = 1
	ca = (fu - b9) & 15
	if at&b9 == 0 {
		cb = at
		cc = ca
		goto D
	}
	fv = 1
	fw = at - fv
	if ca != 0 {
		cb = fw
		cc = ca - fv
		goto D
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hV
	cb = fw
	cc = 15
D:
	if b8 == as+b9 {
		goto C
	}
	cd = cc
	fx = cb
dx:
	if cd == 0 {
		goto dy
	}
	ce = cd - 1
dz:
	if ce != 0 {
		goto dA
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hZ
	fy = 15
dB:
	fz = fx - 2
	if fz != 0 {
		cd = fy
		fx = fz
		goto dx
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	goto A
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fs - 1
	goto A
dy:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hX
	ce = 15
	goto dz
dA:
	fy = ce - 1
	goto dB
}
func Fn16527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, aR, b, aS, aT, aU, aV, R, aW, aX, aY, aZ, a0, t, a1, a2 int32
	var a3, S, a4, a5, a6, a7, a8, a9, ba, bb, T, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, u, bn, bo, bp, bq, br, f, bs, bt, bu int32
	var bv, bw, bx, v, w, x, y, z, A, by, o, bz, U, bA, bB, bC int32
	var B, V, W, C, X, Y, D, bD, bE, E, bF, Z, aa, ab, bG, bH int32
	var F, ac, ad, ae, af, ag, ah, ai, j, G, H, I, J, K, L, aj int32
	var ak, al, bI, am, an, ao, ap, aq, bJ, bK, ar, as, p, h, k, i int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, at, au, av, aw, ax int32
	var ay, bW, bX, bY, bZ, q, N, az, aA, O, l, b0, b1, aB, b2, aC int32
	var P, b3, r, d, b4, b5, b6, aD, n, s, b7, b8, b9, e, ca, cb int32
	var cc, aE, cd, ce, cf, aF, aG, cg, ch, ci, cj, ck, cl, aH, cm, cn int32
	var co, cp, aI, cq, aJ, cr, aK, aL, cs, ct, cu, cv, cw, c, cx, aM int32
	var aN, aO, cy, cz, Q, cA, aP, aQ int32
	g = 0
	aR = m.G0
	b = aR - 192
	m.G0 = b
	aS = Fn14242(m, l0, 9336573, 21)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS <= 0 {
		goto c
	}
	aU = Fn14242(m, l0, 9337471, 10)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU <= 0 {
		goto c
	}
	R = Fn16875(m, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if R == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 9355702
	aZ = Fn14268(m, l0, 9344345, b+176)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ <= 0 {
		goto c
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 32
	t = 0
	a1 = Fn14268(m, l0, 8989028, b+144)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 <= 0 {
		c = t
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = 0
	a4 = Fn14057(m, l0, a3, S, S)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 <= 0 {
		c = t
		goto b
	}
	a6 = Fn14242(m, l0, 9355080, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 <= 0 {
		c = t
		goto b
	}
	a8 = Fn14242(m, l0, 9337137, 33)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 9355702
	ba = Fn14268(m, l0, 9296300, b+128)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba <= 0 {
		goto c
	}
	T = b + 188
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if T != 0 {
		goto n
	}
o:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bg = Fn14043(m, l0, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg <= 0 {
		goto c
	}
	bi = Fn14245(m, l0, 9355080)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi <= 0 {
		goto c
	}
	if l1 != 0 {
		goto p
	}
	u = 0
q:
	if u == 0 {
		goto r
	}
	bq = Fn15613(m, l0, u)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq <= 0 {
		goto c
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 9355702
	f = 0
	bs = Fn14268(m, l0, 9336892, b+96)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs <= 0 {
		c = f
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bv = Fn16461(m, bu)
	a = m.M
	if bv != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 9355702
	bY = Fn14268(m, l0, 9344128, b - -64)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY <= 0 {
		c = f
		goto b
	}
f:
	q = 0
	if l1 == q {
		r = q
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[109]))
	if N == 0 {
		r = q
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(N)))
	if az != 0 {
		goto u
	}
v:
	P = Fn16444(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if P != 0 {
		goto w
	}
x:
	r = P
d:
	d = r
y:
	if d != 0 {
		goto z
	}
A:
	aK = b + 188
	aL = b + 184
	if aL != 0 {
		goto B
	}
C:
	if aK != 0 {
		goto D
	}
E:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	cv = Fn16531(m, l0, ct, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		aP = b
		aQ = 1
		goto F
	}
c:
	c = 0
b:
	Fn16460(m, c, 9058)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aM = 212
	aN = b
	aO = 524295
G:
	Fn14959(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn14960(m, 8978419, aM, 8419369)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 11, aO, Q, Q)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aP = aN
	aQ = Q
F:
	m.G0 = aP + 192
	return aQ
a:
	return 0
l:
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 9355702
	aX = Fn14268(m, l0, 9343381, b+160)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if 0 < aX {
		goto m
	}
	goto c
n:
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(T))) = be
	goto o
p:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bl = Fn17005(m, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	u = bl
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 9355702
	bn = Fn14268(m, l0, 9301863, b+112)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn <= 0 {
		goto c
	}
	Fn16490(m, l0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto s
t:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bx = Fn16461(m, bw)
	a = m.M
	if bx <= 0 {
		goto f
	}
	v = g
	w = g
	x = g
	y = g
	z = g
	A = g
H:
	by = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = Fn16814(m, by, A)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	U = Fn16821(m, o)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = Fn16077(m, U)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	B = 0
	V = *(*int32)(unsafe.Add(a, _consts[109]))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W == B {
		D = B
		goto g
	}
	C = V + 4
	X = W
I:
	if bB != X {
		goto J
	}
	D = 1
g:
	if D != 0 {
		at = v
		au = w
		av = x
		aw = y
		ax = z
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 9355702
	bD = Fn14268(m, l0, 8557528, b+80)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD <= 0 {
		c = f
		goto b
	}
	E = Fn14043(m, l0, U)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if E <= 0 {
		goto K
	}
	ab = 0
	if o == ab {
		goto L
	}
	bG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bH = Fn16461(m, bG)
	a = m.M
	F = bH
M:
	if F == 0 {
		goto N
	}
	ac = v
	ad = ab
	ae = x
	af = y
	ag = F
	ah = z
	ai = 0
O:
	j = ac
	G = E
	H = ad
	I = ae
	J = ai
	K = af
	L = ah
i:
	if J == 0 {
		goto P
	}
	ao = 1
	if 0 < j {
		goto Q
	}
	ap = j
R:
	aq = j + ao
S:
	bJ = Fn14242(m, l0, 9298503, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 1 {
		c = f
		goto b
	}
	ar = 1
	as = aq - ar
	if ar < as {
		aq = as
		goto S
	}
	p = ap - 1
	h = I
	k = K
	i = L
T:
	bL = Fn14245(m, l0, 9158226)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL <= 0 {
		c = f
		goto b
	}
	if 22 < uint32(k) {
		goto j
	}
	if int32(1)<<(uint(k)%32)&6033408 == 0 {
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	bP = Fn14242(m, l0, bN, bO)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if bP != bR {
		c = f
		goto b
	}
	bS = Fn14245(m, l0, 9355080)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if 0 < bS {
		goto k
	}
	c = f
	goto b
J:
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if Y != 0 {
		C = C + 4
		X = Y
		goto I
	}
	D = B
	goto g
h:
	ay = A + 1
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bX = Fn16461(m, bW)
	a = m.M
	if ay < bX {
		v = at
		w = au
		x = av
		y = aw
		z = ax
		A = ay
		goto H
	}
	goto f
U:
	ac = 25 - E
	ad = w
	ae = aa
	af = Z
	ag = aa
	ah = Z
	ai = 1
	goto O
K:
	Z = 0
	aa = 1
	goto U
L:
	F = 0
	goto M
N:
	aM = 133
	aN = b
	aO = 138
	goto G
P:
	aj = 25 - G
	ak = H + 1
	al = Fn16822(m, o, H)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	if 24 < G {
		p = aj
		h = ak
		k = an
		i = am
		goto T
	}
	j = aj
	I = ak
	J = 1
	K = an
	L = am
	goto i
Q:
	ap = ao
	goto R
k:
	if ag <= h {
		at = p
		au = h
		av = h
		aw = k
		ax = i
		goto h
	}
	j = p
	G = p
	H = h
	I = h
	J = 0
	K = k
	L = i
	goto i
j:
	bU = Fn14245(m, l0, 9319142)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU <= 0 {
		c = f
		goto b
	}
	goto k
u:
	aA = az
	O = N + 4
V:
	l = Fn16872(m, l1, aA)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if l == 0 {
		r = q
		goto d
	}
	if l == 0 {
		goto W
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	aB = b1
X:
	if 0 < aB {
		d = l
		goto y
	}
	Fn16448(m, l)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if aC != 0 {
		aA = aC
		O = O + 4
		goto V
	}
	goto v
W:
	aB = -1
	goto X
w:
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = 10689
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 9355702
	b4 = Fn14268(m, l0, 9336780, b+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 <= 0 {
		c = d
		goto b
	}
	if d == 0 {
		goto Y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = b6
Z:
	if 0 < aD {
		goto aa
	}
ab:
	Fn16460(m, d, 9058)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto A
Y:
	aD = -1
	goto Z
aa:
	n = 0
ac:
	s = 0
	if d == s {
		e = s
		goto e
	}
	if n < 0 {
		e = s
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b7 <= n {
		e = s
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+n<<2)))
	e = b9
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9355702
	ca = Fn14268(m, l0, 8557298, b+32)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca <= 0 {
		c = d
		goto b
	}
	if e == 0 {
		goto ad
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = cc
ae:
	cd = Fn14043(m, l0, aE)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd <= 0 {
		c = d
		goto b
	}
	if e == 0 {
		goto af
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = base.B2i32(0 < cf)
ag:
	if aF != 0 {
		goto ah
	}
	aG = 9355702
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	cg = Fn14268(m, l0, 9313423, b+16)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg <= 0 {
		c = d
		goto b
	}
	ci = Fn16719(m, l0, e, 20)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto aj
	}
ak:
	co = Fn14242(m, l0, 9355080, 1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co <= 0 {
		c = d
		goto b
	}
	aI = n + 1
	if d == 0 {
		goto al
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = cq
am:
	if aI < aJ {
		n = aI
		goto ac
	}
	goto ab
ad:
	aE = 0
	goto ae
af:
	aF = 0
	goto ag
ah:
	aG = 8718827
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b))) = 9355702
	ck = Fn14268(m, l0, 8557539, b)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck <= 0 {
		c = d
		goto b
	}
	if e != 0 {
		goto an
	}
	aH = 0
ao:
	cm = Fn16526(m, l0, aH)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm <= 0 {
		c = d
		goto b
	}
	goto ak
an:
	aH = e + 8
	goto ao
al:
	aJ = -1
	goto am
B:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(aL))) = cs
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(aK))) = l1 + 28
	goto E
}
func Fn16630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, bF, b, g, bG, bH, az, q, r, bI, bJ, bK, c, aA, aB, aC int32
	var aD, aE, C, aF, aG, aH, aI, aJ, aK, bL, bM, D, bN, bO, bP, bQ int32
	var aL, d, bR, bS, E, bT, bU, aM, s, aN, aO, bV, aP, bW, bX, aQ int32
	var bY, bZ, b0, b1, F, b2, b3, b4, b5, b6, b7, i, G, b8, H, I int32
	var aR, b9, aS, aT, aU, J, K, ca, L, aV, N, O, aW, cb, t, j int32
	var cc, cd, ce, k, P, cf, Q, R, aX, cg, aY, aZ, a0, S, T, ch int32
	var U, a1, V, W, a2, ci, X, a3, cj, ck, cl, Y, cm, cn, co, cp int32
	var a4, u, cq, cr, l, Z, cs, aa, ab, a5, ct, a6, a7, a8, ac, ad int32
	var cu, ae, a9, af, ag, ba, cv, ah, bb, n, cw, cx, o, ai, cy, aj int32
	var ak, bc, cz, bd, be, bf, al, am, cA, an, bg, ao, ap, bh, cB, aq int32
	var cC, cD, cE, ar, cF, cG, cH, cI, bi, cJ, cK, cL, cM, bj, cN, v int32
	var cO, cP, cQ, cR, p, cS, cT, as, bk, cU, cV, bl, cW, cX, bm, at int32
	var cY, bn, bo, bp, bq, cZ, c0, br, c1, w, bs, bt, h, bu, c2, bv int32
	var c3, au, c4, c5, av, c6, c7, bw, f, c8, c9, da, db, dc, aw, dd int32
	var de, df, dg, dh, di, dj, dk, bx, by, dl, dm, dn, do, dp, ax, bz int32
	var dq, dr, bA, ds, bB, dt, bC, bD, du, dv, dw, dx, dy, dz, dA, dB int32
	var bE, dC, e, dD, dE, dF, dG, ay int32
	var x, y, z, A int64
	_, _, _, _ = b6, cd, cq, cw
	B = 0
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	g = Fn14131(m, 23554648)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if g != 0 {
		goto u
	}
	Fn14959(m)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn14960(m, 8985825, 504, 8519164)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bE = 0
	Fn14961(m, 34, 524322, bE, bE)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ay = B
f:
	m.G0 = b + 80
	return ay
b:
	Fn14126(m, g, 23554648)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn14084(m, dE)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	Fn14084(m, e)
	a = m.M
	dG = m.ExcPending
	if dG == 0 {
		ay = 0
		goto f
	}
a:
	return 0
u:
	if l2 == 0 {
		goto v
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	az = bH
w:
	if 0 < az {
		goto x
	}
y:
	bD = 0
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	dv = Fn16629(m, du)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		e = bD
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dy = Fn16629(m, dx)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		e = bD
		goto b
	}
	ay = g
	goto f
v:
	az = -1
	goto w
x:
	q = B
z:
	r = 0
	if l2 == r {
		c = r
		goto d
	}
	if q < 0 {
		c = r
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bI <= q {
		c = r
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+q<<2)))
	c = bK
d:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = 9051554
	aC = Fn27955(m, aB)
	a = m.M
	aD = Fn27958(m, aA, aB, aC)
	a = m.M
	if aD != 0 {
		goto A
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aC))))
	C = base.B2i32(aE != 46) & base.B2i32(aE != 0)
B:
	if C == 0 {
		aL = r
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = 9088812
	aH = Fn27955(m, aG)
	a = m.M
	aI = Fn27958(m, aF, aG, aH)
	a = m.M
	if aI != 0 {
		goto C
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aF+aH))))
	aK = base.B2i32(aJ != 46) & base.B2i32(aJ != 0)
D:
	if aK == 0 {
		aL = 1
		goto g
	}
	Fn14959(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn14960(m, 8985825, 520, 8519164)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 34, 115, D, D)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 9155146
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 9155195
	Fn14957(m, 4, b+48)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e = D
	goto b
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto E
	}
	bU = Fn27948(m, d, 8473332)
	a = m.M
	if bU == 0 {
		goto F
	}
	b6 = 9158559
	b7 = m.G0
	i = b7 - 32
	x = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(i))) = x
	G = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if G == 0 {
		goto G
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if b8 != 0 {
		goto H
	}
	O = 0
I:
	aW = O + 1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d+O))))
	if cb == G {
		O = aW
		goto I
	}
	t = aW - 1
h:
	j = d + t
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cc != 0 {
		goto J
	}
	bi = 0
	cJ = Fn16795(m, c, b+76)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		w = bi
		goto i
	}
	Fn14959(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn14960(m, 8985825, 570, 8519164)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bj = 0
	Fn14961(m, 34, 524322, bj, bj)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e = bi
	goto b
A:
	C = aD
	goto B
C:
	aK = aI
	goto D
E:
	Fn14959(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn14960(m, 8985825, 526, 8519164)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 34, 116, E, E)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	e = E
	goto b
e:
	bB = q + 1
	if l2 == 0 {
		goto K
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l2)))
	bC = dt
L:
	if bB < bC {
		q = bB
		goto z
	}
	goto y
F:
	if C != 0 {
		goto M
	}
	aM = 0
N:
	s = g + aM
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if aN == 0 {
		goto O
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if bZ == 0 {
		goto e
	}
j:
	Fn14959(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn14960(m, 8985825, 536, 8519164)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 34, 165, F, F)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9155146
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b))) = 9155195
	Fn14957(m, 4, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	e = F
	goto b
M:
	aM = 4
	goto N
O:
	aO = Fn14131(m, 23554568)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO == 0 {
		goto j
	}
	aP = Fn14131(m, 23328288)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if aP != 0 {
		*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
		goto e
	}
	Fn14126(m, aQ, 23554568)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	goto j
i:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bt = 0
	if g == bt {
		goto c
	}
	switch aL {
	case 0:
		h = g
		goto k
	case 1:
		goto P
	default:
		ax = bt
	}
l:
	bz = ax
Q:
	if bz == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto e
S:
	v = Fn15852(m, d, 8985825, 574)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if v == 0 {
		goto T
	}
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(v+t))) = uint8(cP)
	cQ = Fn16792(m, v)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cQ
	p = Fn16792(m, v+bb)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn15841(m, v, 8985825, 580)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p != 0 {
		goto U
	}
	bk = 0
V:
	if bk == 0 {
		goto W
	}
	cX = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bm = 256
	at = cX & bm
	cY = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if at != cY&bm {
		goto X
	}
	bo = Fn14088(m, as, p)
	a = m.M
	if at != 0 {
		goto Y
	}
	bp = bo
Z:
	bq = bp
aa:
	if bq <= 0 {
		w = p
		goto i
	}
	Fn14959(m)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn14960(m, 8985825, 586, 8519164)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	br = 0
	Fn14961(m, 34, 116, br, br)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	e = p
	goto b
G:
	t = 0
	goto h
H:
	H = 9158560
	I = G
ab:
	aR = i + int32(uint32(I)>>3)&28
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = int32(int64(b9) | int64(aS<<(uint(I)%32)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aT != 0 {
		H = H + aS
		I = aT
		goto ab
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aU == 0 {
		N = d
		goto m
	}
	J = d
	K = aU
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(K)>>3)&28)))
	if int32(uint32(ca)>>(uint(K)%32))&1 == 0 {
		N = J
		goto m
	}
	L = J + 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aV != 0 {
		J = L
		K = aV
		goto ac
	}
	N = L
m:
	t = N - d
	goto h
J:
	cd = 9355639
	ce = m.G0
	k = ce - 32
	y = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(k))) = y
	P = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if P == 0 {
		goto ad
	}
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if cf != 0 {
		goto ae
	}
	W = 0
af:
	a2 = W + 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(j+W))))
	if ci == P {
		W = a2
		goto af
	}
	X = a2 - 1
n:
	a3 = X + t
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d+a3))))
	if cj != 45 {
		goto ag
	}
	a4 = a3 + 1
	u = d + a4
	cq = 9355639
	cr = m.G0
	l = cr - 32
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l))) = z
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if Z == 0 {
		goto ah
	}
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[113])))
	if cs != 0 {
		goto ai
	}
	ag = 0
aj:
	ba = ag + 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(u+ag))))
	if cv == Z {
		ag = ba
		goto aj
	}
	ah = ba - 1
o:
	bb = ah + a4
	n = d + bb
	cw = 9158559
	cx = m.G0
	o = cx - 32
	A = 0
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(o))) = A
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if ai == 0 {
		goto ak
	}
	cy = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if cy != 0 {
		goto al
	}
	ap = 0
am:
	bh = ap + 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(n+ap))))
	if cB == ai {
		ap = bh
		goto am
	}
	aq = bh - 1
p:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aq+n))))
	if cC == 0 {
		goto S
	}
	Fn14959(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn14960(m, 8985825, 559, 8519164)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ar = 0
	Fn14961(m, 34, 163, ar, ar)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9155146
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9155195
	Fn14957(m, 4, b+16)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	e = ar
	goto b
ad:
	X = 0
	goto n
ae:
	Q = 9355640
	R = P
an:
	aX = k + int32(uint32(R)>>3)&28
	cg = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = int32(int64(cg) | int64(aY<<(uint(R)%32)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aZ != 0 {
		Q = Q + aY
		R = aZ
		goto an
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a0 == 0 {
		V = j
		goto q
	}
	S = j
	T = a0
ao:
	ch = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(T)>>3)&28)))
	if int32(uint32(ch)>>(uint(T)%32))&1 == 0 {
		V = S
		goto q
	}
	U = S + 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if a1 != 0 {
		S = U
		T = a1
		goto ao
	}
	V = U
q:
	X = V - j
	goto n
ag:
	Fn14959(m)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn14960(m, 8985825, 551, 8519164)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 34, 162, Y, Y)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9155146
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9155195
	Fn14957(m, 4, b+32)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	e = Y
	goto b
ah:
	ah = 0
	goto o
ai:
	aa = 9355640
	ab = Z
ap:
	a5 = l + int32(uint32(ab)>>3)&28
	ct = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = int32(int64(ct) | int64(a6<<(uint(ab)%32)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if a7 != 0 {
		aa = aa + a6
		ab = a7
		goto ap
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a8 == 0 {
		af = u
		goto r
	}
	ac = u
	ad = a8
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(ad)>>3)&28)))
	if int32(uint32(cu)>>(uint(ad)%32))&1 == 0 {
		af = ac
		goto r
	}
	ae = ac + 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a9 != 0 {
		ac = ae
		ad = a9
		goto aq
	}
	af = ae
r:
	ah = af - u
	goto o
ak:
	aq = 0
	goto p
al:
	aj = 9158560
	ak = ai
ar:
	bc = o + int32(uint32(ak)>>3)&28
	cz = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = int32(int64(cz) | int64(bd<<(uint(ak)%32)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if be != 0 {
		aj = aj + bd
		ak = be
		goto ar
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bf == 0 {
		ao = n
		goto s
	}
	al = n
	am = bf
as:
	cA = *(*int32)(unsafe.Add(a, uint32(o+int32(uint32(am)>>3)&28)))
	if int32(uint32(cA)>>(uint(am)%32))&1 == 0 {
		ao = al
		goto s
	}
	an = al + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bg != 0 {
		al = an
		am = bg
		goto as
	}
	ao = an
s:
	aq = ao - n
	goto p
T:
	e = 0
	goto b
U:
	bk = as
	goto V
W:
	Fn14959(m)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn14960(m, 8985825, 582, 8519164)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	bl = 0
	Fn14961(m, 34, 524322, bl, bl)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	e = p
	goto b
X:
	if at != 0 {
		goto at
	}
	bn = 1
au:
	bq = bn
	goto aa
at:
	bn = -1
	goto au
Y:
	bp = 0 - bo
	goto Z
c:
	ax = 0
	goto l
k:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if bu != 0 {
		goto av
	}
	bv = Fn14131(m, 23554568)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv == 0 {
		goto c
	}
	au = Fn16447(m, 10512)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if au != 0 {
		goto aw
	}
ax:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	c6 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if c6 == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
az:
	f = Fn14131(m, 23554488)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	db = Fn16449(m, da, 1)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db == 0 {
		goto t
	}
	if w == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	aw = Fn14131(m, 23554412)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aw
	if aw == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(aw)))
	Fn14084(m, de)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bs
	dh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	Fn14084(m, di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bx = w
	by = dk
aB:
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = bx
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	dn = Fn16457(m, dm, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != 0 {
		ax = 1
		goto l
	}
t:
	Fn14126(m, f, 23554488)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto c
P:
	h = g + 4
	goto k
av:
	c2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if c2 == 1 {
		goto az
	}
	goto c
aw:
	*(*int32)(unsafe.Add(a, uint32(au)+20)) = 10513
	goto ax
ay:
	Fn14126(m, av, 23554568)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	bz = bw
	goto Q
aA:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	bx = bs
	by = f
	goto aB
R:
	Fn14959(m)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn14960(m, 8985825, 591, 8519164)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bA = 0
	Fn14961(m, 34, 524322, bA, bA)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	e = w
	goto b
K:
	bC = -1
	goto L
}
func Fn17385(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var as, I, k, o, i, at, J, au, K, av, L, aw, l, c, N, R int32
	var S, O, ax, p, d, b, ay, e, f, az, g, aA, h, aB, T, j int32
	var aC, q, aD, aE, aF, aG, U, V, aH, r, aI, aJ, aK, aL, W, aM int32
	var s, aN, aO, aP, aQ, X, Y, Z, aR, t, aS, aT, aU, aV, aa, ab int32
	var aW, u, aX, aY, aZ, a0, ac, ad, a1, v, a2, a3, a4, a5, ae, a6 int32
	var w, a7, a8, a9, ba, af, ag, ah, bb, x, bc, bd, be, bf, ai, aj int32
	var bg, y, bh, bi, bj, bk, ak, z, bl, A, bm, bn, bo, bp, P, bq int32
	var B, br, bs, bt, bu, al, am, Q, an, ao, bv, ap, aq, bw, bx, ar int32
	var by, bz, n, bA, bB, bC, C, bD, D, bE, E, bF, F, G, H, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO int32
	as = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = 16
	o = -16711936
	i = 8
	at = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	l = l2 + aw<<6
	c = l2 + k
	N = au ^ (int32(uint32((K^base.I32_rotr(K, k))&o)>>(uint(i)%32)) ^ base.I32_rotr(K, i))
	R = as ^ (int32(uint32((I^base.I32_rotr(I, k))&o)>>(uint(i)%32)) ^ base.I32_rotr(I, i))
	S = at ^ (int32(uint32((J^base.I32_rotr(J, k))&o)>>(uint(i)%32)) ^ base.I32_rotr(J, i))
	O = av ^ (int32(uint32((L^base.I32_rotr(L, k))&o)>>(uint(i)%32)) ^ base.I32_rotr(L, i))
	for {
		ax = *(*int32)(unsafe.Add(a, uint32(c)))
		p = ax ^ O
		d = 6
		b = 1020
		ay = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(d)%32))&b)+uint32(_consts[114])))
		e = 255
		f = 2
		az = *(*int32)(unsafe.Add(a, uint32(p&e<<(uint(f)%32))+uint32(_consts[115])))
		g = 14
		aA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(g)%32))&b)+uint32(_consts[116])))
		h = 22
		aB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(h)%32))&b)+uint32(_consts[117])))
		T = ay ^ az ^ aA ^ aB
		j = 24
		aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
		q = aC ^ N
		aD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(d)%32))&b)+uint32(_consts[115])))
		aE = *(*int32)(unsafe.Add(a, uint32(q&e<<(uint(f)%32))+uint32(_consts[117])))
		aF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[114])))
		aG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(h)%32))&b)+uint32(_consts[116])))
		U = aD ^ aE ^ aF ^ aG ^ T
		V = base.I32_rotl(T, j) ^ R ^ U
		aH = *(*int32)(unsafe.Add(a, uint32(c+12)))
		r = V ^ aH
		aI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[115])))
		aJ = *(*int32)(unsafe.Add(a, uint32(r&e<<(uint(f)%32))+uint32(_consts[117])))
		aK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[114])))
		aL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(h)%32))&b)+uint32(_consts[116])))
		W = U ^ S
		aM = *(*int32)(unsafe.Add(a, uint32(c+8)))
		s = W ^ aM
		aN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(d)%32))&b)+uint32(_consts[114])))
		aO = *(*int32)(unsafe.Add(a, uint32(s&e<<(uint(f)%32))+uint32(_consts[115])))
		aP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[116])))
		aQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(h)%32))&b)+uint32(_consts[117])))
		X = aN ^ aO ^ aP ^ aQ
		Y = aI ^ aJ ^ aK ^ aL ^ X
		Z = Y ^ O
		aR = *(*int32)(unsafe.Add(a, uint32(c+16)))
		t = Z ^ aR
		aS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[114])))
		aT = *(*int32)(unsafe.Add(a, uint32(t&e<<(uint(f)%32))+uint32(_consts[115])))
		aU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[116])))
		aV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(h)%32))&b)+uint32(_consts[117])))
		aa = aS ^ aT ^ aU ^ aV
		ab = base.I32_rotl(X, j) ^ N ^ Y
		aW = *(*int32)(unsafe.Add(a, uint32(c+20)))
		u = ab ^ aW
		aX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[115])))
		aY = *(*int32)(unsafe.Add(a, uint32(u&e<<(uint(f)%32))+uint32(_consts[117])))
		aZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[114])))
		a0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(h)%32))&b)+uint32(_consts[116])))
		ac = aa ^ (aX ^ aY ^ aZ ^ a0)
		ad = base.I32_rotl(aa, j) ^ V ^ ac
		a1 = *(*int32)(unsafe.Add(a, uint32(c+28)))
		v = ad ^ a1
		a2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[115])))
		a3 = *(*int32)(unsafe.Add(a, uint32(v&e<<(uint(f)%32))+uint32(_consts[117])))
		a4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[114])))
		a5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[116])))
		ae = W ^ ac
		a6 = *(*int32)(unsafe.Add(a, uint32(c+j)))
		w = ae ^ a6
		a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[114])))
		a8 = *(*int32)(unsafe.Add(a, uint32(w&e<<(uint(f)%32))+uint32(_consts[115])))
		a9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[116])))
		ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(h)%32))&b)+uint32(_consts[117])))
		af = a7 ^ a8 ^ a9 ^ ba
		ag = a2 ^ a3 ^ a4 ^ a5 ^ af
		ah = ag ^ Z
		bb = *(*int32)(unsafe.Add(a, uint32(c+32)))
		x = ah ^ bb
		bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[114])))
		bd = *(*int32)(unsafe.Add(a, uint32(x&e<<(uint(f)%32))+uint32(_consts[115])))
		be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[116])))
		bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(h)%32))&b)+uint32(_consts[117])))
		ai = bc ^ bd ^ be ^ bf
		aj = base.I32_rotl(af, j) ^ ab ^ ag
		bg = *(*int32)(unsafe.Add(a, uint32(c+36)))
		y = aj ^ bg
		bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(d)%32))&b)+uint32(_consts[115])))
		bi = *(*int32)(unsafe.Add(a, uint32(y&e<<(uint(f)%32))+uint32(_consts[117])))
		bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[114])))
		bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[116])))
		ak = ai ^ (bh ^ bi ^ bj ^ bk)
		z = base.I32_rotl(ai, j) ^ ad ^ ak
		bl = *(*int32)(unsafe.Add(a, uint32(c+44)))
		A = z ^ bl
		bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(d)%32))&b)+uint32(_consts[115])))
		bn = *(*int32)(unsafe.Add(a, uint32(A&e<<(uint(f)%32))+uint32(_consts[117])))
		bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[114])))
		bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(h)%32))&b)+uint32(_consts[116])))
		P = ae ^ ak
		bq = *(*int32)(unsafe.Add(a, uint32(c+40)))
		B = P ^ bq
		br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(d)%32))&b)+uint32(_consts[114])))
		bs = *(*int32)(unsafe.Add(a, uint32(B&e<<(uint(f)%32))+uint32(_consts[115])))
		bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(g)%32))&b)+uint32(_consts[116])))
		bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(h)%32))&b)+uint32(_consts[117])))
		al = br ^ bs ^ bt ^ bu
		am = bm ^ bn ^ bo ^ bp ^ al
		Q = am ^ ah
		an = base.I32_rotl(al, j) ^ aj ^ am
		ao = c + 48
		if l != ao {
			bv = *(*int32)(unsafe.Add(a, uint32(ao)))
			ap = 1
			aq = base.I32_rotl(bv&Q, ap) ^ an
			bw = *(*int32)(unsafe.Add(a, uint32(c+52)))
			bx = *(*int32)(unsafe.Add(a, uint32(c+60)))
			ar = bx | z ^ P
			by = *(*int32)(unsafe.Add(a, uint32(c+56)))
			c = c + 64
			N = aq
			R = base.I32_rotl(ar&by, ap) ^ z
			S = ar
			O = aq | bw ^ Q
			continue
		}
		break
		break
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = 8
	bA = *(*int32)(unsafe.Add(a, uint32(l+n)))
	bB = *(*int32)(unsafe.Add(a, uint32(l+12)))
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	C = bC ^ P
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(C)
	bD = int32(uint32(C) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(bD)
	D = 16
	bE = int32(uint32(C) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(bE)
	E = 24
	bF = int32(uint32(C) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bF)
	F = an ^ bB
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(F)
	G = Q ^ bA
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(G)
	H = z ^ bz
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(H)
	bG = int32(uint32(F) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(bG)
	bH = int32(uint32(F) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(bH)
	bI = int32(uint32(F) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(bI)
	bJ = int32(uint32(G) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(bJ)
	bK = int32(uint32(G) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(bK)
	bL = int32(uint32(G) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(bL)
	bM = int32(uint32(H) >> (uint(n) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(bM)
	bN = int32(uint32(H) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(bN)
	bO = int32(uint32(H) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(bO)
	return
}
func Fn17386(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, l, n, i, at, S, o, au, av, K, aw, L, ax, N, p, O int32
	var T, U, P, c, ay, q, d, b, az, e, f, aA, g, aB, h, aC int32
	var aD, r, aE, aF, aG, aH, V, W, X, aI, s, aJ, aK, aL, aM, Y int32
	var j, Z, aN, t, aO, aP, aQ, aR, aa, ab, aS, u, aT, aU, aV, aW int32
	var ac, aX, v, aY, aZ, a0, a1, ad, ae, af, a2, w, a3, a4, a5, a6 int32
	var ag, ah, a7, x, a8, a9, ba, bb, ai, aj, bc, y, bd, be, bf, bg int32
	var ak, bh, z, bi, bj, bk, bl, al, am, Q, bm, A, bn, bo, bp, bq int32
	var an, B, br, C, bs, bt, bu, bv, ao, ap, R, bw, aq, bx, ar, by int32
	var as, bz, bA, k, bB, bC, bD, D, E, F, G, bE, H, bF, I, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 16
	n = -16711936
	i = 8
	at = *(*int32)(unsafe.Add(a, uint32(l2)+272))
	S = at << 6
	o = l2 + S
	au = *(*int32)(unsafe.Add(a, uint32(o)+12))
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = S + -64
	O = aw ^ (int32(uint32((L^base.I32_rotr(L, l))&n)>>(uint(i)%32)) ^ base.I32_rotr(L, i))
	T = int32(uint32((J^base.I32_rotr(J, l))&n)>>(uint(i)%32)) ^ base.I32_rotr(J, i) ^ au
	U = av ^ (int32(uint32((K^base.I32_rotr(K, l))&n)>>(uint(i)%32)) ^ base.I32_rotr(K, i))
	P = ax ^ (int32(uint32((N^base.I32_rotr(N, l))&n)>>(uint(i)%32)) ^ base.I32_rotr(N, i))
	for {
		c = l2 + p
		ay = *(*int32)(unsafe.Add(a, uint32(c+60)))
		q = ay ^ O
		d = 6
		b = 1020
		az = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(d)%32))&b)+uint32(_consts[115])))
		e = 255
		f = 2
		aA = *(*int32)(unsafe.Add(a, uint32(q&e<<(uint(f)%32))+uint32(_consts[117])))
		g = 14
		aB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(g)%32))&b)+uint32(_consts[114])))
		h = 22
		aC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(h)%32))&b)+uint32(_consts[116])))
		aD = *(*int32)(unsafe.Add(a, uint32(c+56)))
		r = aD ^ P
		aE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(d)%32))&b)+uint32(_consts[114])))
		aF = *(*int32)(unsafe.Add(a, uint32(r&e<<(uint(f)%32))+uint32(_consts[115])))
		aG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(g)%32))&b)+uint32(_consts[116])))
		aH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(r)>>(uint(h)%32))&b)+uint32(_consts[117])))
		V = aE ^ aF ^ aG ^ aH
		W = az ^ aA ^ aB ^ aC ^ V
		X = W ^ U
		aI = *(*int32)(unsafe.Add(a, uint32(c+48)))
		s = X ^ aI
		aJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(d)%32))&b)+uint32(_consts[114])))
		aK = *(*int32)(unsafe.Add(a, uint32(s&e<<(uint(f)%32))+uint32(_consts[115])))
		aL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(g)%32))&b)+uint32(_consts[116])))
		aM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(s)>>(uint(h)%32))&b)+uint32(_consts[117])))
		Y = aJ ^ aK ^ aL ^ aM
		j = 24
		Z = base.I32_rotl(V, j) ^ T ^ W
		aN = *(*int32)(unsafe.Add(a, uint32(c+52)))
		t = Z ^ aN
		aO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(d)%32))&b)+uint32(_consts[115])))
		aP = *(*int32)(unsafe.Add(a, uint32(t&e<<(uint(f)%32))+uint32(_consts[117])))
		aQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(g)%32))&b)+uint32(_consts[114])))
		aR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(h)%32))&b)+uint32(_consts[116])))
		aa = Y ^ (aO ^ aP ^ aQ ^ aR)
		ab = base.I32_rotl(Y, j) ^ O ^ aa
		aS = *(*int32)(unsafe.Add(a, uint32(c+44)))
		u = ab ^ aS
		aT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(d)%32))&b)+uint32(_consts[115])))
		aU = *(*int32)(unsafe.Add(a, uint32(u&e<<(uint(f)%32))+uint32(_consts[117])))
		aV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(g)%32))&b)+uint32(_consts[114])))
		aW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>(uint(h)%32))&b)+uint32(_consts[116])))
		ac = aa ^ P
		aX = *(*int32)(unsafe.Add(a, uint32(c+40)))
		v = ac ^ aX
		aY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(d)%32))&b)+uint32(_consts[114])))
		aZ = *(*int32)(unsafe.Add(a, uint32(v&e<<(uint(f)%32))+uint32(_consts[115])))
		a0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(g)%32))&b)+uint32(_consts[116])))
		a1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>(uint(h)%32))&b)+uint32(_consts[117])))
		ad = aY ^ aZ ^ a0 ^ a1
		ae = aT ^ aU ^ aV ^ aW ^ ad
		af = ae ^ X
		a2 = *(*int32)(unsafe.Add(a, uint32(c+32)))
		w = af ^ a2
		a3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(d)%32))&b)+uint32(_consts[114])))
		a4 = *(*int32)(unsafe.Add(a, uint32(w&e<<(uint(f)%32))+uint32(_consts[115])))
		a5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(g)%32))&b)+uint32(_consts[116])))
		a6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(h)%32))&b)+uint32(_consts[117])))
		ag = a3 ^ a4 ^ a5 ^ a6
		ah = base.I32_rotl(ad, j) ^ Z ^ ae
		a7 = *(*int32)(unsafe.Add(a, uint32(c+36)))
		x = ah ^ a7
		a8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(d)%32))&b)+uint32(_consts[115])))
		a9 = *(*int32)(unsafe.Add(a, uint32(x&e<<(uint(f)%32))+uint32(_consts[117])))
		ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(g)%32))&b)+uint32(_consts[114])))
		bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(h)%32))&b)+uint32(_consts[116])))
		ai = ag ^ (a8 ^ a9 ^ ba ^ bb)
		aj = base.I32_rotl(ag, j) ^ ab ^ ai
		bc = *(*int32)(unsafe.Add(a, uint32(c+28)))
		y = aj ^ bc
		bd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(d)%32))&b)+uint32(_consts[115])))
		be = *(*int32)(unsafe.Add(a, uint32(y&e<<(uint(f)%32))+uint32(_consts[117])))
		bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(g)%32))&b)+uint32(_consts[114])))
		bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(h)%32))&b)+uint32(_consts[116])))
		ak = ai ^ ac
		bh = *(*int32)(unsafe.Add(a, uint32(c+j)))
		z = ak ^ bh
		bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(d)%32))&b)+uint32(_consts[114])))
		bj = *(*int32)(unsafe.Add(a, uint32(z&e<<(uint(f)%32))+uint32(_consts[115])))
		bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(g)%32))&b)+uint32(_consts[116])))
		bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(h)%32))&b)+uint32(_consts[117])))
		al = bi ^ bj ^ bk ^ bl
		am = bd ^ be ^ bf ^ bg ^ al
		Q = am ^ af
		bm = *(*int32)(unsafe.Add(a, uint32(c+16)))
		A = Q ^ bm
		bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(d)%32))&b)+uint32(_consts[114])))
		bo = *(*int32)(unsafe.Add(a, uint32(A&e<<(uint(f)%32))+uint32(_consts[115])))
		bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32))&b)+uint32(_consts[116])))
		bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(h)%32))&b)+uint32(_consts[117])))
		an = bn ^ bo ^ bp ^ bq
		B = base.I32_rotl(al, j) ^ ah ^ am
		br = *(*int32)(unsafe.Add(a, uint32(c+20)))
		C = B ^ br
		bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(d)%32))&b)+uint32(_consts[115])))
		bt = *(*int32)(unsafe.Add(a, uint32(C&e<<(uint(f)%32))+uint32(_consts[117])))
		bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(g)%32))&b)+uint32(_consts[114])))
		bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(h)%32))&b)+uint32(_consts[116])))
		ao = an ^ (bs ^ bt ^ bu ^ bv)
		ap = base.I32_rotl(an, j) ^ aj ^ ao
		R = ao ^ ak
		if p != 0 {
			bw = *(*int32)(unsafe.Add(a, uint32(c+4)))
			aq = bw | B ^ Q
			bx = *(*int32)(unsafe.Add(a, uint32(c)))
			ar = 1
			by = *(*int32)(unsafe.Add(a, uint32(c+8)))
			as = base.I32_rotl(by&R, ar) ^ ap
			bz = *(*int32)(unsafe.Add(a, uint32(c+12)))
			p = p + -64
			O = as
			T = base.I32_rotl(aq&bx, ar) ^ B
			U = aq
			P = as | bz ^ R
			continue
		}
		break
		break
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	k = 8
	bB = *(*int32)(unsafe.Add(a, uint32(l2+k)))
	bC = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = bD ^ Q
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(D)
	E = bC ^ ap
	*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(E)
	F = R ^ bB
	*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(F)
	G = B ^ bA
	*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(G)
	bE = int32(uint32(D) >> (uint(k) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(bE)
	H = 16
	bF = int32(uint32(D) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(bF)
	I = 24
	bG = int32(uint32(D) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bG)
	bH = int32(uint32(E) >> (uint(k) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(bH)
	bI = int32(uint32(E) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(bI)
	bJ = int32(uint32(E) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(bJ)
	bK = int32(uint32(F) >> (uint(k) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(bK)
	bL = int32(uint32(F) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(bL)
	bM = int32(uint32(F) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(bM)
	bN = int32(uint32(G) >> (uint(k) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(bN)
	bO = int32(uint32(G) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(bO)
	bP = int32(uint32(G) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(bP)
	return
}
func Fn21170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var a2, a3, ag, r, g, a4, a5, a6, s, a7, ah, i, a8, t, a9, D int32
	var ba, bb, h, f, u, bc, bd, E, F, G, ai, aj, ak, H, al, I int32
	var d, be, am, J, an, bf, ao, bg, bh, ap, bi, bj, K, aq, bk, bl int32
	var bm, v, ar, bn, bo, bp, L, bq, as, at, br, w, au, bs, bt, bu int32
	var N, bv, bw, bx, by, j, e, c, bz, O, P, av, bA, bB, Q, R int32
	var S, aw, ax, ay, T, az, U, bC, bD, bE, bF, bG, aA, bH, bI, bJ int32
	var x, bK, bL, bM, bN, bO, V, bP, bQ, bR, W, bS, bT, aB, bU, bV int32
	var bW, bX, bY, bZ, X, b0, y, Y, b1, aC, aD, k, b, b2, b3, b4 int32
	var b5, b6, b7, Z, b8, z, aa, b9, aE, aF, aG, ab, ca, aH, cb, cc int32
	var cd, ac, ce, cf, aI, aJ, cg, aK, aL, ch, A, ci int32
	var aM, cj, l, n, ad, aN, aO, o, aP, p, ck, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, B, cl, ae, cm, aY, aZ, C, cn, af, co, a0, a1, q int64
	_ = bQ
	a2 = m.G0
	m.G0 = a2 - 32
	a3 = m.G0
	if a3 < 0 {
		goto r
	}
	ag = 32768
	if ag <= l3 {
		goto s
	}
	r = l3
t:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+60))
	if a6 == 0 {
		i = r
		goto d
	}
	if l3 <= 0 {
		goto u
	}
	s = 0
v:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+s))))
	if a7 == 0 {
		goto w
	}
	ah = s + 1
	if r != ah {
		s = ah
		goto v
	}
	i = r
d:
	aM = *(*int64)(unsafe.Add(a, uint32(a4)+24))
	if l1&1 == 0 {
		goto x
	}
y:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 0 < a8 {
		goto z
	}
A:
	A = 0
e:
	ci = m.G0
	m.G0 = ci + 32
	return A
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = ag
	goto t
u:
	i = 0
	goto d
w:
	i = s
	goto d
x:
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cj + 1
	goto y
z:
	t = 0
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = a9 + t<<4
	ba = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ba == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	h = *(*int32)(unsafe.Add(a, uint32(bb+t<<2)))
	f = h + 20
C:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i != u {
		goto D
	}
E:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = 0
	if u == E {
		I = E
		goto k
	}
	F = bd
	G = l2
	ai = u
F:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aj == ak {
		goto G
	}
	I = aj - ak
k:
	if I != 0 {
		goto g
	}
	d = h + 4
	l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = be + 15
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(J) < uint32(am) {
		goto H
	}
I:
	ad = *(*int64)(unsafe.Add(a, uint32(D)))
	if ad <= l {
		goto J
	}
K:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+60))
	if bx == 0 {
		goto L
	}
M:
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aQ = ck & -2147483649
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	e = *(*int32)(unsafe.Add(a, uint32(j)+28))
	c = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if bz <= 0 {
		goto N
	}
	if c != 0 {
		b = c
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if bC == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
b:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	if aK != 0 {
		A = aK
		goto e
	}
f:
	aL = t + 1
	ch = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aL < ch {
		t = aL
		goto B
	}
	goto A
c:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 7
	goto b
l:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if b2 != 0 {
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cn = *(*int64)(unsafe.Add(a, uint32(b)))
	if C != cn {
		goto Q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b6 = Fn19861(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto n
	}
	if C == 0 {
		goto R
	}
	af = C << 1
S:
	Z = Fn19865(m, b5, af*24)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if Z == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	co = *(*int64)(unsafe.Add(a, uint32(b)+8))
	z = Z
	a0 = co
T:
	aa = 24
	*(*int64)(unsafe.Add(a, uint32(z+base.I32_wrap_i64(a0)*aa))) = aM
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(z+b9*aa)+8)) = aQ
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1 + 1
	aE = z + base.I32_wrap_i64(a1)*aa
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = b3
m:
	if l3 == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = aF + l3
	ab = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aG) <= uint32(ab) {
		goto U
	}
	if ab != 0 {
		goto V
	}
	aH = 64
W:
	q = base.I64_extend_i32_s(aH)
X:
	if uint64(q) < uint64(base.I64_extend_i32_u(aG)) {
		q = q << 1
		goto X
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cc = Fn19861(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc != 0 {
		goto c
	}
	ac = Fn19865(m, cb, q)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if ac == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(q)
	cf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aI = ac
	aJ = cf
Y:
	if l3 != 0 {
		goto Z
	}
aa:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cg + l3
	goto b
ab:
	base.MemoryFill(m, k, int32(0), int32(136))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k
	b = k
	goto l
h:
	goto ab
g:
	aD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aD != 0 {
		f = aD
		goto C
	}
	goto f
D:
	if i <= u {
		goto g
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bc == 0 {
		goto g
	}
	goto E
G:
	H = 1
	al = ai - H
	if al != 0 {
		F = F + H
		G = G + H
		ai = al
		goto F
	}
	I = E
	goto k
H:
	if J != 0 {
		goto ac
	}
	an = 64
ad:
	n = base.I64_extend_i32_s(an)
ae:
	if uint64(n) < uint64(base.I64_extend_i32_u(am)) {
		n = n << 1
		goto ae
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = 7
	bg = Fn19861(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		A = ao
		goto e
	}
	ap = Fn19865(m, bf, n)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ap == 0 {
		A = ao
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	*(*uint32)(unsafe.Add(a, uint32(h)+12)) = uint32(n)
	goto I
ac:
	an = J
	goto ad
a:
	return 0
J:
	aN = 9223372032559808512
	aO = l & aN
	if aO == ad&aN {
		goto af
	}
	K = 1
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aq + K
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*uint8)(unsafe.Add(a, uint32(aq+bk))) = uint8(K)
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = bl + bm
	o = l >> 32
	if uint64(o) <= 127 {
		goto ag
	}
	if uint64(o) <= 16383 {
		goto ah
	}
	bp = Fn20280(m, v, o)
	a = m.M
	L = bp
o:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = bq + L
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	at = as
	aP = aO
ai:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	w = br + at
	p = l - aP + 2
	if uint64(p) <= 127 {
		goto aj
	}
	if uint64(p) <= 16383 {
		goto ak
	}
	bu = Fn20280(m, w, p)
	a = m.M
	N = bu
p:
	*(*int64)(unsafe.Add(a, uint32(D))) = l
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bv + N
	goto K
af:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = bj
	aP = ad
	goto ai
ag:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(o)
	L = K
	goto o
ah:
	ar = base.I32_wrap_i64(o)
	bn = ar & 127
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(bn)
	bo = int32(uint32(ar)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bo)
	L = 2
	goto o
aj:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(p)
	N = 1
	goto p
ak:
	au = base.I32_wrap_i64(p)
	bs = au & 127
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(bs)
	bt = int32(uint32(au)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bt)
	N = 2
	goto p
L:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if by == 0 {
		goto f
	}
	goto M
al:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if bV != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(c)))
	if B != cl {
		goto am
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bY = Fn19861(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != 0 {
		goto c
	}
	if B == 0 {
		goto an
	}
	ae = B << 1
ao:
	X = Fn19865(m, bX, ae*24)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if X == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	cm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	y = X
	aY = cm
ap:
	Y = 24
	*(*int64)(unsafe.Add(a, uint32(y+base.I32_wrap_i64(aY)*Y))) = aM
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(y+b1*Y)+8)) = aQ
	aZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aZ + 1
	aC = y + base.I32_wrap_i64(aZ)*Y
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = O
	goto b
N:
	aR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if aR <= 0 {
		goto b
	}
	O = 0
	P = c + 56
	aS = aR
aq:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	bA = *(*int32)(unsafe.Add(a, uint32(av)+156))
	if bA-1 == l3 {
		goto ar
	}
as:
	aT = aS - 1
	if aT != 0 {
		O = O + 1
		P = P + 4
		aS = aT
		goto aq
	}
	goto b
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(av)+152))
	Q = 0
	if l3 == Q {
		U = Q
		goto q
	}
	R = l2
	S = bB + 1
	aw = l3
at:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if ax == ay {
		goto au
	}
	U = ax - ay
q:
	if U == 0 {
		goto al
	}
	goto as
au:
	T = 1
	az = aw - T
	if az != 0 {
		R = R + T
		S = S + T
		aw = az
		goto at
	}
	U = Q
	goto q
O:
	bD = Fn19861(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD != 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, _consts[118]))
	if bF != 0 {
		goto av
	}
	bT = *(*int32)(unsafe.Add(a, _consts[119]))
	aB = m.T0[bT].(func(*base.Module, int32) int32)(m, 136)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if aB != 0 {
		k = aB
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 7
	goto P
av:
	bG = *(*int32)(unsafe.Add(a, _consts[120]))
	aA = m.T0[bG].(func(*base.Module, int32) int32)(m, 136)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(bI) <= 135 {
		goto aw
	}
ax:
	aU = *(*int64)(unsafe.Add(a, _consts[122]))
	if aU <= 0 {
		goto j
	}
	aV = base.I64_extend_i32_s(aA)
	aW = int64(*(*uint32)(unsafe.Add(a, _consts[123])))
	if aU-aV <= aW {
		goto ay
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = 0
j:
	bJ = *(*int32)(unsafe.Add(a, _consts[119]))
	x = m.T0[bJ].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, _consts[125]))
	bM = m.T0[bL].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[123]))
	V = bM + bO
	*(*int32)(unsafe.Add(a, _consts[123])) = V
	bP = *(*int32)(unsafe.Add(a, _consts[126]))
	if uint32(bP) < uint32(V) {
		goto az
	}
aA:
	bQ = 25702052
	bR = *(*int32)(unsafe.Add(a, _consts[127]))
	W = bR + 1
	*(*int32)(unsafe.Add(a, _consts[127])) = W
	bS = *(*int32)(unsafe.Add(a, _consts[128]))
	if uint32(W) <= uint32(bS) {
		k = x
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[128])) = W
	k = x
	goto h
aw:
	*(*int32)(unsafe.Add(a, _consts[121])) = 136
	goto ax
ay:
	*(*int32)(unsafe.Add(a, _consts[124])) = 1
	aX = *(*int64)(unsafe.Add(a, _consts[129]))
	if aX == 0 {
		goto j
	}
	if aW < aX-aV {
		goto j
	}
	goto i
az:
	*(*int32)(unsafe.Add(a, _consts[126])) = V
	goto aA
am:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = bW
	aY = B
	goto ap
an:
	ae = 64
	goto ao
n:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 7
	goto m
Q:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = b4
	a0 = C
	goto T
R:
	af = 64
	goto S
U:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aI = ca
	aJ = aF
	goto Y
V:
	aH = ab
	goto W
Z:
	base.MemoryCopy(m, aI+aJ, l2, l3)
	goto aa
}
func Fn21213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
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
	ao = Fn20025(m, t, 0)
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
	au = Fn19905(m, at)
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
	h = Fn20021(m, aw, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 0 {
		goto o
	}
	aF = Fn19983(m, 23766712)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	R = aF
p:
	aH = Fn19861(m)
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
	T = Fn19915(m, d)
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
	aP = Fn19916(m, u, T)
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
	Fn21212(m, l0, 8801226, b)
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
	H = Fn21211(m, l0, 9137640, b+96)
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
	Fn19920(m, j, l3)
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
	Fn19925(m, J, K)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	L = 23766712
z:
	aA = Fn19983(m, L)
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
	aD = Fn19916(m, N, O)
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
	k = Fn19863(m, base.I64_extend_i32_s(h))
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
	Fn19914(m, u, d)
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
	Fn21212(m, l0, 9242244, b+32)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[118]))
	if aX != 0 {
		goto F
	}
G:
	a5 = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[a5].(func(*base.Module, int32))(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
c:
	bl = *(*int32)(unsafe.Add(a, _consts[118]))
	if bl != 0 {
		goto H
	}
I:
	bt = *(*int32)(unsafe.Add(a, _consts[130]))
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
	Fn21212(m, l0, 9230961, b+16)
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
	Fn21212(m, l0, 9230995, b+48)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto c
F:
	aY = *(*int32)(unsafe.Add(a, _consts[125]))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 25702016
	a2 = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = a2 - aZ
	a3 = 25702052
	a4 = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = a4 - 1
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
	Fn21215(m, l0, 1, F, l3)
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
	Fn21212(m, l0, 8452748, b+80)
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
	Fn21212(m, l0, 8462606, b - -64)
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
	Fn21215(m, l0, 0, F, l3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn21213(m, l0, x-1, e+12, F)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bh + 1
	goto O
H:
	bm = *(*int32)(unsafe.Add(a, _consts[125]))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 25702016
	bq = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = bq - bn
	br = 25702052
	bs = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = bs - 1
	goto I
}
func Fn22323(m *base.Module, l0 int32) {
	a := m.M
	var R, aK, aL, aM, S, T, U, aN, x, V, h, W, X, aO, aP, aQ int32
	var aR, p, aS, Y, Z, aT, aU, aa, aV, ab, c, y, ac, q, ad, r int32
	var s, aW, z, j, aX, A, k, aY, ae, af, ag, B, C, D, ah, ai int32
	var aj, ak, aZ, a0, al, a1, am, an, t, E, i, a2, a3, F, l, ao int32
	var u, a4, G, n, a5, H, o, a6, ap, aq, ar, I, J, K, as, at int32
	var au, av, a7, a8, aw, a9, ax, b, L, N, d, ba, ay, O, bb, az int32
	var bc, bd, aA, be, bf, bg, bh, aB, aC, bi, bj, aD, bk, bl int32
	var aE, aF, v, aG, P, aH, aI, w, aJ, Q int64
	var e, f, g float64
	_, _, _, _, _, _ = aW, aX, aY, a4, a5, a6
	R = 0
	aK = m.G0
	m.G0 = aK - 32
	aL = m.G0
	if aL < R {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < aM {
		goto f
	}
g:
	bl = m.G0
	m.G0 = bl + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	S = l0 + 72
	T = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	U = T + 24
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	x = aN
	V = R
h:
	h = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if uint32(h) <= 3 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = 52
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.T0[aP].(func(*base.Module, int32))(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(S+h<<2)))
	p = aR
k:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	switch aS {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = 48
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.T0[bi].(func(*base.Module, int32))(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
b:
	aD = V + 1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aD < bk {
		x = x + 84
		V = aD
		goto h
	}
	goto g
i:
	W = *(*int32)(unsafe.Add(a, uint32(S+h<<2)))
	if W != 0 {
		p = W
		goto k
	}
	goto j
a:
	return
n:
	au = T + 56 + h<<2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if av == 0 {
		goto o
	}
	ax = av
p:
	b = ax
	L = 23811040
	N = 0
q:
	e = float64(1)
	f = *(*float64)(unsafe.Add(a, uint32(L)))
	d = N + p
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	g = float64(8)
	*(*float32)(unsafe.Add(a, uint32(b))) = base.F32_demote_f64(base.F64_div(e, base.F64_mul(base.F64_mul(f, base.F64_convert_i32_u(ba)), g)))
	ay = 16
	O = 8
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(d+O))))
	*(*float32)(unsafe.Add(a, uint32(b+ay))) = base.F32_demote_f64(base.F64_div(e, base.F64_mul(base.F64_mul(f, base.F64_convert_i32_u(bb)), g)))
	az = 4
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	*(*float32)(unsafe.Add(a, uint32(b+az))) = base.F32_demote_f64(base.F64_div(e, base.F64_mul(base.F64_mul(base.F64_mul(f, base.F64_convert_i32_u(bc)), float64(1.387039845)), g)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(d+az))))
	*(*float32)(unsafe.Add(a, uint32(b+O))) = base.F32_demote_f64(base.F64_div(e, base.F64_mul(base.F64_mul(base.F64_mul(f, base.F64_convert_i32_u(bd)), float64(1.306562965)), g)))
	aA = 12
	be = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	*(*float32)(unsafe.Add(a, uint32(b+aA))) = base.F32_demote_f64(base.F64_div(e, base.F64_mul(base.F64_mul(base.F64_mul(f, base.F64_convert_i32_u(be)), float64(1.175875602)), g)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d+10))))
	*(*float32)(unsafe.Add(a, uint32(b+20))) = base.F32_demote_f64(base.F64_div(e, base.F64_mul(base.F64_mul(base.F64_mul(f, base.F64_convert_i32_u(bf)), float64(0.785694958)), g)))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(d+aA))))
	*(*float32)(unsafe.Add(a, uint32(b+24))) = base.F32_demote_f64(base.F64_div(e, base.F64_mul(base.F64_mul(base.F64_mul(f, base.F64_convert_i32_u(bg)), float64(0.5411961)), g)))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d+14))))
	*(*float32)(unsafe.Add(a, uint32(b+28))) = base.F32_demote_f64(base.F64_div(e, base.F64_mul(base.F64_mul(base.F64_mul(f, base.F64_convert_i32_u(bh)), float64(0.275899379)), g)))
	aB = N + ay
	if aB != 128 {
		b = b + 32
		L = L + O
		N = aB
		goto q
	}
	goto b
m:
	aj = U + h<<2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 0 {
		goto r
	}
	am = ak
s:
	an = 0
	t = an
	E = an
t:
	i = E + am
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(t)+uint32(_consts[131]))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(t+p))))
	F = int32(uint32(a2*a3+1024) >> 11)
	l = F & 65535
	if uint32(l) <= 1 {
		goto u
	}
	u = int32(uint32(l) >> 1)
	a4 = base.B2i32(uint32(l) < 256)
	if uint32(l) < 256 {
		goto v
	}
	G = 16
w:
	if uint32(l) < 256 {
		goto x
	}
	n = F
y:
	a5 = base.B2i32(uint32(n&65535) < 4096)
	if uint32(n&65535) < 4096 {
		goto z
	}
	H = G
A:
	if uint32(n&65535) < 4096 {
		goto B
	}
	o = n
C:
	a6 = base.B2i32(uint32(o&65535) < 16384)
	if uint32(o&65535) < 16384 {
		goto D
	}
	ap = H
E:
	if uint32(o&65535) < 16384 {
		goto F
	}
	aq = o
G:
	ar = ap - base.B2i32(0 <= aq<<16)
	I = ar + 31
	aH = int64(1) << (uint(base.I64_extend_i32_u(I)) % 64)
	aI = base.I64_extend_i32_u(l)
	w = base.I64_div_u_s(aH, aI)
	aJ = aH - w*aI
	if aJ == 0 {
		goto H
	}
	if uint64(aJ) <= uint64(base.I64_extend_i32_u(u)) {
		goto I
	}
	J = I
	Q = w + 1
	K = u
c:
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(Q)
	*(*int32)(unsafe.Add(a, uint32(i+512))) = 1
	*(*int32)(unsafe.Add(a, uint32(i+256))) = K
	as = J - 32
J:
	*(*int32)(unsafe.Add(a, uint32(i+768))) = as
	at = E + 4
	if at != 256 {
		t = t + 2
		E = at
		goto t
	}
	goto b
l:
	Y = U + h<<2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 0 {
		goto K
	}
	ab = Z
L:
	c = ab
	y = 0
M:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(y+p))))
	q = ac << 3
	if q&65528 == 0 {
		goto N
	}
	r = q & 65535
	s = int32(uint32(r) >> 1)
	aW = base.B2i32(uint32(r) < 256)
	if uint32(r) < 256 {
		goto O
	}
	z = 16
P:
	if uint32(r) < 256 {
		goto Q
	}
	j = q
R:
	aX = base.B2i32(uint32(j&65535) < 4096)
	if uint32(j&65535) < 4096 {
		goto S
	}
	A = z
T:
	if uint32(j&65535) < 4096 {
		goto U
	}
	k = j
V:
	aY = base.B2i32(uint32(k&65535) < 16384)
	if uint32(k&65535) < 16384 {
		goto W
	}
	ae = A
X:
	if uint32(k&65535) < 16384 {
		goto Y
	}
	af = k
Z:
	ag = ae - base.B2i32(0 <= af<<16)
	B = ag + 31
	aE = int64(1) << (uint(base.I64_extend_i32_u(B)) % 64)
	aF = base.I64_extend_i32_u(q) & 65535
	v = base.I64_div_u_s(aE, aF)
	aG = aE - v*aF
	if aG == 0 {
		goto aa
	}
	if uint64(aG) <= uint64(base.I64_extend_i32_u(s)) {
		goto ab
	}
	C = B
	P = v + 1
	D = s
d:
	*(*uint32)(unsafe.Add(a, uint32(c))) = uint32(P)
	*(*int32)(unsafe.Add(a, uint32(c+512))) = 1
	*(*int32)(unsafe.Add(a, uint32(c+256))) = D
	ah = C - 32
ac:
	*(*int32)(unsafe.Add(a, uint32(c+768))) = ah
	ai = y + 2
	if ai != 128 {
		c = c + 4
		y = ai
		goto M
	}
	goto b
K:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aa = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa
	ab = aa
	goto L
N:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+512))) = ad
	*(*int32)(unsafe.Add(a, uint32(c+256))) = 0
	ah = -32
	goto ac
O:
	z = 8
	goto P
Q:
	j = ac << 11
	goto R
S:
	A = z - 4
	goto T
U:
	k = j << 4
	goto V
W:
	ae = A - 2
	goto X
Y:
	af = k << 2
	goto Z
aa:
	C = ag + 30
	P = int64(uint64(v) >> 1)
	D = s
	goto d
ab:
	C = B
	P = v
	D = s | 1
	goto d
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	al = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = al
	am = al
	goto s
u:
	ao = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	*(*int32)(unsafe.Add(a, uint32(i+512))) = ao
	*(*int32)(unsafe.Add(a, uint32(i+256))) = 0
	as = -32
	goto J
v:
	G = 8
	goto w
x:
	n = F << 8
	goto y
z:
	H = G - 4
	goto A
B:
	o = n << 4
	goto C
D:
	ap = H - 2
	goto E
F:
	aq = o << 2
	goto G
H:
	J = ar + 30
	Q = int64(uint64(w) >> 1)
	K = u
	goto c
I:
	J = I
	Q = w
	K = u + 1
	goto c
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	aw = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 256)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aw
	ax = aw
	goto p
}
func Fn22689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn24360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, cK, b, cL, n, cM, g, cN, cO, j, c, cP, at, bh, cQ, bi int32
	var cR, aa, ab, k, cS, bj, ac, ad, au, cT, cU, cV, o, cW, bk, bl int32
	var bm, av, aw, cX, ax, t, cY, ay, bn, az, bo, cZ, aA, ae, aB, bp int32
	var bq, br, R, c0, bs, aC, c1, bt, bu, bv, bw, c2, aD, af, bx, p int32
	var c3, by, bz, c4, bA, bB, bC, c5, bD, bE, l, A, c6, S, B, c7 int32
	var bF, c8, T, bG, bH, bI, bJ, c9, bK, bL, ag, bM, u, aE, da, aF int32
	var bN, aG, bO, aH, bP, db, aI, ah, bQ, bR, aJ, bS, bT, bU, U, dc int32
	var bV, aK, dd, bW, bX, bY, bZ, de, aL, ai, df, C, aM, aN, dg, dh int32
	var di, aO, dj, aP, aQ, dk, dl, dm, aR, b0, b1, b2, aj, D, d, dn int32
	var e, b3, do, aS, aT, dp, aU, v, b4, V, h, dq, dr, b5, E, ds int32
	var dt, du, dv, dw, dx, dy, ak, W, dz, aV, dA, F, dB, dC, b6, G int32
	var dD, dE, H, dF, dG, dH, dI, dJ, dK, al, dL, w, b7, b8, dM, dN int32
	var dO, dP, b9, ca, cb, cc, cd, dQ, X, aW, ce, I, f, dR, cf, cg int32
	var am, dS, aX, aY, dT, aZ, ch, q, ci, cj, ck, x, i, dU, dV, cl int32
	var J, dW, dX, dY, dZ, d0, d1, d2, an, Y, d3, a0, d4, K, d5, d6 int32
	var cm, L, d7, d8, N, d9, ea, eb, ec, ed, ee, ao, ef, y, cn, co int32
	var eg, eh, ei, ej, cp, cq, cr, cs, ct, ek, Z, a1, cu, r, el, em int32
	var cv, cw, O, en, a2, a3, eo, a4, cx, s, cy, cz, cA, z, a5, ep int32
	var eq, cB, cC, er, cD, cE, P, es, et, a6, a7, eu, ev, ew, a8, ex int32
	var ey, ez, eA, cF, eB, a9, eC, ap, aq, eD, ar, eE, eF, eG, cG, cH int32
	var eH, eI, eJ, eK, eL, ba, bb, eM, eN, eO, bc, eP, eQ, eR, eS, cI int32
	var eT, bd, eU, be, eV, eW, Q, eX, eY, eZ, e0, cJ int32
	var bf, bg int64
	_, _, _, _, _, _, _, _ = ex, ez, eE, eK, eQ, eV, eX, eZ
	as = 0
	cK = m.G0
	b = cK - 320
	m.G0 = b
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cL <= as {
		goto F
	}
	cJ = as
G:
	m.G0 = b + 320
	return cJ
F:
	n = Fn25972(m, b+224)
	a = m.M
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = bf
	cM = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(n))) = 24277392
	*(*int64)(unsafe.Add(a, uint32(n)+80)) = bf
	*(*int64)(unsafe.Add(a, uint32(n)+88)) = bf
	g = Fn25972(m, b+128)
	a = m.M
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = bg
	cN = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(cN)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(g))) = 24277392
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = bg
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = bg
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cO {
		Q = as
		goto d
	}
	j = l0 + 60
	c = l1
H:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if at < 0 {
		goto I
	}
	bh = at >> 5
J:
	if bh != 0 {
		goto K
	}
	aa = 65535
L:
	ab = aa + 1
	k = Fn26645(m, b - -64, c+4, 0, ab)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 1
	bj = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if bj < 0 {
		p = c
		goto h
	}
	ac = bj
	ad = c
M:
	au = 0
	if ac < au {
		o = au
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if cT <= ac {
		o = au
		goto u
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(cU+ac<<2)))
	o = cV
u:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	bk = 1
	bl = cW & bk
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	if bm&bk != 0 {
		goto N
	}
	if bl != 0 {
		p = ad
		goto h
	}
	av = o + 4
	aw = 0
	cX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = base.I32_extend16_s(bm)
	if ax < aw {
		goto O
	}
	t = ax >> 5
P:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ax&2 != 0 {
		goto Q
	}
	ay = cY
R:
	bn = 0
	if bn < t {
		goto S
	}
	az = bn
T:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(av)+4)))
	if bo&1 != 0 {
		goto U
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aA = base.I32_extend16_s(bo)
	if aA < 0 {
		goto V
	}
	ae = aA >> 5
W:
	if aw < ae {
		goto X
	}
	aB = ae
Y:
	bp = ae - aB
	if t < bp {
		goto Z
	}
	bq = bp
aa:
	br = 0
	if br <= t {
		goto ab
	}
	R = br
ac:
	if ay == 0 {
		goto ad
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(av)+16))
	bs = t & (t >> 31) << 1
	aC = ay + bs
	if az < 0 {
		goto ae
	}
	bt = az
af:
	if bt != R {
		goto ag
	}
	bu = 1
	if R == 0 {
		aD = bu
		goto v
	}
	if aA&2 != 0 {
		goto ah
	}
	bv = c0
ai:
	bw = aB<<1 + bv
	if bw == aC {
		aD = bu
		goto v
	}
	c2 = Fn26903(m, bw, aC, R)
	a = m.M
	aD = base.B2i32(c2 == 0)
v:
	af = aD
m:
	if af == 0 {
		p = ad
		goto h
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = 1
	bx = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if 0 <= bx {
		ac = bx
		ad = o
		goto M
	}
	p = o
h:
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	by = int32(*(*int16)(unsafe.Add(a, uint32(p)+8)))
	if by < 0 {
		goto ak
	}
	bz = by >> 5
al:
	if ab == bz {
		goto am
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = bA
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = bA
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if bB&1 != 0 {
		goto an
	}
	bC = bB & 30
ao:
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(bC)
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bD = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if bD < 0 {
		goto ap
	}
	bE = bD >> 5
aq:
	if ab != bE {
		goto ar
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aQ = 0
	if aP < aQ {
		aR = aQ
		goto w
	}
	dk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if dk <= aP {
		aR = aQ
		goto w
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+aP<<2)))
	aR = dm
w:
	b0 = 512
	b1 = dj
	b2 = aR
as:
	aj = b0
	D = b2
at:
	d = Fn26643(m, b, D+4, ab)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b3 = 0
	do = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aS = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aS < b3 {
		goto au
	}
	aT = aS >> 5
av:
	if uint32(aT) <= uint32(b3) {
		V = 65535
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aS&2 != 0 {
		goto aw
	}
	aU = dp
ax:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(aU+0))))
	if v&63488 != 55296 {
		V = v
		goto i
	}
	if v&1024 == 0 {
		goto ay
	}
	V = v
i:
	h = V
az:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if h < dq {
		goto x
	}
	if 65535 < uint32(h) {
		goto y
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(dr+int32(uint32(h)>>8)))))
	if b5 == 0 {
		goto x
	}
	if int32(1)<<(uint(int32(uint32(h)>>5)&7)%32)&b5 != 0 {
		goto y
	}
x:
	I = aj & -513
aA:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cf = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cf < 0 {
		goto aB
	}
	cg = cf >> 5
aC:
	am = cg - 1
	dS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aX < 0 {
		goto aD
	}
	aY = aX >> 5
aE:
	if uint32(aY) <= uint32(am) {
		x = 65535
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aX&2 != 0 {
		goto aF
	}
	aZ = dT
aG:
	ch = aZ + am<<1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	if q&63488 != 55296 {
		x = q
		goto b
	}
	if q&1024 == 0 {
		goto aH
	}
	if am <= 0 {
		x = q
		goto b
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(ch-2))))
	if ck&64512 != 55296 {
		x = q
		goto b
	}
	x = q + ck<<10 - 56613888
b:
	i = x
aI:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if i < dU {
		r = I
		goto n
	}
	if uint32(i) <= 65535 {
		goto aJ
	}
aK:
	if i&-1024 != 55296 {
		goto aL
	}
	a0 = 1
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(a0) < uint32(d4) {
		y = a0
		goto j
	}
	K = a0
aM:
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if uint32(d5) <= uint32(K) {
		Z = 0
		goto e
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(d6) <= uint32(K) {
		y = K
		goto j
	}
	cm = K & 6
	if 3 <= uint32(cm) {
		goto aN
	}
	a1 = int32(uint32(cm) >> 1)
z:
	if 255 < uint32(a1) {
		goto aO
	}
	cu = I
aP:
	r = cu
n:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+609)))
	if el == 0 {
		P = r
		goto k
	}
	if r&2048 != 0 {
		P = r
		goto k
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cv = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cv < 0 {
		goto aQ
	}
	cw = cv >> 5
aR:
	if cw <= 0 {
		P = r
		goto k
	}
	O = 0
aS:
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if a2 < 0 {
		goto aT
	}
	a3 = a2 >> 5
aU:
	if uint32(a3) <= uint32(O) {
		z = 65535
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a2&2 != 0 {
		goto aV
	}
	a4 = eo
aW:
	cx = a4 + O<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	if s&63488 != 55296 {
		z = s
		goto c
	}
	if s&1024 == 0 {
		goto aX
	}
	if O <= 0 {
		z = s
		goto c
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(cx-2))))
	if cA&64512 != 55296 {
		z = s
		goto c
	}
	z = s + cA<<10 - 56613888
c:
	a5 = z
aY:
	ep = Fn25627(m, a5)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		goto aZ
	}
	if 65535 < a5 {
		goto a0
	}
	cB = 1
a1:
	cC = cB + O
	er = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cD = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cD < 0 {
		goto a2
	}
	cE = cD >> 5
a3:
	if cC < cE {
		O = cC
		goto aS
	}
	P = r
k:
	es = *(*int32)(unsafe.Add(a, uint32(D)+68))
	Fn26070(m, g, d, es, l2)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if D != p {
		goto a4
	}
	ez = Fn26647(m, d)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cF = Fn24361(m, l0, b1, g, l2)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	a9 = 0
	eC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a9 < eC {
		be = a9
		goto o
	}
	if 524288 <= cF {
		goto a5
	}
	ap = D
	aq = P | cF<<13 | 201
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aq
	if aa == 0 {
		goto a7
	}
	ar = 0
	eE = Fn26644(m, k, ar, 1, ar, ar, ar)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cG = int32(*(*int16)(unsafe.Add(a, uint32(b)+68)))
	if cG < 0 {
		goto a8
	}
	cH = cG >> 5
a9:
	Fn26690(m, k, cH)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	Fn26070(m, n, k, aq, l2)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if eJ < 0 {
		goto ba
	}
bb:
	eK = Fn26647(m, k)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	bb = 0
	if ba < bb {
		bc = bb
		goto A
	}
	eM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eM <= ba {
		bc = bb
		goto A
	}
	eN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+ba<<2)))
	bc = eO
A:
	eP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eP <= 0 {
		c = bc
		goto H
	}
	Q = 0
d:
	eX = Fn26068(m, g)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	eZ = Fn26068(m, n)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cJ = Q
	goto G
o:
	eV = Fn26647(m, k)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	Q = be
	goto d
ba:
	eQ = Fn26647(m, k)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	cI = Fn24361(m, l0, eS, n, l2)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	bd = 0
	eU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bd < eU {
		Q = bd
		goto d
	}
	if 524288 <= cI {
		goto bc
	}
	Q = cI<<13 | 200
	goto d
I:
	bh = cP
	goto J
K:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if at&2 != 0 {
		goto bd
	}
	bi = cQ
be:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	aa = cR
	goto L
bd:
	bi = c + 10
	goto be
a:
	return 0
N:
	if bl != 0 {
		goto aj
	}
	p = ad
	goto h
O:
	t = cX
	goto P
Q:
	ay = b + 70
	goto R
S:
	az = t
	goto T
U:
	af = 0
	goto m
V:
	ae = cZ
	goto W
X:
	aB = aw
	goto Y
Z:
	bq = t
	goto aa
ab:
	R = bq
	goto ac
ad:
	af = base.B2i32(R == 0)
	goto m
ae:
	c1 = Fn26892(m, aC+bs)
	a = m.M
	bt = c1
	goto af
ag:
	af = 0
	goto m
ah:
	bv = o + 10
	goto ai
ak:
	bz = c3
	goto al
am:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+68))
	ap = p
	aq = c4
	goto a6
an:
	bC = 2
	goto ao
ap:
	bE = c5
	goto aq
ar:
	l = l1
	A = 0
bf:
	c6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	S = int32(*(*int16)(unsafe.Add(a, uint32(l)+8)))
	if S < 0 {
		goto bg
	}
	B = S >> 5
bh:
	if B != 0 {
		goto bi
	}
	T = 65535
bj:
	if T == aa {
		goto bk
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if bG == 1 {
		goto bl
	}
	if T == 0 {
		C = bG
		goto f
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	bI = 1
	bJ = bH & bI
	if S&bI != 0 {
		goto bm
	}
	if bJ != 0 {
		goto bn
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bK = base.I32_extend16_s(bH)
	if bK < 0 {
		goto bo
	}
	bL = bK >> 5
bp:
	if 0 < B {
		goto bq
	}
	ag = B
br:
	bM = B - ag
	if T < bM {
		goto bs
	}
	u = bM
bt:
	aE = bL - u
	da = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if S&2 != 0 {
		goto bu
	}
	aF = da
bv:
	bN = 0
	if bN < ag {
		goto bw
	}
	aG = bN
bx:
	bO = B - aG
	if u < bO {
		goto by
	}
	aH = bO
bz:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if bP&1 != 0 {
		goto bA
	}
	db = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aI = base.I32_extend16_s(bP)
	if aI < 0 {
		goto bB
	}
	ah = aI >> 5
bC:
	if aE < ah {
		goto bD
	}
	bQ = ah
bE:
	bR = 0
	if bR <= aE {
		goto bF
	}
	aJ = bR
bG:
	bS = ah - aJ
	if u < bS {
		goto bH
	}
	bT = bS
bI:
	bU = 0
	if bU <= u {
		goto bJ
	}
	U = bU
bK:
	if aF == 0 {
		goto bL
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bV = aG << 1
	aK = aF + bV
	if aH < 0 {
		goto bM
	}
	bW = aH
bN:
	if bW != U {
		goto bO
	}
	bX = 1
	if U == 0 {
		aL = bX
		goto B
	}
	if aI&2 != 0 {
		goto bP
	}
	bY = dc
bQ:
	bZ = aJ<<1 + bY
	if bZ == aK {
		aL = bX
		goto B
	}
	de = Fn26903(m, bZ, aK, U)
	a = m.M
	aL = base.B2i32(de == 0)
B:
	ai = aL
p:
	if ai == 0 {
		C = A
		goto f
	}
bR:
	df = *(*int32)(unsafe.Add(a, uint32(l)+72))
	C = df
f:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+84))
	aN = 0
	if aM < aN {
		aO = aN
		goto C
	}
	dg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if dg <= aM {
		aO = aN
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	di = *(*int32)(unsafe.Add(a, uint32(dh+aM<<2)))
	aO = di
C:
	l = aO
	A = C
	goto bf
bg:
	B = c6
	goto bh
bi:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if S&2 != 0 {
		goto bS
	}
	bF = c7
bT:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	T = c8
	goto bj
bS:
	bF = l + 10
	goto bT
bk:
	b0 = 768
	b1 = A
	b2 = c
	goto as
bl:
	C = A
	goto f
bm:
	if bJ != 0 {
		goto bR
	}
	C = A
	goto f
bn:
	C = A
	goto f
bo:
	bL = c9
	goto bp
bq:
	ag = 1
	goto br
bs:
	u = T
	goto bt
bu:
	aF = l + 10
	goto bv
bw:
	aG = ag
	goto bx
by:
	aH = u
	goto bz
bA:
	ai = 0
	goto p
bB:
	ah = db
	goto bC
bD:
	bQ = aE
	goto bE
bF:
	aJ = bQ
	goto bG
bH:
	bT = u
	goto bI
bJ:
	U = bT
	goto bK
bL:
	ai = base.B2i32(U == 0)
	goto p
bM:
	dd = Fn26892(m, aK+bV)
	a = m.M
	bW = dd
	goto bN
bO:
	ai = 0
	goto p
bP:
	bY = k + 6
	goto bQ
y:
	if h&-1024 != 55296 {
		goto bU
	}
	aV = 1
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(aV) < uint32(dA) {
		w = aV
		goto l
	}
	F = aV
bV:
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(e)+30)))
	if uint32(dB) <= uint32(F) {
		X = 0
		goto g
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(dC) <= uint32(F) {
		w = F
		goto l
	}
	b6 = F & 6
	if 3 <= uint32(b6) {
		goto bW
	}
	aW = int32(uint32(b6) >> 1)
D:
	if uint32(aW) < 256 {
		goto bX
	}
	ce = aj
bY:
	I = ce
	goto aA
au:
	aT = do
	goto av
aw:
	aU = d + 6
	goto ax
ay:
	if 1 == aT {
		V = v
		goto i
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(aU+2))))
	if b4&64512 != 56320 {
		V = v
		goto i
	}
	h = v<<10 + b4 - 56613888
	goto az
g:
	aW = X
	goto D
l:
	b7 = 0
	b8 = w & 65535
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if uint32(b8) <= uint32(dM) {
		X = b7
		goto g
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if b8 == dN|1 {
		X = b7
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	if uint32(w&65535) < uint32(b9) {
		goto bZ
	}
	ca = dP + (w - b9)
b0:
	cb = dO + ca&65534
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	cd = int32(uint32(cc) >> 8)
	if cc&128 == 0 {
		X = cd
		goto g
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(cb-1))))
	X = dQ<<8 | cd
	goto g
bU:
	E = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(h) <= 65535 {
		goto b1
	}
	if uint32(h) <= 1114111 {
		goto b2
	}
	dy = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ak = dy - 1
q:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(ds+ak<<1))))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+22)))
	if uint32(W) < uint32(dz) {
		w = W
		goto l
	}
	if uint32(W) < 64512 {
		F = W
		goto bV
	}
	aW = int32(uint32(W)>>1) & 255 * 257
	goto D
b1:
	dt = *(*int32)(unsafe.Add(a, uint32(E)))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(dt+int32(uint32(h)>>5)&134217726))))
	ak = du + h&63
	goto q
b2:
	dv = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if !(dv <= h) {
		dx = Fn26316(m, E, h)
		a = m.M
		ak = dx
		goto q
	}
	dw = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ak = dw - 2
	goto q
bW:
	G = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dD = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	H = h + int32(uint32(F)>>3) - dE
	if uint32(H) <= 65535 {
		goto b3
	}
	if uint32(H) <= 1114111 {
		goto b4
	}
	dK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	al = dK - 1
r:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(dD+al<<1))))
	w = dL
	goto l
b3:
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(dF+int32(uint32(H)>>5)&134217726))))
	al = dG + H&63
	goto r
b4:
	dH = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if !(dH <= H) {
		dJ = Fn26316(m, G, H)
		a = m.M
		al = dJ
		goto r
	}
	dI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	al = dI - 2
	goto r
bZ:
	ca = w
	goto b0
bX:
	ce = aj & -513
	goto bY
aB:
	cg = dR
	goto aC
aD:
	aY = dS
	goto aE
aF:
	aZ = d + 6
	goto aG
aH:
	ci = am + 1
	if ci == aY {
		x = q
		goto b
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+ci<<1))))
	if cj&64512 != 56320 {
		x = q
		goto b
	}
	i = q<<10 + cj - 56613888
	goto aI
aJ:
	dV = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(dV+int32(uint32(i)>>8)))))
	if cl == 0 {
		r = I
		goto n
	}
	if int32(1)<<(uint(int32(uint32(i)>>5)&7)%32)&cl == 0 {
		r = I
		goto n
	}
	goto aK
e:
	a1 = Z
	goto z
j:
	cn = 0
	co = y & 65535
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if uint32(co) <= uint32(eg) {
		Z = cn
		goto e
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	if co == eh|1 {
		Z = cn
		goto e
	}
	ei = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(y&65535) < uint32(cp) {
		goto b5
	}
	cq = ej + (y - cp)
b6:
	cr = ei + cq&65534
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	ct = int32(uint32(cs) >> 8)
	if cs&128 == 0 {
		Z = ct
		goto e
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(cr-1))))
	Z = ek<<8 | ct
	goto e
aL:
	J = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dW = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(i) <= 65535 {
		goto b7
	}
	if uint32(i) <= 1114111 {
		goto b8
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	an = d2 - 1
s:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(dW+an<<1))))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(Y) < uint32(d3) {
		y = Y
		goto j
	}
	if uint32(Y) < 64512 {
		K = Y
		goto aM
	}
	a1 = int32(uint32(Y)>>1) & 255 * 257
	goto z
b7:
	dX = *(*int32)(unsafe.Add(a, uint32(J)))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(dX+int32(uint32(i)>>5)&134217726))))
	an = dY + i&63
	goto s
b8:
	dZ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if !(dZ <= i) {
		d1 = Fn26316(m, J, i)
		a = m.M
		an = d1
		goto s
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	an = d0 - 2
	goto s
aN:
	L = *(*int32)(unsafe.Add(a, uint32(f)+32))
	d7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	N = i + int32(uint32(K)>>3) - d8
	if uint32(N) <= 65535 {
		goto b9
	}
	if uint32(N) <= 1114111 {
		goto ca
	}
	ee = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ao = ee - 1
t:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(d7+ao<<1))))
	y = ef
	goto j
b9:
	d9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d9+int32(uint32(N)>>5)&134217726))))
	ao = ea + N&63
	goto t
ca:
	eb = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if !(eb <= N) {
		ed = Fn26316(m, L, N)
		a = m.M
		ao = ed
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(L)+12))
	ao = ec - 2
	goto t
b5:
	cq = y
	goto b6
aO:
	cu = I | 1024
	goto aP
aQ:
	cw = em
	goto aR
aT:
	a3 = en
	goto aU
aV:
	a4 = d + 6
	goto aW
aX:
	cy = O + 1
	if cy == a3 {
		z = s
		goto c
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(a4+cy<<1))))
	if cz&64512 != 56320 {
		z = s
		goto c
	}
	a5 = s<<10 + cz - 56613888
	goto aY
aZ:
	P = r | 2048
	goto k
a0:
	cB = 2
	goto a1
a2:
	cE = er
	goto a3
a4:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+84))
	a7 = 0
	if a6 < a7 {
		a8 = a7
		goto E
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if eu <= a6 {
		a8 = a7
		goto E
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+a6<<2)))
	a8 = ew
E:
	ex = Fn26647(m, d)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	aj = P
	D = a8
	goto at
a5:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	be = a9
	goto o
a7:
	eD = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if eD < 0 {
		be = aq
		goto o
	}
	goto bb
a8:
	cH = eG
	goto a9
bc:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	Q = bd
	goto d
}
func Fn24400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var O, aD, b, aE, aF, n, aG, aH, aI, aJ, aK, aL, aM, c, v, aN int32
	var P, aO, aP, aQ, aR, aS, o, p, aT, Q, aU, j, aV, R, S, aW int32
	var T, aX, aY, U, aZ, a0, a1, a2, a3, w, x, V, W, X, Y, a4 int32
	var a5, a6, a7, y, a8, a9, z, ba, h, bb, bc, bd, be, i, bf, d int32
	var bg, bh, bi, bj, Z, k, f, bk, aa, bl, bm, bn, bo, ab, bp, ac int32
	var ad, bq, ae, A, br, B, af, ag, bs, ah, bt, bu, ai, bv, q, bw int32
	var bx, aj, ak, e, al, by, am, bz, bA, bB, bC, bD, r, s, bE, an int32
	var bF, l, bG, ao, ap, bH, aq, bI, bJ, ar, bK, bL, bM, bN, bO, C int32
	var D, as, at, au, av, bP, bQ, bR, bS, E, bT, bU, F, bV, g, G int32
	var bW, bX, bY, bZ, aw, ax, b0, b1, H, b2, b3, I, ay, az, b4, J int32
	var K, b5, b6, b7, b8, b9, ca, t, L, N, cb, cc, aA, aB, aC, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, u int32
	var cn, co, cp, cq int64
	_, _, _, _, _, _, _, _, _ = aI, b0, b9, cb, cd, cf, ch, cj, cl
	O = 0
	aD = m.G0
	b = aD - 720
	m.G0 = b
	aE = *(*int32)(unsafe.Add(a, uint32(l6)))
	if O < aE {
		u = b
		goto f
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(aF) <= 31 {
		goto r
	}
	i = Fn25385(m, b+300, l1, l6)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	d = Fn25385(m, b+72, l2, l6)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bh <= 0 {
		goto s
	}
	aA = b
	aB = d
	aC = i
t:
	cd = Fn25387(m, aB)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn25387(m, aC)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	u = aA
f:
	m.G0 = u + 720
	return
b:
	ch = Fn26647(m, b+236)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn26647(m, b+72)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = Fn25387(m, n)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	u = b
	goto f
r:
	n = Fn25385(m, b+300, l2, l6)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aH {
		goto u
	}
	aK = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 24307284
	Fn25389(m, b+236, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if aM&1 != 0 {
		goto b
	}
	c = l5
	v = 1
v:
	aN = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aN {
		h = c
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+44))
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, P, b+236, l6)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		h = c
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+244))
	o = int32(*(*int16)(unsafe.Add(a, uint32(b)+240)))
	if o < 0 {
		goto w
	}
	p = o >> 5
x:
	if p != 0 {
		goto y
	}
z:
	j = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if o&1 != 0 {
		goto A
	}
	if j&1 != 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j < 0 {
		goto B
	}
	R = j >> 5
C:
	if p != R {
		goto g
	}
	S = b + 236
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if j&2 != 0 {
		goto D
	}
	T = aW
E:
	aX = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if aY&2 != 0 {
		goto F
	}
	U = aX
G:
	aZ = Fn27942(m, U, T, p<<1)
	a = m.M
	if aZ == 0 {
		h = c
		goto c
	}
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < a0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a2 = Fn24381(m, a1, b+72, b+236, b+464)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != l4 {
		goto j
	}
	if l4 <= 0 {
		z = c
		goto k
	}
	w = b + 464
	x = l3
	V = l4
H:
	cn = *(*int64)(unsafe.Add(a, uint32(x)))
	co = *(*int64)(unsafe.Add(a, uint32(w)))
	if cn != co {
		goto j
	}
	W = 8
	X = V - 1
	if X != 0 {
		w = w + W
		x = x + W
		V = X
		goto H
	}
	z = c
k:
	ba = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ba {
		goto b
	}
	h = z
c:
	bb = Fn26647(m, b+236)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn25389(m, bb, n)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if be&1 != 0 {
		goto b
	}
	if v != 3001 {
		c = h
		v = v + 1
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 31
	goto b
a:
	return
u:
	aI = Fn25387(m, n)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	u = b
	goto f
w:
	p = aS
	goto x
y:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if o&2 != 0 {
		goto I
	}
	Q = aT
J:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if 54363 < uint32((aU+10332)&65535) {
		h = c
		goto c
	}
	goto z
I:
	Q = b + 242
	goto J
A:
	if j&1 == 0 {
		goto g
	}
	h = c
	goto c
B:
	R = aV
	goto C
D:
	T = l2 + 6
	goto E
F:
	U = b + 242
	goto G
j:
	if c == -1 {
		goto K
	}
	y = c
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn24368(m, a8, b+72, b+236, y, l6)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	z = y
	goto k
K:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = m.T0[a5].(func(*base.Module, int32, int32, int32, int32) int32)(m, Y, l3, l4, l6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	y = a6
	goto L
s:
	Fn25389(m, b+236, i)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if bj&1 != 0 {
		t = b
		L = d
		N = i
		goto l
	}
	Z = 6
	k = l5
	f = O
M:
	bk = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bk {
		J = k
		K = f
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+44))
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, aa, b+236, l6)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		J = k
		K = f
		goto h
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	if ab&1 != 0 {
		goto N
	}
	ac = 0
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ad&1 != 0 {
		q = ac
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+244))
	ae = base.I32_extend16_s(ab)
	if ae < 0 {
		goto O
	}
	A = ae >> 5
P:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = base.I32_extend16_s(ad)
	if B < 0 {
		goto Q
	}
	af = B >> 5
R:
	if A != af {
		q = ac
		goto i
	}
	ag = b + 236
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if B&2 != 0 {
		goto S
	}
	ah = bs
T:
	bt = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+4)))
	if bu&2 != 0 {
		goto U
	}
	ai = bt
V:
	bv = Fn27942(m, ai, ah, A<<1)
	a = m.M
	q = base.B2i32(base.B2i32(bv == 0) != 0)
i:
	Fn25389(m, b+8, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if bx&1 != 0 {
		aw = k
		ax = f
		goto m
	}
	if f <= 3000 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 31
n:
	b9 = Fn26647(m, b+8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	t = b
	L = d
	N = i
l:
	cb = Fn26647(m, t+236)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aA = t
	aB = L
	aC = N
	goto t
h:
	b5 = Fn26647(m, b+236)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn25389(m, b5, i)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if b8&1 == 0 {
		k = J
		f = K
		goto M
	}
	t = b
	L = d
	N = i
	goto l
N:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	q = bp
	goto i
O:
	A = bq
	goto P
Q:
	af = br
	goto R
S:
	ah = l1 + Z
	goto T
U:
	ai = b + 242
	goto V
m:
	b0 = Fn26647(m, b+8)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(H)
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if H < b2 {
		goto Y
	}
o:
	J = aw
	K = ax
	goto h
W:
	aj = 3001
	if f <= aj {
		goto Z
	}
	ak = f
aa:
	e = k
	al = f
ab:
	by = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < by {
		g = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+44))
	bB = m.T0[bA].(func(*base.Module, int32, int32, int32) int32)(m, am, b+8, l6)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		g = e
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+12)))
	if r < 0 {
		goto ac
	}
	s = r >> 5
ad:
	if s != 0 {
		goto ae
	}
af:
	if q&1 == 0 {
		goto e
	}
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if r&1 != 0 {
		goto ag
	}
	if l&1 != 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l < 0 {
		goto ah
	}
	ao = l >> 5
ai:
	if s != ao {
		goto e
	}
	ap = b + 8
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l&2 != 0 {
		goto aj
	}
	aq = bH
ak:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+4)))
	if bJ&2 != 0 {
		goto al
	}
	ar = bI
am:
	bK = Fn27942(m, ar, aq, s<<1)
	a = m.M
	if bK == 0 {
		g = e
		goto d
	}
e:
	bL = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bL {
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bN = Fn24381(m, bM, b+236, b+8, b+464)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != l4 {
		goto p
	}
	if l4 <= 0 {
		F = e
		goto q
	}
	C = b + 464
	D = l3
	as = l4
an:
	cp = *(*int64)(unsafe.Add(a, uint32(D)))
	cq = *(*int64)(unsafe.Add(a, uint32(C)))
	if cp != cq {
		goto p
	}
	at = 8
	au = as - 1
	if au != 0 {
		C = C + at
		D = D + at
		as = au
		goto an
	}
	F = e
q:
	bV = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bV {
		goto n
	}
	g = F
d:
	G = al + 1
	bW = Fn26647(m, b+8)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn25389(m, bW, d)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if bZ&1 != 0 {
		aw = g
		ax = G
		goto m
	}
	if G != ak {
		e = g
		al = G
		goto ab
	}
	goto X
Z:
	ak = aj
	goto aa
ac:
	s = bD
	goto ad
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r&2 != 0 {
		goto ao
	}
	an = bE
ap:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if 54363 < uint32((bF+10332)&65535) {
		g = e
		goto d
	}
	goto af
ao:
	an = b + 14
	goto ap
ag:
	if l&1 == 0 {
		goto e
	}
	g = e
	goto d
ah:
	ao = bG
	goto ai
aj:
	aq = l2 + Z
	goto ak
al:
	ar = b + 14
	goto am
p:
	if e == -1 {
		goto aq
	}
	E = e
ar:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn24368(m, bT, b+236, b+8, E, l6)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	F = E
	goto q
aq:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	bR = m.T0[bQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, av, l3, l4, l6)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	E = bR
	goto ar
Y:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	I = b3
	ay = H
as:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	az = ay + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if az < b4 {
		I = I + 4
		ay = az
		goto as
	}
	goto o
	goto o
}
func Fn24533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, ad, b, ae, af, ag, ah, q, ai, aj, y, ak, z, A, B, al int32
	var r, am, an, C, ao, g, j, k, ap, aq, ar, as, at, au, f, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, s, D, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, E, c, t, aQ, F, l, u, v, G, H int32
	var aR, aS, aT, aU, aV, aW, I, h, w, n, J, K, L, N, O, aX int32
	var aY, aZ, a0, a1, a2, x, P, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var o, p, bc, bd, Q, be, bf, R, d, S, T, U, V, W, X, bg int32
	var bh, bi, bj, bk, bl, e int32
	var Y, Z, aa, ab, ac int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aq, at, aF, aO, aT, aV, aZ, a1, a7, ba, bi, bk
	i = 0
	ad = m.G0
	b = ad - 976
	m.G0 = b
	if l1 == l2 {
		e = i
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ae {
		e = i
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	q = m.T0[ah].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	y = m.T0[aj].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if q == y {
		goto d
	}
	g = i
	j = q
	k = y
e:
	if 0 <= j {
		goto f
	}
g:
	if 0 <= k {
		goto h
	}
i:
	f = int32(uint32(ag)>>1) & 1
	if g == 0 {
		goto j
	}
	if 0 <= j {
		goto k
	}
l:
	if k < 0 {
		c = g
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = Fn24180(m, ay, k, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		c = g
		goto c
	}
m:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aC = m.T0[aB].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if g < 2 {
		goto n
	}
	s = g + 1
	D = aC
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = Fn24180(m, aH, D, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	E = s - 1
	if 3 <= E {
		s = E
		D = aL
		goto o
	}
	c = 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if aQ&1 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = l1
	*(*uint8)(unsafe.Add(a, uint32(b)+860)) = uint8(f)
	I = -1
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = I
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Z
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+520)) = uint8(h)
	w = 40
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+868)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 528
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = n
	J = 23941572
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = J
	K = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = K
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = L
	N = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = N
	O = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+892)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l2
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*uint16)(unsafe.Add(a, uint32(b)+404)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	aX = Fn24496(m, b+488, b, t, l3)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn24959(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn24959(m, b+488)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	x = aX
r:
	if x != 0 {
		e = x
		goto b
	}
	P = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if a4 < 61440 {
		e = P
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a5 {
		e = P
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 3)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	ba = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l2, c, 3)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+16)))
	if bd&1 == 0 {
		goto s
	}
	R = 23934980
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = R
	ab = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = l1
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+884)) = uint8(d)
	S = -1
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = S
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+544)) = uint8(d)
	T = 40
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = d
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+916)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = b + 552
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = U
	W = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = W
	X = 23941572
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = l2
	*(*uint8)(unsafe.Add(a, uint32(b)+396)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ac
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*uint16)(unsafe.Add(a, uint32(b)+428)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	bg = Fn24524(m, p, b+488, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23934980
	bi = Fn24959(m, b+24)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = 23934980
	bk = Fn24959(m, b+512)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = bg
b:
	m.G0 = b + 976
	return e
a:
	return 0
d:
	z = i
	A = q
t:
	if A < 0 {
		e = i
		goto b
	}
	B = z + 1
	al = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	r = m.T0[al].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	C = m.T0[an].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if r == C {
		z = B
		A = r
		goto t
	}
	g = B
	j = r
	k = C
	goto e
f:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto g
h:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto i
j:
	c = 0
	goto c
k:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = Fn24180(m, av, j, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto m
	}
	goto l
n:
	c = 0
	goto c
p:
	c = s - 2
	goto c
q:
	*(*uint8)(unsafe.Add(a, uint32(b)+860)) = uint8(f)
	F = -1
	*(*int32)(unsafe.Add(a, uint32(b)+856)) = F
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = Y
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+520)) = uint8(l)
	u = 40
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + 528
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = v
	G = 23941644
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = G
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = H
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Y
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	aR = Fn24496(m, b+488, b, t, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn24171(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = Fn24171(m, b+488)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	x = aR
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l1
	Q = 23934900
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = Q
	aa = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	be = Fn24524(m, p, b+488, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = be
	goto b
}
func Fn25205(m *base.Module, l0 int32) int32 {
	a := m.M
	var aP, aQ, x, aR, n, aS, aT, ab, b, aU, h, aV, y, e, aW, f int32
	var ac, g, o, aX, ad, aY, z, aZ, A, ae, af, j, c, a0, ag, B int32
	var a1, a2, a3, d, ah, a4, a5, a6, a7, ai, aj, a8, a9, ak, ba, C int32
	var bb, bc, bd, be, D, bf, bg, bh, bi, E, bj, bk, bl, bm, al, bn int32
	var bo, bp, bq, br, bs, bt, F, am, p, bu, bv, bw, bx, by, bz, bA int32
	var G, H, bB, bC, bD, bE, bF, bG, an, ao, ap, aq, ar, bH, as, q int32
	var I, bI, at, r, J, au, bJ, bK, bL, bM, bN, bO, K, bP, bQ, bR int32
	var bS, av, aw, ax, ay, az, bT, aA, s, L, bU, aB, t, k, bV, bW int32
	var N, bX, bY, u, O, bZ, aC, b0, b1, aD, b2, P, Q, b3, R, S int32
	var b4, i, aE, b5, T, U, b6, b7, b8, v, aF, w, aG, b9, V, ca int32
	var cb, cc, cd, W, ce, cf, cg, aH, aI, ch, aJ, ci, aK, aL, aM, X int32
	var cj, l, Y, ck, cl, cm, Z, cn, co, cp, aa, cq, cr, cs, aN, ct int32
	var cu, cv, aO, cw int32
	var cx int64
	_, _ = a4, bQ
	aP = m.G0
	m.G0 = aP - 32
	aQ = m.G0
	if aQ < 0 {
		goto n
	}
	x = Fn25405(m, 84)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	n = Fn25295(m, x, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 23944664
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = aT
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	*(*uint8)(unsafe.Add(a, uint32(n)+80)) = uint8(ab)
	if ab == 0 {
		goto e
	}
	b = Fn25405(m, 1116)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = b
e:
	cw = m.G0
	m.G0 = cw + 32
	return x
n:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
o:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aV = m.G0
	y = 16
	e = aV - y
	m.G0 = e
	aW = m.G0
	f = aW - 80
	m.G0 = f
	ac = 4
	g = b + ac
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 23943548
	o = h + ac
	aX = *(*int32)(unsafe.Add(a, uint32(o)+1040))
	*(*int32)(unsafe.Add(a, uint32(g)+1040)) = aX
	base.MemoryCopy(m, b+y, h+y, int32(1028))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = 0
	ad = Fn25405(m, 24)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ad == 0 {
		goto b
	}
	z = Fn26999(m, ad, 17209, 0, f+76)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if A <= 0 {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	m.T0[bz].(func(*base.Module, int32))(m, z)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
b:
	m.G0 = f + 80
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	H = b + 1052
	Fn26369(m, H, 15812, 15813, G, e+12)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bC <= 0 {
		goto r
	}
s:
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1108)) = uint8(bD)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(h)+1110)))
	*(*uint16)(unsafe.Add(a, uint32(b)+1110)) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(h)+1112))
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = bF
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = 15796
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = -1
	an = *(*int32)(unsafe.Add(a, uint32(h)+1048))
	ao = e + 4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = ap + 1
	ar = *(*int32)(unsafe.Add(a, uint32(an)+28))
	if ar <= aq {
		goto t
	}
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	as = 12
	q = bH + ap*as + as
	I = aq
u:
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 0 <= bI {
		goto v
	}
	at = I + 1
	if at < ar {
		q = q + 12
		I = at
		goto u
	}
	r = 0
f:
	if r != 0 {
		goto w
	}
x:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = k
	bV = *(*int32)(unsafe.Add(a, uint32(h)+1104))
	if bV == k {
		goto y
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	N = Fn25405(m, bW<<2)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = N
	if N == 0 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if bY <= 0 {
		R = k
		S = N
		goto g
	}
	u = 0
	O = k
z:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+1104))
	aC = *(*int32)(unsafe.Add(a, uint32(bZ+u)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aD = m.T0[b1].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+1104))
	*(*int32)(unsafe.Add(a, uint32(P+u))) = aD
	if aD == 0 {
		goto A
	}
	Q = O + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	if Q < b3 {
		u = u + 4
		O = Q
		goto z
	}
	R = Q
	S = P
g:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b4 <= 0 {
		goto B
	}
	i = R
	aE = S
C:
	if 0 < i {
		goto D
	}
	aJ = aE
E:
	Fn25407(m, aJ)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = 0
c:
	m.G0 = e + 16
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ae == 0 {
		p = A
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af <= 0 {
		p = A
		goto d
	}
	j = 0
F:
	c = Fn25405(m, 108)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if c != 0 {
		goto G
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)+76))
	if 0 < br {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = 7
h:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn27005(m, bs, c, f+76)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+76))
	am = j + 1
	if af <= am {
		p = F
		goto d
	}
	if F <= 0 {
		j = am
		goto F
	}
	p = F
d:
	bu = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bu == 0 {
		goto b
	}
	if 0 < p {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	m.T0[bw].(func(*base.Module, int32, int32, int32))(m, g, f+4, f+76)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
G:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	B = 0
	if j < B {
		d = B
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if a1 <= j {
		d = B
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+j<<2)))
	d = a3
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 23943468
	ah = 20
	a4 = Fn26640(m, c+ah, d+ah)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 0
	cx = *(*int64)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = cx
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+100)))
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = a7
	ai = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if ai <= 0 {
		goto j
	}
	aj = Fn25405(m, ai<<2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aj
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ak = a9 << 2
	if ak == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+84))
	base.MemoryCopy(m, aj, ba, ak)
j:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C != 0 {
		goto H
	}
I:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D != 0 {
		goto J
	}
K:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E != 0 {
		goto L
	}
M:
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(al)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	bp = m.T0[bo].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bp
	goto h
H:
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bd
	goto I
J:
	bf = *(*int32)(unsafe.Add(a, uint32(D)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bh
	goto K
L:
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bl
	goto M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = 15796
	goto s
t:
	r = 0
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(ao))) = I
	r = q
	goto f
w:
	J = r
N:
	au = Fn25405(m, 64)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if au == 0 {
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bL = Fn26640(m, au, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	bO = *(*int32)(unsafe.Add(a, uint32(J)+8))
	K = Fn25405(m, 64)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if K != 0 {
		goto O
	}
P:
	Fn26378(m, bN, K, bL, e+8)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+1048))
	aw = e + 4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = ax + 1
	az = *(*int32)(unsafe.Add(a, uint32(av)+28))
	if az <= ay {
		goto Q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(av)))
	aA = 12
	s = bT + ax*aA + aA
	L = ay
R:
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 0 <= bU {
		goto S
	}
	aB = L + 1
	if aB < az {
		s = s + 12
		L = aB
		goto R
	}
	t = 0
k:
	if t != 0 {
		J = t
		goto N
	}
	goto x
O:
	bQ = Fn26640(m, K, bO)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto P
Q:
	t = 0
	goto k
S:
	*(*int32)(unsafe.Add(a, uint32(aw))) = L
	t = s
	goto k
B:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(g)+1036))
	if aK < aL {
		goto T
	}
U:
	goto c
y:
	R = k
	S = 0
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 7
	i = O
	aE = P
	goto C
D:
	if i&1 == 0 {
		v = i
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+1104))
	T = i - 1
	U = *(*int32)(unsafe.Add(a, uint32(b5+T<<2)))
	if U == 0 {
		v = T
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	m.T0[b7].(func(*base.Module, int32))(m, U)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	v = T
l:
	if i != 1 {
		goto V
	}
W:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+1104))
	aJ = ch
	goto E
V:
	aF = 2
	w = v<<(uint(aF)%32) - 4
	aG = v + aF
X:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+1104))
	V = *(*int32)(unsafe.Add(a, uint32(b9+w)))
	if V != 0 {
		goto Y
	}
Z:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+1104))
	W = *(*int32)(unsafe.Add(a, uint32(cd+w-4)))
	if W != 0 {
		goto aa
	}
ab:
	aH = 2
	aI = aG - aH
	if aH < aI {
		w = w - 8
		aG = aI
		goto X
	}
	goto W
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	m.T0[cb].(func(*base.Module, int32))(m, V)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto Z
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	m.T0[cf].(func(*base.Module, int32))(m, W)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto ab
T:
	aM = aL
	X = aK
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	l = *(*int32)(unsafe.Add(a, uint32(cj+X)))
	*(*int32)(unsafe.Add(a, uint32(l)+104)) = b
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if Y != 0 {
		goto ad
	}
ae:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Z != 0 {
		goto af
	}
ag:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aa != 0 {
		goto ah
	}
m:
	aN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(aN)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+24))
	m.T0[cu].(func(*base.Module, int32, int32))(m, aN, b)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aO = aM - 1
	if aO != 0 {
		aM = aO
		X = X + 4
		goto ac
	}
	goto U
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(Y)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+24))
	m.T0[cl].(func(*base.Module, int32, int32))(m, Y, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto ae
af:
	cn = *(*int32)(unsafe.Add(a, uint32(Z)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+24))
	m.T0[co].(func(*base.Module, int32, int32))(m, Z, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto ag
ah:
	cq = *(*int32)(unsafe.Add(a, uint32(aa)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+24))
	m.T0[cr].(func(*base.Module, int32, int32))(m, aa, b)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn25734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, ai, c, aj, ak, al, am, an, ao, s, ap, aq, E, f, ar, j int32
	var as, b, at, F, au, G, av, aw, ax, ay, az, H, aA, aB, I, aC int32
	var J, K, aD, L, k, aE, N, aF, aG, aH, aI, aJ, aK, aL, aM, O int32
	var P, aN, aO, aP, aQ, aR, aS, Q, R, aT, aU, aV, aW, S, aX, aY int32
	var aZ, a0, a1, T, a2, a3, e, g, t, a4, a5, U, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, V, be, u, W, o, X, Y, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, Z, aa, ab, v, bt, p, w int32
	var bu, ac, x, ad, bv, bw, bx, by, bz, bA, bB, ae, bC, af, d, bD int32
	var bE, bF, bG, bH, y, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, q, ag, bX, bY, bZ, b0, b1, b2, b3, b4, h, b5 int32
	var z, r, b6, b7, b8, b9, ah, ca, cb, cc, l, A, cd, ce, n int32
	var B, cf, C, D, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv int64
	_, _, _, _, _, _ = al, bz, bP, bS, bZ, b2
	i = 0
	ai = m.G0
	c = ai - 544
	m.G0 = c
	aj = *(*int32)(unsafe.Add(a, uint32(l6)))
	if i < aj {
		n = i
		goto b
	}
	B = base.I64_extend_i32_s(l2)
	Fn26919(m, l1, B)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn26914(m, l1, 4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	cf = Fn26918(m, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if base.I64_extend_i32_s(l3) <= cf {
		n = i
		goto b
	}
	Fn26919(m, l1, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = s
	C = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	Fn26919(m, l1, B)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aq {
		l = i
		goto f
	}
	E = l0 + 460
	f = i
p:
	cg = Fn26918(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = base.I32_wrap_i64(cg)
	if l3 <= j {
		l = f
		goto f
	}
	as = base.I32_rem_u_s(f, int32(3))
	b = c + as*180
	at = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	F = Fn25731(m, b, l1, at, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if F == 1 {
		goto q
	}
	if F < 2 {
		goto r
	}
	I = f + 1
	ch = Fn26918(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if l3 <= base.I32_wrap_i64(ch) {
		goto d
	}
	J = 20
	K = 3
	aD = base.I32_rem_u_s(I, K)
	L = 180
	k = c + aD*L
	aE = base.I32_rem_u_s(f+2, K)
	N = c + aE*L
s:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	aG = Fn25731(m, k, l1, aF, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG <= 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	ci = Fn26918(m, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if l3 <= base.I32_wrap_i64(ci) {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	aL = Fn25731(m, N, l1, aK, l3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto t
	}
u:
	O = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if O <= 0 {
		goto g
	}
	P = O - 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	aN = *(*int32)(unsafe.Add(a, uint32(k+J+P<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn26919(m, l1, base.I64_extend_i32_s(aN+aO))
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	aR = Fn25731(m, N, l1, aQ, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto u
	}
t:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW
d:
	S = b + 20
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(S+aX<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn26919(m, l1, base.I64_extend_i32_s(aY+aZ))
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = a1 << 2
	a2 = *(*int32)(unsafe.Add(a, uint32(S+T)))
	a3 = *(*int32)(unsafe.Add(a, uint32(T+b+100)))
	e = a2
	g = I
	t = a3
h:
	cj = Fn26918(m, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 2 < t {
		goto e
	}
	if l3 <= base.I32_wrap_i64(cj) {
		goto e
	}
	a5 = base.I32_rem_u_s(g, int32(3))
	U = c + a5*180
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	a7 = Fn25731(m, U, l1, a6, l3)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 < a7 {
		goto i
	}
	if e != 0 {
		goto v
	}
w:
	ck = Fn26918(m, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn26915(m, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = base.I32_rem_u_s(g+1, int32(3))
	V = e + j
	cl = Fn26918(m, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	u = base.I32_wrap_i64(cl) - base.I32_wrap_i64(ck)
	W = l3 - (V + u)
	if W <= 0 {
		v = u
		goto j
	}
	o = u
	X = bb
	Y = W
x:
	bf = Fn26921(m, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn26551(m, l0+156, X)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto k
	}
	bj = Fn26551(m, l0+308, bf)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	bm = Fn25731(m, c+bd*180, l1, bl, l3)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn26919(m, l1, base.I64_extend_i32_s(o+V))
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if 0 < bm {
		v = o
		goto j
	}
k:
	cm = Fn26918(m, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn26915(m, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cn = Fn26918(m, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Z = base.I32_wrap_i64(cn) - base.I32_wrap_i64(cm)
	aa = Z + o
	ab = Y - Z
	if 0 < ab {
		o = aa
		X = bq
		Y = ab
		goto x
	}
	v = aa
j:
	p = g + base.B2i32(e <= 0)
	w = v + e
y:
	co = Fn26918(m, l1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	ac = base.I32_wrap_i64(co)
	if l3 <= ac {
		d = w
		goto l
	}
	x = w
	ad = ac
z:
	bv = Fn26921(m, l1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn26551(m, l0+612, bv)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		d = x
		goto l
	}
	bz = Fn26915(m, l1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	cp = Fn26918(m, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ae = base.I32_wrap_i64(cp) + (x - ad)
	cq = Fn26918(m, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	af = base.I32_wrap_i64(cq)
	if af < l3 {
		x = ae
		ad = af
		goto z
	}
	d = ae
l:
	cr = Fn26918(m, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if l3 <= base.I32_wrap_i64(cr) {
		h = d
		goto c
	}
	if d <= 0 {
		h = d
		goto c
	}
	bE = base.I32_rem_u_s(p, int32(3))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	bG = Fn25731(m, c+bE*180, l1, bF, l3)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if 0 < bG {
		goto m
	}
	y = Fn26921(m, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = Fn26551(m, E, y)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto m
	}
	if y == 3631 {
		goto A
	}
	q = d
	ag = y
B:
	if ag != 3654 {
		h = q
		goto c
	}
	bX = Fn26916(m, l1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn26915(m, l1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bX == 3654 {
		h = q
		goto c
	}
	cu = Fn26918(m, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn26915(m, l1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	cv = Fn26918(m, l1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	h = base.I32_wrap_i64(cv) + (q - base.I32_wrap_i64(cu))
c:
	if h <= 0 {
		goto n
	}
	z = h
o:
	r = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if -1 <= r {
		goto C
	}
D:
	b7 = Fn27028(m, l4, r+1, l6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		goto n
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ah = b9
E:
	ca = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(ca+ah<<2))) = z + j
	cb = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cb + 1
n:
	cc = *(*int32)(unsafe.Add(a, uint32(l6)))
	if cc <= 0 {
		f = p
		goto p
	}
	l = p
f:
	A = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if 0 < A {
		goto F
	}
	if 0 < l3 {
		n = l
		goto b
	}
G:
	n = l - 1
b:
	m.G0 = c + 544
	return n
a:
	return 0
q:
	G = b + 20
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(G+av<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn26919(m, l1, base.I64_extend_i32_s(aw+ax))
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = az << 2
	aA = *(*int32)(unsafe.Add(a, uint32(G+H)))
	aB = *(*int32)(unsafe.Add(a, uint32(H+b+100)))
	e = aA
	g = f + 1
	t = aB
	goto h
r:
	e = 0
	g = f
	t = 0
	goto h
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Q <= 0 {
		goto d
	}
	R = Q - 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	aT = *(*int32)(unsafe.Add(a, uint32(b+J+R<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn26919(m, l1, base.I64_extend_i32_s(aT+aU))
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto s
e:
	p = g
	w = e
	goto y
i:
	Fn26919(m, l1, base.I64_extend_i32_s(e+j))
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto e
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if 2 < a9 {
		goto i
	}
	goto w
m:
	Fn26919(m, l1, base.I64_extend_i32_s(d+j))
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	z = d
	goto o
A:
	bL = Fn26916(m, l1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = Fn26551(m, E, bL)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = Fn26915(m, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bN != 0 {
		z = d
		goto o
	}
	cs = Fn26918(m, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn26915(m, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ct = Fn26918(m, l1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn26921(m, l1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	q = base.I32_wrap_i64(ct) + (d - base.I32_wrap_i64(cs))
	ag = bV
	goto B
C:
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if r < b6 {
		ah = r
		goto E
	}
	goto D
F:
	cd = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+A<<2-4)))
	if ce < l3 {
		n = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = A - 1
	goto G
}
func Fn26258(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, k, aV, aW, cH, N, cI, ag, aX, cJ, ah, aY, aZ, a0, a1, a2 int32
	var a3, ai, q, O, r, x, i, y, aj, z, s, a4, ak, a5, A, B int32
	var C, D, E, j, a6, a7, al, a8, P, a9, ba, bb, bc, bd, Q, R int32
	var F, S, T, U, cK, V, cL, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, am, c, b, f, n, o, g, h, an, t, u, v, G, W, bo int32
	var X, ao, l, Y, ap, bp, bq, br, bs, bt, bu, bv, d, p, cM, bw int32
	var bx, by, bz, bA, bB, bC, aq, bD, bE, ar, bF, bG, Z, bH, bI, cN int32
	var bJ, bK, bL, bM, bN, as, cO, bO, at, bP, bQ, au, cP, bR, cQ, av int32
	var cR, bS, aw, bT, bU, ax, cS, bV, bW, ay, cT, bX, cU, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, az, cV, b7, b8, aA, b9, aB, ca, cb, aa int32
	var cW, cc, cd, ce, cf, cg, ch, ci, cj, aC, cX, ck, cl, aD, cm, aE int32
	var cn, co, ab, cY, cp, cq, cr, aF, cs, aG, ac, cZ, ct, c0, cu, e int32
	var cv, H, aH, aI, c1, ad, ae, cw, c2, cx, aJ, cy, aK, c3, aL, c4 int32
	var cz, aM, c5, aN, aO, c6, aP, aQ, cA, cB, cC, cD, cE, cF, cG, aR int32
	var aS, aT, aU, I, J, w, K, L int32
	af = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if aV != 0 {
		goto r
	}
	aW = 64
s:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+56))
	aX = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = cJ - ah
	if aX < aY {
		goto t
	}
	aZ = aX
u:
	if aZ == 0 {
		goto v
	}
	if ag != 0 {
		goto w
	}
	a0 = 0
x:
	a1 = af
	a2 = a0
	a3 = 1
y:
	ai = a3
	q = cH
	O = ah
	r = ag
	x = a1
	i = cI
	y = aY
	aj = a2
	z = af
	s = aW
e:
	if ai == 0 {
		goto z
	}
	if uint32(i) < uint32(N) {
		goto A
	}
	I = q
	J = O
	w = 0 - r
	K = i
	L = s
b:
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = 0 - w&(w>>31)
	return
r:
	aW = aV
	goto s
t:
	aZ = ag
	goto u
v:
	a1 = ah
	a2 = af
	a3 = 0
	goto y
w:
	a0 = -1
	goto x
f:
	am = bg
	c = bh
	b = O
	f = bi
	n = bj
	o = bk
	g = bl
	h = aj
	an = bm
	t = bn
g:
	if am == 0 {
		goto B
	}
	d = f - t
	if uint32(f-55204) <= 4294924443 {
		p = f&-128 | 64
		goto c
	}
	if uint32(f) < 12448 {
		p = 12400
		goto c
	}
	if uint32(f-19968) < 20902 {
		p = 30481
		goto c
	}
	if 44031 < uint32(f) {
		p = 49617
		goto c
	}
	p = f&65408 | 64
c:
	if uint32(d - -64) <= 127 {
		goto C
	}
	if 21025 < uint32(d+10513) {
		goto h
	}
	if uint32(g) < 2 {
		goto h
	}
	if 0 <= d {
		goto D
	}
	aq = 243
	bD = -64 - d
	bE = base.I32_div_u_s(bD, aq)
	ar = bD - bE*aq
	if ar != 0 {
		goto E
	}
	bF = 0
F:
	bG = bF - bE + 80
	if ar == 0 {
		goto G
	}
	Z = aq - ar
	bH = bG
H:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bH)
	if Z < 20 {
		bI = Z
		goto i
	}
	bJ = Z + 13
I:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	bK = 2
	aR = c + 8
	aS = b
	aT = b + bK
	aU = g - bK
j:
	am = 0
	c = aR
	b = aS
	n = aT
	g = aU
	t = p
	goto g
z:
	a4 = (N - i) >> 1
	if y < a4 {
		goto J
	}
	ak = a4
K:
	if ak <= 0 {
		Q = q
		R = r
		F = x
		S = i
		T = z
		U = s
		goto d
	}
	a5 = ak + 1
	A = q
	B = x
	C = i
	D = z
	E = s
L:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if 12287 < uint32(j) {
		Q = A
		R = j
		F = B
		S = C
		T = D
		U = E
		goto d
	}
	if uint32(j) <= 32 {
		goto M
	}
	a7 = j - E
	if 127 < uint32(a7 - -64) {
		Q = A
		R = j
		F = B
		S = C
		T = D
		U = E
		goto d
	}
	al = j&16256 | 64
	a8 = a7 - 112
N:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(A))) = D
	P = 1
	a9 = B + P
	ba = A + 4
	bb = D + P
	bc = C + 2
	bd = a5 - P
	if P < bd {
		a5 = bd
		A = ba
		B = a9
		C = bc
		D = bb
		E = al
		goto L
	}
	Q = ba
	R = j
	F = a9
	S = bc
	T = bb
	U = al
d:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bg = 0
	bh = Q
	bi = R
	bj = F
	bk = S
	bl = cK - F
	bm = T
	bn = U
	goto f
J:
	ak = y
	goto K
M:
	if j != 32 {
		goto O
	}
	a6 = E
P:
	al = a6
	a8 = j
	goto N
O:
	a6 = 64
	goto P
A:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	cL = base.B2i32(V&64512 == 56320)
	if V&64512 == 56320 {
		goto Q
	}
	be = r
R:
	if V&64512 == 56320 {
		goto S
	}
	bf = 0
T:
	bg = 1
	bh = q
	bi = be
	bj = x
	bk = i + bf
	bl = y
	bm = cL + z
	bn = s
	goto f
Q:
	be = V + r<<10 - 56613888
	goto R
S:
	bf = 2
	goto T
U:
	am = 1
	c = v
	b = ao
	f = l
	o = bt
	g = bu
	h = X
	an = bv
	t = W
	goto g
V:
	ai = 0
	q = by
	O = b
	r = f
	x = bz
	i = o
	y = bx
	aj = h
	z = an
	s = p
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	I = cC
	J = cG
	w = cD
	K = cE
	L = cF
	goto b
W:
	cC = bp
	cD = l
	cE = ap
	cF = Y
	cG = br + n
	goto k
B:
	if uint32(N) <= uint32(o) {
		goto X
	}
	if g <= 0 {
		cC = c
		cD = f
		cE = o
		cF = t
		cG = n
		goto k
	}
	u = 0
	v = c
	G = o
	W = t
	bo = 1
Y:
	X = u + an
	ao = u + n
	l = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if 32 < uint32(l) {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	if l != 32 {
		goto aa
	}
	Y = W
ab:
	ap = G + 2
	if uint32(ap) < uint32(N) {
		goto ac
	}
	I = v + 4
	J = u + n + 1
	w = l
	K = G + 2
	L = Y
	goto b
X:
	I = c
	J = n
	w = f
	K = o
	L = t
	goto b
Z:
	bt = G + 2
	bu = g - u
	bv = X + 1
	if l&64512 != 55296 {
		goto U
	}
	ai = 1
	q = v
	O = ao
	r = l
	x = n
	i = bt
	y = bu
	aj = X
	z = bv
	s = W
	goto e
aa:
	Y = 64
	goto ab
ac:
	bp = v + 4
	bq = 1
	br = u + bq
	bs = bo - bq
	if g+bs < 2 {
		goto W
	}
	u = br
	v = bp
	G = ap
	W = Y
	bo = bs
	goto Y
C:
	cM = d - 112
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	bw = 1
	bx = g - bw
	by = c + 4
	bz = b + bw
	if f < 12288 {
		goto V
	}
	aR = by
	aS = b
	aT = bz
	aU = bx
	goto j
h:
	if -64 <= d {
		goto ad
	}
	if 4294956783 <= uint32(d) {
		goto ae
	}
	if 4294779636 <= uint32(d) {
		goto af
	}
	cl = -187660 - d
	aD = 243
	cm = base.I32_div_u_s(cl, aD)
	aE = cl - cm*aD
	cn = 0
	co = cm + base.B2i32(aE != cn)
	if aE != 0 {
		goto ag
	}
	ab = cn
ah:
	if 20 <= uint32(ab) {
		goto ai
	}
	cY = int32(*(*int8)(unsafe.Add(a, uint32(ab)+uint32(_consts[132]))))
	cp = cY
aj:
	cq = 243
	cr = base.I32_div_u_s(co, cq)
	aF = co - cr*cq
	if aF != 0 {
		goto ak
	}
	cs = 0
al:
	aG = cs - cr
	if aF != 0 {
		goto am
	}
	ac = 0
an:
	if 20 <= uint32(ac) {
		goto ao
	}
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(ac)+uint32(_consts[132]))))
	ct = cZ
ap:
	if -223 <= aG {
		goto aq
	}
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(aG)+uint32(_consts[133]))))
	cu = c0
ar:
	e = cp | ct<<8 | cu<<16 | 553648128
a:
	cv = e >> 24
	if 67108864 <= uint32(e) {
		goto as
	}
	H = cv
at:
	if H <= g {
		goto au
	}
	cy = k + 76
	aK = H - g
	switch aK - 1 {
	case 0:
		cz = cy
		goto l
	case 1:
		aL = cy
		goto m
	case 2:
		goto av
	default:
	}
aw:
	*(*uint8)(unsafe.Add(a, uint32(k)+63)) = uint8(aK)
	aM = e >> (uint(aK<<3) % 32)
	switch g - 1 {
	case 0:
		aP = c
		aQ = b
		goto n
	case 1:
		aN = c
		aO = b
		goto o
	case 2:
		goto ax
	default:
		cA = c
		cB = b
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	I = cA
	J = cB
	w = f
	K = o
	L = p
	goto b
i:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[132]))))
	bJ = cN
	goto I
G:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bG)
	bI = 0
	goto i
D:
	bA = d + -64
	bB = 243
	bC = base.I32_div_s(base.I32_extend16_s(bA), bB)
	Z = base.I32_extend16_s(bA - bC*bB)
	bH = (bC + 208) & 65535
	goto H
E:
	bF = -1
	goto F
ad:
	if d <= 10512 {
		goto az
	}
	if uint32(d) <= 187659 {
		goto aA
	}
	aw = d - 187660
	bT = 243
	bU = base.I32_div_u_s(aw, bT)
	ax = aw - bU*bT
	if 20 <= uint32(ax) {
		goto aB
	}
	cS = int32(*(*int8)(unsafe.Add(a, uint32(ax)+uint32(_consts[132]))))
	bV = cS
aC:
	bW = base.I32_div_u_s(aw, int32(59049))
	ay = base.I32_rem_u_s(bU, int32(243))
	if 20 <= uint32(ay) {
		goto aD
	}
	cT = int32(*(*int8)(unsafe.Add(a, uint32(ay)+uint32(_consts[132]))))
	bX = cT
aE:
	if 1368640 <= uint32(d) {
		goto aF
	}
	cU = int32(*(*int8)(unsafe.Add(a, uint32(bW)+uint32(_consts[132]))))
	bY = cU
aG:
	e = bV | bX<<8 | bY<<16 | -33554432
	goto a
az:
	bL = d + -64
	bM = 243
	bN = base.I32_div_s(base.I32_extend16_s(bL), bM)
	as = base.I32_extend16_s(bL - bN*bM)
	if 20 <= as {
		goto aH
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(as)+uint32(_consts[132]))))
	bO = cO
aI:
	e = bO | (bN&65535<<8 + 53248) | 33554432
	goto a
aH:
	bO = as + 13
	goto aI
aA:
	at = d - 10513
	bP = 243
	bQ = base.I32_div_u_s(at, bP)
	au = at - bQ*bP
	if 20 <= uint32(au) {
		goto aJ
	}
	cP = int32(*(*int8)(unsafe.Add(a, uint32(au)+uint32(_consts[132]))))
	bR = cP
aK:
	cQ = base.I32_div_u_s(at, int32(59049))
	av = base.I32_rem_u_s(bQ&65535, int32(243))
	if 20 <= uint32(av) {
		goto aL
	}
	cR = int32(*(*int8)(unsafe.Add(a, uint32(av)+uint32(_consts[132]))))
	bS = cR
aM:
	e = bR | (cQ<<16 + 16449536) | bS<<8 | 50331648
	goto a
aJ:
	bR = au + 13
	goto aK
aL:
	bS = av + 13
	goto aM
aB:
	bV = ax + 13
	goto aC
aD:
	bX = ay + 13
	goto aE
aF:
	bY = bW + 13
	goto aG
ae:
	bZ = -64 - d
	b0 = 65535
	b1 = 243
	b2 = base.I32_div_u_s(bZ&b0, b1)
	b3 = bZ - b2*b1
	b4 = b3 & b0
	if b4 != 0 {
		goto aN
	}
	b5 = 0
aO:
	if b4 != 0 {
		goto aP
	}
	b6 = 0
aQ:
	az = b6 & 65535
	if 20 <= uint32(az) {
		goto aR
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(az)+uint32(_consts[132]))))
	b7 = cV
aS:
	e = b7 | ((b5-b2)<<8 + 20480) | 33554432
	goto a
aN:
	b5 = -1
	goto aO
aP:
	b6 = 243 - b3
	goto aQ
aR:
	b7 = az + 13
	goto aS
af:
	b8 = -10513 - d
	aA = 243
	b9 = base.I32_div_u_s(b8, aA)
	aB = b8 - b9*aA
	ca = 0
	cb = b9 + base.B2i32(aB != ca)
	if aB != 0 {
		goto aT
	}
	aa = ca
aU:
	if 20 <= uint32(aa) {
		goto aV
	}
	cW = int32(*(*int8)(unsafe.Add(a, uint32(aa)+uint32(_consts[132]))))
	cc = cW
aW:
	cd = 65535
	ce = 243
	cf = base.I32_div_u_s(cb&cd, ce)
	cg = cb - cf*ce
	ch = cg & cd
	if ch != 0 {
		goto aX
	}
	ci = 0
aY:
	if ch != 0 {
		goto aZ
	}
	cj = 0
a0:
	aC = cj & 65535
	if 20 <= uint32(aC) {
		goto a1
	}
	cX = int32(*(*int8)(unsafe.Add(a, uint32(aC)+uint32(_consts[132]))))
	ck = cX
a2:
	e = cc | ((ci-cf)<<16 + 2424832) | ck<<8 | 50331648
	goto a
aT:
	aa = aA - aB
	goto aU
aV:
	cc = aa + 13
	goto aW
aX:
	ci = -1
	goto aY
aZ:
	cj = 243 - cg
	goto a0
a1:
	ck = aC + 13
	goto a2
ag:
	ab = aD - aE
	goto ah
ai:
	cp = ab + 13
	goto aj
ak:
	cs = -1
	goto al
am:
	ac = 243 - aF
	goto an
ao:
	ct = ac + 13
	goto ap
aq:
	cu = aG + 256
	goto ar
as:
	H = 4
	goto at
au:
	switch H - 2 {
	case 0:
		ad = c
		ae = b
		goto p
	case 1:
		aH = c
		aI = b
		goto q
	case 2:
		goto a3
	default:
		cx = c
		aJ = b
	}
a4:
	aR = cx
	aS = aJ
	aT = aJ
	aU = g - H
	goto j
p:
	cw = 8
	c2 = int32(uint32(e) >> (uint(cw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(ad))) = h
	*(*uint8)(unsafe.Add(a, uint32(ae)+1)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = h
	cx = ad + cw
	aJ = ae + 2
	goto a4
q:
	c1 = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(c1)
	*(*int32)(unsafe.Add(a, uint32(aH))) = h
	ad = aH + 4
	ae = aI + 1
	goto p
a3:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aH = c + 4
	aI = b + 1
	goto q
l:
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(e)
	goto aw
m:
	c4 = int32(uint32(e) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(c4)
	cz = aL + 1
	goto l
av:
	c3 = int32(uint32(e) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(k)+76)) = uint8(c3)
	aL = k + 77
	goto m
n:
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(aP))) = h
	cA = aP + 4
	cB = aQ + 1
	goto ay
o:
	c6 = int32(uint32(aM) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(c6)
	*(*int32)(unsafe.Add(a, uint32(aN))) = h
	aP = aN + 4
	aQ = aO + 1
	goto n
ax:
	c5 = int32(uint32(aM) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aN = c + 4
	aO = b + 1
	goto o
}
func Fn26263(m *base.Module, l0 int32, l1 int32) {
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
	aB = Fn26182(m, aA, b, W, X)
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
func Fn26978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ag, t, D, d, ah, n, j, E, ai, aj, o, F, G, H, I, u int32
	var J, K, L, p, f, N, O, v, P, q, ak, al, Q, R, w, r int32
	var e, g, am, an, S, ao, ap, T, s, aq, U, i, V, x, y, k int32
	var ar, as, at, b, au, av, W, aw, X, Y, z, ax, Z, ay, A, az int32
	var aA, c, l, B, aa, ab, ac, aB, aC, ad, ae, C, af, h int32
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ag {
		goto c
	}
	t = 1
	if l2 < l1 {
		h = t
		goto a
	}
	if 1114111 < uint32(l1) {
		h = t
		goto a
	}
	if 1114111 < uint32(l2) {
		h = t
		goto a
	}
	D = 30
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d == 0 {
		h = D
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[134]))))
	if ah != 0 {
		h = D
		goto a
	}
	n = l2 + 1
	j = l1 & 31
	if j != 0 {
		goto j
	}
	q = l1
k:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	if ak == l3 {
		goto l
	}
	Q = -1
m:
	R = n & 4194272
	if q < R {
		goto n
	}
	aa = q
o:
	ab = n & 31
	if ab == 0 {
		goto c
	}
	ac = Fn26976(m, d, aa, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	if ac < 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	ad = 2
	ae = aC + ac<<(uint(ad)%32)
	C = ae
p:
	*(*int32)(unsafe.Add(a, uint32(C))) = l3
	af = C + 4
	if uint32(af) < uint32(ae+ab<<(uint(ad)%32)) {
		C = af
		goto p
	}
c:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	return
e:
	h = 7
	goto a
j:
	E = Fn26976(m, d, l1, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	if E < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	o = aj + E<<2
	F = (l1 + 31) & 4194272
	if uint32(F) <= uint32(n) {
		goto q
	}
	N = 2
	O = n & 31
	if uint32(O) <= uint32(j) {
		goto c
	}
	v = o + j<<(uint(N)%32)
r:
	*(*int32)(unsafe.Add(a, uint32(v))) = l3
	P = v + 4
	if uint32(P) < uint32(o+O<<(uint(N)%32)) {
		v = P
		goto r
	}
	goto c
d:
	return
g:
	q = F
	goto k
q:
	G = j << 2
	H = (0 - l1) & 7
	if H != 0 {
		goto s
	}
	L = G
t:
	if uint32(j^31) < 7 {
		goto g
	}
	p = L
u:
	f = p + o
	*(*int32)(unsafe.Add(a, uint32(f))) = l3
	*(*int32)(unsafe.Add(a, uint32(f+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(f+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(f+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(f+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l3
	*(*int32)(unsafe.Add(a, uint32(f+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(f+4))) = l3
	if uint32(p) < 96 {
		p = p + 32
		goto u
	}
	goto g
s:
	I = H
	u = G
v:
	*(*int32)(unsafe.Add(a, uint32(u+o))) = l3
	J = u + 4
	K = I - 1
	if K != 0 {
		I = K
		u = J
		goto v
	}
	L = J
	goto t
l:
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	Q = al
	goto m
n:
	w = d + 144172
	r = d + 2176
	e = q
	g = Q
w:
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	if am == l3 {
		goto x
	}
y:
	if e&-1024 == 55296 {
		x = 2048
		goto f
	}
	T = d + int32(uint32(e)>>9)&8388604
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	if s == aq {
		goto z
	}
	if 0 <= s {
		x = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	return
A:
	aa = B
	goto o
b:
	B = e + 32
	if B < R {
		e = B
		g = l
		goto w
	}
	goto A
x:
	if e&2096128 == 55296 {
		goto B
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(e)>>9)&8388604)))
	S = an + int32(uint32(e)>>5)&63
C:
	ao = *(*int32)(unsafe.Add(a, uint32(r+S<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	if ao == ap {
		l = g
		goto b
	}
	goto y
B:
	S = int32(uint32(e)>>5) + 320
	goto C
f:
	y = r + x<<2 + int32(uint32(e)>>3)&252
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	if k == ar {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(w+k>>5<<2)))
	if as != 1 {
		goto h
	}
	if 2175 < k {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	b = at + k<<2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	l = g
	goto b
z:
	U = 5
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	if 35424 < i {
		h = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139]))) = i - -64
	V = 2
	base.MemoryCopy(m, r+i<<(uint(V)%32), r+s<<(uint(V)%32), int32(256))
	if i < 0 {
		h = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = i
	x = i
	goto f
i:
	if 0 <= g {
		goto D
	}
	A = Fn26976(m, d, e, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	if A < 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	c = aA + A<<2
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	l = A
	goto b
h:
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	av = *(*int32)(unsafe.Add(a, uint32(au+k<<2)))
	if av == l3 {
		l = g
		goto b
	}
	goto i
D:
	W = w + int32(uint32(g)>>3)&536870908
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + X
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	z = w + Y>>5<<2
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	Z = ax - X
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	if Z == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	l = g
	goto b
E:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(z))) = 0 - ay
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140]))) = Y
	goto F
}
func Fn27936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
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
	aX = Fn27935(m, l0)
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
	a5 = Fn27935(m, l0)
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
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[141]))))
	if uint32(b) <= uint32(al) {
		goto t
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(b*23)>>5)&7)+uint32(_consts[142]))))
	an = al
	ao = ae
u:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if V != bs {
		goto v
	}
	bu = Fn27935(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	u = bu
w:
	ap = ao << (uint(am) % 32)
	aq = int32(int64(an) | int64(ap))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[141]))))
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
	bz = Fn27935(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	w = bz
z:
	B = aH<<(uint(aF)%64) | base.I64_extend_i32_u(ar)&255
	as = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[141]))))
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
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))))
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
	bN = Fn27935(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ay = bN
C:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[141]))))
	if uint32(bP) < uint32(c) {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 68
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
	*(*int32)(unsafe.Add(a, _consts[58])) = 68
	f = l3 - 1
c:
	m.G0 = l + 16
	return f
e:
	*(*int32)(unsafe.Add(a, _consts[58])) = 28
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
	a1 = Fn27935(m, l0)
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
	bq = Fn27935(m, l0)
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
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[141]))))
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
	*(*int32)(unsafe.Add(a, _consts[58])) = 28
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
	a9 = Fn27935(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	J = a9
V:
	af = 16
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[141]))))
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
	bm = Fn27935(m, l0)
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
	bD = Fn27935(m, l0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	x = bD
ae:
	Y = au + b*at
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[141]))))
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
	bI = Fn27935(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	p = bI
ah:
	i = aJ + aK
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[141]))))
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
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[141]))))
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
	*(*int32)(unsafe.Add(a, _consts[58])) = 68
	f = l3
	goto c
}
