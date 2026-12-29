//go:build !arm64 && !amd64

package p77

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p76"
	"unsafe"
)

func Fn2184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, w, x, c, y, d, z, A, B, N, C, O, P, Q, e int32
	var D, R, S, j, T, U, E, F, n, G, k, H, o, V, l, p int32
	var W, X, q, I, J, Y, f, r, g, s, h, t, Z, u, v, aa int32
	var ab, ac, K, ad, i, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB int64
	L = m.G0
	b = L - 16
	m.G0 = b
	aB = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	w = 118
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = int32(uint32(x)>>3) & 127
	if uint32(c) < uint32(w) {
		goto b
	}
	y = 246
c:
	d = y - c
	z = 3
	A = d << (uint(z) % 32)
	B = A + x
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = B
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = N + int32(uint32(d)>>29) + base.B2i32(uint32(B) < uint32(A))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	O = int32(uint32(C) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	Q = P<<(uint(z)%32)&56 | C<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(Q)
	e = 128 - c
	if uint32(e) <= uint32(d) {
		goto d
	}
	n = 0
	G = c
e:
	k = l1 + 40
	H = d - n
	if H != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = o + 80
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = V + base.B2i32(4294967215 < uint32(o))
	l = int32(uint32(o)>>3) & 127
	if 118 <= uint32(l) {
		goto h
	}
	q = 0
	I = l
i:
	J = 10 - q
	if J != 0 {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r = 63
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	s = 520192
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	t = 4032
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y + (f&r | (g&s | h&t))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = 33030144
	v = -33554432
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = Z + int32(uint32(f&s|(h&u|g&v))>>12)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aa + int32(uint32(f&t|(h&s|g&u))>>6)
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab + base.I32_rotl(f&v|(h&r|g&t), int32(7))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = ac + base.I32_rotl(f&u|(h&v|g&r), int32(13))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 8
	ae = int32(uint32(ad) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ae)
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = int32(uint32(ai) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = int32(uint32(an) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ao)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	at = int32(uint32(as) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(at)
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = int32(uint32(ax) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ay)
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aA)
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = b + 16
	return
b:
	y = w
	goto c
d:
	D = l1 + 40
	if e != 0 {
		goto l
	}
m:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[R].(func(*base.Module, int32, int32))(m, l1, D)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if uint32(c^255) < uint32(d) {
		goto n
	}
	F = e
o:
	n = F
	G = 0
	goto e
l:
	base.MemoryCopy(m, D+c, int32(20766160), e)
	goto m
a:
	return
n:
	j = e
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[T].(func(*base.Module, int32, int32))(m, l1, j+20766160)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	E = j + 128
	if uint32(j+255) < uint32(d) {
		j = E
		goto p
	}
	F = E
	goto o
f:
	base.MemoryCopy(m, G+k, n+20766160, H)
	goto g
h:
	p = 128 - l
	if p != 0 {
		goto q
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[W].(func(*base.Module, int32, int32))(m, l1, k)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = p
	I = 0
	goto i
q:
	base.MemoryCopy(m, l+k, b+6, p)
	goto r
j:
	base.MemoryCopy(m, I+k, b+6+q, J)
	goto k
}
func Fn3081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, g, X, bN, k, e, c, b, q, Y, Z, aB, aC, aD, aE, bO int32
	var bP, bQ, aF, aG, aH, bR, bS, r, s, aI, aa, aJ, ab, aK, t, bT int32
	var aL, aM, bU, aN, aO, aP, bV, ac, bW, aQ, ad, u, v, aR, ae, aS int32
	var af, aT, w, bX, aU, aV, bY, aW, aX, aY, aZ, bZ, a0, x, y, z int32
	var a1, ag, a2, A, b0, a3, a4, b1, a5, B, a6, ah, a7, C, b2, a8 int32
	var ai, b3, b4, b5, a9, ba, i, h, aj, bb, bc, D, bd, ak, be, bf int32
	var j, bg, E, bh, bi, bj, bk, al, am, an, d, o, F, l, bl, ao int32
	var bm, G, b6, bn, bo, b7, bp, H, bq, ap, br, I, b8, bs, aq, b9 int32
	var ca, cb, bt, J, ar, K, bu, as, bv, L, cc, bw, bx, cd, by, N int32
	var bz, at, bA, O, ce, bB, au, cf, cg, ch, av, P, Q, bC, p, R int32
	var S, T, n, bD, aw, ax, bE, U, ci, bF, bG, cj, V, ck, cl, bH int32
	var ay, bI, az, bJ, W, cm, bK, bL, cn, aA, co, f int32
	bM = m.G0
	g = bM - 16
	m.G0 = g
	X = l2 + 1
	if uint32(X) < uint32(l3) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 47
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	f = X
b:
	m.G0 = g + 16
	return f
n:
	k = l2 + 2
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	if uint32(l3) <= uint32(k) {
		goto o
	}
	e = k
	c = k
p:
	b = 0
q:
	q = b + e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if Y != 42 {
		goto r
	}
	Z = b + e
	aB = Z + 1
	if uint32(l3) <= uint32(aB) {
		goto s
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bQ != 47 {
		goto t
	}
	aH = e - c + b
	if aH <= 0 {
		goto h
	}
	bR = Fn3082(m, l0, c, aH)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto c
	}
	if bR == 0 {
		goto h
	}
	f = 0
	goto b
l:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bN == 42 {
		goto n
	}
	goto m
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 9
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bI) <= uint32(ay) {
		goto w
	}
	bL = ay
x:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(cn)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aA
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = co - aA
	f = bH
	goto b
e:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3119(m, ck, V, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto c
	}
	bH = V
	goto i
f:
	n = S - T
	if 0 < n {
		goto y
	}
z:
	V = S
	goto e
o:
	S = k
	T = k
	goto f
A:
	S = p
	T = R
	goto f
g:
	if uint32(p) < uint32(l3) {
		e = p
		c = R
		goto p
	}
	goto A
d:
	bC = P + 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bC
	p = bC
	R = Q
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	f = 0
	goto b
J:
	S = aG
	T = c
	goto f
K:
	a9 = b + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a9
	if 0 <= base.I32_extend8_s(Y) {
		P = a9
		Q = c
		goto d
	}
	ba = g + 12
	i = *(*int32)(unsafe.Add(a, uint32(ba)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(h) <= 223 {
		goto L
	}
	if uint32(h) <= 239 {
		goto M
	}
	j = 2097151
	if 244 < uint32(h) {
		d = j
		goto a
	}
	bg = i + 3
	if uint32(l3) <= uint32(bg) {
		d = j
		goto a
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	switch h - 240 {
	case 0:
		goto N
	default:
	case 4:
		goto O
	}
	if -65 < E {
		d = j
		goto a
	}
j:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	if -65 < bh {
		d = j
		goto a
	}
	bi = int32(*(*int8)(unsafe.Add(a, uint32(bg))))
	if -65 < bi {
		d = j
		goto a
	}
	bj = 6
	bk = 63
	al = bi
	am = 4
	an = (h<<(uint(bj)%32)&448|E&bk)<<12 | bh&bk<<(uint(bj)%32)
k:
	*(*int32)(unsafe.Add(a, uint32(ba))) = am + i
	d = an | al&63
a:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == 2097151 {
		goto P
	}
	if d&2095104 != 55296 {
		p = o
		R = c
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ar = o - c
	if 4 <= ar {
		goto Q
	}
	N = J
R:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bz-N) <= 3 {
		goto S
	}
	au = N
T:
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(au)+2)) = uint8(cf)
	cg = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(cg)
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ch + 3
	av = o
U:
	p = av
	R = av
	goto g
V:
	a0 = b + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = e - c
	z = y + b
	if 0 < z {
		goto W
	}
	B = x
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(a6-B) <= 3 {
		goto Y
	}
	ai = B
Z:
	b3 = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(ai)+2)) = uint8(b3)
	b4 = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b5 + 3
	P = a0
	Q = b + e + 1
	goto d
aa:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = e - c
	aR = v + b
	if 0 <= aR {
		goto ab
	}
	aX = u
ac:
	aY = b + e
	aZ = 1
	bZ = 10
	*(*uint8)(unsafe.Add(a, uint32(aX-aZ))) = uint8(bZ)
	P = aY
	Q = aY + aZ
	goto d
ad:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = e - c
	aI = s + b
	if 0 <= aI {
		goto ae
	}
	aO = r
af:
	aP = 1
	bV = 10
	*(*uint8)(unsafe.Add(a, uint32(aO-aP))) = uint8(bV)
	ac = b + e + aP
	if uint32(ac) < uint32(l3) {
		goto ag
	}
	ad = q
ah:
	P = ad
	Q = ad + 1
	goto d
r:
	switch Y {
	case 0:
		goto V
	default:
		goto K
	case 12:
		goto aa
	case 13:
		goto ad
	}
s:
	aC = 1
	aD = Z + aC
	aE = e - c + b + aC
	if aE <= 0 {
		V = aD
		goto e
	}
	bO = Fn3082(m, l0, c, aE)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	if bO == 0 {
		V = aD
		goto e
	}
	f = 0
	goto b
c:
	return 0
t:
	aF = b + 1
	aG = e + aF
	if uint32(l3) <= uint32(aG) {
		goto J
	}
	b = aF
	goto q
h:
	bH = Z + 2
	goto i
ae:
	aa = aI + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aJ-r) <= uint32(aa) {
		goto ai
	}
	aM = r
aj:
	if aa != 0 {
		goto ak
	}
al:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aN = bU + s + b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aN
	aO = aN
	goto af
ai:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aK = aJ - ab
	t = Fn3535(m, ab, s+aK+b+1025)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	if t == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = t
	aL = t + (r - ab)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t + aK + s + b + 1025
	aM = aL
	goto aj
ak:
	base.MemoryCopy(m, aM, c, aa)
	goto al
ag:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bW == 10 {
		goto am
	}
	aQ = q
an:
	ad = aQ
	goto ah
am:
	aQ = ac
	goto an
ab:
	ae = aR + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(aS-u) <= uint32(ae) {
		goto ao
	}
	aV = u
ap:
	if ae != 0 {
		goto aq
	}
ar:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aW = bY + v + b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aW
	aX = aW
	goto ac
ao:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aT = aS - af
	w = Fn3535(m, af, v+aT+b+1025)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	if w == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = w
	aU = w + (u - af)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w + aT + v + b + 1025
	aV = aU
	goto ap
aq:
	base.MemoryCopy(m, aV, c, ae)
	goto ar
W:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(a1-x) <= uint32(z) {
		goto as
	}
	a4 = x
at:
	if z != 0 {
		goto au
	}
av:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a5 = b1 + y + b
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a5
	B = a5
	goto X
as:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a2 = a1 - ag
	A = Fn3535(m, ag, y+a2+b+1024)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	if A == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	a3 = A + (x - ag)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A + a2 + y + b + 1024
	a4 = a3
	goto at
au:
	base.MemoryCopy(m, a4, c, z)
	goto av
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a7 = a6 - ah + 1027
	C = Fn3535(m, ah, a7)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto c
	}
	if C == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = C + a7
	a8 = C + (B - ah)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a8
	ai = a8
	goto Z
L:
	aj = 2097151
	if uint32(h) < 194 {
		d = aj
		goto a
	}
	bb = i + 1
	if uint32(l3) <= uint32(bb) {
		d = aj
		goto a
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(bb))))
	if -65 < bc {
		d = aj
		goto a
	}
	al = bc
	am = 2
	an = h << 6 & 1984
	goto k
M:
	D = 2097151
	bd = i + 2
	if uint32(l3) <= uint32(bd) {
		d = D
		goto a
	}
	ak = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if h == 224 {
		goto aw
	}
	if -65 < ak {
		d = D
		goto a
	}
ax:
	be = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	if -65 < be {
		d = D
		goto a
	}
	bf = 6
	al = be
	am = 3
	an = (h<<(uint(bf)%32)&960 | ak&63) << (uint(bf) % 32)
	goto k
aw:
	if 224 <= uint32((ak - -64)&255) {
		goto ax
	}
	d = D
	goto a
O:
	if E <= -113 {
		goto j
	}
	d = j
	goto a
N:
	if 208 <= uint32((E - -64)&255) {
		goto j
	}
	d = j
	goto a
P:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	l = o - c
	if 0 < l {
		goto ay
	}
	H = F
az:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bq-H) <= 3 {
		goto aA
	}
	aq = H
aB:
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	*(*uint8)(unsafe.Add(a, uint32(aq)+2)) = uint8(b9)
	ca = int32(*(*uint16)(unsafe.Add(a, _consts[1])))
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cb + 3
	bt = o + 1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bt
	av = bt
	goto U
ay:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bl-F) <= uint32(l) {
		goto aC
	}
	bo = F
aD:
	if l != 0 {
		goto aE
	}
aF:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bp = b7 + l
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bp
	H = bp
	goto az
aC:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bm = l + (bl - ao) + 1024
	G = Fn3535(m, ao, bm)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto c
	}
	if G == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = G + bm
	bn = G + (F - ao)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bn
	bo = bn
	goto aD
aE:
	base.MemoryCopy(m, bo, c, l)
	goto aF
aA:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	br = bq - ap + 1027
	I = Fn3535(m, ap, br)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto c
	}
	if I == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = I + br
	bs = I + (H - ap)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bs
	aq = bs
	goto aB
Q:
	K = ar - 3
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint32(bu-J) <= uint32(K) {
		goto aG
	}
	bx = J
aH:
	if K != 0 {
		goto aI
	}
aJ:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	by = cd + K
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = by
	N = by
	goto R
aG:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bv = ar + (bu - as) + 1021
	L = Fn3535(m, as, bv)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto c
	}
	if L == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L + bv
	bw = L + (J - as)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bw
	bx = bw
	goto aH
aI:
	base.MemoryCopy(m, bx, c, K)
	goto aJ
S:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bA = bz - at + 1027
	O = Fn3535(m, at, bA)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto c
	}
	if O == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = O + bA
	bB = O + (N - at)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bB
	au = bB
	goto T
y:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(bD-aw) <= uint32(n) {
		goto aK
	}
	bG = aw
aL:
	if n != 0 {
		goto aM
	}
aN:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cj + n
	goto z
aK:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bE = n + (bD - ax) + 1024
	U = Fn3535(m, ax, bE)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto c
	}
	if U == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = U + bE
	bF = U + (aw - ax)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bF
	bG = bF
	goto aL
aM:
	base.MemoryCopy(m, bG, T, n)
	goto aN
w:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bJ = bI - az + 1024
	W = Fn3535(m, az, bJ)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	if W == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bJ + W
	bK = W + (ay - az)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bK
	bL = bK
	goto x
}
func Fn3162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, av, be, aw, ax, bf, ay, az, bg, aA, bh, bi, bj, X, bk, i int32
	var q, v, r, s, Y, bl, bm, Z, bn, bo, aB, bp, aC, bq, br, bs int32
	var aD, aE, w, x, y, z, A, B, C, D, E, t, f, c, aa, e int32
	var F, d, G, j, ab, n, ac, O, ad, o, H, g, I, J, ae, bt int32
	var aF, aG, aH, aI, af, P, ag, aJ, aK, bu, ah, aL, aM, bv, bw, aN int32
	var aO, bx, aP, aQ, by, aR, bz, bA, bB, aS, u, ai, h, aT, aj, bC int32
	var aU, aV, aW, bD, aX, bE, bF, bG, aY, bH, aZ, bI, bJ, bK, a0, bL int32
	var bM, bN, ak, a1, bO, a2, bP, bQ, bR, Q, al, a3, am, bS, an, ao int32
	var ap, aq, bT, bU, bV, ar, a4, p, K, R, L, S, T, bW, U, a5 int32
	var V, W, a6, a7, as, at, bX, au, a8, a9, ba, bY, bZ, b0, bb, b1 int32
	var k, l, N, bc, bd int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	av = 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if be == av {
		goto l
	}
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if X != 0 {
		goto n
	}
	w = b
	x = b
	y = b
	z = b
	A = b
	B = b
	C = b
	D = b
	E = 2
d:
	f = E
	aa = w
	F = x
	G = y
	ab = z
	ac = A
	ad = X
	H = B
	I = C
	ae = D
	t = f
	c = aa
	e = F
	d = G
	j = ab
	n = ac
	O = ad
	o = H
	g = I
	J = ae
b:
	switch t {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	default:
	}
	u = J + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	h = base.I32_extend8_s(ai)
	if uint32((ai-58)&255) <= 245 {
		goto s
	}
	if l2 != u {
		goto t
	}
	bc = h
u:
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(O)
v:
	bd = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bd
	return bd
c:
	return N
l:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax == aw {
		N = av
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(bf) < uint32(ay+az) {
		goto w
	}
	aA = ay << 2
	if aA != 0 {
		goto x
	}
y:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bi + bj
	goto m
w:
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bg)
	return 15
x:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bh+az<<2, ax, aA)
	goto y
z:
	w = i
	x = s
	y = r
	z = b
	A = q
	B = b
	C = b
	D = br
	E = 4
	goto d
h:
	w = i
	x = aD
	y = r
	z = aE
	A = q
	B = b
	C = b
	D = b
	E = 3
	goto d
n:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(bk) {
		goto v
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= uint32(i) {
		N = 15
		goto c
	}
	v = l0 + 40
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if s != 0 {
		goto A
	}
	if r != 0 {
		goto B
	}
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aC)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if bq == aC {
		goto C
	}
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bs)
	aD = X
	aE = i
	goto h
A:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(Y)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(Y)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if bl == Y {
		goto D
	}
	Z = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Z
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bn+i<<2))) = r
	if Z == q {
		goto E
	}
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bo)
	aD = s
	aE = Z
	goto h
D:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = i
	x = s
	y = r
	z = b
	A = q
	B = bm
	C = b
	D = b
	E = 0
	goto d
E:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(s)
	return 15
B:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(aB)
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aB)
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = i
	x = s
	y = r
	z = b
	A = q
	B = b
	C = bp
	D = b
	E = 1
	goto d
C:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	goto z
a:
	f = 2
	G = k
	I = l
	t = f
	d = G
	g = I
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b1+c<<2))) = bb
	k = d
	l = g
	goto a
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a8 == 0 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(a9+c) {
		goto G
	}
	ba = a9 << 2
	if ba != 0 {
		goto H
	}
I:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bZ + b0
	k = d
	l = g
	goto a
e:
	bX = *(*int32)(unsafe.Add(a, uint32(as<<3)+uint32(_consts[2])))
	au = bX + (p - at)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = au
	if au != 2097151 {
		bb = au
		goto i
	}
	goto j
f:
	as = L
	at = S
	goto e
t:
	f = 1
	G = h
	I = u
	t = f
	d = G
	g = I
	goto b
J:
	f = 0
	F = ag
	H = P
	t = f
	e = F
	o = H
	goto b
K:
	a7 = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a7
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(e)
	N = a7
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ar = 255
	a4 = bV + (O&ar*12600 + d&ar*1260 + e&ar*10)
	p = a4 - 1687218
	if base.B2i32(uint32(p) <= 1237575)&base.B2i32(149580 < uint32(a4-1726637)) == 0 {
		goto M
	}
	if p != 7457 {
		goto N
	}
	a6 = 59335
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a6
	bb = a6
	goto i
O:
	bT = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+41)) = uint16(bT)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(e)
	bU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bU)
	return 15
g:
	f = 3
	F = an
	ab = ao
	ac = ap
	H = aq
	t = f
	e = F
	j = ab
	n = ac
	o = H
	goto b
P:
	a2 = aH << 2
	if a2 != 0 {
		goto Q
	}
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = bQ + bR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(al) <= uint32(Q) {
		goto S
	}
	am = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bS+Q<<2))) = d & 255
	if uint32(al) <= uint32(am) {
		goto O
	}
	an = e
	ao = am
	ap = al
	aq = o
	goto g
T:
	if l2 != P {
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(ag)
	bc = d
	goto u
U:
	a0 = aK << 2
	if a0 != 0 {
		goto V
	}
W:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ak = bM + bN
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ak) < uint32(a1) {
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bO)
	return 15
r:
	if 0 <= base.I32_extend8_s(e) {
		goto Y
	}
	aN = 255
	aO = e & aN
	if aO != aN {
		goto Z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aP == 0 {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(aQ+j) {
		goto ab
	}
	aR = aQ << 2
	if aR != 0 {
		goto ac
	}
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bA + bB
	k = d
	l = g
	goto a
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(ah) {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(aM) <= uint32(aL) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah + 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	an = bv
	ao = aL
	ap = aM
	aq = o
	goto g
p:
	af = 1
	P = g + af
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 129 < uint32((ag+af)&255) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aJ == 0 {
		N = af
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aK+c) <= uint32(n) {
		goto U
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
	bu = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(bu)
	return 15
o:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if 245 < uint32((bt-58)&255) {
		goto L
	}
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aG == 0 {
		N = aF
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aH+c) <= uint32(n) {
		goto P
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(d)
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aI)
	return 15
ae:
	return 0
af:
	return 15
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bw+j<<2))) = e & 255
	k = d
	l = g
	goto a
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aS == l2 {
		goto K
	}
	f = 4
	aa = j
	ad = e
	ae = aS
	t = f
	c = aa
	O = ad
	J = ae
	goto b
Z:
	if aO != 128 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 1
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bx+j<<2))) = 8364
	k = d
	l = g
	goto a
aa:
	return 1
ab:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = by - 1
	return 15
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bz+j<<2, aP, aR)
	goto ad
s:
	if -1 <= h {
		goto ah
	}
ai:
	if uint32(h) < 127 {
		goto aj
	}
	aT = -260
ak:
	aj = *(*int32)(unsafe.Add(a, uint32(O&255*760+aT+ai<<2)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj
	if aj != 2097151 {
		goto al
	}
	if 0 <= h {
		goto am
	}
an:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aU == 0 {
		return 1
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(aY+c) {
		goto ao
	}
	aZ = aY << 2
	if aZ != 0 {
		goto ap
	}
aq:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bJ + bK
	k = h
	l = u
	goto a
ar:
	if 0 <= h {
		goto as
	}
at:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV == 0 {
		goto au
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) < uint32(aW+c) {
		goto av
	}
	aX = aW << 2
	if aX != 0 {
		goto aw
	}
ax:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bF + bG
	k = h
	l = u
	goto a
ah:
	if 62 < uint32((h+-64)&255) {
		goto ar
	}
	goto ai
aj:
	aT = -256
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 1
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bC+c<<2))) = aj
	k = h
	l = u
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto an
as:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto at
au:
	return 1
av:
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bD)
	return 15
aw:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bE+c<<2, aV, aX)
	goto ax
ao:
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bH)
	return 15
ap:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bI+c<<2, aU, aZ)
	goto aq
V:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bL+c<<2, aJ, a0)
	goto W
X:
	an = d
	ao = ak
	ap = a1
	aq = P
	goto g
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bP+c<<2, aG, a2)
	goto R
S:
	*(*uint8)(unsafe.Add(a, uint32(l0)+42)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(d)
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(a3)
	return 15
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2097151
	goto j
N:
	K = 207
	R = 0
ay:
	L = int32(uint32(K-R)>>1) + R
	S = *(*int32)(unsafe.Add(a, uint32(L<<3)+uint32(_consts[4])))
	if uint32(S) < uint32(p) {
		goto az
	}
	if uint32(S) <= uint32(p) {
		goto f
	}
	U = L - 1
	if U == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(U<<3)+uint32(_consts[4])))
	if uint32(a5) <= uint32(p) {
		as = U
		at = a5
		goto e
	}
	V = U
	W = R
k:
	if uint32(W) < uint32(V) {
		K = V
		R = W
		goto ay
	}
	as = L
	at = S
	goto e
az:
	T = L + 1
	if uint32(K) <= uint32(T) {
		V = K
		W = T
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[4])))
	if uint32(p) < uint32(bW) {
		goto f
	}
	V = K
	W = T
	goto k
F:
	return 1
G:
	return 15
H:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bY+c<<2, a8, ba)
	goto I
}
func Fn3392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, a7, a8, ak, a9, ba, bb, b, G, al, H, am, i, I, an, t int32
	var bc, ao, bd, J, ap, aq, be, j, bf, ar, bg, K, bh, as, bi, bj int32
	var bk, bl, bm, bn, at, bo, bp, bq, au, L, av, k, N, aw, u, br int32
	var ax, bs, O, ay, az, bt, l, bu, aA, bv, P, bw, aB, bx, by, bz int32
	var aC, aD, bA, bB, bC, bD, Q, bE, bF, bG, aE, bH, bI, d, bJ, bK int32
	var bL, v, f, w, n, o, R, aF, x, bM, aG, bN, S, aH, p, T int32
	var aI, y, bO, aJ, bP, U, aK, aL, z, aM, V, bQ, aN, aO, aP, W int32
	var aQ, q, X, aR, A, bR, aS, bS, Y, aT, B, bT, bU, Z, aa, bV int32
	var bW, bX, bY, ab, r, bZ, b0, aU, b1, b2, ac, b3, aV, b4, b5, b6 int32
	var aW, b7, b8, aX, b9, ca, cb, aY, cc, cd, e, ce, cf, cg, aZ, ad int32
	var a0, C, ch, D, ci, cj, ck, cl, cm, a1, cn, E, ae, co, af, ag int32
	var a2, ah, s, ai, a3, F, cp, a4, cq, aj, a5, c, cr int32
	var g, h int64
	_ = bQ
	a6 = m.G0
	m.G0 = a6 - 32
	a7 = m.G0
	if a7 < 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if a9 != 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ba != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = l1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bb
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch G {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		E = b
		goto c
	case 13:
		goto i
	default:
	}
	if G != 62 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(at)+44))
	*(*int32)(unsafe.Add(a, uint32(at)+44)) = bo | 4
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bp, b, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = b - av
	if uint32(au) < uint32(L+k) {
		goto k
	}
	O = L
	ay = av
l:
	if k != 0 {
		goto m
	}
n:
	az = k + O
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = az
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aA = az - bu
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aA
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = Fn2986(m, bv, aA+1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = P
	if P == 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aB != 0 {
		goto p
	}
q:
	by = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(by+bz))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = b
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bB&16 == aC {
		goto r
	}
	Q = aD
s:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+44)))
	if bE&1 != 0 {
		goto t
	}
	aE = Q
u:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto v
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bL
	c = b + 1
b:
	cr = m.G0
	m.G0 = cr + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
f:
	af = l1
	ag = l1
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = af - ag
	if uint32(a2) < uint32(ah+s) {
		goto E
	}
	aj = ah
	a5 = ag
F:
	if s != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s + aj
	c = af
	goto b
I:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	af = ae
	ag = co
	goto D
c:
	ae = E + 1
	if ae != l2 {
		b = ae
		goto g
	}
	goto I
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q = b - aQ
	if uint32(aP) < uint32(W+q) {
		goto J
	}
	Y = W
	aT = aQ
K:
	if q != 0 {
		goto L
	}
M:
	B = q + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if bT == 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aZ) < uint32(B+3) {
		goto O
	}
	D = B
P:
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(ci)
	cj = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + 3
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, ck, b, 45)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	*(*int32)(unsafe.Add(a, uint32(a1)+36)) = cn | 2
	E = b
	goto c
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b + 1
	if uint32(l2) <= uint32(n) {
		goto Q
	}
	p = n - w
	if uint32(v) < uint32(f+p) {
		goto R
	}
	U = f
	aK = w
S:
	if p != 0 {
		goto T
	}
U:
	aL = U + p
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
	z = 10
	*(*uint8)(unsafe.Add(a, uint32(aL-1))) = uint8(z)
	aM = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aM
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bQ = base.B2i32(V == z)
	if V == z {
		goto V
	}
	aN = n
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	if V == z {
		goto X
	}
	aO = b
Y:
	E = aO
	goto c
j:
	if G != 34 {
		E = b
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = b - am
	if uint32(al) < uint32(H+i) {
		goto Z
	}
	J = H
	ap = am
aa:
	if i != 0 {
		goto ab
	}
ac:
	aq = i + J
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(be)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = aq - bf
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ar
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = Fn2986(m, bg, ar+1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	if K == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if as != 0 {
		goto ae
	}
af:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+bk))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2540
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = b
	c = b + 1
	goto b
Z:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = i + al - I + 4096
	t = Fn3535(m, I, an)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + an
	ao = t + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = ao
	ap = bd
	goto aa
a:
	return 0
ab:
	base.MemoryCopy(m, J, ap, i)
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, K, bi, as)
	goto af
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = k + au - N + 4096
	u = Fn3535(m, N, aw)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + aw
	ax = u + (L - N)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	O = ax
	ay = bs
	goto l
m:
	base.MemoryCopy(m, O, ay, k)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
p:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, P, bx, aB)
	goto q
r:
	Fn3370(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = bD
	goto s
t:
	Fn3371(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bG
	goto u
v:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bK == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
Q:
	o = b - w
	if uint32(v) < uint32(f+o) {
		goto ag
	}
	S = f
	aH = w
ah:
	if o != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2535
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = n
	goto b
ag:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aF = o + v - R + 4096
	x = Fn3535(m, R, aF)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aF
	aG = x + (f - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	S = aG
	aH = bN
	goto ah
ai:
	base.MemoryCopy(m, S, aH, o)
	goto aj
R:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = p + v - T + 4096
	y = Fn3535(m, T, aI)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aI
	aJ = y + (f - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aJ
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = aJ
	aK = bP
	goto S
T:
	base.MemoryCopy(m, U, aK, p)
	goto U
V:
	aN = aM
	goto W
X:
	aO = n
	goto Y
J:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = q + aP - X + 4096
	A = Fn3535(m, X, aR)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = A
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = A + aR
	aS = A + (W - X)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Y = aS
	aT = bS
	goto K
L:
	base.MemoryCopy(m, Y, aT, q)
	goto M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(bU)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	bV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bV == 0 {
		goto ak
	}
al:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bX, aa, 14)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aU = bZ - b0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aU
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = b1 | 4
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = Fn2986(m, b2, aU+1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ac
	if ac == 0 {
		goto am
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aV != 0 {
		goto an
	}
ao:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(b5+b6))) = uint8(aW)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b7&16 == aW {
		goto ap
	}
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+44)))
	if b9&1 != 0 {
		goto ar
	}
	aY = aX
as:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, l0, aY, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto at
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cg
	c = l2
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bW
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, ac, b4, aV)
	goto ao
ap:
	Fn3370(m, l0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aq
ar:
	Fn3371(m, l0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = cb
	goto as
at:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if cf == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a0 = aZ - ad + 4099
	C = Fn3535(m, ad, a0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	if C == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = C + a0
	D = C + (B - ad)
	goto P
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a3 = s + a2 - ai + 4096
	F = Fn3535(m, ai, a3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = F
	if F == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = F + a3
	a4 = F + (ah - ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a4
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aj = a4
	a5 = cq
	goto F
G:
	base.MemoryCopy(m, aj, a5, s)
	goto H
}
func Fn3393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, a7, a8, ak, a9, ba, bb, b, G, al, H, am, i, I, an, t int32
	var bc, ao, bd, J, ap, aq, be, j, bf, ar, bg, K, bh, as, bi, bj int32
	var bk, bl, bm, bn, at, bo, bp, bq, au, L, av, k, N, aw, u, br int32
	var ax, bs, O, ay, az, bt, l, bu, aA, bv, P, bw, aB, bx, by, bz int32
	var aC, aD, bA, bB, bC, bD, Q, bE, bF, bG, aE, bH, bI, d, bJ, bK int32
	var bL, v, f, w, n, o, R, aF, x, bM, aG, bN, S, aH, p, T int32
	var aI, y, bO, aJ, bP, U, aK, aL, z, aM, V, bQ, aN, aO, aP, W int32
	var aQ, q, X, aR, A, bR, aS, bS, Y, aT, B, bT, bU, Z, aa, bV int32
	var bW, bX, bY, ab, r, bZ, b0, aU, b1, b2, ac, b3, aV, b4, b5, b6 int32
	var aW, b7, b8, aX, b9, ca, cb, aY, cc, cd, e, ce, cf, cg, aZ, ad int32
	var a0, C, ch, D, ci, cj, ck, cl, cm, a1, cn, E, ae, co, af, ag int32
	var a2, ah, s, ai, a3, F, cp, a4, cq, aj, a5, c, cr int32
	var g, h int64
	_ = bQ
	a6 = m.G0
	m.G0 = a6 - 32
	a7 = m.G0
	if a7 < 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if a9 != 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ba != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = l1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bb
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch G {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		E = b
		goto c
	case 13:
		goto i
	default:
	}
	if G != 62 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(at)+44))
	*(*int32)(unsafe.Add(a, uint32(at)+44)) = bo | 4
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bp, b, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = b - av
	if uint32(au) < uint32(L+k) {
		goto k
	}
	O = L
	ay = av
l:
	if k != 0 {
		goto m
	}
n:
	az = k + O
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = az
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aA = az - bu
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aA
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = Fn2986(m, bv, aA+1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = P
	if P == 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aB != 0 {
		goto p
	}
q:
	by = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(by+bz))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = b
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bB&16 == aC {
		goto r
	}
	Q = aD
s:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+44)))
	if bE&1 != 0 {
		goto t
	}
	aE = Q
u:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto v
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bL
	c = b + 1
b:
	cr = m.G0
	m.G0 = cr + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
f:
	af = l1
	ag = l1
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = af - ag
	if uint32(a2) < uint32(ah+s) {
		goto E
	}
	aj = ah
	a5 = ag
F:
	if s != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s + aj
	c = af
	goto b
I:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	af = ae
	ag = co
	goto D
c:
	ae = E + 1
	if ae != l2 {
		b = ae
		goto g
	}
	goto I
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q = b - aQ
	if uint32(aP) < uint32(W+q) {
		goto J
	}
	Y = W
	aT = aQ
K:
	if q != 0 {
		goto L
	}
M:
	B = q + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if bT == 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aZ) < uint32(B+3) {
		goto O
	}
	D = B
P:
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(ci)
	cj = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + 3
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, ck, b, 45)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	*(*int32)(unsafe.Add(a, uint32(a1)+36)) = cn | 2
	E = b
	goto c
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b + 1
	if uint32(l2) <= uint32(n) {
		goto Q
	}
	p = n - w
	if uint32(v) < uint32(f+p) {
		goto R
	}
	U = f
	aK = w
S:
	if p != 0 {
		goto T
	}
U:
	aL = U + p
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
	z = 10
	*(*uint8)(unsafe.Add(a, uint32(aL-1))) = uint8(z)
	aM = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aM
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bQ = base.B2i32(V == z)
	if V == z {
		goto V
	}
	aN = n
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	if V == z {
		goto X
	}
	aO = b
Y:
	E = aO
	goto c
j:
	if G != 39 {
		E = b
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = b - am
	if uint32(al) < uint32(H+i) {
		goto Z
	}
	J = H
	ap = am
aa:
	if i != 0 {
		goto ab
	}
ac:
	aq = i + J
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(be)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = aq - bf
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ar
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = Fn2986(m, bg, ar+1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	if K == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if as != 0 {
		goto ae
	}
af:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+bk))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2540
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = b
	c = b + 1
	goto b
Z:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = i + al - I + 4096
	t = Fn3535(m, I, an)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + an
	ao = t + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = ao
	ap = bd
	goto aa
a:
	return 0
ab:
	base.MemoryCopy(m, J, ap, i)
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, K, bi, as)
	goto af
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = k + au - N + 4096
	u = Fn3535(m, N, aw)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + aw
	ax = u + (L - N)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	O = ax
	ay = bs
	goto l
m:
	base.MemoryCopy(m, O, ay, k)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
p:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, P, bx, aB)
	goto q
r:
	Fn3370(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = bD
	goto s
t:
	Fn3371(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bG
	goto u
v:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bK == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
Q:
	o = b - w
	if uint32(v) < uint32(f+o) {
		goto ag
	}
	S = f
	aH = w
ah:
	if o != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2536
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = n
	goto b
ag:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aF = o + v - R + 4096
	x = Fn3535(m, R, aF)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aF
	aG = x + (f - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	S = aG
	aH = bN
	goto ah
ai:
	base.MemoryCopy(m, S, aH, o)
	goto aj
R:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = p + v - T + 4096
	y = Fn3535(m, T, aI)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aI
	aJ = y + (f - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aJ
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = aJ
	aK = bP
	goto S
T:
	base.MemoryCopy(m, U, aK, p)
	goto U
V:
	aN = aM
	goto W
X:
	aO = n
	goto Y
J:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = q + aP - X + 4096
	A = Fn3535(m, X, aR)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = A
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = A + aR
	aS = A + (W - X)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Y = aS
	aT = bS
	goto K
L:
	base.MemoryCopy(m, Y, aT, q)
	goto M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(bU)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	bV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bV == 0 {
		goto ak
	}
al:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bX, aa, 14)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aU = bZ - b0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aU
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = b1 | 4
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = Fn2986(m, b2, aU+1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ac
	if ac == 0 {
		goto am
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aV != 0 {
		goto an
	}
ao:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(b5+b6))) = uint8(aW)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b7&16 == aW {
		goto ap
	}
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+44)))
	if b9&1 != 0 {
		goto ar
	}
	aY = aX
as:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, l0, aY, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto at
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cg
	c = l2
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bW
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, ac, b4, aV)
	goto ao
ap:
	Fn3370(m, l0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aq
ar:
	Fn3371(m, l0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = cb
	goto as
at:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if cf == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a0 = aZ - ad + 4099
	C = Fn3535(m, ad, a0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	if C == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = C + a0
	D = C + (B - ad)
	goto P
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a3 = s + a2 - ai + 4096
	F = Fn3535(m, ai, a3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = F
	if F == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = F + a3
	a4 = F + (ah - ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a4
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aj = a4
	a5 = cq
	goto F
G:
	base.MemoryCopy(m, aj, a5, s)
	goto H
}
func Fn3395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, a7, a8, ak, a9, ba, bb, b, G, al, H, am, i, I, an, t int32
	var bc, ao, bd, J, ap, aq, be, j, bf, ar, bg, K, bh, as, bi, bj int32
	var bk, bl, bm, bn, at, bo, bp, bq, au, L, av, k, N, aw, u, br int32
	var ax, bs, O, ay, az, bt, l, bu, aA, bv, P, bw, aB, bx, by, bz int32
	var aC, aD, bA, bB, bC, bD, Q, bE, bF, bG, aE, bH, bI, d, bJ, bK int32
	var bL, v, f, w, n, o, R, aF, x, bM, aG, bN, S, aH, p, T int32
	var aI, y, bO, aJ, bP, U, aK, aL, z, aM, V, bQ, aN, aO, aP, W int32
	var aQ, q, X, aR, A, bR, aS, bS, Y, aT, B, bT, bU, Z, aa, bV int32
	var bW, bX, bY, ab, r, bZ, b0, aU, b1, b2, ac, b3, aV, b4, b5, b6 int32
	var aW, b7, b8, aX, b9, ca, cb, aY, cc, cd, e, ce, cf, cg, aZ, ad int32
	var a0, C, ch, D, ci, cj, ck, cl, cm, a1, cn, E, ae, co, af, ag int32
	var a2, ah, s, ai, a3, F, cp, a4, cq, aj, a5, c, cr int32
	var g, h int64
	_ = bQ
	a6 = m.G0
	m.G0 = a6 - 32
	a7 = m.G0
	if a7 < 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if a9 != 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ba != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = l1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bb
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch G {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		E = b
		goto c
	case 13:
		goto i
	default:
	}
	if G != 62 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(at)+44))
	*(*int32)(unsafe.Add(a, uint32(at)+44)) = bo | 4
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bp, b, 2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = b - av
	if uint32(au) < uint32(L+k) {
		goto k
	}
	O = L
	ay = av
l:
	if k != 0 {
		goto m
	}
n:
	az = k + O
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = az
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aA = az - bu
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aA
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = Fn2986(m, bv, aA+1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = P
	if P == 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aB != 0 {
		goto p
	}
q:
	by = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(by+bz))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = b
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bB&16 == aC {
		goto r
	}
	Q = aD
s:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+44)))
	if bE&1 != 0 {
		goto t
	}
	aE = Q
u:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto v
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bL
	c = b + 1
b:
	cr = m.G0
	m.G0 = cr + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
f:
	af = l1
	ag = l1
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = af - ag
	if uint32(a2) < uint32(ah+s) {
		goto E
	}
	aj = ah
	a5 = ag
F:
	if s != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s + aj
	c = af
	goto b
I:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	af = ae
	ag = co
	goto D
c:
	ae = E + 1
	if ae != l2 {
		b = ae
		goto g
	}
	goto I
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q = b - aQ
	if uint32(aP) < uint32(W+q) {
		goto J
	}
	Y = W
	aT = aQ
K:
	if q != 0 {
		goto L
	}
M:
	B = q + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if bT == 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aZ) < uint32(B+3) {
		goto O
	}
	D = B
P:
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(ci)
	cj = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + 3
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, ck, b, 45)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	*(*int32)(unsafe.Add(a, uint32(a1)+36)) = cn | 2
	E = b
	goto c
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b + 1
	if uint32(l2) <= uint32(n) {
		goto Q
	}
	p = n - w
	if uint32(v) < uint32(f+p) {
		goto R
	}
	U = f
	aK = w
S:
	if p != 0 {
		goto T
	}
U:
	aL = U + p
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
	z = 10
	*(*uint8)(unsafe.Add(a, uint32(aL-1))) = uint8(z)
	aM = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aM
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bQ = base.B2i32(V == z)
	if V == z {
		goto V
	}
	aN = n
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	if V == z {
		goto X
	}
	aO = b
Y:
	E = aO
	goto c
j:
	if G != 34 {
		E = b
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = b - am
	if uint32(al) < uint32(H+i) {
		goto Z
	}
	J = H
	ap = am
aa:
	if i != 0 {
		goto ab
	}
ac:
	aq = i + J
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(be)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = aq - bf
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ar
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = Fn2986(m, bg, ar+1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	if K == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if as != 0 {
		goto ae
	}
af:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+bk))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2541
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = b
	c = b + 1
	goto b
Z:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = i + al - I + 4096
	t = Fn3535(m, I, an)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + an
	ao = t + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = ao
	ap = bd
	goto aa
a:
	return 0
ab:
	base.MemoryCopy(m, J, ap, i)
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, K, bi, as)
	goto af
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = k + au - N + 4096
	u = Fn3535(m, N, aw)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + aw
	ax = u + (L - N)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	O = ax
	ay = bs
	goto l
m:
	base.MemoryCopy(m, O, ay, k)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
p:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, P, bx, aB)
	goto q
r:
	Fn3370(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = bD
	goto s
t:
	Fn3371(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bG
	goto u
v:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bK == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
Q:
	o = b - w
	if uint32(v) < uint32(f+o) {
		goto ag
	}
	S = f
	aH = w
ah:
	if o != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2538
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = n
	goto b
ag:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aF = o + v - R + 4096
	x = Fn3535(m, R, aF)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aF
	aG = x + (f - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	S = aG
	aH = bN
	goto ah
ai:
	base.MemoryCopy(m, S, aH, o)
	goto aj
R:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = p + v - T + 4096
	y = Fn3535(m, T, aI)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aI
	aJ = y + (f - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aJ
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = aJ
	aK = bP
	goto S
T:
	base.MemoryCopy(m, U, aK, p)
	goto U
V:
	aN = aM
	goto W
X:
	aO = n
	goto Y
J:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = q + aP - X + 4096
	A = Fn3535(m, X, aR)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = A
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = A + aR
	aS = A + (W - X)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Y = aS
	aT = bS
	goto K
L:
	base.MemoryCopy(m, Y, aT, q)
	goto M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(bU)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	bV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bV == 0 {
		goto ak
	}
al:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bX, aa, 14)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aU = bZ - b0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aU
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = b1 | 4
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = Fn2986(m, b2, aU+1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ac
	if ac == 0 {
		goto am
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aV != 0 {
		goto an
	}
ao:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(b5+b6))) = uint8(aW)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b7&16 == aW {
		goto ap
	}
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+44)))
	if b9&1 != 0 {
		goto ar
	}
	aY = aX
as:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, l0, aY, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto at
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cg
	c = l2
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bW
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, ac, b4, aV)
	goto ao
ap:
	Fn3370(m, l0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aq
ar:
	Fn3371(m, l0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = cb
	goto as
at:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if cf == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a0 = aZ - ad + 4099
	C = Fn3535(m, ad, a0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	if C == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = C + a0
	D = C + (B - ad)
	goto P
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a3 = s + a2 - ai + 4096
	F = Fn3535(m, ai, a3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = F
	if F == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = F + a3
	a4 = F + (ah - ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a4
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aj = a4
	a5 = cq
	goto F
G:
	base.MemoryCopy(m, aj, a5, s)
	goto H
}
func Fn3396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, a7, a8, ak, a9, ba, bb, b, G, al, H, am, i, I, an, t int32
	var bc, ao, bd, J, ap, aq, be, j, bf, ar, bg, K, bh, as, bi, bj int32
	var bk, bl, bm, bn, at, bo, bp, bq, au, L, av, k, N, aw, u, br int32
	var ax, bs, O, ay, az, bt, l, bu, aA, bv, P, bw, aB, bx, by, bz int32
	var aC, aD, bA, bB, bC, bD, Q, bE, bF, bG, aE, bH, bI, d, bJ, bK int32
	var bL, v, f, w, n, o, R, aF, x, bM, aG, bN, S, aH, p, T int32
	var aI, y, bO, aJ, bP, U, aK, aL, z, aM, V, bQ, aN, aO, aP, W int32
	var aQ, q, X, aR, A, bR, aS, bS, Y, aT, B, bT, bU, Z, aa, bV int32
	var bW, bX, bY, ab, r, bZ, b0, aU, b1, b2, ac, b3, aV, b4, b5, b6 int32
	var aW, b7, b8, aX, b9, ca, cb, aY, cc, cd, e, ce, cf, cg, aZ, ad int32
	var a0, C, ch, D, ci, cj, ck, cl, cm, a1, cn, E, ae, co, af, ag int32
	var a2, ah, s, ai, a3, F, cp, a4, cq, aj, a5, c, cr int32
	var g, h int64
	_ = bQ
	a6 = m.G0
	m.G0 = a6 - 32
	a7 = m.G0
	if a7 < 0 {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if a9 != 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ba != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = l1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bb
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch G {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		E = b
		goto c
	case 13:
		goto i
	default:
	}
	if G != 62 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(at)+44))
	*(*int32)(unsafe.Add(a, uint32(at)+44)) = bo | 4
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bp, b, 2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	k = b - av
	if uint32(au) < uint32(L+k) {
		goto k
	}
	O = L
	ay = av
l:
	if k != 0 {
		goto m
	}
n:
	az = k + O
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = az
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = *(*int32)(unsafe.Add(a, uint32(bt)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aA = az - bu
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aA
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = Fn2986(m, bv, aA+1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = P
	if P == 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aB != 0 {
		goto p
	}
q:
	by = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+24))
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(by+bz))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(aD)+28))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = b
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bB&16 == aC {
		goto r
	}
	Q = aD
s:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+44)))
	if bE&1 != 0 {
		goto t
	}
	aE = Q
u:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto v
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bL
	c = b + 1
b:
	cr = m.G0
	m.G0 = cr + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
f:
	af = l1
	ag = l1
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = af - ag
	if uint32(a2) < uint32(ah+s) {
		goto E
	}
	aj = ah
	a5 = ag
F:
	if s != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s + aj
	c = af
	goto b
I:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	af = ae
	ag = co
	goto D
c:
	ae = E + 1
	if ae != l2 {
		b = ae
		goto g
	}
	goto I
h:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	q = b - aQ
	if uint32(aP) < uint32(W+q) {
		goto J
	}
	Y = W
	aT = aQ
K:
	if q != 0 {
		goto L
	}
M:
	B = q + Y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if bT == 1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(aZ) < uint32(B+3) {
		goto O
	}
	D = B
P:
	ci = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(ci)
	cj = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cj)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + 3
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, ck, b, 45)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	*(*int32)(unsafe.Add(a, uint32(a1)+36)) = cn | 2
	E = b
	goto c
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b + 1
	if uint32(l2) <= uint32(n) {
		goto Q
	}
	p = n - w
	if uint32(v) < uint32(f+p) {
		goto R
	}
	U = f
	aK = w
S:
	if p != 0 {
		goto T
	}
U:
	aL = U + p
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
	z = 10
	*(*uint8)(unsafe.Add(a, uint32(aL-1))) = uint8(z)
	aM = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aM
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bQ = base.B2i32(V == z)
	if V == z {
		goto V
	}
	aN = n
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aN
	if V == z {
		goto X
	}
	aO = b
Y:
	E = aO
	goto c
j:
	if G != 39 {
		E = b
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = b - am
	if uint32(al) < uint32(H+i) {
		goto Z
	}
	J = H
	ap = am
aa:
	if i != 0 {
		goto ab
	}
ac:
	aq = i + J
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	be = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = *(*int32)(unsafe.Add(a, uint32(be)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = aq - bf
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ar
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = Fn2986(m, bg, ar+1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	if K == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if as != 0 {
		goto ae
	}
af:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(bj+bk))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2541
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = b
	c = b + 1
	goto b
Z:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	an = i + al - I + 4096
	t = Fn3535(m, I, an)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + an
	ao = t + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = ao
	ap = bd
	goto aa
a:
	return 0
ab:
	base.MemoryCopy(m, J, ap, i)
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
ae:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, K, bi, as)
	goto af
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = k + au - N + 4096
	u = Fn3535(m, N, aw)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + aw
	ax = u + (L - N)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	O = ax
	ay = bs
	goto l
m:
	base.MemoryCopy(m, O, ay, k)
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
p:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, P, bx, aB)
	goto q
r:
	Fn3370(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = bD
	goto s
t:
	Fn3371(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bG
	goto u
v:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bK == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
Q:
	o = b - w
	if uint32(v) < uint32(f+o) {
		goto ag
	}
	S = f
	aH = w
ah:
	if o != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2539
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = n
	goto b
ag:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aF = o + v - R + 4096
	x = Fn3535(m, R, aF)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aF
	aG = x + (f - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aG
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	S = aG
	aH = bN
	goto ah
ai:
	base.MemoryCopy(m, S, aH, o)
	goto aj
R:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = p + v - T + 4096
	y = Fn3535(m, T, aI)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aI
	aJ = y + (f - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aJ
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = aJ
	aK = bP
	goto S
T:
	base.MemoryCopy(m, U, aK, p)
	goto U
V:
	aN = aM
	goto W
X:
	aO = n
	goto Y
J:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = q + aP - X + 4096
	A = Fn3535(m, X, aR)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = A
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = A + aR
	aS = A + (W - X)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aS
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Y = aS
	aT = bS
	goto K
L:
	base.MemoryCopy(m, Y, aT, q)
	goto M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(bU)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	bV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if bV == 0 {
		goto ak
	}
al:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, bX, aa, 14)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aU = bZ - b0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aU
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = b1 | 4
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = Fn2986(m, b2, aU+1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ac
	if ac == 0 {
		goto am
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if aV != 0 {
		goto an
	}
ao:
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(b5+b6))) = uint8(aW)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b7&16 == aW {
		goto ap
	}
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+44)))
	if b9&1 != 0 {
		goto ar
	}
	aY = aX
as:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[cd].(func(*base.Module, int32, int32, int32) int32)(m, l0, aY, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto at
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cg
	c = l2
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aa
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bW
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto b
an:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	base.MemoryCopy(m, ac, b4, aV)
	goto ao
ap:
	Fn3370(m, l0)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto aq
ar:
	Fn3371(m, l0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = cb
	goto as
at:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if cf == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto b
	}
	c = l2
	goto b
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a0 = aZ - ad + 4099
	C = Fn3535(m, ad, a0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	if C == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = C + a0
	D = C + (B - ad)
	goto P
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a3 = s + a2 - ai + 4096
	F = Fn3535(m, ai, a3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = F
	if F == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = F + a3
	a4 = F + (ah - ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a4
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aj = a4
	a5 = cq
	goto F
G:
	base.MemoryCopy(m, aj, a5, s)
	goto H
}
func Fn3522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bm, c, t, bn, ao, ap, bo, bp, bq, br, bs, bt, aq, u, bu, v int32
	var ar, w, as, at, bv, au, x, av, bw, j, y, bx, z, A, by, B int32
	var aw, C, bz, d, D, E, ax, F, bA, bB, ay, az, G, aA, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, aB, bK, bL, aC, aD, bM, bN, aE, H, bO int32
	var bP, aF, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, k, b2 int32
	var b3, aG, aH, b4, aI, b5, aJ, b6, b7, b8, b9, ca, cb, cc, cd, l int32
	var ce, cf, aK, aL, cg, aM, ch, ci, cj, ck, n, cl, cm, aN, aO, cn int32
	var aP, co, cp, cq, cr, o, cs, ct, aQ, aR, cu, aS, cv, cw, cx, cy int32
	var p, cz, cA, aT, aU, cB, aV, cC, cD, cE, cF, aW, cG, aX, I, cH int32
	var J, aY, K, aZ, a0, cI, a1, L, q, N, cJ, O, P, cK, Q, a2 int32
	var R, cL, e, S, T, a3, U, cM, cN, a4, a5, V, a6, cO, cP, cQ int32
	var cR, cS, cT, cU, a7, h, a8, cV, cW, cX, W, X, Y, cY, a9, cZ int32
	var ba, Z, bb, bc, c0, c1, c2, c3, c4, c5, c6, c7, bd, c8, c9, da int32
	var i, r, aa, db, ab, ac, dc, ad, dd, ae, be, de, af, df, bf, ag int32
	var dg, ah, bg, ai, dh, di, bh, bi, bj, aj, dj, dk, dl, s, ak, dm int32
	var al, am, dn, an, do, dp, bk, dq, dr, ds, dt, du, dv, dw, bl, dx int32
	var b int32
	var f, g int64
	_, _, _, _ = bo, bQ, c0, dq
	bm = m.G0
	c = bm - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if bn&1 != 0 {
		goto C
	}
	switch t - 1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
	case 3:
		goto F
	case 4:
		goto G
	case 34:
		goto h
	case 39:
		goto H
	case 40:
		goto i
	case 86:
		goto I
	case 105:
		goto J
	case 160, 172, 180:
		goto K
	case 177:
		goto L
	case 178, 183, 185:
		goto j
	case 179, 184, 188:
		goto M
	}
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bk)
	dq = Fn3510(m, l0, l1)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ds != 0 {
		goto N
	}
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(dw)
	b = bk
a:
	m.G0 = c + 48
	return b
C:
	switch t - 101 {
	case 0, 78, 79, 83, 84, 85, 88:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 81, 82, 86, 87:
		goto k
	case 77:
		goto O
	case 80:
		goto P
	default:
	}
	ao = t - 31
	if 10 < uint32(ao) {
		goto k
	}
	if int32(1)<<(uint(ao)%32)&1553 != 0 {
		goto e
	}
k:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ap)
	bo = Fn3510(m, l0, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bq == 0 {
		goto Q
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if br == 0 {
		goto R
	}
S:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bt)+144)) = 3
	b = 1
	goto a
Q:
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bJ)
	b = ap
	goto a
P:
	bH = Fn3518(m, l0, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	b = bH
	goto a
T:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if y != 0 {
		goto U
	}
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if C == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aw)))
	d = C - 1
	D = bz + C<<2 - 4
V:
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if d == 0 {
		goto W
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bB != 2 {
		goto m
	}
	ay = E
X:
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	switch az - 89 {
	case 0:
		goto Y
	case 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 93, 94, 98, 99:
		goto Z
	case 8:
		goto aa
	case 12:
		goto ab
	case 89:
		goto ac
	case 90, 95, 97:
		goto ad
	case 91, 96:
		goto ae
	case 92:
		goto af
	case 100:
		goto ag
	default:
	}
	switch az - 31 {
	case 0:
		goto ah
	default:
	case 4:
		goto ai
	case 10:
		goto aj
	}
Z:
	if d != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
c:
	b = 1
	goto a
e:
	av = 1
	Fn3472(m, l0, l1, av)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	b = av
	goto a
O:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if u == 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = bu + u<<2 - 4
	ar = u
ak:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if base.B2i32(178 == at)&base.B2i32(as == 2) != 0 {
		x = w
		goto al
	}
	bv = Fn3355(m, at, as, 64)
	a = m.M
	if bv != 0 {
		goto o
	}
	au = ar - 1
	if au != 0 {
		v = v - 4
		ar = au
		goto ak
	}
o:
	x = 0
al:
	if x != 0 {
		goto T
	}
	goto e
b:
	return 0
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto S
U:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	z = bx + y<<2 - 4
	A = y
am:
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	if x != by {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A - 1
	goto l
ao:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	goto l
an:
	B = A - 1
	if B != 0 {
		z = z - 4
		A = B
		goto am
	}
	goto ao
m:
	d = d - 1
	D = D - 4
	goto V
W:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ax != 0 {
		goto ap
	}
	F = E
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if bA == 2 {
		ay = F
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	goto c
ap:
	F = ax
	goto aq
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if bG == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2618
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2616
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	goto c
aa:
	if d == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	goto c
af:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aA == 0 {
		goto as
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(bC+bD*(aA-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bE
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	goto c
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2613
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2612
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2610
	goto c
ae:
	if d == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2609
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2617
	goto c
f:
	Fn3472(m, l0, l1, 11)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
	b = i
	goto a
p:
	bl = ae - 168
	if 28 < uint32(bl) {
		goto f
	}
	if int32(1)<<(uint(bl)%32)&272629761 != 0 {
		b = i
		goto a
	}
	goto f
D:
	do = Fn3510(m, l0, l1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto b
	}
	b = do
	goto a
I:
	Fn3472(m, l0, l1, 0)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto b
	}
	af = 1
	df = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if df != 0 {
		b = af
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if ag != 0 {
		goto at
	}
au:
	bj = 0
av:
	if bj != 0 {
		b = af
		goto a
	}
	aj = Fn3475(m, l0, l1, 2)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	if aj == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aj
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ak != 0 {
		goto ax
	}
q:
	b = af
	goto a
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if a7 != 0 {
		goto ay
	}
az:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bc)
	c0 = Fn3510(m, l0, l1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c2 != 0 {
		goto aA
	}
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(c6)
	b = bc
	goto a
K:
	cT = Fn3518(m, l0, l1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	b = cT
	goto a
L:
	aW = 0
	Fn3472(m, l0, l1, aW)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if I == 0 {
		goto r
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aX)))
	J = cH + I<<2 - 4
	aY = I
aB:
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if base.B2i32(178 == a0)&base.B2i32(aZ == 2) != 0 {
		L = K
		goto aC
	}
	cI = Fn3355(m, a0, aZ, 64)
	a = m.M
	if cI != 0 {
		goto r
	}
	a1 = aY - 1
	if a1 != 0 {
		J = J - 4
		aY = a1
		goto aB
	}
r:
	L = 0
aC:
	if L == 0 {
		goto aD
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if N != 0 {
		goto aE
	}
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if R == 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(a2)))
	e = R - 1
	S = cL + R<<2 - 4
aF:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if e == 0 {
		goto aG
	}
	cN = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if cN != 2 {
		goto t
	}
	a4 = T
aH:
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	switch a5 - 89 {
	case 0:
		goto aI
	case 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 93, 94, 98, 99:
		goto aJ
	case 8:
		goto aK
	case 12:
		goto aL
	case 89:
		goto aM
	case 90, 95, 97:
		goto aN
	case 91, 96:
		goto aO
	case 92:
		goto aP
	case 100:
		goto aQ
	default:
	}
	switch a5 - 31 {
	case 0:
		goto aR
	default:
	case 4:
		goto aS
	case 10:
		goto aT
	}
aJ:
	if e != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
d:
	b = aW
	goto a
M:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
aU:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(cz+cA<<2-4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	switch aU - 178 {
	case 0, 3:
		goto aV
	case 1, 2:
		goto v
	default:
	}
	if aU != 101 {
		goto v
	}
aV:
	cB = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if cB == 2 {
		goto aW
	}
v:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aV == 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aV - 1
aX:
	goto aU
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	ct = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(cs+ct<<2-4)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	switch aR - 178 {
	case 0, 3:
		goto aY
	case 1, 2:
		goto w
	default:
	}
	if aR != 101 {
		goto w
	}
aY:
	cu = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if cu == 2 {
		goto aZ
	}
w:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aS == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aS - 1
a0:
	goto j
H:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
a1:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	cm = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(cl+cm<<2-4)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	switch aO - 178 {
	case 0, 3:
		goto a2
	case 1, 2:
		goto x
	default:
	}
	if aO != 101 {
		goto x
	}
a2:
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if cn == 2 {
		goto a3
	}
x:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aP == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aP - 1
a4:
	goto a1
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ce+cf<<2-4)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	switch aL - 178 {
	case 0, 3:
		goto a5
	case 1, 2:
		goto y
	default:
	}
	if aL != 101 {
		goto y
	}
a5:
	cg = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if cg == 2 {
		goto a6
	}
y:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aM == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aM - 1
a7:
	goto i
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(b2+b3<<2-4)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	switch aH - 178 {
	case 0, 3:
		goto a8
	case 1, 2:
		goto z
	default:
	}
	if aH != 101 {
		goto z
	}
a8:
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if b4 == 2 {
		goto a9
	}
z:
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aI == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aI - 1
ba:
	goto h
G:
	Fn3472(m, l0, l1, 30)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	b = 1
	goto a
F:
	bX = Fn3481(m, l0, l1, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	if bX != 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bZ)+8)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b0)+144)) = 3
	b = 1
	goto a
E:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(aB)))
	bL = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aC = 2
	aD = *(*int32)(unsafe.Add(a, uint32(bK+bL<<(uint(aC)%32)-4)))
	bM = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if bM != aC {
		goto A
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = bN - 178
	if 11 < uint32(aE) {
		goto A
	}
	if int32(1)<<(uint(aE)%32)&2371 != 0 {
		H = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(H)
		bO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(bO)+8)) = H
		bP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2628
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bP
		b = H
		goto a
	}
A:
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(aF)
	bQ = Fn3510(m, l0, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bS == 0 {
		bW = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(bW)
		b = aF
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bT == 0 {
		goto bc
	}
bd:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bU)+8)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bV)+144)) = 3
	b = 1
	goto a
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bd
bb:
	b = 1
	goto a
a9:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = Fn2956(m, b5, 25540088)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aJ
	if aJ != 0 {
		goto be
	}
	ca = Fn3475(m, l0, l1, 2)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if ca == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2612
	b = 1
	goto a
be:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if b7 == 0 {
		goto bg
	}
bh:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b9)+144)) = 3
	b = 1
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bh
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cd)+144)) = 3
	b = 1
	goto a
a6:
	ch = Fn3475(m, l0, l1, 2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	if ch != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2613
		b = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ck)+144)) = 3
	b = 1
	goto a
a3:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 41
	co = Fn3475(m, l0, c, 2)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if co != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2613
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cr)+144)) = 3
	b = 1
	goto a
aZ:
	cv = Fn3475(m, l0, l1, 2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if cv != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
		b = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cy)+144)) = 3
	b = 1
	goto a
aW:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 179
	cC = Fn3475(m, l0, c, 2)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	if cC != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(cF)+144)) = 3
	b = 1
	goto a
aD:
	b = 1
	goto a
aE:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	O = cJ + N<<2 - 4
	P = N
bi:
	cK = *(*int32)(unsafe.Add(a, uint32(O)))
	if L != cK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = P - 1
	goto s
bk:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Q
	goto s
bj:
	Q = P - 1
	if Q != 0 {
		O = O - 4
		P = Q
		goto bi
	}
	goto bk
t:
	e = e - 1
	S = S - 4
	goto aF
aG:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a3 != 0 {
		goto bl
	}
	U = T
bm:
	cM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if cM == 2 {
		a4 = U
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	goto d
bl:
	U = a3
	goto bm
aL:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+128))
	if cS == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2618
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2616
	goto d
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	goto d
aK:
	if e == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2615
	goto d
aP:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if a6 == 0 {
		goto bo
	}
	cO = *(*int32)(unsafe.Add(a, uint32(V)))
	cP = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(cO+cP*(a6-1))))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cQ
	goto d
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	goto d
aT:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2613
	goto d
aS:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2612
	goto d
aN:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2611
	goto d
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2610
	goto d
aO:
	if e == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2609
	goto d
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto d
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2617
	goto d
bp:
	Fn3472(m, l0, l1, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	bd = Fn3475(m, l0, l1, 2)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto b
	}
	if bd == 0 {
		goto bq
	}
	i = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aa != 0 {
		goto br
	}
B:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if dd&2 == 0 {
		b = i
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch ae - 18 {
	case 0, 5, 14, 22, 37:
		b = i
		goto a
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36:
		goto f
	default:
	}
	be = ae - 100
	if 24 < uint32(be) {
		goto p
	}
	if int32(1)<<(uint(be)%32)&16810081 == 0 {
		goto p
	}
	b = i
	goto a
ay:
	h = a7
bs:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if a8 == 0 {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a8)+28))
	if cV != 35 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if cW != 6 {
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	W = cX
	X = 8688301
	Y = 5
bt:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+uint32(_consts[7]))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[7]))))
	if a9 != ba {
		goto bu
	}
	Z = 1
	if Y != 0 {
		W = W + Z
		X = X + Z
		Y = Y - Z
		goto bt
	}
bu:
	if a9 == ba {
		goto bp
	}
g:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if bb != 0 {
		h = bb
		goto bs
	}
	goto az
aA:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c3 == 0 {
		goto bv
	}
bw:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c5)+144)) = 3
	b = 1
	goto a
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bw
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c9)+8)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(da)+144)) = 3
	b = 1
	goto a
br:
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	ab = db + aa<<2 - 4
	ac = aa
bx:
	dc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bd != dc {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ac - 1
	goto B
bz:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ad
	goto B
by:
	ad = ac - 1
	if ad != 0 {
		ab = ab - 4
		ac = ad
		goto bx
	}
	goto bz
bA:
	bj = ai
	goto av
at:
	dg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ah = dg + ag<<2 - 4
	bg = 1 - ag
bB:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	dh = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if dh != 181 {
		goto bC
	}
	di = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if di == 2 {
		goto bA
	}
bC:
	bh = 1
	bi = bg + bh
	if bi != bh {
		ah = ah - 4
		bg = bi
		goto bB
	}
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(dk)+8)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dl)+144)) = 3
	b = 1
	goto a
ax:
	dm = *(*int32)(unsafe.Add(a, uint32(s)))
	al = dm + ak<<2 - 4
	am = ak
bD:
	dn = *(*int32)(unsafe.Add(a, uint32(al)))
	if aj != dn {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = am - 1
	goto q
bF:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = an
	goto q
bE:
	an = am - 1
	if an != 0 {
		al = al - 4
		am = an
		goto bD
	}
	goto bF
N:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if dt == 0 {
		goto bG
	}
bH:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(du)+8)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dv)+144)) = 3
	b = 1
	goto a
bG:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto bH
}
func Fn3679(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ah, be, b, ai, bf, aj, bg, ak, Q, bh, bi, al, am, bj, an, ao int32
	var ap, aq, bk, D, r, E, F, ar, bl, as, c, R, at, bm, v, au int32
	var av, bn, aw, ax, w, ay, s, bo, S, bp, bq, az, br, j, G, H int32
	var bs, bt, aA, e, h, bu, aB, i, p, I, T, aC, bv, U, aD, aE int32
	var aF, aG, aH, bw, aI, aJ, V, aK, W, X, J, K, aL, k, Y, x int32
	var y, l, aM, aN, aO, bx, z, aP, Z, aQ, aR, by, aa, bz, aS, aT int32
	var g, n, t, aU, bA, bB, aV, bC, aW, bD, A, aX, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, aY, ab, B, aZ, ac, L, a0, bN, bO, bP, bQ int32
	var bR, C, q, bS, ad, N, a1, bT, a2, a3, a4, bU, bV, bW, bX, u int32
	var ae, bY, a5, O, af, a6, P, bZ, a7, a8, ag, a9, d, f, ba, b0 int32
	var b1, o, bb, bc, b2, b3, b4, bd int32
	ah = 0
	be = m.G0
	b = be - 576
	m.G0 = b
	ai = 1
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bf != ai {
		goto v
	}
	Q = l0 + 48
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bh == 6 {
		goto w
	}
	al = 1
	am = Fn9547(m, Q, al)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if am != 0 {
		D = am
		goto k
	}
	an = al
	ao = Q
	ap = 9
	aq = 4
x:
	Fn9530(m, ap, an, 0, aq, ao)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
y:
	m.G0 = b + 576
	return
k:
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	E = D + 16
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	F = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	ar = Fn9490(m, F+17)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967359
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	as = ar + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + as
	c = F + E
	if uint32(E) < uint32(c) {
		goto z
	}
A:
	ba = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+36))
	m.T0[b0].(func(*base.Module, int32, int32, int32, int32))(m, ba, ba, b+12, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bc - o - 16
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(bb)
	if r != 22731904 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b2 == 4 {
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b3 | 512
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b4&64 != 0 {
		goto B
	}
	bd = 262
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bd
	goto y
v:
	aj = 1
	Fn9529(m, aj, aj)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		ak = 0
		an = ak
		ao = ah
		ap = ai
		aq = ak
		goto x
	}
a:
	return
w:
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	D = bi
	goto k
z:
	R = c - 1
	at = F + D
	bm = *(*int32)(unsafe.Add(a, _consts[9]))
	v = E
	au = ah
D:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if av != 61 {
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if bn != 63 {
		goto c
	}
	aw = c - v
	if aw < 6 {
		goto c
	}
	ax = 2
	w = v + ax
	ay = Fn28008(m, w, 63, aw-ax)
	a = m.M
	if ay == 0 {
		goto c
	}
	if c-ay < 3 {
		goto c
	}
	s = Fn28008(m, w, 63, c-w)
	a = m.M
	if s == 0 {
		goto c
	}
	if uint32(c) <= uint32(s+2) {
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if bo != 63 {
		goto c
	}
	S = Fn9500(m, w, s-w)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn28022(m, S)
	a = m.M
	az = Fn3940(m, S, bq)
	a = m.M
	Fn9443(m, S)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if az == 0 {
		goto c
	}
	j = s + 3
	if uint32(c-j) < 2 {
		goto g
	}
	G = j
E:
	if uint32(c-2) < uint32(G) {
		goto g
	}
	H = Fn28008(m, G, 63, R-G)
	a = m.M
	if H == 0 {
		goto g
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if bs != 61 {
		G = H + 1
		goto E
	}
	e = H
m:
	h = Fn9490(m, e-j)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = h
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	switch aB - 66 {
	case 0:
		goto n
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto F
	case 15:
		goto o
	default:
	}
	switch aB - 98 {
	case 0:
		goto n
	default:
	case 15:
		goto o
	}
F:
	Fn9443(m, h)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
c:
	if au&1 != 0 {
		goto G
	}
H:
	switch av - 10 {
	case 0, 3:
		goto I
	default:
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ab = aY + 1
	if uint32(c) <= uint32(ab) {
		L = ab
		goto h
	}
	B = ab
J:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch aZ - 10 {
	case 0, 3:
		L = B
		goto h
	case 1, 2:
		goto K
	default:
	}
	if aZ == 61 {
		L = B
		goto h
	}
K:
	ac = B + 1
	if uint32(ac) < uint32(c) {
		B = ac
		goto J
	}
	L = ac
h:
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = L - aY
L:
	a0 = b + 48
	bN = m.T0[bm].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+44, b+572, a0, 128, b+40)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(r)+36))
	m.T0[bP].(func(*base.Module, int32, int32, int32, int32))(m, a0, bN, b+12, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if bR != 0 {
		goto L
	}
I:
	C = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(c) <= uint32(q) {
		d = q
		f = C
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch bS - 10 {
	case 0, 3:
		goto M
	default:
		d = q
		f = C
	}
b:
	if uint32(d) < uint32(c) {
		v = d
		au = f
		goto D
	}
	goto A
i:
	Fn9443(m, h)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	u = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	ae = 0
	if uint32(c) <= uint32(u) {
		d = u
		f = ae
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	a5 = bY - 9
	if 23 < uint32(a5) {
		d = u
		f = ae
		goto b
	}
	if int32(1)<<(uint(a5)%32)&8388627 == 0 {
		d = u
		f = ae
		goto b
	}
	O = e + 3
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	af = 1
	if uint32(c) <= uint32(O) {
		d = O
		f = af
		goto b
	}
	a6 = at + 13 - e
	P = O
N:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a7 = bZ - 9
	if 23 < uint32(a7) {
		goto p
	}
	if int32(1)<<(uint(a7)%32)&8388627 == 0 {
		goto p
	}
	a8 = 1
	ag = P + a8
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag
	a9 = a6 - a8
	if a9 != 0 {
		a6 = a9
		P = ag
		goto N
	}
	d = ag
	f = af
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = h
	goto i
g:
	if uint32(c) <= uint32(j) {
		e = c
		goto m
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bt == 63 {
		goto O
	}
	aA = c
P:
	e = aA
	goto m
O:
	aA = R
	goto P
e:
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = A - h
	if A == h {
		goto i
	}
Q:
	aX = b + 48
	bE = *(*int32)(unsafe.Add(a, uint32(az)+32))
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+572, b+568, aX, 128, b+40)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)+36))
	m.T0[bH].(func(*base.Module, int32, int32, int32, int32))(m, aX, bF, b+12, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if bJ != 0 {
		goto Q
	}
	goto i
n:
	if uint32(e) <= uint32(j) {
		goto q
	}
	aL = 0
	k = h
	Y = j
	x = aL
	y = aL
R:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aM = l - 9
	if int32(1)<<(uint(aM)%32)&8388627 != 0 {
		goto S
	}
	aN = 0
T:
	if aN != 0 {
		g = k
		n = x
		t = y
		goto f
	}
	if l == 61 {
		g = k
		n = x
		t = y
		goto f
	}
	aO = l - 65
	if uint32(aO&255) < 26 {
		z = aO
		goto d
	}
	if uint32((l-97)&255) <= 25 {
		goto U
	}
	if uint32((l-48)&255) <= 9 {
		goto V
	}
	switch l - 43 {
	case 0:
		z = 62
		goto d
	default:
	case 4:
		goto W
	}
	bx = 63
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bx)
	g = k + 1
	n = x
	t = y
f:
	aU = Y + 1
	if aU != e {
		k = g
		Y = aU
		x = n
		y = t
		goto R
	}
	switch t - 12 {
	case 0:
		goto X
	default:
		A = g
		goto e
	case 6:
		goto Y
	}
o:
	if uint32(e) <= uint32(j) {
		goto q
	}
	i = h
	p = j
Z:
	I = p + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if T != 61 {
		goto aa
	}
	if e-I < 2 {
		V = I
		goto j
	}
	U = p + 3
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(aE)+uint32(_consts[10]))))
	if aF < 0 {
		goto r
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(aD)+uint32(_consts[10]))))
	if aG < 0 {
		goto r
	}
	aH = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aH
	bw = aG&15 | aF<<4
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bw)
	W = U
	X = aH
s:
	J = X
	K = W
t:
	if uint32(K) < uint32(e) {
		i = J
		p = K
		goto Z
	}
	A = J
	goto e
j:
	aK = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aK
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(T)
	W = V
	X = aK
	goto s
aa:
	if T != 95 {
		V = I
		goto j
	}
	aC = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aC
	bv = 32
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bv)
	W = I
	X = aC
	goto s
r:
	aI = p + 2
	switch aE - 10 {
	case 0:
		J = i
		K = aI
		goto t
	default:
		V = U
		goto j
	case 3:
	}
	if aD == 10 {
		goto ab
	}
	aJ = aI
ac:
	J = i
	K = aJ
	goto t
ab:
	aJ = U
	goto ac
S:
	aN = base.B2i32(uint32(aM) <= 23)
	goto T
d:
	aP = 6
	Z = x << (uint(aP) % 32)
	aQ = Z | z&255
	aR = y + aP
	if aR != 24 {
		g = k
		n = aQ
		t = aR
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = k + 1
	by = int32(uint32(Z) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(by)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+572))
	bz = int32(uint32(Z) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bz)
	aS = aa + 2
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aS
	*(*uint8)(unsafe.Add(a, uint32(aa)+1)) = uint8(aQ)
	aT = 0
	g = aS
	n = aT
	t = aT
	goto f
U:
	z = l - 71
	goto d
V:
	z = l + 4
	goto d
W:
	z = 63
	goto d
Y:
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = g + aV
	bC = int32(uint32(n) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bC)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+572))
	bD = int32(uint32(n) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(bD)
	A = aW + aV
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = g + 1
	bA = int32(uint32(n) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(b)+572))
	A = bB
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 32
	bL = *(*int32)(unsafe.Add(a, uint32(r)+36))
	m.T0[bL].(func(*base.Module, int32, int32, int32, int32))(m, b+48, 1, b+12, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto H
M:
	ad = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	if uint32(c) <= uint32(ad) {
		goto ad
	}
	N = q + 2
	a1 = at + 15 - q
ae:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(N-1))))
	a2 = bT - 9
	if 23 < uint32(a2) {
		goto u
	}
	if int32(1)<<(uint(a2)%32)&8388627 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	a3 = 1
	a4 = a1 - a3
	if a4 != 0 {
		N = N + a3
		a1 = a4
		goto ae
	}
	d = c
	f = C
	goto b
ad:
	d = ad
	f = C
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 32
	bU = *(*int32)(unsafe.Add(a, uint32(r)+36))
	m.T0[bU].(func(*base.Module, int32, int32, int32, int32))(m, b+48, 1, b+12, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = bW
	f = C
	goto b
af:
	d = P
	f = af
	goto b
p:
	goto af
B:
	bd = 6
	goto C
}
func Fn5223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, bC, e, bD, bE, c, bF, bG, bH, bI, bJ, bK, am, bL, b, G int32
	var an, bM, H, bN, bO, ao, ap, bP, f, bQ, s, I, aq, ar, as, bR int32
	var at, au, av, aw, ax, ay, az, bS, bT, d, o, aA, aB, aC, J, K int32
	var aD, bU, aE, bV, aF, L, aG, N, bW, O, aH, aI, P, Q, aJ, bX int32
	var aK, bY, aL, R, aM, S, bZ, aN, y, aO, T, U, aP, b0, aQ, b1 int32
	var aR, V, aS, W, b2, aT, b3, b4, aU, aV, b5, aW, b6, b7, z, b8 int32
	var b9, X, aX, aY, ca, cb, t, aZ, a0, a1, cc, Y, a2, u, cd, ce int32
	var cf, cg, j, ch, a3, ci, a4, cj, a5, ck, a6, Z, aa, a7, cl, a8 int32
	var cm, a9, ab, ba, ac, cn, co, cp, v, cq, cr, cs, ct, k, cu, bb int32
	var cv, bc, cw, cx, cy, cz, bd, be, cA, bf, cB, cC, ad, ae, bg, cD int32
	var bh, n, bi, cE, cF, A, bj, bk, cG, B, cH, cI, w, cJ, cK, cL int32
	var cM, l, cN, bl, cO, bm, cP, bn, cQ, bo, cR, cS, cT, cU, cV, g int32
	var h, cW, cX, af, p, C, cY, bp, cZ, bq, c0, c1, c2, br, ag, c3 int32
	var c4, c5, c6, bs, c7, c8, c9, D, da, bt, bu, ah, q, ai, x, bv int32
	var aj, bw, bx, E, F, by, bz, db, dc, dd, ak, de, df, r, dg, dh int32
	var bA, di, al, dj, bB, dk int32
	_, _ = bG, c8
	i = 0
	bC = m.G0
	e = bC - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bD == 8 {
		goto z
	}
A:
	bF = *(*int32)(unsafe.Add(a, _consts[11]))
	bG = Fn9987(m, bF, 8413250, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = e + 16
	return
C:
	am = 4
	bL = m.G0
	b = bL - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(G-am) <= 4294967292 {
		goto D
	}
	H = l0 + 48
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bN == 6 {
		goto E
	}
	ao = 1
	ap = Fn9547(m, H, ao)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if ap != 0 {
		f = ap
		goto j
	}
	at = ao
	au = H
	av = 4
F:
	aw = 9
	ax = av
	ay = at
	az = au
G:
	Fn9530(m, aw, ay, 0, ax, az)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	af = -1
k:
	m.G0 = b + 32
	if af == -1 {
		goto H
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if cY&2 != 0 {
		goto I
	}
	c3 = Fn5451(m, c, C, p)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if 0 <= c3 {
		goto l
	}
	Fn9443(m, C)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	bI = Fn5550(m, c)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if 0 <= bI {
		goto C
	}
	Fn5017(m, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto B
z:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(bE-8)))
	if c != 0 {
		goto J
	}
	goto A
a:
	return
d:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aA == 9 {
		goto K
	}
	O = aA
L:
	if O == 7 {
		goto M
	}
	aN = O
N:
	if aN != 3 {
		goto g
	}
	y = f + 16
	aO = 9029883
	if y == aO {
		goto O
	}
	T = y
	U = aO
	aP = 3
P:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[12]))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[12]))))
	if aQ == aR {
		goto Q
	}
	W = aQ - aR
m:
	if W == 0 {
		goto R
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ck != 3 {
		goto g
	}
	a6 = 9029249
	if y == a6 {
		goto S
	}
	Z = y
	aa = a6
	a7 = 3
T:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[12]))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[12]))))
	if a8 == a9 {
		goto U
	}
	ac = a8 - a9
n:
	if ac != 0 {
		goto g
	}
	if o == 0 {
		goto o
	}
	if d == 0 {
		goto o
	}
	Fn5445(m, b+16, 3, 9099356, 6)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn5446(m, b+16, 9029249, 3)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cp == 6 {
		goto V
	}
	cs = Fn11655(m, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	k = cs
p:
	Fn5484(m, b+16, k)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bb&64 != 0 {
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	bc = cv - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto h
	}
	if bb&128 != 0 {
		goto W
	}
	Fn9443(m, k)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
h:
	Fn5484(m, b+16, o)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
X:
	g = 0
	h = 3820
c:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = h
	cW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(e+am))) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	af = g
	goto k
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	d = s
	o = bT
	goto d
D:
	an = 1
	Fn9529(m, an, 3)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aw = an
	ax = i
	ay = i
	az = i
	goto G
j:
	if G == 1 {
		d = i
		o = i
		goto d
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bQ != 1 {
		goto Z
	}
	s = 0
aa:
	if G != 3 {
		d = s
		o = i
		goto d
	}
	I = l0 + 80
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aq == 6 {
		goto Y
	}
	if aq == 1 {
		d = s
		o = i
		goto d
	}
	ar = 3
	as = Fn9547(m, I, ar)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if as != 0 {
		d = s
		o = as
		goto d
	}
	at = ar
	au = I
	av = 5
	goto F
E:
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	f = bO
	goto j
Z:
	s = l0 - -64
	goto aa
q:
	g = -1
	h = 4159
	goto c
r:
	Fn5445(m, b+16, 1, 9099356, 6)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn5484(m, b+16, f)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto X
K:
	aB = f + 16
	aC = 9030833
	if aB == aC {
		goto ab
	}
	J = aB
	K = aC
	aD = 9
ac:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[12]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[12]))))
	if aE == aF {
		goto ad
	}
	N = aE - aF
s:
	if N == 0 {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	O = bW
	goto L
ab:
	N = 0
	goto s
ae:
	N = 0
	goto s
ad:
	L = 1
	aG = aD - L
	if aG != 0 {
		J = J + L
		K = K + L
		aD = aG
		goto ac
	}
	goto ae
af:
	bo = 0
	Fn8929(m, bo, 2, 8539385, bo)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	g = -1
	h = ad
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 16
	Fn8929(m, 0, 2, 9264479, b)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	af = -1
	goto k
M:
	aH = f + 16
	aI = 9105604
	if aH == aI {
		goto ag
	}
	P = aH
	Q = aI
	aJ = 7
ah:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[12]))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[12]))))
	if aK == aL {
		goto ai
	}
	S = aK - aL
t:
	if S == 0 {
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = bZ
	goto N
ag:
	S = 0
	goto t
aj:
	S = 0
	goto t
ai:
	R = 1
	aM = aJ - R
	if aM != 0 {
		P = P + R
		Q = Q + R
		aJ = aM
		goto ah
	}
	goto aj
O:
	W = 0
	goto m
ak:
	W = 0
	goto m
Q:
	V = 1
	aS = aP - V
	if aS != 0 {
		T = T + V
		U = U + V
		aP = aS
		goto P
	}
	goto ak
R:
	if d == 0 {
		goto al
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch b2 - 6 {
	case 0:
		aW = 2
		goto u
	case 1:
		goto am
	default:
	}
al:
	aT = 0
	Fn8929(m, aT, 2, 9029835, aT)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto q
u:
	Fn5445(m, b+16, aW, 9099356, 6)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn5446(m, b+16, 9029883, 3)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if b8 == 6 {
		goto an
	}
	X = 0
	aX = 4159
	aY = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if aY == X {
		g = X
		h = aX
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(z)+16))
	t = cb
	aZ = aY
ao:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(t+8))))
	switch a0 {
	case 0:
		goto e
	default:
		Y = t
		a2 = a0
	case 10:
		goto ap
	}
aq:
	if a2&255 == 6 {
		goto ar
	}
	cf = Fn11655(m, Y)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	j = cf
v:
	Fn5484(m, b+16, j)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a3&64 != 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(j)))
	a4 = ci - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto e
	}
	if a3&128 != 0 {
		goto as
	}
	Fn9443(m, j)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
e:
	a5 = aZ - 1
	if a5 != 0 {
		t = t + (ca<<1&8 ^ 24)
		aZ = a5
		goto ao
	}
	g = X
	h = aX
	goto c
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+24))
	if aU != 0 {
		aW = aU + 1
		goto u
	}
	aV = 0
	Fn8929(m, aV, 2, 9029794, aV)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto q
an:
	Fn5484(m, b+16, z)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	g = 0
	h = 4159
	goto c
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	Y = a1 + 8
	a2 = cc
	goto aq
ar:
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if cd&64 != 0 {
		j = u
		goto v
	}
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ce + 1
	j = u
	goto v
as:
	Fn28045(m, j)
	a = m.M
	goto e
S:
	ac = 0
	goto n
at:
	ac = 0
	goto n
U:
	ab = 1
	ba = a7 - ab
	if ba != 0 {
		Z = Z + ab
		aa = aa + ab
		a7 = ba
		goto T
	}
	goto at
o:
	if d == 0 {
		goto w
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cy != 7 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(cz)+24))
	if bd != 0 {
		goto au
	}
w:
	be = 0
	Fn8929(m, be, 2, 8539264, be)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	g = -1
	h = 3820
	goto c
V:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cq&64 != 0 {
		k = v
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = cr + 1
	k = v
	goto p
W:
	Fn28045(m, k)
	a = m.M
	goto h
au:
	bf = 1
	Fn5445(m, b+16, bd<<(uint(bf)%32)|bf, 9099356, 6)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn5446(m, b+16, 9029249, 3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ad = 3820
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if bg == 0 {
		goto av
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	bh = 0
	n = cD
	bi = bg
aw:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if cE&4 != 0 {
		goto ax
	}
	cF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	A = cF
	bj = n + 24
ay:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bk == 0 {
		goto f
	}
	if A == 0 {
		goto af
	}
	if bk == 10 {
		goto az
	}
	B = n
aA:
	Fn5484(m, b+16, A)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if cI == 6 {
		goto aB
	}
	cL = Fn11655(m, B)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	l = cL
x:
	Fn5484(m, b+16, l)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bl&64 != 0 {
		goto f
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = cO - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto f
	}
	if bl&128 != 0 {
		goto aC
	}
	Fn9443(m, l)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
f:
	bn = bi - 1
	if bn != 0 {
		bh = A
		n = bj
		bi = bn
		goto aw
	}
	g = 0
	h = ad
	goto c
av:
	g = 0
	h = ad
	goto c
ax:
	A = bh
	bj = n + 16
	goto ay
az:
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	B = cG + 8
	goto aA
aB:
	w = *(*int32)(unsafe.Add(a, uint32(B)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cJ&64 != 0 {
		l = w
		goto x
	}
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = cK + 1
	l = w
	goto x
aC:
	Fn28045(m, l)
	a = m.M
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	Fn9443(m, C)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if bs == 0 {
		goto aD
	}
	if bs&2 != 0 {
		goto y
	}
	D = Fn5463(m, c, e+12)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if D != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if bp != 0 {
		goto aG
	}
aH:
	Fn11750(m, c+136, p)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	br = c1
	ag = c2
aI:
	if p != 0 {
		goto aJ
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = p + ag
	goto l
aG:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(p) < uint32(cZ-bq) {
		br = bp
		ag = bq
		goto aI
	}
	goto aH
aJ:
	base.MemoryCopy(m, br+ag, C, p)
	goto aK
aD:
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c8 = Fn5490(m, l0, l1, c, 0, c7)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto b
y:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = Fn5554(m, c)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(ak))) = 3856
	df = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(ak)+4)) = uint8(df)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if dg != 10 {
		goto aL
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	if bB&65280 == 0 {
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = dk + 1
	goto b
aE:
	bt = 9123169
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bu == 0 {
		goto aM
	}
	ah = D + 1
	q = bt
	ai = 6
	x = bu
aN:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if x != bv {
		E = q
		F = x
		goto i
	}
	if bv == 0 {
		E = q
		F = x
		goto i
	}
	if ai == 0 {
		E = q
		F = x
		goto i
	}
	aj = 1
	bw = q + aj
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bx != 0 {
		ah = ah + aj
		q = bw
		ai = ai - aj
		x = bx
		goto aN
	}
	E = bw
	F = 0
i:
	by = E
	bz = F
aO:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	Fn9443(m, D)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if bz-db == 0 {
		goto y
	}
	goto aF
aM:
	by = bt
	bz = 0
	goto aO
aL:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dh
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if bA&65280 == 0 {
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = di + 1
	goto b
}
func Fn5571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a8, b, f, a9, J, g, K, Z, L, d, h, aa, ab, x, ac, ad int32
	var j, k, y, ae, af, N, l, O, z, ag, P, ah, ai, C, D, aj int32
	var ak, ba, E, bb, bc, bd, be, bf, bg, bh, bi, c, al, bj, bk, bl int32
	var bm, bn, bo, bp, am, an, bq, br, bs, ao, bt, ap, bu, bv, e, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, Q, bF, aq, n, A, bG, bH, ar int32
	var as, at, bI, R, bJ, bK, au, bL, av, bM, bN, aw, bO, bP, bQ, ax int32
	var bR, bS, bT, bU, o, ay, bV, az, bW, p, aA, bX, aB, bY, q, aC int32
	var bZ, aD, b0, r, aE, b1, aF, S, b2, aG, aH, aI, b3, b4, b5, T int32
	var b6, aJ, aK, aL, b7, aM, aN, b8, i, b9, aO, ca, aP, cb, cc, U int32
	var B, cd, aQ, aR, V, s, W, t, X, ce, cf, Y, aS, aT, aU, F int32
	var G, cg, ch, ci, aV, cj, ck, cl, cm, cn, aW, H, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, u, aX, cx, aY, cy, v, aZ, cz, a0, cA, w int32
	var a1, cB, a2, cC, cD, cE, I, a3, cF, cG, a4, a5 int32
	var a6, cH, a7, cI float64
	_ = bq
	a8 = m.G0
	b = a8 - 144
	m.G0 = b
	f = Fn9498(m, 1, 28)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	J = l1 + 16
	g = Fn28022(m, J)
	a = m.M
	if 0 < g {
		goto r
	}
s:
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cF != 0 {
		a4 = f
		a5 = 0
		goto t
	}
b:
	Fn5572(m, f)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	a4 = 0
	a5 = -1
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = a4
	m.G0 = b + 144
	return a5
a:
	return 0
r:
	K = 0
u:
	Z = K + 1
	if Z < g {
		goto v
	}
	L = Z
w:
	d = K
x:
	h = d + J
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(base.I32_extend8_s(aa)-9) < 5 {
		goto p
	}
	switch aa&255 - 32 {
	case 0, 12:
		goto p
	default:
	}
	if g <= d {
		goto y
	}
	x = d
z:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x+J))))
	if uint32(base.I32_extend8_s(ac)-9) < 5 {
		j = x
		goto q
	}
	switch ac&255 - 32 {
	case 0, 12:
		j = x
		goto q
	default:
	}
	ad = x + 1
	if g != ad {
		x = ad
		goto z
	}
	j = g
q:
	if j <= d {
		I = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4680673776000565248
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	y = j - d
	ae = 9158301
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if af == 0 {
		goto A
	}
	N = h + 1
	l = ae
	O = 4
	z = af
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z != ag {
		C = l
		D = z
		goto j
	}
	if ag == 0 {
		C = l
		D = z
		goto j
	}
	if O == 0 {
		C = l
		D = z
		goto j
	}
	P = 1
	ah = l + P
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ai != 0 {
		N = N + P
		l = ah
		O = O - P
		z = ai
		goto B
	}
	C = ah
	D = 0
j:
	aj = C
	ak = D
C:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ak-ba == 0 {
		goto D
	}
	bh = Fn7987(m, h, y)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = bh
E:
	if c == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bm == 0 {
		goto k
	}
	bn = Fn11261(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	am = bp + 16
	an = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if an != 0 {
		goto G
	}
	ao = Fn9499(m, am)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ao
	ap = ao
H:
	bu = *(*int32)(unsafe.Add(a, _consts[13]))
	m.T0[bu].(func(*base.Module, int32, int32, int32))(m, 3, ap, b+128)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn5566(m, e, 8478745, 6, b+108)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn5563(m, e, 8460120, 10, b+84)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn5566(m, e, 8802309, 8, b+80)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn5562(m, e, 8437768, 7, b+96)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn5562(m, e, 8437456, 12, b+88)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn5566(m, e, 8716035, 14, b+76)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn5564(m, e, 8893469, 13, b+72)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn5564(m, e, 8417391, 6, b+68)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn5568(m, e, 8734635, 4, b - -64, b+60)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Q = Fn11258(m, e, 8702188, 6)
	a = m.M
	if Q == 0 {
		goto I
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if bF == 7 {
		goto J
	}
	aq = 0
K:
	n = aq
L:
	if n == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if bG != 10 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)+8))
	at = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	bI = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	if at&65280 == 0 {
		goto l
	}
	R = as
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bJ + 1
l:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+137)))
	if bK == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bL = *(*int32)(unsafe.Add(a, uint32(au)))
	av = bL - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	if av != 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn11804(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
k:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aw == 0 {
		goto O
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bQ <= 0 {
		goto m
	}
P:
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_le(a6, float64(0)) == 0 {
		goto Q
	}
m:
	ax = Fn9500(m, h, y)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn8929(m, 0, 2, 9258307, b+16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn9443(m, ax)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn7985(m, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ay&64 != 0 {
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)))
	az = bV - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto e
	}
	if ay&128 != 0 {
		goto R
	}
	Fn9443(m, o)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if p == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aA&64 != 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = bX - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto f
	}
	if aA&128 != 0 {
		goto S
	}
	Fn9443(m, p)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aC&64 != 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	aD = bZ - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto g
	}
	if aC&128 != 0 {
		goto T
	}
	Fn9443(m, q)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aE&64 != 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)))
	aF = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aF
	if aF != 0 {
		goto b
	}
	if aE&128 == 0 {
		goto U
	}
	Fn28045(m, r)
	a = m.M
	goto b
v:
	L = g
	goto w
d:
	a3 = I + 1
	if a3 < g {
		K = a3
		goto u
	}
	goto s
p:
	ab = d + 1
	if L != ab {
		d = ab
		goto x
	}
	I = L
	goto d
y:
	I = d
	goto d
A:
	aj = ae
	ak = 0
	goto C
D:
	E = Fn9500(m, h, y)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(E)+4)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	be = Fn7987(m, E, y)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn9443(m, E)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c = be
	goto E
F:
	al = Fn9500(m, h, y)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn8929(m, 0, 2, 9258307, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn9443(m, al)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an + 16
	bq = Fn11852(m, b+56, 0, 8563321, b+48)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ap = bs
	goto H
I:
	n = 0
	goto L
J:
	aq = Q
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	bH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	if ar&65280 != 0 {
		R = A
		goto N
	}
	goto l
c:
	Fn7985(m, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	I = j
	goto d
V:
	Fn9443(m, w)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto c
U:
	Fn9443(m, r)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
Q:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != 0 {
		goto W
	}
	T = aw + 16
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	b6 = Fn28022(m, T)
	a = m.M
	aJ = T
	aK = b6
	aL = 0
	a7 = a6
X:
	cI = *(*float64)(unsafe.Add(a, uint32(b)+88))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aM != 0 {
		goto Y
	}
	aN = 0
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = Fn5549(m, aJ, aK, aL, a7, cI, b7, aN, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if 0 <= aO {
		goto aa
	}
ab:
	ca = *(*int32)(unsafe.Add(a, _consts[16]))
	aP = Fn11258(m, ca, 8667623, 25)
	a = m.M
	if aP != 0 {
		goto ac
	}
	U = 0
ad:
	if U != 0 {
		goto ae
	}
	B = 0
af:
	if B == 0 {
		goto n
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cd == 0 {
		goto n
	}
	aQ = 8818017
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aR != 0 {
		goto ag
	}
	aU = aQ
ah:
	F = aU
	G = 0
o:
	cg = Fn27873(m, G)
	a = m.M
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ci = Fn27873(m, ch)
	a = m.M
	if cg-ci == 0 {
		goto n
	}
	aV = 0
	Fn8929(m, aV, 8, 8761216, aV)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = 0
	ck = Fn11418(m, 8714311, 31)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+100)) = ck
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if cm == 7 {
		goto ai
	}
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	H = Fn9498(m, 1, 12)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	cp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aW + cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5441(m, i, cs, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if S != 0 {
		goto ak
	}
al:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aX&64 != 0 {
		goto h
	}
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	aY = cx - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto h
	}
	if aX&128 != 0 {
		goto am
	}
	Fn9443(m, u)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aZ&64 != 0 {
		goto i
	}
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	a0 = cz - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto i
	}
	if aZ&128 != 0 {
		goto an
	}
	Fn9443(m, v)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if a1&64 != 0 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	a2 = cB - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto c
	}
	if a1&128 == 0 {
		goto V
	}
	Fn28045(m, w)
	a = m.M
	goto c
O:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bO == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < bP {
		goto P
	}
	goto m
R:
	Fn28045(m, o)
	a = m.M
	goto e
S:
	Fn28045(m, p)
	a = m.M
	goto f
T:
	Fn28045(m, q)
	a = m.M
	goto g
W:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + aH
	if aG != 0 {
		goto ao
	}
	aI = 8630524
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	b3 = Fn11852(m, b+56, 0, 8562147, b+32)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+96))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJ = b5
	aK = b3
	aL = b2
	a7 = cH
	goto X
ao:
	aI = aG + aH
	goto ap
Y:
	aN = aM + 16
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = aO
	goto ab
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(aP)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+20))
	U = cc
	goto ad
ae:
	B = U + 16
	goto af
ag:
	V = B + 1
	s = aQ
	W = 3
	t = aR
aq:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if X == 0 {
		F = s
		G = t
		goto o
	}
	if W == 0 {
		F = s
		G = t
		goto o
	}
	if t != X {
		goto ar
	}
as:
	Y = 1
	aS = s + Y
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aT != 0 {
		V = V + Y
		s = aS
		W = W - Y
		t = aT
		goto aq
	}
	aU = aS
	goto ah
ar:
	ce = Fn27873(m, t)
	a = m.M
	cf = Fn27873(m, X)
	a = m.M
	if ce != cf {
		F = s
		G = t
		goto o
	}
	goto as
ai:
	Fn5548(m, i, b+112)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto aj
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9443(m, cv)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto al
am:
	Fn28045(m, u)
	a = m.M
	goto h
an:
	Fn28045(m, v)
	a = m.M
	goto i
}
func Fn7362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dc, f, e, dd, de, n, df, S, bf, bg, bh, T, U, bi, dg, bj int32
	var dh, bk, V, bl, W, bm, di, X, Y, bn, bo, Z, aa, bp, dj, bq int32
	var dk, br, ab, bs, ac, bt, dl, ad, ae, bu, bv, af, ag, bw, dm, bx int32
	var dn, by, ah, bz, ai, bA, do, aj, ak, bB, bC, al, am, bD, dp, bE int32
	var dq, bF, an, bG, ao, bH, dr, ap, aq, bI, bJ, ar, as, bK, ds, bL int32
	var dt, bM, at, bN, au, bO, du, av, aw, bP, bQ, ax, ay, bR, dv, bS int32
	var dw, bT, az, bU, aA, bV, dx, aB, bW, bX, bY, aC, aD, bZ, dy, b0 int32
	var dz, b1, aE, b2, aF, dA, d, b3, dB, t, aG, b4, dC, dD, aH, aI int32
	var dE, b5, aJ, b6, B, C, dF, b7, dG, dH, b8, aK, b9, aL, D, u int32
	var dI, dJ, dK, dL, dM, dN, dO, E, dP, dQ, aM, o, ca, dR, dS, dT int32
	var dU, p, dV, cb, dW, dX, cc, dY, dZ, d0, d1, d2, b, g, d3, d4 int32
	var d5, q, cd, d6, ce, d7, d8, d9, ea, eb, F, cf, aN, v, cg, ch int32
	var G, ci, cj, aO, ck, H, I, cl, i, w, cm, cn, co, cp, h, x int32
	var cq, cr, cs, J, y, ct, cu, cv, cw, ec, ed, K, ee, cx, k, aP int32
	var ef, cy, cz, cA, aQ, aR, cB, eg, cC, eh, cD, aS, cE, aT, ei, L int32
	var ej, ek, r, el, cF, aU, em, en, cG, c, N, cH, aV, cI, aW, aX int32
	var eo, ep, cJ, cK, eq, aY, cL, er, es, aZ, a0, et, cM, a1, cN, O int32
	var P, eu, cO, ev, ew, cP, a2, cQ, a3, Q, z, ex, ey, A, cR, ez int32
	var eA, eB, eC, cS, j, cT, eD, eE, eF, eG, R, eH, eI, a4, eJ, a5 int32
	var eK, eL, a6, cU, l, eM, cV, cW, cX, a7, a8, cY, eN, cZ, eO, c0 int32
	var a9, c1, ba, eP, eQ, c2, eR, c3, eS, c4, bb, c5, eT, eU, s, c6 int32
	var eV, c7, eW, eX, bc, c8, eY, eZ, e0, e1, bd, e2, be, c9, da, e3 int32
	var db int32
	_, _, _, _, _, _ = dC, dP, d4, ej, er, eH
	dc = m.G0
	f = dc - 48
	m.G0 = f
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	n = de & 128
	switch l3 - 1 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
b:
	m.G0 = f + 48
	return
g:
	ee = *(*int32)(unsafe.Add(a, _consts[17]))
	cx = *(*int32)(unsafe.Add(a, uint32(ee)+264))
	k = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	ef = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if k == ef {
		goto I
	}
	L = aP
J:
	ej = base.B2i32(n != 0)
	ek = m.G0
	r = ek - 16
	m.G0 = r
	el = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cF = el & -8
	aU = cF + 24
	if 32769 <= uint32(aU) {
		goto K
	}
	cG = r - (cF+39)&-16
	m.G0 = cG
	c = cG
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	cH = 16
	aV = c + cH
	cI = L + cH
	if N != 0 {
		goto M
	}
N:
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(aV+N))) = uint8(eq)
	aY = l4 + 12
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cL == 0 {
		goto O
	}
	aZ = cL
P:
	a0 = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	et = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(a0+(et|aZ)<<2)))
	if cM == -1 {
		goto Q
	}
	a1 = cM + a0
	cN = *(*int32)(unsafe.Add(a, uint32(a1)+20))
	if cN == c {
		a3 = a1
		goto n
	}
	O = a1
	P = cN
R:
	eu = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if eu != aZ {
		goto h
	}
	if P == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cO != ev {
		goto h
	}
	ew = Fn28009(m, P+16, c+16, cO)
	a = m.M
	if ew == 0 {
		a3 = O
		goto n
	}
h:
	cP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if cP == -1 {
		goto S
	}
	a2 = cP + a0
	cQ = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if cQ != c {
		O = a2
		P = cQ
		goto R
	}
	a3 = a2
n:
	Q = a3
o:
	if Q != 0 {
		goto T
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cR = A&-8 + 24
	if n != 0 {
		goto U
	}
	eB = Fn9490(m, cR)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cS = 22
	j = eB
V:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	cT = j + 16
	if A != 0 {
		goto W
	}
X:
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(cT+A))) = uint8(eD)
	if n != 0 {
		goto Y
	}
	R = j
Z:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	eH = Fn11292(m, aY, R, r)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	a4 = R
p:
	if 32769 <= uint32(aU) {
		goto aa
	}
ab:
	m.G0 = r + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if a5 == eK {
		goto ac
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	be = a5
	c9 = eL
ad:
	da = be + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = da
	e3 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(e3)+12)) = da
	db = c9 + be<<3
	*(*int32)(unsafe.Add(a, uint32(db)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(db))) = a4
	goto b
c:
	ed = *(*int32)(unsafe.Add(a, _consts[18]))
	K = ed
	goto g
i:
	ec = *(*int32)(unsafe.Add(a, _consts[19]))
	K = ec
	goto g
H:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if 65536 <= uint32(ca) {
		goto ae
	}
	if n != 0 {
		goto af
	}
	d1 = Fn9465(m)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	b = o
	g = d1
ag:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = g
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = g
	d4 = Fn11293(m, d3, b, f+32)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if q == 0 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cd&64 != 0 {
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	ce = d6 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ce
	if ce != 0 {
		goto d
	}
	if cd&128 != 0 {
		goto ah
	}
	Fn9443(m, q)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
d:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if d8&64 == 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = b
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ea&64 == 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	F = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cf
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aN != 0 {
		goto am
	}
	aO = F
an:
	*(*uint8)(unsafe.Add(a, uint32(g)+31)) = uint8(aO)
	ck = 16
	H = aO & 255
	I = F
ao:
	cl = g + ck + I<<1
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) <= uint32(H) {
		h = H
		goto q
	}
	w = H
ap:
	cm = b + w
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm+16))))
	if cn == 42 {
		goto e
	}
	if cn == 63 {
		goto e
	}
	if uint32(i) <= uint32(w+1) {
		goto e
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cm+17))))
	if co == 63 {
		goto e
	}
	if co != 42 {
		h = w
		goto q
	}
e:
	cp = w + 1
	if i != cp {
		w = cp
		goto ap
	}
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(i)
	cs = i
aq:
	J = cs
	y = i
j:
	ct = 255
	cu = y - J&65535
	if uint32(ct) <= uint32(cu) {
		goto ar
	}
	cv = cu
as:
	*(*uint8)(unsafe.Add(a, uint32(I+(g+26)))) = uint8(cv)
	cw = I + 1
	if cw != 5 {
		H = y
		I = cw
		goto ao
	}
	goto b
G:
	if l1 == 0 {
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if df == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bf == 2 {
		goto at
	}
	X = bf
	Y = S
au:
	if X == 3 {
		goto av
	}
	ad = X
	ae = Y
aw:
	if ad == 4 {
		goto ax
	}
	aj = ad
	ak = ae
ay:
	if aj == 2 {
		goto az
	}
	ap = aj
	aq = ak
aA:
	if ap == 3 {
		goto aB
	}
	av = ap
	aw = aq
aC:
	if av == 4 {
		goto aD
	}
	aB = aw
	bW = av
aE:
	if bW == 5 {
		goto aF
	}
	d = aB
aG:
	b3 = 0
	dB = m.G0
	t = dB - 16
	m.G0 = t
	aG = l4 + 12
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b4 == b3 {
		goto aH
	}
	aH = b4
aI:
	aI = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(aI+(dE|aH)<<2)))
	if b5 == -1 {
		goto aJ
	}
	aJ = b5 + aI
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if b6 == d {
		aL = aJ
		goto r
	}
	B = aJ
	C = b6
aK:
	dF = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if dF != aH {
		goto k
	}
	if C == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b7 != dG {
		goto k
	}
	dH = Fn28009(m, C+16, d+16, b7)
	a = m.M
	if dH == 0 {
		aL = B
		goto r
	}
k:
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if b8 == -1 {
		goto aL
	}
	aK = b8 + aI
	b9 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if b9 != d {
		B = aK
		C = b9
		goto aK
	}
	aL = aK
r:
	D = aL
s:
	if D != 0 {
		goto aM
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if dK&64 == 0 {
		goto aN
	}
aO:
	if n != b3 {
		goto aP
	}
	E = d
aQ:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	dP = Fn11292(m, aG, E, t)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	aM = E
t:
	m.G0 = t + 16
	K = aM
	goto g
at:
	bg = S + 16
	bh = 8673838
	if bg == bh {
		goto aR
	}
	T = bg
	U = bh
	bi = 2
aS:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[12]))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[12]))))
	if bj == bk {
		goto aT
	}
	W = bj - bk
u:
	if W == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	X = di
	Y = bm
	goto au
aR:
	W = 0
	goto u
aU:
	W = 0
	goto u
aT:
	V = 1
	bl = bi - V
	if bl != 0 {
		T = T + V
		U = U + V
		bi = bl
		goto aS
	}
	goto aU
av:
	bn = Y + 16
	bo = 8537989
	if bn == bo {
		goto aV
	}
	Z = bn
	aa = bo
	bp = 3
aW:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[12]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[12]))))
	if bq == br {
		goto aX
	}
	ac = bq - br
v:
	if ac == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ad = dl
	ae = bt
	goto aw
aV:
	ac = 0
	goto v
aY:
	ac = 0
	goto v
aX:
	ab = 1
	bs = bp - ab
	if bs != 0 {
		Z = Z + ab
		aa = aa + ab
		bp = bs
		goto aW
	}
	goto aY
ax:
	bu = ae + 16
	bv = 8780740
	if bu == bv {
		goto aZ
	}
	af = bu
	ag = bv
	bw = 4
a0:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[12]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[12]))))
	if bx == by {
		goto a1
	}
	ai = bx - by
w:
	if ai == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aj = do
	ak = bA
	goto ay
aZ:
	ai = 0
	goto w
a2:
	ai = 0
	goto w
a1:
	ah = 1
	bz = bw - ah
	if bz != 0 {
		af = af + ah
		ag = ag + ah
		bw = bz
		goto a0
	}
	goto a2
az:
	bB = ak + 16
	bC = 8634369
	if bB == bC {
		goto a3
	}
	al = bB
	am = bC
	bD = 2
a4:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[12]))))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[12]))))
	if bE == bF {
		goto a5
	}
	ao = bE - bF
x:
	if ao == 0 {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ap = dr
	aq = bH
	goto aA
a3:
	ao = 0
	goto x
a6:
	ao = 0
	goto x
a5:
	an = 1
	bG = bD - an
	if bG != 0 {
		al = al + an
		am = am + an
		bD = bG
		goto a4
	}
	goto a6
aB:
	bI = aq + 16
	bJ = 8771463
	if bI == bJ {
		goto a7
	}
	ar = bI
	as = bJ
	bK = 3
a8:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+uint32(_consts[12]))))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[12]))))
	if bL == bM {
		goto a9
	}
	au = bL - bM
y:
	if au == 0 {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)))
	du = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	av = du
	aw = bO
	goto aC
a7:
	au = 0
	goto y
ba:
	au = 0
	goto y
a9:
	at = 1
	bN = bK - at
	if bN != 0 {
		ar = ar + at
		as = as + at
		bK = bN
		goto a8
	}
	goto ba
aD:
	bP = aw + 16
	bQ = 8818017
	if bP == bQ {
		goto bb
	}
	ax = bP
	ay = bQ
	bR = 4
bc:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[12]))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+uint32(_consts[12]))))
	if bS == bT {
		goto bd
	}
	aA = bS - bT
z:
	if aA == 0 {
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	dx = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aB = bV
	bW = dx
	goto aE
bb:
	aA = 0
	goto z
be:
	aA = 0
	goto z
bd:
	az = 1
	bU = bR - az
	if bU != 0 {
		ax = ax + az
		ay = ay + az
		bR = bU
		goto bc
	}
	goto be
aF:
	bX = aB + 16
	bY = 8800673
	if bX == bY {
		goto bf
	}
	aC = bX
	aD = bY
	bZ = 5
bg:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+uint32(_consts[12]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+uint32(_consts[12]))))
	if b0 == b1 {
		goto bh
	}
	aF = b0 - b1
A:
	if aF == 0 {
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = dA
	goto aG
bf:
	aF = 0
	goto A
bi:
	aF = 0
	goto A
bh:
	aE = 1
	b2 = bZ - aE
	if b2 != 0 {
		aC = aC + aE
		aD = aD + aE
		bZ = b2
		goto bg
	}
	goto bi
aH:
	dC = Fn11774(m, d)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = dD
	goto aI
aJ:
	D = 0
	goto s
aL:
	D = 0
	goto s
aM:
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if dI&64 != 0 {
		aM = u
		goto t
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = dJ + 1
	aM = u
	goto t
aN:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = dL + 1
	goto aO
aP:
	dM = *(*int32)(unsafe.Add(a, _consts[20]))
	dN = m.T0[dM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	dO = m.ExcPending
	if dO == 0 {
		E = dN
		goto aQ
	}
a:
	return
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ca
	Fn8929(m, 0, 2, 8876798, f+16)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
af:
	dS = *(*int32)(unsafe.Add(a, _consts[20]))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if dT&64 == 0 {
		goto bj
	}
bk:
	p = m.T0[dS].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cb&64 != 0 {
		goto bl
	}
	dX = *(*int32)(unsafe.Add(a, uint32(p)))
	cc = dX - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc != 0 {
		goto l
	}
	if cb&128 != 0 {
		goto bm
	}
	Fn9443(m, p)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
l:
	dZ = Fn9441(m, 32)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	b = p
	g = dZ
	goto ag
bj:
	dU = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = dU + 1
	goto bk
bl:
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(dW)
	goto l
bm:
	Fn28045(m, p)
	a = m.M
	goto l
ah:
	Fn28045(m, q)
	a = m.M
	goto d
ai:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d9 + 1
	goto aj
ak:
	eb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = eb + 1
	goto al
am:
	v = F
bn:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(v+(b+16)))))
	if cg == 42 {
		G = v
		goto B
	}
	if cg == 63 {
		G = v
		goto B
	}
	ch = v + 1
	if aN != ch {
		v = ch
		goto bn
	}
	G = aN
B:
	ci = 255
	if uint32(ci) <= uint32(G) {
		goto bo
	}
	cj = G
bp:
	aO = cj
	goto an
bo:
	cj = ci
	goto bp
q:
	*(*uint16)(unsafe.Add(a, uint32(cl))) = uint16(h)
	if uint32(i) <= uint32(h) {
		J = h
		y = h
		goto j
	}
	x = h
bq:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(x+(b+ck)))))
	if cq == 42 {
		J = h
		y = x
		goto j
	}
	if cq == 63 {
		J = h
		y = x
		goto j
	}
	cr = x + 1
	if i != cr {
		x = cr
		goto bq
	}
	cs = h
	goto aq
ar:
	cv = ct
	goto as
ac:
	bc = a5 << 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bc
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != 0 {
		goto br
	}
	e0 = Fn9495(m, c8, 8, bc, 0)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	bd = e0
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bd
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = e2
	c9 = bd
	goto ad
bt:
	a6 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if a6 == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if l != eM {
		goto m
	}
	cV = 16
	cW = a6 + cV
	cX = cU + cV
	if cW == cX {
		goto bu
	}
	if l == 0 {
		goto C
	}
	a7 = cW
	a8 = cX
	cY = l
bv:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[12]))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[12]))))
	if cZ == c0 {
		goto bw
	}
	ba = cZ - c0
D:
	if ba != 0 {
		goto m
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	eQ = *(*int32)(unsafe.Add(a, _consts[16]))
	c2 = Fn11258(m, eQ, 8631437, 8)
	a = m.M
	if c2 != 0 {
		goto bx
	}
	bb = 0
by:
	if bb != 0 {
		goto bz
	}
	c5 = 0
bA:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(f))) = eP
	Fn11872(m, 16, 9235143, f)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto b
I:
	cy = 16
	cz = aP + cy
	cA = cx + cy
	if cz == cA {
		goto bB
	}
	if k == 0 {
		goto E
	}
	aQ = cz
	aR = cA
	cB = k
bC:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[12]))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+uint32(_consts[12]))))
	if cC == cD {
		goto bD
	}
	aT = cC - cD
F:
	if aT == 0 {
		goto bt
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = ei
	goto J
bB:
	aT = 0
	goto F
E:
	aT = base.B2i32(uint32(k) < uint32(k)) - base.B2i32(uint32(k) < uint32(k))
	goto F
bD:
	aS = 1
	cE = cB - aS
	if cE != 0 {
		aQ = aQ + aS
		aR = aR + aS
		cB = cE
		goto bC
	}
	goto E
K:
	em = Fn9490(m, aU)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	c = em
	goto L
M:
	aW = cI
	aX = aV
bE:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(ep)
	cJ = 1
	cK = aW + cJ
	if uint32(cK) < uint32(cI+N) {
		aW = cK
		aX = aX + cJ
		goto bE
	}
	goto N
O:
	er = Fn11774(m, c)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = es
	goto P
Q:
	Q = 0
	goto o
S:
	Q = 0
	goto o
T:
	z = *(*int32)(unsafe.Add(a, uint32(Q)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if ex&64 != 0 {
		a4 = z
		goto p
	}
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ey + 1
	a4 = z
	goto p
U:
	ez = Fn9441(m, cR)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	cS = 150
	j = ez
	goto V
W:
	base.MemoryCopy(m, cT, aV, A)
	goto X
Y:
	eE = *(*int32)(unsafe.Add(a, _consts[20]))
	eF = m.T0[eE].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	R = eF
	goto Z
aa:
	Fn9443(m, c)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto ab
m:
	eU = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	s = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	if s == 0 {
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if c6&64 != 0 {
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(s)))
	c7 = eV - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = c7
	if c7 != 0 {
		goto f
	}
	if c6&128 != 0 {
		goto bF
	}
	Fn9443(m, s)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
f:
	eX = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = K
	goto b
bu:
	ba = 0
	goto D
C:
	ba = base.B2i32(uint32(l) < uint32(l)) - base.B2i32(uint32(l) < uint32(l))
	goto D
bw:
	a9 = 1
	c1 = cY - a9
	if c1 != 0 {
		a7 = a7 + a9
		a8 = a8 + a9
		cY = c1
		goto bv
	}
	goto C
bx:
	eR = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(eR+20)))
	eS = *(*int32)(unsafe.Add(a, _consts[18]))
	if c3 != 0 {
		goto bG
	}
	c4 = eS
bH:
	bb = c4
	goto by
bG:
	c4 = c3
	goto bH
bz:
	c5 = bb + 16
	goto bA
bF:
	Fn28045(m, s)
	a = m.M
	goto f
br:
	eY = Fn9496(m, c8, 8, bc, 0)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	bd = eY
	goto bs
}
func Fn7408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b5, c, aR, aS, b6, S, b7, aT, aU, b8, aV, T, aW, b9, ca int32
	var aX, aY, aZ, a0, a1, cb, U, V, W, X, cc, Y, a2, a3, cd, ce int32
	var cf, cg, Z, F, d, u, v, e, t, g, s, j, C, ch, y, b int32
	var ci, cj, ck, cl, cm, a4, cn, a5, co, cp, cq, a6, a7, cr, cs, aa int32
	var ct, cu, cv, cw, a8, cx, cy, cz, cA, cB, cC, ab, as, cD, cE, cF int32
	var cG, z, cH, a9, ba, cI, cJ, cK, D, at, cL, cM, bb, cN, cO, bc int32
	var G, cP, cQ, cR, cS, A, cT, cU, bd, be, cV, cW, cX, B, cY, bf int32
	var cZ, c0, bg, E, f, bh, au, bi, av, H, I, aw, c1, c2, bj, bk int32
	var bl, ac, ad, c3, c4, c5, bm, ax, bn, ay, J, K, az, c6, c7, bo int32
	var bp, bq, ae, af, c8, c9, da, db, aA, dc, dd, L, de, br, aB, bs int32
	var df, dg, bt, bu, bv, aC, dh, di, dj, dk, dl, dm, aD, ag, aE, bw int32
	var aF, N, O, aG, dn, do, bx, by, bz, ah, ai, dp, dq, dr, bA, aH int32
	var bB, aI, P, Q, aJ, ds, dt, bC, bD, bE, aj, ak, du, dv, dw, bF int32
	var dx, aK, dy, dz, R, dA, bG, aL, bH, dB, dC, bI, bJ, bK, aM, dD int32
	var dE, dF, dG, dH, al, am, bL, an, dI, dJ, bM, dK, bN, dL, dM, dN int32
	var w, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ao, ap int32
	var aq, b1, k, h, l, n, i, o, p, q, r, b2, dO, aN, aO, dP int32
	var dQ, aP, b3, ar, b4, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var aQ int64
	_, _ = dS, dX
	x = 0
	b5 = m.G0
	c = b5 - 32
	m.G0 = c
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aR-3) <= 4294967293 {
		goto K
	}
	S = l0 + 48
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if b7 != 6 {
		goto L
	}
	aV = *(*int32)(unsafe.Add(a, uint32(S)))
	if aV != 0 {
		T = aV
		goto q
	}
	aX = 0
M:
	if aR == 1 {
		Y = 8
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aY == 3 {
		Y = 9
		goto e
	}
	aZ = 2
	if aY == aZ {
		goto N
	}
	a0 = l0 - -64
	a1 = Fn9550(m, a0, 2)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if a1 != 2 {
		goto O
	}
	U = 9
	V = 2
	W = a0
	X = aZ
j:
	Fn9530(m, U, X, 0, V, W)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
f:
	m.G0 = c + 32
	return
e:
	a2 = 0
	a3 = Fn9269(m, aX+16, 8992232, Y, a2, a2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a3
	if a3 == 0 {
		goto P
	}
	Fn9213(m)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn11261(m)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cf
	Z = 0
	F = Z
	d = Z
	u = Z
	v = Z
	e = x
	t = x
	g = x
	s = x
	j = x
Q:
	C = 0
	ch = m.G0
	y = ch - 8208
	m.G0 = y
	base.MemoryFill(m, y, C, int32(8193))
	b = c + 4
	ci = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ci == C {
		goto R
	}
	a5 = C
S:
	co = *(*int32)(unsafe.Add(a, uint32(b)))
	cp = Fn9242(m, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		E = C
		goto d
	}
	a6 = 5
	a7 = 1
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cr != 0 {
		goto T
	}
	aa = a5
U:
	switch aa - 9 {
	case 0, 1, 4:
		goto r
	default:
		G = aa
	case 23:
		E = a6
		goto d
	case 25, 30:
		as = aa
		goto s
	case 38:
		goto t
	case 51:
		f = a7
		goto c
	case 52:
		goto u
	case 53:
		goto v
	}
V:
	if base.B2i32(uint32(G-48) < 10)|base.B2i32(uint32(G|32-97) < 26) == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(G)
	cP = *(*int32)(unsafe.Add(a, uint32(b)))
	cQ = Fn9242(m, cP)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		B = G
		goto g
	}
X:
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	A = Fn9246(m, cS)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if A == 0 {
		goto Y
	}
	if base.B2i32(uint32(A-48) < 10)|base.B2i32(uint32(A|32-97) < 26) == 0 {
		goto Z
	}
aa:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(y+bd))) = uint8(A)
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = be
	if be == 8192 {
		B = A
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)))
	cW = Fn9242(m, cV)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if cW == 0 {
		goto X
	}
	B = A
g:
	if B == 45 {
		goto w
	}
	if 4294967269 < uint32(B|32-123) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
w:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bf = Fn9490(m, cY+1)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = c0 + 1
	if bg != 0 {
		goto ab
	}
ac:
	f = 6
c:
	m.G0 = y + 8208
	switch f {
	case 0:
		aN = d
		aO = e
		goto ad
	default:
	case 6:
		goto ae
	}
	if F != 4 {
		goto k
	}
	if f != 7 {
		goto k
	}
	if v == 0 {
		goto k
	}
	if u != 0 {
		goto af
	}
	aM = 0
	if t == aM {
		bW = aM
		goto x
	}
	if e != 0 {
		goto ag
	}
ah:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dG = Fn9500(m, dE, dF)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bS = aM
	bT = dG
	bU = 1
ai:
	bV = 1
	k = bV
	h = d
	l = bS
	n = 0
	i = bT
	o = bU
	p = bV
	q = s
	r = j
b:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b2 != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	if k != 0 {
		F = f
		d = h
		u = l
		v = n
		e = i
		t = o
		g = p
		s = q
		j = r
		goto Q
	}
	aN = h
	aO = i
ad:
	if aO != 0 {
		goto al
	}
am:
	if aN != 0 {
		goto an
	}
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)+100))
	if b3 == 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b3)+16))
	if ar == 0 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	dR = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = dR + 1
	dS = Fn9235(m, aP, 3)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn9214(m, ar)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	Fn11505(m, dV)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto f
O:
	Y = base.B2i32(a1 != 0) | 8
	goto e
N:
	Y = 8
	goto e
K:
	aS = 1
	Fn9529(m, aS, 2)
	a = m.M
	b6 = m.ExcPending
	if b6 == 0 {
		U = aS
		V = x
		W = x
		X = x
		goto j
	}
a:
	return
q:
	aW = 16
	b9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ca = Fn28022(m, T+aW)
	a = m.M
	if b9 == ca {
		aX = T
		goto M
	}
	U = 9
	V = aW
	W = S
	X = 1
	goto j
L:
	aT = 1
	aU = Fn9547(m, S, aT)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if aU != 0 {
		T = aU
		goto q
	}
	U = 9
	V = 16
	W = S
	X = aT
	goto j
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
d:
	f = E
	goto c
R:
	cj = *(*int32)(unsafe.Add(a, uint32(b)))
	ck = Fn9242(m, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		E = C
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	a4 = Fn9246(m, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if a4 == 0 {
		E = C
		goto d
	}
	a5 = a4
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = cs
	goto U
l:
	E = 0
	goto d
t:
	f = 3
	goto c
u:
	f = 4
	goto c
v:
	f = 2
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	cE = Fn9242(m, cD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto ap
	}
aq:
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	z = Fn9246(m, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if z == 0 {
		goto z
	}
	if as == z {
		D = z
		goto h
	}
	if z&-3 == 60 {
		D = z
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*uint8)(unsafe.Add(a, uint32(y+a9))) = uint8(z)
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	if ba == 8192 {
		D = z
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	cJ = Fn9242(m, cI)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto aq
	}
	D = z
h:
	if D&-3 != 60 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
z:
	at = 7
	cL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cL == 0 {
		f = at
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = Fn9490(m, cM+1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	cO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = cO + 1
	if bc == 0 {
		f = at
		goto c
	}
	base.MemoryCopy(m, bb, y, bc)
	f = at
	goto c
r:
	ct = *(*int32)(unsafe.Add(a, uint32(b)))
	cu = Fn9242(m, ct)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		goto l
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = Fn9246(m, cw)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if a8 == 0 {
		goto l
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	cz = Fn9242(m, cy)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cB != 0 {
		goto ar
	}
	ab = a8
as:
	switch ab - 9 {
	case 0, 1, 4:
		goto r
	default:
		G = ab
		goto V
	case 23:
		E = a6
		goto d
	case 25, 30:
		as = ab
		goto s
	case 38:
		goto t
	case 51:
		f = a7
		goto c
	case 52:
		goto u
	case 53:
		goto v
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = cC
	goto as
ap:
	D = as
	goto h
W:
	f = 8
	goto c
Y:
	B = 0
	goto g
Z:
	cU = Fn28008(m, 9159698, A, 5)
	a = m.M
	if cU == 0 {
		B = A
		goto g
	}
	goto aa
ab:
	base.MemoryCopy(m, bf, y, bg)
	goto ac
i:
	b1 = 1
	k = b1
	h = ao
	l = ap
	n = aq
	i = e
	o = t
	p = g
	q = s
	r = b1
	goto b
A:
	ao = 0
	ap = 1
	aq = b0
	goto i
B:
	ao = bY
	ap = 1
	aq = bZ
	goto i
x:
	bX = 0
	k = 1
	h = d
	l = bW
	n = bX
	i = e
	o = bX
	p = g
	q = s
	r = j
	goto b
ae:
	if F == 1 {
		goto at
	}
	if F != 3 {
		goto C
	}
	if s == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = 0
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if bn == ax {
		ae = bm
		af = ax
		goto m
	}
	ay = 8949750
	J = bm
	K = bn
au:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if az == 0 {
		goto av
	}
	if K == az {
		goto D
	}
	c6 = Fn27873(m, K)
	a = m.M
	c7 = Fn27873(m, az)
	a = m.M
	if c6 == c7 {
		goto D
	}
	ae = J
	af = K
m:
	c8 = Fn27873(m, af)
	a = m.M
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	da = Fn27873(m, c9)
	a = m.M
	k = base.B2i32(c8-da != 0)
	h = d
	l = u
	n = v
	i = e
	o = t
	p = g
	q = 1
	r = j
	goto b
at:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = 0
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if bi == au {
		ac = bh
		ad = au
		goto n
	}
	av = 8995616
	H = bh
	I = bi
aw:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aw == 0 {
		goto ax
	}
	if I == aw {
		goto E
	}
	c1 = Fn27873(m, I)
	a = m.M
	c2 = Fn27873(m, aw)
	a = m.M
	if c1 == c2 {
		goto E
	}
	ac = H
	ad = I
n:
	c3 = Fn27873(m, ad)
	a = m.M
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	c5 = Fn27873(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = base.B2i32(c3-c5 == 0)
	k = 1
	h = d
	l = u
	n = v
	i = e
	o = t
	p = g
	q = s
	r = j
	goto b
ay:
	ac = bk
	ad = au
	goto n
ax:
	ac = H
	ad = I
	goto n
E:
	bj = 1
	bk = H + bj
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bl != 0 {
		av = av + bj
		H = bk
		I = bl
		goto aw
	}
	goto ay
C:
	if F != 4 {
		goto F
	}
	if v == 0 {
		goto F
	}
	if u != 0 {
		goto az
	}
	aC = 0
	if t == aC {
		bW = aC
		goto x
	}
	if e != 0 {
		goto aA
	}
aB:
	di = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dk = Fn9500(m, di, dj)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bS = aC
	bT = dk
	bU = 1
	goto ai
aC:
	ae = bp
	af = ax
	goto m
av:
	ae = J
	af = K
	goto m
D:
	bo = 1
	bp = J + bo
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bq != 0 {
		ay = ay + bo
		J = bp
		K = bq
		goto au
	}
	goto aC
F:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dm == 0 {
		goto aD
	}
	aD = 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aE = 0
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if bw == aE {
		ah = ag
		ai = aE
		goto o
	}
	aF = 8827884
	N = ag
	O = bw
aE:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aG == 0 {
		goto aF
	}
	if O == aG {
		goto G
	}
	dn = Fn27873(m, O)
	a = m.M
	do = Fn27873(m, aG)
	a = m.M
	if dn == do {
		goto G
	}
	ah = N
	ai = O
o:
	dp = Fn27873(m, ai)
	a = m.M
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	dr = Fn27873(m, dq)
	a = m.M
	if dp-dr == 0 {
		goto aG
	}
	aH = 0
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if bB == aH {
		aj = ag
		ak = aH
		goto p
	}
	aI = 8460467
	P = ag
	Q = bB
aH:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aJ == 0 {
		goto aI
	}
	if Q == aJ {
		goto H
	}
	ds = Fn27873(m, Q)
	a = m.M
	dt = Fn27873(m, aJ)
	a = m.M
	if ds == dt {
		goto H
	}
	aj = P
	ak = Q
p:
	du = Fn27873(m, ak)
	a = m.M
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	dw = Fn27873(m, dv)
	a = m.M
	if du-dw != 0 {
		k = aD
		h = d
		l = u
		n = v
		i = e
		o = t
		p = g
		q = s
		r = j
		goto b
	}
	bF = 1
	k = aD
	h = d
	l = 0
	n = bF
	i = e
	o = bF
	p = g
	q = s
	r = j
	goto b
az:
	if d != 0 {
		goto aJ
	}
aK:
	aA = 0
	dc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = Fn9500(m, dc, dd)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if L == 0 {
		b0 = aA
		goto A
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if br == 0 {
		bY = L
		bZ = aA
		goto B
	}
	aB = L
	bs = br
aL:
	df = Fn28008(m, 9299758, base.I32_extend8_s(bs), 13)
	a = m.M
	if df != 0 {
		goto aM
	}
aN:
	bt = 1
	bu = aB + bt
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if bv != 0 {
		aB = bu
		bs = bv
		goto aL
	}
	ao = L
	ap = bt
	aq = aA
	goto i
aJ:
	Fn9443(m, d)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto aK
aM:
	dg = 95
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(dg)
	goto aN
aA:
	Fn9443(m, e)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto aB
aD:
	k = 1
	h = d
	l = u
	n = v
	i = e
	o = t
	p = g
	q = s
	r = j
	goto b
aO:
	ah = by
	ai = aE
	goto o
aF:
	ah = N
	ai = O
	goto o
G:
	bx = 1
	by = N + bx
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bz != 0 {
		aF = aF + bx
		N = by
		O = bz
		goto aE
	}
	goto aO
aG:
	bA = 1
	k = aD
	h = d
	l = bA
	n = bA
	i = e
	o = 0
	p = g
	q = s
	r = j
	goto b
aP:
	aj = bD
	ak = aH
	goto p
aI:
	aj = P
	ak = Q
	goto p
H:
	bC = 1
	bD = P + bC
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bE != 0 {
		aI = aI + bC
		P = bD
		Q = bE
		goto aH
	}
	goto aP
k:
	al = 1
	switch f - al {
	case 0:
		goto aQ
	case 1:
		goto aR
	default:
		k = al
		h = d
		l = u
		n = v
		i = e
		o = t
		p = g
		q = s
		r = j
		goto b
	}
af:
	if d != 0 {
		goto aS
	}
aT:
	aK = 0
	dy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	R = Fn9500(m, dy, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if R == 0 {
		b0 = aK
		goto A
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bG == 0 {
		bY = R
		bZ = aK
		goto B
	}
	aL = R
	bH = bG
aU:
	dB = Fn28008(m, 9299758, base.I32_extend8_s(bH), 13)
	a = m.M
	if dB != 0 {
		goto aV
	}
aW:
	bI = 1
	bJ = aL + bI
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if bK != 0 {
		aL = bJ
		bH = bK
		goto aU
	}
	ao = R
	ap = bI
	aq = aK
	goto i
aS:
	Fn9443(m, d)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aT
aV:
	dC = 95
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(dC)
	goto aW
ag:
	Fn9443(m, e)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto ah
I:
	k = al
	h = d
	l = bO
	n = 0
	i = e
	o = bP
	p = bQ
	q = 1
	r = bR
	goto b
aR:
	if j != 0 {
		goto aX
	}
	if g == 0 {
		goto J
	}
aY:
	Fn9443(m, e)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
J:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	k = al
	h = w
	l = w
	n = w
	i = w
	o = w
	p = w
	q = w
	r = w
	goto b
aQ:
	if v == 0 {
		bO = u
		bP = t
		bQ = g
		bR = j
		goto I
	}
	am = 0
	bO = am
	bP = am
	bQ = am
	bR = am
	goto I
aX:
	bL = Fn28022(m, d)
	a = m.M
	if bL != 0 {
		goto aZ
	}
a0:
	dK = Fn28022(m, d)
	a = m.M
	if g != 0 {
		goto a1
	}
	bN = 9357320
a2:
	Fn9582(m, l1, d, dK, bN)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if e != 0 {
		goto aY
	}
	goto J
aZ:
	an = d
a3:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[12]))))
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(dJ)
	bM = an + 1
	if uint32(bM) < uint32(d+bL) {
		an = bM
		goto a3
	}
	goto a0
a1:
	bN = e
	goto a2
aj:
	Fn9443(m, b2)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto ak
al:
	Fn9443(m, aO)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto am
an:
	Fn9443(m, aN)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto ao
y:
	dX = Fn9235(m, aP, 3)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn9214(m, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, d, T, f, aN, l, s, aO, U, t, u, v, V, W, X int32
	var w, Y, x, aP, aQ, y, z, aR, Z, A, B, C, aa, ab, ac, D int32
	var ad, E, e, F, aS, ae, aT, aU, aV, aW, aX, aY, aZ, a0, c, a1 int32
	var a2, a3, j, a4, a5, a6, a7, h, a8, a9, ba, bb, af, bc, ag, bd int32
	var be, bf, bg, bh, ah, G, ai, aj, ak, H, bi, bj, g, I, bk, bl int32
	var al, am, bm, bn, bo, bp, bq, br, bs, an, bt, bu, bv, bw, bx, ao int32
	var ap, by, aq, bz, bA, bB, ar, bC, as, bD, at, J, i, bE, au, bF int32
	var av, bG, aw, K, k, bH, L, bI, n, bJ, ax, bK, bL, ay, bM, bN int32
	var az, aA, bO, bP, N, bQ, bR, bS, bT, bU, O, bV, bW, bX, bY, bZ int32
	var b0, aB, aC, b1, b2, b3, aD, aE, aF, b4, b5, aG, b6, aH, b7, P int32
	var b8, b9, aI, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, o, p, aJ int32
	var Q, ck, aK, q, R, cl, S, cm, aL, cn, co, cp, cq, cr, r, cs int32
	var ct int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = be, bm, bz, bK, bO, bV, bY, b1, b4, ce, ch, cj, cp, cq, cr
	aM = m.G0
	b = aM - 208
	m.G0 = b
	d = l0 & 30719
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	f = 1
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if aN != f {
		e = f
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[26]))
	if l == 0 {
		e = f
		goto c
	}
	if l3 != l {
		goto v
	}
w:
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if aP != 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[28]))
	if aQ != l2 {
		e = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[29]))
	if y == l1 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if z != aR {
		e = f
		goto c
	}
	Z = 16
	A = 0
	if z == A {
		E = A
		goto k
	}
	B = y + Z
	C = l1 + Z
	aa = z
x:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ab == ac {
		goto y
	}
	E = ab - ac
k:
	if E != 0 {
		e = f
		goto c
	}
j:
	e = 0
c:
	F = base.I32_popcnt(d)
	aS = *(*int32)(unsafe.Add(a, _consts[30]))
	if aS != 1 {
		goto e
	}
	if F != 1 {
		goto e
	}
	ae = base.I32_ctz(d)
	if 9 < uint32(ae) {
		goto e
	}
	if int32(1)<<(uint(ae)%32)&674 == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, _consts[31]))
	if aT != 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn10009(m, aU, l3, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
d:
	m.G0 = b + 208
	return
v:
	s = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if s != aO {
		e = f
		goto c
	}
	U = 16
	t = 0
	if s == t {
		x = t
		goto l
	}
	u = l + U
	v = l3 + U
	V = s
z:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if W == X {
		goto A
	}
	x = W - X
l:
	if x != 0 {
		e = f
		goto c
	}
	goto w
A:
	w = 1
	Y = V - w
	if Y != 0 {
		u = u + w
		v = v + w
		V = Y
		goto z
	}
	x = t
	goto l
y:
	D = 1
	ad = aa - D
	if ad != 0 {
		B = B + D
		C = C + D
		aa = ad
		goto x
	}
	E = A
	goto k
e:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if aW != 1 {
		c = T
		goto m
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if aX == 0 {
		c = T
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, _consts[35]))
	aZ = Fn10002(m, aY, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c = aZ
m:
	if e != 0 {
		goto B
	}
	h = l1
C:
	a8 = *(*int32)(unsafe.Add(a, _consts[36]))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+160))
	if a9 == 0 {
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	bb = *(*int32)(unsafe.Add(a, _consts[38]))
	if bb != 0 {
		goto D
	}
	af = 0
E:
	bc = *(*int32)(unsafe.Add(a, _consts[39]))
	if bc != 0 {
		goto F
	}
	ag = 0
G:
	if (ba|af|ag)&32 != 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, _consts[38]))
	if bd != 0 {
		goto n
	}
f:
	if e == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, _consts[40]))
	if bh&d|l0&48 == 0 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	G = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if ai != 0 {
		goto o
	}
	if G&255 != 0 {
		goto o
	}
	if ah&1 != 0 {
		goto b
	}
o:
	aj = 5
	ak = 8590163
	if F != 1 {
		g = ak
		I = aj
		goto p
	}
	H = base.I32_ctz(d)
	if 14 < uint32(H) {
		g = ak
		I = aj
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[44])))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[45]))))
	g = bi
	I = bj
p:
	if ai != 0 {
		goto q
	}
	if ah&1 != 0 {
		an = G
		goto H
	}
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if bk != 1 {
		goto q
	}
	if G&255 != 0 {
		goto I
	}
q:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b+180))) = c + 16
	if bl != 0 {
		goto J
	}
	al = 9357320
K:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l2
	am = 16
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h + am
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l3 + am
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	bm = Fn11852(m, b+196, 0, 8558482, b+160)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn8925(m, bo, I)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn9443(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	an = bs
H:
	if an&255 == 0 {
		goto b
	}
I:
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if bt&(bu^-1)&1 == 0 {
		goto L
	}
M:
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bw == 1 {
		goto N
	}
	bB = *(*int32)(unsafe.Add(a, _consts[16]))
	ar = Fn11258(m, bB, 8755602, 20)
	a = m.M
	if ar != 0 {
		goto O
	}
	J = 0
P:
	if J != 0 {
		goto Q
	}
	i = 0
R:
	bE = *(*int32)(unsafe.Add(a, _consts[16]))
	au = Fn11258(m, bE, 8755582, 19)
	a = m.M
	if au != 0 {
		goto S
	}
	K = 0
T:
	if K != 0 {
		goto U
	}
	k = 0
V:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if bH == 1 {
		goto W
	}
	N = *(*int32)(unsafe.Add(a, _consts[50]))
	bQ = Fn28015(m, N, 8729724)
	a = m.M
	if bQ == 0 {
		goto r
	}
	bR = Fn28015(m, N, 8730523)
	a = m.M
	if bR == 0 {
		goto r
	}
	bS = Fn28015(m, N, 8767405)
	a = m.M
	if bS != 0 {
		goto s
	}
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if bT == 2 {
		goto t
	}
s:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != 0 {
		goto X
	}
	aD = 9357320
Y:
	*(*int32)(unsafe.Add(a, uint32(b+156))) = aD
	*(*int32)(unsafe.Add(a, uint32(b+152))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	if b3 != 0 {
		goto Z
	}
	aE = 9357320
aa:
	*(*int32)(unsafe.Add(a, uint32(b+148))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	if i != 0 {
		goto ab
	}
	aF = 9357320
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	b4 = Fn8926(m, 8580451, b+128)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
b:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aG&64 != 0 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = b6 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto g
	}
	if aG&128 != 0 {
		goto ad
	}
	Fn9443(m, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
g:
	if F != 1 {
		goto d
	}
	P = base.I32_ctz(d)
	if 12 < uint32(P) {
		goto d
	}
	if int32(1)<<(uint(P)%32)&4421 == 0 {
		goto ae
	}
af:
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if b9 != 0 {
		goto ag
	}
	aI = 255
ah:
	*(*int32)(unsafe.Add(a, _consts[52])) = aI
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if ca == 0 {
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if cb != 0 {
		goto h
	}
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if cc&1 != 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, _consts[54]))
	if cd != 200 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 8593404
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 34
	ce = Fn9101(m, 0, b+196)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
h:
	if l0&32768 != 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, _consts[55]))
	ch = Fn9508(m, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = 25638676
	o = *(*int32)(unsafe.Add(a, _consts[56]))
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(p) < 2 {
		goto i
	}
	aJ = o + 4
	if p&1 == 0 {
		goto ai
	}
	aK = aJ
aj:
	if p&1073741823 == 2 {
		goto i
	}
	q = aK
ak:
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if R&1 == 0 {
		goto al
	}
am:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if S&1 == 0 {
		goto an
	}
ao:
	aL = q + 8
	if aL != o+p<<2 {
		q = aL
		goto ak
	}
i:
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if cn != 1 {
		goto u
	}
	if base.B2i32(d != 64)&base.B2i32(d != 4) != 0 {
		goto u
	}
	Fn9841(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = 25637616
	*(*int32)(unsafe.Add(a, _consts[59])) = 0
	*(*int64)(unsafe.Add(a, _consts[60])) = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = 12
	cq = 25637908
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	*(*int64)(unsafe.Add(a, _consts[63])) = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = 28
	cr = 25637976
	*(*int32)(unsafe.Add(a, _consts[65])) = 0
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = 4
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	r = 0
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(r)
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(r)
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(r)
	*(*int32)(unsafe.Add(a, _consts[71])) = r
u:
	Fn11862(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
B:
	Fn8937(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if l1 == 0 {
		goto ap
	}
	j = l1
aq:
	*(*int32)(unsafe.Add(a, _consts[72])) = d
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if a4&64 == 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, _consts[26])) = l3
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if a6&64 == 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, _consts[28])) = l2
	*(*int32)(unsafe.Add(a, _consts[29])) = j
	h = j
	goto C
ap:
	a2 = *(*int32)(unsafe.Add(a, _consts[17]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	j = a3
	goto aq
ar:
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a5 + 1
	goto as
at:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = a7 + 1
	goto au
D:
	af = 16
	goto E
F:
	ag = 32
	goto G
n:
	be = Fn8995(m, 17)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[38]))
	if bg != 0 {
		goto n
	}
	goto f
J:
	al = 9338931
	goto K
L:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if bv&1 == 0 {
		goto b
	}
	goto M
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = 16
	*(*int32)(unsafe.Add(a, uint32(b+ao))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+24))) = c + ao
	if bx != 0 {
		goto av
	}
	ap = 9357320
aw:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ap
	by = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	aq = 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3 + aq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + aq
	bz = Fn8926(m, 9140923, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
av:
	ap = 9338931
	goto aw
O:
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(bC+20)))
	bD = *(*int32)(unsafe.Add(a, _consts[18]))
	if as != 0 {
		goto ax
	}
	at = bD
ay:
	J = at
	goto P
ax:
	at = as
	goto ay
Q:
	i = J + 16
	goto R
S:
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(bF+20)))
	bG = *(*int32)(unsafe.Add(a, _consts[18]))
	if av != 0 {
		goto az
	}
	aw = bG
aA:
	K = aw
	goto T
az:
	aw = av
	goto aA
U:
	k = K + 16
	goto V
W:
	if k != 0 {
		goto aB
	}
	L = 9357320
aC:
	switch d - 1 {
	case 0, 3:
		goto aD
	default:
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b+60))) = L
	*(*int32)(unsafe.Add(a, uint32(b+56))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	if bN != 0 {
		goto aE
	}
	az = 9357320
aF:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	if i != 0 {
		goto aG
	}
	aA = 9357320
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	bO = Fn8926(m, 8580485, b+32)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
aB:
	L = k
	goto aC
aD:
	bI = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	n = Fn8928(m, l3+16, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+84))) = L
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if i != 0 {
		goto aI
	}
	ax = 9357320
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n + 16
	bK = Fn8926(m, 8580580, b - -64)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ay&64 != 0 {
		goto b
	}
	if ay&128 != 0 {
		goto aK
	}
	Fn9443(m, n)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
aI:
	ax = i
	goto aJ
aK:
	Fn28045(m, n)
	a = m.M
	goto b
aE:
	az = 9338931
	goto aF
aG:
	aA = i
	goto aH
t:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	O = *(*int32)(unsafe.Add(a, _consts[74]))
	bV = Fn27967(m, O, 9297417, b+112)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bY = Fn27978(m, l3+16, 1, bX, O)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = 16
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c + aB
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h + aB
	if b0 != 0 {
		goto aL
	}
	aC = 9357320
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	b1 = Fn27967(m, O, 9309701, b+96)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
r:
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if bU != 2 {
		goto s
	}
	goto t
aL:
	aC = 9338931
	goto aM
X:
	aD = k
	goto Y
Z:
	aE = 9338931
	goto aa
ab:
	aF = i
	goto ac
ad:
	Fn28045(m, c)
	a = m.M
	goto g
aN:
	Fn27830(m, -2)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if P != 4 {
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if b8 == 0 {
		goto aN
	}
	goto af
ag:
	aI = 121
	goto ah
ai:
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if Q&1 == 0 {
		goto aO
	}
aP:
	aK = o + 8
	goto aj
aO:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ck | 256
	goto aP
al:
	cl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cl | 256
	goto am
an:
	cm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = cm | 256
	goto ao
}
func Fn10019(m *base.Module) {
	a := m.M
	var s, aR, b, A, g, t, u, O, aS, aT, aU, aV, aW, aX, P, Q int32
	var R, v, h, aY, aZ, w, a0, a1, a2, a3, a4, a5, a6, a7, S, T int32
	var U, c, B, d, a8, a9, e, l, C, V, W, X, Y, o, Z, ba int32
	var bb, bc, bd, be, aa, ab, n, D, ac, ad, ae, af, p, ag, bf, bg int32
	var bh, bi, bj, ah, ai, aj, E, ak, bk, F, bl, bm, G, bn, bo, f int32
	var bp, bq, br, bs, x, H, bt, q, i, al, bu, bv, y, bw, bx, by int32
	var bz, am, bA, bB, an, ao, ap, bC, bD, aq, ar, as, at, au, bE, bF int32
	var av, I, j, J, bG, r, k, aw, bH, bI, z, bJ, bK, bL, ax, bM int32
	var bN, ay, az, aA, bO, bP, aB, aC, aD, aE, aF, bQ, bR, aG, K, aH int32
	var aI, aJ, bS, bT, bU, bV, bW, aK, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var aL, b5, b6, b7, aM, b8, aN, aO, L, aP, aQ, b9, N, ca, cb, cc int32
	var cd int32
	var ce int64
	_, _, _ = aV, a4, a6
	s = 0
	aR = m.G0
	b = aR - 368
	m.G0 = b
	A = s
	g = s
	t = s
	u = s
	O = -1
i:
	switch O - 1 {
	case 0:
		U = A
		c = g
		B = t
		d = u
		goto j
	case 1:
		R = A
		v = t
		h = u
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g
	aS = t & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, _consts[36]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = 25638312
	aW = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = b + 192
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	P = b + 192
	Q = b + 12
	if Q == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	R = 0
	v = base.B2i32(aU == 0) & (aX ^ 1)
	h = aW
k:
	if R == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[75])) = h
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = h
	w = v & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(w)
	Fn10016(m, w)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(w)
	Fn11320(m, 25639232)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(w)
	a2 = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn9443(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 25641836
	a5 = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = a5 + 1
	a6 = 25638312
	a7 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = b + 16
	S = b + 16
	T = b + 12
	if T == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = 0
	c = a7
	B = v
	d = h
j:
	if U == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, _consts[75])) = c
	e = B & 1
	if e != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	aj = *(*int32)(unsafe.Add(a, _consts[79]))
	if aj != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
u:
	F = *(*int32)(unsafe.Add(a, _consts[80]))
	if F != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 0
w:
	G = *(*int32)(unsafe.Add(a, _consts[82]))
	if G != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[84]))
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if bp == 1 {
		goto y
	}
	x = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if H == x {
		I = x
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = H
	i = bt + H*24
z:
	al = i - 24
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(i-16))))
	if bu == 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, _consts[85]))
	if bv == q {
		I = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	y = *(*int32)(unsafe.Add(a, uint32(i-4)))
	bw = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn11621(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if by&64 != 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	am = bz - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	if am != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn9443(m, y)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
d:
	bB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bB - 1
	an = 24
	ao = q*an - an
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i-8)))
	aq = ap + (bC|bD)<<2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ao != ar {
		goto A
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i-12)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bF
c:
	av = q - 1
	if av != 0 {
		q = av
		i = al
		goto z
	}
	I = 0
b:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = I
	j = *(*int32)(unsafe.Add(a, _consts[86]))
	J = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if J == 0 {
		K = x
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	r = J
	k = bG + J*24
B:
	aw = k - 24
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(k-16))))
	if bH == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, _consts[87]))
	if bI == r {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	z = *(*int32)(unsafe.Add(a, uint32(k-4)))
	Fn11625(m, aw)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bK&64 != 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	ax = bL - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn9443(m, z)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
g:
	bN = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bN - 1
	ay = 24
	az = r*ay - ay
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(k-8)))
	aB = aA + (bO|bP)<<2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if az != aC {
		goto D
	}
	bR = *(*int32)(unsafe.Add(a, uint32(k-12)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bR
f:
	aG = r - 1
	if aG != 0 {
		r = aG
		k = aw
		goto B
	}
	K = x
e:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
E:
	aH = *(*int32)(unsafe.Add(a, _consts[88]))
	if 25638088 < uint32(aH) {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11320(m, 25638268)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11320(m, 25638416)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11759(m, 25638600)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11759(m, 25638616)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11759(m, 25638632)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11320(m, 25638692)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	b3 = *(*int32)(unsafe.Add(a, _consts[56]))
	Fn9443(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
	aL = *(*int32)(unsafe.Add(a, _consts[89]))
	if aL != 25638852 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11320(m, 25639388)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11320(m, 25639432)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
J:
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[90])) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	*(*int32)(unsafe.Add(a, _consts[91])) = aM
	m.G0 = b + 368
	return
a:
	b8 = int32(m.ExcTag)
	ce = int64(m.ExcVals[0])
	m.ExcPending = 0
	if b8 == 0 {
		goto K
	}
	m.ExcPending = 1
L:
	return
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g
	aY = v & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(aY)
	Fn11524(m, 25637668)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	a8 = B & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(a8)
	Fn11526(m, 25641804, 7441)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	l = *(*int32)(unsafe.Add(a, _consts[84]))
	C = *(*int32)(unsafe.Add(a, _consts[85]))
	V = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = C
	if C != V {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	n = *(*int32)(unsafe.Add(a, _consts[86]))
	D = *(*int32)(unsafe.Add(a, _consts[87]))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = D
	if D != ac {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, _consts[56])) = 4294967296
	goto J
M:
	W = 24
	X = V * W
	Y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = X + Y - 16
	Z = C*W - X
Q:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ba != 0 {
		goto R
	}
S:
	aa = 24
	ab = Z + aa
	if ab != 0 {
		o = o - aa
		Z = ab
		goto Q
	}
	goto N
R:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = bb - 1
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(o+8)))
	be = *(*int32)(unsafe.Add(a, uint32(o+4)))
	*(*int32)(unsafe.Add(a, uint32(Y+(bc|bd)<<2))) = be
	goto S
O:
	ad = 24
	ae = ac * ad
	af = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = ae + af - 16
	ag = D*ad - ae
T:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bf != 0 {
		goto U
	}
V:
	ah = 24
	ai = ag + ah
	if ai != 0 {
		p = p - ah
		ag = ai
		goto T
	}
	goto P
U:
	bg = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bg - 1
	bh = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(p+4)))
	*(*int32)(unsafe.Add(a, uint32(af+(bh|bi)<<2))) = bj
	goto V
s:
	E = aj
W:
	ak = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Fn9443(m, E)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if ak != 0 {
		E = ak
		goto W
	}
	goto t
v:
	bl = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, _consts[80])) = bl
	Fn9443(m, F)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto u
x:
	bn = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, _consts[82])) = bn
	Fn9443(m, G)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn11327(m, f, 7442)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	br = *(*int32)(unsafe.Add(a, _consts[86]))
	Fn11327(m, br, 7443)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto E
A:
	as = ar
X:
	at = as + ap
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if au != ao {
		as = au
		goto X
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i-12)))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bE
	goto c
C:
	K = r
	goto e
D:
	aD = aC
Y:
	aE = aD + aA
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aF != az {
		aD = aF
		goto Y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(k-12)))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bQ
	goto f
F:
	aI = aH
Z:
	aJ = aI - 4
	*(*int32)(unsafe.Add(a, _consts[88])) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	bS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Fn11320(m, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	bU = *(*int32)(unsafe.Add(a, _consts[88]))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	Fn9487(m, bV)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[88]))
	if 25638088 < uint32(aK) {
		aI = aK
		goto Z
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(e)
	Fn9443(m, aL)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto I
K:
	aN = int32(ce)
	m.G0 = b
	aO = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	L = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = b + 12
	aQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if aQ == 0 {
		goto h
	}
	if aP == 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if b9 == aP {
		goto aa
	}
	N = 0
ab:
	if N != 0 {
		goto ac
	}
	Fn12165(m, L, aO)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	N = aQ
	goto ab
ac:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+367)))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+360))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+356))
	A = aO
	g = cc
	t = ca
	u = cb
	O = N
	goto i
}
func Fn10842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bj, g, bk, W, am, an, bl, h, ao, ap, aq, ar, bm, as, at, bn int32
	var bo, bp, au, d, bq, br, bs, u, bt, N, O, bu, bv, P, z, X int32
	var av, bw, bx, by, bz, bA, aw, bB, Y, k, A, ax, bC, bD, bE, bF int32
	var bG, B, C, bH, bI, ay, bJ, i, az, bK, bL, c, bM, bN, D, aA int32
	var p, E, aB, aC, Z, bO, aD, bP, aE, bQ, bR, aF, bS, Q, aG, bT int32
	var aH, bU, F, q, bV, bW, aa, ab, bX, aI, bY, ac, ad, bZ, aJ, G int32
	var b0, R, b1, b2, j, ae, aK, e, H, b3, b4, b5, b6, v, b7, r int32
	var af, aL, b8, b9, aM, aN, ag, ca, cb, cc, aO, cd, I, aP, ce, cf int32
	var aQ, aR, cg, S, ch, ci, aS, aT, aU, cj, T, aV, ck, aW, cl, aX int32
	var aY, aZ, a0, w, cm, cn, co, cp, cq, cr, cs, ct, cu, x, cv, cw int32
	var a1, cx, a2, cy, cz, a3, cA, cB, l, n, cC, cD, cE, cF, s, cG int32
	var cH, a4, cI, cJ, ah, cK, cL, cM, cN, cO, cP, J, K, cQ, a5, a6 int32
	var cR, a7, cS, cT, cU, cV, cW, cX, cY, a8, U, cZ, c0, c1, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, ai, dd, de, df, dg, dh, di int32
	var dj, aj, a9, dk, dl, dm, dn, do, dp, dq, b, f, dr, y, ds, dt int32
	var du, ak, L, V, dv, dw, t, dx, ba, dy, bb, dz, bc, dA, bd, be int32
	var dB, bf, dC, bg, dD, al, dE, dF, dG, bh, dH, bi, dI, dJ, dK, o int32
	var dL, dM int64
	_, _ = cM, dF
	bj = m.G0
	g = bj - 48
	m.G0 = g
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	W = l0 + bk
	am = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if am == 10 {
		goto t
	}
	h = W
	ao = am
u:
	ap = ao & 255
	if ap != 7 {
		goto v
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l0+br)+12))
	u = Fn11285(m, bs, h)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if bu&4 != 0 {
		goto w
	}
	if uint32(O) <= uint32(u) {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)+16))
	Y = u
	k = bB + u*24
x:
	A = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if A == 0 {
		goto y
	}
	bC = *(*int32)(unsafe.Add(a, _consts[89]))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(l0+bD)+12))
	*(*int32)(unsafe.Add(a, uint32(bC+bE*12)+4)) = Y + 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bF == 0 {
		b = k
		f = A
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = l0 + bG
	C = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if C == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if bI&64 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 6
	b = k
	f = A
c:
	if f&255 != 10 {
		goto B
	}
C:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if du == 8 {
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = dC + 1
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0+bg))) = dD
	al = bg
l:
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 778
E:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = dE + 28
d:
	m.G0 = g + 48
	return o
e:
	dF = 25493620
	dG = *(*int32)(unsafe.Add(a, _consts[92]))
	bh = dG - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = bh
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bh == 0 {
		goto F
	}
G:
	bi = l1 + dH
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if dI != 1 {
		o = bi
		goto d
	}
	dJ = Fn10127(m, l0, bi)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	o = dJ
	goto d
H:
	cY = *(*int32)(unsafe.Add(a, uint32(i)+68))
	a8 = cY + 1
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = a8
	U = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if a8 == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	m.T0[cZ].(func(*base.Module, int32))(m, i)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[31]))
	if c1 != 0 {
		goto I
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c6 = m.T0[c5].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != -1 {
		goto m
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[31]))
	if c8 == 0 {
		goto e
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if c9&6 != 0 {
		goto J
	}
K:
	db = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = db
	goto d
A:
	cX = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = cX + 1
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 262
	b = k
	f = A
	goto c
i:
	cT = *(*int32)(unsafe.Add(a, _consts[31]))
	if cT == 0 {
		goto e
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cU&6 != 0 {
		goto L
	}
M:
	cW = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = cW
	goto d
N:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if bJ == 23165568 {
		goto O
	}
	i = 0
P:
	if i != 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = *(*int32)(unsafe.Add(a, uint32(az)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+56))
	c = m.T0[bL].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0+bN)+12))
	aA = *(*int32)(unsafe.Add(a, _consts[89]))
	p = aA + D*12
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if c != E {
		goto Q
	}
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = b0
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b1) <= uint32(R) {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	j = b2 + R*24
	ae = R
T:
	aK = *(*int32)(unsafe.Add(a, uint32(j+8)))
	switch aK {
	case 0:
		goto f
	default:
	case 12:
		goto U
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+24))
	if cz == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if a3 == 0 {
		goto n
	}
	cA = Fn11553(m, a2, a3, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA != 0 {
		goto f
	}
n:
	l = j
	n = aK
g:
	cC = *(*int32)(unsafe.Add(a, _consts[89]))
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(l0+cD)+12))
	*(*int32)(unsafe.Add(a, uint32(cC+cE*12)+4)) = ae + 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cF == 0 {
		b = l
		f = n
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if s == 0 {
		goto V
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if cI != 0 {
		goto W
	}
	cM = Fn9858(m, s, g+44, g+40, g+36)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(g)+40))
	J = *(*int32)(unsafe.Add(a, uint32(g)+36))
	K = Fn9490(m, J&-8+24)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	a5 = K + 16
	if J != 0 {
		goto X
	}
Y:
	a6 = l0 + cO
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(a6))) = K
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(J+a5))) = uint8(cR)
	b = l
	f = n
	goto c
t:
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	h = an + 8
	ao = bl
	goto u
v:
	if ap == 8 {
		goto N
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aq == 10 {
		goto Z
	}
	as = h
	at = aq
aa:
	switch at&255 - 2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto af
	case 5:
		goto ag
	case 6:
		goto ah
	case 7:
		goto ai
	case 8, 9, 13, 15:
		goto aj
	case 10:
		goto ak
	case 11:
		goto al
	case 12:
		goto am
	case 14:
		goto an
	case 16:
		goto ao
	case 17:
		goto ap
	default:
		au = 8710982
	}
aq:
	d = au
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	Fn11872(m, 2, 8679651, g)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto i
ao:
	au = 8705109
	goto aq
ac:
	d = 8780740
	goto b
ab:
	d = 8800673
	goto b
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	d = 8493992
	goto b
an:
	d = 8896023
	goto b
am:
	d = 8891287
	goto b
ag:
	d = 8414685
	goto b
al:
	d = 8839066
	goto b
ak:
	d = 8839331
	goto b
ai:
	d = 8869551
	goto b
af:
	d = 8758555
	goto b
ae:
	d = 8494133
	goto b
ad:
	d = 8459864
	goto b
ah:
	bn = *(*int32)(unsafe.Add(a, uint32(as)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	d = bp + 16
	goto b
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	as = ar + 8
	at = bm
	goto aa
a:
	return 0
w:
	if uint32(O) <= uint32(u) {
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = u
	z = bv + u<<4
ar:
	X = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if X == 0 {
		goto as
	}
	bw = *(*int32)(unsafe.Add(a, _consts[89]))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l0+bx)+12))
	*(*int32)(unsafe.Add(a, uint32(bw+by*12)+4)) = P + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bz == 0 {
		b = z
		f = X
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = l0 + bA
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = P
	b = z
	f = X
	goto c
as:
	av = P + 1
	if O != av {
		P = av
		z = z + 16
		goto ar
	}
	goto e
y:
	ax = Y + 1
	if ax != O {
		Y = ax
		k = k + 24
		goto x
	}
	goto e
z:
	bH = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(B))) = bH
	b = k
	f = A
	goto c
O:
	i = ay
	goto P
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if D != aB {
		goto at
	}
	Q = E
au:
	if 4294967293 < uint32(Q-1) {
		goto o
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+10)))
	if aG == 255 {
		goto o
	}
	bT = aG - 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+10)) = uint8(bT)
o:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aH != 255 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bV&4 != 0 {
		goto ax
	}
	if uint32(F) <= uint32(q) {
		G = q
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = q
	ad = bY + q*24 + 8
ay:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bZ != 0 {
		G = ac
		goto h
	}
	aJ = ac + 1
	if F != aJ {
		ac = aJ
		ad = ad + 24
		goto ay
	}
az:
	G = F
h:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	goto R
at:
	aC = aB
aA:
	Z = aA + aC*12
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if c == bO {
		goto aB
	}
	aF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if aF != D {
		aC = aF
		goto aA
	}
	Fn11284(m, D)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = bS
	goto au
aB:
	if 4294967293 < uint32(E-1) {
		goto p
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+10)))
	if aD == 255 {
		goto p
	}
	bP = aD - 1
	*(*uint8)(unsafe.Add(a, uint32(E)+10)) = uint8(bP)
p:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if aE != 255 {
		goto aC
	}
aD:
	dL = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dL
	Fn11284(m, D)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = bR
	goto S
aC:
	bQ = aE + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(bQ)
	goto aD
av:
	bU = aH + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(bU)
	goto aw
ax:
	if uint32(F) <= uint32(q) {
		G = q
		goto h
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = q
	ab = bW + q<<4 + 8
aE:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bX != 0 {
		G = aa
		goto h
	}
	aI = aa + 1
	if F != aI {
		aa = aI
		ab = ab + 16
		goto aE
	}
	goto az
f:
	a7 = ae + 1
	cS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(a7) < uint32(cS) {
		j = j + 24
		ae = a7
		goto T
	}
	goto i
U:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	b4 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	b5 = Fn11553(m, b3, b4, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto f
	}
	if H&255 == 10 {
		l = e
		n = H
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+15)))
	if b7&64 != 0 {
		goto aF
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+184))
	aS = *(*int32)(unsafe.Add(a, uint32(ci+(e-v-32)>>2)))
	if aS != 0 {
		goto aG
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+108))
	if aU != 0 {
		goto aH
	}
aI:
	aZ = 0
aJ:
	a0 = aZ
aK:
	w = a0
aL:
	if w == 0 {
		l = e
		n = H
		goto g
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if cm&128 != 0 {
		goto aM
	}
	cu = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if cu&33554431 == 0 {
		l = e
		n = H
		goto g
	}
	x = Fn9465(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = 111669149697
	dM = *(*int64)(unsafe.Add(a, uint32(e)))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cw
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = dM
	a1 = 778
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	Fn10111(m, x+24, w)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	l = e
	n = a1
	goto g
aF:
	r = v
aN:
	af = (e - r - 32) >> 4
	if af < 0 {
		goto q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)+24))
	if b8 <= af {
		goto q
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)+184))
	aM = *(*int32)(unsafe.Add(a, uint32(b9+af<<2)))
	if aM == 0 {
		aR = r
		goto r
	}
	S = aM
j:
	w = S
	goto aL
r:
	cg = Fn11601(m, aR, e)
	a = m.M
	S = cg
	goto j
aO:
	ce = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+184))
	aQ = *(*int32)(unsafe.Add(a, uint32(cf+(e-I-32)>>2)))
	if aQ != 0 {
		S = aQ
		goto j
	}
	aR = I
	goto r
q:
	aN = 0
	ag = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ag < aN {
		S = aN
		goto j
	}
	if 1073741824 <= uint32(ag) {
		goto aP
	}
	I = r
	aP = ag
aQ:
	if aP&1073741824 != 0 {
		r = I
		goto aN
	}
	goto aO
aP:
	ca = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cb = Fn11333(m, 25638692, ca)
	a = m.M
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aO = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	I = aO
	aP = cd
	goto aQ
aG:
	a0 = aS
	goto aK
aH:
	cj = *(*int32)(unsafe.Add(a, uint32(aT)+104))
	T = cj
	aV = aU * 24
aR:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(T+8))))
	if ck != 0 {
		goto aS
	}
aT:
	aX = 24
	aY = aV - aX
	if aY != 0 {
		T = T + aX
		aV = aY
		goto aR
	}
	goto aI
aS:
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	cl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cl == e-v {
		aZ = aW
		goto aJ
	}
	goto aT
aM:
	cn = *(*int32)(unsafe.Add(a, uint32(w)+20))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cp
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = co
	Fn11878(m, 0, 9032719, g+16)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if cr&6 != 0 {
		goto aU
	}
aV:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = ct
	goto d
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cs)+8)) = 0
	goto aV
V:
	cG = *(*int32)(unsafe.Add(a, uint32(j+16)))
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a4 = l0 + cH
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(a4))) = cG
	b = l
	f = n
	goto c
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = l0 + cJ
	*(*int32)(unsafe.Add(a, uint32(ah))) = s
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if cK&64 == 0 {
		cL = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = cL + 1
		*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 262
		b = l
		f = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 6
	b = l
	f = n
	goto c
X:
	base.MemoryCopy(m, a5, cP, J)
	goto Y
L:
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+cV)+8)) = 0
	goto M
m:
	dc = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ai = m.T0[dc].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, _consts[31]))
	if de != 0 {
		goto aW
	}
	if ai == 0 {
		goto e
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if di == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = l0 + dj
	a9 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if a9 != 0 {
		goto aX
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(aj))) = dp
s:
	dq = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	b = ai
	f = dq
	goto c
I:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if c2&6 != 0 {
		goto aY
	}
aZ:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = c4
	goto d
aY:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+c3)+8)) = 0
	goto aZ
J:
	da = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+da)+8)) = 0
	goto K
aW:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if df&6 != 0 {
		goto a0
	}
a1:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = dh
	goto d
a0:
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+dg)+8)) = 0
	goto a1
aX:
	m.T0[a9].(func(*base.Module, int32, int32))(m, i, aj)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, _consts[31]))
	if dl == 0 {
		goto s
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if dm&6 != 0 {
		goto a2
	}
a3:
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = do
	goto d
a2:
	dn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+dn)+8)) = 0
	goto a3
B:
	dr = *(*int32)(unsafe.Add(a, uint32(b)))
	y = Fn9465(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	dt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = dt
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dr
	goto C
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + ak
	if L == b {
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	dv = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = dv + 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if dw == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = dx - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba == 0 {
		goto a4
	}
	bb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bb == 26 {
		goto a5
	}
	bd = t
	be = bb
a6:
	if be&-1008 != 0 {
		goto k
	}
	Fn11215(m, bd)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(L))) = V
	al = ak
	goto l
a4:
	Fn11804(m, t)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = V
	al = ak
	goto l
a5:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if dz&2 == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	bd = bc
	be = dA
	goto a6
F:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto G
}
func Fn11007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bB, h, bC, c, bD, d, i, e, ab, bE, bF, E, F, bG, ac, G int32
	var ad, r, s, bH, ae, bI, bJ, af, H, ag, I, j, ah, bK, ai, bL int32
	var bM, aj, ak, bN, bO, bP, bQ, bR, al, am, bS, bT, bU, bV, t, an int32
	var bW, bX, bY, ao, bZ, ap, b0, aq, ar, u, b1, b2, as, J, k, at int32
	var b3, au, b4, b5, av, aw, b6, b7, b8, b9, ca, ax, ay, cb, cc, cd int32
	var ce, K, az, v, aA, cf, cg, ch, aB, ci, aC, cj, aD, aE, w, ck int32
	var cl, aF, L, l, aG, cm, aH, f, aI, cn, co, N, O, cp, aJ, P int32
	var aK, x, y, cq, aL, cr, cs, aM, Q, aN, R, n, aO, ct, aP, cu int32
	var cv, aQ, aR, cw, cx, cy, cz, cA, aS, aT, cB, cC, cD, cE, cF, aU int32
	var aV, cG, cH, cI, cJ, cK, aW, aX, cL, cM, cN, cO, cP, cQ, o, S int32
	var aY, cR, aZ, T, a0, z, A, cS, a1, cT, cU, a2, U, a3, V, p int32
	var a4, cV, a5, cW, cX, a6, a7, cY, cZ, c0, c1, c2, a8, a9, c3, c4 int32
	var c5, ba, bb, c6, g, bc, c7, c8, W, X, c9, bd, Y, be, B, C int32
	var da, bf, db, dc, bg, Z, bh, aa, q, bi, dd, bj, de, df, bk, bl int32
	var dg, dh, di, dj, dk, bm, bn, dl, dm, dn, bo, bp, do, D, bq, dp int32
	var br, dq, bs, dr, ds, dt, du, bt, dv, dw, bu, bv, dx, dy, dz, dA int32
	var bw, bx, dB, dC, dD, by, dE, dF, bz, bA, dG, dH, dI, dJ, b int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bE, bL, bQ, b4, b9, cn, cu, cz, cE, cJ, cW, c1, c7, de, dj, dv
	_ = dE
	bB = m.G0
	h = bB - 16
	m.G0 = h
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + bD
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i == 6 {
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if bV != 0 {
		goto y
	}
	if uint32(i) <= 2 {
		goto z
	}
	if i != 10 {
		bo = d
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = ba + 8
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+16)))
	if c6 != 6 {
		bo = bb
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bc == 0 {
		goto A
	}
	W = bc
B:
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(X+(c9|W)<<2)))
	if bd == -1 {
		goto C
	}
	Y = bd + X
	be = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if be == g {
		aa = Y
		goto k
	}
	B = Y
	C = be
D:
	da = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if da != W {
		goto d
	}
	if C == 0 {
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	db = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bf != db {
		goto d
	}
	dc = Fn28009(m, C+16, g+16, bf)
	a = m.M
	if dc == 0 {
		aa = B
		goto k
	}
d:
	bg = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bg == -1 {
		goto E
	}
	Z = bg + X
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if bh != g {
		B = Z
		C = bh
		goto D
	}
	aa = Z
k:
	q = aa
l:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bi != 18 {
		goto F
	}
	if q != 0 {
		goto G
	}
	de = 25493620
	df = *(*int32)(unsafe.Add(a, _consts[92]))
	bk = df - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bk == 0 {
		goto H
	}
I:
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if dg != 1 {
		b = bl
		goto a
	}
	dh = Fn10127(m, l0, bl)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto b
	}
	b = dh
a:
	m.G0 = h + 16
	return b
x:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ab == 0 {
		goto J
	}
	E = ab
K:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(F+(bG|E)<<2)))
	if ac == -1 {
		goto L
	}
	G = ac + F
	ad = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ad == e {
		I = G
		goto m
	}
	r = G
	s = ad
M:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bH != E {
		goto e
	}
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae != bI {
		goto e
	}
	bJ = Fn28009(m, s+16, e+16, ae)
	a = m.M
	if bJ == 0 {
		I = r
		goto m
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if af == -1 {
		goto N
	}
	H = af + F
	ag = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ag != e {
		r = H
		s = ag
		goto M
	}
	I = H
m:
	j = I
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah != 18 {
		goto O
	}
	if j != 0 {
		goto P
	}
	bL = 25493620
	bM = *(*int32)(unsafe.Add(a, _consts[92]))
	aj = bM - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aj == 0 {
		goto Q
	}
R:
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if bN != 1 {
		b = ak
		goto a
	}
	bO = Fn10127(m, l0, ak)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	b = bO
	goto a
J:
	bE = Fn11774(m, e)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = bF
	goto K
L:
	j = 0
	goto n
N:
	j = 0
	goto n
S:
	if j == 0 {
		goto T
	}
	bQ = 25493620
	bR = *(*int32)(unsafe.Add(a, _consts[92]))
	al = bR - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if al == 0 {
		goto U
	}
V:
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if bS != 1 {
		b = am
		goto a
	}
	bT = Fn10127(m, l0, am)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto b
	}
	b = bT
	goto a
O:
	if ah == 34 {
		goto S
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto W
	}
	ai = 2
X:
	*(*int32)(unsafe.Add(a, uint32(l0+bK)+8)) = ai
	b = l1 + 28
	goto a
W:
	ai = 3
	goto X
P:
	b = l1 + 56
	goto a
Q:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto R
b:
	return 0
T:
	b = l1 + 56
	goto a
U:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto V
c:
	dC = *(*int32)(unsafe.Add(a, _consts[31]))
	if dC != 0 {
		goto Y
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if by != 18 {
		goto Z
	}
	dE = 25493620
	dF = *(*int32)(unsafe.Add(a, _consts[92]))
	bz = dF - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bz == 0 {
		goto aa
	}
ab:
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if dG != 1 {
		b = bA
		goto a
	}
	dH = Fn10127(m, l0, bA)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
	b = dH
	goto a
ac:
	Fn10099(m, l0)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	goto c
y:
	if i == 4 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch ce {
	case 0:
		goto ac
	default:
		goto c
	case 10:
		goto ae
	}
ad:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	an = 0
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bW&4 != 0 {
		goto af
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+(b0|t)<<2)))
	if aq == -1 {
		J = an
		goto f
	}
	ar = aq
ag:
	u = ar + ap
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if b1 != t {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if b2 != 0 {
		goto o
	}
	k = u
p:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if at != 18 {
		goto ah
	}
	if k != 0 {
		goto ai
	}
	b4 = 25493620
	b5 = *(*int32)(unsafe.Add(a, _consts[92]))
	av = b5 - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if av == 0 {
		goto aj
	}
ak:
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if b6 != 1 {
		b = aw
		goto a
	}
	b7 = Fn10127(m, l0, aw)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	b = b7
	goto a
f:
	k = J
	goto p
af:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(t) < uint32(bX) {
		goto al
	}
am:
	k = 0
	goto p
al:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = bY + t<<4
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if bZ != 0 {
		J = ao
		goto f
	}
	goto am
an:
	J = an
	goto f
o:
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if as != -1 {
		ar = as
		goto ag
	}
	goto an
ao:
	if k == 0 {
		goto ap
	}
	b9 = 25493620
	ca = *(*int32)(unsafe.Add(a, _consts[92]))
	ax = ca - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ax == 0 {
		goto aq
	}
ar:
	cb = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if cb != 1 {
		b = ay
		goto a
	}
	cc = Fn10127(m, l0, ay)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto b
	}
	b = cc
	goto a
ah:
	if at == 34 {
		goto ao
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto as
	}
	au = 2
at:
	*(*int32)(unsafe.Add(a, uint32(l0+b3)+8)) = au
	b = l1 + 28
	goto a
as:
	au = 3
	goto at
ai:
	b = l1 + 56
	goto a
aj:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ak
ap:
	b = l1 + 56
	goto a
aq:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ar
ae:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if az != 6 {
		goto au
	}
	f = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aI == 0 {
		goto av
	}
	N = aI
aw:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(O+(cp|N)<<2)))
	if aJ == -1 {
		goto ax
	}
	P = aJ + O
	aK = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aK == f {
		R = P
		goto q
	}
	x = P
	y = aK
ay:
	cq = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cq != N {
		goto g
	}
	if y == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aL != cr {
		goto g
	}
	cs = Fn28009(m, y+16, f+16, aL)
	a = m.M
	if cs == 0 {
		R = x
		goto q
	}
g:
	aM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aM == -1 {
		goto az
	}
	Q = aM + O
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if aN != f {
		x = Q
		y = aN
		goto ay
	}
	R = Q
q:
	n = R
r:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aO != 18 {
		goto aA
	}
	if n != 0 {
		goto aB
	}
	cu = 25493620
	cv = *(*int32)(unsafe.Add(a, _consts[92]))
	aQ = cv - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aQ == 0 {
		goto aC
	}
aD:
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if cw != 1 {
		b = aR
		goto a
	}
	cx = Fn10127(m, l0, aR)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	b = cx
	goto a
aE:
	if l == 0 {
		goto aF
	}
	cJ = 25493620
	cK = *(*int32)(unsafe.Add(a, _consts[92]))
	aW = cK - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aW == 0 {
		goto aG
	}
aH:
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if cL != 1 {
		b = aX
		goto a
	}
	cM = Fn10127(m, l0, aX)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	b = cM
	goto a
aI:
	if l != 0 {
		goto aJ
	}
	cE = 25493620
	cF = *(*int32)(unsafe.Add(a, _consts[92]))
	aU = cF - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aU == 0 {
		goto aK
	}
aL:
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if cG != 1 {
		b = aV
		goto a
	}
	cH = Fn10127(m, l0, aV)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	b = cH
	goto a
au:
	if az != 4 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(K)+8))
	aA = 0
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cf&4 != 0 {
		goto aM
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+(cj|v)<<2)))
	if aD == -1 {
		L = aA
		goto h
	}
	aE = aD
aN:
	w = aE + aC
	ck = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ck != v {
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if cl != 0 {
		goto s
	}
	l = w
t:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aG == 18 {
		goto aI
	}
	if aG == 34 {
		goto aE
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto aO
	}
	aH = 2
aP:
	*(*int32)(unsafe.Add(a, uint32(l0+cm)+8)) = aH
	b = l1 + 28
	goto a
h:
	l = L
	goto t
aM:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(v) < uint32(cg) {
		goto aQ
	}
aR:
	l = 0
	goto t
aQ:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = ch + v<<4
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+8)))
	if ci != 0 {
		L = aB
		goto h
	}
	goto aR
aS:
	L = aA
	goto h
s:
	aF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aF != -1 {
		aE = aF
		goto aN
	}
	goto aS
aO:
	aH = 3
	goto aP
av:
	cn = Fn11774(m, f)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	N = co
	goto aw
ax:
	n = 0
	goto r
az:
	n = 0
	goto r
aT:
	if n == 0 {
		goto aU
	}
	cz = 25493620
	cA = *(*int32)(unsafe.Add(a, _consts[92]))
	aS = cA - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aS == 0 {
		goto aV
	}
aW:
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if cB != 1 {
		b = aT
		goto a
	}
	cC = Fn10127(m, l0, aT)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	b = cC
	goto a
aA:
	if aO == 34 {
		goto aT
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if n != 0 {
		goto aX
	}
	aP = 2
aY:
	*(*int32)(unsafe.Add(a, uint32(l0+ct)+8)) = aP
	b = l1 + 28
	goto a
aX:
	aP = 3
	goto aY
aB:
	b = l1 + 56
	goto a
aC:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aD
aU:
	b = l1 + 56
	goto a
aV:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aW
aJ:
	b = l1 + 56
	goto a
aK:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aL
aF:
	b = l1 + 56
	goto a
aG:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aH
z:
	if i != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, _consts[31]))
	if cP != 0 {
		cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
		b = cQ
		goto a
	}
aZ:
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(S+(aY|cR)<<2)))
	if aZ == -1 {
		goto a0
	}
	T = aZ + S
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if a0 == o {
		V = T
		goto u
	}
	z = T
	A = a0
a1:
	cS = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if cS != aY {
		goto i
	}
	if A == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if a1 != cT {
		goto i
	}
	cU = Fn28009(m, A+16, o+16, a1)
	a = m.M
	if cU == 0 {
		V = z
		goto u
	}
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if a2 == -1 {
		goto a2
	}
	U = a2 + S
	a3 = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if a3 != o {
		z = U
		A = a3
		goto a1
	}
	V = U
u:
	p = V
v:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 != 18 {
		goto a3
	}
	if p != 0 {
		goto a4
	}
	cW = 25493620
	cX = *(*int32)(unsafe.Add(a, _consts[92]))
	a6 = cX - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if a6 == 0 {
		goto a5
	}
a6:
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if cY != 1 {
		b = a7
		goto a
	}
	cZ = Fn10127(m, l0, a7)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	b = cZ
	goto a
a0:
	p = 0
	goto v
a2:
	p = 0
	goto v
a7:
	if p == 0 {
		goto a8
	}
	c1 = 25493620
	c2 = *(*int32)(unsafe.Add(a, _consts[92]))
	a8 = c2 - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if a8 == 0 {
		goto a9
	}
ba:
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if c3 != 1 {
		b = a9
		goto a
	}
	c4 = Fn10127(m, l0, a9)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	b = c4
	goto a
a3:
	if a4 == 34 {
		goto a7
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if p != 0 {
		goto bb
	}
	a5 = 2
bc:
	*(*int32)(unsafe.Add(a, uint32(l0+cV)+8)) = a5
	b = l1 + 28
	goto a
bb:
	a5 = 3
	goto bc
a4:
	b = l1 + 56
	goto a
a5:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto a6
a8:
	b = l1 + 56
	goto a
a9:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ba
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	bp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bp == 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = do + 20
	bq = bp * 24
bd:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(D-12))))
	if dp == 0 {
		goto w
	}
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	dq = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if dq&64 != 0 {
		goto be
	}
	bs = 262
bf:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bs
	dr = Fn11685(m, bo, h)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	if dr != 0 {
		goto w
	}
	dt = *(*int32)(unsafe.Add(a, _consts[31]))
	if dt != 0 {
		goto bg
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bt == 18 {
		goto bh
	}
	if bt == 34 {
		goto bi
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+dA)+8)) = 3
	b = l1 + 28
	goto a
A:
	c7 = Fn11774(m, g)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = c8
	goto B
C:
	q = 0
	goto l
E:
	q = 0
	goto l
bj:
	if q == 0 {
		goto bk
	}
	dj = 25493620
	dk = *(*int32)(unsafe.Add(a, _consts[92]))
	bm = dk - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bm == 0 {
		goto bl
	}
bm:
	dl = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if dl != 1 {
		b = bn
		goto a
	}
	dm = Fn10127(m, l0, bn)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	b = dm
	goto a
F:
	if bi == 34 {
		goto bj
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto bn
	}
	bj = 2
bo:
	*(*int32)(unsafe.Add(a, uint32(l0+dd)+8)) = bj
	b = l1 + 28
	goto a
bn:
	bj = 3
	goto bo
G:
	b = l1 + 56
	goto a
H:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto I
bk:
	b = l1 + 56
	goto a
bl:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto bm
bh:
	b = l1 + 56
	goto a
w:
	bw = 24
	bx = bq - bw
	if bx != 0 {
		D = D + bw
		bq = bx
		goto bd
	}
	goto c
be:
	bs = 6
	goto bf
bg:
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = du
	goto a
bi:
	dv = 25493620
	dw = *(*int32)(unsafe.Add(a, _consts[92]))
	bu = dw - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bu == 0 {
		goto bp
	}
bq:
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if dx != 1 {
		b = bv
		goto a
	}
	dy = Fn10127(m, l0, bv)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	b = dy
	goto a
bp:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto bq
Y:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = dD
	goto a
br:
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+dJ)+8)) = 2
	b = l1 + 28
	goto a
Z:
	if by != 34 {
		goto br
	}
	b = l1 + 56
	goto a
aa:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ab
}
func Fn11592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, i, bJ, bK, bL, bM, aK, aL, bN, bO, U, V, bP, aM, W int32
	var aN, w, x, bQ, aO, bR, bS, aP, X, aQ, Y, y, bT, bU, r, p int32
	var aR, aS, Z, aa, ab, bV, aT, ac, e, bW, z, aU, A, aV, ad, bX int32
	var bY, o, ae, bZ, b0, af, aW, aX, B, aY, C, ag, aZ, h, D, b1 int32
	var b2, ah, a0, j, a1, E, ai, a2, b3, b4, F, G, b5, b6, aj, b7 int32
	var a3, ak, al, am, a4, a5, a6, an, a7, ao, b8, k, b9, ca, cb, a8 int32
	var cc, cd, ce, a9, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, H int32
	var cq, t, u, cr, cs, ba, ct, bb, bc, I, ap, aq, bd, cu, cv, ar int32
	var as, cw, be, at, bf, J, K, cx, bg, cy, cz, bh, au, bi, av, s int32
	var cA, cB, q, bj, cC, cD, bk, cE, cF, bl, L, N, aw, cG, cH, cI int32
	var cJ, cK, cL, O, cM, cN, cO, cP, cQ, cR, cS, cT, cU, l, cV, cW int32
	var cX, cY, cZ, bm, bn, c0, bo, c1, ax, c2, c3, bp, c4, ay, bq, c5 int32
	var c6, az, aA, c7, br, aB, bs, P, Q, c8, bt, c9, da, bu, aC, bv int32
	var aD, R, bw, f, bx, db, dc, by, bz, aE, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, aF, do, dp, dq, bA, dr, ds, g, bB, dt, du int32
	var dv, bC, bD, aG, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, n, dG int32
	var d, dH, dI, bE, dJ, dK, dL, S, aH, dM, dN, v, dO, dP, dQ, T int32
	var dR, bF, dS, dT, dU, dV, dW, c int32
	var aI, dX, bG, aJ, dY, bH float64
	_, _, _ = bN, cu, c5
	bI = m.G0
	b = bI - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 == 0 {
		goto y
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i != bJ {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = bK
	a1 = bL
M:
	if 16 <= j {
		t = j
		goto f
	}
	if j < 0 {
		goto N
	}
	if j == 0 {
		goto g
	}
	k = a1
z:
	if l2 == 2 {
		goto O
	}
	cb = *(*int32)(unsafe.Add(a, uint32(k)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if a8 == 0 {
		goto P
	}
	ch = Fn11559(m, k, l1, a8, l0, b+32)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto Q
	}
	if l2 == 1 {
		goto R
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	switch cn - 1 {
	case 0:
		H = 0
		goto n
	default:
	case 9:
		goto S
	}
	H = 1
n:
	Fn11805(m, b+32)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	c = H
b:
	m.G0 = b + 48
	return c
o:
	aH = 0
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(dM) < 1073741824 {
		c = aH
		goto b
	}
	if S != 0 {
		goto T
	}
U:
	v = Fn11500(m, l0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if v == 0 {
		c = aH
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+212))
	if dQ == 0 {
		goto A
	}
	T = Fn11555(m, v, l1)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if bF&8 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bF | 8
	dS = Fn11592(m, v, l1, l2, l3)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = dU & -9
	c = dS
	goto b
B:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cG&-1073741824 != 1073741824 {
		goto p
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if cH&64 != 0 {
		goto V
	}
	O = l0
W:
	cM = *(*int32)(unsafe.Add(a, uint32(O)+16))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+19)))
	if cN&64 == 0 {
		goto p
	}
	cO = Fn11555(m, O, l1)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	if cQ&8 == 0 {
		goto p
	}
	cR = Fn11592(m, O, l1, l2, l3)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	c = cR
	goto b
h:
	N = L
	aw = 0
	goto B
e:
	bj = 1
	if l2 == bj {
		goto X
	}
	if 0 < l2 {
		c = bj
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bk == 10 {
		goto Y
	}
	bl = bk
Z:
	c = base.B2i32(bl&255 != 1)
	goto b
q:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bd == 0 {
		goto aa
	}
	ar = bd
ab:
	as = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	be = *(*int32)(unsafe.Add(a, uint32(as+(cw|ar)<<2)))
	if be == -1 {
		goto ac
	}
	at = be + as
	bf = *(*int32)(unsafe.Add(a, uint32(at)+20))
	if bf == l1 {
		av = at
		goto C
	}
	J = at
	K = bf
ad:
	cx = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if cx != ar {
		goto r
	}
	if K == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bg != cy {
		goto r
	}
	cz = Fn28009(m, K+16, l1+16, bg)
	a = m.M
	if cz == 0 {
		av = J
		goto C
	}
r:
	bh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if bh == -1 {
		goto ae
	}
	au = bh + as
	bi = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if bi != l1 {
		J = au
		K = bi
		goto ad
	}
	av = au
C:
	s = av
D:
	if s == 0 {
		L = ap
		goto h
	}
	if l3 == 0 {
		q = s
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aq)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cB - s - 2
	q = s
	goto e
s:
	bb = -1
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bc == 0 {
		L = bb
		goto h
	}
	I = bc
	ap = bb
	aq = l0 + 24
	goto q
t:
	if l3 == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto s
g:
	ba = 0
	ct = *(*int32)(unsafe.Add(a, _consts[31]))
	if ct == ba {
		L = ba
		goto h
	}
	c = 0
	goto b
f:
	u = l0 + t
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if cr != 0 {
		q = u
		goto e
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	if cs&1 == 0 {
		N = t
		aw = u
		goto B
	}
	S = u
	goto o
y:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if bM != 0 {
		goto af
	}
ag:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bT != 0 {
		goto t
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bU != 0 {
		goto g
	}
	goto t
ah:
	r = *(*int32)(unsafe.Add(a, uint32(y)))
	p = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if p&14 == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, _consts[94]))
	if aR == 0 {
		goto ai
	}
	e = aR
aj:
	bW = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bW == e {
		goto u
	}
	if p&8 != 0 {
		goto ak
	}
al:
	if p&4 != 0 {
		goto am
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+32))
	af = *(*int32)(unsafe.Add(a, uint32(b0)+20))
	if e == 0 {
		goto an
	}
	aW = 1
	if af == e {
		ag = aW
		goto E
	}
	aX = af
ao:
	B = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if B != 0 {
		goto ap
	}
aq:
	if B != 0 {
		ag = aW
		goto E
	}
	aY = e
ar:
	C = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if af != C {
		goto as
	}
at:
	ag = base.B2i32(C != 0)
E:
	aZ = ag
au:
	if aZ == 0 {
		goto g
	}
	h = r
	D = p
v:
	if D&16 != 0 {
		goto s
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if b1 != 0 {
		goto av
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if b2&33554431 != 0 {
		goto aw
	}
	ah = 0
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if l3 != 0 {
		goto ay
	}
az:
	j = a0
	a1 = ah
	goto M
af:
	aK = i + 88
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aL == 0 {
		goto aA
	}
	U = aL
aB:
	V = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(V+(bP|U)<<2)))
	if aM == -1 {
		goto aC
	}
	W = aM + V
	aN = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if aN == l1 {
		Y = W
		goto F
	}
	w = W
	x = aN
aD:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bQ != U {
		goto w
	}
	if x == 0 {
		goto w
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aO != bR {
		goto w
	}
	bS = Fn28009(m, x+16, l1+16, aO)
	a = m.M
	if bS == 0 {
		Y = w
		goto F
	}
w:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aP == -1 {
		goto aE
	}
	X = aP + V
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aQ != l1 {
		w = X
		x = aQ
		goto aD
	}
	Y = X
F:
	y = Y
G:
	if y != 0 {
		goto ah
	}
	goto ag
aA:
	bN = Fn11774(m, l1)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = bO
	goto aB
aC:
	y = 0
	goto G
aE:
	y = 0
	goto G
u:
	h = r
	D = p
	goto v
ai:
	aS = *(*int32)(unsafe.Add(a, _consts[95]))
	if aS != 0 {
		goto aF
	}
aG:
	ac = 0
H:
	e = ac
	goto aj
aF:
	Z = aS
aH:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aa != 0 {
		goto aI
	}
aJ:
	aT = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if aT != 0 {
		Z = aT
		goto aH
	}
	goto aG
aI:
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bV != 1 {
		ac = ab
		goto H
	}
	if ab != 0 {
		ac = ab
		goto H
	}
	goto aJ
ak:
	z = 0
	if e == z {
		o = z
		goto i
	}
	if e == i {
		o = z
		goto i
	}
	aU = i
aK:
	A = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if A != 0 {
		goto aL
	}
aM:
	if A == 0 {
		o = z
		goto i
	}
	aV = Fn11331(m, e+88, l1)
	a = m.M
	if aV == 0 {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aV)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if bX&4 == 0 {
		goto I
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if bY == e {
		o = ad
		goto i
	}
I:
	o = 0
i:
	if o != 0 {
		goto aN
	}
aO:
	if p&1 != 0 {
		goto u
	}
	goto al
aL:
	if e != A {
		aU = A
		goto aK
	}
	goto aM
aN:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p&16 != 0 {
		h = o
		D = ae
		goto v
	}
	if ae&16 == 0 {
		h = o
		D = ae
		goto v
	}
	goto aO
am:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if bZ != i {
		goto t
	}
	goto g
an:
	aZ = 0
	goto au
ap:
	if e != B {
		aX = B
		goto ao
	}
	goto aq
as:
	if C != 0 {
		aY = C
		goto ar
	}
	goto at
av:
	if l3 == 0 {
		k = h
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	k = h
	goto z
aw:
	ah = h
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	goto az
N:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if E == 0 {
		L = j
		goto h
	}
	ai = l0 + 24
	if j == -1 {
		goto aP
	}
	a2 = -2 - j
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if uint32(b3*24) <= uint32(a2) {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	F = b4 + a2
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if G == l1 {
		q = F
		goto e
	}
	if G == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b5 != b6 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(G)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aj != b7 {
		goto j
	}
	a3 = 16
	ak = 0
	if aj == ak {
		ao = ak
		goto J
	}
	al = G + a3
	am = l1 + a3
	a4 = aj
aQ:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a5 == a6 {
		goto aR
	}
	ao = a5 - a6
J:
	if ao == 0 {
		q = F
		goto e
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
	b8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	I = b8
	ap = j
	aq = ai
	goto q
aP:
	I = E
	ap = -1
	aq = ai
	goto q
aR:
	an = 1
	a7 = a4 - an
	if a7 != 0 {
		al = al + an
		am = am + an
		a4 = a7
		goto aQ
	}
	ao = ak
	goto J
O:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if b9&2 != 0 {
		c = 1
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)))
	t = ca
	goto f
P:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	if cc&2 == 0 {
		cg = *(*int32)(unsafe.Add(a, uint32(k)))
		t = cg
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	a9 = 0
	Fn11878(m, a9, 9032893, b)
	a = m.M
	cf = m.ExcPending
	if cf == 0 {
		c = a9
		goto b
	}
a:
	return 0
Q:
	cj = *(*int32)(unsafe.Add(a, _consts[31]))
	if cj != 0 {
		c = 0
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(k)))
	t = ck
	goto f
R:
	cl = Fn11668(m, b+32)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	H = cl
	goto n
S:
	co = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co)+16)))
	H = base.B2i32(cp != 1)
	goto n
aa:
	cu = Fn11774(m, l1)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = cv
	goto ab
ac:
	s = 0
	goto D
ae:
	s = 0
	goto D
X:
	cC = Fn11668(m, q)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	c = cC
	goto b
Y:
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+16)))
	bl = cF
	goto Z
p:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+212))
	if cU == 0 {
		S = aw
		goto o
	}
	if l2 == 2 {
		c = 0
		goto b
	}
	l = Fn11555(m, l0, l1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if cW&8 != 0 {
		S = aw
		goto o
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = cX + 1
	cY = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = cY | 8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cZ&64 != 0 {
		goto aS
	}
	bm = 262
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(bn)+212))
	bo = 0
	Fn10039(m, c0, l0, bn, b+16, 1, b+32, bo, bo)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ax = Fn11668(m, b+16)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if l2 != 1 {
		d = ax
		goto c
	}
	if ax == 0 {
		d = ax
		goto c
	}
	if 16 <= N {
		goto aU
	}
	if 0 <= N {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ay == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bq == 0 {
		goto aV
	}
	az = bq
aW:
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aA+(c7|az)<<2)))
	if br == -1 {
		goto aX
	}
	aB = br + aA
	bs = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if bs == l1 {
		aD = aB
		goto K
	}
	P = aB
	Q = bs
aY:
	c8 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if c8 != az {
		goto x
	}
	if Q == 0 {
		goto x
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if bt != c9 {
		goto x
	}
	da = Fn28009(m, Q+16, l1+16, bt)
	a = m.M
	if da == 0 {
		aD = P
		goto K
	}
x:
	bu = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if bu == -1 {
		goto aZ
	}
	aC = bu + aA
	bv = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	if bv != l1 {
		P = aC
		Q = bv
		goto aY
	}
	aD = aC
K:
	R = aD
L:
	if R == 0 {
		goto k
	}
	bw = R
a0:
	f = bw
a1:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bx != 10 {
		goto a2
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	f = dn + 8
	goto a1
V:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cJ = Fn11333(m, 25638692, cI)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	O = cL
	goto W
aS:
	bm = 6
	goto aT
c:
	dH = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dH & -9
	dI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = dI - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = bE
	if bE == 0 {
		goto a3
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dK&-1008 != 0 {
		c = d
		goto b
	}
	Fn11215(m, l0)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	c = d
	goto b
k:
	aF = 0
	do = *(*int32)(unsafe.Add(a, _consts[31]))
	if do != 0 {
		d = aF
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+200))
	if dq == 0 {
		d = aF
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if bA&1 != 0 {
		d = aF
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bA | 1
	Fn11560(m, l0, l1, b+16)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ds & -2
	g = b + 16
a4:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if base.B2i32(bB != 10) == 0 {
		goto a5
	}
	switch bB - 3 {
	case 0:
		goto l
	case 1:
		goto a6
	case 2:
		goto a7
	case 3:
		goto a8
	case 4:
		goto a9
	case 5:
		goto ba
	case 6:
		goto bb
	default:
	}
bc:
	n = 0
d:
	Fn11805(m, b+16)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	d = n
	goto c
aU:
	bp = l0 + N
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	if c4 != 0 {
		bw = bp
		goto a0
	}
	goto k
aV:
	c5 = Fn11774(m, l1)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = c6
	goto aW
aX:
	R = 0
	goto L
aZ:
	R = 0
	goto L
a2:
	switch bx - 3 {
	case 0:
		goto m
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
	default:
	}
bj:
	d = 0
	goto c
bi:
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	d = base.B2i32(dm != 0)
	goto c
bh:
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+20))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if di == 3283 {
		goto bk
	}
	dj = Fn11669(m, f)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	d = dj
	goto c
bg:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	df = *(*int32)(unsafe.Add(a, uint32(de)+24))
	d = base.B2i32(df != 0)
	goto c
m:
	d = 1
	goto c
bf:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	if 1 < uint32(bz) {
		goto m
	}
	aE = 0
	if bz == aE {
		d = aE
		goto c
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(by)+16)))
	if dd == 48 {
		d = aE
		goto c
	}
	goto m
be:
	aI = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_ne(aI, aI) != 0 {
		goto bl
	}
	bG = aI
bm:
	if base.F64_ne(bG, float64(0)) != 0 {
		goto m
	}
	goto bj
bd:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	d = base.B2i32(db != 0)
	goto c
bl:
	Fn11645(m, 18)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dX = *(*float64)(unsafe.Add(a, uint32(f)))
	bG = dX
	goto bm
bk:
	d = 1
	goto c
a5:
	dt = *(*int32)(unsafe.Add(a, uint32(g)))
	g = dt + 8
	goto a4
bb:
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	n = base.B2i32(dF != 0)
	goto d
ba:
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if dB == 3283 {
		goto bn
	}
	dC = Fn11669(m, g)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	n = dC
	goto d
a9:
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+24))
	n = base.B2i32(dy != 0)
	goto d
l:
	n = 1
	goto d
a8:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if 1 < uint32(bD) {
		goto l
	}
	aG = 0
	if bD == aG {
		n = aG
		goto d
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+16)))
	if dw == 48 {
		n = aG
		goto d
	}
	goto l
a7:
	aJ = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_ne(aJ, aJ) != 0 {
		goto bo
	}
	bH = aJ
bp:
	if base.F64_ne(bH, float64(0)) != 0 {
		goto l
	}
	goto bc
a6:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	n = base.B2i32(du != 0)
	goto d
bo:
	Fn11645(m, 18)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dY = *(*float64)(unsafe.Add(a, uint32(g)))
	bH = dY
	goto bp
bn:
	n = 1
	goto d
a3:
	Fn11600(m, l0)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	c = d
	goto b
T:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+12)))
	if dN&4 == 0 {
		c = aH
		goto b
	}
	goto U
A:
	dV = Fn11592(m, v, l1, l2, l3)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	c = dV
	goto b
}
func Fn11815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var z, bb, i, c, n, Y, Z, t, bc, aa, d, ab, bd, ac, be, bf int32
	var A, ad, ae, af, o, bg, ag, p, bh, ah, j, u, B, bi, bj, bk int32
	var bl, bm, v, bn, bo, bp, bq, ai, br, bs, bt, aj, ak, bu, bv, q int32
	var bw, al, C, bx, D, am, an, ao, by, e, E, F, bz, ap, bA, bB int32
	var bC, bD, bE, aq, bF, bG, bH, bI, G, H, I, ar, as, at, J, au int32
	var K, L, av, aw, bJ, bK, r, h, bL, bM, bN, bO, bP, ax, bQ, bR int32
	var ay, f, az, aA, bS, N, aB, s, aC, bT, bU, bV, aD, aE, aF, bW int32
	var bX, aG, aH, bY, aI, O, bZ, aJ, b0, aK, b1, P, b2, aL, aM, b3 int32
	var aN, aO, l, b4, b5, w, x, aP, b6, aQ, aR, k, aS, aT, b7, Q int32
	var R, S, aU, aV, aW, T, aX, U, aY, V, b8, aZ, g, a0, W, b9 int32
	var X, a1, y, a2, a3, ca, cb, a4, a5, cc, a6, cd, ce, b int32
	var a7, a8, cf, a9, ba, cg, ch, ci int64
	_ = bw
	z = 0
	bb = m.G0
	i = bb - 160
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = z
	base.MemoryFill(m, i+8, z, int32(144))
	if uint32(l1) < uint32(l2) {
		goto t
	}
u:
	if l7 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	b = l1
a:
	m.G0 = i + 160
	return b
d:
	aj = l0 + c
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
	if l1 == ak {
		goto e
	}
	if l5 == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, _consts[96]))
	if bu == 0 {
		goto e
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	if a7 == 0 {
		goto w
	}
	ba = a7
x:
	al = -2128831035
	C = l0
y:
	bx = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	D = bx ^ al*16777619
	am = C + 1
	if uint32(am) < uint32(aj) {
		al = D
		C = am
		goto y
	}
	an = D & 1023 << 2
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[97])))
	if ao == 0 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, _consts[98]))
	e = ao
	E = an + 25644524
	F = by
A:
	if F == 0 {
		goto g
	}
	cg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if ba <= cg {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bA == bB {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, _consts[99]))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	aq = bD - (ap + bE) - 34
C:
	*(*int32)(unsafe.Add(a, _consts[99])) = aq
	Fn28045(m, e)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, _consts[98]))
	L = E
	av = bF
D:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	if aw != 0 {
		e = aw
		E = L
		F = av
		goto A
	}
e:
	if l5 == 0 {
		r = z
		goto h
	}
z:
	bJ = Fn12074(m, l0, i+8)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	if 0 <= bJ {
		r = 1
		goto h
	}
	if l5 == 2 {
		b = -1
		goto a
	}
	r = 0
h:
	h = c + 1
	if uint32(h) < 32769 {
		goto E
	}
	bL = Fn9490(m, h)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	f = bL
F:
	az = 0
	aA = base.B2i32(h == az)
	if aA == az {
		goto G
	}
H:
	if r == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)+32))
	N = bS & 61440
	if N == 40960 {
		goto I
	}
	aL = base.B2i32(N == 16384)
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = aL
	if l7 != 0 {
		goto J
	}
K:
	if n&base.B2i32(N != 16384) == 0 {
		goto i
	}
	aM = -1
	if uint32(h) < 32769 {
		b = aM
		goto a
	}
	Fn9443(m, f)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	b = aM
	goto a
L:
	af = 1
	o = Fn11815(m, l0, l1, d-af, l3, l4, l5, af, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if uint32(o) <= uint32(l1) {
		goto j
	}
	if o == -1 {
		goto j
	}
	ag = o - 1
	if uint32(ag) <= uint32(l1) {
		goto M
	}
	p = ag
N:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p))))
	if bh == 47 {
		goto O
	}
	ah = p - 1
	if uint32(l1) < uint32(ah) {
		p = ah
		goto N
	}
	j = l1
	u = A
k:
	if l1 != 0 {
		b = j
		goto a
	}
	if j == 0 {
		goto P
	}
	v = l0 + u
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bn != 46 {
		b = j
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	if bo != 46 {
		b = j
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(v+2))))
	if bp != 47 {
		b = j
		goto a
	}
	bq = 11822
	*(*uint16)(unsafe.Add(a, uint32(v+3))) = uint16(bq)
	ai = u + 5
	br = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+ai))) = uint8(br)
	b = ai
	goto a
t:
	c = l2
	n = l6
Q:
	Y = c - 1
	if uint32(l1) < uint32(Y) {
		goto R
	}
	Z = Y
S:
	t = c
T:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t-1))))
	if bc == 47 {
		d = t
		goto U
	}
	aa = t - 1
	if uint32(l1) < uint32(aa) {
		t = aa
		goto T
	}
	d = Z
U:
	if c == d {
		goto l
	}
	ab = d + 1
	if c == ab {
		goto V
	}
	ac = ab
W:
	if d+2 != c {
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if be != 46 {
		goto d
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ac))))
	if bf != 46 {
		goto d
	}
	if l7 != 0 {
		goto X
	}
Y:
	A = l1 + 1
	if uint32(A) < uint32(d) {
		goto L
	}
	if l1 != 0 {
		goto Z
	}
	ad = c
aa:
	b = ad
	goto a
R:
	Z = l1
	goto S
l:
	ae = d - base.B2i32(d != 0)
	if uint32(l1) < uint32(ae) {
		c = ae
		n = 1
		goto Q
	}
	goto u
V:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if bd == 46 {
		goto l
	}
	ac = c
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 1
	goto Y
Z:
	ad = l1
	goto aa
v:
	b = l1
	goto a
j:
	if l1|o != 0 {
		b = o
		goto a
	}
	bs = 47
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(bs)
	bt = 11822
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bt)
	b = 2
	goto a
b:
	return 0
M:
	j = l1
	u = A
	goto k
O:
	j = p
	u = p + 1
	goto k
P:
	B = 0
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bi != 46 {
		b = B
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bj != 46 {
		b = B
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bk != 47 {
		b = B
		goto a
	}
	bl = 47
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(bl)
	bm = 11822
	*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(bm)
	b = 5
	goto a
E:
	ay = i - (c+16)&-16
	m.G0 = ay
	f = ay
	goto F
ab:
	if n&1 != 0 {
		goto ac
	}
ad:
	if l7 != 0 {
		goto ae
	}
af:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	ax = bP + 1
	if ax != 0 {
		goto ag
	}
ah:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+26)))
	b = bR
	goto a
w:
	bv = m.G0
	q = bv - 16
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	a8 = 1000000000
	bw = Fn27780(m, 0, a8, q+8)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(q)+8))
	a9 = base.I64_div_u_s(cf, a8)
	m.G0 = q + 16
	*(*int64)(unsafe.Add(a, uint32(l4))) = a9
	ba = a9
	goto x
g:
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if D != bG {
		goto m
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	if c != bH {
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = 0
	if c == G {
		K = G
		goto n
	}
	H = l0
	I = bI
	ar = c
ai:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if as == at {
		goto aj
	}
	K = as - at
n:
	if K == 0 {
		goto ab
	}
m:
	L = e + 12
	av = F
	goto D
B:
	bC = *(*int32)(unsafe.Add(a, _consts[99]))
	aq = bC - ap - 33
	goto C
aj:
	J = 1
	au = ar - J
	if au != 0 {
		H = H + J
		I = I + J
		ar = au
		goto ai
	}
	K = G
	goto n
ac:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if bN&1 == 0 {
		b = -1
		goto a
	}
	goto ad
ae:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = bO & 1
	goto af
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	base.MemoryCopy(m, l0, bQ, ax)
	goto ah
G:
	base.MemoryCopy(m, f, l0, h)
	goto H
f:
	aS = 0
	if base.B2i32(l1 == aS)|base.B2i32(r == aS) != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, _consts[96]))
	if aT == 0 {
		goto c
	}
	ch = *(*int64)(unsafe.Add(a, uint32(l4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+156))
	if c != k {
		goto o
	}
	Q = 0
	if c == Q {
		U = Q
		goto p
	}
	R = f
	S = l0
	aU = c
ak:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aV == aW {
		goto al
	}
	U = aV - aW
p:
	if U != 0 {
		goto o
	}
	aY = 0
	V = c + 33
am:
	b8 = *(*int32)(unsafe.Add(a, _consts[99]))
	aZ = V + b8
	if aT < aZ {
		goto c
	}
	g = Fn28044(m, V)
	a = m.M
	if g == 0 {
		goto c
	}
	a0 = -2128831035
	W = f
an:
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	X = b9 ^ a0*16777619
	a1 = W + 1
	if uint32(a1) < uint32(c+f) {
		a0 = X
		W = a1
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	y = g + 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	if aA == 0 {
		goto ao
	}
ap:
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(c)
	if aY == 0 {
		goto aq
	}
	a2 = y + h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a2
	a3 = k + 1
	if a3 != 0 {
		goto ar
	}
as:
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	a4 = ca
	a5 = cb & -2
at:
	*(*uint16)(unsafe.Add(a, uint32(g)+26)) = uint16(k)
	*(*int32)(unsafe.Add(a, _consts[99])) = aZ
	cc = a5 | base.B2i32(0 < b7)
	*(*uint8)(unsafe.Add(a, uint32(g)+28)) = uint8(cc)
	ci = int64(*(*int32)(unsafe.Add(a, _consts[98])))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ch + ci
	a6 = a4 & 1023 << 2
	cd = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[97]))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cd
c:
	if 32769 <= uint32(h) {
		goto au
	}
q:
	b = k
	goto a
i:
	if uint32(l1+1) < uint32(d) {
		goto av
	}
	x = l1
aw:
	if uint32(c+x) < uint32(d+4095) {
		goto ax
	}
ay:
	aP = -1
	if uint32(h) < 32769 {
		b = aP
		goto a
	}
	Fn9443(m, f)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	b = aP
	goto a
I:
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aB + 1
	if aB <= 31 {
		goto az
	}
aA:
	aC = -1
	if uint32(h) < 32769 {
		b = aC
		goto a
	}
	Fn9443(m, f)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	b = aC
	goto a
aB:
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+s))) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if bV == 47 {
		goto aC
	}
	aG = d + s
	if 4095 <= uint32(aG) {
		goto aD
	}
	aI = s + 1
	if aI != 0 {
		goto aE
	}
aF:
	O = d - 1
	if O != 0 {
		goto aG
	}
aH:
	bZ = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+O))) = uint8(bZ)
	aJ = Fn11815(m, l0, l1, aG, l3, l4, l5, n&1, i+156)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto b
	}
	if aJ != -1 {
		P = aJ
		goto r
	}
	aK = -1
	if uint32(h) < 32769 {
		b = aK
		goto a
	}
	Fn9443(m, f)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	b = aK
	goto a
az:
	s = Fn27808(m, f, l0, 4096)
	a = m.M
	if s != -1 {
		goto aB
	}
	goto aA
r:
	if l7 == 0 {
		k = P
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+156))
	*(*int32)(unsafe.Add(a, uint32(l7))) = b2
	k = P
	goto f
aC:
	aD = -1
	aE = 1
	aF = Fn11815(m, l0, aE, s, l3, l4, l5, n&aE, i+156)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if aF != -1 {
		P = aF
		goto r
	}
	if uint32(h) < 32769 {
		b = aD
		goto a
	}
	Fn9443(m, f)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	b = aD
	goto a
aD:
	aH = -1
	if uint32(h) < 32769 {
		b = aH
		goto a
	}
	Fn9443(m, f)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	b = aH
	goto a
aE:
	base.MemoryCopy(m, l0+d, l0, aI)
	goto aF
aG:
	base.MemoryCopy(m, l0, f, O)
	goto aH
J:
	*(*int32)(unsafe.Add(a, uint32(l7))) = aL
	goto K
ax:
	aQ = c - d
	aR = aQ + 1
	if aR != 0 {
		goto aI
	}
aJ:
	k = x + aQ
	goto f
av:
	aN = 1
	if r != 0 {
		goto aK
	}
	aO = l5
aL:
	l = Fn11815(m, l0, l1, d-aN, l3, l4, aO, 1, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	if uint32(l) <= uint32(l1) {
		w = l
		goto s
	}
	if l == -1 {
		w = l
		goto s
	}
	b5 = 47
	*(*uint8)(unsafe.Add(a, uint32(l0+l))) = uint8(b5)
	w = l + 1
s:
	if w == -1 {
		goto ay
	}
	x = w
	goto aw
aK:
	aO = aN
	goto aL
aI:
	base.MemoryCopy(m, l0+x, d+f, aR)
	goto aJ
o:
	aY = 1
	V = c + k + 34
	goto am
al:
	T = 1
	aX = aU - T
	if aX != 0 {
		R = R + T
		S = S + T
		aU = aX
		goto ak
	}
	U = Q
	goto p
ao:
	base.MemoryCopy(m, y, f, h)
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	a4 = X
	a5 = 0
	goto at
ar:
	base.MemoryCopy(m, a2, l0, a3)
	goto as
au:
	Fn9443(m, f)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	goto q
	goto q
}
func Fn13750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, aY, b, r, Y, Z, aZ, z, a0, a1, aa, a2, a3, ab, a4, a5 int32
	var ac, a6, a7, a8, ad, a9, ba, ae, bb, af, bc, bd, A, be, bf, bg int32
	var ag, bh, bi, j, bj, bk, ah, bl, bm, bn, bo, ai, bp, aj, ak, s int32
	var i, d, B, t, bq, br, al, bs, C, bt, l, bu, bv, bw, am, bx int32
	var by, an, bz, n, bA, bB, bC, bD, bE, bF, bG, bH, bI, ao, bJ, bK int32
	var u, bL, ap, aq, bM, bN, bO, bP, ar, bQ, bR, bS, bT, bU, as, bV int32
	var at, au, bW, bX, bY, D, bZ, b0, b1, av, b2, aw, ax, b3, b4, b5 int32
	var E, b6, F, G, H, I, J, K, L, N, v, O, o, P, Q, w int32
	var R, x, S, T, U, f, b7, b8, ay, b9, az, ca, cb, cc, aA, cd int32
	var ce, cf, cg, V, ch, ci, aB, cj, aC, aD, aE, ck, cl, aF, cm, cn int32
	var co, cp, aG, cq, k, aH, cr, cs, ct, cu, aI, cv, cw, aJ, cx, aK int32
	var aL, cy, cz, aM, aN, cA, cB, cC, cD, aO, cE, cF, cG, cH, cI, p int32
	var y, cJ, cK, cL, cM, aP, cN, aQ, aR, cO, cP, W, cQ, cR, cS, cT int32
	var aS, cU, cV, cW, cX, cY, cZ, c0, aT, aU, c1, c2, c3, c4, X, c5 int32
	var c6, c7, c8, c9, da, g, h, e, aV, db, aW, dc, dd, de, df, q int32
	var dg, dh, aX, di int32
	c = 0
	aY = m.G0
	b = aY - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 240
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16
	Y = 18
	Z = 33
	if base.B2i32(l1&Y != Y)&base.B2i32(l1&Z != Z) == c {
		goto t
	}
	if l1&128 != 0 {
		goto u
	}
	v = c
	O = c
	o = l0 + 1144
	P = 12
	Q = 23326224
	w = l0 + 1400
	R = 9207807
	x = c
	S = c
	T = 1
	U = 0
j:
	f = l1 & 64
	if f == 0 {
		goto v
	}
	V = O
w:
	if v == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = Fn13449(m, l0)
	a = m.M
	aB = ci & 255
	if uint32(aB) <= 14 {
		goto x
	}
	aC = 0
y:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aE)))
	cl = *(*int32)(unsafe.Add(a, uint32(aE)+672))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cm = Fn13741(m, ck, cl, aC, o, 23326248, 10, b+32, aF, l0+1208, aF, aD)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto k
	}
	Fn15026(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn15027(m, 8987953, 117, 8885431)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aG = 0
	Fn13998(m, l0, 80, 786691, aG, aG)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	g = aD
	h = f
d:
	if h == 0 {
		q = g
		goto e
	}
	e = g
c:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aV == 0 {
		goto z
	}
	db = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	aW = db
A:
	if aW&2097152 == 0 {
		goto B
	}
C:
	de = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn13575(m, de)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	q = e
e:
	Fn15911(m, b+160, 64)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn15911(m, b+96, 64)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if aX != b+240 {
		goto D
	}
l:
	m.G0 = b + 256
	return q
g:
	v = F
	O = c
	o = G
	P = H
	Q = I
	w = J
	R = K
	x = L
	S = N
	T = c
	U = 0
	goto j
t:
	if l1&64 != 0 {
		goto E
	}
	if l1&128 != 0 {
		goto F
	}
	F = 1
	G = l0 + 1144
	H = 12
	I = 23326198
	J = l0 + 1400
	K = 9207783
	L = c
	N = c
	goto g
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	z = *(*int32)(unsafe.Add(a, uint32(aZ)+716))
	if l1&32 != 0 {
		goto G
	}
H:
	if l1&16 == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if a1 != 1 {
		goto m
	}
I:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2320))
	if aa != 0 {
		goto J
	}
	Fn15026(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15027(m, 8987953, 537, 8789266)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	ab = 0
	Fn13998(m, l0, 80, 786691, ab, ab)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	e = 0
	goto c
n:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if bb != 2 {
		j = z
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	if af == 0 {
		j = z
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+756))
	if bd != 0 {
		j = z
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	if A != 0 {
		goto K
	}
L:
	Fn15026(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn15027(m, 8987953, 563, 8789266)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ag = 0
	Fn13998(m, l0, 80, 786691, ag, ag)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	e = 0
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+2324))
	ae = ba
	goto n
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	ac = Fn14304(m, a5, 3, 0, b+160)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 0 < ac {
		ae = ac
		goto n
	}
	Fn15026(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn15027(m, 8987953, 548, 8789266)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	ad = 0
	Fn13998(m, l0, 80, 332, ad, ad)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = 0
	goto c
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+2424))
	if a0 == 1 {
		goto I
	}
	goto H
a:
	return 0
f:
	if j == 0 {
		goto M
	}
	bm = Fn13493(m, r, j, b+20)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ai == 0 {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	aj = bp
P:
	if aj&2097152 != 0 {
		goto o
	}
	ak = b + 24
	s = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if i <= 127 {
		goto Q
	}
	if i <= 511 {
		goto R
	}
	if i == 512 {
		goto S
	}
	if i == 1024 {
		goto T
	}
	if i == 2048 {
		goto U
	}
p:
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0
	if s != 0 {
		goto V
	}
q:
	C = 1
r:
	if C != 0 {
		goto o
	}
	Fn13997(m, l0, 80)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	e = 0
	goto c
W:
	bi = *(*int32)(unsafe.Add(a, uint32(A)+716))
	j = bi
	goto f
K:
	be = *(*int32)(unsafe.Add(a, uint32(A)+756))
	if af == be {
		goto W
	}
	goto L
M:
	Fn15026(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn15027(m, 8987953, 569, 8789266)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ah = 0
	Fn13998(m, l0, 80, 219, ah, ah)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = 0
	goto c
N:
	Fn13997(m, l0, 80)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	e = 0
	goto c
o:
	l = Fn15082(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if l == 0 {
		goto X
	}
	by = *(*int32)(unsafe.Add(a, uint32(j)+52))
	an = by & 255
	if uint32(an) <= 14 {
		goto Y
	}
	n = 0
Z:
	if n == 0 {
		goto h
	}
	bA = Fn15089(m, l, n)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bD = Fn15090(m, l, bC, ae)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto h
	}
	bF = Fn15092(m, l, b+32, b+96)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto aa
	}
h:
	Fn15026(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Fn15027(m, 8987953, 605, 8789266)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	ao = 0
	Fn13998(m, l0, 80, 786691, ao, ao)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn15083(m, l)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = 0
	goto c
O:
	aj = 0
	goto P
b:
	B = 0
	t = *(*int32)(unsafe.Add(a, uint32(r+d<<2)+840))
	if t == B {
		C = B
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if bq != 0 {
		goto ab
	}
	al = 1
ac:
	if al == 0 {
		C = B
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = t
	if s != 0 {
		goto ad
	}
ae:
	goto q
U:
	d = 13
	goto b
T:
	d = 12
	goto b
af:
	d = 9
	goto b
S:
	d = 8
	goto b
ag:
	d = 6
	goto b
ah:
	d = 5
	goto b
ai:
	d = 4
	goto b
aj:
	d = 3
	goto b
ak:
	d = 2
	goto b
al:
	d = 1
	goto b
Q:
	switch i {
	case 0:
		goto af
	case 1:
		d = 0
		goto b
	case 2:
		goto al
	default:
		goto p
	case 4:
		goto ak
	case 8:
		goto aj
	case 16:
		goto ai
	case 32:
		goto ah
	}
R:
	if i == 128 {
		goto ag
	}
	if i != 256 {
		goto p
	}
	d = 7
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	goto q
ab:
	br = Fn15087(m, t)
	a = m.M
	al = br
	goto ac
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(r+d<<2)+676))
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	goto ae
X:
	Fn15026(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15027(m, 8987953, 597, 8789266)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = 0
	Fn13998(m, l0, 80, 524294, am, am)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e = 0
	goto c
aa:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	Fn15083(m, l)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	ap = l0 + 1016
	aq = l0 + 1720
	bM = Fn13742(m, l0, n, ap, 23326259, 12, b+32, u, aq, u)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto am
	}
	bR = Fn13604(m, l0, 9029307, aq, u)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		goto an
	}
	v = 0
	O = n
	o = ap
	P = 11
	Q = 23326173
	w = b + 32
	R = 9029329
	x = c
	S = c
	T = c
	U = 1
	goto j
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(r+an<<2)+840))
	n = bz
	goto Z
am:
	Fn15026(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn15027(m, 8987953, 618, 8789266)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ar = 0
	Fn13998(m, l0, 80, 786691, ar, ar)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	e = 0
	goto c
an:
	e = 0
	goto c
F:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = Fn13449(m, l0)
	a = m.M
	as = bU & 255
	if uint32(as) <= 14 {
		goto ao
	}
	at = 0
ap:
	au = Fn15178(m, at)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if au <= 0 {
		goto aq
	}
	F = c
	G = l0 + 1080
	H = 12
	I = 23326185
	J = l0 + 1464
	K = 9029357
	L = l0 + 1272
	N = au
	goto g
ao:
	bV = *(*int32)(unsafe.Add(a, uint32(bT+as<<2)+840))
	at = bV
	goto ap
aq:
	Fn15026(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15027(m, 8987953, 632, 8789266)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	D = 0
	Fn13998(m, l0, 80, 786691, D, D)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	q = D
	goto e
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = Fn13449(m, l0)
	a = m.M
	av = b1 & 255
	if uint32(av) <= 14 {
		goto ar
	}
	aw = 0
as:
	ax = Fn15178(m, aw)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if ax <= 0 {
		goto at
	}
	F = c
	G = l0 + 1080
	H = 12
	I = 23326211
	J = b + 32
	K = 9029389
	L = l0 + 1336
	N = ax
	goto g
ar:
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+av<<2)+840))
	aw = b2
	goto as
at:
	Fn15026(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn15027(m, 8987953, 668, 8789266)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 80, 786691, E, E)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	g = E
	h = l1 & 64
	goto d
v:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b8 = Fn13449(m, l0)
	a = m.M
	ay = b8 & 255
	if uint32(ay) <= 14 {
		goto au
	}
	az = 0
av:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+676))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cc
	aA = 0
	cd = Fn13426(m, l0, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		q = aA
		goto e
	}
	cf = Fn13597(m, l0, b+32, 64, b+28)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		q = aA
		goto e
	}
	V = az
	goto w
au:
	b9 = *(*int32)(unsafe.Add(a, uint32(b7+ay<<2)+840))
	az = b9
	goto av
k:
	k = 0
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aH == k {
		g = k
		h = f
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ct = Fn13751(m, l0, V, aH, cr, cs, o, w, Q, P, b+96, b+160, b+12, b+236, b+8, b+4)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		g = k
		h = f
		goto d
	}
	if T != 0 {
		goto aw
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if v == 0 {
		y = p
		goto i
	}
	if p == 0 {
		y = p
		goto i
	}
	base.MemoryCopy(m, l0+1528, b+96, p)
	y = p
i:
	cJ = Fn13604(m, l0, R, b+96, y)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		g = k
		h = f
		goto d
	}
	if x == 0 {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cM = Fn13449(m, l0)
	a = m.M
	aP = cM & 255
	if uint32(aP) <= 14 {
		goto ax
	}
	aQ = 0
ay:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aR)))
	cP = *(*int32)(unsafe.Add(a, uint32(aR)+672))
	W = 0
	cQ = Fn13741(m, cO, cP, aQ, b+96, 23326156, 8, W, W, x, S, W)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		goto s
	}
	Fn15026(m)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn15027(m, 8987953, 117, 8885431)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aS = 0
	Fn13998(m, l0, 80, 786691, aS, aS)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	g = k
	h = f
	goto d
x:
	cj = *(*int32)(unsafe.Add(a, uint32(ch+aB<<2)+840))
	aC = cj
	goto y
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aI != 0 {
		goto az
	}
aA:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cw = Fn13449(m, l0)
	a = m.M
	aJ = cw & 255
	if uint32(aJ) <= 14 {
		goto aB
	}
	aK = 0
aC:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(aL)))
	cz = *(*int32)(unsafe.Add(a, uint32(aL)+672))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aN = l0 + 1656
	cA = Fn13741(m, cy, cz, aK, o, 23326237, 10, w, aM, aN, aM, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		goto aD
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cG = Fn13604(m, l0, 9029313, aN, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		g = k
		h = f
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = cI
	goto i
az:
	base.MemoryCopy(m, l0+1592, b+96, aI)
	goto aA
aB:
	cx = *(*int32)(unsafe.Add(a, uint32(cv+aJ<<2)+840))
	aK = cx
	goto aC
aD:
	Fn15026(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn15027(m, 8987953, 117, 8885431)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aO = 0
	Fn13998(m, l0, 80, 786691, aO, aO)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	g = k
	h = f
	goto d
s:
	if l1&2 != 0 {
		goto aE
	}
aF:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1&128 != 0 {
		goto aG
	}
	aT = 3
aH:
	if f != 0 {
		goto aI
	}
	aU = aT
aJ:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c9 = Fn13767(m, l0, c0, (l1^-1)&1, aU, b+96, c1, b+160, c2, c3, c4, X, X, c5, c6, c7, c8, X, V)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	g = base.B2i32(c9 != 0)
	h = f
	goto d
ax:
	cN = *(*int32)(unsafe.Add(a, uint32(cL+aP<<2)+840))
	aQ = cN
	goto ay
aE:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+52))
	m.T0[cY].(func(*base.Module, int32, int32))(m, cV, U&base.B2i32(cW == 0))
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto aF
aG:
	aT = 2
	goto aH
aI:
	aU = 1
	goto aJ
z:
	aW = 0
	goto A
B:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn13574(m, dc)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto C
D:
	Fn15908(m, aX, 8987953, 786)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn13779(m *base.Module, l0 int32) int32 {
	a := m.M
	var bU, e, bV, bW, bX, b, C, aJ, bY, aK, bZ, b0, b1, b2, aL, b3 int32
	var b4, g, b5, b6, aM, D, aN, aO, b7, b8, b9, ca, cb, aP, cc, cd int32
	var ce, cf, ao, cg, ch, E, aQ, ap, ci, cj, v, aR, aS, ck, cl, cm int32
	var cn, co, cp, aT, aU, aV, i, aW, w, aX, aq, cq, F, aY, aZ, a0 int32
	var a1, a2, a3, d, cr, c, cs, a4, ct, cu, cv, cw, cx, a5, cy, a6 int32
	var cz, cA, cB, cC, cD, cE, cF, G, a7, H, a8, I, a9, ar, ba, x int32
	var cG, cH, cI, cJ, cK, bb, cL, cM, cN, as, at, cO, au, bc, cP, cQ int32
	var cR, cS, f, cT, cU, cV, cW, cX, cY, cZ, bd, c0, c1, c2, c3, c4 int32
	var be, bf, y, J, bg, bh, c5, bi, c6, bj, c7, c8, av, aw, ax, bk int32
	var c9, da, bl, bm, j, db, dc, dd, de, df, dg, dh, di, bn, dj, bo int32
	var dk, dl, dm, dn, bp, do, bq, dp, dq, dr, ds, ay, br, z, K, bs int32
	var bt, dt, bu, du, bv, dv, dw, az, aA, aB, bw, dx, dy, bx, by, bz int32
	var bA, dz, aC, dA, dB, dC, dD, bB, aD, dE, bC, dF, dG, dH, bD, dI int32
	var dJ, bE, bF, dK, bG, dL, dM, dN, dO, bH, u, aE, bI, dP, dQ, dR int32
	var dS, dT, dU, h, dV, dW, dX, dY, dZ, bJ, d0, d1, d2, bK, k int32
	var l, L, N, O, P, Q, R, S, aF, n, aG, A, bL, bM, d3, d4 int64
	var d5, d6, d7, d8, d9, o, T, U, V, W, X, Y, Z, bN, p, bO int64
	var q, aa, ab, ac, ad, ae, af, ag, bP, r, bQ, s, ah, ai, aj, ak int64
	var al, am, an, aH, t, aI, B, bR, bS, ea, bT, eb, ec int64
	_, _, _ = db, dh, dk
	bU = m.G0
	e = bU - 80
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+2436)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2428)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	if bV != 0 {
		goto m
	}
	bW = Fn13800(m, l0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto m
	}
	k = -2
d:
	m.G0 = e + 80
	return k
m:
	b = l0 + 1020
	C = l0 + 2452
	aJ = l0 + 2454
n:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+2440))
	if bY != 241 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	if uint32(aK) < 13 {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	v = bZ
	aR = aK
x:
	if uint32(v) <= uint32(aR-13) {
		goto p
	}
	aS = 1
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+16))
	cm = m.T0[cl].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v, v, aS, aS, e+4)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if 0 < cm {
		goto y
	}
z:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+2460))
	if cp == -1 {
		goto b
	}
	k = -2
	goto d
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = 0
	goto n
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = 0
	goto g
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	aL = m.T0[b2].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 13, b0, 0, 1, e+4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if aL <= 0 {
		k = aL
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	if b4 != 13 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2440)) = 241
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2444))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*int32)(unsafe.Add(a, uint32(l0)+1024)) = b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	D = 8
	aN = b6 | aM<<(uint(D)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+1020)) = aN
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(g)+3)))
	b7 = aO<<(uint(D)%32) | int32(uint32(aO)>>(uint(D)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+1052)) = uint16(b7)
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+9)))
	*(*uint16)(unsafe.Add(a, uint32(aJ)+4)) = uint16(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+5))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = ca | cb<<(uint(D)%32)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	if aP != 0 {
		goto A
	}
B:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if ce != 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+1024))
	if cg == 21 {
		E = ao
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	if ch != ao {
		goto b
	}
	E = ao
q:
	if E == 131071 {
		goto D
	}
	aQ = E >> 8
E:
	if aQ != aM {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	if 17728 < uint32(ap) {
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+2500))
	if uint32(ci+320) < uint32(ap) {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	v = ap
	aR = cj
	goto x
A:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	m.T0[aP].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, 0, aN, 256, g, 13, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto B
C:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = cf
	goto q
D:
	aQ = 254
	goto E
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+2440)) = 240
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1052)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	aV = base.B2i32(aT == aU)
	if aV == 0 {
		goto F
	}
	i = l0 + 2624
G:
	aW = i + 8
	l = *(*int64)(unsafe.Add(a, uint32(C)))
	L = 56
	N = 65280
	O = 40
	P = 16711680
	Q = 24
	R = 4278190080
	S = 8
	aF = l<<(uint(L)%64) | l&N<<(uint(O)%64) | (l&P<<(uint(Q)%64) | l&R<<(uint(S)%64)) | (int64(uint64(l)>>(uint(S)%64))&R | int64(uint64(l)>>(uint(Q)%64))&P | (int64(uint64(l)>>(uint(O)%64))&N | int64(uint64(l)>>(uint(L)%64))))
	n = *(*int64)(unsafe.Add(a, uint32(aW)))
	aG = n<<(uint(L)%64) | n&N<<(uint(O)%64) | (n&P<<(uint(Q)%64) | n&R<<(uint(S)%64)) | (int64(uint64(n)>>(uint(S)%64))&R | int64(uint64(n)>>(uint(Q)%64))&P | (int64(uint64(n)>>(uint(O)%64))&N | int64(uint64(n)>>(uint(L)%64))))
	A = aF - aG
	if base.B2i32(A < 0)&base.B2i32(uint64(aG) < uint64(aF)) != 0 {
		w = 128
		goto h
	}
	if uint64(aF) < uint64(aG) {
		goto H
	}
I:
	if 128 < A {
		w = 128
		goto h
	}
	bL = -128
	if A <= bL {
		goto J
	}
	bM = A
K:
	w = base.I32_wrap_i64(bM)
h:
	if w <= 0 {
		goto L
	}
M:
	d4 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+34)) = d4
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	if aq == 0 {
		goto n
	}
	if aV == 0 {
		goto N
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+2444))
	bb = cK + 13
	*(*int32)(unsafe.Add(a, uint32(l0)+1044)) = bb
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	if 17729 <= uint32(aq) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1032)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+1040)) = bb
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	if at == as {
		f = as
		goto i
	}
	if at == 0 {
		goto P
	}
	cO = *(*int32)(unsafe.Add(a, uint32(at)))
	au = cO
Q:
	if au == 0 {
		f = as
		goto i
	}
	bc = Fn15178(m, au)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if uint32(bc-1) < 64 {
		f = bc
		goto i
	}
	Fn15026(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn15027(m, 8983902, 155, 8878692)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 524294)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
e:
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+2460))
	if dY == -1 {
		goto b
	}
	k = -2
	goto d
y:
	co = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if co == v {
		goto p
	}
	goto z
F:
	if aU+1 != aT {
		goto b
	}
	i = l0 + 2640
	goto G
H:
	if 0 < A {
		w = -128
		goto h
	}
	goto I
J:
	bM = bL
	goto K
L:
	aX = 0 - w
	if 63 < uint32(aX) {
		goto b
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(i)))
	if base.I32_wrap_i64(int64(uint64(d3)>>(uint(base.I64_extend_i32_u(aX))%64)))&1 != 0 {
		goto b
	}
	goto M
N:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	if cq == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if aY == 0 {
		goto R
	}
	aZ = 0
	a0 = aY
S:
	a1 = aZ + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if a2 != 0 {
		aZ = a1
		a0 = a2
		goto S
	}
	a3 = a1
T:
	if 15 < uint32(a3) {
		goto b
	}
	d = Fn15905(m, 52, 8983902, 293)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	c = Fn13413(m, l0+1054, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if c != 0 {
		goto U
	}
	a4 = 0
V:
	if a4 == 0 {
		goto W
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a5
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+2444))
	a6 = Fn15922(m, cy, a5, 8983902, 308)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 == 0 {
		goto X
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cF
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = d9
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	x = c
f:
	if x != 0 {
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn15908(m, cG, 8983902, 321)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn15908(m, d, 8983902, 322)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn13414(m, c)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
R:
	a3 = 0
	goto T
U:
	a4 = d
	goto V
W:
	Fn15908(m, d, 8983902, 296)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn13414(m, c)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn15027(m, 8983902, 298, 8878731)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	k = -2
	goto d
X:
	Fn15908(m, d, 8983902, 310)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn13414(m, c)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn15027(m, 8983902, 312, 8878731)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 524303)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	k = -2
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c
	x = c
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	if ar == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = c
	x = c
	goto f
ab:
	H = G
	a8 = a7
ac:
	if a8 == 0 {
		goto ad
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto Z
	}
	q = *(*int64)(unsafe.Add(a, uint32(I)))
	aa = 56
	ab = 65280
	ac = 40
	ad = 16711680
	ae = 24
	af = 4278190080
	ag = 8
	bP = q<<(uint(aa)%64) | q&ab<<(uint(ac)%64) | (q&ad<<(uint(ae)%64) | q&af<<(uint(ag)%64)) | (int64(uint64(q)>>(uint(ag)%64))&af | int64(uint64(q)>>(uint(ae)%64))&ad | (int64(uint64(q)>>(uint(ac)%64))&ab | int64(uint64(q)>>(uint(aa)%64))))
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	bQ = r<<(uint(aa)%64) | r&ab<<(uint(ac)%64) | (r&ad<<(uint(ae)%64) | r&af<<(uint(ag)%64)) | (int64(uint64(r)>>(uint(ag)%64))&af | int64(uint64(r)>>(uint(ae)%64))&ad | (int64(uint64(r)>>(uint(ac)%64))&ab | int64(uint64(r)>>(uint(aa)%64))))
	a9 = base.B2i32(uint64(bQ) < uint64(bP)) - base.B2i32(uint64(bP) < uint64(bQ))
	if a9 <= 0 {
		H = I
		a8 = a9
		goto ac
	}
	ar = H
	ba = I
	goto r
Y:
	o = *(*int64)(unsafe.Add(a, uint32(G)))
	T = 56
	U = 65280
	V = 40
	W = 16711680
	X = 24
	Y = 4278190080
	Z = 8
	bN = o<<(uint(T)%64) | o&U<<(uint(V)%64) | (o&W<<(uint(X)%64) | o&Y<<(uint(Z)%64)) | (int64(uint64(o)>>(uint(Z)%64))&Y | int64(uint64(o)>>(uint(X)%64))&W | (int64(uint64(o)>>(uint(V)%64))&U | int64(uint64(o)>>(uint(T)%64))))
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	bO = p<<(uint(T)%64) | p&U<<(uint(V)%64) | (p&W<<(uint(X)%64) | p&Y<<(uint(Z)%64)) | (int64(uint64(p)>>(uint(Z)%64))&Y | int64(uint64(p)>>(uint(X)%64))&W | (int64(uint64(p)>>(uint(V)%64))&U | int64(uint64(p)>>(uint(T)%64))))
	a7 = base.B2i32(uint64(bO) < uint64(bN)) - base.B2i32(uint64(bN) < uint64(bO))
	if a7 <= 0 {
		goto ab
	}
	ar = 0
	ba = G
	goto r
ad:
	x = 0
	goto f
aa:
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	x = c
	goto f
ae:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	bJ = *(*int32)(unsafe.Add(a, uint32(dZ)+28))
	if bJ == 0 {
		goto s
	}
	d0 = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	if d0 != 0 {
		goto s
	}
	k = -2
	goto d
O:
	Fn15026(m)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	Fn15027(m, 8983902, 141, 8878692)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn13798(m, l0, 22, 150)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto e
i:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	if cT == 0 {
		j = f
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	if cU == 0 {
		j = f
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+1032))
	if uint32(cV) < uint32(f) {
		goto af
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	bd = cZ - f
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = bd
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	c3 = m.T0[c2].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, e+16, 0)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto u
	}
	be = e + 16
	bf = bd + c0
	y = 0
	if f == y {
		goto ag
	}
	if f != 1 {
		goto ah
	}
	ax = y
	bk = y
ai:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(be+ax))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bf+ax))))
	bl = bk | (c9 ^ da)
aj:
	bm = bl
ak:
	if bm != 0 {
		goto u
	}
	j = 0
t:
	db = Fn15030(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	df = m.T0[de].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, b, 1, 0, e+8, j)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		goto al
	}
	dk = Fn15033(m)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+2584))
	if dm != 0 {
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+2476))
	if dn == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+2488))
	if bp == 0 {
		goto am
	}
	do = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = do
an:
	if bq == 0 {
		goto j
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	dr = m.T0[dq].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, e+16, 0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ay == 0 {
		goto k
	}
	br = e + 16
	z = 0
	if j == z {
		goto ao
	}
	if j != 1 {
		goto ap
	}
	aB = z
	bw = z
aq:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(br+aB))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ay+aB))))
	bx = bw | (dx ^ dy)
ar:
	by = bx
as:
	if by != 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	if uint32(bz) <= uint32(j+17408) {
		aC = bz
		goto v
	}
k:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = bA
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = bA
	h = 1
c:
	dV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if dV != 0 {
		goto at
	}
au:
	if h == 0 {
		goto ae
	}
	goto e
P:
	au = 0
	goto Q
av:
	Fn15026(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	Fn15027(m, 8983902, 246, 8878692)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	Fn13798(m, l0, 30, 107)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	h = 1
	goto c
u:
	Fn15026(m)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	Fn15027(m, 8983902, 174, 8878692)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn13798(m, l0, 20, 281)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto e
af:
	Fn15026(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn15027(m, 8983902, 166, 8878692)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	Fn13798(m, l0, 50, 160)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto e
ag:
	bm = 0
	goto ak
ah:
	J = y
	bg = y
aw:
	bh = be + J
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	bi = bf + J
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	bj = 1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bh+bj))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bi+bj))))
	av = bg | (c5 ^ c6) | (c7 ^ c8)
	aw = J + 2
	if f&-2 != aw {
		J = aw
		bg = av
		goto aw
	}
	if f&1 == 0 {
		bl = av
		goto aj
	}
	ax = aw
	bk = av
	goto ai
al:
	dh = Fn15031(m)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bn = 1
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+2460))
	if dj != -1 {
		h = bn
		goto c
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = bo
	*(*int32)(unsafe.Add(a, uint32(l0)+1028)) = bo
	h = bn
	goto c
v:
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	if dA != 0 {
		goto ax
	}
	bG = aC
ay:
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+2500))
	if uint32(dL) < uint32(bG) {
		goto az
	}
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+1036)) = bH
	s = *(*int64)(unsafe.Add(a, uint32(C)))
	ah = 56
	ai = 65280
	aj = 40
	ak = 16711680
	al = 24
	am = 4278190080
	an = 8
	aH = s<<(uint(ah)%64) | s&ai<<(uint(aj)%64) | (s&ak<<(uint(al)%64) | s&am<<(uint(an)%64)) | (int64(uint64(s)>>(uint(an)%64))&am | int64(uint64(s)>>(uint(al)%64))&ak | (int64(uint64(s)>>(uint(aj)%64))&ai | int64(uint64(s)>>(uint(ah)%64))))
	t = *(*int64)(unsafe.Add(a, uint32(aW)))
	aI = t<<(uint(ah)%64) | t&ai<<(uint(aj)%64) | (t&ak<<(uint(al)%64) | t&am<<(uint(an)%64)) | (int64(uint64(t)>>(uint(an)%64))&am | int64(uint64(t)>>(uint(al)%64))&ak | (int64(uint64(t)>>(uint(aj)%64))&ai | int64(uint64(t)>>(uint(ah)%64))))
	B = aH - aI
	if base.B2i32(B < 0)&base.B2i32(uint64(aI) < uint64(aH)) != 0 {
		u = 128
		goto l
	}
	if uint64(aH) < uint64(aI) {
		goto aA
	}
aB:
	if 128 < B {
		u = 128
		goto l
	}
	bR = -128
	if B <= bR {
		goto aC
	}
	bS = B
aD:
	u = base.I32_wrap_i64(bS)
l:
	if 0 < u {
		goto aE
	}
	aE = 0
	bI = aE - u
	if 63 < uint32(bI) {
		h = aE
		goto c
	}
	ec = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ec | int64(1)<<(uint(base.I64_extend_i32_u(bI))%64)
	h = aE
	goto c
j:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	aC = dz
	goto v
am:
	bq = 0
	goto an
ao:
	by = 0
	goto as
ap:
	K = z
	bs = z
aF:
	bt = br + K
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	bu = ay + K
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	bv = 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bt+bv))))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bu+bv))))
	az = bs | (dt ^ du) | (dv ^ dw)
	aA = K + 2
	if j&-2 != aA {
		K = aA
		bs = az
		goto aF
	}
	if j&1 == 0 {
		bx = az
		goto ar
	}
	aB = aA
	bw = az
	goto aq
ax:
	if 17409 <= uint32(aC) {
		goto aG
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bB != 0 {
		bC = bB
		goto w
	}
	aD = Fn15905(m, 17728, 8980751, 995)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	if aD != 0 {
		bC = aD
		goto w
	}
	bF = 0
aH:
	if bF == 0 {
		goto av
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	bG = dK
	goto ay
aG:
	Fn15026(m)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	Fn15027(m, 8983902, 242, 8878692)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn13798(m, l0, 22, 140)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	h = 1
	goto c
w:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bD = Fn14666(m, dF, bC, dG, dH)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if 0 <= bD {
		goto aI
	}
	bE = 0
aJ:
	bF = bE
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dJ
	bE = 1
	goto aJ
az:
	Fn15026(m)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	Fn15027(m, 8983902, 256, 8878692)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Fn13798(m, l0, 22, 146)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	h = 1
	goto c
aA:
	if 0 < B {
		u = -128
		goto l
	}
	goto aB
aC:
	bS = bR
	goto aD
aE:
	if uint32(u) <= 63 {
		goto aK
	}
	bT = 1
aL:
	*(*int64)(unsafe.Add(a, uint32(i))) = bT
	eb = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = eb
	h = 0
	goto c
aK:
	ea = *(*int64)(unsafe.Add(a, uint32(i)))
	bT = ea<<(uint(base.I64_extend_i32_u(u))%64) | 1
	goto aL
at:
	dW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15908(m, dW, 8983902, 279)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto au
s:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+1028))
	if d2 == 0 {
		goto g
	}
	bK = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2428)) = bK
	k = bK
	goto d
}
func Fn16596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ax, c, ay, az, aA, aB, p, aC, aD, aE, aF, aG, e, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, N, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, O, bf, bg, bh, bi, P, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, Q, bv, bw, bx, by, bz, bA, R, S, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, j, q, h, T, bP, U int32
	var bQ, bR, bS, V, l, r, bT, bU, bV, i, bW, W, bX, bY, bZ, b0 int32
	var b1, X, Y, Z, b2, b3, b4, b5, b6, b7, aa, b8, b9, ca, cb, ab int32
	var ac, cc, ad, k, ae, af, cd, ce, cf, cg, ch, b, ci, ag, cj, f int32
	var ah, ck, g, ai, cl, cm, aj, cn, ak, s, co, cp, cq, B, cr, cs int32
	var ct, cu, cv, al, n, cw, cx, C, t, cy, cz, cA, u, cB, cC, cD int32
	var cE, cF, am, cG, cH, cI, cJ, an, cK, cL, ao, cM, ap, v, cN, cO int32
	var cP, D, cQ, cR, cS, cT, cU, aq, o, cV, cW, E, w, cX, cY, cZ int32
	var x, c0, c1, c2, c3, c4, ar, c5, c6, c7, c8, as, F, at, G, c9 int32
	var da, y, db, dc, dd, au, H, av, I, de, df, z, dg, dh, J, di int32
	var K, dj, aw, dk, dl, dm, L, dn, do, dp, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bw, bz, bQ, bZ, b6, b8, cl, cr, ct, cw, cB, cD, cG, cI, cK, cQ
	_, _, _, _, _, _, _, _, _, _ = cS, cV, c0, c2, c5, c7, dc, dg, dk, do
	A = 0
	ax = m.G0
	c = ax - 128
	m.G0 = c
	ay = Fn14309(m, l0, 9338835, 13)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay <= 0 {
		d = A
		goto b
	}
	aA = Fn14309(m, l0, 9339089, 10)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA <= 0 {
		d = A
		goto b
	}
	p = Fn16944(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if uint32(p) <= 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 9357320
	aF = Fn14335(m, l0, 9345963, c+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if 0 < aF {
		goto h
	}
	d = 0
b:
	m.G0 = c + 128
	return d
a:
	return 0
h:
	e = 0
	aH = Fn14309(m, l0, 9158704, 22)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH <= 0 {
		d = e
		goto b
	}
	aJ = Fn16597(m, l0, l1+4, 12)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		d = e
		goto b
	}
	aL = Fn14312(m, l0, 9356698)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL <= 0 {
		d = e
		goto b
	}
	aN = Fn14312(m, l0, 9300056)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN <= 0 {
		d = e
		goto b
	}
	aP = Fn16598(m, l0, l1+20, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP <= 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 32
	aR = Fn14335(m, l0, 8990599, c+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR <= 0 {
		d = e
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	N = 0
	aU = Fn14124(m, l0, aT, N, N)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU <= 0 {
		d = e
		goto b
	}
	aW = Fn14309(m, l0, 9356698, 1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW <= 0 {
		d = e
		goto b
	}
	aY = Fn14309(m, l0, 9303098, 17)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY <= 0 {
		d = e
		goto b
	}
	a0 = Fn14309(m, l0, 9298300, 24)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 <= 0 {
		d = e
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a3 = Fn14594(m, l0, a2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		d = e
		goto b
	}
	a5 = Fn14309(m, l0, 9299132, 25)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 <= 0 {
		d = e
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	a8 = Fn14594(m, l0, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		d = e
		goto b
	}
	ba = Fn14309(m, l0, 9356698, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba <= 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 32
	bc = Fn14335(m, l0, 8990580, c - -64)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc <= 0 {
		d = e
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	O = 0
	bf = Fn14124(m, l0, be, O, O)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf <= 0 {
		d = e
		goto b
	}
	bh = Fn14309(m, l0, 9356698, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh <= 0 {
		d = e
		goto b
	}
	P = c + 124
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if P != 0 {
		goto r
	}
s:
	bm = Fn14309(m, l0, 9338755, 33)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm <= 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 9357320
	bo = Fn14335(m, l0, 9297918, c+48)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo <= 0 {
		d = e
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+124))
	br = Fn14110(m, l0, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br <= 0 {
		d = e
		goto b
	}
	bt = Fn14312(m, l0, 9356698)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt <= 0 {
		d = e
		goto b
	}
	Q = Fn16901(m, l1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if Q == 0 {
		goto t
	}
	bz = Fn15680(m, l0, Q)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
u:
	R = c + 120
	S = c + 124
	if S != 0 {
		goto v
	}
w:
	if R != 0 {
		goto x
	}
y:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if bD != 0 {
		goto z
	}
A:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if bJ == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 9357320
	bK = Fn14335(m, l0, 9299031, c)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK <= 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bN = Fn16599(m, l0, bM, 12)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto i
	}
d:
	d = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = p + 1
	aD = Fn14335(m, l0, 9344999, c+96)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if 0 < aD {
		goto h
	}
	d = 0
	goto b
r:
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bl
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 9357320
	bw = Fn14335(m, l0, 9303481, c+32)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn16557(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto u
v:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(S))) = bB
	goto w
x:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(R))) = bC
	goto y
i:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	q = m.G0
	h = q + -64
	m.G0 = h
	T = 1
	if j == 0 {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	U = bP
C:
	if U <= 0 {
		k = T
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 8527061
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = 8
	bQ = Fn14335(m, l0, 9338688, q+-16)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if j == 0 {
		goto D
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	V = bS
E:
	if V <= 0 {
		k = T
		goto c
	}
	l = A
F:
	r = 0
	if j == r {
		i = r
		goto e
	}
	if l < 0 {
		i = r
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if bT <= l {
		i = r
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+l<<2)))
	i = bV
e:
	if i == 0 {
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	W = bW
H:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 12
	bX = Fn14335(m, l0, 8558373, q+-32)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX <= 0 {
		goto I
	}
	bZ = Fn14110(m, l0, W)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if i == 0 {
		goto J
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = base.B2i32(0 < b1)
K:
	if X != 0 {
		goto L
	}
	Y = 9357320
M:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	Z = 0
	b2 = Fn14335(m, l0, 9315041, q+-48)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 <= 0 {
		k = Z
		goto c
	}
	b4 = Fn16786(m, l0, i, 16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		goto N
	}
O:
	ca = Fn14309(m, l0, 9356698, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca <= 0 {
		k = Z
		goto c
	}
	ab = 1
	ac = l + ab
	if j == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = cc
Q:
	if ac < ad {
		l = ac
		goto F
	}
	k = ab
c:
	m.G0 = h - -64
	if k == 0 {
		goto R
	}
	ae = c + 120
	af = c + 124
	if ae != 0 {
		goto S
	}
T:
	if af != 0 {
		goto U
	}
V:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+120))
	cf = Fn16598(m, l0, cd, ce)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf <= 0 {
		goto W
	}
	ch = m.G0
	b = ch - 208
	m.G0 = b
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if ci == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if ag != 0 {
		goto X
	}
	f = 0
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if ah != 0 {
		goto Z
	}
	g = 0
aa:
	if f != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cI = Fn14335(m, l0, 9340025, b+80)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
ac:
	if g != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	c7 = Fn14335(m, l0, 9340046, b+48)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
ae:
	as = b + 120
	F = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if at == F {
		y = F
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if G == 0 {
		y = F
		goto k
	}
	if as != 0 {
		goto af
	}
ag:
	da = *(*int32)(unsafe.Add(a, uint32(G)+8))
	y = da
k:
	if y != 0 {
		goto ah
	}
ai:
	au = b + 124
	H = 0
	av = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if av == H {
		z = H
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if I == 0 {
		z = H
		goto l
	}
	if au != 0 {
		goto aj
	}
ak:
	df = *(*int32)(unsafe.Add(a, uint32(I)+8))
	z = df
l:
	if z == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dg = Fn14335(m, l0, 9298857, b+16)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	di = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J < di {
		goto al
	}
am:
	do = Fn14309(m, l0, 9356698, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
j:
	m.G0 = b + 208
	d = 1
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 9357320
	bE = Fn14335(m, l0, 9299054, c+16)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE <= 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bH = Fn16599(m, l0, bG, 12)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto d
	}
	goto A
B:
	U = -1
	goto C
D:
	V = -1
	goto E
G:
	W = 0
	goto H
I:
	k = 0
	goto c
J:
	X = 0
	goto K
L:
	Y = 8719748
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(h))) = 16
	b6 = Fn14335(m, l0, 8558373, h)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if i != 0 {
		goto an
	}
	aa = 0
ao:
	b8 = Fn16593(m, l0, aa)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto O
an:
	aa = i + 8
	goto ao
P:
	ad = -1
	goto Q
R:
	d = 0
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(ae))) = l1 + 80
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(af))) = l1 + 72
	goto V
W:
	d = 0
	goto b
X:
	cj = *(*int32)(unsafe.Add(a, uint32(ag)))
	f = cj
	goto Y
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g = ck
	goto aa
ab:
	ai = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	cl = Fn14335(m, l0, 8558301, b+96)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aj
	if f == aj {
		goto ap
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = cn
aq:
	if ak <= 0 {
		goto m
	}
	s = 0
	if f == s {
		B = s
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if co <= s {
		B = s
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+0)))
	B = cq
n:
	cr = Fn16143(m, b+128, 80, B, 0)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = Fn14312(m, l0, b+128)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	if f == 0 {
		goto ar
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	al = cv
as:
	if al < 2 {
		goto m
	}
	n = 2
at:
	cw = Fn14312(m, l0, 9299655)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	C = n - 1
	t = 0
	if f == t {
		u = t
		goto f
	}
	if C < 0 {
		u = t
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if cy <= C {
		u = t
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+C<<2)))
	u = cA
f:
	cB = Fn16143(m, b+128, 80, u, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = Fn14312(m, l0, b+128)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	if f == 0 {
		goto au
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)))
	am = cF
av:
	if n < am {
		n = n + 1
		goto at
	}
m:
	cG = Fn14312(m, l0, 9356698)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto ac
ap:
	ak = -1
	goto aq
ar:
	al = -1
	goto as
au:
	am = -1
	goto av
ad:
	an = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	cK = Fn14335(m, l0, 8558322, b - -64)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	if g == ao {
		goto aw
	}
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	ap = cM
ax:
	if ap <= 0 {
		goto o
	}
	v = 0
	if g == v {
		D = v
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if cN <= v {
		D = v
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+0)))
	D = cP
p:
	cQ = Fn16143(m, b+128, 80, D, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = Fn14312(m, l0, b+128)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	if g == 0 {
		goto ay
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = cU
az:
	if aq < 2 {
		goto o
	}
	o = 2
aA:
	cV = Fn14312(m, l0, 9299655)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	E = o - 1
	w = 0
	if g == w {
		x = w
		goto g
	}
	if E < 0 {
		x = w
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	if cX <= E {
		x = w
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY+E<<2)))
	x = cZ
g:
	c0 = Fn16143(m, b+128, 80, x, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = Fn14312(m, l0, b+128)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	if g == 0 {
		goto aB
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = c4
aC:
	if o < ar {
		o = o + 1
		goto aA
	}
o:
	c5 = Fn14312(m, l0, 9356698)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto ae
aw:
	ap = -1
	goto ax
ay:
	aq = -1
	goto az
aB:
	ar = -1
	goto aC
af:
	c9 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	db = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y
	dc = Fn14335(m, l0, 9309583, b+32)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto ai
aj:
	de = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(au))) = de
	goto ak
al:
	K = J
aD:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(K+z))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	if K != 0 {
		goto aE
	}
	aw = 9357320
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	dk = Fn14335(m, l0, 9016295, b)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	L = dm + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = L
	dn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if L < dn {
		K = L
		goto aD
	}
	goto am
aE:
	aw = 9159778
	goto aF
}
func Fn19157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, a6, a7, af, a8, ag, n, E, O, ah, a9, P, ba, b, ai, aj int32
	var bb, ak, bc, bd, Q, be, bf, t, bg, bh, u, bi, bj, f, bk, bl int32
	var g, al, am, an, R, S, T, p, c, j, q, U, d, e, v, h int32
	var V, w, bm, F, bn, ao, bo, bp, ap, bq, br, aq, bs, bt, ar, bu int32
	var as, at, G, au, bv, H, x, W, bw, bx, by, av, bz, X, aw, ax int32
	var ay, y, Y, bA, bB, bC, az, bD, aA, aB, aC, Z, bE, aD, I, aE int32
	var aF, z, i, aG, bF, aH, bG, aI, J, aJ, k, aK, bH, bI, aa, aL int32
	var K, aM, aN, aO, aP, aQ, bJ, aR, ab, bK, bL, L, A, aS, bM, bN int32
	var aT, bO, aU, aV, bP, bQ, aW, bR, ac, aX, aY, r, bS, bT, bU, ad int32
	var B, bV, N, bW, aZ, bX, bY, a0, bZ, b0, a1, b1, b2, a2, a3, b3 int32
	var b4, b5, b6, ae, b7, b8, b9, o, ca, C, cb, cc, cd, D, ce int32
	var cf, cg, a4, a5, ch, ci, l int64
	_, _, _ = bv, bF, bG
	s = 0
	a6 = m.G0
	m.G0 = a6 - 32
	a7 = m.G0
	if a7 < s {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if af != 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = Fn15779(m, cb, l1, l2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	D = cc
c:
	ce = m.G0
	m.G0 = ce + 32
	return D
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if a8 == 0 {
		goto l
	}
	if uint32(af) < uint32(l2) {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = l0 + 112
	O = l0 + 28
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = m.G0
	b = ba - 688
	m.G0 = b
	if 1048575 < uint32(ah) {
		C = s
		goto d
	}
	ai = b + 448 | 8
	aj = Fn15168(m, n, 9176621)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if aj != 0 {
		goto n
	}
	bc = Fn15168(m, n, 9203405)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		goto o
	}
	be = Fn15168(m, n, 9183234)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto p
	}
	bg = Fn15168(m, n, 9173235)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto q
	}
	bi = Fn15168(m, n, 9181955)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto r
	}
	bk = Fn15168(m, n, 9194930)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto s
	}
	if E == 0 {
		C = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	C = s
d:
	m.G0 = b + 688
	D = C
	goto c
l:
	if l2 == 13 {
		cf = *(*int64)(unsafe.Add(a, uint32(l1)+5))
		*(*int64)(unsafe.Add(a, uint32(l0)+33)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = cg
		ag = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ag
		D = ag
		goto c
	}
	D = 0
	goto c
m:
	D = 0
	goto c
e:
	e = base.I32_ctz(c)
	v = int32(uint32(p+c+255)>>(uint(e)%32)) + 1
	h = l2 + 13
	if c != 0 {
		goto t
	}
u:
	if 128 < uint32(P) {
		C = s
		goto d
	}
	if P != 0 {
		goto v
	}
w:
	V = 0
x:
	w = b + 320 + V
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	F = 54
	bn = bm ^ F
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bn)
	ao = w + 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bp = bo ^ F
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bp)
	ap = w + 2
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	br = bq ^ F
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(br)
	aq = w + 3
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bt = bs ^ F
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bt)
	ar = V + 4
	if c != ar {
		V = ar
		goto x
	}
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, b+320)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	as = c - 1
	at = ah + 13
	G = int32(uint32(as+(d+at)-p) >> (uint(e) % 32))
	au = G - v
	bv = base.B2i32(uint32(v) < uint32(G))
	if uint32(v) < uint32(G) {
		goto y
	}
	H = 0
z:
	x = (c + h) << 3
	if aj == 0 {
		goto A
	}
	if d != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(q-8))) = x
D:
	if H == 0 {
		goto f
	}
	ch = *(*int64)(unsafe.Add(a, uint32(O)+5))
	*(*int64)(unsafe.Add(a, uint32(b)+197)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ci
	av = c - 13
	if av != 0 {
		goto E
	}
F:
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, b+192)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	X = int32(uint32(H) >> (uint(e) % 32))
	if uint32(X) < 2 {
		goto f
	}
	aw = X - 1
	ax = 3
	ay = aw & ax
	if uint32(ax) <= uint32(X-2) {
		goto G
	}
	aB = 1
H:
	aC = ay
	Z = aB*c + l1 - 13
I:
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, Z)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aD = aC - 1
	if aD != 0 {
		aC = aD
		Z = Z + c
		goto I
	}
f:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	if uint32(v) < uint32(G) {
		goto J
	}
	I = 0
K:
	aE = I + v
	if uint32(I) <= uint32(aE) {
		goto L
	}
M:
	r = Fn15082(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if r == 0 {
		goto N
	}
	bT = Fn15089(m, r, n)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT <= 0 {
		o = 0
		goto b
	}
	ad = 0
O:
	B = b + 320 + ad
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	N = 106
	bW = bV ^ N
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bW)
	aZ = B + 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	bY = bX ^ N
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(bY)
	a0 = B + 2
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	b0 = bZ ^ N
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(b0)
	a1 = B + 3
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	b2 = b1 ^ N
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(b2)
	a2 = ad + 4
	if c != a2 {
		ad = a2
		goto O
	}
	a3 = 0
	b3 = Fn15090(m, r, b+320, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 <= 0 {
		o = a3
		goto b
	}
	b5 = Fn15090(m, r, b+128, p)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 <= 0 {
		o = a3
		goto b
	}
	ae = 1
	b7 = Fn15091(m, r, l0+48, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if E == 0 {
		o = ae
		goto b
	}
	if b7 == 0 {
		o = ae
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	o = ae
b:
	Fn15083(m, r)
	a = m.M
	ca = m.ExcPending
	if ca == 0 {
		C = o
		goto d
	}
a:
	return 0
n:
	ak = b + 464
	base.MemoryFill(m, b+480, int32(0), int32(76))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(ak))) = -1167088121787636991
	p = 16
	c = 64
	j = 13855
	q = ai
	U = 13854
	d = 8
	goto e
g:
	p = R
	c = 64
	j = S
	q = ai
	U = T
	d = 8
	goto e
o:
	Q = b + 464
	base.MemoryFill(m, b+484, int32(0), int32(76))
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = -1009589776
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(Q))) = -1167088121787636991
	R = 20
	S = 13857
	T = 13856
	goto g
p:
	t = b + 464
	base.MemoryFill(m, b+496, int32(0), int32(76))
	*(*int32)(unsafe.Add(a, uint32(t)+108)) = 28
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = -644479594506691305
	*(*int64)(unsafe.Add(a, uint32(t))) = 3926247204440088280
	R = 28
	S = 13859
	T = 13858
	goto g
q:
	u = b + 464
	base.MemoryFill(m, b+496, int32(0), int32(76))
	*(*int32)(unsafe.Add(a, uint32(u)+108)) = 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(u))) = -4942790177982912921
	R = 32
	S = 13859
	T = 13858
	goto g
h:
	p = al
	c = 128
	j = am
	q = b + 464
	U = an
	d = 16
	goto e
r:
	f = b + 464
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 7105036623409894663
	*(*int64)(unsafe.Add(a, uint32(f))) = -3766243637369397544
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = a4
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = a4
	*(*int64)(unsafe.Add(a, uint32(f)+208)) = 206158430208
	al = 48
	am = 13861
	an = 13860
	goto h
s:
	g = b + 464
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(g))) = 7640891576956012808
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+64)) = a5
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = a5
	*(*int64)(unsafe.Add(a, uint32(g)+208)) = 274877906944
	al = 64
	am = 13861
	an = 13860
	goto h
t:
	base.MemoryFill(m, b+320, int32(0), c)
	goto u
v:
	base.MemoryCopy(m, b+320, a9, P)
	goto w
y:
	H = au * c
	goto z
A:
	W = d - 4
	if W != 0 {
		goto P
	}
Q:
	bw = int32(uint32(x) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b+448+W))) = uint8(bw)
	*(*uint8)(unsafe.Add(a, uint32(q-1))) = uint8(x)
	bx = int32(uint32(x) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(q-2))) = uint8(bx)
	by = int32(uint32(x) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(q-3))) = uint8(by)
	goto D
P:
	base.MemoryFill(m, b+448, int32(0), W)
	goto Q
B:
	base.MemoryFill(m, b+448, int32(0), d)
	goto C
E:
	base.MemoryCopy(m, b+192|13, l1, av)
	goto F
G:
	y = l1 - 13
	Y = 0
R:
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, y+c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, y+c<<1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, y+c*3)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	az = y + c<<2
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, az)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aA = Y + 4
	if aw&-4 != aA {
		y = az
		Y = aA
		goto R
	}
	if ay == 0 {
		goto f
	}
	aB = Y + 5
	goto H
J:
	I = au
	goto K
L:
	aF = h & as
	z = H
	i = I
S:
	aG = -1
	bF = base.B2i32(i == int32(uint32(d+h)>>(uint(e)%32)))
	if i == int32(uint32(d+h)>>(uint(e)%32)) {
		goto T
	}
	aH = aG
U:
	bG = base.B2i32(i == int32(uint32(h)>>(uint(e)%32)))
	if i == int32(uint32(h)>>(uint(e)%32)) {
		goto V
	}
	aI = aH
W:
	if i == int32(uint32(d+h)>>(uint(e)%32)) {
		goto X
	}
	J = 0
Y:
	aJ = J ^ -1
	k = 0
Z:
	aK = k + z
	if uint32(aK) < 13 {
		goto aa
	}
	if uint32(at) <= uint32(aK) {
		aa = 0
		goto i
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(k+(z+(l1-13))))))
	aa = bI
i:
	if uint32(aF) <= uint32(k) {
		goto ab
	}
	aL = 0
ac:
	if i == int32(uint32(h)>>(uint(e)%32)) {
		goto ad
	}
	K = 0
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = K
	aM = K ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = aM
	aN = aM&aa | K&128
	if uint32(k) <= uint32(aF) {
		goto af
	}
	aO = 0
ag:
	if i == int32(uint32(h)>>(uint(e)%32)) {
		goto ah
	}
	aP = aN
ai:
	aQ = aP & aI
	if uint32(c-d) <= uint32(k) {
		goto aj
	}
	aR = aQ
ak:
	*(*uint8)(unsafe.Add(a, uint32(k+b))) = uint8(aR)
	ab = k + 1
	if c != ab {
		k = ab
		goto Z
	}
	m.T0[j].(func(*base.Module, int32, int32))(m, b+464, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	m.T0[U].(func(*base.Module, int32, int32))(m, b+464, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	L = b
	A = b + 128
	aS = p
al:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if i == int32(uint32(d+h)>>(uint(e)%32)) {
		goto am
	}
	aT = 0
an:
	bO = bM | aT
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bO)
	aU = 1
	aV = A + aU
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(L+aU))))
	if i == int32(uint32(d+h)>>(uint(e)%32)) {
		goto ao
	}
	aW = 0
ap:
	bR = bP | aW
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(bR)
	ac = 2
	aX = aS - ac
	if aX != 0 {
		L = L + ac
		A = A + ac
		aS = aX
		goto al
	}
	aY = i + 1
	if uint32(aY) <= uint32(aE) {
		z = ab + z
		i = aY
		goto S
	}
	goto M
T:
	aH = 0
	goto U
V:
	aI = aG
	goto W
X:
	J = 255
	goto Y
aa:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(k+(z+O)))))
	aa = bH
	goto i
ab:
	aL = 255
	goto ac
ad:
	K = aL
	goto ae
af:
	aO = aN
	goto ag
ah:
	aP = aO
	goto ai
aj:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+(b+448+(d-c))))))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = aJ
	aR = aQ&aJ&255 | J&bJ
	goto ak
am:
	aT = bN
	goto an
ao:
	aW = bQ
	goto ap
N:
	o = 0
	goto b
}
func Fn19525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, aF, b, X, v, l, w, n, o, p, q, r, aG, aH, aI, aJ int32
	var aK, aL, A, aM, aN, aO, s, c, f, h, i, j, Y, Z, aP, aQ int32
	var aR, aS, aa, aT, aU, y, g, I, t, d, e, J, aV, aW, K, aX int32
	var ab, aY, aZ, a0, a1, a2, a3, C, a4, a5, a6, a7, x, a8, a9, ac int32
	var ba, bb, bc, bd, ad, be, ae, bf, bg, bh, af, bi, bj, ag, bk, bl int32
	var bm, ah, bn, L, D, bo, N, bp, bq, br, ai, bs, bt, bu, bv, O int32
	var bw, bx, aj, by, bz, bA, bB, ak, P, al, am, B, bC, bD, an, bE int32
	var bF, bG, bH, bI, bJ, E, bK, ao, ap, bL, aq, ar, bM, as, at, au int32
	var Q, R, F, bN, bO, bP, bQ, av, bR, bS, bT, bU, bV, bW, G, bX int32
	var bY, aw, bZ, b0, b1, b2, b3, b4, b5, b6, ax, b7, z, S, ay, az int32
	var aA, T, b8, b9, ca, cb, U, V, cc, cd, ce, cf, aB, cg, aC, W int32
	var ch, ci, aD, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, H, cu int32
	var cv, cw, cx, cy, aE, cz, cA, cB, cC, k int32
	var cD, cE, cF, cG, cH, cI int64
	u = 0
	aF = m.G0
	b = aF - 256
	m.G0 = b
	if l0 == u {
		k = u
		goto c
	}
	if l1 == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if X == 0 {
		goto f
	}
	v = l1
	l = u
	w = X
	n = u
	o = u
	p = u
	q = u
	r = u
r:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch aG - 97 {
	case 0:
		goto s
	default:
		s = l
		c = n
		f = o
		h = p
		i = q
		j = r
	case 3:
		goto t
	case 12:
		goto u
	case 15:
		goto v
	case 18:
		goto w
	}
d:
	Y = v + 20
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		v = Y
		l = s
		w = Z
		n = c
		o = f
		p = h
		q = i
		r = j
		goto r
	}
	if j == 0 {
		goto m
	}
	aP = Fn15942(m, b+228, b+80, 128)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	switch aU - 1 {
	case 0:
		goto y
	default:
	case 5:
		goto z
	}
	Fn15026(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15027(m, 8984821, 367, 8893375)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b2
	Fn15028(m, 57, 524556, 8962636, b+16)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
e:
	Fn15955(m, b+228)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	k = 0
c:
	m.G0 = b + 256
	return k
f:
	k = 1
	goto c
h:
	Fn15026(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15027(m, 8967513, A, 8614287)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	Fn15028(m, 57, 252, 8909657, b - -64)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	k = 0
	goto c
w:
	aL = Fn28015(m, 8686544, w+1)
	a = m.M
	if aL != 0 {
		s = l
		c = n
		f = o
		h = p
		i = q
		j = r
		goto d
	}
	if n == 0 {
		s = l
		c = v
		f = o
		h = p
		i = q
		j = r
		goto d
	}
	A = 121
	goto h
v:
	aK = Fn28015(m, 8853728, w+1)
	a = m.M
	if aK != 0 {
		s = l
		c = n
		f = o
		h = p
		i = q
		j = r
		goto d
	}
	if o == 0 {
		s = l
		c = n
		f = v
		h = p
		i = q
		j = r
		goto d
	}
	A = 110
	goto h
u:
	aJ = Fn28015(m, 8445376, w+1)
	a = m.M
	if aJ != 0 {
		s = l
		c = n
		f = o
		h = p
		i = q
		j = r
		goto d
	}
	if p == 0 {
		s = l
		c = n
		f = o
		h = v
		i = q
		j = r
		goto d
	}
	A = 99
	goto h
t:
	aI = Fn28015(m, 8445725, w+1)
	a = m.M
	if aI != 0 {
		s = l
		c = n
		f = o
		h = p
		i = q
		j = r
		goto d
	}
	if q == 0 {
		s = l
		c = n
		f = o
		h = p
		i = v
		j = r
		goto d
	}
	A = 75
	goto h
s:
	aH = Fn28015(m, 8894238, w+1)
	a = m.M
	if aH != 0 {
		s = l
		c = n
		f = o
		h = p
		i = q
		j = r
		goto d
	}
	if l == 0 {
		s = v
		c = n
		f = o
		h = p
		i = q
		j = v
		goto d
	}
	A = 64
	goto h
a:
	return 0
m:
	if f == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cg == 4 {
		goto A
	}
	ck = Fn15976(m, f, aB)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck != 0 {
		goto i
	}
	k = 0
	goto c
x:
	Fn15026(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn15027(m, 8984821, 331, 8893375)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aa = 0
	Fn15028(m, 57, 524303, aa, aa)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	k = 0
	goto c
B:
	ax = b + 76
	if ax == 0 {
		goto C
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b+228)+12))
	*(*int32)(unsafe.Add(a, uint32(ax))) = b7
C:
	z = b + 228
	S = 0
	ay = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ay == S {
		goto D
	}
	T = ay
E:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+24)))
	if b8&1 != 0 {
		goto F
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)+8))
	U = T + cb
n:
	V = U
G:
	Fn15955(m, b+228)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if V != 0 {
		goto H
	}
I:
	k = 0
	goto c
o:
	b4 = Fn15947(m, b+228)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto B
	}
	goto e
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	switch ad + 4 {
	case 0:
		goto J
	default:
		L = ad
	case 3:
		goto K
	}
L:
	if 1 < uint32(L+3) {
		B = L
		goto M
	}
	D = -1
N:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = Fn15178(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if N <= 0 {
		goto O
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	bv = Fn14403(m, bu)
	a = m.M
	O = base.I32_div_s(bv+7, int32(8))
	if base.B2i32(3 <= O)&base.B2i32(N <= O-2) == 0 {
		goto P
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	bB = Fn14403(m, bA)
	a = m.M
	if bB&7 == 1 {
		goto Q
	}
	ak = -2
R:
	P = O - N + ak
	if P < D {
		goto S
	}
	al = D
T:
	if D < 0 {
		goto U
	}
	am = al
V:
	B = am
M:
	if B < 0 {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if B < bF {
		goto X
	}
	E = b + 208
	if E == 0 {
		goto Y
	}
	bK = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bK
	cD = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = cD
	cE = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(E))) = cE
	ao = 1
Z:
	if ao == 0 {
		goto j
	}
	ap = b + 208
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ap == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bL
	aq = 1
ab:
	if aq == 0 {
		goto j
	}
	ar = b + 208
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ar == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bM
	as = 1
ad:
	if as == 0 {
		goto j
	}
	at = b + 208
	if at == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = B
	au = 1
af:
	if au == 0 {
		goto j
	}
	Q = b + 208
	R = 0
	F = b + 228
	bN = Fn18739(m, F)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		G = R
		goto k
	}
	if Q == 0 {
		goto ag
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b+224)))
	bQ = *(*int32)(unsafe.Add(a, _consts[104]))
	cF = *(*int64)(unsafe.Add(a, uint32(Q)))
	cG = *(*int64)(unsafe.Add(a, _consts[105]))
	cH = *(*int64)(unsafe.Add(a, uint32(b+216)))
	cI = *(*int64)(unsafe.Add(a, _consts[106]))
	av = base.B2i32(base.I64_extend_i32_u(bP^bQ)|(cF^cG|(cH^cI)) == 0)
ah:
	if av != 0 {
		goto p
	}
	bR = Fn19885(m, F, Q)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto p
	}
	G = R
k:
	if G != 0 {
		goto o
	}
j:
	Fn15026(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15027(m, 8984821, 362, 8893375)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aw = 0
	Fn15028(m, 57, 786691, aw, aw)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto e
y:
	y = b + 228
	g = 11
	I = -1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t <= 256 {
		goto ai
	}
	switch t - 1094 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	default:
	}
	switch t - 672 {
	case 0:
		goto ap
	case 1:
		goto aq
	case 2:
		goto ar
	case 3:
		goto as
	default:
	}
	if t != 257 {
		x = I
		goto g
	}
	d = 23762145
	e = g
b:
	J = 0
	aV = Fn18739(m, y)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		x = J
		goto g
	}
	K = 0
	aX = m.G0
	ab = aX - 16
	m.G0 = ab
	aY = Fn15948(m, y)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		C = K
		goto l
	}
	a0 = Fn15939(m, y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		C = K
		goto l
	}
	a2 = Fn15949(m, y, 5, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		C = K
		goto l
	}
	C = 1
l:
	m.G0 = ab + 16
	if C == 0 {
		x = J
		goto g
	}
	a4 = Fn18734(m, y, -1, d, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		x = J
		goto g
	}
	a6 = Fn18740(m, y)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	x = base.B2i32(a6 != 0)
g:
	if 0 < x {
		goto o
	}
	Fn15026(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if x == 0 {
		goto at
	}
	Fn15027(m, 8984821, 346, 8893375)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	Fn15028(m, 57, 524556, 8963047, b+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
ao:
	d = 23762134
	e = g
	goto b
an:
	d = 23762123
	e = g
	goto b
am:
	d = 23762112
	e = g
	goto b
al:
	d = 23762101
	e = g
	goto b
ak:
	d = 23762090
	e = g
	goto b
aj:
	d = 23762079
	e = g
	goto b
ar:
	d = 23762068
	e = g
	goto b
aq:
	d = 23762057
	e = g
	goto b
ap:
	d = 23762046
	e = g
	goto b
as:
	d = 23762035
	e = g
	goto b
au:
	if t != 64 {
		x = I
		goto g
	}
	d = 23762024
	e = g
	goto b
av:
	d = 23762164
	e = 7
	goto b
aw:
	d = 23762013
	e = g
	goto b
ai:
	if t <= 94 {
		goto ax
	}
	if t == 95 {
		goto av
	}
	if t != 117 {
		x = I
		goto g
	}
	d = 23762156
	e = 8
	goto b
ax:
	switch t - 3 {
	case 0:
		d = 23762002
		e = g
		goto b
	case 1:
		goto aw
	default:
		goto au
	}
at:
	Fn15027(m, 8984821, 343, 8893375)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ac = 0
	Fn15028(m, 57, 786691, ac, ac)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto e
J:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = Fn15178(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if 0 < ag {
		D = ag
		goto N
	}
	Fn15026(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15027(m, 8984821, 286, 8686507)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ah = 0
	Fn15028(m, 57, 122, ah, ah)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto e
K:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = Fn15178(m, be)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if 0 < ae {
		L = ae
		goto L
	}
	Fn15026(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15027(m, 8984821, 280, 8686507)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	af = 0
	Fn15028(m, 57, 122, af, af)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto e
O:
	Fn15026(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn15027(m, 8984821, 294, 8686507)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 57, 122, ai, ai)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto e
P:
	Fn15026(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn15027(m, 8984821, 298, 8686507)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aj = 0
	Fn15028(m, 57, 158, aj, aj)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto e
Q:
	ak = -3
	goto R
S:
	al = P
	goto T
U:
	am = P
	goto V
W:
	Fn15026(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn15027(m, 8984821, 308, 8686507)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	an = 0
	Fn15028(m, 57, 786691, an, an)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto e
X:
	Fn15026(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn15027(m, 8984821, 311, 8686507)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	Fn15028(m, 57, 172, 8962242, b+48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto e
Y:
	ao = 0
	goto Z
aa:
	aq = 0
	goto ab
ac:
	as = 0
	goto ad
ae:
	au = 0
	goto af
p:
	bT = Fn18734(m, F, -1, 23761991, 11)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		G = R
		goto k
	}
	bV = Fn18740(m, F)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	G = base.B2i32(bV != 0)
	goto k
ag:
	av = 1
	goto ah
D:
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if az == 0 {
		U = S
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if aA == 0 {
		U = S
		goto n
	}
	T = aA
	goto E
F:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(z)+8))
	V = T + b9 - ca
	goto G
H:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ce = Fn15996(m, j, V, cd)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto m
	}
	goto I
i:
	if i == 0 {
		goto q
	}
	cq = Fn15994(m, i, l0+32)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 0 {
		goto q
	}
	k = 0
	goto c
ay:
	cm = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[107])))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	co = Fn15994(m, f, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		goto i
	}
	k = 0
	goto c
A:
	aC = 1
	W = aB - aC
	if base.B2i32(uint32(W) <= 5)&(int32(base.Ui32(int32(53))>>(uint(W)%32))&aC) != 0 {
		goto ay
	}
	Fn15026(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1460, 8530671)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aD = 0
	Fn15028(m, 57, 786691, aD, aD)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto i
q:
	if h == 0 {
		goto az
	}
	cs = Fn15994(m, h, l0+96)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		k = 0
		goto c
	}
az:
	if c == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cu != 4 {
		goto aA
	}
	if uint32(H) <= 4294967291 {
		goto aB
	}
	cA = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[108])))
	cB = Fn15994(m, c, cA)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 0 {
		goto f
	}
	k = 0
	goto c
aA:
	cv = Fn15976(m, c, H)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv != 0 {
		goto f
	}
	k = 0
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	goto f
aB:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aE = Fn14337(m, cy, cx, 8963206, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if 0 < aE {
		goto aC
	}
	k = 0
	goto c
}
func Fn21132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, ay, g, az, aA, aB, aC, aD, aE, q, r, aF, aG, e, aH, R int32
	var S, T, aI, A, U, B, aJ, aK, aL, aM, aN, V, aO, aP, aQ, s int32
	var aR, aS, aT, aU, aV, C, aW, aX, aY, D, aZ, a0, W, a1, c, X int32
	var Y, E, a2, a3, F, a4, a5, G, Z, aa, a6, t, a7, ab, ac, a8 int32
	var k, a9, ba, u, bb, bc, bd, H, be, bf, I, bg, bh, bi, bj, ad int32
	var bk, bl, bm, ae, J, bn, bo, af, bp, K, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, l, ag int32
	var bK, bL, L, bM, bN, h, v, bO, bP, b, bQ, w, bR, N, bS, bT int32
	var bU, n, ah, ai, O, aj, ak, al, bV, am, bW, x, an, bX, bY, bZ int32
	var b0, ao, ap, aq, b1, y, b2, b3, b4, b5, b6, b7, b8, ar, o, i int32
	var j, d, b9, ca, cb, as, P, cc, cd, at, ce, Q, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var f int32
	var au, av, aw, ax, p int64
	_, _, _, _, _, _, _, _, _ = aX, bu, bw, bE, bG, cj, cl, ct, cv
	z = 0
	ay = m.G0
	g = ay - 32
	m.G0 = g
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if az != 0 {
		i = l2
		j = l3
		d = l4
		goto c
	}
	if l1 != 9 {
		goto m
	}
	if l4 != 0 {
		goto m
	}
	f = z
b:
	m.G0 = g + 32
	return f
c:
	Fn21067(m, i)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn21067(m, j)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if d == 0 {
		goto s
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < cb {
		goto t
	}
u:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q != 0 {
		goto v
	}
w:
	cp = *(*int32)(unsafe.Add(a, _consts[109]))
	if cp != 0 {
		goto x
	}
y:
	cx = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[cx].(func(*base.Module, int32))(m, d)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	f = 0
	goto b
m:
	if l1 == 9 {
		goto z
	}
	if l2 == 0 {
		f = l3
		goto b
	}
z:
	if l1 == 9 {
		goto A
	}
	if l3 == 0 {
		f = l2
		goto b
	}
A:
	if l1 == 9 {
		goto B
	}
	ag = 2
	if l1 == 3 {
		h = ag
		goto d
	}
	if 2 < uint32(l1) {
		goto C
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l1 == bK {
		goto D
	}
	L = ag
E:
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bM != l1 {
		h = L
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	h = L + bN - 1
d:
	v = h<<2 + 40
	bO = Fn19928(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto F
	}
G:
	if v == 0 {
		i = l2
		j = l3
		d = l4
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	i = l2
	j = l3
	d = l4
	goto c
e:
	if o != 0 {
		f = o
		goto b
	}
	i = l2
	j = l3
	d = l4
	goto c
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aA == 0 {
		h = z
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if aC < 2 {
		h = z
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aD != 0 {
		l = 0
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	q = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	r = q<<2 + 44
	aF = Fn19928(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto H
	}
I:
	R = 0
	if r <= R {
		l = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	l = 0
f:
	o = l
	goto e
J:
	if r != 0 {
		goto K
	}
L:
	S = l4 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	T = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 14189
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aI - T
	if 0 < q {
		goto M
	}
N:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bk != 0 {
		goto O
	}
	if l4 != 0 {
		goto P
	}
Q:
	l = e
	goto f
a:
	return 0
H:
	e = Fn19930(m, base.I64_extend_i32_s(r))
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if e != 0 {
		goto J
	}
	goto I
K:
	base.MemoryFill(m, e, int32(0), r)
	goto L
M:
	A = e + 40
	U = q
	B = 32
R:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ != 0 {
		goto h
	}
	aK = Fn19928(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, _consts[109]))
	if aM != 0 {
		goto S
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[111]))
	W = m.T0[a0].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if W != 0 {
		c = W
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
h:
	ad = U - 1
	if ad != 0 {
		A = A + 4
		U = ad
		B = B + 24
		goto R
	}
	goto N
j:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if E&7 == X {
		goto T
	}
	G = E
	Z = Y
U:
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G + aa
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	a6 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(Z+G<<2))) = c
	t = a6 + B
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a7 != 0 {
		H = 0
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t-8)))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac < 0 {
		goto V
	}
	k = ac
W:
	a9 = Fn19928(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto o
	}
	u = Fn19930(m, base.I64_extend_i32_s(k)+1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if u == 0 {
		goto o
	}
	if k != 0 {
		goto X
	}
Y:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(u+k))) = uint8(bc)
	H = u
n:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(t-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bf
	I = 0
	bg = Fn21134(m, l0, I, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn21132(m, l0, 9, I, I, bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bi
	goto h
S:
	aN = *(*int32)(unsafe.Add(a, _consts[112]))
	V = m.T0[aN].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(aP) <= 43 {
		goto Z
	}
aa:
	au = *(*int64)(unsafe.Add(a, _consts[114]))
	if au <= 0 {
		goto k
	}
	av = base.I64_extend_i32_s(V)
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[115])))
	if au-av <= aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 0
k:
	aQ = *(*int32)(unsafe.Add(a, _consts[111]))
	s = m.T0[aQ].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[117]))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[115]))
	C = aT + aV
	*(*int32)(unsafe.Add(a, _consts[115])) = C
	aW = *(*int32)(unsafe.Add(a, _consts[118]))
	if uint32(aW) < uint32(C) {
		goto ac
	}
ad:
	aX = 25704452
	aY = *(*int32)(unsafe.Add(a, _consts[119]))
	D = aY + 1
	*(*int32)(unsafe.Add(a, _consts[119])) = D
	aZ = *(*int32)(unsafe.Add(a, _consts[120]))
	if uint32(D) <= uint32(aZ) {
		c = s
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = D
	c = s
	goto j
Z:
	*(*int32)(unsafe.Add(a, _consts[113])) = 44
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[116])) = 1
	ax = *(*int64)(unsafe.Add(a, _consts[121]))
	if ax == 0 {
		goto k
	}
	if aw < ax-av {
		goto k
	}
	goto i
ac:
	*(*int32)(unsafe.Add(a, _consts[118])) = C
	goto ad
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	H = 0
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	Fn21125(m, c)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto h
T:
	a2 = Fn19928(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto p
	}
	F = Fn19932(m, Y, base.I64_extend_i32_u(E<<2+32))
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if F == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = F
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = a5
	Z = F
	goto U
V:
	a8 = Fn28022(m, ab)
	a = m.M
	k = a8
	goto W
X:
	base.MemoryCopy(m, u, ab, k)
	goto Y
O:
	Fn21067(m, e)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	l = 0
	goto f
P:
	bm = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if 0 < bm {
		goto ae
	}
af:
	K = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if K != 0 {
		goto ag
	}
ah:
	bA = *(*int32)(unsafe.Add(a, _consts[109]))
	if bA != 0 {
		goto ai
	}
aj:
	bI = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[bI].(func(*base.Module, int32))(m, l4)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto Q
ae:
	ae = 0
	J = S
ak:
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn21125(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	af = ae + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if af < bp {
		ae = af
		J = J + 4
		goto ak
	}
	goto af
ag:
	bq = *(*int32)(unsafe.Add(a, _consts[109]))
	if bq != 0 {
		goto al
	}
am:
	by = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[by].(func(*base.Module, int32))(m, K)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto ah
al:
	br = *(*int32)(unsafe.Add(a, _consts[117]))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = 25704416
	bv = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = bv - bs
	bw = 25704452
	bx = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = bx - 1
	goto am
ai:
	bB = *(*int32)(unsafe.Add(a, _consts[117]))
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, l4)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 25704416
	bF = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = bF - bC
	bG = 25704452
	bH = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = bH - 1
	goto aj
C:
	h = 0
	goto d
D:
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	L = bL + 1
	goto E
an:
	if v != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	switch l1 - 1 {
	case 0:
		ah = 14186
		goto q
	case 1:
		goto aq
	default:
	case 8:
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14190
	if l1 != 9 {
		goto r
	}
as:
	ai = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if 0 < ai {
		goto at
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+68))
	if b0 == 0 {
		f = b
		goto b
	}
	y = 9063816
l:
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	Fn21128(m, l0, 9237197, g)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn21067(m, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	i = l2
	j = l3
	d = 0
	goto c
F:
	b = Fn19930(m, base.I64_extend_i32_u(v))
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if b != 0 {
		goto an
	}
	goto G
ao:
	base.MemoryFill(m, b, int32(0), v)
	goto ap
r:
	Fn21141(m, b, l2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn21141(m, b, l3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b6 < 257 {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 256
	Fn21128(m, l0, 9244116, g+16)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn21067(m, b)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ar = 0
	i = ar
	j = ar
	d = l4
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	goto r
aq:
	ah = 14189
	goto q
ar:
	w = 14187
	bR = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if bR != 1 {
		n = w
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if bS != 1 {
		n = w
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)+40))
	if bT != 0 {
		n = w
		goto g
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(N)+21)))
	if bU != 0 {
		n = w
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	n = 14188
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	goto as
au:
	ao = 8801085
	ap = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if 1 < aq {
		y = ao
		goto l
	}
	if aq != 1 {
		o = b
		goto e
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+21)))
	if b1 == 0 {
		o = b
		goto e
	}
	y = ao
	goto l
at:
	O = l4 + 12
	aj = 0
	ak = ai
av:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(al))) = b
	bV = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if bV == 0 {
		goto aw
	}
	x = ak
ax:
	an = aj + 1
	if an < x {
		O = O + 4
		aj = an
		ak = x
		goto av
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+68))
	if bY == 0 {
		o = b
		goto e
	}
	if x == 1 {
		goto au
	}
	y = 9063816
	goto l
aw:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	bW = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	x = bW
	goto ax
s:
	f = 0
	goto b
t:
	as = 0
	P = d + 12
ay:
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn21125(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	at = as + 1
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at < ce {
		as = at
		P = P + 4
		goto ay
	}
	goto u
v:
	cf = *(*int32)(unsafe.Add(a, _consts[109]))
	if cf != 0 {
		goto az
	}
aA:
	cn = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[cn].(func(*base.Module, int32))(m, Q)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto w
az:
	cg = *(*int32)(unsafe.Add(a, _consts[117]))
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = 25704416
	ck = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = ck - ch
	cl = 25704452
	cm = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = cm - 1
	goto aA
x:
	cq = *(*int32)(unsafe.Add(a, _consts[117]))
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = 25704416
	cu = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = cu - cr
	cv = 25704452
	cw = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = cw - 1
	goto y
}
func Fn21244(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, E, aw, bN, bO, k, ax, bP, n, ay, bQ, o, az, bR int64
	var bS, bT, d6, W, bU, bV, aA, aB, bW, X, F, d7, bX, d8, bY, d9 int32
	var bZ, ea, aC, b0, b1, b2, b3, b4, aD, aE, b5, eb, b6, b7, b8, Y int32
	var aF, aG, G, aH, aI, b9, l, ec, ed, aJ, aK, aL, ca, cb, cc, aM int32
	var cd, aN, ce, ee, cf, ef, eg, aO, Z, eh, aP, cg, aQ, ch, v, ei int32
	var w, ci, cj, ck, aR, aS, aa, ej, ab, cl, ek, cm, el, cn, em, aT int32
	var aU, co, cp, aV, aW, cq, en, cr, cs, ct, aX, eo, cu, ep, cv, eq int32
	var er, es, et, eu, ev, ew, ex, ey, ez, cw, cx, aY, aZ, cy, ac, H int32
	var eA, cz, eB, cA, eC, cB, eD, a0, cC, cD, cE, cF, cG, a1, a2, cH int32
	var eE, cI, cJ, cK, ad, eF, cL, cM, eG, eH, cN, cO, a3, c, eI, cP int32
	var eJ, eK, cQ, eL, cR, eM, f, cS, eN, eO, eP, I, J, a4, ae, eQ int32
	var a5, a6, eR, eS, cT, cU, z, a7, af, cV, eT, cW, cX, eU, eV, eW int32
	var cY, ag, cZ, c0, a8, a9, c1, eX, ba, c2, bb, q, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, c3, bc, e6, ah, c4, c5, c6, c7, c8, c9, e7, e8 int32
	var da, K, e9, fa, bd, db, fb, b, be, bf, L, x, fc, fd, dc, dd int32
	var fe, ff, fg, N, r, de, bg, df, fh, fi, dg, fj, dh, fk, fl, di int32
	var O, dj, fm, g, dk, fn, fo, fp, P, Q, bh, ai, fq, bi, bj, fr int32
	var fs, dl, dm, A, bk, aj, dn, ft, do, dp, fu, fv, fw, dq, ak, dr int32
	var ds, bl, bm, dt, fx, bn, du, bo, s, fy, fz, fA, fB, fC, fD, fE int32
	var fF, dv, bp, fG, al, dw, dx, dy, dz, dA, dB, dC, dD, bq, dE, br int32
	var R, h, am, an, d, p, ao, dF, fH, fI, bs, fJ, i, fK, fL, fM int32
	var S, T, bt, ap, fN, bu, bv, fO, fP, dG, dH, B, bw, aq, dI, fQ int32
	var dJ, dK, fR, fS, fT, dL, ar, dM, dN, bx, by, dO, fU, bz, dP, bA int32
	var t, fV, fW, fX, fY, fZ, f0, f1, f2, dQ, bB, f3, dR, bC, f4, bD int32
	var dS, j, f5, C, f6, f7, f8, U, V, bE, as, f9, bF, bG, ga, gb int32
	var dT, dU, D, bH, at, dV, gc, dW, dX, gd, ge, gf, dY, au, dZ, d0 int32
	var bI, bJ, d1, gg, bK, d2, bL, u, gh, gi, gj, gk, gl, gm, gn, gp int32
	var d3, bM, gq, d4, av, d5, gr, y int32
	_, _, _ = eu, ew, fi
	e = l1
	bS = l4
	bT = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l6 <= bT {
		goto p
	}
	bU = l6 & 3
	bV = 13
	if 4 <= uint32(l6) {
		goto q
	}
	b3 = bV
	b4 = l6
r:
	aD = b3
	aE = l5 + b4 - 1
	b5 = bU
s:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	b6 = eb ^ aD<<3 ^ aD
	b7 = 1
	b8 = b5 - b7
	if b8 != 0 {
		aD = b6
		aE = aE - b7
		b5 = b8
		goto s
	}
	Y = b6
f:
	aF = base.B2i32(d6 != 0)
	aG = l6 + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = bS & 255
	aI = base.I32_rem_u_s(aH^Y<<3^Y, W)
	b9 = *(*int32)(unsafe.Add(a, uint32(G+aI<<2)))
	if b9 != 0 {
		goto t
	}
u:
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if W <= ee<<1 {
		goto v
	}
	cL = aI
w:
	cM = 7
	eG = Fn19928(m)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG != 0 {
		y = cM
		goto b
	}
	cN = 128
	cO = l6 + 106
	if uint32(cO) <= uint32(cN) {
		goto x
	}
	a3 = cO
y:
	c = Fn19930(m, base.I64_extend_i32_u(a3))
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if c == 0 {
		y = cM
		goto b
	}
	cP = l6 + 41
	E = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a3
	if l6 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aG
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(c+40+aG))) = uint8(eJ)
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cQ = eK + cL<<2
	eL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eL
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cP
	cR = 1
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eM + cR
	*(*int32)(unsafe.Add(a, uint32(cQ))) = c
	f = cP + c
	if uint64(e) <= 127 {
		goto B
	}
	if uint64(e) <= 16383 {
		goto C
	}
	if uint64(e) <= 72057594037927935 {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(e)
	bb = base.I32_wrap_i64(e)
	q = 128
	eY = int32(uint32(bb)>>8) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(eY)
	eZ = int32(uint32(bb)>>15) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(eZ)
	e0 = int32(uint32(bb)>>22) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(e0)
	e1 = base.I32_wrap_i64(int64(uint64(e)>>29)) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(e1)
	e2 = base.I32_wrap_i64(int64(uint64(e)>>36)) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(e2)
	e3 = base.I32_wrap_i64(int64(uint64(e)>>43)) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(e3)
	e4 = base.I32_wrap_i64(int64(uint64(e)>>50)) | q
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(e4)
	e5 = base.I32_wrap_i64(int64(uint64(e)>>57)) | q
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e5)
	c3 = 9
E:
	bc = c3
g:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = e6 + bc
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c5 == 1 {
		R = l0
		h = l2
		am = l3
		an = c4
		d = c
		p = ah
		ao = aF
		goto d
	}
	if c5 != 0 {
		goto F
	}
	c6 = 0
G:
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(c6)
	dA = l0
	dB = l2
	dC = l3
	dD = c4
	bq = c
	dE = aF
	br = ah + 1
H:
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = br
	R = dA
	h = dB
	am = dC
	an = dD
	d = bq
	p = br
	ao = dE
d:
	if 0 <= h {
		goto I
	}
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(f4)
	av = p
e:
	d5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = gr + (an + av)
	y = 0
b:
	return y
p:
	Y = 13
	goto f
q:
	aA = bV
	aB = l6
	bW = l6 & 2147483644
J:
	X = aB + (l5 - 4)
	F = 3
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(X+F))))
	bX = d7 ^ aA<<(uint(F)%32) ^ aA
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(X+2))))
	bY = bX<<(uint(F)%32) ^ d8 ^ bX
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(X+1))))
	bZ = bY<<(uint(F)%32) ^ d9 ^ bY
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aC = bZ<<(uint(F)%32) ^ ea ^ bZ
	b0 = 4
	b1 = aB - b0
	b2 = bW - b0
	if b2 != 0 {
		aA = aC
		aB = b1
		bW = b2
		goto J
	}
	if bU == 0 {
		Y = aC
		goto f
	}
	b3 = aC
	b4 = b1
	goto r
K:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if 21 < c7-c8 {
		goto L
	}
	c9 = 7
	e7 = Fn19928(m)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	if e7 != 0 {
		y = c9
		goto b
	}
	da = c7 << 1
	K = Fn19932(m, l, base.I64_extend_i32_s(da))
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if K == 0 {
		y = c9
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = da
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bd = fa + aI<<2
M:
	db = *(*int32)(unsafe.Add(a, uint32(bd)))
	if db != l {
		bd = db
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = K
	fb = *(*int32)(unsafe.Add(a, uint32(K)+16))
	b = K
	be = fb
N:
	bf = 0 - be
	bO = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if e == bO {
		R = l0
		h = l2
		am = l3
		an = bf
		d = b
		p = be
		ao = aF
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if L == 0 {
		goto O
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fc == 1 {
		goto P
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	N = x + (L ^ -1)
	r = fg + N<<1
	if r <= 127 {
		goto Q
	}
	if 16384 <= uint32(r) {
		goto R
	}
	if N != 0 {
		goto S
	}
T:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dh = b + fj
	fk = r & 127
	*(*uint8)(unsafe.Add(a, uint32(dh)+1)) = uint8(fk)
	fl = int32(uint32(r)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(fl)
	di = 2
U:
	O = x + di - 1
c:
	dj = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(dj)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
O:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = b + fm
	k = e - bO
	if uint64(k) <= 127 {
		goto V
	}
	if uint64(k) <= 16383 {
		goto W
	}
	if uint64(k) <= 72057594037927935 {
		goto X
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(k)
	bo = base.I32_wrap_i64(k)
	s = 128
	fy = int32(uint32(bo)>>8) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(fy)
	fz = int32(uint32(bo)>>15) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(fz)
	fA = int32(uint32(bo)>>22) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(fA)
	fB = base.I32_wrap_i64(int64(uint64(k)>>29)) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(fB)
	fC = base.I32_wrap_i64(int64(uint64(k)>>36)) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(fC)
	fD = base.I32_wrap_i64(int64(uint64(k)>>43)) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(fD)
	fE = base.I32_wrap_i64(int64(uint64(k)>>50)) | s
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(fE)
	fF = base.I32_wrap_i64(int64(uint64(k)>>57)) | s
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(fF)
	dv = 9
Y:
	bp = dv
h:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	fG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = fG + bp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	dw = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dx == 1 {
		R = l0
		h = l2
		am = l3
		an = bf
		d = b
		p = al
		ao = dw
		goto d
	}
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dy
	if dx != 0 {
		goto Z
	}
	dz = dy
aa:
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(dz)
	dA = l0
	dB = l2
	dC = l3
	dD = bf
	bq = b
	dE = dw
	br = al + 1
	goto H
t:
	l = b9
ab:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l)+40)))
	if ec != aH {
		goto i
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if ed != aG {
		goto i
	}
	aJ = 0
	if l6 == aJ {
		aN = aJ
		goto j
	}
	aK = l + 41
	aL = l5
	ca = l6
ac:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if cb == cc {
		goto ad
	}
	aN = cb - cc
j:
	if aN == 0 {
		goto K
	}
i:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if ce != 0 {
		l = ce
		goto ab
	}
	goto u
ad:
	aM = 1
	cd = ca - aM
	if cd != 0 {
		aK = aK + aM
		aL = aL + aM
		ca = cd
		goto ac
	}
	aN = aJ
	goto j
v:
	cf = 7
	ef = Fn19928(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ef != 0 {
		y = cf
		goto b
	}
	aO = W << 3
	Z = Fn19930(m, base.I64_extend_i32_u(aO))
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if Z == 0 {
		y = cf
		goto b
	}
	if aO != 0 {
		goto ae
	}
af:
	aP = W << 1
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < cg {
		goto ag
	}
	if G == 0 {
		goto ah
	}
ai:
	eq = *(*int32)(unsafe.Add(a, _consts[109]))
	if eq != 0 {
		goto aj
	}
ak:
	ey = *(*int32)(unsafe.Add(a, _consts[110]))
	m.T0[ey].(func(*base.Module, int32))(m, G)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aP
	if l6 <= 0 {
		goto al
	}
	cw = l6 & 3
	cx = 13
	if 4 <= uint32(l6) {
		goto am
	}
	cF = cx
	cG = l6
an:
	a1 = cF
	a2 = l5 + cG - 1
	cH = cw
ao:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	cI = eE ^ a1<<3 ^ a1
	cJ = 1
	cK = cH - cJ
	if cK != 0 {
		a1 = cI
		a2 = a2 - cJ
		cH = cK
		goto ao
	}
	ad = cI
k:
	eF = base.I32_rem_u_s(ad<<3^aH^ad, aP)
	cL = eF
	goto w
a:
	return 0
ae:
	base.MemoryFill(m, Z, int32(0), aO)
	goto af
ag:
	aQ = bT
ap:
	ch = G + aQ<<2
aq:
	v = *(*int32)(unsafe.Add(a, uint32(ch)))
	if v != 0 {
		goto ar
	}
	cv = aQ + 1
	if cv != cg {
		aQ = cv
		goto ap
	}
	goto ai
ar:
	ei = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ei
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if w <= 0 {
		goto as
	}
	ci = w & 3
	cj = 13
	if 4 <= uint32(w) {
		goto at
	}
	co = cj
	cp = w
au:
	aV = co
	aW = cp + v + 39
	cq = ci
av:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	cr = en ^ aV<<3 ^ aV
	cs = 1
	ct = cq - cs
	if ct != 0 {
		aV = cr
		aW = aW - cs
		cq = ct
		goto av
	}
	aX = cr
l:
	eo = base.I32_rem_u_s(aX, aP)
	cu = Z + eo<<2
	ep = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ep
	*(*int32)(unsafe.Add(a, uint32(cu))) = v
	goto aq
as:
	aX = 13
	goto l
at:
	ck = 0
	aR = cj
	aS = ck
aw:
	aa = aS + (v + w)
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aa+39))))
	ab = 3
	cl = ej ^ aR<<(uint(ab)%32) ^ aR
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aa+38))))
	cm = cl<<(uint(ab)%32) ^ ek ^ cl
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aa+37))))
	cn = cm<<(uint(ab)%32) ^ el ^ cm
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aa+36))))
	aT = cn<<(uint(ab)%32) ^ em ^ cn
	aU = aS - 4
	if ck-w&2147483644 != aU {
		aR = aT
		aS = aU
		goto aw
	}
	if ci == 0 {
		aX = aT
		goto l
	}
	co = aT
	cp = aU + w
	goto au
aj:
	er = *(*int32)(unsafe.Add(a, _consts[117]))
	es = m.T0[er].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	eu = 25704416
	ev = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = ev - es
	ew = 25704452
	ex = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, _consts[119])) = ex - 1
	goto ak
al:
	ad = 13
	goto k
am:
	aY = cx
	aZ = l6
	cy = l6 & 2147483644
ax:
	ac = aZ + (l5 - 4)
	H = 3
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ac+H))))
	cz = eA ^ aY<<(uint(H)%32) ^ aY
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ac+2))))
	cA = cz<<(uint(H)%32) ^ eB ^ cz
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ac+1))))
	cB = cA<<(uint(H)%32) ^ eC ^ cA
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	a0 = cB<<(uint(H)%32) ^ eD ^ cB
	cC = 4
	cD = aZ - cC
	cE = cy - cC
	if cE != 0 {
		aY = a0
		aZ = cD
		cy = cE
		goto ax
	}
	if cw == 0 {
		ad = a0
		goto k
	}
	cF = a0
	cG = cD
	goto an
x:
	a3 = cN
	goto y
z:
	base.MemoryCopy(m, c+41, l5, l6)
	goto A
B:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(e)
	bc = cR
	goto g
C:
	cS = base.I32_wrap_i64(e)
	eN = cS & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(eN)
	eO = int32(uint32(cS)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(eO)
	bc = 2
	goto g
D:
	eP = m.G0
	I = eP - 16
	aw = e
	J = 1
	a4 = I + 3
	ae = 0
ay:
	eQ = base.I32_wrap_i64(aw) | 128
	*(*uint8)(unsafe.Add(a, uint32(ae+(I+6)))) = uint8(eQ)
	a5 = 1
	a6 = ae + a5
	bN = int64(uint64(aw) >> 7)
	if bN != 0 {
		aw = bN
		J = J + a5
		a4 = a4 + a5
		ae = a6
		goto ay
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(I)+6)))
	eS = eR & 127
	*(*uint8)(unsafe.Add(a, uint32(I)+6)) = uint8(eS)
	cT = J & 3
	cU = 0
	if 4 <= uint32(J) {
		goto az
	}
	cZ = ae
	c0 = cU
aA:
	a8 = f + c0
	a9 = I + 6 + cZ
	c1 = cT
aB:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(eX)
	ba = 1
	c2 = c1 - ba
	if c2 != 0 {
		a8 = a8 + ba
		a9 = a9 - ba
		c1 = c2
		goto aB
	}
aC:
	c3 = a6
	goto E
az:
	z = a4
	a7 = cU
aD:
	af = f + a7
	cV = 3
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(z+cV))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(eT)
	cW = 1
	cX = 2
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(z+cX))))
	*(*uint8)(unsafe.Add(a, uint32(af+cW))) = uint8(eU)
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(z+cW))))
	*(*uint8)(unsafe.Add(a, uint32(af+cX))) = uint8(eV)
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(af+cV))) = uint8(eW)
	cY = 4
	ag = a7 + cY
	if J&-4 != ag {
		z = z - cY
		a7 = ag
		goto aD
	}
	if cT == 0 {
		goto aC
	}
	cZ = ag ^ -1 + a6
	c0 = ag
	goto aA
F:
	c6 = -1
	goto G
L:
	b = l
	be = c8
	goto N
P:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if fd == 0 {
		O = x
		goto c
	}
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(x+b))) = uint8(dc)
	dd = x + 1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if fe != dc {
		ff = 0
		*(*uint8)(unsafe.Add(a, uint32(dd+b))) = uint8(ff)
		O = x + 2
		goto c
	}
	O = dd
	goto c
Q:
	*(*uint8)(unsafe.Add(a, uint32(L+b))) = uint8(r)
	O = x
	goto c
R:
	if uint32(r) < 268435456 {
		goto aE
	}
	de = 5
aF:
	if uint32(r) < 2097152 {
		goto aG
	}
	bg = de
aH:
	if N != 0 {
		goto aI
	}
aJ:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fi = Fn20347(m, b+fh, base.I64_extend_i32_u(r))
	a = m.M
	di = bg
	goto U
aE:
	de = 4
	goto aF
aG:
	bg = 3
	goto aH
aI:
	df = L + b
	base.MemoryCopy(m, df+bg, df+1, N)
	goto aJ
S:
	dg = L + b
	base.MemoryCopy(m, dg+2, dg+1, N)
	goto T
V:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(k)
	bp = 1
	goto h
W:
	dk = base.I32_wrap_i64(k)
	fn = dk & 127
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(fn)
	fo = int32(uint32(dk)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(fo)
	bp = 2
	goto h
X:
	fp = m.G0
	P = fp - 16
	ax = k
	Q = 1
	bh = P + 3
	ai = 0
aK:
	fq = base.I32_wrap_i64(ax) | 128
	*(*uint8)(unsafe.Add(a, uint32(ai+(P+6)))) = uint8(fq)
	bi = 1
	bj = ai + bi
	bP = int64(uint64(ax) >> 7)
	if bP != 0 {
		ax = bP
		Q = Q + bi
		bh = bh + bi
		ai = bj
		goto aK
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(P)+6)))
	fs = fr & 127
	*(*uint8)(unsafe.Add(a, uint32(P)+6)) = uint8(fs)
	dl = Q & 3
	dm = 0
	if 4 <= uint32(Q) {
		goto aL
	}
	dr = ai
	ds = dm
aM:
	bl = g + ds
	bm = P + 6 + dr
	dt = dl
aN:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(fx)
	bn = 1
	du = dt - bn
	if du != 0 {
		bl = bl + bn
		bm = bm - bn
		dt = du
		goto aN
	}
aO:
	dv = bj
	goto Y
aL:
	A = bh
	bk = dm
aP:
	aj = g + bk
	dn = 3
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(A+dn))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ft)
	do = 1
	dp = 2
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(A+dp))))
	*(*uint8)(unsafe.Add(a, uint32(aj+do))) = uint8(fu)
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(A+do))))
	*(*uint8)(unsafe.Add(a, uint32(aj+dp))) = uint8(fv)
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(aj+dn))) = uint8(fw)
	dq = 4
	ak = bk + dq
	if Q&-4 != ak {
		A = A - dq
		bk = ak
		goto aP
	}
	if dl == 0 {
		goto aO
	}
	dr = ak ^ -1 + bj
	ds = ak
	goto aM
Z:
	dz = -1
	goto aa
m:
	j = d + dS
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	C = bD - f5 + 2
	if uint32(C) <= 127 {
		goto aQ
	}
	if uint32(C) <= 16383 {
		goto aR
	}
	o = base.I64_extend_i32_s(C)
	if uint64(o) <= 72057594037927935 {
		goto aS
	}
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(o)
	bL = base.I32_wrap_i64(o)
	u = 128
	gh = int32(uint32(bL)>>8) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+7)) = uint8(gh)
	gi = int32(uint32(bL)>>15) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+6)) = uint8(gi)
	gj = int32(uint32(bL)>>22) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+5)) = uint8(gj)
	gk = base.I32_wrap_i64(int64(uint64(o)>>29)) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(gk)
	gl = base.I32_wrap_i64(int64(uint64(o)>>36)) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(gl)
	gm = base.I32_wrap_i64(int64(uint64(o)>>43)) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(gm)
	gn = base.I32_wrap_i64(int64(uint64(o)>>50)) | u
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(gn)
	gp = base.I32_wrap_i64(int64(uint64(o)>>57)) | u
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(gp)
	d3 = 9
aT:
	bM = d3
n:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bD
	gq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d4 = gq + bM
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d4
	av = d4
	goto e
aU:
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(h)
	bD = h
	dS = p
	goto m
I:
	dF = *(*int32)(unsafe.Add(a, uint32(R)))
	if dF == 1 {
		goto aV
	}
	fI = int32(*(*int16)(unsafe.Add(a, uint32(d)+26)))
	if fI != h {
		goto aW
	}
	bC = p
aX:
	if ao != 0 {
		av = bC
		goto e
	}
	bD = am
	dS = bC
	goto m
aV:
	fH = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(fH)
	av = p
	goto e
aW:
	if dF != 0 {
		goto aU
	}
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p + bs
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(bs)
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = d + fJ
	if uint32(h) <= 127 {
		goto aY
	}
	if uint32(h) <= 16383 {
		goto aZ
	}
	n = base.I64_extend_i32_u(h)
	if uint64(n) <= 72057594037927935 {
		goto a0
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(n)
	bA = base.I32_wrap_i64(n)
	t = 128
	fV = int32(uint32(bA)>>8) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(fV)
	fW = int32(uint32(bA)>>15) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(fW)
	fX = int32(uint32(bA)>>22) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(fX)
	fY = base.I32_wrap_i64(int64(uint64(n)>>29)) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(fY)
	fZ = base.I32_wrap_i64(int64(uint64(n)>>36)) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(fZ)
	f0 = base.I32_wrap_i64(int64(uint64(n)>>43)) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(f0)
	f1 = base.I32_wrap_i64(int64(uint64(n)>>50)) | t
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(f1)
	f2 = base.I32_wrap_i64(int64(uint64(n)>>57)) | t
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(f2)
	dQ = 9
a1:
	bB = dQ
o:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+26)) = uint16(h)
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dR = f3 + bB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dR
	bC = dR
	goto aX
aY:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(h)
	bB = bs
	goto o
aZ:
	fK = h & 127
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(fK)
	fL = int32(uint32(h)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(fL)
	bB = 2
	goto o
a0:
	fM = m.G0
	S = fM - 16
	ay = n
	T = 1
	bt = S + 3
	ap = 0
a2:
	fN = base.I32_wrap_i64(ay) | 128
	*(*uint8)(unsafe.Add(a, uint32(ap+(S+6)))) = uint8(fN)
	bu = 1
	bv = ap + bu
	bQ = int64(uint64(ay) >> 7)
	if bQ != 0 {
		ay = bQ
		T = T + bu
		bt = bt + bu
		ap = bv
		goto a2
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(S)+6)))
	fP = fO & 127
	*(*uint8)(unsafe.Add(a, uint32(S)+6)) = uint8(fP)
	dG = T & 3
	dH = 0
	if 4 <= uint32(T) {
		goto a3
	}
	dM = ap
	dN = dH
a4:
	bx = i + dN
	by = S + 6 + dM
	dO = dG
a5:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(fU)
	bz = 1
	dP = dO - bz
	if dP != 0 {
		bx = bx + bz
		by = by - bz
		dO = dP
		goto a5
	}
a6:
	dQ = bv
	goto a1
a3:
	B = bt
	bw = dH
a7:
	aq = i + bw
	dI = 3
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+dI))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(fQ)
	dJ = 1
	dK = 2
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(B+dK))))
	*(*uint8)(unsafe.Add(a, uint32(aq+dJ))) = uint8(fR)
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(B+dJ))))
	*(*uint8)(unsafe.Add(a, uint32(aq+dK))) = uint8(fS)
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(aq+dI))) = uint8(fT)
	dL = 4
	ar = bw + dL
	if T&-4 != ar {
		B = B - dL
		bw = ar
		goto a7
	}
	if dG == 0 {
		goto a6
	}
	dM = ar ^ -1 + bv
	dN = ar
	goto a4
aQ:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(C)
	bM = 1
	goto n
aR:
	f6 = C & 127
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(f6)
	f7 = int32(uint32(C)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(f7)
	bM = 2
	goto n
aS:
	f8 = m.G0
	U = f8 - 16
	az = o
	V = 1
	bE = U + 3
	as = 0
a8:
	f9 = base.I32_wrap_i64(az) | 128
	*(*uint8)(unsafe.Add(a, uint32(as+(U+6)))) = uint8(f9)
	bF = 1
	bG = as + bF
	bR = int64(uint64(az) >> 7)
	if bR != 0 {
		az = bR
		V = V + bF
		bE = bE + bF
		as = bG
		goto a8
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(U)+6)))
	gb = ga & 127
	*(*uint8)(unsafe.Add(a, uint32(U)+6)) = uint8(gb)
	dT = V & 3
	dU = 0
	if 4 <= uint32(V) {
		goto a9
	}
	dZ = as
	d0 = dU
ba:
	bI = j + d0
	bJ = U + 6 + dZ
	d1 = dT
bb:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(gg)
	bK = 1
	d2 = d1 - bK
	if d2 != 0 {
		bI = bI + bK
		bJ = bJ - bK
		d1 = d2
		goto bb
	}
bc:
	d3 = bG
	goto aT
a9:
	D = bE
	bH = dU
bd:
	at = j + bH
	dV = 3
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(D+dV))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(gc)
	dW = 1
	dX = 2
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(D+dX))))
	*(*uint8)(unsafe.Add(a, uint32(at+dW))) = uint8(gd)
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(D+dW))))
	*(*uint8)(unsafe.Add(a, uint32(at+dX))) = uint8(ge)
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(at+dV))) = uint8(gf)
	dY = 4
	au = bH + dY
	if V&-4 != au {
		D = D - dY
		bH = au
		goto bd
	}
	if dT == 0 {
		goto bc
	}
	dZ = au ^ -1 + bG
	d0 = au
	goto ba
}
func Fn21307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, S, b, aj, bE, ak, t, g, o, T, bF, u, bG, bH, al, U int32
	var p, bI, am, an, V, h, c, v, w, ao, ap, W, aq, ar, i, X int32
	var as, at, x, y, au, av, bJ, bK, bL, bM, aw, ax, z, A, ay, az int32
	var aA, aB, aC, bN, aD, aE, j, aF, Y, bO, bP, bQ, B, C, d, D int32
	var E, aG, aH, Z, aI, aJ, k, aa, aK, aL, F, q, aM, aN, aO, aP int32
	var aQ, aR, G, r, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, bR, bS, bT, a5, ab, ac int32
	var l, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 int64
	var b9, ca, cb, a6, e, ad, cc, cd, ce, cf, cg, ch, ci, cj, a7, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, cC, cD, H, ae int64
	var f, I, a8, a9, ba, bb, J, bc, bd, be, bf, af, bg, n, K, s float64
	var L, bh, bi, bj, bk, N, O, bl, bm, bn, bo, P, bp, bq, br, bs float64
	var bt, bu, bv, bw, Q, bx, ag, ah, ai float64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT float32
	var cU, cV, cW, cX, cY, cZ, c0, c1, by, bz, bA, bB, bC, bD, c2, c3 float32
	var c4, c5, c6, c7, c8, c9, da, db float32
	_ = bS
	R = 0
	S = m.G0
	b = S + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	aj = Fn21296(m, l0, 1, R, S+-4)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj != 0 {
		ab = aj
		ac = ak
		goto c
	}
	t = l1 + 12
	g = S + -44
	o = ak
	T = R
B:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bF-l2 <= T {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+24))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	U = bG | bH<<8
	if U == al {
		goto D
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	am = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	V = am
	h = am
	l = 0
	f = float64(0)
E:
	c = u + V*bI
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	b1 = int64(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	v = g
	w = c + 12
	ao = 0
F:
	ap = 4
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	aq = 16
	ar = -16711936
	i = 8
	*(*int32)(unsafe.Add(a, uint32(v-ap))) = int32(uint32((W^base.I32_rotr(W, aq))&ar)>>(uint(i)%32)) ^ base.I32_rotr(W, i)
	X = *(*int32)(unsafe.Add(a, uint32(w+ap)))
	*(*int32)(unsafe.Add(a, uint32(v))) = int32(uint32((X^base.I32_rotr(X, aq))&ar)>>(uint(i)%32)) ^ base.I32_rotr(X, i)
	as = ao + 2
	if uint32(as) < uint32(p) {
		v = v + i
		w = w + i
		ao = as
		goto F
	}
	at = 0
	if base.B2i32(an == 1) == at {
		goto G
	}
	if p == 0 {
		goto H
	}
	x = t
	y = g
	au = 0
I:
	av = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(x-av)))
	bK = *(*int32)(unsafe.Add(a, uint32(y-av)))
	if bJ < bK {
		j = h
		e = l
		n = f
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if bM < bL {
		j = h
		e = l
		n = f
		goto a
	}
	aw = 8
	ax = au + 2
	if uint32(ax) < uint32(p) {
		x = x + aw
		y = y + aw
		au = ax
		goto I
	}
d:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if an != 0 {
		aD = aC
		goto e
	}
	I = float64(1)
	switch aC - 2 {
	case 0:
		ba = I
		goto f
	case 1:
		a9 = I
		goto g
	case 2:
		a8 = I
		goto h
	case 3:
		goto J
	default:
		bb = I
	}
K:
	cQ = *(*float32)(unsafe.Add(a, uint32(b)+20))
	cR = *(*float32)(unsafe.Add(a, uint32(b)+16))
	af = base.F64_mul(bb, base.F64_promote_f32(base.F32_sub(cQ, cR)))
L:
	aE = base.B2i32(h == at) | base.F64_lt(af, f)
	if aE != 0 {
		goto M
	}
	a6 = l
N:
	if aE != 0 {
		goto O
	}
	bg = f
P:
	j = 1
	e = a6
	n = bg
a:
	aF = V + 1
	if aF != U {
		V = aF
		h = j
		l = e
		f = n
		goto E
	}
	if j != 0 {
		ae = e
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	B = bQ - 2
	C = 0
	ad = e
	K = n
	s = float64(0)
Q:
	d = u + C*bO
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	a7 = cc<<48 | cd<<56 | ce<<40 | cf<<32 | cg<<24 | ch<<16 | ci<<8 + cj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	D = g
	E = d + 12
	aG = 0
R:
	aH = 4
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	aI = 16
	aJ = -16711936
	k = 8
	*(*int32)(unsafe.Add(a, uint32(D-aH))) = int32(uint32((Z^base.I32_rotr(Z, aI))&aJ)>>(uint(k)%32)) ^ base.I32_rotr(Z, k)
	aa = *(*int32)(unsafe.Add(a, uint32(E+aH)))
	*(*int32)(unsafe.Add(a, uint32(D))) = int32(uint32((aa^base.I32_rotr(aa, aI))&aJ)>>(uint(k)%32)) ^ base.I32_rotr(aa, k)
	aK = aG + 2
	if uint32(aK) < uint32(Y) {
		D = D + k
		E = E + k
		aG = aK
		goto R
	}
	if bP == 0 {
		goto S
	}
	O = float64(1)
	switch B {
	case 0:
		bn = O
		goto j
	case 1:
		bm = O
		goto k
	case 2:
		bl = O
		goto l
	case 3:
		goto T
	default:
		bo = O
	}
U:
	aR = b + 20
	cs = int64(*(*int32)(unsafe.Add(a, uint32(aR))))
	ct = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	G = t
	r = g
	aS = 0
V:
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if aU < aT {
		goto W
	}
	aV = aU
X:
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	aW = 4
	aX = r - aW
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(G-aW)))
	if aY < aZ {
		goto Y
	}
	a0 = aZ
Z:
	*(*int32)(unsafe.Add(a, uint32(aX))) = a0
	a1 = 8
	a2 = aS + 2
	if uint32(a2) < uint32(Y) {
		G = G + a1
		r = r + a1
		aS = a2
		goto V
	}
	P = float64(1)
	switch B {
	case 0:
		bv = P
		goto m
	case 1:
		bu = P
		goto n
	case 2:
		bt = P
		goto o
	case 3:
		goto aa
	default:
		bw = P
	}
ab:
	cC = int64(*(*int32)(unsafe.Add(a, uint32(aR))))
	cD = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	Q = base.F64_mul(bo, base.F64_convert_i64_s(cs-ct))
	bx = base.F64_mul(bw, base.F64_convert_i64_s(cC-cD))
ac:
	ag = base.F64_sub(bx, Q)
	if C == 0 {
		goto p
	}
	if base.F64_lt(ag, s) != 0 {
		goto p
	}
	if base.F64_ne(ag, s) != 0 {
		H = ad
		ah = K
		ai = s
		goto q
	}
	if base.F64_gt(K, Q) == 0 {
		H = ad
		ah = K
		ai = s
		goto q
	}
p:
	H = a7
	ah = Q
	ai = ag
q:
	a3 = C + 1
	if a3 != U {
		C = a3
		ad = H
		K = ah
		s = ai
		goto Q
	}
	ae = H
i:
	a4 = Fn21296(m, l0, ae, o, b+56)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	bS = Fn21298(m, l0, o)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a4 == 0 {
		o = a5
		T = T + 1
		goto B
	}
	ab = a4
	ac = a5
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ac
	m.G0 = b - -64
	return ab
b:
	return 0
C:
	ab = 0
	ac = o
	goto c
D:
	ae = 0
	goto i
e:
	J = float64(1)
	switch aD&255 - 2 {
	case 0:
		be = J
		goto r
	case 1:
		bd = J
		goto s
	case 2:
		bc = J
		goto t
	case 3:
		goto ad
	default:
		bf = J
	}
ae:
	ca = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	cb = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	af = base.F64_mul(bf, base.F64_convert_i64_s(ca-cb))
	goto L
H:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	aD = bN
	goto e
af:
	z = t
	A = g
	ay = 0
ag:
	az = 4
	cE = *(*float32)(unsafe.Add(a, uint32(z-az)))
	cF = *(*float32)(unsafe.Add(a, uint32(A-az)))
	if base.F32_lt(cE, cF) != 0 {
		j = h
		e = l
		n = f
		goto a
	}
	cG = *(*float32)(unsafe.Add(a, uint32(z)))
	cH = *(*float32)(unsafe.Add(a, uint32(A)))
	if base.F32_gt(cG, cH) != 0 {
		j = h
		e = l
		n = f
		goto a
	}
	aA = 8
	aB = ay + 2
	if uint32(aB) < uint32(p) {
		z = z + aA
		A = A + aA
		ay = aB
		goto ag
	}
	goto d
G:
	if p == 0 {
		goto d
	}
	goto af
f:
	cO = *(*float32)(unsafe.Add(a, uint32(b)+28))
	cP = *(*float32)(unsafe.Add(a, uint32(b)+24))
	bb = base.F64_mul(ba, base.F64_promote_f32(base.F32_sub(cO, cP)))
	goto K
g:
	cM = *(*float32)(unsafe.Add(a, uint32(b)+36))
	cN = *(*float32)(unsafe.Add(a, uint32(b)+32))
	ba = base.F64_mul(a9, base.F64_promote_f32(base.F32_sub(cM, cN)))
	goto f
h:
	cK = *(*float32)(unsafe.Add(a, uint32(b)+44))
	cL = *(*float32)(unsafe.Add(a, uint32(b)+40))
	a9 = base.F64_mul(a8, base.F64_promote_f32(base.F32_sub(cK, cL)))
	goto g
J:
	cI = *(*float32)(unsafe.Add(a, uint32(b)+52))
	cJ = *(*float32)(unsafe.Add(a, uint32(b)+48))
	a8 = base.F64_promote_f32(base.F32_sub(cI, cJ))
	goto h
r:
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	b9 = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	bf = base.F64_mul(be, base.F64_convert_i64_s(b8-b9))
	goto ae
s:
	b6 = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	b7 = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	be = base.F64_mul(bd, base.F64_convert_i64_s(b6-b7))
	goto r
t:
	b4 = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	b5 = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	bd = base.F64_mul(bc, base.F64_convert_i64_s(b4-b5))
	goto s
ad:
	b2 = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	b3 = int64(*(*int32)(unsafe.Add(a, uint32(b)+48)))
	bc = base.F64_convert_i64_s(b2 - b3)
	goto t
M:
	a6 = bU<<48 | bV<<56 | bW<<40 | bX<<32 | bY<<24 | bZ<<16 | b0<<8 + b1
	goto N
O:
	bg = af
	goto P
m:
	cA = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	cB = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	bw = base.F64_mul(bv, base.F64_convert_i64_s(cA-cB))
	goto ab
n:
	cy = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	cz = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	bv = base.F64_mul(bu, base.F64_convert_i64_s(cy-cz))
	goto m
o:
	cw = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	cx = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	bu = base.F64_mul(bt, base.F64_convert_i64_s(cw-cx))
	goto n
aa:
	cu = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	cv = int64(*(*int32)(unsafe.Add(a, uint32(b)+48)))
	bt = base.F64_convert_i64_s(cu - cv)
	goto o
u:
	da = *(*float32)(unsafe.Add(a, uint32(aL)))
	db = *(*float32)(unsafe.Add(a, uint32(b)+16))
	Q = base.F64_mul(bk, base.F64_promote_f32(base.F32_sub(c0, c1)))
	bx = base.F64_mul(bs, base.F64_promote_f32(base.F32_sub(da, db)))
	goto ac
v:
	c8 = *(*float32)(unsafe.Add(a, uint32(b)+28))
	c9 = *(*float32)(unsafe.Add(a, uint32(b)+24))
	bs = base.F64_mul(br, base.F64_promote_f32(base.F32_sub(c8, c9)))
	goto u
w:
	c6 = *(*float32)(unsafe.Add(a, uint32(b)+36))
	c7 = *(*float32)(unsafe.Add(a, uint32(b)+32))
	br = base.F64_mul(bq, base.F64_promote_f32(base.F32_sub(c6, c7)))
	goto v
x:
	c4 = *(*float32)(unsafe.Add(a, uint32(b)+44))
	c5 = *(*float32)(unsafe.Add(a, uint32(b)+40))
	bq = base.F64_mul(bp, base.F64_promote_f32(base.F32_sub(c4, c5)))
	goto w
ah:
	c2 = *(*float32)(unsafe.Add(a, uint32(b)+52))
	c3 = *(*float32)(unsafe.Add(a, uint32(b)+48))
	bp = base.F64_promote_f32(base.F32_sub(c2, c3))
	goto x
S:
	L = float64(1)
	switch B {
	case 0:
		bj = L
		goto y
	case 1:
		bi = L
		goto z
	case 2:
		bh = L
		goto A
	case 3:
		goto ai
	default:
		bk = L
	}
aj:
	aL = b + 20
	c0 = *(*float32)(unsafe.Add(a, uint32(aL)))
	c1 = *(*float32)(unsafe.Add(a, uint32(b)+16))
	F = t
	q = g
	aM = 0
ak:
	by = *(*float32)(unsafe.Add(a, uint32(q)))
	bz = *(*float32)(unsafe.Add(a, uint32(F)))
	if base.F32_gt(by, bz) != 0 {
		goto al
	}
	bA = bz
am:
	*(*float32)(unsafe.Add(a, uint32(q))) = bA
	aN = 4
	aO = q - aN
	bB = *(*float32)(unsafe.Add(a, uint32(aO)))
	bC = *(*float32)(unsafe.Add(a, uint32(F-aN)))
	if base.F32_lt(bB, bC) != 0 {
		goto an
	}
	bD = bC
ao:
	*(*float32)(unsafe.Add(a, uint32(aO))) = bD
	aP = 8
	aQ = aM + 2
	if uint32(aQ) < uint32(Y) {
		F = F + aP
		q = q + aP
		aM = aQ
		goto ak
	}
	N = float64(1)
	switch B {
	case 0:
		br = N
		goto v
	case 1:
		bq = N
		goto w
	case 2:
		bp = N
		goto x
	case 3:
		goto ah
	default:
		bs = N
		goto u
	}
y:
	cY = *(*float32)(unsafe.Add(a, uint32(b)+28))
	cZ = *(*float32)(unsafe.Add(a, uint32(b)+24))
	bk = base.F64_mul(bj, base.F64_promote_f32(base.F32_sub(cY, cZ)))
	goto aj
z:
	cW = *(*float32)(unsafe.Add(a, uint32(b)+36))
	cX = *(*float32)(unsafe.Add(a, uint32(b)+32))
	bj = base.F64_mul(bi, base.F64_promote_f32(base.F32_sub(cW, cX)))
	goto y
A:
	cU = *(*float32)(unsafe.Add(a, uint32(b)+44))
	cV = *(*float32)(unsafe.Add(a, uint32(b)+40))
	bi = base.F64_mul(bh, base.F64_promote_f32(base.F32_sub(cU, cV)))
	goto z
ai:
	cS = *(*float32)(unsafe.Add(a, uint32(b)+52))
	cT = *(*float32)(unsafe.Add(a, uint32(b)+48))
	bh = base.F64_promote_f32(base.F32_sub(cS, cT))
	goto A
al:
	bA = by
	goto am
an:
	bD = bB
	goto ao
j:
	cq = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	cr = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	bo = base.F64_mul(bn, base.F64_convert_i64_s(cq-cr))
	goto U
k:
	co = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	cp = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	bn = base.F64_mul(bm, base.F64_convert_i64_s(co-cp))
	goto j
l:
	cm = int64(*(*int32)(unsafe.Add(a, uint32(b)+44)))
	cn = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	bm = base.F64_mul(bl, base.F64_convert_i64_s(cm-cn))
	goto k
T:
	ck = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	cl = int64(*(*int32)(unsafe.Add(a, uint32(b)+48)))
	bl = base.F64_convert_i64_s(ck - cl)
	goto l
W:
	aV = aT
	goto X
Y:
	a0 = aY
	goto Z
}
func Fn21750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bn, f3, z, x, d7, X, F, w, d, v, l, s, n, t, u, bo int32
	var p, d8, d9, R, G, Y, b, S, C, c, Z, ea, f4, aa, ab, eb int32
	var ac, ad, f5, T, D, f6, f7, bp, bq, ec, f8, ae, ed, H, f9, br int32
	var ee, ef, eg, bs, eh, ei, ej, ek, el, af, em, en, bt, eo, U, ep int32
	var A, eq, er, es, et, eu, ev, ew, ex, ey, ga, ez, eA, gb, eB, eC int32
	var eD, B, I, gc, ag, bu, bv, bw, eE, gd, ge, gf, eF, bx, by, ah int32
	var eG, ai, aj, ak, gg, gh, gi, eH, al, J, gj, am, bz, bA, bB, eI int32
	var gk, gl, gm, eJ, bC, bD, an, eK, ao, ap, aq, gn, gp, gq, eL, ar int32
	var K, gr, as, bE, bF, bG, eM, gs, gt, gu, eN, bH, bI, at, eO, au int32
	var av, aw, gv, gw, gx, eP, ax, L, gy, ay, bJ, bK, bL, eQ, gz, gA int32
	var gB, eR, bM, bN, az, eS, aA, aB, aC, gC, gD, gE, eT, aD, N, gF int32
	var aE, bO, bP, bQ, eU, gG, gH, gI, eV, bR, bS, aF, eW, aG, aH, aI int32
	var gJ, gK, gL, eX, aJ, O, gM, aK, bT, bU, bV, eY, gN, gO, gP, eZ int32
	var bW, bX, aL, e0, aM, aN, aO, gQ, gR, gS, e1, aP, P, gT, aQ, bY int32
	var bZ, b0, e2, gU, gV, gW, e3, b1, b2, aR, e4, aS, aT, aU, gX, gY int32
	var gZ, e5, aV, b3, e6, b4, b5, b6, b7, e7, g0, g1, g2, e8, b8, b9 int32
	var aW, e9, ca, cb, cc, g3, g4, g5, aX, cd, fa, ce, cf, cg, ch, fb int32
	var g6, g7, g8, fc, ci, cj, aY, fd, ck, cl, cm, g9, ha, hb, aZ, cn int32
	var fe, co, cp, cq, cr, ff, hc, hd, he, fg, cs, ct, a0, fh, cu, cv int32
	var cw, hf, hg, hh, a1, cx, fi, cy, cz, cA, cB, fj, hi, hj, hk, fk int32
	var cC, cD, a2, fl, cE, cF, cG, hl, hm, hn, a3, cH, fm, cI, cJ, cK int32
	var cL, fn, ho, hp, hq, fo, cM, cN, a4, fp, cO, cP, cQ, hr, hs, ht int32
	var a5, cR, fq, cS, cT, cU, cV, fr, hu, hv, hw, fs, cW, cX, a6, ft int32
	var cY, cZ, c0, hx, hy, hz, a7, c1, fu, c2, c3, c4, c5, fv, hA, hB int32
	var hC, fw, c6, c7, a8, fx, c8, c9, da, hD, hE, hF, a9, db, fy, dc int32
	var dd, de, df, fz, hG, hH, hI, fA, dg, dh, ba, fB, di, dj, dk, hJ int32
	var hK, hL, bb, dl, fC, dm, dn, do, dp, fD, hM, hN, hO, fE, dq, dr int32
	var bc, fF, ds, dt, du, hP, hQ, hR, bd, dv, fG, dw, dx, dy, dz, fH int32
	var hS, hT, hU, fI, dA, dB, be, fJ, dC, dD, dE, hV, hW, hX, bf, dF int32
	var fK, dG, dH, dI, dJ, fL, hY, hZ, h0, fM, dK, dL, bg, fN, dM, dN int32
	var dO, h1, h2, h3, bh, dP, fO, dQ, dR, dS, dT, fP, h4, h5, h6, fQ int32
	var dU, dV, bi, fR, dW, dX, dY, h7, h8, h9, bj, bk, dZ, ia, ib, fS int32
	var fT, ic, id, o, e, f, q, g, h, i, j, k, r, fU, Q, V int32
	var W, E, bl, d0, d1, bm, ie, d2, d3, fV, fW, fX, d4, d5, ig, ih int32
	var y int32
	var fY, d6, fZ, ii, f0, f1, ij, f2 int64
	_, _ = f5, ie
	bn = 0
	f3 = m.G0
	z = f3 - 16
	m.G0 = z
	x = -1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d7 == bn {
		Q = x
		V = x
		W = x
		E = x
		bl = x
		d0 = x
		d1 = x
		goto K
	}
	X = l0
	F = d7
	w = x
	d = x
	v = -1
	l = x
	s = x
	n = x
	t = x
	u = x
	bo = bn
	p = bn
an:
	d8 = F & 223
	if 245 < uint32((F-58)&255) {
		goto ao
	}
	if 229 < uint32((F&-33-91)&255) {
		goto ap
	}
	d9 = X
aq:
	R = d9 + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	Y = G & -33
	if 229 < uint32((Y-91)&255) {
		b = R
		S = Y
		C = G
		goto d
	}
	if G&255 == 0 {
		b = R
		S = Y
		C = G
		goto d
	}
	if uint32((G-58)&255) < 246 {
		d9 = R
		goto aq
	}
	b = R
	S = Y
	C = G
d:
	if uint32((S-65)&255) <= 25 {
		goto ar
	}
	if 9 < uint32((C-48)&255) {
		goto as
	}
	if s != -1 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ab = 255
	eb = C & ab
	ac = 10
	ad = 48
	f5 = base.B2i32(uint32((aa-ad)&ab) < uint32(ac))
	if uint32((aa-ad)&ab) < uint32(ac) {
		goto at
	}
	T = eb - ad
au:
	if 23 < T {
		goto c
	}
	if uint32((aa-ad)&ab) < uint32(ac) {
		goto av
	}
	D = b + 1
aw:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if f6 != 58 {
		goto c
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	bp = f7 - 48
	if 9 < uint32(bp&255) {
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if 9 < uint32((bq-48)&255) {
		goto ax
	}
	ec = bp*10 + bq - 48
	if 59 < uint32(ec) {
		goto c
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	ae = ec
	ed = f8
	H = D + 3
ay:
	if ed != 58 {
		goto L
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	br = f9 - 48
	if 9 < uint32(br&255) {
		goto L
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(H)+2)))
	if 9 < uint32((ee-48)&255) {
		goto az
	}
	ef = br*10 + ee - 48
	if 61 <= uint32(ef) {
		goto c
	}
	o = H + 3
	e = w
	f = d
	q = v
	g = l
	h = ef
	i = n
	j = T
	k = ae
	r = p
a:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if fU == 0 {
		Q = e
		V = f
		W = g
		E = h
		bl = i
		d0 = j
		d1 = k
		goto K
	}
	if uint32(bo) < 5 {
		X = o
		F = fU
		w = e
		d = f
		v = q
		l = g
		s = h
		n = i
		t = j
		u = k
		bo = bo + 1
		p = r
		goto an
	}
	Q = e
	V = f
	W = g
	E = h
	bl = i
	d0 = j
	d1 = k
K:
	if V == -1 {
		goto aA
	}
	if Q == -1 {
		goto aB
	}
	if W < 1583 {
		goto aC
	}
	bm = -1
	if 11 < Q {
		y = bm
		goto b
	}
	if 31 < V {
		y = bm
		goto b
	}
	ie = base.B2i32(E == -1)
	if E == -1 {
		goto aD
	}
	d2 = d1
aE:
	if 59 < d2 {
		y = bm
		goto b
	}
	if E == -1 {
		goto aF
	}
	d3 = E
aG:
	if 60 < d3 {
		y = bm
		goto b
	}
	fV = 0
	if bl != -1 {
		goto aH
	}
	fW = fV
aI:
	if E == -1 {
		goto aJ
	}
	fX = d0
aK:
	d4 = 2
	ij = int64(*(*int32)(unsafe.Add(a, uint32(Q<<(uint(d4)%32))+uint32(_consts[122]))))
	d5 = W - base.B2i32(Q < d4)
	ig = base.I32_div_u_s(d5, int32(100))
	ih = base.I32_div_u_s(d5, int32(400))
	f2 = 60
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_s(fW) + base.I64_extend_i32_s(d3) + (base.I64_extend_i32_s(d2)+(base.I64_extend_i32_s(fX)+(ij+(base.I64_extend_i32_s(int32(uint32(d5)>>(uint(d4)%32))-ig+ih-477)+(base.I64_extend_i32_s(V)+base.I64_extend_i32_s(W-1970)*365)))*24)*f2)*f2 - 86400
	y = fV
b:
	m.G0 = z + 16
	return base.B2i32(y == -1)
ao:
	b = X
	S = d8
	C = F
	goto d
ap:
	b = X
	S = d8
	C = F
	goto d
e:
	if c == 12 {
		goto aL
	}
	if v != -1 {
		goto i
	}
	if 3 < uint32(c) {
		goto aM
	}
	if c != 3 {
		goto f
	}
	B = 23805360
aN:
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	gc = Fn28022(m, I)
	a = m.M
	if gc != c {
		goto M
	}
	if b == 0 {
		goto N
	}
	if I == 0 {
		goto N
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto aO
	}
	if ag == 0 {
		goto aP
	}
	bu = b + 1
	bv = I
	bw = c
	eE = ag
aQ:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[123]))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+uint32(_consts[123]))))
	if gd != gf {
		goto aR
	}
	eF = 1
	bx = bv + eF
	by = bw - eF
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if ah == 0 {
		ai = bx
		aj = ah
		ak = by
		goto j
	}
	eG = 1
	if bw != eG {
		bu = bu + eG
		bv = bx
		bw = by
		eE = ah
		goto aQ
	}
	ai = bx
	aj = ah
	ak = by
j:
	if ak == 0 {
		goto aS
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[123]))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+uint32(_consts[123]))))
	al = base.B2i32(gg == gi)
k:
	if al == 0 {
		goto M
	}
	o = b + c
	e = w
	f = d
	q = 0
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
ar:
	c = 0
	Z = C
aT:
	if 26 <= uint32((Z-97)&255) {
		goto aU
	}
	if 11 < uint32(c) {
		goto e
	}
aV:
	ea = 1
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+ea))))
	c = c + ea
	Z = f4
	goto aT
aU:
	if base.I32_extend8_s(Z) < 65 {
		goto e
	}
	if 90 < uint32(Z&255) {
		goto e
	}
	if uint32(c) < 12 {
		goto aV
	}
	goto e
as:
	o = b
	e = w
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
L:
	o = H
	e = w
	f = d
	q = v
	g = l
	h = 0
	i = n
	j = T
	k = ae
	r = p
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = b
	eg = z + 4
	bs = 8
	eh = z + bs
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(eh))) = fY
	ei = *(*int32)(unsafe.Add(a, uint32(eg)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	if uint32((ej-58)&255) < 246 {
		bt = bs
		goto O
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[124]))))
	if ek == 0 {
		bt = bs
		goto O
	}
	el = ek
	af = ei + 1
	d6 = fY
aW:
	fZ = base.I64_extend_i32_u(el) & 15
	ii = base.I64_div_s(99999999-fZ, int64(10))
	if ii < d6 {
		goto aX
	}
	f0 = d6*10 + fZ
	em = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32((em-58)&255) < 246 {
		goto aY
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[124]))))
	if en != 0 {
		el = en
		af = af + 1
		d6 = f0
		goto aW
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(eg))) = af
	*(*int64)(unsafe.Add(a, uint32(eh))) = f0
	bt = 0
O:
	eo = bt
aZ:
	if eo != 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ep = U - b
	f1 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	A = base.I32_wrap_i64(f1)
	if uint32(b) <= uint32(l0) {
		goto g
	}
	if n != -1 {
		goto g
	}
	if ep != 4 {
		goto g
	}
	if 1400 < uint32(A) {
		goto g
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b-1))))
	switch eq - 43 {
	case 0, 2:
		goto a0
	default:
	}
h:
	if p != 0 {
		goto P
	}
	if d != -1 {
		goto l
	}
	eB = 1
	if 31 <= uint32(A-eB) {
		goto P
	}
	o = U
	e = w
	f = A
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = eB
	goto a
at:
	T = aa + eb*ac - 528
	goto au
av:
	D = b + 2
	goto aw
ax:
	ae = bp
	ed = bq
	H = D + 2
	goto ay
az:
	o = H + 2
	e = w
	f = d
	q = v
	g = l
	h = br
	i = n
	j = T
	k = ae
	r = p
	goto a
l:
	y = -1
	goto b
aX:
	eo = 7
	goto aZ
g:
	if ep != 8 {
		goto h
	}
	if l != -1 {
		goto h
	}
	if w != -1 {
		goto h
	}
	if d != -1 {
		goto h
	}
	ey = 100
	ga = base.I32_rem_u_s(A, ey)
	ez = 10000
	eA = base.I32_div_u_s(A, ez)
	gb = base.I32_div_u_s((A-eA*ez)&65535, ey)
	o = U
	e = gb - 1
	f = ga
	q = v
	g = eA
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
a0:
	er = base.I32_wrap_i64(f1)
	es = 65535
	et = 100
	eu = base.I32_div_u_s(er&es, et)
	ev = 60
	ew = (eu*ev + (er - eu*et)) & es * ev
	if eq == 43 {
		goto a1
	}
	ex = ew
a2:
	o = U
	e = w
	f = d
	q = v
	g = l
	h = s
	i = ex
	j = t
	k = u
	r = p
	goto a
a1:
	ex = 0 - ew
	goto a2
P:
	if l != -1 {
		goto l
	}
	if 70 < A {
		goto a3
	}
	eC = 2000
a4:
	if A < 100 {
		goto a5
	}
	eD = 0
a6:
	o = U
	e = w
	f = d
	q = v
	g = eD + A
	h = s
	i = n
	j = t
	k = u
	r = base.B2i32(d != -1)
	goto a
a3:
	eC = 1900
	goto a4
a5:
	eD = eC
	goto a6
aL:
	y = -1
	goto b
f:
	bk = -1
	if n != bk {
		y = bk
		goto b
	}
	if 4 < uint32(c) {
		y = bk
		goto b
	}
	dZ = z + 8
	if uint32(c) < 5 {
		goto a7
	}
	ib = 0
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(ib)
a8:
	fS = 8
	fT = Fn27996(m, z+fS, 23805472, 69, fS, 14721)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a9
	}
	if fT == 0 {
		y = bk
		goto b
	}
	id = int32(*(*int16)(unsafe.Add(a, uint32(fT)+6)))
	o = b + c
	e = w
	f = d
	q = v
	g = l
	h = s
	i = id * 60
	j = t
	k = u
	r = p
	goto a
i:
	if w != -1 {
		goto f
	}
	if c != 3 {
		goto f
	}
	b3 = 8689941
	e6 = 3
	if b == 0 {
		goto ba
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b4 == 0 {
		goto bb
	}
	b5 = b + 1
	b6 = b3
	b7 = e6
	e7 = b4
bc:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+uint32(_consts[123]))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(g1)+uint32(_consts[123]))))
	if g0 != g2 {
		goto bd
	}
	e8 = 1
	b8 = b6 + e8
	b9 = b7 - e8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if aW == 0 {
		ca = b8
		cb = aW
		cc = b9
		goto Q
	}
	e9 = 1
	if b7 != e9 {
		b5 = b5 + e9
		b6 = b8
		b7 = b9
		e7 = aW
		goto bc
	}
	ca = b8
	cb = aW
	cc = b9
Q:
	if cc == 0 {
		goto be
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+uint32(_consts[123]))))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+uint32(_consts[123]))))
	aX = base.B2i32(g3 == g5)
m:
	if aX != 0 {
		goto bf
	}
	cd = 8994054
	fa = 3
	if b == 0 {
		goto bg
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ce == 0 {
		goto bh
	}
	cf = b + 1
	cg = cd
	ch = fa
	fb = ce
bi:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(fb)+uint32(_consts[123]))))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7)+uint32(_consts[123]))))
	if g6 != g8 {
		goto bj
	}
	fc = 1
	ci = cg + fc
	cj = ch - fc
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if aY == 0 {
		ck = ci
		cl = aY
		cm = cj
		goto R
	}
	fd = 1
	if ch != fd {
		cf = cf + fd
		cg = ci
		ch = cj
		fb = aY
		goto bi
	}
	ck = ci
	cl = aY
	cm = cj
R:
	if cm == 0 {
		goto bk
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[123]))))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(ha)+uint32(_consts[123]))))
	aZ = base.B2i32(g9 == hb)
n:
	if aZ != 0 {
		goto bl
	}
	cn = 8622869
	fe = 3
	if b == 0 {
		goto bm
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if co == 0 {
		goto bn
	}
	cp = b + 1
	cq = cn
	cr = fe
	ff = co
bo:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[123]))))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(hd)+uint32(_consts[123]))))
	if hc != he {
		goto bp
	}
	fg = 1
	cs = cq + fg
	ct = cr - fg
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if a0 == 0 {
		cu = cs
		cv = a0
		cw = ct
		goto S
	}
	fh = 1
	if cr != fh {
		cp = cp + fh
		cq = cs
		cr = ct
		ff = a0
		goto bo
	}
	cu = cs
	cv = a0
	cw = ct
S:
	if cw == 0 {
		goto bq
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+uint32(_consts[123]))))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(hg)+uint32(_consts[123]))))
	a1 = base.B2i32(hf == hh)
o:
	if a1 != 0 {
		goto br
	}
	cx = 8583005
	fi = 3
	if b == 0 {
		goto bs
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cy == 0 {
		goto bt
	}
	cz = b + 1
	cA = cx
	cB = fi
	fj = cy
bu:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(fj)+uint32(_consts[123]))))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+uint32(_consts[123]))))
	if hi != hk {
		goto bv
	}
	fk = 1
	cC = cA + fk
	cD = cB - fk
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if a2 == 0 {
		cE = cC
		cF = a2
		cG = cD
		goto T
	}
	fl = 1
	if cB != fl {
		cz = cz + fl
		cA = cC
		cB = cD
		fj = a2
		goto bu
	}
	cE = cC
	cF = a2
	cG = cD
T:
	if cG == 0 {
		goto bw
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[123]))))
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(hm)+uint32(_consts[123]))))
	a3 = base.B2i32(hl == hn)
p:
	if a3 != 0 {
		goto bx
	}
	cH = 8415333
	fm = 3
	if b == 0 {
		goto by
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cI == 0 {
		goto bz
	}
	cJ = b + 1
	cK = cH
	cL = fm
	fn = cI
bA:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(fn)+uint32(_consts[123]))))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+uint32(_consts[123]))))
	if ho != hq {
		goto bB
	}
	fo = 1
	cM = cK + fo
	cN = cL - fo
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if a4 == 0 {
		cO = cM
		cP = a4
		cQ = cN
		goto U
	}
	fp = 1
	if cL != fp {
		cJ = cJ + fp
		cK = cM
		cL = cN
		fn = a4
		goto bA
	}
	cO = cM
	cP = a4
	cQ = cN
U:
	if cQ == 0 {
		goto bC
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[123]))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(cO))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs)+uint32(_consts[123]))))
	a5 = base.B2i32(hr == ht)
q:
	if a5 != 0 {
		goto bD
	}
	cR = 8642084
	fq = 3
	if b == 0 {
		goto bE
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cS == 0 {
		goto bF
	}
	cT = b + 1
	cU = cR
	cV = fq
	fr = cS
bG:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(fr)+uint32(_consts[123]))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[123]))))
	if hu != hw {
		goto bH
	}
	fs = 1
	cW = cU + fs
	cX = cV - fs
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if a6 == 0 {
		cY = cW
		cZ = a6
		c0 = cX
		goto V
	}
	ft = 1
	if cV != ft {
		cT = cT + ft
		cU = cW
		cV = cX
		fr = a6
		goto bG
	}
	cY = cW
	cZ = a6
	c0 = cX
V:
	if c0 == 0 {
		goto bI
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[123]))))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(hy)+uint32(_consts[123]))))
	a7 = base.B2i32(hx == hz)
r:
	if a7 != 0 {
		goto bJ
	}
	c1 = 8703017
	fu = 3
	if b == 0 {
		goto bK
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c2 == 0 {
		goto bL
	}
	c3 = b + 1
	c4 = c1
	c5 = fu
	fv = c2
bM:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+uint32(_consts[123]))))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(hB)+uint32(_consts[123]))))
	if hA != hC {
		goto bN
	}
	fw = 1
	c6 = c4 + fw
	c7 = c5 - fw
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if a8 == 0 {
		c8 = c6
		c9 = a8
		da = c7
		goto W
	}
	fx = 1
	if c5 != fx {
		c3 = c3 + fx
		c4 = c6
		c5 = c7
		fv = a8
		goto bM
	}
	c8 = c6
	c9 = a8
	da = c7
W:
	if da == 0 {
		goto bO
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[123]))))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(hE)+uint32(_consts[123]))))
	a9 = base.B2i32(hD == hF)
s:
	if a9 != 0 {
		goto bP
	}
	db = 8745893
	fy = 3
	if b == 0 {
		goto bQ
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dc == 0 {
		goto bR
	}
	dd = b + 1
	de = db
	df = fy
	fz = dc
bS:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+uint32(_consts[123]))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+uint32(_consts[123]))))
	if hG != hI {
		goto bT
	}
	fA = 1
	dg = de + fA
	dh = df - fA
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if ba == 0 {
		di = dg
		dj = ba
		dk = dh
		goto X
	}
	fB = 1
	if df != fB {
		dd = dd + fB
		de = dg
		df = dh
		fz = ba
		goto bS
	}
	di = dg
	dj = ba
	dk = dh
X:
	if dk == 0 {
		goto bU
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[123]))))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(hK)+uint32(_consts[123]))))
	bb = base.B2i32(hJ == hL)
t:
	if bb != 0 {
		goto bV
	}
	dl = 8630387
	fC = 3
	if b == 0 {
		goto bW
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dm == 0 {
		goto bX
	}
	dn = b + 1
	do = dl
	dp = fC
	fD = dm
bY:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+uint32(_consts[123]))))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(hN)+uint32(_consts[123]))))
	if hM != hO {
		goto bZ
	}
	fE = 1
	dq = do + fE
	dr = dp - fE
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if bc == 0 {
		ds = dq
		dt = bc
		du = dr
		goto Y
	}
	fF = 1
	if dp != fF {
		dn = dn + fF
		do = dq
		dp = dr
		fD = bc
		goto bY
	}
	ds = dq
	dt = bc
	du = dr
Y:
	if du == 0 {
		goto b0
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+uint32(_consts[123]))))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(hQ)+uint32(_consts[123]))))
	bd = base.B2i32(hP == hR)
u:
	if bd != 0 {
		goto b1
	}
	dv = 8493751
	fG = 3
	if b == 0 {
		goto b2
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dw == 0 {
		goto b3
	}
	dx = b + 1
	dy = dv
	dz = fG
	fH = dw
b4:
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+uint32(_consts[123]))))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(hT)+uint32(_consts[123]))))
	if hS != hU {
		goto b5
	}
	fI = 1
	dA = dy + fI
	dB = dz - fI
	be = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if be == 0 {
		dC = dA
		dD = be
		dE = dB
		goto Z
	}
	fJ = 1
	if dz != fJ {
		dx = dx + fJ
		dy = dA
		dz = dB
		fH = be
		goto b4
	}
	dC = dA
	dD = be
	dE = dB
Z:
	if dE == 0 {
		goto b6
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+uint32(_consts[123]))))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+uint32(_consts[123]))))
	bf = base.B2i32(hV == hX)
v:
	if bf != 0 {
		goto b7
	}
	dF = 8426354
	fK = 3
	if b == 0 {
		goto b8
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dG == 0 {
		goto b9
	}
	dH = b + 1
	dI = dF
	dJ = fK
	fL = dG
ca:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(fL)+uint32(_consts[123]))))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+uint32(_consts[123]))))
	if hY != h0 {
		goto cb
	}
	fM = 1
	dK = dI + fM
	dL = dJ - fM
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if bg == 0 {
		dM = dK
		dN = bg
		dO = dL
		goto aa
	}
	fN = 1
	if dJ != fN {
		dH = dH + fN
		dI = dK
		dJ = dL
		fL = bg
		goto ca
	}
	dM = dK
	dN = bg
	dO = dL
aa:
	if dO == 0 {
		goto cc
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+uint32(_consts[123]))))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[123]))))
	bh = base.B2i32(h1 == h3)
w:
	if bh != 0 {
		goto cd
	}
	dP = 8972224
	fO = 3
	if b == 0 {
		goto ce
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if dQ == 0 {
		goto cf
	}
	dR = b + 1
	dS = dP
	dT = fO
	fP = dQ
cg:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(fP)+uint32(_consts[123]))))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5)+uint32(_consts[123]))))
	if h4 != h6 {
		goto ch
	}
	fQ = 1
	dU = dS + fQ
	dV = dT - fQ
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if bi == 0 {
		dW = dU
		dX = bi
		dY = dV
		goto ab
	}
	fR = 1
	if dT != fR {
		dR = dR + fR
		dS = dU
		dT = dV
		fP = bi
		goto cg
	}
	dW = dU
	dX = bi
	dY = dV
ab:
	if dY == 0 {
		goto ci
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+uint32(_consts[123]))))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8)+uint32(_consts[123]))))
	bj = base.B2i32(h7 == h9)
x:
	if bj == 0 {
		goto f
	}
	o = b + c
	e = 11
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
M:
	J = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gj = Fn28022(m, J)
	a = m.M
	if gj != c {
		goto ac
	}
	if b == 0 {
		goto ad
	}
	if J == 0 {
		goto ad
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto cj
	}
	if am == 0 {
		goto ck
	}
	bz = b + 1
	bA = J
	bB = c
	eI = am
cl:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(eI)+uint32(_consts[123]))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl)+uint32(_consts[123]))))
	if gk != gm {
		goto cm
	}
	eJ = 1
	bC = bA + eJ
	bD = bB - eJ
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if an == 0 {
		ao = bC
		ap = an
		aq = bD
		goto y
	}
	eK = 1
	if bB != eK {
		bz = bz + eK
		bA = bC
		bB = bD
		eI = an
		goto cl
	}
	ao = bC
	ap = an
	aq = bD
y:
	if aq == 0 {
		goto cn
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[123]))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+uint32(_consts[123]))))
	ar = base.B2i32(gn == gq)
z:
	if ar == 0 {
		goto ac
	}
	o = b + c
	e = w
	f = d
	q = 1
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
aM:
	B = 23805440
	goto aN
N:
	eH = 0
	al = base.B2i32(b|I == eH) & base.B2i32(c != eH)
	goto k
aO:
	ai = I
	aj = ag
	ak = c
	goto j
aP:
	ai = I
	aj = ag
	ak = c
	goto j
aR:
	al = 0
	goto k
aS:
	al = 1
	goto k
ac:
	K = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gr = Fn28022(m, K)
	a = m.M
	if gr != c {
		goto ae
	}
	if b == 0 {
		goto af
	}
	if K == 0 {
		goto af
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto co
	}
	if as == 0 {
		goto cp
	}
	bE = b + 1
	bF = K
	bG = c
	eM = as
cq:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[123]))))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+uint32(_consts[123]))))
	if gs != gu {
		goto cr
	}
	eN = 1
	bH = bF + eN
	bI = bG - eN
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if at == 0 {
		au = bH
		av = at
		aw = bI
		goto A
	}
	eO = 1
	if bG != eO {
		bE = bE + eO
		bF = bH
		bG = bI
		eM = at
		goto cq
	}
	au = bH
	av = at
	aw = bI
A:
	if aw == 0 {
		goto cs
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[123]))))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw)+uint32(_consts[123]))))
	ax = base.B2i32(gv == gx)
B:
	if ax == 0 {
		goto ae
	}
	o = b + c
	e = w
	f = d
	q = 2
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
ad:
	eL = 0
	ar = base.B2i32(b|J == eL) & base.B2i32(c != eL)
	goto z
cj:
	ao = J
	ap = am
	aq = c
	goto y
ck:
	ao = J
	ap = am
	aq = c
	goto y
cm:
	ar = 0
	goto z
cn:
	ar = 1
	goto z
ae:
	L = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gy = Fn28022(m, L)
	a = m.M
	if gy != c {
		goto ag
	}
	if b == 0 {
		goto ah
	}
	if L == 0 {
		goto ah
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto ct
	}
	if ay == 0 {
		goto cu
	}
	bJ = b + 1
	bK = L
	bL = c
	eQ = ay
cv:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(eQ)+uint32(_consts[123]))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+uint32(_consts[123]))))
	if gz != gB {
		goto cw
	}
	eR = 1
	bM = bK + eR
	bN = bL - eR
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if az == 0 {
		aA = bM
		aB = az
		aC = bN
		goto C
	}
	eS = 1
	if bL != eS {
		bJ = bJ + eS
		bK = bM
		bL = bN
		eQ = az
		goto cv
	}
	aA = bM
	aB = az
	aC = bN
C:
	if aC == 0 {
		goto cx
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[123]))))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(gD)+uint32(_consts[123]))))
	aD = base.B2i32(gC == gE)
D:
	if aD == 0 {
		goto ag
	}
	o = b + c
	e = w
	f = d
	q = 3
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
af:
	eP = 0
	ax = base.B2i32(b|K == eP) & base.B2i32(c != eP)
	goto B
co:
	au = K
	av = as
	aw = c
	goto A
cp:
	au = K
	av = as
	aw = c
	goto A
cr:
	ax = 0
	goto B
cs:
	ax = 1
	goto B
ag:
	N = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gF = Fn28022(m, N)
	a = m.M
	if gF != c {
		goto ai
	}
	if b == 0 {
		goto aj
	}
	if N == 0 {
		goto aj
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto cy
	}
	if aE == 0 {
		goto cz
	}
	bO = b + 1
	bP = N
	bQ = c
	eU = aE
cA:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[123]))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+uint32(_consts[123]))))
	if gG != gI {
		goto cB
	}
	eV = 1
	bR = bP + eV
	bS = bQ - eV
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if aF == 0 {
		aG = bR
		aH = aF
		aI = bS
		goto E
	}
	eW = 1
	if bQ != eW {
		bO = bO + eW
		bP = bR
		bQ = bS
		eU = aF
		goto cA
	}
	aG = bR
	aH = aF
	aI = bS
E:
	if aI == 0 {
		goto cC
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[123]))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+uint32(_consts[123]))))
	aJ = base.B2i32(gJ == gL)
F:
	if aJ == 0 {
		goto ai
	}
	o = b + c
	e = w
	f = d
	q = 4
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
ah:
	eT = 0
	aD = base.B2i32(b|L == eT) & base.B2i32(c != eT)
	goto D
ct:
	aA = L
	aB = ay
	aC = c
	goto C
cu:
	aA = L
	aB = ay
	aC = c
	goto C
cw:
	aD = 0
	goto D
cx:
	aD = 1
	goto D
ai:
	O = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gM = Fn28022(m, O)
	a = m.M
	if gM != c {
		goto ak
	}
	if b == 0 {
		goto al
	}
	if O == 0 {
		goto al
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto cD
	}
	if aK == 0 {
		goto cE
	}
	bT = b + 1
	bU = O
	bV = c
	eY = aK
cF:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[123]))))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+uint32(_consts[123]))))
	if gN != gP {
		goto cG
	}
	eZ = 1
	bW = bU + eZ
	bX = bV - eZ
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if aL == 0 {
		aM = bW
		aN = aL
		aO = bX
		goto G
	}
	e0 = 1
	if bV != e0 {
		bT = bT + e0
		bU = bW
		bV = bX
		eY = aL
		goto cF
	}
	aM = bW
	aN = aL
	aO = bX
G:
	if aO == 0 {
		goto cH
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[123]))))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+uint32(_consts[123]))))
	aP = base.B2i32(gQ == gS)
H:
	if aP == 0 {
		goto ak
	}
	o = b + c
	e = w
	f = d
	q = 5
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
aj:
	eX = 0
	aJ = base.B2i32(b|N == eX) & base.B2i32(c != eX)
	goto F
cy:
	aG = N
	aH = aE
	aI = c
	goto E
cz:
	aG = N
	aH = aE
	aI = c
	goto E
cB:
	aJ = 0
	goto F
cC:
	aJ = 1
	goto F
ak:
	P = *(*int32)(unsafe.Add(a, uint32(B)+24))
	gT = Fn28022(m, P)
	a = m.M
	if gT != c {
		goto i
	}
	if b == 0 {
		goto am
	}
	if P == 0 {
		goto am
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == 0 {
		goto cI
	}
	if aQ == 0 {
		goto cJ
	}
	bY = b + 1
	bZ = P
	b0 = c
	e2 = aQ
cK:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[123]))))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+uint32(_consts[123]))))
	if gU != gW {
		goto cL
	}
	e3 = 1
	b1 = bZ + e3
	b2 = b0 - e3
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if aR == 0 {
		aS = b1
		aT = aR
		aU = b2
		goto I
	}
	e4 = 1
	if b0 != e4 {
		bY = bY + e4
		bZ = b1
		b0 = b2
		e2 = aR
		goto cK
	}
	aS = b1
	aT = aR
	aU = b2
I:
	if aU == 0 {
		goto cM
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[123]))))
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(gY)+uint32(_consts[123]))))
	aV = base.B2i32(gX == gZ)
J:
	if aV == 0 {
		goto i
	}
	o = b + c
	e = w
	f = d
	q = 6
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
al:
	e1 = 0
	aP = base.B2i32(b|O == e1) & base.B2i32(c != e1)
	goto H
cD:
	aM = O
	aN = aK
	aO = c
	goto G
cE:
	aM = O
	aN = aK
	aO = c
	goto G
cG:
	aP = 0
	goto H
cH:
	aP = 1
	goto H
am:
	e5 = 0
	aV = base.B2i32(b|P == e5) & base.B2i32(c != e5)
	goto J
cI:
	aS = P
	aT = aQ
	aU = c
	goto I
cJ:
	aS = P
	aT = aQ
	aU = c
	goto I
cL:
	aV = 0
	goto J
cM:
	aV = 1
	goto J
ba:
	aX = base.B2i32(b|b3 == 0) & 1
	goto m
bb:
	ca = b3
	cb = b4
	cc = e6
	goto Q
bd:
	aX = 0
	goto m
be:
	aX = 1
	goto m
bf:
	o = b + c
	e = 0
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bg:
	aZ = base.B2i32(b|cd == 0) & 1
	goto n
bh:
	ck = cd
	cl = ce
	cm = fa
	goto R
bj:
	aZ = 0
	goto n
bk:
	aZ = 1
	goto n
bl:
	o = b + c
	e = 1
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bm:
	a1 = base.B2i32(b|cn == 0) & 1
	goto o
bn:
	cu = cn
	cv = co
	cw = fe
	goto S
bp:
	a1 = 0
	goto o
bq:
	a1 = 1
	goto o
br:
	o = b + c
	e = 2
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bs:
	a3 = base.B2i32(b|cx == 0) & 1
	goto p
bt:
	cE = cx
	cF = cy
	cG = fi
	goto T
bv:
	a3 = 0
	goto p
bw:
	a3 = 1
	goto p
bx:
	o = b + c
	e = 3
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
by:
	a5 = base.B2i32(b|cH == 0) & 1
	goto q
bz:
	cO = cH
	cP = cI
	cQ = fm
	goto U
bB:
	a5 = 0
	goto q
bC:
	a5 = 1
	goto q
bD:
	o = b + c
	e = 4
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bE:
	a7 = base.B2i32(b|cR == 0) & 1
	goto r
bF:
	cY = cR
	cZ = cS
	c0 = fq
	goto V
bH:
	a7 = 0
	goto r
bI:
	a7 = 1
	goto r
bJ:
	o = b + c
	e = 5
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bK:
	a9 = base.B2i32(b|c1 == 0) & 1
	goto s
bL:
	c8 = c1
	c9 = c2
	da = fu
	goto W
bN:
	a9 = 0
	goto s
bO:
	a9 = 1
	goto s
bP:
	o = b + c
	e = 6
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bQ:
	bb = base.B2i32(b|db == 0) & 1
	goto t
bR:
	di = db
	dj = dc
	dk = fy
	goto X
bT:
	bb = 0
	goto t
bU:
	bb = 1
	goto t
bV:
	o = b + c
	e = 7
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
bW:
	bd = base.B2i32(b|dl == 0) & 1
	goto u
bX:
	ds = dl
	dt = dm
	du = fC
	goto Y
bZ:
	bd = 0
	goto u
b0:
	bd = 1
	goto u
b1:
	o = b + c
	e = 8
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
b2:
	bf = base.B2i32(b|dv == 0) & 1
	goto v
b3:
	dC = dv
	dD = dw
	dE = fG
	goto Z
b5:
	bf = 0
	goto v
b6:
	bf = 1
	goto v
b7:
	o = b + c
	e = 9
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
b8:
	bh = base.B2i32(b|dF == 0) & 1
	goto w
b9:
	dM = dF
	dN = dG
	dO = fK
	goto aa
cb:
	bh = 0
	goto w
cc:
	bh = 1
	goto w
cd:
	o = b + c
	e = 10
	f = d
	q = v
	g = l
	h = s
	i = n
	j = t
	k = u
	r = p
	goto a
ce:
	bj = base.B2i32(b|dP == 0) & 1
	goto x
cf:
	dW = dP
	dX = dQ
	dY = fO
	goto ab
ch:
	bj = 0
	goto x
ci:
	bj = 1
	goto x
a7:
	if c != 0 {
		goto cN
	}
cO:
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(dZ+c))) = uint8(ia)
	goto a8
cN:
	base.MemoryCopy(m, dZ, b, c)
	goto cO
a9:
	return 0
aA:
	y = -1
	goto b
aB:
	y = -1
	goto b
aC:
	y = -1
	goto b
aD:
	d2 = 0
	goto aE
aF:
	d3 = 0
	goto aG
aH:
	fW = bl
	goto aI
aJ:
	fX = 0
	goto aK
}
func Fn22004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b8, S, b9, ca, aR, cb, af, aS, al, cc, cd, ce, aT, cf, p int32
	var aU, q, r, cg, ch, aV, aW, aX, aY, aZ, a0, ci, cj, a1, ck, cl int32
	var cm, cn, k, am, s, a2, a3, t, co, cp, u, cq, cr, a4, a5, a6 int32
	var a7, a8, a9, cs, ct, ba, cu, cv, cw, cx, l, an, bb, cy, cz, cA int32
	var bc, bd, be, cB, ag, cC, bf, cD, cE, cF, ao, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, ap, bg, bh, aq, cP, ar, as, bi, T, cQ, bj, cR int32
	var cS, cT, cU, d, cV, e, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, dT, dU, bk, dV, ah, dW, dX, dY, z, A, v, dZ, d0, bl, bm int32
	var bn, bo, bp, bq, d1, d2, br, d3, d4, d5, d6, n, at, B, C, U int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, D int32
	var bs, au, em, en, E, F, w, eo, ep, bt, bu, bv, bw, bx, by, eq int32
	var er, bz, es, et, eu, ev, o, av, G, H, V, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, I, bA, eL, bB, eM, f int32
	var eN, g, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, bC int32
	var bD, fN, fO, fP, fQ, fR, h, fS, i, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int32
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, gQ, gR, gS, bE, bF, aa, aw, J, gT, gU, gV, gW, gX int32
	var gY, bG, gZ, bH, g0, g1, g2, ax, g3, ai, bI, g4, g5, K, bJ, ay int32
	var g6, x, g7, L, N, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, hk, hl, hm, O, bK, hn, ho, hp, P, Q, W, hq, hr, hs, ht int32
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, R, bL, az, hF, hG int32
	var hH, hI, hJ, hK, hL, aA, bM, hM, hN, ab, hO, ac, hP, aB, aC, bN int32
	var aD, aE, bO, bP, bQ, aF, bR, aG, aH, aI, bS, aJ, aK, bT, bU, bV int32
	var aL, bW, aM, hQ, hR, hS, hT, X, ad, hU, hV, Y, bX, hW, hX, hY int32
	var hZ, ae, aj, h0, bY, h1, h2, h3, h4, ak, h5, h6, h7, y, h8, bZ int32
	var h9, ia, ib, ic, b0, id, ie, j, b1, b2, b3, ig, ih, ii, aN, b4 int32
	var ij, ik, b5, il, im, in, aO, Z, io, ip, b6, iq, ir, is, it, b7 int32
	var iu, b int32
	var iv, iw, ix, iy, iz, iA, iB, iC, aP, aQ, iD, iE int64
	c = 0
	b8 = m.G0
	S = b8 - 32
	m.G0 = S
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if b9&1048581 != 0 {
		b = c
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+1026)))
	if aR != 0 {
		goto N
	}
O:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(af)+450)))
	al = *(*int32)(unsafe.Add(a, uint32(af)+436))
	if al|aS&65535 == 0 {
		goto w
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+450)))
	if cc != aS&65535 {
		b = c
		goto a
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+448)))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(af)+448)))
	if cd != ce {
		b = c
		goto a
	}
	if al == 0 {
		goto w
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if aT == 0 {
		b = c
		goto a
	}
	cf = Fn28015(m, aT, al)
	a = m.M
	if cf != 0 {
		b = c
		goto a
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(af)+16))
	aU = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.B2i32(p == aU) == base.B2i32(q != aU) {
		b = c
		goto a
	}
	r = 0
	if p == q {
		goto P
	}
	if p == 0 {
		k = r
		goto g
	}
	if q == 0 {
		k = r
		goto g
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(p)+20)))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(q)+20)))
	if cg != ch {
		k = r
		goto g
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+22)))
	aW = 1
	aX = aV & aW
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+22)))
	if aX != aY&aW {
		k = r
		goto g
	}
	if (aV^aY)&6 != 0 {
		k = r
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aX == 0 {
		goto Q
	}
	cj = Fn28015(m, a0, aZ)
	a = m.M
	if cj != 0 {
		k = r
		goto g
	}
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if a1 != ck {
		k = r
		goto g
	}
	if a1 != 0 {
		goto S
	}
	cl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cn = Fn21953(m, cl, cm)
	a = m.M
	k = base.B2i32(cn != 0)
g:
	am = k
x:
	if am == 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	co = *(*int32)(unsafe.Add(a, uint32(t)))
	if a2 != co {
		goto T
	}
U:
	u = 0
	if t == s {
		goto V
	}
	if t == 0 {
		l = u
		goto h
	}
	if s == 0 {
		l = u
		goto h
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(t)+20)))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(s)+20)))
	if cq != cr {
		l = u
		goto h
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+22)))
	a5 = 1
	a6 = a4 & a5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+22)))
	if a6 != a7&a5 {
		l = u
		goto h
	}
	if (a4^a7)&6 != 0 {
		l = u
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if a6 == 0 {
		goto W
	}
	ct = Fn28015(m, a9, a8)
	a = m.M
	if ct != 0 {
		l = u
		goto h
	}
X:
	ba = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if ba != cu {
		l = u
		goto h
	}
	if ba != 0 {
		goto Y
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cx = Fn21953(m, cv, cw)
	a = m.M
	l = base.B2i32(cx != 0)
h:
	an = l
y:
	if an == 0 {
		b = c
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0+0)+192))
	if bb != 0 {
		goto Z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+24)))
	bc = int32(uint32(cA&16) >> 4)
aa:
	if bc != 0 {
		goto ab
	}
ac:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if be&1 == 0 {
		b = c
		goto a
	}
	cB = be | 512
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(cB)
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ag == 0 {
		b = c
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1032)))
	if cC&8 == 0 {
		b = c
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+2024))
	if bf != 0 {
		goto ad
	}
ae:
	ix = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = ix
	Fn21517(m, ag, 8796971, S+16)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto e
	}
	b = c
a:
	m.G0 = S + 32
	return b
N:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+455)))
	if aR != cb {
		b = c
		goto a
	}
	goto O
P:
	am = 1
	goto x
Q:
	ci = Fn21953(m, a0, aZ)
	a = m.M
	if ci != 0 {
		goto R
	}
	k = r
	goto g
S:
	am = 1
	goto x
T:
	iv = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(a3)+36))
	iw = *(*int64)(unsafe.Add(a, uint32(cp)+8))
	if iv != iw {
		b = c
		goto a
	}
	goto U
V:
	an = 1
	goto y
W:
	cs = Fn21953(m, a9, a8)
	a = m.M
	if cs != 0 {
		goto X
	}
	l = u
	goto h
Y:
	an = 1
	goto y
af:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if cF == 0 {
		goto z
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if bd&16384 == 0 {
		goto ag
	}
	cH = ao | 2048
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(cH)
	if ao&1 == 0 {
		b = c
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if cI == 0 {
		goto z
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+20))
	if cJ != cL {
		b = c
		goto a
	}
z:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+36))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+24))
	ap = 0
	if l0 == ap {
		T = ap
		goto q
	}
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l0+bg)+192))
	if bh == bg {
		T = ap
		goto q
	}
	aq = bh
ah:
	cP = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	as = base.B2i32(ar&10 == 2)
	if ar&10 == 2 {
		T = as
		goto q
	}
	if ar&1 != 0 {
		T = as
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bi != 0 {
		aq = bi
		goto ah
	}
	T = as
q:
	if cO&1 != 0 {
		goto ai
	}
	if T != 0 {
		goto aj
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if cT&64 == 0 {
		goto u
	}
	b = 0
	goto a
Z:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+17)))
	bc = cy & 1
	goto aa
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if bd&8192 == 0 {
		goto af
	}
	goto ac
ad:
	cD = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if cD <= 0 {
		b = c
		goto a
	}
	goto ae
e:
	return 0
ag:
	cG = ao | 1024
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(cG)
	b = c
	goto a
u:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(ah)+440))
	if (dV^dW)&2 != 0 {
		goto ak
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+176)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+176)))
	if dX != dY {
		goto al
	}
	z = *(*int32)(unsafe.Add(a, uint32(ah)+168))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	v = 0
	if z == A {
		goto am
	}
	if z == 0 {
		n = v
		goto i
	}
	if A == 0 {
		n = v
		goto i
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(z)+20)))
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(A)+20)))
	if dZ != d0 {
		n = v
		goto i
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(z)+22)))
	bm = 1
	bn = bl & bm
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(A)+22)))
	if bn != bo&bm {
		n = v
		goto i
	}
	if (bl^bo)&6 != 0 {
		n = v
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bn == 0 {
		goto an
	}
	d2 = Fn28015(m, bq, bp)
	a = m.M
	if d2 != 0 {
		n = v
		goto i
	}
ao:
	br = *(*int32)(unsafe.Add(a, uint32(z)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if br != d3 {
		n = v
		goto i
	}
	if br != 0 {
		goto ap
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d6 = Fn21953(m, d4, d5)
	a = m.M
	n = base.B2i32(d6 != 0)
i:
	at = n
A:
	if at == 0 {
		goto aq
	}
	B = *(*int32)(unsafe.Add(a, uint32(ah)+172))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	U = 0
	if B == C {
		goto ar
	}
	if B == 0 {
		D = U
		goto k
	}
	if C == 0 {
		D = U
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(B)))
	d8 = *(*int32)(unsafe.Add(a, uint32(C)))
	d9 = Fn21952(m, d7, d8)
	a = m.M
	if d9 != 0 {
		D = U
		goto k
	}
	ea = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ec = Fn21952(m, ea, eb)
	a = m.M
	if ec != 0 {
		D = U
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ef = Fn21952(m, ed, ee)
	a = m.M
	if ef != 0 {
		D = U
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ei = Fn21952(m, eg, eh)
	a = m.M
	if ei != 0 {
		D = U
		goto k
	}
	ej = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(C)+16))
	el = Fn21952(m, ej, ek)
	a = m.M
	D = base.B2i32(el == 0)
k:
	bs = D
as:
	if bs == 0 {
		goto at
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(au)+188)))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+188)))
	if em != en {
		goto au
	}
	E = *(*int32)(unsafe.Add(a, uint32(au)+180))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	w = 0
	if E == F {
		goto av
	}
	if E == 0 {
		o = w
		goto j
	}
	if F == 0 {
		o = w
		goto j
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(E)+20)))
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(F)+20)))
	if eo != ep {
		o = w
		goto j
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(E)+22)))
	bu = 1
	bv = bt & bu
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(F)+22)))
	if bv != bw&bu {
		o = w
		goto j
	}
	if (bt^bw)&6 != 0 {
		o = w
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	by = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if bv == 0 {
		goto aw
	}
	er = Fn28015(m, by, bx)
	a = m.M
	if er != 0 {
		o = w
		goto j
	}
ax:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+16))
	es = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bz != es {
		o = w
		goto j
	}
	if bz != 0 {
		goto ay
	}
	et = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ev = Fn21953(m, et, eu)
	a = m.M
	o = base.B2i32(ev != 0)
j:
	av = o
B:
	if av == 0 {
		goto az
	}
	G = *(*int32)(unsafe.Add(a, uint32(au)+184))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	V = 0
	if G == H {
		goto aA
	}
	if G == 0 {
		I = V
		goto l
	}
	if H == 0 {
		I = V
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	ey = Fn21952(m, ew, ex)
	a = m.M
	if ey != 0 {
		I = V
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eB = Fn21952(m, ez, eA)
	a = m.M
	if eB != 0 {
		I = V
		goto l
	}
	eC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eE = Fn21952(m, eC, eD)
	a = m.M
	if eE != 0 {
		I = V
		goto l
	}
	eF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eH = Fn21952(m, eF, eG)
	a = m.M
	if eH != 0 {
		I = V
		goto l
	}
	eI = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eJ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eK = Fn21952(m, eI, eJ)
	a = m.M
	I = base.B2i32(eK == 0)
l:
	bA = I
aB:
	if bA == 0 {
		goto aC
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+188)))
	if 8 < uint32(bB) {
		goto v
	}
	if int32(1)<<(uint(bB)%32)&268 == 0 {
		goto v
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = eM + 616
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+77)))
	g = l0 + 352
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+77)))
	if eN != eO {
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(f)+72))
	eQ = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if eP != eQ {
		goto b
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+76)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+76)))
	if eR != eS {
		goto b
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+78)))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+78)))
	if (eT^eU)&15 != 0 {
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(f)+52))
	eW = *(*int32)(unsafe.Add(a, uint32(g)+52))
	eX = Fn22149(m, eV, eW)
	a = m.M
	if eX == 0 {
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(f)+56))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+56))
	e0 = Fn22149(m, eY, eZ)
	a = m.M
	if e0 == 0 {
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+60))
	e3 = Fn22149(m, e1, e2)
	a = m.M
	if e3 == 0 {
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	e5 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	e6 = Fn22149(m, e4, e5)
	a = m.M
	if e6 == 0 {
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(f)))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	e9 = Fn21951(m, e7, e8)
	a = m.M
	if e9 == 0 {
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fc = Fn21951(m, fa, fb)
	a = m.M
	if fc == 0 {
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ff = Fn21951(m, fd, fe)
	a = m.M
	if ff == 0 {
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fi = Fn21951(m, fg, fh)
	a = m.M
	if fi == 0 {
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fl = Fn21953(m, fj, fk)
	a = m.M
	if fl == 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fo = Fn21953(m, fm, fn)
	a = m.M
	if fo == 0 {
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(f)+68))
	fq = *(*int32)(unsafe.Add(a, uint32(g)+68))
	fr = Fn21953(m, fp, fq)
	a = m.M
	if fr == 0 {
		goto b
	}
	fs = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ft = *(*int32)(unsafe.Add(a, uint32(g)+24))
	fu = Fn21953(m, fs, ft)
	a = m.M
	if fu == 0 {
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fw = *(*int32)(unsafe.Add(a, uint32(g)+32))
	fx = Fn21951(m, fv, fw)
	a = m.M
	if fx == 0 {
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fz = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fA = Fn21951(m, fy, fz)
	a = m.M
	if fA == 0 {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fC = *(*int32)(unsafe.Add(a, uint32(g)+36))
	fD = Fn21953(m, fB, fC)
	a = m.M
	if fD == 0 {
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fF = *(*int32)(unsafe.Add(a, uint32(g)+40))
	fG = Fn21951(m, fE, fF)
	a = m.M
	if fG == 0 {
		goto b
	}
	fH = *(*int32)(unsafe.Add(a, uint32(f)+44))
	fI = *(*int32)(unsafe.Add(a, uint32(g)+44))
	fJ = Fn21953(m, fH, fI)
	a = m.M
	if fJ == 0 {
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)+48))
	fL = *(*int32)(unsafe.Add(a, uint32(g)+48))
	fM = Fn21952(m, fK, fL)
	a = m.M
	if fM != 0 {
		goto b
	}
	bC = 1
aD:
	if bC != 0 {
		goto v
	}
	b = 0
	goto a
ai:
	if T != 0 {
		goto u
	}
	b = 0
	goto a
aE:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = cU + 520
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+77)))
	e = l0 + 272
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+77)))
	if cV != cW {
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if cX != cY {
		goto c
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+76)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+76)))
	if cZ != c0 {
		goto c
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+78)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+78)))
	if (c1^c2)&15 != 0 {
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	c5 = Fn22149(m, c3, c4)
	a = m.M
	if c5 == 0 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	c8 = Fn22149(m, c6, c7)
	a = m.M
	if c8 == 0 {
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	da = *(*int32)(unsafe.Add(a, uint32(e)+60))
	db = Fn22149(m, c9, da)
	a = m.M
	if db == 0 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+64))
	de = Fn22149(m, dc, dd)
	a = m.M
	if de == 0 {
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	dh = Fn21951(m, df, dg)
	a = m.M
	if dh == 0 {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dk = Fn21951(m, di, dj)
	a = m.M
	if dk == 0 {
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dn = Fn21951(m, dl, dm)
	a = m.M
	if dn == 0 {
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dq = Fn21951(m, do, dp)
	a = m.M
	if dq == 0 {
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dt = Fn21953(m, dr, ds)
	a = m.M
	if dt == 0 {
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dw = Fn21953(m, du, dv)
	a = m.M
	if dw == 0 {
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+68))
	dz = Fn21953(m, dx, dy)
	a = m.M
	if dz == 0 {
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dC = Fn21953(m, dA, dB)
	a = m.M
	if dC == 0 {
		goto c
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dF = Fn21951(m, dD, dE)
	a = m.M
	if dF == 0 {
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dI = Fn21951(m, dG, dH)
	a = m.M
	if dI == 0 {
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dL = Fn21953(m, dJ, dK)
	a = m.M
	if dL == 0 {
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dO = Fn21951(m, dM, dN)
	a = m.M
	if dO == 0 {
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dR = Fn21953(m, dP, dQ)
	a = m.M
	if dR == 0 {
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dU = Fn21952(m, dS, dT)
	a = m.M
	if dU != 0 {
		goto c
	}
	bk = 1
aF:
	if bk == 0 {
		b = 0
		goto a
	}
	goto u
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(cQ)+36))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+25)))
	if cR&128 == 0 {
		goto aG
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	iy = *(*int64)(unsafe.Add(a, uint32(cS)+16))
	iz = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	if iy == iz {
		goto aE
	}
	b = 0
	goto a
aG:
	b = 0
	goto a
c:
	bk = 0
	goto aF
ak:
	b = 0
	goto a
al:
	b = 0
	goto a
am:
	at = 1
	goto A
an:
	d1 = Fn21953(m, bq, bp)
	a = m.M
	if d1 != 0 {
		goto ao
	}
	n = v
	goto i
ap:
	at = 1
	goto A
aq:
	b = 0
	goto a
ar:
	bs = 1
	goto as
at:
	b = 0
	goto a
au:
	b = 0
	goto a
av:
	av = 1
	goto B
aw:
	eq = Fn21953(m, by, bx)
	a = m.M
	if eq != 0 {
		goto ax
	}
	o = w
	goto j
ay:
	av = 1
	goto B
az:
	b = 0
	goto a
aA:
	bA = 1
	goto aB
aC:
	b = 0
	goto a
v:
	bD = 0
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+36))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+24)))
	if fP&1 == bD {
		goto aH
	}
aI:
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = fR + 520
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+77)))
	i = l0 + 272
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+77)))
	if fS != fT {
		goto d
	}
	fU = *(*int32)(unsafe.Add(a, uint32(h)+72))
	fV = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if fU != fV {
		goto d
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+76)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+76)))
	if fW != fX {
		goto d
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+78)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+78)))
	if (fY^fZ)&15 != 0 {
		goto d
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	f1 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	f2 = Fn22149(m, f0, f1)
	a = m.M
	if f2 == 0 {
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	f4 = *(*int32)(unsafe.Add(a, uint32(i)+56))
	f5 = Fn22149(m, f3, f4)
	a = m.M
	if f5 == 0 {
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(h)+60))
	f7 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	f8 = Fn22149(m, f6, f7)
	a = m.M
	if f8 == 0 {
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+64))
	ga = *(*int32)(unsafe.Add(a, uint32(i)+64))
	gb = Fn22149(m, f9, ga)
	a = m.M
	if gb == 0 {
		goto d
	}
	gc = *(*int32)(unsafe.Add(a, uint32(h)))
	gd = *(*int32)(unsafe.Add(a, uint32(i)))
	ge = Fn21951(m, gc, gd)
	a = m.M
	if ge == 0 {
		goto d
	}
	gf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gh = Fn21951(m, gf, gg)
	a = m.M
	if gh == 0 {
		goto d
	}
	gi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gk = Fn21951(m, gi, gj)
	a = m.M
	if gk == 0 {
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gn = Fn21951(m, gl, gm)
	a = m.M
	if gn == 0 {
		goto d
	}
	gp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gr = Fn21953(m, gp, gq)
	a = m.M
	if gr == 0 {
		goto d
	}
	gs = *(*int32)(unsafe.Add(a, uint32(h)+20))
	gt = *(*int32)(unsafe.Add(a, uint32(i)+20))
	gu = Fn21953(m, gs, gt)
	a = m.M
	if gu == 0 {
		goto d
	}
	gv = *(*int32)(unsafe.Add(a, uint32(h)+68))
	gw = *(*int32)(unsafe.Add(a, uint32(i)+68))
	gx = Fn21953(m, gv, gw)
	a = m.M
	if gx == 0 {
		goto d
	}
	gy = *(*int32)(unsafe.Add(a, uint32(h)+24))
	gz = *(*int32)(unsafe.Add(a, uint32(i)+24))
	gA = Fn21953(m, gy, gz)
	a = m.M
	if gA == 0 {
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(h)+32))
	gC = *(*int32)(unsafe.Add(a, uint32(i)+32))
	gD = Fn21951(m, gB, gC)
	a = m.M
	if gD == 0 {
		goto d
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)+28))
	gF = *(*int32)(unsafe.Add(a, uint32(i)+28))
	gG = Fn21951(m, gE, gF)
	a = m.M
	if gG == 0 {
		goto d
	}
	gH = *(*int32)(unsafe.Add(a, uint32(h)+36))
	gI = *(*int32)(unsafe.Add(a, uint32(i)+36))
	gJ = Fn21953(m, gH, gI)
	a = m.M
	if gJ == 0 {
		goto d
	}
	gK = *(*int32)(unsafe.Add(a, uint32(h)+40))
	gL = *(*int32)(unsafe.Add(a, uint32(i)+40))
	gM = Fn21951(m, gK, gL)
	a = m.M
	if gM == 0 {
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(h)+44))
	gO = *(*int32)(unsafe.Add(a, uint32(i)+44))
	gP = Fn21953(m, gN, gO)
	a = m.M
	if gP == 0 {
		goto d
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+48))
	gR = *(*int32)(unsafe.Add(a, uint32(i)+48))
	gS = Fn21952(m, gQ, gR)
	a = m.M
	if gS != 0 {
		goto d
	}
	bE = 1
aJ:
	if bE == 0 {
		bF = bD
		goto aK
	}
aL:
	bF = 1
aK:
	if bF == 0 {
		goto aM
	}
	aa = 1
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if aw&aa == 0 {
		K = aa
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2066)))
	if gT&6 == 0 {
		K = aa
		goto m
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+36))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+8)))
	if gW&1 == 0 {
		K = aa
		goto m
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+456)))
	if gX != 0 {
		K = aa
		goto m
	}
	gY = *(*int32)(unsafe.Add(a, uint32(J)+1029))
	bG = gY & 134217728
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1034)))
	if gZ&2 != 0 {
		goto aN
	}
	ai = 0
	if bG == ai {
		K = ai
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)+2024))
	if bI != 0 {
		goto aO
	}
aP:
	Fn21517(m, J, 8914664, 0)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto e
	}
	K = ai
m:
	bJ = K
aQ:
	if bJ == 0 {
		goto aR
	}
	ay = 1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if g6&128 != 0 {
		b = ay
		goto a
	}
	x = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g7)+28))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L == N {
		goto aS
	}
	if L == 0 {
		O = x
		goto n
	}
	if N == 0 {
		O = x
		goto n
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(L)))
	g9 = *(*int32)(unsafe.Add(a, uint32(N)))
	ha = Fn21952(m, g8, g9)
	a = m.M
	if ha != 0 {
		O = x
		goto n
	}
	hb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hd = Fn21952(m, hb, hc)
	a = m.M
	if hd != 0 {
		O = x
		goto n
	}
	he = *(*int32)(unsafe.Add(a, uint32(L)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	hg = Fn21952(m, he, hf)
	a = m.M
	if hg != 0 {
		O = x
		goto n
	}
	hh = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hj = Fn21952(m, hh, hi)
	a = m.M
	if hj != 0 {
		O = x
		goto n
	}
	hk = *(*int32)(unsafe.Add(a, uint32(L)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(N)+16))
	hm = Fn21952(m, hk, hl)
	a = m.M
	O = base.B2i32(hm == 0)
n:
	bK = O
aT:
	if bK == 0 {
		goto aU
	}
aV:
	az = 1
C:
	if az == 0 {
		goto aW
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+36))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+8))
	if hH&-1073741821 == 0 {
		goto r
	}
	hI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hJ = Fn21388(m, hI, l0)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto e
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+2066)))
	switch hJ - 20 {
	case 0:
		goto aX
	default:
	case 10:
		goto aY
	}
	if aA&1 != 0 {
		goto r
	}
	ad = 0
s:
	if ad == 0 {
		goto aZ
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	if hU&1 != 0 {
		b = ay
		goto a
	}
	hV = m.G0
	Y = hV - 32
	m.G0 = Y
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if bX == 0 {
		goto t
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if hW&1 == 0 {
		goto t
	}
	hX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+20))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+12))
	if uint32(hZ) <= uint32(bX) {
		goto a0
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ak = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h6 = Fn21395(m, h5, l0)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(h6) <= uint32(h4) {
		goto a1
	}
	if y == 0 {
		goto t
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1032)))
	if ic&8 == 0 {
		goto t
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+2024))
	if b0 != 0 {
		goto a2
	}
a3:
	Fn21517(m, y, 8882101, 0)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto e
	}
t:
	j = 1
f:
	m.G0 = Y + 32
	if j == 0 {
		goto a4
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iA = *(*int64)(unsafe.Add(a, uint32(b1)+440))
	if iA <= 0 {
		b5 = b1
		goto D
	}
	b2 = l1 + 16
	b3 = l0 + 104
	iB = *(*int64)(unsafe.Add(a, uint32(b2)))
	iC = *(*int64)(unsafe.Add(a, uint32(b3)))
	aP = iB - iC
	if 9223372036854774 < aP {
		goto a5
	}
	if aP < -9223372036854774 {
		goto a6
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	ii = base.I32_div_s(ig-ih, int32(1000))
	aQ = base.I64_extend_i32_s(ii) + aP*1000
E:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iD = *(*int64)(unsafe.Add(a, uint32(aN)+440))
	if aQ <= iD {
		b5 = aN
		goto D
	}
	b4 = 0
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if ij != 0 {
		b = b4
		goto a
	}
	Fn21472(m, aN, l0, 0)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto e
	}
	b = b4
	goto a
b:
	bC = 0
	goto aD
aH:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if fQ&32 == 0 {
		goto aL
	}
	goto aI
d:
	bE = 0
	goto aJ
aM:
	b = 0
	goto a
aN:
	if bG == 0 {
		ax = aw
		goto F
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)+2024))
	if bH != 0 {
		goto a7
	}
a8:
	Fn21517(m, J, 8476800, 0)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto e
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	ax = g2
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	g3 = ax | 128
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(g3)
	bJ = 1
	goto aQ
a7:
	g0 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if g0 <= 0 {
		ax = aw
		goto F
	}
	goto a8
aO:
	g4 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if g4 <= 0 {
		K = ai
		goto m
	}
	goto aP
aR:
	b = 0
	goto a
aS:
	bK = 1
	goto aT
aU:
	hn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+28))
	if ho != 0 {
		az = x
		goto C
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(hp)+2052))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = 0
	if P == Q {
		goto a9
	}
	if P == 0 {
		R = W
		goto o
	}
	if Q == 0 {
		R = W
		goto o
	}
	hq = *(*int32)(unsafe.Add(a, uint32(P)))
	hr = *(*int32)(unsafe.Add(a, uint32(Q)))
	hs = Fn21952(m, hq, hr)
	a = m.M
	if hs != 0 {
		R = W
		goto o
	}
	ht = *(*int32)(unsafe.Add(a, uint32(P)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hv = Fn21952(m, ht, hu)
	a = m.M
	if hv != 0 {
		R = W
		goto o
	}
	hw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	hy = Fn21952(m, hw, hx)
	a = m.M
	if hy != 0 {
		R = W
		goto o
	}
	hz = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hB = Fn21952(m, hz, hA)
	a = m.M
	if hB != 0 {
		R = W
		goto o
	}
	hC = *(*int32)(unsafe.Add(a, uint32(P)+16))
	hD = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	hE = Fn21952(m, hC, hD)
	a = m.M
	R = base.B2i32(hE == 0)
o:
	bL = R
ba:
	if bL == 0 {
		az = x
		goto C
	}
	goto aV
a9:
	bL = 1
	goto ba
aW:
	b = 0
	goto a
r:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(bM)+36))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(hM)+16)))
	if hN&12 == 0 {
		goto G
	}
	ab = Fn22008(m, bM, 8673860)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto e
	}
	ac = Fn22008(m, l0, 8673860)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto e
	}
	if ab == 0 {
		X = c
		goto p
	}
	if ac == 0 {
		X = c
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	bN = 0
	if aB == bN {
		goto H
	}
	if aC == 0 {
		goto H
	}
	aD = aB
	aE = aC
	bO = bN
bb:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aF = bO | base.I32_extend8_s(bP^bQ)
	if bQ == 0 {
		aG = aF
		goto I
	}
	bR = 1
	if bP != 0 {
		aD = aD + bR
		aE = aE + bR
		bO = aF
		goto bb
	}
	aG = aF
I:
	if aG != 0 {
		X = c
		goto p
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(ac)+92))
	bS = 0
	if aH == bS {
		goto J
	}
	if aI == 0 {
		goto J
	}
	aJ = aH
	aK = aI
	bT = bS
bc:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	aL = bT | base.I32_extend8_s(bU^bV)
	if bV == 0 {
		aM = aL
		goto K
	}
	bW = 1
	if bU != 0 {
		aJ = aJ + bW
		aK = aK + bW
		bT = aL
		goto bc
	}
	aM = aL
K:
	if aM != 0 {
		X = c
		goto p
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+154)))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+154)))
	if hQ != hR {
		X = c
		goto p
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+153)))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+153)))
	X = base.B2i32(uint32(hS) <= uint32(hT))
p:
	if X != 0 {
		goto G
	}
	ad = 0
	goto s
aX:
	if aA&2 != 0 {
		goto r
	}
	ad = 0
	goto s
aY:
	if aA&4 != 0 {
		goto r
	}
	ad = 0
	goto s
G:
	ad = 1
	goto s
H:
	aG = base.B2i32(aB|aC != 0)
	goto I
J:
	aM = base.B2i32(aH|aI != 0)
	goto K
aZ:
	b = 0
	goto a
a0:
	ae = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aj == ae {
		j = ae
		goto f
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1032)))
	if h0&8 == 0 {
		j = ae
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+2024))
	if bY != 0 {
		goto bd
	}
be:
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = h2
	Fn21517(m, aj, 9230320, Y+16)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto e
	}
	j = ae
	goto f
bd:
	h1 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if h1 <= 0 {
		j = ae
		goto f
	}
	goto be
a1:
	if y == 0 {
		j = ak
		goto f
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1032)))
	if h8&8 == 0 {
		j = ak
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+2024))
	if bZ != 0 {
		goto bf
	}
bg:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ia
	Fn21517(m, y, 9230332, Y)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto e
	}
	j = ak
	goto f
bf:
	h9 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if h9 <= 0 {
		j = ak
		goto f
	}
	goto bg
a2:
	id = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if id <= 0 {
		j = 1
		goto f
	}
	goto a3
a4:
	b = 0
	goto a
D:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if il != 0 {
		goto L
	}
	im = Fn21478(m, l0, b5, l1+16)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto e
	}
	if im != 0 {
		goto L
	}
	aO = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if Z != 0 {
		goto bh
	}
	b7 = 0
bi:
	Fn21472(m, b7, l0, 0)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto e
	}
	b = aO
	goto a
a5:
	aQ = 9223372036854775807
	goto E
a6:
	aQ = int64(-9223372036854775807 - 1)
	goto E
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	b = ay
	goto a
bh:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1032)))
	if io&8 == 0 {
		goto bj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+2024))
	if b6 == 0 {
		goto M
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if 0 < iq {
		goto M
	}
	Fn21472(m, Z, l0, 0)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto e
	}
	b = aO
	goto a
bj:
	Fn21472(m, Z, l0, 0)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto e
	}
	b = aO
	goto a
M:
	iE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(S))) = iE
	Fn21517(m, Z, 8753421, S)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto e
	}
	it = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = it
	goto bi
}
func Fn23207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var R, bm, b, bn, bo, S, bp, G, H, T, f, U, bq, c, br, V int32
	var k, W, X, Y, e, I, bs, u, J, bt, Z, aa, l, ab, ac, v int32
	var K, ad, bu, ae, bv, af, ag, w, ah, q, ai, aj, ak, al, bw, L int32
	var n, am, an, bx, o, r, ao, ap, by, bz, aq, ar, as, at, bA, bB int32
	var au, av, bC, aw, bD, bE, bF, ax, bG, bH, s, t, ay, h, x, az int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, aA, b0, b1, b2, b3, b4, b5, b6, b7, b8, i, y, aB, b9 int32
	var ca, cb, cc, d, cd, aC, ce, aD, cf, aE, cg, aF, ch, aG, ci, aH int32
	var cj, aI, ck, aJ, cl, aK, cm, aL, cn, aM, co, aN, cp, aO, cq, aP int32
	var cr, aQ, cs, aR, aS, aT, ct, cu, cv, cw, z, cx, aU, aV, cy, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, g, A, a4, a5, cz, cA, cB, cC, a6 int32
	var a7, a8, a9, cD, cE, B, cF, p, cG, cH, cI, N, cJ, C, ba, bb int32
	var cK, cL, bc, bd, be, bf, D, cM, cN, bg, O, bh, cO, bi, cP, P int32
	var cQ, cR, Q, cS, cT, cU, cV, j, E, bj, cW, cX, cY, cZ, F, bk int32
	var bl, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = by, bA, bD, bG, bM, b5, b7, cH, cM, cQ, cU, c4, c6, c8, da, dc
	R = 0
	bm = m.G0
	b = bm - 464
	m.G0 = b
	bn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if R < bn {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[125])))
	if 0 < S {
		goto s
	}
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+268)) = uint16(G)
	H = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = H
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = H
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = T
	f = b + 132
	U = b + 196
	bq = m.G0
	c = bq - 80
	m.G0 = c
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	br = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	V = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if V < T {
		goto t
	}
	k = V >> 5
u:
	if 0 < k {
		goto v
	}
w:
	h = c + 12
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	x = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(x)
	if x&2 != 0 {
		goto x
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bJ
	if x < 0 {
		goto y
	}
z:
	bL = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(bL)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
d:
	bM = Fn26714(m, c+12)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	m.G0 = c + 80
	bO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bO {
		goto A
	}
	bQ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 23896092
	base.MemoryFill(m, b+396, int32(0), int32(65))
	Fn23200(m, bR, b+132, bS, b+328)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bW = Fn23208(m, l1, bU, -1, bV, l3, b+128)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bY {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if b0 != 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if b1 != 0 {
		goto i
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn23209(m, b+328, l1, bW, b2, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = Fn26722(m, b+200, b+328)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn26714(m, b+328)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	i = b + 200
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	y = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(y)
	if y&2 != 0 {
		goto C
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ca
	if y < 0 {
		goto D
	}
E:
	cc = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cc)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
b:
	c8 = Fn26714(m, b+132)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	da = Fn26714(m, b+200)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn26714(m, b+264)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
j:
	m.G0 = b + 464
	return
r:
	bo = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	goto j
s:
	bp = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	goto j
t:
	k = br
	goto u
v:
	W = 1
	X = k - W
	Y = l2 + 6
	e = 0
	I = R
F:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if u < 0 {
		goto G
	}
	J = u >> 5
H:
	if uint32(J) <= uint32(e) {
		l = 65535
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if u&2 != 0 {
		goto I
	}
	Z = bt
J:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1+Z))))
	if aa != 39 {
		l = aa
		goto k
	}
	s = e
	t = base.B2i32(I&255 == 0)
e:
	ay = s + 1
	if ay < k {
		e = ay
		I = t
		goto F
	}
	goto w
k:
	if I&255 != 0 {
		s = e
		t = 1
		goto e
	}
	switch l - 67 {
	case 0:
		goto K
	case 1, 2, 3, 4, 5, 6:
		goto l
	case 7:
		goto L
	default:
	}
	if l != 106 {
		goto l
	}
K:
	ab = 1
	if k <= e+ab {
		goto M
	}
	ac = 2
	v = 0
	K = e<<1 + ac
N:
	ad = e + v
	if uint32(ad+1) < uint32(J) {
		goto O
	}
	af = 65535
P:
	if af&65535 != l {
		w = v
		ah = ad
		goto Q
	}
	ag = v + 1
	if e+(W-k)+ag != 0 {
		v = ag
		K = K + 2
		goto N
	}
	w = X - e
	ah = X
Q:
	q = 1
	if uint32(w) <= uint32(q) {
		goto R
	}
	ai = int32(uint32(w)>>(uint(q)%32)) + 3
S:
	aj = ah
	ak = w&q + q
	al = ai
T:
	if l == 106 {
		goto U
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[126])))
	switch L + 1 {
	case 0:
		goto V
	default:
	case 2, 9, 10:
		n = 72
		goto m
	case 3, 7, 8:
		goto W
	case 4:
		an = 107
		goto X
	}
	n = 104
m:
	if 9 < uint32(L) {
		goto Y
	}
	am = int32(1) << (uint(L) % 32)
	if am&336 != 0 {
		goto Z
	}
	if am&672 != 0 {
		o = n
		r = 66
		goto f
	}
	an = n
X:
	o = an
	r = 97
f:
	ao = o & 65535
	if ao == 72 {
		goto n
	}
	if ao == 107 {
		goto n
	}
	ap = al + 1
aa:
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(r)
	by = Fn26695(m, c+12, c+78, 0, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aq = 1
	ar = ap - aq
	if uint32(aq) < uint32(ar) {
		ap = ar
		goto aa
	}
n:
	as = ak + 1
ab:
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(o)
	at = 0
	bA = Fn26695(m, c+12, c+78, at, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	au = 1
	av = as - au
	if uint32(au) < uint32(av) {
		as = av
		goto ab
	}
	s = aj
	t = at
	goto e
G:
	J = bs
	goto H
I:
	Z = Y
	goto J
l:
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(l)
	ax = 0
	bG = Fn26695(m, c+12, c+78, ax, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	s = e
	t = ax
	goto e
L:
	bC = 72
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(bC)
	aw = 0
	bD = Fn26695(m, c+12, c+78, aw, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bF | 2
	s = e
	t = aw
	goto e
M:
	aj = e
	ak = ab
	al = 1
	goto T
O:
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if u&ac != 0 {
		goto ac
	}
	ae = bu
ad:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(ae+K))))
	af = bv
	goto P
ac:
	ae = Y
	goto ad
R:
	ai = q
	goto S
U:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+uint32(_consts[127]))))
	o = bw
	r = 97
	goto f
Z:
	o = n
	r = 98
	goto f
V:
	bx = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	goto d
W:
	n = 75
	goto m
Y:
	o = n
	r = 97
	goto f
a:
	return
x:
	if f == h {
		goto d
	}
	az = x >> 5 << 1
	if az == 0 {
		goto d
	}
	base.MemoryCopy(m, b+138, c+18, az)
	goto d
y:
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bK
	goto z
A:
	bP = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	goto b
B:
	bZ = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	goto b
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = 0
	ce = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ce != 0 {
		goto ae
	}
	aD = aC
af:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cf != 0 {
		goto ag
	}
	aE = 0
ah:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cg != 0 {
		goto ai
	}
	aF = 0
aj:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ch != 0 {
		goto ak
	}
	aG = 0
al:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ci != 0 {
		goto am
	}
	aH = 0
an:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if cj != 0 {
		goto ao
	}
	aI = 0
ap:
	ck = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ck != 0 {
		goto aq
	}
	aJ = 0
ar:
	cl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if cl != 0 {
		goto as
	}
	aK = 0
at:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if cm != 0 {
		goto au
	}
	aL = 0
av:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if cn != 0 {
		goto aw
	}
	aM = 0
ax:
	co = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if co != 0 {
		goto ay
	}
	aN = 0
az:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if cp != 0 {
		goto aA
	}
	aO = 0
aB:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if cq != 0 {
		goto aC
	}
	aP = 0
aD:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cr != 0 {
		goto aE
	}
	aQ = 0
aF:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if cs != 0 {
		goto aG
	}
	aR = 0
aH:
	aS = base.B2i32(cd != aC) | aD | aE | aF | aG | aH | aI | aJ | aK | aL | aM | aN | aO | aP | aQ | aR
	aT = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn23210(m, b - -64, l1, aS&1023, aT, l3)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn23210(m, b, l1, aS&64512, aT, l3)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cv {
		goto aI
	}
	z = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(b)+68)))
	if aU < 0 {
		goto aJ
	}
	aV = aU >> 5
aK:
	if aV != 0 {
		goto aL
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = z >> 5
	if z < 0 {
		goto aM
	}
	aY = aX
aN:
	if aY != 0 {
		goto aO
	}
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+204)))
	if aZ&1 != 0 {
		goto aP
	}
	a0 = aZ & 30
aQ:
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(a0)
	a1 = aW
	a2 = aX
aR:
	if z < 0 {
		goto aS
	}
	a3 = a2
aT:
	if a3 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+204)))
	if a6&1 != 0 {
		goto aV
	}
	a7 = a6 & 30
aW:
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(a7)
	a8 = 3
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+123)))
	switch cD - a8 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
		B = a8
	}
o:
	cF = m.G0
	p = cF - 16
	m.G0 = p
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if cG == 0 {
		goto aZ
	}
a0:
	bi = 25705444
	cP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cP {
		P = bi
		goto p
	}
	if 4 <= uint32(B) {
		goto a1
	}
	P = l1 + B<<6 + 4152
p:
	m.G0 = p + 16
	cQ = Fn26720(m, b+264, P)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+336)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = 24309316
	Fn26021(m, b+328, b+264, Q, Q, l3)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn26024(m, b+328, b, b - -64, b+200, l3)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = Fn26020(m, b+328)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	j = b + 200
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	E = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(E)
	if E&2 != 0 {
		goto a2
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cX
	if E < 0 {
		goto a3
	}
a4:
	cZ = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cZ)
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
c:
	c4 = Fn26714(m, b)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = Fn26714(m, b - -64)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto b
C:
	if l0 == i {
		goto b
	}
	aB = y >> 5 << 1
	if aB == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+6, b+206, aB)
	goto b
D:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cb
	goto E
ae:
	aD = 2
	goto af
ag:
	aE = 4
	goto ah
ai:
	aF = 8
	goto aj
ak:
	aG = 16
	goto al
am:
	aH = 32
	goto an
ao:
	aI = 64
	goto ap
aq:
	aJ = 128
	goto ar
as:
	aK = 256
	goto at
au:
	aL = 512
	goto av
aw:
	aM = 1024
	goto ax
ay:
	aN = 2048
	goto az
aA:
	aO = 4096
	goto aB
aC:
	aP = 8192
	goto aD
aE:
	aQ = 16384
	goto aF
aG:
	aR = 32768
	goto aH
aI:
	cw = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(cw)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	goto c
aO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	F = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(F)
	if F&2 != 0 {
		goto a5
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c1
	if F < 0 {
		goto a6
	}
a7:
	c3 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(c3)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
g:
	goto c
aJ:
	aV = cx
	goto aK
aL:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a1 = cy
	a2 = z >> 5
	goto aR
aM:
	aY = aW
	goto aN
aP:
	a0 = 2
	goto aQ
aS:
	a3 = a1
	goto aT
aU:
	g = b - -64
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	A = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(A)
	if A&2 != 0 {
		goto a8
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cA
	if A < 0 {
		goto a9
	}
ba:
	cC = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cC)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
h:
	goto c
a8:
	if l0 == g {
		goto h
	}
	a4 = A >> 5 << 1
	if a4 == 0 {
		goto h
	}
	a5 = 6
	base.MemoryCopy(m, l0+a5, g+a5, a4)
	goto h
a9:
	cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cB
	goto ba
aV:
	a7 = 2
	goto aW
aX:
	B = 2
	goto o
aY:
	cE = int32(*(*int8)(unsafe.Add(a, uint32(a9)+126)))
	B = base.B2i32(cE <= 0)
	goto o
aZ:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 23894594
	cH = 25705444
	cI = 8
	*(*uint16)(unsafe.Add(a, _consts[129])) = uint16(cI)
	*(*int32)(unsafe.Add(a, _consts[130])) = 24309316
	N = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if N == 0 {
		goto bb
	}
	C = Fn26959(m, N)
	a = m.M
	ba = int32(*(*uint16)(unsafe.Add(a, _consts[129])))
	if C <= 1023 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = C
	bb = ba | -32
bd:
	*(*int32)(unsafe.Add(a, _consts[132])) = N
	*(*uint16)(unsafe.Add(a, _consts[129])) = uint16(bb)
	*(*int32)(unsafe.Add(a, _consts[133])) = C + 1
be:
	cK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = cK
	cL = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if cL != 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, _consts[135]))
	if bc == 0 {
		goto bf
	}
	be = bc
bg:
	bf = *(*int32)(unsafe.Add(a, _consts[136]))
	if bf == 32 {
		goto bh
	}
	bg = be
	O = bf
bi:
	*(*int32)(unsafe.Add(a, _consts[136])) = O + 1
	bh = bg + O<<2
	*(*int32)(unsafe.Add(a, uint32(bh+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(bh+4))) = 15837
q:
	cO = 1
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(cO)
	goto a0
bb:
	cJ = 2
	*(*uint16)(unsafe.Add(a, _consts[129])) = uint16(cJ)
	goto be
bc:
	bb = ba&31 | C<<5
	goto bd
bf:
	bd = 25711612
	*(*int32)(unsafe.Add(a, _consts[135])) = bd
	be = bd
	goto bg
bh:
	D = Fn28046(m, 260, 1)
	a = m.M
	if D == 0 {
		goto q
	}
	cM = 25711600
	cN = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(D))) = cN
	*(*int32)(unsafe.Add(a, _consts[135])) = D
	bg = D
	O = 0
	goto bi
a1:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	P = bi
	goto p
a2:
	if l0 == j {
		goto c
	}
	bj = E >> 5 << 1
	if bj == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+6, b+206, bj)
	goto c
a3:
	cY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cY
	goto a4
a5:
	if l0 == b {
		goto g
	}
	bk = F >> 5 << 1
	if bk == 0 {
		goto g
	}
	bl = 6
	base.MemoryCopy(m, l0+bl, b+bl, bk)
	goto g
a6:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c2
	goto a7
}
func Fn24805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, f5, f6, b, c, f7, X, f8, ck, f, g, f9, cl, e, cm, ga int32
	var gb, cn, co, cp, cq, gc, gd, bk, ge, gf, gg, gh, gi, gj, gk, gl int32
	var ay, gm, cr, cs, bl, ct, cu, bm, cv, cw, cx, bn, cy, K, Y, aK int32
	var cz, cA, cB, bo, cC, cD, bp, aL, cE, bq, aM, aN, br, cF, cG, cH int32
	var cI, gn, gp, gq, cJ, gr, gs, gt, cK, cL, cM, cN, cO, gu, aO, gv int32
	var cP, gw, gx, gy, gz, gA, gB, cQ, gC, gD, cR, gE, gF, gG, gH, gI int32
	var cS, cT, bs, L, cU, cV, cW, aP, cX, aQ, cY, d, gJ, bt, gK, aR int32
	var cZ, c0, gL, A, gM, gN, c1, aS, aT, bu, aU, gO, bv, gP, aV, c2 int32
	var c3, bw, c4, c5, c6, c7, c8, c9, Z, gQ, gR, bx, gS, aa, gT, da int32
	var by, aW, bz, db, dc, dd, bA, de, bB, bC, gU, gV, gW, gX, gY, bD int32
	var df, gZ, ab, g0, dg, bE, aX, dh, di, bF, dj, bG, dk, bH, bI, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, dl, dm, dn, do, bJ, dp, dq, aY, dr int32
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int32
	var hp, hq, hr, hs, ht, hu, ac, hv, hw, hx, hy, hz, bK, ds, dt, hA int32
	var du, dv, hB, dw, aZ, bL, dx, dy, hC, bM, dz, hD, bN, bO, hE, bP int32
	var N, dA, az, dB, ad, bQ, hF, dC, dD, ae, dE, hG, a0, B, dF, hH int32
	var dG, dH, aA, hI, dI, a1, dJ, dK, h, hJ, bR, bS, hK, bT, dL, i int32
	var dM, dN, dO, O, dP, af, hL, dQ, dR, ag, dS, dT, dU, hM, a2, C int32
	var dV, hN, dW, dX, aB, hO, dY, a3, dZ, d0, j, hP, bU, bV, hQ, bW int32
	var d1, k, d2, d3, d4, P, d5, ah, hR, d6, d7, ai, d8, d9, ea, hS int32
	var a4, D, eb, hT, ec, ed, aC, hU, ee, a5, ef, eg, l, hV, bX, bY int32
	var hW, bZ, eh, n, ei, ej, ek, Q, el, aj, hX, em, en, ak, eo, ep int32
	var eq, hY, a6, E, er, hZ, es, et, aD, h0, eu, a7, ev, ew, o, h1 int32
	var b0, b1, h2, b2, ex, p, ey, ez, eA, R, eB, al, h3, eC, eD, am int32
	var eE, eF, eG, h4, a8, F, eH, h5, eI, eJ, aE, h6, eK, a9, eL, eM int32
	var q, h7, b3, b4, h8, b5, eN, r, eO, eP, eQ, S, eR, an, h9, eS int32
	var eT, ao, eU, eV, eW, ia, ba, G, eX, ib, eY, eZ, aF, ic, e0, bb int32
	var e1, e2, s, id, b6, b7, ie, b8, e3, t, e4, e5, e6, T, e7, ap int32
	var ig, e8, e9, aq, fa, fb, fc, ih, bc, H, fd, ii, fe, ff, aG, ij int32
	var fg, bd, fh, fi, u, ik, b9, ca, il, cb, fj, v, fk, fl, fm, U int32
	var fn, ar, im, fo, fp, as, fq, fr, fs, in, be, I, ft, io, fu, fv int32
	var aH, ip, fw, bf, fx, fy, w, iq, cc, cd, ir, ce, fz, x, fA, fB int32
	var fC, V, fD, at, is, fE, fF, au, fG, fH, fI, it, bg, J, fJ, iu int32
	var fK, fL, aI, iv, fM, bh, fN, fO, y, iw, cf, cg, ix, ch, fP, z int32
	var fQ, fR, fS, W, fT, ci, iy, fU, fV, av, fW, fX, fY, iz, bi, aw int32
	var fZ, iA, f0, f1, aJ, iB, f2, cj, f3, f4, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM int32
	var bj, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int64
	_, _, _, _, _, _, _, _ = gQ, gU, gX, g1, g4, g6, iC, iE
	ax = Fn25472(m, 840)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if ax != 0 {
		goto U
	}
V:
	return 0
a:
	return 0
U:
	f6 = m.G0
	b = f6 - 160
	m.G0 = b
	c = Fn23264(m, ax)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 23940764
	X = Fn25595(m, c+76, l0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(c)+836)) = ck
	f = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+748)) = uint16(f)
	g = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+684)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = ck
	*(*uint16)(unsafe.Add(a, uint32(c)+616)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+612)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+512)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+448)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+384)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+320)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+256)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+192)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+128)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = g
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+824)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+816)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+808)) = bj
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	switch f9 {
	case 0:
		cl = 9357320
		goto p
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gp = Fn24869(m, l0, l1)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = gp
	cJ = 0
	gr = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cJ < gr {
		goto o
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch gs {
	case 0:
		cM = 9357320
		goto q
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cm = Fn28022(m, e)
	a = m.M
	if cm == 0 {
		goto aa
	}
	ay = c + 112
	if cm <= 3 {
		goto ab
	}
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(gn)
	goto l
p:
	e = cl
	goto r
W:
	cl = X + 14
	goto p
X:
	e = X + 23
	goto r
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	switch ga {
	case 0:
		cp = 9357320
		goto s
	case 1:
		goto ac
	case 2:
		goto ad
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn25636(m, b+88, cq, b+156)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = c + 112
	ge = Fn26506(m, gd, bk, 4, b+156)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gg <= 0 {
		goto ae
	}
	gi = 0
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(gi)
af:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if gj == 0 {
		goto l
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn25474(m, gk)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto l
s:
	cq = cp
	goto t
ac:
	cp = X + 19
	goto s
ad:
	gb = *(*int32)(unsafe.Add(a, uint32(X)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	if cn != 0 {
		goto ag
	}
	co = 9357320
ah:
	cq = co
	goto t
ag:
	co = cn
	goto ah
ae:
	gh = 0
	*(*uint8)(unsafe.Add(a, uint32(ge+bk))) = uint8(gh)
	goto af
ab:
	if (e^ay)&3 != 0 {
		goto ai
	}
	if e&3 == 0 {
		K = e
		Y = ay
		goto m
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(cr)
	if cr == 0 {
		goto k
	}
	cs = c + 113
	bl = e + 1
	if bl&3 == 0 {
		goto aj
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(ct)
	if ct == 0 {
		goto k
	}
	cu = c + 114
	bm = e + 2
	if bm&3 == 0 {
		goto ak
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(cv)
	if cv == 0 {
		goto k
	}
	cw = 3
	cx = c + 115
	bn = e + cw
	if bn&cw == 0 {
		goto al
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(cy)
	if cy == 0 {
		goto k
	}
	K = e + 4
	Y = c + 116
m:
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	cz = -2139062144
	if (16843008-aK|aK)&cz != cz {
		bq = K
		aM = aK
		aN = Y
		goto u
	}
	cA = K
	cB = aK
	bo = Y
am:
	*(*int32)(unsafe.Add(a, uint32(bo))) = cB
	cC = 4
	cD = bo + cC
	bp = cA + cC
	aL = *(*int32)(unsafe.Add(a, uint32(bp)))
	cE = -2139062144
	if (16843008-aL|aL)&cE == cE {
		cA = bp
		cB = aL
		bo = cD
		goto am
	}
	bq = bp
	aM = aL
	aN = cD
u:
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aM)
	if aM&255 == 0 {
		goto k
	}
	br = bq + 1
	cF = aN
an:
	cG = 1
	cH = cF + cG
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(cI)
	if cI != 0 {
		br = br + cG
		cF = cH
		goto an
	}
k:
	goto l
ai:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bq = e
	aM = gm
	aN = ay
	goto u
aj:
	K = bl
	Y = cs
	goto m
ak:
	K = bm
	Y = cu
	goto m
al:
	K = bn
	Y = cx
	goto m
o:
	m.G0 = b + 160
	iJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if iJ <= 0 {
		goto ao
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ax)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+4))
	m.T0[iL].(func(*base.Module, int32))(m, ax)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	goto V
v:
	cO = Fn26851(m, 8817783, cN, l1)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	aO = Fn26853(m, cO, 23940804, 0, l1)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	cP = 0
	gw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gw <= cP {
		goto ap
	}
	bs = cP
	L = cJ
aq:
	cU = c + 508
	cV = c + 444
	cW = c + 380
	aP = c + 316
	cX = c + 252
	aQ = c + 188
	if bs != 0 {
		goto ar
	}
	cY = 23940852
as:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cY
	d = b + 88
	gJ = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(gJ)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	bt = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if bt == 0 {
		goto at
	}
	aR = Fn26959(m, bt)
	a = m.M
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if aR <= 1023 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	c0 = cZ | -32
av:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bt
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(c0)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR + 1
aw:
	gL = m.G0
	A = gL + -64
	m.G0 = A
	gM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gM {
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if c1 < 0 {
		goto ax
	}
	aS = c1 >> 5
ay:
	aT = aS & (aS >> 31)
	bu = aS - aT
	aU = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aU&1 != 0 {
		Z = -1
		goto az
	}
	gO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aU&2 != 0 {
		goto aA
	}
	bv = gO
aB:
	gP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU < 0 {
		goto aC
	}
	aV = aU >> 5
aD:
	if aT < aV {
		goto aE
	}
	c2 = aV
aF:
	c3 = 0
	if c3 <= aT {
		goto aG
	}
	bw = c3
aH:
	c4 = aV - bw
	if bu < c4 {
		goto aI
	}
	c5 = c4
aJ:
	c6 = 0
	if c6 <= bu {
		goto aK
	}
	c7 = c6
aL:
	c8 = Fn26957(m, bv+bw<<1, c7, 23941164, 3)
	a = m.M
	if c8 != 0 {
		goto aM
	}
	c9 = -1
aN:
	Z = c9
az:
	if Z < 0 {
		goto aO
	}
	gQ = Fn26708(m, c+124, d, 0)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	bx = 0
	gS = m.G0
	aa = gS - 16
	m.G0 = aa
	gT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	da = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	by = base.I32_extend16_s(da)
	if by < bx {
		goto aP
	}
	aW = by >> 5
aQ:
	if bx < aW {
		goto aR
	}
	bz = aW
aS:
	if da&17 == 0 {
		goto aT
	}
aU:
	bB = -2
	bC = b + 94
x:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bC + bz<<1
	gU = Fn26703(m, A, 0, aa+12, bB)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = gV
	m.G0 = aa + 16
	Fn24798(m, A, c+680)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gX = Fn26714(m, A)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	bD = Z + 3
	df = 2147483647
	gZ = m.G0
	ab = gZ - 16
	m.G0 = ab
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	bE = base.I32_extend16_s(dg)
	if bE < 0 {
		goto aV
	}
	aX = bE >> 5
aW:
	if bD < aX {
		goto aX
	}
	dh = aX
aY:
	di = 0
	if di <= bD {
		goto aZ
	}
	bF = di
a0:
	if dg&17 == 0 {
		goto a1
	}
a2:
	bH = -2
	bI = b + 94
y:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bI + bF<<1
	g1 = Fn26703(m, A, 0, ab+12, bH)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = g2
	m.G0 = ab + 16
	Fn24798(m, A, c+744)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	g4 = Fn26714(m, A)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
w:
	m.G0 = A - -64
	g6 = Fn26714(m, d)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g8
	if L == 0 {
		goto z
	}
	dl = 59
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if dm == dl {
		dq = L
		goto a3
	}
	dn = L
	do = dm
a4:
	if do == 0 {
		goto a5
	}
	bJ = dn + 2
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	if dp != dl {
		dn = bJ
		do = dp
		goto a4
	}
	dq = bJ
a3:
	aY = dq
a6:
	if aY == 0 {
		goto z
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	Fn26706(m, aQ, dr, b+80, (aY-L)>>1)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY + 2
	Fn26706(m, aP, 1, b+76, -1)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hc
	Fn24795(m, aQ, cX, b+88)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	Fn24795(m, aP, cW, b+88)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	Fn24796(m, aQ, cV, b+88)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	Fn24796(m, aP, cU, b+88)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if hh <= 0 {
		goto a7
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 23940866
	Fn26706(m, cV, 1, b+72, -1)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 23940872
	Fn26706(m, aQ, 1, b+68, -1)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23940896
	Fn26706(m, cX, 1, b - -64, -1)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hn
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 23940914
	Fn26706(m, cU, 1, b+60, -1)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hp
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 23940920
	Fn26706(m, aP, 1, b+56, -1)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	hr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hr
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 23940944
	Fn26706(m, cW, 1, b+52, -1)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ht
a7:
	Fn24797(m, c, l1)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	ac = Fn24110(m, l0, l1)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if ac != 0 {
		goto a8
	}
	iS = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(c)+604)) = iS
	iT = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(c)+596)) = iT
	iU = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(c)+588)) = iU
	iV = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(c)+580)) = iV
	iW = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(c)+572)) = iW
	goto o
q:
	cN = cM
	goto v
Y:
	cM = l0 + 19
	goto q
Z:
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	if cK != 0 {
		goto a9
	}
	cL = 9357320
ba:
	cN = cL
	goto v
a9:
	cL = cK
	goto ba
ap:
	gx = Fn26852(m, aO, 23940816, b+88, l1)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gA = Fn26852(m, aO, 23940826, b+88, l1)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 0 < cQ {
		goto bb
	}
bc:
	if 0 < gz {
		goto bd
	}
	cR = 0
be:
	gE = Fn26852(m, aO, 23940840, b+88, l1)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn26834(m, aO)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	Fn26834(m, cO)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	cS = 0
	if cS < gG {
		goto bf
	}
	cT = cS
bg:
	bs = cR
	L = cT
	goto aq
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gA
	Fn26706(m, c+612, 1, b+152, cQ)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gD
	goto bc
bd:
	cR = gx
	goto be
bf:
	cT = gE
	goto bg
ar:
	cY = bs
	goto as
at:
	gK = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(gK)
	goto aw
au:
	c0 = cZ&31 | aR<<5
	goto av
ax:
	aS = gN
	goto ay
aA:
	bv = b + 94
	goto aB
aC:
	aV = gP
	goto aD
aE:
	c2 = aT
	goto aF
aG:
	bw = c2
	goto aH
aI:
	c5 = bu
	goto aJ
aK:
	c7 = c5
	goto aL
aM:
	c9 = (c8 - bv) >> 1
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto w
aP:
	aW = gT
	goto aQ
aR:
	bz = bx
	goto aS
aT:
	db = aW - bz
	if Z < db {
		goto bh
	}
	dc = db
bi:
	dd = 0
	if dd <= Z {
		goto bj
	}
	bA = dd
bk:
	if by&2 != 0 {
		goto bl
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if de != 0 {
		bB = bA
		bC = de
		goto x
	}
	goto aU
bh:
	dc = Z
	goto bi
bj:
	bA = dc
	goto bk
bl:
	bB = bA
	bC = b + 94
	goto x
aV:
	aX = g0
	goto aW
aX:
	dh = bD
	goto aY
aZ:
	bF = dh
	goto a0
a1:
	dj = aX - bF
	if df < dj {
		goto bm
	}
	bG = dj
bn:
	if bE&2 != 0 {
		goto bo
	}
	dk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if dk != 0 {
		bH = bG
		bI = dk
		goto y
	}
	goto a2
bm:
	bG = df
	goto bn
bo:
	bH = bG
	bI = b + 94
	goto y
a5:
	aY = 0
	goto a6
a8:
	hw = int32(*(*int8)(unsafe.Add(a, uint32(ac)+72)))
	if hw == 0 {
		goto bp
	}
bq:
	iN = *(*int64)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, uint32(c)+604)) = iN
	iO = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(c)+596)) = iO
	iP = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(c)+588)) = iP
	iQ = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(c)+580)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[141]))
	*(*int64)(unsafe.Add(a, uint32(c)+572)) = iR
br:
	iG = *(*int32)(unsafe.Add(a, uint32(ac)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+4))
	m.T0[iH].(func(*base.Module, int32))(m, ac)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	goto o
bp:
	hx = *(*int32)(unsafe.Add(a, uint32(ac)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	m.T0[hy].(func(*base.Module, int32, int32))(m, b+88, ac)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	bK = b + 88
	ds = 0
	dt = 2147483647
	hA = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+4)))
	if du&2 != 0 {
		goto bs
	}
	dv = hA
bt:
	hB = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	dw = base.I32_extend16_s(du)
	if dw < 0 {
		goto bu
	}
	aZ = dw >> 5
bv:
	if ds < aZ {
		goto bw
	}
	bL = aZ
bx:
	dx = aZ - bL
	if dt < dx {
		goto by
	}
	dy = dx
bz:
	hC = Fn26968(m, dv+bL<<1, dy)
	a = m.M
	if hC == 10 {
		goto bA
	}
	iE = Fn26714(m, b+88)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	goto bq
bs:
	dv = b + 94
	goto bt
bu:
	aZ = hB
	goto bv
bw:
	bL = ds
	goto bx
by:
	dy = dt
	goto bz
bA:
	bM = b + 88
	dz = 0
	hD = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	bN = int32(*(*int16)(unsafe.Add(a, uint32(bM)+4)))
	if bN < dz {
		goto bB
	}
	bO = bN >> 5
bC:
	if uint32(bO) <= uint32(dz) {
		az = 65535
		goto n
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	if bN&2 != 0 {
		goto bD
	}
	bP = hE
bE:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(bP+0))))
	if N&63488 != 55296 {
		az = N
		goto n
	}
	if N&1024 == 0 {
		goto bF
	}
	az = N
n:
	dB = az
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = dB
	ad = b + 88
	bQ = 0
	hF = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	dD = base.I32_extend16_s(dC)
	if dD < bQ {
		goto bH
	}
	ae = dD >> 5
bI:
	if bQ < ae {
		goto bJ
	}
	dE = ae
bK:
	hG = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if dC&2 != 0 {
		goto bL
	}
	a0 = hG
bM:
	B = dE
	dF = 2
bN:
	if B < ae {
		goto bO
	}
	if 0 <= ae {
		h = B
		goto A
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(a0+B<<1))))
	if dG == 0 {
		h = B
		goto A
	}
	dH = dG
bP:
	aA = B + 1
	if dH&64512 != 55296 {
		a1 = aA
		goto B
	}
	if aA == ae {
		a1 = aA
		goto B
	}
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(a0+aA<<1))))
	if hI&64512 == 56320 {
		goto bQ
	}
	dI = aA
bR:
	a1 = dI
B:
	dJ = 1
	dK = dF - dJ
	if dJ < dK {
		B = a1
		dF = dK
		goto bN
	}
	h = a1
A:
	hJ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bR = int32(*(*int16)(unsafe.Add(a, uint32(ad)+4)))
	if bR < 0 {
		goto bS
	}
	bS = bR >> 5
bT:
	if uint32(bS) <= uint32(h) {
		O = 65535
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if bR&2 != 0 {
		goto bU
	}
	bT = hK
bV:
	dL = bT + h<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(dL))))
	if i&63488 != 55296 {
		O = i
		goto b
	}
	if i&1024 == 0 {
		goto bW
	}
	if h <= 0 {
		O = i
		goto b
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dL-2))))
	if dO&64512 != 55296 {
		O = i
		goto b
	}
	O = i + dO<<10 - 56613888
b:
	dP = O
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = dP
	af = b + 88
	hL = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(af)+4)))
	dR = base.I32_extend16_s(dQ)
	if dR < 0 {
		goto bY
	}
	ag = dR >> 5
bZ:
	if h < ag {
		goto b0
	}
	dS = ag
b1:
	dT = 0
	if dT <= h {
		goto b2
	}
	dU = dT
b3:
	hM = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if dQ&2 != 0 {
		goto b4
	}
	a2 = hM
b5:
	C = dU
	dV = 2
b6:
	if C < ag {
		goto b7
	}
	if 0 <= ag {
		j = C
		goto C
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(a2+C<<1))))
	if dW == 0 {
		j = C
		goto C
	}
	dX = dW
b8:
	aB = C + 1
	if dX&64512 != 55296 {
		a3 = aB
		goto D
	}
	if aB == ag {
		a3 = aB
		goto D
	}
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(a2+aB<<1))))
	if hO&64512 == 56320 {
		goto b9
	}
	dY = aB
ca:
	a3 = dY
D:
	dZ = 1
	d0 = dV - dZ
	if dZ < d0 {
		C = a3
		dV = d0
		goto b6
	}
	j = a3
C:
	hP = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bU = int32(*(*int16)(unsafe.Add(a, uint32(af)+4)))
	if bU < 0 {
		goto cb
	}
	bV = bU >> 5
cc:
	if uint32(bV) <= uint32(j) {
		P = 65535
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if bU&2 != 0 {
		goto cd
	}
	bW = hQ
ce:
	d1 = bW + j<<1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	if k&63488 != 55296 {
		P = k
		goto c
	}
	if k&1024 == 0 {
		goto cf
	}
	if j <= 0 {
		P = k
		goto c
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(d1-2))))
	if d4&64512 != 55296 {
		P = k
		goto c
	}
	P = k + d4<<10 - 56613888
c:
	d5 = P
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = d5
	ah = b + 88
	hR = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+4)))
	d7 = base.I32_extend16_s(d6)
	if d7 < 0 {
		goto ch
	}
	ai = d7 >> 5
ci:
	if j < ai {
		goto cj
	}
	d8 = ai
ck:
	d9 = 0
	if d9 <= j {
		goto cl
	}
	ea = d9
cm:
	hS = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if d6&2 != 0 {
		goto cn
	}
	a4 = hS
co:
	D = ea
	eb = 2
cp:
	if D < ai {
		goto cq
	}
	if 0 <= ai {
		l = D
		goto E
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(a4+D<<1))))
	if ec == 0 {
		l = D
		goto E
	}
	ed = ec
cr:
	aC = D + 1
	if ed&64512 != 55296 {
		a5 = aC
		goto F
	}
	if aC == ai {
		a5 = aC
		goto F
	}
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(a4+aC<<1))))
	if hU&64512 == 56320 {
		goto cs
	}
	ee = aC
ct:
	a5 = ee
F:
	ef = 1
	eg = eb - ef
	if ef < eg {
		D = a5
		eb = eg
		goto cp
	}
	l = a5
E:
	hV = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	bX = int32(*(*int16)(unsafe.Add(a, uint32(ah)+4)))
	if bX < 0 {
		goto cu
	}
	bY = bX >> 5
cv:
	if uint32(bY) <= uint32(l) {
		Q = 65535
		goto d
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if bX&2 != 0 {
		goto cw
	}
	bZ = hW
cx:
	eh = bZ + l<<1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(eh))))
	if n&63488 != 55296 {
		Q = n
		goto d
	}
	if n&1024 == 0 {
		goto cy
	}
	if l <= 0 {
		Q = n
		goto d
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(eh-2))))
	if ek&64512 != 55296 {
		Q = n
		goto d
	}
	Q = n + ek<<10 - 56613888
d:
	el = Q
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = el
	aj = b + 88
	hX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	en = base.I32_extend16_s(em)
	if en < 0 {
		goto cA
	}
	ak = en >> 5
cB:
	if l < ak {
		goto cC
	}
	eo = ak
cD:
	ep = 0
	if ep <= l {
		goto cE
	}
	eq = ep
cF:
	hY = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if em&2 != 0 {
		goto cG
	}
	a6 = hY
cH:
	E = eq
	er = 2
cI:
	if E < ak {
		goto cJ
	}
	if 0 <= ak {
		o = E
		goto G
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(a6+E<<1))))
	if es == 0 {
		o = E
		goto G
	}
	et = es
cK:
	aD = E + 1
	if et&64512 != 55296 {
		a7 = aD
		goto H
	}
	if aD == ak {
		a7 = aD
		goto H
	}
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+aD<<1))))
	if h0&64512 == 56320 {
		goto cL
	}
	eu = aD
cM:
	a7 = eu
H:
	ev = 1
	ew = er - ev
	if ev < ew {
		E = a7
		er = ew
		goto cI
	}
	o = a7
G:
	h1 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(aj)+4)))
	if b0 < 0 {
		goto cN
	}
	b1 = b0 >> 5
cO:
	if uint32(b1) <= uint32(o) {
		R = 65535
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if b0&2 != 0 {
		goto cP
	}
	b2 = h2
cQ:
	ex = b2 + o<<1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(ex))))
	if p&63488 != 55296 {
		R = p
		goto e
	}
	if p&1024 == 0 {
		goto cR
	}
	if o <= 0 {
		R = p
		goto e
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ex-2))))
	if eA&64512 != 55296 {
		R = p
		goto e
	}
	R = p + eA<<10 - 56613888
e:
	eB = R
cS:
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = eB
	al = b + 88
	h3 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(al)+4)))
	eD = base.I32_extend16_s(eC)
	if eD < 0 {
		goto cT
	}
	am = eD >> 5
cU:
	if o < am {
		goto cV
	}
	eE = am
cW:
	eF = 0
	if eF <= o {
		goto cX
	}
	eG = eF
cY:
	h4 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if eC&2 != 0 {
		goto cZ
	}
	a8 = h4
c0:
	F = eG
	eH = 2
c1:
	if F < am {
		goto c2
	}
	if 0 <= am {
		q = F
		goto I
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(a8+F<<1))))
	if eI == 0 {
		q = F
		goto I
	}
	eJ = eI
c3:
	aE = F + 1
	if eJ&64512 != 55296 {
		a9 = aE
		goto J
	}
	if aE == am {
		a9 = aE
		goto J
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(a8+aE<<1))))
	if h6&64512 == 56320 {
		goto c4
	}
	eK = aE
c5:
	a9 = eK
J:
	eL = 1
	eM = eH - eL
	if eL < eM {
		F = a9
		eH = eM
		goto c1
	}
	q = a9
I:
	h7 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(al)+4)))
	if b3 < 0 {
		goto c6
	}
	b4 = b3 >> 5
c7:
	if uint32(b4) <= uint32(q) {
		S = 65535
		goto f
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if b3&2 != 0 {
		goto c8
	}
	b5 = h8
c9:
	eN = b5 + q<<1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(eN))))
	if r&63488 != 55296 {
		S = r
		goto f
	}
	if r&1024 == 0 {
		goto da
	}
	if q <= 0 {
		S = r
		goto f
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(eN-2))))
	if eQ&64512 != 55296 {
		S = r
		goto f
	}
	S = r + eQ<<10 - 56613888
f:
	eR = S
db:
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = eR
	an = b + 88
	h9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(an)+4)))
	eT = base.I32_extend16_s(eS)
	if eT < 0 {
		goto dc
	}
	ao = eT >> 5
dd:
	if q < ao {
		goto de
	}
	eU = ao
df:
	eV = 0
	if eV <= q {
		goto dg
	}
	eW = eV
dh:
	ia = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if eS&2 != 0 {
		goto di
	}
	ba = ia
dj:
	G = eW
	eX = 2
dk:
	if G < ao {
		goto dl
	}
	if 0 <= ao {
		s = G
		goto K
	}
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(ba+G<<1))))
	if eY == 0 {
		s = G
		goto K
	}
	eZ = eY
dm:
	aF = G + 1
	if eZ&64512 != 55296 {
		bb = aF
		goto L
	}
	if aF == ao {
		bb = aF
		goto L
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(ba+aF<<1))))
	if ic&64512 == 56320 {
		goto dn
	}
	e0 = aF
do:
	bb = e0
L:
	e1 = 1
	e2 = eX - e1
	if e1 < e2 {
		G = bb
		eX = e2
		goto dk
	}
	s = bb
K:
	id = *(*int32)(unsafe.Add(a, uint32(an)+8))
	b6 = int32(*(*int16)(unsafe.Add(a, uint32(an)+4)))
	if b6 < 0 {
		goto dp
	}
	b7 = b6 >> 5
dq:
	if uint32(b7) <= uint32(s) {
		T = 65535
		goto g
	}
	ie = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if b6&2 != 0 {
		goto dr
	}
	b8 = ie
ds:
	e3 = b8 + s<<1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e3))))
	if t&63488 != 55296 {
		T = t
		goto g
	}
	if t&1024 == 0 {
		goto dt
	}
	if s <= 0 {
		T = t
		goto g
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(e3-2))))
	if e6&64512 != 55296 {
		T = t
		goto g
	}
	T = t + e6<<10 - 56613888
g:
	e7 = T
du:
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = e7
	ap = b + 88
	ig = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+4)))
	e9 = base.I32_extend16_s(e8)
	if e9 < 0 {
		goto dv
	}
	aq = e9 >> 5
dw:
	if s < aq {
		goto dx
	}
	fa = aq
dy:
	fb = 0
	if fb <= s {
		goto dz
	}
	fc = fb
dA:
	ih = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if e8&2 != 0 {
		goto dB
	}
	bc = ih
dC:
	H = fc
	fd = 2
dD:
	if H < aq {
		goto dE
	}
	if 0 <= aq {
		u = H
		goto M
	}
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(bc+H<<1))))
	if fe == 0 {
		u = H
		goto M
	}
	ff = fe
dF:
	aG = H + 1
	if ff&64512 != 55296 {
		bd = aG
		goto N
	}
	if aG == aq {
		bd = aG
		goto N
	}
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(bc+aG<<1))))
	if ij&64512 == 56320 {
		goto dG
	}
	fg = aG
dH:
	bd = fg
N:
	fh = 1
	fi = fd - fh
	if fh < fi {
		H = bd
		fd = fi
		goto dD
	}
	u = bd
M:
	ik = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(ap)+4)))
	if b9 < 0 {
		goto dI
	}
	ca = b9 >> 5
dJ:
	if uint32(ca) <= uint32(u) {
		U = 65535
		goto h
	}
	il = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if b9&2 != 0 {
		goto dK
	}
	cb = il
dL:
	fj = cb + u<<1
	v = int32(*(*uint16)(unsafe.Add(a, uint32(fj))))
	if v&63488 != 55296 {
		U = v
		goto h
	}
	if v&1024 == 0 {
		goto dM
	}
	if u <= 0 {
		U = v
		goto h
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(fj-2))))
	if fm&64512 != 55296 {
		U = v
		goto h
	}
	U = v + fm<<10 - 56613888
h:
	fn = U
dN:
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = fn
	ar = b + 88
	im = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+4)))
	fp = base.I32_extend16_s(fo)
	if fp < 0 {
		goto dO
	}
	as = fp >> 5
dP:
	if u < as {
		goto dQ
	}
	fq = as
dR:
	fr = 0
	if fr <= u {
		goto dS
	}
	fs = fr
dT:
	in = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if fo&2 != 0 {
		goto dU
	}
	be = in
dV:
	I = fs
	ft = 2
dW:
	if I < as {
		goto dX
	}
	if 0 <= as {
		w = I
		goto O
	}
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(be+I<<1))))
	if fu == 0 {
		w = I
		goto O
	}
	fv = fu
dY:
	aH = I + 1
	if fv&64512 != 55296 {
		bf = aH
		goto P
	}
	if aH == as {
		bf = aH
		goto P
	}
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(be+aH<<1))))
	if ip&64512 == 56320 {
		goto dZ
	}
	fw = aH
d0:
	bf = fw
P:
	fx = 1
	fy = ft - fx
	if fx < fy {
		I = bf
		ft = fy
		goto dW
	}
	w = bf
O:
	iq = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(ar)+4)))
	if cc < 0 {
		goto d1
	}
	cd = cc >> 5
d2:
	if uint32(cd) <= uint32(w) {
		V = 65535
		goto i
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if cc&2 != 0 {
		goto d3
	}
	ce = ir
d4:
	fz = ce + w<<1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(fz))))
	if x&63488 != 55296 {
		V = x
		goto i
	}
	if x&1024 == 0 {
		goto d5
	}
	if w <= 0 {
		V = x
		goto i
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(fz-2))))
	if fC&64512 != 55296 {
		V = x
		goto i
	}
	V = x + fC<<10 - 56613888
i:
	fD = V
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+604)) = fD
	at = b + 88
	is = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(at)+4)))
	fF = base.I32_extend16_s(fE)
	if fF < 0 {
		goto d7
	}
	au = fF >> 5
d8:
	if w < au {
		goto d9
	}
	fG = au
ea:
	fH = 0
	if fH <= w {
		goto eb
	}
	fI = fH
ec:
	it = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if fE&2 != 0 {
		goto ed
	}
	bg = it
ee:
	J = fI
	fJ = 2
ef:
	if J < au {
		goto eg
	}
	if 0 <= au {
		y = J
		goto Q
	}
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(bg+J<<1))))
	if fK == 0 {
		y = J
		goto Q
	}
	fL = fK
eh:
	aI = J + 1
	if fL&64512 != 55296 {
		bh = aI
		goto R
	}
	if aI == au {
		bh = aI
		goto R
	}
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(bg+aI<<1))))
	if iv&64512 == 56320 {
		goto ei
	}
	fM = aI
ej:
	bh = fM
R:
	fN = 1
	fO = fJ - fN
	if fN < fO {
		J = bh
		fJ = fO
		goto ef
	}
	y = bh
Q:
	iw = *(*int32)(unsafe.Add(a, uint32(at)+8))
	cf = int32(*(*int16)(unsafe.Add(a, uint32(at)+4)))
	if cf < 0 {
		goto ek
	}
	cg = cf >> 5
el:
	if uint32(cg) <= uint32(y) {
		W = 65535
		goto j
	}
	ix = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if cf&2 != 0 {
		goto em
	}
	ch = ix
en:
	fP = ch + y<<1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(fP))))
	if z&63488 != 55296 {
		W = z
		goto j
	}
	if z&1024 == 0 {
		goto eo
	}
	if y <= 0 {
		W = z
		goto j
	}
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(fP-2))))
	if fS&64512 != 55296 {
		W = z
		goto j
	}
	W = z + fS<<10 - 56613888
j:
	fT = W
ep:
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = fT
	ci = b + 88
	iy = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(ci)+4)))
	fV = base.I32_extend16_s(fU)
	if fV < 0 {
		goto eq
	}
	av = fV >> 5
er:
	if y < av {
		goto es
	}
	fW = av
et:
	fX = 0
	if fX <= y {
		goto eu
	}
	fY = fX
ev:
	iz = *(*int32)(unsafe.Add(a, uint32(ci)+16))
	if fU&2 != 0 {
		goto ew
	}
	bi = iz
ex:
	aw = fY
	fZ = 2
ey:
	if aw < av {
		goto ez
	}
	if 0 <= av {
		goto S
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(bi+aw<<1))))
	if f0 == 0 {
		goto S
	}
	f1 = f0
eA:
	aJ = aw + 1
	if f1&64512 != 55296 {
		cj = aJ
		goto T
	}
	if aJ == av {
		cj = aJ
		goto T
	}
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(bi+aJ<<1))))
	if iB&64512 == 56320 {
		goto eB
	}
	f2 = aJ
eC:
	cj = f2
T:
	f3 = 1
	f4 = fZ - f3
	if f3 < f4 {
		aw = cj
		fZ = f4
		goto ey
	}
S:
	iC = Fn26714(m, b+88)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	goto br
bB:
	bO = hD
	goto bC
bD:
	bP = b + 94
	goto bE
bF:
	if 1 == bO {
		az = N
		goto n
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(bP+2))))
	if dA&64512 != 56320 {
		az = N
		goto n
	}
	dB = N<<10 + dA - 56613888
	goto bG
bH:
	ae = hF
	goto bI
bJ:
	dE = bQ
	goto bK
bL:
	a0 = b + 94
	goto bM
bO:
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(a0+B<<1))))
	dH = hH
	goto bP
bQ:
	dI = B + 2
	goto bR
bS:
	bS = hJ
	goto bT
bU:
	bT = b + 94
	goto bV
bW:
	dM = h + 1
	if dM == bS {
		O = i
		goto b
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(bT+dM<<1))))
	if dN&64512 != 56320 {
		O = i
		goto b
	}
	dP = i<<10 + dN - 56613888
	goto bX
bY:
	ag = hL
	goto bZ
b0:
	dS = h
	goto b1
b2:
	dU = dS
	goto b3
b4:
	a2 = b + 94
	goto b5
b7:
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(a2+C<<1))))
	dX = hN
	goto b8
b9:
	dY = C + 2
	goto ca
cb:
	bV = hP
	goto cc
cd:
	bW = b + 94
	goto ce
cf:
	d2 = j + 1
	if d2 == bV {
		P = k
		goto c
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(bW+d2<<1))))
	if d3&64512 != 56320 {
		P = k
		goto c
	}
	d5 = k<<10 + d3 - 56613888
	goto cg
ch:
	ai = hR
	goto ci
cj:
	d8 = j
	goto ck
cl:
	ea = d8
	goto cm
cn:
	a4 = b + 94
	goto co
cq:
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(a4+D<<1))))
	ed = hT
	goto cr
cs:
	ee = D + 2
	goto ct
cu:
	bY = hV
	goto cv
cw:
	bZ = b + 94
	goto cx
cy:
	ei = l + 1
	if ei == bY {
		Q = n
		goto d
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+ei<<1))))
	if ej&64512 != 56320 {
		Q = n
		goto d
	}
	el = n<<10 + ej - 56613888
	goto cz
cA:
	ak = hX
	goto cB
cC:
	eo = l
	goto cD
cE:
	eq = eo
	goto cF
cG:
	a6 = b + 94
	goto cH
cJ:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(a6+E<<1))))
	et = hZ
	goto cK
cL:
	eu = E + 2
	goto cM
cN:
	b1 = h1
	goto cO
cP:
	b2 = b + 94
	goto cQ
cR:
	ey = o + 1
	if ey == b1 {
		R = p
		goto e
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(b2+ey<<1))))
	if ez&64512 != 56320 {
		R = p
		goto e
	}
	eB = p<<10 + ez - 56613888
	goto cS
cT:
	am = h3
	goto cU
cV:
	eE = o
	goto cW
cX:
	eG = eE
	goto cY
cZ:
	a8 = b + 94
	goto c0
c2:
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(a8+F<<1))))
	eJ = h5
	goto c3
c4:
	eK = F + 2
	goto c5
c6:
	b4 = h7
	goto c7
c8:
	b5 = b + 94
	goto c9
da:
	eO = q + 1
	if eO == b4 {
		S = r
		goto f
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(b5+eO<<1))))
	if eP&64512 != 56320 {
		S = r
		goto f
	}
	eR = r<<10 + eP - 56613888
	goto db
dc:
	ao = h9
	goto dd
de:
	eU = q
	goto df
dg:
	eW = eU
	goto dh
di:
	ba = b + 94
	goto dj
dl:
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(ba+G<<1))))
	eZ = ib
	goto dm
dn:
	e0 = G + 2
	goto do
dp:
	b7 = id
	goto dq
dr:
	b8 = b + 94
	goto ds
dt:
	e4 = s + 1
	if e4 == b7 {
		T = t
		goto g
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(b8+e4<<1))))
	if e5&64512 != 56320 {
		T = t
		goto g
	}
	e7 = t<<10 + e5 - 56613888
	goto du
dv:
	aq = ig
	goto dw
dx:
	fa = s
	goto dy
dz:
	fc = fa
	goto dA
dB:
	bc = b + 94
	goto dC
dE:
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(bc+H<<1))))
	ff = ii
	goto dF
dG:
	fg = H + 2
	goto dH
dI:
	ca = ik
	goto dJ
dK:
	cb = b + 94
	goto dL
dM:
	fk = u + 1
	if fk == ca {
		U = v
		goto h
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(cb+fk<<1))))
	if fl&64512 != 56320 {
		U = v
		goto h
	}
	fn = v<<10 + fl - 56613888
	goto dN
dO:
	as = im
	goto dP
dQ:
	fq = u
	goto dR
dS:
	fs = fq
	goto dT
dU:
	be = b + 94
	goto dV
dX:
	io = int32(*(*uint16)(unsafe.Add(a, uint32(be+I<<1))))
	fv = io
	goto dY
dZ:
	fw = I + 2
	goto d0
d1:
	cd = iq
	goto d2
d3:
	ce = b + 94
	goto d4
d5:
	fA = w + 1
	if fA == cd {
		V = x
		goto i
	}
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(ce+fA<<1))))
	if fB&64512 != 56320 {
		V = x
		goto i
	}
	fD = x<<10 + fB - 56613888
	goto d6
d7:
	au = is
	goto d8
d9:
	fG = w
	goto ea
eb:
	fI = fG
	goto ec
ed:
	bg = b + 94
	goto ee
eg:
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(bg+J<<1))))
	fL = iu
	goto eh
ei:
	fM = J + 2
	goto ej
ek:
	cg = iw
	goto el
em:
	ch = b + 94
	goto en
eo:
	fQ = y + 1
	if fQ == cg {
		W = z
		goto j
	}
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(ch+fQ<<1))))
	if fR&64512 != 56320 {
		W = z
		goto j
	}
	fT = z<<10 + fR - 56613888
	goto ep
eq:
	av = iy
	goto er
es:
	fW = y
	goto et
eu:
	fY = fW
	goto ev
ew:
	bi = b + 94
	goto ex
ez:
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(bi+aw<<1))))
	f1 = iA
	goto eA
eB:
	f2 = aw + 2
	goto eC
ao:
	return ax
}
func Fn25872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, c, bo, ac, n, p, b, bp, bq, y, br, bs, bt, bu, bv, z int32
	var ad, bw, bx, by, A, bz, ae, af, bA, ag, bB, d, ah, bC, h, bD int32
	var bE, bF, bG, bH, q, bI, ai, bJ, aj, ak, B, al, am, bK, C, an int32
	var ao, bL, ap, bM, aq, bN, r, bO, ar, bP, D, bQ, as, bR, bS, E int32
	var at, bT, bU, bV, bW, bX, F, bY, bZ, b0, b1, b2, G, au, b3, b4 int32
	var b5, H, b6, av, aw, b7, ax, b8, e, ay, b9, i, ca, cb, cc, cd int32
	var ce, s, cf, az, cg, aA, aB, I, aC, aD, ch, J, aE, aF, ci, aG int32
	var cj, aH, ck, t, cl, aI, cm, K, cn, aJ, co, cp, L, aK, cq, cr int32
	var cs, ct, cu, N, cv, cw, cx, cy, cz, O, aL, cA, cB, cC, P, cD int32
	var aM, aN, cE, aO, cF, f, aP, cG, j, cH, cI, cJ, cK, cL, u, cM int32
	var aQ, cN, aR, aS, Q, aT, aU, cO, R, aV, aW, cP, aX, cQ, aY, cR int32
	var v, cS, aZ, cT, S, cU, a0, cV, cW, T, a1, cX, cY, cZ, c0, c1 int32
	var U, c2, c3, c4, c5, c6, V, a2, c7, c8, c9, W, da, a3, a4, db int32
	var a5, dc, g, a6, dd, k, de, df, dg, dh, di, w, dj, a7, dk, a8 int32
	var a9, X, ba, bb, dl, Y, bc, bd, dm, be, dn, bf, do, x, bg, dp int32
	var bh, dq, Z, dr, bi, ds, dt, aa, bj, du, dv, dw, dx int32
	var o, dy, l, dz, dA, bk, dB, dC, dD, dE, bl, dF, dG, dH, dI, bm int64
	var dJ, dK, dL, dM, bn, dN, dO int64
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	c = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(bo)+23)))
	o = base.I64_extend_i32_s(l1)
	dy = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	l = o - dy
	n = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	p = base.B2i32(0 <= l) & base.B2i32(l < base.I64_extend_i32_s(n))
	b = l0 + 112
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bp&4 != 0 {
		goto v
	}
	if ac == 2 {
		goto w
	}
	if p == 0 {
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	U = base.I32_wrap_i64(l)
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c1+U<<1))))
	if 56319 < uint32(c2) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = U
	V = U
	a2 = n
x:
	if V <= a2 {
		goto y
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+40))
	dM = m.T0[c8].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bn = dM
z:
	if bn == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if W <= 0 {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(da+W<<1-2))))
	if 55295 < uint32(a3) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = W - 1
	a5 = a3
B:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = a5
	a6 = dc
C:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	k = *(*int32)(unsafe.Add(a, uint32(dd)+24))
	de = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(g) <= 65535 {
		goto D
	}
	if uint32(g) <= 1114111 {
		goto E
	}
	do = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = do - 1
b:
	bg = 1
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(de+x<<(uint(bg)%32)))))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c+a6+dp<<(uint(bg)%32))+26)))
	if bh == 0 {
		goto h
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if Z <= 0 {
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(dr+Z<<1-2))))
	if 55295 < uint32(bi) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = Z - 1
	aa = bi
F:
	if aa != -1 {
		g = aa
		a6 = bh * dq
		goto C
	}
h:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	du = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if bj <= du {
		goto G
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+40))
	dO = m.T0[dw].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	return base.I32_wrap_i64(dO)
v:
	if ac == 2 {
		goto H
	}
	if p == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	F = base.I32_wrap_i64(l)
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(bX+F<<1))))
	if 56319 < uint32(bY) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = F
	G = F
	au = n
I:
	if G <= au {
		goto J
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+40))
	dE = m.T0[b4].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bl = dE
K:
	if bl == 0 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if H <= 0 {
		goto k
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b6+H<<1-2))))
	if 55295 < uint32(av) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = H - 1
	ax = av
M:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = ax
	ay = b8
N:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	i = *(*int32)(unsafe.Add(a, uint32(b9)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(e) <= 65535 {
		goto O
	}
	if uint32(e) <= 1114111 {
		goto P
	}
	ck = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = ck - 1
c:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(ca+t<<1))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(cl+(c+ay))+23)))
	if aI == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if K <= 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(cn+K<<1-2))))
	if 55295 < uint32(aJ) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = K - 1
	L = aJ
Q:
	if L != -1 {
		e = L
		ay = aI * cm
		goto N
	}
l:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aK <= cq {
		goto R
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+40))
	dG = m.T0[cs].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	return base.I32_wrap_i64(dG)
H:
	if p == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	y = base.I32_wrap_i64(l)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq+y<<1))))
	if 56319 < uint32(br) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = y
	z = y
	ad = n
S:
	if z <= ad {
		goto T
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+40))
	dA = m.T0[bx].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bk = dA
U:
	if bk == 0 {
		goto V
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if A <= 0 {
		goto o
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(bz+A<<1-2))))
	if 55295 < uint32(ae) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = A - 1
	ag = ae
W:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = ag
	ah = bB
X:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	h = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(d) <= 65535 {
		goto Y
	}
	if uint32(d) <= 1114111 {
		goto Z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = bN - 1
d:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(r+bD))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bO+(c+ah))+23)))
	if ar == 0 {
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if D <= 0 {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+D<<1-2))))
	if 55295 < uint32(as) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = D - 1
	E = as
aa:
	if E != -1 {
		d = E
		ah = ar * bP
		goto X
	}
p:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if at <= bT {
		goto ab
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+40))
	dC = m.T0[bV].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	return base.I32_wrap_i64(dC)
n:
	Fn26986(m, b, o)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bt == 0 {
		goto ac
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	z = bv
	ad = bu
	goto S
a:
	return 0
ac:
	return -1
T:
	dz = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	bk = dz + base.I64_extend_i32_s(z)
	goto U
V:
	return -1
o:
	af = Fn26983(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if af == -1 {
		goto p
	}
	ag = af
	goto W
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(bE+int32(uint32(d)>>5)&134217726))))
	r = bF + d&63
	goto d
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bG <= d {
		goto ad
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+22)))
	if bI != 0 {
		goto ae
	}
	ai = 2040
af:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(q+d>>14<<1+ai))))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(q+int32(uint32(d)>>8)&62+bJ<<1))))
	ak = aj & 65535
	B = int32(uint32(d) >> 4)
	al = B & 31
	if 0 <= aj {
		goto ag
	}
	C = 1
	an = 2
	ao = q + ak&32767<<(uint(C)%32) + B&24<<(uint(C)%32) + int32(uint32(al)>>(uint(an)%32))&6
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	ap = B & 7 << (uint(C) % 32)
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(ao+ap)+2)))
	aq = bL<<(uint(ap+an)%32)&196608 | bM
ah:
	r = aq + d&15
	goto d
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = bH - 2
	goto d
ae:
	ai = 128
	goto af
ag:
	am = 1
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(q+al<<(uint(am)%32)+ak<<(uint(am)%32)))))
	aq = bK
	goto ah
q:
	bR = Fn26983(m, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	E = bR
	goto aa
ab:
	dB = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	return base.I32_wrap_i64(dB + base.I64_extend_i32_u(at))
j:
	Fn26986(m, b, o)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if b0 != 0 {
		b1 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		b2 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		G = b2
		au = b1
		goto I
	}
	return -1
J:
	dD = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	bl = dD + base.I64_extend_i32_s(G)
	goto K
L:
	return -1
k:
	aw = Fn26983(m, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aw == -1 {
		goto l
	}
	ax = aw
	goto M
O:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb+int32(uint32(e)>>5)&134217726))))
	t = cc + e&63
	goto c
P:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if cd <= e {
		goto ai
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+22)))
	if cf != 0 {
		goto aj
	}
	az = 2040
ak:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(s+e>>14<<1+az))))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(s+int32(uint32(e)>>8)&62+cg<<1))))
	aB = aA & 65535
	I = int32(uint32(e) >> 4)
	aC = I & 31
	if 0 <= aA {
		goto al
	}
	J = 1
	aE = 2
	aF = s + aB&32767<<(uint(J)%32) + I&24<<(uint(J)%32) + int32(uint32(aC)>>(uint(aE)%32))&6
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	aG = I & 7 << (uint(J) % 32)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(aF+aG)+2)))
	aH = ci<<(uint(aG+aE)%32)&196608 | cj
am:
	t = aH + e&15
	goto c
ai:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	t = ce - 2
	goto c
aj:
	az = 128
	goto ak
al:
	aD = 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(s+aC<<(uint(aD)%32)+aB<<(uint(aD)%32)))))
	aH = ch
	goto am
m:
	co = Fn26983(m, b)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	L = co
	goto Q
R:
	dF = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	return base.I32_wrap_i64(dF + base.I64_extend_i32_u(aK))
w:
	if p == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	N = base.I32_wrap_i64(l)
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu+N<<1))))
	if 56319 < uint32(cv) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = N
	O = N
	aL = n
an:
	if O <= aL {
		goto ao
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+40))
	dI = m.T0[cB].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	bm = dI
ap:
	if bm == 0 {
		goto aq
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if P <= 0 {
		goto s
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(cD+P<<1-2))))
	if 55295 < uint32(aM) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = P - 1
	aO = aM
ar:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aO
	aP = cF
as:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	j = *(*int32)(unsafe.Add(a, uint32(cG)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(f) <= 65535 {
		goto at
	}
	if uint32(f) <= 1114111 {
		goto au
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v = cR - 1
e:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(v+cH))))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+aP+cS<<1)+26)))
	if aZ == 0 {
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if S <= 0 {
		goto u
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(cU+S<<1-2))))
	if 55295 < uint32(a0) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = S - 1
	T = a0
av:
	if T != -1 {
		f = T
		aP = aZ * cT
		goto as
	}
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if a1 <= cX {
		goto aw
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+40))
	dK = m.T0[cZ].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	return base.I32_wrap_i64(dK)
r:
	Fn26986(m, b, o)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if cx != 0 {
		cy = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		cz = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		O = cz
		aL = cy
		goto an
	}
	return -1
ao:
	dH = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	bm = dH + base.I64_extend_i32_s(O)
	goto ap
aq:
	return -1
s:
	aN = Fn26983(m, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if aN == -1 {
		goto t
	}
	aO = aN
	goto ar
at:
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI+int32(uint32(f)>>5)&134217726))))
	v = cJ + f&63
	goto e
au:
	cK = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if cK <= f {
		goto ax
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+22)))
	if cM != 0 {
		goto ay
	}
	aQ = 2040
az:
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(u+f>>14<<1+aQ))))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(u+int32(uint32(f)>>8)&62+cN<<1))))
	aS = aR & 65535
	Q = int32(uint32(f) >> 4)
	aT = Q & 31
	if 0 <= aR {
		goto aA
	}
	R = 1
	aV = 2
	aW = u + aS&32767<<(uint(R)%32) + Q&24<<(uint(R)%32) + int32(uint32(aT)>>(uint(aV)%32))&6
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	aX = Q & 7 << (uint(R) % 32)
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(aW+aX)+2)))
	aY = cP<<(uint(aX+aV)%32)&196608 | cQ
aB:
	v = aY + f&15
	goto e
ax:
	cL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v = cL - 2
	goto e
ay:
	aQ = 128
	goto az
aA:
	aU = 1
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(u+aT<<(uint(aU)%32)+aS<<(uint(aU)%32)))))
	aY = cO
	goto aB
u:
	cV = Fn26983(m, b)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	T = cV
	goto av
aw:
	dJ = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	return base.I32_wrap_i64(dJ + base.I64_extend_i32_u(a1))
f:
	Fn26986(m, b, o)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if c4 != 0 {
		c5 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		c6 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		V = c6
		a2 = c5
		goto x
	}
	return -1
y:
	dL = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	bn = dL + base.I64_extend_i32_s(V)
	goto z
A:
	return -1
g:
	a4 = Fn26983(m, b)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if a4 == -1 {
		goto h
	}
	a5 = a4
	goto B
D:
	df = *(*int32)(unsafe.Add(a, uint32(k)))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(df+int32(uint32(g)>>5)&134217726))))
	x = dg + g&63
	goto b
E:
	dh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if dh <= g {
		goto aC
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+22)))
	if dj != 0 {
		goto aD
	}
	a7 = 2040
aE:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(w+g>>14<<1+a7))))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(w+int32(uint32(g)>>8)&62+dk<<1))))
	a9 = a8 & 65535
	X = int32(uint32(g) >> 4)
	ba = X & 31
	if 0 <= a8 {
		goto aF
	}
	Y = 1
	bc = 2
	bd = w + a9&32767<<(uint(Y)%32) + X&24<<(uint(Y)%32) + int32(uint32(ba)>>(uint(bc)%32))&6
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	be = X & 7 << (uint(Y) % 32)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(bd+be)+2)))
	bf = dm<<(uint(be+bc)%32)&196608 | dn
aG:
	x = bf + g&15
	goto b
aC:
	di = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = di - 2
	goto b
aD:
	a7 = 128
	goto aE
aF:
	bb = 1
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(w+ba<<(uint(bb)%32)+a9<<(uint(bb)%32)))))
	bf = dl
	goto aG
i:
	ds = Fn26983(m, b)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aa = ds
	goto F
G:
	dN = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	return base.I32_wrap_i64(dN + base.I64_extend_i32_u(bj))
}
func Fn26081(m *base.Module, l0 int32) {
	a := m.M
	var j, bM, bN, bO, bP, d, r, b, ai, aj, ak, K, z, al, am, an int32
	var L, N, O, ao, ap, aq, ar, as, P, at, au, av, aw, ax, A, bQ int32
	var Q, ay, bR, e, bS, bT, az, s, R, c, aA, aB, aC, aD, B, S int32
	var C, T, f, aE, bU, aF, U, t, aG, V, aH, W, aI, aJ, aK, u int32
	var D, E, F, X, aL, aM, Y, aN, aO, aP, aQ, v, aR, bV, bW, g int32
	var aS, aT, aU, Z, aV, h, w, aW, aX, bX, bY, aa, k, bZ, b0, aY int32
	var l, ab, n, o, ac, aZ, b1, b2, a0, a1, a2, a3, a4, a5, b3, b4 int32
	var ad, p, q, ae, a6, b5, b6, a7, a8, a9, G, i, ba, bb, bc, b7 int32
	var bd, b8, be, bf, bg, bh, b9, bi, ca, af, ag, bj, bk, H, bl, cb int32
	var cc, bm, bn, bo, cd, bp, bq, br, ce, I, bs, x, bt, bu, cf, bv int32
	var bw, bx, by, bz, cg, ch, bA, ci, bB, ah, J, bC, bD, bE, cj, y int32
	var bF, bG, ck, bH, bI, bJ, bK, cl, bL int32
	var cm, cn, co, cp int64
	j = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if bM < j {
		goto m
	}
n:
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if bN != 2 {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if b <= 0 {
		Q = j
		goto a
	}
	ai = b & 3
	if uint32(b) < 4 {
		goto p
	}
	aj = j
	ak = 254
	K = j
q:
	z = K + d
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	N = aj + base.B2i32(al != ak&255) + base.B2i32(am != al) + base.B2i32(an != am) + base.B2i32(L != an)
	O = K + 4
	if b&2147483644 != O {
		aj = N
		ak = L
		K = O
		goto q
	}
	if ai == 0 {
		A = N
		goto r
	}
	ao = N
	ap = L
	aq = O
s:
	ar = ao
	as = ap
	P = aq + d
	at = ai
t:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	av = ar + base.B2i32(as&255 != au)
	aw = 1
	ax = at - aw
	if ax != 0 {
		ar = av
		as = au
		P = P + aw
		at = ax
		goto t
	}
	A = av
r:
	if A != 1 {
		Q = A
		goto a
	}
	if b != r {
		Q = A
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l0 + 228
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = bQ << 31
b:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if 0 < bp {
		goto u
	}
v:
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if ci <= 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bB <= 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = ah
w:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bC&65532 == 8204 {
		goto g
	}
	switch bC&65535 - 8234 {
	case 0, 1, 2, 3, 4, 60, 61, 62, 63:
		goto g
	default:
	}
x:
	bL = J + 2
	if uint32(bL) < uint32(ah+bB<<1) {
		J = bL
		goto w
	}
c:
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l0 + 228
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = bP << 31
	goto b
a:
	ay = l0 + 60
	bR = int32(*(*int8)(unsafe.Add(a, uint32(l0)+69)))
	e = Q + base.B2i32(b < r)
	bS = Fn26065(m, ay, l0+36, bR, e*12)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto y
	}
	if bS == 0 {
		goto c
	}
	az = 126
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(az) <= uint32(s) {
		goto z
	}
	R = s
A:
	c = *(*int32)(unsafe.Add(a, uint32(ay)))
	if b < 2 {
		goto B
	}
	aB = 0
	aC = s
	aD = 1
	B = aB
	S = s
	C = aB
	T = R
C:
	f = aD
D:
	aE = f + d
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bU != aC&255 {
		goto E
	}
	aF = f + 1
	if aF < b {
		f = aF
		goto D
	}
	u = C
	D = B
	E = S
	F = T
h:
	X = c + D*12
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = u
	aL = u + 1
	if aL < b {
		goto F
	}
	aM = aL
G:
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aM - u
	Y = D + 1
	if b < r {
		goto H
	}
	v = F
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = c
	aR = 255
	if uint32(E&aR) <= uint32((v|1)&aR) {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = e - base.B2i32(bV < bW)
	aS = E - 1
	aT = 255
	if uint32(aS&aT) <= uint32(v&aT) {
		goto i
	}
	if g <= 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = aS
J:
	aV = Z & 255
	h = 0
j:
	w = h + 1
	aW = h * 12
	aX = c + aW
	bX = *(*int32)(unsafe.Add(a, uint32(aX)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aU+bX))))
	if uint32(aV) <= uint32(bY) {
		goto K
	}
	if w < g {
		h = w
		goto j
	}
k:
	a4 = Z - 1
	a5 = 255
	if uint32(v&a5) < uint32(a4&a5) {
		Z = a4
		goto J
	}
i:
	if v&1 == 0 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = g - base.B2i32(b3 == b4)
	if ad <= 0 {
		goto d
	}
	p = c + ad*12
	q = c
	ae = 1
	a6 = ad
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b6
	co = *(*int64)(unsafe.Add(a, uint32(q)))
	cp = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(q))) = cp
	*(*int64)(unsafe.Add(a, uint32(p))) = co
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b5
	a7 = 12
	a8 = 1
	a9 = a6 - a8
	if ae < a9 {
		p = p - a7
		q = q + a7
		ae = ae + a8
		a6 = a9
		goto L
	}
d:
	if e == 0 {
		goto l
	}
	G = 0
	if e != 1 {
		goto M
	}
	bj = G
	bk = G
N:
	H = c + bk*12
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d+bl))))
	cc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cc + bj
	*(*int32)(unsafe.Add(a, uint32(H))) = bl | cb<<31
l:
	if uint32(e) <= uint32(Y) {
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	if bm&1 != 0 {
		goto O
	}
	bn = Y
P:
	bo = c + bn*12
	cd = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cd | bm<<31
	goto b
p:
	ao = j
	ap = 254
	aq = j
	goto s
y:
	return
z:
	R = az
	goto A
B:
	aA = 0
	u = aA
	D = aA
	E = s
	F = R
	goto h
Q:
	u = f
	D = aJ
	E = V
	F = W
	goto h
E:
	U = c + B*12
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = f - C
	*(*int32)(unsafe.Add(a, uint32(U))) = C
	t = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aG = S & 255
	if uint32(aG) < uint32(t) {
		goto R
	}
	V = aG
S:
	aH = T & 255
	if uint32(t) < uint32(aH) {
		goto T
	}
	W = aH
U:
	aI = 1
	aJ = B + aI
	aK = f + aI
	if aK < b {
		aC = t
		aD = aK
		B = aJ
		S = V
		C = f
		T = W
		goto C
	}
	goto Q
R:
	V = t
	goto S
T:
	W = t
	goto U
F:
	aM = b
	goto G
H:
	aN = c + Y*12
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = r - b
	*(*int32)(unsafe.Add(a, uint32(aN))) = b
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+93)))
	aP = F & 255
	if uint32(aO) < uint32(aP) {
		goto V
	}
	aQ = aP
W:
	v = aQ
	goto I
V:
	aQ = aO
	goto W
e:
	if h < l {
		goto X
	}
Y:
	if g == ab {
		goto k
	}
	a3 = l + 2
	if a3 < g {
		h = a3
		goto j
	}
	goto k
Z:
	aa = aW + (c + 12)
	k = h
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aU+bZ))))
	if uint32(aV) <= uint32(b0) {
		goto ab
	}
	l = k
	ab = k + 1
	goto e
K:
	if g <= w {
		l = h
		ab = w
		goto e
	}
	goto Z
ac:
	l = aY
	ab = k + 2
	goto e
ab:
	aY = k + 1
	if k+2 < g {
		aa = aa + 12
		k = aY
		goto aa
	}
	goto ac
X:
	n = aX
	o = c + l*12
	ac = w
	aZ = l
ad:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b2
	cm = *(*int64)(unsafe.Add(a, uint32(n)))
	cn = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(n))) = cn
	*(*int64)(unsafe.Add(a, uint32(o))) = cm
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b1
	a0 = 12
	a1 = 1
	a2 = aZ - a1
	if ac < a2 {
		n = n + a0
		o = o - a0
		ac = ac + a1
		aZ = a2
		goto ad
	}
	goto Y
M:
	i = c
	ba = G
	bb = G
ae:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bc))))
	bd = i + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = b8 + ba
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = 31
	*(*int32)(unsafe.Add(a, uint32(i))) = bc | b7<<(uint(bf)%32)
	bg = i + 12
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bh))))
	bi = i + 16
	ca = *(*int32)(unsafe.Add(a, uint32(bi)))
	af = ca + be
	*(*int32)(unsafe.Add(a, uint32(bi))) = af
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh | b9<<(uint(bf)%32)
	ag = bb + 2
	if e&-2 != ag {
		i = i + 24
		ba = af
		bb = ag
		goto ae
	}
	if e&1 == 0 {
		goto l
	}
	bj = af
	bk = ag
	goto N
O:
	bn = 0
	goto P
u:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if bq <= 0 {
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	I = br
af:
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	x = ce
	bt = bq
	bu = 0
ag:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	bv = cf & 2147483647
	bw = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if base.B2i32(bv <= bs)&base.B2i32(bs < bw-bu+bv) == 0 {
		goto ah
	}
	by = 8
	bz = x + by
	cg = *(*int32)(unsafe.Add(a, uint32(bz)))
	ch = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cg | ch
	bA = I + by
	if uint32(bA) < uint32(br+bp<<3) {
		I = bA
		goto af
	}
	goto v
ah:
	bx = bt - 1
	if bx != 0 {
		x = x + 12
		bt = bx
		bu = bw
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if bD <= 0 {
		goto f
	}
	bE = (J - ah) >> 1
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	y = cj
	bF = bD
	bG = 0
ai:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	bH = ck & 2147483647
	bI = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if base.B2i32(bH <= bE)&base.B2i32(bE < bI-bG+bH) != 0 {
		bK = y + 8
		cl = *(*int32)(unsafe.Add(a, uint32(bK)))
		*(*int32)(unsafe.Add(a, uint32(bK))) = cl - 1
		goto x
	}
	bJ = bF - 1
	if bJ != 0 {
		y = y + 12
		bF = bJ
		bG = bI
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
