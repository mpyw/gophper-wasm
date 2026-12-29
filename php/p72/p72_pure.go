//go:build !arm64 && !amd64

package p72

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p71"
	"math"
	"unsafe"
)

func Fn651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	ai = Fn11261(m)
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
	Fn11806(m, x)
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
	as = Fn652(m, ar, l0)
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
	bc = Fn9646(m, D, ai)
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
	Fn9538(m, 4, 8470403, 0)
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
	T = Fn9493(m, d, 4, 0)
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
	bm = Fn11261(m)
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
	bu = Fn629(m, bs, k, o, r, E, e, bt)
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
	bU = Fn654(m, bS, k, l, s, d, i, bT, l5)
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
	cT = Fn11309(m, cS, b)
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
	Fn9443(m, c)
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
	cX = Fn11300(m, cW, 9086734, 4, b)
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
	au = Fn626(m, bi, bj)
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
	Fn11323(m, cF)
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
	Fn8929(m, ax, 8, 8536016, ax)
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
	cw = Fn629(m, cu, k, o, aT, 1073741824, e, cv)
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
	N = Fn629(m, cp, k, o, v, -1073741816, e, cq)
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
	Fn8929(m, aB, 2, 8924195, aB)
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
	Fn9443(m, c)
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
	Fn11322(m, bA)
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
	Fn11322(m, g)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto ar
as:
	Fn627(m, e)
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
	cl = Fn11309(m, ck, b)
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
	b5 = Fn11309(m, b4, b)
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
	Fn11805(m, b+16)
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
	aF = Fn11264(m, i+base.B2i32(aE != 0))
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	bN = Fn654(m, aF, k, l, s, d, i, aE, l5)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == -1 {
		goto aJ
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = Fn11309(m, bP, b+16)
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
	Fn653(m, bH, k, bI, bJ, 0, y)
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
	z = Fn9493(m, u, 1, 24)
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
	A = Fn28022(m, ab)
	a = m.M
	B = Fn9490(m, A&-8+24)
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
	cc = Fn11307(m, ac, W, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	L = ac
	goto ay
aP:
	b8 = Fn11261(m)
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
	Fn653(m, ce, aO, aP, aP, aO, y)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto q
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	cg = *(*int32)(unsafe.Add(a, uint32(C)))
	ch = Fn11309(m, cg, b)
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
	Fn627(m, e)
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
	Fn9443(m, c)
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
	Fn11322(m, cB)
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
	Fn11322(m, n)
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
	Fn627(m, e)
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
	cP = Fn11309(m, cO, b)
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
	cL = Fn11293(m, cK, a0, b)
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
func Fn999(m *base.Module, l0 int32, l1 int32) {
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
	if base.I32_wrap_i64(aK) == 25639048 {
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
	if base.I32_wrap_i64(aL) == 25639048 {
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
	if base.I32_wrap_i64(aM) == 25639048 {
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
	by = Fn21927(m, bx, 10010, b+160)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l0
	bB = Fn21927(m, bA, 10001, b+144)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0
	bE = Fn21927(m, bD, 10009, b+128)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	bH = Fn21927(m, bG, 10029, b+112)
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
	if base.I32_wrap_i64(aN) == 25639048 {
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
	bP = Fn21927(m, bO, 10168, b+96)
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
	if base.I32_wrap_i64(aO) == 25639048 {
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
	bX = Fn21927(m, bW, 10057, b+80)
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
	if base.I32_wrap_i64(aP) == 25639048 {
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
	b5 = Fn21927(m, b4, 10057, b - -64)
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
	if base.I32_wrap_i64(aQ) == 25639048 {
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
	cd = Fn21927(m, cc, 10202, b+48)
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
	if base.I32_wrap_i64(aR) == 25639048 {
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
	cl = Fn21927(m, ck, 10095, b+32)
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
	if base.I32_wrap_i64(aS) == 25639048 {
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
	ct = Fn21927(m, cs, 10313, b+16)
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
	if base.I32_wrap_i64(aT) == 25639048 {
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
	cB = Fn21927(m, cA, 10317, b)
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
	Fn9443(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	Fn9443(m, cI)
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
	ai = Fn9474(m)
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
	ak = Fn9474(m)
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
	am = Fn9474(m)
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
	ap = Fn9474(m)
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
	as = Fn9474(m)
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
	av = Fn9474(m)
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
	ay = Fn9474(m)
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
	aB = Fn9474(m)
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
	aE = Fn9474(m)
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
	aH = Fn9474(m)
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
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	d5 = 20866056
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
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 9907408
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
	O = 20866056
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
	O = 20866032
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
	O = 20866008
	a2 = q
	a3 = g
	goto o
S:
	ce = Fn2948(m, q, 12, 8)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto g
	}
	if ce != 0 {
		goto ad
	}
	ei = Fn2948(m, q+16, 12, 8)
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
	A = Fn28008(m, a5, 60, b-a5)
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
	cm = Fn28008(m, aH, 62, b-aH)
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
	fd = 20866448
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
	a1 = dP + 20866464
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
	Fn3320(m, f)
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
	a8 = 8995615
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
	cp = Fn28008(m, aI, 62, b-aI)
	a = m.M
	if cp != 0 {
		goto ay
	}
	cq = b
az:
	i = cq
	goto a
aj:
	cn = Fn28008(m, j, 62, b-j)
	a = m.M
	if cn != 0 {
		goto aA
	}
	co = b
aB:
	i = co
	goto a
x:
	ck = Fn28008(m, j, 62, b-j)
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
	bo = Fn2951(m, e)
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
	by = 8460466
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
	bN = 8480112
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
	bp = 8426702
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
	bt = 8809573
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
	bC = 8480112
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
	bL = Fn2951(m, aG)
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
	bG = 8480112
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
	bR = Fn2951(m, aG)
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
	Fn3320(m, f)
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
	fj = Fn3006(m, dR, F, ay)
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
func Fn1970(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var eS, l, at, eT, au, eU, av, o, eV, eW, aw, eX, b5, eY, bj, bk int32
	var b6, b7, b8, ax, b9, ay, ca, eZ, bl, e0, e1, e2, bm, e3, e4, e5 int32
	var e6, cb, e7, bn, e8, e9, fa, bo, fb, fc, fd, fe, cc, ff, fg, b int32
	var bp, c, fh, fi, fj, ac, p, g, fk, fl, cd, ce, s, t, az, fm int32
	var fn, fo, fp, fq, fr, cf, fs, ft, fu, fv, fw, ad, I, fx, J, cg int32
	var ch, ci, cj, ck, cl, aA, fy, aB, fz, cm, fA, fB, cn, fC, fD, co int32
	var fE, fF, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var cD, aC, aD, K, L, aE, fG, fH, fI, fJ, fK, fL, cE, fM, fN, fO int32
	var fP, fQ, ae, N, fR, O, cF, cG, cH, cI, cJ, cK, aF, fS, aG, fT int32
	var cL, fU, fV, cM, fW, fX, cN, fY, fZ, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, u, af, bq, br, v, c1, P, aH, f0, f1 int32
	var f2, f3, f4, f5, c2, f6, f7, f8, f9, ga, ag, Q, gb, R, c3, c4 int32
	var c5, c6, c7, c8, aI, gc, aJ, gd, c9, ge, gf, da, gg, gh, db, gi int32
	var gj, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, bs int32
	var bt, S, T, aK, gk, gl, gm, gn, gp, gq, dq, gr, gs, gt, gu, gv int32
	var ah, U, gw, V, dr, ds, dt, du, dv, dw, aL, gx, aM, gy, dx, gz int32
	var gA, dy, gB, gC, dz, gD, gE, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, aN, bu, dN, bv, bw, gF, gG, gH, gI, gJ, w, gK int32
	var bx, aO, by, gL, q, h, x, gM, dO, y, bz, bA, aP, bB, gN, gO int32
	var dP, gP, dQ, gQ, dR, gR, dS, dT, dU, dV, dW, dX, bC, dY, dZ, bD int32
	var bE, aQ, gS, d0, z, bF, bG, aR, bH, gT, gU, d1, gV, d2, gW, d3 int32
	var gX, d4, d5, d6, d7, d8, d9, bI, ea, eb, bJ, n, gY, gZ, g0, g1 int32
	var g2, g3, ec, g4, g5, g6, g7, g8, ai, d, g9, aS, W, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, hk, aj, f, A, hl, aT, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, hv, hw, ak, i, hx, ed, aU, hy, aV, aW int32
	var hz, hA, hB, hC, hD, hE, ee, hF, hG, hH, hI, hJ, al, k, hK, aX int32
	var aY, B, j, aZ, a0, a1, r, a2, hL, a3, hM, a4, hN, a5, hO, hP int32
	var hQ, a6, hR, bK, hS, a7, hT, hU, hV, hW, hX, a8, hY, hZ, h0, h1 int32
	var h2, h3, bL, ef, bM, bN, eg, eh, bO, h4, ei, C, bP, bQ, a9, bR int32
	var h5, h6, ej, h7, ek, h8, el, h9, em, en, eo, ep, eq, er, bS, es int32
	var et, bT, ia, e, bU, eu, D, E, ba, ib, ic, id, ie, ig, ih, ev int32
	var ii, ij, ik, il, im, am, ew, ex, ey, bb, ez, eA, bc, X, Y, bd int32
	var in, io, ip, iq, ir, is, eB, it, iu, iv, iw, ix, an, eC, eD, F int32
	var bV, ao, bW, G, eE, Z, be, iy, iz, iA, iB, iC, iD, eF, iE, iF int32
	var iG, iH, iI, ap, eG, eH, eI, bX, bY, aa, ab, bf, iJ, iK, iL, iM int32
	var iN, iO, eJ, iP, iQ, iR, iS, iT, aq, eK, eL, bg, bZ, eM, b0, b1 int32
	var iU, iV, iW, iX, iY, H, iZ, b2, bh, b3, i0, i1, i2, i3 int32
	var eN, i4, b4, bi, ar float64
	var as, eO, eP, eQ, eR float32
	_ = i1
	eS = m.G0
	l = eS - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = -1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(at-5) <= 4294967291 {
		goto K
	}
	av = l0 + 48
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if eV == 8 {
		goto L
	}
	bl = o
M:
	if bl == 0 {
		goto N
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	Fn9530(m, 3, 1, e1+16, 0, av)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
c:
	m.G0 = l + 16
	return
K:
	Fn9529(m, 1, 4)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	au = 0
	Fn9530(m, 1, au, au, au, au)
	a = m.M
	eU = m.ExcPending
	if eU == 0 {
		goto c
	}
a:
	return
q:
	eN = float64(0.5)
	if at == 1 {
		ar = eN
		goto d
	}
	bm = l0 - -64
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if e3 == 4 {
		goto O
	}
	e5 = Fn9553(m, bm, l+12, 2)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 != 0 {
		goto u
	}
	cb = 0
	Fn9530(m, 9, 2, cb, cb, bm)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto c
L:
	if o == 0 {
		goto q
	}
	eW = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	if aw == o {
		goto q
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if eX&1 != 0 {
		goto P
	}
	b8 = aw
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	b9 = base.B2i32(ax == o)
	if ax == o {
		ay = b9
		goto r
	}
	if ax != 0 {
		b8 = ax
		goto Q
	}
	ay = b9
r:
	ca = ay
R:
	if ca != 0 {
		goto q
	}
	eZ = *(*int32)(unsafe.Add(a, _consts[12]))
	bl = eZ
	goto M
P:
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)+272))
	if b5 == 0 {
		goto S
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aw)+288))
	bj = eY
	bk = b5 - 1
T:
	b6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	b7 = base.B2i32(b6 == o)
	if b6 == o {
		ay = b7
		goto r
	}
	if bk != 0 {
		bj = bj + 4
		bk = bk - 1
		goto T
	}
	ay = b7
	goto r
S:
	ca = 0
	goto R
N:
	Fn9530(m, 9, 1, 0, 18, av)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto c
d:
	fg = *(*int32)(unsafe.Add(a, uint32(av)))
	b = *(*int32)(unsafe.Add(a, uint32(fg-8)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if 5 <= uint32(bp) {
		goto U
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bp - 2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	e = ia
b:
	if 0 < q {
		goto Y
	}
	eA = 0
	if h|q == eA {
		bh = eA
		goto s
	}
	F = 0
	bV = q - 1
	ao = q
v:
	bW = 0
	if h <= bW {
		goto Z
	}
	G = bW
aa:
	eE = base.B2i32(ao <= F)
	if eE == 0 {
		goto ab
	}
ac:
	eI = G + 1
	if eI != h {
		G = eI
		goto aa
	}
	bX = h
ad:
	bY = h
ae:
	aa = bY - 1
	if eE == 0 {
		goto af
	}
ag:
	if 2 <= bY {
		bY = aa
		goto ae
	}
	bg = bX
	bZ = -1
w:
	eM = 1
	b0 = bV - F + eM
	b1 = bZ - bg + eM
	iU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if iU != 0 {
		goto ah
	}
	iX = Fn2111(m, b1, b0)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	H = iX
ai:
	if H == 0 {
		bh = 0
		goto s
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15])))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15]))) = b2
	Fn2138(m, H, b, b2, b2, bg, F, b1, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[15]))) = iZ
	bh = H
s:
	b3 = bh
aj:
	if b3 == 0 {
		goto ak
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[12]))
	i1 = Fn9574(m, l1, i0)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(i3-8))) = b3
	goto c
u:
	if uint32(at) < 3 {
		ar = eN
		goto d
	}
	bn = l0 + 80
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if e8 == 5 {
		goto al
	}
	b4 = Fn9556(m, bn, 3)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if base.F64_eq(b4, b4) != 0 {
		bi = b4
		goto x
	}
	Fn9530(m, 9, 3, 0, 20, bn)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto c
O:
	e4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e4
	goto u
x:
	if at != 4 {
		ar = bi
		goto d
	}
	bo = l0 + 96
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if fb == 4 {
		goto am
	}
	fd = Fn9553(m, bo, l+8, 4)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd != 0 {
		ar = bi
		goto d
	}
	cc = 0
	Fn9530(m, 9, 4, cc, cc, bo)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto c
al:
	i4 = *(*float64)(unsafe.Add(a, uint32(bn)))
	bi = i4
	goto x
am:
	fc = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = fc
	ar = bi
	goto d
U:
	if bp == 5 {
		goto an
	}
	Fn9538(m, 2, 8854800, 0)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto c
an:
	c = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 <= c {
		goto ao
	}
ap:
	Fn9538(m, 4, 8854722, 0)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto c
y:
	ac = 0
	as = base.F32_demote_f64(ar)
	if base.F32_gt(as, float32(100)) != 0 {
		aO = ac
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if fk == 0 {
		goto aq
	}
ar:
	if 0 < p {
		goto as
	}
	if g|p == 0 {
		aO = ac
		goto t
	}
	u = ac
	af = p
	bq = p - 1
z:
	br = 0
	if g <= br {
		goto at
	}
	v = br
au:
	c1 = base.B2i32(af <= u)
	if c1 == 0 {
		goto av
	}
aw:
	dp = v + 1
	if dp != g {
		v = dp
		goto au
	}
	bs = g
ax:
	bt = g
ay:
	S = bt - 1
	if c1 == 0 {
		goto az
	}
aA:
	if 2 <= bt {
		bt = S
		goto ay
	}
	aN = bs
	bu = -1
A:
	dN = 1
	bv = bq - u + dN
	bw = bu - aN + dN
	gF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if gF != 0 {
		goto aB
	}
	gI = Fn2111(m, bw, bv)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	w = gI
aC:
	if w == 0 {
		by = 0
		goto B
	}
	gK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15]))) = bx
	Fn2138(m, w, b, bx, bx, aN, u, bw, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15]))) = gK
	aO = w
t:
	by = aO
B:
	b3 = by
	goto aj
ao:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if fh != 0 {
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < fi {
		goto y
	}
	goto ap
aq:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fl) <= uint32(c) {
		aO = ac
		goto t
	}
	goto ar
C:
	aD = p
aD:
	K = aD - 1
	if g <= 0 {
		goto D
	}
	L = 0
aE:
	aE = 0
	fG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if K < fG {
		ae = aE
		goto e
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if fH < K {
		ae = aE
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if L < fI {
		ae = aE
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if fJ < L {
		ae = aE
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if fK != 0 {
		goto aF
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO+K<<2)))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP+L))))
	ae = fQ
e:
	N = ae
aG:
	fR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if fR != 0 {
		goto aH
	}
	cJ = b + 6200
	cK = 2
	aF = N << (uint(cK) % 32)
	fS = *(*int32)(unsafe.Add(a, uint32(cJ+aF)))
	aG = c << (uint(cK) % 32)
	fT = *(*int32)(unsafe.Add(a, uint32(cJ+aG)))
	cL = b + 2064
	fU = *(*int32)(unsafe.Add(a, uint32(cL+aF)))
	fV = *(*int32)(unsafe.Add(a, uint32(aG+cL)))
	cM = b + 1040
	fW = *(*int32)(unsafe.Add(a, uint32(cM+aF)))
	fX = *(*int32)(unsafe.Add(a, uint32(aG+cM)))
	cN = b + 16
	fY = *(*int32)(unsafe.Add(a, uint32(cN+aF)))
	fZ = *(*int32)(unsafe.Add(a, uint32(cN+aG)))
	cO = fY
	cP = fU
	cQ = fV
	cR = fX
	cS = fS
	cT = fT
	cU = fW
	cV = fZ
aI:
	eP = base.F32_div(as, float32(100))
	cW = cR - cU
	cX = cV - cO
	cY = cQ - cP
	cZ = (cT - cS) << 1
	if cW*cW+cX*cX+cY*cY+cZ*cZ <= base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(eP, eP), float32(260100))) {
		goto aJ
	}
	u = aC
	af = aD
	bq = K
	goto z
as:
	cd = 0
	if cd < g {
		goto aK
	}
	ce = cd
aL:
	s = ac
aM:
	if base.B2i32(g <= 0) == 0 {
		goto aN
	}
aO:
	cC = s + 1
	if cC != p {
		s = cC
		goto aM
	}
	cD = ce
	aC = p
aP:
	if aC != p {
		goto C
	}
	if cD != g {
		goto C
	}
	by = 0
	goto B
aK:
	ce = g
	goto aL
aN:
	t = 0
aQ:
	az = 0
	fm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if s < fm {
		ad = az
		goto f
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if fn < s {
		ad = az
		goto f
	}
	fo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if t < fo {
		ad = az
		goto f
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if fp < t {
		ad = az
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if fq != 0 {
		goto aR
	}
	fu = *(*int32)(unsafe.Add(a, uint32(b)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu+s<<2)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv+t))))
	ad = fw
f:
	I = ad
aS:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if fx != 0 {
		goto aT
	}
	ck = b + 6200
	cl = 2
	aA = I << (uint(cl) % 32)
	fy = *(*int32)(unsafe.Add(a, uint32(ck+aA)))
	aB = c << (uint(cl) % 32)
	fz = *(*int32)(unsafe.Add(a, uint32(ck+aB)))
	cm = b + 2064
	fA = *(*int32)(unsafe.Add(a, uint32(cm+aA)))
	fB = *(*int32)(unsafe.Add(a, uint32(aB+cm)))
	cn = b + 1040
	fC = *(*int32)(unsafe.Add(a, uint32(cn+aA)))
	fD = *(*int32)(unsafe.Add(a, uint32(aB+cn)))
	co = b + 16
	fE = *(*int32)(unsafe.Add(a, uint32(co+aA)))
	fF = *(*int32)(unsafe.Add(a, uint32(co+aB)))
	cp = fE
	cq = fA
	cr = fB
	cs = fD
	ct = fy
	cu = fz
	cv = fC
	cw = fF
aU:
	eO = base.F32_div(as, float32(100))
	cx = cs - cv
	cy = cw - cp
	cz = cr - cq
	cA = (cu - ct) << 1
	if base.B2i32(cx*cx+cy*cy+cz*cz+cA*cA <= base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(eO, eO), float32(260100)))) == 0 {
		cD = t
		aC = s
		goto aP
	}
	cB = t + 1
	if g != cB {
		t = cB
		goto aQ
	}
	goto aO
aR:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	cf = 2
	fs = *(*int32)(unsafe.Add(a, uint32(fr+s<<(uint(cf)%32))))
	ft = *(*int32)(unsafe.Add(a, uint32(fs+t<<(uint(cf)%32))))
	I = ft
	goto aS
aT:
	J = 255
	cg = 24
	ch = 127
	ci = 8
	cj = 16
	cp = int32(uint32(I)>>(uint(cj)%32)) & J
	cq = I & J
	cr = c & J
	cs = int32(uint32(c)>>(uint(ci)%32)) & J
	ct = int32(uint32(I)>>(uint(cg)%32)) & ch
	cu = int32(uint32(c)>>(uint(cg)%32)) & ch
	cv = int32(uint32(I)>>(uint(ci)%32)) & J
	cw = int32(uint32(c)>>(uint(cj)%32)) & J
	goto aU
aV:
	u = aC
	af = 0
	bq = -1
	goto z
D:
	if base.B2i32(aD < 2) == 0 {
		aD = K
		goto aD
	}
	goto aV
aF:
	fL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	cE = 2
	fM = *(*int32)(unsafe.Add(a, uint32(fL+K<<(uint(cE)%32))))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+L<<(uint(cE)%32))))
	N = fN
	goto aG
aH:
	O = 255
	cF = 24
	cG = 127
	cH = 8
	cI = 16
	cO = int32(uint32(N)>>(uint(cI)%32)) & O
	cP = N & O
	cQ = c & O
	cR = int32(uint32(c)>>(uint(cH)%32)) & O
	cS = int32(uint32(N)>>(uint(cF)%32)) & cG
	cT = int32(uint32(c)>>(uint(cF)%32)) & cG
	cU = int32(uint32(N)>>(uint(cH)%32)) & O
	cV = int32(uint32(c)>>(uint(cI)%32)) & O
	goto aI
aJ:
	c0 = L + 1
	if c0 != g {
		L = c0
		goto aE
	}
	goto D
at:
	aN = br
	bu = g - 1
	goto A
av:
	P = u
aW:
	aH = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if P < f0 {
		ag = aH
		goto g
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if f1 < P {
		ag = aH
		goto g
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if v < f2 {
		ag = aH
		goto g
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if f3 < v {
		ag = aH
		goto g
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if f4 != 0 {
		goto aX
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+P<<2)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9+v))))
	ag = ga
g:
	Q = ag
aY:
	gb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if gb != 0 {
		goto aZ
	}
	c7 = b + 6200
	c8 = 2
	aI = Q << (uint(c8) % 32)
	gc = *(*int32)(unsafe.Add(a, uint32(c7+aI)))
	aJ = c << (uint(c8) % 32)
	gd = *(*int32)(unsafe.Add(a, uint32(c7+aJ)))
	c9 = b + 2064
	ge = *(*int32)(unsafe.Add(a, uint32(c9+aI)))
	gf = *(*int32)(unsafe.Add(a, uint32(aJ+c9)))
	da = b + 1040
	gg = *(*int32)(unsafe.Add(a, uint32(da+aI)))
	gh = *(*int32)(unsafe.Add(a, uint32(aJ+da)))
	db = b + 16
	gi = *(*int32)(unsafe.Add(a, uint32(db+aI)))
	gj = *(*int32)(unsafe.Add(a, uint32(db+aJ)))
	dc = gi
	dd = ge
	de = gf
	df = gh
	dg = gc
	dh = gd
	di = gg
	dj = gj
a0:
	eQ = base.F32_div(as, float32(100))
	dk = df - di
	dl = dj - dc
	dm = de - dd
	dn = (dh - dg) << 1
	if base.B2i32(dk*dk+dl*dl+dm*dm+dn*dn <= base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(eQ, eQ), float32(260100)))) == 0 {
		bs = v
		goto ax
	}
	do = P + 1
	if af != do {
		P = do
		goto aW
	}
	goto aw
aX:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	c2 = 2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+P<<(uint(c2)%32))))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+v<<(uint(c2)%32))))
	Q = f7
	goto aY
aZ:
	R = 255
	c3 = 24
	c4 = 127
	c5 = 8
	c6 = 16
	dc = int32(uint32(Q)>>(uint(c6)%32)) & R
	dd = Q & R
	de = c & R
	df = int32(uint32(c)>>(uint(c5)%32)) & R
	dg = int32(uint32(Q)>>(uint(c3)%32)) & c4
	dh = int32(uint32(c)>>(uint(c3)%32)) & c4
	di = int32(uint32(Q)>>(uint(c5)%32)) & R
	dj = int32(uint32(c)>>(uint(c6)%32)) & R
	goto a0
az:
	T = u
a1:
	aK = 0
	gk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if T < gk {
		ah = aK
		goto h
	}
	gl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if gl < T {
		ah = aK
		goto h
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if S < gm {
		ah = aK
		goto h
	}
	gn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if gn < S {
		ah = aK
		goto h
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if gp != 0 {
		goto a2
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt+T<<2)))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu+S))))
	ah = gv
h:
	U = ah
a3:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if gw != 0 {
		goto a4
	}
	dv = b + 6200
	dw = 2
	aL = U << (uint(dw) % 32)
	gx = *(*int32)(unsafe.Add(a, uint32(dv+aL)))
	aM = c << (uint(dw) % 32)
	gy = *(*int32)(unsafe.Add(a, uint32(dv+aM)))
	dx = b + 2064
	gz = *(*int32)(unsafe.Add(a, uint32(dx+aL)))
	gA = *(*int32)(unsafe.Add(a, uint32(aM+dx)))
	dy = b + 1040
	gB = *(*int32)(unsafe.Add(a, uint32(dy+aL)))
	gC = *(*int32)(unsafe.Add(a, uint32(aM+dy)))
	dz = b + 16
	gD = *(*int32)(unsafe.Add(a, uint32(dz+aL)))
	gE = *(*int32)(unsafe.Add(a, uint32(dz+aM)))
	dA = gD
	dB = gz
	dC = gA
	dD = gC
	dE = gx
	dF = gy
	dG = gB
	dH = gE
a5:
	eR = base.F32_div(as, float32(100))
	dI = dD - dG
	dJ = dH - dA
	dK = dC - dB
	dL = (dF - dE) << 1
	if base.B2i32(dI*dI+dJ*dJ+dK*dK+dL*dL <= base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(eR, eR), float32(260100)))) == 0 {
		aN = bs
		bu = S
		goto A
	}
	dM = T + 1
	if af != dM {
		T = dM
		goto a1
	}
	goto aA
a2:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	dq = 2
	gr = *(*int32)(unsafe.Add(a, uint32(gq+T<<(uint(dq)%32))))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+S<<(uint(dq)%32))))
	U = gs
	goto a3
a4:
	V = 255
	dr = 24
	ds = 127
	dt = 8
	du = 16
	dA = int32(uint32(U)>>(uint(du)%32)) & V
	dB = U & V
	dC = c & V
	dD = int32(uint32(c)>>(uint(dt)%32)) & V
	dE = int32(uint32(U)>>(uint(dr)%32)) & ds
	dF = int32(uint32(c)>>(uint(dr)%32)) & ds
	dG = int32(uint32(U)>>(uint(dt)%32)) & V
	dH = int32(uint32(c)>>(uint(du)%32)) & V
	goto a5
aB:
	gG = Fn2112(m, bw, bv)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	w = gG
	goto aC
X:
	n = 0
	gY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if n < gY {
		ai = n
		goto i
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if gZ < n {
		ai = n
		goto i
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if n < g0 {
		ai = n
		goto i
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if g1 < n {
		ai = n
		goto i
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if g2 != 0 {
		goto a6
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+0)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7+n))))
	ai = g8
i:
	d = ai
a7:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = g9 - 1
	W = 0
	ha = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if W < ha {
		aj = W
		goto j
	}
	hb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if hb < W {
		aj = W
		goto j
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if aS < hc {
		aj = W
		goto j
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if hd < aS {
		aj = W
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if he != 0 {
		goto a8
	}
	hi = *(*int32)(unsafe.Add(a, uint32(b)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi+0)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj+aS))))
	aj = hk
j:
	f = aj
a9:
	A = 0
	hl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aT = hl - 1
	hm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if aT < hm {
		ak = A
		goto k
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if hn < aT {
		ak = A
		goto k
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if A < ho {
		ak = A
		goto k
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if hp < A {
		ak = A
		goto k
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if hq != 0 {
		goto ba
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu+aT<<2)))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv+A))))
	ak = hw
k:
	i = ak
bb:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ed = 1
	aU = hx - ed
	hy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = hy - ed
	aW = 0
	hz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if aV < hz {
		al = aW
		goto l
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if hA < aV {
		al = aW
		goto l
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if aU < hB {
		al = aW
		goto l
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if hC < aU {
		al = aW
		goto l
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if hD != 0 {
		goto bc
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH+aV<<2)))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(hI+aU))))
	al = hJ
l:
	k = al
bd:
	if base.B2i32(f == i)&base.B2i32(k == f) != 0 {
		e = f
		goto b
	}
	if d != i {
		goto E
	}
	if d != k {
		goto E
	}
	e = d
	goto b
W:
	bE = 255
	aQ = 0
	gS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if gS == aQ {
		goto be
	}
	bJ = 16777215
F:
	e = bJ
	goto b
V:
	x = 0
	gM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if gM == x {
		goto bf
	}
	bD = 0
G:
	e = bD
	goto b
bg:
	y = b + 6200
	bz = 1
	bA = -1
	aP = x
	bB = x
bh:
	gN = *(*int32)(unsafe.Add(a, uint32(y-3112)))
	if gN == 0 {
		goto bi
	}
	dX = bz
	bC = bA
	dY = aP
bj:
	dZ = bB + 1
	if dO != dZ {
		y = y + 4
		bz = dX
		bA = bC
		aP = dY
		bB = dZ
		goto bh
	}
	bD = bC
	goto G
bf:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < dO {
		goto bg
	}
	bD = -1
	goto G
bi:
	gO = *(*int32)(unsafe.Add(a, uint32(y-5160)))
	dP = gO - x
	gP = *(*int32)(unsafe.Add(a, uint32(y-6184)))
	dQ = gP - x
	gQ = *(*int32)(unsafe.Add(a, uint32(y-4136)))
	dR = gQ - x
	gR = *(*int32)(unsafe.Add(a, uint32(y)))
	dS = gR - x
	dT = dP*dP + dQ*dQ + dR*dR + dS*dS
	dU = bz | base.B2i32(dT < aP)
	if dU != 0 {
		goto bk
	}
	dV = aP
bl:
	if dU != 0 {
		goto bm
	}
	dW = bA
bn:
	dX = 0
	bC = dW
	dY = dV
	goto bj
bk:
	dV = dT
	goto bl
