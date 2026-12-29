//go:build !arm64 && !amd64

package p66

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p65"
	"unsafe"
)

func Fn600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, K, f, z, c, b, i, p, A, L, j, k, B, N, l, q int32
	var C, r, D, s, t, u, E, g, O, P, v, Q, w, n, x, R int32
	var y, S, T, F, G, U, V, H, d, e, I, J, h int32
	o = 0
	K = m.G0
	f = K - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l3)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == -2147483648 {
		h = o
		goto b
	}
	c = l0
	b = o
	i = z
e:
	if 0 <= i {
		d = c
		e = b
		goto a
	}
	switch int32(uint32(i+2147418112) >> 16) {
	case 0, 2, 8, 9, 10, 11, 12, 13, 21, 22, 29, 30, 41, 42, 43, 45, 47, 49, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		d = c
		e = b
		goto a
	case 1, 7, 14, 25, 33, 34, 35, 38:
		goto f
	case 3, 32:
		goto g
	case 4, 27, 28:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 15:
		goto k
	case 16, 17, 18, 19:
		goto l
	case 20:
		goto m
	case 23:
		goto n
	case 24:
		goto o
	case 26, 60, 61, 62:
		goto p
	case 31:
		goto q
	case 36, 37, 39:
		goto r
	case 40, 44, 46, 48, 50:
		goto s
	default:
		h = 170
	}
b:
	m.G0 = f + 16
	return h
t:
	h = 0
	goto b
a:
	I = d + 4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J != -2147483648 {
		c = I
		b = e
		i = J
		goto e
	}
	goto t
n:
	if uint32(i+2145910769) < 2 {
		goto u
	}
	H = 0
v:
	d = c + H
	e = b
	goto a
r:
	j = f + 12
	k = f + 8
	B = 0
	N = m.G0
	l = N - 16
	m.G0 = l
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = q + 4
	D = r
	s = 2147483647
	t = q
	u = B
	E = B
w:
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 4
	g = Fn614(m, j, l+12, k, l4, l2, l3)
	a = m.M
	if g < 0 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	if Q < g {
		goto y
	}
z:
	if u < g {
		goto A
	}
	w = u
B:
	if v < s {
		goto C
	}
	n = s
D:
	if g != v {
		goto E
	}
	x = E
F:
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = R | g
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if S<<16 == -2147418112 {
		D = y
		s = n
		t = y
		u = w
		E = x
		goto w
	}
	if x == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	T = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	if uint32(w) <= uint32(T) {
		F = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(k))) = 200
d:
	G = 0
H:
	m.G0 = l + 16
	if G != 0 {
		goto I
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = V
	goto b
s:
	A = c + 4
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	d = A + L<<2
	e = b
	goto a
i:
	d = c + 12
	e = b
	goto a
p:
	d = c + 8
	e = b
	goto a
h:
	d = c + 4
	e = b
	goto a
j:
	d = c + 16
	e = b
	goto a
m:
	d = c + 12
	e = b + 1
	goto a
l:
	d = c + 8
	e = b + 1
	goto a
k:
	d = c + 4
	e = b + 1
	goto a
g:
	d = c + 8
	e = b
	goto a
q:
	d = c + 4
	e = b
	goto a
f:
	d = c
	e = b + 1
	goto a
o:
	if 0 < b {
		goto J
	}
	p = 0
	if l1 == p {
		h = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	h = p
	goto b
J:
	d = c
	e = b - 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	G = 1
	goto H
x:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O == 0 {
		goto K
	}
L:
	P = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	if P != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+84)) = C
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(k))) = 125
	goto L
y:
	*(*int32)(unsafe.Add(a, uint32(l3)+168)) = g
	goto z
A:
	w = g
	goto B
C:
	n = v
	goto D
E:
	x = 1
	goto F
G:
	F = 65535
	goto c
I:
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = U
	e = b
	goto a
u:
	H = 4
	goto v
}
func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, u, c, e, p, f, q, g, h, i, r, b, v, w, j, x int32
	var k, d, l, y, n, z, A, s, t int32
	o = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = e + 4
	q = f
	g = 2147483647
	h = e
	i = o
	r = o
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 4
	b = Fn614(m, l0, c+12, l1, l2, l3, l4)
	a = m.M
	if b < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l4)+168))
	if x < b {
		goto e
	}
f:
	if i < b {
		goto g
	}
	k = i
h:
	if j < g {
		goto i
	}
	d = g
j:
	if b != j {
		goto k
	}
	l = r
l:
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y | b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if z<<16 == -2147418112 {
		q = n
		g = d
		h = n
		i = k
		r = l
		goto c
	}
	if l == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	A = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	if uint32(k) <= uint32(A) {
		s = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(l1))) = 200
b:
	t = 0
n:
	m.G0 = c + 16
	return t
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	t = 1
	goto n
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v == 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(a, uint32(l4)+84))
	if w != -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+84)) = p
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 125
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+168)) = b
	goto f
g:
	k = b
	goto h
i:
	d = j
	goto j
k:
	l = 1
	goto l
m:
	s = 65535
	goto a
}
func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ab, cq, b, a9, ba, d, X, g, az, e, L, bb, y, c, cr, j int32
	var u, ac, bc, bd, cs, aA, I, J, be, ct, bf, bg, ad, ae, cu, aB int32
	var aC, bh, aD, cv, K, bi, h, f, af, aE, bj, cw, cx, cy, cz, bk int32
	var i, k, bl, bm, N, aF, cA, bn, ag, bo, cB, ah, aG, bp, aH, bq int32
	var aI, aJ, aK, br, O, cC, cD, aL, cE, aM, ai, aN, cF, aO, cG, cH int32
	var bs, bt, cI, aj, bu, cJ, aP, cK, bv, T, bw, cL, cM, aQ, aR, bx int32
	var by, bz, bA, aS, bB, bC, cN, aT, bD, aU, cO, cP, cQ, cR, ak, cS int32
	var bE, cT, z, al, cU, aV, bF, am, aW, aX, bG, bH, P, bI, l, p int32
	var an, bJ, bK, cV, bL, A, B, bM, cW, bN, bO, ao, bP, aY, cX, bQ int32
	var ap, bR, bS, bT, cY, Y, cZ, Q, c0, aZ, c1, bU, a0, a1, a2, bV int32
	var aq, ar, bW, c2, bX, bY, c3, c4, U, c5, c6, n, q, as, bZ, b0 int32
	var c7, b1, C, D, b2, c8, b3, b4, a3, b5, R, at, V, b6, c9, Z int32
	var da, S, db, a4, dc, dd, de, b7, a5, a6, a7, b8, au, av, b9, df int32
	var ca, cb, dg, dh, W, di, cc, dj, aw, aa, dk, cd, ce, a8, E, x int32
	var F, r, s, v, w, cf, dl, cg, ch, o, t, ax, ci, cj, dm, ck int32
	var G, H, cl, dn, cm, cn, ay, co, cp int32
	ab = 0
	cq = m.G0
	b = cq - 32
	m.G0 = b
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ba + 1
	if ba <= 2000 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 135
c:
	cp = -1
M:
	m.G0 = b + 32
	return cp
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 125
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = co
	cp = g
	goto M
L:
	d = a9
	X = ab
	g = ab
	az = ab
	e = ab
N:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= L {
		goto O
	}
	y = 1
	c = 0
	switch int32(uint32(L+2147418112) >> 16) {
	case 0, 24:
		co = d
		goto x
	case 1, 25, 33:
		b5 = c
		goto y
	case 2:
		goto P
	case 3:
		goto Q
	case 4:
		goto R
	case 5:
		goto S
	case 6:
		goto T
	case 7:
		goto U
	case 8, 21, 43, 45, 47, 49:
		r = c
		s = c
		v = g
		w = e
		goto b
	case 9, 13:
		goto V
	default:
		goto d
	case 11, 22:
		E = y
		x = y
		F = e
		goto e
	case 14:
		goto W
	case 15:
		goto X
	case 16, 17, 18, 19:
		R = c
		at = 12
		goto k
	case 20:
		goto Y
	case 23:
		goto Z
	case 26:
		goto aa
	case 31:
		goto ab
	case 32:
		goto z
	case 34, 35, 38:
		goto ac
	case 36, 37, 39:
		goto ad
	case 40, 44, 46, 48, 50:
		goto ae
	case 41, 42:
		goto af
	case 57, 58, 59:
		aw = c
		aa = y
		goto A
	case 60, 61, 62:
		goto ag
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 190
	goto c
af:
	ch = 0
	o = d
	t = ch
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	ci = int32(uint32(ax) >> 16)
	switch ci - 32768 {
	case 0:
		ck = 0
		goto B
	case 1:
		goto ai
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto aj
	case 3:
		goto ak
	default:
	case 13:
		goto al
	case 24:
		goto am
	case 25:
		goto an
	case 41, 45, 47, 49, 51:
		goto ao
	}
	if ax < 0 {
		G = o
		H = t
		goto f
	}
	cm = o
	cn = t
ap:
	o = cm + 4
	t = cn
	goto ah
aq:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cg = dl + 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cg
	d = cg
	X = r
	g = cf
	az = s
	e = s + w
	goto N
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 187
	goto c
b:
	cf = r + v
	if cf < 65536 {
		goto aq
	}
	goto C
e:
	if g^2147483647 < x {
		goto C
	}
	r = x
	s = E
	v = g
	w = F
	goto b
O:
	bb = 1
	E = bb
	x = bb
	F = e
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 4
	E = y
	x = y
	F = e
	goto e
A:
	if X == 0 {
		goto p
	}
	if aa == 0 {
		goto p
	}
	dk = base.I32_div_u_s(g^2147483647, X)
	if uint32(aa-1) <= uint32(dk) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 187
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 8
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cc == 65536 {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = dj
	aa = cc
	goto A
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + at
	V = b + 24
	b6 = b + 28
	c9 = m.G0
	Z = c9 - 16
	m.G0 = Z
	da = *(*int32)(unsafe.Add(a, uint32(l5)+128))
	S = da + R<<3
	if R <= 0 {
		goto q
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if db&32 != 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if a4&1073741824 != 0 {
		W = -1
		goto l
	}
	if 0 <= a4 {
		goto q
	}
	dc = *(*int32)(unsafe.Add(a, uint32(V)))
	dd = Fn615(m, dc, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = dd
	de = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(b6))) = de
	W = a4 & 65535
l:
	m.G0 = Z + 16
	if W < 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = di
	x = W
	F = e
	goto e
y:
	R = b5
	at = 4
	goto k
U:
	b5 = L & 65535
	goto y
Y:
	R = c
	at = 16
	goto k
W:
	R = c
	at = 4
	goto k
X:
	n = d + 4
	q = 0
ar:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	bZ = int32(uint32(as) >> 16)
	switch bZ - 32768 {
	case 0:
		b1 = 0
		goto D
	case 1:
		goto as
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto at
	case 3:
		goto au
	default:
	case 13:
		goto av
	case 24:
		goto aw
	case 25:
		goto ax
	case 41, 45, 47, 49, 51:
		goto ay
	}
	if as < 0 {
		C = n
		D = q
		goto g
	}
	b3 = n
	b4 = q
az:
	n = b3 + 4
	q = b4
	goto ar
m:
	cU = *(*int32)(unsafe.Add(a, uint32(l5)+112))
	if uint32(cU) < uint32(z) {
		goto aA
	}
	if z == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l5)+120))
	bF = *(*int32)(unsafe.Add(a, uint32(aV)))
	if bF == -2147483648 {
		P = aV
		goto E
	}
	am = aV
	aW = bF
aB:
	if aW&-65536 == -2147155968 {
		goto aC
	}
	if z|-2146959360 == aW {
		P = am
		goto E
	}
	aX = am
aD:
	bG = aX + 4
	bH = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bH != -2147483648 {
		am = bG
		aW = bH
		goto aB
	}
	P = bG
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	bI = P + 4
	l = bI
	p = 0
aE:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	bJ = int32(uint32(an) >> 16)
	switch bJ - 32768 {
	case 0:
		bL = 0
		goto F
	case 1:
		goto aF
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto aG
	case 3:
		goto aH
	default:
	case 13:
		goto aI
	case 24:
		goto aJ
	case 25:
		goto aK
	case 41, 45, 47, 49, 51:
		goto aL
	}
	if an < 0 {
		A = l
		B = p
		goto h
	}
	bN = l
	bO = p
aM:
	l = bN + 4
	p = bO
	goto aE
G:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 4
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = bE
	al = cT
	goto m
ab:
	bE = L & 65535
	goto G
P:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+105)))
	if cQ&2 != 0 {
		goto d
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cR&32 != 0 {
		goto d
	}
	ak = L & 65535
	if 9 < uint32(ak) {
		bE = ak
		goto G
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l5+44+ak<<2)))
	z = ak
	al = cS
	goto m
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 8
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if bu == 0 {
		goto H
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(l5)+96))
	bv = c
	T = cK
	bw = bu
aN:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(T+8))))
	if cL == aP {
		goto aO
	}
	aT = bw
aP:
	bD = bv + 1
	if uint32(bD) < uint32(aT&65535) {
		bv = bD
		T = T + 12
		bw = aT
		goto aN
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = aj
	*(*int32)(unsafe.Add(a, uint32(l2))) = 115
	goto c
Q:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+105)))
	if cI&2 != 0 {
		goto d
	}
	goto z
ad:
	ag = b + 24
	bo = 0
	cB = m.G0
	ah = cB - 16
	m.G0 = ah
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	bp = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = aG + 4
	bq = aH
	aI = 2147483647
	aJ = aG
	aK = bo
	br = bo
aQ:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bq + 4
	O = Fn614(m, ag, ah+12, l2, l3, l4, l5)
	a = m.M
	if O < 0 {
		goto aR
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(l5)+168))
	if cE < O {
		goto aS
	}
aT:
	if aK < O {
		goto aU
	}
	aM = aK
aV:
	if aL < aI {
		goto aW
	}
	ai = aI
aX:
	if O != aL {
		goto aY
	}
	aN = br
aZ:
	cF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cF | O
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(aO)+2)))
	if cG<<16 == -2147418112 {
		bq = aO
		aI = ai
		aJ = aO
		aK = aM
		br = aN
		goto aQ
	}
	if aN == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ai
	cH = *(*int32)(unsafe.Add(a, uint32(l5)+164))
	if uint32(aM) <= uint32(cH) {
		bs = ai
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(l2))) = 200
J:
	bt = 0
a1:
	m.G0 = ah + 16
	if bt != 0 {
		r = c
		s = c
		v = g
		w = e
		goto b
	}
	goto c
ac:
	aC = d + 4
	bh = b + 24
	aD = 0
	cv = m.G0
	K = cv - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aD
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bi == -2147483648 {
		N = aD
		goto j
	}
	h = aC
	f = aD
	af = bi
a2:
	if 0 <= af {
		i = h
		k = f
		goto a
	}
	switch int32(uint32(af+2147418112) >> 16) {
	case 0, 2, 8, 9, 10, 11, 12, 13, 21, 22, 29, 30, 41, 42, 43, 45, 47, 49, 51, 52, 53, 54, 55, 56, 57, 58, 59:
		i = h
		k = f
		goto a
	case 1, 7, 14, 25, 33, 34, 35, 38:
		goto a3
	case 3, 32:
		goto a4
	case 4, 27, 28:
		goto a5
	case 5:
		goto a6
	case 6:
		goto a7
	case 15:
		goto a8
	case 16, 17, 18, 19:
		goto a9
	case 20:
		goto ba
	case 23:
		goto bb
	case 24:
		goto bc
	case 26, 60, 61, 62:
		goto bd
	case 31:
		goto be
	case 36, 37, 39:
		goto bf
	case 40, 44, 46, 48, 50:
		goto bg
	default:
		N = 170
	}
j:
	m.G0 = K + 16
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	if N != 0 {
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bn = base.I32_rotl(cA+2144075776, int32(16))
	if 9 <= uint32(bn) {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF + 4
	r = 0
	s = c
	v = g
	w = e
	goto b
Z:
	ae = L & 65535
	switch ae - 17 {
	case 0:
		E = y
		x = 2
		F = e
		goto e
	default:
	case 5:
		goto c
	}
	if 16 < uint32(ae-6) {
		goto bi
	}
	if ae != 14 {
		goto K
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l5)+104))
	if cu&524288 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 136
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 16
	r = c
	s = c
	v = g
	w = e
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 12
	r = c
	s = c
	v = g
	w = e
	goto b
V:
	j = d
	u = 0
bj:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = int32(uint32(ac) >> 16)
	switch bc - 32768 {
	case 0:
		aA = 0
		goto r
	case 1:
		goto bk
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto bl
	case 3:
		goto bm
	default:
	case 13:
		goto bn
	case 24:
		goto bo
	case 25:
		goto bp
	case 41, 45, 47, 49, 51:
		goto bq
	}
	if ac < 0 {
		I = j
		J = u
		goto i
	}
	bf = j
	bg = u
br:
	j = bf + 4
	u = bg
	goto bj
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 8
	r = c
	s = c
	v = g
	w = e
	goto b
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + cr<<2 + 4
	r = c
	s = c
	v = g
	w = e
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	if ad != 0 {
		E = y
		x = y
		F = e
		goto e
	}
	goto o
i:
	be = bc & 32767
	if 63 < uint32(be) {
		goto bs
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[0]))))
	bf = I + ct<<2
	bg = J
	goto br
r:
	ad = aA
	goto s
bn:
	aA = j
	goto r
bp:
	if u == 0 {
		goto bt
	}
	I = j
	J = u - 1
	goto i
bk:
	if 1|u != 0 {
		I = j
		J = u
		goto i
	}
	aA = j
	goto r
bl:
	I = j
	J = u + 1
	goto i
bq:
	cs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = j + cs<<2
	J = u
	goto i
bo:
	switch ac&65535 - 15 {
	case 0, 1:
		goto bu
	default:
		I = j
		J = u
		goto i
	case 12, 13:
		goto bv
	}
bm:
	if 9 < uint32(ac&65534) {
		goto bw
	}
	bd = 0
bx:
	I = j + bd
	J = u
	goto i
bw:
	bd = 4
	goto bx
bv:
	I = j + 8
	J = u
	goto i
bu:
	I = j + 4
	J = u
	goto i
bt:
	ad = j
	goto s
bs:
	ad = 0
	goto s
bi:
	r = 0
	s = c
	v = g
	w = e
	goto b
K:
	aB = 1
	if !(uint32(aB) < uint32(ae-15)) {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 4
		E = y
		x = aB
		F = e
		goto e
	}
	E = y
	x = aB
	F = e
	goto e
by:
	N = 0
	goto j
a:
	bl = i + 4
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bm != -2147483648 {
		h = bl
		f = k
		af = bm
		goto a2
	}
	goto by
bb:
	if uint32(af+2145910769) < 2 {
		goto bz
	}
	bk = 0
bA:
	i = h + bk
	k = f
	goto a
bf:
	cx = Fn610(m, K+12, K+8, l3, l4, l5)
	a = m.M
	if cx != 0 {
		goto bB
	}
	cz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	N = cz
	goto j
bg:
	bj = h + 4
	cw = *(*int32)(unsafe.Add(a, uint32(bj)))
	i = bj + cw<<2
	k = f
	goto a
a6:
	i = h + 12
	k = f
	goto a
bd:
	i = h + 8
	k = f
	goto a
a5:
	i = h + 4
	k = f
	goto a
a7:
	i = h + 16
	k = f
	goto a
ba:
	i = h + 12
	k = f + 1
	goto a
a9:
	i = h + 8
	k = f + 1
	goto a
a8:
	i = h + 4
	k = f + 1
	goto a
a4:
	i = h + 8
	k = f
	goto a
be:
	i = h + 4
	k = f
	goto a
a3:
	i = h
	k = f + 1
	goto a
bc:
	if 0 < f {
		goto bC
	}
	aE = 0
	if bh == aE {
		N = aE
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = h
	N = aE
	goto j
bC:
	i = h
	k = f - 1
	goto a
bB:
	cy = *(*int32)(unsafe.Add(a, uint32(K)+12))
	i = cy
	k = f
	goto a
bz:
	bk = 4
	goto bA
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF + 12
	r = 0
	s = c
	v = g
	w = e
	goto b
bh:
	if uint32(bn-9) < 3 {
		goto bD
	}
	r = 0
	s = c
	v = g
	w = e
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bs
	bt = 1
	goto a1
aR:
	cC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cC == 0 {
		goto bE
	}
bF:
	cD = *(*int32)(unsafe.Add(a, uint32(l5)+84))
	if cD != -1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = bp
	goto J
bE:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 125
	goto bF
aS:
	*(*int32)(unsafe.Add(a, uint32(l5)+168)) = O
	goto aT
aU:
	aM = O
	goto aV
aW:
	ai = aL
	goto aX
aY:
	aN = 1
	goto aZ
a0:
	bs = 65535
	goto I
bG:
	if L&-65536 == -2145320960 {
		z = aU
		al = aj
		goto m
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(T+10))))
	if cO != 0 {
		goto d
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if cP&32 == 0 {
		z = aU
		al = aj
		goto m
	}
	goto d
bH:
	aU = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if aU != 0 {
		goto bG
	}
	goto H
aO:
	cM = *(*int32)(unsafe.Add(a, uint32(T)))
	if aP != 0 {
		goto bI
	}
bJ:
	bC = 0
bK:
	if bC == 0 {
		goto bH
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	aT = cN
	goto aP
bI:
	aQ = cJ + aj
	aR = cM
	bx = aP
bL:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if by != bz {
		goto bM
	}
	aS = 1
	bB = bx - aS
	if bB != 0 {
		aQ = aQ + aS
		aR = aR + aS
		bx = bB
		goto bL
	}
	goto bJ
bM:
	if uint32(bz) < uint32(by) {
		goto bN
	}
	bA = -1
bO:
	bC = bA
	goto bK
bN:
	bA = 1
	goto bO
aA:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 115
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = al
	goto c
aC:
	aX = am + 4
	goto aD
t:
	if ao == 0 {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if base.B2i32(uint32(P) < uint32(bP))&base.B2i32(uint32(bP) < uint32(ao)) != 0 {
		goto d
	}
	if l4 != 0 {
		goto bP
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bI
	ap = b + 12
	bR = b + 28
	bS = 16
	bT = b + bS
	cY = m.G0
	Y = cY - bS
	m.G0 = Y
	cZ = *(*int32)(unsafe.Add(a, uint32(l5)+128))
	Q = cZ + z<<3
	if z <= 0 {
		goto u
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+110)))
	if c0&32 != 0 {
		goto u
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aZ&1073741824 != 0 {
		U = -1
		goto n
	}
	if 0 <= aZ {
		goto u
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(bR))) = c1
	U = aZ & 65535
n:
	m.G0 = Y + 16
	if U < 0 {
		goto bR
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	E = c6
	x = U
	F = e
	goto e
h:
	bM = bJ & 32767
	if 63 < uint32(bM) {
		goto bS
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[0]))))
	bN = A + cW<<2
	bO = B
	goto aM
F:
	ao = bL
	goto t
aI:
	A = l
	B = p
	goto h
aK:
	if p == 0 {
		goto bT
	}
	A = l
	B = p - 1
	goto h
aF:
	if 2|p != 0 {
		A = l
		B = p
		goto h
	}
	bL = l
	goto F
aG:
	A = l
	B = p + 1
	goto h
aL:
	cV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A = l + cV<<2
	B = p
	goto h
aJ:
	switch an&65535 - 15 {
	case 0, 1:
		goto bU
	default:
		A = l
		B = p
		goto h
	case 12, 13:
		goto bV
	}
aH:
	if 9 < uint32(an&65534) {
		goto bW
	}
	bK = 0
bX:
	A = l + bK
	B = p
	goto h
bW:
	bK = 4
	goto bX
bV:
	A = l + 8
	B = p
	goto h
bU:
	A = l + 4
	B = p
	goto h
bT:
	ao = l
	goto t
bS:
	ao = 0
	goto t
bP:
	aY = l4
bY:
	cX = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if cX == P {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if bQ != 0 {
		aY = bQ
		goto bY
	}
	goto bQ
u:
	bU = Fn614(m, ap, Y+12, l2, l3, bT, l5)
	a = m.M
	if 0 <= bU {
		goto bZ
	}
b0:
	bY = -1
	if z <= 0 {
		U = bY
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = c3 | 1073741824
	U = bY
	goto n
b1:
	if 0 < z {
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(bR))) = aq
	U = ar
	goto n
bZ:
	a0 = 2147483647
	a1 = -1
	a2 = bU
b4:
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if bV < a0 {
		goto b5
	}
	aq = a0
b6:
	if a1 < a2 {
		goto b7
	}
	ar = a1
b8:
	bW = *(*int32)(unsafe.Add(a, uint32(ap)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if c2 == -2145845248 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bW + 4
	bX = Fn614(m, ap, Y+12, l2, l3, bT, l5)
	a = m.M
	if 0 <= bX {
		a0 = aq
		a1 = ar
		a2 = bX
		goto b4
	}
	goto b0
b5:
	aq = bV
	goto b6
b7:
	ar = a2
	goto b8
b2:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aq
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar | c4 | -2147483648
	goto b3
bR:
	c5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c5 == 0 {
		goto d
	}
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a3
	r = c
	s = c
	v = g
	w = e
	goto b
g:
	b2 = bZ & 32767
	if 63 < uint32(b2) {
		goto b9
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[0]))))
	b3 = C + c8<<2
	b4 = D
	goto az
D:
	a3 = b1
	goto v
av:
	C = n
	D = q
	goto g
ax:
	if q == 0 {
		goto ca
	}
	C = n
	D = q - 1
	goto g
as:
	if 2|q != 0 {
		C = n
		D = q
		goto g
	}
	b1 = n
	goto D
at:
	C = n
	D = q + 1
	goto g
ay:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	C = n + c7<<2
	D = q
	goto g
aw:
	switch as&65535 - 15 {
	case 0, 1:
		goto cb
	default:
		C = n
		D = q
		goto g
	case 12, 13:
		goto cc
	}
au:
	if 9 < uint32(as&65534) {
		goto cd
	}
	b0 = 0
ce:
	C = n + b0
	D = q
	goto g
cd:
	b0 = 4
	goto ce
cc:
	C = n + 8
	D = q
	goto g
cb:
	C = n + 4
	D = q
	goto g
ca:
	a3 = n
	goto v
b9:
	a3 = 0
	goto v
q:
	b7 = Fn614(m, V, Z+12, l2, l3, l4, l5)
	a = m.M
	if 0 <= b7 {
		goto cf
	}
cg:
	cb = -1
	if R <= 0 {
		W = cb
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = dg | 1073741824
	W = cb
	goto l
ch:
	if 0 < R {
		goto ci
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(b6))) = au
	W = av
	goto l
cf:
	a5 = 2147483647
	a6 = -1
	a7 = b7
ck:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if b8 < a5 {
		goto cl
	}
	au = a5
cm:
	if a6 < a7 {
		goto cn
	}
	av = a6
co:
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	df = *(*int32)(unsafe.Add(a, uint32(b9)))
	if df == -2145845248 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b9 + 4
	ca = Fn614(m, V, Z+12, l2, l3, l4, l5)
	a = m.M
	if 0 <= ca {
		a5 = au
		a6 = av
		a7 = ca
		goto ck
	}
	goto cg
cl:
	au = b8
	goto cm
cn:
	av = a7
	goto co
ci:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = au
	dh = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = av | dh | -2147483648
	goto cj
p:
	if aw != 0 {
		goto cp
	}
	cd = az
cq:
	ce = e - cd
	if aw != 0 {
		goto cr
	}
	a8 = 0
cs:
	if aa == 0 {
		goto ct
	}
	E = a8
	x = (aa - 1) * X
	F = ce
	goto e
cp:
	cd = 0
	goto cq
cr:
	a8 = (aw - 1) * az
	goto cs
ct:
	r = c
	s = a8
	v = g - X
	w = ce
	goto b
w:
	if ay != 0 {
		co = ay
		goto x
	}
	goto o
f:
	cl = ci & 32767
	if 63 < uint32(cl) {
		goto cu
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[0]))))
	cm = G + dn<<2
	cn = H
	goto ap
B:
	ay = ck
	goto w
al:
	G = o
	H = t
	goto f
an:
	if t == 0 {
		goto cv
	}
	G = o
	H = t - 1
	goto f
ai:
	if ch|t != 0 {
		G = o
		H = t
		goto f
	}
	ck = o
	goto B
aj:
	G = o
	H = t + 1
	goto f
ao:
	dm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	G = o + dm<<2
	H = t
	goto f
am:
	switch ax&65535 - 15 {
	case 0, 1:
		goto cw
	default:
		G = o
		H = t
		goto f
	case 12, 13:
		goto cx
	}
ak:
	if 9 < uint32(ax&65534) {
		goto cy
	}
	cj = 0
cz:
	G = o + cj
	H = t
	goto f
cy:
	cj = 4
	goto cz
cx:
	G = o + 8
	H = t
	goto f
cw:
	G = o + 4
	H = t
	goto f
cv:
	ay = o
	goto w
cu:
	ay = 0
	goto w
}
func Fn616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, g, D, f, E, l, F, b, c, i, r, s, G, t, d, e int32
	var u, H, v, w, n, I, x, o, p, q, y, j, k, z, J, A int32
	var B, K, L, h int32
	C = m.G0
	g = C - 16
	m.G0 = g
	D = *(*int32)(unsafe.Add(a, uint32(l7)+128))
	f = D + l5<<3
	if l5 <= 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+110)))
	if E&32 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l&1073741824 != 0 {
		h = -1
		goto b
	}
	if 0 <= l {
		goto c
	}
	if l2 != 0 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	h = l & 65535
b:
	m.G0 = g + 16
	return h
c:
	x = Fn614(m, l0, g+12, l3, l4, l6, l7)
	a = m.M
	if 0 <= x {
		goto h
	}
i:
	B = -1
	if l5 <= 0 {
		h = B
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K | 1073741824
	h = B
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = F
	c = 0
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	r = int32(uint32(i) >> 16)
	switch r - 32768 {
	case 0:
		t = 0
		goto e
	case 1:
		goto k
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto l
	case 3:
		goto m
	default:
	case 13:
		goto n
	case 24:
		goto o
	case 25:
		goto p
	case 41, 45, 47, 49, 51:
		goto q
	}
	if i < 0 {
		d = b
		e = c
		goto a
	}
	v = b
	w = c
r:
	b = v + 4
	c = w
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto g
a:
	u = r & 32767
	if 63 < uint32(u) {
		goto s
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[0]))))
	v = d + H<<2
	w = e
	goto r
e:
	n = t
	goto d
n:
	d = b
	e = c
	goto a
p:
	if c == 0 {
		goto t
	}
	d = b
	e = c - 1
	goto a
k:
	if 2|c != 0 {
		d = b
		e = c
		goto a
	}
	t = b
	goto e
l:
	d = b
	e = c + 1
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = b + G<<2
	e = c
	goto a
o:
	switch i&65535 - 15 {
	case 0, 1:
		goto u
	default:
		d = b
		e = c
		goto a
	case 12, 13:
		goto v
	}
m:
	if 9 < uint32(i&65534) {
		goto w
	}
	s = 0
x:
	d = b + s
	e = c
	goto a
w:
	s = 4
	goto x
v:
	d = b + 8
	e = c
	goto a
u:
	d = b + 4
	e = c
	goto a
t:
	n = b
	goto d
s:
	n = 0
	goto d
y:
	if 0 < l5 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	h = k
	goto b
h:
	o = 2147483647
	p = -1
	q = x
B:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y < o {
		goto C
	}
	j = o
D:
	if p < q {
		goto E
	}
	k = p
F:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if J == -2145845248 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 4
	A = Fn614(m, l0, g+12, l3, l4, l6, l7)
	a = m.M
	if 0 <= A {
		o = j
		p = k
		q = A
		goto B
	}
	goto i
C:
	j = y
	goto D
E:
	k = q
	goto F
z:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k | L | -2147483648
	goto A
}
func Fn2962(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var cj, g, ck, cl, aE, b, Y, C, Z, aF, aa, ab, aG, aH, aI, aJ int32
	var cm, cn, aK, co, l, aL, n, h, d, D, y, ac, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, j, k int32
	var cp, a4, ad, a5, a6, cq, t, a7, cr, cs, a8, a9, E, ct, ba, F int32
	var bb, ae, cu, u, bc, cv, cw, c, o, i, G, bd, r, af, be, bf int32
	var cx, bg, bh, bi, ag, cy, cz, ah, bj, cA, bk, bl, bm, H, ai, bn int32
	var bo, cB, I, bp, bq, aj, cC, J, cD, br, bs, bt, K, ak, bu, bv int32
	var cE, L, bw, bx, e, by int32
	var bz, al, bA, p, bB, bC, am, bD, bE, cF, bF, bG, bH, bI, bJ, bK int64
	var bL, bM, bN, bO, bP, f, an, s, ao, q, v, bQ, N, bR, bS, O int64
	var ap, aq, bT, bU, bV, bW, bX, bY, bZ, b0, ar, z, w, b1, as, at int64
	var b2, P, b3, b4, b5, Q, au, av, aw, R, S, ax, ay, az, T, cG int64
	var A, aA, aB, b6, b7, b8, b9, U, V, ca, aC, cb, cc, cd, aD, x int64
	var ce, W, cf, cg, ch, ci, B, X int64
	_ = cn
	cj = m.G0
	g = cj - 32
	m.G0 = g
	if base.F64_eq(l0, float64(0)) != 0 {
		goto i
	}
	bz = base.I64_reinterpret_f64(l0)
	if bz < 0 {
		goto j
	}
	al = bz
	b = l1
	Y = 0
k:
	bA = al & 4503599627370495
	C = base.I32_wrap_i64(int64(uint64(al)>>52)) & 2047
	if C != 0 {
		goto l
	}
	p = bA
m:
	bB = 1
	bC = p << (uint(bB) % 64)
	am = bC | bB
	if C != 0 {
		goto n
	}
	Z = -1074
o:
	aF = Z - 1
	if C != 0 {
		goto p
	}
	bD = base.I64_clz(am & 9007199254740991)
	aa = -1065 - base.I32_wrap_i64(bD)
	bE = am << (uint(53-(bD^63)) % 64)
q:
	ab = g + 16
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 0
	aG = aa - 10
	aH = 3
	aI = (base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-aG), float64(0.30102999566398114))))+347)>>(uint(aH)%32) + 1
	aJ = aI << 4
	cm = int32(*(*int16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1]))))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cm
	cF = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(ab))) = cF
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 348 - aI<<(uint(aH)%32)
	cn = base.B2i32(p == 4503599627370496)
	if p == 4503599627370496 {
		goto r
	}
	bF = bC - 1
s:
	if p == 4503599627370496 {
		goto t
	}
	aK = aF
u:
	bG = bF << (uint(base.I64_extend_i32_u(aK-aG)) % 64)
	bH = bE << 10
	co = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bI = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if p == 0 {
		goto v
	}
	bJ = 0
	bK = p
w:
	bL = 1
	bM = bJ + bL
	bN = bK << (uint(bL) % 64)
	if 0 <= bN {
		bJ = bM
		bK = bN
		goto w
	}
	bO = bM & 4294967295
x:
	bP = p << (uint(bO) % 64)
	f = 32
	an = int64(uint64(bP) >> (uint(f) % 64))
	s = int64(uint64(bI) >> (uint(f) % 64))
	ao = an * s
	q = 4294967295
	v = bI & q
	bQ = an * v
	N = int64(uint64(bQ) >> (uint(f) % 64))
	bR = bP & q
	bS = bR * s
	O = int64(uint64(bS) >> (uint(f) % 64))
	ap = bQ&q + int64(uint64(v*bR)>>(uint(f)%64)) + bS&q
	aq = 2147483648
	bT = int64(uint64(bG) >> (uint(f) % 64))
	bU = v * bT
	bV = int64(uint64(bU) >> (uint(f) % 64))
	bW = bT * s
	bX = bG & q
	bY = s * bX
	bZ = int64(uint64(bY) >> (uint(f) % 64))
	b0 = bU&q + int64(uint64(v*bX)>>(uint(f)%64)) + bY&q
	ar = 1
	z = base.I64_extend_i32_u(-54 - (aa + co))
	w = ar << (uint(z) % 64)
	b1 = w - ar
	as = int64(uint64(bH) >> (uint(f) % 64))
	at = s * as
	b2 = v * as
	P = int64(uint64(b2) >> (uint(f) % 64))
	b3 = 4294966272
	b4 = bH & b3
	b5 = s * b4
	Q = int64(uint64(b5) >> (uint(f) % 64))
	au = b5 & b3
	av = b2 & q
	aw = int64(uint64(v*b4) >> (uint(f) % 64))
	R = at + P + Q + int64(uint64(au+(av+aw)+aq)>>(uint(f)%64)) - ar
	l = base.I32_wrap_i64(int64(uint64(R) >> (uint(z) % 64)))
	if uint32(l) < 10 {
		n = 1
		goto d
	}
	if uint32(l) < 100 {
		n = 2
		goto d
	}
	if uint32(l) < 1000 {
		n = 3
		goto d
	}
	if uint32(l) < 10000 {
		n = 4
		goto d
	}
	if uint32(l) < 100000 {
		n = 5
		goto d
	}
	if uint32(l) < 1000000 {
		n = 6
		goto d
	}
	if uint32(l) < 10000000 {
		n = 7
		goto d
	}
	if uint32(l) < 100000000 {
		n = 8
		goto d
	}
	if uint32(l) < 1000000000 {
		goto y
	}
	aL = 10
z:
	n = aL
d:
	h = l1 + 127
	S = R - (ao + N + O + int64(uint64(ap+aq)>>(uint(f)%64)))
	ax = R + (bV + bW + bZ + int64(uint64(b0+aq)>>(uint(f)%64)) ^ -1)
	ay = R & b1
	d = l
	D = n
	y = b
	ac = n << 3
A:
	switch D - 1 {
	case 0:
		j = d
		k = 0
		goto c
	case 1:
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
	case 8:
		goto I
	case 9:
		goto J
	default:
	}
	aC = ax
	cb = ay
	a8 = D
	a9 = 20852592 - ac
	E = y
K:
	cc = cb * 10
	cd = int64(uint64(cc) >> (uint(z) % 64))
	if b == E {
		goto L
	}
M:
	ct = base.I32_wrap_i64(cd) + 48
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ct)
	ba = E + 1
	if ba != h {
		F = ba
		goto e
	}
	c = h - b
b:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = o + c
	if o < 0 {
		goto f
	}
	if 21 < i {
		goto f
	}
	if o == 0 {
		e = i
		goto a
	}
	G = c + b
	if uint32(G+o) < uint32(h) {
		goto N
	}
	bd = h - G
	if bd == 0 {
		e = i
		goto a
	}
	base.MemoryFill(m, G, int32(48), bd)
	e = i
a:
	by = e + Y
O:
	m.G0 = g + 32
	return by
i:
	ck = 48
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ck)
	by = 1
	goto O
j:
	cl = 45
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(cl)
	aE = 1
	al = base.I64_reinterpret_f64(l0) ^ int64(-9223372036854775807-1)
	b = l1 + aE
	Y = aE
	goto k
l:
	p = bA | 4503599627370496
	goto m
n:
	Z = C - 1075
	goto o
p:
	aa = aF
	bE = am
	goto q
r:
	bF = 18014398509481983
	goto s
t:
	aK = Z - 2
	goto u
v:
	bO = 64
	goto x
y:
	aL = 9
	goto z
P:
	cq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cq + a6
	t = ad - b
	if uint64(S) <= uint64(T) {
		c = t
		goto b
	}
	cG = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[3])))
	A = cG << (uint(z) % 64)
	if uint64(ax-T) < uint64(A) {
		c = t
		goto b
	}
	aA = 2147483648
	aB = 32
	b6 = int64(uint64(au+aw+av+aA) >> (uint(aB) % 64))
	b7 = ay + A
	b8 = b7 + az
	b9 = int64(uint64(ap+aA) >> (uint(aB) % 64))
	a7 = t + b - 1
	U = 0
	V = b6 + (P + Q) + at
Q:
	ca = U + b8
	if base.B2i32(uint64(V+(b9+(N+O)+ao+T^-1)) <= uint64(U+(b7+O+N+b9+s*(an-as)-Q-P-b6+az+1)))&base.B2i32(uint64(S) <= uint64(ca)) != 0 {
		c = t
		goto b
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	cs = cr - 1
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(cs)
	if uint64(S) <= uint64(ca) {
		c = t
		goto b
	}
	if uint64(A) <= uint64(V+(-2-(b8+(bV+bZ+int64(uint64(b0+aA)>>(uint(aB)%64))+bW)))) {
		U = U + A
		V = V - A
		goto Q
	}
	c = t
	goto b
c:
	if b == y {
		goto R
	}
S:
	cp = j + 48
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cp)
	a4 = y + 1
	if a4 != h {
		ad = a4
		goto g
	}
	c = h - b
	goto b
B:
	a2 = 10
	a3 = base.I32_div_u_s(d, a2)
	j = a3
	k = d - a3*a2
	goto c
C:
	a0 = 100
	a1 = base.I32_div_u_s(d, a0)
	j = a1
	k = d - a1*a0
	goto c
D:
	aY = 1000
	aZ = base.I32_div_u_s(d, aY)
	j = aZ
	k = d - aZ*aY
	goto c
E:
	aW = 10000
	aX = base.I32_div_u_s(d, aW)
	j = aX
	k = d - aX*aW
	goto c
F:
	aU = 100000
	aV = base.I32_div_u_s(d, aU)
	j = aV
	k = d - aV*aU
	goto c
G:
	aS = 1000000
	aT = base.I32_div_u_s(d, aS)
	j = aT
	k = d - aT*aS
	goto c
H:
	aQ = 10000000
	aR = base.I32_div_u_s(d, aQ)
	j = aR
	k = d - aR*aQ
	goto c
I:
	aO = 100000000
	aP = base.I32_div_u_s(d, aO)
	j = aP
	k = d - aP*aO
	goto c
J:
	aM = 1000000000
	aN = base.I32_div_u_s(d, aM)
	j = aN
	k = d - aN*aM
	goto c
g:
	a5 = ac - 8
	a6 = D - 1
	az = base.I64_extend_i32_u(k) << (uint(z) % 64)
	T = az + ay
	if uint64(ax) < uint64(T) {
		d = k
		D = a6
		y = ad
		ac = a5
		goto A
	}
	goto P
R:
	if j == 0 {
		ad = b
		goto g
	}
	goto S
T:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cu + ae
	if ae+1 <= -9 {
		goto U
	}
	u = F - b
	if uint64(aD-x) < uint64(w) {
		c = u
		goto b
	}
	ce = *(*int64)(unsafe.Add(a, uint32(bb)))
	W = ce * S
	if uint64(W) <= uint64(x) {
		c = u
		goto b
	}
	cf = 0
	cg = 2147483648
	ch = 32
	ci = x + w
	bc = u + b - 1
	B = ci
	X = cf
V:
	if base.B2i32(uint64(X+(W-x)) <= uint64(B+(cf-ce*(P+Q+int64(uint64(au+aw+av+cg)>>(uint(ch)%64))+at+(N+O+int64(uint64(ap+cg)>>(uint(ch)%64))+ao^-1)))))&base.B2i32(uint64(W) <= uint64(B)) != 0 {
		c = u
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	cw = cv - 1
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(cw)
	if uint64(W) <= uint64(B) {
		c = u
		goto b
	}
	if uint64(w) <= uint64(X+(aC*10-ci)) {
		B = B + w
		X = X - w
		goto V
	}
	c = u
	goto b
e:
	bb = a9 + 8
	ae = a8 - 1
	aD = aC * 10
	x = cc & b1
	if uint64(aD) <= uint64(x) {
		aC = aD
		cb = x
		a8 = ae
		a9 = bb
		E = F
		goto K
	}
	goto T
L:
	if cd&255 == 0 {
		F = b
		goto e
	}
	goto M
U:
	c = F - b
	goto b
f:
	r = i - 1
	if uint32(r) <= 20 {
		goto W
	}
	bg = 5
	if uint32(i+bg) <= uint32(bg) {
		goto X
	}
	bj = 1
	if c == bj {
		goto Y
	}
	bq = b + 2
	aj = c - 1
	if uint32(h) <= uint32(bq+aj) {
		goto Z
	}
	if aj != 0 {
		goto aa
	}
ab:
	cC = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cC)
	J = c + b
	cD = 101
	*(*uint8)(unsafe.Add(a, uint32(J+1))) = uint8(cD)
	if uint32(J+6) < uint32(h) {
		goto ac
	}
	bx = 0
ad:
	e = bx + c + 2
	goto a
N:
	if o == 0 {
		e = i
		goto a
	}
	base.MemoryFill(m, G, int32(48), o)
	e = i
	goto a
W:
	af = i + b
	be = af + 1
	if uint32(h) <= uint32(be-o) {
		goto ae
	}
	bf = 0 - o
	if bf != 0 {
		goto af
	}
ag:
	cx = 46
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(cx)
	e = c + 1
	goto a
ae:
	e = c
	goto a
af:
	base.MemoryCopy(m, be, af, bf)
	goto ag
X:
	bh = 2 - i
	bi = b + bh
	if uint32(h) <= uint32(bi+c) {
		goto ah
	}
	ag = b + 2
	if uint32(h) <= uint32(ag) {
		goto ai
	}
	if c != 0 {
		goto aj
	}
ak:
	cy = 48
	*(*uint8)(unsafe.Add(a, uint32(l1+Y))) = uint8(cy)
	cz = 46
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cz)
	if i == 0 {
		goto h
	}
	ah = 0 - i
	if uint32(h) <= uint32(ag+ah) {
		goto al
	}
	if ah == 0 {
		goto h
	}
	base.MemoryFill(m, ag, int32(48), ah)
h:
	e = c + bh
	goto a
ah:
	e = c
	goto a
ai:
	e = c
	goto a
aj:
	base.MemoryCopy(m, bi, b, c)
	goto ak
al:
	e = c
	goto a
Y:
	if uint32(h) <= uint32(b+1) {
		e = bj
		goto a
	}
	cA = 101
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(cA)
	if uint32(h) <= uint32(b+6) {
		e = 2
		goto a
	}
	bk = 0
	if r < bk {
		goto am
	}
	bl = 43
an:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bl)
	bm = r >> 31
	H = r ^ bm - bm
	ai = bk
ao:
	bn = 10
	bo = base.I32_div_u_s(H, bn)
	cB = H - bo*bn | 48
	*(*uint8)(unsafe.Add(a, uint32(ai+g+18))) = uint8(cB)
	I = ai - 1
	if 9 < uint32(H) {
		H = bo
		ai = I
		goto ao
	}
	bp = 0 - I
	if bp != 0 {
		goto ap
	}
aq:
	e = 3 - I
	goto a
am:
	bl = 45
	goto an
ap:
	base.MemoryCopy(m, b+3, I+g+19, bp)
	goto aq
Z:
	e = c
	goto a
aa:
	base.MemoryCopy(m, bq, b+1, aj)
	goto ab
ac:
	br = 0
	if r < br {
		goto ar
	}
	bs = 43
as:
	*(*uint8)(unsafe.Add(a, uint32(J+2))) = uint8(bs)
	bt = r >> 31
	K = r ^ bt - bt
	ak = br
at:
	bu = 10
	bv = base.I32_div_u_s(K, bu)
	cE = K - bv*bu | 48
	*(*uint8)(unsafe.Add(a, uint32(ak+g+18))) = uint8(cE)
	L = ak - 1
	if 9 < uint32(K) {
		K = bv
		ak = L
		goto at
	}
	bw = 0 - L
	if bw != 0 {
		goto au
	}
av:
	bx = 1 - L
	goto ad
ar:
	bs = 45
	goto as
au:
	base.MemoryCopy(m, J+3, L+g+19, bw)
	goto av
}
func Fn3117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var iZ, uB, bG, uC, b, uD, Q, uE, uF, i0, i1, uG, uH, uI, e4, e5 int32
	var uJ, uK, uL, uM, a8, i2, i3, uN, ca, uO, J, uP, uQ, c, e6, cb int32
	var e7, i4, e8, e9, i5, i6, i7, i8, uR, uS, i9, uT, aq, ja, ar, R int32
	var r, cc, bH, fa, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm int32
	var jn, jo, jp, jq, jr, js, ae, af, uU, jt, fb, ju, jv, uV, a9, jw int32
	var uW, uX, jx, jy, cd, uY, jz, ce, jA, fc, uZ, ba, jB, u0, u1, d int32
	var aC, Y, cf, jC, aV, fd, jD, jE, u2, jF, jG, jH, fe, u3, u4, ff int32
	var jI, u5, jJ, jK, jL, cg, fg, jM, jN, u6, ch, jO, jP, fh, u7, ci int32
	var u8, jQ, jR, jS, cj, fi, jT, jU, u9, ck, jV, jW, x, fj, jX, jY int32
	var va, cl, vb, K, vc, vd, e, fk, cm, fl, jZ, fm, fn, j0, j1, j2 int32
	var j3, ve, vf, j4, vg, as, j5, at, S, s, cn, bI, fo, j6, j7, j8 int32
	var j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ag int32
	var ah, vh, ko, fp, kp, kq, vi, bb, kr, vj, vk, ks, kt, co, vl, ku int32
	var cp, kv, fq, vm, bc, kw, vn, vo, f, aD, Z, cq, kx, aW, fr, ky int32
	var kz, vp, kA, kB, kC, fs, vq, vr, ft, kD, vs, kE, kF, kG, cr, fu int32
	var kH, kI, vt, cs, kJ, kK, fv, vu, ct, vv, kL, kM, kN, cu, fw, kO int32
	var kP, vw, cv, kQ, kR, y, fx, vx, kS, vy, kT, vz, kU, vA, kV, vB int32
	var kW, vC, kX, vD, kY, vE, kZ, vF, k0, vG, k1, vH, k2, vI, k3, vJ int32
	var k4, vK, k5, vL, vM, k6, vN, k7, vO, vP, k8, vQ, vR, k9, vS, vT int32
	var la, vU, lb, vV, lc, vW, fy, cw, cx, bd, bJ, fz, ld, le, vX, lf int32
	var vY, lg, vZ, lh, v0, bK, fA, li, fB, lj, v1, lk, v2, ll, v3, v4 int32
	var lm, v5, ln, v6, lo, v7, v8, lp, v9, lq, wa, cy, wb, L, wc, wd int32
	var g, fC, cz, fD, lr, fE, fF, ls, lt, lu, lv, we, wf, lw, wg, au int32
	var lx, av, T, t, cA, bL, fG, ly, lz, lA, lB, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, ai, aj, wh, lQ, fH, lR, lS int32
	var wi, be, lT, wj, wk, lU, lV, cB, wl, lW, cC, lX, fI, wm, bf, lY int32
	var wn, wo, h, aE, aa, cD, lZ, aX, fJ, l3, l4, wp, l5, l6, l7, fK int32
	var wq, wr, fL, l8, ws, l9, ma, mb, cE, fM, mc, md, wt, cF, me, mf int32
	var fN, wu, cG, wv, mg, mh, mi, cH, fO, mj, mk, ww, cI, ml, mm, z int32
	var fP, wx, mn, wy, wz, mo, wA, mp, wB, mq, wC, wD, fQ, mr, ms, mt int32
	var fR, mu, fS, fT, wE, mv, wF, cJ, wG, fU, mw, mx, my, mz, fV, mA int32
	var fW, fX, wH, mB, wI, mC, mD, mE, mF, mG, wJ, p, wK, mH, wL, wM int32
	var U, wN, wO, mI, mJ, wP, wQ, wR, fY, fZ, wS, wT, wU, wV, aF, mK int32
	var wW, cK, wX, wY, wZ, cL, w0, N, w1, w2, i, f0, cM, f1, mL, f2 int32
	var f3, mM, mN, mO, mP, w3, w4, mQ, w5, aw, mR, ax, V, u, cN, bM int32
	var f4, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6 int32
	var m7, m8, m9, ak, al, w6, na, f5, nb, nc, w7, bg, nd, w8, w9, ne int32
	var nf, cO, xa, ng, cP, nh, f6, xb, bh, ni, xc, xd, j, aG, ab, cQ int32
	var nj, aY, f7, nk, nl, xe, nm, nn, no, f8, xf, xg, f9, np, xh, nq int32
	var nr, ns, cR, ga, nt, nu, xi, cS, nv, nw, gb, xj, cT, xk, nx, ny int32
	var nz, cU, gc, nA, nB, xl, cV, nC, nD, A, bN, nE, xm, cW, xn, xo int32
	var xp, cX, xq, O, xr, xs, k, gd, cY, ge, nF, gf, gg, nG, nH, nI int32
	var nJ, xt, xu, nK, xv, ay, nL, az, W, v, cZ, bO, gh, nM, nN, nO int32
	var nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3, am int32
	var an, xw, n4, gi, n5, n6, xx, bi, n7, xy, xz, n8, n9, c0, xA, oa int32
	var c1, ob, gj, xB, bj, oc, xC, xD, l, aH, ac, c2, od, aZ, gk, oe int32
	var of, xE, og, oh, oi, gl, xF, xG, gm, oj, xH, ok, ol, om, c3, gn int32
	var on, oo, xI, c4, op, oq, gp, xJ, c5, xK, or, os, ot, c6, gq, ou int32
	var ov, xL, c7, ow, ox, B, bP, oy, xM, c8, xN, xO, xP, oz, c9, xQ int32
	var xR, xS, gr, da, xT, xU, xV, oA, db, xW, xX, xY, oB, dc, xZ, x0 int32
	var x1, oC, dd, x2, x3, x4, oD, de, x5, x6, x7, oE, df, x8, x9, ya int32
	var oF, dg, yb, yc, yd, oG, dh, ye, yf, yg, oH, di, yh, yi, yj, oI int32
	var dj, yk, yl, ym, oJ, dk, yn, yo, yp, oK, dl, yq, yr, ys, yt, gs int32
	var dm, yu, yv, yw, oL, dn, yx, yy, yz, yA, gt, do, yB, yC, yD, yE int32
	var gu, dp, yF, yG, yH, yI, gv, dq, yJ, yK, yL, oM, dr, yM, yN, yO int32
	var oN, ds, yP, yQ, yR, gw, dt, a0, bk, du, gx, oO, gy, dv, yS, yT int32
	var yU, oP, dw, yV, yW, yX, gz, dx, yY, yZ, y0, oQ, dy, y1, y2, y3 int32
	var bl, gA, oR, gB, gC, dz, y4, y5, y6, oS, dA, y7, y8, y9, gD, dB int32
	var za, zb, zc, zd, gE, dC, ze, zf, zg, oT, dD, zh, zi, zj, oU, dE int32
	var zk, zl, zm, zn, gF, dF, zo, zp, zq, oV, dG, zr, zs, zt, dH, zu int32
	var P, zv, zw, n, gG, dI, gH, oW, gI, gJ, oX, oY, oZ, o0, zx, zy int32
	var o1, zz, aA, o2, aB, X, w, dJ, bQ, gK, o3, o4, o5, o6, o7, o8 int32
	var o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, ao, ap, zA, pl int32
	var gL, pm, pn, zB, bm, po, zC, zD, pp, pq, dK, zE, pr, dL, ps, gM int32
	var zF, bn, pt, zG, zH, o, aI, ad, dM, pu, a1, gN, pv, pw, zI, px int32
	var py, pz, gO, zJ, zK, gP, pA, zL, pB, pC, pD, dN, gQ, pE, pF, zM int32
	var dO, pG, pH, gR, zN, dP, zO, pI, pJ, pK, dQ, gS, pL, pM, zP, dR int32
	var pN, pO, C, bR, pP, zQ, dS, zR, zS, zT, zU, gT, dT, zV, zW, zX int32
	var pQ, dU, zY, zZ, z0, pR, dV, z1, z2, z3, z4, gU, pS, pT, pU, gV int32
	var pV, gW, gX, z5, pW, z6, dW, z7, gY, pX, pY, pZ, p0, gZ, p1, g0 int32
	var g1, z8, p2, z9, p3, p4, dX, p5, Aa, dY, Ab, Ac, Ad, q, p6, Ae int32
	var Af, Ag, Ah, p7, Ai, Aj, dZ, Ak, Al, Am, An, Ao, p8 int32
	var g2, g3, g4, g5, g6, g7 float64
	var p9, g8, qa, aJ, qb, qc, g9, qd, qe, Ap, qf, qg, qh, qi, qj, qk int64
	var ql, qm, qn, qo, qp, D, ha, a2, hb, aK, bo, qq, d0, qr, qs, d1 int64
	var hc, hd, qt, qu, qv, qw, qx, qy, qz, qA, he, bS, bp, qB, hf, hg int64
	var qC, d2, qD, qE, qF, d3, hh, hi, hj, d4, d5, hk, hl, hm, d6, Aq int64
	var bT, hn, ho, qG, qH, qI, qJ, d7, d8, qK, hp, qL, qM, qN, hq, bq int64
	var qO, d9, qP, qQ, qR, qS, bU, ea, qT, hr, qU, aL, qV, qW, hs, qX int64
	var qY, Ar, qZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, E, ht, a3 int64
	var hu, aM, br, ra, eb, rb, rc, ec, hv, hw, rd, re, rf, rg, rh, ri int64
	var rj, rk, hx, bV, bs, rl, hy, hz, rm, ed, rn, ro, rp, ee, hA, hB int64
	var hC, ef, eg, hD, hE, hF, eh, As, bW, hG, hH, rq, rr, rs, rt, ei int64
	var ej, ru, hI, rv, rw, rx, hJ, bt, ry, ek, rz, rA, rB, rC, bX, el int64
	var rD, hK, rE, aN, rF, rG, hL, rH, rI, At, rJ, rK, rL, rM, rN, rO int64
	var rP, rQ, rR, rS, rT, F, hM, a4, hN, aO, bu, rU, em, rV, rW, en int64
	var hO, hP, rX, rY, rZ, r0, r1, r2, r3, r4, hQ, bY, bv, r5, hR, hS int64
	var r6, eo, r7, r8, r9, ep, hT, hU, hV, eq, er, hW, hX, hY, es, Au int64
	var bZ, hZ, h0, sa, sb, sc, sd, et, eu, se, h1, sf, sg, sh, h2, bw int64
	var si, ev, sj, sk, sl, sm, b0, ew, sn, h3, so, aP, sp, sq, h4, sr int64
	var ss, Av, st, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, G, h5, a5 int64
	var h6, aQ, bx, sE, ex, sF, sG, ey, h7, h8, sH, sI, sJ, sK, sL, sM int64
	var sN, sO, h9, b1, by, sP, ia, ib, sQ, ez, sR, sS, sT, eA, ic, id int64
	var ie, eB, eC, ig, ih, ii, eD, Aw, b2, ij, ik, sU, sV, sW, sX, eE int64
	var eF, sY, il, sZ, s0, s1, im, bz, s2, eG, s3, s4, s5, s6, b3, eH int64
	var s7, in, s8, aR, s9, ta, io, tb, tc, Ax, td, te, tf, tg, th, ti int64
	var tj, tk, tl, tm, tn, H, ip, a6, iq, aS, bA, to, eI, tp, tq, eJ int64
	var ir, is, tr, ts, tt, tu, tv, tw, tx, ty, it, b4, bB, tz, iu, iv int64
	var tA, eK, tB, tC, tD, eL, iw, ix, iy, eM, eN, iz, iA, iB, eO, Ay int64
	var b5, iC, iD, tE, tF, tG, tH, eP, eQ, tI, iE, tJ, tK, tL, iF, bC int64
	var tM, eR, tN, tO, tP, tQ, b6, eS, tR, iG, tS, aT, tT, tU, iH, tV int64
	var tW, Az, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, I, iI, a7 int64
	var iJ, aU, bD, t8, eT, t9, ua, eU, iK, iL, ub, uc, ud, ue, uf, ug int64
	var uh, ui, iM, b7, bE, uj, iN, iO, uk, eV, ul, um, un, eW, iP, iQ int64
	var iR, eX, eY, iS, iT, iU, eZ, AA, b8, iV, iW, uo, up, uq, ur, e0 int64
	var e1, us, iX, ut, uu, uv, iY, bF, uw, e2, ux, uy, uz, uA, b9, e3 int64
	_, _, _, _, _, _, _, _ = uS, vf, wf, w4, xu, zy, Ai, An
	iZ = 0
	uB = m.G0
	bG = uB - 16
	m.G0 = bG
	uC = m.G0
	b = uC - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iZ
	uD = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	switch uD - 1 {
	case 0, 9:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	case 3:
		goto aj
	case 4, 5:
		goto ak
	case 6, 7:
		goto al
	case 8:
		goto am
	case 10:
		goto an
	case 11:
		goto ao
	case 12:
		goto ap
	case 13:
		goto aq
	case 14:
		goto ar
	case 15:
		goto as
	case 16:
		goto at
	case 17:
		goto au
	case 18:
		goto av
	case 19:
		goto aw
	case 20:
		goto ax
	case 21:
		goto ay
	case 22:
		goto az
	case 23:
		goto aA
	case 24:
		goto aB
	case 25:
		goto aC
	case 26:
		goto aD
	case 27:
		goto aE
	default:
	}
D:
	dZ = 0
aF:
	m.G0 = b + 144
	if dZ != 0 {
		goto aG
	}
	p8 = iZ
aH:
	m.G0 = bG + 16
	return p8
a:
	if p != 0 {
		goto D
	}
	wK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mH = Fn3534(m, wK+1)
	a = m.M
	wL = m.ExcPending
	if wL != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = mH
	if mH == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	wM = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	switch wM - 1 {
	case 0, 9:
		goto aI
	case 1:
		goto aJ
	case 2:
		goto aK
	case 3:
		goto aL
	case 4, 5:
		goto aM
	case 6, 7:
		goto aN
	case 8:
		goto aO
	case 10:
		goto aP
	case 11:
		goto aQ
	case 12:
		goto aR
	case 13:
		goto aS
	case 14:
		goto aT
	case 15:
		goto aU
	case 16:
		goto aV
	case 17:
		goto aW
	case 18:
		goto aX
	case 19:
		goto aY
	case 20:
		goto aZ
	case 21:
		goto a0
	case 22:
		goto a1
	case 23:
		goto a2
	case 24:
		goto a3
	case 25:
		goto a4
	case 26:
		goto a5
	case 27:
		goto a6
	default:
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p7 = Ah
a7:
	Ai = Fn3537(m, p7)
	a = m.M
	Aj = m.ExcPending
	if Aj != 0 {
		goto A
	}
	goto D
ap:
	wD = 11093
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(wD)
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	mr = b + 16 | 2
	if fQ != 0 {
		goto a8
	}
	wF = 48
	*(*uint8)(unsafe.Add(a, uint32(mr))) = uint8(wF)
	cJ = 1
a9:
	wG = 45
	*(*uint8)(unsafe.Add(a, uint32(b+cJ+18))) = uint8(wG)
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	mw = cJ + 3
	mx = mw + (b + 16)
	if fU != 0 {
		goto ba
	}
	if 124-cJ == 0 {
		goto bb
	}
	wI = 48
	*(*uint8)(unsafe.Add(a, uint32(mx))) = uint8(wI)
	mC = 1
bc:
	mD = mC
bd:
	mE = mD + mw
	mF = 0
	*(*uint8)(unsafe.Add(a, uint32(mE+(b+16)))) = uint8(mF)
	mG = b + 12
	wJ = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = wJ + mE
	p = mF
	goto a
aE:
	mq = b + 12
	wC = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = wC + 3
	p = 0
	goto a
aD:
	mp = b + 12
	wB = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = wB + 11
	p = 0
	goto a
an:
	g4 = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	cy = b + 16
	wb = m.G0
	L = wb - 32
	m.G0 = L
	if base.F64_eq(g4, float64(0)) != 0 {
		goto be
	}
	rD = base.I64_reinterpret_f64(g4)
	if rD < 0 {
		goto bf
	}
	hK = rD
	g = cy
	fC = 0
bg:
	rE = hK & 4503599627370495
	cz = base.I32_wrap_i64(int64(uint64(hK)>>52)) & 2047
	if cz != 0 {
		goto bh
	}
	aN = rE
bi:
	rF = 1
	rG = aN << (uint(rF) % 64)
	hL = rG | rF
	if cz != 0 {
		goto bj
	}
	fD = -1074
bk:
	lr = fD - 1
	if cz != 0 {
		goto bl
	}
	rH = base.I64_clz(hL & 9007199254740991)
	fE = -1065 - base.I32_wrap_i64(rH)
	rI = hL << (uint(53-(rH^63)) % 64)
bm:
	fF = L + 16
	*(*int32)(unsafe.Add(a, uint32(fF)+12)) = 0
	ls = fE - 10
	lt = 3
	lu = (base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-ls), float64(0.30102999566398114))))+347)>>(uint(lt)%32) + 1
	lv = lu << 4
	we = int32(*(*int16)(unsafe.Add(a, uint32(lv)+uint32(_consts[1]))))
	*(*int32)(unsafe.Add(a, uint32(fF)+8)) = we
	At = *(*int64)(unsafe.Add(a, uint32(lv)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(fF))) = At
	*(*int32)(unsafe.Add(a, uint32(L+12))) = 348 - lu<<(uint(lt)%32)
	wf = base.B2i32(aN == 4503599627370496)
	if aN == 4503599627370496 {
		goto bn
	}
	rJ = rG - 1
bo:
	if aN == 4503599627370496 {
		goto bp
	}
	lw = lr
bq:
	rK = rJ << (uint(base.I64_extend_i32_u(lw-ls)) % 64)
	rL = rI << 10
	wg = *(*int32)(unsafe.Add(a, uint32(L)+24))
	rM = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if aN == 0 {
		goto br
	}
	rN = 0
	rO = aN
bs:
	rP = 1
	rQ = rN + rP
	rR = rO << (uint(rP) % 64)
	if 0 <= rR {
		rN = rQ
		rO = rR
		goto bs
	}
	rS = rQ & 4294967295
bt:
	rT = aN << (uint(rS) % 64)
	F = 32
	hM = int64(uint64(rT) >> (uint(F) % 64))
	a4 = int64(uint64(rM) >> (uint(F) % 64))
	hN = hM * a4
	aO = 4294967295
	bu = rM & aO
	rU = hM * bu
	em = int64(uint64(rU) >> (uint(F) % 64))
	rV = rT & aO
	rW = rV * a4
	en = int64(uint64(rW) >> (uint(F) % 64))
	hO = rU&aO + int64(uint64(bu*rV)>>(uint(F)%64)) + rW&aO
	hP = 2147483648
	rX = int64(uint64(rK) >> (uint(F) % 64))
	rY = bu * rX
	rZ = int64(uint64(rY) >> (uint(F) % 64))
	r0 = rX * a4
	r1 = rK & aO
	r2 = a4 * r1
	r3 = int64(uint64(r2) >> (uint(F) % 64))
	r4 = rY&aO + int64(uint64(bu*r1)>>(uint(F)%64)) + r2&aO
	hQ = 1
	bY = base.I64_extend_i32_u(-54 - (fE + wg))
	bv = hQ << (uint(bY) % 64)
	r5 = bv - hQ
	hR = int64(uint64(rL) >> (uint(F) % 64))
	hS = a4 * hR
	r6 = bu * hR
	eo = int64(uint64(r6) >> (uint(F) % 64))
	r7 = 4294966272
	r8 = rL & r7
	r9 = a4 * r8
	ep = int64(uint64(r9) >> (uint(F) % 64))
	hT = r9 & r7
	hU = r6 & aO
	hV = int64(uint64(bu*r8) >> (uint(F) % 64))
	eq = hS + eo + ep + int64(uint64(hT+(hU+hV)+hP)>>(uint(F)%64)) - hQ
	au = base.I32_wrap_i64(int64(uint64(eq) >> (uint(bY) % 64)))
	if uint32(au) < 10 {
		av = 1
		goto u
	}
	if uint32(au) < 100 {
		av = 2
		goto u
	}
	if uint32(au) < 1000 {
		av = 3
		goto u
	}
	if uint32(au) < 10000 {
		av = 4
		goto u
	}
	if uint32(au) < 100000 {
		av = 5
		goto u
	}
	if uint32(au) < 1000000 {
		av = 6
		goto u
	}
	if uint32(au) < 10000000 {
		av = 7
		goto u
	}
	if uint32(au) < 100000000 {
		av = 8
		goto u
	}
	if uint32(au) < 1000000000 {
		goto bu
	}
	lx = 10
bv:
	av = lx
u:
	T = b + 143
	er = eq - (hN + em + en + int64(uint64(hO+hP)>>(uint(F)%64)))
	hW = eq + (rZ + r0 + r3 + int64(uint64(r4+hP)>>(uint(F)%64)) ^ -1)
	hX = eq & r5
	t = au
	cA = av
	bL = g
	fG = av << 3
bw:
	switch cA - 1 {
	case 0:
		ai = t
		aj = 0
		goto o
	case 1:
		goto bx
	case 2:
		goto by
	case 3:
		goto bz
	case 4:
		goto bA
	case 5:
		goto bB
	case 6:
		goto bC
	case 7:
		goto bD
	case 8:
		goto bE
	case 9:
		goto bF
	default:
	}
	h1 = hW
	sf = hX
	lU = cA
	lV = 20852592 - fG
	cB = bL
bG:
	sg = sf * 10
	sh = int64(uint64(sg) >> (uint(bY) % 64))
	if g == cB {
		goto bH
	}
bI:
	wl = base.I32_wrap_i64(sh) + 48
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(wl)
	lW = cB + 1
	if lW != T {
		cC = lW
		goto F
	}
	h = T - g
i:
	aE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aa = aE + h
	if aE < 0 {
		goto G
	}
	if 21 < aa {
		goto G
	}
	if aE == 0 {
		z = aa
		goto c
	}
	cD = h + g
	if uint32(cD+aE) < uint32(T) {
		goto bJ
	}
	lZ = T - cD
	if lZ == 0 {
		z = aa
		goto c
	}
	base.MemoryFill(m, cD, int32(48), lZ)
	z = aa
c:
	fP = z + fC
bK:
	m.G0 = L + 32
	wx = 0
	*(*uint8)(unsafe.Add(a, uint32(fP+(b+16)))) = uint8(wx)
	mn = b + 12
	wy = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = wy + fP
	wz = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	mo = b + 12
	wA = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = wA + wz
	p = 0
	goto a
am:
	lo = b + 12
	v7 = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = v7 + 2
	v8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	lp = b + 12
	v9 = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = v9 + v8
	lq = b + 12
	wa = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = wa + 2
	p = 0
	goto a
al:
	ll = b + 12
	v3 = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = v3 + 4
	v4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	lm = b + 12
	v5 = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(lm))) = v5 + v4
	ln = b + 12
	v6 = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = v6 + 1
	p = 0
	goto a
ak:
	lc = b + 12
	vW = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = vW + 1
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fy == 0 {
		goto H
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cx = cw
	bd = cw
	bJ = cw
	fz = fy - 1
bL:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ld != 34 {
		goto bM
	}
	if bd != bJ {
		goto bN
	}
bO:
	lh = b + 12
	v0 = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lh))) = v0 + 1
	bK = bd
I:
	fA = 1
	li = cx + fA
	fB = bd + fA
	if uint32(fB) < uint32(cw+fy) {
		cx = li
		bd = fB
		bJ = bK
		fz = fz - fA
		goto bL
	}
	if fB != bK {
		lj = b + 12
		v1 = *(*int32)(unsafe.Add(a, uint32(lj)))
		*(*int32)(unsafe.Add(a, uint32(lj))) = v1 + (li - bK)
	}
H:
	lk = b + 12
	v2 = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = v2 + 1
	p = 0
	goto a
ah:
	vT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	la = b + 12
	vU = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(la))) = vU + vT
	lb = b + 12
	vV = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = vV + 1
	p = 0
	goto a
ag:
	vR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k9 = b + 12
	vS = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = vS + vR
	p = 0
	goto a
ai:
	k7 = b + 12
	vO = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = vO + 1
	vP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k8 = b + 12
	vQ = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = vQ + vP
	p = 0
	goto a
aj:
	k5 = b + 12
	vL = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = vL + 1
	vM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k6 = b + 12
	vN = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = vN + vM
	p = 0
	goto a
aC:
	k4 = b + 12
	vK = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = vK + 1
	p = 0
	goto a
aB:
	k3 = b + 12
	vJ = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = vJ + 1
	p = 0
	goto a
aA:
	k2 = b + 12
	vI = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = vI + 1
	p = 0
	goto a
az:
	k1 = b + 12
	vH = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = vH + 1
	p = 0
	goto a
ay:
	k0 = b + 12
	vG = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = vG + 1
	p = 0
	goto a
ax:
	kZ = b + 12
	vF = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = vF + 1
	p = 0
	goto a
aw:
	kY = b + 12
	vE = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = vE + 1
	p = 0
	goto a
av:
	kX = b + 12
	vD = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = vD + 1
	p = 0
	goto a
au:
	kW = b + 12
	vC = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = vC + 1
	p = 0
	goto a
at:
	kV = b + 12
	vB = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = vB + 3
	p = 0
	goto a
as:
	kU = b + 12
	vA = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = vA + 4
	p = 0
	goto a
ar:
	g3 = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	cl = b + 16
	vb = m.G0
	K = vb - 32
	m.G0 = K
	if base.F64_eq(g3, float64(0)) != 0 {
		goto bP
	}
	qT = base.I64_reinterpret_f64(g3)
	if qT < 0 {
		goto bQ
	}
	hr = qT
	e = cl
	fk = 0
bR:
	qU = hr & 4503599627370495
	cm = base.I32_wrap_i64(int64(uint64(hr)>>52)) & 2047
	if cm != 0 {
		goto bS
	}
	aL = qU
bT:
	qV = 1
	qW = aL << (uint(qV) % 64)
	hs = qW | qV
	if cm != 0 {
		goto bU
	}
	fl = -1074
bV:
	jZ = fl - 1
	if cm != 0 {
		goto bW
	}
	qX = base.I64_clz(hs & 9007199254740991)
	fm = -1065 - base.I32_wrap_i64(qX)
	qY = hs << (uint(53-(qX^63)) % 64)
bX:
	fn = K + 16
	*(*int32)(unsafe.Add(a, uint32(fn)+12)) = 0
	j0 = fm - 10
	j1 = 3
	j2 = (base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-j0), float64(0.30102999566398114))))+347)>>(uint(j1)%32) + 1
	j3 = j2 << 4
	ve = int32(*(*int16)(unsafe.Add(a, uint32(j3)+uint32(_consts[1]))))
	*(*int32)(unsafe.Add(a, uint32(fn)+8)) = ve
	Ar = *(*int64)(unsafe.Add(a, uint32(j3)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(fn))) = Ar
	*(*int32)(unsafe.Add(a, uint32(K+12))) = 348 - j2<<(uint(j1)%32)
	vf = base.B2i32(aL == 4503599627370496)
	if aL == 4503599627370496 {
		goto bY
	}
	qZ = qW - 1
bZ:
	if aL == 4503599627370496 {
		goto b0
	}
	j4 = jZ
b1:
	q0 = qZ << (uint(base.I64_extend_i32_u(j4-j0)) % 64)
	q1 = qY << 10
	vg = *(*int32)(unsafe.Add(a, uint32(K)+24))
	q2 = *(*int64)(unsafe.Add(a, uint32(K)+16))
	if aL == 0 {
		goto b2
	}
	q3 = 0
	q4 = aL
b3:
	q5 = 1
	q6 = q3 + q5
	q7 = q4 << (uint(q5) % 64)
	if 0 <= q7 {
		q3 = q6
		q4 = q7
		goto b3
	}
	q8 = q6 & 4294967295
b4:
	q9 = aL << (uint(q8) % 64)
	E = 32
	ht = int64(uint64(q9) >> (uint(E) % 64))
	a3 = int64(uint64(q2) >> (uint(E) % 64))
	hu = ht * a3
	aM = 4294967295
	br = q2 & aM
	ra = ht * br
	eb = int64(uint64(ra) >> (uint(E) % 64))
	rb = q9 & aM
	rc = rb * a3
	ec = int64(uint64(rc) >> (uint(E) % 64))
	hv = ra&aM + int64(uint64(br*rb)>>(uint(E)%64)) + rc&aM
	hw = 2147483648
	rd = int64(uint64(q0) >> (uint(E) % 64))
	re = br * rd
	rf = int64(uint64(re) >> (uint(E) % 64))
	rg = rd * a3
	rh = q0 & aM
	ri = a3 * rh
	rj = int64(uint64(ri) >> (uint(E) % 64))
	rk = re&aM + int64(uint64(br*rh)>>(uint(E)%64)) + ri&aM
	hx = 1
	bV = base.I64_extend_i32_u(-54 - (fm + vg))
	bs = hx << (uint(bV) % 64)
	rl = bs - hx
	hy = int64(uint64(q1) >> (uint(E) % 64))
	hz = a3 * hy
	rm = br * hy
	ed = int64(uint64(rm) >> (uint(E) % 64))
	rn = 4294966272
	ro = q1 & rn
	rp = a3 * ro
	ee = int64(uint64(rp) >> (uint(E) % 64))
	hA = rp & rn
	hB = rm & aM
	hC = int64(uint64(br*ro) >> (uint(E) % 64))
	ef = hz + ed + ee + int64(uint64(hA+(hB+hC)+hw)>>(uint(E)%64)) - hx
	as = base.I32_wrap_i64(int64(uint64(ef) >> (uint(bV) % 64)))
	if uint32(as) < 10 {
		at = 1
		goto v
	}
	if uint32(as) < 100 {
		at = 2
		goto v
	}
	if uint32(as) < 1000 {
		at = 3
		goto v
	}
	if uint32(as) < 10000 {
		at = 4
		goto v
	}
	if uint32(as) < 100000 {
		at = 5
		goto v
	}
	if uint32(as) < 1000000 {
		at = 6
		goto v
	}
	if uint32(as) < 10000000 {
		at = 7
		goto v
	}
	if uint32(as) < 100000000 {
		at = 8
		goto v
	}
	if uint32(as) < 1000000000 {
		goto b5
	}
	j5 = 10
b6:
	at = j5
v:
	S = b + 143
	eg = ef - (hu + eb + ec + int64(uint64(hv+hw)>>(uint(E)%64)))
	hD = ef + (rf + rg + rj + int64(uint64(rk+hw)>>(uint(E)%64)) ^ -1)
	hE = ef & rl
	s = as
	cn = at
	bI = e
	fo = at << 3
b7:
	switch cn - 1 {
	case 0:
		ag = s
		ah = 0
		goto p
	case 1:
		goto b8
	case 2:
		goto b9
	case 3:
		goto ca
	case 4:
		goto cb
	case 5:
		goto cc
	case 6:
		goto cd
	case 7:
		goto ce
	case 8:
		goto cf
	case 9:
		goto cg
	default:
	}
	hI = hD
	rv = hE
	ks = cn
	kt = 20852592 - fo
	co = bI
ch:
	rw = rv * 10
	rx = int64(uint64(rw) >> (uint(bV) % 64))
	if e == co {
		goto ci
	}
cj:
	vl = base.I32_wrap_i64(rx) + 48
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(vl)
	ku = co + 1
	if ku != S {
		cp = ku
		goto J
	}
	f = S - e
j:
	aD = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Z = aD + f
	if aD < 0 {
		goto K
	}
	if 21 < Z {
		goto K
	}
	if aD == 0 {
		y = Z
		goto d
	}
	cq = f + e
	if uint32(cq+aD) < uint32(S) {
		goto ck
	}
	kx = S - cq
	if kx == 0 {
		y = Z
		goto d
	}
	base.MemoryFill(m, cq, int32(48), kx)
	y = Z
d:
	fx = y + fk
cl:
	m.G0 = K + 32
	vx = 0
	*(*uint8)(unsafe.Add(a, uint32(fx+(b+16)))) = uint8(vx)
	kS = b + 12
	vy = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = vy + fx
	kT = b + 12
	vz = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = vz + 1
	p = 0
	goto a
aq:
	g2 = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	ca = b + 16
	uO = m.G0
	J = uO - 32
	m.G0 = J
	if base.F64_eq(g2, float64(0)) != 0 {
		goto cm
	}
	p9 = base.I64_reinterpret_f64(g2)
	if p9 < 0 {
		goto cn
	}
	g8 = p9
	c = ca
	e6 = 0
co:
	qa = g8 & 4503599627370495
	cb = base.I32_wrap_i64(int64(uint64(g8)>>52)) & 2047
	if cb != 0 {
		goto cp
	}
	aJ = qa
cq:
	qb = 1
	qc = aJ << (uint(qb) % 64)
	g9 = qc | qb
	if cb != 0 {
		goto cr
	}
	e7 = -1074
cs:
	i4 = e7 - 1
	if cb != 0 {
		goto ct
	}
	qd = base.I64_clz(g9 & 9007199254740991)
	e8 = -1065 - base.I32_wrap_i64(qd)
	qe = g9 << (uint(53-(qd^63)) % 64)
cu:
	e9 = J + 16
	*(*int32)(unsafe.Add(a, uint32(e9)+12)) = 0
	i5 = e8 - 10
	i6 = 3
	i7 = (base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-i5), float64(0.30102999566398114))))+347)>>(uint(i6)%32) + 1
	i8 = i7 << 4
	uR = int32(*(*int16)(unsafe.Add(a, uint32(i8)+uint32(_consts[1]))))
	*(*int32)(unsafe.Add(a, uint32(e9)+8)) = uR
	Ap = *(*int64)(unsafe.Add(a, uint32(i8)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(e9))) = Ap
	*(*int32)(unsafe.Add(a, uint32(J+12))) = 348 - i7<<(uint(i6)%32)
	uS = base.B2i32(aJ == 4503599627370496)
	if aJ == 4503599627370496 {
		goto cv
	}
	qf = qc - 1
cw:
	if aJ == 4503599627370496 {
		goto cx
	}
	i9 = i4
cy:
	qg = qf << (uint(base.I64_extend_i32_u(i9-i5)) % 64)
	qh = qe << 10
	uT = *(*int32)(unsafe.Add(a, uint32(J)+24))
	qi = *(*int64)(unsafe.Add(a, uint32(J)+16))
	if aJ == 0 {
		goto cz
	}
	qj = 0
	qk = aJ
cA:
	ql = 1
	qm = qj + ql
	qn = qk << (uint(ql) % 64)
	if 0 <= qn {
		qj = qm
		qk = qn
		goto cA
	}
	qo = qm & 4294967295
cB:
	qp = aJ << (uint(qo) % 64)
	D = 32
	ha = int64(uint64(qp) >> (uint(D) % 64))
	a2 = int64(uint64(qi) >> (uint(D) % 64))
	hb = ha * a2
	aK = 4294967295
	bo = qi & aK
	qq = ha * bo
	d0 = int64(uint64(qq) >> (uint(D) % 64))
	qr = qp & aK
	qs = qr * a2
	d1 = int64(uint64(qs) >> (uint(D) % 64))
	hc = qq&aK + int64(uint64(bo*qr)>>(uint(D)%64)) + qs&aK
	hd = 2147483648
	qt = int64(uint64(qg) >> (uint(D) % 64))
	qu = bo * qt
	qv = int64(uint64(qu) >> (uint(D) % 64))
	qw = qt * a2
	qx = qg & aK
	qy = a2 * qx
	qz = int64(uint64(qy) >> (uint(D) % 64))
	qA = qu&aK + int64(uint64(bo*qx)>>(uint(D)%64)) + qy&aK
	he = 1
	bS = base.I64_extend_i32_u(-54 - (e8 + uT))
	bp = he << (uint(bS) % 64)
	qB = bp - he
	hf = int64(uint64(qh) >> (uint(D) % 64))
	hg = a2 * hf
	qC = bo * hf
	d2 = int64(uint64(qC) >> (uint(D) % 64))
	qD = 4294966272
	qE = qh & qD
	qF = a2 * qE
	d3 = int64(uint64(qF) >> (uint(D) % 64))
	hh = qF & qD
	hi = qC & aK
	hj = int64(uint64(bo*qE) >> (uint(D) % 64))
	d4 = hg + d2 + d3 + int64(uint64(hh+(hi+hj)+hd)>>(uint(D)%64)) - he
	aq = base.I32_wrap_i64(int64(uint64(d4) >> (uint(bS) % 64)))
	if uint32(aq) < 10 {
		ar = 1
		goto w
	}
	if uint32(aq) < 100 {
		ar = 2
		goto w
	}
	if uint32(aq) < 1000 {
		ar = 3
		goto w
	}
	if uint32(aq) < 10000 {
		ar = 4
		goto w
	}
	if uint32(aq) < 100000 {
		ar = 5
		goto w
	}
	if uint32(aq) < 1000000 {
		ar = 6
		goto w
	}
	if uint32(aq) < 10000000 {
		ar = 7
		goto w
	}
	if uint32(aq) < 100000000 {
		ar = 8
		goto w
	}
	if uint32(aq) < 1000000000 {
		goto cC
	}
	ja = 10
cD:
	ar = ja
w:
	R = b + 143
	d5 = d4 - (hb + d0 + d1 + int64(uint64(hc+hd)>>(uint(D)%64)))
	hk = d4 + (qv + qw + qz + int64(uint64(qA+hd)>>(uint(D)%64)) ^ -1)
	hl = d4 & qB
	r = aq
	cc = ar
	bH = c
	fa = ar << 3
cE:
	switch cc - 1 {
	case 0:
		ae = r
		af = 0
		goto q
	case 1:
		goto cF
	case 2:
		goto cG
	case 3:
		goto cH
	case 4:
		goto cI
	case 5:
		goto cJ
	case 6:
		goto cK
	case 7:
		goto cL
	case 8:
		goto cM
	case 9:
		goto cN
	default:
	}
	hp = hk
	qL = hl
	jx = cc
	jy = 20852592 - fa
	cd = bH
cO:
	qM = qL * 10
	qN = int64(uint64(qM) >> (uint(bS) % 64))
	if c == cd {
		goto cP
	}
cQ:
	uY = base.I32_wrap_i64(qN) + 48
	*(*uint8)(unsafe.Add(a, uint32(cd))) = uint8(uY)
	jz = cd + 1
	if jz != R {
		ce = jz
		goto L
	}
	d = R - c
k:
	aC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Y = aC + d
	if aC < 0 {
		goto M
	}
	if 21 < Y {
		goto M
	}
	if aC == 0 {
		x = Y
		goto e
	}
	cf = d + c
	if uint32(cf+aC) < uint32(R) {
		goto cR
	}
	jC = R - cf
	if jC == 0 {
		x = Y
		goto e
	}
	base.MemoryFill(m, cf, int32(48), jC)
	x = Y
e:
	fj = x + e6
cS:
	m.G0 = J + 32
	jX = 0
	*(*uint8)(unsafe.Add(a, uint32(fj+(b+16)))) = uint8(jX)
	jY = b + 12
	va = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = va + fj
	p = jX
	goto a
ao:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(Q) <= 127 {
		goto cT
	}
	if uint32(Q) <= 2047 {
		goto cU
	}
	if uint32(Q) <= 65535 {
		goto cV
	}
	if 1114111 < uint32(Q) {
		a8 = 0
		goto B
	}
	e4 = 63
	e5 = 128
	uJ = Q&e4 | e5
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(uJ)
	uK = int32(uint32(Q)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(uK)
	uL = int32(uint32(Q)>>6)&e4 | e5
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(uL)
	uM = int32(uint32(Q)>>12)&e4 | e5
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(uM)
	a8 = 4
B:
	i2 = 0
	*(*uint8)(unsafe.Add(a, uint32(a8|(b+16)))) = uint8(i2)
	i3 = b + 12
	uN = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = uN + a8
	p = i2
	goto a
cT:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(Q)
	a8 = 1
	goto B
cU:
	uE = Q&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(uE)
	uF = int32(uint32(Q)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(uF)
	a8 = 2
	goto B
cV:
	i0 = 63
	i1 = 128
	uG = Q&i0 | i1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(uG)
	uH = int32(uint32(Q)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(uH)
	uI = int32(uint32(Q)>>6)&i0 | i1
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(uI)
	a8 = 3
	goto B
cm:
	uP = 48
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(uP)
	fj = 1
	goto cS
cn:
	uQ = 45
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(uQ)
	g8 = base.I64_reinterpret_f64(g2) ^ int64(-9223372036854775807-1)
	c = b + 17
	e6 = 1
	goto co
cp:
	aJ = qa | 4503599627370496
	goto cq
cr:
	e7 = cb - 1075
	goto cs
ct:
	e8 = i4
	qe = g9
	goto cu
cv:
	qf = 18014398509481983
	goto cw
cx:
	i9 = e7 - 2
	goto cy
cz:
	qo = 64
	goto cB
cC:
	ja = 9
	goto cD
cW:
	uV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = uV + jv
	a9 = fb - c
	if uint64(d5) <= uint64(d6) {
		d = a9
		goto k
	}
	Aq = *(*int64)(unsafe.Add(a, uint32(ju)+uint32(_consts[3])))
	bT = Aq << (uint(bS) % 64)
	if uint64(hk-d6) < uint64(bT) {
		d = a9
		goto k
	}
	hn = 2147483648
	ho = 32
	qG = int64(uint64(hh+hj+hi+hn) >> (uint(ho) % 64))
	qH = hl + bT
	qI = qH + hm
	qJ = int64(uint64(hc+hn) >> (uint(ho) % 64))
	jw = a9 + c - 1
	d7 = 0
	d8 = qG + (d2 + d3) + hg
cX:
	qK = d7 + qI
	if base.B2i32(uint64(d8+(qJ+(d0+d1)+hb+d6^-1)) <= uint64(d7+(qH+d1+d0+qJ+a2*(ha-hf)-d3-d2-qG+hm+1)))&base.B2i32(uint64(d5) <= uint64(qK)) != 0 {
		d = a9
		goto k
	}
	uW = int32(*(*uint8)(unsafe.Add(a, uint32(jw))))
	uX = uW - 1
	*(*uint8)(unsafe.Add(a, uint32(jw))) = uint8(uX)
	if uint64(d5) <= uint64(qK) {
		d = a9
		goto k
	}
	if uint64(bT) <= uint64(d8+(-2-(qI+(qv+qz+int64(uint64(qA+hn)>>(uint(ho)%64))+qw)))) {
		d7 = d7 + bT
		d8 = d8 - bT
		goto cX
	}
	d = a9
	goto k
q:
	if c == bH {
		goto cY
	}
cZ:
	uU = ae + 48
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(uU)
	jt = bH + 1
	if jt != R {
		fb = jt
		goto N
	}
	d = R - c
	goto k
cF:
	jr = 10
	js = base.I32_div_u_s(r, jr)
	ae = js
	af = r - js*jr
	goto q
cG:
	jp = 100
	jq = base.I32_div_u_s(r, jp)
	ae = jq
	af = r - jq*jp
	goto q
cH:
	jn = 1000
	jo = base.I32_div_u_s(r, jn)
	ae = jo
	af = r - jo*jn
	goto q
cI:
	jl = 10000
	jm = base.I32_div_u_s(r, jl)
	ae = jm
	af = r - jm*jl
	goto q
cJ:
	jj = 100000
	jk = base.I32_div_u_s(r, jj)
	ae = jk
	af = r - jk*jj
	goto q
cK:
	jh = 1000000
	ji = base.I32_div_u_s(r, jh)
	ae = ji
	af = r - ji*jh
	goto q
cL:
	jf = 10000000
	jg = base.I32_div_u_s(r, jf)
	ae = jg
	af = r - jg*jf
	goto q
cM:
	jd = 100000000
	je = base.I32_div_u_s(r, jd)
	ae = je
	af = r - je*jd
	goto q
cN:
	jb = 1000000000
	jc = base.I32_div_u_s(r, jb)
	ae = jc
	af = r - jc*jb
	goto q
N:
	ju = fa - 8
	jv = cc - 1
	hm = base.I64_extend_i32_u(af) << (uint(bS) % 64)
	d6 = hm + hl
	if uint64(hk) < uint64(d6) {
		r = af
		cc = jv
		bH = fb
		fa = ju
		goto cE
	}
	goto cW
cY:
	if ae == 0 {
		fb = c
		goto N
	}
	goto cZ
c0:
	uZ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = uZ + fc
	if fc+1 <= -9 {
		goto c1
	}
	ba = ce - c
	if uint64(hq-bq) < uint64(bp) {
		d = ba
		goto k
	}
	qO = *(*int64)(unsafe.Add(a, uint32(jA)))
	d9 = qO * d5
	if uint64(d9) <= uint64(bq) {
		d = ba
		goto k
	}
	qP = 0
	qQ = 2147483648
	qR = 32
	qS = bq + bp
	jB = ba + c - 1
	bU = qS
	ea = qP
c2:
	if base.B2i32(uint64(ea+(d9-bq)) <= uint64(bU+(qP-qO*(d2+d3+int64(uint64(hh+hj+hi+qQ)>>(uint(qR)%64))+hg+(d0+d1+int64(uint64(hc+qQ)>>(uint(qR)%64))+hb^-1)))))&base.B2i32(uint64(d9) <= uint64(bU)) != 0 {
		d = ba
		goto k
	}
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	u1 = u0 - 1
	*(*uint8)(unsafe.Add(a, uint32(jB))) = uint8(u1)
	if uint64(d9) <= uint64(bU) {
		d = ba
		goto k
	}
	if uint64(bp) <= uint64(ea+(hp*10-qS)) {
		bU = bU + bp
		ea = ea - bp
		goto c2
	}
	d = ba
	goto k
L:
	jA = jy + 8
	fc = jx - 1
	hq = hp * 10
	bq = qM & qB
	if uint64(hq) <= uint64(bq) {
		hp = hq
		qL = bq
		jx = fc
		jy = jA
		cd = ce
		goto cO
	}
	goto c0
cP:
	if qN&255 == 0 {
		ce = c
		goto L
	}
	goto cQ
c1:
	d = ce - c
	goto k
M:
	aV = Y - 1
	if uint32(aV) <= 20 {
		goto c3
	}
	jF = 5
	if uint32(Y+jF) <= uint32(jF) {
		goto c4
	}
	jI = 1
	if d == jI {
		goto c5
	}
	jP = c + 2
	fh = d - 1
	if uint32(R) <= uint32(jP+fh) {
		goto c6
	}
	if fh != 0 {
		goto c7
	}
c8:
	u7 = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(u7)
	ci = d + c
	u8 = 101
	*(*uint8)(unsafe.Add(a, uint32(ci+1))) = uint8(u8)
	if uint32(ci+6) < uint32(R) {
		goto c9
	}
	jW = 0
da:
	x = jW + d + 2
	goto e
cR:
	if aC == 0 {
		x = Y
		goto e
	}
	base.MemoryFill(m, cf, int32(48), aC)
	x = Y
	goto e
c3:
	fd = Y + c
	jD = fd + 1
	if uint32(R) <= uint32(jD-aC) {
		goto db
	}
	jE = 0 - aC
	if jE != 0 {
		goto dc
	}
dd:
	u2 = 46
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(u2)
	x = d + 1
	goto e
db:
	x = d
	goto e
dc:
	base.MemoryCopy(m, jD, fd, jE)
	goto dd
c4:
	jG = 2 - Y
	jH = c + jG
	if uint32(R) <= uint32(jH+d) {
		goto de
	}
	fe = c + 2
	if uint32(R) <= uint32(fe) {
		goto df
	}
	if d != 0 {
		goto dg
	}
dh:
	u3 = 48
	*(*uint8)(unsafe.Add(a, uint32(ca+e6))) = uint8(u3)
	u4 = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(u4)
	if Y == 0 {
		goto O
	}
	ff = 0 - Y
	if uint32(R) <= uint32(fe+ff) {
		goto di
	}
	if ff == 0 {
		goto O
	}
	base.MemoryFill(m, fe, int32(48), ff)
O:
	x = d + jG
	goto e
de:
	x = d
	goto e
df:
	x = d
	goto e
dg:
	base.MemoryCopy(m, jH, c, d)
	goto dh
di:
	x = d
	goto e
c5:
	if uint32(R) <= uint32(c+1) {
		x = jI
		goto e
	}
	u5 = 101
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(u5)
	if uint32(R) <= uint32(c+6) {
		x = 2
		goto e
	}
	jJ = 0
	if aV < jJ {
		goto dj
	}
	jK = 43
dk:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(jK)
	jL = aV >> 31
	cg = aV ^ jL - jL
	fg = jJ
dl:
	jM = 10
	jN = base.I32_div_u_s(cg, jM)
	u6 = cg - jN*jM | 48
	*(*uint8)(unsafe.Add(a, uint32(fg+J+18))) = uint8(u6)
	ch = fg - 1
	if 9 < uint32(cg) {
		cg = jN
		fg = ch
		goto dl
	}
	jO = 0 - ch
	if jO != 0 {
		goto dm
	}
dn:
	x = 3 - ch
	goto e
dj:
	jK = 45
	goto dk
dm:
	base.MemoryCopy(m, c+3, ch+J+19, jO)
	goto dn
c6:
	x = d
	goto e
c7:
	base.MemoryCopy(m, jP, c+1, fh)
	goto c8
c9:
	jQ = 0
	if aV < jQ {
		goto do
	}
	jR = 43
dp:
	*(*uint8)(unsafe.Add(a, uint32(ci+2))) = uint8(jR)
	jS = aV >> 31
	cj = aV ^ jS - jS
	fi = jQ
dq:
	jT = 10
	jU = base.I32_div_u_s(cj, jT)
	u9 = cj - jU*jT | 48
	*(*uint8)(unsafe.Add(a, uint32(fi+J+18))) = uint8(u9)
	ck = fi - 1
	if 9 < uint32(cj) {
		cj = jU
		fi = ck
		goto dq
	}
	jV = 0 - ck
	if jV != 0 {
		goto dr
	}
ds:
	jW = 1 - ck
	goto da
do:
	jR = 45
	goto dp
dr:
	base.MemoryCopy(m, ci+3, ck+J+19, jV)
	goto ds
bP:
	vc = 48
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(vc)
	fx = 1
	goto cl
bQ:
	vd = 45
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(vd)
	hr = base.I64_reinterpret_f64(g3) ^ int64(-9223372036854775807-1)
	e = b + 17
	fk = 1
	goto bR
bS:
	aL = qU | 4503599627370496
	goto bT
bU:
	fl = cm - 1075
	goto bV
bW:
	fm = jZ
	qY = hs
	goto bX
bY:
	qZ = 18014398509481983
	goto bZ
b0:
	j4 = fl - 2
	goto b1
b2:
	q8 = 64
	goto b4
b5:
	j5 = 9
	goto b6
dt:
	vi = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = vi + kq
	bb = fp - e
	if uint64(eg) <= uint64(eh) {
		f = bb
		goto j
	}
	As = *(*int64)(unsafe.Add(a, uint32(kp)+uint32(_consts[3])))
	bW = As << (uint(bV) % 64)
	if uint64(hD-eh) < uint64(bW) {
		f = bb
		goto j
	}
	hG = 2147483648
	hH = 32
	rq = int64(uint64(hA+hC+hB+hG) >> (uint(hH) % 64))
	rr = hE + bW
	rs = rr + hF
	rt = int64(uint64(hv+hG) >> (uint(hH) % 64))
	kr = bb + e - 1
	ei = 0
	ej = rq + (ed + ee) + hz
du:
	ru = ei + rs
	if base.B2i32(uint64(ej+(rt+(eb+ec)+hu+eh^-1)) <= uint64(ei+(rr+ec+eb+rt+a3*(ht-hy)-ee-ed-rq+hF+1)))&base.B2i32(uint64(eg) <= uint64(ru)) != 0 {
		f = bb
		goto j
	}
	vj = int32(*(*uint8)(unsafe.Add(a, uint32(kr))))
	vk = vj - 1
	*(*uint8)(unsafe.Add(a, uint32(kr))) = uint8(vk)
	if uint64(eg) <= uint64(ru) {
		f = bb
		goto j
	}
	if uint64(bW) <= uint64(ej+(-2-(rs+(rf+rj+int64(uint64(rk+hG)>>(uint(hH)%64))+rg)))) {
		ei = ei + bW
		ej = ej - bW
		goto du
	}
	f = bb
	goto j
p:
	if e == bI {
		goto dv
	}
dw:
	vh = ag + 48
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(vh)
	ko = bI + 1
	if ko != S {
		fp = ko
		goto P
	}
	f = S - e
	goto j
b8:
	km = 10
	kn = base.I32_div_u_s(s, km)
	ag = kn
	ah = s - kn*km
	goto p
b9:
	kk = 100
	kl = base.I32_div_u_s(s, kk)
	ag = kl
	ah = s - kl*kk
	goto p
ca:
	ki = 1000
	kj = base.I32_div_u_s(s, ki)
	ag = kj
	ah = s - kj*ki
	goto p
cb:
	kg = 10000
	kh = base.I32_div_u_s(s, kg)
	ag = kh
	ah = s - kh*kg
	goto p
cc:
	ke = 100000
	kf = base.I32_div_u_s(s, ke)
	ag = kf
	ah = s - kf*ke
	goto p
cd:
	kc = 1000000
	kd = base.I32_div_u_s(s, kc)
	ag = kd
	ah = s - kd*kc
	goto p
ce:
	ka = 10000000
	kb = base.I32_div_u_s(s, ka)
	ag = kb
	ah = s - kb*ka
	goto p
cf:
	j8 = 100000000
	j9 = base.I32_div_u_s(s, j8)
	ag = j9
	ah = s - j9*j8
	goto p
cg:
	j6 = 1000000000
	j7 = base.I32_div_u_s(s, j6)
	ag = j7
	ah = s - j7*j6
	goto p
P:
	kp = fo - 8
	kq = cn - 1
	hF = base.I64_extend_i32_u(ah) << (uint(bV) % 64)
	eh = hF + hE
	if uint64(hD) < uint64(eh) {
		s = ah
		cn = kq
		bI = fp
		fo = kp
		goto b7
	}
	goto dt
dv:
	if ag == 0 {
		fp = e
		goto P
	}
	goto dw
dx:
	vm = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = vm + fq
	if fq+1 <= -9 {
		goto dy
	}
	bc = cp - e
	if uint64(hJ-bt) < uint64(bs) {
		f = bc
		goto j
	}
	ry = *(*int64)(unsafe.Add(a, uint32(kv)))
	ek = ry * eg
	if uint64(ek) <= uint64(bt) {
		f = bc
		goto j
	}
	rz = 0
	rA = 2147483648
	rB = 32
	rC = bt + bs
	kw = bc + e - 1
	bX = rC
	el = rz
dz:
	if base.B2i32(uint64(el+(ek-bt)) <= uint64(bX+(rz-ry*(ed+ee+int64(uint64(hA+hC+hB+rA)>>(uint(rB)%64))+hz+(eb+ec+int64(uint64(hv+rA)>>(uint(rB)%64))+hu^-1)))))&base.B2i32(uint64(ek) <= uint64(bX)) != 0 {
		f = bc
		goto j
	}
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(kw))))
	vo = vn - 1
	*(*uint8)(unsafe.Add(a, uint32(kw))) = uint8(vo)
	if uint64(ek) <= uint64(bX) {
		f = bc
		goto j
	}
	if uint64(bs) <= uint64(el+(hI*10-rC)) {
		bX = bX + bs
		el = el - bs
		goto dz
	}
	f = bc
	goto j
J:
	kv = kt + 8
	fq = ks - 1
	hJ = hI * 10
	bt = rw & rl
	if uint64(hJ) <= uint64(bt) {
		hI = hJ
		rv = bt
		ks = fq
		kt = kv
		co = cp
		goto ch
	}
	goto dx
ci:
	if rx&255 == 0 {
		cp = e
		goto J
	}
	goto cj
dy:
	f = cp - e
	goto j
K:
	aW = Z - 1
	if uint32(aW) <= 20 {
		goto dA
	}
	kA = 5
	if uint32(Z+kA) <= uint32(kA) {
		goto dB
	}
	kD = 1
	if f == kD {
		goto dC
	}
	kK = e + 2
	fv = f - 1
	if uint32(S) <= uint32(kK+fv) {
		goto dD
	}
	if fv != 0 {
		goto dE
	}
dF:
	vu = 46
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(vu)
	ct = f + e
	vv = 101
	*(*uint8)(unsafe.Add(a, uint32(ct+1))) = uint8(vv)
	if uint32(ct+6) < uint32(S) {
		goto dG
	}
	kR = 0
dH:
	y = kR + f + 2
	goto d
ck:
	if aD == 0 {
		y = Z
		goto d
	}
	base.MemoryFill(m, cq, int32(48), aD)
	y = Z
	goto d
dA:
	fr = Z + e
	ky = fr + 1
	if uint32(S) <= uint32(ky-aD) {
		goto dI
	}
	kz = 0 - aD
	if kz != 0 {
		goto dJ
	}
dK:
	vp = 46
	*(*uint8)(unsafe.Add(a, uint32(fr))) = uint8(vp)
	y = f + 1
	goto d
dI:
	y = f
	goto d
dJ:
	base.MemoryCopy(m, ky, fr, kz)
	goto dK
dB:
	kB = 2 - Z
	kC = e + kB
	if uint32(S) <= uint32(kC+f) {
		goto dL
	}
	fs = e + 2
	if uint32(S) <= uint32(fs) {
		goto dM
	}
	if f != 0 {
		goto dN
	}
dO:
	vq = 48
	*(*uint8)(unsafe.Add(a, uint32(cl+fk))) = uint8(vq)
	vr = 46
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(vr)
	if Z == 0 {
		goto Q
	}
	ft = 0 - Z
	if uint32(S) <= uint32(fs+ft) {
		goto dP
	}
	if ft == 0 {
		goto Q
	}
	base.MemoryFill(m, fs, int32(48), ft)
Q:
	y = f + kB
	goto d
dL:
	y = f
	goto d
dM:
	y = f
	goto d
dN:
	base.MemoryCopy(m, kC, e, f)
	goto dO
dP:
	y = f
	goto d
dC:
	if uint32(S) <= uint32(e+1) {
		y = kD
		goto d
	}
	vs = 101
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(vs)
	if uint32(S) <= uint32(e+6) {
		y = 2
		goto d
	}
	kE = 0
	if aW < kE {
		goto dQ
	}
	kF = 43
dR:
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(kF)
	kG = aW >> 31
	cr = aW ^ kG - kG
	fu = kE
dS:
	kH = 10
	kI = base.I32_div_u_s(cr, kH)
	vt = cr - kI*kH | 48
	*(*uint8)(unsafe.Add(a, uint32(fu+K+18))) = uint8(vt)
	cs = fu - 1
	if 9 < uint32(cr) {
		cr = kI
		fu = cs
		goto dS
	}
	kJ = 0 - cs
	if kJ != 0 {
		goto dT
	}
dU:
	y = 3 - cs
	goto d
dQ:
	kF = 45
	goto dR
dT:
	base.MemoryCopy(m, e+3, cs+K+19, kJ)
	goto dU
dD:
	y = f
	goto d
dE:
	base.MemoryCopy(m, kK, e+1, fv)
	goto dF
dG:
	kL = 0
	if aW < kL {
		goto dV
	}
	kM = 43
dW:
	*(*uint8)(unsafe.Add(a, uint32(ct+2))) = uint8(kM)
	kN = aW >> 31
	cu = aW ^ kN - kN
	fw = kL
dX:
	kO = 10
	kP = base.I32_div_u_s(cu, kO)
	vw = cu - kP*kO | 48
	*(*uint8)(unsafe.Add(a, uint32(fw+K+18))) = uint8(vw)
	cv = fw - 1
	if 9 < uint32(cu) {
		cu = kP
		fw = cv
		goto dX
	}
	kQ = 0 - cv
	if kQ != 0 {
		goto dY
	}
dZ:
	kR = 1 - cv
	goto dH
dV:
	kM = 45
	goto dW
dY:
	base.MemoryCopy(m, ct+3, cv+K+19, kQ)
	goto dZ
bM:
	if ld != 92 {
		bK = bJ
		goto I
	}
	le = b + 12
	vX = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(le))) = vX + (cx - bJ + 1)
	if fz != 0 {
		bK = bd
		goto I
	}
	lf = b + 12
	vY = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = vY + 1
	goto H
bN:
	lg = b + 12
	vZ = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = vZ + (cx - bJ)
	goto bO
be:
	wc = 48
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(wc)
	fP = 1
	goto bK
bf:
	wd = 45
	*(*uint8)(unsafe.Add(a, uint32(cy))) = uint8(wd)
	hK = base.I64_reinterpret_f64(g4) ^ int64(-9223372036854775807-1)
	g = b + 17
	fC = 1
	goto bg
bh:
	aN = rE | 4503599627370496
	goto bi
bj:
	fD = cz - 1075
	goto bk
bl:
	fE = lr
	rI = hL
	goto bm
bn:
	rJ = 18014398509481983
	goto bo
bp:
	lw = fD - 2
	goto bq
br:
	rS = 64
	goto bt
bu:
	lx = 9
	goto bv
d0:
	wi = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = wi + lS
	be = fH - g
	if uint64(er) <= uint64(es) {
		h = be
		goto i
	}
	Au = *(*int64)(unsafe.Add(a, uint32(lR)+uint32(_consts[3])))
	bZ = Au << (uint(bY) % 64)
	if uint64(hW-es) < uint64(bZ) {
		h = be
		goto i
	}
	hZ = 2147483648
	h0 = 32
	sa = int64(uint64(hT+hV+hU+hZ) >> (uint(h0) % 64))
	sb = hX + bZ
	sc = sb + hY
	sd = int64(uint64(hO+hZ) >> (uint(h0) % 64))
	lT = be + g - 1
	et = 0
	eu = sa + (eo + ep) + hS
d1:
	se = et + sc
	if base.B2i32(uint64(eu+(sd+(em+en)+hN+es^-1)) <= uint64(et+(sb+en+em+sd+a4*(hM-hR)-ep-eo-sa+hY+1)))&base.B2i32(uint64(er) <= uint64(se)) != 0 {
		h = be
		goto i
	}
	wj = int32(*(*uint8)(unsafe.Add(a, uint32(lT))))
	wk = wj - 1
	*(*uint8)(unsafe.Add(a, uint32(lT))) = uint8(wk)
	if uint64(er) <= uint64(se) {
		h = be
		goto i
	}
	if uint64(bZ) <= uint64(eu+(-2-(sc+(rZ+r3+int64(uint64(r4+hZ)>>(uint(h0)%64))+r0)))) {
		et = et + bZ
		eu = eu - bZ
		goto d1
	}
	h = be
	goto i
o:
	if g == bL {
		goto d2
	}
d3:
	wh = ai + 48
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(wh)
	lQ = bL + 1
	if lQ != T {
		fH = lQ
		goto R
	}
	h = T - g
	goto i
bx:
	lO = 10
	lP = base.I32_div_u_s(t, lO)
	ai = lP
	aj = t - lP*lO
	goto o
by:
	lM = 100
	lN = base.I32_div_u_s(t, lM)
	ai = lN
	aj = t - lN*lM
	goto o
bz:
	lK = 1000
	lL = base.I32_div_u_s(t, lK)
	ai = lL
	aj = t - lL*lK
	goto o
bA:
	lI = 10000
	lJ = base.I32_div_u_s(t, lI)
	ai = lJ
	aj = t - lJ*lI
	goto o
bB:
	lG = 100000
	lH = base.I32_div_u_s(t, lG)
	ai = lH
	aj = t - lH*lG
	goto o
bC:
	lE = 1000000
	lF = base.I32_div_u_s(t, lE)
	ai = lF
	aj = t - lF*lE
	goto o
bD:
	lC = 10000000
	lD = base.I32_div_u_s(t, lC)
	ai = lD
	aj = t - lD*lC
	goto o
bE:
	lA = 100000000
	lB = base.I32_div_u_s(t, lA)
	ai = lB
	aj = t - lB*lA
	goto o
bF:
	ly = 1000000000
	lz = base.I32_div_u_s(t, ly)
	ai = lz
	aj = t - lz*ly
	goto o
R:
	lR = fG - 8
	lS = cA - 1
	hY = base.I64_extend_i32_u(aj) << (uint(bY) % 64)
	es = hY + hX
	if uint64(hW) < uint64(es) {
		t = aj
		cA = lS
		bL = fH
		fG = lR
		goto bw
	}
	goto d0
d2:
	if ai == 0 {
		fH = g
		goto R
	}
	goto d3
d4:
	wm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = wm + fI
	if fI+1 <= -9 {
		goto d5
	}
	bf = cC - g
	if uint64(h2-bw) < uint64(bv) {
		h = bf
		goto i
	}
	si = *(*int64)(unsafe.Add(a, uint32(lX)))
	ev = si * er
	if uint64(ev) <= uint64(bw) {
		h = bf
		goto i
	}
	sj = 0
	sk = 2147483648
	sl = 32
	sm = bw + bv
	lY = bf + g - 1
	b0 = sm
	ew = sj
d6:
	if base.B2i32(uint64(ew+(ev-bw)) <= uint64(b0+(sj-si*(eo+ep+int64(uint64(hT+hV+hU+sk)>>(uint(sl)%64))+hS+(em+en+int64(uint64(hO+sk)>>(uint(sl)%64))+hN^-1)))))&base.B2i32(uint64(ev) <= uint64(b0)) != 0 {
		h = bf
		goto i
	}
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(lY))))
	wo = wn - 1
	*(*uint8)(unsafe.Add(a, uint32(lY))) = uint8(wo)
	if uint64(ev) <= uint64(b0) {
		h = bf
		goto i
	}
	if uint64(bv) <= uint64(ew+(h1*10-sm)) {
		b0 = b0 + bv
		ew = ew - bv
		goto d6
	}
	h = bf
	goto i
F:
	lX = lV + 8
	fI = lU - 1
	h2 = h1 * 10
	bw = sg & r5
	if uint64(h2) <= uint64(bw) {
		h1 = h2
		sf = bw
		lU = fI
		lV = lX
		cB = cC
		goto bG
	}
	goto d4
bH:
	if sh&255 == 0 {
		cC = g
		goto F
	}
	goto bI
d5:
	h = cC - g
	goto i
G:
	aX = aa - 1
	if uint32(aX) <= 20 {
		goto d7
	}
	l5 = 5
	if uint32(aa+l5) <= uint32(l5) {
		goto d8
	}
	l8 = 1
	if h == l8 {
		goto d9
	}
	mf = g + 2
	fN = h - 1
	if uint32(T) <= uint32(mf+fN) {
		goto ea
	}
	if fN != 0 {
		goto eb
	}
ec:
	wu = 46
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(wu)
	cG = h + g
	wv = 101
	*(*uint8)(unsafe.Add(a, uint32(cG+1))) = uint8(wv)
	if uint32(cG+6) < uint32(T) {
		goto ed
	}
	mm = 0
ee:
	z = mm + h + 2
	goto c
bJ:
	if aE == 0 {
		z = aa
		goto c
	}
	base.MemoryFill(m, cD, int32(48), aE)
	z = aa
	goto c
d7:
	fJ = aa + g
	l3 = fJ + 1
	if uint32(T) <= uint32(l3-aE) {
		goto ef
	}
	l4 = 0 - aE
	if l4 != 0 {
		goto eg
	}
eh:
	wp = 46
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(wp)
	z = h + 1
	goto c
ef:
	z = h
	goto c
eg:
	base.MemoryCopy(m, l3, fJ, l4)
	goto eh
d8:
	l6 = 2 - aa
	l7 = g + l6
	if uint32(T) <= uint32(l7+h) {
		goto ei
	}
	fK = g + 2
	if uint32(T) <= uint32(fK) {
		goto ej
	}
	if h != 0 {
		goto ek
	}
el:
	wq = 48
	*(*uint8)(unsafe.Add(a, uint32(cy+fC))) = uint8(wq)
	wr = 46
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(wr)
	if aa == 0 {
		goto S
	}
	fL = 0 - aa
	if uint32(T) <= uint32(fK+fL) {
		goto em
	}
	if fL == 0 {
		goto S
	}
	base.MemoryFill(m, fK, int32(48), fL)
S:
	z = h + l6
	goto c
ei:
	z = h
	goto c
ej:
	z = h
	goto c
ek:
	base.MemoryCopy(m, l7, g, h)
	goto el
em:
	z = h
	goto c
d9:
	if uint32(T) <= uint32(g+1) {
		z = l8
		goto c
	}
	ws = 101
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ws)
	if uint32(T) <= uint32(g+6) {
		z = 2
		goto c
	}
	l9 = 0
	if aX < l9 {
		goto en
	}
	ma = 43
eo:
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ma)
	mb = aX >> 31
	cE = aX ^ mb - mb
	fM = l9
ep:
	mc = 10
	md = base.I32_div_u_s(cE, mc)
	wt = cE - md*mc | 48
	*(*uint8)(unsafe.Add(a, uint32(fM+L+18))) = uint8(wt)
	cF = fM - 1
	if 9 < uint32(cE) {
		cE = md
		fM = cF
		goto ep
	}
	me = 0 - cF
	if me != 0 {
		goto eq
	}
er:
	z = 3 - cF
	goto c
en:
	ma = 45
	goto eo
eq:
	base.MemoryCopy(m, g+3, cF+L+19, me)
	goto er
ea:
	z = h
	goto c
eb:
	base.MemoryCopy(m, mf, g+1, fN)
	goto ec
ed:
	mg = 0
	if aX < mg {
		goto es
	}
	mh = 43
et:
	*(*uint8)(unsafe.Add(a, uint32(cG+2))) = uint8(mh)
	mi = aX >> 31
	cH = aX ^ mi - mi
	fO = mg
eu:
	mj = 10
	mk = base.I32_div_u_s(cH, mj)
	ww = cH - mk*mj | 48
	*(*uint8)(unsafe.Add(a, uint32(fO+L+18))) = uint8(ww)
	cI = fO - 1
	if 9 < uint32(cH) {
		cH = mk
		fO = cI
		goto eu
	}
	ml = 0 - cI
	if ml != 0 {
		goto ev
	}
ew:
	mm = 1 - cI
	goto ee
es:
	mh = 45
	goto et
ev:
	base.MemoryCopy(m, cG+3, cI+L+19, ml)
	goto ew
a8:
	ms = 0
	mt = fQ
ex:
	fR = ms + 1
	mu = int32(uint32(mt) >> 4)
	if mu != 0 {
		ms = fR
		mt = mu
		goto ex
	}
	fS = fQ
	fT = mr + fR - 1
ey:
	wE = int32(*(*uint8)(unsafe.Add(a, uint32(fS&15)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(wE)
	mv = int32(uint32(fS) >> 4)
	if mv != 0 {
		fS = mv
		fT = fT - 1
		goto ey
	}
	cJ = fR
	goto a9
ba:
	my = 0
	mz = fU
ez:
	fV = my + 1
	mA = int32(uint32(mz) >> 4)
	if mA != 0 {
		my = fV
		mz = mA
		goto ez
	}
	fW = fU
	fX = mx + fV - 1
eA:
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(fW&15)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(wH)
	mB = int32(uint32(fW) >> 4)
	if mB != 0 {
		fW = mB
		fX = fX - 1
		goto eA
	}
	mC = fV
	goto bc
bb:
	mD = 0
	goto bd
A:
	return 0
b:
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 0 {
		p7 = p6
		goto a7
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Af = 0
	*(*uint8)(unsafe.Add(a, uint32(p6+Ae))) = uint8(Af)
	Ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dZ = Ag
	goto aF
aR:
	z4 = 11093
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(z4)
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	pS = b + 16 | 2
	if gU != 0 {
		goto eB
	}
	z6 = 48
	*(*uint8)(unsafe.Add(a, uint32(pS))) = uint8(z6)
	dW = 1
eC:
	z7 = 45
	*(*uint8)(unsafe.Add(a, uint32(b+dW+18))) = uint8(z7)
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	pX = dW + 3
	pY = pX + (b + 16)
	if gY != 0 {
		goto eD
	}
	if 124-dW == 0 {
		goto eE
	}
	z9 = 48
	*(*uint8)(unsafe.Add(a, uint32(pY))) = uint8(z9)
	p3 = 1
eF:
	p4 = p3
eG:
	dX = p4 + pX
	p5 = b + 16
	Aa = 0
	*(*uint8)(unsafe.Add(a, uint32(dX+p5))) = uint8(Aa)
	dY = b + 4
	if dX != 0 {
		goto eH
	}
eI:
	Ad = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = Ad + dX
	q = 0
	goto b
a6:
	pR = 3
	dV = b + 4
	z1 = *(*int32)(unsafe.Add(a, uint32(dV)))
	z2 = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	base.MemoryCopy(m, z1+z2, int32(9121006), pR)
	z3 = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	*(*int32)(unsafe.Add(a, uint32(dV)+4)) = z3 + pR
	q = 0
	goto b
a5:
	pQ = 11
	dU = b + 4
	zY = *(*int32)(unsafe.Add(a, uint32(dU)))
	zZ = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	base.MemoryCopy(m, zY+zZ, int32(9113889), pQ)
	z0 = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	*(*int32)(unsafe.Add(a, uint32(dU)+4)) = z0 + pQ
	q = 0
	goto b
aP:
	g7 = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	dH = b + 16
	zu = m.G0
	P = zu - 32
	m.G0 = P
	if base.F64_eq(g7, float64(0)) != 0 {
		goto eJ
	}
	tR = base.I64_reinterpret_f64(g7)
	if tR < 0 {
		goto eK
	}
	iG = tR
	n = dH
	gG = 0
eL:
	tS = iG & 4503599627370495
	dI = base.I32_wrap_i64(int64(uint64(iG)>>52)) & 2047
	if dI != 0 {
		goto eM
	}
	aT = tS
eN:
	tT = 1
	tU = aT << (uint(tT) % 64)
	iH = tU | tT
	if dI != 0 {
		goto eO
	}
	gH = -1074
eP:
	oW = gH - 1
	if dI != 0 {
		goto eQ
	}
	tV = base.I64_clz(iH & 9007199254740991)
	gI = -1065 - base.I32_wrap_i64(tV)
	tW = iH << (uint(53-(tV^63)) % 64)
eR:
	gJ = P + 16
	*(*int32)(unsafe.Add(a, uint32(gJ)+12)) = 0
	oX = gI - 10
	oY = 3
	oZ = (base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-oX), float64(0.30102999566398114))))+347)>>(uint(oY)%32) + 1
	o0 = oZ << 4
	zx = int32(*(*int16)(unsafe.Add(a, uint32(o0)+uint32(_consts[1]))))
	*(*int32)(unsafe.Add(a, uint32(gJ)+8)) = zx
	Az = *(*int64)(unsafe.Add(a, uint32(o0)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(gJ))) = Az
	*(*int32)(unsafe.Add(a, uint32(P+12))) = 348 - oZ<<(uint(oY)%32)
	zy = base.B2i32(aT == 4503599627370496)
	if aT == 4503599627370496 {
		goto eS
	}
	tX = tU - 1
eT:
	if aT == 4503599627370496 {
		goto eU
	}
	o1 = oW
eV:
	tY = tX << (uint(base.I64_extend_i32_u(o1-oX)) % 64)
	tZ = tW << 10
	zz = *(*int32)(unsafe.Add(a, uint32(P)+24))
	t0 = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aT == 0 {
		goto eW
	}
	t1 = 0
	t2 = aT
eX:
	t3 = 1
	t4 = t1 + t3
	t5 = t2 << (uint(t3) % 64)
	if 0 <= t5 {
		t1 = t4
		t2 = t5
		goto eX
	}
	t6 = t4 & 4294967295
eY:
	t7 = aT << (uint(t6) % 64)
	I = 32
	iI = int64(uint64(t7) >> (uint(I) % 64))
	a7 = int64(uint64(t0) >> (uint(I) % 64))
	iJ = iI * a7
	aU = 4294967295
	bD = t0 & aU
	t8 = iI * bD
	eT = int64(uint64(t8) >> (uint(I) % 64))
	t9 = t7 & aU
	ua = t9 * a7
	eU = int64(uint64(ua) >> (uint(I) % 64))
	iK = t8&aU + int64(uint64(bD*t9)>>(uint(I)%64)) + ua&aU
	iL = 2147483648
	ub = int64(uint64(tY) >> (uint(I) % 64))
	uc = bD * ub
	ud = int64(uint64(uc) >> (uint(I) % 64))
	ue = ub * a7
	uf = tY & aU
	ug = a7 * uf
	uh = int64(uint64(ug) >> (uint(I) % 64))
	ui = uc&aU + int64(uint64(bD*uf)>>(uint(I)%64)) + ug&aU
	iM = 1
	b7 = base.I64_extend_i32_u(-54 - (gI + zz))
	bE = iM << (uint(b7) % 64)
	uj = bE - iM
	iN = int64(uint64(tZ) >> (uint(I) % 64))
	iO = a7 * iN
	uk = bD * iN
	eV = int64(uint64(uk) >> (uint(I) % 64))
	ul = 4294966272
	um = tZ & ul
	un = a7 * um
	eW = int64(uint64(un) >> (uint(I) % 64))
	iP = un & ul
	iQ = uk & aU
	iR = int64(uint64(bD*um) >> (uint(I) % 64))
	eX = iO + eV + eW + int64(uint64(iP+(iQ+iR)+iL)>>(uint(I)%64)) - iM
	aA = base.I32_wrap_i64(int64(uint64(eX) >> (uint(b7) % 64)))
	if uint32(aA) < 10 {
		aB = 1
		goto x
	}
	if uint32(aA) < 100 {
		aB = 2
		goto x
	}
	if uint32(aA) < 1000 {
		aB = 3
		goto x
	}
	if uint32(aA) < 10000 {
		aB = 4
		goto x
	}
	if uint32(aA) < 100000 {
		aB = 5
		goto x
	}
	if uint32(aA) < 1000000 {
		aB = 6
		goto x
	}
	if uint32(aA) < 10000000 {
		aB = 7
		goto x
	}
	if uint32(aA) < 100000000 {
		aB = 8
		goto x
	}
	if uint32(aA) < 1000000000 {
		goto eZ
	}
	o2 = 10
e0:
	aB = o2
x:
	X = b + 143
	eY = eX - (iJ + eT + eU + int64(uint64(iK+iL)>>(uint(I)%64)))
	iS = eX + (ud + ue + uh + int64(uint64(ui+iL)>>(uint(I)%64)) ^ -1)
	iT = eX & uj
	w = aA
	dJ = aB
	bQ = n
	gK = aB << 3
e1:
	switch dJ - 1 {
	case 0:
		ao = w
		ap = 0
		goto r
	case 1:
		goto e2
	case 2:
		goto e3
	case 3:
		goto e4
	case 4:
		goto e5
	case 5:
		goto e6
	case 6:
		goto e7
	case 7:
		goto e8
	case 8:
		goto e9
	case 9:
		goto fa
	default:
	}
	iX = iS
	ut = iT
	pp = dJ
	pq = 20852592 - gK
	dK = bQ
fb:
	uu = ut * 10
	uv = int64(uint64(uu) >> (uint(b7) % 64))
	if n == dK {
		goto fc
	}
fd:
	zE = base.I32_wrap_i64(uv) + 48
	*(*uint8)(unsafe.Add(a, uint32(dK))) = uint8(zE)
	pr = dK + 1
	if pr != X {
		dL = pr
		goto T
	}
	o = X - n
l:
	aI = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ad = aI + o
	if aI < 0 {
		goto U
	}
	if 21 < ad {
		goto U
	}
	if aI == 0 {
		C = ad
		goto f
	}
	dM = o + n
	if uint32(dM+aI) < uint32(X) {
		goto fe
	}
	pu = X - dM
	if pu == 0 {
		C = ad
		goto f
	}
	base.MemoryFill(m, dM, int32(48), pu)
	C = ad
f:
	bR = C + gG
ff:
	m.G0 = P + 32
	pP = b + 16
	zQ = 0
	*(*uint8)(unsafe.Add(a, uint32(bR+pP))) = uint8(zQ)
	dS = b + 4
	if bR != 0 {
		goto fg
	}
fh:
	zT = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	*(*int32)(unsafe.Add(a, uint32(dS)+4)) = zT + bR
	zU = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	gT = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	dT = b + 4
	if gT != 0 {
		goto fi
	}
fj:
	zX = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = zX + gT
	q = 0
	goto b
aO:
	oU = 2
	dE = b + 4
	zk = *(*int32)(unsafe.Add(a, uint32(dE)))
	zl = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	base.MemoryCopy(m, zk+zl, int32(9227731), oU)
	zm = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = zm + oU
	zn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dF = b + 4
	if gF != 0 {
		goto fk
	}
fl:
	zq = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = zq + gF
	oV = 2
	dG = b + 4
	zr = *(*int32)(unsafe.Add(a, uint32(dG)))
	zs = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	base.MemoryCopy(m, zr+zs, int32(9216735), oV)
	zt = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = zt + oV
	q = 0
	goto b
aN:
	gD = 4
	dB = b + gD
	za = *(*int32)(unsafe.Add(a, uint32(dB)))
	zb = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	base.MemoryCopy(m, za+zb, int32(9260229), gD)
	zc = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = zc + gD
	zd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dC = b + 4
	if gE != 0 {
		goto fm
	}
fn:
	zg = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	*(*int32)(unsafe.Add(a, uint32(dC)+4)) = zg + gE
	oT = 1
	dD = b + 4
	zh = *(*int32)(unsafe.Add(a, uint32(dD)))
	zi = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	base.MemoryCopy(m, zh+zi, int32(9260179), oT)
	zj = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = zj + oT
	q = 0
	goto b
aM:
	oN = 1
	ds = b + 4
	yP = *(*int32)(unsafe.Add(a, uint32(ds)))
	yQ = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	base.MemoryCopy(m, yP+yQ, int32(9287909), oN)
	yR = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = yR + oN
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if gw == 0 {
		goto E
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a0 = dt
	bk = dt
	du = dt
	gx = gw - 1
fo:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if oO != 34 {
		goto fp
	}
	if a0 != bk {
		goto fq
	}
fr:
	oQ = 1
	dy = b + 4
	y1 = *(*int32)(unsafe.Add(a, uint32(dy)))
	y2 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	base.MemoryCopy(m, y1+y2, int32(9007777), oQ)
	y3 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = y3 + oQ
	bl = bk
V:
	gA = 1
	oR = du + gA
	gB = bk + gA
	if uint32(gB) < uint32(dt+gw) {
		a0 = bl
		bk = gB
		du = oR
		gx = gx - gA
		goto fo
	}
	if bl == gB {
		goto E
	}
	gC = oR - bl
	dz = b + 4
	if gC != 0 {
		goto fs
	}
ft:
	y6 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = y6 + gC
E:
	oS = 1
	dA = b + 4
	y7 = *(*int32)(unsafe.Add(a, uint32(dA)))
	y8 = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	base.MemoryCopy(m, y7+y8, int32(9287909), oS)
	y9 = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = y9 + oS
	q = 0
	goto b
aJ:
	yI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dq = b + 4
	if gv != 0 {
		goto fu
	}
fv:
	yL = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = yL + gv
	oM = 1
	dr = b + 4
	yM = *(*int32)(unsafe.Add(a, uint32(dr)))
	yN = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	base.MemoryCopy(m, yM+yN, int32(9260380), oM)
	yO = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = yO + oM
	q = 0
	goto b
aI:
	yE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dp = b + 4
	if gu != 0 {
		goto fw
	}
fx:
	yH = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	*(*int32)(unsafe.Add(a, uint32(dp)+4)) = yH + gu
	q = 0
	goto b
aK:
	oL = 1
	dn = b + 4
	yx = *(*int32)(unsafe.Add(a, uint32(dn)))
	yy = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	base.MemoryCopy(m, yx+yy, int32(9137954), oL)
	yz = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = yz + oL
	yA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	do = b + 4
	if gt != 0 {
		goto fy
	}
fz:
	yD = *(*int32)(unsafe.Add(a, uint32(do)+4))
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = yD + gt
	q = 0
	goto b
aL:
	oK = 1
	dl = b + 4
	yq = *(*int32)(unsafe.Add(a, uint32(dl)))
	yr = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	base.MemoryCopy(m, yq+yr, int32(9274034), oK)
	ys = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = ys + oK
	yt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dm = b + 4
	if gs != 0 {
		goto fA
	}
fB:
	yw = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = yw + gs
	q = 0
	goto b
a4:
	oJ = 1
	dk = b + 4
	yn = *(*int32)(unsafe.Add(a, uint32(dk)))
	yo = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	base.MemoryCopy(m, yn+yo, int32(8389020), oJ)
	yp = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	*(*int32)(unsafe.Add(a, uint32(dk)+4)) = yp + oJ
	q = 0
	goto b
a3:
	oI = 1
	dj = b + 4
	yk = *(*int32)(unsafe.Add(a, uint32(dj)))
	yl = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	base.MemoryCopy(m, yk+yl, int32(8389274), oI)
	ym = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = ym + oI
	q = 0
	goto b
a2:
	oH = 1
	di = b + 4
	yh = *(*int32)(unsafe.Add(a, uint32(di)))
	yi = *(*int32)(unsafe.Add(a, uint32(di)+4))
	base.MemoryCopy(m, yh+yi, int32(9260179), oH)
	yj = *(*int32)(unsafe.Add(a, uint32(di)+4))
	*(*int32)(unsafe.Add(a, uint32(di)+4)) = yj + oH
	q = 0
	goto b
a1:
	oG = 1
	dh = b + 4
	ye = *(*int32)(unsafe.Add(a, uint32(dh)))
	yf = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	base.MemoryCopy(m, ye+yf, int32(9260380), oG)
	yg = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = yg + oG
	q = 0
	goto b
a0:
	oF = 1
	dg = b + 4
	yb = *(*int32)(unsafe.Add(a, uint32(dg)))
	yc = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	base.MemoryCopy(m, yb+yc, int32(9007719), oF)
	yd = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = yd + oF
	q = 0
	goto b
aZ:
	oE = 1
	df = b + 4
	x8 = *(*int32)(unsafe.Add(a, uint32(df)))
	x9 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	base.MemoryCopy(m, x8+x9, int32(9007856), oE)
	ya = *(*int32)(unsafe.Add(a, uint32(df)+4))
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = ya + oE
	q = 0
	goto b
aY:
	oD = 1
	de = b + 4
	x5 = *(*int32)(unsafe.Add(a, uint32(de)))
	x6 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	base.MemoryCopy(m, x5+x6, int32(9227519), oD)
	x7 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = x7 + oD
	q = 0
	goto b
aX:
	oC = 1
	dd = b + 4
	x2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	x3 = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	base.MemoryCopy(m, x2+x3, int32(9158226), oC)
	x4 = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	*(*int32)(unsafe.Add(a, uint32(dd)+4)) = x4 + oC
	q = 0
	goto b
aW:
	oB = 1
	dc = b + 4
	xZ = *(*int32)(unsafe.Add(a, uint32(dc)))
	x0 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	base.MemoryCopy(m, xZ+x0, int32(9159778), oB)
	x1 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = x1 + oB
	q = 0
	goto b
aV:
	oA = 3
	db = b + 4
	xW = *(*int32)(unsafe.Add(a, uint32(db)))
	xX = *(*int32)(unsafe.Add(a, uint32(db)+4))
	base.MemoryCopy(m, xW+xX, int32(9156203), oA)
	xY = *(*int32)(unsafe.Add(a, uint32(db)+4))
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = xY + oA
	q = 0
	goto b
aU:
	gr = 4
	da = b + gr
	xT = *(*int32)(unsafe.Add(a, uint32(da)))
	xU = *(*int32)(unsafe.Add(a, uint32(da)+4))
	base.MemoryCopy(m, xT+xU, int32(9227306), gr)
	xV = *(*int32)(unsafe.Add(a, uint32(da)+4))
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = xV + gr
	q = 0
	goto b
aT:
	g6 = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	cX = b + 16
	xq = m.G0
	O = xq - 32
	m.G0 = O
	if base.F64_eq(g6, float64(0)) != 0 {
		goto fC
	}
	s7 = base.I64_reinterpret_f64(g6)
	if s7 < 0 {
		goto fD
	}
	in = s7
	k = cX
	gd = 0
fE:
	s8 = in & 4503599627370495
	cY = base.I32_wrap_i64(int64(uint64(in)>>52)) & 2047
	if cY != 0 {
		goto fF
	}
	aR = s8
fG:
	s9 = 1
	ta = aR << (uint(s9) % 64)
	io = ta | s9
	if cY != 0 {
		goto fH
	}
	ge = -1074
fI:
	nF = ge - 1
	if cY != 0 {
		goto fJ
	}
	tb = base.I64_clz(io & 9007199254740991)
	gf = -1065 - base.I32_wrap_i64(tb)
	tc = io << (uint(53-(tb^63)) % 64)
fK:
	gg = O + 16
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = 0
	nG = gf - 10
	nH = 3
	nI = (base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-nG), float64(0.30102999566398114))))+347)>>(uint(nH)%32) + 1
	nJ = nI << 4
	xt = int32(*(*int16)(unsafe.Add(a, uint32(nJ)+uint32(_consts[1]))))
	*(*int32)(unsafe.Add(a, uint32(gg)+8)) = xt
	Ax = *(*int64)(unsafe.Add(a, uint32(nJ)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(gg))) = Ax
	*(*int32)(unsafe.Add(a, uint32(O+12))) = 348 - nI<<(uint(nH)%32)
	xu = base.B2i32(aR == 4503599627370496)
	if aR == 4503599627370496 {
		goto fL
	}
	td = ta - 1
fM:
	if aR == 4503599627370496 {
		goto fN
	}
	nK = nF
fO:
	te = td << (uint(base.I64_extend_i32_u(nK-nG)) % 64)
	tf = tc << 10
	xv = *(*int32)(unsafe.Add(a, uint32(O)+24))
	tg = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if aR == 0 {
		goto fP
	}
	th = 0
	ti = aR
fQ:
	tj = 1
	tk = th + tj
	tl = ti << (uint(tj) % 64)
	if 0 <= tl {
		th = tk
		ti = tl
		goto fQ
	}
	tm = tk & 4294967295
fR:
	tn = aR << (uint(tm) % 64)
	H = 32
	ip = int64(uint64(tn) >> (uint(H) % 64))
	a6 = int64(uint64(tg) >> (uint(H) % 64))
	iq = ip * a6
	aS = 4294967295
	bA = tg & aS
	to = ip * bA
	eI = int64(uint64(to) >> (uint(H) % 64))
	tp = tn & aS
	tq = tp * a6
	eJ = int64(uint64(tq) >> (uint(H) % 64))
	ir = to&aS + int64(uint64(bA*tp)>>(uint(H)%64)) + tq&aS
	is = 2147483648
	tr = int64(uint64(te) >> (uint(H) % 64))
	ts = bA * tr
	tt = int64(uint64(ts) >> (uint(H) % 64))
	tu = tr * a6
	tv = te & aS
	tw = a6 * tv
	tx = int64(uint64(tw) >> (uint(H) % 64))
	ty = ts&aS + int64(uint64(bA*tv)>>(uint(H)%64)) + tw&aS
	it = 1
	b4 = base.I64_extend_i32_u(-54 - (gf + xv))
	bB = it << (uint(b4) % 64)
	tz = bB - it
	iu = int64(uint64(tf) >> (uint(H) % 64))
	iv = a6 * iu
	tA = bA * iu
	eK = int64(uint64(tA) >> (uint(H) % 64))
	tB = 4294966272
	tC = tf & tB
	tD = a6 * tC
	eL = int64(uint64(tD) >> (uint(H) % 64))
	iw = tD & tB
	ix = tA & aS
	iy = int64(uint64(bA*tC) >> (uint(H) % 64))
	eM = iv + eK + eL + int64(uint64(iw+(ix+iy)+is)>>(uint(H)%64)) - it
	ay = base.I32_wrap_i64(int64(uint64(eM) >> (uint(b4) % 64)))
	if uint32(ay) < 10 {
		az = 1
		goto y
	}
	if uint32(ay) < 100 {
		az = 2
		goto y
	}
	if uint32(ay) < 1000 {
		az = 3
		goto y
	}
	if uint32(ay) < 10000 {
		az = 4
		goto y
	}
	if uint32(ay) < 100000 {
		az = 5
		goto y
	}
	if uint32(ay) < 1000000 {
		az = 6
		goto y
	}
	if uint32(ay) < 10000000 {
		az = 7
		goto y
	}
	if uint32(ay) < 100000000 {
		az = 8
		goto y
	}
	if uint32(ay) < 1000000000 {
		goto fS
	}
	nL = 10
fT:
	az = nL
y:
	W = b + 143
	eN = eM - (iq + eI + eJ + int64(uint64(ir+is)>>(uint(H)%64)))
	iz = eM + (tt + tu + tx + int64(uint64(ty+is)>>(uint(H)%64)) ^ -1)
	iA = eM & tz
	v = ay
	cZ = az
	bO = k
	gh = az << 3
fU:
	switch cZ - 1 {
	case 0:
		am = v
		an = 0
		goto s
	case 1:
		goto fV
	case 2:
		goto fW
	case 3:
		goto fX
	case 4:
		goto fY
	case 5:
		goto fZ
	case 6:
		goto f0
	case 7:
		goto f1
	case 8:
		goto f2
	case 9:
		goto f3
	default:
	}
	iE = iz
	tJ = iA
	n8 = cZ
	n9 = 20852592 - gh
	c0 = bO
f4:
	tK = tJ * 10
	tL = int64(uint64(tK) >> (uint(b4) % 64))
	if k == c0 {
		goto f5
	}
f6:
	xA = base.I32_wrap_i64(tL) + 48
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(xA)
	oa = c0 + 1
	if oa != W {
		c1 = oa
		goto W
	}
	l = W - k
m:
	aH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ac = aH + l
	if aH < 0 {
		goto X
	}
	if 21 < ac {
		goto X
	}
	if aH == 0 {
		B = ac
		goto g
	}
	c2 = l + k
	if uint32(c2+aH) < uint32(W) {
		goto f7
	}
	od = W - c2
	if od == 0 {
		B = ac
		goto g
	}
	base.MemoryFill(m, c2, int32(48), od)
	B = ac
g:
	bP = B + gd
f8:
	m.G0 = O + 32
	oy = b + 16
	xM = 0
	*(*uint8)(unsafe.Add(a, uint32(bP+oy))) = uint8(xM)
	c8 = b + 4
	if bP != 0 {
		goto f9
	}
ga:
	xP = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = xP + bP
	oz = 1
	c9 = b + 4
	xQ = *(*int32)(unsafe.Add(a, uint32(c9)))
	xR = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	base.MemoryCopy(m, xQ+xR, int32(9273839), oz)
	xS = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	*(*int32)(unsafe.Add(a, uint32(c9)+4)) = xS + oz
	q = 0
	goto b
aS:
	g5 = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	cL = b + 16
	w0 = m.G0
	N = w0 - 32
	m.G0 = N
	if base.F64_eq(g5, float64(0)) != 0 {
		goto gb
	}
	sn = base.I64_reinterpret_f64(g5)
	if sn < 0 {
		goto gc
	}
	h3 = sn
	i = cL
	f0 = 0
gd:
	so = h3 & 4503599627370495
	cM = base.I32_wrap_i64(int64(uint64(h3)>>52)) & 2047
	if cM != 0 {
		goto ge
	}
	aP = so
gf:
	sp = 1
	sq = aP << (uint(sp) % 64)
	h4 = sq | sp
	if cM != 0 {
		goto gg
	}
	f1 = -1074
gh:
	mL = f1 - 1
	if cM != 0 {
		goto gi
	}
	sr = base.I64_clz(h4 & 9007199254740991)
	f2 = -1065 - base.I32_wrap_i64(sr)
	ss = h4 << (uint(53-(sr^63)) % 64)
gj:
	f3 = N + 16
	*(*int32)(unsafe.Add(a, uint32(f3)+12)) = 0
	mM = f2 - 10
	mN = 3
	mO = (base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-61-mM), float64(0.30102999566398114))))+347)>>(uint(mN)%32) + 1
	mP = mO << 4
	w3 = int32(*(*int16)(unsafe.Add(a, uint32(mP)+uint32(_consts[1]))))
	*(*int32)(unsafe.Add(a, uint32(f3)+8)) = w3
	Av = *(*int64)(unsafe.Add(a, uint32(mP)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(f3))) = Av
	*(*int32)(unsafe.Add(a, uint32(N+12))) = 348 - mO<<(uint(mN)%32)
	w4 = base.B2i32(aP == 4503599627370496)
	if aP == 4503599627370496 {
		goto gk
	}
	st = sq - 1
gl:
	if aP == 4503599627370496 {
		goto gm
	}
	mQ = mL
gn:
	su = st << (uint(base.I64_extend_i32_u(mQ-mM)) % 64)
	sv = ss << 10
	w5 = *(*int32)(unsafe.Add(a, uint32(N)+24))
	sw = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if aP == 0 {
		goto gp
	}
	sx = 0
	sy = aP
gq:
	sz = 1
	sA = sx + sz
	sB = sy << (uint(sz) % 64)
	if 0 <= sB {
		sx = sA
		sy = sB
		goto gq
	}
	sC = sA & 4294967295
gr:
	sD = aP << (uint(sC) % 64)
	G = 32
	h5 = int64(uint64(sD) >> (uint(G) % 64))
	a5 = int64(uint64(sw) >> (uint(G) % 64))
	h6 = h5 * a5
	aQ = 4294967295
	bx = sw & aQ
	sE = h5 * bx
	ex = int64(uint64(sE) >> (uint(G) % 64))
	sF = sD & aQ
	sG = sF * a5
	ey = int64(uint64(sG) >> (uint(G) % 64))
	h7 = sE&aQ + int64(uint64(bx*sF)>>(uint(G)%64)) + sG&aQ
	h8 = 2147483648
	sH = int64(uint64(su) >> (uint(G) % 64))
	sI = bx * sH
	sJ = int64(uint64(sI) >> (uint(G) % 64))
	sK = sH * a5
	sL = su & aQ
	sM = a5 * sL
	sN = int64(uint64(sM) >> (uint(G) % 64))
	sO = sI&aQ + int64(uint64(bx*sL)>>(uint(G)%64)) + sM&aQ
	h9 = 1
	b1 = base.I64_extend_i32_u(-54 - (f2 + w5))
	by = h9 << (uint(b1) % 64)
	sP = by - h9
	ia = int64(uint64(sv) >> (uint(G) % 64))
	ib = a5 * ia
	sQ = bx * ia
	ez = int64(uint64(sQ) >> (uint(G) % 64))
	sR = 4294966272
	sS = sv & sR
	sT = a5 * sS
	eA = int64(uint64(sT) >> (uint(G) % 64))
	ic = sT & sR
	id = sQ & aQ
	ie = int64(uint64(bx*sS) >> (uint(G) % 64))
	eB = ib + ez + eA + int64(uint64(ic+(id+ie)+h8)>>(uint(G)%64)) - h9
	aw = base.I32_wrap_i64(int64(uint64(eB) >> (uint(b1) % 64)))
	if uint32(aw) < 10 {
		ax = 1
		goto z
	}
	if uint32(aw) < 100 {
		ax = 2
		goto z
	}
	if uint32(aw) < 1000 {
		ax = 3
		goto z
	}
	if uint32(aw) < 10000 {
		ax = 4
		goto z
	}
	if uint32(aw) < 100000 {
		ax = 5
		goto z
	}
	if uint32(aw) < 1000000 {
		ax = 6
		goto z
	}
	if uint32(aw) < 10000000 {
		ax = 7
		goto z
	}
	if uint32(aw) < 100000000 {
		ax = 8
		goto z
	}
	if uint32(aw) < 1000000000 {
		goto gs
	}
	mR = 10
gt:
	ax = mR
z:
	V = b + 143
	eC = eB - (h6 + ex + ey + int64(uint64(h7+h8)>>(uint(G)%64)))
	ig = eB + (sJ + sK + sN + int64(uint64(sO+h8)>>(uint(G)%64)) ^ -1)
	ih = eB & sP
	u = aw
	cN = ax
	bM = i
	f4 = ax << 3
gu:
	switch cN - 1 {
	case 0:
		ak = u
		al = 0
		goto t
	case 1:
		goto gv
	case 2:
		goto gw
	case 3:
		goto gx
	case 4:
		goto gy
	case 5:
		goto gz
	case 6:
		goto gA
	case 7:
		goto gB
	case 8:
		goto gC
	case 9:
		goto gD
	default:
	}
	il = ig
	sZ = ih
	ne = cN
	nf = 20852592 - f4
	cO = bM
gE:
	s0 = sZ * 10
	s1 = int64(uint64(s0) >> (uint(b1) % 64))
	if i == cO {
		goto gF
	}
gG:
	xa = base.I32_wrap_i64(s1) + 48
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(xa)
	ng = cO + 1
	if ng != V {
		cP = ng
		goto Y
	}
	j = V - i
n:
	aG = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ab = aG + j
	if aG < 0 {
		goto Z
	}
	if 21 < ab {
		goto Z
	}
	if aG == 0 {
		A = ab
		goto h
	}
	cQ = j + i
	if uint32(cQ+aG) < uint32(V) {
		goto gH
	}
	nj = V - cQ
	if nj == 0 {
		A = ab
		goto h
	}
	base.MemoryFill(m, cQ, int32(48), nj)
	A = ab
h:
	bN = A + f0
gI:
	m.G0 = N + 32
	nE = b + 16
	xm = 0
	*(*uint8)(unsafe.Add(a, uint32(bN+nE))) = uint8(xm)
	cW = b + 4
	if bN != 0 {
		goto gJ
	}
gK:
	xp = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = xp + bN
	q = 0
	goto b
aQ:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(U) <= 127 {
		goto gL
	}
	if uint32(U) <= 2047 {
		goto gM
	}
	if uint32(U) <= 65535 {
		goto gN
	}
	if 1114111 < uint32(U) {
		aF = 0
		goto C
	}
	fY = 63
	fZ = 128
	wS = U&fY | fZ
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(wS)
	wT = int32(uint32(U)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(wT)
	wU = int32(uint32(U)>>6)&fY | fZ
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(wU)
	wV = int32(uint32(U)>>12)&fY | fZ
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(wV)
	aF = 4
C:
	mK = b + 16
	wW = 0
	*(*uint8)(unsafe.Add(a, uint32(aF|mK))) = uint8(wW)
	cK = b + 4
	if aF != 0 {
		goto gO
	}
gP:
	wZ = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	*(*int32)(unsafe.Add(a, uint32(cK)+4)) = wZ + aF
	q = 0
	goto b
gL:
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(U)
	aF = 1
	goto C
gM:
	wN = U&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(wN)
	wO = int32(uint32(U)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(wO)
	aF = 2
	goto C
gN:
	mI = 63
	mJ = 128
	wP = U&mI | mJ
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(wP)
	wQ = int32(uint32(U)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(wQ)
	wR = int32(uint32(U)>>6)&mI | mJ
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(wR)
	aF = 3
	goto C
gO:
	wX = *(*int32)(unsafe.Add(a, uint32(cK)))
	wY = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	base.MemoryCopy(m, wX+wY, mK, aF)
	goto gP
gb:
	w1 = 48
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(w1)
	bN = 1
	goto gI
gc:
	w2 = 45
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(w2)
	h3 = base.I64_reinterpret_f64(g5) ^ int64(-9223372036854775807-1)
	i = b + 17
	f0 = 1
	goto gd
ge:
	aP = so | 4503599627370496
	goto gf
gg:
	f1 = cM - 1075
	goto gh
gi:
	f2 = mL
	ss = h4
	goto gj
gk:
	st = 18014398509481983
	goto gl
gm:
	mQ = f1 - 2
	goto gn
gp:
	sC = 64
	goto gr
gs:
	mR = 9
	goto gt
gQ:
	w7 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = w7 + nc
	bg = f5 - i
	if uint64(eC) <= uint64(eD) {
		j = bg
		goto n
	}
	Aw = *(*int64)(unsafe.Add(a, uint32(nb)+uint32(_consts[3])))
	b2 = Aw << (uint(b1) % 64)
	if uint64(ig-eD) < uint64(b2) {
		j = bg
		goto n
	}
	ij = 2147483648
	ik = 32
	sU = int64(uint64(ic+ie+id+ij) >> (uint(ik) % 64))
	sV = ih + b2
	sW = sV + ii
	sX = int64(uint64(h7+ij) >> (uint(ik) % 64))
	nd = bg + i - 1
	eE = 0
	eF = sU + (ez + eA) + ib
gR:
	sY = eE + sW
	if base.B2i32(uint64(eF+(sX+(ex+ey)+h6+eD^-1)) <= uint64(eE+(sV+ey+ex+sX+a5*(h5-ia)-eA-ez-sU+ii+1)))&base.B2i32(uint64(eC) <= uint64(sY)) != 0 {
		j = bg
		goto n
	}
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(nd))))
	w9 = w8 - 1
	*(*uint8)(unsafe.Add(a, uint32(nd))) = uint8(w9)
	if uint64(eC) <= uint64(sY) {
		j = bg
		goto n
	}
	if uint64(b2) <= uint64(eF+(-2-(sW+(sJ+sN+int64(uint64(sO+ij)>>(uint(ik)%64))+sK)))) {
		eE = eE + b2
		eF = eF - b2
		goto gR
	}
	j = bg
	goto n
t:
	if i == bM {
		goto gS
	}
gT:
	w6 = ak + 48
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(w6)
	na = bM + 1
	if na != V {
		f5 = na
		goto aa
	}
	j = V - i
	goto n
gv:
	m8 = 10
	m9 = base.I32_div_u_s(u, m8)
	ak = m9
	al = u - m9*m8
	goto t
gw:
	m6 = 100
	m7 = base.I32_div_u_s(u, m6)
	ak = m7
	al = u - m7*m6
	goto t
gx:
	m4 = 1000
	m5 = base.I32_div_u_s(u, m4)
	ak = m5
	al = u - m5*m4
	goto t
gy:
	m2 = 10000
	m3 = base.I32_div_u_s(u, m2)
	ak = m3
	al = u - m3*m2
	goto t
gz:
	m0 = 100000
	m1 = base.I32_div_u_s(u, m0)
	ak = m1
	al = u - m1*m0
	goto t
gA:
	mY = 1000000
	mZ = base.I32_div_u_s(u, mY)
	ak = mZ
	al = u - mZ*mY
	goto t
gB:
	mW = 10000000
	mX = base.I32_div_u_s(u, mW)
	ak = mX
	al = u - mX*mW
	goto t
gC:
	mU = 100000000
	mV = base.I32_div_u_s(u, mU)
	ak = mV
	al = u - mV*mU
	goto t
gD:
	mS = 1000000000
	mT = base.I32_div_u_s(u, mS)
	ak = mT
	al = u - mT*mS
	goto t
aa:
	nb = f4 - 8
	nc = cN - 1
	ii = base.I64_extend_i32_u(al) << (uint(b1) % 64)
	eD = ii + ih
	if uint64(ig) < uint64(eD) {
		u = al
		cN = nc
		bM = f5
		f4 = nb
		goto gu
	}
	goto gQ
gS:
	if ak == 0 {
		f5 = i
		goto aa
	}
	goto gT
gU:
	xb = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = xb + f6
	if f6+1 <= -9 {
		goto gV
	}
	bh = cP - i
	if uint64(im-bz) < uint64(by) {
		j = bh
		goto n
	}
	s2 = *(*int64)(unsafe.Add(a, uint32(nh)))
	eG = s2 * eC
	if uint64(eG) <= uint64(bz) {
		j = bh
		goto n
	}
	s3 = 0
	s4 = 2147483648
	s5 = 32
	s6 = bz + by
	ni = bh + i - 1
	b3 = s6
	eH = s3
gW:
	if base.B2i32(uint64(eH+(eG-bz)) <= uint64(b3+(s3-s2*(ez+eA+int64(uint64(ic+ie+id+s4)>>(uint(s5)%64))+ib+(ex+ey+int64(uint64(h7+s4)>>(uint(s5)%64))+h6^-1)))))&base.B2i32(uint64(eG) <= uint64(b3)) != 0 {
		j = bh
		goto n
	}
	xc = int32(*(*uint8)(unsafe.Add(a, uint32(ni))))
	xd = xc - 1
	*(*uint8)(unsafe.Add(a, uint32(ni))) = uint8(xd)
	if uint64(eG) <= uint64(b3) {
		j = bh
		goto n
	}
	if uint64(by) <= uint64(eH+(il*10-s6)) {
		b3 = b3 + by
		eH = eH - by
		goto gW
	}
	j = bh
	goto n
Y:
	nh = nf + 8
	f6 = ne - 1
	im = il * 10
	bz = s0 & sP
	if uint64(im) <= uint64(bz) {
		il = im
		sZ = bz
		ne = f6
		nf = nh
		cO = cP
		goto gE
	}
	goto gU
gF:
	if s1&255 == 0 {
		cP = i
		goto Y
	}
	goto gG
gV:
	j = cP - i
	goto n
Z:
	aY = ab - 1
	if uint32(aY) <= 20 {
		goto gX
	}
	nm = 5
	if uint32(ab+nm) <= uint32(nm) {
		goto gY
	}
	np = 1
	if j == np {
		goto gZ
	}
	nw = i + 2
	gb = j - 1
	if uint32(V) <= uint32(nw+gb) {
		goto g0
	}
	if gb != 0 {
		goto g1
	}
g2:
	xj = 46
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(xj)
	cT = j + i
	xk = 101
	*(*uint8)(unsafe.Add(a, uint32(cT+1))) = uint8(xk)
	if uint32(cT+6) < uint32(V) {
		goto g3
	}
	nD = 0
g4:
	A = nD + j + 2
	goto h
gH:
	if aG == 0 {
		A = ab
		goto h
	}
	base.MemoryFill(m, cQ, int32(48), aG)
	A = ab
	goto h
gX:
	f7 = ab + i
	nk = f7 + 1
	if uint32(V) <= uint32(nk-aG) {
		goto g5
	}
	nl = 0 - aG
	if nl != 0 {
		goto g6
	}
g7:
	xe = 46
	*(*uint8)(unsafe.Add(a, uint32(f7))) = uint8(xe)
	A = j + 1
	goto h
g5:
	A = j
	goto h
g6:
	base.MemoryCopy(m, nk, f7, nl)
	goto g7
gY:
	nn = 2 - ab
	no = i + nn
	if uint32(V) <= uint32(no+j) {
		goto g8
	}
	f8 = i + 2
	if uint32(V) <= uint32(f8) {
		goto g9
	}
	if j != 0 {
		goto ha
	}
hb:
	xf = 48
	*(*uint8)(unsafe.Add(a, uint32(cL+f0))) = uint8(xf)
	xg = 46
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(xg)
	if ab == 0 {
		goto ab
	}
	f9 = 0 - ab
	if uint32(V) <= uint32(f8+f9) {
		goto hc
	}
	if f9 == 0 {
		goto ab
	}
	base.MemoryFill(m, f8, int32(48), f9)
ab:
	A = j + nn
	goto h
g8:
	A = j
	goto h
g9:
	A = j
	goto h
ha:
	base.MemoryCopy(m, no, i, j)
	goto hb
hc:
	A = j
	goto h
gZ:
	if uint32(V) <= uint32(i+1) {
		A = np
		goto h
	}
	xh = 101
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(xh)
	if uint32(V) <= uint32(i+6) {
		A = 2
		goto h
	}
	nq = 0
	if aY < nq {
		goto hd
	}
	nr = 43
he:
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(nr)
	ns = aY >> 31
	cR = aY ^ ns - ns
	ga = nq
hf:
	nt = 10
	nu = base.I32_div_u_s(cR, nt)
	xi = cR - nu*nt | 48
	*(*uint8)(unsafe.Add(a, uint32(ga+N+18))) = uint8(xi)
	cS = ga - 1
	if 9 < uint32(cR) {
		cR = nu
		ga = cS
		goto hf
	}
	nv = 0 - cS
	if nv != 0 {
		goto hg
	}
hh:
	A = 3 - cS
	goto h
hd:
	nr = 45
	goto he
hg:
	base.MemoryCopy(m, i+3, cS+N+19, nv)
	goto hh
g0:
	A = j
	goto h
g1:
	base.MemoryCopy(m, nw, i+1, gb)
	goto g2
g3:
	nx = 0
	if aY < nx {
		goto hi
	}
	ny = 43
hj:
	*(*uint8)(unsafe.Add(a, uint32(cT+2))) = uint8(ny)
	nz = aY >> 31
	cU = aY ^ nz - nz
	gc = nx
hk:
	nA = 10
	nB = base.I32_div_u_s(cU, nA)
	xl = cU - nB*nA | 48
	*(*uint8)(unsafe.Add(a, uint32(gc+N+18))) = uint8(xl)
	cV = gc - 1
	if 9 < uint32(cU) {
		cU = nB
		gc = cV
		goto hk
	}
	nC = 0 - cV
	if nC != 0 {
		goto hl
	}
hm:
	nD = 1 - cV
	goto g4
hi:
	ny = 45
	goto hj
hl:
	base.MemoryCopy(m, cT+3, cV+N+19, nC)
	goto hm
gJ:
	xn = *(*int32)(unsafe.Add(a, uint32(cW)))
	xo = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	base.MemoryCopy(m, xn+xo, nE, bN)
	goto gK
fC:
	xr = 48
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(xr)
	bP = 1
	goto f8
fD:
	xs = 45
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(xs)
	in = base.I64_reinterpret_f64(g6) ^ int64(-9223372036854775807-1)
	k = b + 17
	gd = 1
	goto fE
fF:
	aR = s8 | 4503599627370496
	goto fG
fH:
	ge = cY - 1075
	goto fI
fJ:
	gf = nF
	tc = io
	goto fK
fL:
	td = 18014398509481983
	goto fM
fN:
	nK = ge - 2
	goto fO
fP:
	tm = 64
	goto fR
fS:
	nL = 9
	goto fT
hn:
	xx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = xx + n6
	bi = gi - k
	if uint64(eN) <= uint64(eO) {
		l = bi
		goto m
	}
	Ay = *(*int64)(unsafe.Add(a, uint32(n5)+uint32(_consts[3])))
	b5 = Ay << (uint(b4) % 64)
	if uint64(iz-eO) < uint64(b5) {
		l = bi
		goto m
	}
	iC = 2147483648
	iD = 32
	tE = int64(uint64(iw+iy+ix+iC) >> (uint(iD) % 64))
	tF = iA + b5
	tG = tF + iB
	tH = int64(uint64(ir+iC) >> (uint(iD) % 64))
	n7 = bi + k - 1
	eP = 0
	eQ = tE + (eK + eL) + iv
ho:
	tI = eP + tG
	if base.B2i32(uint64(eQ+(tH+(eI+eJ)+iq+eO^-1)) <= uint64(eP+(tF+eJ+eI+tH+a6*(ip-iu)-eL-eK-tE+iB+1)))&base.B2i32(uint64(eN) <= uint64(tI)) != 0 {
		l = bi
		goto m
	}
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(n7))))
	xz = xy - 1
	*(*uint8)(unsafe.Add(a, uint32(n7))) = uint8(xz)
	if uint64(eN) <= uint64(tI) {
		l = bi
		goto m
	}
	if uint64(b5) <= uint64(eQ+(-2-(tG+(tt+tx+int64(uint64(ty+iC)>>(uint(iD)%64))+tu)))) {
		eP = eP + b5
		eQ = eQ - b5
		goto ho
	}
	l = bi
	goto m
s:
	if k == bO {
		goto hp
	}
hq:
	xw = am + 48
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(xw)
	n4 = bO + 1
	if n4 != W {
		gi = n4
		goto ac
	}
	l = W - k
	goto m
fV:
	n2 = 10
	n3 = base.I32_div_u_s(v, n2)
	am = n3
	an = v - n3*n2
	goto s
fW:
	n0 = 100
	n1 = base.I32_div_u_s(v, n0)
	am = n1
	an = v - n1*n0
	goto s
fX:
	nY = 1000
	nZ = base.I32_div_u_s(v, nY)
	am = nZ
	an = v - nZ*nY
	goto s
fY:
	nW = 10000
	nX = base.I32_div_u_s(v, nW)
	am = nX
	an = v - nX*nW
	goto s
fZ:
	nU = 100000
	nV = base.I32_div_u_s(v, nU)
	am = nV
	an = v - nV*nU
	goto s
f0:
	nS = 1000000
	nT = base.I32_div_u_s(v, nS)
	am = nT
	an = v - nT*nS
	goto s
f1:
	nQ = 10000000
	nR = base.I32_div_u_s(v, nQ)
	am = nR
	an = v - nR*nQ
	goto s
f2:
	nO = 100000000
	nP = base.I32_div_u_s(v, nO)
	am = nP
	an = v - nP*nO
	goto s
f3:
	nM = 1000000000
	nN = base.I32_div_u_s(v, nM)
	am = nN
	an = v - nN*nM
	goto s
ac:
	n5 = gh - 8
	n6 = cZ - 1
	iB = base.I64_extend_i32_u(an) << (uint(b4) % 64)
	eO = iB + iA
	if uint64(iz) < uint64(eO) {
		v = an
		cZ = n6
		bO = gi
		gh = n5
		goto fU
	}
	goto hn
hp:
	if am == 0 {
		gi = k
		goto ac
	}
	goto hq
hr:
	xB = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = xB + gj
	if gj+1 <= -9 {
		goto hs
	}
	bj = c1 - k
	if uint64(iF-bC) < uint64(bB) {
		l = bj
		goto m
	}
	tM = *(*int64)(unsafe.Add(a, uint32(ob)))
	eR = tM * eN
	if uint64(eR) <= uint64(bC) {
		l = bj
		goto m
	}
	tN = 0
	tO = 2147483648
	tP = 32
	tQ = bC + bB
	oc = bj + k - 1
	b6 = tQ
	eS = tN
ht:
	if base.B2i32(uint64(eS+(eR-bC)) <= uint64(b6+(tN-tM*(eK+eL+int64(uint64(iw+iy+ix+tO)>>(uint(tP)%64))+iv+(eI+eJ+int64(uint64(ir+tO)>>(uint(tP)%64))+iq^-1)))))&base.B2i32(uint64(eR) <= uint64(b6)) != 0 {
		l = bj
		goto m
	}
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(oc))))
	xD = xC - 1
	*(*uint8)(unsafe.Add(a, uint32(oc))) = uint8(xD)
	if uint64(eR) <= uint64(b6) {
		l = bj
		goto m
	}
	if uint64(bB) <= uint64(eS+(iE*10-tQ)) {
		b6 = b6 + bB
		eS = eS - bB
		goto ht
	}
	l = bj
	goto m
W:
	ob = n9 + 8
	gj = n8 - 1
	iF = iE * 10
	bC = tK & tz
	if uint64(iF) <= uint64(bC) {
		iE = iF
		tJ = bC
		n8 = gj
		n9 = ob
		c0 = c1
		goto f4
	}
	goto hr
f5:
	if tL&255 == 0 {
		c1 = k
		goto W
	}
	goto f6
hs:
	l = c1 - k
	goto m
X:
	aZ = ac - 1
	if uint32(aZ) <= 20 {
		goto hu
	}
	og = 5
	if uint32(ac+og) <= uint32(og) {
		goto hv
	}
	oj = 1
	if l == oj {
		goto hw
	}
	oq = k + 2
	gp = l - 1
	if uint32(W) <= uint32(oq+gp) {
		goto hx
	}
	if gp != 0 {
		goto hy
	}
hz:
	xJ = 46
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(xJ)
	c5 = l + k
	xK = 101
	*(*uint8)(unsafe.Add(a, uint32(c5+1))) = uint8(xK)
	if uint32(c5+6) < uint32(W) {
		goto hA
	}
	ox = 0
hB:
	B = ox + l + 2
	goto g
f7:
	if aH == 0 {
		B = ac
		goto g
	}
	base.MemoryFill(m, c2, int32(48), aH)
	B = ac
	goto g
hu:
	gk = ac + k
	oe = gk + 1
	if uint32(W) <= uint32(oe-aH) {
		goto hC
	}
	of = 0 - aH
	if of != 0 {
		goto hD
	}
hE:
	xE = 46
	*(*uint8)(unsafe.Add(a, uint32(gk))) = uint8(xE)
	B = l + 1
	goto g
hC:
	B = l
	goto g
hD:
	base.MemoryCopy(m, oe, gk, of)
	goto hE
hv:
	oh = 2 - ac
	oi = k + oh
	if uint32(W) <= uint32(oi+l) {
		goto hF
	}
	gl = k + 2
	if uint32(W) <= uint32(gl) {
		goto hG
	}
	if l != 0 {
		goto hH
	}
hI:
	xF = 48
	*(*uint8)(unsafe.Add(a, uint32(cX+gd))) = uint8(xF)
	xG = 46
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(xG)
	if ac == 0 {
		goto ad
	}
	gm = 0 - ac
	if uint32(W) <= uint32(gl+gm) {
		goto hJ
	}
	if gm == 0 {
		goto ad
	}
	base.MemoryFill(m, gl, int32(48), gm)
ad:
	B = l + oh
	goto g
hF:
	B = l
	goto g
hG:
	B = l
	goto g
hH:
	base.MemoryCopy(m, oi, k, l)
	goto hI
hJ:
	B = l
	goto g
hw:
	if uint32(W) <= uint32(k+1) {
		B = oj
		goto g
	}
	xH = 101
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(xH)
	if uint32(W) <= uint32(k+6) {
		B = 2
		goto g
	}
	ok = 0
	if aZ < ok {
		goto hK
	}
	ol = 43
hL:
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(ol)
	om = aZ >> 31
	c3 = aZ ^ om - om
	gn = ok
hM:
	on = 10
	oo = base.I32_div_u_s(c3, on)
	xI = c3 - oo*on | 48
	*(*uint8)(unsafe.Add(a, uint32(gn+O+18))) = uint8(xI)
	c4 = gn - 1
	if 9 < uint32(c3) {
		c3 = oo
		gn = c4
		goto hM
	}
	op = 0 - c4
	if op != 0 {
		goto hN
	}
hO:
	B = 3 - c4
	goto g
hK:
	ol = 45
	goto hL
hN:
	base.MemoryCopy(m, k+3, c4+O+19, op)
	goto hO
hx:
	B = l
	goto g
hy:
	base.MemoryCopy(m, oq, k+1, gp)
	goto hz
hA:
	or = 0
	if aZ < or {
		goto hP
	}
	os = 43
hQ:
	*(*uint8)(unsafe.Add(a, uint32(c5+2))) = uint8(os)
	ot = aZ >> 31
	c6 = aZ ^ ot - ot
	gq = or
hR:
	ou = 10
	ov = base.I32_div_u_s(c6, ou)
	xL = c6 - ov*ou | 48
	*(*uint8)(unsafe.Add(a, uint32(gq+O+18))) = uint8(xL)
	c7 = gq - 1
	if 9 < uint32(c6) {
		c6 = ov
		gq = c7
		goto hR
	}
	ow = 0 - c7
	if ow != 0 {
		goto hS
	}
hT:
	ox = 1 - c7
	goto hB
hP:
	os = 45
	goto hQ
hS:
	base.MemoryCopy(m, c5+3, c7+O+19, ow)
	goto hT
f9:
	xN = *(*int32)(unsafe.Add(a, uint32(c8)))
	xO = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	base.MemoryCopy(m, xN+xO, oy, bP)
	goto ga
fA:
	yu = *(*int32)(unsafe.Add(a, uint32(dm)))
	yv = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	base.MemoryCopy(m, yu+yv, yt, gs)
	goto fB
fy:
	yB = *(*int32)(unsafe.Add(a, uint32(do)))
	yC = *(*int32)(unsafe.Add(a, uint32(do)+4))
	base.MemoryCopy(m, yB+yC, yA, gt)
	goto fz
fw:
	yF = *(*int32)(unsafe.Add(a, uint32(dp)))
	yG = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	base.MemoryCopy(m, yF+yG, yE, gu)
	goto fx
fu:
	yJ = *(*int32)(unsafe.Add(a, uint32(dq)))
	yK = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	base.MemoryCopy(m, yJ+yK, yI, gv)
	goto fv
fp:
	if oO != 92 {
		bl = a0
		goto V
	}
	gy = du - a0 + 1
	dv = b + 4
	if gy != 0 {
		goto hU
	}
hV:
	yU = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = yU + gy
	if gx != 0 {
		bl = bk
		goto V
	}
	oP = 1
	dw = b + 4
	yV = *(*int32)(unsafe.Add(a, uint32(dw)))
	yW = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	base.MemoryCopy(m, yV+yW, int32(9007777), oP)
	yX = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = yX + oP
	goto E
hU:
	yS = *(*int32)(unsafe.Add(a, uint32(dv)))
	yT = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	base.MemoryCopy(m, yS+yT, a0, gy)
	goto hV
fq:
	gz = du - a0
	dx = b + 4
	if gz != 0 {
		goto hW
	}
hX:
	y0 = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = y0 + gz
	goto fr
hW:
	yY = *(*int32)(unsafe.Add(a, uint32(dx)))
	yZ = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	base.MemoryCopy(m, yY+yZ, a0, gz)
	goto hX
fs:
	y4 = *(*int32)(unsafe.Add(a, uint32(dz)))
	y5 = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	base.MemoryCopy(m, y4+y5, bl, gC)
	goto ft
fm:
	ze = *(*int32)(unsafe.Add(a, uint32(dC)))
	zf = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	base.MemoryCopy(m, ze+zf, zd, gE)
	goto fn
fk:
	zo = *(*int32)(unsafe.Add(a, uint32(dF)))
	zp = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	base.MemoryCopy(m, zo+zp, zn, gF)
	goto fl
eJ:
	zv = 48
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(zv)
	bR = 1
	goto ff
eK:
	zw = 45
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(zw)
	iG = base.I64_reinterpret_f64(g7) ^ int64(-9223372036854775807-1)
	n = b + 17
	gG = 1
	goto eL
eM:
	aT = tS | 4503599627370496
	goto eN
eO:
	gH = dI - 1075
	goto eP
eQ:
	gI = oW
	tW = iH
	goto eR
eS:
	tX = 18014398509481983
	goto eT
eU:
	o1 = gH - 2
	goto eV
eW:
	t6 = 64
	goto eY
eZ:
	o2 = 9
	goto e0
hY:
	zB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = zB + pn
	bm = gL - n
	if uint64(eY) <= uint64(eZ) {
		o = bm
		goto l
	}
	AA = *(*int64)(unsafe.Add(a, uint32(pm)+uint32(_consts[3])))
	b8 = AA << (uint(b7) % 64)
	if uint64(iS-eZ) < uint64(b8) {
		o = bm
		goto l
	}
	iV = 2147483648
	iW = 32
	uo = int64(uint64(iP+iR+iQ+iV) >> (uint(iW) % 64))
	up = iT + b8
	uq = up + iU
	ur = int64(uint64(iK+iV) >> (uint(iW) % 64))
	po = bm + n - 1
	e0 = 0
	e1 = uo + (eV + eW) + iO
hZ:
	us = e0 + uq
	if base.B2i32(uint64(e1+(ur+(eT+eU)+iJ+eZ^-1)) <= uint64(e0+(up+eU+eT+ur+a7*(iI-iN)-eW-eV-uo+iU+1)))&base.B2i32(uint64(eY) <= uint64(us)) != 0 {
		o = bm
		goto l
	}
	zC = int32(*(*uint8)(unsafe.Add(a, uint32(po))))
	zD = zC - 1
	*(*uint8)(unsafe.Add(a, uint32(po))) = uint8(zD)
	if uint64(eY) <= uint64(us) {
		o = bm
		goto l
	}
	if uint64(b8) <= uint64(e1+(-2-(uq+(ud+uh+int64(uint64(ui+iV)>>(uint(iW)%64))+ue)))) {
		e0 = e0 + b8
		e1 = e1 - b8
		goto hZ
	}
	o = bm
	goto l
r:
	if n == bQ {
		goto h0
	}
h1:
	zA = ao + 48
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(zA)
	pl = bQ + 1
	if pl != X {
		gL = pl
		goto ae
	}
	o = X - n
	goto l
e2:
	pj = 10
	pk = base.I32_div_u_s(w, pj)
	ao = pk
	ap = w - pk*pj
	goto r
e3:
	ph = 100
	pi = base.I32_div_u_s(w, ph)
	ao = pi
	ap = w - pi*ph
	goto r
e4:
	pf = 1000
	pg = base.I32_div_u_s(w, pf)
	ao = pg
	ap = w - pg*pf
	goto r
e5:
	pd = 10000
	pe = base.I32_div_u_s(w, pd)
	ao = pe
	ap = w - pe*pd
	goto r
e6:
	pb = 100000
	pc = base.I32_div_u_s(w, pb)
	ao = pc
	ap = w - pc*pb
	goto r
e7:
	o9 = 1000000
	pa = base.I32_div_u_s(w, o9)
	ao = pa
	ap = w - pa*o9
	goto r
e8:
	o7 = 10000000
	o8 = base.I32_div_u_s(w, o7)
	ao = o8
	ap = w - o8*o7
	goto r
e9:
	o5 = 100000000
	o6 = base.I32_div_u_s(w, o5)
	ao = o6
	ap = w - o6*o5
	goto r
fa:
	o3 = 1000000000
	o4 = base.I32_div_u_s(w, o3)
	ao = o4
	ap = w - o4*o3
	goto r
ae:
	pm = gK - 8
	pn = dJ - 1
	iU = base.I64_extend_i32_u(ap) << (uint(b7) % 64)
	eZ = iU + iT
	if uint64(iS) < uint64(eZ) {
		w = ap
		dJ = pn
		bQ = gL
		gK = pm
		goto e1
	}
	goto hY
h0:
	if ao == 0 {
		gL = n
		goto ae
	}
	goto h1
h2:
	zF = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = zF + gM
	if gM+1 <= -9 {
		goto h3
	}
	bn = dL - n
	if uint64(iY-bF) < uint64(bE) {
		o = bn
		goto l
	}
	uw = *(*int64)(unsafe.Add(a, uint32(ps)))
	e2 = uw * eY
	if uint64(e2) <= uint64(bF) {
		o = bn
		goto l
	}
	ux = 0
	uy = 2147483648
	uz = 32
	uA = bF + bE
	pt = bn + n - 1
	b9 = uA
	e3 = ux
h4:
	if base.B2i32(uint64(e3+(e2-bF)) <= uint64(b9+(ux-uw*(eV+eW+int64(uint64(iP+iR+iQ+uy)>>(uint(uz)%64))+iO+(eT+eU+int64(uint64(iK+uy)>>(uint(uz)%64))+iJ^-1)))))&base.B2i32(uint64(e2) <= uint64(b9)) != 0 {
		o = bn
		goto l
	}
	zG = int32(*(*uint8)(unsafe.Add(a, uint32(pt))))
	zH = zG - 1
	*(*uint8)(unsafe.Add(a, uint32(pt))) = uint8(zH)
	if uint64(e2) <= uint64(b9) {
		o = bn
		goto l
	}
	if uint64(bE) <= uint64(e3+(iX*10-uA)) {
		b9 = b9 + bE
		e3 = e3 - bE
		goto h4
	}
	o = bn
	goto l
T:
	ps = pq + 8
	gM = pp - 1
	iY = iX * 10
	bF = uu & uj
	if uint64(iY) <= uint64(bF) {
		iX = iY
		ut = bF
		pp = gM
		pq = ps
		dK = dL
		goto fb
	}
	goto h2
fc:
	if uv&255 == 0 {
		dL = n
		goto T
	}
	goto fd
h3:
	o = dL - n
	goto l
U:
	a1 = ad - 1
	if uint32(a1) <= 20 {
		goto h5
	}
	px = 5
	if uint32(ad+px) <= uint32(px) {
		goto h6
	}
	pA = 1
	if o == pA {
		goto h7
	}
	pH = n + 2
	gR = o - 1
	if uint32(X) <= uint32(pH+gR) {
		goto h8
	}
	if gR != 0 {
		goto h9
	}
ia:
	zN = 46
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(zN)
	dP = o + n
	zO = 101
	*(*uint8)(unsafe.Add(a, uint32(dP+1))) = uint8(zO)
	if uint32(dP+6) < uint32(X) {
		goto ib
	}
	pO = 0
ic:
	C = pO + o + 2
	goto f
fe:
	if aI == 0 {
		C = ad
		goto f
	}
	base.MemoryFill(m, dM, int32(48), aI)
	C = ad
	goto f
h5:
	gN = ad + n
	pv = gN + 1
	if uint32(X) <= uint32(pv-aI) {
		goto id
	}
	pw = 0 - aI
	if pw != 0 {
		goto ie
	}
ig:
	zI = 46
	*(*uint8)(unsafe.Add(a, uint32(gN))) = uint8(zI)
	C = o + 1
	goto f
id:
	C = o
	goto f
ie:
	base.MemoryCopy(m, pv, gN, pw)
	goto ig
h6:
	py = 2 - ad
	pz = n + py
	if uint32(X) <= uint32(pz+o) {
		goto ih
	}
	gO = n + 2
	if uint32(X) <= uint32(gO) {
		goto ii
	}
	if o != 0 {
		goto ij
	}
ik:
	zJ = 48
	*(*uint8)(unsafe.Add(a, uint32(dH+gG))) = uint8(zJ)
	zK = 46
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(zK)
	if ad == 0 {
		goto af
	}
	gP = 0 - ad
	if uint32(X) <= uint32(gO+gP) {
		goto il
	}
	if gP == 0 {
		goto af
	}
	base.MemoryFill(m, gO, int32(48), gP)
af:
	C = o + py
	goto f
ih:
	C = o
	goto f
ii:
	C = o
	goto f
ij:
	base.MemoryCopy(m, pz, n, o)
	goto ik
il:
	C = o
	goto f
h7:
	if uint32(X) <= uint32(n+1) {
		C = pA
		goto f
	}
	zL = 101
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(zL)
	if uint32(X) <= uint32(n+6) {
		C = 2
		goto f
	}
	pB = 0
	if a1 < pB {
		goto im
	}
	pC = 43
in:
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(pC)
	pD = a1 >> 31
	dN = a1 ^ pD - pD
	gQ = pB
io:
	pE = 10
	pF = base.I32_div_u_s(dN, pE)
	zM = dN - pF*pE | 48
	*(*uint8)(unsafe.Add(a, uint32(gQ+P+18))) = uint8(zM)
	dO = gQ - 1
	if 9 < uint32(dN) {
		dN = pF
		gQ = dO
		goto io
	}
	pG = 0 - dO
	if pG != 0 {
		goto ip
	}
iq:
	C = 3 - dO
	goto f
im:
	pC = 45
	goto in
ip:
	base.MemoryCopy(m, n+3, dO+P+19, pG)
	goto iq
h8:
	C = o
	goto f
h9:
	base.MemoryCopy(m, pH, n+1, gR)
	goto ia
ib:
	pI = 0
	if a1 < pI {
		goto ir
	}
	pJ = 43
is:
	*(*uint8)(unsafe.Add(a, uint32(dP+2))) = uint8(pJ)
	pK = a1 >> 31
	dQ = a1 ^ pK - pK
	gS = pI
it:
	pL = 10
	pM = base.I32_div_u_s(dQ, pL)
	zP = dQ - pM*pL | 48
	*(*uint8)(unsafe.Add(a, uint32(gS+P+18))) = uint8(zP)
	dR = gS - 1
	if 9 < uint32(dQ) {
		dQ = pM
		gS = dR
		goto it
	}
	pN = 0 - dR
	if pN != 0 {
		goto iu
	}
iv:
	pO = 1 - dR
	goto ic
ir:
	pJ = 45
	goto is
iu:
	base.MemoryCopy(m, dP+3, dR+P+19, pN)
	goto iv
fg:
	zR = *(*int32)(unsafe.Add(a, uint32(dS)))
	zS = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	base.MemoryCopy(m, zR+zS, pP, bR)
	goto fh
fi:
	zV = *(*int32)(unsafe.Add(a, uint32(dT)))
	zW = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	base.MemoryCopy(m, zV+zW, zU, gT)
	goto fj
eB:
	pT = 0
	pU = gU
iw:
	gV = pT + 1
	pV = int32(uint32(pU) >> 4)
	if pV != 0 {
		pT = gV
		pU = pV
		goto iw
	}
	gW = gU
	gX = pS + gV - 1
ix:
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(gW&15)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(z5)
	pW = int32(uint32(gW) >> 4)
	if pW != 0 {
		gW = pW
		gX = gX - 1
		goto ix
	}
	dW = gV
	goto eC
eD:
	pZ = 0
	p0 = gY
iy:
	gZ = pZ + 1
	p1 = int32(uint32(p0) >> 4)
	if p1 != 0 {
		pZ = gZ
		p0 = p1
		goto iy
	}
	g0 = gY
	g1 = pY + gZ - 1
iz:
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(g0&15)+uint32(_consts[4]))))
	*(*uint8)(unsafe.Add(a, uint32(g1))) = uint8(z8)
	p2 = int32(uint32(g0) >> 4)
	if p2 != 0 {
		g0 = p2
		g1 = g1 - 1
		goto iz
	}
	p3 = gZ
	goto eF
eE:
	p4 = 0
	goto eG
eH:
	Ab = *(*int32)(unsafe.Add(a, uint32(dY)))
	Ac = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	base.MemoryCopy(m, Ab+Ac, p5, dX)
	goto eI
aG:
	Ak = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(bG))) = l2
	Al = Fn3012(m, Ak, 20860544, bG)
	a = m.M
	Am = m.ExcPending
	if Am != 0 {
		goto A
	}
	An = Fn3537(m, dZ)
	a = m.M
	Ao = m.ExcPending
	if Ao != 0 {
		goto A
	}
	p8 = Al
	goto aH
}
func Fn3670(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dF, k, d, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var bi, c, bj, bk, dT, bl, I, dU, bm, bn, dV, bo, bp, bq, br, dW int32
	var bs, b, bt, bu, bv, J, K, bw, dX, bx, dY, by, L, bz, N, dZ int32
	var d0, bA, d1, d2, bB, d3, d4, bC, d5, d6, d7, bD, d8, bE, d9, bF int32
	var n, ea, eb, ec, ed, bG, bH, O, P, ee, bI, ef, Q, eg, eh, bJ int32
	var bK, R, S, ei, bL, ej, T, ek, el, bM, bN, U, V, em, bO, en int32
	var W, eo, ep, eq, er, bP, es, e, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, f int32
	var eQ, bQ, eR, bR, eS, eT, eU, X, bS, eV, eW, eX, bT, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, Y, bU, bV, Z, aa, bW, e9, bX int32
	var fa, bY, ab, bZ, ac, fb, ad, b0, b1, ae, af, b2, fc, b3, fd, b4 int32
	var ag, b5, ah, b6, b7, o, p, fe, b8, ff, fg, b9, q, r, fh, ca int32
	var fi, fj, ai, cb, cc, aj, ak, cd, fk, ce, fl, cf, al, cg, am, fm int32
	var an, ch, ci, ao, ap, cj, fn, ck, fo, cl, aq, cm, ar, fp, cn, fq int32
	var co, fr, cp, s, fs, ft, cq, t, u, fu, cr, fv, fw, fx, as, cs int32
	var ct, at, au, cu, fy, cv, fz, cw, av, cx, aw, fA, ax, cy, cz, ay int32
	var az, cA, fB, cB, fC, cC, aA, cD, aB, fD, cE, cF, aC, aD, fE, cG int32
	var fF, F, v, w, fG, cH, fH, fI, cI, cJ, aE, aF, fJ, cK, fK, G int32
	var x, y, fL, cL, fM, fN, aG, cM, cN, aH, aI, cO, fO, cP, fP, cQ int32
	var aJ, cR, aK, fQ, aL, cS, cT, aM, aN, cU, fR, cV, fS, cW, aO, cX int32
	var aP, fT, fU, cY, cZ, aQ, aR, fV, c0, fW, H, z, A, fX, c1, fY int32
	var fZ, aS, c2, c3, aT, aU, c4, f0, c5, f1, c6, aV, c7, aW, f2, aX int32
	var c8, c9, aY, aZ, da, f3, db, f4, dc, a0, dd, a1, g, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, gs, h, gt, a2, B, C, gu, de, gv, gw, i, gx, gy int32
	var gz, gA, df, gB, gC, gD, a3, dg, dh, a4, a5, di, gE, dj, gF, dk int32
	var a6, dl, a7, gG, a8, dm, dn, a9, ba, do, gH, dp, gI, dq, bb, dr int32
	var bc, gJ, ds, gK, gL, gM, bd, dt, gN, gO, gP, du, D, gQ, gR, E int32
	var gS, gT, l, gU, gV, gW, gX, gY, gZ, dv, dw, dx, dy, be, bf, dz int32
	var g0, dA, g1, dB, bg, dC, bh, g2, j, g3, g4, g5, g6, dD, g7, g8 int32
	var dE, g9 int32
	dF = m.G0
	k = dF - 16
	m.G0 = k
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	dG = *(*int32)(unsafe.Add(a, _consts[6]))
	if d == dG {
		goto K
	}
	dH = *(*int32)(unsafe.Add(a, _consts[7]))
	if d == dH {
		goto L
	}
	dI = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == dI {
		goto M
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == dJ {
		goto N
	}
	dK = *(*int32)(unsafe.Add(a, _consts[10]))
	if d == dK {
		goto O
	}
	dL = *(*int32)(unsafe.Add(a, _consts[11]))
	if d == dL {
		goto P
	}
	dM = *(*int32)(unsafe.Add(a, _consts[12]))
	if d == dM {
		goto Q
	}
	dN = *(*int32)(unsafe.Add(a, _consts[13]))
	if d == dN {
		goto R
	}
	dO = *(*int32)(unsafe.Add(a, _consts[14]))
	if d == dO {
		goto S
	}
	dP = *(*int32)(unsafe.Add(a, _consts[15]))
	if d == dP {
		goto T
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[16]))
	if d == dQ {
		goto U
	}
	dR = 22738868
	dS = *(*int32)(unsafe.Add(a, _consts[17]))
	if dS == d {
		goto V
	}
	bi = 0
W:
	c = bi
c:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(bj) {
		goto X
	}
	if bj == 0 {
		goto f
	}
	I = l0 + 48
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dU == 6 {
		goto Y
	}
	bm = 1
	bn = Fn9547(m, I, bm)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if bn != 0 {
		b = bn
		goto h
	}
	bo = 9
	bp = I
	bq = bm
	br = 4
Z:
	Fn9530(m, bo, bq, 0, br, bp)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
b:
	m.G0 = k + 16
	return
K:
	c = 22738924
	goto c
L:
	c = 22738812
	goto c
M:
	c = 22738840
	goto c
N:
	c = 22738952
	goto c
O:
	c = 22738980
	goto c
P:
	c = 22738784
	goto c
Q:
	c = 22738756
	goto c
R:
	c = 22738896
	goto c
S:
	c = 22739064
	goto c
T:
	c = 22739008
	goto c
U:
	c = 22739036
	goto c
V:
	bi = dR
	goto W
i:
	if Y == 17 {
		goto aa
	}
	ad = Y
ab:
	if ad != 10 {
		ai = ad
		goto j
	}
	b0 = b + 16
	b1 = 8436788
	if b0 == b1 {
		goto ac
	}
	ae = b0
	af = b1
	b2 = 10
ad:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+uint32(_consts[18]))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+uint32(_consts[18]))))
	if b3 == b4 {
		goto ae
	}
	ah = b3 - b4
k:
	if ah != 0 {
		goto af
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[19]))
	if b6 == 0 {
		goto ag
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	o = Fn28022(m, b7)
	a = m.M
	p = Fn9490(m, o&-8+24)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	b8 = p + 16
	if o != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	ff = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b8))) = uint8(ff)
	goto b
aj:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = e8
	goto i
f:
	dZ = Fn11261(m)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = dZ
	bA = *(*int32)(unsafe.Add(a, _consts[20]))
	if bA != 0 {
		goto ak
	}
al:
	bB = *(*int32)(unsafe.Add(a, _consts[19]))
	if bB != 0 {
		goto am
	}
an:
	bC = *(*int32)(unsafe.Add(a, _consts[21]))
	if bC != 0 {
		goto ao
	}
ap:
	d7 = *(*int32)(unsafe.Add(a, _consts[22]))
	bD = Fn11258(m, d7, 8544799, 35)
	a = m.M
	if bD == 0 {
		goto aq
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(d8+20)))
	d9 = *(*int32)(unsafe.Add(a, _consts[23]))
	if bE != 0 {
		goto ar
	}
	bF = d9
as:
	n = bF
at:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ea&64 == 0 {
		goto au
	}
av:
	Fn9581(m, l1, 8544808, 26, n)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = 9357320
	bH = *(*int32)(unsafe.Add(a, _consts[24]))
	if bH == 0 {
		Q = bG
		goto l
	}
	O = bH
	P = 25488420
aw:
	ee = *(*int32)(unsafe.Add(a, uint32(O)))
	if ed != ee {
		goto ax
	}
	ef = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = ef
l:
	Fn9582(m, l1, 8480063, 12, Q)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bJ = 9357320
	bK = *(*int32)(unsafe.Add(a, _consts[24]))
	if bK == 0 {
		T = bJ
		goto m
	}
	R = bK
	S = 25488420
ay:
	ei = *(*int32)(unsafe.Add(a, uint32(R)))
	if eh != ei {
		goto az
	}
	ej = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = ej
m:
	Fn9582(m, l1, 8762635, 20, T)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bM = 9357320
	bN = *(*int32)(unsafe.Add(a, _consts[24]))
	if bN == 0 {
		W = bM
		goto n
	}
	U = bN
	V = 25488420
aA:
	em = *(*int32)(unsafe.Add(a, uint32(U)))
	if el != em {
		goto aB
	}
	en = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = en
n:
	Fn9582(m, l1, 8762399, 18, W)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn9577(m, l1, 8521721, 13, ep)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if er != 0 {
		goto aC
	}
	bP = 8771639
aD:
	Fn9582(m, l1, 8662197, 20, bP)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	et = 22738924
	eu = *(*int32)(unsafe.Add(a, _consts[6]))
	if e == eu {
		f = et
		goto d
	}
	ev = 22738812
	ew = *(*int32)(unsafe.Add(a, _consts[7]))
	if e == ew {
		f = ev
		goto d
	}
	ex = 22738840
	ey = *(*int32)(unsafe.Add(a, _consts[8]))
	if e == ey {
		f = ex
		goto d
	}
	ez = 22738952
	eA = *(*int32)(unsafe.Add(a, _consts[9]))
	if e == eA {
		f = ez
		goto d
	}
	eB = 22738980
	eC = *(*int32)(unsafe.Add(a, _consts[10]))
	if e == eC {
		f = eB
		goto d
	}
	eD = 22738784
	eE = *(*int32)(unsafe.Add(a, _consts[11]))
	if e == eE {
		f = eD
		goto d
	}
	eF = 22738756
	eG = *(*int32)(unsafe.Add(a, _consts[12]))
	if e == eG {
		f = eF
		goto d
	}
	eH = 22738896
	eI = *(*int32)(unsafe.Add(a, _consts[13]))
	if e == eI {
		f = eH
		goto d
	}
	eJ = 22739064
	eK = *(*int32)(unsafe.Add(a, _consts[14]))
	if e == eK {
		f = eJ
		goto d
	}
	eL = 22739008
	eM = *(*int32)(unsafe.Add(a, _consts[15]))
	if e == eM {
		f = eL
		goto d
	}
	eN = 22739036
	eO = *(*int32)(unsafe.Add(a, _consts[16]))
	if e == eO {
		f = eN
		goto d
	}
	eP = *(*int32)(unsafe.Add(a, _consts[17]))
	if eP != e {
		bQ = 9357320
		goto aE
	}
	f = 22738868
d:
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bQ = eQ
aE:
	Fn9582(m, l1, 8847876, 8, bQ)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, _consts[27]))
	if bR != 0 {
		goto aF
	}
aG:
	eZ = *(*int32)(unsafe.Add(a, _consts[28]))
	switch eZ {
	case 0:
		goto aH
	default:
	case 2:
		goto aI
	case 3:
		goto aJ
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn9577(m, l1, 8601853, 20, e3)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
g:
	e5 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if e5 == 1 {
		goto aK
	}
	Fn9582(m, l1, 8653842, 16, 8771639)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto b
h:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bt != 3 {
		Y = bt
		goto i
	}
	bu = b + 16
	bv = 8713214
	if bu == bv {
		goto aL
	}
	J = bu
	K = bv
	bw = 3
aM:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+uint32(_consts[18]))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+uint32(_consts[18]))))
	if bx == by {
		goto aN
	}
	N = bx - by
o:
	if N != 0 {
		goto aj
	}
	goto f
Y:
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if bs == 0 {
		goto f
	}
	b = bs
	goto h
X:
	bk = 1
	Fn9529(m, 0, bk)
	a = m.M
	dT = m.ExcPending
	if dT == 0 {
		bl = 0
		bo = bk
		bp = bl
		bq = 0
		br = bl
		goto Z
	}
a:
	return
aL:
	N = 0
	goto o
aO:
	N = 0
	goto o
aN:
	L = 1
	bz = bw - L
	if bz != 0 {
		J = J + L
		K = K + L
		bw = bz
		goto aM
	}
	goto aO
ak:
	d1 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	Fn9582(m, l1, 8762757, 17, d1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto al
am:
	d3 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Fn9582(m, l1, 8436788, 10, d3)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto an
ao:
	d5 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	Fn9582(m, l1, 8436693, 11, d5)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto ap
aq:
	n = 0
	goto at
ar:
	bF = bE
	goto as
au:
	eb = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = eb + 1
	goto av
ax:
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if bI != 0 {
		O = bI
		P = P + 4
		goto aw
	}
	Q = bG
	goto l
az:
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if bL != 0 {
		R = bL
		S = S + 4
		goto ay
	}
	T = bJ
	goto m
aB:
	bO = *(*int32)(unsafe.Add(a, uint32(V)))
	if bO != 0 {
		U = bO
		V = V + 4
		goto aA
	}
	W = bM
	goto n
aC:
	bP = 8690071
	goto aD
aF:
	eS = *(*int32)(unsafe.Add(a, _consts[31]))
	eT = Fn11261(m)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = eT
	X = eS
	bS = bR
aP:
	eV = *(*int32)(unsafe.Add(a, uint32(X)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	Fn9597(m, k, eW)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	bT = bS - 1
	if bT != 0 {
		X = X + 4
		bS = bT
		goto aP
	}
	Fn9584(m, l1, 8610621, 12, k)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto aG
aJ:
	Fn9582(m, l1, 8601853, 20, 8392832)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto g
aI:
	Fn9582(m, l1, 8601853, 20, 8751914)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto g
aH:
	Fn9582(m, l1, 8601853, 20, 8818017)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto g
aK:
	Fn9582(m, l1, 8653842, 16, 8690071)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto b
j:
	if ai == 11 {
		goto aQ
	}
	an = ai
aR:
	if an != 26 {
		as = an
		goto p
	}
	ch = b + 16
	ci = 8544808
	if ch == ci {
		goto aS
	}
	ao = ch
	ap = ci
	cj = 26
aT:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+uint32(_consts[18]))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(fo)+uint32(_consts[18]))))
	if ck == cl {
		goto aU
	}
	ar = ck - cl
q:
	if ar != 0 {
		goto aV
	}
	fp = *(*int32)(unsafe.Add(a, _consts[22]))
	cn = Fn11258(m, fp, 8544799, 35)
	a = m.M
	if cn == 0 {
		goto aW
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(fq+20)))
	fr = *(*int32)(unsafe.Add(a, _consts[23]))
	if co != 0 {
		goto aX
	}
	cp = fr
aY:
	s = cp
aZ:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if fs&64 == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
af:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = fj
	goto j
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
a1:
	fg = *(*int32)(unsafe.Add(a, _consts[20]))
	b9 = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	q = Fn28022(m, b9)
	a = m.M
	r = Fn9490(m, q&-8+24)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	ca = r + 16
	if q != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	fi = 0
	*(*uint8)(unsafe.Add(a, uint32(q+ca))) = uint8(fi)
	goto b
aa:
	bU = b + 16
	bV = 8762757
	if bU == bV {
		goto a4
	}
	Z = bU
	aa = bV
	bW = 17
a5:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+uint32(_consts[18]))))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[18]))))
	if bX == bY {
		goto a6
	}
	ac = bX - bY
r:
	if ac == 0 {
		goto a1
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = fb
	goto ab
a4:
	ac = 0
	goto r
a7:
	ac = 0
	goto r
a6:
	ab = 1
	bZ = bW - ab
	if bZ != 0 {
		Z = Z + ab
		aa = aa + ab
		bW = bZ
		goto a5
	}
	goto a7
ac:
	ah = 0
	goto k
a8:
	ah = 0
	goto k
ae:
	ag = 1
	b5 = b2 - ag
	if b5 != 0 {
		ae = ae + ag
		af = af + ag
		b2 = b5
		goto ad
	}
	goto a8
ah:
	base.MemoryCopy(m, b8, b7, o)
	goto ai
a2:
	base.MemoryCopy(m, ca, b9, q)
	goto a3
p:
	if as == 12 {
		goto a9
	}
	ax = as
ba:
	if ax != 20 {
		aG = ax
		goto s
	}
	cy = b + 16
	cz = 8762635
	if cy == cz {
		goto bb
	}
	ay = cy
	az = cz
	cA = 20
bc:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[18]))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(fC)+uint32(_consts[18]))))
	if cB == cC {
		goto bd
	}
	aB = cB - cC
t:
	if aB != 0 {
		goto be
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cE = 9357320
	cF = *(*int32)(unsafe.Add(a, _consts[24]))
	if cF == 0 {
		F = cE
		goto u
	}
	aC = cF
	aD = 25488420
bf:
	fE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if fD != fE {
		goto bg
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	F = fF
u:
	v = Fn28022(m, F)
	a = m.M
	w = Fn9490(m, v&-8+24)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	cH = w + 16
	if v != 0 {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(v+cH))) = uint8(fH)
	goto b
aV:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = fx
	goto p
a0:
	fw = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = fw + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
bj:
	ft = *(*int32)(unsafe.Add(a, _consts[21]))
	cq = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	t = Fn28022(m, cq)
	a = m.M
	u = Fn9490(m, t&-8+24)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	cr = u + 16
	if t != 0 {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(t+cr))) = uint8(fv)
	goto b
aQ:
	cb = b + 16
	cc = 8436693
	if cb == cc {
		goto bm
	}
	aj = cb
	ak = cc
	cd = 11
bn:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(fk)+uint32(_consts[18]))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+uint32(_consts[18]))))
	if ce == cf {
		goto bo
	}
	am = ce - cf
v:
	if am == 0 {
		goto bj
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = fm
	goto aR
bm:
	am = 0
	goto v
bp:
	am = 0
	goto v
bo:
	al = 1
	cg = cd - al
	if cg != 0 {
		aj = aj + al
		ak = ak + al
		cd = cg
		goto bn
	}
	goto bp
aS:
	ar = 0
	goto q
bq:
	ar = 0
	goto q
aU:
	aq = 1
	cm = cj - aq
	if cm != 0 {
		ao = ao + aq
		ap = ap + aq
		cj = cm
		goto aT
	}
	goto bq
aW:
	s = 0
	goto aZ
aX:
	cp = co
	goto aY
bk:
	base.MemoryCopy(m, cr, cq, t)
	goto bl
s:
	if aG == 18 {
		goto br
	}
	aL = aG
bs:
	if aL != 13 {
		aS = aL
		goto w
	}
	cS = b + 16
	cT = 8521721
	if cS == cT {
		goto bt
	}
	aM = cS
	aN = cT
	cU = 13
bu:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[18]))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+uint32(_consts[18]))))
	if cV == cW {
		goto bv
	}
	aP = cV - cW
x:
	if aP != 0 {
		goto bw
	}
	fT = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = fT
	goto b
be:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = fN
	goto s
bx:
	fI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = 9357320
	cJ = *(*int32)(unsafe.Add(a, _consts[24]))
	if cJ == 0 {
		G = cI
		goto y
	}
	aE = cJ
	aF = 25488420
by:
	fJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if fI != fJ {
		goto bz
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	G = fK
y:
	x = Fn28022(m, G)
	a = m.M
	y = Fn9490(m, x&-8+24)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	cL = y + 16
	if x != 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(x+cL))) = uint8(fM)
	goto b
a9:
	cs = b + 16
	ct = 8480063
	if cs == ct {
		goto bC
	}
	at = cs
	au = ct
	cu = 12
bD:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(fy)+uint32(_consts[18]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[18]))))
	if cv == cw {
		goto bE
	}
	aw = cv - cw
z:
	if aw == 0 {
		goto bx
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = fA
	goto ba
bC:
	aw = 0
	goto z
bF:
	aw = 0
	goto z
bE:
	av = 1
	cx = cu - av
	if cx != 0 {
		at = at + av
		au = au + av
		cu = cx
		goto bD
	}
	goto bF
bb:
	aB = 0
	goto t
bG:
	aB = 0
	goto t
bd:
	aA = 1
	cD = cA - aA
	if cD != 0 {
		ay = ay + aA
		az = az + aA
		cA = cD
		goto bc
	}
	goto bG
bg:
	cG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if cG != 0 {
		aC = cG
		aD = aD + 4
		goto bf
	}
	F = cE
	goto u
bh:
	base.MemoryCopy(m, cH, F, v)
	goto bi
bz:
	cK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cK != 0 {
		aE = cK
		aF = aF + 4
		goto by
	}
	G = cI
	goto y
bA:
	base.MemoryCopy(m, cL, G, x)
	goto bB
w:
	if aS == 20 {
		goto bH
	}
	aX = aS
bI:
	if aX != 8 {
		a3 = aX
		goto A
	}
	c8 = b + 16
	c9 = 8847876
	if c8 == c9 {
		goto bJ
	}
	aY = c8
	aZ = c9
	da = 8
bK:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+uint32(_consts[18]))))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+uint32(_consts[18]))))
	if db == dc {
		goto bL
	}
	a1 = db - dc
B:
	if a1 != 0 {
		goto bM
	}
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	f5 = 22738924
	f6 = *(*int32)(unsafe.Add(a, _consts[6]))
	if g == f6 {
		h = f5
		goto e
	}
	f7 = 22738812
	f8 = *(*int32)(unsafe.Add(a, _consts[7]))
	if g == f8 {
		h = f7
		goto e
	}
	f9 = 22738840
	ga = *(*int32)(unsafe.Add(a, _consts[8]))
	if g == ga {
		h = f9
		goto e
	}
	gb = 22738952
	gc = *(*int32)(unsafe.Add(a, _consts[9]))
	if g == gc {
		h = gb
		goto e
	}
	gd = 22738980
	ge = *(*int32)(unsafe.Add(a, _consts[10]))
	if g == ge {
		h = gd
		goto e
	}
	gf = 22738784
	gg = *(*int32)(unsafe.Add(a, _consts[11]))
	if g == gg {
		h = gf
		goto e
	}
	gh = 22738756
	gi = *(*int32)(unsafe.Add(a, _consts[12]))
	if g == gi {
		h = gh
		goto e
	}
	gj = 22738896
	gk = *(*int32)(unsafe.Add(a, _consts[13]))
	if g == gk {
		h = gj
		goto e
	}
	gl = 22739064
	gm = *(*int32)(unsafe.Add(a, _consts[14]))
	if g == gm {
		h = gl
		goto e
	}
	gn = 22739008
	gp = *(*int32)(unsafe.Add(a, _consts[15]))
	if g == gp {
		h = gn
		goto e
	}
	gq = 22739036
	gr = *(*int32)(unsafe.Add(a, _consts[16]))
	if g == gr {
		h = gq
		goto e
	}
	gs = *(*int32)(unsafe.Add(a, _consts[17]))
	if gs != g {
		a2 = 9357320
		goto bN
	}
	h = 22738868
e:
	gt = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a2 = gt
bN:
	B = Fn28022(m, a2)
	a = m.M
	C = Fn9490(m, B&-8+24)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(C))) = 94489280513
	de = C + 16
	if B != 0 {
		goto bO
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	gv = 0
	*(*uint8)(unsafe.Add(a, uint32(B+de))) = uint8(gv)
	goto b
bw:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = fZ
	goto w
bQ:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cY = 9357320
	cZ = *(*int32)(unsafe.Add(a, _consts[24]))
	if cZ == 0 {
		H = cY
		goto C
	}
	aQ = cZ
	aR = 25488420
bR:
	fV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if fU != fV {
		goto bS
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	H = fW
C:
	z = Fn28022(m, H)
	a = m.M
	A = Fn9490(m, z&-8+24)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	c1 = A + 16
	if z != 0 {
		goto bT
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	fY = 0
	*(*uint8)(unsafe.Add(a, uint32(z+c1))) = uint8(fY)
	goto b
br:
	cM = b + 16
	cN = 8762399
	if cM == cN {
		goto bV
	}
	aH = cM
	aI = cN
	cO = 18
bW:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+uint32(_consts[18]))))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+uint32(_consts[18]))))
	if cP == cQ {
		goto bX
	}
	aK = cP - cQ
D:
	if aK == 0 {
		goto bQ
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = fQ
	goto bs
bV:
	aK = 0
	goto D
bY:
	aK = 0
	goto D
bX:
	aJ = 1
	cR = cO - aJ
	if cR != 0 {
		aH = aH + aJ
		aI = aI + aJ
		cO = cR
		goto bW
	}
	goto bY
bt:
	aP = 0
	goto x
bZ:
	aP = 0
	goto x
bv:
	aO = 1
	cX = cU - aO
	if cX != 0 {
		aM = aM + aO
		aN = aN + aO
		cU = cX
		goto bu
	}
	goto bZ
bS:
	c0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if c0 != 0 {
		aQ = c0
		aR = aR + 4
		goto bR
	}
	H = cY
	goto C
bT:
	base.MemoryCopy(m, c1, H, z)
	goto bU
A:
	if a3 == 12 {
		goto b0
	}
	a8 = a3
b1:
	if a8 != 20 {
		dv = a8
		goto E
	}
	dm = b + 16
	dn = 8601853
	if dm == dn {
		goto b2
	}
	a9 = dm
	ba = dn
	do = 20
b3:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+uint32(_consts[18]))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+uint32(_consts[18]))))
	if dp == dq {
		goto b4
	}
	bc = dp - dq
F:
	if bc != 0 {
		goto b5
	}
	gJ = *(*int32)(unsafe.Add(a, _consts[28]))
	switch gJ {
	case 0:
		goto b6
	default:
	case 2:
		goto b7
	case 3:
		goto b8
	}
	gY = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = gY
	goto b
bM:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = gD
	goto A
b9:
	gw = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	i = Fn9464(m)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	if gw == 1 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 3
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(gA)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	df = i + 16
	gB = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(df))) = uint16(gB)
	gC = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(df)+2)) = uint8(gC)
	goto b
bH:
	c2 = b + 16
	c3 = 8662197
	if c2 == c3 {
		goto cb
	}
	aT = c2
	aU = c3
	c4 = 20
cc:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+uint32(_consts[18]))))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(f1)+uint32(_consts[18]))))
	if c5 == c6 {
		goto cd
	}
	aW = c5 - c6
G:
	if aW == 0 {
		goto b9
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aX = f2
	goto bI
cb:
	aW = 0
	goto G
ce:
	aW = 0
	goto G
cd:
	aV = 1
	c7 = c4 - aV
	if c7 != 0 {
		aT = aT + aV
		aU = aU + aV
		c4 = c7
		goto cc
	}
	goto ce
bJ:
	a1 = 0
	goto B
cf:
	a1 = 0
	goto B
bL:
	a0 = 1
	dd = da - a0
	if dd != 0 {
		aY = aY + a0
		aZ = aZ + a0
		da = dd
		goto bK
	}
	goto cf
bO:
	base.MemoryCopy(m, de, a2, B)
	goto bP
ca:
	gy = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(gy)
	gz = 28239
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(gz)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
E:
	if dv != 16 {
		goto H
	}
	dw = 16
	dx = b + dw
	dy = 8653842
	if dx == dy {
		goto cg
	}
	be = dx
	bf = dy
	dz = dw
ch:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+uint32(_consts[18]))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+uint32(_consts[18]))))
	if dA == dB {
		goto ci
	}
	bh = dA - dB
I:
	if bh != 0 {
		goto H
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	j = Fn9464(m)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	if g2 == 1 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 3
	g6 = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(g6)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	dD = j + 16
	g7 = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(dD))) = uint16(g7)
	g8 = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(dD)+2)) = uint8(g8)
	goto b
b5:
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dv = gZ
	goto E
b8:
	l = Fn9464(m)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	gV = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+22)) = uint8(gV)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	gW = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = gW
	gX = int32(*(*uint16)(unsafe.Add(a, _consts[35])))
	*(*uint16)(unsafe.Add(a, uint32(l)+20)) = uint16(gX)
	goto b
b7:
	E = Fn9464(m)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(E)+20)) = uint8(gT)
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 1735290732
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(E))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto b
b6:
	D = Fn9464(m)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	gR = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+20)) = uint8(gR)
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1701736302
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto b
ck:
	ds = *(*int32)(unsafe.Add(a, _consts[27]))
	if ds == 0 {
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, _consts[31]))
	gL = Fn11261(m)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = gL
	bd = gK
	dt = ds
cl:
	gN = *(*int32)(unsafe.Add(a, uint32(bd)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	Fn9597(m, l1, gO)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	du = dt - 1
	if du != 0 {
		bd = bd + 4
		dt = du
		goto cl
	}
	goto b
b0:
	dg = b + 16
	dh = 8610621
	if dg == dh {
		goto cm
	}
	a4 = dg
	a5 = dh
	di = 12
cn:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+uint32(_consts[18]))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+uint32(_consts[18]))))
	if dj == dk {
		goto co
	}
	a7 = dj - dk
J:
	if a7 == 0 {
		goto ck
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = gG
	goto b1
cm:
	a7 = 0
	goto J
cp:
	a7 = 0
	goto J
co:
	a6 = 1
	dl = di - a6
	if dl != 0 {
		a4 = a4 + a6
		a5 = a5 + a6
		di = dl
		goto cn
	}
	goto cp
b2:
	bc = 0
	goto F
cq:
	bc = 0
	goto F
b4:
	bb = 1
	dr = do - bb
	if dr != 0 {
		a9 = a9 + bb
		ba = ba + bb
		do = dr
		goto b3
	}
	goto cq
H:
	dE = 0
	Fn8929(m, dE, 2, 8814694, dE)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
cg:
	bh = 0
	goto I
cr:
	bh = 0
	goto I
ci:
	bg = 1
	dC = dz - bg
	if dC != 0 {
		be = be + bg
		bf = bf + bg
		dz = dC
		goto ch
	}
	goto cr
cj:
	g4 = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(g4)
	g5 = 28239
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(g5)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto b
}
func Fn7234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, bL, b, bM, aC, bN, bO, al, aD, aE, aF, aG, S, T, O, U int32
	var V, bP, bQ, bR, d, P, aH, n, aI, bS, bT, bU, o, am, bV, g int32
	var bW, bX, c, bY, u, W, bZ, b0, v, b1, Q, b2, aJ, aK, b3, aL int32
	var aM, b4, b5, b6, aN, e, b7, h, b8, aO, aP, b9, ca, cb, cc, cd int32
	var w, aQ, aR, X, ce, cf, x, Y, aS, an, aT, cg, ch, ci, ao, ap int32
	var aU, cj, I, J, aV, aW, ck, cl, aq, ar, aX, Z, aY, cm, cn, aZ int32
	var co, a0, aa, cp, cq, a1, cr, cs, ct, a2, p, a3, cu, ab, cv, a4 int32
	var q, ac, cw, cx, ad, y, as, a5, cy, a6, at, cz, a7, a8, cA, K int32
	var a9, cB, ba, au, cC, bb, bc, cD, av, aw, cE, cF, bd, cG, be, bf int32
	var i, bg, bh, cH, cI, cJ, bi, cK, bj, bk, bl, cL, ae, ax, L, bm int32
	var bn, cM, cN, cO, cP, cQ, af, cR, cS, cT, cU, bo, cV, bp, ag, cW int32
	var cX, bq, ah, br, cY, R, ai, cZ, ay, c0, N, bs, bt, c1, c2, c3 int32
	var c4, c5, c6, z, r, A, B, C, D, c7, bu, f, bv, bw, bx, az int32
	var by, bz, aA, aB, bA, bB, c8, c9, da, db, bC, dc, dd, de, bD, df int32
	var aj int32
	var ak, j, bE, k, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int64
	var ds, dt, bF, s, t, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var dV, E, F, G, H, bG, bH, bI, bJ, dW, dX, dY, dZ, d0, d1, bK int64
	_, _, _, _, _, _, _ = bS, bT, bU, cN, cP, c2, c4
	l = 0
	ak = 0
	bL = m.G0
	b = bL - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	if l2 == 1 {
		goto t
	}
	aD = 5648
	if l3|l4 == 0 {
		goto u
	}
	aE = 8773002
	aF = 5647
	if l3 == 0 {
		goto j
	}
	if l4 != 0 {
		goto j
	}
	S = aE
	T = aF
	O = aD
	U = l
	V = 0
g:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 252
	bQ = Fn9565(m, bP, S, b+32)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == -1 {
		aj = b
		goto e
	}
	d = V
	P = T
	aH = O
	n = U
	aI = O
v:
	bS = 25554304
	j = *(*int64)(unsafe.Add(a, _consts[36]))
	bE = 0
	*(*int64)(unsafe.Add(a, _consts[36])) = bE
	bT = 25554312
	k = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, _consts[37])) = bE
	bU = 25554320
	o = *(*int32)(unsafe.Add(a, _consts[38]))
	am = 0
	*(*int32)(unsafe.Add(a, _consts[38])) = am
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(am)
	dg = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	dh = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dh
	di = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = di
	dj = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dj
	dk = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dk
	dl = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dl
	bV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	g = Fn9493(m, bV, 4, am)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+248))
	c = Fn9493(m, bX, 4, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if l2 != 1 {
		goto k
	}
	if l3 == 0 {
		goto k
	}
	u = b + 200
	W = b + 128
w:
	dm = *(*int64)(unsafe.Add(a, uint32(u)+40))
	*(*int64)(unsafe.Add(a, _consts[40])) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(u)+32))
	*(*int64)(unsafe.Add(a, _consts[41])) = dn
	do = *(*int64)(unsafe.Add(a, uint32(u)+24))
	*(*int64)(unsafe.Add(a, _consts[42])) = do
	dp = *(*int64)(unsafe.Add(a, uint32(u)+16))
	*(*int64)(unsafe.Add(a, _consts[43])) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, _consts[44])) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, _consts[45])) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, _consts[36])) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, _consts[37])) = dt
	bZ = *(*int32)(unsafe.Add(a, uint32(W)+16))
	*(*int32)(unsafe.Add(a, _consts[38])) = bZ
l:
	bF = 32
	s = int64(uint64(k) >> (uint(bF) % 64))
	t = int64(uint64(j) >> (uint(bF) % 64))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if b0 != 0 {
		goto x
	}
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	aa = *(*int32)(unsafe.Add(a, uint32(a0)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+9)))
	if cp == 0 {
		goto m
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if cq&192 != 0 {
		goto m
	}
	a1 = 1
	cr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cr == a1 {
		a2 = aa
		p = a1
		goto z
	}
m:
	cs = Fn11286(m, aa)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	a2 = cs
	p = 0
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if cu == 0 {
		z = l1
		r = b
		A = c
		B = p
		C = g
		E = j
		F = k
		D = o
		G = s
		H = t
		goto c
	}
	ab = 1
	cv = base.B2i32(uint32(ab) < uint32(l2))
	a4 = 0
	q = a3
	ac = a4
A:
	if cv&base.B2i32(l4 != a4) != 0 {
		goto B
	}
C:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if 2 <= uint32(cx) {
		goto D
	}
	if ac == 0 {
		goto n
	}
	ae = ac
	ax = 1
o:
	L = q + 32
E:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(L-12)))
	if bn == 0 {
		goto F
	}
	cP = Fn11316(m, bm, bn)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
G:
	af = L - 8
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cR == 0 {
		z = l1
		r = b
		A = c
		B = p
		C = g
		E = j
		F = k
		D = o
		G = s
		H = t
		goto c
	}
	if l2 == 1 {
		goto H
	}
	if uint32(ab) < uint32(l2) {
		R = af
		ai = ae
		goto f
	}
I:
	L = L + 24
	goto E
e:
	m.G0 = aj + 256
	return
t:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 200
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 248
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 252
	if l3 != 0 {
		goto J
	}
	aC = 9227550
K:
	bN = Fn9565(m, bM, aC, b+16)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == -1 {
		aj = b
		goto e
	}
	if l3 != 0 {
		goto L
	}
	al = 5639
M:
	d = l
	P = al
	aH = al
	n = l
	aI = 5630
	goto v
J:
	aC = 8773002
	goto K
a:
	return
L:
	al = 5647
	goto M
u:
	S = 9227550
	T = 5639
	O = aD
	U = l
	V = 0
	goto g
j:
	aG = 5649
	if l3 != 0 {
		goto N
	}
	if l4 != 0 {
		S = aE
		T = 5639
		O = aG
		U = b + 128
		V = b + 200
		goto g
	}
N:
	S = 8771643
	T = aF
	O = aG
	U = b + 104
	V = b + 152
	goto g
k:
	if uint32(l2) < 2 {
		goto l
	}
	if l4 == 0 {
		goto l
	}
	u = d
	W = n
	goto w
p:
	if bw != 0 {
		goto O
	}
P:
	dW = *(*int64)(unsafe.Add(a, uint32(f)+96))
	*(*int64)(unsafe.Add(a, _consts[40])) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(f)+88))
	*(*int64)(unsafe.Add(a, _consts[41])) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(f)+80))
	*(*int64)(unsafe.Add(a, _consts[42])) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(f)+72))
	*(*int64)(unsafe.Add(a, _consts[43])) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(f)+64))
	*(*int64)(unsafe.Add(a, _consts[44])) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, _consts[45])) = d1
	*(*int32)(unsafe.Add(a, _consts[38])) = by
	bK = 32
	*(*int64)(unsafe.Add(a, _consts[36])) = base.I64_extend_i32_u(base.I32_wrap_i64(bG)) | base.I64_extend_i32_u(base.I32_wrap_i64(bJ))<<(uint(bK)%64)
	*(*int64)(unsafe.Add(a, _consts[37])) = base.I64_extend_i32_u(base.I32_wrap_i64(bH)) | base.I64_extend_i32_u(base.I32_wrap_i64(bI))<<(uint(bK)%64)
	Fn9443(m, bv)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Fn9443(m, az)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if bx == 0 {
		aj = f
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bu)))
	df = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = df + 1
	aj = f
	goto e
x:
	v = l
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Q = b1 + v<<4
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if b2 != 7 {
		goto R
	}
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aO = 24
	aP = b8*aO + aO
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if b9&128 != 0 {
		goto S
	}
	cc = Fn9490(m, aP)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	w = cc
T:
	aQ = v << 2
	*(*int32)(unsafe.Add(a, uint32(c+aQ))) = w
	aR = aQ + g
	*(*int32)(unsafe.Add(a, uint32(aR))) = w
	X = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ce&4 != 0 {
		goto U
	}
	if X == 0 {
		Z = w
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	I = w
	J = cj
	aV = X
	aW = 0
V:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(J+8))))
	if ck != 0 {
		goto W
	}
	aq = I
	ar = aV
X:
	aX = aW + 1
	if uint32(aX) < uint32(ar) {
		I = aq
		J = J + 24
		aV = ar
		aW = aX
		goto V
	}
	Z = aq
h:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if 2 <= uint32(aY) {
		goto Y
	}
Z:
	aZ = v + 1
	co = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uint32(aZ) < uint32(co) {
		v = aZ
		goto Q
	}
	goto y
R:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if aJ == 10 {
		goto aa
	}
	aL = Q
	aM = aJ
ab:
	switch aM&255 - 2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	case 8, 9, 13, 15:
		goto ak
	case 10:
		goto al
	case 11:
		goto am
	case 12:
		goto an
	case 14:
		goto ao
	case 16:
		goto ap
	case 17:
		goto aq
	default:
		aN = 8710982
	}
ar:
	e = aN
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn9537(m, v+1, 8678550, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = v
	bu = l1
	f = b
	bv = c
	bw = v
	bx = 0
	az = g
	bG = j
	bH = k
	by = o
	bI = s
	bJ = t
	goto p
ap:
	aN = 8705109
	goto ar
ad:
	e = 8780740
	goto b
ac:
	e = 8800673
	goto b
ak:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	e = 8493992
	goto b
ao:
	e = 8896023
	goto b
an:
	e = 8891287
	goto b
ah:
	e = 8414685
	goto b
am:
	e = 8839066
	goto b
al:
	e = 8839331
	goto b
aj:
	e = 8869551
	goto b
ag:
	e = 8758555
	goto b
af:
	e = 8494133
	goto b
ae:
	e = 8459864
	goto b
ai:
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	e = b6 + 16
	goto b
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+16)))
	aL = aK + 8
	aM = b3
	goto ab
S:
	ca = Fn9441(m, aP)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	w = ca
	goto T
U:
	if X == 0 {
		Z = w
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = w
	Y = cf
	aS = X
	an = 0
as:
	aT = Y + 8
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if cg != 0 {
		goto at
	}
	ao = x
	ap = aS
au:
	aU = an + 1
	if uint32(aU) < uint32(ap) {
		x = ao
		Y = Y + 16
		aS = ap
		an = aU
		goto as
	}
	Z = ao
	goto h
at:
	du = *(*int64)(unsafe.Add(a, uint32(Y)))
	ch = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ch
	*(*int64)(unsafe.Add(a, uint32(x))) = du
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = an
	ci = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ao = x + 24
	ap = ci
	goto au
W:
	dv = *(*int64)(unsafe.Add(a, uint32(J)+16))
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(I))) = dx
	cl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aq = I + 24
	ar = cl
	goto X
Y:
	cm = *(*int32)(unsafe.Add(a, uint32(aR)))
	Fn11753(m, cm, aY, 24, aH, 5650)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto Z
c:
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+248))
	bu = z
	f = r
	bv = A
	bw = c7
	bx = B
	az = C
	bG = E
	bH = F
	by = D
	bI = G
	bJ = H
	goto p
av:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 24
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if c0 == 0 {
		z = l1
		r = b
		A = c
		B = p
		C = g
		E = j
		F = k
		D = o
		G = s
		H = t
		goto c
	}
	N = ay + 48
aw:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(N-28)))
	if bt == 0 {
		goto ax
	}
	c4 = Fn11316(m, bs, bt)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(N-16))))
	if c6 != 0 {
		N = N + 24
		goto aw
	}
	z = l1
	r = b
	A = c
	B = p
	C = g
	E = j
	F = k
	D = o
	G = s
	H = t
	goto c
B:
	dy = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, _consts[40])) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, _consts[41])) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, _consts[42])) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, _consts[43])) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[44])) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[45])) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, _consts[36])) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, _consts[37])) = dF
	cw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, _consts[38])) = cw
	goto C
i:
	goto av
f:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if cZ != 0 {
		q = R
		ac = ai
		goto A
	}
	z = l1
	r = b
	A = c
	B = p
	C = g
	E = j
	F = k
	D = o
	G = s
	H = t
	goto c
n:
	bo = q + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+32)))
	if cV == 0 {
		z = l1
		r = b
		A = c
		B = p
		C = g
		E = j
		F = k
		D = o
		G = s
		H = t
		goto c
	}
	bp = q
	ag = bo
az:
	if l2 == 1 {
		goto aA
	}
	if uint32(ab) < uint32(l2) {
		goto aB
	}
	ah = ag
aC:
	br = ah + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+32)))
	if cY != 0 {
		bp = ah
		ag = br
		goto az
	}
	z = l1
	r = b
	A = c
	B = p
	C = g
	E = j
	F = k
	D = o
	G = s
	H = t
	goto c
D:
	ad = ac
	y = 1
aD:
	if l2&ab != 0 {
		goto aE
	}
	if uint32(l2) < 2 {
		i = ad
		goto d
	}
	K = c + y<<2
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+8)))
	if cB == 0 {
		av = ad
		goto q
	}
	ba = a9
aF:
	au = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, q, ba)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if au <= 0 {
		av = au
		goto q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	bc = bb + 24
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+32)))
	if cD != 0 {
		ba = bc
		goto aF
	}
	i = au
d:
	bg = c + y<<2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	if cH != 0 {
		goto aG
	}
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk + 24
	bl = y + 1
	cL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uint32(bl) < uint32(cL) {
		ad = 0
		y = bl
		goto aD
	}
	goto n
s:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+8)))
	if cK == 0 {
		goto i
	}
	bj = K
	bk = bi
	goto r
aG:
	if i == 0 {
		bj = bg
		bk = bh
		goto r
	}
	ae = i
	ax = y
	goto o
aH:
	dO = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, _consts[40])) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, _consts[41])) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, _consts[42])) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, _consts[43])) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[44])) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[45])) = dT
	cI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, _consts[38])) = cI
	dU = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, _consts[37])) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, _consts[36])) = dV
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if cJ == 0 {
		goto i
	}
	ae = 1
	ax = y
	goto o
aE:
	as = c + y<<2
	a5 = *(*int32)(unsafe.Add(a, uint32(as)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+8)))
	if cy == 0 {
		i = ad
		goto d
	}
	a6 = a5
aI:
	at = m.T0[P].(func(*base.Module, int32, int32) int32)(m, q, a6)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if at <= 0 {
		i = at
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(as)))
	a8 = a7 + 24
	*(*int32)(unsafe.Add(a, uint32(as))) = a8
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+32)))
	if cA != 0 {
		a6 = a8
		goto aI
	}
	i = at
	goto d
q:
	if av != 0 {
		i = av
		goto d
	}
	if l2 != 6 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+8)))
	if cE == 0 {
		goto s
	}
	if l3 != 0 {
		goto aJ
	}
aK:
	bd = m.T0[P].(func(*base.Module, int32, int32) int32)(m, q, aw)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	be = 0
	bf = base.B2i32(bd != be)
	if l4 == be {
		i = bf
		goto d
	}
	if bd != 0 {
		goto aH
	}
	i = bf
	goto d
aJ:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, _consts[40])) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, _consts[41])) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, _consts[42])) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, _consts[43])) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, _consts[44])) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, _consts[45])) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, _consts[36])) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, _consts[37])) = dN
	cF = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, _consts[38])) = cF
	goto aK
F:
	cM = *(*int32)(unsafe.Add(a, uint32(L-16)))
	cN = Fn11319(m, bm, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto G
H:
	cS = *(*int32)(unsafe.Add(a, uint32(c+ax<<2)))
	cT = m.T0[P].(func(*base.Module, int32, int32) int32)(m, af, cS)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if 0 <= cT {
		R = af
		ai = ae
		goto f
	}
	goto I
aB:
	R = ag
	ai = 0
	goto f
aA:
	cW = m.T0[P].(func(*base.Module, int32, int32) int32)(m, bp, ag)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if cW == 0 {
		ah = bq
		goto aC
	}
	R = bq
	ai = 0
	goto f
ax:
	c1 = *(*int32)(unsafe.Add(a, uint32(N-32)))
	c2 = Fn11319(m, bs, c1)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto ay
O:
	bz = 0
	aA = bz
	aB = az
	bA = bz
aL:
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+252))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+aA)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+4)))
	if da&128 != 0 {
		goto aM
	}
	Fn9443(m, bB)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
aN:
	bC = bA + 1
	dc = *(*int32)(unsafe.Add(a, uint32(f)+248))
	if uint32(bC) < uint32(dc) {
		aA = aA + 16
		aB = aB + 4
		bA = bC
		goto aL
	}
	goto P
aM:
	Fn28045(m, bB)
	a = m.M
	goto aN
}
func Fn7393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, hi, b, aJ, de, a3, y, T, U, df, aK, dg, hj, dh, di, hk int32
	var hl, am, a4, dj, an, aL, dk, a5, a6, a7, dl, hm, a8, dm, dn, do int32
	var a9, ba, dp, g, h, dq, hn, dr, ho, ds, hp, dt, hq, du, hr, dv int32
	var hs, dw, ht, dx, hu, bb, dy, dz, dA, bc, bd, dB, dC, dD, dE, H int32
	var dF, dG, be, e, f, hv, hw, dH, bf, dI, dJ, dK, hx, hy, dL, x int32
	var bg, ao, hz, hA, hB, hC, hD, hE, hF, dM, hG, hH, hI, hJ, hK, hL int32
	var hM, hN, dN, hO, hP, hQ, hR, bh, bi, bj, bk, bl, hS, V, bm, dO int32
	var bn, z, W, X, dP, aM, dQ, hT, dR, dS, hU, hV, ap, bo, dT, aq int32
	var aN, dU, bp, bq, br, dV, hW, bs, dW, dX, dY, bt, bu, dZ, i, j int32
	var d0, hX, d1, hY, d2, hZ, d3, h0, d4, h1, d5, h2, d6, h3, d7, h4 int32
	var bv, d8, d9, ea, bw, bx, eb, ec, ed, ee, I, ef, eg, by, h5, h6 int32
	var bz, eh, bA, h7, bB, ei, ej, h8, h9, J, ia, ib, ic, ar, bC, ek int32
	var el, K, em, id, bD, en, ie, ig, ih, ii, bE, eo, bF, A, Y, Z int32
	var ep, aO, eq, ij, er, es, ik, il, as, bG, et, at, aP, eu, bH, bI int32
	var bJ, ev, im, bK, ew, ex, ey, bL, bM, ez, k, l, eA, in, eB, io int32
	var eC, ip, eD, iq, eE, ir, eF, is, eG, it, eH, iu, bN, eI, eJ, eK int32
	var bO, bP, eL, eM, eN, eO, L, eP, eQ, bQ, iv, au, bR, eR, bS, B int32
	var aa, ab, eS, aQ, eT, iw, eU, eV, ix, iy, av, bT, eW, aw, aR, eX int32
	var bU, bV, bW, eY, iz, bX, eZ, e0, e1, bY, bZ, e2, n, o, e3, iA int32
	var e4, iB, e5, iC, e6, iD, e7, iE, e8, iF, e9, iG, fa, iH, b0, fb int32
	var fc, fd, b1, b2, fe, ff, fg, fh, N, fi, fj, b3, iI, ac, fk, b4 int32
	var fl, iJ, b5, fm, iK, b6, b7, iL, b8, fn, iM, fo, b9, fp, iN, ca int32
	var cb, p, cc, cd, fq, iO, iP, fr, iQ, aS, fs, iR, iS, iT, ce, ft int32
	var iU, C, ax, ay, cf, iV, cg, iW, iX, iY, iZ, ch, ad, i0, i1, fu int32
	var O, P, fv, i2, aT, fw, i3, i4, fx, i5, fy, ci, cj, ck, cl, cm int32
	var cn, co, fz, fA, aU, cp, cq, q, cr, i6, i7, fB, i8, fC, aV, i9 int32
	var ja, jb, cs, fD, jc, az, aA, aB, fE, D, fF, fG, aC, jd, ct, fH int32
	var je, cu, fI, cv, E, ae, af, fJ, aW, fK, jf, fL, fM, jg, jh, aD int32
	var cw, fN, aE, aX, fO, cx, cy, cz, fP, ji, cA, fQ, fR, fS, cB, cC int32
	var fT, r, s, fU, jj, fV, jk, fW, jl, fX, jm, fY, jn, fZ, jo, f0 int32
	var jp, f1, jq, cD, f2, f3, f4, cE, cF, f5, f6, f7, f8, Q, f9, ga int32
	var cG, jr, ag, js, jt, ju, jv, gb, jw, jx, jy, gc, jz, jA, jB, cH int32
	var gd, cI, F, ah, ai, ge, aY, gf, jC, gg, gh, jD, jE, aF, cJ, gi int32
	var aG, aZ, gj, cK, cL, cM, gk, jF, cN, gl, gm, gn, cO, cP, gp, t int32
	var u, gq, jG, gr, jH, gs, jI, gt, jJ, gu, jK, gv, jL, gw, jM, gx int32
	var jN, cQ, gy, gz, gA, cR, cS, gB, gC, gD, gE, R, gF, gG, cT, jO int32
	var gH, jP, jQ, jR, jS, gI, jT, jU, jV, cU, gJ, cV, jW, cW, gK, cX int32
	var jX, cY, gL, aj, jY, cZ, gM, c0, G, ak, al, gN, a0, gO, jZ, gP int32
	var gQ, j0, j1, aH, c1, gR, aI, a1, gS, c2, c3, c4, gT, j2, c5, gU int32
	var gV, gW, c6, c7, gX, v, w, gY, j3, gZ, j4, g0, j5, g1, j6, g2 int32
	var j7, g3, j8, g4, j9, g5, ka, c8, g6, g7, g8, c9, da, g9, ha, hb int32
	var hc, S, hd, he, db, kb, kc, kd, hf, ke, kf, dc, a2, dd, kg, hg int32
	var hh, kh, c int32
	_, _ = hL, i3
	d = 0
	hi = m.G0
	b = hi - 1104
	m.G0 = b
	aJ = b + 80
	base.MemoryFill(m, aJ, d, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = d
	de = -1
	if l1 == l0 {
		H = de
		goto c
	}
	a3 = l1 - l2
	if a3 <= 0 {
		H = de
		goto c
	}
	y = l0
	T = aJ
	U = -1
	df = d
B:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if 64 <= uint32(aK) {
		goto C
	}
	if aK == 0 {
		goto D
	}
	if T != aJ {
		goto E
	}
	am = aJ
	a4 = aK
F:
	dj = -1
	an = a4 & 255
	aL = y + 1
	if l1-aL <= an {
		H = dj
		goto c
	}
	if b+334-am <= an {
		H = dj
		goto c
	}
	dk = a4 & 255
	if dk == 0 {
		bc = aL
		bd = am
		goto n
	}
	a5 = an & 7
	if a5 != 0 {
		goto G
	}
	a9 = aL
	ba = am
	dp = an
H:
	if uint32(dk) < 8 {
		bc = a9
		bd = ba
		goto n
	}
	g = a9
	h = ba
	dq = dp
I:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(hn)
	dr = 1
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(g+dr))))
	*(*uint8)(unsafe.Add(a, uint32(h+dr))) = uint8(ho)
	ds = 2
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(g+ds))))
	*(*uint8)(unsafe.Add(a, uint32(h+ds))) = uint8(hp)
	dt = 3
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(g+dt))))
	*(*uint8)(unsafe.Add(a, uint32(h+dt))) = uint8(hq)
	du = 4
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(g+du))))
	*(*uint8)(unsafe.Add(a, uint32(h+du))) = uint8(hr)
	dv = 5
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(g+dv))))
	*(*uint8)(unsafe.Add(a, uint32(h+dv))) = uint8(hs)
	dw = 6
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(g+dw))))
	*(*uint8)(unsafe.Add(a, uint32(h+dw))) = uint8(ht)
	dx = 7
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(g+dx))))
	*(*uint8)(unsafe.Add(a, uint32(h+dx))) = uint8(hu)
	bb = 8
	dy = h + bb
	dz = g + bb
	dA = dq - bb
	if dA != 0 {
		g = dz
		h = dy
		dq = dA
		goto I
	}
	bc = dz
	bd = dy
n:
	dB = bc
	dC = bd
	dD = U
J:
	dE = df + 2
	if dE < a3 {
		y = dB
		T = dC
		U = dD
		df = dE
		goto B
	}
	H = -1
c:
	be = H
K:
	if be < 0 {
		c = d
		goto b
	}
	e = l0 + be
	f = e + 10
	if uint32(l1) < uint32(f) {
		c = d
		goto b
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	dH = hv | hw<<8
	bf = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dI = 8
	dJ = 8
	dK = e + dJ
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+1)))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	dL = hx | hy<<(uint(dJ)%32)
	x = dL & 65535
	if x == 0 {
		c = d
		goto b
	}
	bg = f + x
	if uint32(l1) < uint32(bg) {
		c = d
		goto b
	}
	if l4 == 0 {
		goto j
	}
	ao = dH & 65535
	if base.B2i32(l3 != 255)&base.B2i32(ao != l3) != 0 {
		goto j
	}
	hz = Fn11261(m)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l6))) = hz
	Fn9582(m, l6, 8439155, 4, b+80)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	Fn9582(m, l6, 8514011, 5, 9074952)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	Fn9577(m, l6, 8703078, 3, int32(uint32((bf^base.I32_rotr(bf, int32(16)))&-16711936)>>(uint(dI)%32))^base.I32_rotr(bf, dI))
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	if l5 != 0 {
		goto L
	}
	dM = dH & 65535
	switch dM - 1 {
	case 0:
		goto M
	case 1:
		bi = f
		goto o
	case 2, 3, 6, 7, 8, 9, 10, 13, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 29, 30, 31, 33, 35, 36:
		goto N
	case 4:
		bh = f
		goto p
	case 5:
		goto O
	case 11:
		bj = f
		goto q
	case 12:
		goto P
	case 14:
		goto Q
	case 15:
		goto R
	case 27:
		goto S
	case 32:
		goto T
	case 34:
		goto U
	case 37:
		goto V
	default:
	}
	if dM == 257 {
		goto W
	}
N:
	Fn11805(m, l6)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+8)) = 0
j:
	c = bg
b:
	m.G0 = b + 1104
	return c
D:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(dF)
	if U < dF {
		goto X
	}
	dG = U
Y:
	be = dG
	goto K
C:
	dg = -1
	if y+1 == l1 {
		H = dg
		goto c
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	dh = hj | aK&63<<8
	if a3 <= dh {
		H = dg
		goto c
	}
	if U < 0 {
		goto Z
	}
	di = U
aa:
	dB = l2 + dh
	dC = T
	dD = di
	goto J
Z:
	di = y - l0 + 2
	goto aa
E:
	hk = 46
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(hk)
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	am = T + 1
	a4 = hl
	goto F
G:
	a6 = aL
	a7 = am
	dl = a5
ab:
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(hm)
	a8 = 1
	dm = a7 + a8
	dn = a6 + a8
	do = dl - a8
	if do != 0 {
		a6 = dn
		a7 = dm
		dl = do
		goto ab
	}
	a9 = dn
	ba = dm
	dp = an - a5
	goto H
X:
	dG = y - l0 + 1
	goto Y
W:
	Fn9582(m, l6, 8815075, 4, 9137591)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	hf = e + 11
	if uint32(l1) < uint32(hf) {
		c = d
		goto b
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	Fn9577(m, l6, 8537559, 5, ke)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	dc = e + 12
	if uint32(l1) < uint32(dc) {
		c = d
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(hf))))
	dd = dc + a2
	if uint32(l1) < uint32(dd) {
		c = d
		goto b
	}
	Fn9583(m, l6, 8767714, 3, dc, a2)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if uint32(x) < uint32(a2+2) {
		c = d
		goto b
	}
	hg = x - a2 - 2
	hh = dd + hg
	if uint32(l1) < uint32(hh) {
		c = d
		goto b
	}
	Fn9583(m, l6, 8784536, 5, dd, hg)
	a = m.M
	kh = m.ExcPending
	if kh == 0 {
		c = hh
		goto b
	}
a:
	return 0
L:
	Fn9577(m, l6, 8815075, 4, ao)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	Fn9583(m, l6, 8999763, 4, f, x)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto j
U:
	gH = e + 14
	if uint32(l1) < uint32(gH) {
		c = d
		goto b
	}
	Fn9582(m, l6, 8815075, 4, 9054044)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Fn9577(m, l6, 8610918, 5, jQ|jR<<8)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	gI = e + 12
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+1)))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	Fn9577(m, l6, 8771684, 4, jT|jU<<8)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	cU = e + 15
	if uint32(l1) < uint32(cU) {
		c = d
		goto b
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	cV = cU + gJ
	if uint32(l1) < uint32(cV) {
		c = d
		goto b
	}
	Fn9583(m, l6, 8537559, 5, cU, gJ)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	cW = cV + 1
	if uint32(l1) < uint32(cW) {
		c = d
		goto b
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	cX = cW + gK
	if uint32(l1) < uint32(cX) {
		c = d
		goto b
	}
	Fn9583(m, l6, 8552572, 8, cW, gK)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	cY = cX + 1
	if uint32(l1) < uint32(cY) {
		c = d
		goto b
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	aj = cY + gL
	if uint32(l1) < uint32(aj) {
		c = d
		goto b
	}
	Fn9583(m, l6, 8418343, 5, cY, gL)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	cZ = b + 80
	gM = -1
	if l1 == aj {
		S = gM
		goto d
	}
	c0 = l1 - l2
	if c0 <= 0 {
		S = gM
		goto d
	}
	G = aj
	ak = cZ
	al = -1
	gN = 0
ac:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if 64 <= uint32(a0) {
		goto ad
	}
	if a0 == 0 {
		goto ae
	}
	if ak != cZ {
		goto af
	}
	aH = cZ
	c1 = a0
ag:
	gR = -1
	aI = c1 & 255
	a1 = G + 1
	if l1-a1 <= aI {
		S = gR
		goto d
	}
	if b+334-aH <= aI {
		S = gR
		goto d
	}
	gS = c1 & 255
	if gS == 0 {
		c9 = a1
		da = aH
		goto r
	}
	c2 = aI & 7
	if c2 != 0 {
		goto ah
	}
	c6 = a1
	c7 = aH
	gX = aI
ai:
	if uint32(gS) < 8 {
		c9 = c6
		da = c7
		goto r
	}
	v = c6
	w = c7
	gY = gX
aj:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(j3)
	gZ = 1
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(v+gZ))))
	*(*uint8)(unsafe.Add(a, uint32(w+gZ))) = uint8(j4)
	g0 = 2
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(v+g0))))
	*(*uint8)(unsafe.Add(a, uint32(w+g0))) = uint8(j5)
	g1 = 3
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(v+g1))))
	*(*uint8)(unsafe.Add(a, uint32(w+g1))) = uint8(j6)
	g2 = 4
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(v+g2))))
	*(*uint8)(unsafe.Add(a, uint32(w+g2))) = uint8(j7)
	g3 = 5
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(v+g3))))
	*(*uint8)(unsafe.Add(a, uint32(w+g3))) = uint8(j8)
	g4 = 6
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(v+g4))))
	*(*uint8)(unsafe.Add(a, uint32(w+g4))) = uint8(j9)
	g5 = 7
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(v+g5))))
	*(*uint8)(unsafe.Add(a, uint32(w+g5))) = uint8(ka)
	c8 = 8
	g6 = w + c8
	g7 = v + c8
	g8 = gY - c8
	if g8 != 0 {
		v = g7
		w = g6
		gY = g8
		goto aj
	}
	c9 = g7
	da = g6
r:
	g9 = c9
	ha = da
	hb = al
ak:
	hc = gN + 2
	if hc < c0 {
		G = g9
		ak = ha
		al = hb
		gN = hc
		goto ac
	}
	S = -1
d:
	db = S
al:
	if db < 0 {
		c = d
		goto b
	}
	Fn9582(m, l6, 8469378, 11, b+80)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	c = db + aj
	goto b
T:
	ag = e + 16
	if uint32(l1) < uint32(ag) {
		c = d
		goto b
	}
	Fn9582(m, l6, 8815075, 4, 9018060)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Fn9577(m, l6, 8727662, 3, jt|ju<<8)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	gb = e + 12
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+1)))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	Fn9577(m, l6, 8478745, 6, jw|jx<<8)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	gc = e + 14
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+1)))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	Fn9577(m, l6, 8448339, 4, jz|jA<<8)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	cH = b + 80
	gd = -1
	if l1 == ag {
		R = gd
		goto e
	}
	cI = l1 - l2
	if cI <= 0 {
		R = gd
		goto e
	}
	F = ag
	ah = cH
	ai = -1
	ge = 0
am:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if 64 <= uint32(aY) {
		goto an
	}
	if aY == 0 {
		goto ao
	}
	if ah != cH {
		goto ap
	}
	aF = cH
	cJ = aY
aq:
	gi = -1
	aG = cJ & 255
	aZ = F + 1
	if l1-aZ <= aG {
		R = gi
		goto e
	}
	if b+334-aF <= aG {
		R = gi
		goto e
	}
	gj = cJ & 255
	if gj == 0 {
		cR = aZ
		cS = aF
		goto s
	}
	cK = aG & 7
	if cK != 0 {
		goto ar
	}
	cO = aZ
	cP = aF
	gp = aG
as:
	if uint32(gj) < 8 {
		cR = cO
		cS = cP
		goto s
	}
	t = cO
	u = cP
	gq = gp
at:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(jG)
	gr = 1
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(t+gr))))
	*(*uint8)(unsafe.Add(a, uint32(u+gr))) = uint8(jH)
	gs = 2
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(t+gs))))
	*(*uint8)(unsafe.Add(a, uint32(u+gs))) = uint8(jI)
	gt = 3
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(t+gt))))
	*(*uint8)(unsafe.Add(a, uint32(u+gt))) = uint8(jJ)
	gu = 4
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(t+gu))))
	*(*uint8)(unsafe.Add(a, uint32(u+gu))) = uint8(jK)
	gv = 5
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(t+gv))))
	*(*uint8)(unsafe.Add(a, uint32(u+gv))) = uint8(jL)
	gw = 6
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(t+gw))))
	*(*uint8)(unsafe.Add(a, uint32(u+gw))) = uint8(jM)
	gx = 7
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(t+gx))))
	*(*uint8)(unsafe.Add(a, uint32(u+gx))) = uint8(jN)
	cQ = 8
	gy = u + cQ
	gz = t + cQ
	gA = gq - cQ
	if gA != 0 {
		t = gz
		u = gy
		gq = gA
		goto at
	}
	cR = gz
	cS = gy
s:
	gB = cR
	gC = cS
	gD = ai
au:
	gE = ge + 2
	if gE < cI {
		F = gB
		ah = gC
		ai = gD
		ge = gE
		goto am
	}
	R = -1
e:
	cT = R
av:
	if cT < 0 {
		c = d
		goto b
	}
	Fn9582(m, l6, 8485724, 6, b+80)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	c = cT + ag
	goto b
V:
	Fn9582(m, l6, 8815075, 4, 9168136)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	ch = e + 11
	if uint32(l1) < uint32(ch) {
		c = d
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Fn9577(m, l6, 8686643, 7, ad)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	if uint32(ad) < 16 {
		goto aw
	}
	i1 = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(i1)
	fu = 1
	O = b + 80 | fu
	P = fu
ax:
	if uint32(ad&15) < 9 {
		goto ay
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if fv != 0 {
		goto az
	}
	fx = 1
	if 15 < uint32(ad) {
		goto aA
	}
	i5 = 58
	*(*uint8)(unsafe.Add(a, uint32(b+80|P))) = uint8(i5)
	fy = 1
	ci = fx
	cj = fy
	ck = O + fy
t:
	cl = e + 12
	cm = ci
	cn = cj
	co = ck
aB:
	if uint32(ad) <= 119 {
		goto aC
	}
	D = cl
	fF = cm
	fG = cn
	aC = co
aD:
	if fG == 0 {
		ct = aC
		goto u
	}
	if fF == 0 {
		ct = aC
		goto u
	}
	jd = 58
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(jd)
	ct = aC + 1
u:
	fH = 0
	*(*uint8)(unsafe.Add(a, uint32(ct))) = uint8(fH)
	Fn9582(m, l6, 9167778, 4, b+80)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	if uint32(bg) <= uint32(D) {
		goto aE
	}
	cu = b + 80
	fI = -1
	if l1 == D {
		Q = fI
		goto f
	}
	cv = l1 - l2
	if cv <= 0 {
		Q = fI
		goto f
	}
	E = D
	ae = cu
	af = -1
	fJ = 0
aF:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if 64 <= uint32(aW) {
		goto aG
	}
	if aW == 0 {
		goto aH
	}
	if ae != cu {
		goto aI
	}
	aD = cu
	cw = aW
aJ:
	fN = -1
	aE = cw & 255
	aX = E + 1
	if l1-aX <= aE {
		Q = fN
		goto f
	}
	if b+334-aD <= aE {
		Q = fN
		goto f
	}
	fO = cw & 255
	if fO == 0 {
		cE = aX
		cF = aD
		goto v
	}
	cx = aE & 7
	if cx != 0 {
		goto aK
	}
	cB = aX
	cC = aD
	fT = aE
aL:
	if uint32(fO) < 8 {
		cE = cB
		cF = cC
		goto v
	}
	r = cB
	s = cC
	fU = fT
aM:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(jj)
	fV = 1
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(r+fV))))
	*(*uint8)(unsafe.Add(a, uint32(s+fV))) = uint8(jk)
	fW = 2
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(r+fW))))
	*(*uint8)(unsafe.Add(a, uint32(s+fW))) = uint8(jl)
	fX = 3
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(r+fX))))
	*(*uint8)(unsafe.Add(a, uint32(s+fX))) = uint8(jm)
	fY = 4
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(r+fY))))
	*(*uint8)(unsafe.Add(a, uint32(s+fY))) = uint8(jn)
	fZ = 5
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(r+fZ))))
	*(*uint8)(unsafe.Add(a, uint32(s+fZ))) = uint8(jo)
	f0 = 6
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(r+f0))))
	*(*uint8)(unsafe.Add(a, uint32(s+f0))) = uint8(jp)
	f1 = 7
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(r+f1))))
	*(*uint8)(unsafe.Add(a, uint32(s+f1))) = uint8(jq)
	cD = 8
	f2 = s + cD
	f3 = r + cD
	f4 = fU - cD
	if f4 != 0 {
		r = f3
		s = f2
		fU = f4
		goto aM
	}
	cE = f3
	cF = f2
v:
	f5 = cE
	f6 = cF
	f7 = af
aN:
	f8 = fJ + 2
	if f8 < cv {
		E = f5
		ae = f6
		af = f7
		fJ = f8
		goto aF
	}
	Q = -1
f:
	cG = Q
aO:
	if cG < 0 {
		c = fH
		goto b
	}
	Fn9582(m, l6, 8676688, 5, b+80)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	c = cG + D
	goto b
S:
	if uint32(l1) < uint32(e+26) {
		c = d
		goto b
	}
	ca = 0
	cb = ca
	p = b + 80
	cc = ca
	cd = ca
aP:
	fq = cb + f
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(fq)+1)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	fr = (iO | iP<<8) & 65535
	if fr != 0 {
		goto aQ
	}
	if cd == 0 {
		goto aR
	}
	ft = 1
	if cc != 0 {
		goto aS
	}
	iU = 12346
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(iU)
	C = p + 2
	ax = 0
	ay = ft
k:
	cf = cb + 2
	if cf != 16 {
		cb = cf
		p = C
		cc = ax
		cd = ay
		goto aP
	}
	if ay == 0 {
		cg = C
		goto w
	}
	if ax == 0 {
		cg = C
		goto w
	}
	iV = 58
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(iV)
	cg = C + 1
w:
	iW = 0
	*(*uint8)(unsafe.Add(a, uint32(cg))) = uint8(iW)
	Fn9582(m, l6, 8815075, 4, 9137606)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	Fn9582(m, l6, 9167778, 4, b+80)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	c = cf + f
	goto b
O:
	Fn9582(m, l6, 8815075, 4, 9134542)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	bE = b + 80
	eo = -1
	if l1 == f {
		L = eo
		goto g
	}
	bF = l1 - l2
	if bF <= 0 {
		L = eo
		goto g
	}
	A = f
	Y = bE
	Z = -1
	ep = 0
aT:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if 64 <= uint32(aO) {
		goto aU
	}
	if aO == 0 {
		goto aV
	}
	if Y != bE {
		goto aW
	}
	as = bE
	bG = aO
aX:
	et = -1
	at = bG & 255
	aP = A + 1
	if l1-aP <= at {
		L = et
		goto g
	}
	if b+334-as <= at {
		L = et
		goto g
	}
	eu = bG & 255
	if eu == 0 {
		bO = aP
		bP = as
		goto x
	}
	bH = at & 7
	if bH != 0 {
		goto aY
	}
	bL = aP
	bM = as
	ez = at
aZ:
	if uint32(eu) < 8 {
		bO = bL
		bP = bM
		goto x
	}
	k = bL
	l = bM
	eA = ez
a0:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(in)
	eB = 1
	io = int32(*(*uint8)(unsafe.Add(a, uint32(k+eB))))
	*(*uint8)(unsafe.Add(a, uint32(l+eB))) = uint8(io)
	eC = 2
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(k+eC))))
	*(*uint8)(unsafe.Add(a, uint32(l+eC))) = uint8(ip)
	eD = 3
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(k+eD))))
	*(*uint8)(unsafe.Add(a, uint32(l+eD))) = uint8(iq)
	eE = 4
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(k+eE))))
	*(*uint8)(unsafe.Add(a, uint32(l+eE))) = uint8(ir)
	eF = 5
	is = int32(*(*uint8)(unsafe.Add(a, uint32(k+eF))))
	*(*uint8)(unsafe.Add(a, uint32(l+eF))) = uint8(is)
	eG = 6
	it = int32(*(*uint8)(unsafe.Add(a, uint32(k+eG))))
	*(*uint8)(unsafe.Add(a, uint32(l+eG))) = uint8(it)
	eH = 7
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(k+eH))))
	*(*uint8)(unsafe.Add(a, uint32(l+eH))) = uint8(iu)
	bN = 8
	eI = l + bN
	eJ = k + bN
	eK = eA - bN
	if eK != 0 {
		k = eJ
		l = eI
		eA = eK
		goto a0
	}
	bO = eJ
	bP = eI
x:
	eL = bO
	eM = bP
	eN = Z
a1:
	eO = ep + 2
	if eO < bF {
		A = eL
		Y = eM
		Z = eN
		ep = eO
		goto aT
	}
	L = -1
g:
	bQ = L
a2:
	if bQ < 0 {
		c = d
		goto b
	}
	Fn9582(m, l6, 8823815, 5, b+80)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	au = bQ + f
	bR = b + 80
	eR = -1
	if l1 == au {
		N = eR
		goto h
	}
	bS = l1 - l2
	if bS <= 0 {
		N = eR
		goto h
	}
	B = au
	aa = bR
	ab = -1
	eS = 0
a3:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 64 <= uint32(aQ) {
		goto a4
	}
	if aQ == 0 {
		goto a5
	}
	if aa != bR {
		goto a6
	}
	av = bR
	bT = aQ
a7:
	eW = -1
	aw = bT & 255
	aR = B + 1
	if l1-aR <= aw {
		N = eW
		goto h
	}
	if b+334-av <= aw {
		N = eW
		goto h
	}
	eX = bT & 255
	if eX == 0 {
		b1 = aR
		b2 = av
		goto y
	}
	bU = aw & 7
	if bU != 0 {
		goto a8
	}
	bY = aR
	bZ = av
	e2 = aw
a9:
	if uint32(eX) < 8 {
		b1 = bY
		b2 = bZ
		goto y
	}
	n = bY
	o = bZ
	e3 = e2
ba:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(iA)
	e4 = 1
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(n+e4))))
	*(*uint8)(unsafe.Add(a, uint32(o+e4))) = uint8(iB)
	e5 = 2
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(n+e5))))
	*(*uint8)(unsafe.Add(a, uint32(o+e5))) = uint8(iC)
	e6 = 3
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(n+e6))))
	*(*uint8)(unsafe.Add(a, uint32(o+e6))) = uint8(iD)
	e7 = 4
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(n+e7))))
	*(*uint8)(unsafe.Add(a, uint32(o+e7))) = uint8(iE)
	e8 = 5
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(n+e8))))
	*(*uint8)(unsafe.Add(a, uint32(o+e8))) = uint8(iF)
	e9 = 6
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(n+e9))))
	*(*uint8)(unsafe.Add(a, uint32(o+e9))) = uint8(iG)
	fa = 7
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(n+fa))))
	*(*uint8)(unsafe.Add(a, uint32(o+fa))) = uint8(iH)
	b0 = 8
	fb = o + b0
	fc = n + b0
	fd = e3 - b0
	if fd != 0 {
		n = fc
		o = fb
		e3 = fd
		goto ba
	}
	b1 = fc
	b2 = fb
y:
	fe = b1
	ff = b2
	fg = ab
bb:
	fh = eS + 2
	if fh < bS {
		B = fe
		aa = ff
		ab = fg
		eS = fh
		goto a3
	}
	N = -1
h:
	b3 = N
bc:
	if b3 < 0 {
		c = d
		goto b
	}
	Fn9582(m, l6, 8823783, 5, b+80)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	ac = au + b3
	fk = ac + 20
	if uint32(l1) < uint32(fk) {
		c = d
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	fl = 8
	Fn9577(m, l6, 8719089, 6, int32(uint32((b4^base.I32_rotr(b4, int32(16)))&-16711936)>>(uint(fl)%32))^base.I32_rotr(b4, fl))
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	fm = 8
	Fn9577(m, l6, 8740277, 7, int32(uint32((b5^base.I32_rotr(b5, int32(16)))&-16711936)>>(uint(fm)%32))^base.I32_rotr(b5, fm))
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	b6 = 8
	b7 = *(*int32)(unsafe.Add(a, uint32(ac+b6)))
	Fn9577(m, l6, 8395333, 5, int32(uint32((b7^base.I32_rotr(b7, int32(16)))&-16711936)>>(uint(b6)%32))^base.I32_rotr(b7, b6))
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	fn = 8
	Fn9577(m, l6, 8807306, 6, int32(uint32((b8^base.I32_rotr(b8, int32(16)))&-16711936)>>(uint(fn)%32))^base.I32_rotr(b8, fn))
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	fo = 16
	b9 = *(*int32)(unsafe.Add(a, uint32(ac+fo)))
	fp = 8
	Fn9577(m, l6, 8703070, 11, int32(uint32((b9^base.I32_rotr(b9, fo))&-16711936)>>(uint(fp)%32))^base.I32_rotr(b9, fp))
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	c = fk
	goto b
R:
	Fn9582(m, l6, 8815075, 4, 9019421)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	J = Fn9490(m, dL&65528+24)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	ib = Fn11261(m)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ib
	ar = 0
	bC = d
bd:
	ek = ar + f
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if el+ar < x {
		goto be
	}
	K = x + (ar ^ -1)
bf:
	if K != 0 {
		goto bg
	}
bh:
	bD = K + bC
	en = K + ar + 1
	if en < x {
		ar = en
		bC = bD
		goto bd
	}
	ie = 0
	*(*uint8)(unsafe.Add(a, uint32(J+bD+16))) = uint8(ie)
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bD
	Fn9581(m, l6, 8433434, 3, J)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	Fn9584(m, l6, 8550385, 7, b - -64)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	goto j
P:
	Fn9582(m, l6, 8815075, 4, 9068824)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	bz = e + 11
	if uint32(l1) < uint32(bz) {
		c = d
		goto b
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bA = bz + eh
	if uint32(l1) < uint32(bA) {
		c = d
		goto b
	}
	Fn9583(m, l6, 8428947, 3, bz, eh)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	bB = bA + 1
	if uint32(l1) < uint32(bB) {
		c = d
		goto b
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	ej = bB + ei
	if uint32(l1) < uint32(ej) {
		c = d
		goto b
	}
	Fn9583(m, l6, 8523686, 2, bB, ei)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	c = ej
	goto b
z:
	bm = b + 80
	dO = -1
	if l1 == V {
		I = dO
		goto i
	}
	bn = l1 - l2
	if bn <= 0 {
		I = dO
		goto i
	}
	z = V
	W = bm
	X = -1
	dP = 0
bi:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 64 <= uint32(aM) {
		goto bj
	}
	if aM == 0 {
		goto bk
	}
	if W != bm {
		goto bl
	}
	ap = bm
	bo = aM
bm:
	dT = -1
	aq = bo & 255
	aN = z + 1
	if l1-aN <= aq {
		I = dT
		goto i
	}
	if b+334-ap <= aq {
		I = dT
		goto i
	}
	dU = bo & 255
	if dU == 0 {
		bw = aN
		bx = ap
		goto A
	}
	bp = aq & 7
	if bp != 0 {
		goto bn
	}
	bt = aN
	bu = ap
	dZ = aq
bo:
	if uint32(dU) < 8 {
		bw = bt
		bx = bu
		goto A
	}
	i = bt
	j = bu
	d0 = dZ
bp:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(hX)
	d1 = 1
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(i+d1))))
	*(*uint8)(unsafe.Add(a, uint32(j+d1))) = uint8(hY)
	d2 = 2
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+d2))))
	*(*uint8)(unsafe.Add(a, uint32(j+d2))) = uint8(hZ)
	d3 = 3
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+d3))))
	*(*uint8)(unsafe.Add(a, uint32(j+d3))) = uint8(h0)
	d4 = 4
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+d4))))
	*(*uint8)(unsafe.Add(a, uint32(j+d4))) = uint8(h1)
	d5 = 5
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+d5))))
	*(*uint8)(unsafe.Add(a, uint32(j+d5))) = uint8(h2)
	d6 = 6
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+d6))))
	*(*uint8)(unsafe.Add(a, uint32(j+d6))) = uint8(h3)
	d7 = 7
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+d7))))
	*(*uint8)(unsafe.Add(a, uint32(j+d7))) = uint8(h4)
	bv = 8
	d8 = j + bv
	d9 = i + bv
	ea = d0 - bv
	if ea != 0 {
		i = d9
		j = d8
		d0 = ea
		goto bp
	}
	bw = d9
	bx = d8
A:
	eb = bw
	ec = bx
	ed = X
bq:
	ee = dP + 2
	if ee < bn {
		z = eb
		W = ec
		X = ed
		dP = ee
		goto bi
	}
	I = -1
i:
	by = I
br:
	if by < 0 {
		c = d
		goto b
	}
	Fn9582(m, l6, 8485724, 6, b+80)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	c = by + V
	goto b
l:
	Fn9582(m, l6, 8815075, 4, bl)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	V = bk
	goto z
q:
	if ao != 12 {
		V = bj
		goto z
	}
	bk = bj
	bl = 9054046
	goto l
o:
	if ao != 2 {
		bj = bi
		goto q
	}
	bk = bi
	bl = 9043818
	goto l
p:
	if ao != 5 {
		bi = bh
		goto o
	}
	bk = bh
	bl = 9112962
	goto l
Q:
	dN = e + 12
	if uint32(l1) < uint32(dN) {
		c = d
		goto b
	}
	Fn9582(m, l6, 8815075, 4, 9014346)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Fn9577(m, l6, 8727662, 3, hP|hQ<<8)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	bh = dN
	goto p
M:
	if uint32(l1) < uint32(e+14) {
		c = d
		goto b
	}
	Fn9582(m, l6, 8815075, 4, 9137951)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hI
	*(*int32)(unsafe.Add(a, uint32(b))) = hH
	hL = Fn9116(m, b+80, 1024, 8953836, b)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	Fn9582(m, l6, 8629841, 2, b+80)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto j
bk:
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(ef)
	if X < ef {
		goto bs
	}
	eg = X
bt:
	by = eg
	goto br
bj:
	dQ = -1
	if z+1 == l1 {
		I = dQ
		goto i
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	dR = hT | aM&63<<8
	if bn <= dR {
		I = dQ
		goto i
	}
	if X < 0 {
		goto bu
	}
	dS = X
bv:
	eb = l2 + dR
	ec = W
	ed = dS
	goto bq
bu:
	dS = z - V + 2
	goto bv
bl:
	hU = 46
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(hU)
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ap = W + 1
	bo = hV
	goto bm
bn:
	bq = aN
	br = ap
	dV = bp
bw:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(hW)
	bs = 1
	dW = br + bs
	dX = bq + bs
	dY = dV - bs
	if dY != 0 {
		bq = dX
		br = dW
		dV = dY
		goto bw
	}
	bt = dX
	bu = dW
	dZ = aq - bp
	goto bo
bs:
	eg = z - V + 1
	goto bt
be:
	K = el
	goto bf
bg:
	em = ek + 1
	if K != 0 {
		goto bx
	}
by:
	Fn9598(m, b - -64, em, K)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	goto bh
bx:
	base.MemoryCopy(m, J+16+bC, em, K)
	goto by
aV:
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(eP)
	if Z < eP {
		goto bz
	}
	eQ = Z
bA:
	bQ = eQ
	goto a2
aU:
	eq = -1
	if A+1 == l1 {
		L = eq
		goto g
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	er = ij | aO&63<<8
	if bF <= er {
		L = eq
		goto g
	}
	if Z < 0 {
		goto bB
	}
	es = Z
bC:
	eL = l2 + er
	eM = Y
	eN = es
	goto a1
bB:
	es = A - f + 2
	goto bC
aW:
	ik = 46
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(ik)
	il = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	as = Y + 1
	bG = il
	goto aX
aY:
	bI = aP
	bJ = as
	ev = bH
bD:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(im)
	bK = 1
	ew = bJ + bK
	ex = bI + bK
	ey = ev - bK
	if ey != 0 {
		bI = ex
		bJ = ew
		ev = ey
		goto bD
	}
	bL = ex
	bM = ew
	ez = at - bH
	goto aZ
bz:
	eQ = A - f + 1
	goto bA
a5:
	fi = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(fi)
	if ab < fi {
		goto bE
	}
	fj = ab
bF:
	b3 = fj
	goto bc
a4:
	eT = -1
	if B+1 == l1 {
		N = eT
		goto h
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	eU = iw | aQ&63<<8
	if bS <= eU {
		N = eT
		goto h
	}
	if ab < 0 {
		goto bG
	}
	eV = ab
bH:
	fe = l2 + eU
	ff = aa
	fg = eV
	goto bb
bG:
	eV = B - au + 2
	goto bH
a6:
	ix = 46
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ix)
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	av = aa + 1
	bT = iy
	goto a7
a8:
	bV = aR
	bW = av
	eY = bU
bI:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	*(*uint8)(unsafe.Add(a, uint32(bW))) = uint8(iz)
	bX = 1
	eZ = bW + bX
	e0 = bV + bX
	e1 = eY - bX
	if e1 != 0 {
		bV = e0
		bW = eZ
		eY = e1
		goto bI
	}
	bY = e0
	bZ = eZ
	e2 = aw - bU
	goto a9
bE:
	fj = B - au + 1
	goto bF
aQ:
	if uint32(b+80) < uint32(p) {
		goto bJ
	}
	aS = p
	fs = cc
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fr
	iR = Fn9116(m, aS, b+1104-aS, 8422386, b+16)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	C = iR + aS
	ax = fs
	ay = cd
	goto k
bJ:
	iQ = 58
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(iQ)
	aS = p + 1
	fs = 0
	goto bK
aR:
	iT = 58
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(iT)
	ce = 1
	C = p + ce
	ax = ce
	ay = ce
	goto k
aS:
	C = p
	ax = 1
	ay = ft
	goto k
aw:
	O = b + 80
	P = 0
	goto ax
ay:
	cl = ch
	cm = P
	cn = P
	co = O
	goto aB
az:
	if uint32(O) <= uint32(b+80) {
		goto bL
	}
	i2 = 58
	*(*uint8)(unsafe.Add(a, uint32(b+80|P))) = uint8(i2)
	aT = O + 1
	fw = 0
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fv
	i3 = Fn9116(m, aT, b-aT+1104, 8422386, b+48)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	ci = fw
	cj = P
	ck = aT
	goto t
bL:
	aT = O
	fw = P
	goto bM
aA:
	ci = fx
	cj = 1
	ck = O
	goto t
aC:
	fz = 8
	fA = int32(uint32(ad+fz)>>4) - fz
	aU = cl
	cp = cm
	cq = cn
	q = co
bN:
	cr = aU + 2
	if uint32(l1) < uint32(cr) {
		goto bO
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	fB = (i6 | i7<<8) & 65535
	if fB != 0 {
		goto bP
	}
	if cq == 0 {
		goto bQ
	}
	fD = 1
	if cp != 0 {
		goto bR
	}
	jc = 12346
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(jc)
	az = 0
	aA = fD
	aB = q + 2
m:
	fE = fA + 1
	if fE != 0 {
		fA = fE
		aU = cr
		cp = az
		cq = aA
		q = aB
		goto bN
	}
	D = cr
	fF = az
	fG = aA
	aC = aB
	goto aD
bO:
	c = 0
	goto b
bP:
	if uint32(b+80) < uint32(q) {
		goto bS
	}
	fC = cp
	aV = q
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fB
	i9 = Fn9116(m, aV, b+1104-aV, 8422386, b+32)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	az = fC
	aA = cq
	aB = i9 + aV
	goto m
bS:
	i8 = 58
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(i8)
	fC = 0
	aV = q + 1
	goto bT
bQ:
	jb = 58
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(jb)
	cs = 1
	az = cs
	aA = cs
	aB = q + cs
	goto m
bR:
	az = 1
	aA = fD
	aB = q
	goto m
aE:
	c = D
	goto b
aH:
	f9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(f9)
	if af < f9 {
		goto bU
	}
	ga = af
bV:
	cG = ga
	goto aO
aG:
	fK = -1
	if E+1 == l1 {
		Q = fK
		goto f
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	fL = jf | aW&63<<8
	if cv <= fL {
		Q = fK
		goto f
	}
	if af < 0 {
		goto bW
	}
	fM = af
bX:
	f5 = l2 + fL
	f6 = ae
	f7 = fM
	goto aN
bW:
	fM = E - D + 2
	goto bX
aI:
	jg = 46
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(jg)
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aD = ae + 1
	cw = jh
	goto aJ
aK:
	cy = aX
	cz = aD
	fP = cx
bY:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	*(*uint8)(unsafe.Add(a, uint32(cz))) = uint8(ji)
	cA = 1
	fQ = cz + cA
	fR = cy + cA
	fS = fP - cA
	if fS != 0 {
		cy = fR
		cz = fQ
		fP = fS
		goto bY
	}
	cB = fR
	cC = fQ
	fT = aE - cx
	goto aL
bU:
	ga = E - D + 1
	goto bV
ao:
	gF = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(gF)
	if ai < gF {
		goto bZ
	}
	gG = ai
b0:
	cT = gG
	goto av
an:
	gf = -1
	if F+1 == l1 {
		R = gf
		goto e
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	gg = jC | aY&63<<8
	if cI <= gg {
		R = gf
		goto e
	}
	if ai < 0 {
		goto b1
	}
	gh = ai
b2:
	gB = l2 + gg
	gC = ah
	gD = gh
	goto au
b1:
	gh = F - ag + 2
	goto b2
ap:
	jD = 46
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(jD)
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aF = ah + 1
	cJ = jE
	goto aq
ar:
	cL = aZ
	cM = aF
	gk = cK
b3:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(jF)
	cN = 1
	gl = cM + cN
	gm = cL + cN
	gn = gk - cN
	if gn != 0 {
		cL = gm
		cM = gl
		gk = gn
		goto b3
	}
	cO = gm
	cP = gl
	gp = aG - cK
	goto as
bZ:
	gG = F - ag + 1
	goto b0
ae:
	hd = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(hd)
	if al < hd {
		goto b4
	}
	he = al
b5:
	db = he
	goto al
ad:
	gO = -1
	if G+1 == l1 {
		S = gO
		goto d
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	gP = jZ | a0&63<<8
	if c0 <= gP {
		S = gO
		goto d
	}
	if al < 0 {
		goto b6
	}
	gQ = al
b7:
	g9 = l2 + gP
	ha = ak
	hb = gQ
	goto ak
b6:
	gQ = G - aj + 2
	goto b7
af:
	j0 = 46
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(j0)
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aH = ak + 1
	c1 = j1
	goto ag
ah:
	c3 = a1
	c4 = aH
	gT = c2
b8:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(j2)
	c5 = 1
	gU = c4 + c5
	gV = c3 + c5
	gW = gT - c5
	if gW != 0 {
		c3 = gV
		c4 = gU
		gT = gW
		goto b8
	}
	c6 = gV
	c7 = gU
	gX = aI - c2
	goto ai
b4:
	he = G - aj + 1
	goto b5
}
func Fn7533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, F, b, c, G, h, i, H, j, I, J, K, L, N, O, P int32
	var Q, R, S, T, d, U, V, W, X, v, k, Y, Z, w, aa, x int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, y, l, an, z int32
	var ao, n, ap, aq, A, ar, as, at, au, av, aw, o, ax, s, g, ay int32
	var az, aA, aB, B, aC, aD, aE, aF, aG, aH, C, aI, aJ, t, aK, u int32
	var aL, p, D, f, aM, q, aN, aO, aP, aQ, aR, aS, aT, aU, E, aV int32
	var r int32
	_, _ = aO, aS
	e = 0
	F = m.G0
	b = F - 640
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = e
	c = Fn7525(m, l0, l1, e, l4, e, b+636, e, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9220(m, l0, l4, l3, 2, 1, 66, 8565630, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+636))
	if E == 0 {
		r = e
		goto e
	}
	Fn8081(m, E)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	r = e
e:
	m.G0 = b + 640
	return r
a:
	return 0
n:
	h = *(*int32)(unsafe.Add(a, uint32(b)+636))
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn9220(m, l0, l4, l3, 2, 1, 19, 8566823, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn8081(m, h)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn9235(m, c, 3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	r = 0
	goto e
o:
	if l3&1 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = Fn9500(m, i+16, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = Fn28022(m, d)
	a = m.M
	v = Fn28010(m, d, 47, X+1)
	a = m.M
	if v == 0 {
		l = d
		goto j
	}
	k = v
q:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != 0 {
		goto r
	}
	w = 9216739
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	Fn9252(m, c, 9351360, b+96)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(x)
	ab = Fn9249(m, c, b+112, 511, x)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto k
	}
t:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((ad-48)&255) {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((ae-48)&255) {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((af-48)&255) {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if ag != 32 {
		goto c
	}
	ah = Fn28007(m, b+112, 0, 10)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if uint32(ah-200) < 100 {
		goto u
	}
k:
	am = Fn28022(m, d)
	a = m.M
	y = Fn28010(m, d, 47, am+1)
	a = m.M
	if y != 0 {
		k = y
		goto q
	}
	l = d
j:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if an != 0 {
		goto v
	}
	z = 9216739
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	Fn9252(m, c, 9351369, b+80)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(n)
	ap = Fn9249(m, c, b+112, 511, n)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		f = n
		goto b
	}
	A = d + W
x:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((ar-48)&255) {
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((as-48)&255) {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((at-48)&255) {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if au == 32 {
		goto y
	}
f:
	av = Fn9249(m, c, b+112, 511, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto x
	}
	f = n
b:
	Fn9443(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	q = f
g:
	Fn8081(m, h)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn9235(m, c, 3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	r = base.B2i32(uint32(q-200) < 100)
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Fn9252(m, c, 9351994, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(j)
	I = Fn9249(m, c, b+112, 511, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		q = j
		goto g
	}
z:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((K-48)&255) {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((L-48)&255) {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((N-48)&255) {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if O != 32 {
		goto d
	}
	P = Fn28007(m, b+112, 0, 10)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = P
	goto g
A:
	q = j
	goto g
d:
	R = Fn9249(m, c, b+112, 511, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto z
	}
	goto A
r:
	w = d
	goto s
u:
	al = 47
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(al)
	l = k
	goto j
c:
	aj = Fn9249(m, c, b+112, 511, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto t
	}
	goto k
v:
	z = d
	goto w
y:
	o = Fn28007(m, b+112, 0, 10)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if uint32(o-300) < 4294967196 {
		f = o
		goto b
	}
	if l == A {
		f = o
		goto b
	}
	s = o
	g = l
B:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ay != 0 {
		p = s
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if az == 0 {
		p = s
		goto h
	}
	aA = 47
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn9252(m, c, 9351369, b - -64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(B)
	aC = Fn9249(m, c, b+112, 511, B)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto C
	}
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if 9 < uint32((aE-48)&255) {
		goto i
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if 9 < uint32((aF-48)&255) {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+114)))
	if 9 < uint32((aG-48)&255) {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+115)))
	if aH == 32 {
		goto l
	}
i:
	C = 0
	aI = Fn9249(m, c, b+112, 511, C)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto D
	}
	u = C
m:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 112
	Fn9220(m, l0, l4, l3, 2, 1, 26, 8580673, b+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = u
	goto b
E:
	f = p
	goto b
h:
	D = g + 1
	if D != A {
		s = p
		g = D
		goto B
	}
	goto E
C:
	u = 0
	goto m
l:
	t = Fn28007(m, b+112, 0, 10)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if 4294967195 < uint32(t-300) {
		p = t
		goto h
	}
	u = t
	goto m
	goto l
}
func Fn8282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, bF, i, ar, c, as, at, au, bG, F, av, bH, bI, bJ, R, aw int32
	var bK, S, T, bL, l, bM, x, ax, bN, bO, bP, U, ay, bQ, G, bR int32
	var az, bS, bT, bU, V, aA, W, X, aB, Y, aC, bV, Z, bW, aa, ab int32
	var bX, H, I, bY, d, bZ, J, y, b0, k, aD, r, z, aE, aF, aG int32
	var b1, ac, b2, aH, aI, b3, b4, b5, aJ, aK, aL, b6, b7, b8, b9, ca int32
	var cb, cc, aM, aN, ad, aO, cd, ce, cf, aP, aQ, n, o, A, cg, aR int32
	var ae, aS, ch, aT, aU, e, aV, aW, f, ci, j, aX, cj, ck, cl, aY int32
	var aZ, cm, s, cn, af, a0, K, co, cp, cq, cr, cs, a1, a2, a3, ag int32
	var ct, t, a4, ah, cu, a5, g, a6, cv, p, cw, a7, a8, ai, cx, cy int32
	var cz, a9, ba, h, cA, cB, bb, cC, cD, cE, aj, bc, cF, cG, bd, B int32
	var be, u, C, cH, bf, v, ak, q, cI, bg, bh, al, bi, cJ, cK, cL int32
	var am, an, L, bj, cM, cN, D, cO, bk, bl, bm, ao, bn, cP, bo, bp int32
	var bq, cQ, br, cR, bs, N, bt, ap, cS, bu, cT, bv, bw, cU, O, bx int32
	var by, bz, cV, bA, cW, w, cX, cY, bB, cZ, bC, P, bD, aq, c0, E int32
	var bE, c1, c2, b int32
	Q = 0
	bF = m.G0
	i = bF - 16
	m.G0 = i
	if l0|l3 != 0 {
		goto t
	}
	ar = Q
u:
	if ar == 0 {
		goto v
	}
	if l2 <= 0 {
		goto w
	}
	c = l2 - 1
	if l0 == 0 {
		goto x
	}
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bK)
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S != 0 {
		goto y
	}
	x = Q
z:
	if l1 == 0 {
		goto A
	}
	ax = 1
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bN != 0 {
		U = ax
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bO != 0 {
		U = ax
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	U = base.B2i32(bP != 0)
k:
	ay = U
B:
	if ay != 0 {
		goto C
	}
	h = x
e:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if cA == 0 {
		goto D
	}
E:
	if l0 != 0 {
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bd == 2147483647 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bd + 1
	B = h
i:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if be != 0 {
		goto H
	}
	L = B
I:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if bj == 0 {
		goto J
	}
	if l0 != 0 {
		D = L
		goto l
	}
	bl = bj
K:
	bm = 4
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ao == 2147483647 {
		b = bm
		goto a
	}
	bn = ao + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = bn
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bo = cP - bl
	if uint32(2147483646-ao) < uint32(bo) {
		b = bm
		goto a
	}
	bp = bo + bn
	*(*int32)(unsafe.Add(a, uint32(l3))) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bq != 0 {
		O = bp
		bx = bq
		goto m
	}
	b = 0
a:
	m.G0 = i + 16
	return b
t:
	ar = l1
	goto u
v:
	b = 2
	goto a
w:
	b = 4
	goto a
L:
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c2)
	b = ab
	goto a
M:
	c1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c1)
	b = ab
	goto a
h:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bZ != 0 {
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if cd != 0 {
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aZ != 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ag == 0 {
		g = d
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = ct - ag
	if l0 != 0 {
		goto Q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(a5^2147483647) < uint32(t) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = t + a5
	g = d
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if a6 == 0 {
		h = g
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	p = cv - a6
	if l0 != 0 {
		goto S
	}
	a9 = 4
	if 2147483646 < uint32(p) {
		b = a9
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(ba^2147483647) <= uint32(p) {
		b = a9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p + ba + 1
	h = g
	goto e
T:
	bW = 12079
	*(*uint16)(unsafe.Add(a, uint32(l0+x))) = uint16(bW)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		d = G
		goto h
	}
	ab = 4
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = bX - aa
	if uint32(2147483645-x) < uint32(H) {
		b = ab
		goto a
	}
	I = G + H
	if uint32(c) < uint32(I) {
		goto L
	}
	if H != 0 {
		goto U
	}
V:
	if uint32(c) <= uint32(I) {
		goto M
	}
	bY = 64
	*(*uint8)(unsafe.Add(a, uint32(l0+I))) = uint8(bY)
	d = I + 1
	goto h
n:
	W = 4
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if X&-2 == 2147483646 {
		b = W
		goto a
	}
	aB = X + 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = aB
	Y = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC == Y {
		d = Y
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = bV - aC
	if 2147483646 < uint32(Z) {
		b = W
		goto a
	}
	if uint32(2147483645-X) <= uint32(Z) {
		b = W
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z + aB + 1
	d = Y
	goto h
W:
	if l1 == 0 {
		goto X
	}
	az = 1
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bS != 0 {
		V = az
		goto o
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bT != 0 {
		V = az
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	V = base.B2i32(bU != 0)
o:
	aA = V
Y:
	if aA == 0 {
		h = Q
		goto e
	}
	goto n
x:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at == as {
		goto W
	}
	au = 4
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = bG - at
	if F < 0 {
		b = au
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	if F == 2147483647 {
		b = au
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = F + 1
	if l1 == 0 {
		goto Z
	}
	av = 1
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bH != 0 {
		R = av
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if bI != 0 {
		R = av
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	R = base.B2i32(bJ != 0)
p:
	aw = R
aa:
	if aw != 0 {
		goto n
	}
	h = 0
	goto e
Z:
	aw = 0
	goto aa
C:
	G = x + 2
	if uint32(G) < uint32(l2) {
		goto T
	}
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bR)
	b = 4
	goto a
ab:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bQ)
	b = T
	goto a
y:
	T = 4
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = bL - S
	if l < 0 {
		b = T
		goto a
	}
	if uint32(c) < uint32(l) {
		b = T
		goto a
	}
	if l != 0 {
		goto ac
	}
ad:
	if uint32(c) <= uint32(l) {
		goto ab
	}
	bM = 58
	*(*uint8)(unsafe.Add(a, uint32(l0+l))) = uint8(bM)
	x = l + 1
	goto z
ac:
	base.MemoryCopy(m, l0, S, l)
	goto ad
A:
	ay = 0
	goto B
X:
	aA = 0
	goto Y
U:
	base.MemoryCopy(m, l0+G, aa, H)
	goto V
N:
	J = d
	y = 0
ae:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b0+y))))
	if 9 < uint32(k) {
		goto af
	}
	aD = 1
ag:
	if 99 < uint32(k) {
		goto ah
	}
	r = aD
ai:
	if l0 != 0 {
		goto aj
	}
	aM = r + base.B2i32(y != 3)
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(aN^2147483647) < uint32(aM) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aM + aN
	ad = J
al:
	aO = y + 1
	if aO != 4 {
		J = ad
		y = aO
		goto ae
	}
	g = ad
	goto d
af:
	aD = 2
	goto ag
ah:
	r = 3
	goto ai
aj:
	z = J + r
	if z < l2 {
		goto am
	}
	ca = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ca)
	b = 4
	goto a
an:
	if z < c {
		goto ao
	}
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cc)
	b = 4
	goto a
am:
	if 100 <= uint32(k) {
		goto ap
	}
	if 10 <= uint32(k) {
		goto aq
	}
	b8 = k | 48
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(b8)
q:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(i+12+r))) = uint8(b9)
	if r != 0 {
		goto ar
	}
as:
	if y != 3 {
		goto an
	}
	g = z
	goto d
ap:
	aE = 255
	aF = k & aE
	aG = 10
	b1 = base.I32_rem_u_s(aF, aG)
	ac = 48
	b2 = b1 | ac
	*(*uint8)(unsafe.Add(a, uint32(i)+14)) = uint8(b2)
	aH = 100
	aI = base.I32_div_u_s(aF, aH)
	b3 = aI | ac
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(b3)
	b4 = base.I32_div_u_s((k-aI*aH)&aE, aG)
	b5 = b4 | ac
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(b5)
	goto q
aq:
	aJ = 10
	aK = base.I32_div_u_s(k&255, aJ)
	aL = 48
	b6 = aK | aL
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(b6)
	b7 = k - aK*aJ | aL
	*(*uint8)(unsafe.Add(a, uint32(i)+13)) = uint8(b7)
	goto q
ar:
	base.MemoryCopy(m, l0+J, i+12, r)
	goto as
ao:
	cb = 46
	*(*uint8)(unsafe.Add(a, uint32(l0+z))) = uint8(cb)
	ad = z + 1
	goto al
ak:
	b = 4
	goto a
O:
	if l0 != 0 {
		goto at
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aP == 2147483647 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aP + 1
	aQ = d
av:
	n = aQ
	o = 0
aw:
	if l0 != 0 {
		goto ax
	}
	aR = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ae&-2 == 2147483646 {
		b = aR
		goto a
	}
	aS = ae + 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = aS
	if o == 15 {
		j = n
		goto f
	}
	if o&1 == 0 {
		j = n
		goto f
	}
	if aS == 2147483647 {
		b = aR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae + 3
	j = n
f:
	aX = o + 1
	if aX != 16 {
		n = j
		o = aX
		goto aw
	}
	if l0 == 0 {
		goto ay
	}
	if c <= j {
		goto az
	}
	cj = 93
	*(*uint8)(unsafe.Add(a, uint32(l0+j))) = uint8(cj)
	g = j + 1
	goto d
at:
	if !(uint32(d) < uint32(c)) {
		cf = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cf)
		b = 4
		goto a
	}
	ce = 91
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(ce)
	aQ = d + 1
	goto av
au:
	b = 4
	goto a
ay:
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aY == 2147483647 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aY + 1
	g = j
	goto d
az:
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cl)
	b = 4
	goto a
aB:
	ck = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ck)
	b = 4
	goto a
aC:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ch+o))))
	switch int32(uint32(aT) >> 4) {
	case 0:
		aU = 48
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto aG
	case 4:
		goto aH
	case 5:
		goto aI
	case 6:
		goto aJ
	case 7:
		goto aK
	case 8:
		goto aL
	case 9:
		goto aM
	case 10:
		goto aN
	case 11:
		goto aO
	case 12:
		goto aP
	case 13:
		goto aQ
	case 14:
		goto aR
	default:
	}
	aU = 102
aD:
	e = aU
b:
	aV = l0 + n
	switch aT & 15 {
	case 0:
		aW = 48
		goto aS
	case 1:
		goto aT
	case 2:
		goto aU
	case 3:
		goto aV
	case 4:
		goto aW
	case 5:
		goto aX
	case 6:
		goto aY
	case 7:
		goto aZ
	case 8:
		goto a0
	case 9:
		goto a1
	case 10:
		goto a2
	case 11:
		goto a3
	case 12:
		goto a4
	case 13:
		goto a5
	case 14:
		goto a6
	default:
	}
	aW = 102
aS:
	f = aW
c:
	*(*uint8)(unsafe.Add(a, uint32(aV)+1)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(e)
	if o == 15 {
		goto a7
	}
	if o&1 == 0 {
		goto a8
	}
	if c <= A {
		goto aB
	}
	ci = 58
	*(*uint8)(unsafe.Add(a, uint32(l0+A))) = uint8(ci)
	j = n + 3
	goto f
ax:
	A = n + 2
	if A < l2 {
		goto aC
	}
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cg)
	b = 4
	goto a
aR:
	e = 101
	goto b
aQ:
	e = 100
	goto b
aP:
	e = 99
	goto b
aO:
	e = 98
	goto b
aN:
	e = 97
	goto b
aM:
	e = 57
	goto b
aL:
	e = 56
	goto b
aK:
	e = 55
	goto b
aJ:
	e = 54
	goto b
aI:
	e = 53
	goto b
aH:
	e = 52
	goto b
aG:
	e = 51
	goto b
aF:
	e = 50
	goto b
aE:
	e = 49
	goto b
a6:
	f = 101
	goto c
a5:
	f = 100
	goto c
a4:
	f = 99
	goto c
a3:
	f = 98
	goto c
a2:
	f = 97
	goto c
a1:
	f = 57
	goto c
a0:
	f = 56
	goto c
aZ:
	f = 55
	goto c
aY:
	f = 54
	goto c
aX:
	f = 53
	goto c
aW:
	f = 52
	goto c
aV:
	f = 51
	goto c
aU:
	f = 50
	goto c
aT:
	f = 49
	goto c
a7:
	j = A
	goto f
a8:
	j = A
	goto f
aA:
	b = 4
	goto a
P:
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	s = cm - aZ
	if l0 != 0 {
		goto a9
	}
	a1 = 4
	if 2147483645 < uint32(s) {
		b = a1
		goto a
	}
	a2 = s + 2
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(a3^2147483647) < uint32(a2) {
		b = a1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = a2 + a3
	g = d
	goto d
a9:
	if uint32(d) < uint32(c) {
		goto ba
	}
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cq)
	b = 4
	goto a
bb:
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cs)
	b = af
	goto a
bc:
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cr)
	b = af
	goto a
ba:
	cn = 91
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(cn)
	af = 4
	if uint32(2147483646-d) < uint32(s) {
		b = af
		goto a
	}
	a0 = d + 1
	K = s + a0
	if uint32(c) < uint32(K) {
		goto bc
	}
	if s != 0 {
		goto bd
	}
be:
	if uint32(c) <= uint32(K) {
		goto bb
	}
	cp = 93
	*(*uint8)(unsafe.Add(a, uint32(l0+K))) = uint8(cp)
	g = K + 1
	goto d
bd:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	base.MemoryCopy(m, l0+a0, co, s)
	goto be
Q:
	a4 = 4
	if uint32(d^2147483647) < uint32(t) {
		b = a4
		goto a
	}
	ah = t + d
	if !(uint32(ah) <= uint32(c)) {
		cu = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cu)
		b = a4
		goto a
	}
	if t != 0 {
		base.MemoryCopy(m, l0+d, ag, t)
		g = ah
		goto d
	}
	g = ah
	goto d
R:
	b = 4
	goto a
S:
	if g < c {
		goto bf
	}
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cy)
	b = 4
	goto a
bg:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cz)
	b = a7
	goto a
bf:
	cw = 58
	*(*uint8)(unsafe.Add(a, uint32(l0+g))) = uint8(cw)
	a7 = 4
	if uint32(2147483646-g) < uint32(p) {
		b = a7
		goto a
	}
	a8 = g + 1
	ai = p + a8
	if uint32(c) < uint32(ai) {
		goto bg
	}
	if p == 0 {
		h = ai
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	base.MemoryCopy(m, l0+a8, cx, p)
	h = ai
	goto e
D:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if cB == 0 {
		B = h
		goto i
	}
	if l1 == 0 {
		goto bh
	}
	bb = 1
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cC != 0 {
		aj = bb
		goto r
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if cD != 0 {
		aj = bb
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aj = base.B2i32(cE != 0)
r:
	bc = aj
bi:
	if bc == 0 {
		B = h
		goto i
	}
	goto E
bh:
	bc = 0
	goto bi
F:
	if !(h < c) {
		cG = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cG)
		b = 4
		goto a
	}
	cF = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+h))) = uint8(cF)
	B = h + 1
	goto i
G:
	b = 4
	goto a
g:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+E))) = uint8(bE)
	b = bE
	goto a
j:
	if c <= w {
		goto bj
	}
	cY = 35
	*(*uint8)(unsafe.Add(a, uint32(l0+w))) = uint8(cY)
	bB = 4
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	P = cZ - bC
	if uint32(2147483646-w) < uint32(P) {
		b = bB
		goto a
	}
	bD = w + 1
	aq = P + bD
	if uint32(aq) <= uint32(c) {
		goto bk
	}
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c0)
	b = bB
	goto a
bl:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cW == 0 {
		E = q
		goto g
	}
	w = q
	goto j
bm:
	if l0 != 0 {
		E = L
		goto g
	}
	b = 0
	goto a
m:
	by = 4
	if O == 2147483647 {
		b = by
		goto a
	}
	bz = O + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = bz
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	bA = cV - bx
	if uint32(2147483646-O) < uint32(bA) {
		b = by
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bA + bz
	b = 0
	goto a
s:
	cU = *(*int32)(unsafe.Add(a, uint32(l3)))
	O = cU
	bx = bw
	goto m
J:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bv == 0 {
		goto bm
	}
	if l0 != 0 {
		w = L
		goto j
	}
	bw = bv
	goto s
bn:
	if N != 0 {
		goto bo
	}
bp:
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if cT != 0 {
		w = ap
		goto j
	}
	E = ap
	goto g
bq:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if bu != 0 {
		bw = bu
		goto s
	}
	b = 0
	goto a
br:
	cQ = 63
	*(*uint8)(unsafe.Add(a, uint32(l0+D))) = uint8(cQ)
	br = 4
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	N = cR - bs
	if uint32(2147483646-D) < uint32(N) {
		b = br
		goto a
	}
	bt = D + 1
	ap = N + bt
	if uint32(ap) <= uint32(c) {
		goto bn
	}
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cS)
	b = br
	goto a
bs:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if bk == 0 {
		goto bq
	}
	bl = bk
	goto K
l:
	if D < c {
		goto br
	}
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cO)
	b = 4
	goto a
bt:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if cN == 0 {
		goto bl
	}
	D = q
	goto l
bu:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cM)
	b = ak
	goto a
H:
	u = be
	C = B
bv:
	cH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(u)))
	v = cH - bf
	if l0 != 0 {
		goto bw
	}
	bg = 4
	bh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(bh^2147483647) < uint32(v) {
		b = bg
		goto a
	}
	al = v + bh
	*(*int32)(unsafe.Add(a, uint32(l3))) = al
	bi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bi == 0 {
		goto bs
	}
	if al == 2147483647 {
		b = bg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = al + 1
	am = bi
	an = C
bx:
	if am != 0 {
		u = am
		C = an
		goto bv
	}
	L = an
	goto I
by:
	if v != 0 {
		goto bz
	}
bA:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if cJ == 0 {
		goto bt
	}
	if c <= q {
		goto bu
	}
	cK = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+q))) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	am = cL
	an = q + 1
	goto bx
bw:
	ak = 4
	if uint32(C^2147483647) < uint32(v) {
		b = ak
		goto a
	}
	q = C + v
	if uint32(q) <= uint32(c) {
		goto by
	}
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cI)
	b = ak
	goto a
bz:
	base.MemoryCopy(m, l0+C, bf, v)
	goto bA
bo:
	base.MemoryCopy(m, l0+bt, bs, N)
	goto bp
bj:
	cX = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(cX)
	b = 4
	goto a
bk:
	if P == 0 {
		E = aq
		goto g
	}
	base.MemoryCopy(m, l0+bD, bC, P)
	E = aq
	goto g
}
func Fn9853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, al, bi, bj, bk, am, an, ao, p, H, bl, bm, bn, bo, bp, n int32
	var bq, br, bs, ap, bt, bu, K, bv, aq, bw, ar, bx, F, as, by, at int32
	var bz, ae, au, bA, bB, bC, bD, o, L, bE, af, av, bF, bG, N, bH int32
	var aw, bI, ax, q, l, bJ, bK, ag, bL, ay, I, ah, bM, bN, ai, bO int32
	var bP, az, aA, aj, bQ, r, bR, bS, aB, bT, bU, O, bV, aC, bW, aD int32
	var bX, e, bY, u, bZ, b0, aE, b1, b2, P, b3, aF, b4, aG, b5, f int32
	var b6, v, b7, b8, aH, b9, ca, Q, cb, aI, cc, aJ, cd, g, ce, w int32
	var cf, cg, aK, ch, ci, R, cj, aL, ck, aM, cl, h, cm, x, cn, co int32
	var aN, cp, cq, S, cr, aO, cs, aP, ct, i, cu, y, cv, cw, aQ, cx int32
	var cy, T, cz, aR, cA, aS, cB, j, cC, z, cD, cE, aT, cF, cG, U int32
	var cH, aU, cI, aV, cJ, b, aW, cK, A, cL, cM, aX, cN, cO, V, cP int32
	var aY, cQ, aZ, cR, B, cS, cT, a0, cU, cV, W, cW, a1, cX, a2, cY int32
	var C, cZ, c0, a3, c1, c2, X, c3, a4, c4, a5, ak, c5, c, c6, D int32
	var c7, c8, a6, c9, da, Y, db, a7, dc, a8, dd, k, de, E, df, dg int32
	var a9, dh, di, Z, dj, ba, dk, bb, dl, d, aa, ab, dm, dn, ac, do int32
	var bc, dp, bd, dq, J, dr, ds, dt, be, du, ad, dv, bf, dw, bg, bh int32
	var dx, dy, dz, G, dA, dB, s int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t&524288 != 0 {
		goto x
	}
	if t&4194304 != 0 {
		goto y
	}
	if t&16777216 == 0 {
		goto z
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = Fn9855(m, bB, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	o = bC
	L = t
r:
	if L&262143 != 1022 {
		q = o
		l = L
		goto s
	}
	bE = *(*int32)(unsafe.Add(a, _consts[46]))
	af = *(*int32)(unsafe.Add(a, uint32(bE)+252))
	if o == 0 {
		G = af
		goto t
	}
	av = 16
	bF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	N = Fn11788(m, o+av, bF, 8389068, 1, af+av, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aw&64 != 0 {
		s = N
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	ax = bI - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		s = N
		goto c
	}
	if aw&128 == 0 {
		goto A
	}
	Fn28045(m, o)
	a = m.M
	return N
c:
	return s
t:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if dA&64 != 0 {
		s = G
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dB + 1
	return G
u:
	dy = *(*int32)(unsafe.Add(a, _consts[46]))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+252))
	G = dz
	goto t
d:
	if l&4096 == 0 {
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, _consts[46]))
	u = *(*int32)(unsafe.Add(a, uint32(bY)+224))
	if e == 0 {
		goto C
	}
	aE = 16
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	P = Fn11788(m, e+aE, b1, 8389068, 1, u+aE, b2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aF&64 != 0 {
		f = P
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		f = P
		goto e
	}
	if aF&128 != 0 {
		goto D
	}
	Fn9443(m, e)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	f = P
e:
	if l&256 == 0 {
		goto E
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[46]))
	v = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	if f == 0 {
		goto F
	}
	aH = 16
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Q = Fn11788(m, f+aH, b9, 8389068, 1, v+aH, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aI&64 != 0 {
		g = Q
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = cc - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		g = Q
		goto f
	}
	if aI&128 != 0 {
		goto G
	}
	Fn9443(m, f)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	g = Q
f:
	if l&128 == 0 {
		goto H
	}
	ce = *(*int32)(unsafe.Add(a, _consts[46]))
	w = *(*int32)(unsafe.Add(a, uint32(ce)+184))
	if g == 0 {
		goto I
	}
	aK = 16
	ch = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+12))
	R = Fn11788(m, g+aK, ch, 8389068, 1, w+aK, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aL&64 != 0 {
		h = R
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = ck - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		h = R
		goto g
	}
	if aL&128 != 0 {
		goto J
	}
	Fn9443(m, g)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	h = R
g:
	if l&64 == 0 {
		goto K
	}
	cm = *(*int32)(unsafe.Add(a, _consts[46]))
	x = *(*int32)(unsafe.Add(a, uint32(cm)+120))
	if h == 0 {
		goto L
	}
	aN = 16
	cp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	S = Fn11788(m, h+aN, cp, 8389068, 1, x+aN, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aO&64 != 0 {
		i = S
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = cs - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		i = S
		goto h
	}
	if aO&128 != 0 {
		goto M
	}
	Fn9443(m, h)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	i = S
h:
	if l&16 == 0 {
		goto N
	}
	cu = *(*int32)(unsafe.Add(a, _consts[46]))
	y = *(*int32)(unsafe.Add(a, uint32(cu)+216))
	if i == 0 {
		goto O
	}
	aQ = 16
	cx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(y)+12))
	T = Fn11788(m, i+aQ, cx, 8389068, 1, y+aQ, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aR&64 != 0 {
		j = T
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = cA - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		j = T
		goto i
	}
	if aR&128 != 0 {
		goto P
	}
	Fn9443(m, i)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	j = T
i:
	if l&32 == 0 {
		goto Q
	}
	cC = *(*int32)(unsafe.Add(a, _consts[46]))
	z = *(*int32)(unsafe.Add(a, uint32(cC)+220))
	if j == 0 {
		goto R
	}
	aT = 16
	cF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	U = Fn11788(m, j+aT, cF, 8389068, 1, z+aT, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aU&64 != 0 {
		b = U
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = cI - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		b = U
		goto j
	}
	if aU&128 != 0 {
		goto S
	}
	Fn9443(m, j)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	b = U
j:
	aW = 12
	if l&aW == aW {
		goto T
	}
	if l&4 != 0 {
		goto U
	}
	if l&8 == 0 {
		goto V
	}
	cY = *(*int32)(unsafe.Add(a, _consts[46]))
	C = *(*int32)(unsafe.Add(a, uint32(cY)+244))
	if b == 0 {
		goto W
	}
	a3 = 16
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	X = Fn11788(m, b+a3, c1, 8389068, 1, C+a3, c2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a4&64 != 0 {
		c = X
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = c4 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	if a5 != 0 {
		c = X
		goto b
	}
	if a4&128 == 0 {
		ak = X
		goto n
	}
	Fn28045(m, b)
	a = m.M
	c = X
b:
	if l&16384 == 0 {
		goto X
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[46]))
	D = *(*int32)(unsafe.Add(a, uint32(c6)+232))
	if c == 0 {
		goto Y
	}
	a6 = 16
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	da = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Y = Fn11788(m, c+a6, c9, 8389068, 1, D+a6, da)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a7&64 != 0 {
		k = Y
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = dc - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		k = Y
		goto k
	}
	if a7&128 != 0 {
		goto Z
	}
	Fn9443(m, c)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	k = Y
k:
	if l&131072 == 0 {
		goto aa
	}
	de = *(*int32)(unsafe.Add(a, _consts[46]))
	E = *(*int32)(unsafe.Add(a, uint32(de)+236))
	if k == 0 {
		goto ab
	}
	a9 = 16
	dh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	di = *(*int32)(unsafe.Add(a, uint32(E)+12))
	Z = Fn11788(m, k+a9, dh, 8389068, 1, E+a9, di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ba&64 != 0 {
		d = Z
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(k)))
	bb = dk - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		d = Z
		goto l
	}
	if ba&128 != 0 {
		goto ac
	}
	Fn9443(m, k)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	d = Z
l:
	if l&2 == 0 {
		goto ad
	}
	if d != 0 {
		goto ae
	}
	dq = *(*int32)(unsafe.Add(a, _consts[46]))
	J = *(*int32)(unsafe.Add(a, uint32(dq)+248))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if dr&64 != 0 {
		s = J
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ds + 1
	return J
af:
	bK = *(*int32)(unsafe.Add(a, _consts[46]))
	ag = *(*int32)(unsafe.Add(a, uint32(bK)+84))
	if l1 == 0 {
		r = ag
		goto o
	}
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if bL&1 != 0 {
		r = ag
		goto o
	}
	ay = *(*int32)(unsafe.Add(a, _consts[48]))
	if ay == 0 {
		goto p
	}
	I = ay
ag:
	ah = *(*int32)(unsafe.Add(a, uint32(I)+16))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(I)+24)))
	if bM == 8 {
		goto ah
	}
	if ah != 0 {
		aA = ah
		goto ai
	}
	ai = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if ai != 0 {
		goto aj
	}
ak:
	az = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if az != 0 {
		I = az
		goto ag
	}
p:
	aA = 0
ai:
	aj = aA
al:
	if aj == 0 {
		r = ag
		goto o
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	r = bQ
o:
	if q == 0 {
		goto am
	}
	aB = 16
	bT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	O = Fn11788(m, q+aB, bT, 8389068, 1, r+aB, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aC&64 != 0 {
		e = O
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = bW - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		e = O
		goto d
	}
	if aC&128 != 0 {
		goto an
	}
	Fn9443(m, q)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	e = O
	goto d
A:
	Fn9443(m, o)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	return N
s:
	if l&32768 != 0 {
		goto af
	}
	e = q
	goto d
v:
	q = 0
	l = t
	goto s
z:
	if t&262143 == 1022 {
		goto u
	}
	goto v
ao:
	if t&262143 != 1022 {
		goto v
	}
	goto u
x:
	al = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = Fn9854(m, al, bi, al)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		o = bj
		L = t
		goto r
	}
a:
	return 0
y:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == 0 {
		goto ao
	}
	ao = am + 4
	p = 0
	H = ao
ap:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(H+6))))
	if bl&8 != 0 {
		goto aq
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	n = Fn9855(m, bp, l1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if p == 0 {
		goto ar
	}
	ap = 16
	bt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	K = Fn11788(m, p+ap, bt, 8389068, 1, n+ap, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aq&64 != 0 {
		F = K
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = bw - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		F = K
		goto m
	}
	if aq&128 != 0 {
		goto as
	}
	Fn9443(m, p)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	F = K
m:
	as = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if as&64 != 0 {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	at = by - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto q
	}
	if as&128 != 0 {
		goto at
	}
	Fn9443(m, n)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
q:
	ae = F
au:
	au = H + 8
	if uint32(au) < uint32(ao+an<<3) {
		p = ae
		H = au
		goto ap
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = ae
	L = bA
	goto r
aq:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	bn = Fn9854(m, p, bm, 1)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ae = bn
	goto au
ar:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if br&64 != 0 {
		F = n
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bs + 1
	F = n
	goto m
as:
	Fn28045(m, p)
	a = m.M
	F = K
	goto m
at:
	Fn28045(m, n)
	a = m.M
	goto q
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	aj = bN
	goto al
aj:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bO != 1 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if bP != 0 {
		goto p
	}
	goto ak
am:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bR&64 != 0 {
		e = r
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bS + 1
	e = r
	goto d
an:
	Fn28045(m, q)
	a = m.M
	e = O
	goto d
B:
	f = e
	goto e
C:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bZ&64 != 0 {
		f = u
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b0 + 1
	f = u
	goto e
D:
	Fn28045(m, e)
	a = m.M
	f = P
	goto e
E:
	g = f
	goto f
F:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if b7&64 != 0 {
		g = v
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b8 + 1
	g = v
	goto f
G:
	Fn28045(m, f)
	a = m.M
	g = Q
	goto f
H:
	h = g
	goto g
I:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cf&64 != 0 {
		h = w
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cg + 1
	h = w
	goto g
J:
	Fn28045(m, g)
	a = m.M
	h = R
	goto g
K:
	i = h
	goto h
L:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cn&64 != 0 {
		i = x
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = co + 1
	i = x
	goto h
M:
	Fn28045(m, h)
	a = m.M
	i = S
	goto h
N:
	j = i
	goto i
O:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if cv&64 != 0 {
		j = y
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = cw + 1
	j = y
	goto i
P:
	Fn28045(m, i)
	a = m.M
	j = T
	goto i
Q:
	b = j
	goto j
R:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if cD&64 != 0 {
		b = z
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = cE + 1
	b = z
	goto j
S:
	Fn28045(m, j)
	a = m.M
	b = U
	goto j
n:
	Fn9443(m, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c = ak
	goto b
T:
	cK = *(*int32)(unsafe.Add(a, _consts[46]))
	A = *(*int32)(unsafe.Add(a, uint32(cK)+212))
	if b == 0 {
		goto av
	}
	aX = 16
	cN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	V = Fn11788(m, b+aX, cN, 8389068, 1, A+aX, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aY&64 != 0 {
		c = V
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = cQ - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	if aZ != 0 {
		c = V
		goto b
	}
	if aY&128 == 0 {
		ak = V
		goto n
	}
	Fn28045(m, b)
	a = m.M
	c = V
	goto b
av:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cL&64 != 0 {
		c = A
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = cM + 1
	c = A
	goto b
U:
	cR = *(*int32)(unsafe.Add(a, _consts[46]))
	B = *(*int32)(unsafe.Add(a, uint32(cR)+240))
	if b == 0 {
		goto aw
	}
	a0 = 16
	cU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	W = Fn11788(m, b+a0, cU, 8389068, 1, B+a0, cV)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if a1&64 != 0 {
		c = W
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = cX - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		c = W
		goto b
	}
	if a1&128 == 0 {
		ak = W
		goto n
	}
	Fn28045(m, b)
	a = m.M
	c = W
	goto b
aw:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if cS&64 != 0 {
		c = B
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = cT + 1
	c = B
	goto b
V:
	c = b
	goto b
W:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if cZ&64 != 0 {
		c = C
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c0 + 1
	c = C
	goto b
X:
	k = c
	goto k
Y:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if c7&64 != 0 {
		k = D
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = c8 + 1
	k = D
	goto k
Z:
	Fn28045(m, c)
	a = m.M
	k = Y
	goto k
aa:
	d = k
	goto l
ab:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if df&64 != 0 {
		d = E
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = dg + 1
	d = E
	goto l
ac:
	Fn28045(m, k)
	a = m.M
	d = Z
	goto l
ad:
	return d
w:
	Fn9443(m, d)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	s = bh
	goto c
ax:
	dt = *(*int32)(unsafe.Add(a, _consts[46]))
	be = *(*int32)(unsafe.Add(a, uint32(dt)+248))
	du = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ad = Fn11788(m, aa, ab, 8389068, 1, be+16, du)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf&64 != 0 {
		s = ad
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = dw - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		s = ad
		goto c
	}
	if bf&128 == 0 {
		bh = ad
		goto w
	}
	Fn28045(m, d)
	a = m.M
	return ad
ae:
	aa = d + 16
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dm = Fn28008(m, aa, 124, ab)
	a = m.M
	dn = Fn28008(m, aa, 38, ab)
	a = m.M
	if dm|dn != 0 {
		goto ax
	}
	ac = Fn11787(m, 9139771, 1, aa, ab)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bc&64 != 0 {
		s = ac
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = dp - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		s = ac
		goto c
	}
	if bc&128 == 0 {
		bh = ac
		goto w
	}
	Fn28045(m, d)
	a = m.M
	return ac
}
func Fn12852(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, bz, b, bA, x, bB, bC, bD, bE, bF, bG, bH, bI, I, bJ, bK int32
	var bL, bM, au, bN, bO, av, aw, bP, bQ, bR, e, bS, bT, bU, J, K int32
	var ax, L, ay, az, aA, aB, aC, bV, s, bW, bX, c, bY, y, bZ, b0 int32
	var b1, b2, b3, b4, b5, g, b6, N, b7, z, b8, b9, ca, cb, cc, cd int32
	var ce, d, O, P, cf, Q, cg, ch, A, R, S, T, U, V, aD, ci int32
	var aE, t, aF, aG, cj, aH, aI, l, aJ, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, W, aK, X, aL, cw, cx, cy, aM, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, cK, aN, aO, n, aP, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, Y, aQ, Z, aR, cX, cY, cZ int32
	var aS, c0, c1, c2, c3, B, aT, c4, aU, f, C, aV, c5, aW, aa, c6 int32
	var u, c7, c8, aX, ab, D, ac, aY, ad, aZ, c9, E, da, db, ae, a0 int32
	var o, dc, af, ag, a1, ah, dd, de, df, dg, dh, ai, di, dj, i, aj int32
	var a2, dk, a3, a4, a5, a6, dl, dm, dn, do, dp, dq, dr, ds, a7, a8 int32
	var p, a9, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, ak, ba int32
	var al, bb, dF, dG, dH, bc, dI, dJ, q, bd, dK, v, dL, j, be, bf int32
	var bg, bh, am, bi, dM, F, bj, dN, dO, bk, dP, dQ, dR, dS, bl, dT int32
	var dU, bm, G, dV, dW, dX, H, dY, dZ, d0, an, ao, d1, d2, ap, bn int32
	var d3, bo, aq, bp, d4, d5, d6, bq, d7, d8, br, d9, ea, eb, ec, bs int32
	var ed, ee, w, ef, eg, eh, ei, bt, bu, r, bv, ej, ek, el, em, en int32
	var eo, ep, eq, er, es, et, eu, ar, bw, as, bx, ev, ew, ex, by, ey int32
	var ez, eA, eB int32
	var k, at int64
	h = 0
	bz = *(*int32)(unsafe.Add(a, _consts[49]))
	b = m.T0[bz].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if b == 0 {
		goto t
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bI
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ
	if I == -1 {
		goto u
	}
	au = I
v:
	if au == 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bN != 0 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bO != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if av == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw == 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bP != 5 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = *(*int32)(unsafe.Add(a, _consts[49]))
	e = m.T0[bR].(func(*base.Module, int32) int32)(m, bQ<<2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if e != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	G = 0
	Fn12269(m, G, G, G, 14, G)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[dW].(func(*base.Module, int32))(m, b)
	a = m.M
	dX = m.ExcPending
	if dX == 0 {
		return 0
	}
a:
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	x = 0
	Fn12269(m, x, x, x, 14, x)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	return 0
j:
	ef = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[ef].(func(*base.Module, int32))(m, e)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[eh].(func(*base.Module, int32))(m, g)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if w <= 0 {
		goto k
	}
	bt = w & 3
	bu = 0
	if 4 <= uint32(w) {
		goto x
	}
	bw = bu
y:
	as = c + bw<<2
	bx = bt
z:
	ev = *(*int32)(unsafe.Add(a, uint32(as)))
	ew = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[ew].(func(*base.Module, int32))(m, ev)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	by = bx - 1
	if by != 0 {
		as = as + 4
		bx = by
		goto z
	}
k:
	ey = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[ey].(func(*base.Module, int32))(m, c)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[eA].(func(*base.Module, int32))(m, b)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	return 0
f:
	w = f
	goto j
b:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = at
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = at
	return b
l:
	ed = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[ed].(func(*base.Module, int32))(m, bs)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bn != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	eb = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[eb].(func(*base.Module, int32))(m, e)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bs = g
	goto l
h:
	d1 = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[d1].(func(*base.Module, int32))(m, an)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ap = ao
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	H = 0
	Fn12269(m, H, H, H, 14, H)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[dZ].(func(*base.Module, int32))(m, b)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	return 0
u:
	bK = Fn12858(m, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK < 0 {
		goto C
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	au = bM
	goto v
w:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < bT {
		goto D
	}
	s = h
E:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bX = *(*int32)(unsafe.Add(a, _consts[49]))
	c = m.T0[bX].(func(*base.Module, int32) int32)(m, bW<<2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if c == 0 {
		goto F
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b5 = *(*int32)(unsafe.Add(a, _consts[49]))
	g = m.T0[b5].(func(*base.Module, int32) int32)(m, b4<<2)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if g != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	z = 0
	Fn12269(m, z, z, z, 14, z)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[b9].(func(*base.Module, int32))(m, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cb].(func(*base.Module, int32))(m, e)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cd].(func(*base.Module, int32))(m, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	return 0
D:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = bU
	K = e
	ax = h
	L = h
H:
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if ay != 0 {
		goto I
	}
	az = -1
J:
	*(*int32)(unsafe.Add(a, uint32(K))) = az
	aA = 4
	aB = L + base.B2i32(ay != 0)
	aC = ax + 1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aC < bV {
		J = J + aA
		K = K + aA
		ax = aC
		L = aB
		goto H
	}
	s = aB
	goto E
I:
	az = L
	goto J
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	y = 0
	Fn12269(m, y, y, y, 14, y)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[b0].(func(*base.Module, int32))(m, e)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[b2].(func(*base.Module, int32))(m, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	return 0
m:
	aV = s + 1
	c5 = base.I32_div_u_s(int32(-1), C)
	if uint32(int32(uint32(c5)>>2)) < uint32(aV) {
		goto f
	}
	aW = aV * C
	if 1000000000 < uint32(aW) {
		goto f
	}
	aa = aW << 2
	c6 = *(*int32)(unsafe.Add(a, _consts[49]))
	u = m.T0[c6].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	if aa != 0 {
		goto K
	}
L:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < c8 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bm != 0 {
		an = bm
		ao = h
		goto h
	}
	ap = h
	goto g
N:
	d = N
	O = h
O:
	P = O << 2
	cf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P+cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if cg != 5 {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ch != 2 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if 0 < d {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(g+P))) = d
	aG = Fn12689(m, A)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+d<<2))) = aG
	if aG != 0 {
		goto R
	}
	if d <= 0 {
		goto o
	}
	aH = d & 3
	aI = 0
	if 4 <= uint32(d) {
		goto S
	}
	aK = aI
T:
	X = c + aK<<2
	aL = aH
U:
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	cx = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cx].(func(*base.Module, int32))(m, cw)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aM = aL - 1
	if aM != 0 {
		X = X + 4
		aL = aM
		goto U
	}
o:
	cz = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cz].(func(*base.Module, int32))(m, g)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cB].(func(*base.Module, int32))(m, c)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cD].(func(*base.Module, int32))(m, e)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cF].(func(*base.Module, int32))(m, b)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	return 0
G:
	N = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N < b7 {
		goto N
	}
	f = N
	C = 1
	goto m
V:
	aU = B + 1
	if aU == 0 {
		w = -1
		goto j
	}
	f = B
	C = aU
	goto m
p:
	aT = O + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aT < c4 {
		d = B
		O = aT
		goto O
	}
	goto V
R:
	B = d + 1
	goto p
n:
	cH = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cH].(func(*base.Module, int32))(m, e)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cJ].(func(*base.Module, int32))(m, g)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if d <= 0 {
		goto q
	}
	aN = d & 3
	aO = 0
	if 4 <= uint32(d) {
		goto W
	}
	aQ = aO
X:
	Z = c + aQ<<2
	aR = aN
Y:
	cX = *(*int32)(unsafe.Add(a, uint32(Z)))
	cY = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cY].(func(*base.Module, int32))(m, cX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aS = aR - 1
	if aS != 0 {
		Z = Z + 4
		aR = aS
		goto Y
	}
q:
	c0 = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[c0].(func(*base.Module, int32))(m, c)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[c2].(func(*base.Module, int32))(m, b)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	return 0
P:
	R = c
	S = 0
Z:
	T = *(*int32)(unsafe.Add(a, uint32(R)))
	if T == A {
		goto aa
	}
	if T == 0 {
		goto ab
	}
	if A == 0 {
		goto ac
	}
	U = T
	V = A
ad:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aD != ci {
		goto ae
	}
	aE = 1
	if aD != 0 {
		U = U + aE
		V = V + aE
		goto ad
	}
	t = 1
c:
	if t != 0 {
		goto af
	}
	aF = S + 1
	if d != aF {
		R = R + 4
		S = aF
		goto Z
	}
	goto Q
aa:
	t = 1
	goto c
ab:
	t = 0
	goto c
ac:
	t = 0
	goto c
ae:
	t = 0
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(g+P))) = S
	B = d
	goto p
S:
	l = c
	aJ = aI
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(l)))
	cl = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cl].(func(*base.Module, int32))(m, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l+4)))
	co = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[co].(func(*base.Module, int32))(m, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l+8)))
	cr = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cr].(func(*base.Module, int32))(m, cq)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l+12)))
	cu = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cu].(func(*base.Module, int32))(m, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	W = aJ + 4
	if d&2147483644 != W {
		l = l + 16
		aJ = W
		goto ag
	}
	if aH == 0 {
		goto o
	}
	aK = W
	goto T
W:
	n = c
	aP = aO
ah:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	cM = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cM].(func(*base.Module, int32))(m, cL)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(n+4)))
	cP = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cP].(func(*base.Module, int32))(m, cO)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cS = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cS].(func(*base.Module, int32))(m, cR)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n+12)))
	cV = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[cV].(func(*base.Module, int32))(m, cU)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Y = aP + 4
	if d&2147483644 != Y {
		n = n + 16
		aP = Y
		goto ah
	}
	if aN == 0 {
		goto q
	}
	aQ = Y
	goto X
K:
	base.MemoryFill(m, u, int32(0), aa)
	goto L
M:
	aX = f * s
	ab = aX << 2
	D = h
	ac = h
ai:
	aY = ac << 2
	ad = *(*int32)(unsafe.Add(a, uint32(e+aY)))
	if ad == -1 {
		j = D
		goto i
	}
	aZ = u + ad*C<<2
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c9+aY)))
	da = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = da
	db = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if db <= 0 {
		j = D
		goto i
	}
	ae = 4
	a0 = 0
	o = D
aj:
	dc = *(*int32)(unsafe.Add(a, uint32(E)+28))
	af = dc + ae
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag < 0 {
		q = o
		goto d
	}
	a1 = af - 4
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	if ah == 0 {
		q = o
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ah)))
	de = *(*int32)(unsafe.Add(a, uint32(g+dd<<2)))
	df = *(*int32)(unsafe.Add(a, uint32(ah)+60))
	if df == 0 {
		i = o
		aj = ag
		goto r
	}
	if o != 0 {
		i = o
		aj = ag
		goto r
	}
	if f == 0 {
		goto e
	}
	dg = base.I32_div_u_s(int32(-1), f)
	if uint32(int32(uint32(dg)>>2)) < uint32(s) {
		goto e
	}
	if 1000000000 < uint32(aX) {
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, _consts[49]))
	ai = m.T0[dh].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if ai == 0 {
		goto e
	}
	if ab != 0 {
		goto ak
	}
al:
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	i = ai
	aj = dj
r:
	a2 = 2
	dk = *(*int32)(unsafe.Add(a, uint32(e+aj<<(uint(a2)%32))))
	a3 = dk + 1
	a4 = de << (uint(a2) % 32)
	a5 = aZ + a4 + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = a3
	if i == 0 {
		goto an
	}
	dI = *(*int32)(unsafe.Add(a, uint32(a1)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+60))
	*(*int32)(unsafe.Add(a, uint32(i+f*ad<<2+a4))) = dJ
	q = i
d:
	bd = a0 + 1
	dK = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if bd < dK {
		ae = ae + 20
		a0 = bd
		o = q
		goto aj
	}
	j = q
i:
	be = ac + 1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if be < bf {
		D = j
		ac = be
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg == 0 {
		ap = j
		goto g
	}
	if bf <= 0 {
		an = bg
		ao = j
		goto h
	}
	bh = 0
	am = bh
	bi = bh
ao:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(dM+am)))
	if F != 0 {
		goto ap
	}
aq:
	bl = bi + 1
	dT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bl < dT {
		am = am + 4
		bi = bl
		goto ao
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = dU
	ao = j
	goto h
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	v = 0
	Fn12269(m, v, v, v, 14, v)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	j = v
	goto i
e:
	goto ar
ak:
	base.MemoryFill(m, ai, int32(0), ab)
	goto al
am:
	if a3 == a6 {
		q = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if i != 0 {
		goto as
	}
at:
	dn = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[dn].(func(*base.Module, int32))(m, u)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[dp].(func(*base.Module, int32))(m, e)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[dr].(func(*base.Module, int32))(m, g)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if f <= 0 {
		goto s
	}
	a7 = f & 3
	a8 = 0
	if 4 <= uint32(f) {
		goto au
	}
	ba = a8
av:
	al = c + ba<<2
	bb = a7
aw:
	dF = *(*int32)(unsafe.Add(a, uint32(al)))
	dG = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[dG].(func(*base.Module, int32))(m, dF)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bc = bb - 1
	if bc != 0 {
		al = al + 4
		bb = bc
		goto aw
	}
s:
	bs = c
	goto l
as:
	dl = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[dl].(func(*base.Module, int32))(m, i)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto at
au:
	p = c
	a9 = a8
ax:
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	du = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[du].(func(*base.Module, int32))(m, dt)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(p+4)))
	dx = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[dx].(func(*base.Module, int32))(m, dw)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	dA = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[dA].(func(*base.Module, int32))(m, dz)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(p+12)))
	dD = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[dD].(func(*base.Module, int32))(m, dC)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	ak = a9 + 4
	if f&2147483644 != ak {
		p = p + 16
		a9 = ak
		goto ax
	}
	if a7 == 0 {
		goto s
	}
	ba = ak
	goto av
an:
	q = 0
	goto d
ap:
	bj = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if bj != 0 {
		goto ay
	}
az:
	bk = *(*int32)(unsafe.Add(a, uint32(F)+40))
	if bk != 0 {
		goto aA
	}
aB:
	dR = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[dR].(func(*base.Module, int32))(m, F)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto aq
ay:
	dN = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[dN].(func(*base.Module, int32))(m, bj)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto az
aA:
	dP = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[dP].(func(*base.Module, int32))(m, bk)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto aB
A:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < d3 {
		goto aC
	}
	br = bn
aD:
	d9 = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[d9].(func(*base.Module, int32))(m, br)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto B
aC:
	bo = 0
	aq = bo
	bp = bo
aE:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+aq)))
	Fn12859(m, d5)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bq = bp + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bq < d7 {
		aq = aq + 4
		bp = bq
		goto aE
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	br = d8
	goto aD
x:
	r = c
	bv = bu
aF:
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	ek = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[ek].(func(*base.Module, int32))(m, ej)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(r+4)))
	en = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[en].(func(*base.Module, int32))(m, em)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(r+8)))
	eq = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[eq].(func(*base.Module, int32))(m, ep)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(r+12)))
	et = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[et].(func(*base.Module, int32))(m, es)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ar = bv + 4
	if w&2147483644 != ar {
		r = r + 16
		bv = ar
		goto aF
	}
	if bt == 0 {
		goto k
	}
	bw = ar
	goto y
}
func Fn13367(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, cD, c, b, aC, aD, aE, aa, v, y, aF, cE, cF, aG, cG, cH int32
	var z, aH, ab, aI, aJ, aK, p, aL, aM, A, aN, cI, B, aO, aP, cJ int32
	var cK, cL, cM, ac, ad, aQ, C, D, q, h, ae, aR, aS, i, aT, E int32
	var aU, F, aV, aW, aX, aY, cN, cO, j, aZ, a0, af, a1, cP, cQ, a2 int32
	var a3, G, a4, f, d, cR, H, g, a5, a6, ag, I, a7, k, a8, J int32
	var a9, K, ba, bb, bc, bd, cS, cT, l, be, bf, ah, bg, cU, cV, bh int32
	var bi, L, r, cW, bj, bk, ai, cX, bl, bm, bn, cY, bo, cZ, c0, bp int32
	var bq, br, bs, bt, c1, bu, n, bv, N, bw, O, bx, by, bz, bA, c2 int32
	var c3, o, bB, bC, aj, bD, c4, c5, bE, bF, P, bG, bH, c6, bI, ak int32
	var c7, Q, bJ, c8, s, bK, bL, R, c9, da, db, al, am, an, bM, bN int32
	var S, bO, bP, ao, dc, ap, dd, T, bQ, bR, de, df, dg, aq, dh, bS int32
	var di, dj, ar, bT, bU, bV, as, at, U, bW, V, bX, dk, dl, dm, dn int32
	var do, au, t, bY, av, bZ, aw, b0, ax, b1, ay, b2, dp, dq, b3, b4 int32
	var b5, dr, ds, e, b6, b7, dt, b8, du, b9, dv, ca, dw, cb, dx, cc int32
	var dy, cd, dz, ce, dA, cf, dB, cg, dC, ch, dD, ci, dE, cj, dF, dG int32
	var W, ck, w, cl, cm, az, dH, cn, co, cp, u, cq, x, aA, cr, cs int32
	var ct, cu, cv, cw, cx, aB, cy, cz, X, cA, cB, cC int32
	var Y int64
	_ = cI
	Z = 0
	cD = m.G0
	c = cD - 32
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = 2461016260608
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = -1
	aa = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if Z < aa {
		goto l
	}
	aI = Z
	aJ = aE
m:
	aK = aI
	p = aJ
n:
	aL = 1
	aM = aK + aL
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = aM
	A = 2
	aN = p + aL
	cI = base.B2i32(p < A)
	if p < A {
		goto o
	}
	B = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0+2908+aM<<(uint(A)%32)))) = B
	aO = B << 2
	aP = 1
	*(*uint16)(unsafe.Add(a, uint32(b+aO))) = uint16(aP)
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(B+(l0+5208)))) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))) = cK - aP
	if aD != 0 {
		goto q
	}
r:
	if p < A {
		goto s
	}
	ac = p
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	if ad < 2 {
		aK = ad
		p = ac
		goto n
	}
	aQ = ad
	C = ac
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C
	D = l0 + 5208
	q = l0 + 2908
	h = int32(uint32(aQ) >> 1)
v:
	ae = *(*int32)(unsafe.Add(a, uint32(q+h<<2)))
	aR = h << 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	if aS < aR {
		G = h
		goto a
	}
	i = aR
	aT = aS
	E = h
w:
	if aT <= i {
		j = i
		goto b
	}
	aU = i | 1
	F = 2
	aV = *(*int32)(unsafe.Add(a, uint32(q+aU<<(uint(F)%32))))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b+aV<<(uint(F)%32)))))
	aX = *(*int32)(unsafe.Add(a, uint32(q+i<<(uint(F)%32))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b+aX<<(uint(F)%32)))))
	if uint32(aY) <= uint32(aW) {
		goto x
	}
y:
	j = aU
b:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b+ae<<2))))
	a0 = 2
	af = *(*int32)(unsafe.Add(a, uint32(q+j<<(uint(a0)%32))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b+af<<(uint(a0)%32)))))
	if uint32(aZ) < uint32(a1) {
		goto z
	}
	if aZ != a1 {
		goto h
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(D+ae))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(af+D))))
	if uint32(cQ) < uint32(cP) {
		goto h
	}
	G = E
a:
	*(*int32)(unsafe.Add(a, uint32(q+G<<2))) = ae
	a4 = 1
	if a4 < h {
		h = h - a4
		goto v
	}
	f = l0 + 5208
	d = l0 + 2908
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	H = cR
	g = aa
A:
	a5 = 1
	a6 = H - a5
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = a6
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	I = *(*int32)(unsafe.Add(a, uint32(d+H<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = I
	if H < 3 {
		L = a5
		goto c
	}
	a7 = 2
	k = a7
	a8 = a6
	J = 1
B:
	if a8 <= k {
		l = k
		goto d
	}
	a9 = k | 1
	K = 2
	ba = *(*int32)(unsafe.Add(a, uint32(d+a9<<(uint(K)%32))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b+ba<<(uint(K)%32)))))
	bc = *(*int32)(unsafe.Add(a, uint32(d+k<<(uint(K)%32))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b+bc<<(uint(K)%32)))))
	if uint32(bd) <= uint32(bb) {
		goto C
	}
D:
	l = a9
d:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b+I<<(uint(a7)%32)))))
	bf = 2
	ah = *(*int32)(unsafe.Add(a, uint32(d+l<<(uint(bf)%32))))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b+ah<<(uint(bf)%32)))))
	if uint32(be) < uint32(bg) {
		goto E
	}
	if be != bg {
		goto i
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(f+I))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(ah+f))))
	if uint32(cV) < uint32(cU) {
		goto i
	}
	L = J
c:
	r = 2
	*(*int32)(unsafe.Add(a, uint32(d+L<<(uint(r)%32)))) = I
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	bj = 1
	bk = cW - bj
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = bk
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(d+bk<<(uint(r)%32)))) = ag
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	bl = cX - bj
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = bl
	*(*int32)(unsafe.Add(a, uint32(d+bl<<(uint(r)%32)))) = ai
	bm = b + g<<(uint(r)%32)
	bn = b + ai<<(uint(r)%32)
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	bo = b + ag<<(uint(r)%32)
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	c0 = cY + cZ
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(c0)
	bp = f + g
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f+ag))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ai+f))))
	if uint32(br) < uint32(bq) {
		goto F
	}
	bs = br
G:
	bt = 1
	c1 = bs + bt
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(c1)
	*(*uint16)(unsafe.Add(a, uint32(bn)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(bo)+2)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+2912)) = g
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	if bu < 2 {
		P = bt
		goto e
	}
	n = 2
	bv = bu
	N = 1
H:
	if bv <= n {
		o = n
		goto f
	}
	bw = n | 1
	O = 2
	bx = *(*int32)(unsafe.Add(a, uint32(d+bw<<(uint(O)%32))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b+bx<<(uint(O)%32)))))
	bz = *(*int32)(unsafe.Add(a, uint32(d+n<<(uint(O)%32))))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(b+bz<<(uint(O)%32)))))
	if uint32(bA) <= uint32(by) {
		goto I
	}
J:
	o = bw
f:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	bC = 2
	aj = *(*int32)(unsafe.Add(a, uint32(d+o<<(uint(bC)%32))))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(b+aj<<(uint(bC)%32)))))
	if uint32(bB) < uint32(bD) {
		goto K
	}
	if bB != bD {
		goto j
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+f))))
	if uint32(c5) < uint32(c4) {
		goto j
	}
	P = N
e:
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(d+P<<2))) = g
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	if bG < bH {
		H = bH
		g = g + bG
		goto A
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	bI = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53]))) = bI
	ak = 2
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+2912))
	*(*int32)(unsafe.Add(a, uint32(d+bI<<(uint(ak)%32)))) = c7
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	s = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2900)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+2892)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+2884)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+2876)) = Y
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	da = *(*int32)(unsafe.Add(a, uint32(d+c9<<(uint(ak)%32))))
	db = 0
	*(*uint16)(unsafe.Add(a, uint32(R+da<<(uint(ak)%32))+2)) = uint16(db)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	if 571 < al {
		goto g
	}
	am = l0 + 2876
	an = al<<2 + l0 + 2912
	bM = 0
	bN = al - 572
L:
	S = *(*int32)(unsafe.Add(a, uint32(an)))
	bO = 2
	bP = S << (uint(bO) % 32)
	ao = R + bP
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+2)))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(R+dc<<(uint(bO)%32))+2)))
	dd = base.B2i32(s <= ap)
	if s <= ap {
		goto M
	}
	T = ap + 1
N:
	*(*uint16)(unsafe.Add(a, uint32(ao)+2)) = uint16(T)
	if bL < S {
		goto k
	}
	bQ = 1
	bR = am + T<<(uint(bQ)%32)
	de = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	df = de + bQ
	*(*uint16)(unsafe.Add(a, uint32(bR))) = uint16(df)
	if bK <= S {
		goto O
	}
	aq = 0
P:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))) = dh + bS*(aq+T)
	if bJ == 0 {
		goto k
	}
	di = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(bJ+bP)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = di + (aq+dj)*bS
k:
	ar = bM + dd
	bT = bN + 1
	if bT != 0 {
		an = an + 4
		bM = ar
		bN = bT
		goto L
	}
	if ar == 0 {
		goto g
	}
	bU = s << 1
	bV = am + bU
	as = ar
Q:
	at = l0 + bU + 2878
R:
	U = at - 2
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(at-4))))
	if bW == 0 {
		at = U
		goto R
	}
	V = 2
	bX = 1
	dk = bW - bX
	*(*uint16)(unsafe.Add(a, uint32(U-V))) = uint16(dk)
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	dm = dl + V
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(dm)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	do = dn - bX
	*(*uint16)(unsafe.Add(a, uint32(bV))) = uint16(do)
	if V < as {
		as = as - V
		goto Q
	}
	if s == 0 {
		goto g
	}
	au = 573
	t = s
S:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(am+t<<1))))
	if bY != 0 {
		goto T
	}
	b4 = au
U:
	b5 = t - 1
	if b5 != 0 {
		au = b4
		t = b5
		goto S
	}
g:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2878))))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2876)))
	e = 1
	b6 = ds << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(b6)
	b7 = (dr + b6) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(b7)
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2880))))
	b8 = (b7 + dt) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(b8)
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2882))))
	b9 = (b8 + du) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(b9)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2884))))
	ca = (b9 + dv) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(ca)
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2886))))
	cb = (ca + dw) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(cb)
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2888))))
	cc = (cb + dx) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(cc)
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2890))))
	cd = (cc + dy) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(cd)
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2892))))
	ce = (cd + dz) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(ce)
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2894))))
	cf = (ce + dA) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(cf)
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2896))))
	cg = (cf + dB) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(cg)
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2898))))
	ch = (cg + dC) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ch)
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2900))))
	ci = (dD + ch) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(ci)
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2902))))
	cj = (dE + ci) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(cj)
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(l0+2904))))
	dG = (cj + dF) << (uint(e) % 32)
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(dG)
	if 0 <= C {
		goto V
	}
W:
	return
l:
	v = Z
	y = b
	aF = aE
X:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if cE != 0 {
		goto Y
	}
	cH = 0
	*(*uint16)(unsafe.Add(a, uint32(y+2))) = uint16(cH)
	z = aF
Z:
	aH = v + 1
	if aa != aH {
		v = aH
		y = y + 4
		aF = z
		goto X
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	if 1 < ab {
		aQ = ab
		C = z
		goto u
	}
	aI = ab
	aJ = z
	goto m
Y:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	aG = cF + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51]))) = aG
	*(*int32)(unsafe.Add(a, uint32(l0+2908+aG<<2))) = v
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(v+(l0+5208)))) = uint8(cG)
	z = v
	goto Z
o:
	B = aN
	goto p
q:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(aD+aO)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54]))) = cL - cM
	goto r
s:
	ac = aN
	goto t
aa:
	G = j
	goto a
x:
	if aW != aY {
		j = i
		goto b
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(D+aV))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(D+aX))))
	if uint32(cO) < uint32(cN) {
		j = i
		goto b
	}
	goto y
z:
	G = E
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(q+E<<2))) = af
	a2 = j << 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	if a2 <= a3 {
		i = a2
		aT = a3
		E = j
		goto w
	}
	goto aa
ab:
	L = l
	goto c
C:
	if bb != bd {
		l = k
		goto d
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(f+ba))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(f+bc))))
	if uint32(cT) < uint32(cS) {
		l = k
		goto d
	}
	goto D
E:
	L = J
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(d+J<<2))) = ah
	bh = l << 1
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	if bh <= bi {
		k = bh
		a8 = bi
		J = l
		goto B
	}
	goto ab
F:
	bs = bq
	goto G
ac:
	P = o
	goto e
I:
	if by != bA {
		o = n
		goto f
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bx))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bz))))
	if uint32(c3) < uint32(c2) {
		o = n
		goto f
	}
	goto J
K:
	P = N
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(d+N<<2))) = aj
	bE = o << 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	if bE <= bF {
		n = bE
		bv = bF
		N = o
		goto H
	}
	goto ac
M:
	T = s
	goto N
O:
	dg = *(*int32)(unsafe.Add(a, uint32(c8+(S-bK)<<2)))
	aq = dg
	goto P
T:
	av = au
	bZ = bY
ad:
	aw = l0 + 2904 + av<<2
	b0 = av
ae:
	ax = b0 - 1
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bL < b1 {
		aw = aw - 4
		b0 = ax
		goto ae
	}
	ay = R + b1<<2
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+2)))
	if b2 != t {
		goto af
	}
ag:
	b3 = bZ - 1
	if b3 != 0 {
		av = ax
		bZ = b3
		goto ad
	}
	b4 = ax
	goto U
af:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52]))) = dp + dq*(t-b2)
	*(*uint16)(unsafe.Add(a, uint32(ay)+2)) = uint16(t)
	goto ag
V:
	W = 0
ah:
	ck = b + W<<2
	w = int32(*(*uint16)(unsafe.Add(a, uint32(ck)+2)))
	if w != 0 {
		goto ai
	}
aj:
	if W != C {
		W = W + 1
		goto ah
	}
	goto W
ai:
	cl = 1
	cm = c + w<<(uint(cl)%32)
	az = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	dH = az + cl
	*(*uint16)(unsafe.Add(a, uint32(cm))) = uint16(dH)
	cn = w & 3
	co = 0
	if 4 <= uint32(w) {
		goto ak
	}
	cw = az
	cx = co
al:
	aB = cw
	cy = cx
	cz = cn
am:
	X = 1
	cA = cy | aB&X
	cB = cz - X
	if cB != 0 {
		aB = int32(uint32(aB) >> (uint(X) % 32))
		cy = cA << (uint(X) % 32)
		cz = cB
		goto am
	}
	cC = cA
an:
	*(*uint16)(unsafe.Add(a, uint32(ck))) = uint16(cC)
	goto aj
ak:
	cp = w & 65532
	u = az
	cq = co
ao:
	x = 1
	aA = 2
	cr = int32(uint32(u)>>3)&x | (int32(uint32(u)>>(uint(aA)%32))&x|(u&aA|(cq|u&x)<<(uint(aA)%32)))<<(uint(x)%32)
	cs = cr << (uint(x) % 32)
	ct = 4
	cu = int32(uint32(u) >> (uint(ct) % 32))
	cv = cp - ct
	if cv != 0 {
		cp = cv
		u = cu
		cq = cs
		goto ao
	}
	if cn == 0 {
		cC = cr
		goto an
	}
	cw = cu
	cx = cs
	goto al
}
func Fn14084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aX, b, F, G, aY, aZ, H, l, a0, a1, I, a2, u, v, a3, a4 int32
	var a5, J, a6, a7, a8, a9, ba, w, bb, bc, bd, K, be, bf, bg, L int32
	var bh, bi, bj, bk, bl, bm, bn, bo, N, bp, O, bq, br, bs, P, bt int32
	var x, Q, bu, bv, bw, bx, by, R, bz, r, S, bA, bB, T, bC, bD int32
	var U, bE, V, bF, bG, bH, bI, bJ, bK, y, bL, W, bM, bN, X, bO int32
	var bP, bQ, bR, Y, bS, bT, bU, bV, bW, bX, bY, z, bZ, b0, k, p int32
	var Z, A, b1, q, b2, aa, b3, b4, ab, b5, d, b6, b7, b8, ac, b9 int32
	var c, ca, cb, cc, ad, cd, e, ce, cf, cg, B, ch, ci, cj, ck, cl int32
	var cm, ae, cn, co, cp, n, cq, cr, cs, af, ct, s, cu, ag, cv, cw int32
	var ah, cx, cy, cz, cA, cB, cC, ai, cD, cE, cF, aj, ak, cG, cH, cI int32
	var cJ, cK, o, cL, cM, cN, t, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, al, c0, c1, c2, c3, c4, C, am, c5, c6, an, c7, c8 int32
	var c9, da, db, dc, ao, dd, de, df, ap, dg, aq, dh, di, dj, ar, dk int32
	var as, dl, dm, at, dn, au, do, dp, dq, dr, av, ds, dt, du, dv, dw int32
	var dx, dy, dz, aw, dA, dB, dC, dD, dE, dF, dG, dH, ax, dI, dJ, ay int32
	var dK, az, aA, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, aB, dV, dW int32
	var dX, dY, dZ, d0, aC, d1, d2, d3, aD, d4, d5, d6, D, aE, d7, d8 int32
	var aF, E, d9, ea, aG, eb, aH, ec, ed, ee, aI, ef, eg, eh, ei, ej int32
	var aJ, aK, aL, g, h, i, ek, el, em, f int32
	var j, aM, aN, aO, aP, aQ, aR, aS, en, aT, eo, aU, aV, aW, ep, eq int64
	var er, es int64
	aX = m.G0
	b = aX - 112
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+116))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+40)))
	if aZ&8 != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H < 772 {
		goto f
	}
	if H == 65536 {
		goto f
	}
	l = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = Fn13449(m, l0)
	a = m.M
	I = a1 & 255
	if uint32(I) <= 14 {
		goto o
	}
	u = l
p:
	v = Fn15178(m, u)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if v <= 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	if a7 != 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if a8 != 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	L = a9
r:
	bh = Fn13658(m, l0, L)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		f = l
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = Fn16360(m, bk, b+12, 4, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl <= 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+752)) = bq
	j = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	aM = 56
	aN = 65280
	aO = 40
	aP = 16711680
	aQ = 24
	aR = 4278190080
	aS = 8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j<<(uint(aM)%64) | j&aN<<(uint(aO)%64) | (j&aP<<(uint(aQ)%64) | j&aR<<(uint(aS)%64)) | (int64(uint64(j)>>(uint(aS)%64))&aR | int64(uint64(j)>>(uint(aQ)%64))&aP | (int64(uint64(j)>>(uint(aO)%64))&aN | int64(uint64(j)>>(uint(aM)%64))))
	br = Fn13742(m, l0, u, l0+1208, 23328760, 10, b+16, 8, O+72, v)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		f = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = v
	en = Fn16118(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(P)+696)) = en
	x = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	aT = *(*int64)(unsafe.Add(a, uint32(x)+696))
	eo = *(*int64)(unsafe.Add(a, uint32(x)+688))
	aU = aT + eo
	if uint64(aU) < uint64(aT) {
		goto t
	}
	aV = aU
u:
	*(*int64)(unsafe.Add(a, uint32(x)+704)) = aV
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	if bu != 0 {
		goto v
	}
	U = Q
w:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(U)+756)) = bE
f:
	V = *(*int32)(unsafe.Add(a, uint32(F)+636))
	if V == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+644))
	bH = m.T0[V].(func(*base.Module, int32, int32) int32)(m, bF, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4604, 8484808)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	y = 0
	Fn13998(m, l0, 80, 786691, y, y)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	f = y
c:
	m.G0 = b + 112
	return f
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(a0+I<<2)+840))
	u = a2
	goto p
a:
	return 0
q:
	Fn15026(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4536, 8484808)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	J = 0
	Fn13998(m, l0, 80, 786691, J, J)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	f = l
	goto c
h:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	w = Fn13656(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if w == 0 {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13655(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = w
	L = w
	goto r
x:
	Fn15026(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4550, 8484808)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	K = 0
	Fn13998(m, l0, 80, 524308, K, K)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	f = l
	goto c
s:
	Fn15026(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4565, 8484808)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	N = 0
	Fn13998(m, l0, 80, 786691, N, N)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	f = l
	goto c
t:
	aV = -1
	goto u
v:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+760))
	Fn15908(m, bv, 8979249, 4591)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+912))
	R = Fn15922(m, bx, by, 8979249, 4592)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(r)+760)) = R
	if R != 0 {
		bD = *(*int32)(unsafe.Add(a, uint32(l0)+912))
		*(*int32)(unsafe.Add(a, uint32(r)+764)) = bD
		U = r
		goto w
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(r)+764)) = S
	Fn15026(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4595, 8484808)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	T = 0
	Fn13998(m, l0, 80, 524303, T, T)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	f = S
	goto c
i:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(W)+116))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+40)))
	if bN&8 != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X < 772 {
		goto e
	}
	if X == 65536 {
		goto e
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	if aW&16384 == 0 {
		goto y
	}
z:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bQ = Fn14087(m, l0, l1, bP, b+16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bS = *(*int32)(unsafe.Add(a, uint32(Y)+584))
	bT = Fn15951(m, l1, Y+588, bS)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto B
	}
C:
	Fn15026(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4492, 8485000)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	z = 0
	Fn13998(m, l0, 80, 786691, z, z)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	f = z
	goto c
d:
	Fn15908(m, h, 8979249, 4474)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn15126(m, i)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	Fn13724(m, g)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	f = 0
	goto c
j:
	aL = 0
	g = A
	h = aL
	i = aL
	goto d
D:
	Fn15908(m, d, 8979249, 4474)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	Fn15126(m, c)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	Fn13724(m, e)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55]))) = ej + 1
	es = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = es + 1
	aJ = 2
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+2136))
	if aK <= 0 {
		f = aJ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2136)) = aK - 1
	f = aJ
	goto c
E:
	Fn15026(m)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4468, 8484771)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aI = 0
	Fn13998(m, l0, 80, 786691, aI, aI)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	g = e
	h = d
	i = c
	goto d
k:
	D = 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(aE)+116))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+40)))
	if d8&8 != 0 {
		f = D
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF < 772 {
		f = D
		goto c
	}
	if aF == 65536 {
		f = D
		goto c
	}
	E = 0
	d9 = Fn13852(m, l0, l1, 8192, E, E)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		f = E
		goto c
	}
	aG = 1
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55]))) = eb + aG
	er = *(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[56]))) = er + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+2136))
	if 0 < aH {
		goto F
	}
G:
	Fn13579(m, l0, 2)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	f = aG
	goto c
e:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	A = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	q = Fn13459(m, b1, A)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if q < 65281 {
		goto H
	}
	aa = 0
I:
	if aa == 0 {
		goto J
	}
	d = Fn15905(m, q, 8979249, 4304)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if d == 0 {
		goto K
	}
	c = Fn15125(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if c == 0 {
		goto L
	}
	e = Fn13720(m, k)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if e == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	cj = Fn13459(m, ci, b+108)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	cp = *(*int32)(unsafe.Add(a, uint32(p)+672))
	n = Fn13461(m, 0, b+88, q, co, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if n == 0 {
		goto O
	}
	s = Fn13459(m, n, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if s <= q {
		goto P
	}
	ag = 0
Q:
	if ag == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	cz = Fn13459(m, n, b+108)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto S
	}
	Fn13655(m, n)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+368))
	if aj == 0 {
		goto T
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	c3 = m.T0[aj].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, Z, b+32, b+48, c, c2, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	C = c3
U:
	if C == 0 {
		goto V
	}
	if C < 0 {
		goto W
	}
	aq = Fn15166(m, c)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if 0 <= aq {
		as = aq
		goto l
	}
	Fn15026(m)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4403, 8484771)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ar = 0
	Fn13998(m, l0, 80, 786691, ar, ar)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	g = e
	h = d
	i = c
	goto d
y:
	if aW&16777216 != 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[57])))
	if bO == 0 {
		goto e
	}
	goto z
A:
	f = 0
	goto c
B:
	bV = Fn15939(m, l1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto k
	}
	goto C
H:
	aa = q
	goto I
J:
	Fn15026(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4301, 8484771)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ab = 0
	Fn13998(m, l0, 80, 786691, ab, ab)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto j
K:
	Fn15026(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4306, 8484771)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ac = 0
	Fn13998(m, l0, 80, 524303, ac, ac)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto j
L:
	Fn15026(m)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4312, 8484771)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ad = 0
	Fn13998(m, l0, 80, 524294, ad, ad)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	g = A
	h = d
	i = 0
	goto d
M:
	Fn15026(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4317, 8484771)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	B = 0
	Fn13998(m, l0, 80, 524308, B, B)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	g = B
	h = d
	i = c
	goto d
N:
	Fn15026(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4323, 8484771)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ae = 0
	Fn13998(m, l0, 80, 786691, ae, ae)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	g = e
	h = d
	i = c
	goto d
O:
	Fn15026(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4334, 8484771)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	af = 0
	Fn13998(m, l0, 80, 786691, af, af)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	g = e
	h = d
	i = c
	goto d
P:
	ag = s
	goto Q
R:
	Fn15026(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4341, 8484771)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ah = 0
	Fn13998(m, l0, 80, 786691, ah, ah)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn13655(m, n)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	g = e
	h = d
	i = c
	goto d
S:
	Fn15026(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4347, 8484771)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ai = 0
	Fn13998(m, l0, 80, 786691, ai, ai)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn13655(m, n)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	g = e
	h = d
	i = c
	goto d
m:
	Fn15908(m, d, 8979249, aD)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn15126(m, c)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	Fn13724(m, e)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto k
l:
	dl = Fn14087(m, l0, l1, b0, b+16)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		g = e
		h = d
		i = c
		goto d
	}
	at = b + 28
	if at == 0 {
		goto X
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(at))) = dn
	au = 1
Y:
	if au == 0 {
		goto b
	}
	do = Fn15951(m, l1, b+32, 16)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do == 0 {
		goto b
	}
	dq = Fn15951(m, l1, b+48, as)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		goto b
	}
	av = s + 32
	ds = Fn15935(m, l1, av, b+104)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds == 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dv = Fn15132(m, c, du, b+84, d, s)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv == 0 {
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dy = Fn15934(m, l1, dx, b+100)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aw != dA {
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dC = Fn15135(m, c, aw+dB, b+80)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC == 0 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dF = Fn15934(m, l1, dE, b+100)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if dF == 0 {
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dH != ax+dI {
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if av < dJ+ax {
		goto b
	}
	ay = b + 24
	if ay == 0 {
		goto Z
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(ay))) = dK
	az = 1
aa:
	if az == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dO = Fn13722(m, e, aA+dM, dN-aA)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO == 0 {
		goto b
	}
	dQ = Fn15935(m, l1, 64, b+96)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if dQ == 0 {
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dT = Fn13723(m, e, dS, b+76)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 64 < uint32(aB) {
		goto b
	}
	dV = Fn15934(m, l1, aB, b+92)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dX == dY {
		goto ab
	}
b:
	Fn15026(m)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4462, 8484771)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aC = 0
	Fn13998(m, l0, 80, 786691, aC, aC)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	g = e
	h = d
	i = c
	goto d
T:
	ak = *(*int32)(unsafe.Add(a, uint32(k)+364))
	if ak != 0 {
		goto ac
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(p)))
	cK = *(*int32)(unsafe.Add(a, uint32(p)+672))
	o = Fn15145(m, cJ, 9129575, cK)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if o == 0 {
		goto ad
	}
	if o == 0 {
		goto ae
	}
	cN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	t = cN
af:
	if t < 0 {
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	cP = Fn16360(m, cO, b+48, t, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP <= 0 {
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(k)+360))
	cS = Fn15137(m, c, o, cR+32, b+48)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if cS == 0 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(k)+360))
	cV = Fn13721(m, e, cU)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto ag
	}
g:
	Fn15124(m, o)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4425, 8484771)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	al = 0
	Fn13998(m, l0, 80, 786691, al, al)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	g = e
	h = d
	i = c
	goto d
ac:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = m.T0[ak].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, Z, b+32, b+48, c, cG, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	C = cH
	goto U
ad:
	Fn13997(m, l0, 80)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	g = e
	h = d
	i = c
	goto d
ag:
	Fn15124(m, o)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(k)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(k)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eq
	as = t
	goto l
ae:
	t = 0
	goto af
V:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(am)+116))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+40)))
	if c6&8 != 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an < 772 {
		goto n
	}
	if an != 65536 {
		goto D
	}
n:
	c7 = Fn15949(m, l1, 0, 4)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 0 {
		goto ah
	}
	c9 = Fn15949(m, l1, 0, 2)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 != 0 {
		aD = 4392
		goto m
	}
ah:
	Fn15026(m)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4389, 8484771)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ao = 0
	Fn13998(m, l0, 80, 786691, ao, ao)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	g = e
	h = d
	i = c
	goto d
W:
	Fn15026(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4398, 8484771)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	ap = 0
	Fn13998(m, l0, 80, 234, ap, ap)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	g = e
	h = d
	i = c
	goto d
ab:
	d2 = Fn15939(m, l1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 == 0 {
		goto E
	}
	aD = 4474
	goto m
X:
	au = 0
	goto Y
Z:
	az = 0
	goto aa
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+2136)) = aH - 1
	goto G
}
func Fn14156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, bo, q, bp, bq, K, az, c, d, L, N, aA, aB, k, b, n int32
	var aC, aD, aE, br, bs, v, bt, bu, bv, bw, o, bx, aF, O, p, by int32
	var aG, bz, bA, bB, bC, P, Q, bD, bE, y, bF, aH, bG, r, z, A int32
	var aI, aJ, R, bH, bI, bJ, bK, bL, S, aK, aL, aM, aN, bM, bN, bO int32
	var bP, bQ, bR, aO, bS, bT, T, bU, u, bV, bW, B, U, C, V, W int32
	var bX, bY, bZ, b0, b1, b2, e, X, b3, aP, b4, b5, Y, b6, b7, D int32
	var aQ, Z, aa, ab, ac, b8, b9, ca, E, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, aR, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, aS, cC, cD, cE, cF, cG, f, cH, aT, aU, aV int32
	var ad, ae, aW, aX, aY, cI, cJ, cK, cL, cM, cN, cO, l, cP, cQ, cR int32
	var cS, cT, cU, aZ, a0, af, cV, cW, cX, cY, a1, a2, a3, ag, cZ, c0 int32
	var c1, c2, ah, c3, c4, s, c5, c6, c7, c8, c9, da, a4, a5, ai, db int32
	var dc, dd, de, a6, a7, a8, aj, df, dg, dh, di, ak, dj, al, dk, dl int32
	var dm, a9, dn, do, dp, dq, am, ba, bb, dr, ds, an, dt, du, dv, bc int32
	var dw, dx, dy, ao, dz, dA, dB, bd, ap, dC, dD, dE, dF, be, dG, dH int32
	var dI, dJ, aq, bf, bg, dK, dL, dM, dN, dO, dP, dQ, dR, bh, dS, dT int32
	var ar, dU, bi, dV, dW, as, at, w, dX, bj, bk, dY, dZ, bl, g, h int32
	var i, j, F, G, H, I, J, au, x, av, aw, ax, ay, d0, d1, d2 int32
	var d3, d4, d5, bm, bn int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bp, bu, bM, bO, bQ, bS, bX, bZ, b1, b6, cu, cE, dY
	t = 0
	bo = m.G0
	q = bo - 368
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+216)) = t
	if 129 <= l4 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(q)+236)) = K
	if l2 <= 0 {
		au = l1
		x = q
		av = 1
		aw = t
		ax = t
		ay = t
		goto o
	}
	if l5 != 0 {
		goto z
	}
	az = 0
A:
	c = l0
	d = l1
	L = l2
	N = l3
	aA = l4
	aB = l5
	k = l6
	b = q
	n = K
	aC = t
	aD = l2 + K
	aE = l4 + 1
	br = az
	bs = q + 208
B:
	v = Fn14142(m, b+236, b+228, b+224, b+220, L)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if v&128 != 0 {
		goto C
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+236))
	o = bw - n
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = n - bx + N
	O = *(*int32)(unsafe.Add(a, uint32(b)+220))
	p = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if v != 33 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 9297168
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aF
	bB = Fn14337(m, b+240, 128, 8580413, b+176)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB <= 0 {
		goto i
	}
E:
	if c == 0 {
		goto F
	}
	Q = 0
	bD = Fn14304(m, c, 79, Q, b+240)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD <= 0 {
		goto G
	}
	r = c
	z = Q
	A = Q
H:
	aI = 1
	aJ = 0
	R = Fn14304(m, r, 81, aJ, aJ)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn14304(m, r, 79, 0, b+240)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI <= 0 {
		B = r
		U = z
		C = R
		V = aI
		W = A
		goto p
	}
	bK = Fn14304(m, r, 80, br, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK <= 0 {
		B = r
		U = z
		C = R
		V = aI
		W = A
		goto p
	}
	S = r
	aK = z
	aL = R
	aM = A
I:
	aN = 192
	if O&aN == aN {
		goto J
	}
	if O&128 != 0 {
		goto K
	}
	if O&64 != 0 {
		goto L
	}
	if 31 <= p {
		goto M
	}
	if p&-9 == 258 {
		goto N
	}
	T = p
O:
	if 30 < uint32(T) {
		u = 9236288
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[58])))
	u = bU
e:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	bV = Fn14335(m, S, 8557387, b+96)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	B = S
	U = aK
	C = aL
	V = base.B2i32(bV <= 0)
	W = aM
p:
	if 0 <= C {
		goto P
	}
Q:
	if W != 0 {
		goto R
	}
S:
	b1 = Fn14297(m, U)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = 0
	if V != 0 {
		goto q
	}
	X = L - o
	if v&32 != 0 {
		goto T
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cb != 0 {
		goto U
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+224))
	switch ch - 1 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	case 3:
		goto X
	case 5:
		goto Y
	case 9:
		goto Z
	case 11, 17, 18, 19, 21, 22, 23, 25:
		goto aa
	case 29:
		goto d
	}
	if k == 0 {
		goto d
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dn <= 0 {
		goto d
	}
	do = Fn14309(m, c, 9356698, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do <= 0 {
		goto b
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	am = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if k < am {
		goto ab
	}
	ba = am
ac:
	if k == -1 {
		goto ad
	}
	bb = ba
ae:
	dr = Fn14293(m, c, dq, bb, 6)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr <= 0 {
		goto b
	}
r:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+236))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bh = dQ + dR
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bh
	dS = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if dS|dT != 0 {
		w = bh
		goto f
	}
	g = d
	h = b
	i = 2
	j = e
c:
	F = g
	G = h
	H = i
	I = 0
	J = j
j:
	au = F
	x = G
	av = H
	aw = I
	ax = 0
	ay = J
o:
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+216))
	Fn14113(m, d0)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	Fn14151(m, ay)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	Fn14151(m, aw)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	Fn14151(m, ax)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(x)+236))
	*(*int32)(unsafe.Add(a, uint32(au))) = d5
	bm = x
	bn = av
af:
	m.G0 = bm + 368
	return bn
y:
	bp = Fn14312(m, l0, 9329155)
	a = m.M
	bq = m.ExcPending
	if bq == 0 {
		bm = q
		bn = t
		goto af
	}
a:
	return 0
z:
	az = l4
	goto A
s:
	dY = Fn14297(m, bk)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bl = 0
	g = d
	h = b
	i = bl
	j = bl
	goto c
i:
	bk = 0
	goto s
q:
	g = d
	h = b
	i = 0
	j = e
	goto c
b:
	g = d
	h = b
	i = 0
	j = e
	goto c
ag:
	g = d
	h = b
	i = 1
	j = e
	goto c
C:
	bu = Fn14312(m, c, 9319291)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	g = d
	h = b
	i = 0
	j = aC
	goto c
D:
	by = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if v&32 != 0 {
		goto ah
	}
	aG = 9297896
ai:
	*(*int32)(unsafe.Add(a, uint32(bs))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aF
	bz = Fn14337(m, b+240, 128, 8568717, b+192)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if 0 < bz {
		goto E
	}
	goto i
ah:
	aG = 9297168
	goto ai
F:
	P = 0
	S = P
	aK = P
	aL = -1
	aM = P
	goto I
G:
	y = Fn14296(m, 23331220)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if y == 0 {
		goto i
	}
	aH = Fn14319(m, y, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aH == 0 {
		bk = y
		goto s
	}
	r = aH
	z = y
	A = 1
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	bM = Fn14337(m, b+240, 128, 9295052, b+112)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	u = b + 240
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
	bO = Fn14337(m, b+240, 128, 9007697, b+160)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	u = b + 240
	goto e
L:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	bQ = Fn14337(m, b+240, 128, 9007709, b+144)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	u = b + 240
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	aO = 128
	bS = Fn14337(m, b+240, aO, 9141493, b+aO)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	u = b + 240
	goto e
N:
	T = p & 10
	goto O
P:
	bX = Fn14304(m, B, 80, C, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto Q
R:
	bZ = Fn14320(m, B)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto S
f:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bj = X - dX
	if 0 < bj {
		L = bj
		n = w
		aC = e
		goto B
	}
	goto ag
aj:
	ar = D
ak:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = Fn14156(m, c, b+236, aD-ar, N+ar-dU, aE, aB, k)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	switch bi {
	case 0:
		g = d
		h = b
		i = bi
		j = e
		goto c
	default:
	case 2:
		goto al
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if uint32(as) < uint32(aD) {
		ar = as
		goto ak
	}
	at = as
am:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = at - aP
	w = at
	goto f
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+236))
	b4 = Fn14309(m, c, 9356698, 1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 <= 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if X < Y {
		goto an
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if base.B2i32(Y == 0)&base.B2i32(v == 33) != 0 {
		goto aj
	}
	aQ = b3 + aP
	if uint32(aQ) <= uint32(D) {
		w = D
		goto f
	}
	aa = Y
	ac = D
	Z = aa
	ab = ac
ao:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	b9 = Fn14156(m, c, b+236, Z, N+ab-b8, aE, aB, k)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if uint32(E) < uint32(aQ) {
		aa = Z + ab - E
		ac = E
		Z = aa
		ab = ac
		goto ao
	}
	w = E
	goto f
an:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	b6 = Fn14335(m, c, 9323865, b+80)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	g = d
	h = b
	i = 0
	j = e
	goto c
U:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+236))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+228))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cc + cd
	ce = Fn14309(m, c, 9356698, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce <= 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+236))
	w = cg
	goto f
g:
	g = d
	h = b
	i = 0
	j = f
	goto c
d:
	dO = Fn14309(m, c, 9356698, 1)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if dO <= 0 {
		goto b
	}
	goto r
h:
	Fn14151(m, f)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto d
k:
	if k == 0 {
		goto ap
	}
	dH = Fn14309(m, c, 9356698, 1)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH <= 0 {
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if k < aq {
		goto aq
	}
	bf = aq
ar:
	if k == -1 {
		goto as
	}
	bg = bf
at:
	dK = Fn14293(m, c, dJ, bg, 6)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK <= 0 {
		goto g
	}
	Fn14151(m, f)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto r
t:
	F = d
	G = b
	H = 0
	I = l
	J = e
	goto j
l:
	au = d
	x = b
	av = ao
	aw = 0
	ax = s
	ay = e
	goto o
u:
	ao = 0
	goto l
v:
	dx = Fn14312(m, c, 9007719)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx <= 0 {
		goto b
	}
	goto d
au:
	an = a9
av:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(n+o+an))))
	*(*int32)(unsafe.Add(a, uint32(b))) = dt
	du = Fn14335(m, c, 9016332, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du <= 0 {
		goto aw
	}
	bc = an + 1
	dw = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bc < dw {
		an = bc
		goto av
	}
	goto v
m:
	dk = Fn14312(m, c, 9007807)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk <= 0 {
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dm <= 0 {
		goto v
	}
	a9 = 0
	goto au
n:
	if al == 0 {
		goto d
	}
	goto m
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = n
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	s = Fn14179(m, 0, b+232, c4+o, 23330152)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if s != 0 {
		goto ax
	}
	dh = Fn14312(m, c, 9123768)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh <= 0 {
		goto b
	}
	ak = 1
w:
	Fn14151(m, s)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	al = ak
	goto n
W:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = n
	cO = *(*int32)(unsafe.Add(a, uint32(b)+228))
	l = Fn14209(m, b+232, cO+o)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if l != 0 {
		goto ay
	}
	c1 = Fn14312(m, c, 9061521)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 <= 0 {
		goto b
	}
	ah = 1
x:
	Fn14151(m, l)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	al = ah
	goto n
X:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = n
	cG = *(*int32)(unsafe.Add(a, uint32(b)+228))
	f = Fn14205(m, 0, b+232, cG+o)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if aT <= 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = aT
	ad = aU
az:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if uint32(ae) <= 31 {
		goto aA
	}
	if 126 < uint32(ae&255) {
		goto k
	}
aB:
	aX = 1
	aY = aV - aX
	if aY != 0 {
		aV = aY
		ad = ad + aX
		goto az
	}
	cI = Fn14309(m, c, 9159778, 1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	if cI <= 0 {
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	cM = Fn14309(m, c, cK, cL)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM <= 0 {
		goto g
	}
	goto h
V:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cy != 1 {
		goto aC
	}
	aS = 0
aD:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+236))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cD
	cE = Fn14335(m, c, 8431268, b+16)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	al = aS
	goto n
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = n
	co = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cp = Fn14111(m, b+216, b+232, co+o)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		goto aE
	}
	cw = Fn14312(m, c, 9030716)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw <= 0 {
		goto b
	}
	goto m
aa:
	ci = Fn14309(m, c, 9159778, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci <= 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if aR <= 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+236))
	cl = Fn14309(m, c, ck, aR)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cl != cn {
		goto b
	}
	goto d
aE:
	cr = Fn14309(m, c, 9159778, 1)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr <= 0 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cu = Fn14110(m, c, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto d
aC:
	cz = Fn14312(m, c, 9076816)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz <= 0 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cB <= 0 {
		goto m
	}
	aS = 1
	goto aD
aA:
	aW = ae & 255
	if 13 < uint32(aW) {
		goto k
	}
	if int32(1)<<(uint(aW)%32)&9728 != 0 {
		goto aB
	}
	goto k
ay:
	cQ = Fn14309(m, c, 9159778, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ <= 0 {
		goto t
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cS == 258 {
		goto aF
	}
aG:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < aZ {
		goto aH
	}
	a3 = aZ
aI:
	ag = 0
	if a3 != 0 {
		ah = ag
		goto x
	}
	cZ = Fn14309(m, c, 9211307, 2)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ <= 0 {
		F = d
		G = b
		H = ag
		I = l
		J = e
		goto j
	}
	ah = ag
	goto x
aF:
	cT = Fn14309(m, c, 9227324, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT <= 0 {
		goto t
	}
	goto aG
aH:
	a0 = 0
	af = a0
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV+af))))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cW
	cX = Fn14335(m, c, 9016332, b+48)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX <= 0 {
		F = d
		G = b
		H = a0
		I = l
		J = e
		goto j
	}
	a1 = af + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a1 < a2 {
		af = a1
		goto aJ
	}
	a3 = a2
	goto aI
ax:
	c6 = Fn14309(m, c, 9159778, 1)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 <= 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if c8 == 266 {
		goto aK
	}
aL:
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 0 < a4 {
		goto aM
	}
	a8 = a4
aN:
	aj = 0
	if a8 != 0 {
		ak = aj
		goto w
	}
	df = Fn14309(m, c, 9211307, 2)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df <= 0 {
		ao = aj
		goto l
	}
	ak = aj
	goto w
aK:
	c9 = Fn14309(m, c, 9227324, 1)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 <= 0 {
		goto u
	}
	goto aL
aM:
	a5 = 0
	ai = a5
aO:
	db = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db+ai))))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dc
	dd = Fn14335(m, c, 9016332, b - -64)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd <= 0 {
		ao = a5
		goto l
	}
	a6 = ai + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a6 < a7 {
		ai = a6
		goto aO
	}
	a8 = a7
	goto aN
ab:
	ba = k
	goto ac
ad:
	bb = am
	goto ae
aw:
	g = d
	h = b
	i = a9
	j = e
	goto c
ap:
	dz = Fn14309(m, c, 9159486, 11)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz <= 0 {
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, uint32(f)))
	if dB <= 0 {
		goto h
	}
	bd = 0
	ap = bd
aP:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+ap))))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dD
	dE = Fn14335(m, c, 9016332, b+32)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE <= 0 {
		goto aQ
	}
	be = ap + 1
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if be < dG {
		ap = be
		goto aP
	}
	goto h
aQ:
	g = d
	h = b
	i = bd
	j = f
	goto c
aq:
	bf = k
	goto ar
as:
	bg = aq
	goto at
al:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+236))
	at = dW
	goto am
}
func Fn14627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, bp, J, K, bq, ax, br, B, bs, bt, bu, Z, bv, bw, bx, by int32
	var ay, bz, bA, bB, bC, bD, az, bE, aA, bF, aa, bG, ab, bH, t, bI int32
	var bJ, bK, bL, bM, L, bN, C, bO, bP, bQ, bR, ac, bS, bT, ad, bU int32
	var bV, bW, bX, bY, aB, aC, bZ, aD, u, b0, b, b1, b2, b3, b4, b5 int32
	var aE, b6, aF, b7, f, b8, aG, D, N, b9, ca, cb, c, n, cc, E int32
	var cd, ce, ae, cf, cg, ch, ci, af, cj, g, ck, cl, cm, cn, aH, co int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, aI int32
	var O, aJ, cE, cF, cG, ag, cH, P, Q, cI, cJ, cK, cL, R, cM, cN int32
	var cO, cP, ah, cQ, S, cR, h, cS, cT, aK, cU, cV, cW, aL, cX, cY int32
	var d, cZ, v, c0, c1, c2, ai, c3, c4, aM, T, c5, i, c6, c7, aN int32
	var c8, c9, da, db, aO, dc, dd, aP, de, df, k, dg, dh, aQ, di, dj int32
	var dk, dl, aR, dm, U, aS, aj, aT, dn, do, dp, dq, dr, ak, ds, dt int32
	var du, dv, dw, F, dx, dy, dz, l, dA, dB, aU, dC, dD, dE, dF, aV int32
	var dG, V, aW, al, aX, dH, dI, dJ, dK, dL, dM, aY, am, dN, dO, dP int32
	var dQ, dR, G, H, dS, dT, aZ, dU, dV, a0, dW, dX, dY, a1, dZ, a2 int32
	var a3, a4, a5, d0, d1, an, ao, d2, d3, d4, d5, a6, d6, a7, d7, d8 int32
	var o, p, q, r, d9, ea, eb, ec, ap, aq, ed, w, W, ee, ef, eg int32
	var a8, eh, a9, ei, ej, ek, el, em, en, eo, ep, eq, X, er, es, et int32
	var ar, eu, x, ev, y, ba, ew, ex, ey, ez, eA, eB, bb, eC, as, eD int32
	var eE, bc, eF, eG, eH, bd, eI, at, eJ, be, bf, I, eK, eL, eM, bg int32
	var eN, bh, eO, eP, eQ, eR, eS, bi, eT, e, eU, s, eV, eW, au, eX int32
	var eY, bj, eZ, bk, e0, e1, e2, e3, av, e4, e5, e6, bl, e7, e8, e9 int32
	var fa, fb, aw, fc, bm, fd, fe, ff, bn, fg, fh, bo, fi, fj, fk, z int32
	var A, j int32
	_, _, _ = bz, bI, eG
	Y = 0
	bp = m.G0
	J = bp - 16
	m.G0 = J
	K = Fn14624(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if K == 0 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	if ax == 0 {
		goto p
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+12)))
	if br&32 == 0 {
		goto p
	}
	B = Fn14321(m, l1, 1025)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if B == 0 {
		goto B
	}
	bw = Fn14304(m, B, 3, 0, J+12)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(B)+28))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = by | 512
	ay = 0
	bz = Fn14304(m, B, 130, ay, ay)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	bC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn14152(m, bB, bC, bw)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	bE = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bE & -33
p:
	aA = 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = Fn16144(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	switch aa - 21 {
	case 0, 5:
		j = aA
		goto b
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto q
	case 4:
		goto E
	default:
	}
	if aa == 786 {
		j = aA
		goto b
	}
	if aa != 1059 {
		goto q
	}
	ab = 0
	bH = m.G0
	t = bH - 16
	m.G0 = t
	bI = Fn14304(m, l1, 129, ab, t+12)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if bL == 0 {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	L = Fn15173(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if L <= 0 {
		ac = ab
		goto r
	}
	C = Fn15905(m, L, 8976183, 1379)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if C == 0 {
		ac = ab
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bQ = Fn15141(m, bP, 16, L, C)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if 0 < bQ {
		goto G
	}
	ac = C
r:
	Fn15026(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15027(m, 8976183, 1383, 8718310)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 46, 185, ad, ad)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aB = ad
	aC = ac
H:
	Fn15908(m, aC, 8976183, 1392)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aD = aB
I:
	m.G0 = t + 16
	j = aD
b:
	m.G0 = J + 16
	return j
a:
	return 0
A:
	j = 0
	goto b
B:
	Fn15026(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn15027(m, 8988330, 226, 8718625)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 46, 105, Z, Z)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	j = Z
	goto b
D:
	x = 0
	ev = m.G0
	y = ev - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = x
	ba = Fn14321(m, l1, 522)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)))
	ey = Fn16144(m, ex)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	if ey != 23 {
		goto J
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as == 0 {
		A = x
		goto e
	}
	if ba == 0 {
		goto K
	}
	eG = Fn14304(m, ba, 129, 0, y+12)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bd == 0 {
		goto L
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bd)))
	at = eI
M:
	if at == 0 {
		goto N
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(at)+16))
	be = eJ
O:
	if be&33554432 == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if bf != 0 {
		bh = bf
		goto t
	}
	I = Fn16511(m)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if I != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = I
	if I != 0 {
		bh = I
		goto t
	}
	Fn15026(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn15027(m, 8976183, 1346, 8718343)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	bg = 0
	Fn15028(m, 46, 524303, bg, bg)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	A = x
e:
	m.G0 = y + 16
	j = A
	goto b
q:
	Fn15026(m)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	Fn15027(m, 8988330, 259, 8718625)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	ar = 0
	Fn15028(m, 46, 156, ar, ar)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	j = ar
	goto b
E:
	aq = 0
	ed = m.G0
	w = ed - 80
	m.G0 = w
	W = Fn15082(m)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if W == 0 {
		goto R
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ej = Fn14631(m, W, l1, ei)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej == 0 {
		X = aq
		goto j
	}
	el = Fn15092(m, W, w+16, w+12)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if el <= 0 {
		X = aq
		goto j
	}
	en = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ep = Fn14148(m, en, w+16, eo)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	X = base.B2i32(ep != 0)
j:
	Fn15083(m, W)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	m.G0 = w + 80
	j = X
	goto b
C:
	u = 0
	b0 = m.G0
	b = b0 - 96
	m.G0 = b
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b2 = Fn16144(m, b1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 != 22 {
		goto S
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aF == 0 {
		f = Y
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	f = b7
u:
	if f == 0 {
		goto T
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = b8
U:
	if 0 < aG {
		goto V
	}
W:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	*(*int32)(unsafe.Add(a, uint32(d8)+8)) = 0
	ap = 1
v:
	m.G0 = b + 96
	j = ap
	goto b
F:
	aD = 1
	goto I
G:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	bX = Fn14148(m, bW, C, L)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aB = base.B2i32(bX != 0)
	aC = C
	goto H
S:
	Fn15026(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15027(m, 8987065, 30, 8922858)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aE = 0
	Fn15028(m, 46, 108, aE, aE)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	f = Y
	goto u
c:
	Fn15908(m, p, 8987065, 1174)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	Fn15083(m, n)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	Fn15712(m, q)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	Fn15733(m, r)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ap = 0
	goto v
d:
	p = 0
	q = o
	r = u
	goto c
T:
	aG = -1
	goto U
V:
	D = Y
X:
	N = 0
	if f == N {
		c = N
		goto k
	}
	if D < 0 {
		c = N
		goto k
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b9 <= D {
		c = N
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+D<<2)))
	c = cb
k:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	n = Fn15082(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if l0 != 0 {
		goto Y
	}
	E = 0
Z:
	if n == 0 {
		goto aa
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cg == 0 {
		goto ab
	}
	g = 0
	ck = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cl = Fn14631(m, n, l1, ck)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		o = g
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cn != 0 {
		goto ac
	}
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cr = Fn16528(m, cq)
	a = m.M
	if 0 <= cr {
		goto ae
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if O != 0 {
		goto af
	}
	if E == 0 {
		goto ag
	}
	cP = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = cP
ah:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	S = Fn15690(m, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	if S == 0 {
		o = g
		goto d
	}
	h = Fn15905(m, S, 8987065, 1131)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if h == 0 {
		p = 0
		q = g
		r = u
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = Fn14661(m, cT)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if aK != 0 {
		goto ai
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if E == 0 {
		goto aj
	}
	dT = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aZ = dT
ak:
	dU = Fn15694(m, n, h, b+16, dS, ah, aZ)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU != 0 {
		goto al
	}
	Fn15026(m)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Fn15027(m, 8987065, 1163, 8677171)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	a1 = 0
	Fn15028(m, 46, 139, a1, a1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
w:
	p = h
	q = g
	r = u
	goto c
Y:
	E = l0 + 8
	goto Z
aa:
	Fn15026(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn15027(m, 8987065, 1067, 8677171)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	ae = 0
	Fn15028(m, 46, 524334, ae, ae)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ap = ae
	goto v
ab:
	Fn15026(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn15027(m, 8987065, 1072, 8677171)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	af = 0
	Fn15028(m, 46, 133, af, af)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	o = af
	goto d
ac:
	aH = 0
	co = Fn14655(m, c, aH)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		p = aH
		q = g
		r = u
		goto c
	}
	goto ad
l:
	Fn15908(m, 0, 8987065, 1174)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	Fn15083(m, n)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	Fn15712(m, ao)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn15733(m, an)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	a6 = D + 1
	if f == 0 {
		goto am
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = d6
an:
	if a6 < a7 {
		D = a6
		goto X
	}
	goto W
ae:
	cs = Fn15092(m, n, b+16, b+92)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		o = g
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cv = Fn14644(m, c, 51, 4, b+16, cu)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		o = g
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = Fn14644(m, c, 50, 6, cz, -1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA <= 0 {
		o = g
		goto d
	}
	cC = Fn14656(m, c)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC == 0 {
		o = g
		goto d
	}
	aI = 0
	an = aI
	ao = aI
	goto l
af:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	aJ = b + 16
	cE = Fn15092(m, n, aJ, b+92)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		goto ao
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ag = Fn15690(m, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	P = 0
	if ag == P {
		R = P
		goto m
	}
	Q = Fn15905(m, ag, 8987065, 1114)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if Q == 0 {
		R = P
		goto m
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cK = Fn15739(m, O, Q, b+12, aJ, cJ)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if 0 < cK {
		goto ap
	}
	R = Q
m:
	p = R
	q = O
	r = u
	goto c
ap:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14152(m, cM, Q, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	an = P
	ao = O
	goto l
ao:
	R = 0
	goto m
ag:
	ah = 0
	goto ah
x:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn14152(m, d0, h, a4)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	an = a3
	ao = a5
	goto l
aq:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = v
	a4 = a2
	a5 = d
	goto x
ai:
	if l2 == 0 {
		goto ar
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d = Fn15715(m, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if d == 0 {
		goto w
	}
	v = Fn15734(m, ah, aK, 0)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if v == 0 {
		goto as
	}
	c1 = Fn15738(m, d, v, 16384)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 1 {
		goto at
	}
au:
	p = h
	q = d
	r = v
	goto c
ar:
	Fn15026(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn15027(m, 8987065, 1138, 8677171)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aL = 0
	Fn15028(m, 46, 127, aL, aL)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto w
as:
	p = h
	q = d
	r = u
	goto c
at:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	ai = b + 12
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if c3 == 0 {
		goto av
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(v)+36))
	aM = base.B2i32(c4 != 0)
aw:
	T = 0
	c5 = m.G0
	i = c5 - 1040
	m.G0 = i
	if aM == T {
		goto ax
	}
	aO = 0
	dc = Fn14304(m, l2, 128, aO, aO)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc < 0 {
		H = T
		goto g
	}
ay:
	aP = Fn14306(m, l2, i, 1024)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if 0 < aP {
		goto az
	}
aA:
	dz = m.G0
	l = dz - 32
	m.G0 = l
	if d == 0 {
		goto aB
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)))
	if dD != 16384 {
		goto aC
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if aW != 0 {
		goto aD
	}
	al = 9357320
aE:
	aX = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if aX == 0 {
		goto aF
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if h != 0 {
		goto aG
	}
	aY = 0
aH:
	am = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, dL, h, ai, aY)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if 0 < am {
		G = am
		goto h
	}
	Fn15026(m)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Fn15027(m, 8986183, 963, 8718268)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = dQ
	Fn15028(m, 6, 234, 8561492, l+16)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	G = am
h:
	m.G0 = l + 32
	H = G
g:
	m.G0 = i + 1040
	if H == 1 {
		goto aq
	}
	goto au
av:
	aM = 0
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(i)+1036)) = 0
	c6 = Fn14662(m, l2, i+1036, i)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != 1 {
		H = T
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+1036))
	c8 = *(*int32)(unsafe.Add(a, uint32(i)))
	c9 = Fn15739(m, d, h, ai, aN, c8)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn15908(m, aN, 8987065, 998)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	H = c9
	goto g
az:
	df = m.G0
	k = df - 32
	m.G0 = k
	if d == 0 {
		goto aI
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if dj != 16384 {
		goto aJ
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aS != 0 {
		goto aK
	}
	aj = 9357320
aL:
	aT = *(*int32)(unsafe.Add(a, uint32(U)+36))
	if aT == 0 {
		goto aM
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, dr, i, aP)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if 0 < ak {
		F = ak
		goto i
	}
	Fn15026(m)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	Fn15027(m, 8986183, 930, 8793020)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dv
	Fn15028(m, 6, 234, 8561597, k+16)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	F = ak
i:
	m.G0 = k + 32
	if F != 1 {
		H = T
		goto g
	}
	dx = Fn14315(m, l2)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		goto ay
	}
	goto aA
aI:
	Fn15026(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn15027(m, 8986183, 911, 8793020)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aQ = 0
	Fn15028(m, 6, 786690, aQ, aQ)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	F = -1
	goto i
aJ:
	Fn15026(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	Fn15027(m, 8986183, 916, 8793020)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	aR = 0
	Fn15028(m, 6, 151, aR, aR)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	F = -1
	goto i
aK:
	aj = aS
	goto aL
aM:
	Fn15026(m)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Fn15027(m, 8986183, 923, 8793020)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(k))) = dp
	Fn15028(m, 6, 237, 8561597, k)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	F = -2
	goto i
aB:
	Fn15026(m)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn15027(m, 8986183, 943, 8718268)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	aU = 0
	Fn15028(m, 6, 786690, aU, aU)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	G = -1
	goto h
aC:
	Fn15026(m)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn15027(m, 8986183, 948, 8718268)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aV = 0
	Fn15028(m, 6, 151, aV, aV)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	G = -1
	goto h
aD:
	al = aW
	goto aE
aF:
	Fn15026(m)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn15027(m, 8986183, 955, 8718268)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l))) = dJ
	Fn15028(m, 6, 237, 8561492, l)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	G = -2
	goto h
aG:
	dM = *(*int32)(unsafe.Add(a, uint32(ai)))
	aY = dM
	goto aH
aj:
	aZ = 0
	goto ak
al:
	a0 = 0
	dW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a3 = a0
	a4 = dW
	a5 = a0
	goto x
am:
	a7 = -1
	goto an
R:
	Fn15026(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn15027(m, 8987628, 72, 8717997)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	a8 = 0
	Fn15028(m, 46, 524294, a8, a8)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	X = aq
	goto j
J:
	Fn15026(m)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	Fn15027(m, 8976183, 64, 8920689)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bb = 0
	Fn15028(m, 46, 107, bb, bb)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	A = x
	goto e
K:
	Fn15026(m)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	Fn15027(m, 8976183, 1329, 8718343)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bc = 0
	Fn15028(m, 46, 105, bc, bc)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	A = x
	goto e
s:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 3 < eU {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s == 0 {
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(s)))
	eW = Fn16528(m, eV)
	a = m.M
	if 0 < eW {
		goto aN
	}
aO:
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e3 = Fn16528(m, e2)
	a = m.M
	if e3 <= 0 {
		goto o
	}
	av = 0
aP:
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e5 = Fn16529(m, e4, av)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if e6 != 1 {
		goto aQ
	}
	z = 4
f:
	*(*int32)(unsafe.Add(a, uint32(e))) = z
n:
	A = 1
	goto e
L:
	at = 0
	goto M
N:
	be = 0
	goto O
t:
	eO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eP = Fn15141(m, eO, 40, 1, bh)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	if 0 < eP {
		goto s
	}
	Fn15026(m)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	Fn15027(m, 8976183, 1353, 8718343)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	bi = 0
	Fn15028(m, 46, 111, bi, bi)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	A = x
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 9570
	goto Q
o:
	e9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 < e9 {
		goto n
	}
	fa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fb = Fn16528(m, fa)
	a = m.M
	if 0 < fb {
		goto aR
	}
aS:
	bo = 2
	fi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if fi != 0 {
		z = bo
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fj != 0 {
		z = bo
		goto f
	}
	fk = *(*int32)(unsafe.Add(a, uint32(e)))
	if fk == 2 {
		goto n
	}
	z = 0
	goto f
aN:
	au = 0
aT:
	eX = *(*int32)(unsafe.Add(a, uint32(s)))
	eY = Fn16529(m, eX, au)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(eY)))
	switch bj - 3 {
	case 0:
		goto aU
	case 1:
		z = bj
		goto f
	default:
	}
y:
	bk = au + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(s)))
	e1 = Fn16528(m, e0)
	a = m.M
	if bk < e1 {
		au = bk
		goto aT
	}
	goto aO
aU:
	eZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 < eZ {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	goto y
aQ:
	bl = av + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e8 = Fn16528(m, e7)
	a = m.M
	if bl < e8 {
		av = bl
		goto aP
	}
	goto o
aV:
	z = 3
	goto f
aR:
	aw = 0
aW:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = Fn16529(m, fc, aw)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	switch fd {
	case 0:
		goto aX
	default:
	case 3, 4, 5:
		goto aV
	}
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
aY:
	bn = aw + 1
	fg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	fh = Fn16528(m, fg)
	a = m.M
	if bn < fh {
		aw = bn
		goto aW
	}
	goto aS
aX:
	fe = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	if ff == 0 {
		goto aY
	}
	goto z
	goto z
}
func Fn16685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, fD, b, c, fE, fF, cA, R, ae, fG, fH, fI, e, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, fJ, fK, aW, fL, c3, fM, E int32
	var fN, fO, F, aX, fP, aY, aZ, c4, fQ, c5, c6, c7, a0, a1, fR, a2 int32
	var c8, a3, a4, c9, fS, a5, a6, t, fT, fU, fV, a7, fW, fX, fY, fZ int32
	var f0, f1, G, a8, f2, a9, ba, da, f3, db, dc, dd, bb, bc, f4, bd int32
	var de, be, bf, df, f5, bg, dg, f6, f7, f8, f9, ga, gb, dh, di, dj int32
	var gc, gd, ge, s, S, u, v, f, gf, af, gg, ag, bh, gh, gi, H int32
	var bi, gj, bj, bk, dk, gk, dl, dm, dn, bl, bm, gl, bn, do, bo, bp int32
	var dp, gm, ah, I, gn, gp, J, bq, gq, br, bs, dq, gr, dr, ds, dt int32
	var bt, bu, gs, bv, du, bw, bx, dv, gt, by, dw, dx, gu, gv, gw, gx int32
	var gy, dy, gz, gA, gB, gC, dz, dA, dB, gD, dC, gE, gF, gG, dD, gH int32
	var gI, gJ, gK, dE, gL, gM, gN, dF, gO, gP, gQ, gR, gS, dG, gT, K int32
	var gU, gV, L, bz, gW, bA, bB, dH, gX, dI, dJ, dK, bC, bD, gY, bE int32
	var dL, bF, bG, dM, gZ, bH, w, g0, N, bI, g1, bJ, bK, dN, g2, dO int32
	var dP, dQ, bL, bM, g3, bN, dR, bO, bP, dS, g4, ai, g5, g6, g7, dT int32
	var g8, g9, ha, hb, hc, hd, he, hf, dU, hg, hh, hi, hj, bQ, bR, bS int32
	var dV, dW, dX, bT, dY, bU, hk, hl, dZ, hm, hn, ho, hp, hq, aj, d0 int32
	var hr, d1, d2, hs, ht, d3, hu, hv, hw, d4, hx, hy, d5, hz, hA, hB int32
	var d6, hC, hD, hE, hF, d7, hG, hH, hI, d8, hJ, hK, hL, hM, hN, d9 int32
	var hO, ea, hP, hQ, hR, eb, hS, hT, ec, hU, hV, hW, hX, bV, hY, ed int32
	var hZ, ee, h0, h, h1, ef, T, ak, h2, h3, h4, U, eg, h5, eh, h6 int32
	var g, bW, h7, h8, ei, ej, ek, d, h9, ia, el, x, al, ib, ic, id int32
	var o, p, am, ie, ig, ih, q, O, an, y, ii, V, ao, em, ij, en int32
	var ik, eo, ep, il, im, in, ap, eq, aq, ar, er, io, ip, iq, W, as int32
	var es, ir, et, is, eu, ev, it, iu, iv, at, ew, iw, au, av, ex, ix int32
	var iy, bX, bY, ey, ez, iz, iA, iB, X, eA, z, P, aw, A, iC, Y int32
	var ax, eB, iD, eC, iE, eD, eE, iF, iG, iH, ay, eF, az, aA, eG, iI int32
	var iJ, iK, Z, aB, eH, iL, eI, iM, eJ, eK, iN, iO, iP, aC, eL, iQ int32
	var aD, aE, eM, iR, iS, bZ, b0, eN, eO, iT, iU, iV, aa, eP, B, b1 int32
	var b2, b3, eQ, eR, eS, b4, eT, b5, b6, b7, b8, eU, eV, eW, b9, eX int32
	var ca, cb, cc, cd, eY, eZ, e0, ce, e1, cf, cg, e2, e3, iW, e4, ch int32
	var ci, cj, e5, e6, e7, ck, e8, cl, iX, iY, iZ, i0, i1, aF, i2, e9 int32
	var fa, fb, fc, fd, i3, i4, i5, cm, i6, fe, i7, ff, cn, aG, i8, i9 int32
	var ja, l, jb, Q, aH, C, jc, ab, aI, fg, jd, fh, je, fi, fj, jf int32
	var jg, jh, aJ, fk, aK, aL, fl, ji, jj, jk, ac, aM, fm, jl, fn, jm int32
	var fo, fp, jn, jo, jp, aN, fq, jq, aO, aP, fr, jr, js, co, cp, fs int32
	var ft, jt, ju, jv, ad, fu, D, cq, cr, cs, fv, fw, fx, ct, fy, cu int32
	var fz, jw, fA, fB, jx, jy, jz, jA, jB, jC, fC, jD, r, cv, cw, i int32
	var j, k, jE, jF, jG, jH, cx, jI, cy, cz int32
	var aQ, aR, aS, aT, aU, aV int64
	_, _, _, _, _ = fN, f0, gn, gU, i0
	n = 0
	fD = m.G0
	b = fD - 192
	m.G0 = b
	c = Fn16514(m, 10525)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if c != 0 {
		goto ag
	}
ah:
	if c != 0 {
		goto ai
	}
	Fn15026(m)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	Fn15027(m, 8979854, 928, 8534029)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	cx = 0
	Fn15028(m, 34, 524303, cx, cx)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	cy = b
	cz = cx
u:
	m.G0 = cy + 192
	return cz
a:
	return 0
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10526
	goto ah
ai:
	if l2 == 0 {
		goto aj
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l2)))
	cA = fF
ak:
	if 0 < cA {
		goto al
	}
am:
	h0 = m.G0
	h = h0 - 80
	m.G0 = h
	if c != 0 {
		goto an
	}
	Fn15026(m)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	Fn15027(m, 8979854, 894, 8774754)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	fC = 0
	Fn15028(m, 34, 107, fC, fC)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	r = n
c:
	m.G0 = h + 80
	if r != 0 {
		cy = b
		cz = c
		goto u
	}
	cv = b
	cw = c
v:
	i = cv
	j = 0
	k = cw
b:
	Fn15908(m, j, 8979854, 1079)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	Fn16527(m, k, 10527)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	cy = i
	cz = 0
	goto u
aj:
	cA = -1
	goto ak
al:
	R = n
ao:
	ae = 0
	if l2 == ae {
		e = ae
		goto l
	}
	if R < 0 {
		e = ae
		goto l
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fG <= R {
		e = ae
		goto l
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH+R<<2)))
	e = fI
l:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cC = 9178651
	cD = Fn28022(m, cC)
	a = m.M
	cE = Fn28025(m, cB, cC, cD)
	a = m.M
	if cE != 0 {
		goto ap
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cB+cD))))
	cG = base.B2i32(cF != 46) & base.B2i32(cF != 0)
aq:
	if cG == 0 {
		goto ar
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cI = 9167786
	cJ = Fn28022(m, cI)
	a = m.M
	cK = Fn28025(m, cH, cI, cJ)
	a = m.M
	if cK != 0 {
		goto as
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cH+cJ))))
	cM = base.B2i32(cL != 46) & base.B2i32(cL != 0)
at:
	if cM == 0 {
		goto au
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = 9090350
	cP = Fn28022(m, cO)
	a = m.M
	cQ = Fn28025(m, cN, cO, cP)
	a = m.M
	if cQ != 0 {
		goto av
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(cN+cP))))
	cS = base.B2i32(cR != 46) & base.B2i32(cR != 0)
aw:
	if cS == 0 {
		goto ax
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = 9090340
	cV = Fn28022(m, cU)
	a = m.M
	cW = Fn28025(m, cT, cU, cV)
	a = m.M
	if cW != 0 {
		goto ay
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(cT+cV))))
	cY = base.B2i32(cX != 46) & base.B2i32(cX != 0)
az:
	if cY != 0 {
		goto aA
	}
	cZ = 2
	c0 = 23556352
	c1 = 16
aB:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c2 == 0 {
		goto aC
	}
	c3 = Fn28006(m, c2, b+184, 0)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c3
	E = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fN = 9357257
	fO = m.G0
	F = fO - 32
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(F))) = aQ
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if aX == 0 {
		goto aD
	}
	fP = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if fP != 0 {
		goto aE
	}
	a4 = 0
aF:
	c9 = a4 + 1
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(E+a4))))
	if fS == aX {
		a4 = c9
		goto aF
	}
	a5 = c9 - 1
w:
	a6 = a5 + E
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a6
	if uint32(c3) <= 255 {
		goto aG
	}
aH:
	Fn15026(m)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	Fn15027(m, 8979854, 978, 8534029)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	a7 = 0
	Fn15028(m, 34, 164, a7, a7)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fY
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 9156747
	Fn15024(m, 4, b+112)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	i = b
	j = a7
	k = c
	goto b
x:
	if f == 0 {
		cv = b
		cw = c
		goto v
	}
	gf = Fn28015(m, f, 8473490)
	a = m.M
	if gf == 0 {
		goto aI
	}
	gi = m.G0
	H = gi - 32
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(H))) = aS
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bi == 0 {
		goto aJ
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if gj != 0 {
		goto aK
	}
	bp = 0
aL:
	dp = bp + 1
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(f+bp))))
	if gm == bi {
		bp = dp
		goto aL
	}
	ah = dp - 1
y:
	I = ah + f
	gn = 9357257
	gp = m.G0
	J = gp - 32
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(J))) = aT
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if bq == 0 {
		goto aM
	}
	gq = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if gq != 0 {
		goto aN
	}
	bx = 0
aO:
	dv = bx + 1
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(I+bx))))
	if gt == bq {
		bx = dv
		goto aO
	}
	by = dv - 1
z:
	dw = by + ah
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f+dw))))
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(gu)
	gv = Fn16871(m, b+160, f)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if gv != s {
		goto aP
	}
	dz = dw + 1
	switch dx - 45 {
	case 0:
		goto aQ
	case 1:
		goto aR
	case 2:
		goto aS
	default:
	}
	if dx == 0 {
		goto aT
	}
aR:
	Fn15026(m)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	Fn15027(m, 8979854, 1062, 8534029)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	d6 = 0
	Fn15028(m, 34, 116, d6, d6)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	hD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9156747
	Fn15024(m, 4, b+16)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	i = b
	j = f
	k = c
	goto b
A:
	gc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gd = Fn15919(m, gc, 8979854, 985)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	s = dh
	S = 0
	u = di
	v = dj
	f = gd
	goto x
ap:
	cG = cE
	goto aq
ar:
	dh = 4
	di = 1
	dj = 23556336
	goto A
as:
	cM = cK
	goto at
au:
	dh = 16
	di = 2
	dj = 23556352
	goto A
aA:
	Fn15026(m)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	Fn15027(m, 8979854, 950, 8534029)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ga
	Fn15028(m, 34, 115, 8580673, b+128)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	cv = b
	cw = c
	goto v
av:
	cS = cQ
	goto aw
ax:
	cZ = 1
	c0 = 23556336
	c1 = 4
	goto aB
ay:
	cY = cW
	goto az
aC:
	Fn15026(m)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	Fn15027(m, 8979854, 972, 8534029)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	aW = 0
	Fn15028(m, 34, 124, aW, aW)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	i = b
	j = aW
	k = c
	goto b
aD:
	a5 = 0
	goto w
aE:
	aY = 9357258
	aZ = aX
aU:
	c4 = F + int32(uint32(aZ)>>3)&28
	fQ = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = 1
	*(*int32)(unsafe.Add(a, uint32(c4))) = int32(int64(fQ) | int64(c5<<(uint(aZ)%32)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if c6 != 0 {
		aY = aY + c5
		aZ = c6
		goto aU
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if c7 == 0 {
		a3 = E
		goto B
	}
	a0 = E
	a1 = c7
aV:
	fR = *(*int32)(unsafe.Add(a, uint32(F+int32(uint32(a1)>>3)&28)))
	if int32(uint32(fR)>>(uint(a1)%32))&1 == 0 {
		a3 = a0
		goto B
	}
	a2 = a0 + 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if c8 != 0 {
		a0 = a2
		a1 = c8
		goto aV
	}
	a3 = a2
B:
	a5 = a3 - E
	goto w
aW:
	f0 = 9357257
	f1 = m.G0
	G = f1 - 32
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = aR
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = aR
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(G))) = aR
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if a8 == 0 {
		goto aX
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if f2 != 0 {
		goto aY
	}
	bf = 0
aZ:
	df = bf + 1
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(t+bf))))
	if f5 == a8 {
		bf = df
		goto aZ
	}
	bg = df - 1
C:
	dg = bg + t
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	f6 = Fn15919(m, dg, 8979854, 983)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	s = c1
	S = b + 140
	u = cZ
	v = c0
	f = f6
	goto x
aG:
	t = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = t
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if fT == 58 {
		goto aW
	}
	goto aH
aX:
	bg = 0
	goto C
aY:
	a9 = 9357258
	ba = a8
a0:
	da = G + int32(uint32(ba)>>3)&28
	f3 = *(*int32)(unsafe.Add(a, uint32(da)))
	db = 1
	*(*int32)(unsafe.Add(a, uint32(da))) = int32(int64(f3) | int64(db<<(uint(ba)%32)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if dc != 0 {
		a9 = a9 + db
		ba = dc
		goto a0
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if dd == 0 {
		be = t
		goto D
	}
	bb = t
	bc = dd
a1:
	f4 = *(*int32)(unsafe.Add(a, uint32(G+int32(uint32(bc)>>3)&28)))
	if int32(uint32(f4)>>(uint(bc)%32))&1 == 0 {
		be = bb
		goto D
	}
	bd = bb + 1
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if de != 0 {
		bb = bd
		bc = de
		goto a1
	}
	be = bd
D:
	bg = be - t
	goto C
m:
	Fn15908(m, f, 8979854, bV)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	ed = R + 1
	if l2 == 0 {
		goto a2
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	ee = hZ
a3:
	if ed < ee {
		R = ed
		goto ao
	}
	goto am
g:
	Fn15026(m)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	Fn15027(m, 8979854, 996, 8534029)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	ec = 0
	Fn15028(m, 34, 165, ec, ec)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hW
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hV
	*(*int32)(unsafe.Add(a, uint32(b))) = 9156747
	Fn15024(m, 4, b)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	i = b
	j = f
	k = c
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	bV = 1000
	goto m
n:
	ea = Fn14198(m, 23330320)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(hQ)+4)) = ea
	if ea == 0 {
		goto g
	}
	hR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eb = hR
	goto E
aI:
	af = Fn16674(m, c, u, S)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if af == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(ag)))
	switch gh {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
	if bh != 0 {
		eb = ag
		goto E
	}
	goto n
a5:
	if bh == 0 {
		goto n
	}
	goto g
a4:
	if bh == 0 {
		goto n
	}
	bV = 1000
	goto m
aJ:
	ah = 0
	goto y
aK:
	bj = v + 1
	bk = bi
a6:
	dk = H + int32(uint32(bk)>>3)&28
	gk = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = 1
	*(*int32)(unsafe.Add(a, uint32(dk))) = int32(int64(gk) | int64(dl<<(uint(bk)%32)))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if dm != 0 {
		bj = bj + dl
		bk = dm
		goto a6
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dn == 0 {
		bo = f
		goto F
	}
	bl = f
	bm = dn
a7:
	gl = *(*int32)(unsafe.Add(a, uint32(H+int32(uint32(bm)>>3)&28)))
	if int32(uint32(gl)>>(uint(bm)%32))&1 == 0 {
		bo = bl
		goto F
	}
	bn = bl + 1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if do != 0 {
		bl = bn
		bm = do
		goto a7
	}
	bo = bn
F:
	ah = bo - f
	goto y
aM:
	by = 0
	goto z
aN:
	br = 9357258
	bs = bq
a8:
	dq = J + int32(uint32(bs)>>3)&28
	gr = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = 1
	*(*int32)(unsafe.Add(a, uint32(dq))) = int32(int64(gr) | int64(dr<<(uint(bs)%32)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if ds != 0 {
		br = br + dr
		bs = ds
		goto a8
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if dt == 0 {
		bw = I
		goto G
	}
	bt = I
	bu = dt
a9:
	gs = *(*int32)(unsafe.Add(a, uint32(J+int32(uint32(bu)>>3)&28)))
	if int32(uint32(gs)>>(uint(bu)%32))&1 == 0 {
		bw = bt
		goto G
	}
	bv = bt + 1
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if du != 0 {
		bt = bv
		bu = du
		goto a9
	}
	bw = bv
G:
	by = bw - I
	goto z
aP:
	Fn15026(m)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	Fn15027(m, 8979854, 1011, 8534029)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	dy = 0
	Fn15028(m, 34, 166, dy, dy)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 9156747
	Fn15024(m, 4, b+96)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	i = b
	j = f
	k = c
	goto b
o:
	bV = 1067
	goto m
aT:
	d7 = Fn16675(m, c, u, S)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	if d7 == 0 {
		goto H
	}
	hH = Fn16676(m, b+188, b+160, s<<3, s)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	if hH == 0 {
		goto H
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	hJ = Fn16524(m, d7, d8)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	if hJ != 0 {
		goto o
	}
	Fn14193(m, d8, 23555992)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
H:
	Fn15026(m)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	Fn15027(m, 8979854, 1057, 8534029)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	d9 = 0
	Fn15028(m, 34, 524322, d9, d9)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	i = b
	j = f
	k = c
	goto b
aQ:
	K = f + dz
	gU = 9357257
	gV = m.G0
	L = gV - 32
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(L))) = aU
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if bz == 0 {
		goto ba
	}
	gW = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if gW != 0 {
		goto bb
	}
	bG = 0
bc:
	dM = bG + 1
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(K+bG))))
	if gZ == bz {
		bG = dM
		goto bc
	}
	bH = dM - 1
I:
	w = bH + K
	g0 = m.G0
	N = g0 - 32
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(N))) = aV
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bI == 0 {
		goto bd
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if g1 != 0 {
		goto be
	}
	bP = 0
bf:
	dS = bP + 1
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(w+bP))))
	if g4 == bI {
		bP = dS
		goto bf
	}
	ai = dS - 1
J:
	if ai != 0 {
		goto bg
	}
bh:
	Fn15026(m)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	Fn15027(m, 8979854, 1036, 8534029)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	dT = 0
	Fn15028(m, 34, 116, dT, dT)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 9156747
	Fn15024(m, 4, b+48)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	i = b
	j = f
	k = c
	goto b
aS:
	dA = f + dz
	dB = Fn28006(m, dA, b+184, 10)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dC == dA {
		goto K
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if gE != 0 {
		goto K
	}
	if uint32(dB) <= uint32(s<<3) {
		goto bi
	}
K:
	Fn15026(m)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	Fn15027(m, 8979854, 1023, 8534029)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	dD = 0
	Fn15028(m, 34, 116, dD, dD)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9156747
	Fn15024(m, 4, b+32)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	i = b
	j = f
	k = c
	goto b
bi:
	dE = Fn16675(m, c, u, S)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if dE == 0 {
		goto L
	}
	gM = Fn16676(m, b+188, b+160, dB, s)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	if gM == 0 {
		goto L
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gO = Fn16524(m, dE, dF)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	if gO != 0 {
		goto o
	}
	Fn14193(m, dF, 23555992)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
L:
	Fn15026(m)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	Fn15027(m, 8979854, 1028, 8534029)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dG = 0
	Fn15028(m, 34, 524322, dG, dG)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	i = b
	j = f
	k = c
	goto b
bj:
	hc = Fn16871(m, b+144, w)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if hc != s {
		goto bk
	}
	bQ = 0
	if s == bQ {
		bU = bQ
		goto M
	}
	bR = b + 160
	bS = b + 144
	dV = s
bl:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if dW == dX {
		goto bm
	}
	bU = dW - dX
M:
	if 0 < bU {
		goto bn
	}
	hq = m.G0
	aj = hq - 16
	m.G0 = aj
	d0 = Fn16675(m, c, u, S)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if d0 == 0 {
		goto N
	}
	if u == 2 {
		goto bo
	}
	d1 = 0
bp:
	if u == 1 {
		goto bq
	}
	d2 = d1
br:
	hs = Fn16679(m, aj+12, b+160, b+144, d2)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if hs == 0 {
		goto N
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	hu = Fn16524(m, d0, d3)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu != 0 {
		d4 = 1
		goto bs
	}
	Fn14193(m, d3, 23555992)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
N:
	d4 = 0
bs:
	m.G0 = aj + 16
	if d4 != 0 {
		goto o
	}
	Fn15026(m)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	Fn15027(m, 8979854, 1051, 8534029)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	d5 = 0
	Fn15028(m, 34, 524322, d5, d5)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	i = b
	j = f
	k = c
	goto b
ba:
	bH = 0
	goto I
bb:
	bA = 9357258
	bB = bz
bt:
	dH = L + int32(uint32(bB)>>3)&28
	gX = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(dH))) = int32(int64(gX) | int64(dI<<(uint(bB)%32)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dJ != 0 {
		bA = bA + dI
		bB = dJ
		goto bt
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if dK == 0 {
		bF = K
		goto O
	}
	bC = K
	bD = dK
bu:
	gY = *(*int32)(unsafe.Add(a, uint32(L+int32(uint32(bD)>>3)&28)))
	if int32(uint32(gY)>>(uint(bD)%32))&1 == 0 {
		bF = bC
		goto O
	}
	bE = bC + 1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if dL != 0 {
		bC = bE
		bD = dL
		goto bu
	}
	bF = bE
O:
	bH = bF - K
	goto I
bd:
	ai = 0
	goto J
be:
	bJ = v + 1
	bK = bI
bv:
	dN = N + int32(uint32(bK)>>3)&28
	g2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = 1
	*(*int32)(unsafe.Add(a, uint32(dN))) = int32(int64(g2) | int64(dO<<(uint(bK)%32)))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if dP != 0 {
		bJ = bJ + dO
		bK = dP
		goto bv
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if dQ == 0 {
		bO = w
		goto P
	}
	bL = w
	bM = dQ
bw:
	g3 = *(*int32)(unsafe.Add(a, uint32(N+int32(uint32(bM)>>3)&28)))
	if int32(uint32(g3)>>(uint(bM)%32))&1 == 0 {
		bO = bL
		goto P
	}
	bN = bL + 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if dR != 0 {
		bL = bN
		bM = dR
		goto bw
	}
	bO = bN
P:
	ai = bO - w
	goto J
bg:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(w+ai))))
	if g5 == 0 {
		goto bj
	}
	goto bh
bk:
	Fn15026(m)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	Fn15027(m, 8979854, 1041, 8534029)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	dU = 0
	Fn15028(m, 34, 166, dU, dU)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hi
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 9156747
	Fn15024(m, 4, b+80)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	i = b
	j = f
	k = c
	goto b
bm:
	bT = 1
	dY = dV - bT
	if dY != 0 {
		bR = bR + bT
		bS = bS + bT
		dV = dY
		goto bl
	}
	bU = bQ
	goto M
bn:
	Fn15026(m)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	Fn15027(m, 8979854, 1046, 8534029)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	dZ = 0
	Fn15028(m, 34, 116, dZ, dZ)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ho
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hn
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 9156747
	Fn15024(m, 4, b - -64)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	i = b
	j = f
	k = c
	goto b
bo:
	d1 = 16
	goto bp
bq:
	d2 = 4
	goto br
a2:
	ee = -1
	goto a3
an:
	if c == 0 {
		goto bx
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c)))
	ef = h1
by:
	if 0 < ef {
		goto bz
	}
bA:
	fB = 10525
	jx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if jx == fB {
		goto Q
	}
	jy = *(*int32)(unsafe.Add(a, uint32(c)))
	if jy < 2 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fB
	Fn16531(m, c)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	jA = Fn16682(m, c)
	a = m.M
	r = jA
	goto c
bx:
	ef = -1
	goto by
bz:
	T = 0
bB:
	ak = 0
	if c == ak {
		U = ak
		goto p
	}
	if T < 0 {
		U = ak
		goto p
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if h2 <= T {
		U = ak
		goto p
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3+T<<2)))
	U = h4
p:
	eg = *(*int32)(unsafe.Add(a, uint32(U)))
	h5 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if h5&-2 != 2 {
		r = n
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if h6 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	if bW != 0 {
		goto bC
	}
	d = 0
bD:
	Fn16531(m, g)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	if g == 0 {
		goto bE
	}
	ia = *(*int32)(unsafe.Add(a, uint32(g)))
	el = ia
bF:
	if 2 <= el {
		goto bG
	}
bH:
	if g == 0 {
		goto bI
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(g)))
	ff = i7
bJ:
	cn = ff - 1
	aG = 0
	if g == aG {
		l = aG
		goto q
	}
	if cn < 0 {
		l = aG
		goto q
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if i8 <= cn {
		l = aG
		goto q
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(i9+cn<<2)))
	l = ja
q:
	if l == 0 {
		goto h
	}
	jb = *(*int32)(unsafe.Add(a, uint32(l)))
	if jb != 1 {
		goto h
	}
	Q = h - -64
	aH = h + 48
	C = 0
	if l == C {
		D = C
		goto d
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l)))
	switch jc {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
		D = C
	}
d:
	if D != 0 {
		goto bM
	}
bN:
	r = n
	goto c
h:
	fz = T + 1
	if c == 0 {
		goto bO
	}
	jw = *(*int32)(unsafe.Add(a, uint32(c)))
	fA = jw
bP:
	if fz < fA {
		T = fz
		goto bB
	}
	goto bA
bC:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+1)))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	ei = h7 | h8<<8
	if ei == 2 {
		goto bQ
	}
	ej = 0
bR:
	if ei == 1 {
		goto bS
	}
	ek = ej
bT:
	d = ek
	goto bD
bQ:
	ej = 16
	goto bR
bS:
	ek = 4
	goto bT
bE:
	el = -1
	goto bF
bG:
	x = 0
bU:
	al = 0
	if g == al {
		o = al
		goto r
	}
	if x < 0 {
		o = al
		goto r
	}
	ib = *(*int32)(unsafe.Add(a, uint32(g)))
	if ib <= x {
		o = al
		goto r
	}
	ic = *(*int32)(unsafe.Add(a, uint32(g)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ic+x<<2)))
	o = id
r:
	p = x + 1
	am = 0
	if g == am {
		q = am
		goto s
	}
	if p < 0 {
		q = am
		goto s
	}
	ie = *(*int32)(unsafe.Add(a, uint32(g)))
	if ie <= p {
		q = am
		goto s
	}
	ig = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(ig+p<<2)))
	q = ih
s:
	O = h - -64
	an = h + 48
	y = 0
	if o == y {
		z = y
		goto e
	}
	ii = *(*int32)(unsafe.Add(a, uint32(o)))
	switch ii {
	case 0:
		goto bV
	case 1:
		goto bW
	default:
		z = y
	}
e:
	if z == 0 {
		r = n
		goto c
	}
	P = h + 32
	aw = h + 16
	A = 0
	if q == A {
		B = A
		goto f
	}
	iC = *(*int32)(unsafe.Add(a, uint32(q)))
	switch iC {
	case 0:
		goto bX
	case 1:
		goto bY
	default:
		B = A
	}
f:
	if B == 0 {
		r = n
		goto c
	}
	b1 = 0
	if d == b1 {
		b5 = b1
		goto R
	}
	b2 = h - -64
	b3 = h + 48
	eQ = d
bZ:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if eR == eS {
		goto b0
	}
	b5 = eR - eS
R:
	if 0 < b5 {
		r = n
		goto c
	}
	b6 = 0
	if d == b6 {
		ca = b6
		goto S
	}
	b7 = h + 32
	b8 = h + 16
	eU = d
b1:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	if eV == eW {
		goto b2
	}
	ca = eV - eW
S:
	if 0 < ca {
		r = n
		goto c
	}
	cb = 0
	if d == cb {
		cf = cb
		goto T
	}
	cc = h + 48
	cd = h + 32
	eY = d
b3:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	if eZ == e0 {
		goto b4
	}
	cf = eZ - e0
T:
	if 0 <= cf {
		r = n
		goto c
	}
	if d <= 0 {
		goto U
	}
	cg = d + 1
b5:
	e2 = cg + h + 30
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	iW = e3 - 1
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(iW)
	if e3 != 0 {
		goto U
	}
	e4 = cg - 1
	if 2 <= e4 {
		cg = e4
		goto b5
	}
U:
	ch = 0
	if d == ch {
		cl = ch
		goto V
	}
	ci = h + 48
	cj = h + 32
	e5 = d
b6:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if e6 == e7 {
		goto b7
	}
	cl = e6 - e7
V:
	if cl != 0 {
		goto b8
	}
	iX = Fn16679(m, h+12, h - -64, h+16, d)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if iX == 0 {
		goto b9
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i0 = Fn16530(m, g, x, iZ)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	if g == 0 {
		goto t
	}
	if p < 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF <= p {
		goto t
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e9 = i2 + p<<2
	if aF-1 != p {
		goto ca
	}
	fc = aF
	fd = p
cb:
	*(*int32)(unsafe.Add(a, uint32(g))) = fd
	i3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = base.B2i32(i3 != 0) | base.B2i32(fc < 3)
t:
	Fn14193(m, o, 23555992)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	Fn14193(m, q, 23555992)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	cm = x
cc:
	if g == 0 {
		goto cd
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(g)))
	fe = i6
ce:
	if cm < fe-1 {
		x = cm
		goto bU
	}
	goto bH
i:
	eA = d - X
	if eA != 0 {
		goto cf
	}
cg:
	z = 1
	goto e
W:
	ey = *(*int32)(unsafe.Add(a, uint32(bX)))
	if bY == 0 {
		X = ey
		goto i
	}
	ez = an + ey - 1
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	iA = iz | int32(base.Ui32(int32(255))>>(uint(8-bY)%32))
	*(*uint8)(unsafe.Add(a, uint32(ez))) = uint8(iA)
	iB = *(*int32)(unsafe.Add(a, uint32(bX)))
	X = iB
	goto i
bW:
	iq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	W = *(*int32)(unsafe.Add(a, uint32(iq)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(d) < uint32(as) {
		z = y
		goto e
	}
	es = 0
	if as == es {
		at = es
		goto X
	}
	if as != 0 {
		goto ch
	}
ci:
	et = *(*int32)(unsafe.Add(a, uint32(W)))
	is = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eu = is & 7
	if eu == 0 {
		at = et
		goto X
	}
	ev = O + et - 1
	it = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	iu = it & (int32(-1) << (uint(eu) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ev))) = uint8(iu)
	iv = *(*int32)(unsafe.Add(a, uint32(W)))
	at = iv
X:
	ew = d - at
	if ew != 0 {
		goto cj
	}
ck:
	iw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	au = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(d) < uint32(av) {
		z = y
		goto e
	}
	ex = 0
	if av == ex {
		X = ex
		goto i
	}
	if av != 0 {
		goto cl
	}
cm:
	iy = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bX = au
	bY = iy & 7
	goto W
bV:
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(d) < uint32(ao) {
		z = y
		goto e
	}
	em = 0
	if ao == em {
		ap = em
		goto Y
	}
	if ao != 0 {
		goto cn
	}
co:
	en = *(*int32)(unsafe.Add(a, uint32(V)))
	ik = *(*int32)(unsafe.Add(a, uint32(V)+12))
	eo = ik & 7
	if eo == 0 {
		ap = en
		goto Y
	}
	ep = O + en - 1
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	im = il & (int32(-1) << (uint(eo) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(im)
	in = *(*int32)(unsafe.Add(a, uint32(V)))
	ap = in
Y:
	eq = d - ap
	if eq != 0 {
		goto cp
	}
cq:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(d) < uint32(ar) {
		z = y
		goto e
	}
	er = 0
	if ar == er {
		X = er
		goto i
	}
	if ar != 0 {
		goto cr
	}
cs:
	ip = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	bX = aq
	bY = ip & 7
	goto W
cn:
	ij = *(*int32)(unsafe.Add(a, uint32(V)+8))
	base.MemoryCopy(m, O, ij, ao)
	goto co
cp:
	base.MemoryFill(m, O+ap, int32(0), eq)
	goto cq
cr:
	io = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	base.MemoryCopy(m, an, io, ar)
	goto cs
ch:
	ir = *(*int32)(unsafe.Add(a, uint32(W)+8))
	base.MemoryCopy(m, O, ir, as)
	goto ci
cj:
	base.MemoryFill(m, O+at, int32(0), ew)
	goto ck
cl:
	ix = *(*int32)(unsafe.Add(a, uint32(au)+8))
	base.MemoryCopy(m, an, ix, av)
	goto cm
cf:
	base.MemoryFill(m, an+X, int32(255), eA)
	goto cg
j:
	eP = d - aa
	if eP != 0 {
		goto ct
	}
cu:
	B = 1
	goto f
Z:
	eN = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if b0 == 0 {
		aa = eN
		goto j
	}
	eO = aw + eN - 1
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	iU = iT | int32(base.Ui32(int32(255))>>(uint(8-b0)%32))
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(iU)
	iV = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aa = iV
	goto j
bY:
	iK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(iK)))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(d) < uint32(aB) {
		B = A
		goto f
	}
	eH = 0
	if aB == eH {
		aC = eH
		goto aa
	}
	if aB != 0 {
		goto cv
	}
cw:
	eI = *(*int32)(unsafe.Add(a, uint32(Z)))
	iM = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	eJ = iM & 7
	if eJ == 0 {
		aC = eI
		goto aa
	}
	eK = P + eI - 1
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	iO = iN & (int32(-1) << (uint(eJ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(iO)
	iP = *(*int32)(unsafe.Add(a, uint32(Z)))
	aC = iP
aa:
	eL = d - aC
	if eL != 0 {
		goto cx
	}
cy:
	iQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if uint32(d) < uint32(aE) {
		B = A
		goto f
	}
	eM = 0
	if aE == eM {
		aa = eM
		goto j
	}
	if aE != 0 {
		goto cz
	}
cA:
	iS = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bZ = aD
	b0 = iS & 7
	goto Z
bX:
	Y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(d) < uint32(ax) {
		B = A
		goto f
	}
	eB = 0
	if ax == eB {
		ay = eB
		goto ab
	}
	if ax != 0 {
		goto cB
	}
cC:
	eC = *(*int32)(unsafe.Add(a, uint32(Y)))
	iE = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	eD = iE & 7
	if eD == 0 {
		ay = eC
		goto ab
	}
	eE = P + eC - 1
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	iG = iF & (int32(-1) << (uint(eD) % 32))
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(iG)
	iH = *(*int32)(unsafe.Add(a, uint32(Y)))
	ay = iH
ab:
	eF = d - ay
	if eF != 0 {
		goto cD
	}
cE:
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(d) < uint32(aA) {
		B = A
		goto f
	}
	eG = 0
	if aA == eG {
		aa = eG
		goto j
	}
	if aA != 0 {
		goto cF
	}
cG:
	iJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	bZ = az
	b0 = iJ & 7
	goto Z
cB:
	iD = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	base.MemoryCopy(m, P, iD, ax)
	goto cC
cD:
	base.MemoryFill(m, P+ay, int32(0), eF)
	goto cE
cF:
	iI = *(*int32)(unsafe.Add(a, uint32(az)+8))
	base.MemoryCopy(m, aw, iI, aA)
	goto cG
cv:
	iL = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	base.MemoryCopy(m, P, iL, aB)
	goto cw
cx:
	base.MemoryFill(m, P+aC, int32(0), eL)
	goto cy
cz:
	iR = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	base.MemoryCopy(m, aw, iR, aE)
	goto cA
ct:
	base.MemoryFill(m, aw+aa, int32(255), eP)
	goto cu
b0:
	b4 = 1
	eT = eQ - b4
	if eT != 0 {
		b2 = b2 + b4
		b3 = b3 + b4
		eQ = eT
		goto bZ
	}
	b5 = b1
	goto R
b2:
	b9 = 1
	eX = eU - b9
	if eX != 0 {
		b7 = b7 + b9
		b8 = b8 + b9
		eU = eX
		goto b1
	}
	ca = b6
	goto S
b4:
	ce = 1
	e1 = eY - ce
	if e1 != 0 {
		cc = cc + ce
		cd = cd + ce
		eY = e1
		goto b3
	}
	cf = cb
	goto T
b7:
	ck = 1
	e8 = e5 - ck
	if e8 != 0 {
		ci = ci + ck
		cj = cj + ck
		e5 = e8
		goto b6
	}
	cl = ch
	goto V
b8:
	cm = p
	goto cc
b9:
	r = n
	goto c
ca:
	fa = (aF + (p ^ -1)) << 2
	if fa != 0 {
		goto cH
	}
cI:
	fb = *(*int32)(unsafe.Add(a, uint32(g)))
	fc = fb
	fd = fb - 1
	goto cb
cH:
	base.MemoryCopy(m, e9, e9+4, fa)
	goto cI
cd:
	fe = -1
	goto ce
bI:
	ff = -1
	goto bJ
k:
	fu = d - ad
	if fu != 0 {
		goto cJ
	}
cK:
	D = 1
	goto d
ac:
	fs = *(*int32)(unsafe.Add(a, uint32(co)))
	if cp == 0 {
		ad = fs
		goto k
	}
	ft = aH + fs - 1
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	ju = jt | int32(base.Ui32(int32(255))>>(uint(8-cp)%32))
	*(*uint8)(unsafe.Add(a, uint32(ft))) = uint8(ju)
	jv = *(*int32)(unsafe.Add(a, uint32(co)))
	ad = jv
	goto k
bL:
	jk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(jk)))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(d) < uint32(aM) {
		D = C
		goto d
	}
	fm = 0
	if aM == fm {
		aN = fm
		goto ad
	}
	if aM != 0 {
		goto cL
	}
cM:
	fn = *(*int32)(unsafe.Add(a, uint32(ac)))
	jm = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	fo = jm & 7
	if fo == 0 {
		aN = fn
		goto ad
	}
	fp = Q + fn - 1
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	jo = jn & (int32(-1) << (uint(fo) % 32))
	*(*uint8)(unsafe.Add(a, uint32(fp))) = uint8(jo)
	jp = *(*int32)(unsafe.Add(a, uint32(ac)))
	aN = jp
ad:
	fq = d - aN
	if fq != 0 {
		goto cN
	}
cO:
	jq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(jq)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(d) < uint32(aP) {
		D = C
		goto d
	}
	fr = 0
	if aP == fr {
		ad = fr
		goto k
	}
	if aP != 0 {
		goto cP
	}
cQ:
	js = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	co = aO
	cp = js & 7
	goto ac
bK:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(d) < uint32(aI) {
		D = C
		goto d
	}
	fg = 0
	if aI == fg {
		aJ = fg
		goto ae
	}
	if aI != 0 {
		goto cR
	}
cS:
	fh = *(*int32)(unsafe.Add(a, uint32(ab)))
	je = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	fi = je & 7
	if fi == 0 {
		aJ = fh
		goto ae
	}
	fj = Q + fh - 1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(fj))))
	jg = jf & (int32(-1) << (uint(fi) % 32))
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(jg)
	jh = *(*int32)(unsafe.Add(a, uint32(ab)))
	aJ = jh
ae:
	fk = d - aJ
	if fk != 0 {
		goto cT
	}
cU:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(d) < uint32(aL) {
		D = C
		goto d
	}
	fl = 0
	if aL == fl {
		ad = fl
		goto k
	}
	if aL != 0 {
		goto cV
	}
cW:
	jj = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	co = aK
	cp = jj & 7
	goto ac
cR:
	jd = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	base.MemoryCopy(m, Q, jd, aI)
	goto cS
cT:
	base.MemoryFill(m, Q+aJ, int32(0), fk)
	goto cU
cV:
	ji = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	base.MemoryCopy(m, aH, ji, aL)
	goto cW
cL:
	jl = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	base.MemoryCopy(m, Q, jl, aM)
	goto cM
cN:
	base.MemoryFill(m, Q+aN, int32(0), fq)
	goto cO
cP:
	jr = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	base.MemoryCopy(m, aH, jr, aP)
	goto cQ
cJ:
	base.MemoryFill(m, aH+ad, int32(255), fu)
	goto cK
bM:
	cq = 0
	if d == cq {
		cu = cq
		goto af
	}
	cr = h - -64
	cs = h + 48
	fv = d
cX:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if fw == fx {
		goto cY
	}
	cu = fw - fx
af:
	if cu <= 0 {
		goto h
	}
	goto bN
cY:
	ct = 1
	fy = fv - ct
	if fy != 0 {
		cr = cr + ct
		cs = cs + ct
		fv = fy
		goto cX
	}
	cu = cq
	goto af
bO:
	fA = -1
	goto bP
}
func Fn20144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dX, b, bz, am, bA, z, d, an, D, A, bB, bC, bD, bE, bF, bG int32
	var ao, bH, E, F, aJ, aK, bI, aL, aM, j, G, e, q, aN, H, bJ int32
	var bK, bL, bM, bN, bO, ap, bP, bQ, I, aO, bR, bS, bT, r, s, bU int32
	var aq, aP, bV, bW, bX, bY, bZ, b0, aQ, b1, J, K, b2, b3, dY, b4 int32
	var aR, aS, b5, aT, b6, dZ, L, b7, b8, d0, b9, d1, N, aU, ca, cb int32
	var cc, aV, cd, ar, ce, cf, d2, cg, aW, ch, aX, ci, t, d3, as, O int32
	var P, cj, ck, cl, cm, cn, co, aY, cp, Q, R, aZ, a0, cq, u, S int32
	var cr, d4, d5, T, a1, cs, ct, cu, cv, cw, cx, at, cy, k, U, a2 int32
	var a3, a4, l, n, o, au, a5, av, a6, cz, cA, cB, cC, cD, cE, a7 int32
	var cF, V, W, a8, a9, cG, aw, v, X, ba, cH, cI, cJ, cK, cL, cM int32
	var ax, cN, Y, Z, bb, bc, ay, bd, az, B, aa, be, cO, cP, cQ, cR int32
	var cS, cT, aA, cU, ab, ac, bf, cV, cW, cX, cY, cZ, c0, bg, c1, c2 int32
	var ad, bh, c3, c4, c5, aB, ae, c6, d6, d7, bi, aC, af, ag, ah, c7 int32
	var bj, c8, c9, da, db, dc, dd, aD, de, df, ai, bk, dg, dh, di, f int32
	var g, h, i, w, x, aE, C, aj, dj, aF, dk, dl, dm, dn, do, dp int32
	var bl, dq, dr, ak, bm, ds, dt, du, dv, dw, dx, dy, dz, bn, bo, bp int32
	var aG, bq, dA, dB, dC, dD, dE, dF, br, dG, dH, al, bs, dI, dJ, dK int32
	var d8, d9, ea, dL, dM, eb, y, dN, ec, p, bt, ed, ee, bu, bv, dO int32
	var ef, dP, dQ, dR, bw, bx, eg, by, dS, aH, dT, eh, dU, dV, dW, c int32
	var aI int64
	dX = m.G0
	b = dX - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	z = l0
	d = l1
	an = 0
e:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	A = z + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	if base.I32_extend8_s(D) < 0 {
		goto q
	}
	aK = D
	bI = A
r:
	if aK == 0 {
		goto s
	}
	aL = aK
	aM = bI
t:
	if aL == bz {
		goto u
	}
	j = aM
	G = aL
i:
	if l3 == G {
		goto v
	}
	l = j
	n = G
	o = an
f:
	au = d + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 192 <= uint32(a5) {
		goto w
	}
	aB = au
	ae = a5
x:
	if ae == n {
		z = l
		d = aB
		an = o
		goto e
	}
	if bA == 0 {
		goto m
	}
	if 127 < uint32(ae|n) {
		goto m
	}
	c6 = 255
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(n&c6)+uint32(_consts[61]))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ae&c6)+uint32(_consts[61]))))
	if d6 == d7 {
		z = l
		d = aB
		an = o
		goto e
	}
m:
	bi = 1
	if n != am {
		c = bi
		goto a
	}
	if ae == 0 {
		c = bi
		goto a
	}
	if l != o {
		z = l
		d = aB
		an = o
		goto e
	}
	c = bi
a:
	m.G0 = b + 16
	return c
y:
	if bA != 0 {
		goto z
	}
	dL = 0
	dM = t
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(dL)
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(dM)
	eb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = e
B:
	dN = b + 9
	ec = m.G0
	p = ec - 32
	m.G0 = p
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if bt != 0 {
		goto C
	}
D:
	ee = Fn28014(m, y, base.I32_extend8_s(bt))
	a = m.M
	aH = ee
j:
	m.G0 = p + 32
	dT = aH - y + y
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if eh == 0 {
		goto E
	}
	dU = 1
	dV = dT + dU
	dW = Fn20144(m, eb, dV, l2, l3)
	a = m.M
	if dW == dU {
		y = dV
		goto B
	}
	c = dW
	goto a
F:
	c = 1
	goto a
g:
	goto F
b:
	w = f
	x = g
	aE = 0
	C = h
n:
	if x != 45 {
		goto G
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aj == 93 {
		goto h
	}
	if aE == 0 {
		goto h
	}
	if aj == 0 {
		goto h
	}
	dj = 1
	aF = w + dj
	if 192 <= uint32(aj) {
		goto H
	}
	dv = aF
	dw = aj
I:
	if uint32(v) <= uint32(dw) {
		goto J
	}
	dx = C
K:
	if uint32(v) < uint32(aE) {
		goto L
	}
	dy = dx
M:
	bn = dv
	bo = 0
	bp = dy
N:
	aG = bn + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if uint32(bq) < 192 {
		w = aG
		x = bq
		aE = bo
		C = bp
		goto n
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[62]))))
	dB = int32(*(*int8)(unsafe.Add(a, uint32(aG))))
	if dB <= -65 {
		goto O
	}
	dH = aG
	al = dA
P:
	bs = 65533
	if al&-2048 == 55296 {
		goto Q
	}
	dI = al
R:
	if uint32(al) < 128 {
		goto S
	}
	dJ = dI
T:
	if al&-2 == 65534 {
		goto U
	}
	dK = dJ
V:
	w = dH
	x = dK
	aE = bo
	C = bp
	goto n
k:
	if aC != 93 {
		goto W
	}
	ah = af + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	c7 = base.B2i32(v == 93)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32(bj) < 192 {
		f = ah
		g = bj
		h = c7
		i = ag
		goto b
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[62]))))
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(ah))))
	if c9 <= -65 {
		goto X
	}
	df = ah
	ai = c8
Y:
	bk = 65533
	if ai&-2048 == 55296 {
		goto Z
	}
	dg = ai
aa:
	if uint32(ai) < 128 {
		goto ab
	}
	dh = dg
ac:
	if ai&-2 == 65534 {
		goto ad
	}
	di = dh
ae:
	f = df
	g = di
	h = c7
	i = ag
	goto b
w:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[62]))))
	cW = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	if -65 < cW {
		goto af
	}
	cX = au
	cY = cV
	cZ = cW
ag:
	c0 = cZ&63 | cY<<6
	bg = cX + 1
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	if c1 < -64 {
		cX = bg
		cY = c0
		cZ = c1
		goto ag
	}
	c2 = bg
	ad = c0
ah:
	bh = 65533
	if ad&-2048 == 55296 {
		goto ai
	}
	c3 = ad
aj:
	if uint32(ad) < 128 {
		goto ak
	}
	c4 = c3
al:
	if ad&-2 == 65534 {
		goto am
	}
	c5 = c4
an:
	aB = c2
	ae = c5
	goto x
ao:
	av = d + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(a6) < 192 {
		goto ap
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[62]))))
	cA = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if -65 < cA {
		goto aq
	}
	cB = cz
	cC = av
	cD = cA
ar:
	cE = cD&63 | cB<<6
	a7 = cC + 1
	cF = int32(*(*int8)(unsafe.Add(a, uint32(a7))))
	if cF < -64 {
		cB = cE
		cC = a7
		cD = cF
		goto ar
	}
	V = cE
	W = a7
as:
	a8 = 65533
	if V&-2 == 65534 {
		aw = W
		v = a8
		goto l
	}
	if uint32(V) < 128 {
		aw = W
		v = a8
		goto l
	}
	if V&-2048 == 55296 {
		aw = W
		v = a8
		goto l
	}
	a9 = V
	cG = W
at:
	if a9 == 0 {
		goto g
	}
	aw = cG
	v = a9
l:
	X = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 192 <= uint32(ba) {
		goto au
	}
	ay = X
	bd = ba
av:
	az = 0
	if bd != 94 {
		goto aw
	}
	B = 1
	aa = ay + B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if uint32(be) < 192 {
		aC = be
		af = aa
		ag = B
		goto k
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[62]))))
	cP = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if cP <= -65 {
		goto ax
	}
	ab = cO
	ac = aa
ay:
	bf = 65533
	if ab&-2 == 65534 {
		goto az
	}
	if uint32(ab) < 128 {
		goto aA
	}
	if ab&-2048 != 55296 {
		aC = ab
		af = ac
		ag = B
		goto k
	}
	f = ac
	g = bf
	h = az
	i = B
	goto b
v:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if d5 != 0 {
		goto ao
	}
	T = j + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 192 <= uint32(a1) {
		goto aB
	}
	a3 = T
	a4 = a1
aC:
	if a4 == 0 {
		goto g
	}
	l = a3
	n = a4
	o = a3
	goto f
s:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	c = base.B2i32(d4 != 0)
	goto a
u:
	e = d
	q = aM
c:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	H = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	if uint32(aN) < 192 {
		goto aD
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[62]))))
	bK = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if bK <= -65 {
		goto aE
	}
	bQ = H
	I = bJ
aF:
	aO = 65533
	if I&-2048 == 55296 {
		goto aG
	}
	bR = I
aH:
	if uint32(I) < 128 {
		goto aI
	}
	bS = bR
aJ:
	if I&-2 == 65534 {
		goto aK
	}
	bT = bS
aL:
	r = bT
	s = bQ
aM:
	bU = 0
	if base.B2i32(base.B2i32(am != 0)&base.B2i32(r == am) == bU)&base.B2i32(r != bz) == bU {
		goto aN
	}
	if r == 0 {
		goto aO
	}
	if l3 != r {
		t = r
		goto o
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if dY != 0 {
		goto aP
	}
	aR = b + 12
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	b5 = aS + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = b5
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if 192 <= uint32(aT) {
		goto aQ
	}
	aV = aT
aR:
	if aV != 0 {
		t = aV
		goto o
	}
	c = 2
	goto a
q:
	if uint32(D) < 192 {
		aL = D
		aM = A
		goto t
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[62]))))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if bC <= -65 {
		goto aS
	}
	E = bB
	F = A
aT:
	aJ = 65533
	if E&-2 == 65534 {
		j = F
		G = aJ
		goto i
	}
	if uint32(E) < 128 {
		j = F
		G = aJ
		goto i
	}
	if E&-2048 == 55296 {
		j = F
		G = aJ
		goto i
	}
	aK = E
	bI = F
	goto r
aS:
	bD = bC
	bE = bB
	bF = A
aU:
	bG = bD&63 | bE<<6
	ao = bF + 1
	bH = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	if bH < -64 {
		bD = bH
		bE = bG
		bF = ao
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	E = bG
	F = ao
	goto aT
aD:
	r = aN
	s = H
	goto aM
aE:
	bL = H
	bM = bJ
	bN = bK
aV:
	bO = bN&63 | bM<<6
	ap = bL + 1
	bP = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if bP < -64 {
		bL = ap
		bM = bO
		bN = bP
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bQ = ap
	I = bO
	goto aF
aG:
	bR = aO
	goto aH
aI:
	bS = aO
	goto aJ
aK:
	bT = aO
	goto aL
aN:
	if r != am {
		q = s
		goto c
	}
	aq = e + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(aP) < 192 {
		goto aW
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[62]))))
	bW = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if -65 < bW {
		goto aX
	}
	bX = bV
	bY = aq
	bZ = bW
aY:
	b0 = bZ&63 | bX<<6
	aQ = bY + 1
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(aQ))))
	if b1 < -64 {
		bX = b0
		bY = aQ
		bZ = b1
		goto aY
	}
	J = b0
	K = aQ
aZ:
	if J&-2 == 65534 {
		e = K
		q = s
		goto c
	}
	if uint32(J) < 128 {
		e = K
		q = s
		goto c
	}
	if J&-2048 == 55296 {
		e = K
		q = s
		goto c
	}
	b2 = J
	b3 = K
a0:
	if b2 != 0 {
		e = b3
		q = s
		goto c
	}
	c = 2
	goto a
aW:
	b2 = aP
	b3 = aq
	goto a0
aX:
	J = bV
	K = aq
	goto aZ
aO:
	c = 0
	goto a
o:
	if uint32(t) < 128 {
		goto y
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = e
p:
	O = as + 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if 0 <= base.I32_extend8_s(P) {
		goto a1
	}
	if uint32(P) < 192 {
		goto a2
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[62]))))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if -65 < ck {
		goto a3
	}
	cl = cj
	cm = O
	cn = ck
a4:
	co = cn&63 | cl<<6
	aY = cm + 1
	cp = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if cp < -64 {
		cl = co
		cm = aY
		cn = cp
		goto a4
	}
	Q = co
	R = aY
a5:
	aZ = 65533
	if Q&-2 == 65534 {
		u = R
		S = aZ
		goto d
	}
	if uint32(Q) < 128 {
		u = R
		S = aZ
		goto d
	}
	if Q&-2048 == 55296 {
		u = R
		S = aZ
		goto d
	}
	a0 = Q
	cq = R
a6:
	if a0 != 0 {
		u = cq
		S = a0
		goto d
	}
	c = 2
	goto a
a7:
	cd = b4
	ar = e
a8:
	ce = Fn20144(m, s-1, ar, l2, l3)
	a = m.M
	if ce != 1 {
		c = ce
		goto a
	}
	if uint32(cd&255) < 192 {
		goto a9
	}
	cg = ar
ba:
	aW = cg + 1
	ch = int32(*(*int8)(unsafe.Add(a, uint32(aW))))
	if ch < -64 {
		cg = aW
		goto ba
	}
	aX = ch
	ci = aW
bb:
	if aX&255 != 0 {
		cd = aX
		ar = ci
		goto a8
	}
	c = 2
	goto a
aP:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if b4 != 0 {
		goto a7
	}
	c = 2
	goto a
aQ:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[62]))))
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(b5))))
	if dZ <= -65 {
		goto bc
	}
	N = b6
bd:
	aU = 65533
	if N&-2048 == 55296 {
		goto be
	}
	ca = N
bf:
	if uint32(N) < 128 {
		goto bg
	}
	cb = ca
bh:
	if N&-2 == 65534 {
		goto bi
	}
	cc = cb
bj:
	aV = cc
	goto aR
bc:
	L = aS + 2
	b7 = b6
bk:
	*(*int32)(unsafe.Add(a, uint32(aR))) = L
	b8 = 1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(L-b8))))
	b9 = d0&63 | b7<<6
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if d1 < -64 {
		L = L + b8
		b7 = b9
		goto bk
	}
	N = b9
	goto bd
be:
	ca = aU
	goto bf
bg:
	cb = aU
	goto bh
bi:
	cc = aU
	goto bj
a9:
	cf = ar + 1
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	aX = d2
	ci = cf
	goto bb
bl:
	c = cr
	goto a
d:
	if t != S {
		as = u
		goto p
	}
	cr = Fn20144(m, d3, u, l2, l3)
	a = m.M
	if cr == 1 {
		as = u
		goto p
	}
	goto bl
a1:
	a0 = P
	cq = O
	goto a6
a2:
	u = O
	S = P
	goto d
a3:
	Q = cj
	R = O
	goto a5
aB:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[62]))))
	ct = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	if ct <= -65 {
		goto bm
	}
	k = T
	U = cs
bn:
	a2 = 65533
	if U&-2 == 65534 {
		goto bo
	}
	if uint32(U) < 128 {
		goto bp
	}
	if U&-2048 == 55296 {
		l = k
		n = a2
		o = k
		goto f
	}
	a3 = k
	a4 = U
	goto aC
bm:
	cu = T
	cv = cs
	cw = ct
bq:
	cx = cw&63 | cv<<6
	at = cu + 1
	cy = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	if cy < -64 {
		cu = at
		cv = cx
		cw = cy
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	k = at
	U = cx
	goto bn
bo:
	l = k
	n = a2
	o = k
	goto f
bp:
	l = k
	n = a2
	o = k
	goto f
ap:
	a9 = a6
	cG = av
	goto at
aq:
	V = cz
	W = av
	goto as
au:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[62]))))
	cI = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if cI <= -65 {
		goto br
	}
	Y = X
	Z = cH
bs:
	bb = 0
	bc = 65533
	if Z&-2 == 65534 {
		goto bt
	}
	if uint32(Z) < 128 {
		goto bu
	}
	if Z&-2048 == 55296 {
		f = Y
		g = bc
		h = 0
		i = bb
		goto b
	}
	ay = Y
	bd = Z
	goto av
br:
	cJ = X
	cK = cI
	cL = cH
bv:
	cM = cK&63 | cL<<6
	ax = cJ + 1
	cN = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if cN < -64 {
		cJ = ax
		cK = cN
		cL = cM
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	Y = ax
	Z = cM
	goto bs
bt:
	f = Y
	g = bc
	h = 0
	i = bb
	goto b
bu:
	f = Y
	g = bc
	h = 0
	i = bb
	goto b
aw:
	aC = bd
	af = ay
	ag = 0
	goto k
ax:
	cQ = cP
	cR = cO
	cS = aa
bw:
	cT = cQ&63 | cR<<6
	aA = cS + 1
	cU = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	if cU < -64 {
		cQ = cU
		cR = cT
		cS = aA
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	ab = cT
	ac = aA
	goto ay
az:
	f = ac
	g = bf
	h = az
	i = B
	goto b
aA:
	f = ac
	g = bf
	h = az
	i = B
	goto b
af:
	c2 = au
	ad = cV
	goto ah
ai:
	c3 = bh
	goto aj
ak:
	c4 = bh
	goto al
am:
	c5 = bh
	goto an
W:
	f = af
	g = aC
	h = az
	i = ag
	goto b
X:
	da = ah
	db = c8
	dc = c9
bx:
	dd = dc&63 | db<<6
	aD = da + 1
	de = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if de < -64 {
		da = aD
		db = dd
		dc = de
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	df = aD
	ai = dd
	goto Y
Z:
	dg = bk
	goto aa
ab:
	dh = bk
	goto ac
ad:
	di = bk
	goto ae
h:
	if x == v {
		goto by
	}
	dz = C
bz:
	bn = w
	bo = x
	bp = dz
	goto N
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	if C != i {
		z = w
		d = aw
		goto e
	}
	goto g
G:
	if x == 0 {
		goto g
	}
	if x == 93 {
		goto bA
	}
	goto h
H:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[62]))))
	dl = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if dl <= -65 {
		goto bB
	}
	dr = aF
	ak = dk
bC:
	bm = 65533
	if ak&-2048 == 55296 {
		goto bD
	}
	ds = ak
bE:
	if uint32(ak) < 128 {
		goto bF
	}
	dt = ds
bG:
	if ak&-2 == 65534 {
		goto bH
	}
	du = dt
bI:
	dv = dr
	dw = du
	goto I
bB:
	dm = aF
	dn = dk
	do = dl
bJ:
	dp = do&63 | dn<<6
	bl = dm + 1
	dq = int32(*(*int8)(unsafe.Add(a, uint32(bl))))
	if dq < -64 {
		dm = bl
		dn = dp
		do = dq
		goto bJ
	}
	dr = bl
	ak = dp
	goto bC
bD:
	ds = bm
	goto bE
bF:
	dt = bm
	goto bG
bH:
	du = bm
	goto bI
J:
	dx = dj
	goto K
L:
	dy = C
	goto M
by:
	dz = 1
	goto bz
O:
	dC = aG
	dD = dA
	dE = dB
bK:
	dF = dE&63 | dD<<6
	br = dC + 1
	dG = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	if dG < -64 {
		dC = br
		dD = dF
		dE = dG
		goto bK
	}
	dH = br
	al = dF
	goto P
Q:
	dI = bs
	goto R
S:
	dJ = bs
	goto T
U:
	dK = bs
	goto V
z:
	d8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(d8)
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[61]))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[63]))))
	dL = d9
	dM = (ea ^ -1 | -33) & t
	goto A
bL:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aI
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aI
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(p))) = aI
	bu = b + 10
	bv = bt
bM:
	dO = p + int32(uint32(bv)>>3)&28
	ef = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(dO))) = int32(int64(ef) | int64(dP<<(uint(bv)%32)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if dQ != 0 {
		bu = bu + dP
		bv = dQ
		goto bM
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if dR == 0 {
		aH = y
		goto j
	}
	bw = y
	bx = dR
bN:
	eg = *(*int32)(unsafe.Add(a, uint32(p+int32(uint32(bx)>>3)&28)))
	if int32(uint32(eg)>>(uint(bx)%32))&1 != 0 {
		aH = bw
		goto j
	}
	by = bw + 1
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if dS != 0 {
		bw = by
		bx = dS
		goto bN
	}
	aH = by
	goto j
C:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+1)))
	if ed != 0 {
		goto bL
	}
	goto D
E:
	c = 2
	goto a
}
func Fn21407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dv, b, e, aE, dw, dx, aF, t, bG, dy, dz, dA, j, dB, aG, bH int32
	var dC, bI, dD, bJ, bK, dE, dF, dG, bL, bM, dH, bN, aH, dI, bO, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, v, bP, dR, dS, bQ, dT, dU, dV, dW int32
	var dX, dY, dZ, d0, w, d1, f, d2, d3, d4, bR, d5, d6, d7, d8, bS int32
	var d9, ea, bT, eb, ec, ed, ee, ef, eg, eh, ei, bU, ej, ek, el, em int32
	var en, eo, bV, ep, eq, bW, er, es, et, bX, eu, ev, ew, aI, aJ, bY int32
	var z, L, aK, ex, bZ, b0, b1, b2, ey, ez, eA, eB, eC, b3, aL, V int32
	var eD, eE, eF, aM, eG, eH, aN, b4, x, b5, aO, k, b6, b7, eI, b8 int32
	var b9, ca, eJ, eK, aP, cb, cc, eL, aQ, aR, cd, eM, ce, aS, W, cf int32
	var cg, ch, eN, ci, cj, ck, eO, eP, aT, cl, cm, eQ, aU, aV, cn, eR int32
	var co, aW, N, cp, cq, cr, eS, cs, ct, cu, eT, eU, aX, cv, cw, eV int32
	var aY, aZ, cx, eW, cy, a0, X, Y, cz, eX, a1, eY, eZ, e0, Z, e1 int32
	var e2, cA, a2, e3, e4, e5, e6, cB, cC, e7, e8, cD, e9, fa, fb, u int32
	var aa, a3, fc, g, a4, cE, ab, cF, a5, ac, A, B, O, cG, cH, ad int32
	var cI, a6, a7, a8, a9, ae, ba, cJ, fd, af, fe, cK, d, bb, p, h int32
	var cL, cM, l, i, ff, bc, ag, cN, fg, bd, ah, cO, fh, be, ai, cP int32
	var fi, cQ, bf, bg, cR, aj, P, fj, bh, ak, fk, bi, al, fl, bj, am int32
	var fm, cS, bk, cT, an, ao, C, D, E, fn, cU, cV, n, o, q, Q int32
	var fo, bl, cW, bm, cX, F, G, ap, aq, ar, cY, as, cZ, at, bn, bo int32
	var au, bp, bq, c0, fp, s, av, H, R, fq, y, I, br, c1, bs, aw int32
	var ax, ay, c2, c3, fr, az, c4, fs, c5, ft, c6, fu, bt, bu, bv, c7 int32
	var aA, fv, fw, bw, c8, c, fx, c9, fy, fz, da, fA, bx, fB, fC, fD int32
	var db, by, dc, bz, aB, fE, dd, fF, fG, fH, de, fI, fJ, fK, df, dg int32
	var bA, fL, fM, fN, dh, fO, di, fP, fQ, fR, fS, fT, fU, fV, fW, r int32
	var S, aC, fX, fY, bB, dj, dk, J, T, bC, fZ, dl, dm, dn, do, f0 int32
	var f1, f2, f3, dp, bD, aD, f4, f5, f6, f7, f8, bE, f9, ga, dq, gb int32
	var dr, ds, bF, gc, gd, U, ge, dt, gf, gg, gh, gi, gj int32
	var gk, gl, K, du, gm, gn, gp, gq int64
	_, _, _, _, _ = dF, e1, fB, f2, f8
	dv = m.G0
	b = dv - 752
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aE = l1 + 1056
	Fn22200(m, aE)
	a = m.M
	gk = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(e)+184)) = gl
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+376))
	if dw == 0 {
		goto R
	}
S:
	aF = e + 16
	t = e + 80
	bG = Fn21404(m, l1, aF, t)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+376))
	if dz == 0 {
		goto T
	}
U:
	if bG != 0 {
		r = bG
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+236)))
	*(*uint8)(unsafe.Add(a, uint32(j)+180)) = uint8(dB)
	aG = j + 84
	bH = 1
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(j)+32)))
	switch dC - bH {
	case 0:
		goto V
	default:
		bL = bH
	case 2:
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(j)+232)) = 5
	bM = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+176)) = uint16(bM)
	*(*uint8)(unsafe.Add(a, uint32(j)+84)) = uint8(bM)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	Fn21514(m, l1, 8958114, b+16)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	r = 2
e:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if S == -1 {
		U = r
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aC != 0 {
		goto Y
	}
Z:
	f8 = Fn12030(m, S)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	U = r
v:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ge&8 == 0 {
		goto h
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if dt != 0 {
		goto ab
	}
	if l0 == 0 {
		goto h
	}
ac:
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	if gh <= 0 {
		goto h
	}
	gi = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	Fn21519(m, l1, l0, 8953083, b)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
h:
	m.G0 = b + 752
	return U
R:
	dx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dx | 16384
	goto S
a:
	return 0
T:
	dA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = dA & -16385
	goto U
A:
	bE = 0
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+237)))
	ga = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ga&-24577 != 5 {
		goto ad
	}
	dq = bE
ae:
	gb = f9&247 | dq
	*(*uint8)(unsafe.Add(a, uint32(e)+237)) = uint8(gb)
	if aM == 0 {
		U = bE
		goto v
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ds = 0
	*(*uint16)(unsafe.Add(a, uint32(dr)+178)) = uint16(ds)
	*(*uint8)(unsafe.Add(a, uint32(dr)+130)) = uint8(ds)
	bF = l1 + 1056
	Fn22200(m, bF)
	a = m.M
	gp = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+208)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(e)+200)) = gq
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	gd = gc | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(gd)
	U = bE
	goto v
w:
	*(*uint16)(unsafe.Add(a, uint32(j)+176)) = uint16(aH)
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dI&8 == 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bO != 0 {
		goto af
	}
ag:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+176)))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e + 84
	Fn21517(m, l1, 9226375, b+144)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
B:
	dM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dM != 1 {
		goto x
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if dN&-24577 != 6 {
		goto x
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	if dO < 0 {
		goto ah
	}
ai:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1033)))
	if d0&32 == 0 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	d1 = m.G0
	f = d1 - 48
	m.G0 = f
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+1033))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = int32(uint32(d2)>>5) & 1
	d3 = Fn12023(m, w, 2147483647, 9, f+44, 4)
	a = m.M
	if d3 < 0 {
		goto aj
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+988))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = d8 & 2147483647
	bS = 4
	d9 = Fn12023(m, w, 6, bS, f+44, bS)
	a = m.M
	if 0 <= d9 {
		goto i
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ea&8 == 0 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bT != 0 {
		goto ak
	}
	if l0 == 0 {
		goto i
	}
al:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	if ed <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	ee = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ee
	Fn21519(m, l1, l0, 8957199, f+32)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
i:
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+992))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = eg & 2147483647
	eh = Fn12023(m, w, 6, 5, f+44, 4)
	a = m.M
	if 0 <= eh {
		goto j
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ei&8 == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bU != 0 {
		goto am
	}
	if l0 == 0 {
		goto j
	}
an:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)+8))
	if el <= 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = w
	em = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = em
	Fn21519(m, l1, l0, 8957106, f+16)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
j:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+996))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = eo & 2147483647
	bV = 6
	ep = Fn12023(m, w, bV, bV, f+44, 4)
	a = m.M
	if 0 <= ep {
		goto c
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if eq&8 == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bW != 0 {
		goto ao
	}
	if l0 == 0 {
		goto c
	}
ap:
	es = *(*int32)(unsafe.Add(a, uint32(l0)))
	et = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if et <= 0 {
		goto c
	}
	bX = 8957061
aq:
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	eu = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = eu
	Fn21519(m, l1, l0, bX, f)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
c:
	m.G0 = f + 48
x:
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if ew == 0 {
		goto ar
	}
	aI = 0
	aJ = b + 432
	bY = 16396
	*(*uint16)(unsafe.Add(a, uint32(aJ)+4)) = uint16(aI)
	if l1 == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z == 0 {
		goto n
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(z)+84)))
	if L == 0 {
		goto as
	}
	aK = L << 1
at:
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(aK+(z+84)))))
	if bY == ex {
		goto n
	}
	bZ = aK - 2
	if bZ != 0 {
		aK = bZ
		goto at
	}
	if 14 < uint32(L) {
		goto n
	}
	b0 = L
au:
	b1 = 1
	*(*uint16)(unsafe.Add(a, uint32(z+b0<<(uint(b1)%32))+86)) = uint16(bY)
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z
	b2 = L + b1
	*(*uint16)(unsafe.Add(a, uint32(z)+84)) = uint16(b2)
	*(*uint16)(unsafe.Add(a, uint32(aJ)+4)) = uint16(b2)
n:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+372))
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	eB = m.T0[eA].(func(*base.Module, int32, int32, int32) int32)(m, ey, ez, 0)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	b3 = b + 432
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+4)))
	if aL == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(b3)))
	if V == 0 {
		goto o
	}
	eD = *(*int32)(unsafe.Add(a, uint32(V)))
	if eD != 764702 {
		goto o
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(V)+84)))
	if uint32(eE) < uint32(aL) {
		goto o
	}
	eF = aL - 1
	*(*uint16)(unsafe.Add(a, uint32(V)+84)) = uint16(eF)
o:
	switch eB {
	case 0:
		aM = aI
		goto y
	default:
	case 2:
		goto av
	}
	r = 42
	goto e
aw:
	bN = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bN)
	aH = bN
	goto w
W:
	dE = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if uint32(dE) < 3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j + 34
	dF = Fn21683(m, aG, 46, 8580673, b+160)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	aH = 0
	goto w
V:
	bI = Fn22175(m, 1, j+36, aG, 46)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bI != 0 {
		bL = bI
		goto X
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+34)))
	bK = 8
	aH = (bJ<<(uint(bK)%32) | int32(uint32(bJ)>>(uint(bK)%32))) & 65535
	goto w
af:
	dJ = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if dJ <= 0 {
		goto B
	}
	goto ag
ah:
	dP = *(*int32)(unsafe.Add(a, uint32(t)))
	dQ = m.G0
	v = dQ - 288
	m.G0 = v
	bP = 1
	*(*int32)(unsafe.Add(a, uint32(v)+284)) = bP
	dR = Fn12023(m, dP, 6, bP, v+284, 4)
	a = m.M
	if l1 == 0 {
		goto g
	}
	if 0 <= dR {
		goto g
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dS&8 == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bQ != 0 {
		goto ax
	}
	if l0 == 0 {
		goto g
	}
ay:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	if dV <= 0 {
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, _consts[64]))
	dX = Fn22183(m, dW, v+16, 256)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dX
	Fn21519(m, l1, l0, 8577876, v)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
g:
	m.G0 = v + 288
	goto ai
ax:
	if l0 == 0 {
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if 0 < dT {
		goto ay
	}
	goto g
aj:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if d4&8 == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if bR != 0 {
		goto az
	}
	if l0 == 0 {
		goto c
	}
aA:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	if d7 <= 0 {
		goto c
	}
	bX = 8957153
	goto aq
az:
	if l0 == 0 {
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if 0 < d5 {
		goto aA
	}
	goto c
ak:
	if l0 == 0 {
		goto i
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if 0 < eb {
		goto al
	}
	goto i
am:
	if l0 == 0 {
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if 0 < ej {
		goto an
	}
	goto j
ao:
	if l0 == 0 {
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if 0 < er {
		goto ap
	}
	goto c
z:
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+376))
	if fS == 0 {
		goto A
	}
	fT = *(*int32)(unsafe.Add(a, uint32(t)))
	fU = Fn22177(m, fT)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if 0 <= fU {
		goto A
	}
	fW = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = fW
	r = 1
	goto e
C:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if fO&8 == 0 {
		goto D
	}
	di = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if di != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dh & 65535
	Fn21517(m, l1, 8429869, b+48)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
D:
	fR = *(*int32)(unsafe.Add(a, uint32(b4)+440))
	*(*int32)(unsafe.Add(a, uint32(b4)+440)) = fR | 4096
	goto z
y:
	eG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if eG != 1 {
		goto z
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+236)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+80))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1012)))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1014)))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = aO
	k = l1 + 780
	b6 = 30
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+62)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+uint32(_consts[65]))))
	b9 = b8 & b6
	ca = *(*int32)(unsafe.Add(a, uint32(b7+b9<<2)))
	if ca == aO {
		goto aD
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = b9
	cb = ca
	cc = aO
aE:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(aP+eJ))))
	if eL == b6 {
		aS = cb
		goto E
	}
	aQ = 0
	aR = (aP + 1) & b8
	cd = *(*int32)(unsafe.Add(a, uint32(b7+aR<<2)))
	if cd == aQ {
		aS = aQ
		goto E
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(aR+eK))))
	ce = cc + 1
	if uint32(ce&255) <= uint32(eM) {
		aP = aR
		cb = cd
		cc = ce
		goto aE
	}
	aS = aQ
E:
	W = aS
aF:
	cf = 31
	cg = 0
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+62)))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[65]))))
	cj = ci & cf
	ck = *(*int32)(unsafe.Add(a, uint32(ch+cj<<2)))
	if ck == cg {
		goto aG
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aT = cj
	cl = ck
	cm = cg
aH:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aT+eO))))
	if eQ == cf {
		aW = cl
		goto F
	}
	aU = 0
	aV = (aT + 1) & ci
	cn = *(*int32)(unsafe.Add(a, uint32(ch+aV<<2)))
	if cn == aU {
		aW = aU
		goto F
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aV+eP))))
	co = cm + 1
	if uint32(co&255) <= uint32(eR) {
		aT = aV
		cl = cn
		cm = co
		goto aH
	}
	aW = aU
F:
	N = aW
aI:
	cp = 32
	cq = 0
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+62)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(eS)+uint32(_consts[65]))))
	ct = cs & cp
	cu = *(*int32)(unsafe.Add(a, uint32(cr+ct<<2)))
	if cu == cq {
		goto aJ
	}
	eT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = ct
	cv = cu
	cw = cq
aK:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(aX+eT))))
	if eV == cp {
		a0 = cv
		goto G
	}
	aY = 0
	aZ = (aX + 1) & cs
	cx = *(*int32)(unsafe.Add(a, uint32(cr+aZ<<2)))
	if cx == aY {
		a0 = aY
		goto G
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+eU))))
	cy = cw + 1
	if uint32(cy&255) <= uint32(eW) {
		aX = aZ
		cv = cx
		cw = cy
		goto aK
	}
	a0 = aY
G:
	X = a0
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = 1
	if N != 0 {
		goto aM
	}
	Y = W
aN:
	cz = W | (X | Y)
	if cz|x == 0 {
		goto z
	}
	if Y != 0 {
		goto aO
	}
aP:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = K
	if cz != 0 {
		goto aQ
	}
	fz = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+704)) = uint16(fz)
	da = 8
	fA = (x<<(uint(da)%32) | int32(uint32(x)>>(uint(da)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+706)) = uint16(fA)
aR:
	bx = 16
aS:
	fB = Fn12023(m, aN, 0, 24, b+696, 4)
	a = m.M
	fC = Fn12015(m, aN, b+704, bx)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if 0 <= fC {
		goto aT
	}
	if uint32(b5) < 2 {
		goto H
	}
	db = b5 + 1
	by = x
aU:
	dc = 65535
	bz = by&dc + 1
	aB = bz & dc
	if aB != bz {
		goto H
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if fE&8 == 0 {
		goto I
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if dd != 0 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB - 1
	Fn21517(m, l1, 8436216, b+80)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
I:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+704)))
	if fH == 1 {
		goto aX
	}
aY:
	fJ = Fn12015(m, aN, b+704, bx)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if 0 <= fJ {
		dh = bz
		goto C
	}
	df = 1
	dg = db - df
	if 3 <= dg {
		db = dg
		by = by + df
		goto aU
	}
H:
	bA = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(l1)+1580)) = bA
	fL = Fn22183(m, bA, b+432, 256)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	Fn21514(m, l1, 8577524, b - -64)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	r = 45
	goto e
ar:
	aM = 0
	goto y
as:
	b0 = aI
	goto au
av:
	aM = 1
	goto y
aD:
	W = 0
	goto aF
aG:
	N = 0
	goto aI
aJ:
	X = 0
	goto aL
aM:
	Y = N
	goto aN
aO:
	eX = Fn28022(m, Y)
	a = m.M
	if 254 < uint32(eX) {
		r = 43
		goto e
	}
	goto aP
aZ:
	r = 7
	goto e
aQ:
	base.MemoryFill(m, b+432, int32(0), int32(256))
	if X != 0 {
		Z = X
		goto J
	}
	if N == 0 {
		Z = W
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(l1)+1580)) = a1
	eY = Fn22183(m, a1, b+176, 256)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	Fn21514(m, l1, 8577595, b+112)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	r = 45
	goto e
a0:
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	Fn22072(m, cB, b+432, 256)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if e8&8 == 0 {
		goto K
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if cD != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b + 432
	Fn21517(m, l1, 8954636, b+96)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
K:
	Fn22058(m, l1, b+700)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if cC != 1 {
		goto aZ
	}
	u = 0
	aa = b + 432
	a3 = b + 704 | 4
	fc = m.G0
	g = fc - 16
	m.G0 = g
	switch u {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
		c = -1
	}
b:
	m.G0 = g + 16
	if c <= 0 {
		bx = u
		goto aS
	}
	fx = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+704)) = uint16(fx)
	c9 = 8
	fy = (x<<(uint(c9)%32) | int32(uint32(x)>>(uint(c9)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+706)) = uint16(fy)
	goto aR
J:
	e1 = Fn22074(m, l1, 1, Z, 80, eH, b+700)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+700))
	if cA != 0 {
		goto a0
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(l1)+1580)) = a2
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+2076))
	*(*int32)(unsafe.Add(a, uint32(l1)+2076)) = e3 & -17
	e4 = Fn22183(m, a2, b+176, 256)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn21514(m, l1, 8577554, b+32)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	r = 45
	goto e
a1:
	e9 = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if e9 <= 0 {
		goto K
	}
	goto a2
a4:
	du = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = du
	*(*int64)(unsafe.Add(a, uint32(g))) = du
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if af == 0 {
		c = af
		goto b
	}
	if af == 58 {
		goto a5
	}
	cK = aa
a6:
	d = cK
	bb = af
	p = u
	h = u
a7:
	cL = 255
	cM = bb & cL
	l = p + g
	if uint32((bb-48)&cL) < 10 {
		goto L
	}
	i = 0
	switch cM - 46 {
	case 0:
		n = i
		o = d
		q = h
		goto d
	default:
		c = i
		goto b
	case 12:
		goto a8
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto L
	}
a3:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a4)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cE == a4 {
		c = a4
		goto b
	}
	ab = cE
	cF = u
	a5 = b + 433
	ac = u
	A = g
	B = u
a9:
	if uint32((ab-48)&255) <= 9 {
		goto ba
	}
	a6 = 0
	if ab&255 != 46 {
		c = a6
		goto b
	}
	if ac == 0 {
		c = a6
		goto b
	}
	if B == 4 {
		c = a6
		goto b
	}
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+1)) = uint8(a7)
	a8 = a7
	a9 = A + 1
	ae = B
	ba = a7
M:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cJ != 0 {
		ab = cJ
		cF = a8
		a5 = a5 + 1
		ac = ba
		A = a9
		B = ae
		goto a9
	}
	if ae < 4 {
		c = 0
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = fd
	c = 1
	goto b
ba:
	O = 0
	cG = cF & 255
	if base.B2i32(cG == O)&base.B2i32(ac != O) != 0 {
		c = O
		goto b
	}
	cH = 255
	ad = cG*10 + ab&cH - 48
	if uint32(cH) < uint32(ad) {
		c = O
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ad)
	if ac != 0 {
		a8 = ad
		a9 = A
		ae = B
		ba = 1
		goto M
	}
	if 3 < B {
		c = O
		goto b
	}
	cI = 1
	a8 = ad
	a9 = A
	ae = B + cI
	ba = cI
	goto M
p:
	gm = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = gn
	c = 1
	goto b
k:
	c = 0
	goto b
a5:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if fe != 58 {
		goto k
	}
	cK = b + 433
	goto a6
q:
	if I != 0 {
		goto bb
	}
	if y == 16 {
		goto p
	}
	goto k
bc:
	y = p
	I = p + g
	goto q
l:
	if 14 < uint32(p) {
		goto k
	}
	fq = int32(uint32(H) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(fq)
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(H)
	y = p + 2
	I = R
	goto q
r:
	H = av
	R = l
	goto l
d:
	if 12 < uint32(p) {
		c = n
		goto b
	}
	Q = 0
	fo = m.G0
	bl = fo - 16
	*(*uint8)(unsafe.Add(a, uint32(bl)+12)) = uint8(Q)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if cW == Q {
		s = Q
		goto f
	}
	bm = o + 1
	cX = Q
	F = Q
	G = bl + 12
	ap = u
	aq = cW
bd:
	if uint32((aq-48)&255) <= 9 {
		goto be
	}
	at = 0
	if ap == at {
		s = at
		goto f
	}
	if aq != 46 {
		s = at
		goto f
	}
	if F == 4 {
		s = at
		goto f
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(bn)
	bo = bn
	au = F
	bp = G + 1
	bq = bn
N:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if c0 != 0 {
		bm = bm + 1
		cX = bo
		F = au
		G = bp
		ap = bq
		aq = c0
		goto bd
	}
	if au < 4 {
		s = 0
		goto f
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	*(*int32)(unsafe.Add(a, uint32(l))) = fp
	s = 1
f:
	if s == 0 {
		c = n
		goto b
	}
	y = p + 4
	I = q
	goto q
bf:
	if cT != 46 {
		c = i
		goto b
	}
	n = i
	o = P
	q = l
	goto d
m:
	if 14 < uint32(p) {
		goto k
	}
	fn = int32(uint32(C) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(fn)
	*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(C)
	cU = p + 2
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cV != 0 {
		d = D
		bb = cV
		p = cU
		h = E
		goto a7
	}
	y = cU
	I = E
	goto q
a8:
	if h != 0 {
		c = i
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aj == 0 {
		goto bc
	}
	P = d + 1
	if uint32((aj-48)&255) < 10 {
		goto O
	}
	switch aj&255 - 46 {
	case 0:
		n = i
		o = P
		q = l
		goto d
	default:
		c = i
		goto b
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto O
	}
L:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[66]))))
	bc = ff & 15
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ag == 0 {
		H = bc
		R = h
		goto l
	}
	if uint32((ag-48)&255) < 10 {
		goto bg
	}
	cN = 0
	switch ag&255 - 46 {
	case 0:
		n = cN
		o = d
		q = h
		goto d
	default:
		c = cN
		goto b
	case 12:
		C = bc
		D = d + 2
		E = h
		goto m
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
bg:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[66]))))
	bd = fg&15 | bc<<4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ah == 0 {
		H = bd
		R = h
		goto l
	}
	if uint32((ah-48)&255) < 10 {
		goto bh
	}
	cO = 0
	switch ah&255 - 46 {
	case 0:
		n = cO
		o = d
		q = h
		goto d
	default:
		c = cO
		goto b
	case 12:
		C = bd
		D = d + 3
		E = h
		goto m
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
bh:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[66]))))
	be = fh&15 | bd<<4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ai == 0 {
		H = be
		R = h
		goto l
	}
	if uint32((ai-48)&255) < 10 {
		goto bi
	}
	cP = 0
	switch ai&255 - 46 {
	case 0:
		n = cP
		o = d
		q = h
		goto d
	default:
		c = cP
		goto b
	case 12:
		C = be
		D = d + 4
		E = h
		goto m
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
bi:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[66]))))
	cQ = fi&15 | be<<4
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bf == 0 {
		H = cQ
		R = h
		goto l
	}
	bg = 0
	if uint32((bf-48)&255) < 10 {
		c = bg
		goto b
	}
	cR = bf & 255
	if cR == 58 {
		goto bj
	}
	if cR == 46 {
		n = bg
		o = d
		q = h
		goto d
	}
	c = bg
	goto b
bj:
	C = cQ
	D = d + 5
	E = h
	goto m
O:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[66]))))
	bh = fj & 15
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ak == 0 {
		av = bh
		goto r
	}
	if uint32((ak-48)&255) < 10 {
		goto P
	}
	switch ak&255 - 46 {
	case 0:
		n = i
		o = P
		q = l
		goto d
	default:
		c = i
		goto b
	case 12:
		goto bk
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto P
	}
s:
	C = an
	D = ao
	E = l
	goto m
bk:
	an = bh
	ao = d + 3
	goto s
P:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[66]))))
	bi = fk&15 | bh<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if al == 0 {
		av = bi
		goto r
	}
	if uint32((al-48)&255) < 10 {
		goto bl
	}
	switch al&255 - 46 {
	case 0:
		n = i
		o = P
		q = l
		goto d
	default:
		c = i
		goto b
	case 12:
		goto bm
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
bl:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[66]))))
	bj = fl&15 | bi<<4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if am == 0 {
		av = bj
		goto r
	}
	if uint32((am-48)&255) < 10 {
		goto Q
	}
	switch am&255 - 46 {
	case 0:
		n = i
		o = P
		q = l
		goto d
	default:
		c = i
		goto b
	case 12:
		goto bn
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto Q
	}
bm:
	an = bi
	ao = d + 4
	goto s
Q:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[66]))))
	cS = fm&15 | bj<<4
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if bk == 0 {
		av = cS
		goto r
	}
	if uint32((bk-48)&255) < 10 {
		c = i
		goto b
	}
	cT = bk & 255
	if cT != 58 {
		goto bf
	}
	an = cS
	ao = d + 6
	goto s
bn:
	an = bj
	ao = d + 5
	goto s
be:
	ar = 0
	cY = cX & 255
	if ap&base.B2i32(cY == ar) != 0 {
		s = ar
		goto f
	}
	as = aq + cY*10 - 48
	if 255 < uint32(as) {
		s = ar
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(as)
	if ap != 0 {
		bo = as
		au = F
		bp = G
		bq = 1
		goto N
	}
	if 3 < F {
		s = ar
		goto f
	}
	cZ = 1
	bo = as
	au = F + cZ
	bp = G
	bq = cZ
	goto N
bb:
	if y == 16 {
		goto k
	}
	br = y + g - I
	if br <= 0 {
		goto p
	}
	c1 = br & 3
	bs = y + g
	if uint32(I-bs) <= 4294967292 {
		goto bo
	}
	bu = 1
bp:
	bv = g - bu + 16
	c7 = c1
	aA = bs - bu
bq:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(fv)
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(fw)
	bw = 1
	c8 = c7 - bw
	if c8 != 0 {
		bv = bv - bw
		c7 = c8
		aA = aA - bw
		goto bq
	}
	goto p
bo:
	aw = -1
br:
	ax = aw + g
	ay = aw + (bs - 4)
	c2 = 4
	c3 = ay + c2
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	*(*uint8)(unsafe.Add(a, uint32(ax+16))) = uint8(fr)
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(az)
	c4 = ay + 3
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	*(*uint8)(unsafe.Add(a, uint32(ax+15))) = uint8(fs)
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(az)
	c5 = ay + 2
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	*(*uint8)(unsafe.Add(a, uint32(ax+14))) = uint8(ft)
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(az)
	c6 = ay + 1
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	*(*uint8)(unsafe.Add(a, uint32(ax+13))) = uint8(fu)
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(az)
	bt = aw - c2
	if br&2147483644+bt != -1 {
		aw = bt
		goto br
	}
	if c1 == 0 {
		goto p
	}
	bu = 0 - bt
	goto bp
aT:
	dh = x
	goto C
aV:
	fF = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if fF <= 0 {
		goto I
	}
	goto aW
aX:
	de = 8
	fI = (aB<<(uint(de)%32) | int32(uint32(aB)>>(uint(de)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+706)) = uint16(fI)
	goto aY
aB:
	fP = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if fP <= 0 {
		goto D
	}
	goto aC
Y:
	fX = *(*int32)(unsafe.Add(a, uint32(aC)+264))
	if fX != 0 {
		goto bs
	}
	Fn21720(m, l1, S)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	goto Z
bs:
	Fn21720(m, l1, S)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	bB = b + 432
	dj = 0
	dk = 16386
	*(*uint16)(unsafe.Add(a, uint32(bB)+4)) = uint16(dj)
	if l1 == 0 {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if J == 0 {
		goto t
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(J)+84)))
	if T == 0 {
		goto bt
	}
	bC = T << 1
bu:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(bC+(J+84)))))
	if dk == fZ {
		goto t
	}
	dl = bC - 2
	if dl != 0 {
		bC = dl
		goto bu
	}
	if 14 < uint32(T) {
		goto t
	}
	dm = T
bv:
	dn = 1
	*(*uint16)(unsafe.Add(a, uint32(J+dm<<(uint(dn)%32))+86)) = uint16(dk)
	*(*int32)(unsafe.Add(a, uint32(bB))) = J
	do = T + dn
	*(*uint16)(unsafe.Add(a, uint32(J)+84)) = uint16(do)
	*(*uint16)(unsafe.Add(a, uint32(bB)+4)) = uint16(do)
t:
	f0 = *(*int32)(unsafe.Add(a, uint32(aC)+268))
	f1 = *(*int32)(unsafe.Add(a, uint32(aC)+264))
	f2 = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, f0, S)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	dp = b + 432
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(dp)+4)))
	if bD == 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(dp)))
	if aD == 0 {
		goto u
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if f4 != 764702 {
		goto u
	}
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+84)))
	if uint32(f5) < uint32(bD) {
		goto u
	}
	f6 = bD - 1
	*(*uint16)(unsafe.Add(a, uint32(aD)+84)) = uint16(f6)
u:
	goto aa
bt:
	dm = dj
	goto bv
ad:
	dq = 8
	goto ae
ab:
	if l0 == 0 {
		goto h
	}
	gf = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if 0 < gf {
		goto ac
	}
	goto h
	goto h
}
func Fn21537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, aR, i, aS, aT, aU, aV, e, j, O, P, Q, R, p, S, T int32
	var U, aW, V, W, X, aX, aY, u, Y, Z, aZ, v, w, aa, a0, ab int32
	var x, y, a1, a2, ac, a3, a4, a5, a6, a7, a8, a9, f, ad, ae, af int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, ag, bx, ah, by, b, ai, aj, bz, bA int32
	var ak, al, bB, bC, d, am, n, bD, an, bE, bF, ao, z, bG, h, bH int32
	var A, bI, bJ, B, C, bK, ap, q, D, k, E, F, bL, aq, ar, as int32
	var at, au, bM, av, aw, ax, ay, G, bN, az, bO, bP, bQ, bR, H, aA int32
	var I, aB, r, bS, aC, aD, aE, aF, s, J, bT, aG, aH, bU, bV, bW int32
	var bX, o, bY, bZ, aI, aJ, aK, b0, b1, c, aL, K, t, b2, b3, b4 int32
	var b5 int32
	var L, aM, aN, aO, aP, aQ, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int64
	var cg, ch, ci, cj, N, ck int64
	var g float64
	l = 0
	aR = m.G0
	i = aR - 32
	m.G0 = i
	aS = Fn21399(m, i+24, l0, 2, i+20)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	if l0 == 0 {
		goto k
	}
	if aS == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l2 + 4
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	aV = m.G0
	e = aV - 16
	m.G0 = e
	if l0 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	j = 48
	switch int32(uint32(l1)>>20)&15 - 1 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	default:
		c = j
	}
b:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
k:
	aL = i + 24
	K = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+4)))
	if K == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(aL)))
	if t == 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b2 != -1059136595 {
		goto g
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(t)+24)))
	if uint32(b3) < uint32(K) {
		goto g
	}
	b4 = K - 1
	*(*uint16)(unsafe.Add(a, uint32(t)+24)) = uint16(b4)
g:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.G0 = i + 32
	return b5
f:
	return 0
n:
	c = 43
	goto b
s:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aI + 4
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if aJ == 0 {
		goto u
	}
	if l1 != 5242924 {
		c = j
		goto b
	}
	aK = 0
	b0 = Fn21452(m, l0, aK)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b0
	c = aK
	goto b
r:
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am + 4
	n = *(*int32)(unsafe.Add(a, uint32(am)))
	if n == 0 {
		goto v
	}
	switch l1 - 4194331 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		c = j
		goto b
	case 7:
		goto y
	case 16, 18:
		goto z
	}
t:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 0 {
		goto A
	}
	switch l1 - 6291463 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
		c = j
		goto b
	case 7:
		d = 2200
		goto c
	case 8:
		goto F
	case 9:
		goto G
	case 43:
		goto H
	case 44:
		goto I
	case 45:
		goto J
	case 46:
		goto K
	case 47:
		goto L
	case 48:
		goto M
	case 49:
		goto N
	case 50:
		goto O
	case 56:
		goto P
	case 57:
		goto Q
	case 58:
		goto R
	case 60:
		goto S
	case 61:
		goto T
	case 64:
		goto U
	}
q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai + 4
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		goto V
	}
	switch l1 - 3145731 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto ab
	case 6:
		goto ac
	case 7:
		goto ad
	default:
		c = j
		goto b
	case 12:
		goto ae
	case 13:
		goto af
	case 14:
		goto ag
	case 16:
		goto ah
	case 30:
		goto ai
	}
p:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ad + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 0 {
		goto aj
	}
	af = 0
	switch l1 - 2097154 {
	case 0:
		goto ak
	default:
		c = j
		goto b
	case 9:
		goto al
	case 10:
		goto am
	case 11:
		goto an
	case 12:
		goto ao
	case 18:
		goto ap
	case 20:
		goto aq
	case 21:
		goto ar
	case 22:
		goto as
	case 23:
		goto at
	case 24:
		goto au
	case 27:
		goto av
	case 33:
		goto aw
	case 35, 36, 37:
		b = af
		goto a
	case 38:
		goto ax
	case 40:
		goto ay
	case 44:
		goto az
	case 45:
		goto aA
	case 46:
		goto aB
	case 57:
		goto aC
	case 64:
		goto aD
	case 67:
		goto aE
	case 68:
		goto aF
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = O + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto aG
	}
	switch l1 - 1048577 {
	case 0:
		goto aH
	default:
		c = j
		goto b
	case 17:
		goto aI
	case 20:
		goto aJ
	case 29:
		goto aK
	case 30:
		goto aL
	case 31:
		goto aM
	case 35, 61:
		f = 0
		goto d
	case 40:
		goto aN
	case 48:
		goto aO
	case 57:
		goto aP
	case 59:
		goto aQ
	case 60:
		goto aR
	}
aG:
	c = 43
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(P))) = f
	c = 0
	goto b
aS:
	a9 = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[67])))
	f = a9
	goto d
aR:
	f = 8699262
	goto d
aO:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	f = a8
	goto d
aN:
	f = l0 + 2134
	goto d
aM:
	f = l0 + 2088
	goto d
aQ:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0+1932)+4))
	f = a7
	goto d
aL:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+2228))
	f = a6
	goto d
aK:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+1872))
	f = a5
	goto d
aJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	f = a4
	goto d
aI:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+2224))
	f = a3
	goto d
aP:
	p = l0 + 780
	S = 28
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+62)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[65]))))
	W = V & S
	X = *(*int32)(unsafe.Add(a, uint32(U+W<<2)))
	if X == T {
		goto aT
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	u = W
	Y = X
	Z = T
aU:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+aX))))
	if aZ == S {
		x = Y
		goto l
	}
	v = 0
	w = (u + 1) & V
	aa = *(*int32)(unsafe.Add(a, uint32(U+w<<2)))
	if aa == v {
		x = v
		goto l
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w+aY))))
	ab = Z + 1
	if uint32(ab&255) <= uint32(a0) {
		u = w
		Y = aa
		Z = ab
		goto aU
	}
	x = v
l:
	y = x
aV:
	if y != 0 {
		f = y
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if a1&4 != 0 {
		goto aW
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2075)))
	ac = (a2 - 1) & 255
	if uint32(ac) < 5 {
		goto aS
	}
	f = 9029883
	goto d
aH:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+1920)+4))
	if Q != 0 {
		goto aX
	}
	R = 9357320
aY:
	f = R
	goto d
aX:
	R = Q
	goto aY
aT:
	y = 0
	goto aV
aW:
	f = 9126666
	goto d
aj:
	c = 43
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(ae))) = b
	c = 0
	goto b
az:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+2252))
	ah = bx - 10
	if 21 <= uint32(ah) {
		b = af
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[68]))))
	b = by
	goto a
aD:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	ag = 1
	b = int32(uint32(bw)>>(uint(ag)%32)) & ag
	goto a
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+2256))
	b = bv
	goto a
aw:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	if bt == 304 {
		goto aZ
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	b = bu & 1
	goto a
aC:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	b = bs
	goto a
ay:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2184)))
	if 2 < uint32((bq-3)&255) {
		goto a0
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2182)))
	b = br
	goto a
ax:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2184)))
	if 2 < uint32((bo-3)&255) {
		goto a1
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2180)))
	b = bp
	goto a
av:
	bm = Fn21452(m, l0, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto f
	}
	b = bm
	goto a
au:
	aO = 2147483647
	aP = *(*int64)(unsafe.Add(a, uint32(l0)+2216))
	if aO <= aP {
		goto a2
	}
	aQ = aP
a3:
	b = base.I32_wrap_i64(aQ)
	goto a
at:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+1580))
	b = bl
	goto a
aF:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+2268))
	b = bk
	goto a
aE:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+2272))
	b = bj
	goto a
as:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+2260))
	b = bi
	goto a
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+2264))
	b = bh
	goto a
ap:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2072)))
	b = bg
	goto a
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	b = bf
	goto a
an:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	b = be
	goto a
am:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+2208))
	b = bd
	goto a
al:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+2276))
	b = bc
	goto a
ao:
	L = *(*int64)(unsafe.Add(a, uint32(l0)+2200))
	if 2147483647 < L {
		goto a4
	}
	aM = -2147483648
	if L <= aM {
		goto a5
	}
	aN = L
a6:
	b = base.I32_wrap_i64(aN)
	goto a
aq:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+2248))
	b = bb
	goto a
ak:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	b = ba
	goto a
a4:
	b = 2147483647
	goto a
a5:
	aN = aM
	goto a6
a2:
	aQ = aO
	goto a3
a1:
	b = -1
	goto a
a0:
	b = -1
	goto a
aZ:
	b = 1
	goto a
V:
	c = 43
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(aj))) = g
	c = 0
	goto b
ah:
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+1344))
	g = base.F64_div(base.F64_convert_i64_s(ci), float64(1e+06))
	goto e
af:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if bA&2 == 0 {
		g = float64(-1)
		goto e
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l0)+1088))
	g = base.F64_convert_i64_s(ch)
	goto e
ae:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if bz&4 == 0 {
		g = float64(-1)
		goto e
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l0)+1192))
	g = base.F64_convert_i64_s(cg)
	goto e
ad:
	cf = *(*int64)(unsafe.Add(a, uint32(l0)+1104))
	g = base.F64_convert_i64_s(cf)
	goto e
ac:
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+1208))
	g = base.F64_convert_i64_s(ce)
	goto e
ab:
	cd = *(*int64)(unsafe.Add(a, uint32(l0)+1200))
	g = base.F64_convert_i64_s(cd)
	goto e
aa:
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	g = base.F64_convert_i64_s(cc)
	goto e
ag:
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+1408))
	g = base.F64_div(base.F64_convert_i64_s(cb), float64(1e+06))
	goto e
Z:
	ca = *(*int64)(unsafe.Add(a, uint32(l0)+1400))
	g = base.F64_div(base.F64_convert_i64_s(ca), float64(1e+06))
	goto e
ai:
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)+1392))
	g = base.F64_div(base.F64_convert_i64_s(b9), float64(1e+06))
	goto e
Y:
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)+1384))
	g = base.F64_div(base.F64_convert_i64_s(b8), float64(1e+06))
	goto e
X:
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)+1376))
	g = base.F64_div(base.F64_convert_i64_s(b7), float64(1e+06))
	goto e
W:
	b6 = *(*int64)(unsafe.Add(a, uint32(l0)+1360))
	g = base.F64_div(base.F64_convert_i64_s(b6), float64(1e+06))
	goto e
A:
	c = 43
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(al))) = N
	c = 0
	goto b
c:
	cj = *(*int64)(unsafe.Add(a, uint32(l0+d)))
	N = cj
	goto i
T:
	d = 1312
	goto c
Q:
	d = 1528
	goto c
P:
	d = 80
	goto c
O:
	d = 2232
	goto c
M:
	d = 1344
	goto c
R:
	d = 1368
	goto c
L:
	d = 1408
	goto c
S:
	d = 1416
	goto c
K:
	d = 1400
	goto c
N:
	d = 1392
	goto c
J:
	d = 1384
	goto c
I:
	d = 1376
	goto c
H:
	d = 1360
	goto c
G:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if bC&2 != 0 {
		goto a7
	}
	N = -1
	goto i
F:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	if bB&4 == 0 {
		N = -1
		goto i
	}
	d = 1192
	goto c
E:
	d = 1104
	goto c
D:
	d = 1208
	goto c
C:
	d = 1200
	goto c
B:
	d = 1096
	goto c
U:
	d = 1296
	goto c
a7:
	d = 1088
	goto c
v:
	c = 43
	goto b
z:
	aC = l0 + 2288
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	aD = 0
	if l1 == 4194349 {
		goto a8
	}
	aE = 13
a9:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF == 0 {
		o = l
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(aF)+192))
	if s == 0 {
		o = l
		goto h
	}
	J = s
ba:
	bT = *(*int32)(unsafe.Add(a, uint32(J)))
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if aG&10 != 2 {
		goto bb
	}
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+52))
	bW = m.T0[bV].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, s, l0, aE, 0, aC)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto f
	}
	o = base.B2i32(bW == 0)
h:
	if o != 0 {
		c = aD
		goto b
	}
	bY = Fn22110(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2292)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2288)) = bY
	c = aD
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(n))) = l0 + 2188
	c = 0
	goto b
x:
	z = 0
	bG = m.G0
	h = bG - 48
	m.G0 = h
	Fn21498(m, l0, 2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	if A == 0 {
		r = z
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)+1016))
	if bI == 0 {
		r = z
		goto j
	}
	Fn21484(m, A)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto f
	}
	B = z
	C = l
bc:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	ap = *(*int32)(unsafe.Add(a, uint32(bK+C<<4)))
	if ap != 0 {
		goto bd
	}
	I = B
be:
	aB = C + 1
	if aB != 63 {
		B = I
		C = aB
		goto bc
	}
	r = I
j:
	Fn21500(m, l0, 2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto f
	}
	m.G0 = h + 48
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	c = 0
	goto b
w:
	bD = *(*int32)(unsafe.Add(a, _consts[69]))
	an = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if an != 0 {
		goto bf
	}
	ao = 0
bg:
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	c = 0
	goto b
bf:
	bE = m.T0[an].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto f
	}
	ao = bE
	goto bg
bd:
	q = B
	D = ap
bh:
	k = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if E == 0 {
		goto bi
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k)+60)))
	if F&1 == 0 {
		goto bj
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bL == 46 {
		goto bk
	}
	aq = 9226930
bl:
	ar = aq
	as = 9104459
bm:
	at = *(*int32)(unsafe.Add(a, uint32(k)+40))
	au = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ck = *(*int64)(unsafe.Add(a, uint32(k)+48))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+32))
	*(*int32)(unsafe.Add(a, uint32(h+32))) = bM
	*(*int64)(unsafe.Add(a, uint32(h+24))) = ck
	if au != 0 {
		goto bn
	}
	av = 9357320
bo:
	*(*int32)(unsafe.Add(a, uint32(h+36))) = av
	if F&2 != 0 {
		goto bp
	}
	aw = 9107552
bq:
	*(*int32)(unsafe.Add(a, uint32(h+20))) = aw
	if at != 0 {
		goto br
	}
	ax = 9216739
bs:
	*(*int32)(unsafe.Add(a, uint32(h+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ar
	if F&8 != 0 {
		goto bt
	}
	ay = 9357320
bu:
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	G = Fn21687(m, 8580649, h)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto f
	}
	if G != 0 {
		goto bv
	}
bw:
	Fn21936(m, q)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto f
	}
	r = 0
	goto j
bx:
	I = H
	goto be
m:
	aA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aA != 0 {
		q = H
		D = aA
		goto bh
	}
	goto bx
bi:
	H = q
	goto m
bj:
	ar = 9357320
	as = 9107552
	goto bm
bk:
	aq = 9357320
	goto bl
bn:
	av = au
	goto bo
bp:
	aw = 9104459
	goto bq
br:
	ax = at
	goto bs
bt:
	ay = 9006323
	goto bu
bv:
	az = Fn21933(m, q, G)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto f
	}
	if az != 0 {
		H = az
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[bP].(func(*base.Module, int32))(m, G)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto f
	}
	goto bw
a8:
	aE = 12
	goto a9
bb:
	if aG&1 != 0 {
		o = l
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if aH != 0 {
		J = aH
		goto ba
	}
	o = l
	goto h
u:
	c = 43
	goto b
}
func Fn21591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cg, fh, e, fi, ch, g, ci, d, l, fj, cj, R, S, T, U, ck int32
	var fk, fl, fm, cl, V, W, D, cm, X, Y, Z, fn, fo, fp, E, cn int32
	var fq, fr, fs, co, ft, fu, n, fv, cp, fw, fx, u, fy, cq, c, fz int32
	var aa, cr, ab, ac, ad, ae, cs, fA, fB, fC, ct, af, ag, F, cu, ah int32
	var ai, aj, fD, fE, fF, G, cv, fG, cw, fH, ak, cx, cy, fI, fJ, b int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, cz, h, al, am, o, i, cA, H int32
	var cB, an, cC, ao, cD, ap, f8, cE, j, I, f9, ga, v, cF, aq, cG int32
	var cH, ar, as, at, au, k, cI, cJ, cK, av, aw, w, p, q, ax, cL int32
	var cM, cN, cO, cP, cQ, cR, ay, az, cS, aA, aB, cT, gb, gc, gd, cU int32
	var cV, cW, cX, ge, aC, gf, gg, gh, gi, cY, gj, aD, aE, cZ, aF, aG int32
	var c0, gk, gl, gm, c1, c2, c3, c4, gn, aH, aI, aJ, c5, aK, aL, c6 int32
	var gp, gq, gr, c7, c8, c9, da, gs, aM, db, gt, gu, aN, aO, dc, aP int32
	var aQ, dd, gv, gw, gx, de, df, dg, dh, gy, aR, gz, gA, gB, gC, di int32
	var gD, aS, aT, dj, aU, aV, dk, gE, gF, gG, dl, dm, dn, do, gH, aW int32
	var gI, gJ, gK, gL, dp, gM, aX, aY, dq, aZ, a0, dr, gN, gO, gP, ds int32
	var dt, du, dv, gQ, a1, dw, J, dx, a2, a3, gR, x, dy, dz, dA, dB int32
	var gS, dC, dD, dE, a4, dF, dG, dH, dI, gT, gU, gV, dJ, dK, dL, dM int32
	var gW, gX, gY, dN, a5, a6, dO, dP, gZ, dQ, g0, a7, dR, dS, a8, a9 int32
	var g1, y, dT, dU, dV, dW, g2, dX, dY, g3, g4, g5, g6, dZ, g7, g8 int32
	var g9, ha, hb, d0, hc, hd, d1, he, hf, hg, ba, bb, d2, bc, bd, d3 int32
	var hh, hi, hj, d4, d5, d6, d7, hk, be, hl, hm, hn, ho, d8, hp, bf int32
	var bg, d9, bh, bi, ea, hq, hr, hs, eb, ec, ed, ee, ht, bj, hu, bk int32
	var bl, ef, bm, bn, eg, hv, hw, hx, eh, ei, ej, ek, hy, bo, hz, bp int32
	var bq, el, br, bs, em, hA, hB, hC, en, eo, ep, eq, hD, bt, hE, bu int32
	var bv, er, bw, bx, es, hF, hG, hH, et, eu, ev, ew, hI, by, hJ, bz int32
	var bA, ex, bB, bC, ey, hK, hL, hM, ez, eA, eB, eC, hN, bD, hO, bE int32
	var bF, eD, bG, bH, eE, hP, hQ, hR, eF, eG, eH, eI, hS, bI, hT, bJ int32
	var bK, eJ, bL, bM, eK, hU, hV, hW, eL, eM, eN, eO, hX, bN, bO, bP int32
	var eP, bQ, bR, eQ, hY, hZ, h0, eR, eS, eT, eU, h1, bS, h2, h3, r int32
	var eV, f, h4, K, h5, eW, h6, h7, h8, z, A, h9, B, eX, bT, bU int32
	var bV, bW, eY, ia, ib, ic, eZ, bX, bY, L, e0, bZ, b0, b1, id, ie int32
	var ig, N, e1, ih, b2, ii, ij, e2, ik, e3, il, im, in, s, t, io int32
	var C, e4, b3, b4, b5, b6, e5, ip, iq, ir, e6, b7, b8, O, e7, b9 int32
	var ca, cb, is, it, iu, P, e8, iv, cc, iw, ix, e9, iy, fa, iz, iA int32
	var iB, cd, iC, fb, fc, iD, ce, fd, iE, cf, fe, ff, fg, iF, Q int32
	cg = 0
	fh = m.G0
	e = fh - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if fi == cg {
		Q = cg
		goto k
	}
	if l1 != 0 {
		goto W
	}
	ch = 2264
X:
	g = l0 + ch
	if l1 != 0 {
		goto Y
	}
	ci = 1672
Z:
	d = l0 + ci
	l = l2
aa:
	fj = 8445724
	cj = 6
	if l == 0 {
		goto ab
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if R == 0 {
		goto ac
	}
	S = 8445725
	T = l
	U = cj
	ck = R
ad:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[72]))))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+uint32(_consts[72]))))
	if fk != fm {
		goto ae
	}
	cl = 1
	V = T + cl
	W = U - cl
	D = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if D == 0 {
		X = V
		Y = D
		Z = W
		goto r
	}
	cm = 1
	if U != cm {
		S = S + cm
		T = V
		U = W
		ck = D
		goto ad
	}
	X = V
	Y = D
	Z = W
r:
	if Z == 0 {
		goto af
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[72]))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(fo)+uint32(_consts[72]))))
	E = base.B2i32(fn == fp)
l:
	if E == 0 {
		goto d
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if 245 < uint32((cn-58)&255) {
		goto d
	}
	if 229 < uint32((cn&-33-91)&255) {
		goto d
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if fq&2 != 0 {
		goto ag
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(g)))
	cp = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = fv | cp
	fw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fw | cp
	fx = m.G0
	u = fx - 16
	m.G0 = u
	if l1 != 0 {
		goto ah
	}
	cq = l0 + 1540
	c = l0 + 1592
ai:
	fz = *(*int32)(unsafe.Add(a, uint32(cq)))
	aa = 8445724
	cr = 6
	if n == 0 {
		goto aj
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ab == 0 {
		goto ak
	}
	ac = n + 1
	ad = aa
	ae = cr
	cs = ab
al:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[72]))))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[72]))))
	if fA != fC {
		goto am
	}
	ct = 1
	af = ad + ct
	ag = ae - ct
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if F == 0 {
		ah = af
		ai = F
		aj = ag
		goto s
	}
	cu = 1
	if ae != cu {
		ac = ac + cu
		ad = af
		ae = ag
		cs = F
		goto al
	}
	ah = af
	ai = F
	aj = ag
s:
	if aj == 0 {
		goto an
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[72]))))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[72]))))
	G = base.B2i32(fD == fF)
m:
	if G != 0 {
		goto ao
	}
ap:
	Fn22038(m, c)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	K = 94
aq:
	m.G0 = u + 16
	if K == 0 {
		goto d
	}
	if K == 27 {
		s = 0
		t = K
		goto e
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if h5&8 == 0 {
		goto t
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eW != 0 {
		goto ar
	}
as:
	Fn21517(m, l0, 9221527, 0)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
t:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = h8 | 64
d:
	z = 0
	A = 1
	h9 = 8969883
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eX = 5
	if B == 0 {
		goto at
	}
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if bT == 0 {
		goto au
	}
	bU = 8969884
	bV = B
	bW = eX
	eY = bT
av:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[72]))))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib)+uint32(_consts[72]))))
	if ia != ic {
		goto aw
	}
	eZ = 1
	bX = bV + eZ
	bY = bW - eZ
	L = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if L == 0 {
		bZ = bX
		b0 = L
		b1 = bY
		goto u
	}
	e0 = 1
	if bW != e0 {
		bU = bU + e0
		bV = bX
		bW = bY
		eY = L
		goto av
	}
	bZ = bX
	b0 = L
	b1 = bY
u:
	if b1 == 0 {
		goto ax
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[72]))))
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie)+uint32(_consts[72]))))
	N = base.B2i32(id == ig)
n:
	if N == 0 {
		s = A
		t = z
		goto e
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+5)))
	if 245 < uint32((e1-58)&255) {
		s = A
		t = z
		goto e
	}
	if 229 < uint32((e1&-33-91)&255) {
		s = A
		t = z
		goto e
	}
	ih = *(*int32)(unsafe.Add(a, uint32(g)))
	b2 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ih | b2
	ii = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ii | b2
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ij != b2 {
		s = A
		t = z
		goto e
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e2
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ik&8 == e2 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if e3 != 0 {
		goto ay
	}
az:
	Fn21517(m, l0, 9221609, 0)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
v:
	in = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = in | 64
	s = A
	t = z
e:
	io = 8602974
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	e4 = 6
	if C == 0 {
		goto aA
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if b3 == 0 {
		goto aB
	}
	b4 = 8602975
	b5 = C
	b6 = e4
	e5 = b3
aC:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[72]))))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(iq)+uint32(_consts[72]))))
	if ip != ir {
		goto aD
	}
	e6 = 1
	b7 = b5 + e6
	b8 = b6 - e6
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if O == 0 {
		b9 = b7
		ca = O
		cb = b8
		goto w
	}
	e7 = 1
	if b6 != e7 {
		b4 = b4 + e7
		b5 = b7
		b6 = b8
		e5 = O
		goto aC
	}
	b9 = b7
	ca = O
	cb = b8
w:
	if cb == 0 {
		goto aE
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[72]))))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(it)+uint32(_consts[72]))))
	P = base.B2i32(is == iu)
o:
	if P == 0 {
		goto p
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	if 245 < uint32((e8-58)&255) {
		goto p
	}
	if 229 < uint32((e8&-33-91)&255) {
		goto p
	}
	iv = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = 64
	*(*int32)(unsafe.Add(a, uint32(g))) = iv | cc
	iw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iw | cc
	ix = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ix != cc {
		goto x
	}
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e9
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if iy&8 == e9 {
		goto y
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fa != 0 {
		goto aF
	}
aG:
	Fn21517(m, l0, 9221568, 0)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
y:
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = iB | 64
x:
	cd = 0
	iC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fb = 44
	fc = Fn28014(m, iC, fb)
	a = m.M
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if iD == fb {
		goto aH
	}
	ce = cd
aI:
	if ce == 0 {
		Q = cd
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ce + 1
	fd = e + 12
	iE = *(*int32)(unsafe.Add(a, uint32(fd)))
	cf = iE
aJ:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if base.B2i32(fe != 32)&base.B2i32(fe != 9) == 0 {
		goto aK
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(fg))))
	if iF != 0 {
		l = fg
		goto aa
	}
	Q = cd
k:
	m.G0 = e + 16
	return Q
W:
	ch = 2260
	goto X
Y:
	ci = 1688
	goto Z
ab:
	E = base.B2i32(fj|l == 0) & 1
	goto l
ac:
	X = l
	Y = R
	Z = cj
	goto r
ae:
	E = 0
	goto l
af:
	E = 1
	goto l
ag:
	fr = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = fr | 2
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if fs&8 == 0 {
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if co != 0 {
		goto aL
	}
aM:
	Fn21517(m, l0, 9218980, 0)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto d
aL:
	ft = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if ft <= 0 {
		goto d
	}
	goto aM
a:
	return 0
ah:
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cq = fy + 180
	c = l0 + 1632
	goto ai
z:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n + 6
	cw = u + 12
	fH = *(*int32)(unsafe.Add(a, uint32(cw)))
	ak = fH
aN:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if base.B2i32(cx != 32)&base.B2i32(cx != 9) == 0 {
		goto aO
	}
	fI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fJ = m.G0
	b = fJ - 1296
	m.G0 = b
	fK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn21754(m, c+4)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	Fn21625(m, c)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fO = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[fO].(func(*base.Module, int32))(m, fN)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fR = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[fR].(func(*base.Module, int32))(m, fQ)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fU = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[fU].(func(*base.Module, int32))(m, fT)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fX = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[fX].(func(*base.Module, int32))(m, fW)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f0 = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[f0].(func(*base.Module, int32))(m, fZ)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f3 = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[f3].(func(*base.Module, int32))(m, f2)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(f5)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	f7 = f6 & 252
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(f7)
	cz = c + 28
	h = fI
f:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if al == 9 {
		goto A
	}
	if al == 32 {
		goto A
	}
	am = al
	o = -252
aP:
	i = b + 1040 + o
	cA = am & 255
	if cA == 0 {
		goto B
	}
	if cA == 61 {
		goto B
	}
	*(*uint8)(unsafe.Add(a, uint32(i+252))) = uint8(am)
	H = h + o
	cB = H + 253
	an = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	if an == 0 {
		goto C
	}
	if an == 61 {
		goto C
	}
	*(*uint8)(unsafe.Add(a, uint32(i+253))) = uint8(an)
	cC = H + 254
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if ao == 0 {
		goto D
	}
	if ao == 61 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(i+254))) = uint8(ao)
	cD = H + 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if ap == 0 {
		goto q
	}
	if ap == 61 {
		goto q
	}
	if o == 0 {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(i+255))) = uint8(ap)
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(H+256))))
	am = f8
	o = o + 4
	goto aP
aj:
	G = base.B2i32(n|aa == 0) & 1
	goto m
ak:
	ah = aa
	ai = ab
	aj = cr
	goto s
am:
	G = 0
	goto m
an:
	G = 1
	goto m
ao:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if cv == 9 {
		goto z
	}
	if cv == 32 {
		goto z
	}
	goto ap
aO:
	cy = ak + 1
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy
	ak = cy
	goto aN
aQ:
	m.G0 = b + 1296
	Fn21755(m, c+4, fz)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	K = f
	goto aq
c:
	goto aQ
b:
	r = cP
aR:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	switch eV - 32 {
	case 0:
		goto aS
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		h = r
		goto f
	case 12:
		goto aT
	default:
	}
	if eV != 9 {
		h = r
		goto f
	}
aS:
	r = r + 1
	goto aR
aU:
	ba = b + 1040
	bb = 8698005
	if ba == 0 {
		goto aV
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if d2 != 0 {
		goto aW
	}
	d7 = bb
aX:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	be = base.B2i32(hk == 0)
E:
	if be != 0 {
		goto aY
	}
	bJ = b + 1040
	bK = 8740559
	if bJ == 0 {
		goto aZ
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if eJ != 0 {
		goto a0
	}
	eO = bK
a1:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	bN = base.B2i32(hX == 0)
F:
	if bN == 0 {
		goto b
	}
	bO = b + 16
	bP = 8780740
	if bO == 0 {
		goto a2
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if eP != 0 {
		goto a3
	}
	eU = bP
a4:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	bS = base.B2i32(h1 == 0)
G:
	if bS == 0 {
		goto b
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	h3 = h2 | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(h3)
	goto b
g:
	if fK != 0 {
		goto a5
	}
a6:
	d1 = 61
	he = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if he == 0 {
		f = d1
		goto c
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if hf == 0 {
		goto a7
	}
a8:
	f = 0
	goto c
A:
	h = h + 1
	goto f
h:
	f9 = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(f9)
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ga != 61 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	cF = base.B2i32(v == 34)
	if v == 34 {
		goto a9
	}
	aq = j + 1
ba:
	if v == 34 {
		goto bb
	}
	cG = 1
bc:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(j+cG))))
	if cH == 0 {
		goto bd
	}
	ar = 1023
	as = aq
	at = 0
	au = cH
	k = b + 16
be:
	if ar != 0 {
		goto bf
	}
	cM = as
	cN = at
	cO = k
bg:
	if cN&1 != 0 {
		goto g
	}
	cP = cM
	cQ = cO
bh:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(cR)
	ay = b + 1040
	az = 8870045
	if ay == cR {
		goto bi
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cS != 0 {
		goto bj
	}
	cX = az
bk:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	aC = base.B2i32(ge == 0)
H:
	if aC != 0 {
		goto bl
	}
	aD = b + 1040
	aE = 8841925
	if aD == 0 {
		goto bm
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if cZ != 0 {
		goto bn
	}
	c4 = aE
bo:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	aH = base.B2i32(gn == 0)
I:
	if aH != 0 {
		goto bp
	}
	aN = b + 1040
	aO = 8695801
	if aN == 0 {
		goto bq
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if dc != 0 {
		goto br
	}
	dh = aO
bs:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	aR = base.B2i32(gy == 0)
J:
	if aR != 0 {
		goto bt
	}
	aS = b + 1040
	aT = 8780828
	if aS == 0 {
		goto bu
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if dj != 0 {
		goto bv
	}
	do = aT
bw:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	aW = base.B2i32(gH == 0)
K:
	if aW != 0 {
		goto bx
	}
	aX = b + 1040
	aY = 8626783
	if aX == 0 {
		goto by
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if dq != 0 {
		goto bz
	}
	dv = aY
bA:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	a1 = base.B2i32(gQ == 0)
L:
	if a1 == 0 {
		goto aU
	}
	dw = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dw
	J = dw
bB:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dx == 9 {
		goto M
	}
	if dx == 32 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	a2 = b + 12
	a3 = b + 4
	gR = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = 0
	x = 0
bC:
	dy = x + gR
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if dz == 0 {
		goto N
	}
	if dz == 44 {
		goto N
	}
	dA = 1
	dB = x + dA
	if uint32(dB) <= 32 {
		x = dB
		goto bC
	}
	dC = dA
bD:
	dD = dC
bE:
	if dD != 0 {
		goto b
	}
	dE = 0
	a4 = dE
	dF = dE
bF:
	dG = b + 4
	dH = 8734635
	dI = Fn28022(m, dH)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if dI == gT {
		goto bG
	}
	dJ = 0
bH:
	if dJ != 0 {
		goto bI
	}
	dK = b + 4
	dL = 8459508
	dM = Fn28022(m, dL)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if dM == gW {
		goto bJ
	}
	dN = 0
bK:
	a5 = base.B2i32(dN != 0) | a4
	a6 = dF
bL:
	dO = b + 12
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if gZ == 44 {
		goto bM
	}
	dQ = 5
bN:
	if dQ == 0 {
		goto bO
	}
bP:
	if a6&1 != 0 {
		goto bQ
	}
	if a5&1 == 0 {
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g9 = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[g9].(func(*base.Module, int32))(m, g8)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, _consts[75]))
	d0 = m.T0[hb].(func(*base.Module, int32) int32)(m, 8459508)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d0
	if d0 != 0 {
		goto b
	}
bR:
	f = 27
	goto c
B:
	cE = 252
	j = h + o + cE
	I = i + cE
	goto h
C:
	j = cB
	I = i + 253
	goto h
D:
	j = cC
	I = i + 254
	goto h
bS:
	j = cD
	I = i + 255
	goto h
q:
	goto bS
a9:
	aq = j + 2
	goto ba
bb:
	cG = 2
	goto bc
bd:
	cP = aq
	cQ = b + 16
	goto bh
bf:
	cI = 1
	cJ = ar - cI
	if at&cI != 0 {
		goto i
	}
	cK = au & 255
	switch cK - 10 {
	case 0, 3:
		goto bT
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 29, 30, 31, 32, 33:
		goto i
	case 24:
		goto bU
	case 34:
		goto bV
	default:
	}
	if cK != 92 {
		goto i
	}
	if v == 34 {
		w = cJ
		p = 1
		q = k
		goto j
	}
i:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(au)
	w = cJ
	p = 0
	q = k + 1
j:
	ax = as + 1
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cL != 0 {
		ar = w
		as = ax
		at = p
		au = cL
		k = q
		goto be
	}
	cM = ax
	cN = p
	cO = q
	goto bg
bT:
	aw = 0
	if cF == aw {
		w = aw
		p = aw
		q = k
		goto j
	}
	goto g
bU:
	av = 0
	if cF == av {
		goto g
	}
	w = av
	p = av
	q = k
	goto j
bV:
	if v == 34 {
		goto i
	}
	w = 0
	p = 0
	q = k
	goto j
bi:
	aC = base.B2i32(ay|az == 0)
	goto H
bj:
	aA = b + 1041
	aB = az
	cT = cS
bW:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[72]))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(gc)+uint32(_consts[72]))))
	if gb != gd {
		goto bX
	}
	cU = 1
	cV = aB + cU
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if cW != 0 {
		aA = aA + cU
		aB = cV
		cT = cW
		goto bW
	}
	cX = cV
	goto bk
bX:
	aC = 0
	goto H
bl:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gg = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[gg].(func(*base.Module, int32))(m, gf)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, _consts[75]))
	cY = m.T0[gi].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cY
	if cY != 0 {
		goto b
	}
	f = 27
	goto c
bm:
	aH = base.B2i32(aD|aE == 0)
	goto I
bn:
	aF = b + 1041
	aG = aE
	c0 = cZ
bY:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[72]))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[72]))))
	if gk != gm {
		goto bZ
	}
	c1 = 1
	c2 = aG + c1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if c3 != 0 {
		aF = aF + c1
		aG = c2
		c0 = c3
		goto bY
	}
	c4 = c2
	goto bo
bZ:
	aH = 0
	goto I
bp:
	aI = b + 16
	aJ = 8780740
	if aI == 0 {
		goto b0
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if c5 != 0 {
		goto b1
	}
	da = aJ
b2:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	aM = base.B2i32(gs == 0)
O:
	if aM == 0 {
		goto b
	}
	db = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = db
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	gu = gt | db
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(gu)
	goto b
b0:
	aM = base.B2i32(aI|aJ == 0)
	goto O
b1:
	aK = b + 17
	aL = aJ
	c6 = c5
b3:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[72]))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[72]))))
	if gp != gr {
		goto b4
	}
	c7 = 1
	c8 = aL + c7
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if c9 != 0 {
		aK = aK + c7
		aL = c8
		c6 = c9
		goto b3
	}
	da = c8
	goto b2
b4:
	aM = 0
	goto O
bq:
	aR = base.B2i32(aN|aO == 0)
	goto J
br:
	aP = b + 1041
	aQ = aO
	dd = dc
b5:
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[72]))))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+uint32(_consts[72]))))
	if gv != gx {
		goto b6
	}
	de = 1
	df = aQ + de
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if dg != 0 {
		aP = aP + de
		aQ = df
		dd = dg
		goto b5
	}
	dh = df
	goto bs
b6:
	aR = 0
	goto J
bt:
	gz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gA = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[gA].(func(*base.Module, int32))(m, gz)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, _consts[75]))
	di = m.T0[gC].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = di
	if di != 0 {
		goto b
	}
	f = 27
	goto c
bu:
	aW = base.B2i32(aS|aT == 0)
	goto K
bv:
	aU = b + 1041
	aV = aT
	dk = dj
b7:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[72]))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+uint32(_consts[72]))))
	if gE != gG {
		goto b8
	}
	dl = 1
	dm = aV + dl
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if dn != 0 {
		aU = aU + dl
		aV = dm
		dk = dn
		goto b7
	}
	do = dm
	goto bw
b8:
	aW = 0
	goto K
bx:
	gI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gJ = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[gJ].(func(*base.Module, int32))(m, gI)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, _consts[75]))
	dp = m.T0[gL].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dp
	if dp != 0 {
		goto b
	}
	f = 27
	goto c
by:
	a1 = base.B2i32(aX|aY == 0)
	goto L
bz:
	aZ = b + 1041
	a0 = aY
	dr = dq
b9:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[72]))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+uint32(_consts[72]))))
	if gN != gP {
		goto ca
	}
	ds = 1
	dt = a0 + ds
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if du != 0 {
		aZ = aZ + ds
		a0 = dt
		dr = du
		goto b9
	}
	dv = dt
	goto bA
ca:
	a1 = 0
	goto L
M:
	J = J + 1
	goto bB
cb:
	if x == 0 {
		goto cc
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = gS
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(a2))) = dy
	dC = 0
	goto bD
N:
	goto cb
cc:
	dD = 2
	goto bE
bG:
	gU = *(*int32)(unsafe.Add(a, uint32(dG)))
	gV = Fn21954(m, gU, dH, dI)
	a = m.M
	dJ = base.B2i32(gV != 0)
	goto bH
bI:
	a5 = a4
	a6 = 1
	goto bL
bJ:
	gX = *(*int32)(unsafe.Add(a, uint32(dK)))
	gY = Fn21954(m, gX, dL, dM)
	a = m.M
	dN = base.B2i32(gY != 0)
	goto bK
bM:
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP + 1
	dQ = 0
	goto bN
bO:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = g0
cd:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if base.B2i32(dR != 32)&base.B2i32(dR != 9) == 0 {
		goto ce
	}
	a8 = b + 12
	a9 = b + 4
	g1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	y = 0
cf:
	dT = y + g1
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if dU == 0 {
		goto P
	}
	if dU == 44 {
		goto P
	}
	dV = 1
	dW = y + dV
	if uint32(dW) <= 32 {
		y = dW
		goto cf
	}
	dX = dV
cg:
	dY = dX
ch:
	if dY == 0 {
		a4 = a5
		dF = a6
		goto bF
	}
	goto bP
ce:
	dS = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dS
	a7 = dS
	goto cd
ci:
	if y == 0 {
		goto cj
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = g2
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(a8))) = dT
	dX = 0
	goto cg
P:
	goto ci
cj:
	dY = 2
	goto ch
bQ:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	g4 = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[g4].(func(*base.Module, int32))(m, g3)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[75]))
	dZ = m.T0[g6].(func(*base.Module, int32) int32)(m, 8734635)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dZ
	if dZ == 0 {
		goto bR
	}
	goto b
a5:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	if hd&1 == 0 {
		f = 61
		goto c
	}
	goto a6
a7:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if hg&1 != 0 {
		f = d1
		goto c
	}
	goto a8
aV:
	be = base.B2i32(ba|bb == 0)
	goto E
aW:
	bc = b + 1041
	bd = bb
	d3 = d2
ck:
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[72]))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi)+uint32(_consts[72]))))
	if hh != hj {
		goto cl
	}
	d4 = 1
	d5 = bd + d4
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if d6 != 0 {
		bc = bc + d4
		bd = d5
		d3 = d6
		goto ck
	}
	d7 = d5
	goto aX
cl:
	be = 0
	goto E
aY:
	hl = *(*int32)(unsafe.Add(a, uint32(cz)))
	hm = *(*int32)(unsafe.Add(a, _consts[70]))
	m.T0[hm].(func(*base.Module, int32))(m, hl)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, _consts[75]))
	d8 = m.T0[ho].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = d8
	if d8 == 0 {
		goto cm
	}
	bf = b + 16
	bg = 8509756
	if bf == 0 {
		goto cn
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if d9 != 0 {
		goto co
	}
	ee = bg
cp:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	bj = base.B2i32(ht == 0)
Q:
	if bj != 0 {
		goto cq
	}
	bk = b + 16
	bl = 9176621
	if bk == 0 {
		goto cr
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if ef != 0 {
		goto cs
	}
	ek = bl
ct:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	bo = base.B2i32(hy == 0)
R:
	if bo != 0 {
		goto cu
	}
	bp = b + 16
	bq = 9173081
	if bp == 0 {
		goto cv
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if el != 0 {
		goto cw
	}
	eq = bq
cx:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	bt = base.B2i32(hD == 0)
S:
	if bt != 0 {
		goto cy
	}
	bu = b + 16
	bv = 9040318
	if bu == 0 {
		goto cz
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if er != 0 {
		goto cA
	}
	ew = bv
cB:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	by = base.B2i32(hI == 0)
T:
	if by != 0 {
		goto cC
	}
	bz = b + 16
	bA = 9173274
	if bz == 0 {
		goto cD
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if ex != 0 {
		goto cE
	}
	eC = bA
cF:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	bD = base.B2i32(hN == 0)
U:
	if bD != 0 {
		goto cG
	}
	bE = b + 16
	bF = 9040331
	if bE == 0 {
		goto cH
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if eD != 0 {
		goto cI
	}
	eI = bF
cJ:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	bI = base.B2i32(hS == 0)
V:
	if bI == 0 {
		goto cK
	}
	hT = 5
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(hT)
	goto b
cm:
	f = 27
	goto c
cn:
	bj = base.B2i32(bf|bg == 0)
	goto Q
co:
	bh = b + 17
	bi = bg
	ea = d9
cL:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[72]))))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(hr)+uint32(_consts[72]))))
	if hq != hs {
		goto cM
	}
	eb = 1
	ec = bi + eb
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if ed != 0 {
		bh = bh + eb
		bi = ec
		ea = ed
		goto cL
	}
	ee = ec
	goto cp
cM:
	bj = 0
	goto Q
cq:
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(hu)
	goto b
cr:
	bo = base.B2i32(bk|bl == 0)
	goto R
cs:
	bm = b + 17
	bn = bl
	eg = ef
cN:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[72]))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+uint32(_consts[72]))))
	if hv != hx {
		goto cO
	}
	eh = 1
	ei = bn + eh
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if ej != 0 {
		bm = bm + eh
		bn = ei
		eg = ej
		goto cN
	}
	ek = ei
	goto ct
cO:
	bo = 0
	goto R
cu:
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(hz)
	goto b
cv:
	bt = base.B2i32(bp|bq == 0)
	goto S
cw:
	br = b + 17
	bs = bq
	em = el
cP:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[72]))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[72]))))
	if hA != hC {
		goto cQ
	}
	en = 1
	eo = bs + en
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if ep != 0 {
		br = br + en
		bs = eo
		em = ep
		goto cP
	}
	eq = eo
	goto cx
cQ:
	bt = 0
	goto S
cy:
	hE = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(hE)
	goto b
cz:
	by = base.B2i32(bu|bv == 0)
	goto T
cA:
	bw = b + 17
	bx = bv
	es = er
cR:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(es)+uint32(_consts[72]))))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(hG)+uint32(_consts[72]))))
	if hF != hH {
		goto cS
	}
	et = 1
	eu = bx + et
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if ev != 0 {
		bw = bw + et
		bx = eu
		es = ev
		goto cR
	}
	ew = eu
	goto cB
cS:
	by = 0
	goto T
cC:
	hJ = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(hJ)
	goto b
cD:
	bD = base.B2i32(bz|bA == 0)
	goto U
cE:
	bB = b + 17
	bC = bA
	ey = ex
cT:
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(ey)+uint32(_consts[72]))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[72]))))
	if hK != hM {
		goto cU
	}
	ez = 1
	eA = bC + ez
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if eB != 0 {
		bB = bB + ez
		bC = eA
		ey = eB
		goto cT
	}
	eC = eA
	goto cF
cU:
	bD = 0
	goto U
cG:
	hO = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(hO)
	goto b
cH:
	bI = base.B2i32(bE|bF == 0)
	goto V
cI:
	bG = b + 17
	bH = bF
	eE = eD
cV:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[72]))))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(hQ)+uint32(_consts[72]))))
	if hP != hR {
		goto cW
	}
	eF = 1
	eG = bH + eF
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if eH != 0 {
		bG = bG + eF
		bH = eG
		eE = eH
		goto cV
	}
	eI = eG
	goto cJ
cW:
	bI = 0
	goto V
cK:
	f = 61
	goto c
aZ:
	bN = base.B2i32(bJ|bK == 0)
	goto F
a0:
	bL = b + 1041
	bM = bK
	eK = eJ
cX:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[72]))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(hV)+uint32(_consts[72]))))
	if hU != hW {
		goto cY
	}
	eL = 1
	eM = bM + eL
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if eN != 0 {
		bL = bL + eL
		bM = eM
		eK = eN
		goto cX
	}
	eO = eM
	goto a1
cY:
	bN = 0
	goto F
a2:
	bS = base.B2i32(bO|bP == 0)
	goto G
a3:
	bQ = b + 17
	bR = bP
	eQ = eP
cZ:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+uint32(_consts[72]))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+uint32(_consts[72]))))
	if hY != h0 {
		goto c0
	}
	eR = 1
	eS = bR + eR
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if eT != 0 {
		bQ = bQ + eR
		bR = eS
		eQ = eT
		goto cZ
	}
	eU = eS
	goto a4
c0:
	bS = 0
	goto G
aT:
	h = r + 1
	goto f
ar:
	h6 = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	if h6 <= 0 {
		goto t
	}
	goto as
at:
	N = base.B2i32(h9|B == 0) & 1
	goto n
au:
	bZ = B
	b0 = bT
	b1 = eX
	goto u
aw:
	N = 0
	goto n
ax:
	N = 1
	goto n
ay:
	il = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	if il <= 0 {
		goto v
	}
	goto az
p:
	if s == 0 {
		Q = t
		goto k
	}
	goto x
aA:
	P = base.B2i32(io|C == 0) & 1
	goto o
aB:
	b9 = C
	ca = b3
	cb = e4
	goto w
aD:
	P = 0
	goto o
aE:
	P = 1
	goto o
aF:
	iz = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	if iz <= 0 {
		goto y
	}
	goto aG
aH:
	ce = fc
	goto aI
aK:
	ff = cf + 1
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff
	cf = ff
	goto aJ
}
func Fn22634(m *base.Module, l0 int32) {
	a := m.M
	var v, aj, ak, al, F, w, x, am, p, n, o, q, G, an, H, I int32
	var ao, J, ap, aq, K, ar, L, as, y, z, s, at, N, O, au, P int32
	var b, Q, c, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, t, R, bx, d, S, C, by, D, T, bz, U, V, W int32
	var bA, u, A, bB, X, bC, Y, Z, aa, bD, bE, ab, ac, bF, ad, ae int32
	var af, bG, r, E, B, bH, bI, ag, bJ, bK, ah, k, l, ai, bL, bM int32
	var e, f, g, h, i, j float64
	v = 0
	aj = m.G0
	m.G0 = aj - 32
	ak = m.G0
	if ak < v {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < al {
		goto f
	}
g:
	bM = m.G0
	m.G0 = bM + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	w = F + 96
	x = F + 4
	am = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	p = v
	n = am
	o = v
	q = v
h:
	G = *(*int32)(unsafe.Add(a, uint32(n)+36))
	switch G - 1 {
	case 0:
		d = 15284
		goto a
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
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	case 15:
		goto w
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 7
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = ao
x:
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	m.T0[ap].(func(*base.Module, int32))(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto y
	}
	K = q << 2
	*(*int32)(unsafe.Add(a, uint32(x+K))) = o
	ar = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if ar == 0 {
		k = p
		l = o
		goto b
	}
	L = K + w
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if as == p {
		k = p
		l = o
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if y == 0 {
		k = p
		l = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	switch p - 1 {
	case 0:
		V = y
		W = o
		goto c
	case 1:
		b = y
		Q = o
		goto d
	default:
		ae = y
		af = o
	}
z:
	bG = *(*int32)(unsafe.Add(a, uint32(n)+80))
	r = bG
	E = -128
A:
	B = ae + E
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(B+128))))
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(B+130))))
	*(*int32)(unsafe.Add(a, uint32(r+4))) = bI
	ag = 8
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(B+132))))
	*(*int32)(unsafe.Add(a, uint32(r+ag))) = bJ
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(B+134))))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bK
	ah = E + ag
	if ah != 0 {
		r = r + 16
		E = ah
		goto A
	}
	k = 0
	l = af
b:
	ai = q + 1
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ai < bL {
		p = k
		n = n + 84
		o = l
		q = ai
		goto h
	}
	goto g
B:
	ac = S + w
	bF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bF == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if ad == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ae = ad
	af = d
	goto z
c:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+80))
	u = 0
	A = bA
E:
	bB = int32(*(*int16)(unsafe.Add(a, uint32(u)+uint32(_consts[76]))))
	X = u + V
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	Y = 2048
	Z = 12
	*(*int32)(unsafe.Add(a, uint32(A))) = (bB*bC + Y) >> (uint(Z) % 32)
	aa = 4
	bD = int32(*(*int16)(unsafe.Add(a, uint32(u)+uint32(_consts[77]))))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(X+2))))
	*(*int32)(unsafe.Add(a, uint32(A+aa))) = (bD*bE + Y) >> (uint(Z) % 32)
	ab = u + aa
	if ab != 128 {
		u = ab
		A = A + 8
		goto E
	}
	k = 1
	l = W
	goto b
F:
	D = 1
	T = R + w
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if bz == D {
		k = D
		l = t
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if U == 0 {
		k = D
		l = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	V = U
	W = t
	goto c
a:
	S = q << 2
	*(*int32)(unsafe.Add(a, uint32(x+S))) = d
	C = 0
	by = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if by != 0 {
		goto B
	}
	k = C
	l = d
	goto b
i:
	d = 15301
	goto a
G:
	t = 15300
	R = q << 2
	*(*int32)(unsafe.Add(a, uint32(x+R))) = t
	bx = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if bx != 0 {
		goto F
	}
	k = 1
	l = t
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(n)+80))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*float32)(unsafe.Add(a, uint32(c))) = base.F32_convert_i32_u(av)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	*(*float32)(unsafe.Add(a, uint32(c)+16)) = base.F32_convert_i32_u(aw)
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	e = float64(1.387039845)
	*(*float32)(unsafe.Add(a, uint32(c)+4)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(ax), e))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	f = float64(1.306562965)
	*(*float32)(unsafe.Add(a, uint32(c)+8)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(ay), f))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	g = float64(1.175875602)
	*(*float32)(unsafe.Add(a, uint32(c)+12)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(az), g))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	h = float64(0.785694958)
	*(*float32)(unsafe.Add(a, uint32(c)+20)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aA), h))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	i = float64(0.5411961)
	*(*float32)(unsafe.Add(a, uint32(c)+24)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aB), i))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	j = float64(0.275899379)
	*(*float32)(unsafe.Add(a, uint32(c)+28)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aC), j))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	*(*float32)(unsafe.Add(a, uint32(c)+32)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aD), e))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*float32)(unsafe.Add(a, uint32(c)+48)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aE), e))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	*(*float32)(unsafe.Add(a, uint32(c)+64)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aF), f))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*float32)(unsafe.Add(a, uint32(c)+36)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aG), e), e))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*float32)(unsafe.Add(a, uint32(c)+40)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aH), e), f))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*float32)(unsafe.Add(a, uint32(c)+44)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aI), e), g))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	*(*float32)(unsafe.Add(a, uint32(c)+52)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aJ), e), h))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*float32)(unsafe.Add(a, uint32(c)+56)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aK), e), i))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	*(*float32)(unsafe.Add(a, uint32(c)+60)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aL), e), j))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	*(*float32)(unsafe.Add(a, uint32(c)+68)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aM), f), e))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	*(*float32)(unsafe.Add(a, uint32(c)+80)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aN), f))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	*(*float32)(unsafe.Add(a, uint32(c)+96)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aO), g))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	*(*float32)(unsafe.Add(a, uint32(c)+72)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aP), f), f))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	*(*float32)(unsafe.Add(a, uint32(c)+76)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aQ), f), g))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	*(*float32)(unsafe.Add(a, uint32(c)+84)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aR), f), h))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	*(*float32)(unsafe.Add(a, uint32(c)+88)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aS), f), i))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	*(*float32)(unsafe.Add(a, uint32(c)+92)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aT), f), j))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	*(*float32)(unsafe.Add(a, uint32(c)+100)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aU), g), e))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	*(*float32)(unsafe.Add(a, uint32(c)+104)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aV), g), f))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	*(*float32)(unsafe.Add(a, uint32(c)+108)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aW), g), g))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	*(*float32)(unsafe.Add(a, uint32(c)+112)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aX), g))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	*(*float32)(unsafe.Add(a, uint32(c)+116)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aY), g), h))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	*(*float32)(unsafe.Add(a, uint32(c)+120)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aZ), g), i))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+62)))
	*(*float32)(unsafe.Add(a, uint32(c)+124)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(a0), g), j))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	*(*float32)(unsafe.Add(a, uint32(c)+128)) = base.F32_convert_i32_u(a1)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+66)))
	*(*float32)(unsafe.Add(a, uint32(c)+132)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a2), e))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	*(*float32)(unsafe.Add(a, uint32(c)+136)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a3), f))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+70)))
	*(*float32)(unsafe.Add(a, uint32(c)+140)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a4), g))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+72)))
	*(*float32)(unsafe.Add(a, uint32(c)+144)) = base.F32_convert_i32_u(a5)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+74)))
	*(*float32)(unsafe.Add(a, uint32(c)+148)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a6), h))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+76)))
	*(*float32)(unsafe.Add(a, uint32(c)+152)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a7), i))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+78)))
	*(*float32)(unsafe.Add(a, uint32(c)+156)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a8), j))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	*(*float32)(unsafe.Add(a, uint32(c)+160)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a9), h))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+82)))
	*(*float32)(unsafe.Add(a, uint32(c)+164)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(ba), h), e))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	*(*float32)(unsafe.Add(a, uint32(c)+168)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bb), h), f))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+86)))
	*(*float32)(unsafe.Add(a, uint32(c)+172)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bc), h), g))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	*(*float32)(unsafe.Add(a, uint32(c)+176)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bd), h))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b)+90)))
	*(*float32)(unsafe.Add(a, uint32(c)+180)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(be), h), h))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+92)))
	*(*float32)(unsafe.Add(a, uint32(c)+184)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bf), h), i))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+94)))
	*(*float32)(unsafe.Add(a, uint32(c)+188)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bg), h), j))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	*(*float32)(unsafe.Add(a, uint32(c)+192)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bh), i))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+98)))
	*(*float32)(unsafe.Add(a, uint32(c)+196)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bi), i), e))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+100)))
	*(*float32)(unsafe.Add(a, uint32(c)+200)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bj), i), f))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+102)))
	*(*float32)(unsafe.Add(a, uint32(c)+204)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bk), i), g))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+104)))
	*(*float32)(unsafe.Add(a, uint32(c)+208)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bl), i))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	*(*float32)(unsafe.Add(a, uint32(c)+212)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bm), i), h))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+108)))
	*(*float32)(unsafe.Add(a, uint32(c)+216)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bn), i), i))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+110)))
	*(*float32)(unsafe.Add(a, uint32(c)+220)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bo), i), j))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+112)))
	*(*float32)(unsafe.Add(a, uint32(c)+224)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bp), j))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+114)))
	*(*float32)(unsafe.Add(a, uint32(c)+228)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bq), j), e))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(b)+116)))
	*(*float32)(unsafe.Add(a, uint32(c)+232)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(br), j), f))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+118)))
	*(*float32)(unsafe.Add(a, uint32(c)+236)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bs), j), g))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	*(*float32)(unsafe.Add(a, uint32(c)+240)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bt), j))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+122)))
	*(*float32)(unsafe.Add(a, uint32(c)+244)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bu), j), h))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+124)))
	*(*float32)(unsafe.Add(a, uint32(c)+248)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bv), j), i))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+126)))
	*(*float32)(unsafe.Add(a, uint32(c)+252)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bw), j), j))
	k = 2
	l = Q
	goto b
H:
	z = 2
	s = 15299
	*(*int32)(unsafe.Add(a, uint32(x+q<<(uint(z)%32)))) = s
	at = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if at == 0 {
		k = z
		l = s
		goto b
	}
	N = 2
	O = w + q<<(uint(N)%32)
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if au == N {
		k = z
		l = s
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if P == 0 {
		k = z
		l = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 2
	b = P
	Q = s
	goto d
w:
	d = 15298
	goto a
v:
	d = 15297
	goto a
u:
	d = 15296
	goto a
t:
	d = 15295
	goto a
s:
	d = 15294
	goto a
r:
	d = 15293
	goto a
q:
	d = 15292
	goto a
p:
	d = 15291
	goto a
o:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	switch an {
	case 0:
		d = 15290
		goto a
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 48
	J = H
	goto x
n:
	d = 15289
	goto a
m:
	d = 15288
	goto a
l:
	d = 15287
	goto a
k:
	d = 15286
	goto a
j:
	d = 15285
	goto a
y:
	return
C:
	k = C
	l = d
	goto b
D:
	k = C
	l = d
	goto b
}
func Fn22635(m *base.Module, l0 int32) {
	a := m.M
	var w, ai, aj, ak, G, x, y, al, p, n, o, q, H, am, I, J int32
	var an, K, ao, ap, L, aq, N, ar, z, A, s, as, O, P, at, Q int32
	var b, R, c, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, t, S, bw, d, T, D, bx, E, U, by, V, W, X int32
	var bz, u, B, v, bA, Y, bB, Z, bC, bD, aa, ab, bE, ac, ad, ae int32
	var bF, r, F, C, bG, bH, af, bI, bJ, ag, k, l, ah, bK, bL int32
	var e, f, g, h, i, j float64
	w = 0
	ai = m.G0
	m.G0 = ai - 32
	aj = m.G0
	if aj < w {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < ak {
		goto f
	}
g:
	bL = m.G0
	m.G0 = bL + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	x = G + 96
	y = G + 44
	al = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	p = w
	n = al
	o = w
	q = w
h:
	H = *(*int32)(unsafe.Add(a, uint32(n)+36))
	switch H - 1 {
	case 0:
		d = 15303
		goto a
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
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	case 15:
		goto w
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = 7
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = an
x:
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	m.T0[ao].(func(*base.Module, int32))(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto y
	}
	L = q << 2
	*(*int32)(unsafe.Add(a, uint32(y+L))) = o
	aq = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if aq == 0 {
		k = p
		l = o
		goto b
	}
	N = L + x
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if ar == p {
		k = p
		l = o
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if z == 0 {
		k = p
		l = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = p
	switch p - 1 {
	case 0:
		W = z
		X = o
		goto c
	case 1:
		b = z
		R = o
		goto d
	default:
		ad = z
		ae = o
	}
z:
	bF = *(*int32)(unsafe.Add(a, uint32(n)+80))
	r = bF
	F = -128
A:
	C = ad + F
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(C+128))))
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(C+130))))
	*(*int32)(unsafe.Add(a, uint32(r+4))) = bH
	af = 8
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(C+132))))
	*(*int32)(unsafe.Add(a, uint32(r+af))) = bI
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(C+134))))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bJ
	ag = F + af
	if ag != 0 {
		r = r + 16
		F = ag
		goto A
	}
	k = 0
	l = ae
b:
	ah = q + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ah < bK {
		p = k
		n = n + 84
		o = l
		q = ah
		goto h
	}
	goto g
B:
	ab = T + x
	bE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bE == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if ac == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ad = ac
	ae = d
	goto z
c:
	bz = *(*int32)(unsafe.Add(a, uint32(n)+80))
	u = 0
	B = bz
E:
	v = 1
	bA = int32(*(*int16)(unsafe.Add(a, uint32(u)+uint32(_consts[78]))))
	Y = u + W
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	*(*int32)(unsafe.Add(a, uint32(B))) = (bA*bB + v) >> (uint(v) % 32)
	Z = 4
	bC = int32(*(*int16)(unsafe.Add(a, uint32(u)+uint32(_consts[79]))))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(Y+2))))
	*(*int32)(unsafe.Add(a, uint32(B+Z))) = (bC*bD + v) >> (uint(v) % 32)
	aa = u + Z
	if aa != 128 {
		u = aa
		B = B + 8
		goto E
	}
	k = v
	l = X
	goto b
F:
	E = 1
	U = S + x
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if by == E {
		k = E
		l = t
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if V == 0 {
		k = E
		l = t
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	W = V
	X = t
	goto c
a:
	T = q << 2
	*(*int32)(unsafe.Add(a, uint32(y+T))) = d
	D = 0
	bx = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if bx != 0 {
		goto B
	}
	k = D
	l = d
	goto b
i:
	d = 15320
	goto a
G:
	t = 15319
	S = q << 2
	*(*int32)(unsafe.Add(a, uint32(y+S))) = t
	bw = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if bw != 0 {
		goto F
	}
	k = 1
	l = t
	goto b
d:
	c = *(*int32)(unsafe.Add(a, uint32(n)+80))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*float32)(unsafe.Add(a, uint32(c))) = base.F32_convert_i32_u(au)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	*(*float32)(unsafe.Add(a, uint32(c)+16)) = base.F32_convert_i32_u(av)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	e = float64(1.387039845)
	*(*float32)(unsafe.Add(a, uint32(c)+4)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aw), e))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	f = float64(1.306562965)
	*(*float32)(unsafe.Add(a, uint32(c)+8)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(ax), f))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	g = float64(1.175875602)
	*(*float32)(unsafe.Add(a, uint32(c)+12)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(ay), g))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	h = float64(0.785694958)
	*(*float32)(unsafe.Add(a, uint32(c)+20)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(az), h))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	i = float64(0.5411961)
	*(*float32)(unsafe.Add(a, uint32(c)+24)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aA), i))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	j = float64(0.275899379)
	*(*float32)(unsafe.Add(a, uint32(c)+28)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aB), j))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	*(*float32)(unsafe.Add(a, uint32(c)+32)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aC), e))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*float32)(unsafe.Add(a, uint32(c)+48)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aD), e))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	*(*float32)(unsafe.Add(a, uint32(c)+64)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aE), f))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	*(*float32)(unsafe.Add(a, uint32(c)+36)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aF), e), e))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	*(*float32)(unsafe.Add(a, uint32(c)+40)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aG), e), f))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*float32)(unsafe.Add(a, uint32(c)+44)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aH), e), g))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	*(*float32)(unsafe.Add(a, uint32(c)+52)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aI), e), h))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	*(*float32)(unsafe.Add(a, uint32(c)+56)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aJ), e), i))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	*(*float32)(unsafe.Add(a, uint32(c)+60)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aK), e), j))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	*(*float32)(unsafe.Add(a, uint32(c)+68)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aL), f), e))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	*(*float32)(unsafe.Add(a, uint32(c)+80)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aM), f))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	*(*float32)(unsafe.Add(a, uint32(c)+96)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aN), g))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	*(*float32)(unsafe.Add(a, uint32(c)+72)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aO), f), f))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	*(*float32)(unsafe.Add(a, uint32(c)+76)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aP), f), g))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	*(*float32)(unsafe.Add(a, uint32(c)+84)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aQ), f), h))
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b)+44)))
	*(*float32)(unsafe.Add(a, uint32(c)+88)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aR), f), i))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+46)))
	*(*float32)(unsafe.Add(a, uint32(c)+92)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aS), f), j))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	*(*float32)(unsafe.Add(a, uint32(c)+100)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aT), g), e))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+52)))
	*(*float32)(unsafe.Add(a, uint32(c)+104)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aU), g), f))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+54)))
	*(*float32)(unsafe.Add(a, uint32(c)+108)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aV), g), g))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	*(*float32)(unsafe.Add(a, uint32(c)+112)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(aW), g))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+58)))
	*(*float32)(unsafe.Add(a, uint32(c)+116)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aX), g), h))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+60)))
	*(*float32)(unsafe.Add(a, uint32(c)+120)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aY), g), i))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+62)))
	*(*float32)(unsafe.Add(a, uint32(c)+124)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(aZ), g), j))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+64)))
	*(*float32)(unsafe.Add(a, uint32(c)+128)) = base.F32_convert_i32_u(a0)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+66)))
	*(*float32)(unsafe.Add(a, uint32(c)+132)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a1), e))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	*(*float32)(unsafe.Add(a, uint32(c)+136)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a2), f))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+70)))
	*(*float32)(unsafe.Add(a, uint32(c)+140)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a3), g))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+72)))
	*(*float32)(unsafe.Add(a, uint32(c)+144)) = base.F32_convert_i32_u(a4)
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+74)))
	*(*float32)(unsafe.Add(a, uint32(c)+148)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a5), h))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+76)))
	*(*float32)(unsafe.Add(a, uint32(c)+152)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a6), i))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+78)))
	*(*float32)(unsafe.Add(a, uint32(c)+156)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a7), j))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	*(*float32)(unsafe.Add(a, uint32(c)+160)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(a8), h))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+82)))
	*(*float32)(unsafe.Add(a, uint32(c)+164)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(a9), h), e))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+84)))
	*(*float32)(unsafe.Add(a, uint32(c)+168)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(ba), h), f))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+86)))
	*(*float32)(unsafe.Add(a, uint32(c)+172)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bb), h), g))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+88)))
	*(*float32)(unsafe.Add(a, uint32(c)+176)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bc), h))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+90)))
	*(*float32)(unsafe.Add(a, uint32(c)+180)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bd), h), h))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(b)+92)))
	*(*float32)(unsafe.Add(a, uint32(c)+184)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(be), h), i))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+94)))
	*(*float32)(unsafe.Add(a, uint32(c)+188)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bf), h), j))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	*(*float32)(unsafe.Add(a, uint32(c)+192)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bg), i))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+98)))
	*(*float32)(unsafe.Add(a, uint32(c)+196)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bh), i), e))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+100)))
	*(*float32)(unsafe.Add(a, uint32(c)+200)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bi), i), f))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+102)))
	*(*float32)(unsafe.Add(a, uint32(c)+204)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bj), i), g))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+104)))
	*(*float32)(unsafe.Add(a, uint32(c)+208)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bk), i))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	*(*float32)(unsafe.Add(a, uint32(c)+212)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bl), i), h))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+108)))
	*(*float32)(unsafe.Add(a, uint32(c)+216)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bm), i), i))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(b)+110)))
	*(*float32)(unsafe.Add(a, uint32(c)+220)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bn), i), j))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+112)))
	*(*float32)(unsafe.Add(a, uint32(c)+224)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bo), j))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+114)))
	*(*float32)(unsafe.Add(a, uint32(c)+228)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bp), j), e))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+116)))
	*(*float32)(unsafe.Add(a, uint32(c)+232)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bq), j), f))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(b)+118)))
	*(*float32)(unsafe.Add(a, uint32(c)+236)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(br), j), g))
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	*(*float32)(unsafe.Add(a, uint32(c)+240)) = base.F32_demote_f64(base.F64_mul(base.F64_convert_i32_u(bs), j))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+122)))
	*(*float32)(unsafe.Add(a, uint32(c)+244)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bt), j), h))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+124)))
	*(*float32)(unsafe.Add(a, uint32(c)+248)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bu), j), i))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+126)))
	*(*float32)(unsafe.Add(a, uint32(c)+252)) = base.F32_demote_f64(base.F64_mul(base.F64_mul(base.F64_convert_i32_u(bv), j), j))
	k = 2
	l = R
	goto b
H:
	A = 2
	s = 15318
	*(*int32)(unsafe.Add(a, uint32(y+q<<(uint(A)%32)))) = s
	as = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if as == 0 {
		k = A
		l = s
		goto b
	}
	O = 2
	P = x + q<<(uint(O)%32)
	at = *(*int32)(unsafe.Add(a, uint32(P)))
	if at == O {
		k = A
		l = s
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+76))
	if Q == 0 {
		k = A
		l = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 2
	b = Q
	R = s
	goto d
w:
	d = 15317
	goto a
v:
	d = 15316
	goto a
u:
	d = 15315
	goto a
t:
	d = 15314
	goto a
s:
	d = 15313
	goto a
r:
	d = 15312
	goto a
q:
	d = 15311
	goto a
p:
	d = 15310
	goto a
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	switch am {
	case 0:
		d = 15309
		goto a
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 48
	K = I
	goto x
n:
	d = 15308
	goto a
m:
	d = 15307
	goto a
l:
	d = 15306
	goto a
k:
	d = 15305
	goto a
j:
	d = 15304
	goto a
y:
	return
C:
	k = D
	l = d
	goto b
D:
	k = D
	l = d
	goto b
}
func Fn25452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM int64
	var aN, aO, cH, cI, aP, cJ, cK, cL, cM, aQ, f, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, aR, aS, cV, cW, cX, cY, ac, cZ, c0, c1, x, c2, c3 int32
	var aT, c4, c5, c6, c7, c8, aU, j, aV, g, c9, t, aW, B, aX, da int32
	var aY, aZ, a0, c, k, l, a1, a2, db, ad, ae, dc, af, q, a3, y int32
	var a4, C, dd, a5, a6, a7, a8, n, D, E, de, ag, ah, df, ai, a9 int32
	var h, ba, bb, bc, r, aj, dg, dh, di, dj, ak, bd, dk, be, bf, dl int32
	var dm, al, am, bg, an, dn, bh, bi, bj, F, ao, ap, bk, do, bl, bm int32
	var dp, dq, aq, z, dr, ds, dt, du, ar, dv, dw, dx, dy, bn, G, bo int32
	var e, dz, as, H, dA, b, dB, at, dC, dD, dE, bp, I, au, dF, dG int32
	var dH, bq, av, dI, dJ, dK, dL, dM, dN, br, bs, dO, J, s, dP, u int32
	var dQ, aw, dR, K, dS, bt, bu, dT, dU, dV, bv, dW, bw, bx, by, bz int32
	var bA, dX, bB, L, ax, dY, bC, N, bD, dZ, bE, d0, d1, d2, d3, bF int32
	var bG, bH, bI, bJ, d4, bK, O, ay, d5, bL, P, bM, d6, Q, d7, d8 int32
	var bN, d9, ea, eb, ec, bO, ed, bP, ee, bQ, az, ef, aA, bR, bS, eg int32
	var bT, eh, ei, bU, ej, aB, ek, el, em, en, aC, eo, ep, eq, er, bV int32
	var bW, bX, bY, bZ, es, b0, R, aD, et, b1, S, eu, ev, ew, ex, b2 int32
	var b3, b4, b5, b6, ey, b7, T, aE, ez, b8, U, eA, eB, V, eC, eD int32
	var v, b9, ca, aF, eE, w, cb, W, cc, eF, cd, ce, cf, d, o, p int32
	var cg, ch, ci, cj, ck, cl, eG, cm, X, aG, eH, cn, Y, co, eI, cp int32
	var eJ, eK, cq, cr, cs, ct, cu, eL, cv, Z, aH, eM, cw, aa, i, cx int32
	var eN, A, cy, eO, ab, cz, eP, eQ, cA, eR, cB, cC, aI, eS, eT, cD int32
	var eU, cE, aJ, eV, eW, cF, eX, eY, aK, cG, aL int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cP, dl, dp, dU, eb, el, ep, eu, ew, eA, eJ, eS, eV
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aM
	aN = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(aN)
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+96)) = uint16(aN)
	aO = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23950996
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aO
	cH = Fn25690(m, l2)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = cH
	aP = Fn25692(m, l2)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aP
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < cK {
		aL = l0
		goto k
	}
	cL = Fn25751(m, aP, l2)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		aL = l0
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	f = l0 + 4
	cN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	cP = m.T0[cO].(func(*base.Module, int32, int32, int32, int32) int32)(m, aQ, l1, f, l2)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cR <= 0 {
		goto w
	}
	cG = l0
x:
	aL = cG
k:
	return aL
a:
	return 0
w:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(cS)
	Fn25453(m, l0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aR < 0 {
		goto y
	}
	aS = aR >> 5
z:
	if aS == 0 {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if aU < 0 {
		goto B
	}
	j = aU >> 5
C:
	if 67108863 < uint32(j) {
		goto D
	}
	aV = j<<6 | 4
E:
	g = Fn25472(m, aV)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if g != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
f:
	Fn25453(m, l0)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	aK = l0
l:
	cG = aK
	goto x
y:
	aS = cU
	goto z
A:
	cV = Fn25472(m, 4)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = cV
	cX = Fn25472(m, 4)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cX
	ac = Fn25472(m, 4)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ac
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if c0 == 0 {
		goto m
	}
	if ac == 0 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c1 != 0 {
		goto G
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	x = Fn25472(m, 68)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 7
		c6 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
		*(*int32)(unsafe.Add(a, uint32(c6))) = 0
		c7 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		*(*int32)(unsafe.Add(a, uint32(c7))) = 1
		goto f
	}
	c3 = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+8)) = uint16(c3)
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 24309316
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aT
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(c5))) = x + 4
	aK = l0
	goto l
B:
	j = c8
	goto C
D:
	aV = -1
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	t = g + 4
	if j == 0 {
		goto n
	}
	aW = j & 7
	if aW != 0 {
		goto H
	}
	a0 = t
I:
	if uint32((j-1)&67108863) < 7 {
		goto n
	}
	c = a0
J:
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(c+452))) = uint16(k)
	l = 24309316
	*(*int32)(unsafe.Add(a, uint32(c+448))) = l
	*(*uint16)(unsafe.Add(a, uint32(c+388))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c+384))) = l
	*(*uint16)(unsafe.Add(a, uint32(c+324))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c+320))) = l
	*(*uint16)(unsafe.Add(a, uint32(c+260))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c+256))) = l
	*(*uint16)(unsafe.Add(a, uint32(c+196))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c+192))) = l
	*(*uint16)(unsafe.Add(a, uint32(c+132))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c+128))) = l
	*(*uint16)(unsafe.Add(a, uint32(c+68))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = l
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	a1 = c + 512
	if a1 != t+j<<6 {
		c = a1
		goto J
	}
n:
	a2 = 0
	db = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if ad < a2 {
		goto K
	}
	ae = ad >> 5
L:
	if uint32(ae) <= uint32(a2) {
		y = 65535
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ad&2 != 0 {
		goto M
	}
	af = dc
N:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(af+0))))
	if q&63488 != 55296 {
		y = q
		goto d
	}
	if q&1024 == 0 {
		goto O
	}
	y = q
d:
	a4 = y
P:
	if uint32(a4) < 65536 {
		goto Q
	}
	C = 2
R:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if a5 < 0 {
		goto S
	}
	a6 = a5 >> 5
T:
	if a6 <= C {
		goto U
	}
	a8 = 0
	n = C
	D = a8
	E = a8
V:
	de = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if ag < 0 {
		goto W
	}
	ah = ag >> 5
X:
	if uint32(ah) <= uint32(n) {
		r = 65535
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ag&2 != 0 {
		goto Y
	}
	ai = df
Z:
	a9 = ai + n<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if h&63488 != 55296 {
		r = h
		goto c
	}
	if h&1024 == 0 {
		goto aa
	}
	if n <= 0 {
		r = h
		goto c
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(a9-2))))
	if bc&64512 != 55296 {
		r = h
		goto c
	}
	r = h + bc<<10 - 56613888
c:
	aj = r
ab:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+52))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	dj = Fn26386(m, di, aj)
	a = m.M
	if int32(uint32(dj^-1)>>31) != 0 {
		goto ac
	}
	al = D
	am = E
ad:
	if uint32(aj) < 65536 {
		goto ae
	}
	bg = 2
af:
	an = bg + n
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if bh < 0 {
		goto ag
	}
	bi = bh >> 5
ah:
	if an < bi {
		n = an
		D = al
		E = am
		goto V
	}
	bj = an
	F = al
	ao = am
ai:
	ap = t + F<<6
	bk = 0
	do = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	bl = int32(*(*int16)(unsafe.Add(a, uint32(ap)+4)))
	if bl < bk {
		goto aj
	}
	bm = bl >> 5
ak:
	dp = Fn26751(m, ap, bk, bm, f, ao, bj-ao)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aq = F + 1
	z = aq << 2
	dr = Fn25472(m, z)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = dr
	dt = Fn25472(m, z)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = dt
	ar = Fn25472(m, z)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ar
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if dw == 0 {
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if dx == 0 {
		goto g
	}
	if ar == 0 {
		goto g
	}
	if F < 0 {
		goto o
	}
	if z == 0 {
		goto o
	}
	base.MemoryFill(m, ar, int32(0), z)
o:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if 0 < dy {
		goto al
	}
	cB = l0
am:
	cC = *(*int32)(unsafe.Add(a, uint32(g)))
	if cC != 0 {
		goto an
	}
ao:
	Fn24939(m, g)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	aK = cB
	goto l
H:
	B = t
	aX = aW
ap:
	da = 2
	*(*uint16)(unsafe.Add(a, uint32(B+4))) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(B))) = 24309316
	aY = B - -64
	aZ = aX - 1
	if aZ != 0 {
		B = aY
		aX = aZ
		goto ap
	}
	a0 = aY
	goto I
K:
	ae = db
	goto L
M:
	af = l0 + 10
	goto N
O:
	if 1 == ae {
		y = q
		goto d
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(af+2))))
	if a3&64512 != 56320 {
		y = q
		goto d
	}
	a4 = q<<10 + a3 - 56613888
	goto P
Q:
	C = 1
	goto R
S:
	a6 = dd
	goto T
U:
	a7 = 0
	bj = C
	F = a7
	ao = a7
	goto ai
W:
	ah = de
	goto X
Y:
	ai = l0 + 10
	goto Z
aa:
	ba = n + 1
	if ba == ah {
		r = h
		goto c
	}
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ai+ba<<1))))
	if bb&64512 != 56320 {
		r = h
		goto c
	}
	aj = h<<10 + bb - 56613888
	goto ab
ac:
	ak = t + D<<6
	bd = 0
	dk = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	be = int32(*(*int16)(unsafe.Add(a, uint32(ak)+4)))
	if be < bd {
		goto aq
	}
	bf = be >> 5
ar:
	dl = Fn26751(m, ak, bd, bf, f, E, n-E)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	al = D + 1
	am = n
	goto ad
aq:
	bf = dk
	goto ar
ae:
	bg = 1
	goto af
ag:
	bi = dn
	goto ah
aj:
	bm = do
	goto ak
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if cE != 0 {
		goto as
	}
p:
	Fn24939(m, g)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto f
al:
	bn = 0
	G = bn
	bo = bn
	e = t
at:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	as = dz + G
	H = 0
	dA = m.G0
	b = dA - 896
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = H
	dB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H < dB {
		ab = H
		goto h
	}
	at = b + 844
	Fn26436(m, at, 15835, 15836, 0, l2)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dD {
		ab = H
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = at
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = 15819
	dE = *(*int32)(unsafe.Add(a, uint32(l2)))
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = bp
	if dE <= bp {
		goto au
	}
av:
	A = 0
i:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+784))
	if cy == 0 {
		ab = A
		goto h
	}
	Fn26438(m, cy)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ab = A
h:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+840))
	if cz != 0 {
		goto aw
	}
ax:
	m.G0 = b + 896
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(eQ+G))) = ab
	cA = bo + 1
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if cA < eR {
		G = G + 4
		bo = cA
		e = e - -64
		goto at
	}
	cB = l0
	goto am
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 15819
	dH = *(*int32)(unsafe.Add(a, uint32(l2)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = bq
	if bq < dH {
		A = I
		goto i
	}
	av = b + 732
	Fn26436(m, av, 15835, 15836, 0, l2)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dJ {
		i = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = av
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = 15819
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < dK {
		i = I
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+840))
	*(*int32)(unsafe.Add(a, uint32(dL)+20)) = 15819
	dM = *(*int32)(unsafe.Add(a, uint32(b)+784))
	*(*int32)(unsafe.Add(a, uint32(dM)+20)) = 15819
	dN = *(*int32)(unsafe.Add(a, uint32(b)+728))
	*(*int32)(unsafe.Add(a, uint32(dN)+20)) = 15819
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b + 208
	br = b + 204
	bs = 256
	dO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if J < 0 {
		goto az
	}
	s = J >> 5
aA:
	dP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dP <= 0 {
		goto aB
	}
	bt = s
aC:
	bu = bt
aD:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b))) = dT
	dU = Fn25457(m, l0, b+728, b+208, bu, l2)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bv = 0
	dW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bv < dW {
		i = bv
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+728))
	bx = b + 200
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = by + 1
	bA = *(*int32)(unsafe.Add(a, uint32(bw)+28))
	if bA <= bz {
		goto aE
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bw)))
	bB = 12
	L = dX + by*bB + bB
	ax = bz
aF:
	dY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 0 <= dY {
		goto aG
	}
	bC = ax + 1
	if bC < bA {
		L = L + 12
		ax = bC
		goto aF
	}
	N = 0
q:
	if N != 0 {
		goto aH
	}
aI:
	V = 0
	eC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V < eC {
		i = V
		goto b
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+840))
	v = *(*int32)(unsafe.Add(a, uint32(eD)+24))
	if v == 0 {
		goto aJ
	}
	b9 = v << 6
	if 67108863 < uint32(v) {
		goto aK
	}
	ca = b9 | 4
aL:
	aF = Fn25472(m, ca)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if aF == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = v
	w = aF + 4
	cb = v & 7
	if cb != 0 {
		goto aN
	}
	cf = w
aO:
	if 7 <= uint32((v-1)&67108863) {
		goto aP
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = -1
	ch = *(*int32)(unsafe.Add(a, uint32(b)+840))
	ci = b + 200
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = cj + 1
	cl = *(*int32)(unsafe.Add(a, uint32(ch)+28))
	if cl <= ck {
		goto aR
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ch)))
	cm = 12
	X = eG + cj*cm + cm
	aG = ck
aS:
	eH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 0 <= eH {
		goto aT
	}
	cn = aG + 1
	if cn < cl {
		X = X + 12
		aG = cn
		goto aS
	}
	Y = 0
r:
	if Y == 0 {
		i = w
		goto b
	}
	co = Y
aU:
	eI = *(*int32)(unsafe.Add(a, uint32(co)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = cp + 1
	eJ = Fn26720(m, w+cp<<6, eI)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+840))
	cr = b + 200
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = cs + 1
	cu = *(*int32)(unsafe.Add(a, uint32(cq)+28))
	if cu <= ct {
		goto aV
	}
	eL = *(*int32)(unsafe.Add(a, uint32(cq)))
	cv = 12
	Z = eL + cs*cv + cv
	aH = ct
aW:
	eM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 0 <= eM {
		goto aX
	}
	cw = aH + 1
	if cw < cu {
		Z = Z + 12
		aH = cw
		goto aW
	}
	aa = 0
s:
	if aa != 0 {
		co = aa
		goto aU
	}
	i = w
b:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if cx == 0 {
		A = i
		goto i
	}
	Fn26438(m, cx)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	A = i
	goto i
au:
	I = 0
	au = b + 788
	Fn26436(m, au, 15835, 15836, I, l2)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dG <= 0 {
		goto ay
	}
	goto av
az:
	s = dO
	goto aA
aB:
	if J&1 != 0 {
		goto aY
	}
	u = *(*int32)(unsafe.Add(a, uint32(br)))
	if u != 0 {
		goto aZ
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	bu = s
	goto aD
aZ:
	if s <= 0 {
		K = u
		goto j
	}
	if bs < s {
		K = u
		goto j
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J&2 != 0 {
		goto a0
	}
	aw = dQ
a1:
	if aw == u {
		K = u
		goto j
	}
	Fn26969(m, u, aw, s)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(br)))
	K = dR
j:
	dS = Fn26973(m, K, bs, s, l2)
	a = m.M
	bt = dS
	goto aC
a0:
	aw = e + 6
	goto a1
aE:
	N = 0
	goto q
aG:
	*(*int32)(unsafe.Add(a, uint32(bx))) = ax
	N = L
	goto q
aH:
	bD = N
a2:
	dZ = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bE = Fn26707(m, b+136, dZ)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+784))
	Fn26453(m, d1)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	Fn25458(m, bE, 1, b+784, l2, 0)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = -1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+784))
	bG = b + 132
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = bH + 1
	bJ = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	if bJ <= bI {
		goto a3
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	bK = 12
	O = d4 + bH*bK + bK
	ay = bI
a4:
	d5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 0 <= d5 {
		goto a5
	}
	bL = ay + 1
	if bL < bJ {
		O = O + 12
		ay = bL
		goto a4
	}
	P = 0
t:
	if P != 0 {
		goto a6
	}
a7:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+728))
	b3 = b + 200
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = b4 + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b2)+28))
	if b6 <= b5 {
		goto a8
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b2)))
	b7 = 12
	T = ey + b4*b7 + b7
	aE = b5
a9:
	ez = *(*int32)(unsafe.Add(a, uint32(T)))
	if 0 <= ez {
		goto ba
	}
	b8 = aE + 1
	if b8 < b6 {
		T = T + 12
		aE = b8
		goto a9
	}
	U = 0
u:
	eA = Fn26714(m, bE)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if U != 0 {
		bD = U
		goto a2
	}
	goto aI
a3:
	P = 0
	goto t
a5:
	*(*int32)(unsafe.Add(a, uint32(bG))) = ay
	P = O
	goto t
a6:
	bM = P
bb:
	d6 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	Q = Fn26707(m, b+68, d6)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	d8 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(d8)
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	d9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	eb = m.T0[ea].(func(*base.Module, int32, int32, int32, int32) int32)(m, bN, Q, b+4, l2)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	if bO&1 != 0 {
		goto bc
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if bP&1 != 0 {
		goto e
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bQ = base.I32_extend16_s(bO)
	if bQ < 0 {
		goto bd
	}
	az = bQ >> 5
be:
	ef = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = base.I32_extend16_s(bP)
	if aA < 0 {
		goto bf
	}
	bR = aA >> 5
bg:
	if az != bR {
		goto e
	}
	bS = b + 4
	eg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aA&2 != 0 {
		goto bh
	}
	bT = eg
bi:
	eh = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+4)))
	if ei&2 != 0 {
		goto bj
	}
	bU = eh
bk:
	ej = Fn28009(m, bU, bT, az<<1)
	a = m.M
	if base.B2i32(ej == 0) == 0 {
		goto e
	}
bl:
	aB = Fn25472(m, 64)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if aB != 0 {
		goto bm
	}
bn:
	en = *(*int32)(unsafe.Add(a, uint32(b)+840))
	aC = Fn25472(m, 64)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if aC != 0 {
		goto bo
	}
bp:
	Fn26445(m, en, aC, aB, l2)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
e:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+784))
	bW = b + 132
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = bX + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	if bZ <= bY {
		goto bq
	}
	es = *(*int32)(unsafe.Add(a, uint32(bV)))
	b0 = 12
	R = es + bX*b0 + b0
	aD = bY
br:
	et = *(*int32)(unsafe.Add(a, uint32(R)))
	if 0 <= et {
		goto bs
	}
	b1 = aD + 1
	if b1 < bZ {
		R = R + 12
		aD = b1
		goto br
	}
	S = 0
v:
	eu = Fn26714(m, b+4)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ew = Fn26714(m, Q)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if S != 0 {
		bM = S
		goto bb
	}
	goto a7
bc:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ed&1 != 0 {
		goto bl
	}
	goto e
bd:
	az = ee
	goto be
bf:
	bR = ef
	goto bg
bh:
	bT = e + 6
	goto bi
bj:
	bU = b + 10
	goto bk
bm:
	el = Fn26707(m, aB, Q)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto bn
bo:
	ep = Fn26707(m, aC, Q)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto bp
bq:
	S = 0
	goto v
bs:
	*(*int32)(unsafe.Add(a, uint32(bW))) = aD
	S = R
	goto v
a8:
	U = 0
	goto u
ba:
	*(*int32)(unsafe.Add(a, uint32(b3))) = aE
	U = T
	goto u
aJ:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	i = V
	goto b
aK:
	ca = -1
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	i = V
	goto b
aN:
	W = w
	cc = cb
bt:
	eF = 2
	*(*uint16)(unsafe.Add(a, uint32(W+4))) = uint16(eF)
	*(*int32)(unsafe.Add(a, uint32(W))) = 24309316
	cd = W - -64
	ce = cc - 1
	if ce != 0 {
		W = cd
		cc = ce
		goto bt
	}
	cf = cd
	goto aO
aP:
	d = cf
bu:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(d+452))) = uint16(o)
	p = 24309316
	*(*int32)(unsafe.Add(a, uint32(d+448))) = p
	*(*uint16)(unsafe.Add(a, uint32(d+388))) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d+384))) = p
	*(*uint16)(unsafe.Add(a, uint32(d+324))) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d+320))) = p
	*(*uint16)(unsafe.Add(a, uint32(d+260))) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d+256))) = p
	*(*uint16)(unsafe.Add(a, uint32(d+196))) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d+192))) = p
	*(*uint16)(unsafe.Add(a, uint32(d+132))) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d+128))) = p
	*(*uint16)(unsafe.Add(a, uint32(d+68))) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = p
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	cg = d + 512
	if cg != b9+w {
		d = cg
		goto bu
	}
	goto aQ
aR:
	Y = 0
	goto r
aT:
	*(*int32)(unsafe.Add(a, uint32(ci))) = aG
	Y = X
	goto r
aV:
	aa = 0
	goto s
aX:
	*(*int32)(unsafe.Add(a, uint32(cr))) = aH
	aa = Z
	goto s
aw:
	Fn26438(m, cz)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto ax
an:
	aI = cC << 6
bv:
	eS = Fn26714(m, aI+(g-60))
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	cD = aI + -64
	if cD != 0 {
		aI = cD
		goto bv
	}
	goto ao
as:
	aJ = cE << 6
bw:
	eV = Fn26714(m, aJ+(g-60))
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cF = aJ + -64
	if cF != 0 {
		aJ = cF
		goto bw
	}
	goto p
	goto p
}
func Fn25762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var bc, aL, aa, bd, be, I, dG, dH, bf, dI, bg, bh, bi, bj, aM, bk int32
	var bl, ab, bm, l, r, dJ, dK, dL, dM, dN, dO, dP, ac, ad, s, dQ int32
	var dR, dS, dT, aN, ae, bn, aO, bo, dU, bp, dV, dW, bq, br, dX, n int32
	var e, bs, d, c, t, u, bt, bu, dY, dZ, bv, bw, J, bx, v, d0 int32
	var d1, af, d2, by, d3, bz, bA, aP, bB, bC, d4, aQ, bD, bE, d5, bF int32
	var d6, bG, d7, bH, bI, bJ, bK, K, L, b, f, d8, d9, bL, w, ea int32
	var bM, eb, ec, bN, bO, bP, ag, ed, ee, ef, eg, bQ, eh, ah, ai, bR int32
	var ei, bS, ej, bT, ek, el, aj, em, en, eo, aR, ep, eq, er, es, bU int32
	var et, eu, ev, bV, x, ew, bW, ex, ey, bX, bY, bZ, ak, ez, eA, eB int32
	var eC, b0, eD, al, am, b1, eE, b2, eF, b3, eG, eH, an, eI, eJ, b4 int32
	var eK, b5, b6, eL, eM, eN, eO, b7, y, eP, b8, eQ, eR, b9, ca, cb int32
	var ao, eS, eT, eU, eV, cc, eW, ap, aq, cd, eX, ce, eY, cf, eZ, e0 int32
	var ar, cg, N, ch, e1, e2, ci, O, P, e3, e4, as, e5, cj, e6, ck int32
	var cl, aS, cm, cn, e7, aT, co, cp, e8, cq, e9, cr, fa, cs, fb, at int32
	var au, ct, fc, cu, z, cv, fd, fe, ff, fg, aU, av, fh, fi, Q, aV int32
	var cw, cx, cy, A, fj, cz, fk, fl, cA, cB, cC, aw, fm, fn, fo, fp int32
	var cD, fq, ax, ay, cE, fr, cF, fs, cG, ft, fu, az, aW, cH, fv, fw int32
	var cI, fx, fy, cJ, fz, fA, fB, fC, fD, cK, R, cL, g, fE, fF, cM int32
	var B, fG, fH, fI, fJ, fK, fL, fM, aA, S, fN, aX, fO, C, fP, fQ int32
	var cN, D, fR, fS, E, fT, fU, fV, fW, fX, fY, aB, fZ, o, cO, cP int32
	var f0, f1, f2, f3, cQ, cR, cS, cT, cU, f4, T, aY, cV, p, cW, aC int32
	var U, cX, f5, f6, cY, f7, F, cZ, c0, V, f8, f9, aD, ga, c1, gb int32
	var c2, c3, aZ, c4, c5, gc, a0, c6, c7, gd, c8, ge, c9, gf, a1, gg int32
	var aE, W, aF, gh, G, da, db, gi, gj, gk, h, gl, gm, gn, aG, X int32
	var dc, gp, gq, dd, gr, H, de, df, Y, gs, gt, aH, gu, dg, gv, dh int32
	var di, a2, dj, dk, gw, a3, dl, dm, gx, dn, gy, do, gz, dp, dq, gA int32
	var dr, a4, gB, a5, Z, a6, gC, ds, aI, a7, gD, gE, gF, gG, i, gH int32
	var gI, gJ, gK, gL, gM, dt, a8, gN, gO, du, gP, a9, dv, dw, ba, bb int32
	var gQ, gR, dx, dy, dz, dA, dB, dC, gS, gT, gU, dD, aJ, j, k, aK int32
	var dE, q, dF, gV, gW int32
	_, _, _ = dG, gL, gV
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if l2 != 0 {
		n = l1
		e = l2
		goto k
	}
	aL = 0
ab:
	aa = aL + 2
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l1+aL))))
	if bd == 0 {
		goto ac
	}
	if uint32(bd) < uint32(bc) {
		aL = aa
		goto ab
	}
ac:
	be = l1 + aa
	I = be - 2
	if l4 == 0 {
		goto N
	}
	if aa == 2 {
		goto N
	}
	dG = Fn25743(m, l5, l1, I, l6)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
N:
	bf = 0
	dI = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bf < dI {
		q = bf
		goto e
	}
	bg = 0
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if bh == bg {
		bl = I
		goto ad
	}
	bi = I
	bj = bh
ae:
	if bj == 0 {
		goto af
	}
	aM = bi + 2
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if bk != bg {
		bi = aM
		bj = bk
		goto ae
	}
	bl = aM
ad:
	ab = bl
ag:
	if aa == 2 {
		n = l1
		e = ab
		goto k
	}
	bm = be - 4
	l = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if l&-1024 == 55296 {
		goto ah
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(l) <= 65535 {
		goto ai
	}
	if uint32(l) <= 1114111 {
		goto aj
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ac = dP - 1
l:
	ad = 1
	s = int32(*(*uint16)(unsafe.Add(a, uint32(dJ+ac<<(uint(ad)%32)))))
	if s&ad == 0 {
		goto ak
	}
	if l3 == 0 {
		aN = ad
		goto m
	}
	if s == 1 {
		aN = ad
		goto m
	}
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(s) < uint32(dQ) {
		goto O
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(dR) <= uint32(s) {
		goto O
	}
	ae = base.B2i32(uint32(s&6) < 3)
n:
	if ae != 0 {
		goto al
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if 3 <= bn-aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = aO
	bp = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(bp)+4)))
	if dW&2 != 0 {
		goto an
	}
	bq = dV
ao:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = bq
	br = aO
ap:
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = br
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+24)) = uint8(dX)
	n = bm
	e = ab
k:
	if n == e {
		goto aq
	}
	bs = n
	d = n
ar:
	c = bs
as:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(bc) <= uint32(t) {
		goto at
	}
au:
	K = c + 2
o:
	if e != K {
		c = K
		goto as
	}
	aK = d
P:
	dE = 1
	if l4 == 0 {
		q = dE
		goto e
	}
	if e != aK {
		dF = aK
		goto Q
	}
	q = dE
e:
	return q
b:
	return 1
Q:
	gV = Fn25743(m, l5, dF, e, l6)
	a = m.M
	gW = m.ExcPending
	if gW == 0 {
		goto b
	}
a:
	return 0
af:
	ab = 0
	goto ag
ah:
	ae = 1
	goto n
ai:
	dK = *(*int32)(unsafe.Add(a, uint32(r)))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(dK+int32(uint32(l)>>5)&134217726))))
	ac = dL + l&63
	goto l
aj:
	dM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if !(dM <= l) {
		dO = Fn26383(m, r, l)
		a = m.M
		ac = dO
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ac = dN - 2
	goto l
ak:
	ae = 0
	goto n
m:
	ae = aN
	goto n
O:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(dS+s&65534))))
	aN = base.B2i32(uint32(dT) < 512)
	goto m
al:
	n = I
	e = ab
	goto k
am:
	bo = bn - 2
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = bo
	dU = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = dU + 1
	br = bo
	goto ap
an:
	bq = 29
	goto ao
aq:
	aK = n
	goto P
av:
	aK = k
	goto P
R:
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(f) < uint32(d8) {
		goto aw
	}
	if f != 65024 {
		goto S
	}
	if c == d {
		goto S
	}
	Q = c - 2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if uint32(L) <= 4518 {
		goto ax
	}
	cJ = aV - 44032
	fz = base.I32_rem_u_s(cJ&65535, int32(28))
	if 11171 < uint32(cJ) {
		h = b
		goto c
	}
	if fz != 0 {
		h = b
		goto c
	}
	if l4 == 0 {
		goto ay
	}
	if Q != d {
		goto az
	}
aA:
	fC = Fn25742(m, l5, (L+aV-4519)&65535, 0, l6)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	if fC == 0 {
		goto b
	}
	j = b
	k = b
f:
	if j != e {
		bs = j
		d = k
		goto ar
	}
	goto av
aB:
	J = c + 2
	if t&64512 != 55296 {
		L = t
		b = J
		f = bv
		goto R
	}
	if e == J {
		K = J
		goto o
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bx&64512 != 56320 {
		K = J
		goto o
	}
	v = t<<10 + bx - 56613888
	d0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if d0 <= v {
		goto aC
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+22)))
	if d2 != 0 {
		goto aD
	}
	by = 2040
aE:
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(af+v>>14<<1+by))))
	bz = int32(*(*int16)(unsafe.Add(a, uint32(af+int32(uint32(v)>>8)&62+d3<<1))))
	bA = bz & 65535
	aP = int32(uint32(v) >> 4)
	bB = aP & 31
	if 0 <= bz {
		goto aF
	}
	aQ = 1
	bD = 2
	bE = af + bA&32767<<(uint(aQ)%32) + aP&24<<(uint(aQ)%32) + int32(uint32(bB)>>(uint(bD)%32))&6
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	bF = aP & 7 << (uint(aQ) % 32)
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(bE+bF)+2)))
	bG = d5<<(uint(bF+bD)%32)&196608 | d6
aG:
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	bH = bG + v&15
	bI = d7
aH:
	bJ = c + 4
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(bt+bH<<1))))
	if uint32(bI&65535) <= uint32(bK) {
		L = v
		b = bJ
		f = bK
		goto R
	}
	K = bJ
	goto o
at:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bu = 1
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(dY+int32(uint32(t)>>5)&2046))))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(bt+t&63<<(uint(bu)%32)+dZ<<(uint(bu)%32)))))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(bw) <= uint32(bv) {
		goto aB
	}
	goto au
aC:
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bH = d1 - 2
	bI = bw
	goto aH
aD:
	by = 128
	goto aE
aF:
	bC = 1
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(af+bB<<(uint(bC)%32)+bA<<(uint(bC)%32)))))
	bG = d4
	goto aG
p:
	j = aJ
	k = aJ
	goto f
i:
	if l4 == 0 {
		goto T
	}
	if i == d {
		goto T
	}
	gH = Fn25743(m, l5, d, i, l6)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if gH == 0 {
		goto b
	}
T:
	gJ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	gL = Fn25756(m, l0, i, h, 0, l3, l5, l6)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	dt = 1
	a8 = Fn25756(m, l0, h, e, dt, l3, l5, l6)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < gO {
		q = dt
		goto e
	}
	Fn25761(m, l0, l5, (gK-gJ)>>1, l3)
	a = m.M
	if l4 != 0 {
		aJ = a8
		goto p
	}
	du = 0
	gP = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	dv = gP - a9
	if dv != a8-i {
		q = du
		goto e
	}
	dw = dv >> 1
	if 0 < dw {
		goto aI
	}
aJ:
	dA = 0
aK:
	if dA != 0 {
		q = du
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = dB
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(dC)+4)))
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+24)) = uint8(gU)
	if gT&2 != 0 {
		goto aL
	}
	dD = gS
aM:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = dD
	aJ = a8
	goto p
d:
	i = c
	goto i
q:
	gC = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ds = 1
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(gC+a6<<(uint(ds)%32)))))
	if aI&ds == 0 {
		i = Z
		goto i
	}
	if l3 == 0 {
		goto d
	}
	a7 = aI & 65535
	if a7 == 1 {
		goto d
	}
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(gD) <= uint32(a7) {
		goto aN
	}
aO:
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(gF+aI&65534))))
	if uint32(gG) < 512 {
		goto d
	}
	i = Z
	goto i
U:
	gB = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a5 = a4
	Z = aG
	a6 = gB - 1
	goto q
V:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(G) < uint32(gA) {
		goto aP
	}
	dr = p
aQ:
	j = dr
	k = d
	goto f
c:
	if c == d {
		goto d
	}
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(f) < uint32(gl) {
		goto d
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(gm) <= uint32(f) {
		goto aR
	}
aS:
	aG = c - 2
	X = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if X&63488 != 55296 {
		goto aT
	}
	if X&1024 != 0 {
		goto aU
	}
	dd = 0
aV:
	if dd == 0 {
		goto aW
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	de = c - 4
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	if df&64512 != 55296 {
		a4 = H
		goto U
	}
	Y = X + df<<10 - 56613888
	gs = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if gs <= Y {
		goto aX
	}
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(H)+22)))
	if gu != 0 {
		goto aY
	}
	dg = 2040
aZ:
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(aH+Y>>14<<1+dg))))
	dh = int32(*(*int16)(unsafe.Add(a, uint32(aH+int32(uint32(Y)>>8)&62+gv<<1))))
	di = dh & 65535
	a2 = int32(uint32(Y) >> 4)
	dj = a2 & 31
	if 0 <= dh {
		goto a0
	}
	a3 = 1
	dl = 2
	dm = aH + di&32767<<(uint(a3)%32) + a2&24<<(uint(a3)%32) + int32(uint32(dj)>>(uint(dl)%32))&6
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(dm))))
	dn = a2 & 7 << (uint(a3) % 32)
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(dm+dn)+2)))
	do = gx<<(uint(dn+dl)%32)&196608 | gy
a1:
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dp = gz
	dq = do + Y&15
a2:
	a5 = dp
	Z = de
	a6 = dq
	goto q
aw:
	if l4 == 0 {
		goto a3
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(d9) <= uint32(f) {
		goto a4
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if uint32(f) < uint32(et) {
		goto a5
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if uint32(f) < uint32(eO) {
		h = b
		goto c
	}
	b7 = 1
	if b == e {
		ar = b7
		goto r
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if uint32(y) < uint32(eP) {
		ar = b7
		goto r
	}
	if y&63488 != 55296 {
		goto a6
	}
	if y&1024 != 0 {
		goto s
	}
	b9 = b + 2
	if b9 == e {
		goto s
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if ca&64512 != 56320 {
		goto s
	}
	cb = y<<10 + ca - 56613888
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if eS <= cb {
		goto a7
	}
	eU = Fn26383(m, ao, cb)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = eV
	aq = eU
t:
	cd = 1
	eX = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(eX+aq<<(uint(cd)%32)))))
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(ce) < uint32(eY) {
		ar = cd
		goto r
	}
	cf = ce & 65535
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	ar = base.B2i32(uint32(eZ) <= uint32(cf)) & base.B2i32(uint32(cf) < uint32(e0))
r:
	if ar == 0 {
		goto a8
	}
a9:
	if c == d {
		aJ = b
		goto p
	}
	fh = Fn25743(m, l5, d, c, l6)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if fh == 0 {
		goto b
	}
	j = b
	k = b
	goto f
a3:
	return 0
a4:
	if f&1 != 0 {
		goto ba
	}
bb:
	bL = 1
	if b == e {
		aj = bL
		goto u
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if uint32(w) < uint32(ea) {
		aj = bL
		goto u
	}
	if w&63488 != 55296 {
		goto bc
	}
	if w&1024 != 0 {
		goto v
	}
	bN = b + 2
	if bN == e {
		goto v
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	if bO&64512 != 56320 {
		goto v
	}
	bP = w<<10 + bO - 56613888
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if ed <= bP {
		goto bd
	}
	ef = Fn26383(m, ag, bP)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = eg
	ai = ef
w:
	bR = 1
	ei = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ei+ai<<(uint(bR)%32)))))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(bS) < uint32(ej) {
		aj = bR
		goto u
	}
	bT = bS & 65535
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	el = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	aj = base.B2i32(uint32(ek) <= uint32(bT)) & base.B2i32(uint32(bT) < uint32(el))
u:
	if aj == 0 {
		h = b
		goto c
	}
x:
	if c != d {
		goto be
	}
bf:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	aR = L + int32(uint32(f)>>3) - eo
	if aR <= 65535 {
		goto bg
	}
	er = Fn25740(m, l5, aR, 0, l6)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bU = er
bh:
	if bU == 0 {
		goto b
	}
	j = b
	k = b
	goto f
ba:
	if l3 == 0 {
		goto x
	}
	if f == 1 {
		goto x
	}
	if uint32(f&6) < 3 {
		goto x
	}
	goto bb
bc:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eb = *(*int32)(unsafe.Add(a, uint32(bM)))
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(eb+int32(uint32(w)>>5)&2046))))
	ah = bM
	ai = ec + w&63
	goto w
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eh = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ah = bQ
	ai = eh - 1
	goto w
bd:
	ee = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = ag
	ai = ee - 2
	goto w
be:
	em = Fn25743(m, l5, d, c, l6)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		goto b
	}
	goto bf
bg:
	ep = Fn25742(m, l5, aR&65535, 0, l6)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bU = ep
	goto bh
a5:
	if f&1 != 0 {
		goto bi
	}
bj:
	bV = 1
	if b == e {
		an = bV
		goto y
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if uint32(x) < uint32(ew) {
		an = bV
		goto y
	}
	if x&63488 != 55296 {
		goto bk
	}
	if x&1024 != 0 {
		goto z
	}
	bX = b + 2
	if bX == e {
		goto z
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	if bY&64512 != 56320 {
		goto z
	}
	bZ = x<<10 + bY - 56613888
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ez = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if ez <= bZ {
		goto bl
	}
	eB = Fn26383(m, ak, bZ)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = eC
	am = eB
A:
	b1 = 1
	eE = *(*int32)(unsafe.Add(a, uint32(al)+4))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(eE+am<<(uint(b1)%32)))))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(b2) < uint32(eF) {
		an = b1
		goto y
	}
	b3 = b2 & 65535
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	an = base.B2i32(uint32(eG) <= uint32(b3)) & base.B2i32(uint32(b3) < uint32(eH))
y:
	if an == 0 {
		h = b
		goto c
	}
B:
	if c != d {
		goto bm
	}
bn:
	b4 = 1
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b5 = eK + f&65534
	b6 = b5 + 2
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	eM = Fn25743(m, l5, b6, b6+eL&31<<(uint(b4)%32), l6)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if eM != 0 {
		j = b
		k = b
		goto f
	}
	q = b4
	goto e
bi:
	if l3 == 0 {
		goto B
	}
	if f == 1 {
		goto B
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(eu+f&65534))))
	if uint32(ev) < 512 {
		goto B
	}
	goto bj
bk:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ex = *(*int32)(unsafe.Add(a, uint32(bW)))
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(ex+int32(uint32(x)>>5)&2046))))
	al = bW
	am = ey + x&63
	goto A
z:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eD = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	al = b0
	am = eD - 1
	goto A
bl:
	eA = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = ak
	am = eA - 2
	goto A
bm:
	eI = Fn25743(m, l5, d, c, l6)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if eI == 0 {
		goto b
	}
	goto bn
a6:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(eQ+int32(uint32(y)>>5)&2046))))
	ap = b8
	aq = eR + y&63
	goto t
s:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eW = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	ap = cc
	aq = eW - 1
	goto t
a7:
	eT = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = ao
	aq = eT - 2
	goto t
a8:
	if d == c {
		av = 1
		goto C
	}
	cg = c - 2
	N = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if N&63488 != 55296 {
		goto bo
	}
	if d == cg {
		goto D
	}
	if N&1024 == 0 {
		goto D
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c-4))))
	if ci&64512 != 55296 {
		goto D
	}
	O = N + ci<<10 - 56613888
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e3 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if e3 <= O {
		goto bp
	}
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+22)))
	if e5 != 0 {
		goto bq
	}
	cj = 2040
br:
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(as+O>>14<<1+cj))))
	ck = int32(*(*int16)(unsafe.Add(a, uint32(as+int32(uint32(O)>>8)&62+e6<<1))))
	cl = ck & 65535
	aS = int32(uint32(O) >> 4)
	cm = aS & 31
	if 0 <= ck {
		goto bs
	}
	aT = 1
	co = 2
	cp = as + cl&32767<<(uint(aT)%32) + aS&24<<(uint(aT)%32) + int32(uint32(cm)>>(uint(co)%32))&6
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	cq = aS & 7 << (uint(aT) % 32)
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(cp+cq)+2)))
	cr = e8<<(uint(cq+co)%32)&196608 | e9
bt:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	at = fa
	au = cr + O&15
E:
	ct = 0
	fc = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cu = 1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(fc+au<<(uint(cu)%32)))))
	if z&cu == ct {
		aU = ct
		goto F
	}
	if l3 == 0 {
		av = 1
		goto C
	}
	cv = 1
	if z == cv {
		aU = cv
		goto F
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(z) < uint32(fd) {
		goto W
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(fe) <= uint32(z) {
		goto W
	}
	av = base.B2i32(uint32(z&6) < 3)
C:
	if av == 0 {
		h = b
		goto c
	}
	goto a9
bo:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(e1+int32(uint32(N)>>5)&2046))))
	at = ch
	au = e2 + N&63
	goto E
D:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fb = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	at = cs
	au = fb - 1
	goto E
bp:
	e4 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	at = P
	au = e4 - 2
	goto E
bq:
	cj = 128
	goto br
bs:
	cn = 1
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(as+cm<<(uint(cn)%32)+cl<<(uint(cn)%32)))))
	cr = e7
	goto bt
F:
	av = aU
	goto C
W:
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(ff+z&65534))))
	aU = base.B2i32(uint32(fg) < 512)
	goto F
S:
	if uint32(f) < 65025 {
		h = b
		goto c
	}
	cK = int32(uint32(f) >> 1)
	if l3 == 0 {
		goto g
	}
	if c == d {
		goto g
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c-2))))
	if c-d < 3 {
		g = R
		goto G
	}
	if R&64512 != 56320 {
		g = R
		goto G
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c-4))))
	if cL&64512 != 55296 {
		g = R
		goto G
	}
	g = R + cL<<10 - 56613888
G:
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(g) < uint32(fE) {
		goto g
	}
	if uint32(g) <= 65535 {
		goto bu
	}
bv:
	if g&-1024 != 55296 {
		goto bw
	}
	aX = 1
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(aX) < uint32(fO) {
		o = aX
		goto j
	}
	C = aX
bx:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(fP) <= uint32(C) {
		T = 0
		goto h
	}
	fQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(fQ) <= uint32(C) {
		o = C
		goto j
	}
	cN = C & 6
	if 3 <= uint32(cN) {
		goto by
	}
	aY = int32(uint32(cN) >> 1)
X:
	cV = 255
	if uint32(aY&cV) <= uint32(cK&cV) {
		goto g
	}
	if l4 != 0 {
		h = b
		goto c
	}
	return 0
ax:
	cw = aV - 4352
	if 18 < uint32(cw&65535) {
		h = b
		goto c
	}
	if l4 == 0 {
		goto bz
	}
	if e == b {
		goto Y
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 26 < uint32((cx-4520)&65535) {
		goto Y
	}
	aW = b + 2
	cH = cx - 4519
bA:
	if Q != d {
		goto bB
	}
bC:
	cI = 65535
	fx = Fn25742(m, l5, ((L+cw*21&cI)*28+cH+1754468)&cI, 0, l6)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if fx == 0 {
		goto b
	}
	j = aW
	k = aW
	goto f
bz:
	return 0
Y:
	cy = 1
	if b == e {
		az = cy
		goto H
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if uint32(A) < uint32(fj) {
		az = cy
		goto H
	}
	if A&63488 != 55296 {
		goto bD
	}
	if A&1024 != 0 {
		goto I
	}
	cA = b + 2
	if cA == e {
		goto I
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(cA))))
	if cB&64512 != 56320 {
		goto I
	}
	cC = A<<10 + cB - 56613888
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fm = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if fm <= cC {
		goto bE
	}
	fo = Fn26383(m, aw, cC)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ax = fp
	ay = fo
J:
	cE = 1
	fr = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(fr+ay<<(uint(cE)%32)))))
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(cF) < uint32(fs) {
		az = cE
		goto H
	}
	cG = cF & 65535
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	az = base.B2i32(uint32(ft) <= uint32(cG)) & base.B2i32(uint32(cG) < uint32(fu))
H:
	if az == 0 {
		h = b
		goto c
	}
	aW = b
	cH = 0
	goto bA
bD:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fk = *(*int32)(unsafe.Add(a, uint32(cz)))
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(fk+int32(uint32(A)>>5)&2046))))
	ax = cz
	ay = fl + A&63
	goto J
I:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fq = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	ax = cD
	ay = fq - 1
	goto J
bE:
	fn = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = aw
	ay = fn - 2
	goto J
bB:
	fv = Fn25743(m, l5, d, Q, l6)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv == 0 {
		goto b
	}
	goto bC
ay:
	return 0
az:
	fA = Fn25743(m, l5, d, Q, l6)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA == 0 {
		goto b
	}
	goto aA
g:
	p = b
	cW = cK
bF:
	if e == p {
		goto bG
	}
	aC = p + 2
	U = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if U&63488 != 55296 {
		goto bH
	}
	cY = 0
	if base.B2i32(U&1024 == cY)&base.B2i32(e != aC) == cY {
		goto bI
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if cZ&64512 != 56320 {
		a1 = F
		goto Z
	}
	c0 = p + 4
	V = U<<10 + cZ - 56613888
	f8 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if f8 <= V {
		goto bJ
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(F)+22)))
	if ga != 0 {
		goto bK
	}
	c1 = 2040
bL:
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(aD+V>>14<<1+c1))))
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(aD+int32(uint32(V)>>8)&62+gb<<1))))
	c3 = c2 & 65535
	aZ = int32(uint32(V) >> 4)
	c4 = aZ & 31
	if 0 <= c2 {
		goto bM
	}
	a0 = 1
	c6 = 2
	c7 = aD + c3&32767<<(uint(a0)%32) + aZ&24<<(uint(a0)%32) + int32(uint32(c4)>>(uint(c6)%32))&6
	gd = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	c8 = aZ & 7 << (uint(a0) % 32)
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(c7+c8)+2)))
	c9 = gd<<(uint(c8+c6)%32)&196608 | ge
bN:
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = gf
	W = c0
	aF = c9 + V&15
K:
	gh = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(gh+aF<<1))))
	if uint32(G) < 65026 {
		goto aa
	}
	da = 255
	db = int32(uint32(G) >> 1)
	if uint32(cW&da) <= uint32(db&da) {
		p = W
		cW = db
		goto bF
	}
	if l4 != 0 {
		goto aa
	}
	return 0
bu:
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(fF+int32(uint32(g)>>8)))))
	if cM == 0 {
		goto g
	}
	if int32(1)<<(uint(int32(uint32(g)>>5)&7)%32)&cM == 0 {
		goto g
	}
	goto bv
h:
	aY = T
	goto X
j:
	cO = 0
	cP = o & 65535
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(cP) <= uint32(f0) {
		T = cO
		goto h
	}
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if cP == f1|1 {
		T = cO
		goto h
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(o&65535) < uint32(cQ) {
		goto bO
	}
	cR = f3 + (o - cQ)
bP:
	cS = f2 + cR&65534
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	cU = int32(uint32(cT) >> 8)
	if cT&128 == 0 {
		T = cU
		goto h
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(cS-1))))
	T = f4<<8 | cU
	goto h
bw:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(g) <= 65535 {
		goto bQ
	}
	if uint32(g) <= 1114111 {
		goto bR
	}
	fM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aA = fM - 1
L:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(fG+aA<<1))))
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(S) < uint32(fN) {
		o = S
		goto j
	}
	if uint32(S) < 64512 {
		C = S
		goto bx
	}
	aY = int32(uint32(S)>>1) & 255 * 257
	goto X
bQ:
	fH = *(*int32)(unsafe.Add(a, uint32(B)))
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(fH+int32(uint32(g)>>5)&134217726))))
	aA = fI + g&63
	goto L
bR:
	fJ = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if !(fJ <= g) {
		fL = Fn26383(m, B, g)
		a = m.M
		aA = fL
		goto L
	}
	fK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aA = fK - 2
	goto L
by:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	E = g + int32(uint32(C)>>3) - fS
	if uint32(E) <= 65535 {
		goto bS
	}
	if uint32(E) <= 1114111 {
		goto bT
	}
	fY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aB = fY - 1
M:
	fZ = int32(*(*uint16)(unsafe.Add(a, uint32(fR+aB<<1))))
	o = fZ
	goto j
bS:
	fT = *(*int32)(unsafe.Add(a, uint32(D)))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fT+int32(uint32(E)>>5)&134217726))))
	aB = fU + E&63
	goto M
bT:
	fV = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if !(fV <= E) {
		fX = Fn26383(m, D, E)
		a = m.M
		aB = fX
		goto M
	}
	fW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aB = fW - 2
	goto M
bO:
	cR = o
	goto bP
aa:
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(G) < uint32(gi) {
		goto V
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(gj) <= uint32(G) {
		goto bU
	}
bV:
	h = p
	goto c
bG:
	if l4 == 0 {
		goto b
	}
	dF = d
	goto Q
bH:
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f5 = *(*int32)(unsafe.Add(a, uint32(cX)))
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(f5+int32(uint32(U)>>5)&2046))))
	aE = cX
	W = aC
	aF = f6 + U&63
	goto K
Z:
	gg = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	aE = a1
	W = aC
	aF = gg - 1
	goto K
bI:
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = f7
	goto Z
bJ:
	f9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aE = F
	W = c0
	aF = f9 - 2
	goto K
bK:
	c1 = 128
	goto bL
bM:
	c5 = 1
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(aD+c4<<(uint(c5)%32)+c3<<(uint(c5)%32)))))
	c9 = gc
	goto bN
bU:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(G) < uint32(gk) {
		goto V
	}
	goto bV
aR:
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(f) < uint32(gn) {
		goto d
	}
	goto aS
aT:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gp = *(*int32)(unsafe.Add(a, uint32(dc)))
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(gp+int32(uint32(X)>>5)&2046))))
	a5 = dc
	Z = aG
	a6 = gq + X&63
	goto q
aU:
	dd = base.B2i32(aG != d)
	goto aV
aW:
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = gr
	goto U
aX:
	gt = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dp = H
	dq = gt - 2
	goto a2
aY:
	dg = 128
	goto aZ
a0:
	dk = 1
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(aH+dj<<(uint(dk)%32)+di<<(uint(dk)%32)))))
	do = gw
	goto a1
aP:
	dr = W
	goto aQ
bW:
	if 2 < uint32(aI&6) {
		i = Z
		goto i
	}
	goto d
aN:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(a7) < uint32(gE) {
		goto bW
	}
	goto aO
aI:
	ba = a9
	bb = i
bX:
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(bb))))
	dx = gQ - gR
	if dx != 0 {
		dA = dx
		goto aK
	}
	dy = 2
	dz = ba + dy
	if uint32(dz) < uint32(a9+dw<<1) {
		ba = dz
		bb = bb + dy
		goto bX
	}
	goto aJ
aL:
	dD = 29
	goto aM
}
func Fn26374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aQ, cM, U, cN, n, cO, e, o, aR, cP, cQ, aS, bx, by, bz, aG int32
	var aH, aI, ar, N, b, O, f, P, c, Q, i, R, k, Z, K, as int32
	var g, aa, d, at, h, au, j, aT, aU, aV, ae, z, av, L, V, aJ int32
	var bA, cR, aw, bB, cS, bC, cT, bD, bE, bF, bG, cU, bH, W, ab, bI int32
	var ax, aK, l, ay, aW, aL, af, A, p, bJ, cV, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, bV, cW, bW, bX, bY, az, aX, cX, bZ, aY int32
	var b0, b1, b2, b3, b4, aZ, a0, b5, cY, b6, b7, b8, b9, aA, a1, a2 int32
	var ca, a3, a4, cb, aM, a5, cZ, c0, cc, cd, ce, cf, cg, ac, S, X int32
	var ch, ci, cj, ck, c1, c2, cl, c3, aB, cm, c4, cn, c5, co, cp, c6 int32
	var c7, c8, cq, cr, cs, ct, aN, a6, Y, c9, da, db, a7, dc, cu, ag int32
	var a8, T, ah, B, cv, cw, cx, aO, cy, cz, cA, dd, cB, cC, cD, cE int32
	var de, cF, a9, ba, bb, bc, bd, cG, be, bf, bg, bh, bi, cH, ad, bj int32
	var aC, bk, bl, bm, bn, bo, cI, df, dg, bp, aP, cJ, bq, br, bs, bt int32
	var bu, aD, aE, aF, ai, aj, ak, al, am, an, ao, ap, aq, D, E, F int32
	var C, G, H, I, J, cK, cL, bv, bw, q, r, s, t, u, v, w int32
	var x, y int32
	aQ = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+68)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+67)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+66)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+65)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(o)+64)))
	if bx != 0 {
		goto w
	}
	bz = -1
	if aS&255 != 0 {
		goto x
	}
	aG = bz
	aH = aR
	aI = 2
g:
	N = aI
	O = cM
	P = cO
	Q = cN
	R = aQ
	Z = aS
	as = aG
	aa = aR
	at = cP
	au = bx
	aT = cQ
	aV = aH
	ar = N
	b = O
	f = P
	c = Q
	i = R
	k = Z
	K = as
	g = aa
	d = at
	h = au
	j = aT
	aU = aV
f:
	switch ar {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	if uint32(n) <= uint32(f) {
		goto j
	}
	ag = 0
	a8 = k
	T = aU
B:
	if uint32(U) <= uint32(c) {
		goto C
	}
	ah = f + ag
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	switch a8 & 255 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
		bc = a8
		bd = T
	}
G:
	cG = ag + 1
	if f+cG != n {
		ag = cG
		a8 = bc
		T = bd
		goto B
	}
	D = ah + 1
	E = b
	F = c
	C = bc
	G = bd
	H = d
	I = 0
	J = j
b:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cK {
		goto H
	}
k:
	if C&255 != 0 {
		bv = C
		goto l
	}
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(cL)
	bv = cL
l:
	*(*uint8)(unsafe.Add(a, uint32(o)+68)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(o)+67)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(o)+66)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(o)+65)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(o)+64)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	return
x:
	aG = bz
	aH = aR
	aI = 3
	goto g
I:
	aG = by
	aH = aQ
	aI = 1
	goto g
J:
	aG = by
	aH = aQ
	aI = 0
	goto g
w:
	by = -1
	if aS&255 == 0 {
		goto J
	}
	goto I
a:
	N = 0
	O = q
	P = r
	Q = s
	R = t
	Z = u
	aa = v
	at = w
	au = x
	aT = y
	ar = N
	b = O
	f = P
	c = Q
	i = R
	k = Z
	g = aa
	d = at
	h = au
	j = aT
	goto f
K:
	bw = 1
	q = b
	r = ah + bw
	s = c
	t = i + ag + bw
	u = k
	v = T
	w = cv
	x = bw
	y = j
	goto a
c:
	N = 1
	O = ai
	P = aj
	Q = ak
	R = al
	Z = am
	as = an
	aa = ao
	at = ap
	au = aq
	ar = N
	b = O
	f = P
	c = Q
	i = R
	k = Z
	K = as
	g = aa
	d = at
	h = au
	goto f
d:
	D = A
	E = b
	F = c
	C = aD
	G = g
	H = aE
	I = h
	J = aF
	goto b
A:
	cH = 0
	if base.B2i32(uint32(c) < uint32(U))&base.B2i32(uint32(f+1) < uint32(n)) == cH {
		goto L
	}
	bj = 0
	bk = b
	bm = i
	ad = bj
	aC = bk
	bl = bm
M:
	bn = ad + c
	bo = ad + f
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if 236 < uint32((cI+13)&255) {
		goto N
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bo+1))))
	dg = df | cI<<8
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(dg)
	if aC != 0 {
		goto O
	}
	bp = 0
P:
	aP = ad + 2
	if uint32(ad+f+3) < uint32(n) {
		goto Q
	}
R:
	cJ = i + aP
	bq = bp
	br = f + aP
	bs = c + aP
	bt = cJ
	bu = cJ - 2
m:
	N = 3
	O = bq
	P = br
	Q = bs
	R = bt
	Z = cH
	as = bu
	aV = g
	ar = N
	b = O
	f = P
	c = Q
	i = R
	k = Z
	K = as
	aU = aV
	goto f
j:
	D = f
	E = b
	F = c
	C = k
	G = aU
	H = d
	I = 0
	J = j
	goto b
h:
	N = 2
	O = be
	P = bf
	Q = bg
	R = bh
	aa = bi
	ar = N
	b = O
	f = P
	c = Q
	i = R
	g = aa
	goto f
z:
	if uint32(n) <= uint32(f) {
		goto S
	}
	l = 0
T:
	if uint32(U) <= uint32(c) {
		goto U
	}
	switch k & 255 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	default:
	}
	cu = l + 1
	if f+cu != n {
		l = cu
		goto T
	}
	D = l + f + 1
	E = b
	F = c
	C = k
	G = g
	H = d
	I = h
	J = j
	goto b
y:
	ae = 0
	if uint32(n) <= uint32(f) {
		goto ac
	}
	if uint32(U) <= uint32(c) {
		goto ad
	}
	z = b
	av = f
	L = c
	V = i
ae:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if uint32(aJ) < 32 {
		goto af
	}
	if 0 <= base.I32_extend8_s(aJ) {
		goto ag
	}
	cR = *(*int32)(unsafe.Add(a, uint32(o+base.I32_extend8_s(d)<<2)))
	aw = cR + aJ&127
	if uint32(aw) <= 65535 {
		goto ah
	}
	cS = int32(uint32(aw)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(cS)
	bC = L + 2
	if uint32(bC) < uint32(U) {
		goto ai
	}
	if z != 0 {
		goto aj
	}
	bF = 0
ak:
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+65)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	cU = aw&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(e)+116)) = uint16(cU)
	D = av + bG
	E = bF
	F = bC
	C = ae
	G = g
	H = d
	I = h
	J = j
	goto b
ac:
	ai = b
	aj = f
	ak = c
	al = i
	am = ae
	an = i
	ao = g
	ap = d
	aq = h
	goto c
ad:
	ai = b
	aj = f
	ak = c
	al = i
	am = ae
	an = i
	ao = g
	ap = d
	aq = h
	goto c
al:
	ai = ab
	aj = aK
	ak = W
	al = ax
	am = ae
	an = ax
	ao = g
	ap = d
	aq = h
	goto c
af:
	ai = z
	aj = av
	ak = L
	al = V
	am = ae
	an = V
	ao = g
	ap = d
	aq = h
	goto c
e:
	bI = 1
	ax = V + bI
	aK = av + bI
	if uint32(n) <= uint32(aK) {
		goto am
	}
	if uint32(W) < uint32(U) {
		z = ab
		av = aK
		L = W
		V = ax
		goto ae
	}
	goto al
n:
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	W = bH
	ab = z + 4
	goto e
ag:
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(aJ)
	bA = L + 2
	if z != 0 {
		bH = bA
		goto n
	}
	W = bA
	ab = 0
	goto e
ah:
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(aw)
	bB = L + 2
	if z != 0 {
		bH = bB
		goto n
	}
	W = bB
	ab = 0
	goto e
ai:
	cT = aw&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(L)+2)) = uint16(cT)
	bD = L + 4
	bE = 0
	if z == bE {
		W = bD
		ab = bE
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	W = bD
	ab = z + 8
	goto e
aj:
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	bF = z + 4
	goto ak
am:
	ai = ab
	aj = aK
	ak = W
	al = ax
	am = ae
	an = ax
	ao = g
	ap = d
	aq = h
	goto c
S:
	D = f
	E = b
	F = c
	C = k
	G = g
	H = d
	I = h
	J = j
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	D = f
	E = b
	F = c
	C = k
	G = g
	H = d
	I = h
	J = j
	goto b
an:
	aD = 6
	aE = cq
	aF = j
	goto d
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if Y == 0 {
		goto ao
	}
	if uint32(Y) <= 103 {
		a7 = Y << 7
		goto p
	}
	if uint32(Y) <= 167 {
		a7 = Y<<7 + 44032
		goto p
	}
	if uint32(Y) < 249 {
		goto ap
	}
	db = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[80])))
	a7 = db
p:
	*(*int32)(unsafe.Add(a, uint32(o+base.I32_extend8_s(aN)<<2))) = a7
	q = b
	r = a6
	s = c
	t = ct
	u = k
	v = g
	w = aN
	x = h
	y = j
	goto a
aq:
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(p)
	cq = p - 24
	if A == n {
		goto an
	}
	cr = 2
	cs = A
	ct = ay + cr
	aN = cq
	a6 = af + cr
	goto o
ar:
	aD = 3
	aE = d
	aF = ce
	goto d
q:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(cg))))
	ci = ch & 255
	cj = base.I32_extend8_s(S)
	if 0 <= ch {
		goto as
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(o+cj<<2)))
	aB = c3 + ci&127
	if uint32(aB) <= 65535 {
		goto at
	}
	c4 = int32(uint32(aB)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(c4)
	cn = c + 2
	if uint32(cn) < uint32(U) {
		goto au
	}
	if b != 0 {
		goto av
	}
	cp = 0
aw:
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+65)) = uint8(c6)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	c7 = aB&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(e)+116)) = uint16(c7)
	D = X
	E = cp
	F = cn
	C = 3
	G = g
	H = d
	I = h
	J = S
	goto b
ax:
	cd = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(cd)
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(p)
	ce = p - cd
	if A == n {
		goto ar
	}
	cf = 2
	cg = A
	ac = ay + cf
	S = ce
	X = af + cf
	goto q
ay:
	D = aA
	E = b
	F = c
	C = a2
	G = a1
	H = d
	I = h
	J = j
	goto b
r:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	c0 = cZ | aM<<8
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(c0)
	cc = c + 2
	if b == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	q = b + 4
	r = a5
	s = cc
	t = a3
	u = a4
	v = aM
	w = d
	x = h
	y = j
	goto a
s:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	a2 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(e)+38)) = uint8(a1)
	if aA == n {
		goto ay
	}
	ca = 1
	a3 = b9 + ca
	a4 = a2
	cb = aA
	aM = a1
	a5 = aA + ca
	goto r
aA:
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(b6)
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(p)
	if A == n {
		aD = b6
		aE = d
		aF = j
		goto d
	}
	b7 = 2
	b8 = A
	b9 = ay + b7
	aA = af + b7
	goto s
aB:
	aD = 4
	aE = d
	aF = j
	goto d
aC:
	D = az
	E = b
	F = c
	C = aY
	G = bZ
	H = b0
	I = h
	J = j
	goto b
t:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	*(*int32)(unsafe.Add(a, uint32(o+base.I32_extend8_s(a0)<<2))) = aZ&255<<15 | cY<<7 + 65536
	q = b
	r = b5
	s = c
	t = b2
	u = b3
	v = aZ
	w = a0
	x = h
	y = j
	goto a
u:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	cX = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(cX)
	*(*uint8)(unsafe.Add(a, uint32(e)+38)) = uint8(aX)
	bZ = aX & 31
	aY = 5
	b0 = int32(uint32(aX) >> (uint(aY) % 32))
	if az == n {
		goto aC
	}
	b1 = 1
	b2 = bY + b1
	b3 = aY
	b4 = az
	aZ = bZ
	a0 = b0
	b5 = az + b1
	goto t
aD:
	cW = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(cW)
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(p)
	if A == n {
		goto aB
	}
	bW = 2
	bX = A
	bY = ay + bW
	az = af + bW
	goto u
W:
	bU = 1
	bV = l + f
	b8 = bV
	b9 = l + i + bU
	aA = bV + bU
	goto s
Z:
	bS = 1
	bT = l + f
	bX = bT
	bY = l + i + bS
	az = bT + bS
	goto u
ab:
	bQ = 1
	bR = l + f
	cs = bR
	ct = l + i + bQ
	aN = d
	a6 = bR + bQ
	goto o
aa:
	bO = 1
	bP = l + f
	b2 = l + i + bO
	b3 = k
	b4 = bP
	aZ = g
	a0 = d
	b5 = bP + bO
	goto t
Y:
	bM = 1
	bN = l + f
	cg = bN
	ac = l + i + bM
	S = j
	X = bN + bM
	goto q
X:
	bK = 1
	bL = l + f
	a3 = l + i + bK
	a4 = k
	cb = bL
	aM = g
	a5 = bL + bK
	goto r
V:
	ay = l + i
	aW = 1
	aL = ay + aW
	af = l + f
	A = af + aW
	p = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aW<<(uint(p)%32)&9729 != 0 {
		goto aE
	}
	if 16 <= uint32(p) {
		goto aF
	}
	if uint32(p) < 9 {
		goto ax
	}
	switch p - 11 {
	case 0:
		goto aD
	default:
	case 3:
		goto aA
	case 4:
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	cV = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(p)
	aD = 0
	aE = d
	aF = j
	goto d
aE:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	bJ = c + 2
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = K
		q = b + 4
		r = A
		s = bJ
		t = aL
		u = k
		v = g
		w = d
		x = h
		y = j
		goto a
	}
	q = 0
	r = A
	s = bJ
	t = aL
	u = k
	v = g
	w = d
	x = h
	y = j
	goto a
aF:
	if 23 < uint32(p) {
		goto aq
	}
	q = b
	r = A
	s = c
	t = aL
	u = k
	v = g
	w = p - 16
	x = h
	y = j
	goto a
aG:
	be = b
	bf = A
	bg = c
	bh = aL
	bi = g
	goto h
az:
	q = 0
	r = a5
	s = cc
	t = a3
	u = a4
	v = aM
	w = d
	x = h
	y = j
	goto a
as:
	ck = 2
	c1 = *(*int32)(unsafe.Add(a, uint32(cj<<(uint(ck)%32))+uint32(_consts[81])))
	c2 = c1 + ci
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(c2)
	cl = c + ck
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = K
		q = b + 4
		r = X
		s = cl
		t = ac
		u = k
		v = g
		w = d
		x = h
		y = S
		goto a
	}
	q = 0
	r = X
	s = cl
	t = ac
	u = k
	v = g
	w = d
	x = h
	y = S
	goto a
at:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aB)
	cm = c + 2
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = K
		q = b + 4
		r = X
		s = cm
		t = ac
		u = k
		v = g
		w = d
		x = h
		y = S
		goto a
	}
	q = 0
	r = X
	s = cm
	t = ac
	u = k
	v = g
	w = d
	x = h
	y = S
	goto a
au:
	c5 = aB&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(c5)
	co = c + 4
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
		*(*int32)(unsafe.Add(a, uint32(b))) = K
		q = b + 8
		r = X
		s = co
		t = ac
		u = k
		v = g
		w = d
		x = h
		y = S
		goto a
	}
	q = 0
	r = X
	s = co
	t = ac
	u = k
	v = g
	w = d
	x = h
	y = S
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	cp = b + 4
	goto aw
v:
	D = a6
	E = b
	F = c
	C = 6
	G = g
	H = aN
	I = h
	J = j
	goto b
ao:
	c9 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(c9)
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+38)) = uint8(da)
	goto v
ap:
	dc = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(dc)
	*(*uint8)(unsafe.Add(a, uint32(e)+38)) = uint8(Y)
	goto v
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto j
i:
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(a9)
	bc = bb
	bd = ba
	goto G
aH:
	de = 240
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(de)
	cF = 1
	a9 = cF
	ba = T
	bb = cF
	goto i
F:
	dd = T<<8 | B
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dd)
	cB = c + 2
	cC = 1
	cD = i + ag + cC
	cE = ah + cC
	if b == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	be = b + 4
	bf = cE
	bg = cB
	bh = cD
	bi = T
	goto h
E:
	*(*uint8)(unsafe.Add(a, uint32(e)+38)) = uint8(B)
	cA = 2
	a9 = cA
	ba = B
	bb = cA
	goto i
D:
	cv = B + 32
	if 19 <= uint32(cv&255) {
		goto aJ
	}
	if uint32(B) < 232 {
		goto K
	}
	if uint32(B) <= 239 {
		goto aK
	}
	if B == 240 {
		goto aH
	}
	if B != 241 {
		goto aL
	}
	cw = d
	cx = 4
aM:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(aO)
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(B)
	ai = b
	aj = ah + aO
	ak = c
	al = i + ag + aO
	am = cx
	an = K
	ao = T
	ap = cw
	aq = aO
	goto c
aJ:
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(B)
	a9 = 1
	ba = B
	bb = 2
	goto i
aL:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(cy)
	*(*uint8)(unsafe.Add(a, uint32(e)+37)) = uint8(B)
	cz = 0
	D = ah + cy
	E = b
	F = c
	C = cz
	G = T
	H = d
	I = cz
	J = j
	goto b
aK:
	cw = B + 24
	cx = 6
	goto aM
aI:
	be = 0
	bf = cE
	bg = cB
	bh = cD
	bi = T
	goto h
L:
	bq = b
	br = f
	bs = c
	bt = i
	bu = i
	goto m
N:
	bq = aC
	br = bo
	bs = bn
	bt = ad + i
	bu = bl
	goto m
O:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bl
	bp = aC + 4
	goto P
Q:
	if uint32(bn+2) < uint32(U) {
		bj = aP
		bk = bp
		bm = ad + i
		ad = bj
		aC = bk
		bl = bm
		goto M
	}
	goto R
H:
	if cK != 15 {
		bv = 0
		goto l
	}
	goto k
	goto k
}
func Fn27674(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	a := m.M
	var d, r, ap, s, cU, N, a8, O, aq, B, cV, a9, cW, P, ar, t int64
	var cX, ba, cY, bb, as, Q, bc, bd, at, be, bf, cZ, bg, bh, au, R int64
	var c0, bi, bj, c1, bk, c2, bl, bm, av, S, c3, bn, bo, c4, c5, bp int64
	var bq, aw, T, c6, br, bs, c7, c8, c9, da, bt, db, bu, bv, u, bw int64
	var dc, dd, ax, bx, ay, w, de, by, az, U, bz, bA, aA, V, df, bB int64
	var aB, bC, aC, dg, bD, v, dh, bE, bF, aD, W, di, bG, bH, dj, dk int64
	var bI, bJ, aE, X, dl, bK, bL, dm, dn, bM, do, dp, dq, C, D, Y int64
	var bN, aF, Z, E, dr, bO, ds, aG, aa, F, dt, bP, du, dv, dw, G int64
	var H, ab, bQ, aH, ac, I, dx, bR, dy, aI, ad, J, bS, ae, dz, bT int64
	var aJ, bU, bV, bW, bX, bY, aK, aL, af, K, bZ, ag, b0, L, b1, ah int64
	var dA, b2, b3, ai, dB, dC, dD, aM, aN, aO, b4, b5, b6, b7, aP, dE int64
	var aj, x, aQ, b8, dF, b9, aR, y, ca, cb, cc, aS, dG, ak, cd, ce int64
	var aT, dH, b int64
	var dI, e, f, aU, l, aV, p, dJ, cf, aW, dK, al, cg, ch, o, dL int32
	var dM, dN, am, g, ci, dO, aX, dP, dQ, dR, dS, dT, dU, dV, h, cj int32
	var dW, aY, dX, dY, dZ, d0, i, ck, d1, aZ, d2, d3, d4, d5, cl, q int32
	var cm, cn, d6, co, d7, cp, d8, cq, cr, cs, ct, cu, d9, cv, n, cw int32
	var a0, j, cx, ea, a1, eb, ec, ed, ee, k, cy, ef, a2, eg, eh, ei int32
	var ej, z, ek, cz, A, el, cA, em, cB, en, cC, a3, cD, eo, ep, c int32
	var cE, a4, an, cF, eq, cG, cH, a5, cI, cJ, er, cK, cL, a6, es, et int32
	var cM, cN, cO, a7, eu, cP, cQ, cR, cS, ev, cT, ew, ao int32
	d = 0
	dI = m.G0
	e = dI - 80
	m.G0 = e
	switch l3 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		b = d
		goto a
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
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 13:
		goto A
	case 14:
		goto B
	case 15:
		goto C
	default:
	case 17:
		goto D
	case 19:
		goto E
	}
	if l0 != 0 {
		goto F
	}
b:
	b = -1
a:
	m.G0 = e + 80
	return b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto b
c:
	if l0 != 0 {
		goto G
	}
H:
	goto g
y:
	if l2 < 0 {
		goto I
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bX = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if uint64(-65536-bX) < uint64(l2) {
		goto J
	}
	bY = l2 + bX
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(cE+base.I32_wrap_i64(aK)<<3)))
	if uint64(bY) <= uint64(aL) {
		a7 = cE
		goto l
	}
	a4 = c + 4
	af = int64(uint64(bY-aL+65535)>>16) + aK
	K = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(K) < uint64(af) {
		goto K
	}
	aM = aK
L:
	if uint64(af) <= uint64(aM) {
		goto M
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = aM
	aO = aL + 65536
N:
	cM = et + base.I32_wrap_i64(aN)<<4
	cN = Fn28044(m, 65536)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN
	if cN == 0 {
		goto O
	}
	b4 = 65536
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = b4
	b5 = aN + 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b5
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(cO+base.I32_wrap_i64(b5)<<3))) = aO
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(b6) < uint64(af) {
		aN = b6
		aO = aO + b4
		goto N
	}
	a7 = cO
l:
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	aP = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if l2 == 0 {
		goto P
	}
	dE = *(*int64)(unsafe.Add(a, uint32(a7+base.I32_wrap_i64(aP)<<3)))
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	cP = eu
	aj = 0
	x = b7 - dE
	aQ = aP
Q:
	b8 = l2 - aj
	cQ = base.I32_wrap_i64(aQ) << 4
	cR = cP + cQ
	dF = *(*int64)(unsafe.Add(a, uint32(cR)+8))
	b9 = dF - x
	if uint64(b8) < uint64(b9) {
		goto R
	}
	aR = b9
S:
	if 4294967295 <= uint64(aR) {
		goto T
	}
	y = aR
U:
	cS = base.I32_wrap_i64(y)
	if cS != 0 {
		goto V
	}
W:
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int64)(unsafe.Add(a, uint32(cT+cQ)+8))
	ew = base.B2i32(y == ca-x)
	if y == ca-x {
		goto X
	}
	cb = x + y
Y:
	cc = aQ + base.I64_extend_i32_u(ew)
	aS = aj + y
	if uint64(aS) < uint64(l2) {
		cP = cT
		aj = aS
		x = cb
		aQ = cc
		goto Q
	}
	dG = *(*int64)(unsafe.Add(a, uint32(c)+56))
	ak = aS
	cd = dG
	ce = cc
Z:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ce
	aT = ak + cd
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aT
	dH = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if uint64(aT) <= uint64(dH) {
		b = ak
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aT
	b = ak
	goto a
A:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bW = *(*int64)(unsafe.Add(a, uint32(ep)+56))
	if 0 <= bW {
		b = bW
		goto a
	}
	if l0 != 0 {
		goto aa
	}
ab:
	goto b
u:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bV = *(*int64)(unsafe.Add(a, uint32(eo)+56))
	if 0 <= bV {
		b = bV
		goto a
	}
	if l0 != 0 {
		goto ac
	}
ad:
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(e - -64))) = -4294967276
	*(*int64)(unsafe.Add(a, uint32(e+56))) = 47244640269
	*(*int64)(unsafe.Add(a, uint32(e+48))) = 51539607562
	*(*int64)(unsafe.Add(a, uint32(e+40))) = 64424509449
	*(*int64)(unsafe.Add(a, uint32(e+32))) = 73014444040
	*(*int64)(unsafe.Add(a, uint32(e+24))) = 30064771078
	cB = 16
	*(*int64)(unsafe.Add(a, uint32(e+cB))) = 21474836484
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 12884901890
	*(*int64)(unsafe.Add(a, uint32(e))) = 4294967296
	en = m.G0
	cC = en - cB
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = e
	a3 = e
	aJ = int64(1) << (uint(base.I64_extend_i32_u(int32(19))) % 64)
ae:
	cD = a3 + 4
	*(*int32)(unsafe.Add(a, uint32(cC)+12)) = cD
	bU = int64(*(*int32)(unsafe.Add(a, uint32(a3))))
	if 0 <= bU {
		a3 = cD
		aJ = aJ | int64(1)<<(uint(bU)%64)
		goto ae
	}
	b = aJ
	goto a
q:
	if uint64(l2) <= 63 {
		goto af
	}
	bS = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = ae
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = bS
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = 220
	dz = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = dz
	em = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bT = *(*int64)(unsafe.Add(a, uint32(em)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = bT
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = bT
	b = 64
	goto a
z:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dt = *(*int64)(unsafe.Add(a, uint32(A)+56))
	bP = *(*int64)(unsafe.Add(a, uint32(A)+48))
	if uint64(l2) < 16 {
		goto h
	}
	if l1 == 0 {
		goto ag
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch el {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
h:
	Fn27619(m, l0, 18, 0)
	a = m.M
ag:
	H = -1
ak:
	if H < 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(A)+56)) = H
	ab = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if ab == 0 {
		J = d
		goto d
	}
	bQ = ab - 1
	if bQ == 0 {
		J = d
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aH = bQ
	ac = d
al:
	I = int64(uint64(aH-ac)>>1) + ac
	dx = *(*int64)(unsafe.Add(a, uint32(cA+base.I32_wrap_i64(I)<<3)))
	if uint64(H) < uint64(dx) {
		goto am
	}
	if I == ab {
		goto an
	}
	bR = I + 1
	dy = *(*int64)(unsafe.Add(a, uint32(cA+base.I32_wrap_i64(bR)<<3)))
	if uint64(H) < uint64(dy) {
		J = I
		goto d
	}
	aI = aH
	ad = bR
ao:
	if uint64(ad) < uint64(aI) {
		aH = aI
		ac = ad
		goto al
	}
	J = ad
d:
	*(*int64)(unsafe.Add(a, uint32(A)+64)) = J
	b = 0
	goto a
t:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dn = *(*int64)(unsafe.Add(a, uint32(z)+56))
	bM = *(*int64)(unsafe.Add(a, uint32(z)+48))
	if uint64(l2) < 16 {
		goto i
	}
	if l1 == 0 {
		goto ap
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ek {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	default:
	}
i:
	Fn27619(m, l0, 18, 0)
	a = m.M
ap:
	D = -1
at:
	if D < 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(z)+56)) = D
	Y = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if Y == 0 {
		F = d
		goto e
	}
	bN = Y - 1
	if bN == 0 {
		F = d
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aF = bN
	Z = d
au:
	E = int64(uint64(aF-Z)>>1) + Z
	dr = *(*int64)(unsafe.Add(a, uint32(cz+base.I32_wrap_i64(E)<<3)))
	if uint64(D) < uint64(dr) {
		goto av
	}
	if E == Y {
		goto aw
	}
	bO = E + 1
	ds = *(*int64)(unsafe.Add(a, uint32(cz+base.I32_wrap_i64(bO)<<3)))
	if uint64(D) < uint64(ds) {
		F = E
		goto e
	}
	aG = aF
	aa = bO
ax:
	if uint64(aa) < uint64(aG) {
		aF = aG
		Z = aa
		goto au
	}
	F = aa
e:
	*(*int64)(unsafe.Add(a, uint32(z)+64)) = F
	b = 0
	goto a
x:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k != 0 {
		goto ay
	}
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	b = d
	goto a
C:
	bD = -1
	n = Fn28044(m, 72)
	a = m.M
	if n == 0 {
		b = bD
		goto a
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = cw
	v = 0
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(n))) = v
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = v
	a0 = Fn28044(m, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a0
	if a0 == cw {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(a0))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	b = 0
	goto a
p:
	if l2 < 0 {
		goto aD
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	db = *(*int64)(unsafe.Add(a, uint32(q)+48))
	bu = *(*int64)(unsafe.Add(a, uint32(q)+56))
	bv = db - bu
	if uint64(l2) < uint64(bv) {
		goto aE
	}
	u = bv
aF:
	if u == 0 {
		b = d
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(q)+64))
	cm = base.I32_wrap_i64(bw)
	cn = cm << 4
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	co = cn + d6
	dc = *(*int64)(unsafe.Add(a, uint32(co)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dd = *(*int64)(unsafe.Add(a, uint32(d7+cm<<3)))
	ax = bu - dd
	bx = dc - ax
	if uint64(u) < uint64(bx) {
		goto aG
	}
	ay = bx
aH:
	if 4294967295 <= uint64(ay) {
		goto aI
	}
	w = ay
aJ:
	cp = base.I32_wrap_i64(w)
	if cp != 0 {
		goto aK
	}
aL:
	cq = *(*int32)(unsafe.Add(a, uint32(q)))
	de = *(*int64)(unsafe.Add(a, uint32(cq+cn)+8))
	by = bw + base.I64_extend_i32_u(base.B2i32(w == de-ax))
	if uint64(w) < uint64(u) {
		goto aM
	}
	bC = by
	aC = w
aN:
	*(*int64)(unsafe.Add(a, uint32(q)+64)) = bC
	dg = *(*int64)(unsafe.Add(a, uint32(q)+56))
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = dg + aC
	b = aC
	goto a
o:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(cl)+64)) = bt
	*(*int64)(unsafe.Add(a, uint32(cl)+56)) = bt
	b = d
	goto a
E:
	if uint64(l2) <= 23 {
		goto aO
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l1))) = da
	b = 24
	goto a
s:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h != 0 {
		goto aP
	}
aQ:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if i != 0 {
		goto aR
	}
aS:
	Fn28045(m, l0)
	a = m.M
	b = d
	goto a
r:
	if 8 <= uint64(l2) {
		goto aT
	}
	bk = -1
aU:
	b = bk
	goto a
w:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto aV
	}
aW:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dT
	b = d
	goto a
D:
	if l2 == 0 {
		goto aX
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cU = *(*int64)(unsafe.Add(a, uint32(p)+48))
	if uint64(cU) < uint64(l2) {
		goto aY
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if dJ != 0 {
		goto aZ
	}
	N = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if N == 0 {
		t = d
		goto f
	}
	a8 = N - 1
	if a8 == 0 {
		t = d
		goto f
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = d
	aq = a8
a0:
	B = int64(uint64(aq-O)>>1) + O
	cV = *(*int64)(unsafe.Add(a, uint32(cf+base.I32_wrap_i64(B)<<3)))
	if uint64(l2) < uint64(cV) {
		goto a1
	}
	if B == N {
		goto a2
	}
	a9 = B + 1
	cW = *(*int64)(unsafe.Add(a, uint32(cf+base.I32_wrap_i64(a9)<<3)))
	if uint64(l2) < uint64(cW) {
		t = B
		goto f
	}
	P = a9
	ar = aq
a3:
	if uint64(P) < uint64(ar) {
		O = P
		aq = ar
		goto a0
	}
	t = P
f:
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	dK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = base.I32_wrap_i64(t)
	cX = *(*int64)(unsafe.Add(a, uint32(dK+al<<3)))
	ba = l2 - cX
	if ba != 0 {
		goto a4
	}
	cg = al - 1
	bb = *(*int64)(unsafe.Add(a, uint32(aW+cg<<4)+8))
	as = bb
	Q = t
	bc = bb
	ch = cg
a5:
	if uint64(l2) < uint64(bc-as) {
		goto a6
	}
	o = Fn27673(m, aW, Q, l0)
	a = m.M
	if o == 0 {
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(dL+ch<<4)+8)) = as
	dM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(dM+dN<<3))) = l2
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(o)+48)) = l2
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = Q
	bd = *(*int64)(unsafe.Add(a, uint32(p)+24))
	at = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if uint64(bd) < uint64(at) {
		goto a7
	}
	be = at
a8:
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = be
	am = o
	bf = at
a9:
	*(*int64)(unsafe.Add(a, uint32(am)+64)) = bf
	*(*int64)(unsafe.Add(a, uint32(am)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = am
	b = 0
	goto a
v:
	f = Fn28044(m, 72)
	a = m.M
	if f != 0 {
		goto ba
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	goto b
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(aU))) = ap
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = ap
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = ap
	b = d
	goto a
ba:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	r = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(f))) = r
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = r
	aU = Fn28044(m, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aU
	if aU != 0 {
		goto bc
	}
	Fn28045(m, f)
	a = m.M
	if l0 != 0 {
		goto bd
	}
be:
	goto bb
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto be
bf:
	*(*int64)(unsafe.Add(a, uint32(aV))) = 0
	am = l
	bf = d
	goto a9
aX:
	l = Fn28044(m, 72)
	a = m.M
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l))) = s
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = s
	aV = Fn28044(m, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aV
	if aV != 0 {
		goto bf
	}
	Fn28045(m, l)
	a = m.M
	ao = 14
	goto c
aY:
	ao = 18
	goto c
aZ:
	ao = 29
	goto c
a1:
	P = O
	ar = B - 1
	goto a3
a2:
	t = N
	goto f
a4:
	cY = *(*int64)(unsafe.Add(a, uint32(aW+al<<4)+8))
	as = ba
	Q = t + 1
	bc = cY
	ch = al
	goto a5
a6:
	ao = 28
	goto c
a7:
	be = bd
	goto a8
aV:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if ci == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ci)+40)) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(dO)+32)) = 0
	bg = *(*int64)(unsafe.Add(a, uint32(g)+24))
	bh = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if uint64(bh) < uint64(bg) {
		goto bh
	}
	au = bh
bi:
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = au
	R = au
bj:
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if uint64(R) < uint64(c0) {
		goto bk
	}
bl:
	dR = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn28045(m, dR)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn28045(m, dS)
	a = m.M
	Fn28045(m, g)
	a = m.M
	goto aW
bg:
	cZ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	R = cZ
	goto bj
bh:
	au = bg
	goto bi
bk:
	bi = R
	aX = base.I32_wrap_i64(R) << 4
bm:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+aX)))
	Fn28045(m, dQ)
	a = m.M
	bj = bi + 1
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if uint64(bj) < uint64(c1) {
		bi = bj
		aX = aX + 16
		goto bm
	}
	goto bl
aT:
	dU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dV
	bk = 8
	goto aU
aP:
	cj = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if cj == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cj)+40)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(dW)+32)) = 0
	bl = *(*int64)(unsafe.Add(a, uint32(h)+24))
	bm = *(*int64)(unsafe.Add(a, uint32(h)+32))
	if uint64(bm) < uint64(bl) {
		goto bo
	}
	av = bm
bp:
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = av
	S = av
bq:
	c3 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if uint64(S) < uint64(c3) {
		goto br
	}
bs:
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn28045(m, dZ)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn28045(m, d0)
	a = m.M
	Fn28045(m, h)
	a = m.M
	goto aQ
bn:
	c2 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	S = c2
	goto bq
bo:
	av = bl
	goto bp
br:
	bn = S
	aY = base.I32_wrap_i64(S) << 4
bt:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+aY)))
	Fn28045(m, dY)
	a = m.M
	bo = bn + 1
	c4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if uint64(bo) < uint64(c4) {
		bn = bo
		aY = aY + 16
		goto bt
	}
	goto bs
aR:
	ck = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if ck == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+40)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(d1)+32)) = 0
	bp = *(*int64)(unsafe.Add(a, uint32(i)+24))
	bq = *(*int64)(unsafe.Add(a, uint32(i)+32))
	if uint64(bq) < uint64(bp) {
		goto bv
	}
	aw = bq
bw:
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = aw
	T = aw
bx:
	c6 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if uint64(T) < uint64(c6) {
		goto by
	}
bz:
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn28045(m, d4)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn28045(m, d5)
	a = m.M
	Fn28045(m, i)
	a = m.M
	goto aS
bu:
	c5 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	T = c5
	goto bx
bv:
	aw = bp
	goto bw
by:
	br = T
	aZ = base.I32_wrap_i64(T) << 4
bA:
	d2 = *(*int32)(unsafe.Add(a, uint32(i)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+aZ)))
	Fn28045(m, d3)
	a = m.M
	bs = br + 1
	c7 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if uint64(bs) < uint64(c7) {
		br = bs
		aZ = aZ + 16
		goto bA
	}
	goto bz
aO:
	if l0 != 0 {
		goto bB
	}
bC:
	goto b
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto bC
aD:
	if l0 != 0 {
		goto bD
	}
bE:
	goto b
bD:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto bE
aE:
	u = l2
	goto aF
aG:
	ay = u
	goto aH
aI:
	w = 4294967295
	goto aJ
aK:
	d8 = *(*int32)(unsafe.Add(a, uint32(co)))
	base.MemoryCopy(m, l1, d8+base.I32_wrap_i64(ax), cp)
	goto aL
aM:
	cr = cq
	az = by
	U = w
bF:
	bz = u - U
	cs = base.I32_wrap_i64(az) << 4
	ct = cr + cs
	bA = *(*int64)(unsafe.Add(a, uint32(ct)+8))
	if uint64(bz) < uint64(bA) {
		goto bG
	}
	aA = bA
bH:
	if 4294967295 <= uint64(aA) {
		goto bI
	}
	V = aA
bJ:
	cu = base.I32_wrap_i64(V)
	if cu != 0 {
		goto bK
	}
bL:
	cv = *(*int32)(unsafe.Add(a, uint32(q)))
	df = *(*int64)(unsafe.Add(a, uint32(cv+cs)+8))
	bB = az + base.I64_extend_i32_u(base.B2i32(V == df))
	aB = U + V
	if uint64(aB) < uint64(u) {
		cr = cv
		az = bB
		U = aB
		goto bF
	}
	bC = bB
	aC = aB
	goto aN
bG:
	aA = bz
	goto bH
bI:
	V = 4294967295
	goto bJ
bK:
	d9 = *(*int32)(unsafe.Add(a, uint32(ct)))
	base.MemoryCopy(m, l1+base.I32_wrap_i64(U), d9, cu)
	goto bL
aA:
	Fn28045(m, n)
	a = m.M
	if l0 != 0 {
		goto bM
	}
bN:
	b = bD
	goto a
bM:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto bN
aB:
	cx = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if cx == 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+40)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(ea)+32)) = 0
	bE = *(*int64)(unsafe.Add(a, uint32(j)+24))
	bF = *(*int64)(unsafe.Add(a, uint32(j)+32))
	if uint64(bF) < uint64(bE) {
		goto bP
	}
	aD = bF
bQ:
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = aD
	W = aD
bR:
	di = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if uint64(W) < uint64(di) {
		goto bS
	}
bT:
	ed = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn28045(m, ed)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn28045(m, ee)
	a = m.M
	Fn28045(m, j)
	a = m.M
	goto aC
bO:
	dh = *(*int64)(unsafe.Add(a, uint32(j)+24))
	W = dh
	goto bR
bP:
	aD = bE
	goto bQ
bS:
	bG = W
	a1 = base.I32_wrap_i64(W) << 4
bU:
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+a1)))
	Fn28045(m, ec)
	a = m.M
	bH = bG + 1
	dj = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if uint64(bH) < uint64(dj) {
		bG = bH
		a1 = a1 + 16
		goto bU
	}
	goto bT
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if cy == 0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(cy)+40)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int64)(unsafe.Add(a, uint32(ef)+32)) = 0
	bI = *(*int64)(unsafe.Add(a, uint32(k)+24))
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+32))
	if uint64(bJ) < uint64(bI) {
		goto bW
	}
	aE = bJ
bX:
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = aE
	X = aE
bY:
	dl = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if uint64(X) < uint64(dl) {
		goto bZ
	}
b0:
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn28045(m, ei)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn28045(m, ej)
	a = m.M
	Fn28045(m, k)
	a = m.M
	goto az
bV:
	dk = *(*int64)(unsafe.Add(a, uint32(k)+24))
	X = dk
	goto bY
bW:
	aE = bI
	goto bX
bZ:
	bK = X
	a2 = base.I32_wrap_i64(X) << 4
b1:
	eg = *(*int32)(unsafe.Add(a, uint32(k)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+a2)))
	Fn28045(m, eh)
	a = m.M
	bL = bK + 1
	dm = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if uint64(bL) < uint64(dm) {
		bK = bL
		a2 = a2 + 16
		goto b1
	}
	goto b0
j:
	if C < 0 {
		goto i
	}
	if uint64(C) <= uint64(bM) {
		D = C
		goto at
	}
	goto i
aq:
	dq = *(*int64)(unsafe.Add(a, uint32(l1)))
	C = dq
	goto j
as:
	dp = *(*int64)(unsafe.Add(a, uint32(l1)))
	C = dp + bM
	goto j
ar:
	do = *(*int64)(unsafe.Add(a, uint32(l1)))
	C = do + dn
	goto j
av:
	aG = E - 1
	aa = Z
	goto ax
aw:
	F = Y
	goto e
k:
	if G < 0 {
		goto h
	}
	if uint64(G) <= uint64(bP) {
		H = G
		goto ak
	}
	goto h
ah:
	dw = *(*int64)(unsafe.Add(a, uint32(l1)))
	G = dw
	goto k
aj:
	dv = *(*int64)(unsafe.Add(a, uint32(l1)))
	G = dv + bP
	goto k
ai:
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	G = du + dt
	goto k
am:
	aI = I - 1
	ad = ac
	goto ao
an:
	J = ab
	goto d
af:
	if l0 != 0 {
		goto b2
	}
b3:
	goto b
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto b3
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 61
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto ad
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 61
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto ab
I:
	if l0 != 0 {
		goto b4
	}
b5:
	b = -1
	goto a
b4:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto b5
J:
	if l0 != 0 {
		goto b6
	}
b7:
	goto b
b6:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto b7
K:
	an = c + 16
	if K == 0 {
		goto b8
	}
	bZ = K
b9:
	ag = bZ
ca:
	if uint64(ag) < uint64(af) {
		ag = ag << 1
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = K + 1
	b0 = 16
	L = ag - K
	if L != 0 {
		goto cb
	}
cc:
	a5 = 1
m:
	if a5 != 0 {
		goto cd
	}
ce:
	if l0 != 0 {
		goto cf
	}
cg:
	goto b
b8:
	bZ = 16
	goto b9
ch:
	dD = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aM = dD
	goto L
cb:
	b1 = *(*int64)(unsafe.Add(a, uint32(an)))
	ah = b1 + L
	if uint64(b1) <= uint64(ah) {
		goto ci
	}
cj:
	cF = 0
	Fn27619(m, l0, 14, cF)
	a = m.M
	a5 = cF
	goto m
ck:
	eq = *(*int32)(unsafe.Add(a, uint32(c)))
	cG = Fn28047(m, eq, base.I32_wrap_i64(b0*ah))
	a = m.M
	if cG == 0 {
		goto cl
	}
	*(*int64)(unsafe.Add(a, uint32(an))) = ah
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	goto cc
ci:
	dA = base.I64_div_u_s(int64(4294967295), b0)
	if uint64(ah) <= uint64(dA) {
		goto ck
	}
	goto cj
cl:
	cH = 0
	Fn27619(m, l0, 14, cH)
	a = m.M
	a5 = cH
	goto m
cd:
	cI = e + 72
	b2 = 8
	if L != 0 {
		goto cm
	}
cn:
	a6 = 1
n:
	if a6 != 0 {
		goto ch
	}
	dC = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(an))) = dC - L
	goto ce
cm:
	b3 = *(*int64)(unsafe.Add(a, uint32(cI)))
	ai = b3 + L
	if uint64(b3) <= uint64(ai) {
		goto co
	}
cp:
	cJ = 0
	Fn27619(m, l0, 14, cJ)
	a = m.M
	a6 = cJ
	goto n
cq:
	er = *(*int32)(unsafe.Add(a, uint32(a4)))
	cK = Fn28047(m, er, base.I32_wrap_i64(b2*ai))
	a = m.M
	if cK == 0 {
		goto cr
	}
	*(*int64)(unsafe.Add(a, uint32(cI))) = ai
	*(*int32)(unsafe.Add(a, uint32(a4))) = cK
	goto cn
co:
	dB = base.I64_div_u_s(int64(4294967295), b2)
	if uint64(ai) <= uint64(dB) {
		goto cq
	}
	goto cp
cr:
	cL = 0
	Fn27619(m, l0, 14, cL)
	a = m.M
	a6 = cL
	goto n
cf:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto cg
M:
	es = *(*int32)(unsafe.Add(a, uint32(a4)))
	a7 = es
	goto l
O:
	if l0 != 0 {
		goto cs
	}
ct:
	goto b
cs:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 14
	goto ct
P:
	ak = 0
	cd = b7
	ce = aP
	goto Z
R:
	aR = b8
	goto S
T:
	y = 4294967295
	goto U
V:
	ev = *(*int32)(unsafe.Add(a, uint32(cR)))
	base.MemoryCopy(m, ev+base.I32_wrap_i64(x), l1+base.I32_wrap_i64(aj), cS)
	goto W
X:
	cb = 0
	goto Y
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 28
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	goto H
}
