//go:build !arm64 && !amd64

package p75

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p74"
	"unsafe"
)

func Fn478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, f, U, V, W, X, Y, Z, c, i, aa, ab, ac, ad, ae, y int32
	var af, z, A, ag, h, B, ah, q, ai, aj, C, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, b, j, av, aw, ax, D, ay, k, E, az int32
	var F, t, aA, r, G, aB, aC, aD, g, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, H, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, I, cu, d, l int32
	var u, cv, J, cw, K, cx, n, v, L, N, O, P, cy, s, Q, o int32
	var p, cz, w, cA, cB, R, cC, x, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, e, c4, c5, c6 int32
	var S, c7, c8 int64
	_, _ = ad, c5
	T = m.G0
	f = T - 16
	m.G0 = f
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	W = Fn9565(m, U, 9069318, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	c = *(*int32)(unsafe.Add(a, uint32(Z-8)))
	i = Fn14296(m, 23331388)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
j:
	ad = Fn14297(m, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = Fn15016(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if y != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
e:
	m.G0 = f + 16
	return
a:
	return
m:
	al = Fn14304(m, i, 3, 0, f+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn11261(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	ap = Fn15652(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn9577(m, l1, 8507953, 4, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn9583(m, l1, 8410798, 3, as, al)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = m.G0
	b = au - 112
	m.G0 = b
	j = -1
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av != j {
		goto n
	}
	D = 0
	ay = m.G0
	k = ay - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if E != 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == 0 {
		r = D
		goto f
	}
	t = 0
	Fn15481(m, t, t, t, k+12, F)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = aA
f:
	m.G0 = k + 16
	if r == 0 {
		e = j
		goto b
	}
	G = Fn16145(m, r)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if G == 0 {
		e = j
		goto b
	}
	aC = Fn15488(m, G)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = aC
p:
	if g <= 407 {
		goto q
	}
	switch g - 1034 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	switch g - 1087 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if g != 408 {
		e = j
		goto b
	}
	cr = Fn11261(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	Fn9584(m, l1, 8972514, 2, b+88)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	I = b + 108
	cu = m.G0
	d = cu - 80
	m.G0 = d
	l = d + 32
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 64
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = 8624902
	u = d + 12
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	S = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(u))) = S
	cv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = cv
	c7 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = c8
	J = Fn15684(m, c, d+32)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if J == 0 {
		goto v
	}
	K = d + 32
	if K == 0 {
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(K)+16))
	n = base.B2i32(cx != -1)
x:
	v = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if I == 0 {
		goto g
	}
	if n == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = v
g:
	L = 0
	if v == 64 {
		goto y
	}
	N = L
z:
	if N != 0 {
		Q = L
		goto A
	}
	O = 0
	P = base.B2i32(n != O)
	if b == O {
		s = P
		goto c
	}
	if n == 0 {
		s = P
		goto c
	}
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(b+v))) = uint8(cy)
	s = 1
c:
	Q = s & J
A:
	m.G0 = d + 80
	if Q <= 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p = Fn9490(m, o&-8+24)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	w = p + 16
	if o != 0 {
		goto B
	}
C:
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(w+o))) = uint8(cA)
	Fn9581(m, b+88, 8825274, 10, p)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	R = Fn16139(m, w)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if R == 0 {
		goto d
	}
	x = Fn16134(m, R)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	cE = Fn16143(m, b, 80, x, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn9583(m, b+88, 8891326, 9, b, cE)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn14113(m, x)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	cI = Fn15691(m, c, 8416188, b)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if 0 < cI {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	cO = Fn15691(m, c, 8400435, b)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if 0 < cO {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	cU = Fn15691(m, c, 8426841, b)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if 0 < cU {
		goto H
	}
h:
	e = 3
b:
	m.G0 = b + 112
	Fn9577(m, l1, 8815075, 4, e)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = Fn14297(m, i)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto e
i:
	ab = Fn16190(m, i, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto m
	}
	goto j
k:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if z == 0 {
		goto I
	}
	h = z
J:
	B = y
K:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+64))
	q = base.I32_rem_s(ah+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = q
	ai = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if ai == q {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(h+q<<2))) = B
	C = Fn15016(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if C != 0 {
		B = C
		goto K
	}
	goto l
I:
	A = Fn9519(m, 1, 72)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = A
	h = A
	goto J
L:
	aj = base.I32_rem_s(base.I32_extend8_s(q+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = aj
	goto M
u:
	Fn543(m, l1, 9163797, c)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	e = 7
	goto b
s:
	Fn543(m, l1, 9163792, c)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	e = 6
	goto b
t:
	Fn543(m, l1, 9160618, c)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	e = 5
	goto b
r:
	Fn543(m, l1, 9160523, c)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	e = 4
	goto b
N:
	b0 = Fn11261(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b0
	Fn9584(m, l1, 8742070, 2, b+88)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	b3 = Fn15691(m, c, 8632053, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if 0 < b3 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	b9 = Fn15691(m, c, 8768509, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if 0 < b9 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	cf = Fn15691(m, c, 8426841, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if 0 < cf {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	cl = Fn15691(m, c, 8991905, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if 0 < cl {
		goto U
	}
V:
	e = 2
	goto b
W:
	bb = Fn11261(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	Fn9584(m, l1, 9001441, 3, b+88)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	be = Fn15691(m, c, 8690963, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if 0 < be {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bk = Fn15691(m, c, 8876762, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if 0 < bk {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bq = Fn15691(m, c, 8963286, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if 0 < bq {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bw = Fn15691(m, c, 9201379, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if 0 < bw {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bC = Fn15691(m, c, 9190490, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if 0 < bC {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bI = Fn15691(m, c, 9197548, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if 0 < bI {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bO = Fn15691(m, c, 9190114, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if 0 < bO {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bU = Fn15691(m, c, 9197562, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if 0 < bU {
		goto al
	}
am:
	e = 0
	goto b
n:
	aw = Fn15676(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	g = aw
	goto p
o:
	az = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = az
	goto f
q:
	if g == 6 {
		goto W
	}
	if g == 28 {
		goto N
	}
	if g != 116 {
		e = j
		goto b
	}
	aE = Fn11261(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn9584(m, l1, 9001984, 3, b+88)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aH = Fn15691(m, c, 8632053, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 < aH {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aN = Fn15691(m, c, 8624217, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if 0 < aN {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aT = Fn15691(m, c, 8768509, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if 0 < aT {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aZ = Fn15691(m, c, 8426841, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if 0 < aZ {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	H = 1
	a5 = Fn15691(m, c, 8991905, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 <= 0 {
		e = H
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, a7, 8407657)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = H
	goto b
an:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, aJ, 8632053)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto ao
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, aP, 8624217)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto aq
ar:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, aV, 8768509)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto as
at:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, a1, 8406815)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto au
X:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, bg, 8690963)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto Y
Z:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, bm, 8876762)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto aa
ab:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, bs, 8963286)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto ac
ad:
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, by, 8632053)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto ae
af:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, bE, 8624217)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto ag
ah:
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, bK, 9201712)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto ai
aj:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, bQ, 9201702)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto ak
al:
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, bW, 8627374)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto am
O:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, b5, 8632053)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, b7)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto P
Q:
	cb = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, cb, 8768509)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto R
S:
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, ch, 8406815)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto T
U:
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, cn, 8407657)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto V
v:
	s = 0
	goto c
w:
	n = 0
	goto x
y:
	N = n
	goto z
B:
	base.MemoryCopy(m, w, b, o)
	goto C
D:
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, cK, 8422406)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto E
F:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, cQ, 8415655)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto G
H:
	cW = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn535(m, b+88, cW, 8963286)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14406(m, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn483(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, a2, b, a3, a4, a5, a6, a7, v, a8, a9, ba, d, bb, c, bc int32
	var H, bd, I, T, be, bf, z, U, bg, J, bh, bi, V, bj, W, bk int32
	var X, Y, bl, s, Z, bm, A, bn, bo, aa, bp, K, bq, br, bs, ab int32
	var ac, ad, L, bt, bu, ae, bv, bw, N, bx, by, bz, bA, l, bB, O int32
	var bC, af, ag, j, bD, bE, bF, ah, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var ai, bO, aj, bP, ak, bQ, bR, bS, bT, al, bU, P, bV, am, w, B int32
	var bW, bX, bY, n, C, i, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, an, ca, cb, x, cc, cd, ce, cf, cg, ao, ch, ci, cj, ck, ap int32
	var aq, cl, cm, ar, cn, as, co, cp, cq, at, cr, cs, ct, Q, cu, au int32
	var av, q, D, cv, aw, cw, ax, cx, cy, cz, cA, cB, cC, ay, cD, cE int32
	var az, aA, cF, aB, cG, cH, aC, aD, cI, cJ, aE, cK, cL, cM, o, aF int32
	var cN, aG, aH, cO, t, aI, cP, E, cQ, cR, aJ, cS, aK, R, aL, cT int32
	var r, aM, aN, cU, cV, F, aO, aP, aQ, cW, y, cX, cY, p, S, cZ int32
	var c0, c1, c2, aR, aS, c3, aT, c4, aU, c5, aV, aW, c6, u, aX, c7 int32
	var G, c8, c9, aY, da, aZ, a0, db, dc, dd, de, df, dg, a1, e, f int32
	var g, h, dh, di, dj, dk, dl, dm, dn int32
	_, _, _ = db, di, dk
	k = 0
	a2 = m.G0
	b = a2 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+60))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 92
	a4 = Fn9565(m, a3, 8709989, b+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != -1 {
		goto y
	}
z:
	m.G0 = b + 112
	return
a:
	return
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	v = Fn536(m, a6, a7, 1, 8623239)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if v == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = Fn536(m, a9, ba, 2, 8425811)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	c = Fn16511(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if c != 0 {
		goto A
	}
B:
	if c == 0 {
		goto C
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if bd == 7 {
		goto D
	}
	ad = 0
	L = Fn522(m, H, b+79, 3, ad, ad)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if L != 0 {
		goto E
	}
F:
	e = c
	f = 0
	g = k
	h = d
b:
	Fn16253(m, f)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = Fn14297(m, v)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = Fn14297(m, h)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if e != 0 {
		goto G
	}
m:
	Fn549(m, g)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto z
l:
	a1 = 0
	e = a1
	f = k
	g = k
	h = a1
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 220
	goto B
C:
	e = 0
	f = k
	g = k
	h = d
	goto b
d:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	l = Fn548(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if l == 0 {
		goto H
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ag = 0
	j = Fn16252(m, ag, ag)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if j == 0 {
		goto I
	}
	bH = Fn16277(m, j, 23)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bK = Fn16144(m, bJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	switch bK - 23 {
	case 0:
		goto J
	case 1:
		aj = 20
		goto o
	default:
	}
	Fn15026(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15027(m, 8988950, 703, 8607576)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 33, 113, ai, ai)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	P = 0
p:
	if P == 0 {
		goto K
	}
	if c == 0 {
		goto L
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	am = bV
M:
	if am <= 0 {
		goto q
	}
	w = 0
N:
	B = 0
	if c == B {
		n = B
		goto e
	}
	if w < 0 {
		n = B
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if bW <= w {
		n = B
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+w<<2)))
	n = bY
e:
	C = 0
	i = Fn14198(m, 23543932)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	b1 = Fn14099(m, b0, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		q = C
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	b5 = Fn17056(m, b3, b4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		q = C
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	Fn14151(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	an = Fn14149(m, n+4)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = an
	if an == 0 {
		q = C
		goto c
	}
	x = Fn16901(m, n)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if x == 0 {
		q = C
		goto c
	}
	cd = Fn15679(m, x, 9040261)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 0 {
		q = -2
		goto c
	}
	cf = Fn15679(m, x, 9134332)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		goto O
	}
	ap = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ap != 0 {
		goto P
	}
Q:
	Fn15026(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn15027(m, 8988950, 653, 8481813)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ar = 0
	Fn15028(m, 33, 150, ar, ar)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	D = 0
g:
	if D <= 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aw = Fn16144(m, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	switch aw - 23 {
	case 0:
		goto R
	case 1:
		ax = aw
		goto r
	default:
	}
	Fn15026(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn15027(m, 8988950, 603, 8636249)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ay = 0
	Fn15028(m, 33, 113, ay, ay)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
f:
	Fn14193(m, i, 23543932)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	az = 0
S:
	if az != 0 {
		goto T
	}
	aC = 120
	aD = 449
U:
	Fn15026(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn15027(m, 8986537, aD, 8419393)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aE = 0
	Fn15028(m, 33, aC, aE, aE)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
n:
	Fn14323(m, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn16253(m, j)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	o = 0
s:
	if o == 0 {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aK == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if aL == 0 {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(R)+16))
	r = cT
	aM = aL
	aN = 0
W:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if cU&4 != 0 {
		goto X
	}
	cV = *(*int32)(unsafe.Add(a, uint32(r)+20))
	F = cV
	aO = r + 24
Y:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aP != 6 {
		goto Z
	}
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if cX&64 != 0 {
		p = y
		goto t
	}
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cY + 1
	p = y
t:
	if F != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 16
	c1 = Fn14335(m, d, 9315432, b)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aR = c1
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aS&64 != 0 {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = c3 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto i
	}
	if aS&128 != 0 {
		goto ac
	}
	Fn9443(m, p)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
i:
	if 0 <= aR {
		goto u
	}
	aU = Fn15016(m)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if aU == 0 {
		e = c
		f = o
		g = l
		h = d
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	if aV == 0 {
		goto ad
	}
	u = aV
ae:
	aX = aU
af:
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+64))
	G = base.I32_rem_s(c7+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(u)+64)) = G
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+68))
	if c8 == G {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(u+G<<2))) = aX
	aY = Fn15016(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if aY != 0 {
		aX = aY
		goto af
	}
	e = c
	f = o
	g = l
	h = d
	goto b
D:
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	T = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if T == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(I)+16))
	z = bf
	U = T
ai:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(z+8))))
	if bg == 0 {
		goto v
	}
	J = Fn522(m, z, b+79, 3, 1, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if J == 0 {
		goto j
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	if bi != 0 {
		K = J
		goto w
	}
	V = Fn17096(m, J)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if V != 0 {
		K = V
		goto w
	}
	W = Fn15016(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if W == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if X == 0 {
		goto aj
	}
	s = X
ak:
	Z = W
al:
	bm = *(*int32)(unsafe.Add(a, uint32(s)+64))
	A = base.I32_rem_s(bm+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = A
	bn = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if bn == A {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(s+A<<2))) = Z
	aa = Fn15016(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if aa != 0 {
		Z = aa
		goto al
	}
j:
	ab = 0
	e = c
	f = ab
	g = ab
	h = d
	goto b
v:
	ac = U - 1
	if ac != 0 {
		z = z + (be<<1&8 ^ 24)
		U = ac
		goto ai
	}
	goto d
w:
	bq = Fn16524(m, c, K)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if 0 < bq {
		goto v
	}
	Fn17095(m, K)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto j
aj:
	Y = Fn9519(m, 1, 72)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = Y
	s = Y
	goto ak
am:
	bo = base.I32_rem_s(base.I32_extend8_s(A+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = bo
	goto an
E:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	if bu != 0 {
		N = L
		goto x
	}
	ae = Fn17096(m, L)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if ae != 0 {
		N = ae
		goto x
	}
	Fn446(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	e = c
	f = 0
	g = k
	h = d
	goto b
x:
	bx = Fn16524(m, c, N)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if 0 < bx {
		goto d
	}
	Fn17095(m, N)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto F
H:
	O = 0
	Fn8929(m, O, 2, 8607825, O)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	e = c
	f = 0
	g = O
	h = d
	goto b
I:
	Fn15026(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn15027(m, 8986537, 435, 8419393)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ah = 0
	Fn15028(m, 33, 524321, ah, ah)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	o = 0
	goto s
o:
	bP = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(bP+aj)))
	bQ = Fn15169(m, l)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = j + 24
	P = 1
	goto p
J:
	aj = 8
	goto o
ao:
	Fn15026(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15027(m, 8988950, 710, 8607576)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	al = 0
	Fn15028(m, 33, 144, al, al)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	P = 0
	goto p
K:
	aC = 121
	aD = 442
	goto U
q:
	if af&4096 == 0 {
		goto ap
	}
aq:
	o = j
	goto s
L:
	am = -1
	goto M
c:
	D = q
	goto g
k:
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(n)+112))
	*(*int32)(unsafe.Add(a, uint32(n)+112)) = av + 1
	if base.B2i32(au < av) == 0 {
		q = au
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	D = 1
	goto g
O:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ao == 0 {
		goto k
	}
	ch = Fn16134(m, 6)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn14240(m, ao, ch, 5, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj <= 0 {
		q = 0
		goto c
	}
	goto k
ar:
	as = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, 2, 0, i)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if as == -2 {
		goto as
	}
	if 0 < as {
		goto k
	}
	Fn15026(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn15027(m, 8988950, 664, 8481813)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 33, 149, Q, Q)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	q = Q
	goto c
P:
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+92))
	if aq != 0 {
		goto ar
	}
	goto Q
as:
	Fn15026(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn15027(m, 8988950, 660, 8481813)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	at = 0
	Fn15028(m, 33, 150, at, at)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	D = 0
	goto g
r:
	cx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+ax)))
	cz = Fn16524(m, cy, i)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = j + 24
	az = i
	goto S
R:
	ax = 4
	goto r
T:
	aA = w + 1
	if c == 0 {
		goto at
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = cF
au:
	if aA < aB {
		w = aA
		goto N
	}
	goto q
at:
	aB = -1
	goto au
ap:
	cG = Fn16285(m, j, v, af)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto n
	}
	goto aq
V:
	aF = Fn15016(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if aF == 0 {
		goto av
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if aG == 0 {
		goto aw
	}
	t = aG
ax:
	aI = aF
ay:
	cP = *(*int32)(unsafe.Add(a, uint32(t)+64))
	E = base.I32_rem_s(cP+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(t)+64)) = E
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if cQ == E {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(t+E<<2))) = aI
	aJ = Fn15016(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if aJ != 0 {
		aI = aJ
		goto ay
	}
	e = c
	f = 0
	g = l
	h = d
	goto b
av:
	e = c
	f = 0
	g = l
	h = d
	goto b
aw:
	aH = Fn9519(m, 1, 72)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = aH
	t = aH
	goto ax
az:
	cR = base.I32_rem_s(base.I32_extend8_s(E+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(t)+68)) = cR
	goto aA
h:
	a0 = 0
	db = Fn14304(m, v, 1, a0, a0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	de = Fn16283(m, d, o, v, dd)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	e = c
	f = o
	g = l
	h = d
	goto b
X:
	F = aN
	aO = r + 16
	goto Y
u:
	aZ = aM - 1
	if aZ != 0 {
		r = aO
		aM = aZ
		aN = F
		goto W
	}
	goto h
Z:
	if aP == 0 {
		goto u
	}
	aQ = Fn11650(m, r)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if aQ != 0 {
		p = aQ
		goto t
	}
	e = c
	f = o
	g = l
	h = d
	goto b
aa:
	S = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + S
	cZ = Fn14335(m, d, 9313836, b+S)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aR = cZ
	goto ab
ac:
	Fn28045(m, p)
	a = m.M
	goto i
ad:
	aW = Fn9519(m, 1, 72)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = aW
	u = aW
	goto ae
ag:
	c9 = base.I32_rem_s(base.I32_extend8_s(G+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(u)+68)) = c9
	goto ah
aB:
	Fn446(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	e = c
	f = o
	g = l
	h = d
	goto b
G:
	Fn16527(m, e, 219)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, aX, b, aY, aZ, a0, a1, a2, a3, s, e, a4, a5, f, a6, ab int32
	var a7, a8, d, a9, ba, bb, k, bc, N, bd, l, be, O, ac, ad, ae int32
	var bf, bg, F, t, af, bh, ag, ah, P, bi, bj, bk, bl, bm, bn, bo int32
	var ai, aj, c, bp, bq, br, ak, bs, bt, bu, al, bv, am, an, bw, n int32
	var ao, bx, G, by, bz, ap, bA, bB, Q, aq, bC, R, h, bD, bE, bF int32
	var ar, bG, g, bH, bI, as, bJ, bK, bL, S, T, bM, at, H, au, bN int32
	var bO, u, av, bP, aw, bQ, bR, ax, bS, ay, bT, bU, az, I, U, V int32
	var bV, bW, bX, bY, o, bZ, b0, b1, aA, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, W, aB, i, j, ca, cb, v, cc, cd, ce, cf, cg, ch, ci, X int32
	var cj, ck, aC, cl, cm, aD, cn, aE, aF, co, p, aG, cp, J, cq, cr int32
	var aH, cs, ct, cu, q, cv, w, cw, x, cx, aI, cy, cz, cA, cB, cC int32
	var y, z, cD, aJ, cE, cF, Y, aK, cG, cH, K, cI, A, cJ, cK, cL int32
	var aL, r, L, aM, cM, cN, cO, cP, cQ, cR, cS, cT, cU, aN, aO, aP int32
	var cV, B, cW, C, cX, aQ, cY, cZ, c0, D, c1, aR, c2, c3, c4, c5 int32
	var c6, Z, aa, aS, aT, c7, aU, c8, aV, aW, c9, da, db, dc int32
	_, _, _ = bq, bE, bH
	E = 0
	aX = m.G0
	b = aX - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 60
	aZ = Fn9565(m, aY, 8389282, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a1 < 0 {
		goto l
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	s = *(*int32)(unsafe.Add(a, uint32(a3)))
	if s != 0 {
		goto m
	}
n:
	Fn9543(m, 4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
c:
	m.G0 = b + 112
	return
a:
	return
l:
	Fn9538(m, 1, 8751216, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = Fn547(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if f == 0 {
		goto p
	}
	if f == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = a8
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a9 != 0 {
		goto g
	}
	if d <= 0 {
		goto g
	}
	Fn549(m, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn9538(m, 6, 8696940, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
m:
	e = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if e != 0 {
		goto o
	}
	goto n
p:
	ab = 0
	Fn8929(m, ab, 2, 8696915, ab)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
q:
	d = 0
	goto r
g:
	k = Fn9493(m, e, 4, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	N = Fn9493(m, e, 4, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	l = Fn9493(m, e, 4, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	O = e << 2
	ac = 0
	ad = base.B2i32(O == ac)
	if ad == ac {
		goto s
	}
t:
	if ad == 0 {
		goto u
	}
v:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ae != 0 {
		goto w
	}
x:
	c = Fn15125(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if c != 0 {
		goto y
	}
z:
	Fn15126(m, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	al = Fn15016(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if al != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
e:
	if 0 < e {
		goto C
	}
D:
	Fn9443(m, l)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn9443(m, N)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn9443(m, k)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Fn549(m, f)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto c
s:
	base.MemoryFill(m, l, int32(0), O)
	goto t
u:
	base.MemoryFill(m, k, int32(0), O)
	goto v
w:
	bf = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+16))
	F = bg
	t = 0
	af = ae
E:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(F+8))))
	if bh != 0 {
		goto F
	}
	ai = t
G:
	aj = af - 1
	if aj != 0 {
		F = F + (bf<<1&8 ^ 24)
		t = ai
		af = aj
		goto E
	}
	goto x
F:
	ag = t << 2
	ah = 0
	P = Fn531(m, F, 1, ah, ah, 4)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+ag))) = P
	if P == 0 {
		goto H
	}
	bl = Fn15690(m, P)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn9490(m, bl+1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag+l))) = bn
	ai = t + 1
	goto G
H:
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	if bj == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
	Fn8929(m, 0, 2, 9231751, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto J
K:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = 0
	if c == Q {
		R = Q
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == 0 {
		R = Q
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	R = bC
h:
	h = Fn9490(m, bB+R)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn15123(m, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ar = b - -64
	bG = m.G0
	g = bG - 80
	m.G0 = g
	if f != 0 {
		goto L
	}
M:
	if c == 0 {
		goto N
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	S = bL
O:
	if S == 0 {
		H = E
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(S)+36))
	if T == 0 {
		H = E
		goto i
	}
	if T == 0 {
		goto P
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)+40))
	at = bM
Q:
	H = at
i:
	au = 1
	if k == 0 {
		v = au
		goto d
	}
	if e <= 0 {
		v = au
		goto d
	}
	bN = Fn15143(m, c, g+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN <= 0 {
		goto R
	}
	u = 0
	av = Fn15166(m, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if av < 0 {
		i = u
		j = u
		goto b
	}
	aw = 0
	bQ = Fn16356(m, H, ar, av, aw)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ <= 0 {
		i = u
		j = aw
		goto b
	}
	ax = Fn15174(m, c)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if ax < 0 {
		i = u
		j = 0
		goto b
	}
	ay = 0
	bT = Fn15137(m, c, ay, g+16, ar)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		i = u
		j = ay
		goto b
	}
	az = e
	I = k
	U = l
	V = N
S:
	bV = *(*int32)(unsafe.Add(a, uint32(I)))
	bW = Fn15690(m, bV)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bW
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	o = Fn15713(m, H, bY, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if o == 0 {
		goto T
	}
	b3 = Fn15046(m, o)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if 0 < b3 {
		goto U
	}
V:
	i = o
	j = 0
b:
	Fn15712(m, i)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15911(m, g+16, 64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	v = j
d:
	m.G0 = g + 80
	if v <= 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ce = Fn15132(m, c, h, b+92, cc, cd)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ch = Fn15135(m, c, h+cg, b+88)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch != 0 {
		goto W
	}
	aC = 0
X:
	if aC != 0 {
		goto Y
	}
j:
	Fn9443(m, h)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn15126(m, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aD = Fn15016(m)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aD != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
y:
	if f != 0 {
		goto ab
	}
ac:
	ak = 0
	bs = Fn15127(m, c, f, ak, ak, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto K
	}
	goto z
ab:
	bq = Fn15123(m, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto ac
A:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if am == 0 {
		goto ad
	}
	n = am
ae:
	ao = al
af:
	bx = *(*int32)(unsafe.Add(a, uint32(n)+64))
	G = base.I32_rem_s(bx+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = G
	by = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if by == G {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(n+G<<2))) = ao
	ap = Fn15016(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if ap != 0 {
		ao = ap
		goto af
	}
	goto B
ad:
	an = Fn9519(m, 1, 72)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = an
	n = an
	goto ae
ag:
	bz = base.I32_rem_s(base.I32_extend8_s(G+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = bz
	goto ah
L:
	bH = Fn15123(m, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	as = 0
	bJ = Fn15137(m, c, f, as, as)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		v = E
		goto d
	}
	goto M
N:
	S = 0
	goto O
P:
	at = 0
	goto Q
R:
	v = 0
	goto d
ai:
	i = 0
	j = e
	goto b
T:
	Fn15026(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15027(m, 8983012, 62, 8475411)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aA = 0
	Fn15028(m, 6, 524294, aA, aA)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	i = o
	j = 0
	goto b
aj:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(V))) = b8
	Fn15712(m, o)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	W = 4
	aB = az - 1
	if aB != 0 {
		az = aB
		I = I + W
		U = U + W
		V = V + W
		goto S
	}
	goto ai
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(U)))
	b6 = Fn15051(m, o, b5, g+12, g+16, ax)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if 0 < b6 {
		goto aj
	}
	goto V
Y:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q = ct + cu
	if 0 < q {
		goto ak
	}
	Fn9443(m, h)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c4 + c5
al:
	Fn15126(m, c)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto e
W:
	X = 0
	cj = Fn15137(m, c, X, X, X)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aC = cj
	goto X
Z:
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	if aE == 0 {
		goto am
	}
	p = aE
an:
	aG = aD
ao:
	cp = *(*int32)(unsafe.Add(a, uint32(p)+64))
	J = base.I32_rem_s(cp+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = J
	cq = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if cq == J {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(p+J<<2))) = aG
	aH = Fn15016(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if aH != 0 {
		aG = aH
		goto ao
	}
	goto aa
am:
	aF = Fn9519(m, 1, 72)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = aF
	p = aF
	goto an
ap:
	cr = base.I32_rem_s(base.I32_extend8_s(J+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = cr
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto al
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	w = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if cw != 0 {
		goto as
	}
	Fn11806(m, w+8)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	y = cB + cC
	z = Fn9490(m, y&-8+24)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	aJ = z + 16
	if y != 0 {
		goto at
	}
au:
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(y+aJ))) = uint8(cE)
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = z
av:
	Fn9443(m, h)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aK = Fn11261(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if cH == 10 {
		goto aw
	}
	A = Y
ax:
	Fn11806(m, A)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	aL = A
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	if 0 < e {
		goto az
	}
aA:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aP == 0 {
		goto f
	}
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(b - -64 + d))) = uint8(cV)
	B = *(*int32)(unsafe.Add(a, uint32(aP)))
	cW = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if cW != 0 {
		goto aB
	}
	Fn11806(m, B+8)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	D = Fn9490(m, d&-8+24)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	aR = D + 16
	if d != 0 {
		goto aC
	}
aD:
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aR+d))) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 262
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = D
	goto f
as:
	x = Fn9490(m, q&2147483640+24)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	aI = x + 16
	if q != 0 {
		goto aE
	}
aF:
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(q+aI))) = uint8(cy)
	Fn9643(m, w, x)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto av
aE:
	base.MemoryCopy(m, aI, h, q)
	goto aF
at:
	base.MemoryCopy(m, aJ, h, y)
	goto au
aG:
	cK = Fn9646(m, K, aK)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == -1 {
		goto ar
	}
	aL = K + 8
	goto ay
aw:
	K = *(*int32)(unsafe.Add(a, uint32(Y)))
	cI = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if cI != 0 {
		goto aG
	}
	A = K + 8
	goto ax
az:
	r = l
	L = N
	aM = e
aH:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(cM+cN))) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	cR = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn9598(m, cP, cQ, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn9443(m, cT)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	aN = 4
	aO = aM - 1
	if aO != 0 {
		r = r + aN
		L = L + aN
		aM = aO
		goto aH
	}
	goto aA
aB:
	C = Fn9490(m, d&-8+24)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	aQ = C + 16
	if d != 0 {
		goto aI
	}
aJ:
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ+d))) = uint8(cY)
	Fn9643(m, B, C)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto f
aI:
	base.MemoryCopy(m, aQ, b - -64, d)
	goto aJ
aC:
	base.MemoryCopy(m, aR, b - -64, d)
	goto aD
C:
	Z = k
	aa = l
	aS = e
aK:
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aT != 0 {
		goto aL
	}
aM:
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aU != 0 {
		goto aN
	}
k:
	aV = 4
	aW = aS - 1
	if aW != 0 {
		Z = Z + aV
		aa = aa + aV
		aS = aW
		goto aK
	}
	goto D
aL:
	Fn15665(m, aT)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto aM
aN:
	Fn9443(m, aU)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn1846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, F, G, H, f, e, I, g, h, J, K, L, i, j, N int32
	var O, P, Q, R, k, S, T, U, V, W, X, Y, Z, l, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, n, aA, aB, aC, aD, aE, aF, o int32
	var aG, aH, aI, aJ, p, aK, aL, aM, aN, aO, aP, aQ, aR, q, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, r, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, s, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var t, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, u, bU, bV, bW, bX, bY, bZ, b0, b1, v, b2, b3, b4, b5, w int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, x, cU, cV, y, cW, z, d, cX, A, B, cY, C, cZ, c int32
	var c0, D, c1, c2, c3 int32
	var c4, c5, c6, c7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Q, S, U, W, Y, aa, ac, ae, ag, ai, ak, am, ao, aq, as, au
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aw, ay, aA, aC, aE, aG, aI, aK, aM, aO, aQ, aS, aU, aW, aY, a0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a2, a4, a6, a8, ba, bc, be, bg, bi, bk, bm, bo, bq, bs, bu, bw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = by, bA, bC, bE, bG, bI, bK, bM, bO, bQ, bS, bU, bW, bY, b0, b2
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = b4, b6, b8, ca, cc, ce, cg, ci, ck, cm, co, cq, cs, cu, cw, cy
	_, _, _, _, _, _, _, _, _ = cA, cC, cE, cG, cI, cK, cM, cO, cQ
	E = m.G0
	b = E - 336
	m.G0 = b
	base.MemoryFill(m, b+4, int32(0), int32(332))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, 8850495, 7, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	e = Fn9623(m, b+4, f, 536879136)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = e
	*(*int32)(unsafe.Add(a, uint32(e)+252)) = 1197
	g = 25537992
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = g
	base.MemoryCopy(m, g, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[5])) = 207
	*(*int32)(unsafe.Add(a, _consts[6])) = 1198
	*(*int32)(unsafe.Add(a, _consts[7])) = 1199
	*(*int32)(unsafe.Add(a, _consts[8])) = 8
	h = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = h
	base.MemoryFill(m, b+4, h, int32(332))
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, 8456880, 6, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 23223184
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	j = Fn9623(m, b+4, i, 536879136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = j
	*(*int32)(unsafe.Add(a, uint32(j)+252)) = 1200
	O = 25538096
	base.MemoryCopy(m, O, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[11])) = 1201
	*(*int32)(unsafe.Add(a, _consts[12])) = 1202
	*(*int32)(unsafe.Add(a, _consts[13])) = 8
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = 1203
	Fn11412(m, 20748128, l1, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn9955(m, 9100991, 8, 256, 1, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = 1
	S = Fn9955(m, 9101015, 7, k, k, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9955(m, 9095111, 7, 2, 1, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn9955(m, 9099498, 8, 2, 1, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn9955(m, 9095373, 7, 4, 1, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = 8
	aa = Fn9955(m, 9065869, l, l, 1, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn9955(m, 9077753, 7, 16, 1, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn9955(m, 9067426, 8, 32, 1, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9955(m, 9065847, 7, 64, 1, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9955(m, 9137225, 7, 128, 1, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = Fn9955(m, 9040549, 17, 101, 1, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn9955(m, 9125092, 15, -5, 1, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9955(m, 9125051, 16, -2, 1, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn9955(m, 9125562, 17, -3, 1, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9955(m, 9125580, 23, -4, 1, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9955(m, 9024684, 21, -6, 1, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn9955(m, 9125747, 15, 0, 1, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = Fn9955(m, 9114985, 11, 0, 1, l1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = 1
	aA = Fn9955(m, 9120006, 13, n, n, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn9955(m, 9082809, 14, 2, 1, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn9955(m, 9125691, 13, 4, 1, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	o = 1
	aG = Fn9955(m, 9017872, 11, o, o, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn9955(m, 9124233, 18, 2, 1, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	p = 1
	aK = Fn9955(m, 9084730, 19, p, p, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn9955(m, 9085956, 17, 2, 1, l1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn9955(m, 9090955, 13, 3, 1, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9955(m, 9118354, 18, 0, 1, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	q = 1
	aS = Fn9955(m, 9120954, 21, q, q, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn9955(m, 9085404, 17, 2, 1, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn9955(m, 9013524, 18, 3, 1, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn9955(m, 9010123, 19, 4, 1, l1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = Fn9955(m, 9026973, 16, 0, 1, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	r = 1
	a2 = Fn9955(m, 9024706, 20, r, r, l1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9955(m, 9088120, 14, 2, 1, l1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn9955(m, 9105680, 14, 3, 1, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn9955(m, 9051823, 14, 4, 1, l1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = Fn9955(m, 9121233, 18, 5, 1, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	s = 1
	bc = Fn9955(m, 9082845, 8, s, s, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn9955(m, 9084011, 10, 2, 1, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn9955(m, 9122995, 18, 3, 1, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn9955(m, 9128934, 11, 4, 1, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn9955(m, 9123014, 17, 5, 1, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn9955(m, 9076289, 12, 6, 1, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	t = 7
	bo = Fn9955(m, 9014255, t, t, 1, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn9955(m, 9110507, 11, 8, 1, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn9955(m, 9077806, 14, 9, 1, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn9955(m, 9076357, 12, 10, 1, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn9955(m, 9128912, 21, 11, 1, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn9955(m, 9105668, 11, 12, 1, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn9955(m, 9098288, 11, 13, 1, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn9955(m, 9098140, 11, 14, 1, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn9955(m, 9082832, 12, 15, 1, l1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn9955(m, 9059093, 9, 17, 1, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn9955(m, 9128311, 13, 18, 1, l1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn9955(m, 9128010, 8, 19, 1, l1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn9955(m, 9053729, 21, 16, 1, l1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn9955(m, 9179257, 13, 21, 1, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn9955(m, 9113918, 12, 20, 1, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn9955(m, 9106010, 20, 0, 1, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	u = 1
	bU = Fn9955(m, 9114742, 16, u, u, l1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn9955(m, 9105855, 17, 2, 1, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn9955(m, 9084702, 27, 3, 1, l1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn9955(m, 9085930, 25, 4, 1, l1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	v = 1
	b2 = Fn9955(m, 9125319, 10, v, v, l1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn9955(m, 9106456, 17, 0, 1, l1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	w = 1
	b6 = Fn9955(m, 9114759, 20, w, w, l1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn9955(m, 9040527, 21, 2, 1, l1)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn9955(m, 9021384, 19, 3, 1, l1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = Fn9955(m, 9102816, 19, 4, 1, l1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = Fn9955(m, 9030113, 21, 5, 1, l1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = Fn9955(m, 9053755, 24, 7, 1, l1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ci = Fn9955(m, 9053780, 25, 8, 1, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn9955(m, 9040269, 17, 6, 1, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = Fn9955(m, 9084310, 23, 9, 1, l1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn9955(m, 9090869, 17, 10, 1, l1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn9955(m, 9106295, 19, 11, 1, l1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn9955(m, 9059914, 18, 12, 1, l1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn9958(m, 9073438, 10, 9211946, 1, l1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = Fn9955(m, 9073183, 16, 2, 1, l1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = Fn9955(m, 9073119, 16, 4, 1, l1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = Fn9955(m, 9073390, 18, 0, 1, l1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = Fn9958(m, 9073565, 16, 9357320, 1, l1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = Fn9955(m, 9060095, 13, 0, 1, l1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = Fn9955(m, 9110040, 15, 8, 1, l1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn9955(m, 9131021, 14, 16, 1, l1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = Fn9955(m, 9064667, 13, 32, 1, l1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = Fn9955(m, 9094718, 14, 64, 1, l1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = Fn9955(m, 9091785, 16, 128, 1, l1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn9955(m, 9041585, 15, 248, 1, l1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, _consts[16]))
	cT = Fn11258(m, cS, 8400754, 12)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, _consts[17]))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+336))
	y = 2
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = 0
	d = Fn9728(m, x+32, cV, y, base.B2i32(cW != y), z, z)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[17]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+376))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = B
	cY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if cY&64 != 0 {
		goto b
	}
	C = 262
c:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = C
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+340))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cZ
	c = Fn9441(m, 56)
	a = m.M
	c0 = m.ExcPending
	if c0 == 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 141733920768
		*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
		D = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(D)
		c4 = *(*int64)(unsafe.Add(a, _consts[18]))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = c4
		c5 = *(*int64)(unsafe.Add(a, _consts[19]))
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = c5
		c6 = *(*int64)(unsafe.Add(a, _consts[20]))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = c6
		c7 = *(*int64)(unsafe.Add(a, _consts[21]))
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = c7
		c1 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
		*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(c1)
		*(*int32)(unsafe.Add(a, uint32(d)+64)) = c
		*(*int32)(unsafe.Add(a, uint32(d)+72)) = 262
		c2 = *(*int32)(unsafe.Add(a, _consts[17]))
		c3 = *(*int32)(unsafe.Add(a, uint32(c2)+112))
		*(*int32)(unsafe.Add(a, uint32(d)+56)) = c3
		m.G0 = b + 336
		return D
	}
a:
	return 0
b:
	C = 6
	goto c
}
func Fn3569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bE, j, ak, bF, F, bG, al, am, bH, an, bI, ao, ap, G, bJ, aq int32
	var bK, bL, u, ar, bM, as, at, bN, au, bO, av, aw, H, bP, ax, bQ int32
	var bR, g, q, v, w, bS, bT, bU, ay, bV, bW, bX, az, r, I, J int32
	var aA, aB, K, aC, bY, aD, bZ, aE, aF, aG, aH, x, L, aI, N, aJ int32
	var aK, O, b0, b1, b2, b3, b4, aL, b5, b6, b7, b8, b9, ca, cb, aM int32
	var aN, aO, cc, aP, cd, ce, aQ, cf, cg, ch, c, aR, ci, P, Q, aS int32
	var aT, cj, ck, R, aU, cl, cm, s, aV, aW, cn, S, i, l, y, aX int32
	var co, aY, aZ, cp, a0, cq, a1, a2, T, cr, a3, U, k, z, A, V int32
	var B, cs, W, X, a4, h, a5, f, ct, a6, Y, cu, cv, Z, a7, C int32
	var aa, ab, cw, a8, cx, e, t, D, E, cy, a9, ba, cz, n, o, ac int32
	var bb, bc, cA, cB, bd, be, cC, bf, cD, bg, bh, ad, cE, p, ae, bi int32
	var bj, bk, af, ag, bl, bm, bn, bo, bp, bq, cF, br, cG, bs, bt, ah int32
	var cH, d, cI, cJ, cK, bu, cL, b int32
	var bv, bw, ai, bx, by, bz, aj, cM, bA, bB, cN, bC, bD int64
	_, _ = cl, ct
	bE = m.G0
	j = bE - 16
	m.G0 = j
	ak = base.B2i32(uint32(l2) <= uint32(l1))
	if uint32(l2) <= uint32(l1) {
		goto k
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bF != 91 {
		goto k
	}
	F = l2 - 1
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bG != 93 {
		goto y
	}
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = aq
	bK = Fn3577(m, l0, l1+1, F, l3+aq)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	b = bK
b:
	m.G0 = j + 16
	return b
k:
	if l5&1 != 0 {
		goto z
	}
	g = l3 + 4
	q = l2 - l1
	v = q + 1
	w = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if l5&2 != 0 {
		goto A
	}
	if w == 0 {
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aL = b4 + v
	b5 = *(*int32)(unsafe.Add(a, uint32(w-4)))
	if uint32(aL) <= uint32(b5) {
		goto g
	}
	b6 = Fn2998(m, g, l4, aL)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto g
	}
	b = 2
	goto b
y:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al != 0 {
		ap = al
		goto l
	}
	am = Fn3536(m, 1, 16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am
	an = Fn2990(m, am)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if an != 0 {
		b = an
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao != 0 {
		ap = ao
		goto l
	}
	b = 2
	goto b
l:
	G = Fn2951(m, ap)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if G == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(G)+4)) = 38654705664
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	b = 12
	goto b
a:
	return 0
C:
	b = 2
	goto b
h:
	b = 0
	goto b
D:
	cK = *(*int32)(unsafe.Add(a, uint32(l3)))
	bu = 1
	if uint32(cK-bu) <= uint32(bu) {
		goto E
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto h
z:
	if l1 == l2 {
		goto D
	}
	if ak == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	bQ = Fn3566(m, l1, l2, l3+4, l4, 21950256, 1, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	b = bQ
	goto b
F:
	u = l1
H:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if ar < 0 {
		goto n
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[23]))))
	if bM == 255 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as != 0 {
		aw = as
		goto o
	}
	at = Fn3536(m, 1, 16)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = at
	au = Fn2990(m, at)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if au != 0 {
		b = au
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av != 0 {
		aw = av
		goto o
	}
	b = 2
	goto b
n:
	ax = u + 1
	if ax != l2 {
		u = ax
		goto H
	}
	goto G
o:
	H = Fn2951(m, aw)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if H != 0 {
		*(*int64)(unsafe.Add(a, uint32(H)+4)) = 12884901888
		*(*int32)(unsafe.Add(a, uint32(H))) = u
		b = 12
		goto b
	}
	b = 2
	goto b
i:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S == 0 {
		b = 12
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	l = i + S
	y = i
I:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if aX < 0 {
		goto p
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[24]))))
	if co == 255 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aY != 0 {
		a2 = aY
		goto q
	}
	aZ = Fn3536(m, 1, 16)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = Fn2990(m, aZ)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if a0 != 0 {
		b = a0
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a1 != 0 {
		a2 = a1
		goto q
	}
	b = 2
	goto b
J:
	Fn3001(m, g, l4, l1, q)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto i
r:
	if aM&4 == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aN == 0 {
		goto K
	}
	aQ = aN
L:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	cf = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ch = m.G0
	c = ch - 4112
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = 24
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = c + 4096
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = c
	aR = Fn3545(m, aQ, cf, cg, 2636, c)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aR == 0 {
		goto M
	}
	R = aR
N:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if c != aU {
		goto O
	}
P:
	m.G0 = c + 4112
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aV
	*(*uint16)(unsafe.Add(a, uint32(s)+32)) = uint16(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aW
	if R != 0 {
		b = R
		goto b
	}
	goto i
A:
	if w == 0 {
		goto Q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ay = bU + v
	bV = *(*int32)(unsafe.Add(a, uint32(w-4)))
	if uint32(ay) <= uint32(bV) {
		goto s
	}
	bW = Fn2998(m, g, l4, ay)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		b = 2
		goto b
	}
s:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak == 0 {
		goto R
	}
	aK = l5
	O = az
S:
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = O - b1
	aM = aK
	goto r
Q:
	bS = Fn2995(m, g, l4, v)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		goto s
	}
	b = 2
	goto b
R:
	r = l1
	I = l5
	J = az
T:
	aA = r + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aB != 37 {
		x = aB
		goto e
	}
	K = 37
	aC = r + 3
	if uint32(l2) < uint32(aC) {
		x = K
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[29]))))
	if aD == 255 {
		x = K
		goto e
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[29]))))
	if aE == 255 {
		x = K
		goto e
	}
	aF = 4
	aG = base.I32_extend8_s(aE | aD<<(uint(aF)%32))
	if aG < 0 {
		goto U
	}
	aH = I
V:
	L = aH
	aI = aG
	N = aC
W:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aI)
	aJ = J + 1
	if uint32(N) < uint32(l2) {
		r = N
		I = L
		J = aJ
		goto T
	}
	aK = L
	O = aJ
	goto S
e:
	L = I
	aI = x
	N = aA
	goto W
U:
	aH = aF
	goto V
g:
	if l5 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q
	if q != 0 {
		goto X
	}
Y:
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(b9+ca))) = uint8(cb)
	aM = l5
	goto r
B:
	b2 = Fn2995(m, g, l4, v)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		goto g
	}
	b = 2
	goto b
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, b8, l1, q)
	goto Y
K:
	aO = Fn3534(m, 40)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aO
	aP = Fn3542(m, aO)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aP != 0 {
		b = aP
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = ce
	goto L
M:
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if uint32(Q) < uint32(P) {
		goto Z
	}
	aT = P
aa:
	cj = Fn3590(m, Q, aT-Q, j+4)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	R = cj
	goto N
Z:
	aS = P - 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = aS
	aT = aS
	goto aa
O:
	cl = Fn3537(m, aU)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto P
ab:
	U = 1
	k = S + i - U
	z = l
	A = U
	V = U
ac:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[29]))))
	if cs == 255 {
		goto ad
	}
ae:
	W = z
	X = base.B2i32(uint32((B-48)&255) < 10) & A
	a4 = V
af:
	if uint32(i) < uint32(k) {
		k = k - 1
		z = W
		A = X
		V = a4
		goto ac
	}
	h = W
	a5 = X
	f = i
ag:
	ct = base.B2i32(f == h)
	if f == h {
		goto t
	}
	if a5&1 != 0 {
		goto t
	}
	if uint32(h) <= uint32(f) {
		goto d
	}
	a6 = 20852720
	bv = 10
	Y = f + 1
	if uint32(h) <= uint32(Y) {
		goto ah
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cu != 48 {
		goto ai
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if cv|32 != 120 {
		goto aj
	}
	Z = f + 2
	bw = 16
	a7 = 20852976
ak:
	if uint32(h) <= uint32(Z) {
		goto f
	}
	C = Z
	aa = a7
	ai = bw
u:
	if uint32(h) <= uint32(C) {
		goto f
	}
	ab = C
	bx = 0
al:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	by = int64(*(*uint8)(unsafe.Add(a, uint32(aa+cw))))
	if by == 255 {
		goto d
	}
	bz = ai*bx + by
	if 4294967295 < uint64(bz) {
		goto f
	}
	a8 = ab + 1
	if uint32(a8) < uint32(h) {
		ab = a8
		bx = bz
		goto al
	}
f:
	cx = m.G0
	e = cx - 48
	m.G0 = e
	if uint32(l) <= uint32(i) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = -1
	t = i
	D = 0
	E = i
an:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cy == 46 {
		goto ao
	}
	n = D
	o = E
ap:
	ac = t + 1
	if ac != l {
		t = ac
		D = n
		E = o
		goto an
	}
	if uint32(o) < uint32(l) {
		goto aq
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ac-1))))
	if cB != 46 {
		p = n
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bd != 0 {
		bh = bd
		goto v
	}
	be = Fn3536(m, 1, 16)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	bf = Fn2990(m, be)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if bf != 0 {
		d = bf
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bg != 0 {
		bh = bg
		goto v
	}
	d = 2
c:
	m.G0 = e + 48
	Fn2997(m, g, l4)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	goto h
p:
	a3 = y + 1
	if uint32(a3) < uint32(l) {
		y = a3
		goto I
	}
	goto ab
q:
	T = Fn2951(m, a2)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if T != 0 {
		*(*int64)(unsafe.Add(a, uint32(T)+4)) = 8589934592
		*(*int32)(unsafe.Add(a, uint32(T))) = y
		b = 12
		goto b
	}
	b = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
t:
	if f == h {
		goto d
	}
	goto f
ar:
	h = z
	a5 = A
	f = k + 1
	goto ag
ad:
	if B == 46 {
		goto as
	}
	if B&223 != 88 {
		goto d
	}
	goto ae
as:
	if k+1 != z {
		goto ar
	}
	if V&1 != 0 {
		W = k
		X = A
		a4 = 0
		goto af
	}
	goto d
ah:
	C = f
	aa = a6
	ai = bv
	goto u
ai:
	C = f
	aa = a6
	ai = bv
	goto u
aj:
	Z = Y
	bw = 8
	a7 = 21951056
	goto ak
am:
	d = 1
	goto c
w:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bp != 0 {
		bt = bp
		goto x
	}
	bq = Fn3536(m, 1, 16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = Fn2990(m, bq)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if br != 0 {
		d = br
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bs != 0 {
		bt = bs
		goto x
	}
	d = 2
	goto c
ao:
	if D == 4 {
		bo = E
		goto w
	}
	a9 = D + 1
	ba = Fn3591(m, l0, E, t, e, e+44, a9)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if ba != 0 {
		d = ba
		goto c
	}
	n = a9
	o = t + 1
	goto ap
j:
	ae = 13
	bi = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if base.B2i32(bi != -1)&base.B2i32(bi != p) != 0 {
		d = ae
		goto c
	}
	bj = 3
	aj = *(*int64)(unsafe.Add(a, uint32(e+p<<(uint(bj)%32))))
	cM = *(*int64)(unsafe.Add(a, uint32((5-p)<<(uint(bj)%32))+uint32(_consts[30])))
	if uint64(cM) <= uint64(aj) {
		d = ae
		goto c
	}
	bk = p - 1
	if bk != 0 {
		goto at
	}
	bD = aj
au:
	*(*uint32)(unsafe.Add(a, uint32(j+12))) = uint32(bD)
	d = 0
	goto c
aq:
	if n == 4 {
		bo = o
		goto w
	}
	bb = n + 1
	bc = Fn3591(m, l0, o, l, e, e+44, bb)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if bc == 0 {
		p = bb
		goto j
	}
	d = bc
	goto c
v:
	ad = Fn2951(m, bh)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if ad != 0 {
		*(*int64)(unsafe.Add(a, uint32(ad)+4)) = 17179869184
		*(*int32)(unsafe.Add(a, uint32(ad))) = o
		p = n
		goto j
	}
	d = 2
	goto c
at:
	af = e | 8
	ag = 21951336
	bl = 1
	bA = aj
av:
	bB = *(*int64)(unsafe.Add(a, uint32(af)))
	if 255 < uint64(bB) {
		d = ae
		goto c
	}
	bm = 8
	cN = *(*int64)(unsafe.Add(a, uint32(ag)))
	bC = cN*bB + bA
	bn = bl + 1
	if uint32(bn) <= uint32(bk) {
		af = af + bm
		ag = ag - bm
		bl = bn
		bA = bC
		goto av
	}
	bD = bC
	goto au
x:
	ah = Fn2951(m, bt)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if ah != 0 {
		*(*int64)(unsafe.Add(a, uint32(ah)+4)) = 21474836480
		*(*int32)(unsafe.Add(a, uint32(ah))) = bo
		d = 12
		goto c
	}
	d = 2
	goto c
E:
	Fn2997(m, l3+4, l4)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn3641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var U, bH, b, ay, V, az, aA, W, aB, aC, bI, bJ, aD, bK, i, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, aE, bW, X, aF, bX, aG int32
	var bY, bZ, b0, b1, x, b2, b3, aH, c, G, Y, r, aI, Z, b4, aa int32
	var ab, aJ, b5, b6, b7, b8, b9, aK, aL, H, aM, aN, d, ac, ad, aO int32
	var f, aP, s, ae, aQ, y, aR, aS, aT, af, ca, cb, cc, cd, ce, cf int32
	var cg, ag, ah, aU, aV, I, t, aW, aX, ch, J, ci, cj, ck, ai, aj int32
	var aY, aZ, ak, a0, a1, cl, a2, a3, K, l, j, n, e, k, cm, a4 int32
	var cn, co, al, cp, am, a5, z, o, a6, cq, a7, cr, an, g, A, a8 int32
	var h, a9, u, ba, bb, bc, ao, bd, ap, be, L, aq, bf, bg, bh, v int32
	var w, bi, cs, ct, cu, cv, bj, bk, bl, bm, N, bn, ar, bo, as, at int32
	var bp, bq, cw, au, br, bs, av, bt, bu, bv, cx, p, q int32
	var aw, bw, bx, by float64
	var cy, bz, O, cz, cA, bA, cB, bB, cC, bC, bD, B, P, Q, R, S int64
	var C, D, E, ax, bE, F, T, bF int64
	var bG, cD, cE, cF float32
	_, _, _, _, _ = cs, ct, cu, cv, cw
	U = 0
	bH = m.G0
	b = bH - 528
	m.G0 = b
	switch l4 {
	case 0:
		p = U
		q = b
		goto e
	case 1:
		goto r
	default:
	}
	if l2 != 1 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b0 != 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = b1
	q = b
e:
	m.G0 = q + 528
	return p
r:
	if l2 == 0 {
		goto k
	}
	if l5 == 0 {
		goto k
	}
	ay = l2
s:
	V = ay - 1
	az = V << 2
	aA = *(*int32)(unsafe.Add(a, uint32(l0+az)))
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	aB = *(*int32)(unsafe.Add(a, uint32(l1+az)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(W)+40))
	if aC != 0 {
		goto t
	}
	aD = 8
	bK = *(*int32)(unsafe.Add(a, uint32(W)+32))
	i = m.T0[bK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+aD, b+12, b+16, aD, b+4)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto d
	}
	if i == 0 {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bM == -1 {
		goto b
	}
	if i == 1 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bN == -1 {
		goto b
	}
	if i == 2 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bO == -1 {
		goto b
	}
	if i == 3 {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bP == -1 {
		goto b
	}
	if i == 4 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bQ == -1 {
		goto b
	}
	if i == 5 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bR == -1 {
		goto b
	}
	if i == 6 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bS == -1 {
		goto b
	}
	if i == 7 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bT == -1 {
		goto b
	}
c:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bU == 0 {
		goto l
	}
u:
	bV = *(*int32)(unsafe.Add(a, uint32(W)+32))
	aE = m.T0[bV].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+8, b+12, b+16, 128, b+4)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto d
	}
	if aE != 0 {
		goto v
	}
w:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bY != 0 {
		goto u
	}
l:
	if V != 0 {
		ay = V
		goto s
	}
k:
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = bZ
	q = b
	goto e
b:
	p = 0
	q = b
	goto e
t:
	bI = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, aA, aB)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto d
	}
	if bI == 0 {
		goto b
	}
	goto l
d:
	return 0
v:
	X = b + 16
	aF = aE
x:
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if bX == -1 {
		goto b
	}
	aG = aF - 1
	if aG != 0 {
		X = X + 4
		aF = aG
		goto x
	}
	goto w
j:
	x = l4 << 5
	if 32769 <= uint32(x) {
		goto y
	}
	aH = b - (x+15)&-16
	m.G0 = aH
	c = aH
z:
	G = U
	Y = U
	aw = float64(0)
A:
	r = c + G<<5
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l3+Y<<2)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	if l2 == aI {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if b4 == 0 {
		goto m
	}
	aa = l0
	ab = l1
	aJ = l2
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	b8 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, b5, b6)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto d
	}
	if b8 == 0 {
		goto C
	}
D:
	aK = 4
	aL = aJ - 1
	if aL != 0 {
		aa = aa + aK
		ab = ab + aK
		aJ = aL
		goto B
	}
m:
	if l6 != 0 {
		goto E
	}
	bG = float32(1)
F:
	*(*float32)(unsafe.Add(a, uint32(r)+28)) = bG
	H = G + 1
G:
	aM = Y + 1
	if aM != l4 {
		G = H
		Y = aM
		aw = base.F64_add(aw, float64(1))
		goto A
	}
	if l2 == 0 {
		L = H
		goto n
	}
	aN = l2
	d = H
H:
	ac = aN - 1
	if d == 0 {
		goto I
	}
	ad = 2
	aO = ac << (uint(ad) % 32)
	f = *(*int32)(unsafe.Add(a, uint32(l0+aO)))
	aP = 3
	s = *(*int32)(unsafe.Add(a, uint32(l1+aO)))
	ae = f + ad
	aQ = s - ad
	y = c
	aR = d
J:
	aS = y + 8
	*(*int32)(unsafe.Add(a, uint32(aS))) = s
	aT = y + 4
	*(*int32)(unsafe.Add(a, uint32(aT))) = f
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if af == 22731904 {
		goto K
	}
	if af == 22731048 {
		goto L
	}
	if uint32(s) < 2 {
		goto a
	}
	if af != 22731096 {
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cf != 255 {
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cg != 254 {
		goto a
	}
	ag = ae
	ah = aQ
o:
	*(*int32)(unsafe.Add(a, uint32(aT))) = ag
	*(*int32)(unsafe.Add(a, uint32(aS))) = ah
a:
	aU = aR - 1
	if aU != 0 {
		y = y + 32
		aR = aU
		goto J
	}
	aV = d & 3
	I = 0
	if 4 <= uint32(d) {
		goto M
	}
	aY = I
	aZ = I
N:
	ak = c + 8 + aY<<5
	a0 = aV
	a1 = aZ
O:
	cl = *(*int32)(unsafe.Add(a, uint32(ak)))
	a2 = a1 + base.B2i32(cl == 0)
	a3 = a0 - 1
	if a3 != 0 {
		ak = ak + 32
		a0 = a3
		a1 = a2
		goto O
	}
	K = a2
p:
	if (l5^-1)&base.B2i32(uint32(d) < 2) != 0 {
		h = d
		goto g
	}
	if uint32(d) <= uint32(K) {
		h = d
		goto g
	}
	l = d
	j = d
	n = K
f:
	e = j - 1
	k = c + e<<5
	cm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cm != 0 {
		goto P
	}
	an = n
Q:
	if e != 0 {
		j = e
		n = an
		goto f
	}
	g = l
	A = an
h:
	a8 = 1
	if l5|base.B2i32(uint32(a8) < uint32(g)) != a8 {
		h = g
		goto g
	}
	if uint32(A) < uint32(g) {
		l = g
		j = g
		n = A
		goto f
	}
	h = g
g:
	if h != 0 {
		goto R
	}
	be = 0
	if uint32(x) < 32769 {
		p = be
		q = b
		goto e
	}
	bu = be
	bv = b
S:
	Fn9443(m, c)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto d
	}
	p = bu
	q = bv
	goto e
y:
	b2 = Fn9490(m, x)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto d
	}
	c = b2
	goto z
C:
	if l5 != 0 {
		H = G
		goto G
	}
	cy = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = cy + 500
	goto D
E:
	bG = base.F32_demote_f64(base.F64_add(base.F64_div(base.F64_mul(aw, float64(0.3)), base.F64_convert_i32_u(l4)), float64(1)))
	goto F
n:
	aq = 0
	if uint32(L) < 2 {
		av = aq
		goto q
	}
	bf = L - 1
	bg = 3
	bh = bf & bg
	bD = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint32(L-2) < uint32(bg) {
		goto T
	}
	v = 1
	w = c + 144
	bi = aq
	B = bD
U:
	P = *(*int64)(unsafe.Add(a, uint32(w)))
	Q = *(*int64)(unsafe.Add(a, uint32(w-32)))
	R = *(*int64)(unsafe.Add(a, uint32(w+-64)))
	S = *(*int64)(unsafe.Add(a, uint32(w-96)))
	cs = base.B2i32(uint64(S) < uint64(B))
	if uint64(S) < uint64(B) {
		goto V
	}
	C = B
W:
	ct = base.B2i32(uint64(R) < uint64(C))
	if uint64(R) < uint64(C) {
		goto X
	}
	D = C
Y:
	cu = base.B2i32(uint64(Q) < uint64(D))
	if uint64(Q) < uint64(D) {
		goto Z
	}
	E = D
aa:
	cv = base.B2i32(uint64(P) < uint64(E))
	if uint64(P) < uint64(E) {
		goto ab
	}
	ax = E
ac:
	bj = v + 3
	if uint64(S) < uint64(B) {
		goto ad
	}
	bk = bi
ae:
	if uint64(R) < uint64(C) {
		goto af
	}
	bl = bk
ag:
	if uint64(Q) < uint64(D) {
		goto ah
	}
	bm = bl
ai:
	if uint64(P) < uint64(E) {
		goto aj
	}
	N = bm
ak:
	bn = v + 4
	if bf&-4 != bj {
		v = bn
		w = w + 128
		bi = N
		B = ax
		goto U
	}
	if bh == 0 {
		av = N
		goto q
	}
	ar = bn
	bo = N
	bE = ax
al:
	as = ar
	at = ar<<5 + c + 16
	bp = bo
	bq = bh
	F = bE
am:
	T = *(*int64)(unsafe.Add(a, uint32(at)))
	cw = base.B2i32(uint64(T) < uint64(F))
	if uint64(T) < uint64(F) {
		goto an
	}
	bF = F
ao:
	if uint64(T) < uint64(F) {
		goto ap
	}
	au = bp
aq:
	br = 1
	bs = bq - br
	if bs != 0 {
		as = as + br
		at = at + 32
		bp = au
		bq = bs
		F = bF
		goto am
	}
	av = au
q:
	bt = *(*int32)(unsafe.Add(a, uint32(c+av<<5)))
	if uint32(x) <= 32768 {
		p = bt
		q = b
		goto e
	}
	bu = bt
	bv = b
	goto S
I:
	K = 0
	goto p
K:
	if uint32(s) < 3 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ca != 239 {
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cb != 187 {
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if cc == 191 {
		ag = f + aP
		ah = s - aP
		goto o
	}
	goto a
L:
	if uint32(s) < 2 {
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cd != 254 {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if ce == 255 {
		ag = ae
		ah = aQ
		goto o
	}
	goto a
M:
	t = c + 104
	aW = I
	aX = I
ar:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	J = 0
	ci = *(*int32)(unsafe.Add(a, uint32(t-32)))
	cj = *(*int32)(unsafe.Add(a, uint32(t+-64)))
	ck = *(*int32)(unsafe.Add(a, uint32(t-96)))
	ai = base.B2i32(ch == J) + (base.B2i32(ci == J) + (base.B2i32(cj == J) + (aX + base.B2i32(ck == J))))
	aj = aW + 4
	if d&-4 != aj {
		t = t + 128
		aW = aj
		aX = ai
		goto ar
	}
	if aV == 0 {
		K = ai
		goto p
	}
	aY = aj
	aZ = ai
	goto N
P:
	a4 = k + 8
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+32))
	al = m.T0[co].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k+4, a4, b+16, 128, k+24)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto d
	}
	if al != 0 {
		goto as
	}
at:
	cr = *(*int32)(unsafe.Add(a, uint32(a4)))
	an = n + base.B2i32(cr == 0)
	goto Q
as:
	am = b + 12 + al<<2
	a5 = al
au:
	z = *(*int32)(unsafe.Add(a, uint32(am)))
	if z == -1 {
		goto av
	}
	if 65535 < uint32(z) {
		O = 40
		goto i
	}
	if uint32(z-33) < 15 {
		O = 6
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>3)&536870908)+uint32(_consts[31])))
	if int32(uint32(cq)>>(uint(z)%32))&1 != 0 {
		goto aw
	}
	bz = 1
ax:
	O = bz
i:
	cz = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = O + cz
	a7 = a5 - 1
	if a7 != 0 {
		am = am - 4
		a5 = a7
		goto au
	}
	goto at
av:
	if l5 == 0 {
		O = 1000
		goto i
	}
	o = l - 1
	if uint32(o) <= uint32(e) {
		goto ay
	}
	a6 = (l - j) << 5
	if a6 == 0 {
		goto az
	}
	base.MemoryCopy(m, k, c+j<<5, a6)
	if e == 0 {
		g = o
		A = n
		goto h
	}
	l = o
	j = e
	goto f
ay:
	if e == 0 {
		g = o
		A = n
		goto h
	}
	l = o
	j = e
	goto f
az:
	if e == 0 {
		g = o
		A = n
		goto h
	}
	l = o
	j = e
	goto f
aw:
	bz = 30
	goto ax
R:
	a9 = 0
	if h != 1 {
		goto aA
	}
	bd = a9
aB:
	ap = c + bd<<5
	cC = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	cF = *(*float32)(unsafe.Add(a, uint32(ap)+28))
	by = base.F64_mul(base.F64_convert_i64_u(cC), base.F64_promote_f32(cF))
	if base.F64_lt(by, float64(1.8446744073709552e+19)) != 0 {
		goto aC
	}
	bC = -1
aD:
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = bC
aE:
	if ac != 0 {
		aN = ac
		d = h
		goto H
	}
	L = h
	goto n
aA:
	u = c + 60
	ba = a9
aF:
	bb = u - 44
	cA = *(*int64)(unsafe.Add(a, uint32(bb)))
	cD = *(*float32)(unsafe.Add(a, uint32(u-32)))
	bw = base.F64_mul(base.F64_convert_i64_u(cA), base.F64_promote_f32(cD))
	if base.F64_lt(bw, float64(1.8446744073709552e+19)) != 0 {
		goto aG
	}
	bA = -1
aH:
	*(*int64)(unsafe.Add(a, uint32(bb))) = bA
	bc = u - 12
	cB = *(*int64)(unsafe.Add(a, uint32(bc)))
	cE = *(*float32)(unsafe.Add(a, uint32(u)))
	bx = base.F64_mul(base.F64_convert_i64_u(cB), base.F64_promote_f32(cE))
	if base.F64_lt(bx, float64(1.8446744073709552e+19)) != 0 {
		goto aI
	}
	bB = -1
aJ:
	*(*int64)(unsafe.Add(a, uint32(bc))) = bB
	ao = ba + 2
	if h&-2 != ao {
		u = u - -64
		ba = ao
		goto aF
	}
	if h&1 == 0 {
		goto aE
	}
	bd = ao
	goto aB
aG:
	bA = base.I64_trunc_sat_f64_u(bw)
	goto aH
aI:
	bB = base.I64_trunc_sat_f64_u(bx)
	goto aJ
aC:
	bC = base.I64_trunc_sat_f64_u(by)
	goto aD
T:
	ar = 1
	bo = aq
	bE = bD
	goto al
V:
	C = S
	goto W
X:
	D = R
	goto Y
Z:
	E = Q
	goto aa
ab:
	ax = P
	goto ac
ad:
	bk = v
	goto ae
af:
	bl = v + 1
	goto ag
ah:
	bm = v + 2
	goto ai
aj:
	N = bj
	goto ak
an:
	bF = T
	goto ao
ap:
	au = as
	goto aq
}
func Fn3729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, t, ah, ai, aj, ak, al, am, I, bZ, b0, an, ao, ap, aq, J int32
	var k, b, c, l, d, ar, b1, w, x, K, as, at, au, av, y, z int32
	var b2, b3, aw, p, q, b4, b5, b6, b7, ax, b8, A, B, ay, az, aA int32
	var aB, aC, aD, L, b9, ca, aE, aF, N, cb, O, aG, aH, aI, aJ, aK int32
	var aL, P, cc, cd, aM, aN, C, aO, ce, cf, Q, aP, r, aQ, aR, aS int32
	var aT, aU, aV, aW, g, cg, R, aX, aY, aZ, a0, a1, a2, S, ch, ci int32
	var a3, a4, D, a5, cj, ck, T, a6, cl, h, a7, cm, U, a8, a9, ba int32
	var bb, bc, bd, V, cn, co, be, bf, E, bg, cp, cq, W, bh, bi, bj int32
	var bk, bl, bm, X, cr, cs, bn, bo, u, Y, ct, cu, bp, cv, Z, bq int32
	var br, bs, bt, bu, bv, aa, cw, cx, bw, bx, ab, by, ac, bz, bA, bB int32
	var bC, bD, bE, ad, cy, cz, bF, bG, v, ae, cA, cB, cC, F, G, bH int32
	var bI, bJ, bK, bL, bM, af, cD, cE, bN, bO, i, j, n, o, cF, bP int32
	var bQ, bR, bS, bT, bU, bV, ag, cG, cH, bW, bX, H, bY, cI, cJ, e int32
	var f int32
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(s-t) < uint32(l1) {
		goto n
	}
	if l1 == 0 {
		n = t
		o = s
		goto o
	}
	ap = t
	aq = s
p:
	J = l0
	k = l1
	b = ap
	c = aq
q:
	l = k - 1
	d = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(d) <= 1119 {
		goto r
	}
	if uint32(d+-8192) <= 4351 {
		w = d<<1 + 22072672
		goto g
	}
	if uint32(d-19968) <= 20991 {
		w = d<<1 + 22057824
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(d) < uint32(ar) {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(b1) <= uint32(d) {
		goto j
	}
	w = (d-ar)<<1 + 22139744
g:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if x != 0 {
		goto s
	}
t:
	if d <= 65292 {
		goto u
	}
	switch d - 65504 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	if d != 65293 {
		goto y
	}
	h = 8541
c:
	a7 = c - b
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cm != 128 {
		goto z
	}
	W = k + 1
	if uint32(W) <= uint32(a7) {
		u = b
		Y = c
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bi = 1
	bj = c - bh - 16
	bk = int32(uint32(bj) >> (uint(bi) % 32))
	if uint32(W) < uint32(bk) {
		goto A
	}
	bl = W
B:
	bm = bl + bj
	X = Fn9507(m, bh, bi, bm, 17)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if X == 0 {
		e = b
		f = c
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = X
	bn = 16
	bo = X + bn
	u = bo + (b - cs) - bn
	Y = bo + bm
k:
	ct = h & 127
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(ct)
	cu = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cu)
	i = u + 2
	j = Y
d:
	if l != 0 {
		J = J + 4
		k = l
		b = i
		c = j
		goto q
	}
	n = i
	o = j
o:
	if l3 == 0 {
		e = n
		f = o
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cF == 0 {
		e = n
		f = o
		goto b
	}
	if uint32(o-n) <= 2 {
		goto C
	}
	H = n
	bY = o
D:
	cI = 66
	*(*uint8)(unsafe.Add(a, uint32(H)+2)) = uint8(cI)
	cJ = 10267
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(cJ)
	e = H + 3
	f = bY
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	return
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ai = 1
	aj = s - ah - 16
	ak = int32(uint32(aj) >> (uint(ai) % 32))
	if uint32(l1) < uint32(ak) {
		goto E
	}
	al = l1
F:
	am = al + aj
	I = Fn9507(m, ah, ai, am, 17)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if I == 0 {
		e = t
		f = s
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = I
	an = 16
	ao = I + an
	ap = ao + (t - b0) - an
	aq = ao + am
	goto p
E:
	al = ak
	goto F
a:
	return
G:
	if uint32(g) <= 37502 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3937(m, d, 2746, l2)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l) <= uint32(F-G) {
		i = G
		j = F
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bI = 1
	bJ = F - bH - 16
	bK = int32(uint32(bJ) >> (uint(bI) % 32))
	if uint32(l) < uint32(bK) {
		goto I
	}
	bL = l
J:
	bM = bL + bJ
	af = Fn9507(m, bH, bI, bM, 17)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if af == 0 {
		e = G
		f = F
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = af
	bN = 16
	bO = af + bN
	i = bO + (G - cE) - bN
	j = bO + bM
	goto d
e:
	if uint32(g-161) <= 62 {
		goto K
	}
	if 32382 < uint32(g) {
		goto G
	}
	h = g
	goto c
L:
	h = 8514
	goto c
l:
	g = aW + 11553
	goto e
f:
	if 20 < uint32(r) {
		goto M
	}
	aQ = 8634
N:
	if 27 < uint32(r) {
		goto O
	}
	aR = aQ
P:
	aS = r + aR
	aT = 65535
	aU = 94
	aV = base.I32_div_u_s(aS&aT, aU)
	g = aV<<8 + (aS-aV*aU+33)&aT + 8448
	goto e
Q:
	r = p - 2
	goto f
R:
	r = p - 1
	goto f
h:
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cb != 0 {
		goto S
	}
	Q = b
	aP = c
T:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(N)
	i = Q + 1
	j = aP
	goto d
i:
	y = 1
	z = 22140208
U:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if b2 == d {
		goto V
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(z+2))))
	if d == b3 {
		aW = y
		goto l
	}
	aw = y + 2
	if aw != 95 {
		y = aw
		z = z + 4
		goto U
	}
	p = 3
	q = 22141488
W:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	if b4 == d {
		goto X
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(q+2))))
	if d == b5 {
		goto Q
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(q+4))))
	if d == b6 {
		goto R
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(q+6))))
	if d == b7 {
		r = p
		goto f
	}
	ax = p + 4
	if ax != 391 {
		p = ax
		q = q + 8
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3937(m, d, 2746, l2)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l) <= uint32(A-B) {
		i = B
		j = A
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	az = 1
	aA = A - ay - 16
	aB = int32(uint32(aA) >> (uint(az) % 32))
	if uint32(l) < uint32(aB) {
		goto Y
	}
	aC = l
Z:
	aD = aC + aA
	L = Fn9507(m, ay, az, aD, 17)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if L == 0 {
		e = B
		f = A
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	aE = 16
	aF = L + aE
	i = aF + (B - ca) - aE
	j = aF + aD
	goto d
s:
	av = x & 65535
	if 41377 <= uint32(av) {
		goto aa
	}
	if 127 < uint32(av) {
		g = x
		goto e
	}
	N = x
	goto h
j:
	K = d - 57344
	if 1879 < uint32(K) {
		goto t
	}
	as = 65535
	at = 94
	au = base.I32_div_u_s(K&as, at)
	g = (au<<8 | (K - au*at) + 32545) & as
	goto e
r:
	w = d<<1 + 22086816
	goto g
aa:
	if d != 0 {
		goto i
	}
	N = 0
	goto h
ab:
	if d == 8741 {
		goto L
	}
	goto i
u:
	if d == 0 {
		goto ac
	}
	if d != 165 {
		goto ab
	}
	h = 8559
	goto c
ac:
	N = 0
	goto h
x:
	h = 8780
	goto c
w:
	h = 8562
	goto c
v:
	h = 8561
	goto c
y:
	if d != 65340 {
		goto i
	}
	h = 8512
	goto c
V:
	aW = y - 1
	goto l
X:
	r = p - 3
	goto f
Y:
	aC = aB
	goto Z
S:
	O = k + 3
	if uint32(c-b) < uint32(O) {
		goto ad
	}
	C = b
	aO = c
ae:
	ce = 66
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(ce)
	cf = 10267
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(cf)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	Q = C + 3
	aP = aO
	goto T
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aH = 1
	aI = c - aG - 16
	aJ = int32(uint32(aI) >> (uint(aH) % 32))
	if uint32(O) < uint32(aJ) {
		goto af
	}
	aK = O
ag:
	aL = aK + aI
	P = Fn9507(m, aG, aH, aL, 17)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if P == 0 {
		e = b
		f = c
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = P
	aM = 16
	aN = P + aM
	C = aN + (b - cd) - aM
	aO = aN + aL
	goto ae
af:
	aK = aJ
	goto ag
M:
	aQ = 8624
	goto N
O:
	aR = 8244
	goto P
K:
	cg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cg != 32 {
		goto ah
	}
	T = b
	a6 = c
ai:
	cl = g & 127
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cl)
	i = T + 1
	j = a6
	goto d
ah:
	R = k + 3
	if uint32(c-b) < uint32(R) {
		goto aj
	}
	D = b
	a5 = c
ak:
	cj = 73
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(cj)
	ck = 10267
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(ck)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 32
	T = D + 3
	a6 = a5
	goto ai
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aY = 1
	aZ = c - aX - 16
	a0 = int32(uint32(aZ) >> (uint(aY) % 32))
	if uint32(R) < uint32(a0) {
		goto al
	}
	a1 = R
am:
	a2 = a1 + aZ
	S = Fn9507(m, aX, aY, a2, 17)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if S == 0 {
		e = b
		f = c
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = S
	a3 = 16
	a4 = S + a3
	D = a4 + (b - ci) - a3
	a5 = a4 + a2
	goto ak
al:
	a1 = a0
	goto am
z:
	U = k + 4
	if uint32(a7) < uint32(U) {
		goto an
	}
	E = b
	bg = c
ao:
	cp = 66
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(cp)
	cq = 9243
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 128
	u = E + 3
	Y = bg
	goto k
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a9 = 1
	ba = c - a8 - 16
	bb = int32(uint32(ba) >> (uint(a9) % 32))
	if uint32(U) < uint32(bb) {
		goto ap
	}
	bc = U
aq:
	bd = bc + ba
	V = Fn9507(m, a8, a9, bd, 17)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if V == 0 {
		e = b
		f = c
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = V
	be = 16
	bf = V + be
	E = bf + (b - co) - be
	bg = bf + bd
	goto ao
ap:
	bc = bb
	goto aq
A:
	bl = bk
	goto B
H:
	bp = c - b
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cv != 160 {
		goto ar
	}
	ac = k + 1
	if uint32(ac) <= uint32(bp) {
		v = b
		ae = c
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bA = 1
	bB = c - bz - 16
	bC = int32(uint32(bB) >> (uint(bA) % 32))
	if uint32(ac) < uint32(bC) {
		goto as
	}
	bD = ac
at:
	bE = bD + bB
	ad = Fn9507(m, bz, bA, bE, 17)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if ad == 0 {
		e = b
		f = c
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ad
	bF = 16
	bG = ad + bF
	v = bG + (b - cz) - bF
	ae = bG + bE
m:
	cA = g & 127
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(cA)
	cB = int32(uint32(g)>>8) - 94
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(cB)
	i = v + 2
	j = ae
	goto d
ar:
	Z = k + 5
	if uint32(bp) < uint32(Z) {
		goto au
	}
	ab = b
	by = c
av:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1059595291
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 160
	v = ab + 4
	ae = by
	goto m
au:
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	br = 1
	bs = c - bq - 16
	bt = int32(uint32(bs) >> (uint(br) % 32))
	if uint32(Z) < uint32(bt) {
		goto aw
	}
	bu = Z
ax:
	bv = bu + bs
	aa = Fn9507(m, bq, br, bv, 17)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if aa == 0 {
		e = b
		f = c
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = aa
	bw = 16
	bx = aa + bw
	ab = bx + (b - cx) - bw
	by = bx + bv
	goto av
aw:
	bu = bt
	goto ax
as:
	bD = bC
	goto at
I:
	bL = bK
	goto J
C:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bQ = 1
	bR = 3
	bS = o - bP - 16
	bT = int32(uint32(bS) >> (uint(bQ) % 32))
	if uint32(bT) <= uint32(bR) {
		goto ay
	}
	bU = bT
az:
	bV = bU + bS
	ag = Fn9507(m, bP, bQ, bV, 17)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if ag == 0 {
		e = n
		f = o
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ag
	bW = 16
	bX = ag + bW
	H = bX + (n - cH) - bW
	bY = bX + bV
	goto D
ay:
	bU = bR
	goto az
}
func Fn3963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, aE, c, aF, aG, aH, C, aI, aJ, aK, h, p, aL, aM, aN, aO int32
	var aP, aQ, aR, d, aS, aT, aU, aV, b, aW, aX, D, aY, aZ, i, a0 int32
	var a1, a2, E, a3, a4, a5, a6, a7, F, a8, a9, ba, bb, bc, G, bd int32
	var be, bf, bg, bh, H, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, I, bv, bw, bx, by, J, bz, bA, bB, bC, K, bD, bE, bF int32
	var bG, L, bH, bI, bJ, bK, bL, q, bM, r, N, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, e, j, ca, s, cb, t, u, k, O, cc, P, Q, R, S int32
	var cd, f, l, T, ce, cf, cg, U, V, W, X, ch, Y, ci, cj, ck int32
	var cl, cm, cn, Z, co, aa, cp, cq, ab, cr, ac, cs, ad, ct, cu, cv int32
	var cw, cx, cy, ae, cz, af, cA, cB, ag, cC, v, ah, cD, cE, n, o int32
	var ai, aj, cF, cG, w, cH, ak, al, am, cI, cJ, cK, cL, x, cM, y int32
	var an, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, ao, c5, c6, c7, c8, c9, ap, da, db, dc, dd, aq, de int32
	var df, dg, dh, ar, di, dj, dk, dl, as, dm, dn, do, dp, dq, dr, ds int32
	var at, dt, du, dv, dw, dx, z, dy, A, au, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, av, dR, dS, dT int32
	var dU, dV, dW, dX, aw, dY, dZ, d0, d1, d2, ax, d3, d4, ay, d5, d6 int32
	var az, d7, d8, d9, ea, aA, eb, ec, ed, ee, aB, ef, eg, eh, ei, aC int32
	var ej, ek, el, em, en, eo, B, ep, eq, aD, er, es int32
	var et, eu, ev, ew int64
	_, _, _, _, _ = bS, ck, cv, cS, dE
	g = 0
	aE = m.G0
	c = aE - 672
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aH = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(c+80))) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c + 104
	if aG == 8 {
		goto k
	}
	C = g
l:
	aI = Fn9566(m, aF, C, 9289282, c - -64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == -1 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+100))
	h = *(*int32)(unsafe.Add(a, uint32(aK)))
	p = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if p == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(aO) <= 1 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS == 0 {
		goto o
	}
	b = Fn9498(m, 1, 8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(D)+856))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+40))
	i = m.T0[aZ].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+104))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, i, bo, bp)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 1 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if b5 == 0 {
		goto e
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if b6&4 == 0 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b8 = Fn9499(m, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b8
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if e == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j == 0 {
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ca&4 != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if S == 0 {
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = cd + 20
	l = 0
	T = S * 24
s:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f-12))))
	if ce != 0 {
		goto t
	}
	U = l
u:
	V = 24
	W = T - V
	if W != 0 {
		f = f + V
		l = U
		T = W
		goto s
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	cp = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+96))
	ab = m.T0[cq].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if ab != j {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	cA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+128))
	ag = m.T0[cB].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if ah != 0 {
		goto w
	}
x:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	cI = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+56))
	cK = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, am, ag)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(cM)+80))
	base.MemoryCopy(m, c+112, y, int32(560))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(y)+532)) = an
	*(*int64)(unsafe.Add(a, uint32(y)+524)) = 0
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+84))
	ev = *(*int64)(unsafe.Add(a, uint32(cP)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+48))
	cS = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, x, an)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn4116(m, b)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	Fn11524(m, cX+524)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+128))
	base.MemoryCopy(m, c1, c+112, int32(560))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+84))
	*(*int64)(unsafe.Add(a, uint32(c4)+8)) = ev
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 672
	return
k:
	C = l0 + 16
	goto l
a:
	return
m:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	Fn11878(m, 0, 8916315, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
n:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aQ
	Fn11878(m, 0, 8895217, c+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
o:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aU
	Fn11878(m, 0, 8895217, c+32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
p:
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if a1&1 == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+856))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+68))
	a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+856))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+856))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+856))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn4099(m, ba, bf, bk)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
g:
	Fn9443(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if bu&1 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	bv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+108))
	bx = m.T0[bw].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	bz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+116))
	bB = m.T0[bA].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	bD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+108))
	bF = m.T0[bE].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+112))
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn4099(m, bB, bF, bJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(bM)+80))
	base.MemoryCopy(m, c+112, r, int32(560))
	N = 0
	*(*int32)(unsafe.Add(a, uint32(r)+532)) = N
	*(*int64)(unsafe.Add(a, uint32(r)+524)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+84))
	et = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+48))
	bS = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, q, N)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn4116(m, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+128))
	Fn11524(m, bX+524)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+128))
	base.MemoryCopy(m, b1, c+112, int32(560))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+84))
	*(*int64)(unsafe.Add(a, uint32(b4)+8)) = et
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	c7 = m.T0[c6].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 != 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	dR = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+100))
	dT = m.T0[dS].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 0 {
		goto z
	}
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if dW&4 != 0 {
		goto A
	}
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	d3 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	ay = m.T0[d4].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if ay == 0 {
		goto C
	}
	B = Fn9498(m, 1, 12)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(B))) = ay
	eq = *(*int32)(unsafe.Add(a, _consts[36]))
	aD = Fn4122(m, eq)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	*(*int32)(unsafe.Add(a, uint32(aD-8))) = B
	Fn3962(m, b, d)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto b
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X != 0 {
		goto D
	}
E:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+48))
	ck = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, Y, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn9443(m, b)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cn == 8 {
		goto F
	}
	Z = 3
G:
	Fn9538(m, Z, 8413736, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
r:
	s = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if s == j {
		goto c
	}
	if s == 0 {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = cb + 8
	u = 0
	k = g
	O = s << 4
H:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cc != 0 {
		goto I
	}
	P = k
J:
	Q = 16
	R = O - Q
	if R != 0 {
		t = t + Q
		u = u + 1
		k = P
		O = R
		goto H
	}
	goto c
I:
	if u != k {
		goto d
	}
	P = k + 1
	goto J
t:
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	if cf != 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if cg != l {
		goto d
	}
	U = l + 1
	goto u
D:
	Fn9443(m, X)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto E
F:
	Z = 2
	goto G
v:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac != 0 {
		goto K
	}
L:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+48))
	cv = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, ad, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn9443(m, b)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ab
	if cy == 8 {
		goto M
	}
	ae = 3
N:
	Fn9538(m, ae, 8461222, c+48)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto b
K:
	Fn9443(m, ac)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto L
M:
	ae = 2
	goto N
w:
	cD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	n = cE
	o = 0
	ai = ah
O:
	aj = n + 8
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cF != 0 {
		goto P
	}
	ak = o
Q:
	al = ai - 1
	if al != 0 {
		n = n + (cD<<1&8 ^ 24)
		o = ak
		ai = al
		goto O
	}
	goto x
P:
	cG = *(*int32)(unsafe.Add(a, uint32(aj)))
	eu = *(*int64)(unsafe.Add(a, uint32(n)))
	w = ag + o*24
	cH = 253
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(cH)
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(w))) = eu
	ak = o + 1
	goto Q
y:
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if c9&1 == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	da = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+108))
	dc = m.T0[db].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	de = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)+116))
	dg = m.T0[df].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	di = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+108))
	dk = m.T0[dj].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	dm = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+112))
	do = m.T0[dn].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn4099(m, dg, dk, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
i:
	dr = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if dr&4 != 0 {
		goto R
	}
S:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	dy = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(dy)+80))
	base.MemoryCopy(m, c+112, A, int32(560))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(A)+532)) = au
	*(*int64)(unsafe.Add(a, uint32(A)+524)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+84))
	ew = *(*int64)(unsafe.Add(a, uint32(dB)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+48))
	dE = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, z, au)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn4116(m, b)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+128))
	Fn11524(m, dJ+524)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+128))
	base.MemoryCopy(m, dN, c+112, int32(560))
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+84))
	*(*int64)(unsafe.Add(a, uint32(dQ)+8)) = ew
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
R:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	dt = *(*int32)(unsafe.Add(a, uint32(at)+4))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+144))
	dv = m.T0[du].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	Fn4100(m, ds, dv)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto S
z:
	Fn3962(m, b, d)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
A:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	dY = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+144))
	d0 = m.T0[dZ].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	Fn4100(m, dX, d0)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto B
C:
	d6 = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if d6&1 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	d7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+108))
	d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	eb = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+116))
	ed = m.T0[ec].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	ef = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+108))
	eh = m.T0[eg].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	ej = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+112))
	el = m.T0[ek].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	Fn4099(m, ed, eh, el)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
j:
	Fn3962(m, b, d)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4053(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, bL, bM, bN, bO, bP, bQ, bR, L, an, bS, bT, bU, bV int32
	var bW, bX, N, bY, bZ, ao, b0, b1, b2, e, d, O, P, r, b3, b int32
	var ap, b4, s, aq, ar, Q, F, as, b5, b6, at, b7, t, au, R, b8 int32
	var av, aw, G, H, I, ax, b9, ca, ay, cb, az, S, aA, aB, aC, aD int32
	var aE, aF, aG, aH, T, aI, k, u, cc, aJ, cd, ce, aK, cf, cg, ch int32
	var l, U, aL, V, ci, aM, aN, v, w, aO, aP, n, x, aQ, aR, W int32
	var aS, o, y, cj, aT, ck, cl, aU, cm, cn, co, p, X, aV, Y, cp int32
	var aW, aX, z, A, aY, aZ, a0, B, a1, cq, a2, cr, cs, a3, a4, a5 int32
	var a6, a7, a8, Z, a9, ba, bb, bc, ct, cu, cv, cw, bd, be, h, aa int32
	var bf, J, cx, bg, cy, cz, bh, cA, cB, cC, bi, bj, ab, cD, bk, cE int32
	var bl, bm, bn, bo, ac, bp, bq, i, ad, br, K, cF, bs, cG, cH, bt int32
	var cI, cJ, cK, bu, bv, ae, cL, bw, cM, bx, by, bz, bA, af, C, ag int32
	var bB, bC, bD, cN, ah, bE, cO, cP, D, bF, E, cQ, cR, cS, cT, cU int32
	var cV, j, cW, cX, q, ai, cY, aj, cZ, bG, c0, ak, al, am, bH, c1 int32
	var bI, c2, bJ, c3, bK, c4, c5, c6, c7 int32
	f = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g+-48))) = g + -32
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + -28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + -12
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g + -8
	*(*int32)(unsafe.Add(a, uint32(c))) = g + -4
	bM = Fn9565(m, bL, 8702557, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == -1 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bO < 0 {
		goto v
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bQ < 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	an = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if L|an == 0 {
		goto x
	}
	if L != 0 {
		goto y
	}
	N = an
z:
	if N == 0 {
		e = f
		goto j
	}
	bY = Fn4054(m, N, g+-20)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bY != -1 {
		e = ao
		goto j
	}
	Fn9443(m, ao)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Fn9443(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	return
a:
	return
v:
	Fn9538(m, 4, 9212670, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
w:
	Fn9538(m, 5, 9212670, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto b
x:
	Fn11882(m, 8915490, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
y:
	bT = Fn4054(m, L, g+-16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != -1 {
		bX = *(*int32)(unsafe.Add(a, uint32(c)+56))
		N = bX
		goto z
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Fn9443(m, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)+48))
	O = g + -24
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b3 = m.G0
	b = b3 - 12336
	m.G0 = b
	if r|P < 0 {
		goto A
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if d == s {
		n = f
		x = s
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq != 0 {
		goto B
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = aP
	n = f
	x = aP
f:
	if e != 0 {
		goto C
	}
	B = n
	a1 = x
D:
	if a1 == 0 {
		goto E
	}
	if 1024 <= B {
		goto F
	}
	if 1000000 <= r {
		goto G
	}
	a5 = P
	a6 = r
H:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = base.I64_extend_i32_u(a6)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = base.I64_extend_i32_u(a5)
	a7 = 1
	a8 = Fn12034(m, B+a7, b+8212, b+4112, b+12, b+12312)
	a = m.M
	if a8 == -1 {
		goto I
	}
	if d != 0 {
		goto J
	}
K:
	if e != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g+-36))) = a8
	C = 0
e:
	m.G0 = b + 12336
	ag = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bD = Fn11261(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if bC == 0 {
		goto g
	}
	if bB == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if bE == 0 {
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	D = cP
	bF = bE
	E = bB
N:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	if cQ == 0 {
		am = E
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(D)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR-8)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(E)))
	if cU != cV {
		am = E
		goto k
	}
	j = Fn11308(m, bD, D)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if j != 0 {
		goto O
	}
P:
	am = E + 4
k:
	bH = bF - 1
	if bH != 0 {
		D = D + (cO<<1&8 ^ 24)
		bF = bH
		E = am
		goto N
	}
g:
	Fn11805(m, ag)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bD
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = 775
	bI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bI != 0 {
		goto Q
	}
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bJ != 0 {
		goto S
	}
T:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bK != 0 {
		goto U
	}
V:
	if d != 0 {
		goto W
	}
X:
	if e != 0 {
		goto Y
	}
Z:
	if C == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	ap = 0
	Fn8929(m, ap, 2, 8971781, ap)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	C = 1
	goto e
B:
	ar = aq
	Q = d + 4
	F = f
ab:
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	b5 = *(*int32)(unsafe.Add(a, uint32(as)+696))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	at = m.T0[b6].(func(*base.Module, int32) int32)(m, as+692)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if 6 < uint32(at) {
		t = F
		goto l
	}
	if int32(1)<<(uint(at)%32)&67 == 0 {
		t = F
		goto l
	}
	t = F + 1
l:
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if au != 0 {
		ar = au
		Q = Q + 4
		F = t
		goto ab
	}
	if t != 0 {
		goto ac
	}
	aE = f
ad:
	*(*int32)(unsafe.Add(a, uint32(O))) = aE
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG == aF {
		n = f
		x = aF
		goto f
	}
	aH = b + 8216
	T = d
	aI = aG
	k = f
	u = 0
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+80))
	aK = m.T0[ce].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aK == 0 {
		v = k
		w = u
		goto h
	}
	cg = Fn9143(m, aK, 536870915, b+12312, 1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg != 0 {
		v = k
		w = u
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if l < 0 {
		v = k
		w = u
		goto h
	}
	if 1023 < uint32(l) {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	aL = aH + U<<2
	if U != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(aL))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = U + 1
m:
	if k < l {
		goto ah
	}
	aN = k
ai:
	v = aN
	w = u + 1
h:
	aO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aO != 0 {
		T = T + 4
		aI = aO
		k = v
		u = w
		goto ae
	}
	n = v
	x = base.B2i32(w != 0)
	goto f
ac:
	R = Fn9498(m, t+1, 4)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av != 0 {
		goto aj
	}
	aD = R
ak:
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = R
	goto ad
aj:
	aw = av
	G = d
	H = R
	I = d
al:
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ax)+696))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ay = m.T0[ca].(func(*base.Module, int32) int32)(m, ax+692)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(G)))
	if 6 < uint32(ay) {
		goto n
	}
	if int32(1)<<(uint(ay)%32)&67 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	S = H + 4
	aA = I
am:
	aB = G + 4
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC != 0 {
		aw = aC
		G = aB
		H = S
		I = aA
		goto al
	}
	aD = S
	goto ak
n:
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	S = H
	aA = I + 4
	goto am
af:
	V = aH
an:
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if ci == l {
		goto m
	}
	aM = V + 4
	if uint32(aM) < uint32(aL) {
		V = aM
		goto an
	}
	goto ag
ah:
	aN = l
	goto ai
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aQ != 0 {
		goto ao
	}
	aZ = n
	a0 = 0
ap:
	B = aZ
	a1 = a0 + x
	goto D
ao:
	aR = b + 16
	W = e
	aS = aQ
	o = n
	y = 0
aq:
	cj = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aT)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+80))
	aU = m.T0[cl].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aU == 0 {
		z = o
		A = y
		goto i
	}
	cn = Fn9143(m, aU, 536870915, b+12312, 1)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		z = o
		A = y
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if p < 0 {
		z = o
		A = y
		goto i
	}
	if 1023 < uint32(p) {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aV = aR + X<<2
	if X != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(aV))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 1
o:
	if o < p {
		goto at
	}
	aX = o
au:
	z = aX
	A = y + 1
i:
	aY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if aY != 0 {
		W = W + 4
		aS = aY
		o = z
		y = A
		goto aq
	}
	aZ = z
	a0 = base.B2i32(A != 0)
	goto ap
ar:
	Y = aR
av:
	cp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cp == p {
		goto o
	}
	aW = Y + 4
	if uint32(aW) < uint32(aV) {
		Y = aW
		goto av
	}
	goto as
at:
	aX = p
	goto au
E:
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	if cq != 0 {
		goto aw
	}
	a2 = 8915490
ax:
	Fn8929(m, 0, 2, a2, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	C = 1
	goto e
aw:
	a2 = 8621888
	goto ax
F:
	Fn8980(m, B)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	C = 1
	goto e
G:
	a3 = 1000000
	a4 = base.I32_div_u_s(r, a3)
	a5 = a4 + P
	a6 = r - a4*a3
	goto H
I:
	Z = *(*int32)(unsafe.Add(a, _consts[41]))
	a9 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a9 == 0 {
		goto ay
	}
	bb = a9
az:
	if uint32(Z) <= 76 {
		goto aA
	}
	bc = 0
aB:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[43]))))
	cu = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	cv = Fn27883(m, ct+24459168, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	Fn8929(m, 0, 2, 9241637, b)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	C = a7
	goto e
ay:
	ba = 25711880
	*(*int32)(unsafe.Add(a, _consts[42])) = ba
	bb = ba
	goto az
aA:
	bc = Z
	goto aB
J:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd == 0 {
		ac = d
		goto p
	}
	be = b + 8216
	h = d
	aa = bd
	bf = 0
	J = d
q:
	cx = *(*int32)(unsafe.Add(a, uint32(aa)))
	bg = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(bg)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+80))
	bh = m.T0[cz].(func(*base.Module, int32) int32)(m, bg)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if bh == 0 {
		goto c
	}
	cB = Fn9143(m, bh, 536870915, b+12332, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if 1023 < uint32(bi) {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	if bj == 0 {
		goto c
	}
	ab = be
aC:
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bi != cD {
		goto aD
	}
	if bf&1 != 0 {
		goto aE
	}
aF:
	bl = 4
	bm = J + bl
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bn != 0 {
		h = h + bl
		aa = bn
		J = bm
		goto q
	}
	ac = bm
p:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	goto K
aG:
	ac = J
	goto p
c:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bo != 0 {
		h = h + 4
		aa = bo
		bf = 1
		goto q
	}
	goto aG
aD:
	bk = ab + 4
	if uint32(bk) < uint32(be+bj<<2) {
		ab = bk
		goto aC
	}
	goto c
aE:
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cE
	goto aF
L:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if bp == 0 {
		af = e
		goto r
	}
	bq = b + 16
	i = e
	ad = bp
	br = 0
	K = e
s:
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	bs = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(bs)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+80))
	bt = m.T0[cH].(func(*base.Module, int32) int32)(m, bs)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if bt == 0 {
		goto d
	}
	cJ = Fn9143(m, bt, 536870915, b+12332, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	if 1023 < uint32(bu) {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bv == 0 {
		goto d
	}
	ae = bq
aH:
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bu != cL {
		goto aI
	}
	if br&1 != 0 {
		goto aJ
	}
aK:
	bx = 4
	by = K + bx
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bz != 0 {
		i = i + bx
		ad = bz
		K = by
		goto s
	}
	af = by
r:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	goto M
aL:
	af = K
	goto r
d:
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bA != 0 {
		i = i + 4
		ad = bA
		br = 1
		goto s
	}
	goto aL
aI:
	bw = ae + 4
	if uint32(bw) < uint32(bq+bv<<2) {
		ae = bw
		goto aH
	}
	goto d
aJ:
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(K))) = cM
	goto aK
O:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if cX == 0 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if cY != 10 {
		goto aM
	}
	if ai != 1 {
		goto aN
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if bG&65280 == 0 {
		goto t
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = c0
	al = aj
u:
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
t:
	goto P
aM:
	ak = ai
	al = q
	goto u
aN:
	ak = ai
	al = q
	goto u
Q:
	Fn4055(m, d, bI)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto R
S:
	Fn4055(m, e, bJ)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto T
U:
	Fn9443(m, bK)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto V
W:
	Fn9443(m, d)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto X
Y:
	Fn9443(m, e)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c7
	goto b
}
func Fn4248(m *base.Module, l0 int32) int32 {
	a := m.M
	var aA, bL, c, p, bM, aB, aC, q, r, aD, bN, aE, bO, bP, bQ, bR int32
	var aF, bS, bT, bU, L, bV, aG, aH, bW, k, aI, N, aJ, bX, bY, aK int32
	var O, s, l, bZ, aL, b0, aM, aN, b, b1, b2, aO, b3, b4, b5, b6 int32
	var P, b7, b8, b9, ca, cb, cc, aP, cd, aQ, Q, A, ce, aR, aS, t int32
	var cf, R, cg, S, T, U, aT, aU, aV, V, aW, W, aX, ch, ci, cj int32
	var n, ck, X, cl, cm, aY, cn, u, co, aZ, cp, Y, Z, a0, a1, a2 int32
	var a3, aa, B, a4, a5, cq, ab, cr, cs, a6, C, ac, a7, a8, ct, ad int32
	var D, a9, ba, h, E, bb, ae, bc, e, bd, be, cu, cv, cw, af, cx int32
	var cy, cz, cA, cB, cC, bf, cD, bg, ag, F, cE, bh, bi, v, cF, ah int32
	var cG, ai, aj, ak, bj, bk, bl, al, bm, am, bn, cH, G, cI, cJ, i int32
	var cK, cL, bo, cM, bp, cN, w, cO, cP, an, ao, bq, br, bs, bt, H int32
	var ap, bu, bv, cQ, aq, cR, cS, I, bw, ar, bx, by, cT, as, J, bz int32
	var bA, f, o, bB, cU, g, cV, bC, at, cW, bD, x, cX, bE, au, bF int32
	var av, aw, cY, bG, cZ, j, bH, bI, K, ax, c0, y, bJ, ay, c1, z int32
	var bK, az, d int32
	aA = 0
	bL = m.G0
	c = bL - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bM = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(bM)+12)) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aB == 47 {
		d = l0
		goto a
	}
	aC = l0 + 16
	q = aB
	r = aA
y:
	if uint32((q-48)&255) < 10 {
		goto j
	}
	if uint32((q&-33-65)&255) < 26 {
		goto j
	}
	aD = q&255 - 43
	if 3 < uint32(aD) {
		goto k
	}
	if aD == 1 {
		goto k
	}
j:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r+17))))
	q = bN
	r = r + 1
	goto y
a:
	m.G0 = c + 48
	return d
z:
	if q&255 != 58 {
		goto d
	}
	if r == 0 {
		goto d
	}
	aE = l0 + r
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aE+17))))
	if bO != 47 {
		goto d
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aE+18))))
	if bP != 47 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bQ) < 7 {
		L = 0
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = l0 + 19
	bS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bR^1701603686|(bS^791624293) == 0 {
		L = 1
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	L = base.B2i32(bT^1918986352|(bU^791624306) == 0)
l:
	if L != 0 {
		d = l0
		goto a
	}
	d = 0
	goto a
k:
	goto z
d:
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if bV != 1 {
		d = l0
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[47]))
	if aG != 0 {
		h = aG
		E = 25545904
		goto e
	}
	aH = 0
	bW = m.G0
	k = bW - 4112
	m.G0 = k
	aI = *(*int32)(unsafe.Add(a, _consts[48]))
	if aI == aH {
		goto A
	}
	b = aI
B:
	m.G0 = k + 4112
	if b == 0 {
		goto C
	}
	aO = b + 16
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if b3 != 1 {
		goto D
	}
	b5 = 0
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(b5)
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if b6 != 1 {
		d = 0
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[51]))
	b7 = *(*int32)(unsafe.Add(a, uint32(P)+128))
	if uint32(b) < uint32(b7) {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+132))
	if uint32(b8) <= uint32(b) {
		goto m
	}
	Y = b
	Z = P
n:
	a0 = Y - Z - 120
	a1 = base.I32_div_s(a0, int32(8))
	a2 = c + 47
	if a0 <= -8 {
		goto E
	}
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cs)
	a6 = a2
	C = a1
F:
	ac = a6 - 1
	a7 = 10
	a8 = base.I32_div_u_s(C, a7)
	ct = C - a8*a7 | 48
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(ct)
	if 9 < uint32(C) {
		a6 = ac
		C = a8
		goto F
	}
	ad = ac
G:
	D = a2 - ad
	*(*int32)(unsafe.Add(a, _consts[47])) = D
	a9 = 25545904
	ba = D + 1
	if ba == 0 {
		h = D
		E = a9
		goto e
	}
	base.MemoryCopy(m, int32(25545904), ad, ba)
	h = D
	E = a9
e:
	bb = *(*int32)(unsafe.Add(a, _consts[52]))
	if bb != 0 {
		f = bb
		o = 25545872
		goto c
	}
	ae = 0
	bc = 9357320
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	if e == ae {
		f = ae
		o = bc
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bd == 0 {
		f = ae
		o = bc
		goto c
	}
	be = e + 16
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if cu != 1 {
		goto H
	}
	cv = 0
	*(*uint8)(unsafe.Add(a, _consts[54])) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if cw != 1 {
		d = 0
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[51]))
	cx = *(*int32)(unsafe.Add(a, uint32(af)+128))
	if uint32(e) < uint32(cx) {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(af)+132))
	if uint32(cy) <= uint32(e) {
		goto o
	}
	an = e
	ao = af
p:
	bq = an - ao - 120
	br = base.I32_div_s(bq, int32(8))
	bs = c + 47
	if bq <= -8 {
		goto I
	}
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(cS)
	I = br
	bw = bs
J:
	ar = bw - 1
	bx = 10
	by = base.I32_div_u_s(I, bx)
	cT = I - by*bx | 48
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cT)
	if 9 < uint32(I) {
		I = by
		bw = ar
		goto J
	}
	as = ar
K:
	J = bs - as
	*(*int32)(unsafe.Add(a, _consts[52])) = J
	bz = 25545872
	bA = J + 1
	if bA == 0 {
		f = J
		o = bz
		goto c
	}
	base.MemoryCopy(m, int32(25545872), as, bA)
	f = J
	o = bz
c:
	bB = 0
	if uint32(h+p+f-32766) < 4294934528 {
		d = bB
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, _consts[45]))
	g = cU + 16
	if p != 0 {
		goto L
	}
M:
	cV = 58
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(cV)
	bC = p + 1
	if h != 0 {
		goto N
	}
O:
	at = bC + h
	if f != 0 {
		goto P
	}
	x = at
Q:
	cX = *(*int32)(unsafe.Add(a, _consts[55]))
	if cX == 0 {
		goto R
	}
	bE = *(*int32)(unsafe.Add(a, _consts[56]))
	if bE != 0 {
		j = bE
		goto f
	}
	au = 0
	bF = *(*int32)(unsafe.Add(a, _consts[55]))
	if bF == au {
		j = au
		goto f
	}
	av = bF
S:
	aw = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if aw != 0 {
		goto T
	}
U:
	bG = *(*int32)(unsafe.Add(a, uint32(av)+32))
	if bG != 0 {
		av = bG
		goto S
	}
	j = au
f:
	if j == 0 {
		goto V
	}
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bI == bH {
		y = bH
		goto q
	}
	K = bI
W:
	ax = K - 1
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(K+(j+15)))))
	if c0 == 47 {
		y = ax
		goto q
	}
	if K != 1 {
		K = ax
		goto W
	}
	y = ax
q:
	bJ = x + 1
	ay = bJ + y
	if 32767 < uint32(ay) {
		d = bB
		goto a
	}
	c1 = 58
	*(*uint8)(unsafe.Add(a, uint32(g+x))) = uint8(c1)
	if y == 0 {
		z = ay
		goto g
	}
	base.MemoryCopy(m, bJ+g, j+16, y)
	z = ay
g:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(z+g))) = uint8(bK)
	az = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bK
	d = az
	goto a
A:
	N = *(*int32)(unsafe.Add(a, _consts[57]))
	if k == 0 {
		goto X
	}
	bX = Fn28022(m, N)
	a = m.M
	if 4096 < uint32(bX+1) {
		goto Y
	}
	bY = Fn28016(m, k, N)
	a = m.M
	aK = bY
Z:
	O = aK
r:
	if O != 0 {
		goto aa
	}
	aN = aH
ab:
	b = aN
	goto B
X:
	aJ = Fn28018(m, N)
	a = m.M
	if aJ != 0 {
		aK = aJ
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 48
	O = 0
	goto r
Y:
	*(*int32)(unsafe.Add(a, _consts[41])) = 68
	O = 0
	goto r
aa:
	s = Fn28022(m, k)
	a = m.M
	l = Fn9490(m, s&-8+24)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	aL = l + 16
	if s != 0 {
		goto ac
	}
ad:
	b0 = 1
	*(*uint8)(unsafe.Add(a, _consts[49])) = uint8(b0)
	*(*int32)(unsafe.Add(a, _consts[48])) = l
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(s+aL))) = uint8(aM)
	*(*int32)(unsafe.Add(a, _consts[47])) = aM
	aN = l
	goto ab
b:
	return 0
ac:
	base.MemoryCopy(m, aL, k, s)
	goto ad
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	b1 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b1
	Fn4144(m, 3, 8833164, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	d = 0
	goto a
D:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = b4
	E = aO
	goto e
m:
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if b9 == 0 {
		goto ae
	}
af:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP == 0 {
		goto ag
	}
	Q = aP
ah:
	A = *(*int32)(unsafe.Add(a, _consts[51]))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+120))
	aR = *(*int32)(unsafe.Add(a, uint32(A+ce&Q)+144))
	if aR == 0 {
		goto s
	}
	aS = aR
ai:
	t = A + 120 + aS<<3
	cf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if cf != Q {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R != cg {
		goto t
	}
	S = 0
	if R == S {
		W = S
		goto u
	}
	T = t + 16
	U = aO
	aT = R
aj:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aU == aV {
		goto ak
	}
	W = aU - aV
u:
	if W == 0 {
		Y = t
		Z = A
		goto n
	}
t:
	aX = *(*int32)(unsafe.Add(a, uint32(t-4)))
	if aX != 0 {
		aS = aX
		goto ai
	}
s:
	Fn4234(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ci&64 == 0 {
		goto al
	}
am:
	n = Fn4243(m, b)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if b != n {
		goto an
	}
	X = 0
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cl&64 != 0 {
		u = X
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	aY = cm - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		u = X
		goto h
	}
	Fn9443(m, n)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	u = X
h:
	Fn4233(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	aZ = 0
	if u == aZ {
		d = aZ
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, _consts[51]))
	Y = u
	Z = cp
	goto n
ae:
	ca = Fn4249(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if ca == -1 {
		goto s
	}
	cc = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(cc)
	goto af
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = Fn11775(m, b+16, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	Q = aQ
	goto ah
ak:
	V = 1
	aW = aT - V
	if aW != 0 {
		T = T + V
		U = U + V
		aT = aW
		goto aj
	}
	W = S
	goto u
al:
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj + 1
	goto am
an:
	u = n
	goto h
E:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(a3)
	aa = c + 46
	B = a3 - a1
ao:
	a4 = 10
	a5 = base.I32_div_u_s(B, a4)
	cq = B - a5*a4 | 48
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(cq)
	ab = aa - 1
	if 9 < uint32(B) {
		aa = ab
		B = a5
		goto ao
	}
	cr = 45
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(cr)
	ad = ab
	goto G
H:
	f = bd
	o = be
	goto c
o:
	cz = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if cz == 0 {
		goto ap
	}
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bf == 0 {
		goto ar
	}
	ag = bf
as:
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	cE = *(*int32)(unsafe.Add(a, uint32(F)+120))
	bh = *(*int32)(unsafe.Add(a, uint32(F+cE&ag)+144))
	if bh == 0 {
		goto v
	}
	bi = bh
at:
	v = F + 120 + bi<<3
	cF = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cF != ag {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ah != cG {
		goto w
	}
	ai = 0
	if ah == ai {
		am = ai
		goto x
	}
	aj = v + 16
	ak = be
	bj = ah
au:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bk == bl {
		goto av
	}
	am = bk - bl
x:
	if am == 0 {
		an = v
		ao = F
		goto p
	}
w:
	bn = *(*int32)(unsafe.Add(a, uint32(v-4)))
	if bn != 0 {
		bi = bn
		goto at
	}
v:
	Fn4234(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[53]))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if cI&64 == 0 {
		goto aw
	}
ax:
	i = Fn4243(m, G)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, _consts[53]))
	if i != cL {
		goto ay
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bo&64 != 0 {
		w = 0
		goto i
	}
	cM = *(*int32)(unsafe.Add(a, uint32(i)))
	bp = cM - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		w = 0
		goto i
	}
	if bo&128 != 0 {
		goto az
	}
	Fn9443(m, i)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
aA:
	w = 0
i:
	Fn4233(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	if w == 0 {
		goto aB
	}
	cP = *(*int32)(unsafe.Add(a, _consts[51]))
	an = w
	ao = cP
	goto p
ap:
	cA = Fn4249(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto b
	}
	if cA == -1 {
		goto v
	}
	cC = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(cC)
	goto aq
ar:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = Fn11775(m, e+16, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bg
	ag = bg
	goto as
av:
	al = 1
	bm = bj - al
	if bm != 0 {
		aj = aj + al
		ak = ak + al
		bj = bm
		goto au
	}
	am = ai
	goto x
aw:
	cJ = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cJ + 1
	goto ax
ay:
	w = i
	goto i
az:
	Fn28045(m, i)
	a = m.M
	goto aA
aB:
	d = 0
	goto a
I:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(bt)
	H = bt - br
	ap = c + 46
aC:
	bu = 10
	bv = base.I32_div_u_s(H, bu)
	cQ = H - bv*bu | 48
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cQ)
	aq = ap - 1
	if 9 < uint32(H) {
		H = bv
		ap = aq
		goto aC
	}
	cR = 45
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(cR)
	as = aq
	goto K
L:
	base.MemoryCopy(m, g, aC, p)
	goto M
N:
	base.MemoryCopy(m, bC+g, E, h)
	goto O
P:
	cW = 58
	*(*uint8)(unsafe.Add(a, uint32(g+at))) = uint8(cW)
	bD = at + 1
	if f != 0 {
		goto aD
	}
aE:
	x = f + bD
	goto Q
aD:
	base.MemoryCopy(m, bD+g, o, f)
	goto aE
R:
	z = x
	goto g
aF:
	cZ = *(*int32)(unsafe.Add(a, uint32(aw)+104))
	j = cZ
	goto f
T:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if cY != 1 {
		goto aF
	}
	goto U
V:
	z = x
	goto g
}
func Fn6569(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var I, e, J, K, L, N, O, P, Q, R, g, S, a, h, T, c int32
	var p, q, f, i, j, k, l, n, r, x, s, t, u, y, z, A int32
	var v, B, C, D, E, F, G, U, d, w, o, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, H, ah, ai, aj, ak, al, am int32
	_ = ak
	I = m.G0
	e = I - 16
	m.G0 = e
	J = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(e)+4)) = e + 8
	*(*int32)(unsafe.Add(b, uint32(e))) = e + 12
	K = Fn9565(m, J, 8580701, e)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto c
	}
	P = *(*int32)(unsafe.Add(b, uint32(e)+8))
	if P != 32 {
		goto d
	}
	g = Fn9468(m)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(g)+8)) = 137438953472
	*(*int64)(unsafe.Add(b, uint32(g))) = 94489280513
	a = g + 16
	h = *(*int32)(unsafe.Add(b, uint32(e)+12))
	T = m.G0
	c = T - 736
	m.G0 = c
	p = c + 704
	Fn27499(m, p, h, h)
	b = m.M
	q = c + 224
	Fn27499(m, q, h, p)
	b = m.M
	f = c + 672
	Fn27499(m, f, h, q)
	b = m.M
	i = c + 640
	Fn27499(m, i, f, f)
	b = m.M
	j = c + 416
	Fn27499(m, j, p, i)
	b = m.M
	k = c + 320
	Fn27499(m, k, h, j)
	b = m.M
	l = c + 608
	Fn27499(m, l, i, i)
	b = m.M
	n = c + 288
	Fn27499(m, n, k, k)
	b = m.M
	r = c + 576
	Fn27499(m, r, j, n)
	b = m.M
	x = c + 448
	Fn27499(m, x, l, n)
	b = m.M
	s = c + 544
	Fn27499(m, s, r, r)
	b = m.M
	t = c + 384
	Fn27499(m, t, l, s)
	b = m.M
	u = c + 352
	Fn27499(m, u, q, t)
	b = m.M
	y = c + 192
	Fn27499(m, y, l, u)
	b = m.M
	z = c + 160
	Fn27499(m, z, f, y)
	b = m.M
	Fn27499(m, c+96, f, z)
	b = m.M
	A = c + 512
	Fn27499(m, A, s, u)
	b = m.M
	v = c + 480
	Fn27499(m, v, f, A)
	b = m.M
	B = c + 256
	Fn27499(m, B, x, v)
	b = m.M
	Fn27499(m, c+128, n, B)
	b = m.M
	C = c - -64
	Fn27499(m, C, t, v)
	b = m.M
	D = c + 32
	Fn27499(m, D, f, C)
	b = m.M
	Fn27499(m, c, j, D)
	b = m.M
	Fn27499(m, a, k, c)
	b = m.M
	E = 126
e:
	Fn27499(m, a, a, a)
	b = m.M
	F = E - 1
	if F != 0 {
		E = F
		goto e
	}
	Fn27499(m, a, a, c+352)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, c+704)
	b = m.M
	Fn27499(m, a, a, c)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, c+160)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, c)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, c+256)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, c - -64)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, c+96)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, c+320)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, c+512)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, c+192)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, c+480)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, c)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, c+128)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, a)
	b = m.M
	Fn27499(m, a, a, c+32)
	b = m.M
	m.G0 = c + 736
	G = 0
	U = m.G0
	d = U - 16
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(G)
	w = G
f:
	o = h + w
	V = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	W = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	X = V | W
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(o+1))))
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	aa = Y | Z
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(o+2))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	ad = ab | ac
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(o+3))))
	af = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	ag = ae | af
	*(*uint8)(unsafe.Add(b, uint32(d)+15)) = uint8(ag)
	H = w + 4
	if 32 != H {
		w = H
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(d)+15)))
	if int32(uint32(ah-1)>>31) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(b, uint32(l1))) = g
	am = 0
	*(*uint8)(unsafe.Add(b, uint32(g)+48)) = uint8(am)
b:
	m.G0 = e + 16
	return
a:
	return
c:
	N = *(*int32)(unsafe.Add(b, _consts[2]))
	Fn6481(m, N)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	Q = *(*int32)(unsafe.Add(b, _consts[59]))
	Fn9541(m, Q, 1, 8749546, 0)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	Fn9443(m, g)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(b, _consts[59]))
	ak = Fn9987(m, aj, 8591181, 0)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var f, bd, b, ah, ai, be, bf, j, c, w, bg, E, bh, aj, L, bi int32
	var bj, bk, bl, o, ak, bm, N, d, g, al, F, bn, k, bo, bp, bq int32
	var br, bs, am, x, bt, an, y, z, bu, ao, ap, O, aq, P, ar, as int32
	var A, at, bv, Q, bw, au, av, bx, by, bz, bA, bB, t, bC, R, bD int32
	var aw, bE, bF, S, bG, bH, T, bI, bJ, bK, bL, bM, bN, bO, ax, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, e int32
	var b5, b6, b7, b8, U, b9, ca, ay, B, cb, cc, cd, ce, az, cf, cg int32
	var aA, ch, ci, cj, aB, ck, V, aC, aD, cl, cm, cn, co, u, aE, l int32
	var p, W, aF, cp, aG, q, G, X, aH, aI, aJ, v, aK, aL, cq, Y int32
	var cr, aM, cs, ct, cu, C, cv, cw, aN, aO, aP, aQ, cx, aR, Z, cy int32
	var cz, aS, cA, cB, aT, aU, aa, cC, cD, cE, cF, r, aV, aW, aX, cG int32
	var H, cH, aY, aZ, I, cI, a0, a1, cJ, a2, a3, cK, cL, a4, cM, ab int32
	var cN, a5, J, D, a6, cO, a7, cP, cQ, a8, ac, ad, ae, K, cR, h int32
	var i, cS, cT, af, ag, cU, a9, cV, ba, cW, n, cX, cY, bb, bc, cZ int32
	var s int32
	f = 0
	bd = m.G0
	b = bd - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if l4 != 0 {
		goto D
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+50)))
	j = int32(uint32(bf&32) >> 5)
m:
	if l3 != 0 {
		goto E
	}
	c = 9357320
F:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w == 1 {
		goto G
	}
H:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if E&256 == 0 {
		goto I
	}
J:
	if l7 != 0 {
		N = w
		d = c
		g = f
		goto n
	}
	if l6 == 0 {
		goto K
	}
L:
	if w == 1 {
		goto M
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if L&64 != 0 {
		goto o
	}
	if L&16777600 != 256 {
		o = f
		goto g
	}
	if L&33554432 != 0 {
		goto p
	}
o:
	bi = Fn13164(m, c)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	o = bi
g:
	if o != 0 {
		goto N
	}
	ak = c
O:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = bm
	d = ak
	g = o
n:
	if N != 1 {
		goto P
	}
	k = l2
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch bo - 1 {
	case 0:
		goto R
	case 1:
		goto S
	default:
		n = g
	}
d:
	if n == 0 {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[cX].(func(*base.Module, int32))(m, n)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
i:
	bb = -1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bc == 0 {
		s = bb
		goto e
	}
	Fn13161(m, bc)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	s = bb
e:
	m.G0 = b + 16
	return s
D:
	ah = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ai == 0 {
		j = ah
		goto m
	}
	Fn13161(m, ai)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 0
		j = ah
		goto m
	}
a:
	return 0
E:
	c = l3
	goto F
q:
	Fn12994(m, l0, 8816087, ba)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	n = p
	goto d
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a9 == 0 {
		s = h
		goto e
	}
	Fn13161(m, a9)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	s = h
	goto e
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l4 != 0 {
		goto U
	}
	ag = 0
	if af == ag {
		s = ag
		goto e
	}
	Fn13161(m, af)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	s = ag
	goto e
c:
	if i != 0 {
		goto V
	}
W:
	if h != 0 {
		goto T
	}
	goto j
k:
	Fn13002(m, l0, K, l1, ad, l2)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	h = K
	i = ae
	goto c
X:
	if E&128 == 0 {
		goto j
	}
	H = l2
Y:
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	if cH == 4 {
		goto Z
	}
aa:
	Fn12994(m, l0, 8816087, 8545023)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto i
ab:
	Fn12994(m, l0, 8816087, 8812410)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	n = g
	goto d
I:
	if E&64 == 0 {
		goto X
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l7 != 0 {
		l = c
		p = f
		W = aC
		goto r
	}
	if E&268435456|l6 == 0 {
		l = c
		p = f
		W = 1
		goto r
	}
	if w == 1 {
		goto ac
	}
ad:
	cl = Fn13164(m, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	u = cl
l:
	if u != 0 {
		goto ae
	}
	aE = c
af:
	l = aE
	p = u
	W = 0
r:
	if j != 0 {
		goto ag
	}
	aF = 0
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	aG = 0
	q = l
	G = aG
	X = aG
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aI = aH - 9
	if int32(1)<<(uint(aI)%32)&8388627 != 0 {
		goto ai
	}
	aJ = 0
aj:
	if aJ != 0 {
		goto ak
	}
	v = 0
	aK = aH
al:
	switch aK & 255 {
	case 0, 9, 10, 13, 32:
		goto am
	default:
	}
	aL = 1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(q+v+aL))))
	v = v + aL
	aK = cq
	goto al
G:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if bg == 46 {
		goto J
	}
	goto H
K:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+51)))
	if bh&16 == 0 {
		N = w
		d = c
		g = f
		goto n
	}
	goto L
p:
	bk = Fn13163(m, c)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	o = bk
	goto g
M:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	switch aj - 1 {
	case 0:
		o = f
		goto g
	case 1:
		goto p
	default:
	}
	if aj != 46 {
		goto o
	}
	o = f
	goto g
N:
	ak = o
	goto O
P:
	al = l2
an:
	F = *(*int32)(unsafe.Add(a, uint32(al)+64))
	if F == 0 {
		goto ab
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if bn != 1 {
		al = F
		goto an
	}
	k = F
	goto Q
b:
	if e != 0 {
		goto ao
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+51)))
	if ce&8 == 0 {
		goto ap
	}
	az = 0
	cf = *(*int32)(unsafe.Add(a, uint32(k)+88))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = Fn13000(m, l0, l1, l2, cf, d, cg, az, l5)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if aA == 0 {
		h = az
		i = g
		goto c
	}
	if aA < 0 {
		goto aq
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if cj&64 != 0 {
		goto ar
	}
	aB = 1824
as:
	h = aB
	i = g
	goto c
R:
	bX = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if bX == 28 {
		goto at
	}
	if j != 0 {
		goto au
	}
	b3 = Fn13174(m, k, d, 0, l1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	e = b3
	goto b
S:
	bp = *(*int32)(unsafe.Add(a, uint32(k)+88))
	switch bp - 21 {
	case 0:
		goto av
	default:
	case 7:
		goto aw
	}
	if j != 0 {
		goto ax
	}
	bV = Fn13174(m, k, d, 0, l1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	e = bV
	goto b
av:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	if d == am {
		goto ay
	}
	x = d
az:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	an = bt - 9
	if 23 < uint32(an) {
		goto t
	}
	if int32(1)<<(uint(an)%32)&8388627 == 0 {
		goto t
	}
	x = x + 1
	goto az
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	br = Fn12998(m, l0, bq, 0, d, b+8, j)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	e = br
	goto b
aA:
	Q = Fn13164(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if Q != 0 {
		goto aB
	}
	au = d
aC:
	av = Fn12465(m, au, b+12)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[by].(func(*base.Module, int32))(m, Q)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if av == 0 {
		goto aD
	}
	t = av
aE:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = Fn12999(m, l0, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aw == 0 {
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[bE].(func(*base.Module, int32))(m, aw)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if R != 0 {
		goto u
	}
	S = 1824
	bG = Fn13157(m, 21)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	T = 0
	Fn12996(m, l0, S, 0, bG, 8816691, d, T, T, T)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if t == 0 {
		e = S
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[bJ].(func(*base.Module, int32))(m, t)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = S
	goto b
aF:
	Fn12994(m, l0, 8829221, 9256826)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = -1
	goto b
v:
	switch at + 1 {
	case 0:
		goto aF
	case 1:
		goto aA
	default:
		e = 1824
		goto b
	}
ay:
	at = -1
	goto v
t:
	y = 1
	z = Fn12324(m, x, -1, y)
	a = m.M
	if z == 0 {
		A = y
		goto f
	}
	if x == z {
		A = y
		goto f
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bu == 58 {
		goto aG
	}
	aq = z
aH:
	P = aq
aI:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	as = ar - 9
	if 23 < uint32(as) {
		goto w
	}
	if int32(1)<<(uint(as)%32)&8388627 == 0 {
		goto w
	}
	P = P + 1
	goto aI
f:
	at = A
	goto v
aG:
	ao = 1
	ap = z + ao
	O = Fn12324(m, ap, -1, ao)
	a = m.M
	if O == 0 {
		A = y
		goto f
	}
	if ap == O {
		A = y
		goto f
	}
	aq = O
	goto aH
w:
	A = base.B2i32(ar&255 != 0)
	goto f
aB:
	au = Q
	goto aC
aD:
	bA = Fn12689(m, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	t = bA
	goto aE
u:
	if j != 0 {
		goto aJ
	}
	bR = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[bR].(func(*base.Module, int32))(m, t)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	e = 0
	goto b
aJ:
	if R != 0 {
		goto aK
	}
	ax = 0
	bP = Fn13160(m, ax, t)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bP
	e = ax
	goto b
aK:
	bL = Fn12689(m, R)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = Fn13160(m, bL, t)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bN
	e = 0
	goto b
ax:
	bT = Fn13174(m, k, d, b+8, l1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	e = bT
	goto b
at:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bZ = Fn12998(m, 0, bY, l1, d, b+8, j)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	e = bZ
	goto b
au:
	b1 = Fn13174(m, k, d, b+8, l1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = b1
	goto b
aL:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+48)))
	if ck&64 != 0 {
		goto aM
	}
	V = 1824
aN:
	if l5 != 0 {
		ad = d
		ae = g
		K = V
		goto k
	}
	h = V
	i = g
	goto c
ao:
	if 0 <= e {
		goto aL
	}
	b5 = Fn12689(m, 9299373)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn12703(m, b5, 8812442)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	U = Fn12703(m, b7, 9344683)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ca - 1 {
	case 0:
		goto aO
	case 1:
		ay = 1818
		goto x
	default:
	}
aP:
	if U == 0 {
		n = g
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[cc].(func(*base.Module, int32))(m, U)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	n = g
	goto d
x:
	B = 0
	Fn12997(m, l0, 2, ay, B, B, U, 8816087, B, B, B)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto aP
aO:
	ay = 3069
	goto x
ap:
	h = 0
	i = g
	goto c
aq:
	Fn12994(m, l0, 8816087, 8814019)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	n = g
	goto d
ar:
	aB = 1825
	goto as
aM:
	V = 1825
	goto aN
aQ:
	cn = Fn13163(m, c)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	u = cn
	goto l
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	switch aD - 1 {
	case 0:
		u = f
		goto l
	case 1:
		goto aQ
	default:
	}
	if aD == 46 {
		u = f
		goto l
	}
	goto ad
ae:
	aE = u
	goto af
ag:
	aF = b + 4
	goto ah
ai:
	aJ = base.B2i32(uint32(aI) <= 23)
	goto aj
ak:
	q = q + 1
	goto s
am:
	if v != 0 {
		goto aR
	}
	aR = X
aS:
	Z = 0
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+51)))
	if cy&8 == Z {
		h = Z
		i = p
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aS = Fn13000(m, l0, l1, l2, 0, l, cz, aR, l5)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if aS == 0 {
		h = Z
		i = p
		goto c
	}
	if !(0 <= aS) {
		ba = 8813815
		goto q
	}
aT:
	if l5 == 0 {
		goto aU
	}
	if W != 0 {
		goto aV
	}
	aW = l
	aX = p
aW:
	ad = aW
	ae = aX
	K = 1825
	goto k
aR:
	Y = Fn12688(m, q, v)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aM = Fn12995(m, l0, l1, cp, Y, aF, l5, 0, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if Y != 0 {
		goto aX
	}
aY:
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C != 0 {
		goto aZ
	}
	aO = G
a0:
	if aM != 0 {
		goto a1
	}
	aP = X + 1
	aQ = q + v
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cx != 0 {
		q = aQ
		G = aO
		X = aP
		goto s
	}
	aR = aP
	goto aS
aX:
	ct = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[ct].(func(*base.Module, int32))(m, Y)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto aY
aZ:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cv == 0 {
		goto a2
	}
	if G == 0 {
		goto y
	}
	if C == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = C
y:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = cw
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	aO = aN
	goto a0
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	aN = C
	goto a3
a1:
	if 0 <= aM {
		goto aT
	}
	ba = 8813853
	goto q
aU:
	h = 1825
	i = p
	goto c
aV:
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cB == 1 {
		goto a4
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if aa&64 != 0 {
		goto z
	}
	if aa&16777600 != 256 {
		r = 0
		goto h
	}
	if aa&33554432 != 0 {
		goto A
	}
z:
	cC = Fn13164(m, l)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	r = cC
h:
	if r != 0 {
		goto a5
	}
	aV = l
a6:
	aW = aV
	aX = r
	goto aW
A:
	cE = Fn13163(m, l)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	r = cE
	goto h
a4:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	switch aU - 1 {
	case 0:
		r = aT
		goto h
	case 1:
		goto A
	default:
	}
	if aU != 46 {
		goto z
	}
	r = aT
	goto h
a5:
	aV = r
	goto a6
B:
	if l5 == 0 {
		goto a7
	}
	ad = a8
	ae = ac
	K = 1826
	goto k
a8:
	if a1 != 0 {
		goto a9
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if a4&134217728 == 0 {
		goto j
	}
	if l7 != 0 {
		J = c
		D = f
		goto C
	}
	if a4&268435456|l6 == 0 {
		J = c
		D = f
		goto C
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ab = Fn13001(m, cM, c)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if ab != 0 {
		goto ba
	}
	a5 = c
bb:
	J = a5
	D = ab
C:
	a6 = 0
	cO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = Fn13000(m, l0, l1, l2, a6, J, cO, a6, l5)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if a7 == 0 {
		h = 0
		i = D
		goto c
	}
	if 0 <= a7 {
		a8 = J
		ac = D
		goto B
	}
	Fn12994(m, l0, 8816087, 8813892)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	n = D
	goto d
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(H)+92))
	if aY != 0 {
		goto bc
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+64))
	if a3 != 0 {
		H = a3
		goto Y
	}
	goto aa
bc:
	if j != 0 {
		goto bd
	}
	aZ = 0
be:
	I = aY
bf:
	cI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a0 = 0
	a1 = Fn12995(m, l0, l1, cI, c, aZ, a0, 1, a0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if a1 <= 0 {
		goto a8
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a2 != 0 {
		I = a2
		goto bf
	}
	a8 = c
	ac = f
	goto B
bd:
	aZ = b + 8
	goto be
a9:
	Fn12994(m, l0, 8816087, 8813931)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto i
ba:
	a5 = ab
	goto bb
a7:
	h = 1826
	i = ac
	goto c
V:
	cS = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[cS].(func(*base.Module, int32))(m, i)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto W
U:
	*(*int32)(unsafe.Add(a, uint32(l4))) = af
	s = 0
	goto e
}
func Fn13054(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, bP, c, aE, b, d, bQ, bR, aF, A, bS, V, bT, W, bU, bV int32
	var l, aG, aH, bW, aI, bX, X, Y, bY, Z, aa, bZ, b0, b1, b2, b3 int32
	var aJ, b4, b5, aK, b6, b7, B, b8, b9, ca, aL, cb, cc, C, cd, ce int32
	var cf, cg, ch, ci, cj, ck, aM, cl, cm, aN, cn, co, aO, cp, cq, n int32
	var aP, ab, cr, D, aQ, ac, aR, cs, ct, aS, E, aT, ad, aU, aV, cu int32
	var aW, cv, cw, cx, cy, aX, aY, ae, cz, cA, o, cB, aZ, cC, cD, cE int32
	var F, af, cF, a0, p, cG, cH, cI, cJ, ag, a1, a2, q, a3, cK, cL int32
	var cM, cN, ah, a4, a5, cO, cP, cQ, cR, cS, ai, cT, cU, a6, r, cV int32
	var cW, cX, cY, cZ, c0, c1, aj, c2, c3, c4, ak, c5, a7, s, c6, c7 int32
	var c8, a8, c9, e, a9, al, G, am, H, i, I, ba, bb, t, bc, bd int32
	var J, u, be, h, j, da, db, bf, bg, bh, v, bi, bj, an, w, bk int32
	var bl, dc, x, K, L, N, dd, O, de, bm, bn, bo, bp, ao, bq, br int32
	var bs, ap, bt, bu, bv, bw, P, aq, bx, ar, by, bz, bA, as, bB, bC int32
	var at, au, av, bD, bE, aw, ax, ay, bF, df, dg, dh, k, di, dj, dk int32
	var bG, dl, dm, dn, f, do, dp, Q, dq, R, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, az, dE, dF, bH, y, dG, dH, dI, aA int32
	var bI, dJ, dK, dL, dM, dN, dO, bJ, g, z, bK, dP, bL, aB, dQ, dR int32
	var aC, dS, dT, aD, bM, S, dU, bN, bO, T, dV int32
	U = 0
	bP = m.G0
	c = bP - 16
	m.G0 = c
	if l0 == U {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aE&262144 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aE | 262144
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if d == 0 {
		goto F
	}
	Fn13054(m, d, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if bR&2 == 0 {
		goto G
	}
	V = U
H:
	if l0 != d {
		goto I
	}
	Z = d
J:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	bZ = Fn13048(m, c+12, Z)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn13048(m, c+8, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn13022(m, l1, 3049, Z, aa, 9264651, bZ, b1, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aJ != 0 {
		goto K
	}
L:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aK != 0 {
		goto M
	}
N:
	B = 3049
o:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+28))
	if b == b9 {
		n = B
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cb = Fn13130(m, l1, b, ca, int32(uint32(aL)>>14)&2|int32(uint32(aL)>>16)&1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == 0 {
		n = B
		goto i
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	cd = Fn13048(m, c+12, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn13048(m, c+8, d)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ci = Fn13048(m, c+4, ch)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn13022(m, l1, 3047, l0, C, 9264287, cd, cf, ci)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM != 0 {
		goto O
	}
P:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN != 0 {
		goto Q
	}
R:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aO != 0 {
		goto S
	}
T:
	n = 3047
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aP == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	switch ab - 1 {
	case 0:
		goto U
	default:
	case 3:
		goto q
	case 4:
		goto r
	}
s:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cs != 45 {
		goto c
	}
r:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+52))
	switch ct - 4 {
	case 0, 2:
		goto V
	default:
	}
c:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aV == 0 {
		goto W
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cu&8 != 0 {
		goto X
	}
	aW = 8472840
Y:
	cv = Fn12549(m, aV, aW)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aX = cv
	aY = cy
	ae = cx
Z:
	if ae != 5 {
		goto aa
	}
ab:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	switch cA - 3 {
	case 0:
		goto ac
	case 1, 3:
		goto d
	default:
	}
t:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ak = 0
	Fn13022(m, l1, 3059, b, c4, 8840616, ak, ak, ak)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
F:
	n = U
	goto i
a:
	return
G:
	aF = 3046
	A = 0
	Fn13022(m, l1, aF, l0, A, 8663373, A, A, A)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	V = aF
	goto H
I:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if bT == 0 {
		B = V
		goto o
	}
	W = 0
	bU = m.G0
	m.G0 = bU - 32
	bV = m.G0
	if bV < W {
		goto ad
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if l == 0 {
		X = W
		goto u
	}
	if d == l {
		goto ae
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if aG&512 != 0 {
		X = W
		goto u
	}
	aH = 512
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = aG | aH
	bW = Fn13129(m, d, l)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)+80))
	bX = *(*int32)(unsafe.Add(a, uint32(aI)+48))
	*(*int32)(unsafe.Add(a, uint32(aI)+48)) = bX ^ aH
	X = bW
u:
	Y = X
af:
	bY = m.G0
	m.G0 = bY + 32
	if Y == 0 {
		B = V
		goto o
	}
	Z = Y
	goto J
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	Y = d
	goto af
K:
	b4 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[b4].(func(*base.Module, int32))(m, aJ)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto L
M:
	b6 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[b6].(func(*base.Module, int32))(m, aK)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto N
O:
	cl = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[cl].(func(*base.Module, int32))(m, aM)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto P
Q:
	cn = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[cn].(func(*base.Module, int32))(m, aN)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto R
S:
	cp = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[cp].(func(*base.Module, int32))(m, aO)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto T
v:
	T = 0
	Fn13022(m, l1, 3048, l0, T, 8650908, T, T, T)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto b
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if a8 == 0 {
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if c9&16 != 0 {
		goto b
	}
	e = a8
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if a9&8192 != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+28))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al == G {
		goto j
	}
	am = 0
	if G == am {
		u = am
		goto k
	}
	H = G
	i = am
ah:
	I = *(*int32)(unsafe.Add(a, uint32(H)+64))
	if H == I {
		u = i
		goto k
	}
	if i&524288 != 0 {
		goto ai
	}
	ba = i | 262144
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(H)+48))
	if int32(uint32(bb&2)>>1) != 0 {
		goto ak
	}
	t = i
al:
	bc = 524288
	if t&bc != 0 {
		goto am
	}
	bd = t | bc
an:
	if int32(uint32(bb&4)>>2) != 0 {
		goto ao
	}
	J = t
ap:
	if I == 0 {
		u = J
		goto k
	}
	if I != al {
		H = I
		i = J
		goto ah
	}
	u = J
k:
	be = G
	h = a9 << 7 & 786432
aq:
	j = *(*int32)(unsafe.Add(a, uint32(be)+64))
	if j == 0 {
		w = h
		goto x
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if da != 5 {
		goto ar
	}
as:
	bf = 262144
	if h&bf != 0 {
		goto at
	}
	bg = h | bf
au:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if int32(uint32(bh&262144)>>18) != 0 {
		goto av
	}
	v = h
aw:
	bi = 524288
	if v&bi != 0 {
		goto ax
	}
	bj = v | bi
ay:
	if int32(uint32(bh&524288)>>19) != 0 {
		goto az
	}
	an = v
aA:
	if j != al {
		be = j
		h = an
		goto aq
	}
	w = an
x:
	if w == 0 {
		goto j
	}
	bk = 262144
	if u&bk != 0 {
		goto aB
	}
	bl = 0
aC:
	if bl != 0 {
		goto e
	}
	if w&524288 == 0 {
		goto j
	}
	if u&524288 != 0 {
		goto e
	}
j:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	x = *(*int32)(unsafe.Add(a, uint32(dc)+24))
	if x != 0 {
		goto aD
	}
aE:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bG = Fn12286(m, 10, dk)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(dm)+24)) = bG
	if bG == 0 {
		goto f
	}
aF:
	dn = *(*int32)(unsafe.Add(a, _consts[61]))
	f = m.T0[dn].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if f == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	dp = *(*int32)(unsafe.Add(a, _consts[61]))
	Q = m.T0[dp].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if Q == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	du = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dy = Fn12295(m, dv, dw, dx, f)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		bJ = f
		goto y
	}
	dA = Fn12689(m, 9299373)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = Fn12703(m, dA, 8603710)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	az = Fn12703(m, dC, 9344683)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch dF - 1 {
	case 0:
		goto aH
	case 1:
		bH = 1818
		goto z
	default:
	}
aI:
	if az != 0 {
		goto aJ
	}
aK:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aA != 0 {
		goto aL
	}
aM:
	dN = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[dN].(func(*base.Module, int32))(m, f)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
f:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if bN&131072 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bN | 131072
e:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if bO != 0 {
		e = bO
		goto ag
	}
	goto b
p:
	if n != 0 {
		goto b
	}
	goto w
q:
	D = b
aN:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ == 5 {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if ac == 45 {
		goto m
	}
	if aQ == 1 {
		goto aO
	}
aP:
	aR = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if aR != 0 {
		D = aR
		goto aN
	}
m:
	if ab == 5 {
		goto r
	}
	goto s
U:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cr == 45 {
		goto s
	}
	goto q
aO:
	if ac == 23 {
		goto v
	}
	if ac == 46 {
		goto m
	}
	goto aP
V:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aS == 0 {
		goto c
	}
	E = aS
aQ:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if aT == 5 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if ad == 45 {
		goto c
	}
	if aT == 1 {
		goto aR
	}
aS:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if aU != 0 {
		E = aU
		goto aQ
	}
	goto c
aR:
	if ad == 23 {
		goto v
	}
	if ad == 46 {
		goto c
	}
	goto aS
W:
	aX = 0
	aY = aP
	ae = ab
	goto Z
X:
	aW = 8896051
	goto Y
A:
	if aj == 0 {
		goto b
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[c7].(func(*base.Module, int32))(m, aj)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto b
B:
	s = 0
	Fn12997(m, l1, 2, a7, s, s, aj, 8581203, s, s, s)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto A
aT:
	a7 = 3069
	goto B
d:
	switch ae - 1 {
	case 0:
		goto aU
	default:
	case 3:
		ah = b
		goto n
	}
aV:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	switch cM - 4 {
	case 0, 2:
		goto aW
	default:
		goto p
	}
aa:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cz != 45 {
		goto d
	}
	goto ab
ac:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cB == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aZ == 0 {
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 2 < uint32(cC-6) {
		goto t
	}
	cD = m.G0
	m.G0 = cD - 32
	cE = m.G0
	if cE < 0 {
		goto aX
	}
	F = 1
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if af == 0 {
		q = F
		goto g
	}
	cF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if cF == 0 {
		q = F
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if a0 == 0 {
		q = F
		goto g
	}
	p = a0
aY:
	cG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	switch cH - 2 {
	case 0, 12:
		goto aZ
	default:
	}
	cJ = Fn13128(m, p)
	a = m.M
	ag = base.B2i32(cJ == 0)
a0:
	a1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a1 == 7 {
		goto a1
	}
	if ag == 0 {
		goto C
	}
	q = 0
g:
	a3 = q
a2:
	cK = m.G0
	m.G0 = cK + 32
	if a3 == 0 {
		goto t
	}
	goto d
aX:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	a3 = base.B2i32(a1 != 7)
	goto a2
aZ:
	cI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ag = base.B2i32(cI != 0)
	goto a0
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if a2 != 0 {
		p = a2
		goto aY
	}
	goto a3
a1:
	if ag == 0 {
		q = F
		goto g
	}
	goto C
n:
	a4 = 1
	a5 = Fn12995(m, l1, aX, ah, aY, l0+96, a4, a4, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if a5 < 0 {
		goto a4
	}
	if a5|n == 0 {
		goto w
	}
	goto b
aU:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cL != 45 {
		ah = b
		goto n
	}
	goto aV
aW:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = cN
	goto n
a4:
	cP = Fn12689(m, 9299373)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = Fn12703(m, cP, 9256712)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ai = Fn12703(m, cR, 9344683)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch cU - 1 {
	case 0:
		goto a5
	case 1:
		a6 = 1818
		goto D
	default:
	}
a6:
	if ai != 0 {
		goto a7
	}
a8:
	cY = Fn12689(m, 9299373)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	c0 = Fn12703(m, cY, 8661262)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aj = Fn12703(m, c0, 9344683)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch c3 - 1 {
	case 0:
		goto aT
	case 1:
		a7 = 1818
		goto B
	default:
		goto A
	}
D:
	r = 0
	Fn12997(m, l1, 2, a6, r, r, ai, 8472960, r, r, r)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto a6
a5:
	a6 = 3069
	goto D
a7:
	cW = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[cW].(func(*base.Module, int32))(m, ai)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto a8
ai:
	ba = i
	goto aj
ak:
	t = ba
	goto al
am:
	bd = t
	goto an
ao:
	J = bd
	goto ap
ar:
	db = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if db != 45 {
		w = h
		goto x
	}
	goto as
at:
	bg = h
	goto au
av:
	v = bg
	goto aw
ax:
	bj = v
	goto ay
az:
	an = bj
	goto aA
aB:
	bl = w & bk
	goto aC
l:
	S = 0
	Fn12269(m, S, S, S, 16, S)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto f
y:
	g = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bK < z {
		goto a9
	}
	if z <= 0 {
		goto ba
	}
	if 536870911 < uint32(z) {
		goto l
	}
	bL = 1
	aB = int32(uint32(z+bL)>>(uint(bL)%32)) + z
bb:
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	dR = *(*int32)(unsafe.Add(a, _consts[62]))
	aC = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, dQ, aB<<2)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if aC == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aD = dT
	bM = aC
bc:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(bM+aD<<2))) = l0
	goto f
aD:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+52))
	N = 0
	dd = m.G0
	O = dd - 16
	m.G0 = O
	if x == N {
		k = N
		goto h
	}
	if K == 0 {
		k = N
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if de == 0 {
		k = N
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bn = base.I32_rotl(bm, int32(15))
	bo = bm ^ 15104
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bp != 0 {
		goto bd
	}
	bv = bn
	bw = bo
be:
	P = bw * 9
	aq = base.I32_rotl(bv+P, int32(7)) * 5
	if L == 0 {
		at = aq
		au = P
		goto E
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bx == 0 {
		at = aq
		au = P
		goto E
	}
	ar = L + 1
	by = bx
	bz = aq
	bA = P
bf:
	as = (bA + by&255) * 9
	bB = base.I32_rotl(as+bz, int32(7)) * 5
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bC != 0 {
		ar = ar + 1
		by = bC
		bz = bB
		bA = as
		goto bf
	}
	at = bB
	au = as
E:
	av = 0
	bD = au * 9
	bE = 5
	aw = base.I32_rotl(at+bD, int32(7)) * bE
	ax = aw ^ bD + base.I32_rotl(aw, int32(14))
	ay = ax ^ aw + base.I32_rotl(ax, int32(26))
	bF = ay ^ ax + base.I32_rotl(ay, bE)
	df = Fn12292(m, x, K, L, av, bF^ay+base.I32_rotl(bF, int32(24)), O+12)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if dg == av {
		k = av
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(df)+16))
	k = dh
h:
	m.G0 = O + 16
	if k != 0 {
		bJ = k
		goto y
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+24))
	if dj != 0 {
		goto aF
	}
	goto aE
bd:
	ao = K + 1
	bq = bp
	br = bn
	bs = bo
bg:
	ap = (bs + bq&255) * 9
	bt = base.I32_rotl(ap+br, int32(7)) * 5
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bu != 0 {
		ao = ao + 1
		bq = bu
		br = bt
		bs = ap
		goto bg
	}
	bv = bt
	bw = ap
	goto be
aG:
	R = 0
	Fn12269(m, R, R, R, 16, R)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	ds = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[ds].(func(*base.Module, int32))(m, f)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto f
z:
	y = 0
	Fn12997(m, l1, 2, bH, y, y, az, 8937874, y, y, y)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto aI
aH:
	bH = 3069
	goto z
aJ:
	dH = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[dH].(func(*base.Module, int32))(m, az)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto aK
aL:
	bI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bI != 0 {
		goto bh
	}
bi:
	dL = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[dL].(func(*base.Module, int32))(m, aA)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto aM
bh:
	dJ = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[dJ].(func(*base.Module, int32))(m, bI)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto bi
a9:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	aD = bK
	bM = dP
	goto bc
ba:
	aB = 20
	goto bb
}
func Fn13138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var at, b, au, Q, av, R, aw, j, ax, ay, S, az, T, aA, d, aB int32
	var U, aC, e, aD, f, c, g, V, aE, h, aF, W, aG, aH, w, aI int32
	var x, X, aJ, aK, aL, y, Y, aM, aN, aO, aP, aQ, aR, z, aS, Z int32
	var aT, A, aU, B, aV, aa, q, C, r, aW, D, ab, n, ac, i, ad int32
	var k, s, ae, aX, aY, aZ, a0, a1, a2, a3, t, a4, a5, a6, a7, a8 int32
	var af, ag, E, a9, ba, ah, bb, bc, bd, l, u, ai, aj, F, G, be int32
	var o, H, bf, bg, bh, ak, bi, I, bj, bk, al, bl, J, bm, bn, am int32
	var bo, K, bp, bq, an, br, L, bs, bt, ao, bu, N, bv, bw, ap, bx int32
	var O, by, bz, aq, bA, P, bB, bC, ar, bD, v, bE, as, bF, p, bG int32
	var bH, bI, bJ int32
	_, _ = aM, aO
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if l2 != 0 {
		goto i
	}
	Q = -1
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av != 2 {
		j = Q
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if R == 0 {
		j = Q
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	j = aw
e:
	Fn13006(m, b+92, l0, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if l1 == 1840 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(l6)))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	U = Fn12703(m, aB, 9007856)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	e = Fn12703(m, U, 9272870)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	switch d - 1000 {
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
		f = 8642830
		c = d
		g = e
		goto c
	case 7:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	default:
	}
	f = 8593507
	c = d
	g = e
c:
	V = Fn12703(m, g, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	h = Fn12703(m, V, 9295048)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	if uint32(c-1009) <= 2 {
		goto v
	}
	switch c - 1000 {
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
	default:
	}
	if j == 2 {
		goto E
	}
	as = Fn12703(m, h, 9343219)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	p = 0
	Fn12997(m, l0, 2, l1, l2, p, as, p, p, p, p)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bI = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[bI].(func(*base.Module, int32))(m, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	m.G0 = b + 96
	return
i:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = au
	goto e
a:
	return
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+92))
	S = Fn12703(m, ay, 9007856)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	T = Fn12703(m, S, 9272870)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	f = 8661076
	c = 1007
	g = T
	goto c
p:
	f = 8507564
	c = d
	g = e
	goto c
o:
	f = 8507579
	c = d
	g = e
	goto c
u:
	f = 8738127
	c = d
	g = e
	goto c
t:
	f = 8738036
	c = d
	g = e
	goto c
s:
	f = 8738019
	c = d
	g = e
	goto c
q:
	f = 8661076
	c = d
	g = e
	goto c
r:
	f = 8875763
	c = d
	g = e
	goto c
k:
	f = 8778529
	c = d
	g = e
	goto c
l:
	f = 8778449
	c = d
	g = e
	goto c
m:
	f = 8778516
	c = d
	g = e
	goto c
n:
	f = 8778436
	c = d
	g = e
	goto c
v:
	if j == 2 {
		goto F
	}
	W = 9296858
G:
	aG = Fn12703(m, h, W)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG
	w = 0
	aI = m.G0
	x = aI - 16
	m.G0 = x
	if l6 == w {
		y = w
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l6)+32))
	if X == 0 {
		y = w
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	aK = Fn28006(m, aJ+1, x+12, 10)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	y = aK
f:
	Y = 16
	m.G0 = x + Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	aM = Fn27984(m, b - -64, 24, 8429784, b+Y)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	aO = Fn27984(m, b+32, 24, 8429784, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[63])))
	z = Fn12703(m, aQ, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	if j == 2 {
		goto H
	}
	A = 0
	Fn12997(m, l0, 2, l1, l2, A, z, b+32, b - -64, A, A)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
F:
	W = 9296891
	goto G
H:
	Z = 0
	Fn12997(m, l0, 2, l1, l2, Z, z, l3, b+32, b - -64, Z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
B:
	aq = Fn12703(m, h, 9344271)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	P = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12997(m, l0, 2, l1, l2, P, aq, l3, bB, P, P)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
A:
	ap = Fn12703(m, h, 9344339)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	O = 0
	by = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12997(m, l0, 2, l1, l2, O, ap, l3, by, O, O)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
z:
	ao = Fn12703(m, h, 9344454)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	N = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12997(m, l0, 2, l1, l2, N, ao, l3, bv, N, N)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
x:
	an = Fn12703(m, h, 9344494)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	L = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12997(m, l0, 2, l1, l2, L, an, l3, bs, L, L)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
y:
	am = Fn12703(m, h, 9344142)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	K = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12997(m, l0, 2, l1, l2, K, am, l3, bp, K, K)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
w:
	al = Fn12703(m, h, 9344208)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	J = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12997(m, l0, 2, l1, l2, J, al, l3, bm, J, J)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
C:
	ak = Fn12703(m, h, 9344401)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	I = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	Fn12997(m, l0, 2, l1, l2, I, ak, l3, bj, I, I)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
D:
	B = Fn12703(m, h, 9339675)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	q = l5
	C = aa
I:
	r = *(*int32)(unsafe.Add(a, uint32(q)+64))
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if aW == 1 {
		goto J
	}
	n = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if n&64 != 0 {
		goto K
	}
	if n&128 != 0 {
		goto L
	}
	if n&256 == 0 {
		goto M
	}
	if n&16777216 != 0 {
		goto N
	}
	if n&33554432 != 0 {
		goto O
	}
	ac = 3
P:
	i = ac
d:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+68))
	if ad == 0 {
		goto Q
	}
	k = C
	s = ad
	ae = 0
R:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if aX != 1007 {
		l = k
		u = ae
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aZ = Fn13139(m, aY, i, b - -64, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto S
	}
	if k == 0 {
		goto T
	}
	a7 = Fn12703(m, k, 9273727)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	af = a7
U:
	ag = 1
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a9 = Fn12703(m, af, E)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ah = Fn12703(m, a9, 9273729)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if E == 0 {
		l = ah
		u = ag
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[bc].(func(*base.Module, int32))(m, E)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	l = ah
	u = ag
g:
	ai = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ai != 0 {
		k = l
		s = ai
		ae = u
		goto R
	}
	if u != 0 {
		o = l
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)+64))
	if aj == 0 {
		o = l
		goto h
	}
	F = aj
	G = l
V:
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if be != 1 {
		q = F
		C = G
		goto I
	}
	o = G
h:
	H = 0
	Fn12997(m, l0, 2, l1, l2, H, B, l3, o, H, H)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[bg].(func(*base.Module, int32))(m, o)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
J:
	D = 1
	ab = *(*int32)(unsafe.Add(a, uint32(r)+88))
	switch ab - D {
	case 0:
		i = D
		goto d
	case 1:
		goto W
	default:
	}
	if ab == 46 {
		i = D
		goto d
	}
	i = 3
	goto d
W:
	i = 2
	goto d
K:
	i = 3
	goto d
L:
	i = 0
	goto d
M:
	i = -1
	goto d
N:
	i = 1
	goto d
O:
	ac = 2
	goto P
Q:
	F = r
	G = C
	goto V
S:
	Fn12994(m, l0, 8486734, 8657841)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if k != 0 {
		goto X
	}
Y:
	t = 0
	Fn12997(m, l0, 2, l1, l2, t, B, l3, t, t, t)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
X:
	a2 = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[a2].(func(*base.Module, int32))(m, k)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto Y
T:
	a5 = Fn12689(m, 9273729)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	af = a5
	goto U
E:
	ar = Fn12703(m, h, 9343250)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	v = 0
	Fn12997(m, l0, 2, l1, l2, v, ar, l3, v, v, v)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, b9, ca, cb, R, aj, S, ak, cc, cd, ce, B, al, am, cf, T int32
	var an, cg, ao, ch, ap, ci, cj, aq, I, ar, as, U, ck, at, cl, j int32
	var b, au, av, aw, cm, cn, ax, co, cp, ay, az, cq, cr, cs, ct, aA int32
	var aB, aC, f, cu, cv, cw, cx, cy, cz, aD, cA, cB, cC, aE, cD, aF int32
	var V, cE, aG, cF, k, c, aH, aI, aJ, cG, cH, aK, cI, cJ, aL, aM int32
	var cK, cL, cM, cN, aN, aO, aP, g, cO, cP, cQ, cR, cS, cT, aQ, cU int32
	var cV, cW, J, aR, C, cX, K, cY, aS, cZ, c0, c1, c2, c3, c4, aT int32
	var aU, L, c5, c6, aV, W, c7, aW, X, c8, aX, aY, aZ, N, a0, a1 int32
	var o, a2, c9, da, db, dc, O, p, a3, u, v, P, a4, dd, de, df int32
	var dg, dh, di, D, q, a5, a6, dj, r, dk, a7, a8, dl, dm, a9, ba int32
	var dn, do, bb, bc, dp, dq, bd, be, dr, ds, bf, bg, dt, du, bh, bi int32
	var dv, dw, bj, bk, dx, dy, s, bl, E, dz, dA, t, x, y, bm, bn int32
	var Q, z, dB, dC, dD, bo, A, dE, Y, F, bp, G, dF, dG, bq, dH int32
	var Z, br, dI, dJ, bs, dK, bt, dL, bu, dM, dN, aa, bv, dO, bw, bx int32
	var dP, ab, dQ, ac, dR, by, dS, dT, dU, ad, w, dV, dW, bz, dX, dY int32
	var dZ, d0, d1, d2, bA, bB, d3, bC, ae, bD, bE, af, d4, bF, d5, l int32
	var d, bG, bH, bI, d6, d7, bJ, d8, d9, bK, bL, ea, eb, ec, ed, bM int32
	var bN, bO, h, ee, ef, eg, eh, ei, ej, bP, ek, el, em, en, eo, ep int32
	var H, bQ, bR, eq, bS, bT, er, bU, es, bV, et, eu, ev, ew, bW, ag int32
	var ex, bX, ey, ez, n, e, bY, bZ, b0, eA, eB, b1, eC, eD, b2, b3 int32
	var eE, eF, eG, eH, b4, b5, b6, i, eI, eJ, eK, eL, eM, eN, b7, eO int32
	var eP, b8, eQ, eR, eS, ah, eT, eU int32
	ai = l0 + 148
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if 262 <= uint32(b9) {
		goto o
	}
	Fn13347(m, l0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto g
	}
	if 262 <= uint32(R) {
		goto g
	}
	return 0
p:
	return 0
e:
	if uint32(F) < 3 {
		goto h
	}
	if uint32(F) < uint32(Y) {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = bp + G
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Z = bq + (dH ^ -1)
	*(*uint8)(unsafe.Add(a, uint32(bp+dG))) = uint8(Z)
	br = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = br + G
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	dJ = int32(uint32(Z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(br+dI))) = uint8(dJ)
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = bs + G
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	bt = F - 3
	*(*uint8)(unsafe.Add(a, uint32(bs+dK))) = uint8(bt)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bt&255)+uint32(_consts[66]))))
	bu = l0 + 1176 + dL<<2
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	dN = dM + G
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(dN)
	aa = (Z - G) & 65535
	if uint32(aa) < 256 {
		goto q
	}
	bv = int32(uint32(aa)>>7) + 23309264
r:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	bw = 2
	bx = l0 + 2440 + dO<<(uint(bw)%32)
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	ab = 1
	dQ = dP + ab
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(dQ)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ac - bw
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = dR - ac + ab
	by = 3
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	ad = ac - by
	w = dS + ab
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = w
	if uint32(w) <= uint32(dF+bq-by) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ad
	bC = 1
	ae = w + bC
	bD = ad - bC
	if bD != -1 {
		ad = bD
		w = ae
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	if dT != dU {
		goto d
	}
	bE = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bE <= af {
		goto v
	}
	bF = bE
w:
	Fn13366(m, l0, bF, ae-af, 0)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d5
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	if bG == 16 {
		goto x
	}
	if bG < 8 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bL + 1
	ea = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(bL+ea))) = uint8(eb)
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = uint16(ec)
	ed = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	bM = ed - 8
z:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = bM
y:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if uint32(bN) < uint32(bO) {
		goto A
	}
	h = bO
B:
	if h == 0 {
		goto i
	}
	if h != 0 {
		goto C
	}
D:
	eg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = eg + h
	eh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eh + h
	ei = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ei + h
	ej = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ej - h
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bP - h
	if h != bP {
		goto i
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ek
i:
	el = *(*int32)(unsafe.Add(a, uint32(l0)))
	em = *(*int32)(unsafe.Add(a, uint32(el)+16))
	if em != 0 {
		goto d
	}
	return 0
j:
	C = 2
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aS = 1
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1+K+C))))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aT = c0 & int32(int64(c2)^int64(c3<<(uint(c4)%32)))
	aU = cZ + aT<<(uint(aS)%32)
	L = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	*(*uint16)(unsafe.Add(a, uint32(cX+K&cY<<(uint(aS)%32)))) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aT
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(K)
	if L == 0 {
		Y = C
		F = J
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(c5) <= uint32(J) {
		A = C
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(c6-262) < uint32(K-L) {
		A = C
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(W) < uint32(c7) {
		goto E
	}
	aW = int32(uint32(aV) >> 2)
F:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aX = X - c8 + 262
	if uint32(aX) <= uint32(X) {
		goto G
	}
	aY = 0
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(aZ) < uint32(N) {
		goto I
	}
	a0 = N
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = a1 + X
	a2 = W + o
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a2-1))))
	db = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	O = L
	p = W
	a3 = aW
	u = c9
	v = da
K:
	P = O + a1
	a4 = P + p
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if dd != u {
		t = p
		x = u
		y = v
		goto c
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a4-1))))
	if de != v {
		t = p
		x = u
		y = v
		goto c
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if df != dg {
		t = p
		x = u
		y = v
		goto c
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if dh != di {
		t = p
		x = u
		y = v
		goto c
	}
	D = 0
L:
	q = o + D
	a5 = 3
	a6 = q + a5
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	r = D + P
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(r+a5))))
	if dj != dk {
		s = a6
		goto a
	}
	a7 = 4
	a8 = q + a7
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(r+a7))))
	if dl != dm {
		s = a8
		goto a
	}
	a9 = 5
	ba = q + a9
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(r+a9))))
	if dn != do {
		s = ba
		goto a
	}
	bb = 6
	bc = q + bb
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(r+bb))))
	if dp != dq {
		s = bc
		goto a
	}
	bd = 7
	be = q + bd
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(r+bd))))
	if dr != ds {
		s = be
		goto a
	}
	bf = 8
	bg = q + bf
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(r+bf))))
	if dt != du {
		s = bg
		goto a
	}
	bh = 9
	bi = q + bh
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(r+bh))))
	if dv != dw {
		s = bi
		goto a
	}
	bj = D + 8
	bk = 10
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(q+bk))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(r+bk))))
	if dx == dy {
		goto M
	}
N:
	s = bj + o + 2
a:
	bl = s - (o + 258)
	E = bl + 258
	if E <= p {
		t = p
		x = u
		y = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = O
	if a0 <= E {
		goto O
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(E+o))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bl+o+257))))
	t = E
	x = dz
	y = dA
c:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(dc+O&db<<1))))
	if uint32(bm) <= uint32(aY) {
		Q = t
		goto k
	}
	bn = a3 - 1
	if bn != 0 {
		O = bm
		p = t
		a3 = bn
		u = x
		v = y
		goto K
	}
	Q = t
k:
	if uint32(Q) < uint32(N) {
		goto P
	}
	z = N
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = z
	if 5 < uint32(z) {
		A = z
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if dB != 1 {
		goto R
	}
S:
	bo = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = bo
	A = bo
b:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Y = A
	F = dE
	goto e
o:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	J = cb
	aR = ca
	goto j
g:
	if R != 0 {
		goto T
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if cc != 0 {
		goto U
	}
V:
	aq = 2
	I = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(aq) <= uint32(I) {
		goto W
	}
	ar = I
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71]))) = ar
	if l1 == 4 {
		goto Y
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if cD == 0 {
		goto l
	}
	aF = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aF <= V {
		goto Z
	}
	aG = aF
aa:
	Fn13366(m, l0, aG, I-V, 0)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cF
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(k)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if aH == 16 {
		goto ab
	}
	if aH < 8 {
		goto ac
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM + 1
	cK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(aM+cK))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = uint16(cM)
	cN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	aN = cN - 8
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = aN
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(aO) < uint32(aP) {
		goto ae
	}
	g = aP
af:
	if g == 0 {
		goto m
	}
	if g != 0 {
		goto ag
	}
ah:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = cQ + g
	cR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cR + g
	cS = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cS + g
	cT = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cT - g
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aQ - g
	if g != aQ {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cU
m:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	if cW != 0 {
		goto l
	}
	return 0
T:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if 2 < uint32(R) {
		J = S
		aR = aj
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = S
	ak = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ak
	Y = ak
	F = S
	goto e
U:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	B = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(cd+ce-B))))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = am + B
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(am+cf))) = uint8(T)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = an + B
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(an+cg))) = uint8(T)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = ao + B
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(ao+ch))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = T
	ap = ai + al<<2
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	cj = ci + B
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(cj)
	goto V
W:
	ar = aq
	goto X
Y:
	as = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if as <= U {
		goto ai
	}
	at = as
aj:
	Fn13366(m, l0, at, I-U, 1)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cl
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(j)+28))
	au = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	if au == 16 {
		goto ak
	}
	if au < 8 {
		goto al
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az + 1
	cq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(az+cq))) = uint8(cr)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = uint16(cs)
	ct = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68])))
	aA = ct - 8
am:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = aA
al:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(aB) < uint32(aC) {
		goto an
	}
	f = aC
ao:
	if f == 0 {
		goto n
	}
	if f != 0 {
		goto ap
	}
aq:
	cw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cw + f
	cx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx + f
	cy = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cy + f
	cz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cz - f
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD - f
	if f != aD {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA
n:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+16))
	if cC != 0 {
		goto ar
	}
	aE = 2
as:
	return aE
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	at = ck + U
	goto aj
ak:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av + aw
	cm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(av+cm))) = uint8(cn)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax + aw
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(ax+co))) = uint8(cp)
	ay = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = uint16(ay)
	aA = ay
	goto am
an:
	f = aB
	goto ao
ap:
	cu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, cu, cv, f)
	goto aq
ar:
	aE = 3
	goto as
l:
	return 1
Z:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aG = cE + V
	goto aa
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aI + aJ
	cG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(aI+cG))) = uint8(cH)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aK + aJ
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(aK+cI))) = uint8(cJ)
	aL = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = uint16(aL)
	aN = aL
	goto ad
ae:
	g = aO
	goto af
ag:
	cO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, cO, cP, g)
	goto ah
E:
	aW = aV
	goto F
G:
	aY = aX
	goto H
I:
	a0 = aZ
	goto J
M:
	if uint32(D+2) < 250 {
		D = bj
		goto L
	}
	goto N
O:
	Q = E
	goto k
P:
	z = Q
	goto Q
R:
	if z != 3 {
		A = z
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(dC-dD) < 4097 {
		A = 3
		goto b
	}
	goto S
h:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if en != 0 {
		goto at
	}
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ah
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eT + ah
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eU - ah
	goto d
q:
	bv = 23309008 + aa
	goto r
t:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bz = 1
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+w+2))))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bA = dY & int32(int64(d0)^int64(d1<<(uint(d2)%32)))
	bB = dX + bA<<(uint(bz)%32)
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	*(*uint16)(unsafe.Add(a, uint32(dV+dW&w<<(uint(bz)%32)))) = uint16(d3)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = bA
	*(*uint16)(unsafe.Add(a, uint32(bB))) = uint16(w)
	goto u
v:
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bF = d4 + af
	goto w
x:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bH + bI
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(bH+d6))) = uint8(d7)
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bJ + bI
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(bJ+d8))) = uint8(d9)
	bK = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = uint16(bK)
	bM = bK
	goto z
A:
	h = bN
	goto B
C:
	ee = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, ee, ef, h)
	goto D
at:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	H = 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(eo+ep-H))))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = bR + H
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(bR+eq))) = uint8(bS)
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = bT + H
	er = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(bT+er))) = uint8(bS)
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = bU + H
	es = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(bU+es))) = uint8(bQ)
	bV = ai + bQ<<2
	et = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	eu = et + H
	*(*uint16)(unsafe.Add(a, uint32(bV))) = uint16(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[67])))
	if ev != ew {
		goto f
	}
	bW = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bW <= ag {
		goto au
	}
	bX = bW
av:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn13366(m, l0, bX, ey-ag, 0)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ez
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(n)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	if bY == 16 {
		goto aw
	}
	if bY < 8 {
		goto ax
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b3 + 1
	eE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(b3+eE))) = uint8(eF)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[70]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = uint16(eG)
	eH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	b4 = eH - 8
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = b4
ax:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if uint32(b5) < uint32(b6) {
		goto az
	}
	i = b6
aA:
	if i == 0 {
		goto f
	}
	if i != 0 {
		goto aB
	}
aC:
	eK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = eK + i
	eL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eL + i
	eM = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = eM + i
	eN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = eN - i
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b7 - i
	if i != b7 {
		goto f
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eO
f:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eP + b8
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eQ - b8
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	if eS != 0 {
		goto d
	}
	goto p
au:
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bX = ex + ag
	goto av
aw:
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bZ + b0
	eA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(bZ+eA))) = uint8(eB)
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b1 + b0
	eC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[70]))))
	*(*uint8)(unsafe.Add(a, uint32(b1+eC))) = uint8(eD)
	b2 = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = uint16(b2)
	b4 = b2
	goto ay
az:
	i = b5
	goto aA
aB:
	eI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	base.MemoryCopy(m, eI, eJ, i)
	goto aC
}
func Fn13362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aw, q, b, ax, r, ay, z, b5, n, az, b6, b7, b8, aA, b9, ca int32
	var aB, cb, aC, cc, cd, ce, aD, cf, cg, Q, aE, R, aF, ch, S, aG int32
	var ci, cj, aH, aI, aJ, ck, g, h, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, T, U, aK, aL, aM, V, f, d, i, W int32
	var X, Y, cz, aN, A, aO, u, Z, aP, k, aQ, e, B, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, C, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, cA, D, E, bw, aa, bx, by, cB, bz int32
	var F, bA, bB, cC, cD, ab, ac, bC, ad, bD, bE, cE, j, s, G, H int32
	var I, J, bF, bG, cF, ae, bH, bI, bJ, v, bK, K, af, bL, ag, w int32
	var o, L, bM, N, bN, cG, cH, ah, ai, aj, ak, al, x, bO, bP, bQ int32
	var t, am, bR, cI, bS, p, O, bT, cJ, cK, l, an, y, bU, bV, ao int32
	var bW, ap, cL, bX, bY, bZ, aq, b0, ar, b1, as, b2, at, au, b3, cM int32
	var av, cN, cO, cP, b4, c int32
	var P int64
	aw = 0
	q = m.G0
	b = q + -64
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	if l2 != 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = ck
i:
	h = 0
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	if cl != 0 {
		goto j
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	if cm != 0 {
		goto k
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	if cn != 0 {
		goto l
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	if co != 0 {
		goto m
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	if cp != 0 {
		goto n
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	if cq != 0 {
		goto o
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if cr != 0 {
		goto p
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	if cs != 0 {
		goto q
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	if ct != 0 {
		goto r
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	if cu != 0 {
		goto s
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	if cv != 0 {
		goto t
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	if cw != 0 {
		goto u
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	if cx != 0 {
		goto v
	}
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if cy != 0 {
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = U + aK
	aL = 320
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(aL)
	aM = 0
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(aM)
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = V + aK
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(aM)
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(aL)
	b4 = 1
x:
	*(*int32)(unsafe.Add(a, uint32(l4))) = b4
	c = 0
a:
	return c
e:
	e = -1
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if 2 < uint32(B) {
		c = e
		goto a
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	aS = (4-B<<1)&65534 - aR
	if aS < 0 {
		c = e
		goto a
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	aU = aS<<1 - aT
	if aU < 0 {
		c = e
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	aW = aU<<1 - aV
	if aW < 0 {
		c = e
		goto a
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	aY = aW<<1 - aX
	if aY < 0 {
		c = e
		goto a
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	a0 = aY<<1 - aZ
	if a0 < 0 {
		c = e
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	a2 = a0<<1 - a1
	if a2 < 0 {
		c = e
		goto a
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	a4 = a2<<1 - a3
	if a4 < 0 {
		c = e
		goto a
	}
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	a6 = a4<<1 - a5
	if a6 < 0 {
		c = e
		goto a
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	a8 = a6<<1 - a7
	if a8 < 0 {
		c = e
		goto a
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	ba = a8<<1 - a9
	if ba < 0 {
		c = e
		goto a
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	bc = ba<<1 - bb
	if bc < 0 {
		c = e
		goto a
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	be = bc<<1 - bd
	if be < 0 {
		c = e
		goto a
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	bg = be<<1 - bf
	if bg < 0 {
		c = e
		goto a
	}
	bh = bg << 1
	if uint32(bh) < uint32(Z) {
		c = e
		goto a
	}
	bi = 0
	if base.B2i32(l0 == bi)|aQ != 0 {
		goto y
	}
	bj = bi
z:
	if bj != 0 {
		c = e
		goto a
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(C)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(B)
	bk = B + aR
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bk)
	bl = bk + aT
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bl)
	bm = bl + aV
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(bm)
	bn = bm + aX
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(bn)
	bo = bn + aZ
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bo)
	bp = bo + a1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bp)
	bq = bp + a3
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(bq)
	br = bq + a5
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(br)
	bs = br + a7
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(bs)
	bt = bs + a9
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bt)
	bu = bt + bb
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(bu)
	bv = bu + bd
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(bv)
	cA = bv + bf
	*(*uint16)(unsafe.Add(a, uint32(b)+30)) = uint16(cA)
	if l2 == C {
		goto c
	}
	if l2 != 1 {
		goto A
	}
	ac = C
B:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ac<<1))))
	if bC == 0 {
		goto c
	}
	ad = 1
	bD = b + bC<<(uint(ad)%32)
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	cE = bE + ad
	*(*uint16)(unsafe.Add(a, uint32(bD))) = uint16(cE)
	*(*uint16)(unsafe.Add(a, uint32(l5+bE<<(uint(ad)%32)))) = uint16(ac)
c:
	j = 0
	switch l0 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		s = j
		G = j
		H = j
		I = j
		J = j
	}
d:
	bF = 1
	bG = bF << (uint(k) % 32)
	cF = *(*int32)(unsafe.Add(a, uint32(l3)))
	ae = 0
	bH = ae
	bI = aP
	bJ = k
	v = ae
	bK = ae
	K = cF
	af = bG
	bL = -1
F:
	ag = int32(1) << (uint(bJ) % 32)
	w = bH
	o = bI
	L = bK
f:
	bM = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l5+L<<(uint(bM)%32)))))
	if uint32(N+bM) < uint32(s) {
		ah = N
		ai = 0
		goto g
	}
	if uint32(N) < uint32(s) {
		goto G
	}
	bN = (N - s) << 1
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(G+bN))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bN+H))))
	ah = cG
	ai = cH
g:
	aj = 2
	ak = o - v
	al = int32(-1) << (uint(ak) % 32)
	x = K + (int32(uint32(w)>>(uint(v)%32))<<(uint(aj)%32) + int32(int64(ag)+int64(al))<<(uint(aj)%32))
	bO = ag
H:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(ai)
	*(*uint16)(unsafe.Add(a, uint32(x+2))) = uint16(ah)
	*(*uint8)(unsafe.Add(a, uint32(x+1))) = uint8(ak)
	bP = int32(int64(al) + int64(bO))
	if bP != 0 {
		x = x + al<<(uint(aj)%32)
		bO = bP
		goto H
	}
	bQ = 1
	t = bQ << (uint(o-bQ) % 32)
I:
	if t&w != 0 {
		t = int32(uint32(t) >> 1)
		goto I
	}
	am = 1
	bR = q + -32 + o<<(uint(am)%32)
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	bS = cI - am
	*(*uint16)(unsafe.Add(a, uint32(bR))) = uint16(bS)
	if t != 0 {
		goto J
	}
	p = 0
K:
	O = L + 1
	if bS&65535 == 0 {
		goto L
	}
	l = o
M:
	if uint32(l) <= uint32(k) {
		w = p
		o = l
		L = O
		goto f
	}
	an = p & (bG - bF)
	if an == bL {
		w = p
		o = l
		L = O
		goto f
	}
	if v != 0 {
		goto N
	}
	y = k
O:
	bU = l - y
	bV = int32(1) << (uint(bU) % 32)
	if uint32(l) < uint32(u) {
		goto P
	}
	b0 = bV
	ar = bU
Q:
	b1 = 1
	as = b0 + af
	if I&base.B2i32(852 < uint32(as)) != 0 {
		c = b1
		goto a
	}
	if J&base.B2i32(592 < uint32(as)) != 0 {
		c = b1
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	at = 2
	au = b2 + an<<(uint(at)%32)
	*(*uint8)(unsafe.Add(a, uint32(au)+1)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(ar)
	b3 = K + ag<<(uint(at)%32)
	cM = int32(uint32(b3-b2) >> (uint(at) % 32))
	*(*uint16)(unsafe.Add(a, uint32(au)+2)) = uint16(cM)
	bH = p
	bI = l
	bJ = ar
	v = y
	bK = O
	K = b3
	af = as
	bL = an
	goto F
b:
	if uint32(f) < uint32(d) {
		goto R
	}
	W = d
S:
	X = q + -32 | 2
	Y = 1
T:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if cz != 0 {
		A = Y
		goto U
	}
	aN = Y + 1
	if d != aN {
		X = X + 2
		Y = aN
		goto T
	}
	A = d
U:
	if uint32(A) < uint32(W) {
		goto V
	}
	aO = A
W:
	u = d
	Z = i
	aP = A
	k = aO
	aQ = 1
	goto e
h:
	ax = l2 & 3
	if 4 <= uint32(l2) {
		goto X
	}
	aE = aw
Y:
	R = l1 + aE<<1
	aF = ax
Z:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	S = 1
	aG = q + -32 + ch<<(uint(S)%32)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	cj = ci + S
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(cj)
	aH = aF - S
	if aH != 0 {
		R = R + 2
		aF = aH
		goto Z
	}
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(l4)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+62)))
	if aJ == 0 {
		g = aI
		goto i
	}
	f = aI
	d = 15
	i = aJ
	goto b
X:
	r = l1
	ay = aw
ab:
	z = q + -32
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	n = 1
	az = z + b5<<(uint(n)%32)
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	b7 = b6 + n
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(b7)
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(r+2))))
	aA = z + b8<<(uint(n)%32)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	ca = b9 + n
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(ca)
	aB = 4
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(r+aB))))
	aC = z + cb<<(uint(n)%32)
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	cd = cc + n
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(cd)
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(r+6))))
	aD = z + ce<<(uint(n)%32)
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	cg = cf + n
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(cg)
	Q = ay + aB
	if l2&-4 != Q {
		r = r + 8
		ay = Q
		goto ab
	}
	if ax == 0 {
		goto aa
	}
	aE = Q
	goto Y
j:
	f = g
	d = 14
	i = h
	goto b
k:
	f = g
	d = 13
	i = h
	goto b
l:
	f = g
	d = 12
	i = h
	goto b
m:
	f = g
	d = 11
	i = h
	goto b
n:
	f = g
	d = 10
	i = h
	goto b
o:
	f = g
	d = 9
	i = h
	goto b
p:
	f = g
	d = 8
	i = h
	goto b
q:
	f = g
	d = 7
	i = h
	goto b
r:
	f = g
	d = 6
	i = h
	goto b
s:
	f = g
	d = 5
	i = h
	goto b
t:
	f = g
	d = 4
	i = h
	goto b
u:
	f = g
	d = 3
	i = h
	goto b
v:
	f = g
	d = 2
	i = h
	goto b
w:
	T = 1
	u = T
	Z = h
	aP = T
	k = T
	aQ = 0
	goto e
R:
	W = f
	goto S
V:
	aO = W
	goto W
y:
	bj = base.B2i32(bh != Z)
	goto z
A:
	D = l1
	E = C
ac:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if bw != 0 {
		goto ad
	}
ae:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(D+2))))
	if bz != 0 {
		goto af
	}
ag:
	ab = E + 2
	if l2&-2 != ab {
		D = D + 4
		E = ab
		goto ac
	}
	if l2&1 == 0 {
		goto c
	}
	ac = ab
	goto B
ad:
	aa = 1
	bx = b + bw<<(uint(aa)%32)
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	cB = by + aa
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(cB)
	*(*uint16)(unsafe.Add(a, uint32(l5+by<<(uint(aa)%32)))) = uint16(E)
	goto ae
af:
	F = 1
	bA = b + bz<<(uint(F)%32)
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	cC = bB + F
	*(*uint16)(unsafe.Add(a, uint32(bA))) = uint16(cC)
	cD = E + F
	*(*uint16)(unsafe.Add(a, uint32(l5+bB<<(uint(F)%32)))) = uint16(cD)
	goto ag
E:
	if 9 < uint32(k) {
		c = 1
		goto a
	}
	s = j
	G = 23306704
	H = 23306768
	I = j
	J = 1
	goto d
D:
	if 9 < uint32(k) {
		c = 1
		goto a
	}
	s = 257
	G = 23306576
	H = 23306640
	I = 1
	J = j
	goto d
C:
	s = 20
	G = j
	H = j
	I = j
	J = j
	goto d
ah:
	if p != 0 {
		goto ai
	}
aj:
	cP = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cP + af<<2
	b4 = k
	goto x
G:
	ah = 0
	ai = 96
	goto g
J:
	p = (t-am)&w + t
	goto K
L:
	if u == o {
		goto ah
	}
	bT = 1
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(l5+O<<(uint(bT)%32)))))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(l1+cJ<<(uint(bT)%32)))))
	l = cK
	goto M
N:
	y = v
	goto O
P:
	ao = l
	bW = bV
	ap = q + -32 + l<<1
ak:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	bX = bW - cL
	if 0 < bX {
		goto al
	}
	aq = ao - y
am:
	b0 = int32(1) << (uint(aq) % 32)
	ar = aq
	goto Q
al:
	bY = 1
	bZ = ao + bY
	if uint32(bZ) < uint32(u) {
		ao = bZ
		bW = bX << (uint(bY) % 32)
		ap = ap + 2
		goto ak
	}
	aq = u - y
	goto am
ai:
	av = K + p<<2
	cN = 0
	*(*uint16)(unsafe.Add(a, uint32(av)+2)) = uint16(cN)
	*(*uint8)(unsafe.Add(a, uint32(av)+1)) = uint8(ak)
	cO = 64
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(cO)
	goto aj
}
func Fn13534(m *base.Module, l0 int32) int32 {
	a := m.M
	var av, aw, f, b, ax, q, r, ay, az, aA, aB, s, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, t, aO, aP, u, aQ, aR, aS, aT int32
	var v, aU, aV, n, aW, aX, aY, aZ, w, a0, a1, a2, a3, a4, x, y int32
	var a5, z, a6, a7, A, B, C, D, E, a8, a9, F, G, H, I, J int32
	var ba, bb, K, L, N, O, P, bc, bd, be, bf, o, bg, p, bh, bi int32
	var bj, bk, bl, bm, bn, bo, Q, bp, R, bq, br, S, bs, T, bt, bu int32
	var U, bv, g, bw, bx, V, W, by, i, X, bz, bA, Y, Z, bB, bC int32
	var aa, bD, bE, bF, bG, bH, bI, h, ab, ac, j, k, e, bJ, bK, ad int32
	var ae, bL, af, ag, bM, bN, ah, ai, bO, aj, bP, ak, bQ, bR, bS, bT int32
	var al, bU, bV, am, bW, bX, bY, an, bZ, b0, b1, ao, b2, b3, b4, ap int32
	var b5, d, b6, b7, aq, b8, c, ar, as, at, b9, ca, cb, cc, cd, ce int32
	var cf, cg, au, ch int32
	var ci, cj, ck, cl, cm, cn, co, cp, cq, cr, l, cs, ct, cu, cv, cw int64
	var cx, cy int64
	_ = aY
	av = m.G0
	m.G0 = av - 32
	aw = m.G0
	if aw < 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn15906(m, 4176, 8988676, 730)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = q + 1
	if 0 < q {
		goto j
	}
k:
	Fn15908(m, b, 8988676, 738)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = 0
c:
	Fn15026(m)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn15027(m, 8988676, 965, 8458908)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aq = 0
	Fn15028(m, 20, 524308, aq, aq)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	c = d
b:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar - as
	if as < ar {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if at != 0 {
		goto l
	}
f:
	Fn15879(m, 0, c, c+24)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn13530(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn16110(m, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15908(m, c, 8988676, 1489)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
e:
	au = 0
m:
	ch = m.G0
	m.G0 = ch + 32
	return au
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b+2708))) = b
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ci
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aG == aI {
		goto o
	}
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+2016)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+2028)) = aK
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+612))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ck
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*int32)(unsafe.Add(a, uint32(b)+2620)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = Fn16510(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = t
	if t != 0 {
		goto q
	}
	Fn15026(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15027(m, 8988676, 959, 8458908)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ao = 0
	Fn15028(m, 20, 524303, ao, ao)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	c = b
	goto b
j:
	r = Fn16108(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if r != 0 {
		goto r
	}
	s = 0
s:
	Fn16110(m, s)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn13530(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto k
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	az = Fn15876(m, 0, b, b+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = aB
	goto s
o:
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+2020)) = cj
	goto p
t:
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = 0
	c = b
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = 0
	c = b
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = 0
	c = b
	goto b
w:
	Fn15026(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn15027(m, 8988676, 962, 8458908)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ap = 0
	Fn15028(m, 20, 524301, ap, ap)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	c = b
	goto b
q:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	u = Fn13466(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1784)) = u
	if u == 0 {
		d = b
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+2744)) = aR
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+228))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cl
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+1952)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	*(*int32)(unsafe.Add(a, uint32(b)+2704)) = aT
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+620))
	*(*int64)(unsafe.Add(a, uint32(b)+2780)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+628))
	*(*int64)(unsafe.Add(a, uint32(b)+2788)) = cn
	v = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+1860)) = v
	if 32 < uint32(v) {
		c = b
		goto b
	}
	co = *(*int64)(unsafe.Add(a, uint32(l0)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l0)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l0)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l0)+244))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cr
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+1956)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = aV
	n = Fn17007(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = n
	if n == 0 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	aY = Fn17010(m, n, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = w
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2084)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2108)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2116)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2124)) = l
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+384)))
	*(*uint8)(unsafe.Add(a, uint32(b)+2252)) = uint8(a1)
	cs = *(*int64)(unsafe.Add(a, uint32(l0)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cs
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	*(*int32)(unsafe.Add(a, uint32(b)+2048)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+2740)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(b)+2096)) = a4
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = x + 1
	if x <= w {
		c = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2596)) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if y != 0 {
		goto x
	}
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if A != 0 {
		goto z
	}
A:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if F != 0 {
		goto B
	}
C:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if K != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+2216)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	if be != 0 {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1988)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2612)) = -1
	ct = *(*int64)(unsafe.Add(a, uint32(l0)+124))
	*(*int64)(unsafe.Add(a, uint32(b)+4084)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l0)+652))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[73]))) = cu
	bi = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		d = b
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = base.B2i32(bl != 9032)
	bm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		d = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = 0
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+500))
	*(*int64)(unsafe.Add(a, uint32(b)+1972)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l0)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+1980)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l0)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[74]))) = cx
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+1016))
	if Q != 0 {
		goto H
	}
I:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+1024))
	if S != 0 {
		goto J
	}
K:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	g = 0
	if b == g {
		h = g
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if bw != 0 {
		h = g
		goto d
	}
	if U != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+2584)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+2580)) = U
	h = 1
d:
	ab = h
N:
	if ab == 0 {
		d = b
		goto c
	}
	ac = 0
	j = b + 2284
	base.MemoryFill(m, j, ac, int32(288))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if k != 0 {
		goto O
	}
	ai = ac
P:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+2304)) = bO
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	if aj != 0 {
		goto Q
	}
	al = ai
R:
	*(*int32)(unsafe.Add(a, uint32(b)+2412)) = -1
	bU = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+2408)) = uint16(bU)
	if al != 0 {
		goto S
	}
T:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if bV&32 != 0 {
		goto U
	}
V:
	an = 1
W:
	if an == 0 {
		d = b
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bZ + 9
	au = b
	goto m
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	z = Fn15922(m, y, a5, 8988676, 827)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2144)) = z
	if z != 0 {
		a7 = *(*int32)(unsafe.Add(a, uint32(l0)+388))
		*(*int32)(unsafe.Add(a, uint32(b)+2140)) = a7
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2140)) = 0
	c = b
	goto b
z:
	B = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if uint32(C) <= uint32(B) {
		goto X
	}
	D = C
Y:
	E = Fn15922(m, A, D<<1, 8988676, 842)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2160)) = E
	if E == 0 {
		goto v
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+2156)) = a9
	goto A
X:
	D = B
	goto Y
B:
	G = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if uint32(H) <= uint32(G) {
		goto Z
	}
	I = H
aa:
	J = Fn15922(m, F, I<<1, 8988676, 857)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = J
	if J == 0 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	*(*int32)(unsafe.Add(a, uint32(b)+2172)) = bb
	goto C
Z:
	I = G
	goto aa
D:
	L = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if uint32(N) <= uint32(L) {
		goto ab
	}
	O = N
ac:
	P = Fn15922(m, K, O<<2, 8988676, 872)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2184)) = P
	if P == 0 {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = bd
	goto E
ab:
	O = L
	goto ac
F:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	o = Fn15905(m, bf, 8988676, 885)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2208)) = o
	if o == 0 {
		goto ad
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	if p != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+2212)) = p
	goto G
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+2212)) = 0
	c = b
	goto b
ae:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	base.MemoryCopy(m, o, bh, p)
	goto af
H:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+1020))
	R = Fn15922(m, Q, bp, 8988676, 932)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[75]))) = R
	if R == 0 {
		d = b
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+1020))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = br
	goto I
J:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	T = Fn15922(m, S, bs, 8988676, 939)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = T
	if T == 0 {
		d = b
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = bu
	goto K
L:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bx)+216))
	W = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if W != 0 {
		goto ag
	}
ah:
	Z = 0
ai:
	if Z != 0 {
		goto aj
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	if bE != 0 {
		h = g
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	bH = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, 65, 1, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		h = g
		goto d
	}
	goto M
ag:
	by = *(*int32)(unsafe.Add(a, uint32(V)+68))
	i = by
	X = W
ak:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if bz != 18 {
		goto al
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bA&-3 == 0 {
		Z = 1
		goto ai
	}
al:
	Y = X - 1
	if Y != 0 {
		i = i + 36
		X = Y
		goto ak
	}
	goto ah
aj:
	Fn15026(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn15027(m, 8988676, 6816, 8725174)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aa = 0
	Fn15028(m, 20, 206, aa, aa)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ab = 0
	goto N
g:
	Fn13517(m, am)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	Fn15908(m, bX, 8982989, 227)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 0
	an = 0
	goto W
O:
	e = Fn15906(m, 12, 8982989, 135)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if e != 0 {
		goto am
	}
an:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	am = ah
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	ai = e
	goto P
am:
	bK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bK
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ad != 0 {
		goto ao
	}
ap:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if af == 0 {
		goto h
	}
	ag = Fn16509(m, af, 9078, 9076)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto h
	}
aq:
	Fn13517(m, e)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto an
ao:
	ae = Fn15919(m, ad, 8982989, 140)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	if ae == 0 {
		goto aq
	}
	goto ap
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	ak = Fn15922(m, aj, bP, 8982989, 211)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2296)) = ak
	if ak != 0 {
		bS = *(*int32)(unsafe.Add(a, uint32(l0)+492))
		*(*int32)(unsafe.Add(a, uint32(b)+2300)) = bS
		bT = *(*int32)(unsafe.Add(a, uint32(b)+2284))
		al = bT
		goto R
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	am = bR
	goto g
S:
	*(*int32)(unsafe.Add(a, uint32(b)+2400)) = 1
	goto T
U:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cy | 137438953472
	goto V
l:
	b9 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	m.T0[b9].(func(*base.Module, int32))(m, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn14187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, a1, d, q, z, a2, a3, a4, e, T, a5, a6, a7, a8, U, a9 int32
	var ba, V, bb, bc, bd, W, be, bf, X, bg, Y, bh, bi, Z, bj, bk int32
	var A, bl, bm, aa, bn, bo, bp, bq, br, bs, bt, bu, bv, ab, ac, ad int32
	var ae, r, B, af, ag, C, bw, bx, l, by, ah, bz, bA, bB, bC, ai int32
	var bD, h, bE, bF, bG, bH, s, bI, bJ, bK, D, aj, bL, E, bM, ak int32
	var bN, bO, F, bP, al, am, an, bQ, k, f, ao, ap, aq, ar, as, G int32
	var at, au, av, aw, ax, t, ay, H, n, az, aA, o, bR, bS, aB, aC int32
	var j, aD, I, bT, aE, aF, aG, J, K, bU, L, aH, aI, p, u, v int32
	var w, bV, aJ, bW, bX, aK, bY, aL, g, bZ, aM, N, aN, aO, i, aP int32
	var b0, aQ, O, P, aR, Q, aS, aT, x, y, aU, aV, b1, b2, aW, aX int32
	var R, b3, S, b4, b5, b6, b7, b8, aY, b9, ca, aZ, a0, cb, cc, b int32
	_, _, _ = br, bH, b7
	c = 0
	a1 = m.G0
	d = a1 - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if z == c {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a2 != 0 {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
e:
	if q != 0 {
		goto l
	}
	e = c
m:
	switch z {
	case 0:
		goto n
	case 1:
		ae = c
		r = z
		goto f
	case 2:
		goto o
	default:
		b = c
		goto a
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	}
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(q+a3&8)+16))
	e = a4
	goto m
f:
	B = 0
	af = d + 12
	if l0 == B {
		h = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag == 0 {
		h = c
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if C == 0 {
		h = c
		goto c
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if bw&2 == 0 {
		h = c
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)+20))
	l = ag + bx
	by = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if by != 0 {
		h = c
		goto c
	}
	if l1 != 0 {
		goto s
	}
t:
	ai = 1
	if af == 0 {
		h = ai
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(af))) = bD
	h = ai
c:
	if h < 0 {
		b = B
		goto a
	}
	if h != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if e != 0 {
		goto v
	}
w:
	bH = base.B2i32(l3 == -1)
	if l3 == -1 {
		goto x
	}
	s = l4
y:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bI <= 0 {
		goto z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = bK
	aj = c
A:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn14234(m, bL, D, 1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if E == 0 {
		goto B
	}
	ak = -1
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = Fn14189(m, bN+bO, 0, E, -1, s)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	if F == -1 {
		b = ak
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if al^2147483647 < F {
		b = ak
		goto a
	}
	am = F + al
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	an = aj + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if an < bQ {
		D = D + 20
		aj = an
		goto A
	}
	k = am
C:
	if l3 == -1 {
		goto D
	}
	f = l3
E:
	if k < 0 {
		goto F
	}
	ao = 1
	if 31 <= f {
		goto G
	}
	G = ao
H:
	if r == 2 {
		goto I
	}
	at = G + 1
	if uint32(k) < 128 {
		t = at
		goto g
	}
	au = at
	av = k
J:
	aw = au + 1
	ax = int32(uint32(av) >> 8)
	if ax != 0 {
		au = aw
		av = ax
		goto J
	}
	t = aw
g:
	if k^2147483647 <= t {
		goto K
	}
	ay = k + t
L:
	H = ay
M:
	if l1 == 0 {
		goto d
	}
	if H == -1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != 0 {
		goto N
	}
	az = 0
O:
	aA = s&192 | az
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f <= 30 {
		goto P
	}
	bS = aA | 31
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bS)
	aB = -1
	aC = f
Q:
	j = aB + 1
	aD = int32(uint32(aC) >> 7)
	if aD != 0 {
		aB = j
		aC = aD
		goto Q
	}
	I = j + o
	bT = f & 127
	*(*uint8)(unsafe.Add(a, uint32(I+1))) = uint8(bT)
	if j == 0 {
		goto h
	}
	aE = j & 3
	if aE != 0 {
		goto R
	}
	aH = f
	aI = j
S:
	if uint32(j) < 4 {
		goto h
	}
	p = aH
	u = aI - 3
T:
	v = u + o
	w = 128
	bV = int32(uint32(p)>>14) | w
	*(*uint8)(unsafe.Add(a, uint32(v+2))) = uint8(bV)
	aJ = 3
	bW = int32(uint32(p)>>7) | w
	*(*uint8)(unsafe.Add(a, uint32(v+aJ))) = uint8(bW)
	bX = int32(uint32(p)>>21) | w
	*(*uint8)(unsafe.Add(a, uint32(v+1))) = uint8(bX)
	aK = int32(uint32(p) >> 28)
	bY = aK | w
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bY)
	aL = 4
	if aL < u+aJ {
		p = aK
		u = u - aL
		goto T
	}
h:
	g = I + 2
U:
	if r == 2 {
		goto V
	}
	if 128 <= n {
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if 0 < b1 {
		goto X
	}
Y:
	if ae != 0 {
		goto Z
	}
j:
	if e == 0 {
		goto d
	}
	a0 = 0
	cb = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 7, l0, l2, a0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	if cb == 0 {
		b = a0
		goto a
	}
d:
	b = H
	goto a
r:
	ab = 1
	ac = int32(uint32(l4)>>11) & ab
	if ac != 0 {
		goto aa
	}
	ad = ab
ab:
	ae = ac
	r = ad
	goto f
p:
	bt = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	b = bu
	goto a
o:
	W = -1
	if l3 != W {
		goto ac
	}
	if e != 0 {
		goto ad
	}
ae:
	Z = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(bj+bk)))
	if A < 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bl <= A {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aa = bm + A*20
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bp = Fn14189(m, bn+bo, l1, aa, -1, l4)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	b = bp
	goto a
q:
	U = -1
	if l3 != U {
		goto af
	}
	bc = Fn14190(m, l0, l1, l2, -1, l4)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	b = bc
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T != 0 {
		goto ag
	}
	a7 = Fn14190(m, l0, l1, l2, l3, l4)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	b = a7
	goto a
ag:
	a5 = Fn14189(m, l0, l1, T, l3, l4)
	a = m.M
	a6 = m.ExcPending
	if a6 == 0 {
		b = a5
		goto a
	}
b:
	return 0
af:
	Fn15026(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	Fn15027(m, 8987869, 112, 8950619)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	V = 0
	Fn15028(m, 13, 230, V, V)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	b = U
	goto a
ac:
	Fn15026(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	Fn15027(m, 8987869, 123, 8950619)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	X = 0
	Fn15028(m, 13, 230, X, X)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	b = W
	goto a
ad:
	Y = 0
	bh = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 6, l0, l2, Y)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh == 0 {
		b = Y
		goto a
	}
	goto ae
k:
	if e == 0 {
		b = Z
		goto a
	}
	br = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 7, l0, l2, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	b = Z
	goto a
aa:
	ad = 2
	goto ab
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ah != 0 {
		goto ah
	}
ai:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bB + bC
	goto t
ah:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, bz, bA, ah)
	goto ai
u:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = bE
	goto a
v:
	bF = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 6, l0, l2, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if bF == 0 {
		b = B
		goto a
	}
	goto w
x:
	s = l4 & -193
	goto y
z:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = bJ
	goto C
B:
	b = 0
	goto a
D:
	f = 16
	goto E
F:
	H = -1
	goto M
G:
	ap = f
	aq = ao
aj:
	ar = aq + 1
	as = int32(uint32(ap) >> 7)
	if as != 0 {
		ap = as
		aq = ar
		goto aj
	}
	G = ar
	goto H
I:
	t = G + 3
	goto g
K:
	ay = -1
	goto L
N:
	az = 32
	goto O
P:
	bR = aA | f&31
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(bR)
	g = o + 1
	goto U
R:
	aF = 0
	aG = f
	J = aF
ak:
	K = int32(uint32(aG) >> 7)
	bU = K | 128
	*(*uint8)(unsafe.Add(a, uint32(J+I))) = uint8(bU)
	L = J - 1
	if aF-aE != L {
		aG = K
		J = L
		goto ak
	}
	aH = K
	aI = j + L
	goto S
V:
	bZ = 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bZ)
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	goto i
W:
	aM = 0
	N = 1
	aN = n
al:
	aO = 1
	i = aM + aO
	aP = int32(uint32(aN) >> 8)
	if aP != 0 {
		aM = i
		N = N + aO
		aN = aP
		goto al
	}
	b0 = i | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b0)
	if i&3 != 0 {
		goto am
	}
	aS = n
	aT = i
an:
	if 3 <= uint32(i-1) {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + g + 1
	goto i
am:
	aQ = 0
	O = n
	P = aQ
aq:
	*(*uint8)(unsafe.Add(a, uint32(P+(i+g)))) = uint8(O)
	aR = int32(uint32(O) >> 8)
	Q = P - 1
	if aQ-N&3 != Q {
		O = aR
		P = Q
		goto aq
	}
	aS = aR
	aT = i + Q
	goto an
ao:
	x = aS
	y = aT - 3
ar:
	aU = 8
	*(*int32)(unsafe.Add(a, uint32(y+g))) = int32(uint32((x^base.I32_rotr(x, int32(16)))&-16711936)>>(uint(aU)%32)) ^ base.I32_rotr(x, aU)
	aV = 4
	if aV < y+3 {
		x = 0
		y = y - aV
		goto ar
	}
	goto ap
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aW = 0
	aX = aW
	R = b2
as:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = Fn14234(m, b3, R, 1)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	if S == 0 {
		b = aW
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	b7 = Fn14189(m, b5+b6, l1, S, -1, s)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	aY = aX + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aY < b9 {
		aX = aY
		R = R + 20
		goto as
	}
	goto Y
Z:
	ca = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(ca)
	*(*int32)(unsafe.Add(a, uint32(l1))) = aZ + 2
	goto j
	goto j
}
func Fn14189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ao, de, c, j, y, aW, df, aX, d, z, ap, i, v, b, dg, aY int32
	var aq, A, N, dh, di, dj, O, ar, dk, dl, dm, P, dn, do, dp, dq int32
	var aZ, dr, a0, a1, ds, a2, g, a3, a4, as, a5, k, a6, a7, a8, a9 int32
	var ba, at, bb, bc, bd, be, bf, Q, bg, f, bh, bi, bj, bk, bl, au int32
	var bm, bn, bo, bp, bq, R, br, B, bs, bt, C, dt, du, bu, bv, s int32
	var bw, av, dv, bx, by, bz, aw, ax, dw, ay, bA, bB, D, S, T, U int32
	var dx, bC, dy, dz, bD, dA, bE, l, dB, bF, az, bG, bH, p, bI, dC int32
	var bJ, aA, aB, bK, aC, bL, bM, V, W, bN, bO, bP, bQ, bR, bS, E int32
	var dD, dE, bT, bU, t, bV, aD, dF, bW, bX, bY, aE, aF, dG, aG, bZ int32
	var b0, F, X, Y, Z, dH, b1, dI, dJ, b2, dK, b3, n, dL, b4, aH int32
	var b5, b6, q, b7, dM, b8, aI, aJ, b9, aK, ca, cb, aa, ab, cc, cd int32
	var dN, ce, dO, cf, dP, cg, dQ, ch, w, dR, G, dS, dT, ci, H, ac int32
	var dU, dV, dW, ad, dX, dY, cj, dZ, ck, d0, cl, I, J, ae, d1, d2 int32
	var d3, af, d4, d5, d6, d7, cm, d8, cn, d9, co, ea, eb, ec, cp, ag int32
	var cq, cr, cs, ed, ee, ef, eg, ct, eh, cu, ei, ej, cv, aL, aM, ek int32
	var el, em, cw, en, cx, ah, eo, ep, eq, cy, er, cz, es, cA, et, cB int32
	var h, eu, ev, ew, ex, cC, ey, cD, cE, cF, cG, cH, aN, cI, cJ, cK int32
	var cL, cM, ai, cN, x, cO, cP, K, ez, eA, cQ, cR, u, cS, aO, eB int32
	var cT, cU, cV, aP, aQ, eC, aR, cW, cX, L, aj, ak, al, eD, cY, eE int32
	var eF, cZ, eG, c0, o, eH, c1, aS, c2, c3, r, c4, eI, c5, aT, aU int32
	var c6, aV, c7, c8, am, an, c9, da, eJ, eK, eL, eM, eN, eO, db, dc int32
	var eP, eQ, eR, eS, dd, eT, e int32
	_, _, _ = dX, el, eM
	ao = 0
	de = m.G0
	c = de - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j&4096 != 0 {
		goto t
	}
	y = l0
u:
	if j&24 != 0 {
		goto v
	}
	if l3 != -1 {
		goto w
	}
	aX = 0
x:
	d = l3
	z = aX
y:
	ap = l4 & j & 2048
	if ap != 0 {
		goto z
	}
	i = 1
A:
	v = l4 & -193
	if j&6 != 0 {
		goto B
	}
	es = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cA = m.T0[es].(func(*base.Module) int32)(m)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if j&16 != 0 {
		goto C
	}
	dc = Fn14187(m, y, l1, cA, d, v|z)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if dc != 0 {
		e = dc
		goto b
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if eQ&1 != 0 {
		e = 0
		goto b
	}
	Fn15026(m)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	Fn15027(m, 8987869, 371, 8950636)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	dd = 0
	Fn15028(m, 13, 222, dd, dd)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
D:
	e = -1
b:
	m.G0 = c + 16
	return e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	y = c + 4
	goto u
v:
	aW = -1
	if l3 != aW {
		e = aW
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = df
	z = j & 192
	goto y
w:
	aX = l4 & 192
	goto x
z:
	i = 2
	goto A
B:
	b = *(*int32)(unsafe.Add(a, uint32(y)))
	if b == 0 {
		goto E
	}
	if b == 0 {
		goto F
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = dg
G:
	if 0 < aY {
		goto H
	}
	g = ao
I:
	a3 = j & 2
	if a3 != 0 {
		goto J
	}
	a4 = 16
K:
	as = j & 16
	a5 = base.B2i32(as == 0) & base.B2i32(d != -1)
	if a5 != 0 {
		goto L
	}
	k = a4
M:
	if g < 0 {
		goto N
	}
	a6 = 1
	if 31 <= k {
		goto O
	}
	at = a6
P:
	if i == 2 {
		goto Q
	}
	bb = at + 1
	if uint32(g) < 128 {
		Q = bb
		goto h
	}
	bc = bb
	bd = g
R:
	be = bc + 1
	bf = int32(uint32(bd) >> 8)
	if bf != 0 {
		bc = be
		bd = bf
		goto R
	}
	Q = be
h:
	if g^2147483647 <= Q {
		goto S
	}
	bg = g + Q
T:
	f = bg
U:
	if f == -1 {
		e = -1
		goto b
	}
	if as == 0 {
		goto V
	}
	if f < 0 {
		goto W
	}
	bh = 1
	if 31 <= d {
		goto X
	}
	au = bh
Y:
	if i == 2 {
		goto Z
	}
	bm = au + 1
	if uint32(f) < 128 {
		R = bm
		goto i
	}
	bn = bm
	bo = f
aa:
	bp = bn + 1
	bq = int32(uint32(bo) >> 8)
	if bq != 0 {
		bn = bp
		bo = bq
		goto aa
	}
	R = bp
i:
	if f^2147483647 <= R {
		goto ab
	}
	br = f + R
ac:
	B = br
ad:
	if l1 == 0 {
		e = B
		goto b
	}
	if B == -1 {
		e = B
		goto b
	}
	if i != 0 {
		goto ae
	}
	bs = 0
af:
	bt = z&192 | bs
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d <= 30 {
		goto ag
	}
	du = bt | 31
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(du)
	bu = -1
	bv = d
ah:
	s = bu + 1
	bw = int32(uint32(bv) >> 7)
	if bw != 0 {
		bu = s
		bv = bw
		goto ah
	}
	av = s + C
	dv = d & 127
	*(*uint8)(unsafe.Add(a, uint32(av+1))) = uint8(dv)
	if s == 0 {
		goto j
	}
	bx = s & 3
	if bx != 0 {
		goto ai
	}
	bA = d
	bB = s
aj:
	if uint32(s) < 4 {
		goto j
	}
	D = bA
	S = bB - 3
ak:
	T = S + C
	U = 128
	dx = int32(uint32(D)>>14) | U
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(dx)
	bC = 3
	dy = int32(uint32(D)>>7) | U
	*(*uint8)(unsafe.Add(a, uint32(T+bC))) = uint8(dy)
	dz = int32(uint32(D)>>21) | U
	*(*uint8)(unsafe.Add(a, uint32(T+1))) = uint8(dz)
	bD = int32(uint32(D) >> 28)
	dA = bD | U
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dA)
	bE = 4
	if bE < S+bC {
		D = bD
		S = S - bE
		goto ak
	}
j:
	l = av + 2
al:
	if i == 2 {
		goto am
	}
	if 128 <= f {
		goto an
	}
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
k:
	bP = B
ao:
	if a5 != 0 {
		goto ap
	}
	bQ = 0
aq:
	if i != 0 {
		goto ar
	}
	bR = 0
as:
	bS = bQ&192 | bR
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k <= 30 {
		goto at
	}
	dE = bS | 31
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dE)
	bT = -1
	bU = k
au:
	t = bT + 1
	bV = int32(uint32(bU) >> 7)
	if bV != 0 {
		bT = t
		bU = bV
		goto au
	}
	aD = t + E
	dF = k & 127
	*(*uint8)(unsafe.Add(a, uint32(aD+1))) = uint8(dF)
	if t == 0 {
		goto l
	}
	bW = t & 3
	if bW != 0 {
		goto av
	}
	bZ = k
	b0 = t
aw:
	if uint32(t) < 4 {
		goto l
	}
	F = bZ
	X = b0 - 3
ax:
	Y = X + E
	Z = 128
	dH = int32(uint32(F)>>14) | Z
	*(*uint8)(unsafe.Add(a, uint32(Y+2))) = uint8(dH)
	b1 = 3
	dI = int32(uint32(F)>>7) | Z
	*(*uint8)(unsafe.Add(a, uint32(Y+b1))) = uint8(dI)
	dJ = int32(uint32(F)>>21) | Z
	*(*uint8)(unsafe.Add(a, uint32(Y+1))) = uint8(dJ)
	b2 = int32(uint32(F) >> 28)
	dK = b2 | Z
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(dK)
	b3 = 4
	if b3 < X+b1 {
		F = b2
		X = X - b3
		goto ax
	}
l:
	n = aD + 2
ay:
	if i == 2 {
		goto az
	}
	if 128 <= g {
		goto aA
	}
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
m:
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ce = m.T0[dN].(func(*base.Module) int32)(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cf
	if a3 == cf {
		goto n
	}
	if b == 0 {
		goto aB
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)))
	cg = dP
aC:
	if cg < 2 {
		goto n
	}
	if b == 0 {
		goto aD
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)))
	ch = dQ
aE:
	w = Fn15905(m, ch*12, 8987869, 414)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	G = Fn15905(m, g, 8987869, 417)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if G != 0 {
		goto aF
	}
	ah = 0
d:
	Fn15908(m, w, 8987869, 456)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	Fn15908(m, ah, 8987869, 457)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
c:
	if ap == 0 {
		goto aG
	}
	eq = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint16)(unsafe.Add(a, uint32(cy))) = uint16(eq)
	*(*int32)(unsafe.Add(a, uint32(l1))) = cy + 2
	if as != 0 {
		er = 0
		cz = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*uint16)(unsafe.Add(a, uint32(cz))) = uint16(er)
		*(*int32)(unsafe.Add(a, uint32(l1))) = cz + 2
	}
aG:
	e = bP
	goto b
E:
	e = 0
	goto b
F:
	aY = -1
	goto G
H:
	aq = ao
	A = ao
aH:
	N = 0
	if b == N {
		O = N
		goto e
	}
	if A < 0 {
		O = N
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	if dh <= A {
		O = N
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di+A<<2)))
	O = dj
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	ar = -1
	dk = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dl = m.T0[dk].(func(*base.Module) int32)(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	P = Fn14187(m, c, 0, dl, -1, v)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if P == -1 {
		e = ar
		goto b
	}
	if P^2147483647 < aq {
		e = ar
		goto b
	}
	if P != 0 {
		goto o
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if do&1 != 0 {
		goto o
	}
	Fn15026(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn15027(m, 8987869, 309, 8950636)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aZ = 0
	Fn15028(m, 13, 222, aZ, aZ)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	e = ar
	goto b
aI:
	g = a0
	goto I
a:
	return 0
o:
	a0 = P + aq
	a1 = A + 1
	if b == 0 {
		goto aJ
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = ds
aK:
	if a1 < a2 {
		aq = a0
		A = a1
		goto aH
	}
	goto aI
aJ:
	a2 = -1
	goto aK
J:
	a4 = 17
	goto K
L:
	k = d
	goto M
N:
	f = -1
	goto U
O:
	a7 = k
	a8 = a6
aL:
	a9 = a8 + 1
	ba = int32(uint32(a7) >> 7)
	if ba != 0 {
		a7 = ba
		a8 = a9
		goto aL
	}
	at = a9
	goto P
Q:
	Q = at + 3
	goto h
S:
	bg = -1
	goto T
V:
	if l1 != 0 {
		bP = f
		goto ao
	}
	e = f
	goto b
W:
	B = -1
	goto ad
X:
	bi = d
	bj = bh
aM:
	bk = bj + 1
	bl = int32(uint32(bi) >> 7)
	if bl != 0 {
		bi = bl
		bj = bk
		goto aM
	}
	au = bk
	goto Y
Z:
	R = au + 3
	goto i
ab:
	br = -1
	goto ac
ae:
	bs = 32
	goto af
ag:
	dt = bt | d&31
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(dt)
	l = C + 1
	goto al
ai:
	by = 0
	bz = d
	aw = by
aN:
	ax = int32(uint32(bz) >> 7)
	dw = ax | 128
	*(*uint8)(unsafe.Add(a, uint32(aw+av))) = uint8(dw)
	ay = aw - 1
	if by-bx != ay {
		bz = ax
		aw = ay
		goto aN
	}
	bA = ax
	bB = s + ay
	goto aj
am:
	dB = 128
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dB)
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
	goto k
an:
	bF = 0
	az = 1
	bG = f
aO:
	bH = 1
	p = bF + bH
	bI = int32(uint32(bG) >> 8)
	if bI != 0 {
		bF = p
		az = az + bH
		bG = bI
		goto aO
	}
	dC = p | 128
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(dC)
	if p&3 != 0 {
		goto aP
	}
	bL = f
	bM = p
aQ:
	if 3 <= uint32(p-1) {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + l + 1
	goto k
aP:
	bJ = 0
	aA = f
	aB = bJ
aT:
	*(*uint8)(unsafe.Add(a, uint32(aB+(p+l)))) = uint8(aA)
	bK = int32(uint32(aA) >> 8)
	aC = aB - 1
	if bJ-az&3 != aC {
		aA = bK
		aB = aC
		goto aT
	}
	bL = bK
	bM = p + aC
	goto aQ
aR:
	V = bL
	W = bM - 3
aU:
	bN = 8
	*(*int32)(unsafe.Add(a, uint32(W+l))) = int32(uint32((V^base.I32_rotr(V, int32(16)))&-16711936)>>(uint(bN)%32)) ^ base.I32_rotr(V, bN)
	bO = 4
	if bO < W+3 {
		V = 0
		W = W - bO
		goto aU
	}
	goto aS
ap:
	bQ = z
	goto aq
ar:
	bR = 32
	goto as
at:
	dD = bS | k&31
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(dD)
	n = E + 1
	goto ay
av:
	bX = 0
	bY = k
	aE = bX
aV:
	aF = int32(uint32(bY) >> 7)
	dG = aF | 128
	*(*uint8)(unsafe.Add(a, uint32(aE+aD))) = uint8(dG)
	aG = aE - 1
	if bX-bW != aG {
		bY = aF
		aE = aG
		goto aV
	}
	bZ = aF
	b0 = t + aG
	goto aw
az:
	dL = 128
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
	goto m
aA:
	b4 = 0
	aH = 1
	b5 = g
aW:
	b6 = 1
	q = b4 + b6
	b7 = int32(uint32(b5) >> 8)
	if b7 != 0 {
		b4 = q
		aH = aH + b6
		b5 = b7
		goto aW
	}
	dM = q | 128
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(dM)
	if q&3 != 0 {
		goto aX
	}
	ca = g
	cb = q
aY:
	if 3 <= uint32(q-1) {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + n + 1
	goto m
aX:
	b8 = 0
	aI = g
	aJ = b8
a1:
	*(*uint8)(unsafe.Add(a, uint32(aJ+(q+n)))) = uint8(aI)
	b9 = int32(uint32(aI) >> 8)
	aK = aJ - 1
	if b8-aH&3 != aK {
		aI = b9
		aJ = aK
		goto a1
	}
	ca = b9
	cb = q + aK
	goto aY
aZ:
	aa = ca
	ab = cb - 3
a2:
	cc = 8
	*(*int32)(unsafe.Add(a, uint32(ab+n))) = int32(uint32((aa^base.I32_rotr(aa, int32(16)))&-16711936)>>(uint(cc)%32)) ^ base.I32_rotr(aa, cc)
	cd = 4
	if cd < ab+3 {
		aa = 0
		ab = ab - cd
		goto a2
	}
	goto a0
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	if b == 0 {
		goto a3
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)))
	cl = d0
a4:
	if 0 < cl {
		goto a5
	}
a6:
	if b == 0 {
		goto a7
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)))
	co = d9
a8:
	Fn27998(m, w, co, 12, 9425)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eb
	if b == 0 {
		goto a9
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)))
	cp = ec
ba:
	if 0 < cp {
		goto bb
	}
bc:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ei
	if j&4 == 0 {
		ah = G
		goto d
	}
	if b == 0 {
		goto bd
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)))
	cv = ej
be:
	if cv <= 0 {
		ah = G
		goto d
	}
	aL = w + 8
	aM = 0
bf:
	ek = *(*int32)(unsafe.Add(a, uint32(aL)))
	el = Fn16530(m, b, aM, ek)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cw = aM + 1
	if b == 0 {
		goto bg
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = en
bh:
	if cw < cx {
		aL = aL + 12
		aM = cw
		goto bf
	}
	ah = G
	goto d
n:
	if b == 0 {
		goto bi
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)))
	ci = dT
bj:
	if ci <= 0 {
		goto c
	}
	H = 0
bk:
	ac = 0
	if b == ac {
		ad = ac
		goto f
	}
	if H < 0 {
		ad = ac
		goto f
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)))
	if dU <= H {
		ad = ac
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+H<<2)))
	ad = dW
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	dX = Fn14187(m, c+12, l1, ce, -1, v)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cj = H + 1
	if b == 0 {
		goto bl
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)))
	ck = dZ
bm:
	if cj < ck {
		H = cj
		goto bk
	}
	goto c
aB:
	cg = -1
	goto aC
aD:
	ch = -1
	goto aE
bi:
	ci = -1
	goto bj
bl:
	ck = -1
	goto bm
a3:
	cl = -1
	goto a4
a5:
	I = w
	J = 0
bn:
	ae = 0
	if b == ae {
		af = ae
		goto g
	}
	if J < 0 {
		af = ae
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if d1 <= J {
		af = ae
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+J<<2)))
	af = d3
g:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	d5 = Fn14187(m, c+12, c+8, ce, -1, v)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = d5
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(I+8))) = d7
	cm = J + 1
	if b == 0 {
		goto bo
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = d8
bp:
	if cm < cn {
		I = I + 12
		J = cm
		goto bn
	}
	goto a6
bo:
	cn = -1
	goto bp
a7:
	co = -1
	goto a8
a9:
	cp = -1
	goto ba
bb:
	ag = w
	cq = 0
bq:
	cr = ag + 4
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	if cs != 0 {
		goto br
	}
bs:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ef + eg
	ct = cq + 1
	if b == 0 {
		goto bt
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	cu = eh
bu:
	if ct < cu {
		ag = ag + 12
		cq = ct
		goto bq
	}
	goto bc
br:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ag)))
	base.MemoryCopy(m, ed, ee, cs)
	goto bs
bt:
	cu = -1
	goto bu
bd:
	cv = -1
	goto be
bg:
	cx = -1
	goto bh
C:
	cB = 0
	h = Fn14187(m, y, cB, cA, -1, v)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if h == 0 {
		goto bv
	}
	if h < 0 {
		goto bw
	}
	cD = 1
	if 31 <= d {
		goto bx
	}
	aN = cD
by:
	if i == 2 {
		goto bz
	}
	cI = aN + 1
	if uint32(h) < 128 {
		ai = cI
		goto p
	}
	cJ = cI
	cK = h
bA:
	cL = cJ + 1
	cM = int32(uint32(cK) >> 8)
	if cM != 0 {
		cJ = cL
		cK = cM
		goto bA
	}
	ai = cL
p:
	if h^2147483647 <= ai {
		goto bB
	}
	cN = h + ai
bC:
	x = cN
bD:
	if l1 == 0 {
		e = x
		goto b
	}
	if x == -1 {
		e = x
		goto b
	}
	if i != 0 {
		goto bE
	}
	cO = 0
bF:
	cP = z&192 | cO
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d <= 30 {
		goto bG
	}
	eA = cP | 31
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(eA)
	cQ = -1
	cR = d
bH:
	u = cQ + 1
	cS = int32(uint32(cR) >> 7)
	if cS != 0 {
		cQ = u
		cR = cS
		goto bH
	}
	aO = u + K
	eB = d & 127
	*(*uint8)(unsafe.Add(a, uint32(aO+1))) = uint8(eB)
	if u == 0 {
		goto q
	}
	cT = u & 3
	if cT != 0 {
		goto bI
	}
	cW = d
	cX = u
bJ:
	if uint32(u) < 4 {
		goto q
	}
	L = cW
	aj = cX - 3
bK:
	ak = aj + K
	al = 128
	eD = int32(uint32(L)>>14) | al
	*(*uint8)(unsafe.Add(a, uint32(ak+2))) = uint8(eD)
	cY = 3
	eE = int32(uint32(L)>>7) | al
	*(*uint8)(unsafe.Add(a, uint32(ak+cY))) = uint8(eE)
	eF = int32(uint32(L)>>21) | al
	*(*uint8)(unsafe.Add(a, uint32(ak+1))) = uint8(eF)
	cZ = int32(uint32(L) >> 28)
	eG = cZ | al
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(eG)
	c0 = 4
	if c0 < aj+cY {
		L = cZ
		aj = aj - c0
		goto bK
	}
q:
	o = aO + 2
bL:
	if i == 2 {
		goto bM
	}
	if 128 <= h {
		goto bN
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
r:
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	eK = m.T0[eJ].(func(*base.Module) int32)(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	eM = Fn14187(m, y, l1, eK, -1, v)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if ap == 0 {
		e = x
		goto b
	}
	eO = 0
	db = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint16)(unsafe.Add(a, uint32(db))) = uint16(eO)
	*(*int32)(unsafe.Add(a, uint32(l1))) = db + 2
	e = x
	goto b
bv:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if ev&1 != 0 {
		e = cB
		goto b
	}
	Fn15026(m)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	Fn15027(m, 8987869, 350, 8950636)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	cC = 0
	Fn15028(m, 13, 222, cC, cC)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto D
bw:
	x = -1
	goto bD
bx:
	cE = d
	cF = cD
bO:
	cG = cF + 1
	cH = int32(uint32(cE) >> 7)
	if cH != 0 {
		cE = cH
		cF = cG
		goto bO
	}
	aN = cG
	goto by
bz:
	ai = aN + 3
	goto p
bB:
	cN = -1
	goto bC
bE:
	cO = 32
	goto bF
bG:
	ez = cP | d&31
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(ez)
	o = K + 1
	goto bL
bI:
	cU = 0
	cV = d
	aP = cU
bP:
	aQ = int32(uint32(cV) >> 7)
	eC = aQ | 128
	*(*uint8)(unsafe.Add(a, uint32(aP+aO))) = uint8(eC)
	aR = aP - 1
	if cU-cT != aR {
		cV = aQ
		aP = aR
		goto bP
	}
	cW = aQ
	cX = u + aR
	goto bJ
bM:
	eH = 128
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(eH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	goto r
bN:
	c1 = 0
	aS = 1
	c2 = h
bQ:
	c3 = 1
	r = c1 + c3
	c4 = int32(uint32(c2) >> 8)
	if c4 != 0 {
		c1 = r
		aS = aS + c3
		c2 = c4
		goto bQ
	}
	eI = r | 128
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(eI)
	if r&3 != 0 {
		goto bR
	}
	c7 = h
	c8 = r
bS:
	if 3 <= uint32(r-1) {
		goto bT
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + o + 1
	goto r
bR:
	c5 = 0
	aT = h
	aU = c5
bU:
	*(*uint8)(unsafe.Add(a, uint32(aU+(r+o)))) = uint8(aT)
	c6 = int32(uint32(aT) >> 8)
	aV = aU - 1
	if c5-aS&3 != aV {
		aT = c6
		aU = aV
		goto bU
	}
	c7 = c6
	c8 = r + aV
	goto bS
bT:
	am = c7
	an = c8 - 3
bV:
	c9 = 8
	*(*int32)(unsafe.Add(a, uint32(an+o))) = int32(uint32((am^base.I32_rotr(am, int32(16)))&-16711936)>>(uint(c9)%32)) ^ base.I32_rotr(am, c9)
	da = 4
	if da < an+3 {
		am = 0
		an = an - da
		goto bV
	}
	goto s
	goto s
}
func Fn14394(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, ac, cd, ce, ad, b, ae, c, af, ag, ah, cf, cg, ai, aj, ak int64
	var ch, ci, al, am, an, cj, ck, ao, ap, aq, ar, as, cl, cm, at, au int64
	var av, cn, co, aw, ax, ay, cp, cq, az, aA, aB, cr, cs, aC, aD, aE int64
	var ct, cu, aF, aG, aH, aI, aJ, cv, cw, aK, aL, aM, cx, cy, aN, aO int64
	var aP, cz, cA, aQ, aR, aS, cB, cC, aT, aU, aV, cD, cE, aW, aX, aY int64
	var cF, cG, aZ, a0, a1, cH, cI, a2, a3, a4, a5, a6, cJ, cK, a7, a8 int64
	var a9, cL, cM, ba, bb, bc, cN, cO, bd, be, bf, cP, cQ, bg, bh, bi int64
	var cR, cS, bj, bk, bl, cT, cU, bm, bn, bo, bp, bq, cV, cW, br, bs int64
	var bt, cX, cY, bu, bv, bw, cZ, c0, bx, by, bz, c1, c2, bA, bB, bC int64
	var bD, bE, c3, c4, bF, bG, bH, c5, c6, bI, bJ, bK, bL, bM int64
	var bN, bO, bP, d, e, bQ, bR, f, g, h, bS, bT, i, j, k, l int32
	var bU, bV, n, o, p, q, r, bW, bX, s, t, u, v, w, x, bY int32
	var bZ, y, z, A, B, C, D, E, b0, b1, F, G, H, I, J, K int32
	var b2, b3, L, N, O, P, Q, b4, b5, R, S, T, U, b6, b7, V int32
	var W, X, b8, b9, Y, Z, ca, cb, aa, cc int32
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ac = ab * ab
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(ac)
	cd = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	ad = cd * ce
	b = 32
	ae = ad + int64(uint64(ac)>>(uint(b)%64))
	c = 4294967295
	af = ae&c + ad
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(af)
	bN = base.I32_wrap_i64(int64(uint64(af) >> (uint(b) % 64)))
	bO = bN + base.I32_wrap_i64(int64(uint64(ae)>>(uint(b)%64)))
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	ah = base.I64_extend_i32_u(bO) + ag*ag
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ai = cf * cg
	aj = ah&c + ai
	ak = aj&c + ai
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(ak)
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	al = ch * ci
	bP = base.I32_wrap_i64(int64(uint64(ah) >> (uint(b) % 64)))
	d = bP + base.B2i32(uint32(bO) < uint32(bN))
	e = d + base.I32_wrap_i64(int64(uint64(aj)>>(uint(b)%64)))
	bQ = e + base.I32_wrap_i64(int64(uint64(ak)>>(uint(b)%64)))
	am = al + base.I64_extend_i32_u(bQ)
	an = am&c + al
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	ao = cj * ck
	ap = an&c + ao
	aq = ap&c + ao
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(aq)
	bR = base.B2i32(uint32(d) < uint32(bP)) + base.B2i32(uint32(e) < uint32(d)) + base.B2i32(uint32(bQ) < uint32(e))
	f = bR + base.I32_wrap_i64(int64(uint64(am)>>(uint(b)%64)))
	g = f + base.I32_wrap_i64(int64(uint64(an)>>(uint(b)%64)))
	h = g + base.I32_wrap_i64(int64(uint64(ap)>>(uint(b)%64)))
	bS = h + base.I32_wrap_i64(int64(uint64(aq)>>(uint(b)%64)))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	as = base.I64_extend_i32_u(bS) + ar*ar
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	at = cl * cm
	au = as&c + at
	av = au&c + at
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	co = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	aw = cn * co
	ax = av&c + aw
	ay = ax&c + aw
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(ay)
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	az = cp * cq
	bT = base.B2i32(uint32(f) < uint32(bR)) + base.B2i32(uint32(g) < uint32(f)) + base.B2i32(uint32(h) < uint32(g)) + base.B2i32(uint32(bS) < uint32(h))
	i = bT + base.I32_wrap_i64(int64(uint64(as)>>(uint(b)%64)))
	j = i + base.I32_wrap_i64(int64(uint64(au)>>(uint(b)%64)))
	k = j + base.I32_wrap_i64(int64(uint64(av)>>(uint(b)%64)))
	l = k + base.I32_wrap_i64(int64(uint64(ax)>>(uint(b)%64)))
	bU = l + base.I32_wrap_i64(int64(uint64(ay)>>(uint(b)%64)))
	aA = az + base.I64_extend_i32_u(bU)
	aB = aA&c + az
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	aC = cr * cs
	aD = aB&c + aC
	aE = aD&c + aC
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	aF = ct * cu
	aG = aE&c + aF
	aH = aG&c + aF
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(aH)
	bV = base.B2i32(uint32(i) < uint32(bT)) + base.B2i32(uint32(j) < uint32(i)) + base.B2i32(uint32(k) < uint32(j)) + base.B2i32(uint32(l) < uint32(k)) + base.B2i32(uint32(bU) < uint32(l))
	n = bV + base.I32_wrap_i64(int64(uint64(aA)>>(uint(b)%64)))
	o = n + base.I32_wrap_i64(int64(uint64(aB)>>(uint(b)%64)))
	p = o + base.I32_wrap_i64(int64(uint64(aD)>>(uint(b)%64)))
	q = p + base.I32_wrap_i64(int64(uint64(aE)>>(uint(b)%64)))
	r = q + base.I32_wrap_i64(int64(uint64(aG)>>(uint(b)%64)))
	bW = r + base.I32_wrap_i64(int64(uint64(aH)>>(uint(b)%64)))
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	aJ = base.I64_extend_i32_u(bW) + aI*aI
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	aK = cv * cw
	aL = aJ&c + aK
	aM = aL&c + aK
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	aN = cx * cy
	aO = aM&c + aN
	aP = aO&c + aN
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	aQ = cz * cA
	aR = aP&c + aQ
	aS = aR&c + aQ
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(aS)
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	aT = cB * cC
	bX = base.B2i32(uint32(n) < uint32(bV)) + base.B2i32(uint32(o) < uint32(n)) + base.B2i32(uint32(p) < uint32(o)) + base.B2i32(uint32(q) < uint32(p)) + base.B2i32(uint32(r) < uint32(q)) + base.B2i32(uint32(bW) < uint32(r))
	s = bX + base.I32_wrap_i64(int64(uint64(aJ)>>(uint(b)%64)))
	t = s + base.I32_wrap_i64(int64(uint64(aL)>>(uint(b)%64)))
	u = t + base.I32_wrap_i64(int64(uint64(aM)>>(uint(b)%64)))
	v = u + base.I32_wrap_i64(int64(uint64(aO)>>(uint(b)%64)))
	w = v + base.I32_wrap_i64(int64(uint64(aP)>>(uint(b)%64)))
	x = w + base.I32_wrap_i64(int64(uint64(aR)>>(uint(b)%64)))
	bY = x + base.I32_wrap_i64(int64(uint64(aS)>>(uint(b)%64)))
	aU = aT + base.I64_extend_i32_u(bY)
	aV = aU&c + aT
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	aW = cD * cE
	aX = aV&c + aW
	aY = aX&c + aW
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	aZ = cF * cG
	a0 = aY&c + aZ
	a1 = a0&c + aZ
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	a2 = cH * cI
	a3 = a1&c + a2
	a4 = a3&c + a2
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(a4)
	bZ = base.B2i32(uint32(s) < uint32(bX)) + base.B2i32(uint32(t) < uint32(s)) + base.B2i32(uint32(u) < uint32(t)) + base.B2i32(uint32(v) < uint32(u)) + base.B2i32(uint32(w) < uint32(v)) + base.B2i32(uint32(x) < uint32(w)) + base.B2i32(uint32(bY) < uint32(x))
	y = bZ + base.I32_wrap_i64(int64(uint64(aU)>>(uint(b)%64)))
	z = y + base.I32_wrap_i64(int64(uint64(aV)>>(uint(b)%64)))
	A = z + base.I32_wrap_i64(int64(uint64(aX)>>(uint(b)%64)))
	B = A + base.I32_wrap_i64(int64(uint64(aY)>>(uint(b)%64)))
	C = B + base.I32_wrap_i64(int64(uint64(a0)>>(uint(b)%64)))
	D = C + base.I32_wrap_i64(int64(uint64(a1)>>(uint(b)%64)))
	E = D + base.I32_wrap_i64(int64(uint64(a3)>>(uint(b)%64)))
	b0 = E + base.I32_wrap_i64(int64(uint64(a4)>>(uint(b)%64)))
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	a6 = base.I64_extend_i32_u(b0) + a5*a5
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	a7 = cJ * cK
	a8 = a6&c + a7
	a9 = a8&c + a7
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	ba = cL * cM
	bb = a9&c + ba
	bc = bb&c + ba
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	bd = cN * cO
	be = bc&c + bd
	bf = be&c + bd
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(bf)
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	bg = cP * cQ
	b1 = base.B2i32(uint32(y) < uint32(bZ)) + base.B2i32(uint32(z) < uint32(y)) + base.B2i32(uint32(A) < uint32(z)) + base.B2i32(uint32(B) < uint32(A)) + base.B2i32(uint32(C) < uint32(B)) + base.B2i32(uint32(D) < uint32(C)) + base.B2i32(uint32(E) < uint32(D)) + base.B2i32(uint32(b0) < uint32(E))
	F = b1 + base.I32_wrap_i64(int64(uint64(a6)>>(uint(b)%64)))
	G = F + base.I32_wrap_i64(int64(uint64(a8)>>(uint(b)%64)))
	H = G + base.I32_wrap_i64(int64(uint64(a9)>>(uint(b)%64)))
	I = H + base.I32_wrap_i64(int64(uint64(bb)>>(uint(b)%64)))
	J = I + base.I32_wrap_i64(int64(uint64(bc)>>(uint(b)%64)))
	K = J + base.I32_wrap_i64(int64(uint64(be)>>(uint(b)%64)))
	b2 = K + base.I32_wrap_i64(int64(uint64(bf)>>(uint(b)%64)))
	bh = bg + base.I64_extend_i32_u(b2)
	bi = bh&c + bg
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	bj = cR * cS
	bk = bi&c + bj
	bl = bk&c + bj
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	bm = cT * cU
	bn = bl&c + bm
	bo = bn&c + bm
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(bo)
	b3 = base.B2i32(uint32(F) < uint32(b1)) + base.B2i32(uint32(G) < uint32(F)) + base.B2i32(uint32(H) < uint32(G)) + base.B2i32(uint32(I) < uint32(H)) + base.B2i32(uint32(J) < uint32(I)) + base.B2i32(uint32(K) < uint32(J)) + base.B2i32(uint32(b2) < uint32(K))
	L = b3 + base.I32_wrap_i64(int64(uint64(bh)>>(uint(b)%64)))
	N = L + base.I32_wrap_i64(int64(uint64(bi)>>(uint(b)%64)))
	O = N + base.I32_wrap_i64(int64(uint64(bk)>>(uint(b)%64)))
	P = O + base.I32_wrap_i64(int64(uint64(bl)>>(uint(b)%64)))
	Q = P + base.I32_wrap_i64(int64(uint64(bn)>>(uint(b)%64)))
	b4 = Q + base.I32_wrap_i64(int64(uint64(bo)>>(uint(b)%64)))
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	bq = base.I64_extend_i32_u(b4) + bp*bp
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	cW = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	br = cV * cW
	bs = bq&c + br
	bt = bs&c + br
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	bu = cX * cY
	bv = bt&c + bu
	bw = bv&c + bu
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(bw)
	cZ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	c0 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	bx = cZ * c0
	b5 = base.B2i32(uint32(L) < uint32(b3)) + base.B2i32(uint32(N) < uint32(L)) + base.B2i32(uint32(O) < uint32(N)) + base.B2i32(uint32(P) < uint32(O)) + base.B2i32(uint32(Q) < uint32(P)) + base.B2i32(uint32(b4) < uint32(Q))
	R = b5 + base.I32_wrap_i64(int64(uint64(bq)>>(uint(b)%64)))
	S = R + base.I32_wrap_i64(int64(uint64(bs)>>(uint(b)%64)))
	T = S + base.I32_wrap_i64(int64(uint64(bt)>>(uint(b)%64)))
	U = T + base.I32_wrap_i64(int64(uint64(bv)>>(uint(b)%64)))
	b6 = U + base.I32_wrap_i64(int64(uint64(bw)>>(uint(b)%64)))
	by = bx + base.I64_extend_i32_u(b6)
	bz = by&c + bx
	c1 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	bA = c1 * c2
	bB = bz&c + bA
	bC = bB&c + bA
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(bC)
	b7 = base.B2i32(uint32(R) < uint32(b5)) + base.B2i32(uint32(S) < uint32(R)) + base.B2i32(uint32(T) < uint32(S)) + base.B2i32(uint32(U) < uint32(T)) + base.B2i32(uint32(b6) < uint32(U))
	V = b7 + base.I32_wrap_i64(int64(uint64(by)>>(uint(b)%64)))
	W = V + base.I32_wrap_i64(int64(uint64(bz)>>(uint(b)%64)))
	X = W + base.I32_wrap_i64(int64(uint64(bB)>>(uint(b)%64)))
	b8 = X + base.I32_wrap_i64(int64(uint64(bC)>>(uint(b)%64)))
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	bE = base.I64_extend_i32_u(b8) + bD*bD
	c3 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	c4 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	bF = c3 * c4
	bG = bE&c + bF
	bH = bG&c + bF
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(bH)
	c5 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	c6 = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	bI = c5 * c6
	b9 = base.B2i32(uint32(V) < uint32(b7)) + base.B2i32(uint32(W) < uint32(V)) + base.B2i32(uint32(X) < uint32(W)) + base.B2i32(uint32(b8) < uint32(X))
	Y = b9 + base.I32_wrap_i64(int64(uint64(bE)>>(uint(b)%64)))
	Z = Y + base.I32_wrap_i64(int64(uint64(bG)>>(uint(b)%64)))
	ca = Z + base.I32_wrap_i64(int64(uint64(bH)>>(uint(b)%64)))
	bJ = bI + base.I64_extend_i32_u(ca)
	bK = bJ&c + bI
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(bK)
	bL = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	cb = base.B2i32(uint32(Y) < uint32(b9)) + base.B2i32(uint32(Z) < uint32(Y)) + base.B2i32(uint32(ca) < uint32(Z))
	aa = cb + base.I32_wrap_i64(int64(uint64(bJ)>>(uint(b)%64)))
	cc = aa + base.I32_wrap_i64(int64(uint64(bK)>>(uint(b)%64)))
	bM = bL*bL + base.I64_extend_i32_u(cc)
	*(*uint32)(unsafe.Add(a, uint32(l0)+56)) = uint32(bM)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = base.I32_wrap_i64(int64(uint64(bM)>>(uint(b)%64))) + (base.B2i32(uint32(aa) < uint32(cb)) + base.B2i32(uint32(cc) < uint32(aa)))
	return
}
func Fn14698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, cD, b, aN, aO, cE, cF, d, aP, y, r, cG, e, cH, cI, aQ int32
	var E, O, cJ, cK, cL, P, cM, ai, cN, cO, cP, aR, cQ, aS, cR, s int32
	var aT, c, cS, cT, cU, aj, cV, f, cW, cX, cY, aU, cZ, c0, c1, aV int32
	var c2, c3, c4, c5, c6, aW, c7, aX, c8, c9, da, aY, db, aZ, dc, dd int32
	var de, a0, df, ak, dg, a1, dh, di, dj, F, dk, dl, dm, a2, dn, do int32
	var a3, a4, a5, dp, dq, a6, dr, a7, ds, a8, dt, du, Q, dv, dw, dx int32
	var a9, dy, ba, dz, dA, dB, dC, dD, dE, dF, bb, dG, dH, dI, dJ, dK int32
	var bc, dL, g, h, dM, dN, bd, dO, dP, dQ, z, dR, dS, dT, dU, al int32
	var A, dV, am, dW, dX, dY, l, n, dZ, d0, d1, d2, t, d3, d4, R int32
	var d5, d6, be, d7, an, d8, bf, d9, bg, B, ea, eb, ao, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, ap, bt, aq, ar, as, at, bu int32
	var bv, G, bw, bx, ec, C, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, au, bK, S, bL, ed, av, T, ee, ef, bM, u, U, bN, H int32
	var D, eg, bO, bP, I, eh, ei, bQ, bR, v, bS, aw, ej, bT, bU, bV int32
	var ax, ay, ek, az, bW, bX, J, V, W, X, el, bY, em, en, bZ, eo int32
	var b0, j, ep, b1, aA, b2, b3, o, b4, eq, b5, aB, aC, b6, aD, b7 int32
	var b8, Y, Z, b9, ca, er, cb, es, cc, et, p, aa, cd, ce, aE, K int32
	var cf, cg, L, eu, ev, ch, ci, w, cj, aF, ew, ck, cl, cm, aG, aH int32
	var ex, aI, cn, co, N, ab, ac, ad, ey, cp, ez, eA, cq, eB, cr, k int32
	var eC, cs, aJ, ct, cu, q, cv, eD, cw, aK, aL, cx, aM, cy, cz, ae int32
	var af, cA, cB, eE, eF, eG, eH, cC, ag, ah, eI, eJ, eK, x int32
	i = 0
	cD = m.G0
	b = cD - 480
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = i
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = -1
	aO = 44
	cE = Fn14712(m, l0, aO, aN, 9604, b+aO)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto t
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if d&-2 == 16 {
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = Fn14198(m, 23330376)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if c == 0 {
		goto v
	}
	if aT != 0 {
		goto w
	}
	f = 9357320
x:
	switch d - 1 {
	case 0:
		goto y
	case 1, 9:
		goto z
	case 2, 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	default:
		g = 196
		h = 735
	case 11, 17, 18, 19, 21, 25, 26, 27, 29:
		goto D
	case 22, 23:
		goto E
	}
b:
	Fn15026(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Fn15027(m, 8981327, h, 8809523)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bd = 0
	Fn15028(m, 13, g, bd, bd)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = 9156679
	Fn15024(m, 2, b)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
d:
	Fn14223(m, c)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	t = 0
g:
	if t == 0 {
		x = i
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d3 != -1 {
		goto k
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if d4 != 0 {
		goto k
	}
	x = t
f:
	m.G0 = b + 480
	return x
a:
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 194
	x = i
	goto f
e:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+468))
	Fn15908(m, dZ, 8981327, 461)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	Fn16527(m, r, 9418)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	Fn16605(m, l1, n)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	t = l
	goto g
h:
	if d == 17 {
		goto F
	}
	dT = Fn14188(m, r, b+468, 23330600)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	al = dT
G:
	if al < 0 {
		l = y
		n = z
		goto e
	}
	A = Fn14198(m, 23330376)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if A == 0 {
		goto H
	}
	am = Fn14153(m, d)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = am
	if am == 0 {
		l = A
		n = z
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+468))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	dY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(dY))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 0
	l = A
	n = z
	goto e
u:
	if l1 == 0 {
		goto I
	}
	if 50 <= l2 {
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = y
	r = Fn16511(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if r != 0 {
		goto K
	}
L:
	if r == 0 {
		l = y
		n = i
		goto e
	}
	if aP == 0 {
		z = i
		goto h
	}
	e = Fn16604(m, l1, aP)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if e == 0 {
		goto M
	}
	if e == 0 {
		goto N
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = cI
O:
	if aQ <= 0 {
		z = e
		goto h
	}
	E = 0
P:
	O = 0
	if e == O {
		P = O
		goto i
	}
	if E < 0 {
		P = O
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if cJ <= E {
		P = O
		goto i
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+E<<2)))
	P = cL
i:
	cM = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ai = Fn14698(m, cM, l1, l2+1, l3)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if ai == 0 {
		l = y
		n = e
		goto e
	}
	cO = Fn16524(m, r, ai)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if cO != 0 {
		goto Q
	}
	Fn14223(m, ai)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	l = y
	n = e
	goto e
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 192
	x = i
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 181
	x = i
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 9605
	goto L
M:
	l = y
	n = 0
	goto e
N:
	aQ = -1
	goto O
Q:
	aR = E + 1
	if e == 0 {
		goto R
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = cQ
S:
	if aS <= aR {
		z = e
		goto h
	}
	E = aR
	goto P
R:
	aS = -1
	goto S
v:
	Fn15026(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn15027(m, 8981327, 592, 8809523)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aj = 0
	Fn15028(m, 13, 524301, aj, aj)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	t = aj
	goto g
w:
	f = aT
	goto x
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	t = c
	goto g
A:
	Q = Fn14150(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	if Q == 0 {
		goto T
	}
	switch s - 1 {
	case 0:
		goto U
	default:
	case 2:
		goto V
	}
	if d != 3 {
		goto l
	}
	if s != 4 {
		goto l
	}
	dC = Fn14712(m, f, 44, 1, 9606, Q)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC != 0 {
		goto c
	}
	g = 188
	h = 719
	goto b
D:
	switch s - 1 {
	case 0:
		a7 = 4097
		goto m
	case 1:
		goto W
	default:
	}
	Fn15026(m)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	Fn15027(m, 8981327, 683, 8809523)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	a6 = 0
	Fn15028(m, 13, 177, a6, a6)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto d
E:
	if s != 1 {
		goto X
	}
	ak = Fn14150(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	a1 = 524301
	if ak == 0 {
		goto Y
	}
	dh = Fn14148(m, ak, f, -1)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		goto Z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = d
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(F)+4))
	switch dk - 23 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		a4 = 0
	}
ac:
	a5 = a4
ad:
	if a5 != 0 {
		goto c
	}
	g = 184
	h = 663
	goto b
C:
	if s != 1 {
		goto ae
	}
	aZ = Fn16138(m, f, 0)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aZ
	if aZ != 0 {
		goto c
	}
	g = 183
	h = 642
	goto b
z:
	if s != 1 {
		goto af
	}
	aX = Fn16859(m, f)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aX
	if aX != 0 {
		goto c
	}
	g = 180
	h = 631
	goto b
y:
	if s != 1 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = 0
	c3 = Fn16861(m, b+468, c+4)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 != 0 {
		goto c
	}
	g = 176
	h = 617
	goto b
B:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cW == 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn15027(m, 8981327, 603, 8809523)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aU = 0
	Fn15028(m, 13, 182, aU, aU)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto d
ag:
	Fn15026(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn15027(m, 8981327, 610, 8809523)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aV = 0
	Fn15028(m, 13, 190, aV, aV)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto d
af:
	Fn15026(m)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Fn15027(m, 8981327, 625, 8809523)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aW = 0
	Fn15028(m, 13, 185, aW, aW)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto d
ae:
	Fn15026(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn15027(m, 8981327, 638, 8809523)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	aY = 0
	Fn15028(m, 13, 191, aY, aY)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto d
X:
	Fn15026(m)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn15027(m, 8981327, 650, 8809523)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	a0 = 0
	Fn15028(m, 13, 193, a0, a0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto d
Y:
	g = a1
	h = 654
	goto b
Z:
	g = a1
	h = 658
	goto b
aa:
	dn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if dn == 23 {
		goto ah
	}
	a3 = 0
ai:
	a4 = a3
	goto ac
ab:
	dl = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if dl == 24 {
		goto aj
	}
	a2 = 0
ak:
	a5 = a2
	goto ad
aj:
	dm = Fn14589(m, 0, F)
	a = m.M
	a2 = dm
	goto ak
ah:
	do = Fn14589(m, 0, F)
	a = m.M
	a3 = do
	goto ai
m:
	if uint32(d) <= 30 {
		goto al
	}
	a8 = 0
am:
	dt = Fn14115(m, c+4, f, -1, a7, a8)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if 0 < dt {
		goto c
	}
	g = 524301
	h = 690
	goto b
W:
	a7 = 4096
	goto m
al:
	ds = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[79])))
	a8 = ds
	goto am
T:
	Fn15026(m)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	Fn15027(m, 8981327, 699, 8809523)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	a9 = 0
	Fn15028(m, 13, 524301, a9, a9)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto d
n:
	if d != 3 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = 0 | dL&-16 | 8
	goto c
an:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dH)+8)) = ba
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+468))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = d
	goto n
U:
	dA = Fn14148(m, Q, f, -1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		goto n
	}
	g = 524301
	h = 713
	goto b
V:
	ba = Fn15928(m, f, b+468)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if ba != 0 {
		goto an
	}
	g = 178
	h = 705
	goto b
l:
	Fn15026(m)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn15027(m, 8981327, 725, 8809523)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bb = 0
	Fn15028(m, 13, 175, bb, bb)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto d
F:
	dR = Fn14188(m, r, b+468, 23330648)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	al = dR
	goto G
H:
	l = 0
	n = z
	goto e
k:
	R = Fn14222(m, t, b+40)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	Fn14223(m, t)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if be == 0 {
		x = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = be
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if d7 == -1 {
		goto ao
	}
	an = Fn14142(m, b+468, b+28, b+24, b+20, R)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if an&128 != 0 {
		goto o
	}
	if an&1 != 0 {
		goto ap
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bg = an & 32
	B = d9
aq:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+468))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ao = 0
	bh = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if B < ao {
		goto ar
	}
	bi = 1
	if 31 <= bh {
		goto as
	}
	bn = bi
at:
	bo = bn + 1
	if uint32(B) < 128 {
		ap = bo
		goto au
	}
	bp = bo
	bq = B
av:
	br = bp + 1
	bs = int32(uint32(bq) >> 8)
	if bs != 0 {
		bp = br
		bq = bs
		goto av
	}
	ap = br
au:
	if B^2147483647 <= ap {
		goto aw
	}
	bt = B + ap
ax:
	aq = bt
ay:
	if aq == -1 {
		ag = ao
		ah = ao
		goto j
	}
	ar = aq
	as = R - ea + eb
	at = bg
az:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if bu <= 0 {
		av = ar
		goto aA
	}
	bv = 0
	G = b + 44 + bu*20
	bw = bv
	bx = ar
aB:
	ec = *(*int32)(unsafe.Add(a, uint32(G+12)))
	C = ec + bx
	*(*int32)(unsafe.Add(a, uint32(G+16))) = C
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if C < 0 {
		goto aC
	}
	bz = 1
	if 31 <= by {
		goto aD
	}
	bE = bz
aE:
	bF = bE + 1
	if uint32(C) < 128 {
		au = bF
		goto aF
	}
	bG = bF
	bH = C
aG:
	bI = bG + 1
	bJ = int32(uint32(bH) >> 8)
	if bJ != 0 {
		bG = bI
		bH = bJ
		goto aG
	}
	au = bI
aF:
	if C^2147483647 <= au {
		goto aH
	}
	bK = C + au
aI:
	S = bK
aJ:
	if S == -1 {
		goto aK
	}
	bL = bw + 1
	ed = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if bL < ed {
		G = G - 20
		bw = bL
		bx = S
		goto aB
	}
	av = S
aA:
	T = Fn15905(m, av, 8981327, 205)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if T == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	ef = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if 0 < ef {
		goto aL
	}
aM:
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p != -1 {
		goto aN
	}
aO:
	if as != 0 {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	eG = Fn14221(m, 0, b+32, av)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ag = T
	ah = eG
j:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn15908(m, eI, 8981327, 243)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	Fn15908(m, ag, 8981327, 244)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	x = ah
	goto f
o:
	cC = 0
	ag = cC
	ah = cC
	goto j
ao:
	ar = R
	as = R
	at = 0
	goto az
ap:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bf
	bg = 2
	B = bf
	goto aq
ar:
	aq = -1
	goto ay
as:
	bj = bh
	bk = bi
aR:
	bl = bk + 1
	bm = int32(uint32(bj) >> 7)
	if bm != 0 {
		bj = bm
		bk = bl
		goto aR
	}
	bn = bl
	goto at
aw:
	bt = -1
	goto ax
aK:
	ag = 0
	ah = bv
	goto j
aC:
	S = -1
	goto aJ
aD:
	bA = by
	bB = bz
aS:
	bC = bB + 1
	bD = int32(uint32(bA) >> 7)
	if bD != 0 {
		bA = bD
		bB = bC
		goto aS
	}
	bE = bC
	goto aE
aH:
	bK = -1
	goto aI
aL:
	bM = 0
	u = b - -64
aT:
	U = b + 36
	bN = *(*int32)(unsafe.Add(a, uint32(u+8)))
	H = *(*int32)(unsafe.Add(a, uint32(u+16)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	eg = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if bN != 0 {
		goto aU
	}
	bO = 0
aV:
	bP = eg&192 | bO
	I = *(*int32)(unsafe.Add(a, uint32(U)))
	if D <= 30 {
		goto aW
	}
	ei = bP | 31
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ei)
	bQ = -1
	bR = D
aX:
	v = bQ + 1
	bS = int32(uint32(bR) >> 7)
	if bS != 0 {
		bQ = v
		bR = bS
		goto aX
	}
	aw = v + I
	ej = D & 127
	*(*uint8)(unsafe.Add(a, uint32(aw+1))) = uint8(ej)
	if v == 0 {
		goto p
	}
	bT = v & 3
	if bT != 0 {
		goto aY
	}
	bW = D
	bX = v
aZ:
	if uint32(v) < 4 {
		goto p
	}
	J = bW
	V = bX - 3
a0:
	W = V + I
	X = 128
	el = int32(uint32(J)>>14) | X
	*(*uint8)(unsafe.Add(a, uint32(W+2))) = uint8(el)
	bY = 3
	em = int32(uint32(J)>>7) | X
	*(*uint8)(unsafe.Add(a, uint32(W+bY))) = uint8(em)
	en = int32(uint32(J)>>21) | X
	*(*uint8)(unsafe.Add(a, uint32(W+1))) = uint8(en)
	bZ = int32(uint32(J) >> 28)
	eo = bZ | X
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(eo)
	b0 = 4
	if b0 < V+bY {
		J = bZ
		V = V - b0
		goto a0
	}
p:
	j = aw + 2
a1:
	if bN == 2 {
		goto a2
	}
	if 128 <= H {
		goto a3
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(U))) = j + 1
q:
	er = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if er != 0 {
		goto a4
	}
a5:
	cc = bM + 1
	et = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if cc < et {
		bM = cc
		u = u + 20
		goto aT
	}
	goto aM
aU:
	bO = 32
	goto aV
aW:
	eh = bP | D&31
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(eh)
	j = I + 1
	goto a1
aY:
	bU = 0
	bV = D
	ax = bU
a6:
	ay = int32(uint32(bV) >> 7)
	ek = ay | 128
	*(*uint8)(unsafe.Add(a, uint32(ax+aw))) = uint8(ek)
	az = ax - 1
	if bU-bT != az {
		bV = ay
		ax = az
		goto a6
	}
	bW = ay
	bX = v + az
	goto aZ
a2:
	ep = 128
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ep)
	*(*int32)(unsafe.Add(a, uint32(U))) = j + 1
	goto q
a3:
	b1 = 0
	aA = 1
	b2 = H
a7:
	b3 = 1
	o = b1 + b3
	b4 = int32(uint32(b2) >> 8)
	if b4 != 0 {
		b1 = o
		aA = aA + b3
		b2 = b4
		goto a7
	}
	eq = o | 128
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(eq)
	if o&3 != 0 {
		goto a8
	}
	b7 = H
	b8 = o
a9:
	if 3 <= uint32(o-1) {
		goto ba
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(U))) = o + j + 1
	goto q
a8:
	b5 = 0
	aB = H
	aC = b5
bc:
	*(*uint8)(unsafe.Add(a, uint32(aC+(o+j)))) = uint8(aB)
	b6 = int32(uint32(aB) >> 8)
	aD = aC - 1
	if b5-aA&3 != aD {
		aB = b6
		aC = aD
		goto bc
	}
	b7 = b6
	b8 = o + aD
	goto a9
ba:
	Y = b7
	Z = b8 - 3
bd:
	b9 = 8
	*(*int32)(unsafe.Add(a, uint32(Z+j))) = int32(uint32((Y^base.I32_rotr(Y, int32(16)))&-16711936)>>(uint(b9)%32)) ^ base.I32_rotr(Y, b9)
	ca = 4
	if ca < Z+3 {
		Y = 0
		Z = Z - ca
		goto bd
	}
	goto bb
a4:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb + 1
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(es)
	goto a5
aN:
	aa = b + 36
	cd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cd != 0 {
		goto be
	}
	ce = 32
bf:
	if p&-2 == 16 {
		goto bg
	}
	aE = at
bh:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aE != 0 {
		goto bi
	}
	cf = 0
bj:
	cg = cd&192 | cf
	L = *(*int32)(unsafe.Add(a, uint32(aa)))
	if p <= 30 {
		goto bk
	}
	ev = cg | 31
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ev)
	ch = -1
	ci = p
bl:
	w = ch + 1
	cj = int32(uint32(ci) >> 7)
	if cj != 0 {
		ch = w
		ci = cj
		goto bl
	}
	aF = w + L
	ew = p & 127
	*(*uint8)(unsafe.Add(a, uint32(aF+1))) = uint8(ew)
	if w == 0 {
		goto r
	}
	ck = w & 3
	if ck != 0 {
		goto bm
	}
	cn = p
	co = w
bn:
	if uint32(w) < 4 {
		goto r
	}
	N = cn
	ab = co - 3
bo:
	ac = ab + L
	ad = 128
	ey = int32(uint32(N)>>14) | ad
	*(*uint8)(unsafe.Add(a, uint32(ac+2))) = uint8(ey)
	cp = 3
	ez = int32(uint32(N)>>7) | ad
	*(*uint8)(unsafe.Add(a, uint32(ac+cp))) = uint8(ez)
	eA = int32(uint32(N)>>21) | ad
	*(*uint8)(unsafe.Add(a, uint32(ac+1))) = uint8(eA)
	cq = int32(uint32(N) >> 28)
	eB = cq | ad
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(eB)
	cr = 4
	if cr < ab+cp {
		N = cq
		ab = ab - cr
		goto bo
	}
r:
	k = aF + 2
bp:
	if aE == 2 {
		goto bq
	}
	if 128 <= K {
		goto br
	}
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(aa))) = k + 1
s:
	goto aO
be:
	ce = at
	goto bf
bg:
	aE = ce
	goto bh
bi:
	cf = 32
	goto bj
bk:
	eu = cg | p&31
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(eu)
	k = L + 1
	goto bp
bm:
	cl = 0
	cm = p
	aG = cl
bs:
	aH = int32(uint32(cm) >> 7)
	ex = aH | 128
	*(*uint8)(unsafe.Add(a, uint32(aG+aF))) = uint8(ex)
	aI = aG - 1
	if cl-ck != aI {
		cm = aH
		aG = aI
		goto bs
	}
	cn = aH
	co = w + aI
	goto bn
bq:
	eC = 128
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(eC)
	*(*int32)(unsafe.Add(a, uint32(aa))) = k + 1
	goto s
br:
	cs = 0
	aJ = 1
	ct = K
bt:
	cu = 1
	q = cs + cu
	cv = int32(uint32(ct) >> 8)
	if cv != 0 {
		cs = q
		aJ = aJ + cu
		ct = cv
		goto bt
	}
	eD = q | 128
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(eD)
	if q&3 != 0 {
		goto bu
	}
	cy = K
	cz = q
bv:
	if 3 <= uint32(q-1) {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(aa))) = q + k + 1
	goto s
bu:
	cw = 0
	aK = K
	aL = cw
by:
	*(*uint8)(unsafe.Add(a, uint32(aL+(q+k)))) = uint8(aK)
	cx = int32(uint32(aK) >> 8)
	aM = aL - 1
	if cw-aJ&3 != aM {
		aK = cx
		aL = aM
		goto by
	}
	cy = cx
	cz = q + aM
	goto bv
bw:
	ae = cy
	af = cz - 3
bz:
	cA = 8
	*(*int32)(unsafe.Add(a, uint32(af+k))) = int32(uint32((ae^base.I32_rotr(ae, int32(16)))&-16711936)>>(uint(cA)%32)) ^ base.I32_rotr(ae, cA)
	cB = 4
	if cB < af+3 {
		ae = 0
		af = af - cB
		goto bz
	}
	goto bx
aP:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+468))
	base.MemoryCopy(m, eE, eF, as)
	goto aQ
}
func Fn16053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, bi, c, B, ab, bj, bk, bl, ac, bm, ad, ae, af, bn, bo, C int32
	var bp, bq, br, ag, bs, bt, bu, ah, D, bv, f, o, ai, E, bw, F int32
	var aj, G, H, bx, ak, by, al, j, I, p, J, am, bz, bA, an, bB int32
	var ao, ap, g, bC, bD, aq, bE, ar, bF, bG, as, bH, K, bI, at, bJ int32
	var au, av, aw, bK, bL, bM, ax, k, ay, q, r, h, az, bN, bO, aA int32
	var bP, bQ, aB, bR, bS, bT, aC, bU, bV, L, i, bW, bX, bY, N, O int32
	var bZ, b0, aD, aE, b1, b2, b3, aF, b4, b5, b6, b7, aG, P, b8, b9 int32
	var ca, cb, cc, aH, cd, ce, cf, cg, ch, ci, aI, Q, b, s, aJ, t int32
	var cj, aK, ck, cl, cm, cn, co, cp, cq, cr, cs, aL, aM, aN, R, aO int32
	var aP, S, u, e, ct, cu, aQ, aR, aS, aT, aU, aV, v, T, aW, aX int32
	var aY, aZ, a0, a1, a2, cv, cw, a3, U, a4, a5, a6, cx, cy, cz, V int32
	var cA, cB, cC, a7, cD, cE, cF, W, cG, cH, w, cI, a8, cJ, cK, cL int32
	var a9, cM, cN, cO, cP, cQ, X, cR, cS, cT, cU, Y, cV, cW, x, ba int32
	var cX, bb, cY, cZ, c0, bc, bd, c1, Z, l, be, aa, y, c2, c3, c4 int32
	var n, c5, c6, c7, c8, bf, bg, z, c9, da, db, dc, bh, d int32
	var dd, de, df int64
	_ = cB
	A = 0
	bi = m.G0
	c = bi - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = -1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if B == A {
		goto z
	}
	W = l1
A:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cG == 0 {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = Fn15829(m, cH, 5)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if w != 0 {
		goto B
	}
	a9 = 0
C:
	if a9 != 0 {
		goto k
	}
	d = -1
b:
	m.G0 = c + 48
	return d
d:
	d = -1
	goto b
z:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ab
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bj&1 != 0 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ad != 0 {
		aH = ad
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 0 {
		aG = ae
		goto m
	}
	af = Fn14727(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = af
	if af == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = Fn15829(m, bo, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if C == 0 {
		goto E
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if base.B2i32(bu == 1) == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ah != 0 {
		goto F
	}
	f = 0
	o = 9051274
	Fn27800(m)
	a = m.M
	ai = Fn28014(m, o, 61)
	a = m.M
	if o == ai {
		goto G
	}
	E = ai - o
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[80]))))
	if bw != 0 {
		j = f
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[81]))
	if F == 0 {
		j = f
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if aj == 0 {
		j = f
		goto e
	}
	G = aj
	H = F + 4
H:
	bx = Fn28025(m, o, G, E)
	a = m.M
	if bx == 0 {
		goto I
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if al != 0 {
		G = al
		H = H + 4
		goto H
	}
	j = f
e:
	I = j
K:
	if I != 0 {
		p = I
		J = f
		goto n
	}
	p = 8547351
	J = f
n:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if am == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 2
M:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ao != 0 {
		q = 0
		r = ao
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto N
	}
	if ap != 0 {
		K = ap
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if ar != 0 {
		K = ar
		goto p
	}
	Fn15026(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn15027(m, 8988570, 274, 8824027)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	as = 0
	Fn15028(m, 37, 111, as, as)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	k = 0
q:
	if k != 0 {
		q = k
		r = k
		goto o
	}
	ay = 0
	N = ay
	O = ay
r:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn14728(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aD = N
	aE = O
O:
	Fn15908(m, aE, 8986368, 1025)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn15908(m, aD, 8986368, 1026)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn15908(m, J, 8986368, 1027)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aF != 0 {
		aG = aF
		goto m
	}
	Fn15026(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15027(m, 8986368, 1032, 8474177)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	Fn15028(m, 15, 524325, 8560547, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = -1
	goto b
D:
	Fn15026(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn15027(m, 8986368, 965, 8474177)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ac = 0
	Fn15028(m, 15, 786691, ac, ac)
	a = m.M
	bm = m.ExcPending
	if bm == 0 {
		goto d
	}
a:
	return 0
l:
	cd = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 23472800, c+44, c+40)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		goto P
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aI
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = Q
	if Q == 0 {
		goto f
	}
	b = Q
	s = 0
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aJ - 1024 {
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
	case 8:
		goto Y
	default:
	}
	if aJ != 0 {
		aL = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b
	if s == 0 {
		goto f
	}
	t = m.T0[s].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if aK != 0 {
		goto Z
	}
	S = 0
aa:
	u = S + 2
	e = Fn15811(m, u, 8, 8986368, 1127)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	if e == 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cu
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ << 23 & 2139095040
	if S == -1 {
		goto t
	}
	if 3 <= uint32(u) {
		goto ab
	}
	a1 = 1
ac:
	a2 = a1 << 3
	df = *(*int64)(unsafe.Add(a, uint32(a2+t-8)))
	*(*int64)(unsafe.Add(a, uint32(e+a2))) = df
t:
	cv = Fn15009(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto ad
	}
f:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cF = cE | 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cF)
	W = 0
	goto A
m:
	P = Fn14730(m, aG, 8474172)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = P
	if P != 0 {
		aH = P
		goto l
	}
	Fn15026(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn15027(m, 8986368, 1044, 8474177)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cb
	Fn15028(m, 15, 524556, 8652313, c+16)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	d = -1
	goto b
E:
	Fn15026(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn15027(m, 8986368, 335, 8806453)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 15, 786691, ag, ag)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	d = -1
	goto b
F:
	D = Fn15919(m, ah, 8986368, 995)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if D == 0 {
		goto d
	}
	p = D
	J = D
	goto n
G:
	I = 0
	goto K
ae:
	j = ak + 1
	goto e
I:
	ak = G + E
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if by == 61 {
		goto ae
	}
	goto J
L:
	Fn15026(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn15027(m, 8988570, 190, 8703783)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	an = 0
	Fn15028(m, 37, 786690, an, an)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto M
o:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto af
	}
	az = 0
ag:
	if az == 0 {
		goto ah
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if bQ&1 != 0 {
		L = A
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if aB != 0 {
		goto ai
	}
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(bT)+24))
	if aC == 0 {
		L = A
		goto u
	}
	bU = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, h, r, p)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	L = bU
u:
	i = L
v:
	if i == 0 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bX = Fn14729(m, bW, i)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		aD = q
		aE = i
		goto O
	}
	N = q
	O = i
	goto r
N:
	Fn15026(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn15027(m, 8988570, 268, 8824027)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aq = 0
	Fn15028(m, 37, 786690, aq, aq)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	k = 0
	goto q
p:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if bI&1 != 0 {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if at == 0 {
		goto ak
	}
	av = at
al:
	aw = m.T0[av].(func(*base.Module, int32, int32) int32)(m, g, K)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aw != 0 {
		ax = aw
		goto am
	}
w:
	bL = Fn15919(m, K, 8988570, 284)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ax = bL
am:
	k = ax
	goto q
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(bJ)+20))
	if au == 0 {
		goto w
	}
	av = au
	goto al
af:
	az = h
	goto ag
ah:
	Fn15026(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn15027(m, 8988570, 251, 8844352)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aA = 0
	Fn15028(m, 37, 786690, aA, aA)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	i = 0
	goto v
ai:
	bR = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, h, r, p)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	i = bR
	goto v
aj:
	N = q
	O = 0
	goto r
P:
	Fn15026(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15027(m, 8986368, 1060, 8474177)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ch
	Fn15028(m, 15, 786693, 8560547, c+32)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	d = -1
	goto b
Z:
	aM = aK
	aN = 0
	R = t + 8
an:
	if 8388607 < uint32(aM) {
		goto d
	}
	aO = aN + 1
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	if aP != 0 {
		aM = aP
		aN = aO
		R = R + 8
		goto an
	}
	S = aO
	goto aa
s:
	b = b + 8
	s = aL
	goto c
V:
	cs = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aL = cs
	goto s
U:
	cr = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cr
	b = b + 8
	goto c
T:
	cq = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cq
	b = b + 8
	goto c
W:
	cp = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cp
	b = b + 8
	goto c
Y:
	co = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = co
	b = b + 8
	goto c
X:
	cn = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cn
	b = b + 8
	goto c
S:
	cm = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cm
	b = b + 8
	goto c
R:
	cl = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cl
	b = b + 8
	goto c
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ck
	b = b + 8
	goto c
ab:
	aR = 2
	if uint32(u) <= uint32(aR) {
		goto ao
	}
	aS = u
ap:
	aT = 1
	aU = aS - aT
	aV = 0
	v = aV
	T = aV
aq:
	aW = e + v
	aX = 8
	aY = v + t
	dd = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aW+aX))) = dd
	aZ = 16
	de = *(*int64)(unsafe.Add(a, uint32(aY+aX)))
	*(*int64)(unsafe.Add(a, uint32(aW+aZ))) = de
	a0 = T + 2
	if aU&-2 != a0 {
		v = v + aZ
		T = a0
		goto aq
	}
	if aU&aT == 0 {
		goto t
	}
	a1 = T + 3
	goto ac
ao:
	aS = aR
	goto ap
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 != 0 {
		goto ar
	}
as:
	cx = *(*int32)(unsafe.Add(a, _consts[82]))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cy == 1 {
		goto at
	}
au:
	goto f
ar:
	U = e
	a4 = a3
av:
	*(*int32)(unsafe.Add(a, uint32(U))) = a4 | aQ<<23&2139095040
	a5 = U + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 != 0 {
		U = a5
		a4 = a6
		goto av
	}
	goto as
at:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if cz != 0 {
		goto aw
	}
ax:
	goto au
aw:
	V = e
ay:
	cA = *(*int32)(unsafe.Add(a, _consts[83]))
	cB = Fn15803(m, cA, V)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a7 = V + 8
	cD = *(*int32)(unsafe.Add(a, uint32(a7)))
	if cD != 0 {
		V = a7
		goto ay
	}
	goto ax
k:
	if l2 == 0 {
		goto g
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if cM&1 == 0 {
		goto g
	}
	cN = Fn16031(m, l0, 1)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		goto g
	}
	d = -1
	goto b
B:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if a8 == 0 {
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cJ != 0 {
		goto h
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cL = Fn28015(m, a8, cK)
	a = m.M
	if cL != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l0
h:
	a9 = 1
	goto C
g:
	if W == 0 {
		goto x
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if base.B2i32(cQ == 1) == 0 {
		goto az
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cU == 1 {
		goto x
	}
	Y = -1
	if l2 == 0 {
		d = Y
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if cV&1 == 0 {
		d = Y
		goto b
	}
	Fn16032(m, l0, 1)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	d = Y
	goto b
x:
	x = 0
	ba = l0 + 16
	cX = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = cX + 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	*(*int32)(unsafe.Add(a, uint32(c+36))) = bb
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	cZ = cY | 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cZ)
	if B == 0 {
		z = x
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if c0 != 1 {
		z = x
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if bd == 0 {
		goto aA
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	Z = c1
aB:
	if Z <= 0 {
		z = x
		goto i
	}
	l = x
	be = 1
aC:
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	y = 0
	if aa == y {
		n = y
		goto j
	}
	if l < 0 {
		n = y
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if c2 <= l {
		n = y
		goto j
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+l<<2)))
	n = c4
j:
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c7 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, l0, c5)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bf = c7 & be
	bg = l + 1
	if Z != bg {
		l = bg
		be = bf
		goto aC
	}
	z = base.B2i32(bf == 0)
i:
	if W == 0 {
		goto y
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if c9 != 1 {
		goto y
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn15001(m, da)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
y:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if z != 0 {
		goto aD
	}
	bh = dc
aE:
	d = bh
	goto b
az:
	X = -1
	if l2 == 0 {
		d = X
		goto b
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if cR&1 == 0 {
		d = X
		goto b
	}
	Fn16032(m, l0, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	d = X
	goto b
aA:
	Z = -1
	goto aB
aD:
	bh = -1
	goto aE
}
func Fn17637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, a0, T, ax, e, c, p, q, r, s, t, u, v, y, z, A int32
	var B, w, x, C, D, E, F, G, a1, a2, Y, a3, ay, az, a4, Z int32
	var a5, a6, a7, aA, aB, aC, a8, aa, a9, ba, bb, bc, bd, R, be, bf int32
	var bg, H, I, J, K, L, N, O, f, g, h, i, P, Q, j, k int32
	var l, n, o, aD, aE, bh, bi, bj, bk, bl, ab, bm, bn, bo, bp, bq int32
	var br, ac, bs, aF, aG, bt, bu, bv, bw, ad, bx, by, U, bz, bA, aH int32
	var bB, bC, bD, bE, bF, aI, bG, bH, bI, bJ, ae, bK, bL, bM, bN, bO int32
	var af, bP, bQ, V, bR, bS, aJ, bT, bU, bV, bW, bX, aK, bY, bZ, b0 int32
	var b1, ag, b2, b3, b4, b5, b6, ah, b7, b8, b9, ca, cb, cc, ai, cd int32
	var ce, aL, cf, cg, aj, ch, ci, aM, cj, ck, ak, cl, aN, cm, cn, co int32
	var cp, al, cq, W, aO, cr, aP, aQ, cs, aR, am, ct, cu, cv, cw, cx int32
	var an, X, ao, cy, S, aS, cz, ap, aT, cA, aq, aU, cB, ar, aV, cC int32
	var as, aW, cD, at, aX, cE, au, aY, cF, av, aZ, cG, cH, aw, cI, cJ int32
	var cK, b int32
	d = 0
	a0 = m.G0
	T = a0 - 16
	m.G0 = T
	if l0 == d {
		b = d
		goto b
	}
	if l1 == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax == 0 {
		goto g
	}
	e = l1
	c = ax
	p = d
	q = d
	r = d
	s = d
	t = d
	u = d
	v = d
	y = d
	z = d
	A = d
	B = d
	w = d
	x = d
	C = d
	D = d
	E = d
	F = d
	G = d
u:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch a1 - 105 {
	case 0:
		goto v
	default:
		H = p
		I = q
		J = r
		K = s
		L = t
		N = u
		O = v
		f = y
		g = z
		h = A
		i = B
		P = w
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = G
	case 2:
		goto w
	case 11:
		goto x
	case 12:
		goto y
	}
c:
	aD = e + 20
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE != 0 {
		e = aD
		c = aE
		p = H
		q = I
		r = J
		s = K
		t = L
		u = N
		v = O
		y = f
		z = g
		A = h
		B = i
		w = P
		x = Q
		C = j
		D = k
		E = l
		F = n
		G = o
		goto u
	}
	if k == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bi = Fn15981(m, k, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn15027(m, 8981818, 172, 8530530)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ab = 0
	Fn15028(m, 57, 104, ab, ab)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	b = ab
b:
	m.G0 = T + 16
	return b
g:
	b = 1
	goto b
d:
	H = p
	I = q
	J = r
	K = s
	L = t
	N = u
	O = v
	f = y
	g = z
	h = A
	i = B
	P = w
	Q = x
	j = C
	k = D
	l = E
	n = F
	o = G
	goto c
e:
	Fn15026(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn15027(m, 8966982, R, 8613533)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	Fn15028(m, 57, 252, 8909657, T)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	b = 0
	goto b
y:
	bd = Fn28015(m, 8426937, c+1)
	a = m.M
	if bd != 0 {
		goto d
	}
	if q == 0 {
		H = p
		I = e
		J = r
		K = s
		L = t
		N = u
		O = v
		f = y
		g = z
		h = A
		i = e
		P = w
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = G
		goto c
	}
	R = 194
	goto e
x:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch a6 - 97 {
	case 0:
		goto z
	default:
		H = p
		I = q
		J = r
		K = s
		L = t
		N = u
		O = v
		f = y
		g = z
		h = A
		i = B
		P = w
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = G
		goto c
	case 11:
		goto A
	}
w:
	a5 = Fn28015(m, 8686215, c+1)
	a = m.M
	if a5 != 0 {
		goto d
	}
	if u == 0 {
		H = p
		I = q
		J = r
		K = s
		L = t
		N = e
		O = v
		f = y
		g = z
		h = A
		i = B
		P = w
		Q = x
		j = C
		k = D
		l = e
		n = F
		o = G
		goto c
	}
	R = 117
	goto e
v:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if a2 != 118 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Y != 0 {
		goto B
	}
	if v == 0 {
		H = p
		I = q
		J = r
		K = s
		L = t
		N = u
		O = e
		f = e
		g = z
		h = A
		i = B
		P = w
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = G
		goto c
	}
	R = 105
	goto e
B:
	if Y != 108 {
		goto C
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ay != 101 {
		goto D
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if az != 110 {
		goto E
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	Z = a4
i:
	if Z != 0 {
		goto d
	}
	if x == 0 {
		H = p
		I = q
		J = r
		K = s
		L = t
		N = u
		O = v
		f = y
		g = z
		h = A
		i = B
		P = w
		Q = e
		j = C
		k = e
		l = E
		n = F
		o = G
		goto c
	}
	R = 96
	goto e
C:
	if Y != 45 {
		goto d
	}
	a3 = Fn28015(m, 8908870, c+3)
	a = m.M
	if a3 != 0 {
		goto d
	}
	if p == 0 {
		H = e
		I = q
		J = r
		K = s
		L = t
		N = u
		O = v
		f = y
		g = z
		h = A
		i = B
		P = w
		Q = x
		j = e
		k = D
		l = E
		n = F
		o = G
		goto c
	}
	R = 85
	goto e
D:
	Z = 101 - ay
	goto i
E:
	Z = 110 - az
	goto i
A:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if a9 != 115 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	switch ba - 97 {
	case 0:
		goto F
	default:
		H = p
		I = q
		J = r
		K = s
		L = t
		N = u
		O = v
		f = y
		g = z
		h = A
		i = B
		P = w
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = G
		goto c
	case 8:
		goto G
	}
z:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if a7 != 103 {
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if aA != 0 {
		goto H
	}
	if t == 0 {
		H = p
		I = q
		J = r
		K = s
		L = e
		N = u
		O = v
		f = y
		g = e
		h = A
		i = B
		P = w
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = G
		goto c
	}
	R = 149
	goto e
H:
	if aA != 108 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aB != 101 {
		goto I
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aC != 110 {
		goto J
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	aa = a8
j:
	if aa != 0 {
		goto d
	}
	if w == 0 {
		H = p
		I = q
		J = r
		K = s
		L = t
		N = u
		O = v
		f = y
		g = z
		h = A
		i = B
		P = e
		Q = x
		j = C
		k = D
		l = E
		n = e
		o = G
		goto c
	}
	R = 140
	goto e
I:
	aa = 101 - aB
	goto j
J:
	aa = 110 - aC
	goto j
G:
	bc = Fn28015(m, 8688127, c+4)
	a = m.M
	if bc != 0 {
		goto d
	}
	if r == 0 {
		H = p
		I = q
		J = e
		K = s
		L = t
		N = u
		O = v
		f = y
		g = z
		h = e
		i = B
		P = w
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = G
		goto c
	}
	R = 180
	goto e
F:
	bb = Fn28015(m, 8938072, c+4)
	a = m.M
	if bb != 0 {
		goto d
	}
	if s == 0 {
		H = p
		I = q
		J = r
		K = e
		L = t
		N = u
		O = v
		f = y
		g = z
		h = A
		i = B
		P = w
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = e
		goto c
	}
	R = 169
	goto e
a:
	return 0
h:
	if l == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bo = Fn15981(m, l, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto k
	}
	Fn15026(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn15027(m, 8981818, 177, 8530530)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ac = 0
	Fn15028(m, 57, 104, ac, ac)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	b = ac
	goto b
k:
	if n == 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aF == -1 {
		goto K
	}
	aG = aF
L:
	bt = Fn15981(m, n, aG)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto l
	}
	Fn15026(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15027(m, 8981818, 185, 8530530)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 57, 104, ad, ad)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	b = ad
	goto b
l:
	if f == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if by == 0 {
		goto M
	}
N:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bG == 0 {
		goto n
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aI) <= uint32(bH) {
		goto n
	}
	Fn15026(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn15027(m, 8981818, 198, 8530530)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ae = 0
	Fn15028(m, 57, 109, ae, ae)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	b = ae
	goto b
K:
	aG = 16
	goto L
m:
	if i == 0 {
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bQ == 0 {
		goto O
	}
P:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bY == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(aK) <= uint32(bZ) {
		goto p
	}
	Fn15026(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15027(m, 8981818, 210, 8530530)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 57, 109, ag, ag)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b = ag
	goto b
M:
	U = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bz != -1 {
		b = U
		goto b
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if bA&1 == 0 {
		b = U
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aH < 12 {
		b = U
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	bC = Fn16360(m, bB, l0+53, aH, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC <= 0 {
		b = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	bF = bE | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bF)
	goto N
n:
	bL = Fn16011(m, f, l0+53, aI)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto m
	}
	Fn15026(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn15027(m, 8981818, 202, 8530530)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	af = 0
	Fn15028(m, 57, 104, af, af)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	b = af
	goto b
o:
	if o == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b9 = Fn15981(m, o, b8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto q
	}
	Fn15026(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15027(m, 8981818, 220, 8530530)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 57, 104, ai, ai)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	b = ai
	goto b
O:
	V = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bR != -1 {
		b = V
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if bS&1 == 0 {
		b = V
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ < 12 {
		b = V
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	bU = Fn16360(m, bT, l0+53, aJ, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU <= 0 {
		b = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	bX = bW | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bX)
	goto P
p:
	b3 = Fn16011(m, i, l0+53, aK)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 != 0 {
		goto o
	}
	Fn15026(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn15027(m, 8981818, 214, 8530530)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	ah = 0
	Fn15028(m, 57, 104, ah, ah)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b = ah
	goto b
q:
	if g == 0 {
		goto r
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if ce&1 != 0 {
		goto Q
	}
R:
	Fn15026(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15027(m, 8981818, 226, 8530530)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aj = 0
	Fn15028(m, 57, 110, aj, aj)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	b = aj
	goto b
r:
	if h != 0 {
		goto S
	}
T:
	if j == 0 {
		goto g
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	cJ = Fn15981(m, j, int32(uint32(cI)>>3)&1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		goto g
	}
	b = 0
	goto b
U:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ci == 0 {
		aN = aL
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if 4294967279 < uint32(aM-17) {
		aN = aM
		goto s
	}
	Fn15026(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn15027(m, 8981818, 235, 8530530)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ak = 0
	Fn15028(m, 57, 110, ak, ak)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	b = ak
	goto b
Q:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aL != -1 {
		goto U
	}
	goto R
s:
	cm = Fn15996(m, g, l0+181, aN)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto r
	}
	Fn15026(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn15027(m, 8981818, 241, 8530530)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	al = 0
	Fn15028(m, 57, 104, al, al)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	b = al
	goto b
S:
	W = 0
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aO == W {
		b = W
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cr != 5 {
		b = W
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = 0
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	aR = 20
	if cs&aR != aR {
		aw = aQ
		goto t
	}
	am = l0 + 53
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cw = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, l0, am, ct)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		aw = aQ
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aP-1) < uint32(an) {
		goto V
	}
	X = an
W:
	if X != 0 {
		goto X
	}
Y:
	ao = 1
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = am + cy
	aS = S - ao
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	ap = cz + ao
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(ap)
	if ap&255 == ap {
		goto f
	}
	aT = S - 2
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aq = cA + 1
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aq)
	if aq&255 == aq {
		goto f
	}
	aU = S - 3
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	ar = cB + 1
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(ar)
	if ar&255 == ar {
		goto f
	}
	aV = S - 4
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	as = cC + 1
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(as)
	if as&255 == as {
		goto f
	}
	aW = S - 5
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	at = cD + 1
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(at)
	if at&255 == at {
		goto f
	}
	aX = S - 6
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	au = cE + 1
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(au)
	if au&255 == au {
		goto f
	}
	aY = S - 7
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	av = cF + 1
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(av)
	if av&255 == av {
		goto f
	}
	aZ = S - 8
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	cH = cG + 1
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cH)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	aw = ao
t:
	if aw == 0 {
		b = W
		goto b
	}
	goto T
V:
	X = aP
	goto W
X:
	base.MemoryCopy(m, aO, am+an-X, X)
	goto Y
}
func Fn17693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a7, a8, a9, ba, b, a0, aY, d, e, I, J, au, av, aw, ax, ay int32
	var az, K, aA, L, aB, aC, f, N, aD, aE, g, aF, h, aG, i, j int32
	var aH, aI, k, l, n, o, aJ, aK, p, q, r, s, aL, aM, O, t int32
	var u, aN, v, aO, w, aP, x, y, z, A, B, C, D, E, F, G int32
	var H, P, aQ, a1, Q, R, aR, S, T, aS, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, c, aT, ah, aU, ai, aV, aj, aW, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, a2, aX, a3, aZ, a4, a5, a6 int32
	if l2 != 0 {
		a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
		a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		b = l1
		a0 = l2
		aY = a7
		d = a8
		e = a9
		I = ba
		for {
			J = 16
			au = *(*int32)(unsafe.Add(a, uint32(b+J)))
			av = *(*int32)(unsafe.Add(a, uint32(b+32)))
			aw = *(*int32)(unsafe.Add(a, uint32(b+48)))
			ax = *(*int32)(unsafe.Add(a, uint32(b)))
			ay = *(*int32)(unsafe.Add(a, uint32(b+36)))
			az = *(*int32)(unsafe.Add(a, uint32(b+52)))
			K = 4
			aA = *(*int32)(unsafe.Add(a, uint32(b+K)))
			L = 20
			aB = *(*int32)(unsafe.Add(a, uint32(b+L)))
			aC = 7
			f = base.I32_rotl(ax+(aY+((e^I)&d^I))-680876936, aC) + d
			N = 12
			aD = *(*int32)(unsafe.Add(a, uint32(b+N)))
			aE = *(*int32)(unsafe.Add(a, uint32(b+8)))
			g = base.I32_rotl(I+aA+(f&(d^e)^e)-389564586, N) + f
			aF = 17
			h = base.I32_rotl(e+aE+(g&(f^d)^d)+606105819, aF) + g
			aG = 22
			i = base.I32_rotl(d+aD+(h&(f^g)^f)-1044525330, aG) + h
			j = base.I32_rotl(au+f+(i&(g^h)^g)-176418897, aC) + i
			aH = *(*int32)(unsafe.Add(a, uint32(b+28)))
			aI = *(*int32)(unsafe.Add(a, uint32(b+24)))
			k = base.I32_rotl(g+aB+(j&(i^h)^h)+1200080426, N) + j
			l = base.I32_rotl(aI+h+(k&(i^j)^i)-1473231341, aF) + k
			n = base.I32_rotl(aH+i+(l&(k^j)^j)-45705983, aG) + l
			o = base.I32_rotl(av+j+(n&(l^k)^k)+1770035416, aC) + n
			aJ = *(*int32)(unsafe.Add(a, uint32(b+44)))
			aK = *(*int32)(unsafe.Add(a, uint32(b+40)))
			p = base.I32_rotl(k+ay+(o&(l^n)^l)-1958414417, N) + o
			q = base.I32_rotl(aK+l+(p&(n^o)^n)-42063, aF) + p
			r = base.I32_rotl(aJ+n+(q&(p^o)^o)-1990404162, aG) + q
			s = base.I32_rotl(aw+o+(r&(p^q)^p)+1804603682, aC) + r
			aL = *(*int32)(unsafe.Add(a, uint32(b+60)))
			aM = *(*int32)(unsafe.Add(a, uint32(b+56)))
			O = base.I32_rotl(p+az+(s&(q^r)^q)-40341101, N) + s
			t = base.I32_rotl(aM+q+(O&(r^s)^r)-1502002290, aF) + O
			u = base.I32_rotl(aL+r+(t&(s^O)^s)+1236535329, aG) + t
			aN = 5
			v = base.I32_rotl(aA+s+((u^t)&O^t)-165796510, aN) + u
			aO = 9
			w = base.I32_rotl(O+aI+((u^v)&t^u)-1069501632, aO) + v
			aP = 14
			x = base.I32_rotl(t+aJ+((w^v)&u^v)+643717713, aP) + w
			y = base.I32_rotl(u+ax+((x^w)&v^w)-373897302, L) + x
			z = base.I32_rotl(aB+v+((y^x)&w^x)-701558691, aN) + y
			A = base.I32_rotl(w+aK+((y^z)&x^y)+38016083, aO) + z
			B = base.I32_rotl(x+aL+((A^z)&y^z)-660478335, aP) + A
			C = base.I32_rotl(y+au+((B^A)&z^A)-405537848, L) + B
			D = base.I32_rotl(ay+z+((C^B)&A^B)+568446438, aN) + C
			E = base.I32_rotl(A+aM+((C^D)&B^C)-1019803690, aO) + D
			F = base.I32_rotl(B+aD+((E^D)&C^D)-187363961, aP) + E
			G = base.I32_rotl(C+av+((F^E)&D^E)+1163531501, L) + F
			H = base.I32_rotl(az+D+((G^F)&E^F)-1444681467, aN) + G
			P = base.I32_rotl(E+aE+((G^H)&F^G)-51403784, aO) + H
			aQ = base.I32_rotl(F+aH+((P^H)&G^H)+1735328473, aP) + P
			a1 = aQ ^ P
			Q = base.I32_rotl(G+aw+(a1&H^P)-1926607734, L) + aQ
			R = base.I32_rotl(aB+H+(a1^Q)-378558, K) + Q
			aR = 11
			S = base.I32_rotl(P+av+(Q^aQ^R)-2022574463, aR) + R
			T = base.I32_rotl(aQ+aJ+(S^(Q^R))+1839030562, J) + S
			aS = 23
			U = base.I32_rotl(Q+aM+(S^R^T)-35309556, aS) + T
			V = base.I32_rotl(aA+R+(T^S^U)-1530992060, K) + U
			W = base.I32_rotl(S+au+(U^T^V)+1272893353, aR) + V
			X = base.I32_rotl(T+aH+(W^(U^V))-155497632, J) + W
			Y = base.I32_rotl(U+aK+(W^V^X)-1094730640, aS) + X
			Z = base.I32_rotl(az+V+(X^W^Y)+681279174, K) + Y
			aa = base.I32_rotl(W+ax+(Y^X^Z)-358537222, aR) + Z
			ab = base.I32_rotl(X+aD+(aa^(Y^Z))-722521979, J) + aa
			ac = base.I32_rotl(Y+aI+(aa^Z^ab)+76029189, aS) + ab
			ad = base.I32_rotl(ay+Z+(ab^aa^ac)-640364487, K) + ac
			ae = base.I32_rotl(aa+aw+(ac^ab^ad)-421815835, aR) + ad
			af = base.I32_rotl(ab+aL+(ac^ad^ae)+530742520, J) + ae
			ag = base.I32_rotl(ac+aE+(ae^ad^af)-995338651, aS) + af
			c = -1
			aT = 6
			ah = base.I32_rotl(ax+ad+(ag|(ae^c)^af)-198630844, aT) + ag
			aU = 10
			ai = base.I32_rotl(ae+aH+(ah|(af^c)^ag)+1126891415, aU) + ah
			aV = 15
			aj = base.I32_rotl(af+aM+(ai|(ag^c)^ah)-1416354905, aV) + ai
			aW = 21
			ak = base.I32_rotl(ag+aB+(aj|(ah^c)^ai)-57434055, aW) + aj
			al = base.I32_rotl(aw+ah+(ak|(ai^c)^aj)+1700485571, aT) + ak
			am = base.I32_rotl(ai+aD+(al|(aj^c)^ak)-1894986606, aU) + al
			an = base.I32_rotl(aj+aK+(am|(ak^c)^al)-1051523, aV) + am
			ao = base.I32_rotl(ak+aA+(an|(al^c)^am)-2054922799, aW) + an
			ap = base.I32_rotl(av+al+(ao|(am^c)^an)+1873313359, aT) + ao
			aq = base.I32_rotl(am+aL+(ap|(an^c)^ao)-30611744, aU) + ap
			ar = base.I32_rotl(an+aI+(aq|(ao^c)^ap)-1560198380, aV) + aq
			as = base.I32_rotl(ao+az+(ar|(ap^c)^aq)+1309151649, aW) + ar
			at = base.I32_rotl(au+ap+(as|(aq^c)^ar)-145523070, aT) + as
			a2 = aY + at
			*(*int32)(unsafe.Add(a, uint32(l0))) = a2
			aX = base.I32_rotl(aq+aJ+(at|(ar^c)^as)-1120210379, aU) + at
			a3 = aX + I
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a3
			aZ = base.I32_rotl(ar+aE+(aX|(as^c)^at)+718787259, aV) + aX
			a4 = aZ + e
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
			a5 = aZ + d + base.I32_rotl(as+ay+(aZ|(at^c)^aX)-343485551, aW)
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a5
			a6 = a0 - 1
			if a6 != 0 {
				b = b - -64
				a0 = a6
				aY = a2
				d = a5
				e = a4
				I = a3
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn20145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, w, ar, b, as, at, au, av, aw, I, ax, J, ay, az, K, aA int32
	var x, L, j, q, aB, aC, aD, aE, N, k, aF, aG, aH, O, P, Q int32
	var y, R, aI, aJ, aK, d, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, bd, l, be, z, bf, r, s, bg, bh, A, bi, bj, bk, S int32
	var bl, bm, c, bn, B, T, U, i, V, W, C, bo, bp, bq, br, bs int32
	var X, bt, Y, bu, Z, aa, n, bv, ab, bw, D, ac, bx, by, bz, E int32
	var ad, F, bA, ae, af, bB, bC, ag, bD, bE, bF, ah, ai, G, aj, bG int32
	var ak, bH, bI, bJ, H, al, bK, bL, bM, bN, bO, bP, am, bQ, t, bR int32
	var bS, bT, bU, h, an, bV, f, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, u, v, cg, ch, ci int32
	var g, ao, e, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, ap, cB, aq, cC, o, cD int32
	_, _, _, _, _, _, _, _, _, _ = aN, a1, a3, ba, bO, bS, b7, b9, cv, cx
	p = l3
	w = 0
	ar = m.G0
	b = ar - 304
	m.G0 = b
	base.MemoryFill(m, b+24, w, int32(132))
	base.MemoryFill(m, b+228, w, int32(76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = b + 20
	if l4 != 0 {
		goto u
	}
v:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if av != 0 {
		goto w
	}
	if p&1 != 0 {
		goto x
	}
y:
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(p)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+95)))
	if az != 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if K <= 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = w
z:
	L = aA + x<<4
	j = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if j == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aC == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)+80))
	if j != aD {
		goto A
	}
B:
	N = *(*int32)(unsafe.Add(a, uint32(q)+76))
	if N == 0 {
		goto g
	}
	k = N
C:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if aF == j {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aG != 1 {
		goto l
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aH != 1 {
		goto m
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O != 0 {
		k = O
		goto C
	}
g:
	P = x + 1
	if P != K {
		x = P
		goto z
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if Q != 0 {
		goto D
	}
E:
	if l2 < 0 {
		goto n
	}
	if l2 != 0 {
		goto F
	}
G:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if l2 <= aK {
		goto H
	}
	Fn19997(m, l0, 18, 8750870, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = Fn19983(m, l0, 18)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	o = a8
e:
	Fn20003(m, b+20)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	m.G0 = b + 304
	return o
u:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+152)))
	au = int32(uint32(at)>>2) & 3
	*(*uint8)(unsafe.Add(a, uint32(b)+239)) = uint8(au)
	goto v
w:
	Fn19984(m, b+20, 8397351, 0)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		I = 7
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = I
		o = I
		goto e
	}
a:
	return 0
x:
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(ax)
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(J)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = ay + J
	goto y
m:
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cB
	aq = 262
	Fn19997(m, l0, aq, 8576880, b+16)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	o = aq
	goto e
A:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(q)+24)))
	if aE&64 != 0 {
		goto m
	}
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = 0
	y = Q
I:
	R = *(*int32)(unsafe.Add(a, uint32(y)+24))
	Fn20021(m, y)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if R != 0 {
		y = R
		goto I
	}
	goto E
c:
	if l6 != 0 {
		goto J
	}
K:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+181)))
	if bd != 0 {
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*uint8)(unsafe.Add(a, uint32(l)+150)) = uint8(p)
	z = 0
	if z <= base.I32_extend8_s(p) {
		goto L
	}
M:
	if l1 == 0 {
		A = z
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	r = be - l1
	s = Fn19943(m, bf, base.I64_extend_i32_s(r)+1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if s == 0 {
		A = z
		goto p
	}
	if r != 0 {
		goto N
	}
O:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(s+r))) = uint8(bh)
	A = s
p:
	*(*int32)(unsafe.Add(a, uint32(l)+200)) = A
o:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if bi != 0 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S == 0 {
		goto q
	}
	if S == 101 {
		goto q
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bl&1 == 0 {
		goto d
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+181)))
	if bm != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bn <= 0 {
		goto d
	}
	B = 0
Q:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = B << 4
	i = *(*int32)(unsafe.Add(a, uint32(T+U)+4))
	if i == 0 {
		goto h
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if V == 0 {
		goto R
	}
	D = T
S:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+56))
	E = *(*int32)(unsafe.Add(a, uint32(bz+40)))
	ad = 8
	F = *(*int32)(unsafe.Add(a, uint32(U+D)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if int32(uint32((E^base.I32_rotr(E, int32(16)))&-16711936)>>(uint(ad)%32))^base.I32_rotr(E, ad) == bA {
		goto i
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(F)+78)))
	if ae&1 != 0 {
		goto T
	}
U:
	af = 8
	bB = ae | af
	*(*uint16)(unsafe.Add(a, uint32(F)+78)) = uint16(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bC & -17
	ag = *(*int32)(unsafe.Add(a, uint32(D)+28))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+78)))
	bE = bD | af
	*(*uint16)(unsafe.Add(a, uint32(ag)+78)) = uint16(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bF != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ah <= 0 {
		goto i
	}
	ai = ah
	G = 12
	aj = 0
V:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(bG+G)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+78)))
	if bH&8 != 0 {
		goto W
	}
	H = ai
X:
	al = aj + 1
	if al < H {
		ai = H
		G = G + 16
		aj = al
		goto V
	}
i:
	if V != 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bL
	bM = Fn20019(m, i, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto h
	}
	bO = Fn20018(m, i, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
h:
	am = B + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if am < bQ {
		B = am
		goto Q
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if t != 0 {
		goto Y
	}
Z:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if an != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	if h == 0 {
		goto ab
	}
ac:
	Fn19992(m, l0, h)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	g = h
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ao == 0 {
		o = g
		goto e
	}
	e = ao
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ck) <= uint32(e) {
		goto r
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(cl) <= uint32(e) {
		goto ae
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(e) < uint32(cn) {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(e))) = co
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = e
j:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ap != 0 {
		e = ap
		goto ad
	}
	o = g
	goto e
n:
	ba = Fn20148(m, b+20, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
F:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	if aJ == 0 {
		goto n
	}
	goto G
H:
	if l1 == 0 {
		goto s
	}
	d = Fn19943(m, l0, base.I64_extend_i32_u(l2+1))
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if d == 0 {
		goto s
	}
	if l2 != 0 {
		goto af
	}
ag:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+d))) = uint8(aM)
	aN = Fn20148(m, b+20, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = l1 + (aP - d)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aQ) <= uint32(d) {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(aR) <= uint32(d) {
		goto ah
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(d) < uint32(aT) {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = d
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = l1 + l2
	goto c
af:
	base.MemoryCopy(m, d, l1, l2)
	goto ag
t:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aV != 0 {
		goto ai
	}
	aX = *(*int32)(unsafe.Add(a, _consts[84]))
	if aX != 0 {
		goto aj
	}
ak:
	a5 = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[a5].(func(*base.Module, int32))(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	goto c
ai:
	Fn19923(m, l0, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
aj:
	aY = *(*int32)(unsafe.Add(a, _consts[86]))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 25704416
	a2 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = a2 - aZ
	a3 = 25704452
	a4 = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = a4 - 1
	goto ak
J:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+264))
	*(*int32)(unsafe.Add(a, uint32(l6))) = bc
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l)+220)) = 0
	goto M
N:
	base.MemoryCopy(m, s, l1, r)
	goto O
q:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l5))) = cf
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = -4294967296
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if v == u {
		g = u
		goto b
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if cg&144 != 0 {
		goto al
	}
	ci = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(ci)
	g = u
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 7
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+47)))
	bk = bj & 65279
	*(*uint16)(unsafe.Add(a, uint32(b)+47)) = uint16(bk)
	goto d
R:
	W = 0
	C = Fn20005(m, i, W, W)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if C == 0 {
		bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
		D = bw
		goto S
	}
	if base.B2i32(C != 7)&base.B2i32(C != 3082) != 0 {
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bp != 0 {
		goto f
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if bq != 0 {
		goto f
	}
	br = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+87)) = uint8(br)
	bs = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if 0 < bs {
		goto am
	}
an:
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+308)) = uint16(X)
	bt = *(*int32)(unsafe.Add(a, uint32(c)+304))
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = bt + 1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if Y == X {
		goto f
	}
	Fn19984(m, Y, 8397351, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+268))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = 7
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+168))
	if aa == 0 {
		goto f
	}
	n = aa
ao:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 7
	bv = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = bv + 1
	ab = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if ab != 0 {
		n = ab
		goto ao
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 7
	goto d
am:
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = 1
	goto an
T:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 17
	goto U
W:
	Fn20020(m, ak)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	H = bJ
	goto X
Y:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(t)+151)))
	if bR != 0 {
		goto ap
	}
aq:
	Fn19921(m, t)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto Z
ap:
	bS = Fn19982(m, t)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto aq
aa:
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	Fn19997(m, l0, h, 8580673, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f == 0 {
		g = h
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bW) <= uint32(f) {
		goto ar
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(bX) <= uint32(f) {
		goto as
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if !(uint32(f) < uint32(bZ)) {
		b0 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		*(*int32)(unsafe.Add(a, uint32(f))) = b0
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = f
		g = h
		goto b
	}
ar:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if b1 != 0 {
		goto at
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[84]))
	if b3 != 0 {
		goto au
	}
av:
	cb = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[cb].(func(*base.Module, int32))(m, f)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	g = h
	goto b
as:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = f
	g = h
	goto b
at:
	Fn19923(m, l0, f)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	g = h
	goto b
au:
	b4 = *(*int32)(unsafe.Add(a, _consts[86]))
	b5 = m.T0[b4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = 25704416
	b8 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = b8 - b5
	b9 = 25704452
	ca = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = ca - 1
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = -1
	g = 0
	goto b
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	if cd == 0 {
		goto aw
	}
	goto ac
al:
	Fn19989(m, v)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	g = u
	goto b
r:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if cp != 0 {
		goto ax
	}
	cr = *(*int32)(unsafe.Add(a, _consts[84]))
	if cr != 0 {
		goto ay
	}
az:
	cz = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[cz].(func(*base.Module, int32))(m, e)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto j
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = e
	goto j
ax:
	Fn19923(m, l0, e)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto j
ay:
	cs = *(*int32)(unsafe.Add(a, _consts[86]))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = 25704416
	cw = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = cw - ct
	cx = 25704452
	cy = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = cy - 1
	goto az
}
func Fn20888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bd, be, w, aH, aI, bf, bg, bh, bi, B, p, C, bj, bk, aJ, bl int32
	var bm, bn, h, bo, bp, e, bq, U, q, x, D, aK, aL, br, V, W int32
	var y, l, n, b, o, bs, bt, X, bu, Y, bv, Z, bw, E, F, G int32
	var aM, aN, aO, aP, H, aa, r, ab, bx, by, aQ, aR, bz, bA, bB, ac int32
	var bC, ad, bD, ae, bE, af, bF, ag, bG, ah, bH, s, t, u, ai, aj int32
	var aS, aT, aU, aV, ak, al, z, I, f, J, bI, bJ, aW, aX, bK, bL int32
	var bM, am, an, bN, bO, aY, bP, bQ, ao, bR, ap, bS, aq, bT, ar, bU int32
	var K, L, N, aZ, a0, a1, a2, O, as, v, at, bV, bW, a3, a4, bX int32
	var bY, bZ, au, b0, av, b1, aw, b2, ax, b3, ay, b4, az, b5, aA, b6 int32
	var aB, b7, i, j, k, P, a5, Q, a6, a7, aC, aD, aE, A, R, g int32
	var S, b8, b9, a8, a9, ca, cb, cc, aF, aG, cd, ce, ba, cf, cg, c int32
	var d, bb, T, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, bc int32
	var ct, cu, cv, cw, cx int32
	_, _, _ = cn, cp, cu
	bd = m.G0
	m.G0 = bd - 32
	be = m.G0
	if be < 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w == 0 {
		goto d
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	aI = 514
	if aH&aI != aI {
		goto f
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(w)+18)))
	if bf != 1 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+8))
	B = bg
l:
	if B == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if C&2 == 0 {
		goto g
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+18)))
	if bj != 1 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	h = bk
e:
	bo = Fn19928(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	if bo != 0 {
		goto h
	}
	e = Fn19930(m, base.I64_extend_i32_s(h+1))
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	if e == 0 {
		goto h
	}
	U = 0
	if h <= U {
		T = U
		goto i
	}
	q = U
	x = 0
m:
	D = x + B
	aK = 92
	aL = Fn28014(m, D, aK)
	a = m.M
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if br == aK {
		goto n
	}
	V = 0
o:
	if V == 0 {
		goto p
	}
	y = V - D
	if 0 < y {
		goto q
	}
	l = q
	n = x
r:
	b = n + B
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if o == 92 {
		goto s
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[89]))))
	if bt&8 != 0 {
		goto t
	}
	if o != 117 {
		goto u
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[89]))))
	if bR&8 == 0 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[89]))))
	if bS&8 == 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[89]))))
	if bT&8 == 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[89]))))
	if bU&8 == 0 {
		goto a
	}
	K = 1
	L = 7
	N = 9
	aZ = 4
	a0 = 15
	a1 = int32(uint32(base.I32_extend8_s(ao<<(uint(K)%32)))>>(uint(L)%32))&N + ao
	a2 = ((int32(uint32(base.I32_extend8_s(ap<<(uint(K)%32)))>>(uint(L)%32))&N+ap)&a0 | a1<<(uint(aZ)%32)) & 255
	O = (int32(uint32(base.I32_extend8_s(aq<<(uint(K)%32)))>>(uint(L)%32))&N+aq)<<(uint(aZ)%32)&240 | a2<<8
	as = O | (int32(uint32(base.I32_extend8_s(ar<<(uint(K)%32)))>>(uint(L)%32))&N+ar)&a0
	v = l + e
	at = n + 6
	if uint32(O) <= 127 {
		goto v
	}
	if uint32(a2) <= 7 {
		goto w
	}
	a3 = 63
	a4 = 128
	bX = as&a3 | a4
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(bX)
	bY = a1&15 | 224
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bY)
	bZ = int32(uint32(O)>>6)&a3 | a4
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(bZ)
	c = at
	d = 3
b:
	bb = d + l
	if c < h {
		q = bb
		x = c
		goto m
	}
	T = bb
i:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(T+e))) = uint8(ch)
	Fn20071(m, l0, e, base.I64_extend_i32_s(T), 14052, 16)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto c
	}
j:
	cx = m.G0
	m.G0 = cx + 32
	return
k:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn20064(m, l0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto c
	}
	goto j
d:
	goto j
f:
	if aH&1 != 0 {
		goto d
	}
	bh = Fn19937(m, w, 1)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		B = bh
		goto l
	}
c:
	return
g:
	if C&16 != 0 {
		goto x
	}
	if C&1 != 0 {
		h = 0
		goto e
	}
	bm = Fn20054(m, p, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	h = bm
	goto e
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if C&1024 == 0 {
		h = aJ
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	h = bl + aJ
	goto e
a:
	cj = *(*int32)(unsafe.Add(a, _consts[84]))
	if cj != 0 {
		goto y
	}
z:
	cr = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[cr].(func(*base.Module, int32))(m, e)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto c
	}
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bc
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = Fn19988(m, ct, 8817330, -1, bc, -1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto c
	}
	goto d
n:
	V = aL
	goto o
p:
	W = h - x
	if W != 0 {
		goto A
	}
B:
	T = q + W
	goto i
A:
	base.MemoryCopy(m, q+e, D, W)
	goto B
q:
	if y != 0 {
		goto C
	}
D:
	l = y + q
	n = y + x
	goto r
C:
	base.MemoryCopy(m, q+e, D, y)
	goto D
s:
	bs = 92
	*(*uint8)(unsafe.Add(a, uint32(l+e))) = uint8(bs)
	c = n + 2
	d = 1
	goto b
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[89]))))
	if bu&8 == 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[89]))))
	if bv&8 == 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[89]))))
	if bw&8 == 0 {
		goto a
	}
	E = 1
	F = 7
	G = 9
	aM = 4
	aN = 15
	aO = int32(uint32(base.I32_extend8_s(o<<(uint(E)%32)))>>(uint(F)%32))&G + o
	aP = ((int32(uint32(base.I32_extend8_s(X<<(uint(E)%32)))>>(uint(F)%32))&G+X)&aN | aO<<(uint(aM)%32)) & 255
	H = (int32(uint32(base.I32_extend8_s(Y<<(uint(E)%32)))>>(uint(F)%32))&G+Y)<<(uint(aM)%32)&240 | aP<<8
	aa = H | (int32(uint32(base.I32_extend8_s(Z<<(uint(E)%32)))>>(uint(F)%32))&G+Z)&aN
	r = l + e
	ab = n + 5
	if uint32(H) <= 127 {
		goto E
	}
	if uint32(aP) <= 7 {
		goto F
	}
	aQ = 63
	aR = 128
	bz = aa&aQ | aR
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(bz)
	bA = aO&15 | 224
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bA)
	bB = int32(uint32(H)>>6)&aQ | aR
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(bB)
	c = ab
	d = 3
	goto b
E:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aa)
	c = ab
	d = 1
	goto b
F:
	bx = aa&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(bx)
	by = int32(uint32(H)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(by)
	c = ab
	d = 2
	goto b
G:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[89]))))
	if b0&8 == 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[89]))))
	if b1&8 == 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[89]))))
	if b2&8 == 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+uint32(_consts[89]))))
	if b3&8 == 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[89]))))
	if b4&8 == 0 {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[89]))))
	if b5&8 == 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[89]))))
	if b6&8 == 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[89]))))
	if b7&8 == 0 {
		goto a
	}
	i = 1
	j = 7
	k = 9
	P = 4
	a5 = 240
	Q = 15
	a6 = int32(uint32(base.I32_extend8_s(ay<<(uint(i)%32)))>>(uint(j)%32))&k + ay
	a7 = 255
	aC = 8
	aD = (int32(uint32(base.I32_extend8_s(ax<<(uint(i)%32)))>>(uint(j)%32))&k+ax)&Q | ((int32(uint32(base.I32_extend8_s(aw<<(uint(i)%32)))>>(uint(j)%32))&k+aw)<<(uint(P)%32)&a5 | ((int32(uint32(base.I32_extend8_s(av<<(uint(i)%32)))>>(uint(j)%32))&k+av)&Q|(int32(uint32(base.I32_extend8_s(au<<(uint(i)%32)))>>(uint(j)%32))&k+au)<<(uint(P)%32))&a7<<(uint(aC)%32))
	aE = ((int32(uint32(base.I32_extend8_s(az<<(uint(i)%32)))>>(uint(j)%32))&k+az)&Q|a6<<(uint(P)%32))&a7 | aD<<(uint(aC)%32)
	A = (int32(uint32(base.I32_extend8_s(aA<<(uint(i)%32)))>>(uint(j)%32))&k+aA)<<(uint(P)%32)&a5 | aE<<(uint(aC)%32)
	R = A | (int32(uint32(base.I32_extend8_s(aB<<(uint(i)%32)))>>(uint(j)%32))&k+aB)&Q
	g = l + e
	S = n + 10
	if uint32(A) <= 127 {
		goto H
	}
	if uint32(aE) <= 7 {
		goto I
	}
	if aD == 0 {
		goto J
	}
	aF = 63
	aG = 128
	cd = R&aF | aG
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(cd)
	ce = int32(uint32(A)>>6)&aF | aG
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ce)
	ba = 4
	cf = int32(uint32(aE)>>(uint(ba)%32))&aF | aG
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cf)
	cg = int32(uint32(aD)>>2)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cg)
	c = S
	d = ba
	goto b
u:
	if o == 85 {
		goto G
	}
	if o != 43 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[89]))))
	if bC&8 == 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[89]))))
	if bD&8 == 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[89]))))
	if bE&8 == 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[89]))))
	if bF&8 == 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[89]))))
	if bG&8 == 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[89]))))
	if bH&8 == 0 {
		goto a
	}
	s = 1
	t = 7
	u = 9
	ai = 4
	aj = 15
	aS = int32(uint32(base.I32_extend8_s(ae<<(uint(s)%32)))>>(uint(t)%32))&u + ae
	aT = 255
	aU = (int32(uint32(base.I32_extend8_s(ad<<(uint(s)%32)))>>(uint(t)%32))&u+ad)&aj | (int32(uint32(base.I32_extend8_s(ac<<(uint(s)%32)))>>(uint(t)%32))&u+ac)<<(uint(ai)%32)
	aV = aU & aT
	ak = 8
	al = ((int32(uint32(base.I32_extend8_s(af<<(uint(s)%32)))>>(uint(t)%32))&u+af)&aj|aS<<(uint(ai)%32))&aT | aV<<(uint(ak)%32)
	z = (int32(uint32(base.I32_extend8_s(ag<<(uint(s)%32)))>>(uint(t)%32))&u+ag)<<(uint(ai)%32)&240 | al<<(uint(ak)%32)
	I = z | (int32(uint32(base.I32_extend8_s(ah<<(uint(s)%32)))>>(uint(t)%32))&u+ah)&aj
	f = l + e
	J = n + ak
	if uint32(z) <= 127 {
		goto K
	}
	if uint32(al) <= 7 {
		goto L
	}
	if aV == 0 {
		goto M
	}
	am = 63
	an = 128
	bN = I&am | an
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bN)
	bO = int32(uint32(z)>>6)&am | an
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bO)
	aY = 4
	bP = int32(uint32(al)>>(uint(aY)%32))&am | an
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bP)
	bQ = int32(uint32(aU)>>2)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bQ)
	c = J
	d = aY
	goto b
K:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(I)
	c = J
	d = 1
	goto b
L:
	bI = I&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bI)
	bJ = int32(uint32(z)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bJ)
	c = J
	d = 2
	goto b
M:
	aW = 63
	aX = 128
	bK = I&aW | aX
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bK)
	bL = aS&15 | 224
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bL)
	bM = int32(uint32(z)>>6)&aW | aX
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bM)
	c = J
	d = 3
	goto b
v:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(as)
	c = at
	d = 1
	goto b
w:
	bV = as&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(bV)
	bW = int32(uint32(O)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bW)
	c = at
	d = 2
	goto b
H:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(R)
	c = S
	d = 1
	goto b
I:
	b8 = R&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(b8)
	b9 = int32(uint32(A)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b9)
	c = S
	d = 2
	goto b
J:
	a8 = 63
	a9 = 128
	ca = R&a8 | a9
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ca)
	cb = a6&15 | 224
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cb)
	cc = int32(uint32(A)>>6)&a8 | a9
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cc)
	c = S
	d = 3
	goto b
y:
	ck = *(*int32)(unsafe.Add(a, _consts[86]))
	cl = m.T0[ck].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	cn = 25704416
	co = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, _consts[87])) = co - cl
	cp = 25704452
	cq = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = cq - 1
	goto z
}
func Fn22285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, b, R, h, aL, S, T, aM, U, aN, aO, t, V, W, u, n int32
	var aP, X, o, Y, l, aQ, aR, aS, p, Z, aa, ab, aT, aU, v, ac int32
	var c, aV, ad, aW, ae, d, af, f, w, ag, ah, aX, aY, aZ, x, ai int32
	var y, a0, z, aj, q, a1, a2, A, ak, al, a3, a4, B, am, C, a5 int32
	var a6, a7, D, an, e, a8, a9, ba, bb, ao, E, ap, F, bc, G, bd int32
	var be, bf, bg, aq, bh, H, bi, bj, r, bk, I, i, ar, as, at, J int32
	var au, av, bl, bm, aw, K, ax, ay, g, az, L, aA, N, aB, aC, bn int32
	var bo, bp, aD, O, P, bq, br, aE, aF, bs, aG, bt, bu, bv, bw, bx int32
	var by, k, j, aH, bz, bA, bB, aI, bC, bD, bE, bF, bG, bH, Q, bI int32
	var bJ, bK, aJ, bL, s int32
	var bM, bN int64
	_, _, _ = bA, bC, bF
	aK = m.G0
	b = aK - 1280
	m.G0 = b
	R = 81
	if uint32(R) <= uint32(l2) {
		goto p
	}
	h = l2
q:
	if l0 != 0 {
		goto r
	}
s:
	t = l2 - h
	*(*int32)(unsafe.Add(a, uint32(b)+1276)) = t
	if 11 <= uint32(t) {
		goto t
	}
	aI = 0
	bC = Fn22261(m, l0, t, aI)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn22242(m, l0, 8448780)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	s = aI
f:
	m.G0 = b + 1280
	return s
p:
	h = R
	goto q
r:
	Fn22254(m, l0, b+1184, h)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	T = 768
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if aM&32 != 0 {
		goto u
	}
	U = base.B2i32(S&2048 == 0)
v:
	if U == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	aO = Fn13342(m, aN, b+1184, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = aO
h:
	goto s
a:
	return 0
u:
	U = base.B2i32(S&T != T)
	goto v
i:
	Fn22242(m, l0, aJ)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	s = 0
	goto f
j:
	bF = Fn22261(m, l0, aG, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if l1 != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	s = 3
	goto f
t:
	V = 8877797
	if l2 == 0 {
		j = V
		goto d
	}
	W = 80
	if uint32(W) <= uint32(l2) {
		goto y
	}
	u = l2
z:
	n = 0
A:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b+1184+n))))
	if aP == 0 {
		o = n
		goto B
	}
	X = n + 1
	if u != X {
		n = X
		goto A
	}
	o = u
B:
	if 78 < uint32(o-1) {
		j = V
		goto d
	}
	Y = 8880316
	l = o + 1
	if uint32(h) <= uint32(l) {
		j = Y
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+1184+l))))
	if aQ != 0 {
		j = Y
		goto d
	}
	aR = Fn22274(m, l0, 1766015824)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto C
	}
D:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	j = bw
d:
	aH = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+1276))
	bA = Fn22261(m, l0, bz, aH)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if j == 0 {
		s = aH
		goto f
	}
	aJ = j
	goto i
y:
	u = W
	goto z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	j = k
	goto d
g:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	k = by
	goto c
E:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bx == 0 {
		goto j
	}
	goto g
C:
	p = 0
	Z = b + 1040
	aa = 132
	base.MemoryFill(m, Z, p, aa)
	ab = o + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = h - ab
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = b + 1184 + ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	Fn22286(m, l0, b+16, b+1276, Z, b+12, p)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aU != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
		goto D
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+1040))
	ac = 8
	c = int32(uint32((v^base.I32_rotr(v, int32(16)))&-16711936)>>(uint(ac)%32)) ^ base.I32_rotr(v, ac)
	if uint32(c) < 132 {
		goto F
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(c) <= uint32(aV) {
		ae = 1
		goto G
	}
	ad = 8751807
H:
	Fn22222(m, l0, b+1184, c, ad)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ae = 0
G:
	if ae == 0 {
		k = p
		goto c
	}
	d = b + 1184
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	f = b + 1040
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = 8
	ah = int32(uint32((w^base.I32_rotr(w, int32(16)))&-16711936)>>(uint(ag)%32)) ^ base.I32_rotr(w, ag)
	if ah != c {
		goto I
	}
	if c&3 == 0 {
		goto k
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(aY) < 4 {
		goto k
	}
	Fn22222(m, l0, d, c, 8737813)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
b:
	G = 0
l:
	if G == 0 {
		k = p
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1171)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1170)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1169)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1168)))
	aq = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(bh) < uint32(c) {
		I = aq
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if H != 0 {
		goto J
	}
K:
	r = Fn22250(m, l0, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if r == 0 {
		I = aq
		goto m
	}
	if c != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = r
	I = r
m:
	i = I
N:
	if i == 0 {
		goto O
	}
	ar = 132
	base.MemoryCopy(m, i, b+1040, ar)
	as = 16
	at = 12
	J = (bf<<(uint(as)%32) | bg<<24 | be<<8 | bd) * at
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	au = 0
	av = i + ar
	Fn22286(m, l0, b+as, b+1276, av, b+at, au)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bm != 0 {
		goto g
	}
	aw = b + 1184
	K = *(*int32)(unsafe.Add(a, uint32(i)+128))
	ax = 8
	ay = int32(uint32((K^base.I32_rotr(K, int32(16)))&-16711936)>>(uint(ax)%32)) ^ base.I32_rotr(K, ax)
	if ay != 0 {
		goto P
	}
Q:
	aF = 1
R:
	if aF == 0 {
		k = au
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c - J - 132
	Fn22286(m, l0, b+16, b+1276, J+av, b+12, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+1276))
	if aG == 0 {
		goto E
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+222)))
	if bt&16 == 0 {
		goto S
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bu != 0 {
		goto g
	}
	Fn22239(m, l0, 8999358)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto j
F:
	ad = 8448780
	goto H
I:
	Fn22222(m, l0, d, ah, 8830721)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(f)+128))
	ai = 8
	y = int32(uint32((x^base.I32_rotr(x, int32(16)))&-16711936)>>(uint(ai)%32)) ^ base.I32_rotr(x, ai)
	if uint32(y) <= 357913930 {
		goto T
	}
U:
	Fn22222(m, l0, d, y, 8844524)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
V:
	z = *(*int32)(unsafe.Add(a, uint32(f)+64))
	aj = 8
	q = int32(uint32((z^base.I32_rotr(z, int32(16)))&-16711936)>>(uint(aj)%32)) ^ base.I32_rotr(z, aj)
	if 65535 <= uint32(q) {
		goto W
	}
	if 4 <= uint32(q) {
		goto X
	}
Y:
	A = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ak = 8
	al = int32(uint32((A^base.I32_rotr(A, int32(16)))&-16711936)>>(uint(ak)%32)) ^ base.I32_rotr(A, ak)
	if al != 1633907568 {
		goto Z
	}
	bM = *(*int64)(unsafe.Add(a, uint32(f)+68))
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(b+1116))))
	if bM^1103118073856|(bN^768802816) != 0 {
		goto aa
	}
ab:
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = 8
	C = int32(uint32((B^base.I32_rotr(B, int32(16)))&-16711936)>>(uint(am)%32)) ^ base.I32_rotr(B, am)
	if C != 1196573017 {
		goto ac
	}
	if af&2 == 0 {
		goto n
	}
	Fn22222(m, l0, d, 1196573017, 9095523)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
T:
	if uint32(y*12+132) <= uint32(c) {
		goto V
	}
	goto U
W:
	Fn22222(m, l0, d, q, 8460613)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
X:
	Fn22222(m, l0, d, q, 8846823)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto Y
Z:
	Fn22222(m, l0, d, al, 8804033)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto b
aa:
	Fn22222(m, l0, d, 0, 9209176)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto ab
n:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	an = 8
	e = int32(uint32((D^base.I32_rotr(D, int32(16)))&-16711936)>>(uint(an)%32)) ^ base.I32_rotr(D, an)
	if e <= 1852662635 {
		goto ad
	}
	if e <= 1935896177 {
		goto ae
	}
	if e == 1935896178 {
		goto e
	}
	if e == 1936744803 {
		goto e
	}
o:
	Fn22222(m, l0, d, e, 8513813)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
e:
	ao = 1
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ap = 8
	F = int32(uint32((E^base.I32_rotr(E, int32(16)))&-16711936)>>(uint(ap)%32)) ^ base.I32_rotr(E, ap)
	if F == 1281450528 {
		G = ao
		goto l
	}
	if F == 1482250784 {
		G = ao
		goto l
	}
	Fn22222(m, l0, d, F, 8763462)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
af:
	Fn22222(m, l0, d, C, 8875461)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
ac:
	if C != 1380401696 {
		goto af
	}
	if af&2 != 0 {
		goto n
	}
	Fn22222(m, l0, d, 1380401696, 9095395)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
ag:
	Fn22222(m, l0, d, 1852662636, 8513733)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto e
ah:
	Fn22222(m, l0, d, 1818848875, 8513773)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
ai:
	Fn22222(m, l0, d, 1633842036, 8830783)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
ad:
	if e == 1633842036 {
		goto ai
	}
	if e == 1818848875 {
		goto ah
	}
	if e != 1835955314 {
		goto o
	}
	goto e
ae:
	if e == 1852662636 {
		goto ag
	}
	if e != 1886549106 {
		goto o
	}
	goto e
J:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(c) <= uint32(bi) {
		i = H
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22247(m, l0, H)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto K
L:
	base.MemoryFill(m, r, int32(0), c)
	goto M
O:
	k = 8397351
	goto c
P:
	g = i + 132
	az = ay
aj:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = 16
	N = 8
	aB = int32(uint32((L^base.I32_rotr(L, aA))&-16711936)>>(uint(N)%32)) ^ base.I32_rotr(L, N)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	aD = aC | (bn<<(uint(aA)%32) | bo<<24 | bp<<(uint(N)%32))
	if uint32(aD) <= uint32(c) {
		goto ak
	}
al:
	Fn22222(m, l0, aw, aB, 8830751)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aF = 0
	goto R
am:
	if aC&3 != 0 {
		goto an
	}
ao:
	aE = az - 1
	if aE != 0 {
		g = g + 12
		az = aE
		goto aj
	}
	goto Q
ak:
	O = 8
	P = *(*int32)(unsafe.Add(a, uint32(g+O)))
	if uint32(int32(uint32((P^base.I32_rotr(P, int32(16)))&-16711936)>>(uint(O)%32))^base.I32_rotr(P, O)) <= uint32(c-aD) {
		goto am
	}
	goto al
an:
	Fn22222(m, l0, aw, aB, 9184842)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto ao
S:
	k = 8999358
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 0
	aJ = 8397351
	goto i
w:
	Fn22217(m, l0, l1, 16, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Q = Fn22250(m, l0, l)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = Q
	if Q == 0 {
		goto ap
	}
	if l != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = bJ | 16
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bK | 4096
	goto x
aq:
	base.MemoryCopy(m, Q, b+1184, l)
	goto ar
}
func Fn23582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, aw, b2, ax, ay, R, az, aA, j, S, q, aB, aC, T, U, b3 int32
	var r, s, V, t, W, aD, X, c, aE, Y, aF, k, aG, aH, aI, Z int32
	var aJ, aK, aL, e, aM, aa, b, f, ab, aN, u, v, aO, w, b4, aP int32
	var b5, aQ, b6, ac, b7, aR, aS, aT, x, aU, b8, aV, aW, aX, aY, aZ int32
	var g, ad, y, z, A, a0, a1, a2, B, a3, a4, a5, a6, a7, a8, ae int32
	var a9, ba, C, bb, bc, D, E, F, af, bd, be, G, H, bf, bg, bh int32
	var bi, bj, bk, b9, ca, I, cb, bl, bm, cc, h, ag, l, bn, bo, bp int32
	var ah, bq, br, cd, bs, ce, i, bt, cf, cg, J, bu, K, ai, bv, L int32
	var bw, bx, n, by, bz, bA, bB, aj, ak, bC, bD, bE, bF, al, bG int32
	var d, am, N, bH, o, O, an, bI, bJ, ch, bK, ci, bL, bM, ao, bN int64
	var cj, bO, ap, bP, aq, bQ, ck, cl, cm, cn, ar, bR, co, cp, as, bS int64
	var bT, P, cq, cr, at, bU, cs, ct, cu, cv, bV, Q, bW, cw, bX, cx int64
	var bY, bZ, au, b0, cy, b1, av int64
	p = 0
	if l1 == p {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ax = 10
	ay = p
j:
	R = l1 + ay
	az = 1
	aA = int32(uint32(ax) >> (uint(az) % 32))
	j = aA & 32767
	if aA&az == 0 {
		ax = j
		ay = R
		goto j
	}
	S = base.I32_clz(j)
	if 3555 < (32-S)*l1 {
		goto c
	}
	q = 1
k:
	if q <= l1 {
		q = q << 1
		goto k
	}
	d = base.I64_extend_i32_u(j)
	aB = q >> 2
	if aB == 0 {
		goto l
	}
	am = d
	T = 0
	U = aB
m:
	N = am * am
	if l1&U != 0 {
		goto n
	}
	o = N
	r = T
o:
	s = U >> 1
	if s == 0 {
		O = o
		V = r
		t = s
		goto e
	}
	if uint64(o) < 4294967296 {
		am = o
		T = r
		U = s
		goto m
	}
	O = o
	V = r
	t = s
e:
	if O != 0 {
		goto p
	}
	c = p
q:
	if V&1 == 0 {
		e = c
		goto a
	}
	switch j {
	case 0:
		goto r
	case 1:
		e = c
		goto a
	default:
	}
	if c&65535 == 0 {
		goto s
	}
	Y = base.I32_extend16_s(c)
	if Y <= 0 {
		e = c
		goto a
	}
	aF = l0 + 4
	if c&65535 == 1 {
		goto t
	}
	k = l0 + 8
	bJ = 0
	aG = 0
u:
	aH = k - 4
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(aH))))
	bK = ch*d + bJ
	aI = 268435455
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.I32_wrap_i64(bK) & aI
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	bL = 28
	bM = ci*d + int64(uint64(bK)>>(uint(bL)%64))
	*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_wrap_i64(bM) & aI
	ao = int64(uint64(bM) >> (uint(bL) % 64))
	Z = aG + 2
	if Y&32766 != Z {
		k = k + 8
		bJ = ao
		aG = Z
		goto u
	}
	if c&1 == 0 {
		ap = ao
		goto v
	}
	bN = ao
	aJ = Z
w:
	aK = aF + aJ<<2
	cj = int64(*(*uint32)(unsafe.Add(a, uint32(aK))))
	bO = cj*d + bN
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.I32_wrap_i64(bO) & 268435455
	ap = int64(uint64(bO) >> 28)
v:
	if ap == 0 {
		e = c
		goto a
	}
	if 128 <= uint32(c&65535) {
		goto c
	}
	aL = c + 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(aL)
	*(*uint32)(unsafe.Add(a, uint32(aF+Y<<2))) = uint32(ap)
	e = aL
a:
	if t != 0 {
		goto x
	}
	i = e
y:
	if i&65535 == 0 {
		goto d
	}
	bt = base.I32_div_s(R, int32(28))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	cg = bt + cf
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(cg)
	J = base.I32_extend16_s(i)
	if 128 <= J {
		goto c
	}
	if J <= 0 {
		goto d
	}
	bu = 28
	K = R - bt*bu
	ai = bu - K
	bv = l0 + 4
	L = 0
	if i&65535 != 1 {
		goto z
	}
	bC = L
	bD = L
A:
	bE = bv + bC<<2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = int32(int64(bF<<(uint(K)%32))+int64(bD)) & 268435455
	al = int32(uint32(bF) >> (uint(ai) % 32))
B:
	if al == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bv+J<<2))) = al
	bG = i + 1
C:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bG)
d:
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	b2 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(b2)
	bG = aw
	goto C
l:
	aC = 0
	O = d
	V = aC
	t = aC
	goto e
n:
	b3 = base.B2i32(int64(uint64(N)>>(uint(base.I64_extend_i32_u(S|32))%64)) != 0)
	if int64(uint64(N)>>(uint(base.I64_extend_i32_u(S|32))%64)) != 0 {
		goto D
	}
	bH = d
E:
	o = bH * N
	r = b3 | T
	goto o
D:
	bH = 1
	goto E
p:
	W = l0 + 4
	an = O
	aD = p
F:
	*(*int32)(unsafe.Add(a, uint32(W))) = base.I32_wrap_i64(an) & 268435455
	X = aD + 1
	bI = int64(uint64(an) >> 28)
	if bI != 0 {
		W = W + 4
		an = bI
		aD = X
		goto F
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(X)
	c = X
	goto q
r:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE
	e = aE
	goto a
s:
	e = 0
	goto a
t:
	bN = 0
	aJ = 0
	goto w
x:
	aM = l0 + 4
	aa = t
G:
	bP = 0
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if b <= 64 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	i = ce
	goto y
f:
	if b < f {
		goto J
	}
K:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(f)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	ca = b9 << 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ca)
	if 0 < base.I32_extend16_s(f) {
		goto L
	}
	if f&65535 != 0 {
		goto g
	}
M:
	cc = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(cc)
g:
	if l1&aa == 0 {
		goto b
	}
	switch j {
	case 0:
		goto N
	case 1:
		goto b
	default:
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if h == 0 {
		goto b
	}
	ag = base.I32_extend16_s(h)
	if ag <= 0 {
		goto b
	}
	if h == 1 {
		goto O
	}
	l = l0 + 8
	bW = 0
	bn = 0
P:
	bo = l - 4
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(bo))))
	bX = cw*d + bW
	bp = 268435455
	*(*int32)(unsafe.Add(a, uint32(bo))) = base.I32_wrap_i64(bX) & bp
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	bY = 28
	bZ = cx*d + int64(uint64(bX)>>(uint(bY)%64))
	*(*int32)(unsafe.Add(a, uint32(l))) = base.I32_wrap_i64(bZ) & bp
	au = int64(uint64(bZ) >> (uint(bY) % 64))
	ah = bn + 2
	if ag&32766 != ah {
		l = l + 8
		bW = au
		bn = ah
		goto P
	}
	if h&1 == 0 {
		av = au
		goto Q
	}
	b0 = au
	bq = ah
R:
	br = aM + bq<<2
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(br))))
	b1 = cy*d + b0
	*(*int32)(unsafe.Add(a, uint32(br))) = base.I32_wrap_i64(b1) & 268435455
	av = int64(uint64(b1) >> 28)
Q:
	if av == 0 {
		goto b
	}
	if 128 <= uint32(h) {
		goto c
	}
	cd = h + 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cd)
	*(*uint32)(unsafe.Add(a, uint32(aM+ag<<2))) = uint32(av)
b:
	bs = aa >> 1
	if bs != 0 {
		aa = bs
		goto G
	}
	goto I
H:
	f = b << 1
	if b <= 0 {
		bT = bP
		goto f
	}
	if 4 <= uint32(b) {
		goto S
	}
	aS = 0
T:
	aT = 2
	x = aS<<(uint(aT)%32) + l0 + 4
	aU = b & 3
U:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x+b<<(uint(aT)%32)))) = b8
	aV = aU - 1
	if aV != 0 {
		x = x + 4
		aU = aV
		goto U
	}
V:
	aW = l0 + 4
	aX = b << 2
	aY = aW + aX
	aZ = l0 + aX
	aq = bP
	g = 0
	ad = aZ
	y = 1
W:
	if g == 0 {
		goto X
	}
	z = aZ + 8
	bQ = aq
	A = ad
	a0 = 0
Y:
	a1 = 4
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(z-a1))))
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(A+a1))))
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	ar = ck*cl + bQ + cm*cn
	a2 = 8
	B = a0 + 2
	if y&-2 != B {
		z = z + a2
		bQ = ar
		A = A - a2
		a0 = B
		goto Y
	}
	if y&1 == 0 {
		as = ar
		goto Z
	}
	bR = ar
	a3 = B
	a4 = g - B
aa:
	a5 = 2
	co = int64(*(*uint32)(unsafe.Add(a, uint32(aY+a3<<(uint(a5)%32)))))
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(aY+a4<<(uint(a5)%32)))))
	as = co*cp + bR
Z:
	*(*int32)(unsafe.Add(a, uint32(aW+g<<2))) = base.I32_wrap_i64(as) & 268435455
	a6 = 1
	bS = int64(uint64(as) >> 28)
	a7 = g + a6
	if b != a7 {
		aq = bS
		g = a7
		ad = ad + 4
		y = y + a6
		goto W
	}
	bT = bS
	goto f
S:
	ab = 2
	aN = int32(uint32(b)>>(uint(ab)%32)) & 8191
	u = 0
ab:
	v = u + (l0 + b<<(uint(ab)%32))
	aO = 4
	w = l0 + u
	b4 = *(*int32)(unsafe.Add(a, uint32(w+aO)))
	*(*int32)(unsafe.Add(a, uint32(v+aO))) = b4
	aP = 8
	b5 = *(*int32)(unsafe.Add(a, uint32(w+aP)))
	*(*int32)(unsafe.Add(a, uint32(v+aP))) = b5
	aQ = 12
	b6 = *(*int32)(unsafe.Add(a, uint32(w+aQ)))
	*(*int32)(unsafe.Add(a, uint32(v+aQ))) = b6
	ac = 16
	b7 = *(*int32)(unsafe.Add(a, uint32(w+ac)))
	*(*int32)(unsafe.Add(a, uint32(v+ac))) = b7
	aR = u + ac
	if aN<<4 != aR {
		u = aR
		goto ab
	}
	if b&3 == 0 {
		goto V
	}
	aS = aN << (uint(ab) % 32)
	goto T
X:
	bR = aq
	a3 = 0
	a4 = g
	goto aa
J:
	a8 = l0 + 4
	ae = 2
	a9 = b << (uint(ae) % 32)
	ba = a8 + a9
	C = b - 1
	bb = b - ae
	bc = l0 + a9
	P = bT
	D = b
	E = 0
ac:
	F = D - C
	if b <= F {
		Q = P
		goto h
	}
	if (C-E)&1 == 0 {
		goto ad
	}
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(ba+F<<2))))
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(ba+C<<(uint(ae)%32)))))
	at = cq*cr + P
	af = F + 1
	bd = bb
ae:
	if E == bb {
		Q = at
		goto h
	}
	be = 2
	G = bc + bd<<(uint(be)%32)
	bU = at
	H = bc + 8 + af<<(uint(be)%32)
	bf = b - af
af:
	bg = 4
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(H-bg))))
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(G+bg))))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	bV = cs*ct + bU + cu*cv
	bh = 8
	bi = bf - 2
	if bi != 0 {
		G = G - bh
		bU = bV
		H = H + bh
		bf = bi
		goto af
	}
	Q = bV
h:
	*(*int32)(unsafe.Add(a, uint32(a8+D<<2))) = base.I32_wrap_i64(Q) & 268435455
	bj = 1
	bk = D + bj
	if bk != f {
		P = int64(uint64(Q) >> 28)
		D = bk
		E = E + bj
		goto ac
	}
	goto K
ad:
	at = P
	af = F
	bd = C
	goto ae
L:
	I = f
ag:
	cb = *(*int32)(unsafe.Add(a, uint32(l0+I&65535<<2)))
	if cb != 0 {
		goto g
	}
	bl = 1
	bm = I - bl
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bm)
	if bl < base.I32_extend16_s(I) {
		I = bm
		goto ag
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
O:
	b0 = 0
	bq = 0
	goto R
z:
	bw = L
	bx = L
	n = l0 + 8
ah:
	by = n - 4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = 268435455
	*(*int32)(unsafe.Add(a, uint32(by))) = int32(int64(bz<<(uint(K)%32))+int64(bx)) & bA
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(int64(bB<<(uint(K)%32))+int64(int32(uint32(bz)>>(uint(ai)%32)))) & bA
	aj = int32(uint32(bB) >> (uint(ai) % 32))
	ak = bw + 2
	if J&32766 != ak {
		bw = ak
		bx = aj
		n = n + 8
		goto ah
	}
	if i&1 == 0 {
		al = aj
		goto B
	}
	bC = ak
	bD = aj
	goto A
}
func Fn26320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, q, r, b, aY, aZ, ci, cj, s, al, O, a0, P, ck, am, a1 int32
	var d, Q, a2, a3, t, a4, a5, a6, cl, a7, a8, a9, cm, ba, i, bb int32
	var bc, bd, be, bf, an, C, R, D, f, E, F, ao, G, H, c, ap int32
	var g, aq, u, ar, S, I, n, e, as, T, h, bg, cn, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, at, U, V, bq, o, au, co, cp, v, br int32
	var w, bs, av, aw, J, W, X, ax, ay, bt, cq, cr, az, bu, bv, bw int32
	var aA, bx, by, bz, x, p, y, z, aB, bA, bB, cs, ct, aC, bC, bD int32
	var bE, j, Y, aD, bF, bG, bH, Z, aa, ab, cu, cv, cw, cx, ac, bI int32
	var bJ, bK, aE, aF, bL, cy, aG, bM, bN, K, L, aH, bO, bP, bQ, aI int32
	var aJ, bR, cz, ad, bS, bT, bU, bV, bW, aK, aL, bX, k, l, cA, bY int32
	var cB, bZ, cC, b0, cD, b1, cE, b2, cF, b3, cG, b4, cH, aM, b5, b6 int32
	var b7, aN, aO, b8, b9, ae, cI, aP, ca, cb, af, ag, A, B, cc, cd int32
	var aQ, aR, ce, cJ, aS, cf, cg, ch, aT, ah, ai, aj, ak, cK, cL, cM int32
	var cN, aU, aV, aW, aX int32
	N = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = int32(*(*int8)(unsafe.Add(a, uint32(b)+36)))
	if aY <= N {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cj = int32(*(*int8)(unsafe.Add(a, uint32(b)+48)))
	s = aY
	al = ci
	O = cj
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = q - r + s
	if O <= P {
		goto q
	}
	bb = P
r:
	if al == 0 {
		goto s
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	bd = N
	be = s
	bf = 1
t:
	C = bf
	D = bd
	E = a0
	ao = r
	H = bb
	ap = be
	aq = O
	ar = s
	I = al
	an = C
	R = D
	f = E
	F = ao
	G = H
	c = ap
	g = aq
	u = ar
	S = I
f:
	if an == 0 {
		goto u
	}
	if g <= u {
		goto v
	}
	p = u
	y = F
	z = S
w:
	if uint32(q) <= uint32(y) {
		goto x
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bA = base.I32_extend8_s(aB)
	bB = 0
	if base.B2i32(base.B2i32(uint32(g) < 3) == bB)&base.B2i32(uint32(p) < 2) == bB {
		aC = base.B2i32(bA < -64)
		goto g
	}
	if g == 3 {
		goto y
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>4))+uint32(_consts[90]))))
	aC = ct & (int32(1) << (uint(z&7) % 32))
g:
	if aC == 0 {
		j = p
		Y = y
		aD = z
		goto h
	}
	bC = 1
	bD = z<<6 + aB
	bE = p + bC
	if g != bE {
		p = bE
		y = y + bC
		z = bD
		goto w
	}
	j = g
	Y = F + (g - u)
	aD = bD
h:
	if j != g {
		goto z
	}
	bF = 0
	if c <= bF {
		K = f
		L = bF
		goto i
	}
	bG = c & 3
	bH = 0
	if 4 <= uint32(c) {
		goto A
	}
	bJ = bH
	bK = f
B:
	aE = bJ + b + 37
	aF = bK
	bL = bG
C:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(cy)
	aG = 1
	bM = aF + aG
	bN = bL - aG
	if bN != 0 {
		aE = aE + aG
		aF = bM
		bL = bN
		goto C
	}
	K = bM
	L = c
i:
	aH = Y + (c - g)
	bO = base.I32_extend8_s(j)
	if bO <= L {
		aN = aH
		aO = K
		goto j
	}
	bP = (j - c) & 7
	if bP != 0 {
		goto D
	}
	bW = L
	aK = aH
	aL = K
E:
	if 248 < uint32((c-j)&255) {
		aN = aK
		aO = aL
		goto j
	}
	bX = bW
	k = aK
	l = aL
F:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(cA)
	bY = 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k+bY))))
	*(*uint8)(unsafe.Add(a, uint32(l+bY))) = uint8(cB)
	bZ = 2
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(k+bZ))))
	*(*uint8)(unsafe.Add(a, uint32(l+bZ))) = uint8(cC)
	b0 = 3
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(k+b0))))
	*(*uint8)(unsafe.Add(a, uint32(l+b0))) = uint8(cD)
	b1 = 4
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(k+b1))))
	*(*uint8)(unsafe.Add(a, uint32(l+b1))) = uint8(cE)
	b2 = 5
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(k+b2))))
	*(*uint8)(unsafe.Add(a, uint32(l+b2))) = uint8(cF)
	b3 = 6
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(k+b3))))
	*(*uint8)(unsafe.Add(a, uint32(l+b3))) = uint8(cG)
	b4 = 7
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(k+b4))))
	*(*uint8)(unsafe.Add(a, uint32(l+b4))) = uint8(cH)
	aM = 8
	b5 = l + aM
	b6 = k + aM
	b7 = base.I32_extend8_s(bX + aM)
	if b7 < bO {
		bX = b7
		k = b6
		l = b5
		goto F
	}
	aN = b6
	aO = b5
j:
	C = 0
	D = aN
	E = aO
	H = G - g
	I = aD
	an = C
	R = D
	f = E
	G = H
	S = I
	goto f
o:
	aZ = 0
	s = aZ
	al = N
	O = aZ
	goto p
q:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = ck - a0
	if am < O {
		goto G
	}
	if P < am {
		goto H
	}
	a1 = am
I:
	d = a1 - s
	if d <= 0 {
		goto J
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(d+r-1))))
	if 0 <= Q {
		i = d
		goto a
	}
	if uint32((Q+62)&255) <= 50 {
		i = d - 1
		goto a
	}
	if 4294967231 < uint32(Q) {
		i = d
		goto a
	}
	a2 = 1
	if d == a2 {
		i = a2
		goto a
	}
	a3 = d - 2
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r+a3))))
	if uint32((t+32)&255) <= 20 {
		goto K
	}
	if -65 < base.I32_extend8_s(t) {
		i = d
		goto a
	}
	if uint32(d) < 3 {
		i = 2
		goto a
	}
	a8 = d - 3
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(r+a8))))
	if 4 < uint32((a9+16)&255) {
		i = d
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>4))+uint32(_consts[90]))))
	if int32(uint32(cm)>>(uint(a9&7)%32))&1 != 0 {
		goto L
	}
	ba = d
M:
	i = ba
a:
	bb = i + s
	goto r
G:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	return
H:
	a1 = P
	goto I
J:
	i = d
	goto a
K:
	a4 = Q & 255
	if uint32(t) <= 239 {
		goto N
	}
	a5 = t & 7
	a6 = int32(uint32(a4)>>4) + 24294836
O:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if int32(uint32(cl)>>(uint(a5)%32))&1 != 0 {
		goto P
	}
	a7 = d
Q:
	i = a7
	goto a
N:
	a5 = int32(uint32(a4) >> 5)
	a6 = t&15 + 9211293
	goto O
P:
	a7 = a3
	goto Q
L:
	ba = a8
	goto M
s:
	bd = r
	be = N
	bf = 0
	goto t
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aV
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aW
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	return
d:
	cc = A & 255
	cd = (A - B) & 3
	if cd == 0 {
		goto R
	}
	aQ = B
	aR = af
	ce = cd
S:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*uint8)(unsafe.Add(a, uint32(aQ+(b+37)))) = uint8(cJ)
	aS = 1
	cf = aQ + aS
	cg = aR + aS
	ch = ce - aS
	if ch != 0 {
		aQ = cf
		aR = cg
		ce = ch
		goto S
	}
	aT = cf
	ah = cg
T:
	if 4294967292 < uint32(B-cc) {
		aV = ah
		aW = ag
		aX = A
		goto c
	}
	ai = 0
U:
	aj = ai + (aT + b)
	ak = ai + ah
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(aj+37))) = uint8(cK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ak+1))))
	*(*uint8)(unsafe.Add(a, uint32(aj+38))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ak+2))))
	*(*uint8)(unsafe.Add(a, uint32(aj+39))) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ak+3))))
	*(*uint8)(unsafe.Add(a, uint32(aj+40))) = uint8(cN)
	aU = ai + 4
	if cc-aT != aU {
		ai = aU
		goto U
	}
	aV = aU + ah
	aW = ag
	aX = A
	goto c
u:
	if 0 < G {
		goto V
	}
	o = R
	au = f
W:
	co = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < co {
		x = o
		goto b
	}
	if uint32(q) <= uint32(o) {
		x = o
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cp == au {
		goto X
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= v {
		w = 1
		goto k
	}
	if 50 < uint32((v+62)&255) {
		w = 0
		goto k
	}
	if 4294967279 < uint32(v) {
		goto Y
	}
	br = 2
Z:
	w = base.B2i32(4294967263 < uint32(v)) + br
k:
	if q-o < w {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	x = o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	return
V:
	n = R
	e = f
	as = G
ab:
	T = n + 1
	h = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 0 <= h {
		goto ac
	}
	bg = h & 255
	if 4294967264 <= uint32(h) {
		goto ad
	}
	if uint32(h) < 4294967234 {
		goto ae
	}
	bk = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if -65 < bk {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
	bl = 2
	at = -2
	U = n + bl
	V = e + bl
l:
	bq = at + as
	if 0 < bq {
		n = U
		e = V
		as = bq
		goto ab
	}
	o = U
	au = V
	goto W
ac:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
	at = -1
	U = T
	V = e + 1
	goto l
m:
	if 4294967279 < uint32(h) {
		goto af
	}
	bo = 2
ag:
	bp = 1
	C = bp
	D = n
	E = e
	ao = T
	H = as
	ap = 0
	aq = bn + bo
	ar = bp
	I = bg
	an = C
	R = D
	f = E
	F = ao
	G = H
	c = ap
	g = aq
	u = ar
	S = I
	goto f
e:
	bn = base.B2i32(4294967263 < uint32(h))
	goto m
ah:
	bm = 1
	if uint32(h) < 4294967285 {
		bn = bm
		goto m
	}
	af = n
	ag = e
	A = bm
	B = 0
	goto d
ad:
	if 4294967279 < uint32(h) {
		goto ah
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bg&15)+uint32(_consts[91]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if int32(uint32(cn)>>(uint(int32(uint32(bh)>>5))%32))&1 == 0 {
		goto e
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if -65 < bi {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
	bj = 3
	at = -3
	U = n + bj
	V = e + bj
	goto l
ae:
	af = n
	ag = e
	A = 1
	B = 0
	goto d
af:
	bo = 3
	goto ag
X:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	x = o
	goto b
Y:
	br = 3
	goto Z
aa:
	bs = v & 255
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(v)
	av = 1
	aw = o + av
	if q != aw {
		goto ai
	}
	bx = av
	by = aw
	bz = bs
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bz
	x = by
	goto b
ai:
	J = av
	W = aw
	X = bs
ak:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	ay = base.I32_extend8_s(ax)
	bt = 0
	if base.B2i32(base.B2i32(uint32(w) < 3) == bt)&base.B2i32(base.I32_extend8_s(J) < 2) == bt {
		az = base.B2i32(ay < -64)
		goto n
	}
	if w == 3 {
		goto al
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ax)>>4))+uint32(_consts[90]))))
	az = cr & (int32(1) << (uint(X&7) % 32))
n:
	if az == 0 {
		goto am
	}
	*(*uint8)(unsafe.Add(a, uint32(b+37+base.I32_extend8_s(J)))) = uint8(ay)
	bu = 1
	bv = J + bu
	bw = X<<6 + ax
	aA = W + bu
	if aA != q {
		J = bv
		W = aA
		X = bw
		goto ak
	}
	bx = bv
	by = aA
	bz = bw
	goto aj
al:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(X&15)+uint32(_consts[91]))))
	az = cq & (int32(1) << (uint(int32(uint32(ay&224)>>5)) % 32))
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(J)
	x = W
	goto b
z:
	cb = Y + (c - j)
	if base.I32_extend8_s(j) <= c {
		aV = cb
		aW = f
		aX = j
		goto c
	}
	af = cb
	ag = f
	A = j
	B = c
	goto d
x:
	b8 = c & 255
	if base.I32_extend8_s(p) <= c {
		goto an
	}
	b9 = F - u
	ae = b8
ao:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b9+ae))))
	*(*uint8)(unsafe.Add(a, uint32(ae+(b+37)))) = uint8(cI)
	aP = ae + 1
	if uint32(aP) < uint32(p) {
		ae = aP
		goto ao
	}
	ca = b9 + aP
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	return
v:
	j = u
	Y = F
	aD = S
	goto h
y:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(z&15)+uint32(_consts[91]))))
	aC = cs & (int32(1) << (uint(int32(uint32(bA&224)>>5)) % 32))
	goto g
A:
	Z = bH
aq:
	aa = Z + f
	ab = Z + b
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ab+37))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ab+38))))
	*(*uint8)(unsafe.Add(a, uint32(aa+1))) = uint8(cv)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ab+39))))
	*(*uint8)(unsafe.Add(a, uint32(aa+2))) = uint8(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ab+40))))
	*(*uint8)(unsafe.Add(a, uint32(aa+3))) = uint8(cx)
	ac = Z + 4
	if c&124 != ac {
		Z = ac
		goto aq
	}
	bI = ac + f
	if bG == 0 {
		K = bI
		L = c
		goto i
	}
	bJ = ac
	bK = bI
	goto B
D:
	bQ = L
	aI = aH
	aJ = K
	bR = 0
ar:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cz)
	ad = 1
	bS = bQ + ad
	bT = aJ + ad
	bU = aI + ad
	bV = bR + ad
	if bV&255 != bP {
		bQ = bS
		aI = bU
		aJ = bT
		bR = bV
		goto ar
	}
	bW = bS
	aK = bU
	aL = bT
	goto E
an:
	ca = y + (b8 - p)
	goto ap
R:
	aT = B
	ah = af
	goto T
}
func Fn26369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, cd, aS, c, aT, h, A, ce, aU, i, ad, b, aV, aW, cf, cg int32
	var ae, J, af, ch, ci, cj, aX, aY, K, aZ, a0, ck, a1, a2, p, L int32
	var ag, N, cl, a3, a4, a5, a6, a7, a8, a9, ba, q, O, ah, r, k int32
	var l, j, B, n, s, o, e, ai, bb, cm, aj, bc, bd, ak, cn, al int32
	var co, am, cp, an, be, ao, cq, ap, bf, bg, bh, bi, bj, bk, bl, bm int32
	var aq, ar, as, cr, bn, cs, t, at, bo, bp, P, ct, u, v, f, bq int32
	var au, br, bs, cu, cv, av, aw, bt, bu, bv, ax, bw, bx, Q, cw, ay int32
	var by, cx, w, az, C, g, cy, D, bz, R, cz, cA, cB, E, bA, bB int32
	var bC, bD, S, bE, cC, bF, aA, bG, aB, T, U, V, W, cD, cE, cF int32
	var cG, aC, aD, cH, x, F, G, X, Y, H, bH, bI, bJ, cI, cJ, bK int32
	var cK, cL, cM, cN, cO, cP, bL, d, cQ, cR, Z, y, bM, bN, aE, aF int32
	var aa, aG, bO, bP, bQ, z, ab, bR, bS, aH, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, aI, aJ, aK, aL, b2, b3, b4, b5, aM, aN, b6, b7, b8 int32
	var aO, b9, ca, cb, cc, aP, aQ, aR, I, cS int32
	ac = 0
	cd = m.G0
	aS = 16
	c = cd - aS
	m.G0 = c
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if ce&aS != 0 {
		goto q
	}
	aU = 188
r:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = int32(*(*int8)(unsafe.Add(a, uint32(b)+36)))
	if aV <= 0 {
		goto s
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(b)+48)))
	ae = cf
	J = aV
	af = cg
t:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(h)+35)))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+201)))
	aX = J - af + (i - ad)
	if aX <= 0 {
		p = i
		goto b
	}
	aY = i - 1
	K = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if 0 <= K {
		p = i
		goto b
	}
	if aX == 1 {
		goto i
	}
	if 4294967231 < uint32(K) {
		goto i
	}
	aZ = i - 2
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if a0&240 != 224 {
		p = i
		goto b
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a0&15)+uint32(_consts[91]))))
	if int32(uint32(ck)>>(uint(int32(uint32(K&224)>>5))%32))&1 != 0 {
		goto u
	}
	a1 = i
v:
	p = a1
b:
	if ch != 0 {
		goto w
	}
	L = 3072
x:
	ag = A + 60
	N = *(*int32)(unsafe.Add(a, uint32(A+aU)))
	cl = *(*int32)(unsafe.Add(a, uint32(A)+208))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+52))
	a4 = 0
	a5 = ci - aT
	if a4 < a5 {
		goto y
	}
	a6 = a4
z:
	if a6 == 0 {
		goto A
	}
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	a8 = ac
	a9 = J
	ba = 1
B:
	q = a8
	O = ae
	ah = ba
	r = a5
	k = J
	l = ad
	j = af
	B = a9
j:
	if ah == 0 {
		goto C
	}
	P = k & 255
	if j <= P {
		goto D
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l
	v = O
	f = P
	bq = k
E:
	if uint32(u) < uint32(ct) {
		goto F
	}
	bw = B & 255
	if base.I32_extend8_s(f) <= base.I32_extend8_s(B) {
		goto G
	}
	bx = l - P
	Q = bw
H:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(bx+Q))))
	*(*uint8)(unsafe.Add(a, uint32(Q+(b+37)))) = uint8(cw)
	ay = Q + 1
	if uint32(ay) < uint32(f) {
		Q = ay
		goto H
	}
	by = bx + ay
I:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = by
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cx
k:
	m.G0 = c + 16
	return
q:
	aU = 192
	goto r
s:
	aW = 0
	ae = ac
	J = aW
	af = aW
	goto t
i:
	if uint32((K+62)&255) < 46 {
		goto J
	}
	a2 = i
K:
	p = a2
	goto b
u:
	a1 = aZ
	goto v
J:
	a2 = aY
	goto K
w:
	L = 2048
	goto x
y:
	a6 = ae
	goto z
A:
	a8 = ad
	a9 = ac
	ba = 0
	goto B
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	cS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cS
	goto k
L:
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cQ {
		I = d
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if 0 <= cR {
		I = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(Z) <= uint32(d) {
		I = d
		goto a
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(y)
	bM = 1
	if 0 <= y {
		aE = bM
		goto l
	}
	if 50 < uint32((y+62)&255) {
		aE = 0
		goto l
	}
	if 4294967279 < uint32(y) {
		goto M
	}
	bN = 2
N:
	aE = base.B2i32(4294967263 < uint32(y)) + bN
l:
	aF = y & 255
	aa = d + 1
	if uint32(Z) <= uint32(aa) {
		goto O
	}
	aG = b + 37
	bO = d ^ -1 + Z
	bP = 3
	bQ = bO & bP
	if uint32(Z-d-2) < uint32(bP) {
		goto P
	}
	z = aa
	ab = 1
	bR = aF
	bS = bO & -4
Q:
	aH = aG + base.I32_extend8_s(ab)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bT)
	bU = 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(z+bU))))
	*(*uint8)(unsafe.Add(a, uint32(aH+bU))) = uint8(bV)
	bW = 2
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(z+bW))))
	*(*uint8)(unsafe.Add(a, uint32(aH+bW))) = uint8(bX)
	bY = 3
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(z+bY))))
	*(*uint8)(unsafe.Add(a, uint32(aG+base.I32_extend8_s(ab+bY)))) = uint8(bZ)
	b0 = 12
	b1 = 6
	aI = bZ + ((bV+(bR<<(uint(b0)%32)+bT<<(uint(b1)%32)))<<(uint(b0)%32) + bX<<(uint(b1)%32))
	aJ = 4
	aK = z + aJ
	aL = ab + aJ
	b2 = bS - aJ
	if b2 != 0 {
		z = aK
		ab = aL
		bR = aI
		bS = b2
		goto Q
	}
	if bQ == 0 {
		aP = aK
		aQ = aL
		aR = aI
		goto m
	}
	b3 = aK
	b4 = aL
	b5 = aI
R:
	aM = b3
	aN = b4
	b6 = b5
	b7 = bQ
S:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	*(*uint8)(unsafe.Add(a, uint32(aG+base.I32_extend8_s(aN)))) = uint8(b8)
	aO = 1
	b9 = aM + aO
	ca = aN + aO
	cb = b8 + b6<<6
	cc = b7 - aO
	if cc != 0 {
		aM = b9
		aN = ca
		b6 = cb
		b7 = cc
		goto S
	}
	aP = b9
	aQ = ca
	aR = cb
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR
	I = aP
	goto a
c:
	goto L
d:
	if uint32(L) <= uint32(H&65535) {
		goto T
	}
	bJ = 24298644
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ
	cI = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = 0
	cK = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	cL = Fn26357(m, h, cI, F, c+8, bJ, c+12, cJ+G, bK, -1, cK, l2)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bK < cM {
		goto U
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if 0 <= cN {
		goto V
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = cO - cP
W:
	q = x
	O = F
	ah = 0
	r = bL
	k = X
	l = Y
	goto j
C:
	if uint32(p) <= uint32(q) {
		d = q
		goto c
	}
	if 0 < r {
		goto X
	}
	bp = q
Y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	I = bp
	goto a
X:
	n = q
	s = r
Z:
	o = n + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if 0 <= base.I32_extend8_s(e) {
		goto aa
	}
	ai = e & 255
	if uint32(ai) <= 223 {
		goto ab
	}
	if ai != 224 {
		goto ac
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	am = co ^ 128
	if am&224 != 32 {
		goto e
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	an = (cp ^ -128) & 255
	if 63 < uint32(an) {
		goto e
	}
	be = n + 3
	ao = 1
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(ag+am<<(uint(ao)%32)))))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(N+cq<<(uint(ao)%32)+an<<(uint(ao)%32)))))
	if uint32(L) <= uint32(ap) {
		t = be
		at = ap
		goto f
	}
	bf = be
	bg = ap
	bh = an
	bi = am
ad:
	x = bf
	F = bi<<6 | bh
	G = s
	X = k
	Y = o
	H = bg
	goto d
ae:
	bp = t
	goto Y
f:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bo + 1
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(at)
	if uint32(p) <= uint32(t) {
		d = t
		goto c
	}
	if base.B2i32(s < 2) == 0 {
		n = t
		s = s - 1
		goto Z
	}
	goto ae
af:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	bn = 1
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(N+cr<<(uint(bn)%32)+e<<(uint(bn)%32)))))
	x = o
	F = e
	G = s
	X = k
	Y = o
	H = cs
	goto d
aa:
	if int32(uint32(cl)>>(uint(int32(uint32(e)>>2))%32))&1 == 0 {
		goto af
	}
	t = o
	at = e
	goto f
g:
	q = n
	O = e
	ah = 1
	r = s
	k = aq
	l = o
	j = ar
	B = as
	goto j
n:
	aq = 1
	ar = bm + bl
	as = 0
	goto g
ag:
	if 239 < uint32(bj) {
		goto ah
	}
	bk = 2
ai:
	bl = bk
	bm = 1
	goto n
e:
	bl = 2
	bm = base.B2i32(223 < uint32(e&255))
	goto n
ac:
	bj = e & 255
	if uint32(bj) < 245 {
		goto ag
	}
	aq = 1
	ar = 0
	as = 0
	goto g
ab:
	if uint32(ai) < 194 {
		goto aj
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aj = (cm ^ -128) & 255
	if 63 < uint32(aj) {
		goto e
	}
	bc = n + 2
	bd = e & 31
	ak = 1
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(ag+bd<<(uint(ak)%32)))))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(N+cn<<(uint(ak)%32)+aj<<(uint(ak)%32)))))
	if uint32(L) <= uint32(al) {
		t = bc
		at = al
		goto f
	}
	bf = bc
	bg = al
	bh = aj
	bi = bd
	goto ad
aj:
	bb = 0
	aq = 1
	ar = bb
	as = bb
	goto g
ah:
	bk = 3
	goto ai
h:
	if C == j {
		goto ak
	}
	E = B & 255
	bA = w + (E - C)
	if base.I32_extend8_s(g) <= base.I32_extend8_s(B) {
		aD = bA
		goto o
	}
	bB = g & 255
	bC = (g - E) & 3
	if bC == 0 {
		goto al
	}
	bD = w - C
	S = E
	bE = bC
am:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(S+bD))))
	*(*uint8)(unsafe.Add(a, uint32(S+(b+37)))) = uint8(cC)
	bF = 1
	aA = S + bF
	bG = bE - bF
	if bG != 0 {
		S = aA
		bE = bG
		goto am
	}
	aB = aA
	T = aA + bD
an:
	if 4294967292 < uint32(E-bB) {
		aD = T
		goto o
	}
	U = 0
ao:
	V = U + (aB + b)
	W = U + T
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(V+37))) = uint8(cD)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	*(*uint8)(unsafe.Add(a, uint32(V+38))) = uint8(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(W+2))))
	*(*uint8)(unsafe.Add(a, uint32(V+39))) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(W+3))))
	*(*uint8)(unsafe.Add(a, uint32(V+40))) = uint8(cG)
	aC = U + 4
	if bB-aB != aC {
		U = aC
		goto ao
	}
	aD = aC + T
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(g)
	cH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cH
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	goto k
D:
	w = l
	az = O
	C = P
	g = k
	goto h
ap:
	w = u
	az = v
	C = f
	g = f
	goto h
F:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	br = base.I32_extend8_s(au)
	bs = 0
	if base.B2i32(base.B2i32(uint32(j) < 3) == bs)&base.B2i32(uint32(f) < 2) == bs {
		av = base.B2i32(br < -64)
		goto p
	}
	if j == 3 {
		goto aq
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>4))+uint32(_consts[92]))))
	av = cv & (int32(1) << (uint(v&7) % 32))
p:
	if av == 0 {
		goto ap
	}
	aw = 1
	bt = bq + aw
	bu = u + aw
	bv = v<<6 + au
	ax = f + aw
	if ax < j {
		u = bu
		v = bv
		f = ax
		bq = bt
		goto E
	}
	w = bu
	az = bv
	C = ax
	g = bt
	goto h
aq:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(v&15)+uint32(_consts[91]))))
	av = cu & (int32(1) << (uint(int32(uint32(br&224)>>5)) % 32))
	goto p
G:
	by = u + (bw - f)
	goto I
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[93])))
	D = az - cy
	if 4 <= base.I32_extend8_s(g) {
		goto ar
	}
as:
	R = 1
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(a3+D>>10<<(uint(R)%32)))))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(a3+int32(uint32(D)>>3)&126+cz<<(uint(R)%32)))))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(N+D&15<<(uint(R)%32)+cA<<(uint(R)%32)))))
	x = w
	F = D
	G = r
	X = g
	Y = l
	H = cB
	goto d
ar:
	bz = 0
	if cj&1 == bz {
		x = w
		F = D
		G = r
		X = g
		Y = l
		H = bz
		goto d
	}
	goto as
al:
	aB = E
	T = bA
	goto an
T:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bH + bI
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(H)
	bL = G - bI
	goto W
U:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = cL
	d = x
	goto c
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	d = x
	goto c
M:
	bN = 3
	goto N
O:
	aP = aa
	aQ = bM
	aR = aF
	goto m
P:
	b3 = aa
	b4 = 1
	b5 = aF
	goto R
}
func Fn26977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var v, cq, b, cr, bb, bc, B, as, at, aa, I, i, bd, au, r, cs int32
	var be, ct, bf, cu, cv, bg, cw, bh, av, z, c, bi, cx, bj, aw, cy int32
	var bk, ax, cz, bl, bm, bn, cA, ay, cB, bo, cC, bp, l, az, aA, aB int32
	var J, cD, bq, br, cE, cF, w, ab, bs, ac, bt, aC, t, j, C, K int32
	var h, bu, cG, bv, cH, bw, cI, cJ, bx, cK, aD, by, aE, aF, d, bz int32
	var cL, bA, aG, cM, bB, aH, cN, bC, bD, bE, cO, aI, cP, bF, cQ, bG int32
	var n, aJ, aK, aL, bH, L, cR, cS, N, O, P, bI, ad, ae, bJ, bK int32
	var aM, Q, R, D, k, af, s, ag, bL, cT, bM, cU, bN, cV, cW, bO int32
	var cX, bP, aN, e, bQ, cY, bR, aO, cZ, bS, aP, c0, bT, bU, bV, c1 int32
	var aQ, c2, bW, c3, bX, o, aR, aS, aT, S, c4, bY, c5, c6, x, bZ int32
	var ah, E, F, G, H, ai, T, u, aU, b0, c7, c8, c9, da, aV, f int32
	var b1, db, b2, aW, dc, b3, aX, dd, b4, b5, b6, de, aY, df, b7, dg int32
	var b8, p, aZ, a0, a1, b9, ca, dh, a2, aj, ak, al, U, V, W, X int32
	var Y, am, an, y, di, dj, dk, dl, a3, A, g, cb, dm, cc, a4, dn int32
	var cd, a5, do, ce, cf, cg, dp, a6, dq, ch, dr, ci, q, a7, a8, a9 int32
	var cj, ck, ds, ba, ao, ap, cl, aq, ar, Z, cm, cn, co, cp int32
	v = 0
	cq = m.G0
	b = cq - 16
	m.G0 = b
	cr = *(*int32)(unsafe.Add(a, uint32(l6)))
	if v < cr {
		goto j
	}
	if l1 < 0 {
		goto i
	}
	if l4 < -1 {
		goto i
	}
	bb = 0
	if base.B2i32(l3 == bb)&base.B2i32(l4 != bb) != 0 {
		goto i
	}
	bc = 0
	if base.B2i32(l0 == bc)&base.B2i32(l1 != bc) != 0 {
		goto i
	}
	if 1114111 < l5 {
		goto i
	}
	if l5&-2048 != 55296 {
		goto F
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
j:
	m.G0 = b + 16
	return
F:
	B = l0 + l1<<1
	if l4 < 0 {
		goto G
	}
	bt = base.I32_div_u_s(l4, int32(3))
	if l1 < bt {
		goto H
	}
	aC = bt
I:
	if 3 <= aC {
		goto J
	}
	Q = v
	R = l0
K:
	if l4 <= Q {
		E = Q
		F = R
		G = v
		goto k
	}
	if uint32(B) <= uint32(R) {
		E = Q
		F = R
		G = v
		goto k
	}
	D = Q
	k = R
L:
	af = D + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l3+D))))
	ag = base.I32_extend8_s(s)
	if 0 <= ag {
		goto M
	}
	if ag&-16 == -32 {
		goto N
	}
	if uint32((ag+32)&255) < 226 {
		goto f
	}
	if l4 == af {
		goto f
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l3+af))))
	bO = (cW ^ -128) & 255
	if 63 < uint32(bO) {
		goto f
	}
	cX = s<<6&1984 | bO
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(cX)
	bP = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D + bP
	x = k + bP
l:
	bZ = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l4 <= ah {
		E = ah
		F = x
		G = bZ
		goto k
	}
	if uint32(x) < uint32(B) {
		D = ah
		k = x
		goto L
	}
	E = ah
	F = x
	G = bZ
k:
	if l4 <= E {
		aq = F
		ar = G
		goto r
	}
	H = E
	ai = G
O:
	T = H + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3+H))))
	aU = base.I32_extend8_s(u)
	if 0 <= aU {
		goto P
	}
	if aU&-16 == -32 {
		goto Q
	}
	if uint32((aU+32)&255) < 226 {
		goto g
	}
	if l4 == T {
		goto g
	}
	da = int32(*(*int8)(unsafe.Add(a, uint32(l3+T))))
	if -65 < da {
		goto g
	}
	a2 = H + 2
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	aj = a2
	ak = ai + 1
z:
	if aj < l4 {
		H = aj
		ai = ak
		goto O
	}
	aq = F
	ar = ak
r:
	Z = ar + (aq-l0)>>1
	if l2 != 0 {
		goto S
	}
T:
	if l6 == 0 {
		goto m
	}
	if Z < 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < cm {
		goto m
	}
	if Z < l1 {
		goto U
	}
	if l1 == Z {
		goto V
	}
	co = 15
W:
	cp = co
X:
	*(*int32)(unsafe.Add(a, uint32(l6))) = cp
m:
	goto j
A:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 10
	goto j
n:
	if U&255 == 0 {
		aq = V
		ar = W
		goto r
	}
	X = al
	Y = U
	am = W
Y:
	an = X + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	if 0 <= base.I32_extend8_s(Y) {
		goto Z
	}
	y = Y & 255
	if Y&240 == 224 {
		goto aa
	}
	if 29 < uint32((Y+62)&255) {
		goto o
	}
	dl = int32(*(*int8)(unsafe.Add(a, uint32(l3+an))))
	if -65 < dl {
		goto o
	}
	ba = X + 2
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	ao = ba
	ap = am + 1
B:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l3+ao))))
	if cl != 0 {
		X = ao
		Y = cl
		am = ap
		goto Y
	}
	aq = V
	ar = ap
	goto r
C:
	al = as
	U = at
	V = l0
	W = v
	goto n
G:
	as = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if at == as {
		goto C
	}
	if l1 == 0 {
		goto C
	}
	aa = as
	I = at
	i = l0
	bd = l3
ac:
	au = aa + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	r = I & 255
	if 0 <= base.I32_extend8_s(I) {
		goto ad
	}
	if I&240 == 224 {
		goto ae
	}
	if 29 < uint32((I+62)&255) {
		goto p
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l3+au))))
	bg = (cv ^ -128) & 255
	if 63 < uint32(bg) {
		goto p
	}
	cw = r<<6&1984 | bg
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cw)
	bh = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + bh
	w = i + bh
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bs = l3 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if ac == 0 {
		al = ab
		U = ac
		V = w
		W = v
		goto n
	}
	if uint32(w) < uint32(B) {
		aa = ab
		I = ac
		i = w
		bd = bs
		goto ac
	}
	al = ab
	U = ac
	V = w
	W = v
	goto n
ad:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(r)
	w = i + 2
	goto q
p:
	av = b + 12
	z = -1
	c = *(*int32)(unsafe.Add(a, uint32(av)))
	if 244 < r {
		l = c
		goto a
	}
	if z == c {
		l = c
		goto a
	}
	if 240 <= r {
		goto af
	}
	if 224 <= r {
		goto ag
	}
	if r < 194 {
		l = c
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l3+c))))
	bp = (cC ^ -128) & 255
	if 63 < uint32(bp) {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = c + 1
	aB = r<<6 + bp - 12288
ah:
	if aB < 0 {
		goto ai
	}
	J = aB
aj:
	if uint32(J) <= 65535 {
		goto ak
	}
	cD = int32(uint32(J)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cD)
	bq = i + 2
	if uint32(B) <= uint32(bq) {
		goto al
	}
	cF = J&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(cF)
	w = i + 4
	goto q
ae:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[91]))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l3+au))))
	if int32(uint32(cs)>>(uint(int32(uint32(be)>>5))%32))&1 == 0 {
		goto p
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bd+2))))
	bf = (ct ^ -128) & 255
	if 63 < uint32(bf) {
		goto p
	}
	cu = be&63<<6 | r<<12 | bf
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cu)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 3
	w = i + 2
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(av))) = aA
	aB = az
	goto ah
am:
	az = -1
	aA = l
	goto s
a:
	goto am
af:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l3+c))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bi)>>4))+uint32(_consts[94]))))
	bj = r & 7
	if int32(uint32(cx)>>(uint(bj)%32))&1 == 0 {
		l = c
		goto a
	}
	aw = c + 1
	if z == aw {
		goto an
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aw))))
	bk = cy ^ 128
	if 63 < uint32(bk) {
		l = aw
		goto a
	}
	ax = c + 2
	if z == ax {
		l = z
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ax+l3))))
	bl = (cz ^ -128) & 255
	if 63 < uint32(bl) {
		l = ax
		goto a
	}
	az = bk<<6 | bl | (bi<<12&258048 | bj<<18)
	aA = c + 3
	goto s
an:
	l = z
	goto a
ag:
	bm = r & 15
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l3+c))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[91]))))
	if int32(uint32(cA)>>(uint(int32(uint32(bn)>>5))%32))&1 == 0 {
		l = c
		goto a
	}
	ay = c + 1
	if ay == z {
		l = z
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ay+l3))))
	bo = (cB ^ -128) & 255
	if 63 < uint32(bo) {
		l = ay
		goto a
	}
	az = bn<<6&4032 | bm<<12 | bo
	aA = c + 2
	goto s
ai:
	if l5 < 0 {
		goto A
	}
	J = l5
	goto aj
ak:
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(J)
	w = i + 2
	goto q
al:
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l3+br))))
	al = br
	U = cE
	V = bq
	W = 1
	goto n
t:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 10
	goto j
H:
	aC = l1
	goto I
J:
	t = v
	j = l0
	C = aC
D:
	K = t + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3+t))))
	if 0 <= base.I32_extend8_s(h) {
		goto ao
	}
	if h&240 == 224 {
		goto ap
	}
	if uint32((h+32)&255) < 226 {
		goto h
	}
	if l4 == K {
		goto h
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+K))))
	bx = (cJ ^ -128) & 255
	if 63 < uint32(bx) {
		goto h
	}
	cK = h<<6&1984 | bx
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cK)
	aD = t + 2
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	N = aD
	O = C
	P = j + 2
u:
	bI = 1
	if bI < O {
		t = N
		j = P
		C = O - bI
		goto D
	}
	ad = N
	ae = P
ar:
	bJ = (B - ae) >> 1
	bK = base.I32_div_s(l4-ad, int32(3))
	if bJ < bK {
		goto as
	}
	aM = bK
at:
	if 2 < aM {
		t = ad
		j = ae
		C = aM
		goto D
	}
	Q = ad
	R = ae
	goto K
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	ad = t
	ae = j
	goto ar
ao:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(h)
	N = K
	O = C
	P = j + 2
	goto u
h:
	if 65535 < l5 {
		goto E
	}
	if 240 <= uint32(h) {
		goto E
	}
	aE = C
av:
	aF = b + 8
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 244 < h {
		n = d
		goto b
	}
	if l4 == d {
		n = d
		goto b
	}
	if 240 <= h {
		goto aw
	}
	if 224 <= h {
		goto ax
	}
	if h < 194 {
		n = d
		goto b
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+d))))
	bG = (cQ ^ -128) & 255
	if 63 < uint32(bG) {
		n = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = d + 1
	aL = h<<6 + bG - 12288
ay:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL < 0 {
		goto az
	}
	L = aL
aA:
	if uint32(L) <= 65535 {
		goto aB
	}
	cR = L&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(cR)
	cS = int32(uint32(L)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cS)
	N = bH
	O = aE
	P = j + 4
	goto u
ap:
	bu = t + 2
	if l4 <= bu {
		goto h
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[91]))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l3+K))))
	if int32(uint32(cG)>>(uint(int32(uint32(bv)>>5))%32))&1 == 0 {
		goto h
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l3+bu))))
	bw = (cH ^ -128) & 255
	if 63 < uint32(bw) {
		goto h
	}
	cI = bv&63<<6 | h<<12 | bw
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cI)
	aD = t + 3
	goto aq
E:
	by = C - 1
	if by == 0 {
		goto au
	}
	aE = by
	goto av
v:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aK
	aL = aJ
	goto ay
aC:
	aJ = -1
	aK = n
	goto v
b:
	goto aC
aw:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l3+d))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bz)>>4))+uint32(_consts[94]))))
	bA = h & 7
	if int32(uint32(cL)>>(uint(bA)%32))&1 == 0 {
		n = d
		goto b
	}
	aG = d + 1
	if l4 == aG {
		goto aD
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aG))))
	bB = cM ^ 128
	if 63 < uint32(bB) {
		n = aG
		goto b
	}
	aH = d + 2
	if l4 == aH {
		n = l4
		goto b
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aH+l3))))
	bC = (cN ^ -128) & 255
	if 63 < uint32(bC) {
		n = aH
		goto b
	}
	aJ = bB<<6 | bC | (bz<<12&258048 | bA<<18)
	aK = d + 3
	goto v
aD:
	n = l4
	goto b
ax:
	bD = h & 15
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l3+d))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[91]))))
	if int32(uint32(cO)>>(uint(int32(uint32(bE)>>5))%32))&1 == 0 {
		n = d
		goto b
	}
	aI = d + 1
	if aI == l4 {
		n = l4
		goto b
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aI+l3))))
	bF = (cP ^ -128) & 255
	if 63 < uint32(bF) {
		n = aI
		goto b
	}
	aJ = bE<<6&4032 | bD<<12 | bF
	aK = d + 2
	goto v
az:
	if l5 < 0 {
		goto t
	}
	L = l5
	goto aA
aB:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(L)
	N = bH
	O = aE
	P = j + 2
	goto u
as:
	aM = bJ
	goto at
M:
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ag)
	x = k + 2
	goto l
f:
	aN = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 244 < s {
		o = e
		goto c
	}
	if l4 == e {
		o = e
		goto c
	}
	if 240 <= s {
		goto aE
	}
	if 224 <= s {
		goto aF
	}
	if s < 194 {
		o = e
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	bX = (c3 ^ -128) & 255
	if 63 < uint32(bX) {
		o = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = e + 1
	aT = s<<6 + bX - 12288
aG:
	if aT < 0 {
		goto aH
	}
	S = aT
aI:
	if uint32(S) <= 65535 {
		goto aJ
	}
	c4 = int32(uint32(S)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(c4)
	bY = k + 2
	if uint32(B) <= uint32(bY) {
		goto aK
	}
	c6 = S&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(c6)
	x = k + 4
	goto l
N:
	bL = D + 2
	if l4 <= bL {
		goto f
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[91]))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l3+af))))
	if int32(uint32(cT)>>(uint(int32(uint32(bM)>>5))%32))&1 == 0 {
		goto f
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l3+bL))))
	bN = (cU ^ -128) & 255
	if 63 < uint32(bN) {
		goto f
	}
	cV = bM&63<<6 | s<<12 | bN
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(cV)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D + 3
	x = k + 2
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aS
	aT = aR
	goto aG
aL:
	aR = -1
	aS = o
	goto w
c:
	goto aL
aE:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bQ)>>4))+uint32(_consts[94]))))
	bR = s & 7
	if int32(uint32(cY)>>(uint(bR)%32))&1 == 0 {
		o = e
		goto c
	}
	aO = e + 1
	if l4 == aO {
		goto aM
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aO))))
	bS = cZ ^ 128
	if 63 < uint32(bS) {
		o = aO
		goto c
	}
	aP = e + 2
	if l4 == aP {
		o = l4
		goto c
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aP+l3))))
	bT = (c0 ^ -128) & 255
	if 63 < uint32(bT) {
		o = aP
		goto c
	}
	aR = bS<<6 | bT | (bQ<<12&258048 | bR<<18)
	aS = e + 3
	goto w
aM:
	o = l4
	goto c
aF:
	bU = s & 15
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[91]))))
	if int32(uint32(c1)>>(uint(int32(uint32(bV)>>5))%32))&1 == 0 {
		o = e
		goto c
	}
	aQ = e + 1
	if aQ == l4 {
		o = l4
		goto c
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+l3))))
	bW = (c2 ^ -128) & 255
	if 63 < uint32(bW) {
		o = aQ
		goto c
	}
	aR = bV<<6&4032 | bU<<12 | bW
	aS = e + 2
	goto w
aH:
	if l5 < 0 {
		goto t
	}
	S = l5
	goto aI
aJ:
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(S)
	x = k + 2
	goto l
aK:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = c5
	F = bY
	G = 1
	goto k
P:
	aj = T
	ak = ai + 1
	goto z
g:
	aV = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 244 < u {
		p = f
		goto d
	}
	if l4 == f {
		p = f
		goto d
	}
	if 240 <= u {
		goto aN
	}
	if 224 <= u {
		goto aO
	}
	if u < 194 {
		p = f
		goto d
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l3+f))))
	b8 = (dg ^ -128) & 255
	if 63 < uint32(b8) {
		p = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = f + 1
	a1 = u<<6 + b8 - 12288
aP:
	if a1 < 0 {
		goto aQ
	}
	b9 = a1
aR:
	if uint32(b9) < 65536 {
		goto aS
	}
	ca = 2
aT:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = dh
	ak = ca + ai
	goto z
Q:
	b0 = H + 2
	if l4 <= b0 {
		goto g
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(u&15)+uint32(_consts[91]))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+T))))
	if int32(uint32(c7)>>(uint(int32(uint32(c8)>>5))%32))&1 == 0 {
		goto g
	}
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(l3+b0))))
	if -65 < c9 {
		goto g
	}
	a2 = H + 3
	goto R
x:
	*(*int32)(unsafe.Add(a, uint32(aV))) = a0
	a1 = aZ
	goto aP
aU:
	aZ = -1
	a0 = p
	goto x
d:
	goto aU
aN:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+f))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b1)>>4))+uint32(_consts[94]))))
	b2 = u & 7
	if int32(uint32(db)>>(uint(b2)%32))&1 == 0 {
		p = f
		goto d
	}
	aW = f + 1
	if l4 == aW {
		goto aV
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l3+aW))))
	b3 = dc ^ 128
	if 63 < uint32(b3) {
		p = aW
		goto d
	}
	aX = f + 2
	if l4 == aX {
		p = l4
		goto d
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aX+l3))))
	b4 = (dd ^ -128) & 255
	if 63 < uint32(b4) {
		p = aX
		goto d
	}
	aZ = b3<<6 | b4 | (b1<<12&258048 | b2<<18)
	a0 = f + 3
	goto x
aV:
	p = l4
	goto d
aO:
	b5 = u & 15
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+f))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[91]))))
	if int32(uint32(de)>>(uint(int32(uint32(b6)>>5))%32))&1 == 0 {
		p = f
		goto d
	}
	aY = f + 1
	if aY == l4 {
		p = l4
		goto d
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aY+l3))))
	b7 = (df ^ -128) & 255
	if 63 < uint32(b7) {
		p = aY
		goto d
	}
	aZ = b6<<6&4032 | b5<<12 | b7
	a0 = f + 2
	goto x
aQ:
	if l5 < 0 {
		goto t
	}
	b9 = l5
	goto aR
aS:
	ca = 1
	goto aT
Z:
	ao = an
	ap = am + 1
	goto B
o:
	a3 = b + 12
	A = -1
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 244 < y {
		q = g
		goto e
	}
	if A == g {
		q = g
		goto e
	}
	if 240 <= y {
		goto aW
	}
	if 224 <= y {
		goto aX
	}
	if y < 194 {
		q = g
		goto e
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l3+g))))
	ci = (dr ^ -128) & 255
	if 63 < uint32(ci) {
		q = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = g + 1
	a9 = y<<6 + ci - 12288
aY:
	if a9 < 0 {
		goto aZ
	}
	cj = a9
a0:
	if uint32(cj) < 65536 {
		goto a1
	}
	ck = 2
a2:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = ds
	ap = ck + am
	goto B
aa:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(y&15)+uint32(_consts[91]))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l3+an))))
	if int32(uint32(di)>>(uint(int32(uint32(dj)>>5))%32))&1 == 0 {
		goto o
	}
	dk = int32(*(*int8)(unsafe.Add(a, uint32(l3+X+2))))
	if -65 < dk {
		goto o
	}
	ba = X + 3
	goto ab
y:
	*(*int32)(unsafe.Add(a, uint32(a3))) = a8
	a9 = a7
	goto aY
a3:
	a7 = -1
	a8 = q
	goto y
e:
	goto a3
aW:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l3+g))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(cb)>>4))+uint32(_consts[94]))))
	cc = y & 7
	if int32(uint32(dm)>>(uint(cc)%32))&1 == 0 {
		q = g
		goto e
	}
	a4 = g + 1
	if A == a4 {
		goto a4
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l3+a4))))
	cd = dn ^ 128
	if 63 < uint32(cd) {
		q = a4
		goto e
	}
	a5 = g + 2
	if A == a5 {
		q = A
		goto e
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(a5+l3))))
	ce = (do ^ -128) & 255
	if 63 < uint32(ce) {
		q = a5
		goto e
	}
	a7 = cd<<6 | ce | (cb<<12&258048 | cc<<18)
	a8 = g + 3
	goto y
a4:
	q = A
	goto e
aX:
	cf = y & 15
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l3+g))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[91]))))
	if int32(uint32(dp)>>(uint(int32(uint32(cg)>>5))%32))&1 == 0 {
		q = g
		goto e
	}
	a6 = g + 1
	if a6 == A {
		q = A
		goto e
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(a6+l3))))
	ch = (dq ^ -128) & 255
	if 63 < uint32(ch) {
		q = a6
		goto e
	}
	a7 = cg<<6&4032 | cf<<12 | ch
	a8 = g + 2
	goto y
aZ:
	if l5 < 0 {
		goto A
	}
	cj = l5
	goto a0
a1:
	ck = 1
	goto a2
S:
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z
	goto T
U:
	cn = 0
	*(*uint16)(unsafe.Add(a, uint32(l0+Z<<1))) = uint16(cn)
	if cm == -124 {
		cp = cn
		goto X
	}
	goto m
V:
	co = -124
	goto W
}
func Fn27452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aG, e3, b, aH, bw, aI, aJ, aK, bx, L, aL, z, N, e4, O, by int32
	var P, Q, R, e5, bz, e6, bA, bB, e7, e8, bC, e9, bD, bE, S, aM int32
	var bF, T, bG, bH, fa, fb, bI, A, aN, bJ, fc, bK, fd, fe, bL, ff int32
	var aO, fg, fh, bM, U, aP, aQ, bN, fi, bO, fj, fk, fl, aR, fm, fn int32
	var bP, V, aS, aT, bQ, fo, fp, fq, fr, aU, fs, ft, bR, j, bS, W int32
	var aV, bT, fu, k, bU, bV, fv, fw, bW, bX, bY, fx, fy, fz, aW, bZ int32
	var b0, l, b1, X, aX, b2, fA, n, b3, b4, fB, fC, b5, b6, b7, fD int32
	var fE, fF, aY, b8, b9, o, ca, Y, aZ, cb, fG, p, cc, cd, fH, fI int32
	var ce, cf, cg, fJ, fK, fL, a0, ch, ci, a1, a2, cj, ck, cl, cm, fM int32
	var cn, co, fN, cp, a3, cq, cr, cs, ct, cu, cv, cw, fO, cx, cy, fP int32
	var cz, a4, cA, cB, cC, cD, cE, cF, fQ, cG, cH, fR, cI, Z, fS, q int32
	var aa, ab, cJ, cK, ac, fT, fU, fV, cL, cM, fW, fX, fY, cN, cO, fZ int32
	var f0, f1, cP, cQ, f2, f3, f4, cR, ad, ae, cS, cT, af, f5, f6, f7 int32
	var cU, cV, f8, f9, ga, cW, cX, gb, gc, gd, cY, cZ, ge, gf, gg, c0 int32
	var a5, a6, c1, c2, c3, c4, gh, c5, c6, gi, c7, c8, B, c9, ag, a7 int32
	var da, gj, C, db, dc, a8, gk, dd, de, gl, gm, df, dg, gn, a9, dh int32
	var di, ba, bb, dj, dk, ah, dl, dm, gp, dn, do, gq, dp, ai, aj, dq int32
	var dr, ak, gr, gs, gt, ds, dt, gu, gv, gw, du, dv, gx, gy, gz, dw int32
	var dx, gA, gB, gC, dy, bc, bd, dz, dA, dB, dC, gD, dD, dE, gE, dF int32
	var be, D, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, bf, bg, e, dW, dX, f, g, h, i, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, d8, gF, d9, gG, E, r, gH, al, gI, gJ, gK int32
	var ea, gL, F, s, gM, am, gN, gO, gP, eb, bh, gQ, c, bi, bj, an int32
	var ec, ed, gR, ee, bk, ef, eg, ao, gS, eh, ei, ej, ek, el, gT, d int32
	var ap, gU, gV, em, gW, gX, en, gY, gZ, g0, eo, g1, g2, g3, ep, g4 int32
	var eq, g5, bl, bm, er, g6, es, aq, g7, bn, ar, et, bo, eu, ev, as int32
	var g8, ew, ex, bp, bq, ey, g9, ez, at, ha, br, au, eA, bs, eB, eC int32
	var av, hb, eD, eE, t, eF, hc, aw, hd, eG, eH, he, eI, eJ, eK, eL int32
	var ax, hf, bt, ay, eM, bu, eN, eO, az, hg, eP, eQ, eR, aA, bv, eS int32
	var eT, hh, hi, eU, eV, eW, hj, hk, eX, hl, G, u, hm, aB, hn, ho int32
	var hp, eY, hq, H, v, hr, aC, hs, ht, hu, eZ, hv, I, w, hw, aD int32
	var hx, hy, hz, e0, hA, J, x, hB, aE, hC, hD, hE, e1, hF, K, y int32
	var hG, aF, hH, hI, hJ, e2 int32
	var hK, hL, hM, hN, hO, hP, hQ, hR int64
	aG = 0
	e3 = m.G0
	b = e3 - 4160
	m.G0 = b
	aH = aG
	bw = aG
	aI = aG
a:
	aJ = aI
	aK = aH
	bx = 64
b:
	L = b + 2624 + aK
	aL = 6
	z = l1 + aJ
	N = 4
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(z+N))))
	O = 2
	by = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	P = 3329
	Q = 512
	R = 10
	e5 = int32(uint32((e4<<(uint(O)%32)|int32(uint32(by)>>(uint(aL)%32)))*P+Q) >> (uint(R) % 32))
	*(*uint16)(unsafe.Add(a, uint32(L+aL))) = uint16(e5)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(z+O))))
	e6 = int32(uint32((by<<(uint(N)%32)&1008|int32(uint32(bz)>>(uint(N)%32)))*P+Q) >> (uint(R) % 32))
	*(*uint16)(unsafe.Add(a, uint32(L+N))) = uint16(e6)
	bA = 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(z+bA))))
	e7 = int32(uint32((bz<<(uint(aL)%32)&960|int32(uint32(bB)>>(uint(O)%32)))*P+Q) >> (uint(R) % 32))
	*(*uint16)(unsafe.Add(a, uint32(L+O))) = uint16(e7)
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bC = 8
	e9 = int32(uint32((e8|bB<<(uint(bC)%32)&768)*P+Q) >> (uint(R) % 32))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(e9)
	bD = bx - bA
	if bD != 0 {
		aJ = aJ + 5
		aK = aK + bC
		bx = bD
		goto b
	}
	bE = bw + 1
	if bE != 3 {
		aH = aH + 512
		bw = bE
		aI = aI + 320
		goto a
	}
	S = b + 576
	aM = 960
c:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aM))))
	T = 4
	bG = 3329
	bH = 8
	fa = int32(uint32(int32(uint32(bF)>>(uint(T)%32))*bG+bH) >> (uint(T) % 32))
	*(*uint16)(unsafe.Add(a, uint32(S+2))) = uint16(fa)
	fb = int32(uint32(bF&15*bG+bH) >> (uint(T) % 32))
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(fb)
	bI = aM + 1
	if bI != 1088 {
		S = S + T
		aM = bI
		goto c
	}
	A = l2
	aN = 0
d:
	bJ = b + 1088 + aN
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bK = A + 1
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	fe = fc | fd<<8&3840
	*(*uint16)(unsafe.Add(a, uint32(bJ))) = uint16(fe)
	bL = 2
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(A+bL))))
	aO = 4
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	fh = ff<<(uint(aO)%32) | int32(uint32(fg)>>(uint(aO)%32))
	*(*uint16)(unsafe.Add(a, uint32(bJ+bL))) = uint16(fh)
	bM = aN + aO
	if bM != 512 {
		A = A + 3
		aN = bM
		goto d
	}
	U = b + 1602
	aP = 0
e:
	aQ = l2 + aP
	bN = aQ + 385
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	bO = 384
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+bO))))
	fk = fi<<8&3840 | fj
	*(*uint16)(unsafe.Add(a, uint32(U-2))) = uint16(fk)
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+386))))
	aR = 4
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	fn = fl<<(uint(aR)%32) | int32(uint32(fm)>>(uint(aR)%32))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(fn)
	bP = aP + 3
	if bP != bO {
		U = U + aR
		aP = bP
		goto e
	}
	V = b + 2114
	aS = 0
f:
	aT = l2 + aS
	bQ = aT + 769
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aT+768))))
	fq = fo<<8&3840 | fp
	*(*uint16)(unsafe.Add(a, uint32(V-2))) = uint16(fq)
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aT+770))))
	aU = 4
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	ft = fr<<(uint(aU)%32) | int32(uint32(fs)>>(uint(aU)%32))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(ft)
	bR = aS + 3
	if bR != 384 {
		V = V + aU
		aS = bR
		goto f
	}
	j = 128
	bS = 1
g:
	W = 0
	aV = bS
h:
	bT = 1
	fu = int32(*(*int16)(unsafe.Add(a, uint32(aV<<(uint(bT)%32))+uint32(_consts[95]))))
	k = b + 2624 + W<<(uint(bT)%32)
	bU = W
i:
	bV = k + j<<1
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	fw = int32(*(*int16)(unsafe.Add(a, uint32(bV))))
	bW = fw * fu
	bX = 16
	bY = int32(uint32(bW*-218038272>>(uint(bX)%32)*-3329+bW) >> (uint(bX) % 32))
	fx = fv - bY
	*(*uint16)(unsafe.Add(a, uint32(bV))) = uint16(fx)
	fy = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	fz = fy + bY
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(fz)
	aW = bU + 1
	if uint32(aW) < uint32(j+W) {
		k = k + 2
		bU = aW
		goto i
	}
	bZ = aV + 1
	b0 = j + aW
	if uint32(b0) < 256 {
		W = b0
		aV = bZ
		goto h
	}
	if 3 < uint32(j) {
		j = int32(uint32(j) >> 1)
		bS = bZ
		goto g
	}
	l = 128
	b1 = 1
j:
	X = 0
	aX = b1
k:
	b2 = 1
	fA = int32(*(*int16)(unsafe.Add(a, uint32(aX<<(uint(b2)%32))+uint32(_consts[95]))))
	n = b + 3136 + X<<(uint(b2)%32)
	b3 = X
l:
	b4 = n + l<<1
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	fC = int32(*(*int16)(unsafe.Add(a, uint32(b4))))
	b5 = fC * fA
	b6 = 16
	b7 = int32(uint32(b5*-218038272>>(uint(b6)%32)*-3329+b5) >> (uint(b6) % 32))
	fD = fB - b7
	*(*uint16)(unsafe.Add(a, uint32(b4))) = uint16(fD)
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	fF = fE + b7
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(fF)
	aY = b3 + 1
	if uint32(aY) < uint32(l+X) {
		n = n + 2
		b3 = aY
		goto l
	}
	b8 = aX + 1
	b9 = l + aY
	if uint32(b9) < 256 {
		X = b9
		aX = b8
		goto k
	}
	if 3 < uint32(l) {
		l = int32(uint32(l) >> 1)
		b1 = b8
		goto j
	}
	o = 128
	ca = 1
m:
	Y = 0
	aZ = ca
n:
	cb = 1
	fG = int32(*(*int16)(unsafe.Add(a, uint32(aZ<<(uint(cb)%32))+uint32(_consts[95]))))
	p = b + 3648 + Y<<(uint(cb)%32)
	cc = Y
o:
	cd = p + o<<1
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	fI = int32(*(*int16)(unsafe.Add(a, uint32(cd))))
	ce = fI * fG
	cf = 16
	cg = int32(uint32(ce*-218038272>>(uint(cf)%32)*-3329+ce) >> (uint(cf) % 32))
	fJ = fH - cg
	*(*uint16)(unsafe.Add(a, uint32(cd))) = uint16(fJ)
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	fL = fK + cg
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(fL)
	a0 = cc + 1
	if uint32(a0) < uint32(o+Y) {
		p = p + 2
		cc = a0
		goto o
	}
	ch = aZ + 1
	ci = o + a0
	if uint32(ci) < 256 {
		Y = ci
		aZ = ch
		goto n
	}
	if 3 < uint32(o) {
		o = int32(uint32(o) >> 1)
		ca = ch
		goto m
	}
	a1 = 0
p:
	a2 = b + 2624 + a1
	cj = int32(*(*int16)(unsafe.Add(a, uint32(a2))))
	ck = 20159
	cl = 26
	cm = -3329
	fM = cj*ck>>(uint(cl)%32)*cm + cj
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(fM)
	cn = a2 + 2
	co = int32(*(*int16)(unsafe.Add(a, uint32(cn))))
	fN = co*ck>>(uint(cl)%32)*cm + co
	*(*uint16)(unsafe.Add(a, uint32(cn))) = uint16(fN)
	cp = a1 + 4
	if cp != 512 {
		a1 = cp
		goto p
	}
	a3 = 0
q:
	cq = b + 2624 + a3
	cr = 512
	cs = cq + cr
	ct = int32(*(*int16)(unsafe.Add(a, uint32(cs))))
	cu = 20159
	cv = 26
	cw = -3329
	fO = ct*cu>>(uint(cv)%32)*cw + ct
	*(*uint16)(unsafe.Add(a, uint32(cs))) = uint16(fO)
	cx = cq + 514
	cy = int32(*(*int16)(unsafe.Add(a, uint32(cx))))
	fP = cy*cu>>(uint(cv)%32)*cw + cy
	*(*uint16)(unsafe.Add(a, uint32(cx))) = uint16(fP)
	cz = a3 + 4
	if cz != cr {
		a3 = cz
		goto q
	}
	a4 = 0
r:
	cA = b + 2624 + a4
	cB = cA + 1024
	cC = int32(*(*int16)(unsafe.Add(a, uint32(cB))))
	cD = 20159
	cE = 26
	cF = -3329
	fQ = cC*cD>>(uint(cE)%32)*cF + cC
	*(*uint16)(unsafe.Add(a, uint32(cB))) = uint16(fQ)
	cG = cA + 1026
	cH = int32(*(*int16)(unsafe.Add(a, uint32(cG))))
	fR = cH*cD>>(uint(cE)%32)*cF + cH
	*(*uint16)(unsafe.Add(a, uint32(cG))) = uint16(fR)
	cI = a4 + 4
	if cI != 512 {
		a4 = cI
		goto r
	}
	Z = b - -64
	fS = m.G0
	q = fS - 512
	m.G0 = q
	Fn27453(m, Z, b+1088, b+2624)
	a = m.M
	Fn27453(m, q, b+1600, b+3136)
	a = m.M
	aa = -512
s:
	ab = Z + aa
	cJ = 512
	cK = ab + cJ
	ac = aa + q
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(ac+cJ))))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(cK))))
	fV = fT + fU
	*(*uint16)(unsafe.Add(a, uint32(cK))) = uint16(fV)
	cL = 514
	cM = ab + cL
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(ac+cL))))
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(cM))))
	fY = fW + fX
	*(*uint16)(unsafe.Add(a, uint32(cM))) = uint16(fY)
	cN = 516
	cO = ab + cN
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(ac+cN))))
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	f1 = fZ + f0
	*(*uint16)(unsafe.Add(a, uint32(cO))) = uint16(f1)
	cP = 518
	cQ = ab + cP
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(ac+cP))))
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	f4 = f2 + f3
	*(*uint16)(unsafe.Add(a, uint32(cQ))) = uint16(f4)
	cR = aa + 8
	if cR != 0 {
		aa = cR
		goto s
	}
	Fn27453(m, q, b+2112, b+3648)
	a = m.M
	ad = -512
t:
	ae = Z + ad
	cS = 512
	cT = ae + cS
	af = ad + q
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(af+cS))))
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(cT))))
	f7 = f5 + f6
	*(*uint16)(unsafe.Add(a, uint32(cT))) = uint16(f7)
	cU = 514
	cV = ae + cU
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(af+cU))))
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(cV))))
	ga = f8 + f9
	*(*uint16)(unsafe.Add(a, uint32(cV))) = uint16(ga)
	cW = 516
	cX = ae + cW
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(af+cW))))
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	gd = gb + gc
	*(*uint16)(unsafe.Add(a, uint32(cX))) = uint16(gd)
	cY = 518
	cZ = ae + cY
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(af+cY))))
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	gg = ge + gf
	*(*uint16)(unsafe.Add(a, uint32(cZ))) = uint16(gg)
	c0 = ad + 8
	if c0 != 0 {
		ad = c0
		goto t
	}
	a5 = 0
u:
	a6 = Z + a5
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(a6))))
	c2 = 20159
	c3 = 26
	c4 = -3329
	gh = c1*c2>>(uint(c3)%32)*c4 + c1
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(gh)
	c5 = a6 + 2
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(c5))))
	gi = c6*c2>>(uint(c3)%32)*c4 + c6
	*(*uint16)(unsafe.Add(a, uint32(c5))) = uint16(gi)
	c7 = a5 + 4
	if c7 != 512 {
		a5 = c7
		goto u
	}
	m.G0 = q + 512
	c8 = 127
	B = 2
v:
	c9 = B << 1
	ag = 0
	a7 = c8
w:
	da = 1
	gj = int32(*(*int16)(unsafe.Add(a, uint32(a7<<(uint(da)%32))+uint32(_consts[95]))))
	C = b - -64 + ag<<(uint(da)%32)
	db = ag
x:
	dc = int32(*(*int16)(unsafe.Add(a, uint32(C))))
	a8 = C + c9
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	dd = dc + gk
	de = -3329
	gl = base.I32_extend16_s(dd)*20159>>26*de + dd
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(gl)
	gm = int32(*(*int16)(unsafe.Add(a, uint32(a8))))
	df = (gm - dc) * gj
	dg = 16
	gn = int32(uint32(df*-218038272>>(uint(dg)%32)*de+df) >> (uint(dg) % 32))
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(gn)
	a9 = db + 1
	if uint32(a9) < uint32(ag+B) {
		C = C + 2
		db = a9
		goto x
	}
	dh = a7 - 1
	di = a9 + B
	if uint32(di) < 256 {
		ag = di
		a7 = dh
		goto w
	}
	if uint32(B) < 65 {
		c8 = dh
		B = c9
		goto v
	}
	ba = 0
y:
	bb = b - -64 + ba
	dj = int32(*(*int16)(unsafe.Add(a, uint32(bb))))
	dk = -660537344
	ah = 16
	dl = -3329
	dm = 1441
	gp = int32(uint32(dj*dk>>(uint(ah)%32)*dl+dj*dm) >> (uint(ah) % 32))
	*(*uint16)(unsafe.Add(a, uint32(bb))) = uint16(gp)
	dn = bb + 2
	do = int32(*(*int16)(unsafe.Add(a, uint32(dn))))
	gq = int32(uint32(do*dk>>(uint(ah)%32)*dl+do*dm) >> (uint(ah) % 32))
	*(*uint16)(unsafe.Add(a, uint32(dn))) = uint16(gq)
	dp = ba + 4
	if dp != 512 {
		ba = dp
		goto y
	}
	ai = -512
z:
	aj = b - -64 + ai
	dq = 512
	dr = aj + dq
	ak = b + 576 + ai
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(ak+dq))))
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	gt = gr - gs
	*(*uint16)(unsafe.Add(a, uint32(dr))) = uint16(gt)
	ds = 514
	dt = aj + ds
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(ak+ds))))
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	gw = gu - gv
	*(*uint16)(unsafe.Add(a, uint32(dt))) = uint16(gw)
	du = 516
	dv = aj + du
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(ak+du))))
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(dv))))
	gz = gx - gy
	*(*uint16)(unsafe.Add(a, uint32(dv))) = uint16(gz)
	dw = 518
	dx = aj + dw
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(ak+dw))))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(dx))))
	gC = gA - gB
	*(*uint16)(unsafe.Add(a, uint32(dx))) = uint16(gC)
	dy = ai + 8
	if dy != 0 {
		ai = dy
		goto z
	}
	bc = 0
A:
	bd = b - -64 + bc
	dz = int32(*(*int16)(unsafe.Add(a, uint32(bd))))
	dA = 20159
	dB = 26
	dC = -3329
	gD = dz*dA>>(uint(dB)%32)*dC + dz
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(gD)
	dD = bd + 2
	dE = int32(*(*int16)(unsafe.Add(a, uint32(dD))))
	gE = dE*dA>>(uint(dB)%32)*dC + dE
	*(*uint16)(unsafe.Add(a, uint32(dD))) = uint16(gE)
	dF = bc + 4
	if dF != 512 {
		bc = dF
		goto A
	}
	be = 0
B:
	D = b - -64 + be
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	dH = dG - 3329
	if base.I32_extend16_s(dH) < 0 {
		goto C
	}
	dI = dH
D:
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(dI)
	dJ = D + 2
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(dJ))))
	dL = dK - 3329
	if base.I32_extend16_s(dL) < 0 {
		goto E
	}
	dM = dL
F:
	*(*uint16)(unsafe.Add(a, uint32(dJ))) = uint16(dM)
	dN = D + 4
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dN))))
	dP = dO - 3329
	if base.I32_extend16_s(dP) < 0 {
		goto G
	}
	dQ = dP
H:
	*(*uint16)(unsafe.Add(a, uint32(dN))) = uint16(dQ)
	dR = D + 6
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	dT = dS - 3329
	if base.I32_extend16_s(dT) < 0 {
		goto I
	}
	dU = dT
J:
	*(*uint16)(unsafe.Add(a, uint32(dR))) = uint16(dU)
	dV = be + 8
	if dV != 512 {
		be = dV
		goto B
	}
	bf = 0
	bg = b
K:
	e = b - -64 + bf
	dW = 2
	dX = int32(*(*int16)(unsafe.Add(a, uint32(e+dW))))
	f = 15
	g = 3329
	h = 161270
	i = 134176640
	dY = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	dZ = 1
	d0 = 4
	d1 = int32(*(*int16)(unsafe.Add(a, uint32(e+d0))))
	d2 = int32(*(*int16)(unsafe.Add(a, uint32(e+6))))
	d3 = 8
	d4 = int32(*(*int16)(unsafe.Add(a, uint32(e+d3))))
	d5 = 16
	d6 = int32(*(*int16)(unsafe.Add(a, uint32(e+10))))
	d7 = int32(*(*int16)(unsafe.Add(a, uint32(e+12))))
	d8 = int32(*(*int16)(unsafe.Add(a, uint32(e+14))))
	gF = int32(uint32((int32(uint32(dX)>>(uint(f)%32))&g+dX)*h+i)>>27)&dW | int32(uint32((int32(uint32(dY)>>(uint(f)%32))&g+dY)*h+i)>>28)&dZ | int32(uint32((int32(uint32(d1)>>(uint(f)%32))&g+d1)*h+i)>>26)&d0 | int32(uint32((int32(uint32(d2)>>(uint(f)%32))&g+d2)*h+i)>>25)&d3 | int32(uint32((int32(uint32(d4)>>(uint(f)%32))&g+d4)*h+i)>>24)&d5 | int32(uint32((int32(uint32(d6)>>(uint(f)%32))&g+d6)*h+i)>>23)&32 | int32(uint32((int32(uint32(d7)>>(uint(f)%32))&g+d7)*h+i)>>22)&64 | int32(uint32((int32(uint32(d8)>>(uint(f)%32))&g+d8)*h+i)>>21)&128
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(gF)
	d9 = bf + d5
	if d9 != 512 {
		bf = d9
		bg = bg + dZ
		goto K
	}
	gG = m.G0
	E = gG - 16
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b + 1088
	r = 0
L:
	gH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(gH+r))) = uint8(al)
	gI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*uint8)(unsafe.Add(a, uint32(gI+r+1))) = uint8(al)
	gJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*uint8)(unsafe.Add(a, uint32(gJ+r+2))) = uint8(al)
	gK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*uint8)(unsafe.Add(a, uint32(gK+r+3))) = uint8(al)
	ea = r + 4
	if 1536 != ea {
		r = ea
		goto L
	}
	gL = m.G0
	F = gL - 16
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = b - -64
	s = 0
M:
	gM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(gM+s))) = uint8(am)
	gN = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*uint8)(unsafe.Add(a, uint32(gN+s+1))) = uint8(am)
	gO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*uint8)(unsafe.Add(a, uint32(gO+s+2))) = uint8(am)
	gP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*uint8)(unsafe.Add(a, uint32(gP+s+3))) = uint8(am)
	eb = s + 4
	if 512 != eb {
		s = eb
		goto M
	}
	hK = *(*int64)(unsafe.Add(a, uint32(l2+2336)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2+2344)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2+2352)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2+2360)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hN
	bh = 0
	gQ = m.G0
	c = gQ - 256
	m.G0 = c
	Fn2148(m, c)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+236)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = 64
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 309237645312
	bi = base.I32_wrap_i64(int64(64))
	if bi != 0 {
		goto N
	}
O:
	Fn27441(m, c, b+576)
	a = m.M
	ej = 256
	Fn27550(m, c, ej)
	a = m.M
	m.G0 = c + ej
	ek = b + 2624
	Fn27451(m, ek, b, l2+1152, b+608)
	a = m.M
	el = 0
	gT = m.G0
	d = gT - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ek
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(el)
	ap = el
P:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	em = gV + ap
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	gX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	en = gX + ap
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	gZ = gU | (gW ^ gY)
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(gZ)
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	eo = 1
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(em+eo))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(en+eo))))
	g3 = g0 | (g1 ^ g2)
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(g3)
	ep = ap + 2
	if 1088 != ep {
		ap = ep
		goto P
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	eq = 1
	Fn2148(m, b+1088)
	a = m.M
	g5 = 7936
	*(*uint16)(unsafe.Add(a, uint32(b+1316))) = uint16(g5)
	*(*int32)(unsafe.Add(a, uint32(b+1312))) = 0
	bl = b + 1088
	bm = base.I32_wrap_i64(int64(32))
	er = b + 1316
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	if g6 != 0 {
		goto Q
	}
R:
	if bm != 0 {
		goto S
	}
T:
	bp = b + 1088
	bq = base.I32_wrap_i64(int64(1088))
	ey = b + 1316
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if g9 != 0 {
		goto U
	}
V:
	if bq != 0 {
		goto W
	}
X:
	t = b + 1088
	eF = 32
	hc = m.G0
	aw = hc - 16
	m.G0 = aw
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(b+1316))))
	if hd == 0 {
		goto Y
	}
Z:
	ax = b + 1312
	hf = *(*int32)(unsafe.Add(a, uint32(ax)))
	bt = hf
	ay = 0
aa:
	if bt == 136 {
		goto ab
	}
	bu = bt
ac:
	eN = 136 - bu
	eO = eF - ay
	if uint32(eN) < uint32(eO) {
		goto ad
	}
	az = eO
ae:
	Fn27437(m, t, b - -64 + ay, bu, az)
	a = m.M
	hg = *(*int32)(unsafe.Add(a, uint32(ax)))
	eP = hg + az
	*(*int32)(unsafe.Add(a, uint32(ax))) = eP
	eQ = ay + az
	if uint32(eQ) < uint32(eF) {
		bt = eP
		ay = eQ
		goto aa
	}
	m.G0 = aw + 16
	eR = (int32(uint32(g4-eq)>>31) - eq) >> 31
	aA = 0
af:
	bv = b + 576 + aA
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	eT = b - -64 + aA
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	hi = (eS^hh)&eR ^ eS
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(hi)
	eU = 1
	eV = bv + eU
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(eT+eU))))
	hk = (eW^hj)&eR ^ eW
	*(*uint8)(unsafe.Add(a, uint32(eV))) = uint8(hk)
	eX = aA + 2
	if eX != 32 {
		aA = eX
		goto af
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hR
	hl = m.G0
	G = hl - 16
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b
	u = 0
ag:
	hm = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(hm+u))) = uint8(aB)
	hn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*uint8)(unsafe.Add(a, uint32(hn+u+1))) = uint8(aB)
	ho = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*uint8)(unsafe.Add(a, uint32(ho+u+2))) = uint8(aB)
	hp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*uint8)(unsafe.Add(a, uint32(hp+u+3))) = uint8(aB)
	eY = u + 4
	if 64 != eY {
		u = eY
		goto ag
	}
	hq = m.G0
	H = hq - 16
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = b + 576
	v = 0
ah:
	hr = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(hr+v))) = uint8(aC)
	hs = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*uint8)(unsafe.Add(a, uint32(hs+v+1))) = uint8(aC)
	ht = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*uint8)(unsafe.Add(a, uint32(ht+v+2))) = uint8(aC)
	hu = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*uint8)(unsafe.Add(a, uint32(hu+v+3))) = uint8(aC)
	eZ = v + 4
	if 64 != eZ {
		v = eZ
		goto ah
	}
	hv = m.G0
	I = hv - 16
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = b - -64
	w = 0
ai:
	hw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(hw+w))) = uint8(aD)
	hx = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*uint8)(unsafe.Add(a, uint32(hx+w+1))) = uint8(aD)
	hy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*uint8)(unsafe.Add(a, uint32(hy+w+2))) = uint8(aD)
	hz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*uint8)(unsafe.Add(a, uint32(hz+w+3))) = uint8(aD)
	e0 = w + 4
	if 32 != e0 {
		w = e0
		goto ai
	}
	hA = m.G0
	J = hA - 16
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b + 2624
	x = 0
aj:
	hB = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(hB+x))) = uint8(aE)
	hC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*uint8)(unsafe.Add(a, uint32(hC+x+1))) = uint8(aE)
	hD = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*uint8)(unsafe.Add(a, uint32(hD+x+2))) = uint8(aE)
	hE = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*uint8)(unsafe.Add(a, uint32(hE+x+3))) = uint8(aE)
	e1 = x + 4
	if 1088 != e1 {
		x = e1
		goto aj
	}
	hF = m.G0
	K = hF - 16
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b + 1088
	y = 0
ak:
	hG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(hG+y))) = uint8(aF)
	hH = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*uint8)(unsafe.Add(a, uint32(hH+y+1))) = uint8(aF)
	hI = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*uint8)(unsafe.Add(a, uint32(hI+y+2))) = uint8(aF)
	hJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*uint8)(unsafe.Add(a, uint32(hJ+y+3))) = uint8(aF)
	e2 = y + 4
	if 256 != e2 {
		y = e2
		goto ak
	}
	m.G0 = b + 4160
	return 0
C:
	dI = dG
	goto D
E:
	dM = dK
	goto F
G:
	dQ = dO
	goto H
I:
	dU = dS
	goto J
N:
	bj = bh
	an = bh
al:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+228))
	if ec == bj {
		goto am
	}
	ee = ec
	bk = bj
an:
	ef = ee - bk
	eg = bi - an
	if uint32(ef) < uint32(eg) {
		goto ao
	}
	ao = eg
ap:
	Fn27436(m, c, b+an, bk, ao)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(c)+224))
	eh = gS + ao
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = eh
	ei = ao + an
	if uint32(ei) < uint32(bi) {
		bj = eh
		an = ei
		goto al
	}
	goto O
am:
	Fn27435(m, c)
	a = m.M
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = ed
	gR = *(*int32)(unsafe.Add(a, uint32(c)+228))
	ee = gR
	bk = ed
	goto an
ao:
	ao = ef
	goto ap
Q:
	Fn27435(m, bl)
	a = m.M
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b+1312))) = es
	*(*uint8)(unsafe.Add(a, uint32(er))) = uint8(es)
	goto R
S:
	aq = b + 1312
	g7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	bn = g7
	ar = 0
aq:
	if bn == 136 {
		goto ar
	}
	bo = bn
as:
	eu = 136 - bo
	ev = bm - ar
	if uint32(eu) < uint32(ev) {
		goto at
	}
	as = ev
au:
	Fn27436(m, bl, l2+2368+ar, bo, as)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	ew = g8 + as
	*(*int32)(unsafe.Add(a, uint32(aq))) = ew
	ex = as + ar
	if uint32(ex) < uint32(bm) {
		bn = ew
		ar = ex
		goto aq
	}
	goto T
ar:
	Fn27435(m, bl)
	a = m.M
	et = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = et
	bo = et
	goto as
at:
	as = eu
	goto au
U:
	Fn27435(m, bp)
	a = m.M
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b+1312))) = ez
	*(*uint8)(unsafe.Add(a, uint32(ey))) = uint8(ez)
	goto V
W:
	at = b + 1312
	ha = *(*int32)(unsafe.Add(a, uint32(at)))
	br = ha
	au = 0
av:
	if br == 136 {
		goto aw
	}
	bs = br
ax:
	eB = 136 - bs
	eC = bq - au
	if uint32(eB) < uint32(eC) {
		goto ay
	}
	av = eC
az:
	Fn27436(m, bp, l1+au, bs, av)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(at)))
	eD = hb + av
	*(*int32)(unsafe.Add(a, uint32(at))) = eD
	eE = av + au
	if uint32(eE) < uint32(bq) {
		br = eD
		au = eE
		goto av
	}
	goto X
aw:
	Fn27435(m, bp)
	a = m.M
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = eA
	bs = eA
	goto ax
ay:
	av = eB
	goto az
Y:
	eG = b + 1312
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	switch eH - 135 {
	case 0:
		goto aA
	case 1:
		goto aB
	default:
		eJ = eH
	}
aC:
	Fn27436(m, t, b+1317, eJ, 1)
	a = m.M
	eK = 128
aD:
	*(*uint8)(unsafe.Add(a, uint32(aw)+15)) = uint8(eK)
	eL = 1
	Fn27436(m, t, aw+15, 135, eL)
	a = m.M
	Fn27435(m, t)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+1316))) = uint8(eL)
	*(*int32)(unsafe.Add(a, uint32(b+1312))) = 0
	goto Z
aB:
	Fn27435(m, t)
	a = m.M
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI
	eJ = eI
	goto aC
aA:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(b+1317))))
	eK = he ^ -128
	goto aD
ab:
	Fn27435(m, t)
	a = m.M
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = eM
	bu = eM
	goto ac
ad:
	az = eN
	goto ae
}