bm:
	dW = bB
	goto bn
bo:
	z = b + 6200
	bF = 1
	bG = -1
	aR = aQ
	bH = aQ
bp:
	gT = *(*int32)(unsafe.Add(a, uint32(z-3112)))
	if gT == 0 {
		goto bq
	}
	d9 = bF
	bI = bG
	ea = aR
br:
	eb = bH + 1
	if d0 != eb {
		z = z + 4
		bF = d9
		bG = bI
		aR = ea
		bH = eb
		goto bp
	}
	bJ = bI
	goto F
be:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < d0 {
		goto bo
	}
	bJ = -1
	goto F
bq:
	gU = *(*int32)(unsafe.Add(a, uint32(z-5160)))
	d1 = gU - bE
	gV = *(*int32)(unsafe.Add(a, uint32(z-6184)))
	d2 = gV - bE
	gW = *(*int32)(unsafe.Add(a, uint32(z-4136)))
	d3 = gW - bE
	gX = *(*int32)(unsafe.Add(a, uint32(z)))
	d4 = gX - aQ
	d5 = d1*d1 + d2*d2 + d3*d3 + d4*d4
	d6 = bF | base.B2i32(d5 < aR)
	if d6 != 0 {
		goto bs
	}
	d7 = aR
bt:
	if d6 != 0 {
		goto bu
	}
	d8 = bG
bv:
	d9 = 0
	bI = d8
	ea = d7
	goto br
bs:
	d7 = d5
	goto bt
bu:
	d8 = bH
	goto bv
a6:
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	ec = 0
	g4 = *(*int32)(unsafe.Add(a, uint32(g3+ec)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+ec)))
	d = g5
	goto a7
a8:
	hf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	hg = *(*int32)(unsafe.Add(a, uint32(hf+0)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg+aS<<2)))
	f = hh
	goto a9
ba:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	hs = *(*int32)(unsafe.Add(a, uint32(hr+aT<<2)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs+0)))
	i = ht
	goto bb
bc:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	ee = 2
	hF = *(*int32)(unsafe.Add(a, uint32(hE+aV<<(uint(ee)%32))))
	hG = *(*int32)(unsafe.Add(a, uint32(hF+aU<<(uint(ee)%32))))
	k = hG
	goto bd
E:
	if d == f {
		goto bw
	}
	if d == i {
		goto bx
	}
	if d == k {
		goto by
	}
	if i == f {
		e = f
		goto b
	}
	if k == f {
		e = f
		goto b
	}
	if i == k {
		goto bz
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if hK != 0 {
		goto bA
	}
	a1 = b + 6200
	r = 2
	a2 = d << (uint(r) % 32)
	hL = *(*int32)(unsafe.Add(a, uint32(a1+a2)))
	a3 = f << (uint(r) % 32)
	hM = *(*int32)(unsafe.Add(a, uint32(a1+a3)))
	a4 = i << (uint(r) % 32)
	hN = *(*int32)(unsafe.Add(a, uint32(a1+a4)))
	a5 = b + 2064
	hO = *(*int32)(unsafe.Add(a, uint32(a5+a2)))
	hP = *(*int32)(unsafe.Add(a, uint32(a3+a5)))
	hQ = *(*int32)(unsafe.Add(a, uint32(a4+a5)))
	a6 = k << (uint(r) % 32)
	hR = *(*int32)(unsafe.Add(a, uint32(a5+a6)))
	bK = 4
	hS = base.I32_div_s(hO+hP+hQ+hR+r, bK)
	a7 = b + 1040
	hT = *(*int32)(unsafe.Add(a, uint32(a7+a2)))
	hU = *(*int32)(unsafe.Add(a, uint32(a3+a7)))
	hV = *(*int32)(unsafe.Add(a, uint32(a4+a7)))
	hW = *(*int32)(unsafe.Add(a, uint32(a6+a7)))
	hX = base.I32_div_s(hT+hU+hV+hW+r, bK)
	a8 = b + 16
	hY = *(*int32)(unsafe.Add(a, uint32(a2+a8)))
	hZ = *(*int32)(unsafe.Add(a, uint32(a8+a3)))
	h0 = *(*int32)(unsafe.Add(a, uint32(a8+a4)))
	h1 = *(*int32)(unsafe.Add(a, uint32(a8+a6)))
	h2 = base.I32_div_s(hY+hZ+h0+h1+r, bK)
	h3 = *(*int32)(unsafe.Add(a, uint32(a6+a1)))
	bL = h2
	ef = hL + hM + hN + r
	bM = hX
	bN = hS
	eg = h3
bB:
	eh = base.I32_div_s(eg+ef, int32(4))
	bO = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if h4 == bO {
		goto bC
	}
	bT = bM<<8 + bL<<16 + bN + eh<<24
H:
	e = bT
	goto b
bw:
	e = d
	goto b
bx:
	e = d
	goto b
by:
	e = d
	goto b
bz:
	e = i
	goto b
bA:
	aX = 24
	aY = 127
	B = 2
	j = 255
	aZ = 8
	a0 = 16
	bL = int32(uint32(int32(uint32(d)>>(uint(a0)%32))&j+int32(uint32(f)>>(uint(a0)%32))&j+int32(uint32(i)>>(uint(a0)%32))&j+int32(uint32(k)>>(uint(a0)%32))&j+B) >> (uint(B) % 32))
	ef = int32(uint32(d)>>(uint(aX)%32))&aY + int32(uint32(f)>>(uint(aX)%32))&aY + int32(uint32(i)>>(uint(aX)%32))&aY + B
	bM = int32(uint32(int32(uint32(d)>>(uint(aZ)%32))&j+int32(uint32(f)>>(uint(aZ)%32))&j+int32(uint32(i)>>(uint(aZ)%32))&j+int32(uint32(k)>>(uint(aZ)%32))&j+B) >> (uint(B) % 32))
	bN = int32(uint32(d&j+f&j+i&j+k&j+B) >> (uint(B) % 32))
	eg = int32(uint32(k)>>(uint(aX)%32)) & aY
	goto bB
bD:
	C = b + 6200
	bP = 1
	bQ = -1
	a9 = bO
	bR = bO
bE:
	h5 = *(*int32)(unsafe.Add(a, uint32(C-3112)))
	if h5 == 0 {
		goto bF
	}
	er = bP
	bS = bQ
	es = a9
bG:
	et = bR + 1
	if ei != et {
		C = C + 4
		bP = er
		bQ = bS
		a9 = es
		bR = et
		goto bE
	}
	bT = bS
	goto H
bC:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < ei {
		goto bD
	}
	bT = -1
	goto H
bF:
	h6 = *(*int32)(unsafe.Add(a, uint32(C-5160)))
	ej = h6 - bM
	h7 = *(*int32)(unsafe.Add(a, uint32(C-6184)))
	ek = h7 - bL
	h8 = *(*int32)(unsafe.Add(a, uint32(C-4136)))
	el = h8 - bN
	h9 = *(*int32)(unsafe.Add(a, uint32(C)))
	em = h9 - eh
	en = ej*ej + ek*ek + el*el + em*em
	eo = bP | base.B2i32(en < a9)
	if eo != 0 {
		goto bH
	}
	ep = a9
bI:
	if eo != 0 {
		goto bJ
	}
	eq = bQ
bK:
	er = 0
	bS = eq
	es = ep
	goto bG
bH:
	ep = en
	goto bI
bJ:
	eq = bR
	goto bK
I:
	bc = q
bL:
	X = bc - 1
	if h <= 0 {
		goto J
	}
	Y = 0
bM:
	bd = 0
	in = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if X < in {
		an = bd
		goto m
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if io < X {
		an = bd
		goto m
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if Y < ip {
		an = bd
		goto m
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if iq < Y {
		an = bd
		goto m
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if ir != 0 {
		goto bN
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv+X<<2)))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(iw+Y))))
	an = ix
m:
	eC = an
bO:
	if eC == e {
		goto bP
	}
	F = bb
	bV = X
	ao = bc
	goto v
Y:
	bU = 0
	if bU < h {
		goto bQ
	}
	eu = bU
bR:
	D = bU
bS:
	if base.B2i32(h <= 0) == 0 {
		goto bT
	}
bU:
	ey = D + 1
	if ey != q {
		D = ey
		goto bS
	}
	bb = q
	ez = eu
bV:
	if bb != q {
		goto I
	}
	if ez != h {
		goto I
	}
	bh = 0
	goto s
bQ:
	eu = h
	goto bR
bT:
	E = 0
bW:
	ba = 0
	ib = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if D < ib {
		am = ba
		goto n
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if ic < D {
		am = ba
		goto n
	}
	id = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if E < id {
		am = ba
		goto n
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if ie < E {
		am = ba
		goto n
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if ig != 0 {
		goto bX
	}
	ik = *(*int32)(unsafe.Add(a, uint32(b)))
	il = *(*int32)(unsafe.Add(a, uint32(ik+D<<2)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(il+E))))
	am = im
n:
	ew = am
bY:
	if ew != e {
		bb = D
		ez = E
		goto bV
	}
	ex = E + 1
	if h != ex {
		E = ex
		goto bW
	}
	goto bU
bX:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	ev = 2
	ii = *(*int32)(unsafe.Add(a, uint32(ih+D<<(uint(ev)%32))))
	ij = *(*int32)(unsafe.Add(a, uint32(ii+E<<(uint(ev)%32))))
	ew = ij
	goto bY
bZ:
	F = bb
	bV = -1
	ao = 0
	goto v
J:
	if base.B2i32(bc < 2) == 0 {
		bc = X
		goto bL
	}
	goto bZ
bN:
	is = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	eB = 2
	it = *(*int32)(unsafe.Add(a, uint32(is+X<<(uint(eB)%32))))
	iu = *(*int32)(unsafe.Add(a, uint32(it+Y<<(uint(eB)%32))))
	eC = iu
	goto bO
bP:
	eD = Y + 1
	if eD != h {
		Y = eD
		goto bM
	}
	goto J
Z:
	bg = bW
	bZ = h - 1
	goto w
ab:
	Z = F
b0:
	be = 0
	iy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if Z < iy {
		ap = be
		goto o
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if iz < Z {
		ap = be
		goto o
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if G < iA {
		ap = be
		goto o
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if iB < G {
		ap = be
		goto o
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if iC != 0 {
		goto b1
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG+Z<<2)))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(iH+G))))
	ap = iI
o:
	eG = ap
b2:
	if eG != e {
		bX = G
		goto ad
	}
	eH = Z + 1
	if ao != eH {
		Z = eH
		goto b0
	}
	goto ac
b1:
	iD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	eF = 2
	iE = *(*int32)(unsafe.Add(a, uint32(iD+Z<<(uint(eF)%32))))
	iF = *(*int32)(unsafe.Add(a, uint32(iE+G<<(uint(eF)%32))))
	eG = iF
	goto b2
af:
	ab = F
b3:
	bf = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if ab < iJ {
		aq = bf
		goto p
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if iK < ab {
		aq = bf
		goto p
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if aa < iL {
		aq = bf
		goto p
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if iM < aa {
		aq = bf
		goto p
	}
	iN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if iN != 0 {
		goto b4
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR+ab<<2)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(iS+aa))))
	aq = iT
p:
	eK = aq
b5:
	if eK != e {
		bg = bX
		bZ = aa
		goto w
	}
	eL = ab + 1
	if ao != eL {
		ab = eL
		goto b3
	}
	goto ag
b4:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	eJ = 2
	iP = *(*int32)(unsafe.Add(a, uint32(iO+ab<<(uint(eJ)%32))))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP+aa<<(uint(eJ)%32))))
	eK = iQ
	goto b5
ah:
	iV = Fn2112(m, b1, b0)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	H = iV
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn2342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, aM, b, ah, ai, aj, v, c, w, e, x, X, Y, Z, ak, aN int32
	var al, aO, P, aa, ab, aP, am, ac, aQ, an, Q, y, aR, ao, aS, aT int32
	var ap, aq, d, f, g, R, ar, i, q, aU, as, at, aV, z, h, aW int32
	var au, av, aX, aw, aY, aZ, r, ad, a0, A, a1, a2, B, a3, a4, C int32
	var a5, a6, ax, ay, a7, a8, S, a9, az, aA, ba, H, D, aB, j, bb int32
	var ae, bc, aC, k, E, I, s, bd, be, F, bf, bg, G, bh, bi, aD int32
	var aE, bj, bk, T, aF, U, bl, aG, bm, J, K, L, N, O, l, n int32
	var o, t, u, bn, aH, bo, bp, aI, aJ, af, aK, aL, bq, ag, br, bs int32
	var bt, bu, bv, bw, bx, V, by, bz, W int32
	var bA int64
	_ = aS
	p = 0
	aM = m.G0
	b = aM - 224
	m.G0 = b
	ah = l1 + 32
	ai = -1
	aj = p
	v = p
	c = p
	w = p
	e = p
	x = p
	X = p
n:
	if ai != 1 {
		goto o
	}
	d = v
	f = w
	g = x
	R = X
	ar = aj
p:
	if ar == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	az = 1
	aA = R & az
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(aA)
	if d&az == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(aA)
	Fn11862(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 224
	return W
e:
	by = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	W = V
	goto d
t:
	V = 4
	goto e
a:
	bp = int32(m.ExcTag)
	bA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if bp == 0 {
		goto u
	}
	m.ExcPending = 1
v:
	return 0
b:
	*(*int32)(unsafe.Add(a, _consts[21])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(i)
	if d&1 == 0 {
		goto w
	}
x:
	if u != -1 {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, _consts[22]))
	switch bn - 1 {
	case 0:
		goto z
	default:
	case 24:
		goto t
	case 27:
		V = 5
		goto e
	}
	aH = 6
	if l == 0 {
		W = aH
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(i)
	Fn9443(m, l)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	W = aH
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	l = K
	n = L
	o = N
	t = O
	u = -1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(i)
	aB = 0
	j = Fn27878(m, d, aB, aB, b+184, b+188)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ae = H - bb
	if j != -1 {
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, _consts[22]))
	if bc != 1 {
		goto B
	}
	aC = H
	k = D
	E = c
	I = ae
C:
	s = aC + 16
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bd&64 != 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if be != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(i)
	F = Fn9507(m, k, 1, s, 24)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if F == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = s
	bg = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bg & -513
	T = F
E:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s - I
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = T + I + 16
	aF = 0
	U = Fn27878(m, d, aF, aF, b+184, b+188)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aG = s - bl
	if U == -1 {
		goto F
	}
G:
	l = T
	n = U
	o = j
	t = aG
	u = U
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = v
	Y = X & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(Y)
	Z = Fn28022(m, l3)
	a = m.M
	if uint32(Z) < 9 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(Y)
	ak = l3 + Z
	aN = Fn28015(m, 9108424, ak-8)
	a = m.M
	al = 1
	if aN == 0 {
		P = al
		goto j
	}
	if uint32(Z) < 19 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(Y)
	aO = Fn28015(m, 9028242, ak-18)
	a = m.M
	if aO == 0 {
		P = al
		goto j
	}
i:
	P = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(P)
	aa = Fn27877(m, l3)
	a = m.M
	if aa == -1 {
		goto k
	}
	ab = Fn27877(m, l4)
	a = m.M
	if ab == -1 {
		goto k
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[23]))))
	if uint32(aP) < 216 {
		goto H
	}
k:
	*(*int32)(unsafe.Add(a, _consts[22])) = 28
	y = -1
g:
	if y == -1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ah
	aS = 25638312
	aT = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = b + 16
	ap = b + 16
	aq = b + 12
	if aq == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	d = y
	f = ah
	g = aT
	R = P
	ar = 0
	goto p
H:
	am = 1
	ac = aa<<(uint(am)%32) | ab<<16 | am
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[23]))))
	an = aQ - 202
	if 8 < uint32(an) {
		goto K
	}
	if int32(1)<<(uint(an)%32)&263 == 0 {
		goto L
	}
	Q = Fn28044(m, 8)
	a = m.M
	if Q == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac
	y = Q
	goto g
K:
	y = ac
	goto g
L:
	y = ac
	goto g
M:
	y = -1
	goto g
I:
	aR = *(*int32)(unsafe.Add(a, _consts[22]))
	if aR == 28 {
		goto N
	}
	ao = 1
O:
	W = ao
	goto d
N:
	ao = 2
	goto O
J:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	i = R & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	q = Fn9502(m, f&-8+24)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if q == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	at = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q + 16
	aV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aV == at {
		goto Q
	}
	z = f
	h = q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(i)
	aW = Fn27878(m, d, b+196, b+192, b+184, b+188)
	a = m.M
	if aW != -1 {
		H = z
		D = h
		goto f
	}
S:
	au = *(*int32)(unsafe.Add(a, _consts[22]))
	if base.B2i32(au == 25)&R != 0 {
		goto T
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	r = z - aZ
	ad = -1
	if au != 1 {
		l = h
		n = c
		o = e
		t = r
		u = ad
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if a0 == 0 {
		l = h
		n = c
		o = e
		t = r
		u = ad
		goto b
	}
	A = l1 + z
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a1&64 != 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a2 != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(i)
	B = Fn9507(m, h, 1, A, 24)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if B == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = a4 & -513
	S = B
V:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = A - r
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = S + r + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if a9 != 0 {
		z = A
		h = S
		goto R
	}
	l = S
	n = c
	o = e
	t = r
	u = ad
	goto b
P:
	as = 0
	J = 25711524
	K = as
	L = c
	N = e
	O = as
	goto c
Q:
	H = f
	D = q
	goto f
T:
	av = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(av) < 2 {
		H = z
		D = h
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	aX = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aX + aw
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = av - aw
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(i)
	aY = Fn27878(m, d, b+196, b+192, b+184, b+188)
	a = m.M
	if aY == -1 {
		goto S
	}
	H = z
	D = h
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(i)
	C = Fn9502(m, A&-8+24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if C == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = a6 + 1
	if ax != 0 {
		goto X
	}
Y:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a7&64 == 0 {
		goto Z
	}
aa:
	S = C
	goto V
U:
	J = 25711524
	K = h
	L = c
	N = e
	O = r
	goto c
W:
	J = 25711524
	K = h
	L = c
	N = e
	O = r
	goto c
X:
	ay = 16
	base.MemoryCopy(m, C+ay, h+ay, ax)
	goto Y
Z:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 - 1
	goto aa
r:
	Fn28045(m, d)
	a = m.M
	goto s
A:
	l = D
	n = c
	o = j
	t = ae
	u = j
	goto b
B:
	l = D
	n = c
	o = j
	t = ae
	u = j
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(i)
	G = Fn9502(m, s&-8+24)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if G == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aD = bi + 1
	if aD != 0 {
		goto ac
	}
ad:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bj&64 == 0 {
		goto ae
	}
af:
	T = G
	goto E
D:
	J = 25711524
	K = k
	L = E
	N = j
	O = I
	goto c
ab:
	J = 25711524
	K = k
	L = E
	N = j
	O = I
	goto c
ac:
	aE = 16
	base.MemoryCopy(m, G+aE, k+aE, aD)
	goto ad
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bk - 1
	goto af
F:
	bm = *(*int32)(unsafe.Add(a, _consts[22]))
	if bm == 1 {
		aC = s
		k = T
		E = U
		I = aG
		goto C
	}
	goto G
w:
	Fn28045(m, d)
	a = m.M
	goto x
y:
	V = 0
	goto e
z:
	V = 3
	goto e
u:
	aI = int32(bA)
	m.G0 = b
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	af = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = b + 12
	aL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aL == 0 {
		goto m
	}
	if aK == 0 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(af)))
	if bq == aK {
		goto ag
	}
	ag = 0
ah:
	if ag != 0 {
		goto ai
	}
	Fn12165(m, af, aJ)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ag = aL
	goto ah
ai:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+212))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+208))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	ai = ag
	aj = aJ
	v = bs
	c = bw
	w = bt
	e = bv
	x = bu
	X = br
	goto n
}
func Fn3790(m *base.Module, l0 int32, l1 int32) int32 {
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
	E = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(D)%32))+uint32(_consts[24]))))
	F = B + base.B2i32(l0 == 769)&(base.B2i32(E == 596)|base.B2i32(E == 652)|base.B2i32(uint32((E-601)&65535) < uint32(D)))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(F<<(uint(D)%32))+uint32(_consts[25]))))
	if aV != l0 {
		goto z
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[26]))))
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
	cW = Fn3932(m, l0, l1)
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
	bn = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[27])))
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
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(J&2147483646<<(uint(ao)%32))+uint32(_consts[28]))))
	if uint32(l0) < uint32(bp) {
		goto T
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1|2)+uint32(_consts[28]))))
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
	at = int32(*(*uint16)(unsafe.Add(a, uint32(as&-2)+uint32(_consts[29]))))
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
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au&-2)+uint32(_consts[30]))))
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
	j = 22410800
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
	h = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[31]))))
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
	br = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[32]))))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[28]))))
	i = l0 + br - bs
	goto k
T:
	K = p - 1
	L = I
	goto V
Y:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1)+uint32(_consts[33]))))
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
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[34]))))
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
	bI = Fn3932(m, l0, l1)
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
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<1)+uint32(_consts[35]))))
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
func Fn4177(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn9474(m)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	base.MemoryCopy(m, B, l0+4, int32(156))
	if l1 == 0 {
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, _consts[36]))
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)+44))
	cT = *(*int32)(unsafe.Add(a, _consts[37]))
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
	d = Fn9857(m, 22753728, 24, ai+16, cW, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[38]))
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
	c3 = Fn28009(m, D+16, d+16, ba)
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
	Fn9443(m, d)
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
	b = *(*int32)(unsafe.Add(a, _consts[39]))
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if dc == 0 {
		goto Q
	}
	dA = m.G0
	f = dA - 32
	m.G0 = f
	au = l0 + 160
	dB = *(*int32)(unsafe.Add(a, uint32(au)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11277(m, b, dB+dC, 0)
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
	c = *(*int32)(unsafe.Add(a, _consts[41]))
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if d6 == 0 {
		goto T
	}
	aG = l0 + 204
	eD = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn11277(m, c, eD+eE, 0)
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
	Fn11887(m, a5)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto I
J:
	cY = Fn11774(m, d)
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
	c6 = Fn9955(m, d+16, c4, c5, bd, bd)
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
	Fn11874(m, 1, 9241877, ah+-48)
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
	Fn11277(m, b, dd+de, 0)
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
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(ds)
	J = *(*int32)(unsafe.Add(a, uint32(I)+104))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if dt&64 == 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[44])) = J
	dv = *(*int32)(unsafe.Add(a, uint32(I)+108))
	*(*int32)(unsafe.Add(a, _consts[45])) = dv
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if dw == 2 {
		goto af
	}
ag:
	dy = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = dy + 16
	Fn11874(m, 1, 9253884, e)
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
	dk = Fn28009(m, F+16, l+16, bl)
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
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(dT)
	Q = *(*int32)(unsafe.Add(a, uint32(P)+104))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if dU&64 == 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, _consts[44])) = Q
	dW = *(*int32)(unsafe.Add(a, uint32(P)+108))
	*(*int32)(unsafe.Add(a, _consts[45])) = dW
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dX == 2 {
		goto ao
	}
ap:
	dZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = dZ + 16
	Fn11874(m, 1, 9253884, f)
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
	dI = Fn28009(m, L+16, o+16, bA)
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
	Fn11615(m, dR, bJ)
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
	Fn11874(m, 1, 9241877, f+aA)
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
	Fn11277(m, c, d7+d8, 0)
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
	ee = Fn28009(m, T+16, r+16, bR)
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
	eA = *(*int32)(unsafe.Add(a, _consts[46]))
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
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if eh != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	if ei&4 != 0 {
		goto b
	}
	ej = 1
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(ej)
	V = *(*int32)(unsafe.Add(a, uint32(aF)+320))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if ek&64 == 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[44])) = V
	em = *(*int32)(unsafe.Add(a, uint32(aF)+324))
	*(*int32)(unsafe.Add(a, _consts[45])) = em
	en = *(*int32)(unsafe.Add(a, uint32(U)))
	Fn9545(m, 1, en)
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
	eK = Fn28009(m, X+16, w+16, b8)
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
	Fn11616(m, h, e9)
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
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if eN != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	if eO&4 != 0 {
		goto d
	}
	eP = 1
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(eP)
	Z = *(*int32)(unsafe.Add(a, uint32(aL)+320))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if eQ&64 == 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, _consts[44])) = Z
	eS = *(*int32)(unsafe.Add(a, uint32(aL)+324))
	*(*int32)(unsafe.Add(a, _consts[45])) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(Y)))
	Fn9545(m, 1, eT)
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
	e6 = *(*int32)(unsafe.Add(a, _consts[46]))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6+e8))) = h
	goto aO
W:
	aM = *(*int32)(unsafe.Add(a, uint32(B)+56))
	aN = Fn9490(m, aM)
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
	fd = 25637661
	fe = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	ff = 1
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(ff)
	fg = 25637636
	fh = *(*int32)(unsafe.Add(a, _consts[44]))
	fi = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[44])) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if fj != 0 {
		goto aV
	}
aW:
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(fe)
	*(*int32)(unsafe.Add(a, _consts[44])) = fh
	goto X
aT:
	base.MemoryFill(m, aN, int32(0), aM)
	goto aU
aV:
	aO = 8
	ck = 0
aX:
	cl = *(*int32)(unsafe.Add(a, _consts[48]))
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
	fo = Fn28009(m, ab+16, y+16, cp)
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
	cs = *(*int32)(unsafe.Add(a, _consts[48]))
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
	fs = Fn28009(m, ad+16, z+16, cx)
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
	cB = *(*int32)(unsafe.Add(a, _consts[48]))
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
	fw = Fn28009(m, af+16, A+16, cF)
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
	fD = Fn9852(m, j, ah+-32, fC)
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
	fH = Fn11390(m, aZ, cN, fG, j)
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
	Fn4173(m, l0, 0)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn7446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var X, cG, bv, cH, aM, Y, E, aN, bw, cI, bx, cJ, aO, cK, ao, ap int32
	var aq, by, bz, bA, ar, bB, Z, bC, cL, cM, cN, cO, aP, bD, bE, bF int32
	var aQ, f, k, aR, o, aa, v, aS, as, ab, cP, cQ, bG, bH, aT, aU int32
	var bI, aV, bJ, at, aW, bK, bL, bM, F, au, bN, aX, cR, bO, q, c int32
	var ac, ad, d, e, p, l, r, aY, aZ, b, s, av, ae, aw, w, a0 int32
	var cS, bP, a1, g, ax, af, cT, a2, a3, bQ, G, bR, cU, cV, x, bS int32
	var cW, cX, H, bT, bU, bV, a4, a5, bW, a6, a7, a8, a9, ba, h, i int32
	var cY, cZ, ag, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, ay, bb, I, j, ah, bc, bd, J, az, cc, cd, y, c0, c1 int32
	var ce, cf, c2, c3, be, cg, bf, ai, K, bg, c4, ch, c5, bh, c6, aA int32
	var aB, aC, ci, cj, ck, aD, cl, aj, L, N, n, t, O, P, Q, R int32
	var c7, c8, cm, aE, bi, S, T, z, A, B, U, bj, c9, cn, da, co int32
	var C, db, dc, bk, bl, aF, cp, u, V, bm, dd, cq, de, cr, D, df int32
	var dg, cs, aG, ct, W, bn, bo, ak, dh, cu, di, bp, dj, aH, aI, aJ int32
	var cv, cw, aK, cx, cy, aL, dk, cz, cA, bq, cB, al, cC, br, cD, cE int32
	var am, an, dl, cF, dm, dn, do, dp, bs, bt, bu, dq, dr int32
	_, _, _, _, _, _, _, _ = cH, cK, cS, c6, c9, dd, dj, dn
	X = 0
	cG = m.G0
	bv = cG - 32
	m.G0 = bv
	cH = Fn27928(m, X, X, X)
	a = m.M
	if l4 == 0 {
		Z = l5
		goto d
	}
	aM = l4
	Y = X
	E = l5
	aN = X
