//go:build !arm64 && !amd64

package p97

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p96"
	"unsafe"
)

func Fn609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var z, o, p, A, B, b, q, C, aa, c, ab, l, ac, ad, D, ae int32
	var af, t, E, ag, F, ah, G, ai, f, aj, ak, H, I, J, i, K int32
	var al, L, u, v, e, w, x, N, O, d, am, n, an, ao, P, ap int32
	var aq, y, Q, R, ar, S, as, T, U, at, g, au, av, aw, ax, V int32
	var ay, r, az, aA, W, h, j, s, X, Y, k, aB, Z int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = z + 1
	if l3 != 125 {
		b = o
		goto d
	}
	if uint32(l1) <= uint32(o) {
		b = o
		goto d
	}
	p = o
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if base.B2i32(A != 32)&base.B2i32(A != 9) != 0 {
		b = p
		goto d
	}
	B = p + 1
	if B != l1 {
		p = B
		goto j
	}
	b = l1
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32(l1) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = b
	aa = *(*int32)(unsafe.Add(a, uint32(l8)+28))
	*(*int32)(unsafe.Add(a, uint32(l4))) = b - aa
	if l2 == 0 {
		goto f
	}
	if q == 42 {
		goto f
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(c) < 192 {
		f = c
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	l = ab & 63
	if c&32 == 0 {
		goto l
	}
	if c&16 == 0 {
		goto m
	}
	if c&8 == 0 {
		goto n
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	t = 63
	E = af & t
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	F = ag & t
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	G = ah & t
	if c&4 == 0 {
		goto o
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	f = ai&63 | (c<<30&1073741824 | l<<24 | G<<18 | F<<12 | E<<6)
a:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(f)>>6)&33554430)+uint32(_consts[0]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<8+9813936+f&127<<1))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ak*12)+uint32(_consts[1]))))
	if H != 13 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 0
k:
	if q != 42 {
		goto q
	}
	C = 160
r:
	*(*int32)(unsafe.Add(a, uint32(l7))) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 0
q:
	C = 162
	goto r
b:
	j = h + b
	if 129 <= h {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	if q != 42 {
		goto t
	}
	Z = j
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Z
	return 1
v:
	h = N + i
	goto b
f:
	if q == 42 {
		goto g
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 9 < uint32((ax-48)&255) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 144
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 0
l:
	f = c<<6&1984 | l
	goto a
m:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	f = ac&63 | (c<<12&61440 | l<<6)
	goto a
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	D = 63
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	f = ad&D | (c<<18&1835008 | l<<12 | ae&D<<6)
	goto a
o:
	f = c<<24&50331648 | l<<18 | G<<12 | F<<6 | E
	goto a
p:
	I = H
	J = f
	i = 0
w:
	K = I & 255
	if K == 13 {
		goto h
	}
	if J == 95 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[2])))
	if al != 1 {
		h = i
		goto b
	}
h:
	L = i + 1
	if uint32(l1) <= uint32(b+L) {
		h = L
		goto b
	}
	u = 1
	v = b
x:
	e = v + i
	w = int32(*(*int8)(unsafe.Add(a, uint32(e+1))))
	if w < -64 {
		goto y
	}
	d = w & 255
	if uint32(w) < 4294967232 {
		g = d
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	n = am & 63
	if d&32 == 0 {
		g = d<<6&1984 | n
		goto c
	}
	if d&16 == 0 {
		goto z
	}
	if d&8 == 0 {
		goto A
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	y = 63
	Q = aq & y
	R = 4
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e+R))))
	S = ar & y
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	T = as & y
	if d&R == 0 {
		g = d<<24&50331648 | n<<18 | T<<12 | S<<6 | Q
		goto c
	}
	U = 6
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e+U))))
	g = at&63 | (d<<30&1073741824 | n<<24 | T<<18 | S<<12 | Q<<(uint(U)%32))
c:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&33554430)+uint32(_consts[0]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<8+9813936+g&127<<1))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av*12)+uint32(_consts[1]))))
	I = aw
	J = g
	i = u + i
	goto w
y:
	x = 1
	N = u + x
	O = v + x
	if uint32(O+i+x) < uint32(l1) {
		u = N
		v = O
		goto x
	}
	goto v
z:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	g = an&63 | (d<<12&61440 | n<<6)
	goto c
A:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	P = 63
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	g = ao&P | (d<<18&1835008 | n<<12 | ap&P<<6)
	goto c
g:
	V = l1 - b
	ay = *(*int32)(unsafe.Add(a, uint32(l8)+16))
	r = 0
B:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r+b))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ay+az))))
	if aA&16 == 0 {
		h = r
		goto b
	}
	W = r + 1
	if V != W {
		r = W
		goto B
	}
	h = V
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 148
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	return 0
t:
	if h == 0 {
		goto C
	}
	if l3 != 125 {
		k = j
		goto e
	}
	if uint32(l1) <= uint32(j) {
		k = j
		goto e
	}
	s = j
D:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(X != 32)&base.B2i32(X != 9) != 0 {
		k = s
		goto e
	}
	Y = s + 1
	if uint32(Y) < uint32(l1) {
		s = Y
		goto D
	}
	k = l1
e:
	if uint32(k) < uint32(l1) {
		goto E
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 142
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return 0
C:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 162
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	return 0
F:
	Z = k + 1
	goto u
E:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l3 == aB {
		goto F
	}
	goto i
	goto i
}
func Fn1992(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, a5, b, a6, a7, ab, ac, a8, a9, ba, bb, bc, c, bd, be, bf int32
	var bg, bh, ad, bi, bj, bk, bl, bm, ae, bn, bo, bp, bq, br, bs, bt int32
	var af, bu, bv, bw, bx, p, ag, ah, ai, g, u, aj, ak, al, am, an int32
	var v, w, x, q, y, ao, ap, z, A, aq, ar, B, as, at, au, av int32
	var aw, ax, C, by, ay, bz, bA, e, f, az, aA, bB, bC, aB, D, E int32
	var F, G, aC, aD, r, H, I, aE, aF, bD, aG, aH, J, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, aI, K, L, aJ, N, h, i, s, j, aK, aL int32
	var k, bM, aM, O, l, P, bN, bO, bP, Q, aN, bQ, bR, bS, R, aO int32
	var S, T, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, aP, n, aQ int32
	var U, aR, aS, aT, aU, b4, V, aV, aW, aX, aY, b5, b6, b7, b8, aZ int32
	var a0, b9, W, X, ca, cb, Y, o, t, a1, a2, a3, a4, cc, Z, aa int32
	_ = bG
	d = 0
	a5 = m.G0
	b = a5 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	a6 = Fn1993(m, l0, b+44, b+40, b+28, b+24, b+20, b+36, b+32, b+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		Z = b
		aa = d
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(a8-3) <= 1 {
		goto k
	}
	bb = Fn2111(m, ac, ab)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c = bb
l:
	if c != 0 {
		goto m
	}
n:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a2 = bh
	a3 = b
	a4 = 0
o:
	Fn9443(m, a2)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Z = a3
	aa = a4
f:
	m.G0 = Z + 48
	return aa
a:
	return 0
p:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bk = Fn2089(m, bi, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bo = Fn2089(m, ae, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bs = Fn2089(m, bq, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto b
	}
	if ad != 0 {
		goto q
	}
	af = 1
r:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bv = Fn2089(m, af, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch bx - 2 {
	case 0, 2:
		goto s
	default:
		e = d
		f = d
		az = d
	}
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if 0 < aA {
		goto u
	}
v:
	if e != 0 {
		goto w
	}
g:
	if f == 0 {
		o = b
		t = c
		goto h
	}
	Fn9443(m, f)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	o = b
	t = c
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a1 == 0 {
		Z = o
		aa = t
		goto f
	}
	a2 = a1
	a3 = o
	a4 = t
	goto o
k:
	a9 = Fn2112(m, ac, ab)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = a9
	goto l
m:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	be = Fn1986(m, l0, c, base.B2i32(bd == 2))
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto p
	}
	Fn2113(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto n
c:
	o = Y
	t = 0
	goto h
b:
	Fn2113(m, c)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Y = b
	goto c
q:
	af = 4
	goto r
i:
	if X == 0 {
		Y = W
		goto c
	}
	Fn9443(m, X)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Y = W
	goto c
j:
	Fn9443(m, aZ)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	W = b
	X = a0
	goto i
s:
	p = ae * bm
	if 0 < p {
		goto x
	}
	au = 1
y:
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ad != 0 {
		goto z
	}
	aw = 0
A:
	ax = av << (uint(aw) % 32) * av
	C = Fn9503(m, ax, 1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	ay = Fn9503(m, au, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if ay != 0 {
		e = C
		f = ay
		az = ax
		goto t
	}
	Fn2113(m, c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aZ = C
	a0 = 0
	goto j
x:
	ag = p & 3
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = 0
	if 4 <= uint32(p) {
		goto B
	}
	ao = ai
	ap = d
C:
	z = ap<<3 + ah + 4
	A = ao
	aq = ag
D:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if A < ar {
		goto E
	}
	B = A
F:
	as = aq - 1
	if as != 0 {
		z = z + 8
		A = B
		aq = as
		goto D
	}
	at = B
G:
	au = at + 1
	goto y
B:
	g = ah + 28
	u = ai
	aj = d
H:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g-8)))
	am = *(*int32)(unsafe.Add(a, uint32(g-16)))
	an = *(*int32)(unsafe.Add(a, uint32(g-24)))
	if u < an {
		goto I
	}
	v = u
J:
	if v < am {
		goto K
	}
	w = v
L:
	if w < al {
		goto M
	}
	x = w
N:
	if x < ak {
		goto O
	}
	q = x
P:
	y = aj + 4
	if p&2147483644 != y {
		g = g + 32
		u = q
		aj = y
		goto H
	}
	if ag == 0 {
		at = q
		goto G
	}
	ao = q
	ap = y
	goto C
I:
	v = an
	goto J
K:
	w = am
	goto L
M:
	x = al
	goto N
O:
	q = ak
	goto P
E:
	B = ar
	goto F
z:
	aw = 2
	goto A
d:
	Fn2113(m, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if e == 0 {
		W = b
		X = f
		goto i
	}
	aZ = e
	a0 = f
	goto j
Q:
	Fn2108(m, 9319410, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto d
u:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = aA
	D = 0
	E = bB
	F = d
	G = d
R:
	if 0 < E {
		goto S
	}
	V = aB
	aV = D
	aW = E
	aX = F
T:
	aY = G + 1
	if aY < V {
		aB = V
		D = aV
		E = aW
		F = aX
		G = aY
		goto R
	}
	goto v
S:
	aC = 0
	aD = D
	r = aC
	H = aC
	I = F
U:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch bD - 2 {
	case 0, 2:
		goto V
	default:
		K = aD
	}
W:
	L = aE * G
	aJ = aE + L
	if aJ < aF {
		goto X
	}
	N = aF
Y:
	if L < N {
		goto Z
	}
	U = K
aa:
	aR = 1
	aS = I + aR
	aT = H + aR
	aU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aT < aU {
		aD = U
		r = r + 4
		H = aT
		I = aS
		goto U
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = b4
	aV = U
	aW = aU
	aX = aS
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	aG = bC + I<<3
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	J = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bE = Fn2060(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != aH {
		goto ab
	}
ac:
	bI = Fn2058(m, f, J, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == J {
		goto ad
	}
	aI = 1
ae:
	if aI != 0 {
		goto d
	}
	K = 0
	goto W
ab:
	bG = Fn2059(m, l0, aH)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto ac
ad:
	bK = Fn13372(m, e, b+12, f, J)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aI = bK
	goto ae
X:
	N = aJ
	goto Y
Z:
	h = K
	i = L
af:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = s * H
	aK = j + s
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK < aL {
		goto ag
	}
	k = aL
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch bM - 2 {
	case 0, 2:
		goto ai
	default:
	}
	if k <= j {
		n = h
		goto e
	}
	S = s * r
	T = j
aj:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if bT != 0 {
		goto ak
	}
	bZ = Fn2052(m, b+8, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto Q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+i<<2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*uint8)(unsafe.Add(a, uint32(b2+T))) = uint8(b3)
al:
	aP = T + 1
	if aP < k {
		S = S + 4
		T = aP
		goto aj
	}
	n = h
e:
	aQ = i + 1
	if aQ < N {
		h = n
		i = aQ
		goto af
	}
	U = n
	goto aa
ag:
	k = aK
	goto ah
ai:
	if k <= j {
		n = h
		goto e
	}
	aM = i << 2
	O = s * r
	l = h
	P = j
am:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if bN != 0 {
		goto an
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+aM)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l+e))))
	*(*uint8)(unsafe.Add(a, uint32(bR+P))) = uint8(bS)
	R = l + 1
ao:
	aO = P + 1
	if aO < k {
		O = O + 4
		l = R
		P = aO
		goto am
	}
	n = R
	goto e
an:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+aM)))
	Q = *(*int32)(unsafe.Add(a, uint32(l+e)))
	aN = 8
	*(*int32)(unsafe.Add(a, uint32(bP+O))) = int32(uint32((Q^base.I32_rotr(Q, int32(16)))&-16711936)>>(uint(aN)%32)) ^ base.I32_rotr(Q, aN)
	R = l + 4
	goto ao
ak:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+i<<2)))
	bW = Fn2055(m, bV+S, l0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW != 0 {
		goto al
	}
	Fn2108(m, 9319410, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto d
w:
	Fn9443(m, e)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn2138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var V, bg, D, W, X, ay, az, aA, aB, aC, g, Y, p, aD, h, Z int32
	var q, aE, E, F, i, bh, aF, aG, aH, aI, bi, aJ, G, H, aa, r int32
	var I, bj, bk, aK, bl, bm, bn, bo, bp, bq, br, bs, bt, c, aL, bu int32
	var bv, aM, ab, bw, bx, by, ac, aN, aO, aP, J, K, s, ad, L, bz int32
	var bA, aQ, bB, bC, bD, bE, bF, bG, bH, bI, bJ, d, bK, N, bL, bM int32
	var bN, bO, aR, aS, aT, j, ae, af, ag, t, O, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b, b0, b1, ah, ai, aj, ak, al, aU, b2 int32
	var u, aV, e, k, P, Q, v, b3, b4, b5, aW, b6, aX, b7, aY, b8 int32
	var aZ, am, l, w, R, a0, an, x, a1, ao, y, a2, a3, ap, aq, ar int32
	var as, a4, b9, z, a5, f, n, S, T, A, ca, cb, cc, a6, cd, a7 int32
	var ce, a8, cf, a9, at, o, B, U, ba, au, C, bb, av, aw, ax, bc int32
	var bd, be, bf int32
	V = 0
	bg = m.G0
	D = bg - 1024
	m.G0 = D
	if l6 <= V {
		goto a
	}
	if l7 <= 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W <= l2 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if X <= l3 {
		goto a
	}
	ay = 0
	az = l2 + l6
	if (base.B2i32(l2 <= ay)|base.B2i32(uint32(l6) <= uint32(l2^2147483647)))&base.B2i32(az <= ay) != 0 {
		goto a
	}
	aA = 0
	aB = l3 + l7
	if (base.B2i32(l3 <= aA)|base.B2i32(uint32(l7) <= uint32(l3^2147483647)))&base.B2i32(aB <= aA) != 0 {
		goto a
	}
	aC = 0
	if aC < l2 {
		goto l
	}
	g = aC
m:
	if l2 < 0 {
		goto n
	}
	Y = l6
o:
	if W < Y+g {
		goto p
	}
	p = Y
q:
	if p <= 0 {
		goto a
	}
	aD = 0
	if aD < l3 {
		goto r
	}
	h = aD
s:
	if l3 < 0 {
		goto t
	}
	Z = l7
u:
	if X < Z+h {
		goto v
	}
	q = Z
w:
	if q <= 0 {
		goto a
	}
	aE = 31
	E = l5 - l3&(l3>>(uint(aE)%32))
	F = l2 & (l2 >> (uint(aE) % 32))
	i = l4 - F
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	if bh != 0 {
		goto x
	}
	base.MemoryFill(m, D, int32(255), int32(1024))
	aT = 2
	j = E
	ae = h
y:
	af = l4<<(uint(aT)%32) - F<<(uint(aT)%32)
	ag = g
	t = i
z:
	O = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[5])))
	if j < bP {
		b = O
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[6])))
	if bQ < j {
		b = O
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[7])))
	if t < bR {
		b = O
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[8])))
	if bS < t {
		b = O
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	if bT != 0 {
		goto A
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+j<<2)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+t))))
	b = bZ
b:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[9])))
	if b != b0 {
		goto B
	}
C:
	bc = 1
	bd = t + bc
	if bd < p+i {
		af = af + 4
		ag = ag + bc
		t = bd
		goto z
	}
	be = 1
	bf = j + be
	if bf < E+q {
		j = bf
		ae = ae + be
		goto y
	}
a:
	m.G0 = D + 1024
	return
l:
	g = l2
	goto m
n:
	Y = az
	goto o
p:
	p = W - g
	goto q
r:
	h = l3
	goto s
t:
	Z = aB
	goto u
v:
	q = X - h
	goto w
x:
	aF = l1 + 2064
	aG = l1 + 1040
	aH = l1 + 16
	aI = l1 + 6200
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	if bi != 0 {
		goto D
	}
	aP = 2
	J = V
E:
	K = E + J
	s = 0
	ad = l4<<(uint(aP)%32) - F<<(uint(aP)%32)
F:
	L = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[5])))
	if K < bz {
		d = L
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[6])))
	if bA < K {
		d = L
		goto c
	}
	aQ = s + i
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[7])))
	if aQ < bB {
		d = L
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[8])))
	if bC < aQ {
		d = L
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	if bD != 0 {
		goto G
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+K<<2)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI+i+s))))
	d = bJ
c:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[9])))
	if bK != d {
		goto H
	}
I:
	aR = s + 1
	if aR < p {
		s = aR
		ad = ad + 4
		goto F
	}
	aS = J + 1
	if aS < q {
		J = aS
		goto E
	}
	goto a
D:
	aJ = 2
	G = V
J:
	H = E + G
	aa = l4<<(uint(aJ)%32) - F<<(uint(aJ)%32)
	r = 0
K:
	I = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[5])))
	if H < bj {
		c = I
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[6])))
	if bk < H {
		c = I
		goto d
	}
	aK = r + i
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[7])))
	if aK < bl {
		c = I
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[8])))
	if bm < aK {
		c = I
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	if bn != 0 {
		goto L
	}
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+H<<2)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+i+r))))
	c = bt
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[9])))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	if bu == 0 {
		goto M
	}
	ac = c
N:
	if ac != aL {
		goto O
	}
P:
	aN = r + 1
	if aN < p {
		aa = aa + 4
		r = aN
		goto K
	}
	aO = G + 1
	if aO < q {
		G = aO
		goto J
	}
	goto a
L:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[4])))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+H<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+aa)))
	c = bq
	goto d
M:
	if c != aL {
		goto Q
	}
	aM = 2130706432
R:
	ab = c << 2
	bw = *(*int32)(unsafe.Add(a, uint32(aH+ab)))
	bx = *(*int32)(unsafe.Add(a, uint32(ab+aG)))
	by = *(*int32)(unsafe.Add(a, uint32(ab+aF)))
	ac = aM + bw<<16 + bx<<8 + by
	goto N
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(aI+c<<2)))
	aM = bv << 24
	goto R
O:
	Fn2120(m, l0, r+g, G+h, ac)
	a = m.M
	goto P
G:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[4])))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+K<<2)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+ad)))
	d = bG
	goto c
H:
	N = d << 2
	bL = *(*int32)(unsafe.Add(a, uint32(aH+N)))
	bM = *(*int32)(unsafe.Add(a, uint32(N+aI)))
	bN = *(*int32)(unsafe.Add(a, uint32(N+aG)))
	bO = *(*int32)(unsafe.Add(a, uint32(N+aF)))
	Fn2120(m, l0, s+g, J+h, bL<<16+bM<<24+bN<<8+bO)
	a = m.M
	goto I
A:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[4])))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+j<<2)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+af)))
	b = bW
	goto b
B:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[3])))
	if b1 != 0 {
		goto S
	}
	y = b << 2
	a2 = D + y
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 != -1 {
		ax = a3
		goto g
	}
	if l0 != l1 {
		goto T
	}
	aw = b
U:
	*(*int32)(unsafe.Add(a, uint32(a2))) = aw
	ax = aw
g:
	Fn2120(m, l0, ag, ae, ax)
	a = m.M
	goto C
S:
	ah = 255
	ai = int32(uint32(b)>>16) & ah
	aj = int32(uint32(b)>>8) & ah
	ak = b & ah
	al = int32(uint32(b)>>24) & 127
	aU = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	if b2 == aU {
		goto V
	}
	ao = aj<<8 + ai<<16 + ak + al<<24
h:
	ax = ao
	goto g
V:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < u {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + 1
	an = u
Y:
	x = l0 + an<<2
	*(*int32)(unsafe.Add(a, uint32(x+1040))) = aj
	*(*int32)(unsafe.Add(a, uint32(x+16))) = ai
	*(*int32)(unsafe.Add(a, uint32(x+2064))) = ak
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))) = al
	*(*int32)(unsafe.Add(a, uint32(x+3088))) = 0
	ao = an
	goto h
i:
	ao = a1
	goto h
W:
	aV = -1
	e = l0 + 6200
	k = aU
	P = aV
	Q = aV
	v = 260100
Z:
	b3 = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if b3 != 0 {
		goto aa
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if k == b4 {
		l = P
		w = Q
		R = v
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	aW = b5 - aj
	b6 = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	aX = b6 - ai
	b7 = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	aY = b7 - ak
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	aZ = b8 - al
	am = aW*aW + aX*aX + aY*aY + aZ*aZ
	if v <= am {
		l = P
		w = Q
		R = v
		goto e
	}
	if am != 0 {
		l = P
		w = k
		R = am
		goto e
	}
	a1 = k
	goto i
ab:
	if l != -1 {
		an = l
		goto Y
	}
	if u == 256 {
		a1 = w
		goto i
	}
	goto X
e:
	a0 = k + 1
	if u != a0 {
		e = e + 4
		k = a0
		P = l
		Q = w
		v = R
		goto Z
	}
	goto ab
aa:
	l = k
	w = Q
	R = v
	goto e
T:
	ap = *(*int32)(unsafe.Add(a, uint32(y+(l1+16))))
	aq = *(*int32)(unsafe.Add(a, uint32(y+(l1+1040))))
	ar = *(*int32)(unsafe.Add(a, uint32(y+(l1+2064))))
	as = *(*int32)(unsafe.Add(a, uint32(y+(l1+6200))))
	a4 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[3])))
	if b9 == a4 {
		goto ac
	}
	av = aq<<8 + ap<<16 + ar + as<<24
j:
	aw = av
	goto U
ac:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < z {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z + 1
	au = z
af:
	C = l0 + au<<2
	*(*int32)(unsafe.Add(a, uint32(C+1040))) = aq
	*(*int32)(unsafe.Add(a, uint32(C+16))) = ap
	*(*int32)(unsafe.Add(a, uint32(C+2064))) = ar
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10]))) = as
	*(*int32)(unsafe.Add(a, uint32(C+3088))) = 0
	av = au
	goto j
k:
	av = bb
	goto j
ad:
	a5 = -1
	f = l0 + 6200
	n = a4
	S = a5
	T = a5
	A = 260100
ag:
	ca = *(*int32)(unsafe.Add(a, uint32(f-3112)))
	if ca != 0 {
		goto ah
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if n == cb {
		o = S
		B = T
		U = A
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(f-5160)))
	a6 = cc - aq
	cd = *(*int32)(unsafe.Add(a, uint32(f-6184)))
	a7 = cd - ap
	ce = *(*int32)(unsafe.Add(a, uint32(f-4136)))
	a8 = ce - ar
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = cf - as
	at = a6*a6 + a7*a7 + a8*a8 + a9*a9
	if A <= at {
		o = S
		B = T
		U = A
		goto f
	}
	if at != 0 {
		o = S
		B = n
		U = at
		goto f
	}
	bb = n
	goto k
ai:
	if o != -1 {
		au = o
		goto af
	}
	if z == 256 {
		bb = B
		goto k
	}
	goto ae
f:
	ba = n + 1
	if z != ba {
		f = f + 4
		n = ba
		S = o
		T = B
		A = U
		goto ag
	}
	goto ai
ah:
	o = n
	B = T
	U = A
	goto f
}
func Fn3285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, s, t, E, F, G, ai, f, u, H, aj, c, g, i, j, I int32
	var J, v, K, L, k, ak, N, al, O, P, Q, l, am, an, R, S int32
	var T, U, ao, n, ap, aq, V, W, ar, as, X, w, x, o, p, Y int32
	var at, au, y, Z, aa, e, z, q, r, ab, A, ac, B, ad, ae, af int32
	var ag, av, ah, aw, h, C, D, d, ax int32
	b = l3
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch t {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+2) {
		h = f
		goto b
	}
	if b == 8722 {
		goto q
	}
	u = b
r:
	H = u - 65377
	if uint32(H) <= 62 {
		goto s
	}
	c = u
t:
	g = 0
	if 65510 < uint32(c) {
		d = g
		goto a
	}
	if 13262 <= uint32(c) {
		goto u
	}
	if uint32(c-167) < 939 {
		goto v
	}
	if uint32(c) < 8208 {
		d = g
		goto a
	}
	i = 25424096
	j = -16416
d:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(j+(i+c<<1)))))
	if I == 65535 {
		d = g
		goto a
	}
	J = 2
	if t == J {
		A = f
		ac = J
		B = I
		goto g
	}
	v = 3
	if uint32(f+v) <= uint32(l2) {
		goto w
	}
	h = f
b:
	C = h
	D = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l1))) = C - D
	return -2
a:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax + d
	return -1
g:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + ad
	ae = 94
	af = base.I32_div_u_s(B&65535, ae)
	ag = 33
	av = af + ag
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(av)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ah + ad
	aw = B - af*ae + ag
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aw)
	return base.I32_extend8_s(ac)
x:
	if uint32(l2) < uint32(X+5) {
		goto y
	}
	if c == 8722 {
		goto z
	}
	y = c
A:
	Z = y - 65377
	if 62 < uint32(Z) {
		e = y
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[11])))
	if uint32(aa) <= 65510 {
		e = aa
		goto i
	}
	d = -3
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(p+4) {
		C = p
		D = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	Y = o | 4
	if x == 165 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 2118789147
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = au + 4
	return base.I32_extend8_s(Y)
w:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ar)
	as = int32(*(*uint16)(unsafe.Add(a, _consts[13])))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = X + 3
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	if c != 8254 {
		goto x
	}
	x = c
	o = v
	goto e
C:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(n+4) {
		h = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(ap)
	aq = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aq)
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = V + W
	*(*uint8)(unsafe.Add(a, uint32(V)+3)) = uint8(b)
	return W
D:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + U
	ao = 92
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ao)
	return U
E:
	if b == 92 {
		goto j
	}
	if b == 126 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = P + Q
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(b)
	return Q
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(k+4) {
		h = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 1
	if b == 165 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 2118789147
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = al + O
	return O
G:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + L
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(b)
	return L
l:
	if uint32(b) < 128 {
		goto G
	}
	if b == 165 {
		goto k
	}
	if b == 8254 {
		goto k
	}
	goto c
m:
	d = s
	goto a
n:
	if 27 < uint32(b) {
		goto l
	}
	if int32(1)<<(uint(b)%32)&134266880 == 0 {
		goto l
	}
	goto m
o:
	if int32(1)<<(uint(b)%32)&134266880 != 0 {
		goto H
	}
	E = 0
I:
	if E != 0 {
		goto m
	}
	if uint32(b) < 128 {
		goto E
	}
	if b == 165 {
		goto D
	}
	if b != 8254 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = F + G
	ai = 126
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ai)
	return G
p:
	if uint32(b) < 128 {
		goto C
	}
	if b == 165 {
		x = b
		o = s
		goto e
	}
	if b != 8254 {
		goto c
	}
	x = b
	o = s
	goto e
H:
	E = base.B2i32(uint32(b) <= 27)
	goto I
q:
	u = 65293
	goto r
s:
	aj = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[11])))
	c = aj
	goto t
u:
	if uint32(c) < 19968 {
		d = g
		goto a
	}
	if uint32(c) < 40865 {
		goto J
	}
	if uint32(c) < 63785 {
		d = g
		goto a
	}
	if c == 65510 {
		d = g
		goto a
	}
	i = 25476016
	j = -127570
	goto d
J:
	i = 25434208
	j = -39936
	goto d
v:
	i = 25422208
	j = -334
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1548363803
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak + N
	return N
j:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(l+4) {
		h = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	am = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	*(*uint8)(unsafe.Add(a, uint32(l)+2)) = uint8(am)
	an = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(an)
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + S
	*(*uint8)(unsafe.Add(a, uint32(R)+3)) = uint8(b)
	return S
B:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1548363803
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at + 4
	return base.I32_extend8_s(Y)
y:
	C = w
	D = v
	goto h
i:
	if uint32(e) <= 13261 {
		goto K
	}
	z = -3
	if uint32(e) < 19968 {
		d = z
		goto a
	}
	if uint32(e) < 40865 {
		goto L
	}
	if uint32(e) < 63785 {
		d = z
		goto a
	}
	if e == 65510 {
		d = z
		goto a
	}
	q = 25476016
	r = -127570
f:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(q+e<<1+r))))
	if ab != 65535 {
		A = w
		ac = 5
		B = ab
		goto g
	}
	d = -3
	goto a
z:
	y = 65293
	goto A
K:
	if uint32(e-167) < 939 {
		goto M
	}
	if uint32(e) <= 8207 {
		goto N
	}
	q = 25424096
	r = -16416
	goto f
M:
	q = 25422208
	r = -334
	goto f
N:
	d = -3
	goto a
L:
	q = 25434208
	r = -39936
	goto f
}
func Fn3401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, aA, b, V, W, A, X, Y, i, B, Z, p, aB, aa, aC, ab int32
	var C, aD, q, f, r, j, k, D, ac, s, aE, ad, aF, E, ae, l int32
	var F, af, t, aG, ag, aH, G, ah, ai, u, aj, H, aI, ak, al, am int32
	var I, an, n, J, ao, v, aJ, ap, aK, K, aq, g, aL, d, aM, aN int32
	var ar, aO, aP, aQ, L, aR, aS, aT, as, aU, aV, N, aW, aX, e, aY int32
	var at, O, au, w, aZ, x, a0, a1, a2, a3, y, P, a4, Q, R, av int32
	var S, o, T, aw, z, a5, ax, a6, U, ay, c, a7 int32
	var h int64
	_ = aI
	az = m.G0
	m.G0 = az - 32
	aA = m.G0
	if aA < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch V {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		y = b
		goto c
	case 13:
		goto i
	default:
	}
	if V != 60 {
		y = b
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	X = b + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = X - Y
	if uint32(W) < uint32(A+i) {
		goto j
	}
	ab = Y
	C = A
k:
	if i != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + C
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2544
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = b
	c = X
a:
	a7 = m.G0
	m.G0 = a7 + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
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
f:
	Q = l1
	R = l1
t:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = Q - R
	if uint32(av) < uint32(S+o) {
		goto u
	}
	U = S
	ay = R
v:
	if o != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + U
	c = Q
	goto a
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Q = P
	R = a4
	goto t
c:
	P = y + 1
	if P != l2 {
		b = P
		goto g
	}
	goto y
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b - an
	if uint32(am) < uint32(I+n) {
		goto z
	}
	K = I
	aq = an
A:
	if n != 0 {
		goto B
	}
C:
	g = n + K
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aL == 1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(at) < uint32(g+3) {
		goto E
	}
	x = g
F:
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(a0)
	a1 = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x + 3
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, a2, b, 45)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	y = b
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = b + 1
	if uint32(l2) <= uint32(j) {
		goto G
	}
	l = j - r
	if uint32(q) < uint32(f+l) {
		goto H
	}
	G = f
	ah = r
I:
	if l != 0 {
		goto J
	}
K:
	ai = G + l
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ai
	u = 10
	*(*uint8)(unsafe.Add(a, uint32(ai-1))) = uint8(u)
	aj = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aj
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aI = base.B2i32(H == u)
	if H == u {
		goto L
	}
	ak = j
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ak
	if H == u {
		goto N
	}
	al = b
O:
	y = al
	goto c
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = i + W - B + 4096
	p = Fn3535(m, B, Z)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	if p == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p + Z
	aa = p + (A - B)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = aC
	C = aa
	goto k
b:
	return 0
l:
	base.MemoryCopy(m, C, ab, i)
	goto m
G:
	k = b - r
	if uint32(q) < uint32(f+k) {
		goto P
	}
	E = f
	ae = r
Q:
	if k != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2543
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k + E
	c = j
	goto a
P:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = k + q - D + 4096
	s = Fn3535(m, D, ac)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + ac
	ad = s + (f - D)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ad
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = ad
	ae = aF
	goto Q
R:
	base.MemoryCopy(m, E, ae, k)
	goto S
H:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	af = l + q - F + 4096
	t = Fn3535(m, F, af)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + af
	ag = t + (f - F)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ag
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	G = ag
	ah = aH
	goto I
J:
	base.MemoryCopy(m, G, ah, l)
	goto K
L:
	ak = aj
	goto M
N:
	al = j
	goto O
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ao = n + am - J + 4096
	v = Fn3535(m, J, ao)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ao + v
	ap = v + (I - J)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = ap
	aq = aK
	goto A
B:
	base.MemoryCopy(m, K, aq, n)
	goto C
D:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if aM != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar
	if g == ar {
		e = d
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aO&16 == 0 {
		goto V
	}
	L = d
W:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L)+44)))
	if aR&1 != 0 {
		goto X
	}
	as = L
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, l0, as, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = N
	if N != 0 {
		e = N
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aX != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
T:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	goto U
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aY
	c = l2
	goto a
V:
	Fn3370(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = aQ
	goto W
X:
	Fn3371(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = aT
	goto Y
Z:
	c = l2
	goto a
E:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	au = at - O + 4099
	w = Fn3535(m, O, au)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = au + w
	x = w + (g - O)
	goto F
u:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = o + av - T + 4096
	z = Fn3535(m, T, aw)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	if z == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aw + z
	ax = z + (S - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = ax
	ay = a6
	goto v
w:
	base.MemoryCopy(m, U, ay, o)
	goto x
}
func Fn3411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, aA, b, V, W, A, X, Y, i, B, Z, p, aB, aa, aC, ab int32
	var C, aD, q, f, r, j, k, D, ac, s, aE, ad, aF, E, ae, l int32
	var F, af, t, aG, ag, aH, G, ah, ai, u, aj, H, aI, ak, al, am int32
	var I, an, n, J, ao, v, aJ, ap, aK, K, aq, g, aL, d, aM, aN int32
	var ar, aO, aP, aQ, L, aR, aS, aT, as, aU, aV, N, aW, aX, e, aY int32
	var at, O, au, w, aZ, x, a0, a1, a2, a3, y, P, a4, Q, R, av int32
	var S, o, T, aw, z, a5, ax, a6, U, ay, c, a7 int32
	var h int64
	_ = aI
	az = m.G0
	m.G0 = az - 32
	aA = m.G0
	if aA < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto f
	}
	b = l1
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch V {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		y = b
		goto c
	case 13:
		goto i
	default:
	}
	if V != 60 {
		y = b
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	X = b + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = X - Y
	if uint32(W) < uint32(A+i) {
		goto j
	}
	ab = Y
	C = A
k:
	if i != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + C
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2555
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = b
	c = X
a:
	a7 = m.G0
	m.G0 = a7 + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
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
f:
	Q = l1
	R = l1
t:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = Q - R
	if uint32(av) < uint32(S+o) {
		goto u
	}
	U = S
	ay = R
v:
	if o != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + U
	c = Q
	goto a
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Q = P
	R = a4
	goto t
c:
	P = y + 1
	if P != l2 {
		b = P
		goto g
	}
	goto y
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = b - an
	if uint32(am) < uint32(I+n) {
		goto z
	}
	K = I
	aq = an
A:
	if n != 0 {
		goto B
	}
C:
	g = n + K
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aL == 1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(at) < uint32(g+3) {
		goto E
	}
	x = g
F:
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(a0)
	a1 = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x + 3
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, a2, b, 45)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	y = b
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = b + 1
	if uint32(l2) <= uint32(j) {
		goto G
	}
	l = j - r
	if uint32(q) < uint32(f+l) {
		goto H
	}
	G = f
	ah = r
I:
	if l != 0 {
		goto J
	}
K:
	ai = G + l
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ai
	u = 10
	*(*uint8)(unsafe.Add(a, uint32(ai-1))) = uint8(u)
	aj = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aj
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aI = base.B2i32(H == u)
	if H == u {
		goto L
	}
	ak = j
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ak
	if H == u {
		goto N
	}
	al = b
O:
	y = al
	goto c
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = i + W - B + 4096
	p = Fn3535(m, B, Z)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	if p == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p + Z
	aa = p + (A - B)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = aC
	C = aa
	goto k
b:
	return 0
l:
	base.MemoryCopy(m, C, ab, i)
	goto m
G:
	k = b - r
	if uint32(q) < uint32(f+k) {
		goto P
	}
	E = f
	ae = r
Q:
	if k != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2554
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k + E
	c = j
	goto a
P:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = k + q - D + 4096
	s = Fn3535(m, D, ac)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + ac
	ad = s + (f - D)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ad
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = ad
	ae = aF
	goto Q
R:
	base.MemoryCopy(m, E, ae, k)
	goto S
H:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	af = l + q - F + 4096
	t = Fn3535(m, F, af)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + af
	ag = t + (f - F)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ag
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	G = ag
	ah = aH
	goto I
J:
	base.MemoryCopy(m, G, ah, l)
	goto K
L:
	ak = aj
	goto M
N:
	al = j
	goto O
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ao = n + am - J + 4096
	v = Fn3535(m, J, ao)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ao + v
	ap = v + (I - J)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = ap
	aq = aK
	goto A
B:
	base.MemoryCopy(m, K, aq, n)
	goto C
D:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if aM != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar
	if g == ar {
		e = d
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aO&16 == 0 {
		goto V
	}
	L = d
W:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L)+44)))
	if aR&1 != 0 {
		goto X
	}
	as = L
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, l0, as, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = N
	if N != 0 {
		e = N
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aX != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
T:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	goto U
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aY
	c = l2
	goto a
V:
	Fn3370(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = aQ
	goto W
X:
	Fn3371(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = aT
	goto Y
Z:
	c = l2
	goto a
E:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	au = at - O + 4099
	w = Fn3535(m, O, au)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = au + w
	x = w + (g - O)
	goto F
u:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = o + av - T + 4096
	z = Fn3535(m, T, aw)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = z
	if z == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aw + z
	ax = z + (S - T)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ax
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	U = ax
	ay = a6
	goto v
w:
	base.MemoryCopy(m, U, ay, o)
	goto x
}
func Fn3432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, aa, l, ab, s, F, n, ac, ad, ae, t, af, ag, ah, G, ai int32
	var aj, c, ak, al, am, H, I, J, K, o, an, ao, ap, u, aq, ar int32
	var as, L, at, au, d, av, aw, v, N, p, ax, ay, az, w, aA, aB int32
	var aC, O, aD, aE, e, aF, aG, aH, P, Q, aI, aJ, aK, R, x, y int32
	var S, q, aL, z, aM, A, k, T, U, aN, aO, aP, B, aQ, aR, aS int32
	var V, aT, aU, f, aV, aW, aX, aY, W, aZ, a0, X, C, D, Y, r int32
	var a1, E, a2, a3, a4, b, a5 int32
	var g, a6, h, i, a7, j int64
	Z = m.G0
	m.G0 = Z - 32
	aa = m.G0
	if aa < 0 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ab = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[18])))
	if ab != 255 {
		goto e
	}
	switch l - 47 {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto c
	case 16:
		goto g
	default:
	}
	if l == 0 {
		goto h
	}
	if l != 33 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2576
	J = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if J != K {
		goto i
	}
j:
	b = l1 + 1
b:
	a5 = m.G0
	m.G0 = a5 + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2575
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if s != F {
		goto k
	}
	H = s
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(I))) = l1
	a6 = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = a6
	b = l1
	goto b
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ac&16 == 0 {
		goto m
	}
	t = n
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t)+44)))
	if af&1 != 0 {
		goto o
	}
	G = t
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l0, G, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto q
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = g
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	H = am
	goto l
m:
	Fn3370(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		t = ae
		goto n
	}
a:
	return 0
o:
	Fn3371(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = ah
	goto p
q:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if al == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2578
	b = l1 + 1
	goto b
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(X) < uint32(C+1) {
		goto t
	}
	E = C
u:
	a2 = 60
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = E + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, a3, l1, 20)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2573
	b = l1
	goto b
h:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aK != 1 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(R) < uint32(x+1) {
		goto v
	}
	z = x
w:
	aM = 60
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aM)
	A = z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = A
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if A != U {
		goto x
	}
	W = T
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, aZ, W, 11)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b = l2
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2577
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if v != N {
		goto z
	}
	P = v
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l1
	a7 = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = a7
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, aI, l1, 46)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b = l1
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = J
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if an&16 == 0 {
		goto B
	}
	u = o
C:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u)+44)))
	if aq&1 != 0 {
		goto D
	}
	L = u
E:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, l0, L, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto F
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	goto j
B:
	Fn3370(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = ap
	goto C
D:
	Fn3371(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = as
	goto E
F:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aw == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
z:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = v
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ax&16 == 0 {
		goto G
	}
	w = p
H:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+44)))
	if aA&1 != 0 {
		goto I
	}
	O = w
J:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, l0, O, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	if e == 0 {
		goto K
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = aH
	goto A
G:
	Fn3370(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = az
	goto H
I:
	Fn3371(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = aC
	goto J
K:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aG == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
v:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	S = R - y + 4097
	q = Fn3535(m, y, S)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + S
	z = q + (x - y)
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = 2
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aN&16 == 0 {
		goto L
	}
	B = k
M:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+44)))
	if aQ&1 != 0 {
		goto N
	}
	V = B
O:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, l0, V, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	if f == 0 {
		goto P
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(f))) = j
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	W = aY
	goto y
L:
	Fn3370(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	B = aP
	goto M
N:
	Fn3371(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = aS
	goto O
P:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aW == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Y = X - D + 4097
	r = Fn3535(m, D, Y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	if r == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r + Y
	E = r + (C - D)
	goto u
}
func Fn3727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, r, Y, Z, aa, ab, ac, ad, E, bu, bv, ae, af, ag, ah, F int32
	var c, d, j, b, ai, bw, v, aj, G, bx, H, ak, al, am, w, x int32
	var y, by, bz, an, l, n, bA, bB, bC, bD, ao, s, ap, aq, ar, I int32
	var as, e, at, au, av, aw, ax, ay, az, J, bE, bF, aA, aB, k, aC int32
	var bG, bH, bI, bJ, aD, K, L, aE, aF, aG, aH, aI, aJ, N, bK, bL int32
	var aK, aL, z, aM, bM, bN, O, bO, P, aN, aO, aP, aQ, aR, aS, Q int32
	var bP, bQ, aT, aU, A, aV, aW, bR, bS, t, aX, bT, bU, aY, R, aZ int32
	var bV, S, a0, a1, a2, a3, a4, a5, T, bW, bX, a6, a7, B, a8, a9 int32
	var bY, bZ, u, ba, b0, b1, U, b2, b3, b4, b5, o, p, bb, f, i int32
	var b6, bc, C, bd, be, bf, bg, V, b7, b8, bh, bi, W, bj, b9, bk int32
	var bl, bm, bn, bo, bp, bq, X, ca, cb, br, bs, D, bt, cc, cd, g int32
	var h int32
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(q-r) < uint32(l1) {
		goto n
	}
	if l1 == 0 {
		f = r
		i = q
		goto o
	}
	ag = r
	ah = q
p:
	F = l0
	c = ag
	d = ah
	j = l1 + 3
q:
	b = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(b) <= 1119 {
		v = b<<1 + 22086816
		goto f
	}
	if b == 8254 {
		w = 65662
		goto d
	}
	if uint32(b+-8192) <= 4351 {
		v = b<<1 + 22072672
		goto f
	}
	if uint32(b-19968) <= 20991 {
		v = b<<1 + 22057824
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(b) < uint32(ai) {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(bw) <= uint32(b) {
		goto i
	}
	v = (b-ai)<<1 + 22139744
f:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if aj != 0 {
		H = aj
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
b:
	if e != 0 {
		goto x
	}
	at = b
y:
	if at != 0 {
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
	S = j + 1
	if uint32(d-c) < uint32(S) {
		goto C
	}
	B = c
	a8 = d
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a9 == 2 {
		goto E
	}
	u = B
	ba = a9
F:
	if ba != 1 {
		goto G
	}
	U = u
H:
	b2 = e & 127
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(b2)
	o = a8
	p = U + 1
e:
	bb = j - 1
	if bb != 3 {
		F = F + 4
		c = p
		d = o
		j = bb
		goto q
	}
	f = p
	i = o
o:
	if l3 == 0 {
		g = f
		h = i
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch b6 {
	case 0:
		g = f
		h = i
		goto a
	default:
	case 2:
		goto I
	}
	if uint32(i-f) <= 2 {
		goto J
	}
	D = f
	bt = i
K:
	cc = 66
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(cc)
	cd = 10267
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(cd)
	g = D + 3
	h = bt
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	return
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	Z = 1
	aa = q - Y - 16
	ab = int32(uint32(aa) >> (uint(Z) % 32))
	if uint32(l1) < uint32(ab) {
		goto L
	}
	ac = l1
M:
	ad = ac + aa
	E = Fn9507(m, Y, Z, ad, 17)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	if E == 0 {
		g = r
		h = q
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = E
	ae = 16
	af = E + ae
	ag = af + (r - bv) - ae
	ah = ad + af
	goto p
L:
	ac = ab
	goto M
c:
	return
N:
	e = 8514
	goto b
l:
	e = as + 11553
	goto b
g:
	e = I
	goto b
d:
	x = 22140208
	y = 1
O:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if by == b {
		goto P
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(x+2))))
	if b == bz {
		as = y
		goto l
	}
	an = y + 2
	if an != 95 {
		x = x + 4
		y = an
		goto O
	}
	l = 22140736
	n = 3
Q:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if bA != b {
		goto R
	}
	s = n - 3
h:
	ap = 65535
	aq = 94
	ar = base.I32_div_u_s(s&ap, aq)
	I = (s - ar*aq + ar<<8 + 31009) & ap
	goto g
j:
	ak = 65535
	al = H & ak
	am = 32640
	if uint32((H+am)&ak) <= uint32(am) {
		w = al
		goto d
	}
	I = al
	goto g
i:
	G = b - 57344
	if 1879 < uint32(G) {
		goto r
	}
	bx = base.I32_div_u_s(G&65535, int32(94))
	H = bx*162 + G + 32545
	goto j
m:
	w = 0
	goto d
S:
	if b == 8741 {
		goto N
	}
	goto m
s:
	if b == 0 {
		goto T
	}
	if b != 165 {
		goto S
	}
	w = 65628
	goto d
T:
	e = b
	goto b
v:
	e = 8780
	goto b
u:
	e = 8562
	goto b
t:
	e = 8561
	goto b
w:
	if b != 65340 {
		goto m
	}
	e = 8512
	goto b
P:
	as = y - 1
	goto l
U:
	s = n - 1
	goto h
V:
	s = n - 2
	goto h
R:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(l+2))))
	if b == bB {
		goto V
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l+4))))
	if b == bC {
		goto U
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l+6))))
	if b == bD {
		s = n
		goto h
	}
	ao = n + 4
	if ao != 379 {
		l = l + 8
		n = ao
		goto Q
	}
	I = w
	goto g
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3937(m, b, 2745, l2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = b4
	p = b5
	goto e
x:
	at = 0
	goto y
z:
	if uint32(d-c) < uint32(j) {
		goto W
	}
	k = c
	aC = d
X:
	bG = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch bG {
	case 0:
		K = k
		goto Y
	default:
	case 2:
		goto Z
	}
	bI = 66
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(bI)
	bJ = 10267
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bJ)
	aD = k + 3
aa:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 0
	K = aD
Y:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(e)
	o = aC
	p = K + 1
	goto e
W:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	av = 1
	aw = d - au - 16
	ax = int32(uint32(aw) >> (uint(av) % 32))
	if uint32(j) < uint32(ax) {
		goto ab
	}
	ay = j
ac:
	az = ay + aw
	J = Fn9507(m, au, av, az, 17)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	if J == 0 {
		g = c
		h = d
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = J
	aA = 16
	aB = J + aA
	k = aB + (c - bF) - aA
	aC = aB + az
	goto X
ab:
	ay = ax
	goto ac
Z:
	bH = 15
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bH)
	aD = k + 1
	goto aa
A:
	L = j - 2
	if uint32(d-c) < uint32(L) {
		goto ad
	}
	z = c
	aM = d
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bM != 2 {
		goto af
	}
	O = z
ag:
	bO = e & 127
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bO)
	o = aM
	p = O + 1
	goto e
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aF = 1
	aG = d - aE - 16
	aH = int32(uint32(aG) >> (uint(aF) % 32))
	if uint32(L) < uint32(aH) {
		goto ah
	}
	aI = L
ai:
	aJ = aI + aG
	N = Fn9507(m, aE, aF, aJ, 17)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	if N == 0 {
		g = c
		h = d
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = N
	aK = 16
	aL = N + aK
	z = aL + (c - bL) - aK
	aM = aL + aJ
	goto ae
ah:
	aI = aH
	goto ai
af:
	bN = 14
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bN)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	O = z + 1
	goto ag
B:
	P = j + 2
	if uint32(d-c) < uint32(P) {
		goto aj
	}
	A = c
	aV = d
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aW == 2 {
		goto al
	}
	t = A
	aX = aW
am:
	if aX != 3 {
		goto an
	}
	R = t
ao:
	aZ = 8
	bV = e<<(uint(aZ)%32) | int32(uint32(e&65280)>>(uint(aZ)%32))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bV)
	o = aV
	p = R + 2
	goto e
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aO = 1
	aP = d - aN - 16
	aQ = int32(uint32(aP) >> (uint(aO) % 32))
	if uint32(P) < uint32(aQ) {
		goto ap
	}
	aR = P
aq:
	aS = aR + aP
	Q = Fn9507(m, aN, aO, aS, 17)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	if Q == 0 {
		g = c
		h = d
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Q
	aT = 16
	aU = Q + aT
	A = aU + (c - bQ) - aT
	aV = aU + aS
	goto ak
ap:
	aR = aQ
	goto aq
al:
	bR = 15
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = A + 1
	aX = bS
	goto am
an:
	bT = 66
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(bT)
	bU = 9243
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bU)
	aY = 3
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aY
	R = t + aY
	goto ao
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a1 = 1
	a2 = d - a0 - 16
	a3 = int32(uint32(a2) >> (uint(a1) % 32))
	if uint32(S) < uint32(a3) {
		goto ar
	}
	a4 = S
as:
	a5 = a4 + a2
	T = Fn9507(m, a0, a1, a5, 17)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto c
	}
	if T == 0 {
		g = c
		h = d
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = T
	a6 = 16
	a7 = T + a6
	B = a7 + (c - bX) - a6
	a8 = a7 + a5
	goto D
ar:
	a4 = a3
	goto as
E:
	bY = 15
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bY)
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = B + 1
	ba = bZ
	goto F
G:
	b0 = 74
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(b0)
	b1 = 10267
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(b1)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	U = u + 3
	goto H
I:
	if f == i {
		goto at
	}
	W = f
	bj = i
au:
	b9 = 15
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(b9)
	g = W + 1
	h = bj
	goto a
at:
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	C = 1
	bd = f - bc - 16
	be = int32(uint32(bd) >> (uint(C) % 32))
	if uint32(be) <= uint32(C) {
		goto av
	}
	bf = be
aw:
	bg = bf + bd
	V = Fn9507(m, bc, C, bg, 17)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto c
	}
	if V == 0 {
		g = f
		h = i
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = V
	bh = 16
	bi = V + bh
	W = bi + (f - b8) - bh
	bj = bg + bi
	goto au
av:
	bf = C
	goto aw
J:
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bl = 1
	bm = 3
	bn = i - bk - 16
	bo = int32(uint32(bn) >> (uint(bl) % 32))
	if uint32(bo) <= uint32(bm) {
		goto ax
	}
	bp = bo
ay:
	bq = bp + bn
	X = Fn9507(m, bk, bl, bq, 17)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto c
	}
	if X == 0 {
		g = f
		h = i
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = X
	br = 16
	bs = X + br
	D = bs + (f - cb) - br
	bt = bq + bs
	goto K
ax:
	bp = bm
	goto ay
}
func Fn3755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, o, p, N, O, P, Q, R, S, z, aA, aB, T, U, A, B int32
	var C, V, c, e, q, b, aC, W, aD, r, D, E, X, Y, Z, F int32
	var aa, ab, ac, s, t, aE, aF, ad, h, i, aG, aH, aI, aJ, ae, aK int32
	var G, u, v, af, ag, ah, ai, aj, ak, H, aL, aM, al, am, w, aN int32
	var j, I, J, an, aO, ao, d, ap, aP, aQ, x, K, aq, ar, as, at int32
	var au, av, L, aR, aS, aw, ax, k, ay, aT, az, aU, aV, f, g, l int32
	var n int32
	y = l1 << 1
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(o-p) < uint32(y) {
		goto n
	}
	A = p
	B = o
o:
	if l1 == 0 {
		l = A
		n = B
		goto c
	}
	C = l0
	V = l1
	c = A
	e = B
p:
	q = V - 1
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	if b == 8254 {
		goto q
	}
	if b == 175 {
		goto r
	}
	if b == 0 {
		goto s
	}
	if uint32(b) <= 1119 {
		r = b<<1 + 22086816
		goto f
	}
	if uint32(b+-8192) <= 4351 {
		r = b<<1 + 22072672
		goto f
	}
	if uint32(b-19968) <= 20991 {
		r = b<<1 + 22057824
		goto f
	}
	W = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(b) < uint32(W) {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, _consts[20]))
	if uint32(aD) <= uint32(b) {
		goto i
	}
	r = (b-W)<<1 + 22139744
f:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if D != 41713 {
		goto t
	}
	d = 11618
a:
	ap = 128
	aP = d | ap
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aP)
	aQ = int32(uint32(d)>>8) | ap
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aQ)
u:
	f = c + 2
	g = e
b:
	if q != 0 {
		C = C + 4
		V = q
		c = f
		e = g
		goto p
	}
	l = f
	n = g
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return
n:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	O = 1
	P = o - N - 16
	Q = int32(uint32(P) >> (uint(O) % 32))
	if uint32(y) < uint32(Q) {
		goto v
	}
	R = y
w:
	S = R + P
	z = Fn9507(m, N, O, S, 17)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	if z == 0 {
		l = p
		n = o
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = z
	T = 16
	U = z + T
	A = U + (p - aB) - T
	B = U + S
	goto o
v:
	R = Q
	goto w
d:
	return
g:
	K = q<<1 + 3
	if uint32(e-c) < uint32(K) {
		goto x
	}
	k = c
	ay = e
y:
	aT = 143
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aT)
	az = 128
	aU = x | az
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(aU)
	aV = int32(uint32(x)>>8) | az
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(aV)
	f = k + 3
	g = ay
	goto b
j:
	d = ao + 11553
	goto a
z:
	an = j & 65535
	if uint32(an) <= 255 {
		goto A
	}
	if 32895 < uint32(an) {
		x = I
		goto g
	}
	d = I
	goto a
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(J)
	f = c + 1
	g = e
	goto b
q:
	J = 126
	goto h
r:
	x = 41652
	goto g
s:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aC)
	f = c + 1
	g = e
	goto b
k:
	I = j & 65535
	if 127 < uint32(I) {
		goto z
	}
	J = j
	goto h
l:
	if b <= 65292 {
		goto B
	}
	switch b - 65504 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	if b == 65293 {
		goto F
	}
	if b != 65340 {
		goto m
	}
	d = 8512
	goto a
t:
	if D != 0 {
		j = D
		goto k
	}
	goto l
i:
	E = b - 57344
	if uint32(E) <= 939 {
		goto G
	}
	F = b - 58284
	if 939 < uint32(F) {
		goto l
	}
	aa = 65535
	ab = 94
	ac = base.I32_div_u_s(F&aa, ab)
	x = (F-ac*ab-2655)&aa + ac<<8&65280
	goto g
G:
	X = 65535
	Y = 94
	Z = base.I32_div_u_s(E&X, Y)
	d = (E - Z*Y + Z<<8 + 29985) & X
	goto a
m:
	s = 22140208
	t = 1
H:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aE == b {
		goto I
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	if b == aF {
		ao = t
		goto j
	}
	ad = t + 2
	if ad != 95 {
		s = s + 4
		t = ad
		goto H
	}
	h = 22141488
	i = 3
J:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if b == aG {
		goto K
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if b == aH {
		goto L
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(h+4))))
	if b == aI {
		goto M
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(h+6))))
	if b == aJ {
		w = i
		goto e
	}
	ae = i + 4
	if ae != 391 {
		h = h + 8
		i = ae
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	Fn3937(m, b, 2757, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto d
	}
	G = q << 1
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(G) <= uint32(u-v) {
		f = v
		g = u
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ag = 1
	ah = u - af - 16
	ai = int32(uint32(ah) >> (uint(ag) % 32))
	if uint32(G) < uint32(ai) {
		goto N
	}
	aj = G
O:
	ak = aj + ah
	H = Fn9507(m, af, ag, ak, 17)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	if H == 0 {
		l = v
		n = u
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = H
	al = 16
	am = H + al
	f = am + (v - aM) - al
	g = am + ak
	goto b
E:
	d = 8780
	goto a
D:
	d = 8562
	goto a
C:
	d = 8561
	goto a
F:
	d = 8541
	goto a
P:
	if b != 8741 {
		goto m
	}
	d = 8514
	goto a
B:
	if b == 165 {
		goto Q
	}
	if b != 8212 {
		goto P
	}
	d = 8509
	goto a
Q:
	J = 92
	goto h
I:
	ao = t - 1
	goto j
e:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[21]))))
	j = aN
	goto k
M:
	w = i - 1
	goto e
L:
	w = i - 2
	goto e
K:
	w = i - 3
	goto e
N:
	aj = ai
	goto O
A:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	aO = 142
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aO)
	goto u
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	ar = 1
	as = e - aq - 16
	at = int32(uint32(as) >> (uint(ar) % 32))
	if uint32(K) < uint32(at) {
		goto R
	}
	au = K
S:
	av = au + as
	L = Fn9507(m, aq, ar, av, 17)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	if L == 0 {
		l = c
		n = e
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	aw = 16
	ax = L + aw
	k = ax + (c - aS) - aw
	ay = ax + av
	goto y
R:
	au = at
	goto S
}
func Fn3776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var k, l, A, B, C, D, E, F, s, al, am, G, H, I, J, t int32
	var g, f, h, a, an, ao, ap, aq, ar, as, K, p, L, at, u, v int32
	var N, O, P, Q, d, e, au, c, R, S, T, U, V, W, w, av int32
	var aw, X, Y, Z, x, aa, ax, ay, y, q, r, ab, ac, ad, ae, af int32
	var ag, z, az, aA, ah, ai, i, j, aj, ak, n, o int32
	k = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	l = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(k-l) < uint32(l1) {
		goto i
	}
	if l1 == 0 {
		n = k
		o = l
		goto e
	}
	I = k
	J = l
j:
	t = l0
	g = I
	f = J
	h = l1 + 1
k:
	a = *(*int32)(unsafe.Add(b, uint32(t)))
	if uint32(a) <= 1105 {
		goto l
	}
	if uint32(a+-8192) <= 1602 {
		goto m
	}
	if uint32(a-12032) <= 1237 {
		goto n
	}
	if uint32(a-19712) <= 21156 {
		goto o
	}
	if uint32(a-64000) <= 13 {
		goto p
	}
	if uint32(a-65024) <= 485 {
		goto q
	}
	if 6216 < uint32(a-57344) {
		d = 0
		goto d
	}
	if uint32(a) < 58129 {
		p = 0
		goto h
	}
	if uint32(a) < 61112 {
		p = 1
		goto h
	}
	if uint32(a) < 63153 {
		p = 2
		goto h
	}
	if 63246 < uint32(a) {
		goto r
	}
	K = 3
s:
	p = K
h:
	L = p << 3
	at = int32(*(*uint16)(unsafe.Add(b, uint32(L)+uint32(_consts[22]))))
	u = a - at
	v = int32(*(*uint16)(unsafe.Add(b, uint32(L)+uint32(_consts[23]))))
	if v&255 == 64 {
		goto t
	}
	e = u + v
c:
	if e == 0 {
		goto u
	}
	if 128 < uint32(e) {
		c = e
		goto a
	}
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(e)
	i = g
	j = f + 1
f:
	aj = 1
	ak = h - aj
	if ak != aj {
		t = t + 4
		g = i
		f = j
		h = ak
		goto k
	}
	n = i
	o = j
e:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(l2))) = o
	return
i:
	A = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	B = 1
	C = k - A - 16
	D = int32(uint32(C) >> (uint(B) % 32))
	if uint32(l1) < uint32(D) {
		goto v
	}
	E = l1
w:
	F = E + C
	s = Fn9507(m, A, B, F, 17)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto g
	}
	if s == 0 {
		n = k
		o = l
		goto e
	}
	am = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = s
	G = 16
	H = s + G
	I = F + H
	J = l - am + H - G
	goto j
v:
	E = D
	goto w
g:
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(l2))) = f
	Fn3937(m, a, 2765, l2)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto g
	}
	y = h - 2
	q = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(b, uint32(l2)))
	if uint32(y) <= uint32(q-r) {
		i = q
		j = r
		goto f
	}
	ab = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	ac = 1
	ad = q - ab - 16
	ae = int32(uint32(ad) >> (uint(ac) % 32))
	if uint32(y) < uint32(ae) {
		goto x
	}
	af = y
y:
	ag = af + ad
	z = Fn9507(m, ab, ac, ag, 17)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto g
	}
	if z == 0 {
		n = q
		o = r
		goto e
	}
	aA = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = z
	ah = 16
	ai = z + ah
	i = ai + ag
	j = ai + (r - aA) - ah
	goto f
a:
	if uint32(g-f) < uint32(h) {
		goto z
	}
	Z = g
	x = f
A:
	aa = 8
	ax = c<<(uint(aa)%32) | int32(uint32(c&65280)>>(uint(aa)%32))
	*(*uint16)(unsafe.Add(b, uint32(x))) = uint16(ax)
	i = Z
	j = x + 2
	goto f
B:
	c = 41285
	goto a
d:
	if uint32(a-162) < 2 {
		goto b
	}
	if a == 1025 {
		goto b
	}
	if uint32(a-1044) < 9 {
		goto b
	}
	if uint32(a-1059) < 45 {
		goto b
	}
	if a <= 8253 {
		goto C
	}
	if a == 8254 {
		goto b
	}
	if a == 8764 {
		goto b
	}
D:
	if uint32(a-9312) < 30 {
		goto b
	}
	if a == 9737 {
		goto b
	}
	if a == 9793 {
		goto b
	}
	if a == 12293 {
		goto b
	}
	if a == 65380 {
		goto b
	}
	if uint32(a-12330) < 214 {
		goto b
	}
	if a <= 65127 {
		goto E
	}
	if a <= 65373 {
		goto F
	}
	switch a - 65504 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		e = d
		goto c
	case 3:
		goto I
	default:
	}
	if a != 65374 {
		e = d
		goto c
	}
	c = 41443
	goto a
l:
	an = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[24]))))
	d = an
	goto d
m:
	ao = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[25]))))
	d = ao
	goto d
n:
	ap = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[26]))))
	d = ap
	goto d
o:
	aq = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[27]))))
	d = aq
	goto d
p:
	ar = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[28]))))
	d = ar
	goto d
q:
	as = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[29]))))
	d = as
	goto d
r:
	K = 4
	goto s
t:
	N = 157
	O = base.I32_div_s(u, N)
	P = u - O*N
	if 62 < P {
		goto J
	}
	Q = 64
K:
	e = (v+O<<8)&-256 | (Q + P)
	goto c
J:
	Q = 98
	goto K
C:
	if a == 1105 {
		goto b
	}
	if a == 8226 {
		goto b
	}
	goto D
L:
	c = 41470
	goto a
I:
	c = 41411
	goto a
H:
	c = 41543
	goto a
G:
	c = 41542
	goto a
M:
	c = 41538
	goto a
N:
	c = 41306
	goto a
O:
	c = 41459
	goto a
P:
	c = 41458
	goto a
E:
	if a <= 8852 {
		goto Q
	}
	switch a - 8853 {
	case 0:
		goto P
	case 1, 2, 3:
		e = d
		goto c
	case 4:
		goto O
	default:
	}
	if a == 9588 {
		goto N
	}
	if a != 65105 {
		e = d
		goto c
	}
	c = 41294
	goto a
Q:
	if a <= 8230 {
		goto R
	}
	if a == 8231 {
		goto B
	}
	if a != 8725 {
		e = d
		goto c
	}
	c = 41537
	goto a
R:
	if a == 175 {
		c = 41410
		goto a
	}
	if a != 717 {
		e = d
		goto c
	}
	c = 41413
	goto a
F:
	if a == 65128 {
		goto M
	}
	if a == 65295 {
		goto L
	}
	if a != 65340 {
		e = d
		goto c
	}
	c = 41536
	goto a
u:
	if a != 0 {
		goto b
	}
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(au)
	i = g
	j = f + 1
	goto f
z:
	R = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	S = 1
	T = g - R - 16
	U = int32(uint32(T) >> (uint(S) % 32))
	if uint32(h) < uint32(U) {
		goto S
	}
	V = h
T:
	W = V + T
	w = Fn9507(m, R, S, W, 17)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto g
	}
	if w == 0 {
		n = g
		o = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(b, uint32(l2)+24))
	*(*int32)(unsafe.Add(b, uint32(l2)+24)) = w
	X = 16
	Y = w + X
	Z = Y + W
	x = Y + (f - aw) - X
	goto A
S:
	V = U
	goto T
x:
	af = ae
	goto y
}
func Fn3906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, T, h, n, U, V, W, X, o, Y, p, Z, aa, ab, ac, q int32
	var ad, ae, af, ag, b, r, s, ah, ai, t, aj, ak, al, u, am, i int32
	var v, f, j, w, x, an, ao, ap, aq, y, ar, as, at, au, z, A int32
	var av, aw, B, ax, ay, az, aA, k, C, g, l, D, E, aB, aC, aD int32
	var aE, F, aF, aG, aH, aI, G, H, aJ, aK, I, aL, aM, aN, J, e int32
	var K, L, aO, aP, aQ, aR, N, aS, aT, aU, aV, O, P, Q, aW, aX int32
	var R, aY, aZ, c, d, a0 int32
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h != 0 {
		goto i
	}
	if l0 == 38 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(l0-32) <= 94 {
		goto k
	}
	t = -1
	aj = m.T0[s].(func(*base.Module, int32, int32) int32)(m, t, r)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if 0 <= aj {
		goto a
	}
	c = t
c:
	d = c
d:
	a0 = m.G0
	m.G0 = a0 + 32
	return d
h:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = 0
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = J&65535 | b
	K = e & -1024
	if K != 56320 {
		goto m
	}
	L = J & 268369920
	if L != 0 {
		goto n
	}
	N = -1
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, N, aS)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if 0 <= aU {
		goto a
	}
	c = N
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 9
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aN | b<<6
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 8
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = k & 65535
	g = C | int32(uint32(b)>>4)
	l = b << 12 & 61440
	D = k & 64512
	if D != 56320 {
		goto q
	}
	E = k & 268369920
	if E != 0 {
		goto r
	}
	F = -1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, F, aF)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if 0 <= aH {
		goto a
	}
	c = F
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 7
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aA | b<<2
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 6
	az = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = az | b<<8
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 5
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = i & 65535
	f = v | int32(uint32(b)>>2)
	j = b << 14 & 49152
	w = i & 64512
	if w != 56320 {
		goto v
	}
	x = i & 268369920
	if x != 0 {
		goto w
	}
	y = -1
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, y, ar)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if 0 <= at {
		goto a
	}
	c = y
	goto c
x:
	u = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = u
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = am | b<<(uint(u)%32)
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 3
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = al | b<<10
	goto a
i:
	n = l0 - 65
	if uint32(n) < 26 {
		b = n
		goto e
	}
	if uint32(l0-97) <= 25 {
		goto z
	}
	if uint32(l0-48) <= 9 {
		goto A
	}
	switch l0 - 43 {
	case 0:
		b = 62
		goto e
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	q = -1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, q, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if 0 <= af {
		goto a
	}
	c = q
	goto c
e:
	switch h - 3 {
	case 0:
		goto x
	case 1:
		goto u
	case 2:
		goto t
	case 3:
		goto s
	case 4:
		goto p
	case 5:
		goto o
	case 6:
		goto l
	default:
		goto y
	}
z:
	b = l0 - 71
	goto e
A:
	b = l0 + 4
	goto e
B:
	b = 63
	goto e
C:
	if h == 1 {
		goto D
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = o
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Y == o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	p = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, p, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if 0 <= ab {
		goto a
	}
	c = p
	goto c
D:
	*(*int64)(unsafe.Add(a, uint32(l1)+28)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, 38, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if 0 <= W {
		goto a
	}
	d = -1
	goto d
b:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	goto a
k:
	ah = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if 0 <= ah {
		goto a
	}
	d = -1
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if f == 38 {
		goto f
	}
	if uint32(v) < 32 {
		goto f
	}
	if uint32(f) < 127 {
		goto F
	}
f:
	av = m.T0[A].(func(*base.Module, int32, int32) int32)(m, f, z)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if 0 <= av {
		goto a
	}
	d = -1
	goto d
v:
	if w != 55296 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f<<16&67043328 | j + 4194304
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = j
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f&1023|int32(uint32(x)>>6), an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if 0 <= ap {
		goto a
	}
	d = -1
	goto d
F:
	B = -1
	ax = m.T0[A].(func(*base.Module, int32, int32) int32)(m, B, z)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if 0 <= ax {
		goto a
	}
	c = B
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g == 38 {
		goto g
	}
	if uint32(C) < 32 {
		goto g
	}
	if uint32(g) < 127 {
		goto H
	}
g:
	aJ = m.T0[H].(func(*base.Module, int32, int32) int32)(m, g, G)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if 0 <= aJ {
		goto a
	}
	d = -1
	goto d
q:
	if D != 55296 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = g<<16&67043328 | l + 4194304
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, g&1023|int32(uint32(E)>>6), aB)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if 0 <= aD {
		goto a
	}
	d = -1
	goto d
H:
	I = -1
	aL = m.T0[H].(func(*base.Module, int32, int32) int32)(m, I, G)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if 0 <= aL {
		goto a
	}
	c = I
	goto c
I:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if base.B2i32(e != 38)&base.B2i32(4294967200 < uint32(e-127)) == O {
		goto J
	}
	R = -1
	aY = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, R, P)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY < 0 {
		c = R
		goto c
	}
	goto a
m:
	if K != 55296 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = e<<16&67043328 + 4194304
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, e&1023|int32(uint32(L)>>6), aO)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if 0 <= aQ {
		goto a
	}
	d = -1
	goto d
J:
	aW = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, e, P)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if 0 <= aW {
		goto a
	}
	d = -1
	goto d
}
func Fn4604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var a0, b, a1, a2, I, a3, a4, a5, a6, ah, a7, t, a8, h, d, a9 int32
	var ba, u, bb, ai, bc, J, K, aj, ak, al, v, am, w, an, bd, L int32
	var be, x, ao, ap, bf, bg, bh, bi, bj, bk, i, e, bl, bm, y, bn int32
	var aq, bo, N, O, ar, as, at, z, au, A, av, bp, P, bq, br, bs int32
	var bt, bu, Q, bv, R, bw, bx, by, bz, aw, bA, S, ax, bB, bC, bD int32
	var bE, ay, az, aA, n, B, aB, bF, bG, bH, bI, bJ, bK, bL, j, f int32
	var aC, c, aD, bM, bN, C, aE, aF, T, bO, aG, aH, bP, bQ, aI, aJ int32
	var bR, bS, bT, D, bU, aK, o, p, bV, bW, U, E, aL, bX, V, W int32
	var bY, bZ, aM, b0, g, aN, k, F, q, X, aO, b1, aP, b2, aQ, aR int32
	var aS, G, H, Y, aT, aU, Z, aV, aW, b3, aa, ab, b4, b5, aX, ac int32
	var l, ad, ae, b6, aY, af, b7, ag, b8, b9, ca, cb, cc, cd, r, ce int32
	var s, cf, aZ, cg int32
	var ch, ci, cj, ck int64
	a0 = m.G0
	b = a0 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch a1 - 2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	Fn9529(m, 2, 3)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(aC-12)))
	if c == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if (j^1)&base.B2i32(bN != 2) == 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aH < 0 {
		goto x
	}
	if c == 0 {
		goto y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = bQ
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aH < aI {
		D = aJ
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	Fn8929(m, 0, 2, 8954785, b+16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bL
	j = n
	f = i
	goto c
B:
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bK
	j = 0
	f = h
	goto c
u:
	i = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[30]))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bl == 8 {
		goto C
	}
	P = e
D:
	if P == 0 {
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Fn9530(m, 3, 1, br+16, 0, i)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if a3 != 15 {
		goto e
	}
	ch = *(*int64)(unsafe.Add(a, uint32(I)+16))
	ci = *(*int64)(unsafe.Add(a, uint32(I+23)))
	if ch^7521983781496907632|(ci^8389209344368074600) != 0 {
		goto e
	}
	Fn11872(m, 8192, 8940906, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[31]))
	if a5 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a6 == 2 {
		goto e
	}
	ah = 2
	Fn9529(m, ah, ah)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	t = 0
	Fn9530(m, 1, t, t, t, t)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
e:
	h = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[30]))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a9 == 8 {
		goto F
	}
	L = d
G:
	if L != 0 {
		goto H
	}
	Fn9530(m, 9, 1, 0, 18, h)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		goto b
	}
a:
	return
H:
	bj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn9530(m, 3, 1, bj+16, 0, h)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
f:
	x = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 6 {
		goto B
	}
	if ao == 4 {
		goto I
	}
	bg = Fn9560(m, x, b+44, b+36, 2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		j = 0
		f = h
		goto c
	}
	Fn9530(m, 9, 2, 0, 28, x)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
F:
	if d == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if u == d {
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if bb&1 != 0 {
		goto J
	}
	al = u
K:
	v = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(v == d)
	if v == d {
		w = am
		goto g
	}
	if v != 0 {
		al = v
		goto K
	}
	w = am
g:
	an = w
L:
	if an != 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, _consts[30]))
	L = bd
	goto G
J:
	ai = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if ai == 0 {
		goto M
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)+288))
	J = bc
	K = ai - 1
N:
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	ak = base.B2i32(aj == d)
	if aj == d {
		w = ak
		goto g
	}
	if K != 0 {
		J = J + 4
		K = K - 1
		goto N
	}
	w = ak
	goto g
M:
	an = 0
	goto L
I:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	bf = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf
	j = ap
	f = h
	goto c
h:
	bt = *(*int32)(unsafe.Add(a, _consts[32]))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bv != 9 {
		goto m
	}
	cj = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(Q+24))))
	if cj^7815279607919110000|(ck^116) != 0 {
		goto m
	}
	R = l0 - -64
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bw == 4 {
		goto O
	}
	by = Fn9553(m, R, b+40, 2)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		n = 0
		goto i
	}
	aw = 0
	Fn9530(m, 9, 2, aw, aw, R)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
C:
	if e == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	if y == e {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bn&1 != 0 {
		goto P
	}
	at = y
Q:
	z = *(*int32)(unsafe.Add(a, uint32(at)+8))
	au = base.B2i32(z == e)
	if z == e {
		A = au
		goto j
	}
	if z != 0 {
		at = z
		goto Q
	}
	A = au
j:
	av = A
R:
	if av != 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, _consts[30]))
	P = bp
	goto D
P:
	aq = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if aq == 0 {
		goto S
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)+288))
	N = bo
	O = aq - 1
T:
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	as = base.B2i32(ar == e)
	if ar == e {
		A = as
		goto j
	}
	if O != 0 {
		N = N + 4
		O = O - 1
		goto T
	}
	A = as
	goto j
S:
	av = 0
	goto R
E:
	Fn9530(m, 9, 1, 0, 18, i)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
i:
	B = l0 + 80
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aB == 6 {
		goto A
	}
	if aB == 4 {
		goto U
	}
	bG = Fn9560(m, B, b+44, b+36, 3)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG != 0 {
		j = n
		f = i
		goto c
	}
	Fn9530(m, 9, 3, 0, 28, B)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	n = aA
	goto i
o:
	az = ay
	aA = 0
	goto n
m:
	S = l0 - -64
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ax != 4 {
		goto V
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	ay = bE
	goto o
O:
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	ay = bx
	goto o
V:
	if ax == 1 {
		goto W
	}
	bB = Fn9553(m, S, b+40, 2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		n = 0
		goto i
	}
	Fn9530(m, 9, 2, 0, 1, S)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
W:
	az = 0
	aA = 1
	goto n
U:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF
	j = n
	f = i
	goto c
v:
	aD = 0
	Fn11878(m, aD, 8916769, aD)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
l:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aK != 0 {
		goto X
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ae < 0 {
		af = 9212597
		goto p
	}
	if c == 0 {
		goto Y
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = b6
Z:
	if ae < aY {
		ag = ae
		goto q
	}
	af = 8482143
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	Fn11882(m, af, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto b
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bT + 1
	D = T
	goto l
w:
	C = aC - 8
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if aE < 0 {
		goto ab
	}
	T = aE
ac:
	if c == 0 {
		goto ad
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = bO
ae:
	if T < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
ab:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	T = aF
	goto ac
ad:
	aG = 0
	goto ae
x:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
y:
	aI = 0
	goto z
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	b8 = Fn27190(m, c, D, ag)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto af
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cb = Fn27188(m, c, D, ca)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = Fn27189(m, c, D, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	s = Fn9490(m, r&-8+24)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	aZ = s + 16
	if r != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(r+aZ))) = uint8(cg)
	goto b
X:
	o = aK + 16
	p = -1
	if c == 0 {
		l = p
		goto d
	}
	if o == 0 {
		l = p
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bV == 0 {
		l = p
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW == 0 {
		l = p
		goto d
	}
	U = o
ai:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if E == 34 {
		goto k
	}
	if E == 0 {
		goto aj
	}
	b0 = Fn25477(m, E)
	a = m.M
	if b0 == base.I32_extend8_s(E) {
		U = U + 1
		goto ai
	}
k:
	g = Fn28018(m, o)
	a = m.M
	if g == 0 {
		l = p
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aN != 0 {
		goto ak
	}
	aU = g
al:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(Z)
	aV = -1
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aW <= Z {
		ac = aV
		goto r
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = b3
	ab = Z
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b5 = Fn28015(m, g, b4)
	a = m.M
	if b5 == 0 {
		goto an
	}
	aX = ab + 1
	if aW != aX {
		aa = aa + 28
		ab = aX
		goto am
	}
	ac = aV
r:
	Fn28045(m, g)
	a = m.M
	l = ac
d:
	ad = l
ao:
	if 0 <= ad {
		ag = ad
		goto q
	}
	af = 8482215
	goto p
aj:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL <= 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = bX
	W = 0
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	bZ = Fn28015(m, o, bY)
	a = m.M
	if bZ == 0 {
		goto aq
	}
	aM = W + 1
	if aL != aM {
		V = V + 28
		W = aM
		goto ap
	}
	goto k
aq:
	ad = W
	goto ao
ak:
	k = g
	F = aN
	q = g
	X = 0
ar:
	if X&1 != 0 {
		goto as
	}
	aP = F & 255
	if aP == 34 {
		goto at
	}
	b2 = Fn25477(m, aP)
	a = m.M
	aQ = b2
au:
	aR = aQ
	aS = k
av:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aR)
	G = aS
	H = q + 1
	Y = X
s:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if aT != 0 {
		k = G + 1
		F = aT
		q = H
		X = Y
		goto ar
	}
	aU = H
	goto al
as:
	if F&255 != 34 {
		aQ = F
		goto au
	}
	aO = 34
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if b1 == aO {
		aR = aO
		aS = k + 1
		goto av
	}
	G = k
	H = q
	Y = 0
	goto s
at:
	G = k
	H = q
	Y = 1
	goto s
an:
	ac = ab
	goto r
Y:
	aY = 0
	goto Z
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
ag:
	base.MemoryCopy(m, aZ, cb, r)
	goto ah
}
func Fn5638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var ar, b, A, f, g, as, B, at, c, au, C, h, av, u, D, E int32
	var aw, r, v, F, G, i, j, ax, H, ay, I, az, aA, aB, J, aC int32
	var K, aD, aE, w, x, aF, L, aG, N, aH, aI, O, aJ, P, aK, Q int32
	var aL, R, aM, aN, s, y, S, k, l, aO, T, aP, U, d, aQ, n int32
	var aR, V, W, aS, X, aT, Y, aU, o, t, Z, aa, ab, e, p, aV int32
	var ac, ad, aW, ae, z, aX, af, ag, aY, ah, aZ, ai, a0, a1, a2, a3 int32
	var a4, aj, a5, ak, a6, a7, q, al, a8, am, a9, an, ba, bb, ao, bc int32
	var bd, ap, be, aq, bf, bg, bh int32
	_, _ = az, a2
	ar = m.G0
	b = ar - 48
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	f = Fn28022(m, A)
	a = m.M
	g = Fn9490(m, f&-8+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if f != 0 {
		goto k
	}
l:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	c = Fn9498(m, l4, 16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = l1&-8 + 24
	h = Fn9490(m, C)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l1
	u = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	D = h + 16
	E = base.B2i32(l1 == u)
	if E == u {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+D))) = uint8(aw)
	if 2 <= uint32(l4) {
		goto o
	}
p:
	az = Fn10036(m, l2, b+32, b, l4, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if aB == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aC - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	w = 0
q:
	x = w + c
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x+9))))
	if aF == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	aG = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aG - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn11804(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
d:
	O = w + 16
	if l4<<4 != O {
		w = O
		goto q
	}
	Fn9443(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if P != 7 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(s)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	k = Fn28022(m, S)
	a = m.M
	l = Fn9490(m, k&-8+24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	T = l + 16
	if k != 0 {
		goto s
	}
t:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(k+T))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	U = y + 1
	d = Fn9498(m, U, 16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	n = Fn9490(m, C)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l1
	V = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	W = n + 16
	if E == V {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+W))) = uint8(aS)
	X = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if X != 0 {
		goto w
	}
x:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aY == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
e:
	a2 = Fn10036(m, l3, b+16, b, U, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if a4 == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	if ak != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
f:
	if uint32(y) <= 2147483646 {
		goto y
	}
g:
	Fn9443(m, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if bd == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	be = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = be - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
h:
	Fn5639(m, l0, l1, l3, l7)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return base.B2i32(P == 7)
a:
	return 0
k:
	base.MemoryCopy(m, B, A, f)
	goto l
m:
	base.MemoryCopy(m, D, l0, l1)
	goto n
o:
	r = c + 24
	v = l5 + 4
	F = l4 - 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	i = Fn28022(m, G)
	a = m.M
	j = Fn9490(m, i&-8+24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	H = j + 16
	if i != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(r))) = 262
	*(*int32)(unsafe.Add(a, uint32(r-8))) = j
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(i+H))) = uint8(ay)
	I = F - 1
	if I != 0 {
		r = r + 16
		v = v + 4
		F = I
		goto z
	}
	goto p
A:
	base.MemoryCopy(m, H, G, i)
	goto B
r:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aK == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aL - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
s:
	base.MemoryCopy(m, T, S, k)
	goto t
u:
	base.MemoryCopy(m, W, l0, l1)
	goto v
w:
	aT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	Y = 1
	aU = *(*int32)(unsafe.Add(a, uint32(s)+16))
	o = aU
	t = Y
	Z = X
C:
	aa = o + 8
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if ab != 0 {
		goto D
	}
	af = t
E:
	ag = Z - 1
	if ag != 0 {
		o = aT<<(uint(Y)%32)&8 ^ 24 + o
		t = af
		Z = ag
		goto C
	}
	goto x
D:
	e = d + t<<4
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if ab != 10 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ae&65280 == 0 {
		goto i
	}
	z = ad
G:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aX + 1
i:
	af = t + 1
	goto E
F:
	aV = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if ac&65280 != 0 {
		z = p
		goto G
	}
	goto i
y:
	q = d
	al = y + 1
H:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(q+9))))
	if a8 == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	an = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	if an != 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
j:
	ao = al - 1
	if ao != 0 {
		q = q + 16
		al = ao
		goto H
	}
	goto g
	goto g
}
func Fn6112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, c, a5, a6, a7, a8, a9, g, o, Q, p, ba, q, bb, bc, R int32
	var bd, S, h, T, U, V, r, i, be, bf, bg, W, bh, X, Y, Z int32
	var aa, j, bi, bj, bk, bl, ab, bm, bn, ac, ad, ae, bo, af, bp, s int32
	var bq, ag, ah, br, ai, aj, bs, bt, bu, ak, b, e, al, am, bv, bw int32
	var t, an, u, bx, v, by, bz, ao, bA, ap, aq, ar, as, bB, bC, w int32
	var at, x, bD, y, bE, bF, au, bG, av, aw, ax, ay, bH, bI, bJ, bK int32
	var bL, az, k, z, aA, A, bM, B, bN, bO, aB, bP, aC, C, aD, aE int32
	var bQ, aF, l, D, aG, E, bR, F, bS, bT, aH, bU, aI, G, aJ, aK int32
	var bV, aL, bW, f, H, n, I, aM, J, bX, K, bY, bZ, aN, b0, aO int32
	var aP, aQ, aR, aS, b1, b2, aT, b3, aU, L, b4, d, aV, N, aW, O int32
	var b5, P, b6, b7, aX, b8, aY, aZ, a0, a1, b9, ca, cb, a2, cc, a3 int32
	var cd int32
	var ce int64
	var cf float64
	_, _, _, _, _, _, _, _, _ = bb, bf, bj, by, bE, bN, bS, bY, b6
	a4 = m.G0
	c = a4 - 32
	m.G0 = c
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a5 == 11 {
		goto i
	}
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if a9 != 0 {
		goto k
	}
l:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ac&4 != 0 {
		goto m
	}
	ad = 8907126
n:
	if ac&1 != 0 {
		goto o
	}
	ae = ad
p:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	if bo&32 != 0 {
		goto q
	}
	af = 9357320
r:
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if bp&33554431 == 0 {
		goto f
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l2)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ce
	s = Fn9856(m, c+24)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	e = s
	al = 0
	am = s + 16
s:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = l3
	Fn11749(m, l0, 9291705, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch bw - 2 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	}
	aL = Fn11655(m, l2)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	f = aL
	H = aL
z:
	n = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I != 0 {
		goto A
	}
	K = n
B:
	bY = Fn11745(m, l0, K, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aO = K
	aP = aN
	aQ = b0
C:
	if n != 0 {
		goto D
	}
E:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aO
	if f == 0 {
		L = aS
		goto g
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if b1&64 != 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto e
	}
	Fn9443(m, f)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
e:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU != 0 {
		L = aU
		goto g
	}
	P = 3
F:
	b6 = Fn11745(m, l0, P, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = P
	aZ = b8
	a0 = aX
G:
	a1 = aZ + a0
	b9 = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(a1)+18)) = uint8(b9)
	ca = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(a1)+16)) = uint16(ca)
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = aY
	if al != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a2&64 != 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = cc - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto d
	}
	if a2&128 != 0 {
		goto H
	}
	Fn9443(m, e)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
d:
	m.G0 = c + 32
	return
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	a7 = Fn9569(m, l2, l1, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == -1 {
		goto d
	}
	goto j
a:
	return
k:
	g = Fn28022(m, l3)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto I
	}
	q = g
J:
	bb = Fn11745(m, l0, q, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = R
	h = q
	T = bd
K:
	if g != 0 {
		goto L
	}
M:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = h
	V = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	r = *(*int32)(unsafe.Add(a, uint32(V)+12))
	i = r + h
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(be) <= uint32(i) {
		goto N
	}
	X = h
	Y = U
O:
	if r != 0 {
		goto P
	}
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = i
	j = i + 1
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bi) <= uint32(j) {
		goto R
	}
	ab = aa
S:
	bm = 10
	*(*uint8)(unsafe.Add(a, uint32(ab+j+15))) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = j
	goto l
I:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = Q + g
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(p) < uint32(ba) {
		S = o
		h = p
		T = Q
		goto K
	}
	q = p
	goto J
L:
	base.MemoryCopy(m, S+T+16, l3, g)
	goto M
N:
	bf = Fn11745(m, l0, i, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = bh
	Y = W
	goto O
P:
	Z = 16
	base.MemoryCopy(m, X+Y+Z, V+Z, r)
	goto Q
R:
	bj = Fn11745(m, l0, j, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = bl
	goto S
m:
	ad = 8789122
	goto n
o:
	ae = 8970458
	goto p
q:
	af = 9293703
	goto r
f:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ag == 10 {
		goto T
	}
	ai = l2
	aj = ag
U:
	switch aj&255 - 2 {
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
		ak = 8710982
	}
ai:
	b = ak
b:
	e = 0
	al = 1
	am = b
	goto s
V:
	ak = 8705109
	goto ai
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	b = 8493992
	goto b
ag:
	b = 8896023
	goto b
af:
	b = 8891287
	goto b
Z:
	b = 8414685
	goto b
ae:
	b = 8839066
	goto b
ad:
	b = 8839331
	goto b
ab:
	b = 8869551
	goto b
Y:
	b = 8758555
	goto b
X:
	b = 8494133
	goto b
W:
	b = 8459864
	goto b
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	b = bu + 16
	goto b
T:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	ai = ah + 8
	aj = br
	goto U
h:
	O = N + 3
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(b5) {
		aY = O
		aZ = N
		a0 = aW
		goto G
	}
	P = O
	goto F
c:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = d
	N = d
	aW = aV
	goto h
g:
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = b4
	aW = L
	goto h
w:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = 0
	H = bV
	goto z
u:
	bQ = *(*int32)(unsafe.Add(a, _consts[35]))
	aF = *(*int32)(unsafe.Add(a, uint32(bQ)+244))
	l = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		goto aj
	}
	F = l
ak:
	bS = Fn11745(m, l0, F, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = aH
	G = F
	aJ = bU
al:
	if l == 0 {
		d = G
		goto c
	}
	aK = 16
	base.MemoryCopy(m, aI+aJ+aK, aF+aK, l)
	d = G
	goto c
t:
	bL = *(*int32)(unsafe.Add(a, _consts[35]))
	az = *(*int32)(unsafe.Add(a, uint32(bL)+240))
	k = *(*int32)(unsafe.Add(a, uint32(az)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		goto am
	}
	B = k
an:
	bN = Fn11745(m, l0, B, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = aB
	C = B
	aD = bP
ao:
	if k == 0 {
		d = C
		goto c
	}
	aE = 16
	base.MemoryCopy(m, aC+aD+aE, az+aE, k)
	d = C
	goto c
v:
	cf = *(*float64)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn11748(m, l0, cf, bJ, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto e
y:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto ap
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = at + 6
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(x) < uint32(bD) {
		av = at
		aw = x
		ax = w
		goto aq
	}
	y = x
ar:
	bE = Fn11745(m, l0, y, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = bG
	aw = y
	ax = au
aq:
	ay = av + ax
	bH = int32(*(*uint16)(unsafe.Add(a, _consts[37])))
	*(*uint16)(unsafe.Add(a, uint32(ay)+20)) = uint16(bH)
	bI = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = bI
	d = aw
	goto c
x:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == 0 {
		goto as
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = an + 5
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(u) < uint32(bx) {
		ap = an
		aq = u
		ar = t
		goto at
	}
	v = u
au:
	by = Fn11745(m, l0, v, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ap = bA
	aq = v
	ar = ao
at:
	as = ap + ar
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(as)+20)) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bC
	d = aq
	goto c
as:
	v = 5
	goto au
ap:
	y = 6
	goto ar
am:
	aA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = aA + k
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(A) < uint32(bM) {
		aC = z
		C = A
		aD = aA
		goto ao
	}
	B = A
	goto an
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = aG + l
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(E) < uint32(bR) {
		aI = D
		G = E
		aJ = aG
		goto al
	}
	F = E
	goto ak
A:
	aM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = aM + n
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(bX) {
		aO = J
		aP = I
		aQ = aM
		goto C
	}
	K = J
	goto B
D:
	aR = 16
	base.MemoryCopy(m, aP+aQ+aR, H+aR, n)
	goto E
H:
	Fn28045(m, e)
	a = m.M
	goto d
}
func Fn6462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, bP, g, aR, C, bQ, X, bR, aS, aT, h, aU, Y, D, aV, c int32
	var aW, aX, Z, bS, bT, aY, E, bU, aZ, a0, aa, bV, a1, a2, bW, bX int32
	var bY, n, o, ab, a3, a4, a5, a6, a7, ac, bZ, b0, b1, b2, ad, b3 int32
	var a8, a9, ae, ba, bb, af, bc, b4, b5, bd, b6, b7, F, b8, be, p int32
	var ag, ah, bf, f, ai, b9, aj, ak, al, bg, ca, bh, q, am, cb, an int32
	var ao, ap, bi, cc, bj, r, G, cd, aq, ce, bk, ar, H, as, at, bl int32
	var cf, bm, s, bn, cg, bo, bp, au, ch, bq, ci, av, k, cj, I, ck int32
	var aw, cl, br, ax, J, ay, az, bs, cm, bt, t, aA, aB, aC, bu, cn int32
	var bv, u, bw, co, cp, cq, v, K, cr, i, e, cs, L, ct, aD, cu int32
	var bx, cv, by, cw, cx, cy, cz, cA, l, bz, N, O, bA, w, P, cB int32
	var cC, x, cD, bB, aE, aF, bC, cE, bD, Q, j, y, cF, aG, cG, aH int32
	var aI, aJ, bE, cH, bF, z, R, cI, aK, cJ, bG, aL, S, aM, aN, bH int32
	var cK, bI, A, cL, T, bJ, U, aO, bK, B, cM, bL, aP, aQ, bM, cN int32
	var bN, V, b, cO, bO, cP, W int32
	d = 0
	bP = m.G0
	g = bP - 16
	m.G0 = g
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch aR - 4 {
	case 0, 2:
		h = l1
		aU = aR
		Y = l1 + 8
		D = d
		aV = d
		goto F
	default:
	}
	C = Fn11650(m, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if C == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	X = 6
	bR = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aS = int32(uint32(bR&64) >> (uint(X) % 32))
	if aS != 0 {
		goto H
	}
	aT = 262
I:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT
	h = g
	aU = X
	Y = g + 8
	D = C
	aV = aS
F:
	c = l0 - 72
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW != 0 {
		goto J
	}
K:
	Z = 0
	Fn11878(m, Z, 8895068, Z)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aY = bT
	E = Z
L:
	if aY&255 != 4 {
		n = l3
		o = E
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	switch bU - 2 {
	case 0:
		goto M
	case 1:
		n = l3
		o = E
		goto n
	default:
		a1 = E
	}
N:
	n = 0
	o = a1
n:
	ab = l0 - 56
	a3 = 1
	a4 = l0 - 44
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	switch a5 {
	case 0:
		F = o
		goto v
	default:
	case 2:
		a8 = n
		a9 = 0
		ae = o
		ba = a3
		goto w
	case 3:
		goto O
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb != 0 {
		goto P
	}
Q:
	bc = 0
	Fn11878(m, bc, 8895068, bc)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	b = d
a:
	if aV|base.B2i32(h != g) != 0 {
		W = b
		goto o
	}
	cO = *(*int32)(unsafe.Add(a, uint32(D)))
	bO = cO - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		W = b
		goto o
	}
	Fn9443(m, D)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	W = b
o:
	m.G0 = g + 16
	return W
b:
	return 0
G:
	W = d
	goto o
H:
	aT = X
	goto I
J:
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		aY = aU
		E = aX
		goto L
	}
	goto K
R:
	a2 = 0
	bW = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	bX = Fn6406(m, c, bW, a2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	n = a2
	o = bX
	goto n
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ != 0 {
		goto S
	}
T:
	aa = 0
	Fn11878(m, aa, 8895068, aa)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	a1 = aa
	goto N
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a0 != 0 {
		goto R
	}
	goto T
x:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if be == 1 {
		goto U
	}
	if bf&255 == 4 {
		goto V
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if bq == 0 {
		b = d
		goto a
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)))
	av = ci + 16
	k = bq
W:
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cj != 1 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+36))
	ck = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if aw == 0 {
		goto X
	}
	if I == 0 {
		goto p
	}
Y:
	if ck != 0 {
		goto Z
	}
	br = 8
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(I+br)))
	if aw != 0 {
		goto ab
	}
	J = 0
ac:
	if ax == J {
		goto ad
	}
	if ax == 0 {
		goto ae
	}
	if J == 0 {
		goto af
	}
	ay = ax
	az = J
ag:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bs != cm {
		goto ah
	}
	bt = 1
	if bs != 0 {
		ay = ay + bt
		az = az + bt
		goto ag
	}
	t = 1
e:
	if t == 0 {
		goto p
	}
y:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aA == av {
		goto ai
	}
	if aA == 0 {
		goto aj
	}
	if av == 0 {
		goto ak
	}
	aB = aA
	aC = av
al:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bu != cn {
		goto am
	}
	bv = 1
	if bu != 0 {
		aB = aB + bv
		aC = aC + bv
		goto al
	}
	u = 1
f:
	if u != 0 {
		bA = k
		goto z
	}
p:
	bw = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if bw != 0 {
		k = bw
		goto W
	}
	b = 0
	goto a
v:
	if F == 0 {
		b = d
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+44))
	be = n
	p = b8
	ag = F
	ah = a3
	goto x
w:
	if ae != 0 {
		be = a8
		p = a9
		ag = ae
		ah = ba
		goto x
	}
	b = d
	goto a
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6 != 0 {
		goto an
	}
ao:
	ac = 0
	Fn11878(m, ac, 8895068, ac)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	ad = ac
ap:
	b3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a8 = 1
	a9 = ad
	ae = ad
	ba = base.B2i32(b3 == 0)
	goto w
aq:
	b0 = *(*int32)(unsafe.Add(a, uint32(a7)+44))
	b1 = Fn6406(m, c, b0, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	ad = b1
	goto ap
an:
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 != 0 {
		goto aq
	}
	goto ao
ar:
	if a5 == 1 {
		goto as
	}
	bd = af
at:
	b6 = Fn6406(m, c, bd, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	F = b6
	goto v
P:
	af = *(*int32)(unsafe.Add(a, uint32(bb)))
	if af != 0 {
		goto ar
	}
	goto Q
as:
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bd = b5
	goto at
c:
	b = 0
	goto a
g:
	aO = 1
	if l2 != aO {
		b = aO
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if bK == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(bK)+40))
	if B == 0 {
		goto c
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cM == 0 {
		goto c
	}
	bL = 9213763
	if B == bL {
		goto au
	}
	if B == 0 {
		goto av
	}
	aP = B
	aQ = bL
aw:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bM != cN {
		goto ax
	}
	bN = 1
	if bM != 0 {
		aP = aP + bN
		aQ = aQ + bN
		goto aw
	}
	V = 1
q:
	if V == 0 {
		b = aO
		goto a
	}
	goto c
ay:
	if p == 0 {
		b = d
		goto a
	}
	j = 0
	y = p
az:
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	if cF < j {
		b = d
		goto a
	}
	if ah == 0 {
		goto aA
	}
aB:
	R = *(*int32)(unsafe.Add(a, uint32(y)+36))
	cI = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if aK == 0 {
		goto aC
	}
	if R == 0 {
		T = j
		goto r
	}
aD:
	if cI != 0 {
		goto aE
	}
	bG = 8
aF:
	aL = *(*int32)(unsafe.Add(a, uint32(R+bG)))
	if aK != 0 {
		goto aG
	}
	S = 0
aH:
	if aL == S {
		goto aI
	}
	if aL == 0 {
		goto aJ
	}
	if S == 0 {
		goto aK
	}
	aM = aL
	aN = S
aL:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if bH != cK {
		goto aM
	}
	bI = 1
	if bH != 0 {
		aM = aM + bI
		aN = aN + bI
		goto aL
	}
	A = 1
h:
	if A == 0 {
		T = j
		goto r
	}
A:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == cL {
		U = y
		goto g
	}
	T = j + 1
r:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if bJ != 0 {
		j = T
		y = bJ
		goto az
	}
	b = d
	goto a
U:
	if bf&255 == 4 {
		goto ay
	}
	if p == 0 {
		b = d
		goto a
	}
	f = p
aN:
	if ah == 0 {
		goto aO
	}
aP:
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	an = cb + 16
	if am == an {
		goto aQ
	}
	if am == 0 {
		goto aR
	}
	if an == 0 {
		goto aS
	}
	ao = am
	ap = an
aT:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bi != cc {
		goto aU
	}
	bj = 1
	if bi != 0 {
		ao = ao + bj
		ap = ap + bj
		goto aT
	}
	r = 1
i:
	if r == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cd = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if aq == 0 {
		goto aV
	}
	if G == 0 {
		goto s
	}
aW:
	if cd != 0 {
		goto aX
	}
	bk = 8
aY:
	ar = *(*int32)(unsafe.Add(a, uint32(G+bk)))
	if aq != 0 {
		goto aZ
	}
	H = 0
a0:
	if ar == H {
		goto a1
	}
	if ar == 0 {
		goto a2
	}
	if H == 0 {
		goto a3
	}
	as = ar
	at = H
a4:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bl != cf {
		goto a5
	}
	bm = 1
	if bl != 0 {
		as = as + bm
		at = at + bm
		goto a4
	}
	s = 1
j:
	if s != 0 {
		U = f
		goto g
	}
s:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bn != 0 {
		f = bn
		goto aN
	}
	b = 0
	goto a
aO:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	aj = b9 + 16
	if ai == aj {
		goto a6
	}
	if ai == 0 {
		goto a7
	}
	if aj == 0 {
		goto a8
	}
	ak = ai
	al = aj
a9:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bg != ca {
		goto ba
	}
	bh = 1
	if bg != 0 {
		ak = ak + bh
		al = al + bh
		goto a9
	}
	q = 1
k:
	if q == 0 {
		goto s
	}
	goto aP
a6:
	q = 1
	goto k
a7:
	q = 0
	goto k
a8:
	q = 0
	goto k
ba:
	q = 0
	goto k
aQ:
	r = 1
	goto i
aR:
	r = 0
	goto i
aS:
	r = 0
	goto i
aU:
	r = 0
	goto i
aV:
	if G == 0 {
		U = f
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ce != 0 {
		goto aW
	}
	U = f
	goto g
aX:
	bk = 12
	goto aY
aZ:
	H = aq + 16
	goto a0
a1:
	s = 1
	goto j
a2:
	s = 0
	goto j
a3:
	s = 0
	goto j
a5:
	s = 0
	goto j
z:
	w = 1
	if l2 != w {
		b = w
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if P == 0 {
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if cB != 3 {
		b = w
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if cC != 0 {
		b = w
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(P)+40))
	if x == 0 {
		goto c
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cD == 0 {
		goto c
	}
	bB = 9213763
	if x == bB {
		goto bb
	}
	if x == 0 {
		goto bc
	}
	aE = x
	aF = bB
bd:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bC != cE {
		goto be
	}
	bD = 1
	if bC != 0 {
		aE = aE + bD
		aF = aF + bD
		goto bd
	}
	Q = 1
t:
	if Q != 0 {
		goto c
	}
	b = w
	goto a
u:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cr != 0 {
		goto bf
	}
	if K != 0 {
		O = 0
		goto B
	}
	O = v
B:
	if O == 0 {
		b = d
		goto a
	}
	bA = O
	goto z
bg:
	co = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	cp = Fn6406(m, c, co, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	v = cp
	goto u
V:
	cg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cg != 2 {
		v = ag
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if bo != 0 {
		goto bh
	}
bi:
	au = 0
	Fn11878(m, au, 8895068, au)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	v = au
	goto u
bh:
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp != 0 {
		goto bg
	}
	goto bi
X:
	if I == 0 {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if cl != 0 {
		goto Y
	}
	goto y
Z:
	br = 12
	goto aa
ab:
	J = aw + 16
	goto ac
ad:
	t = 1
	goto e
ae:
	t = 0
	goto e
af:
	t = 0
	goto e
ah:
	t = 0
	goto e
ai:
	u = 1
	goto f
aj:
	u = 0
	goto f
ak:
	u = 0
	goto f
am:
	u = 0
	goto f
l:
	O = N
	goto B
bj:
	i = v
	e = 0
bk:
	if K < 0 {
		goto C
	}
	if e <= K {
		goto C
	}
	N = i
	goto l
bf:
	if v != 0 {
		goto bj
	}
	N = 0
	goto l
bl:
	N = 0
	goto l
C:
	cs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cs != 1 {
		l = e
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+36))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aD == 0 {
		goto bm
	}
	if L == 0 {
		l = e
		goto d
	}
bn:
	if ct != 0 {
		goto bo
	}
	bx = 8
bp:
	cv = *(*int32)(unsafe.Add(a, uint32(L+bx)))
	if aD != 0 {
		goto bq
	}
	by = 0
br:
	cw = Fn12692(m, cv, by)
	a = m.M
	if cw == 0 {
		l = e
		goto d
	}
D:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	switch cx - 1 {
	case 0:
		goto bs
	case 1:
		goto E
	default:
		l = e
	}
d:
	bz = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bz != 0 {
		i = bz
		e = l
		goto bk
	}
	goto bl
bm:
	if L == 0 {
		goto D
	}
	cu = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if cu != 0 {
		goto bn
	}
	goto D
bo:
	bx = 12
	goto bp
bq:
	by = aD + 16
	goto br
E:
	if K == e {
		goto bt
	}
	l = e + 1
	goto d
bs:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cA = Fn12692(m, cy, cz+16)
	a = m.M
	if cA == 0 {
		l = e
		goto d
	}
	goto E
bt:
	N = i
	goto l
bb:
	Q = 1
	goto t
bc:
	Q = 0
	goto t
be:
	Q = 0
	goto t
aA:
	aG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	aH = cG + 16
	if aG == aH {
		goto bu
	}
	if aG == 0 {
		goto bv
	}
	if aH == 0 {
		goto bw
	}
	aI = aG
	aJ = aH
bx:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bE != cH {
		goto by
	}
	bF = 1
	if bE != 0 {
		aI = aI + bF
		aJ = aJ + bF
		goto bx
	}
	z = 1
m:
	if z == 0 {
		T = j
		goto r
	}
	goto aB
bu:
	z = 1
	goto m
bv:
	z = 0
	goto m
bw:
	z = 0
	goto m
by:
	z = 0
	goto m
aC:
	if R == 0 {
		goto A
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if cJ != 0 {
		goto aD
	}
	goto A
aE:
	bG = 12
	goto aF
aG:
	S = aK + 16
	goto aH
aI:
	A = 1
	goto h
aJ:
	A = 0
	goto h
aK:
	A = 0
	goto h
aM:
	A = 0
	goto h
au:
	V = 1
	goto q
av:
	V = 0
	goto q
ax:
	V = 0
	goto q
}
func Fn6463(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aD, by, f, aE, y, bz, O, bA, aF, aG, g, aH, P, z, aI, b int32
	var aJ, aK, Q, bB, bC, aL, A, bD, aM, aN, R, bE, aO, aP, bF, bG int32
	var bH, n, o, S, aQ, aR, aS, aT, aU, T, bI, bJ, bK, bL, U, bM int32
	var aV, aW, V, aX, aY, W, aZ, bN, bO, a0, bP, bQ, B, bR, a1, p int32
	var C, X, a2, a3, a4, Y, bS, a5, a6, d, a7, Z, bT, aa, ab, ac int32
	var a8, bU, a9, q, ad, bV, ae, af, ag, ba, bW, bb, r, D, bX, ah int32
	var bY, bc, ai, E, aj, ak, bd, bZ, be, s, b0, b1, b2, b3, bf, bg int32
	var al, b4, b5, b6, b7, t, F, b8, h, c, b9, G, ca, am, cb, bh int32
	var cc, bi, cd, ce, cf, cg, ch, k, bj, H, l, ci, cj, ck, bk, e int32
	var bl, cl, an, cm, ao, ap, aq, bm, cn, bn, u, I, co, ar, cp, bo int32
	var as, J, at, au, bp, cq, bq, v, cr, cs, ct, i, j, cu, av, cv int32
	var aw, ax, ay, br, cw, bs, w, K, cx, az, cy, bt, aA, L, aB, aC int32
	var bu, cz, bv, x, cA, cB, cC, cD, N, bw, cE, bx, cF int32
	aD = 0
	by = m.G0
	f = by - 16
	m.G0 = f
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch aE - 4 {
	case 0, 2:
		g = l1
		aH = aE
		P = l1 + 8
		z = aD
		aI = aD
		goto C
	default:
	}
	y = Fn11650(m, l1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if y == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	O = 6
	bA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aF = int32(uint32(bA&64) >> (uint(O) % 32))
	if aF != 0 {
		goto D
	}
	aG = 262
E:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aG
	g = f
	aH = O
	P = f + 8
	z = y
	aI = aF
C:
	b = l0 - 72
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aJ != 0 {
		goto F
	}
G:
	Q = 0
	Fn11878(m, Q, 8895068, Q)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aL = bC
	A = Q
H:
	if aL&255 != 4 {
		n = l2
		o = A
		goto p
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	switch bD - 2 {
	case 0:
		goto I
	case 1:
		n = l2
		o = A
		goto p
	default:
		aO = A
	}
J:
	n = 0
	o = aO
p:
	S = l0 - 56
	aQ = 1
	aR = l0 - 44
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	switch aS {
	case 0:
		B = o
		goto r
	default:
	case 2:
		aV = n
		aW = 0
		V = o
		aX = aQ
		goto s
	case 3:
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	if aY != 0 {
		goto L
	}
M:
	aZ = 0
	Fn11878(m, aZ, 8895068, aZ)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
b:
	if aI|base.B2i32(g != f) != 0 {
		goto o
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = cE - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto o
	}
	Fn9443(m, z)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
o:
	m.G0 = f + 16
	return
a:
	return
D:
	aG = O
	goto E
F:
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK != 0 {
		aL = aH
		A = aK
		goto H
	}
	goto G
N:
	aP = 0
	bF = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	bG = Fn6406(m, b, bF, aP)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	n = aP
	o = bG
	goto p
I:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if aM != 0 {
		goto O
	}
P:
	R = 0
	Fn11878(m, R, 8895068, R)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aO = R
	goto J
O:
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN != 0 {
		goto N
	}
	goto P
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if a2 == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if a3 == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if a4 == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if Y == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	a5 = bS + 1
	if a5 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = a5
c:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if a1 == 1 {
		goto Q
	}
	if a6&255 == 4 {
		goto R
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if bk == 0 {
		goto b
	}
	e = bk
S:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cl == 3 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = cm + 16
	if an == ao {
		goto T
	}
	if an == 0 {
		goto U
	}
	if ao == 0 {
		goto V
	}
	ap = an
	aq = ao
W:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bm != cn {
		goto X
	}
	bn = 1
	if bm != 0 {
		ap = ap + bn
		aq = aq + bn
		goto W
	}
	u = 1
f:
	if u == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+36))
	co = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if ar == 0 {
		goto Y
	}
	if I == 0 {
		goto d
	}
Z:
	if co != 0 {
		goto aa
	}
	bo = 8
ab:
	as = *(*int32)(unsafe.Add(a, uint32(I+bo)))
	if ar != 0 {
		goto ac
	}
	J = 0
ad:
	if as == J {
		goto ae
	}
	if as == 0 {
		goto af
	}
	if J == 0 {
		goto ag
	}
	at = as
	au = J
ah:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bp != cq {
		goto ai
	}
	bq = 1
	if bp != 0 {
		at = at + bq
		au = au + bq
		goto ah
	}
	v = 1
g:
	if v == 0 {
		goto d
	}
u:
	Fn12516(m, e)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if cs != 0 {
		goto d
	}
	Fn401(m, e)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
d:
	if bl != 0 {
		e = bl
		goto S
	}
	goto b
r:
	if B == 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(B)+44))
	a1 = n
	p = bR
	C = B
	X = aQ
	goto t
s:
	if V != 0 {
		a1 = aV
		p = aW
		C = V
		X = aX
		goto t
	}
	goto b
K:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if aT != 0 {
		goto aj
	}
ak:
	T = 0
	Fn11878(m, T, 8895068, T)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	U = T
al:
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	aV = 1
	aW = U
	V = U
	aX = base.B2i32(bM == 0)
	goto s
am:
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	bK = Fn6406(m, b, bJ, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	U = bK
	goto al
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU != 0 {
		goto am
	}
	goto ak
an:
	if aS == 1 {
		goto ao
	}
	a0 = W
ap:
	bP = Fn6406(m, b, a0, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	B = bP
	goto r
L:
	W = *(*int32)(unsafe.Add(a, uint32(aY)))
	if W != 0 {
		goto an
	}
	goto M
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	a0 = bO
	goto ap
aq:
	if p == 0 {
		goto b
	}
	i = p
	j = 0
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if cu < j {
		goto b
	}
	if X == 0 {
		goto as
	}
at:
	K = *(*int32)(unsafe.Add(a, uint32(i)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	az = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if az == 0 {
		goto au
	}
	if K == 0 {
		N = j
		goto q
	}
av:
	if cx != 0 {
		goto aw
	}
	bt = 8
ax:
	aA = *(*int32)(unsafe.Add(a, uint32(K+bt)))
	if az != 0 {
		goto ay
	}
	L = 0
az:
	if aA == L {
		goto aA
	}
	if aA == 0 {
		goto aB
	}
	if L == 0 {
		goto aC
	}
	aB = aA
	aC = L
aD:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bu != cz {
		goto aE
	}
	bv = 1
	if bu != 0 {
		aB = aB + bv
		aC = aC + bv
		goto aD
	}
	x = 1
h:
	if x == 0 {
		N = j
		goto q
	}
v:
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if cA == j {
		goto aF
	}
	N = j + 1
q:
	bw = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if bw != 0 {
		i = bw
		j = N
		goto ar
	}
	goto b
Q:
	if a6&255 == 4 {
		goto aq
	}
	if p == 0 {
		goto b
	}
	d = p
aG:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if X == 0 {
		goto aH
	}
aI:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = bV + 16
	if ad == ae {
		goto aJ
	}
	if ad == 0 {
		goto aK
	}
	if ae == 0 {
		goto aL
	}
	af = ad
	ag = ae
aM:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ba != bW {
		goto aN
	}
	bb = 1
	if ba != 0 {
		af = af + bb
		ag = ag + bb
		goto aM
	}
	r = 1
i:
	if r == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bX = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0-52)))
	if ah == 0 {
		goto aO
	}
	if D == 0 {
		goto j
	}
aP:
	if bX != 0 {
		goto aQ
	}
	bc = 8
aR:
	ai = *(*int32)(unsafe.Add(a, uint32(D+bc)))
	if ah != 0 {
		goto aS
	}
	E = 0
aT:
	if ai == E {
		goto aU
	}
	if ai == 0 {
		goto aV
	}
	if E == 0 {
		goto aW
	}
	aj = ai
	ak = E
aX:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bd != bZ {
		goto aY
	}
	be = 1
	if bd != 0 {
		aj = aj + be
		ak = ak + be
		goto aX
	}
	s = 1
k:
	if s == 0 {
		goto j
	}
w:
	Fn12516(m, d)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1 != 0 {
		goto b
	}
	Fn401(m, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
j:
	if a7 != 0 {
		d = a7
		goto aG
	}
	goto b
aH:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(S)))
	aa = bT + 16
	if Z == aa {
		goto aZ
	}
	if Z == 0 {
		goto a0
	}
	if aa == 0 {
		goto a1
	}
	ab = Z
	ac = aa
a2:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a8 != bU {
		goto a3
	}
	a9 = 1
	if a8 != 0 {
		ab = ab + a9
		ac = ac + a9
		goto a2
	}
	q = 1
l:
	if q == 0 {
		goto j
	}
	goto aI
aZ:
	q = 1
	goto l
a0:
	q = 0
	goto l
a1:
	q = 0
	goto l
a3:
	q = 0
	goto l
aJ:
	r = 1
	goto i
aK:
	r = 0
	goto i
aL:
	r = 0
	goto i
aN:
	r = 0
	goto i
aO:
	if D == 0 {
		goto w
	}
	bY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bY != 0 {
		goto aP
	}
	goto w
aQ:
	bc = 12
	goto aR
aS:
	E = ah + 16
	goto aT
aU:
	s = 1
	goto k
aV:
	s = 0
	goto k
aW:
	s = 0
	goto k
aY:
	s = 0
	goto k
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b3 != 2 {
		t = C
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	if bf != 0 {
		goto a4
	}
a5:
	al = 0
	Fn11878(m, al, 8895068, al)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	t = al
x:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if b8 != 0 {
		goto a6
	}
	if F != 0 {
		l = 0
		goto y
	}
	l = t
y:
	if l == 0 {
		goto b
	}
	Fn12516(m, l)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if cj != 0 {
		goto b
	}
	Fn401(m, l)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
a7:
	b5 = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	b6 = Fn6406(m, b, b5, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	t = b6
	goto x
a4:
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg != 0 {
		goto a7
	}
	goto a5
m:
	l = H
	goto y
a8:
	h = t
	c = 0
a9:
	if F < 0 {
		goto z
	}
	if c <= F {
		goto z
	}
	H = h
	goto m
a6:
	if t != 0 {
		goto a8
	}
	H = 0
	goto m
ba:
	H = 0
	goto m
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b9 != 1 {
		k = c
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+24))
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if am == 0 {
		goto bb
	}
	if G == 0 {
		k = c
		goto e
	}
bc:
	if ca != 0 {
		goto bd
	}
	bh = 8
be:
	cc = *(*int32)(unsafe.Add(a, uint32(G+bh)))
	if am != 0 {
		goto bf
	}
	bi = 0
bg:
	cd = Fn12692(m, cc, bi)
	a = m.M
	if cd == 0 {
		k = c
		goto e
	}
A:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch ce - 1 {
	case 0:
		goto bh
	case 1:
		goto B
	default:
		k = c
	}
e:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if bj != 0 {
		h = bj
		c = k
		goto a9
	}
	goto ba
bb:
	if G == 0 {
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cb != 0 {
		goto bc
	}
	goto A
bd:
	bh = 12
	goto be
bf:
	bi = am + 16
	goto bg
B:
	if F == c {
		goto bi
	}
	k = c + 1
	goto e
bh:
	cf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ch = Fn12692(m, cf, cg+16)
	a = m.M
	if ch == 0 {
		k = c
		goto e
	}
	goto B
bi:
	H = h
	goto m
T:
	u = 1
	goto f
U:
	u = 0
	goto f
V:
	u = 0
	goto f
X:
	u = 0
	goto f
Y:
	if I == 0 {
		goto u
	}
	cp = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if cp != 0 {
		goto Z
	}
	goto u
aa:
	bo = 12
	goto ab
ac:
	J = ar + 16
	goto ad
ae:
	v = 1
	goto g
af:
	v = 0
	goto g
ag:
	v = 0
	goto g
ai:
	v = 0
	goto g
as:
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(S)))
	aw = cv + 16
	if av == aw {
		goto bj
	}
	if av == 0 {
		goto bk
	}
	if aw == 0 {
		goto bl
	}
	ax = av
	ay = aw
bm:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if br != cw {
		goto bn
	}
	bs = 1
	if br != 0 {
		ax = ax + bs
		ay = ay + bs
		goto bm
	}
	w = 1
n:
	if w == 0 {
		N = j
		goto q
	}
	goto at
bj:
	w = 1
	goto n
bk:
	w = 0
	goto n
bl:
	w = 0
	goto n
bn:
	w = 0
	goto n
au:
	if K == 0 {
		goto v
	}
	cy = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if cy != 0 {
		goto av
	}
	goto v
aw:
	bt = 12
	goto ax
ay:
	L = az + 16
	goto az
aA:
	x = 1
	goto h
aB:
	x = 0
	goto h
aC:
	x = 0
	goto h
aE:
	x = 0
	goto h
aF:
	Fn12516(m, i)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)))
	if cC != 0 {
		goto b
	}
	Fn401(m, i)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7206(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, av, l, h, aw, z, ax, A, B, i, ay, G, H, az, I, J int32
	var aA, aB, aC, K, c, aD, aE, L, aF, d, N, aG, aH, e, q, aI int32
	var aJ, aK, aL, O, aM, P, aN, t, Q, aO, aP, R, S, aQ, T, aR int32
	var aS, aT, aU, aV, aW, U, aX, f, aY, aZ, u, V, W, a0, a1, n int32
	var C, r, X, a2, Y, a3, o, D, a4, a5, a6, Z, E, aa, ab, ac int32
	var a7, v, ad, ae, a8, b, a9, ba, af, bb, j, ag, ah, ai, bc, k int32
	var g, bd, aj, be, ak, al, bf, s, bg, bh, bi, bj, bk, bl, bm, bn int32
	var am, bo, an, bp, bq, br, bs, bt, bu, ao, ap, p, w, aq, ar, as int32
	var F, bv, bw, bx, at, by int32
	var au, bz, x, bA, bB int64
	_, _ = bt, bw
	y = 0
	av = m.G0
	l = av - 32
	m.G0 = l
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if aw&8 != 0 {
		goto j
	}
	if h != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
b:
	m.G0 = l + 32
	return
j:
	z = 0
	Fn9530(m, 10, h, z, z, z)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto b
	}
c:
	return
k:
	A = l0 + 48
	B = y
	i = A
	au = 0
l:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	if ay != 7 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(aE)+24)))
	x = au + bz
	L = B + 1
	if h != L {
		B = L
		i = i + 16
		au = x
		goto l
	}
	if 33554432 <= uint64(x) {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(A)))
	if h != 2 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aG == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if aH != 0 {
		goto d
	}
	e = d
	q = A
p:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aI&4 != 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if P != 0 {
		goto r
	}
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if T&65280 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aR + 1
	goto b
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if G == 10 {
		goto t
	}
	I = i
	J = G
u:
	switch J&255 - 2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8, 9, 13, 15:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	case 14:
		goto H
	case 16:
		goto I
	case 17:
		goto J
	default:
		K = 8710982
	}
K:
	c = K
a:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	Fn9537(m, B+1, 8678550, l+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	goto b
I:
	K = 8705109
	goto K
w:
	c = 8780740
	goto a
v:
	c = 8800673
	goto a
D:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	c = 8493992
	goto a
H:
	c = 8896023
	goto a
G:
	c = 8891287
	goto a
A:
	c = 8414685
	goto a
F:
	c = 8839066
	goto a
E:
	c = 8839331
	goto a
C:
	c = 8869551
	goto a
z:
	c = 8758555
	goto a
y:
	c = 8494133
	goto a
x:
	c = 8459864
	goto a
B:
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	c = aC + 16
	goto a
t:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	I = H + 8
	J = az
	goto u
n:
	*(*int32)(unsafe.Add(a, uint32(l))) = 33554432
	Fn11878(m, 0, 8431914, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	goto b
d:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aS&4 != 0 {
		goto L
	}
	b = Fn11264(m, base.I32_wrap_i64(x))
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	Fn11272(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if af == 0 {
		p = b
		w = y
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = bb
	ag = af * 24
M:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if ah == 0 {
		goto g
	}
	if ah != 10 {
		k = j
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bc != 1 {
		k = j
		goto h
	}
	k = ai + 8
h:
	g = *(*int32)(unsafe.Add(a, uint32(j+20)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if bd != 0 {
		goto N
	}
O:
	if g != 0 {
		goto P
	}
	bt = Fn11309(m, b, k)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
g:
	ao = 24
	ap = ag - ao
	if ap != 0 {
		j = j + ao
		ag = ap
		goto M
	}
	p = b
	w = y
e:
	if h != 1 {
		goto Q
	}
R:
	if w == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = by + 1
	goto b
o:
	e = N
	q = l0 - -64
	goto p
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aJ != aK {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if O&65280 == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
	goto b
r:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	t = aN + 20
	Q = P * 24
S:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(t-12))))
	if aO != 0 {
		goto T
	}
U:
	R = 24
	S = Q - R
	if S != 0 {
		t = t + R
		Q = S
		goto S
	}
	goto s
T:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if aP == 0 {
		goto d
	}
	goto U
L:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aT != aU {
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if aV == 0 {
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aW&192 != 0 {
		goto f
	}
	U = 1
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX == U {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
		*(*int32)(unsafe.Add(a, uint32(l1))) = d
		p = d
		w = U
		goto e
	}
f:
	f = Fn11264(m, base.I32_wrap_i64(x))
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn11270(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+20))
	V = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if V != 0 {
		goto V
	}
	v = u
	ad = u
W:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a8 + (v - ad)
	p = f
	w = ae
	goto e
V:
	W = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = a0
	C = u
	r = a1 + u<<(uint(W)%32)
	X = V << (uint(W) % 32)
X:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	switch a2 {
	case 0:
		E = C
		aa = r
		goto Y
	default:
	case 10:
		goto Z
	}
	o = n
i:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if a4 != 0 {
		goto aa
	}
	Z = D
ab:
	bA = *(*int64)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	E = C + 1
	aa = r + 16
Y:
	ab = 16
	ac = X - ab
	if ac != 0 {
		n = n + ab
		C = E
		r = aa
		X = ac
		goto X
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = E
	ad = a7
	goto W
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a3 != 1 {
		o = n
		goto i
	}
	o = Y + 8
	goto i
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = a6
	goto ab
N:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = be + 1
	goto O
P:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 1
	bB = *(*int64)(unsafe.Add(a, uint32(k)))
	al = ak * 24
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	s = al + bf
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(s))) = bB
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bh&64 != 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi & -17
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bj&64 == 0 {
		goto ad
	}
ae:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bl == 0 {
		bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
		bn = Fn11775(m, g+16, bm)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = bn
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = am
	bo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = (am | bo) << 2
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(an+bp)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(br+an))) = al
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs + 1
	goto g
ad:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bk + 1
	goto ae
Q:
	aq = 2
	if uint32(h) <= uint32(aq) {
		goto af
	}
	ar = h
ag:
	as = ar - 1
	F = l0 - -64
ah:
	bv = *(*int32)(unsafe.Add(a, uint32(F)))
	bw = Fn7203(m, p, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	at = as - 1
	if at != 0 {
		as = at
		F = F + 16
		goto ah
	}
	goto R
af:
	ar = aq
	goto ag
}
func Fn7529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, ax, b, r, n, c, ay, j, B, C, az, D, E, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, F, s, aK, aL, aM, G, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, H, I, aX, J, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, o, k, t, K, L, N, a9, O, P, Q int32
	var R, S, u, T, U, V, W, ba, X, v, Y, Z, aa, bb, ab, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, ac, w, x, bm, bn, bo, bp int32
	var bq, l, br, p, bs, d, h, e, ad, ae, af, bt, ag, ah, bu, bv int32
	var bw, bx, g, i, f, ai, aj, ak, by, al, am, bz, bA, bB, bC, bD int32
	var bE, bF, bG, q int32
	var an, ao, bH, bI, bJ, bK, bL, ap, aq, ar, bM, bN, bO, bP, bQ, bR int64
	var bS, as, bT, at, au, av, bU, bV, bW, bX, bY, bZ, b0, aw, y, z int64
	var b1, b2 int64
	_, _, _, _ = aL, br, bB, bF
	A = 0
	ax = m.G0
	b = ax - 704
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = A
	r = -1
	if l3 == A {
		q = r
		goto d
	}
	n = 0
	c = Fn7525(m, l0, l1, n, l4, n, b+700, n, n)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+700))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 420
	B = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if B != 0 {
		goto n
	}
	C = 9216739
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	Fn9252(m, c, 9351360, b - -64)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(D)
	E = 32768
	aA = Fn9249(m, c, b+176, 511, D)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		s = E
		goto i
	}
p:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if 9 < uint32((aC-48)&255) {
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if 9 < uint32((aD-48)&255) {
		goto e
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+178)))
	if 9 < uint32((aE-48)&255) {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+179)))
	if aF == 32 {
		goto q
	}
e:
	aG = Fn9249(m, c, b+176, 511, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto p
	}
	s = E
i:
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aK | s
	aL = Fn9245(m, c, 9352096, 8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(G)
	aN = Fn9249(m, c, b+176, 511, G)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		goto c
	}
r:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if 9 < uint32((aP-48)&255) {
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if 9 < uint32((aQ-48)&255) {
		goto f
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+178)))
	if 9 < uint32((aR-48)&255) {
		goto f
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+179)))
	if aS == 32 {
		goto s
	}
f:
	aT = Fn9249(m, c, b+176, 511, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto r
	}
c:
	if j != 0 {
		goto t
	}
j:
	if c == 0 {
		q = r
		goto d
	}
	bF = Fn9235(m, c, 3)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	q = r
d:
	m.G0 = b + 704
	return q
a:
	return 0
n:
	C = B + 16
	goto o
q:
	aI = Fn28007(m, b+176, 0, 10)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if uint32(aI-300) < 4294967196 {
		goto u
	}
	F = 16457
v:
	s = F
	goto i
u:
	F = 32768
	goto v
s:
	aV = Fn28007(m, b+176, 0, 10)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if uint32(aV-300) < 4294967196 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if H != 0 {
		goto w
	}
	I = 9216739
x:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	Fn9252(m, c, 9351350, b+48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(J)
	aY = Fn9249(m, c, b+176, 511, J)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto k
	}
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if 9 < uint32((a0-48)&255) {
		goto g
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if 9 < uint32((a1-48)&255) {
		goto g
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+178)))
	if 9 < uint32((a2-48)&255) {
		goto g
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+179)))
	if a3 == 32 {
		goto z
	}
g:
	a4 = Fn9249(m, c, b+176, 511, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto y
	}
k:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	if a8&64 == 0 {
		goto c
	}
	an = 0
A:
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = an
	Z = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if Z != 0 {
		goto B
	}
	aa = 9216739
C:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	Fn9252(m, c, 9351340, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+176)) = uint8(ab)
	bc = Fn9249(m, c, b+176, 511, ab)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto b
	}
D:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if 9 < uint32((be-48)&255) {
		goto h
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+177)))
	if 9 < uint32((bf-48)&255) {
		goto h
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+178)))
	if 9 < uint32((bg-48)&255) {
		goto h
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+179)))
	if bh == 32 {
		goto E
	}
h:
	bi = Fn9249(m, c, b+176, 511, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto D
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = -1
F:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = y
	*(*int64)(unsafe.Add(a, uint32(l3)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = y
	z = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = 4096
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	b1 = *(*int64)(unsafe.Add(a, uint32(l3)+48))
	b2 = base.I64_div_s(b1+4095, int64(4096))
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = base.I64_extend32_s(b2)
	bB = Fn9235(m, c, 3)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn8081(m, j)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	q = 0
	goto d
w:
	I = H + 16
	goto x
G:
	o = b + 176 | 4
l:
	k = o + 1
	t = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	K = t & 255
	if K == 32 {
		o = k
		goto l
	}
	if 4294967290 < uint32(t-14) {
		o = k
		goto l
	}
	L = 1
	switch K - 43 {
	case 0:
		N = L
		goto m
	default:
	case 2:
		goto H
	}
	O = k - 1
	P = t
	Q = L
I:
	R = 0
	S = P - 48
	if uint32(S) <= 9 {
		goto J
	}
	v = R
K:
	if Q != 0 {
		goto L
	}
	Y = v
M:
	an = base.I64_extend_i32_s(Y)
	goto A
z:
	a6 = Fn28007(m, b+176, 0, 10)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if 4294967195 < uint32(a6-300) {
		goto G
	}
	goto k
m:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	O = k
	P = a9
	Q = N
	goto I
H:
	N = 0
	goto m
J:
	u = O + 1
	T = S
	U = R
N:
	V = 10
	W = U*V - T
	ba = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	X = ba - 48
	if uint32(X) < uint32(V) {
		u = u + 1
		T = X
		U = W
		goto N
	}
	v = W
	goto K
L:
	Y = 0 - v
	goto M
B:
	aa = Z + 16
	goto C
E:
	bk = Fn28007(m, b+176, 0, 10)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 213 {
		goto b
	}
	ac = b + 176 | 3
O:
	w = ac + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x != 0 {
		goto P
	}
Q:
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 148
	bm = Fn27986(m, w, 8950913, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 6 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo - 1900
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = -1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bp - 1
	bq = m.G0
	l = bq - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	ao = 1000000000
	br = Fn27780(m, 0, ao, l+8)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(l)+8))
	bI = base.I64_div_u_s(bH, ao)
	m.G0 = l + 16
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	p = b + 80
	bJ = *(*int64)(unsafe.Add(a, uint32(b+72)))
	bs = Fn27849(m, bJ, p)
	a = m.M
	if bs < 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = 24460886
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = 0
	d = p
S:
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = -1
	bK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	h = m.G0
	e = h + -64
	m.G0 = e
	bL = Fn27854(m, d)
	a = m.M
	ad = h + -16
	ae = h + -12
	af = h + -8
	Fn27852(m, ad, ae, h+-52, af)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if ah != bu {
		goto T
	}
	ap = 0
U:
	if 0 <= ah {
		goto V
	}
	aq = 0
W:
	ar = bL - (aq + base.I64_extend_i32_s(ag))
	Fn27852(m, ad, ae, h+-52, af)
	a = m.M
	bM = int64(*(*int32)(unsafe.Add(a, uint32(e)+52)))
	bv = Fn27849(m, ar+bM, h+-48)
	a = m.M
	if 0 <= bv {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 61
	as = -1
Y:
	m.G0 = e - -64
	bw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bx + base.I32_wrap_i64(bK-as)
	g = b + 128
	i = m.G0
	f = i + -64
	m.G0 = f
	bT = Fn27854(m, g)
	a = m.M
	ai = i + -16
	aj = i + -12
	ak = i + -8
	Fn27852(m, ai, aj, i+-52, ak)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(f)+12))
	al = *(*int32)(unsafe.Add(a, uint32(f)+52))
	am = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if am != bz {
		goto Z
	}
	at = 0
aa:
	if 0 <= am {
		goto ab
	}
	au = 0
ac:
	av = bT - (au + base.I64_extend_i32_s(al))
	Fn27852(m, ai, aj, i+-52, ak)
	a = m.M
	bU = int64(*(*int32)(unsafe.Add(a, uint32(f)+52)))
	bA = Fn27849(m, av+bU, i+-48)
	a = m.M
	if 0 <= bA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 61
	aw = -1
ae:
	m.G0 = f - -64
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = aw
	goto F
P:
	if uint32((x-58)&255) < 246 {
		ac = w
		goto O
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[41])) = 61
	d = 0
	goto S
T:
	ap = base.I64_extend_i32_s(bt - ag)
	goto U
V:
	aq = ap
	goto W
X:
	bN = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bS
	as = ar
	goto Y
Z:
	at = base.I64_extend_i32_s(by - al)
	goto aa
ab:
	au = at
	goto ac
ad:
	bV = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = b0
	aw = av
	goto ae
t:
	Fn8081(m, j)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn7786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ag, fZ, j, a2, f0, b3, f1, f2, a3, f3, f4, f5, f6, b4, b5, b6 int32
	var b7, a4, H, f7, f8, b8, b9, f9, a5, ga, a6, gb, gc, ca, gd, ge int32
	var a7, gf, gg, cb, cc, gh, I, J, K, L, gi, ah, a8, gj, a9, gk int32
	var ba, u, k, ai, gl, cd, ce, aj, gm, bb, cf, bc, cg, y, gn, d int32
	var gp, e, l, gq, r, ch, bd, ci, gr, cj, ak, N, ck, gs, be, cl int32
	var cm, cn, al, gt, co, cp, bf, cq, gu, cr, am, O, cs, gv, bg, ct int32
	var cu, cv, an, gw, cw, cx, bh, cy, gx, cz, ao, P, cA, gy, bi, cB int32
	var cC, cD, ap, gz, cE, cF, bj, cG, gA, cH, aq, Q, cI, gB, bk, cJ int32
	var cK, cL, gC, cM, gD, cN, p, v, bl, z, cO, cP, cQ, cR, bm, cS int32
	var cT, cU, bn, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, ar, as, bo, at, bp, da, db, gE, bq, dc, dd, R, au, av int32
	var br, de, bs, df, dg, dh, di, dj, A, aw, dk, f, gF, dl, gG, dm int32
	var gH, dn, gI, do, gJ, dp, gK, dq, gL, dr, gM, gN, ds, dt, du, n int32
	var dv, bt, dw, gO, dx, ax, S, dy, gP, bu, dz, dA, dB, ay, gQ, dC int32
	var dD, bv, dE, gR, dF, az, T, dG, gS, bw, dH, dI, dJ, aA, gT, dK int32
	var dL, bx, dM, gU, dN, aB, U, dO, gV, by, dP, dQ, dR, aC, gW, dS int32
	var dT, bz, dU, gX, dV, aD, V, dW, gY, bA, dX, dY, dZ, gZ, b, B int32
	var g0, d0, g1, g, h, g2, s, d1, bB, d2, g3, d3, aE, W, d4, g4 int32
	var bC, d5, d6, d7, aF, g5, d8, d9, bD, ea, g6, eb, aG, X, ec, g7 int32
	var bE, ed, ee, ef, aH, g8, eg, eh, bF, ei, g9, ej, aI, Y, ek, ha int32
	var bG, el, em, en, aJ, hb, eo, ep, bH, eq, hc, er, aK, Z, es, hd int32
	var bI, et, eu, ev, he, ew, hf, ex, q, w, bJ, C, ey, ez, eA, eB int32
	var bK, eC, eD, eE, bL, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, aL, aM, bM, aN, bN, eU, eV, hg, bO, eW, eX, aa int32
	var aO, aP, bP, eY, bQ, eZ, e0, e1, e2, e3, D, aQ, e4, i, hh, e5 int32
	var hi, e6, hj, e7, hk, e8, hl, e9, hm, fa, hn, fb, ho, hp, fc, fd int32
	var fe, o, ff, bR, fg, hq, fh, aR, ab, fi, hr, bS, fj, fk, fl, aS int32
	var hs, fm, fn, bT, fo, ht, fp, aT, ac, fq, hu, bU, fr, fs, ft, aU int32
	var hv, fu, fv, bV, fw, hw, fx, aV, ad, fy, hx, bW, fz, fA, fB, aW int32
	var hy, fC, fD, bX, fE, hz, fF, aX, ae, fG, hA, bY, fH, fI, fJ, hB int32
	var c, E, hC, fK, hD, hE, hF, aY, G, hG, hH, hI, fL, hJ, aZ, x int32
	var hK, fM, fN, hL, bZ, fO, fP, fQ, b0, fR, hM, fS, fT, hN, F, hO int32
	var af, hP, hQ, hR, hS, fU, a0, fV, fW, hT, t, hU, fX, hV, b1, fY int32
	var hW, hX, hY, b2, hZ int32
	var a1, h0, h1, h2, h3, h4, h5 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gs, gv, gy, gB, gP, gS, gV, gY, g4, g7, ha, hd, hr, hu, hx, hA
	ag = 0
	fZ = m.G0
	j = fZ - 80
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(a2-5) <= 4294967292 {
		goto F
	}
	b3 = l0 + 48
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f1 == 9 {
		goto G
	}
H:
	b4 = 1
	b5 = *(*int32)(unsafe.Add(a, _consts[31]))
	if b5 != 0 {
		goto I
	}
	b6 = 9
J:
	if b5 != 0 {
		goto K
	}
	b7 = 14
L:
	I = b6
	J = b3
	K = b4
	L = b7
g:
	Fn9530(m, I, K, 0, L, J)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto c
	}
m:
	m.G0 = j + 80
	return
n:
	fW = *(*int32)(unsafe.Add(a, uint32(j)+76))
	hT = m.G0
	t = hT - 80
	m.G0 = t
	if a0|fW&1 == 0 {
		goto o
	}
	hU = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if hU == 0 {
		goto o
	}
	fX = 0
	Fn9221(m, H, fX, 2, 1, 49, 8701846, fX)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto c
	}
	b2 = -1
p:
	m.G0 = t + 80
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = b2
	Fn9216(m, H)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto c
	}
	goto m
q:
	fU = 0
	a0 = fU
	fV = fU
	goto n
r:
	Fn9213(m)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto c
	}
	goto q
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	Fn9213(m)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto c
	}
	if a8 == 0 {
		goto q
	}
	a9 = j + 12
	gk = m.G0
	ba = 16
	u = gk - ba
	m.G0 = u
	k = j + ba
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = a1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = a1
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = a1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	ai = ah + ba
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if gl == 91 {
		goto M
	}
	bb = Fn28008(m, ai, 58, a8)
	a = m.M
	if bb == 0 {
		goto N
	}
	cf = bb
	bc = ai
	cg = bb + 1
O:
	y = Fn28007(m, cg, 0, 10)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto c
	}
	if 65535 < uint32(y) {
		goto P
	}
	d = Fn9500(m, bc, cf-bc)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto c
	}
	e = j + 24
	l = 0
	gq = m.G0
	r = gq - 16
	switch int32(1) {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 5
	B = -1
d:
	if 0 < B {
		goto S
	}
	g = j + 20
	h = 0
	g2 = m.G0
	s = g2 - 16
	switch h {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 5
	E = -1
e:
	if 0 < E {
		goto V
	}
	hE = Fn8972(m, d, 5, u+12, u+8)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto c
	}
	if hE == 0 {
		goto W
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aZ)))
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	switch hK - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
		fP = x
		fQ = -1
	}
Z:
	b0 = aZ + 4
	fR = fP
aa:
	Fn9443(m, fR)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto c
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b0)))
	if fS != 0 {
		b0 = b0 + 4
		fR = fS
		goto aa
	}
	fT = fQ
ab:
	Fn9443(m, aZ)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto c
	}
	F = fT
f:
	Fn9443(m, d)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto c
	}
	af = F
h:
	m.G0 = u + 16
	if af != -1 {
		goto ac
	}
	Fn9216(m, H)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	Fn8929(m, 0, 2, 8510837, j)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto m
F:
	Fn9529(m, 2, 4)
	a = m.M
	f0 = m.ExcPending
	if f0 == 0 {
		I = 1
		J = ag
		K = ag
		L = 0
		goto g
	}
c:
	return
t:
	a4 = l0 - -64
	H = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if f7 == 6 {
		goto ad
	}
	b8 = 2
	b9 = Fn9547(m, a4, b8)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto c
	}
	if b9 != 0 {
		a5 = b9
		goto u
	}
	I = 9
	J = a4
	K = b8
	L = 4
	goto g
G:
	f2 = *(*int32)(unsafe.Add(a, _consts[42]))
	a3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	f3 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if f2 == f3 {
		goto t
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[43]))
	f5 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if f4 == f5 {
		goto t
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto c
	}
	goto H
I:
	b6 = b4
	goto J
K:
	b7 = 0
	goto L
u:
	ga = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if a2 == 2 {
		goto r
	}
	a6 = l0 + 80
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if gb == 4 {
		goto ae
	}
	ca = 3
	gd = Fn9553(m, a6, j+76, ca)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto c
	}
	if gd != 0 {
		goto v
	}
	I = 9
	J = a6
	K = ca
	L = 0
	goto g
ad:
	f8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = f8
	goto u
v:
	if a2 != 4 {
		goto r
	}
	a7 = l0 + 96
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if gf == 6 {
		goto af
	}
	cb = 4
	cc = Fn9547(m, a7, cb)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto c
	}
	if cc != 0 {
		ah = cc
		goto s
	}
	I = 9
	J = a7
	K = cb
	L = 4
	goto g
ae:
	gc = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = gc
	goto v
af:
	gg = *(*int32)(unsafe.Add(a, uint32(a7)))
	ah = gg
	goto s
M:
	cd = -1
	ce = ah + 17
	aj = Fn28008(m, ce, 93, a8-1)
	a = m.M
	if aj == 0 {
		af = cd
		goto h
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if gm != 58 {
		af = cd
		goto h
	}
	cf = aj
	bc = ce
	cg = aj + 2
	goto O
N:
	af = -1
	goto h
P:
	af = -1
	goto h
a:
	B = b
	goto d
R:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cM == 58 {
		goto ag
	}
	cN = d
ah:
	p = 0
	v = cN
	bl = cM
	z = -1
ai:
	cO = 0
	if base.B2i32(bl&255 == 58)&base.B2i32(z < cO) == cO {
		goto aj
	}
	bn = 1
	cV = 0
	*(*uint16)(unsafe.Add(a, uint32(r|p&7<<(uint(bn)%32)))) = uint16(cV)
	cW = v + bn
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if cX == cV {
		goto ak
	}
	if p != 7 {
		ds = cX
		dt = cW
		du = p
		goto w
	}
al:
	B = 0
	goto d
Q:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	bd = ch - 48
	if 9 < uint32(bd) {
		b = l
		goto a
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if 9 < uint32(ci-48) {
		goto am
	}
	if ch == 48 {
		b = l
		goto a
	}
	gr = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	cj = 48
	ak = gr - cj
	N = 10
	ck = bd*N + ci - cj
	gs = base.B2i32(uint32(ak) < uint32(N))
	if uint32(ak) < uint32(N) {
		goto an
	}
	be = ck
ao:
	if 255 < uint32(be) {
		b = l
		goto a
	}
	if uint32(ak) < uint32(N) {
		goto ap
	}
	cl = 2
aq:
	cm = be
	cn = cl
ar:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cm)
	al = d + cn
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if gt != 46 {
		b = l
		goto a
	}
	co = al + 1
	cp = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	bf = cp - 48
	if 9 < uint32(bf) {
		b = l
		goto a
	}
	cq = int32(*(*int8)(unsafe.Add(a, uint32(al)+2)))
	if 9 < uint32(cq-48) {
		goto as
	}
	if cp == 48 {
		b = l
		goto a
	}
	gu = int32(*(*int8)(unsafe.Add(a, uint32(al)+3)))
	cr = 48
	am = gu - cr
	O = 10
	cs = bf*O + cq - cr
	gv = base.B2i32(uint32(am) < uint32(O))
	if uint32(am) < uint32(O) {
		goto at
	}
	bg = cs
au:
	if 255 < uint32(bg) {
		b = l
		goto a
	}
	if uint32(am) < uint32(O) {
		goto av
	}
	ct = 2
aw:
	cu = bg
	cv = ct
ax:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(cu)
	an = cv + co
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if gw != 46 {
		b = l
		goto a
	}
	cw = an + 1
	cx = int32(*(*int8)(unsafe.Add(a, uint32(cw))))
	bh = cx - 48
	if 9 < uint32(bh) {
		b = l
		goto a
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(an)+2)))
	if 9 < uint32(cy-48) {
		goto ay
	}
	if cx == 48 {
		b = l
		goto a
	}
	gx = int32(*(*int8)(unsafe.Add(a, uint32(an)+3)))
	cz = 48
	ao = gx - cz
	P = 10
	cA = bh*P + cy - cz
	gy = base.B2i32(uint32(ao) < uint32(P))
	if uint32(ao) < uint32(P) {
		goto az
	}
	bi = cA
aA:
	if 255 < uint32(bi) {
		b = l
		goto a
	}
	if uint32(ao) < uint32(P) {
		goto aB
	}
	cB = 2
aC:
	cC = bi
	cD = cB
aD:
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(cC)
	ap = cD + cw
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if gz != 46 {
		b = l
		goto a
	}
	cE = ap + 1
	cF = int32(*(*int8)(unsafe.Add(a, uint32(cE))))
	bj = cF - 48
	if 9 < uint32(bj) {
		b = l
		goto a
	}
	cG = int32(*(*int8)(unsafe.Add(a, uint32(ap)+2)))
	if uint32(cG-48) <= 9 {
		goto aE
	}
	cK = bj
	cL = 1
aF:
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(cK)
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(cE+cL))))
	B = base.B2i32(gC == 0)
	goto d
am:
	cm = bd
	cn = 1
	goto ar
an:
	be = ak + ck*N
	goto ao
ap:
	cl = 3
	goto aq
as:
	cu = bf
	cv = 1
	goto ax
at:
	bg = am + cs*O
	goto au
av:
	ct = 3
	goto aw
ay:
	cC = bh
	cD = 1
	goto aD
az:
	bi = ao + cA*P
	goto aA
aB:
	cB = 3
	goto aC
aE:
	if cF == 48 {
		b = l
		goto a
	}
	gA = int32(*(*int8)(unsafe.Add(a, uint32(ap)+3)))
	cH = 48
	aq = gA - cH
	Q = 10
	cI = bj*Q + cG - cH
	gB = base.B2i32(uint32(aq) < uint32(Q))
	if uint32(aq) < uint32(Q) {
		goto aG
	}
	bk = cI
aH:
	if 255 < uint32(bk) {
		b = l
		goto a
	}
	if uint32(aq) < uint32(Q) {
		goto aI
	}
	cJ = 2
aJ:
	cK = bk
	cL = cJ
	goto aF
aG:
	bk = aq + cI*Q
	goto aH
aI:
	cJ = 3
	goto aJ
ag:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if gD == 58 {
		cN = d + 1
		goto ah
	}
	B = 0
	goto d
aK:
	n = 0
	dv = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	bt = dv - 48
	if 9 < uint32(bt) {
		b = n
		goto a
	}
	dw = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	if 9 < uint32(dw-48) {
		goto aL
	}
	if dv == 48 {
		b = n
		goto a
	}
	gO = int32(*(*int8)(unsafe.Add(a, uint32(A)+2)))
	dx = 48
	ax = gO - dx
	S = 10
	dy = bt*S + dw - dx
	gP = base.B2i32(uint32(ax) < uint32(S))
	if uint32(ax) < uint32(S) {
		goto aM
	}
	bu = dy
aN:
	if 255 < uint32(bu) {
		b = n
		goto a
	}
	if uint32(ax) < uint32(S) {
		goto aO
	}
	dz = 2
aP:
	dA = bu
	dB = dz
aQ:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dA)
	ay = A + dB
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if gQ != 46 {
		b = n
		goto a
	}
	dC = ay + 1
	dD = int32(*(*int8)(unsafe.Add(a, uint32(dC))))
	bv = dD - 48
	if 9 < uint32(bv) {
		b = n
		goto a
	}
	dE = int32(*(*int8)(unsafe.Add(a, uint32(ay)+2)))
	if 9 < uint32(dE-48) {
		goto aR
	}
	if dD == 48 {
		b = n
		goto a
	}
	gR = int32(*(*int8)(unsafe.Add(a, uint32(ay)+3)))
	dF = 48
	az = gR - dF
	T = 10
	dG = bv*T + dE - dF
	gS = base.B2i32(uint32(az) < uint32(T))
	if uint32(az) < uint32(T) {
		goto aS
	}
	bw = dG
aT:
	if 255 < uint32(bw) {
		b = n
		goto a
	}
	if uint32(az) < uint32(T) {
		goto aU
	}
	dH = 2
aV:
	dI = bw
	dJ = dH
aW:
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(dI)
	aA = dJ + dC
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if gT != 46 {
		b = n
		goto a
	}
	dK = aA + 1
	dL = int32(*(*int8)(unsafe.Add(a, uint32(dK))))
	bx = dL - 48
	if 9 < uint32(bx) {
		b = n
		goto a
	}
	dM = int32(*(*int8)(unsafe.Add(a, uint32(aA)+2)))
	if 9 < uint32(dM-48) {
		goto aX
	}
	if dL == 48 {
		b = n
		goto a
	}
	gU = int32(*(*int8)(unsafe.Add(a, uint32(aA)+3)))
	dN = 48
	aB = gU - dN
	U = 10
	dO = bx*U + dM - dN
	gV = base.B2i32(uint32(aB) < uint32(U))
	if uint32(aB) < uint32(U) {
		goto aY
	}
	by = dO
aZ:
	if 255 < uint32(by) {
		b = n
		goto a
	}
	if uint32(aB) < uint32(U) {
		goto a0
	}
	dP = 2
a1:
	dQ = by
	dR = dP
a2:
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(dQ)
	aC = dR + dK
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if gW != 46 {
		b = n
		goto a
	}
	dS = aC + 1
	dT = int32(*(*int8)(unsafe.Add(a, uint32(dS))))
	bz = dT - 48
	if 9 < uint32(bz) {
		b = n
		goto a
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(aC)+2)))
	if uint32(dU-48) <= 9 {
		goto a3
	}
	dY = bz
	dZ = 1
a4:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(dY)
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(dS+dZ))))
	b = base.B2i32(gZ == 0)
	goto a
w:
	p = p + 1
	v = dt
	bl = ds
	z = du
	goto ai
a5:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	ds = gN
	dt = bo + 1
	du = z
	goto w
i:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	f = 8
	gF = dk<<(uint(f)%32) | int32(uint32(dk)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(gF)
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	gG = dl<<(uint(f)%32) | int32(uint32(dl)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(gG)
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	gH = dm<<(uint(f)%32) | int32(uint32(dm)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(gH)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(r)+6)))
	gI = dn<<(uint(f)%32) | int32(uint32(dn)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(gI)
	do = int32(*(*uint16)(unsafe.Add(a, uint32(r)+8)))
	gJ = do<<(uint(f)%32) | int32(uint32(do)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(gJ)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(r)+10)))
	gK = dp<<(uint(f)%32) | int32(uint32(dp)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(gK)
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(r)+12)))
	gL = dq<<(uint(f)%32) | int32(uint32(dq)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(gL)
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(r)+14)))
	gM = dr<<(uint(f)%32) | int32(uint32(dr)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(gM)
	if aw == 0 {
		goto aK
	}
	B = 1
	goto d
x:
	de = 1
	bs = r + br<<(uint(de)%32)
	df = (R-br)<<(uint(de)%32) + 2
	if df != 0 {
		goto a6
	}
a7:
	if 6 < R {
		A = au
		aw = av
		goto i
	}
	dg = 1
	dh = 7 - R
	if dh <= dg {
		goto a8
	}
	di = dh
a9:
	dj = di << 1
	if dj == 0 {
		A = au
		aw = av
		goto i
	}
	base.MemoryFill(m, bs, int32(0), dj)
	A = au
	aw = av
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(r|p&7<<1))) = uint16(ar)
	bo = v + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if at == 0 {
		goto ba
	}
	bp = 0
	if p == 7 {
		b = bp
		goto a
	}
	if at == 58 {
		goto a5
	}
	if at != 46 {
		b = bp
		goto a
	}
	if base.B2i32(z < 0)&base.B2i32(uint32(p) <= 5) != 0 {
		b = bp
		goto a
	}
	da = 1
	db = p + da
	gE = 0
	*(*uint16)(unsafe.Add(a, uint32(r|db&7<<(uint(da)%32)))) = uint16(gE)
	bq = db
y:
	dc = 0
	dd = base.B2i32(at == dc)
	if z < dc {
		A = v
		aw = dd
		goto i
	}
	R = bq
	au = v
	av = dd
	br = z
	goto x
z:
	cZ = 4
	c0 = cY + bm<<(uint(cZ)%32)
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(v)+2)))
	c2 = c1 - 48
	if 10 <= uint32(c2) {
		goto bb
	}
	c4 = c2
bc:
	c5 = c0<<(uint(cZ)%32) + c4
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(v)+3)))
	c7 = c6 - 48
	if 10 <= uint32(c7) {
		goto bd
	}
	c9 = c7
be:
	ar = c5<<4 + c9
	as = 4
	goto j
bf:
	cY = cU - 87
	goto z
aj:
	cP = base.I32_extend8_s(bl)
	cQ = cP - 48
	if 10 <= uint32(cQ) {
		goto bg
	}
	bm = cQ
bh:
	cS = int32(*(*int8)(unsafe.Add(a, uint32(v)+1)))
	cT = cS - 48
	if uint32(cT) < 10 {
		cY = cT
		goto z
	}
	cU = cS | 32
	if uint32(cU-97) <= 5 {
		goto bf
	}
	ar = bm
	as = 1
	goto j
bg:
	cR = cP | 32
	if 5 < uint32(cR-97) {
		goto al
	}
	bm = cR - 87
	goto bh
ak:
	R = p
	au = cW
	av = bn
	br = p
	goto x
bi:
	ar = c5
	as = 3
	goto j
bj:
	ar = c0
	as = 2
	goto j
bb:
	c3 = c1 | 32
	if 5 < uint32(c3-97) {
		goto bj
	}
	c4 = c3 - 87
	goto bc
bd:
	c8 = c6 | 32
	if 5 < uint32(c8-97) {
		goto bi
	}
	c9 = c8 - 87
	goto be
ba:
	if 0 <= z {
		bq = p
		goto y
	}
	if p == 7 {
		bq = p
		goto y
	}
	B = 0
	goto d
a6:
	base.MemoryCopy(m, bs-R<<1+14, bs, df)
	goto a7
a8:
	di = dg
	goto a9
aL:
	dA = bt
	dB = 1
	goto aQ
aM:
	bu = ax + dy*S
	goto aN
aO:
	dz = 3
	goto aP
aR:
	dI = bv
	dJ = 1
	goto aW
aS:
	bw = az + dG*T
	goto aT
aU:
	dH = 3
	goto aV
aX:
	dQ = bx
	dR = 1
	goto a2
aY:
	by = aB + dO*U
	goto aZ
a0:
	dP = 3
	goto a1
a3:
	if dT == 48 {
		b = n
		goto a
	}
	gX = int32(*(*int8)(unsafe.Add(a, uint32(aC)+3)))
	dV = 48
	aD = gX - dV
	V = 10
	dW = bz*V + dU - dV
	gY = base.B2i32(uint32(aD) < uint32(V))
	if uint32(aD) < uint32(V) {
		goto bk
	}
	bA = dW
bl:
	if 255 < uint32(bA) {
		b = n
		goto a
	}
	if uint32(aD) < uint32(V) {
		goto bm
	}
	dX = 2
bn:
	dY = bA
	dZ = dX
	goto a4
bk:
	bA = aD + dW*V
	goto bl
bm:
	dX = 3
	goto bn
S:
	g0 = 2
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(g0)
	d0 = 8
	g1 = (y<<(uint(d0)%32) | int32(uint32(y)>>(uint(d0)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(g1)
	*(*int32)(unsafe.Add(a, uint32(a9))) = 32
	F = 0
	goto f
b:
	E = c
	goto e
U:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ew == 58 {
		goto bo
	}
	ex = d
bp:
	q = 0
	w = ex
	bJ = ew
	C = -1
bq:
	ey = 0
	if base.B2i32(bJ&255 == 58)&base.B2i32(C < ey) == ey {
		goto br
	}
	bL = 1
	eF = 0
	*(*uint16)(unsafe.Add(a, uint32(s|q&7<<(uint(bL)%32)))) = uint16(eF)
	eG = w + bL
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if eH == eF {
		goto bs
	}
	if q != 7 {
		fc = eH
		fd = eG
		fe = q
		goto A
	}
bt:
	E = 0
	goto e
T:
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	bB = d1 - 48
	if 9 < uint32(bB) {
		c = h
		goto b
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if 9 < uint32(d2-48) {
		goto bu
	}
	if d1 == 48 {
		c = h
		goto b
	}
	g3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	d3 = 48
	aE = g3 - d3
	W = 10
	d4 = bB*W + d2 - d3
	g4 = base.B2i32(uint32(aE) < uint32(W))
	if uint32(aE) < uint32(W) {
		goto bv
	}
	bC = d4
bw:
	if 255 < uint32(bC) {
		c = h
		goto b
	}
	if uint32(aE) < uint32(W) {
		goto bx
	}
	d5 = 2
by:
	d6 = bC
	d7 = d5
bz:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(d6)
	aF = d + d7
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if g5 != 46 {
		c = h
		goto b
	}
	d8 = aF + 1
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(d8))))
	bD = d9 - 48
	if 9 < uint32(bD) {
		c = h
		goto b
	}
	ea = int32(*(*int8)(unsafe.Add(a, uint32(aF)+2)))
	if 9 < uint32(ea-48) {
		goto bA
	}
	if d9 == 48 {
		c = h
		goto b
	}
	g6 = int32(*(*int8)(unsafe.Add(a, uint32(aF)+3)))
	eb = 48
	aG = g6 - eb
	X = 10
	ec = bD*X + ea - eb
	g7 = base.B2i32(uint32(aG) < uint32(X))
	if uint32(aG) < uint32(X) {
		goto bB
	}
	bE = ec
bC:
	if 255 < uint32(bE) {
		c = h
		goto b
	}
	if uint32(aG) < uint32(X) {
		goto bD
	}
	ed = 2
bE:
	ee = bE
	ef = ed
bF:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ee)
	aH = ef + d8
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if g8 != 46 {
		c = h
		goto b
	}
	eg = aH + 1
	eh = int32(*(*int8)(unsafe.Add(a, uint32(eg))))
	bF = eh - 48
	if 9 < uint32(bF) {
		c = h
		goto b
	}
	ei = int32(*(*int8)(unsafe.Add(a, uint32(aH)+2)))
	if 9 < uint32(ei-48) {
		goto bG
	}
	if eh == 48 {
		c = h
		goto b
	}
	g9 = int32(*(*int8)(unsafe.Add(a, uint32(aH)+3)))
	ej = 48
	aI = g9 - ej
	Y = 10
	ek = bF*Y + ei - ej
	ha = base.B2i32(uint32(aI) < uint32(Y))
	if uint32(aI) < uint32(Y) {
		goto bH
	}
	bG = ek
bI:
	if 255 < uint32(bG) {
		c = h
		goto b
	}
	if uint32(aI) < uint32(Y) {
		goto bJ
	}
	el = 2
bK:
	em = bG
	en = el
bL:
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(em)
	aJ = en + eg
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if hb != 46 {
		c = h
		goto b
	}
	eo = aJ + 1
	ep = int32(*(*int8)(unsafe.Add(a, uint32(eo))))
	bH = ep - 48
	if 9 < uint32(bH) {
		c = h
		goto b
	}
	eq = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+2)))
	if uint32(eq-48) <= 9 {
		goto bM
	}
	eu = bH
	ev = 1
bN:
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(eu)
	he = int32(*(*uint8)(unsafe.Add(a, uint32(eo+ev))))
	E = base.B2i32(he == 0)
	goto e
bu:
	d6 = bB
	d7 = 1
	goto bz
bv:
	bC = aE + d4*W
	goto bw
bx:
	d5 = 3
	goto by
bA:
	ee = bD
	ef = 1
	goto bF
bB:
	bE = aG + ec*X
	goto bC
bD:
	ed = 3
	goto bE
bG:
	em = bF
	en = 1
	goto bL
bH:
	bG = aI + ek*Y
	goto bI
bJ:
	el = 3
	goto bK
bM:
	if ep == 48 {
		c = h
		goto b
	}
	hc = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+3)))
	er = 48
	aK = hc - er
	Z = 10
	es = bH*Z + eq - er
	hd = base.B2i32(uint32(aK) < uint32(Z))
	if uint32(aK) < uint32(Z) {
		goto bO
	}
	bI = es
bP:
	if 255 < uint32(bI) {
		c = h
		goto b
	}
	if uint32(aK) < uint32(Z) {
		goto bQ
	}
	et = 2
bR:
	eu = bI
	ev = et
	goto bN
bO:
	bI = aK + es*Z
	goto bP
bQ:
	et = 3
	goto bR
bo:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hf == 58 {
		ex = d + 1
		goto bp
	}
	E = 0
	goto e
bS:
	o = 0
	ff = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	bR = ff - 48
	if 9 < uint32(bR) {
		c = o
		goto b
	}
	fg = int32(*(*int8)(unsafe.Add(a, uint32(D)+1)))
	if 9 < uint32(fg-48) {
		goto bT
	}
	if ff == 48 {
		c = o
		goto b
	}
	hq = int32(*(*int8)(unsafe.Add(a, uint32(D)+2)))
	fh = 48
	aR = hq - fh
	ab = 10
	fi = bR*ab + fg - fh
	hr = base.B2i32(uint32(aR) < uint32(ab))
	if uint32(aR) < uint32(ab) {
		goto bU
	}
	bS = fi
bV:
	if 255 < uint32(bS) {
		c = o
		goto b
	}
	if uint32(aR) < uint32(ab) {
		goto bW
	}
	fj = 2
bX:
	fk = bS
	fl = fj
bY:
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(fk)
	aS = D + fl
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if hs != 46 {
		c = o
		goto b
	}
	fm = aS + 1
	fn = int32(*(*int8)(unsafe.Add(a, uint32(fm))))
	bT = fn - 48
	if 9 < uint32(bT) {
		c = o
		goto b
	}
	fo = int32(*(*int8)(unsafe.Add(a, uint32(aS)+2)))
	if 9 < uint32(fo-48) {
		goto bZ
	}
	if fn == 48 {
		c = o
		goto b
	}
	ht = int32(*(*int8)(unsafe.Add(a, uint32(aS)+3)))
	fp = 48
	aT = ht - fp
	ac = 10
	fq = bT*ac + fo - fp
	hu = base.B2i32(uint32(aT) < uint32(ac))
	if uint32(aT) < uint32(ac) {
		goto b0
	}
	bU = fq
b1:
	if 255 < uint32(bU) {
		c = o
		goto b
	}
	if uint32(aT) < uint32(ac) {
		goto b2
	}
	fr = 2
b3:
	fs = bU
	ft = fr
b4:
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(fs)
	aU = ft + fm
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if hv != 46 {
		c = o
		goto b
	}
	fu = aU + 1
	fv = int32(*(*int8)(unsafe.Add(a, uint32(fu))))
	bV = fv - 48
	if 9 < uint32(bV) {
		c = o
		goto b
	}
	fw = int32(*(*int8)(unsafe.Add(a, uint32(aU)+2)))
	if 9 < uint32(fw-48) {
		goto b5
	}
	if fv == 48 {
		c = o
		goto b
	}
	hw = int32(*(*int8)(unsafe.Add(a, uint32(aU)+3)))
	fx = 48
	aV = hw - fx
	ad = 10
	fy = bV*ad + fw - fx
	hx = base.B2i32(uint32(aV) < uint32(ad))
	if uint32(aV) < uint32(ad) {
		goto b6
	}
	bW = fy
b7:
	if 255 < uint32(bW) {
		c = o
		goto b
	}
	if uint32(aV) < uint32(ad) {
		goto b8
	}
	fz = 2
b9:
	fA = bW
	fB = fz
ca:
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(fA)
	aW = fB + fu
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if hy != 46 {
		c = o
		goto b
	}
	fC = aW + 1
	fD = int32(*(*int8)(unsafe.Add(a, uint32(fC))))
	bX = fD - 48
	if 9 < uint32(bX) {
		c = o
		goto b
	}
	fE = int32(*(*int8)(unsafe.Add(a, uint32(aW)+2)))
	if uint32(fE-48) <= 9 {
		goto cb
	}
	fI = bX
	fJ = 1
cc:
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(fI)
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(fC+fJ))))
	c = base.B2i32(hB == 0)
	goto b
A:
	q = q + 1
	w = fd
	bJ = fc
	C = fe
	goto bq
cd:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+1)))
	fc = hp
	fd = bM + 1
	fe = C
	goto A
k:
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	i = 8
	hh = e4<<(uint(i)%32) | int32(uint32(e4)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(hh)
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	hi = e5<<(uint(i)%32) | int32(uint32(e5)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(hi)
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	hj = e6<<(uint(i)%32) | int32(uint32(e6)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(hj)
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+6)))
	hk = e7<<(uint(i)%32) | int32(uint32(e7)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(hk)
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+8)))
	hl = e8<<(uint(i)%32) | int32(uint32(e8)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(hl)
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+10)))
	hm = e9<<(uint(i)%32) | int32(uint32(e9)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(hm)
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(s)+12)))
	hn = fa<<(uint(i)%32) | int32(uint32(fa)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(hn)
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(s)+14)))
	ho = fb<<(uint(i)%32) | int32(uint32(fb)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(ho)
	if aQ == 0 {
		goto bS
	}
	E = 1
	goto e
B:
	eY = 1
	bQ = s + bP<<(uint(eY)%32)
	eZ = (aa-bP)<<(uint(eY)%32) + 2
	if eZ != 0 {
		goto ce
	}
cf:
	if 6 < aa {
		D = aO
		aQ = aP
		goto k
	}
	e0 = 1
	e1 = 7 - aa
	if e1 <= e0 {
		goto cg
	}
	e2 = e1
ch:
	e3 = e2 << 1
	if e3 == 0 {
		D = aO
		aQ = aP
		goto k
	}
	base.MemoryFill(m, bQ, int32(0), e3)
	D = aO
	aQ = aP
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(s|q&7<<1))) = uint16(aL)
	bM = w + aM
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if aN == 0 {
		goto ci
	}
	bN = 0
	if q == 7 {
		c = bN
		goto b
	}
	if aN == 58 {
		goto cd
	}
	if aN != 46 {
		c = bN
		goto b
	}
	if base.B2i32(C < 0)&base.B2i32(uint32(q) <= 5) != 0 {
		c = bN
		goto b
	}
	eU = 1
	eV = q + eU
	hg = 0
	*(*uint16)(unsafe.Add(a, uint32(s|eV&7<<(uint(eU)%32)))) = uint16(hg)
	bO = eV
C:
	eW = 0
	eX = base.B2i32(aN == eW)
	if C < eW {
		D = w
		aQ = eX
		goto k
	}
	aa = bO
	aO = w
	aP = eX
	bP = C
	goto B
D:
	eJ = 4
	eK = eI + bK<<(uint(eJ)%32)
	eL = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	eM = eL - 48
	if 10 <= uint32(eM) {
		goto cj
	}
	eO = eM
ck:
	eP = eK<<(uint(eJ)%32) + eO
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(w)+3)))
	eR = eQ - 48
	if 10 <= uint32(eR) {
		goto cl
	}
	eT = eR
cm:
	aL = eP<<4 + eT
	aM = 4
	goto l
cn:
	eI = eE - 87
	goto D
br:
	ez = base.I32_extend8_s(bJ)
	eA = ez - 48
	if 10 <= uint32(eA) {
		goto co
	}
	bK = eA
cp:
	eC = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	eD = eC - 48
	if uint32(eD) < 10 {
		eI = eD
		goto D
	}
	eE = eC | 32
	if uint32(eE-97) <= 5 {
		goto cn
	}
	aL = bK
	aM = 1
	goto l
co:
	eB = ez | 32
	if 5 < uint32(eB-97) {
		goto bt
	}
	bK = eB - 87
	goto cp
bs:
	aa = q
	aO = eG
	aP = bL
	bP = q
	goto B
cq:
	aL = eP
	aM = 3
	goto l
cr:
	aL = eK
	aM = 2
	goto l
cj:
	eN = eL | 32
	if 5 < uint32(eN-97) {
		goto cr
	}
	eO = eN - 87
	goto ck
cl:
	eS = eQ | 32
	if 5 < uint32(eS-97) {
		goto cq
	}
	eT = eS - 87
	goto cm
ci:
	if 0 <= C {
		bO = q
		goto C
	}
	if q == 7 {
		bO = q
		goto C
	}
	E = 0
	goto e
ce:
	base.MemoryCopy(m, bQ-aa<<1+14, bQ, eZ)
	goto cf
cg:
	e2 = e0
	goto ch
bT:
	fk = bR
	fl = 1
	goto bY
bU:
	bS = aR + fi*ab
	goto bV
bW:
	fj = 3
	goto bX
bZ:
	fs = bT
	ft = 1
	goto b4
b0:
	bU = aT + fq*ac
	goto b1
b2:
	fr = 3
	goto b3
b5:
	fA = bV
	fB = 1
	goto ca
b6:
	bW = aV + fy*ad
	goto b7
b8:
	fz = 3
	goto b9
cb:
	if fD == 48 {
		c = o
		goto b
	}
	hz = int32(*(*int8)(unsafe.Add(a, uint32(aW)+3)))
	fF = 48
	aX = hz - fF
	ae = 10
	fG = bX*ae + fE - fF
	hA = base.B2i32(uint32(aX) < uint32(ae))
	if uint32(aX) < uint32(ae) {
		goto cs
	}
	bY = fG
ct:
	if 255 < uint32(bY) {
		c = o
		goto b
	}
	if uint32(aX) < uint32(ae) {
		goto cu
	}
	fH = 2
cv:
	fI = bY
	fJ = fH
	goto cc
cs:
	bY = aX + fG*ae
	goto ct
cu:
	fH = 3
	goto cv
V:
	hC = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(hC)
	fK = 8
	hD = (y<<(uint(fK)%32) | int32(uint32(y)>>(uint(fK)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(hD)
	*(*int32)(unsafe.Add(a, uint32(a9))) = 16
	F = 0
	goto f
W:
	aY = -1
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if G == 0 {
		F = aY
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G + 16
	Fn8929(m, 0, 2, 8578453, u)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto c
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if hH&64 != 0 {
		F = aY
		goto f
	}
	hI = *(*int32)(unsafe.Add(a, uint32(G)))
	fL = hI - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = fL
	if fL != 0 {
		F = aY
		goto f
	}
	Fn9443(m, G)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto c
	}
	F = aY
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(a9))) = fM
	fN = 8
	hL = (y<<(uint(fN)%32) | int32(uint32(y)>>(uint(fN)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(hL)
	bZ = 0
	fO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fO == bZ {
		fT = bZ
		goto ab
	}
	fP = fO
	fQ = bZ
	goto Z
X:
	h4 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(k))) = h5
	fM = 16
	goto E
Y:
	h0 = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(k))) = h3
	fM = 32
	goto E
ac:
	hP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = j + 16
	fV = hP
	goto n
o:
	b1 = 0
	base.MemoryFill(m, t+12, b1, int32(68))
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = fW
	*(*int32)(unsafe.Add(a, uint32(t)+36)) = ga
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = a5 + 16
	fY = 8
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fY
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = fV
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = a0
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(base.B2i32(a0 != b1))
	hW = Fn9243(m, H, 7, b1, t+fY)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto c
	}
	if hW != 0 {
		b2 = -1
		goto p
	}
	hY = *(*int32)(unsafe.Add(a, uint32(t)+72))
	b2 = hY
	goto p
}
func Fn7900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var G, u, ac, ad, T, ae, p, e, H, bb, c, v, ck, cl, bc, bd int32
	var cm, cn, af, I, co, ag, ah, ai, be, bf, bg, aj, bh, ak, bi, al int32
	var cp, f, bj, i, am, j, bk, bl, bm, w, an, U, cq, x, bn, cr int32
	var cs, bo, ct, bp, ao, ap, aq, ar, bq, cu, as, br, at, q, J, cv int32
	var cw, bs, bt, cx, cy, bu, y, V, bv, au, av, aw, bw, bx, by, ax int32
	var bz, ay, cz, K, cA, bA, cB, cC, cD, cE, az, bB, W, cF, cG, bC int32
	var aA, cH, bD, X, cI, r, aB, b, z, cJ, cK, bE, bF, cL, cM, aC int32
	var L, cN, aD, aE, aF, bG, bH, bI, aG, bJ, aH, bK, aI, cO, g, bL int32
	var k, aJ, l, bM, bN, bO, A, aK, Y, cP, B, bP, cQ, cR, bQ, cS int32
	var bR, aL, aM, aN, aO, bS, cT, aP, bT, aQ, s, N, cU, cV, bU, bV int32
	var cW, cX, bW, C, Z, aR, aS, bX, cY, aT, bY, cZ, O, d, c0, c1 int32
	var bZ, b0, c2, c3, aU, P, c4, aV, aW, aX, b1, b2, b3, aY, b4, aZ int32
	var b5, a0, c5, h, b6, n, a1, o, b7, b8, b9, D, a2, aa, c6, E int32
	var ca, c7, c8, cb, c9, cc, a3, a4, a5, a6, cd, da, a7, ce, a8, t int32
	var Q, db, dc, cf, cg, dd, de, ch, F, ab, a9, R, S, df, ci, dg int32
	var ba, dh, di, dj, cj int32
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l2) < uint32(G) {
		goto p
	}
	if uint32(G) < uint32(l2) {
		goto g
	}
	au = 0
	if G == au {
		ay = au
		goto i
	}
	av = l0 + 16
	aw = l1
	bw = G
q:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bx == by {
		goto r
	}
	ay = bx - by
i:
	if ay != 0 {
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = cz + 1
	if 2 <= uint32(l4) {
		goto s
	}
	if l4 == 0 {
		goto t
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	cE = *(*int32)(unsafe.Add(a, uint32(cD<<2)+uint32(_consts[44])))
	cj = cE
u:
	return cj
g:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if di&64 != 0 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = dj + 1
	return l0
w:
	O = 0
	d = p
x:
	switch l2 {
	case 0:
		ab = d
		goto j
	case 1:
		goto y
	default:
	}
	bZ = e - d
	if uint32(bZ) < uint32(l2) {
		goto a
	}
	b0 = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == b0)&base.B2i32(1023 < uint32(bZ)) == b0 {
		goto z
	}
	a0 = 0
	c5 = m.G0
	h = c5 - 1024
	m.G0 = h
	b6 = l2 - 1
	if uint32(e-d) <= uint32(b6) {
		goto A
	}
	n = l2 + 1
	a1 = -1024
B:
	o = h + a1
	*(*int32)(unsafe.Add(a, uint32(o+1052))) = n
	*(*int32)(unsafe.Add(a, uint32(o+1048))) = n
	*(*int32)(unsafe.Add(a, uint32(o+1044))) = n
	*(*int32)(unsafe.Add(a, uint32(o+1040))) = n
	*(*int32)(unsafe.Add(a, uint32(o+1036))) = n
	*(*int32)(unsafe.Add(a, uint32(o+1032))) = n
	*(*int32)(unsafe.Add(a, uint32(o+1028))) = n
	*(*int32)(unsafe.Add(a, uint32(o+1024))) = n
	b7 = a1 + 32
	if b7 != 0 {
		a1 = b7
		goto B
	}
	b8 = 3
	b9 = l2 & b8
	if uint32(b8) <= uint32(b6) {
		goto C
	}
	a4 = a0
D:
	a5 = l2 - a4
	a6 = l1 + a4
	cd = b9
E:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	*(*int32)(unsafe.Add(a, uint32(h+da<<2))) = a5
	a7 = 1
	ce = cd - a7
	if ce != 0 {
		a5 = a5 - a7
		a6 = a6 + a7
		cd = ce
		goto E
	}
F:
	a8 = e - l2
	if uint32(a8) < uint32(d) {
		goto G
	}
	t = d
H:
	Q = 0
I:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l1+Q))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(t+Q))))
	if db != dc {
		goto J
	}
	cf = Q + 1
	if l2 != cf {
		Q = cf
		goto I
	}
	F = t
b:
	m.G0 = h + 1024
	ab = F
j:
	if ab == 0 {
		goto a
	}
	a9 = ab
K:
	if O == 0 {
		goto L
	}
	ba = O
M:
	if l2 != 0 {
		goto N
	}
O:
	dh = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = dh + 1
	O = ba
	d = l2 + a9
	goto x
c:
	if v == 0 {
		goto g
	}
	az = l4 - l2
	if uint32(l2) < uint32(l4) {
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bC = cG + az*v
	aA = Fn9490(m, bC&-8+24)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aA))) = 94489280513
	bD = bC
	X = aA
Q:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bD
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = p + cI
	aB = r + (0 - l2)
	b = p
	z = X + 16
R:
	switch l2 {
	case 0:
		Z = b
		goto k
	case 1:
		goto S
	default:
	}
	bE = r - b
	if uint32(bE) < uint32(l2) {
		goto d
	}
	bF = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == bF)&base.B2i32(1023 < uint32(bE)) == bF {
		goto T
	}
	aI = 0
	cO = m.G0
	g = cO - 1024
	m.G0 = g
	bL = l2 - 1
	if uint32(r-b) <= uint32(bL) {
		goto U
	}
	k = l2 + 1
	aJ = -1024
V:
	l = g + aJ
	*(*int32)(unsafe.Add(a, uint32(l+1052))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1048))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1044))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1040))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1036))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1032))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1028))) = k
	*(*int32)(unsafe.Add(a, uint32(l+1024))) = k
	bM = aJ + 32
	if bM != 0 {
		aJ = bM
		goto V
	}
	bN = 3
	bO = l2 & bN
	if uint32(bN) <= uint32(bL) {
		goto W
	}
	aM = aI
X:
	aN = l2 - aM
	aO = l1 + aM
	bS = bO
Y:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	*(*int32)(unsafe.Add(a, uint32(g+cT<<2))) = aN
	aP = 1
	bT = bS - aP
	if bT != 0 {
		aN = aN - aP
		aO = aO + aP
		bS = bT
		goto Y
	}
Z:
	aQ = r - l2
	if uint32(aQ) < uint32(b) {
		goto aa
	}
	s = b
ab:
	N = 0
ac:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l1+N))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(s+N))))
	if cU != cV {
		goto ad
	}
	bU = N + 1
	if l2 != bU {
		N = bU
		goto ac
	}
	C = s
e:
	m.G0 = g + 1024
	Z = C
k:
	if Z == 0 {
		goto d
	}
	aR = Z
ae:
	aS = aR - b
	if aS != 0 {
		goto af
	}
ag:
	bX = z + aS
	if l4 != 0 {
		goto ah
	}
ai:
	cY = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = cY + 1
	b = l2 + aR
	z = l4 + bX
	goto R
p:
	u = l2 - 2
	ac = 1
	ad = l1 + ac
	T = l2 - ac
	ae = l1 + T
	p = l0 + 16
	e = p + G
	H = e - l2
	bb = H + ac
	if l2 == l4 {
		goto w
	}
	c = p
	v = 0
aj:
	switch l2 {
	case 0:
		V = c
		goto l
	case 1:
		goto ak
	default:
	}
	bc = e - c
	if uint32(bc) < uint32(l2) {
		goto c
	}
	bd = 0
	if base.B2i32(base.B2i32(uint32(l2) < 9) == bd)&base.B2i32(1023 < uint32(bc)) == bd {
		goto al
	}
	al = 0
	cp = m.G0
	f = cp - 1024
	m.G0 = f
	bj = l2 - 1
	if uint32(e-c) <= uint32(bj) {
		goto am
	}
	i = l2 + 1
	am = -1024
an:
	j = f + am
	*(*int32)(unsafe.Add(a, uint32(j+1052))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1048))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1044))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1040))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1036))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1032))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1028))) = i
	*(*int32)(unsafe.Add(a, uint32(j+1024))) = i
	bk = am + 32
	if bk != 0 {
		am = bk
		goto an
	}
	bl = 3
	bm = l2 & bl
	if uint32(bl) <= uint32(bj) {
		goto ao
	}
	ap = al
ap:
	aq = l2 - ap
	ar = l1 + ap
	bq = bm
aq:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*int32)(unsafe.Add(a, uint32(f+cu<<2))) = aq
	as = 1
	br = bq - as
	if br != 0 {
		aq = aq - as
		ar = ar + as
		bq = br
		goto aq
	}
ar:
	at = e - l2
	if uint32(at) < uint32(c) {
		goto as
	}
	q = c
at:
	J = 0
au:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1+J))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(q+J))))
	if cv != cw {
		goto av
	}
	bs = J + 1
	if l2 != bs {
		J = bs
		goto au
	}
	y = q
f:
	m.G0 = f + 1024
	V = y
l:
	if V == 0 {
		goto c
	}
	bv = V
aw:
	c = l2 + bv
	v = v + 1
	goto aj
ak:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	cl = Fn28008(m, c, ck, e-c)
	a = m.M
	V = cl
	goto l
al:
	if uint32(H) < uint32(c) {
		goto c
	}
	cm = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = c
ax:
	I = Fn28008(m, af, cm, bb-af)
	a = m.M
	if I == 0 {
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(I+T))))
	if co == cn {
		goto ay
	}
az:
	bi = I + 1
	if uint32(bi) <= uint32(H) {
		af = bi
		goto ax
	}
	goto c
ay:
	ag = 0
	if u == ag {
		ak = ag
		goto m
	}
	ah = ad
	ai = I + 1
	be = u
aA:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bf == bg {
		goto aB
	}
	ak = bf - bg
m:
	if ak == 0 {
		bv = I
		goto aw
	}
	goto az
aB:
	aj = 1
	bh = be - aj
	if bh != 0 {
		ah = ah + aj
		ai = ai + aj
		be = bh
		goto aA
	}
	ak = ag
	goto m
am:
	y = al
	goto f
ao:
	w = l2
	an = al
aC:
	U = l1 + an
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	x = 2
	*(*int32)(unsafe.Add(a, uint32(f+cq<<(uint(x)%32)))) = w
	bn = 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(U+bn))))
	*(*int32)(unsafe.Add(a, uint32(f+cr<<(uint(x)%32)))) = w - bn
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(U+x))))
	*(*int32)(unsafe.Add(a, uint32(f+cs<<(uint(x)%32)))) = w - x
	bo = 3
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(U+bo))))
	*(*int32)(unsafe.Add(a, uint32(f+ct<<(uint(x)%32)))) = w - bo
	bp = 4
	ao = an + bp
	if l2&-4 != ao {
		w = w - bp
		an = ao
		goto aC
	}
	if bm == 0 {
		goto ar
	}
	ap = ao
	goto ap
as:
	y = 0
	goto f
aD:
	y = bt
	goto f
av:
	if l2 == J {
		goto aE
	}
	bt = 0
	if q == at {
		y = bt
		goto f
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(q+l2))))
	cy = *(*int32)(unsafe.Add(a, uint32(f+cx<<2)))
	bu = q + cy
	if uint32(bu) <= uint32(at) {
		q = bu
		goto at
	}
	goto aD
aE:
	y = q
	goto f
r:
	ax = 1
	bz = bw - ax
	if bz != 0 {
		av = av + ax
		aw = aw + ax
		bw = bz
		goto q
	}
	ay = au
	goto i
s:
	K = Fn9493(m, l4, 1, 24)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	bA = K + 16
	if l4 != 0 {
		goto aF
	}
aG:
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(bA+l4))) = uint8(cB)
	return K
h:
	return 0
aF:
	base.MemoryCopy(m, bA, l3, l4)
	goto aG
t:
	cC = *(*int32)(unsafe.Add(a, _consts[45]))
	return cC
P:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = Fn9504(m, v, az, bB&-8+24)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto h
	}
	if W != 0 {
		*(*int32)(unsafe.Add(a, uint32(W)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
		bD = bB + az*v
		X = W
		goto Q
	}
	return 0
aH:
	if uint32(b) < uint32(r) {
		goto aI
	}
	bY = z
aJ:
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(bY))) = uint8(cZ)
	return X
d:
	goto aH
S:
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	cK = Fn28008(m, b, cJ, r-b)
	a = m.M
	Z = cK
	goto k
T:
	if uint32(aB) < uint32(b) {
		goto d
	}
	cL = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aC = b
aK:
	L = Fn28008(m, aC, cL, aB+1-aC)
	a = m.M
	if L == 0 {
		goto d
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(L+T))))
	if cN == cM {
		goto aL
	}
aM:
	bK = L + 1
	if uint32(bK) <= uint32(aB) {
		aC = bK
		goto aK
	}
	goto d
aL:
	aD = 0
	if u == aD {
		aH = aD
		goto n
	}
	aE = ad
	aF = L + 1
	bG = u
aN:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bH == bI {
		goto aO
	}
	aH = bH - bI
n:
	if aH == 0 {
		aR = L
		goto ae
	}
	goto aM
aO:
	aG = 1
	bJ = bG - aG
	if bJ != 0 {
		aE = aE + aG
		aF = aF + aG
		bG = bJ
		goto aN
	}
	aH = aD
	goto n
U:
	C = aI
	goto e
W:
	A = l2
	aK = aI
aP:
	Y = l1 + aK
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	B = 2
	*(*int32)(unsafe.Add(a, uint32(g+cP<<(uint(B)%32)))) = A
	bP = 1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y+bP))))
	*(*int32)(unsafe.Add(a, uint32(g+cQ<<(uint(B)%32)))) = A - bP
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(Y+B))))
	*(*int32)(unsafe.Add(a, uint32(g+cR<<(uint(B)%32)))) = A - B
	bQ = 3
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(Y+bQ))))
	*(*int32)(unsafe.Add(a, uint32(g+cS<<(uint(B)%32)))) = A - bQ
	bR = 4
	aL = aK + bR
	if l2&-4 != aL {
		A = A - bR
		aK = aL
		goto aP
	}
	if bO == 0 {
		goto Z
	}
	aM = aL
	goto X
aa:
	C = 0
	goto e
aQ:
	C = bV
	goto e
ad:
	if l2 == N {
		goto aR
	}
	bV = 0
	if s == aQ {
		C = bV
		goto e
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(s+l2))))
	cX = *(*int32)(unsafe.Add(a, uint32(g+cW<<2)))
	bW = s + cX
	if uint32(bW) <= uint32(aQ) {
		s = bW
		goto ab
	}
	goto aQ
aR:
	C = s
	goto e
af:
	base.MemoryCopy(m, z, b, aS)
	goto ag
ah:
	base.MemoryCopy(m, bX, l3, l4)
	goto ai
aI:
	aT = r - b
	if aT != 0 {
		goto aS
	}
aT:
	bY = aT + z
	goto aJ
aS:
	base.MemoryCopy(m, z, b, aT)
	goto aT
aU:
	if O != 0 {
		cj = O
		goto u
	}
	goto g
a:
	goto aU
y:
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	c1 = Fn28008(m, d, c0, e-d)
	a = m.M
	ab = c1
	goto j
z:
	if uint32(H) < uint32(d) {
		goto a
	}
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aU = d
aV:
	P = Fn28008(m, aU, c2, bb-aU)
	a = m.M
	if P == 0 {
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(P+T))))
	if c4 == c3 {
		goto aW
	}
aX:
	b5 = P + 1
	if uint32(b5) <= uint32(H) {
		aU = b5
		goto aV
	}
	goto a
aW:
	aV = 0
	if u == aV {
		aZ = aV
		goto o
	}
	aW = ad
	aX = P + 1
	b1 = u
aY:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if b2 == b3 {
		goto aZ
	}
	aZ = b2 - b3
o:
	if aZ == 0 {
		a9 = P
		goto K
	}
	goto aX
aZ:
	aY = 1
	b4 = b1 - aY
	if b4 != 0 {
		aW = aW + aY
		aX = aX + aY
		b1 = b4
		goto aY
	}
	aZ = aV
	goto o
A:
	F = a0
	goto b
C:
	D = l2
	a2 = a0
a0:
	aa = l1 + a2
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	E = 2
	*(*int32)(unsafe.Add(a, uint32(h+c6<<(uint(E)%32)))) = D
	ca = 1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+ca))))
	*(*int32)(unsafe.Add(a, uint32(h+c7<<(uint(E)%32)))) = D - ca
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+E))))
	*(*int32)(unsafe.Add(a, uint32(h+c8<<(uint(E)%32)))) = D - E
	cb = 3
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aa+cb))))
	*(*int32)(unsafe.Add(a, uint32(h+c9<<(uint(E)%32)))) = D - cb
	cc = 4
	a3 = a2 + cc
	if l2&-4 != a3 {
		D = D - cc
		a2 = a3
		goto a0
	}
	if b9 == 0 {
		goto F
	}
	a4 = a3
	goto D
G:
	F = 0
	goto b
a1:
	F = cg
	goto b
J:
	if l2 == Q {
		goto a2
	}
	cg = 0
	if t == a8 {
		F = cg
		goto b
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(t+l2))))
	de = *(*int32)(unsafe.Add(a, uint32(h+dd<<2)))
	ch = t + de
	if uint32(ch) <= uint32(a8) {
		t = ch
		goto H
	}
	goto a1
a2:
	F = t
	goto b
L:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = Fn9490(m, R&-8+24)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(S))) = 94489280513
	ci = S + 16
	if R != 0 {
		goto a3
	}
a4:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(R+ci))) = uint8(dg)
	ba = S
	goto M
a3:
	base.MemoryCopy(m, ci, p, R)
	goto a4
N:
	base.MemoryCopy(m, ba+(a9-p)+16, l3, l2)
	goto O
v:
	return l0
}
func Fn8450(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, af, b, ag, ah, ai, B, aj, ak, al, am, c, C, an, u, D int32
	var E, v, ao, w, F, ap, aq, x, q, r, s, y, h, p, G, ar int32
	var H, as, I, at, J, au, K, av, aw, f, i, ax, ay, L, az, aA int32
	var t, aB, j, aC, aD, e, aE, z, aF, aG, k, aH, aI, aJ, l, aK int32
	var aL, aM, n, aN, aO, aP, N, aQ, aR, O, P, aS, aT, Q, aU, aV int32
	var R, aW, S, aX, T, aY, U, aZ, V, a0, a1, W, X, a2, a3, Y int32
	var a4, a5, Z, a6, A, a7, aa, a8, a9, ab, ba, d, ac, bb, g, ad int32
	var ae int32
	_, _, _, _, _ = ax, aC, aH, aK, aN
	o = 0
	af = m.G0
	b = af - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+99)) = uint8(o)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ai = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 99
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+60))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 116
	if ah == 8 {
		goto h
	}
	B = o
i:
	aj = Fn9566(m, ag, B, 9288940, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+80))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	c = *(*int32)(unsafe.Add(a, uint32(am-8)))
	if c == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if u == 0 {
		goto k
	}
	D = 1
	E = 0
	v = Fn12324(m, u, -1, E)
	a = m.M
	if v == E {
		w = D
		goto e
	}
	if u == v {
		w = D
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = base.B2i32(ao&255 != 0)
e:
	F = w
l:
	if F != 0 {
		goto m
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h = -1
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p != 0 {
		goto f
	}
	if r != 0 {
		goto f
	}
	if y == 0 {
		g = h
		goto c
	}
f:
	if s != 0 {
		goto n
	}
	G = 0
o:
	if G != 0 {
		g = h
		goto c
	}
	if r|p == 0 {
		goto p
	}
	K = Fn13213(m, c, x, q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if K == -1 {
		g = h
		goto c
	}
	aw = m.G0
	f = aw - 80
	m.G0 = f
	if c == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	t = aA
s:
	if t == 0 {
		goto t
	}
	e = -1
	if t == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)+8))
	z = aE
v:
	if z == 0 {
		d = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	switch aF - 13 {
	case 0:
		goto g
	default:
	case 2:
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 9350474
	l = 0
	aK = Fn12280(m, l, l, l, aJ, l, 25, 1, 3, l, l, l, l, l, 8580673, f+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = e
b:
	m.G0 = f + 80
	if d < 0 {
		g = h
		goto c
	}
	ac = Fn13199(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ac == -1 {
		g = h
		goto c
	}
	g = d + K + ac
c:
	ad = g
x:
	if ad == -1 {
		goto y
	}
	ae = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
d:
	m.G0 = b + 128
	return
h:
	B = l0 + 16
	goto i
a:
	return
j:
	C = 0
	Fn11878(m, C, 8490611, C)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
k:
	F = -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826148
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	Fn9538(m, 2, 8684177, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
n:
	G = x
	goto o
p:
	if q == 0 {
		g = h
		goto c
	}
	if y == 0 {
		g = h
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ar == 0 {
		g = h
		goto c
	}
	H = Fn13213(m, c, x, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if H == -1 {
		g = h
		goto c
	}
	I = Fn13202(m, c, y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if I == -1 {
		g = h
		goto c
	}
	J = Fn13199(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if J == -1 {
		g = h
		goto c
	}
	ad = I + H + J
	goto x
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = 9350750
	i = 0
	ax = Fn12280(m, i, i, i, i, i, 25, 1, 3, i, i, i, i, i, 8580673, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = -1
	goto b
r:
	t = 0
	goto s
t:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 9350474
	j = 0
	aC = Fn12280(m, j, j, j, aB, j, 25, 1, 3, j, j, j, j, j, 8580673, f+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = -1
	goto b
u:
	z = 0
	goto v
g:
	if r != 0 {
		goto A
	}
	S = 0
	if p == S {
		A = S
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	T = Fn12685(m, aX, 9078334)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if T < 0 {
		d = e
		goto b
	}
	U = T
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	V = Fn12685(m, aZ, 9300121)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if V < 0 {
		d = e
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	W = c + 28
	X = Fn12653(m, a1, 1, W)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if X < 0 {
		d = e
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = Fn12685(m, a3, p)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if Y < 0 {
		d = e
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = Fn12653(m, a5, 1, W)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if Z < 0 {
		d = e
		goto b
	}
	A = U + V + X + Y + Z
B:
	if s == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = Fn12685(m, a7, 9296586)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if aa < 0 {
		d = e
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = Fn12685(m, a9, s)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ab < 0 {
		d = e
		goto b
	}
	d = A + aa + ab
	goto b
w:
	if s == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 9350160
	k = 0
	aH = Fn12280(m, k, k, k, aG, k, 25, 1, 3, k, k, k, k, k, 8580673, f - -64)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = e
	goto b
A:
	if p == 0 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	N = Fn12685(m, aP, 9296577)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if N < 0 {
		d = e
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	O = c + 28
	P = Fn12653(m, aR, 1, O)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if P < 0 {
		d = e
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = Fn12685(m, aT, r)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if Q < 0 {
		d = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	R = Fn12653(m, aV, 1, O)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if R < 0 {
		d = e
		goto b
	}
	U = N + P + Q + R
	goto C
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 9350822
	n = 0
	aN = Fn12280(m, n, n, n, aM, n, 25, 1, 3, n, n, n, n, n, 8580673, f+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = e
	goto b
D:
	d = A
	goto b
y:
	ae = 2
	goto z
}
func Fn8681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, aA, g, aB, e, x, aC, y, aD, aE, z, aF, c, A, B, j int32
	var C, D, f, aG, aH, Q, aI, R, aJ, p, q, aK, S, k, T, aL int32
	var aM, aN, U, aO, E, aP, F, V, i, h, G, H, aQ, I, W, X int32
	var l, Y, aR, aS, aT, Z, aa, ab, ac, ad, aU, ae, aV, J, r, aW int32
	var af, aX, aY, aZ, a0, a1, s, t, a2, ag, n, ah, ai, a3, u, o int32
	var K, aj, ak, al, a4, am, an, ao, ap, aq, L, ar, as, at, au, a5 int32
	var av, N, aw, a6, v, a7, a8, a9, ba, bb, ax, bc, O, w, bd, ay int32
	var be, b, d, az int32
	P = 0
	aA = m.G0
	g = aA - 1088
	m.G0 = g
	if l1 != 0 {
		goto m
	}
	e = 0
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == 0 {
		goto e
	}
	if x == 8874476 {
		goto e
	}
	Fn9443(m, x)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
e:
	y = l0 + 52
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if aD != 0 {
		goto o
	}
p:
	if e != 0 {
		goto q
	}
r:
	m.G0 = g + 1088
	return
m:
	aB = Fn28022(m, l1)
	a = m.M
	e = aB
	goto n
b:
	return
o:
	Fn11320(m, y)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	z = 0
	Fn11260(m, y, z, z, z)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto p
q:
	c = 0
	A = P
	B = P
s:
	j = l1 + c
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	D = base.I32_extend8_s(C)
	f = 1
	switch C - 58 {
	case 0:
		goto t
	default:
	case 7, 21:
		goto u
	case 10, 42, 45, 54:
		goto v
	case 12:
		goto w
	case 18:
		goto x
	case 20, 22, 25, 56:
		b = c
		d = f
		goto a
	case 26:
		goto y
	case 39, 53:
		Q = C
		goto f
	case 44:
		goto z
	case 47:
		goto A
	case 51:
		goto B
	case 52:
		goto C
	case 58:
		goto D
	case 62:
		goto E
	}
	if A == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	Fn8929(m, 0, 2, 8883810, g+16)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	b = c
	d = f
a:
	az = b + 1
	if uint32(az) < uint32(e) {
		c = az
		A = d
		B = b ^ -1
		goto s
	}
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = D
	Fn8929(m, 0, 2, 8817975, g+48)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	b = c
	d = f
	goto a
h:
	b = e
	d = f
	goto a
v:
	ax = c + 1
	if uint32(e) <= uint32(ax) {
		b = c
		d = f
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ax))))
	if bc != 44 {
		b = c
		d = f
		goto a
	}
	O = c + 2
	if uint32(e) <= uint32(O) {
		b = O
		d = f
		goto a
	}
	w = O
G:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w))))
	if bd == 58 {
		b = w
		d = f
		goto a
	}
	ay = w + 1
	if e != ay {
		w = ay
		goto G
	}
	goto h
w:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bb | 16
	b = c
	d = f
	goto a
A:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba | 4
	b = c
	d = f
	goto a
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9 | 8
	b = c
	d = f
	goto a
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a8 | 32
	b = c
	d = f
	goto a
D:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if a1 == 44 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 200
	v = c
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a7 | 2
	b = v
	d = 1
	goto a
y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a0 | 1
	b = c
	d = f
	goto a
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ | 256
	b = c
	d = f
	goto a
E:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aY | 512
	b = c
	d = f
	goto a
z:
	E = c + 1
	if uint32(e) <= uint32(E) {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1+E))))
	if aP != 44 {
		goto g
	}
	F = c + 2
	if uint32(e) <= uint32(F) {
		goto I
	}
	V = F
	i = E
J:
	h = V
K:
	G = l1 + h
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H != 58 {
		goto L
	}
	if uint32(e) <= uint32(h+1) {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	if aQ != 58 {
		goto d
	}
	I = h + 2
	if uint32(I) < uint32(e) {
		h = I
		goto K
	}
	b = I
	d = 1
	goto a
t:
	U = 0
	if A == 1 {
		b = c
		d = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = c
	Fn8929(m, 0, 2, 8431846, g+32)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	b = c
	d = U
	goto a
f:
	if (Q|32)&255 == 97 {
		goto M
	}
N:
	R = c + 1
	if uint32(e) <= uint32(R) {
		goto i
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1+R))))
	if aJ != 44 {
		goto i
	}
	p = c + 2
	if uint32(e) <= uint32(p) {
		goto O
	}
	q = p
P:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1+q))))
	if aK == 58 {
		k = q
		goto Q
	}
	S = q + 1
	if e != S {
		q = S
		goto P
	}
	k = e
Q:
	if uint32(k) <= uint32(p) {
		goto R
	}
	T = 2
	aL = Fn9500(m, j+T, k+B-T)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aL
	b = k
	d = 1
	goto a
u:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aG | 128
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	Q = aH
	goto f
M:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aI | 64
	goto N
i:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8874476
	b = c
	d = 1
	goto a
O:
	b = p
	d = 1
	goto a
R:
	b = k
	d = 1
	goto a
S:
	b = c
	d = 1
	goto a
I:
	b = F
	d = f
	goto a
T:
	ad = 1
	b = h + ad
	d = ad
	goto a
U:
	b = h
	d = 1
	goto a
j:
	ac = h + 1
	if uint32(e) <= uint32(ac) {
		goto T
	}
	V = ac
	i = ab
	goto J
d:
	if uint32(i+2) < uint32(h) {
		goto V
	}
	Z = i
	aa = H
W:
	if aa&255 == 58 {
		goto U
	}
	ab = Z
	goto j
L:
	if H != 44 {
		ab = i
		goto j
	}
	goto d
V:
	W = 1023
	X = i ^ -1 + h
	if uint32(W) <= uint32(X) {
		goto X
	}
	l = X
Y:
	if l != 0 {
		goto Z
	}
aa:
	Y = g - -64
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+l))) = uint8(aR)
	Fn11306(m, y, Y, l)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	Z = h
	aa = aT
	goto W
X:
	l = W
	goto Y
Z:
	base.MemoryCopy(m, g - -64, l1+i+1, l)
	goto aa
F:
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	Fn8929(m, 0, 2, 9269008, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	ae = c + 1
	if uint32(e) <= uint32(ae) {
		b = c
		d = f
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1+ae))))
	if aV != 44 {
		b = c
		d = f
		goto a
	}
	J = c + 2
	if uint32(e) <= uint32(J) {
		b = J
		d = f
		goto a
	}
	r = J
ab:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1+r))))
	if aW == 58 {
		b = r
		d = f
		goto a
	}
	af = r + 1
	if af != e {
		r = af
		goto ab
	}
	goto h
H:
	s = c + 2
	if uint32(e) <= uint32(s) {
		goto ac
	}
	t = s
ad:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t))))
	if a2 == 58 {
		n = t
		goto ae
	}
	ag = t + 1
	if e != ag {
		t = ag
		goto ad
	}
	n = e
ae:
	if uint32(n) <= uint32(s) {
		v = n
		goto c
	}
	ah = 2
	ai = Fn9500(m, j+ah, n+B-ah)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	u = ai
k:
	o = u + 1
	K = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aj = K & 255
	if aj == 32 {
		u = o
		goto k
	}
	if 4294967290 < uint32(K-14) {
		u = o
		goto k
	}
	ak = 1
	switch aj - 43 {
	case 0:
		al = ak
		goto l
	default:
	case 2:
		goto af
	}
	am = o - 1
	an = K
	ao = ak
ag:
	ap = 0
	aq = an - 48
	if uint32(aq) <= 9 {
		goto ah
	}
	N = ap
ai:
	if ao != 0 {
		goto aj
	}
	aw = N
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	Fn9443(m, ai)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	v = n
	goto c
ac:
	v = s
	goto c
l:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	am = o
	an = a4
	ao = al
	goto ag
af:
	al = 0
	goto l
ah:
	L = am + 1
	ar = aq
	as = ap
al:
	at = 10
	au = as*at - ar
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	av = a5 - 48
	if uint32(av) < uint32(at) {
		L = L + 1
		ar = av
		as = au
		goto al
	}
	N = au
	goto ai
aj:
	aw = 0 - N
	goto ak
}
func Fn8886(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, k, A, Y, Z, aa, b, ab, ac, ad, g, s, B, ae, af, J int32
	var C, ag, ah, K, ai, aj, D, L, E, N, l, n, O, ak, al, am int32
	var P, Q, o, d, j, R, an, S, ao, t, ap, aq, u, v, F, e int32
	var w, x, G, c, ar, as, T, y, H, at, au, av, aw, p, z, i int32
	var I, U, ax, ay, V, az, aA, aB, f, aC, W, aD, h int32
	var aE, aF, aG, aH, q, aI, aJ, aK, aL, r int64
	X = m.G0
	k = X - 32
	m.G0 = k
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ac = Fn8877(m, l1, A, Y, Z, aa, l0+692, b, ab, 7)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if ac != 0 {
		h = 1
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s == 255 {
		goto k
	}
	if uint32(s) <= 250 {
		o = s
		d = b + 1
		goto g
	}
	switch s - 251 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	P = 1157
	if uint32(g) < 9 {
		f = P
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+1))
	if Q == -2 {
		f = P
		goto a
	}
	o = Q
	d = b + 9
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o
	j = 0
	switch o + 1 {
	case 0:
		R = d
		goto i
	case 1:
		goto o
	default:
		h = j
	}
b:
	m.G0 = k + 32
	return h
c:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	Fn8929(m, 0, 2, 9230117, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	W = 0
	Fn8929(m, W, 2, 8907717, W)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	h = 1
	goto b
j:
	f = 1138
	goto a
k:
	if g == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+568)) = 2000
	B = 0
	ae = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(l1)+561)) = ae
	af = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+565)) = uint8(af)
	J = l1 + 48
	C = g - 1
	if uint32(C) < 3 {
		n = B
		goto d
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+568)) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ah != 35 {
		goto q
	}
	if uint32(C) < 8 {
		n = B
		goto d
	}
	K = l1 + 561
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(K)+4)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(K))) = aj
	D = b + 9
r:
	L = 0
	E = b + 1 - D + C
	if E == L {
		n = L
		goto d
	}
	N = 512
	if N <= E {
		goto s
	}
	l = E
t:
	if l == 0 {
		n = l
		goto d
	}
	base.MemoryCopy(m, J, D, l)
	n = l
d:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+566)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(n+J))) = uint8(O)
	h = B
	goto b
p:
	f = 1147
	goto a
q:
	D = b + 3
	goto r
s:
	l = N
	goto t
o:
	u = 1182
	v = b - d + g
	if v == 0 {
		f = u
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(F) <= 250 {
		goto u
	}
	switch F - 251 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	if uint32(v) < 9 {
		f = u
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(d)+1))
	q = aH
	e = d + 9
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = q
	w = 1188
	x = b - e + g
	if x == 0 {
		f = w
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(G) <= 250 {
		goto y
	}
	switch G - 251 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
	}
	if uint32(x) < 9 {
		f = w
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(e)+1))
	r = aL
	c = e + 9
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = r
	if uint32(g) < uint32(c-b+4) {
		goto C
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+18)) = uint16(ar)
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+16)) = uint16(as)
	T = c + 4
	y = b - T + g
	if y == 0 {
		h = j
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32(H) <= 250 {
		p = H
		z = c + 5
		goto h
	}
	switch H - 251 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	if uint32(y) < 9 {
		h = j
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+5))
	p = aw
	z = c + 13
h:
	switch p + 2 {
	case 0, 2:
		h = j
		goto b
	default:
		i = p
		I = z
	}
G:
	U = I - b
	if uint32(g-U) < uint32(i) {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, _consts[49]))
	V = m.T0[ay].(func(*base.Module, int32) int32)(m, i+1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = V
	if i != 0 {
		goto I
	}
J:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(aA+i))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = i
	h = j
	goto b
i:
	an = *(*int32)(unsafe.Add(a, _consts[49]))
	S = m.T0[an].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = S
	t = g - 1
	if t != 0 {
		goto K
	}
L:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+t))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = t
	h = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = -1
	R = b + 1
	goto i
n:
	if uint32(g) < 4 {
		goto M
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	o = al | am<<16
	d = b + 4
	goto g
m:
	if !(uint32(g) < 3) {
		ak = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
		o = ak
		d = b + 3
		goto g
	}
	f = 1157
	goto a
M:
	f = 1157
	goto a
K:
	base.MemoryCopy(m, S, R, t)
	goto L
u:
	q = base.I64_extend_i32_u(F)
	e = d + 1
	goto e
x:
	if uint32(v) < 4 {
		f = u
		goto a
	}
	aF = int64(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	q = aF | aG<<16
	e = d + 4
	goto e
w:
	if uint32(v) < 3 {
		f = u
		goto a
	}
	aE = int64(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	q = aE
	e = d + 3
	goto e
v:
	q = 4294967295
	e = d + 1
	goto e
y:
	r = base.I64_extend_i32_u(G)
	c = e + 1
	goto f
B:
	if uint32(x) < 4 {
		f = w
		goto a
	}
	aJ = int64(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	r = aJ | aK<<16
	c = e + 4
	goto f
A:
	if uint32(x) < 3 {
		f = w
		goto a
	}
	aI = int64(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	r = aI
	c = e + 3
	goto f
z:
	r = 4294967295
	c = e + 1
	goto f
C:
	f = 1192
	goto a
D:
	i = -1
	I = c + 5
	goto G
F:
	if uint32(y) < 4 {
		h = j
		goto b
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	p = au | av<<16
	z = c + 8
	goto h
E:
	if uint32(y) < 3 {
		h = j
		goto b
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	p = at
	z = c + 7
	goto h
H:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = i - g + U
	Fn8929(m, 0, 2, 8774337, k+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	h = 1
	goto b
I:
	base.MemoryCopy(m, V, I, i)
	goto J
}
func Fn9257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, at, p, au, f, b, av, B, t, C, aw, ax, D, ay, O, P int32
	var az, aA, Q, R, w, E, aB, F, g, aC, aD, aE, u, aF, aG, k int32
	var aH, S, T, aI, aJ, U, aK, V, G, aL, W, aM, aN, aO, X, aP int32
	var aQ, Y, Z, x, aa, ab, l, i, aR, ac, ad, aS, y, d, H, ae int32
	var af, q, I, ag, r, aT, aU, s, aV, aW, n, aX, ah, aY, ai, aj int32
	var aZ, a0, ak, J, K, L, N, al, a1, h, j, a2, a3, v, a4, a5 int32
	var o, a6, am, an, ao, a7, a8, z, a9, A, ap, aq, ba, c int32
	var ar, bb, as int64
	e = 0
	at = m.G0
	p = at - 144
	m.G0 = p
	if l1 == e {
		goto p
	}
	if l1 != -1 {
		goto q
	}
	f = 0
r:
	if uint32(f-1) <= 32766 {
		goto s
	}
	V = 0
	base.MemoryFill(m, p, V, int32(144))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if G == V {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if W == 0 {
		goto e
	}
	aM = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, G, l0, p)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = aM
t:
	Z = 8192
	if Y != 0 {
		l = Z
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(p)+48))
	if ar <= 0 {
		l = Z
		goto c
	}
	bb = int64(*(*int32)(unsafe.Add(a, uint32(l0)+104)))
	as = ar - bb
	if as <= 0 {
		goto u
	}
	x = base.I32_wrap_i64(as) - -8192
v:
	if uint32(f) < uint32(x) {
		goto w
	}
	aa = x
x:
	if l1 != -1 {
		goto y
	}
	ab = x
z:
	l = ab
c:
	i = Fn9502(m, l&-8+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if i == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 22
	ac = i + 16
	ad = Fn9240(m, l0, ac, l)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ad <= 0 {
		A = i
		goto f
	}
	y = l
	d = i
	H = ad
	ae = 0
	af = ac
A:
	q = H + ae
	if uint32(y) <= uint32(q+2048) {
		goto B
	}
	K = y
	L = d
	N = H + af
C:
	al = Fn9240(m, l0, N, K-q)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if 0 < al {
		y = K
		d = L
		H = al
		ae = q
		af = N
		goto A
	}
	h = L
	j = q
D:
	if j == 0 {
		A = h
		goto f
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a2&64 != 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a3 != 1 {
		goto g
	}
	v = Fn9495(m, h, 1, j, 24)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = a5 & -513
	z = v
h:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(z+j)+16)) = uint8(a9)
	c = z
b:
	m.G0 = p + 144
	return c
p:
	au = *(*int32)(unsafe.Add(a, _consts[45]))
	c = au
	goto b
q:
	f = l1
	goto r
s:
	b = Fn9502(m, f&32760+24)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if b == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 22
	B = b + 16
	if l1 == -1 {
		g = e
		goto i
	}
	t = e
	C = B
E:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if aw <= ax {
		goto F
	}
G:
	E = Fn9240(m, l0, C, f-t)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if E <= 0 {
		goto j
	}
	F = t + E
	if uint32(F) < uint32(f) {
		t = F
		C = E + C
		goto E
	}
	g = F
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(g+B))) = uint8(aC)
	if uint32(int32(uint32(f)>>1)) <= uint32(g) {
		goto H
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aD&64 != 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE != 1 {
		goto k
	}
	u = Fn9495(m, b, 1, g, 24)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
		aG = *(*int32)(unsafe.Add(a, uint32(u)+4))
		*(*int32)(unsafe.Add(a, uint32(u)+4)) = aG & -513
		c = u
		goto b
	}
a:
	return 0
I:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if U&64 != 0 {
		c = e
		goto b
	}
	if U&128 != 0 {
		goto J
	}
	Fn9443(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = e
	goto b
K:
	if t == 0 {
		goto I
	}
	g = t
	goto i
j:
	goto K
F:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if D&8 != 0 {
		w = D
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	if O == 0 {
		w = D
		goto d
	}
	P = 0
	az = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 12, P, P)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if az != -1 {
		w = Q
		goto d
	}
	R = Q | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(R)
	w = R
d:
	if w&8 != 0 {
		goto j
	}
	goto G
H:
	c = b
	goto b
k:
	k = Fn9490(m, g&-8+24)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 22
	S = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	T = g + S
	if T != 0 {
		goto L
	}
M:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aI&64 != 0 {
		c = k
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ - 1
	c = k
	goto b
L:
	base.MemoryCopy(m, k+16, B, T)
	goto M
J:
	Fn28045(m, b)
	a = m.M
	c = e
	goto b
e:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	if X == 0 {
		goto N
	}
	aP = m.T0[X].(func(*base.Module, int32, int32) int32)(m, l0, p)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Y = aP
	goto t
N:
	l = 8192
	goto c
u:
	x = 8192
	goto v
w:
	aa = l1
	goto x
y:
	ab = aa
	goto z
l:
	Fn9443(m, aq)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = e
	goto b
f:
	ap = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if ap&64 != 0 {
		c = e
		goto b
	}
	if ap&128 == 0 {
		aq = A
		goto l
	}
	Fn28045(m, A)
	a = m.M
	c = e
	goto b
m:
	K = r
	L = J
	N = J + q + 16
	goto C
B:
	if q == f {
		goto O
	}
	I = y - -8192
	if uint32(f) < uint32(I) {
		goto P
	}
	ag = I
Q:
	if l1 != -1 {
		goto R
	}
	r = I
S:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aT&64 != 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 1 {
		goto n
	}
	s = Fn9507(m, d, 1, r, 24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if s == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	aW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aW & -513
	J = s
	goto m
O:
	h = d
	j = f
	goto D
P:
	ag = l1
	goto Q
R:
	r = ag
	goto S
o:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ak&64 != 0 {
		c = e
		goto b
	}
	if ak&128 == 0 {
		aq = d
		goto l
	}
	Fn28045(m, d)
	a = m.M
	c = e
	goto b
n:
	n = Fn9502(m, r&-8+24)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 22
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = aY + ah
	if ai != 0 {
		goto T
	}
U:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aZ&64 == 0 {
		goto V
	}
W:
	J = n
	goto m
T:
	aj = 16
	base.MemoryCopy(m, n+aj, d+aj, ai)
	goto U
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a0 - 1
	goto W
g:
	o = Fn9490(m, j&-8+24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 22
	am = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	an = j + am
	if an != 0 {
		goto X
	}
Y:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if a7&64 != 0 {
		z = o
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 - 1
	z = o
	goto h
X:
	ao = 16
	base.MemoryCopy(m, o+ao, h+ao, an)
	goto Y
}
func Fn9889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Q, c, R, S, r, s, aZ, t, i, T, a0, u, a1, a2, a3, b int32
	var a4, h, a5, j, U, a6, v, V, a7, W, a8, X, Y, a9, Z, ba int32
	var bb, aa, bc, bd, ab, be, ac, bf, ad, bg, bh, ae, af, ag, f, ah int32
	var w, x, bi, e, bj, bk, ai, y, aj, l, z, bl, A, B, C, ak int32
	var al, am, D, an, E, ao, F, bm, ap, bn, bo, bp, bq, aq, br, ar int32
	var bs, as, bt, bu, G, at, g, au, av, bv, n, aw, bw, H, bx, ax int32
	var by, bz, ay, az, aA, aB, aC, bA, o, aD, bB, I, bC, aE, bD, bE int32
	var aF, aG, aH, J, aI, aJ, bF, p, aK, bG, d, bH, bI, aL, bJ, k int32
	var aM, aN, aO, aP, bK, q, aQ, bL, K, bM, bN, aR, L, N, aS, bO int32
	var aT, bP, aU, aV, O, aW, bQ, P, bR, aX, aY, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	_ = bp
	Q = m.G0
	c = Q + -64
	m.G0 = c
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R != 0 {
		goto t
	}
u:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto j
	}
	if l3 == 32 {
		goto v
	}
	aB = 23
	if g == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aC == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = bA
	aD = aC << 4
w:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if bB == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	bC = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if bC != 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if bD != aB {
		goto e
	}
	bE = Fn28009(m, aE+16, 8663596, aB)
	a = m.M
	if bE == 0 {
		aH = I
		goto x
	}
e:
	aF = 16
	aG = aD - aF
	if aG != 0 {
		o = o + aF
		aD = aG
		goto w
	}
k:
	aH = 0
x:
	J = aH
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if aJ == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	p = bF
	aK = aJ << 4
z:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if bG == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bH != l2 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = Fn11331(m, 25637332, bI)
	a = m.M
	if aL == 0 {
		goto A
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	k = bJ
B:
	if k == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aN = l3 & aM
	if aN|J == 0 {
		goto C
	}
	if aM&128 == 0 {
		goto D
	}
E:
	if aN == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aW == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[50]))
	P = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, d, l3, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	if J == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
c:
	aX = 16
	aY = aK - aX
	if aY != 0 {
		p = p + aX
		aK = aY
		goto z
	}
j:
	m.G0 = c - -64
	return
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	Fn11874(m, 64, 9038149, c+32)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b4
	Fn11874(m, 1, 8909678, c+16)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bX = Fn9726(m, l3)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b0 = Fn9726(m, bZ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	Fn11874(m, 1, 9245773, c)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	Fn11874(m, 64, 8464366, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	Fn11874(m, 64, 9033773, Q+-16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn11874(m, 64, 8442602, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Fn11874(m, 64, 8826403, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn11874(m, 64, 8464101, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	S = R
	r = 0
L:
	s = *(*int32)(unsafe.Add(a, uint32(l1+12+r<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aZ != 0 {
		goto M
	}
	G = S
N:
	at = r + 1
	if uint32(at) < uint32(G) {
		S = G
		r = at
		goto L
	}
	goto u
M:
	t = 0
O:
	i = *(*int32)(unsafe.Add(a, uint32(s+12+t<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if T != 0 {
		goto P
	}
Q:
	u = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if a1 != 6 {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	b = Fn9884(m, a2, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	h = Fn11712(m, b, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	U = Fn11331(m, 25637332, h)
	a = m.M
	if U == 0 {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	v = a6
S:
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if V&64 != 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	W = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto f
	}
	if V&128 != 0 {
		goto T
	}
	Fn9443(m, h)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
f:
	if v == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if X&l3 != 0 {
		goto g
	}
	if l4&X == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y&64 != 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto b
	}
	if Y&128 == 0 {
		goto m
	}
	Fn28045(m, b)
	a = m.M
b:
	as = t + 1
	bt = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(as) < uint32(bt) {
		t = as
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = bu
	goto N
P:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if a0 == 3 {
		goto K
	}
	goto Q
a:
	return
R:
	v = 0
	goto S
T:
	Fn28045(m, h)
	a = m.M
	goto f
m:
	Fn9443(m, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
g:
	ba = *(*int32)(unsafe.Add(a, _consts[51]))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	aa = int32(uint32(bb)>>30) & 2
	if j != 0 {
		goto U
	}
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bp = Fn9728(m, l0, b, 0, aa, l2, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aq&64 != 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = br - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		goto b
	}
	if aq&128 == 0 {
		goto m
	}
	Fn28045(m, b)
	a = m.M
	goto b
U:
	bc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = Fn9728(m, l0, b, bc, aa, l2, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac&64 != 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = bf - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		goto h
	}
	if ac&128 != 0 {
		goto V
	}
	Fn9443(m, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
h:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bh == 0 {
		goto b
	}
	ae = ab + 32
	af = 0
	ag = af
	f = af
W:
	ah = j + 12 + f<<2
	w = *(*int32)(unsafe.Add(a, uint32(ah)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if x == 258 {
		goto I
	}
	if x == 549 {
		goto X
	}
	if ag&1 != 0 {
		goto H
	}
	F = ah
n:
	Fn9871(m, ab+f*24+40, F, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ap = f + 1
	bn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(ap) < uint32(bn) {
		ag = base.B2i32(x == 549)
		f = ap
		goto W
	}
	goto b
V:
	Fn28045(m, b)
	a = m.M
	goto h
X:
	bi = *(*int32)(unsafe.Add(a, uint32(w)+8))
	e = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bj&64 == 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(ae+f*24))) = e
	ai = w + 12
	if f == 0 {
		F = ai
		goto n
	}
	y = ae
	aj = f
aa:
	l = *(*int32)(unsafe.Add(a, uint32(y)))
	if l == 0 {
		goto o
	}
	if l == e {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != bl {
		goto o
	}
	A = 0
	if z == A {
		E = A
		goto p
	}
	B = l + 16
	C = e + 16
	ak = z
ab:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if al == am {
		goto ac
	}
	E = al - am
p:
	if E == 0 {
		goto l
	}
o:
	ao = aj - 1
	if ao != 0 {
		y = y + 24
		aj = ao
		goto aa
	}
	F = ai
	goto n
Y:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bk + 1
	goto Z
ac:
	D = 1
	an = ak - D
	if an != 0 {
		B = B + D
		C = C + D
		ak = an
		goto ab
	}
	E = A
	goto p
v:
	au = 23
	if g == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if av == 0 {
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	n = bv
	aw = av << 4
ad:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if bw == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if bx != l2-1+1 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if by != au {
		goto i
	}
	bz = Fn28009(m, ax+16, 8663596, au)
	a = m.M
	if bz == 0 {
		aA = H
		goto ae
	}
i:
	ay = 16
	az = aw - ay
	if az != 0 {
		n = n + ay
		aw = az
		goto ad
	}
q:
	aA = 0
ae:
	J = aA
	goto y
A:
	k = 0
	goto B
D:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if aP != 0 {
		goto af
	}
r:
	O = 0
s:
	if O != 0 {
		goto G
	}
	goto E
af:
	bK = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	q = bK
	aQ = aP << 4
ag:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	if bL == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if K == d {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bM != bN {
		goto d
	}
	aR = 1
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L == N {
		O = aR
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if aS != bO {
		goto d
	}
	aT = 16
	bP = Fn28009(m, L+aT, N+aT, aS)
	a = m.M
	if bP == 0 {
		O = aR
		goto s
	}
d:
	aU = 16
	aV = aQ - aU
	if aV != 0 {
		q = q + aU
		aQ = aV
		goto ag
	}
	goto r
	goto r
}
func Fn10554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, T, U, V, b, W, X, Y, h, Z, t, aa, u, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, i, an, ao, ap, aq, j, k int32
	var ar, as, l, v, at, au, av, aw, ax, ay, w, az, aA, aB, x, aC int32
	var y, aD, aE, aF, z, n, aG, o, aH, aI, c, A, aJ, aK, aL, aM int32
	var B, aN, aO, aP, C, aQ, f, aR, D, e, aS, aT, E, F, aU, p int32
	var aV, G, aW, H, aX, aY, aZ, q, a0, a1, a2, a3, a4, d, I, a5 int32
	var J, K, a6, a7, a8, L, a9, ba, bb, bc, bd, be, bf, bg, N, bh int32
	var bi, r, bj, O, bk, P, bl, bm, bn, bo, bp, bq, s, br, Q, bs int32
	var R, bt, bu, bv, g, bw int32
	var bx int64
	_, _, _ = a4, a6, ba
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn10552(m, l0+U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[31]))
	if X != 0 {
		goto o
	}
	switch b + 1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+68))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if an != 62 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	if ao != 1 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[52]))
	if ap != 7408 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + as
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if v&65280 == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
g:
	Fn11626(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn11621(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn9488(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if br == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bs - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
h:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = bv + 28
e:
	bw = m.G0
	m.G0 = bw + 32
	return g
n:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = bp
	goto e
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if Z == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aa - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
i:
	if uint32(b-1) <= 4294967293 {
		goto r
	}
s:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if af&6 == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ag)+8)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = ah
	goto e
r:
	Fn11621(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9488(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto s
q:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ak == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+al)+8)) = 2
	goto b
p:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 3
	goto b
c:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax != 0 {
		goto t
	}
	w = 0
u:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = aB + 3
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = aC & 776
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aE != 1 {
		goto v
	}
	z = x
w:
	n = z << 4
	aG = *(*int32)(unsafe.Add(a, _consts[53]))
	o = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(aG-o) < uint32(n) {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = o + n
	c = o
	A = y | 1114112
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aJ&16 != 0 {
		goto z
	}
	aL = Fn10057(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	B = aL
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aO != 0 {
		goto B
	}
C:
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C != 0 {
		e = C
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = Fn9490(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		e = f
		goto j
	}
	base.MemoryFill(m, f, int32(0), D)
	e = f
j:
	if e&1 != 0 {
		goto D
	}
	E = e
E:
	*(*int32)(unsafe.Add(a, _consts[32])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = E
	F = *(*int32)(unsafe.Add(a, _consts[52]))
	if F == 7408 {
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a1 | 131072
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if a3&4 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = c
d:
	Fn11626(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn11621(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn9488(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[31]))
	if bg == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N)+24)))
	if bh != 149 {
		goto H
	}
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + bi
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if bj == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bk - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
k:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bn&6 == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bo)+8)) = 0
	goto f
t:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + ay
	goto u
v:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z = aF + x
	goto w
x:
	aH = Fn10060(m, n)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = aH
	A = y | 1376256
	goto y
z:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	B = aK
	goto A
B:
	Fn10058(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto C
D:
	aS = *(*int32)(unsafe.Add(a, _consts[55]))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+e)))
	E = aT
	goto E
F:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aU
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aV == 0 {
		q = c
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aW - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		q = c
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[32]))
	q = aZ
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	g = a0 | 1
	goto e
G:
	a4 = 25638368
	d = *(*int32)(unsafe.Add(a, _consts[56]))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[56])) = I
	bx = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, _consts[54])) = bx
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = a5 - d
	if J == 16384 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, _consts[57]))
	if 31 < uint32(L) {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[58]))
	if J != a9 {
		goto m
	}
	ba = 25639492
	bb = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int32)(unsafe.Add(a, _consts[57])) = L + 1
	*(*int32)(unsafe.Add(a, _consts[59])) = d
	goto d
J:
	K = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(K) <= 31 {
		goto K
	}
	Fn9443(m, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto d
K:
	a6 = 25639500
	a7 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
	*(*int32)(unsafe.Add(a, _consts[60])) = K + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = d
	goto d
m:
	Fn9443(m, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto d
H:
	*(*int32)(unsafe.Add(a, _consts[62])) = N
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25638744
	goto I
}
func Fn11323(m *base.Module, l0 int32) {
	a := m.M
	var an, ao, b, t, c, u, v, ap, w, l, x, aq, ar, as, y, z int32
	var A, d, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, B, C int32
	var p, D, aF, aG, E, F, G, e, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, H, I, q, J, K, n, L, aX int32
	var aY, aZ, N, O, P, f, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, Q, R, r, S, bc, bd, T, U, V, g, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, W, k, X, bu int32
	var bv, bw, h, Y, bx, Z, by, aa, ab, s, ac, i, ad, bz, ae, bA int32
	var af, ag, o, bB, bC, j, ah, bD, ai, bE, aj, ak, bF, al, am, bG int32
	var bH int32
	an = m.G0
	m.G0 = an - 32
	ao = m.G0
	if ao < 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u&4 != 0 {
		goto h
	}
	I = u & 16
	if t != 0 {
		goto i
	}
	if I != 0 {
		goto c
	}
	s = c + 20
	ac = b * 24
j:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	if i == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ad&64 != 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = bz - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto e
	}
	if ad&128 != 0 {
		goto k
	}
	Fn9443(m, i)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
e:
	af = 24
	ag = ac - af
	if ag != 0 {
		s = s + af
		ac = ag
		goto j
	}
c:
	ak = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = bF << 2
	am = ak - al
	if am == ak {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, bG+al, int32(255), am)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	bH = m.G0
	m.G0 = bH + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if t == 0 {
		goto b
	}
	v = c + b<<4
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ap != b {
		goto l
	}
	C = b & 7
	if C != 0 {
		goto m
	}
	G = c
n:
	if uint32((b-1)&268435455) < 7 {
		goto b
	}
	e = G
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aH].(func(*base.Module, int32))(m, e)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aJ].(func(*base.Module, int32))(m, e+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aL].(func(*base.Module, int32))(m, e+32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aN].(func(*base.Module, int32))(m, e+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aP].(func(*base.Module, int32))(m, e - -64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aR].(func(*base.Module, int32))(m, e+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aT].(func(*base.Module, int32))(m, e+96)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aV].(func(*base.Module, int32))(m, e+112)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	H = e + 128
	if H != v {
		e = H
		goto o
	}
	goto b
l:
	w = b & 3
	if w != 0 {
		goto p
	}
	A = c
q:
	if uint32((b-1)&268435455) < 3 {
		goto b
	}
	d = A
r:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if at != 0 {
		goto s
	}
t:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d+24))))
	if aw != 0 {
		goto u
	}
v:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+40))))
	if az != 0 {
		goto w
	}
x:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d+56))))
	if aC != 0 {
		goto y
	}
z:
	B = d - -64
	if B != v {
		d = B
		goto r
	}
	goto b
p:
	l = c
	x = w
A:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if aq != 0 {
		goto B
	}
C:
	y = l + 16
	z = x - 1
	if z != 0 {
		l = y
		x = z
		goto A
	}
	A = y
	goto q
B:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[ar].(func(*base.Module, int32))(m, l)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto C
	}
a:
	return
s:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[au].(func(*base.Module, int32))(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto t
u:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[ax].(func(*base.Module, int32))(m, d+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto v
w:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aA].(func(*base.Module, int32))(m, d+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto x
y:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aD].(func(*base.Module, int32))(m, d+48)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto z
m:
	p = c
	D = C
D:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aF].(func(*base.Module, int32))(m, p)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	E = p + 16
	F = D - 1
	if F != 0 {
		p = E
		D = F
		goto D
	}
	G = E
	goto n
E:
	o = c
F:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bB].(func(*base.Module, int32))(m, o)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(o+20)))
	if j == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ah&64 != 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = bD - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto f
	}
	if ah&128 != 0 {
		goto G
	}
	Fn9443(m, j)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
f:
	aj = o + 24
	if aj != q {
		o = aj
		goto F
	}
	goto c
i:
	q = c + b*24
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I != 0 {
		goto H
	}
	if J == b {
		goto E
	}
	k = c
	X = b * 24
I:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if bu == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bv].(func(*base.Module, int32))(m, k)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(k+20)))
	if h == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Y&64 != 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = bx - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto d
	}
	if Y&128 != 0 {
		goto J
	}
	Fn9443(m, h)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
d:
	aa = 24
	ab = X - aa
	if ab != 0 {
		k = k + aa
		X = ab
		goto I
	}
	goto c
H:
	if J != b {
		goto K
	}
	R = b & 7
	if R != 0 {
		goto L
	}
	V = c
M:
	if uint32((b-1)&536870911) < 7 {
		goto c
	}
	g = V
N:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[be].(func(*base.Module, int32))(m, g)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bg].(func(*base.Module, int32))(m, g+24)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bi].(func(*base.Module, int32))(m, g+48)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bk].(func(*base.Module, int32))(m, g+72)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bm].(func(*base.Module, int32))(m, g+96)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bo].(func(*base.Module, int32))(m, g+120)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bq].(func(*base.Module, int32))(m, g+144)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bs].(func(*base.Module, int32))(m, g+168)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	W = g + 192
	if W != q {
		g = W
		goto N
	}
	goto c
K:
	K = b & 3
	if K != 0 {
		goto O
	}
	P = c
P:
	if uint32((b-1)&536870911) < 3 {
		goto c
	}
	f = P
Q:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if a0 != 0 {
		goto R
	}
S:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+32))))
	if a3 != 0 {
		goto T
	}
U:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+56))))
	if a6 != 0 {
		goto V
	}
W:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+80))))
	if a9 != 0 {
		goto X
	}
Y:
	Q = f + 96
	if Q != q {
		f = Q
		goto Q
	}
	goto c
O:
	n = c
	L = K
Z:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if aX != 0 {
		goto aa
	}
ab:
	N = n + 24
	O = L - 1
	if O != 0 {
		n = N
		L = O
		goto Z
	}
	P = N
	goto P
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aY].(func(*base.Module, int32))(m, n)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto ab
R:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[a1].(func(*base.Module, int32))(m, f)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto S
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[a4].(func(*base.Module, int32))(m, f+24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto U
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[a7].(func(*base.Module, int32))(m, f+48)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto W
X:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[ba].(func(*base.Module, int32))(m, f+72)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto Y
L:
	r = c
	S = R
ac:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bc].(func(*base.Module, int32))(m, r)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	T = r + 24
	U = S - 1
	if U != 0 {
		r = T
		S = U
		goto ac
	}
	V = T
	goto M
J:
	Fn28045(m, h)
	a = m.M
	goto d
k:
	Fn28045(m, i)
	a = m.M
	goto e
G:
	Fn28045(m, j)
	a = m.M
	goto f
}
func Fn12452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var T, aG, d, h, aH, aI, U, x, l, V, W, X, Y, Z, aa, y int32
	var z, aJ, aK, r, aL, ab, A, ac, ad, ae, B, C, aM, aN, aO, f int32
	var af, D, E, ag, aP, ah, s, aQ, aR, aS, aT, F, aU, aV, aW, ai int32
	var aX, aY, b, aZ, aj, a0, a1, ak, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, t, bc, bd, be, bf, bg, bh, u, bi, bj, bk, bl, al, bm int32
	var bn, G, bo, am, i, bp, bq, br, bs, bt, bu, bv, H, bw, bx, by int32
	var bz, bA, bB, bC, n, bD, bE, bF, bG, an, bH, bI, bJ, bK, bL, bM int32
	var o, bN, bO, bP, bQ, bR, I, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, ao, J, ap, aq, b2, b3, b4, b5, v, b6, b7, g, b8, b9, ca int32
	var cb, p, cc, ar, K, L, N, as, at, O, au, P, cd, ce, cf, cg int32
	var ch, ci, av, cj, ck, cl, cm, cn, aw, Q, j, ax, q, R, co, cp int32
	var ay, cq, S, az, cr, cs, aA, w, aB, aC, ct, cu, aD, aE, cv, e int32
	var cw, cx, cy, aF, cz, cA, c int32
	var k int64
	_, _, _, _ = aL, cf, cm, cx
	T = 0
	aG = m.G0
	d = aG - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = T
	if l2 == T {
		goto g
	}
	h = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l2 == aH {
		f = h
		goto e
	}
	if l2 != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if ae == 2147483647 {
		f = h
		goto e
	}
	B = ad
	C = ae
y:
	aM = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C < aM {
		f = h
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+C*20)))
	f = aO
e:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = f
	if f != 0 {
		goto g
	}
	af = 8709409
	if l2 == af {
		goto z
	}
	if l2 == 0 {
		goto A
	}
	D = l2
	E = af
B:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ag != aP {
		goto C
	}
	ah = 1
	if ag != 0 {
		D = D + ah
		E = E + ah
		goto B
	}
	s = 1
i:
	if s == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aR = Fn12520(m, aQ, l2, d+76)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 <= aR {
		goto g
	}
	Fn12391(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if F != 0 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, _consts[63]))
	ai = m.T0[aW].(func(*base.Module, int32) int32)(m, 52)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if ai != 0 {
		b = ai
		goto l
	}
	Fn12391(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = d + 80
	return c
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	U = Fn12223(m, aI, l2)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	l = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if l == 0 {
		f = h
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)+12))
	W = (l - 1) & U
	X = V + W<<3
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y == 0 {
		f = h
		goto e
	}
	Z = W
	aa = Y
	y = X
E:
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 2147483647 {
		goto m
	}
	if aa != U {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+z<<3)))
	if aK == l2 {
		B = x
		C = z
		goto y
	}
m:
	r = Z + 1
	aL = base.B2i32(r == l)
	if r == l {
		goto F
	}
	ab = r
G:
	if r == l {
		goto H
	}
	A = y + 8
I:
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if ac != 0 {
		Z = ab
		aa = ac
		y = A
		goto E
	}
	f = h
	goto e
F:
	ab = 0
	goto G
H:
	A = V
	goto I
z:
	s = 1
	goto i
A:
	s = 0
	goto i
C:
	s = 0
	goto i
a:
	return 0
l:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	a0 = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	if a1 != 0 {
		goto J
	}
	ak = Fn12689(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if ak != 0 {
		goto n
	}
	Fn12391(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
n:
	a4 = *(*int32)(unsafe.Add(a, _consts[64]))
	if a4 == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[65]))
	if a5 == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[65]))
	m.T0[a6].(func(*base.Module, int32))(m, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a8 != 0 {
		goto p
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if a9 != 0 {
		goto p
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if ba != 0 {
		goto K
	}
	if uint32(l4) <= uint32(l3) {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	be = Fn12485(m, bd, b, l3, l4-l3)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if 0 <= be {
		goto d
	}
	Fn12391(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
d:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bj != 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bk == 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bl == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(al)+44))
	if bm == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bn == 0 {
		goto L
	}
	I = Fn12688(m, l3, l4-l3)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if I == 0 {
		goto M
	}
N:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+64))
	if bV != 0 {
		goto O
	}
P:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bZ = Fn12635(m, l0+108, bX, bY, b, I)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bZ & b1
	ao = 136
	J = I
	ap = -9
Q:
	aq = l0 + ao
	b2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = b2 & ap
	if J != 0 {
		aF = J
		goto q
	}
	c = b
	goto b
D:
	aU = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = aV - 1
	b = F
	goto l
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	goto n
p:
	if l3 == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = Fn12453(m, l0, bh, l3, l4-l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if u == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = b
	goto d
K:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = Fn12453(m, l0, bb, l3, l4-l3)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = b
	goto d
q:
	cz = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[cz].(func(*base.Module, int32))(m, aF)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	c = b
	goto b
f:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+276)))
	if b3&8 != 0 {
		c = b
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+64))
	if b5 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if b6 != 3 {
		c = b
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if b7 != 0 {
		c = b
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(v)+40))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if l2 != b8 {
		goto h
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b9 != 105 {
		goto h
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if ca != 100 {
		goto h
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if cb != 0 {
		goto h
	}
	if g == 0 {
		goto R
	}
	p = g
S:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ar = cc - 9
	if 23 < uint32(ar) {
		goto r
	}
	if int32(1)<<(uint(ar)%32)&8388627 == 0 {
		goto r
	}
	p = p + 1
	goto S
L:
	if uint32(l4) <= uint32(l3) {
		goto s
	}
	G = l3
T:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bo != 38 {
		goto U
	}
	i = Fn12322(m, l0, l3)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if i != 0 {
		goto V
	}
s:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if bq == 0 {
		goto W
	}
	H = Fn12688(m, l3, l4-l3)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if H == 0 {
		goto X
	}
Y:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bA = Fn12635(m, l0+108, by, bz, b, H)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ao = 100
	J = H
	ap = bA
	goto Q
V:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if bC == 0 {
		o = i
		goto j
	}
	n = Fn12464(m, l1, l2, d+16, 50)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if n == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = Fn12633(m, l0+108, bF, bG, n, i)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if bI != 1 {
		goto aa
	}
ab:
	if n == d+16 {
		goto t
	}
	if l1 == n {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bJ].(func(*base.Module, int32))(m, n)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
t:
	if an == 0 {
		o = i
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[bL].(func(*base.Module, int32))(m, i)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	o = an
j:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bP = Fn12635(m, l0+108, bN, bO, b, o)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bP & bR
	aF = o
	goto q
U:
	am = G + 1
	if uint32(am) < uint32(l4) {
		G = am
		goto T
	}
	goto s
W:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bt = Fn12635(m, l0+108, br, bs, b, l3)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bt & bv
	c = b
	goto b
X:
	Fn12391(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto Y
Z:
	Fn12391(m, l0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	o = i
	goto j
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto ab
M:
	Fn12391(m, l0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto N
O:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = bW | 8
	goto P
h:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	av = Fn12621(m, ch, ci, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if av < 0 {
		goto ac
	}
	if av != 0 {
		goto ad
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = 0
	if b == j {
		e = j
		goto c
	}
	if aw == 0 {
		goto ae
	}
	q = aw
af:
	R = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if R == 0 {
		goto ag
	}
ah:
	if Q == 0 {
		e = j
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cp == 13 {
		e = j
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ay != 0 {
		goto ai
	}
	S = 0
aj:
	if R == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(R)+44))
	if az == 0 {
		goto u
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aA = Fn12298(m, az, cr, S, cs)
	a = m.M
	if aA != 0 {
		aE = aA
		goto ak
	}
u:
	w = 0
	aB = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if aB == w {
		e = w
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+44))
	if aC == 0 {
		e = w
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aD = Fn12298(m, aC, ct, S, cu)
	a = m.M
	if aD == 0 {
		e = w
		goto c
	}
	aE = aD
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(aE)+40))
	e = base.B2i32(uint32(cv-3) < 2)
c:
	if e == 0 {
		c = b
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cx = Fn12625(m, l0+108, cw, g, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	c = b
	goto b
v:
	if au != 0 {
		goto al
	}
am:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cf = Fn12619(m, l0+108, ce, g, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	c = b
	goto b
R:
	au = -1
	goto v
r:
	K = 1
	L = Fn12324(m, p, -1, K)
	a = m.M
	if L == 0 {
		O = K
		goto k
	}
	if p == L {
		O = K
		goto k
	}
	N = L
an:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	at = as - 9
	if 23 < uint32(at) {
		goto w
	}
	if int32(1)<<(uint(at)%32)&8388627 == 0 {
		goto w
	}
	N = N + 1
	goto an
k:
	au = O
	goto v
w:
	O = base.B2i32(as&255 != 0)
	goto k
al:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	P = 0
	Fn12393(m, l0, 1, 539, 2, g, P, P, P, 9322391, d)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto am
ac:
	Fn12391(m, l0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	c = b
	goto b
ad:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cm = Fn12619(m, l0+108, cl, g, b)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	c = b
	goto b
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ax == 0 {
		e = j
		goto c
	}
	q = ax
	goto af
ag:
	co = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if co == 0 {
		e = j
		goto c
	}
	goto ah
ai:
	cq = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	S = cq
	goto aj
}
func Fn12566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aE, e, i, f, Y, Z, q, l, D, aa, ab, aF, aG, c, y, ac int32
	var aH, aI, ad, aJ, aK, aL, ae, af, ag, aM, aN, E, aO, aP, b, r int32
	var F, ah, ai, G, aj, aQ, H, g, I, J, ak, aR, K, L, al, z int32
	var j, N, O, aS, s, t, aT, aU, am, A, k, P, Q, aV, u, v int32
	var h, R, an, w, n, S, ao, ap, aW, aX, d, T, aq, ar, as, at int32
	var aY, x, aZ, au, a0, a1, av, a2, a3, B, aw, a4, a5, a6, a7, a8 int32
	var U, p, a9, V, ax, ay, W, az, aA, aB, aC, C, aD, X, o int32
	aE = m.G0
	e = aE - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = i
x:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Z = 0
	if l0 == Z {
		goto y
	}
	q = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((l-48)&255) < 10 {
		c = q
		goto b
	}
	if uint32((l&223-65)&255) < 26 {
		c = q
		goto b
	}
	if uint32(l-45) < 2 {
		c = q
		goto b
	}
	if l == 95 {
		c = q
		goto b
	}
	if l == 126 {
		c = q
		goto b
	}
	D = base.I32_extend8_s(l)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aa&1 != 0 {
		goto z
	}
	if aa&4 == 0 {
		goto A
	}
	if D < 33 {
		c = 1
		goto b
	}
	if D == 33 {
		c = 0
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[67]))))
	c = aG
b:
	if c&255 != 0 {
		goto i
	}
	y = Y - 33
	if 31 < uint32(y) {
		b = i
		goto f
	}
	if int32(1)<<(uint(y)%32)&369102825 != 0 {
		goto i
	}
	if y != 4 {
		goto B
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((ae-48)&255) < 10 {
		goto p
	}
	switch ae&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto p
	default:
		b = i
	}
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if r == 91 {
		goto C
	}
	if 9 < uint32((r-48)&255) {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 9 < uint32((G-48)&255) {
		H = G
		g = b + 1
		goto n
	}
	if r == 48 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 9 < uint32((aj-48)&255) {
		goto D
	}
	switch r - 49 {
	case 0:
		goto q
	case 1:
		goto E
	default:
	}
a:
	h = b
	R = r
F:
	an = 0
	if l0 == an {
		goto G
	}
	w = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((n-48)&255) < 10 {
		d = w
		goto c
	}
	if uint32((n&223-65)&255) < 26 {
		d = w
		goto c
	}
	if uint32(n-45) < 2 {
		d = w
		goto c
	}
	if n == 95 {
		d = w
		goto c
	}
	if n == 126 {
		d = w
		goto c
	}
	S = base.I32_extend8_s(n)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ao&1 != 0 {
		goto H
	}
	if ao&4 == 0 {
		goto I
	}
	if S < 33 {
		d = 1
		goto c
	}
	if S == 33 {
		d = 0
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[67]))))
	d = aX
c:
	if d&255 != 0 {
		goto j
	}
	T = R&255 - 33
	if 28 < uint32(T) {
		x = h
		goto k
	}
	if int32(1)<<(uint(T)%32)&335548393 != 0 {
		goto j
	}
	if T != 4 {
		x = h
		goto k
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if uint32((aq-48)&255) < 10 {
		goto r
	}
	switch aq&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto r
	default:
		x = h
	}
k:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
J:
	if l0 == 0 {
		goto K
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if av != 0 {
		goto N
	}
O:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b != B {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	p = B
s:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a9 != 58 {
		X = p
		goto t
	}
	V = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if 9 < uint32((ax-48)&255) {
		o = V
		goto d
	}
	ay = p + 1
	W = 0
	az = ax
Q:
	if 214748364 < W {
		o = V
		goto d
	}
	aA = W * 10
	aB = (az - 48) & 255
	if aB^2147483647 < aA {
		o = V
		goto d
	}
	aC = aA + aB
	C = ay + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32((aD-48)&255) < 10 {
		ay = C
		W = aC
		az = aD
		goto Q
	}
	if l0 == 0 {
		X = C
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC
	X = C
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	o = 0
d:
	m.G0 = e + 16
	return o
u:
	b = f + 1
	goto f
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	if E == 0 {
		goto R
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aO == 64 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = aP
	goto f
S:
	aM = Fn12571(m, i, ad)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	E = aM
	goto v
i:
	if Y == 37 {
		goto T
	}
	ag = 1
U:
	f = f + ag
	goto x
y:
	c = Z
	goto b
z:
	ab = (D - 91) & 255
	if 35 <= uint32(ab) {
		c = 0
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[68]))))
	c = aF
	goto b
A:
	c = 0
	goto b
B:
	if y != 31 {
		b = i
		goto f
	}
	if l0 == 0 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ac != 0 {
		goto V
	}
W:
	ad = f - i
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if aJ&2 == 0 {
		goto S
	}
	aK = Fn12688(m, i, ad)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto e
	}
	E = aK
	goto v
V:
	aH = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[aH].(func(*base.Module, int32))(m, ac)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto W
	}
e:
	return 0
p:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((af-48)&255) < 10 {
		goto i
	}
	switch af&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto i
	default:
		b = i
		goto f
	}
T:
	ag = 3
	goto U
R:
	o = -1
	goto d
X:
	o = 1
	goto d
C:
	F = b + 1
Y:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ah == 0 {
		goto X
	}
	ai = F + 1
	if ah != 93 {
		F = ai
		goto Y
	}
	x = ai
	goto k
n:
	if H&255 != 46 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if 9 < uint32((I-48)&255) {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if 9 < uint32((J-48)&255) {
		K = J
		L = g + 2
		goto o
	}
	if I == 48 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if 9 < uint32((ak-48)&255) {
		goto Z
	}
	switch I - 49 {
	case 0:
		goto w
	case 1:
		goto aa
	default:
		goto a
	}
D:
	H = aj
	g = b + 2
	goto n
q:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	H = aQ
	g = b + 3
	goto n
E:
	if 53 < uint32(G&255) {
		goto a
	}
	goto q
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	if K&255 != 46 {
		goto a
	}
	al = e + 12
	z = 1
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 9 < uint32((N-48)&255) {
		t = z
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32((O-48)&255) {
		s = j + 1
		goto g
	}
	if N == 48 {
		t = z
		goto l
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if 9 < uint32((aS-48)&255) {
		s = j + 2
		goto g
	}
	switch N - 49 {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
		t = z
	}
l:
	if t != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if aU != 46 {
		goto a
	}
	am = e + 12
	A = 1
	k = *(*int32)(unsafe.Add(a, uint32(am)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 9 < uint32((P-48)&255) {
		v = A
		goto m
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 9 < uint32((Q-48)&255) {
		u = k + 1
		goto h
	}
	if P == 48 {
		v = A
		goto m
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if 9 < uint32((aV-48)&255) {
		u = k + 2
		goto h
	}
	switch P - 49 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
		v = A
	}
m:
	if v == 0 {
		goto J
	}
	goto a
Z:
	K = ak
	L = g + 3
	goto o
w:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	K = aR
	L = g + 4
	goto o
aa:
	if 53 < uint32(J&255) {
		goto a
	}
	goto w
g:
	*(*int32)(unsafe.Add(a, uint32(al))) = s
	t = 0
	goto l
ac:
	if uint32(O) <= 52 {
		s = j + 3
		goto g
	}
	if O != 53 {
		t = z
		goto l
	}
	s = j + 3
	goto g
ab:
	s = j + 3
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	v = 0
	goto m
ae:
	if uint32(Q) <= 52 {
		u = k + 3
		goto h
	}
	if Q != 53 {
		v = A
		goto m
	}
	u = k + 3
	goto h
ad:
	u = k + 3
	goto h
j:
	if R&255 == 37 {
		goto af
	}
	as = 1
ag:
	at = h + as
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	h = at
	R = aY
	goto F
G:
	d = an
	goto c
H:
	ap = (S - 91) & 255
	if 35 <= uint32(ap) {
		d = 0
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[68]))))
	d = aW
	goto c
I:
	d = 0
	goto c
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if uint32((ar-48)&255) < 10 {
		goto j
	}
	switch ar&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto j
	default:
		x = h
		goto k
	}
af:
	as = 3
	goto ag
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = aZ
	goto s
L:
	a0 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[a0].(func(*base.Module, int32))(m, au)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto e
	}
	goto M
N:
	a2 = *(*int32)(unsafe.Add(a, _consts[66]))
	m.T0[a2].(func(*base.Module, int32))(m, av)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	goto O
P:
	aw = B - b
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if a4&2 != 0 {
		goto ah
	}
	a7 = Fn12571(m, b, aw)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto e
	}
	U = a7
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = U
	if U != 0 {
		p = B
		goto s
	}
	o = -1
	goto d
ah:
	a5 = Fn12688(m, b, aw)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	U = a5
	goto ai
}
func Fn13224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, aZ, a0, E, F, a1, a2, Z, r, a3, aa, ab, G, a4, H int32
	var ac, a5, a6, ad, ae, u, v, w, b, x, l, y, z, a7, af, s int32
	var a8, ag, ah, I, a9, J, ai, ba, t, i, p, K, aj, ak, A, bb int32
	var al, am, L, an, N, e, bc, bd, O, P, be, bf, c, d, bg, bh int32
	var B, ao, C, ap, aq, ar, f, as, at, D, au, av, aw, ax, n, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, Q, aH, aI, bi, bj, bk, bl, bm int32
	var bn, bo, aJ, aK, R, q, aL, aM, aN, aO, aP, aQ, aR, aS, aT, S int32
	var aU, aV, bp, bq, br, bs, bt, bu, bv, aW, aX, T, j, k, U, V int32
	var bw, bx, by, bz, W, X, bA, bB, aY, Y, o int32
	g = 0
	if l0 == g {
		goto n
	}
	if l1 == 0 {
		goto o
	}
	if l0 == l1 {
		goto p
	}
	h = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch aZ - h {
	case 0:
		goto q
	case 1:
		goto r
	case 2, 3, 6, 7:
		goto s
	default:
		b = l0
		x = g
		l = g
		y = h
	case 17:
		o = h
		goto a
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 18 < uint32(z) {
		t = g
		goto d
	}
	if int32(1)<<(uint(z)%32)&408 == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if af != 0 {
		goto u
	}
	ah = l1
v:
	I = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if I == 0 {
		t = l1
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if a9 != 1 {
		t = l1
		goto d
	}
	J = I
	ai = 2
w:
	ba = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if 0 <= ba {
		t = l1
		goto d
	}
	i = J
	p = ai
	K = l1
j:
	if i == b {
		goto x
	}
	if l < 2 {
		goto h
	}
	if p != 3 {
		goto h
	}
	am = b
y:
	L = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if L == 0 {
		goto h
	}
	if L != i {
		am = L
		goto y
	}
	return 1
n:
	return -2
o:
	return -2
p:
	return 0
a:
	return o
b:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bg == d {
		goto z
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bh == d {
		goto A
	}
	B = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ao != 0 {
		goto B
	}
	f = B
	as = c
C:
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if at != 0 {
		goto D
	}
	ax = d
	n = B
E:
	if ax != as {
		goto F
	}
	if n <= f {
		R = d
		q = n
		goto k
	}
	ay = (n - f) & 7
	if ay == 0 {
		goto G
	}
	az = n
	aA = d
	aB = ay
H:
	aC = 1
	aD = az - aC
	aE = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	aF = aB - aC
	if aF != 0 {
		az = aD
		aA = aE
		aB = aF
		goto H
	}
	aG = aD
	Q = aE
I:
	if 4294967288 < uint32(f-n) {
		R = Q
		q = f
		goto k
	}
	aH = aG
	aI = Q
J:
	bi = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	aK = aH - 8
	if f < aK {
		aH = aK
		aI = aJ
		goto J
	}
	R = aJ
	q = f
k:
	if f <= q {
		T = c
		goto l
	}
	aL = (f - q) & 7
	if aL == 0 {
		goto K
	}
	aM = f
	aN = c
	aO = aL
L:
	aP = 1
	aQ = aM - aP
	aR = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	aS = aO - aP
	if aS != 0 {
		aM = aQ
		aN = aR
		aO = aS
		goto L
	}
	aT = aQ
	S = aR
M:
	if 4294967288 < uint32(q-f) {
		T = S
		goto l
	}
	aU = aT
	aV = S
N:
	bp = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(bv)+20))
	aX = aU - 8
	if q < aX {
		aU = aX
		aV = aW
		goto N
	}
	T = aW
l:
	j = T
	k = R
O:
	U = *(*int32)(unsafe.Add(a, uint32(k)+20))
	V = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if U == V {
		goto P
	}
	if U == 0 {
		goto Q
	}
	if V != 0 {
		j = V
		k = U
		goto O
	}
	return -2
i:
	c = l1
	d = l0
	goto b
e:
	b = u
	x = l0
	l = v
	y = w
	goto g
m:
	u = ad
	v = ae
	w = 0
	goto e
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = a6
	ae = 1
	goto m
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != 0 {
		goto R
	}
	ab = l0
S:
	G = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if G == 0 {
		goto T
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if a4 != 1 {
		goto U
	}
	H = G
	ac = 2
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if a5 < 0 {
		ad = H
		ae = ac
		goto m
	}
	u = l0
	v = 0
	w = h
	goto e
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a0 != 1 {
		goto W
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 <= E {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if 0 <= F {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if a1 != a2 {
		goto i
	}
	if F < E {
		goto X
	}
	if F <= E {
		goto Y
	}
	return -1
W:
	b = l0
	x = g
	l = g
	y = h
	goto g
X:
	return 1
Y:
	b = l0
	x = g
	l = g
	y = h
	goto g
R:
	r = Z
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a3 == 1 {
		H = r
		ac = 3
		goto V
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if aa != 0 {
		r = aa
		goto Z
	}
	ab = r
	goto S
T:
	u = l0
	v = g
	w = h
	goto e
U:
	u = l0
	v = g
	w = h
	goto e
f:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bc != 1 {
		c = e
		d = b
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bd != 1 {
		c = e
		d = b
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= O {
		c = e
		d = b
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if 0 <= P {
		c = e
		d = b
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if be != bf {
		c = e
		d = b
		goto b
	}
	if P < O {
		goto aa
	}
	if P <= O {
		c = e
		d = b
		goto b
	}
	return -1
d:
	if y != 0 {
		e = l1
		goto f
	}
	i = l1
	p = 0
	K = t
	goto j
t:
	if z == 2 {
		a7 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		i = a7
		p = 1
		K = l1
		goto j
	}
	if z != 18 {
		t = g
		goto d
	}
	return 1
u:
	s = af
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if a8 == 1 {
		J = s
		ai = 3
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if ag != 0 {
		s = ag
		goto ab
	}
	ah = s
	goto v
x:
	if p == l {
		goto ac
	}
	if l < p {
		goto ad
	}
	al = -1
ae:
	return al
ac:
	aj = K
af:
	ak = -1
	A = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	if A == 0 {
		o = ak
		goto a
	}
	if A == x {
		goto ag
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if bb != 1 {
		aj = A
		goto af
	}
	o = ak
	goto a
ag:
	return 1
ad:
	al = 1
	goto ae
h:
	if l != 3 {
		e = i
		goto f
	}
	if p < 2 {
		e = i
		goto f
	}
	an = i
ah:
	N = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if N == 0 {
		e = i
		goto f
	}
	if N != b {
		an = N
		goto ah
	}
	o = -1
	goto a
aa:
	return 1
z:
	return 1
A:
	return -1
B:
	C = ao
	ap = B
ai:
	if C == d {
		o = 1
		goto a
	}
	aq = ap + 1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ar != 0 {
		C = ar
		ap = aq
		goto ai
	}
	f = aq
	as = C
	goto C
D:
	D = at
	au = B
aj:
	if c == D {
		goto ak
	}
	av = au + 1
	aw = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if aw != 0 {
		D = aw
		au = av
		goto aj
	}
	ax = D
	n = av
	goto E
ak:
	return -1
F:
	return -2
G:
	aG = n
	Q = d
	goto I
K:
	aT = f
	S = c
	goto M
P:
	bw = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if k == bw {
		o = 1
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if bx == k {
		goto al
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if by != 1 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bz != 1 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if 0 <= W {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 <= X {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if bA != bB {
		goto c
	}
	if X < W {
		goto am
	}
	if X <= W {
		goto c
	}
	return -1
Q:
	return -2
al:
	return -1
c:
	aY = k
an:
	Y = *(*int32)(unsafe.Add(a, uint32(aY)+24))
	if Y == 0 {
		goto ao
	}
	if j != Y {
		aY = Y
		goto an
	}
	o = 1
	goto a
am:
	return 1
ao:
	return -1
}
func Fn14280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, o, b, w, ak, al, x, am, y, an, ao, ap, h, z, A, B int32
	var i, C, p, j, aq, k, ar, as, at, q, r, D, E, F, G, s int32
	var au, H, I, J, K, L, av, aw, N, O, ax, ay, az, aA, t, u int32
	var aB, aC, aD, P, aE, aF, aG, e, f, Q, R, aH, v, S, aI, d int32
	var aJ, T, aK, U, aL, aM, l, V, aN, W, X, aO, aP, aQ, aR, aS int32
	var aT, Y, aU, aV, aW, Z, aX, aY, aa, ab, aZ, a0, a1, n, a2, ac int32
	var a3, a4, a5, a6, a7, a8, ad, a9, ba, bb, ae, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, af, g, bn, bo, ag, bp, bq, br, bs, ah int32
	var bt, bu, bv, c int32
	var ai int64
	_ = bl
	aj = m.G0
	o = aj - 16
	m.G0 = o
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch l1 - 1 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3, 4, 5, 6, 7, 8, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 28:
		goto n
	default:
	}
	switch l1 - 101 {
	case 0:
		goto o
	default:
	case 15:
		goto p
	case 16:
		goto q
	case 21:
		goto r
	}
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ag == 0 {
		goto s
	}
	bp = Fn14304(m, ag, l1, l2, l3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	c = bp
a:
	m.G0 = o + 16
	return c
t:
	br = Fn14304(m, Z, 11, l2, l3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(ah)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bu | bv&15
	c = br
	goto a
n:
	bl = Fn14277(m, l0, o+15, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l2 < af {
		goto u
	}
	g = af
v:
	if g == 0 {
		c = g
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, l3, bn+bo, g)
	c = g
	goto a
l:
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = Fn14317(m, l3, 117, bf, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if 0 < bg {
		goto w
	}
x:
	c = 0
	goto a
k:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Z == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aX <= 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aY & -16
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < aa {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ba = Fn14304(m, a9, 11, l2, l3)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	be = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bd | be&15
	c = ba
	goto a
o:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aP == 0 {
		goto B
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aQ & -16
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aS = Fn14304(m, aR, 101, l2, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aV | aW&15
	c = aS
	goto a
q:
	if l3 == 0 {
		e = l2
		f = l2
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aE == 0 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	e = aG
	f = l2
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e < 4097 {
		d = R
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == aH {
		d = R
		goto e
	}
	v = 0
	if l2 <= v {
		c = v
		goto a
	}
	S = Fn15905(m, l2, 8985425, 329)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if S == 0 {
		c = v
		goto a
	}
	d = S
e:
	if f < 4097 {
		l = Q
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == aJ {
		l = Q
		goto c
	}
	T = Fn15905(m, l2, 8985425, 334)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if T != 0 {
		l = T
		goto c
	}
	U = 0
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == aL {
		c = U
		goto a
	}
	Fn15908(m, d, 8985425, 337)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	c = U
	goto a
r:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if l2 <= az {
		goto D
	}
	t = 0
	if l2 <= t {
		c = t
		goto a
	}
	u = Fn15905(m, l2, 8985425, 298)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if u == 0 {
		c = t
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, aC, 8985425, 301)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	P = u
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if l2 != 0 {
		goto F
	}
G:
	c = 1
	goto a
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N != 0 {
		c = N
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if O == 0 {
		goto H
	}
	ax = Fn14304(m, O, 10, l2, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	c = ax
	goto a
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if K != 0 {
		c = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if L == 0 {
		goto I
	}
	av = Fn14304(m, L, 13, l2, l3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	c = av
	goto a
p:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h <= 0 {
		goto J
	}
	z = h & 3
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = 0
	if 4 <= uint32(h) {
		goto K
	}
	D = i
	E = i
L:
	F = z
	G = D
	s = B + (E + A)
M:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	H = G + base.B2i32(au == 10)
	I = 1
	J = F - I
	if J != 0 {
		F = J
		G = H
		s = s + I
		goto M
	}
	c = H
	goto a
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = ap
	goto a
g:
	x = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x < am {
		c = x
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y == 0 {
		goto N
	}
	an = Fn14304(m, y, 2, l2, l3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	c = an
	goto a
f:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if w == 0 {
		goto O
	}
	ak = Fn14304(m, w, 1, l2, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	c = ak
	goto a
O:
	c = 0
	goto a
b:
	return 0
N:
	c = 1
	goto a
J:
	c = 0
	goto a
K:
	C = i
	p = i
P:
	j = p + (A + B)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = 10
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	q = C + base.B2i32(aq == k) + base.B2i32(ar == k) + base.B2i32(as == k) + base.B2i32(at == k)
	r = p + 4
	if h&2147483644 != r {
		C = q
		p = r
		goto P
	}
	if z == 0 {
		c = q
		goto a
	}
	D = q
	E = r
	goto L
I:
	c = 0
	goto a
H:
	c = 0
	goto a
D:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = aA
	goto E
F:
	base.MemoryCopy(m, P, l3, l2)
	goto G
C:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = l2
	f = aF
	goto d
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != V {
		goto Q
	}
R:
	W = 1
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if X == l {
		c = W
		goto a
	}
	Fn15908(m, X, 8985425, 349)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	c = W
	goto a
Q:
	Fn15908(m, V, 8985425, 342)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	goto R
B:
	c = 0
	goto a
y:
	c = 0
	goto a
z:
	ab = aa
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = Fn14309(m, aZ, a0+a1, ab)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a3 = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a4 | a5&15
	if n <= 0 {
		c = n
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a6 + n
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7 - n
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a8 & -16
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < ad {
		ab = ad
		goto S
	}
	goto A
w:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = Fn14317(m, l3, 117, bi, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	if 0 < bj {
		c = 1
		goto a
	}
	goto x
u:
	g = l2
	goto v
s:
	c = 0
	goto a
}
func Fn14396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, d4, d5, d6, bF, d7, d8, d9, ea, eb, ec, bG, ed, ee, ef, eg int32
	var r, F, eh, c, ei, d, ej, ek, el, av, s, aw, bH, bI, ax, bJ int32
	var ay, az, bK, aA, aB, bL, aC, aD, bM, bN, bO, bP, aE, t, bQ, bR int32
	var bS, u, bT, bU, bV, bW, bX, bY, aF, bZ, b0, b1, em, en, eo, b int32
	var G, aG, ep, eq, b2, er, aH, es, b3, b4, g, v, et, eu, b5, ev int32
	var ew, w, ex, ey, b6, b7, b8, b9, aI, f, ca, cb, cc, cd, aJ, x int32
	var ce, H, I, h, cf, cg, i, j, ch, J, ci, cj, ck, cl, cm, K int32
	var aK, aL, aM, L, cn, aN, aO, co, N, cp, O, P, aP, cq, cr, cs int32
	var ct, aQ, e, aR, k, l, n, cu, aS, cv, cw, cx, cy, Q, cz, aT int32
	var cA, aU, cB, aV, cC, aW, cD, aX, cE, aY, aZ, cF, cG, cH, R, S int32
	var T, U, y, V, cI, cJ, cK, a0, cL, cM, cN, a1, cO, W, X, Y int32
	var a2, cP, cQ, cR, cS, a3, cT, cU, cV, cW, cX, a4, cY, a5, a6, Z int32
	var aa, z, cZ, ab, c0, ac, ad, ez, a7, eA, c1, eB, c2, eC, a8, c3 int32
	var c4, a9, c5, ba, eD, c6, c7, c8, o, p, q, c9, A, bb, bc, bd int32
	var da, db, dc, ae, be, bf, bg, bh, B, dd, af, bi, de, df, C, ag int32
	var ah, ai, aj, bj, bk, dg, dh, eE, di, dj, dk, eF, eG, bl, dl, eH int32
	var dm, bm, eI, ak, dn, al, bn, bo, do, dp, eJ, eK, bp, bq, br, dq int32
	var eL, eM, bs, eN, eO, dr, ds, am, eP, an, bt, eQ, dt, bu, du, ao int32
	var eR, ap, bv, eS, dv, bw, dw int32
	var eT, bx, eU, by, dx, dy, dz, dA, aq, dB, eV, dC, eW, ar, dD, eX int64
	var dE, eY, dF, bz, dG, D, dH, eZ, dI, bA, dJ, e0, dK, e1, as, dL int64
	var e2, dM, e3, dN, dO, bB, dP, dQ, e4, e5, dR, e6, e7, at, dS, e8 int64
	var e9, dT, fa, fb, dU, bC, dV, dW, fc, fd, dX, bD, dY, fe, ff, dZ int64
	var fg, fh, au, d0, fi, fj, d1, fk, fl, d2, d3, bE int64
	E = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if d4 == E {
		goto m
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	d9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(d8+d9<<2-4)))
	if ea == 0 {
		goto n
	}
	Fn14384(m, l4)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if l0 == 0 {
		goto o
	}
	r = l0
p:
	F = Fn14386(m, l4)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	c = Fn14386(m, l4)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	d = Fn14386(m, l4)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	ek = Fn14411(m, d, l3)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+s<<2-4)))
	bH = 0
	bI = 16
	ax = int32(uint32(aw) >> (uint(bI) % 32))
	if ax != 0 {
		goto q
	}
	bJ = bH
r:
	if ax != 0 {
		goto s
	}
	ay = aw
t:
	az = int32(uint32(ay) >> 8)
	if az != 0 {
		goto u
	}
	bK = 0
v:
	if az != 0 {
		goto w
	}
	aA = ay
x:
	aB = int32(uint32(aA) >> 4)
	if aB != 0 {
		goto y
	}
	bL = 0
z:
	if aB != 0 {
		goto A
	}
	aC = aA
B:
	aD = int32(uint32(aC) >> 2)
	if aD != 0 {
		goto C
	}
	bM = 0
D:
	if aD != 0 {
		goto E
	}
	bN = aC
F:
	bO = base.B2i32(aw != bH) | bJ | bK | bL | bM + base.B2i32(1 < uint32(bN))
	bP = 32
	aE = base.I32_rem_s(bO, bP)
	t = bP - bO
	if s <= 0 {
		goto d
	}
	if s != 1 {
		goto G
	}
	bZ = 0
	b0 = E
H:
	b1 = av + bZ<<2
	em = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = int32(int64(em<<(uint(t)%32)) | int64(b0))
d:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	en = Fn14487(m, c, l2, t)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if en == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b < G {
		goto I
	}
	aG = b + 1
	ep = Fn14412(m, c, aG)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	if ep == 0 {
		goto b
	}
	b2 = (b-G)<<2 + 4
	if b2 != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aG
	aH = aG
L:
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = es + b<<2
	if b != 1 {
		goto M
	}
	bx = 0
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(b3-4)))
	v = aH - b
	et = Fn14412(m, r, v)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = v
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b5 ^ ev
	ew = *(*int32)(unsafe.Add(a, uint32(r)))
	w = b + 1
	ex = Fn14412(m, F, w)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex == 0 {
		goto b
	}
	if 0 < v {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	dk = 1
	if l1 == 0 {
		bl = dk
		goto e
	}
	eF = Fn14489(m, l1, c, t)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	if eF != 0 {
		bl = dk
		goto e
	}
b:
	bl = 0
e:
	if l4 != 0 {
		goto Q
	}
f:
	if bl == 0 {
		goto R
	}
	if l0 != 0 {
		goto S
	}
T:
	if l1 != 0 {
		goto U
	}
V:
	return 1
m:
	Fn15026(m)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	Fn15027(m, 8976310, 217, 8426886)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	bF = 0
	Fn15028(m, 3, 103, bF, bF)
	a = m.M
	d7 = m.ExcPending
	if d7 == 0 {
		return 0
	}
a:
	return 0
n:
	Fn15026(m)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	Fn15027(m, 8976310, 227, 8426886)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bG = 0
	Fn15028(m, 3, 107, bG, bG)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	return 0
o:
	ef = Fn14386(m, l4)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	r = ef
	goto p
q:
	bJ = bI
	goto r
s:
	ay = ax
	goto t
u:
	bK = 8
	goto v
w:
	aA = az
	goto x
y:
	bL = 4
	goto z
A:
	aC = aB
	goto B
C:
	bM = 2
	goto D
E:
	bN = aD
	goto F
G:
	bQ = 0
	bR = bQ - aE
	bS = int32(uint32(bR)>>8) | bR
	u = av
	bT = bQ
	bU = E
W:
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = int32(int64(bV<<(uint(t)%32)) | int64(bU))
	bW = u + 4
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = int32(int64(int32(uint32(bV)>>(uint(aE)%32))&bS) | int64(bX<<(uint(t)%32)))
	bY = int32(uint32(bX)>>(uint(aE)%32)) & bS
	aF = bT + 2
	if s&2147483646 != aF {
		u = u + 8
		bT = aF
		bU = bY
		goto W
	}
	if s&1 == 0 {
		goto d
	}
	bZ = aF
	b0 = bY
	goto H
I:
	aH = G
	goto L
J:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryFill(m, er+G<<2, int32(0), b2)
	goto K
M:
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(b3-8))))
	bx = eT
	goto N
O:
	b6 = 2
	b7 = 4
	b8 = v << (uint(b6) % 32)
	b9 = b & 3
	aI = b4 + b8
	f = b4 + aH<<(uint(b6)%32) - b7
	ca = E
	cb = ew + b8
X:
	cc = f - 4
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if cd == g {
		h = -1
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if aI == f {
		goto Y
	}
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(f-8))))
	by = eU
Z:
	x = Fn14390(m, cd, aJ, g)
	a = m.M
	dx = bx * base.I64_extend_i32_u(x)
	if uint64(dx) <= uint64(base.I64_extend_i32_u(aJ-x*g)<<32|by) {
		h = x
		goto c
	}
	ce = 1
	H = aJ + g*(ce-x)
	I = x - ce
	dy = dx
aa:
	if uint32(H) < uint32(g) {
		h = I
		goto c
	}
	dz = dy - bx
	if uint64(base.I64_extend_i32_u(H)<<32|by) < uint64(dz) {
		H = H + g
		I = I - 1
		dy = dz
		goto aa
	}
	h = I
c:
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	dA = 0
	if b <= 0 {
		goto ab
	}
	if 4 <= uint32(b) {
		goto ac
	}
	aK = cf
	aL = cg
	aM = b
	dG = dA
ad:
	D = base.I64_extend_i32_u(h)
	L = 0
	dH = dG
	cn = aM
ae:
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(aL+L))))
	dI = eZ*D + dH
	*(*uint32)(unsafe.Add(a, uint32(aK+L))) = uint32(dI)
	aN = L + 4
	bA = int64(uint64(dI) >> 32)
	aO = cn - 1
	if aO != 0 {
		L = aN
		dH = bA
		cn = aO
		goto ae
	}
	if uint32(aM) < 4 {
		bB = bA
		goto g
	}
	co = 0
	N = co
	cp = co
	dJ = bA
af:
	O = N + (aK + aN)
	P = N + (aL + aN)
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(P))))
	dK = e0*D + dJ
	*(*uint32)(unsafe.Add(a, uint32(O))) = uint32(dK)
	aP = 4
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(P+aP))))
	as = 32
	dL = e1*D + int64(uint64(dK)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(O+aP))) = uint32(dL)
	cq = 8
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(P+cq))))
	dM = e2*D + int64(uint64(dL)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(O+cq))) = uint32(dM)
	cr = 12
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(P+cr))))
	dN = e3*D + int64(uint64(dM)>>(uint(as)%64))
	*(*uint32)(unsafe.Add(a, uint32(O+cr))) = uint32(dN)
	dO = int64(uint64(dN) >> (uint(as) % 64))
	cs = cp + aP
	if aO != cs {
		N = N + 16
		cp = cs
		dJ = dO
		goto af
	}
	bB = dO
g:
	ct = base.I32_wrap_i64(bB)
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(aQ+b<<2))) = ct
	e = aI - 4
	aR = 0
	if w <= aR {
		goto ah
	}
	if 4 <= uint32(w) {
		goto ai
	}
	S = e
	T = e
	U = aQ
	y = w
	V = aR
aj:
	if y&1 != 0 {
		goto ak
	}
	cL = S
	cM = T
	cN = U
	a1 = V
	cO = y
al:
	if y == 1 {
		a5 = a1
		goto h
	}
	W = cL
	X = cM
	Y = cN
	a2 = a1
	cP = cO
am:
	cQ = *(*int32)(unsafe.Add(a, uint32(X)))
	cR = cQ - a2
	cS = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cR - cS
	a3 = 4
	cT = *(*int32)(unsafe.Add(a, uint32(X+a3)))
	cU = base.B2i32(uint32(cR) < uint32(cS)) + base.B2i32(uint32(cQ) < uint32(a2))
	cV = cT - cU
	cW = *(*int32)(unsafe.Add(a, uint32(Y+a3)))
	*(*int32)(unsafe.Add(a, uint32(W+a3))) = cV - cW
	cX = base.B2i32(uint32(cV) < uint32(cW)) + base.B2i32(uint32(cT) < uint32(cU))
	a4 = 8
	cY = cP - 2
	if cY != 0 {
		W = W + a4
		X = X + a4
		Y = Y + a4
		a2 = cX
		cP = cY
		goto am
	}
	a5 = cX
h:
	a6 = a5
an:
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if b <= 0 {
		goto i
	}
	aa = 0
	z = aa - a6
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(uint32(b) < uint32(b7)) == aa {
		goto ao
	}
	c3 = aa
ap:
	c4 = c3 << 2
	a9 = cZ + c4
	c5 = b9
	ba = c4 + Z
aq:
	eD = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = eD & z
	c6 = 4
	c7 = c5 - 1
	if c7 != 0 {
		a9 = a9 + c6
		c5 = c7
		ba = ba + c6
		goto aq
	}
i:
	dP = 0
	c8 = 0
	if b <= c8 {
		goto ar
	}
	if 4 <= uint32(b) {
		goto as
	}
	be = e
	bf = e
	bg = Z
	bh = b
	dV = dP
at:
	dW = dV
	B = c8
	dd = bh
au:
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(bg+B))))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(bf+B))))
	dX = fc + (dW + fd)
	*(*uint32)(unsafe.Add(a, uint32(be+B))) = uint32(dX)
	bD = int64(uint64(dX) >> 32)
	af = B + 4
	bi = dd - 1
	if bi != 0 {
		dW = bD
		B = af
		dd = bi
		goto au
	}
	if uint32(bh) < 4 {
		bE = bD
		goto j
	}
	de = 0
	df = de
	dY = bD
	C = de
av:
	ag = C + (be + af)
	ah = C + (bg + af)
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	ai = C + (bf + af)
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(ai))))
	dZ = fe + (dY + ff)
	*(*uint32)(unsafe.Add(a, uint32(ag))) = uint32(dZ)
	aj = 4
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(ah+aj))))
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(ai+aj))))
	au = 32
	d0 = fg + (fh + int64(uint64(dZ)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+aj))) = uint32(d0)
	bj = 8
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(ah+bj))))
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(ai+bj))))
	d1 = fi + (fj + int64(uint64(d0)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+bj))) = uint32(d1)
	bk = 12
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(ah+bk))))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(ai+bk))))
	d2 = fk + (fl + int64(uint64(d1)>>(uint(au)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ag+bk))) = uint32(d2)
	d3 = int64(uint64(d2) >> (uint(au) % 64))
	dg = df + aj
	if bi != dg {
		df = dg
		dY = d3
		C = C + 16
		goto av
	}
	bE = d3
j:
	dh = base.I32_wrap_i64(bE)
aw:
	eE = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dh + eE
	di = cb - 4
	*(*int32)(unsafe.Add(a, uint32(di))) = h - a6
	dj = ca + 1
	if dj != v {
		aI = e
		f = cc
		ca = dj
		cb = di
		goto X
	}
	goto P
Y:
	by = 0
	goto Z
ab:
	ct = 0
	goto ag
ac:
	aq = base.I64_extend_i32_u(h)
	i = cf
	j = cg
	ch = b
	dB = dA
ax:
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	dC = eV*aq + dB
	*(*uint32)(unsafe.Add(a, uint32(i))) = uint32(dC)
	J = 4
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(j+J))))
	ar = 32
	dD = eW*aq + int64(uint64(dC)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(i+J))) = uint32(dD)
	ci = 8
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(j+ci))))
	dE = eX*aq + int64(uint64(dD)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(i+ci))) = uint32(dE)
	cj = 12
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(j+cj))))
	dF = eY*aq + int64(uint64(dE)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(i+cj))) = uint32(dF)
	bz = int64(uint64(dF) >> (uint(ar) % 64))
	ck = 16
	cl = i + ck
	cm = j + ck
	K = ch - J
	if uint32(J) <= uint32(K) {
		i = cl
		j = cm
		ch = K
		dB = bz
		goto ax
	}
	if K == 0 {
		bB = bz
		goto g
	}
	aK = cl
	aL = cm
	aM = K
	dG = bz
	goto ad
ah:
	a6 = 0
	goto an
ai:
	k = e
	l = e
	n = aQ
	cu = w
	aS = aR
ay:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	cw = cv - aS
	cx = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cw - cx
	if uint32(cv) < uint32(aS) {
		goto az
	}
	cy = 0
aA:
	Q = 4
	cz = *(*int32)(unsafe.Add(a, uint32(l+Q)))
	aT = cy - base.B2i32(uint32(cw) < uint32(cx)) + cz
	cA = *(*int32)(unsafe.Add(a, uint32(n+Q)))
	*(*int32)(unsafe.Add(a, uint32(k+4))) = aT - cA
	aU = 8
	cB = *(*int32)(unsafe.Add(a, uint32(l+aU)))
	aV = cB - base.B2i32(uint32(aT) < uint32(cA)) - base.B2i32(uint32(cz) < uint32(aT))
	cC = *(*int32)(unsafe.Add(a, uint32(n+aU)))
	*(*int32)(unsafe.Add(a, uint32(k+aU))) = aV - cC
	aW = 12
	cD = *(*int32)(unsafe.Add(a, uint32(l+aW)))
	aX = cD - base.B2i32(uint32(aV) < uint32(cC)) - base.B2i32(uint32(cB) < uint32(aV))
	cE = *(*int32)(unsafe.Add(a, uint32(n+aW)))
	*(*int32)(unsafe.Add(a, uint32(k+aW))) = aX - cE
	aY = base.B2i32(uint32(aX) < uint32(cE)) + base.B2i32(uint32(cD) < uint32(aX))
	aZ = 16
	cF = k + aZ
	cG = n + aZ
	cH = l + aZ
	R = cu - Q
	if uint32(Q) <= uint32(R) {
		k = cF
		l = cH
		n = cG
		cu = R
		aS = aY
		goto ay
	}
	if R == 0 {
		a5 = aY
		goto h
	}
	S = cF
	T = cH
	U = cG
	y = R
	V = aY
	goto aj
az:
	cy = -1
	goto aA
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(T)))
	cJ = cI - V
	cK = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ - cK
	a0 = 4
	cL = S + a0
	cM = T + a0
	cN = U + a0
	a1 = base.B2i32(uint32(cJ) < uint32(cK)) + base.B2i32(uint32(cI) < uint32(V))
	cO = y - 1
	goto al
ao:
	ab = 0
	c0 = aa
aB:
	ac = ab + Z
	ad = ab + cZ
	ez = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ez & z
	a7 = 4
	eA = *(*int32)(unsafe.Add(a, uint32(ad+a7)))
	*(*int32)(unsafe.Add(a, uint32(ac+a7))) = eA & z
	c1 = 8
	eB = *(*int32)(unsafe.Add(a, uint32(ad+c1)))
	*(*int32)(unsafe.Add(a, uint32(ac+c1))) = eB & z
	c2 = 12
	eC = *(*int32)(unsafe.Add(a, uint32(ad+c2)))
	*(*int32)(unsafe.Add(a, uint32(ac+c2))) = eC & z
	a8 = c0 + a7
	if b&2147483644 != a8 {
		ab = ab + 16
		c0 = a8
		goto aB
	}
	if b9 == 0 {
		goto i
	}
	c3 = a8
	goto ap
ar:
	dh = 0
	goto aw
as:
	o = e
	p = e
	q = Z
	c9 = b
	dQ = dP
aC:
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	dR = e4 + (dQ + e5)
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(dR)
	A = 4
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(q+A))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(p+A))))
	at = 32
	dS = e6 + e7 + int64(uint64(dR)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(o+A))) = uint32(dS)
	bb = 8
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(q+bb))))
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(p+bb))))
	dT = e8 + e9 + int64(uint64(dS)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(o+bb))) = uint32(dT)
	bc = 12
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(q+bc))))
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(p+bc))))
	dU = fa + fb + int64(uint64(dT)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(o+bc))) = uint32(dU)
	bC = int64(uint64(dU) >> (uint(at) % 64))
	bd = 16
	da = o + bd
	db = q + bd
	dc = p + bd
	ae = c9 - A
	if uint32(A) <= uint32(ae) {
		o = da
		p = dc
		q = db
		c9 = ae
		dQ = bC
		goto aC
	}
	if ae == 0 {
		bE = bC
		goto j
	}
	be = da
	bf = dc
	bg = db
	bh = ae
	dV = bC
	goto at
Q:
	dl = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if dl != 0 {
		goto aD
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	dm = eH - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = dm
	bm = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	eI = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(eI+dm<<2)))
	if uint32(bm) <= uint32(ak) {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	al = bm - ak
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = dn - al
	bn = 1
	bo = (dn - bn) & 15
	if al&bn == 0 {
		bp = al
		bq = bo
		goto l
	}
	do = 1
	dp = al - do
	if bo != 0 {
		bp = dp
		bq = bo - do
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eK
	bp = dp
	bq = 15
l:
	if bm == ak+bn {
		goto k
	}
	br = bq
	dq = bp
aE:
	if br == 0 {
		goto aF
	}
	bs = br - 1
aG:
	if bs != 0 {
		goto aH
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eO
	dr = 15
aI:
	ds = dq - 2
	if ds != 0 {
		br = dr
		dq = ds
		goto aE
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = ak
	goto f
aD:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = dl - 1
	goto f
aF:
	eL = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eM
	bs = 15
	goto aG
aH:
	dr = bs - 1
	goto aI
R:
	return 0
S:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < am {
		goto aJ
	}
	du = am
aK:
	if du == 0 {
		goto aL
	}
aM:
	goto T
aJ:
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = am
	bt = eP + am<<2 - 4
aN:
	eQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if eQ != 0 {
		bu = an
		goto aO
	}
	dt = 1
	if dt < an {
		an = an - dt
		bt = bt - 4
		goto aN
	}
	bu = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bu
	du = bu
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto aM
U:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < ao {
		goto aP
	}
	dw = ao
aQ:
	if dw == 0 {
		goto aR
	}
aS:
	goto V
aP:
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = ao
	bv = eR + ao<<2 - 4
aT:
	eS = *(*int32)(unsafe.Add(a, uint32(bv)))
	if eS != 0 {
		bw = ap
		goto aU
	}
	dv = 1
	if dv < ap {
		ap = ap - dv
		bv = bv - 4
		goto aT
	}
	bw = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bw
	dw = bw
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto aS
}
func Fn14589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, aG, c, W, X, Y, q, j, w, Z, aa, D, k, e, E, d int32
	var F, ab, ac, n, aH, ad, aI, aJ, ae, g, G, x, H, af, aK, aL int32
	var r, ag, I, ah, ai, aj, aM, aN, ak, aO, J, al, aP, am, K, aQ int32
	var aR, an, ao, y, ap, aq, aS, ar, as, at, aT, aU, aV, h, i, au int32
	var l, L, aW, z, N, o, aX, av, s, f, t, O, aw, aY, aZ, ax int32
	var a0, a1, P, ay, a2, Q, a3, a4, az, a5, a6, aA, a7, a8, R, a9 int32
	var aB, aC, ba, bb, S, aD, T, A, bc, B, bd, be, C, aE, b int32
	var p, bf, u, aF, U, V, bg, bh, bi, bj, bk, bl int64
	v = 0
	aG = m.G0
	c = aG - 48
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch W - 23 {
	case 0:
		X = 5
		Y = 13
		q = 6
		goto e
	case 1:
		goto k
	default:
		b = v
	}
a:
	m.G0 = c + 48
	return b
e:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < Y {
		b = v
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = 1
	aa = 0
	D = aa
	k = aa
	e = v
	E = W
	d = v
l:
	F = k + w
	ab = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if k != X<<(uint(Z)%32) {
		goto f
	}
	ac = ab & 255
	switch ac - 43 {
	case 0, 2:
		l = k
		L = E
		goto g
	case 1:
		goto f
	default:
	}
	if ac == 90 {
		l = k
		L = E
		goto g
	}
f:
	n = 0
	if base.B2i32(uint32(ab-48) < 10) == 0 {
		b = n
		goto a
	}
	if k == j-Z {
		b = n
		goto a
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	ad = F + 1
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if base.B2i32(uint32(aI-48) < 10) == 0 {
		b = n
		goto a
	}
	if k == j-2 {
		b = n
		goto a
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	ae = aJ + aH*10
	g = ae - 528
	G = D + 1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x == 23 {
		goto m
	}
	H = D
n:
	af = H << 2
	aK = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[69])))
	if g < aK {
		b = n
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[70])))
	if aL < g {
		b = n
		goto a
	}
	r = ae - 480
	switch H {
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
	case 6:
		goto u
	default:
		h = e
		i = d
	}
b:
	au = k + 2
	if G != q {
		D = G
		k = au
		e = h
		E = x
		d = i
		goto l
	}
	l = au
	L = x
g:
	if L != 24 {
		s = l
		goto h
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l+w))))
	if aW != 46 {
		s = l
		goto h
	}
	z = 0
	N = l | 1
	if j <= N {
		b = z
		goto a
	}
	o = 0
v:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(o+(N+w)))))
	if uint32(aX-48) < 10 {
		goto w
	}
	if o == 0 {
		b = z
		goto a
	}
	if l^-1+j == o {
		b = z
		goto a
	}
	s = o + N
h:
	f = 0
	t = s + w
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch O - 43 {
	case 0, 2:
		goto x
	case 1:
		b = f
		goto a
	default:
	}
	if O != 90 {
		b = f
		goto a
	}
	if s+1 == j {
		goto c
	}
	b = f
	goto a
k:
	X = 6
	Y = 15
	q = 7
	goto e
m:
	H = G
	goto n
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	h = e
	i = d
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	h = e
	i = d
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	h = e
	i = d
	goto b
r:
	if d == 1 {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[71])))
	J = aO
i:
	if J < g {
		b = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	al = 2
	aP = *(*int32)(unsafe.Add(a, uint32(d<<(uint(al)%32))+uint32(_consts[72])))
	am = r + aP - 49
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = am
	if al <= d {
		goto z
	}
	y = e + 1899
	ap = d + 14
A:
	aq = 5
	aS = base.I32_div_s(ap*13, aq)
	ar = 100
	as = base.I32_div_s(y, ar)
	at = y - as*ar
	aT = base.I32_div_s(y, int32(400))
	aU = base.I32_div_s(base.I32_extend8_s(at), int32(4))
	aV = base.I32_rem_s(r+aS+at+aT+as*aq+base.I32_extend8_s(aU)-42, int32(7))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aV
	h = e
	i = d
	goto b
q:
	ai = r - 49
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ai
	h = e
	i = ai
	goto b
p:
	if x == 23 {
		goto B
	}
	ah = g + e
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ah
	h = ah
	i = d
	goto b
o:
	ag = g*100 - 1900
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ag
	h = ag
	i = d
	goto b
B:
	if r < 98 {
		goto C
	}
	I = g
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	h = I
	i = d
	goto b
C:
	I = r + 52
	goto D
y:
	aj = e + 1900
	aM = base.I32_rem_s(aj, int32(400))
	if aM == 0 {
		J = 29
		goto i
	}
	if e&3 != 0 {
		goto E
	}
	aN = base.I32_rem_s(aj, int32(100))
	ak = base.B2i32(aN != 0)
F:
	J = ak | 28
	goto i
E:
	ak = 0
	goto F
z:
	K = e + 1900
	aQ = base.I32_rem_s(K, int32(400))
	if aQ != 0 {
		goto G
	}
	ao = 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ao + am
	y = K
	ap = d + 2
	goto A
G:
	if e&3 != 0 {
		goto I
	}
	aR = base.I32_rem_s(K, int32(100))
	an = base.B2i32(aR != 0)
J:
	ao = an
	goto H
I:
	an = 0
	goto J
w:
	av = o + 1
	if l^-1+j != av {
		o = av
		goto v
	}
	b = z
	goto a
c:
	aE = 1
	if l0 == 0 {
		b = aE
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bl
	b = aE
	goto a
x:
	if s+5 != j {
		b = f
		goto a
	}
	aw = t + 1
	aY = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	if base.B2i32(uint32(aY-48) < 10) == 0 {
		b = f
		goto a
	}
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	ax = t + 2
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	if base.B2i32(uint32(a0-48) < 10) == 0 {
		b = f
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(ax))))
	P = a1 + aZ*10 - 528
	ay = q + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a2 == 23 {
		goto K
	}
	Q = q
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[69])))
	if P < a3 {
		b = f
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[70])))
	if a4 < P {
		b = f
		goto a
	}
	az = t + 3
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	if base.B2i32(uint32(a5-48) < 10) == 0 {
		b = f
		goto a
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(az))))
	aA = t + 4
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	if base.B2i32(uint32(a7-48) < 10) == 0 {
		b = f
		goto a
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	R = a8 + a6*10 - 528
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a9 == 23 {
		goto M
	}
	aB = ay
N:
	aC = aB << 2
	ba = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[69])))
	if R < ba {
		b = f
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[70])))
	if bb < R {
		b = f
		goto a
	}
	if l0 == 0 {
		goto c
	}
	S = R*60 + P*3600
	if S == 0 {
		goto c
	}
	aD = 0
	if O == 45 {
		goto O
	}
	T = aD - S
P:
	A = 0
	bc = m.G0
	B = bc - 16
	m.G0 = B
	bd = Fn14580(m, c, B+8)
	a = m.M
	if bd == A {
		C = A
		goto d
	}
	bf = *(*int64)(unsafe.Add(a, uint32(B)+8))
	u = bf + base.I64_extend_i32_s(aD)*86400
	if 0 < u {
		goto Q
	}
	U = base.I64_extend_i32_s(T)
	if u == 0 {
		V = U
		goto j
	}
	if U < int64(-9223372036854775807-1)-u {
		C = A
		goto d
	}
	V = U
j:
	be = Fn14581(m, u+V, c)
	a = m.M
	C = be
d:
	m.G0 = B + 16
	if C == 0 {
		b = f
		goto a
	}
	goto c
K:
	Q = ay
	goto L
M:
	aB = q + 2
	goto N
O:
	T = S
	goto P
Q:
	aF = base.I64_extend_i32_s(T)
	if aF <= u^9223372036854775807 {
		V = aF
		goto j
	}
	C = A
	goto d
}
func Fn15398(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var P, Q, t, R, S, T, U, V, W, X, Y, h, Z, aa, ab, ac int32
	var i, u, b, c, k, d, n, v, r, e, w, x, K, f, o, y int64
	var l, g, j, z, A, B, C, s, D, E, F, ad, p, ae, q, af int64
	var G, ag, H, ah, ai, I, aE, N, L, aj, ak, al, am, an, ao, ap int64
	var aF, O, aq, ar, J, aG, as, at, aH, au, av, aw, aI, ax, ay, az int64
	var aJ, aK, aA, aB, aL, aC, aD, aM, aN int64
	P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = base.I64_extend_i32_s(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	t = 1
	u = base.I64_extend_i32_s(Q << (uint(t) % 32))
	b = int64(*(*int32)(unsafe.Add(a, uint32(l2))))
	c = int64(*(*int32)(unsafe.Add(a, uint32(l1)+24)))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = base.I64_extend_i32_s(R)
	d = int64(*(*int32)(unsafe.Add(a, uint32(l1)+16)))
	S = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	n = base.I64_extend_i32_s(S)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = base.I64_extend_i32_s(T << (uint(t) % 32))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	r = base.I64_extend_i32_s(U)
	e = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
	V = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	w = base.I64_extend_i32_s(V)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = base.I64_extend_i32_s(W << (uint(t) % 32))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	K = base.I64_extend_i32_s(X)
	f = int64(*(*int32)(unsafe.Add(a, uint32(l1))))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	h = 19
	o = base.I64_extend_i32_s(Y * h)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = base.I64_extend_i32_s(Z << (uint(t) % 32))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	l = base.I64_extend_i32_s(aa * h)
	g = int64(*(*int32)(unsafe.Add(a, uint32(l1)+32)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	j = base.I64_extend_i32_s(ab * h)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	z = base.I64_extend_i32_s(ac << (uint(t) % 32))
	A = base.I64_extend_i32_s(Q)
	B = base.I64_extend_i32_s(T)
	C = base.I64_extend_i32_s(W)
	s = base.I64_extend_i32_s(X * h)
	D = base.I64_extend_i32_s(Z)
	E = base.I64_extend_i32_s(ac)
	F = base.I64_extend_i32_s(V * h)
	ad = i*v + b*d + e*k + n*x + f*r + F*y + g*s + o*z + l*c + j*u
	p = 33554432
	ae = ad + p
	q = 26
	af = d*i + b*A + k*B + e*n + r*C + f*w + s*D + g*o + l*E + j*c + ae>>(uint(q)%64)
	G = 16777216
	ag = af + G
	H = 25
	ah = i*u + b*c + k*d + n*v + r*e + w*x + K*f + o*y + l*g + j*z + ag>>(uint(H)%64)
	ai = ah + p
	I = 4227858432
	aE = ah - ai&I
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(aE)
	N = base.I64_extend_i32_s(S * h)
	L = base.I64_extend_i32_s(U * h)
	aj = base.I64_extend_i32_s(R * h)
	ak = base.I64_extend_i32_s(P*h)*y + b*f + g*aj + N*z + c*L + u*F + d*s + o*v + l*e + j*x
	al = ak + p
	am = f*i + b*C + aj*D + g*N + L*E + c*F + s*A + d*o + l*B + j*e + al>>(uint(q)%64)
	an = am + G
	ao = i*x + b*e + f*k + N*y + g*L + z*F + c*s + o*u + l*d + j*v + an>>(uint(H)%64)
	ap = ao + p
	aF = ao - ap&I
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(aF)
	O = base.I64_extend_i32_s(Y)
	aq = c*i + b*E + k*A + d*n + r*B + e*w + C*K + f*O + l*D + j*g + ai>>(uint(q)%64)
	ar = aq + G
	J = 4261412864
	aG = aq - ar&J
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(aG)
	as = e*i + b*B + k*C + f*n + L*D + g*F + s*E + c*o + l*A + j*d + ap>>(uint(q)%64)
	at = as + G
	aH = as - at&J
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(aH)
	au = base.I64_extend_i32_s(aa)
	av = i*z + b*g + c*k + n*u + d*r + v*w + e*K + O*x + f*au + j*y + ar>>(uint(H)%64)
	aw = av + p
	aI = av - aw&I
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(aI)
	ax = -67108864
	ay = ad - ae&ax + at>>(uint(H)%64)
	az = ay + p
	aJ = af - ag&J + int64(uint64(az)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(aJ)
	aK = ay - az&I
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(aK)
	aA = g*i + b*D + k*E + c*n + r*A + d*w + B*K + e*O + au*C + f*base.I64_extend_i32_s(ab) + aw>>(uint(q)%64)
	aB = aA + G
	aL = aA - aB&J
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(aL)
	aC = ak - al&ax + aB>>(uint(H)%64)*19
	aD = aC + p
	aM = am - an&J + int64(uint64(aD)>>(uint(q)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(aM)
	aN = aC - aD&I
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(aN)
	return
}
func Fn16712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, q, r, c, n, o, h, G, H, k, I, J, K int32
	var d, L, s, i, N, O, l, P, Q, R, e, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, g, af, ag, ah, ai, aj, j, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, f, aV, aW, t, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, u int32
	var v, bk, w, bl, bm, bn, bo, x, bp, y, bq, br, bs, bt, bu, bv int32
	var bw, bx, z, by, A, B, bz, C int32
	var D int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = G, N, T, W, Y, ab, ad, af, ai, al, ao, aq, as, au, ay, aB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = aG, aI, aL, aO, aQ, aT, a1, a4, a7, a9, bg, bq, bu, bw
	p = 0
	E = m.G0
	b = E - 288
	m.G0 = b
	if l1 == p {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = F
h:
	if 0 < q {
		goto i
	}
j:
	m.G0 = b + 288
	return 1
g:
	q = -1
	goto h
i:
	r = l3 + 12
	c = l3 + 8
	n = l3 + 6
	o = l3 + 4
	h = p
k:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l3
	G = Fn14335(m, l2, 9338329, b+256)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	if l1 == k {
		d = k
		goto e
	}
	if h < 0 {
		d = k
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I <= h {
		d = k
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J+h<<2)))
	d = K
e:
	if d == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	s = L
m:
	if 0 < s {
		goto n
	}
o:
	B = h + 1
	if l1 == 0 {
		goto p
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = bz
q:
	if B < C {
		h = B
		goto k
	}
	goto j
a:
	return 0
l:
	s = -1
	goto m
n:
	i = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l3 + 2
	N = Fn14335(m, l2, 9338317, b+240)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	if d == l {
		e = l
		goto f
	}
	if i < 0 {
		e = l
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P <= i {
		e = l
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+i<<2)))
	e = R
f:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	switch S {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
v:
	z = i + 1
	if d == 0 {
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	A = by
x:
	if z < A {
		i = z
		goto r
	}
	goto o
b:
	bw = Fn14312(m, l2, 9356698)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto v
u:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = o
	ad = Fn14335(m, l2, 9338213, b+224)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	af = Fn14335(m, l2, 8558373, b+208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah == 0 {
		goto c
	}
	ai = Fn14312(m, l2, 9338828)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if ak != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c
	as = Fn14335(m, l2, 9331247, b+176)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	au = Fn14335(m, l2, 9298042, b+160)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn14166(m, l2, j+4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw <= 0 {
		goto c
	}
	ay = Fn14312(m, l2, 9356698)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if aA != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	aI = Fn14335(m, l2, 9331272, b+128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
c:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aK != 0 {
		goto B
	}
C:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aS == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	aT = Fn14335(m, l2, 9338789, b+96)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 0
	if f == 0 {
		goto D
	}
	aY = Fn14104(m, b+280, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if uint64(D) <= 2 {
		goto E
	}
F:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a3 != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	bb = Fn14335(m, l2, 9297979, b+48)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb <= 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	be = Fn14110(m, l2, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be <= 0 {
		goto b
	}
	bg = Fn14312(m, l2, 9356698)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bi = Fn14335(m, l2, 9298239, b+32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi <= 0 {
		goto b
	}
	u = f + 28
	v = f + 20
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	w = Fn16144(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	bm = Fn16153(m, w, b+272, b+276)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+276))
	x = Fn15479(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+84))
	if y == 0 {
		goto d
	}
	bq = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, v, u, r, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	Y = Fn14335(m, l2, 9297665, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = Fn16818(m, l2, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	T = Fn14335(m, l2, 9298421, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = Fn16818(m, l2, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	al = Fn14335(m, l2, 9338561, b+192)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = Fn16876(m, l2, an, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn14312(m, l2, 9356698)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	aB = Fn14335(m, l2, 9299015, b+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aE = Fn16701(m, l2, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE <= 0 {
		goto c
	}
	aG = Fn14312(m, l2, 9356698)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	aL = Fn14335(m, l2, 9298421, b+112)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = Fn16818(m, l2, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn14312(m, l2, 9356698)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto C
D:
	Fn15026(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15027(m, 8977859, 117, 9068500)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 13, 786690, t, t)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	a0 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(D)<<2)+uint32(_consts[73])))
	a1 = Fn14335(m, l2, a0, b+80)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a4 = Fn14335(m, l2, 9297533, b - -64)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a7 = Fn14110(m, l2, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn14312(m, l2, 9356698)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto H
d:
	bs = Fn14309(m, l2, 9356698, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 1 {
		goto b
	}
	bu = Fn16599(m, l2, u, r)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
w:
	A = -1
	goto x
p:
	C = -1
	goto q
}
func Fn16757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var be, b, ah, bf, bg, f, u, ai, aj, bh, k, bi, J, ak, al, K int32
	var h, L, l, am, N, an, ao, v, w, ap, aq, bj, bk, bl, ar, as int32
	var x, at, i, au, av, d, aw, ax, ay, az, g, y, bm, aA, bn, aB int32
	var bo, aC, bp, z, O, aD, aE, aF, A, aG, bq, P, aH, aI, j, aJ int32
	var Q, R, aK, aL, B, C, D, aM, E, F, S, n, o, G, T, H int32
	var aN, aO, p, q, br, r, aP, U, aQ, aR, bs, V, s, bt, W, aS int32
	var X, aT, aU, aV, Y, Z, aa, aW, ab, aX, aY, bu, aZ, a0, a1, e int32
	var a2, a3, ac, a4, a5, c, bv, bw, a6, a7, bx, by, bz, ad, ae, bA int32
	var bB, bC, bD, t, a8, a9, bE, bF, af, ba, I, bG, bH, bb, bI, bJ int32
	var bc, bd, bK, ag int32
	be = m.G0
	b = be - 2096
	m.G0 = b
	ah = -1
	if l1 == 0 {
		ag = ah
		goto e
	}
	bf = Fn15941(m, b+20, l1, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf == 0 {
		ag = ah
		goto e
	}
	f = l0
	u = 1
j:
	ai = 46
	aj = Fn28014(m, f, ai)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bh == ai {
		goto k
	}
	k = 0
l:
	if k != 0 {
		goto m
	}
	bi = Fn28022(m, f)
	a = m.M
	J = bi
n:
	ak = 9227221
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if al == 0 {
		goto o
	}
	K = f + 1
	h = ak
	L = 3
	l = al
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if l != am {
		v = h
		w = l
		goto c
	}
	if am == 0 {
		v = h
		w = l
		goto c
	}
	if L == 0 {
		v = h
		w = l
		goto c
	}
	N = 1
	an = h + N
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ao != 0 {
		K = K + N
		h = an
		L = L - N
		l = ao
		goto p
	}
	v = an
	w = 0
c:
	ap = v
	aq = w
q:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if aq-bj != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 512
	as = 4
	x = f + as
	at = b + 48
	i = 0
	au = b + 16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	d = J - as
	switch d + 1 {
	case 0:
		e = i
		goto a
	case 1:
		B = d
		C = d
		goto f
	default:
	}
	aw = 3
	ax = d & aw
	ay = 0
	if uint32(aw) <= uint32(d-1) {
		goto s
	}
	aD = ay
	aE = i
t:
	aF = aD
	A = aE
	aG = ax
u:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(A+x))))
	if bq == 45 {
		goto v
	}
	P = aF
w:
	aH = 1
	aI = aG - aH
	if aI != 0 {
		aF = P
		A = A + aH
		aG = aI
		goto u
	}
	j = P
x:
	if j == 0 {
		goto y
	}
	if uint32(av) < uint32(j) {
		e = i
		goto a
	}
	Q = at
	R = 0
z:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(R+x))))
	if aK < 0 {
		e = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK
	aL = R + 1
	if j != aL {
		Q = Q + 4
		R = aL
		goto z
	}
	B = j
	C = j + 1
f:
	if uint32(C) < uint32(d) {
		goto A
	}
	a1 = B
B:
	*(*int32)(unsafe.Add(a, uint32(au))) = a1
	e = 1
a:
	a2 = e
C:
	if a2 == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a3 == 0 {
		I = u
		goto h
	}
	ac = b + 48
	a4 = a3
	a5 = u
D:
	c = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(c) <= 127 {
		goto E
	}
	if uint32(c) <= 2047 {
		goto F
	}
	if uint32(c) <= 65535 {
		goto G
	}
	if 1114111 < uint32(c) {
		goto g
	}
	ad = 63
	ae = 128
	bA = c&ad | ae
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(bA)
	bB = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bB)
	bC = int32(uint32(c)>>6)&ad | ae
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bC)
	bD = int32(uint32(c)>>12)&ad | ae
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bD)
	t = 4
d:
	a8 = b + 10
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(t+a8))) = uint8(a9)
	bE = Fn15951(m, b+20, a8, t)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if bE != 0 {
		goto H
	}
	af = a9
I:
	ba = a4 - 1
	if ba != 0 {
		ac = ac + 4
		a4 = ba
		a5 = af
		goto D
	}
	I = af
h:
	if k != 0 {
		goto J
	}
	bI = Fn15949(m, b+20, 0, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	if bI != 0 {
		goto K
	}
	bc = 0
L:
	bd = bc
M:
	Fn15955(m, b+20)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	ag = bd
e:
	m.G0 = b + 2096
	return ag
b:
	return 0
g:
	bd = -1
	goto M
k:
	k = aj
	goto l
m:
	J = k - f
	goto n
o:
	ap = ak
	aq = 0
	goto q
r:
	bk = Fn15951(m, b+20, f, J)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk != 0 {
		goto N
	}
	ar = 0
O:
	I = ar
	goto h
N:
	ar = u
	goto O
P:
	a2 = 0
	goto C
s:
	az = ay
	g = i
Q:
	y = g + x
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bm == 45 {
		goto R
	}
	aA = az
S:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	if bn == 45 {
		goto T
	}
	aB = aA
U:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	if bo == 45 {
		goto V
	}
	aC = aB
W:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	if bp == 45 {
		goto X
	}
	z = aC
Y:
	O = g + 4
	if O != d&-4 {
		az = z
		g = O
		goto Q
	}
	if ax == 0 {
		j = z
		goto x
	}
	aD = z
	aE = O
	goto t
R:
	aA = g
	goto S
T:
	aB = g + 1
	goto U
V:
	aC = g + 2
	goto W
X:
	z = g + 3
	goto Y
v:
	P = A
	goto w
y:
	aJ = 0
	B = aJ
	C = aJ
	goto f
A:
	D = B
	aM = C
	E = 72
	F = i
	S = 128
Z:
	n = 36
	o = 1
	G = aM
	T = F
aa:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+x))))
	aN = H - 65
	if uint32(aN&255) <= 25 {
		p = aN
		goto i
	}
	aO = H - 97
	if uint32(aO&255) <= 25 {
		p = aO
		goto i
	}
	if uint32((H-58)&255) < 246 {
		goto P
	}
	p = H - 22
i:
	q = 0
	br = base.I32_div_u_s(T^-1, o)
	if uint32(br) < uint32(p) {
		e = q
		goto a
	}
	r = p*o + T
	if uint32(E+26) <= uint32(n) {
		goto ab
	}
	aP = n + (0 - E)
ac:
	if uint32(n) <= uint32(E) {
		goto ad
	}
	U = aP
ae:
	if uint32(U) <= uint32(p) {
		goto af
	}
	if F != 0 {
		goto ag
	}
	bs = base.I32_div_u_s(r, int32(700))
	V = bs
ah:
	s = D + 1
	bt = base.I32_div_u_s(V, s)
	W = V + bt
	if uint32(W) < 456 {
		goto ai
	}
	aS = 0
	X = W
aj:
	aT = aS + 36
	aU = base.I32_div_u_s(X, int32(35))
	if 15959 < uint32(X) {
		aS = aT
		X = aU
		goto aj
	}
	aV = aT
	Y = aU
ak:
	Z = base.I32_div_u_s(r, s)
	if uint32(S^-1) < uint32(Z) {
		e = q
		goto a
	}
	if uint32(av) <= uint32(D) {
		e = q
		goto a
	}
	aa = r - s*Z
	aW = 2
	ab = at + aa<<(uint(aW)%32)
	aX = (D - aa) << (uint(aW) % 32)
	if aX != 0 {
		goto al
	}
am:
	aY = Z + S
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY
	bu = base.I32_div_u_s(Y*36&65532, (Y+38)&65535)
	aZ = 1
	a0 = G + aZ
	if uint32(a0) < uint32(d) {
		D = s
		aM = a0
		E = aV + bu
		F = aa + aZ
		S = aY
		goto Z
	}
	a1 = s
	goto B
ab:
	aP = 26
	goto ac
ad:
	U = 1
	goto ae
af:
	aQ = 36 - U
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aQ)*base.I64_extend_i32_u(o))>>32)) != 0 {
		e = q
		goto a
	}
	aR = G + 1
	if uint32(aR) < uint32(d) {
		n = n + 36
		o = aQ * o
		G = aR
		T = r
		goto aa
	}
	e = q
	goto a
ag:
	V = int32(uint32(r-F) >> 1)
	goto ah
ai:
	aV = 0
	Y = W
	goto ak
al:
	base.MemoryCopy(m, ab+4, ab, aX)
	goto am
E:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(c)
	t = 1
	goto d
F:
	bv = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bv)
	bw = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(bw)
	t = 2
	goto d
G:
	a6 = 63
	a7 = 128
	bx = c&a6 | a7
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(bx)
	by = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(by)
	bz = int32(uint32(c)>>6)&a6 | a7
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(bz)
	t = 3
	goto d
H:
	af = a5
	goto I
J:
	bG = Fn15949(m, b+20, 46, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	if bG != 0 {
		goto an
	}
	bb = 0
ao:
	f = k + 1
	u = bb
	goto j
an:
	bb = I
	goto ao
K:
	bc = I
	goto L
}
func Fn17152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, ax, g, ay, az, aA, c, h, aB, aC, B, aD, aE, aF, C, aG int32
	var aH, aI, D, aJ, b, aK, aL, aM, aN, aO, aP, aQ, E, aR, aS, F int32
	var aT, r, aU, aV, aW, aX, G, aY, H, aZ, a0, a1, a2, a3, s, a4 int32
	var a5, t, a6, a7, a8, u, a9, e, ba, bb, I, bc, bd, be, bf, bg int32
	var J, bh, K, L, N, O, bi, bj, P, k, Q, l, bk, R, bl, S int32
	var bm, T, bn, U, v, V, W, X, w, Y, Z, bo, aa, ab, ac, ad int32
	var ae, x, af, ag, n, ah, ai, bp, aj, ak, al, am, an, ao, i, o int32
	var j, ap, bq, aq, br, ar, bs, y, bt, bu, bv, as, at, z, au, bw int32
	var bx, by, av, aw, bz, bA, A, bB, p, q, d int32
	f = 0
	ax = m.G0
	g = ax - 16
	m.G0 = g
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = Fn14403(m, az)
	a = m.M
	c = base.I32_div_s(aA+7, int32(8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 7 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l3) < uint32(c) {
		goto g
	}
	if h != 4 {
		goto h
	}
i:
	b = Fn15905(m, c, 8987892, 276)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if b == 0 {
		d = f
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = Fn16440(m, l5, l4, b, aL, 3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != c {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aS == 4 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if s == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a9 = m.G0
	e = a9 + -64
	m.G0 = e
	if base.B2i32(58 < uint32(c))&base.B2i32(48 <= uint32(l3)) == 0 {
		goto m
	}
	bd = Fn16356(m, a8, e, 48, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd <= 0 {
		goto n
	}
	K = c - 51
	L = 3
	N = K & L
	O = 0
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	P = O - base.B2i32(bi == O)&base.B2i32(bj == 2)
	if uint32(L) <= uint32(c-52) {
		goto o
	}
	W = P
	X = 2
p:
	w = X + b
	Y = W
	Z = N
q:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bo != 0 {
		goto r
	}
	aa = -256
s:
	ab = aa & Y
	ac = 1
	ad = Z - ac
	if ad != 0 {
		w = w + ac
		Y = ab
		Z = ad
		goto q
	}
	ae = ab
t:
	x = b + c
	af = x - 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	n = 255
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(x-47))))
	ai = base.B2i32(ag == int32(uint32(s)>>8)&n) & base.B2i32(ah == s&n)
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(x-49))))
	aj = 0
	if bp&n != 0 {
		goto u
	}
	ak = n
v:
	al = 0
	if al < u {
		goto w
	}
	an = ai
x:
	if an != 0 {
		goto y
	}
	ao = al
z:
	i = ao & ae
	o = i ^ -1
	j = aj
A:
	ap = j + af
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aq = j + e
	br = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = o
	ar = j + l1
	bs = br&o | bq&i
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bs)
	y = 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aq+y))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ap+y))))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = o
	bv = bt&o | bu&i
	*(*uint8)(unsafe.Add(a, uint32(ar+y))) = uint8(bv)
	as = 48
	at = j + 2
	if at != as {
		j = at
		goto A
	}
	z = as
c:
	m.G0 = e - -64
	au = z
B:
	Fn15908(m, b, 8987892, 315)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	A = au
C:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = A >> 31
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	q = p ^ -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l2))) = q&A | bB&p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	d = q & 1
b:
	m.G0 = g + 16
	return d
h:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if by != 0 {
		goto D
	}
	av = 8
E:
	if h == 1 {
		goto F
	}
	aw = h
G:
	bz = Fn16440(m, l5, l4, l1, bx, aw)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	A = bz
	goto C
e:
	if l1 == 0 {
		goto H
	}
	if 47 < uint32(l3) {
		goto i
	}
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8987892, 253, 8452583)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 57, 142, B, B)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = f
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 48
	d = 1
	goto b
a:
	return 0
f:
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		d = 1
		goto b
	}
	Fn15026(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn15027(m, 8987892, 259, 8452583)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 57, 158, C, C)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = f
	goto b
g:
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8987892, 267, 8452583)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 57, 142, D, D)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = f
	goto b
j:
	Fn15908(m, b, 8987892, 285)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn15027(m, 8987892, 286, 8452583)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 57, 162, E, E)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = f
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F != 0 {
		H = F
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn15101(m, aT, 9206855, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	if r != 0 {
		H = r
		goto d
	}
	Fn15908(m, b, 8987892, 293)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn15027(m, 8987892, 294, 8452583)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 57, 786691, G, G)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = f
	goto b
d:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a2 = Fn16474(m, l1, l3, b, c, c, aZ, a0, H, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	au = a2
	goto B
l:
	Fn15026(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn15027(m, 8987892, 307, 8452583)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 57, 161, t, t)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15908(m, b, 8987892, 308)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	d = t
	goto b
m:
	Fn15026(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15027(m, 8990324, 561, 9044529)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 4, 159, I, I)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	z = -1
	goto c
n:
	Fn15026(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn15027(m, 8990324, 572, 9044529)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 4, 786691, J, J)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	z = -1
	goto c
o:
	k = 0
	Q = P
I:
	l = k + b
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	if bk != 0 {
		goto J
	}
	R = -256
K:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if bl != 0 {
		goto L
	}
	S = -256
M:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	if bm != 0 {
		goto N
	}
	T = -256
O:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	if bn != 0 {
		goto P
	}
	U = -256
Q:
	v = R & (S & Q & T & U)
	V = k + 4
	if K&-4 != V {
		k = V
		Q = v
		goto I
	}
	if N == 0 {
		ae = v
		goto t
	}
	W = v
	X = k + 6
	goto p
J:
	R = -1
	goto K
L:
	S = -1
	goto M
N:
	T = -1
	goto O
P:
	U = -1
	goto Q
r:
	aa = -1
	goto s
u:
	ak = aj
	goto v
w:
	am = 255
	an = ai | base.B2i32(ag == int32(uint32(u)>>8)&am)&base.B2i32(ah == u&am)
	goto x
y:
	ao = ak
	goto z
D:
	av = h
	goto E
F:
	aw = av
	goto G
}
func Fn17326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, c, ae, af, e, ag, p, ah, ai, aj, A, ak, al, am, an, ao int32
	var B, ap, aq, d, C, D, ar, as, at, E, au, av, aw, F, G, H int32
	var ax, ay, az, aA, x, y, z, aB, b, I, t, J, K, aC, aD, aE int32
	var L, q, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, N, r, s int32
	var f, g, O, h, l, i, n, j, o, P, Q, R, S, T, k, U int64
	var V, u, W, X, Y, Z, aa, ab, ac, v, by, bz, bA, bB, bC, bD int64
	var ad, bE, bF, bG int64
	w = 0
	c = l0 + 16
	if l2 == w {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ap&1 != 0 {
		goto g
	}
	aB = m.G0
	b = aB - 32
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if I == 0 {
		goto h
	}
	t = -1
	J = 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I - J
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	bE = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	K = 127
	aC = base.I32_wrap_i64(ad) & K
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aE = aD & K
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aE)
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	q = 0
	aF = Fn15127(m, L, q, q, b, J)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		r = q
		s = t
		goto b
	}
	aH = Fn15132(m, L, l1, b+16, l2, l3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		r = q
		s = t
		goto b
	}
	aJ = Fn17324(m, c, b+16, l1, l3)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		r = q
		s = t
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	aN = aL ^ aM
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	aQ = aO ^ aP
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(aQ)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	aT = aR ^ aS
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	aW = aU ^ aV
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	aZ = aX ^ aY
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	a2 = a0 ^ a1
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(a2)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	a5 = a3 ^ a4
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	a8 = a6 ^ a7
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(a8)
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	bb = a9 ^ ba
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bb)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	be = bc ^ bd
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(be)
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	bh = bf ^ bg
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(bh)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	bk = bi ^ bj
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	bn = bl ^ bm
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	bq = bo ^ bp
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+30)))
	bt = br ^ bs
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	bw = bu ^ bv
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bw)
	bF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bF|bG == 0 {
		goto i
	}
	Fn15911(m, l1, l3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	N = t
j:
	r = 0
	s = N
b:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	m.G0 = b + 32
	return base.B2i32(0 < r)
e:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	return base.B2i32(ae == 0)
f:
	af = m.G0
	e = af - 32
	m.G0 = e
	f = *(*int64)(unsafe.Add(a, uint32(c)))
	g = 56
	O = f << (uint(g) % 64)
	h = 65280
	l = 40
	i = 16711680
	n = 24
	j = 4278190080
	o = 8
	P = f&i<<(uint(n)%64) | f&j<<(uint(o)%64)
	Q = O | f&h<<(uint(l)%64) | P
	R = Q | (int64(uint64(f)>>(uint(o)%64))&j | int64(uint64(f)>>(uint(n)%64))&i | (int64(uint64(f)>>(uint(l)%64))&h | int64(uint64(f)>>(uint(g)%64))))
	S = 1
	T = R << (uint(S) % 64)
	k = *(*int64)(unsafe.Add(a, uint32(c)+8))
	U = k << (uint(g) % 64)
	V = 63
	u = T | int64(uint64(U)>>(uint(V)%64))
	W = 7
	X = 23
	Y = 39
	*(*int64)(unsafe.Add(a, uint32(c))) = u<<(uint(g)%64) | u&h<<(uint(l)%64) | (u&i<<(uint(n)%64) | u&j<<(uint(o)%64)) | (int64(uint64(R)>>(uint(W)%64))&j | int64(uint64(P)>>(uint(X)%64))&i | (int64(uint64(Q)>>(uint(Y)%64))&h | int64(uint64(T)>>(uint(g)%64))))
	Z = k&i<<(uint(n)%64) | k&j<<(uint(o)%64)
	aa = Z | (U | k&h<<(uint(l)%64))
	ab = aa | (int64(uint64(k)>>(uint(o)%64))&j | int64(uint64(k)>>(uint(n)%64))&i | (int64(uint64(k)>>(uint(l)%64))&h | int64(uint64(k)>>(uint(g)%64))))
	ac = ab << (uint(S) % 64)
	v = ac ^ O>>(uint(V)%64)&135
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v<<(uint(g)%64) | v&h<<(uint(l)%64) | (v&i<<(uint(n)%64) | v&j<<(uint(o)%64)) | (int64(uint64(ab)>>(uint(W)%64))&j | int64(uint64(Z)>>(uint(X)%64))&i | (int64(uint64(aa)>>(uint(Y)%64))&h | int64(uint64(ac)>>(uint(g)%64))))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 16
	ag = *(*int32)(unsafe.Add(a, uint32(c)+40))
	p = Fn15555(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	ai = Fn15558(m, p, l2, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto c
	}
	A = 16
	ak = Fn15559(m, p, e+A, e+12, A)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if am == 16 {
		goto k
	}
c:
	Fn15554(m, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 0
l:
	m.G0 = e + 32
	return base.B2i32(B == 1)
k:
	Fn15554(m, p)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		by = *(*int64)(unsafe.Add(a, uint32(c)))
		bz = *(*int64)(unsafe.Add(a, uint32(e)+16))
		*(*int64)(unsafe.Add(a, uint32(c))) = by ^ bz
		bA = *(*int64)(unsafe.Add(a, uint32(c)+8))
		bB = *(*int64)(unsafe.Add(a, uint32(e)+24))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = bA ^ bB
		B = 1
		goto l
	}
a:
	return 0
g:
	aq = m.G0
	d = aq - 32
	m.G0 = d
	C = -1
	D = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if D == 0 {
		y = w
		z = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = D - 1
	ar = Fn17324(m, c, d+8, l2, l3)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		y = w
		z = C
		goto d
	}
	bC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bD
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	E = 127
	au = at & E
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	aw = av & E
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aw)
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l3
	G = 1
	H = 0
	ax = Fn15127(m, F, H, H, d+8, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto m
	}
	x = G
n:
	y = x ^ 1
	z = 0 - x
d:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = z
	m.G0 = d + 32
	return base.B2i32(0 < y)
m:
	az = Fn15132(m, F, l1, d+28, l2, l3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	x = base.B2i32(az == 0)
	goto n
h:
	N = -1
	goto j
i:
	r = 1
	s = 0
	goto b
}
func Fn18120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var kW, b, eQ, kX, g, kY, eR, kZ, k, U, V, W, k0, eS, k1, X int32
	var E, eT, eU, eV, Y, eW, eX, Z, aa, eY, eZ, ab, ac, e0, ad, ae int32
	var e1, af, ag, e2, e3, e4, e5, e6, e7, e8, e9, k2, ah, fa, fb, ai int32
	var fc, aj, ak, fd, al, am, fe, an, ao, ff, fg, ap, k3, i, k4, k5 int32
	var k6, fh, k7, l, aq, ar, as, k8, fi, k9, at, F, fj, fk, fl, au int32
	var fm, fn, av, aw, fo, fp, ax, ay, fq, az, aA, fr, aB, aC, fs, ft int32
	var fu, fv, fw, fx, fy, fz, la, aD, fA, fB, aE, fC, aF, aG, fD, aH int32
	var aI, fE, aJ, aK, fF, fG, aL, lb, fH, fI, lc, ld, fJ, fK, fL, le int32
	var lf, lg, n, aM, aN, aO, lh, fM, li, aP, G, fN, fO, fP, aQ, fQ int32
	var fR, aR, aS, fS, fT, aT, aU, fU, aV, aW, fV, aX, aY, fW, fX, fY int32
	var fZ, f0, f1, f2, f3, lj, aZ, f4, f5, a0, f6, a1, a2, f7, a3, a4 int32
	var f8, a5, a6, f9, ga, a7, lk, o, p, a8, a9, ba, ll, gb, lm, bb int32
	var H, gc, gd, ge, bc, gf, gg, bd, be, gh, gi, bf, bg, gj, bh, bi int32
	var gk, bj, bk, gl, gm, gn, gp, gq, gr, gs, gt, ln, bl, gu, gv, bm int32
	var gw, bn, bo, gx, bp, bq, gy, br, bs, gz, gA, bt, lo, q, bu, bv int32
	var bw, lp, gB, lq, bx, I, gC, gD, gE, by, gF, gG, bz, bA, gH, gI int32
	var bB, bC, gJ, bD, bE, gK, bF, bG, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var lr, bH, gT, gU, bI, gV, bJ, bK, gW, bL, bM, gX, bN, bO, gY, gZ int32
	var bP, ls, r, bQ, bR, bS, lt, g0, lu, bT, J, g1, g2, g3, bU, g4 int32
	var g5, bV, bW, g6, g7, bX, bY, g8, bZ, b0, g9, b1, b2, ha, hb, hc int32
	var hd, he, hf, hg, hh, lv, b3, hi, hj, b4, hk, b5, b6, hl, b7, b8 int32
	var hm, b9, ca, hn, ho, cb, lw, s, cc, cd, ce, lx, hp, ly, cf, K int32
	var hq, hr, hs, cg, ht, hu, ch, ci, hv, hw, cj, ck, hx, cl, cm, hy int32
	var cn, co, hz, hA, hB, hC, hD, hE, hF, hG, lz, cp, hH, hI, cq, hJ int32
	var cr, cs, hK, ct, cu, hL, cv, cw, hM, hN, cx, lA, lB, lC, hO, lD int32
	var L, lE, lF, cy, lG, t, hP, hQ, lH, lI, u, cz, cA, cB, lJ, hR int32
	var lK, cC, N, hS, hT, hU, cD, hV, hW, cE, cF, hX, hY, cG, cH, hZ int32
	var cI, cJ, h0, cK, cL, h1, h2, h3, h4, h5, h6, h7, h8, lL, cM, h9 int32
	var ia, cN, ib, cO, cP, ic, cQ, cR, id, cS, cT, ie, ig, d, v, cU int32
	var cV, cW, lM, ih, lN, cX, O, ii, ij, ik, cY, il, im, cZ, c0, in int32
	var io, c1, c2, ip, c3, c4, iq, c5, c6, ir, is, it, iu, iv, iw, ix int32
	var iy, lO, c7, iz, iA, c8, iB, c9, da, iC, db, dc, iD, dd, de, iE int32
	var iF, df, w, dg, dh, di, lP, iG, lQ, dj, P, iH, iI, iJ, dk, iK int32
	var iL, dl, dm, iM, iN, dn, do, iO, dp, dq, iP, dr, ds, iQ, iR, iS int32
	var iT, iU, iV, iW, iX, lR, dt, iY, iZ, du, i0, dv, dw, i1, dx, dy int32
	var i2, dz, dA, i3, i4, dB, x, dC, dD, dE, lS, i5, lT, dF, Q, i6 int32
	var i7, i8, dG, i9, ja, dH, dI, jb, jc, dJ, dK, jd, dL, dM, je, dN int32
	var dO, jf, jg, jh, ji, jj, jk, jl, jm, lU, dP, jn, jo, dQ, jp, dR int32
	var dS, jq, dT, dU, jr, dV, dW, js, jt, dX, ju, y, dY, dZ, d0, lV int32
	var jv, lW, d1, R, jw, jx, jy, d2, jz, jA, d3, d4, jB, jC, d5, d6 int32
	var jD, d7, d8, jE, d9, ea, jF, jG, jH, jI, jJ, jK, jL, jM, lX, eb int32
	var jN, jO, ec, jP, ed, ee, jQ, ef, eg, jR, eh, ei, jS, jT, ej, lY int32
	var lZ, jU, l3, jV, jW, jX, jY, jZ, ek, el, em, en, z, A, eo, ep int32
	var l4, h, l5, l6, j0, eq, f, l7, l8, l9, B, ma, mb, j1, j2, j3 int32
	var mc, md, me, mf, j4, mg, mh, j5, j6, mi, j7, j8, mj, mk, j9, ka int32
	var ml, mm, mn, mo, kb, c, kc, mp, mq, kd, ke, mr, ms, kf, kg, mt int32
	var mu, kh, ki, mv, mw, kj, kk, mx, my, kl, mz, er, mA, C, km, kn int32
	var mB, mC, D, es, et, eu, mD, ko, mE, ev, S, kp, kq, kr, ew, ks int32
	var kt, ex, ey, ku, kv, ez, eA, kw, eB, eC, kx, eD, eE, ky, kz, kA int32
	var kB, kC, kD, kE, kF, mF, eF, kG, kH, eG, kI, eH, eI, kJ, eJ, eK int32
	var kK, eL, eM, kL, kM, eN, mG, j, kN, mH, mI, kO, kP, mJ, mK, kQ int32
	var kR, mL, kS, kT, mM, kU, T, kV, mN, eO, mO, e int32
	var eP int64
	_, _, _, _, _, _, _, _, _, _, _, _ = mg, mi, mp, mr, mt, mv, mx, mz, mH, mJ, mL, mN
	kW = m.G0
	b = kW - 32
	m.G0 = b
	eQ = Fn15679(m, l1, 9134332)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if eQ != 0 {
		goto v
	}
	L = -1
	lE = Fn15679(m, l1, 9134417)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	if lE == 0 {
		e = L
		goto b
	}
	cy = Fn15672(m, l1)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	Fn15759(m, cy+8, b+28, b+24, b+20)
	a = m.M
	hP = b + 16
	hQ = b + 12
	if hP != 0 {
		goto w
	}
x:
	if hQ != 0 {
		goto y
	}
z:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cz = 0
	cA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cB = cA - 1
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if lJ&4 != 0 {
		goto A
	}
	if cA == 0 {
		goto B
	}
	lL = *(*int32)(unsafe.Add(a, uint32(u)))
	cM = *(*int32)(unsafe.Add(a, uint32(lL+cB<<2)))
	h9 = 0
	ia = 16
	cN = int32(uint32(cM) >> (uint(ia) % 32))
	if cN != 0 {
		goto C
	}
	ib = h9
D:
	if cN != 0 {
		goto E
	}
	cO = cM
F:
	cP = int32(uint32(cO) >> 8)
	if cP != 0 {
		goto G
	}
	ic = 0
H:
	if cP != 0 {
		goto I
	}
	cQ = cO
J:
	cR = int32(uint32(cQ) >> 4)
	if cR != 0 {
		goto K
	}
	id = 0
L:
	if cR != 0 {
		goto M
	}
	cS = cQ
N:
	cT = int32(uint32(cS) >> 2)
	if cT != 0 {
		goto O
	}
	ie = 0
P:
	if cT != 0 {
		goto Q
	}
	ig = cS
R:
	d = cB<<5 | base.B2i32(cM != h9) | ib | ic | id | ie + base.B2i32(1 < uint32(ig))
f:
	if d&7 != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cU = 0
	cV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cW = cV - 1
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if lM&4 != 0 {
		goto S
	}
	if cV == 0 {
		goto T
	}
	lO = *(*int32)(unsafe.Add(a, uint32(v)))
	c7 = *(*int32)(unsafe.Add(a, uint32(lO+cW<<2)))
	iz = 0
	iA = 16
	c8 = int32(uint32(c7) >> (uint(iA) % 32))
	if c8 != 0 {
		goto U
	}
	iB = iz
V:
	if c8 != 0 {
		goto W
	}
	c9 = c7
X:
	da = int32(uint32(c9) >> 8)
	if da != 0 {
		goto Y
	}
	iC = 0
Z:
	if da != 0 {
		goto aa
	}
	db = c9
ab:
	dc = int32(uint32(db) >> 4)
	if dc != 0 {
		goto ac
	}
	iD = 0
ad:
	if dc != 0 {
		goto ae
	}
	dd = db
af:
	de = int32(uint32(dd) >> 2)
	if de != 0 {
		goto ag
	}
	iE = 0
ah:
	if de != 0 {
		goto ai
	}
	iF = dd
aj:
	df = cW<<5 | base.B2i32(c7 != iz) | iB | iC | iD | iE + base.B2i32(1 < uint32(iF))
g:
	if df != 160 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dg = 0
	dh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	di = dh - 1
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if lP&4 != 0 {
		goto ak
	}
	if dh == 0 {
		goto al
	}
	lR = *(*int32)(unsafe.Add(a, uint32(w)))
	dt = *(*int32)(unsafe.Add(a, uint32(lR+di<<2)))
	iY = 0
	iZ = 16
	du = int32(uint32(dt) >> (uint(iZ) % 32))
	if du != 0 {
		goto am
	}
	i0 = iY
an:
	if du != 0 {
		goto ao
	}
	dv = dt
ap:
	dw = int32(uint32(dv) >> 8)
	if dw != 0 {
		goto aq
	}
	i1 = 0
ar:
	if dw != 0 {
		goto as
	}
	dx = dv
at:
	dy = int32(uint32(dx) >> 4)
	if dy != 0 {
		goto au
	}
	i2 = 0
av:
	if dy != 0 {
		goto aw
	}
	dz = dx
ax:
	dA = int32(uint32(dz) >> 2)
	if dA != 0 {
		goto ay
	}
	i3 = 0
az:
	if dA != 0 {
		goto aA
	}
	i4 = dz
aB:
	dB = di<<5 | base.B2i32(dt != iY) | i0 | i1 | i2 | i3 + base.B2i32(1 < uint32(i4))
h:
	if d < dB {
		goto d
	}
	if l2 != 0 {
		goto aC
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	d0 = dZ - 1
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if lV&4 != 0 {
		goto aD
	}
	if dZ == 0 {
		goto aE
	}
	lX = *(*int32)(unsafe.Add(a, uint32(y)))
	eb = *(*int32)(unsafe.Add(a, uint32(lX+d0<<2)))
	jN = 0
	jO = 16
	ec = int32(uint32(eb) >> (uint(jO) % 32))
	if ec != 0 {
		goto aF
	}
	jP = jN
aG:
	if ec != 0 {
		goto aH
	}
	ed = eb
aI:
	ee = int32(uint32(ed) >> 8)
	if ee != 0 {
		goto aJ
	}
	jQ = 0
aK:
	if ee != 0 {
		goto aL
	}
	ef = ed
aM:
	eg = int32(uint32(ef) >> 4)
	if eg != 0 {
		goto aN
	}
	jR = 0
aO:
	if eg != 0 {
		goto aP
	}
	eh = ef
aQ:
	ei = int32(uint32(eh) >> 2)
	if ei != 0 {
		goto aR
	}
	jS = 0
aS:
	if ei != 0 {
		goto aT
	}
	jT = eh
aU:
	ej = d0<<5 | base.B2i32(eb != jN) | jP | jQ | jR | jS + base.B2i32(1 < uint32(jT))
i:
	if ej < 161 {
		goto aV
	}
d:
	Fn15026(m)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	Fn15027(m, 8977702, 723, 9001676)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	jU = 0
	Fn15028(m, 9, 126, jU, jU)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	e = L
b:
	m.G0 = b + 32
	return e
e:
	A = ek + 16
	if l0 == 0 {
		e = A
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eo == 0 {
		goto aW
	}
	h = eo
aX:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = el
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = en
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = em
	l5 = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(l5)
	l6 = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+1)) = uint16(l6)
	if z != 0 {
		goto aY
	}
	j0 = 6
aZ:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(j0)
	eq = h + 16
	if eQ != 0 {
		goto a0
	}
	er = Fn15672(m, l1)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	Fn15759(m, er+8, b+28, b+24, b+20)
	a = m.M
	km = b + 16
	kn = b + 12
	if km != 0 {
		goto a1
	}
a2:
	if kn != 0 {
		goto a3
	}
a4:
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	es = 0
	et = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eu = et - 1
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if mD&4 != 0 {
		goto a5
	}
	if et == 0 {
		goto a6
	}
	mF = *(*int32)(unsafe.Add(a, uint32(D)))
	eF = *(*int32)(unsafe.Add(a, uint32(mF+eu<<2)))
	kG = 0
	kH = 16
	eG = int32(uint32(eF) >> (uint(kH) % 32))
	if eG != 0 {
		goto a7
	}
	kI = kG
a8:
	if eG != 0 {
		goto a9
	}
	eH = eF
ba:
	eI = int32(uint32(eH) >> 8)
	if eI != 0 {
		goto bb
	}
	kJ = 0
bc:
	if eI != 0 {
		goto bd
	}
	eJ = eH
be:
	eK = int32(uint32(eJ) >> 4)
	if eK != 0 {
		goto bf
	}
	kK = 0
bg:
	if eK != 0 {
		goto bh
	}
	eL = eJ
bi:
	eM = int32(uint32(eL) >> 2)
	if eM != 0 {
		goto bj
	}
	kL = 0
bk:
	if eM != 0 {
		goto bl
	}
	kM = eL
bm:
	eN = eu<<5 | base.B2i32(eF != kG) | kI | kJ | kK | kL + base.B2i32(1 < uint32(kM))
j:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j = base.I32_div_s(eN+7, int32(8))
	if j < 0 {
		goto bn
	}
	kN = 1
	mH = Fn14419(m, mG, eq, j, kN, kN)
	a = m.M
bn:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kO = j + eq
	kP = 1
	mJ = Fn14419(m, mI, kO, 20, kP, kP)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kQ = kO + 20
	if j < 0 {
		goto bo
	}
	kR = 1
	mL = Fn14419(m, mK, kQ, j, kR, kR)
	a = m.M
bo:
	kS = z & 1
	if kS != 0 {
		goto bp
	}
	kT = b + 16
bq:
	mM = *(*int32)(unsafe.Add(a, uint32(kT)))
	kU = j + kQ
	if kS != 0 {
		goto br
	}
	T = j
bs:
	if T < 0 {
		goto k
	}
	kV = 1
	mN = Fn14419(m, mM, kU, T, kV, kV)
	a = m.M
k:
	eO = T + kU
	eP = -1
	*(*int64)(unsafe.Add(a, uint32(eO)+16)) = eP
	*(*int64)(unsafe.Add(a, uint32(eO)+8)) = eP
	*(*int64)(unsafe.Add(a, uint32(eO))) = eP
l:
	if eo == 0 {
		e = A
		goto b
	}
	mO = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = mO + A
	e = A
	goto b
m:
	ek = jZ
	el = jW
	em = jX
	en = jY
	z = 1
	goto e
bt:
	jV = 4
	jW = i
	jX = 41984
	jY = 843141970
	jZ = int32(uint32(i+15)>>(uint(jV)%32))*5 + int32(uint32(i+7)>>2)&1073741822 + jV
	goto m
bu:
	ek = int32(uint32(i+7)>>3) + 4
	el = i
	em = 41984
	en = 826364754
	z = 0
	goto e
aV:
	if d == 0 {
		e = L
		goto b
	}
	jW = d
	jX = 8704
	jY = 844321604
	jZ = int32(uint32(d)>>2) - -64
	goto m
bv:
	if i != 0 {
		goto bu
	}
	e = -1
	goto b
bw:
	if i != 0 {
		goto bt
	}
	e = -1
	goto b
a:
	return 0
v:
	g = Fn15586(m, l1)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	eR = b + 28
	if eR != 0 {
		goto bx
	}
by:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = V - 1
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if k0&4 != 0 {
		goto bz
	}
	if V == 0 {
		goto bA
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(k2+W<<2)))
	fa = 0
	fb = 16
	ai = int32(uint32(ah) >> (uint(fb) % 32))
	if ai != 0 {
		goto bB
	}
	fc = fa
bC:
	if ai != 0 {
		goto bD
	}
	aj = ah
bE:
	ak = int32(uint32(aj) >> 8)
	if ak != 0 {
		goto bF
	}
	fd = 0
bG:
	if ak != 0 {
		goto bH
	}
	al = aj
bI:
	am = int32(uint32(al) >> 4)
	if am != 0 {
		goto bJ
	}
	fe = 0
bK:
	if am != 0 {
		goto bL
	}
	an = al
bM:
	ao = int32(uint32(an) >> 2)
	if ao != 0 {
		goto bN
	}
	ff = 0
bO:
	if ao != 0 {
		goto bP
	}
	fg = an
bQ:
	ap = W<<5 | base.B2i32(ah != fa) | fc | fd | fe | ff + base.B2i32(1 < uint32(fg))
n:
	if 32 < ap {
		goto c
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = Fn14403(m, k3)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k5 = Fn14403(m, k4)
	a = m.M
	k6 = base.I32_div_s(k5+7, int32(8))
	if l2 != 0 {
		goto bv
	}
	fh = b + 24
	if fh != 0 {
		goto bR
	}
bS:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = ar - 1
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if k8&4 != 0 {
		goto bT
	}
	if ar == 0 {
		goto bU
	}
	la = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = *(*int32)(unsafe.Add(a, uint32(la+as<<2)))
	fA = 0
	fB = 16
	aE = int32(uint32(aD) >> (uint(fB) % 32))
	if aE != 0 {
		goto bV
	}
	fC = fA
bW:
	if aE != 0 {
		goto bX
	}
	aF = aD
bY:
	aG = int32(uint32(aF) >> 8)
	if aG != 0 {
		goto bZ
	}
	fD = 0
b0:
	if aG != 0 {
		goto b1
	}
	aH = aF
b2:
	aI = int32(uint32(aH) >> 4)
	if aI != 0 {
		goto b3
	}
	fE = 0
b4:
	if aI != 0 {
		goto b5
	}
	aJ = aH
b6:
	aK = int32(uint32(aJ) >> 2)
	if aK != 0 {
		goto b7
	}
	fF = 0
b8:
	if aK != 0 {
		goto b9
	}
	fG = aJ
ca:
	aL = as<<5 | base.B2i32(aD != fA) | fC | fD | fE | fF + base.B2i32(1 < uint32(fG))
o:
	lb = base.I32_div_s(aL+7, int32(8))
	if k6 < lb {
		goto c
	}
	fH = b + 20
	fI = b + 16
	if fH != 0 {
		goto cb
	}
cc:
	if fI != 0 {
		goto cd
	}
ce:
	fJ = b + 8
	fK = b + 4
	fL = b + 12
	if fJ != 0 {
		goto cf
	}
cg:
	if fK != 0 {
		goto ch
	}
ci:
	if fL != 0 {
		goto cj
	}
ck:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aO = aN - 1
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if lh&4 != 0 {
		goto cl
	}
	if aN == 0 {
		goto cm
	}
	lj = *(*int32)(unsafe.Add(a, uint32(n)))
	aZ = *(*int32)(unsafe.Add(a, uint32(lj+aO<<2)))
	f4 = 0
	f5 = 16
	a0 = int32(uint32(aZ) >> (uint(f5) % 32))
	if a0 != 0 {
		goto cn
	}
	f6 = f4
co:
	if a0 != 0 {
		goto cp
	}
	a1 = aZ
cq:
	a2 = int32(uint32(a1) >> 8)
	if a2 != 0 {
		goto cr
	}
	f7 = 0
cs:
	if a2 != 0 {
		goto ct
	}
	a3 = a1
cu:
	a4 = int32(uint32(a3) >> 4)
	if a4 != 0 {
		goto cv
	}
	f8 = 0
cw:
	if a4 != 0 {
		goto cx
	}
	a5 = a3
cy:
	a6 = int32(uint32(a5) >> 2)
	if a6 != 0 {
		goto cz
	}
	f9 = 0
cA:
	if a6 != 0 {
		goto cB
	}
	ga = a5
cC:
	a7 = aO<<5 | base.B2i32(aZ != f4) | f6 | f7 | f8 | f9 + base.B2i32(1 < uint32(ga))
p:
	lk = base.I32_div_s(a7+7, int32(8))
	o = (i + 15) >> 4
	if o < lk {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ba = a9 - 1
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if ll&4 != 0 {
		goto cD
	}
	if a9 == 0 {
		goto cE
	}
	ln = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = *(*int32)(unsafe.Add(a, uint32(ln+ba<<2)))
	gu = 0
	gv = 16
	bm = int32(uint32(bl) >> (uint(gv) % 32))
	if bm != 0 {
		goto cF
	}
	gw = gu
cG:
	if bm != 0 {
		goto cH
	}
	bn = bl
cI:
	bo = int32(uint32(bn) >> 8)
	if bo != 0 {
		goto cJ
	}
	gx = 0
cK:
	if bo != 0 {
		goto cL
	}
	bp = bn
cM:
	bq = int32(uint32(bp) >> 4)
	if bq != 0 {
		goto cN
	}
	gy = 0
cO:
	if bq != 0 {
		goto cP
	}
	br = bp
cQ:
	bs = int32(uint32(br) >> 2)
	if bs != 0 {
		goto cR
	}
	gz = 0
cS:
	if bs != 0 {
		goto cT
	}
	gA = br
cU:
	bt = ba<<5 | base.B2i32(bl != gu) | gw | gx | gy | gz + base.B2i32(1 < uint32(gA))
q:
	lo = base.I32_div_s(bt+7, int32(8))
	if o < lo {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = bv - 1
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if lp&4 != 0 {
		goto cV
	}
	if bv == 0 {
		goto cW
	}
	lr = *(*int32)(unsafe.Add(a, uint32(q)))
	bH = *(*int32)(unsafe.Add(a, uint32(lr+bw<<2)))
	gT = 0
	gU = 16
	bI = int32(uint32(bH) >> (uint(gU) % 32))
	if bI != 0 {
		goto cX
	}
	gV = gT
cY:
	if bI != 0 {
		goto cZ
	}
	bJ = bH
c0:
	bK = int32(uint32(bJ) >> 8)
	if bK != 0 {
		goto c1
	}
	gW = 0
c2:
	if bK != 0 {
		goto c3
	}
	bL = bJ
c4:
	bM = int32(uint32(bL) >> 4)
	if bM != 0 {
		goto c5
	}
	gX = 0
c6:
	if bM != 0 {
		goto c7
	}
	bN = bL
c8:
	bO = int32(uint32(bN) >> 2)
	if bO != 0 {
		goto c9
	}
	gY = 0
da:
	if bO != 0 {
		goto db
	}
	gZ = bN
dc:
	bP = bw<<5 | base.B2i32(bH != gT) | gV | gW | gX | gY + base.B2i32(1 < uint32(gZ))
r:
	ls = base.I32_div_s(bP+7, int32(8))
	if o < ls {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bS = bR - 1
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if lt&4 != 0 {
		goto dd
	}
	if bR == 0 {
		goto de
	}
	lv = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(lv+bS<<2)))
	hi = 0
	hj = 16
	b4 = int32(uint32(b3) >> (uint(hj) % 32))
	if b4 != 0 {
		goto df
	}
	hk = hi
dg:
	if b4 != 0 {
		goto dh
	}
	b5 = b3
di:
	b6 = int32(uint32(b5) >> 8)
	if b6 != 0 {
		goto dj
	}
	hl = 0
dk:
	if b6 != 0 {
		goto dl
	}
	b7 = b5
dm:
	b8 = int32(uint32(b7) >> 4)
	if b8 != 0 {
		goto dn
	}
	hm = 0
do:
	if b8 != 0 {
		goto dp
	}
	b9 = b7
dq:
	ca = int32(uint32(b9) >> 2)
	if ca != 0 {
		goto dr
	}
	hn = 0
ds:
	if ca != 0 {
		goto dt
	}
	ho = b9
du:
	cb = bS<<5 | base.B2i32(b3 != hi) | hk | hl | hm | hn + base.B2i32(1 < uint32(ho))
s:
	lw = base.I32_div_s(cb+7, int32(8))
	if o < lw {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ce = cd - 1
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if lx&4 != 0 {
		goto dv
	}
	if cd == 0 {
		goto dw
	}
	lz = *(*int32)(unsafe.Add(a, uint32(s)))
	cp = *(*int32)(unsafe.Add(a, uint32(lz+ce<<2)))
	hH = 0
	hI = 16
	cq = int32(uint32(cp) >> (uint(hI) % 32))
	if cq != 0 {
		goto dx
	}
	hJ = hH
dy:
	if cq != 0 {
		goto dz
	}
	cr = cp
dA:
	cs = int32(uint32(cr) >> 8)
	if cs != 0 {
		goto dB
	}
	hK = 0
dC:
	if cs != 0 {
		goto dD
	}
	ct = cr
dE:
	cu = int32(uint32(ct) >> 4)
	if cu != 0 {
		goto dF
	}
	hL = 0
dG:
	if cu != 0 {
		goto dH
	}
	cv = ct
dI:
	cw = int32(uint32(cv) >> 2)
	if cw != 0 {
		goto dJ
	}
	hM = 0
dK:
	if cw != 0 {
		goto dL
	}
	hN = cv
dM:
	cx = ce<<5 | base.B2i32(cp != hH) | hJ | hK | hL | hM + base.B2i32(1 < uint32(hN))
t:
	lA = base.I32_div_s(cx+7, int32(8))
	if lA <= o {
		goto bw
	}
c:
	Fn15026(m)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	Fn15027(m, 8977702, 672, 9001056)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	hO = 0
	Fn15028(m, 9, 126, hO, hO)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	e = -1
	goto b
bx:
	kZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(eR))) = kZ
	goto by
bz:
	eS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < eS {
		goto dN
	}
	e8 = U
dO:
	if V != 0 {
		goto dP
	}
	e9 = 0
dQ:
	ap = e9
	goto n
dN:
	k1 = *(*int32)(unsafe.Add(a, uint32(k)))
	X = k1
	E = W
	eT = U
	eU = eS
	eV = U
dR:
	if E != 0 {
		goto dS
	}
	Y = -1
dT:
	eW = 0
	eX = 16
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	aa = int32(uint32(Z) >> (uint(eX) % 32))
	if aa != 0 {
		goto dU
	}
	eY = eW
dV:
	eZ = 0
	if aa != 0 {
		goto dW
	}
	ab = Z
dX:
	ac = int32(uint32(ab) >> 8)
	if ac != 0 {
		goto dY
	}
	e0 = eZ
dZ:
	if ac != 0 {
		goto d0
	}
	ad = ab
d1:
	ae = int32(uint32(ad) >> 4)
	if ae != 0 {
		goto d2
	}
	e1 = 0
d3:
	if ae != 0 {
		goto d4
	}
	af = ad
d5:
	ag = int32(uint32(af) >> 2)
	if ag != 0 {
		goto d6
	}
	e2 = 0
d7:
	if ag != 0 {
		goto d8
	}
	e3 = af
d9:
	if E != 0 {
		goto ea
	}
	e4 = eY | base.B2i32(Z != eZ) | e0 | e1 | e2 + base.B2i32(1 < uint32(e3))
eb:
	e5 = (Y^-1)&32 + eT + e4
	e6 = 1
	e7 = eU - e6
	if e7 != 0 {
		X = X + 4
		E = E - e6
		eT = e5
		eU = e7
		eV = Y
		goto dR
	}
	e8 = e5
	goto dO
dS:
	Y = eV
	goto dT
dU:
	eY = eX
	goto dV
dW:
	ab = aa
	goto dX
dY:
	e0 = 8
	goto dZ
d0:
	ad = ac
	goto d1
d2:
	e1 = 4
	goto d3
d4:
	af = ae
	goto d5
d6:
	e2 = 2
	goto d7
d8:
	e3 = ag
	goto d9
ea:
	e4 = eW
	goto eb
dP:
	e9 = e8
	goto dQ
bA:
	ap = 0
	goto n
bB:
	fc = fb
	goto bC
bD:
	aj = ai
	goto bE
bF:
	fd = 8
	goto bG
bH:
	al = ak
	goto bI
bJ:
	fe = 4
	goto bK
bL:
	an = am
	goto bM
bN:
	ff = 2
	goto bO
bP:
	fg = ao
	goto bQ
bR:
	k7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(fh))) = k7
	goto bS
bT:
	fi = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < fi {
		goto ec
	}
	fy = aq
ed:
	if ar != 0 {
		goto ee
	}
	fz = 0
ef:
	aL = fz
	goto o
ec:
	k9 = *(*int32)(unsafe.Add(a, uint32(l)))
	at = k9
	F = as
	fj = aq
	fk = fi
	fl = aq
eg:
	if F != 0 {
		goto eh
	}
	au = -1
ei:
	fm = 0
	fn = 16
	av = *(*int32)(unsafe.Add(a, uint32(at)))
	aw = int32(uint32(av) >> (uint(fn) % 32))
	if aw != 0 {
		goto ej
	}
	fo = fm
ek:
	fp = 0
	if aw != 0 {
		goto el
	}
	ax = av
em:
	ay = int32(uint32(ax) >> 8)
	if ay != 0 {
		goto en
	}
	fq = fp
eo:
	if ay != 0 {
		goto ep
	}
	az = ax
eq:
	aA = int32(uint32(az) >> 4)
	if aA != 0 {
		goto er
	}
	fr = 0
es:
	if aA != 0 {
		goto et
	}
	aB = az
eu:
	aC = int32(uint32(aB) >> 2)
	if aC != 0 {
		goto ev
	}
	fs = 0
ew:
	if aC != 0 {
		goto ex
	}
	ft = aB
ey:
	if F != 0 {
		goto ez
	}
	fu = fo | base.B2i32(av != fp) | fq | fr | fs + base.B2i32(1 < uint32(ft))
eA:
	fv = (au^-1)&32 + fj + fu
	fw = 1
	fx = fk - fw
	if fx != 0 {
		at = at + 4
		F = F - fw
		fj = fv
		fk = fx
		fl = au
		goto eg
	}
	fy = fv
	goto ed
eh:
	au = fl
	goto ei
ej:
	fo = fn
	goto ek
el:
	ax = aw
	goto em
en:
	fq = 8
	goto eo
ep:
	az = ay
	goto eq
er:
	fr = 4
	goto es
et:
	aB = aA
	goto eu
ev:
	fs = 2
	goto ew
ex:
	ft = aC
	goto ey
ez:
	fu = fm
	goto eA
ee:
	fz = fy
	goto ef
bU:
	aL = 0
	goto o
bV:
	fC = fB
	goto bW
bX:
	aF = aE
	goto bY
bZ:
	fD = 8
	goto b0
b1:
	aH = aG
	goto b2
b3:
	fE = 4
	goto b4
b5:
	aJ = aI
	goto b6
b7:
	fF = 2
	goto b8
b9:
	fG = aK
	goto ca
cb:
	lc = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(fH))) = lc
	goto cc
cd:
	ld = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(fI))) = ld
	goto ce
cf:
	le = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = le
	goto cg
ch:
	lf = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(fK))) = lf
	goto ci
cj:
	lg = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(fL))) = lg
	goto ck
cl:
	fM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < fM {
		goto eB
	}
	f2 = aM
eC:
	if aN != 0 {
		goto eD
	}
	f3 = 0
eE:
	a7 = f3
	goto p
eB:
	li = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = li
	G = aO
	fN = aM
	fO = fM
	fP = aM
eF:
	if G != 0 {
		goto eG
	}
	aQ = -1
eH:
	fQ = 0
	fR = 16
	aR = *(*int32)(unsafe.Add(a, uint32(aP)))
	aS = int32(uint32(aR) >> (uint(fR) % 32))
	if aS != 0 {
		goto eI
	}
	fS = fQ
eJ:
	fT = 0
	if aS != 0 {
		goto eK
	}
	aT = aR
eL:
	aU = int32(uint32(aT) >> 8)
	if aU != 0 {
		goto eM
	}
	fU = fT
eN:
	if aU != 0 {
		goto eO
	}
	aV = aT
eP:
	aW = int32(uint32(aV) >> 4)
	if aW != 0 {
		goto eQ
	}
	fV = 0
eR:
	if aW != 0 {
		goto eS
	}
	aX = aV
eT:
	aY = int32(uint32(aX) >> 2)
	if aY != 0 {
		goto eU
	}
	fW = 0
eV:
	if aY != 0 {
		goto eW
	}
	fX = aX
eX:
	if G != 0 {
		goto eY
	}
	fY = fS | base.B2i32(aR != fT) | fU | fV | fW + base.B2i32(1 < uint32(fX))
eZ:
	fZ = (aQ^-1)&32 + fN + fY
	f0 = 1
	f1 = fO - f0
	if f1 != 0 {
		aP = aP + 4
		G = G - f0
		fN = fZ
		fO = f1
		fP = aQ
		goto eF
	}
	f2 = fZ
	goto eC
eG:
	aQ = fP
	goto eH
eI:
	fS = fR
	goto eJ
eK:
	aT = aS
	goto eL
eM:
	fU = 8
	goto eN
eO:
	aV = aU
	goto eP
eQ:
	fV = 4
	goto eR
eS:
	aX = aW
	goto eT
eU:
	fW = 2
	goto eV
eW:
	fX = aY
	goto eX
eY:
	fY = fQ
	goto eZ
eD:
	f3 = f2
	goto eE
cm:
	a7 = 0
	goto p
cn:
	f6 = f5
	goto co
cp:
	a1 = a0
	goto cq
cr:
	f7 = 8
	goto cs
ct:
	a3 = a2
	goto cu
cv:
	f8 = 4
	goto cw
cx:
	a5 = a4
	goto cy
cz:
	f9 = 2
	goto cA
cB:
	ga = a6
	goto cC
cD:
	gb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 < gb {
		goto e0
	}
	gs = a8
e1:
	if a9 != 0 {
		goto e2
	}
	gt = 0
e3:
	bt = gt
	goto q
e0:
	lm = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = lm
	H = ba
	gc = a8
	gd = gb
	ge = a8
e4:
	if H != 0 {
		goto e5
	}
	bc = -1
e6:
	gf = 0
	gg = 16
	bd = *(*int32)(unsafe.Add(a, uint32(bb)))
	be = int32(uint32(bd) >> (uint(gg) % 32))
	if be != 0 {
		goto e7
	}
	gh = gf
e8:
	gi = 0
	if be != 0 {
		goto e9
	}
	bf = bd
fa:
	bg = int32(uint32(bf) >> 8)
	if bg != 0 {
		goto fb
	}
	gj = gi
fc:
	if bg != 0 {
		goto fd
	}
	bh = bf
fe:
	bi = int32(uint32(bh) >> 4)
	if bi != 0 {
		goto ff
	}
	gk = 0
fg:
	if bi != 0 {
		goto fh
	}
	bj = bh
fi:
	bk = int32(uint32(bj) >> 2)
	if bk != 0 {
		goto fj
	}
	gl = 0
fk:
	if bk != 0 {
		goto fl
	}
	gm = bj
fm:
	if H != 0 {
		goto fn
	}
	gn = gh | base.B2i32(bd != gi) | gj | gk | gl + base.B2i32(1 < uint32(gm))
fo:
	gp = (bc^-1)&32 + gc + gn
	gq = 1
	gr = gd - gq
	if gr != 0 {
		bb = bb + 4
		H = H - gq
		gc = gp
		gd = gr
		ge = bc
		goto e4
	}
	gs = gp
	goto e1
e5:
	bc = ge
	goto e6
e7:
	gh = gg
	goto e8
e9:
	bf = be
	goto fa
fb:
	gj = 8
	goto fc
fd:
	bh = bg
	goto fe
ff:
	gk = 4
	goto fg
fh:
	bj = bi
	goto fi
fj:
	gl = 2
	goto fk
fl:
	gm = bk
	goto fm
fn:
	gn = gf
	goto fo
e2:
	gt = gs
	goto e3
cE:
	bt = 0
	goto q
cF:
	gw = gv
	goto cG
cH:
	bn = bm
	goto cI
cJ:
	gx = 8
	goto cK
cL:
	bp = bo
	goto cM
cN:
	gy = 4
	goto cO
cP:
	br = bq
	goto cQ
cR:
	gz = 2
	goto cS
cT:
	gA = bs
	goto cU
cV:
	gB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 < gB {
		goto fp
	}
	gR = bu
fq:
	if bv != 0 {
		goto fr
	}
	gS = 0
fs:
	bP = gS
	goto r
fp:
	lq = *(*int32)(unsafe.Add(a, uint32(q)))
	bx = lq
	I = bw
	gC = bu
	gD = gB
	gE = bu
ft:
	if I != 0 {
		goto fu
	}
	by = -1
fv:
	gF = 0
	gG = 16
	bz = *(*int32)(unsafe.Add(a, uint32(bx)))
	bA = int32(uint32(bz) >> (uint(gG) % 32))
	if bA != 0 {
		goto fw
	}
	gH = gF
fx:
	gI = 0
	if bA != 0 {
		goto fy
	}
	bB = bz
fz:
	bC = int32(uint32(bB) >> 8)
	if bC != 0 {
		goto fA
	}
	gJ = gI
fB:
	if bC != 0 {
		goto fC
	}
	bD = bB
fD:
	bE = int32(uint32(bD) >> 4)
	if bE != 0 {
		goto fE
	}
	gK = 0
fF:
	if bE != 0 {
		goto fG
	}
	bF = bD
fH:
	bG = int32(uint32(bF) >> 2)
	if bG != 0 {
		goto fI
	}
	gL = 0
fJ:
	if bG != 0 {
		goto fK
	}
	gM = bF
fL:
	if I != 0 {
		goto fM
	}
	gN = gH | base.B2i32(bz != gI) | gJ | gK | gL + base.B2i32(1 < uint32(gM))
fN:
	gO = (by^-1)&32 + gC + gN
	gP = 1
	gQ = gD - gP
	if gQ != 0 {
		bx = bx + 4
		I = I - gP
		gC = gO
		gD = gQ
		gE = by
		goto ft
	}
	gR = gO
	goto fq
fu:
	by = gE
	goto fv
fw:
	gH = gG
	goto fx
fy:
	bB = bA
	goto fz
fA:
	gJ = 8
	goto fB
fC:
	bD = bC
	goto fD
fE:
	gK = 4
	goto fF
fG:
	bF = bE
	goto fH
fI:
	gL = 2
	goto fJ
fK:
	gM = bG
	goto fL
fM:
	gN = gF
	goto fN
fr:
	gS = gR
	goto fs
cW:
	bP = 0
	goto r
cX:
	gV = gU
	goto cY
cZ:
	bJ = bI
	goto c0
c1:
	gW = 8
	goto c2
c3:
	bL = bK
	goto c4
c5:
	gX = 4
	goto c6
c7:
	bN = bM
	goto c8
c9:
	gY = 2
	goto da
db:
	gZ = bO
	goto dc
dd:
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < g0 {
		goto fO
	}
	hg = bQ
fP:
	if bR != 0 {
		goto fQ
	}
	hh = 0
fR:
	cb = hh
	goto s
fO:
	lu = *(*int32)(unsafe.Add(a, uint32(r)))
	bT = lu
	J = bS
	g1 = bQ
	g2 = g0
	g3 = bQ
fS:
	if J != 0 {
		goto fT
	}
	bU = -1
fU:
	g4 = 0
	g5 = 16
	bV = *(*int32)(unsafe.Add(a, uint32(bT)))
	bW = int32(uint32(bV) >> (uint(g5) % 32))
	if bW != 0 {
		goto fV
	}
	g6 = g4
fW:
	g7 = 0
	if bW != 0 {
		goto fX
	}
	bX = bV
fY:
	bY = int32(uint32(bX) >> 8)
	if bY != 0 {
		goto fZ
	}
	g8 = g7
f0:
	if bY != 0 {
		goto f1
	}
	bZ = bX
f2:
	b0 = int32(uint32(bZ) >> 4)
	if b0 != 0 {
		goto f3
	}
	g9 = 0
f4:
	if b0 != 0 {
		goto f5
	}
	b1 = bZ
f6:
	b2 = int32(uint32(b1) >> 2)
	if b2 != 0 {
		goto f7
	}
	ha = 0
f8:
	if b2 != 0 {
		goto f9
	}
	hb = b1
ga:
	if J != 0 {
		goto gb
	}
	hc = g6 | base.B2i32(bV != g7) | g8 | g9 | ha + base.B2i32(1 < uint32(hb))
gc:
	hd = (bU^-1)&32 + g1 + hc
	he = 1
	hf = g2 - he
	if hf != 0 {
		bT = bT + 4
		J = J - he
		g1 = hd
		g2 = hf
		g3 = bU
		goto fS
	}
	hg = hd
	goto fP
fT:
	bU = g3
	goto fU
fV:
	g6 = g5
	goto fW
fX:
	bX = bW
	goto fY
fZ:
	g8 = 8
	goto f0
f1:
	bZ = bY
	goto f2
f3:
	g9 = 4
	goto f4
f5:
	b1 = b0
	goto f6
f7:
	ha = 2
	goto f8
f9:
	hb = b2
	goto ga
gb:
	hc = g4
	goto gc
fQ:
	hh = hg
	goto fR
de:
	cb = 0
	goto s
df:
	hk = hj
	goto dg
dh:
	b5 = b4
	goto di
dj:
	hl = 8
	goto dk
dl:
	b7 = b6
	goto dm
dn:
	hm = 4
	goto do
dp:
	b9 = b8
	goto dq
dr:
	hn = 2
	goto ds
dt:
	ho = ca
	goto du
dv:
	hp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if 0 < hp {
		goto gd
	}
	hF = cc
ge:
	if cd != 0 {
		goto gf
	}
	hG = 0
gg:
	cx = hG
	goto t
gd:
	ly = *(*int32)(unsafe.Add(a, uint32(s)))
	cf = ly
	K = ce
	hq = cc
	hr = hp
	hs = cc
gh:
	if K != 0 {
		goto gi
	}
	cg = -1
gj:
	ht = 0
	hu = 16
	ch = *(*int32)(unsafe.Add(a, uint32(cf)))
	ci = int32(uint32(ch) >> (uint(hu) % 32))
	if ci != 0 {
		goto gk
	}
	hv = ht
gl:
	hw = 0
	if ci != 0 {
		goto gm
	}
	cj = ch
gn:
	ck = int32(uint32(cj) >> 8)
	if ck != 0 {
		goto gp
	}
	hx = hw
gq:
	if ck != 0 {
		goto gr
	}
	cl = cj
gs:
	cm = int32(uint32(cl) >> 4)
	if cm != 0 {
		goto gt
	}
	hy = 0
gu:
	if cm != 0 {
		goto gv
	}
	cn = cl
gw:
	co = int32(uint32(cn) >> 2)
	if co != 0 {
		goto gx
	}
	hz = 0
gy:
	if co != 0 {
		goto gz
	}
	hA = cn
gA:
	if K != 0 {
		goto gB
	}
	hB = hv | base.B2i32(ch != hw) | hx | hy | hz + base.B2i32(1 < uint32(hA))
gC:
	hC = (cg^-1)&32 + hq + hB
	hD = 1
	hE = hr - hD
	if hE != 0 {
		cf = cf + 4
		K = K - hD
		hq = hC
		hr = hE
		hs = cg
		goto gh
	}
	hF = hC
	goto ge
gi:
	cg = hs
	goto gj
gk:
	hv = hu
	goto gl
gm:
	cj = ci
	goto gn
gp:
	hx = 8
	goto gq
gr:
	cl = ck
	goto gs
gt:
	hy = 4
	goto gu
gv:
	cn = cm
	goto gw
gx:
	hz = 2
	goto gy
gz:
	hA = co
	goto gA
gB:
	hB = ht
	goto gC
gf:
	hG = hF
	goto gg
dw:
	cx = 0
	goto t
dx:
	hJ = hI
	goto dy
dz:
	cr = cq
	goto dA
dB:
	hK = 8
	goto dC
dD:
	ct = cs
	goto dE
dF:
	hL = 4
	goto dG
dH:
	cv = cu
	goto dI
dJ:
	hM = 2
	goto dK
dL:
	hN = cw
	goto dM
w:
	lH = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	*(*int32)(unsafe.Add(a, uint32(hP))) = lH
	goto x
y:
	lI = *(*int32)(unsafe.Add(a, uint32(cy)+68))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = lI
	goto z
A:
	hR = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 0 < hR {
		goto gD
	}
	h7 = cz
gE:
	if cA != 0 {
		goto gF
	}
	h8 = 0
gG:
	d = h8
	goto f
gD:
	lK = *(*int32)(unsafe.Add(a, uint32(u)))
	cC = lK
	N = cB
	hS = cz
	hT = hR
	hU = cz
gH:
	if N != 0 {
		goto gI
	}
	cD = -1
gJ:
	hV = 0
	hW = 16
	cE = *(*int32)(unsafe.Add(a, uint32(cC)))
	cF = int32(uint32(cE) >> (uint(hW) % 32))
	if cF != 0 {
		goto gK
	}
	hX = hV
gL:
	hY = 0
	if cF != 0 {
		goto gM
	}
	cG = cE
gN:
	cH = int32(uint32(cG) >> 8)
	if cH != 0 {
		goto gO
	}
	hZ = hY
gP:
	if cH != 0 {
		goto gQ
	}
	cI = cG
gR:
	cJ = int32(uint32(cI) >> 4)
	if cJ != 0 {
		goto gS
	}
	h0 = 0
gT:
	if cJ != 0 {
		goto gU
	}
	cK = cI
gV:
	cL = int32(uint32(cK) >> 2)
	if cL != 0 {
		goto gW
	}
	h1 = 0
gX:
	if cL != 0 {
		goto gY
	}
	h2 = cK
gZ:
	if N != 0 {
		goto g0
	}
	h3 = hX | base.B2i32(cE != hY) | hZ | h0 | h1 + base.B2i32(1 < uint32(h2))
g1:
	h4 = (cD^-1)&32 + hS + h3
	h5 = 1
	h6 = hT - h5
	if h6 != 0 {
		cC = cC + 4
		N = N - h5
		hS = h4
		hT = h6
		hU = cD
		goto gH
	}
	h7 = h4
	goto gE
gI:
	cD = hU
	goto gJ
gK:
	hX = hW
	goto gL
gM:
	cG = cF
	goto gN
gO:
	hZ = 8
	goto gP
gQ:
	cI = cH
	goto gR
gS:
	h0 = 4
	goto gT
gU:
	cK = cJ
	goto gV
gW:
	h1 = 2
	goto gX
gY:
	h2 = cL
	goto gZ
g0:
	h3 = hV
	goto g1
gF:
	h8 = h7
	goto gG
B:
	d = 0
	goto f
C:
	ib = ia
	goto D
E:
	cO = cN
	goto F
G:
	ic = 8
	goto H
I:
	cQ = cP
	goto J
K:
	id = 4
	goto L
M:
	cS = cR
	goto N
O:
	ie = 2
	goto P
Q:
	ig = cT
	goto R
S:
	ih = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 0 < ih {
		goto g2
	}
	ix = cU
g3:
	if cV != 0 {
		goto g4
	}
	iy = 0
g5:
	df = iy
	goto g
g2:
	lN = *(*int32)(unsafe.Add(a, uint32(v)))
	cX = lN
	O = cW
	ii = cU
	ij = ih
	ik = cU
g6:
	if O != 0 {
		goto g7
	}
	cY = -1
g8:
	il = 0
	im = 16
	cZ = *(*int32)(unsafe.Add(a, uint32(cX)))
	c0 = int32(uint32(cZ) >> (uint(im) % 32))
	if c0 != 0 {
		goto g9
	}
	in = il
ha:
	io = 0
	if c0 != 0 {
		goto hb
	}
	c1 = cZ
hc:
	c2 = int32(uint32(c1) >> 8)
	if c2 != 0 {
		goto hd
	}
	ip = io
he:
	if c2 != 0 {
		goto hf
	}
	c3 = c1
hg:
	c4 = int32(uint32(c3) >> 4)
	if c4 != 0 {
		goto hh
	}
	iq = 0
hi:
	if c4 != 0 {
		goto hj
	}
	c5 = c3
hk:
	c6 = int32(uint32(c5) >> 2)
	if c6 != 0 {
		goto hl
	}
	ir = 0
hm:
	if c6 != 0 {
		goto hn
	}
	is = c5
ho:
	if O != 0 {
		goto hp
	}
	it = in | base.B2i32(cZ != io) | ip | iq | ir + base.B2i32(1 < uint32(is))
hq:
	iu = (cY^-1)&32 + ii + it
	iv = 1
	iw = ij - iv
	if iw != 0 {
		cX = cX + 4
		O = O - iv
		ii = iu
		ij = iw
		ik = cY
		goto g6
	}
	ix = iu
	goto g3
g7:
	cY = ik
	goto g8
g9:
	in = im
	goto ha
hb:
	c1 = c0
	goto hc
hd:
	ip = 8
	goto he
hf:
	c3 = c2
	goto hg
hh:
	iq = 4
	goto hi
hj:
	c5 = c4
	goto hk
hl:
	ir = 2
	goto hm
hn:
	is = c6
	goto ho
hp:
	it = il
	goto hq
g4:
	iy = ix
	goto g5
T:
	df = 0
	goto g
U:
	iB = iA
	goto V
W:
	c9 = c8
	goto X
Y:
	iC = 8
	goto Z
aa:
	db = da
	goto ab
ac:
	iD = 4
	goto ad
ae:
	dd = dc
	goto af
ag:
	iE = 2
	goto ah
ai:
	iF = de
	goto aj
ak:
	iG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 0 < iG {
		goto hr
	}
	iW = dg
hs:
	if dh != 0 {
		goto ht
	}
	iX = 0
hu:
	dB = iX
	goto h
hr:
	lQ = *(*int32)(unsafe.Add(a, uint32(w)))
	dj = lQ
	P = di
	iH = dg
	iI = iG
	iJ = dg
hv:
	if P != 0 {
		goto hw
	}
	dk = -1
hx:
	iK = 0
	iL = 16
	dl = *(*int32)(unsafe.Add(a, uint32(dj)))
	dm = int32(uint32(dl) >> (uint(iL) % 32))
	if dm != 0 {
		goto hy
	}
	iM = iK
hz:
	iN = 0
	if dm != 0 {
		goto hA
	}
	dn = dl
hB:
	do = int32(uint32(dn) >> 8)
	if do != 0 {
		goto hC
	}
	iO = iN
hD:
	if do != 0 {
		goto hE
	}
	dp = dn
hF:
	dq = int32(uint32(dp) >> 4)
	if dq != 0 {
		goto hG
	}
	iP = 0
hH:
	if dq != 0 {
		goto hI
	}
	dr = dp
hJ:
	ds = int32(uint32(dr) >> 2)
	if ds != 0 {
		goto hK
	}
	iQ = 0
hL:
	if ds != 0 {
		goto hM
	}
	iR = dr
hN:
	if P != 0 {
		goto hO
	}
	iS = iM | base.B2i32(dl != iN) | iO | iP | iQ + base.B2i32(1 < uint32(iR))
hP:
	iT = (dk^-1)&32 + iH + iS
	iU = 1
	iV = iI - iU
	if iV != 0 {
		dj = dj + 4
		P = P - iU
		iH = iT
		iI = iV
		iJ = dk
		goto hv
	}
	iW = iT
	goto hs
hw:
	dk = iJ
	goto hx
hy:
	iM = iL
	goto hz
hA:
	dn = dm
	goto hB
hC:
	iO = 8
	goto hD
hE:
	dp = do
	goto hF
hG:
	iP = 4
	goto hH
hI:
	dr = dq
	goto hJ
hK:
	iQ = 2
	goto hL
hM:
	iR = ds
	goto hN
hO:
	iS = iK
	goto hP
ht:
	iX = iW
	goto hu
al:
	dB = 0
	goto h
am:
	i0 = iZ
	goto an
ao:
	dv = du
	goto ap
aq:
	i1 = 8
	goto ar
as:
	dx = dw
	goto at
au:
	i2 = 4
	goto av
aw:
	dz = dy
	goto ax
ay:
	i3 = 2
	goto az
aA:
	i4 = dA
	goto aB
aC:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dC = 0
	dD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dE = dD - 1
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if lS&4 != 0 {
		goto hQ
	}
	if dD == 0 {
		goto hR
	}
	lU = *(*int32)(unsafe.Add(a, uint32(x)))
	dP = *(*int32)(unsafe.Add(a, uint32(lU+dE<<2)))
	jn = 0
	jo = 16
	dQ = int32(uint32(dP) >> (uint(jo) % 32))
	if dQ != 0 {
		goto hS
	}
	jp = jn
hT:
	if dQ != 0 {
		goto hU
	}
	dR = dP
hV:
	dS = int32(uint32(dR) >> 8)
	if dS != 0 {
		goto hW
	}
	jq = 0
hX:
	if dS != 0 {
		goto hY
	}
	dT = dR
hZ:
	dU = int32(uint32(dT) >> 4)
	if dU != 0 {
		goto h0
	}
	jr = 0
h1:
	if dU != 0 {
		goto h2
	}
	dV = dT
h3:
	dW = int32(uint32(dV) >> 2)
	if dW != 0 {
		goto h4
	}
	js = 0
h5:
	if dW != 0 {
		goto h6
	}
	jt = dV
h7:
	dX = dE<<5 | base.B2i32(dP != jn) | jp | jq | jr | js + base.B2i32(1 < uint32(jt))
u:
	if d < dX {
		goto d
	}
	if d == 0 {
		e = L
		goto b
	}
	ju = 3
	ek = int32(uint32(d)>>(uint(ju)%32))*ju + 44
	el = d
	em = 8704
	en = 827544388
	z = 0
	goto e
hQ:
	i5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 0 < i5 {
		goto h8
	}
	jl = dC
h9:
	if dD != 0 {
		goto ia
	}
	jm = 0
ib:
	dX = jm
	goto u
h8:
	lT = *(*int32)(unsafe.Add(a, uint32(x)))
	dF = lT
	Q = dE
	i6 = dC
	i7 = i5
	i8 = dC
ic:
	if Q != 0 {
		goto id
	}
	dG = -1
ie:
	i9 = 0
	ja = 16
	dH = *(*int32)(unsafe.Add(a, uint32(dF)))
	dI = int32(uint32(dH) >> (uint(ja) % 32))
	if dI != 0 {
		goto ig
	}
	jb = i9
ih:
	jc = 0
	if dI != 0 {
		goto ii
	}
	dJ = dH
ij:
	dK = int32(uint32(dJ) >> 8)
	if dK != 0 {
		goto ik
	}
	jd = jc
il:
	if dK != 0 {
		goto im
	}
	dL = dJ
in:
	dM = int32(uint32(dL) >> 4)
	if dM != 0 {
		goto io
	}
	je = 0
ip:
	if dM != 0 {
		goto iq
	}
	dN = dL
ir:
	dO = int32(uint32(dN) >> 2)
	if dO != 0 {
		goto is
	}
	jf = 0
it:
	if dO != 0 {
		goto iu
	}
	jg = dN
iv:
	if Q != 0 {
		goto iw
	}
	jh = jb | base.B2i32(dH != jc) | jd | je | jf + base.B2i32(1 < uint32(jg))
ix:
	ji = (dG^-1)&32 + i6 + jh
	jj = 1
	jk = i7 - jj
	if jk != 0 {
		dF = dF + 4
		Q = Q - jj
		i6 = ji
		i7 = jk
		i8 = dG
		goto ic
	}
	jl = ji
	goto h9
id:
	dG = i8
	goto ie
ig:
	jb = ja
	goto ih
ii:
	dJ = dI
	goto ij
ik:
	jd = 8
	goto il
im:
	dL = dK
	goto in
io:
	je = 4
	goto ip
iq:
	dN = dM
	goto ir
is:
	jf = 2
	goto it
iu:
	jg = dO
	goto iv
iw:
	jh = i9
	goto ix
ia:
	jm = jl
	goto ib
hR:
	dX = 0
	goto u
hS:
	jp = jo
	goto hT
hU:
	dR = dQ
	goto hV
hW:
	jq = 8
	goto hX
hY:
	dT = dS
	goto hZ
h0:
	jr = 4
	goto h1
h2:
	dV = dU
	goto h3
h4:
	js = 2
	goto h5
h6:
	jt = dW
	goto h7
aD:
	jv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 0 < jv {
		goto iy
	}
	jL = dY
iz:
	if dZ != 0 {
		goto iA
	}
	jM = 0
iB:
	ej = jM
	goto i
iy:
	lW = *(*int32)(unsafe.Add(a, uint32(y)))
	d1 = lW
	R = d0
	jw = dY
	jx = jv
	jy = dY
iC:
	if R != 0 {
		goto iD
	}
	d2 = -1
iE:
	jz = 0
	jA = 16
	d3 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d4 = int32(uint32(d3) >> (uint(jA) % 32))
	if d4 != 0 {
		goto iF
	}
	jB = jz
iG:
	jC = 0
	if d4 != 0 {
		goto iH
	}
	d5 = d3
iI:
	d6 = int32(uint32(d5) >> 8)
	if d6 != 0 {
		goto iJ
	}
	jD = jC
iK:
	if d6 != 0 {
		goto iL
	}
	d7 = d5
iM:
	d8 = int32(uint32(d7) >> 4)
	if d8 != 0 {
		goto iN
	}
	jE = 0
iO:
	if d8 != 0 {
		goto iP
	}
	d9 = d7
iQ:
	ea = int32(uint32(d9) >> 2)
	if ea != 0 {
		goto iR
	}
	jF = 0
iS:
	if ea != 0 {
		goto iT
	}
	jG = d9
iU:
	if R != 0 {
		goto iV
	}
	jH = jB | base.B2i32(d3 != jC) | jD | jE | jF + base.B2i32(1 < uint32(jG))
iW:
	jI = (d2^-1)&32 + jw + jH
	jJ = 1
	jK = jx - jJ
	if jK != 0 {
		d1 = d1 + 4
		R = R - jJ
		jw = jI
		jx = jK
		jy = d2
		goto iC
	}
	jL = jI
	goto iz
iD:
	d2 = jy
	goto iE
iF:
	jB = jA
	goto iG
iH:
	d5 = d4
	goto iI
iJ:
	jD = 8
	goto iK
iL:
	d7 = d6
	goto iM
iN:
	jE = 4
	goto iO
iP:
	d9 = d8
	goto iQ
iR:
	jF = 2
	goto iS
iT:
	jG = ea
	goto iU
iV:
	jH = jz
	goto iW
iA:
	jM = jL
	goto iB
aE:
	ej = 0
	goto i
aF:
	jP = jO
	goto aG
aH:
	ed = ec
	goto aI
aJ:
	jQ = 8
	goto aK
aL:
	ef = ee
	goto aM
aN:
	jR = 4
	goto aO
aP:
	eh = eg
	goto aQ
aR:
	jS = 2
	goto aS
aT:
	jT = ei
	goto aU
aW:
	ep = Fn15905(m, A, 8977702, 592)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if ep != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = ep
		h = ep
		goto aX
	}
	e = -1
	goto b
aY:
	j0 = 7
	goto aZ
a0:
	f = Fn15586(m, l1)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l9 = Fn14403(m, l8)
	a = m.M
	B = base.I32_div_s(l9+7, int32(8))
	ma = *(*int32)(unsafe.Add(a, uint32(f)+16))
	mb = Fn14403(m, ma)
	a = m.M
	j1 = b + 28
	j2 = b + 20
	j3 = b + 24
	if j1 != 0 {
		goto iX
	}
iY:
	if j2 != 0 {
		goto iZ
	}
i0:
	if j3 != 0 {
		goto i1
	}
i2:
	mf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j4 = 1
	mg = Fn14419(m, mf, eq, 4, j4, j4)
	a = m.M
	mh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	j5 = h + 20
	if B < 0 {
		goto i3
	}
	j6 = 1
	mi = Fn14419(m, mh, j5, B, j6, j6)
	a = m.M
i3:
	if z == 0 {
		goto l
	}
	j7 = b + 16
	j8 = b + 12
	if j7 != 0 {
		goto i4
	}
i5:
	if j8 != 0 {
		goto i6
	}
i7:
	j9 = b + 4
	ka = b + 8
	if j9 != 0 {
		goto i8
	}
i9:
	if b != 0 {
		goto ja
	}
jb:
	if ka != 0 {
		goto jc
	}
jd:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kb = j5 + B
	c = (mb + 15) >> 4
	if c < 0 {
		goto je
	}
	kc = 1
	mp = Fn14419(m, mo, kb, c, kc, kc)
	a = m.M
je:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kd = c + kb
	if c < 0 {
		goto jf
	}
	ke = 1
	mr = Fn14419(m, mq, kd, c, ke, ke)
	a = m.M
jf:
	ms = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kf = c + kd
	if c < 0 {
		goto jg
	}
	kg = 1
	mt = Fn14419(m, ms, kf, c, kg, kg)
	a = m.M
jg:
	mu = *(*int32)(unsafe.Add(a, uint32(b)))
	kh = c + kf
	if c < 0 {
		goto jh
	}
	ki = 1
	mv = Fn14419(m, mu, kh, c, ki, ki)
	a = m.M
jh:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kj = c + kh
	if c < 0 {
		goto ji
	}
	kk = 1
	mx = Fn14419(m, mw, kj, c, kk, kk)
	a = m.M
ji:
	my = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B < 0 {
		goto jj
	}
	kl = 1
	mz = Fn14419(m, my, c+kj, B, kl, kl)
	a = m.M
jj:
	goto l
iX:
	mc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(j1))) = mc
	goto iY
iZ:
	md = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(j2))) = md
	goto i0
i1:
	me = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(j3))) = me
	goto i2
i4:
	mj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(j7))) = mj
	goto i5
i6:
	mk = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(j8))) = mk
	goto i7
i8:
	ml = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(j9))) = ml
	goto i9
ja:
	mm = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(b))) = mm
	goto jb
jc:
	mn = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(ka))) = mn
	goto jd
a1:
	mB = *(*int32)(unsafe.Add(a, uint32(er)+64))
	*(*int32)(unsafe.Add(a, uint32(km))) = mB
	goto a2
a3:
	mC = *(*int32)(unsafe.Add(a, uint32(er)+68))
	*(*int32)(unsafe.Add(a, uint32(kn))) = mC
	goto a4
a5:
	ko = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 0 < ko {
		goto jk
	}
	kE = es
jl:
	if et != 0 {
		goto jm
	}
	kF = 0
jn:
	eN = kF
	goto j
jk:
	mE = *(*int32)(unsafe.Add(a, uint32(D)))
	ev = mE
	S = eu
	kp = es
	kq = ko
	kr = es
jo:
	if S != 0 {
		goto jp
	}
	ew = -1
jq:
	ks = 0
	kt = 16
	ex = *(*int32)(unsafe.Add(a, uint32(ev)))
	ey = int32(uint32(ex) >> (uint(kt) % 32))
	if ey != 0 {
		goto jr
	}
	ku = ks
js:
	kv = 0
	if ey != 0 {
		goto jt
	}
	ez = ex
ju:
	eA = int32(uint32(ez) >> 8)
	if eA != 0 {
		goto jv
	}
	kw = kv
jw:
	if eA != 0 {
		goto jx
	}
	eB = ez
jy:
	eC = int32(uint32(eB) >> 4)
	if eC != 0 {
		goto jz
	}
	kx = 0
jA:
	if eC != 0 {
		goto jB
	}
	eD = eB
jC:
	eE = int32(uint32(eD) >> 2)
	if eE != 0 {
		goto jD
	}
	ky = 0
jE:
	if eE != 0 {
		goto jF
	}
	kz = eD
jG:
	if S != 0 {
		goto jH
	}
	kA = ku | base.B2i32(ex != kv) | kw | kx | ky + base.B2i32(1 < uint32(kz))
jI:
	kB = (ew^-1)&32 + kp + kA
	kC = 1
	kD = kq - kC
	if kD != 0 {
		ev = ev + 4
		S = S - kC
		kp = kB
		kq = kD
		kr = ew
		goto jo
	}
	kE = kB
	goto jl
jp:
	ew = kr
	goto jq
jr:
	ku = kt
	goto js
jt:
	ez = ey
	goto ju
jv:
	kw = 8
	goto jw
jx:
	eB = eA
	goto jy
jz:
	kx = 4
	goto jA
jB:
	eD = eC
	goto jC
jD:
	ky = 2
	goto jE
jF:
	kz = eE
	goto jG
jH:
	kA = ks
	goto jI
jm:
	kF = kE
	goto jn
a6:
	eN = 0
	goto j
a7:
	kI = kH
	goto a8
a9:
	eH = eG
	goto ba
bb:
	kJ = 8
	goto bc
bd:
	eJ = eI
	goto be
bf:
	kK = 4
	goto bg
bh:
	eL = eK
	goto bi
bj:
	kL = 2
	goto bk
bl:
	kM = eM
	goto bm
bp:
	kT = b + 12
	goto bq
br:
	T = 20
	goto bs
	goto k
}
func Fn18666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aM, aN, aO, aP, aQ, S, aR, aS, aT, aU, T, aV, r, aW, y int32
	var E, s, F, o, aX, e, aY, U, V, n, aZ, G, W, z, f, a0 int32
	var b, a1, d, a2, X, a3, q, A, c, a4, Y, t, Z, a5, a6, aa int32
	var a7, a8, B, ab, ac, H, a9, ba, u, ad, v, ae, bb, bc, af, bd int32
	var be, C, ag, ah, bf, bg, p, bh, bi, ai, aj, ak, al, am, I, w int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, J, an, x, ao int32
	var bv, bw, ap, bx, by, K, L, bz, bA, N, O, D, aq, ar, P, as int32
	var at, bB, au, bC, av, bD, bE, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, bF, bG, bH, aG, bI, bJ, Q, R, bK, bL, aH, bM, g, h, i int32
	var j, k, bN, bO, bP, bQ, bR, aI int32
	var aJ, aK, aL int64
	l = 0
	aM = Fn18667(m, l0, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto g
	}
	aI = l
h:
	return aI
a:
	return 0
g:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aO == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aS == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = Fn15082(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if o == 0 {
		goto k
	}
	e = Fn15177(m, r)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = 218
	V = 71
	n = Fn15178(m, r)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if n <= 0 {
		Q = U
		R = V
		goto c
	}
	if e <= 0 {
		Q = U
		R = V
		goto c
	}
	G = e + y - 1
	W = base.I32_rem_u_s(G, e)
	z = G - W
	f = Fn15905(m, e, 8985924, 76)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	b = Fn15905(m, n, 8985924, 77)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = Fn15905(m, e+1, 8985924, 78)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if s != 0 {
		goto l
	}
	q = l
m:
	A = q + z
	c = Fn15905(m, A, 8985924, 85)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if f == 0 {
		g = b
		h = c
		i = d
		j = f
		k = l
		goto b
	}
	if b == 0 {
		g = b
		h = c
		i = d
		j = f
		k = l
		goto b
	}
	if d == 0 {
		g = b
		h = c
		i = d
		j = f
		k = l
		goto b
	}
	if c == 0 {
		g = b
		h = c
		i = d
		j = f
		k = l
		goto b
	}
	if e != 0 {
		goto n
	}
o:
	if G == W {
		u = c
		goto d
	}
	Y = 0
	if z != 1 {
		goto p
	}
	ac = Y
	H = c
q:
	a9 = base.I32_rem_u_s(ac, y)
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(E+a9))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ba)
	u = H + 1
d:
	if q == 0 {
		goto e
	}
	ad = 0
	if q != 1 {
		goto r
	}
	ag = ad
	ah = u
s:
	bf = base.I32_rem_u_s(ag, s)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(F+bf))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bg)
e:
	p = 0
	bh = Fn15089(m, o, r)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		g = b
		h = c
		i = d
		j = f
		k = p
		goto b
	}
	ai = 2
	aj = 1
	ak = e & aj
	al = e & 2147483646
	am = e - aj
	I = l1
	w = l2
t:
	bj = Fn15090(m, o, f, e)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		g = b
		h = c
		i = d
		j = f
		k = p
		goto b
	}
	bl = Fn15090(m, o, c, A)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		g = b
		h = c
		i = d
		j = f
		k = p
		goto b
	}
	bn = Fn15092(m, o, b, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		g = b
		h = c
		i = d
		j = f
		k = p
		goto b
	}
	if uint64(aJ) < 2 {
		goto f
	}
	aK = aJ - 1
u:
	bp = Fn15089(m, o, r)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		g = b
		h = c
		i = d
		j = f
		k = p
		goto b
	}
	br = Fn15090(m, o, b, n)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		g = b
		h = c
		i = d
		j = f
		k = p
		goto b
	}
	bt = Fn15092(m, o, b, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto v
	}
	g = b
	h = c
	i = d
	j = f
	k = p
b:
	Fn15908(m, g, 8985924, 131)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn15908(m, i, 8985924, 132)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn15908(m, j, 8985924, 133)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn15908(m, h, 8985924, 134)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15083(m, o)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aI = k
	goto h
i:
	Fn15026(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn15027(m, 8985924, 230, 8779034)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	S = 0
	Fn15028(m, 57, 130, S, S)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	return 0
j:
	Fn15026(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15027(m, 8985924, 235, 8779034)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	T = 0
	Fn15028(m, 57, 131, T, T)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	return 0
c:
	Fn15026(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn15027(m, 8985924, R, 8778947)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	aH = 0
	Fn15028(m, 57, Q, aH, aH)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = l
	h = l
	i = l
	j = l
	k = l
	goto b
k:
	Q = 524294
	R = 65
	goto c
l:
	X = s + e - 1
	a3 = base.I32_rem_u_s(X, e)
	q = X - a3
	goto m
n:
	base.MemoryFill(m, f, aW, e)
	goto o
p:
	t = Y
w:
	Z = t + c
	a5 = base.I32_rem_u_s(t, y)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(E+a5))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(a6)
	aa = 1
	a7 = base.I32_rem_u_s(t+aa, y)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(E+a7))))
	*(*uint8)(unsafe.Add(a, uint32(Z+aa))) = uint8(a8)
	B = t + 2
	if z&-2 != B {
		t = B
		goto w
	}
	ab = B + c
	if z&1 == 0 {
		u = ab
		goto d
	}
	ac = B
	H = ab
	goto q
r:
	v = ad
x:
	ae = v + u
	bb = base.I32_rem_u_s(v, s)
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(F+bb))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bc)
	af = 1
	bd = base.I32_rem_u_s(v+af, s)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F+bd))))
	*(*uint8)(unsafe.Add(a, uint32(ae+af))) = uint8(be)
	C = v + 2
	if q&-2 != C {
		v = C
		goto x
	}
	if q&1 == 0 {
		goto e
	}
	ag = C
	ah = C + u
	goto s
y:
	g = b
	h = c
	i = d
	j = f
	k = p
	goto b
f:
	if uint32(w) < uint32(n) {
		goto z
	}
	J = n
A:
	if J != 0 {
		goto B
	}
C:
	if uint32(w) <= uint32(n) {
		goto D
	}
	an = 0
	if am != 0 {
		goto E
	}
	L = an
F:
	bz = base.I32_rem_u_s(L, n)
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b+bz))))
	*(*uint8)(unsafe.Add(a, uint32(L+d))) = uint8(bA)
G:
	if A != 0 {
		goto H
	}
I:
	bI = Fn15089(m, o, r)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		I = I + n
		w = w - n
		goto t
	}
	goto y
v:
	aL = aK - 1
	if aL == 0 {
		goto f
	}
	aK = aL
	goto u
z:
	J = w
	goto A
B:
	base.MemoryCopy(m, I, b, J)
	goto C
D:
	g = b
	h = c
	i = d
	j = f
	k = 1
	goto b
E:
	x = an
J:
	ao = x + d
	bv = base.I32_rem_u_s(x, n)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b+bv))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bw)
	ap = 1
	bx = base.I32_rem_u_s(x+ap, n)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b+bx))))
	*(*uint8)(unsafe.Add(a, uint32(ao+ap))) = uint8(by)
	K = x + 2
	if al != K {
		x = K
		goto J
	}
	if ak == 0 {
		goto G
	}
	L = K
	goto F
H:
	N = c - ai
	O = 0
K:
	if am == 0 {
		goto L
	}
	D = e
	aq = 1
	ar = al
M:
	P = D + N
	as = 1
	at = P + as
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	au = D + (d - ai)
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(au+as))))
	av = aq + bB + bC
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(av)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aw = 8
	ax = bD + (bE + int32(uint32(av&65280)>>(uint(aw)%32)))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ax)
	ay = int32(uint32(ax) >> (uint(aw) % 32))
	az = 2
	aA = D - az
	aB = ar - az
	if aB != 0 {
		D = aA
		aq = ay
		ar = aB
		goto M
	}
	if ak == 0 {
		goto N
	}
	aC = aA
	aD = ay
O:
	aE = aC - 1
	aF = aE + (O + c)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+d))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	bH = bF + (aD + bG)
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bH)
N:
	aG = e + O
	if uint32(aG) < uint32(A) {
		N = N + e
		O = aG
		goto K
	}
	goto I
L:
	aC = e
	aD = 1
	goto O
}
func Fn19694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, i, d, c, Q, e, R, f, S, g, h, T, U, V, j, W int32
	var X, Y, Z, k, aa, ab, ac, ad, l, ae, af, ag, ah, n, ai, aj int32
	var ak, al, o, am, an, ao, ap, p, aq, ar, as, at, q, au, av, aw int32
	var ax, r, ay, az, aA, aB, s, aC, aD, aE, aF, t, aG, aH, aI, aJ int32
	var u, aK, aL, aM, aN, v, aO, aP, aQ, aR, w, aS, aT, aU, aV, x int32
	var aW, aX, aY, aZ, y, a0, a1, a2, a3, a4, a5 int32
	b = l1 + 72
	z = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = O ^ P
	d = 14
	c = 1020
	Q = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(d)%32))&c)+1024))
	e = 22
	R = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(e)%32))&c)))
	f = 6
	S = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(f)%32))&c)+2048))
	g = 255
	h = 2
	T = *(*int32)(unsafe.Add(a, uint32(b+i&g<<(uint(h)%32))+3072))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Q + R ^ S + T ^ (U ^ V)
	W = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(d)%32))&c)+1024))
	X = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(e)%32))&c)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(f)%32))&c)+2048))
	Z = *(*int32)(unsafe.Add(a, uint32(b+j&g<<(uint(h)%32))+3072))
	k = N ^ (W + X ^ Y + Z) ^ i
	aa = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(d)%32))&c)+1024))
	ab = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(e)%32))&c)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(f)%32))&c)+2048))
	ad = *(*int32)(unsafe.Add(a, uint32(b+k&g<<(uint(h)%32))+3072))
	l = L ^ (aa + ab ^ ac + ad) ^ j
	ae = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(d)%32))&c)+1024))
	af = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(e)%32))&c)))
	ag = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(f)%32))&c)+2048))
	ah = *(*int32)(unsafe.Add(a, uint32(b+l&g<<(uint(h)%32))+3072))
	n = K ^ (ae + af ^ ag + ah) ^ k
	ai = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(d)%32))&c)+1024))
	aj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(e)%32))&c)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(f)%32))&c)+2048))
	al = *(*int32)(unsafe.Add(a, uint32(b+n&g<<(uint(h)%32))+3072))
	o = J ^ (ai + aj ^ ak + al) ^ l
	am = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(d)%32))&c)+1024))
	an = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(e)%32))&c)))
	ao = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(f)%32))&c)+2048))
	ap = *(*int32)(unsafe.Add(a, uint32(b+o&g<<(uint(h)%32))+3072))
	p = I ^ (am + an ^ ao + ap) ^ n
	aq = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(d)%32))&c)+1024))
	ar = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(e)%32))&c)))
	as = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(f)%32))&c)+2048))
	at = *(*int32)(unsafe.Add(a, uint32(b+p&g<<(uint(h)%32))+3072))
	q = H ^ (aq + ar ^ as + at) ^ o
	au = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(d)%32))&c)+1024))
	av = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(e)%32))&c)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(f)%32))&c)+2048))
	ax = *(*int32)(unsafe.Add(a, uint32(b+q&g<<(uint(h)%32))+3072))
	r = G ^ (au + av ^ aw + ax) ^ p
	ay = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(d)%32))&c)+1024))
	az = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(e)%32))&c)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(f)%32))&c)+2048))
	aB = *(*int32)(unsafe.Add(a, uint32(b+r&g<<(uint(h)%32))+3072))
	s = F ^ (ay + az ^ aA + aB) ^ q
	aC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(d)%32))&c)+1024))
	aD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(e)%32))&c)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(f)%32))&c)+2048))
	aF = *(*int32)(unsafe.Add(a, uint32(b+s&g<<(uint(h)%32))+3072))
	t = E ^ (aC + aD ^ aE + aF) ^ r
	aG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(d)%32))&c)+1024))
	aH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(e)%32))&c)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(f)%32))&c)+2048))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+t&g<<(uint(h)%32))+3072))
	u = D ^ (aG + aH ^ aI + aJ) ^ s
	aK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(d)%32))&c)+1024))
	aL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(e)%32))&c)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(f)%32))&c)+2048))
	aN = *(*int32)(unsafe.Add(a, uint32(b+u&g<<(uint(h)%32))+3072))
	v = C ^ (aK + aL ^ aM + aN) ^ t
	aO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(d)%32))&c)+1024))
	aP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(e)%32))&c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(f)%32))&c)+2048))
	aR = *(*int32)(unsafe.Add(a, uint32(b+v&g<<(uint(h)%32))+3072))
	w = B ^ (aO + aP ^ aQ + aR) ^ u
	aS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(d)%32))&c)+1024))
	aT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(e)%32))&c)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(f)%32))&c)+2048))
	aV = *(*int32)(unsafe.Add(a, uint32(b+w&g<<(uint(h)%32))+3072))
	x = A ^ (aS + aT ^ aU + aV) ^ v
	aW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(d)%32))&c)+1024))
	aX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(e)%32))&c)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(f)%32))&c)+2048))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+x&g<<(uint(h)%32))+3072))
	y = z ^ (aW + aX ^ aY + aZ) ^ w
	a0 = *(*int32)(unsafe.Add(a, uint32(b+y&g<<(uint(h)%32))+3072))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(f)%32))&c)+2048))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(d)%32))&c)+1024))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(e)%32))&c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 ^ y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4 ^ (a0 + (a1 ^ (a3 + a2))) ^ x
	return
}
func Fn19695(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, i, d, c, Q, e, R, f, S, g, h, T, U, V, j, W int32
	var X, Y, Z, k, aa, ab, ac, ad, l, ae, af, ag, ah, n, ai, aj int32
	var ak, al, o, am, an, ao, ap, p, aq, ar, as, at, q, au, av, aw int32
	var ax, r, ay, az, aA, aB, s, aC, aD, aE, aF, t, aG, aH, aI, aJ int32
	var u, aK, aL, aM, aN, v, aO, aP, aQ, aR, w, aS, aT, aU, aV, x int32
	var aW, aX, aY, aZ, y, a0, a1, a2, a3, a4, a5 int32
	b = l1 + 72
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = O ^ P
	d = 14
	c = 1020
	Q = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(d)%32))&c)+1024))
	e = 22
	R = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(e)%32))&c)))
	f = 6
	S = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>(uint(f)%32))&c)+2048))
	g = 255
	h = 2
	T = *(*int32)(unsafe.Add(a, uint32(b+i&g<<(uint(h)%32))+3072))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Q + R ^ S + T ^ (U ^ V)
	W = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(d)%32))&c)+1024))
	X = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(e)%32))&c)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>(uint(f)%32))&c)+2048))
	Z = *(*int32)(unsafe.Add(a, uint32(b+j&g<<(uint(h)%32))+3072))
	k = N ^ (W + X ^ Y + Z) ^ i
	aa = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(d)%32))&c)+1024))
	ab = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(e)%32))&c)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(k)>>(uint(f)%32))&c)+2048))
	ad = *(*int32)(unsafe.Add(a, uint32(b+k&g<<(uint(h)%32))+3072))
	l = L ^ (aa + ab ^ ac + ad) ^ j
	ae = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(d)%32))&c)+1024))
	af = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(e)%32))&c)))
	ag = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>(uint(f)%32))&c)+2048))
	ah = *(*int32)(unsafe.Add(a, uint32(b+l&g<<(uint(h)%32))+3072))
	n = K ^ (ae + af ^ ag + ah) ^ k
	ai = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(d)%32))&c)+1024))
	aj = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(e)%32))&c)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(n)>>(uint(f)%32))&c)+2048))
	al = *(*int32)(unsafe.Add(a, uint32(b+n&g<<(uint(h)%32))+3072))
	o = J ^ (ai + aj ^ ak + al) ^ l
	am = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(d)%32))&c)+1024))
	an = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(e)%32))&c)))
	ao = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(o)>>(uint(f)%32))&c)+2048))
	ap = *(*int32)(unsafe.Add(a, uint32(b+o&g<<(uint(h)%32))+3072))
	p = I ^ (am + an ^ ao + ap) ^ n
	aq = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(d)%32))&c)+1024))
	ar = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(e)%32))&c)))
	as = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(p)>>(uint(f)%32))&c)+2048))
	at = *(*int32)(unsafe.Add(a, uint32(b+p&g<<(uint(h)%32))+3072))
	q = H ^ (aq + ar ^ as + at) ^ o
	au = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(d)%32))&c)+1024))
	av = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(e)%32))&c)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(q)>>(uint(f)%32))&c)+2048))
	ax = *(*int32)(unsafe.Add(a, uint32(b+q&g<<(uint(h)%32))+3072))
	r = G ^ (au + av ^ aw + ax) ^ p
	ay = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(d)%32))&c)+1024))
	az = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(e)%32))&c)))
	aA = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>(uint(f)%32))&c)+2048))
	aB = *(*int32)(unsafe.Add(a, uint32(b+r&g<<(uint(h)%32))+3072))
	s = F ^ (ay + az ^ aA + aB) ^ q
	aC = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(d)%32))&c)+1024))
	aD = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(e)%32))&c)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(s)>>(uint(f)%32))&c)+2048))
	aF = *(*int32)(unsafe.Add(a, uint32(b+s&g<<(uint(h)%32))+3072))
	t = E ^ (aC + aD ^ aE + aF) ^ r
	aG = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(d)%32))&c)+1024))
	aH = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(e)%32))&c)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>(uint(f)%32))&c)+2048))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+t&g<<(uint(h)%32))+3072))
	u = D ^ (aG + aH ^ aI + aJ) ^ s
	aK = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(d)%32))&c)+1024))
	aL = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(e)%32))&c)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(u)>>(uint(f)%32))&c)+2048))
	aN = *(*int32)(unsafe.Add(a, uint32(b+u&g<<(uint(h)%32))+3072))
	v = C ^ (aK + aL ^ aM + aN) ^ t
	aO = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(d)%32))&c)+1024))
	aP = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(e)%32))&c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(v)>>(uint(f)%32))&c)+2048))
	aR = *(*int32)(unsafe.Add(a, uint32(b+v&g<<(uint(h)%32))+3072))
	w = B ^ (aO + aP ^ aQ + aR) ^ u
	aS = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(d)%32))&c)+1024))
	aT = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(e)%32))&c)))
	aU = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>(uint(f)%32))&c)+2048))
	aV = *(*int32)(unsafe.Add(a, uint32(b+w&g<<(uint(h)%32))+3072))
	x = A ^ (aS + aT ^ aU + aV) ^ v
	aW = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(d)%32))&c)+1024))
	aX = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(e)%32))&c)))
	aY = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(x)>>(uint(f)%32))&c)+2048))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+x&g<<(uint(h)%32))+3072))
	y = z ^ (aW + aX ^ aY + aZ) ^ w
	a0 = *(*int32)(unsafe.Add(a, uint32(b+y&g<<(uint(h)%32))+3072))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(f)%32))&c)+2048))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(d)%32))&c)+1024))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(y)>>(uint(e)%32))&c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a5 ^ y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a4 ^ (a0 + (a1 ^ (a3 + a2))) ^ x
	return
}
func Fn19760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var qA, av, b, aw, ez, v, w, ax, x, y, z, ay, eA, eB, az, A int32
	var eC, o, aA, B, eD, eE, eF, eG, aB, eH, eI, aC, qB, eJ, qC, eK int32
	var eL, aD, eM, eN, aE, eO, eP, eQ, aF, eR, eS, aG, eT, eU, aH, eV int32
	var eW, C, eX, eY, eZ, aI, e0, e1, aJ, qD, e2, qE, e3, e4, aK, e5 int32
	var e6, aL, e7, e8, e9, aM, fa, fb, aN, fc, fd, aO, fe, ff, D, fg int32
	var fh, fi, aP, fj, fk, aQ, qF, fl, qG, fm, fn, aR, fo, fp, aS, fq int32
	var fr, fs, aT, ft, fu, aU, fv, fw, aV, fx, fy, E, fz, fA, fB, aW int32
	var fC, fD, aX, qH, fE, qI, fF, fG, aY, fH, fI, aZ, fJ, fK, fL, a0 int32
	var fM, fN, a1, fO, fP, a2, fQ, fR, F, fS, fT, fU, a3, fV, fW, a4 int32
	var qJ, fX, qK, fY, fZ, a5, f0, f1, a6, f2, f3, f4, a7, f5, f6, a8 int32
	var f7, f8, a9, f9, ga, G, gb, gc, gd, ba, ge, gf, bb, qL, gg, qM int32
	var gh, gi, bc, gj, gk, bd, gl, gm, gn, be, gp, gq, bf, gr, gs, bg int32
	var gt, gu, H, gv, gw, gx, bh, gy, gz, bi, qN, gA, qO, gB, gC, bj int32
	var gD, gE, bk, gF, gG, gH, bl, gI, gJ, bm, gK, gL, bn, gM, gN, I int32
	var gO, gP, gQ, bo, gR, gS, bp, qP, gT, qQ, gU, gV, bq, gW, gX, br int32
	var gY, gZ, g0, bs, g1, g2, bt, g3, g4, bu, g5, g6, J, g7, g8, g9 int32
	var bv, ha, hb, hc, qR, qS, hd, he, bw, hf, hg, hh, hi, hj, p, hk int32
	var hl, e, q, hm, hn, ho, hp, bx, K, c, f, hq, hr, hs, g, r int32
	var ht, qT, hu, hv, hw, qU, hx, hy, hz, qV, hA, hB, hC, qW, hD, hE int32
	var hF, hG, qX, hH, hI, hJ, hK, qY, hL, hM, hN, qZ, hO, hP, L, hQ int32
	var hR, hS, hT, hU, by, hV, hW, bz, q0, hX, q1, hY, hZ, bA, h0, h1 int32
	var bB, h2, h3, h4, bC, h5, h6, bD, h7, h8, bE, h9, ia, N, ib, ic int32
	var id, bF, ie, ig, bG, q2, ih, q3, ii, ij, bH, ik, il, bI, im, in int32
	var io, bJ, ip, iq, bK, ir, is, bL, it, iu, O, iv, iw, ix, bM, iy int32
	var iz, bN, q4, iA, q5, iB, iC, bO, iD, iE, bP, iF, iG, iH, bQ, iI int32
	var iJ, bR, iK, iL, bS, iM, iN, P, iO, iP, iQ, bT, iR, iS, bU, q6 int32
	var iT, q7, iU, iV, bV, iW, iX, bW, iY, iZ, i0, bX, i1, i2, bY, i3 int32
	var i4, bZ, i5, i6, Q, i7, i8, i9, b0, ja, jb, b1, q8, jc, q9, jd int32
	var je, b2, jf, jg, b3, jh, ji, jj, b4, jk, jl, b5, jm, jn, b6, jo int32
	var jp, R, jq, jr, js, b7, jt, ju, b8, ra, jv, rb, jw, jx, b9, jy int32
	var jz, ca, jA, jB, jC, cb, jD, jE, cc, jF, jG, cd, jH, jI, S, jJ int32
	var jK, jL, ce, jM, jN, cf, rc, jO, rd, jP, jQ, cg, jR, jS, ch, jT int32
	var jU, jV, ci, jW, jX, cj, jY, jZ, ck, j0, j1, T, j2, j3, j4, cl int32
	var j5, j6, cm, re, j7, rf, j8, j9, cn, ka, kb, co, kc, kd, ke, cp int32
	var kf, kg, cq, kh, ki, cr, kj, kk, U, kl, km, kn, cs, ko, kp, kq int32
	var rg, rh, kr, ks, ct, kt, ku, kv, kw, kx, h, V, ky, k, i, kz int32
	var kA, kB, kC, kD, kE, kF, kG, kH, W, d, cu, kI, kJ, cv, X, kK int32
	var s, cw, cx, cy, Y, kL, kM, kN, kO, cz, kP, kQ, cA, ri, kR, rj int32
	var kS, kT, cB, kU, kV, cC, kW, kX, kY, cD, kZ, k0, cE, k1, k2, cF int32
	var k3, k4, Z, k5, k6, k7, cG, k8, k9, cH, rk, la, rl, lb, lc, cI int32
	var ld, le, cJ, lf, lg, lh, cK, li, lj, cL, lk, ll, cM, lm, ln, aa int32
	var lo, lp, lq, cN, lr, ls, cO, rm, lt, rn, lu, lv, cP, lw, lx, cQ int32
	var ly, lz, lA, cR, lB, lC, cS, lD, lE, cT, lF, lG, ab, lH, lI, lJ int32
	var cU, lK, lL, cV, ro, lM, rp, lN, lO, cW, lP, lQ, cX, lR, lS, lT int32
	var cY, lU, lV, cZ, lW, lX, c0, lY, lZ, ac, l6, l7, l8, c1, l9, ma int32
	var c2, rq, mb, rr, mc, md, c3, me, mf, c4, mg, mh, mi, c5, mj, mk int32
	var c6, ml, mm, c7, mn, mo, ad, mp, mq, mr, c8, ms, mt, c9, rs, mu int32
	var rt, mv, mw, da, mx, my, db, mz, mA, mB, dc, mC, mD, dd, mE, mF int32
	var de, mG, mH, ae, mI, mJ, mK, df, mL, mM, dg, ru, mN, rv, mO, mP int32
	var dh, mQ, mR, di, mS, mT, mU, dj, mV, mW, dk, mX, mY, dl, mZ, m0 int32
	var af, m1, m2, m3, dm, m4, m5, dn, rw, m6, rx, m7, m8, do, m9, na int32
	var dp, nb, nc, nd, dq, ne, nf, dr, ng, nh, ds, ni, nj, ag, nk, nl int32
	var nm, dt, nn, no, np, ry, rz, nq, nr, du, ns, nt, nu, nv, nw, rA int32
	var ah, rB, ai, t, rC, nx, rD, ny, rE, rF, rG, rH, nz, nA, nB, dv int32
	var nC, aj, dw, dx, dy, ak, nD, u, dz, dA, dB, al, nE, nF, nG, nH int32
	var dC, nI, nJ, dD, rI, nK, rJ, nL, nM, dE, nN, nO, dF, nP, nQ, nR int32
	var dG, nS, nT, dH, nU, nV, dI, nW, nX, am, nY, nZ, n0, dJ, n1, n2 int32
	var dK, rK, n3, rL, n4, n5, dL, n6, n7, dM, n8, n9, oa, dN, ob, oc int32
	var dO, od, oe, dP, of, og, an, oh, oi, oj, dQ, ok, ol, dR, rM, om int32
	var rN, on, oo, dS, op, oq, dT, or, os, ot, dU, ou, ov, dV, ow, ox int32
	var dW, oy, oz, ao, oA, oB, oC, dX, oD, oE, dY, rO, oF, rP, oG, oH int32
	var dZ, oI, oJ, d0, oK, oL, oM, d1, oN, oO, d2, oP, oQ, d3, oR, oS int32
	var ap, oT, oU, oV, d4, oW, oX, d5, rQ, oY, rR, oZ, o0, d6, o1, o2 int32
	var d7, o3, o4, o5, d8, o6, o7, d9, o8, o9, ea, pa, pb, aq, pc, pd int32
	var pe, eb, pf, pg, ec, rS, ph, rT, pi, pj, ed, pk, pl, ee, pm, pn int32
	var po, ef, pp, pq, eg, pr, ps, eh, pt, pu, ar, pv, pw, px, ei, py int32
	var pz, ej, rU, pA, rV, pB, pC, ek, pD, pE, el, pF, pG, pH, em, pI int32
	var pJ, en, pK, pL, eo, pM, pN, as, pO, pP, pQ, ep, pR, pS, eq, rW int32
	var pT, rX, pU, pV, er, pW, pX, es, pY, pZ, p0, et, p1, p2, eu, p3 int32
	var p4, ev, p5, p6, at, p7, p8, p9, ew, qa, qb, qc, rY, rZ, qd, qe int32
	var ex, qf, qg, qh, qi, qj, j, r0, ey, r1, au, qk, r2, ql, qm, r3 int32
	var qn, qo, r4, qp, qq, qr, qs, r5, qt, qu, r6, qv, r7, l, n, qw int32
	var r8, qx, r9, qy, sa, sb, sc, sd, qz int32
	qA = m.G0
	av = 16
	b = qA - av
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ez = -16711936
	v = 8
	w = int32(uint32((aw^base.I32_rotr(aw, av))&ez)>>(uint(v)%32)) ^ base.I32_rotr(aw, v)
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	x = int32(uint32((ax^base.I32_rotr(ax, av))&ez)>>(uint(v)%32)) ^ base.I32_rotr(ax, v)
	if l5 != 0 {
		goto n
	}
	if 8 <= l2 {
		goto o
	}
	dv = l0
	nC = l1
	aj = l2
	dw = w
	dx = x
p:
	if aj == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dv)))
	ak = 16
	nD = -16711936
	u = 8
	dz = int32(uint32((dy^base.I32_rotr(dy, ak))&nD)>>(uint(u)%32)) ^ base.I32_rotr(dy, u)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	dB = int32(uint32((dA^base.I32_rotr(dA, ak))&nD)>>(uint(u)%32)) ^ base.I32_rotr(dA, u)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dB
	al = b + u
	nE = *(*int32)(unsafe.Add(a, uint32(al)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(l3)))
	nG = *(*int32)(unsafe.Add(a, uint32(al)))
	nH = int32(uint32(nG) >> (uint(ak) % 32))
	dC = nF * nH
	if dC != 0 {
		goto r
	}
	dD = 1 - (nH + nF)
s:
	rI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	nK = rI + int32(uint32(nE)>>(uint(ak)%32))
	rJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	nM = nE & 65535
	dE = nL * nM
	if dE != 0 {
		goto t
	}
	dF = 1 - (nL + nM)
u:
	nP = rJ + nG
	nQ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	nR = (dD ^ nK) & 65535
	dG = nQ * nR
	if dG != 0 {
		goto v
	}
	dH = 1 - (nQ + nR)
w:
	nU = (dF ^ nP + dH) & 65535
	nV = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	dI = nU * nV
	if dI != 0 {
		goto x
	}
	am = 1 - (nU + nV)
y:
	nY = am + dH
	nZ = (am ^ dD) & 65535
	n0 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	dJ = nZ * n0
	if dJ != 0 {
		goto z
	}
	dK = 1 - (nZ + n0)
A:
	rK = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	n3 = rK + (nY ^ nP)
	rL = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	n4 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	n5 = (nY ^ dF) & 65535
	dL = n4 * n5
	if dL != 0 {
		goto B
	}
	dM = 1 - (n4 + n5)
C:
	n8 = am ^ nK + rL
	n9 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	oa = (dK ^ n3) & 65535
	dN = n9 * oa
	if dN != 0 {
		goto D
	}
	dO = 1 - (n9 + oa)
E:
	od = (dM ^ n8 + dO) & 65535
	oe = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	dP = od * oe
	if dP != 0 {
		goto F
	}
	an = 1 - (od + oe)
G:
	oh = an + dO
	oi = (an ^ dK) & 65535
	oj = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	dQ = oi * oj
	if dQ != 0 {
		goto H
	}
	dR = 1 - (oi + oj)
I:
	rM = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	om = rM + (oh ^ n8)
	rN = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	on = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	oo = (oh ^ dM) & 65535
	dS = on * oo
	if dS != 0 {
		goto J
	}
	dT = 1 - (on + oo)
K:
	or = an ^ n3 + rN
	os = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	ot = (dR ^ om) & 65535
	dU = os * ot
	if dU != 0 {
		goto L
	}
	dV = 1 - (os + ot)
M:
	ow = (dT ^ or + dV) & 65535
	ox = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	dW = ow * ox
	if dW != 0 {
		goto N
	}
	ao = 1 - (ow + ox)
O:
	oA = ao + dV
	oB = (ao ^ dR) & 65535
	oC = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	dX = oB * oC
	if dX != 0 {
		goto P
	}
	dY = 1 - (oB + oC)
Q:
	rO = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	oF = rO + (oA ^ or)
	rP = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	oG = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	oH = (oA ^ dT) & 65535
	dZ = oG * oH
	if dZ != 0 {
		goto R
	}
	d0 = 1 - (oG + oH)
S:
	oK = ao ^ om + rP
	oL = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	oM = (dY ^ oF) & 65535
	d1 = oL * oM
	if d1 != 0 {
		goto T
	}
	d2 = 1 - (oL + oM)
U:
	oP = (d0 ^ oK + d2) & 65535
	oQ = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	d3 = oP * oQ
	if d3 != 0 {
		goto V
	}
	ap = 1 - (oP + oQ)
W:
	oT = ap + d2
	oU = (ap ^ dY) & 65535
	oV = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	d4 = oU * oV
	if d4 != 0 {
		goto X
	}
	d5 = 1 - (oU + oV)
Y:
	rQ = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	oY = rQ + (oT ^ oK)
	rR = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	oZ = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	o0 = (oT ^ d0) & 65535
	d6 = oZ * o0
	if d6 != 0 {
		goto Z
	}
	d7 = 1 - (oZ + o0)
aa:
	o3 = ap ^ oF + rR
	o4 = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	o5 = (d5 ^ oY) & 65535
	d8 = o4 * o5
	if d8 != 0 {
		goto ab
	}
	d9 = 1 - (o4 + o5)
ac:
	o8 = (d7 ^ o3 + d9) & 65535
	o9 = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	ea = o8 * o9
	if ea != 0 {
		goto ad
	}
	aq = 1 - (o8 + o9)
ae:
	pc = aq + d9
	pd = (aq ^ d5) & 65535
	pe = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	eb = pd * pe
	if eb != 0 {
		goto af
	}
	ec = 1 - (pd + pe)
ag:
	rS = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	ph = rS + (pc ^ o3)
	rT = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	pi = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	pj = (pc ^ d7) & 65535
	ed = pi * pj
	if ed != 0 {
		goto ah
	}
	ee = 1 - (pi + pj)
ai:
	pm = aq ^ oY + rT
	pn = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	po = (ec ^ ph) & 65535
	ef = pn * po
	if ef != 0 {
		goto aj
	}
	eg = 1 - (pn + po)
ak:
	pr = (ee ^ pm + eg) & 65535
	ps = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	eh = pr * ps
	if eh != 0 {
		goto al
	}
	ar = 1 - (pr + ps)
am:
	pv = ar + eg
	pw = (ar ^ ec) & 65535
	px = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	ei = pw * px
	if ei != 0 {
		goto an
	}
	ej = 1 - (pw + px)
ao:
	rU = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	pA = rU + (pv ^ pm)
	rV = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	pB = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	pC = (pv ^ ee) & 65535
	ek = pB * pC
	if ek != 0 {
		goto ap
	}
	el = 1 - (pB + pC)
aq:
	pF = ar ^ ph + rV
	pG = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	pH = (ej ^ pA) & 65535
	em = pG * pH
	if em != 0 {
		goto ar
	}
	en = 1 - (pG + pH)
as:
	pK = (el ^ pF + en) & 65535
	pL = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	eo = pK * pL
	if eo != 0 {
		goto at
	}
	as = 1 - (pK + pL)
au:
	pO = as + en
	pP = (as ^ ej) & 65535
	pQ = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	ep = pP * pQ
	if ep != 0 {
		goto av
	}
	eq = 1 - (pP + pQ)
aw:
	rW = *(*int32)(unsafe.Add(a, uint32(l3)+176))
	pT = rW + (pO ^ pF)
	rX = *(*int32)(unsafe.Add(a, uint32(l3)+172))
	pU = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	pV = (pO ^ el) & 65535
	er = pU * pV
	if er != 0 {
		goto ax
	}
	es = 1 - (pU + pV)
ay:
	pY = as ^ pA + rX
	pZ = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	p0 = (eq ^ pT) & 65535
	et = pZ * p0
	if et != 0 {
		goto az
	}
	eu = 1 - (pZ + p0)
aA:
	p3 = (es ^ pY + eu) & 65535
	p4 = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	ev = p3 * p4
	if ev != 0 {
		goto aB
	}
	at = 1 - (p3 + p4)
aC:
	p7 = at + eu
	p8 = (at ^ eq) & 65535
	p9 = *(*int32)(unsafe.Add(a, uint32(l3)+192))
	ew = p8 * p9
	if ew != 0 {
		goto aD
	}
	qc = 1 - (p8 + p9)
aE:
	rY = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	rZ = *(*int32)(unsafe.Add(a, uint32(l3)+196))
	qd = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	qe = (p7 ^ es) & 65535
	ex = qd * qe
	if ex != 0 {
		goto aF
	}
	qh = 1 - (qe + qd)
aG:
	qi = 65535
	qj = 16
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = qh&qi | (rY+(at^pT))<<(uint(qj)%32)
	*(*int32)(unsafe.Add(a, uint32(al))) = (rZ+(p7^pY))&qi | qc<<(uint(qj)%32)
	j = nC + aj
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ey = r0 ^ dw
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	au = r1 ^ dx
	switch aj - 1 {
	case 0:
		qv = j
		goto a
	case 1:
		qt = j
		goto b
	case 2:
		qr = j
		goto c
	case 3:
		qp = j
		goto d
	case 4:
		qn = j
		goto e
	case 5:
		ql = j
		goto f
	case 6:
		goto aH
	default:
		l = dz
		n = dB
	}
g:
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(l)
	qw = 8
	r8 = int32(uint32(n) >> (uint(qw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(r8)
	qx = 16
	r9 = int32(uint32(n) >> (uint(qx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(r9)
	qy = 24
	sa = int32(uint32(n) >> (uint(qy) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(sa)
	sb = int32(uint32(l) >> (uint(qw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(sb)
	sc = int32(uint32(l) >> (uint(qx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(sc)
	sd = int32(uint32(l) >> (uint(qy) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(sd)
	qz = n
aI:
	*(*uint8)(unsafe.Add(a, uint32(l4)+7)) = uint8(qz)
	m.G0 = b + 16
	return
n:
	if 8 <= l2 {
		goto aJ
	}
	hp = l0
	bx = l1
	K = l2
	c = w
	f = x
aK:
	if K == 0 {
		goto aL
	}
	g = hp + K
	r = 0
	switch K - 1 {
	case 0:
		hL = g
		hM = r
		hN = c
		goto h
	case 1:
		hH = g
		hI = r
		hJ = c
		goto i
	case 2:
		hD = g
		hE = r
		hF = c
		goto j
	case 3:
		hA = g
		hB = c
		goto k
	case 4:
		hx = g
		hy = r
		goto l
	case 5:
		hu = g
		hv = r
		goto m
	case 6:
		goto aM
	default:
		hO = c
		hP = f
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hP
	L = b + 8
	hQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hR = 16
	hS = *(*int32)(unsafe.Add(a, uint32(l3)))
	hT = *(*int32)(unsafe.Add(a, uint32(L)))
	hU = int32(uint32(hT) >> (uint(hR) % 32))
	by = hS * hU
	if by != 0 {
		goto aO
	}
	bz = 1 - (hU + hS)
aP:
	q0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hX = q0 + int32(uint32(hQ)>>(uint(hR)%32))
	q1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	hZ = hQ & 65535
	bA = hY * hZ
	if bA != 0 {
		goto aQ
	}
	bB = 1 - (hY + hZ)
aR:
	h2 = q1 + hT
	h3 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h4 = (bz ^ hX) & 65535
	bC = h3 * h4
	if bC != 0 {
		goto aS
	}
	bD = 1 - (h3 + h4)
aT:
	h7 = (bB ^ h2 + bD) & 65535
	h8 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	bE = h7 * h8
	if bE != 0 {
		goto aU
	}
	N = 1 - (h7 + h8)
aV:
	ib = N + bD
	ic = (N ^ bz) & 65535
	id = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	bF = ic * id
	if bF != 0 {
		goto aW
	}
	bG = 1 - (ic + id)
aX:
	q2 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	ih = q2 + (ib ^ h2)
	q3 = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	ii = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ij = (ib ^ bB) & 65535
	bH = ii * ij
	if bH != 0 {
		goto aY
	}
	bI = 1 - (ii + ij)
aZ:
	im = N ^ hX + q3
	in = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	io = (bG ^ ih) & 65535
	bJ = in * io
	if bJ != 0 {
		goto a0
	}
	bK = 1 - (in + io)
a1:
	ir = (bI ^ im + bK) & 65535
	is = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	bL = ir * is
	if bL != 0 {
		goto a2
	}
	O = 1 - (ir + is)
a3:
	iv = O + bK
	iw = (O ^ bG) & 65535
	ix = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	bM = iw * ix
	if bM != 0 {
		goto a4
	}
	bN = 1 - (iw + ix)
a5:
	q4 = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	iA = q4 + (iv ^ im)
	q5 = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	iB = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	iC = (iv ^ bI) & 65535
	bO = iB * iC
	if bO != 0 {
		goto a6
	}
	bP = 1 - (iB + iC)
a7:
	iF = O ^ ih + q5
	iG = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	iH = (bN ^ iA) & 65535
	bQ = iG * iH
	if bQ != 0 {
		goto a8
	}
	bR = 1 - (iG + iH)
a9:
	iK = (bP ^ iF + bR) & 65535
	iL = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	bS = iK * iL
	if bS != 0 {
		goto ba
	}
	P = 1 - (iK + iL)
bb:
	iO = P + bR
	iP = (P ^ bN) & 65535
	iQ = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	bT = iP * iQ
	if bT != 0 {
		goto bc
	}
	bU = 1 - (iP + iQ)
bd:
	q6 = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	iT = q6 + (iO ^ iF)
	q7 = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	iU = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	iV = (iO ^ bP) & 65535
	bV = iU * iV
	if bV != 0 {
		goto be
	}
	bW = 1 - (iU + iV)
bf:
	iY = P ^ iA + q7
	iZ = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	i0 = (bU ^ iT) & 65535
	bX = iZ * i0
	if bX != 0 {
		goto bg
	}
	bY = 1 - (iZ + i0)
bh:
	i3 = (bW ^ iY + bY) & 65535
	i4 = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	bZ = i3 * i4
	if bZ != 0 {
		goto bi
	}
	Q = 1 - (i3 + i4)
bj:
	i7 = Q + bY
	i8 = (Q ^ bU) & 65535
	i9 = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	b0 = i8 * i9
	if b0 != 0 {
		goto bk
	}
	b1 = 1 - (i8 + i9)
bl:
	q8 = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	jc = q8 + (i7 ^ iY)
	q9 = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	jd = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	je = (i7 ^ bW) & 65535
	b2 = jd * je
	if b2 != 0 {
		goto bm
	}
	b3 = 1 - (jd + je)
bn:
	jh = Q ^ iT + q9
	ji = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	jj = (b1 ^ jc) & 65535
	b4 = ji * jj
	if b4 != 0 {
		goto bo
	}
	b5 = 1 - (ji + jj)
bp:
	jm = (b3 ^ jh + b5) & 65535
	jn = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	b6 = jm * jn
	if b6 != 0 {
		goto bq
	}
	R = 1 - (jm + jn)
br:
	jq = R + b5
	jr = (R ^ b1) & 65535
	js = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	b7 = jr * js
	if b7 != 0 {
		goto bs
	}
	b8 = 1 - (jr + js)
bt:
	ra = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	jv = ra + (jq ^ jh)
	rb = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	jw = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	jx = (jq ^ b3) & 65535
	b9 = jw * jx
	if b9 != 0 {
		goto bu
	}
	ca = 1 - (jw + jx)
bv:
	jA = R ^ jc + rb
	jB = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	jC = (b8 ^ jv) & 65535
	cb = jB * jC
	if cb != 0 {
		goto bw
	}
	cc = 1 - (jB + jC)
bx:
	jF = (ca ^ jA + cc) & 65535
	jG = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	cd = jF * jG
	if cd != 0 {
		goto by
	}
	S = 1 - (jF + jG)
bz:
	jJ = S + cc
	jK = (S ^ b8) & 65535
	jL = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	ce = jK * jL
	if ce != 0 {
		goto bA
	}
	cf = 1 - (jK + jL)
bB:
	rc = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	jO = rc + (jJ ^ jA)
	rd = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	jP = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	jQ = (jJ ^ ca) & 65535
	cg = jP * jQ
	if cg != 0 {
		goto bC
	}
	ch = 1 - (jP + jQ)
bD:
	jT = S ^ jv + rd
	jU = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	jV = (cf ^ jO) & 65535
	ci = jU * jV
	if ci != 0 {
		goto bE
	}
	cj = 1 - (jU + jV)
bF:
	jY = (ch ^ jT + cj) & 65535
	jZ = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	ck = jY * jZ
	if ck != 0 {
		goto bG
	}
	T = 1 - (jY + jZ)
bH:
	j2 = T + cj
	j3 = (T ^ cf) & 65535
	j4 = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	cl = j3 * j4
	if cl != 0 {
		goto bI
	}
	cm = 1 - (j3 + j4)
bJ:
	re = *(*int32)(unsafe.Add(a, uint32(l3)+176))
	j7 = re + (j2 ^ jT)
	rf = *(*int32)(unsafe.Add(a, uint32(l3)+172))
	j8 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	j9 = (j2 ^ ch) & 65535
	cn = j8 * j9
	if cn != 0 {
		goto bK
	}
	co = 1 - (j8 + j9)
bL:
	kc = T ^ jO + rf
	kd = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	ke = (cm ^ j7) & 65535
	cp = kd * ke
	if cp != 0 {
		goto bM
	}
	cq = 1 - (kd + ke)
bN:
	kh = (co ^ kc + cq) & 65535
	ki = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	cr = kh * ki
	if cr != 0 {
		goto bO
	}
	U = 1 - (kh + ki)
bP:
	kl = U + cq
	km = (U ^ cm) & 65535
	kn = *(*int32)(unsafe.Add(a, uint32(l3)+192))
	cs = km * kn
	if cs != 0 {
		goto bQ
	}
	kq = 1 - (km + kn)
bR:
	rg = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	rh = *(*int32)(unsafe.Add(a, uint32(l3)+196))
	kr = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	ks = (kl ^ co) & 65535
	ct = kr * ks
	if ct != 0 {
		goto bS
	}
	kv = 1 - (ks + kr)
bT:
	kw = 65535
	kx = 16
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = kv&kw | (rg+(U^j7))<<(uint(kx)%32)
	*(*int32)(unsafe.Add(a, uint32(L))) = (rh+(kl^kc))&kw | kq<<(uint(kx)%32)
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = 16
	ky = -16711936
	k = 8
	*(*int32)(unsafe.Add(a, uint32(bx))) = int32(uint32((h^base.I32_rotr(h, V))&ky)>>(uint(k)%32)) ^ base.I32_rotr(h, k)
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = int32(uint32((i^base.I32_rotr(i, V))&ky)>>(uint(k)%32)) ^ base.I32_rotr(i, k)
	kz = 24
	kA = int32(uint32(i) >> (uint(k) % 32))
	kB = int32(uint32(i) >> (uint(kz) % 32))
	kC = int32(uint32(h) >> (uint(kz) % 32))
	kD = int32(uint32(h) >> (uint(k) % 32))
	kE = i
	kF = h
	kG = int32(uint32(h) >> (uint(V) % 32))
	kH = int32(uint32(i) >> (uint(V) % 32))
bU:
	*(*uint8)(unsafe.Add(a, uint32(l4)+6)) = uint8(kA)
	*(*uint8)(unsafe.Add(a, uint32(l4)+5)) = uint8(kH)
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(kB)
	*(*uint8)(unsafe.Add(a, uint32(l4)+3)) = uint8(kF)
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(kD)
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(kG)
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(kC)
	qz = kE
	goto aI
aJ:
	y = l0
	z = l1
	ay = l2
	eA = w
	eB = x
bV:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	A = 16
	eC = -16711936
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32((az^base.I32_rotr(az, A))&eC)>>(uint(o)%32)) ^ base.I32_rotr(az, o) ^ eB
	aA = *(*int32)(unsafe.Add(a, uint32(y+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((aA^base.I32_rotr(aA, A))&eC)>>(uint(o)%32)) ^ base.I32_rotr(aA, o) ^ eA
	B = b + o
	eD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(l3)))
	eF = *(*int32)(unsafe.Add(a, uint32(B)))
	eG = int32(uint32(eF) >> (uint(A) % 32))
	aB = eE * eG
	if aB != 0 {
		goto bW
	}
	aC = 1 - (eG + eE)
bX:
	qB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	eJ = qB + int32(uint32(eD)>>(uint(A)%32))
	qC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	eL = eD & 65535
	aD = eK * eL
	if aD != 0 {
		goto bY
	}
	aE = 1 - (eK + eL)
bZ:
	eO = qC + eF
	eP = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	eQ = (aC ^ eJ) & 65535
	aF = eP * eQ
	if aF != 0 {
		goto b0
	}
	aG = 1 - (eP + eQ)
b1:
	eT = (aE ^ eO + aG) & 65535
	eU = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	aH = eT * eU
	if aH != 0 {
		goto b2
	}
	C = 1 - (eT + eU)
b3:
	eX = C + aG
	eY = (C ^ aC) & 65535
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	aI = eY * eZ
	if aI != 0 {
		goto b4
	}
	aJ = 1 - (eY + eZ)
b5:
	qD = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	e2 = qD + (eX ^ eO)
	qE = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	e3 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	e4 = (eX ^ aE) & 65535
	aK = e3 * e4
	if aK != 0 {
		goto b6
	}
	aL = 1 - (e3 + e4)
b7:
	e7 = C ^ eJ + qE
	e8 = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	e9 = (aJ ^ e2) & 65535
	aM = e8 * e9
	if aM != 0 {
		goto b8
	}
	aN = 1 - (e8 + e9)
b9:
	fc = (aL ^ e7 + aN) & 65535
	fd = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	aO = fc * fd
	if aO != 0 {
		goto ca
	}
	D = 1 - (fc + fd)
cb:
	fg = D + aN
	fh = (D ^ aJ) & 65535
	fi = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	aP = fh * fi
	if aP != 0 {
		goto cc
	}
	aQ = 1 - (fh + fi)
cd:
	qF = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	fl = qF + (fg ^ e7)
	qG = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	fm = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	fn = (fg ^ aL) & 65535
	aR = fm * fn
	if aR != 0 {
		goto ce
	}
	aS = 1 - (fm + fn)
cf:
	fq = D ^ e2 + qG
	fr = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	fs = (aQ ^ fl) & 65535
	aT = fr * fs
	if aT != 0 {
		goto cg
	}
	aU = 1 - (fr + fs)
ch:
	fv = (aS ^ fq + aU) & 65535
	fw = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	aV = fv * fw
	if aV != 0 {
		goto ci
	}
	E = 1 - (fv + fw)
cj:
	fz = E + aU
	fA = (E ^ aQ) & 65535
	fB = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	aW = fA * fB
	if aW != 0 {
		goto ck
	}
	aX = 1 - (fA + fB)
cl:
	qH = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	fE = qH + (fz ^ fq)
	qI = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	fF = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	fG = (fz ^ aS) & 65535
	aY = fF * fG
	if aY != 0 {
		goto cm
	}
	aZ = 1 - (fF + fG)
cn:
	fJ = E ^ fl + qI
	fK = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	fL = (aX ^ fE) & 65535
	a0 = fK * fL
	if a0 != 0 {
		goto co
	}
	a1 = 1 - (fK + fL)
cp:
	fO = (aZ ^ fJ + a1) & 65535
	fP = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	a2 = fO * fP
	if a2 != 0 {
		goto cq
	}
	F = 1 - (fO + fP)
cr:
	fS = F + a1
	fT = (F ^ aX) & 65535
	fU = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	a3 = fT * fU
	if a3 != 0 {
		goto cs
	}
	a4 = 1 - (fT + fU)
ct:
	qJ = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	fX = qJ + (fS ^ fJ)
	qK = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	fY = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	fZ = (fS ^ aZ) & 65535
	a5 = fY * fZ
	if a5 != 0 {
		goto cu
	}
	a6 = 1 - (fY + fZ)
cv:
	f2 = F ^ fE + qK
	f3 = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	f4 = (a4 ^ fX) & 65535
	a7 = f3 * f4
	if a7 != 0 {
		goto cw
	}
	a8 = 1 - (f3 + f4)
cx:
	f7 = (a6 ^ f2 + a8) & 65535
	f8 = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	a9 = f7 * f8
	if a9 != 0 {
		goto cy
	}
	G = 1 - (f7 + f8)
cz:
	gb = G + a8
	gc = (G ^ a4) & 65535
	gd = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	ba = gc * gd
	if ba != 0 {
		goto cA
	}
	bb = 1 - (gc + gd)
cB:
	qL = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	gg = qL + (gb ^ f2)
	qM = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	gh = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	gi = (gb ^ a6) & 65535
	bc = gh * gi
	if bc != 0 {
		goto cC
	}
	bd = 1 - (gh + gi)
cD:
	gl = G ^ fX + qM
	gm = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	gn = (bb ^ gg) & 65535
	be = gm * gn
	if be != 0 {
		goto cE
	}
	bf = 1 - (gm + gn)
cF:
	gr = (bd ^ gl + bf) & 65535
	gs = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	bg = gr * gs
	if bg != 0 {
		goto cG
	}
	H = 1 - (gr + gs)
cH:
	gv = H + bf
	gw = (H ^ bb) & 65535
	gx = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	bh = gw * gx
	if bh != 0 {
		goto cI
	}
	bi = 1 - (gw + gx)
cJ:
	qN = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	gA = qN + (gv ^ gl)
	qO = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	gB = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	gC = (gv ^ bd) & 65535
	bj = gB * gC
	if bj != 0 {
		goto cK
	}
	bk = 1 - (gB + gC)
cL:
	gF = H ^ gg + qO
	gG = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	gH = (bi ^ gA) & 65535
	bl = gG * gH
	if bl != 0 {
		goto cM
	}
	bm = 1 - (gG + gH)
cN:
	gK = (bk ^ gF + bm) & 65535
	gL = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	bn = gK * gL
	if bn != 0 {
		goto cO
	}
	I = 1 - (gK + gL)
cP:
	gO = I + bm
	gP = (I ^ bi) & 65535
	gQ = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	bo = gP * gQ
	if bo != 0 {
		goto cQ
	}
	bp = 1 - (gP + gQ)
cR:
	qP = *(*int32)(unsafe.Add(a, uint32(l3)+176))
	gT = qP + (gO ^ gF)
	qQ = *(*int32)(unsafe.Add(a, uint32(l3)+172))
	gU = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	gV = (gO ^ bk) & 65535
	bq = gU * gV
	if bq != 0 {
		goto cS
	}
	br = 1 - (gU + gV)
cT:
	gY = I ^ gA + qQ
	gZ = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	g0 = (bp ^ gT) & 65535
	bs = gZ * g0
	if bs != 0 {
		goto cU
	}
	bt = 1 - (gZ + g0)
cV:
	g3 = (br ^ gY + bt) & 65535
	g4 = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	bu = g3 * g4
	if bu != 0 {
		goto cW
	}
	J = 1 - (g3 + g4)
cX:
	g7 = J + bt
	g8 = (J ^ bp) & 65535
	g9 = *(*int32)(unsafe.Add(a, uint32(l3)+192))
	bv = g8 * g9
	if bv != 0 {
		goto cY
	}
	hc = 1 - (g8 + g9)
cZ:
	qR = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	qS = *(*int32)(unsafe.Add(a, uint32(l3)+196))
	hd = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	he = (g7 ^ br) & 65535
	bw = hd * he
	if bw != 0 {
		goto c0
	}
	hh = 1 - (he + hd)
c1:
	hi = 65535
	hj = 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = hh&hi | (qR+(J^gT))<<(uint(hj)%32)
	*(*int32)(unsafe.Add(a, uint32(B))) = (qS+(g7^gY))&hi | hc<<(uint(hj)%32)
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hk = 16
	hl = -16711936
	e = 8
	*(*int32)(unsafe.Add(a, uint32(z))) = int32(uint32((p^base.I32_rotr(p, hk))&hl)>>(uint(e)%32)) ^ base.I32_rotr(p, e)
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(z+4))) = int32(uint32((q^base.I32_rotr(q, hk))&hl)>>(uint(e)%32)) ^ base.I32_rotr(q, e)
	hm = y + e
	hn = z + e
	ho = ay - e
	if 15 < uint32(ay) {
		y = hm
		z = hn
		ay = ho
		eA = q
		eB = p
		goto bV
	}
	hp = hm
	bx = hn
	K = ho
	c = q
	f = p
	goto aK
bW:
	eH = 16
	eI = aB&65535 - int32(uint32(aB)>>(uint(eH)%32))
	aC = eI - int32(uint32(eI)>>(uint(eH)%32))
	goto bX
bY:
	eM = 16
	eN = aD&65535 - int32(uint32(aD)>>(uint(eM)%32))
	aE = eN - int32(uint32(eN)>>(uint(eM)%32))
	goto bZ
b0:
	eR = 16
	eS = aF&65535 - int32(uint32(aF)>>(uint(eR)%32))
	aG = eS - int32(uint32(eS)>>(uint(eR)%32))
	goto b1
b2:
	eV = 16
	eW = aH&65535 - int32(uint32(aH)>>(uint(eV)%32))
	C = eW - int32(uint32(eW)>>(uint(eV)%32))
	goto b3
b4:
	e0 = 16
	e1 = aI&65535 - int32(uint32(aI)>>(uint(e0)%32))
	aJ = e1 - int32(uint32(e1)>>(uint(e0)%32))
	goto b5
b6:
	e5 = 16
	e6 = aK&65535 - int32(uint32(aK)>>(uint(e5)%32))
	aL = e6 - int32(uint32(e6)>>(uint(e5)%32))
	goto b7
b8:
	fa = 16
	fb = aM&65535 - int32(uint32(aM)>>(uint(fa)%32))
	aN = fb - int32(uint32(fb)>>(uint(fa)%32))
	goto b9
ca:
	fe = 16
	ff = aO&65535 - int32(uint32(aO)>>(uint(fe)%32))
	D = ff - int32(uint32(ff)>>(uint(fe)%32))
	goto cb
cc:
	fj = 16
	fk = aP&65535 - int32(uint32(aP)>>(uint(fj)%32))
	aQ = fk - int32(uint32(fk)>>(uint(fj)%32))
	goto cd
ce:
	fo = 16
	fp = aR&65535 - int32(uint32(aR)>>(uint(fo)%32))
	aS = fp - int32(uint32(fp)>>(uint(fo)%32))
	goto cf
cg:
	ft = 16
	fu = aT&65535 - int32(uint32(aT)>>(uint(ft)%32))
	aU = fu - int32(uint32(fu)>>(uint(ft)%32))
	goto ch
ci:
	fx = 16
	fy = aV&65535 - int32(uint32(aV)>>(uint(fx)%32))
	E = fy - int32(uint32(fy)>>(uint(fx)%32))
	goto cj
ck:
	fC = 16
	fD = aW&65535 - int32(uint32(aW)>>(uint(fC)%32))
	aX = fD - int32(uint32(fD)>>(uint(fC)%32))
	goto cl
cm:
	fH = 16
	fI = aY&65535 - int32(uint32(aY)>>(uint(fH)%32))
	aZ = fI - int32(uint32(fI)>>(uint(fH)%32))
	goto cn
co:
	fM = 16
	fN = a0&65535 - int32(uint32(a0)>>(uint(fM)%32))
	a1 = fN - int32(uint32(fN)>>(uint(fM)%32))
	goto cp
cq:
	fQ = 16
	fR = a2&65535 - int32(uint32(a2)>>(uint(fQ)%32))
	F = fR - int32(uint32(fR)>>(uint(fQ)%32))
	goto cr
cs:
	fV = 16
	fW = a3&65535 - int32(uint32(a3)>>(uint(fV)%32))
	a4 = fW - int32(uint32(fW)>>(uint(fV)%32))
	goto ct
cu:
	f0 = 16
	f1 = a5&65535 - int32(uint32(a5)>>(uint(f0)%32))
	a6 = f1 - int32(uint32(f1)>>(uint(f0)%32))
	goto cv
cw:
	f5 = 16
	f6 = a7&65535 - int32(uint32(a7)>>(uint(f5)%32))
	a8 = f6 - int32(uint32(f6)>>(uint(f5)%32))
	goto cx
cy:
	f9 = 16
	ga = a9&65535 - int32(uint32(a9)>>(uint(f9)%32))
	G = ga - int32(uint32(ga)>>(uint(f9)%32))
	goto cz
cA:
	ge = 16
	gf = ba&65535 - int32(uint32(ba)>>(uint(ge)%32))
	bb = gf - int32(uint32(gf)>>(uint(ge)%32))
	goto cB
cC:
	gj = 16
	gk = bc&65535 - int32(uint32(bc)>>(uint(gj)%32))
	bd = gk - int32(uint32(gk)>>(uint(gj)%32))
	goto cD
cE:
	gp = 16
	gq = be&65535 - int32(uint32(be)>>(uint(gp)%32))
	bf = gq - int32(uint32(gq)>>(uint(gp)%32))
	goto cF
cG:
	gt = 16
	gu = bg&65535 - int32(uint32(bg)>>(uint(gt)%32))
	H = gu - int32(uint32(gu)>>(uint(gt)%32))
	goto cH
cI:
	gy = 16
	gz = bh&65535 - int32(uint32(bh)>>(uint(gy)%32))
	bi = gz - int32(uint32(gz)>>(uint(gy)%32))
	goto cJ
cK:
	gD = 16
	gE = bj&65535 - int32(uint32(bj)>>(uint(gD)%32))
	bk = gE - int32(uint32(gE)>>(uint(gD)%32))
	goto cL
cM:
	gI = 16
	gJ = bl&65535 - int32(uint32(bl)>>(uint(gI)%32))
	bm = gJ - int32(uint32(gJ)>>(uint(gI)%32))
	goto cN
cO:
	gM = 16
	gN = bn&65535 - int32(uint32(bn)>>(uint(gM)%32))
	I = gN - int32(uint32(gN)>>(uint(gM)%32))
	goto cP
cQ:
	gR = 16
	gS = bo&65535 - int32(uint32(bo)>>(uint(gR)%32))
	bp = gS - int32(uint32(gS)>>(uint(gR)%32))
	goto cR
cS:
	gW = 16
	gX = bq&65535 - int32(uint32(bq)>>(uint(gW)%32))
	br = gX - int32(uint32(gX)>>(uint(gW)%32))
	goto cT
cU:
	g1 = 16
	g2 = bs&65535 - int32(uint32(bs)>>(uint(g1)%32))
	bt = g2 - int32(uint32(g2)>>(uint(g1)%32))
	goto cV
cW:
	g5 = 16
	g6 = bu&65535 - int32(uint32(bu)>>(uint(g5)%32))
	J = g6 - int32(uint32(g6)>>(uint(g5)%32))
	goto cX
cY:
	ha = 16
	hb = bv&65535 - int32(uint32(bv)>>(uint(ha)%32))
	hc = hb - int32(uint32(hb)>>(uint(ha)%32))
	goto cZ
c0:
	hf = 16
	hg = bw&65535 - int32(uint32(bw)>>(uint(hf)%32))
	hh = hg - int32(uint32(hg)>>(uint(hf)%32))
	goto c1
aL:
	hq = 8
	hr = 24
	hs = 16
	kA = int32(uint32(c) >> (uint(hq) % 32))
	kB = int32(uint32(c) >> (uint(hr) % 32))
	kC = int32(uint32(f) >> (uint(hr) % 32))
	kD = int32(uint32(f) >> (uint(hq) % 32))
	kE = c
	kF = f
	kG = int32(uint32(f) >> (uint(hs) % 32))
	kH = int32(uint32(c) >> (uint(hs) % 32))
	goto bU
h:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(hL-1))))
	hO = hN
	hP = qZ<<24 | hM ^ f
	goto aN
i:
	hK = hH - 1
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(hK))))
	hL = hK
	hM = qY<<16 | hI
	hN = hJ
	goto h
j:
	hG = hD - 1
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	hH = hG
	hI = qX<<8 | hE
	hJ = hF
	goto i
k:
	hC = hA - 1
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	hD = hC
	hE = qW
	hF = hB
	goto j
l:
	hz = hx - 1
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	hA = hz
	hB = qV<<24 | hy ^ c
	goto k
m:
	hw = hu - 1
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(hw))))
	hx = hw
	hy = qU<<16 | hv
	goto l
aM:
	ht = g - 1
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(ht))))
	hu = ht
	hv = qT << 8
	goto m
aO:
	hV = 16
	hW = by&65535 - int32(uint32(by)>>(uint(hV)%32))
	bz = hW - int32(uint32(hW)>>(uint(hV)%32))
	goto aP
aQ:
	h0 = 16
	h1 = bA&65535 - int32(uint32(bA)>>(uint(h0)%32))
	bB = h1 - int32(uint32(h1)>>(uint(h0)%32))
	goto aR
aS:
	h5 = 16
	h6 = bC&65535 - int32(uint32(bC)>>(uint(h5)%32))
	bD = h6 - int32(uint32(h6)>>(uint(h5)%32))
	goto aT
aU:
	h9 = 16
	ia = bE&65535 - int32(uint32(bE)>>(uint(h9)%32))
	N = ia - int32(uint32(ia)>>(uint(h9)%32))
	goto aV
aW:
	ie = 16
	ig = bF&65535 - int32(uint32(bF)>>(uint(ie)%32))
	bG = ig - int32(uint32(ig)>>(uint(ie)%32))
	goto aX
aY:
	ik = 16
	il = bH&65535 - int32(uint32(bH)>>(uint(ik)%32))
	bI = il - int32(uint32(il)>>(uint(ik)%32))
	goto aZ
a0:
	ip = 16
	iq = bJ&65535 - int32(uint32(bJ)>>(uint(ip)%32))
	bK = iq - int32(uint32(iq)>>(uint(ip)%32))
	goto a1
a2:
	it = 16
	iu = bL&65535 - int32(uint32(bL)>>(uint(it)%32))
	O = iu - int32(uint32(iu)>>(uint(it)%32))
	goto a3
a4:
	iy = 16
	iz = bM&65535 - int32(uint32(bM)>>(uint(iy)%32))
	bN = iz - int32(uint32(iz)>>(uint(iy)%32))
	goto a5
a6:
	iD = 16
	iE = bO&65535 - int32(uint32(bO)>>(uint(iD)%32))
	bP = iE - int32(uint32(iE)>>(uint(iD)%32))
	goto a7
a8:
	iI = 16
	iJ = bQ&65535 - int32(uint32(bQ)>>(uint(iI)%32))
	bR = iJ - int32(uint32(iJ)>>(uint(iI)%32))
	goto a9
ba:
	iM = 16
	iN = bS&65535 - int32(uint32(bS)>>(uint(iM)%32))
	P = iN - int32(uint32(iN)>>(uint(iM)%32))
	goto bb
bc:
	iR = 16
	iS = bT&65535 - int32(uint32(bT)>>(uint(iR)%32))
	bU = iS - int32(uint32(iS)>>(uint(iR)%32))
	goto bd
be:
	iW = 16
	iX = bV&65535 - int32(uint32(bV)>>(uint(iW)%32))
	bW = iX - int32(uint32(iX)>>(uint(iW)%32))
	goto bf
bg:
	i1 = 16
	i2 = bX&65535 - int32(uint32(bX)>>(uint(i1)%32))
	bY = i2 - int32(uint32(i2)>>(uint(i1)%32))
	goto bh
bi:
	i5 = 16
	i6 = bZ&65535 - int32(uint32(bZ)>>(uint(i5)%32))
	Q = i6 - int32(uint32(i6)>>(uint(i5)%32))
	goto bj
bk:
	ja = 16
	jb = b0&65535 - int32(uint32(b0)>>(uint(ja)%32))
	b1 = jb - int32(uint32(jb)>>(uint(ja)%32))
	goto bl
bm:
	jf = 16
	jg = b2&65535 - int32(uint32(b2)>>(uint(jf)%32))
	b3 = jg - int32(uint32(jg)>>(uint(jf)%32))
	goto bn
bo:
	jk = 16
	jl = b4&65535 - int32(uint32(b4)>>(uint(jk)%32))
	b5 = jl - int32(uint32(jl)>>(uint(jk)%32))
	goto bp
bq:
	jo = 16
	jp = b6&65535 - int32(uint32(b6)>>(uint(jo)%32))
	R = jp - int32(uint32(jp)>>(uint(jo)%32))
	goto br
bs:
	jt = 16
	ju = b7&65535 - int32(uint32(b7)>>(uint(jt)%32))
	b8 = ju - int32(uint32(ju)>>(uint(jt)%32))
	goto bt
bu:
	jy = 16
	jz = b9&65535 - int32(uint32(b9)>>(uint(jy)%32))
	ca = jz - int32(uint32(jz)>>(uint(jy)%32))
	goto bv
bw:
	jD = 16
	jE = cb&65535 - int32(uint32(cb)>>(uint(jD)%32))
	cc = jE - int32(uint32(jE)>>(uint(jD)%32))
	goto bx
by:
	jH = 16
	jI = cd&65535 - int32(uint32(cd)>>(uint(jH)%32))
	S = jI - int32(uint32(jI)>>(uint(jH)%32))
	goto bz
bA:
	jM = 16
	jN = ce&65535 - int32(uint32(ce)>>(uint(jM)%32))
	cf = jN - int32(uint32(jN)>>(uint(jM)%32))
	goto bB
bC:
	jR = 16
	jS = cg&65535 - int32(uint32(cg)>>(uint(jR)%32))
	ch = jS - int32(uint32(jS)>>(uint(jR)%32))
	goto bD
bE:
	jW = 16
	jX = ci&65535 - int32(uint32(ci)>>(uint(jW)%32))
	cj = jX - int32(uint32(jX)>>(uint(jW)%32))
	goto bF
bG:
	j0 = 16
	j1 = ck&65535 - int32(uint32(ck)>>(uint(j0)%32))
	T = j1 - int32(uint32(j1)>>(uint(j0)%32))
	goto bH
bI:
	j5 = 16
	j6 = cl&65535 - int32(uint32(cl)>>(uint(j5)%32))
	cm = j6 - int32(uint32(j6)>>(uint(j5)%32))
	goto bJ
bK:
	ka = 16
	kb = cn&65535 - int32(uint32(cn)>>(uint(ka)%32))
	co = kb - int32(uint32(kb)>>(uint(ka)%32))
	goto bL
bM:
	kf = 16
	kg = cp&65535 - int32(uint32(cp)>>(uint(kf)%32))
	cq = kg - int32(uint32(kg)>>(uint(kf)%32))
	goto bN
bO:
	kj = 16
	kk = cr&65535 - int32(uint32(cr)>>(uint(kj)%32))
	U = kk - int32(uint32(kk)>>(uint(kj)%32))
	goto bP
bQ:
	ko = 16
	kp = cs&65535 - int32(uint32(cs)>>(uint(ko)%32))
	kq = kp - int32(uint32(kp)>>(uint(ko)%32))
	goto bR
bS:
	kt = 16
	ku = ct&65535 - int32(uint32(ct)>>(uint(kt)%32))
	kv = ku - int32(uint32(ku)>>(uint(kt)%32))
	goto bT
o:
	W = l0
	d = l1
	cu = l2
	kI = w
	kJ = x
c2:
	cv = *(*int32)(unsafe.Add(a, uint32(W)))
	X = 16
	kK = -16711936
	s = 8
	cw = int32(uint32((cv^base.I32_rotr(cv, X))&kK)>>(uint(s)%32)) ^ base.I32_rotr(cv, s)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(W+4)))
	cy = int32(uint32((cx^base.I32_rotr(cx, X))&kK)>>(uint(s)%32)) ^ base.I32_rotr(cx, s)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cy
	Y = b + s
	kL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(l3)))
	kN = *(*int32)(unsafe.Add(a, uint32(Y)))
	kO = int32(uint32(kN) >> (uint(X) % 32))
	cz = kM * kO
	if cz != 0 {
		goto c3
	}
	cA = 1 - (kO + kM)
c4:
	ri = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	kR = ri + int32(uint32(kL)>>(uint(X)%32))
	rj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	kT = kL & 65535
	cB = kS * kT
	if cB != 0 {
		goto c5
	}
	cC = 1 - (kS + kT)
c6:
	kW = rj + kN
	kX = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	kY = (cA ^ kR) & 65535
	cD = kX * kY
	if cD != 0 {
		goto c7
	}
	cE = 1 - (kX + kY)
c8:
	k1 = (cC ^ kW + cE) & 65535
	k2 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	cF = k1 * k2
	if cF != 0 {
		goto c9
	}
	Z = 1 - (k1 + k2)
da:
	k5 = Z + cE
	k6 = (Z ^ cA) & 65535
	k7 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	cG = k6 * k7
	if cG != 0 {
		goto db
	}
	cH = 1 - (k6 + k7)
dc:
	rk = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	la = rk + (k5 ^ kW)
	rl = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	lb = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	lc = (k5 ^ cC) & 65535
	cI = lb * lc
	if cI != 0 {
		goto dd
	}
	cJ = 1 - (lb + lc)
de:
	lf = Z ^ kR + rl
	lg = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	lh = (cH ^ la) & 65535
	cK = lg * lh
	if cK != 0 {
		goto df
	}
	cL = 1 - (lg + lh)
dg:
	lk = (cJ ^ lf + cL) & 65535
	ll = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	cM = lk * ll
	if cM != 0 {
		goto dh
	}
	aa = 1 - (lk + ll)
di:
	lo = aa + cL
	lp = (aa ^ cH) & 65535
	lq = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	cN = lp * lq
	if cN != 0 {
		goto dj
	}
	cO = 1 - (lp + lq)
dk:
	rm = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	lt = rm + (lo ^ lf)
	rn = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	lu = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	lv = (lo ^ cJ) & 65535
	cP = lu * lv
	if cP != 0 {
		goto dl
	}
	cQ = 1 - (lu + lv)
dm:
	ly = aa ^ la + rn
	lz = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	lA = (cO ^ lt) & 65535
	cR = lz * lA
	if cR != 0 {
		goto dn
	}
	cS = 1 - (lz + lA)
do:
	lD = (cQ ^ ly + cS) & 65535
	lE = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	cT = lD * lE
	if cT != 0 {
		goto dp
	}
	ab = 1 - (lD + lE)
dq:
	lH = ab + cS
	lI = (ab ^ cO) & 65535
	lJ = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	cU = lI * lJ
	if cU != 0 {
		goto dr
	}
	cV = 1 - (lI + lJ)
ds:
	ro = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	lM = ro + (lH ^ ly)
	rp = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	lN = *(*int32)(unsafe.Add(a, uint32(l3)+84))
	lO = (lH ^ cQ) & 65535
	cW = lN * lO
	if cW != 0 {
		goto dt
	}
	cX = 1 - (lN + lO)
du:
	lR = ab ^ lt + rp
	lS = *(*int32)(unsafe.Add(a, uint32(l3)+88))
	lT = (cV ^ lM) & 65535
	cY = lS * lT
	if cY != 0 {
		goto dv
	}
	cZ = 1 - (lS + lT)
dw:
	lW = (cX ^ lR + cZ) & 65535
	lX = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	c0 = lW * lX
	if c0 != 0 {
		goto dx
	}
	ac = 1 - (lW + lX)
dy:
	l6 = ac + cZ
	l7 = (ac ^ cV) & 65535
	l8 = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	c1 = l7 * l8
	if c1 != 0 {
		goto dz
	}
	c2 = 1 - (l7 + l8)
dA:
	rq = *(*int32)(unsafe.Add(a, uint32(l3)+104))
	mb = rq + (l6 ^ lR)
	rr = *(*int32)(unsafe.Add(a, uint32(l3)+100))
	mc = *(*int32)(unsafe.Add(a, uint32(l3)+108))
	md = (l6 ^ cX) & 65535
	c3 = mc * md
	if c3 != 0 {
		goto dB
	}
	c4 = 1 - (mc + md)
dC:
	mg = ac ^ lM + rr
	mh = *(*int32)(unsafe.Add(a, uint32(l3)+112))
	mi = (c2 ^ mb) & 65535
	c5 = mh * mi
	if c5 != 0 {
		goto dD
	}
	c6 = 1 - (mh + mi)
dE:
	ml = (c4 ^ mg + c6) & 65535
	mm = *(*int32)(unsafe.Add(a, uint32(l3)+116))
	c7 = ml * mm
	if c7 != 0 {
		goto dF
	}
	ad = 1 - (ml + mm)
dG:
	mp = ad + c6
	mq = (ad ^ c2) & 65535
	mr = *(*int32)(unsafe.Add(a, uint32(l3)+120))
	c8 = mq * mr
	if c8 != 0 {
		goto dH
	}
	c9 = 1 - (mq + mr)
dI:
	rs = *(*int32)(unsafe.Add(a, uint32(l3)+128))
	mu = rs + (mp ^ mg)
	rt = *(*int32)(unsafe.Add(a, uint32(l3)+124))
	mv = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	mw = (mp ^ c4) & 65535
	da = mv * mw
	if da != 0 {
		goto dJ
	}
	db = 1 - (mv + mw)
dK:
	mz = ad ^ mb + rt
	mA = *(*int32)(unsafe.Add(a, uint32(l3)+136))
	mB = (c9 ^ mu) & 65535
	dc = mA * mB
	if dc != 0 {
		goto dL
	}
	dd = 1 - (mA + mB)
dM:
	mE = (db ^ mz + dd) & 65535
	mF = *(*int32)(unsafe.Add(a, uint32(l3)+140))
	de = mE * mF
	if de != 0 {
		goto dN
	}
	ae = 1 - (mE + mF)
dO:
	mI = ae + dd
	mJ = (ae ^ c9) & 65535
	mK = *(*int32)(unsafe.Add(a, uint32(l3)+144))
	df = mJ * mK
	if df != 0 {
		goto dP
	}
	dg = 1 - (mJ + mK)
dQ:
	ru = *(*int32)(unsafe.Add(a, uint32(l3)+152))
	mN = ru + (mI ^ mz)
	rv = *(*int32)(unsafe.Add(a, uint32(l3)+148))
	mO = *(*int32)(unsafe.Add(a, uint32(l3)+156))
	mP = (mI ^ db) & 65535
	dh = mO * mP
	if dh != 0 {
		goto dR
	}
	di = 1 - (mO + mP)
dS:
	mS = ae ^ mu + rv
	mT = *(*int32)(unsafe.Add(a, uint32(l3)+160))
	mU = (dg ^ mN) & 65535
	dj = mT * mU
	if dj != 0 {
		goto dT
	}
	dk = 1 - (mT + mU)
dU:
	mX = (di ^ mS + dk) & 65535
	mY = *(*int32)(unsafe.Add(a, uint32(l3)+164))
	dl = mX * mY
	if dl != 0 {
		goto dV
	}
	af = 1 - (mX + mY)
dW:
	m1 = af + dk
	m2 = (af ^ dg) & 65535
	m3 = *(*int32)(unsafe.Add(a, uint32(l3)+168))
	dm = m2 * m3
	if dm != 0 {
		goto dX
	}
	dn = 1 - (m2 + m3)
dY:
	rw = *(*int32)(unsafe.Add(a, uint32(l3)+176))
	m6 = rw + (m1 ^ mS)
	rx = *(*int32)(unsafe.Add(a, uint32(l3)+172))
	m7 = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	m8 = (m1 ^ di) & 65535
	do = m7 * m8
	if do != 0 {
		goto dZ
	}
	dp = 1 - (m7 + m8)
d0:
	nb = af ^ mN + rx
	nc = *(*int32)(unsafe.Add(a, uint32(l3)+184))
	nd = (dn ^ m6) & 65535
	dq = nc * nd
	if dq != 0 {
		goto d1
	}
	dr = 1 - (nc + nd)
d2:
	ng = (dp ^ nb + dr) & 65535
	nh = *(*int32)(unsafe.Add(a, uint32(l3)+188))
	ds = ng * nh
	if ds != 0 {
		goto d3
	}
	ag = 1 - (ng + nh)
d4:
	nk = ag + dr
	nl = (ag ^ dn) & 65535
	nm = *(*int32)(unsafe.Add(a, uint32(l3)+192))
	dt = nl * nm
	if dt != 0 {
		goto d5
	}
	np = 1 - (nl + nm)
d6:
	ry = *(*int32)(unsafe.Add(a, uint32(l3)+200))
	rz = *(*int32)(unsafe.Add(a, uint32(l3)+196))
	nq = *(*int32)(unsafe.Add(a, uint32(l3)+204))
	nr = (nk ^ dp) & 65535
	du = nq * nr
	if du != 0 {
		goto d7
	}
	nu = 1 - (nr + nq)
d8:
	nv = 65535
	nw = 16
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = nu&nv | (ry+(ag^m6))<<(uint(nw)%32)
	*(*int32)(unsafe.Add(a, uint32(Y))) = (rz+(nk^nb))&nv | np<<(uint(nw)%32)
	rA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = kI ^ rA
	*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(ah)
	rB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ai = kJ ^ rB
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(ai)
	t = 8
	rC = int32(uint32(ah) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(rC)
	nx = 16
	rD = int32(uint32(ah) >> (uint(nx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+5))) = uint8(rD)
	ny = 24
	rE = int32(uint32(ah) >> (uint(ny) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+4))) = uint8(rE)
	rF = int32(uint32(ai) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+2))) = uint8(rF)
	rG = int32(uint32(ai) >> (uint(nx) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d+1))) = uint8(rG)
	rH = int32(uint32(ai) >> (uint(ny) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(rH)
	nz = W + t
	nA = d + t
	nB = cu - t
	if 15 < uint32(cu) {
		W = nz
		d = nA
		cu = nB
		kI = cy
		kJ = cw
		goto c2
	}
	dv = nz
	nC = nA
	aj = nB
	dw = cy
	dx = cw
	goto p
c3:
	kP = 16
	kQ = cz&65535 - int32(uint32(cz)>>(uint(kP)%32))
	cA = kQ - int32(uint32(kQ)>>(uint(kP)%32))
	goto c4
c5:
	kU = 16
	kV = cB&65535 - int32(uint32(cB)>>(uint(kU)%32))
	cC = kV - int32(uint32(kV)>>(uint(kU)%32))
	goto c6
c7:
	kZ = 16
	k0 = cD&65535 - int32(uint32(cD)>>(uint(kZ)%32))
	cE = k0 - int32(uint32(k0)>>(uint(kZ)%32))
	goto c8
c9:
	k3 = 16
	k4 = cF&65535 - int32(uint32(cF)>>(uint(k3)%32))
	Z = k4 - int32(uint32(k4)>>(uint(k3)%32))
	goto da
db:
	k8 = 16
	k9 = cG&65535 - int32(uint32(cG)>>(uint(k8)%32))
	cH = k9 - int32(uint32(k9)>>(uint(k8)%32))
	goto dc
dd:
	ld = 16
	le = cI&65535 - int32(uint32(cI)>>(uint(ld)%32))
	cJ = le - int32(uint32(le)>>(uint(ld)%32))
	goto de
df:
	li = 16
	lj = cK&65535 - int32(uint32(cK)>>(uint(li)%32))
	cL = lj - int32(uint32(lj)>>(uint(li)%32))
	goto dg
dh:
	lm = 16
	ln = cM&65535 - int32(uint32(cM)>>(uint(lm)%32))
	aa = ln - int32(uint32(ln)>>(uint(lm)%32))
	goto di
dj:
	lr = 16
	ls = cN&65535 - int32(uint32(cN)>>(uint(lr)%32))
	cO = ls - int32(uint32(ls)>>(uint(lr)%32))
	goto dk
dl:
	lw = 16
	lx = cP&65535 - int32(uint32(cP)>>(uint(lw)%32))
	cQ = lx - int32(uint32(lx)>>(uint(lw)%32))
	goto dm
dn:
	lB = 16
	lC = cR&65535 - int32(uint32(cR)>>(uint(lB)%32))
	cS = lC - int32(uint32(lC)>>(uint(lB)%32))
	goto do
dp:
	lF = 16
	lG = cT&65535 - int32(uint32(cT)>>(uint(lF)%32))
	ab = lG - int32(uint32(lG)>>(uint(lF)%32))
	goto dq
dr:
	lK = 16
	lL = cU&65535 - int32(uint32(cU)>>(uint(lK)%32))
	cV = lL - int32(uint32(lL)>>(uint(lK)%32))
	goto ds
dt:
	lP = 16
	lQ = cW&65535 - int32(uint32(cW)>>(uint(lP)%32))
	cX = lQ - int32(uint32(lQ)>>(uint(lP)%32))
	goto du
dv:
	lU = 16
	lV = cY&65535 - int32(uint32(cY)>>(uint(lU)%32))
	cZ = lV - int32(uint32(lV)>>(uint(lU)%32))
	goto dw
dx:
	lY = 16
	lZ = c0&65535 - int32(uint32(c0)>>(uint(lY)%32))
	ac = lZ - int32(uint32(lZ)>>(uint(lY)%32))
	goto dy
dz:
	l9 = 16
	ma = c1&65535 - int32(uint32(c1)>>(uint(l9)%32))
	c2 = ma - int32(uint32(ma)>>(uint(l9)%32))
	goto dA
dB:
	me = 16
	mf = c3&65535 - int32(uint32(c3)>>(uint(me)%32))
	c4 = mf - int32(uint32(mf)>>(uint(me)%32))
	goto dC
dD:
	mj = 16
	mk = c5&65535 - int32(uint32(c5)>>(uint(mj)%32))
	c6 = mk - int32(uint32(mk)>>(uint(mj)%32))
	goto dE
dF:
	mn = 16
	mo = c7&65535 - int32(uint32(c7)>>(uint(mn)%32))
	ad = mo - int32(uint32(mo)>>(uint(mn)%32))
	goto dG
dH:
	ms = 16
	mt = c8&65535 - int32(uint32(c8)>>(uint(ms)%32))
	c9 = mt - int32(uint32(mt)>>(uint(ms)%32))
	goto dI
dJ:
	mx = 16
	my = da&65535 - int32(uint32(da)>>(uint(mx)%32))
	db = my - int32(uint32(my)>>(uint(mx)%32))
	goto dK
dL:
	mC = 16
	mD = dc&65535 - int32(uint32(dc)>>(uint(mC)%32))
	dd = mD - int32(uint32(mD)>>(uint(mC)%32))
	goto dM
dN:
	mG = 16
	mH = de&65535 - int32(uint32(de)>>(uint(mG)%32))
	ae = mH - int32(uint32(mH)>>(uint(mG)%32))
	goto dO
dP:
	mL = 16
	mM = df&65535 - int32(uint32(df)>>(uint(mL)%32))
	dg = mM - int32(uint32(mM)>>(uint(mL)%32))
	goto dQ
dR:
	mQ = 16
	mR = dh&65535 - int32(uint32(dh)>>(uint(mQ)%32))
	di = mR - int32(uint32(mR)>>(uint(mQ)%32))
	goto dS
dT:
	mV = 16
	mW = dj&65535 - int32(uint32(dj)>>(uint(mV)%32))
	dk = mW - int32(uint32(mW)>>(uint(mV)%32))
	goto dU
dV:
	mZ = 16
	m0 = dl&65535 - int32(uint32(dl)>>(uint(mZ)%32))
	af = m0 - int32(uint32(m0)>>(uint(mZ)%32))
	goto dW
dX:
	m4 = 16
	m5 = dm&65535 - int32(uint32(dm)>>(uint(m4)%32))
	dn = m5 - int32(uint32(m5)>>(uint(m4)%32))
	goto dY
dZ:
	m9 = 16
	na = do&65535 - int32(uint32(do)>>(uint(m9)%32))
	dp = na - int32(uint32(na)>>(uint(m9)%32))
	goto d0
d1:
	ne = 16
	nf = dq&65535 - int32(uint32(dq)>>(uint(ne)%32))
	dr = nf - int32(uint32(nf)>>(uint(ne)%32))
	goto d2
d3:
	ni = 16
	nj = ds&65535 - int32(uint32(ds)>>(uint(ni)%32))
	ag = nj - int32(uint32(nj)>>(uint(ni)%32))
	goto d4
d5:
	nn = 16
	no = dt&65535 - int32(uint32(dt)>>(uint(nn)%32))
	np = no - int32(uint32(no)>>(uint(nn)%32))
	goto d6
d7:
	ns = 16
	nt = du&65535 - int32(uint32(du)>>(uint(ns)%32))
	nu = nt - int32(uint32(nt)>>(uint(ns)%32))
	goto d8
q:
	l = dx
	n = dw
	goto g
r:
	nI = 16
	nJ = dC&65535 - int32(uint32(dC)>>(uint(nI)%32))
	dD = nJ - int32(uint32(nJ)>>(uint(nI)%32))
	goto s
t:
	nN = 16
	nO = dE&65535 - int32(uint32(dE)>>(uint(nN)%32))
	dF = nO - int32(uint32(nO)>>(uint(nN)%32))
	goto u
v:
	nS = 16
	nT = dG&65535 - int32(uint32(dG)>>(uint(nS)%32))
	dH = nT - int32(uint32(nT)>>(uint(nS)%32))
	goto w
x:
	nW = 16
	nX = dI&65535 - int32(uint32(dI)>>(uint(nW)%32))
	am = nX - int32(uint32(nX)>>(uint(nW)%32))
	goto y
z:
	n1 = 16
	n2 = dJ&65535 - int32(uint32(dJ)>>(uint(n1)%32))
	dK = n2 - int32(uint32(n2)>>(uint(n1)%32))
	goto A
B:
	n6 = 16
	n7 = dL&65535 - int32(uint32(dL)>>(uint(n6)%32))
	dM = n7 - int32(uint32(n7)>>(uint(n6)%32))
	goto C
D:
	ob = 16
	oc = dN&65535 - int32(uint32(dN)>>(uint(ob)%32))
	dO = oc - int32(uint32(oc)>>(uint(ob)%32))
	goto E
F:
	of = 16
	og = dP&65535 - int32(uint32(dP)>>(uint(of)%32))
	an = og - int32(uint32(og)>>(uint(of)%32))
	goto G
H:
	ok = 16
	ol = dQ&65535 - int32(uint32(dQ)>>(uint(ok)%32))
	dR = ol - int32(uint32(ol)>>(uint(ok)%32))
	goto I
J:
	op = 16
	oq = dS&65535 - int32(uint32(dS)>>(uint(op)%32))
	dT = oq - int32(uint32(oq)>>(uint(op)%32))
	goto K
L:
	ou = 16
	ov = dU&65535 - int32(uint32(dU)>>(uint(ou)%32))
	dV = ov - int32(uint32(ov)>>(uint(ou)%32))
	goto M
N:
	oy = 16
	oz = dW&65535 - int32(uint32(dW)>>(uint(oy)%32))
	ao = oz - int32(uint32(oz)>>(uint(oy)%32))
	goto O
P:
	oD = 16
	oE = dX&65535 - int32(uint32(dX)>>(uint(oD)%32))
	dY = oE - int32(uint32(oE)>>(uint(oD)%32))
	goto Q
R:
	oI = 16
	oJ = dZ&65535 - int32(uint32(dZ)>>(uint(oI)%32))
	d0 = oJ - int32(uint32(oJ)>>(uint(oI)%32))
	goto S
T:
	oN = 16
	oO = d1&65535 - int32(uint32(d1)>>(uint(oN)%32))
	d2 = oO - int32(uint32(oO)>>(uint(oN)%32))
	goto U
V:
	oR = 16
	oS = d3&65535 - int32(uint32(d3)>>(uint(oR)%32))
	ap = oS - int32(uint32(oS)>>(uint(oR)%32))
	goto W
X:
	oW = 16
	oX = d4&65535 - int32(uint32(d4)>>(uint(oW)%32))
	d5 = oX - int32(uint32(oX)>>(uint(oW)%32))
	goto Y
Z:
	o1 = 16
	o2 = d6&65535 - int32(uint32(d6)>>(uint(o1)%32))
	d7 = o2 - int32(uint32(o2)>>(uint(o1)%32))
	goto aa
ab:
	o6 = 16
	o7 = d8&65535 - int32(uint32(d8)>>(uint(o6)%32))
	d9 = o7 - int32(uint32(o7)>>(uint(o6)%32))
	goto ac
ad:
	pa = 16
	pb = ea&65535 - int32(uint32(ea)>>(uint(pa)%32))
	aq = pb - int32(uint32(pb)>>(uint(pa)%32))
	goto ae
af:
	pf = 16
	pg = eb&65535 - int32(uint32(eb)>>(uint(pf)%32))
	ec = pg - int32(uint32(pg)>>(uint(pf)%32))
	goto ag
ah:
	pk = 16
	pl = ed&65535 - int32(uint32(ed)>>(uint(pk)%32))
	ee = pl - int32(uint32(pl)>>(uint(pk)%32))
	goto ai
aj:
	pp = 16
	pq = ef&65535 - int32(uint32(ef)>>(uint(pp)%32))
	eg = pq - int32(uint32(pq)>>(uint(pp)%32))
	goto ak
al:
	pt = 16
	pu = eh&65535 - int32(uint32(eh)>>(uint(pt)%32))
	ar = pu - int32(uint32(pu)>>(uint(pt)%32))
	goto am
an:
	py = 16
	pz = ei&65535 - int32(uint32(ei)>>(uint(py)%32))
	ej = pz - int32(uint32(pz)>>(uint(py)%32))
	goto ao
ap:
	pD = 16
	pE = ek&65535 - int32(uint32(ek)>>(uint(pD)%32))
	el = pE - int32(uint32(pE)>>(uint(pD)%32))
	goto aq
ar:
	pI = 16
	pJ = em&65535 - int32(uint32(em)>>(uint(pI)%32))
	en = pJ - int32(uint32(pJ)>>(uint(pI)%32))
	goto as
at:
	pM = 16
	pN = eo&65535 - int32(uint32(eo)>>(uint(pM)%32))
	as = pN - int32(uint32(pN)>>(uint(pM)%32))
	goto au
av:
	pR = 16
	pS = ep&65535 - int32(uint32(ep)>>(uint(pR)%32))
	eq = pS - int32(uint32(pS)>>(uint(pR)%32))
	goto aw
ax:
	pW = 16
	pX = er&65535 - int32(uint32(er)>>(uint(pW)%32))
	es = pX - int32(uint32(pX)>>(uint(pW)%32))
	goto ay
az:
	p1 = 16
	p2 = et&65535 - int32(uint32(et)>>(uint(p1)%32))
	eu = p2 - int32(uint32(p2)>>(uint(p1)%32))
	goto aA
aB:
	p5 = 16
	p6 = ev&65535 - int32(uint32(ev)>>(uint(p5)%32))
	at = p6 - int32(uint32(p6)>>(uint(p5)%32))
	goto aC
aD:
	qa = 16
	qb = ew&65535 - int32(uint32(ew)>>(uint(qa)%32))
	qc = qb - int32(uint32(qb)>>(uint(qa)%32))
	goto aE
aF:
	qf = 16
	qg = ex&65535 - int32(uint32(ex)>>(uint(qf)%32))
	qh = qg - int32(uint32(qg)>>(uint(qf)%32))
	goto aG
a:
	r7 = int32(uint32(au) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(qv-1))) = uint8(r7)
	l = dz
	n = dB
	goto g
b:
	qu = qt - 1
	r6 = int32(uint32(au) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(qu))) = uint8(r6)
	qv = qu
	goto a
c:
	qs = qr - 1
	r5 = int32(uint32(au) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(qs))) = uint8(r5)
	qt = qs
	goto b
d:
	qq = qp - 1
	*(*uint8)(unsafe.Add(a, uint32(qq))) = uint8(au)
	qr = qq
	goto c
e:
	qo = qn - 1
	r4 = int32(uint32(ey) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(qo))) = uint8(r4)
	qp = qo
	goto d
f:
	qm = ql - 1
	r3 = int32(uint32(ey) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(qm))) = uint8(r3)
	qn = qm
	goto e
aH:
	qk = j - 1
	r2 = int32(uint32(ey) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(qk))) = uint8(r2)
	ql = qk
	goto f
}
func Fn19921(m *base.Module, l0 int32) {
	a := m.M
	var b, i, o, p, d, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, j, c, k, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, e, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, f, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, g, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, l, n, h, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	_, _, _, _, _, _, _, _, _, _, _, _ = B, D, W, Y, ar, at, aI, aK, a2, a4, bi, bk
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if i == 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+146)))
	Fn19926(m, i, o*5)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	q = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(q) <= uint32(d) {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(r) <= uint32(d) {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(t) {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if j != 0 {
		goto p
	}
q:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	if ac == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	Fn19926(m, ad, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ag) <= uint32(e) {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(ah) <= uint32(e) {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(e) < uint32(aj) {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if f == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ax) <= uint32(f) {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(ay) <= uint32(f) {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(f) < uint32(aA) {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
c:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn19927(m, b, aO, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if g == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(aR) <= uint32(g) {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(aS) <= uint32(g) {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(g) < uint32(aU) {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = g
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if l != 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	if h == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = n
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(a8) <= uint32(l0) {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(a9) <= uint32(l0) {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l0) < uint32(bb) {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
	return
a:
	return
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if v != 0 {
		goto v
	}
	if d == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[74]))
	if x != 0 {
		goto w
	}
x:
	F = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[F].(func(*base.Module, int32))(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
o:
	s = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto b
v:
	Fn19923(m, b, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
w:
	y = *(*int32)(unsafe.Add(a, _consts[76]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 25704416
	C = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = C - z
	D = 25704452
	E = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = E - 1
	goto x
p:
	c = j
y:
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn19927(m, b, H, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(K) <= uint32(c) {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(L) <= uint32(c) {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(O) {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
f:
	if k != 0 {
		c = k
		goto y
	}
	goto q
m:
	S = *(*int32)(unsafe.Add(a, _consts[74]))
	if S != 0 {
		goto A
	}
B:
	aa = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[aa].(func(*base.Module, int32))(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if Q == 0 {
		goto m
	}
	Fn19923(m, b, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
z:
	N = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto f
A:
	T = *(*int32)(unsafe.Add(a, _consts[76]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25704416
	X = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = X - U
	Y = 25704452
	Z = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = Z - 1
	goto B
h:
	al = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if al != 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, _consts[74]))
	if an != 0 {
		goto D
	}
E:
	av = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[av].(func(*base.Module, int32))(m, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto d
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
	goto d
C:
	Fn19923(m, b, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
D:
	ao = *(*int32)(unsafe.Add(a, _consts[76]))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 25704416
	as = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = as - ap
	at = 25704452
	au = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = au - 1
	goto E
i:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if aC != 0 {
		goto F
	}
	aE = *(*int32)(unsafe.Add(a, _consts[74]))
	if aE != 0 {
		goto G
	}
H:
	aM = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[aM].(func(*base.Module, int32))(m, f)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
s:
	az = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	goto c
F:
	Fn19923(m, b, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
G:
	aF = *(*int32)(unsafe.Add(a, _consts[76]))
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 25704416
	aJ = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = aJ - aG
	aK = 25704452
	aL = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = aL - 1
	goto H
j:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if aW != 0 {
		goto I
	}
	aY = *(*int32)(unsafe.Add(a, _consts[74]))
	if aY != 0 {
		goto J
	}
K:
	a6 = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[a6].(func(*base.Module, int32))(m, g)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto e
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = g
	goto e
I:
	Fn19923(m, b, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto e
J:
	aZ = *(*int32)(unsafe.Add(a, _consts[76]))
	a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = 25704416
	a3 = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = a3 - a0
	a4 = 25704452
	a5 = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = a5 - 1
	goto K
l:
	if l != 0 {
		goto L
	}
	be = *(*int32)(unsafe.Add(a, _consts[74]))
	if be != 0 {
		goto M
	}
N:
	bm = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[bm].(func(*base.Module, int32))(m, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	return
u:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	return
L:
	Fn19923(m, b, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	return
M:
	bf = *(*int32)(unsafe.Add(a, _consts[76]))
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = 25704416
	bj = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = bj - bg
	bk = 25704452
	bl = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = bl - 1
	goto N
}
func Fn21418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, b, aC, aD, c, aE, aF, A, L, aG, aH, aI, aJ, aK, N, aL int32
	var aM, aN, aO, aP, aQ, r, O, aR, g, aS, P, Q, R, S, T, U int32
	var j, aT, V, aU, aV, aW, aX, aY, aZ, W, X, a0, a1, s, t, f int32
	var a2, Y, Z, aa, a3, B, e, a4, a5, a6, a7, k, ab, ac, ad, a8 int32
	var a9, ae, ba, bb, l, bc, bd, be, bf, n, af, bg, bh, bi, bj, bk int32
	var ag, bl, bm, bn, bo, o, u, bp, bq, C, ah, ai, h, p, D, br int32
	var aj, ak, al, am, bs, bt, bu, bv, an, E, v, bw, bx, by, bz, bA int32
	var bB, bC, ao, w, ap, bD, bE, F, bF, bG, bH, aq, bI, bJ, bK, bL int32
	var bM, bN, bO, G, ar, as, i, q, H, bP, at, au, av, aw, bQ, bR int32
	var bS, bT, bU, ax, I, x, bV, bW, bX, bY, d int32
	var ay, y, J, bZ, b0, K, z, az, aA, b1, b2 int64
	_, _ = bu, bA
	aB = m.G0
	b = aB - 336
	m.G0 = b
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aC&1 != 0 {
		goto t
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aE)
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+760))
	if ay <= 0 {
		goto u
	}
	y = ay
v:
	aF = Fn21760(m, l1)
	a = m.M
	J = Fn21448(m, l1, aF)
	a = m.M
	if base.B2i32(J != 0)&base.B2i32(J < y) != 0 {
		goto w
	}
	A = l1 + 1056
	Fn22200(m, A)
	a = m.M
	L = c + 184
	bZ = *(*int64)(unsafe.Add(a, uint32(A)))
	b0 = *(*int64)(unsafe.Add(a, uint32(L)))
	K = bZ - b0
	if 9223372036854774 < K {
		goto x
	}
	if K < -9223372036854774 {
		goto y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aI = base.I32_div_s(aG-aH, int32(1000))
	z = base.I64_extend_i32_s(aI) + K*1000
k:
	if y == z {
		goto z
	}
	az = y - z
A:
	if 0 <= az {
		goto B
	}
z:
	Fn21514(m, l1, 8489469, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = 12
b:
	m.G0 = b + 336
	return d
l:
	d = 0
	goto b
t:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aD)
	goto l
u:
	y = 60000
	goto v
B:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if aK&8 == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if N != 0 {
		goto C
	}
D:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if aN <= 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+178)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c + 130
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	Fn21519(m, l1, l0, 8953518, b+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+80))
	O = -1
	aA = 0
	aR = m.G0
	g = aR - 32
	m.G0 = g
	if r&O == O {
		goto E
	}
	if r == -1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 513
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	P = 1
G:
	Q = Fn21856(m, g, P, aA)
	a = m.M
	if Q <= 0 {
		j = Q
		goto m
	}
	if r == -1 {
		goto H
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	S = base.B2i32(R&12289 != 0)
	if R&16896 != 0 {
		goto I
	}
	T = S
J:
	U = T
K:
	j = U
m:
	m.G0 = g + 32
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if aT&8 == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if V != 0 {
		goto L
	}
M:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if aW <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	Fn21519(m, l1, l0, 8422347, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
h:
	if j == -1 {
		goto N
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	W = aZ & 134217728
	if j&1 != 0 {
		goto O
	}
	n = 0
	if W == n {
		d = n
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if af != 0 {
		goto P
	}
Q:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if bi <= 0 {
		d = n
		goto b
	}
	Fn21519(m, l1, l0, 8479402, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	d = n
	goto b
w:
	az = J
	goto A
x:
	z = 9223372036854775807
	goto k
y:
	z = int64(-9223372036854775807 - 1)
	goto k
a:
	return 0
C:
	aL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aL <= 0 {
		goto g
	}
	goto D
E:
	aS = Fn22204(m, aA)
	a = m.M
	j = aS
	goto m
F:
	P = 0
	goto G
H:
	U = 0
	goto K
I:
	T = S | 4
	goto J
L:
	aU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aU <= 0 {
		goto h
	}
	goto M
N:
	Fn21514(m, l1, 8489430, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = 10
	goto b
R:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bk&8 == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ag != 0 {
		goto S
	}
T:
	Fn21517(m, l1, 8596776, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
n:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+237)))
	bo = bn&249 | 4
	*(*uint8)(unsafe.Add(a, uint32(c)+237)) = uint8(bo)
	o = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if o == -1 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u != 0 {
		goto U
	}
V:
	bA = Fn12030(m, o)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bC = int32(*(*int8)(unsafe.Add(a, uint32(l0)+16)))
	*(*int32)(unsafe.Add(a, uint32(bB+bC<<2+216))) = l
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(ao)+84)) = uint8(w)
	*(*uint16)(unsafe.Add(a, uint32(ao)+176)) = uint16(w)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint16)(unsafe.Add(a, uint32(ap)+178)) = uint16(w)
	*(*uint8)(unsafe.Add(a, uint32(ap)+130)) = uint8(w)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+237)))
	bE = bD | 16
	*(*uint8)(unsafe.Add(a, uint32(c)+237)) = uint8(bE)
	F = l1 + 1056
	Fn22200(m, F)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = b2
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	bG = bF | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(bG)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bH&8 == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aq != 0 {
		goto W
	}
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if bK <= 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+176)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	Fn21519(m, l1, l0, 9241506, b+16)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
i:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if bO != 0 {
		goto Y
	}
Z:
	bY = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bY)
	goto l
O:
	if W == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if X != 0 {
		goto aa
	}
ab:
	Fn21517(m, l1, 8596700, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 16
	s = b - -64
	t = b + 60
	f = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if f < 0 {
		goto ac
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[79]))
	if a2 <= f {
		goto ad
	}
	Y = *(*int32)(unsafe.Add(a, _consts[80]))
	if Y == 0 {
		goto ae
	}
	Z = Y + f*20
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 0 <= aa {
		B = aa
		goto q
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+8)))
	if a3 != 1 {
		B = f
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 8
	B = -1
q:
	e = B
j:
	if e < 0 {
		l = -1
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[81]))
	if e < a4 {
		goto af
	}
ag:
	a7 = m.G0
	k = a7 - 16
	m.G0 = k
	ab = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ab
	ac = Fn27789(m, e, 4, k+12)
	a = m.M
	if ac != 0 {
		goto ah
	}
	if s == 0 {
		goto s
	}
	if t == 0 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if ad != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(t))) = 16
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(a8)
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ae = a9
ak:
	m.G0 = k + 16
	l = ae
r:
	if l != -1 {
		goto R
	}
	bc = *(*int32)(unsafe.Add(a, _consts[41]))
	bd = Fn22183(m, bc, b+80, 256)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	Fn21514(m, l1, 8570616, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	d = 10
	goto b
aa:
	a0 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if a0 <= 0 {
		goto p
	}
	goto ab
ac:
	e = f
	goto j
ad:
	e = f
	goto j
ae:
	e = f
	goto j
al:
	ba = Fn12018(m, e, s, t, 24576)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	l = ba
	goto r
af:
	a5 = *(*int32)(unsafe.Add(a, _consts[82]))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+e*12))))
	if a6 != 0 {
		goto al
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[41])) = ac
	ae = ab
	goto ak
ai:
	base.MemoryFill(m, s, int32(0), ad)
	goto aj
P:
	bg = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bg <= 0 {
		d = n
		goto b
	}
	goto Q
S:
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if bl <= 0 {
		goto n
	}
	goto T
U:
	bp = *(*int32)(unsafe.Add(a, uint32(u)+264))
	if bp != 0 {
		goto am
	}
	Fn21720(m, l1, o)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto V
am:
	Fn21720(m, l1, o)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	C = b + 80
	ah = 0
	ai = 16386
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(ah)
	if l1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h == 0 {
		goto c
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+84)))
	if p == 0 {
		goto an
	}
	D = p << 1
ao:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(D+(h+84)))))
	if ai == br {
		goto c
	}
	aj = D - 2
	if aj != 0 {
		D = aj
		goto ao
	}
	if 14 < uint32(p) {
		goto c
	}
	ak = p
ap:
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(h+ak<<(uint(al)%32))+86)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	am = p + al
	*(*uint16)(unsafe.Add(a, uint32(h)+84)) = uint16(am)
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(am)
c:
	bs = *(*int32)(unsafe.Add(a, uint32(u)+268))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+264))
	bu = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, bs, o)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	an = b + 80
	E = int32(*(*uint16)(unsafe.Add(a, uint32(an)+4)))
	if E == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(an)))
	if v == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if bw != 764702 {
		goto d
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(v)+84)))
	if uint32(bx) < uint32(E) {
		goto d
	}
	by = E - 1
	*(*uint16)(unsafe.Add(a, uint32(v)+84)) = uint16(by)
d:
	goto o
an:
	ak = ah
	goto ap
W:
	bI = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bI <= 0 {
		goto i
	}
	goto X
Y:
	G = b + 80
	ar = 0
	as = 16396
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(ar)
	if l1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i == 0 {
		goto e
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i)+84)))
	if q == 0 {
		goto aq
	}
	H = q << 1
ar:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(H+(i+84)))))
	if as == bP {
		goto e
	}
	at = H - 2
	if at != 0 {
		H = at
		goto ar
	}
	if 14 < uint32(q) {
		goto e
	}
	au = q
as:
	av = 1
	*(*uint16)(unsafe.Add(a, uint32(i+au<<(uint(av)%32))+86)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	aw = q + av
	*(*uint16)(unsafe.Add(a, uint32(i)+84)) = uint16(aw)
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(aw)
e:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+372))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, bQ, bR, 1)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ax = b + 80
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+4)))
	if I == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(ax)))
	if x == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)))
	if bV != 764702 {
		goto f
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(x)+84)))
	if uint32(bW) < uint32(I) {
		goto f
	}
	bX = I - 1
	*(*uint16)(unsafe.Add(a, uint32(x)+84)) = uint16(bX)
f:
	if bT != 0 {
		d = 42
		goto b
	}
	goto Z
aq:
	au = ar
	goto as
}
func Fn21721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bh, b, bi, bj, ag, bk, ah, bl, ai, bm, aj, bn, ak, bo, bp, bq int32
	var al, br, am, bs, an, bt, ao, l, n, bu, ap, aq, o, p, bv, ar int32
	var as, at, au, av, aw, t, j, k, bw, ax, q, bx, by, ay, bz, r int32
	var bA, d, c, u, bB, bC, bD, bE, az, e, aA, aB, aC, v, w, aD int32
	var x, y, z, aE, aF, A, aG, bF, f, aH, aI, aJ, B, C, aK, D int32
	var E, F, aL, aM, G, aN, H, aO, aP, bG, aQ, g, aR, aS, aT, I int32
	var J, aU, K, L, N, aV, aW, O, P, bH, h, aX, aY, aZ, Q, R int32
	var a0, S, T, U, a1, a2, V, a3, W, X, a4, bI, bJ, bK, a5, i int32
	var a6, a7, a8, Y, Z, a9, aa, ab, ac, ba, bb, ad, bL, bM, ae, bN int32
	var bO, bc, bP, bd, bQ, be, bR, bS, bf, bT, bg, af, s, bU, bV, bW int32
	var bX int32
	_, _ = bu, bv
	bh = m.G0
	b = bh - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	bi = Fn21401(m, b+8, l0, 12, b+4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	if l0 == 0 {
		goto a
	}
	if bi == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	if l1 <= 10001 {
		goto q
	}
	switch l1 - 10002 {
	case 0:
		goto r
	case 1, 2, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16:
		goto e
	case 3:
		goto s
	case 9, 10:
		goto a
	case 13:
		goto t
	case 17:
		goto u
	default:
	}
	switch l1 - 20001 {
	case 0:
		goto v
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16:
		goto e
	case 3:
		goto w
	case 13:
		goto x
	case 17:
		goto y
	default:
	}
	if uint32(l1-30009) < 2 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6
a:
	bg = b + 8
	af = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+4)))
	if af == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(bg)))
	if s == 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(s)))
	if bU != 764702 {
		goto c
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(s)+84)))
	if uint32(bV) < uint32(af) {
		goto c
	}
	bW = af - 1
	*(*uint16)(unsafe.Add(a, uint32(s)+84)) = uint16(bW)
c:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.G0 = b + 16
	return bX
b:
	return 0
z:
	be = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = be + 4
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+488)))
	bS = *(*int32)(unsafe.Add(a, uint32(be)))
	if bS != 0 {
		goto A
	}
	bf = 0
B:
	bT = bR&65279 | bf
	*(*uint16)(unsafe.Add(a, uint32(l0)+488)) = uint16(bT)
	goto a
u:
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = bQ
	goto a
y:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc + 4
	bP = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = bP
	goto a
C:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw&1 != 0 {
		goto D
	}
	t = aw
E:
	if t&4 != 0 {
		goto F
	}
G:
	if t&2 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bA = m.G0
	d = bA - 16
	m.G0 = d
	c = l0 + 368
	if c == 0 {
		goto d
	}
	if r == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if u == 0 {
		goto g
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bB&32 == 0 {
		goto g
	}
	Fn21497(m, u, r)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
g:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	bE = bD | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(bE)
	az = d + 4
	*(*int64)(unsafe.Add(a, uint32(az)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(az))) = c
	e = d + 4
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aC != 0 {
		goto H
	}
I:
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if uint32(aD) <= uint32(w) {
		goto h
	}
	x = aB + w<<2
	y = w
J:
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if z != 0 {
		goto K
	}
	aE = y + 1
	if aD != aE {
		x = x + 4
		y = aE
		goto J
	}
h:
	aF = 0
L:
	A = aF
M:
	if A != 0 {
		goto N
	}
O:
	aQ = d + 4
	*(*int64)(unsafe.Add(a, uint32(aQ)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c
	g = d + 4
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aT != 0 {
		goto P
	}
Q:
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	if uint32(aU) <= uint32(J) {
		goto i
	}
	K = aS + J<<2
	L = J
R:
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	if N != 0 {
		goto S
	}
	aV = L + 1
	if aU != aV {
		K = K + 4
		L = aV
		goto R
	}
i:
	aW = 0
T:
	O = aW
U:
	if O == 0 {
		goto j
	}
	P = O
k:
	bH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	h = d + 4
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aZ != 0 {
		goto V
	}
W:
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if uint32(a0) <= uint32(R) {
		goto l
	}
	S = aY + R<<2
	T = R
X:
	U = *(*int32)(unsafe.Add(a, uint32(S)))
	if U != 0 {
		goto Y
	}
	a1 = T + 1
	if a0 != a1 {
		S = S + 4
		T = a1
		goto X
	}
l:
	a2 = 0
Z:
	V = a2
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if a3 == 0 {
		goto ab
	}
	W = a3
ac:
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(X)+444))
	if bI == 0 {
		goto ad
	}
ae:
	if a4 != 0 {
		W = a4
		goto ac
	}
ab:
	if V != 0 {
		P = V
		goto k
	}
j:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	bM = bL & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(bM)
	ae = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ae == 0 {
		goto d
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if bN&32 == 0 {
		goto d
	}
	Fn21499(m, ae, r)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
d:
	m.G0 = d + 16
	goto a
af:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 4
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at <= 0 {
		goto ag
	}
	au = at
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au
	goto a
ai:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 4
	o = *(*int32)(unsafe.Add(a, uint32(aq)))
	p = 0
	bv = base.B2i32(p <= o)
	if p <= o {
		goto aj
	}
	ar = p
ak:
	*(*int32)(unsafe.Add(a, uint32(l0+452))) = ar
	if p <= o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 10
	goto a
al:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 4
	l = *(*int32)(unsafe.Add(a, uint32(ao)))
	n = 0
	bu = base.B2i32(n <= l)
	if n <= l {
		goto am
	}
	ap = n
an:
	*(*int32)(unsafe.Add(a, uint32(l0+448))) = ap
	if n <= l {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 10
	goto a
ao:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = an + 4
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = bt
	goto a
s:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 4
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(l0)+460)) = bs
	goto a
w:
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 4
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(l0)+456)) = br
	goto a
ap:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 4
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+488)))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	bq = bo&65533 | bp&2
	*(*uint16)(unsafe.Add(a, uint32(l0)+488)) = uint16(bq)
	goto a
q:
	switch l1 - 3 {
	case 0:
		goto ap
	default:
		goto e
	case 3:
		goto ao
	case 4:
		goto al
	case 5, 17:
		goto a
	case 10:
		goto ai
	case 13:
		goto af
	case 14:
		goto C
	case 18:
		goto z
	}
t:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 4
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = bn
	goto a
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 4
	bm = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bm
	goto a
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 4
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = bl
	goto a
v:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 4
	bk = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bk
	goto a
am:
	ap = l
	goto an
aj:
	ar = o
	goto ak
ag:
	au = 100
	goto ah
D:
	t = 6
	goto E
F:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	k = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if k == 0 {
		goto m
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if bw&8 == 0 {
		goto m
	}
	q = k + 128
aq:
	if k == 0 {
		goto n
	}
	if q != k+128 {
		goto n
	}
	Fn21498(m, j, 3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
n:
	Fn21553(m, q)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if ay == 0 {
		goto f
	}
	if q != ay+128 {
		goto f
	}
	Fn21500(m, j, 3)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
f:
	goto G
m:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if ax == 0 {
		goto f
	}
	q = ax + 164
	goto aq
H:
	v = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	if v != 0 {
		aF = v
		goto L
	}
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y + 1
	A = z
	goto M
N:
	aG = A
ar:
	bF = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	f = d + 4
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aJ != 0 {
		goto as
	}
at:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if uint32(aK) <= uint32(C) {
		goto o
	}
	D = aI + C<<2
	E = C
au:
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if F != 0 {
		goto av
	}
	aL = E + 1
	if aK != aL {
		D = D + 4
		E = aL
		goto au
	}
o:
	aM = 0
aw:
	G = aM
ax:
	aN = *(*int32)(unsafe.Add(a, uint32(bF)))
	if aN != 0 {
		goto ay
	}
az:
	if G != 0 {
		aG = G
		goto ar
	}
	goto O
as:
	B = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	if B != 0 {
		aM = B
		goto aw
	}
	goto at
av:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E + 1
	G = F
	goto ax
ay:
	H = aN
aA:
	aO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(aO)+440))
	*(*int32)(unsafe.Add(a, uint32(aO)+440)) = bG | 1048576
	if aP != 0 {
		H = aP
		goto aA
	}
	goto az
P:
	I = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	if I != 0 {
		aW = I
		goto T
	}
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L + 1
	O = N
	goto U
V:
	Q = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	if Q != 0 {
		a2 = Q
		goto Z
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T + 1
	V = U
	goto aa
aB:
	Fn21473(m, c, r, X, 0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	a5 = d + 4
	*(*int64)(unsafe.Add(a, uint32(a5)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(a5))) = c
	i = d + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 == 0 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if a8 != 0 {
		goto aC
	}
aD:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if uint32(a9) <= uint32(Z) {
		goto p
	}
	aa = a7 + Z<<2
	ab = Z
aE:
	ac = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ac != 0 {
		goto aF
	}
	ba = ab + 1
	if a9 != ba {
		aa = aa + 4
		ab = ba
		goto aE
	}
p:
	bb = 0
aG:
	ad = bb
aH:
	if ad != 0 {
		P = ad
		goto k
	}
	goto j
ad:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+442)))
	if bJ&16 != 0 {
		goto aB
	}
	goto ae
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	if Y != 0 {
		bb = Y
		goto aG
	}
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab + 1
	ad = ac
	goto aH
A:
	bf = 256
	goto B
}
func Fn22776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aw, ax, ay, y, c, e, f, b, z, A, B, az, aA, aB, aC, C int32
	var h, aD, aE, D, aF, aG, aH, aI, aJ, aK, E, F, i, j, G, H int32
	var I, aL, aM, k, aN, aO, J, aP, aQ, aR, aS, aT, aU, K, L, aV int32
	var aW, N, l, n, O, P, Q, aX, aY, o, aZ, a0, R, a1, a2, a3 int32
	var a4, a5, a6, S, T, a7, a8, U, p, q, V, W, X, a9, ba, r int32
	var bb, bc, Y, bd, be, bf, bg, bh, bi, Z, aa, bj, bk, ab, s, t int32
	var bl, ac, ad, ae, bm, bn, u, bo, bp, af, bq, br, bs, bt, bu, bv int32
	var ag, ah, bw, bx, ai, v, w, d, by, x, aj, ak, al, am, an, ao int32
	var bz, bA, ap, bB, g, aq, ar, as, at, au, bC, bD, av int32
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+124))
	if ax == 8 {
		goto h
	}
	c = 1
i:
	e = c << 1
	f = c << 15
	b = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l2)+16)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+48)))
	if (z|A)&65535 != 0 {
		h = A
		goto b
	}
	B = 0
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+80)))
	if az != 0 {
		h = B
		goto b
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+112)))
	if aA != 0 {
		h = B
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	C = aB * (e * aC)
	i = C
	j = C
j:
	G = int32(*(*int16)(unsafe.Add(a, uint32(l2)+18)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+50)))
	if (G|H)&65535 != 0 {
		k = H
		goto d
	}
	I = 0
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+82)))
	if aL != 0 {
		k = I
		goto d
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+114)))
	if aM == 0 {
		goto k
	}
	k = I
d:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	J = aN*(f*aO) | 8192
	aP = int32(*(*int16)(unsafe.Add(a, uint32(l2)+82)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l2)+114)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+228))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	K = (aP*aQ*6967 + aR*aS*-5906 + aT*base.I32_extend16_s(k)*-10426 + G*aU*29692) * c
	L = 14
	l = (J - K) >> (uint(L) % 32)
	n = (J + K) >> (uint(L) % 32)
l:
	O = int32(*(*int16)(unsafe.Add(a, uint32(l2)+22)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+54)))
	if (O|P)&65535 != 0 {
		o = P
		goto e
	}
	Q = 0
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+86)))
	if aX != 0 {
		o = Q
		goto e
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+118)))
	if aY == 0 {
		goto m
	}
	o = Q
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+6)))
	R = aZ*(f*a0) | 8192
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+86)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+118)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = (a1*a2*6967 + a3*a4*-5906 + a5*base.I32_extend16_s(o)*-10426 + O*a6*29692) * c
	T = 14
	p = (R - S) >> (uint(T) % 32)
	q = (R + S) >> (uint(T) % 32)
n:
	V = int32(*(*int16)(unsafe.Add(a, uint32(l2)+26)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+58)))
	if (V|W)&65535 != 0 {
		r = W
		goto f
	}
	X = 0
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+90)))
	if a9 != 0 {
		r = X
		goto f
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+122)))
	if ba == 0 {
		goto o
	}
	r = X
f:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(l2)+10)))
	Y = bb*(f*bc) | 8192
	bd = int32(*(*int16)(unsafe.Add(a, uint32(l2)+90)))
	be = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bf = int32(*(*int16)(unsafe.Add(a, uint32(l2)+122)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z = (bd*be*6967 + bf*bg*-5906 + bh*base.I32_extend16_s(r)*-10426 + V*bi*29692) * c
	aa = 14
	s = (Y - Z) >> (uint(aa) % 32)
	t = (Z + Y) >> (uint(aa) % 32)
p:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l2)+30)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+62)))
	if (ac|ad)&65535 != 0 {
		u = ad
		goto g
	}
	ae = 0
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+94)))
	if bm != 0 {
		u = ae
		goto g
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+126)))
	if bn == 0 {
		goto q
	}
	u = ae
g:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bp = int32(*(*int16)(unsafe.Add(a, uint32(l2)+14)))
	af = bo*(f*bp) | 8192
	bq = int32(*(*int16)(unsafe.Add(a, uint32(l2)+94)))
	br = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bs = int32(*(*int16)(unsafe.Add(a, uint32(l2)+126)))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ag = (bq*br*6967 + bs*bt*-5906 + bu*base.I32_extend16_s(u)*-10426 + ac*bv*29692) * c
	ah = 14
	v = (af - ag) >> (uint(ah) % 32)
	w = (ag + af) >> (uint(ah) % 32)
r:
	d = bl + 4096
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = by + l4<<1
	if n != 0 {
		goto a
	}
	if q != 0 {
		goto a
	}
	if t != 0 {
		goto a
	}
	if w != 0 {
		goto a
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(d+int32(uint32(j+8)>>3)&32766))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(aj)
	ap = aj
s:
	*(*uint16)(unsafe.Add(a, uint32(x)+2)) = uint16(ap)
	bB = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	g = bB + l4<<1
	if l != 0 {
		goto c
	}
	if p != 0 {
		goto c
	}
	if s != 0 {
		goto c
	}
	if v == 0 {
		goto t
	}
c:
	aq = i<<15 + 262144
	ar = v*-5906 + l*29692 + s*6967 + p*-10426
	as = 19
	at = 1
	au = 32766
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(d+(aq+ar)>>(uint(as)%32)<<(uint(at)%32)&au))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bC)
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(d+(aq-ar)>>(uint(as)%32)<<(uint(at)%32)&au))))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(bD)
	return
h:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if ay == 12 {
		goto u
	}
	y = 1
v:
	c = y
	goto i
u:
	y = 16
	goto v
b:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	D = aD*(f*aE) | 8192
	aF = int32(*(*int16)(unsafe.Add(a, uint32(l2)+80)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(l2)+112)))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+224))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = (aF*aG*6967 + aH*aI*-5906 + aJ*base.I32_extend16_s(h)*-10426 + z*aK*29692) * c
	F = 14
	i = (D - E) >> (uint(F) % 32)
	j = (E + D) >> (uint(F) % 32)
	goto j
k:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	N = aV * (e * aW)
	l = N
	n = N
	goto l
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+6)))
	U = a7 * (e * a8)
	p = U
	q = U
	goto n
o:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(l2)+10)))
	ab = bj * (e * bk)
	s = ab
	t = ab
	goto p
q:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bx = int32(*(*int16)(unsafe.Add(a, uint32(l2)+14)))
	ai = bw * (e * bx)
	v = ai
	w = ai
	goto r
a:
	ak = j<<15 + 262144
	al = w*-5906 + n*29692 + t*6967 + q*-10426
	am = 19
	an = 1
	ao = 32766
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(d+(ak+al)>>(uint(am)%32)<<(uint(an)%32)&ao))))
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bz)
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(d+(ak-al)>>(uint(am)%32)<<(uint(an)%32)&ao))))
	ap = bA
	goto s
t:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(d+int32(uint32(i+8)>>3)&32766))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(av)
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(av)
	return
}
func Fn24267(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, z, A, B, k, C, d, D, E, l, f, n, c, F, G, o int32
	var g, p, H, q, I, r, b, J, K, s, e, t, L, h, N, u int32
	var v, w, O, P, x, i, Q, R, S, y int32
	_ = A
	j = 0
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z <= j {
		goto e
	}
f:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	return
e:
	A = Fn26720(m, l0+24, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+28)))
	if k&17 != 0 {
		d = j
		goto c
	}
	if k&2 != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = C
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	l = *(*int32)(unsafe.Add(a, uint32(E)+16))
	f = 1
	n = int32(uint32(l)>>(uint(f)%32)) & f
	if l&f == 0 {
		goto h
	}
	b = Fn25472(m, 480)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 0
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(e)
	t = 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 23944864
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	if s < e {
		goto i
	}
	u = s >> 5
j:
	v = 1
	w = d + u<<(uint(v)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 24309316
	*(*uint8)(unsafe.Add(a, uint32(b)+472)) = uint8(v)
	O = *(*int32)(unsafe.Add(a, uint32(h)+24))
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = O
	x = b
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		goto l
	}
d:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto f
a:
	return
g:
	d = l0 + 30
	goto c
h:
	c = Fn25472(m, 392)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+372)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = 0
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(g)
	p = 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 23944792
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	if o < g {
		goto m
	}
	r = o >> 5
n:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = d + r<<1
	x = c
	goto k
m:
	r = G
	goto n
i:
	u = K
	goto j
l:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.T0[R].(func(*base.Module, int32))(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn25653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, ac, b, ad, C, ae, l, af, d, D, e, E, ag, ah, ai, aj int32
	var F, n, ak, i, G, H, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, c, aC, I, aD, aE, aF, aG, aH, aI int32
	var j, aJ, J, o, K, aK, s, L, t, p, N, aL, aM, O, P, aN int32
	var aO, q, aP, r, aQ, aR, Q, aS, u, v, w, R, S, T, x, U int32
	var y, V, W, aT, aU, X, Y, Z, aa, ab, aV, aW, aX, h, f, g int32
	var aY, aZ, z, A, a0, B int32
	_, _ = ag, ai
	k = 0
	ac = m.G0
	b = ac - 304
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l6)))
	if k < ad {
		B = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	C = Fn26851(m, l0, l1, b+300)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if 0 < l {
		goto m
	}
	switch l + 128 {
	case 0:
		goto n
	case 1:
		goto g
	default:
	}
h:
	d = C
	D = k
o:
	e = b + 188
	base.MemoryFill(m, e, int32(0), int32(112))
	E = b + 76
	base.MemoryFill(m, E, int32(0), int32(112))
	ag = Fn26853(m, d, l2, e, b+300)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if l3 != 0 {
		goto p
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if 0 < F {
		t = F
		p = D
		goto e
	}
	n = Fn26852(m, e, l4, l5, b+300)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	i = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if G <= i {
		h = i
		f = d
		g = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = G
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = H
	al = Fn28015(m, l2, 8550239)
	a = m.M
	if al == H {
		goto r
	}
	aD = Fn28015(m, l2, 8551572)
	a = m.M
	if aD != 0 {
		h = i
		f = d
		g = n
		goto c
	}
	aE = Fn28015(m, l4, 8677044)
	a = m.M
	if aE == 0 {
		j = 24300192
		goto d
	}
	aF = Fn28015(m, l4, 8424845)
	a = m.M
	if aF == 0 {
		goto s
	}
	aG = Fn28015(m, l4, 8730247)
	a = m.M
	if aG == 0 {
		goto t
	}
	aH = Fn28015(m, l4, 8424842)
	a = m.M
	if aH == 0 {
		goto u
	}
	aI = Fn28015(m, l4, 8634440)
	a = m.M
	if aI != 0 {
		J = l4
		goto v
	}
	j = 24300208
d:
	aJ = *(*int32)(unsafe.Add(a, uint32((j-24300192)<<14>>16<<2)+uint32(_consts[83])))
	J = aJ
v:
	o = J
w:
	if o == 0 {
		goto i
	}
	if l4 == o {
		goto i
	}
	K = Fn26852(m, e, o, l5, b+300)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if 0 < s {
		t = s
		p = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = s
	h = i
	f = d
	g = K
c:
	Fn26834(m, E)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	Fn26834(m, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if h != 0 {
		d = f
		D = g
		goto o
	}
	z = f
	A = g
x:
	if z == 0 {
		B = A
		goto f
	}
	Fn26834(m, z)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	B = A
f:
	m.G0 = b + 304
	return B
b:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(l6))) = l
	z = C
	A = k
	goto x
g:
	*(*int32)(unsafe.Add(a, uint32(l6))) = l
	goto h
n:
	af = *(*int32)(unsafe.Add(a, uint32(l6)))
	if af == -127 {
		goto h
	}
	goto g
p:
	ai = Fn26853(m, e, l3, e, b+300)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(l6))) = t
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = N
	aL = Fn26852(m, e, 8726196, b+72, b+300)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if 0 < O {
		goto y
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 25
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(P)
	aN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn25471(m, b+16, aL, aN, b+300)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	q = b + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = l1
	if l1 == 0 {
		goto z
	}
	aP = Fn28022(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aP
A:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r != aQ {
		goto B
	}
	if r != 0 {
		goto C
	}
D:
	Y = d
	Z = 5
E:
	*(*int32)(unsafe.Add(a, uint32(l6))) = Z
	aa = Y
	ab = 0
F:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if aV != 0 {
		goto G
	}
j:
	h = ab
	f = aa
	g = p
	goto c
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if L <= 0 {
		h = i
		f = d
		g = n
		goto c
	}
	t = L
	p = n
	goto e
r:
	am = Fn28015(m, l4, 9076948)
	a = m.M
	if am == 0 {
		c = 24300032
		goto a
	}
	an = Fn28015(m, l4, 9018900)
	a = m.M
	if an == 0 {
		goto H
	}
	ao = Fn28015(m, l4, 9052625)
	a = m.M
	if ao == 0 {
		goto I
	}
	ap = Fn28015(m, l4, 9126276)
	a = m.M
	if ap == 0 {
		goto J
	}
	aq = Fn28015(m, l4, 9013211)
	a = m.M
	if aq == 0 {
		goto K
	}
	ar = Fn28015(m, l4, 9014712)
	a = m.M
	if ar == 0 {
		goto L
	}
	as = Fn28015(m, l4, 9018556)
	a = m.M
	if as == 0 {
		goto M
	}
	at = Fn28015(m, l4, 9092878)
	a = m.M
	if at == 0 {
		goto N
	}
	au = Fn28015(m, l4, 9092692)
	a = m.M
	if au == 0 {
		goto O
	}
	av = Fn28015(m, l4, 9018747)
	a = m.M
	if av == 0 {
		goto P
	}
	aw = Fn28015(m, l4, 9065098)
	a = m.M
	if aw == 0 {
		goto Q
	}
	ax = Fn28015(m, l4, 9086251)
	a = m.M
	if ax == 0 {
		goto R
	}
	ay = Fn28015(m, l4, 9119604)
	a = m.M
	if ay == 0 {
		goto S
	}
	az = Fn28015(m, l4, 9119342)
	a = m.M
	if az == 0 {
		goto T
	}
	aA = Fn28015(m, l4, 9018703)
	a = m.M
	if aA == 0 {
		goto U
	}
	aB = Fn28015(m, l4, 9053574)
	a = m.M
	if aB != 0 {
		I = l4
		goto V
	}
	c = 24300092
a:
	aC = *(*int32)(unsafe.Add(a, uint32((c-24300032)<<14>>16<<2)+uint32(_consts[84])))
	I = aC
V:
	o = I
	goto w
H:
	c = 24300036
	goto a
I:
	c = 24300040
	goto a
J:
	c = 24300044
	goto a
K:
	c = 24300048
	goto a
L:
	c = 24300052
	goto a
M:
	c = 24300056
	goto a
N:
	c = 24300060
	goto a
O:
	c = 24300064
	goto a
P:
	c = 24300068
	goto a
Q:
	c = 24300072
	goto a
R:
	c = 24300076
	goto a
S:
	c = 24300080
	goto a
T:
	c = 24300084
	goto a
U:
	c = 24300088
	goto a
s:
	j = 24300196
	goto d
t:
	j = 24300200
	goto d
u:
	j = 24300204
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(l6))) = O
	h = 0
	f = d
	g = p
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto A
k:
	W = Fn26851(m, l0, V, b+300)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if d != 0 {
		goto W
	}
X:
	X = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if X <= 0 {
		aa = W
		ab = 1
		goto F
	}
	Y = W
	Z = X
	goto E
B:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = aR
	goto k
C:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	u = 0
	if r == u {
		y = u
		goto l
	}
	v = Q
	w = aS
	R = r
Y:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if S == T {
		goto Z
	}
	y = S - T
l:
	if y != 0 {
		V = Q
		goto k
	}
	goto D
Z:
	x = 1
	U = R - x
	if U != 0 {
		v = v + x
		w = w + x
		R = U
		goto Y
	}
	y = u
	goto l
W:
	Fn26834(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	goto X
G:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25474(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	goto j
	goto j
}
func Fn25764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var an, U, V, ao, ap, B, aq, ar, as, at, W, au, av, X, aw, f int32
	var j, bp, bq, br, bs, bt, bu, bv, C, D, k, bw, bx, by, bz, Y int32
	var E, ax, F, g, G, H, c, r, l, ay, az, bA, bB, aA, aB, s int32
	var aC, t, bC, bD, I, bE, aD, bF, aE, aF, Z, aG, aH, bG, aa, aI int32
	var aJ, bH, aK, bI, aL, bJ, aM, aN, aO, aP, n, aQ, b, ab, bK, bL int32
	var bM, J, u, aR, bN, bO, aS, bP, o, aT, aU, v, bQ, bR, K, bS int32
	var aV, bT, aW, aX, ac, aY, aZ, bU, ad, a0, a1, bV, a2, bW, a3, bX int32
	var a4, a5, ae, bY, af, ag, w, bZ, a6, h, ah, b0, b1, b2, b3, ai int32
	var p, x, a7, b4, b5, b6, b7, y, a8, b8, b9, ca, a9, L, N, d int32
	var O, P, z, ba, cb, cc, bb, cd, q, bc, bd, A, ce, cf, Q, cg int32
	var be, ch, bf, bg, aj, bh, bi, ci, ak, bj, bk, cj, bl, ck, bm, cl int32
	var al, cm, R, S, i, cn, e, bn, co, cp, cq, cr, T, bo, cs, am int32
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if l2 != 0 {
		F = l1
		g = l2
		goto l
	}
	U = 0
t:
	V = U + 2
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1+U))))
	if ao == 0 {
		goto u
	}
	if uint32(ao) < uint32(an&65535) {
		U = V
		goto t
	}
u:
	ap = l1 + V
	B = ap - 2
	aq = 0
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if ar == aq {
		av = B
		goto v
	}
	as = B
	at = ar
w:
	if at == 0 {
		goto x
	}
	W = as + 2
	au = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if au != aq {
		as = W
		at = au
		goto w
	}
	av = W
v:
	X = av
y:
	if V == 2 {
		F = l1
		g = X
		goto l
	}
	aw = ap - 4
	f = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	if f&-1024 == 55296 {
		goto z
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(f) <= 65535 {
		goto A
	}
	if uint32(f) <= 1114111 {
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+12))
	C = bv - 1
c:
	D = 1
	k = int32(*(*uint16)(unsafe.Add(a, uint32(bp+C<<(uint(D)%32)))))
	if k&D == 0 {
		goto C
	}
	if l3 == 0 {
		Y = D
		goto d
	}
	if k == 1 {
		Y = D
		goto d
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(k) < uint32(bw) {
		goto m
	}
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(bx) <= uint32(k) {
		goto m
	}
	E = base.B2i32(uint32(k&6) < 3)
e:
	if E != 0 {
		goto D
	}
	ax = aw
E:
	F = ax
	g = X
l:
	G = F
	H = F
F:
	if g == H {
		am = H
		goto n
	}
	c = H
G:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(an&65535) <= uint32(r) {
		goto H
	}
I:
	n = c + 2
f:
	if g != n {
		c = n
		goto G
	}
	am = n
n:
	return am
x:
	X = 0
	goto y
z:
	E = 1
	goto e
A:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq+int32(uint32(f)>>5)&134217726))))
	C = br + f&63
	goto c
B:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if !(bs <= f) {
		bu = Fn26383(m, j, f)
		a = m.M
		C = bu
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	C = bt - 2
	goto c
C:
	E = 0
	goto e
d:
	E = Y
	goto e
m:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(by+k&65534))))
	Y = base.B2i32(uint32(bz) < 512)
	goto d
D:
	ax = B
	goto E
g:
	am = x
	goto n
J:
	if l4 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto g
K:
	ab = 1
	if G == c {
		goto L
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(b) < uint32(bK) {
		ai = ab
		goto h
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(bL) <= uint32(b) {
		goto M
	}
N:
	J = c - 2
	u = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if u&63488 != 55296 {
		goto O
	}
	if G != J {
		goto P
	}
	aS = 0
Q:
	if aS == 0 {
		goto R
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aT = c - 4
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if aU&64512 != 55296 {
		ae = o
		goto o
	}
	v = u + aU<<10 - 56613888
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if bQ <= v {
		goto S
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(o)+22)))
	if bS != 0 {
		goto T
	}
	aV = 2040
U:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(K+v>>14<<1+aV))))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(K+int32(uint32(v)>>8)&62+bT<<1))))
	aX = aW & 65535
	ac = int32(uint32(v) >> 4)
	aY = ac & 31
	if 0 <= aW {
		goto V
	}
	ad = 1
	a0 = 2
	a1 = K + aX&32767<<(uint(ad)%32) + ac&24<<(uint(ad)%32) + int32(uint32(aY)>>(uint(a0)%32))&6
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	a2 = ac & 7 << (uint(ad) % 32)
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(a1+a2)+2)))
	a3 = bV<<(uint(a2+a0)%32)&196608 | bW
W:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a4 = bX
	a5 = a3 + v&15
X:
	af = a4
	ag = a5
	w = aT
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a6 = 1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+ag<<(uint(a6)%32)))))
	if h&a6 == 0 {
		p = h
		x = w
		goto a
	}
	if l3 == 0 {
		goto b
	}
	ah = h & 65535
	if ah == 1 {
		goto b
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(b0) <= uint32(ah) {
		goto Y
	}
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(b2+h&65534))))
	if uint32(b3) < 512 {
		goto b
	}
	p = h
	x = w
a:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(b) < uint32(a7) {
		goto q
	}
	if 64512 <= uint32(b) {
		goto aa
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(b4) <= uint32(b) {
		L = 0
		goto i
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b5+(b6+(b-a7))&-2+1))))
	y = b7
ab:
	if l3 == 0 {
		L = y
		goto i
	}
	a8 = int32(uint32(y) >> 8)
	if a8 == 0 {
		L = y
		goto i
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(b8) < uint32(p&65535) {
		goto ac
	}
	a9 = 0
ad:
	if uint32(a8) < uint32(a9&255) {
		goto q
	}
	L = y
i:
	N = L
	d = aQ
	O = b
j:
	if uint32(O) <= 65025 {
		goto ae
	}
af:
	if d == g {
		goto ag
	}
	P = d + 2
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if z&63488 != 55296 {
		goto ah
	}
	bb = 0
	if base.B2i32(z&1024 == bb)&base.B2i32(g != P) == bb {
		goto ai
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if bc&64512 != 56320 {
		al = q
		goto r
	}
	bd = d + 4
	A = z<<10 + bc - 56613888
	ce = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ce <= A {
		goto aj
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(q)+22)))
	if cg != 0 {
		goto ak
	}
	be = 2040
al:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(Q+A>>14<<1+be))))
	bf = int32(*(*int16)(unsafe.Add(a, uint32(Q+int32(uint32(A)>>8)&62+ch<<1))))
	bg = bf & 65535
	aj = int32(uint32(A) >> 4)
	bh = aj & 31
	if 0 <= bf {
		goto am
	}
	ak = 1
	bj = 2
	bk = Q + bg&32767<<(uint(ak)%32) + aj&24<<(uint(ak)%32) + int32(uint32(bh)>>(uint(bj)%32))&6
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	bl = aj & 7 << (uint(ak) % 32)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bk+bl)+2)))
	bm = cj<<(uint(bl+bj)%32)&196608 | ck
an:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = cl
	S = bm + A&15
	i = bd
k:
	cn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(cn+S<<1))))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(bn) <= uint32(e) {
		goto ao
	}
ap:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(e) < uint32(cs) {
		G = d
		H = i
		goto F
	}
q:
	goto J
s:
	goto K
aq:
	s = c + 2
	if r&64512 != 55296 {
		aQ = s
		b = aA
		goto s
	}
	if g == s {
		n = s
		goto f
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aC&64512 != 56320 {
		n = s
		goto f
	}
	t = r<<10 + aC - 56613888
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bC <= t {
		goto ar
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+22)))
	if bE != 0 {
		goto as
	}
	aD = 2040
at:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(I+t>>14<<1+aD))))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(I+int32(uint32(t)>>8)&62+bF<<1))))
	aF = aE & 65535
	Z = int32(uint32(t) >> 4)
	aG = Z & 31
	if 0 <= aE {
		goto au
	}
	aa = 1
	aI = 2
	aJ = I + aF&32767<<(uint(aa)%32) + Z&24<<(uint(aa)%32) + int32(uint32(aG)>>(uint(aI)%32))&6
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	aK = Z & 7 << (uint(aa) % 32)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+aK)+2)))
	aL = bH<<(uint(aK+aI)%32)&196608 | bI
av:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	aM = aL + t&15
	aN = bJ
aw:
	aO = c + 4
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(ay+aM<<1))))
	if uint32(aN&65535) <= uint32(aP) {
		aQ = aO
		b = aP
		goto s
	}
	n = aO
	goto f
H:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+4))
	az = 1
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA+int32(uint32(r)>>5)&2046))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(ay+r&63<<(uint(az)%32)+bB<<(uint(az)%32)))))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(aB) <= uint32(aA) {
		goto aq
	}
	goto I
ar:
	bD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aM = bD - 2
	aN = aB
	goto aw
as:
	aD = 128
	goto at
au:
	aH = 1
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(I+aG<<(uint(aH)%32)+aF<<(uint(aH)%32)))))
	aL = bG
	goto av
L:
	p = ab
	x = G
	goto a
h:
	p = ai
	x = c
	goto a
M:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(b) < uint32(bM) {
		ai = ab
		goto h
	}
	goto N
O:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN+int32(uint32(u)>>5)&2046))))
	af = aR
	ag = bO + u&63
	w = J
	goto p
o:
	bY = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = ae
	ag = bY - 1
	w = J
	goto p
P:
	aS = u & 1024
	goto Q
R:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ae = bP
	goto o
S:
	bR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a4 = o
	a5 = bR - 2
	goto X
T:
	aV = 128
	goto U
V:
	aZ = 1
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(K+aY<<(uint(aZ)%32)+aX<<(uint(aZ)%32)))))
	a3 = bU
	goto W
b:
	ai = 1
	goto h
ax:
	if 2 < uint32(h&6) {
		p = h
		x = w
		goto a
	}
	goto b
Y:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(ah) < uint32(b1) {
		goto ax
	}
	goto Z
aa:
	y = int32(uint32(b)>>1) & 255 * 257
	goto ab
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9+p&65534)+1)))
	a9 = ca
	goto ad
ae:
	if l4 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto af
ag:
	return d
ah:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(ba)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb+int32(uint32(z)>>5)&2046))))
	R = ba
	S = cc + z&63
	i = P
	goto k
r:
	cm = *(*int32)(unsafe.Add(a, uint32(al)+12))
	R = al
	S = cm - 1
	i = P
	goto k
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = cd
	goto r
aj:
	cf = *(*int32)(unsafe.Add(a, uint32(q)+12))
	R = q
	S = cf - 2
	i = bd
	goto k
ak:
	be = 128
	goto al
am:
	bi = 1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(Q+bh<<(uint(bi)%32)+bg<<(uint(bi)%32)))))
	bm = ci
	goto an
ao:
	if 64512 <= uint32(e) {
		goto ay
	}
	co = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(co) <= uint32(e) {
		N = 0
		d = i
		O = e
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(cp+(cq+(e-bn))&-2+1))))
	T = cr
az:
	bo = int32(uint32(T) >> 8)
	if uint32(N&255) <= uint32(bo) {
		N = T
		d = i
		O = e
		goto j
	}
	if bo == 0 {
		N = T
		d = i
		O = e
		goto j
	}
	goto ap
ay:
	T = int32(uint32(e)>>1) & 255 * 257
	goto az
}
func Fn26042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, v, w, x, y, z, A, B, C, k, D, l, E, F, G, H int32
	var b, n, o, I, J, K, L, p, N, O, P, Q, q, R, e, S int32
	var T, U, r, V, W, c, X, s, f, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, g, h, ak, al, am, an, ao, ap, aq, ar, as int32
	var i, at, au, av, t, aw, ax, ay, az, aA, aB, aC, aD, j, aE, aF int32
	var aG, aH, u, aI int32
	_, _, _, _, _, _ = T, aa, ai, am, au, aC
	d = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < d {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != l3 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	k = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = l1 + 1
	if l != l2 {
		b = l
		n = k
		o = 1
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+68))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, k, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = G
f:
	aI = m.G0
	m.G0 = aI + 32
	return u
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = l2 - 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K == P {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)+28))
	i = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, l2, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn26044(m, l0, b, l2, l3, i)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	t = i - 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if i <= ay {
		j = t
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+60))
	aC = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, l0, t)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	j = 0
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, o, n, j)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		u = aG
		goto f
	}
a:
	return 0
e:
	b = l1
	n = d
	o = d
	goto b
g:
	R = *(*int32)(unsafe.Add(a, uint32(q)+24))
	e = m.T0[R].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, p, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn26042(m, l0, b, l2, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = e - l3
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+52))
	c = m.T0[W].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if c < r {
		goto h
	}
	h = r
i:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+64))
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, l3, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = aq + h - 1
	goto c
h:
	s = 0
	f = e
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+64))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, f+(s-c), c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+48))
	ae = m.T0[ad].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+60))
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, l0, ae+(c-1))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	g = f - c
	if c < s-l3+g {
		f = g
		goto j
	}
	h = g - l3
	goto i
}
func Fn26044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, ag, b, ah, ai, aj, ak, k, l, n, o, C, p, al, am, g int32
	var an, ao, ap, aq, ar, as, at, D, q, au, av, aw, ax, E, d, e int32
	var h, r, F, i, c, s, t, G, ay, az, aA, aB, aC, aD, f, aE int32
	var aF, aG, aH, aI, H, I, J, K, L, N, u, j, v, aJ, aK, aL int32
	var aM, aN, O, P, Q, aO, aP, aQ, aR, aS, aT, aU, aV, R, aW, S int32
	var w, x, T, y, U, V, aX, aY, aZ, a0, a1, W, a2, a3, a4, a5 int32
	var X, a6, a7, a8, a9, ba, bb, Y, bc, Z, aa, ab, z, A, ac, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, ad, ae, af int32
	_, _, _ = aO, a4, bg
	B = 0
	ag = m.G0
	b = ag - 160
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+44))
	aj = m.T0[ai].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < l4 {
		goto b
	}
	E = l1
	d = l4
	e = B
c:
	h = 1
	r = l3 + h
	F = d - h
	if F <= h {
		goto d
	}
	i = F
e:
	c = E
	s = b + 28
	t = b + 32
	G = i
f:
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	f = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c+1, l3, aA)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if f-1 == c {
		goto g
	}
	H = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(H)
	I = 1
	J = G - I
	if J != 0 {
		c = f
		s = s + I
		t = t + 4
		G = J
		goto f
	}
	K = i << 2
	L = b + 32
	*(*int32)(unsafe.Add(a, uint32(K+L))) = f
	N = K - 4
	u = i + 1
	j = L + N
	v = b + N
i:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(u+b+26))))
	if aJ == 0 {
		goto j
	}
k:
	O = 4
	P = 1
	Q = u - P
	if P < Q {
		u = Q
		j = j - O
		v = v - O
		goto i
	}
	aO = Fn26042(m, l0, f, l2, r)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+60))
	R = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, l0, aS)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if 2 <= d {
		goto l
	}
	aa = R
m:
	if 0 < e {
		goto n
	}
	af = aa
o:
	m.G0 = b + 160
	return af
a:
	return 0
b:
	k = l1
	l = l4
	n = b + 128
	o = b - -64
	C = B
p:
	p = base.I32_div_s(l, int32(2))
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+32))
	g = m.T0[am].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, k, l3, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, l3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aq)
	as = Fn26044(m, l0, k, g, l3, p)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	D = C + 1
	q = l - p
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+44))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < q {
		k = g
		l = q
		n = n + 2
		o = o + 4
		C = D
		goto p
	}
	E = g
	d = q
	e = D
	goto c
d:
	i = h
	goto e
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	H = base.B2i32(aH == r)
	goto h
j:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aM = Fn26042(m, l0, aK, aL, r)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	goto k
l:
	S = d<<2 - 8
	w = d - 1
	x = b + 32 + S
	T = R
	y = b + S
q:
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	V = int32(*(*int8)(unsafe.Add(a, uint32(w+b+27))))
	if V != 0 {
		goto r
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	W = T - a1
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+68))
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, l0, W, V)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	X = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	a8 = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, l0, U, l3)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+60))
	Y = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, l0, a8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Z = w - 1
	if 0 < Z {
		w = Z
		x = x - X
		T = Y
		y = y - X
		goto q
	}
	aa = Y
	goto m
r:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	aZ = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, l0, U)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	W = aZ
	goto s
n:
	ab = 1
	z = e<<2 + b + 60
	A = e<<(uint(ab)%32) + b + 126
	ac = e + ab
t:
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+76))
	bg = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, l0, bd)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+60))
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, l0, bi)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ad = 1
	ae = ac - ad
	if uint32(ad) < uint32(ae) {
		z = z - 4
		A = A - 2
		ac = ae
		goto t
	}
	af = bl
	goto o
}
func Fn27843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, be, b, bf, bg, bh, bi, bj, C, D, bk, bl, ac, bm, h, bn int32
	var ad, E, ae, c, af, ag, o, bo, v, ah, bp, bq, ai, br, bs, bt int32
	var F, aj, ak, al, bu, am, i, an, G, e, j, H, w, ao, ap, bv int32
	var bw, bx, aq, ar, as, at, I, au, J, K, av, p, aw, by, ax, bz int32
	var bA, bB, bC, bD, bE, bF, ay, L, az, aA, N, bG, x, aB, aC, O int32
	var aD, aE, P, bH, y, f, bI, aF, aG, aH, k, aI, Q, aJ, R, aK int32
	var d, aL, aM, q, bJ, z, aN, bK, bL, aO, bM, bN, bO, S, aP, bP int32
	var bQ, aQ, bR, bS, bT, aR, bU, r, aS, T, g, aT, U, aU, s, aV int32
	var aW, t, bV, A, aX, bW, bX, aY, bY, bZ, b0, V, aZ, a0, b1, b2 int32
	var l, a1, W, a2, X, a3, a4, b3, a5, a6, u, a7, b4, n, a8, b5 int32
	var a9, B, ba, bb, b6, b7, Y, Z, bc, b8, b9, aa int32
	var bd int64
	_, _, _ = bs, bN, bZ
	ab = 0
	be = m.G0
	b = be - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bg&15 == ab {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = 25711912
	bj = *(*int32)(unsafe.Add(a, _consts[85]))
	if bj != bi {
		goto t
	}
u:
	bl = *(*int32)(unsafe.Add(a, _consts[86]))
	if bh&2147483647 == bl {
		goto g
	}
	aa = 63
h:
	m.G0 = b + 32
	return aa
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac != 0 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if E != 0 {
		goto w
	}
	ae = 1
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ae
	c = l0 + 32
	if E != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bu == ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b + 8
B:
	am = b + 20
C:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i != i {
		goto D
	}
	an = 0
E:
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if i != i {
		goto C
	}
	G = 2
	if i != G {
		e = G
		j = am
		goto i
	}
	e = G
	j = am
i:
	H = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = w & 128
	ap = w & 15
	if ap == H {
		J = H
		K = H
		goto b
	}
	bv = 25711912
	bw = *(*int32)(unsafe.Add(a, _consts[85]))
	if bw != bv {
		goto F
	}
G:
	bx = *(*int32)(unsafe.Add(a, _consts[86]))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bx != aq&1073741823 {
		goto j
	}
	if w&3 != 1 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ar == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = ar - 1
H:
	by = 2
	ax = b + 4
	bz = 25711912
	bA = *(*int32)(unsafe.Add(a, _consts[85]))
	if bA != bz {
		goto I
	}
J:
	if ax != 0 {
		goto K
	}
L:
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(by)
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bC == 1 {
		goto M
	}
N:
	ay = 0
	L = Fn28033(m, j, e, 2)
	a = m.M
	az = ay - L
	if L&-17 == -27 {
		goto O
	}
	aA = ay
P:
	if L != -73 {
		goto Q
	}
	N = az
R:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if bG != e {
		y = N
		goto l
	}
	x = N
S:
	if x != 0 {
		goto T
	}
	aB = 0
U:
	if aB != 0 {
		y = x
		goto l
	}
	aC = 0
	O = Fn28033(m, j, e, 2)
	a = m.M
	aD = aC - O
	if O&-17 == -27 {
		goto V
	}
	aE = aC
W:
	if O != -73 {
		goto X
	}
	P = aD
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if bH == e {
		x = P
		goto S
	}
	y = P
l:
	if y != 27 {
		goto Z
	}
	f = 0
aa:
	if ac != 0 {
		goto ab
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Q != 0 {
		goto ac
	}
	aJ = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	if Q == 0 {
		goto ae
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if U != 0 {
		goto af
	}
	aU = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	if U != 0 {
		goto ah
	}
ai:
	a0 = Fn27844(m, l1)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if b1 != 0 {
		goto m
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b2&8 != 0 {
		goto m
	}
aj:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == l {
		goto ak
	}
	a1 = l
al:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a1
	if l != l {
		goto aj
	}
m:
	if a0 != 0 {
		goto am
	}
	W = f
an:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a2 != 0 {
		goto ao
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b4&8 != 0 {
		goto n
	}
ap:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == n {
		goto aq
	}
	a8 = n
ar:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a8
	if n != n {
		goto ap
	}
n:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if W != 11 {
		goto as
	}
	a9 = 0
at:
	Z = b5
	bc = a9
au:
	if uint32(Z) <= 2 {
		goto av
	}
aw:
	aa = bc
	goto h
t:
	C = 25711912
	*(*int32)(unsafe.Add(a, _consts[85])) = C
	*(*int32)(unsafe.Add(a, _consts[88])) = 0
	D = 8388608
	*(*int32)(unsafe.Add(a, _consts[89])) = D
	*(*int32)(unsafe.Add(a, _consts[90])) = D
	bk = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[92])) = bk
	*(*int32)(unsafe.Add(a, _consts[93])) = D
	*(*int32)(unsafe.Add(a, _consts[94])) = C
	*(*int32)(unsafe.Add(a, _consts[95])) = C
	goto u
v:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+8))
ax:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = base.B2i32(h == h)
	if h == h {
		goto ay
	}
	ad = h
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ad
	if bn == 0 {
		goto ax
	}
	e = bm
	j = l0 + 8
	goto i
ay:
	ad = h + 1
	goto az
w:
	ae = E
	goto x
y:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af == 1 {
		goto aA
	}
	ag = af
aB:
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
aC:
	o = 2
	bo = m.G0
	v = bo - 16
	m.G0 = v
	ah = -100
aD:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp != o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq != o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	ai = ah + 2
	if ai != 0 {
		ah = ai
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == br {
		goto o
	}
c:
	m.G0 = v + 16
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto aE
	}
	aj = 2
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if F != 0 {
		goto aC
	}
	goto z
aA:
	ag = 2
	goto aB
o:
	bs = Fn28033(m, c, o, 0)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt == o {
		goto o
	}
	goto c
aE:
	aj = F
	goto aF
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 8
	goto B
D:
	an = i
	goto E
j:
	goto H
b:
	av = l1 + 4
aG:
	p = *(*int32)(unsafe.Add(a, uint32(av)))
	if p == p {
		goto aH
	}
	aw = p
aI:
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if p != p {
		goto aG
	}
	if ap == 0 {
		goto p
	}
	if ao == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = 0
p:
	goto j
F:
	Fn27835(m)
	a = m.M
	goto G
k:
	if ao != 0 {
		goto aJ
	}
aK:
	as = aq << 1 & (w << 29) >> 31 & 2147483647
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(at))) = I
	au = 25711912
	if I == 25711984 {
		J = as
		K = au
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I-4))) = at
	J = as
	K = au
	goto b
aJ:
	*(*int32)(unsafe.Add(a, _consts[96])) = l1 + 16
	goto aK
aH:
	aw = J
	goto aI
I:
	Fn27835(m)
	a = m.M
	goto J
K:
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bB
	goto L
M:
	bD = 1
	bE = 25711912
	bF = *(*int32)(unsafe.Add(a, _consts[85]))
	if bF != bE {
		goto aL
	}
aM:
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(bD)
	goto N
aL:
	Fn27835(m)
	a = m.M
	goto aM
O:
	aA = az
	goto P
Q:
	N = aA
	goto R
T:
	aB = base.B2i32(x != 27)
	goto U
V:
	aE = aD
	goto W
X:
	P = aE
	goto Y
Z:
	f = y
	goto aa
a:
	ba = Fn27844(m, l1)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(bb) <= 2 {
		goto aN
	}
aO:
	if ba != 0 {
		goto aP
	}
	Y = B
aQ:
	if Y != 11 {
		aa = Y
		goto h
	}
	Z = 1
	bc = 11
	goto au
ab:
	if f == 11 {
		goto aR
	}
	aG = f
aS:
	aH = l0 + 12
aT:
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	if k == k {
		goto aU
	}
	aI = k
aV:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	if k != k {
		goto aT
	}
	B = aG
	goto a
aR:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bI == e {
		goto aW
	}
	aF = 0
aX:
	aG = aF
	goto aS
aW:
	aF = 11
	goto aX
aU:
	aI = k - 1
	goto aV
ac:
	aJ = Q
	goto ad
ae:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if R != 0 {
		goto aY
	}
	aK = 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aK
	d = l0 + 32
	if R != 0 {
		goto a0
	}
a1:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bP == b+8 {
		goto a2
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aQ == 0 {
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bR
q:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if bS == b+8 {
		goto a3
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aR == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aR))) = bU
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != r {
		goto a4
	}
	aS = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if r != r {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if T == 0 {
		B = f
		goto a
	}
a6:
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	if g == g {
		goto a7
	}
	aT = g
a8:
	*(*int32)(unsafe.Add(a, uint32(T))) = aT
	if g != g {
		goto a6
	}
	if g != 1 {
		B = f
		goto a
	}
	B = f
	goto a
aY:
	aK = R
	goto aZ
a0:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL == 1 {
		goto a9
	}
	aM = aL
ba:
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
bb:
	q = 2
	bJ = m.G0
	z = bJ - 16
	m.G0 = z
	aN = -100
bc:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if bK != q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if bL != q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	aO = aN + 2
	if aO != 0 {
		aN = aO
		goto bc
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == bM {
		goto r
	}
e:
	m.G0 = z + 16
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S != 0 {
		goto bd
	}
	aP = 2
be:
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if S != 0 {
		goto bb
	}
	goto a1
a9:
	aM = 2
	goto ba
r:
	bN = Fn28033(m, d, q, 0)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO == q {
		goto r
	}
	goto e
bd:
	aP = S
	goto be
a2:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ
	goto q
a3:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bT
	goto d
a4:
	aS = r
	goto a5
a7:
	aT = g - 1
	goto a8
af:
	aU = U
	goto ag
ah:
	s = b + 20
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aV == 1 {
		goto bf
	}
	aW = aV
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
bh:
	t = 2
	bV = m.G0
	A = bV - 16
	m.G0 = A
	aX = -100
bi:
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	if bW != t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if bX != t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	aY = aX + 2
	if aY != 0 {
		aX = aY
		goto bi
	}
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == bY {
		goto s
	}
f:
	m.G0 = A + 16
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if V != 0 {
		goto bj
	}
	aZ = 2
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	if V != 0 {
		goto bh
	}
	goto ai
bf:
	aW = 2
	goto bg
s:
	bZ = Fn28033(m, s, t, 0)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if b0 == t {
		goto s
	}
	goto f
bj:
	aZ = V
	goto bk
ak:
	a1 = l + 1
	goto al
am:
	W = a0
	goto an
ao:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < X {
		goto bl
	}
	a5 = a2
bm:
	a6 = a5 + 12
bn:
	u = *(*int32)(unsafe.Add(a, uint32(a6)))
	if u != u {
		goto bo
	}
	a7 = 0
bp:
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	if u != u {
		goto bn
	}
	goto n
bl:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a3 == X {
		goto bq
	}
	a4 = a3
br:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a4
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a5 = b3
	goto bm
bq:
	a4 = X | -2147483648
	goto br
bo:
	a7 = u
	goto bp
aq:
	a8 = n - 1
	goto ar
as:
	a9 = W
	goto at
aN:
	b6 = 25711912
	b7 = *(*int32)(unsafe.Add(a, _consts[85]))
	if b7 != b6 {
		goto bs
	}
bt:
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(bb)
	goto aO
bs:
	Fn27835(m)
	a = m.M
	goto bt
aP:
	Y = ba
	goto aQ
av:
	b8 = 25711912
	b9 = *(*int32)(unsafe.Add(a, _consts[85]))
	if b9 != b8 {
		goto bu
	}
bv:
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(Z)
	goto aw
bu:
	Fn27835(m)
	a = m.M
	goto bv
}
