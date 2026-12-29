//go:build !arm64 && !amd64

package p87

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p86"
	"unsafe"
)

func Fn1484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, av, e, h, aw, F, ax, G, c, ay, H, az, I, aA, J, aB int32
	var K, aC, n, aD, L, aE, N, aF, o, v, aG, j, aH, O, aI, k int32
	var aJ, P, aK, aL, Q, aM, aN, aO, R, S, p, T, aP, aQ, aR, U int32
	var aS, aT, aU, V, aV, W, X, w, aW, f, i, aX, Y, aY, Z, b int32
	var aZ, a0, aa, a1, ab, a2, a3, ac, a4, ad, a5, a6, ae, a7, af, a8 int32
	var x, ag, a9, ba, ah, bb, bc, ai, bd, be, q, aj, bf, bg, ak, bh int32
	var bi, bj, bk, d, bl, bm, al, bn, bo, r, bp, l, bq, br, bs, s int32
	var bt, bu, bv, g, t, bw, bx, by, am, bz, an, bA, bB, bC, bD, ao int32
	var bE, bF, bG, ap, bH, bI, bJ, bK, bL, aq, bM, bN, y, z, bO, bP int32
	var bQ, ar, bR, bS, as, u, at, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var A, B, C, D, au, b2 int64
	_, _ = bi, bV
	E = 0
	av = m.G0
	e = av - 16
	m.G0 = e
	base.MemoryFill(m, l0, E, int32(168))
	if l0 == E {
		goto b
	}
	h = Fn3534(m, 12288)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h + 12288
	F = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+162)) = uint8(F)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(ax)+8)) = uint8(G)
	c = Fn3536(m, G, 60)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c == 0 {
		v = 3
		goto f
	}
	H = Fn2947(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	I = Fn2965(m, H, 128, 72)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if I != 0 {
		o = I
		goto c
	}
	J = Fn2954(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	K = Fn2983(m, J, 4096)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if K != 0 {
		o = K
		goto c
	}
	n = Fn3534(m, 1024)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	if n == 0 {
		v = 2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n + 1024
	L = Fn2947(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	N = Fn2948(m, L, 16, 8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if N != 0 {
		o = N
		goto c
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+50)) = A
	o = 0
c:
	v = o
f:
	if v != 0 {
		goto b
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+162)) = uint8(aG)
	j = Fn3534(m, 6656)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = 17592186044416
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j + 6656
	O = Fn3534(m, 4096)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = O
	if O == 0 {
		goto b
	}
	k = Fn3536(m, 1, 24)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = k
	if k != 0 {
		goto n
	}
	S = 3
o:
	if S != 0 {
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+161)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 28
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = B
	T = Fn2947(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = T
	aQ = Fn2965(m, T, 128, 36)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto g
	}
	U = Fn2947(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	aT = Fn2965(m, U, 64, 40)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
g:
	V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if V != 0 {
		goto p
	}
	X = 4
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = X
	w = l2 + 16
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto r
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = D
	aY = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+25)) = uint16(aY)
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = D
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z != 0 {
		goto h
	}
	b = Fn2947(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b == 0 {
		q = 5
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a0 == 0 {
		goto t
	}
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a3 == 0 {
		goto v
	}
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a6 == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	q = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = q
	if q == 0 {
		goto h
	}
	if f == 0 {
		goto z
	}
A:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bi = Fn3011(m, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	u = 0
j:
	if u != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bT = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if bT != 0 {
		goto B
	}
	Fn1205(m, 12, 8584908, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
d:
	m.G0 = e + 16
	return u
a:
	return 0
n:
	P = Fn2948(m, k, 64, 12)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if P != 0 {
		goto C
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(aL)
	Q = Fn2954(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	aN = Fn2983(m, Q, 4096)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	R = aN
D:
	S = R
	goto o
C:
	R = P
	goto D
p:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(V)+24)))
	if uint32(aV) < 256 {
		goto E
	}
	W = 12
F:
	X = W
	goto q
E:
	W = 4
	goto F
r:
	i = Fn3536(m, 1, 28)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 3
		u = 0
		goto j
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = C
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = C
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+25)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = Y
	goto s
h:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch bk {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn2984(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al != 0 {
		goto I
	}
J:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn2966(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	au = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = au
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = r
	bp = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bp
	l = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if l == r {
		goto k
	}
	if l != 0 {
		goto K
	}
L:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if bq != 1 {
		goto k
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Fn2984(m, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
k:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = s
	*(*uint8)(unsafe.Add(a, uint32(l0)+161)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = s
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bv
G:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(t)+56)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = w + aW
	bw = Fn3075(m, l0, 20860228, g, g, g)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		y = g
		goto l
	}
	by = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(by)
M:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = Fn3114(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if an == 0 {
		goto N
	}
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, l0, an, am)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if ao != 0 {
		goto m
	}
O:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+161)))
	if bF != 1 {
		goto P
	}
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+161)) = uint8(bG)
Q:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+160)))
	if bL != 0 {
		goto M
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aq
	if aq != 0 {
		y = g
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	y = bN
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 3
	z = y
R:
	if z|Z == 0 {
		goto S
	}
T:
	if f == 0 {
		goto U
	}
V:
	u = z
	goto j
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if ag != 0 {
		goto W
	}
X:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah != 0 {
		goto Y
	}
Z:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ai != 0 {
		goto aa
	}
ab:
	q = x
	goto i
t:
	aa = Fn2947(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = Fn2965(m, aa, 256, 52)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if ab != 0 {
		x = ab
		goto e
	}
	goto u
v:
	ac = Fn2954(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = Fn2983(m, ac, 24576)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ad != 0 {
		x = ad
		goto e
	}
	goto w
x:
	ae = Fn2954(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = Fn2983(m, ae, 4096)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if af != 0 {
		x = af
		goto e
	}
	goto y
W:
	a9 = Fn2967(m, ag)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	goto X
Y:
	bb = Fn2985(m, ah, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	goto Z
aa:
	bd = Fn2985(m, ai, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	goto ab
z:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aj != 0 {
		goto ac
	}
	ak = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ak
	goto A
ac:
	bf = Fn3537(m, aj)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ak = bf
	goto ad
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 9
	z = 0
	goto R
I:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	goto L
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l0, ao, bH)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto m
	}
	goto Q
N:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = bC
	goto O
S:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bP = Fn3011(m, bO)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bP
	goto T
U:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ar != 0 {
		goto ae
	}
	as = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = as
	goto V
ae:
	bR = Fn3537(m, ar)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	as = bR
	goto af
B:
	bU = *(*int32)(unsafe.Add(a, uint32(at)))
	b2 = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_rotl(b2, int64(32))
	bV = Fn11852(m, e+12, 0, 9233134, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn1205(m, 12, bX, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9443(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1903(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, bh, l, R, bi, w, bj, x, h, bk, bl, y, bm, ah, bn, S int32
	var T, ai, aj, ak, z, al, A, am, bo, U, bp, V, an, bq, B, W int32
	var ao, ap, br, bs, bt, bu, aq, ar, C, D, bv, b, c, bw, bx, by int32
	var bz, X, bA, q, r, bB, bC, bD, as, s, at, E, F, n, bE, bF int32
	var bG, au, bH, bI, G, bJ, H, av, aw, e, ax, i, ay, Y, az, Z int32
	var aA, aB, aC, aD, bK, d, aE, bL, aF, aa, I, o, ab, p, J, bM int32
	var bN, bO, bP, bQ, bR, aG, bS, bT, bU, bV, bW, t, aH, bX, ac, aI int32
	var bY, ad, aJ, aK, aL, K, bZ, b0, u, aM, aN, aO, aP, L, aQ, N int32
	var aR, b1, aS, b2, v, aT, aU, aV, aW, O, aX, P, aY, b3, aZ, b4 int32
	var b5, a0, ae, a1, g, f, af, b6, j, b7, ag, b8, a2, a3, b9, a4 int32
	var a5, a6, ca, a7, a8, cb, a9, ba, cc, bb, bc, cd, bd, be, ce, cf int32
	var bf, k, cg, bg, ch, ci, cj, ck, cl int32
	Q = 0
	bh = m.G0
	l = bh - 16
	m.G0 = l
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(R-4) <= 4294967292 {
		goto o
	}
	x = l0 + 48
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bk == 8 {
		goto p
	}
	U = h
q:
	if U != 0 {
		goto r
	}
	Fn9530(m, 9, 1, 0, 18, x)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
c:
	m.G0 = l + 16
	return
o:
	Fn9529(m, 1, 3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	w = 0
	Fn9530(m, 1, w, w, w, w)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		goto c
	}
a:
	return
s:
	if C == 0 {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if X <= 0 {
		goto u
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	q = 0
	r = b + 2064
v:
	if bA != 0 {
		goto w
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r-2048)))
	if bB != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r-1024)))
	if bC != 0 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if bD == 0 {
		s = q
		goto f
	}
e:
	as = q + 1
	if X != as {
		q = as
		r = r + 4
		goto v
	}
	s = X
f:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	at = s
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = Fn9502(m, 16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if n != 0 {
		goto y
	}
	aD = 0
z:
	d = aD
A:
	if d != 0 {
		goto B
	}
	Fn2108(m, 9328422, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
C:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.T0[ck].(func(*base.Module, int32))(m, c)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
r:
	bx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Fn9530(m, 3, 1, bx+16, 0, x)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto c
g:
	V = 1
	if R == V {
		C = V
		D = Q
		goto h
	}
	an = 0
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bq != 1 {
		goto D
	}
	B = an
E:
	if R != 3 {
		C = V
		D = B
		goto h
	}
	W = l0 + 80
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ao != 4 {
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	aq = bu
	ar = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aq
	C = ar
	D = B
h:
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	b = *(*int32)(unsafe.Add(a, uint32(bv-8)))
	c = Fn1898(m, D)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if c != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
p:
	if h == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if y == h {
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bm&1 != 0 {
		goto H
	}
	ak = y
I:
	z = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = base.B2i32(z == h)
	if z == h {
		A = al
		goto i
	}
	if z != 0 {
		ak = z
		goto I
	}
	A = al
i:
	am = A
J:
	if am != 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	U = bo
	goto q
H:
	ah = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if ah == 0 {
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)+288))
	S = bn
	T = ah - 1
L:
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	aj = base.B2i32(ai == h)
	if ai == h {
		A = aj
		goto i
	}
	if T != 0 {
		S = S + 4
		T = T - 1
		goto L
	}
	A = aj
	goto i
K:
	am = 0
	goto J
D:
	B = l0 - -64
	goto E
F:
	ap = 1
	if ao == ap {
		aq = an
		ar = ap
		goto G
	}
	br = Fn9553(m, W, l+12, 3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		C = 0
		D = B
		goto h
	}
	Fn9530(m, 9, 3, 0, 1, W)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto c
t:
	bz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	at = bz
	goto x
u:
	s = 0
	goto f
w:
	if q&16777215 != 0 {
		goto e
	}
	s = q
	goto f
j:
	Fn9443(m, n)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = 0
	goto A
y:
	bF = Fn2089(m, 4, E)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto j
	}
	au = E << 2
	bH = Fn2089(m, au, F)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto j
	}
	G = Fn9502(m, F*au)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = G
	if G == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = E
	H = E * F
	if H <= 0 {
		goto k
	}
	av = H & 7
	aw = 0
	if 8 <= uint32(H) {
		goto M
	}
	az = aw
N:
	Z = G + az<<2
	aA = av
O:
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB
	aC = aA - aB
	if aC != 0 {
		Z = Z + 4
		aA = aC
		goto O
	}
k:
	aD = n
	goto z
M:
	e = G
	ax = aw
P:
	i = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e+28))) = i
	*(*int32)(unsafe.Add(a, uint32(e+24))) = i
	*(*int32)(unsafe.Add(a, uint32(e+20))) = i
	*(*int32)(unsafe.Add(a, uint32(e+16))) = i
	*(*int32)(unsafe.Add(a, uint32(e+12))) = i
	ay = 8
	*(*int32)(unsafe.Add(a, uint32(e+ay))) = i
	*(*int32)(unsafe.Add(a, uint32(e+4))) = i
	Y = ax + ay
	if H&2147483640 != Y {
		e = e + 32
		ax = Y
		goto P
	}
	if av == 0 {
		goto k
	}
	az = Y
	goto N
B:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < aE {
		goto Q
	}
R:
	K = 0
	Fn2102(m, K, c)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn2102(m, 0, c)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u == 0 {
		goto l
	}
	aM = -7
	aN = 1
	aO = K
S:
	aP = aN + 1
	L = aM + 7
	aQ = int32(127)<<(uint(L)%32)&u + aO
	if aQ != u {
		aM = L
		aN = aP
		aO = aQ
		goto S
	}
	if L == 0 {
		goto l
	}
	N = L
	aR = aP
T:
	Fn2102(m, int32(127)<<(uint(N)%32)&u>>(uint(N)%32)|128, c)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aS = aR - 1
	if 2 < uint32(aS) {
		N = N - 7
		aR = aS
		goto T
	}
l:
	Fn2102(m, u&127, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == 0 {
		goto m
	}
	aT = -7
	aU = 1
	aV = 0
U:
	aW = aU + 1
	O = aT + 7
	aX = int32(127)<<(uint(O)%32)&v + aV
	if aX != v {
		aT = O
		aU = aW
		aV = aX
		goto U
	}
	if O == 0 {
		goto m
	}
	P = O
	aY = aW
V:
	Fn2102(m, int32(127)<<(uint(P)%32)&v>>(uint(P)%32)|128, c)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aZ = aY - 1
	if 2 < uint32(aZ) {
		P = P - 7
		aY = aZ
		goto V
	}
m:
	Fn2102(m, v&127, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < b5 {
		goto W
	}
X:
	Fn2146(m, d)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto C
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = aE
	aa = bL
	I = Q
	o = Q
Y:
	if 0 < aa {
		goto Z
	}
	ad = aF
	aJ = aa
	aK = I
aa:
	aL = o + 1
	if aL < ad {
		aF = ad
		aa = aJ
		I = aK
		o = aL
		goto Y
	}
	goto R
Z:
	ab = I << 2
	p = 0
ab:
	J = 0
	bM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if o < bM {
		t = J
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if bN < o {
		t = J
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if p < bO {
		t = J
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if bP < p {
		t = J
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if bQ != 0 {
		goto ac
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+o<<2)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV+p))))
	t = bW
d:
	aH = t
ad:
	if aH == at {
		goto ae
	}
af:
	ac = p + 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac < aI {
		ab = ab + 4
		p = ac
		goto ab
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = bY
	aJ = aI
	aK = ac + I
	goto aa
ac:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	aG = 2
	bS = *(*int32)(unsafe.Add(a, uint32(bR+o<<(uint(aG)%32))))
	bT = *(*int32)(unsafe.Add(a, uint32(bS+p<<(uint(aG)%32))))
	aH = bT
	goto ad
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bX+ab))) = 0
	goto af
W:
	a0 = K
	ae = K
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1 <= 0 {
		goto n
	}
	g = a1
	f = 7
	af = 28
ah:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = b6 + g*ae + af
	b7 = *(*int32)(unsafe.Add(a, uint32(j-28)))
	if b7 == 1 {
		goto ai
	}
	ag = 0
aj:
	if g <= f-6 {
		k = ag
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j-24)))
	if b8 == 1 {
		goto ak
	}
	a2 = 0
al:
	a3 = a2 | ag
	if g <= f-5 {
		k = a3
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j-20)))
	if b9 == 1 {
		goto am
	}
	a4 = 0
an:
	a5 = a4 | a3
	if g <= f-4 {
		k = a5
		goto b
	}
	a6 = 16
	ca = *(*int32)(unsafe.Add(a, uint32(j-a6)))
	if ca == 1 {
		goto ao
	}
	a7 = 0
ap:
	a8 = a7 | a5
	if g <= f-3 {
		k = a8
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(j-12)))
	if cb == 1 {
		goto aq
	}
	a9 = 0
ar:
	ba = a9 | a8
	if g <= f-2 {
		k = ba
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if cc == 1 {
		goto as
	}
	bb = 0
at:
	bc = bb | ba
	if g <= f-1 {
		k = bc
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j-4)))
	if cd == 1 {
		goto au
	}
	bd = 0
av:
	be = bd | bc
	if g <= f {
		k = be
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn2102(m, be|base.B2i32(ce == 1), c)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f+1 < bf {
		g = bf
		f = f + 8
		af = af + 32
		goto ah
	}
n:
	bg = a0 + 1
	ch = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg < ch {
		a0 = bg
		ae = ae + 4
		goto ag
	}
	goto X
aw:
	Fn2102(m, k, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto n
b:
	goto aw
ai:
	ag = 128
	goto aj
ak:
	a2 = 64
	goto al
am:
	a4 = 32
	goto an
ao:
	a7 = a6
	goto ap
aq:
	a9 = 8
	goto ar
as:
	bb = 4
	goto at
au:
	bd = 2
	goto av
}
func Fn2132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var at, bu, au, S, bv, bw, av, bx, aw, r, by, bz, bA, bB, ax, bC int32
	var ay, d, s, az, aA, aB, T, e, U, V, t, u, v, w, W, X int32
	var Y, x, Z, aa, ab, y, aC, aD, aE, aF, ac, ad, ae, aG, z, af int32
	var ag, aH, j, ah, A, B, C, k, ai, f, g, bD, l, bE, D, aI int32
	var E, aJ, F, aK, G, aL, n, h, bF, aM, aN, aO, aP, aQ, aj, o int32
	var aR, aS, ak, aT, al, aU, aV, aW, b, H, I, J, K, aX, aY, aZ int32
	var a0, a1, a2, bG, L, p, am, i, a3, a4, a5, a6, N, O, P, a7 int32
	var Q, a8, a9, ba, bb, bH, c, bc, bd, an, ao, ap, aq, be, R, ar int32
	var bf, bg, bh, bi, bj, bk, bl, as, bm, bI, bn, bJ, bK, bo, bL, bM int32
	var bp, bN, bO, bP, bq, q, br, bQ, bR, bS, bs, bT, bU, bt int32
	_, _, _ = bD, bE, bF
	at = 0
	if l2 <= at {
		goto a
	}
	if l3 == -7 {
		goto i
	}
	au = l3
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if S == 0 {
		goto k
	}
	if l2 <= S {
		goto e
	}
	aw = S
l:
	r = aw << 1
	if r < l2 {
		aw = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = r
	by = Fn2089(m, 4, r)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	ax = Fn2145(m, bA, bB<<2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = ax
	if ax == 0 {
		goto a
	}
e:
	ay = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l2 == ay {
		goto m
	}
	s = l2 - 1
	az = 3
	aA = s & az
	aB = l2 - 2
	if uint32(aB) < uint32(az) {
		goto n
	}
	T = d
	e = l1 + 36
	U = d
	V = at
o:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e-8)))
	v = *(*int32)(unsafe.Add(a, uint32(e-16)))
	w = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if U < w {
		goto p
	}
	W = U
q:
	if W < v {
		goto r
	}
	X = W
s:
	if X < u {
		goto t
	}
	Y = X
u:
	if Y < t {
		goto v
	}
	x = Y
w:
	if w < T {
		goto x
	}
	Z = T
y:
	if v < Z {
		goto z
	}
	aa = Z
A:
	if u < aa {
		goto B
	}
	ab = aa
C:
	if t < ab {
		goto D
	}
	y = ab
E:
	aC = V + 4
	if s&-4 != aC {
		T = y
		e = e + 32
		U = x
		V = aC
		goto o
	}
	if aA == 0 {
		j = y
		ah = x
		goto F
	}
	aD = y
	aE = V + 5
	aF = x
G:
	ac = aD
	ad = aE<<3 + l1 + 4
	ae = aF
	aG = aA
H:
	z = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae < z {
		goto I
	}
	af = ae
J:
	if z < ac {
		goto K
	}
	ag = ac
L:
	aH = aG - 1
	if aH != 0 {
		ac = ag
		ad = ad + 8
		ae = af
		aG = aH
		goto H
	}
	j = ag
	ah = af
F:
	if j != ah {
		aj = j
		o = ah
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB == 0 {
		goto M
	}
	B = A
	C = l1 + 16
	k = A
	ai = 0
N:
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	g = *(*int32)(unsafe.Add(a, uint32(C-8)))
	bD = base.B2i32(g < k)
	if g < k {
		goto O
	}
	l = k
P:
	bE = base.B2i32(f < l)
	if f < l {
		goto Q
	}
	D = l
R:
	if B < g {
		goto S
	}
	aI = B
T:
	if g < k {
		goto U
	}
	E = aI
V:
	if E < f {
		goto W
	}
	aJ = E
X:
	if f < l {
		goto Y
	}
	F = aJ
Z:
	aK = ai + 2
	if s&-2 != aK {
		B = F
		C = C + 16
		k = D
		ai = aK
		goto N
	}
	if s&1 == 0 {
		aP = F
		aQ = D
		goto aa
	}
	G = F
	aL = ai + 3
	n = D
ab:
	h = *(*int32)(unsafe.Add(a, uint32(l1+aL<<3)))
	bF = base.B2i32(h < n)
	if h < n {
		goto ac
	}
	aM = n
ad:
	if G < h {
		goto ae
	}
	aN = G
af:
	if h < n {
		goto ag
	}
	aO = aN
ah:
	aP = aO
	aQ = aM
aa:
	Fn2124(m, l0, aQ, j, aP, j, l3)
	a = m.M
	return
a:
	return
i:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	au = bu
	goto j
k:
	bv = Fn2089(m, 4, l2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if bv != 0 {
		goto a
	}
	av = Fn9502(m, l2<<2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8]))) = av
	if av == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = l2
	goto e
b:
	return
f:
	aR = l1 + 4
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[2])))
	if aS < aj {
		goto ai
	}
	ak = aS
aj:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	if o < aT {
		goto ak
	}
	al = aT
al:
	if ak <= al {
		goto am
	}
an:
	if l3 != -7 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = l1 + l2<<3
	bN = *(*int32)(unsafe.Add(a, uint32(bp-8)))
	bO = *(*int32)(unsafe.Add(a, uint32(bp-4)))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	Fn2125(m, l0, bL, bM, bN, bO, bP)
	a = m.M
	if l2 == 1 {
		goto a
	}
	bq = l2 - 1
	q = aR
ao:
	br = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(q-br)))
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	bS = *(*int32)(unsafe.Add(a, uint32(q+br)))
	bs = q + 8
	bT = *(*int32)(unsafe.Add(a, uint32(bs)))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	Fn2125(m, l0, bQ, bR, bS, bT, bU)
	a = m.M
	bt = bq - 1
	if bt != 0 {
		bq = bt
		q = bs
		goto ao
	}
	goto a
m:
	aj = d
	o = d
	goto f
n:
	aD = d
	aE = ay
	aF = d
	goto G
p:
	W = w
	goto q
r:
	X = v
	goto s
t:
	Y = u
	goto u
v:
	x = t
	goto w
x:
	Z = w
	goto y
z:
	aa = v
	goto A
B:
	ab = u
	goto C
D:
	y = t
	goto E
I:
	af = z
	goto J
K:
	ag = z
	goto L
M:
	G = A
	aL = 1
	n = A
	goto ab
O:
	l = g
	goto P
Q:
	D = f
	goto R
S:
	aI = g
	goto T
U:
	E = B
	goto V
W:
	aJ = f
	goto X
Y:
	F = E
	goto Z
ac:
	aM = h
	goto ad
ae:
	aN = h
	goto af
ag:
	aO = G
	goto ah
ai:
	ak = aj
	goto aj
ak:
	al = o
	goto al
am:
	aU = 1
	aV = l1 + l2<<3
	aW = aV - 8
	b = ak
ap:
	H = *(*int32)(unsafe.Add(a, uint32(aV-4)))
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	if H < I {
		goto aq
	}
	if H <= I {
		L = 0
		goto c
	}
	J = H
	K = I
	aX = aW
	aY = l1
ar:
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if base.B2i32(K <= b)&base.B2i32(b < J) == 0 {
		goto as
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	a2 = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_promote_f32(base.F32_div(base.F32_convert_i32_s((aZ-a1)*(b-K)), base.F32_convert_i32_s(J-K))), float64(0.5)), base.F64_convert_i32_s(a1)))
at:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(bG))) = a2
	L = 1
c:
	if l2 == aU {
		goto g
	}
	p = l1 + 12
	am = 1
	i = L
	a3 = l2 - aU
au:
	a4 = p - 4
	a5 = 8
	a6 = l1 + am<<3 - a5
	N = *(*int32)(unsafe.Add(a, uint32(p-a5)))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if N < O {
		goto av
	}
	if N <= O {
		c = i
		goto d
	}
	P = N
	a7 = a6
	Q = O
	a8 = a4
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if b < Q {
		goto h
	}
	if P <= b {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a8)))
	bb = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_promote_f32(base.F32_div(base.F32_convert_i32_s((a9-ba)*(b-Q)), base.F32_convert_i32_s(P-Q))), float64(0.5)), base.F64_convert_i32_s(ba)))
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(bH+i<<2))) = bb
	c = i + 1
d:
	bc = 1
	bd = a3 - bc
	if bd != 0 {
		p = p + 8
		am = am + bc
		i = c
		a3 = bd
		goto au
	}
	if c < 2 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	ao = 1
	ap = 2
	aq = an
ay:
	be = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	R = aq
	ar = ap
az:
	bf = *(*int32)(unsafe.Add(a, uint32(R)))
	if bf <= be {
		goto aA
	}
	bg = 4
	*(*int32)(unsafe.Add(a, uint32(R+bg))) = bf
	bh = 1
	bi = ar - bh
	if bh < bi {
		R = R - bg
		ar = bi
		goto az
	}
	bj = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(an+bj<<2))) = be
	bk = 1
	bl = ao + bk
	if bl != c {
		ao = bl
		ap = ap + bk
		aq = aq + 4
		goto ay
	}
	as = 4
	bm = 0
aC:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[8])))
	bn = bI + as
	bJ = *(*int32)(unsafe.Add(a, uint32(bn-4)))
	bK = *(*int32)(unsafe.Add(a, uint32(bn)))
	Fn2124(m, l0, bJ, b, bK, b, au)
	a = m.M
	bo = bm + 2
	if bo < c-1 {
		as = as + 8
		bm = bo
		goto aC
	}
g:
	if b != al {
		b = b + 1
		goto ap
	}
	goto an
aq:
	J = I
	K = H
	aX = l1
	aY = aW
	goto ar
as:
	a0 = 0
	if b != o {
		L = a0
		goto c
	}
	if J == b {
		a2 = aZ
		goto at
	}
	L = a0
	goto c
av:
	P = O
	a7 = a4
	Q = N
	a8 = a6
	goto aw
h:
	if b != o {
		c = i
		goto d
	}
	if P != b {
		c = i
		goto d
	}
	bb = a9
	goto ax
aA:
	bj = ar - 1
	goto aB
}
func Fn2139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var aJ, bE, b, bF, bG, bH, bI, n, o, aK, aL, aM, aN, bJ, bK, w int32
	var P, Q, aj, aO, aP, x, R, S, ak, T, bL, f, y, U, bM, g int32
	var z, p, bN, A, bO, aQ, aR, V, W, aS, aT, bP, aU, bQ, al, X int32
	var bR, bS, aV, aW, aX, Y, Z, aY, aZ, bT, a0, bU, am, aa, bV, bW int32
	var a1, a2, a3, a4, an, d, a5, ao, a6, i, c, a7, B, bX, a8, bY int32
	var a9, ap, bZ, b0, b1, b2, b3, b4, C, b5, b6, b7, b8, b9, j, D int32
	var ba, ca, bb, aq, cb, cc, cd, ab, ce, cf, cg, ch, bc, ci, cj, q int32
	var ck, ac, cl, cm, cn, co, cp, cq, bd, cr, cs, ct, cu, cv, h, cw int32
	var cx, ar, as, at, au, av, be, cy, E, bf, k, r, ad, ae, F, cz int32
	var cA, cB, bg, cC, bh, cD, bi, cE, bj, aw, s, G, af, bk, ax, H int32
	var bl, ay, I, bm, bn, az, aA, aB, aC, bo, cF, J, bp, l, t, ag int32
	var ah, K, cG, cH, cI, bq, cJ, br, cK, bs, cL, bt, aD, u, L, ai int32
	var bu, aE, N, bv, aF, aG, O, aH, aI, cM, v, bw, bx, by, bz, bA int32
	var bB, cN, bC, bD, cO, e int32
	aJ = 0
	bE = m.G0
	b = bE - 1024
	m.G0 = b
	bF = Fn2089(m, 4, l8)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	if bF != 0 {
		e = b
		goto a
	}
	bH = Fn2089(m, 4, l9)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if bH != 0 {
		e = b
		goto a
	}
	if l6 <= 0 {
		e = b
		goto a
	}
	if l7 <= 0 {
		e = b
		goto a
	}
	if l8 <= 0 {
		e = b
		goto a
	}
	if l9 <= 0 {
		e = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n <= l2 {
		e = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o <= l3 {
		e = b
		goto a
	}
	aK = l2 + l6
	if aK <= 0 {
		e = b
		goto a
	}
	aL = l3 + l7
	if aL <= 0 {
		e = b
		goto a
	}
	if 0 <= l2 {
		goto p
	}
	aM = 0
	aN = aM - l2*l8
	bJ = base.I32_div_s(aN, l6)
	bK = base.I32_div_u_s(aN, l6)
	w = aM
	P = bK + l4
	Q = l8 - bJ
	aj = aK
q:
	if 0 <= l3 {
		goto r
	}
	aO = 0
	aP = base.I32_div_s(aO-l3*l9, l7)
	x = aO
	R = l5 + aP
	S = l9 - aP
	ak = aL
s:
	T = w + aj
	if n < T {
		goto t
	}
	f = Q
	y = aj
u:
	U = x + ak
	if o < U {
		goto v
	}
	g = S
	z = ak
w:
	if y <= 0 {
		e = b
		goto a
	}
	if z <= 0 {
		e = b
		goto a
	}
	p = Fn9502(m, f<<2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	if p == 0 {
		e = b
		goto a
	}
	A = Fn9502(m, g<<2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
	if A == 0 {
		goto x
	}
	if f <= 0 {
		goto j
	}
	if f != 1 {
		goto y
	}
	X = aJ
z:
	bR = base.I32_div_u_s((X+1)*y, f)
	bS = base.I32_div_u_s(y*X, f)
	*(*int32)(unsafe.Add(a, uint32(p+X<<2))) = bR - bS
j:
	if 0 < g {
		goto A
	}
B:
	Fn9443(m, p)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	bC = A
	bD = b
C:
	Fn9443(m, bC)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	e = bD
a:
	m.G0 = e + 1024
	return
b:
	return
p:
	w = l2
	P = l4
	Q = l8
	aj = l6
	goto q
r:
	x = l3
	R = l5
	S = l9
	ak = l7
	goto s
t:
	bL = base.I32_div_s((T-n)*Q, l6)
	f = Q - bL
	y = n - w
	goto u
v:
	bM = base.I32_div_s((U-o)*S, l7)
	g = S - bM
	z = o - x
	goto w
x:
	bC = p
	bD = b
	goto C
y:
	if n < T {
		goto D
	}
	aQ = T
E:
	aR = 1
	V = 0
	W = p
	aS = aJ
F:
	aT = V + (aQ<<(uint(aR)%32) - w<<(uint(aR)%32))
	bP = base.I32_div_u_s(aT, f)
	aU = base.I32_div_u_s(V+y, f)
	*(*int32)(unsafe.Add(a, uint32(W+4))) = bP - aU
	bQ = base.I32_div_u_s(V, f)
	*(*int32)(unsafe.Add(a, uint32(W))) = aU - bQ
	al = aS + 2
	if f&2147483646 != al {
		V = aT
		W = W + 8
		aS = al
		goto F
	}
	if f&1 == 0 {
		goto j
	}
	X = al
	goto z
D:
	aQ = n
	goto E
A:
	aV = 0
	if g != 1 {
		goto G
	}
	aa = aV
H:
	bV = base.I32_div_u_s((aa+1)*z, g)
	bW = base.I32_div_u_s(aa*z, g)
	*(*int32)(unsafe.Add(a, uint32(A+aa<<2))) = bV - bW
I:
	base.MemoryFill(m, b, int32(255), int32(1024))
	a1 = l1 + 2064
	a2 = l1 + 1040
	a3 = l1 + 16
	a4 = l1 + 6200
	an = x
	d = R
J:
	a5 = *(*int32)(unsafe.Add(a, uint32(A+(d-R)<<2)))
	if 0 < a5 {
		goto K
	}
	bA = an
L:
	bB = d + 1
	if bB < R+g {
		an = bA
		d = bB
		goto J
	}
	goto B
G:
	if o < U {
		goto M
	}
	aW = U
N:
	aX = 1
	Y = 0
	Z = A
	aY = aV
O:
	aZ = Y + (aW<<(uint(aX)%32) - x<<(uint(aX)%32))
	bT = base.I32_div_u_s(aZ, g)
	a0 = base.I32_div_u_s(Y+z, g)
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = bT - a0
	bU = base.I32_div_u_s(Y, g)
	*(*int32)(unsafe.Add(a, uint32(Z))) = a0 - bU
	am = aY + 2
	if g&2147483646 != am {
		Y = aZ
		Z = Z + 8
		aY = am
		goto O
	}
	if g&1 == 0 {
		goto I
	}
	aa = am
	goto H
M:
	aW = o
	goto N
K:
	ao = an
	a6 = 0
P:
	if 0 < f {
		goto Q
	}
R:
	bx = 1
	by = ao + bx
	bz = a6 + bx
	if bz < a5 {
		ao = by
		a6 = bz
		goto P
	}
	bA = by
	goto L
Q:
	i = w
	c = P
S:
	a7 = p + (c-P)<<2
	B = *(*int32)(unsafe.Add(a, uint32(a7)))
	if B == 0 {
		v = i
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	if bX != 0 {
		goto T
	}
	ac = 0
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[2])))
	if d < cl {
		h = ac
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	if cm < d {
		h = ac
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[4])))
	if c < cn {
		h = ac
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[5])))
	if co < c {
		h = ac
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[1])))
	if cp != 0 {
		goto U
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+d<<2)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(cu+c))))
	h = cv
d:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[10])))
	if h == cw {
		goto V
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[1])))
	if cx != 0 {
		goto W
	}
	I = h << 2
	bm = b + I
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if bn != -1 {
		O = bn
		goto e
	}
	if l0 != l1 {
		goto X
	}
	aG = h
Y:
	*(*int32)(unsafe.Add(a, uint32(bm))) = aG
	O = aG
e:
	if B <= 0 {
		v = i
		goto c
	}
	aH = 0
Z:
	Fn2120(m, l0, i+aH, ao, O)
	a = m.M
	aI = aH + 1
	cM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if aI < cM {
		aH = aI
		goto Z
	}
	v = i + aI
c:
	bw = c + 1
	if bw < P+f {
		i = v
		c = bw
		goto S
	}
	goto R
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[2])))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[1])))
	if bY == 0 {
		goto aa
	}
	ab = 0
	if d < a8 {
		q = ab
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	if ce < d {
		q = ab
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[4])))
	if c < cf {
		q = ab
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[5])))
	if cg < c {
		q = ab
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[6])))
	bc = 2
	ci = *(*int32)(unsafe.Add(a, uint32(ch+d<<(uint(bc)%32))))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+c<<(uint(bc)%32))))
	q = cj
f:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[10])))
	if ck != q {
		O = q
		goto e
	}
	v = i + B
	goto c
aa:
	a9 = 0
	if d < a8 {
		goto ab
	}
	ap = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	if bZ < d {
		j = ap
		D = a9
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[4])))
	if c < b0 {
		C = 0
		goto k
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[5])))
	if b1 < c {
		C = 0
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+d<<2)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+c))))
	C = b4
k:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[4])))
	if c < b5 {
		j = ap
		D = C
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[5])))
	if b6 < c {
		j = ap
		D = C
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+d<<2)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8+c))))
	j = b9
	D = C
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[10])))
	if j != ba {
		goto ac
	}
	bb = 2130706432
ad:
	if D != ba {
		goto ae
	}
	v = i + B
	goto c
ab:
	j = 0
	D = a9
	goto g
ac:
	ca = *(*int32)(unsafe.Add(a, uint32(a4+j<<2)))
	bb = ca << 24
	goto ad
ae:
	aq = j << 2
	cb = *(*int32)(unsafe.Add(a, uint32(a3+aq)))
	cc = *(*int32)(unsafe.Add(a, uint32(aq+a2)))
	cd = *(*int32)(unsafe.Add(a, uint32(aq+a1)))
	O = cb<<16 + bb + cc<<8 + cd
	goto e
U:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[6])))
	bd = 2
	cr = *(*int32)(unsafe.Add(a, uint32(cq+d<<(uint(bd)%32))))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+c<<(uint(bd)%32))))
	h = cs
	goto d
V:
	v = i + B
	goto c
W:
	ar = 255
	as = int32(uint32(h)>>16) & ar
	at = int32(uint32(h)>>8) & ar
	au = h & ar
	av = int32(uint32(h)>>24) & 127
	be = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	if cy == be {
		goto af
	}
	ay = at<<8 + as<<16 + au + av<<24
l:
	O = ay
	goto e
af:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < E {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + 1
	ax = E
ai:
	H = l0 + ax<<2
	*(*int32)(unsafe.Add(a, uint32(H+1040))) = at
	*(*int32)(unsafe.Add(a, uint32(H+16))) = as
	*(*int32)(unsafe.Add(a, uint32(H+2064))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[11]))) = av
	*(*int32)(unsafe.Add(a, uint32(H+3088))) = 0
	ay = ax
	goto l
m:
	ay = bl
	goto l
ag:
	bf = -1
	k = l0 + 6200
	r = be
	ad = bf
	ae = bf
	F = 260100
aj:
	cz = *(*int32)(unsafe.Add(a, uint32(k-3112)))
	if cz != 0 {
		goto ak
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if r == cA {
		s = ad
		G = ae
		af = F
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k-5160)))
	bg = cB - at
	cC = *(*int32)(unsafe.Add(a, uint32(k-6184)))
	bh = cC - as
	cD = *(*int32)(unsafe.Add(a, uint32(k-4136)))
	bi = cD - au
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	bj = cE - av
	aw = bg*bg + bh*bh + bi*bi + bj*bj
	if F <= aw {
		s = ad
		G = ae
		af = F
		goto h
	}
	if aw != 0 {
		s = ad
		G = r
		af = aw
		goto h
	}
	bl = r
	goto m
al:
	if s != -1 {
		ax = s
		goto ai
	}
	if E == 256 {
		bl = G
		goto m
	}
	goto ah
h:
	bk = r + 1
	if E != bk {
		k = k + 4
		r = bk
		ad = s
		ae = G
		F = af
		goto aj
	}
	goto al
ak:
	s = r
	G = ae
	af = F
	goto h
X:
	az = *(*int32)(unsafe.Add(a, uint32(I+a3)))
	aA = *(*int32)(unsafe.Add(a, uint32(I+a2)))
	aB = *(*int32)(unsafe.Add(a, uint32(I+a1)))
	aC = *(*int32)(unsafe.Add(a, uint32(I+a4)))
	bo = 0
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[1])))
	if cF == bo {
		goto am
	}
	aF = aA<<8 + az<<16 + aB + aC<<24
n:
	aG = aF
	goto Y
am:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < J {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J + 1
	aE = J
ap:
	N = l0 + aE<<2
	*(*int32)(unsafe.Add(a, uint32(N+1040))) = aA
	*(*int32)(unsafe.Add(a, uint32(N+16))) = az
	*(*int32)(unsafe.Add(a, uint32(N+2064))) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[11]))) = aC
	*(*int32)(unsafe.Add(a, uint32(N+3088))) = 0
	aF = aE
	goto n
o:
	aF = bv
	goto n
an:
	bp = -1
	l = l0 + 6200
	t = bo
	ag = bp
	ah = bp
	K = 260100
aq:
	cG = *(*int32)(unsafe.Add(a, uint32(l-3112)))
	if cG != 0 {
		goto ar
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if t == cH {
		u = ag
		L = ah
		ai = K
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l-5160)))
	bq = cI - aA
	cJ = *(*int32)(unsafe.Add(a, uint32(l-6184)))
	br = cJ - az
	cK = *(*int32)(unsafe.Add(a, uint32(l-4136)))
	bs = cK - aB
	cL = *(*int32)(unsafe.Add(a, uint32(l)))
	bt = cL - aC
	aD = bq*bq + br*br + bs*bs + bt*bt
	if K <= aD {
		u = ag
		L = ah
		ai = K
		goto i
	}
	if aD != 0 {
		u = ag
		L = t
		ai = aD
		goto i
	}
	bv = t
	goto o
as:
	if u != -1 {
		aE = u
		goto ap
	}
	if J == 256 {
		bv = L
		goto o
	}
	goto ao
i:
	bu = t + 1
	if J != bu {
		l = l + 4
		t = bu
		ag = u
		ah = L
		K = ai
		goto aq
	}
	goto as
ar:
	u = t
	L = ah
	ai = K
	goto i
}
func Fn3244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, ai, I, b, J, K, L, o, aj, N, f, p, O, ak, c, g int32
	var j, k, P, al, Q, am, an, R, q, S, ao, r, ap, aq, ar, s int32
	var as, T, at, au, h, av, aw, ax, ay, U, az, aA, V, aB, t, aC int32
	var aD, aE, aF, aG, aH, u, aI, W, aJ, aK, X, aL, v, Y, Z, e int32
	var w, l, n, aa, x, y, ab, aM, ac, ad, ae, aN, af, aO, aP, i int32
	var d, aQ, z, ag, aR, A, aS, aT, aU, B, C, aV, D, aW, ah, aX int32
	var E, F, aY, aZ, G int32
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(H) < uint32(l2) {
		goto o
	}
p:
	return 0
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = H
q:
	b = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch J {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(N) < uint32(f+2) {
		i = f
		goto c
	}
	if b == 8722 {
		goto u
	}
	p = b
v:
	O = p - 65377
	if uint32(O) <= 62 {
		goto w
	}
	c = p
x:
	g = 0
	if 65510 < uint32(c) {
		d = g
		goto a
	}
	if 13262 <= uint32(c) {
		goto y
	}
	if uint32(c-167) < 939 {
		goto z
	}
	if uint32(c) < 8208 {
		d = g
		goto a
	}
	j = 25424096
	k = -16416
e:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(k+(j+c<<1)))))
	if P == 65535 {
		d = g
		goto a
	}
	if J == 2 {
		x = f
		y = P
		goto h
	}
	if uint32(N) < uint32(f+3) {
		i = f
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = al + f
	am = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(Q)+2)) = uint8(am)
	an = int32(*(*uint16)(unsafe.Add(a, _consts[13])))
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = R + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	S = -3
	if c == 8254 {
		B = c
		C = S
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(R+5) <= uint32(ao) {
		goto A
	}
	E = S
	F = q
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = E + F
	return 15
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = aZ + 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if uint32(G) < uint32(l2) {
		I = G
		goto q
	}
	goto p
B:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 2118789147
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aY + 4
	goto b
f:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aV) < uint32(D+4) {
		E = C
		F = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = aW + D
	if B != 165 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1548363803
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX + 4
	goto b
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = d + aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ag == 0 {
		goto C
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aR) < uint32(A+z) {
		goto D
	}
	if A != 0 {
		goto E
	}
F:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aT + aU
	goto b
c:
	E = 0
	F = i
	goto i
h:
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + ab
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = 94
	ad = base.I32_div_u_s(y&65535, ac)
	ae = 33
	aN = ad + ae
	*(*uint8)(unsafe.Add(a, uint32(aM+x))) = uint8(aN)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af + ab
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = y - ad*ac + ae
	*(*uint8)(unsafe.Add(a, uint32(af+aO))) = uint8(aP)
	goto b
A:
	if c == 8722 {
		goto G
	}
	v = c
H:
	Y = v - 65377
	if 62 < uint32(Y) {
		e = v
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[14])))
	if uint32(Z) <= 65510 {
		e = Z
		goto j
	}
	d = -3
	goto a
I:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aH) < uint32(u+4) {
		i = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = aI + u
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(W)+2)) = uint8(aJ)
	aK = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(aK)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X + 4
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(X+aL+3))) = uint8(b)
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = 126
	*(*uint8)(unsafe.Add(a, uint32(aF+o))) = uint8(aG)
	goto b
K:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = 92
	*(*uint8)(unsafe.Add(a, uint32(aD+t))) = uint8(aE)
	goto b
M:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 92 {
		goto k
	}
	if b == 126 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == h {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(aw+h))) = uint8(b)
	goto b
l:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ar) < uint32(s+4) {
		i = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = as + s
	if b == 165 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 2118789147
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au + 4
	goto b
P:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == ap {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(aq+r))) = uint8(b)
	goto b
m:
	if uint32(b) < 128 {
		goto P
	}
	if b == 165 {
		goto l
	}
	if b == 8254 {
		goto l
	}
	goto d
n:
	d = 0
	goto a
r:
	if 27 < uint32(b) {
		goto m
	}
	if int32(1)<<(uint(b)%32)&134266880 == 0 {
		goto m
	}
	goto n
s:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto R
	}
	L = 0
S:
	if L != 0 {
		goto n
	}
	if uint32(b) < 128 {
		goto M
	}
	if b == 165 {
		goto K
	}
	if b != 8254 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != aj {
		goto J
	}
	return 15
t:
	if uint32(b) < 128 {
		goto I
	}
	K = 0
	if b == 165 {
		B = b
		C = K
		goto f
	}
	if b != 8254 {
		goto d
	}
	B = b
	C = K
	goto f
R:
	L = base.B2i32(uint32(b) <= 27)
	goto S
u:
	p = 65293
	goto v
w:
	ak = *(*int32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[14])))
	c = ak
	goto x
y:
	if uint32(c) < 19968 {
		d = g
		goto a
	}
	if uint32(c) < 40865 {
		goto T
	}
	if uint32(c) < 63785 {
		d = g
		goto a
	}
	if c == 65510 {
		d = g
		goto a
	}
	j = 25476016
	k = -127570
	goto e
T:
	j = 25434208
	k = -39936
	goto e
z:
	j = 25422208
	k = -334
	goto e
Q:
	return 15
O:
	*(*int32)(unsafe.Add(a, uint32(T))) = 1548363803
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at + 4
	goto b
k:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ax) < uint32(h+4) {
		i = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = ay + h
	az = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint8)(unsafe.Add(a, uint32(U)+2)) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(aA)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V + 4
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(V+aB+3))) = uint8(b)
	goto b
N:
	return 15
L:
	return 15
j:
	if uint32(e) <= 13261 {
		goto U
	}
	w = -3
	if uint32(e) < 19968 {
		d = w
		goto a
	}
	if uint32(e) < 40865 {
		goto V
	}
	if uint32(e) < 63785 {
		d = w
		goto a
	}
	if e == 65510 {
		d = w
		goto a
	}
	l = 25476016
	n = -127570
g:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(n+(l+e<<1)))))
	if aa != 65535 {
		x = q
		y = aa
		goto h
	}
	d = -3
	goto a
G:
	v = 65293
	goto H
U:
	if uint32(e-167) < 939 {
		goto W
	}
	if uint32(e) <= 8207 {
		goto X
	}
	l = 25424096
	n = -16416
	goto g
W:
	l = 25422208
	n = -334
	goto g
X:
	d = -3
	goto a
V:
	l = 25434208
	n = -39936
	goto g
C:
	return 1
D:
	return 15
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aS+z, ag, A)
	goto F
}
func Fn3554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ai, aj, ak, C, al, am, D, c, E, f, l, F, an, G, H, ao int32
	var ap, aq, s, g, ar, t, I, n, as, J, K, h, at, L, au, N int32
	var av, aw, o, p, u, O, b, ax, ay, az, P, aA, aB, Q, d, R int32
	var aC, aD, S, T, aE, v, w, U, V, W, x, y, X, q, aF, Y int32
	var Z, i, aG, aa, aH, ab, aI, aJ, e, z, aK, ac, aL, aM, aN, A int32
	var ad, r, aO, ae, af, j, aP, ag, aQ, ah, aR, aS, k, aT, B int32
	if 1114110 < uint32(l1) {
		c = 21198224
		goto a
	}
	if uint32(l1) <= 210041 {
		goto i
	}
	if uint32(l1) < 917505 {
		goto c
	}
	if uint32(l1) <= 983040 {
		goto j
	}
	if uint32(l1) < 1048573 {
		goto c
	}
	D = 21198448
	if uint32(l1) < 1048577 {
		c = D
		goto a
	}
	if uint32(l1) < 1114109 {
		goto c
	}
	if l1 != 1114110 {
		c = D
		goto a
	}
c:
	c = 21198224
a:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	f = E << 3
	if E == 0 {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
	if l == 0 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))))
	if uint32(l4) < uint32(F&127) {
		goto e
	}
	if l4 == 0 {
		goto k
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))))
	s = aq<<2 + 21839904
	g = l
g:
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(ar) <= uint32(t+g<<3) {
		goto l
	}
	o = t
m:
	if o == 0 {
		goto n
	}
	if g == 0 {
		B = o
		goto h
	}
	p = o
	u = s
	O = g
o:
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1114110 < uint32(b) {
		d = 21198224
		goto b
	}
	if uint32(b) <= 210041 {
		goto p
	}
	if uint32(b) < 917505 {
		goto d
	}
	if uint32(b) <= 983040 {
		goto q
	}
	if uint32(b) < 1048573 {
		goto d
	}
	Q = 21198448
	if uint32(b) < 1048577 {
		d = Q
		goto b
	}
	if uint32(b) < 1114109 {
		goto d
	}
	if b != 1114110 {
		d = Q
		goto b
	}
d:
	d = 21198224
b:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	R = 4
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC<<3)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(p+R))) = uint8(aD)
	S = p + 8
	T = O - 1
	if T != 0 {
		p = S
		u = u + R
		O = T
		goto o
	}
	B = S
h:
	return B
i:
	if uint32(l1) <= 83526 {
		goto r
	}
	if uint32(l1) < 90368 {
		goto c
	}
	if uint32(l1) <= 101874 {
		goto s
	}
	if uint32(l1) < 110576 {
		goto c
	}
	C = 2
	al = *(*int32)(unsafe.Add(a, uint32(l1<<(uint(C)%32))+uint32(_consts[23])))
	c = al<<(uint(C)%32) + 21198224
	goto a
r:
	if uint32(l1) <= 57344 {
		goto t
	}
	if uint32(l1) < 63743 {
		goto c
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[18]))))
	c = aj<<2 + 21198224
	goto a
t:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[17]))))
	c = ai<<2 + 21198224
	goto a
s:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[24]))))
	c = ak<<2 + 21198224
	goto a
j:
	if uint32(l1) <= 917999 {
		goto u
	}
	if l1 != 983040 {
		goto c
	}
	c = 21198448
	goto a
u:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[25]))))
	c = am<<2 + 21198224
	goto a
e:
	if uint32(l1-44032) <= 11171 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aN) <= uint32(A+8) {
		goto w
	}
	k = A
x:
	if k == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(aT)
	B = k + 8
	goto h
k:
	if !(base.I32_extend8_s(F) < 0) {
		ap = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))))
		s = ap<<2 + 21839904
		g = l
		goto g
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))))
	G = 2
	H = an<<(uint(G)%32) + l<<(uint(G)%32)
	ao = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[26])))
	s = H + 21839908
	g = ao
	goto g
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = 3
	K = g + (as-n)>>(uint(J)%32) + 1024
	h = Fn3535(m, n, K<<(uint(J)%32))
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto f
	}
	if h == 0 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h + K<<3
	*(*int32)(unsafe.Add(a, uint32(l2))) = t - n + h
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = aw
	goto m
f:
	return 0
z:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	return L
A:
	if I != 0 {
		goto C
	}
	N = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + N<<3
	goto B
C:
	N = (I - n) >> 3
	goto D
n:
	return 0
p:
	if uint32(b) <= 83526 {
		goto E
	}
	if uint32(b) < 90368 {
		goto d
	}
	if uint32(b) <= 101874 {
		goto F
	}
	if uint32(b) < 110576 {
		goto d
	}
	P = 2
	aA = *(*int32)(unsafe.Add(a, uint32(b<<(uint(P)%32))+uint32(_consts[23])))
	d = aA<<(uint(P)%32) + 21198224
	goto b
E:
	if uint32(b) <= 57344 {
		goto G
	}
	if uint32(b) < 63743 {
		goto d
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[18]))))
	d = ay<<2 + 21198224
	goto b
G:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[17]))))
	d = ax<<2 + 21198224
	goto b
F:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[24]))))
	d = az<<2 + 21198224
	goto b
q:
	if uint32(b) <= 917999 {
		goto H
	}
	if b != 983040 {
		goto d
	}
	d = 21198448
	goto b
H:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[25]))))
	d = aB<<2 + 21198224
	goto b
v:
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = l1 + 21504
	U = 65535
	V = 28
	W = base.I32_div_u_s(w&U, V)
	x = w - W*V
	if x&U != 0 {
		goto I
	}
	y = 2
J:
	if uint32(aE) <= uint32(v+y<<3) {
		goto K
	}
	e = v
L:
	if e == 0 {
		goto M
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(z)
	aK = base.I32_rem_u_s(W, int32(21))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aK + 4449
	ac = 65535
	aL = base.I32_div_u_s(w&ac, int32(588))
	*(*int32)(unsafe.Add(a, uint32(e))) = aL | 4352
	if x&ac == z {
		goto N
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = (x + 4519) & 65535
	return e + 24
I:
	y = 3
	goto J
K:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = 3
	Z = (aF-q)>>(uint(Y)%32) + y + 1024
	i = Fn3535(m, q, Z<<(uint(Y)%32))
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto f
	}
	if i == 0 {
		goto O
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aH != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i + Z<<3
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + (v - q)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = aJ
	goto L
O:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = aa
	return aa
P:
	if X != 0 {
		goto R
	}
	ab = 0
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + ab<<3
	goto Q
R:
	ab = (X - q) >> 3
	goto S
M:
	return 0
N:
	return e + 16
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = 3
	af = (aO-r)>>(uint(ae)%32) + 1025
	j = Fn3535(m, r, af<<(uint(ae)%32))
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto f
	}
	if j == 0 {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aQ != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j + af<<3
	*(*int32)(unsafe.Add(a, uint32(l2))) = j + (A - r)
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = aS
	goto x
T:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = ag
	return ag
U:
	if ad != 0 {
		goto W
	}
	ah = 0
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + ah<<3
	goto V
W:
	ah = (ad - r) >> 3
	goto X
y:
	return 0
}
func Fn3577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, bc, L, bd, ae, N, af, ag, O, P, Q, ah, R, B, d int32
	var n, o, be, bf, C, ai, S, aj, p, bg, ak, T, al, q, bh, am int32
	var U, an, r, bi, ao, V, ap, s, t, D, E, h, k, u, aq, ar int32
	var as, W, at, X, bj, F, l, v, bk, Y, au, w, i, Z, av, aw int32
	var ax, bl, ay, bm, aa, ab, az, x, bn, bo, aA, aB, aC, G, y, z int32
	var aD, aE, bp, aF, bq, aG, aH, H, br, aI, A, bs, ac, aJ, aK, ad int32
	var aL, aM, aN, I, J, aO, aP, e, f, j, aQ, aR, aS, bt, bu, aT int32
	var aU, bv, bw, aV, aW, bx, by, aX, aY, bz, bA, aZ, a0, bB, bC, a1 int32
	var a2, bD, bE, a3, a4, bF, bG, g, bH, a5, a6, bI, a7, bJ, a8, a9 int32
	var K, bK, c int32
	var ba int64
	bb = m.G0
	b = bb - 16
	m.G0 = b
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l3))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if uint32(l1) < uint32(l2) {
		goto n
	}
	aO = l3
o:
	if aO-l3 != 16 {
		goto p
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a5 != 0 {
		a9 = a5
		goto j
	}
	a6 = Fn3536(m, 1, 16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6
	a7 = Fn2990(m, a6)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	if a7 != 0 {
		c = a7
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a8 != 0 {
		a9 = a8
		goto j
	}
	c = 2
	goto a
p:
	g = 14
	goto b
k:
	f = 0
	j = int32(uint32(aP-e) >> 1)
	aQ = j & 65535
	if aQ == f {
		c = f
		goto a
	}
	aR = 1
	aS = e + aQ<<(uint(aR)%32) - 2
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+14)))
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(bu)
	*(*uint16)(unsafe.Add(a, uint32(l3)+14)) = uint16(bt)
	aT = (j - aR) & 65535
	if aT == 0 {
		c = f
		goto a
	}
	aU = e + aT<<1 - 2
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+12)))
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(bw)
	*(*uint16)(unsafe.Add(a, uint32(l3)+12)) = uint16(bv)
	aV = (j + 65534) & 65535
	if aV == 0 {
		c = f
		goto a
	}
	aW = e + aV<<1 - 2
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+10)))
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(by)
	*(*uint16)(unsafe.Add(a, uint32(l3)+10)) = uint16(bx)
	aX = (j + 65533) & 65535
	if aX == 0 {
		c = f
		goto a
	}
	aY = e + aX<<1 - 2
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+8)))
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(bA)
	*(*uint16)(unsafe.Add(a, uint32(l3)+8)) = uint16(bz)
	aZ = (j + 65532) & 65535
	if aZ == 0 {
		c = f
		goto a
	}
	a0 = e + aZ<<1 - 2
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(a0))))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+6)))
	*(*uint16)(unsafe.Add(a, uint32(a0))) = uint16(bC)
	*(*uint16)(unsafe.Add(a, uint32(l3)+6)) = uint16(bB)
	a1 = (j + 65531) & 65535
	if a1 == 0 {
		c = f
		goto a
	}
	a2 = e + a1<<1 - 2
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(bE)
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(bD)
	a3 = (j + 65530) & 65535
	if a3 == 0 {
		c = f
		goto a
	}
	a4 = e + a3<<1 - 2
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+2)))
	*(*uint16)(unsafe.Add(a, uint32(a4))) = uint16(bG)
	*(*uint16)(unsafe.Add(a, uint32(l3)+2)) = uint16(bF)
	c = f
	goto a
n:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bc != 58 {
		goto q
	}
	L = l1 + 1
	if uint32(l2) <= uint32(L) {
		goto r
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bd == 58 {
		goto s
	}
	ae = L
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	g = 10
	goto b
q:
	O = l1
	P = 0
	Q = 0
u:
	if uint32(l2) <= uint32(O) {
		goto v
	}
	ah = O
	R = Q
	B = P
w:
	if R == 16 {
		goto x
	}
	d = ah
	n = R
y:
	o = l3 + n
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if be == 58 {
		goto z
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[27]))))
	if C == 255 {
		goto A
	}
	S = 0
	aj = 1
	p = d + aj
	if uint32(l2) <= uint32(p) {
		s = p
		t = C
		D = S
		E = aj
		goto g
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[27]))))
	if ak == 255 {
		goto B
	}
	T = C<<4 | ak
	al = 2
	q = d + al
	if uint32(l2) <= uint32(q) {
		s = q
		t = T
		D = S
		E = al
		goto g
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[27]))))
	if am == 255 {
		goto C
	}
	U = T<<4 | am
	an = 3
	r = d + an
	if uint32(l2) <= uint32(r) {
		s = r
		t = U
		D = S
		E = an
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[27]))))
	if ao == 255 {
		goto D
	}
	V = 4
	ap = d + V
	s = ap
	t = U<<(uint(V)%32) | ao
	D = base.B2i32(uint32(ap) < uint32(l2))
	E = V
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	if D == 0 {
		goto E
	}
	h = s
	k = E
	u = t
e:
	aq = 13
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ar != 58 {
		goto F
	}
	ac = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	if uint32(l2) <= uint32(ac) {
		g = aq
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(u)
	aJ = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + aJ
	aK = n + aJ
	if aK != 16 {
		d = ac
		n = aK
		goto y
	}
	g = 11
	goto b
s:
	N = 2
	af = l3 + N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	ag = l1 + N
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	O = ag
	P = af
	Q = N
	goto u
r:
	ae = l1
	goto t
h:
	if J != 0 {
		aP = I
		e = J
		goto k
	}
	aO = I
	goto o
v:
	I = l3 + Q
	J = P
	goto h
G:
	aN = o + 2
	aP = aN
	e = aN
	goto k
x:
	g = 11
	goto b
H:
	ad = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	aL = n + 2
	aM = aL + l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	if uint32(ad) < uint32(l2) {
		ah = ad
		R = aL
		B = aM
		goto w
	}
	goto G
E:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(t)
	I = o + 2
	J = B
	goto h
z:
	if B == 0 {
		goto H
	}
	g = 12
	goto b
A:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = d
	k = ai
	u = ai
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	h = p
	k = 1
	u = C
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = q
	k = 2
	u = T
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	h = r
	k = 3
	u = U
	goto e
F:
	if ar != 46 {
		g = aq
		goto b
	}
	if k == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h - k
	if 12 < uint32(n) {
		goto J
	}
	as = b + 12
	W = 18
	at = b + 8
	X = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(l2) <= uint32(X) {
		y = X
		z = W
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	F = bj
	l = X
	v = 0
K:
	if v != 0 {
		goto L
	}
	au = l
M:
	w = 65535
	i = au
N:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((Z-58)&255) <= 245 {
		goto O
	}
	aw = 65535
	ax = w & aw
	if ax != aw {
		goto P
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[28]))))
	aa = bm
Q:
	ab = i + 1
	if uint32(ab) < uint32(l2) {
		w = aa
		i = ab
		goto N
	}
	az = aa
	x = ab
R:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	bo = bn<<8 + az
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(bo)
	if v&-3 == 1 {
		goto S
	}
	aA = 0
T:
	aB = F + aA
	aC = v + 1
	if uint32(x) < uint32(l2) {
		F = aB
		l = x
		v = aC
		goto K
	}
	if aC != 4 {
		y = x
		z = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = x
	*(*int32)(unsafe.Add(a, uint32(as))) = aB
	A = 0
i:
	if A != 0 {
		c = A
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = bs
	J = B
	goto h
I:
	g = 16
	goto b
J:
	g = 15
	goto b
d:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aD != 0 {
		aH = aD
		goto l
	}
	aE = Fn3536(m, 1, 16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = Fn2990(m, aE)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	if aF != 0 {
		aI = aF
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aG != 0 {
		aH = aG
		goto l
	}
	A = 2
	goto i
f:
	y = G
	z = 16
	goto d
L:
	if 3 < uint32(v) {
		G = l
		goto f
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bk != 46 {
		G = l
		goto f
	}
	Y = l + 1
	if uint32(l2) <= uint32(Y) {
		y = Y
		z = W
		goto d
	}
	au = Y
	goto M
O:
	av = 65535
	if w&av != av {
		az = w
		x = i
		goto R
	}
	G = i
	goto f
P:
	if ax == 0 {
		G = i
		goto f
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[28]))))
	ay = base.I32_extend16_s(bl + w*10)
	if ay <= 255 {
		aa = ay
		goto Q
	}
	y = i
	z = 17
	goto d
S:
	aA = 2
	goto T
m:
	A = aI
	goto i
l:
	H = Fn2951(m, aH)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	if H == 0 {
		A = 2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = y
	aI = 12
	goto m
c:
	return 0
j:
	K = Fn2951(m, a9)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	if K != 0 {
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = g
		*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
		*(*int32)(unsafe.Add(a, uint32(K))) = bH
		c = 12
		goto a
	}
	c = 2
	goto a
}
func Fn3716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, p, q, V, W, X, Y, Z, aa, C, bq, br, ab, ac, D, E int32
	var F, ad, b, c, e, d, ae, bs, r, h, bt, G, s, t, af, ag int32
	var ah, ai, aj, ak, H, bu, bv, al, am, bw, I, u, v, an, ao, ap int32
	var aq, ar, as, J, bx, by, at, au, av, bz, aw, ax, ay, az, aA, aB int32
	var K, bA, bB, aC, aD, w, aE, bC, bD, L, aF, i, bE, N, aG, aH int32
	var aI, aJ, aK, aL, O, bF, bG, aM, aN, x, aO, bH, bI, aP, y, aQ int32
	var aR, bJ, bK, bL, P, aS, aT, aU, aV, aW, aX, Q, bM, bN, aY, aZ int32
	var R, a0, a1, z, a2, bO, bP, bQ, a3, a4, a5, a6, a7, a8, S, bR int32
	var bS, a9, ba, A, bb, bT, bU, T, bc, bV, bd, be, j, k, bf, l int32
	var n, bW, bg, bh, bi, bj, bk, bl, bm, U, bX, bY, bn, bo, B, bp int32
	var bZ, b0, f, g int32
	o = l1 << 1
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(p-q) < uint32(o) {
		goto i
	}
	D = q
	E = p
j:
	if l1 != 0 {
		goto k
	}
	l = D
	n = E
l:
	if l3 == 0 {
		f = l
		g = n
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bW == 0 {
		f = l
		g = n
		goto a
	}
	if uint32(n-l) <= 2 {
		goto m
	}
	B = l
	bp = n
n:
	bZ = 66
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(bZ)
	b0 = 10267
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(b0)
	f = B + 3
	g = bp
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	return
i:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	W = 1
	X = p - V - 16
	Y = int32(uint32(X) >> (uint(W) % 32))
	if uint32(o) < uint32(Y) {
		goto o
	}
	Z = o
p:
	aa = Z + X
	C = Fn9507(m, V, W, aa, 17)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	if C == 0 {
		f = q
		g = p
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = C
	ab = 16
	ac = C + ab
	D = ac + (q - br) - ab
	E = ac + aa
	goto j
o:
	Z = Y
	goto p
b:
	return
k:
	F = l0
	ad = l1
	b = D
	c = E
	e = o + 2
q:
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(d) <= 1119 {
		goto r
	}
	if uint32(d+-8192) <= 4351 {
		r = d<<1 + 22072672
		goto e
	}
	if uint32(d-19968) <= 20991 {
		r = d<<1 + 22057824
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(d) < uint32(ae) {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(bs) <= uint32(d) {
		goto f
	}
	r = (d-ae)<<1 + 22139744
e:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if h != 0 {
		goto s
	}
f:
	if d <= 65292 {
		goto t
	}
	switch d - 65504 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	if d == 65293 {
		goto x
	}
	if d == 65340 {
		i = 8512
		goto c
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3937(m, d, 2741, l2)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	G = e - 4
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(G) <= uint32(s-t) {
		j = t
		k = s
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ag = 1
	ah = s - af - 16
	ai = int32(uint32(ah) >> (uint(ag) % 32))
	if uint32(G) < uint32(ai) {
		goto z
	}
	aj = G
A:
	ak = aj + ah
	H = Fn9507(m, af, ag, ak, 17)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if H == 0 {
		f = t
		g = s
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = H
	al = 16
	am = H + al
	j = am + (t - bv) - al
	k = am + ak
d:
	bf = ad - 1
	if bf != 0 {
		F = F + 4
		ad = bf
		b = j
		c = k
		e = e - 2
		goto q
	}
	l = j
	n = k
	goto l
g:
	j = bd + 1
	k = be
	goto d
B:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bQ != 1 {
		goto C
	}
	T = b
	bc = c
D:
	bV = 92
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bV)
	bd = T
	be = bc
	goto g
E:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bL != 4 {
		goto F
	}
	z = b
	a2 = c
G:
	bO = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bO)
	bP = h & 127
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(bP)
	j = z + 2
	k = a2
	goto d
c:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bE != 3 {
		goto H
	}
	y = b
	aQ = c
I:
	aR = 127
	bJ = i & aR
	*(*uint8)(unsafe.Add(a, uint32(y)+1)) = uint8(bJ)
	bK = int32(uint32(i)>>8) & aR
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bK)
	j = y + 2
	k = aQ
	goto d
J:
	if 32895 < uint32(h) {
		goto E
	}
	i = h
	goto c
h:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bz != 0 {
		goto K
	}
	L = b
	aF = c
L:
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(av)
	bd = L
	be = aF
	goto g
s:
	if uint32(h) <= 32896 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	Fn3937(m, d, 2741, l2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	I = e - 4
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(I) <= uint32(u-v) {
		j = v
		k = u
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ao = 1
	ap = u - an - 16
	aq = int32(uint32(ap) >> (uint(ao) % 32))
	if uint32(I) < uint32(aq) {
		goto O
	}
	ar = I
P:
	as = ar + ap
	J = Fn9507(m, an, ao, as, 17)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if J == 0 {
		f = v
		g = u
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = J
	at = 16
	au = J + at
	j = au + (v - by) - at
	k = au + as
	goto d
r:
	r = d<<1 + 22086816
	goto e
w:
	i = 8780
	goto c
v:
	i = 8562
	goto c
u:
	i = 8561
	goto c
x:
	i = 8541
	goto c
t:
	if d == 0 {
		goto Q
	}
	if d == 165 {
		goto B
	}
	if d != 8741 {
		goto y
	}
	i = 8514
	goto c
Q:
	av = 0
	goto h
z:
	aj = ai
	goto A
R:
	if 127 < uint32(h) {
		goto J
	}
	av = h
	goto h
M:
	if 8352 < uint32((h-128)&65535) {
		goto R
	}
	goto N
O:
	ar = aq
	goto P
K:
	if uint32(c-b) < uint32(e) {
		goto S
	}
	w = b
	aE = c
T:
	bC = 66
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(bC)
	bD = 10267
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(bD)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	L = w + 3
	aF = aE
	goto L
S:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ax = 1
	ay = c - aw - 16
	az = int32(uint32(ay) >> (uint(ax) % 32))
	if uint32(e) < uint32(az) {
		goto U
	}
	aA = e
V:
	aB = aA + ay
	K = Fn9507(m, aw, ax, aB, 17)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if K == 0 {
		f = b
		g = c
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = K
	aC = 16
	aD = K + aC
	w = aD + (b - bB) - aC
	aE = aD + aB
	goto T
U:
	aA = az
	goto V
H:
	N = e + 1
	if uint32(c-b) < uint32(N) {
		goto W
	}
	x = b
	aO = c
X:
	bH = 66
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(bH)
	bI = 9243
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bI)
	aP = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aP
	y = x + aP
	aQ = aO
	goto I
W:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aH = 1
	aI = c - aG - 16
	aJ = int32(uint32(aI) >> (uint(aH) % 32))
	if uint32(N) < uint32(aJ) {
		goto Y
	}
	aK = N
Z:
	aL = aK + aI
	O = Fn9507(m, aG, aH, aL, 17)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if O == 0 {
		f = b
		g = c
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = O
	aM = 16
	aN = O + aM
	x = aN + (b - bG) - aM
	aO = aN + aL
	goto X
Y:
	aK = aJ
	goto Z
F:
	P = e + 2
	if uint32(c-b) < uint32(P) {
		goto aa
	}
	R = b
	a0 = c
ab:
	*(*int32)(unsafe.Add(a, uint32(R))) = 1143481371
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = a1
	z = R + a1
	a2 = a0
	goto G
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aT = 1
	aU = c - aS - 16
	aV = int32(uint32(aU) >> (uint(aT) % 32))
	if uint32(P) < uint32(aV) {
		goto ac
	}
	aW = P
ad:
	aX = aW + aU
	Q = Fn9507(m, aS, aT, aX, 17)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if Q == 0 {
		f = b
		g = c
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Q
	aY = 16
	aZ = Q + aY
	R = aZ + (b - bN) - aY
	a0 = aZ + aX
	goto ab
ac:
	aW = aV
	goto ad
C:
	if uint32(c-b) < uint32(e) {
		goto ae
	}
	A = b
	bb = c
af:
	bT = 74
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(bT)
	bU = 10267
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(bU)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	T = A + 3
	bc = bb
	goto D
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a4 = 1
	a5 = c - a3 - 16
	a6 = int32(uint32(a5) >> (uint(a4) % 32))
	if uint32(e) < uint32(a6) {
		goto ag
	}
	a7 = e
ah:
	a8 = a7 + a5
	S = Fn9507(m, a3, a4, a8, 17)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	if S == 0 {
		f = b
		g = c
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = S
	a9 = 16
	ba = S + a9
	A = ba + (b - bS) - a9
	bb = ba + a8
	goto af
ag:
	a7 = a6
	goto ah
m:
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bh = 1
	bi = 3
	bj = n - bg - 16
	bk = int32(uint32(bj) >> (uint(bh) % 32))
	if uint32(bk) <= uint32(bi) {
		goto ai
	}
	bl = bk
aj:
	bm = bl + bj
	U = Fn9507(m, bg, bh, bm, 17)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	if U == 0 {
		f = l
		g = n
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = U
	bn = 16
	bo = U + bn
	B = bo + (l - bY) - bn
	bp = bo + bm
	goto n
ai:
	bl = bi
	goto aj
}
func Fn3786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, P, ag, j, Q, R, c, k, l, q, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, f, r, s, S, t int32
	var T, u, v, ax, U, w, x, V, y, W, z, A, ay, X, B, C int32
	var Y, D, Z, E, F, G, H, az, aA, d, e, aa, g, I, i, J int32
	var n, o, aB, aC, ab, ac, K, L, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, h, N, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, O, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, ad, bn, bo, bp, bq, br, bs int32
	var bt, bu, b, p, bv int32
	ae = m.G0
	m.G0 = ae - 32
	af = m.G0
	if af < 0 {
		goto o
	}
	if uint32(l0) <= 1119 {
		j = l0<<1 + 22086816
		goto g
	}
	if uint32(l0+-8192) <= 4351 {
		j = l0<<1 + 22072672
		goto g
	}
	if uint32(l0-19968) <= 20991 {
		j = l0<<1 + 22057824
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[29]))
	if l0 < P {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, _consts[30]))
	if ag <= l0 {
		goto j
	}
	j = (l0-P)<<1 + 22139744
g:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if Q != 0 {
		c = Q
		goto c
	}
j:
	R = 0
	if l0 <= 65339 {
		goto p
	}
	switch l0 - 65504 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	if l0 != 65340 {
		c = R
		goto c
	}
	c = 8512
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k&15 != 1 {
		goto t
	}
	l = k & -256
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = l
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	if l0 == 8419 {
		goto u
	}
	if k&65280 != 0 {
		goto v
	}
w:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, q, at)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	f = 0
x:
	if base.B2i32(l0 != 35)&base.B2i32(9 < uint32(l0-48)) == 0 {
		goto y
	}
	switch l0 - 169 {
	case 0:
		d = 10204
		e = f
		goto e
	default:
	case 5:
		goto z
	}
	if uint32(l0-8194) <= 4759 {
		goto A
	}
	if uint32(l0-126980) <= 1724 {
		goto B
	}
	if 1565 < uint32(l0-1042477) {
		goto d
	}
	X = l0 - 983040
	B = 13
	C = 0
C:
	Y = B + C
	D = int32(uint32(Y) >> 1)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(Y&-2)+uint32(_consts[31]))))
	if X < Z {
		goto D
	}
	if uint32(X) <= uint32(Z) {
		goto E
	}
	E = B
	F = D + 1
F:
	if F <= E {
		B = E
		C = F
		goto C
	}
d:
	G = 1
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if H&255 != G {
		g = c
		I = G
		i = H
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if az == 0 {
		g = c
		I = G
		i = H
		goto h
	}
f:
	b = 0
b:
	p = b
i:
	bv = m.G0
	m.G0 = bv + 32
	return p
o:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	c = 8780
	goto c
r:
	c = 8562
	goto c
q:
	c = 8561
	goto c
G:
	c = 8514
	goto c
H:
	c = 8559
	goto c
p:
	if l0 == 165 {
		goto H
	}
	if l0 == 8741 {
		goto G
	}
	if l0 != 65293 {
		c = R
		goto c
	}
	c = 8541
	goto c
h:
	J = 0
	if base.B2i32(I&base.B2i32(41376 < g) == J)&base.B2i32(J < g) == J {
		goto I
	}
	if 127 < uint32(g) {
		h = g
		goto k
	}
	K = g
l:
	if i&65280 != 0 {
		goto J
	}
K:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, K, aP)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 <= aR {
		goto L
	}
	p = -1
	goto i
e:
	aa = base.I32_div_s(d, int32(94))
	g = aa<<8 + 8448 | (d + aa*-94 + 33) - 5632
	I = 0
	i = e
	goto h
E:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[32]))))
	d = aA
	e = f
	goto e
t:
	f = k
	goto x
u:
	switch q - 35 {
	case 0:
		d = 9660
		e = l
		goto e
	default:
	case 13:
		goto M
	}
	d = q + 10101
	e = l
	goto e
M:
	d = 10288
	e = l
	goto e
v:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, 27, ah)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, 40, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, 66, ap)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 0 {
		goto d
	}
	goto w
a:
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = f | 1
	goto d
z:
	d = 10205
	e = f
	goto e
A:
	r = 111
	s = 0
N:
	S = r + s
	t = int32(uint32(S) >> 1)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S&-2)+uint32(_consts[33]))))
	if l0 < T {
		goto O
	}
	if uint32(l0) <= uint32(T) {
		goto P
	}
	u = r
	v = t + 1
Q:
	if v <= u {
		r = u
		s = v
		goto N
	}
	goto d
P:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[34]))))
	d = ax
	e = f
	goto e
O:
	u = t - 1
	v = s
	goto Q
B:
	U = l0 - 65536
	w = 507
	x = 0
R:
	V = w + x
	y = int32(uint32(V) >> 1)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V&-2)+uint32(_consts[35]))))
	if U < W {
		goto S
	}
	if uint32(U) <= uint32(W) {
		goto T
	}
	z = w
	A = y + 1
U:
	if A <= z {
		w = z
		x = A
		goto R
	}
	goto d
T:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[36]))))
	d = ay
	e = f
	goto e
S:
	z = y - 1
	A = x
	goto U
D:
	E = D - 1
	F = C
	goto F
k:
	if uint32(h-161) <= 62 {
		goto V
	}
	if 32382 < uint32(h) {
		goto f
	}
	if i&65280 != 512 {
		goto W
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	ad = -1
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bp = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, int32(uint32(h)>>8), bn)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp < 0 {
		b = ad
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, h&127, br)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt < 0 {
		b = ad
		goto b
	}
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto f
X:
	aT = Fn3932(m, l0, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if 0 <= aT {
		goto f
	}
	p = -1
	goto i
I:
	n = 1
	o = 22140208
Y:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if l0 == aB {
		goto Z
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if l0 == aC {
		ac = n
		goto n
	}
	ab = n + 2
	if ab != 95 {
		n = ab
		o = o + 4
		goto Y
	}
	if l0 != 0 {
		goto X
	}
	K = 0
	goto l
n:
	if l0 != 0 {
		goto aa
	}
	K = 0
	goto l
Z:
	ac = n - 1
	goto n
aa:
	h = ac + 11553
	goto k
J:
	L = -1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, 27, aD)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		b = L
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, 40, aH)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ < 0 {
		b = L
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aN = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, 66, aL)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 0 {
		b = L
		goto b
	}
	goto K
V:
	if i&65280 != 256 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 256
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a9 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, h&127, a7)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if 0 <= a9 {
		goto f
	}
	p = -1
	goto i
ab:
	N = -1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, 27, aV)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX < 0 {
		b = N
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, 40, aZ)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 < 0 {
		b = N
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, 73, a3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 < 0 {
		b = N
		goto b
	}
	goto ac
W:
	O = -1
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, 27, bb)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd < 0 {
		b = O
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, 36, bf)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh < 0 {
		b = O
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, 66, bj)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl < 0 {
		b = O
		goto b
	}
	goto m
	goto m
}
func Fn4643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aI, c, A, aJ, o, aK, l, e, aL, aM, p, aN, O, aO, B, C int32
	var P, Q, R, q, S, r, T, aP, D, aQ, s, aR, U, aS, aT, V int32
	var t, aU, aV, aW, aX, aY, W, u, aZ, a0, a1, a2, a3, X, Y, a4 int32
	var E, a5, a6, Z, a7, aa, a8, a9, ab, v, F, ba, bb, ac, bc, bd int32
	var ad, G, be, H, ae, af, bf, ag, bg, bh, bi, b, ah, ai, bj, bk int32
	var bl, aj, bm, bn, bo, n, bp, bq, br, bs, ak, bt, bu, al, bv, w int32
	var bw, am, bx, by, an, x, bz, bA, bB, bC, bD, I, f, bE, bF, ao int32
	var bG, ap, bH, aq, ar, bI, d, bJ, bK, as, at, bL, bM, au, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, J, g, b0, b1, av int32
	var b2, aw, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, ax, cf int32
	var y, ay, cg, az, ch, ci, K, h, cj, aA, ck, z, aB, cl, aC, cm int32
	var i, cn, aD, co, cp, cq, cr, L, j, cs, ct, aE, cu, aF, cv, cw int32
	var cx, N, k, cy, cz, aG, cA, aH, cB int32
	_ = bk
	aI = m.G0
	c = aI - 96
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A-6) <= 4294967292 {
		goto z
	}
	l = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aL == 8 {
		goto A
	}
	D = e
B:
	if D != 0 {
		goto C
	}
	Fn9530(m, 9, 1, 0, 18, l)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	return
z:
	Fn9529(m, 3, 5)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	o = 0
	Fn9530(m, 1, o, o, o, o)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		goto b
	}
a:
	return
h:
	u = l0 + 80
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch aZ - 7 {
	case 0:
		X = 1
		goto D
	case 1:
		goto E
	default:
	}
	X = 0
D:
	Y = X
F:
	if Y == 0 {
		goto G
	}
	if A != 3 {
		goto H
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(a9-16)))
	if ab != 0 {
		ae = ab
		af = 9069404
		goto i
	}
I:
	ag = 0
	Fn11878(m, ag, 8916859, ag)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
C:
	aX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn9530(m, 3, 1, aX+16, 0, l)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
d:
	s = l0 - -64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR != 6 {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if V != 0 {
		t = V
		goto j
	}
	W = 0
	goto h
A:
	if e == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	p = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if p == e {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aN&1 != 0 {
		goto K
	}
	R = p
L:
	q = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(q == e)
	if q == e {
		r = S
		goto e
	}
	if q != 0 {
		R = q
		goto L
	}
	r = S
e:
	T = r
M:
	if T != 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, _consts[37]))
	D = aP
	goto B
K:
	O = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if O == 0 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+288))
	B = aO
	C = O - 1
O:
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	Q = base.B2i32(P == e)
	if P == e {
		r = Q
		goto e
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto O
	}
	r = Q
	goto e
N:
	T = 0
	goto M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aV = Fn28022(m, t+16)
	a = m.M
	if aU == aV {
		W = t
		goto h
	}
	Fn9530(m, 9, 2, 0, 16, s)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
J:
	U = Fn9547(m, s, 2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if U != 0 {
		t = U
		goto j
	}
	Fn9530(m, 9, 2, 0, 16, s)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	a2 = *(*int32)(unsafe.Add(a, _consts[38]))
	a3 = Fn11699(m, a1, a2)
	a = m.M
	Y = a3
	goto F
G:
	Fn9530(m, 9, 3, 0, 10, u)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
k:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(ah)+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = W + 16
	bk = Fn11852(m, c+92, 0, 9262245, c+80)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
P:
	aj = Fn27163(m, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if aj != 0 {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+92))
	n = Fn27164(m, b, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	Fn9443(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if n == 0 {
		goto R
	}
	if n == 0 {
		goto S
	}
	bu = *(*int32)(unsafe.Add(a, uint32(n)+28))
	al = bu
T:
	if al != 4 {
		goto l
	}
	Fn27143(m, n)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bw == 7 {
		goto U
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(ar)+256))
	d = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, ar, u, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[39]))
	if bK != 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+64))
	at = *(*int32)(unsafe.Add(a, uint32(as)+20))
	if at != 0 {
		goto V
	}
	au = as
W:
	bN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bO = m.T0[bN].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[39]))
	if bQ != 0 {
		goto f
	}
X:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bT = m.T0[bS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn4644(m, b, bT)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == -1 {
		goto Y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	m.T0[b5].(func(*base.Module, int32))(m, d)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, _consts[39]))
	if cb == 0 {
		goto X
	}
f:
	Fn11467(m, d)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
m:
	cd = Fn27166(m, b, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 1 {
		goto Z
	}
	ax = Fn27163(m, b)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ax == 0 {
		goto n
	}
	y = ax
	ay = 0
aa:
	if y == 0 {
		goto ab
	}
	cg = *(*int32)(unsafe.Add(a, uint32(y)+28))
	az = cg
ac:
	if az == 1 {
		i = ay
		goto c
	}
	if b == 0 {
		goto ad
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if ch == 0 {
		goto ae
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+724))
	K = ci
o:
	h = Fn4572(m, K)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aA = 16
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h + aA
	Fn8929(m, 0, 2, 8576414, c+aA)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	z = 1
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aB&64 != 0 {
		i = z
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = cl - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		i = z
		goto c
	}
	if aB&128 != 0 {
		goto af
	}
	Fn9443(m, h)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	i = z
c:
	Fn27143(m, y)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aD = Fn27163(m, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aD != 0 {
		y = aD
		ay = i
		goto aa
	}
	if i&1 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ag:
	bh = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bh == 1 {
		b = H
		ah = v
		ai = G
		goto k
	}
	Fn9538(m, 4, 8602261, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
i:
	bf = *(*int32)(unsafe.Add(a, _consts[40]))
	b = ae
	ah = bf
	ai = af
	goto k
p:
	if A != 5 {
		goto ah
	}
	F = l0 + 112
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ba == 6 {
		goto ai
	}
	ac = Fn9547(m, F, 5)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ac != 0 {
		ad = ac
		goto q
	}
	Fn9530(m, 9, 5, 0, 4, F)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
H:
	E = l0 + 96
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if a5 == 6 {
		goto aj
	}
	Z = Fn9547(m, E, 4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if Z != 0 {
		v = Z
		goto p
	}
	aa = 4
	Fn9530(m, 9, aa, 0, aa, E)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
aj:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	v = a6
	goto p
ah:
	G = 9069404
ak:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(be-16)))
	if H == 0 {
		goto I
	}
	if v != 0 {
		goto ag
	}
	ae = H
	af = G
	goto i
q:
	G = ad + 16
	goto ak
ai:
	bb = *(*int32)(unsafe.Add(a, uint32(F)))
	ad = bb
	goto q
Q:
	Fn27143(m, aj)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto P
Z:
	if b == 0 {
		goto al
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if cw == 0 {
		goto am
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+724))
	N = cx
r:
	k = Fn4572(m, N)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k + 16
	Fn8929(m, 0, 2, 8576392, c+32)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aG&64 != 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	aH = cA - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto s
	}
	if aG&128 != 0 {
		goto an
	}
	Fn9443(m, k)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Fn27143(m, n)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if b == 0 {
		goto ao
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if cq == 0 {
		goto ap
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+724))
	L = cr
t:
	j = Fn4572(m, L)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 16
	Fn8929(m, 0, 2, 8576414, c)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aE&64 != 0 {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = cu - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto g
	}
	if aE&128 != 0 {
		goto aq
	}
	Fn9443(m, j)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
R:
	if b == 0 {
		goto ar
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ak = bs
as:
	if ak != 4 {
		goto l
	}
	Fn27143(m, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ar:
	ak = 1
	goto as
S:
	al = 7
	goto T
U:
	am = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if am == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	by = *(*int32)(unsafe.Add(a, uint32(w)+16))
	an = am
	x = by
at:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	if bz == 0 {
		goto u
	}
	bA = Fn4644(m, b, x)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != -1 {
		goto u
	}
	if b == 0 {
		goto au
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if bC == 0 {
		goto av
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+724))
	I = bD
v:
	f = Fn4572(m, I)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f + 16
	Fn8929(m, 0, 2, 8576070, c+48)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ao&64 != 0 {
		goto w
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = bG - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto w
	}
	if ao&128 != 0 {
		goto aw
	}
	Fn9443(m, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	aq = an - 1
	if aq != 0 {
		an = aq
		x = x + (bx<<1&8 ^ 24)
		goto at
	}
	goto m
au:
	I = 9328803
	goto v
av:
	I = 9303208
	goto v
aw:
	Fn28045(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
V:
	m.T0[at].(func(*base.Module, int32))(m, d)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+64))
	au = bM
	goto W
Y:
	Fn11467(m, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if b == 0 {
		goto ax
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if bY == 0 {
		goto ay
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+724))
	J = bZ
x:
	g = Fn4572(m, J)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g + 16
	Fn8929(m, 0, 2, 8576070, c - -64)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if av&64 != 0 {
		goto y
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto y
	}
	if av&128 != 0 {
		goto az
	}
	Fn9443(m, g)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ax:
	J = 9328803
	goto x
ay:
	J = 9303208
	goto x
az:
	Fn28045(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
ab:
	az = 7
	goto ac
ad:
	K = 9328803
	goto o
ae:
	K = 9303208
	goto o
af:
	Fn28045(m, h)
	a = m.M
	i = z
	goto c
ao:
	L = 9328803
	goto t
ap:
	L = 9303208
	goto t
aq:
	Fn28045(m, j)
	a = m.M
	goto g
al:
	N = 9328803
	goto r
am:
	N = 9303208
	goto r
an:
	Fn28045(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, cq, b, aV, cr, cs, ct, aW, t, aX, z, aY, J, aZ, cu, a0 int32
	var a1, s, n, o, p, q, r, cv, cw, l, a2, cx, cy, d, a3, A int32
	var a4, K, L, a5, cz, a6, cA, a7, N, a8, O, a9, ba, P, Q, bb int32
	var cB, bc, cC, bd, R, be, S, cD, T, u, bf, U, V, bg, cE, bh int32
	var cF, bi, W, bj, X, cG, bk, Y, Z, bl, cH, bm, cI, bn, aa, bo int32
	var ab, cJ, cK, cL, ac, cM, cN, ad, cO, cP, cQ, cR, B, bp, cS, bq int32
	var ae, af, br, cT, bs, cU, bt, ag, bu, ah, cV, ai, bv, bw, bx, aj int32
	var ak, by, cW, bz, cX, bA, al, bB, am, bC, cY, an, ao, bD, bE, ap int32
	var aq, bF, cZ, bG, c0, bH, ar, bI, as, bJ, c1, bK, bL, bM, bN, at int32
	var au, bO, c2, bP, c3, bQ, av, bR, aw, bS, c4, bT, bU, ax, ay, bV int32
	var c5, bW, c6, bX, az, bY, aA, c7, h, e, f, g, i, bZ, b0, c8 int32
	var b1, b2, c9, b3, b4, da, db, dc, b5, j, dd, de, df, aB, dg, dh int32
	var aC, di, dj, dk, dl, C, aD, b6, aE, b7, b8, dm, b9, ca, dn, do int32
	var dp, cb, k, dq, x, cc, cd, ce, cf, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, dr, D, aN, aO, aP, aQ, cg, ch, ci, cj, ds, dt, du, dv, dw int32
	var ck, cl, aR, E, F, aS, aT, aU, y, G, H, I, dx, dy, dz, dA int32
	var dB, dC, dD, dE, cm, dF, v, cn, dG, dH, dI, dJ, co, dK, dL, dM int32
	var dN, dO, dP, dQ, dR, dS, dT, dU, cp, dV, w int32
	var dW, dX float64
	c = 0
	cq = m.G0
	b = cq - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aV = -1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 100
	cs = Fn9565(m, cr, 8389277, b+48)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == -1 {
		w = aV
		goto e
	}
	aW = 2
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == 0 {
		goto F
	}
	z = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	switch aY - 1 {
	case 0:
		aR = z
		E = z
		F = c
		aS = c
		aT = c
		aU = aW
		y = c
		G = c
		H = c
		I = c
		goto i
	default:
	case 6:
		goto G
	}
	switch aY - 4 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
j:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+8)))
	if b7 == 10 {
		goto K
	}
	b9 = aE
	ca = b7
L:
	switch ca&255 - 2 {
	case 0, 1, 16:
		goto M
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
	case 8, 9, 13, 15:
		goto T
	case 10:
		goto U
	case 11:
		goto V
	case 12:
		goto W
	case 14:
		goto X
	case 17:
		goto Y
	default:
		cb = 8710982
	}
Z:
	k = cb
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn8929(m, 0, 2, 9249885, b)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	w = -1
e:
	m.G0 = b + 112
	return w
a:
	return 0
aa:
	cp = 0
	Fn8929(m, cp, 2, 8646725, cp)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	w = -1
	goto e
q:
	w = 0
	goto e
i:
	Fn5445(m, b+80, E|aU+I+aT+F, 9029249, 3)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5485(m, b+80, dy, dz, l1, l4)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn5483(m, b+80, dB, l1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if aS&1 != 0 {
		goto ab
	}
	if E == 0 {
		goto f
	}
	dL = Fn28022(m, H)
	a = m.M
	Fn5446(m, b+80, H, dL)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
f:
	if I != 0 {
		goto ac
	}
ad:
	if aR&1 != 0 {
		goto ae
	}
	if F == 0 {
		goto k
	}
	Fn5446(m, b+80, 9079732, 7)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
k:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(l3))) = dU
	goto q
F:
	aX = 0
	aR = aX
	E = aX
	F = c
	aS = c
	aT = c
	aU = aW
	y = c
	G = c
	H = c
	I = c
	goto i
r:
	if aN != 0 {
		goto h
	}
	if D&1 != 0 {
		goto h
	}
	if aO <= 0 {
		goto h
	}
	if aP != 0 {
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	du = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = du
	dv = Fn5476(m, l1, l4, l2, 9014816, 8426627, b+16)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = dv
	goto q
l:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = aF
	aN = aG
	aO = dr
	aP = aH
	aQ = aI
	cg = aJ
	ch = aK
	ci = aL
	cj = aM
	goto r
s:
	x = 0
	cc = base.B2i32(f != x)
	cd = base.B2i32(h != x)
	ce = base.B2i32(e != x)
	cf = base.B2i32(g != x)
	if g == x {
		aF = cc
		aG = cf
		aH = cd
		aI = ce
		aJ = e
		aK = f
		aL = g
		aM = i
		goto l
	}
	if e != 0 {
		goto aa
	}
	aF = cc
	aG = cf
	aH = cd
	aI = ce
	aJ = e
	aK = f
	aL = g
	aM = i
	goto l
G:
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	aZ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aZ == 0 {
		goto af
	}
	cu = *(*int32)(unsafe.Add(a, uint32(J)+16))
	a0 = aZ
	a1 = c
	s = cu
	n = 0
	o = c
	p = c
	q = c
	r = c
ag:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if cv&4 != 0 {
		goto ah
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)+20))
	l = cw
	a2 = s + 24
ai:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	switch cx {
	case 0:
		h = n
		e = o
		f = p
		g = q
		i = r
		goto d
	default:
		d = s
	case 10:
		goto aj
	}
ak:
	if l == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if a3 != 2 {
		T = a3
		goto t
	}
	A = l + 16
	a4 = 9015224
	if A == a4 {
		goto al
	}
	K = A
	L = a4
	a5 = 2
am:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[41]))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[41]))))
	if a6 == a7 {
		goto an
	}
	O = a6 - a7
u:
	if O == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if a9 != 2 {
		T = a9
		goto t
	}
	ba = 9014252
	if A == ba {
		goto ao
	}
	P = A
	Q = ba
	bb = 2
ap:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[41]))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+uint32(_consts[41]))))
	if bc == bd {
		goto aq
	}
	S = bc - bd
v:
	if S == 0 {
		goto m
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	T = cD
t:
	if T != 4 {
		goto g
	}
	u = l + 16
	bf = 9030824
	if u == bf {
		goto ar
	}
	U = u
	V = bf
	bg = 4
as:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[41]))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[41]))))
	if bh == bi {
		goto at
	}
	X = bh - bi
w:
	if X == 0 {
		goto m
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cG != 4 {
		goto g
	}
	bk = 9030819
	if u == bk {
		goto au
	}
	Y = u
	Z = bk
	bl = 4
av:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+uint32(_consts[41]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+uint32(_consts[41]))))
	if bm == bn {
		goto aw
	}
	ab = bm - bn
x:
	if ab != 0 {
		goto ax
	}
m:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch cJ - 4 {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	default:
	}
n:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b1 == 10 {
		goto aB
	}
	b3 = d
	b4 = b1
aC:
	switch b4&255 - 2 {
	case 0, 1, 16:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 7:
		goto aJ
	case 8, 9, 13, 15:
		goto aK
	case 10:
		goto aL
	case 11:
		goto aM
	case 12:
		goto aN
	case 14:
		goto aO
	case 17:
		goto aP
	default:
		b5 = 8710982
	}
aQ:
	j = b5
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Fn8929(m, 0, 2, 9249885, b+32)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	w = -1
	goto e
af:
	aF = 0
	aG = z
	aH = c
	aI = c
	aJ = c
	aK = c
	aL = c
	aM = c
	goto l
aR:
	if f == 0 {
		goto s
	}
	if h == 0 {
		goto s
	}
	b0 = 0
	Fn8929(m, b0, 2, 8646769, b0)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	w = -1
	goto e
ah:
	l = a1
	a2 = s + 16
	goto ai
d:
	bZ = a0 - 1
	if bZ != 0 {
		a0 = bZ
		a1 = l
		s = a2
		n = h
		o = e
		p = f
		q = g
		r = i
		goto ag
	}
	goto aR
aj:
	cy = *(*int32)(unsafe.Add(a, uint32(s)))
	d = cy + 8
	goto ak
g:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cV != 6 {
		h = n
		e = o
		f = p
		g = q
		i = r
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	bv = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if bv == 7 {
		goto aS
	}
	an = bv
	ao = ai
aT:
	if an == 3 {
		goto aU
	}
	bK = ao
	bL = an
aV:
	if bL != 2 {
		h = n
		e = o
		f = p
		g = q
		i = r
		goto d
	}
	bM = bK + 16
	bN = 9014332
	if bM == bN {
		goto aW
	}
	at = bM
	au = bN
	bO = 2
aX:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[41]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[41]))))
	if bP == bQ {
		goto aY
	}
	aw = bP - bQ
y:
	if aw != 0 {
		goto aZ
	}
a0:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	h = n
	e = o
	f = p
	g = c7 + 16
	i = r
	goto d
ax:
	cS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if cS != 4 {
		goto g
	}
	bq = 9064099
	if u == bq {
		goto a1
	}
	ae = u
	af = bq
	br = 4
a2:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[41]))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[41]))))
	if bs == bt {
		goto a3
	}
	ah = bs - bt
z:
	if ah != 0 {
		goto g
	}
	h = n
	e = d
	f = p
	g = q
	i = r
	goto d
al:
	O = 0
	goto u
a4:
	O = 0
	goto u
an:
	N = 1
	a8 = a5 - N
	if a8 != 0 {
		K = K + N
		L = L + N
		a5 = a8
		goto am
	}
	goto a4
ao:
	S = 0
	goto v
a5:
	S = 0
	goto v
aq:
	R = 1
	be = bb - R
	if be != 0 {
		P = P + R
		Q = Q + R
		bb = be
		goto ap
	}
	goto a5
ar:
	X = 0
	goto w
a6:
	X = 0
	goto w
at:
	W = 1
	bj = bg - W
	if bj != 0 {
		U = U + W
		V = V + W
		bg = bj
		goto as
	}
	goto a6
au:
	ab = 0
	goto x
a7:
	ab = 0
	goto x
aw:
	aa = 1
	bo = bl - aa
	if bo != 0 {
		Y = Y + aa
		Z = Z + aa
		bl = bo
		goto av
	}
	goto a7
A:
	if bp <= 0 {
		goto n
	}
	h = n
	e = o
	f = l + 16
	g = q
	i = r
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	bp = B
	goto A
ay:
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	B = cR
	goto o
aA:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	cM = int32(*(*int8)(unsafe.Add(a, uint32(ac)+16)))
	if 57 < cM {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = 0
	cO = Fn11638(m, ac+16, cN, b+76, b+104, ad, ad, ad)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	switch cO - 4 {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
		goto n
	}
az:
	cK = Fn11642(m, d, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	B = cK
	goto o
a9:
	dW = *(*float64)(unsafe.Add(a, uint32(b)+104))
	B = base.I32_trunc_sat_f64_s(dW)
	goto o
a8:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bp = cQ
	goto A
a1:
	ah = 0
	goto z
ba:
	ah = 0
	goto z
a3:
	ag = 1
	bu = br - ag
	if bu != 0 {
		ae = ae + ag
		af = af + ag
		br = bu
		goto a2
	}
	goto ba
aS:
	bw = ai + 16
	bx = 9079732
	if bw == bx {
		goto bb
	}
	aj = bw
	ak = bx
	by = 7
bc:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[41]))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[41]))))
	if bz == bA {
		goto bd
	}
	am = bz - bA
B:
	if am == 0 {
		goto be
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	cY = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	an = cY
	ao = bC
	goto aT
bb:
	am = 0
	goto B
bf:
	am = 0
	goto B
bd:
	al = 1
	bB = by - al
	if bB != 0 {
		aj = aj + al
		ak = ak + al
		by = bB
		goto bc
	}
	goto bf
be:
	h = 1
	e = o
	f = p
	g = q
	i = r
	goto d
aU:
	bD = ao + 16
	bE = 9029883
	if bD == bE {
		goto bg
	}
	ap = bD
	aq = bE
	bF = 3
bh:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[41]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[41]))))
	if bG == bH {
		goto bi
	}
	as = bG - bH
C:
	if as == 0 {
		goto bj
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	bK = bJ
	bL = c1
	goto aV
bg:
	as = 0
	goto C
bk:
	as = 0
	goto C
bi:
	ar = 1
	bI = bF - ar
	if bI != 0 {
		ap = ap + ar
		aq = aq + ar
		bF = bI
		goto bh
	}
	goto bk
bj:
	h = n
	e = o
	f = p
	g = q
	i = 1
	goto d
aW:
	aw = 0
	goto y
bl:
	aw = 0
	goto y
aY:
	av = 1
	bR = bO - av
	if bR != 0 {
		at = at + av
		au = au + av
		bO = bR
		goto aX
	}
	goto bl
aZ:
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if c4 != 2 {
		h = n
		e = o
		f = p
		g = q
		i = r
		goto d
	}
	bT = bS + 16
	bU = 9014112
	if bT == bU {
		goto bm
	}
	ax = bT
	ay = bU
	bV = 2
bn:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[41]))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[41]))))
	if bW == bX {
		goto bo
	}
	aA = bW - bX
D:
	if aA != 0 {
		h = n
		e = o
		f = p
		g = q
		i = r
		goto d
	}
	goto a0
bm:
	aA = 0
	goto D
bp:
	aA = 0
	goto D
bo:
	az = 1
	bY = bV - az
	if bY != 0 {
		ax = ax + az
		ay = ay + az
		bV = bY
		goto bn
	}
	goto bp
aD:
	b5 = 8705109
	goto aQ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	j = 8493992
	goto c
aO:
	j = 8896023
	goto c
aN:
	j = 8891287
	goto c
aH:
	j = 8414685
	goto c
aM:
	j = 8839066
	goto c
aL:
	j = 8839331
	goto c
aJ:
	j = 8869551
	goto c
aG:
	j = 8758555
	goto c
aF:
	j = 8494133
	goto c
aE:
	j = 8459864
	goto c
aI:
	da = *(*int32)(unsafe.Add(a, uint32(b3)))
	db = *(*int32)(unsafe.Add(a, uint32(da)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+4))
	j = dc + 16
	goto c
aB:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+16)))
	b3 = b2 + 8
	b4 = c9
	goto aC
E:
	b6 = 0
	if b6 < aD {
		D = z
		aN = b6
		aO = aD
		aP = c
		aQ = c
		cg = c
		ch = c
		ci = c
		cj = c
		goto r
	}
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	aD = C
	goto E
H:
	dl = *(*int32)(unsafe.Add(a, uint32(t)))
	C = dl
	goto p
J:
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	dg = int32(*(*int8)(unsafe.Add(a, uint32(aB)+16)))
	if 57 < dg {
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = 0
	di = Fn11638(m, aB+16, dh, b+76, b+104, aC, aC, aC)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	switch di - 4 {
	case 0:
		goto bq
	case 1:
		goto br
	default:
		goto j
	}
I:
	de = Fn11642(m, t, 0)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	C = de
	goto p
br:
	dX = *(*float64)(unsafe.Add(a, uint32(b)+104))
	C = base.I32_trunc_sat_f64_s(dX)
	goto p
bq:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aD = dk
	goto E
M:
	cb = 8705109
	goto Z
T:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	k = 8493992
	goto b
X:
	k = 8896023
	goto b
W:
	k = 8891287
	goto b
Q:
	k = 8414685
	goto b
V:
	k = 8839066
	goto b
U:
	k = 8839331
	goto b
S:
	k = 8869551
	goto b
P:
	k = 8758555
	goto b
O:
	k = 8494133
	goto b
N:
	k = 8459864
	goto b
R:
	dn = *(*int32)(unsafe.Add(a, uint32(b9)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+4))
	k = dp + 16
	goto b
K:
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+16)))
	b9 = b8 + 8
	ca = dm
	goto L
h:
	if D&1 != 0 {
		goto bs
	}
	ck = 0
bt:
	if aQ&1 != 0 {
		goto bu
	}
	cl = 2
bv:
	aR = D
	E = aN
	F = aP
	aS = aQ
	aT = ck
	aU = cl
	y = cg
	G = ch
	H = ci
	I = cj
	goto i
bs:
	ck = 2
	goto bt
bu:
	cl = 4
	goto bv
ab:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if dD == 6 {
		goto bw
	}
	cm = Fn11655(m, y)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	v = cm
	cn = cm
bx:
	Fn5446(m, b+80, 9064099, 4)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	Fn5484(m, b+80, cn)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if v == 0 {
		goto f
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if dI&64 != 0 {
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(v)))
	co = dJ - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = co
	if co != 0 {
		goto f
	}
	Fn9443(m, v)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto f
bw:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	v = 0
	cn = dE
	goto bx
ac:
	Fn5446(m, b+80, 9029883, 3)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = -559038242
	goto ad
ae:
	dO = Fn28022(m, G)
	a = m.M
	Fn5446(m, b+80, G, dO)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn5481(m, b+80, dQ)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var aL, c7, b, c8, d, c9, da, aM, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, n, e, U, y, dq, aN, r, aO, i int32
	var dr, aP, aQ, z, aR, V, W, ds, dt, aS, A, aT, du, X, aU, aV int32
	var aW, aX, Y, dv, aY, dw, aZ, B, a0, Z, aa, dx, dy, a1, C, a2 int32
	var dz, ab, a3, a4, a5, a6, ac, dA, a7, dB, a8, a9, ad, ba, ae, af int32
	var dC, bb, D, bc, bd, ag, dD, dE, ah, be, bf, ai, dF, bg, dG, j int32
	var dH, dI, g, bh, bi, aj, dJ, bj, dK, dL, bk, dM, bl, dN, dO, dP int32
	var bm, dQ, dR, bn, bo, ak, dS, bp, dT, dU, bq, br, E, dV, dW, bs int32
	var o, f, al, F, dX, bt, s, bu, k, dY, bv, bw, G, bx, am, an int32
	var dZ, d0, by, H, bz, d1, ao, bA, bB, bC, bD, ap, d2, bE, d3, bF int32
	var I, bG, aq, ar, d4, d5, bH, J, bI, d6, as, bJ, bK, bL, bM, at int32
	var d7, bN, d8, bO, bP, au, bQ, av, aw, d9, bR, K, bS, bT, ax, ea int32
	var eb, ay, bU, bV, az, ec, bW, ed, l, bX, ee, ef, bY, eg, bZ, eh int32
	var ei, ej, b0, ek, el, b1, b2, L, em, en, b3, eo, ep, aA, b4, eq int32
	var er, b5, t, N, es, et, b6, eu, ev, O, b7, b8, ew, ex, b9, ey int32
	var ca, ez, eA, cb, cc, cd, eB, eC, eD, ce, cf, aB, eE, h, u, eF int32
	var eG, eH, cg, eI, ch, eJ, ci, cj, P, eK, eL, ck, aC, p, aD, cl int32
	var eM, eN, eO, cm, eP, cn, eQ, co, cp, Q, eR, eS, cq, aE, q, eT int32
	var eU, cr, eV, eW, cs, eX, ct, eY, eZ, e0, e1, e2, R, v, aF, cu int32
	var cv, cw, e3, cx, cy, cz, cA, cB, aG, cC, cD, cE, cF, e4, cG, aH int32
	var cH, e5, cI, e6, e7, S, w, aI, cJ, cK, cL, e8, cM, cN, cO, cP int32
	var cQ, aJ, cR, cS, cT, cU, e9, cV, aK, cW, fa, cX, fb, fc, T, fd int32
	var fe, ff, cY, fg, fh, cZ, x, fi, c0, fj, fk, fl, fm, c1, fn, c2 int32
	var fo, c3, fp, fq, fr, fs, c4, ft, fu, c5, fv, c6, fw, fx, c int32
	aL = 0
	c7 = m.G0
	b = c7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 52
	d = -1
	c9 = Fn9565(m, c8, 8994925, b+16)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == -1 {
		c = d
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aM != 0 {
		goto D
	}
E:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = de
	df = Fn5476(m, l1, l5, l3, l2, 8726696, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = df
F:
	c = 0
b:
	m.G0 = b + 80
	return c
a:
	return 0
m:
	c4 = 0
	Fn8929(m, c4, 2, 8598663, c4)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if fu == 0 {
		c = d
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fv = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = fv - 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	if c6 != 0 {
		c = d
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, fw)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	c = d
	goto b
G:
	dh = Fn11261(m)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dh
	dj = Fn5478(m, l1, b+52, b+36)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9598(m, b+56, dl, dm)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dj != 0 {
		goto H
	}
I:
	if l5 != 0 {
		goto J
	}
K:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(dI)))
	bh = Fn11258(m, g, 8413094, 2)
	a = m.M
	if bh == 0 {
		goto L
	}
	aj = bh
M:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+8)))
	if dJ != 6 {
		goto n
	}
	if l5 != 0 {
		goto N
	}
	Fn9598(m, b+56, 9013410, 2)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aj)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Fn9598(m, b+56, bm+16, dQ)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
n:
	bn = Fn11258(m, g, 8446508, 4)
	a = m.M
	if bn == 0 {
		goto O
	}
	ak = bn
P:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if dS != 6 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ak)))
	dT = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Fn9598(m, b+56, bp+16, dT)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
o:
	bq = Fn11258(m, g, 8806622, 5)
	a = m.M
	if bq == 0 {
		goto Q
	}
	E = bq
R:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if dV != 6 {
		goto h
	}
	if l5 == 0 {
		goto p
	}
	dW = int32(*(*int16)(unsafe.Add(a, uint32(l5))))
	bs = *(*int32)(unsafe.Add(a, uint32(E)))
	o = bs + 16
	f = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	al = 0
	if f <= al {
		s = al
		goto q
	}
	F = al
S:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(o+F))))
	if dX == 123 {
		s = F
		goto q
	}
	bt = F + 1
	if f != bt {
		F = bt
		goto S
	}
T:
	if f <= 0 {
		goto U
	}
	bw = 0
	if f != 1 {
		goto V
	}
	bD = o
	ap = bw
W:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	bE = 8
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32((d2^int32(uint32(ap&65280)>>(uint(bE)%32)))<<1)+uint32(_consts[42]))))
	l = d3 ^ ap<<(uint(bE)%32)
c:
	if dW == l&16383 {
		goto p
	}
	bX = 0
	Fn8929(m, bX, 2, 9288493, bX)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if ef == 0 {
		c = d
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eg = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = eg - 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	if bZ != 0 {
		c = d
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, eh)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	c = d
	goto b
D:
	db = *(*int32)(unsafe.Add(a, uint32(aM)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+24))
	if dc != 0 {
		goto G
	}
	goto E
H:
	do = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9443(m, do)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto I
J:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	U = 0
	if e <= U {
		r = U
		goto r
	}
	y = U
X:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
	if dq == 123 {
		r = y
		goto r
	}
	aN = y + 1
	if e != aN {
		y = aN
		goto X
	}
Y:
	if e <= 0 {
		goto Z
	}
	aQ = 0
	if e != 1 {
		goto aa
	}
	aX = n
	Y = aQ
ab:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	aY = 8
	dw = int32(*(*uint16)(unsafe.Add(a, uint32((dv^int32(uint32(Y&65280)>>(uint(aY)%32)))<<1)+uint32(_consts[42]))))
	j = dw ^ Y<<(uint(aY)%32)
d:
	dH = j & 16383
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(dH)
	goto K
ac:
	if i <= 0 {
		goto ad
	}
	a8 = n + r
	a9 = 0
	if i != 1 {
		goto ae
	}
	bf = a8
	ai = a9
af:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+1)))
	bg = 8
	dG = int32(*(*uint16)(unsafe.Add(a, uint32((dF^int32(uint32(ai&65280)>>(uint(bg)%32)))<<1)+uint32(_consts[42]))))
	j = dG ^ ai<<(uint(bg)%32)
	goto d
f:
	if e <= 0 {
		goto ag
	}
	aZ = 0
	if e != 1 {
		goto ah
	}
	a6 = n
	ac = aZ
ai:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	a7 = 8
	dB = int32(*(*uint16)(unsafe.Add(a, uint32((dA^int32(uint32(ac&65280)>>(uint(a7)%32)))<<1)+uint32(_consts[42]))))
	j = dB ^ ac<<(uint(a7)%32)
	goto d
aj:
	if r^-1+e == i {
		goto f
	}
	if i != 0 {
		goto ac
	}
	goto f
r:
	if e == r {
		goto Y
	}
	aO = r + 1
	if e <= aO {
		goto f
	}
	i = 0
ak:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(i+(n+aO)))))
	if dr == 125 {
		goto aj
	}
	aP = i + 1
	if r^-1+e != aP {
		i = aP
		goto ak
	}
	goto f
Z:
	j = 0
	goto d
aa:
	z = n
	aR = e & 2147483646
	V = aQ
al:
	W = 1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(z+W))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aS = 65280
	A = 8
	aT = int32(*(*uint16)(unsafe.Add(a, uint32((dt^int32(uint32(V&aS)>>(uint(A)%32)))<<(uint(W)%32))+uint32(_consts[42]))))
	du = int32(*(*uint16)(unsafe.Add(a, uint32((ds^int32(uint32((aT^V<<(uint(A)%32))&aS)>>(uint(A)%32)))<<(uint(W)%32))+uint32(_consts[42]))))
	X = du ^ aT<<(uint(A)%32)
	aU = 2
	aV = z + aU
	aW = aR - aU
	if aW != 0 {
		z = aV
		aR = aW
		V = X
		goto al
	}
	if e&1 == 0 {
		j = X
		goto d
	}
	aX = aV
	Y = X
	goto ab
ag:
	j = 0
	goto d
ah:
	B = n
	a0 = e & 2147483646
	Z = aZ
am:
	aa = 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(B+aa))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a1 = 65280
	C = 8
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32((dy^int32(uint32(Z&a1)>>(uint(C)%32)))<<(uint(aa)%32))+uint32(_consts[42]))))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32((dx^int32(uint32((a2^Z<<(uint(C)%32))&a1)>>(uint(C)%32)))<<(uint(aa)%32))+uint32(_consts[42]))))
	ab = dz ^ a2<<(uint(C)%32)
	a3 = 2
	a4 = B + a3
	a5 = a0 - a3
	if a5 != 0 {
		B = a4
		a0 = a5
		Z = ab
		goto am
	}
	if e&1 == 0 {
		j = ab
		goto d
	}
	a6 = a4
	ac = ab
	goto ai
ad:
	j = 0
	goto d
ae:
	ad = a8
	ba = i & 2147483646
	ae = a9
an:
	af = 1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(ad+af))))
	bb = 65280
	D = 8
	bc = int32(*(*uint16)(unsafe.Add(a, uint32((dC^int32(uint32(ae&bb)>>(uint(D)%32)))<<(uint(af)%32))+uint32(_consts[42]))))
	bd = 2
	ag = ad + bd
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((bc^ae<<(uint(D)%32))&bb)>>(uint(D)%32))^dD)<<(uint(af)%32))+uint32(_consts[42]))))
	ah = dE ^ bc<<(uint(D)%32)
	be = ba - bd
	if be != 0 {
		ad = ag
		ba = be
		ae = ah
		goto an
	}
	if i&1 == 0 {
		j = ah
		goto d
	}
	bf = ag
	ai = ah
	goto af
L:
	bi = Fn11258(m, g, 9013410, 2)
	a = m.M
	if bi == 0 {
		goto n
	}
	aj = bi
	goto M
N:
	bj = 0
	Fn8929(m, bj, 2, 8598616, bj)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if dL == 0 {
		c = d
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dM = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = dM - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if bl != 0 {
		c = d
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, dN)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	c = d
	goto b
O:
	bo = Fn11258(m, g, 9021750, 4)
	a = m.M
	if bo == 0 {
		goto o
	}
	ak = bo
	goto P
h:
	b1 = Fn11258(m, g, 8486279, 3)
	a = m.M
	if b1 == 0 {
		goto ao
	}
	L = b1
ap:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	switch em - 6 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
i:
	cb = Fn11258(m, g, 9004786, 5)
	a = m.M
	if cb == 0 {
		goto as
	}
	cd = cb
at:
	eB = Fn11668(m, cd)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if eB == 0 {
		goto s
	}
	Fn9598(m, b+56, 9137193, 5)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
s:
	ce = Fn11258(m, g, 8475988, 5)
	a = m.M
	if ce == 0 {
		goto au
	}
	aB = ce
av:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if eE != 7 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(aB)))
	u = 0
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if eF&4 != 0 {
		goto aw
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+(eJ|u)<<2)))
	if ci == -1 {
		aC = u
		goto j
	}
	cj = ci
ax:
	P = cj + ch
	eK = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if eK != u {
		goto t
	}
	eL = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if eL != 0 {
		goto t
	}
	p = P
u:
	if p == 0 {
		goto e
	}
	aD = 1
	cl = 0
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if eM&4 != 0 {
		goto ay
	}
	cn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = *(*int32)(unsafe.Add(a, uint32(cn+(eQ|aD)<<2)))
	if co == -1 {
		aE = cl
		goto k
	}
	cp = co
az:
	Q = cp + cn
	eR = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if eR != aD {
		goto v
	}
	eS = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if eS != 0 {
		goto v
	}
	q = Q
w:
	if q == 0 {
		goto e
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	switch eT - 4 {
	case 0, 2:
		goto aA
	default:
	}
aB:
	cr = 0
	Fn8929(m, cr, 2, 8536228, cr)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if eW == 0 {
		c = d
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eX = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = eX - 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if ct != 0 {
		c = d
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, eY)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	c = d
	goto b
Q:
	br = Fn11258(m, g, 9108265, 5)
	a = m.M
	if br == 0 {
		goto h
	}
	E = br
	goto R
p:
	Fn9598(m, b+56, 9108265, 5)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	ek = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	Fn9598(m, b+56, b0+16, ek)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = -559038242
	goto h
aC:
	if k <= 0 {
		goto aD
	}
	bO = o + s
	bP = 0
	if k != 1 {
		goto aE
	}
	bV = bO
	az = bP
aF:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+1)))
	bW = 8
	ed = int32(*(*uint16)(unsafe.Add(a, uint32((ec^int32(uint32(az&65280)>>(uint(bW)%32)))<<1)+uint32(_consts[42]))))
	l = ed ^ az<<(uint(bW)%32)
	goto c
g:
	if f <= 0 {
		goto aG
	}
	bF = 0
	if f != 1 {
		goto aH
	}
	bM = o
	at = bF
aI:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	bN = 8
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32((d7^int32(uint32(at&65280)>>(uint(bN)%32)))<<1)+uint32(_consts[42]))))
	l = d8 ^ at<<(uint(bN)%32)
	goto c
aJ:
	if s^-1+f == k {
		goto g
	}
	if k != 0 {
		goto aC
	}
	goto g
q:
	if f == s {
		goto T
	}
	bu = s + 1
	if f <= bu {
		goto g
	}
	k = 0
aK:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(k+(o+bu)))))
	if dY == 125 {
		goto aJ
	}
	bv = k + 1
	if s^-1+f != bv {
		k = bv
		goto aK
	}
	goto g
U:
	l = 0
	goto c
V:
	G = o
	bx = f & 2147483646
	am = bw
aL:
	an = 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(G+an))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	by = 65280
	H = 8
	bz = int32(*(*uint16)(unsafe.Add(a, uint32((d0^int32(uint32(am&by)>>(uint(H)%32)))<<(uint(an)%32))+uint32(_consts[42]))))
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32((dZ^int32(uint32((bz^am<<(uint(H)%32))&by)>>(uint(H)%32)))<<(uint(an)%32))+uint32(_consts[42]))))
	ao = d1 ^ bz<<(uint(H)%32)
	bA = 2
	bB = G + bA
	bC = bx - bA
	if bC != 0 {
		G = bB
		bx = bC
		am = ao
		goto aL
	}
	if f&1 == 0 {
		l = ao
		goto c
	}
	bD = bB
	ap = ao
	goto W
aG:
	l = 0
	goto c
aH:
	I = o
	bG = f & 2147483646
	aq = bF
aM:
	ar = 1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(I+ar))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bH = 65280
	J = 8
	bI = int32(*(*uint16)(unsafe.Add(a, uint32((d5^int32(uint32(aq&bH)>>(uint(J)%32)))<<(uint(ar)%32))+uint32(_consts[42]))))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32((d4^int32(uint32((bI^aq<<(uint(J)%32))&bH)>>(uint(J)%32)))<<(uint(ar)%32))+uint32(_consts[42]))))
	as = d6 ^ bI<<(uint(J)%32)
	bJ = 2
	bK = I + bJ
	bL = bG - bJ
	if bL != 0 {
		I = bK
		bG = bL
		aq = as
		goto aM
	}
	if f&1 == 0 {
		l = as
		goto c
	}
	bM = bK
	at = as
	goto aI
aD:
	l = 0
	goto c
aE:
	au = bO
	bQ = k & 2147483646
	av = bP
aN:
	aw = 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(au+aw))))
	bR = 65280
	K = 8
	bS = int32(*(*uint16)(unsafe.Add(a, uint32((d9^int32(uint32(av&bR)>>(uint(K)%32)))<<(uint(aw)%32))+uint32(_consts[42]))))
	bT = 2
	ax = au + bT
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((bS^av<<(uint(K)%32))&bR)>>(uint(K)%32))^ea)<<(uint(aw)%32))+uint32(_consts[42]))))
	ay = eb ^ bS<<(uint(K)%32)
	bU = bQ - bT
	if bU != 0 {
		au = ax
		bQ = bU
		av = ay
		goto aN
	}
	if k&1 == 0 {
		l = ay
		goto c
	}
	bV = ax
	az = ay
	goto aF
ao:
	b2 = Fn11258(m, g, 9029883, 3)
	a = m.M
	if b2 == 0 {
		goto i
	}
	L = b2
	goto ap
aO:
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if b4 != 0 {
		goto aP
	}
aQ:
	b8 = 0
	Fn8929(m, b8, 2, 8893030, b8)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if ex == 0 {
		c = d
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ey = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = ey - 1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	if ca != 0 {
		c = d
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, ez)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	c = d
	goto b
aq:
	if l5 != 0 {
		goto m
	}
	Fn9598(m, b+56, 9029883, 3)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	eo = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	Fn9598(m, b+56, b3+16, eo)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto i
ar:
	if l5 == 0 {
		goto aO
	}
	goto m
aP:
	eq = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	er = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	b5 = b4
	t = er
	N = 0
aR:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	if es != 6 {
		O = N
		goto x
	}
	if t == 0 {
		O = N
		goto x
	}
	Fn9598(m, b+56, 9029883, 3)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	eu = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	Fn9598(m, b+56, b6+16, eu)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	O = N + 1
x:
	b7 = b5 - 1
	if b7 != 0 {
		b5 = b7
		t = eq<<1&8 ^ 24 + t
		N = O
		goto aR
	}
	if O != 0 {
		goto i
	}
	goto aQ
as:
	cc = Fn11258(m, g, 9137193, 5)
	a = m.M
	if cc == 0 {
		goto s
	}
	cd = cc
	goto at
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fd = *(*int32)(unsafe.Add(a, uint32(T)+24))
	fe = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b+40, fd, l2, fe)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if cY != 0 {
		goto aS
	}
aT:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if fn == 0 {
		goto y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fo = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = fo - 1
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3
	if c3 != 0 {
		goto y
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11804(m, fp)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
y:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l4))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l3))) = fs
	goto F
au:
	cf = Fn11258(m, g, 9028236, 5)
	a = m.M
	if cf == 0 {
		goto e
	}
	aB = cf
	goto av
j:
	p = aC
	goto u
aw:
	eG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(u) < uint32(eG) {
		goto aU
	}
aV:
	p = 0
	goto u
aU:
	eH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cg = eH + 0
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+8)))
	if eI != 0 {
		aC = cg
		goto j
	}
	goto aV
aW:
	aC = u
	goto j
t:
	ck = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if ck != -1 {
		cj = ck
		goto ax
	}
	goto aW
k:
	q = aE
	goto w
ay:
	eN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aD) < uint32(eN) {
		goto aX
	}
aY:
	q = 0
	goto w
aX:
	eO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cm = eO + 16
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+8)))
	if eP != 0 {
		aE = cm
		goto k
	}
	goto aY
aZ:
	aE = cl
	goto k
v:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if cq != -1 {
		cp = cq
		goto az
	}
	goto aZ
a0:
	Fn9598(m, b+56, 9028236, 5)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if e1 == 6 {
		goto a1
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(p)))
	cI = e5
a2:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if e6 == 6 {
		goto a3
	}
	fa = *(*int32)(unsafe.Add(a, uint32(q)))
	cX = fa
a4:
	Fn9591(m, b+56, cI)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	Fn9591(m, b+56, cX)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto e
aA:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch eU - 4 {
	case 0, 2:
		goto a0
	default:
		goto aB
	}
a1:
	e2 = *(*int32)(unsafe.Add(a, uint32(p)))
	R = e2 + 16
z:
	v = R + 1
	aF = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	cu = aF & 255
	if cu == 32 {
		R = v
		goto z
	}
	if 4294967290 < uint32(aF-14) {
		R = v
		goto z
	}
	cv = 1
	switch cu - 43 {
	case 0:
		cw = cv
		goto A
	default:
	case 2:
		goto a5
	}
	cx = v - 1
	cy = aF
	cz = cv
a6:
	cA = 0
	cB = cy - 48
	if uint32(cB) <= 9 {
		goto a7
	}
	aH = cA
a8:
	if cz != 0 {
		goto a9
	}
	cH = aH
ba:
	cI = cH
	goto a2
A:
	e3 = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	cx = v
	cy = e3
	cz = cw
	goto a6
a5:
	cw = 0
	goto A
a7:
	aG = cx + 1
	cC = cB
	cD = cA
bb:
	cE = 10
	cF = cD*cE - cC
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	cG = e4 - 48
	if uint32(cG) < uint32(cE) {
		aG = aG + 1
		cC = cG
		cD = cF
		goto bb
	}
	aH = cF
	goto a8
a9:
	cH = 0 - aH
	goto ba
a3:
	e7 = *(*int32)(unsafe.Add(a, uint32(q)))
	S = e7 + 16
B:
	w = S + 1
	aI = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	cJ = aI & 255
	if cJ == 32 {
		S = w
		goto B
	}
	if 4294967290 < uint32(aI-14) {
		S = w
		goto B
	}
	cK = 1
	switch cJ - 43 {
	case 0:
		cL = cK
		goto C
	default:
	case 2:
		goto bc
	}
	cM = w - 1
	cN = aI
	cO = cK
bd:
	cP = 0
	cQ = cN - 48
	if uint32(cQ) <= 9 {
		goto be
	}
	aK = cP
bf:
	if cO != 0 {
		goto bg
	}
	cW = aK
bh:
	cX = cW
	goto a4
C:
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	cM = w
	cN = e8
	cO = cL
	goto bd
bc:
	cL = 0
	goto C
be:
	aJ = cM + 1
	cR = cQ
	cS = cP
bi:
	cT = 10
	cU = cS*cT - cR
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(aJ))))
	cV = e9 - 48
	if uint32(cV) < uint32(cT) {
		aJ = aJ + 1
		cR = cV
		cS = cU
		goto bi
	}
	aK = cU
	goto bf
bg:
	cW = 0 - aK
	goto bh
aS:
	fg = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(T)+16))
	cZ = cY
	x = fh
bj:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	switch fi {
	case 0:
		goto l
	default:
	case 6:
		goto bk
	}
	fl = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn5481(m, b+40, fl)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
l:
	c1 = cZ - 1
	if c1 != 0 {
		cZ = c1
		x = fg<<1&8 ^ 24 + x
		goto bj
	}
	goto aT
bk:
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	fj = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	Fn5446(m, b+40, c0+16, fj)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn6460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, bR, d, aN, bS, aO, bT, aP, aQ, bU, o, aR, bV, bW, aS, D int32
	var bX, bY, aT, c, p, l, b, aU, aV, T, bZ, U, V, E, aW, aX int32
	var aY, W, b0, b1, b2, b3, X, b4, aZ, a0, Y, a1, a2, Z, a3, b5 int32
	var b6, a4, b7, b8, q, b9, a5, ca, a6, cb, a7, a8, r, f, aa, cc int32
	var a9, ba, ab, n, ac, cd, ad, ae, af, bb, ce, bc, s, ag, ah, ai int32
	var bd, cf, be, t, F, aj, ak, al, cg, bf, am, G, an, ao, bg, ch int32
	var bh, u, ci, cj, ap, aq, bi, ck, bj, cl, cm, cn, bk, bl, bm, ar int32
	var co, cp, cq, cr, bn, cs, g, bo, bp, bq, v, as, at, ct, h, e int32
	var cu, H, cv, au, cw, br, cx, bs, cy, cz, cA, cB, cC, i, bt, I int32
	var w, bu, bv, J, K, cD, cE, bw, av, x, cF, L, cG, aw, cH, bx int32
	var ax, N, ay, az, by, cI, bz, y, aA, aB, aC, bA, cJ, bB, z, bC int32
	var cK, cL, cM, bD, aD, O, bE, cN, cO, cP, cQ, cR, cS, cT, cU, bF int32
	var bG, cV, cW, cX, cY, bH, bI, j, A, cZ, aE, c0, aF, aG, aH, bJ int32
	var c1, bK, B, P, c2, aI, c3, bL, aJ, Q, aK, aL, bM, c4, bN, C int32
	var c5, bO, c6, c7, c8, R, bP, c9, aM, da, bQ, db, k int32
	S = 0
	bR = m.G0
	d = bR - 32
	m.G0 = d
	if l1 == S {
		goto F
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aP == 10 {
		goto G
	}
	o = l1
	aR = aP
H:
	switch aR&255 - 4 {
	case 0:
		goto I
	default:
	case 2:
		goto J
	}
	D = Fn11650(m, o)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	if D == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	bY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bY&64 != 0 {
		goto L
	}
	aT = 262
M:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aT
	c = d + 16
	p = l2
	l = D
n:
	b = l0 - 72
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if aU != 0 {
		goto N
	}
O:
	T = 0
	Fn11878(m, T, 8895068, T)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	U = T
P:
	V = l0 - 56
	E = l0 - 44
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	switch aW {
	case 0:
		q = U
		goto s
	default:
	case 2:
		aZ = p
		a0 = 0
		Y = U
		a1 = 1
		goto t
	case 3:
		goto Q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a2 != 0 {
		goto R
	}
S:
	a3 = 0
	Fn11878(m, a3, 8895068, a3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
a:
	if c != d+16 {
		k = l4
		goto c
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if c9 == 0 {
		k = l4
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	da = *(*int32)(unsafe.Add(a, uint32(aM)))
	bQ = da - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bQ
	if bQ != 0 {
		k = l4
		goto c
	}
	Fn9443(m, aM)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto b
	}
	k = l4
c:
	m.G0 = d + 32
	return k
F:
	aN = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if bS != 3 {
		c = aN
		p = aN
		l = S
		goto n
	}
	aO = 0
	Fn11878(m, aO, 8786662, aO)
	a = m.M
	bT = m.ExcPending
	if bT == 0 {
		k = 25638056
		goto c
	}
b:
	return 0
I:
	bW = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if bW == 3 {
		goto U
	}
	aS = 0
V:
	c = o
	p = aS
	l = S
	goto n
J:
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	c = o
	p = l2
	l = bV
	goto n
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+16)))
	o = aQ + 8
	aR = bU
	goto H
U:
	aS = l2
	goto V
K:
	k = 25638056
	goto c
L:
	aT = 6
	goto M
N:
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV != 0 {
		U = aV
		goto P
	}
	goto O
u:
	if a8 == 1 {
		goto W
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)))
	if cl == 0 {
		goto X
	}
Y:
	if c != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if bk == 2 {
		goto ab
	}
	g = f
	bo = bk
ac:
	if bo == 0 {
		goto ad
	}
	if c == 0 {
		goto ae
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	as = d + 12
	at = 0
	ct = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ct != 0 {
		goto af
	}
	if v != 0 {
		J = 0
		goto o
	}
	if as != 0 {
		bu = g
		bv = at
		goto v
	}
	J = g
o:
	K = J
w:
	if K != 0 {
		bF = K
		goto ag
	}
	if 2 <= uint32(l3-1) {
		goto a
	}
	if c == 0 {
		goto x
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = 1
	aD = cE
	O = cD
ah:
	bE = 0
	if base.B2i32(bE <= O)&base.B2i32(O <= aD) == bE {
		goto ai
	}
aj:
	if bD == 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if cP < 0 {
		goto a
	}
x:
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cT = Fn12500(m, cQ, cR, cS, 0)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	bF = cT
ag:
	bG = 0
	cV = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	cW = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	Fn6411(m, b, bF, l4, bG, bG, cV, cW)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	goto a
ak:
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if c != 0 {
		goto p
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if a5 == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if ca != 9 {
		goto p
	}
	a6 = 0
	Fn11878(m, a6, 8786662, a6)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	k = 25638056
	goto c
s:
	if q != 0 {
		goto ak
	}
	goto T
t:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	if Y != 0 {
		a8 = aZ
		r = a0
		f = Y
		aa = a1
		goto u
	}
	goto a
Q:
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if aX != 0 {
		goto al
	}
am:
	W = 0
	Fn11878(m, W, 8895068, W)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	X = W
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	aZ = 1
	a0 = X
	Y = X
	a1 = base.B2i32(b4 == 0)
	goto t
ao:
	b1 = *(*int32)(unsafe.Add(a, uint32(aY)+44))
	b2 = Fn6406(m, b, b1, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	X = b2
	goto an
al:
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY != 0 {
		goto ao
	}
	goto am
ap:
	if aW == 1 {
		goto aq
	}
	a4 = Z
ar:
	b7 = Fn6406(m, b, a4, 0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	q = b7
	goto s
R:
	Z = *(*int32)(unsafe.Add(a, uint32(a2)))
	if Z != 0 {
		goto ap
	}
	goto S
aq:
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	a4 = b6
	goto ar
p:
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = a7
	a8 = p
	r = b9
	f = q
	aa = a7
	goto u
as:
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	if cY != 3 {
		goto a
	}
	if r == 0 {
		goto a
	}
	bH = l0 - 48
	bI = l0 - 52
	j = 0
	A = r
at:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if cZ < j {
		goto a
	}
	if aa == 0 {
		goto au
	}
av:
	P = *(*int32)(unsafe.Add(a, uint32(A)+36))
	c2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	aI = *(*int32)(unsafe.Add(a, uint32(bI)))
	if aI == 0 {
		goto aw
	}
	if P == 0 {
		R = j
		goto q
	}
ax:
	if c2 != 0 {
		goto ay
	}
	bL = 8
az:
	aJ = *(*int32)(unsafe.Add(a, uint32(P+bL)))
	if aI != 0 {
		goto aA
	}
	Q = 0
aB:
	if aJ == Q {
		goto aC
	}
	if aJ == 0 {
		goto aD
	}
	if Q == 0 {
		goto aE
	}
	aK = aJ
	aL = Q
aF:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bM != c4 {
		goto aG
	}
	bN = 1
	if bM != 0 {
		aK = aK + bN
		aL = aL + bN
		goto aF
	}
	C = 1
e:
	if C == 0 {
		R = j
		goto q
	}
y:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c5 == j {
		goto aH
	}
	R = j + 1
q:
	bP = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if bP != 0 {
		j = R
		A = bP
		goto at
	}
	goto a
W:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cc == 4 {
		goto as
	}
	if r == 0 {
		goto a
	}
	a9 = l0 - 48
	ba = l0 - 52
	ab = l + 16
	n = r
aI:
	if aa == 0 {
		goto aJ
	}
aK:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ag == ab {
		goto aL
	}
	if ag == 0 {
		goto aM
	}
	if ab == 0 {
		goto aN
	}
	ah = ag
	ai = ab
aO:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bd != cf {
		goto aP
	}
	be = 1
	if bd != 0 {
		ah = ah + be
		ai = ai + be
		goto aO
	}
	t = 1
f:
	if t == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(a9)))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)))
	if ak == 0 {
		goto aQ
	}
	if F == 0 {
		goto g
	}
aR:
	if aj != 0 {
		goto aS
	}
	bf = 8
aT:
	am = *(*int32)(unsafe.Add(a, uint32(F+bf)))
	if ak != 0 {
		goto aU
	}
	G = 0
aV:
	if am == G {
		goto aW
	}
	if am == 0 {
		goto aX
	}
	if G == 0 {
		goto aY
	}
	an = am
	ao = G
aZ:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bg != ch {
		goto a0
	}
	bh = 1
	if bg != 0 {
		an = an + bh
		ao = ao + bh
		goto aZ
	}
	u = 1
h:
	if u == 0 {
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(a9)))
	cj = *(*int32)(unsafe.Add(a, uint32(ba)))
	ap = ci
	aq = cj
z:
	bi = 0
	Fn6411(m, b, n, l4, bi, bi, aq, ap)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	goto a
g:
	bj = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if bj != 0 {
		n = bj
		goto aI
	}
	goto a
aJ:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(V)))
	ad = cd + 16
	if ac == ad {
		goto a1
	}
	if ac == 0 {
		goto a2
	}
	if ad == 0 {
		goto a3
	}
	ae = ac
	af = ad
a4:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bb != ce {
		goto a5
	}
	bc = 1
	if bb != 0 {
		ae = ae + bc
		af = af + bc
		goto a4
	}
	s = 1
i:
	if s == 0 {
		goto g
	}
	goto aK
a1:
	s = 1
	goto i
a2:
	s = 0
	goto i
a3:
	s = 0
	goto i
a5:
	s = 0
	goto i
aL:
	t = 1
	goto f
aM:
	t = 0
	goto f
aN:
	t = 0
	goto f
aP:
	t = 0
	goto f
aQ:
	al = 0
	if F == al {
		ap = aj
		aq = al
		goto z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if cg != 0 {
		goto aR
	}
	ap = aj
	aq = al
	goto z
aS:
	bf = 12
	goto aT
aU:
	G = ak + 16
	goto aV
aW:
	u = 1
	goto h
aX:
	u = 0
	goto h
aY:
	u = 0
	goto h
a0:
	u = 0
	goto h
X:
	Fn397(m, b, f, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	goto Y
a6:
	if l3 != 3 {
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bw == 0 {
		goto a
	}
	av = l + 16
	x = bw
a7:
	cF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cF != 1 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+36))
	cG = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if aw == 0 {
		goto a8
	}
	if L == 0 {
		goto r
	}
a9:
	if cG != 0 {
		goto ba
	}
	bx = 8
bb:
	ax = *(*int32)(unsafe.Add(a, uint32(L+bx)))
	if aw != 0 {
		goto bc
	}
	N = 0
bd:
	if ax == N {
		goto be
	}
	if ax == 0 {
		goto bf
	}
	if N == 0 {
		goto bg
	}
	ay = ax
	az = N
bh:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if by != cI {
		goto bi
	}
	bz = 1
	if by != 0 {
		ay = ay + bz
		az = az + bz
		goto bh
	}
	y = 1
j:
	if y == 0 {
		goto r
	}
B:
	aA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aA == av {
		goto bj
	}
	if aA == 0 {
		goto bk
	}
	if av == 0 {
		goto bl
	}
	aB = aA
	aC = av
bm:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bA != cJ {
		goto bn
	}
	bB = 1
	if bA != 0 {
		aB = aB + bB
		aC = aC + bB
		goto bm
	}
	z = 1
k:
	if z != 0 {
		goto A
	}
r:
	bC = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bC != 0 {
		x = bC
		goto a7
	}
	goto a
Z:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cn != 4 {
		goto a6
	}
	goto aa
ae:
	if 2 <= uint32(l3-1) {
		goto a
	}
	goto x
ab:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	if bl != 0 {
		goto bo
	}
bp:
	ar = 0
	Fn11878(m, ar, 8895068, ar)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	bn = ar
bq:
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	g = bn
	bo = cs
	goto ac
br:
	cp = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	cq = Fn6406(m, b, cp, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	bn = cq
	goto bq
bo:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm != 0 {
		goto br
	}
	goto bp
ad:
	if c == 0 {
		K = g
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp == 0 {
		K = g
		goto w
	}
	bq = 0
	if 2 <= uint32(l3-1) {
		goto a
	}
	bD = bq
	aD = bq
	O = bp
	goto ah
v:
	*(*int32)(unsafe.Add(a, uint32(as))) = bv
	J = bu
	goto o
l:
	if as == 0 {
		J = w
		goto o
	}
	bu = w
	bv = I
	goto v
bs:
	h = g
	e = at
bt:
	if v < 0 {
		goto C
	}
	if e <= v {
		goto C
	}
	I = e
	w = h
	goto l
af:
	if g != 0 {
		goto bs
	}
	I = at
	w = 0
	goto l
bu:
	I = i
	w = 0
	goto l
C:
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if cu != 1 {
		i = e
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+24))
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au == 0 {
		goto bv
	}
	if H == 0 {
		i = e
		goto d
	}
bw:
	if cv != 0 {
		goto bx
	}
	br = 8
by:
	cx = *(*int32)(unsafe.Add(a, uint32(H+br)))
	if au != 0 {
		goto bz
	}
	bs = 0
bA:
	cy = Fn12692(m, cx, bs)
	a = m.M
	if cy == 0 {
		i = e
		goto d
	}
D:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch cz - 1 {
	case 0:
		goto bB
	case 1:
		goto E
	default:
		i = e
	}
d:
	bt = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bt != 0 {
		h = bt
		e = i
		goto bt
	}
	goto bu
bv:
	if H == 0 {
		goto D
	}
	cw = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if cw != 0 {
		goto bw
	}
	goto D
bx:
	br = 12
	goto by
bz:
	bs = au + 16
	goto bA
E:
	if v == e {
		goto bC
	}
	i = e + 1
	goto d
bB:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cC = Fn12692(m, cA, cB+16)
	a = m.M
	if cC == 0 {
		i = e
		goto d
	}
	goto E
bC:
	I = v
	w = h
	goto l
A:
	cK = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	Fn6411(m, b, f, l4, 1, l, cK, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	goto a
a8:
	if L == 0 {
		goto B
	}
	cH = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cH != 0 {
		goto a9
	}
	goto B
ba:
	bx = 12
	goto bb
bc:
	N = aw + 16
	goto bd
be:
	y = 1
	goto j
bf:
	y = 0
	goto j
bg:
	y = 0
	goto j
bi:
	y = 0
	goto j
bj:
	z = 1
	goto k
bk:
	z = 0
	goto k
bl:
	z = 0
	goto k
bn:
	z = 0
	goto k
ai:
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	Fn8929(m, 0, 2, 8440789, d)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	goto aj
au:
	aE = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(V)))
	aF = c0 + 16
	if aE == aF {
		goto bD
	}
	if aE == 0 {
		goto bE
	}
	if aF == 0 {
		goto bF
	}
	aG = aE
	aH = aF
bG:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bJ != c1 {
		goto bH
	}
	bK = 1
	if bJ != 0 {
		aG = aG + bK
		aH = aH + bK
		goto bG
	}
	B = 1
m:
	if B == 0 {
		R = j
		goto q
	}
	goto av
bD:
	B = 1
	goto m
bE:
	B = 0
	goto m
bF:
	B = 0
	goto m
bH:
	B = 0
	goto m
aw:
	if P == 0 {
		goto y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if c3 != 0 {
		goto ax
	}
	goto y
ay:
	bL = 12
	goto az
aA:
	Q = aI + 16
	goto aB
aC:
	C = 1
	goto e
aD:
	C = 0
	goto e
aE:
	C = 0
	goto e
aG:
	C = 0
	goto e
aH:
	bO = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	Fn6411(m, b, A, l4, bO, bO, c6, c7)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ah, ai, o, cJ, z, cK, N, cL, h, O, c, cM, cN, bi, aj, bj int32
	var bk, cO, bl, cP, ak, P, cQ, al, am, an, bm, bn, bo, ao, bp, ap int32
	var bq, aq, cR, j, br, p, ar, q, bs, bt, bu, A, as, Z, cS, B int32
	var bv, cT, cU, bw, cV, bx, at, au, av, aw, by, cW, ax, bz, ay, v int32
	var Q, cX, cY, bA, bB, cZ, c0, bC, C, aa, az, R, S, c1, bD, c2 int32
	var aA, c3, bE, T, e, c4, bF, g, c5, i, D, b, c6, c7, bG, aB int32
	var bH, bI, c8, bJ, c9, aC, U, da, aD, aE, aF, bK, bL, bM, aG, bN int32
	var aH, bO, aI, db, k, bP, r, aJ, s, bQ, bR, bS, E, aK, ab, dc int32
	var F, bT, dd, de, bU, df, bV, aL, aM, aN, aO, bW, dg, aP, bX, aQ int32
	var w, V, dh, di, bY, bZ, dj, dk, b0, G, ac, dl, b1, aR, l, dm int32
	var dn, b2, b3, aS, aT, aU, b4, b5, b6, aV, b7, aW, do, b8, dp, b9 int32
	var dq, W, dr, ca, ds, dt, du, dv, cb, cc, dw, cd, aX, ce, ad, dx int32
	var dy, cf, aY, dz, cg, H, ch, ci, dA, x, dB, f, d, I, dC, dD int32
	var cj, aZ, ck, cl, dE, cm, dF, a0, X, dG, a1, a2, a3, cn, co, cp int32
	var a4, cq, a5, cr, a6, dH, n, cs, t, a7, u, ct, cu, cv, J, a8 int32
	var ae, dI, K, cw, dJ, dK, cx, dL, cy, a9, ba, bb, bc, cz, dM, bd int32
	var cA, be, y, Y, dN, dO, cB, cC, dP, dQ, cD, L, af, bf, bg, cE int32
	var dR, cF, bh, cG, dS, dT, dU, cH, dV, dW, dX, cI, dY, dZ, d0, ag int32
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ah) < uint32(ai) {
		goto t
	}
	if uint32(ai) < uint32(ah) {
		goto b
	}
	l = Fn11712(m, l2, 0)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b2 = dn & 64
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aS = 0
	if b3 == aS {
		aW = aS
		goto j
	}
	aT = l1
	aU = l + 16
	b4 = b3
u:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if b5 == b6 {
		goto v
	}
	aW = b5 - b6
j:
	if aW != 0 {
		goto w
	}
	if b2 != 0 {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	b9 = dp - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto k
	}
	Fn9443(m, l)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
k:
	W = Fn9490(m, l4&-8+24)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	ca = W + 16
	if l4 != 0 {
		goto x
	}
y:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(ca+l4))) = uint8(ds)
	dt = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = dt + 1
	ag = W
i:
	return ag
b:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dZ&64 != 0 {
		goto z
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d0 + 1
	return l0
c:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dW&64 != 0 {
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(o)))
	cI = dX - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto l
	}
	Fn9443(m, o)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
l:
	if O != 0 {
		ag = O
		goto i
	}
	goto b
A:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = l4 - cd
	if uint32(cd) < uint32(l4) {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cf = dy + aX*D
	aY = Fn9490(m, cf&-8+24)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aY))) = 94489280513
	cg = cf
	H = aY
C:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cg
	ch = 16
	ci = l0 + ch
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = l1 + dA
	dB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = l1
	d = dB
	I = H + ch
D:
	switch d {
	case 0:
		af = f
		goto m
	case 1:
		goto E
	default:
	}
	cj = x - f
	if uint32(cj) < uint32(d) {
		goto d
	}
	if base.B2i32(1023 < uint32(cj))&base.B2i32(9 <= uint32(d)) == 0 {
		goto F
	}
	a6 = 0
	dH = m.G0
	n = dH - 1024
	m.G0 = n
	cs = d - 1
	if uint32(x-f) <= uint32(cs) {
		goto G
	}
	t = d + 1
	a7 = -1024
H:
	u = n + a7
	*(*int32)(unsafe.Add(a, uint32(u+1052))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1048))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1044))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1040))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1036))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1032))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1028))) = t
	*(*int32)(unsafe.Add(a, uint32(u+1024))) = t
	ct = a7 + 32
	if ct != 0 {
		a7 = ct
		goto H
	}
	cu = 3
	cv = d & cu
	if uint32(cu) <= uint32(cs) {
		goto I
	}
	ba = a6
J:
	bb = d - ba
	bc = g + ba
	cz = cv
K:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*int32)(unsafe.Add(a, uint32(n+dM<<2))) = bb
	bd = 1
	cA = cz - bd
	if cA != 0 {
		bb = bb - bd
		bc = bc + bd
		cz = cA
		goto K
	}
L:
	be = x - d
	if uint32(be) < uint32(f) {
		goto M
	}
	y = f
N:
	Y = 0
O:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(g+Y))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(y+Y))))
	if dN != dO {
		goto P
	}
	cB = Y + 1
	if d != cB {
		Y = cB
		goto O
	}
	L = y
e:
	m.G0 = n + 1024
	af = L
m:
	if af == 0 {
		goto d
	}
	bf = af
Q:
	bg = bf - f
	if bg != 0 {
		goto R
	}
S:
	cE = bg + I
	if l4 != 0 {
		goto T
	}
U:
	dR = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = dR + 1
	cF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = bf + cF
	d = cF
	I = cE + l4
	goto D
n:
	Fn9443(m, cc)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
f:
	if D != 0 {
		goto A
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if du&64 != 0 {
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = dv - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto b
	}
	cc = e
	goto n
t:
	if l4 == ah {
		goto V
	}
	T = l1 + ai
	e = Fn11712(m, l2, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bF = e + 17
	g = e + 16
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = l1
	D = 0
	b = c5
W:
	switch b {
	case 0:
		ac = i
		goto o
	case 1:
		goto X
	default:
	}
	bG = T - i
	if uint32(bG) < uint32(b) {
		goto f
	}
	if base.B2i32(1023 < uint32(bG))&base.B2i32(9 <= uint32(b)) == 0 {
		goto Y
	}
	aI = 0
	db = m.G0
	k = db - 1024
	m.G0 = k
	bP = b - 1
	if uint32(T-i) <= uint32(bP) {
		goto Z
	}
	r = b + 1
	aJ = -1024
aa:
	s = k + aJ
	*(*int32)(unsafe.Add(a, uint32(s+1052))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1048))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1044))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1040))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1036))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1032))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1028))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1024))) = r
	bQ = aJ + 32
	if bQ != 0 {
		aJ = bQ
		goto aa
	}
	bR = 3
	bS = b & bR
	if uint32(bR) <= uint32(bP) {
		goto ab
	}
	aM = aI
ac:
	aN = b - aM
	aO = g + aM
	bW = bS
ad:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	*(*int32)(unsafe.Add(a, uint32(k+dg<<2))) = aN
	aP = 1
	bX = bW - aP
	if bX != 0 {
		aN = aN - aP
		aO = aO + aP
		bW = bX
		goto ad
	}
ae:
	aQ = T - b
	if uint32(aQ) < uint32(i) {
		goto af
	}
	w = i
ag:
	V = 0
ah:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(g+V))))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(w+V))))
	if dh != di {
		goto ai
	}
	bY = V + 1
	if b != bY {
		V = bY
		goto ah
	}
	G = w
g:
	m.G0 = k + 1024
	ac = G
o:
	if ac == 0 {
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = ac
	aR = dl
aj:
	i = b1 + aR
	D = D + 1
	b = aR
	goto W
V:
	o = Fn11712(m, l2, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	z = o + 16
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = l1 + cK
	cL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = l1
	O = 0
	c = cL
ak:
	switch c {
	case 0:
		aa = h
		goto p
	case 1:
		goto al
	default:
	}
	bi = N - h
	if uint32(bi) < uint32(c) {
		goto c
	}
	if base.B2i32(8 < uint32(c))&base.B2i32(1024 <= uint32(bi)) == 0 {
		goto am
	}
	aq = 0
	cR = m.G0
	j = cR - 1024
	m.G0 = j
	br = c - 1
	if uint32(N-h) <= uint32(br) {
		goto an
	}
	p = c + 1
	ar = -1024
ao:
	q = j + ar
	*(*int32)(unsafe.Add(a, uint32(q+1052))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1048))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1044))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1040))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1036))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1032))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1028))) = p
	*(*int32)(unsafe.Add(a, uint32(q+1024))) = p
	bs = ar + 32
	if bs != 0 {
		ar = bs
		goto ao
	}
	bt = 3
	bu = c & bt
	if uint32(bt) <= uint32(br) {
		goto ap
	}
	au = aq
aq:
	av = c - au
	aw = z + au
	by = bu
ar:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	*(*int32)(unsafe.Add(a, uint32(j+cW<<2))) = av
	ax = 1
	bz = by - ax
	if bz != 0 {
		av = av - ax
		aw = aw + ax
		by = bz
		goto ar
	}
as:
	ay = N - c
	if uint32(ay) < uint32(h) {
		goto at
	}
	v = h
au:
	Q = 0
av:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(z+Q))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(v+Q))))
	if cX != cY {
		goto aw
	}
	bA = Q + 1
	if c != bA {
		Q = bA
		goto av
	}
	C = v
h:
	m.G0 = j + 1024
	aa = C
p:
	if aa == 0 {
		goto c
	}
	az = aa
ax:
	if O == 0 {
		goto ay
	}
	aA = O
az:
	if l4 != 0 {
		goto aA
	}
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = c3 + 1
	bE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = az + bE
	O = aA
	c = bE
	goto ak
a:
	return 0
al:
	cM = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	cN = Fn28008(m, h, cM, N-h)
	a = m.M
	aa = cN
	goto p
am:
	aj = N - c
	if uint32(aj) < uint32(h) {
		goto c
	}
	bj = c - 2
	bk = 1
	cO = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	bl = c - bk
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(z+bl))))
	ak = h
aC:
	P = Fn28008(m, ak, cO, aj+bk-ak)
	a = m.M
	if P == 0 {
		goto c
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(P+bl))))
	if cQ == cP {
		goto aD
	}
aE:
	bq = P + 1
	if uint32(bq) <= uint32(aj) {
		ak = bq
		goto aC
	}
	goto c
aD:
	al = 0
	if bj == al {
		ap = al
		goto q
	}
	am = o + 17
	an = P + 1
	bm = bj
aF:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bn == bo {
		goto aG
	}
	ap = bn - bo
q:
	if ap == 0 {
		az = P
		goto ax
	}
	goto aE
aG:
	ao = 1
	bp = bm - ao
	if bp != 0 {
		am = am + ao
		an = an + ao
		bm = bp
		goto aF
	}
	ap = al
	goto q
an:
	C = aq
	goto h
ap:
	A = c
	as = aq
aH:
	Z = z + as
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	B = 2
	*(*int32)(unsafe.Add(a, uint32(j+cS<<(uint(B)%32)))) = A
	bv = 1
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(Z+bv))))
	*(*int32)(unsafe.Add(a, uint32(j+cT<<(uint(B)%32)))) = A - bv
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(Z+B))))
	*(*int32)(unsafe.Add(a, uint32(j+cU<<(uint(B)%32)))) = A - B
	bw = 3
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(Z+bw))))
	*(*int32)(unsafe.Add(a, uint32(j+cV<<(uint(B)%32)))) = A - bw
	bx = 4
	at = as + bx
	if c&-4 != at {
		A = A - bx
		as = at
		goto aH
	}
	if bu == 0 {
		goto as
	}
	au = at
	goto aq
at:
	C = 0
	goto h
aI:
	C = bB
	goto h
aw:
	if c == Q {
		goto aJ
	}
	bB = 0
	if v == ay {
		C = bB
		goto h
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(v+c))))
	c0 = *(*int32)(unsafe.Add(a, uint32(j+cZ<<2)))
	bC = v + c0
	if uint32(bC) <= uint32(ay) {
		v = bC
		goto au
	}
	goto aI
aJ:
	C = v
	goto h
ay:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = Fn9490(m, R&-8+24)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(S))) = 94489280513
	bD = S + 16
	if R != 0 {
		goto aK
	}
aL:
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(R+bD))) = uint8(c2)
	aA = S
	goto az
aK:
	base.MemoryCopy(m, bD, l0+16, R)
	goto aL
aA:
	base.MemoryCopy(m, aA+(az-l1)+16, l3, l4)
	goto aB
X:
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	c7 = Fn28008(m, i, c6, T-i)
	a = m.M
	ac = c7
	goto o
Y:
	aB = T - b
	if uint32(aB) < uint32(i) {
		goto f
	}
	bH = b - 2
	bI = 1
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	bJ = b - bI
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g+bJ))))
	aC = i
aM:
	U = Fn28008(m, aC, c8, aB+bI-aC)
	a = m.M
	if U == 0 {
		goto f
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(U+bJ))))
	if da == c9 {
		goto aN
	}
aO:
	bO = U + 1
	if uint32(bO) <= uint32(aB) {
		aC = bO
		goto aM
	}
	goto f
aN:
	aD = 0
	if bH == aD {
		aH = aD
		goto r
	}
	aE = bF
	aF = U + 1
	bK = bH
aP:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bL == bM {
		goto aQ
	}
	aH = bL - bM
r:
	if aH == 0 {
		b1 = U
		aR = b
		goto aj
	}
	goto aO
aQ:
	aG = 1
	bN = bK - aG
	if bN != 0 {
		aE = aE + aG
		aF = aF + aG
		bK = bN
		goto aP
	}
	aH = aD
	goto r
Z:
	G = aI
	goto g
ab:
	E = b
	aK = aI
aR:
	ab = g + aK
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	F = 2
	*(*int32)(unsafe.Add(a, uint32(k+dc<<(uint(F)%32)))) = E
	bT = 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(ab+bT))))
	*(*int32)(unsafe.Add(a, uint32(k+dd<<(uint(F)%32)))) = E - bT
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ab+F))))
	*(*int32)(unsafe.Add(a, uint32(k+de<<(uint(F)%32)))) = E - F
	bU = 3
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ab+bU))))
	*(*int32)(unsafe.Add(a, uint32(k+df<<(uint(F)%32)))) = E - bU
	bV = 4
	aL = aK + bV
	if b&-4 != aL {
		E = E - bV
		aK = aL
		goto aR
	}
	if bS == 0 {
		goto ae
	}
	aM = aL
	goto ac
af:
	G = 0
	goto g
aS:
	G = bZ
	goto g
ai:
	if b == V {
		goto aT
	}
	bZ = 0
	if w == aQ {
		G = bZ
		goto g
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(w+b))))
	dk = *(*int32)(unsafe.Add(a, uint32(k+dj<<2)))
	b0 = w + dk
	if uint32(b0) <= uint32(aQ) {
		w = b0
		goto ag
	}
	goto aS
aT:
	G = w
	goto g
v:
	aV = 1
	b7 = b4 - aV
	if b7 != 0 {
		aT = aT + aV
		aU = aU + aV
		b4 = b7
		goto u
	}
	aW = aS
	goto j
w:
	if b2 != 0 {
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(l)))
	b8 = do - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 == 0 {
		cc = l
		goto n
	}
	goto b
x:
	base.MemoryCopy(m, ca, l3, l4)
	goto y
B:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = Fn9504(m, D, aX, ce&-8+24)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if ad != 0 {
		*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(ad))) = 94489280513
		cg = ce + aX*D
		H = ad
		goto C
	}
	return 0
aU:
	if uint32(f) < uint32(x) {
		goto aV
	}
	cG = I
aW:
	dS = 0
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(dS)
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dT&64 != 0 {
		ag = H
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	cH = dU - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	if cH != 0 {
		ag = H
		goto i
	}
	Fn9443(m, e)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	return H
d:
	goto aU
E:
	dC = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	dD = Fn28008(m, f, dC, x-f)
	a = m.M
	af = dD
	goto m
F:
	aZ = x - d
	if uint32(aZ) < uint32(f) {
		goto d
	}
	ck = d - 2
	cl = 1
	dE = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	cm = d - cl
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(g+cm))))
	a0 = f
aX:
	X = Fn28008(m, a0, dE, aZ+cl-a0)
	a = m.M
	if X == 0 {
		goto d
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(X+cm))))
	if dG == dF {
		goto aY
	}
aZ:
	cr = X + 1
	if uint32(cr) <= uint32(aZ) {
		a0 = cr
		goto aX
	}
	goto d
aY:
	a1 = 0
	if ck == a1 {
		a5 = a1
		goto s
	}
	a2 = bF
	a3 = X + 1
	cn = ck
a0:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if co == cp {
		goto a1
	}
	a5 = co - cp
s:
	if a5 == 0 {
		bf = X
		goto Q
	}
	goto aZ
a1:
	a4 = 1
	cq = cn - a4
	if cq != 0 {
		a2 = a2 + a4
		a3 = a3 + a4
		cn = cq
		goto a0
	}
	a5 = a1
	goto s
G:
	L = a6
	goto e
I:
	J = d
	a8 = a6
a2:
	ae = g + a8
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	K = 2
	*(*int32)(unsafe.Add(a, uint32(n+dI<<(uint(K)%32)))) = J
	cw = 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae+cw))))
	*(*int32)(unsafe.Add(a, uint32(n+dJ<<(uint(K)%32)))) = J - cw
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(ae+K))))
	*(*int32)(unsafe.Add(a, uint32(n+dK<<(uint(K)%32)))) = J - K
	cx = 3
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(ae+cx))))
	*(*int32)(unsafe.Add(a, uint32(n+dL<<(uint(K)%32)))) = J - cx
	cy = 4
	a9 = a8 + cy
	if d&-4 != a9 {
		J = J - cy
		a8 = a9
		goto a2
	}
	if cv == 0 {
		goto L
	}
	ba = a9
	goto J
M:
	L = 0
	goto e
a3:
	L = cC
	goto e
P:
	if d == Y {
		goto a4
	}
	cC = 0
	if y == be {
		L = cC
		goto e
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(y+d))))
	dQ = *(*int32)(unsafe.Add(a, uint32(n+dP<<2)))
	cD = y + dQ
	if uint32(cD) <= uint32(be) {
		y = cD
		goto N
	}
	goto a3
a4:
	L = y
	goto e
R:
	base.MemoryCopy(m, I, ci+(f-l1), bg)
	goto S
T:
	base.MemoryCopy(m, cE, l3, l4)
	goto U
aV:
	bh = x - f
	if bh != 0 {
		goto a5
	}
a6:
	cG = bh + I
	goto aW
a5:
	base.MemoryCopy(m, I, ci+(f-l1), bh)
	goto a6
z:
	return l0
}
func Fn8310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, b, an, ao, ap, aq, ar, c, as, at, B, C, n, au, av, D int32
	var aw, o, ax, ay, E, az, f, g, aA, F, aB, h, aC, G, aD, aE int32
	var H, I, w, p, aF, aG, d, aH, aI, J, K, q, aJ, aK, L, N int32
	var aL, aM, O, aN, aO, P, aP, aQ, aR, aS, aT, Q, aU, aV, R, aW int32
	var aX, S, aY, aZ, a0, T, a1, r, a2, a3, x, a4, a5, y, a6, a7 int32
	var z, a8, a9, U, ba, V, bb, bc, bd, be, bf, W, bg, bh, bi, bj int32
	var s, bk, bl, X, bm, i, j, bn, Y, bo, k, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, Z, A, t, bz, bA, e, bB, bC, aa, ab, u int32
	var bD, bE, ac, ad, bF, bG, ae, bH, bI, af, bJ, bK, bL, bM, bN, ag int32
	var bO, bP, ah, bQ, bR, ai, bS, bT, bU, bV, bW, bX, bY, v, bZ, l int32
	var b0, b1, b2, b3, b4, b5, aj, b6, b7, b8, b9, ca, ak, cb, cc, cd int32
	var al, ce int32
	_, _, _ = aQ, bK, bW
	am = m.G0
	b = am - 80
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, _consts[39]))
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, _consts[43]))
	if ao != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = ap + 1
	aq = Fn28022(m, l1)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn8311(m, l1, aq, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if at == 1 {
		goto p
	}
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aw != 0 {
		goto r
	}
s:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if be == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, _consts[39]))
	if bf != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if W <= 255 {
		goto t
	}
	if W != 256 {
		goto c
	}
	ak = 0
	Fn8929(m, ak, 2, 8909768, ak)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
c:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cc&64 != 0 {
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	al = cd - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
p:
	B = c + 16
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != 0 {
		goto u
	}
v:
	goto q
u:
	n = B
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(av)
	D = n + 1
	if uint32(D) < uint32(B+C) {
		n = D
		goto w
	}
	goto v
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0 + 280
	o = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if o == 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(E) <= uint32(o) {
		goto y
	}
	f = E - o
	g = Fn9490(m, f&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	F = g + 16
	if f != 0 {
		goto z
	}
A:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(f+F))) = uint8(aB)
	h = g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aC&64 != 0 {
		goto B
	}
	G = 262
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	aD = Fn11261(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	H = b - -64
	if l2 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I == 0 {
		goto e
	}
	w = I
	p = l2 + 8
D:
	aF = Fn28022(m, w)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn8311(m, w, aF, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if aI == 1 {
		goto E
	}
F:
	N = *(*int32)(unsafe.Add(a, uint32(p-4)))
	aL = Fn28022(m, N)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = Fn8311(m, N, aL, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	aO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aO&64 != 0 {
		goto G
	}
	P = 262
H:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aQ = Fn11293(m, aP, d, b+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aS&64 != 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = aT - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto g
	}
	Fn9443(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
g:
	aV = *(*int32)(unsafe.Add(a, _consts[43]))
	if aV == 0 {
		goto I
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aW&64 != 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	S = aX - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto h
	}
	Fn9443(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
h:
	Fn11805(m, b+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn11805(m, H)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
x:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&64 != 0 {
		h = c
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	h = c
	goto d
y:
	az = *(*int32)(unsafe.Add(a, _consts[45]))
	h = az
	goto d
z:
	base.MemoryCopy(m, F, o+c+16, f)
	goto A
B:
	G = 6
	goto C
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+6)))
	if a1&4 == 0 {
		y = T
		goto i
	}
	r = Fn9474(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, r, a3, int32(156))
	x = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if a4&64 != 0 {
		y = r
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
	y = r
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = 0
	Fn10039(m, y, a6, a7, z, 3, b+32, z, z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if a9 == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = *(*int32)(unsafe.Add(a, uint32(U)))
	V = ba - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if V != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9443(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
j:
	Fn11805(m, H)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto s
E:
	J = d + 16
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K != 0 {
		goto J
	}
K:
	goto F
J:
	q = J
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aK)
	L = q + 1
	if uint32(L) < uint32(J+K) {
		q = L
		goto L
	}
	goto K
G:
	P = 6
	goto H
I:
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if R == 0 {
		goto e
	}
	w = R
	p = p + 8
	goto D
t:
	bg = Fn11261(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bg
	bi = Fn11261(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	s = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if s == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(X) <= uint32(s) {
		goto N
	}
	i = X - s
	j = Fn9490(m, i&-8+24)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	Y = j + 16
	if i != 0 {
		goto O
	}
P:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(i+Y))) = uint8(bo)
	k = j
f:
	Fn8312(m, l0, k)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn9581(m, b+32, 8767714, 3, k)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn9582(m, b+32, 8815075, 4, 8686069)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	Fn9577(m, b+32, 8714586, 5, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bu&64 == 0 {
		goto Q
	}
R:
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	*(*int32)(unsafe.Add(a, uint32(bx+by<<2-4))) = c
	if l2 == 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Z == 0 {
		goto k
	}
	A = Z
	t = l2 + 8
S:
	bz = Fn28022(m, A)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = Fn8311(m, A, bz, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	if bC == 1 {
		goto T
	}
U:
	ad = *(*int32)(unsafe.Add(a, uint32(t-4)))
	bF = Fn28022(m, ad)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = Fn8311(m, ad, bF, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	bI = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bI&64 != 0 {
		goto V
	}
	af = 262
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bK = Fn11293(m, bJ, e, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bM&64 != 0 {
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = bN - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto l
	}
	Fn9443(m, e)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
l:
	bP = *(*int32)(unsafe.Add(a, _consts[43]))
	if bP == 0 {
		goto X
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bQ&64 != 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = bR - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto m
	}
	Fn9443(m, c)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
m:
	Fn11805(m, b+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
M:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bk&64 != 0 {
		k = c
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bl + 1
	k = c
	goto f
N:
	bm = *(*int32)(unsafe.Add(a, _consts[45]))
	k = bm
	goto f
O:
	base.MemoryCopy(m, Y, s+c+16, i)
	goto P
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
	goto R
n:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if bZ == 7 {
		goto Y
	}
	Fn11805(m, b+32)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto c
k:
	Fn11805(m, b+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto n
Z:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bW = Fn11298(m, bV, 8542692, 10, b+16)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto n
T:
	aa = e + 16
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ab != 0 {
		goto aa
	}
ab:
	goto U
aa:
	u = aa
ac:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[44]))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bE)
	ac = u + 1
	if uint32(ac) < uint32(aa+ab) {
		u = ac
		goto ac
	}
	goto ab
V:
	af = 6
	goto W
X:
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	if ah == 0 {
		goto Z
	}
	A = ah
	t = t + 8
	goto S
Y:
	l = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(b0) < 2 {
		goto o
	}
	b1 = Fn11286(m, l)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if b3&64 != 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b4 - 1
o:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	aj = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	b6 = Fn11308(m, aj, b+32)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto ad
	}
	Fn11805(m, b+32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto c
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = b8 - 1
	goto c
}
func Fn8879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, aH, b, aI, aJ, U, I, J, K, aK, V, aL, L, W, X, Y int32
	var t, u, p, Z, j, aM, aN, aO, aP, aa, ab, ac, v, ad, k, q int32
	var N, aQ, ae, w, aR, af, ag, ah, r, ai, aS, l, O, aj, ak, x int32
	var al, aT, c, y, aU, am, aV, s, z, an, aW, ao, aX, A, ap, B int32
	var aq, P, ar, Q, d, as, at, au, av, aY, aZ, a0, a1, a2, a3, R int32
	var aw, C, ax, ay, az, a4, e, n, aA, a5, D, a6, f, h, a7, a8 int32
	var a9, ba, bb, bc, E, aB, S, g, bd, be, bf, bg, bh, bi, F, aC int32
	var bj, G, aD, aE, i, bk, bl, bm, bn, bo, bp, aF, bq, br, aG, bs int32
	var bt, bu, bv, o int32
	var T, bw, bx int64
	H = 0
	aH = m.G0
	b = aH - 5440
	m.G0 = b
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	J = b + 32 | 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	if K == H {
		goto n
	}
	L = J
o:
	W = 252
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = Fn28022(m, X)
	a = m.M
	if uint32(W) <= uint32(Y) {
		goto p
	}
	t = Y
q:
	if t != 0 {
		goto r
	}
s:
	u = 0
	p = L + t
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(u)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Z != 0 {
		goto t
	}
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = aa
	ab = b + 32
	ac = p + 2
	if uint32(ac-ab) <= 5397 {
		k = ac
		q = ab
		goto d
	}
	o = u
b:
	m.G0 = b + 5440
	return o
a:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+42)))
	if bk == 1 {
		goto u
	}
	bq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	aG = m.T0[br].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, U, aJ, b+32, i-b-36, aI, I)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	if aG != 0 {
		o = aG
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	m.T0[bu].(func(*base.Module, int32, int32))(m, l0+692, 6)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	o = 0
	goto b
n:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+45)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+53)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = T
	bw = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = bw
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aK)
	V = b + 68
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if aL != 1 {
		i = V
		goto a
	}
	L = V
	goto o
p:
	t = W
	goto q
r:
	base.MemoryCopy(m, L, X, t)
	goto s
d:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if N == 0 {
		goto v
	}
	ae = 1024
	if uint32(ae) <= uint32(N) {
		goto w
	}
	w = N
x:
	if w != 0 {
		goto y
	}
z:
	af = k + w
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ag)
	ah = af + 1
	if K == ag {
		l = ah
		goto e
	}
	r = ah
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if ai == 0 {
		l = r
		goto e
	}
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ai)
	l = r + 2
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if O != 0 {
		goto B
	}
	c = l
C:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if y == 0 {
		i = c
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if aU == 0 {
		i = c
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if am == 0 {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)+16))
	s = aV
	z = H
	an = am * 24
E:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(s+8))))
	if aW == 0 {
		d = z
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if ao == 0 {
		d = z
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	A = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ap = 1
	B = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if uint32(B) < 251 {
		P = ap
		goto j
	}
	if uint32(B) < 65536 {
		P = 3
		goto j
	}
	if uint32(B) < 16777216 {
		goto F
	}
	aq = 9
G:
	P = aq
j:
	if uint32(A) < 251 {
		Q = ap
		goto k
	}
	if uint32(A) < 65536 {
		Q = 3
		goto k
	}
	if uint32(A) < 16777216 {
		goto H
	}
	ar = 9
I:
	Q = ar
k:
	d = A + z + B + P + Q
i:
	as = 24
	at = an - as
	if at != 0 {
		s = s + as
		z = d
		an = at
		goto E
	}
	if uint32(d) < 251 {
		R = d
		goto l
	}
	if uint32(d) < 16777216 {
		goto J
	}
	au = 9
K:
	if uint32(d) < 65536 {
		goto L
	}
	av = au
M:
	if 5398 <= uint32(c-q+d+av) {
		i = c
		goto a
	}
	if uint32(d) <= 65535 {
		goto N
	}
	if uint32(d) <= 16777215 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1)) = base.I64_extend_i32_u(d)
	a3 = 254
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a3)
	C = 9
f:
	ax = c + C
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if az == 0 {
		i = ax
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	e = ax
	n = a4
	aA = az * 24
P:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if a5 == 0 {
		G = e
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(n+20)))
	if D == 0 {
		G = e
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	h = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if uint32(h) <= 250 {
		goto Q
	}
	if uint32(h) <= 65535 {
		goto R
	}
	if uint32(h) <= 16777215 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1)) = base.I64_extend_i32_u(h)
	bc = 254
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bc)
	E = 9
g:
	aB = E + e
	S = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if S != 0 {
		goto T
	}
U:
	g = aB + S
	if uint32(f) <= 250 {
		goto V
	}
	if uint32(f) <= 65535 {
		goto W
	}
	if uint32(f) <= 16777215 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(g)+1)) = base.I64_extend_i32_u(f)
	bi = 254
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bi)
	F = 9
h:
	aC = g + F
	if f != 0 {
		goto Y
	}
Z:
	G = aC + f
m:
	aD = 24
	aE = aA - aD
	if aE != 0 {
		e = G
		n = n + aD
		aA = aE
		goto P
	}
	i = G
	goto a
aa:
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(j)
	v = p + 2
	if 5397 < uint32(v-(b+32)+j) {
		o = u
		goto b
	}
	ad = b + 32
	if j == 0 {
		k = v
		q = ad
		goto d
	}
	if j != 0 {
		goto ab
	}
ac:
	k = v + j
	q = ad
	goto d
t:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(j) < 256 {
		goto aa
	}
	aM = *(*int32)(unsafe.Add(a, uint32(I)+556))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.T0[aN].(func(*base.Module, int32, int32, int32, int32))(m, I, 2000, 9210829, 8713849)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8713849
	Fn8929(m, 0, 2, 8580673, b+16)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		o = u
		goto b
	}
c:
	return 0
ab:
	base.MemoryCopy(m, v, Z, j)
	goto ac
v:
	if K == 0 {
		l = k
		goto e
	}
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aQ)
	r = k + 1
	goto A
w:
	w = ae
	goto x
y:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	base.MemoryCopy(m, k, aR, w)
	goto z
B:
	aj = Fn28022(m, O)
	a = m.M
	ak = q - l + 5396
	if uint32(aj) < uint32(ak) {
		goto ad
	}
	x = ak
ae:
	if x != 0 {
		goto af
	}
ag:
	al = l + x
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(aT)
	c = al + 1
	goto C
ad:
	x = aj
	goto ae
af:
	base.MemoryCopy(m, l, O, x)
	goto ag
l:
	aw = 1
	if 5397 < uint32(c-q+R+aw) {
		i = c
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(R)
	C = aw
	goto f
D:
	R = H
	goto l
F:
	aq = 4
	goto G
H:
	ar = 4
	goto I
J:
	au = 4
	goto K
L:
	av = 3
	goto M
N:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(d)
	aY = 252
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aY)
	aZ = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aZ)
	C = 3
	goto f
O:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(d)
	a0 = 253
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a0)
	a1 = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(a1)
	a2 = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(a2)
	C = 4
	goto f
Q:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(h)
	E = 1
	goto g
R:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(h)
	a7 = 252
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a7)
	a8 = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(a8)
	E = 3
	goto g
S:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(h)
	a9 = 253
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a9)
	ba = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(ba)
	bb = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bb)
	E = 4
	goto g
T:
	base.MemoryCopy(m, aB, D+16, S)
	goto U
V:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(f)
	F = 1
	goto h
W:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(f)
	bd = 252
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bd)
	be = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(be)
	F = 3
	goto h
X:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(f)
	bf = 253
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bf)
	bg = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(bg)
	bh = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bh)
	F = 4
	goto h
Y:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, aC, bj+16, f)
	goto Z
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i - J
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+852))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+36))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+8, bl)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	if bo != 0 {
		goto ah
	}
	aF = i - b - 36
ai:
	o = aF
	goto b
ah:
	aF = 0
	goto ai
}
func Fn8913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aG, b, aH, D, R, E, aa, aI, aJ, aK, aL, aM, ab, aN, ac int32
	var aO, aP, aQ, e, F, aR, d, ad, f, ae, G, af, ag, aS, l, n int32
	var o, aT, aU, aV, aW, h, i, ah, ai, aX, p, q, aj, aY, r, ak int32
	var aZ, s, al, H, a0, a1, am, I, a2, t, u, a3, an, a4, a5, a6 int32
	var ao, a7, a8, v, w, a9, ap, ba, bb, j, J, bc, aq, S, ar, T int32
	var U, bd, as, be, g, k, at, au, K, V, av, aw, W, ax, ay, az int32
	var bf, X, aA, L, Y, N, aB, O, bg, bh, Z, P, bi, bj, x, bk int32
	var bl, bm, aC, bn, bo, y, z, bp, aD, bq, aE, Q, br, A, B, bs int32
	var aF, bt, bu, c int32
	_ = aR
	C = 0
	aG = m.G0
	b = aG - 4256
	m.G0 = b
	if l0 == C {
		c = C
		goto a
	}
	aH = Fn28022(m, l0)
	a = m.M
	if aH != l1 {
		c = C
		goto a
	}
	D = C
p:
	R = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if base.B2i32(uint32(E-48) < 10)|base.B2i32(uint32(E|32-97) < 26) == 0 {
		goto q
	}
r:
	D = D + 1
	goto p
a:
	m.G0 = b + 4256
	return c
s:
	if E != 58 {
		goto g
	}
	if D < 2 {
		goto g
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(R+1))))
	if aI != 47 {
		goto g
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(R+2))))
	if aJ != 47 {
		goto g
	}
	aK = Fn9264(m, l0, b+156, 128)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK == 25493460 {
		goto t
	}
u:
	c = 0
	goto a
j:
	goto s
q:
	aa = E - 43
	if 3 < uint32(aa) {
		goto j
	}
	if aa == 1 {
		goto j
	}
	goto r
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ac != 46 {
		goto k
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch aO - 46 {
	case 0:
		goto v
	case 1:
		goto c
	default:
	}
k:
	if l2 == 0 {
		goto c
	}
	if ac == 47 {
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aQ == 0 {
		goto c
	}
	e = l1 + 1
	F = 4094
	aR = base.B2i32(uint32(F) < uint32(l1))
	d = l2
w:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ad == 0 {
		goto d
	}
	f = 0
	ae = ad
x:
	G = ae & 255
	if base.B2i32(uint32(G-48) < 10)|base.B2i32(uint32(G|32-97) < 26) == 0 {
		goto y
	}
z:
	ag = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d+f+ag))))
	f = f + ag
	ae = aS
	goto x
b:
	return 0
t:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ab = Fn8914(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if ab != 0 {
		c = ab
		goto a
	}
	goto u
c:
	aE = 0
	Q = Fn11816(m, l0, aE)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	if Q == 0 {
		c = aE
		goto a
	}
	A = Fn28022(m, Q)
	a = m.M
	B = Fn9490(m, A&-8+24)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	aF = B + 16
	if A != 0 {
		goto A
	}
B:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(A+aF))) = uint8(bt)
	Fn9443(m, Q)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	c = B
	goto a
v:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aP == 47 {
		goto c
	}
	goto k
C:
	J = 0
	bc = *(*int32)(unsafe.Add(a, _consts[46]))
	if base.B2i32(bc != J) == 0 {
		c = J
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[47]))
	if aq != 0 {
		g = aq
		goto i
	}
	S = 0
	ar = *(*int32)(unsafe.Add(a, _consts[46]))
	if ar == S {
		g = S
		goto i
	}
	T = ar
D:
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if U != 0 {
		goto E
	}
F:
	as = *(*int32)(unsafe.Add(a, uint32(T)+32))
	if as != 0 {
		T = as
		goto D
	}
	g = S
i:
	if g == 0 {
		c = J
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if k == 0 {
		c = J
		goto a
	}
	at = 1
	au = k - at
	K = 0
	V = g + 15
	av = -2 - l1
	aw = b + 160 | at
G:
	W = 1
	ax = av + W
	ay = K + W
	az = aw - W
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(V+k))))
	if bf == 47 {
		goto H
	}
	if K != au {
		K = ay
		V = V - 1
		av = ax
		aw = az
		goto G
	}
H:
	X = 0
	if 4093 < uint32(l1) {
		c = X
		goto a
	}
	if K == au {
		c = X
		goto a
	}
	if 4095 < uint32(k-ax) {
		c = X
		goto a
	}
	aA = k - ay + 1
	if aA != 0 {
		goto I
	}
J:
	if e != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 160
	L = 0
M:
	Y = b + 160 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(uint32(N-48) < 10)|base.B2i32(uint32(N|32-97) < 26) == 0 {
		goto N
	}
O:
	L = L + 1
	goto M
d:
	goto C
P:
	l = d + f
	n = 1
	if G != 58 {
		h = n
		i = l
		goto e
	}
	if f < 2 {
		h = n
		i = l
		goto e
	}
	o = d + f
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if aT != 47 {
		h = n
		i = l
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if aU != 47 {
		h = n
		i = l
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	if aV != 46 {
		goto l
	}
	if f != 2 {
		goto l
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o-2))))
	if aW == 46 {
		h = n
		i = l
		goto e
	}
l:
	h = 0
	i = o + 3
e:
	ah = 58
	ai = Fn28014(m, i, ah)
	a = m.M
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aX == ah {
		goto Q
	}
	p = 0
R:
	if p != 0 {
		goto S
	}
	r = Fn28022(m, d)
	a = m.M
	if uint32(F) < uint32(l1) {
		goto d
	}
	if 4096 < uint32(r) {
		goto d
	}
	if 4094 < uint32(r+e) {
		goto d
	}
	if r != 0 {
		goto T
	}
U:
	ak = b + 160 + r
	aZ = 47
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(aZ)
	if e != 0 {
		goto V
	}
W:
	s = 0
X:
	al = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = al
	if h != 0 {
		goto Y
	}
	H = Fn9264(m, b+160, b+156, 128)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if H == 0 {
		j = s
		goto f
	}
	if H != 25493460 {
		goto Z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	am = a1
aa:
	I = Fn11816(m, am, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if I == 0 {
		j = s
		goto f
	}
	t = Fn28022(m, I)
	a = m.M
	u = Fn9490(m, t&-8+24)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	an = u + 16
	if t != 0 {
		goto ab
	}
ac:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(t+an))) = uint8(a4)
	Fn9443(m, I)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	c = u
	goto a
m:
	goto P
y:
	af = G - 43
	if 3 < uint32(af) {
		goto m
	}
	if af == 1 {
		goto m
	}
	goto z
f:
	if j != 0 {
		d = j
		goto w
	}
	goto d
Q:
	p = ai
	goto R
S:
	if uint32(F) < uint32(l1) {
		goto n
	}
	q = p - d
	if 4096 < q {
		goto n
	}
	if 4294963199 < uint32(q+(l1-F)) {
		goto ad
	}
n:
	j = p + 1
	goto f
ad:
	if q != 0 {
		goto ae
	}
af:
	aj = b + 160 + q
	aY = 47
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(aY)
	if e != 0 {
		goto ag
	}
ah:
	s = p + 1
	goto X
ae:
	base.MemoryCopy(m, b+160, d, q)
	goto af
ag:
	base.MemoryCopy(m, aj+1, l0, e)
	goto ah
T:
	base.MemoryCopy(m, b+160, d, r)
	goto U
V:
	base.MemoryCopy(m, ak+1, l0, e)
	goto W
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	ao = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if ao == 0 {
		j = s
		goto f
	}
	a7 = m.T0[ao].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, H, b+160, 2, b+8, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if a7 == 0 {
		goto ai
	}
	bb = *(*int32)(unsafe.Add(a, _consts[39]))
	if bb == 0 {
		j = s
		goto f
	}
	c = 0
	goto a
Y:
	am = al
	goto aa
ab:
	base.MemoryCopy(m, an, I, t)
	goto ac
ai:
	v = Fn28022(m, b+160)
	a = m.M
	w = Fn9490(m, v&-8+24)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	ap = w + 16
	if v != 0 {
		goto aj
	}
ak:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+v))) = uint8(ba)
	c = w
	goto a
aj:
	base.MemoryCopy(m, ap, b+160, v)
	goto ak
al:
	be = *(*int32)(unsafe.Add(a, uint32(U)+104))
	g = be
	goto i
E:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bd != 1 {
		goto al
	}
	goto F
I:
	base.MemoryCopy(m, b+160, g+16, aA)
	goto J
K:
	base.MemoryCopy(m, az+k, l0, e)
	goto L
am:
	O = b + 160
	if N != 58 {
		x = O
		goto h
	}
	if L < 2 {
		x = O
		goto h
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(Y+1))))
	if bg != 47 {
		x = O
		goto h
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(Y+2))))
	if bh != 47 {
		x = O
		goto h
	}
	Z = 0
	P = Fn9264(m, b+160, b+156, 128)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if P == 0 {
		c = Z
		goto a
	}
	if P != 25493460 {
		goto an
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	x = bj
h:
	bk = Fn8914(m, x)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	c = bk
	goto a
o:
	goto am
N:
	aB = N - 43
	if 3 < uint32(aB) {
		goto o
	}
	if aB == 1 {
		goto o
	}
	goto O
an:
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	aC = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if aC == 0 {
		c = Z
		goto a
	}
	bn = m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, P, b+160, 2, b+8, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	if bn != 0 {
		c = Z
		goto a
	}
	y = Fn28022(m, b+160)
	a = m.M
	z = Fn9490(m, y&-8+24)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	aD = z + 16
	if y != 0 {
		goto ao
	}
ap:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(aD+y))) = uint8(bq)
	c = z
	goto a
ao:
	base.MemoryCopy(m, aD, b+160, y)
	goto ap
A:
	base.MemoryCopy(m, aF, Q, A)
	goto B
}
func Fn10488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a2, j, b, c, a3, C, a4, D, a5, a6, P, E, a7, a8, q, a9 int32
	var Q, r, ba, R, bb, bc, bd, S, be, bf, T, bg, bh, bi, U, V int32
	var W, k, bj, s, t, i, bk, bl, X, bm, bn, Y, F, Z, bo, aa int32
	var ab, ac, ad, f, ae, af, u, ag, ah, ai, aj, G, ak, al, am, an int32
	var H, ao, ap, aq, l, ar, as, at, bp, au, I, av, aw, J, bq, br int32
	var ax, v, bs, K, bt, w, bu, bv, ay, bw, az, bx, aA, by, bz, L int32
	var bA, x, bB, bC, aB, bD, aC, bE, aD, bF, bG, bH, y, aE, bI, bJ int32
	var bK, bL, bM, n, N, bN, z, bO, bP, aF, bQ, aG, bR, aH, bS, bT int32
	var aI, bU, aJ, bV, bW, bX, aK, bY, bZ, b0, aL, b1, b2, A, aM, o int32
	var aN, b3, aO, b4, aP, b5, b6, aQ, b7, b8, b9, ca, cb, g, cc, aR int32
	var cd, aS, ce, aT, cf, aU, aV, cg, d, h, ch, p, ci, aW, cj, ck int32
	var cl, cm, cn, e, aX, co, aY, aZ, cp, cq, a0, cr, cs, ct, cu, cv int32
	var O, cw, a1, B int32
	var cx, cy, cz, cA int64
	_, _, _, _ = bZ, cn, cp, cs
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a3
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 != 0 {
		goto q
	}
	D = 536870912
r:
	if C&(D|2048) == 0 {
		goto k
	}
	if C&2048 != 0 {
		goto s
	}
	P = C
t:
	E = *(*int32)(unsafe.Add(a, _consts[39]))
	if P&D == 0 {
		q = E
		goto l
	}
	if E != 0 {
		q = E
		goto l
	}
	Fn10084(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[39]))
	q = a8
l:
	if q == 0 {
		goto k
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if a9&64 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = Q - 48
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	R = ba - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	if R == 0 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q-44)))
	if bc&-1008 != 0 {
		goto c
	}
	Fn11215(m, r)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
c:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S&6 != 0 {
		goto v
	}
	T = S
w:
	if T&255 != 0 {
		A = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	A = j
m:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aM != 0 {
		goto x
	}
y:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if b7&8 != 0 {
		goto z
	}
A:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ca != 0 {
		d = l0
		h = l1
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if cb == 0 {
		d = l0
		h = l1
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = cc - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR == 0 {
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aS == 26 {
		goto C
	}
	aU = g
	aV = aS
D:
	if aV&-1008 != 0 {
		d = l0
		h = l1
		goto b
	}
	Fn11215(m, aU)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	d = l0
	h = l1
b:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if ch&32 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = ci - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW == 0 {
		goto E
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ck&-1008 != 0 {
		goto d
	}
	Fn11215(m, p)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
d:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if cm&4 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = b
e:
	cv = *(*int32)(unsafe.Add(a, _consts[39]))
	if cv != 0 {
		goto G
	}
	B = h + 28
f:
	m.G0 = j + 16
	return B
k:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bg == 2 {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bL != 0 {
		goto I
	}
	n = j
J:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(N)+6)))
	if bN&260 != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(N)+36))
	if z == 0 {
		goto g
	}
	if z&1 != 0 {
		goto K
	}
	aF = z
L:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bQ == 1 {
		goto M
	}
	aG = 25643192
N:
	bR = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = aF + bR<<2
	bS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bS == 3 {
		goto g
	}
	Fn11611(m, b, aH)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
g:
	aI = *(*int32)(unsafe.Add(a, _consts[49]))
	if aI != 0 {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aJ = bU
P:
	m.T0[aJ].(func(*base.Module, int32, int32))(m, b, n)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[50]))
	if bW == b {
		goto Q
	}
R:
	bZ = 25493620
	b0 = *(*int32)(unsafe.Add(a, _consts[51]))
	aL = b0 - 1
	*(*int32)(unsafe.Add(a, _consts[51])) = aL
	if aL == 0 {
		goto S
	}
T:
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if b1 == 1 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, _consts[46])) = l0
	A = n
	goto m
q:
	D = 0
	goto r
s:
	Fn10082(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
		P = a6
		goto t
	}
a:
	return 0
u:
	Fn11600(m, r)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto c
v:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+be)+8)) = 0
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	T = bf
	goto w
H:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bh != 0 {
		goto W
	}
	U = 0
X:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(bj) < uint32(k) {
		goto Y
	}
	if W&256 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V + k*28
h:
	au = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(k) < uint32(au) {
		goto Z
	}
aa:
	J = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if J&1 != 0 {
		goto ab
	}
	ax = J
ac:
	*(*int32)(unsafe.Add(a, _consts[46])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ax
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	if v == 7408 {
		goto ad
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(L)+6)))
	if bA&260 != 0 {
		y = v
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(L)+36))
	if x == 0 {
		y = v
		goto i
	}
	if x&1 != 0 {
		goto ae
	}
	aB = x
af:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bD == 1 {
		goto ag
	}
	aC = 25643192
ah:
	bE = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aB + bE<<2
	bF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bF == 3 {
		y = v
		goto i
	}
	Fn11611(m, b, aD)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, _consts[53]))
	y = bH
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(aE)))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bJ | 131072
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = aE
	h = bI
	goto b
W:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = l0 + bi
	goto X
Y:
	if W&262144 != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if bk&1 == 0 {
		goto ai
	}
aj:
	X = s << 4
	bm = *(*int32)(unsafe.Add(a, uint32(t)+44))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+60))
	Y = bm + bn
	if i == Y {
		goto ak
	}
	ab = b + X
	ac = (Y - i) << 4
	if i+1 == s {
		goto al
	}
	ad = s - i
	f = ab
	ae = 0
	af = ad & -2
am:
	u = f + ac
	ag = 40
	ah = f + ag
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(u+ag))) = ai
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj
	G = 32
	cx = *(*int64)(unsafe.Add(a, uint32(f+G)))
	*(*int64)(unsafe.Add(a, uint32(u+G))) = cx
	ak = 24
	al = f + ak
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(u+ak))) = am
	an = 16
	cy = *(*int64)(unsafe.Add(a, uint32(f+an)))
	*(*int64)(unsafe.Add(a, uint32(u+an))) = cy
	*(*int32)(unsafe.Add(a, uint32(al))) = aj
	H = am | (ae | ai)
	ao = f - G
	ap = af - 2
	if ap != 0 {
		f = ao
		ae = H
		af = ap
		goto am
	}
	if ad&1 == 0 {
		at = H
		goto an
	}
	aq = H
	l = ao + 32
ao:
	ar = ac + l
	as = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = as
	cz = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = cz
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	at = aq | as
an:
	if at&65280 == 0 {
		goto n
	}
ap:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp | 524288
n:
	goto h
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl + i*28
	goto aj
ak:
	F = b + X + 41
	Z = i - s
aq:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bo != 0 {
		goto ap
	}
	aa = Z + 1
	if aa != 0 {
		F = F - 16
		Z = aa
		goto aq
	}
	goto n
al:
	aq = 0
	l = ab + 32
	goto ao
Z:
	I = k<<4 + b + 56
	av = k - au
ar:
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	aw = av + 1
	if aw != 0 {
		I = I + 16
		av = aw
		goto ar
	}
	goto aa
ab:
	bq = *(*int32)(unsafe.Add(a, _consts[54]))
	br = *(*int32)(unsafe.Add(a, uint32(bq+J)))
	ax = br
	goto ac
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(K)+6)))
	if bt&260 != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(K)+36))
	if w == 0 {
		goto j
	}
	if w&1 != 0 {
		goto as
	}
	ay = w
at:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bw == 1 {
		goto au
	}
	az = 25643192
av:
	bx = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = ay + bx<<2
	by = *(*int32)(unsafe.Add(a, uint32(aA)))
	if by == 3 {
		goto j
	}
	Fn11611(m, b, aA)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
j:
	B = bs | 1
	goto f
as:
	bu = *(*int32)(unsafe.Add(a, _consts[54]))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+w)))
	ay = bv
	goto at
au:
	az = 25643196
	goto av
ae:
	bB = *(*int32)(unsafe.Add(a, _consts[54]))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+x)))
	aB = bC
	goto af
ag:
	aC = 25643196
	goto ah
I:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + bM
	goto J
K:
	bO = *(*int32)(unsafe.Add(a, _consts[54]))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+z)))
	aF = bP
	goto L
M:
	aG = 25643196
	goto N
O:
	aJ = aI
	goto P
Q:
	bX = *(*int32)(unsafe.Add(a, _consts[39]))
	if bX != 0 {
		goto aw
	}
	aK = n
ax:
	Fn11613(m, b, aK)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto R
aw:
	aK = 0
	goto ax
S:
	*(*int32)(unsafe.Add(a, _consts[51])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto T
U:
	Fn10114(m, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto V
x:
	o = b + 48
	aN = aM
ay:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if b3 == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
o:
	aQ = aN - 1
	if aQ != 0 {
		o = o + 16
		aN = aQ
		goto ay
	}
	goto y
z:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10122(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto A
B:
	Fn11804(m, g)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	d = l0
	h = l1
	goto b
C:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if ce&2 == 0 {
		d = l0
		h = l1
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = aT
	aV = cf
	goto D
E:
	Fn11600(m, p)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto d
F:
	cn = 25638368
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[55])) = aX
	cA = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, _consts[48])) = cA
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aY = co - e
	if aY == 16384 {
		goto az
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[56]))
	if 31 < uint32(a0) {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, _consts[57]))
	if aY == cr {
		cs = 25639492
		ct = *(*int32)(unsafe.Add(a, _consts[58]))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = ct
		*(*int32)(unsafe.Add(a, _consts[56])) = a0 + 1
		*(*int32)(unsafe.Add(a, _consts[58])) = e
		goto e
	}
p:
	Fn9443(m, e)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto e
az:
	aZ = *(*int32)(unsafe.Add(a, _consts[59]))
	if 31 < uint32(aZ) {
		goto p
	}
	cp = 25639500
	cq = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cq
	*(*int32)(unsafe.Add(a, _consts[59])) = aZ + 1
	*(*int32)(unsafe.Add(a, _consts[60])) = e
	goto e
G:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(O)+24)))
	if cw == 149 {
		B = O
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = O
	a1 = 25638744
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	B = a1
	goto f
}
func Fn12562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, bu, b, s, bv, bw, t, i, B, ad, ae, bx, by, af, bz, bA int32
	var ag, e, ah, bB, ai, bC, bD, bE, aj, bF, bG, ak, bH, bI, al, u int32
	var j, C, am, an, bJ, bK, c, D, ao, ap, aq, v, E, bL, F, ar int32
	var as, at, au, av, aw, n, G, bM, H, ax, ay, az, k, bN, aA, aB int32
	var w, I, bO, J, aC, aD, aE, aF, aG, aH, o, K, bP, L, aI, aJ int32
	var aK, aL, bQ, bR, aM, aN, bS, bT, bU, bV, bW, N, aO, bX, bY, f int32
	var aP, bZ, b0, aQ, b1, aR, O, b2, b3, b4, b5, aS, b6, p, b7, aT int32
	var b8, aU, b9, aV, ca, aW, cb, aX, x, l, P, aY, aZ, cc, cd, d int32
	var Q, a0, a1, a2, y, R, ce, S, a3, a4, a5, a6, a7, a8, q, T int32
	var cf, U, a9, ba, bb, z, cg, bc, bd, A, V, ch, W, be, bf, bg int32
	var bh, bi, bj, r, X, ci, Y, bk, bl, bm, bn, cj, ck, bo, cl, cm int32
	var cn, co, cp, Z, bp, cq, cr, aa, bq, cs, ct, br, cu, bs, ab, cv int32
	var cw, cx, cy, bt, cz, g, cA, h int32
	ac = 0
	bu = m.G0
	b = bu - 16
	m.G0 = b
	s = -1
	if l1 == ac {
		h = s
		goto d
	}
	Fn12565(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 25 < uint32((bw&223-65)&255) {
		goto h
	}
	t = ac
R:
	i = l1 + t
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if uint32((B-48)&255) < 10 {
		goto D
	}
	if uint32((B&223-65)&255) < 26 {
		goto D
	}
	ad = B - 43
	if 3 < uint32(ad) {
		goto E
	}
	if ad == 1 {
		goto E
	}
D:
	t = t + 1
	goto R
d:
	m.G0 = b + 16
	return h
a:
	return 0
h:
	Fn12565(m, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aT == 47 {
		goto S
	}
	aX = 0
	if l0 == aX {
		goto T
	}
	x = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((l-48)&255) < 10 {
		d = x
		goto b
	}
	if uint32((l&223-65)&255) < 26 {
		d = x
		goto b
	}
	if uint32(l-45) < 2 {
		d = x
		goto b
	}
	if l == 95 {
		d = x
		goto b
	}
	if l == 126 {
		d = x
		goto b
	}
	P = base.I32_extend8_s(l)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aY&1 != 0 {
		goto U
	}
	if aY&4 == 0 {
		goto V
	}
	if P < 33 {
		d = 1
		goto b
	}
	if P == 33 {
		d = 0
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[62]))))
	d = cd
b:
	if d&255 != 0 {
		goto i
	}
	Q = aT - 33
	if 31 < uint32(Q) {
		goto B
	}
	if int32(1)<<(uint(Q)%32)&-1778380823 != 0 {
		goto i
	}
	if Q != 4 {
		goto B
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((a0-48)&255) < 10 {
		goto F
	}
	switch a0&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto F
	default:
	}
B:
	if l0 == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bp != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
j:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bq == 63 {
		goto Y
	}
	bs = aa
	ab = bq
Z:
	if ab&255 == 35 {
		goto aa
	}
	bt = ab
ab:
	if bt&255 == 0 {
		goto ac
	}
	Fn12565(m, l0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
ad:
	g = 1
e:
	Fn12565(m, l0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	h = g
	goto d
ae:
	if l0 != 0 {
		goto af
	}
	ag = B
ag:
	if ag&255 != 58 {
		goto h
	}
	e = i + 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ah == 47 {
		goto ah
	}
	al = 0
	if l0 == al {
		goto ai
	}
	u = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32((j-48)&255) < 10 {
		c = u
		goto c
	}
	if uint32((j&223-65)&255) < 26 {
		c = u
		goto c
	}
	if uint32(j-45) < 2 {
		c = u
		goto c
	}
	if j == 95 {
		c = u
		goto c
	}
	if j == 126 {
		c = u
		goto c
	}
	C = base.I32_extend8_s(j)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if am&1 != 0 {
		goto aj
	}
	if am&4 == 0 {
		goto ak
	}
	if C < 33 {
		c = 1
		goto c
	}
	if C == 33 {
		c = 0
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[62]))))
	c = bK
c:
	if c&255 != 0 {
		goto k
	}
	D = ah - 33
	if 31 < uint32(D) {
		goto C
	}
	if int32(1)<<(uint(D)%32)&-1778380823 != 0 {
		goto k
	}
	if D != 4 {
		goto C
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if uint32((ao-48)&255) < 10 {
		goto G
	}
	switch ao&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto G
	default:
	}
C:
	if l0 != 0 {
		goto al
	}
am:
	f = e
g:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aP == 63 {
		goto an
	}
	aR = f
	O = aP
ao:
	if O&255 == 35 {
		goto ap
	}
	aS = O
aq:
	if aS&255 != 0 {
		goto ar
	}
	h = 0
	goto d
E:
	goto ae
af:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae != 0 {
		goto as
	}
at:
	af = Fn12688(m, l1, t+1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	if af == 0 {
		h = s
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	ag = bA
	goto ag
as:
	bx = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[bx].(func(*base.Module, int32))(m, ae)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto at
f:
	if p < 0 {
		h = s
		goto d
	}
	goto h
ah:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if bB == 47 {
		goto au
	}
	ak = Fn12568(m, l0, b+8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if ak != 0 {
		p = ak
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = bI
	goto g
au:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 4
	ai = Fn12566(m, l0, b+8)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if ai != 0 {
		p = ai
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bD != 0 {
		goto H
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bE != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
H:
	aj = Fn12567(m, l0, b+8)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aj != 0 {
		p = aj
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = bG
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	aq = b + 12
	v = *(*int32)(unsafe.Add(a, uint32(aq)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bL = Fn12569(m, l0, v)
	a = m.M
	if bL != 0 {
		goto l
	}
	F = E - 33
	if 31 < uint32(F) {
		goto m
	}
	if int32(1)<<(uint(F)%32)&-1778380823 != 0 {
		goto l
	}
	if F != 4 {
		goto m
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if uint32((ar-48)&255) < 10 {
		goto I
	}
	switch ar&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto I
	default:
	}
m:
	az = 1
av:
	if az != 0 {
		goto aw
	}
ax:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bN == 47 {
		goto ay
	}
	if l0 == 0 {
		f = k
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aL != 0 {
		goto az
	}
aA:
	if k != e {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	f = k
	goto g
ai:
	c = al
	goto c
aj:
	an = (C - 91) & 255
	if 35 <= uint32(an) {
		c = 0
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[64]))))
	c = bJ
	goto c
ak:
	c = 0
	goto c
G:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if uint32((ap-48)&255) < 10 {
		goto k
	}
	switch ap&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto k
	default:
		goto C
	}
l:
	at = 0
	if E == at {
		goto m
	}
	au = v
	av = E
aC:
	if av == 37 {
		goto aD
	}
	aw = 1
aE:
	n = au + aw
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bM = Fn12569(m, l0, n)
	a = m.M
	if bM != 0 {
		goto n
	}
	H = G - 33
	if 31 < uint32(H) {
		goto o
	}
	if int32(1)<<(uint(H)%32)&-1778380823 != 0 {
		goto n
	}
	if H != 4 {
		goto o
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if uint32((ax-48)&255) < 10 {
		goto J
	}
	switch ax&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto J
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(aq))) = n
	az = 0
	goto av
I:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if uint32((as-48)&255) < 10 {
		goto l
	}
	switch as&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto l
	default:
		goto m
	}
aD:
	aw = 3
	goto aE
n:
	if at != G {
		au = n
		av = G
		goto aC
	}
	goto o
J:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if uint32((ay-48)&255) < 10 {
		goto n
	}
	switch ay&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto n
	default:
		goto o
	}
aw:
	p = 1
	goto f
ay:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + aA
	aB = b + 12
	w = *(*int32)(unsafe.Add(a, uint32(aB)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bO = Fn12569(m, l0, w)
	a = m.M
	if bO != 0 {
		goto p
	}
	J = I - 33
	if 31 < uint32(J) {
		goto q
	}
	if int32(1)<<(uint(J)%32)&-1778380823 != 0 {
		goto p
	}
	if J != 4 {
		goto q
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if uint32((aC-48)&255) < 10 {
		goto K
	}
	switch aC&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto K
	default:
	}
q:
	aK = 0
aF:
	if aK == 0 {
		goto ax
	}
	p = aA
	goto f
p:
	aE = 0
	if I == aE {
		goto q
	}
	aF = w
	aG = I
aG:
	if aG == 37 {
		goto aH
	}
	aH = 1
aI:
	o = aF + aH
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	bP = Fn12569(m, l0, o)
	a = m.M
	if bP != 0 {
		goto r
	}
	L = K - 33
	if 31 < uint32(L) {
		goto s
	}
	if int32(1)<<(uint(L)%32)&-1778380823 != 0 {
		goto r
	}
	if L != 4 {
		goto s
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if uint32((aI-48)&255) < 10 {
		goto L
	}
	switch aI&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto L
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(aB))) = o
	aK = 0
	goto aF
K:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if uint32((aD-48)&255) < 10 {
		goto p
	}
	switch aD&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto p
	default:
		goto q
	}
aH:
	aH = 3
	goto aI
r:
	if aE != K {
		aF = o
		aG = K
		goto aG
	}
	goto s
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if uint32((aJ-48)&255) < 10 {
		goto r
	}
	switch aJ&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto r
	default:
		goto s
	}
az:
	bQ = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[bQ].(func(*base.Module, int32))(m, aL)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto aA
aB:
	aM = 2
	aN = k - l1 - t - aM
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if bS&aM != 0 {
		goto aJ
	}
	bV = Fn12571(m, e, aN)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	N = bV
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N
	if N != 0 {
		f = k
		goto g
	}
	p = -1
	goto f
aJ:
	bT = Fn12688(m, e, aN)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	N = bT
	goto aK
al:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aO != 0 {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto am
aL:
	bX = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[bX].(func(*base.Module, int32))(m, aO)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto aM
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 1
	bZ = Fn12572(m, l0, b+4)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		h = s
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aR = aQ
	O = b1
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR + 1
	b2 = Fn12573(m, l0, b+4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 0 {
		h = s
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	aS = b5
	goto aq
ar:
	Fn12565(m, l0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto h
S:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if b8 == 47 {
		goto aN
	}
	aW = Fn12568(m, l0, b+8)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if aW == 0 {
		goto j
	}
	g = aW
	goto e
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + 2
	aU = Fn12566(m, l0, b+8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if aU != 0 {
		g = aU
		goto e
	}
	aV = Fn12567(m, l0, b+8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if aV == 0 {
		goto j
	}
	g = aV
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	a2 = b + 12
	y = *(*int32)(unsafe.Add(a, uint32(a2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ce = Fn12569(m, l0, y)
	a = m.M
	if ce != 0 {
		goto t
	}
	S = R - 33
	if 31 < uint32(S) {
		goto u
	}
	if int32(1)<<(uint(S)%32)&-1778380823 != 0 {
		goto t
	}
	if S != 4 {
		goto u
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if uint32((a3-48)&255) < 10 {
		goto M
	}
	switch a3&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto M
	default:
	}
u:
	bb = 1
aO:
	if bb != 0 {
		goto ad
	}
aP:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cg == 47 {
		goto aQ
	}
	if l0 == 0 {
		goto N
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bn != 0 {
		goto aR
	}
aS:
	if l1 != z {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	goto j
T:
	d = aX
	goto b
U:
	aZ = (P - 91) & 255
	if 35 <= uint32(aZ) {
		d = 0
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[64]))))
	d = cc
	goto b
V:
	d = 0
	goto b
F:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((a1-48)&255) < 10 {
		goto i
	}
	switch a1&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto i
	default:
		goto B
	}
t:
	a5 = 58
	if R == a5 {
		goto u
	}
	a6 = y
	a7 = R
aU:
	if a7 == 37 {
		goto aV
	}
	a8 = 1
aW:
	q = a6 + a8
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	cf = Fn12569(m, l0, q)
	a = m.M
	if cf != 0 {
		goto v
	}
	U = T - 33
	if 31 < uint32(U) {
		goto w
	}
	if int32(1)<<(uint(U)%32)&-1778380823 != 0 {
		goto v
	}
	if U != 4 {
		goto w
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if uint32((a9-48)&255) < 10 {
		goto O
	}
	switch a9&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto O
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(a2))) = q
	bb = 0
	goto aO
M:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if uint32((a4-48)&255) < 10 {
		goto t
	}
	switch a4&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto t
	default:
		goto u
	}
aV:
	a8 = 3
	goto aW
v:
	if a5 != T {
		a6 = q
		a7 = T
		goto aU
	}
	goto w
O:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if uint32((ba-48)&255) < 10 {
		goto v
	}
	switch ba&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto v
	default:
		goto w
	}
aQ:
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + bc
	bd = b + 12
	A = *(*int32)(unsafe.Add(a, uint32(bd)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ch = Fn12569(m, l0, A)
	a = m.M
	if ch != 0 {
		goto x
	}
	W = V - 33
	if 31 < uint32(W) {
		goto y
	}
	if int32(1)<<(uint(W)%32)&-1778380823 != 0 {
		goto x
	}
	if W != 4 {
		goto y
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if uint32((be-48)&255) < 10 {
		goto P
	}
	switch be&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto P
	default:
	}
y:
	bm = 0
aX:
	if bm == 0 {
		goto aP
	}
	g = bc
	goto e
x:
	bg = 0
	if V == bg {
		goto y
	}
	bh = A
	bi = V
aY:
	if bi == 37 {
		goto aZ
	}
	bj = 1
a0:
	r = bh + bj
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ci = Fn12569(m, l0, r)
	a = m.M
	if ci != 0 {
		goto z
	}
	Y = X - 33
	if 31 < uint32(Y) {
		goto A
	}
	if int32(1)<<(uint(Y)%32)&-1778380823 != 0 {
		goto z
	}
	if Y != 4 {
		goto A
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if uint32((bk-48)&255) < 10 {
		goto Q
	}
	switch bk&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto Q
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(bd))) = r
	bm = 0
	goto aX
P:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if uint32((bf-48)&255) < 10 {
		goto x
	}
	switch bf&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto x
	default:
		goto y
	}
aZ:
	bj = 3
	goto a0
z:
	if bg != X {
		bh = r
		bi = X
		goto aY
	}
	goto A
Q:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if uint32((bl-48)&255) < 10 {
		goto z
	}
	switch bl&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto z
	default:
		goto A
	}
aR:
	cj = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[cj].(func(*base.Module, int32))(m, bn)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto aS
aT:
	bo = z - l1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if cl&2 != 0 {
		goto a1
	}
	co = Fn12571(m, l1, bo)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Z = co
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z
	if Z != 0 {
		goto N
	}
	g = -1
	goto e
a1:
	cm = Fn12688(m, l1, bo)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Z = cm
	goto a2
W:
	cq = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[cq].(func(*base.Module, int32))(m, bp)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa + 1
	cs = Fn12572(m, l0, b+8)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		br = *(*int32)(unsafe.Add(a, uint32(b)+8))
		cu = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
		bs = br
		ab = cu
		goto Z
	}
	g = -1
	goto e
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs + 1
	cv = Fn12573(m, l0, b+8)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		cx = *(*int32)(unsafe.Add(a, uint32(b)+8))
		cy = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
		bt = cy
		goto ab
	}
	g = -1
	goto e
ac:
	h = 0
	goto d
}
func Fn12889(m *base.Module, l0 int32) {
	a := m.M
	var e, F, j, b, G, H, I, J, K, L, N, O, u, P, v, w int32
	var x, h, Q, R, n, S, o, r, k, s, y, z, A, T, l, U int32
	var B, C, D, i, V, W, p, X, d, c, t, Y, f, Z, q, aa int32
	var ab, ac, ad, ae, E, af, ag, ah, ai int32
	var g int64
	e = 0
	F = m.G0
	j = F - 32
	m.G0 = j
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch G - 67 {
	case 0:
		goto g
	default:
	case 6:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	case 11:
		goto k
	case 13:
		goto l
	case 16:
		goto m
	case 23:
		goto n
	}
	B = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = 8390717
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	i = 0
	V = Fn12280(m, i, i, i, i, i, 14, B, 3, i, D, C, i, b-C, 9314194, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if 0 <= V {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	p = 0
	Fn12269(m, p, p, p, 14, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
c:
	m.G0 = j + 32
	return
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ad != 3 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = 0
	af = Fn12888(m, l0, t, ae, d, E, E, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[ah].(func(*base.Module, int32))(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 101
	c = e
	goto a
h:
	u = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if P != 115 {
		goto q
	}
	o = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if uint32((r&223-65)&255) < 26 {
		goto d
	}
	if r == 45 {
		goto d
	}
	if 9 < uint32((r-48)&255) {
		y = o
		goto e
	}
d:
	k = b + 3
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32((s&223-65)&255) < 26 {
		goto f
	}
	if s == 45 {
		goto f
	}
	if 9 < uint32((s-48)&255) {
		y = k
		goto e
	}
f:
	k = k + 1
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch O - 99 {
	case 0:
		goto s
	default:
		d = 131
		c = e
		goto a
	case 3:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch N - 99 {
	case 0:
		goto w
	default:
		d = 126
		c = e
		goto a
	case 8:
		goto x
	case 10:
		goto y
	case 12:
		goto z
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch L - 108 {
	case 0:
		goto A
	default:
		d = 122
		c = e
		goto a
	case 4:
		goto B
	case 7:
		goto C
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch K - 99 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	default:
		d = 114
		c = e
		goto a
	case 6:
		goto H
	case 12:
		goto I
	case 16:
		goto J
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch J - 100 {
	case 0:
		goto K
	default:
		d = 110
		c = e
		goto a
	case 8:
		goto L
	case 11:
		goto M
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch I - 99 {
	case 0:
		goto N
	default:
		d = 106
		c = e
		goto a
	case 2:
		goto O
	case 11:
		goto P
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch H - 108 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
		d = 100
		c = e
		goto a
	case 3:
	case 8:
		goto S
	case 9:
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 105
	c = e
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 104
	c = e
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 103
	c = e
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 102
	c = e
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 109
	c = e
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 108
	c = e
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 107
	c = e
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 113
	c = e
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 112
	c = e
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 111
	c = e
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 121
	c = e
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 120
	c = e
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 119
	c = e
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 118
	c = e
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 117
	c = e
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 116
	c = e
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 115
	c = e
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 125
	c = e
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 124
	c = e
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 123
	c = e
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 130
	c = e
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 129
	c = e
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 128
	c = e
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 127
	c = e
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 135
	c = e
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 134
	c = e
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 133
	c = e
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 2
	d = 132
	c = e
	goto a
q:
	v = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 8908172
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	h = 0
	Q = Fn12280(m, h, h, h, h, h, 14, v, 3, h, x, w, h, u-w, 9314194, j+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if 0 <= Q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	n = 0
	Fn12269(m, n, n, n, 14, n)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto c
	}
b:
	return
e:
	z = 136
	A = Fn12688(m, o, y-o)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if A != 0 {
		d = z
		c = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	l = 0
	Fn12269(m, l, l, l, 14, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	d = z
	c = l
	goto a
o:
	Y = *(*int32)(unsafe.Add(a, _consts[65]))
	f = m.T0[Y].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if f != 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(f))) = g
		*(*int64)(unsafe.Add(a, uint32(f)+56)) = g
		*(*int64)(unsafe.Add(a, uint32(f)+48)) = g
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = g
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = g
		*(*int64)(unsafe.Add(a, uint32(f)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(f)+16)) = g
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = 2
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
		*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	q = 0
	Fn12269(m, q, q, q, 14, q)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	ab = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[ab].(func(*base.Module, int32))(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn13772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, aE, d, aF, o, U, aG, aH, V, aI, aJ, aK, aL, aM, W, aN int32
	var aO, aP, y, aQ, aR, z, aS, aT, aU, A, aV, X, aW, aX, aY, aZ int32
	var a0, Y, a1, a2, a3, a4, a5, a6, Z, a7, a8, k, a9, ba, bb, aa int32
	var bc, ab, ac, bd, p, ad, ae, af, be, ag, ah, ai, r, bf, bg, aj int32
	var bh, ak, l, B, bi, bj, C, bk, D, bl, bm, E, F, bn, bo, G int32
	var bp, al, e, n, g, bq, br, bs, H, bt, h, bu, bv, am, bw, I int32
	var an, q, f, J, ao, ap, s, K, i, aq, L, t, N, O, P, ar int32
	var as, at, u, v, Q, R, j, S, au, av, aw, ax, ay, az, aA, aB int32
	var w, T, bx, by, bz, bA, bB, aC, bC, x, bD, aD, b int32
	c = l1
	aE = m.G0
	d = aE - 528
	m.G0 = d
	if l0 != 0 {
		goto r
	}
s:
	b = -1
b:
	m.G0 = d + 528
	return b
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2748))
	if uint32(o) <= uint32(l3) {
		goto u
	}
v:
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15027(m, 8989911, 301, 8539767)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	V = 0
	Fn13998(m, l0, 80, 271, V, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b = -1
	goto b
r:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF == 0 {
		goto t
	}
	goto s
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aJ == 4 {
		goto x
	}
	W = U
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+2748)) = 0
	if W != 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if aN == -1 {
		goto z
	}
A:
	Fn13995(m, l0, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
e:
	y = 0
	if l0 == y {
		z = y
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aQ != 0 {
		z = y
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	z = aR
f:
	if z == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aS != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aT == 6 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = m.T0[aU].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if A < 0 {
		b = A
		goto b
	}
	if A != 0 {
		goto c
	}
	b = -1
	goto b
u:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+2760))
	if uint32(U+o) <= uint32(l3) {
		goto w
	}
	goto v
a:
	return 0
x:
	aK = Fn13773(m, l0, l3, 0, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(l0)+2760))
		W = aM
		goto y
	}
	b = -1
	goto b
z:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+2136))
	if aO <= 0 {
		goto e
	}
	goto A
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+2760))
	if X != 0 {
		goto B
	}
	k = o
C:
	if k == 0 {
		goto D
	}
E:
	if l3 == k {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if a9 <= 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+80))
	aa = m.T0[bb].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if 0 < aa {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2748)) = k
	b = aa
	goto b
B:
	if uint32(l3) < uint32(X) {
		goto h
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2016)))
	if aW&2 == 0 {
		goto G
	}
H:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2764)))
	if aY == c {
		goto I
	}
h:
	Fn15026(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn15027(m, 8989911, 263, 8764734)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Y = 0
	Fn13998(m, l0, 80, 127, Y, Y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	b = -1
	goto b
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+28))
	a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, a2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Z = Fn13765(m, l0, 1, a5, 8989911, 344)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if Z <= 0 {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+2760))
	*(*int32)(unsafe.Add(a, uint32(l0)+2760)) = 0
	k = a8 + o
	goto C
G:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+2768))
	if aX != l2 {
		goto h
	}
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+2748)) = o
	b = Z
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+2768)) = l2
	*(*uint8)(unsafe.Add(a, uint32(l0)+2764)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+2760)) = 0
	goto E
i:
	b = 1
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3
	goto i
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if ab == 0 {
		goto j
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+768)))
	if 3 < uint32((ac-1)&255) {
		goto j
	}
	p = int32(256) << (uint(ac) % 32)
K:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if ad == 0 {
		goto k
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+768)))
	if 3 < uint32((ae-1)&255) {
		goto k
	}
	af = int32(256) << (uint(ae) % 32)
	be = *(*int32)(unsafe.Add(a, uint32(l0)+2040))
	if uint32(af) < uint32(be) {
		r = af
		goto L
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+2040))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2044))
	if uint32(ag) < uint32(ah) {
		goto M
	}
	ai = ah
N:
	r = ai
L:
	*(*int32)(unsafe.Add(a, uint32(d)+524)) = r
	if p == 0 {
		goto l
	}
	if r == 0 {
		goto l
	}
	if uint32(r) <= uint32(p) {
		goto O
	}
l:
	Fn15026(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn15027(m, 8989911, 391, 8539767)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	aj = 0
	Fn13998(m, l0, 80, 786691, aj, aj)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	b = -1
	goto b
j:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+2044))
	p = bd
	goto K
M:
	ai = ag
	goto N
O:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ak == 772 {
		goto P
	}
	l = ak
Q:
	B = 0
	if l0 == B {
		C = B
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bi != 0 {
		C = B
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	C = bj
m:
	if C != 13 {
		e = l
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if bk != 0 {
		e = l
		goto d
	}
	D = 0
	if l0 == D {
		E = D
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl != 0 {
		E = D
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = bm
n:
	if E&-256 != 768 {
		e = l
		goto d
	}
	F = 0
	if l0 == F {
		G = F
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bn != 0 {
		G = F
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = bo
o:
	if G < 770 {
		e = l
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if bp != 0 {
		goto R
	}
	al = 769
S:
	e = al
d:
	n = k
	g = l3 - k
T:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+20))
	H = m.T0[bs].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, bq, c, g, p, d+524)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+524))
	if uint32(p) < uint32(h) {
		goto U
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2048))
	if uint32(H) < uint32(I) {
		goto V
	}
	an = I
W:
	if I != 0 {
		goto X
	}
	q = H
Y:
	if 32 <= uint32(q) {
		goto Z
	}
	f = q
aa:
	J = base.I32_div_u_s(g, f)
	if uint32(h) <= uint32(J) {
		goto ab
	}
	N = l2 + n
	O = 0
	P = g - J*f
	ar = J + base.B2i32(P != O)
	if q == 1 {
		goto ac
	}
	as = 1
	at = 0
	u = ar
	v = at
	Q = O
	R = at
ad:
	j = d + R
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(c)
	S = u - base.B2i32(v == P-as)
	*(*int32)(unsafe.Add(a, uint32(j+28))) = S
	au = u + Q
	*(*int32)(unsafe.Add(a, uint32(j+24))) = N + au
	*(*int32)(unsafe.Add(a, uint32(j+20))) = e
	*(*uint8)(unsafe.Add(a, uint32(j+16))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(j+12))) = u
	*(*int32)(unsafe.Add(a, uint32(j+8))) = Q + N
	*(*int32)(unsafe.Add(a, uint32(j+4))) = e
	av = S - base.B2i32(v == P-2)
	aw = au + S
	ax = v + 2
	ay = R + 32
	if f<<4&-32 != ay {
		u = av
		v = ax
		Q = aw
		R = ay
		goto ad
	}
	if f&as == 0 {
		T = g
		goto p
	}
	az = av
	aA = ax
	aB = aw
ae:
	w = d + aA<<4
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aB + N
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = e
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(c)
	T = g
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+2760)) = T
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+24))
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, bx, d, f)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aC = Fn13765(m, l0, 1, bA, 8989911, 471)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if aC <= 0 {
		goto af
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2760))
	if x != g {
		goto ag
	}
	aD = g
ah:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aD + n
	*(*int32)(unsafe.Add(a, uint32(l0)+2760)) = 0
	goto i
P:
	l = 771
	goto Q
R:
	al = l
	goto S
U:
	Fn15026(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn15027(m, 8989911, 430, 8539767)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	am = 0
	Fn13998(m, l0, 80, 786691, am, am)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	b = -1
	goto b
V:
	an = H
	goto W
X:
	q = an
	goto Y
Z:
	f = 32
	goto aa
ab:
	ao = l2 + n
	if q != 1 {
		goto ai
	}
	L = 0
aj:
	t = d + L<<4
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ao + h*L
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(c)
ak:
	T = h * f
	goto p
ai:
	ap = 1
	s = ao
	K = 0
al:
	i = d + K
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(i+28))) = h
	*(*int32)(unsafe.Add(a, uint32(i+24))) = s + h
	*(*int32)(unsafe.Add(a, uint32(i+20))) = e
	*(*uint8)(unsafe.Add(a, uint32(i+16))) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(i+12))) = h
	*(*int32)(unsafe.Add(a, uint32(i+8))) = s
	*(*int32)(unsafe.Add(a, uint32(i+4))) = e
	aq = K + 32
	if f<<4&-32 != aq {
		s = s + h<<(uint(ap)%32)
		K = aq
		goto al
	}
	if f&ap == 0 {
		goto ak
	}
	L = f & -2
	goto aj
ac:
	az = ar
	aA = 0
	aB = O
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+2748)) = n
	b = aC
	goto b
q:
	n = x + n
	g = g - x
	goto T
ag:
	if c != 23 {
		goto q
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2016)))
	if bD&1 == 0 {
		goto q
	}
	aD = x
	goto ah
}
func Fn15824(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, af, G, ag, H, ah, I, J, ai, o, aj, K, ak, al, v, n int32
	var am, an, ao, w, ap, L, aq, ar, as, at, p, N, au, k, av, O int32
	var aw, g, ax, ay, az, P, aA, x, Q, aB, R, aC, b, aD, l, aE int32
	var S, aF, q, aG, T, aH, aI, aJ, aK, y, d, aL, U, aM, h, aN int32
	var i, aO, r, aP, s, aQ, aR, z, A, aS, e, aT, c, aU, B, aV int32
	var V, aW, t, aX, aY, C, aZ, a0, a1, a2, a3, f, a4, a5, j, a6 int32
	var W, a7, X, a8, u, a9, Y, ba, bb, D, Z, bc, aa, bd, ab, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, ac, br, bs, bt int32
	var bu, ad, E, bv, bw, bx, by, bz, bA, ae int32
	var bB, bC, bD int64
	_ = an
	F = Fn16108(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	if F == 0 {
		goto h
	}
	G = Fn15830(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if G != 0 {
		goto k
	}
	I = 0
l:
	if I == 0 {
		goto h
	}
	J = Fn16292(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = J
	if J == 0 {
		goto b
	}
	o = Fn15906(m, 8, 8985304, 32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
n:
	v = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = v
	if v == 0 {
		goto b
	}
	n = Fn15906(m, 44, 8988845, 448)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if n == 0 {
		p = 0
		goto i
	}
	an = Fn15883(m, 262144)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = Fn15919(m, 23545640, 8988845, 461)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	if w != 0 {
		goto p
	}
q:
	Fn15908(m, w, 8988845, 476)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15908(m, n, 8988845, 478)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = p
	if p == 0 {
		goto b
	}
	N = Fn16292(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = N
	if N == 0 {
		goto b
	}
	k = Fn15905(m, 8, 8974262, 775)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if k != 0 {
		goto r
	}
s:
	x = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = x
	if x == 0 {
		goto b
	}
	Q = Fn16292(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = Q
	if Q == 0 {
		goto b
	}
	R = Fn16292(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = R
	if R == 0 {
		goto b
	}
	b = Fn15906(m, 40, 8986368, 311)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	l = Fn16514(m, 10150)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if l != 0 {
		goto u
	}
v:
	if l != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l == 0 {
		goto e
	}
	S = Fn16108(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	if S == 0 {
		goto e
	}
	q = Fn16511(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if q != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if q == 0 {
		goto e
	}
	T = Fn16108(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	if T != 0 {
		goto A
	}
e:
	Fn16037(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	y = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = y
	if y == 0 {
		goto b
	}
	d = Fn15906(m, 28, 8984734, 98)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if d != 0 {
		goto C
	}
D:
	z = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = z
	if z == 0 {
		goto b
	}
	A = 0
	aS = m.G0
	e = aS - 32
	m.G0 = e
	bB = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(e))) = bB
	aT = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aT
	bC = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	c = Fn15906(m, 20, 8980388, 554)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if c == 0 {
		f = A
		goto f
	}
	B = Fn16108(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	if B == 0 {
		goto g
	}
	V = Fn15842(m, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	if V == 0 {
		goto g
	}
	t = Fn16511(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if t != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	if t == 0 {
		goto g
	}
	f = c
f:
	m.G0 = e + 32
	if f != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = f
	if f == 0 {
		goto b
	}
	j = Fn15799(m, 10303, 10304)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if j != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = j
	if j == 0 {
		goto b
	}
	W = Fn15906(m, 8, 8973990, 143)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = W
	if W == 0 {
		goto b
	}
	X = Fn15906(m, 28, 8986322, 32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = X
	if X == 0 {
		goto b
	}
	u = Fn15906(m, 8, 8985154, 273)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if u != 0 {
		goto L
	}
M:
	D = 0
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = D
	if D == 0 {
		goto b
	}
	Z = Fn15906(m, 8, 8986298, 38)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = Z
	if Z == 0 {
		goto b
	}
	aa = Fn15906(m, 4, 8986344, 24)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = aa
	if aa == 0 {
		goto b
	}
	ab = Fn15906(m, 44, 8987353, 39)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ab
	if ab == 0 {
		goto b
	}
	bf = Fn16331(m, l0, 8615858, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		goto c
	}
	bh = Fn16331(m, l0, 8670880, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		goto c
	}
	bj = Fn16331(m, l0, 8522944, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto c
	}
	bl = Fn16331(m, l0, 8436732, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		goto c
	}
	bn = Fn16331(m, l0, 8437056, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto c
	}
	bp = Fn16331(m, l0, 8803188, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto c
	}
	ac = 1
	br = Fn16335(m, l0, 8537989, ac)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 1 {
		goto c
	}
	bt = Fn16335(m, l0, 8634369, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 2 {
		ad = ac
		goto O
	}
c:
	ad = 0
O:
	if ad == 0 {
		goto b
	}
	E = Fn16514(m, 10086)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if E != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = E
	return 1
a:
	return 0
j:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn16110(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ae = 0
	base.MemoryFill(m, l0, ae, int32(164))
	return ae
h:
	Fn15823(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto j
k:
	H = Fn16108(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	I = base.B2i32(H != 0)
	goto l
b:
	Fn15823(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn15871(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto j
m:
	K = Fn16108(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	if K != 0 {
		v = o
		goto o
	}
	Fn15908(m, o, 8985304, 39)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto n
p:
	L = Fn16108(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		p = n
		goto i
	}
	Fn16110(m, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto q
r:
	O = Fn16108(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto R
	}
	P = 782
S:
	Fn15908(m, k, 8974262, P)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto s
R:
	g = Fn15799(m, 9757, 9758)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if g != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	if g != 0 {
		x = k
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn16110(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = 789
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 9762
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 9761
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 9759
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 9760
	goto U
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	aK = aJ | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aK)
	y = b
	goto B
u:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 10151
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 10146
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 10148
	goto z
C:
	U = Fn16108(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	h = Fn15799(m, 10334, 10335)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if h != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	i = Fn15799(m, 10334, 10335)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if i != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	r = Fn16511(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if r != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	s = Fn16511(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if s != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	if U == 0 {
		goto d
	}
	if r == 0 {
		goto d
	}
	if s == 0 {
		goto d
	}
	if h == 0 {
		goto d
	}
	if i == 0 {
		goto d
	}
	z = d
	goto E
V:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 10339
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 10338
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 10336
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 10337
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 10339
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 10338
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 10336
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 10337
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 10340
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 10340
	goto ac
d:
	Fn16329(m, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto D
g:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aY&1 != 0 {
		f = A
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != 0 {
		goto ad
	}
ae:
	Fn16527(m, C, 10103)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn15845(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn16110(m, B)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15908(m, c, 8980388, 583)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	f = A
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = 10102
	goto G
ad:
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = 10102
	goto ae
H:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	a5 = a4 | 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(a5)
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 10308
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 10307
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 10305
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 10306
	goto K
L:
	Y = Fn16108(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	if Y != 0 {
		D = u
		goto N
	}
	Fn15908(m, u, 8985154, 280)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto M
P:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = 10087
	goto Q
}
func Fn16432(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c4, c5, c6, c7, c8, c9, da, bg, db, dc, bh, dd, G, l, ai int32
	var aj, ak, de, bi, df, al, H, bj, bk, bl, am, bm, bn, an, ao, bo int32
	var bp, ap, aq, bq, ar, as, br, at, au, bs, bt, bu, bv, bw, bx, by int32
	var bz, dg, av, bA, bB, aw, bC, ax, ay, bD, az, aA, bE, aB, aC, bF int32
	var bG, n, bH, aD, dh, di, bI, dj, f, b, dk, c, dl, o, dm, i int32
	var dn, g, do, dp, e, dq, dr, ds, bJ, dt, aE, bK, du, dv, dw, dx int32
	var aF, dy, dz, bL, dA, bM, bN, dB, dC, dD, bO, dE, dF, aG, dG, bP int32
	var dH, dI, dJ, dK, dL, aH, dM, bQ, dN, dO, dP, dQ, dR, aI, dS, aJ int32
	var bR, p, aK, I, dT, dU, dV, J, dW, dX, dY, dZ, d0, aL, d1, aM int32
	var bS, bT, d2, d3, d4, d5, q, aN, K, d6, d7, d8, L, d9, ea, eb int32
	var bU, r, bV, bW, aO, N, ec, s, bX, bY, bZ, ed, ee, aP, aQ, b0 int32
	var b1, b2, b3, b4, O, P, ef, b5, eg, b6, b7, eh, b8, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, t, aR, Q, eu, ev, ew, R int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, b9, eG, eH, eI, eJ, ca, eK int32
	var eL, eM, eN, aS, eO, eP, aT, eQ, u, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, v, cb, cc, aU, S, e0, w, cd, ce, cf, e1, e2, aV, aW int32
	var cg, ch, ci, cj, ck, T, U, e3, e4, aX, e5, cl, e6, e7, e8, e9 int32
	var fa, fb, x, cm, cn, aY, V, fc, y, co, cp, cq, fd, fe, aZ, a0 int32
	var cr, cs, ct, cu, cv, W, X, ff, fg, a1, fh, cw, fi, fj, fk, fl int32
	var z, cx, cy, a2, Y, fm, A, cz, cA, cB, fn, fo, a3, a4, cC, cD int32
	var cE, cF, cG, Z, aa, fp, fq, a5, fr, j, cH, B, a6, ab, fs, ft int32
	var fu, h, fv, fw, fx, fy, fz, fA, C, cI, cJ, a7, ac, fB, D, cK int32
	var cL, cM, fC, fD, a8, a9, cN, cO, cP, cQ, cR, ad, ae, fE, fF, ba int32
	var fG, cS, fH, fI, fJ, fK, E, cT, cU, bb, af, fL, F, cV, cW, cX int32
	var fM, fN, bc, bd, cY, cZ, c0, c1, c2, ag, ah, fO, fP, be, fQ, bf int32
	var c3, d, fR, fS, fT, fU, fV, fW int32
	k = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c4 == k {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c5 == 0 {
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c6 == 0 {
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c7 == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c8 != 0 {
		goto I
	}
d:
	Fn15026(m)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn15027(m, 8983032, 31, 8821460)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bg = 0
	Fn15028(m, 4, 147, bg, bg)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	return 0
I:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dc != 1 {
		f = k
		goto v
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bh == 0 {
		goto J
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bh)))
	G = dd
K:
	if 0 < G {
		goto L
	}
M:
	Fn15026(m)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	Fn15027(m, 8983032, 40, 8821460)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bI = 0
	Fn15028(m, 4, 167, bI, bI)
	a = m.M
	dj = m.ExcPending
	if dj == 0 {
		return 0
	}
a:
	return 0
v:
	b = Fn14407(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	c = Fn14407(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	o = Fn14407(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	i = Fn14407(m)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	g = Fn14407(m)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = Fn14379(m, dp)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	if o == 0 {
		goto c
	}
	if i == 0 {
		goto c
	}
	if g == 0 {
		goto c
	}
	if e != 0 {
		goto N
	}
c:
	Fn15026(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn15027(m, 8983032, 54, 8821460)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bJ = 0
	Fn15028(m, 4, 524291, bJ, bJ)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	d = -1
b:
	Fn14406(m, b)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	Fn14406(m, c)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	Fn14406(m, o)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	Fn14406(m, i)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	Fn14406(m, g)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	Fn14383(m, e)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	return d
J:
	G = -1
	goto K
L:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ak = aj - 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if de&4 != 0 {
		goto O
	}
	if aj == 0 {
		goto P
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(dg+ak<<2)))
	bA = 0
	bB = 16
	aw = int32(uint32(av) >> (uint(bB) % 32))
	if aw != 0 {
		goto Q
	}
	bC = bA
R:
	if aw != 0 {
		goto S
	}
	ax = av
T:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto U
	}
	bD = 0
V:
	if ay != 0 {
		goto W
	}
	az = ax
X:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto Y
	}
	bE = 0
Z:
	if aA != 0 {
		goto aa
	}
	aB = az
ab:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto ac
	}
	bF = 0
ad:
	if aC != 0 {
		goto ae
	}
	bG = aB
af:
	n = ak<<5 | base.B2i32(av != bA) | bC | bD | bE | bF + base.B2i32(1 < uint32(bG))
w:
	if n < 1024 {
		goto ag
	}
	if uint32(n) < 4096 {
		goto ah
	}
	if uint32(n) < 8192 {
		goto ai
	}
	bH = 5
aj:
	aD = bH
x:
	if G+2 <= aD {
		f = G
		goto v
	}
	goto M
O:
	bi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < bi {
		goto ak
	}
	by = ai
al:
	if aj != 0 {
		goto am
	}
	bz = 0
an:
	n = bz
	goto w
ak:
	df = *(*int32)(unsafe.Add(a, uint32(l)))
	al = df
	H = ak
	bj = ai
	bk = bi
	bl = ai
ao:
	if H != 0 {
		goto ap
	}
	am = -1
aq:
	bm = 0
	bn = 16
	an = *(*int32)(unsafe.Add(a, uint32(al)))
	ao = int32(uint32(an) >> (uint(bn) % 32))
	if ao != 0 {
		goto ar
	}
	bo = bm
as:
	bp = 0
	if ao != 0 {
		goto at
	}
	ap = an
au:
	aq = int32(uint32(ap) >> 8)
	if aq != 0 {
		goto av
	}
	bq = bp
aw:
	if aq != 0 {
		goto ax
	}
	ar = ap
ay:
	as = int32(uint32(ar) >> 4)
	if as != 0 {
		goto az
	}
	br = 0
aA:
	if as != 0 {
		goto aB
	}
	at = ar
aC:
	au = int32(uint32(at) >> 2)
	if au != 0 {
		goto aD
	}
	bs = 0
aE:
	if au != 0 {
		goto aF
	}
	bt = at
aG:
	if H != 0 {
		goto aH
	}
	bu = bo | base.B2i32(an != bp) | bq | br | bs + base.B2i32(1 < uint32(bt))
aI:
	bv = (am^-1)&32 + bj + bu
	bw = 1
	bx = bk - bw
	if bx != 0 {
		al = al + 4
		H = H - bw
		bj = bv
		bk = bx
		bl = am
		goto ao
	}
	by = bv
	goto al
ap:
	am = bl
	goto aq
ar:
	bo = bn
	goto as
at:
	ap = ao
	goto au
av:
	bq = 8
	goto aw
ax:
	ar = aq
	goto ay
az:
	br = 4
	goto aA
aB:
	at = as
	goto aC
aD:
	bs = 2
	goto aE
aF:
	bt = au
	goto aG
aH:
	bu = bm
	goto aI
am:
	bz = by
	goto an
P:
	n = 0
	goto w
Q:
	bC = bB
	goto R
S:
	ax = aw
	goto T
U:
	bD = 8
	goto V
W:
	az = ay
	goto X
Y:
	bE = 4
	goto Z
aa:
	aB = aA
	goto ab
ac:
	bF = 2
	goto ad
ae:
	bG = aC
	goto af
ag:
	aD = 2
	goto x
ah:
	aD = 3
	goto x
ai:
	bH = 4
	goto aj
N:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bK = 0
	du = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if du != 1 {
		aF = bK
		goto y
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aE)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if dw != 1 {
		aF = bK
		goto y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = base.B2i32(dx == 0)
y:
	if aF == 0 {
		goto aJ
	}
	Fn15026(m)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	Fn15027(m, 8983032, 60, 8821460)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bL = 0
	Fn15028(m, 4, 101, bL, bL)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bM = k
aK:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if dB <= 0 {
		goto aL
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bN)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bO = dD & 1
aM:
	if bO == 0 {
		goto aN
	}
	bP = bM
aO:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dI = Fn15228(m, dH, e, 0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	if dI != 1 {
		goto aP
	}
	bQ = bP
aQ:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dO = Fn15228(m, dN, e, 0)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO != 1 {
		goto aR
	}
	aJ = bQ
aS:
	if f != 0 {
		goto aT
	}
	bT = aJ
aU:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d4 = Fn14480(m, b, d2, d3, e)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 == 0 {
		goto aV
	}
	if f == 0 {
		goto z
	}
	q = 0
aW:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	K = 0
	if aN == K {
		L = K
		goto l
	}
	if q < 0 {
		L = K
		goto l
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if d6 <= q {
		L = K
		goto l
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+q<<2)))
	L = d8
l:
	d9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ea = Fn14480(m, b, b, d9, e)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea != 0 {
		goto aX
	}
	d = -1
	goto b
aJ:
	bM = 1
	goto aK
aL:
	bO = 0
	goto aM
aN:
	Fn15026(m)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn15027(m, 8983032, 64, 8821460)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aG = 0
	Fn15028(m, 4, 101, aG, aG)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bP = aG
	goto aO
aP:
	Fn15026(m)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	Fn15027(m, 8983032, 70, 8821460)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aH = 0
	Fn15028(m, 4, 128, aH, aH)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bQ = aH
	goto aQ
aR:
	Fn15026(m)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn15027(m, 8983032, 76, 8821460)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	aI = 0
	Fn15028(m, 4, 129, aI, aI)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aJ = aI
	goto aS
aT:
	bR = aJ
	p = k
aY:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	I = 0
	if aK == I {
		J = I
		goto m
	}
	if p < 0 {
		J = I
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dT <= p {
		J = I
		goto m
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(dU+p<<2)))
	J = dV
m:
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	dX = Fn15228(m, dW, e, 0)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX != 1 {
		goto aZ
	}
	aM = bR
a0:
	bS = p + 1
	if f != bS {
		bR = aM
		p = bS
		goto aY
	}
	bT = aM
	goto aU
aZ:
	Fn15026(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn15027(m, 8983032, 84, 8821460)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 4, 170, aL, aL)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	aM = aL
	goto a0
aV:
	d = -1
	goto b
z:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto a1
	}
	bV = 0
a2:
	if bV == 0 {
		goto a3
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aO != 0 {
		goto a4
	}
	N = 1
a5:
	ec = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aO != ec {
		O = N
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bX < s {
		O = N
		goto e
	}
	if aO != 0 {
		goto a6
	}
	bY = -1
a7:
	if s < bX {
		goto A
	}
	if s <= 0 {
		goto a8
	}
	bZ = s<<2 - 4
	ed = *(*int32)(unsafe.Add(a, uint32(b)))
	ee = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = bZ + ed
	aQ = ee + bZ
	b0 = s + 1
a9:
	b1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if uint32(b2) < uint32(b1) {
		O = N
		goto e
	}
	if uint32(b1) < uint32(b2) {
		goto A
	}
	b3 = 4
	b4 = b0 - 1
	if 2 <= b4 {
		aP = aP - b3
		aQ = aQ - b3
		b0 = b4
		goto a9
	}
	P = 0
n:
	if P != 0 {
		goto ba
	}
	b8 = bT
bb:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ej = Fn14450(m, b, ei, 23346280)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		goto bc
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	em = Fn14450(m, c, el, 23346280)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		goto bd
	}
	eo = Fn14480(m, i, b, c, e)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto be
	}
	eq = Fn14464(m, g, b, c, e)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq == 0 {
		goto bf
	}
	es = Fn14396(m, g, 0, i, g, e)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es == 0 {
		goto bg
	}
	if f == 0 {
		goto B
	}
	t = 0
bh:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = 0
	if aR == Q {
		R = Q
		goto o
	}
	if t < 0 {
		R = Q
		goto o
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if eu <= t {
		R = Q
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+t<<2)))
	R = ew
o:
	ex = *(*int32)(unsafe.Add(a, uint32(R)))
	ey = Fn14450(m, o, ex, 23346280)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey == 0 {
		goto bi
	}
	eA = Fn14480(m, i, g, o, e)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		goto bj
	}
	eC = Fn14464(m, g, g, o, e)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == 0 {
		goto bk
	}
	eE = Fn14396(m, g, 0, i, g, e)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE != 0 {
		goto bl
	}
	d = -1
	goto b
aX:
	bU = q + 1
	if bU != f {
		q = bU
		goto aW
	}
	goto z
a1:
	bV = b
	goto a2
a3:
	if b != 0 {
		goto bm
	}
	bW = base.B2i32(r != 0)
bn:
	P = bW
	goto n
bm:
	bW = -1
	goto bn
a4:
	N = -1
	goto a5
e:
	P = O
	goto n
a6:
	bY = 1
	goto a7
A:
	O = bY
	goto e
a8:
	P = 0
	goto n
ba:
	Fn15026(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if f != 0 {
		goto bo
	}
	b5 = 105
bp:
	Fn15027(m, 8983032, b5, 8821460)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if f != 0 {
		goto bq
	}
	b6 = 127
br:
	b7 = 0
	Fn15028(m, 4, b6, b7, b7)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	b8 = 0
	goto bb
bo:
	b5 = 103
	goto bp
bq:
	b6 = 172
	goto br
bc:
	d = -1
	goto b
bd:
	d = -1
	goto b
be:
	d = -1
	goto b
bf:
	d = -1
	goto b
bg:
	d = -1
	goto b
B:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eI = Fn14458(m, b, eG, eH, g, e)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI == 0 {
		goto bs
	}
	ca = 0
	eK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if eK != 1 {
		aS = ca
		goto C
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	if eM != 1 {
		aS = ca
		goto C
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = base.B2i32(eN == 0)
C:
	if aS == 0 {
		goto bt
	}
	u = b8
bu:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if eR == 0 {
		j = u
		goto f
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if eS == 0 {
		j = u
		goto f
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if eT == 0 {
		j = u
		goto f
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eV = Fn14450(m, b, eU, 23346280)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV == 0 {
		goto bv
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	eY = Fn14396(m, 0, c, eX, b, e)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto bw
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if v != 0 {
		goto bx
	}
	cb = 0
by:
	if cb == 0 {
		goto bz
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aU != 0 {
		goto bA
	}
	S = 1
bB:
	e0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aU != e0 {
		T = S
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cd < w {
		T = S
		goto g
	}
	if aU != 0 {
		goto bC
	}
	ce = -1
bD:
	if w < cd {
		goto D
	}
	if w <= 0 {
		goto bE
	}
	cf = w<<2 - 4
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(v)))
	aV = cf + e1
	aW = e2 + cf
	cg = w + 1
bF:
	ch = *(*int32)(unsafe.Add(a, uint32(aV)))
	ci = *(*int32)(unsafe.Add(a, uint32(aW)))
	if uint32(ci) < uint32(ch) {
		T = S
		goto g
	}
	if uint32(ch) < uint32(ci) {
		goto D
	}
	cj = 4
	ck = cg - 1
	if 2 <= ck {
		aV = aV - cj
		aW = aW - cj
		cg = ck
		goto bF
	}
	U = 0
p:
	if U != 0 {
		goto bG
	}
	cl = u
bH:
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e7 = Fn14450(m, b, e6, 23346280)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 == 0 {
		goto bI
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fa = Fn14396(m, 0, c, e9, b, e)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		goto bJ
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		goto bK
	}
	cm = 0
bL:
	if cm == 0 {
		goto bM
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aY != 0 {
		goto bN
	}
	V = 1
bO:
	fc = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aY != fc {
		W = V
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if co < y {
		W = V
		goto h
	}
	if aY != 0 {
		goto bP
	}
	cp = -1
bQ:
	if y < co {
		goto E
	}
	if y <= 0 {
		goto bR
	}
	cq = y<<2 - 4
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	fe = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = cq + fd
	a0 = fe + cq
	cr = y + 1
bS:
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ct = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(ct) < uint32(cs) {
		W = V
		goto h
	}
	if uint32(cs) < uint32(ct) {
		goto E
	}
	cu = 4
	cv = cr - 1
	if 2 <= cv {
		aZ = aZ - cu
		a0 = a0 - cu
		cr = cv
		goto bS
	}
	X = 0
q:
	if X != 0 {
		goto bT
	}
	cw = cl
bU:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	fk = Fn14463(m, b, fi, fj, e)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if fk == 0 {
		goto bV
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if z != 0 {
		goto bW
	}
	cx = 0
bX:
	if cx == 0 {
		goto bY
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a2 != 0 {
		goto bZ
	}
	Y = 1
b0:
	fm = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a2 != fm {
		Z = Y
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cz < A {
		Z = Y
		goto i
	}
	if a2 != 0 {
		goto b1
	}
	cA = -1
b2:
	if A < cz {
		goto F
	}
	if A <= 0 {
		goto b3
	}
	cB = A<<2 - 4
	fn = *(*int32)(unsafe.Add(a, uint32(b)))
	fo = *(*int32)(unsafe.Add(a, uint32(z)))
	a3 = cB + fn
	a4 = fo + cB
	cC = A + 1
b4:
	cD = *(*int32)(unsafe.Add(a, uint32(a3)))
	cE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(cE) < uint32(cD) {
		Z = Y
		goto i
	}
	if uint32(cD) < uint32(cE) {
		goto F
	}
	cF = 4
	cG = cC - 1
	if 2 <= cG {
		a3 = a3 - cF
		a4 = a4 - cF
		cC = cG
		goto b4
	}
	aa = 0
r:
	if aa == 0 {
		j = cw
		goto f
	}
	Fn15026(m)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	Fn15027(m, 8983032, 196, 8821460)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	a5 = 0
	Fn15028(m, 4, 126, a5, a5)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	j = a5
f:
	if f == 0 {
		d = j
		goto b
	}
	cH = j
	B = k
b5:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ab = 0
	if a6 == ab {
		h = ab
		goto s
	}
	if B < 0 {
		h = ab
		goto s
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a6)))
	if fs <= B {
		h = ab
		goto s
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft+B<<2)))
	h = fu
s:
	fv = *(*int32)(unsafe.Add(a, uint32(h)))
	fw = Fn14450(m, b, fv, 23346280)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if fw == 0 {
		goto b6
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fz = Fn14396(m, 0, c, fy, b, e)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	if fz == 0 {
		goto b7
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if C != 0 {
		goto b8
	}
	cI = 0
b9:
	if cI == 0 {
		goto ca
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 != 0 {
		goto cb
	}
	ac = 1
cc:
	fB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if a7 != fB {
		ad = ac
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if cK < D {
		ad = ac
		goto j
	}
	if a7 != 0 {
		goto cd
	}
	cL = -1
ce:
	if D < cK {
		goto G
	}
	if D <= 0 {
		goto cf
	}
	cM = D<<2 - 4
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	fD = *(*int32)(unsafe.Add(a, uint32(C)))
	a8 = cM + fC
	a9 = fD + cM
	cN = D + 1
cg:
	cO = *(*int32)(unsafe.Add(a, uint32(a8)))
	cP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(cP) < uint32(cO) {
		ad = ac
		goto j
	}
	if uint32(cO) < uint32(cP) {
		goto G
	}
	cQ = 4
	cR = cN - 1
	if 2 <= cR {
		a8 = a8 - cQ
		a9 = a9 - cQ
		cN = cR
		goto cg
	}
	ae = 0
t:
	if ae != 0 {
		goto ch
	}
	cS = cH
ci:
	fH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(h)))
	fJ = Fn14463(m, b, fH, fI, e)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ == 0 {
		goto cj
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if E != 0 {
		goto ck
	}
	cT = 0
cl:
	if cT == 0 {
		goto cm
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bb != 0 {
		goto cn
	}
	af = 1
co:
	fL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bb != fL {
		ag = af
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cV < F {
		ag = af
		goto k
	}
	if bb != 0 {
		goto cp
	}
	cW = -1
cq:
	if F < cV {
		goto H
	}
	if F <= 0 {
		goto cr
	}
	cX = F<<2 - 4
	fM = *(*int32)(unsafe.Add(a, uint32(b)))
	fN = *(*int32)(unsafe.Add(a, uint32(E)))
	bc = cX + fM
	bd = fN + cX
	cY = F + 1
cs:
	cZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(c0) < uint32(cZ) {
		ag = af
		goto k
	}
	if uint32(cZ) < uint32(c0) {
		goto H
	}
	c1 = 4
	c2 = cY - 1
	if 2 <= c2 {
		bc = bc - c1
		bd = bd - c1
		cY = c2
		goto cs
	}
	ah = 0
u:
	if ah != 0 {
		goto ct
	}
	bf = cS
cu:
	c3 = B + 1
	if f != c3 {
		cH = bf
		B = c3
		goto b5
	}
	d = bf
	goto b
bi:
	d = -1
	goto b
bj:
	d = -1
	goto b
bk:
	d = -1
	goto b
bl:
	b9 = t + 1
	if f == b9 {
		goto B
	}
	t = b9
	goto bh
bs:
	d = -1
	goto b
bt:
	Fn15026(m)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	Fn15027(m, 8983032, 157, 8821460)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	aT = 0
	Fn15028(m, 4, 123, aT, aT)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	u = aT
	goto bu
bv:
	d = -1
	goto b
bw:
	d = -1
	goto b
bx:
	cb = c
	goto by
bz:
	if c != 0 {
		goto cv
	}
	cc = base.B2i32(v != 0)
cw:
	U = cc
	goto p
cv:
	cc = -1
	goto cw
bA:
	S = -1
	goto bB
g:
	U = T
	goto p
bC:
	ce = 1
	goto bD
D:
	T = ce
	goto g
bE:
	U = 0
	goto p
bG:
	Fn15026(m)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	Fn15027(m, 8983032, 172, 8821460)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aX = 0
	Fn15028(m, 4, 124, aX, aX)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cl = aX
	goto bH
bI:
	d = -1
	goto b
bJ:
	d = -1
	goto b
bK:
	cm = c
	goto bL
bM:
	if c != 0 {
		goto cx
	}
	cn = base.B2i32(x != 0)
cy:
	X = cn
	goto q
cx:
	cn = -1
	goto cy
bN:
	V = -1
	goto bO
h:
	X = W
	goto q
bP:
	cp = 1
	goto bQ
E:
	W = cp
	goto h
bR:
	X = 0
	goto q
bT:
	Fn15026(m)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	Fn15027(m, 8983032, 186, 8821460)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	a1 = 0
	Fn15028(m, 4, 125, a1, a1)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cw = a1
	goto bU
bV:
	d = -1
	goto b
bW:
	cx = b
	goto bX
bY:
	if b != 0 {
		goto cz
	}
	cy = base.B2i32(z != 0)
cA:
	aa = cy
	goto r
cz:
	cy = -1
	goto cA
bZ:
	Y = -1
	goto b0
i:
	aa = Z
	goto r
b1:
	cA = 1
	goto b2
F:
	Z = cA
	goto i
b3:
	aa = 0
	goto r
b6:
	d = -1
	goto b
b7:
	d = -1
	goto b
b8:
	cI = c
	goto b9
ca:
	if c != 0 {
		goto cB
	}
	cJ = base.B2i32(C != 0)
cC:
	ae = cJ
	goto t
cB:
	cJ = -1
	goto cC
cb:
	ac = -1
	goto cc
j:
	ae = ad
	goto t
cd:
	cL = 1
	goto ce
G:
	ad = cL
	goto j
cf:
	ae = 0
	goto t
ch:
	Fn15026(m)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	Fn15027(m, 8983032, 213, 8821460)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	ba = 0
	Fn15028(m, 4, 169, ba, ba)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cS = ba
	goto ci
cj:
	d = -1
	goto b
ck:
	cT = b
	goto cl
cm:
	if b != 0 {
		goto cD
	}
	cU = base.B2i32(E != 0)
cE:
	ah = cU
	goto u
cD:
	cU = -1
	goto cE
cn:
	af = -1
	goto co
k:
	ah = ag
	goto u
cp:
	cW = 1
	goto cq
H:
	ag = cW
	goto k
cr:
	ah = 0
	goto u
ct:
	Fn15026(m)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	Fn15027(m, 8983032, 222, 8821460)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	be = 0
	Fn15028(m, 4, 168, be, be)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	bf = be
	goto cu
}
func Fn17634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, aw, g, U, h, l, b, n, o, r, s, t, p, q, u, v int32
	var ax, ay, az, V, aA, W, aB, aC, X, Y, aD, G, aE, aF, aG, Z int32
	var aa, aH, H, C, aI, aJ, aK, w, x, y, c, d, e, z, A, i int32
	var j, ab, ac, aL, aM, aN, aO, I, aP, ad, aQ, aR, aS, J, aT, aU int32
	var aV, aW, aX, K, aY, L, aZ, a0, N, a1, a2, a3, a4, a5, a6, O int32
	var a7, ae, a8, a9, ba, af, D, bb, P, ag, ah, bc, bd, be, bf, Q int32
	var bg, ai, aj, B, ak, bh, bi, bj, al, am, an, ao, bk, bl, bm, bn int32
	var ap, bo, aq, E, bp, bq, R, br, F, ar, bs, S, as, bt, at, bu int32
	var bv, bw, bx, by, bz, T, au, bA, bB, av, bC, f int32
	var bD, bE int64
	k = 0
	aw = m.G0
	g = aw - 16
	m.G0 = g
	if l0 == k {
		goto n
	}
	if l1 == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U == 0 {
		goto f
	}
	h = l1
	l = k
	b = U
	n = k
	o = k
	r = k
	s = k
	t = k
	p = k
	q = k
	u = k
	v = k
o:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ax - 105 {
	case 0:
		goto p
	default:
		w = l
		x = n
		y = o
		c = r
		d = s
		e = t
		z = p
		A = q
		i = u
		j = v
	case 11:
		goto q
	}
c:
	ab = h + 20
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac != 0 {
		h = ab
		l = w
		b = ac
		n = x
		o = y
		r = c
		s = d
		t = e
		p = z
		q = A
		u = i
		v = j
		goto o
	}
	if j != 0 {
		goto r
	}
s:
	if i == 0 {
		goto i
	}
	aU = Fn15979(m, i, g+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(L-129) <= 4294967167 {
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a2 == L {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if a3 != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
i:
	if c != 0 {
		goto x
	}
y:
	if d == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bd != 5 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = 0
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == -1 {
		goto A
	}
	if uint32(B) < 4 {
		E = aj
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = bj - B
	if uint32(al) < 8 {
		E = aj
		goto g
	}
	am = l0 + 53
	if B != 0 {
		goto B
	}
C:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if an&1 != 0 {
		goto D
	}
	ap = an
E:
	bo = ap | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bo)
F:
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aq
	E = aq
g:
	if E != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn15027(m, 8981818, 334, 8529673)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	R = 0
	Fn15028(m, 57, 103, R, R)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = R
b:
	m.G0 = g + 16
	return f
n:
	f = 0
	goto b
h:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = au
	Fn15026(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn15027(m, 8981818, 322, 8529673)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	av = 0
	Fn15028(m, 57, 108, av, av)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f = au
	goto b
f:
	f = 1
	goto b
d:
	w = l
	x = n
	y = o
	c = r
	d = s
	e = t
	z = p
	A = q
	i = u
	j = v
	goto c
e:
	Fn15026(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15027(m, 8966982, C, 8611888)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	Fn15028(m, 57, 252, 8909657, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = 0
	goto b
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch az - 97 {
	case 0:
		goto G
	default:
		w = l
		x = n
		y = o
		c = r
		d = s
		e = t
		z = p
		A = q
		i = u
		j = v
		goto c
	case 11:
		goto H
	}
p:
	ay = Fn28015(m, 8686229, b+1)
	a = m.M
	if ay != 0 {
		goto d
	}
	if l == 0 {
		w = h
		x = n
		y = o
		c = r
		d = s
		e = t
		z = p
		A = q
		i = h
		j = v
		goto c
	}
	C = 244
	goto e
H:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aB != 115 {
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	switch aC - 97 {
	case 0:
		goto I
	default:
		w = l
		x = n
		y = o
		c = r
		d = s
		e = t
		z = p
		A = q
		i = u
		j = v
		goto c
	case 8:
		goto J
	}
G:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if V != 103 {
		goto K
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	W = aA
L:
	if W != 0 {
		goto d
	}
	if o == 0 {
		w = l
		x = n
		y = h
		c = r
		d = s
		e = t
		z = p
		A = q
		i = u
		j = h
		goto c
	}
	C = 259
	goto e
K:
	W = 103 - V
	goto L
J:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aE != 118 {
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	switch aF - 102 {
	case 0:
		goto M
	default:
		w = l
		x = n
		y = o
		c = r
		d = s
		e = t
		z = p
		A = q
		i = u
		j = v
		goto c
	case 3:
		goto N
	}
I:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if X != 97 {
		goto O
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if Y != 100 {
		goto P
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	G = aD
k:
	if G != 0 {
		goto d
	}
	if q == 0 {
		w = l
		x = n
		y = o
		c = h
		d = s
		e = t
		z = p
		A = h
		i = u
		j = v
		goto c
	}
	C = 278
	goto e
O:
	G = 97 - X
	goto k
P:
	G = 100 - Y
	goto k
N:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if Z != 110 {
		goto Q
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aa != 118 {
		goto R
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	H = aH
l:
	if H != 0 {
		goto d
	}
	if p == 0 {
		w = l
		x = n
		y = o
		c = r
		d = s
		e = h
		z = h
		A = q
		i = u
		j = v
		goto c
	}
	C = 308
	goto e
M:
	aG = Fn28015(m, 8896052, b+6)
	a = m.M
	if aG != 0 {
		goto d
	}
	if n == 0 {
		w = l
		x = h
		y = o
		c = r
		d = h
		e = t
		z = p
		A = q
		i = u
		j = v
		goto c
	}
	C = 297
	goto e
Q:
	H = 110 - Z
	goto l
R:
	H = 118 - aa
	goto l
a:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0 + 181
	aL = Fn15993(m, j, g+8, 16, g+12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto S
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ad != 0 {
		goto T
	}
U:
	Fn15026(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn15027(m, 8981818, 292, 8529673)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 57, 110, J, J)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	f = J
	goto b
S:
	Fn15026(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15027(m, 8981818, 288, 8529673)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 57, 103, I, I)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = I
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	goto s
T:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if aQ&1 == 0 {
		goto V
	}
	goto U
t:
	Fn15026(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn15027(m, 8981818, 300, 8529673)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 57, 103, K, K)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	f = K
	goto b
u:
	Fn15026(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn15027(m, 8981818, 304, 8529673)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 57, 109, N, N)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	f = N
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 3
	goto w
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a4 != 5 {
		goto W
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a8 != 13 {
		goto h
	}
	bD = *(*int64)(unsafe.Add(a, uint32(ae)+5))
	*(*int64)(unsafe.Add(a, uint32(l0)+186)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(l0)+181)) = bE
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 13
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+193)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+192)))
	af = 8
	D = a9 | ba<<(uint(af)%32)
	if uint32(D) < uint32(af) {
		goto h
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if bb&1 != 0 {
		goto X
	}
	if uint32(D) < 24 {
		goto h
	}
	P = D - 24
Y:
	ag = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = 8
	bc = P<<(uint(ah)%32) | int32(uint32(P&65280)>>(uint(ah)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+192)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ag
	goto y
W:
	Fn15026(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15027(m, 8981818, 317, 8529673)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 57, 103, O, O)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	f = O
	goto b
X:
	P = D - 8
	goto Y
j:
	if e == 0 {
		goto f
	}
	F = 0
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar == F {
		f = F
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bs != 5 {
		f = F
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = 0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if bt&21 != 20 {
		T = as
		goto m
	}
	at = l0 + 53
	if S != 0 {
		goto Z
	}
aa:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	by = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, l0, at, bv)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		T = as
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2
	T = 1
m:
	if T == 0 {
		f = F
		goto b
	}
	goto f
z:
	Fn15026(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn15027(m, 8981818, 330, 8529673)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 57, 103, Q, Q)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	f = Q
	goto b
A:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ak != 0 {
		goto ab
	}
ac:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	bi = bh&231 | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(bi)
	goto F
ab:
	base.MemoryCopy(m, l0+53, ai, ak)
	goto ac
B:
	base.MemoryCopy(m, am, ai, B)
	goto C
D:
	ao = 0
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	bl = Fn16360(m, bk, B+am, al, ao)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl <= 0 {
		E = ao
		goto g
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	ap = bn | 8
	goto E
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, at+bu-S, ar, S)
	goto aa
}
func Fn18677(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var W, a3, a4, a5, a6, a7, a8, a9, ba, X, s, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, bb, bc, bd, be, bf, bg, bh, bi, ah int64
	var bj, b, d, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, c, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, F, t, G, H int32
	var ay, az, aA, aB, u, I, v, w, aC, aD, aE, aF, aG, e, x, f int32
	var J, g, aH, y, K, aI, h, L, z, j, A, N, k, B, O, P int32
	var aJ, Q, l, n, C, R, aK, S, o, p, D, T, U, q, r, E int32
	var V, aL, aM, bY, aN, bZ, aO, b0, aP, b1, aQ, b2, aR, b3, aS, b4 int32
	var aT, b5, aU, b6, aV, b7, aW, b8, aX, b9, aY, ca, aZ, cb, a0, cc int32
	var a1, cd, a2, ce, i, cf int32
	W = 0
	bj = m.G0
	b = bj - 128
	m.G0 = b
	d = l1 + base.I32_wrap_i64(l2)<<7 + -64
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ba
	X = l2 << 1
	if X != W {
		goto b
	}
c:
	Fn15911(m, b, 64)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	m.G0 = b + 128
	return
b:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	c = l1
	ai = bm
	aj = bn
	ak = bo
	al = bs
	am = bq
	an = br
	ao = bt
	ap = bk
	aq = bl
	ar = bp
	as = by
	at = bu
	au = bv
	av = bw
	aw = bx
	ax = bz
	s = W
d:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax ^ bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as ^ bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw ^ bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av ^ bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au ^ bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at ^ bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao ^ bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al ^ bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar ^ bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap ^ bP
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	F = base.I32_wrap_i64(Y)
	t = base.I32_wrap_i64(ae)
	G = bR
	H = bW
	ay = bQ
	az = bV
	aA = base.I32_wrap_i64(af)
	aB = base.I32_wrap_i64(ad)
	u = base.I32_wrap_i64(Z)
	I = base.I32_wrap_i64(ab)
	v = bX
	w = bS
	aC = 10
	aD = base.I32_wrap_i64(ac)
	aE = bT
	aF = base.I32_wrap_i64(aa)
	aG = bU
e:
	e = 7
	x = base.I32_rotl(t+I, e) ^ aA
	f = 9
	J = base.I32_rotl(x+t, f) ^ aD
	g = 13
	aH = base.I32_rotl(J+x, g) ^ I
	y = base.I32_rotl(G+w, e) ^ az
	K = base.I32_rotl(y+w, f) ^ ay
	aI = base.I32_rotl(K+y, g) ^ G
	h = 18
	L = base.I32_rotl(aI+K, h) ^ w
	z = base.I32_rotl(F+u, e) ^ aF
	j = aH ^ base.I32_rotl(L+z, e)
	A = base.I32_rotl(H+v, e) ^ aG
	N = base.I32_rotl(A+v, f) ^ aE
	k = base.I32_rotl(j+L, f) ^ N
	B = base.I32_rotl(k+j, g) ^ z
	O = base.I32_rotl(B+k, h) ^ L
	P = base.I32_rotl(z+u, f) ^ aB
	aJ = base.I32_rotl(z+P, g) ^ F
	Q = base.I32_rotl(aJ+P, h) ^ u
	l = aI ^ base.I32_rotl(Q+A, e)
	n = base.I32_rotl(l+Q, f) ^ J
	C = base.I32_rotl(n+l, g) ^ A
	R = base.I32_rotl(C+n, h) ^ Q
	aK = base.I32_rotl(A+N, g) ^ H
	S = base.I32_rotl(N+aK, h) ^ v
	o = aJ ^ base.I32_rotl(S+x, e)
	p = base.I32_rotl(o+S, f) ^ K
	D = base.I32_rotl(p+o, g) ^ x
	T = base.I32_rotl(D+p, h) ^ S
	U = base.I32_rotl(J+aH, h) ^ t
	q = base.I32_rotl(y+U, e) ^ aK
	r = base.I32_rotl(q+U, f) ^ P
	E = base.I32_rotl(r+q, g) ^ y
	V = base.I32_rotl(E+r, h) ^ U
	aL = 2
	aM = aC - aL
	if uint32(aL) < uint32(aM) {
		F = o
		t = V
		G = l
		H = q
		ay = p
		az = E
		aA = D
		aB = r
		u = R
		I = j
		v = T
		w = O
		aC = aM
		aD = n
		aE = k
		aF = B
		aG = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = bY + V
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aO = bZ + q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aP = b0 + r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = b1 + E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = b2 + D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aS = b3 + T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = b4 + o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aU = b5 + p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aV = b6 + n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aW = b7 + C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aW
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aX = b8 + R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aX
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aY = b9 + l
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aY
	ca = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aZ = ca + j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	cb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0 = cb + k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a1 = cc + B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a2 = cd + O
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	Fn15911(m, b - -64, 64)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if base.I32_wrap_i64(s)&1 != 0 {
		goto f
	}
	ag = 0
g:
	i = l0 + base.I32_wrap_i64(int64(uint64(s)>>1)+ag)<<6
	bb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(i))) = bi
	ah = s + 1
	if ah != X {
		c = c - -64
		ai = a0
		aj = aZ
		ak = aY
		al = aU
		am = aW
		an = aV
		ao = aT
		ap = a2
		aq = a1
		ar = aX
		as = aO
		at = aS
		au = aR
		av = aQ
		aw = aP
		ax = aN
		s = ah
		goto d
	}
	goto c
a:
	return
f:
	ag = l2
	goto g
}
func Fn20015(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, V, W, a2, a3, B, a4, X, a5, e, a6, a7, Y, a8, p, a9 int32
	var q, ba, bb, Z, aa, bc, v, bd, be, ab, ac, k, C, ad, d, r int32
	var bf, bg, bh, D, ae, af, ag, bi, ah, bj, bk, ai, aj, s, E, w int32
	var h, F, bl, bm, bn, f, G, ak, al, bo, l, i, H, am, an, bp int32
	var ao, ap, aq, ar, as, at, I, au, bq, br, bs, n, J, c, K, av int32
	var L, aw, bt, ax, N, ay, az, aA, bu, aB, aC, aD, O, x, aE, y int32
	var aF, bv, bw, bx, by, aG, aH, t, bz, z, bA, aI, P, bB, bC, aJ int32
	var bD, aK, bE, bF, bG, aL, bH, aM, aN, bI, bJ, aO, bK, bL, bM, bN int32
	var aP, bO, aQ, aR, aS, aT, aU, Q, R, bP, aV, bQ, bR, bS, bT, bU int32
	var S, T, aW, o, bV, aX, u, bW, bX, bY, bZ, U, aY, b0, A int32
	var j, g, aZ, a0, a1, b1, b2, b3 int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if V == 2 {
		goto l
	}
	aj = V
m:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	if s&17 == 0 {
		goto n
	}
	E = s & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(E)
	if s&1 == 0 {
		f = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	w = E ^ 3
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(w)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = F
	if F != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if bl == 0 {
		goto j
	}
	bm = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+41)) = uint8(bm)
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = l0
	if s&8 != 0 {
		f = w
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bn != 0 {
		f = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l0
	f = w
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		u = f
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	al = ak - 1
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(bo) <= uint32(al) {
		goto d
	}
	l = G
	i = al
p:
	H = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if H != 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 4001 <= uint32(bp) {
		goto r
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(i)>>3))+12)))
	if int32(uint32(bq)>>(uint(i&7)%32))&1 != 0 {
		u = f
		goto c
	}
d:
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(ak) <= uint32(br) {
		goto s
	}
	if aj == 4 {
		goto t
	}
	aX = f | 8
u:
	u = aX
c:
	bW = u | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bX <= 0 {
		goto v
	}
	bY = Fn20013(m, l0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	U = bY
w:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aY) <= uint32(b0) {
		A = U
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY
	A = U
g:
	return A
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if W != 0 {
		A = W
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if a2 != 0 {
		goto h
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if a3 == 2 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = Fn20186(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	if X == 0 {
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a6 != 0 {
		goto i
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if a7 == 4 {
		goto y
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	a8 = *(*int32)(unsafe.Add(a, _consts[70]))
	p = 0
	a9 = m.G0
	q = a9 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ba != 0 {
		k = p
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bb == 0 {
		k = p
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		k = p
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	v = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, Z, 20, q+12)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if v == 12 {
		k = p
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if be != 0 {
		goto z
	}
	ab = v
A:
	if v != 0 {
		goto B
	}
	ac = ab
C:
	k = ac
e:
	m.G0 = q + 16
	if k == 0 {
		goto D
	}
	D = k
E:
	if D != 0 {
		ah = D
		goto F
	}
i:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aZ
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	ag = Fn20271(m, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ag == 0 {
		goto h
	}
	ah = ag
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn20033(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	return ah
h:
	ai = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(ai)
	aj = ai
	goto m
a:
	return 0
x:
	return 7
y:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1020
	*(*int32)(unsafe.Add(a, uint32(e))) = 23767432
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	goto i
z:
	ab = 1032
	goto A
B:
	ac = v
	goto C
G:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 23767432
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = B
	if r <= 0 {
		goto H
	}
	ae = r
I:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ae
	goto i
D:
	if Y != 0 {
		goto J
	}
	C = 2054
K:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+188))
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	if Y != 0 {
		goto L
	}
	r = 0
M:
	if r != 0 {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)+24))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, B, ad, d, C, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	D = bg
	goto E
J:
	C = 4126
	goto K
L:
	r = a8
	goto M
H:
	ae = 1020
	goto I
n:
	f = s
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(F)+44)) = l0
	goto j
q:
	am = base.I32_div_u_s(i, H)
	an = *(*int32)(unsafe.Add(a, uint32(l+am<<2)+12))
	if an != 0 {
		l = an
		i = i - am*H
		goto p
	}
	goto d
r:
	ao = l + 12
	ap = base.I32_rem_u_s(i, int32(125))
	aq = *(*int32)(unsafe.Add(a, uint32(ao+ap<<2)))
	if aq == 0 {
		goto d
	}
	ar = aq
	as = ap
N:
	if ar == i+1 {
		u = f
		goto c
	}
	at = as + 1
	if at != 125 {
		goto O
	}
	I = 0
P:
	au = *(*int32)(unsafe.Add(a, uint32(ao+I<<2)))
	if au != 0 {
		ar = au
		as = I
		goto N
	}
	goto d
O:
	I = at
	goto P
s:
	bs = m.G0
	n = bs - 16
	m.G0 = n
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	av = *(*int32)(unsafe.Add(a, uint32(c)+168))
	L = av - 200
	if L <= 0 {
		t = K
		goto k
	}
	aw = av - 201
	bt = base.I32_div_u_s(aw, int32(200))
	ax = (bt + 1) & 3
	if ax != 0 {
		goto Q
	}
	aD = L
	O = K
R:
	if uint32(aw) < 600 {
		t = O
		goto k
	}
	x = aD - 600
	aE = O
S:
	y = x + J
	aF = 600
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y+aF))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(y+400))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(y+200))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aG = aE + bv + bw + bx + by
	aH = 800
	if aH < x+aF {
		x = x - aH
		aE = aG
		goto S
	}
	t = aG
k:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	z = 8
	bA = bz | z
	*(*uint16)(unsafe.Add(a, uint32(l0)+28)) = uint16(bA)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = int32(uint32((P^base.I32_rotr(P, int32(16)))&-16711936)>>(uint(z)%32)) ^ base.I32_rotr(P, z)
	bB = *(*int32)(unsafe.Add(a, uint32(aI)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	aJ = m.T0[bC].(func(*base.Module, int32, int32, int32, int64) int32)(m, aI, n+z, 4, a0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aJ != 0 {
		o = aJ
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+168))
	a1 = a0 + 4
	bF = *(*int32)(unsafe.Add(a, uint32(aK)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aL = m.T0[bG].(func(*base.Module, int32, int32, int32, int64) int32)(m, aK, J, bE, a1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if aL != 0 {
		o = aL
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+68))
	b1 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	aN = 8
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = int32(uint32((t^base.I32_rotr(t, int32(16)))&-16711936)>>(uint(aN)%32)) ^ base.I32_rotr(t, aN)
	bI = *(*int32)(unsafe.Add(a, uint32(aM)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aO = m.T0[bJ].(func(*base.Module, int32, int32, int32, int64) int32)(m, aM, n+12, 4, a1+b1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if aO != 0 {
		o = aO
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bL + 1
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+168))
	b3 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = b2 + b3 + 8
	bM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aP = Fn20187(m, bM, bN)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aQ <= 0 {
		o = aP
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aS = 0
	aT = aQ
	aU = aS
	Q = 16
	R = aS
T:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+100))
	aV = bP + Q
	bQ = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if uint32(aR) <= uint32(bQ) {
		goto U
	}
	S = aT
	T = R
V:
	aW = aU + 1
	if aW < S {
		aT = S
		aU = aW
		Q = Q + 48
		R = T
		goto T
	}
	o = aP | T
f:
	m.G0 = n + 16
	if o != 0 {
		A = o
		goto g
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	u = bV
	goto c
Q:
	N = L
	ay = ax
	az = K
W:
	aA = N - 200
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N+J))))
	aB = az + bu
	aC = ay - 1
	if aC != 0 {
		N = aA
		ay = aC
		az = aB
		goto W
	}
	aD = aA
	O = aB
	goto R
U:
	bR = *(*int32)(unsafe.Add(a, uint32(aV)))
	bS = Fn20187(m, bR, aR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	S = bU
	T = bS | R
	goto V
t:
	aX = f
	goto u
v:
	U = 0
	goto w
}
func Fn20202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, ae, b, s, c, t, A, B, u, af, ag, C, ah, j, D int32
	var ai, aj, ak, al, E, am, F, an, ao, ap, aq, ar, G, H, v, I int32
	var J, as, at, au, av, w, aw, k, ax, ay, az, K, aA, L, aB, aC int32
	var aD, aE, aF, N, l, O, f, g, h, i, aG, P, aH, n, aI, aJ int32
	var aK, Q, aL, R, aM, aN, aO, aP, aQ, o, S, p, aR, T, aS, x int32
	var U, aT, y, V, W, aU, q, aV, aW, aX, X, aY, Y, aZ, a0, a1 int32
	var a2, a3, Z, aa, z, ab, d int32
	var ac, ad int64
	e = l1
	r = 0
	ae = m.G0
	b = ae - 192
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if e <= s {
		d = r
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if t != s {
		goto n
	}
	if e != 1 {
		goto o
	}
p:
	B = 1
	if uint32((t-B)&255) <= uint32(B) {
		goto q
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+130)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 1
	j = C
r:
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(j)
	D = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(D)
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if ai&3 == 1 {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 128
	ap = *(*int32)(unsafe.Add(a, _consts[72]))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, ao, 8, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	G = aq
t:
	if G == 0 {
		goto f
	}
u:
	H = 5
	v = *(*int32)(unsafe.Add(a, _consts[73]))
	switch v - 2 {
	case 0, 4, 8, 25, 44:
		d = H
		goto a
	case 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43:
		goto v
	default:
	}
	switch v - 63 {
	case 0:
		I = 3
		goto w
	default:
	case 10:
		d = H
		goto a
	}
v:
	I = 3850
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	d = I
a:
	m.G0 = b + 192
	return d
g:
	d = 0
	goto a
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(e)
	goto g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(W)
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if aU&3 == 1 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 128
	a1 = *(*int32)(unsafe.Add(a, _consts[72]))
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, a0, 8, b+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	Z = a2
y:
	if Z == 0 {
		goto d
	}
z:
	aa = 5
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	switch z - 2 {
	case 0, 4, 8, 25, 44:
		d = aa
		goto a
	case 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43:
		goto A
	default:
	}
	switch z - 63 {
	case 0:
		ab = 3
		goto B
	default:
	case 10:
		d = aa
		goto a
	}
A:
	ab = 3850
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	d = ab
	goto a
i:
	V = y
	ad = 510
	W = y + 2
	goto h
C:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aT + U
	goto d
j:
	aS = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(aS)
	x = *(*int32)(unsafe.Add(a, _consts[71]))
	if e != 2 {
		y = x
		goto i
	}
	V = x
	ad = 1
	W = x + 1
	goto h
k:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 510
	av = *(*int32)(unsafe.Add(a, _consts[71]))
	ac = base.I64_extend_i32_s(av + 2)
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	w = 1
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if aw&3 == w {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 128
	aD = *(*int32)(unsafe.Add(a, _consts[72]))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32) int32)(m, aC, 8, b+80)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	N = aE
E:
	if N != 0 {
		goto l
	}
	g = 0
	h = w
	i = r
c:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 1
	aG = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(aG)
	P = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = base.I64_extend_i32_s(P)
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if aH&3 == 1 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 128
	aO = *(*int32)(unsafe.Add(a, _consts[72]))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, aN, 8, b+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	o = aP
e:
	S = h & base.B2i32(o != 0)
	if S != 0 {
		goto G
	}
	p = g
H:
	switch p {
	case 0:
		goto C
	default:
	case 5:
		d = p
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[73]))
	if S != 0 {
		goto I
	}
	T = i
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = T
	d = p
	goto a
K:
	if j != 0 {
		goto j
	}
	goto k
m:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 1 < as {
		d = 5
		goto a
	}
	at = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+128)) = uint16(at)
	au = *(*int32)(unsafe.Add(a, _consts[71]))
	y = au
	goto i
o:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+130)) = uint16(ah)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 1
	if e != 4 {
		goto j
	}
	if s != 2 {
		goto m
	}
	j = 1
	goto r
n:
	A = 5
	if 1 < uint32(e) {
		d = A
		goto a
	}
	if uint32(t) <= 2 {
		goto p
	}
	d = A
	goto a
q:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(u)
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af + u
	ag = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ag + u
	goto g
f:
	if e != 4 {
		goto K
	}
	J = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(J)
	if j == 0 {
		goto k
	}
	goto m
s:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if aj != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_s(D + 2)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 160
	al = *(*int32)(unsafe.Add(a, _consts[72]))
	E = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, ak, 8, b+96)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if E < 0 {
		goto u
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(F)
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an + F
	G = E
	goto t
b:
	return 0
l:
	l = 0
	O = 5
	f = *(*int32)(unsafe.Add(a, _consts[73]))
	switch f - 2 {
	case 0, 4, 8, 25, 44:
		g = O
		h = l
		i = f
		goto c
	case 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43:
		goto L
	default:
	}
	switch f - 63 {
	case 0:
		goto M
	default:
	case 10:
		g = O
		h = l
		i = f
		goto c
	}
L:
	g = 3850
	h = l
	i = f
	goto c
D:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+29)))
	if ax != 0 {
		g = 0
		h = w
		i = r
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 160
	az = *(*int32)(unsafe.Add(a, _consts[72]))
	K = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ay, 8, b - -64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if K < 0 {
		goto l
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+29)) = uint8(L)
	aB = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aB + L
	N = K
	goto E
M:
	g = 3
	h = l
	i = f
	goto c
N:
	o = 1
	goto e
F:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+29)))
	if aI != 0 {
		o = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_s(P + 2)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 160
	aK = *(*int32)(unsafe.Add(a, _consts[72]))
	Q = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, aJ, 8, b+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if Q < 0 {
		goto N
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+29)) = uint8(R)
	aM = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aM + R
	o = Q
	goto e
G:
	p = 2058
	goto H
I:
	T = aR
	goto J
x:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+29)))
	if aV != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 510
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_s(V + 2)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 160
	aX = *(*int32)(unsafe.Add(a, _consts[72]))
	X = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, aW, 8, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if X < 0 {
		goto z
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+29)) = uint8(Y)
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = aZ + Y
	Z = X
	goto y
}
func Fn20590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, p, g, c, h, i, j, q, k, r, l, s, t, n int32
	var u, o, v, b int32
	d = 0
	if l0|l1 == d {
		b = d
		goto a
	}
	e = 1
	if l0 == 0 {
		b = e
		goto a
	}
	if l1 == 0 {
		b = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != p {
		b = e
		goto a
	}
	g = 0
	if f <= g {
		b = g
		goto a
	}
	c = 0
	h = d
b:
	i = l0 + c
	j = 16
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i+j))))
	k = l1 + c
	r = int32(*(*uint8)(unsafe.Add(a, uint32(k+j))))
	if q != r {
		goto c
	}
	l = 8
	s = *(*int32)(unsafe.Add(a, uint32(i+l)))
	t = *(*int32)(unsafe.Add(a, uint32(k+l)))
	n = Fn20718(m, 0, s, t, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	if n != 0 {
		b = n
		goto a
	}
	o = h + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o < v {
		c = c + 16
		h = o
		goto b
	}
	b = 0
a:
	return b
c:
	return 1
d:
	return 0
}
func Fn20621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, as, c, b, j, p, q, at, au, r, av, s, aw, t, I, J int32
	var K, L, u, v, ax, ay, N, az, aA, aB, aC, O, P, Q, R, aD int32
	var aE, aF, w, aG, aH, aI, aJ, aK, S, x, T, U, e, aL, aM, V int32
	var y, W, z, aN, A, X, aO, aP, Y, aQ, aR, Z, f, aa, g, ab int32
	var aS, ac, ad, aT, ae, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, k, af, ag, a6, a7, a8, a9, ba, bb, bc, ah, bd, be, bf, bg int32
	var ai, bh, B, bi, bj, bk, bl, bm, bn, aj, h, bo, bp, bq, br, C int32
	var bs, bt, bu, bv, d, l, bw, bx, by, D, bz, bA, ak, al, E, bB int32
	var am, bC, bD, bE, n, an, ao, ap, bF, F, bG, bH, bI, bJ, i, aq int32
	var G, bK, ar, H, bL int32
	_, _, _ = bt, bC, bH
	o = 0
	as = m.G0
	c = as - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	if l1 == o {
		goto c
	}
	if b == 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = 1
	q = j + p ^ p - p
	switch j - 19 {
	case 0:
		goto k
	default:
		ak = l3
	case 24, 25:
		goto l
	case 26, 27:
		goto m
	case 30:
		goto n
	case 31:
		goto o
	case 32, 33:
		goto p
	case 34, 35, 36, 37, 38, 39:
		f = l3
		aa = q
		goto f
	case 156:
		goto q
	}
r:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al&536870913 == 536870912 {
		goto s
	}
	if al&268435457 == 268435456 {
		goto b
	}
	ao = base.B2i32(ak != 0)
	ap = Fn20710(m, l0, l1, c+12)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bG <= F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = bJ + F*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(i))) = 17
b:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq == 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(G) {
		goto g
	}
	bK = G + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(l0+G<<2)+136)) = aq
g:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(H) {
		goto c
	}
	bL = H + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(l0+H<<2)+136)) = ar
c:
	m.G0 = c + 16
	return
o:
	if l3 != 0 {
		goto u
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	D = by - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = D
	Fn20715(m, l0, l1, l2, D)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn20608(m, b, D)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
n:
	Fn20716(m, l0, l1, l2, 14145, l3)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
p:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = Fn20710(m, l0, bh, c+12)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bj == 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+87)))
	if bl == 0 {
		goto v
	}
	h = 25704920
w:
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bo != B {
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bp != 96 {
		goto d
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	br = bq | 128
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(br)
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bs <= C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = bv + C*20
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(l)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(l)
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ab == 176 {
		goto y
	}
	ac = ab
z:
	ad = ac & 255
	if ad != 177 {
		goto A
	}
	ae = g
B:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1 < aV {
		ak = f
		goto r
	}
C:
	if f == 128 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aW&4194304 == 0 {
		goto h
	}
	aX = Fn20712(m, l0, l1, c+4, c, c+12, c+8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	k = aX
	af = aZ
	ag = a0
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn20711(m, l0, a6, a7, aa, af, ag, l2, f, int32(uint32(a8)>>10)&1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	if f != 0 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(be)+87)))
	if bf != 0 {
		goto F
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ai = bg + k*20
G:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = bd
	goto b
m:
	if j == 45 {
		goto H
	}
	Z = 54
I:
	f = 128
	aa = Z
	goto f
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if T&532480 == 0 {
		z = x
		goto i
	}
	U = T
	e = x
J:
	if U&524288 != 0 {
		goto K
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aM != 114 {
		z = e
		goto i
	}
	V = e + 12
L:
	y = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if W&532480 != 0 {
		U = W
		e = y
		goto J
	}
	z = y
i:
	aN = base.B2i32(S&255 == 46)
	if S&255 == 46 {
		goto M
	}
	A = 16
N:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	Y = 0
	if aN^base.B2i32(aP != Y) == Y {
		goto O
	}
	Fn20685(m, l0, X, l2, A)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn20685(m, l0, aJ, l2, l3)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
l:
	at = m.G0
	m.G0 = at - 32
	au = m.G0
	if au < 0 {
		goto P
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 1 < uint32((r-43)&255) {
		u = l1
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = Fn20720(m, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = Fn20720(m, aw)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if I&268435457 != 268435456 {
		goto Q
	}
R:
	if r == 44 {
		goto S
	}
	K = t
T:
	v = K
U:
	ax = m.G0
	m.G0 = ax + 32
	if l1 != v {
		goto V
	}
	N = l1 + 12
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+6)))
	if aA&64 == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+6)))
	if aC&64 != 0 {
		goto j
	}
	O = l1 + 16
	P = N
W:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(O)))
	if j == 44 {
		goto X
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = aF - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	Fn20685(m, l0, R, w, l3^16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn20621(m, l0, Q, l2, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn20608(m, b, w)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
P:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = u
	goto U
Y:
	if base.B2i32(I&536870913 != 536870912)&base.B2i32(J&268435457 != 268435456) != 0 {
		u = l1
		goto e
	}
	if r == 44 {
		goto Z
	}
	L = s
aa:
	u = L
	goto e
Q:
	J = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if J&536870913 != 536870912 {
		goto Y
	}
	goto R
S:
	K = s
	goto T
Z:
	L = t
	goto aa
V:
	Fn20621(m, l0, v, l2, l3)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		goto b
	}
a:
	return
j:
	O = N
	P = l1 + 16
	goto W
X:
	Fn20621(m, l0, R, l2, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn20621(m, l0, Q, l2, l3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
K:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	V = aL + 8
	goto L
M:
	A = 0
	goto N
O:
	Fn20621(m, l0, X, l2, A)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
H:
	Z = 53
	goto I
y:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	ac = aS
	goto z
A:
	if ad != 139 {
		goto C
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ae = aT
	goto B
h:
	a1 = Fn20710(m, l0, g, c+12)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a4 = Fn20710(m, l0, a3, c+8)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	k = 0
	af = a1
	ag = a4
	goto D
E:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+87)))
	if bb != 0 {
		goto ab
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = bc + k*20
ac:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = l2
	goto b
ab:
	ah = 25704920
	goto ac
F:
	ai = 25704920
	goto G
v:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aj = 20
	h = bm + bn*aj - aj
	goto w
x:
	bt = Fn20127(m, b, q, B, l2, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
u:
	Fn20715(m, l0, l1, l2, l2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
s:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(bB <= E) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
		bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
		n = bE + E*20
		an = 0
		*(*int32)(unsafe.Add(a, uint32(n)+16)) = an
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = an
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(n))) = 9
		goto b
	}
	am = 0
	bC = Fn20127(m, b, 9, am, l2, am)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
t:
	bH = Fn20127(m, b, 17, ap, l2, ao)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ah, ai, G, H, aj, ak, g, al, am, an, I, J, ao, ap, aq int32
	var t, K, ar, L, u, N, v, i, w, as, O, P, at, au, c, av int32
	var x, aw, ax, y, j, ay, az, aA, aB, aC, e, Q, aD, aE, aF, R int32
	var aG, aH, S, k, l, aI, aJ, n, T, U, h, aK, aL, o, V, aM int32
	var aN, aO, aP, W, aQ, aR, aS, p, aT, aU, aV, aW, q, r, aX, z int32
	var A, B, X, aY, aZ, Y, a0, a1, Z, a2, a3, a4, a5, aa, ab, a6 int32
	var ac, ad, C, D, E, ae, a7, a8, af, d, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, s, bn, bo, bp, bq, ag, br, b int32
	var f, bs int32
	var bt, bu int64
	_, _, _ = ap, aA, aE
	F = 0
	ah = m.G0
	m.G0 = ah - 32
	ai = m.G0
	if ai < F {
		goto m
	}
	if l2 != 0 {
		goto n
	}
	G = 0
o:
	if G == 0 {
		goto p
	}
	if l0 == 0 {
		goto j
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aj != 157 {
		goto j
	}
	ak = m.G0
	g = ak - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if al == 157 {
		goto q
	}
r:
	I = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J)+34)))
	if ao&128 != 0 {
		n = I
		goto g
	}
	ap = Fn20154(m, J, l2, 1, 65, g+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t == 0 {
		n = I
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(K)+220))
	L = 1
	u = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if 31 < u {
		goto s
	}
	N = L << (uint(u-L) % 32)
t:
	*(*int32)(unsafe.Add(a, uint32(K)+220)) = ar | N
	v = 2
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if w == i {
		k = i
		l = v
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)+100))
	O = as + u*40
	P = O - 24
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if at&1 != 0 {
		k = i
		l = v
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	c = Fn19999(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if c == 0 {
		k = i
		l = v
		goto h
	}
	x = O - 40
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aw&144 != 0 {
		goto u
	}
v:
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	bt = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bu
	j = y & -4097
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(j)
	if y&18 == 0 {
		e = j
		goto k
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if ay&32 != 0 {
		e = j
		goto k
	}
	az = j | 16384
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(az)
	aA = Fn20060(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	e = aC
k:
	if int64(1)<<(uint(base.I64_extend_i32_u(e))%64)&1125899907104772 == 0 {
		goto f
	}
	Q = 514
	if e&Q == Q {
		goto w
	}
	if e&1 != 0 {
		goto f
	}
x:
	aE = Fn19937(m, c, 1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
f:
	R = 0
	aG = Fn20314(m, c, t, R)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		goto y
	}
	S = R
z:
	k = c
	l = S
h:
	Fn20047(m, t)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	Fn20047(m, k)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	n = l
g:
	m.G0 = g + 16
	f = n
e:
	bs = m.G0
	m.G0 = bs + 32
	return f
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	G = l1
	goto o
p:
	if l1 != l2 {
		goto A
	}
	H = 0
B:
	f = H
	goto e
A:
	H = 2
	goto B
j:
	T = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = T | U
	if h&2048 != 0 {
		goto C
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if base.B2i32(o != 72)&base.B2i32(o == V) == 0 {
		goto D
	}
	q = o
E:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto d
	}
	switch q - 114 {
	case 0:
		goto F
	case 1, 2, 3, 4, 5, 6, 7:
		goto G
	case 8:
		b = 0
		goto a
	default:
	}
	switch q - 169 {
	case 0, 3:
		goto H
	default:
	}
G:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto d
	}
	switch q - 168 {
	case 0, 2:
		goto d
	default:
	}
	a6 = Fn28015(m, r, ab)
	a = m.M
	if a6 == 0 {
		goto d
	}
i:
	b = 2
a:
	f = b
	goto e
q:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+32)))
	if am == an {
		n = F
		goto g
	}
	goto r
b:
	return 0
s:
	N = -2147483648
	goto t
u:
	Fn19989(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto v
w:
	if e&1 != 0 {
		goto f
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aD != 1 {
		goto x
	}
	goto f
y:
	S = 2
	goto z
c:
	f = 0
	goto e
d:
	d = 2
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if (a9^ba)&1028 != 0 {
		b = d
		goto a
	}
	if h&65536 != 0 {
		goto c
	}
	if h&4096 != 0 {
		b = d
		goto a
	}
	if h&32 == 0 {
		goto I
	}
J:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	bh = Fn20718(m, l0, bf, bg, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh != 0 {
		b = d
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	bl = Fn20590(m, bj, bk, l3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if bl != 0 {
		b = d
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s == 118 {
		goto c
	}
	if s == 171 {
		goto c
	}
	if h&16384 != 0 {
		goto c
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+32)))
	if bn != bo {
		b = d
		goto a
	}
	if s == 175 {
		goto K
	}
l:
	if s == 50 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if ag == l3 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if ag != br {
		b = d
		goto a
	}
	goto c
F:
	ac = 2
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ad == 0 {
		b = ac
		goto a
	}
	C = r
	D = ad
L:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if E == ae {
		goto M
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[74]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[74]))))
	if a7 != a8 {
		b = ac
		goto a
	}
N:
	af = 1
	C = C + af
	D = D + af
	goto L
C:
	if T&U&2048 == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aK == aL {
		goto c
	}
	goto i
D:
	if o == 114 {
		goto O
	}
	W = V
P:
	if W&255 != 114 {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aR = Fn20718(m, l0, l1, aQ, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if !(2 <= uint32(aR)) {
		f = 1
		goto e
	}
Q:
	p = 2
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aT != 170 {
		b = p
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aU != 168 {
		b = p
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if 0 <= aV {
		b = p
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if aW != l3 {
		b = p
		goto a
	}
	q = 170
	goto E
O:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = Fn20718(m, l0, aM, l2, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if !(uint32(aN) < 2) {
		aP = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
		W = aP
		goto P
	}
	f = 1
	goto e
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = r
	A = aX
R:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == X {
		goto S
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[74]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[74]))))
	if aY != aZ {
		goto i
	}
T:
	aa = 1
	z = z + aa
	A = A + aa
	goto R
U:
	Y = 2
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = a1 & 16777216
	if a0&1 != int32(uint32(Z)>>24) {
		b = Y
		goto a
	}
	if Z == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	a4 = Fn20725(m, l0, a2, a3, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if a4 == 0 {
		goto d
	}
	b = Y
	goto a
S:
	if B == 0 {
		goto U
	}
	goto T
M:
	if E != 0 {
		goto N
	}
	goto d
I:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bd = Fn20718(m, l0, bb, bc, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd != 0 {
		b = d
		goto a
	}
	goto J
K:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if bp != bq {
		b = d
		goto a
	}
	goto l
	goto l
}
func Fn20725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, d, z, A, B, e, C, D, E, f, F, b int32
	c = 1
	if l1 == 0 {
		b = c
		goto a
	}
	if l2 == 0 {
		b = c
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if g != h {
		b = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if i != j {
		b = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	if k != l {
		b = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if n != o {
		b = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	r = Fn20718(m, l0, p, q, -1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	v = Fn20718(m, l0, t, u, -1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v != 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	d = Fn20590(m, x, y, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if d != 0 {
		b = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	e = Fn20590(m, A, B, -1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if e != 0 {
		b = e
		goto a
	}
	if l3 != 0 {
		goto d
	}
c:
	b = 0
a:
	return b
b:
	return 0
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	f = Fn20718(m, l0, D, E, -1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if f != 0 {
		b = f
		goto a
	}
	goto c
	goto c
}
func Fn20764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, I, b, q, k, j, r, s, t, J, f, u, K, v, L, w int32
	var x, N, O, P, e, c, g, y, l, z, Q, R, S, T, U, A int32
	var B, V, n, o, W, X, C, Y, D, Z, h, aa, E, F, ab, ac int32
	var p, ad, G, ae, H, af, ag, ah, ai, aj, d, ak, al, am int32
	i = 0
	I = m.G0
	b = I - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q != 139 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(H)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	aj = Fn20764(m, b, ai, b+44, b+40, b+36)
	a = m.M
	d = aj
a:
	if l2 != 0 {
		goto f
	}
g:
	m.G0 = b + 48
	return d
e:
	if q != 168 {
		d = i
		goto a
	}
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	j = l0
	r = i
h:
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 0 < t {
		goto i
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = L
	c = 0
	g = r
c:
	if c != 0 {
		goto k
	}
	y = e
l:
	if y != 0 {
		j = e
		r = g
		goto h
	}
	l = 0
	if c == l {
		d = l
		goto a
	}
	if g != 0 {
		goto m
	}
	if 0 <= k {
		B = k
		goto d
	}
	A = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if 0 <= A {
		B = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8890828
	h = 9061526
b:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E == 0 {
		d = h
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if F == 0 {
		d = h
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	p = ac + 12
n:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	G = p + 16
	if F != ad {
		p = G
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G-28)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae
	d = h
	goto a
o:
	w = *(*int32)(unsafe.Add(a, uint32(f-36)))
	x = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f-31))))
	if N&4 == x {
		e = j
		c = w
		g = x
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	e = j
	c = w
	g = P
	goto c
i:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = s + 52
	u = t
p:
	K = *(*int32)(unsafe.Add(a, uint32(f-28)))
	if K == J {
		goto o
	}
	v = u - 1
	if v != 0 {
		f = f + 48
		u = v
		goto p
	}
	goto j
k:
	y = 0
	goto l
m:
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if Q <= k {
		d = l
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	T = *(*int32)(unsafe.Add(a, uint32(z+k<<4+8)))
	U = Fn20764(m, b, T, b+44, b+40, b+36)
	a = m.M
	d = U
	goto a
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = V + B*12
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+10)))
	if W&4 != 0 {
		goto q
	}
	C = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	D = int32(uint32(Y) >> 4)
	if D == C {
		h = C
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[75])))
	h = Z
	goto b
q:
	X = Fn28022(m, o)
	a = m.M
	h = X + o + 1
	goto b
f:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l3))) = al
	am = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l4))) = am
	goto g
}
func Fn21592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, bF, b, ai, bG, aj, bH, ak, al, am, bI, an, bJ, o, ao, bK int32
	var h, bL, ap, bM, bN, bO, aq, bP, bQ, ar, bR, bS, as, bT, bU, at int32
	var bV, bW, p, bX, au, bY, q, i, bZ, b0, r, b1, j, av, s, aw int32
	var l, ax, b2, t, B, b3, ay, u, C, G, H, az, I, J, K, L int32
	var N, b4, aA, aB, aC, O, aD, aE, aF, v, b5, b6, aG, b7, aH, aI int32
	var b8, aJ, b9, aK, ca, c, cb, cc, aL, cd, ce, aM, aN, cf, aO, cg int32
	var aP, aQ, ch, aR, f, d, w, ci, x, aS, P, Q, aT, cj, ck, cl int32
	var aU, aV, aW, aX, cm, R, y, D, aY, S, T, aZ, cn, co, cp, a0 int32
	var a1, a2, a3, cq, U, cr, cs, ct, V, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, a4, z, a5, A, a6, W, X, a7, cD, cE, cF, a8, a9, ba int32
	var bb, cG, Y, cH, e, cI, cJ, cK, cL, cM, cN, cO, cP, bc, cQ, cR int32
	var bd, cS, cT, cU, cV, cW, E, be, bf, bg, cX, bh, bi, bj, cY, cZ int32
	var Z, bk, bl, c0, aa, ab, bm, c1, bn, ac, bo, c2, c3, bp, c4, c5 int32
	var bq, c6, c7, c8, c9, da, db, dc, n, F, br, bs, bt, dd, bu, bv int32
	var bw, de, df, ad, bx, by, dg, ae, af, bz, dh, bA, ag, ah, di, dj int32
	var dk, dl, bB, dm, dn, do, bC, dp, dq, dr, bD, ds, dt, du, dv, dw int32
	var g int32
	var bE int64
	k = 0
	bF = m.G0
	b = bF - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	ai = 1
	if l2 == ai {
		q = ai
		i = k
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+1584))
	*(*int32)(unsafe.Add(a, uint32(l0)+1584)) = bG + 1
	switch l2 - 2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		q = l2
		i = k
	}
g:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	switch bZ - 401 {
	case 0, 6:
		C = k
		goto G
	default:
	}
	r = 0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if 25 < uint32((b1&223-65)&255) {
		u = r
		goto h
	}
	j = 2
H:
	av = l1 + j
	s = int32(*(*uint8)(unsafe.Add(a, uint32(av-1))))
	if s == 0 {
		u = r
		goto h
	}
	if uint32((s-48)&255) < 10 {
		goto n
	}
	if uint32((s&-33-65)&255) < 26 {
		goto n
	}
	aw = s - 43
	if 3 < uint32(aw) {
		goto o
	}
	if aw == 1 {
		goto o
	}
n:
	if j != 40 {
		goto I
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	t = 40
	B = b2
k:
	if B != 58 {
		u = r
		goto h
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t)+1)))
	if r&base.B2i32(b3 != 47) != 0 {
		goto J
	}
	ay = t
K:
	u = ay
h:
	C = base.B2i32(u != 0)
G:
	G = l0 + 1904
	H = *(*int32)(unsafe.Add(a, uint32(l0)+1904))
	az = 1
	switch q - az {
	case 0:
		aA = 8
		aB = 0
		aC = H
		O = G
		aD = i
		aE = az
		aF = C
		goto L
	default:
		I = H
		J = G
		K = i
		L = 2048
		N = C
	case 2:
		goto M
	}
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+1033))
	aA = int32(uint32(b4)>>4)&16 | L
	aB = 1
	aC = I
	O = J
	aD = K
	aE = 0
	aF = N
L:
	v = Fn22019(m, aC, 0, l1, aA)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if v != 0 {
		goto N
	}
	c = Fn22014(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if c == 0 {
		goto O
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0+1920)+4))
	aL = Fn22019(m, c, 0, cc, 2176)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if aL == 0 {
		goto P
	}
	aO = aL
Q:
	Fn22015(m, c)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aP = 3
	aQ = aO - 5
	if uint32(aQ) <= uint32(aP) {
		goto R
	}
	aR = aP
S:
	g = aR
c:
	m.G0 = b + 48
	return g
E:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+1904))
	I = b0
	J = l0 + 1904
	K = k
	L = 2048
	N = k
	goto p
l:
	g = 27
	goto c
F:
	aj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1004)))
	if aj == -1 {
		goto T
	}
	ak = 1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2072)))
	if aj <= al {
		q = ak
		i = ak
		goto g
	}
	am = al
U:
	bI = am + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2072)) = uint16(bI)
	an = 3
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bJ&2 == 0 {
		goto V
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	ao = l0 + 1932
	Fn21529(m, ao)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	h = Fn22014(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if h == 0 {
		goto l
	}
	ap = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l0+1920)+4))
	bN = Fn22019(m, h, ap, bM, ap)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		p = o
		goto i
	}
	aq = 0
	bP = Fn22019(m, h, 9, aq, aq)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		p = o
		goto i
	}
	ar = 0
	bR = Fn22019(m, h, 2, ar, ar)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		p = o
		goto i
	}
	as = 0
	bT = Fn22019(m, h, 3, as, as)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		p = o
		goto i
	}
	at = 0
	bV = Fn22017(m, h, at, b+40, at)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	p = base.B2i32(bV == 0)
i:
	Fn22015(m, h)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if p == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if au == 0 {
		goto l
	}
	Fn21530(m, ao, au, 14641)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	q = an
	i = 0
	goto g
T:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2072)))
	am = bH
	goto U
V:
	q = an
	i = 0
	goto g
a:
	return 0
o:
	t = j - 1
	B = s
	goto k
I:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if l == 0 {
		u = r
		goto h
	}
	if uint32((l-48)&255) < 10 {
		goto q
	}
	if uint32((l&-33-65)&255) < 26 {
		goto q
	}
	ax = l - 43
	if 3 < uint32(ax) {
		t = j
		B = l
		goto k
	}
	if ax == 1 {
		t = j
		B = l
		goto k
	}
q:
	j = j + 2
	goto H
J:
	ay = 0
	goto K
M:
	I = H
	J = G
	K = i
	L = 2176
	N = C
	goto p
m:
	if aE != 0 {
		goto W
	}
	if aF != 0 {
		goto X
	}
Y:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn21530(m, l0+1920, cO, 14641)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	bc = Fn21845(m, l0+120, l0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cR&8 == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bd != 0 {
		goto Z
	}
aa:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cT
	Fn21517(m, l0, 9266563, b+16)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
r:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1028)))
	if cV != 3 {
		goto e
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2078)))
	if cW&4 != 0 {
		goto e
	}
	E = l0 + 780
	be = 28
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(E)+62)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[76]))))
	bi = bh & be
	bj = *(*int32)(unsafe.Add(a, uint32(bg+bi<<2)))
	if bj == bf {
		goto ab
	}
	cY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Z = bi
	bk = bj
	bl = bf
ac:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+cY))))
	if c0 == be {
		ac = bk
		goto s
	}
	aa = 0
	ab = (Z + 1) & bh
	bm = *(*int32)(unsafe.Add(a, uint32(bg+ab<<2)))
	if bm == aa {
		ac = aa
		goto s
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+cZ))))
	bn = bl + 1
	if uint32(bn&255) <= uint32(c1) {
		Z = ab
		bk = bm
		bl = bn
		goto ac
	}
	ac = aa
s:
	bo = ac
ad:
	if bo == 0 {
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = c2 | 262144
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if c3&8 == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bp != 0 {
		goto ae
	}
af:
	Fn21517(m, l0, 8444155, 0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
e:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	switch bq - 301 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
	}
f:
	if bc != 0 {
		g = bc
		goto c
	}
aj:
	Fn21769(m, l0, 10)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = bE
	*(*int64)(unsafe.Add(a, uint32(l0)+1088)) = bE
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	dw = dv & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(dw)
ak:
	g = 0
	goto c
N:
	if (aB^-1)&base.B2i32(v != 7) == 0 {
		goto al
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[77]))
	aK = m.T0[b9].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK
	if aK != 0 {
		goto m
	}
	g = 27
	goto c
al:
	if uint32(v) <= 32 {
		goto am
	}
	aG = 8641268
an:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	Fn21514(m, l0, 8575900, b+32)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aH = 3
	aI = v - 5
	if uint32(aI) <= uint32(aH) {
		goto ao
	}
	aJ = aH
ap:
	g = aJ
	goto c
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[78])))
	aG = b6
	goto an
ao:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[79]))))
	aJ = b8
	goto ap
O:
	g = 27
	goto c
aq:
	f = *(*int32)(unsafe.Add(a, uint32(O)))
	d = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == d {
		e = d
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ci == 0 {
		e = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x != 0 {
		goto ar
	}
as:
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if y != 0 {
		goto at
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	if cH&1 != 0 {
		e = d
		goto b
	}
au:
	e = 1
b:
	Fn22015(m, c)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
	Fn22038(m, l0+1592)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto m
P:
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	aM = 0
	aN = Fn22017(m, ce, aM, b+44, aM)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aN == 0 {
		goto aq
	}
	aO = aN
	goto Q
R:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[79]))))
	aR = ch
	goto S
ar:
	if w == 0 {
		goto t
	}
	if x == 0 {
		goto t
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aS != 0 {
		goto av
	}
	aX = x
aw:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	R = base.B2i32(cm == 0)
u:
	if R == 0 {
		e = d
		goto b
	}
	goto as
t:
	R = base.B2i32(w|x == 0)
	goto u
av:
	P = w + 1
	Q = x
	aT = aS
ax:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[80]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[80]))))
	if cj != cl {
		goto ay
	}
	aU = 1
	aV = Q + aU
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aW != 0 {
		P = P + aU
		Q = aV
		aT = aW
		goto ax
	}
	aX = aV
	goto aw
ay:
	R = 0
	goto u
at:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D == 0 {
		goto v
	}
	if y == 0 {
		goto v
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aY != 0 {
		goto az
	}
	a3 = y
aA:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	U = base.B2i32(cq == 0)
w:
	if U == 0 {
		e = d
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if (cr^cs)&1 != 0 {
		goto aB
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+36)))
	if cB != cC {
		e = d
		goto b
	}
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a4 != 0 {
		goto aC
	}
	z = 9357320
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a5 != 0 {
		goto aE
	}
	A = 9357320
aF:
	if z == 0 {
		goto y
	}
	if A == 0 {
		goto y
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if a6 != 0 {
		goto aG
	}
	bb = A
aH:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	Y = base.B2i32(cG == 0)
z:
	if Y != 0 {
		goto au
	}
	e = d
	goto b
v:
	U = base.B2i32(D|y == 0)
	goto w
az:
	S = D + 1
	T = y
	aZ = aY
aI:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[80]))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[80]))))
	if cn != cp {
		goto aJ
	}
	a0 = 1
	a1 = T + a0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if a2 != 0 {
		S = S + a0
		T = a1
		aZ = a2
		goto aI
	}
	a3 = a1
	goto aA
aJ:
	U = 0
	goto w
aB:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	V = Fn21833(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if V == 0 {
		e = d
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if cv&1 != 0 {
		goto aK
	}
aL:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(f)+38)))
	if cy&1 == 0 {
		goto x
	}
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+36)))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(V)+28)))
	if cz == cA {
		goto x
	}
	e = d
	goto b
aK:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+36)))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(V)+28)))
	if cw != cx {
		e = d
		goto b
	}
	goto aL
aC:
	z = a4
	goto aD
aE:
	A = a5
	goto aF
y:
	Y = base.B2i32(z|A == 0)
	goto z
aG:
	W = z + 1
	X = A
	a7 = a6
aM:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[80]))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[80]))))
	if cD != cF {
		goto aN
	}
	a8 = 1
	a9 = X + a8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ba != 0 {
		W = W + a8
		X = a9
		a7 = ba
		goto aM
	}
	bb = a9
	goto aH
aN:
	Y = 0
	goto z
W:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+2228)) = cK
	if aD == 0 {
		goto ak
	}
	cL = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1004)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	Fn21514(m, l0, 8896340, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	g = 47
	goto c
X:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = cN & -33
	goto Y
Z:
	cS = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if cS <= 0 {
		goto r
	}
	goto aa
ab:
	bo = 0
	goto ad
ae:
	c4 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if c4 <= 0 {
		goto e
	}
	goto af
j:
	dc = m.G0
	n = dc - 32
	m.G0 = n
	F = l0 + 780
	br = 28
	bs = 0
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(F)+62)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[76]))))
	bv = bu & br
	bw = *(*int32)(unsafe.Add(a, uint32(bt+bv<<2)))
	if bw == bs {
		goto aO
	}
	de = *(*int32)(unsafe.Add(a, uint32(F)+4))
	df = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ad = bv
	bx = bw
	by = bs
aP:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ad+de))))
	if dg == br {
		ag = bx
		goto A
	}
	ae = 0
	af = (ad + 1) & bu
	bz = *(*int32)(unsafe.Add(a, uint32(bt+af<<2)))
	if bz == ae {
		ag = ae
		goto A
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(af+df))))
	bA = by + 1
	if uint32(bA&255) <= uint32(dh) {
		ad = af
		bx = bz
		by = bA
		goto aP
	}
	ag = ae
A:
	ah = ag
aQ:
	if ah == 0 {
		goto aR
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1028)))
	switch dk - 2 {
	case 0:
		goto B
	case 1:
		goto d
	default:
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if dl&8 == 0 {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bB != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ah
	Fn21517(m, l0, 9029767, n+16)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
d:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2075)) = uint8(bD)
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	dt = ds&65407 | bD
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(dt)
	m.G0 = n + 32
	goto aj
ai:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if 2 < uint32((da-1)&255) {
		goto j
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1036)))
	if db&1 == 0 {
		goto j
	}
	goto f
ah:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if 2 < uint32((c8-1)&255) {
		goto f
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1035)))
	if c9&128 != 0 {
		goto f
	}
	goto j
ag:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if 2 < uint32((c6-1)&255) {
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1035)))
	if c7&64 == 0 {
		goto j
	}
	goto f
B:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if do&8 == 0 {
		goto C
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if bC != 0 {
		goto aU
	}
D:
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	Fn21517(m, l0, 8799836, n)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
C:
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = dr | 262144
	goto d
aO:
	ah = 0
	goto aQ
aR:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	if di == 0 {
		goto d
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1028)))
	if dj != 2 {
		goto d
	}
	goto B
aS:
	dm = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if dm <= 0 {
		goto d
	}
	goto aT
aU:
	dp = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if dp <= 0 {
		goto C
	}
	goto D
	goto D
}
func Fn22757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a7, r, a8, a9, h, s, b, j, u, ba, t, bb, v, O, bc, bd int32
	var P, n, Q, w, R, be, bf, x, S, bg, y, bh, z, A, T, U int32
	var bi, bj, o, bk, bl, B, V, bm, bn, k, W, X, bo, bp, Y, Z int32
	var C, aa, ab, c, D, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, d, i, E, bq int32
	var e, p, F, az, aA, aB, G, aC, l, aD, aE, aF, br, H, I, J int32
	var K, aG, q, aH, L, aI, aJ, f, g, bs, bt, aK, aL, aM, N, aN int32
	var aO, aP, bu, bv, aQ, aR, aS, bw, bx, aT, aU, aV, aW, aX, by, bz int32
	var aY, aZ, bA, bB, a0, a1, a2, a3, bC, bD, a4, a5, bE, bF, bG, a6 int32
	a7 = m.G0
	r = a7 - 480
	m.G0 = r
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	s = 0
	for {
		b = s + r
		j = s + a9
		u = -64
		ba = *(*int32)(unsafe.Add(a, uint32(j-u)))
		t = 32
		bb = int32(*(*int16)(unsafe.Add(a, uint32(h+t))))
		v = ba * bb
		O = 128
		bc = *(*int32)(unsafe.Add(a, uint32(j+O)))
		bd = int32(*(*int16)(unsafe.Add(a, uint32(h-u))))
		P = bc * bd
		n = v - P
		Q = n * 374
		w = P + v
		R = w * 10958
		be = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		bf = *(*int32)(unsafe.Add(a, uint32(j)))
		x = be*bf<<13 | 1024
		S = 192
		bg = *(*int32)(unsafe.Add(a, uint32(j+S)))
		y = 96
		bh = int32(*(*int16)(unsafe.Add(a, uint32(h+y))))
		z = bg * bh
		A = x + z*9373
		T = Q + R + A
		U = 224
		bi = *(*int32)(unsafe.Add(a, uint32(j+U)))
		bj = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		o = bi * bj
		bk = *(*int32)(unsafe.Add(a, uint32(j+y)))
		bl = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		B = bk * bl
		V = B * -11018
		bm = *(*int32)(unsafe.Add(a, uint32(j+t)))
		bn = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		k = bm * bn
		W = k - o
		X = 160
		bo = *(*int32)(unsafe.Add(a, uint32(j+X)))
		bp = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		Y = bo * bp
		Z = 10033
		C = Y * Z
		aa = W*11522 + C
		ab = o*20131 - V + aa
		c = 11
		*(*int32)(unsafe.Add(a, uint32(b+448))) = (T - ab) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b))) = (T + ab) >> (uint(c) % 32)
		D = z*-3580 + x
		ac = n * 2896
		ad = w * 6476
		ae = D + (ac + ad)
		af = B - o
		ag = (af + k) * 6810
		ah = ag + k*4209
		*(*int32)(unsafe.Add(a, uint32(b+416))) = (ae - ah) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+t))) = (ae + ah) >> (uint(c) % 32)
		ai = (W - Y) * Z
		aj = z*-11586 + x
		ak = aj + n*5792
		*(*int32)(unsafe.Add(a, uint32(b-u))) = (ai + ak) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+384))) = (ak - ai) >> (uint(c) % 32)
		al = B * -6810
		am = (k + o) * 4712
		an = al + k*3897 - C + am
		ao = v * 11795
		ap = ao - R + Q + D
		*(*int32)(unsafe.Add(a, uint32(b+y))) = (an + ap) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+352))) = (ap - an) >> (uint(c) % 32)
		aq = ag + af*-17828
		ar = A - ad + ac
		*(*int32)(unsafe.Add(a, uint32(b+O))) = (aq + ar) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+320))) = (ar - aq) >> (uint(c) % 32)
		as = C + V + o*-7121 + am
		at = n * -3271
		au = w * 4482
		av = at - au + A
		*(*int32)(unsafe.Add(a, uint32(b+X))) = (as + av) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+288))) = (av - as) >> (uint(c) % 32)
		aw = al + k*-9113 + aa
		ax = au - ao + at + D
		*(*int32)(unsafe.Add(a, uint32(b+S))) = (aw + ax) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+256))) = (ax - aw) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+U))) = (aj + n*-11584) >> (uint(c) % 32)
		ay = s + 4
		if ay != t {
			h = h + 2
			s = ay
			continue
		}
		break
		break
	}
	d = a8 + 128
	i = r
	E = 0
	for {
		bq = *(*int32)(unsafe.Add(a, uint32(l3+E)))
		e = bq + l4
		p = *(*int32)(unsafe.Add(a, uint32(i+28)))
		F = *(*int32)(unsafe.Add(a, uint32(i+12)))
		az = F * -11018
		aA = *(*int32)(unsafe.Add(a, uint32(i+20)))
		aB = 10033
		G = aA * aB
		aC = 4
		l = *(*int32)(unsafe.Add(a, uint32(i+aC)))
		aD = l - p
		aE = G + aD*11522
		aF = p*20131 - az + aE
		br = *(*int32)(unsafe.Add(a, uint32(i)))
		H = br<<13 + 131072
		I = *(*int32)(unsafe.Add(a, uint32(i+24)))
		J = H + I*9373
		K = *(*int32)(unsafe.Add(a, uint32(i+8)))
		aG = *(*int32)(unsafe.Add(a, uint32(i+16)))
		q = K - aG
		aH = q * 374
		L = aG + K
		aI = L * 10958
		aJ = J + (aH + aI)
		f = 18
		g = 1023
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aF+aJ)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bs)
		bt = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aJ-aF)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(bt)
		aK = F - p
		aL = (l + aK) * 6810
		aM = aL + l*4209
		N = I*-3580 + H
		aN = q * 2896
		aO = L * 6476
		aP = N + (aN + aO)
		bu = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aM+aP)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bu)
		bv = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aP-aM)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(bv)
		aQ = (aD - aA) * aB
		aR = I*-11586 + H
		aS = aR + q*5792
		bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aQ+aS)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bw)
		bx = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aS-aQ)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bx)
		aT = (l + p) * 4712
		aU = F * -6810
		aV = aT + (aU + l*3897 - G)
		aW = K * 11795
		aX = aW - aI + aH + N
		by = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aV+aX)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(by)
		bz = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aX-aV)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bz)
		aY = aL + aK*-17828
		aZ = J - aO + aN
		bA = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aY+aZ)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bA)
		bB = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aZ-aY)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(bB)
		a0 = G + az + p*-7121 + aT
		a1 = q * -3271
		a2 = L * 4482
		a3 = a1 - a2 + J
		bC = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(a0+a3)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(bC)
		bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(a3-a0)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(bD)
		a4 = aU + l*-9113 + aE
		a5 = a2 - aW + a1 + N
		bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(a4+a5)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bE)
		bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(a5-a4)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bF)
		bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aR+q*268423872)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bG)
		a6 = E + aC
		if a6 != 60 {
			i = i + 32
			E = a6
			continue
		}
		break
		break
	}
	m.G0 = r + 480
	return
}
func Fn22768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aX, w, aY, aZ, a0, a1, I, j, c, a2, h, x, d, k, J, a3 int32
	var D, a4, K, L, a5, E, a6, N, F, O, a7, y, a8, l, a9, ba int32
	var z, A, P, Q, bb, bc, o, bd, be, s, R, S, bf, bg, p, T int32
	var U, bh, bi, t, V, W, X, Y, e, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, i, G, bj, f int32
	var q, as, u, at, r, au, v, av, aw, ax, ay, az, b, aA, H, aB int32
	var n, B, bk, C, aC, aD, g, bl, bm, aE, aF, aG, aH, aI, aJ, bn int32
	var bo, aK, aL, aM, bp, bq, aN, aO, aP, aQ, br, bs, aR, aS, aT, bt int32
	var bu, aU, aV, bv, bw, bx, aW int32
	aX = m.G0
	w = aX - 416
	m.G0 = w
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+124))
	if a0 == 8 {
		a1 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if a1 == 12 {
			I = 16
		} else {
			I = 1
		}
		j = I
	} else {
		j = 1
	}
	c = aY + 4096
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	x = 0
	for {
		d = x + w
		k = x + a2
		J = 192
		a3 = *(*int32)(unsafe.Add(a, uint32(k+J)))
		D = 96
		a4 = int32(*(*int16)(unsafe.Add(a, uint32(h+D))))
		K = a3 * (j * a4)
		L = 128
		a5 = *(*int32)(unsafe.Add(a, uint32(k+L)))
		E = -64
		a6 = int32(*(*int16)(unsafe.Add(a, uint32(h-E))))
		N = a5 * (j * a6)
		F = K + N
		O = F * 9465
		a7 = *(*int32)(unsafe.Add(a, uint32(k-E)))
		y = 32
		a8 = int32(*(*int16)(unsafe.Add(a, uint32(h+y))))
		l = a7 * (j * a8)
		a9 = *(*int32)(unsafe.Add(a, uint32(k)))
		ba = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		z = a9*(j<<13*ba) | 2048
		A = N - K
		P = z + A*793
		Q = O + l*11249 + P
		bb = *(*int32)(unsafe.Add(a, uint32(k+D)))
		bc = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		o = bb * (j * bc)
		bd = *(*int32)(unsafe.Add(a, uint32(k+y)))
		be = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		s = bd * (j * be)
		R = (o + s) * 10832
		S = 160
		bf = *(*int32)(unsafe.Add(a, uint32(k+S)))
		bg = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		p = bf * (j * bg)
		T = (p + s) * 9534
		U = 224
		bh = *(*int32)(unsafe.Add(a, uint32(k+U)))
		bi = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		t = bh * (j * bi)
		V = t + s
		W = 7682
		X = V * W
		Y = R + s*-16549 + T + X
		e = 12
		*(*int32)(unsafe.Add(a, uint32(d+384))) = (Q - Y) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (Q + Y) >> (uint(e) % 32)
		Z = A*3989 + z
		aa = F * 2592
		ab = Z + (l*8672 - aa)
		ac = (t + o) * -9534
		ad = (o + p) * -2773
		ae = ac + (R + o*6859 + ad)
		*(*int32)(unsafe.Add(a, uint32(d+352))) = (ab - ae) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+y))) = (ab + ae) >> (uint(e) % 32)
		af = (t + p) * -5384
		ag = ad + p*-12879 + T + af
		ah = l*4108 - O + P
		*(*int32)(unsafe.Add(a, uint32(d-E))) = (ag + ah) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+320))) = (ah - ag) >> (uint(e) % 32)
		ai = ac + t*18068 + X + af
		aj = A*-7678 + z
		ak = F * 3570
		al = aj + (l*-1396 - ak)
		*(*int32)(unsafe.Add(a, uint32(d+D))) = (ai + al) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+288))) = (al - ai) >> (uint(e) % 32)
		am = V*2773 + (p-o)*W
		an = am + s*2611 + o*-3818
		ao = ak + l*-6581 + aj
		*(*int32)(unsafe.Add(a, uint32(d+L))) = (an + ao) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+256))) = (ao - an) >> (uint(e) % 32)
		ap = am + p*3150 + t*-14273
		aq = aa + l*-10258 + Z
		*(*int32)(unsafe.Add(a, uint32(d+S))) = (ap + aq) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+U))) = (aq - ap) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+J))) = ((A-l)*11585 + z) >> (uint(e) % 32)
		ar = x + 4
		if ar != y {
			h = h + 2
			x = ar
			continue
		}
		break
		break
	}
	i = w
	G = 0
	for {
		bj = *(*int32)(unsafe.Add(a, uint32(l3+G)))
		f = bj + l4<<1
		q = *(*int32)(unsafe.Add(a, uint32(i+12)))
		as = 4
		u = *(*int32)(unsafe.Add(a, uint32(i+as)))
		at = (q + u) * 10832
		r = *(*int32)(unsafe.Add(a, uint32(i+20)))
		au = (r + u) * 9534
		v = *(*int32)(unsafe.Add(a, uint32(i+28)))
		av = v + u
		aw = 7682
		ax = av * aw
		ay = at + u*-16549 + au + ax
		az = *(*int32)(unsafe.Add(a, uint32(i+24)))
		b = 16
		aA = *(*int32)(unsafe.Add(a, uint32(i+b)))
		H = az + aA
		aB = H * 9465
		n = *(*int32)(unsafe.Add(a, uint32(i+8)))
		B = aA - az
		bk = *(*int32)(unsafe.Add(a, uint32(i)))
		C = bk<<13 + 65536
		aC = B*793 + C
		aD = aB + n*11249 + aC
		g = 32766
		bl = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(ay+aD)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bl)
		bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aD-ay)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(bm)
		aE = (q + v) * -9534
		aF = (q + r) * -2773
		aG = aE + (at + q*6859 + aF)
		aH = B*3989 + C
		aI = H * 2592
		aJ = aH + (n*8672 - aI)
		bn = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aG+aJ)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bn)
		bo = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aJ-aG)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+22)) = uint16(bo)
		aK = (r + v) * -5384
		aL = aF + r*-12879 + au + aK
		aM = n*4108 - aB + aC
		bp = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aL+aM)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bp)
		bq = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aM-aL)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(bq)
		aN = aE + v*18068 + ax + aK
		aO = B*-7678 + C
		aP = H * 3570
		aQ = aO + (n*-1396 - aP)
		br = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aN+aQ)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(br)
		bs = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aQ-aN)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(bs)
		aR = av*2773 + (r-q)*aw
		aS = aR + u*2611 + q*-3818
		aT = aP + n*-6581 + aO
		bt = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aS+aT)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(bt)
		bu = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aT-aS)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(bu)
		aU = aR + r*3150 + v*-14273
		aV = aI + n*-10258 + aH
		bv = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aU+aV)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(bv)
		bw = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aV-aU)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(bw)
		bx = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32((B-n)*11585+C)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(bx)
		aW = G + as
		if aW != 52 {
			i = i + 32
			G = aW
			continue
		}
		break
		break
	}
	m.G0 = w + 416
	return
}
func Fn23577(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, ag, F, s, d, h, t, i, ah, ai, aj, G, ak, al, am, an int32
	var H, ao, e, j, u, ap, v, w, aq, I, x, f, k, y, l, ar int32
	var as, at, J, au, av, aw, ax, K, ay, g, n, z, az, L, b, aA int32
	var A, o, aB, aC, aD, N, aE, aF, O, aG, aH, P, aI, p, c, aJ int32
	var bn, bo, B, aK, C, Q, aL, D, q, aM, aN, aO, aP, aQ, aR, R int32
	var S, aS, aT, aU, aV, T, bp int32
	var U, aW, aX, aY, aZ, a0, a1, E, a2, a3, V, W, a4, a5, a6, X int64
	var Y, a7, a8, bq, a9, ba, br, bb, bc, Z, bd, bs, be, aa, ab, bf int64
	var ac, bg, bt, bh, bu, bi, bj, ad, bk, bv, bl, ae, af, bm int64
	if l1 == 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if r == 0 {
		goto a
	}
	if l1 < 27 {
		goto h
	}
	ag = l0 + 4
	F = l1
	s = r
	d = r
i:
	h = d & 65535
	if h == 0 {
		goto j
	}
	t = base.I32_extend16_s(d)
	if t <= 0 {
		j = s
		u = d
		goto b
	}
	if h == 1 {
		goto k
	}
	i = l0 + 8
	U = 0
	ah = 0
l:
	ai = i - 4
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	aX = 4195354525
	aY = 268435455
	aZ = aW*aX + U&aY
	aj = 268435455
	*(*int32)(unsafe.Add(a, uint32(ai))) = base.I32_wrap_i64(aZ) & aj
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	a1 = 27755575600
	E = 28
	a2 = aW*a1 + int64(uint64(U)>>(uint(E)%64)) + int64(uint64(aZ)>>(uint(E)%64))
	a3 = a0*aX + a2&aY
	*(*int32)(unsafe.Add(a, uint32(i))) = base.I32_wrap_i64(a3) & aj
	V = a0*a1 + int64(uint64(a2)>>(uint(E)%64)) + int64(uint64(a3)>>(uint(E)%64))
	G = ah + 2
	if t&32766 != G {
		i = i + 8
		U = V
		ah = G
		goto l
	}
	if d&1 == 0 {
		X = V
		goto m
	}
	W = V
	ak = G
n:
	al = ag + ak<<2
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	a5 = a4*4195354525 + W&268435455
	*(*int32)(unsafe.Add(a, uint32(al))) = base.I32_wrap_i64(a5) & 268435455
	a6 = 28
	X = a4*27755575600 + int64(uint64(W)>>(uint(a6)%64)) + int64(uint64(a5)>>(uint(a6)%64))
m:
	if X == 0 {
		j = s
		u = d
		goto b
	}
	if 127 < uint32(h) {
		goto c
	}
	am = 128
	if uint32(h) <= uint32(am) {
		goto o
	}
	an = h
p:
	H = ag + t<<2
	Y = X
	ao = t
q:
	*(*int32)(unsafe.Add(a, uint32(H))) = base.I32_wrap_i64(Y) & 268435455
	e = ao + 1
	a7 = int64(uint64(Y) >> 28)
	if a7 == 0 {
		goto r
	}
	if e != an {
		H = H + 4
		Y = a7
		ao = e
		goto q
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(e)
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	if 13 <= v {
		goto s
	}
	L = v
	b = w
t:
	if L <= 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[81])))
	switch aA {
	case 0:
		goto u
	case 1:
		goto g
	default:
	}
	if b&65535 == 0 {
		goto a
	}
	A = base.I32_extend16_s(b)
	if A <= 0 {
		c = b
		goto d
	}
	ac = base.I64_extend_i32_u(aA)
	if b&65535 == 1 {
		goto v
	}
	o = l0 + 8
	bg = 0
	aB = 0
w:
	aC = o - 4
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(aC))))
	bh = bt*ac + bg
	aD = 268435455
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.I32_wrap_i64(bh) & aD
	bu = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	bi = 28
	bj = bu*ac + int64(uint64(bh)>>(uint(bi)%64))
	*(*int32)(unsafe.Add(a, uint32(o))) = base.I32_wrap_i64(bj) & aD
	ad = int64(uint64(bj) >> (uint(bi) % 64))
	N = aB + 2
	if A&32766 != N {
		o = o + 8
		bg = ad
		aB = N
		goto w
	}
	if b&1 == 0 {
		ae = ad
		goto x
	}
	bk = ad
	aE = N
y:
	aF = l0 + 4 + aE<<2
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(aF))))
	bl = bv*ac + bk
	*(*int32)(unsafe.Add(a, uint32(aF))) = base.I32_wrap_i64(bl) & 268435455
	ae = int64(uint64(bl) >> 28)
x:
	if ae == 0 {
		c = b
		goto d
	}
	O = b & 65535
	if 127 < uint32(O) {
		goto c
	}
	aG = 128
	if uint32(O) <= uint32(aG) {
		goto z
	}
	aH = O
A:
	P = A<<2 + l0 + 4
	af = ae
	aI = A
B:
	*(*int32)(unsafe.Add(a, uint32(P))) = base.I32_wrap_i64(af) & 268435455
	p = aI + 1
	bm = int64(uint64(af) >> 28)
	if bm == 0 {
		goto C
	}
	if p != aH {
		P = P + 4
		af = bm
		aI = p
		goto B
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(p)
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = l1
	w = r
	goto f
D:
	v = ap
	w = j
	goto f
b:
	ap = F - 27
	if 53 < F {
		F = ap
		s = j
		d = u
		goto i
	}
	goto D
j:
	j = s
	u = 0
	goto b
k:
	W = 0
	ak = 0
	goto n
o:
	an = am
	goto p
r:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(e)
	j = e
	u = e
	goto b
s:
	aq = l0 + 4
	I = v
	x = w
	f = w
E:
	k = f & 65535
	if k == 0 {
		goto F
	}
	y = base.I32_extend16_s(f)
	if y <= 0 {
		n = x
		z = f
		goto e
	}
	if k == 1 {
		goto G
	}
	l = l0 + 8
	a8 = 0
	ar = 0
H:
	as = l - 4
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(as))))
	a9 = 1220703125
	ba = bq*a9 + a8
	at = 268435455
	*(*int32)(unsafe.Add(a, uint32(as))) = base.I32_wrap_i64(ba) & at
	br = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	bb = 28
	bc = br*a9 + int64(uint64(ba)>>(uint(bb)%64))
	*(*int32)(unsafe.Add(a, uint32(l))) = base.I32_wrap_i64(bc) & at
	Z = int64(uint64(bc) >> (uint(bb) % 64))
	J = ar + 2
	if y&32766 != J {
		l = l + 8
		a8 = Z
		ar = J
		goto H
	}
	if f&1 == 0 {
		aa = Z
		goto I
	}
	bd = Z
	au = J
J:
	av = aq + au<<2
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	be = bs*1220703125 + bd
	*(*int32)(unsafe.Add(a, uint32(av))) = base.I32_wrap_i64(be) & 268435455
	aa = int64(uint64(be) >> 28)
I:
	if aa == 0 {
		n = x
		z = f
		goto e
	}
	if 127 < uint32(k) {
		goto c
	}
	aw = 128
	if uint32(k) <= uint32(aw) {
		goto K
	}
	ax = k
L:
	K = aq + y<<2
	ab = aa
	ay = y
M:
	*(*int32)(unsafe.Add(a, uint32(K))) = base.I32_wrap_i64(ab) & 268435455
	g = ay + 1
	bf = int64(uint64(ab) >> 28)
	if bf == 0 {
		goto N
	}
	if g != ax {
		K = K + 4
		ab = bf
		ay = g
		goto M
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(g)
	base.Wasm_trap_unreachable()
	for {
	}
O:
	L = az
	b = n
	goto t
e:
	az = I - 13
	if 25 < I {
		I = az
		x = n
		f = z
		goto E
	}
	goto O
F:
	n = x
	z = 0
	goto e
G:
	bd = 0
	au = 0
	goto J
K:
	ax = aw
	goto L
N:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(g)
	n = g
	z = g
	goto e
d:
	aJ = base.I32_div_s(l1, int32(28))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	bo = aJ + bn
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(bo)
	B = base.I32_extend16_s(c)
	if 128 <= B {
		goto c
	}
	if B <= 0 {
		goto a
	}
	aK = 28
	C = l1 - aJ*aK
	Q = aK - C
	aL = l0 + 4
	D = 0
	if c&65535 != 1 {
		goto P
	}
	aS = D
	aT = D
Q:
	aU = aL + aT<<2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = int32(int64(aV<<(uint(C)%32))+int64(aS)) & 268435455
	T = int32(uint32(aV) >> (uint(Q) % 32))
R:
	if T == 0 {
		goto a
	}
	bp = c + 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(aL+B<<2))) = T
	goto a
g:
	if b&65535 == 0 {
		goto a
	}
	c = b
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
v:
	bk = 0
	aE = 0
	goto y
z:
	aH = aG
	goto A
C:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(p)
	c = p
	goto d
P:
	q = l0 + 8
	aM = D
	aN = D
S:
	aO = q - 4
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = 268435455
	*(*int32)(unsafe.Add(a, uint32(aO))) = int32(int64(aP<<(uint(C)%32))+int64(aM)) & aQ
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = int32(int64(aR<<(uint(C)%32))+int64(int32(uint32(aP)>>(uint(Q)%32)))) & aQ
	R = int32(uint32(aR) >> (uint(Q) % 32))
	S = aN + 2
	if B&32766 != S {
		q = q + 8
		aM = R
		aN = S
		goto S
	}
	if c&1 == 0 {
		T = R
		goto R
	}
	aS = R
	aT = S
	goto Q
}
func Fn25095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, c7, d, c8, c9, ba, r, bb, bc, an, da, db, ao, dc, bd, dd int32
	var de, df, be, bf, bg, dg, ap, aq, dh, bh, ar, bi, di, bj, k, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, l, ds, dt, as, bk, du, dv, bl int32
	var bm, dw, dx, bn, bo, dy, dz, bp, dA, dB, dC, dD, dE, dF, dG, bq int32
	var dH, dI, br, bs, dJ, dK, bt, bu, dL, dM, bv, J, at, S, dN, bw int32
	var dO, au, Y, e, dP, dQ, dR, dS, bx, by, K, dT, av, aw, dU, ax int32
	var bz, s, bA, bB, bC, B, b, dV, bD, dW, dX, dY, Z, dZ, d0, bE int32
	var d1, d2, d3, aa, t, i, c, u, bF, d4, bG, bH, d5, d6, bI, bJ int32
	var d7, bK, bL, L, bM, bN, ay, bO, bP, bQ, o, bR, bS, d8, d9, ea int32
	var bT, eb, ec, ed, ee, ef, az, aA, bU, bV, ab, bW, bX, eg, eh, bY int32
	var bZ, aB, b0, ei, b1, ej, ek, el, b2, em, aC, ac, aD, en, b3, b4 int32
	var C, aE, eo, aF, aG, ep, aH, b5, v, b6, b7, b8, D, p, b9, eq int32
	var ca, aI, j, ad, cb, er, es, et, eu, ev, ew, cc, ae, ex, cd, ce int32
	var aJ, aK, cf, aL, ey, aM, aN, T, cg, af, ez, eA, ch, N, O, eB int32
	var aO, aP, eC, aQ, ci, w, cj, ck, cl, E, P, ag, cm, eD, eE, U int32
	var eF, eG, V, cn, co, cp, eH, cq, cr, cs, ct, eI, ah, cu, cv, eJ int32
	var cw, cx, F, eK, aR, aS, eL, aT, cy, x, cz, cA, cB, G, aU, cC int32
	var eM, eN, eO, A, cD, eP, cE, eQ, eR, eS, eT, cF, eU, f, eV, W int32
	var Q, aV, aW, eW, aX, aY, eX, aZ, cG, y, cH, cI, cJ, H, g, cK int32
	var ai, eY, cL, eZ, e0, e1, aj, e2, e3, e4, e5, e6, e7, e8, R, a0 int32
	var e9, a1, a2, fa, a3, cM, z, cN, cO, cP, I, h, cQ, a4, fb, cR int32
	var fc, fd, fe, ak, ff, fg, fh, fi, fj, fk, fl, cS, a5, cT, X, fm int32
	var fn, fo, fp, fq, cU, cV, cW, fr, fs, cX int32
	var a6, a7, a8, a9 int64
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, n, al, q float64
	_, _, _, _, _, _, _, _, _, _, _, _ = c8, dQ, d5, ek, eF, eS, e3, e7, fg, fk, fm, fo
	am = 0
	c7 = m.G0
	d = c7 - 224
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = am
	c8 = Fn26631(m, l2+12)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = -1
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ba&16 != 0 {
		goto F
	}
	au = ba
	Y = am
G:
	if au&128 != 0 {
		goto H
	}
	aC = au
	ac = Y
I:
	if aC&256 != 0 {
		goto J
	}
	ah = ac
	cu = aC
K:
	if cu&64 == 0 {
		A = ah
		goto u
	}
	cv = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cw < cv {
		goto L
	}
	cx = cw >> 5
M:
	F = cv
N:
	if cx <= F {
		A = ah
		goto u
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aR < 0 {
		goto O
	}
	aS = aR >> 5
P:
	if uint32(aS) <= uint32(F) {
		G = 65535
		goto d
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aR&2 != 0 {
		goto Q
	}
	aT = eL
R:
	cy = aT + F<<1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(cy))))
	if x&63488 != 55296 {
		G = x
		goto d
	}
	if x&1024 == 0 {
		goto S
	}
	if F <= 0 {
		G = x
		goto d
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(cy-2))))
	if cB&64512 != 55296 {
		G = x
		goto d
	}
	G = x + cB<<10 - 56613888
d:
	aU = G
T:
	if uint32(aU) < 65536 {
		goto U
	}
	cC = 2
V:
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eN = Fn26618(m, eM, aU)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN != 0 {
		F = cC + F
		goto N
	}
	A = ah | 64
u:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cD&32 != 0 {
		goto W
	}
	cU = cD
	cV = A
X:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = cV
	if cU&1073741824 == 0 {
		goto v
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+164))
	if cW == -1 {
		goto v
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cX = fr | cW
Y:
	m.G0 = d + 224
	return cX
a:
	return 0
F:
	r = m.G0
	bb = r + -64
	m.G0 = bb
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	an = base.I32_extend16_s(bc)
	da = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bc&17 != 0 {
		ao = 0
		goto w
	}
	if an&2 != 0 {
		ao = l1 + 6
		goto w
	}
	db = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = db
w:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if an < 0 {
		goto Z
	}
	bd = an >> 5
aa:
	dd = Fn26620(m, da, ao, bd, 1)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	be = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if be < 0 {
		goto ab
	}
	bf = be >> 5
ac:
	if dd != bf {
		goto ad
	}
	bg = 268435456
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ap < 0 {
		goto ae
	}
	aq = ap >> 5
af:
	if aq <= 0 {
		S = bg
		goto o
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ap&2 != 0 {
		goto ag
	}
	bh = dh
ah:
	ar = bh
	bi = aq
ai:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if uint32(di) < 128 {
		goto aj
	}
	k = r + -28
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a6
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(k))) = a6
	Fn25107(m, l1, 213, k, l3)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dk {
		goto ak
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+16))
	do = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(k)))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if base.B2i32(dl|(dm|(dn|(do|(dp|(dq|dr))))) == 0) == 0 {
		goto al
	}
	l = r + -56
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = a7
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(l))) = a7
	Fn25107(m, l1, 25, l, l3)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dt {
		goto am
	}
	as = 805306368
	bk = 0
	du = *(*int32)(unsafe.Add(a, uint32(l3)))
	if du <= bk {
		goto an
	}
	bl = bk
ao:
	if bl != 0 {
		J = as
		goto j
	}
	bm = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dw <= bm {
		goto ap
	}
	bn = bm
aq:
	if bn != 0 {
		J = as
		goto j
	}
	bo = 0
	dy = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dy <= bo {
		goto ar
	}
	bp = bo
as:
	if bp != 0 {
		J = as
		goto j
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	dG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if dA|(dB|(dC|(dD|(dE|(dF|dG))))) == 0 {
		goto k
	}
	bq = 0
	dH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dH <= bq {
		goto at
	}
	br = bq
au:
	if br != 0 {
		goto k
	}
	bs = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dJ <= bs {
		goto av
	}
	bt = bs
aw:
	if bt != 0 {
		goto k
	}
	bu = 0
	dL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dL <= bu {
		goto ax
	}
	bv = bu
ay:
	if bv != 0 {
		goto k
	}
	J = 1073741824
j:
	at = J
x:
	S = at
o:
	m.G0 = bb - -64
	*(*int32)(unsafe.Add(a, uint32(l2)+164)) = S
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dN < S {
		goto az
	}
	bw = 0
aA:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = dO
	Y = bw
	goto G
Z:
	bd = dc
	goto aa
ab:
	bf = df
	goto ac
ad:
	S = 1610612736
	goto o
ae:
	aq = dg
	goto af
ag:
	bh = l1 + 6
	goto ah
aj:
	bj = bi - 1
	if bj != 0 {
		ar = ar + 2
		bi = bj
		goto ai
	}
	S = bg
	goto o
ak:
	at = 1610612736
	goto x
al:
	at = 536870912
	goto x
am:
	J = 1610612736
	goto j
an:
	dv = *(*int32)(unsafe.Add(a, uint32(r+-36)))
	bl = int32(uint32(dv)>>12) & 1
	goto ao
ap:
	dx = *(*int32)(unsafe.Add(a, uint32(r+-44)))
	bn = int32(uint32(dx)>>9) & 1
	goto aq
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(r+-44)))
	bp = int32(uint32(dz)>>23) & 1
	goto as
k:
	J = 1342177280
	goto j
at:
	dI = *(*int32)(unsafe.Add(a, uint32(r+-56)))
	br = int32(uint32(dI)>>8) & 1
	goto au
av:
	dK = *(*int32)(unsafe.Add(a, uint32(r+-56)))
	bt = int32(uint32(dK)>>14) & 1
	goto aw
ax:
	dM = *(*int32)(unsafe.Add(a, uint32(r+-56)))
	bv = int32(uint32(dM)>>6) & 1
	goto ay
az:
	bw = 16
	goto aA
H:
	e = d + 72
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a8
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(dP)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a8
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = a8
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d + 124
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309032
	dQ = Fn26631(m, e)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bx < 0 {
		goto aB
	}
	by = bx >> 5
aC:
	if 0 < by {
		goto aD
	}
aE:
	L = 0
	bM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bN = 2
	ay = base.I32_div_s(bM, bN)
	if bM < bN {
		aB = L
		goto y
	}
	bO = 3
	bP = ay & bO
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(bO) <= uint32(ay-1) {
		goto aF
	}
	bU = L
	bV = L
aG:
	ab = bQ + bV<<3
	bW = bU
	bX = bP
aH:
	eg = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	eh = *(*int32)(unsafe.Add(a, uint32(ab)))
	bY = eg + bW - eh
	bZ = bX - 1
	if bZ != 0 {
		ab = ab + 8
		bW = bY
		bX = bZ
		goto aH
	}
	aB = bY
y:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if b0 != 0 {
		goto aI
	}
	b1 = L
aJ:
	Fn26603(m, l2+12, e)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = Fn26607(m, e)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if 1 < b1+aB {
		goto aK
	}
	b2 = Y
aL:
	em = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = em
	ac = b2
	goto I
aB:
	by = dS
	goto aC
aD:
	K = 0
aM:
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if av < 0 {
		goto aN
	}
	aw = av >> 5
aO:
	if uint32(aw) <= uint32(K) {
		B = 65535
		goto e
	}
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if av&2 != 0 {
		goto aP
	}
	ax = dU
aQ:
	bz = ax + K<<1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	if s&63488 != 55296 {
		B = s
		goto e
	}
	if s&1024 == 0 {
		goto aR
	}
	if K <= 0 {
		B = s
		goto e
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bz-2))))
	if bC&64512 != 55296 {
		B = s
		goto e
	}
	B = s + bC<<10 - 56613888
e:
	b = B
aS:
	if uint32(b) <= 55295 {
		goto aT
	}
	if uint32(b) <= 65535 {
		goto aU
	}
	if 1114111 < uint32(b) {
		Z = 4756
		goto p
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[82]))))
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+dX<<1)+uint32(_consts[83]))))
	Z = b&31 + dY<<2
p:
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[83]))))
	if dZ&31 == 9 {
		goto aV
	}
aW:
	if uint32(b) < 65536 {
		goto aX
	}
	bI = 2
aY:
	bJ = bI + K
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bK = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if bK < 0 {
		goto aZ
	}
	bL = bK >> 5
a0:
	if bJ < bL {
		K = bJ
		goto aM
	}
	goto aE
aN:
	aw = dT
	goto aO
aP:
	ax = l1 + 6
	goto aQ
aR:
	bA = K + 1
	if bA == aw {
		B = s
		goto e
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(ax+bA<<1))))
	if bB&64512 != 56320 {
		B = s
		goto e
	}
	b = s<<10 + bB - 56613888
	goto aS
aT:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[83]))))
	Z = b&31 + dV<<2
	goto p
aU:
	if uint32(b) < 56320 {
		goto a1
	}
	bD = 0
a2:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+bD)+uint32(_consts[83]))))
	Z = b&31 + dW<<2
	goto p
a1:
	bD = 640
	goto a2
aV:
	cY = float64(-1.23456789e+08)
	if uint32(b) <= 55295 {
		goto a3
	}
	if uint32(b) <= 65535 {
		goto a4
	}
	if 1114111 < uint32(b) {
		aa = 4756
		goto q
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[82]))))
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+d2<<1)+uint32(_consts[83]))))
	aa = b&31 + d3<<2
q:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[83]))))
	i = int32(uint32(t) >> 6)
	if i == 0 {
		al = cY
		goto r
	}
	if uint32(t) <= 703 {
		goto a5
	}
	if uint32(t) <= 1343 {
		goto a6
	}
	if uint32(t) <= 11263 {
		goto a7
	}
	if uint32(t) <= 30719 {
		goto a8
	}
	if uint32(t) <= 49151 {
		goto a9
	}
	if uint32(t) <= 51455 {
		goto ba
	}
	if uint32(t) <= 52991 {
		goto bb
	}
	if 54015 < uint32(t) {
		al = cY
		goto r
	}
	bH = 1
	al = base.F64_div(base.F64_convert_i32_u(i<<(uint(bH)%32)&6|bH), base.F64_convert_i32_u(int32(32)<<(uint(int32(uint32(i-828)>>2))%32)))
r:
	q = al
b:
	d5 = Fn26600(m, e, b-base.I32_trunc_sat_f64_s(q))
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto aW
a3:
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[83]))))
	aa = b&31 + d0<<2
	goto q
a4:
	if uint32(b) < 56320 {
		goto bc
	}
	bE = 0
bd:
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+bE)+uint32(_consts[83]))))
	aa = b&31 + d1<<2
	goto q
bc:
	bE = 640
	goto bd
a5:
	q = base.F64_convert_i32_u(i - 1)
	goto b
a6:
	q = base.F64_convert_i32_u(i - 11)
	goto b
a7:
	q = base.F64_convert_i32_u(i - 21)
	goto b
a8:
	q = base.F64_div(base.F64_convert_i32_s(int32(uint32(i)>>4)-12), base.F64_convert_i32_u(i&15+1))
	goto b
a9:
	cZ = base.F64_convert_i32_u(int32(uint32(i)>>5) - 14)
	c = i & 31
	if uint32(c) < 2 {
		goto be
	}
	c0 = base.F64_mul(cZ, float64(10000))
	if uint32(c) < 6 {
		n = c0
		u = c - 2
		goto c
	}
	c1 = base.F64_mul(c0, float64(10000))
	if uint32(c) < 10 {
		n = c1
		u = c - 6
		goto c
	}
	c2 = base.F64_mul(c1, float64(10000))
	if uint32(c) < 14 {
		n = c2
		u = c - 10
		goto c
	}
	c3 = base.F64_mul(c2, float64(10000))
	if uint32(c) < 18 {
		n = c3
		u = c - 14
		goto c
	}
	c4 = base.F64_mul(c3, float64(10000))
	if uint32(c) < 22 {
		n = c4
		u = c - 18
		goto c
	}
	c5 = base.F64_mul(c4, float64(10000))
	if uint32(c) < 26 {
		n = c5
		u = c - 22
		goto c
	}
	c6 = base.F64_mul(c5, float64(10000))
	if uint32(c) < 30 {
		n = c6
		u = c - 26
		goto c
	}
	n = base.F64_mul(c6, float64(10000))
	u = c - 30
c:
	switch u - 1 {
	case 0:
	case 1:
		goto bf
	case 2:
		goto bg
	default:
		al = n
		goto r
	}
	q = base.F64_mul(n, float64(10))
	goto b
bf:
	q = base.F64_mul(n, float64(100))
	goto b
bg:
	q = base.F64_mul(n, float64(1000))
	goto b
be:
	n = cZ
	u = c + 2
	goto c
ba:
	bF = 2
	d4 = *(*int32)(unsafe.Add(a, uint32(i&3<<(uint(bF)%32))+uint32(_consts[84])))
	q = base.F64_convert_i32_u(d4 * (int32(uint32(i)>>(uint(bF)%32)) - 191))
	goto b
bb:
	bG = 1
	q = base.F64_div(base.F64_convert_i32_u(i<<(uint(bG)%32)&6|bG), base.F64_convert_i32_u(int32(20)<<(uint(int32(uint32(i-804)>>2))%32)))
	goto b
aX:
	bI = 1
	goto aY
aZ:
	bL = d7
	goto a0
aF:
	o = bQ
	bR = L
	bS = L
bh:
	d8 = *(*int32)(unsafe.Add(a, uint32(o+28)))
	d9 = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ea = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bT = 4
	eb = *(*int32)(unsafe.Add(a, uint32(o+bT)))
	ec = *(*int32)(unsafe.Add(a, uint32(o+24)))
	ed = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ee = *(*int32)(unsafe.Add(a, uint32(o)))
	ef = *(*int32)(unsafe.Add(a, uint32(o+8)))
	az = d8 + (d9 + (ea + (eb + bR))) - (ec + (ed + (ee + ef)))
	aA = bS + bT
	if ay&1073741820 != aA {
		o = o + 32
		bR = az
		bS = aA
		goto bh
	}
	if bP == 0 {
		aB = az
		goto y
	}
	bU = az
	bV = aA
	goto aG
aI:
	ei = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	b1 = ei
	goto aJ
aK:
	b2 = Y | 128
	goto aL
J:
	aD = 0
	en = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if b3 < aD {
		goto bi
	}
	b4 = b3 >> 5
bj:
	if 0 < b4 {
		goto bk
	}
bl:
	cs = -1
bm:
	if cs == -1 {
		goto bn
	}
	ct = ac | 256
bo:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = ct
	cu = eI
	goto K
bi:
	b4 = en
	goto bj
bk:
	C = aD
	aE = aD
bp:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aF < 0 {
		goto bq
	}
	aG = aF >> 5
br:
	if uint32(aG) <= uint32(C) {
		D = 65535
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aF&2 != 0 {
		goto bs
	}
	aH = ep
bt:
	b5 = aH + C<<1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if v&63488 != 55296 {
		D = v
		goto f
	}
	if v&1024 == 0 {
		goto bu
	}
	if C <= 0 {
		D = v
		goto f
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b5-2))))
	if b8&64512 != 55296 {
		D = v
		goto f
	}
	D = v + b8<<10 - 56613888
f:
	p = D
bv:
	if aE&1 == 0 {
		goto z
	}
	if p != 775 {
		goto z
	}
	cs = C
	goto bm
bq:
	aG = eo
	goto br
bs:
	aH = l1 + 6
	goto bt
bu:
	b6 = C + 1
	if b6 == aG {
		D = v
		goto f
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(aH+b6<<1))))
	if b7&64512 != 56320 {
		D = v
		goto f
	}
	p = v<<10 + b7 - 56613888
	goto bv
z:
	b9 = Fn25694(m, p)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if b9 != 0 {
		goto bw
	}
	ca = 0
bx:
	if ca == 0 {
		goto by
	}
	cn = aE
bz:
	if uint32(p) < 65536 {
		goto bA
	}
	co = 2
bB:
	cp = co + C
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if cq < 0 {
		goto bC
	}
	cr = cq >> 5
bD:
	if cp < cr {
		C = cp
		aE = cn
		goto bp
	}
	goto bl
bw:
	ca = base.B2i32(b9 != 230)
	goto bx
by:
	aI = m.G0
	j = aI + -64
	m.G0 = j
	ad = 1
	cb = p - 105
	if base.B2i32(uint32(cb) <= 3)&base.B2i32(cb != 2) != 0 {
		V = ad
		goto l
	}
	if p == 305 {
		V = ad
		goto l
	}
	if p == 567 {
		V = ad
		goto l
	}
	er = Fn26776(m, p, 27)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if er != 0 {
		V = ad
		goto l
	}
	et = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(et)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24309316
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn25108(m, eu, p, j)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if cc < 0 {
		goto bE
	}
	ae = cc >> 5
bF:
	ex = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	ce = base.I32_extend16_s(cd)
	if ce < 0 {
		goto bG
	}
	aJ = ce >> 5
bH:
	if ae < aJ {
		goto bI
	}
	aK = aJ
bJ:
	cf = 0
	if cf <= ae {
		goto bK
	}
	aL = cf
bL:
	ey = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cd&2 != 0 {
		goto bM
	}
	aM = ey
bN:
	if aL <= 0 {
		O = aL
		goto A
	}
	aN = 1
	T = aK
bO:
	cg = 1
	af = T - cg
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(aM+af<<(uint(cg)%32)))))
	if ez&64512 != 56320 {
		goto bP
	}
	if uint32(T) < 2 {
		N = af
		goto B
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(aM+T<<1-4))))
	if eA&64512 == 55296 {
		goto bQ
	}
	ch = af
bR:
	N = ch
B:
	if aN < 2 {
		O = N
		goto A
	}
	if 0 < N {
		aN = aN - 1
		T = N
		goto bO
	}
	O = N
A:
	eB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if aO < 0 {
		goto bS
	}
	aP = aO >> 5
bT:
	if uint32(aP) <= uint32(O) {
		E = 65535
		goto g
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aO&2 != 0 {
		goto bU
	}
	aQ = eC
bV:
	ci = aQ + O<<1
	w = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if w&63488 != 55296 {
		E = w
		goto g
	}
	if w&1024 == 0 {
		goto bW
	}
	if O <= 0 {
		E = w
		goto g
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(ci-2))))
	if cl&64512 != 55296 {
		E = w
		goto g
	}
	E = w + cl<<10 - 56613888
g:
	P = E
bX:
	if p != P {
		goto bY
	}
bZ:
	U = 0
m:
	eF = Fn26714(m, j)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	V = U
l:
	m.G0 = j - -64
	cn = V
	goto bz
bE:
	ae = ew
	goto bF
bG:
	aJ = ex
	goto bH
bI:
	aK = ae
	goto bJ
bK:
	aL = aK
	goto bL
bM:
	aM = aI + -58
	goto bN
bP:
	N = af
	goto B
bQ:
	ch = T - 2
	goto bR
bS:
	aP = eB
	goto bT
bU:
	aQ = aI + -58
	goto bV
bW:
	cj = O + 1
	if cj == aP {
		E = w
		goto g
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+cj<<1))))
	if ck&64512 != 56320 {
		E = w
		goto g
	}
	P = w<<10 + ck - 56613888
	goto bX
bY:
	ag = 1
	cm = P - 105
	if base.B2i32(uint32(cm) <= 3)&base.B2i32(cm != 2) != 0 {
		U = ag
		goto m
	}
	if P == 305 {
		U = ag
		goto m
	}
	if P == 567 {
		U = ag
		goto m
	}
	eD = Fn26776(m, P, 27)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD != 0 {
		U = ag
		goto m
	}
	goto bZ
bA:
	co = 1
	goto bB
bC:
	cr = eH
	goto bD
bn:
	ct = ac
	goto bo
L:
	cx = eJ
	goto M
O:
	aS = eK
	goto P
Q:
	aT = l1 + 6
	goto R
S:
	cz = F + 1
	if cz == aS {
		G = x
		goto d
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aT+cz<<1))))
	if cA&64512 != 56320 {
		G = x
		goto d
	}
	aU = x<<10 + cA - 56613888
	goto T
U:
	cC = 1
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 24309316
	eP = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(eP)
	cE = *(*int32)(unsafe.Add(a, _consts[85]))
	eQ = *(*int32)(unsafe.Add(a, uint32(cE)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	eS = m.T0[eR].(func(*base.Module, int32, int32, int32, int32) int32)(m, cE, l1, d+8, l3)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cF = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = d + 72
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a9
	eV = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(eV)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = a9
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = a9
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + 124
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309032
	if cF < 0 {
		goto b0
	}
	W = cF >> 5
b1:
	if W <= 0 {
		X = A
		goto n
	}
	Q = 0
	aV = am
b2:
	aW = d + 8
	eW = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(aW)+4)))
	if aX < 0 {
		goto b3
	}
	aY = aX >> 5
b4:
	if uint32(aY) <= uint32(Q) {
		H = 65535
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if aX&2 != 0 {
		goto b5
	}
	aZ = eX
b6:
	cG = aZ + Q<<1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(cG))))
	if y&63488 != 55296 {
		H = y
		goto h
	}
	if y&1024 == 0 {
		goto b7
	}
	if Q <= 0 {
		H = y
		goto h
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cG-2))))
	if cJ&64512 != 55296 {
		H = y
		goto h
	}
	H = y + cJ<<10 - 56613888
h:
	g = H
b8:
	if uint32(g) < 65536 {
		goto b9
	}
	cK = 2
ca:
	ai = cK + Q
	if uint32(g) <= 55295 {
		goto cb
	}
	if uint32(g) <= 65535 {
		goto cc
	}
	if 1114111 < uint32(g) {
		aj = 4756
		goto s
	}
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>10)&4194302)+uint32(_consts[82]))))
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&126+e0<<1)+uint32(_consts[83]))))
	aj = g&31 + e1<<2
s:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[83]))))
	if e2&31 != 6 {
		cS = ai
		goto C
	}
	if aV == 0 {
		a5 = ai
		cT = g
		goto D
	}
	e3 = Fn26600(m, f, aV)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	e5 = Fn26618(m, f, g)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	if e5 != 0 {
		goto E
	}
	e7 = Fn26600(m, f, g)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if W <= ai {
		X = A
		goto n
	}
	R = ai
cd:
	a0 = d + 8
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(a0)+4)))
	if a1 < 0 {
		goto ce
	}
	a2 = a1 >> 5
cf:
	if uint32(a2) <= uint32(R) {
		I = 65535
		goto i
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if a1&2 != 0 {
		goto cg
	}
	a3 = fa
ch:
	cM = a3 + R<<1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(cM))))
	if z&63488 != 55296 {
		I = z
		goto i
	}
	if z&1024 == 0 {
		goto ci
	}
	if R <= 0 {
		I = z
		goto i
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(cM-2))))
	if cP&64512 != 55296 {
		I = z
		goto i
	}
	I = z + cP<<10 - 56613888
i:
	h = I
cj:
	if uint32(h) < 65536 {
		goto ck
	}
	cQ = 2
cl:
	a4 = cQ + R
	if uint32(h) <= 55295 {
		goto cm
	}
	if uint32(h) <= 65535 {
		goto cn
	}
	if 1114111 < uint32(h) {
		ak = 4756
		goto t
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[82]))))
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+fd<<1)+uint32(_consts[83]))))
	ak = h&31 + fe<<2
t:
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(ak<<1)+uint32(_consts[83]))))
	if ff&31 != 6 {
		goto co
	}
	fi = Fn26618(m, f, h)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi != 0 {
		goto E
	}
	fk = Fn26600(m, f, h)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if a4 < W {
		R = a4
		goto cd
	}
	X = A
n:
	fm = Fn26607(m, f)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	fo = Fn26714(m, d+8)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cU = fq
	cV = X
	goto X
b0:
	W = eU
	goto b1
cp:
	X = A
	goto n
b3:
	aY = eW
	goto b4
b5:
	aZ = d + 14
	goto b6
b7:
	cH = Q + 1
	if cH == aY {
		H = y
		goto h
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+cH<<1))))
	if cI&64512 != 56320 {
		H = y
		goto h
	}
	g = y<<10 + cI - 56613888
	goto b8
b9:
	cK = 1
	goto ca
D:
	if a5 < W {
		Q = a5
		aV = cT
		goto b2
	}
	goto cp
C:
	a5 = cS
	cT = 0
	goto D
cb:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454)+uint32(_consts[83]))))
	aj = g&31 + eY<<2
	goto s
cc:
	if uint32(g) < 56320 {
		goto cq
	}
	cL = 0
cr:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>4)&268435454+cL)+uint32(_consts[83]))))
	aj = g&31 + eZ<<2
	goto s
cq:
	cL = 640
	goto cr
E:
	X = A | 32
	goto n
ce:
	a2 = e9
	goto cf
cg:
	a3 = d + 14
	goto ch
ci:
	cN = R + 1
	if cN == a2 {
		I = z
		goto i
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(a3+cN<<1))))
	if cO&64512 != 56320 {
		I = z
		goto i
	}
	h = z<<10 + cO - 56613888
	goto cj
ck:
	cQ = 1
	goto cl
cm:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[83]))))
	ak = h&31 + fb<<2
	goto t
cn:
	if uint32(h) < 56320 {
		goto cs
	}
	cR = 0
ct:
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+cR)+uint32(_consts[83]))))
	ak = h&31 + fc<<2
	goto t
cs:
	cR = 640
	goto ct
co:
	fg = Fn26631(m, f)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cS = a4
	goto C
v:
	fs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cX = fs
	goto Y
}
func Fn26067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, a3, b, a4, a5, J, a6, a7, x, K, L, a8, ah, y, ai, aj int32
	var a9, ak, ba, N, f, al, bb, am, bc, an, bd, be, ao, ap, j, aq int32
	var O, n, ar, c, z, as, bf, at, bg, bh, au, bi, bj, bk, A, bl int32
	var P, av, g, aw, Q, bm, B, bn, bo, bp, bq, br, ax, R, S, C int32
	var ay, h, e, T, k, i, o, U, az, aA, bs, aB, V, aC, aD, aE int32
	var D, W, aF, aG, aH, aI, X, aJ, p, q, r, bt, aK, aL, aM, aN int32
	var aO, Y, aP, Z, aa, bu, bv, bw, bx, E, s, aQ, ab, ac, by, ad int32
	var aR, l, aS, t, u, aT, d, v, aU, bz, aV, bA, bB, aW, bC, bD int32
	var bE, F, bF, ae, af, aX, bG, G, H, ag, aY, aZ, a0, bH, a1, bI int32
	var bJ, a2, bK, I, bL, bM, bN int32
	w = 0
	a3 = m.G0
	b = a3 - 32
	m.G0 = b
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if a4 <= l1 {
		N = w
		goto k
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+94)))
	if a5 != 0 {
		goto s
	}
t:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	ak = a7
u:
	if ak&1 == 0 {
		N = w
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	N = base.B2i32(uint32(ba-5) < 2)
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	al = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(bb+l1))))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(am)
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	an = bc + am&1<<2
	bd = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	if l1 != 0 {
		g = l3
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if ao <= 0 {
		g = l3
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	j = ao
v:
	if j <= 0 {
		g = l3
		goto b
	}
	aq = 1
	O = j - aq
	n = int32(*(*uint16)(unsafe.Add(a, uint32(ap+O<<(uint(aq)%32)))))
	if n&64512 != 56320 {
		goto w
	}
	if j == 1 {
		c = n
		z = 0
		goto e
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(ap+j<<1-4))))
	if ar&64512 != 55296 {
		c = n
		z = O
		goto e
	}
	c = n + ar<<10 - 56613888
	z = j - 2
e:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if as != 0 {
		goto x
	}
y:
	if uint32(c) <= 55295 {
		goto z
	}
	if uint32(c) <= 65535 {
		goto A
	}
	if 1114111 < uint32(c) {
		A = 3796
		goto f
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[86]))))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bj<<1)+uint32(_consts[87]))))
	A = c&31 + bk<<2
f:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[87]))))
	P = bl & 31
B:
	if 22 < P {
		goto C
	}
	av = P
D:
	switch av & 255 {
	case 0:
		goto E
	case 1, 13:
		goto F
	default:
		j = z
		goto v
	case 7:
		g = l3
		goto b
	}
G:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if x <= 0 {
		y = w
		goto l
	}
	K = J
	L = w
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if l1 < a8 {
		y = L
		goto l
	}
	ah = L + 1
	if x != ah {
		K = K + 8
		L = ah
		goto H
	}
	y = x
l:
	ai = x - 1
	if y < ai {
		goto I
	}
	aj = ai
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(J+aj<<3)+4))
	ak = a9
	goto u
s:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a6 <= l1 {
		goto G
	}
	goto t
I:
	aj = y
	goto J
b:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f))))
	if aw != 22 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if Q < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = Q - 1
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	B = bm + Q<<4
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(B)+12)))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	R = bp
	S = bq
K:
	if l2 < l1 {
		ab = R
		ac = S
		goto g
	}
	C = l2 - 1
	if l1 < C {
		goto L
	}
	ay = C
M:
	h = l1
	e = l1
	T = R
	k = -1
	i = S
	o = 1
N:
	if l2 <= e {
		goto O
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	if V == 7 {
		goto P
	}
Q:
	if N == 0 {
		goto R
	}
	switch V - 2 {
	case 0:
		goto S
	default:
	case 11:
		p = 1
		q = k
		r = o
		goto c
	}
R:
	p = V
	q = k
	r = o
c:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[88]))))
	aK = q
	aL = r
	aM = bt
T:
	aN = T & 65535 << 4
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+24045920+aM&255))))
	Y = int32(uint32(aO) >> 5)
	if Y != 0 {
		goto U
	}
	aP = 1
V:
	if l2 == e {
		goto W
	}
	Z = Y
X:
	if Z == 0 {
		goto Y
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[89]))))
	switch Z - 1 {
	case 0:
		goto Z
	case 1:
		E = e
		s = i
		goto d
	case 2:
		goto aa
	case 3:
		goto ab
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	g = 0
	goto b
F:
	g = 1
	goto b
w:
	c = n
	z = O
	goto e
x:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, bf, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if at != 23 {
		P = at
		goto B
	}
	goto y
a:
	return
z:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[87]))))
	A = c&31 + bh<<2
	goto f
A:
	if uint32(c) < 56320 {
		goto ac
	}
	au = 0
ad:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+au)+uint32(_consts[87]))))
	A = c&31 + bi<<2
	goto f
ac:
	au = 640
	goto ad
C:
	av = 10
	goto D
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	Fn26071(m, l0, b, g, l1, l1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if aw == 17 {
		goto ae
	}
	ax = 0
af:
	R = ax & 255
	S = l1
	goto K
ae:
	ax = g + 1
	goto af
g:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l2 != by {
		G = l4
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ad <= 0 {
		G = l4
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	l = 0
n:
	if ad <= l {
		G = l4
		goto h
	}
	aS = 1
	t = l + aS
	u = int32(*(*uint16)(unsafe.Add(a, uint32(aR+l<<(uint(aS)%32)))))
	if u&64512 != 55296 {
		d = u
		v = t
		goto i
	}
	if ad == t {
		d = u
		v = t
		goto i
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aR+t<<1))))
	if aT&64512 != 56320 {
		d = u
		v = t
		goto i
	}
	d = u<<10 + aT - 56613888
	v = l + 2
i:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if aU != 0 {
		goto ag
	}
ah:
	if uint32(d) <= 55295 {
		goto ai
	}
	if uint32(d) <= 65535 {
		goto aj
	}
	if 1114111 < uint32(d) {
		F = 3796
		goto j
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[86]))))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+bD<<1)+uint32(_consts[87]))))
	F = d&31 + bE<<2
j:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[87]))))
	ae = bF & 31
ak:
	if 22 < ae {
		goto al
	}
	af = ae
am:
	aX = af & 255
	if 13 < uint32(aX) {
		l = v
		goto n
	}
	if int32(base.Ui32(int32(8231))>>(uint(aX)%32))&1 == 0 {
		l = v
		goto n
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(af&255)+uint32(_consts[90]))))
	G = bG
h:
	H = l2 - 1
	if l1 < H {
		goto an
	}
ao:
	if l1 < H {
		goto ap
	}
	a0 = H
aq:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f+a0))))
	a1 = bH
ar:
	if a1&254 != 20 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bI <= l2 {
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	a2 = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = a2
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	I = bK + a2<<4
	*(*uint16)(unsafe.Add(a, uint32(I)+12)) = uint16(ab)
	bL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ac
	bM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(I))) = bM
p:
	m.G0 = b + 32
	return
L:
	ay = l1
	goto M
as:
	ab = aQ
	ac = s
	goto g
O:
	if l1 < C {
		goto at
	}
au:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f+ay))))
	aB = bs
av:
	if aB&254 != 20 {
		aK = k
		aL = o
		aM = l4
		goto T
	}
	ab = T
	ac = i
	goto g
at:
	U = C
aw:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(U+f))))
	if int32(1)<<(uint(az)%32)&382976 == 0 {
		aB = az
		goto av
	}
	aA = U - 1
	if l1 < aA {
		U = aA
		goto aw
	}
	goto au
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = -1
	goto Q
S:
	if e < k {
		aI = k
		X = o
		goto q
	}
	aC = 1
	aD = 2
	aE = e + aC
	if l2 <= aE {
		goto ax
	}
	D = aE
ay:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f+D))))
	if int32(1)<<(uint(W)%32)&8195 != 0 {
		goto az
	}
	aF = 0
aA:
	if aF != 0 {
		aI = D
		X = W
		goto q
	}
	aG = 1
	aH = D + aG
	if aH < l2 {
		D = aH
		goto ay
	}
	p = aD
	q = l2
	r = aG
	goto c
q:
	if X == 13 {
		goto aB
	}
	aJ = 2
aC:
	p = aJ
	q = aI
	r = X
	goto c
ax:
	p = aD
	q = l2
	r = aC
	goto c
az:
	aF = base.B2i32(uint32(W) <= 13)
	goto aA
aB:
	aJ = 5
	goto aC
d:
	aQ = aO & 31
	if l2 != e {
		h = E
		e = e + 1
		T = aQ
		k = aK
		i = s
		o = aL
		goto N
	}
	goto as
U:
	aP = Y
	goto V
W:
	Z = aP
	goto X
Y:
	E = h
	s = i
	goto d
r:
	E = h
	s = e
	goto d
ab:
	Fn26071(m, l0, b, aa&255, i, h)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	E = e
	s = h
	goto d
aa:
	Fn26071(m, l0, b, aa&255, i, h)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn26071(m, l0, b, 4, h, e)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto r
Z:
	Fn26071(m, l0, b, aa&255, i, e)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto r
ag:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, bz, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aV != 23 {
		ae = aV
		goto ak
	}
	goto ah
ai:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[87]))))
	F = d&31 + bB<<2
	goto j
aj:
	if uint32(d) < 56320 {
		goto aD
	}
	aW = 0
aE:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+aW)+uint32(_consts[87]))))
	F = d&31 + bC<<2
	goto j
aD:
	aW = 640
	goto aE
al:
	af = 10
	goto am
an:
	ag = H
aF:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ag+f))))
	if int32(1)<<(uint(aY)%32)&382976 == 0 {
		a1 = aY
		goto ar
	}
	aZ = ag - 1
	if l1 < aZ {
		ag = aZ
		goto aF
	}
	goto ao
ap:
	a0 = l1
	goto aq
o:
	Fn26071(m, l0, b, G&255, l2, l2)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn26199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ad, N, aW, b, aX, ae, p, q, O, af, aY, u, aZ, P, Q, R int32
	var S, j, k, T, v, a0, U, a1, V, W, X, ag, a2, ah, a3, Y int32
	var a4, a5, Z, a6, c, a7, ai, aj, ak, a8, aa, al, a9, am, an, ao int32
	var ba, bb, ap, aq, ar, as, at, au, av, aw, ax, ay, bc, w, x, y int32
	var z, A, B, C, D, E, bd, be, bf, bg, bh, bi, r, az, aA, e int32
	var d, ab, aB, aC, aD, aE, aF, aG, bj, aH, s, F, aI, aJ, aK, G int32
	var aL, aM, aN, bk, aO, t, H, ac, bl, bm, bn, aP, aQ, aR, aS, l int32
	var I, f, g, h, J, i, n, bo, bp, aT, bq, br, K, aU, bs, bt int32
	var o, aV, bu, bv, L, bw, bx, by, bz, bA int32
	ad = l5
	N = 0
	aW = m.G0
	b = aW - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	if l6 == N {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aX {
		goto a
	}
	if l0 == 0 {
		goto h
	}
	if l1 == 0 {
		goto h
	}
	if l3 != 0 {
		goto k
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
a:
	m.G0 = b + 32
	return
k:
	if 2147483649 <= uint32(l4) {
		goto l
	}
	ae = l4 + 2147483647
m:
	p = l4 - base.B2i32(ae == l4)
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(p) < uint32(q) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(O) {
		goto b
	}
	af = p - q
	if base.B2i32(uint32(q) < uint32(p))&base.B2i32(2147483646 < uint32(af)) != 0 {
		goto b
	}
	if af&1 != 0 {
		goto b
	}
	if base.B2i32(uint32(l2) <= uint32(O))|base.B2i32(0 <= l2-O) != 0 {
		goto n
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto a
n:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(l0)+63)))
	if 0 < aY {
		goto o
	}
p:
	if ad != 0 {
		goto i
	}
	if q != p {
		goto i
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+253)))
	if 0 <= a3 {
		goto a
	}
i:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	a4 = 28
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	Z = 0
	a6 = m.G0
	c = a6 - 48
	m.G0 = c
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if Y != 0 {
		goto q
	}
	ak = 0
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	aa = ak
	al = a8
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = int32(*(*int8)(unsafe.Add(a, uint32(l0)+253)))
	if 0 <= an {
		goto t
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = an << 1
	aq = 0 - ap
	if aq != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c - ap
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	as = aa
	at = -1
	au = ba
	av = bb
	aw = am
w:
	ax = l0 + 112
	ay = l0 + 184
	bc = *(*int32)(unsafe.Add(a, uint32(l6)))
	w = as
	x = at
	y = bc
	z = Y
	A = aw
	B = am
	C = au
	D = av
	E = a9
e:
	if 0 < y {
		r = 1
		goto c
	}
	m.T0[al].(func(*base.Module, int32, int32))(m, b, l6)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < be {
		r = 1
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bf == 0 {
		r = 1
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bg != bh {
		r = 1
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = base.B2i32(bi != 0)
c:
	az = 0
	aA = w
	e = x
	d = z
	ab = A
	aB = B
	aC = C
	aD = az
	aE = D
	aF = E
	aG = az
x:
	if d == 0 {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aH = bj - aF
	if aH <= 0 {
		goto z
	}
	s = d + aH<<2
	if e < 0 {
		goto A
	}
	F = e - aD
B:
	if F == 0 {
		goto g
	}
	if F <= 0 {
		goto C
	}
	G = d
D:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 0 <= aL {
		goto E
	}
F:
	aM = G + 4
	if uint32(aM) < uint32(s) {
		G = aM
		goto D
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	aN = s
G:
	if e < 0 {
		goto H
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aO = (bk-aB)>>1 + e
I:
	t = aN
	H = aO
J:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l0)+253)))
	if ac < 0 {
		goto K
	}
L:
	l = aA
	I = H
	f = ab
	g = aC
	h = aE
M:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l6)))
	if n <= 0 {
		goto N
	}
	if aG|base.B2i32(uint32(n-13) < 4294967293) != 0 {
		goto O
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = bt
	aV = base.B2i32(n != 10)
P:
	if uint32(o) <= 65535 {
		goto Q
	}
	bu = o&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(l0)+114)) = uint16(bu)
	bv = int32(uint32(o)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(l0)+112)) = uint16(bv)
	L = 2
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(L)
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.T0[bx].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, bw, b, ax, L, o, aV, l6)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto f
	}
	aA = l
	e = I
	d = t
	ab = f
	aB = i
	aC = g
	aD = L
	aE = h
	aF = J
	aG = 1
	goto x
l:
	ae = -1
	goto m
o:
	u = b + 28
	if u != 0 {
		goto S
	}
	P = 0
T:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*int8)(unsafe.Add(a, uint32(l0)+63)))
	if 0 < R {
		goto U
	}
	X = P
	ag = Q
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(a2)
	if X != 0 {
		goto W
	}
X:
	ah = 0
Y:
	if ah != 0 {
		goto a
	}
	goto p
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	P = aZ
	goto T
U:
	S = l0 + 76
	j = P
	k = N
Z:
	T = Q + k
	if l2 == T {
		goto aa
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+S))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(a1)
	if j != 0 {
		goto ab
	}
	V = 0
ac:
	W = k + 1
	if R != W {
		j = V
		k = W
		goto Z
	}
	X = V
	ag = Q + W
	goto V
aa:
	v = 0
ad:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(v+(k+S)))))
	*(*uint8)(unsafe.Add(a, uint32(v+S))) = uint8(a0)
	U = v + 1
	if U+k < R {
		v = U
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(U)
	if j != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 15
	ah = 1
	goto Y
ae:
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	goto af
ab:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	V = j + 4
	goto ac
W:
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	goto X
q:
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	if aj != 0 {
		aa = Z
		al = aj
		goto s
	}
	ak = -1
	goto r
t:
	ao = 0
	as = ao
	at = aa
	au = Z
	av = Z
	aw = ao
	goto w
u:
	base.MemoryCopy(m, c, l0+184, aq)
	goto v
ag:
	m.G0 = c + 48
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bA
	goto a
f:
	return
y:
	t = 0
	H = e
	goto J
z:
	aN = d
	goto G
A:
	F = -1
	goto B
C:
	aI = d + 4
	if uint32(aI) < uint32(s) {
		goto ah
	}
	aJ = aI
ai:
	aK = (d^-1+aJ)&-4 + 4
	if aK == 0 {
		goto g
	}
	base.MemoryFill(m, d, int32(255), aK)
	goto g
ah:
	aJ = s
	goto ai
E:
	*(*int32)(unsafe.Add(a, uint32(G))) = F + aL
	goto F
H:
	aO = e
	goto I
K:
	if ab != 0 {
		*(*int32)(unsafe.Add(a, uint32(l6))) = 5
		goto L
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aP = ac << 1
	aQ = 0 - aP
	if aQ != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c - aP
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	aS = H + ac
	l = H
	I = aS | aS>>31
	f = bn
	g = bl
	h = bm
	goto M
aj:
	base.MemoryCopy(m, c, ay, aQ)
	goto ak
d:
	goto ag
N:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) < uint32(bo) {
		goto al
	}
	if f != 0 {
		goto am
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bp == 0 {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aT != 0 {
		goto an
	}
	if r != 0 {
		w = l
		x = I
		y = n
		z = t
		A = 0
		B = i
		C = g
		D = h
		E = J
		goto e
	}
	Fn26200(m, l0, 2, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto f
	}
	goto d
al:
	w = l
	x = I
	y = n
	z = t
	A = f
	B = i
	C = g
	D = h
	E = J
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(g)
	w = l
	x = l
	y = n
	z = t
	A = 0
	B = i
	C = g
	D = h
	E = J
	goto e
an:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 11
	o = aT
	aV = 1
	goto P
O:
	if f == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = (br - i) >> 1
	if 0 < K {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(g)
	goto d
ao:
	if K <= 0 {
		goto j
	}
	aU = K << 1
	if aU == 0 {
		goto j
	}
	base.MemoryCopy(m, ay, i, aU)
j:
	bs = 0 - K
	*(*uint8)(unsafe.Add(a, uint32(l0)+253)) = uint8(bs)
	goto ap
Q:
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(o)
	L = 1
	goto R
}
func Fn26205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, c, az, aA, b, aB, aC, S, x, e, aD, d, y, T, z, U int32
	var A, V, B, W, C, X, q, D, E, Y, g, h, l, o, aE, F int32
	var r, s, G, Z, H, aa, ab, I, t, u, J, ac, ad, ae, K, v int32
	var L, af, N, ag, ah, O, i, n, aF, f, P, aG, ai, aj, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, ak, al, aR, aS, am, aT, aU, aV int32
	var an, aW, ao, aX, aY, aZ, a0, ap, aq, Q, a1, a2, a3, a4, R, a5 int32
	var a6, a7, j, a8, a9, ba, ar, bb, w, as, bc, bd, be, at, bf, bg int32
	var au, av, aw, bh, bi, bj, bk, bl, bm, bn, bo, ax, bp, bq, br, bs int32
	var k, p, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int64
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	_ = a1
	ay = m.G0
	c = ay - 272
	m.G0 = c
	az = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(c)+267)) = az
	aA = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = aA
	b = Fn25472(m, 104)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
b:
	m.G0 = c + 272
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto b
j:
	by = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = by
	aC = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aC
	bz = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bA
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(S)
	x = 0
	base.MemoryFill(m, b, x, int32(104))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = x
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == x {
		goto k
	}
	d = c + 264
	y = 6
	if (d^e)&3 != 0 {
		goto l
	}
	if e&3 == 0 {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(T)
	if T == 0 {
		goto n
	}
	z = c + 265
	U = 5
	A = e + 1
	if A&3 == 0 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(V)
	if V == 0 {
		i = U
		n = z
		goto d
	}
	B = c + 266
	W = 4
	C = e + 2
	if C&3 == 0 {
		goto p
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(X)
	if X == 0 {
		i = W
		n = B
		goto d
	}
	q = 3
	D = c + 267
	E = e + q
	if E&q == 0 {
		goto q
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(Y)
	if Y == 0 {
		i = q
		n = D
		goto d
	}
	g = 2
	h = c + 268
	l = e + 4
	o = 1
e:
	if o == 0 {
		O = h
		goto g
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aE == 0 {
		goto r
	}
	if uint32(g) < 4 {
		t = g
		u = h
		J = l
		goto h
	}
	F = g
	r = h
	s = l
s:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = -2139062144
	if (16843008-G|G)&Z != Z {
		ac = F
		ad = r
		ae = s
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	H = 4
	aa = r + H
	ab = s + H
	I = F - H
	if 3 < uint32(I) {
		F = I
		r = aa
		s = ab
		goto s
	}
	t = I
	u = aa
	J = ab
h:
	if t == 0 {
		O = u
		goto g
	}
	ac = t
	ad = u
	ae = J
t:
	K = ac
	v = ad
	L = ae
u:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(af)
	if af == 0 {
		goto v
	}
	N = 1
	ag = v + N
	ah = K - N
	if ah != 0 {
		K = ah
		v = ag
		L = L + N
		goto u
	}
	O = ag
g:
	i = 0
	n = O
d:
	if i != 0 {
		goto w
	}
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = aF & 15
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch P - 106 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if base.B2i32(P == 122)&base.B2i32(au == 104) == 0 {
		goto A
	}
B:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if av != 0 {
		goto C
	}
	aw = 0
D:
	if aw != 0 {
		goto c
	}
	if 3 <= uint32(f) {
		goto E
	}
	bh = Fn26226(m, 9163576, c+40, c+8, l2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if f == 0 {
		goto F
	}
	bn = Fn26226(m, 9176820, c+40, c+8, l2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	ax = 24280968
	bp = Fn26226(m, 9192062, c+40, c+8, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 24280968
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	br = int32(*(*uint16)(unsafe.Add(a, _consts[97])))
	*(*uint16)(unsafe.Add(a, uint32(b)+99)) = uint16(br)
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	*(*uint8)(unsafe.Add(a, uint32(b)+101)) = uint8(bs)
	k = b + 69
	if f == 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	bU = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(k))) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bV
	bW = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(k)+21)) = bX
	p = ax
f:
	bt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+71)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bv <= 0 {
		goto H
	}
i:
	Fn26206(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
k:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD & 15
	goto c
l:
	t = y
	u = d
	J = e
	goto h
m:
	g = y
	h = d
	l = e
	o = 1
	goto e
n:
	i = y
	n = d
	goto d
o:
	g = U
	h = z
	l = A
	o = 1
	goto e
p:
	g = W
	h = B
	l = C
	o = 1
	goto e
q:
	g = q
	h = D
	l = E
	o = 1
	goto e
r:
	i = g
	n = h
	goto d
v:
	i = K
	n = v
	goto d
w:
	base.MemoryFill(m, n, int32(0), i)
	goto x
z:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch a0 - 111 {
	case 0, 3:
		goto I
	default:
		goto c
	}
y:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aG - 97 {
	case 0, 15:
	default:
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ai != 0 {
		goto J
	}
	aj = 0
K:
	if aj != 0 {
		goto c
	}
	if 5 <= uint32(f) {
		goto L
	}
	if uint32(f) <= 1 {
		goto M
	}
	aJ = Fn26226(m, 9166273, c+40, c+8, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	aL = Fn26226(m, 9046041, c+40, c+8, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	aN = Fn26226(m, 9195159, c+40, c+8, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	aP = Fn26226(m, 9163576, c+40, c+8, l2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	ak = 9205428
	al = 28
N:
	aR = Fn26226(m, ak, c+40, c+8, l2)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(al+b))) = aR
O:
	am = 24280512
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am
	aT = int32(*(*uint16)(unsafe.Add(a, _consts[103])))
	*(*uint16)(unsafe.Add(a, uint32(b)+99)) = uint16(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	*(*uint8)(unsafe.Add(a, uint32(b)+101)) = uint8(aU)
	bB = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+69)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+77)) = bC
	bD = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+85)) = bD
	aV = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, uint32(b)+93)) = aV
	an = b + 69
	aW = Fn28022(m, an)
	a = m.M
	ao = aW + an
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+1))) = uint8(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	aZ = aY + 48
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(aZ)
	p = am
	goto f
J:
	aj = base.B2i32(ai != 95)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto b
M:
	aH = Fn26226(m, 9046041, c+40, c+8, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	if f == 0 {
		goto O
	}
	ak = 9195159
	al = 20
	goto N
I:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ap != 0 {
		goto P
	}
	aq = 0
Q:
	if aq != 0 {
		goto c
	}
	if 2 <= uint32(f) {
		goto R
	}
	if f != 1 {
		goto S
	}
	Q = 9173692
T:
	if S&255 != 0 {
		goto U
	}
	R = Fn26193(m, Q, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a6 {
		goto V
	}
	j = b + 69
	if f == 1 {
		goto W
	}
	bI = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(j)+21)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(j))) = bL
	w = R
X:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 1 {
		goto Y
	}
Z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+63)))
	if bd == 0 {
		goto aa
	}
ab:
	if as == 1 {
		goto ac
	}
ad:
	at = 24280740
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = at
	bf = int32(*(*uint16)(unsafe.Add(a, _consts[113])))
	*(*uint16)(unsafe.Add(a, uint32(b)+99)) = uint16(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	*(*uint8)(unsafe.Add(a, uint32(b)+101)) = uint8(bg)
	p = at
	goto f
P:
	aq = base.B2i32(ap != 95)
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = 9160210
	goto T
U:
	a1 = Fn26229(m, Q, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25474(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto b
V:
	Fn26206(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
W:
	bE = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(j)+21)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[117]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[118]))
	*(*int64)(unsafe.Add(a, uint32(j))) = bH
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+61)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+61)) = uint8(bb)
	w = ar
	goto X
Y:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+36)) = uint8(bc)
	*(*int64)(unsafe.Add(a, uint32(w)+44)) = 0
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1126769691
	be = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+63)) = uint8(be)
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(w)+52)) = 1
	goto ad
A:
	if P != 99 {
		goto c
	}
	if au&255 != 110 {
		goto c
	}
	goto B
C:
	aw = base.B2i32(av != 95)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto b
F:
	bj = Fn26226(m, 9192062, c+40, c+8, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 24280968
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bl = int32(*(*uint16)(unsafe.Add(a, _consts[97])))
	*(*uint16)(unsafe.Add(a, uint32(b)+99)) = uint16(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	*(*uint8)(unsafe.Add(a, uint32(b)+101)) = uint8(bm)
	bM = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+69)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+77)) = bN
	bO = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(b)+85)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(b)+90)) = bP
	p = 24280968
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	bQ = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(k))) = bQ
	bR = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(k)+21)) = bT
	p = ax
	goto f
H:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bw == 0 {
		goto b
	}
	goto i
	goto i
}
func Fn26574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, bx, b, ah, H, by, I, bz, bA, bB, i, ai, l, aj, bC, ak int32
	var al, am, an, ao, bD, j, bE, q, u, ap, aq, bF, ar, v, w, x int32
	var J, as, K, at, L, au, c, av, aw, ax, bG, ay, bH, bI, bJ, y int32
	var bK, az, aA, N, aB, bL, z, bM, bN, aC, r, bO, aD, aE, bP, bQ int32
	var d, h, bR, aF, bS, A, O, aG, bT, aH, aI, aJ, P, aK, Q, aL int32
	var aM, aN, aO, aP, B, aQ, bU, bV, bW, C, s, D, p, aR, aS, bX int32
	var aT, aU, aV, aW, bY, bZ, aX, aY, aZ, a0, R, a1, S, E, b0, b1 int32
	var a2, a3, a4, a5, b2, a6, b3, T, a7, a8, U, a9, V, b4, ba, b5 int32
	var bb, bc, bd, be, bf, b6, bg, bh, W, X, bi, bj, bk, Y, bl, F int32
	var Z, b7, aa, bm, bn, ab, bo, ac, bp, ad, bq, br, b8, t, b9, bs int32
	var ae, af, k, ag, bt, ca, cb, bu, bv, bw, e, f, g, n, o int32
	_, _, _ = bY, b7, ca
	G = 0
	bx = m.G0
	b = bx - 400
	m.G0 = b
	ah = 120
	base.MemoryFill(m, b+128, G, ah)
	base.MemoryFill(m, b, G, ah)
	H = 65535
	if l2 == G {
		n = b
		o = H
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < by {
		n = b
		o = H
		goto c
	}
	I = 1
	if 3 < l0 {
		e = l2
		f = b
		g = I
		goto a
	}
	if l1 == 0 {
		e = l2
		f = b
		g = I
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bz == 0 {
		e = l2
		f = b
		g = I
		goto a
	}
	bA = Fn26566(m, l2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto f
	}
	if bA == 0 {
		n = b
		o = H
		goto c
	}
	i = -3
j:
	ai = b + 128 + i
	l = int32(*(*int8)(unsafe.Add(a, uint32(l1+i+3))))
	if l == 0 {
		goto k
	}
	if uint32((l-97)&255) < 26 {
		goto l
	}
	aj = l
m:
	bC = base.I32_extend8_s(aj)
	*(*uint8)(unsafe.Add(a, uint32(ai+3))) = uint8(bC)
	if uint32((l-65)&255) < 26 {
		goto n
	}
	ak = l
o:
	*(*uint8)(unsafe.Add(a, uint32(i+b+3))) = uint8(ak)
	al = i + 1
	if al != 117 {
		i = al
		goto j
	}
	bv = l2
	bw = b
p:
	e = bv
	f = bw
	g = 12
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	n = f
	o = 65535
c:
	m.G0 = n + 400
	return o
f:
	return 0
k:
	am = i + b
	an = 3
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(am+an))) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(ai+an))) = uint8(ao)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bD == 60 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, _consts[127]))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aD = r + bO
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aE == 0 {
		ae = l0
		af = l2
		k = b
		ag = r
		goto g
	}
	if l0&-3 != 0 {
		ae = l0
		af = l2
		k = b
		ag = r
		goto g
	}
	bP = l0
	bQ = l2
	d = b
	h = aD + 4
	bR = r
	aF = aE
r:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch bS {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
b:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	bs = aF - 1
	if bs != 0 {
		h = h + b9
		aF = bs
		goto r
	}
	ae = bP
	af = bQ
	k = d
	ag = bR
g:
	*(*int32)(unsafe.Add(a, uint32(k)+336)) = k + 128
	*(*int32)(unsafe.Add(a, uint32(k)+340)) = 65535
	bt = 0
	ca = Fn26575(m, ag, bt, 1114112, bt, k+336, ae)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)+340))
	if bu != 65535 {
		n = k
		o = bu
		goto c
	}
	bv = af
	bw = k
	goto p
l:
	aj = l - 32
	goto m
n:
	ak = l | 32
	goto o
q:
	j = 12
	if l0 != 2 {
		e = l2
		f = b
		g = j
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(am+2))))
	if bE != 62 {
		e = l2
		f = b
		g = j
		goto a
	}
	q = i + 2
	if 3 <= uint32(q) {
		goto u
	}
	if i != 0 {
		e = l2
		f = b
		g = j
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ar = bF
	v = 2
v:
	if ar&255 != 45 {
		e = l2
		f = b
		g = j
		goto a
	}
	if 7 < uint32(i-v) {
		e = l2
		f = b
		g = j
		goto a
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(v+b))) = uint8(w)
	x = v + 1
	if uint32(x) < uint32(q) {
		goto w
	}
	c = w
x:
	if c < 64976 {
		goto h
	}
	av = 30
	if uint32(c) < 65008 {
		N = av
		goto i
	}
	if 1114111 < uint32(c) {
		goto h
	}
	aw = 65534
	if c&aw == aw {
		N = av
		goto i
	}
h:
	if c&-1024 == 55296 {
		goto y
	}
	ax = 32
z:
	if uint32(c) <= 55295 {
		goto A
	}
	if uint32(c) <= 65535 {
		goto B
	}
	if 1114111 < uint32(c) {
		y = 4756
		goto e
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[82]))))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bI<<1)+uint32(_consts[83]))))
	y = c&31 + bJ<<2
e:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[83]))))
	az = bK & 31
	if az == 18 {
		goto C
	}
	aA = az
D:
	N = aA
i:
	if uint32(x) < uint32(q) {
		goto E
	}
	aB = x
F:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(b+aB))) = uint8(bL)
	z = w
G:
	bM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[128])))
	bN = Fn28015(m, b|1, bM)
	a = m.M
	if bN == 0 {
		goto H
	}
	aC = z + 4
	if aC != 132 {
		z = aC
		goto G
	}
	e = l2
	f = b
	g = j
	goto a
u:
	u = i + 1
I:
	ap = u - 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u+b))))
	if aq == 45 {
		goto J
	}
	if 2 < uint32(u) {
		u = ap
		goto I
	}
J:
	ar = aq
	v = ap + 1
	goto v
w:
	J = x
	as = w
K:
	K = int32(*(*int8)(unsafe.Add(a, uint32(J+b))))
	if 10 <= uint32((K-48)&255) {
		goto L
	}
	at = -48
M:
	L = as<<4 + at + K
	if 1114111 < L {
		e = l2
		f = b
		g = j
		goto a
	}
	au = J + 1
	if uint32(au) < uint32(q) {
		J = au
		as = L
		goto K
	}
	c = L
	goto x
L:
	if 5 < uint32((K-97)&255) {
		e = l2
		f = b
		g = j
		goto a
	}
	at = -87
	goto M
y:
	ax = 31
	goto z
A:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[83]))))
	y = c&31 + bG<<2
	goto e
B:
	if uint32(c) < 56320 {
		goto N
	}
	ay = 0
O:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ay)+uint32(_consts[83]))))
	y = c&31 + bH<<2
	goto e
N:
	ay = 640
	goto O
C:
	aA = ax
	goto D
E:
	aB = q
	goto F
H:
	if N&255<<2 != z {
		e = l2
		f = b
		g = j
		goto a
	}
	n = b
	o = c
	goto c
d:
	if t != 65535 {
		n = d
		o = t
		goto c
	}
	goto b
t:
	C = h + 12
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	D = C + s<<1
	p = d + 128
P:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aR == 0 {
		goto Q
	}
	aS = 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bX == aR {
		D = D + aS
		p = p + aS
		goto P
	}
	t = 65535
	goto d
s:
	A = 0
R:
	O = d + 128 + A
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A+h+12))))
	if aG == 0 {
		goto S
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if aG == bT {
		A = A + 1
		goto R
	}
	goto b
S:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if aH == 0 {
		goto T
	}
	aI = 1
	aJ = 0
	P = O
	aK = (aH-aI)&65535 + aI
U:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if 10 <= uint32((Q-48)&255) {
		goto V
	}
	aL = -48
W:
	aM = 1
	aN = P + aM
	aO = Q + aL | aJ<<4
	aP = aK - aM
	if aP != 0 {
		aJ = aO
		P = aN
		aK = aP
		goto U
	}
	B = aO
	aQ = aN
X:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bU != 0 {
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(B) < uint32(bV) {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(bW) < uint32(B) {
		goto b
	}
	t = B
	goto d
T:
	B = 0
	aQ = O
	goto X
V:
	if 5 < uint32((Q-65)&255) {
		goto b
	}
	aL = -55
	goto W
Q:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = 0
	aW = d + 336
	bY = Fn26572(m, C, s, D+1, aV, d+320, d+288, d+256, aW, 64)
	a = m.M
	bZ = Fn28015(m, p, aW)
	a = m.M
	if bZ == aV {
		t = aU
		goto d
	}
	aX = 1
	aY = aU + aX
	if aT+aX <= aY {
		goto b
	}
	aZ = 1
	a0 = s - aZ
	R = a0 & 65535
	a1 = R << (uint(aZ) % 32)
	S = d + 320 + a1
	E = aY
Y:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(C+a1))))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	a2 = b1 + 1
	if uint32(b0) <= uint32(a2&65535) {
		goto Z
	}
	bb = R
	bc = S
	bd = a2
aa:
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(bd)
	be = d + 256 + bb<<2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	b6 = Fn28022(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be))) = b6 + bf + 1
	if s != 0 {
		goto ab
	}
	br = p
ac:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if b8 == 0 {
		t = E
		goto d
	}
ad:
	if base.B2i32(E == aT) == 0 {
		E = E + 1
		goto Y
	}
	goto b
Z:
	a3 = a0
	a4 = R
	a5 = S
ae:
	b2 = 0
	*(*uint16)(unsafe.Add(a, uint32(a5))) = uint16(b2)
	a6 = a4 << 2
	b3 = *(*int32)(unsafe.Add(a, uint32(d+288+a6)))
	*(*int32)(unsafe.Add(a, uint32(a6+(d+256)))) = b3
	T = 1
	a7 = a3 - T
	a8 = 65535
	U = a7 & a8
	a9 = U << (uint(T) % 32)
	V = a9 + (d + 320)
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	ba = b4 + T
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(a9+C))))
	if uint32(b5) <= uint32(ba&a8) {
		a3 = a7
		a4 = U
		a5 = V
		goto ae
	}
	bb = U
	bc = V
	bd = ba
	goto aa
ab:
	bg = 0
	bh = bg
	W = p
	X = bg
af:
	bi = *(*int32)(unsafe.Add(a, uint32(d+256+bh<<2)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if bj != 0 {
		goto ag
	}
	ac = W
	bp = X
ah:
	ad = bp + 1
	bq = ad & 65535
	if uint32(bq) < uint32(s) {
		bh = bq
		W = ac
		X = ad
		goto af
	}
	if 98 < uint32(ad&65535) {
		goto ad
	}
	br = ac
	goto ac
ag:
	bk = bi
	Y = W
	bl = X
	F = bj
ai:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	b7 = base.B2i32(Z == F&255)
	if Z == F&255 {
		goto aj
	}
	aa = 99
ak:
	bm = 1
	bn = Y + bm
	if Z == F&255 {
		goto al
	}
	ab = 9357320
am:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bo != 0 {
		bk = ab
		Y = bn
		bl = aa
		F = bo
		goto ai
	}
	ac = bn
	bp = aa
	goto ah
aj:
	aa = bl
	goto ak
al:
	ab = bk + bm
	goto am
}
func Fn27494(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, bi, d, e, f, bj, g, h, i, bk, j, k, l, bl, n, o int32
	var p, bm, q, r, s, bn, t, u, v, bo, w, x, y, bp, z, A int32
	var B, bq, C, D, b, E, br, F, G, H, bs, I, J, K, bt, L int32
	var N, O, bu, P, Q, R, bv, S, T, U, bw, V, W, X, bx, Y int32
	var Z, aa, by, ab, ac, ad, bz, ae, af, ag, bA, ah, ai, aj, bB, ak int32
	var al, am, bC, an, ao, ap, bD, aq, ar, as, bE, at, au, av, bF, aw int32
	var ax, ay, bG, az, aA, aB, bH, aC, aD, aE, bI, aF, aG, aH, bJ, aI int32
	var aJ, aK, bK, aL, aM, aN, bL, aO, aP, aQ, bM, aR, aS, aT, bN, aU int32
	var aV, aW, bO, aX, aY, aZ, bP, a0, a1, a2, bQ, a3, a4, a5, bR, a6 int32
	var a7, a8, bS, a9, ba, bb, bT, bc, bd, be, bU, bf, bg, bh, bV int32
	c = 4
	bi = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	d = l0 + c
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 8
	bj = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	g = l0 + f
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 12
	bk = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	j = l0 + i
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = 16
	bl = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = 20
	bm = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	q = l0 + p
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = 24
	bn = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	t = l0 + s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = 28
	bo = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = l0 + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = 32
	bp = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	z = l0 + y
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = 36
	bq = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	C = l0 + B
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	b = 0 - l2
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b&(E^br) ^ E
	*(*int32)(unsafe.Add(a, uint32(C))) = D ^ (D^bq)&b
	*(*int32)(unsafe.Add(a, uint32(z))) = A ^ (A^bp)&b
	*(*int32)(unsafe.Add(a, uint32(w))) = x ^ (x^bo)&b
	*(*int32)(unsafe.Add(a, uint32(t))) = u ^ (u^bn)&b
	*(*int32)(unsafe.Add(a, uint32(q))) = r ^ (r^bm)&b
	*(*int32)(unsafe.Add(a, uint32(n))) = o ^ (o^bl)&b
	*(*int32)(unsafe.Add(a, uint32(j))) = k ^ (k^bk)&b
	*(*int32)(unsafe.Add(a, uint32(g))) = h ^ (h^bj)&b
	*(*int32)(unsafe.Add(a, uint32(d))) = e ^ (e^bi)&b
	F = 40
	G = l0 + F
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	bs = *(*int32)(unsafe.Add(a, uint32(l1+F)))
	I = 44
	J = l0 + I
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	bt = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	L = 48
	N = l0 + L
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	P = 52
	Q = l0 + P
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	S = 56
	T = l0 + S
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	bw = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	V = 60
	W = l0 + V
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	bx = *(*int32)(unsafe.Add(a, uint32(l1+V)))
	Y = -64
	Z = l0 - Y
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	by = *(*int32)(unsafe.Add(a, uint32(l1-Y)))
	ab = 68
	ac = l0 + ab
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1+ab)))
	ae = 72
	af = l0 + ae
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1+ae)))
	ah = 76
	ai = l0 + ah
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1+ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = (aj^bB)&b ^ aj
	*(*int32)(unsafe.Add(a, uint32(af))) = ag ^ (ag^bA)&b
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad ^ (ad^bz)&b
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa ^ (aa^by)&b
	*(*int32)(unsafe.Add(a, uint32(W))) = X ^ (X^bx)&b
	*(*int32)(unsafe.Add(a, uint32(T))) = U ^ (U^bw)&b
	*(*int32)(unsafe.Add(a, uint32(Q))) = R ^ (R^bv)&b
	*(*int32)(unsafe.Add(a, uint32(N))) = O ^ (O^bu)&b
	*(*int32)(unsafe.Add(a, uint32(J))) = K ^ (K^bt)&b
	*(*int32)(unsafe.Add(a, uint32(G))) = H ^ (H^bs)&b
	ak = 80
	al = l0 + ak
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1+ak)))
	an = 84
	ao = l0 + an
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1+an)))
	aq = 88
	ar = l0 + aq
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	bE = *(*int32)(unsafe.Add(a, uint32(l1+aq)))
	at = 92
	au = l0 + at
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	bF = *(*int32)(unsafe.Add(a, uint32(l1+at)))
	aw = 96
	ax = l0 + aw
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1+aw)))
	az = 100
	aA = l0 + az
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	bH = *(*int32)(unsafe.Add(a, uint32(l1+az)))
	aC = 104
	aD = l0 + aC
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	bI = *(*int32)(unsafe.Add(a, uint32(l1+aC)))
	aF = 108
	aG = l0 + aF
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l1+aF)))
	aI = 112
	aJ = l0 + aI
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(l1+aI)))
	aL = 116
	aM = l0 + aL
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	bL = *(*int32)(unsafe.Add(a, uint32(l1+aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = (aN^bL)&b ^ aN
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK ^ (aK^bK)&b
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH ^ (aH^bJ)&b
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE ^ (aE^bI)&b
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB ^ (aB^bH)&b
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay ^ (ay^bG)&b
	*(*int32)(unsafe.Add(a, uint32(au))) = av ^ (av^bF)&b
	*(*int32)(unsafe.Add(a, uint32(ar))) = as ^ (as^bE)&b
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap ^ (ap^bD)&b
	*(*int32)(unsafe.Add(a, uint32(al))) = am ^ (am^bC)&b
	aO = 120
	aP = l0 + aO
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	bM = *(*int32)(unsafe.Add(a, uint32(l1+aO)))
	aR = 124
	aS = l0 + aR
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	bN = *(*int32)(unsafe.Add(a, uint32(l1+aR)))
	aU = 128
	aV = l0 + aU
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	bO = *(*int32)(unsafe.Add(a, uint32(l1+aU)))
	aX = 132
	aY = l0 + aX
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	bP = *(*int32)(unsafe.Add(a, uint32(l1+aX)))
	a0 = 136
	a1 = l0 + a0
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l1+a0)))
	a3 = 140
	a4 = l0 + a3
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	bR = *(*int32)(unsafe.Add(a, uint32(l1+a3)))
	a6 = 144
	a7 = l0 + a6
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	bS = *(*int32)(unsafe.Add(a, uint32(l1+a6)))
	a9 = 148
	ba = l0 + a9
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bT = *(*int32)(unsafe.Add(a, uint32(l1+a9)))
	bc = 152
	bd = l0 + bc
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bU = *(*int32)(unsafe.Add(a, uint32(l1+bc)))
	bf = 156
	bg = l0 + bf
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bV = *(*int32)(unsafe.Add(a, uint32(l1+bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = (bh^bV)&b ^ bh
	*(*int32)(unsafe.Add(a, uint32(bd))) = be ^ (be^bU)&b
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb ^ (bb^bT)&b
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8 ^ (a8^bS)&b
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5 ^ (a5^bR)&b
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2 ^ (a2^bQ)&b
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ ^ (aZ^bP)&b
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW ^ (aW^bO)&b
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT ^ (aT^bN)&b
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ ^ (aQ^bM)&b
	return
}
func Fn27942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aX, cD, b, cE, cF, al, x, S, c, t, aY, E, F, aZ, T, a0 int32
	var a1, z, a2, i, am, an, a3, a4, a5, cG, a6, ao, a7, a8, a9, ap int32
	var cH, ba, bb, bc, cI, bd, G, u, cJ, v, U, be, cK, V, cL, bf int32
	var aq, H, bg, bh, cM, ar, as, cN, bi, I, W, bj, X, A, bk, bl int32
	var cO, at, bm, Y, au, cP, bn, Z, cQ, aa, bo, cR, av, B, aw, bp int32
	var ab, e, J, bq, cS, K, j, C, cT, k, ax, ay, az, br, bs, bt int32
	var cU, bu, aA, bv, bw, bx, aB, cV, by, bz, bA, cW, bB, L, f, cX int32
	var bC, cY, bD, cZ, bE, w, bF, c0, ac, c1, c2, bG, c3, bH, bI, aC int32
	var aD, D, bJ, bK, c4, bL, bM, d, bN, ad, g, N, bO, c5, l, aE int32
	var aF, aG, bP, bQ, bR, c6, bS, aH, bT, bU, bV, aI, c7, bW, bX, bY int32
	var c8, bZ, O, n, c9, b0, da, b1, db, b2, aJ, ae, y, b3, dc, af int32
	var dd, de, df, ag, b4, b5, dg, b6, aK, dh, ah, ai, b7, di, o, aL int32
	var aM, b8, b9, ca, dj, cb, aN, cc, cd, ce, aO, dk, cf, cg, ch, dl int32
	var ci, P, p, dm, cj, dn, ck, do, aP, aQ, q, Q, dp, r, aR, aS int32
	var cl, cm, cn, dq, co, aT, cp, cq, cr, aU, dr, cs, ct, cu, ds, cv int32
	var R, s, dt, cw, du, cx, dv, cy, cz, aV, cA, dw, aj, cB, dx, cC int32
	var aW, ak, h int32
	_, _, _ = cX, dm, dt
	aX = 0
	cD = m.G0
	b = cD - 16
	m.G0 = b
	if l4&4 == aX {
		goto w
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cE != 46 {
		goto w
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cF != 46 {
		goto l
	}
w:
	al = l4 & 16
	x = l0
	S = l1
	c = l2
	t = l3
	aY = aX
H:
	E = 1
	F = Fn27941(m, x, S, b+8, l4)
	a = m.M
	switch F + 5 {
	case 0:
		goto I
	default:
	case 3:
		h = E
		goto a
	}
	if t == 0 {
		goto x
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if a2 < 0 {
		goto J
	}
	v = a2
	U = 1
K:
	if 0 < v {
		goto L
	}
x:
	h = base.B2i32(F != 0)
a:
	m.G0 = b + 16
	return h
M:
	aD = c
	D = T
N:
	bJ = J - D
	bK = Fn27941(m, D, bJ, b+8, l4)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bL = D + c4
	if bK == -5 {
		aW = aD
		ak = bL
		goto r
	}
	bM = bK
	d = aD
	bN = bL
O:
	ad = bM
	g = d
	N = bN
P:
	bO = 1
	if g == e {
		h = bO
		goto a
	}
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if c5 < 0 {
		goto Q
	}
	b1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	db = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	b2 = b1
	aJ = db
R:
	if aJ == 0 {
		h = bO
		goto a
	}
	ae = b2
	y = aJ
S:
	if al == 0 {
		af = y
		goto y
	}
	b3 = Fn27933(m, y, 1)
	a = m.M
	if b3 != y {
		af = b3
		goto y
	}
	dc = Fn27933(m, y, 0)
	a = m.M
	af = dc
y:
	switch ad + 4 {
	case 0:
		ag = ae
		goto s
	case 1:
		goto T
	default:
	}
	if ad == y {
		ag = ae
		goto s
	}
	if ad != af {
		goto z
	}
	ag = ae
s:
	b4 = ag + g
	b5 = Fn27941(m, N, J-N, b+8, l4)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b6 = N + dg
	if b5 == -5 {
		aW = b4
		ak = b6
		goto r
	}
	ad = b5
	g = b4
	N = b6
	goto P
l:
	h = 1
	goto a
A:
	bj = Fn28008(m, c, 0, t)
	a = m.M
	if bj != 0 {
		goto U
	}
	X = t
V:
	if uint32(X) < uint32(I) {
		h = E
		goto a
	}
	A = c + X
	bk = 0
	bl = base.B2i32(I != bk)
	if X == bk {
		goto W
	}
	if I == 0 {
		ab = bl
		e = A
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, _consts[129]))
	at = A
	bm = I
	Y = cO
X:
	au = at - 1
	cP = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if 0 <= cP {
		goto Y
	}
	if Y == 0 {
		goto Z
	}
	Z = Y
aa:
	cQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cQ == 0 {
		av = Z
		B = au
		goto B
	}
	aa = at - 1
ab:
	bo = aa - 1
	cR = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if -65 < cR {
		goto ac
	}
	if uint32(c) < uint32(aa) {
		aa = bo
		goto ab
	}
ac:
	av = Z
	B = bo + 1
B:
	aw = bm - 1
	bp = base.B2i32(aw != 0)
	if uint32(B) <= uint32(c) {
		ab = bp
		e = B
		goto t
	}
	if aw != 0 {
		at = B
		bm = aw
		Y = av
		goto X
	}
	ab = bp
	e = B
t:
	if ab != 0 {
		h = E
		goto a
	}
	J = x + W
	bq = Fn27941(m, J, z-W+1, b+8, l4)
	a = m.M
	if e != A {
		goto ad
	}
	bI = bq
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	aC = bI
C:
	if aC != 0 {
		goto l
	}
	if W < 2 {
		goto af
	}
	goto M
ag:
	aq = 1
	H = aq
	bg = 0
	bh = aq
ah:
	cM = Fn27941(m, x+H, z+aq-H, b+8, l4)
	a = m.M
	switch cM + 5 {
	case 0:
		goto ai
	default:
	case 3:
		goto l
	}
	ar = bh
	as = bg + 1
aj:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = H + cN
	if uint32(bi) <= uint32(z) {
		H = bi
		bg = as
		bh = ar
		goto ah
	}
	I = as
	W = ar
	goto A
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = 1
	T = x + aZ
	a0 = S - aZ
	a1 = Fn28008(m, T, 0, a0)
	a = m.M
	if a1 != 0 {
		goto ak
	}
	z = a0
al:
	if z != 0 {
		goto ag
	}
	I = 0
	W = 1
	goto A
ak:
	z = a1 - T
	goto al
L:
	if al == 0 {
		V = v
		goto D
	}
	be = Fn27933(m, v, 1)
	a = m.M
	if be != v {
		V = be
		goto D
	}
	cK = Fn27933(m, v, 0)
	a = m.M
	V = cK
D:
	switch F + 4 {
	case 0:
		goto u
	case 1:
		goto am
	default:
	}
	if v == F {
		goto u
	}
	if F != V {
		h = E
		goto a
	}
u:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = x + bf
	S = S - bf
	c = c + U
	t = t - U
	aY = U
	goto H
J:
	i = b + 12
	if c == 0 {
		goto an
	}
	if t == 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	an = base.I32_extend8_s(am)
	if 0 <= an {
		goto ao
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[129]))
	if a3 != 0 {
		goto ap
	}
	a4 = 25711880
	*(*int32)(unsafe.Add(a, _consts[129])) = a4
	a5 = a4
aq:
	cG = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cG == 0 {
		goto ar
	}
	a6 = am - 194
	if 50 < uint32(a6) {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[130])))
	if uint32(t) <= 3 {
		goto as
	}
at:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	a9 = int32(uint32(a8) >> 3)
	if 7 < uint32(a9-16|(a9+ao>>26)) {
		goto b
	}
	ap = a8 - 128 | ao<<6
	if 0 <= ap {
		goto au
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ba = cH - 128
	if 63 < uint32(ba) {
		goto b
	}
	bb = ap << 6
	bc = ba | bb
	if 0 <= bb {
		goto av
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bd = cI - 128
	if 63 < uint32(bd) {
		goto b
	}
	if i == 0 {
		G = 4
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bd | bc<<6
	u = 4
c:
	if u < 0 {
		goto x
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = cJ
	U = u
	goto K
an:
	u = 0
	goto c
m:
	u = G
	goto c
b:
	*(*int32)(unsafe.Add(a, _consts[73])) = 25
	G = -1
	goto m
ao:
	if i != 0 {
		goto aw
	}
ax:
	u = base.B2i32(an != 0)
	goto c
aw:
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	goto ax
ap:
	a5 = a3
	goto aq
ar:
	if i == 0 {
		G = 1
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an & 57343
	u = 1
	goto c
as:
	a7 = 6
	if ao<<(uint(t*a7-a7)%32) < 0 {
		goto b
	}
	goto at
au:
	if i == 0 {
		G = 2
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	u = 2
	goto c
av:
	if i == 0 {
		G = 3
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	u = 3
	goto c
am:
	cL = Fn27943(m, x, v, V)
	a = m.M
	if cL != 0 {
		goto u
	}
	h = E
	goto a
ai:
	ar = H + 1
	as = 0
	goto aj
U:
	X = bj - c
	goto V
W:
	ab = bl
	e = A
	goto t
Y:
	av = Y
	B = au
	goto B
Z:
	bn = 25711880
	*(*int32)(unsafe.Add(a, _consts[129])) = bn
	Z = bn
	goto aa
ad:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = J + cS
	j = e
	C = bq
ay:
	cT = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if cT < 0 {
		goto az
	}
	bD = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	bE = bD
	w = cZ
aA:
	if w <= 0 {
		aC = C
		goto C
	}
	if al == 0 {
		ac = w
		goto E
	}
	bF = Fn27933(m, w, 1)
	a = m.M
	if bF != w {
		ac = bF
		goto E
	}
	c0 = Fn27933(m, w, 0)
	a = m.M
	ac = c0
E:
	switch C + 4 {
	case 0:
		goto v
	case 1:
		goto aB
	default:
	}
	if w == C {
		goto v
	}
	if C != ac {
		goto l
	}
v:
	bG = Fn27941(m, K, z+T-K, b+8, l4)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bH = j + bE
	if A != bH {
		K = K + c3
		j = bH
		C = bG
		goto ay
	}
	bI = bG
	goto ae
az:
	k = b + 12
	ax = A - j
	if j == 0 {
		goto aC
	}
	if ax == 0 {
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	az = base.I32_extend8_s(ay)
	if 0 <= az {
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, _consts[129]))
	if br != 0 {
		goto aE
	}
	bs = 25711880
	*(*int32)(unsafe.Add(a, _consts[129])) = bs
	bt = bs
aF:
	cU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if cU == 0 {
		goto aG
	}
	bu = ay - 194
	if 50 < uint32(bu) {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bu<<2)+uint32(_consts[130])))
	if uint32(ax) <= 3 {
		goto aH
	}
aI:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	bx = int32(uint32(bw) >> 3)
	if 7 < uint32(bx-16|(bx+aA>>26)) {
		goto d
	}
	aB = bw - 128 | aA<<6
	if 0 <= aB {
		goto aJ
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	by = cV - 128
	if 63 < uint32(by) {
		goto d
	}
	bz = aB << 6
	bA = by | bz
	if 0 <= bz {
		goto aK
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	bB = cW - 128
	if 63 < uint32(bB) {
		goto d
	}
	if k == 0 {
		L = 4
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB | bA<<6
	f = 4
e:
	cX = base.B2i32(f < 0)
	if f < 0 {
		goto aL
	}
	bC = f
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	if f < 0 {
		aC = C
		goto C
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bE = f
	w = cY
	goto aA
aC:
	f = 0
	goto e
n:
	f = L
	goto e
d:
	*(*int32)(unsafe.Add(a, _consts[73])) = 25
	L = -1
	goto n
aD:
	if k != 0 {
		goto aN
	}
aO:
	f = base.B2i32(az != 0)
	goto e
aN:
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	goto aO
aE:
	bt = br
	goto aF
aG:
	if k == 0 {
		L = 1
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az & 57343
	f = 1
	goto e
aH:
	bv = 6
	if aA<<(uint(ax*bv-bv)%32) < 0 {
		goto d
	}
	goto aI
aJ:
	if k == 0 {
		L = 2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	f = 2
	goto e
aK:
	if k == 0 {
		L = 3
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	f = 3
	goto e
aL:
	bC = 1
	goto aM
aB:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c2 = Fn27943(m, K-c1, w, ac)
	a = m.M
	if c2 != 0 {
		goto v
	}
	goto l
af:
	h = 0
	goto a
aP:
	h = 0
	goto a
r:
	if uint32(ak) < uint32(J) {
		aD = aW
		D = ak
		goto N
	}
	goto aP
aQ:
	aW = aj
	ak = cC
	goto r
aR:
	aK = b + 4
	dh = m.G0
	ah = dh - 16
	m.G0 = ah
	ai = e - d
	if ai == 0 {
		goto aS
	}
	di = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if di < 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = 1
	do = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aP = do
F:
	m.G0 = ah + 16
	if aP <= 0 {
		goto aU
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = d + dw
G:
	cB = Fn27941(m, D, bJ, b+8, l4)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cC = D + dx
	if cB != -5 {
		bM = cB
		d = aj
		bN = cC
		goto O
	}
	goto aQ
Q:
	l = b + 12
	aE = e - g
	if g == 0 {
		goto aV
	}
	if aE == 0 {
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aG = base.I32_extend8_s(aF)
	if 0 <= aG {
		goto aW
	}
	bP = *(*int32)(unsafe.Add(a, _consts[129]))
	if bP != 0 {
		goto aX
	}
	bQ = 25711880
	*(*int32)(unsafe.Add(a, _consts[129])) = bQ
	bR = bQ
aY:
	c6 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if c6 == 0 {
		goto aZ
	}
	bS = aF - 194
	if 50 < uint32(bS) {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(bS<<2)+uint32(_consts[130])))
	if uint32(aE) <= 3 {
		goto a0
	}
a1:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bV = int32(uint32(bU) >> 3)
	if 7 < uint32(bV-16|(bV+aH>>26)) {
		goto f
	}
	aI = bU - 128 | aH<<6
	if 0 <= aI {
		goto a2
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bW = c7 - 128
	if 63 < uint32(bW) {
		goto f
	}
	bX = aI << 6
	bY = bW | bX
	if 0 <= bX {
		goto a3
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bZ = c8 - 128
	if 63 < uint32(bZ) {
		goto f
	}
	if l == 0 {
		O = 4
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bZ | bY<<6
	n = 4
g:
	c9 = base.B2i32(n < 0)
	if n < 0 {
		goto a4
	}
	b0 = n
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b0
	if c9 == 0 {
		goto a6
	}
	ae = 1
	y = -1
	goto S
aV:
	n = 0
	goto g
o:
	n = O
	goto g
f:
	*(*int32)(unsafe.Add(a, _consts[73])) = 25
	O = -1
	goto o
aW:
	if l != 0 {
		goto a7
	}
a8:
	n = base.B2i32(aG != 0)
	goto g
a7:
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	goto a8
aX:
	bR = bP
	goto aY
aZ:
	if l == 0 {
		O = 1
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aG & 57343
	n = 1
	goto g
a0:
	bT = 6
	if aH<<(uint(aE*bT-bT)%32) < 0 {
		goto f
	}
	goto a1
a2:
	if l == 0 {
		O = 2
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	n = 2
	goto g
a3:
	if l == 0 {
		O = 3
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bY
	n = 3
	goto g
a4:
	b0 = 1
	goto a5
a6:
	da = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b2 = n
	aJ = da
	goto R
z:
	goto aR
T:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	de = Fn27943(m, N-dd, y, af)
	a = m.M
	if de == 0 {
		goto z
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = df
	goto s
aS:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(aK))) = b7
	aP = b7
	goto F
aT:
	o = ah + 12
	if d == 0 {
		goto a9
	}
	if ai == 0 {
		goto h
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aM = base.I32_extend8_s(aL)
	if 0 <= aM {
		goto ba
	}
	b8 = *(*int32)(unsafe.Add(a, _consts[129]))
	if b8 != 0 {
		goto bb
	}
	b9 = 25711880
	*(*int32)(unsafe.Add(a, _consts[129])) = b9
	ca = b9
bc:
	dj = *(*int32)(unsafe.Add(a, uint32(ca)))
	if dj == 0 {
		goto bd
	}
	cb = aL - 194
	if 50 < uint32(cb) {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(cb<<2)+uint32(_consts[130])))
	if uint32(ai) <= 3 {
		goto be
	}
bf:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ce = int32(uint32(cd) >> 3)
	if 7 < uint32(ce-16|(ce+aN>>26)) {
		goto h
	}
	aO = cd - 128 | aN<<6
	if 0 <= aO {
		goto bg
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cf = dk - 128
	if 63 < uint32(cf) {
		goto h
	}
	cg = aO << 6
	ch = cf | cg
	if 0 <= cg {
		goto bh
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	ci = dl - 128
	if 63 < uint32(ci) {
		goto h
	}
	if o == 0 {
		P = 4
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ci | ch<<6
	p = 4
i:
	dm = base.B2i32(p < 0)
	if p < 0 {
		goto bi
	}
	cj = p
bj:
	*(*int32)(unsafe.Add(a, uint32(aK))) = cj
	dn = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if p < 0 {
		goto bk
	}
	ck = dn
bl:
	aP = ck
	goto F
a9:
	p = 0
	goto i
p:
	p = P
	goto i
h:
	*(*int32)(unsafe.Add(a, _consts[73])) = 25
	P = -1
	goto p
ba:
	if o != 0 {
		goto bm
	}
bn:
	p = base.B2i32(aM != 0)
	goto i
bm:
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	goto bn
bb:
	ca = b8
	goto bc
bd:
	if o == 0 {
		P = 1
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aM & 57343
	p = 1
	goto i
be:
	cc = 6
	if aN<<(uint(ai*cc-cc)%32) < 0 {
		goto h
	}
	goto bf
bg:
	if o == 0 {
		P = 2
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aO
	p = 2
	goto i
bh:
	if o == 0 {
		P = 3
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	p = 3
	goto i
bi:
	cj = 1
	goto bj
bk:
	ck = -1
	goto bl
aU:
	aQ = d + 1
	if aQ != e {
		goto bo
	}
	cA = aQ
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	aj = cA
	goto G
bo:
	q = aQ
	Q = e - 1 - d
bq:
	dp = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if dp < 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	dv = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	cy = dv
bs:
	if 0 <= cy {
		aj = q
		goto G
	}
	cz = 1
	aV = q + cz
	if aV != e {
		q = aV
		Q = Q - cz
		goto bq
	}
	cA = aV
	goto bp
br:
	r = b + 12
	if q == 0 {
		goto bt
	}
	if Q == 0 {
		goto j
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aS = base.I32_extend8_s(aR)
	if 0 <= aS {
		goto bu
	}
	cl = *(*int32)(unsafe.Add(a, _consts[129]))
	if cl != 0 {
		goto bv
	}
	cm = 25711880
	*(*int32)(unsafe.Add(a, _consts[129])) = cm
	cn = cm
bw:
	dq = *(*int32)(unsafe.Add(a, uint32(cn)))
	if dq == 0 {
		goto bx
	}
	co = aR - 194
	if 50 < uint32(co) {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(co<<2)+uint32(_consts[130])))
	if uint32(Q) <= 3 {
		goto by
	}
bz:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	cr = int32(uint32(cq) >> 3)
	if 7 < uint32(cr-16|(cr+aT>>26)) {
		goto j
	}
	aU = cq - 128 | aT<<6
	if 0 <= aU {
		goto bA
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	cs = dr - 128
	if 63 < uint32(cs) {
		goto j
	}
	ct = aU << 6
	cu = cs | ct
	if 0 <= ct {
		goto bB
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	cv = ds - 128
	if 63 < uint32(cv) {
		goto j
	}
	if r == 0 {
		R = 4
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cv | cu<<6
	s = 4
k:
	dt = base.B2i32(s < 0)
	if s < 0 {
		goto bC
	}
	cw = s
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cw
	du = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s < 0 {
		goto bE
	}
	cx = du
bF:
	cy = cx
	goto bs
bt:
	s = 0
	goto k
q:
	s = R
	goto k
j:
	*(*int32)(unsafe.Add(a, _consts[73])) = 25
	R = -1
	goto q
bu:
	if r != 0 {
		goto bG
	}
bH:
	s = base.B2i32(aS != 0)
	goto k
bG:
	*(*int32)(unsafe.Add(a, uint32(r))) = aR
	goto bH
bv:
	cn = cl
	goto bw
bx:
	if r == 0 {
		R = 1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aS & 57343
	s = 1
	goto k
by:
	cp = 6
	if aT<<(uint(Q*cp-cp)%32) < 0 {
		goto j
	}
	goto bz
bA:
	if r == 0 {
		R = 2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	s = 2
	goto k
bB:
	if r == 0 {
		R = 3
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cu
	s = 3
	goto k
bC:
	cw = 1
	goto bD
bE:
	cx = -1
	goto bF
}
func Fn28045(m *base.Module, l0 int32) {
	a := m.M
	var y, B, C, d, z, c, aI, h, aJ, j, D, aK, aL, r, Q, R int32
	var S, T, U, k, s, E, t, V, W, X, Y, f, Z, aa, aM, aN int32
	var aO, aP, F, G, e, b, p, aQ, aR, aS, ab, aT, ac, ad, aU, aV int32
	var A, u, l, H, aW, aX, v, ae, af, ag, ah, ai, n, w, I, x int32
	var aj, ak, g, al, am, aY, aZ, a0, a1, J, K, i, L, an, ao, ap int32
	var a2, N, aq, ar, q, O, as, at, au, a3, P, o, a4, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, a5, a6, aG, aH int32
	_, _, _, _, _, _, _ = aK, aN, aR, aU, aW, aZ, a5
	if l0 == 0 {
		goto b
	}
	y = l0 - 8
	B = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	C = B & -8
	d = y + C
	if B&1 != 0 {
		e = C
		b = y
		goto a
	}
	if B&2 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	c = y - z
	aI = *(*int32)(unsafe.Add(a, _consts[131]))
	if uint32(c) < uint32(aI) {
		goto b
	}
	h = C + z
	aJ = *(*int32)(unsafe.Add(a, _consts[132]))
	if aJ != c {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = 3
	if X&Y != Y {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X & -2
	*(*int32)(unsafe.Add(a, _consts[133])) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 1
	return
b:
	return
a:
	if uint32(d) <= uint32(b) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p&1 == 0 {
		goto b
	}
	if p&2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p & -2
	*(*int32)(unsafe.Add(a, uint32(e+b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	i = e
j:
	if uint32(i) <= 255 {
		goto k
	}
	if uint32(i) <= 16777215 {
		goto l
	}
	q = 31
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	O = q << 2
	as = *(*int32)(unsafe.Add(a, _consts[134]))
	at = int32(1) << (uint(q) % 32)
	if as&at == 0 {
		goto n
	}
	if q != 31 {
		goto o
	}
	au = 0
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[135])))
	P = i << (uint(au) % 32)
	o = a3
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if a4&-8 == i {
		goto r
	}
	av = o + int32(uint32(P)>>29)&4
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if aw != 0 {
		P = P << 1
		o = aw
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(av+16))) = b
	ax = 24
	ay = o
	az = 8
s:
	aB = az
	aC = ax
	aD = b
	aE = ay
	aF = b
t:
	*(*int32)(unsafe.Add(a, uint32(aC+b))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(aB+b))) = aF
	a5 = 25714492
	a6 = *(*int32)(unsafe.Add(a, _consts[136]))
	aG = a6 - 1
	if aG != 0 {
		goto u
	}
	aH = -1
v:
	*(*int32)(unsafe.Add(a, _consts[136])) = aH
	goto b
d:
	if r == 0 {
		e = h
		b = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aa = Z << 2
	aM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[135])))
	if aM == c {
		goto w
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if c == aP {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = f
y:
	if f == 0 {
		e = h
		b = c
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F != 0 {
		goto A
	}
B:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if G == 0 {
		e = h
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = f
	e = h
	b = c
	goto a
C:
	f = 0
	goto d
D:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	e = h
	b = c
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(z) <= 255 {
		goto E
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != c {
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R != 0 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S == 0 {
		goto C
	}
	T = S
	U = c + 16
H:
	s = T
	t = U
	k = s
	E = t
f:
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if V != 0 {
		s = V
		t = k + 20
		k = s
		E = t
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if W != 0 {
		s = W
		t = k + 16
		k = s
		E = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	f = k
	goto d
E:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != D {
		goto D
	}
	aK = 25714460
	aL = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = aL & base.I32_rotl(int32(-2), int32(uint32(z)>>3))
	e = h
	b = c
	goto a
F:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Q
	f = j
	goto d
G:
	T = R
	U = c + 20
	goto H
w:
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[135]))) = f
	if f != 0 {
		goto z
	}
	aN = 25714464
	aO = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = aO & base.I32_rotl(int32(-2), Z)
	e = h
	b = c
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = f
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = f
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(u+b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u | 1
	if b != ad {
		i = u
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = u
	return
e:
	if v == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+28))
	am = al << 2
	aY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[135])))
	if aY == d {
		goto I
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if d == a1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
K:
	if g == 0 {
		goto c
	}
L:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J != 0 {
		goto M
	}
N:
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = g
	goto c
O:
	g = 0
	goto e
i:
	aQ = *(*int32)(unsafe.Add(a, _consts[138]))
	if aQ == d {
		goto P
	}
	ad = *(*int32)(unsafe.Add(a, _consts[132]))
	if ad == d {
		goto Q
	}
	u = p&-8 + e
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(p) <= 255 {
		goto R
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != d {
		goto S
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if af != 0 {
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ag == 0 {
		goto O
	}
	ah = ag
	ai = d + 16
U:
	w = ah
	x = ai
	n = w
	I = x
g:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aj != 0 {
		w = aj
		x = n + 20
		n = w
		I = x
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ak != 0 {
		w = ak
		x = n + 16
		n = w
		I = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	g = n
	goto e
P:
	*(*int32)(unsafe.Add(a, _consts[138])) = b
	aR = 25714472
	aS = *(*int32)(unsafe.Add(a, _consts[139]))
	ab = aS + e
	*(*int32)(unsafe.Add(a, _consts[139])) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab | 1
	aT = *(*int32)(unsafe.Add(a, _consts[132]))
	if b != aT {
		goto b
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = ac
	*(*int32)(unsafe.Add(a, _consts[132])) = ac
	return
Q:
	*(*int32)(unsafe.Add(a, _consts[132])) = b
	aU = 25714468
	aV = *(*int32)(unsafe.Add(a, _consts[133]))
	A = aV + e
	*(*int32)(unsafe.Add(a, _consts[133])) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A | 1
	*(*int32)(unsafe.Add(a, uint32(A+b))) = A
	return
R:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if H != l {
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
		*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
		goto c
	}
	aW = 25714460
	aX = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = aX & base.I32_rotl(int32(-2), int32(uint32(p)>>3))
	goto c
S:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae
	g = l
	goto e
T:
	ah = af
	ai = d + 20
	goto U
I:
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[135]))) = g
	if g != 0 {
		goto L
	}
	aZ = 25714464
	a0 = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, _consts[134])) = a0 & base.I32_rotl(int32(-2), al)
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = g
	goto N
k:
	L = i & 248
	an = L + 25714500
	ao = *(*int32)(unsafe.Add(a, _consts[137]))
	ap = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	if ao&ap == 0 {
		goto V
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[140])))
	N = a2
W:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[140]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	return
V:
	*(*int32)(unsafe.Add(a, _consts[137])) = int32(int64(ap) | int64(ao))
	N = an
	goto W
l:
	aq = base.I32_clz(int32(uint32(i) >> 8))
	ar = 1
	q = int32(uint32(i)>>(uint(38-aq)%32))&ar | aq<<(uint(ar)%32) ^ 62
	goto m
r:
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	aB = 24
	aC = 8
	aD = o
	aE = aA
	aF = 0
	goto t
n:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[135]))) = b
	*(*int32)(unsafe.Add(a, _consts[134])) = int32(int64(as) | int64(at))
	ax = 24
	ay = O + 25714764
	az = 8
	goto s
o:
	au = 25 - int32(uint32(q)>>1)
	goto p
u:
	aH = aG
	goto v
}