L:
	bw = 1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cI == 0 {
		goto M
	}
	bx = Fn27928(m, 0, E, aM)
	a = m.M
	switch bx + 2 {
	case 0, 1:
		goto N
	case 2:
		bA = Y
		ar = E
		bB = aN
		goto O
	default:
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ao = bx
	ap = cJ
	aq = Y
m:
	by = ao + E
	bz = aM - ao
	if bz != 0 {
		aM = bz
		Y = ap
		E = by
		aN = aq
		goto L
	}
	bA = ap
	ar = by
	bB = aq
O:
	switch bA&255 - 10 {
	case 0:
		goto P
	default:
		Z = ar
	case 3:
		goto n
	}
d:
	bC = l5 - Z + l4
	cL = Fn9490(m, l4+bC+1)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = Fn11261(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aP = l0
	bD = l1
	bE = l2
	bF = l3
	aQ = l4
	f = l5
	k = Z
	aR = 1
	o = cL
	aa = l1 & 255
	v = bv
	aS = bC
	as = cN
	ab = l5
Q:
	cP = *(*int32)(unsafe.Add(a, _consts[4]))
	if cP != 0 {
		bs = o
		bt = as
		bu = ab
		goto e
	}
	if uint32(f) < uint32(k) {
		goto R
	}
	if base.B2i32(f == k)&aR != 0 {
		goto o
	}
	bN = f
S:
	aF = bN
	cp = 0
T:
	u = aF
	V = cp
f:
	switch V + 2 {
	case 0, 1:
		goto U
	case 2:
		cs = V
		goto p
	case 3:
		goto q
	default:
		cr = V
	}
V:
	D = u + cr
	if uint32(k) <= uint32(D) {
		u = D
		V = 0
		goto f
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if df == 0 {
		u = D
		V = 1
		goto f
	}
	dg = Fn27928(m, 0, D, k-D)
	a = m.M
	u = D
	V = dg
	goto f
M:
	ao = bw
	ap = 0
	aq = Y
	goto m
N:
	aO = 0
	cK = Fn27928(m, aO, aO, aO)
	a = m.M
	ao = bw
	ap = Y
	aq = aN
	goto m
n:
	Z = ar - 1
	goto d
P:
	if bB&255 != 13 {
		goto n
	}
	Z = ar - 2
	goto d
a:
	return 0
e:
	Fn9443(m, bs)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if aP != 0 {
		goto W
	}
r:
	m.G0 = v + 32
	return bt
X:
	Fn11322(m, as)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bs = o
	bt = 0
	bu = ab
	goto e
o:
	goto X
s:
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(cE)
	am = bq - al
	an = Fn9490(m, am&-8+24)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 94489280513
	cF = an + 16
	if am != 0 {
		goto Y
	}
Z:
	dm = 0
	*(*uint8)(unsafe.Add(a, uint32(am+cF))) = uint8(dm)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = an
	dn = Fn11309(m, as, v+8)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if 0 < cA {
		aQ = cz
		f = cD
		k = cB
		aR = cE
		o = al
		aS = cC
		ab = br
		goto Q
	}
	bs = al
	bt = as
	bu = br
	goto e
aa:
	aX = bE & 255
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aX != cR {
		aF = F
		cp = au
		goto T
	}
	bO = F + 1
	q = aQ
	c = bO
	ac = bO
	ad = au
	d = k
	e = o
	p = o
	l = aS
	r = ab
g:
	aY = 0
	switch ad + 2 {
	case 0, 1:
		goto ab
	case 2:
		I = c
		j = ac
		ah = e
		goto h
	case 3:
		goto ac
	default:
	}
	aZ = 2
t:
	b = ac
	s = ad
	av = aY
	ae = aY
	aw = aZ
	w = aY
i:
	switch aw {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	switch w - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
	h = b + s
	i = w
ah:
	if uint32(d) <= uint32(h) {
		goto u
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if cY != 0 {
		goto ai
	}
	ag = 1
aj:
	switch ag + 2 {
	case 0, 1:
		bX = h
		bY = ag
		bZ = i
		b0 = i
		b1 = i
		goto v
	case 2:
		goto u
	case 3:
		b2 = h
		b3 = ag
		b4 = i
		b5 = i
		b6 = i
		goto w
	default:
		b7 = h
		b8 = ag
		b9 = i
		ca = i
		cb = i
	}
ak:
	b = b7
	s = b8
	av = b9
	ae = ca
	aw = 2
	w = cb
	goto i
al:
	if au != 0 {
		goto aa
	}
	bN = F
	goto S
R:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cQ != 0 {
		goto am
	}
an:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bH == aa {
		at = f
		aW = bD
		goto x
	}
	aT = bH
	aU = f
ao:
	bI = aT & 255
	if base.B2i32(5 <= uint32(bI-9))&base.B2i32(bI != 32) != 0 {
		goto ap
	}
	aV = aU + 1
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if bJ != aa {
		aT = bJ
		aU = aV
		goto ao
	}
	at = aV
	aW = bD
x:
	if uint32(at) < uint32(k) {
		goto aq
	}
	bK = f
ar:
	bL = 255
	if aW&bL == bE&bL {
		goto as
	}
	bM = f
at:
	F = bM
	au = 1
au:
	if aR&base.B2i32(F == k) == 0 {
		goto al
	}
	goto o
am:
	bG = Fn27928(m, 0, f, k-f)
	a = m.M
	if bG != 1 {
		F = f
		au = bG
		goto au
	}
	goto an
ap:
	at = aU
	aW = aT
	goto x
aq:
	bK = at
	goto ar
as:
	bM = bK
	goto at
b:
	B = S
	U = T
j:
	switch U + 2 {
	case 0, 1:
		goto av
	case 2:
		bk = U
		goto y
	case 3:
		goto z
	default:
		co = U
	}
aw:
	C = B + co
	if uint32(d) <= uint32(C) {
		B = C
		U = 0
		goto j
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if db == 0 {
		B = C
		U = 1
		goto j
	}
	dc = Fn27928(m, 0, C, d-C)
	a = m.M
	B = C
	U = dc
	goto j
A:
	bi = aE + (c ^ -1)
	if bi != 0 {
		goto ax
	}
ay:
	S = aE
	T = 0
	z = bi + e
	A = aE
	goto b
az:
	aE = h
	goto A
aA:
	cm = base.B2i32(uint32(d) < uint32(j))
	S = j - cm
	T = 0
	z = az
	A = J - cm&base.B2i32(j == J)
	goto b
c:
	if uint32(t) <= uint32(n) {
		q = L
		c = N
		ac = n
		ad = 0
		d = t
		e = O
		p = P
		l = Q
		r = R
		goto g
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if c7 == 0 {
		q = L
		c = N
		ac = n
		ad = 1
		d = t
		e = O
		p = P
		l = Q
		r = R
		goto g
	}
	c8 = Fn27928(m, 0, n, t-n)
	a = m.M
	q = L
	c = N
	ac = n
	ad = c8
	d = t
	e = O
	p = P
	l = Q
	r = R
	goto g
h:
	if I == d {
		goto aB
	}
	bc = j - I
	if bc != 0 {
		goto aC
	}
aD:
	bd = bc + ah
	J = j
aE:
	if l != 0 {
		goto aF
	}
aG:
	az = bd + l
	if aP == 0 {
		goto aH
	}
	cd = 0
	y = Fn9249(m, aP, cd, cd, v+28)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if y == 0 {
		goto aA
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ce = c1 + q
	cf = Fn9491(m, p, ce)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn9443(m, r)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if be == 0 {
		aj = y
		goto k
	}
	cg = 0
	bf = be
	ai = cg
	K = y
	bg = cg
aI:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if c4 == 0 {
		goto aJ
	}
	ch = Fn27928(m, 0, K, bf)
	a = m.M
	switch ch + 2 {
	case 0, 1:
		goto aK
	case 2:
		ck = ai
		aD = K
		cl = bg
		goto aL
	default:
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aA = ch
	aB = c5
	aC = ai
B:
	ci = aA + K
	cj = bf - aA
	if cj != 0 {
		bf = cj
		ai = aB
		K = ci
		bg = aC
		goto aI
	}
	ck = aB
	aD = ci
	cl = aC
aL:
	switch ck&255 - 10 {
	case 0:
		goto aM
	default:
		aj = aD
	case 3:
		goto C
	}
k:
	L = ce
	N = y
	n = y
	t = aj
	O = cf + (az - p)
	P = cf
	Q = y + be - aj
	R = y
	goto c
ac:
	aZ = 1
	goto t
ab:
	aZ = 0
	goto t
D:
	bb = ay - c
	if bb != 0 {
		goto aN
	}
aO:
	I = ay
	j = ay
	ah = bb + e
	goto h
aP:
	switch i - 1 {
	case 0:
		ay = h
		goto D
	case 1:
		goto az
	default:
		I = c
		j = h
		ah = e
		goto h
	}
u:
	goto aP
w:
	b = b2
	s = b3
	av = b4
	ae = b5
	aw = 1
	w = b6
	goto i
v:
	b = bX
	s = bY
	av = bZ
	ae = b0
	aw = 0
	w = b1
	goto i
ae:
	bP = s
	a1 = av
	g = 0
	ax = b ^ -1 + d
aQ:
	af = b + g
	switch a1 - 1 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	G = af + 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aX != bR {
		goto aT
	}
	if uint32(G) < uint32(d) {
		goto aU
	}
aV:
	aE = b + g + 1
	goto A
ad:
	a0 = 0
	cS = Fn27928(m, a0, a0, a0)
	a = m.M
	b2 = b
	b3 = s
	b4 = ae
	b5 = ae
	b6 = w
	goto w
E:
	b7 = b + g + 1
	b8 = a6
	b9 = a6
	ca = a7
	cb = a7
	goto ak
F:
	bX = b + g + 1
	bY = a5
	bZ = a5
	b0 = bW
	b1 = w
	goto v
aW:
	a4 = 2
	switch H + a4 {
	case 0, 1:
		a5 = H
		bW = a4
		goto F
	case 2:
		goto aV
	default:
		a6 = H
		a7 = a4
		goto E
	}
aX:
	goto aW
G:
	bV = 1
	bP = bT
	a1 = bU
	g = g + bV
	ax = ax - bV
	goto aQ
aU:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cW != 0 {
		goto aY
	}
	H = 1
aZ:
	if H != 1 {
		goto aX
	}
	bT = H
	bU = 2
	goto G
H:
	ay = b + g + 1
	goto D
a0:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cU != 0 {
		goto a1
	}
	x = 1
a2:
	if x == 1 {
		goto a3
	}
	bS = 1
	switch x + 2 {
	case 0, 1:
		a5 = x
		bW = bS
		goto F
	case 2:
		goto H
	default:
		a6 = x
		a7 = bS
		goto E
	}
aR:
	L = q
	N = c
	n = b + g + 1
	t = d
	O = e
	P = p
	Q = l
	R = r
	goto c
aS:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aX != cT {
		goto a4
	}
	a3 = b - c + g
	if a3 != 0 {
		goto a5
	}
a6:
	bQ = b + g + 1
	L = q
	N = bQ
	n = bQ
	t = d
	O = a3 + e
	P = p
	Q = l
	R = r
	goto c
a4:
	a2 = b - c + g - 1
	if a2 != 0 {
		goto a7
	}
a8:
	S = af
	T = bP
	z = a2 + e
	A = af
	goto b
a7:
	base.MemoryCopy(m, e, c, a2)
	goto a8
a5:
	base.MemoryCopy(m, e, c, a3)
	goto a6
aT:
	if bF == -1 {
		goto I
	}
	if bF != base.I32_extend8_s(bR) {
		goto I
	}
	if uint32(G) < uint32(d) {
		goto a0
	}
	goto H
I:
	h = b + g + 1
	i = a1
	goto ah
a1:
	cV = Fn27928(m, 0, G, ax)
	a = m.M
	x = cV
	goto a2
a3:
	bT = x
	bU = x
	goto G
aY:
	cX = Fn27928(m, 0, G, ax)
	a = m.M
	H = cX
	goto aZ
af:
	a9 = b + s
	ba = a9 - c
	if ba != 0 {
		goto a9
	}
ba:
	L = q
	N = a9
	n = a9
	t = d
	O = ba + e
	P = p
	Q = l
	R = r
	goto c
ag:
	a8 = b + (c ^ -1)
	if a8 != 0 {
		goto bb
	}
bc:
	S = b
	T = s
	z = a8 + e
	A = b
	goto b
bb:
	base.MemoryCopy(m, e, c, a8)
	goto bc
a9:
	base.MemoryCopy(m, e, c, ba)
	goto ba
ai:
	cZ = Fn27928(m, 0, h, d-h)
	a = m.M
	ag = cZ
	goto aj
aN:
	base.MemoryCopy(m, e, c, bb)
	goto aO
aB:
	bd = ah
	J = I
	goto aE
aC:
	base.MemoryCopy(m, ah, I, bc)
	goto aD
aF:
	base.MemoryCopy(m, bd, d, l)
	goto aG
aH:
	cc = 0
	if uint32(j) <= uint32(d) {
		S = j
		T = cc
		z = az
		A = J
		goto b
	}
	S = j - 1
	T = cc
	z = az
	A = J - base.B2i32(j == J)
	goto b
aJ:
	aA = 1
	aB = 0
	aC = ai
	goto B
aK:
	bh = 0
	c6 = Fn27928(m, bh, bh, bh)
	a = m.M
	aA = 1
	aB = ai
	aC = bg
	goto B
C:
	aj = aD - 1
	goto k
aM:
	if cl&255 != 13 {
		goto C
	}
	aj = aD - 2
	goto k
ax:
	base.MemoryCopy(m, e, c, bi)
	goto ay
bd:
	bl = B - A
	if bl != 0 {
		goto be
	}
bf:
	cz = q
	cA = bk
	bq = z + bl
	cB = d
	al = p
	cC = l
	br = r
	cD = B + bk
	goto s
y:
	goto bd
z:
	cn = 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if da == aa {
		bk = cn
		goto y
	}
	co = cn
	goto aw
av:
	bj = 0
	c9 = Fn27928(m, bj, bj, bj)
	a = m.M
	goto z
be:
	base.MemoryCopy(m, z, A, bl)
	goto bf
bg:
	aG = u - aF
	if aG != 0 {
		goto bh
	}
bi:
	if aG == 0 {
		aL = o
		goto l
	}
	ct = 0
	W = o
	bn = aG
	bo = ct
	ak = ct
bj:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dh == 0 {
		goto bk
	}
	cu = Fn27928(m, 0, W, bn)
	a = m.M
	switch cu + 2 {
	case 0, 1:
		goto bl
	case 2:
		aK = W
		cx = bo
		cy = ak
		goto bm
	default:
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aH = cu
	aI = ak
	aJ = di
J:
	cv = aH + W
	cw = bn - aH
	if cw != 0 {
		W = cv
		bn = cw
		bo = aI
		ak = aJ
		goto bj
	}
	aK = cv
	cx = aI
	cy = aJ
bm:
	switch cy&255 - 10 {
	case 0:
		goto bn
	default:
		aL = aK
	case 3:
		goto K
	}
l:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	cz = aQ
	cA = cs
	bq = aL
	cB = k
	al = o
	cC = aS
	br = ab
	cD = u + base.B2i32(dk == aa)
	goto s
p:
	goto bg
q:
	cq = 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if de == aa {
		cs = cq
		goto p
	}
	cr = cq
	goto V
U:
	bm = 0
	dd = Fn27928(m, bm, bm, bm)
	a = m.M
	goto q
bh:
	base.MemoryCopy(m, o, aF, aG)
	goto bi
bk:
	aH = 1
	aI = ak
	aJ = 0
	goto J
bl:
	bp = 0
	dj = Fn27928(m, bp, bp, bp)
	a = m.M
	aH = 1
	aI = bo
	aJ = ak
	goto J
K:
	aL = aK - 1
	goto l
bn:
	if cx&255 != 13 {
		goto K
	}
	aL = aK - 2
	goto l
Y:
	base.MemoryCopy(m, cF, al, am)
	goto Z
W:
	Fn9443(m, bu)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto r
	goto r
}
func Fn7525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, a2, b, ae, a3, a4, af, a5, t, a6, a7, i, a8, u, v, w int32
	var x, ag, ah, a9, ba, bb, ai, bc, y, aj, ak, al, am, bd, z, an int32
	var be, bf, e, bg, bh, A, bi, ao, ap, B, C, aq, bj, ar, bk, as int32
	var D, at, E, k, au, av, aw, bl, bm, bn, bo, l, c, bp, bq, br int32
	var bs, bt, j, bu, n, bv, bw, bx, by, bz, bA, bB, bC, ax, bD, F int32
	var bE, ay, bF, az, bG, bH, aA, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, aB, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, G int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var aC, aD, H, o, aE, I, p, g, aF, aG, J, cl, K, cm, aH, aI int32
	var cn, aJ, L, aK, aL, N, co, O, P, Q, R, aM, aN, cp, cq, cr int32
	var cs, aO, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, aP, cD, q, cE int32
	var S, r, aQ, T, s, h, aR, aS, U, cF, V, cG, aT, aU, cH, aV int32
	var W, aW, aX, X, cI, Y, Z, aa, ab, aY, aZ, cJ, cK, a0, cL, cM int32
	var cN, ac, cO, cP, a1, cQ, cR, ad, cS, cT, cU, cV, f int32
	_, _, _, _, _, _, _, _, _ = bG, bS, ca, cd, cf, ch, cr, cM, cU
	d = 0
	a2 = m.G0
	b = a2 - 624
	m.G0 = b
	ae = 8625881
	if l3 == d {
		i = d
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a4 = Fn28022(m, ae)
	a = m.M
	af = Fn11258(m, a3, ae, a4)
	a = m.M
	if af == 0 {
		i = d
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(af)))
	t = Fn11258(m, a5, 8512929, 16)
	a = m.M
	if t == 0 {
		i = d
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	switch a6 - 1 {
	case 0:
		i = d
		goto d
	default:
		u = d
	case 5:
		goto z
	}
A:
	if u == 0 {
		goto B
	}
	bf = Fn28022(m, l1)
	a = m.M
	e = Fn8080(m, u, l1, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if e == 0 {
		f = d
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bh == 0 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == 0 {
		k = d
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if bi != 4 {
		k = d
		goto l
	}
	ao = A + 16
	ap = 8522862
	if ao == ap {
		goto D
	}
	B = ao
	C = ap
	aq = 4
E:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[49]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[49]))))
	if ar == as {
		goto F
	}
	E = ar - as
m:
	k = base.B2i32(E == 0)
l:
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if au == 0 {
		goto G
	}
	aw = au
H:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = Fn11852(m, b+108, 0, 8953794, b+96)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l = 0
	c = Fn9281(m, bo, bm, 8, 2, l, l, l3, l, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9443(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if c != 0 {
		goto I
	}
J:
	Fn8081(m, e)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	f = d
c:
	m.G0 = b + 624
	return f
d:
	a8 = Fn8079(m, i)
	a = m.M
	u = a8
	goto A
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	i = a7
	goto d
B:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[50]))
	if w == v {
		z = v
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ag == 1 {
		am = x
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+24)))
	if a9&252 == 204 {
		goto K
	}
	y = x
	aj = ag
L:
	switch aj - 1 {
	case 0:
		am = y
		goto o
	case 1:
		goto M
	default:
		z = v
	}
n:
	an = z
N:
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	Fn11882(m, 8646875, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = d
	goto c
o:
	bd = *(*int32)(unsafe.Add(a, uint32(am)+8))
	z = bd + 16
	goto n
M:
	ak = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ak != 0 {
		goto O
	}
	al = 8676233
P:
	an = al
	goto N
K:
	ba = *(*int32)(unsafe.Add(a, _consts[51]))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ba+bb<<2)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	y = ai
	aj = bc
	goto L
O:
	al = ak + 16
	goto P
a:
	return 0
C:
	if l5 == 0 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	f = d
	goto c
D:
	E = 0
	goto m
Q:
	E = 0
	goto m
F:
	D = 1
	at = aq - D
	if at != 0 {
		B = B + D
		C = C + D
		aq = at
		goto E
	}
	goto Q
G:
	av = 21
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	aw = av
	goto H
b:
	Fn8081(m, e)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn9235(m, c, 3)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	f = 0
	goto c
p:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if H != 0 {
		goto R
	}
	cr = Fn9245(m, c, 9351179, 16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
S:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(aO)
	ct = Fn9249(m, c, b+112, 511, aO)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		goto b
	}
T:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((cv-48)&255) {
		goto g
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((cw-48)&255) {
		goto g
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((cx-48)&255) {
		goto g
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if cy == 32 {
		goto U
	}
g:
	cz = Fn9249(m, c, b+112, 511, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto T
	}
	goto b
V:
	cd = Fn9245(m, c, 9352294, 8)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn7527(m, c, b+112)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn9245(m, c, 9352044, 8)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn7527(m, c, b+112)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aC = G
	aD = base.B2i32(G != 0) | base.B2i32(uint32(cj-200) < 100)
	goto p
I:
	Fn9270(m, c, l3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if l3 == 0 {
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bt == 0 {
		goto q
	}
	j = 0
	Fn9239(m, l3, 2, j, j, j, j, j)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
q:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(n)
	bv = Fn9249(m, c, b+112, 511, n)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		F = n
		goto r
	}
W:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((bx-48)&255) {
		goto h
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((by-48)&255) {
		goto h
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((bz-48)&255) {
		goto h
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if bA == 32 {
		goto X
	}
h:
	bB = Fn9249(m, c, b+112, 511, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto W
	}
	F = n
r:
	if l3 == 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bE == 0 {
		goto b
	}
	ay = 0
	Fn9239(m, l3, 9, 2, b+112, F, ay, ay)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
Y:
	az = 0
	if k == az {
		aC = d
		aD = az
		goto p
	}
	bG = Fn9245(m, c, 9352033, 10)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(aA)
	bI = Fn9249(m, c, b+112, 511, aA)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto s
	}
Z:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((bK-48)&255) {
		goto i
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((bL-48)&255) {
		goto i
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((bM-48)&255) {
		goto i
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if bN == 32 {
		goto aa
	}
i:
	bO = Fn9249(m, c, b+112, 511, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto Z
	}
s:
	bS = Fn9245(m, c, 9352069, 10)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(aB)
	bU = Fn9249(m, c, b+112, 511, aB)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto t
	}
ab:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((bW-48)&255) {
		goto j
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((bX-48)&255) {
		goto j
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((bY-48)&255) {
		goto j
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if bZ == 32 {
		goto ac
	}
j:
	b0 = Fn9249(m, c, b+112, 511, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto ab
	}
t:
	Fn9222(m, l0, l3, l2, 56, 9225661, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
X:
	ax = Fn28007(m, b+112, 0, 10)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if 4294967195 < uint32(ax-300) {
		goto Y
	}
	F = ax
	goto r
u:
	b5 = Fn9282(m, c, 57, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if 0 <= b5 {
		goto ad
	}
ae:
	Fn9222(m, l0, l3, l2, 56, 8855105, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn9235(m, c, 3)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto J
aa:
	bQ = Fn28007(m, b+112, 0, 10)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 234 {
		G = d
		goto u
	}
	goto s
ac:
	b2 = Fn28007(m, b+112, 0, 10)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 334 {
		G = c
		goto u
	}
	goto t
ad:
	b7 = Fn9283(m, c, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if 0 <= b7 {
		goto V
	}
	goto ae
R:
	o = H + 16
	aE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aE != 0 {
		goto af
	}
	N = o
ag:
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(co)
	O = N - o
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = O
	if O == 0 {
		goto v
	}
	Q = P + 16
	R = Q
ah:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if base.B2i32(aM == 127)|base.B2i32(uint32(aM) < 32) == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	Fn9222(m, l0, l3, l2, 66, 8566701, b+80)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto b
af:
	I = aE
	p = o
	g = o
aj:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aG = I - 1
	if uint32(aG) < 2 {
		goto e
	}
	if aF != 37 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	cl = Fn27872(m, J)
	a = m.M
	if cl == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	cm = Fn27872(m, K)
	a = m.M
	if cm == 0 {
		goto e
	}
	aH = 6
	aI = 9
	cn = int32(uint32(K)>>(uint(aH)%32))*aI + (K&15 | (int32(uint32(J)>>(uint(aH)%32))*aI+J)<<4)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cn)
	aJ = g + 2
	L = I - 3
ak:
	aK = 1
	aL = p + aK
	if L != 0 {
		I = L
		p = aL
		g = aJ + aK
		goto aj
	}
	N = aL
	goto ag
e:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aF)
	aJ = g
	L = aG
	goto ak
v:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	Fn9252(m, c, 9351940, b - -64)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto S
ai:
	aN = R + 1
	if uint32(aN) < uint32(Q+O) {
		R = aN
		goto ah
	}
	goto v
U:
	cB = Fn28007(m, b+112, 0, 10)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aP = cB - 300
	if uint32(aP) <= 99 {
		goto al
	}
	if uint32(aP) < 4294967196 {
		goto b
	}
k:
	if l6 != 0 {
		goto am
	}
an:
	if l7 != 0 {
		goto ao
	}
ap:
	if l4 != 0 {
		goto aq
	}
ar:
	if l5 != 0 {
		goto as
	}
at:
	f = c
	goto c
al:
	if l3 == 0 {
		goto w
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cD == 0 {
		goto w
	}
	q = 0
	Fn9239(m, l3, 3, q, b+112, q, q, q)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
w:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if S != 0 {
		goto au
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[52]))
	if a0 != 0 {
		goto av
	}
	cM = Fn9245(m, c, 9351162, 16)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
x:
	ac = Fn7527(m, c, b+112)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if uint32(ac-300) <= 4294967195 {
		goto aw
	}
	if l3 == 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cR == 0 {
		goto k
	}
	ad = 0
	Fn9239(m, l3, 10, ad, b+112, ac, ad, ad)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto k
au:
	r = S + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if aQ != 0 {
		goto ax
	}
	X = r
ay:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(cI)
	Y = X - r
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = Y
	if Y == 0 {
		goto y
	}
	aa = Z + 16
	ab = aa
az:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(aY == 127)|base.B2i32(uint32(aY) < 32) == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9222(m, l0, l3, l2, 66, 8568619, b+48)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
ax:
	T = aQ
	s = r
	h = r
aB:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aS = T - 1
	if uint32(aS) < 2 {
		goto f
	}
	if aR != 37 {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cF = Fn27872(m, U)
	a = m.M
	if cF == 0 {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	cG = Fn27872(m, V)
	a = m.M
	if cG == 0 {
		goto f
	}
	aT = 6
	aU = 9
	cH = int32(uint32(V)>>(uint(aT)%32))*aU + (V&15 | (int32(uint32(U)>>(uint(aT)%32))*aU+U)<<4)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(cH)
	aV = h + 2
	W = T - 3
aC:
	aW = 1
	aX = s + aW
	if W != 0 {
		T = W
		s = aX
		h = aV + aW
		goto aB
	}
	X = aX
	goto ay
f:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aR)
	aV = h
	W = aS
	goto aC
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn9252(m, c, 9351918, b+32)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto x
aA:
	aZ = ab + 1
	if uint32(aZ) < uint32(aa+Y) {
		ab = aZ
		goto az
	}
	goto y
av:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	Fn9252(m, c, 9351918, b+16)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto x
aw:
	if l3 == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cP == 0 {
		goto b
	}
	a1 = 0
	Fn9239(m, l3, 10, 2, b+112, ac, a1, a1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(l6))) = k
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(l7))) = aD
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aC
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	goto at
}
func Fn7730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a9, ba, bb, bc, b, a0, d, e, I, aY, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, aK, f int32
	var g, aL, h, aM, i, j, k, l, n, o, p, q, r, s, ae, t int32
	var u, aN, v, aO, w, aP, x, y, z, A, B, C, D, E, F, G int32
	var H, af, aQ, a1, ag, ah, aR, ai, aj, aS, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, c, aT, ax, aU, ay, aV, az, aW, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aX, aZ, a2, a3, a4, a5, a6 int32
	var a7, a8 int32
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = l1
	a0 = l2
	d = bb
	e = ba
	I = a9
	aY = bc
	for {
		J = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = J
		K = 4
		L = *(*int32)(unsafe.Add(a, uint32(b+K)))
		*(*int32)(unsafe.Add(a, uint32(l0)+92)) = L
		N = *(*int32)(unsafe.Add(a, uint32(b+8)))
		*(*int32)(unsafe.Add(a, uint32(l0)+96)) = N
		O = 12
		P = *(*int32)(unsafe.Add(a, uint32(b+O)))
		*(*int32)(unsafe.Add(a, uint32(l0)+100)) = P
		Q = 16
		R = *(*int32)(unsafe.Add(a, uint32(b+Q)))
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = R
		S = 20
		T = *(*int32)(unsafe.Add(a, uint32(b+S)))
		*(*int32)(unsafe.Add(a, uint32(l0)+108)) = T
		U = *(*int32)(unsafe.Add(a, uint32(b+24)))
		*(*int32)(unsafe.Add(a, uint32(l0)+112)) = U
		V = *(*int32)(unsafe.Add(a, uint32(b+28)))
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = V
		W = *(*int32)(unsafe.Add(a, uint32(b+32)))
		*(*int32)(unsafe.Add(a, uint32(l0)+120)) = W
		X = *(*int32)(unsafe.Add(a, uint32(b+36)))
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = X
		Y = *(*int32)(unsafe.Add(a, uint32(b+40)))
		*(*int32)(unsafe.Add(a, uint32(l0)+128)) = Y
		Z = *(*int32)(unsafe.Add(a, uint32(b+44)))
		*(*int32)(unsafe.Add(a, uint32(l0)+132)) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(b+48)))
		*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aa
		ab = *(*int32)(unsafe.Add(a, uint32(b+52)))
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = ab
		ac = *(*int32)(unsafe.Add(a, uint32(b+56)))
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = ac
		ad = *(*int32)(unsafe.Add(a, uint32(b+60)))
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ad
		aK = 7
		f = base.I32_rotl(J+(aY+(d&(e^I)^I))-680876936, aK) + d
		g = base.I32_rotl(I+L+(f&(d^e)^e)-389564586, O) + f
		aL = 17
		h = base.I32_rotl(e+N+(g&(f^d)^d)+606105819, aL) + g
		aM = 22
		i = base.I32_rotl(d+P+(h&(f^g)^f)-1044525330, aM) + h
		j = base.I32_rotl(f+R+(i&(g^h)^g)-176418897, aK) + i
		k = base.I32_rotl(g+T+(j&(i^h)^h)+1200080426, O) + j
		l = base.I32_rotl(U+h+(k&(i^j)^i)-1473231341, aL) + k
		n = base.I32_rotl(i+V+(l&(j^k)^j)-45705983, aM) + l
		o = base.I32_rotl(j+W+(n&(k^l)^k)+1770035416, aK) + n
		p = base.I32_rotl(k+X+(o&(n^l)^l)-1958414417, O) + o
		q = base.I32_rotl(Y+l+(p&(n^o)^n)-42063, aL) + p
		r = base.I32_rotl(n+Z+(q&(o^p)^o)-1990404162, aM) + q
		s = base.I32_rotl(o+aa+(r&(p^q)^p)+1804603682, aK) + r
		ae = base.I32_rotl(p+ab+(s&(r^q)^q)-40341101, O) + s
		t = base.I32_rotl(ac+q+(ae&(r^s)^r)-1502002290, aL) + ae
		u = base.I32_rotl(r+ad+(t&(s^ae)^s)+1236535329, aM) + t
		aN = 5
		v = base.I32_rotl(s+L+((u^t)&ae^t)-165796510, aN) + u
		aO = 9
		w = base.I32_rotl(ae+U+((v^u)&t^u)-1069501632, aO) + v
		aP = 14
		x = base.I32_rotl(Z+t+((w^v)&u^v)+643717713, aP) + w
		y = base.I32_rotl(u+J+((w^x)&v^w)-373897302, S) + x
		z = base.I32_rotl(v+T+((y^x)&w^x)-701558691, aN) + y
		A = base.I32_rotl(w+Y+((z^y)&x^y)+38016083, aO) + z
		B = base.I32_rotl(ad+x+((A^z)&y^z)-660478335, aP) + A
		C = base.I32_rotl(y+R+((A^B)&z^A)-405537848, S) + B
		D = base.I32_rotl(z+X+((C^B)&A^B)+568446438, aN) + C
		E = base.I32_rotl(A+ac+((D^C)&B^C)-1019803690, aO) + D
		F = base.I32_rotl(P+B+((E^D)&C^D)-187363961, aP) + E
		G = base.I32_rotl(C+W+((E^F)&D^E)+1163531501, S) + F
		H = base.I32_rotl(D+ab+((G^F)&E^F)-1444681467, aN) + G
		af = base.I32_rotl(E+N+((H^G)&F^G)-51403784, aO) + H
		aQ = base.I32_rotl(V+F+((af^H)&G^H)+1735328473, aP) + af
		a1 = af ^ aQ
		ag = base.I32_rotl(G+aa+(H&a1^af)-1926607734, S) + aQ
		ah = base.I32_rotl(H+T+(a1^ag)-378558, K) + ag
		aR = 11
		ai = base.I32_rotl(af+W+(ag^aQ^ah)-2022574463, aR) + ah
		aj = base.I32_rotl(Z+aQ+(ah^ag^ai)+1839030562, Q) + ai
		aS = 23
		ak = base.I32_rotl(ag+ac+(ah^ai^aj)-35309556, aS) + aj
		al = base.I32_rotl(ah+L+(ak^(ai^aj))-1530992060, K) + ak
		am = base.I32_rotl(ai+R+(ak^aj^al)+1272893353, aR) + al
		an = base.I32_rotl(V+aj+(al^ak^am)-155497632, Q) + am
		ao = base.I32_rotl(ak+Y+(al^am^an)-1094730640, aS) + an
		ap = base.I32_rotl(al+ab+(ao^(am^an))+681279174, K) + ao
		aq = base.I32_rotl(am+J+(ao^an^ap)-358537222, aR) + ap
		ar = base.I32_rotl(P+an+(ap^ao^aq)-722521979, Q) + aq
		as = base.I32_rotl(ao+U+(ap^aq^ar)+76029189, aS) + ar
		at = base.I32_rotl(ap+X+(as^(aq^ar))-640364487, K) + as
		au = base.I32_rotl(aq+aa+(as^ar^at)-421815835, aR) + at
		av = base.I32_rotl(ad+ar+(at^as^au)+530742520, Q) + au
		aw = base.I32_rotl(as+N+(at^au^av)-995338651, aS) + av
		c = -1
		aT = 6
		ax = base.I32_rotl(at+J+(aw|(au^c)^av)-198630844, aT) + aw
		aU = 10
		ay = base.I32_rotl(au+V+(ax|(av^c)^aw)+1126891415, aU) + ax
		aV = 15
		az = base.I32_rotl(ac+av+(ay|(aw^c)^ax)-1416354905, aV) + ay
		aW = 21
		aA = base.I32_rotl(aw+T+(az|(ax^c)^ay)-57434055, aW) + az
		aB = base.I32_rotl(ax+aa+(aA|(ay^c)^az)+1700485571, aT) + aA
		aC = base.I32_rotl(ay+P+(aB|(az^c)^aA)-1894986606, aU) + aB
		aD = base.I32_rotl(Y+az+(aC|(aA^c)^aB)-1051523, aV) + aC
		aE = base.I32_rotl(aA+L+(aD|(aB^c)^aC)-2054922799, aW) + aD
		aF = base.I32_rotl(aB+W+(aE|(aC^c)^aD)+1873313359, aT) + aE
		aG = base.I32_rotl(aC+ad+(aF|(aD^c)^aE)-30611744, aU) + aF
		aH = base.I32_rotl(U+aD+(aG|(aE^c)^aF)-1560198380, aV) + aG
		aI = base.I32_rotl(aE+ab+(aH|(aF^c)^aG)+1309151649, aW) + aH
		aJ = base.I32_rotl(aF+R+(aI|(aG^c)^aH)-145523070, aT) + aI
		aX = base.I32_rotl(aG+Z+(aJ|(aH^c)^aI)-1120210379, aU) + aJ
		aZ = base.I32_rotl(N+aH+(aX|(aI^c)^aJ)+718787259, aV) + aX
		a2 = d + aZ + base.I32_rotl(aI+X+(aZ|(aJ^c)^aX)-343485551, aW)
		a3 = aZ + e
		a4 = aX + I
		a5 = aJ + aY
		a6 = -64
		a7 = b - a6
		a8 = a0 + a6
		if a8 != 0 {
			b = a7
			a0 = a8
			d = a2
			e = a3
			I = a4
			aY = a5
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a5
	return a7
}
func Fn9371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[53]))
	E = Fn27978(m, 9007855, 2, 1, b)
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
	I = Fn27978(m, 8771791, 5, 1, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l0&33554432 == 0 {
		goto E
	}
	K = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
F:
	N = Fn27978(m, 8884341, 3, 1, b)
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
	X = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
I:
	Z = Fn27978(m, 8688432, 3, 1, b)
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
	ar = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
P:
	at = Fn27978(m, 8800673, 5, 1, b)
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
	aH = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
S:
	aJ = Fn27978(m, 8836470, 6, 1, b)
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
	aP = Fn27978(m, 9299655, 2, 1, b)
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
	aV = Fn27978(m, 9294801, 7, 1, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	bd = Fn27978(m, 8414685, 5, 1, b)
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
	bf = Fn27978(m, 9007855, 2, 1, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if z == 0 {
		goto ac
	}
	bh = Fn27978(m, 8751914, 4, 1, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if o == 0 {
		goto m
	}
	bj = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
ad:
	bl = Fn27978(m, 8758555, 6, 1, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
m:
	bn = Fn27970(m, 93, b)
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
	bp = Fn27978(m, 9007830, 5, 1, b)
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
	bt = Fn27978(m, 8710982, 4, 1, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if l0&4096 == 0 {
		goto ag
	}
	bv = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
ah:
	bx = Fn27978(m, 8800673, 5, 1, b)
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
	bH = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
ak:
	bJ = Fn27978(m, 8836470, 6, 1, b)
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
	bP = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
an:
	bR = Fn27978(m, 8414685, 5, 1, b)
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
	bX = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
aq:
	bZ = Fn27978(m, 8869551, 8, 1, b)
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
	b5 = Fn27970(m, 93, b)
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
	b9 = Fn27978(m, 8492322, 6, 1, b)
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
	C = 9234928
ay:
	cc = Fn27967(m, b, C, d)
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
	cg = Fn27978(m, 8869551, 8, 1, b)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
b:
	ci = Fn27970(m, 93, b)
	a = m.M
	cj = m.ExcPending
	if cj == 0 {
		m.G0 = d + 48
		return
	}
a:
	return
B:
	G = Fn27970(m, 33, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto C
u:
	R = Fn27978(m, 8771772, 3, 1, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
g:
	P = Fn27978(m, 9299655, 2, 1, b)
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
	V = Fn27978(m, 9202213, 3, 1, b)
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
	T = Fn27978(m, 9299655, 2, 1, b)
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
	ad = Fn27978(m, 8514011, 5, 1, b)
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
	ah = Fn27967(m, b, 9234928, d+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
aC:
	ab = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto aD
aE:
	v = 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u + v
	af = Fn27967(m, b, 9235126, d+v)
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
	al = Fn27978(m, 8400895, 3, 1, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
aF:
	aj = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto aG
v:
	aB = Fn27978(m, 8705109, 4, 1, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto i
w:
	az = Fn27978(m, 9299655, 2, 1, b)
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
	ax = Fn27978(m, 8780740, 4, 1, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto i
y:
	av = Fn27978(m, 9299655, 2, 1, b)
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
	ap = Fn27978(m, 8710982, 4, 1, b)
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
	an = Fn27978(m, 9299655, 2, 1, b)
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
	aF = Fn27978(m, 8751914, 4, 1, b)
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
	aD = Fn27978(m, 9299655, 2, 1, b)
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
	aN = Fn27978(m, 8758555, 6, 1, b)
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
	aL = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto aM
X:
	aR = Fn27970(m, 33, b)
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
	aX = Fn27978(m, 9293836, 5, 1, b)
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
	aT = Fn27978(m, 9291759, 6, 1, b)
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
	aZ = Fn27970(m, 91, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if l0&536870912 == 0 {
		goto aO
	}
	a1 = Fn27978(m, 8392109, 5, 1, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l0&2097152 == 0 {
		goto aP
	}
	a3 = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
aQ:
	a5 = Fn27978(m, 8930904, 6, 1, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
aR:
	a7 = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
aS:
	a9 = Fn27978(m, 8741141, 4, 1, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
f:
	bb = Fn27978(m, 9295062, 2, 1, b)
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
	br = Fn27978(m, 8400895, 3, 1, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto as
A:
	bB = Fn27978(m, 8780740, 4, 1, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto o
n:
	bz = Fn27978(m, 9299655, 2, 1, b)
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
	bF = Fn27978(m, 8751914, 4, 1, b)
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
	bD = Fn27978(m, 9299655, 2, 1, b)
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
	bN = Fn27978(m, 8758555, 6, 1, b)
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
	bL = Fn27978(m, 9299655, 2, 1, b)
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
	bV = Fn27978(m, 8492322, 6, 1, b)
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
	bT = Fn27978(m, 9299655, 2, 1, b)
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
	b3 = Fn27978(m, 8771772, 3, 1, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto au
aZ:
	b1 = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto a0
av:
	b7 = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aw
ax:
	C = 9235126
	goto ay
az:
	ce = Fn27978(m, 9299655, 2, 1, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn9609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cN = *(*int32)(unsafe.Add(a, _consts[39]))
	if l2 != 0 {
		goto B
	}
	J = cN
C:
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	cP = *(*int32)(unsafe.Add(a, _consts[55]))
	cQ = *(*int32)(unsafe.Add(a, _consts[56]))
	ab = aZ
	e = l1
	ac = aa
D:
	cR = Fn28022(m, ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ae != 0 {
		goto E
	}
	a0 = ab
	a1 = 0
F:
	cX = *(*int32)(unsafe.Add(a, _consts[57]))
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
	c0 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if c0 != 1 {
		ai = 0
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[58]))
	af = c1 << 2
	L = (af + 7) & -8
	A = *(*int32)(unsafe.Add(a, _consts[59]))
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
	p = Fn9490(m, ah)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = A
	*(*int32)(unsafe.Add(a, _consts[59])) = p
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
	Fn11872(m, o, 8788746, c+112)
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
	bp = 9357320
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
	Fn11872(m, 32, 9253710, c+80)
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
	bA = 9357320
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
	Fn11872(m, o, 8493415, c+32)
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
	dA = Fn11712(m, K, cM)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, _consts[60]))
	d = m.T0[dC].(func(*base.Module, int32) int32)(m, dA)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	b = Fn9441(m, 92)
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
	dG = Fn11291(m, J, d, c+144)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		goto T
	}
	Fn28045(m, b)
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
	Fn9443(m, d)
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
	dK = Fn28022(m, az)
	a = m.M
	dL = Fn11257(m, J, az, dK)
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
	Fn9610(m, l1, ac, J)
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
	cS = Fn28022(m, ae)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, _consts[57]))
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
	ca = Fn9441(m, aN*20)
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
	Fn9611(m, aQ, aP, base.B2i32(aO == 0), 1)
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
	Fn9443(m, d)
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
	Fn11874(m, 16, 8816631, c+96)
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
	bf = 8771016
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
	c7 = Fn27873(m, E)
	a = m.M
	c8 = Fn27873(m, ao)
	a = m.M
	if c7 == c8 {
		goto u
	}
	O = D
	P = E
i:
	c9 = Fn27873(m, P)
	a = m.M
	da = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	db = Fn27873(m, da)
	a = m.M
	if c9-db == 0 {
		goto s
	}
	bk = 8463135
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
	dc = Fn27873(m, G)
	a = m.M
	dd = Fn27873(m, ar)
	a = m.M
	if dc == dd {
		goto v
	}
	Q = F
	R = G
j:
	de = Fn27873(m, R)
	a = m.M
	df = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	dg = Fn27873(m, df)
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
	bq = 9159636
	br = dh + 16
	goto P
w:
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dx
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	Fn11872(m, o, 8653244, c)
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
	bI = 9159636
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
	bH = 9357320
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
	Fn11872(m, o, 9253976, c+48)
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
	bt = 8754923
	if bs == bt {
		goto aB
	}
	at = bs
	au = bt
	bu = 10
aC:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[49]))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[49]))))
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
	Fn11872(m, 32, 8811942, c - -64)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	by = 0
	r = g | 8192
	s = by
	t = 23137664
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
	bC = 9159636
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
	Fn28045(m, d)
	a = m.M
	goto f
W:
	bN = 9357320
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
	Fn11872(m, o, 8558928, c+16)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto X
aH:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bO = dN + 16
	bP = 9159636
	goto aI
Z:
	bS = *(*int32)(unsafe.Add(a, _consts[61]))
	bT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bT != 0 {
		goto aJ
	}
	b0 = bS
aK:
	b1 = b0 << 2
	d6 = *(*int32)(unsafe.Add(a, _consts[62]))
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b1+d6))) = b2
	d7 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(d7+b1))) = b2
	goto aa
aJ:
	dR = *(*int32)(unsafe.Add(a, _consts[63]))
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
	d4 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(bX+d4))) = bV
	aG = aF + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = aG
	d5 = *(*int32)(unsafe.Add(a, _consts[51]))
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
	*(*int32)(unsafe.Add(a, _consts[63])) = aE
	dS = 25641960
	dT = *(*int32)(unsafe.Add(a, _consts[62]))
	dU = Fn9497(m, dT, aE<<2|4)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = dU
	dW = 25641964
	dX = *(*int32)(unsafe.Add(a, _consts[51]))
	dY = *(*int32)(unsafe.Add(a, _consts[63]))
	dZ = Fn9497(m, dX, dY<<2+4)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = dZ
	d1 = *(*int32)(unsafe.Add(a, _consts[61]))
	d2 = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn9612(m, l0, b, d, 16)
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
	Fn28045(m, d)
	a = m.M
	goto h
}
func Fn9937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	D = *(*int32)(unsafe.Add(a, _consts[64]))
	ae = *(*int32)(unsafe.Add(a, uint32(D)+64))
	E = ae - 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if af == 3 {
		goto m
	}
	Q = 0
	A = Fn9944(m, l1, l2, b+24, Q, Q, Q)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if bV&2 != 0 {
		goto n
	}
o:
	b0 = *(*int32)(unsafe.Add(a, _consts[64]))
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
	aS = *(*int32)(unsafe.Add(a, _consts[65]))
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
	b6 = *(*int32)(unsafe.Add(a, _consts[66]))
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
	u = *(*int32)(unsafe.Add(a, _consts[64]))
	U = *(*int32)(unsafe.Add(a, uint32(u)+64))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = U + 1
	V = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(U) < uint32(V) {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = V << 2
	cb = *(*int32)(unsafe.Add(a, uint32(u)+68))
	a2 = Fn9491(m, cb, V*112)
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
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if cg&2 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[64]))
	W = *(*int32)(unsafe.Add(a, uint32(v)+64))
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = W + 1
	X = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(W) < uint32(X) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = X << 2
	ci = *(*int32)(unsafe.Add(a, uint32(v)+68))
	a9 = Fn9491(m, ci, X*112)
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
	ck = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ck
c:
	m.G0 = b + 48
	return base.B2i32(af == 3)
h:
	cn = *(*int32)(unsafe.Add(a, _consts[60]))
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
	Fn11874(m, 64, 8666541, 0)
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
	I = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(y) < uint32(I) {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = I << 2
	bv = *(*int32)(unsafe.Add(a, uint32(k)+68))
	aj = Fn9491(m, bv, I*112)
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
	bx = *(*int32)(unsafe.Add(a, _consts[45]))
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
	ap = *(*int32)(unsafe.Add(a, _consts[64]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(ap)+56)) = aq + 4
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	z = Fn9944(m, H, l2, b+47, 1, b+46, b+24)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[64]))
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
	L = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(K) < uint32(L) {
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = L << 2
	bI = *(*int32)(unsafe.Add(a, uint32(h)+68))
	aw = Fn9491(m, bI, L*112)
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
	ay = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	if l0 != 0 {
		goto Q
	}
	aC = ay
R:
	i = *(*int32)(unsafe.Add(a, _consts[64]))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = aD + 8
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD | bG
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = 9357320
	l = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l == 0 {
		goto S
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	if bN&64 != 0 {
		goto T
	}
	N = 9258070
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aF == 0 {
		goto U
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG == 0 {
		goto V
	}
	bO = *(*int32)(unsafe.Add(a, _consts[68]))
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
	aH = Fn11854(m, 0, 8388816, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	r = *(*int32)(unsafe.Add(a, _consts[64]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+116))
	*(*int32)(unsafe.Add(a, uint32(r)+116)) = s + 1
	O = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = P
	bS = *(*int32)(unsafe.Add(a, uint32(r)+124))
	aL = Fn9491(m, bS, aK)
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
	ai = *(*int32)(unsafe.Add(a, _consts[64]))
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
	al = *(*int32)(unsafe.Add(a, _consts[64]))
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
	bF = *(*int32)(unsafe.Add(a, _consts[64]))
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
	az = *(*int32)(unsafe.Add(a, _consts[64]))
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
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	R = *(*int32)(unsafe.Add(a, uint32(t)+64))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = R + 1
	S = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(R) < uint32(S) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = S << 2
	bX = *(*int32)(unsafe.Add(a, uint32(t)+68))
	aM = Fn9491(m, bX, S*112)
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
	bZ = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bZ
	goto o
ad:
	bW = *(*int32)(unsafe.Add(a, uint32(t)+68))
	aN = bW
	goto ae
f:
	aY = 60
	b8 = *(*int32)(unsafe.Add(a, _consts[70]))
	if b8 != 7408 {
		f = aY
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[66]))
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
	b7 = *(*int32)(unsafe.Add(a, _consts[70]))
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
	a5 = *(*int32)(unsafe.Add(a, _consts[64]))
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
	cu = *(*int32)(unsafe.Add(a, _consts[60]))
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
	w = *(*int32)(unsafe.Add(a, _consts[64]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+116))
	*(*int32)(unsafe.Add(a, uint32(w)+116)) = x + 1
	Z = *(*int32)(unsafe.Add(a, _consts[69]))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = aa
	cr = *(*int32)(unsafe.Add(a, uint32(w)+124))
	bi = Fn9491(m, cr, bh)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+124)) = bi
	bj = bi
	goto k
}
func Fn10579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bi, bj, bk, u, bl, bm, j, bn, n, aC, bo, e, aD, bp, bq, b int32
	var br, v, aE, h, w, aF, aG, ab, bs, aH, bt, aI, bu, bv, aJ, bw int32
	var K, aK, bx, aL, by, x, i, bz, bA, ac, ad, bB, aM, bC, ae, af int32
	var bD, aN, y, bE, L, bF, bG, f, ag, aO, aP, aQ, bH, bI, bJ, bK int32
	var aR, bL, bM, aS, bN, bO, o, p, bP, bQ, bR, k, bS, bT, aT, bU int32
	var bV, ah, bW, bX, bY, bZ, b0, b1, z, A, b2, aU, aV, b3, aW, b4 int32
	var b5, aX, N, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ai, ck, cl, cm, cn, co, cp, cq, aj, aY, cr, cs, ct, cu, cv int32
	var cw, cx, c, q, cy, cz, r, cA, cB, ak, cC, cD, cE, cF, aZ, cG int32
	var B, C, cH, cI, O, al, cJ, a0, cK, cL, a1, cM, cN, cO, P, cP int32
	var cQ, Q, am, cR, a2, cS, cT, a3, cU, an, ao, ap, cV, cW, aq, cX int32
	var cY, cZ, c0, a4, c1, a5, c2, c3, c4, l, s, R, S, c5, c6, D int32
	var T, ar, a6, c7, c8, a7, c9, a8, da, db, dc, dd, de, a9, df, g int32
	var as, E, ba, dg, dh, bb, di, bc, dj, dk, dl, dm, dn, F, G, do int32
	var dp, dq, U, V, W, X, d, at, dr, ds, t, dt, du, au, dv, dw int32
	var dx, dy, bd, dz, H, I, dA, dB, Y, av, dC, be, dD, dE, bf, dF int32
	var dG, dH, Z, dI, dJ, aa, aw, dK, bg, dL, dM, dN, bh, dO, ax, ay int32
	var az, dP, dQ, aA, dR, aB, J, dS int32
	var dT int64
	_, _, _, _ = bY, cZ, c7, dg
	bi = m.G0
	m.G0 = bi - 32
	bj = m.G0
	if bj < 0 {
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if bl != 7 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(u)+12))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if c5&4 != 0 {
		goto v
	}
	if uint32(s) < uint32(S) {
		goto w
	}
x:
	dg = 25493620
	dh = *(*int32)(unsafe.Add(a, _consts[71]))
	bb = dh - 1
	*(*int32)(unsafe.Add(a, _consts[71])) = bb
	di = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bb == 0 {
		goto y
	}
z:
	bc = l1 + di
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if dj != 1 {
		aB = bc
		goto k
	}
	dk = Fn10127(m, l0, bc)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	J = dk
f:
	dS = m.G0
	m.G0 = dS + 32
	return J
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bm = m.G0
	j = bm - 16
	m.G0 = j
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = bn + l0
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	bo = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if bo == 23165568 {
		goto A
	}
	e = 0
B:
	if e == 0 {
		goto C
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aX = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aX
	N = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if aX == 0 {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	m.T0[b6].(func(*base.Module, int32))(m, e)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[73]))
	if b8 != 0 {
		goto D
	}
	cc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cd = m.T0[cc].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != -1 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, _consts[73]))
	if cf == 0 {
		goto g
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cg&6 != 0 {
		goto E
	}
F:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = ci
c:
	m.G0 = j + 16
	J = l
	goto f
g:
	cZ = 25493620
	c0 = *(*int32)(unsafe.Add(a, _consts[71]))
	a4 = c0 - 1
	*(*int32)(unsafe.Add(a, _consts[71])) = a4
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a4 == 0 {
		goto G
	}
H:
	a5 = l1 + c1
	c2 = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if c2 != 1 {
		l = a5
		goto c
	}
	c3 = Fn10127(m, l0, a5)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	l = c3
	goto c
d:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cy == 8 {
		goto I
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cT == 10 {
		goto J
	}
	an = c
	ao = q
K:
	ap = *(*int32)(unsafe.Add(a, uint32(an)))
	cV = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = l0 + cW
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	if ao&65280 == 0 {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cX + 1
b:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = cY + 28
	goto c
A:
	e = aC
	goto B
C:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+56))
	b = m.T0[bq].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, _consts[74]))
	h = aE + v*12
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if b != w {
		goto L
	}
M:
	bE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = bE
N:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bF) <= uint32(L) {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = bG + L*24
	ag = L
O:
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	switch aO {
	case 0:
		goto h
	default:
	case 12:
		goto P
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	bL = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+24))
	if bM == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if aS == 0 {
		goto n
	}
	bN = Fn11553(m, aR, aS, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto h
	}
n:
	o = f
	p = aO
Q:
	bP = *(*int32)(unsafe.Add(a, _consts[74]))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(bP+bQ*12)+4)) = ag + 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bR == 0 {
		c = o
		q = p
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if k == 0 {
		goto R
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bU != 0 {
		goto S
	}
	bY = Fn9858(m, k, j+12, j+8, j+4)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = Fn9490(m, z&-8+24)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	aU = A + 16
	if z != 0 {
		goto T
	}
U:
	aV = l0 + b0
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(aV))) = A
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+z))) = uint8(b3)
	c = o
	q = p
	goto d
a:
	return 0
L:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if v != aF {
		goto V
	}
	K = w
W:
	if 4294967293 < uint32(K-1) {
		goto o
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(K)+10)))
	if aK == 255 {
		goto o
	}
	bx = aK - 1
	*(*uint8)(unsafe.Add(a, uint32(K)+10)) = uint8(bx)
o:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aL != 255 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bz&4 != 0 {
		goto Z
	}
	if uint32(x) <= uint32(i) {
		y = i
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = i
	af = bC + i*24 + 8
aa:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bD != 0 {
		y = ae
		goto i
	}
	aN = ae + 1
	if x != aN {
		ae = aN
		af = af + 24
		goto aa
	}
ab:
	y = x
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	goto M
V:
	aG = aF
ac:
	ab = aE + aG*12
	bs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b == bs {
		goto ad
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if aJ != v {
		aG = aJ
		goto ac
	}
	Fn11284(m, v)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	K = bw
	goto W
ad:
	if 4294967293 < uint32(w-1) {
		goto p
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+10)))
	if aH == 255 {
		goto p
	}
	bt = aH - 1
	*(*uint8)(unsafe.Add(a, uint32(w)+10)) = uint8(bt)
p:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if aI != 255 {
		goto ae
	}
af:
	dT = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(h))) = dT
	Fn11284(m, v)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = bv
	goto N
ae:
	bu = aI + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bu)
	goto af
X:
	by = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(by)
	goto Y
Z:
	if uint32(x) <= uint32(i) {
		y = i
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = i
	ad = bA + i<<4 + 8
ag:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bB != 0 {
		y = ac
		goto i
	}
	aM = ac + 1
	if x != aM {
		ac = aM
		ad = ad + 16
		goto ag
	}
	goto ab
h:
	aW = ag + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aW) < uint32(b4) {
		f = f + 24
		ag = aW
		goto O
	}
	goto g
P:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	bI = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bJ = Fn11553(m, bH, bI, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		o = aP
		p = aQ
		goto Q
	}
	goto h
R:
	bS = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aT = l0 + bT
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = bS
	c = o
	q = p
	goto d
S:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = l0 + bV
	*(*int32)(unsafe.Add(a, uint32(ah))) = k
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bW&64 == 0 {
		bX = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = bX + 1
		*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 262
		c = o
		q = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 6
	c = o
	q = p
	goto d
T:
	base.MemoryCopy(m, aU, b1, z)
	goto U
m:
	cj = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ai = m.T0[cj].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, _consts[73]))
	if cl != 0 {
		goto ah
	}
	if ai == 0 {
		goto g
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cp == 0 {
		goto q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = l0 + cq
	aY = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aY != 0 {
		goto ai
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = cw
q:
	cx = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	c = ai
	q = cx
	goto d
D:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if b9&6 != 0 {
		goto aj
	}
ak:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = cb
	goto c
aj:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ca)+8)) = 0
	goto ak
E:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ch)+8)) = 0
	goto F
ah:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cm&6 != 0 {
		goto al
	}
am:
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = co
	goto c
al:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cn)+8)) = 0
	goto am
ai:
	m.T0[aY].(func(*base.Module, int32, int32))(m, e, aj)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, _consts[73]))
	if cs == 0 {
		goto q
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ct&6 != 0 {
		goto an
	}
ao:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = cv
	goto c
an:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cu)+8)) = 0
	goto ao
I:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + cz
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if cA == 0 {
		P = r
		goto r
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if cB == 10 {
		goto ap
	}
	B = r
aq:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cH == 10 {
		goto ar
	}
	O = c
as:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(B))) = al
	if a0&65280 != 0 {
		goto at
	}
au:
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	a1 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 == 0 {
		goto av
	}
	cN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if cN&-1008 != 0 {
		goto b
	}
	Fn11215(m, C)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
r:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cP == 10 {
		goto aw
	}
	Q = c
ax:
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(P))) = am
	if a2&65280 == 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = cS + 1
	goto b
ap:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if cC != 0 {
		goto ay
	}
	aZ = ak + 8
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+17)))
	if cG == 0 {
		P = aZ
		goto r
	}
	B = aZ
	goto aq
ay:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	Fn10108(m, r, c, 8, int32(uint32(cE)>>31))
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
ar:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	O = cI + 8
	goto as
at:
	cK = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = cK + 1
	goto au
av:
	Fn11804(m, C)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
aw:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = cQ + 8
	goto ax
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	cU = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	an = a3 + 8
	ao = cU
	goto K
G:
	*(*int32)(unsafe.Add(a, _consts[71])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto H
k:
	J = aB
	goto f
l:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if dr == 8 {
		goto az
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dN == 10 {
		goto aA
	}
	ax = d
	ay = at
aB:
	az = *(*int32)(unsafe.Add(a, uint32(ax)))
	dP = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = l0 + dQ
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	if ay&65280 != 0 {
		goto aC
	}
aD:
	aB = l1 + 28
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = X
	d = U
	at = W
	goto l
v:
	if uint32(s) < uint32(S) {
		goto aE
	}
aF:
	c7 = 25493620
	c8 = *(*int32)(unsafe.Add(a, _consts[71]))
	a7 = c8 - 1
	*(*int32)(unsafe.Add(a, _consts[71])) = a7
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a7 == 0 {
		goto aG
	}
aH:
	a8 = l1 + c9
	da = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if da != 1 {
		aB = a8
		goto k
	}
	db = Fn10127(m, l0, a8)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	J = db
	goto f
aI:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = T + 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if dd == 0 {
		d = D
		at = ar
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a9 = l0 + de
	*(*int32)(unsafe.Add(a, uint32(a9))) = T
	U = D
	V = a9
	W = ar
	X = 4
	goto j
aE:
	c6 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	D = c6 + s<<4
	T = s
aJ:
	ar = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if ar != 0 {
		goto aI
	}
	a6 = T + 1
	if S != a6 {
		D = D + 16
		T = a6
		goto aJ
	}
	goto aF
aG:
	*(*int32)(unsafe.Add(a, _consts[71])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aH
aK:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = as + 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if dm == 0 {
		d = g
		at = E
		goto l
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + dn
	G = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if G == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if dp&64 != 0 {
		U = g
		V = F
		W = E
		X = 6
		goto j
	}
	dq = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dq + 1
	U = g
	V = F
	W = E
	X = 262
	goto j
w:
	df = *(*int32)(unsafe.Add(a, uint32(R)+16))
	g = df + s*24
	as = s
aM:
	E = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if E != 0 {
		goto aK
	}
	ba = as + 1
	if S != ba {
		g = g + 24
		as = ba
		goto aM
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[71])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
aL:
	do = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(F))) = do
	U = g
	V = F
	W = E
	X = 4
	goto j
az:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = l0 + ds
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if dt == 0 {
		Z = t
		goto s
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if du == 10 {
		goto aN
	}
	H = t
aO:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dA == 10 {
		goto aP
	}
	Y = d
aQ:
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	be = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	if be&65280 != 0 {
		goto aR
	}
aS:
	dE = *(*int32)(unsafe.Add(a, uint32(I)))
	bf = dE - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf == 0 {
		goto aT
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if dG&-1008 != 0 {
		goto e
	}
	Fn11215(m, I)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
e:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = dM + 28
	goto f
s:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dI == 10 {
		goto aU
	}
	aa = d
aV:
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	dK = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dK
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw
	if bg&65280 == 0 {
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dL + 1
	goto e
aN:
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	dv = *(*int32)(unsafe.Add(a, uint32(au)+24))
	if dv != 0 {
		goto aW
	}
	bd = au + 8
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(au)+17)))
	if dz == 0 {
		Z = bd
		goto s
	}
	H = bd
	goto aO
aW:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	Fn10108(m, t, d, 8, int32(uint32(dx)>>31))
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto e
aP:
	dB = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = dB + 8
	goto aQ
aR:
	dD = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = dD + 1
	goto aS
aT:
	Fn11804(m, I)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto e
aU:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = dJ + 8
	goto aV
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	dO = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	ax = bh + 8
	ay = dO
	goto aB
aC:
	dR = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = dR + 1
	goto aD
}
func Fn10822(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10105(m, A, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	i = 25638056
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
		as = 8710982
	}
U:
	d = as
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn11880(m, 8678506, b+16)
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
	Fn11804(m, bJ)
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
	Fn11804(m, bP)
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
	ck = *(*int32)(unsafe.Add(a, _consts[75]))
	aK = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(Q) < uint32((ck-aK)>>(uint(aJ)%32)) {
		goto W
	}
	cm = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = Fn10119(m, cm, 0, Q)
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
	Fn11878(m, aU, 8464366, aU)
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
	Fn11804(m, cF)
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
	as = 8705109
	goto U
G:
	d = 8780740
	goto b
F:
	d = 8800673
	goto b
N:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	d = 8493992
	goto b
R:
	d = 8896023
	goto b
Q:
	d = 8891287
	goto b
K:
	d = 8414685
	goto b
P:
	d = 8839066
	goto b
O:
	d = 8839331
	goto b
M:
	d = 8869551
	goto b
J:
	d = 8758555
	goto b
I:
	d = 8494133
	goto b
H:
	d = 8459864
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
	Fn11804(m, dw)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[75]))
	ba = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(G) < uint32((cZ-ba)>>4) {
		goto ag
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = Fn10119(m, c1, 0, G)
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
	Fn10093(m, q, x)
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
	y = Fn9465(m)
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
	Fn11804(m, dq)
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
		aE = 8710982
	}
aQ:
	e = aE
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11880(m, 8678754, b)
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
	Fn11804(m, ca)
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
	Fn11804(m, cg)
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
	Fn10105(m, s, l0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	f = 25638056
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
	bZ = Fn9552(m, f, b+32, 3)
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
	aE = 8705109
	goto aQ
aC:
	e = 8780740
	goto c
aB:
	e = 8800673
	goto c
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	e = 8493992
	goto c
aN:
	e = 8896023
	goto c
aM:
	e = 8891287
	goto c
aG:
	e = 8414685
	goto c
aL:
	e = 8839066
	goto c
aK:
	e = 8839331
	goto c
aI:
	e = 8869551
	goto c
aF:
	e = 8758555
	goto c
aE:
	e = 8494133
	goto c
aD:
	e = 8459864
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
	*(*int32)(unsafe.Add(a, _consts[76])) = aK + Q<<4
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
	Fn10093(m, p, aX)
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
	v = Fn9465(m)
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
	aR = Fn10124(m, o, u, b+44, b+32)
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
	Fn11804(m, cx)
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
	*(*int32)(unsafe.Add(a, _consts[76])) = ba + G<<4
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
func Fn10959(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23161624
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
	ex = Fn11286(m, e)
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
	Fn10062(m, cM, q, ai, d)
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
	aQ = Fn11264(m, B-s+1)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	Fn11270(m, aQ)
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
	bl = Fn10051(m, J, 388)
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
	bs = *(*int32)(unsafe.Add(a, _consts[50]))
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
	dk = *(*int32)(unsafe.Add(a, _consts[50]))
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
	dm = Fn10064(m, aq, g, aw, 0)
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
	dq = Fn10076(m, al, dp)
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
	ba = Fn10051(m, F, 388)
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
	cR = Fn10076(m, cO, cQ)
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
	cU = *(*int32)(unsafe.Add(a, _consts[37]))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(int32(uint32(a7-1)>>2)) < uint32(cU) {
		goto at
	}
au:
	a9 = Fn10043(m, F, 0, 128)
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
	cV = *(*int32)(unsafe.Add(a, _consts[46]))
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
	c2 = *(*int32)(unsafe.Add(a, _consts[37]))
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(int32(uint32(bi-1)>>2)) < uint32(c2) {
		goto ax
	}
ay:
	bk = Fn10043(m, J, 0, 128)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[46]))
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
	c9 = Fn9632(m, g, w, w, w, w, w)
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
	Fn10062(m, dJ, r, bK, f)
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
	dD = Fn11286(m, e)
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
	b7 = Fn10051(m, X, 388)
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
	ce = *(*int32)(unsafe.Add(a, _consts[50]))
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
	eh = *(*int32)(unsafe.Add(a, _consts[50]))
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
	ej = Fn10064(m, aH, h, aN, 0)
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
	es = Fn11292(m, er, dH, f)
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
	en = Fn10076(m, aC, em)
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
	bW = Fn10051(m, T, 388)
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
	dO = Fn10076(m, dL, dN)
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
	dR = *(*int32)(unsafe.Add(a, _consts[37]))
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(int32(uint32(bT-1)>>2)) < uint32(dR) {
		goto a9
	}
ba:
	bV = Fn10043(m, T, 0, 128)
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
	dS = *(*int32)(unsafe.Add(a, _consts[46]))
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
	dZ = *(*int32)(unsafe.Add(a, _consts[37]))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(int32(uint32(b4-1)>>2)) < uint32(dZ) {
		goto bd
	}
be:
	b6 = Fn10043(m, X, 0, 128)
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
	d0 = *(*int32)(unsafe.Add(a, _consts[46]))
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
	d6 = Fn9632(m, h, z, z, z, z, z)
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
	eH = Fn11292(m, eG, eD, p)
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
func Fn11633(m *base.Module, l0 int32) {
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
	O = *(*int32)(unsafe.Add(a, _consts[65]))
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
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if bi&4 == 0 {
		goto g
	}
	Fn11528(m, 25641804, 8567, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bk = *(*int32)(unsafe.Add(a, _consts[78]))
	if T != bk {
		goto y
	}
z:
	U = *(*int32)(unsafe.Add(a, _consts[67]))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if U != V {
		goto A
	}
	X = U
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bs = *(*int32)(unsafe.Add(a, _consts[69]))
	if Y != bs {
		goto C
	}
	w = X
D:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = by | 33554432
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bA = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bz + base.B2i32(bA != -1)
	if w != 0 {
		goto E
	}
F:
	Fn11628(m, l0, 0)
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
	bm = Fn9491(m, bl, T<<2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = bm
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, _consts[78])) = bo
	goto z
A:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bq = Fn9491(m, bp, V*28)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bq
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, _consts[67])) = W
	X = W
	goto B
C:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bu = Fn9491(m, bt, Y<<4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bu
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, _consts[69])) = bw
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
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[79]))))
	a7 = *(*int32)(unsafe.Add(a, _consts[80]))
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
	dg = *(*int32)(unsafe.Add(a, _consts[81]))
	ba = 2
	dh = *(*int32)(unsafe.Add(a, uint32(a7+de<<(uint(ba)%32))))
	di = Fn10913(m, dh, b)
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
	cO = *(*int32)(unsafe.Add(a, _consts[64]))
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
	B = *(*int32)(unsafe.Add(a, _consts[82]))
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
	b6 = Fn28009(m, s+16, g+16, aw)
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
	Fn9443(m, b9)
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
	Fn11635(m, l0, cv, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	goto c
Q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, _consts[83]))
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
	bB = *(*int32)(unsafe.Add(a, _consts[64]))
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
	Fn11635(m, l0, bT, A)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	goto aw
ay:
	*(*int32)(unsafe.Add(a, _consts[64])) = l0
	cq = 1
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, _consts[45])) = cr
	Fn11874(m, 64, 8896372, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[64])) = l0
	cm = 1
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(cm)
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, _consts[45])) = cn
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(q))) = co
	Fn11874(m, 64, 9269828, q)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	b1 = Fn11774(m, g)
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
	cb = *(*int32)(unsafe.Add(a, _consts[83]))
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
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[79]))))
	aQ = *(*int32)(unsafe.Add(a, _consts[80]))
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
	ci = *(*int32)(unsafe.Add(a, _consts[81]))
	aT = 2
	cj = *(*int32)(unsafe.Add(a, uint32(aQ+cg<<(uint(aT)%32))))
	ck = Fn10913(m, cj, c)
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
func Fn12357(m *base.Module, l0 int32) int32 {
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
	q = Fn12319(m, l0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if q != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 9322052
	J = 0
	Fn12393(m, l0, 1, 68, 3, J, J, J, J, 8580673, i)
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
	cF = Fn12398(m, l0)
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
	eq = Fn12398(m, l0)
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
	cL = Fn12398(m, l0)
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
	cR = Fn12398(m, l0)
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
	cZ = Fn12398(m, l0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
E:
	c = Fn12319(m, l0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 9322320
	am = 0
	Fn12393(m, l0, 1, 68, 3, am, am, am, am, 8580673, l)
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
	Fn12393(m, l0, 1, 42, 3, c, aX, aX, aX, 9325287, i+32)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
ae:
	dR = *(*int32)(unsafe.Add(a, _consts[84]))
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
	dW = Fn12398(m, l0)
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
	eg = Fn12398(m, l0)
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
	dI = Fn12398(m, l0)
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
	c5 = Fn12398(m, l0)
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
	Fn12393(m, l0, 1, 41, 3, c, aQ, aQ, aQ, 9312741, Q+-16)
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
	Fn12401(m, l0)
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
	dD = Fn12398(m, l0)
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
	de = Fn12398(m, l0)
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
	bw = 8765507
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
	Fn12393(m, l0, bK, 98, bK, b, ah, ah, ah, 9314880, Q+-32)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
t:
	bL = 8875361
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
	bO = 8472840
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
	bR = 8775954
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
	Fn12393(m, l0, bU, 102, bU, b, al, al, al, 9324855, Q+-48)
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
	dh = Fn12334(m, l0, Z, Z, Z, Z)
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
	Fn12391(m, l0)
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
	dN = *(*int32)(unsafe.Add(a, _consts[85]))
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
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 9315539
	ap = 0
	Fn12393(m, l0, 1, 65, 3, ap, ap, ap, ap, 8580673, i+16)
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
	ba = Fn12203(m, d8, aq-80)
	a = m.M
	if ba != 0 {
		goto br
	}
	ck = aq
bs:
	d9 = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	Fn12215(m, d9, x, ck)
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
	ed = Fn12398(m, l0)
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
	d3 = Fn12398(m, l0)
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
	el = *(*int32)(unsafe.Add(a, _consts[84]))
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
func Fn18640(m *base.Module, l0 int32, l1 int32) int32 {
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
	bP = Fn17144(m, i, U, W, X, T, t, t, Z)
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
	bS = Fn15561(m, bR, 9164412)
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
	co = Fn16005(m, cn, am, z)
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
	cr = Fn16005(m, cq, an, ao)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto H
	}
	ct = Fn16006(m, V, b+196, l0+32, l0+36)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		goto I
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+244))
	cw = Fn16005(m, cv, l0+40, l0+44)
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
	cy = Fn15974(m, ap, l0+48)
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
	bb = Fn28015(m, 8549721, c+1)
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
	aP = Fn28015(m, 8640225, c+1)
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
	aK = Fn28015(m, 8445725, c+1)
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
	aF = Fn28015(m, 8608071, c+1)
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
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8968155, 71, 8612448)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		f = 0
		goto c
	}
a:
	return 0
U:
	Fn15026(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15027(m, 8968155, 82, 8612448)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn15028(m, 57, 252, 8909657, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	f = 0
	goto c
T:
	Fn15026(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn15027(m, 8968155, 93, 8612448)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn15028(m, 57, 126, 8546604, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	f = 0
	goto c
S:
	Fn15026(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn15027(m, 8968155, 127, 8612448)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn15028(m, 57, 252, 8909657, b+48)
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
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8968155, 144, 8612448)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Fn15028(m, 57, 252, 8909657, b - -64)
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
	Fn15026(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15027(m, 8968155, 155, 8612448)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn15028(m, 57, 252, 8909657, b+80)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	f = 0
	goto c
P:
	Fn15026(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn15027(m, 8968155, 167, 8612448)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	Fn15028(m, 57, 252, 8909657, b+96)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = 0
	goto c
O:
	Fn15026(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15027(m, 8968155, 180, 8612448)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	Fn15028(m, 57, 252, 8909657, b+112)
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
	Fn15026(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn15027(m, 8968155, 195, 8612448)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	Fn15028(m, 57, 252, 8909657, b+128)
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
	Fn15026(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn15027(m, 8968155, 206, 8612448)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	Fn15028(m, 57, 252, 8909657, b+144)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	f = 0
	goto c
L:
	bF = Fn28015(m, 8588051, c+5)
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
	Fn15026(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn15027(m, 8968155, 236, 8612448)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	Fn15028(m, 57, 252, 8909657, b+160)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	f = 0
	goto c
ah:
	Fn15026(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn15027(m, 8968155, 247, 8612448)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	Fn15028(m, 57, 252, 8909657, b+176)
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
	b0 = Fn15561(m, bZ, 9130039)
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
	b4 = Fn15561(m, b3, 9130098)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn15027(m, 8985757, 407, 8529842)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 57, 151, u, u)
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
	bW = Fn15561(m, bV, 9169402)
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
	Fn15026(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn15027(m, 8985757, 420, 8529842)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 57, 125, D, D)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	f = D
	goto c
E:
	b9 = Fn16008(m, o, b+184)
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
	cc = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))))
	cd = Fn15868(m, cc)
	a = m.M
	ce = int32(*(*int8)(unsafe.Add(a, uint32(cb+k))))
	cf = Fn15868(m, ce)
	a = m.M
	ad = cd - cf
	if ad != 0 {
		w = ad
		goto j
	}
	v = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[86]))))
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
	ci = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[87]))))
	cj = Fn15868(m, ci)
	a = m.M
	ck = int32(*(*int8)(unsafe.Add(a, uint32(ch+l))))
	cl = Fn15868(m, ck)
	a = m.M
	ai = cj - cl
	if ai != 0 {
		y = ai
		goto k
	}
	x = 0
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[87]))))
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
	cC = Fn15974(m, at, l0+56)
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
	cA = Fn15974(m, aq, b+180)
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
	cM = Fn15557(m, az, cL, aA, aB)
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
	*(*int32)(unsafe.Add(a, uint32(n))) = 8694883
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
	cH = Fn15560(m, A, h+32)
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
func Fn20483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var bp, h, b, bq, br, n, bs, B, bt, C, ae, af, bu, ag, bv, bw int32
	var bx, ah, by, j, D, ai, bz, E, bA, bB, F, r, aj, s, i, bC int32
	var ak, G, bD, t, u, v, al, am, bE, an, ao, ap, bF, k, bG, bH int32
	var aq, d, e, ar, bI, bJ, as, bK, H, bL, at, I, au, bM, bN, av int32
	var bO, aw, bP, J, bQ, ax, ay, bR, K, az, bS, bT, aA, bU, bV, bW int32
	var L, bX, aB, aC, bY, bZ, b0, w, f, b1, aD, b2, aE, b3, b4, b5 int32
	var aF, aG, b6, N, aH, O, P, b7, b8, b9, aI, ca, aJ, aK, cb, o int32
	var cc, cd, aL, ce, aM, cf, cg, ch, aN, aO, ci, p, aP, aQ, x, cj int32
	var Q, R, S, aR, ck, cl, aS, y, T, aT, cm, cn, aU, aV, U, aW int32
	var aX, aY, V, aZ, co, cp, a0, a1, a2, a3, a4, a5, a6, z, cq, cr int32
	var W, X, Y, a7, cs, ct, a8, a9, Z, ba, bb, bc, cu, g, cv, cw int32
	var bd, cx, cy, cz, cA, cB, c, cC, cD, cE, cF, aa, be, ab, ac, q int32
	var cG, cH, bf, bg, cI, cJ, cK, cL, cM, cN, cO, cP, bh, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY, bi, cZ, c0, c1, c2, bj, c3, c4, c5, c6 int32
	var c7, c8, c9, l, da, db, dc, dd, bk, de, ad, df, dg, dh, bl, di int32
	var A, dj, dk, dl, dm, dn, do, dp, bm, dq, dr, ds, dt, du, bn, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, dR int32
	var bo, dS, dT, dU, dV int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bs, cE, cG, cQ, cT, cZ, dg, dk, dm, do, ds, dM, dO
	bp = m.G0
	h = bp - 48
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+181)))
	if bq != 0 {
		goto x
	}
	af = l2 + 4
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bu == 0 {
		ah = af
		goto l
	}
	ag = Fn20547(m, b, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if 0 <= ag {
		j = l2
		D = ag
		ai = af
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l1
	Fn19984(m, l0, 9031428, h+32)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
b:
	m.G0 = h + 48
	return
n:
	if l4 != 0 {
		goto y
	}
	ar = 8838654
z:
	bI = Fn20548(m, l0, d, ar, d)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto A
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	dA = dz | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(dA)
	if b == 0 {
		goto o
	}
B:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(dB) <= uint32(d) {
		goto p
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(dC) <= uint32(d) {
		goto C
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(dE) {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
	goto b
f:
	r = 0
	if j == r {
		k = r
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj == 0 {
		k = r
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i = Fn19943(m, b, base.I64_extend_i32_u(s)+1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if i == 0 {
		k = r
		goto g
	}
	if s != 0 {
		goto D
	}
E:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(s+i))) = uint8(ak)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(G)+uint32(_consts[88]))))
	if bD < ak {
		goto F
	}
G:
	k = i
g:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(bG) {
		goto H
	}
I:
	dU = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = dU
	if k == 0 {
		goto b
	}
	aq = j
	d = k
	e = F
	goto n
J:
	E = 1
	if D == E {
		F = E
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bA == 0 {
		F = E
		goto f
	}
	Fn19984(m, l0, 8931422, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
K:
	Fn19984(m, l0, 8802038, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
m:
	if l3 != 0 {
		goto J
	}
	F = D
	goto f
l:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	j = l1
	D = by
	ai = ah
	goto m
L:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bx != 0 {
		goto K
	}
	ah = l2 + 4
	goto l
x:
	br = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if br != 1 {
		goto L
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	bs = base.B2i32(n == 1)
	if n == 1 {
		goto M
	}
	bo = 14
N:
	B = Fn19943(m, b, bo)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if B == 0 {
		goto O
	}
	if n == 1 {
		goto P
	}
	C = 14
Q:
	if C != 0 {
		goto R
	}
S:
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = dT
	aq = l1
	d = B
	e = n
	goto n
M:
	bo = 19
	goto N
a:
	return
O:
	dS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = dS
	goto b
P:
	C = 19
	goto Q
R:
	if n == 1 {
		goto T
	}
	ae = 8598866
U:
	base.MemoryCopy(m, B, ae, C)
	goto S
T:
	ae = 8598847
	goto U
D:
	base.MemoryCopy(m, i, aj, s)
	goto E
F:
	if G == 91 {
		goto V
	}
	t = G
W:
	u = i
	v = 1
X:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v+i))))
	if t == al {
		goto Y
	}
	an = v
	ao = al
Z:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ao)
	ap = 1
	u = u + ap
	v = an + ap
	goto X
V:
	t = 93
	goto W
aa:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bF)
	goto G
Y:
	am = v + 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(i+am))))
	if t != bE {
		goto aa
	}
	an = am
	ao = t
	goto Z
H:
	Fn20506(m, l0, k, j)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto I
o:
	dI = *(*int32)(unsafe.Add(a, _consts[89]))
	if dI != 0 {
		goto ab
	}
ac:
	dQ = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[dQ].(func(*base.Module, int32))(m, d)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
y:
	ar = 8425553
	goto z
A:
	as = 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	if bK == as {
		goto ad
	}
	H = l3
ae:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(bL+e<<4)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(I)+364))
	if au == 0 {
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(I)+181)))
	if bM != 0 {
		goto e
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if bN != 0 {
		goto e
	}
	av = 1
	bO = *(*int32)(unsafe.Add(a, uint32(I)+368))
	if H == av {
		goto af
	}
	aw = 8598866
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	J = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bO, 18, aw, 0, at, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if J == 1 {
		goto ah
	}
	if J&-3 == 0 {
		goto ai
	}
	ax = av
	ay = 8652067
aj:
	Fn19984(m, l0, ay, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax
c:
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	dy = dx | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(dy)
	goto B
ad:
	H = as
	goto ae
e:
	if l5 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(K)+364))
	if az == 0 {
		goto d
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(K)+181)))
	if bS != 0 {
		goto d
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if bT != 0 {
		goto d
	}
	aA = 1
	bU = *(*int32)(unsafe.Add(a, uint32(K)+368))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(H+l4<<(uint(aA)%32))+uint32(_consts[91]))))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	L = m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bU, bV, d, 0, at, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if L == 1 {
		goto ak
	}
	if L&-3 == 0 {
		goto al
	}
	aB = aA
	aC = 8652067
am:
	Fn19984(m, l0, aC, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB
	goto c
ai:
	if J != 0 {
		goto c
	}
	goto e
af:
	aw = 8598847
	goto ag
ah:
	ax = 23
	ay = 8894810
	goto aj
d:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if bZ != 0 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = *(*int32)(unsafe.Add(a, uint32(b0+e<<4)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+181)))
	if b1 != 0 {
		goto r
	}
	aD = l0 + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+77)))
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+78)))
	if b5&1 == 0 {
		goto an
	}
ao:
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if 2 <= N {
		goto ap
	}
aq:
	aK = 0
	if b4&1 != 0 {
		o = aK
		goto h
	}
	cb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cb & -2
	o = aK
h:
	if o != 0 {
		goto ar
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+95)))
	if cc == 0 {
		goto r
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cd | 16
r:
	aL = Fn20122(m, b, d, w)
	a = m.M
	if aL != 0 {
		goto as
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aN < aO {
		goto at
	}
au:
	bc = 0
av:
	if bc == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	Fn19984(m, l0, 8568788, h)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto c
al:
	if L != 0 {
		goto c
	}
	goto d
ak:
	aB = 23
	aC = 8894810
	goto am
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = dw + 1
	goto c
q:
	g = Fn19943(m, b, 80)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if g == 0 {
		goto aw
	}
	bd = 4
	base.MemoryFill(m, g+bd, int32(0), int32(76))
	cx = 65535
	*(*uint16)(unsafe.Add(a, uint32(g)+32)) = uint16(cx)
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	cy = 200
	*(*uint16)(unsafe.Add(a, uint32(g)+38)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = g
	cz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+e<<(uint(bd)%32))+12))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = cA
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+181)))
	if cB != 0 {
		goto s
	}
	c = Fn20543(m, l0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if c == 0 {
		goto s
	}
	Fn20551(m, l0, 1, e)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if l5 != 0 {
		goto ax
	}
ay:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	be = 2
	ab = aa + be
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = ab
	ac = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = ac
	q = aa + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
	cG = Fn20421(m, c, 101, e, q, be)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bf = 1
	bg = bf << (uint(e) % 32)
	cI = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = int32(int64(bg) | int64(cI))
	if e == bf {
		goto t
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+e<<4)+4))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+9)))
	if cM == 0 {
		goto t
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = int32(int64(cN) | int64(bg))
t:
	cO = Fn20553(m, c, 16, q)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if dV&2 == 0 {
		goto az
	}
	bh = 1
aA:
	cQ = Fn20421(m, c, 102, e, 2, bh)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	cT = Fn20421(m, c, 102, e, 5, cS)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+87)))
	if cX != 0 {
		goto aB
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bi = cY + cO*20
aC:
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = cV
	if l4|l5 != 0 {
		goto aD
	}
	c1 = Fn20421(m, c, 149, e, ab, 1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = c1
aE:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bj == 0 {
		goto aF
	}
	l = bj
aG:
	if e == 1 {
		goto u
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(db+e<<4)+4))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+9)))
	if dd == 0 {
		goto u
	}
	bk = 1
	Fn20704(m, l0, e, bk, bk, 8598866)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+108))
	df = *(*int32)(unsafe.Add(a, uint32(l)+112))
	if df <= ad {
		goto aH
	}
	bl = 1
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = ad + bl
	di = *(*int32)(unsafe.Add(a, uint32(l)+104))
	A = di + ad*20
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 5
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bl
	*(*int64)(unsafe.Add(a, uint32(A))) = 64884
aI:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if dj == 0 {
		goto aJ
	}
aK:
	dk = Fn20420(m, c, 129, 0, ac)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn20544(m, c, 79, 6, q, 0, 23786104, -1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = Fn20421(m, c, 130, 0, q, ac)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < bm {
		goto aL
	}
aM:
	ds = Fn20552(m, c, 124)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
an:
	aF = 0
	aG = Fn20121(m, f, aF, aD, aF)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if aG != 0 {
		o = aG
		goto h
	}
	goto ao
ap:
	aH = 4
	O = N + 1
	P = N<<(uint(aH)%32) - aH
aN:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+P)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+78)))
	if b9&1 == 0 {
		goto aO
	}
aP:
	aJ = O - 1
	if 2 < uint32(aJ) {
		O = aJ
		P = P - 16
		goto aN
	}
	goto aq
aO:
	aI = Fn20121(m, f, O-2, aD, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if aI != 0 {
		o = aI
		goto h
	}
	goto aP
as:
	if l6 == 0 {
		goto aQ
	}
	Fn20549(m, l0, e)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	Fn20550(m, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto c
aQ:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+43)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aq
	if ce == 2 {
		goto aR
	}
	aM = 8838654
aS:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aM
	Fn19984(m, l0, 8500601, h+16)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto c
aR:
	aM = 8425553
	goto aS
at:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = aN
aT:
	aP = base.B2i32(uint32(p) < 2)
	aQ = ci + (p^aP)<<4
	x = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if w == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Q = cj
	R = w
aU:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S == aR {
		goto aV
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[92]))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[92]))))
	if ck != cl {
		goto aW
	}
aX:
	aS = 1
	Q = Q + aS
	R = R + aS
	goto aU
j:
	bb = p + 1
	if bb != aO {
		p = bb
		goto aT
	}
	goto au
i:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aU == 0 {
		goto aY
	}
	aV = aU
	U = d + 1
	aW = 0
aZ:
	aX = (aW + aV&223) * -1640531535
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aY != 0 {
		aV = aY
		U = U + 1
		aW = aX
		goto aZ
	}
	V = aX
a0:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if aZ != 0 {
		goto a1
	}
	a1 = x + 28
	a2 = x + 32
a2:
	a3 = 25704900
	a4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a4 == 0 {
		Z = a3
		goto k
	}
	a5 = a2
	a6 = a4
a3:
	z = *(*int32)(unsafe.Add(a, uint32(a5)))
	cq = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if V != cq {
		goto v
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z)+12))
	W = cr
	X = d
a4:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if Y == a7 {
		goto a5
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[92]))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[92]))))
	if cs != ct {
		goto v
	}
a6:
	a8 = 1
	W = W + a8
	X = X + a8
	goto a4
aW:
	if aP != p {
		goto j
	}
	y = 0
a7:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[93]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(y+w))))
	if T == aT {
		goto a8
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[92]))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[92]))))
	if cm != cn {
		goto j
	}
a9:
	y = y + 1
	goto a7
aV:
	if S != 0 {
		goto aX
	}
	goto i
a8:
	if T != 0 {
		goto a9
	}
	goto i
aY:
	V = 0
	goto a0
a1:
	co = *(*int32)(unsafe.Add(a, uint32(x)+24))
	cp = base.I32_rem_u_s(V, co)
	a0 = aZ + cp<<3
	a1 = a0
	a2 = a0 + 4
	goto a2
k:
	ba = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if ba != 0 {
		bc = ba
		goto av
	}
	goto j
ba:
	Z = a3
	goto k
v:
	a9 = a6 - 1
	if a9 != 0 {
		a5 = z
		a6 = a9
		goto a3
	}
	goto ba
a5:
	if Y != 0 {
		goto a6
	}
	Z = z
	goto k
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 7
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = cw + 1
	goto c
s:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+182)))
	if du&6 == 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bn | 131072
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+182)))
	if dv&4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bn | 131073
	goto b
ax:
	cE = Fn20552(m, c, 172)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto ay
az:
	bh = 4
	goto aA
aB:
	bi = 25704920
	goto aC
aD:
	cZ = Fn20420(m, c, 73, 0, ab)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aE
aF:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c3 != 0 {
		goto w
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+80)))
	if c5&8 != 0 {
		goto w
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	c7 = c6 | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(c7)
w:
	c8 = Fn20115(m, l0)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	l = c8
	goto aG
aH:
	dg = Fn20116(m, l, 116, 0, 1, e, 5)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
	goto aK
aL:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	dr = 8
	*(*uint16)(unsafe.Add(a, uint32(dq+bm*20-18))) = uint16(dr)
	goto aM
p:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if dG == 0 {
		goto o
	}
	Fn19923(m, b, d)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto b
C:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto b
ab:
	dJ = *(*int32)(unsafe.Add(a, _consts[94]))
	dK = m.T0[dJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = 25704416
	dN = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = dN - dK
	dO = 25704452
	dP = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = dP - 1
	goto ac
}
func Fn20574(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ah = 8652067
o:
	Fn19984(m, l0, ah, 0)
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
	Fn20704(m, l0, f, a1, 1, a2)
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
	i = Fn20625(m, l0, l1)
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
	be = Fn20544(m, b, 121, c, 0, bc, i, -9)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn20545(m, l0, e, f, L, 114)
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
	bo = Fn20686(m, l0, l1, e, d, P, s+12, P, P)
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
	av = 25704920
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
	bK = Fn20544(m, b, 116, g, u, f, i, -9)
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
	ah = 8894810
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
	aj = Fn20115(m, l0)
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
	bi = Fn20127(m, b, 36, e, ak, ak)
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
	br = Fn20127(m, b, 141, c, d, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto C
D:
	Fn20684(m, x, R, as)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto e
E:
	bA = Fn20127(m, b, 40, e, at, 0)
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
	bH = Fn20127(m, b, 147, u, f, 0)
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
	bO = Fn20127(m, b, 34, c, ay, ay)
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
	Fn20766(m, l0, 2, l1)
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
	bT = Fn20127(m, b, 9, aA, 1, aA)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	B = bT
	goto ak
al:
	bX = Fn20116(m, b, 134, c, B, d, aB)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto am
an:
	aD = 25704920
	goto ao
O:
	U = aE
	goto P
R:
	b7 = Fn20127(m, b, 135, c, d, g)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto S
T:
	aG = 0
	cc = Fn20127(m, b, 139, g, aG, aG)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto g
U:
	cg = Fn20127(m, b, 140, g, d, 0)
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
	co = Fn20127(m, b, 38, c, V, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto Z
aa:
	aJ = 25704920
	goto ab
ac:
	aK = 0
	cv = Fn20127(m, b, 124, e, aK, aK)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto ad
ae:
	aL = 0
	cz = Fn20127(m, b, 124, g, aL, aL)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto af
ag:
	aM = 0
	cD = Fn20127(m, b, 124, c, aM, aM)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20989(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn20981(m, l0, ac, 0)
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
	am = Fn28022(m, d)
	a = m.M
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if an == 36 {
		goto s
	}
	if i&3 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	k = Fn19948(m, 9064470, b)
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
	Fn20064(m, l0)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[89]))
	if b7 != 0 {
		goto w
	}
x:
	cf = *(*int32)(unsafe.Add(a, _consts[90]))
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
	Fn20477(m, e)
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
	Fn20469(m, b+16, Q, Q)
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
	ak = Fn19937(m, h, 1)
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
	Fn20454(m, l0, d, g)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
s:
	G = 0
	ao = Fn20443(m, e, G, d+1, G)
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
	a5 = Fn20443(m, e, K, a4, K)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[89]))
	if a9 != 0 {
		goto I
	}
J:
	bh = *(*int32)(unsafe.Add(a, _consts[90]))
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
	Fn20444(m, b+16, d, c)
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
	Fn20444(m, b+16, 9007719, 2)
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
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[88]))))
	if az&6 == 0 {
		goto ae
	}
	goto O
Q:
	Fn20444(m, b+16, d, c)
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
	Fn20444(m, b+16, d, c)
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
	Fn20444(m, b+16, d, c)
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
	Fn20444(m, b+16, 9287909, 1)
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
	aM = Fn19988(m, aL, k, -1, J, -1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[89]))
	if aO != 0 {
		goto ak
	}
al:
	aW = *(*int32)(unsafe.Add(a, _consts[90]))
	m.T0[aW].(func(*base.Module, int32))(m, k)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
ak:
	aP = *(*int32)(unsafe.Add(a, _consts[94]))
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 25704416
	aT = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = aT - aQ
	aU = 25704452
	aV = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = aV - 1
	goto al
D:
	Fn20471(m, b+16, 0)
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
	ba = *(*int32)(unsafe.Add(a, _consts[94]))
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = 25704416
	be = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = be - bb
	bf = 25704452
	bg = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = bg - 1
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
	bP = Fn20468(m, e, g, b+16)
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
	Fn20450(m, e, g, l0, 0)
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
	bm = Fn20468(m, e, g, b+16)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	L = 0
	Fn20469(m, b+16, L, L)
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
	br = *(*int32)(unsafe.Add(a, _consts[89]))
	if br != 0 {
		goto aq
	}
ar:
	bz = *(*int32)(unsafe.Add(a, _consts[90]))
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
	bs = *(*int32)(unsafe.Add(a, _consts[94]))
	bt = m.T0[bs].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = 25704416
	bw = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = bw - bt
	bx = 25704452
	by = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = by - 1
	goto ar
an:
	Fn20471(m, b+16, 44)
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
	Fn20444(m, b+16, 8710982, 4)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto d
at:
	Fn20471(m, b+16, 44)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto g
z:
	Fn20471(m, b+16, 93)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[94]))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = 25704416
	cc = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = cc - b9
	cd = 25704452
	ce = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = ce - 1
	goto x
}
func Fn23556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) {
	a := m.M
	var Y, cm, d, cn, co, aU, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var aV, cz, cA, cB, p, aW, cC, n, cD, cE, cF, j, cG, aX, cH, cI int32
	var cJ, Z, cK, aY, F, aa, cL, aZ, cM, ab, ac, cN, ad, ae, cO, t int32
	var a0, af, a1, cP, ag, G, a2, a3, ah, a4, a5, a6, q, cQ, a7, ai int32
	var cR, u, cS, aj, ak, a8, a9, al, ba, am, bb, bc, bd, be, bf, v int32
	var bg, bh, an, ao, cT, H, bi, bj, bk, ap, cU, cV, I, w, aq, cW int32
	var ar, x, bl, as, bm, at, bn, J, cX, au, cY, K, cZ, av, aw, c0 int32
	var ax, c1, bo, y, bp, ay, bq, c2, az, L, br, bs, aA, bt, bu, bv int32
	var r, c3, bw, aB, c4, z, c5, aC, aD, bx, by, aE, bz, aF, bA, bB int32
	var bC, bD, bE, A, bF, bG, c6, N, bH, bI, bJ, O, c7, bK, c8, c9 int32
	var da, P, bL, s, db, dc, dd, de, df, bM, Q, dg, aG, dh, di, bN int32
	var dj, dk, dl, dm, dn, do, bO, aH, dp, b, aI, dq, f, dr, ds, dt int32
	var aJ, c, aK, R, du, bP, dv, dw, dx, dy, dz, dA, dB, aL, dC, dD int32
	var dE, dF, bQ, dG, dH, dI, dJ, dK, dL, dM, dN, bR, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, dY, o, e, dZ, h, d0, d1, S, B, aM int32
	var bS, bT, bU, d2, bV, bW, bX, bY, bZ, aN, b0, b1, b2, b3, d3, b4 int32
	var aO, b5, b6, d4, aP, b7, d5, b8, i, l, d6, b9, ca, d7, cb, d8 int32
	var cc, d9, aQ, ea, T, cd, ce, eb, ec int32
	var C, D, E, aR, ed, ee, ef, U, cf, g, aS, eg, cg, ch, aT, eh int64
	var V int64
	var ei, ej, k, ci, cj, ck, W, ek, cl, el, X float64
	_, _, _, _, _, _, _ = cU, dn, dt, dK, dR, dV, d0
	Y = 0
	C = 0
	cm = m.G0
	d = cm - 112
	m.G0 = d
	cn = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Y < cn {
		goto s
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cs != 0 {
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cv = Fn24319(m, ct+76, cu, l4)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cv
	cx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cx <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 23907840
	cy = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	aV = *(*int32)(unsafe.Add(a, uint32(d+104)))
	if aV == 0 {
		goto t
	}
	cA = 168
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aV
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cA)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 5
u:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cB
c:
	m.G0 = d + 112
	return
s:
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 23907840
	co = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	aU = *(*int32)(unsafe.Add(a, uint32(d+108)))
	if aU == 0 {
		goto v
	}
	cq = 168
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aU
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 5
w:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cr
	goto c
v:
	cp = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cp)
	goto w
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	cC = m.G0
	n = cC - 80
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 23907840
	cD = *(*int32)(unsafe.Add(a, uint32(p)+188))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+aW<<4)))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+192))
	j = n + 16
	cG = 8
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cG)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24309316
	aX = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aX == 0 {
		goto x
	}
	cI = 168
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aX
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 5
y:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cJ
	Z = p + 120
	cK = *(*int32)(unsafe.Add(a, uint32(p)+188))
	aY = cK
	F = aW + base.B2i32(cE&-2 == 12)
z:
	aa = aY + F<<4
	cL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cL == 6 {
		ap = Y
		goto j
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if aZ&1 != 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+8)))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ad = base.I32_extend16_s(aZ)
	if ad&2 != 0 {
		goto B
	}
	ae = cN
C:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ad < 0 {
		goto D
	}
	t = ad >> 5
E:
	a0 = 0
	if a0 < t {
		goto F
	}
	af = a0
G:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+4)))
	if a1&1 != 0 {
		v = 255
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ag = base.I32_extend16_s(a1)
	if ag < 0 {
		goto H
	}
	G = ag >> 5
I:
	if ab < G {
		goto J
	}
	a2 = G
K:
	a3 = 0
	if a3 <= ab {
		goto L
	}
	ah = a3
M:
	a4 = G - ah
	if ac < a4 {
		goto N
	}
	a5 = a4
O:
	a6 = 0
	if a6 <= ac {
		goto P
	}
	q = a6
Q:
	if ae == 0 {
		goto R
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	a7 = t & (t >> 31) << 1
	ai = ae + a7
	if af < 0 {
		goto S
	}
	u = af
T:
	cS = base.B2i32(q < u)
	aj = base.B2i32(u < q) - cS
	if q < u {
		goto U
	}
	ak = u
V:
	if ak <= 0 {
		v = aj
		goto d
	}
	if ag&2 != 0 {
		goto W
	}
	a8 = cQ
X:
	a9 = ah<<1 + a8
	if a9 == ai {
		v = aj
		goto d
	}
	al = a9
	ba = ak + 1
	am = ai
Y:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if bb == bc {
		goto Z
	}
	v = int32(uint32(bb-bc)>>15) | 1
d:
	bg = base.I32_extend8_s(v)
aa:
	bh = bg
ab:
	an = F + 1
	if bh == 0 {
		goto ac
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+188))
	cT = *(*int32)(unsafe.Add(a, uint32(ao+an<<4)))
	if cT&-2 == 12 {
		goto ad
	}
	H = an
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(ao+H<<4)+12))
	if H < bi {
		goto af
	}
	bj = H
ag:
	bk = bj + 1
	if bk < cF {
		aY = ao
		F = bk
		goto z
	}
	ap = Y
j:
	cU = Fn26714(m, j)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	m.G0 = n + 80
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = w + 120
	cW = *(*int32)(unsafe.Add(a, uint32(w)+188))
	ar = ap
	x = cW
ah:
	bl = ar
	as = ar << 4
ai:
	bm = 16
	at = as + bm
	bn = 1
	J = bl + bn
	cX = *(*int32)(unsafe.Add(a, uint32(as+x+bm)))
	switch cX - bn {
	case 0:
		goto aj
	default:
		bl = J
		as = at
		goto ai
	case 3:
		goto ak
	case 4:
		goto al
	}
a:
	return
t:
	cz = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cz)
	goto u
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+112)) = O
	if O <= 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(c7)+244))
	if bK == 0 {
		goto l
	}
	c8 = Fn26443(m, bK, O)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+116)) = c8
l:
	da = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	if da == 0 {
		goto am
	}
an:
	aG = l2 + 8
	ei = Fn23252(m, aG, l4)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if base.F64_ne(ei, l3) != 0 {
		goto ao
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	dn = Fn23268(m, dm, aG, l2+120, l4)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l2)+116))
	if bO == 0 {
		goto m
	}
	aH = Fn12170(m, bO, 23897672, 23894368, 0)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if aH == 0 {
		goto m
	}
	b = d + 32
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aI)
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aI)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23910404
	dq = m.G0
	f = dq - 368
	m.G0 = f
	dr = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dr {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if ds == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 23897712
	dt = Fn23272(m, f+4)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+280)) = aJ
	*(*uint8)(unsafe.Add(a, uint32(f)+148)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = f + 152
	*(*uint8)(unsafe.Add(a, uint32(f)+136)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23913396
	c = f + 288
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(aK)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(aK)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23910404
	R = f + 352
	du = 17
	*(*uint8)(unsafe.Add(a, uint32(R)+10)) = uint8(du)
	bP = 0
	*(*uint16)(unsafe.Add(a, uint32(R)+8)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(R))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(f)+364)) = 9357320
	Fn23261(m, aG, c, l4)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	Fn23654(m, dw+752, f, l4)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if b != c {
		goto aq
	}
ar:
	dK = Fn23827(m, f)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
n:
	m.G0 = f + 368
	dM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dM {
		goto as
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn24321(m, l0, dT, b)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = Fn23597(m, b)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto c
x:
	cH = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cH)
	goto y
A:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+124)))
	bh = (cM ^ -1) & 1
	goto ab
B:
	ae = n + 22
	goto C
D:
	t = cO
	goto E
F:
	af = t
	goto G
H:
	G = cP
	goto I
J:
	a2 = ab
	goto K
L:
	ah = a2
	goto M
N:
	a5 = ac
	goto O
P:
	q = a5
	goto Q
R:
	bg = base.I32_extend8_s(base.B2i32(q != 0))
	goto aa
S:
	cR = Fn26959(m, ai+a7)
	a = m.M
	u = cR
	goto T
U:
	ak = q
	goto V
W:
	a8 = p + 126
	goto X
Z:
	bd = 2
	be = 1
	bf = ba - be
	if be < bf {
		al = al + bd
		ba = bf
		am = am + bd
		goto Y
	}
	v = aj
	goto d
ac:
	ap = an
	goto j
ad:
	H = F + 2
	goto ae
af:
	bj = bi
	goto ag
o:
	O = bJ
	goto k
ak:
	bJ = -1
	goto o
aj:
	O = 0
	goto k
al:
	au = at + x
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(au+10))))
	if 1 < uint32(cY) {
		N = x
		goto p
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	if uint32(K) < 32 {
		N = x
		goto p
	}
	if K&1 != 0 {
		goto at
	}
	av = *(*int32)(unsafe.Add(a, uint32(au+20)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(au+24))))
	c0 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if K&2 != 0 {
		goto au
	}
	ax = c0
av:
	c1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bo = base.I32_extend16_s(K)
	if bo < 0 {
		goto aw
	}
	y = bo >> 5
ax:
	bp = 0
	if bp < y {
		goto ay
	}
	ay = bp
az:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+4)))
	if bq&1 != 0 {
		A = 255
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	az = base.I32_extend16_s(bq)
	if az < 0 {
		goto aA
	}
	L = az >> 5
aB:
	if av < L {
		goto aC
	}
	br = L
aD:
	bs = 0
	if bs <= av {
		goto aE
	}
	aA = bs
aF:
	bt = L - aA
	if aw < bt {
		goto aG
	}
	bu = bt
aH:
	bv = 0
	if bv <= aw {
		goto aI
	}
	r = bv
aJ:
	if ax == 0 {
		goto aK
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bw = y & (y >> 31) << 1
	aB = ax + bw
	if ay < 0 {
		goto aL
	}
	z = ay
aM:
	c5 = base.B2i32(r < z)
	aC = base.B2i32(z < r) - c5
	if r < z {
		goto aN
	}
	aD = z
aO:
	if aD <= 0 {
		A = aC
		goto e
	}
	if az&2 != 0 {
		goto aP
	}
	bx = c3
aQ:
	by = aA<<1 + bx
	if by == aB {
		A = aC
		goto e
	}
	aE = by
	bz = aD + 1
	aF = aB
aR:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if bA == bB {
		goto aS
	}
	A = int32(uint32(bA-bB)>>15) | 1
e:
	bF = base.I32_extend8_s(A)
aT:
	bG = bF
aU:
	if bG == 0 {
		bJ = J
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+188))
	N = c6
p:
	bH = *(*int32)(unsafe.Add(a, uint32(at+N+12)))
	if J < bH {
		goto aV
	}
	bI = J
aW:
	ar = bI
	x = N
	goto ah
at:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+124)))
	bG = (cZ ^ -1) & 1
	goto aU
au:
	ax = I + 6
	goto av
aw:
	y = c1
	goto ax
ay:
	ay = y
	goto az
aA:
	L = c2
	goto aB
aC:
	br = av
	goto aD
aE:
	aA = br
	goto aF
aG:
	bu = aw
	goto aH
aI:
	r = bu
	goto aJ
aK:
	bF = base.I32_extend8_s(base.B2i32(r != 0))
	goto aT
aL:
	c4 = Fn26959(m, aB+bw)
	a = m.M
	z = c4
	goto aM
aN:
	aD = r
	goto aO
aP:
	bx = w + 126
	goto aQ
aS:
	bC = 2
	bD = 1
	bE = bz - bD
	if bD < bE {
		aE = aE + bC
		bz = bE
		aF = aF + bC
		goto aR
	}
	A = aC
	goto e
aV:
	bI = bH
	goto aW
am:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(P)+236))
	if bL != 0 {
		Q = bL
		goto f
	}
	s = Fn23985(m, P+76, l4)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P)+236)) = s
	dc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dc {
		goto aX
	}
	if s != 0 {
		Q = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Q = 0
f:
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+184)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(l2)+116)) = Q
	goto an
aX:
	if s != 0 {
		goto aY
	}
aZ:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(P)+236)) = bM
	Q = bM
	goto f
aY:
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	m.T0[de].(func(*base.Module, int32))(m, s)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto aZ
ao:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 23907840
	di = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(di)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	bN = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if bN == 0 {
		goto a0
	}
	dk = 168
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bN
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dk)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 5
a1:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+100))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dl
	goto c
a0:
	dj = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dj)
	goto a1
m:
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dY = m.G0
	o = dY - 80
	m.G0 = o
	e = o + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 23929980
	*(*int32)(unsafe.Add(a, uint32(e))) = 23929948
	dZ = m.G0
	h = dZ - 48
	m.G0 = h
	k = base.F64_abs(l3)
	if base.F64_eq(base.F64_trunc(k), k) != 0 {
		l = 0
		g = C
		goto b
	}
	ci = base.F64_mul(k, float64(10))
	if base.F64_eq(base.F64_trunc(ci), ci) != 0 {
		i = 1
		goto g
	}
	cj = base.F64_mul(k, float64(100))
	if base.F64_eq(base.F64_trunc(cj), cj) != 0 {
		i = 2
		goto g
	}
	ck = base.F64_mul(k, float64(1000))
	if base.F64_eq(base.F64_trunc(ck), ck) != 0 {
		i = 3
		goto g
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(h)+38)) = U
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = U
	*(*float64)(unsafe.Add(a, uint32(h))) = k
	d0 = Fn27984(m, h+16, 30, 8876684, h)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	S = h + 34
q:
	B = S + 1
	aM = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	bS = aM & 255
	if bS == 32 {
		S = B
		goto q
	}
	if 4294967290 < uint32(aM-14) {
		S = B
		goto q
	}
	bT = 1
	switch bS - 43 {
	case 0:
		bU = bT
		goto r
	default:
	case 2:
		goto a2
	}
	bV = B - 1
	bW = aM
	bX = bT
a3:
	bY = 0
	bZ = bW - 48
	if uint32(bZ) <= 9 {
		goto a4
	}
	aO = bY
a5:
	if bX != 0 {
		goto a6
	}
	b5 = aO
a7:
	b6 = 15
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	if d4 == 48 {
		goto a8
	}
	b8 = b6
a9:
	i = b8 - b5
g:
	if base.F64_eq(base.F64_trunc(l3), l3) != 0 {
		l = i
		g = C
		goto b
	}
	if i == 0 {
		l = i
		g = C
		goto b
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l3)&9223372036854775807) {
		l = i
		g = C
		goto b
	}
	if base.F64_eq(l3, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		l = i
		g = C
		goto b
	}
	W = base.F64_sub(k, base.F64_floor(k))
	switch i - 1 {
	case 0:
		goto ba
	case 1:
		goto bb
	case 2:
		goto bc
	default:
	}
	ek = Fn27915(m, float64(10), base.F64_convert_i32_s(i))
	a = m.M
	cl = base.F64_floor(base.F64_add(base.F64_mul(W, ek), float64(0.5)))
	if base.F64_ge(cl, float64(9.223372036854776e+18)) != 0 {
		goto bd
	}
	cf = base.I64_trunc_sat_f64_s(cl)
be:
	l = i
	g = cf
b:
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = k
	d6 = base.F64_lt(l3, float64(0))
	*(*uint8)(unsafe.Add(a, uint32(e)+53)) = uint8(d6)
	*(*uint8)(unsafe.Add(a, uint32(e)+54)) = uint8(base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(k)&9223372036854775807)))
	el = *(*float64)(unsafe.Add(a, uint32(e)+8))
	b9 = base.F64_eq(base.F64_abs(el), math.Float64frombits(uint64(0x7ff0000000000000)))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ca
	*(*uint8)(unsafe.Add(a, uint32(e)+55)) = uint8(b9)
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	if (b9|d7)&255 == ca {
		goto bf
	}
bg:
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+52)) = uint8(cb)
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aS
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cb
	V = aS
h:
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = V
	m.G0 = h + 48
	cc = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	if cc == 0 {
		goto bh
	}
	Fn24320(m, l0, cc, o+16)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
bi:
	m.G0 = o + 80
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto n
aq:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if dy == 1 {
		goto bj
	}
bk:
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(aL)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aR
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if dC == 1 {
		goto bl
	}
	ed = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ed
bm:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dH
	ee = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ee
	ej = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = ej
	ef = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ef
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	goto ar
bj:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn25474(m, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(dB)
	goto bk
bl:
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(dD)
	dE = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dF
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bQ
	goto bm
as:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 23907840
	dN = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dN)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	bR = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bR == 0 {
		goto bn
	}
	dP = 168
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bR
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dP)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 5
bo:
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dQ
	dR = Fn23597(m, b)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto c
bn:
	dO = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(dO)
	goto bo
r:
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	bV = B
	bW = d2
	bX = bU
	goto a3
a2:
	bU = 0
	goto r
a4:
	aN = bV + 1
	b0 = bZ
	b1 = bY
bp:
	b2 = 10
	b3 = b1*b2 - b0
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	b4 = d3 - 48
	if uint32(b4) < uint32(b2) {
		aN = aN + 1
		b0 = b4
		b1 = b3
		goto bp
	}
	aO = b3
	goto a5
a6:
	b5 = 0 - aO
	goto a7
a8:
	aP = b6
bq:
	b7 = aP - 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aP+(h+16)))))
	if d5 == 48 {
		aP = b7
		goto bq
	}
	b8 = b7
	goto a9
bc:
	l = 3
	g = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(W, float64(1000)), float64(0.5)))
	goto b
bb:
	l = 2
	g = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(W, float64(100)), float64(0.5)))
	goto b
ba:
	l = 1
	g = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(W, float64(10)), float64(0.5)))
	goto b
bd:
	cf = 9223372036854775807
	goto be
br:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = base.I64_trunc_sat_f64_s(X)
	d8 = base.F64_eq(X, base.F64_trunc(X))
	*(*uint8)(unsafe.Add(a, uint32(e)+52)) = uint8(d8)
	if g == 0 {
		goto bs
	}
	eg = base.I64_rem_s(g, int64(10))
	if eg != 0 {
		V = g
		goto h
	}
	cg = g
bt:
	ch = 10
	aT = base.I64_div_s(cg, ch)
	eh = base.I64_rem_s(aT, ch)
	if eh == 0 {
		cg = aT
		goto bt
	}
	V = aT
	goto h
bf:
	X = *(*float64)(unsafe.Add(a, uint32(e)+8))
	if base.F64_gt(base.F64_abs(X), float64(9.223372036854776e+18)) == 0 {
		goto br
	}
	goto bg
bs:
	V = 0
	goto h
bh:
	*(*int32)(unsafe.Add(a, uint32(o)+76)) = 23929664
	d9 = 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(d9)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	aQ = *(*int32)(unsafe.Add(a, uint32(o+76)))
	if aQ == 0 {
		goto bu
	}
	T = Fn26959(m, aQ)
	a = m.M
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if T <= 1023 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = T
	ce = cd | -32
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aQ
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ce)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = T + 1
bx:
	eb = *(*int32)(unsafe.Add(a, uint32(o)+76))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = eb
	goto bi
bu:
	ea = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ea)
	goto bx
bv:
	ce = cd&31 | T<<5
	goto bw
}
func Fn23661(m *base.Module, l0 int32) {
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
	Fn24990(m, y, 16135)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	f = Fn26872(m, 0, 8507219, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	h = Fn26859(m, f, 8549758, 0, l0)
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
	Fn26834(m, bL)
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
	*(*int32)(unsafe.Add(a, _consts[97])) = aD
	z = aD << 2
	A = Fn25472(m, z)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = A
	if A == 0 {
		goto q
	}
	if z != 0 {
		goto r
	}
s:
	B = Fn25428(m, b+572, l0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 25706420
	bU = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = 23911160
	Fn26857(m, f, 8549758, b+552, l0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn25433(m, b+544, B, l0)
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
	D = Fn25472(m, C)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = D
	if D == 0 {
		goto t
	}
	if C != 0 {
		goto u
	}
v:
	c = Fn25428(m, b+508, l0)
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
	E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	if E == 0 {
		goto x
	}
	b2 = Fn28022(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b2
y:
	dA = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dA
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	Fn25431(m, c, b+168, b3 - -64, l0)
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
	aF = 9226966
	*(*int32)(unsafe.Add(a, uint32(F))) = aF
	b6 = Fn28022(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = b6
	dB = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dB
	Fn25431(m, c, b+160, 128, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	G = b + 484
	aG = 9227324
	*(*int32)(unsafe.Add(a, uint32(G))) = aG
	b8 = Fn28022(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b8
	dC = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dC
	Fn25431(m, c, b+152, 129, l0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	H = b + 476
	aH = 9227031
	*(*int32)(unsafe.Add(a, uint32(H))) = aH
	ca = Fn28022(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ca
	dD = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dD
	Fn25431(m, c, b+144, 130, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	I = b + 468
	aI = 9226967
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	cc = Fn28022(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cc
	dE = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dE
	Fn25431(m, c, b+136, 192, l0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	J = b + 460
	aJ = 9227023
	*(*int32)(unsafe.Add(a, uint32(J))) = aJ
	ce = Fn28022(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ce
	dF = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dF
	Fn25431(m, c, b+128, 258, l0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	K = b + 452
	aK = 9227043
	*(*int32)(unsafe.Add(a, uint32(K))) = aK
	cg = Fn28022(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cg
	dG = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dG
	Fn25431(m, c, b+120, 259, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	L = b + 444
	aL = 9227194
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	ci = Fn28022(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ci
	dH = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dH
	Fn25431(m, c, b+112, 258, l0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	N = b + 436
	aM = 9227181
	*(*int32)(unsafe.Add(a, uint32(N))) = aM
	ck = Fn28022(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ck
	dI = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dI
	Fn25431(m, c, b+104, 259, l0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	O = b + 428
	aN = 9227168
	*(*int32)(unsafe.Add(a, uint32(O))) = aN
	cm = Fn28022(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = cm
	dJ = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dJ
	Fn25431(m, c, b+96, 260, l0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	P = b + 420
	aO = 9227148
	*(*int32)(unsafe.Add(a, uint32(P))) = aO
	co = Fn28022(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = co
	dK = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dK
	Fn25431(m, c, b+88, 261, l0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Q = b + 412
	aP = 9227142
	*(*int32)(unsafe.Add(a, uint32(Q))) = aP
	cq = Fn28022(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cq
	dL = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dL
	Fn25431(m, c, b+80, 262, l0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	R = b + 404
	aQ = 9227096
	*(*int32)(unsafe.Add(a, uint32(R))) = aQ
	cs = Fn28022(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cs
	dM = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dM
	Fn25431(m, c, b+72, 263, l0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	S = b + 396
	aR = 9227090
	*(*int32)(unsafe.Add(a, uint32(S))) = aR
	cu = Fn28022(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cu
	dN = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dN
	Fn25431(m, c, b - -64, 264, l0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	T = b + 388
	aS = 9227084
	*(*int32)(unsafe.Add(a, uint32(T))) = aS
	cw = Fn28022(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cw
	dO = *(*int64)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dO
	Fn25431(m, c, b+56, 265, l0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	U = b + 380
	aT = 9227214
	*(*int32)(unsafe.Add(a, uint32(U))) = aT
	cy = Fn28022(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cy
	dP = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dP
	Fn25431(m, c, b+48, 266, l0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	V = b + 372
	aU = 9227207
	*(*int32)(unsafe.Add(a, uint32(V))) = aU
	cA = Fn28022(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cA
	dQ = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dQ
	Fn25431(m, c, b+40, 267, l0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	W = b + 364
	aV = 9227200
	*(*int32)(unsafe.Add(a, uint32(W))) = aV
	cC = Fn28022(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = cC
	dR = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dR
	Fn25431(m, c, b+32, 268, l0)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	X = b + 356
	aW = 9227187
	*(*int32)(unsafe.Add(a, uint32(X))) = aW
	cE = Fn28022(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cE
	dS = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dS
	Fn25431(m, c, b+24, 269, l0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Y = b + 348
	aX = 9227174
	*(*int32)(unsafe.Add(a, uint32(Y))) = aX
	cG = Fn28022(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cG
	dT = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	Fn25431(m, c, b+16, 270, l0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Z = b + 340
	aY = 9227154
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY
	cI = Fn28022(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = cI
	dU = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dU
	Fn25431(m, c, b+8, 271, l0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < cK {
		goto d
	}
	aa = Fn26859(m, f, 8507225, 0, l0)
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
	du = Fn25429(m, c)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	aw = b
	ax = f
	ay = h
g:
	dw = Fn25429(m, B)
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
	Fn26834(m, aa)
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
	ab = Fn25472(m, k)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = ab
	if ab == 0 {
		goto i
	}
	a0 = 0
	a1 = base.B2i32(k == a0)
	if a1 == a0 {
		goto B
	}
C:
	p = Fn25472(m, k)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = p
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
	cP = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 23911236
	Fn26857(m, f, 8507225, b+304, l0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	ac = Fn26851(m, 9133855, 8996467, l0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 23911324
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b + 256
	Fn26855(m, ac, 8473537, b+196, l0)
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
	dc = Fn25472(m, ak)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = dc
	de = *(*int32)(unsafe.Add(a, uint32(b)+208))
	al = Fn25472(m, de<<2)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = al
	bg = *(*int32)(unsafe.Add(a, _consts[104]))
	if al != 0 {
		goto O
	}
	bh = 0
P:
	if bh == 0 {
		goto Q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, _consts[106])) = bi
	if 0 < bi {
		goto R
	}
S:
	Fn25433(m, b+180, c, l0)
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
	av = Fn25472(m, au)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[107])) = av
	if av == 0 {
		goto T
	}
	if au == 0 {
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	base.MemoryCopy(m, av, dp, au)
b:
	Fn23664(m, b+208)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	Fn23664(m, b+256)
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
	cY = Fn28022(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cY
W:
	dW = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dW
	Fn25431(m, c, b, ae+51200, l0)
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
	Fn26834(m, ac)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto I
p:
	Fn26834(m, aC)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn25560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	h8 = Fn25425(m, n, eG, eF, cL)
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
	j8 = Fn23438(m, d+12)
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
	ij = Fn25425(m, q, fc, fb, cV)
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
	im = Fn28015(m, ik, il)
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
	iH = Fn25425(m, c, f3, f2, dm)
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
	iK = Fn25425(m, c, gc, gb, dq)
	a = m.M
	aH = iK
w:
	iL = Fn28015(m, c4, c3)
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
	iT = Fn28015(m, iR, iS)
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
	i5 = Fn25425(m, b, gA, gz, dD)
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
	i7 = Fn25425(m, b, gK, gJ, dH)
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
	jT = Fn28015(m, ed, jS)
	a = m.M
	if jT != 0 {
		goto bz
	}
	hM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	jV = Fn28015(m, hM, jU)
	a = m.M
	if jV != 0 {
		goto bA
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	j2 = Fn28015(m, eg, j1)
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
	h3 = Fn25425(m, l, eu, et, cH)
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
	ib = Fn25425(m, p, eW, eV, cR)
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
	iq = Fn28015(m, io, ip)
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
	iw = Fn25425(m, c, fs, fr, c7)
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
	iF = Fn25425(m, c, fT, fS, di)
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
	iy = Fn25425(m, c, fE, fD, dd)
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
	jG = Fn25425(m, b, hB, hA, d8)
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
	i9 = Fn25425(m, b, gW, gV, dN)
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
	ju = Fn25425(m, b, hq, hp, d3)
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
	je = Fn25425(m, b, g7, g6, dU)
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
	jj = Fn25425(m, b, he, hd, dY)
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
	jM = Fn25560(m, l0, g, d+28, 1, e, l5, 0)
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
	jO = Fn25560(m, l0, g, d+28, 1, e, l5, 0)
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
	jQ = Fn25560(m, l0, g, d+28, 1, e, l5, 0)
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
	hN = Fn25651(m, cA, ed, 9357320)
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
	j0 = Fn28015(m, hP, jZ)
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
	hR = Fn25651(m, cA, ed, eg)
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
	j7 = Fn28015(m, hU, j6)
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
func Fn25819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn26986(m, l1, a3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = Fn26981(m, l1, 4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c9 = Fn26985(m, l1)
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
	Fn26986(m, l1, a3)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	z = Fn27087(m, b+140, l6)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	p = Fn27087(m, b+120, l6)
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
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 24039756
	A = c << 4
	q = Fn25472(m, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 24039756
	s = Fn25472(m, r)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 24039756
	k = Fn25472(m, 16)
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
	e = Fn25472(m, B)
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 24039756
	C = c << 3
	f = Fn25472(m, C)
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
	ap = 24039756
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24039756
	cS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn25474(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 24039756
	cU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn25474(m, cU)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	S = cW
	T = a2
h:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 24039756
	Fn25474(m, S)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn25474(m, e)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 24039756
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25474(m, cZ)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 24039756
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn25474(m, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 24039756
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn25474(m, c3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	U = b
	V = T
f:
	c5 = Fn27089(m, p)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = Fn27089(m, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 24039756
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e + d*c<<2
	if d != ah {
		goto A
	}
B:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24040040
	ak = 2
	bN = *(*int32)(unsafe.Add(a, uint32(ag+d<<(uint(ak)%32))))
	al = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	bO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bO + al*bN<<(uint(ak)%32)
	am = 88
	an = 104
	Fn25818(m, c, l+72, l+am, l+an, b+24, b+40, b+am, b+an)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 24039756
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn25474(m, bQ)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24039756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + (d+1)*c<<2
	if t < c {
		goto C
	}
	aj = t
D:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24039756
	Fn25474(m, aj)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24040040
	as = 2
	at = n << (uint(as) % 32)
	bV = *(*int32)(unsafe.Add(a, uint32(ag+at)))
	au = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	bW = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bW + au*bV<<(uint(as)%32)
	Fn25818(m, c, o+28, o+44, o+60, b+8, b+40, b+88, b+104)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + c*n<<2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24039756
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24039756
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn25474(m, b9)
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
	cL = Fn27095(m, l4, y+1, l6)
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
func Fn26241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var eu, e, bI, ev, n, d, f, ew, bJ, aa, bK, bL, bM, J, aJ, h int32
	var o, s, aK, K, bN, b, bO, aL, bP, k, bQ, bR, p, bS, aM, bT int32
	var bU, bV, bW, ab, bX, bY, ac, aN, bZ, L, b0, b1, aO, q, b2, b3 int32
	var b4, aP, b5, b6, b7, t, aQ, ex, ad, ey, ez, ae, eA, eB, aR, eC int32
	var b8, b9, eD, ca, cb, aS, cc, cd, ce, cf, cg, N, c, ch, eE, af int32
	var ci, cj, ck, u, r, v, aT, eF, ag, eG, eH, ah, eI, eJ, aU, eK int32
	var cl, cm, eL, cn, co, aV, cp, cq, cr, cs, ct, O, w, aW, eM, ai int32
	var eN, eO, aj, eP, eQ, aX, eR, cu, cv, eS, cw, cx, aY, cy, cz, cA int32
	var cB, cC, P, cD, x, aZ, eT, ak, eU, eV, al, eW, eX, a0, eY, cE int32
	var cF, eZ, cG, cH, a1, cI, cJ, cK, cL, cM, Q, y, a2, e0, am, e1 int32
	var e2, an, e3, e4, a3, e5, cN, cO, e6, cP, cQ, a4, cR, cS, cT, cU int32
	var cV, R, z, a5, e7, ao, e8, e9, ap, fa, fb, a6, fc, cW, cX, fd int32
	var cY, cZ, a7, c0, c1, c2, c3, c4, S, A, a8, fe, aq, ff, fg, ar int32
	var fh, fi, a9, fj, c5, c6, fk, c7, c8, ba, c9, da, db, dc, dd, T int32
	var B, bb, fl, as, fm, fn, at, fo, fp, bc, fq, de, df, fr, dg, dh int32
	var bd, di, dj, dk, dl, dm, U, C, be, fs, au, ft, fu, av, fv, fw int32
	var bf, fx, dn, do, fy, dp, dq, bg, dr, ds, dt, du, dv, V, D, bh int32
	var fz, aw, fA, fB, ax, fC, fD, bi, fE, dw, dx, fF, dy, dz, bj, dA int32
	var dB, dC, dD, dE, W, E, bk, fG, ay, fH, fI, az, fJ, fK, bl, fL int32
	var dF, dG, fM, dH, dI, bm, dJ, dK, dL, dM, dN, X, i, g, dO, fN int32
	var aA, dP, dQ, dR, dS, dT, fO, bn, bo, dU, fP, bp, dV, dW, F, bq int32
	var fQ, aB, fR, fS, aC, fT, fU, br, fV, dX, dY, fW, dZ, d0, bs, d1 int32
	var d2, d3, d4, d5, l, Y, d6, bt, bu, d7, fX, d8, d9, ea, bv, bw int32
	var bx, eb, G, aD, fY, ec, fZ, f0, f1, by, ed, ee, j, H, ef, eg int32
	var bz, bA, bB, eh, aE, f2, aF, ei, ej, ek, bC, f3, I, aG, el, em int32
	var bD, en, f4, f5, bE, aH, eo, bF, ep, bG, f6, eq, f7, bH, er, f8 int32
	var f9, es, et, Z, aI int32
	eu = m.G0
	e = eu - 16
	m.G0 = e
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = int32(*(*int8)(unsafe.Add(a, uint32(n)+35)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(f)+80))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(bK) < uint32(aa) {
		goto R
	}
	bL = 0
S:
	if bL != 0 {
		goto T
	}
	bM = 0
U:
	J = bJ
	aJ = bM
	h = ev
	o = ew
	s = bK
D:
	if aJ == 0 {
		goto V
	}
	if uint32(h) < uint32(bI) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = J
	Z = h
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = o
	m.G0 = e + 16
	return
R:
	bL = bJ
	goto S
T:
	bM = 1
	goto U
q:
	J = b
	aJ = 0
	h = bO
	o = H
	s = aI
	goto D
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	Z = h
	goto p
E:
	aL = 0
	if int32(1)<<(uint(b)%32)&1537 != 0 {
		goto Y
	}
	bP = aL
Z:
	if bP != 0 {
		c = aL
		goto a
	}
	if uint32(b&-160-32) < 96 {
		c = aL
		goto a
	}
	k = 16
	bQ = b - 258
	if base.B2i32(uint32(bQ) <= 15)&(int32(base.Ui32(int32(64575))>>(uint(bQ)%32))&1) != 0 {
		c = k
		goto a
	}
	bR = b & -6
	if bR == 336 {
		c = k
		goto a
	}
	p = b & -4
	if p == 280 {
		c = k
		goto a
	}
	if uint32(b&-5-313) < 2 {
		c = k
		goto a
	}
	bS = b - 321
	if base.B2i32(uint32(bS) <= 6)&(int32(base.Ui32(int32(79))>>(uint(bS)%32))&1) != 0 {
		c = k
		goto a
	}
	if p == 344 {
		c = k
		goto a
	}
	aM = b & -2
	if aM == 350 {
		c = k
		goto a
	}
	bT = b - 352
	if int32(1)<<(uint(bT)%32)&2114175039 != 0 {
		goto aa
	}
	bU = 0
ab:
	if bU != 0 {
		c = k
		goto a
	}
	bV = b - 711
	if int32(1)<<(uint(bV)%32)&5636097 != 0 {
		goto ac
	}
	bW = 0
ad:
	if bW != 0 {
		c = k
		goto a
	}
	ab = 17
	if p == 264 {
		c = ab
		goto a
	}
	bX = b - 284
	if base.B2i32(uint32(bX) < 6)&int32(base.Ui32(int32(51))>>(uint(bX)%32)) != 0 {
		c = ab
		goto a
	}
	if p == 292 {
		c = ab
		goto a
	}
	bY = b - 308
	if uint32(bY) < 58 {
		goto ae
	}
af:
	ac = 18
	if p == 372 {
		c = ac
		goto a
	}
	switch b - 7690 {
	case 0, 1, 20, 21, 54, 55, 76, 77, 86, 87, 96, 97:
		c = ac
		goto a
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 78, 79, 80, 81, 82, 83, 84, 85, 88, 89, 90, 91, 92, 93, 94, 95:
		goto ag
	default:
	}
	if uint32(b-7922) < 2 {
		c = ac
		goto a
	}
ag:
	if uint32(b-7808) < 6 {
		c = ac
		goto a
	}
	aN = 19
	if uint32(b-338) < 2 {
		c = aN
		goto a
	}
	if b == 376 {
		c = aN
		goto a
	}
	if b == 8364 {
		c = aN
		goto a
	}
	bZ = 15
	if uint32(b-3585) < 58 {
		c = bZ
		goto a
	}
	if uint32(b-3647) < 29 {
		c = bZ
		goto a
	}
	L = 14
	if bR == 274 {
		c = L
		goto a
	}
	b0 = b - 256
	if uint32(b0) < 36 {
		goto ah
	}
ai:
	if p == 296 {
		c = L
		goto a
	}
	if aM == 302 {
		c = L
		goto a
	}
	b1 = b - 310
	if uint32(b1) < 62 {
		goto aj
	}
ak:
	aO = 2
	if aM == 700 {
		c = aO
		goto a
	}
	if b == 8213 {
		c = aO
		goto a
	}
	if uint32(b-900) < 75 {
		c = aO
		goto a
	}
	q = 3
	b2 = b - 1548
	if int32(1)<<(uint(b2)%32)&557057 != 0 {
		goto al
	}
	b3 = 0
am:
	if b3 != 0 {
		c = q
		goto a
	}
	if uint32(b-1569) < 26 {
		c = q
		goto a
	}
	if uint32(b-1600) < 19 {
		c = q
		goto a
	}
	if b == 8203 {
		c = q
		goto a
	}
	if uint32(b-1632) < 14 {
		c = q
		goto a
	}
	b4 = b - 65136
	if base.B2i32(uint32(b4) < 5)&int32(base.Ui32(int32(23))>>(uint(b4)%32)) != 0 {
		c = q
		goto a
	}
	if uint32(b-65142) < 73 {
		c = q
		goto a
	}
	aP = 13
	if uint32(b-1488) < 27 {
		c = aP
		goto a
	}
	if b == 8215 {
		c = aP
		goto a
	}
	if b == 8254 {
		c = aP
		goto a
	}
	b5 = 12
	if b == 8470 {
		c = b5
		goto a
	}
	if uint32(b-1025) < 95 {
		c = b5
		goto a
	}
	b6 = 1
	b7 = b - 286
	if base.B2i32(uint32(b7) < 20)&int32(base.Ui32(int32(786435))>>(uint(b7)%32)) != 0 {
		c = b6
		goto a
	}
	if p == 536 {
		c = b6
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = e + 4
	if 65536 <= b {
		goto an
	}
ao:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+52))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(t)+200)))
	switch ey {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
		cg = -1
	}
ar:
	N = cg
r:
	if N <= 0 {
		goto as
	}
	i = N
	g = 1
b:
	if g != o {
		goto at
	}
	dS = 0
	dT = o
au:
	fO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = dS
	bo = i<<3 - 8
	dU = i + 1
av:
	fP = int32(uint32(fO) >> (uint(bo) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e+9+bn))) = uint8(fP)
	bp = 1
	dV = bn + bp
	dW = dU - bp
	if uint32(bp) < uint32(dW) {
		bn = dV
		bo = bo - 8
		dU = dW
		goto av
	}
	j = dV
	H = dT
c:
	ef = 0
	if ef < j {
		goto aw
	}
	ek = ef
	bC = s
ax:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f3 != 15 {
		aI = bC
		goto q
	}
	I = ek
	aG = bC
ay:
	if j <= I {
		aI = aG
		goto q
	}
	el = 1
	em = I + el
	if (j-I)&el != 0 {
		goto az
	}
	bE = I
aA:
	if j == em {
		aI = aG
		goto q
	}
	aH = e + 9 + bE
	eo = j - bE
aB:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ep = int32(*(*int8)(unsafe.Add(a, uint32(bF)+63)))
	bG = 1
	f6 = ep + bG
	*(*uint8)(unsafe.Add(a, uint32(bF)+63)) = uint8(f6)
	eq = 76
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(bF+ep+eq))) = uint8(f7)
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	er = int32(*(*int8)(unsafe.Add(a, uint32(bH)+63)))
	f8 = er + bG
	*(*uint8)(unsafe.Add(a, uint32(bH)+63)) = uint8(f8)
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(aH+bG))))
	*(*uint8)(unsafe.Add(a, uint32(bH+er+eq))) = uint8(f9)
	es = 2
	et = eo - es
	if et != 0 {
		aH = aH + es
		eo = et
		goto aB
	}
	aI = aG
	goto q
aC:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = 0
	b = J<<10 + bN - 56613888
	bO = h + 2
	goto E
aD:
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	Z = aK
	goto p
V:
	if uint32(bI) <= uint32(h) {
		Z = h
		goto p
	}
	if uint32(aa) <= uint32(s) {
		goto X
	}
	aK = h + 2
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if K&63488 != 55296 {
		b = K
		bO = aK
		goto E
	}
	if K&1024 != 0 {
		goto aD
	}
	J = K
	aJ = 1
	h = aK
	goto D
W:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if bN&64512 == 56320 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	Z = h
	goto p
aE:
	F = *(*int32)(unsafe.Add(a, uint32(f+r<<2)))
	bq = e + 4
	if 65536 <= b {
		goto aF
	}
aG:
	aB = *(*int32)(unsafe.Add(a, uint32(F)+52))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(F)+200)))
	switch fR {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
		d5 = -1
	}
aJ:
	l = d5
s:
	if l <= 0 {
		j = u
		H = r
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d6 = l & 3
	if d6 == 0 {
		goto aK
	}
	bt = u
	bu = l<<3 - 8
	d7 = d6
aL:
	fX = int32(uint32(Y) >> (uint(bu) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e+9+bt))) = uint8(fX)
	d8 = 1
	d9 = bt + d8
	ea = d7 - d8
	if ea != 0 {
		bt = d9
		bu = bu - 8
		d7 = ea
		goto aL
	}
	bv = d9
	bw = l & -4
aM:
	if uint32(l) < 4 {
		j = bv
		H = r
		goto c
	}
	bx = bv
	eb = bw + 4
	G = bw<<3 - 16
aN:
	aD = e + 9 + bx
	fY = int32(uint32(Y) >> (uint(G-16) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aD+3))) = uint8(fY)
	ec = 8
	fZ = int32(uint32(Y) >> (uint(G-ec) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aD+2))) = uint8(fZ)
	f0 = int32(uint32(Y) >> (uint(G) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aD+1))) = uint8(f0)
	f1 = int32(uint32(Y) >> (uint(G+ec) % 32))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(f1)
	by = 4
	ed = bx + by
	ee = eb - by
	if by < ee {
		bx = ed
		eb = ee
		G = G - 32
		goto aN
	}
	j = ed
	H = r
	goto c
as:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = e + 4
	if 65536 <= b {
		goto aO
	}
aP:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+52))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+200)))
	switch eG {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
		ct = -1
	}
aS:
	O = ct
t:
	if 0 < O {
		i = O
		g = 2
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = e + 4
	if 65536 <= b {
		goto aT
	}
aU:
	ai = *(*int32)(unsafe.Add(a, uint32(w)+52))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(w)+200)))
	switch eN {
	case 0:
		goto aV
	case 1:
		goto aW
	default:
		cC = -1
	}
aX:
	P = cC
u:
	if 0 < P {
		i = P
		g = 3
		goto b
	}
	cD = 4
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = e + cD
	if 65536 <= b {
		goto aY
	}
aZ:
	ak = *(*int32)(unsafe.Add(a, uint32(x)+52))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+200)))
	switch eU {
	case 0:
		goto a0
	case 1:
		goto a1
	default:
		cM = -1
	}
a2:
	Q = cM
v:
	if 0 < Q {
		i = Q
		g = cD
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a2 = e + 4
	if 65536 <= b {
		goto a3
	}
a4:
	am = *(*int32)(unsafe.Add(a, uint32(y)+52))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+200)))
	switch e1 {
	case 0:
		goto a5
	case 1:
		goto a6
	default:
		cV = -1
	}
a7:
	R = cV
w:
	if 0 < R {
		i = R
		g = 5
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a5 = e + 4
	if 65536 <= b {
		goto a8
	}
a9:
	ao = *(*int32)(unsafe.Add(a, uint32(z)+52))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+200)))
	switch e8 {
	case 0:
		goto ba
	case 1:
		goto bb
	default:
		c4 = -1
	}
bc:
	S = c4
x:
	if 0 < S {
		i = S
		g = 6
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a8 = e + 4
	if 65536 <= b {
		goto bd
	}
be:
	aq = *(*int32)(unsafe.Add(a, uint32(A)+52))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(A)+200)))
	switch ff {
	case 0:
		goto bf
	case 1:
		goto bg
	default:
		dd = -1
	}
bh:
	T = dd
y:
	if 0 < T {
		i = T
		g = 7
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bb = e + 4
	if 65536 <= b {
		goto bi
	}
bj:
	as = *(*int32)(unsafe.Add(a, uint32(B)+52))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(B)+200)))
	switch fm {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
		dm = -1
	}
bm:
	U = dm
z:
	if 0 < U {
		i = U
		g = 8
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+36))
	be = e + 4
	if 65536 <= b {
		goto bn
	}
bo:
	au = *(*int32)(unsafe.Add(a, uint32(C)+52))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(C)+200)))
	switch ft {
	case 0:
		goto bp
	case 1:
		goto bq
	default:
		dv = -1
	}
br:
	V = dv
A:
	if 0 < V {
		i = V
		g = 9
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bh = e + 4
	if 65536 <= b {
		goto bs
	}
bt:
	aw = *(*int32)(unsafe.Add(a, uint32(D)+52))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(D)+200)))
	switch fA {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
		dE = -1
	}
bw:
	W = dE
B:
	if 0 < W {
		i = W
		g = 10
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bk = e + 4
	if 65536 <= b {
		goto bx
	}
by:
	ay = *(*int32)(unsafe.Add(a, uint32(E)+52))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(E)+200)))
	switch fH {
	case 0:
		goto bz
	case 1:
		goto bA
	default:
		dN = -1
	}
bB:
	X = dN
C:
	if X <= 0 {
		j = 0
		H = o
		goto c
	}
	i = X
	g = 11
	goto b
a:
	if c != o {
		goto bC
	}
	u = 0
	r = o
bD:
	if r != 0 {
		goto aE
	}
	*(*uint8)(unsafe.Add(a, uint32(e+9+u))) = uint8(b)
	j = u + 1
	H = r
	goto c
Y:
	bP = base.B2i32(uint32(b) <= 10)
	goto Z
aa:
	bU = base.B2i32(uint32(bT) <= 30)
	goto ab
ac:
	bW = base.B2i32(uint32(bV) <= 22)
	goto ad
ae:
	if base.I32_wrap_i64(int64(base.Ui64(int64(216176080648667139))>>(uint(base.I64_extend_i32_u(bY))%64)))&1 != 0 {
		c = ab
		goto a
	}
	goto af
ah:
	if base.I32_wrap_i64(int64(base.Ui64(int64(51539607555))>>(uint(base.I64_extend_i32_u(b0))%64)))&1 != 0 {
		c = L
		goto a
	}
	goto ai
aj:
	if base.I32_wrap_i64(int64(base.Ui64(int64(3476497450254041191))>>(uint(base.I64_extend_i32_u(b1))%64)))&1 != 0 {
		c = L
		goto a
	}
	goto ak
al:
	b3 = base.B2i32(uint32(b2) <= 19)
	goto am
d:
	cd = *(*int32)(unsafe.Add(a, uint32(t)+224))
	if cd == 0 {
		goto bE
	}
	ce = Fn26249(m, cd, b, aQ, d)
	a = m.M
	cf = ce >> 31
	cg = ce ^ cf - cf
	goto ar
an:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(t)+201)))
	if ex&1 == 0 {
		goto d
	}
	goto ao
aq:
	eC = *(*int32)(unsafe.Add(a, uint32(t)+188))
	b8 = 2
	b9 = 1
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(ad+b>>10<<(uint(b9)%32)))))
	ca = *(*int32)(unsafe.Add(a, uint32(ad+int32(uint32(b)>>(uint(b8)%32))&252+eD<<(uint(b8)%32))))
	cb = b & 15
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(eC+ca<<5&2097120+cb<<(uint(b9)%32)))))
	if int32(uint32(ca)>>(uint(cb)%32))&65536 == 0 {
		goto bF
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS
	if uint32(aS) < 256 {
		goto bH
	}
	cc = 2
bI:
	N = cc
	goto r
ap:
	ez = *(*int32)(unsafe.Add(a, uint32(t)+188))
	ae = 1
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ad+b>>10<<(uint(ae)%32)))))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(ad+int32(uint32(b)>>3)&126+eA<<(uint(ae)%32)))))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(ez+b&15<<(uint(ae)%32)+eB<<(uint(ae)%32)))))
	if d != 0 {
		goto bJ
	}
	if uint32(aR&65535) < 3072 {
		goto d
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR & 255
	N = 1
	goto r
bJ:
	if 2047 < uint32(aR&65535) {
		goto bK
	}
	goto d
bF:
	if d != 0 {
		goto F
	}
	if uint32(b-57344) < 6400 {
		goto F
	}
	if 131071 < uint32(b-983040) {
		goto d
	}
F:
	if aS == 0 {
		goto d
	}
	goto bG
bH:
	cc = 1
	goto bI
bE:
	N = 0
	goto r
bC:
	ch = c * 5
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[108]))))
	af = 0
	ci = eE
bL:
	*(*uint8)(unsafe.Add(a, uint32(af+(e+9)))) = uint8(ci)
	cj = af + 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(af+(ch+24283713)))))
	if ck != 0 {
		af = cj
		ci = ck
		goto bL
	}
	u = cj
	r = c
	goto bD
e:
	cq = *(*int32)(unsafe.Add(a, uint32(v)+224))
	if cq == 0 {
		goto bM
	}
	cr = Fn26249(m, cq, b, aT, d)
	a = m.M
	cs = cr >> 31
	ct = cr ^ cs - cs
	goto aS
aO:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+201)))
	if eF&1 == 0 {
		goto e
	}
	goto aP
aR:
	eK = *(*int32)(unsafe.Add(a, uint32(v)+188))
	cl = 2
	cm = 1
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(ag+b>>10<<(uint(cm)%32)))))
	cn = *(*int32)(unsafe.Add(a, uint32(ag+int32(uint32(b)>>(uint(cl)%32))&252+eL<<(uint(cl)%32))))
	co = b & 15
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(eK+cn<<5&2097120+co<<(uint(cm)%32)))))
	if int32(uint32(cn)>>(uint(co)%32))&65536 == 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV
	if uint32(aV) < 256 {
		goto bP
	}
	cp = 2
bQ:
	O = cp
	goto t
aQ:
	eH = *(*int32)(unsafe.Add(a, uint32(v)+188))
	ah = 1
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(ag+b>>10<<(uint(ah)%32)))))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(ag+int32(uint32(b)>>3)&126+eI<<(uint(ah)%32)))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(eH+b&15<<(uint(ah)%32)+eJ<<(uint(ah)%32)))))
	if d != 0 {
		goto bR
	}
	if uint32(aU&65535) < 3072 {
		goto e
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU & 255
	O = 1
	goto t
bR:
	if 2047 < uint32(aU&65535) {
		goto bS
	}
	goto e
bN:
	if d != 0 {
		goto G
	}
	if uint32(b-57344) < 6400 {
		goto G
	}
	if 131071 < uint32(b-983040) {
		goto e
	}
G:
	if aV == 0 {
		goto e
	}
	goto bO
bP:
	cp = 1
	goto bQ
bM:
	O = 0
	goto t
f:
	cz = *(*int32)(unsafe.Add(a, uint32(w)+224))
	if cz == 0 {
		goto bT
	}
	cA = Fn26249(m, cz, b, aW, d)
	a = m.M
	cB = cA >> 31
	cC = cA ^ cB - cB
	goto aX
aT:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+201)))
	if eM&1 == 0 {
		goto f
	}
	goto aU
aW:
	eR = *(*int32)(unsafe.Add(a, uint32(w)+188))
	cu = 2
	cv = 1
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(ai+b>>10<<(uint(cv)%32)))))
	cw = *(*int32)(unsafe.Add(a, uint32(ai+int32(uint32(b)>>(uint(cu)%32))&252+eS<<(uint(cu)%32))))
	cx = b & 15
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(eR+cw<<5&2097120+cx<<(uint(cv)%32)))))
	if int32(uint32(cw)>>(uint(cx)%32))&65536 == 0 {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY
	if uint32(aY) < 256 {
		goto bW
	}
	cy = 2
bX:
	P = cy
	goto u
aV:
	eO = *(*int32)(unsafe.Add(a, uint32(w)+188))
	aj = 1
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(ai+b>>10<<(uint(aj)%32)))))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(ai+int32(uint32(b)>>3)&126+eP<<(uint(aj)%32)))))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(eO+b&15<<(uint(aj)%32)+eQ<<(uint(aj)%32)))))
	if d != 0 {
		goto bY
	}
	if uint32(aX&65535) < 3072 {
		goto f
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX & 255
	P = 1
	goto u
bY:
	if 2047 < uint32(aX&65535) {
		goto bZ
	}
	goto f
bU:
	if d != 0 {
		goto H
	}
	if uint32(b-57344) < 6400 {
		goto H
	}
	if 131071 < uint32(b-983040) {
		goto f
	}
H:
	if aY == 0 {
		goto f
	}
	goto bV
bW:
	cy = 1
	goto bX
bT:
	P = 0
	goto u
g:
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+224))
	if cJ == 0 {
		goto b0
	}
	cK = Fn26249(m, cJ, b, aZ, d)
	a = m.M
	cL = cK >> 31
	cM = cK ^ cL - cL
	goto a2
aY:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+201)))
	if eT&1 == 0 {
		goto g
	}
	goto aZ
a1:
	eY = *(*int32)(unsafe.Add(a, uint32(x)+188))
	cE = 2
	cF = 1
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(ak+b>>10<<(uint(cF)%32)))))
	cG = *(*int32)(unsafe.Add(a, uint32(ak+int32(uint32(b)>>(uint(cE)%32))&252+eZ<<(uint(cE)%32))))
	cH = b & 15
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(eY+cG<<5&2097120+cH<<(uint(cF)%32)))))
	if int32(uint32(cG)>>(uint(cH)%32))&65536 == 0 {
		goto b1
	}
b2:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1
	if uint32(a1) < 256 {
		goto b3
	}
	cI = 2
b4:
	Q = cI
	goto v
a0:
	eV = *(*int32)(unsafe.Add(a, uint32(x)+188))
	al = 1
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(ak+b>>10<<(uint(al)%32)))))
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(ak+int32(uint32(b)>>3)&126+eW<<(uint(al)%32)))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(eV+b&15<<(uint(al)%32)+eX<<(uint(al)%32)))))
	if d != 0 {
		goto b5
	}
	if uint32(a0&65535) < 3072 {
		goto g
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0 & 255
	Q = 1
	goto v
b5:
	if 2047 < uint32(a0&65535) {
		goto b6
	}
	goto g
b1:
	if d != 0 {
		goto I
	}
	if uint32(b-57344) < 6400 {
		goto I
	}
	if 131071 < uint32(b-983040) {
		goto g
	}
I:
	if a1 == 0 {
		goto g
	}
	goto b2
b3:
	cI = 1
	goto b4
b0:
	Q = 0
	goto v
h:
	cS = *(*int32)(unsafe.Add(a, uint32(y)+224))
	if cS == 0 {
		goto b7
	}
	cT = Fn26249(m, cS, b, a2, d)
	a = m.M
	cU = cT >> 31
	cV = cT ^ cU - cU
	goto a7
a3:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+201)))
	if e0&1 == 0 {
		goto h
	}
	goto a4
a6:
	e5 = *(*int32)(unsafe.Add(a, uint32(y)+188))
	cN = 2
	cO = 1
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(am+b>>10<<(uint(cO)%32)))))
	cP = *(*int32)(unsafe.Add(a, uint32(am+int32(uint32(b)>>(uint(cN)%32))&252+e6<<(uint(cN)%32))))
	cQ = b & 15
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(e5+cP<<5&2097120+cQ<<(uint(cO)%32)))))
	if int32(uint32(cP)>>(uint(cQ)%32))&65536 == 0 {
		goto b8
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4
	if uint32(a4) < 256 {
		goto ca
	}
	cR = 2
cb:
	R = cR
	goto w
a5:
	e2 = *(*int32)(unsafe.Add(a, uint32(y)+188))
	an = 1
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(am+b>>10<<(uint(an)%32)))))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(am+int32(uint32(b)>>3)&126+e3<<(uint(an)%32)))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(e2+b&15<<(uint(an)%32)+e4<<(uint(an)%32)))))
	if d != 0 {
		goto cc
	}
	if uint32(a3&65535) < 3072 {
		goto h
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3 & 255
	R = 1
	goto w
cc:
	if 2047 < uint32(a3&65535) {
		goto cd
	}
	goto h
b8:
	if d != 0 {
		goto J
	}
	if uint32(b-57344) < 6400 {
		goto J
	}
	if 131071 < uint32(b-983040) {
		goto h
	}
J:
	if a4 == 0 {
		goto h
	}
	goto b9
ca:
	cR = 1
	goto cb
b7:
	R = 0
	goto w
i:
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+224))
	if c1 == 0 {
		goto ce
	}
	c2 = Fn26249(m, c1, b, a5, d)
	a = m.M
	c3 = c2 >> 31
	c4 = c2 ^ c3 - c3
	goto bc
a8:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+201)))
	if e7&1 == 0 {
		goto i
	}
	goto a9
bb:
	fc = *(*int32)(unsafe.Add(a, uint32(z)+188))
	cW = 2
	cX = 1
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(ao+b>>10<<(uint(cX)%32)))))
	cY = *(*int32)(unsafe.Add(a, uint32(ao+int32(uint32(b)>>(uint(cW)%32))&252+fd<<(uint(cW)%32))))
	cZ = b & 15
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(fc+cY<<5&2097120+cZ<<(uint(cX)%32)))))
	if int32(uint32(cY)>>(uint(cZ)%32))&65536 == 0 {
		goto cf
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7
	if uint32(a7) < 256 {
		goto ch
	}
	c0 = 2
ci:
	S = c0
	goto x
ba:
	e9 = *(*int32)(unsafe.Add(a, uint32(z)+188))
	ap = 1
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(ao+b>>10<<(uint(ap)%32)))))
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(ao+int32(uint32(b)>>3)&126+fa<<(uint(ap)%32)))))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(e9+b&15<<(uint(ap)%32)+fb<<(uint(ap)%32)))))
	if d != 0 {
		goto cj
	}
	if uint32(a6&65535) < 3072 {
		goto i
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6 & 255
	S = 1
	goto x
cj:
	if 2047 < uint32(a6&65535) {
		goto ck
	}
	goto i
cf:
	if d != 0 {
		goto K
	}
	if uint32(b-57344) < 6400 {
		goto K
	}
	if 131071 < uint32(b-983040) {
		goto i
	}
K:
	if a7 == 0 {
		goto i
	}
	goto cg
ch:
	c0 = 1
	goto ci
ce:
	S = 0
	goto x
j:
	da = *(*int32)(unsafe.Add(a, uint32(A)+224))
	if da == 0 {
		goto cl
	}
	db = Fn26249(m, da, b, a8, d)
	a = m.M
	dc = db >> 31
	dd = db ^ dc - dc
	goto bh
bd:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(A)+201)))
	if fe&1 == 0 {
		goto j
	}
	goto be
bg:
	fj = *(*int32)(unsafe.Add(a, uint32(A)+188))
	c5 = 2
	c6 = 1
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(aq+b>>10<<(uint(c6)%32)))))
	c7 = *(*int32)(unsafe.Add(a, uint32(aq+int32(uint32(b)>>(uint(c5)%32))&252+fk<<(uint(c5)%32))))
	c8 = b & 15
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(fj+c7<<5&2097120+c8<<(uint(c6)%32)))))
	if int32(uint32(c7)>>(uint(c8)%32))&65536 == 0 {
		goto cm
	}
cn:
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba
	if uint32(ba) < 256 {
		goto co
	}
	c9 = 2
cp:
	T = c9
	goto y
bf:
	fg = *(*int32)(unsafe.Add(a, uint32(A)+188))
	ar = 1
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(aq+b>>10<<(uint(ar)%32)))))
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(aq+int32(uint32(b)>>3)&126+fh<<(uint(ar)%32)))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(fg+b&15<<(uint(ar)%32)+fi<<(uint(ar)%32)))))
	if d != 0 {
		goto cq
	}
	if uint32(a9&65535) < 3072 {
		goto j
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9 & 255
	T = 1
	goto y
cq:
	if 2047 < uint32(a9&65535) {
		goto cr
	}
	goto j
cm:
	if d != 0 {
		goto L
	}
	if uint32(b-57344) < 6400 {
		goto L
	}
	if 131071 < uint32(b-983040) {
		goto j
	}
L:
	if ba == 0 {
		goto j
	}
	goto cn
co:
	c9 = 1
	goto cp
cl:
	T = 0
	goto y
k:
	dj = *(*int32)(unsafe.Add(a, uint32(B)+224))
	if dj == 0 {
		goto cs
	}
	dk = Fn26249(m, dj, b, bb, d)
	a = m.M
	dl = dk >> 31
	dm = dk ^ dl - dl
	goto bm
bi:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(B)+201)))
	if fl&1 == 0 {
		goto k
	}
	goto bj
bl:
	fq = *(*int32)(unsafe.Add(a, uint32(B)+188))
	de = 2
	df = 1
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(as+b>>10<<(uint(df)%32)))))
	dg = *(*int32)(unsafe.Add(a, uint32(as+int32(uint32(b)>>(uint(de)%32))&252+fr<<(uint(de)%32))))
	dh = b & 15
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(fq+dg<<5&2097120+dh<<(uint(df)%32)))))
	if int32(uint32(dg)>>(uint(dh)%32))&65536 == 0 {
		goto ct
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd
	if uint32(bd) < 256 {
		goto cv
	}
	di = 2
cw:
	U = di
	goto z
bk:
	fn = *(*int32)(unsafe.Add(a, uint32(B)+188))
	at = 1
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(as+b>>10<<(uint(at)%32)))))
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(as+int32(uint32(b)>>3)&126+fo<<(uint(at)%32)))))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(fn+b&15<<(uint(at)%32)+fp<<(uint(at)%32)))))
	if d != 0 {
		goto cx
	}
	if uint32(bc&65535) < 3072 {
		goto k
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc & 255
	U = 1
	goto z
cx:
	if 2047 < uint32(bc&65535) {
		goto cy
	}
	goto k
ct:
	if d != 0 {
		goto M
	}
	if uint32(b-57344) < 6400 {
		goto M
	}
	if 131071 < uint32(b-983040) {
		goto k
	}
M:
	if bd == 0 {
		goto k
	}
	goto cu
cv:
	di = 1
	goto cw
cs:
	U = 0
	goto z
l:
	ds = *(*int32)(unsafe.Add(a, uint32(C)+224))
	if ds == 0 {
		goto cz
	}
	dt = Fn26249(m, ds, b, be, d)
	a = m.M
	du = dt >> 31
	dv = dt ^ du - du
	goto br
bn:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(C)+201)))
	if fs&1 == 0 {
		goto l
	}
	goto bo
bq:
	fx = *(*int32)(unsafe.Add(a, uint32(C)+188))
	dn = 2
	do = 1
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(au+b>>10<<(uint(do)%32)))))
	dp = *(*int32)(unsafe.Add(a, uint32(au+int32(uint32(b)>>(uint(dn)%32))&252+fy<<(uint(dn)%32))))
	dq = b & 15
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(fx+dp<<5&2097120+dq<<(uint(do)%32)))))
	if int32(uint32(dp)>>(uint(dq)%32))&65536 == 0 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(be))) = bg
	if uint32(bg) < 256 {
		goto cC
	}
	dr = 2
cD:
	V = dr
	goto A
bp:
	fu = *(*int32)(unsafe.Add(a, uint32(C)+188))
	av = 1
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(au+b>>10<<(uint(av)%32)))))
	fw = int32(*(*uint16)(unsafe.Add(a, uint32(au+int32(uint32(b)>>3)&126+fv<<(uint(av)%32)))))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(fu+b&15<<(uint(av)%32)+fw<<(uint(av)%32)))))
	if d != 0 {
		goto cE
	}
	if uint32(bf&65535) < 3072 {
		goto l
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(be))) = bf & 255
	V = 1
	goto A
cE:
	if 2047 < uint32(bf&65535) {
		goto cF
	}
	goto l
cA:
	if d != 0 {
		goto N
	}
	if uint32(b-57344) < 6400 {
		goto N
	}
	if 131071 < uint32(b-983040) {
		goto l
	}
N:
	if bg == 0 {
		goto l
	}
	goto cB
cC:
	dr = 1
	goto cD
cz:
	V = 0
	goto A
m:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+224))
	if dB == 0 {
		goto cG
	}
	dC = Fn26249(m, dB, b, bh, d)
	a = m.M
	dD = dC >> 31
	dE = dC ^ dD - dD
	goto bw
bs:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(D)+201)))
	if fz&1 == 0 {
		goto m
	}
	goto bt
bv:
	fE = *(*int32)(unsafe.Add(a, uint32(D)+188))
	dw = 2
	dx = 1
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(aw+b>>10<<(uint(dx)%32)))))
	dy = *(*int32)(unsafe.Add(a, uint32(aw+int32(uint32(b)>>(uint(dw)%32))&252+fF<<(uint(dw)%32))))
	dz = b & 15
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(fE+dy<<5&2097120+dz<<(uint(dx)%32)))))
	if int32(uint32(dy)>>(uint(dz)%32))&65536 == 0 {
		goto cH
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj
	if uint32(bj) < 256 {
		goto cJ
	}
	dA = 2
cK:
	W = dA
	goto B
bu:
	fB = *(*int32)(unsafe.Add(a, uint32(D)+188))
	ax = 1
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(aw+b>>10<<(uint(ax)%32)))))
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(aw+int32(uint32(b)>>3)&126+fC<<(uint(ax)%32)))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(fB+b&15<<(uint(ax)%32)+fD<<(uint(ax)%32)))))
	if d != 0 {
		goto cL
	}
	if uint32(bi&65535) < 3072 {
		goto m
	}
cM:
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi & 255
	W = 1
	goto B
cL:
	if 2047 < uint32(bi&65535) {
		goto cM
	}
	goto m
cH:
	if d != 0 {
		goto O
	}
	if uint32(b-57344) < 6400 {
		goto O
	}
	if 131071 < uint32(b-983040) {
		goto m
	}
O:
	if bj == 0 {
		goto m
	}
	goto cI
cJ:
	dA = 1
	goto cK
cG:
	W = 0
	goto B
n:
	dK = *(*int32)(unsafe.Add(a, uint32(E)+224))
	if dK == 0 {
		goto cN
	}
	dL = Fn26249(m, dK, b, bk, d)
	a = m.M
	dM = dL >> 31
	dN = dL ^ dM - dM
	goto bB
bx:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(E)+201)))
	if fG&1 == 0 {
		goto n
	}
	goto by
bA:
	fL = *(*int32)(unsafe.Add(a, uint32(E)+188))
	dF = 2
	dG = 1
	fM = int32(*(*uint16)(unsafe.Add(a, uint32(ay+b>>10<<(uint(dG)%32)))))
	dH = *(*int32)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>(uint(dF)%32))&252+fM<<(uint(dF)%32))))
	dI = b & 15
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(fL+dH<<5&2097120+dI<<(uint(dG)%32)))))
	if int32(uint32(dH)>>(uint(dI)%32))&65536 == 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm
	if uint32(bm) < 256 {
		goto cQ
	}
	dJ = 2
cR:
	X = dJ
	goto C
bz:
	fI = *(*int32)(unsafe.Add(a, uint32(E)+188))
	az = 1
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(ay+b>>10<<(uint(az)%32)))))
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>3)&126+fJ<<(uint(az)%32)))))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(fI+b&15<<(uint(az)%32)+fK<<(uint(az)%32)))))
	if d != 0 {
		goto cS
	}
	if uint32(bl&65535) < 3072 {
		goto n
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl & 255
	X = 1
	goto C
cS:
	if 2047 < uint32(bl&65535) {
		goto cT
	}
	goto n
cO:
	if d != 0 {
		goto P
	}
	if uint32(b-57344) < 6400 {
		goto P
	}
	if 131071 < uint32(b-983040) {
		goto n
	}
P:
	if bm == 0 {
		goto n
	}
	goto cP
cQ:
	dJ = 1
	goto cR
cN:
	X = 0
	goto C
at:
	dO = g * 5
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[108]))))
	aA = 0
	dP = fN
cU:
	*(*uint8)(unsafe.Add(a, uint32(aA+(e+9)))) = uint8(dP)
	dQ = aA + 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aA+(dO+24283713)))))
	if dR != 0 {
		aA = dQ
		dP = dR
		goto cU
	}
	dS = dQ
	dT = g
	goto au
o:
	d2 = *(*int32)(unsafe.Add(a, uint32(F)+224))
	if d2 == 0 {
		goto cV
	}
	d3 = Fn26249(m, d2, b, bq, d)
	a = m.M
	d4 = d3 >> 31
	d5 = d3 ^ d4 - d4
	goto aJ
aF:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+201)))
	if fQ&1 == 0 {
		goto o
	}
	goto aG
aI:
	fV = *(*int32)(unsafe.Add(a, uint32(F)+188))
	dX = 2
	dY = 1
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(aB+b>>10<<(uint(dY)%32)))))
	dZ = *(*int32)(unsafe.Add(a, uint32(aB+int32(uint32(b)>>(uint(dX)%32))&252+fW<<(uint(dX)%32))))
	d0 = b & 15
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(fV+dZ<<5&2097120+d0<<(uint(dY)%32)))))
	if int32(uint32(dZ)>>(uint(d0)%32))&65536 == 0 {
		goto cW
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs
	if uint32(bs) < 256 {
		goto cY
	}
	d1 = 2
cZ:
	l = d1
	goto s
aH:
	fS = *(*int32)(unsafe.Add(a, uint32(F)+188))
	aC = 1
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(aB+b>>10<<(uint(aC)%32)))))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(aB+int32(uint32(b)>>3)&126+fT<<(uint(aC)%32)))))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(fS+b&15<<(uint(aC)%32)+fU<<(uint(aC)%32)))))
	if d != 0 {
		goto c0
	}
	if uint32(br&65535) < 3072 {
		goto o
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(bq))) = br & 255
	l = 1
	goto s
c0:
	if 2047 < uint32(br&65535) {
		goto c1
	}
	goto o
cW:
	if d != 0 {
		goto Q
	}
	if uint32(b-57344) < 6400 {
		goto Q
	}
	if 131071 < uint32(b-983040) {
		goto o
	}
Q:
	if bs == 0 {
		goto o
	}
	goto cX
cY:
	d1 = 1
	goto cZ
cV:
	l = 0
	goto s
aK:
	bv = u
	bw = l
	goto aM
c2:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	I = bz
	aG = aE
	goto ay
aw:
	eg = aa - s
	if uint32(eg) <= uint32(aa) {
		goto c3
	}
	bz = 0
c4:
	bA = bz
	bB = e + 9
	eh = j
	aE = s
c5:
	if bA == 0 {
		goto c2
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(f2)
	aF = 1
	ei = aE + aF
	ej = eh - aF
	if ej != 0 {
		bA = bA - aF
		bB = bB + aF
		eh = ej
		aE = ei
		goto c5
	}
	ek = j
	bC = ei
	goto ax
c3:
	bz = eg
	goto c4
az:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	en = int32(*(*int8)(unsafe.Add(a, uint32(bD)+63)))
	f4 = en + 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+63)) = uint8(f4)
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+9+I))))
	*(*uint8)(unsafe.Add(a, uint32(bD+en+76))) = uint8(f5)
	bE = em
	goto aA
}
func Fn26370(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a5&15)+uint32(_consts[109]))))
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
	bP = 24298664
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	cT = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bQ = 0
	cV = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	cW = Fn26357(m, i, cT, y, c+8, bP, c+12, cU+H, bQ, -1, cV, l2)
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
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aq)>>4))+uint32(_consts[110]))))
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
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(B&15)+uint32(_consts[109]))))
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
	cB = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[111])))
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
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[109]))))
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
func Fn26937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var E, bI, d, aO, bJ, Y, aP, k, Z, l, aQ, n, aR, F, aS, b int32
	var h, aT, bK, aU, bL, bM, bN, G, bO, aV, au, aW, aX, aY, aZ, bP int32
	var bQ, bR, a0, bS, s, H, a1, t, a2, aa, av, aw, ax, ay, bT, a3 int32
	var bU, ab, a4, a5, a6, a7, i, o, u, a8, a9, I, ba, J, K, bb int32
	var c, ac, bV, bc, bW, bX, bY, L, bZ, bd, be, ad, az, bf, bg, N int32
	var ae, O, af, aA, b0, bh, b1, bi, aB, P, b2, bj, bk, bl, aC, bm int32
	var b3, b4, ag, b5, w, b6, x, bn, bo, ah, aD, b7, aE, bp, bq, Q int32
	var ai, R, aj, br, aF, S, ak, al, v, e, j, f, aG, bs, bt, b8 int32
	var aH, aI, bu, am, bv, y, b9, aJ, bw, bx, p, by, aK, bz, ca, z int32
	var an, T, U, ao, ap, aq, ar, A, g, B, q, V, bA, r, as, bB int32
	var cb, C, cc, aL, bC, bD, W, cd, bE, ce, D, cf, aM, bF, bG, X int32
	var at, cg, ch, bH int32
	var aN int64
	E = 0
	bI = m.G0
	d = bI - 32
	m.G0 = d
	if l0 == 4 {
		goto G
	}
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aN
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aN
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(d))) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l6
	if l0 == 2 {
		goto H
	}
	br = 24076352
I:
	aF = l1 & 16384
	S = 0
	ak = E
	al = E
u:
	if l6 <= S {
		goto J
	}
	v = S
	e = ak
	j = al
K:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l5+v<<1))))
	if uint32(f) <= 382 {
		goto L
	}
	if 55295 < uint32(f) {
		ao = v
		ap = f
		aq = e
		ar = j
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, _consts[112]))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(bt+int32(uint32(f)>>4)&4094))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(bt+b8<<3+f&31<<1))))
	if aH&8 != 0 {
		ao = v
		ap = f
		aq = e
		ar = j
		goto e
	}
	aI = v + 1
	bu = base.I32_extend16_s(aH) >> 7
	if bu == 0 {
		z = aI
		an = f
		T = e
		U = j
		goto f
	}
	if aH&3 != 1 {
		z = aI
		an = f
		T = e
		U = j
		goto f
	}
	am = aI
	bv = bu
M:
	y = am + (j ^ -1)
	if y <= 0 {
		goto N
	}
	if l7 != 0 {
		goto O
	}
P:
	if aF != 0 {
		goto Q
	}
	if uint32(e^2147483647) < uint32(y) {
		goto v
	}
	aJ = e + y
	if l4 < aJ {
		p = aJ
		goto k
	}
	bw = 1
	if y <= 0 {
		goto w
	}
	bx = y << 1
	if bx == 0 {
		goto w
	}
	base.MemoryCopy(m, l3+e<<(uint(bw)%32), l5+j<<(uint(bw)%32), bx)
w:
	p = aJ
k:
	if p < 0 {
		goto v
	}
	by = f + bv
	if p < l4 {
		goto R
	}
	if p == 2147483647 {
		aK = -1
		goto S
	}
T:
	aK = p + 1
S:
	if l7 != 0 {
		goto U
	}
V:
	if 0 <= aK {
		z = am
		an = by
		T = aK
		U = am
		goto f
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 8
x:
	at = 0
y:
	cg = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < cg {
		goto b
	}
	if l4 < at {
		goto W
	}
	if l7 == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < ch {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l7)+20))
	if bH <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = bH
b:
	m.G0 = d + 32
	return at
G:
	aO = 0
	bJ = m.G0
	Y = bJ - 16
	m.G0 = Y
	if l6 <= aO {
		aj = E
		goto l
	}
	aP = l1 & 16384
	k = aO
	Z = E
	l = E
X:
	aQ = 1
	n = k + aQ
	aR = l5 + k<<(uint(aQ)%32)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if F&64512 != 55296 {
		b = F
		h = n
		goto m
	}
	if l6 == n {
		b = F
		h = n
		goto m
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l5+n<<1))))
	if aS&64512 != 56320 {
		b = F
		h = n
		goto m
	}
	b = F<<10 + aS - 56613888
	h = k + 2
m:
	aT = Z & 1
	if uint32(b) <= 55295 {
		goto Y
	}
	if uint32(b) <= 65535 {
		goto Z
	}
	if 1114111 < uint32(b) {
		G = 3596
		goto g
	}
	if 919551 < uint32(b) {
		G = 13540
		goto g
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[113]))))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+bM<<1)+uint32(_consts[114]))))
	G = b&31 + bN<<2
g:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[114]))))
	aV = bO & 7
	if aV&4 != 0 {
		goto aa
	}
	au = base.B2i32(aV != 0)
ab:
	if uint32(b-8487) < 4294959689 {
		goto h
	}
	if uint32(b-1024) < 6912 {
		goto h
	}
	if uint32(b) < 1024 {
		goto ac
	}
	if 8192 <= uint32(b) {
		goto ad
	}
	aW = 24329232
	aX = -15872
ae:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX+(aW+b<<1)))))
	if aY == 0 {
		goto h
	}
	s = aY
af:
	H = s & 1023
	if s&4096 == 0 {
		t = s
		goto n
	}
	if Z&6 == 0 {
		t = s
		goto n
	}
	switch H - 921 {
	case 0, 12:
		goto ag
	default:
		t = s
	}
n:
	a2 = int32(uint32(t)>>13) & 1
	aa = t & 16384
	if l6 <= h {
		i = h
		o = t
		u = a2
		goto z
	}
	av = h
	aw = l5 + h<<1
	ax = t
	ay = a2
ah:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	a3 = bT - 768
	if uint32(a3) <= 69 {
		goto ai
	}
	ab = 0
aj:
	if ab == 0 {
		i = av
		o = ax
		u = ay
		goto z
	}
	a4 = ab | ax
	a5 = 1
	a6 = int32(uint32(ab)>>13)&a5 + ay
	a7 = av + a5
	if l6 != a7 {
		av = a7
		aw = aw + 2
		ax = a4
		ay = a6
		goto ah
	}
	i = l6
	o = a4
	u = a6
z:
	if aa != 0 {
		goto ak
	}
	a8 = 2
al:
	if o&53248 == 20480 {
		goto am
	}
	a9 = 0
an:
	if H != 919 {
		goto c
	}
	if o&16384 == 0 {
		goto c
	}
	if u != 0 {
		goto c
	}
	if aT != 0 {
		goto c
	}
	I = i
ao:
	if l6 <= I {
		goto ap
	}
	ba = 1
	J = I + ba
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l5+I<<(uint(ba)%32)))))
	if K&64512 != 55296 {
		c = K
		ac = J
		goto o
	}
	if l6 == J {
		c = K
		ac = J
		goto o
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l5+J<<1))))
	if bb&64512 != 56320 {
		c = K
		ac = J
		goto o
	}
	c = K<<10 + bb - 56613888
	ac = I + 2
o:
	if uint32(c) <= 55295 {
		goto aq
	}
	if uint32(c) <= 65535 {
		goto ar
	}
	if 1114111 < uint32(c) {
		L = 3596
		goto i
	}
	if 919551 < uint32(c) {
		L = 13540
		goto i
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[113]))))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bX<<1)+uint32(_consts[114]))))
	L = c&31 + bY<<2
i:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[114]))))
	bd = bZ & 7
	if bd&4 != 0 {
		I = ac
		goto ao
	}
	if bd != 0 {
		goto c
	}
ap:
	if aa != 0 {
		goto as
	}
	be = 919
at:
	N = o
	ae = base.B2i32(aa != 0)
	O = be
	af = base.B2i32(aa == 0)
p:
	aA = au | a9
	if aP|l7 == 0 {
		goto j
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	bh = base.B2i32(O != b0) | base.B2i32(u != 0)
	if N&98304 != 0 {
		goto au
	}
	aB = bh
	P = n
av:
	if ae == 0 {
		goto aw
	}
	bk = aB
	bl = P
ax:
	aC = i - k
	bm = bl - k + u
	if bk|base.B2i32(aC != bm) != 0 {
		goto ay
	}
	if l7 != 0 {
		goto az
	}
aA:
	if aP == 0 {
		goto j
	}
	Q = i
	ai = aA
	R = l
q:
	if Q < l6 {
		k = Q
		Z = ai
		l = R
		goto X
	}
	aj = R
l:
	m.G0 = Y + 16
	at = aj
	goto y
Y:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[114]))))
	G = b&31 + bK<<2
	goto g
Z:
	if uint32(b) < 56320 {
		goto aB
	}
	aU = 0
aC:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+aU)+uint32(_consts[114]))))
	G = b&31 + bL<<2
	goto g
aB:
	aU = 640
	goto aC
aa:
	au = aT
	goto ab
h:
	aZ = 0
	bP = Fn26103(m, b, aZ, aZ, Y+12, 4)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	a0 = Fn26934(m, l3, l, l4, bP, bR, h-k, l1, l7)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if a0 < 0 {
		goto aD
	}
	Q = h
	ai = au
	R = a0
	goto q
ad:
	if b == 8486 {
		s = 5033
		goto af
	}
	goto h
ac:
	aW = 24328944
	aX = -1760
	goto ae
a:
	return 0
aD:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 8
	aj = 0
	goto l
ag:
	if Z&4 != 0 {
		goto aE
	}
	a1 = 65536
aF:
	t = a1 | s
	goto n
aE:
	a1 = 32768
	goto aF
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[115])))
	ab = bU
	goto aj
ak:
	a8 = 4
	goto al
am:
	a9 = a8
	goto an
c:
	ad = 0
	az = 1
	if o&32768 == ad {
		N = o
		ae = az
		O = H
		af = ad
		goto p
	}
	switch H - 921 {
	case 0:
		goto aG
	default:
		N = o
		ae = az
		O = H
		af = ad
		goto p
	case 12:
		goto aH
	}
aq:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[114]))))
	L = c&31 + bV<<2
	goto i
ar:
	if uint32(c) < 56320 {
		goto aI
	}
	bc = 0
aJ:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+bc)+uint32(_consts[114]))))
	L = c&31 + bW<<2
	goto i
aI:
	bc = 640
	goto aJ
as:
	be = 905
	goto at
A:
	N = bg
	ae = az
	O = bf
	af = ad
	goto p
aH:
	bf = 939
	bg = 0
	goto A
aG:
	bf = 938
	bg = 0
	goto A
j:
	if l < l4 {
		goto aK
	}
	if l == 2147483647 {
		goto d
	}
aL:
	ag = l + 1
	if N&98304 != 0 {
		goto aM
	}
	w = ag
aN:
	if af != 0 {
		goto aO
	}
	x = w
aP:
	if x < 0 {
		goto B
	}
	if u <= 0 {
		goto B
	}
	bn = 1
	bo = u + bn
	ah = x
	aD = l3 + x<<(uint(bn)%32)
aQ:
	if ah < l4 {
		goto aR
	}
	if ah == 2147483647 {
		goto d
	}
aS:
	aE = 1
	bp = ah + aE
	bq = bo - aE
	if uint32(aE) < uint32(bq) {
		bo = bq
		ah = bp
		aD = aD + 2
		goto aQ
	}
	Q = i
	ai = aA
	R = bp
	goto q
au:
	if n < i {
		goto aT
	}
	bi = 1
aU:
	aB = bh | bi
	P = k + 2
	goto av
aT:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l5+n<<1))))
	bi = base.B2i32(b1 != 776)
	goto aU
aw:
	if P < i {
		goto aV
	}
	bj = 1
aW:
	bk = aB | bj
	bl = P + 1
	goto ax
aV:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(l5+P<<1))))
	bj = base.B2i32(b2 != 769)
	goto aW
ay:
	if l7 == 0 {
		goto j
	}
	Fn25487(m, l7, aC, bm)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto j
az:
	Fn25486(m, l7, aC)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto aA
d:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 8
	aj = 0
	goto l
aK:
	*(*uint16)(unsafe.Add(a, uint32(l3+l<<1))) = uint16(O)
	goto aL
aM:
	if ag < l4 {
		goto aX
	}
	if ag == 2147483647 {
		goto d
	}
aY:
	w = l + 2
	goto aN
aX:
	b5 = 776
	*(*uint16)(unsafe.Add(a, uint32(l3+ag<<1))) = uint16(b5)
	goto aY
B:
	if 0 <= x {
		Q = i
		ai = aA
		R = x
		goto q
	}
	goto d
aO:
	if w < l4 {
		goto aZ
	}
	if w == 2147483647 {
		goto d
	}
a0:
	x = w + 1
	goto aP
aZ:
	b6 = 769
	*(*uint16)(unsafe.Add(a, uint32(l3+w<<1))) = uint16(b6)
	goto a0
aR:
	b7 = 921
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(b7)
	goto aS
H:
	br = 24076736
	goto I
a1:
	D = q - B
	if D <= 0 {
		goto a2
	}
	if l7 != 0 {
		goto a3
	}
a4:
	if aF != 0 {
		goto a5
	}
	if uint32(g^2147483647) < uint32(D) {
		goto a6
	}
	aM = D + g
	if l4 < aM {
		X = aM
		goto r
	}
	bF = 1
	if D <= 0 {
		goto C
	}
	bG = D << 1
	if bG == 0 {
		goto C
	}
	base.MemoryCopy(m, l3+g<<(uint(bF)%32), l5+B<<(uint(bF)%32), bG)
C:
	X = aM
r:
	if 0 <= X {
		at = X
		goto y
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 8
	goto x
a7:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 8
	goto x
D:
	if l6 <= q {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	V = q + 1
	if A&64512 != 55296 {
		r = V
		as = A
		goto s
	}
	if l6 <= V {
		r = V
		as = A
		goto s
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l5+V<<1))))
	if bA&64512 != 56320 {
		r = V
		as = A
		goto s
	}
	r = q + 2
	as = A<<10 + bA - 56613888
s:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	bB = Fn26103(m, as, 18233, d, d+28, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if bB < 0 {
		S = r
		ak = g
		al = B
		goto u
	}
	C = q - B
	if C <= 0 {
		goto a8
	}
	if l7 != 0 {
		goto a9
	}
ba:
	if aF != 0 {
		goto bb
	}
	if uint32(g^2147483647) < uint32(C) {
		goto E
	}
	aL = g + C
	if l4 < aL {
		W = aL
		goto t
	}
	bC = 1
	if C <= 0 {
		goto F
	}
	bD = C << 1
	if bD == 0 {
		goto F
	}
	base.MemoryCopy(m, l3+g<<(uint(bC)%32), l5+B<<(uint(bC)%32), bD)
F:
	W = aL
t:
	if W < 0 {
		goto E
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bE = Fn26934(m, l3, W, l4, bB, cd, r-q, l1, l7)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if 0 <= bE {
		S = r
		ak = bE
		al = r
		goto u
	}
E:
	goto a7
J:
	A = 0
	g = ak
	B = al
	q = S
	goto D
e:
	A = ap
	g = aq
	B = ar
	q = ao
	goto D
bc:
	ao = z
	ap = an & 65535
	aq = T
	ar = U
	goto e
f:
	if z < l6 {
		v = z
		e = T
		j = U
		goto K
	}
	goto bc
L:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f+br))))
	if aG == 128 {
		ao = v
		ap = f
		aq = e
		ar = j
		goto e
	}
	bs = v + 1
	if aG == 0 {
		z = bs
		an = f
		T = e
		U = j
		goto f
	}
	am = bs
	bv = base.I32_extend8_s(aG)
	goto M
N:
	p = e
	goto k
O:
	Fn25486(m, l7, y)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto P
Q:
	p = e
	goto k
R:
	*(*uint16)(unsafe.Add(a, uint32(l3+p<<1))) = uint16(by)
	goto T
U:
	bz = 1
	Fn25487(m, l7, bz, bz)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto V
a8:
	W = g
	goto t
a9:
	Fn25486(m, l7, C)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto ba
bb:
	W = g
	goto t
a2:
	X = g
	goto r
a3:
	Fn25486(m, l7, D)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto a4
a5:
	X = g
	goto r
W:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 15
	goto b
}
