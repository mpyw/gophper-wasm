//go:build !arm64 && !amd64

package p89

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p88"
	"unsafe"
)

func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, as, c, f, at, G, d, au, N, O, P, av, aw, ax, ay, Q int32
	var az, aA, e, aB, w, aC, aD, aE, aF, aG, aH, k, x, R, S, aI int32
	var T, H, l, y, U, z, aJ, V, W, X, aK, Y, n, r, aL, Z int32
	var aM, aN, aO, aP, A, aQ, aa, aR, aS, ab, ac, g, o, ad, aT, aU int32
	var I, B, ae, aV, af, p, s, aW, ag, aX, aY, aZ, a0, C, a1, ah int32
	var a2, a3, ai, b, a4, a5, a6, a7, D, a8, a9, ba, J, aj, bb, ak int32
	var al, bc, bd, be, bf, bg, bh, K, t, am, h, i, u, bi, bj, bk int32
	var bl, j, bm, bn, an, bo, bp, bq, ao, ap, q, v, br, aq, bs, bt int32
	var bu, bv, E, bw, ar, L, bx, by int32
	_, _, _ = aR, a2, bx
	F = 0
	as = m.G0
	c = as - 16
	m.G0 = c
	f = Fn11253(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	G = l4 & 4
	d = l1 + 16
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(l3-1) <= 4294967293 {
		goto m
	}
	N = -1
n:
	O = au + 1
	P = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if P != 0 {
		goto e
	}
	if 32 < uint32(O) {
		goto e
	}
	av = 1
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	e = aw
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = e + 56
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = Fn624(m, aC, d, aD, 0, (aB^-1)<<11&1073741824, e, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, _consts[4]))
	if aH != 0 {
		goto p
	}
	k = aF
	x = F
	R = N
q:
	if 0 <= k {
		goto r
	}
	if k == -1 {
		u = x
		goto c
	}
	K = k
	t = x
s:
	switch K + 53 {
	case 0:
		goto t
	default:
	case 6:
		h = t
		i = 2
		goto b
	case 17:
		goto u
	}
	if uint32(K+23) < 21 {
		goto v
	}
	am = 1
w:
	h = t
	i = am
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = i
	u = h
c:
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	if bi != e {
		goto x
	}
y:
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(P)
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	if bk == 0 {
		j = u
		goto f
	}
	Fn11796(m, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
d:
	m.G0 = c + 16
	return
a:
	return
f:
	if l4&1 != 0 {
		goto z
	}
A:
	if G != 0 {
		goto B
	}
	if j == 0 {
		goto C
	}
	ao = j + d
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = ap - j
	if 2 <= uint32(q) {
		goto D
	}
	if j == ap {
		goto E
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bv = *(*int32)(unsafe.Add(a, uint32(bu<<2)+uint32(_consts[5])))
	E = bv
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if bw&64 != 0 {
		goto F
	}
	ar = 262
G:
	L = ar
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	bx = Fn11301(m, f, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto d
m:
	if l3 < 2 {
		j = F
		goto f
	}
	N = l3
	goto n
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = Fn621(m, ax, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if Q != 0 {
		e = Q
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 1
	Fn11796(m, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto d
p:
	h = F
	i = 1
	goto b
r:
	if k == 0 {
		goto H
	}
	T = k
I:
	H = T
	l = x
	y = R
J:
	U = 1
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(aJ) < uint32(z) {
		h = l
		i = U
		goto b
	}
	V = base.B2i32(l != z)
	W = 0
	if base.B2i32(V == W)&(l4&1) == W {
		goto K
	}
	g = y
L:
	if l4&2 == 0 {
		goto i
	}
	if uint32(H) < 2 {
		goto i
	}
	o = e + 64
	ad = H - 1
M:
	if l4&1 != 0 {
		goto N
	}
O:
	I = *(*int32)(unsafe.Add(a, uint32(o+4)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if G != 0 {
		goto P
	}
	af = B + d
	p = I - B
	if 2 <= uint32(p) {
		goto Q
	}
	if B == I {
		goto R
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<2)+uint32(_consts[5])))
	C = a0
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if a1&64 != 0 {
		goto S
	}
	ah = 262
T:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	a2 = Fn11301(m, f, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
k:
	ai = ad - 1
	if ai != 0 {
		o = o + 8
		ad = ai
		goto M
	}
i:
	b = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if b != a4 {
		goto U
	}
	if base.B2i32(g != -1)&base.B2i32(g < 2) != 0 {
		u = b
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, _consts[3]))
	D = Fn624(m, a5, d, a6, b, -1073741816, e, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 <= D {
		H = D
		l = b
		y = g
		goto J
	}
	if D != -1 {
		K = D
		t = b
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(a9) <= uint32(b) {
		u = b
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if ba&8 != 0 {
		goto V
	}
	ak = 1
W:
	al = ak + b
X:
	if base.B2i32(g != -1)&base.B2i32(g < 2) != 0 {
		u = b
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	be = *(*int32)(unsafe.Add(a, _consts[3]))
	bf = Fn624(m, bc, d, bd, al, 1073741824, e, be)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, _consts[4]))
	if bh == 0 {
		k = bf
		x = b
		R = g
		goto q
	}
	h = b
	i = U
	goto b
H:
	S = 0
	Fn8924(m, S, 8, 8535820, S)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = O
	goto I
K:
	if G != 0 {
		goto Y
	}
	Y = l + d
	n = z - l
	if 2 <= uint32(n) {
		goto Z
	}
	if V == 0 {
		goto aa
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aP = *(*int32)(unsafe.Add(a, uint32(aO<<2)+uint32(_consts[5])))
	A = aP
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aQ&64 != 0 {
		goto ab
	}
	aa = 262
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	aR = Fn11301(m, f, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
ad:
	ab = -1
	if y == ab {
		goto ae
	}
	ac = y - 1
af:
	g = ac
	goto L
Y:
	X = 0
	Fn648(m, f, d, l, z, X, X)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto ad
Z:
	r = Fn9488(m, n, 1, 24)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	Z = r + 16
	if n != 0 {
		goto ag
	}
ah:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(n+Z))) = uint8(aM)
	A = r
	goto l
ag:
	base.MemoryCopy(m, Z, Y, n)
	goto ah
aa:
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	A = aN
	goto l
ab:
	aa = 6
	goto ac
ae:
	ac = ab
	goto af
N:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	aU = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aT == aU {
		goto k
	}
	goto O
P:
	ae = 0
	Fn648(m, f, d, B, I, ae, ae)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto k
Q:
	s = Fn9488(m, p, 1, 24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	ag = s + 16
	if p != 0 {
		goto ai
	}
aj:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+p))) = uint8(aX)
	C = s
	goto j
ai:
	base.MemoryCopy(m, ag, af, p)
	goto aj
R:
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	C = aY
	goto j
S:
	ah = 6
	goto T
U:
	al = b
	goto X
V:
	J = 0
ak:
	aj = J + 1
	bb = int32(*(*int8)(unsafe.Add(a, uint32(J+(b+(l1+17))))))
	if bb < -64 {
		J = aj
		goto ak
	}
	ak = aj
	goto W
u:
	h = t
	i = 5
	goto b
t:
	h = t
	i = 3
	goto b
v:
	am = 4
	goto w
x:
	Fn622(m, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto y
z:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(bm) <= uint32(j) {
		goto d
	}
	goto A
B:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = 0
	Fn648(m, f, d, j, bn, an, an)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if bp&64 != 0 {
		L = 6
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bq + 1
	L = 262
	goto h
D:
	v = Fn9488(m, q, 1, 24)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	aq = v + 16
	if q != 0 {
		goto al
	}
am:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(q+aq))) = uint8(bs)
	E = v
	goto g
al:
	base.MemoryCopy(m, aq, ao, q)
	goto am
E:
	bt = *(*int32)(unsafe.Add(a, _consts[7]))
	E = bt
	goto g
F:
	ar = 6
	goto G
}
func Fn1828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, av, i, aw, j, ax, ay, az, aA, k, ac, D, aB, r, aC, aD int32
	var aE, aF, s, t, u, v, l, c, E, aG, aH, aI, ad, w, d, x int32
	var ae, af, e, F, y, G, ag, aJ, ah, z, ai, H, aK, aL, aM, I int32
	var aN, J, aO, aP, aQ, aj, K, L, n, ak, N, al, am, O, aR, aS int32
	var P, aT, aU, aV, Q, R, an, o, S, T, A, h, B, C, ao, ap int32
	var aW, aq, U, p, V, aX, q, aY, aZ, W, ar, X, Y, Z, aa, as int32
	var at, au, f, ab, a0, a1, a2, a3, b int32
	g = 0
	av = m.G0
	i = av - 16
	m.G0 = i
	if l2 == g {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = Fn11250(m, aw, 8844118, 9)
	a = m.M
	if j == 0 {
		k = g
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ax == 4 {
		goto p
	}
	az = Fn11633(m, j, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	k = az
f:
	ac = 0
	D = base.B2i32(j == ac)
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = Fn11250(m, aB, 8844108, 9)
	a = m.M
	if r == ac {
		s = D
		t = k
		u = g
		v = g
		goto e
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aC == 4 {
		goto q
	}
	aE = Fn11633(m, r, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	s = D
	t = k
	u = aE
	v = 1
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if c == 0 {
		goto r
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	w = ad
s:
	d = w + l
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	ae = x - 9
	if int32(1)<<(uint(ae)%32)&8388631 != 0 {
		goto t
	}
	af = 0
u:
	if af == 0 {
		goto v
	}
	ai = w + 1
	if c != ai {
		w = ai
		goto s
	}
	H = 0
	aK = *(*int32)(unsafe.Add(a, _consts[8]))
	if aK != 0 {
		b = H
		goto a
	}
	if l1&268435456 != 0 {
		goto w
	}
	Fn11796(m, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = H
a:
	m.G0 = i + 16
	return b
o:
	s = 1
	t = g
	u = g
	v = g
	goto e
p:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	k = ay
	goto f
b:
	return 0
q:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	s = D
	t = k
	u = aD
	v = 1
	goto e
r:
	E = 0
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	if aG != 0 {
		b = E
		goto a
	}
	if l1&268435456 != 0 {
		goto y
	}
	Fn11796(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = E
	goto a
y:
	Fn11796(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = E
	goto a
g:
	if x == 48 {
		goto A
	}
	Q = 0
	switch x - 43 {
	case 0:
		R = Q
		goto h
	default:
	case 2:
		goto B
	}
	T = d + 16
	A = d + 16
	h = d + 17
	B = x
	C = Q
i:
	ao = ag + 16
	if uint32(ao) <= uint32(A) {
		goto c
	}
	if 8 < uint32((B-49)&255) {
		goto c
	}
	ap = c - h
	if 10 < ap-y {
		goto c
	}
	if ap == G {
		goto C
	}
D:
	aq = (B - 48) & 255
	if C != 0 {
		goto E
	}
	U = aq
F:
	if uint32(ao) <= uint32(h) {
		f = U
		goto d
	}
	p = U
	V = h
G:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	q = (aX - 48) & 255
	if 9 < uint32(q) {
		goto c
	}
	if C == 0 {
		goto H
	}
	aZ = base.I32_div_u_s(-2147483648-q, int32(10))
	if p < 0-aZ {
		goto c
	}
	W = p*10 - q
I:
	ar = V + 1
	if A-T+c-y != ar {
		p = W
		V = ar
		goto G
	}
	f = W
d:
	if (s^-1)&base.B2i32(f < t) != 0 {
		goto c
	}
	if v&base.B2i32(u < f) == 0 {
		goto J
	}
c:
	ab = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a0 != 0 {
		b = ab
		goto a
	}
	if l1&268435456 != 0 {
		goto K
	}
	Fn11796(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = ab
	goto a
t:
	af = base.B2i32(uint32(ae) <= 23)
	goto u
v:
	e = w
	F = l
	y = -16 - l
	G = -6 - l
M:
	ag = F + c
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ag+15))))
	ah = aJ - 9
	if 23 < uint32(ah) {
		goto g
	}
	if int32(1)<<(uint(ah)%32)&8388631 == 0 {
		goto g
	}
	z = 1
	e = e + z
	F = F - z
	y = y + z
	G = G + z
	goto M
w:
	Fn11796(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = H
	goto a
J:
	Fn11796(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	b = 0
	goto a
j:
	f = 0
	goto d
k:
	if X == 0 {
		goto j
	}
	Z = 0
	aa = Y
N:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if as&248 != 48 {
		goto c
	}
	if 536870912 <= uint32(Z) {
		goto c
	}
	at = (as-48)&255 | Z<<3
	au = aa + 1
	if uint32(au) < uint32(X+Y) {
		Z = at
		aa = au
		goto N
	}
	f = at
	goto d
O:
	if c-1 != e {
		goto c
	}
	goto j
A:
	I = d + 17
	if l1&2 == 0 {
		goto l
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aN|32 != 120 {
		goto l
	}
	if e == c-2 {
		goto P
	}
	aj = d + 18
	K = 0
	L = aj
Q:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ak = n - 48
	if uint32(ak&255) < 10 {
		N = ak
		goto m
	}
	if uint32((n-97)&255) <= 5 {
		goto R
	}
	if 5 < uint32((n-65)&255) {
		O = 0
		goto n
	}
	N = n - 55
m:
	if 268435455 < uint32(K) {
		O = 0
		goto n
	}
	al = N&255 + K<<4
	am = L + 1
	if uint32(am) < uint32(aj+(c-e-2)) {
		K = al
		L = am
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = al
	O = 1
n:
	if O == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = aR
	goto d
l:
	if l1&1 == 0 {
		goto O
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aS|32 != 111 {
		goto S
	}
	if e != c-2 {
		goto T
	}
	P = 0
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	if aT != 0 {
		b = P
		goto a
	}
	if l1&268435456 != 0 {
		goto U
	}
	Fn11796(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = P
	goto a
P:
	J = 0
	aO = *(*int32)(unsafe.Add(a, _consts[8]))
	if aO != 0 {
		b = J
		goto a
	}
	if l1&268435456 != 0 {
		goto W
	}
	Fn11796(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = J
	goto a
W:
	Fn11796(m, l0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = J
	goto a
R:
	N = n - 87
	goto m
S:
	X = e ^ -1 + c
	Y = I
	goto k
T:
	X = c - e - 2
	Y = d + 18
	goto k
U:
	Fn11796(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = P
	goto a
h:
	an = d + 18
	o = d + 17
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if e != c-2 {
		goto Y
	}
	if S == 48 {
		f = Q
		goto d
	}
	T = o
	A = o
	h = an
	B = S
	C = R
	goto i
B:
	R = 1
	goto h
Y:
	T = o
	A = o
	h = an
	B = S
	C = R
	goto i
C:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 50 < aW {
		goto c
	}
	goto D
E:
	U = 0 - aq
	goto F
H:
	aY = base.I32_div_u_s(q^2147483646, int32(10))
	if aY < p {
		goto c
	}
	W = p*10 + q
	goto I
K:
	Fn11796(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = ab
	goto a
}
func Fn1886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, aZ, i, ah, a0, v, a1, w, f, a2, a3, x, a4, ai, a5, J int32
	var K, aj, ak, al, y, am, z, an, a6, L, a7, N, ao, ap, a8, aq int32
	var O, a9, ar, ba, j, P, as, bb, at, au, bc, bd, be, bf, bg, Q int32
	var bh, c, av, aw, bi, l, bj, A, bk, b, bl, R, bm, n, o, bn int32
	var bo, bp, ax, p, ay, bq, g, B, br, az, C, bs, aA, aB, e, bt int32
	var bu, D, aC, S, aD, T, q, r, U, bv, bw, aE, aF, aG, E, F int32
	var bx, by, bz, bA, G, aH, V, W, X, bB, aI, Y, bC, Z, aJ, aK int32
	var aa, bD, bE, bF, bG, d, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, aL, ab, aM, aN, aO, aP, aQ int32
	var k, aR, H, h, s, t, cg, ch, ci, cj, ck, cl, aS, cm, cn, co int32
	var cp, cq, u, aT, aU, aV, ac, cr, cs, ct, cu, cv, cw, cx, ad, cy int32
	var aW, ae, af, ag, aX, aY, cz, cA, cB, cC, cD, cE int32
	_, _, _, _, _, _, _, _, _, _, _, _ = bI, bM, bP, bU, bY, b1, b6, ca, cd, cs, cw, cA
	I = 0
	aZ = m.G0
	i = aZ - 16
	m.G0 = i
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ah&-2 != 2 {
		goto s
	}
	w = l0 + 48
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a2 == 8 {
		goto t
	}
	L = f
u:
	if L != 0 {
		goto v
	}
	Fn9525(m, 9, 1, 0, 18, w)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
b:
	m.G0 = i + 16
	return
s:
	Fn9524(m, 2, 3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	v = 0
	Fn9525(m, 1, v, v, v, v)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		goto b
	}
a:
	return
n:
	Fn9525(m, 9, 2, 0, 17, N)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto b
e:
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	c = *(*int32)(unsafe.Add(a, uint32(bh-8)))
	if j != 0 {
		goto w
	}
	A = Fn9493(m, 1, 32)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 1224
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 1225
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 1226
	b = A
x:
	if Q == 0 {
		goto y
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R <= 0 {
		goto z
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	n = 0
	o = c + 2064
A:
	if bm != 0 {
		goto B
	}
	bn = *(*int32)(unsafe.Add(a, uint32(o-2048)))
	if bn != 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o-1024)))
	if bo != 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if bp == 0 {
		p = n
		goto g
	}
f:
	ax = n + 1
	if R != ax {
		n = ax
		o = o + 4
		goto A
	}
	p = R
g:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	ay = p
C:
	bq = m.G0
	g = bq - 48
	m.G0 = g
	if j != 0 {
		goto D
	}
	B = 9355702
E:
	br = Fn27955(m, B)
	a = m.M
	az = Fn27943(m, B, 47, br+1)
	a = m.M
	if az != 0 {
		goto F
	}
	C = B
G:
	bs = Fn27955(m, C)
	a = m.M
	aA = Fn27943(m, C, 92, bs+1)
	a = m.M
	if aA != 0 {
		goto H
	}
	aB = C
I:
	e = Fn9494(m, aB)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn27955(m, e)
	a = m.M
	D = Fn27943(m, e, 46, bu+1)
	a = m.M
	if D == 0 {
		goto o
	}
	aC = 9077748
	S = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aD == S {
		E = aC
		F = S
		goto h
	}
	T = D + 1
	q = aC
	r = aD
J:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if U == 0 {
		goto K
	}
	if r == U {
		goto p
	}
	bv = Fn27806(m, r)
	a = m.M
	bw = Fn27806(m, U)
	a = m.M
	if bv == bw {
		goto p
	}
	E = q
	F = r
h:
	bx = Fn27806(m, F)
	a = m.M
	by = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bz = Fn27806(m, by)
	a = m.M
	if bx-bz != 0 {
		goto o
	}
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bA)
o:
	G = Fn27955(m, e)
	a = m.M
	if G != 0 {
		goto L
	}
	Fn9438(m, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn9494(m, 8849302)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	d = bF
c:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, b, 9292679, 8)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn27955(m, d)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, b, d, bK)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bP = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, b, 9292203, 7)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bR
	Fn2102(m, b, 9325798, g+32)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, b, 9292679, 8)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn27955(m, d)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bY = m.T0[bX].(func(*base.Module, int32, int32, int32) int32)(m, b, d, bW)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b1 = m.T0[b0].(func(*base.Module, int32, int32, int32) int32)(m, b, 9290906, 8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b3
	Fn2102(m, b, 9325798, g+16)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32) int32)(m, b, 9291497, 21)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = Fn27955(m, d)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, b, d, b8)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cd = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, b, 9298479, 14)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL <= 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab <= 0 {
		goto q
	}
	aM = 1
	aN = 0
	aO = aN
	aP = aM
	aQ = aN
	k = I
M:
	aR = aO
	H = aP
	h = 0
	s = aQ
N:
	t = 0
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	if k < cg {
		u = t
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	if ch < k {
		u = t
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if h < ci {
		u = t
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if cj < h {
		u = t
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if ck != 0 {
		goto O
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+k<<2)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp+h))))
	u = cq
d:
	aT = u
P:
	if aT == ay {
		goto Q
	}
	aU = t
R:
	aV = aU | aR
	if base.B2i32(H != 128)&base.B2i32(h != ab-aM) == 0 {
		goto S
	}
	ae = aV
	af = s
	ag = H << 1
T:
	aX = h + 1
	if ab != aX {
		aR = ae
		H = ag
		h = aX
		s = af
		goto N
	}
	aY = k + 1
	if aY != aL {
		aO = ae
		aP = ag
		aQ = af
		k = aY
		goto M
	}
q:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, b, 9336388, 3)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.G0 = g + 48
	cC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.T0[cC].(func(*base.Module, int32))(m, b)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
v:
	bf = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn9525(m, 3, 1, bf+16, 0, w)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
i:
	N = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao != 6 {
		goto U
	}
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if aq == 0 {
		j = I
		goto j
	}
	O = aq
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ar = O + 16
	ba = Fn27955(m, ar)
	a = m.M
	if a9 == ba {
		j = ar
		goto j
	}
	goto n
t:
	if f == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if x == f {
		goto i
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if a4&1 != 0 {
		goto W
	}
	al = x
X:
	y = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(y == f)
	if y == f {
		z = am
		goto k
	}
	if y != 0 {
		al = y
		goto X
	}
	z = am
k:
	an = z
Y:
	if an != 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[9]))
	L = a6
	goto u
W:
	ai = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if ai == 0 {
		goto Z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+288))
	J = a5
	K = ai - 1
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	ak = base.B2i32(aj == f)
	if aj == f {
		z = ak
		goto k
	}
	if K != 0 {
		J = J + 4
		K = K - 1
		goto aa
	}
	z = ak
	goto k
Z:
	an = 0
	goto Y
j:
	if ah == 2 {
		goto ab
	}
	P = l0 + 80
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if as != 4 {
		goto ac
	}
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	at = 0
	au = bb
ad:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = au
	Q = at
	goto e
U:
	if ao == 1 {
		j = I
		goto j
	}
	ap = Fn9542(m, N, 2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ap != 0 {
		O = ap
		goto V
	}
	goto n
ab:
	Q = 1
	goto e
ae:
	bc = Fn9548(m, P, i+12, 3)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		Q = 0
		goto e
	}
	Fn9525(m, 9, 3, 0, 1, P)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
ac:
	if as != 1 {
		goto ae
	}
	at = 1
	au = 0
	goto ad
w:
	av = 0
	aw = Fn9264(m, j, 8989422, 8, av, av)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if aw == 0 {
		goto af
	}
	l = Fn9493(m, 1, 8228)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 1221
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 1222
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1223
	b = l
	goto x
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = bl
	goto C
z:
	p = 0
	goto g
B:
	if n&16777215 != 0 {
		goto f
	}
	p = n
	goto g
D:
	B = j
	goto E
F:
	C = az + 1
	goto G
H:
	aB = aA + 1
	goto I
ag:
	E = aF
	F = S
	goto h
K:
	E = q
	F = r
	goto h
p:
	aE = 1
	aF = q + aE
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aG != 0 {
		T = T + aE
		q = aF
		r = aG
		goto J
	}
	goto ag
L:
	aH = 0
	if G != 1 {
		goto ah
	}
	aJ = aH
ai:
	aK = e + aJ
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if uint32((aa&223-65)&255) < 26 {
		d = e
		goto c
	}
	if aa == 95 {
		d = e
		goto c
	}
	if uint32((aa-48)&255) < 10 {
		d = e
		goto c
	}
	bD = 95
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bD)
	d = e
	goto c
ah:
	V = aH
aj:
	W = e + V
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if uint32((X&223-65)&255) < 26 {
		goto l
	}
	if X == 95 {
		goto l
	}
	if uint32((X-48)&255) < 10 {
		goto l
	}
	bB = 95
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bB)
l:
	aI = W + 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if uint32((Y&223-65)&255) < 26 {
		goto m
	}
	if Y == 95 {
		goto m
	}
	if uint32((Y-48)&255) < 10 {
		goto m
	}
	bC = 95
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(bC)
m:
	Z = V + 2
	if G&-2 != Z {
		V = Z
		goto aj
	}
	if G&1 == 0 {
		d = e
		goto c
	}
	aJ = Z
	goto ai
O:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	aS = 2
	cm = *(*int32)(unsafe.Add(a, uint32(cl+k<<(uint(aS)%32))))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+h<<(uint(aS)%32))))
	aT = cn
	goto P
Q:
	aU = H
	goto R
S:
	ac = 0
	if s == ac {
		ad = ac
		goto r
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cs = m.T0[cr].(func(*base.Module, int32, int32, int32) int32)(m, b, 9298037, 2)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = base.I32_rem_s(s, int32(12))
	if cu != 0 {
		ad = s
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cw = m.T0[cv].(func(*base.Module, int32, int32, int32) int32)(m, b, 9298495, 3)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ad = 12
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	Fn2102(m, b, 9014736, g)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aW = 1
	ae = ac
	af = ad + aW
	ag = aW
	goto T
}
func Fn1917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bH, b, bI, az, bJ, z, bK, A, f, bL, bM, B, bN, aA, bO, R int32
	var S, aB, aC, aD, C, aE, D, aF, bP, T, bQ, U, bR, bS, bT, bU int32
	var aG, bV, bW, bX, V, bY, bZ, b0, b1, aH, b2, W, b3, b4, b5, b6 int32
	var aI, b7, X, b8, b9, ca, cb, aJ, cc, Y, cd, aK, ce, cf, aL, cg int32
	var ch, i, ci, j, aM, p, q, E, aN, aO, k, r, s, F, aP, l int32
	var Z, aQ, aR, G, t, H, cj, u, aa, ck, g, n, I, aS, v, ab int32
	var ac, aT, ad, aU, aV, aW, aX, aY, aZ, a0, ae, J, af, cl, a1, a2 int32
	var ag, a3, a4, ah, a5, a6, a7, a8, a9, ba, ai, K, aj, cm, bb, bc int32
	var ak, bd, be, al, bf, bg, h, o, L, w, bh, am, an, bi, ao, bj int32
	var bk, bl, bm, bn, ap, bo, bp, N, aq, cn, bq, br, ar, bs, bt, as int32
	var bu, bv, bw, bx, at, by, bz, O, au, co, bA, bB, av, bC, bD, aw int32
	var bE, bF int32
	var e, x, cp, cq, cr, y, cs, ax, c, ct, P, Q, cu, cv, cw, cx float64
	var d float64
	var bG, ay int64
	bH = m.G0
	b = bH - 32
	m.G0 = b
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bI != 6 {
		goto q
	}
	A = l0 + 48
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bL == 8 {
		goto r
	}
	T = f
s:
	if T != 0 {
		goto t
	}
	Fn9525(m, 9, 1, 0, 18, A)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
q:
	az = 6
	Fn9524(m, az, az)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	z = 0
	Fn9525(m, 1, z, z, z, z)
	a = m.M
	bK = m.ExcPending
	if bK == 0 {
		goto c
	}
a:
	return
i:
	V = l0 + 80
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bY == 4 {
		goto u
	}
	b0 = Fn9548(m, V, b+24, 3)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 != 0 {
		goto j
	}
	aH = 0
	Fn9525(m, 9, 3, aH, aH, V)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto c
t:
	bW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Fn9525(m, 3, 1, bW+16, 0, A)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto c
f:
	U = l0 - -64
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bR == 4 {
		goto v
	}
	bT = Fn9548(m, U, b+28, 2)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		goto i
	}
	aG = 0
	Fn9525(m, 9, 2, aG, aG, U)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto c
r:
	if f == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(bM)+16))
	if B == f {
		goto f
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bN&1 != 0 {
		goto w
	}
	aD = B
x:
	C = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = base.B2i32(C == f)
	if C == f {
		D = aE
		goto g
	}
	if C != 0 {
		aD = C
		goto x
	}
	D = aE
g:
	aF = D
y:
	if aF != 0 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, _consts[9]))
	T = bP
	goto s
w:
	aA = *(*int32)(unsafe.Add(a, uint32(B)+272))
	if aA == 0 {
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(B)+288))
	R = bO
	S = aA - 1
A:
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	aC = base.B2i32(aB == f)
	if aB == f {
		D = aC
		goto g
	}
	if S != 0 {
		R = R + 4
		S = S - 1
		goto A
	}
	D = aC
	goto g
z:
	aF = 0
	goto y
v:
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bS
	goto i
j:
	W = l0 + 96
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if b3 == 4 {
		goto B
	}
	b5 = Fn9548(m, W, b+20, 4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		goto k
	}
	aI = 0
	Fn9525(m, 9, 4, aI, aI, W)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto c
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bZ
	goto j
k:
	X = l0 + 112
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if b8 == 4 {
		goto C
	}
	ca = Fn9548(m, X, b+16, 5)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto l
	}
	aJ = 0
	Fn9525(m, 9, 5, aJ, aJ, X)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto c
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4
	goto k
l:
	Y = l0 + 128
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if cd == 4 {
		goto D
	}
	ce = Fn9548(m, Y, b+12, 6)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto E
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = ch
F:
	ci = *(*int32)(unsafe.Add(a, uint32(A)))
	j = *(*int32)(unsafe.Add(a, uint32(ci-8)))
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = p - q
	aN = 31
	aO = E >> (uint(aN) % 32)
	k = E ^ aO - aO
	e = base.F64_convert_i32_u(k)
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	F = r - s
	aP = F >> (uint(aN) % 32)
	l = F ^ aP - aP
	x = base.F64_convert_i32_u(l)
	if base.F64_eq(x, x)&base.F64_eq(e, e) == 0 {
		goto G
	}
	bG = base.I64_reinterpret_f64(x)
	Z = base.I32_wrap_i64(int64(uint64(bG) >> 32))
	aQ = base.I32_wrap_i64(bG)
	if Z-1072693248|aQ == 0 {
		goto H
	}
	aR = int32(uint32(Z)>>30) & 2
	ay = base.I64_reinterpret_f64(e)
	G = aR | base.I32_wrap_i64(int64(uint64(ay)>>63))
	t = base.I32_wrap_i64(int64(uint64(ay)>>32)) & 2147483647
	if t|base.I32_wrap_i64(ay) == 0 {
		goto I
	}
	H = Z & 2147483647
	if H|aQ == 0 {
		goto J
	}
	if H != 2146435072 {
		goto K
	}
	if t != 2146435072 {
		goto L
	}
	cq = *(*float64)(unsafe.Add(a, uint32(G<<3)+uint32(_consts[17])))
	c = cq
b:
	cj = m.G0
	u = cj - 16
	m.G0 = u
	aa = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(aa) <= 1072243195 {
		goto M
	}
	if 2146435072 <= uint32(aa) {
		goto N
	}
	ck = Fn27828(m, c, u)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(u)+8))
	Q = *(*float64)(unsafe.Add(a, uint32(u)))
	switch ck&3 - 1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	cu = Fn27829(m, Q, P, 1)
	a = m.M
	d = cu
e:
	m.G0 = u + 16
	if uint32(k) <= uint32(l) {
		goto R
	}
	if base.F64_ne(d, float64(0)) != 0 {
		goto S
	}
	h = 1
T:
	if q <= p {
		goto U
	}
	o = p
	L = r
	w = q
	bh = 0 - F
V:
	am = l << 1
	an = base.I32_div_s(h, int32(-2))
	if 0 < h {
		goto W
	}
X:
	bk = (l - k) << 1
	bl = am - k
	if bh <= 0 {
		goto Y
	}
	if w <= o {
		goto d
	}
	bw = 1
	bx = o
	at = bw
	by = bw
	bz = L
	O = bl
Z:
	au = bx + 1
	co = base.B2i32(0 <= O)
	bA = bz + co
	if 0 <= O {
		goto aa
	}
	bB = am
ab:
	av = by + 1
	bC = base.B2i32(av == 4)
	if at == bC {
		goto m
	}
	if h <= 0 {
		goto m
	}
	bD = bA + an
	aw = bD
ac:
	Fn2115(m, j, aw, au, i)
	a = m.M
	bE = aw + 1
	if bE < bD+h {
		aw = bE
		goto ac
	}
m:
	if av == 4 {
		goto ad
	}
	bF = av
ae:
	if au != w {
		bx = au
		at = at ^ bC
		by = bF
		bz = bA
		O = O + bB
		goto Z
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
C:
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b9
	goto l
D:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	i = aK
	goto F
E:
	aL = 0
	Fn9525(m, 9, 6, aL, aL, Y)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto c
G:
	c = base.F64_add(e, x)
	goto b
H:
	cp = Fn27824(m, e)
	a = m.M
	c = cp
	goto b
h:
	c = ax
	goto b
L:
	cs = *(*float64)(unsafe.Add(a, uint32(G<<3)+uint32(_consts[18])))
	ax = cs
	goto h
K:
	if base.B2i32(t != 2146435072)&base.B2i32(uint32(t) <= uint32(H+67108864)) == 0 {
		goto af
	}
	if aR != 0 {
		goto ag
	}
ah:
	cr = Fn27824(m, base.F64_abs(base.F64_div(e, x)))
	a = m.M
	y = cr
ai:
	switch G - 1 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
		ax = y
		goto h
	}
am:
	c = float64(-3.141592653589793)
	goto b
an:
	c = float64(3.141592653589793)
	goto b
I:
	switch G - 2 {
	case 0:
		goto an
	case 1:
		goto am
	default:
		ax = e
		goto h
	}
J:
	c = base.F64_copysign(float64(1.5707963267948966), e)
	goto b
af:
	c = base.F64_copysign(float64(1.5707963267948966), e)
	goto b
ag:
	if uint32(t+67108864) < uint32(H) {
		y = float64(0)
		goto ai
	}
	goto ah
al:
	c = base.F64_add(base.F64_add(y, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
ak:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(y, float64(-1.2246467991473532e-16)))
	goto b
aj:
	c = base.F64_neg(y)
	goto b
M:
	if uint32(aa) < 1045430272 {
		d = c
		goto e
	}
	ct = Fn27829(m, c, float64(0), 0)
	a = m.M
	d = ct
	goto e
N:
	d = base.F64_sub(c, c)
	goto e
Q:
	cx = Fn27827(m, Q, P)
	a = m.M
	d = base.F64_neg(cx)
	goto e
P:
	cw = Fn27829(m, Q, P, 1)
	a = m.M
	d = base.F64_neg(cw)
	goto e
O:
	cv = Fn27827(m, Q, P)
	a = m.M
	d = cv
	goto e
R:
	if base.F64_ne(d, float64(0)) != 0 {
		goto ao
	}
	g = 1
ap:
	if s <= r {
		goto aq
	}
	n = r
	I = p
	aS = 0 - E
	v = s
ar:
	ab = k << 1
	ac = base.I32_div_s(g, int32(-2))
	if 0 < g {
		goto as
	}
at:
	aV = (k - l) << 1
	aW = ab - l
	if aS <= 0 {
		goto au
	}
	if v <= n {
		goto d
	}
	a7 = 1
	a8 = n
	a9 = I
	ba = a7
	ai = a7
	K = aW
av:
	aj = a8 + 1
	cm = base.B2i32(0 <= K)
	bb = a9 + cm
	if 0 <= K {
		goto aw
	}
	bc = ab
ax:
	ak = ba + 1
	bd = base.B2i32(ak == 4)
	if ai == bd {
		goto n
	}
	if g <= 0 {
		goto n
	}
	be = bb + ac
	al = be
ay:
	Fn2115(m, j, aj, al, i)
	a = m.M
	bf = al + 1
	if bf < be+g {
		al = bf
		goto ay
	}
n:
	if ak == 4 {
		goto az
	}
	bg = ak
aA:
	if aj != v {
		a8 = aj
		a9 = bb
		ba = bg
		ai = ai ^ bd
		K = K + bc
		goto av
	}
	goto d
ao:
	g = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(aM), d))
	goto ap
aq:
	n = s
	I = q
	aS = E
	v = r
	goto ar
as:
	aT = I + ac
	ad = aT
aB:
	Fn2115(m, j, n, ad, i)
	a = m.M
	aU = ad + 1
	if aU < aT+g {
		ad = aU
		goto aB
	}
	goto at
au:
	if v <= n {
		goto d
	}
	aX = 1
	aY = n
	aZ = I
	a0 = aX
	ae = aX
	J = aW
aC:
	af = aY + 1
	cl = base.B2i32(0 <= J)
	a1 = aZ - cl
	if 0 <= J {
		goto aD
	}
	a2 = ab
aE:
	ag = a0 + 1
	a3 = base.B2i32(ag == 4)
	if ae == a3 {
		goto o
	}
	if g <= 0 {
		goto o
	}
	a4 = a1 + ac
	ah = a4
aF:
	Fn2115(m, j, af, ah, i)
	a = m.M
	a5 = ah + 1
	if a5 < a4+g {
		ah = a5
		goto aF
	}
o:
	if ag == 4 {
		goto aG
	}
	a6 = ag
aH:
	if af != v {
		aY = af
		aZ = a1
		a0 = a6
		ae = ae ^ a3
		J = J + a2
		goto aC
	}
	goto d
aD:
	a2 = aV
	goto aE
aG:
	a6 = 0
	goto aH
aw:
	bc = aV
	goto ax
az:
	bg = 0
	goto aA
S:
	h = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(aM), d))
	goto T
U:
	o = q
	L = s
	w = p
	bh = F
	goto V
W:
	bi = L + an
	ao = bi
aI:
	Fn2115(m, j, ao, o, i)
	a = m.M
	bj = ao + 1
	if bj < bi+h {
		ao = bj
		goto aI
	}
	goto X
Y:
	if w <= o {
		goto d
	}
	bm = 1
	bn = o
	ap = bm
	bo = bm
	bp = L
	N = bl
aJ:
	aq = bn + 1
	cn = base.B2i32(0 <= N)
	bq = bp - cn
	if 0 <= N {
		goto aK
	}
	br = am
aL:
	ar = bo + 1
	bs = base.B2i32(ar == 4)
	if ap == bs {
		goto p
	}
	if h <= 0 {
		goto p
	}
	bt = bq + an
	as = bt
aM:
	Fn2115(m, j, as, aq, i)
	a = m.M
	bu = as + 1
	if bu < bt+h {
		as = bu
		goto aM
	}
p:
	if ar == 4 {
		goto aN
	}
	bv = ar
aO:
	if aq != w {
		bn = aq
		ap = ap ^ bs
		bo = bv
		bp = bq
		N = N + br
		goto aJ
	}
	goto d
aK:
	br = bk
	goto aL
aN:
	bv = 0
	goto aO
aa:
	bB = bk
	goto ab
ad:
	bF = 0
	goto ae
}
func Fn2585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, ak, b, al, am, an, ao, D, E, ap, aq, ar, s, t, as, F int32
	var G, H, at, I, J, au, av, aw, d, g, K, ax, j, ay, o, e int32
	var u, az, c, aA, L, n, aB, f, aC, aD, v, aE, aF, aG, aH, N int32
	var O, aI, aJ, aK, aL, P, Q, aM, aN, aO, k, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, w, a7, x int32
	var a8, R, S, a9, ba, bb, T, U, V, l, bc, bd, p, be, bf, bg int32
	var y, W, X, bh, Y, Z, aa, bi, bj, bk, bl, bm, bn, q, bo, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, z int32
	var bF, bG, bH, bI, bJ, bK, bL, ab, ac, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, A, bX, bY, i, bZ, b0, b1, b2, ad, ae, b3, b4 int32
	var r, b5, B, b6, af, C, b7, b8, b9, ca, cb, ag, cc, cd, ah, ce int32
	var cf, cg, ai, ch, ci int64
	var aj float64
	_, _, _, _, _, _ = aB, aG, bl, bK, b3, cc
	h = 0
	ak = m.G0
	b = ak - 144
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+143)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	Fn2371(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ao = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	D = 16
	*(*int32)(unsafe.Add(a, uint32(b+D))) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 143
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 136
	if an == 8 {
		goto m
	}
	E = 0
n:
	ap = Fn9561(m, am, E, 9287082, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == -1 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+124))
	s = *(*int32)(unsafe.Add(a, uint32(ar)))
	t = s - 16
	Fn2371(m, t)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	F = s - 8
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		goto o
	}
	ah = 0
	Fn11869(m, ah, 8817516, ah)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
d:
	m.G0 = b + 144
	return
a:
	return
m:
	E = l0 + D
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if 8 <= uint32(H-1) {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if I == 0 {
		goto q
	}
	d = G
	g = H
	K = I
r:
	ax = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+64)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 24307284
	j = int32(*(*int8)(unsafe.Add(a, uint32(b)+143)))
	Fn25538(m, b+24, K)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	o = b + 24
	e = b + 60
	u = 0
	az = m.G0
	c = az - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = u
	aA = m.G0
	L = 16
	n = aA - L
	m.G0 = n
	aB = Fn27704(m, n)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(n)))
	cg = *(*int64)(unsafe.Add(a, uint32(n)+8))
	m.G0 = n + L
	ai = 1000
	ch = base.I64_div_s(cg, ai)
	aj = base.F64_convert_i64_s(cf*ai + ch)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	if 8 < uint32(g) {
		goto e
	}
	if int32(1)<<(uint(g)%32)&280 == 0 {
		goto e
	}
	f = Fn24738(m, o, c+84)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aD <= 0 {
		goto s
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if P&1 != 0 {
		goto t
	}
	Q = P & 30
u:
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(Q)
	if f == 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	m.T0[aN].(func(*base.Module, int32))(m, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	b3 = Fn25523(m, b+24)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+64)))
	if r&17 != 0 {
		B = 0
		goto f
	}
	if r&2 != 0 {
		B = b + 66
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = b5
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r < 0 {
		goto v
	}
	af = r >> 5
w:
	C = s - 12
	b7 = Fn2365(m, B, af, C)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, _consts[20])) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 < ca {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b7
	ag = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	cc = Fn26647(m, b+60)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto d
p:
	Fn2377(m, t, 1, 8809224)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
q:
	J = Fn2382(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = J
	av = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	d = aw
	g = av
	K = J
	goto r
c:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	m.T0[b0].(func(*base.Module, int32))(m, i)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if b2 <= 0 {
		goto b
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ad&1 != 0 {
		goto z
	}
	ae = ad & 30
A:
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ae)
	goto b
g:
	if g == 3 {
		goto B
	}
	Fn24743(m, f, A, e, c+84)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	i = f
	goto c
C:
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+32))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+52))
	bV = m.T0[bU].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	A = bR + bV
	goto g
h:
	l = Fn24802(m, o, c+84)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if bd <= 0 {
		goto D
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ab&1 != 0 {
		goto E
	}
	ac = ab & 30
F:
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ac)
	if l == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	m.T0[bN].(func(*base.Module, int32))(m, l)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
G:
	if j != 0 {
		goto H
	}
	U = 2
I:
	V = U
	goto h
i:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if uint32(g-5) <= 1 {
		goto J
	}
	switch g - 1 {
	case 0, 6:
		goto K
	case 1:
		goto G
	default:
		goto i
	}
s:
	switch g - 3 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		goto i
	case 5:
		v = u
	}
j:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+32))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32, float64, int32, int32) int32)(m, f, v, d, aj, e, c+80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if N == 1 {
		goto N
	}
	O = 0
O:
	if O != 0 {
		goto C
	}
	if j != 0 {
		i = f
		goto c
	}
	if N != 2 {
		i = f
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = aK
	goto g
M:
	v = 1
	goto j
L:
	v = 2
	goto j
N:
	O = j
	goto O
t:
	Q = 2
	goto u
J:
	k = Fn24738(m, o, c+84)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aQ <= 0 {
		goto P
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if R&1 != 0 {
		goto Q
	}
	S = R & 30
R:
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(S)
	if k == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.T0[ba].(func(*base.Module, int32))(m, k)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
P:
	if j == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+36))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	w = aX + a1
S:
	if g == 6 {
		goto T
	}
	x = 0
	Fn24742(m, w, 1, x, x, x, e, c+84)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	i = k
	goto c
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+32))
	a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	w = a5
	goto S
T:
	Fn24743(m, k, w, e, c+84)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	i = k
	goto c
Q:
	S = 2
	goto R
K:
	if j != 0 {
		goto U
	}
	T = 16
V:
	V = T
	goto h
U:
	T = 32
	goto V
H:
	U = 4
	goto I
D:
	p = Fn25324(m, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 24307284
	if p != 0 {
		goto W
	}
	Z = u
	aa = h
X:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = Z
	ci = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ci
	Fn26687(m, c+16, c+8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+48))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32, float64, int32) int32)(m, l, c+16, V, aj, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if uint32(bn) <= 31 {
		goto Y
	}
Z:
	bK = Fn26647(m, c+16)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	i = l
	goto c
W:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bg != 0 {
		goto aa
	}
	Y = h
ab:
	Z = p
	aa = Y
	goto X
aa:
	y = p + 2
	W = h
ac:
	X = W + 1
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if bh != 0 {
		y = y + 2
		W = X
		goto ac
	}
	Y = X
	goto ab
Y:
	q = Fn24738(m, o, c+84)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if j == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+36))
	br = m.T0[bq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+32))
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+52))
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	z = bv + bz
ad:
	if g == 2 {
		goto ae
	}
	Fn24744(m, q, z, e, c+84)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
af:
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	m.T0[bI].(func(*base.Module, int32))(m, q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto Z
l:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+32))
	bD = m.T0[bC].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	z = bD
	goto ad
ae:
	Fn24743(m, q, z, e, c+84)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto af
E:
	ac = 2
	goto F
B:
	Fn24744(m, f, A, e, c+84)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	i = f
	goto c
z:
	ae = 2
	goto A
v:
	af = b6
	goto w
x:
	Fn2379(m, t, 9173306)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	ag = 2
	goto y
}
func Fn3426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, aM, q, F, g, r, ac, ad, s, b, G, ae, H, af, h, I int32
	var ag, t, aN, ah, aO, ai, J, aP, aj, K, ak, al, i, L, am, u int32
	var aQ, an, aR, ao, N, v, e, w, j, k, O, ap, x, aS, aq, aT int32
	var P, ar, l, Q, as, y, aU, at, aV, R, au, av, z, aw, S, aW int32
	var ax, ay, n, aX, aY, aZ, A, B, az, aA, o, aB, C, a0, aC, a1 int32
	var aD, T, U, aE, a2, a3, a4, a5, V, a6, a7, a8, aF, a9, ba, d int32
	var bb, bc, bd, aG, be, bf, D, W, bg, X, Y, aH, Z, p, aa, aI int32
	var E, bh, aJ, bi, aK, ab, c, bj int32
	var f int64
	_ = aW
	aL = m.G0
	m.G0 = aL - 32
	aM = m.G0
	if aM < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	q = l1
e:
	F = q + 4
	if uint32(l2) < uint32(F) {
		s = q
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 16843009
	ac = (g ^ 1010580540 - r | (g ^ 640034342 - r | (g ^ 218959117 - r | (g - r)))) & (g ^ -1) & -2139062144
	if ac == 0 {
		q = F
		goto e
	}
	ad = 16843009
	s = F + int32(uint32((ac-1)&ad*ad)>>24) - 5
f:
	if l2 != s {
		goto g
	}
	X = l1
	Y = s
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = Y - X
	if uint32(aH) < uint32(Z+p) {
		goto i
	}
	aK = X
	ab = Z
j:
	if p != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p + ab
	c = Y
a:
	bj = m.G0
	m.G0 = bj + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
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
g:
	b = s
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch G {
	case 0:
		goto t
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		D = b
		goto c
	case 13:
		goto u
	default:
	}
	if G != 38 {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ak = b + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = ak - al
	if uint32(aj) < uint32(K+i) {
		goto w
	}
	ao = al
	N = K
x:
	if i != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2573
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2551
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + N
	c = ak
	goto a
A:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = bg
	Y = W
	goto h
c:
	W = D + 1
	if W != l2 {
		b = W
		goto s
	}
	goto A
t:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aX == 1 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if aG == -1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = aG + 1
	be = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, be, b, 45)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	D = b
	goto c
u:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = b + 1
	if uint32(l2) <= uint32(j) {
		goto D
	}
	l = j - w
	if uint32(v) < uint32(e+l) {
		goto E
	}
	R = e
	au = w
F:
	if l != 0 {
		goto G
	}
H:
	av = l + R
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = av
	z = 10
	*(*uint8)(unsafe.Add(a, uint32(av-1))) = uint8(z)
	aw = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aw
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aW = base.B2i32(S == z)
	if S == z {
		goto I
	}
	ax = j
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ax
	if S == z {
		goto K
	}
	ay = b
L:
	D = ay
	goto c
v:
	if G != 60 {
		D = b
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = b - af
	if uint32(ae) < uint32(H+h) {
		goto M
	}
	ai = af
	J = H
N:
	if h != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h + J
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2574
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = b
	c = b + 1
	goto a
M:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ag = h + ae - I + 4096
	t = Fn3530(m, I, ag)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + ag
	ah = t + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ah
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ai = aO
	J = ah
	goto N
b:
	return 0
O:
	base.MemoryCopy(m, J, ai, h)
	goto P
w:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	am = i + aj - L + 4096
	u = Fn3530(m, L, am)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + am
	an = u + (K - L)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = an
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ao = aR
	N = an
	goto x
y:
	base.MemoryCopy(m, N, ao, i)
	goto z
D:
	k = b - w
	if uint32(v) < uint32(e+k) {
		goto Q
	}
	P = e
	ar = w
R:
	if k != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2573
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = P + k
	c = j
	goto a
Q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ap = k + v - O + 4096
	x = Fn3530(m, O, ap)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + ap
	aq = x + (e - O)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aq
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	P = aq
	ar = aT
	goto R
S:
	base.MemoryCopy(m, P, ar, k)
	goto T
E:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = l + v - Q + 4096
	y = Fn3530(m, Q, as)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + as
	at = y + (e - Q)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = at
	au = aV
	goto F
G:
	base.MemoryCopy(m, R, au, l)
	goto H
I:
	ax = aw
	goto J
K:
	ay = j
	goto L
B:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if aY != 0 {
		goto U
	}
V:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if A == B {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 2
	az = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	o = b - aA
	if uint32(az) < uint32(A+o) {
		goto X
	}
	aD = aA
	T = A
Y:
	if o != 0 {
		goto Z
	}
aa:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = o + T
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = aE
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aE
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a3&16 == 0 {
		goto ab
	}
	V = U
ac:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+44)))
	if a6&1 != 0 {
		goto ad
	}
	aF = V
ae:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l0, aF, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto af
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
U:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aZ
	goto V
W:
	c = l2
	goto a
X:
	aB = o - B + az + 4096
	C = Fn3530(m, B, aB)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = C
	if C == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = C + aB
	aC = C + (A - B)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aC
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aD = a1
	T = aC
	goto Y
Z:
	base.MemoryCopy(m, T, aD, o)
	goto aa
ab:
	Fn3365(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	V = a5
	goto ac
ad:
	Fn3366(m, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aF = a8
	goto ae
af:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bc == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto a
	}
	c = l2
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 13
	c = l2
	goto a
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aI = p + aH - aa + 4096
	E = Fn3530(m, aa, aI)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = E
	if E == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = E + aI
	aJ = E + (Z - aa)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aJ
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aK = bi
	ab = aJ
	goto j
k:
	base.MemoryCopy(m, ab, aK, p)
	goto l
}
func Fn4455(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, s, c, x, aM, I, aN, aO, X, Y, aP, Z, y, z, aQ, aR int32
	var aS, aT, aU, aa, ab, J, aV, aW, ac, ad, aX, K, t, u, L, aY int32
	var aZ, ae, af, a0, N, A, B, O, P, ag, Q, ah, a1, n, o, p int32
	var q, a2, ai, aj, g, h, i, j, k, ak, b, a3, a4, a5, a6, a7 int32
	var a8, a9, al, v, ba, am, bb, bc, bd, an, be, ao, ap, bf, bg, bh int32
	var aq, ar, bi, bj, f, bk, as, bl, at, bm, bn, au, bo, w, bp, bq int32
	var l, br, bs, bt, av, bu, bv, aw, bw, C, bx, ax, by, bz, ay, D int32
	var bA, bB, bC, bD, R, bE, bF, bG, az, aA, bH, d, bI, bJ, aB, aC int32
	var bK, bL, bM, aD, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var S, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, aE, cf, T, cg, ch, ci, aF, r, cj, aG, E, aH, F, ck, U int32
	var cl, V, cm, cn, aI, co, aJ, aK, cp, cq, G, aL, H, cr, W, cs int32
	var ct, cu, cv int32
	_, _ = bf, bi
	e = 0
	s = m.G0
	c = s + -64
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-6) <= 4294967291 {
		goto r
	}
	I = l0 + 48
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aN == 6 {
		goto s
	}
	X = 1
	Y = Fn9542(m, I, X)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if Y != 0 {
		Z = Y
		goto f
	}
	n = I
	o = X
	p = 4
	q = 9
d:
	Fn9525(m, q, o, 0, p, n)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	return
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(ak-8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a3 == 0 {
		goto t
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(a7)
	a8 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a9 != 0 {
		goto u
	}
v:
	an = Z + 16
	if g != 0 {
		goto w
	}
	if k != 0 {
		goto x
	}
	aq = 9
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	if i != 0 {
		goto z
	}
	ar = 9067852
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar
	bi = Fn11843(m, s+-4, 0, 9260785, s+-48)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
B:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	as = Fn27096(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if as != 0 {
		goto C
	}
D:
	w = b + 32
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	l = Fn27097(m, bp, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn9438(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = av
	if l == av {
		goto E
	}
	if l == 0 {
		goto F
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aw = bv
G:
	if aw != 4 {
		goto g
	}
	Fn27076(m, l)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bx == 7 {
		goto H
	}
	aA = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(aA)+256))
	d = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, aA, z, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[8]))
	if bJ != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if aC != 0 {
		goto I
	}
	aD = aB
J:
	bN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bO = m.T0[bN].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[8]))
	if bQ != 0 {
		goto e
	}
K:
	bR = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	bT = m.T0[bS].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn4471(m, f, bT)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto L
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+16))
	m.T0[b3].(func(*base.Module, int32))(m, d)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	b7 = m.T0[b6].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[8]))
	if b9 == 0 {
		goto K
	}
e:
	Fn11459(m, d)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
h:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = Fn27099(m, cb, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 1 {
		goto M
	}
	T = 0
	Fn4465(m, b, T, 7, T, T, 8978074, 811)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn27948(m, w, 9209722)
	a = m.M
	if ch != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	g = aj + 16
	h = A
	i = B
	j = t
	k = u
	goto c
P:
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if ai == 0 {
		g = O
		h = A
		i = B
		j = t
		k = u
		goto c
	}
	aj = ai
	goto i
r:
	Fn9524(m, 2, 5)
	a = m.M
	aM = m.ExcPending
	if aM == 0 {
		n = e
		o = e
		p = e
		q = 1
		goto d
	}
a:
	return
f:
	y = 9
	z = l0 - -64
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	switch aQ - 7 {
	case 0:
		aa = 1
		goto Q
	case 1:
		goto R
	default:
	}
	aa = 0
Q:
	ab = aa
S:
	if ab == 0 {
		goto T
	}
	if x == 2 {
		goto U
	}
	J = l0 + 80
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aV == 6 {
		goto V
	}
	ac = 3
	ad = Fn9542(m, J, ac)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if ad != 0 {
		K = ad
		goto j
	}
	n = J
	o = ac
	p = 4
	q = y
	goto d
s:
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	Z = aO
	goto f
R:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	aT = *(*int32)(unsafe.Add(a, _consts[23]))
	aU = Fn11690(m, aS, aT)
	a = m.M
	ab = aU
	goto S
T:
	n = z
	o = 2
	p = 10
	q = y
	goto d
U:
	g = 0
	h = e
	i = e
	j = e
	k = e
	goto c
j:
	t = K + 16
	u = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if uint32(x) < 4 {
		goto W
	}
	L = l0 + 96
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aY == 6 {
		goto X
	}
	ae = 4
	af = Fn9542(m, L, ae)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if af != 0 {
		N = af
		goto k
	}
	n = L
	o = 4
	p = ae
	q = y
	goto d
V:
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aW
	goto j
W:
	g = 0
	h = e
	i = e
	j = t
	k = u
	goto c
k:
	A = N + 16
	B = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = 0
	if x != 5 {
		g = O
		h = A
		i = B
		j = t
		k = u
		goto c
	}
	P = l0 + 112
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ag == 6 {
		goto P
	}
	if ag == 1 {
		g = O
		h = A
		i = B
		j = t
		k = u
		goto c
	}
	Q = 5
	ah = Fn9542(m, P, Q)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if ah != 0 {
		aj = ah
		goto i
	}
	n = P
	o = Q
	p = Q
	q = y
	goto d
X:
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aZ
	goto k
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 16
	Fn11869(m, 0, 8893807, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
u:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	am = ba - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am == al {
		goto Y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bc&-1008 != 0 {
		goto l
	}
	Fn11207(m, v)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto v
Y:
	Fn11591(m, v)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto l
w:
	if k != 0 {
		goto Z
	}
	ao = 9
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an
	if i != 0 {
		goto ab
	}
	ap = 9067852
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap
	bf = Fn11843(m, s+-4, 0, 9260839, s+-32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto B
Z:
	be = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	ao = be
	goto aa
ab:
	ap = h
	goto ac
x:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	aq = bh
	goto y
z:
	ar = h
	goto A
C:
	at = as
ad:
	Fn27076(m, at)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	au = Fn27096(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if au != 0 {
		at = au
		goto ad
	}
	goto D
g:
	G = 0
	if l == G {
		W = G
		goto m
	}
	aL = l + 132
ae:
	H = *(*int32)(unsafe.Add(a, uint32(aL)))
	if H == 0 {
		W = G
		goto m
	}
	cr = int32(*(*int8)(unsafe.Add(a, uint32(H)+4)))
	if 67 != cr {
		aL = H
		goto ae
	}
	W = H + 5
m:
	Fn4465(m, b, G, 7, W, 0, 8978074, 827)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn27076(m, l)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn27948(m, w, 9209722)
	a = m.M
	if cu != 0 {
		goto af
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
E:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if bu != 0 {
	}
	goto g
F:
	aw = 7
	goto G
H:
	ax = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ax == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ay = ax
	D = bz
ag:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	if bA == 0 {
		goto o
	}
	bB = Fn4471(m, f, D)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, _consts[8]))
	if bD != 0 {
		goto b
	}
	R = 0
	Fn4465(m, b, R, 7, R, R, 8978074, 777)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = Fn27948(m, w, 9209722)
	a = m.M
	if bF != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	az = ay - 1
	if az != 0 {
		ay = az
		D = D + (by<<1&8 ^ 24)
		goto ag
	}
	goto h
ah:
	Fn4327(m, b, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ai
I:
	m.T0[aC].(func(*base.Module, int32))(m, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, _consts[8]))
	if bL != 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aD = bM
	goto J
L:
	Fn11459(m, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, _consts[8]))
	if bY != 0 {
		goto b
	}
	S = 0
	Fn4465(m, b, S, 7, S, S, 8978074, 802)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn27948(m, w, 9209722)
	a = m.M
	if b0 != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
aj:
	Fn4327(m, b, 0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto ak
p:
	cp = Fn27948(m, w, 9209722)
	a = m.M
	if cp != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aK
	goto b
an:
	aF = 0
	r = aE
ao:
	if r == 0 {
		goto ap
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)+28))
	aG = cj
aq:
	if aG != 1 {
		goto ar
	}
	V = aF
as:
	Fn27076(m, r)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = Fn27096(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aI != 0 {
		aF = V
		r = aI
		goto ao
	}
	if V != 0 {
		goto at
	}
	aJ = 3
au:
	aK = aJ
	goto p
M:
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = Fn27096(m, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aE != 0 {
		goto an
	}
	aK = 3
	goto p
N:
	Fn4327(m, b, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto O
ap:
	aG = 7
	goto aq
ar:
	E = 0
	if r == E {
		U = E
		goto q
	}
	aH = r + 132
av:
	F = *(*int32)(unsafe.Add(a, uint32(aH)))
	if F == 0 {
		U = E
		goto q
	}
	ck = int32(*(*int8)(unsafe.Add(a, uint32(F)+4)))
	if 67 != ck {
		aH = F
		goto av
	}
	U = F + 5
q:
	Fn4465(m, b, E, 7, U, 0, 8978074, 818)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	V = 1
	goto as
at:
	aJ = 2
	goto au
al:
	Fn4327(m, b, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto am
af:
	Fn4327(m, b, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn4548(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, e, d, aq, ar, as, I, k, at, J, K, au, L, av, a2, aw int32
	var N, a3, o, O, p, a4, P, l, ax, Q, ay, az, R, q, a5, S int32
	var T, U, V, W, r, aA, g, aB, s, aC, aD, aE, t, a6, X, Y int32
	var Z, aa, u, aF, h, aG, v, aH, aI, aJ, w, a7, ab, aK, ac, ad int32
	var ae, af, x, aL, i, aM, y, aN, aO, aP, z, a8, ag, aQ, ah, ai int32
	var aj, ak, A, aR, j, aS, B, aT, aU, aV, C, a9, ba, aW, al, D int32
	var bb, am, bc, aX, an, aY, ao, E, bd, aZ, F, be, ap, G, H, a0 int32
	var f, b, c, a1 int32
	n = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = d - e
	if aq <= 1 {
		goto g
	}
h:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch ar - 34 {
	case 0:
		goto i
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 58, 59, 60, 61:
		goto j
	case 5:
		goto k
	case 11:
		goto l
	case 13:
		goto m
	case 24:
		goto n
	case 29:
		goto o
	case 57:
		goto p
	case 62:
		goto q
	default:
	}
	if ar == 0 {
		goto c
	}
j:
	as = 6
	I = e + 1
	if uint32(d) <= uint32(I) {
		b = I
		c = as
		goto a
	}
	k = I
r:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch at - 34 {
	case 0, 5, 11, 13, 24, 29, 57, 62:
		f = k
		goto b
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 58, 59, 60, 61:
		goto s
	default:
	}
	if at == 0 {
		f = k
		goto b
	}
s:
	J = k + 1
	if uint32(J) < uint32(d) {
		k = J
		goto r
	}
	b = J
	c = as
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	a1 = c
t:
	return a1
g:
	if uint32(d-1) <= uint32(e) {
		a1 = 6
		goto t
	}
	goto h
b:
	b = f
	c = 1
	goto a
c:
	a0 = 1
	b = e + a0
	c = a0
	goto a
d:
	if H != 0 {
		f = G
		goto b
	}
	goto c
n:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch bc - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
		goto u
	case 10:
		goto v
	default:
		goto c
	}
o:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ba != 63 {
		goto w
	}
	aW = 6
	al = e + 2
	if uint32(d) <= uint32(al) {
		b = al
		c = aW
		goto a
	}
	D = al
x:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bb != 63 {
		f = D
		goto b
	}
	am = D + 1
	if uint32(am) < uint32(d) {
		D = am
		goto x
	}
	b = am
	c = aW
	goto a
p:
	ag = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aQ == 0 {
		goto c
	}
	ah = ag
	ai = ag
	aj = aQ
	ak = n
y:
	if aj != 93 {
		goto z
	}
	A = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	aR = 6
	if uint32(d) <= uint32(A) {
		b = A
		c = aR
		goto a
	}
	j = A
A:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aS == 93 {
		goto B
	}
	if aS == 0 {
		f = j
		goto b
	}
	aT = j
	aU = j
	aV = 3
C:
	C = aU + 1
	if uint32(d) <= uint32(C) {
		goto D
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ah = aT
	ai = C
	aj = a9
	ak = aV
	goto y
q:
	ab = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aK == 0 {
		goto c
	}
	ac = ab
	ad = ab
	ae = aK
	af = n
E:
	if ae != 96 {
		goto F
	}
	x = ad + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	aL = 6
	if uint32(d) <= uint32(x) {
		b = x
		c = aL
		goto a
	}
	i = x
G:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aM == 96 {
		goto H
	}
	if aM == 0 {
		f = i
		goto b
	}
	aN = i
	aO = i
	aP = 4
I:
	z = aO + 1
	if uint32(d) <= uint32(z) {
		goto J
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ac = aN
	ad = z
	ae = a8
	af = aP
	goto E
K:
	X = K
	Y = K
	Z = au
	aa = n
L:
	if Z != 34 {
		goto M
	}
	u = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	aF = 6
	if uint32(d) <= uint32(u) {
		b = u
		c = aF
		goto a
	}
	h = u
N:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aG == 34 {
		goto O
	}
	if aG == 0 {
		f = h
		goto b
	}
	aH = h
	aI = h
	aJ = 1
P:
	w = aI + 1
	if uint32(d) <= uint32(w) {
		goto Q
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	X = aH
	Y = w
	Z = a7
	aa = aJ
	goto L
R:
	T = L
	U = L
	V = av
	W = n
S:
	if V != 39 {
		goto T
	}
	r = U + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	aA = 6
	if uint32(d) <= uint32(r) {
		b = r
		c = aA
		goto a
	}
	g = r
U:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aB == 39 {
		goto V
	}
	if aB == 0 {
		f = g
		goto b
	}
	aC = g
	aD = g
	aE = 2
W:
	t = aD + 1
	if uint32(d) <= uint32(t) {
		goto X
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	T = aC
	U = t
	V = a6
	W = aE
	goto S
Y:
	q = N
Z:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if a5 == 10 {
		f = q
		goto b
	}
	S = q + 1
	if uint32(S) < uint32(d) {
		q = S
		goto Z
	}
	b = S
	c = aw
	goto a
m:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if a3 != 42 {
		goto c
	}
	o = 6
	O = e + 2
	if uint32(d) <= uint32(O) {
		b = O
		c = o
		goto a
	}
	p = O
aa:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a4 != 42 {
		az = p
		goto e
	}
	P = p + 1
	if uint32(d) <= uint32(P) {
		b = P
		c = o
		goto a
	}
	l = P
ab:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ax == 42 {
		goto ac
	}
	if ax != 47 {
		az = l
		goto e
	}
	ay = 1
	b = l + ay
	c = ay
	goto a
l:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if a2 != 45 {
		goto c
	}
	aw = 6
	N = e + 2
	if uint32(d) <= uint32(N) {
		b = N
		c = aw
		goto a
	}
	goto Y
k:
	L = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if av == 0 {
		goto c
	}
	goto R
i:
	K = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if au == 0 {
		goto c
	}
	goto K
ad:
	b = R
	c = o
	goto a
e:
	R = az + 1
	if uint32(R) < uint32(d) {
		p = R
		goto aa
	}
	goto ad
ac:
	Q = l + 1
	if uint32(Q) < uint32(d) {
		l = Q
		goto ab
	}
	b = Q
	c = o
	goto a
T:
	if V == 0 {
		G = T
		H = W
		goto d
	}
	aC = T
	aD = U
	aE = W
	goto W
V:
	s = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if uint32(s) < uint32(d) {
		g = s
		goto U
	}
	b = s
	c = aA
	goto a
X:
	b = t
	c = 6
	goto a
M:
	if Z == 0 {
		G = X
		H = aa
		goto d
	}
	aH = X
	aI = Y
	aJ = aa
	goto P
O:
	v = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	if uint32(v) < uint32(d) {
		h = v
		goto N
	}
	b = v
	c = aF
	goto a
Q:
	b = w
	c = 6
	goto a
F:
	if ae == 0 {
		G = ac
		H = af
		goto d
	}
	aN = ac
	aO = ad
	aP = af
	goto I
H:
	y = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if uint32(y) < uint32(d) {
		i = y
		goto G
	}
	b = y
	c = aL
	goto a
J:
	b = z
	c = 6
	goto a
z:
	if aj == 0 {
		G = ah
		H = ak
		goto d
	}
	aT = ah
	aU = ai
	aV = ak
	goto C
B:
	B = j + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	if uint32(B) < uint32(d) {
		j = B
		goto A
	}
	b = B
	c = aR
	goto a
D:
	b = C
	c = 6
	goto a
w:
	b = e + 1
	c = 3
	goto a
ae:
	b = E
	c = 2
	goto a
af:
	F = an
ag:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if be != 58 {
		f = F
		goto b
	}
	ap = F + 1
	if uint32(ap) < uint32(d) {
		F = ap
		goto ag
	}
	b = ap
	c = aX
	goto a
u:
	aY = 6
	ao = e + 2
	if uint32(d) <= uint32(ao) {
		b = ao
		c = aY
		goto a
	}
	E = ao
ah:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch bd - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
		goto ai
	default:
		goto ae
	}
v:
	aX = 6
	an = e + 2
	if uint32(d) <= uint32(an) {
		b = an
		c = aX
		goto a
	}
	goto af
f:
	b = aq + e
	c = aY
	goto a
ai:
	aZ = E + 1
	if aZ != d {
		E = aZ
		goto ah
	}
	goto f
	goto f
}
func Fn4692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, Y, b, Z, y, h, aa, ab, ac, o, z, ad, ae, af, A, ag int32
	var ah, ai, aj, k, c, ak, p, al, am, an, ao, ap, B, C, q, r int32
	var D, aq, E, ar, F, s, G, t, as, at, H, au, I, e, av, J int32
	var K, aw, ax, ay, az, aA, aB, aC, L, l, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, N, O, P, aL, aM, aN, aO, u, aP, Q, aQ, aR, aS, aT int32
	var aU, aV, R, aW, aX, aY, aZ, a0, a1, a2, S, a3, j, g, a4, v int32
	var a5, T, a6, U, V, a7, W, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, d, bi, n, bj, bk, X, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var f int32
	var i, w, bu, bv, bw, bx, by, bz, bA int64
	_, _ = bj, bn
	x = 0
	Y = m.G0
	b = Y - 256
	m.G0 = b
	Z = Fn27955(m, l1)
	a = m.M
	y = 2
	h = Fn4836(m, l1, Z, x, y, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	o = 0
	z = Fn4877(m, h+16, ac, o, o, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	A = af - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto c
	}
	Fn9438(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if ah != 1 {
		goto d
	}
	if z != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn9217(m, l0, l4, l3, 37, 8927815, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = b + 256
	return f
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9217(m, l0, l4, l3, 16, 8930824, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = x
	goto b
d:
	k = 0
	c = Fn4853(m, l0, l4, l1, 8425703, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c == 0 {
		f = k
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if am != 0 {
		goto l
	}
e:
	Fn7980(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn9217(m, l0, l4, l3, 61, 9278729, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	f = k
	goto b
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z)+228)))
	if ai&128 != 0 {
		goto d
	}
	goto k
l:
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ap == 4 {
		goto m
	}
n:
	Fn7980(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l1
	Fn9217(m, l0, l4, l3, 44, 9278550, b+160)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = k
	goto b
o:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = 0
	e = Fn4877(m, H+16, au, I, I, b+172)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	K = J + 17
	if e == 0 {
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = 1
	l = Fn4879(m, e, K, aC-L, 2, b+172, L)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if l != 0 {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = N + 17
	P = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if P != 0 {
		goto r
	}
	u = 0
	aP = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Q = 1
	aQ = Fn4879(m, e, O, aP-Q, u, b+172, Q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if R != 0 {
		goto t
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+228)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	j = a3 - 1
	g = Fn9485(m, j&-8+24)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	v = g + 16
	if j != 0 {
		goto u
	}
v:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(j+v))) = uint8(a5)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(e)+228)))
	Fn7980(m, c)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	U = e + 36
	V = Fn11283(m, U, g, b+240)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if V != 0 {
		goto w
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	Fn9217(m, l0, l4, l3, 26, 8922738, b - -64)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	f = 0
	goto b
m:
	B = p + 16
	C = 8620901
	if B == C {
		goto x
	}
	q = B
	r = C
	D = 4
y:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[25]))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[25]))))
	if E == F {
		goto z
	}
	t = E - F
f:
	if t == 0 {
		goto o
	}
	goto n
x:
	t = 0
	goto f
A:
	t = 0
	goto f
z:
	s = 1
	G = D - s
	if G != 0 {
		q = q + s
		r = r + s
		D = G
		goto y
	}
	goto A
p:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	Fn9217(m, l0, l4, l3, 26, 8572473, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn9438(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn7980(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = k
	goto b
g:
	Fn7980(m, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	f = 0
	goto b
q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+106)))
	if aE&32 != 0 {
		goto B
	}
C:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI + 17
	Fn9217(m, l0, l4, l3, 18, 8499842, b+144)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
B:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+48))
	Fn9438(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn9438(m, l)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto C
r:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	Fn9217(m, l0, l4, l3, 26, 8579518, b+128)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn9438(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto g
s:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aS + 17
	Fn9217(m, l0, l4, l3, 18, 8500276, b+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn7980(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	f = u
	goto b
t:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW + 17
	Fn9217(m, l0, l4, l3, 26, 8579518, b+96)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn9438(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn7980(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	f = u
	goto b
u:
	base.MemoryCopy(m, v, S+17, j)
	goto v
h:
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = w
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 2194728288767
	bu = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = g
	bx = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = bA
	bi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bi
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(a9)
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+97)) = w
	*(*uint8)(unsafe.Add(a, uint32(d)+105)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+106)) = uint16(a8)
	bj = Fn4818(m, e, b+172)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if X != 0 {
		goto D
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn4887(m, e, v, br)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	f = 1
	goto b
E:
	bg = Fn9467(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	d = bg
	goto h
w:
	W = 128
	a8 = a2<<2&W | T&64 | 11
	a9 = T << 25 >> 31 & 53
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if ba&W == 0 {
		goto E
	}
	bb = Fn9436(m, 112)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	d = bb
	goto h
D:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	Fn9217(m, l0, l4, l3, 26, 8579637, b+80)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn11308(m, U, g)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn9438(m, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	f = n
	goto b
}
func Fn4893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, bi, b, bj, bk, ao, bl, ap, f, aq, bm, t, l, S, G, y int32
	var ar, H, as, at, T, au, av, aw, bn, e, bo, bp, z, ax, bq, n int32
	var o, U, V, ay, az, br, I, A, aA, J, aB, aC, aD, W, aE, aF int32
	var bs, g, bt, bu, X, bv, bw, Y, bx, by, bz, bA, h, bB, bC, bD int32
	var bE, bF, i, bG, bH, bI, aG, bJ, bK, aH, bL, p, bM, bN, bO, aI int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, aJ, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, B, u, ca, aK, cb, cc, cd, K, aL, ce int32
	var q, r, Z, aa, aM, aN, cf, L, C, aO, N, aP, aQ, aR, ab, aS int32
	var aT, cg, s, ch, ci, cj, ac, aU, ck, j, v, O, ad, aV, cl, ae int32
	var aW, aX, D, cm, af, E, cn, aY, ag, aZ, co, d, c, F, a0, a1 int32
	var ah, cp, a2, P, a3, cq, cr, a4, a5, a6, a7, a8, cs, ct, cu, cv int32
	var Q, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, w, cO, cP, x, k, cQ, cR, cS, cT, cU, ai, a9, R int32
	var ba, aj, cV, bb, cW, cX, ak, cY, bc, bd, cZ, al, be, c0, c1, c2 int32
	var c3, c4, c5, c6, bf int32
	var bg, am, bh, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int64
	var dk, dl, dm, dn int64
	_, _, _, _, _, _, _, _, _, _ = bj, bz, bC, bJ, bW, b4, cm, cq, ct, c5
	an = 0
	bi = m.G0
	b = bi - 1376
	m.G0 = b
	bj = Fn9248(m, l1, an, an)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if ao != 0 {
		goto f
	}
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	switch ap - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	case 15, 16, 17:
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 3
j:
	z = b + 80
	*(*int64)(unsafe.Add(a, uint32(z)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = -6534734903820487822
	*(*int64)(unsafe.Add(a, uint32(z))) = -4942790177982912921
	ax = Fn9235(m, l1, b+352, 1024)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ax != 0 {
		goto m
	}
n:
	Fn2240(m, b+288, b+80)
	a = m.M
	g = Fn9463(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(bu)
	dg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = dj
	x = g
	k = 32
c:
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if cQ == 1 {
		goto o
	}
	cT = Fn9488(m, k, 2, 1)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ai = cT
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = ai
	a9 = 0
	if k != 0 {
		goto q
	}
	al = a9
	be = ai
r:
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(al+be))) = uint8(c0)
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = al
	bf = x
s:
	m.G0 = b + 1376
	return bf
a:
	return 0
f:
	Fn9438(m, ao)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 0
	goto g
b:
	bf = 0
	goto s
t:
	Fn15598(m, h)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn15016(m, i)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn9438(m, p)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c4 + 16
	c5 = Fn11843(m, l2, 0, 9275140, b+32)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto b
h:
	ac = b + 80
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(ac))) = 0
	aU = Fn9235(m, l1, b+352, 1024)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aU != 0 {
		goto u
	}
v:
	d = b + 288
	c = b + 80
	F = b + 104
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = 63
	ah = a0 & a1
	cp = 128
	*(*uint8)(unsafe.Add(a, uint32(F+ah))) = uint8(cp)
	a2 = ah + 1
	P = ah ^ a1
	if 7 < uint32(P) {
		goto w
	}
	if P != 0 {
		goto x
	}
y:
	a3 = 64
	cq = Fn7725(m, c, F, a3)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = a3
	a5 = cr
	a6 = 0
z:
	a7 = a4 - 8
	if a7 != 0 {
		goto A
	}
B:
	a8 = a5 << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = a8
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cs
	ct = Fn7725(m, c, F, 64)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cu)
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = 8
	cw = int32(uint32(cv) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(cw)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(cy)
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(cz)
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cB = int32(uint32(cA) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(cB)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(cC)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(cD)
	cE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cG = int32(uint32(cF) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(cG)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(cH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cJ)
	cK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cL = int32(uint32(cK) >> (uint(Q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(cL)
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(cN)
	Fn22760(m, c, 152)
	a = m.M
	w = Fn9461(m)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+32)) = uint8(cP)
	dm = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dn
	x = w
	k = 16
	goto c
i:
	K = b + 80
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = 3285377520
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(K))) = -1167088121787636991
	aL = Fn9235(m, l1, b+352, 1024)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aL != 0 {
		goto C
	}
D:
	Fn7772(m, b+288, b+80)
	a = m.M
	s = Fn9461(m)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 85899345920
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+36)) = uint8(ci)
	dk = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = dl
	cj = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = cj
	x = s
	k = 20
	goto c
l:
	switch ap - 17 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	X = 23438188
e:
	bv = *(*int32)(unsafe.Add(a, _consts[27]))
	bw = *(*int32)(unsafe.Add(a, _consts[28]))
	Y = Fn14289(m, bv, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if Y == 0 {
		goto G
	}
	h = Fn16149(m, Y, 0, 9355702)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = Fn14230(m, Y)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if h == 0 {
		goto H
	}
	i = Fn15015(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if i == 0 {
		goto I
	}
	aH = Fn15623(m, h)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	p = Fn9485(m, aH+1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = Fn15021(m, i, X)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		goto t
	}
J:
	aI = Fn9235(m, l1, b+352, 1024)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if aI == 0 {
		goto K
	}
	bQ = Fn15023(m, i, b+352, aI)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ != 0 {
		goto J
	}
	Fn15598(m, h)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15016(m, i)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn9438(m, p)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV + 16
	bW = Fn11843(m, l2, 0, 9275193, b - -64)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
k:
	f = b + 80
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = bg
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = bg
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(f))) = 7640891576956012808
	aq = Fn9235(m, l1, b+352, 1024)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if aq != 0 {
		goto L
	}
M:
	Fn2250(m, b+288, b+80)
	a = m.M
	e = Fn9466(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = df
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(bp)
	x = e
	k = 64
	goto c
L:
	t = aq
N:
	l = b + 80
	S = b + 352
	am = *(*int64)(unsafe.Add(a, uint32(l)+64))
	bh = am + base.I64_extend_i32_u(t)<<3
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = bh
	G = int32(uint32(base.I32_wrap_i64(am))>>3) & 127
	if uint64(bh) < uint64(am) {
		goto O
	}
P:
	y = 128 - G
	if uint32(y) <= uint32(t) {
		goto Q
	}
	T = 0
	au = G
R:
	av = t - T
	if av != 0 {
		goto S
	}
T:
	aw = Fn9235(m, l1, b+352, 1024)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if aw != 0 {
		t = aw
		goto N
	}
	goto M
O:
	c7 = *(*int64)(unsafe.Add(a, uint32(l)+72))
	*(*int64)(unsafe.Add(a, uint32(l)+72)) = c7 + 1
	goto P
Q:
	ar = b + 160
	if y != 0 {
		goto U
	}
V:
	Fn2245(m, l, ar)
	a = m.M
	if uint32(G^255) < uint32(t) {
		goto W
	}
	at = y
X:
	T = at
	au = 0
	goto R
U:
	base.MemoryCopy(m, ar+G, S, y)
	goto V
W:
	H = y
Y:
	Fn2245(m, l, S+H)
	a = m.M
	as = H + 128
	if uint32(H+255) < uint32(t) {
		H = as
		goto Y
	}
	at = as
	goto X
S:
	base.MemoryCopy(m, l+au+80, S+T, av)
	goto T
m:
	n = ax
Z:
	o = b + 80
	U = b + 352
	V = *(*int32)(unsafe.Add(a, uint32(o)+32))
	ay = 3
	az = V + n<<(uint(ay)%32)
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = az
	br = *(*int32)(unsafe.Add(a, uint32(o)+36))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = br + base.B2i32(uint32(az) < uint32(V)) + int32(uint32(n)>>29)
	I = int32(uint32(V)>>(uint(ay)%32)) & 63
	A = 64 - I
	if uint32(A) <= uint32(n) {
		goto aa
	}
	aD = I
	W = 0
ab:
	aE = n - W
	if aE != 0 {
		goto ac
	}
ad:
	aF = Fn9235(m, l1, b+352, 1024)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if aF != 0 {
		n = aF
		goto Z
	}
	goto n
aa:
	aA = b + 120
	if A != 0 {
		goto ae
	}
af:
	Fn2239(m, o, aA)
	a = m.M
	if uint32(I^127) < uint32(n) {
		goto ag
	}
	aC = A
ah:
	aD = 0
	W = aC
	goto ab
ae:
	base.MemoryCopy(m, aA+I, U, A)
	goto af
ag:
	J = A
ai:
	Fn2239(m, o, U+J)
	a = m.M
	aB = J - -64
	if uint32(J+127) < uint32(n) {
		J = aB
		goto ai
	}
	aC = aB
	goto ah
ac:
	base.MemoryCopy(m, o+aD+40, U+W, aE)
	goto ad
E:
	X = 23438412
	goto e
F:
	X = 23438860
	goto e
G:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = by + 16
	bz = Fn11843(m, l2, 0, 8802840, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
H:
	bE = Fn9494(m, 8408350)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bE
	goto b
I:
	Fn15598(m, h)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bI + aG
	bJ = Fn11843(m, l2, 0, 9275140, b+aG)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
K:
	aJ = 0
	bY = Fn15627(m, i, p, b+80, h, aJ, aJ)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		goto aj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(p+b6))) = uint8(b7)
	Fn15598(m, h)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn15016(m, i)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	u = Fn9485(m, B&-8+24)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	aK = u + 16
	if B != 0 {
		goto ak
	}
al:
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aK))) = uint8(cb)
	Fn9438(m, p)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)+12))
	x = u
	k = cd
	goto c
aj:
	Fn15598(m, h)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15016(m, i)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn9438(m, p)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b3 + 16
	b4 = Fn11843(m, l2, 0, 8802902, b+48)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
ak:
	base.MemoryCopy(m, aK, p, B)
	goto al
C:
	q = aL
am:
	r = b + 80
	Z = b + 352
	aa = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aM = 3
	aN = aa + q<<(uint(aM)%32)
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aN
	cf = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = cf + base.B2i32(uint32(aN) < uint32(aa)) + int32(uint32(q)>>29)
	L = int32(uint32(aa)>>(uint(aM)%32)) & 63
	C = 64 - L
	if uint32(C) <= uint32(q) {
		goto an
	}
	aR = L
	ab = 0
ao:
	aS = q - ab
	if aS != 0 {
		goto ap
	}
aq:
	aT = Fn9235(m, l1, b+352, 1024)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if aT != 0 {
		q = aT
		goto am
	}
	goto D
an:
	aO = b + 108
	if C != 0 {
		goto ar
	}
as:
	Fn7771(m, r, aO)
	a = m.M
	if uint32(L^127) < uint32(q) {
		goto at
	}
	aQ = C
au:
	aR = 0
	ab = aQ
	goto ao
ar:
	base.MemoryCopy(m, aO+L, Z, C)
	goto as
at:
	N = C
av:
	Fn7771(m, r, Z+N)
	a = m.M
	aP = N - -64
	if uint32(N+127) < uint32(q) {
		N = aP
		goto av
	}
	aQ = aP
	goto au
ap:
	base.MemoryCopy(m, r+aR+28, Z+ab, aS)
	goto aq
u:
	j = aU
aw:
	v = b + 80
	O = b + 352
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	aV = (ad + j) & 536870911
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	cl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cl + base.B2i32(uint32(aV) < uint32(ad)) + int32(uint32(j)>>29)
	ae = ad & 63
	if ae != 0 {
		goto ax
	}
	af = O
	E = j
ay:
	if uint32(E) < 64 {
		goto az
	}
	cn = Fn7725(m, v, af, E&-64)
	a = m.M
	aY = cn
	ag = E & 63
aA:
	if ag == 0 {
		goto d
	}
	base.MemoryCopy(m, b+104, aY, ag)
d:
	aZ = Fn9235(m, l1, b+352, 1024)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if aZ != 0 {
		j = aZ
		goto aw
	}
	goto v
ax:
	aW = b + 104
	aX = aW + ae
	D = 64 - ae
	if uint32(j) < uint32(D) {
		goto aB
	}
	if D != 0 {
		goto aC
	}
aD:
	cm = Fn7725(m, v, aW, 64)
	a = m.M
	af = O + D
	E = j - D
	goto ay
aB:
	if j == 0 {
		goto d
	}
	base.MemoryCopy(m, aX, O, j)
	goto d
aC:
	base.MemoryCopy(m, aX, O, D)
	goto aD
az:
	aY = af
	ag = E
	goto aA
w:
	a4 = P
	a5 = a0
	a6 = a2
	goto z
x:
	base.MemoryFill(m, F+a2, int32(0), P)
	goto y
A:
	base.MemoryFill(m, F+a6, int32(0), a7)
	goto B
o:
	cR = Fn9489(m, k, 2, 1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	ai = cR
	goto p
q:
	R = a9
	ba = k
	aj = x + 16
aE:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bb)>>4))+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(cV+R))) = uint8(cW)
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	ak = 1
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bb&15)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(cX+R+ak))) = uint8(cY)
	bc = R + 2
	bd = ba - ak
	if bd != 0 {
		R = bc
		ba = bd
		aj = aj + ak
		goto aE
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	al = bc
	be = cZ
	goto r
}
func Fn5391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, bd, b, be, l, bf, bg, ai, bh, bi, y, K, L, bj, aj, bk int32
	var bl, bm, bn, bo, ak, bp, N, z, al, O, am, bq, an, ao, i, h int32
	var j, d, br, bs, n, ap, bt, bu, o, bv, aq, ar, P, Q, as, bw int32
	var at, bx, au, R, av, S, by, aw, ax, bz, bA, A, T, ay, U, az int32
	var V, p, q, W, bB, bC, aA, aB, aC, B, C, bD, bE, bF, aD, X int32
	var aE, Y, r, s, Z, bG, bH, aF, aG, aH, D, E, bI, bJ, bK, aI int32
	var aa, aJ, ab, t, u, ac, bL, bM, aK, aL, aM, F, G, bN, bO, bP int32
	var aN, e, f, g, aO, v, H, I, ad, aP, bQ, bR, bS, bT, bU, bV int32
	var aQ, bW, bX, bY, aR, bZ, b0, b1, b2, b3, b4, b5, ae, aS, b6, b7 int32
	var w, aT, aU, aV, b8, aW, af, b9, ca, aX, aY, cb, aZ, cc, a0, cd int32
	var ce, cf, cg, ch, a1, ci, cj, a2, ck, a3, cl, cm, J, a4, cn, co int32
	var x, a5, a6, a7, cp, a8, ag, cq, cr, a9, cs, ah, ct, cu, cv, cw int32
	var cx, cy, cz, cA, cB, cC, cD, cE, cF, k int32
	var cG, cH, ba, cI, cJ, bb, cK, cL, bc float64
	c = 0
	bd = m.G0
	b = bd - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*uint16)(unsafe.Add(a, uint32(b)+42)) = uint16(c)
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 76
	l = -1
	bf = Fn9560(m, be, 8993362, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == -1 {
		k = l
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	switch bh - 4 {
	case 0, 1:
		K = 5
		goto j
	default:
	case 3:
		goto v
	}
k:
	aj = 0
	Fn8924(m, aj, 2, 8527144, aj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	k = l
c:
	m.G0 = b + 96
	return k
a:
	return 0
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if al == 0 {
		v = c
		H = c
		I = c
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if am == 0 {
		v = c
		H = c
		I = c
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(O)+16))
	an = 0
	ao = am
	i = bq
	h = c
	j = c
	d = c
w:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if br&4 != 0 {
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)+20))
	n = bs
	ap = i + 24
y:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	switch bt {
	case 0:
		e = h
		f = j
		g = d
		goto b
	default:
		o = i
	case 10:
		goto z
	}
A:
	if n != 0 {
		goto B
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bA != 6 {
		e = h
		f = j
		g = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	T = A + 16
	ay = 9125961
	U = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if az == U {
		B = ay
		C = U
		goto e
	}
	V = A + 17
	p = ay
	q = az
C:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if W == 0 {
		goto D
	}
	if q == W {
		goto m
	}
	bB = Fn27806(m, q)
	a = m.M
	bC = Fn27806(m, W)
	a = m.M
	if bB == bC {
		goto m
	}
	B = p
	C = q
e:
	bD = Fn27806(m, C)
	a = m.M
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bF = Fn27806(m, bE)
	a = m.M
	if bD-bF == 0 {
		goto E
	}
	aD = 9125883
	X = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aE == X {
		D = aD
		E = X
		goto f
	}
	Y = A + 17
	r = aD
	s = aE
F:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if Z == 0 {
		goto G
	}
	if s == Z {
		goto n
	}
	bG = Fn27806(m, s)
	a = m.M
	bH = Fn27806(m, Z)
	a = m.M
	if bG == bH {
		goto n
	}
	D = r
	E = s
f:
	bI = Fn27806(m, E)
	a = m.M
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bK = Fn27806(m, bJ)
	a = m.M
	if bI-bK == 0 {
		goto H
	}
	aI = 9019566
	aa = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aJ == aa {
		F = aI
		G = aa
		goto g
	}
	ab = A + 17
	t = aI
	u = aJ
I:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ac == 0 {
		goto J
	}
	if u == ac {
		goto o
	}
	bL = Fn27806(m, u)
	a = m.M
	bM = Fn27806(m, ac)
	a = m.M
	if bL == bM {
		goto o
	}
	F = t
	G = u
g:
	bN = Fn27806(m, G)
	a = m.M
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bP = Fn27806(m, bO)
	a = m.M
	if bN-bP != 0 {
		goto K
	}
	aN = 2
L:
	e = h
	f = j
	g = aN
b:
	aO = ao - 1
	if aO != 0 {
		an = n
		ao = aO
		i = ap
		h = e
		j = f
		d = g
		goto w
	}
	v = e
	H = f
	I = g
l:
	ad = 0
	if v != 0 {
		goto M
	}
	aP = ad
N:
	Fn5440(m, b+56, N+base.B2i32(I != ad)+base.B2i32(H != ad)+aP, 9106662, 14)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn5480(m, b+56, bR, bS, l1, l4)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l4 != 0 {
		goto O
	}
	aQ = 0
P:
	Fn5480(m, b+56, bU, bV, l1, aQ)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if l4 == 0 {
		goto p
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	if bX == bY {
		goto p
	}
	aR = 0
	Fn8924(m, aR, 2, 8454546, aR)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9438(m, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	k = l
	goto c
Q:
	N = y + 4
	z = 1
	goto d
h:
	ak = 0
	Fn8924(m, ak, 2, 8648642, ak)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	k = l
	goto c
R:
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+24))
	if bo != 2 {
		goto h
	}
	N = K + 3
	z = 0
	goto d
S:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if bm == 0 {
		goto h
	}
	N = K + 2
	z = 0
	goto d
T:
	if uint32(y) < 6 {
		goto k
	}
	if y&1 == 0 {
		goto Q
	}
	goto k
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	switch bj - 6 {
	case 0:
		goto S
	case 1:
		goto R
	default:
		goto h
	}
v:
	bi = *(*int32)(unsafe.Add(a, uint32(ai)))
	y = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	if y != 2 {
		goto T
	}
	K = 6
	goto j
x:
	n = an
	ap = i + 16
	goto y
z:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	o = bu + 8
	goto A
B:
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bv != 5 {
		e = h
		f = j
		g = d
		goto b
	}
	aq = n + 16
	ar = 9022587
	if aq == ar {
		goto U
	}
	P = aq
	Q = ar
	as = 5
V:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[25]))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[25]))))
	if at == au {
		goto W
	}
	S = at - au
q:
	if S != 0 {
		e = h
		f = j
		g = d
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if by == 4 {
		goto X
	}
Y:
	ax = 0
	Fn8924(m, ax, 2, 9289712, ax)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	k = l
	goto c
U:
	S = 0
	goto q
Z:
	S = 0
	goto q
W:
	R = 1
	av = as - R
	if av != 0 {
		P = P + R
		Q = Q + R
		as = av
		goto V
	}
	goto Z
X:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < aw {
		e = aw
		f = j
		g = d
		goto b
	}
	goto Y
aa:
	B = aB
	C = U
	goto e
D:
	B = p
	C = q
	goto e
m:
	aA = 1
	aB = p + aA
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aC != 0 {
		V = V + aA
		p = aB
		q = aC
		goto C
	}
	goto aa
E:
	e = h
	f = 1
	g = d
	goto b
ab:
	D = aG
	E = X
	goto f
G:
	D = r
	E = s
	goto f
n:
	aF = 1
	aG = r + aF
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aH != 0 {
		Y = Y + aF
		r = aG
		s = aH
		goto F
	}
	goto ab
H:
	e = h
	f = 2
	g = d
	goto b
ac:
	F = aL
	G = aa
	goto g
J:
	F = t
	G = u
	goto g
o:
	aK = 1
	aL = t + aK
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aM != 0 {
		ab = ab + aK
		t = aL
		u = aM
		goto I
	}
	goto ac
K:
	aN = d
	goto L
M:
	aP = 2
	goto N
O:
	aQ = b + 42
	goto P
p:
	if z == 0 {
		goto ad
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+8)))
	if cc != 7 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Fn5441(m, b+56, 9072469, 9)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	Fn5476(m, b+56, int32(uint32(ce)>>1))
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	J = a0
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if a4 == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)+8))
	co = *(*int32)(unsafe.Add(a, uint32(J)+16))
	x = co
	a5 = a4
af:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(x+8))))
	switch a6 {
	case 0:
		goto ag
	default:
		a8 = a6
		ag = x
	case 10:
		goto ah
	}
ai:
	if a8&255 == 5 {
		goto aj
	}
	cJ = Fn11645(m, ag)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bb = cJ
ak:
	Fn5475(m, b+56, bb)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
ag:
	a9 = a5 - 1
	if a9 != 0 {
		x = x + (cn<<1&8 ^ 24)
		a5 = a9
		goto af
	}
r:
	if z == 0 {
		goto al
	}
am:
	switch H - 1 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
	}
s:
	if v != 0 {
		goto ap
	}
aq:
	if I == 2 {
		goto ar
	}
t:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cF
	k = 0
	goto c
i:
	Fn5441(m, b+56, 9037134, 8)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if ct == 5 {
		goto as
	}
	cL = Fn11645(m, ah)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bc = cL
at:
	Fn5475(m, b+56, bc)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto r
u:
	cl = *(*int32)(unsafe.Add(a, uint32(a3)))
	Fn5441(m, b+56, 9012711, 5)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	J = cl
	goto ae
au:
	Fn5441(m, b+56, 9061217, 10)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	Fn5441(m, b+56, a1+16, ci)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+8)))
	if ck != 7 {
		goto i
	}
	a3 = a2
	goto u
ad:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+8)))
	if b3 != 7 {
		goto au
	}
	Fn5441(m, b+56, 9029624, 10)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ae = *(*int32)(unsafe.Add(a, uint32(b5)))
	aS = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if aS != 0 {
		goto av
	}
aw:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	if cb == 7 {
		a3 = aY
		goto u
	}
	goto i
av:
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	w = b7
	aT = aS
ax:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	switch aU {
	case 0:
		goto ay
	default:
		aW = aU
		af = w
	case 10:
		goto az
	}
aA:
	if aW&255 == 5 {
		goto aB
	}
	cH = Fn11645(m, af)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ba = cH
aC:
	Fn5475(m, b+56, ba)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
ay:
	aX = aT - 1
	if aX != 0 {
		w = w + (b6<<1&8 ^ 24)
		aT = aX
		goto ax
	}
	goto aw
az:
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	aW = b8
	af = aV + 8
	goto aA
aB:
	cG = *(*float64)(unsafe.Add(a, uint32(af)))
	ba = cG
	goto aC
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+16)))
	a8 = cp
	ag = a7 + 8
	goto ai
aj:
	cI = *(*float64)(unsafe.Add(a, uint32(ag)))
	bb = cI
	goto ak
as:
	cK = *(*float64)(unsafe.Add(a, uint32(ah)))
	bc = cK
	goto at
al:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn5441(m, b+56, cw, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto am
ao:
	Fn5441(m, b+56, 9125883, 4)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto s
an:
	Fn5441(m, b+56, 9125961, 3)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto s
ap:
	Fn5441(m, b+56, 9022587, 5)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn5476(m, b+56, v)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto aq
ar:
	Fn5441(m, b+56, 9019566, 9)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn6941(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a7, b, Q, a8, a9, ba, bb, R, i, f, bc, S, bd, F, G, T int32
	var U, V, l, W, n, X, Y, o, be, Z, aa, bf, bg, ab, bh, p int32
	var bi, bj, bk, bl, bm, bn, bo, bp, ac, ad, bq, br, bs, bt, ae, j int32
	var g, bu, af, bv, H, I, ag, ah, ai, q, aj, r, ak, al, s, bw int32
	var am, an, bx, by, ao, bz, J, bA, t, h, bB, ap, bC, K, L, aq int32
	var ar, as, u, at, v, au, av, bD, bE, bF, bG, c, d, aw, w, ax int32
	var ay, bH, bI, bJ, bK, bL, bM, az, aA, bN, aB, bO, bP, bQ, k, N int32
	var bR, bS, e, bT, aC, aD, bU, x, aE, bV, aF, bW, aG, bX, y, aH int32
	var aI, bY, aJ, bZ, aK, b0, z, aL, b1, aM, b2, aN, b3, A, aO, aP int32
	var b4, aQ, b5, aR, b6, B, aS, b7, aT, b8, aU, b9, C, aV, ca, aW int32
	var cb, aX, cc, D, aY, cd, aZ, a0, ce, O, cf, cg, ch, P, ci, cj int32
	var E, a1, ck, a2, a3, cl, cm, cn, co, cp, cq, a4, a5, cr, a6, cs int32
	_ = bF
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	if l2 != 0 {
		goto h
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 116
	br = Fn9560(m, bq, 8709030, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == -1 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ae = *(*int32)(unsafe.Add(a, uint32(bt)))
	j = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	g = *(*int32)(unsafe.Add(a, _consts[30]))
	if j != g {
		goto i
	}
	am = ae
	an = j
j:
	bx = Fn6942(m, b+80, an, am)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == -1 {
		goto b
	}
	ao = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	J = ao
f:
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	t = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	h = *(*int32)(unsafe.Add(a, _consts[31]))
	if t == h {
		goto g
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bB&1 != 0 {
		goto k
	}
	as = t
l:
	u = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = base.B2i32(u == h)
	if u == h {
		v = at
		goto c
	}
	if u != 0 {
		as = u
		goto l
	}
	v = at
c:
	au = v
m:
	if au != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if av != 0 {
		goto n
	}
o:
	bE = *(*int32)(unsafe.Add(a, _consts[32]))
	bF = Fn9980(m, bE, 8916581, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 120
	a9 = Fn9560(m, a8, 8710479, b+Q)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	R = *(*int32)(unsafe.Add(a, uint32(bb)))
	i = *(*int32)(unsafe.Add(a, uint32(R)+16))
	f = *(*int32)(unsafe.Add(a, _consts[30]))
	if i != f {
		goto p
	}
	Z = R
	aa = i
q:
	bf = Fn6942(m, b+80, aa, Z)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == -1 {
		goto b
	}
	ab = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	p = ab
r:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	bl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	bm = *(*int32)(unsafe.Add(a, _consts[33]))
	bn = Fn9570(m, b+96, bm, 2, b+32, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bn == -1 {
		goto b
	}
	ac = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	J = ac
	goto f
a:
	return
s:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bh + 1
	p = Y
	goto r
p:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bc&1 != 0 {
		goto t
	}
	V = i
u:
	l = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = base.B2i32(l == f)
	if l == f {
		n = W
		goto d
	}
	if l != 0 {
		V = l
		goto u
	}
	n = W
d:
	X = n
v:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	o = *(*int32)(unsafe.Add(a, uint32(Y)))
	if X == 0 {
		goto s
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Z = o
	aa = be
	goto q
t:
	S = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if S == 0 {
		goto w
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)+288))
	F = bd
	G = S - 1
x:
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	U = base.B2i32(T == f)
	if T == f {
		n = U
		goto d
	}
	if G != 0 {
		F = F + 4
		G = G - 1
		goto x
	}
	n = U
	goto d
w:
	X = 0
	goto v
y:
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bz + 1
	J = al
	goto f
i:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bu&1 != 0 {
		goto z
	}
	ai = j
A:
	q = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(q == g)
	if q == g {
		r = aj
		goto e
	}
	if q != 0 {
		ai = q
		goto A
	}
	r = aj
e:
	ak = r
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+124))
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	if ak == 0 {
		goto y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	am = s
	an = bw
	goto j
z:
	af = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if af == 0 {
		goto C
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+288))
	H = bv
	I = af - 1
D:
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	ah = base.B2i32(ag == g)
	if ag == g {
		r = ah
		goto e
	}
	if I != 0 {
		H = H + 4
		I = I - 1
		goto D
	}
	r = ah
	goto e
C:
	ak = 0
	goto B
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = c - 88
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw != 0 {
		goto E
	}
F:
	bP = Fn9461(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	k = c - 84
	N = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	bR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(c-80))) = bR
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	*(*uint8)(unsafe.Add(a, uint32(c-68))) = uint8(N)
	bS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c-76))) = bS
	*(*int32)(unsafe.Add(a, uint32(c-72))) = -1
	e = c - 36
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	aD = Fn11250(m, aC+44, 8659658, 14)
	a = m.M
	if aD != 0 {
		goto G
	}
	x = N
H:
	aE = c + -64
	*(*int32)(unsafe.Add(a, uint32(aE))) = x
	bV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bV != l1 {
		goto I
	}
	aF = 0
J:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = Fn11250(m, bW+44, 8659673, 12)
	a = m.M
	if aG != 0 {
		goto K
	}
	y = 0
L:
	aH = c - 60
	*(*int32)(unsafe.Add(a, uint32(aH))) = y
	aI = 0
	bY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if bY != l1 {
		goto M
	}
	aJ = aI
N:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = Fn11250(m, bZ+44, 8684351, 15)
	a = m.M
	if aK != 0 {
		goto O
	}
	z = 0
P:
	aL = c - 56
	*(*int32)(unsafe.Add(a, uint32(aL))) = z
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if b1 != l1 {
		goto Q
	}
	aM = 0
R:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	b2 = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = Fn11250(m, b2+44, 8684335, 15)
	a = m.M
	if aN != 0 {
		goto S
	}
	A = aI
T:
	aO = c - 52
	*(*int32)(unsafe.Add(a, uint32(aO))) = A
	aP = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if b4 != l1 {
		goto U
	}
	aQ = aP
V:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = Fn11250(m, b5+44, 8684367, 13)
	a = m.M
	if aR != 0 {
		goto W
	}
	B = 0
X:
	aS = c - 48
	*(*int32)(unsafe.Add(a, uint32(aS))) = B
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if b7 != l1 {
		goto Y
	}
	aT = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	b8 = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = Fn11250(m, b8+44, 8684381, 11)
	a = m.M
	if aU != 0 {
		goto aa
	}
	C = aP
ab:
	aV = c - 44
	*(*int32)(unsafe.Add(a, uint32(aV))) = C
	ca = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if ca != l1 {
		goto ac
	}
	aW = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = Fn11250(m, cb+44, 8468147, 11)
	a = m.M
	if aX != 0 {
		goto ae
	}
	D = 0
af:
	aY = c - 40
	*(*int32)(unsafe.Add(a, uint32(aY))) = D
	cd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if cd != l1 {
		goto ag
	}
	aZ = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ce = *(*int32)(unsafe.Add(a, uint32(a0)))
	O = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(O)+256))
	cg = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, O, a0, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cg
	ci = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 776
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cj
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = O
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = a1
	*(*int64)(unsafe.Add(a, uint32(E)+28)) = 4
	ck = *(*int32)(unsafe.Add(a, _consts[8]))
	if ck == a1 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 <= a2 {
		goto ai
	}
	a6 = E
aj:
	Fn9438(m, a6)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto b
k:
	ap = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if ap == 0 {
		goto ak
	}
	bC = *(*int32)(unsafe.Add(a, uint32(t)+288))
	K = bC
	L = ap - 1
al:
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	ar = base.B2i32(aq == h)
	if aq == h {
		v = ar
		goto c
	}
	if L != 0 {
		K = K + 4
		L = L - 1
		goto al
	}
	v = ar
	goto c
ak:
	au = 0
	goto m
n:
	Fn11796(m, av)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto o
E:
	w = c - 84
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 <= ax {
		goto am
	}
	aB = aw
an:
	Fn9438(m, aB)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto F
am:
	ay = ax
ao:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+ay*40)))
	Fn11459(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	bL = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11796(m, bK+bL*40+8)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	aA = az - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if 0 < az {
		ay = aA
		goto ao
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = bN
	goto an
G:
	bU = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = bU
	goto H
I:
	aF = x
	goto J
K:
	bX = *(*int32)(unsafe.Add(a, uint32(aG)))
	y = bX
	goto L
M:
	aJ = y
	goto N
O:
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	z = b0
	goto P
Q:
	aM = z
	goto R
S:
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	A = b3
	goto T
U:
	aQ = A
	goto V
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	B = b6
	goto X
Y:
	aT = B
	goto Z
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	C = b9
	goto ab
ac:
	aW = C
	goto ad
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(aX)))
	D = cc
	goto af
ag:
	aZ = D
	goto ah
ai:
	a3 = a2
ap:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+a3*40)))
	Fn11459(m, cm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	cp = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11796(m, co+cp*40+8)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if 0 < a4 {
		a3 = a5
		goto ap
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = cr
	goto aj
}
func Fn7211(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, be, b, as, bf, at, bg, C, c, au, av, bh, aw, bi, bj, bk int32
	var D, ax, E, ay, az, bl, aA, bm, bn, aB, aC, R, S, T, U, bo int32
	var bp, o, F, aD, bq, br, d, G, aE, bs, bt, bu, aF, p, q, V int32
	var bv, bw, r, bx, aG, by, bz, aH, W, aI, bA, H, aJ, bB, s, t int32
	var X, Y, I, bC, Z, aa, j, aK, ab, aL, ac, aM, ad, aN, aO, aP int32
	var ae, bD, aQ, af, aR, aS, J, bE, f, bF, u, k, aT, bG, bH, e int32
	var K, aU, bI, bJ, bK, v, L, l, aV, bL, bM, aW, bN, bO, ag, bP int32
	var bQ, N, ah, aX, bR, O, aY, bS, w, x, ai, aj, P, bT, ak, al int32
	var n, aZ, am, a0, an, a1, ao, a2, a3, a4, ap, bU, a5, aq, a6, a7 int32
	var Q, bV, g, bW, y, z, bX, bY, a8, bZ, b0, A, a9, b1, b2, h int32
	var b3, ba, b4, b5, b6, bb, b7, B, b8, b9, ar, ca, bc, cb, cc, cd int32
	var ce, cf, cg, bd int32
	var ch, ci int64
	_, _ = cb, cf
	i = 0
	be = m.G0
	b = be - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	as = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if as&-2 != 2 {
		goto n
	}
	at = 9
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bg != 7 {
		goto o
	}
	C = l0 - -64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if au != 6 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
q:
	D = 0
i:
	ax = 1
	if as == 2 {
		o = ax
		goto e
	}
	E = l0 + 80
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ay == 6 {
		goto r
	}
	switch ay - 1 {
	case 0:
		goto s
	default:
	case 3:
		goto t
	}
	aA = 3
	bm = Fn9555(m, E, b+52, b+48, aA)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		goto j
	}
	aB = E
	aC = aA
u:
	R = aB
	S = aC
	T = at
	U = 29
k:
	Fn9525(m, T, S, 0, U, R)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
d:
	m.G0 = b + 80
	return
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if F == 0 {
		goto v
	}
	if o&D == 1 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto x
	}
	X = 1
	Y = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if 57 < Y {
		u = s
		k = X
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if Y <= 47 {
		goto y
	}
z:
	Z = t + 16
	aa = b + 44
	j = 0
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ab = base.B2i32(aK == 45)
	aL = Z + ab
	ac = int32(*(*int8)(unsafe.Add(a, uint32(aL))))
	if base.B2i32(ac == 48)&base.B2i32(2 <= uint32(I)) != 0 {
		f = j
		goto b
	}
	aM = I - ab
	if 10 < aM {
		f = j
		goto b
	}
	if base.B2i32(aM == 10)&base.B2i32(51 <= ac) != 0 {
		f = j
		goto b
	}
	ad = ac - 48
	*(*int32)(unsafe.Add(a, uint32(aa))) = ad
	if aK == 45 {
		goto A
	}
	aN = 1
B:
	if I != aN {
		goto C
	}
	J = ad
D:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bE == 45 {
		goto E
	}
	if J < 0 {
		f = j
		goto b
	}
F:
	f = 1
b:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = bF
	k = f ^ 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	if o != 0 {
		goto G
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		goto H
	}
	ai = 1
	aj = int32(*(*int8)(unsafe.Add(a, uint32(x)+16)))
	if 57 < aj {
		y = w
		z = ai
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if aj <= 47 {
		goto I
	}
J:
	ak = x + 16
	al = b + 28
	n = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	am = base.B2i32(aZ == 45)
	a0 = ak + am
	an = int32(*(*int8)(unsafe.Add(a, uint32(a0))))
	if base.B2i32(an == 48)&base.B2i32(2 <= uint32(P)) != 0 {
		g = n
		goto c
	}
	a1 = P - am
	if 10 < a1 {
		g = n
		goto c
	}
	if base.B2i32(a1 == 10)&base.B2i32(51 <= an) != 0 {
		g = n
		goto c
	}
	ao = an - 48
	*(*int32)(unsafe.Add(a, uint32(al))) = ao
	if aZ == 45 {
		goto K
	}
	a2 = 1
L:
	if P != a2 {
		goto M
	}
	Q = ao
N:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bV == 45 {
		goto O
	}
	if Q < 0 {
		g = n
		goto c
	}
P:
	g = 1
c:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = bW
	z = g ^ 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bX = Fn11256(m, F)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bX
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if a8 == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = b0
	a9 = a8
Q:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	switch b1 {
	case 0:
		goto h
	default:
		h = A
	case 10:
		goto R
	}
S:
	if D != 0 {
		goto T
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bb = Fn7212(m, h, b5, b6, k, b+32, b - -64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if bb == 0 {
		goto h
	}
	B = bb
l:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ar = Fn7212(m, h, b8, b9, z, b+16, b)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != 0 {
		goto U
	}
	cf = Fn11300(m, bc, B)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
h:
	bd = a9 - 1
	if bd != 0 {
		A = A + (bZ<<1&8 ^ 24)
		a9 = bd
		goto Q
	}
	goto d
j:
	o = 0
	goto e
r:
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bp
	goto j
n:
	Fn9524(m, 2, 3)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		R = i
		S = i
		T = 1
		U = 0
		goto k
	}
a:
	return
o:
	R = l0 + 48
	S = 1
	T = at
	U = 6
	goto k
p:
	switch au - 1 {
	case 0:
		goto V
	default:
	case 3:
		goto W
	}
	aw = 2
	bi = Fn9555(m, C, b+60, b+56, aw)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto q
	}
	aB = C
	aC = aw
	goto u
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	D = 1
	goto i
W:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	D = av
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	o = ax
	goto e
t:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bl
	o = az
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto d
w:
	aD = Fn11256(m, F)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aD
	Fn11262(m, aD)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aE != 0 {
		goto X
	}
	H = G
	aJ = G
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bB + (H - aJ)
	goto d
X:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = aE
	p = bu
	q = bt + G<<4
	V = G
Z:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	switch bv {
	case 0:
		aH = q
		W = V
		goto aa
	default:
		r = p
	case 10:
		goto ab
	}
ac:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if bx != 0 {
		goto ad
	}
ae:
	ch = *(*int64)(unsafe.Add(a, uint32(r)))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(q))) = ch
	aH = q + 16
	W = V + 1
aa:
	aI = aF - 1
	if aI != 0 {
		aF = aI
		p = p + (bs<<1&8 ^ 24)
		q = aH
		V = W
		goto Z
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	H = W
	aJ = bA
	goto Y
ab:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	r = bw + 8
	goto ac
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	by = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = by + 1
	goto ae
x:
	u = s
	k = 0
	goto f
y:
	if Y != 45 {
		u = s
		k = X
		goto f
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if uint32((bC-58)&255) < 246 {
		u = s
		k = X
		goto f
	}
	goto z
A:
	aN = 2
	goto B
C:
	aO = ab ^ -1 + I
	aP = ad
	ae = aL + 1
af:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aQ = (bD - 48) & 255
	if 9 < uint32(aQ) {
		f = j
		goto b
	}
	af = aP*10 + aQ
	*(*int32)(unsafe.Add(a, uint32(aa))) = af
	aR = 1
	aS = aO - aR
	if aS != 0 {
		aO = aS
		aP = af
		ae = ae + aR
		goto af
	}
	J = af
	goto D
E:
	if J-1 < 0 {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0 - J
	goto F
G:
	aT = Fn11256(m, F)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	Fn11262(m, aT)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aU != 0 {
		goto ag
	}
	O = K
	aY = K
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	bS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bS + (O - aY)
	goto d
ag:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = bK
	L = K
	l = bJ + K<<4
	aV = aU
ai:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(v+8))))
	switch bL {
	case 0:
		N = L
		ah = l
		goto m
	default:
		aW = v
	case 10:
		goto aj
	}
ak:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag = Fn7212(m, aW, bN, bO, k, b+32, b - -64)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if ag == 0 {
		N = L
		ah = l
		goto m
	}
	ci = *(*int64)(unsafe.Add(a, uint32(ag)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l))) = ci
	N = L + 1
	ah = l + 16
m:
	aX = aV - 1
	if aX != 0 {
		v = v + (bI<<1&8 ^ 24)
		L = N
		l = ah
		aV = aX
		goto ai
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	O = N
	aY = bR
	goto ah
aj:
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	aW = bM + 8
	goto ak
H:
	y = w
	z = 0
	goto g
I:
	if aj != 45 {
		y = w
		z = ai
		goto g
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if uint32((bT-58)&255) < 246 {
		y = w
		z = ai
		goto g
	}
	goto J
K:
	a2 = 2
	goto L
M:
	a3 = am ^ -1 + P
	a4 = ao
	ap = a0 + 1
al:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	a5 = (bU - 48) & 255
	if 9 < uint32(a5) {
		g = n
		goto c
	}
	aq = a4*10 + a5
	*(*int32)(unsafe.Add(a, uint32(al))) = aq
	a6 = 1
	a7 = a3 - a6
	if a7 != 0 {
		a3 = a7
		a4 = aq
		ap = ap + a6
		goto al
	}
	Q = aq
	goto N
O:
	if Q-1 < 0 {
		g = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = 0 - Q
	goto P
R:
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	h = b2 + 8
	goto S
T:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if b3 == 0 {
		B = h
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = b4 + 1
	B = h
	goto l
U:
	cb = Fn9594(m, bc, ar, B)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn11796(m, B)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn11796(m, ar)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn7405(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, aQ, b, aR, aS, H, aT, u, aU, ab, ac, aV, ad, aW, v, ae int32
	var af, aX, I, w, J, aY, aZ, ag, a0, a1, K, L, N, ah, ai, aj int32
	var ak, O, P, Q, R, a2, o, h, a3, a4, a5, al, a6, am, a7, a8 int32
	var a9, ba, bb, an, ao, bc, f, p, S, q, ap, T, x, bd, be, aq int32
	var ar, as, U, i, V, j, W, bf, bg, X, at, au, av, y, z, bh int32
	var bi, bj, aw, bk, bl, k, ax, e, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, ay, bw, bx, by, bz, g, bA, bB, bC, Y, az, bD, bE, aA int32
	var aB, A, bF, bG, aC, bH, B, C, bI, aD, bJ, bK, r, D, aE, aF int32
	var aG, bL, bM, d, E, Z, bN, bO, aH, s, bP, bQ, aI, bR, l, aJ int32
	var bS, F, bT, bU, aK, bV, aL, bW, bX, bY, aM, bZ, G, b0, b1, aN int32
	var b2, t, b3, aO, b4, aP, b5, b6, c, b7, b8, b9, aa int32
	_, _ = bt, by
	n = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(aR)
	aS = int32(*(*uint16)(unsafe.Add(a, _consts[35])))
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(aS)
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(H-5) <= 4294967292 {
		goto p
	}
	u = l0 + 48
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aU != 6 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if ad != 0 {
		v = ad
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, 12))
	I = 0
	w = aW
r:
	if H == 2 {
		o = 0
		goto e
	}
	J = l0 + 80
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aY == 4 {
		goto s
	}
	ag = 3
	a0 = Fn9548(m, J, b+76, ag)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto j
	}
	K = J
	L = 0
	N = ag
k:
	O = K
	P = L
	Q = 9
	R = N
l:
	Fn9525(m, Q, R, 0, P, O)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
c:
	m.G0 = b + 80
	return
e:
	h = l0 - -64
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a3 == 9 {
		goto t
	}
	am = n
u:
	Fn9208(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if o != 0 {
		goto v
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if bb&16 != 0 {
		f = 0
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[36]))
	if an != 0 {
		f = an
		goto g
	}
	ao = Fn9266(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = ao
	f = ao
g:
	p = I + 16
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S&8 != 0 {
		k = 97
		goto d
	}
	if S&2 == 0 {
		goto w
	}
	q = 99
	if uint32(w) < 3 {
		k = q
		goto d
	}
	if w < 3 {
		k = q
		goto d
	}
	ap = w + p - 3
	T = p
x:
	x = Fn27941(m, T, 58, ap+1-T)
	a = m.M
	if x == 0 {
		k = q
		goto d
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if bd == 47 {
		goto y
	}
z:
	aq = x + 1
	if uint32(aq) <= uint32(ap) {
		T = aq
		goto x
	}
	k = q
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(k)
w:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(ax)
	e = Fn9264(m, p, b+72, S&1|8, ax, f)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if e == 0 {
		goto A
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if bo&2 == 0 {
		goto m
	}
	bp = Fn9238(m, e, 6, 0, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto B
	}
C:
	bt = Fn9230(m, e, 3)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn9209(m, f)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ay = 0
	Fn8924(m, ay, 2, 8700483, ay)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
D:
	o = 0
	goto e
p:
	Fn9524(m, 2, 4)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		O = n
		P = n
		Q = 1
		R = n
		goto l
	}
a:
	return
j:
	ah = 4
	if H != ah {
		o = 0
		goto e
	}
	ai = 9
	aj = l0 + 96
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ak == ai {
		o = aj
		goto e
	}
	if ak == 1 {
		goto D
	}
	O = aj
	P = 15
	Q = ai
	R = ah
	goto l
i:
	ae = 16
	af = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aX = Fn27955(m, v+ae)
	a = m.M
	if af == aX {
		I = v
		w = af
		goto r
	}
	K = u
	L = ae
	N = 1
	goto k
q:
	ab = 1
	ac = Fn9542(m, u, ab)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ac != 0 {
		v = ac
		goto i
	}
	K = u
	L = 16
	N = ab
	goto k
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	goto j
t:
	a4 = *(*int32)(unsafe.Add(a, _consts[37]))
	a5 = *(*int32)(unsafe.Add(a, _consts[38]))
	al = Fn11504(m, h, 8701267, a4, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if al == 0 {
		goto c
	}
	am = al
	goto u
v:
	a8 = *(*int32)(unsafe.Add(a, _consts[39]))
	a9 = Fn11503(m, o, 8435288, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	f = a9
	goto g
E:
	ar = 9214072
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if as != 0 {
		goto F
	}
	av = ar
G:
	y = av
	z = 0
h:
	bh = Fn27806(m, z)
	a = m.M
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bj = Fn27806(m, bi)
	a = m.M
	if bh-bj == 0 {
		k = q
		goto d
	}
	aw = 0
	Fn8924(m, aw, 2, 8547643, aw)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn9209(m, f)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
y:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if be == 47 {
		goto E
	}
	goto z
F:
	U = I + 17
	i = ar
	V = 6
	j = as
H:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if W == 0 {
		y = i
		z = j
		goto h
	}
	if V == 0 {
		y = i
		z = j
		goto h
	}
	if j != W {
		goto I
	}
J:
	X = 1
	at = i + X
	au = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if au != 0 {
		U = U + X
		i = at
		V = V - X
		j = au
		goto H
	}
	av = at
	goto G
I:
	bf = Fn27806(m, j)
	a = m.M
	bg = Fn27806(m, W)
	a = m.M
	if bf != bg {
		y = i
		z = j
		goto h
	}
	goto J
A:
	Fn9209(m, f)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
m:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if bx == 99 {
		goto K
	}
L:
	g = -1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	switch bA - 1 {
	case 0, 1, 2, 3, 4:
		goto M
	case 5:
		goto n
	case 6:
		goto N
	case 7:
		goto O
	case 8:
		goto P
	default:
		c = g
	}
b:
	b7 = Fn9230(m, e, 3)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn9209(m, f)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aa = 0
	if base.B2i32(b7 == aa)&base.B2i32(aa <= c) == aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto c
B:
	br = Fn9238(m, e, 6, 2, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto m
	}
	goto C
K:
	by = Fn9250(m, e, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto L
O:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if bW == 0 {
		c = g
		goto b
	}
	bX = Fn11560(m, aL, b+56, 6)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		c = g
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	G = Fn9240(m, e, aM+16, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if G == -1 {
		t = g
		goto o
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if aN == G {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	Fn8924(m, 0, 2, 8874327, b+48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	t = g
o:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if b3 == 0 {
		c = t
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	b4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		c = t
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9438(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	c = t
	goto b
N:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if bI == B {
		c = B
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if aD == 0 {
		c = B
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(C)+16))
	r = bK
	D = B
	aE = aD
S:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if aF != 6 {
		goto T
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	d = 0
	E = bM
U:
	Z = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if Z != 0 {
		goto V
	}
	s = D
W:
	if d == 0 {
		l = s
		goto f
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bP&64 != 0 {
		l = s
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = bQ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		l = s
		goto f
	}
	Fn9438(m, d)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	l = s
f:
	aJ = aE - 1
	if aJ != 0 {
		r = r + (bJ<<1&8 ^ 24)
		D = l
		aE = aJ
		goto S
	}
	c = l
	goto b
n:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if aB == 0 {
		goto X
	}
	A = Fn9240(m, e, aA+16, aB)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if A == -1 {
		c = g
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	if aC == A {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	Fn8924(m, 0, 2, 8874327, b+16)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	c = g
	goto b
M:
	Fn11638(m, h)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto n
P:
	bB = Fn9253(m, am, e, -1, b+56)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		c = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 <= Y {
		goto Z
	}
	az = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Fn8924(m, 0, 2, 8541336, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c = az
	goto b
Z:
	c = Y
	goto b
X:
	c = 0
	goto b
Y:
	c = A
	goto b
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn8924(m, 0, 2, 8565383, b+32)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	F = -1
	if d == 0 {
		c = F
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bT&64 != 0 {
		c = F
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = bU - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		c = F
		goto b
	}
	Fn9438(m, d)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	c = F
	goto b
T:
	if aF == 0 {
		l = D
		goto f
	}
	aG = Fn11646(m, r)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	d = aG
	E = aG
	goto U
V:
	bN = Fn9240(m, e, E+16, Z)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bN != aH {
		goto aa
	}
	s = D + Z
	goto W
R:
	t = G
	goto o
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn7718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, a7, d, A, ai, a8, L, a9, aj, ba, bb, N, ak, al, O, bc int32
	var bd, am, be, bf, P, an, ao, ap, aq, bg, ar, as, Q, bh, q, R int32
	var at, S, au, av, aw, ax, bi, ay, az, T, bj, l, B, aA, aB, aC int32
	var aD, e, j, f, k, U, bk, bl, bm, aE, bn, bo, aF, bp, V, aG int32
	var bq, br, aH, g, bs, b, bt, aI, n, c, bu, bv, W, bw, aJ, bx int32
	var C, by, X, Y, r, aK, Z, bz, aa, ab, aL, D, h, bA, aM, aN int32
	var aO, aP, bB, E, s, aQ, aR, t, aS, ac, aT, aU, F, ad, ae, u int32
	var v, aV, w, af, ag, bC, G, x, bD, ah, o, y, aW, bE, bF, bG int32
	var aX, bH, p, bI, aY, bJ, bK, aZ, a0, a1, H, I, J, K, bL int32
	var i, a2, a3, a4 float64
	var a5, a6 int64
	_ = bz
	z = 0
	a7 = m.G0
	d = a7 - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A-5) <= 4294967291 {
		goto r
	}
	L = l0 + 48
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a9&254 == 4 {
		goto s
	}
	aj = 1
	ba = Fn9552(m, L, d+12, aj)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto j
	}
	H = 9
	I = L
	J = 22
	K = aj
d:
	Fn9525(m, H, K, 0, J, I)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
e:
	m.G0 = d + 16
	return
r:
	ai = 1
	Fn9524(m, ai, 4)
	a = m.M
	a8 = m.ExcPending
	if a8 == 0 {
		H = ai
		I = z
		J = z
		K = z
		goto d
	}
a:
	return
j:
	N = 1
	ak = 9225967
	al = 9225378
	if A == N {
		goto t
	}
	O = l0 - -64
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bc == 4 {
		goto u
	}
	am = 2
	be = Fn9548(m, O, d+8, am)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto k
	}
	H = 9
	I = O
	J = 0
	K = am
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	goto j
l:
	H = 9
	I = a0
	J = 5
	K = a1
	goto d
f:
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if bk == 4 {
		goto v
	}
	i = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.F64_ge(base.F64_abs(i), float64(4.503599627370496e+15)) == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if base.F64_gt(i, float64(2.147483647e+09)) != 0 {
		g = V
		goto g
	}
	if base.F64_lt(i, float64(-2.147483648e+09)) != 0 {
		g = V
		goto g
	}
	aG = Fn7717(m, base.I32_trunc_sat_f64_s(i), V, j, f, k, e)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aG
	br = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if br&64 != 0 {
		goto x
	}
	aH = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aH
	goto e
t:
	e = 1
	j = al
	f = N
	k = ak
	goto f
k:
	if uint32(A) < 3 {
		e = 1
		j = al
		f = N
		k = ak
		goto f
	}
	P = l0 + 80
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if an != 6 {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if ar != 0 {
		Q = ar
		goto m
	}
	as = 0
	q = as
	R = as
n:
	if A != 4 {
		goto A
	}
	S = l0 + 96
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if au != 6 {
		goto B
	}
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if ay != 0 {
		T = ay
		goto o
	}
	az = 0
	l = az
	B = az
h:
	if l != 0 {
		goto C
	}
	aA = 1
D:
	if q != 0 {
		goto E
	}
	aB = 1
F:
	if l != 0 {
		goto G
	}
	aC = 9225967
H:
	if q != 0 {
		goto I
	}
	aD = 9225378
J:
	e = aA
	j = aD
	f = aB
	k = aC
	goto f
u:
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bd
	goto k
m:
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = Q + 16
	R = bh
	goto n
z:
	ao = 0
	if an == 1 {
		q = ao
		R = ao
		goto n
	}
	ap = 3
	aq = Fn9542(m, P, ap)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if aq != 0 {
		Q = aq
		goto m
	}
	a0 = P
	a1 = ap
	goto l
A:
	at = 0
	l = at
	B = at
	goto h
o:
	bj = *(*int32)(unsafe.Add(a, uint32(T)+12))
	l = T + 16
	B = bj
	goto h
B:
	av = 0
	if au == 1 {
		l = av
		B = av
		goto h
	}
	aw = 4
	ax = Fn9542(m, S, aw)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if ax == 0 {
		a0 = S
		a1 = aw
		goto l
	}
	T = ax
	goto o
C:
	aA = B
	goto D
E:
	aB = R
	goto F
G:
	aC = l
	goto H
I:
	aD = q
	goto J
v:
	bl = *(*int32)(unsafe.Add(a, uint32(U)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = Fn7717(m, bl, bm, j, f, k, e)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE
	bo = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if bo&64 != 0 {
		goto K
	}
	aF = 262
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aF
	goto e
K:
	aF = 6
	goto L
g:
	bs = m.G0
	b = bs - 48
	m.G0 = b
	if base.F64_lt(i, float64(0)) != 0 {
		goto M
	}
	a2 = i
N:
	a3 = Fn7673(m, a2, g, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = a3
	aI = 0
	if aI < g {
		goto O
	}
	n = aI
P:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	c = Fn11845(m, 0, 9100457, b+32)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if c == 0 {
		p = 0
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if 9 < uint32((bv-48)&255) {
		goto Q
	}
	if g <= 0 {
		goto p
	}
	W = c + 16
	bw = Fn27950(m, W, 9225875)
	a = m.M
	aJ = bw + W
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bx != 0 {
		goto R
	}
	C = 0
S:
	if C == 0 {
		goto p
	}
	X = C
	Y = 0
	r = C - W
T:
	if k != 0 {
		goto U
	}
	Z = r
V:
	bz = base.B2i32(g <= 0)
	if g <= 0 {
		ab = Z
		goto q
	}
	aa = Z + n
	if j == 0 {
		ab = aa
		goto q
	}
	a6 = base.I64_extend_i32_u(aa) + base.I64_extend_i32_u(f)
	if 4294967296 <= uint64(a6) {
		goto W
	}
	ab = base.I32_wrap_i64(a6)
q:
	a4 = float64(0)
	aL = base.F64_ne(a3, a4) & base.F64_lt(i, a4)
	D = ab + aL
	h = Fn9485(m, D&-8+24)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	aN = h + D
	*(*uint8)(unsafe.Add(a, uint32(aN)+16)) = uint8(aM)
	aO = 15
	aP = aN + aO
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = bB + aO
	if g <= 0 {
		u = E
		v = aP
		goto i
	}
	s = E + c - X
	aQ = n - s
	if uint32(aQ) <= uint32(n) {
		goto X
	}
	aR = 0
Y:
	if Y != 0 {
		goto Z
	}
	t = aR
aa:
	if t != 0 {
		goto ab
	}
	ac = aP
ac:
	if Y == 0 {
		goto ad
	}
	F = E
	ad = ac
ae:
	if j == 0 {
		u = F
		v = ad
		goto i
	}
	ae = ad - f
	if f == 0 {
		u = F
		v = ae
		goto i
	}
	base.MemoryCopy(m, ae+1, j, f)
	u = F
	v = ae
i:
	if 16 <= u {
		goto af
	}
	aW = v
ag:
	if aL != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bF&64 != 0 {
		p = h
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = bG - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		p = h
		goto b
	}
	Fn9438(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	p = h
b:
	m.G0 = b + 48
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	bK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bK&64 != 0 {
		goto aj
	}
	aZ = 262
ak:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aZ
	goto e
w:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = bp
	goto g
x:
	aH = 6
	goto y
M:
	a2 = base.F64_neg(i)
	goto N
O:
	n = g
	goto P
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = 8751823
	Fn11865(m, aY, 9228153, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8751823
	Fn11865(m, 1, 9228153, b+16)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	p = c
	goto b
p:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = 0
	Y = 1
	r = by
	goto T
R:
	C = aJ
	goto S
U:
	aK = base.I32_div_u_s(r-1, int32(3))
	a5 = base.I64_extend_i32_u(r) + base.I64_extend_i32_u(aK)*base.I64_extend_i32_u(e)
	if 4294967296 <= uint64(a5) {
		goto al
	}
	Z = base.I32_wrap_i64(a5)
	goto V
X:
	aR = aQ
	goto Y
Z:
	t = n
	goto aa
ab:
	aS = D - t + h
	if t != 0 {
		goto am
	}
an:
	ac = aS + 15
	goto ac
am:
	base.MemoryFill(m, aS+16, int32(48), t)
	goto an
ad:
	aT = ac - s
	if s != 0 {
		goto ao
	}
ap:
	F = E + (s ^ -1)
	ad = aT
	goto ae
ao:
	aU = 1
	base.MemoryCopy(m, aT+aU, X+aU, s)
	goto ap
af:
	aV = 0
	w = u
	af = v
	ag = aV
aq:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c+w))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bC)
	G = af - 1
	if k == 0 {
		o = G
		y = ag
		goto c
	}
	x = ag + 1
	bD = base.I32_rem_s(x, int32(3))
	if w == 16 {
		o = G
		y = x
		goto c
	}
	if bD != 0 {
		o = G
		y = x
		goto c
	}
	ah = G + (aV - e)
	if e == 0 {
		o = ah
		y = x
		goto c
	}
	base.MemoryCopy(m, ah+1, k, e)
	o = ah
	y = x
c:
	if 16 < uint32(w) {
		w = w - 1
		af = o
		ag = y
		goto aq
	}
	aW = o
	goto ag
ah:
	bE = 45
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(bE)
	goto ai
aj:
	aZ = 6
	goto ak
}
func Fn7914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, a5, n, ak, al, a6, S, a7, a8, am, an, a9, z, g, T, ba int32
	var bb, ao, bc, bd, ap, aq, ar, as, at, au, av, be, bf, e, bg, aw int32
	var bh, U, bi, ax, ay, A, V, W, o, az, h, X, Y, aA, aB, aC int32
	var aD, Z, aE, t, u, v, bj, aF, i, aG, aH, aI, aa, B, bk, aJ int32
	var ab, aK, j, C, aL, p, bl, aM, ac, D, E, F, aN, d, ad, aO int32
	var w, G, H, I, J, x, bm, ae, aP, q, f, r, k, aQ, af, K int32
	var bn, ag, L, bo, aR, aS, l, c, N, bp, aT, aU, aV, b, aW, aX int32
	var bq, br, y, bs, aY, O, ah, ai, bt, aZ, a0, a1, aj, P, Q, a2 int32
	var a3, a4, R, bu, bv int32
	_ = br
	s = 0
	a5 = m.G0
	n = a5 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ak-3) <= 4294967293 {
		goto s
	}
	S = l0 + 48
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a7 == 6 {
		goto t
	}
	am = 1
	an = Fn9542(m, S, am)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if an != 0 {
		z = an
		goto h
	}
	ap = S
	aq = am
	ar = 4
u:
	as = 9
	at = ap
	au = aq
	av = ar
v:
	Fn9525(m, as, au, 0, av, at)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
i:
	m.G0 = n + 16
	return
e:
	if g == 0 {
		goto w
	}
	e = Fn9485(m, g+1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	aw = e + g
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(bh)
	U = z + 16
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if uint32((bi+32)&255) < 27 {
		goto x
	}
	ax = 1
y:
	ay = 1
	A = g - ay
	V = 0
	W = U
	o = aw - ay
	az = ax
	h = s
z:
	if az != 2 {
		goto A
	}
	j = V
	C = W
B:
	aL = C + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if uint32((p+32)&255) < 27 {
		goto f
	}
	if p == 9 {
		goto f
	}
	if p == 32 {
		goto f
	}
	if uint32(p-33) <= 93 {
		goto C
	}
	aM = 0
D:
	if base.B2i32(aM == 0)&base.B2i32(p != 10) != 0 {
		goto j
	}
	if uint32(j) < uint32(A) {
		goto k
	}
j:
	ac = 1
	D = j + ac
	if uint32(D) < uint32(h+ac) {
		goto E
	}
	E = o
	F = h + 16
F:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(F+z))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aN)
	switch aN - 40 {
	case 0:
		d = 41
		goto a
	case 1:
		goto G
	default:
	case 7:
		goto H
	case 20:
		goto I
	case 22:
		goto J
	case 51:
		goto K
	case 52:
		goto L
	case 53:
		goto M
	case 83:
		goto N
	case 85:
		goto O
	}
P:
	ad = 1
	aO = E - ad
	if uint32(F-14) <= uint32(D) {
		E = aO
		F = F + ad
		goto F
	}
	w = j
	G = C
	H = aO
	I = ad
	J = D
g:
	if uint32(w) < uint32(A) {
		V = w
		W = G
		o = H
		az = I
		h = J
		goto z
	}
	x = Fn9485(m, g&-8+24)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	ae = x + 16
	aP = g
Q:
	q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	f = aP - 1
	r = 0
	k = f
R:
	if q != 0 {
		goto S
	}
	if k != 0 {
		goto l
	}
	l = r
	c = 0
c:
	if q < 0 {
		b = c
		goto d
	}
	if l != q {
		b = c
		goto d
	}
	if l == 0 {
		b = c
		goto d
	}
	N = 0
T:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N+(c+e)))))
	aT = bp - 9
	if int32(1)<<(uint(aT)%32)&8388627 != 0 {
		goto U
	}
	aU = 0
V:
	if aU == 0 {
		goto W
	}
	b = N + c
d:
	aW = b + e
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if base.B2i32(aX != 32)&base.B2i32(aX != 9) == 0 {
		goto X
	}
Y:
	br = base.B2i32(uint32(f) < uint32(b))
	if uint32(f) < uint32(b) {
		O = b
		goto m
	}
	y = b
Z:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(y+e))))
	switch bs - 10 {
	case 0, 3:
		goto aa
	default:
	}
	O = y
m:
	if uint32(O) <= uint32(f) {
		goto ab
	}
	aj = ae
ac:
	if uint32(f) < uint32(b) {
		R = aj
		goto n
	}
	P = aj
	Q = b
ad:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+e))))
	switch a2 - 10 {
	case 0, 3:
		goto ae
	default:
		R = P
	}
n:
	if b != 0 {
		ae = R
		aP = b
		goto Q
	}
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bu)
	Fn9438(m, e)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto i
s:
	al = 1
	Fn9524(m, al, 2)
	a = m.M
	a6 = m.ExcPending
	if a6 == 0 {
		as = al
		at = s
		au = s
		av = s
		goto v
	}
b:
	return
h:
	g = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ak == 1 {
		goto e
	}
	T = l0 - -64
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ba == 4 {
		goto af
	}
	ao = 2
	bc = Fn9548(m, T, n+12, ao)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc != 0 {
		goto e
	}
	ap = T
	aq = ao
	ar = 0
	goto u
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	z = a8
	goto h
af:
	bb = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bb
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bf = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bf
	goto i
x:
	ax = 2
	goto y
A:
	X = V
	Y = W + 1
ag:
	aA = 1
	aB = Y + aA
	aC = X + aA
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aD == 10 {
		goto o
	}
	if 228 < uint32((aD+5)&255) {
		goto o
	}
	if uint32(X) < uint32(A) {
		X = aC
		Y = aB
		goto ag
	}
o:
	Z = aC - 1
	if uint32(h) < uint32(Z) {
		goto ah
	}
	aE = Z
ai:
	t = Z
	u = aB - 2
aj:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if v == 9 {
		goto p
	}
	if v == 32 {
		goto p
	}
	if uint32(v-33) <= 93 {
		goto ak
	}
	aF = 0
al:
	if aF == 0 {
		i = t
		goto q
	}
	switch v - 45 {
	case 0, 2:
		i = t
		goto q
	default:
	}
p:
	if uint32(h) < uint32(t) {
		goto am
	}
	i = aE
q:
	aG = 2
	aH = 1
	aI = h + aH
	aa = i + aH
	if uint32(aa) < uint32(aI) {
		w = i
		G = u
		H = o
		I = aG
		J = aa
		goto g
	}
	B = 0
an:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(B+(i+U)))))
	*(*uint8)(unsafe.Add(a, uint32(o+B))) = uint8(bk)
	aJ = 1
	ab = B - aJ
	if uint32(aI) <= uint32(i+ab+aJ) {
		B = ab
		goto an
	}
	w = i
	G = u
	H = o + ab
	I = aG
	J = aa
	goto g
ah:
	aE = h
	goto ai
am:
	aK = 1
	t = t - aK
	u = u - aK
	goto aj
ak:
	bj = Fn27796(m, v)
	a = m.M
	aF = base.B2i32(bj == 0)
	goto al
k:
	j = j + 1
	C = aL
	goto B
f:
	if uint32(A) <= uint32(j) {
		goto j
	}
	goto k
C:
	bl = Fn27796(m, p)
	a = m.M
	aM = base.B2i32(bl == 0)
	goto D
E:
	w = j
	G = C
	H = o
	I = ac
	J = D
	goto g
a:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(d)
	goto P
H:
	d = 92
	goto a
L:
	d = 47
	goto a
J:
	d = 60
	goto a
I:
	d = 62
	goto a
O:
	d = 123
	goto a
N:
	d = 125
	goto a
M:
	d = 91
	goto a
K:
	d = 93
	goto a
G:
	d = 40
	goto a
ao:
	if K == 0 {
		goto ap
	}
	ag = af
	L = K
aq:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(L+e-1))))
	switch bo - 10 {
	case 0, 3:
		goto ar
	default:
		l = ag
		c = L
		goto c
	}
l:
	aQ = 1
	af = r + aQ
	K = k - aQ
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(K+e))))
	switch bn - 10 {
	case 0, 3:
		goto ao
	default:
		r = af
		k = K
		goto R
	}
S:
	if q <= 0 {
		b = k
		goto d
	}
	if q <= r {
		l = r
		c = k
		goto c
	}
	if k == 0 {
		l = r
		c = k
		goto c
	}
	goto l
ap:
	l = af
	c = 0
	goto c
as:
	l = f
	c = 0
	goto c
ar:
	aR = 1
	aS = L - aR
	if aS != 0 {
		ag = ag + aR
		L = aS
		goto aq
	}
	goto as
U:
	aU = base.B2i32(uint32(aT) <= 23)
	goto V
W:
	aV = N + 1
	if q != aV {
		N = aV
		goto T
	}
	b = c
	goto d
X:
	bq = 10
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(bq)
	goto Y
aa:
	aY = y + 1
	if uint32(y) < uint32(f) {
		y = aY
		goto Z
	}
	O = aY
	goto m
ab:
	ah = ae
	ai = O
at:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ai+e))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bt)
	aZ = 1
	a0 = ah + aZ
	a1 = ai + aZ
	if uint32(a1) <= uint32(f) {
		ah = a0
		ai = a1
		goto at
	}
	aj = a0
	goto ac
r:
	R = a4
	goto n
ae:
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(a2)
	a3 = 1
	a4 = P + a3
	if uint32(Q) < uint32(f) {
		P = a4
		Q = Q + a3
		goto ad
	}
	goto r
	goto r
}
func Fn8209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cj, b, ck, X, cl, G, c, t, aK, H, aL, aM, h, cm, cn, aN int32
	var co, aO, cp, am, aP, Y, cq, cr, aQ, aR, aS, an, aT, cs, u, I int32
	var v, aU, J, aV, aW, i, ct, cu, aX, cv, aY, cw, ao, aZ, Z, cx int32
	var cy, a0, a1, a2, ap, a3, cz, o, a4, K, w, a5, L, a6, a7, j int32
	var cA, cB, a8, cC, a9, cD, aq, ba, aa, cE, cF, bb, bc, bd, ar, be int32
	var cG, p, N, x, bf, O, bg, bh, k, cH, cI, bi, cJ, bj, cK, as int32
	var bk, ab, cL, cM, bl, bm, bn, at, bo, cN, cO, cP, l, cQ, cR, cS int32
	var bp, cT, au, cU, d, q, cV, cW, cX, P, cY, cZ, y, c0, bq, br int32
	var bs, bt, c1, c2, c3, z, bu, c4, c5, c6, bv, c7, c8, c9, da, av int32
	var db, aw, dc, ax, dd, de, df, bw, ac, dg, A, dh, di, dj, bx, dk int32
	var ad, e, r, dl, dm, dn, Q, do, dp, B, dq, by, bz, bA, bB, dr int32
	var ds, R, dt, du, dv, dw, bC, bD, n, dx, dy, dz, bE, dA, dB, dC int32
	var f, g, dD, dE, dF, S, dG, dH, T, dI, bF, bG, bH, bI, dJ, dK int32
	var dL, U, dM, bJ, dN, V, W, dO, bK, bL, dP, s int32
	var bM, C, ay, dQ, bN, az, bO, bP, bQ, ae, bR, bS, bT, af, aA, bU int64
	var dR, dS, D, aB, dT, bV, aC, bW, bX, bY, ag, bZ, b0, b1, ah, aD int64
	var b2, dU, dV, E, aE, dW, b3, aF, b4, b5, b6, ai, b7, b8, b9, aj int64
	var aG, ca, dX, dY, F, aH, dZ, cb, aI, cc, cd, ce, ak, cf, cg, ch int64
	var al, aJ, ci, d0, d1 int64
	_, _, _, _, _, _ = cO, c4, c9, dd, du, dw
	cj = m.G0
	b = cj - 16
	m.G0 = b
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch ck {
	case 0:
		goto x
	default:
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	}
	if l1 == 2 {
		goto B
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = Fn9485(m, V&-8+24)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = V
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(W))) = 94489280513
	bL = W + 16
	if V != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(V+bL))) = uint8(dP)
	s = bK
b:
	m.G0 = b + 16
	return s
e:
	s = 0
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	dt = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = dt
	s = 0
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	bu = 1
	c4 = Fn11736(m, b+8, bu, 0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bv = 16
	c7 = 91
	*(*uint8)(unsafe.Add(a, uint32(c6+bv))) = uint8(c7)
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c8)+12)) = 1
	c9 = Fn3583(m, l0+bv, b+8)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av != 0 {
		goto E
	}
	ax = bu
F:
	dd = Fn11736(m, b+8, ax, 0)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bw = df
	ac = ax
G:
	dg = 93
	*(*uint8)(unsafe.Add(a, uint32(bw+ac+15))) = uint8(dg)
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ac
	dh = *(*int32)(unsafe.Add(a, _consts[4]))
	if dh != 0 {
		goto H
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+A)+16)) = uint8(ad)
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == ad {
		R = ad
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dl) <= uint32(r) {
		goto I
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dm&64 != 0 {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	if dn != 1 {
		goto i
	}
	Q = Fn9490(m, e, 1, r, 24)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = r
	dp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = dp & -513
	R = Q
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	s = ad
	goto b
y:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cl = m.G0
	G = 128
	c = cl - G
	m.G0 = c
	C = base.I64_extend_i32_u(int32(uint32(X) >> 24))
	if C != bM {
		goto J
	}
	co = 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(co)
	an = 1
K:
	aT = c + an
	cs = 46
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cs)
	D = base.I64_extend_i32_u(int32(uint32(X)>>16) & 255)
	u = aT + 1
	I = 127 - an
	if D != 0 {
		goto L
	}
	if I == 0 {
		goto M
	}
	cv = 48
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(cv)
	ap = 1
j:
	a3 = ap + u
	cz = 46
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(cz)
	E = base.I64_extend_i32_u(int32(uint32(X)>>8) & 255)
	o = a3 + 1
	a4 = c + 128
	K = a4 - o
	if E != 0 {
		goto N
	}
	if K == 0 {
		goto O
	}
	cC = 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cC)
	ar = 1
k:
	be = ar + o
	cG = 46
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cG)
	F = base.I64_extend_i32_u(X & 255)
	p = be + 1
	N = a4 - p
	if F != 0 {
		goto P
	}
	if N == 0 {
		goto Q
	}
	cJ = 48
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cJ)
	at = 1
l:
	bo = at + p
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(cN)
	cO = Fn8205(m, c, bo-c, b+8)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	m.G0 = c + 128
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cQ = *(*int32)(unsafe.Add(a, _consts[4]))
	if cQ != 0 {
		goto R
	}
	if l != 0 {
		goto S
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[7]))
	z = c3
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	goto e
m:
	an = aS
	goto K
n:
	if h != t+aN {
		goto T
	}
U:
	aS = h
	goto m
V:
	aO = h - 1
	bR = 10
	bS = base.I64_div_u_s(ae, bR)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ae-bS*bR))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(c+aO))) = uint8(cp)
	am = aO
	bT = bS
	goto n
J:
	t = base.I32_wrap_i64(int64(uint64(C) >> 63))
	aK = t
	ay = C
W:
	H = aK + 1
	dQ = base.I64_div_s(ay, int64(10))
	if 19 <= uint64(ay+9) {
		aK = H
		ay = dQ
		goto W
	}
	bN = C >> 63
	az = C ^ bN - bN
	if uint32(G) < uint32(H) {
		goto X
	}
	h = H
	ae = az
Y:
	if C < 0 {
		goto Z
	}
aa:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(cn)
	if h == t {
		aS = t
		goto m
	}
	aN = 1
	if (h-t)&aN != 0 {
		goto V
	}
	am = h
	bT = ae
	goto n
X:
	if G != H {
		goto ab
	}
	bQ = az
ac:
	h = G
	ae = bQ
	goto Y
ab:
	bO = az
	aL = G
ad:
	bP = base.I64_div_u_s(bO, int64(10))
	aM = aL + 1
	if H != aM {
		bO = bP
		aL = aM
		goto ad
	}
	bQ = bP
	goto ac
Z:
	cm = 45
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cm)
	goto aa
T:
	af = bT
	aP = t - am
	Y = c + am - 2
ae:
	aA = 10
	bU = base.I64_div_u_s(af, aA)
	dR = base.I64_rem_u_s(bU, aA)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dR))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cq)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(af-bU*aA))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(Y+1))) = uint8(cr)
	aQ = 2
	dS = base.I64_div_u_s(af, int64(100))
	aR = aP + aQ
	if aR != 0 {
		af = dS
		aP = aR
		Y = Y - aQ
		goto ae
	}
	goto U
o:
	ap = a2
	goto j
p:
	if i != v+aX {
		goto af
	}
ag:
	a2 = i
	goto o
ah:
	aY = i - 1
	bZ = 10
	b0 = base.I64_div_u_s(ag, bZ)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ag-b0*bZ))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(u+aY))) = uint8(cw)
	ao = aY
	b1 = b0
	goto p
L:
	v = base.I32_wrap_i64(int64(uint64(D) >> 63))
	aU = v
	aB = D
ai:
	J = aU + 1
	dT = base.I64_div_s(aB, int64(10))
	if 19 <= uint64(aB+9) {
		aU = J
		aB = dT
		goto ai
	}
	bV = D >> 63
	aC = D ^ bV - bV
	if uint32(I) < uint32(J) {
		goto aj
	}
	i = J
	ag = aC
ak:
	if D < 0 {
		goto al
	}
am:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(u+i))) = uint8(cu)
	if i == v {
		a2 = v
		goto o
	}
	aX = 1
	if (i-v)&aX != 0 {
		goto ah
	}
	ao = i
	b1 = ag
	goto p
aj:
	if I != J {
		goto an
	}
	bY = aC
ao:
	i = I
	ag = bY
	goto ak
an:
	bW = aC
	aV = I
ap:
	bX = base.I64_div_u_s(bW, int64(10))
	aW = aV + 1
	if J != aW {
		bW = bX
		aV = aW
		goto ap
	}
	bY = bX
	goto ao
al:
	ct = 45
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ct)
	goto am
M:
	ap = 0
	goto j
af:
	ah = b1
	aZ = v - ao
	Z = u + ao - 2
aq:
	aD = 10
	b2 = base.I64_div_u_s(ah, aD)
	dU = base.I64_rem_u_s(b2, aD)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dU))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(cx)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ah-b2*aD))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(Z+1))) = uint8(cy)
	a0 = 2
	dV = base.I64_div_u_s(ah, int64(100))
	a1 = aZ + a0
	if a1 != 0 {
		ah = dV
		aZ = a1
		Z = Z - a0
		goto aq
	}
	goto ag
q:
	ar = bd
	goto k
r:
	if j != w+a8 {
		goto ar
	}
as:
	bd = j
	goto q
at:
	a9 = j - 1
	b7 = 10
	b8 = base.I64_div_u_s(ai, b7)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ai-b8*b7))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(o+a9))) = uint8(cD)
	aq = a9
	b9 = b8
	goto r
N:
	w = base.I32_wrap_i64(int64(uint64(E) >> 63))
	a5 = w
	aE = E
au:
	L = a5 + 1
	dW = base.I64_div_s(aE, int64(10))
	if 19 <= uint64(aE+9) {
		a5 = L
		aE = dW
		goto au
	}
	b3 = E >> 63
	aF = E ^ b3 - b3
	if uint32(K) < uint32(L) {
		goto av
	}
	j = L
	ai = aF
aw:
	if E < 0 {
		goto ax
	}
ay:
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(o+j))) = uint8(cB)
	if j == w {
		bd = w
		goto q
	}
	a8 = 1
	if (j-w)&a8 != 0 {
		goto at
	}
	aq = j
	b9 = ai
	goto r
av:
	if K != L {
		goto az
	}
	b6 = aF
aA:
	j = K
	ai = b6
	goto aw
az:
	b4 = aF
	a6 = K
aB:
	b5 = base.I64_div_u_s(b4, int64(10))
	a7 = a6 + 1
	if L != a7 {
		b4 = b5
		a6 = a7
		goto aB
	}
	b6 = b5
	goto aA
ax:
	cA = 45
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cA)
	goto ay
O:
	ar = 0
	goto k
ar:
	aj = b9
	ba = w - aq
	aa = o + aq - 2
aC:
	aG = 10
	ca = base.I64_div_u_s(aj, aG)
	dX = base.I64_rem_u_s(ca, aG)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(dX))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(cE)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(aj-ca*aG))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(aa+1))) = uint8(cF)
	bb = 2
	dY = base.I64_div_u_s(aj, int64(100))
	bc = ba + bb
	if bc != 0 {
		aj = dY
		ba = bc
		aa = aa - bb
		goto aC
	}
	goto as
s:
	at = bn
	goto l
t:
	if k != x+bi {
		goto aD
	}
aE:
	bn = k
	goto s
aF:
	bj = k - 1
	cf = 10
	cg = base.I64_div_u_s(ak, cf)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ak-cg*cf))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(p+bj))) = uint8(cK)
	as = bj
	ch = cg
	goto t
P:
	x = base.I32_wrap_i64(int64(uint64(F) >> 63))
	bf = x
	aH = F
aG:
	O = bf + 1
	dZ = base.I64_div_s(aH, int64(10))
	if 19 <= uint64(aH+9) {
		bf = O
		aH = dZ
		goto aG
	}
	cb = F >> 63
	aI = F ^ cb - cb
	if uint32(N) < uint32(O) {
		goto aH
	}
	k = O
	ak = aI
aI:
	if F < 0 {
		goto aJ
	}
aK:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(p+k))) = uint8(cI)
	if k == x {
		bn = x
		goto s
	}
	bi = 1
	if (k-x)&bi != 0 {
		goto aF
	}
	as = k
	ch = ak
	goto t
aH:
	if N != O {
		goto aL
	}
	ce = aI
aM:
	k = N
	ak = ce
	goto aI
aL:
	cc = aI
	bg = N
aN:
	cd = base.I64_div_u_s(cc, int64(10))
	bh = bg + 1
	if O != bh {
		cc = cd
		bg = bh
		goto aN
	}
	ce = cd
	goto aM
aJ:
	cH = 45
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cH)
	goto aK
Q:
	at = 0
	goto l
aD:
	al = ch
	bk = x - as
	ab = p + as - 2
aO:
	aJ = 10
	ci = base.I64_div_u_s(al, aJ)
	d0 = base.I64_rem_u_s(ci, aJ)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(d0))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(al-ci*aJ))+uint32(_consts[45]))))
	*(*uint8)(unsafe.Add(a, uint32(ab+1))) = uint8(cM)
	bl = 2
	d1 = base.I64_div_u_s(al, int64(100))
	bm = bk + bl
	if bm != 0 {
		al = d1
		bk = bm
		ab = ab - bl
		goto aO
	}
	goto aE
a:
	return 0
R:
	if l == 0 {
		goto f
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if cR&64 != 0 {
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	bp = cS - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto f
	}
	Fn9438(m, l)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
f:
	s = -1
	goto b
S:
	au = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(l+cU)+16)) = uint8(au)
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == au {
		z = au
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(cV) <= uint32(q) {
		goto aP
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if cW&64 != 0 {
		goto u
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if cX != 1 {
		goto u
	}
	P = Fn9490(m, d, 1, q, 24)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = q
	cZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cZ & -513
	z = P
	goto c
aP:
	z = d
	goto c
u:
	y = Fn9485(m, q&-8+24)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(q) < uint32(bq) {
		goto aQ
	}
	br = bq
aR:
	bs = br + 1
	if bs != 0 {
		goto aS
	}
aT:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if c1&64 != 0 {
		z = y
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c2 - 1
	z = y
	goto c
aQ:
	br = q
	goto aR
aS:
	bt = 16
	base.MemoryCopy(m, y+bt, d+bt, bs)
	goto aT
E:
	db = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = db + 1
	dc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aw) < uint32(dc) {
		bw = av
		ac = aw
		goto G
	}
	ax = aw
	goto F
H:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if di&64 != 0 {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	bx = dj - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = bx
	if bx != 0 {
		goto v
	}
	Fn9438(m, A)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
v:
	s = -1
	goto b
I:
	R = e
	goto d
i:
	B = Fn9485(m, r&-8+24)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(r) < uint32(by) {
		goto aU
	}
	bz = by
aV:
	bA = bz + 1
	if bA != 0 {
		goto aW
	}
aX:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if dr&64 != 0 {
		R = B
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ds - 1
	R = B
	goto d
aU:
	bz = r
	goto aV
aW:
	bB = 16
	base.MemoryCopy(m, B+bB, e+bB, bA)
	goto aX
B:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	du = Fn3581(m, 25632496, l0+12, b+8)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = 25632496
	bC = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = bC
	*(*uint16)(unsafe.Add(a, _consts[41])) = uint16(bC)
	bD = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[43])) = bD
	*(*int32)(unsafe.Add(a, _consts[44])) = bD
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dx = *(*int32)(unsafe.Add(a, _consts[4]))
	if dx != 0 {
		goto aY
	}
	if n != 0 {
		goto aZ
	}
	dL = *(*int32)(unsafe.Add(a, _consts[7]))
	U = dL
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = U
	dM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if dM&64 != 0 {
		goto a0
	}
	bJ = 262
a1:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bJ
	goto e
aY:
	if n == 0 {
		goto h
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if dy&64 != 0 {
		goto h
	}
	dz = *(*int32)(unsafe.Add(a, uint32(n)))
	bE = dz - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto h
	}
	Fn9438(m, n)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
h:
	s = -1
	goto b
aZ:
	dB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(n+dB)+16)) = uint8(dC)
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dD) <= uint32(g) {
		goto a2
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dE&64 != 0 {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if dF != 1 {
		goto w
	}
	S = Fn9490(m, f, 1, g, 24)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = g
	dH = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = dH & -513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	U = S
	goto g
a2:
	U = f
	goto g
w:
	T = Fn9485(m, g&-8+24)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(T))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(g) < uint32(bF) {
		goto a3
	}
	bG = bF
a4:
	bH = bG + 1
	if bH != 0 {
		goto a5
	}
a6:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dJ&64 == 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	U = T
	goto g
a3:
	bG = g
	goto a4
a5:
	bI = 16
	base.MemoryCopy(m, T+bI, f+bI, bH)
	goto a6
a7:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dK - 1
	goto a8
a0:
	bJ = 6
	goto a1
C:
	base.MemoryCopy(m, bL, dN, V)
	goto D
}
func Fn8988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, D, E, F, f, aq, G, ar, k, as, at, H, p, q, I int32
	var r, J, s, t, K, au, av, aw, ax, u, L, N, ay, az, aA, O int32
	var aB, aC, aD, P, Q, aE, d, aF, g, h, aG, R, S, aH, T, l int32
	var U, aI, n, aJ, aK, v, aL, aM, w, V, aN, aO, aP, aQ, aR, aS int32
	var aT, W, X, aU, i, aV, aW, x, aX, y, Y, aY, Z, aZ, e, a0 int32
	var a1, aa, ab, a2, a3, ac, a4, a5, a6, a7, a8, a9, ba, bb, z, ad int32
	var bc, bd, A, be, bf, bg, bh, ae, bi, af, ag, bj, ah, bk, ai, aj int32
	var bl, ak, bm, bn, al, bo, bp, B, C, bq, am, an, br, bs, bt, bu int32
	var bv, ao, ap, j int32
	var o int64
	_ = as
	c = m.G0
	b = c + -64
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if D&8192 != 0 {
		j = 0
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[46]))
	F = *(*int32)(unsafe.Add(a, _consts[47]))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == 0 {
		goto d
	}
	if F == 0 {
		goto d
	}
	if E == 0 {
		goto d
	}
	Fn8979(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	G = 0
	Fn8924(m, 8703817, 1, 8518857, G)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = G
c:
	m.G0 = b - -64
	return j
d:
	if f != 0 {
		goto e
	}
	if F == 0 {
		goto e
	}
	if E == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D | 32768
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto s
	}
	P = f
t:
	if P != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	j = 2
	goto c
a:
	return 0
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q&4096 == 0 {
		goto u
	}
v:
	d = l1 + 4
	*(*int32)(unsafe.Add(a, _consts[46])) = l0
	if Q&1 != 0 {
		goto w
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if z&1 == 0 {
		A = z
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		A = z
		goto g
	}
	Fn9438(m, ad)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = bd
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = A & -2
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bf = m.T0[be].(func(*base.Module, int32, int32) int32)(m, l0+32, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = bh | 4096
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if bi == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	B = ae
	C = 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B | 16384
	ap = C
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	j = ap
	goto c
s:
	as = 25633888
	at = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, _consts[48])) = at | 4
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p-q) <= uint32(k) {
		goto z
	}
	u = k
	L = H
	N = q
A:
	if u != 0 {
		goto B
	}
C:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = az + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = O
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(aB-1) < uint32(O) {
		goto D
	}
E:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = aD
	goto t
z:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I != 0 {
		goto F
	}
	r = 16384
G:
	J = q - p + k
	if J != 0 {
		goto H
	}
	s = 16384
I:
	if uint32(s) < uint32(r) {
		goto J
	}
	t = s
K:
	K = Fn9490(m, H, 1, p, t)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + av
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = ax
	L = K
	N = aw
	goto A
F:
	r = (I + 4095) & -4096
	goto G
H:
	s = (J + 4095) & -4096
	goto I
J:
	t = r
	goto K
B:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, L+N, ay, u)
	goto C
D:
	aC = *(*int32)(unsafe.Add(a, _consts[46]))
	if aC == 0 {
		goto f
	}
	goto E
u:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aE | 1
	goto v
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am | 8192
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if an == 0 {
		goto k
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if br&1 == 0 {
		goto k
	}
	Fn9438(m, an)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
k:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = bv | 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = bt
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	ap = ao
	goto y
h:
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = bq | 4096
	goto j
l:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bl&1 == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == 0 {
		goto m
	}
	Fn9438(m, ak)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
m:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bn&1 == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if al == 0 {
		goto n
	}
	Fn9438(m, al)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
n:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = bp
	C = 2
	goto i
x:
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ae
	goto l
o:
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	j = aj
	goto c
p:
	Fn11796(m, c+-48)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if e == 0 {
		aj = af
		goto o
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = ah
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = bk | 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ai
	if ag == ah {
		goto l
	}
	am = ai
	goto j
q:
	af = 2
	ag = 0
	goto p
w:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = Fn9485(m, g&-8+24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	R = h + 16
	if g != 0 {
		goto L
	}
M:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(g+R))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	T = 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U)+6)))
	if aI&T == S {
		w = U
		goto r
	}
	n = Fn9469(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	base.MemoryCopy(m, n, aK, int32(156))
	v = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if aL&64 != 0 {
		w = n
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
	w = n
r:
	V = 1
	aN = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn10032(m, w, aN, aO, c+-48, 2, c+-32, 0, V)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn11796(m, c+-32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn11796(m, c+-16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if aS == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if W&32768 == 0 {
		e = V
		goto b
	}
	X = 8192
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W&-40961 | X
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aU + 16
	i = 0
	Fn8924(m, i, X, 8909857, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[47]))
	if aW == 0 {
		e = i
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[49]))
	if x == 0 {
		e = i
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[50]))
	if x <= 0 {
		e = i
		goto b
	}
	y = aX
	Y = x
O:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if l0 != aY {
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ & -8193
	e = 1
b:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch a0 - 2 {
	case 0:
		af = 0
		ag = 1
		goto p
	case 1:
		goto q
	default:
	case 4:
		goto Q
	}
	Fn11638(m, c+-48)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if ab == 0 {
		goto q
	}
	a2 = Fn9495(m, aa+16, ab)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = a2
	ac = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = a6 | ac
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = a5
	Fn11796(m, c+-48)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if e == 0 {
		aj = ac
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[46])) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = a8 | 4096
	C = 1
	goto i
L:
	base.MemoryCopy(m, R, aF, g)
	goto M
N:
	Fn11796(m, c+-48)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto h
P:
	Z = Y - 1
	if Z != 0 {
		y = y + 4
		Y = Z
		goto O
	}
	e = i
	goto b
}
func Fn9319(m *base.Module, l0 int32) {
	a := m.M
	var A, aZ, a0, B, p, a1, a2, C, U, b, a3, a4, i, a5, a6, V int32
	var c, W, a7, D, f, a8, a9, X, Y, Z, ba, bb, bc, aa, ab, ac int32
	var bd, be, bf, ad, ae, af, bg, bh, bi, ag, E, bj, ah, ai, aj, bk int32
	var F, ak, al, g, d, am, j, G, q, an, ao, ap, aq, ar, as, at int32
	var H, I, r, J, bl, au, av, e, k, l, s, aw, K, bm, ax, ay int32
	var az, aA, aB, bn, aC, aD, L, aE, aF, aG, t, N, bo, aH, aI, u int32
	var bp, bq, br, aJ, O, bs, P, aK, bt, h, bu, aL, bv, bw, bx, aM int32
	var by, bz, bA, aN, bB, bC, aO, bD, bE, v, aP, Q, aQ, R, bF, w int32
	var bG, bH, aR, bI, bJ, x, aS, aT, S, bK, aU, y, aV, z, bL, n int32
	var aW, bM, bN, aX, bO, bP, o, aY, T, bQ, bR, bS, bT int32
	A = m.G0
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	B = aZ + a0 + 31
	p = int32(uint32(B)>>3) & 536870908
	if 262176 <= uint32(B) {
		goto k
	}
	C = A - (p+15)&1073741808
	m.G0 = C
	U = C
	b = C
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = (a3 + a4) << 2
	if 32769 <= uint32(i) {
		goto m
	}
	V = U - (i+15)&-16
	m.G0 = V
	c = V
n:
	if p != 0 {
		goto o
	}
p:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if W != 0 {
		goto q
	}
r:
	g = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if d <= g {
		e = g
		goto d
	}
	am = 0
	if d != 1 {
		goto s
	}
	r = am
	J = g
t:
	bl = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(r)>>3)&536870908)))
	au = int32(uint32(bl)>>(uint(r)%32)) & 1
	if au != 0 {
		goto u
	}
	av = -1
v:
	*(*int32)(unsafe.Add(a, uint32(c+r<<2))) = av
	e = au + J
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(k+d) <= uint32(d) {
		u = g
		goto e
	}
	if k != 1 {
		goto w
	}
	t = d
	N = g
x:
	bo = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>3)&536870908)))
	aH = int32(uint32(bo)>>(uint(t)%32)) & 1
	if aH != 0 {
		goto y
	}
	aI = -1
z:
	*(*int32)(unsafe.Add(a, uint32(c+t<<2))) = aI
	u = aH + N
e:
	if 262176 <= uint32(B) {
		goto A
	}
	aJ = k
	O = d
B:
	if e != O {
		goto f
	}
	if u != aJ {
		goto f
	}
	if 32768 < uint32(i) {
		goto g
	}
h:
	m.G0 = A
	return
k:
	a1 = Fn9485(m, p)
	a = m.M
	a2 = m.ExcPending
	if a2 == 0 {
		U = A
		b = a1
		goto l
	}
a:
	return
m:
	a5 = Fn9485(m, i)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	c = a5
	goto n
o:
	base.MemoryFill(m, b, int32(0), p)
	goto p
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	D = 0
C:
	f = a7 + D*28
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	if a8&14 != 0 {
		goto D
	}
E:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	if bb&14 != 0 {
		goto F
	}
G:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	if be&14 == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = 3
	ae = int32(uint32(bf)>>4) - ad
	af = b + int32(uint32(ae)>>(uint(ad)%32))&536870908
	bg = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = int32(int64(bg) | int64(int32(1)<<(uint(ae)%32)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if bh != 54 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ag = bi<<2 + 12
	if uint32(ag) < 32 {
		goto b
	}
	E = int32(uint32(ag) >> 4)
H:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = 4
	ai = E + int32(uint32(bj)>>(uint(ah)%32)) - ah
	aj = b + int32(uint32(ai)>>3)&536870908
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = int32(int64(bk) | int64(F<<(uint(ai)%32)))
	ak = E - F
	if uint32(F) < uint32(ak) {
		E = ak
		goto H
	}
b:
	al = D + 1
	if al != W {
		D = al
		goto C
	}
	goto r
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = 3
	Y = int32(uint32(a9)>>4) - X
	Z = b + int32(uint32(Y)>>(uint(X)%32))&536870908
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = int32(int64(ba) | int64(int32(1)<<(uint(Y)%32)))
	goto E
F:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = 3
	ab = int32(uint32(bc)>>4) - aa
	ac = b + int32(uint32(ab)>>(uint(aa)%32))&536870908
	bd = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = int32(int64(bd) | int64(int32(1)<<(uint(ab)%32)))
	goto G
s:
	j = am
	G = g
	q = c
I:
	an = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(j)>>3)&536870908)))
	ao = int32(uint32(an)>>(uint(j&30)%32)) & 1
	if ao != 0 {
		goto J
	}
	ap = -1
K:
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	aq = G + ao
	ar = 1
	as = int32(uint32(an)>>(uint(j+ar)%32)) & ar
	if as != 0 {
		goto L
	}
	at = -1
M:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = at
	H = aq + as
	I = j + 2
	if d&2147483646 != I {
		j = I
		G = H
		q = q + 8
		goto I
	}
	if d&1 == 0 {
		e = H
		goto d
	}
	r = I
	J = H
	goto t
J:
	ap = G
	goto K
L:
	at = aq
	goto M
u:
	av = J
	goto v
w:
	l = d
	s = c + d<<2
	aw = k & -2
	K = g
N:
	bm = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(l)>>3)&536870908)))
	ax = int32(uint32(bm)>>(uint(l)%32)) & 1
	if ax != 0 {
		goto O
	}
	ay = -1
P:
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	az = K + ax
	aA = 1
	aB = l + aA
	bn = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(aB)>>3)&536870908)))
	aC = int32(uint32(bn)>>(uint(aB)%32)) & aA
	if aC != 0 {
		goto Q
	}
	aD = -1
R:
	*(*int32)(unsafe.Add(a, uint32(s+4))) = aD
	L = az + aC
	aE = 2
	aF = l + aE
	aG = aw - aE
	if aG != 0 {
		l = aF
		s = s + 8
		aw = aG
		K = L
		goto N
	}
	if k&1 == 0 {
		u = L
		goto e
	}
	t = aF
	N = L
	goto x
O:
	ay = e + K
	goto P
Q:
	aD = az + e
	goto R
y:
	aI = e + N
	goto z
A:
	Fn9438(m, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	aJ = bq
	O = br
	goto B
g:
	Fn9438(m, c)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto h
f:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bs != 0 {
		goto S
	}
	v = O
T:
	if e != v {
		goto U
	}
V:
	bS = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u + base.B2i32(bS != -1)
	if uint32(i) < 32769 {
		goto h
	}
	goto g
S:
	P = 27
	aK = 0
W:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = bt + P
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(h-2))))
	if bu&14 != 0 {
		goto X
	}
Y:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	if bx&14 != 0 {
		goto Z
	}
aa:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bA&14 != 0 {
		goto ab
	}
ac:
	aO = aK + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(aO) < uint32(bD) {
		P = P + 28
		aK = aO
		goto W
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	v = bE
	goto T
X:
	aL = h - 23
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	bw = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(bv)>>2)&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bw<<4 + 48
	goto Y
Z:
	aM = h - 19
	by = *(*int32)(unsafe.Add(a, uint32(aM)))
	bz = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(by)>>2)&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bz<<4 + 48
	goto aa
ab:
	aN = h - 15
	bB = *(*int32)(unsafe.Add(a, uint32(aN)))
	bC = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(bB)>>2)&1073741820-12)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bC<<4 + 48
	goto ac
U:
	if e == 0 {
		goto ad
	}
	aT = 0
	S = Fn9488(m, 4, e, aT)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aU <= 0 {
		T = S
		goto i
	}
	y = aT
	aV = 0
	z = aU
ae:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	n = *(*int32)(unsafe.Add(a, uint32(bL+y)))
	aW = *(*int32)(unsafe.Add(a, uint32(y+c)))
	if aW != -1 {
		goto af
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bM&64 != 0 {
		o = z
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	aX = bN - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		o = z
		goto c
	}
	Fn9438(m, n)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	o = bP
c:
	aY = aV + 1
	if aY < o {
		y = y + 4
		aV = aY
		z = o
		goto ae
	}
	T = S
i:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn9438(m, bQ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = T
	goto V
ad:
	if 0 < v {
		goto ag
	}
ah:
	T = 0
	goto i
ag:
	aP = 0
	Q = aP
	aQ = aP
	R = v
ai:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	w = *(*int32)(unsafe.Add(a, uint32(bF+Q)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if bG&64 != 0 {
		x = R
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	aR = bH - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		x = R
		goto j
	}
	Fn9438(m, w)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	x = bJ
j:
	aS = aQ + 1
	if aS < x {
		Q = Q + 4
		aQ = aS
		R = x
		goto ai
	}
	goto ah
af:
	*(*int32)(unsafe.Add(a, uint32(S+aW<<2))) = n
	o = z
	goto c
}
func Fn9440(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, aA, aB, aC, aD, s, O, aE, h, j, P, aF, aG, Q, R, S int32
	var aH, T, aI, aJ, aK, aL, aM, U, V, aN, aO, aP, W, k, l, aQ int32
	var aR, X, Y, t, aS, aT, n, Z, aU, aV, aW, aX, i, u, aa, v int32
	var c, w, ab, x, ac, ad, ae, af, ag, ah, e, aY, aZ, y, ai, z int32
	var a0, A, a1, a2, aj, a3, B, C, a4, a5, a6, D, ak, f, a7, a8 int32
	var E, al, F, a9, G, ba, bb, bc, o, am, p, an, bd, d, ao, be int32
	var H, ap, I, aq, q, bf, ar, bg, as, b, J, at, bh, au, bi, bj int32
	var av, g, bk, K, aw, L, ax, r, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx int32
	var by, ay, bz float64
	var az int64
	N = 0
	aA = m.G0
	m.G0 = aA - 32
	aB = m.G0
	if aB < N {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	if W != 0 {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if Z != n {
		goto j
	}
k:
	if l1 != 0 {
		goto l
	}
	by = *(*float64)(unsafe.Add(a, uint32(l0)+192))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ay = base.F64_mul(base.F64_add(by, base.F64_convert_i32_s(a6)), float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(l0)+192)) = ay
	D = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if base.F64_gt(base.F64_add(base.F64_convert_i32_s(D), float64(0.9)), ay) == 0 {
		p = D
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if ak == 0 {
		p = D
		goto c
	}
	f = ak
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = a7 ^ (a8 ^ (f + 12))
	al = 8
	F = int32(uint32((E^base.I32_rotr(E, int32(16)))&-16711936)>>(uint(al)%32)) ^ base.I32_rotr(E, al)
	if F&2097151 != 0 {
		goto n
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a9 != F {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G != 0 {
		goto p
	}
	Fn27978(m, f)
	a = m.M
q:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	o = bc - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = o
	bz = *(*float64)(unsafe.Add(a, uint32(l0)+192))
	if base.F64_lt(bz, base.F64_add(base.F64_convert_i32_s(o), float64(0.9))) == 0 {
		p = o
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if am != 0 {
		f = am
		goto m
	}
	p = o
c:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if an != 0 {
		goto r
	}
	as = p
s:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = az
	b = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967807
	*(*int32)(unsafe.Add(a, uint32(b))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	base.MemoryFill(m, l0+20, J, int32(120))
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = az
	*(*int64)(unsafe.Add(a, uint32(l0)+180)) = 4294967297
	at = as<<21 + 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = at
	base.MemoryFill(m, b+368, J, int32(2112))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 1073741825
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = l0 + 16
	bi = *(*int32)(unsafe.Add(a, _consts[52]))
	m.T0[bi].(func(*base.Module, int32, int32, int32))(m, l0+256, au, 4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if av == 0 {
		goto b
	}
	g = av
t:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = bh ^ bk
	aw = g + 12
	L = K ^ aw
	ax = 8
	r = int32(uint32((L^base.I32_rotr(L, int32(16)))&-16711936)>>(uint(ax)%32)) ^ base.I32_rotr(L, ax)
	if r&2097151 != 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bl != r {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	bm = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bm ^ K
	if K != aw {
		g = r
		goto t
	}
b:
	bx = m.G0
	m.G0 = bx + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn9435(m, 8903246)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn9435(m, 8903246)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn9435(m, 8903246)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn9435(m, 8903246)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn9435(m, 8903246)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn9435(m, 8903246)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn9435(m, 8903246)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn9435(m, 8903246)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn9435(m, 8903246)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9435(m, 8903246)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if aD == 7290 {
		goto B
	}
C:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if l1 != 0 {
		goto D
	}
E:
	if V == 0 {
		goto b
	}
	m.T0[V].(func(*base.Module, int32, int32))(m, l1, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
B:
	if l2 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	O = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if O == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	h = aE
	j = N
	P = O
F:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aF&4 != 0 {
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Q = aG
	R = j
	S = h + 24
H:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aH != 0 {
		goto I
	}
J:
	T = P - 1
	if T != 0 {
		h = S
		j = R
		P = T
		goto F
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn11315(m, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if l1 != 0 {
		goto K
	}
L:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	goto C
G:
	Q = j
	R = j + 1
	S = h + 16
	goto H
I:
	Fn27978(m, Q<<3)
	a = m.M
	goto J
a:
	return
K:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn11312(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	Fn27978(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 7291
	goto L
D:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	m.T0[aN].(func(*base.Module, int32))(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto E
h:
	k = W
M:
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[53]))
	if (aQ-1)&l != 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(aR) < uint32(l) {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t != 0 {
		goto N
	}
	Fn27978(m, Y)
	a = m.M
O:
	if X != 0 {
		k = X
		goto M
	}
	goto i
N:
	aS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[aS].(func(*base.Module, int32, int32, int32))(m, t, Y, l)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto O
j:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = aW
	v = aU
	w = Z
	x = aV
	i = u
	aa = v
	c = w
	ab = x
P:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	ad = 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aX ^ (c + 12) ^ (int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(ad)%32)) ^ base.I32_rotr(i, ad))
	ae = 1
	af = aa + ae
	ag = ab - ae
	if ac != n {
		u = c
		v = af
		w = ac
		x = ag
		i = u
		aa = v
		c = w
		ab = x
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	goto k
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if ah != 0 {
		goto Q
	}
	B = n
R:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C != 0 {
		goto S
	}
	Fn27978(m, B)
	a = m.M
	goto b
Q:
	e = ah
T:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = aY ^ (aZ ^ (e + 12))
	ai = 8
	z = int32(uint32((y^base.I32_rotr(y, int32(16)))&-16711936)>>(uint(ai)%32)) ^ base.I32_rotr(y, ai)
	if z&2097151 != 0 {
		goto z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a0 != z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if A != 0 {
		goto U
	}
	Fn27978(m, e)
	a = m.M
V:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if aj != 0 {
		e = aj
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	B = a3
	goto R
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[a1].(func(*base.Module, int32, int32, int32))(m, A, e, 2097152)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto V
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[a4].(func(*base.Module, int32, int32, int32))(m, C, B, 2097152)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
p:
	ba = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[ba].(func(*base.Module, int32, int32, int32))(m, G, f, 2097152)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto q
r:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = an
	ao = bd
W:
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = ao ^ be
	ap = d + 12
	I = H ^ ap
	aq = 8
	q = int32(uint32((I^base.I32_rotr(I, int32(16)))&-16711936)>>(uint(aq)%32)) ^ base.I32_rotr(I, aq)
	if q&2097151 != 0 {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bf != q {
		goto w
	}
	base.MemoryFill(m, d, int32(0), int32(2480))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar ^ H
	if H != ap {
		d = q
		ao = ar
		goto W
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	as = bg
	goto s
}
func Fn12820(m *base.Module, l0 int32) {
	a := m.M
	var P, ay, Q, x, H, R, I, az, S, aA, aB, T, aC, aD, k, d int32
	var b, U, V, W, X, g, aE, aF, y, aG, n, Y, Z, aH, aI, aJ int32
	var o, p, e, q, z, A, aK, aL, aM, aa, aN, J, aO, ab, aP, aQ int32
	var ac, aR, ad, aS, K, r, ae, af, ag, ah, h, aT, aU, B, aV, ai int32
	var aj, ak, i, aW, aX, C, aY, s, l, aZ, al, a0, a1, a2, a3, a4 int32
	var t, a5, c, am, an, a6, a7, a8, a9, ba, bb, ao, ap, aq, bc, bd int32
	var u, ar, as, j, be, bf, D, bg, f, v, E, F, bh, bi, bj, at int32
	var bk, L, bl, au, bm, bn, av, bo, aw, bp, N, w, bq, O, br, bs int32
	var bt, bu, bv, bw, bx, ax, G, by int32
	_, _ = ba, bw
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	Q = ay
	x = P
w:
	if Q&255 != 92 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = x + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(H) <= uint32(R-I) {
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch az - 33 {
	case 0, 1, 2, 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 29, 30, 31, 58, 59, 60, 61, 63, 77, 81, 83, 90, 91, 92, 93:
		goto x
	default:
	case 84:
		goto y
	}
h:
	Fn12819(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
o:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if G == 0 {
		goto i
	}
	if G == 45 {
		goto i
	}
	if G == 93 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if by == 0 {
		Q = G
		x = ax
		goto w
	}
i:
	return
g:
	k = m.G0
	d = k + -64
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch U - 91 {
	case 0, 2:
		goto z
	case 1:
		goto A
	default:
	}
	if U != 0 {
		goto B
	}
	V = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = 9267612
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = X
	g = 0
	aE = Fn12213(m, g, g, g, g, g, 14, V, 3, g, X, W, g, b-W, 9312576, k+-32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if 0 <= aE {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	y = 0
	Fn12202(m, y, y, y, 14, y)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	goto o
y:
	T = x + 6
	if uint32(H) <= uint32(T-I) {
		goto h
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aC == 45 {
		goto g
	}
	goto h
x:
	S = x + 2
	if uint32(S-I) < uint32(H) {
		goto C
	}
D:
	Fn12819(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto o
C:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aA == 45 {
		goto g
	}
	goto D
a:
	return
p:
	if l != 45 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = s + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(al-a0) < uint32(aZ) {
		goto E
	}
F:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(s-1))))
	switch a2 - 91 {
	case 0, 3:
		goto j
	default:
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s + a3
	goto b
z:
	ai = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = 8844505
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ak
	i = 0
	aW = Fn12213(m, i, i, i, i, i, 14, ai, 3, i, ak, aj, i, b-aj, 9312576, k+-16)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 <= aW {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	C = 0
	Fn12202(m, C, C, C, 14, C)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 4
	e = k + -4
	if b == 0 {
		goto q
	}
	if e == 0 {
		goto q
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	z = q & 255
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= q {
		goto G
	}
	if A < 2 {
		goto c
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	if -65 < aK {
		goto c
	}
	if uint32(q) <= 4294967263 {
		goto H
	}
	if A == 2 {
		goto c
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < aM {
		goto c
	}
	if uint32(q) <= 4294967279 {
		goto I
	}
	if uint32(A) < 4 {
		goto c
	}
	aP = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < aP {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ac = z<<18&1835008 | aQ&63<<12
	if uint32(ac-1114112) < 4293918720 {
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	ad = 63
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	r = aR&ad | aS&ad<<6 | ac
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 <= r {
		s = ae
		l = r
		goto p
	}
	af = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = 9164257
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	h = 0
	aT = Fn12213(m, h, h, h, h, h, 14, af, 3, h, ah, ag, h, ae-ag, 9312576, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if 0 <= aT {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	B = 0
	Fn12202(m, B, B, B, 14, B)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
A:
	n = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Y - 33 {
	case 0, 1, 2, 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 29, 30, 31, 58, 59, 60, 61, 63, 90, 91, 92, 93:
		goto J
	default:
	case 77:
		o = n
		p = 10
		goto e
	case 81:
		goto K
	case 83:
		goto L
	case 84:
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	Fn12787(m, l0, 8782927)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 1
	s = o
	l = p
	goto p
K:
	o = n
	p = 13
	goto e
J:
	o = n
	p = Y
	goto e
M:
	Z = Fn12823(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if Z < 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = aI
	p = Z
	goto e
L:
	o = n
	p = 9
	goto e
l:
	r = K
	goto k
r:
	K = -1
	goto l
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto r
q:
	if e == 0 {
		goto r
	}
	goto c
G:
	if A <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	r = z
	goto k
H:
	if uint32(q) < 4294967234 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	r = z<<6&1984 | aL&63
	goto k
I:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	aa = z << 12 & 61440
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	J = aa | aN&63<<6
	if uint32(J) < 2048 {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ab = J | aO&63
	if uint32(J) < 55296 {
		K = ab
		goto l
	}
	if uint32(aa) < 57344 {
		goto c
	}
	K = ab
	goto l
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	t = s + a4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a5 != 45 {
		goto s
	}
	c = t + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = c - am
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(a6) <= uint32(an) {
		goto N
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch a7 - 91 {
	case 0, 2:
		goto s
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ao - 91 {
	case 0, 2:
		goto O
	case 1:
		goto P
	default:
	}
	if ao != 0 {
		goto Q
	}
O:
	ar = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ar
	as = 8844528
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = as
	j = 0
	be = Fn12213(m, j, j, j, j, j, 14, ar, 3, j, as, am, j, an, 9312576, k+-48)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if 0 <= be {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	D = 0
	Fn12202(m, D, D, D, 14, D)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
E:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if a1 == 93 {
		goto j
	}
	goto F
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ba = Fn12821(m, l0, a8, a9, 2, l, l, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
t:
	if uint32(O) < uint32(l) {
		goto R
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bs + bt
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bw = Fn12821(m, l0, bu, bv, 2, l, O, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 4
	f = k + -4
	if c == 0 {
		goto u
	}
	if f == 0 {
		goto u
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	E = v & 255
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= v {
		goto S
	}
	if F < 2 {
		goto d
	}
	bh = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -65 < bh {
		goto d
	}
	if uint32(v) <= 4294967263 {
		goto T
	}
	if F == 2 {
		goto d
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -65 < bj {
		goto d
	}
	if uint32(v) <= 4294967279 {
		goto U
	}
	if uint32(F) < 4 {
		goto d
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if -65 < bm {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 4
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	av = E<<18&1835008 | bn&63<<12
	if uint32(av-1114112) < 4293918720 {
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aw = 63
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	w = bo&aw | bp&aw<<6 | av
m:
	if 0 <= w {
		O = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	Fn12787(m, l0, 9164257)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t + 2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	switch ap - 33 {
	case 0, 1, 2, 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 25, 26, 28, 29, 30, 31, 58, 59, 60, 61, 63, 90, 91, 92, 93:
		goto V
	default:
	case 77:
		u = 10
		goto f
	case 81:
		goto W
	case 83:
		goto X
	case 84:
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	Fn12787(m, l0, 8782927)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 1
	O = u
	goto t
W:
	u = 13
	goto f
V:
	u = ap
	goto f
Y:
	aq = Fn12823(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if 0 <= aq {
		u = aq
		goto f
	}
	goto b
X:
	u = 9
	goto f
n:
	w = N
	goto m
v:
	N = -1
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto v
u:
	if f == 0 {
		goto v
	}
	goto d
S:
	if F <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	w = E
	goto m
T:
	if uint32(v) < 4294967234 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	w = E<<6&1984 | bi&63
	goto m
U:
	*(*int32)(unsafe.Add(a, uint32(f))) = 3
	at = E << 12 & 61440
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	L = at | bk&63<<6
	if uint32(L) < 2048 {
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	au = L | bl&63
	if uint32(L) < 55296 {
		N = au
		goto n
	}
	if uint32(at) < 57344 {
		goto d
	}
	N = au
	goto n
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1450
	Fn12787(m, l0, 8845474)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, bT, b, bU, Q, bV, aB, bW, aC, bX, bY, o, aD, aE, aF, aG int32
	var R, aH, bZ, aI, aJ, S, aK, b0, T, d, aL, b1, b2, b3, g, aM int32
	var U, aN, b4, aO, aP, b5, V, e, aQ, b6, b7, b8, h, aR, aS, aT int32
	var b9, aU, aV, ca, f, cb, cc, cd, aW, aX, aY, aZ, W, a0, a1, a2 int32
	var a3, X, a4, a5, ce, a6, a7, a8, cf, a9, cg, ch, v, ci, cj, Y int32
	var ba, bb, i, p, bc, bd, w, ck, be, bf, cl, bg, cm, q, Z, bh int32
	var bi, bj, r, aa, bk, bl, c, ab, bm, ac, x, ad, y, ae, cn, bn int32
	var bo, s, bp, af, bq, br, z, A, B, ag, ah, ai, bs, co, aj, bt int32
	var bu, bv, bw, C, ak, bx, cp, al, by, j, am, an, ao, bz, bA, D int32
	var bB, bC, ap, E, bD, cq, aq, bE, ar, k, t, as, F, G, at, au int32
	var H, cr, bF, bG, u, bH, bI, bJ, bK, bL, bM, cs, ct, bN, bO, bP int32
	var I, av, bQ, cu, cv, aw, bR, l, ax, ay, az, aA, bS, cw, cx, cy int32
	var cz, cA, cB, n, J, K, L, N, cC, cD, cE, cF, cG, cH, O int32
	_ = cs
	P = 0
	bT = m.G0
	b = bT - 48
	m.G0 = b
	if l0 == P {
		O = b
		goto f
	}
	if l1 != 3 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Q <= 2 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB != 0 {
		goto x
	}
y:
	aC = Q - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aG = Q
	R = bX
	aH = aC
z:
	bZ = *(*int32)(unsafe.Add(a, uint32(R+aG<<2-8)))
	aI = R
	aJ = bZ
	S = aH
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = aI + S<<2
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	T = S
	d = b0
B:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aL == 0 {
		g = T
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if b1 == 4 {
		g = T
		goto m
	}
	Fn13222(m, l0, 1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = b3
m:
	if g <= 0 {
		goto C
	}
	aM = 1
	U = g - aM
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != aM {
		goto D
	}
	aO = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aO
	aP = aN + U<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	V = U
	e = b5
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ == 0 {
		h = V
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if b6 == 4 {
		h = V
		goto n
	}
	Fn13222(m, l0, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = b8
n:
	if h <= 0 {
		goto G
	}
	aR = 1
	aS = h - aR
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != aR {
		goto H
	}
	aU = 0
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = aT + aS<<2
	ca = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	f = ca
J:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cb != 0 {
		n = l0
		J = f
		K = b
		L = e
		N = d
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+204))
	if cd == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aW == 0 {
		goto K
	}
	aX = Fn27955(m, aW)
	a = m.M
	aY = 0
	if aY < aX {
		goto L
	}
	aZ = aY
M:
	W = aZ
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if a0 == 0 {
		goto O
	}
	a1 = Fn27955(m, a0)
	a = m.M
	a2 = 0
	if a2 < a1 {
		goto P
	}
	a3 = a2
Q:
	X = a3
R:
	if W == 0 {
		goto h
	}
	if X == 0 {
		goto h
	}
	a4 = -1
	a5 = 10
	ce = base.I32_div_u_s(X, a5)
	a6 = 1
	a7 = ce + a6
	a8 = base.I32_div_u_s(W, a5)
	cf = base.I32_div_u_s(a4, a7)
	if uint32(cf) <= uint32(a8) {
		goto S
	}
	a9 = a7 * (a8 + a6)
T:
	cg = Fn13234(m, l0, a9)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg < 0 {
		n = l0
		J = f
		K = b
		L = e
		N = d
		goto g
	}
h:
	v = Fn12132(m, 50)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if v == 0 {
		goto U
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ba = 0
	if Y == ba {
		goto V
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bb == 0 {
		goto W
	}
	i = Y
	p = bb
	bc = ba
X:
	bd = i + 1
	if 0 <= base.I32_extend8_s(p) {
		q = bd
		goto i
	}
	w = -1
	ck = int32(*(*int8)(unsafe.Add(a, uint32(bd))))
	if -65 < ck {
		r = w
		goto c
	}
	be = i + 2
	bf = 224
	if p&bf != bf {
		q = be
		goto i
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	if -65 < cl {
		r = w
		goto c
	}
	bg = 240
	if p&bg == bg {
		goto Y
	}
	q = i + 3
i:
	Z = bc + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bh != 0 {
		i = q
		p = bh
		bc = Z
		goto X
	}
	bi = 0
	if bi < Z {
		goto Z
	}
	bj = bi
aa:
	r = bj
c:
	aa = r
o:
	bk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if bl == 0 {
		l = l0
		ax = f
		ay = b
		az = e
		aA = d
		goto p
	}
	c = bk
	ab = bl
ab:
	bm = 0
	ac = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ac == bm {
		goto b
	}
	if c == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x == 0 {
		s = c
		goto d
	}
	ad = c + 1
	if 0 <= base.I32_extend8_s(x) {
		s = ad
		goto d
	}
	if x&64 == 0 {
		s = ad
		goto d
	}
	y = ad
	ae = x
ac:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cn == 0 {
		s = y
		goto d
	}
	bn = 1
	bo = y + bn
	if ae&32 != 0 {
		y = bo
		ae = ae << (uint(bn) % 32)
		goto ac
	}
	s = bo
d:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bp == 0 {
		goto b
	}
	af = s - c
	bq = 0
	if bq < af {
		goto ad
	}
	br = bq
ae:
	z = ac
	A = bp
	B = bm
af:
	if af <= 0 {
		goto j
	}
	if c == z {
		goto j
	}
	ag = z
	ah = c
	ai = br - 1
ag:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bs != co {
		goto ah
	}
	if ai == 0 {
		goto j
	}
	aj = 1
	if bs != 0 {
		ag = ag + aj
		ah = ah + aj
		ai = ai - aj
		goto ag
	}
j:
	bt = 0
	if bt < B {
		goto ai
	}
	bu = bt
aj:
	j = bu
ak:
	if 0 <= j {
		goto al
	}
	t = c
am:
	if t != 0 {
		goto an
	}
	bM = 0
ao:
	cs = Fn12145(m, v, t, bM)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
q:
	bN = c + 1
	if 0 <= base.I32_extend8_s(ab) {
		aw = bN
		goto r
	}
	bO = ab & 255
	bP = 192
	if bO&bP == bP {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8845686
	Fn13163(m, l0, 21, 9313814, b+16)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	l = l0
	ax = f
	ay = b
	az = e
	aA = d
p:
	bS = Fn12134(m, v)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if bS == 0 {
		goto ar
	}
	cy = Fn13223(m, l, bS)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn13167(m, l, cy)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
s:
	Fn12135(m, v)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	n = l
	J = ax
	K = ay
	L = az
	N = aA
g:
	cC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn13168(m, cC, J)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn13168(m, cE, L)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Fn13168(m, cG, N)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	O = K
f:
	m.G0 = O + 48
	return
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8503715
	Fn13163(m, l0, 12, 9313814, b+32)
	a = m.M
	bU = m.ExcPending
	if bU == 0 {
		O = b
		goto f
	}
a:
	return
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8591548
	Fn13163(m, l0, 23, 9313814, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	O = b
	goto f
as:
	Fn13222(m, l0, 1)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= 0 {
		goto at
	}
	aD = 1
	aE = o - aD
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == aD {
		aI = aF
		aJ = P
		S = 0
		goto A
	}
	aG = o
	R = aF
	aH = aE
	goto z
x:
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if bW != 4 {
		goto as
	}
	goto y
at:
	T = o
	d = P
	goto B
C:
	V = g
	e = 0
	goto F
D:
	b4 = *(*int32)(unsafe.Add(a, uint32(aN+g<<2-8)))
	aO = b4
	goto E
G:
	f = 0
	goto J
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(aT+h<<2-8)))
	aU = b9
	goto I
K:
	W = 0
	goto N
L:
	aZ = aX
	goto M
O:
	X = 0
	goto R
P:
	a3 = a1
	goto Q
S:
	a9 = a4
	goto T
U:
	Fn13161(m, l0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	n = l0
	J = f
	K = b
	L = e
	N = d
	goto g
V:
	aa = -1
	goto o
W:
	aa = 0
	goto o
Y:
	if p&248 != 240 {
		r = w
		goto c
	}
	cm = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	if -65 < cm {
		r = w
		goto c
	}
	q = i + 4
	goto i
Z:
	bj = Z
	goto aa
au:
	l = l0
	ax = f
	ay = b
	az = e
	aA = d
	goto p
b:
	j = -1
	goto ak
ad:
	br = af
	goto ae
ah:
	bv = z + 1
	if 0 <= base.I32_extend8_s(A) {
		al = bv
		goto t
	}
	bw = 192
	if A&bw != bw {
		goto b
	}
	C = bv
	ak = A
av:
	if ak&64 == 0 {
		al = C
		goto t
	}
	bx = 1
	cp = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if cp < -64 {
		C = C + bx
		ak = ak << (uint(bx) % 32)
		goto av
	}
	goto b
ai:
	bu = B
	goto aj
t:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if by != 0 {
		z = al
		A = by
		B = B + 1
		goto af
	}
	goto b
al:
	if aa <= j {
		goto q
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if an == am {
		ar = am
		goto k
	}
	if j < 0 {
		ar = am
		goto k
	}
	if j == 0 {
		k = an
		goto e
	}
	ao = an
	bz = j
aw:
	bA = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if D == bA {
		k = bA
		goto e
	}
	bB = ao + 1
	if 0 <= base.I32_extend8_s(D) {
		aq = bB
		goto u
	}
	bC = 192
	if D&bC != bC {
		k = 0
		goto e
	}
	ap = D
	E = bB
ax:
	if ap&64 == 0 {
		aq = E
		goto u
	}
	bD = 1
	cq = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if cq < -64 {
		ap = ap << (uint(bD) % 32)
		E = E + bD
		goto ax
	}
	k = 0
e:
	if k == 0 {
		goto q
	}
	t = k
	goto am
k:
	k = ar
	goto e
ay:
	ar = aq
	goto k
u:
	bE = bz - 1
	if bE != 0 {
		ao = aq
		bz = bE
		goto aw
	}
	goto ay
an:
	as = 1
	F = t
az:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if G == 0 {
		bI = F
		goto aA
	}
	at = F + 1
	if 0 <= base.I32_extend8_s(G) {
		u = at
		goto l
	}
	if G&64 == 0 {
		u = at
		goto l
	}
	au = G
	H = at
aB:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cr == 0 {
		u = H
		goto l
	}
	bF = 1
	bG = H + bF
	if au&32 != 0 {
		au = au << (uint(bF) % 32)
		H = bG
		goto aB
	}
	u = bG
l:
	bH = 1
	if bH < as {
		as = as - bH
		F = u
		goto az
	}
	bI = u
aA:
	bJ = bI - t
	bK = 0
	if bK < bJ {
		goto aC
	}
	bL = bK
aD:
	bM = bL
	goto ao
aC:
	bL = bJ
	goto aD
r:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bR != 0 {
		c = aw
		ab = bR
		goto ab
	}
	goto au
ap:
	I = bN
	av = bO
aE:
	if av&64 == 0 {
		aw = I
		goto r
	}
	bQ = 1
	cu = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if cu < -64 {
		I = I + bQ
		av = av << (uint(bQ) % 32)
		goto aE
	}
	goto aq
ar:
	Fn13161(m, l)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn14007(m *base.Module, l0 int32) int32 {
	a := m.M
	var L, N, k, O, P, l, q, r, Q, R, S, s, T, U, V, W int32
	var t, X, Y, u, Z, f, aa, ab, ac, v, w, ad, x, ae, af, ag int32
	var ah, ai, aj, y, ak, al, am, an, ao, ap, aq, ar, as, z, at, au int32
	var av, aw, ax, ay, az, n, aA, aB, aC, g, aD, aE, aF, aG, h, aH int32
	var c, aI, aJ, d, i, A, aK, aL, B, aM, aN, aO, C, D, E, aP int32
	var aQ, e, aR, aS, j, F, aT, aU, aV, G, H, aW, aX, aY, aZ, I int32
	var a0, J, o, b, a1 int32
	var a2, a3, K, a4, p, a5, a6 int64
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto u
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(k)+116))
	P = *(*int32)(unsafe.Add(a, uint32(O)+40))
	l = P & 8
	if l != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if q < 772 {
		goto k
	}
	if q == 65536 {
		goto k
	}
	r = 2
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch Q - 1 {
	case 0:
		goto v
	default:
	case 21:
		goto w
	case 23:
		goto x
	case 24, 25:
		goto y
	case 27:
		goto z
	case 35:
		goto A
	case 36:
		goto B
	case 38:
		goto C
	case 39:
		goto D
	case 40:
		goto E
	case 43:
		goto F
	case 45, 47:
		goto c
	case 49:
		o = r
		goto l
	}
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn14960(m, 8977723, 608, 8648878)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	s = 0
	Fn13931(m, l0, 80, 786691, s, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	b = 0
a:
	a1 = m.G0
	m.G0 = a1 + 32
	return b
u:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b = o
	goto a
c:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = J
	o = J
	goto l
k:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch aq {
	case 0, 23:
		goto o
	case 1:
		goto G
	default:
	case 21:
		goto c
	case 22:
		goto H
	case 24:
		goto I
	case 25:
		goto J
	case 27:
		goto p
	case 28:
		goto d
	case 29:
		goto K
	case 36:
		goto L
	case 37:
		goto M
	case 38:
		goto q
	case 39:
		goto N
	case 40:
		goto O
	}
	Fn14959(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	Fn14960(m, 8977723, 750, 8648804)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	z = 0
	Fn13931(m, l0, 80, 786691, z, z)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	b = 0
	goto a
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if ak == 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if al == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2136))
	if am <= 0 {
		goto m
	}
	b = 1
	goto a
A:
	a3 = Fn16051(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = a3
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if ag == 4 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
	if ah == 0 {
		goto c
	}
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	if uint32(aj) < uint32(ai) {
		goto R
	}
	y = 1
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = y
	b = 1
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 50
	a2 = Fn16051(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = a2
	b = 1
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 40
	b = 1
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 44
	b = 1
	goto a
z:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if ad == 3 {
		goto T
	}
	x = 25
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = x
	b = 1
	goto a
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if Z != 0 {
		goto V
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	if f&1 == 0 {
		goto e
	}
	if f&8 != 0 {
		goto W
	}
X:
	if f&4 != 0 {
		goto Y
	}
Z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	v = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if v&80 != 0 {
		goto e
	}
	w = 0
	if base.B2i32(v&4 == w)|int32(uint32(f&2)>>1) == w {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 28
	b = 1
	goto a
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if Y == 1 {
		goto aa
	}
	u = 41
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = u
	b = 1
	goto a
x:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if X&16 != 0 {
		goto ac
	}
	if t != 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 50
	b = 1
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 24
	b = 1
	goto a
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if U != -1 {
		goto ad
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if V == 3 {
		goto ae
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+2136))
	if W <= 0 {
		o = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 37
	b = 1
	goto a
b:
	return 0
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 46
	b = 1
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 28
	b = 1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 41
	b = 1
	goto a
ac:
	if t == 2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 39
	b = 1
	goto a
aa:
	u = 50
	goto ab
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 40
	b = 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 25
	b = 1
	goto a
W:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if aa != 3 {
		goto e
	}
	goto X
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2632))
	if 0 < ab {
		goto e
	}
	goto Z
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+2616)) = 4
	x = 1
	goto U
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+2616)) = 2
	goto Q
R:
	y = 37
	goto S
m:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if an != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	if uint32(ao) <= uint32(ap) {
		goto c
	}
	b = 1
	goto a
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if a0 == 0 {
		goto c
	}
	b = 2
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 40
	b = 1
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 39
	b = 1
	goto a
L:
	a6 = Fn16051(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = a6
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if aY != 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
	if aZ != 0 {
		goto af
	}
	I = 39
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = I
	b = 1
	goto a
K:
	a5 = Fn16051(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = a5
	b = 2
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 29
	b = 1
	goto a
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	if j&1 == 0 {
		goto d
	}
	if l != 0 {
		goto f
	}
	if j&8 == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F < 772 {
		goto f
	}
	if F == 65536 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if aT != 3 {
		goto d
	}
f:
	if j&4 != 0 {
		goto ah
	}
ai:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	G = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if G&80 != 0 {
		goto d
	}
	H = 0
	if base.B2i32(G&4 == H)|int32(uint32(j&2)>>1) == H {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 28
	b = 1
	goto a
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	e = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if e&6 != 0 {
		goto g
	}
	if e&72 != 0 {
		goto aj
	}
	if e&384 != 0 {
		goto g
	}
ak:
	if e&32 == 0 {
		goto p
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 27
	b = 1
	goto a
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+2108))
	if aP == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 38
	b = 1
	goto a
I:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if aD != 0 {
		goto al
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+20)))
	if aG&84 == 0 {
		goto am
	}
	h = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	c = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if c&6 != 0 {
		d = h
		goto h
	}
	if c&72 != 0 {
		goto an
	}
	if c&384 != 0 {
		d = h
		goto h
	}
ao:
	d = int32(uint32(c)>>5) & 1
h:
	if d != 0 {
		goto ap
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	if i&1 == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+116))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+40)))
	if aL&8 != 0 {
		goto j
	}
	if i&8 == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B < 772 {
		goto j
	}
	if B == 65536 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if aM != 3 {
		goto i
	}
j:
	if i&4 != 0 {
		goto aq
	}
ar:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	C = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if C&80 != 0 {
		goto i
	}
	D = 1
	if base.B2i32(C&4 == 0)|int32(uint32(i&2)>>(uint(D)%32)) != 0 {
		E = D
		goto as
	}
i:
	E = 0
as:
	if E != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 29
	b = 1
	goto a
H:
	if l == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+260))
	if ay != 0 {
		goto s
	}
	K = 0
	if l0 == 0 {
		p = K
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az != 0 {
		p = K
		goto t
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	p = a4
t:
	if p&8192 != 0 {
		g = 23
		goto n
	}
s:
	n = 24
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if aA != 0 {
		g = n
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if aB == 0 {
		g = n
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if aC != 0 {
		goto c
	}
	g = n
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = g
	b = 1
	goto a
o:
	b = 2
	goto a
G:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if au == 21 {
		goto au
	}
	av = Fn13970(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av != 0 {
		goto o
	}
	b = 0
	goto a
au:
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 21
	b = 1
	goto a
al:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+2132))
	if aE == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 39
		b = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 37
	b = 1
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 25
	b = 1
	goto a
an:
	if c&384 != 0 {
		d = h
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+88))
	if aJ == 0 {
		goto ao
	}
	d = h
	goto h
ap:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 27
	b = 1
	goto a
aq:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+2632))
	if 0 < aN {
		goto i
	}
	goto ar
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 28
	b = 1
	goto a
aj:
	if e&384 != 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	if aS == 0 {
		goto ak
	}
	goto g
ah:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+2632))
	if 0 < aU {
		goto d
	}
	goto ai
af:
	I = 37
	goto ag
}
func Fn14824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, gJ, gK, cQ, gL, k, cR, gM, gN, gO, cS, gP, gQ, cT, cU, gR int32
	var gS, cV, gT, gU, gV, cW, gW, gX, aa, gY, gZ, g0, g1, g2, cX, g3 int32
	var g4, l, ab, ac, ad, g5, cY, g6, ae, z, cZ, c0, c1, af, c2, c3 int32
	var ag, ah, c4, c5, ai, aj, c6, ak, al, c7, am, an, c8, c9, da, db int32
	var dc, dd, de, df, g7, ao, dg, dh, ap, di, aq, ar, dj, as, at, dk int32
	var au, av, dl, dm, aw, i, ax, A, dn, B, g8, g9, ay, ha, do, hb int32
	var az, hc, aA, c, hd, h, he, e, hf, hg, hh, hi, hj, hk, dp, dq int32
	var aB, aC, aD, hl, dr, hm, aE, C, ds, dt, du, aF, dv, dw, aG, aH int32
	var dx, dy, aI, aJ, dz, aK, aL, dA, aM, aN, dB, dC, dD, dE, dF, dG int32
	var dH, dI, hn, aO, dJ, dK, aP, dL, aQ, aR, dM, aS, aT, dN, aU, aV int32
	var dO, dP, aW, dQ, n, aX, dR, dS, aY, o, dT, dU, dV, ho, dW, aZ int32
	var p, a0, dX, dY, hp, hq, dZ, d0, d1, d2, d3, q, a1, a2, a3, hr int32
	var d4, hs, a4, D, d5, d6, d7, a5, d8, d9, a6, a7, ea, eb, a8, a9 int32
	var ec, ba, bb, ed, bc, bd, ee, ef, eg, eh, ei, ej, ek, el, ht, be int32
	var em, en, bf, eo, bg, bh, ep, bi, bj, eq, bk, bl, er, es, bm, et int32
	var E, eu, bn, ev, ew, bo, r, ex, ey, ez, hu, eA, bp, s, bq, eB int32
	var eC, hv, hw, eD, eE, eF, eG, eH, F, eI, eJ, hx, eK, br, hy, G int32
	var eL, H, bs, bt, eM, eN, hz, hA, bu, bv, bw, eO, hB, hC, bx, hD int32
	var hE, eP, eQ, eR, hF, eS, I, hG, hH, eT, hI, eU, hJ, eV, by, hK int32
	var J, eW, K, bz, bA, eX, eY, hL, hM, bB, bC, bD, eZ, hN, hO, bE int32
	var hP, hQ, e0, e1, bF, hR, L, e2, hS, hT, bG, hU, hV, hW, hX, hY int32
	var e3, hZ, h0, h1, h2, j, bH, N, e4, O, h3, h4, bI, h5, e5, bJ int32
	var h6, bK, b, h7, f, h8, g, h9, P, ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, e6, im, in, bL, bM, bN, io, e7, ip, bO, Q, e8 int32
	var e9, fa, bP, fb, fc, bQ, bR, fd, fe, bS, bT, ff, bU, bV, fg, bW int32
	var bX, fh, fi, fj, fk, fl, fm, fn, fo, iq, bY, fp, fq, bZ, fr, b0 int32
	var b1, fs, b2, b3, ft, b4, b5, fu, fv, b6, fw, t, b7, fx, fy, b8 int32
	var u, fz, fA, fB, ir, fC, b9, v, ca, fD, fE, is, it, fF, fG, fH int32
	var fI, fJ, w, cb, cc, cd, iu, fK, iv, ce, R, fL, fM, fN, cf, fO int32
	var fP, cg, ch, fQ, fR, ci, cj, fS, ck, cl, fT, cm, cn, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, iw, co, f2, f3, cp, f4, cq, cr, f5, cs, ct int32
	var f6, cu, cv, f7, f8, cw, f9, S, ga, cx, gb, gc, cy, x, gd, ge int32
	var gf, ix, gg, cz, y, cA, gh, gi, iy, iz, gj, gk, gl, gm, gn, T int32
	var gp, gq, iA, gr, cB, iB, U, gs, V, cC, cD, gt, gu, iC, iD, cE int32
	var cF, cG, gv, iE, iF, cH, iG, iH, gw, gx, gy, iI, gz, W, iJ, iK int32
	var gA, iL, gB, iM, gC, cI, iN, X, gD, Y, cJ, cK, gE, gF, iO, iP int32
	var cL, cM, cN, gG, iQ, iR, cO, iS, iT, gH, gI, cP, iU, Z, iV, iW int32
	d = l2
	if l1 == 0 {
		goto J
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+76))
	if cR != 0 {
		goto p
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if gM&1 != 0 {
		goto p
	}
	Fn14959(m)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	Fn14960(m, 8976546, 83, 8488084)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	cS = 0
	Fn14961(m, 16, 786689, cS, cS)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	return 0
J:
	Fn14959(m)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	Fn14960(m, 8976546, 78, 8488084)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	cQ = 0
	Fn14961(m, 16, 786690, cQ, cQ)
	a = m.M
	gL = m.ExcPending
	if gL == 0 {
		return 0
	}
a:
	return 0
p:
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gQ == k {
		goto K
	}
L:
	Fn14959(m)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	Fn14960(m, 8976546, 87, 8488084)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	cV = 0
	Fn14961(m, 16, 101, cV, cV)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	return 0
e:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if gU&1 != 0 {
		goto M
	}
	iV = m.T0[cR].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, d, l3, l4, l5)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	return iV
K:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cT == 0 {
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cU == 0 {
		goto e
	}
	if cT == cU {
		goto e
	}
	goto L
M:
	gV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if gV == 406 {
		goto N
	}
	if int32(1)<<(uint(d)%32)&84 != 0 {
		goto O
	}
	e2 = 0
P:
	if e2 == 0 {
		goto Q
	}
	hV = Fn14808(m, l0, l1)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if hV != 0 {
		goto R
	}
	h1 = Fn14801(m, l0)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	j = base.I32_div_s(h1+7, int32(8))
	bH = 1
	N = j + bH
	e4 = j << (uint(bH) % 32)
	if d == 2 {
		goto S
	}
	O = e4 | bH
T:
	if l3 == 0 {
		goto U
	}
	if uint32(l4) < uint32(O) {
		goto V
	}
	e5 = 0
	if l5 == e5 {
		goto W
	}
	bK = e5
	b = l5
X:
	Fn14317(m, b)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	f = Fn14319(m, b)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	g = Fn14319(m, b)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	P = Fn14319(m, b)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	ib = Fn14807(m, l0, l1, f, g, b)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	if ib == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	if d == 4 {
		goto f
	}
	id = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if id == 0 {
		goto f
	}
	ie = *(*int32)(unsafe.Add(a, uint32(l0)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+136))
	ih = m.T0[ig].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, P, g, f, b)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	if ih == 0 {
		goto b
	}
	ij = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ij <= 0 {
		goto Y
	}
	ik = *(*int32)(unsafe.Add(a, uint32(P)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	e6 = il & 1
Z:
	if e6 == 0 {
		goto f
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	in = im + 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(in)
f:
	bL = 0
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = bM - 1
	io = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if io&4 != 0 {
		goto aa
	}
	if bM == 0 {
		goto ab
	}
	iq = *(*int32)(unsafe.Add(a, uint32(f)))
	bY = *(*int32)(unsafe.Add(a, uint32(iq+bN<<2)))
	fp = 0
	fq = 16
	bZ = int32(uint32(bY) >> (uint(fq) % 32))
	if bZ != 0 {
		goto ac
	}
	fr = fp
ad:
	if bZ != 0 {
		goto ae
	}
	b0 = bY
af:
	b1 = int32(uint32(b0) >> 8)
	if b1 != 0 {
		goto ag
	}
	fs = 0
ah:
	if b1 != 0 {
		goto ai
	}
	b2 = b0
aj:
	b3 = int32(uint32(b2) >> 4)
	if b3 != 0 {
		goto ak
	}
	ft = 0
al:
	if b3 != 0 {
		goto am
	}
	b4 = b2
an:
	b5 = int32(uint32(b4) >> 2)
	if b5 != 0 {
		goto ao
	}
	fu = 0
ap:
	if b5 != 0 {
		goto aq
	}
	fv = b4
ar:
	b6 = bN<<5 | base.B2i32(bY != fp) | fr | fs | ft | fu + base.B2i32(1 < uint32(fv))
q:
	fw = base.I32_div_s(b6+7, int32(-8))
	t = fw + j
	if uint32(j) < uint32(t) {
		goto as
	}
	if t != 0 {
		goto at
	}
	b7 = 1
au:
	fx = b7 + l3
	fy = 0
	b8 = Fn14336(m, f)
	a = m.M
	u = base.I32_div_s(b8+7, int32(8))
	fz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if fz == fy {
		goto av
	}
	if uint32(b8+14) < 15 {
		goto aw
	}
	fA = 1
	fB = 0
	ir = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fC = 2
	b9 = fB - ir<<(uint(fC)%32)
	v = fB
	ca = u
	fD = fy
ax:
	fE = 31
	is = *(*int32)(unsafe.Add(a, uint32(f)))
	it = *(*int32)(unsafe.Add(a, uint32(is+v&-4)))
	fF = 255
	fG = b9 >> (uint(fE) % 32) & int32(uint32(it)>>(uint(v<<3)%32)) & fF
	fH = fG + fD
	*(*uint8)(unsafe.Add(a, uint32(ca+(fx-fA)))) = uint8(fH)
	fI = 1
	fJ = ca - fI
	if fJ != 0 {
		b9 = b9 + fI
		v = int32(uint32(v+(fA-fz<<(uint(fC)%32)))>>(uint(fE)%32)) + v
		ca = fJ
		fD = base.B2i32(uint32(fH&fF) < uint32(fG))
		goto ax
	}
ay:
	w = u
g:
	if N != b7+w {
		goto az
	}
	if 4 <= uint32(d) {
		goto aA
	}
	gp = N
aB:
	if gp != O {
		goto aC
	}
	if b != 0 {
		goto aD
	}
r:
	gy = bK
aE:
	Fn14316(m, gy)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	gz = O
aF:
	Z = gz
h:
	return Z
N:
	if int32(1)<<(uint(d)%32)&84 != 0 {
		goto aG
	}
	cW = 0
aH:
	if cW == 0 {
		goto aI
	}
	gZ = Fn14808(m, l0, l1)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if gZ != 0 {
		goto aJ
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ad = ac - 1
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if g5&4 != 0 {
		goto aK
	}
	if ac == 0 {
		goto aL
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l)))
	ao = *(*int32)(unsafe.Add(a, uint32(g7+ad<<2)))
	dg = 0
	dh = 16
	ap = int32(uint32(ao) >> (uint(dh) % 32))
	if ap != 0 {
		goto aM
	}
	di = dg
aN:
	if ap != 0 {
		goto aO
	}
	aq = ao
aP:
	ar = int32(uint32(aq) >> 8)
	if ar != 0 {
		goto aQ
	}
	dj = 0
aR:
	if ar != 0 {
		goto aS
	}
	as = aq
aT:
	at = int32(uint32(as) >> 4)
	if at != 0 {
		goto aU
	}
	dk = 0
aV:
	if at != 0 {
		goto aW
	}
	au = as
aX:
	av = int32(uint32(au) >> 2)
	if av != 0 {
		goto aY
	}
	dl = 0
aZ:
	if av != 0 {
		goto a0
	}
	dm = au
a1:
	aw = ad<<5 | base.B2i32(ao != dg) | di | dj | dk | dl + base.B2i32(1 < uint32(dm))
s:
	i = base.I32_div_s(aw+7, int32(8))
	ax = 1
	A = i + ax
	dn = i << (uint(ax) % 32)
	if d == 2 {
		goto a2
	}
	B = dn | ax
a3:
	if l3 == 0 {
		goto a4
	}
	if uint32(l4) < uint32(B) {
		goto a5
	}
	do = 0
	if l5 == do {
		goto a6
	}
	aA = do
	c = l5
a7:
	Fn14317(m, c)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	h = Fn14319(m, c)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	e = Fn14319(m, c)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	hg = Fn14807(m, l0, l1, h, e, c)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	if hg == 0 {
		goto i
	}
	switch d - 2 {
	case 0, 4:
		goto a8
	default:
		dq = d
	}
a9:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(dq)
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = aC - 1
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if hl&4 != 0 {
		goto ba
	}
	if aC == 0 {
		goto bb
	}
	hn = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(hn+aD<<2)))
	dJ = 0
	dK = 16
	aP = int32(uint32(aO) >> (uint(dK) % 32))
	if aP != 0 {
		goto bc
	}
	dL = dJ
bd:
	if aP != 0 {
		goto be
	}
	aQ = aO
bf:
	aR = int32(uint32(aQ) >> 8)
	if aR != 0 {
		goto bg
	}
	dM = 0
bh:
	if aR != 0 {
		goto bi
	}
	aS = aQ
bj:
	aT = int32(uint32(aS) >> 4)
	if aT != 0 {
		goto bk
	}
	dN = 0
bl:
	if aT != 0 {
		goto bm
	}
	aU = aS
bn:
	aV = int32(uint32(aU) >> 2)
	if aV != 0 {
		goto bo
	}
	dO = 0
bp:
	if aV != 0 {
		goto bq
	}
	dP = aU
br:
	aW = aD<<5 | base.B2i32(aO != dJ) | dL | dM | dN | dO + base.B2i32(1 < uint32(dP))
t:
	dQ = base.I32_div_s(aW+7, int32(-8))
	n = dQ + i
	if uint32(i) < uint32(n) {
		goto bs
	}
	if n != 0 {
		goto bt
	}
	aX = 1
bu:
	dR = aX + l3
	dS = 0
	aY = Fn14336(m, h)
	a = m.M
	o = base.I32_div_s(aY+7, int32(8))
	dT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dT == dS {
		goto bv
	}
	if uint32(aY+14) < 15 {
		goto bw
	}
	dU = 1
	dV = 0
	ho = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dW = 2
	aZ = dV - ho<<(uint(dW)%32)
	p = dV
	a0 = o
	dX = dS
bx:
	dY = 31
	hp = *(*int32)(unsafe.Add(a, uint32(h)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp+p&-4)))
	dZ = 255
	d0 = aZ >> (uint(dY) % 32) & int32(uint32(hq)>>(uint(p<<3)%32)) & dZ
	d1 = d0 + dX
	*(*uint8)(unsafe.Add(a, uint32(a0+(dR-dU)))) = uint8(d1)
	d2 = 1
	d3 = a0 - d2
	if d3 != 0 {
		aZ = aZ + d2
		p = int32(uint32(p+(dU-dT<<(uint(dW)%32)))>>(uint(dY)%32)) + p
		a0 = d3
		dX = base.B2i32(uint32(d1&dZ) < uint32(d0))
		goto bx
	}
by:
	q = o
j:
	if A != aX+q {
		goto bz
	}
	switch d - 4 {
	case 0, 2:
		goto bA
	default:
		eI = A
	}
bB:
	if eI != B {
		goto bC
	}
	if c != 0 {
		goto bD
	}
u:
	eR = aA
bE:
	Fn14316(m, eR)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	eS = B
bF:
	L = eS
k:
	return L
v:
	L = 0
	goto k
l:
	Fn14316(m, bF)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	goto v
aG:
	cW = base.B2i32(uint32(d) <= 6)
	goto aH
aI:
	Fn14959(m)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	Fn14960(m, 8976526, 172, 8488025)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 16, 104, aa, aa)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	bF = aa
	goto l
i:
	if c != 0 {
		goto bG
	}
w:
	bF = aA
	goto l
c:
	Fn14959(m)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	Fn14960(m, 8976526, I, 8488025)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	eT = 0
	Fn14961(m, 16, 786691, eT, eT)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto i
aJ:
	if l3 == 0 {
		eS = 1
		goto bF
	}
	if l4 != 0 {
		g4 = 0
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(g4)
		L = 1
		goto k
	}
	Fn14959(m)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	Fn14960(m, 8976526, 180, 8488025)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	cX = 0
	Fn14961(m, 16, 100, cX, cX)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	L = 0
	goto k
aK:
	cY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < cY {
		goto bH
	}
	de = ab
bI:
	if ac != 0 {
		goto bJ
	}
	df = 0
bK:
	aw = df
	goto s
bH:
	g6 = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = g6
	z = ad
	cZ = ab
	c0 = cY
	c1 = ab
bL:
	if z != 0 {
		goto bM
	}
	af = -1
bN:
	c2 = 0
	c3 = 16
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	ah = int32(uint32(ag) >> (uint(c3) % 32))
	if ah != 0 {
		goto bO
	}
	c4 = c2
bP:
	c5 = 0
	if ah != 0 {
		goto bQ
	}
	ai = ag
bR:
	aj = int32(uint32(ai) >> 8)
	if aj != 0 {
		goto bS
	}
	c6 = c5
bT:
	if aj != 0 {
		goto bU
	}
	ak = ai
bV:
	al = int32(uint32(ak) >> 4)
	if al != 0 {
		goto bW
	}
	c7 = 0
bX:
	if al != 0 {
		goto bY
	}
	am = ak
bZ:
	an = int32(uint32(am) >> 2)
	if an != 0 {
		goto b0
	}
	c8 = 0
b1:
	if an != 0 {
		goto b2
	}
	c9 = am
b3:
	if z != 0 {
		goto b4
	}
	da = c4 | base.B2i32(ag != c5) | c6 | c7 | c8 + base.B2i32(1 < uint32(c9))
b5:
	db = (af^-1)&32 + cZ + da
	dc = 1
	dd = c0 - dc
	if dd != 0 {
		ae = ae + 4
		z = z - dc
		cZ = db
		c0 = dd
		c1 = af
		goto bL
	}
	de = db
	goto bI
bM:
	af = c1
	goto bN
bO:
	c4 = c3
	goto bP
bQ:
	ai = ah
	goto bR
bS:
	c6 = 8
	goto bT
bU:
	ak = aj
	goto bV
bW:
	c7 = 4
	goto bX
bY:
	am = al
	goto bZ
b0:
	c8 = 2
	goto b1
b2:
	c9 = an
	goto b3
b4:
	da = c2
	goto b5
bJ:
	df = de
	goto bK
aL:
	aw = 0
	goto s
aM:
	di = dh
	goto aN
aO:
	aq = ap
	goto aP
aQ:
	dj = 8
	goto aR
aS:
	as = ar
	goto aT
aU:
	dk = 4
	goto aV
aW:
	au = at
	goto aX
aY:
	dl = 2
	goto aZ
a0:
	dm = av
	goto a1
a2:
	B = A
	goto a3
a4:
	eR = 0
	goto bE
a5:
	Fn14959(m)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	Fn14960(m, 8976526, 195, 8488025)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ay = 0
	Fn14961(m, 16, 100, ay, ay)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	bF = ay
	goto l
a6:
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	az = Fn14312(m, hb)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if az == 0 {
		goto v
	}
	aA = az
	c = az
	goto a7
a8:
	hi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hi <= 0 {
		goto b6
	}
	hj = *(*int32)(unsafe.Add(a, uint32(e)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	dp = hk & 1
b7:
	dq = d | base.B2i32(dp != 0)
	goto a9
b6:
	dp = 0
	goto b7
ba:
	dr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < dr {
		goto b8
	}
	dH = aB
b9:
	if aC != 0 {
		goto ca
	}
	dI = 0
cb:
	aW = dI
	goto t
b8:
	hm = *(*int32)(unsafe.Add(a, uint32(h)))
	aE = hm
	C = aD
	ds = aB
	dt = dr
	du = aB
cc:
	if C != 0 {
		goto cd
	}
	aF = -1
ce:
	dv = 0
	dw = 16
	aG = *(*int32)(unsafe.Add(a, uint32(aE)))
	aH = int32(uint32(aG) >> (uint(dw) % 32))
	if aH != 0 {
		goto cf
	}
	dx = dv
cg:
	dy = 0
	if aH != 0 {
		goto ch
	}
	aI = aG
ci:
	aJ = int32(uint32(aI) >> 8)
	if aJ != 0 {
		goto cj
	}
	dz = dy
ck:
	if aJ != 0 {
		goto cl
	}
	aK = aI
cm:
	aL = int32(uint32(aK) >> 4)
	if aL != 0 {
		goto cn
	}
	dA = 0
co:
	if aL != 0 {
		goto cp
	}
	aM = aK
cq:
	aN = int32(uint32(aM) >> 2)
	if aN != 0 {
		goto cr
	}
	dB = 0
cs:
	if aN != 0 {
		goto ct
	}
	dC = aM
cu:
	if C != 0 {
		goto cv
	}
	dD = dx | base.B2i32(aG != dy) | dz | dA | dB + base.B2i32(1 < uint32(dC))
cw:
	dE = (aF^-1)&32 + ds + dD
	dF = 1
	dG = dt - dF
	if dG != 0 {
		aE = aE + 4
		C = C - dF
		ds = dE
		dt = dG
		du = aF
		goto cc
	}
	dH = dE
	goto b9
cd:
	aF = du
	goto ce
cf:
	dx = dw
	goto cg
ch:
	aI = aH
	goto ci
cj:
	dz = 8
	goto ck
cl:
	aK = aJ
	goto cm
cn:
	dA = 4
	goto co
cp:
	aM = aL
	goto cq
cr:
	dB = 2
	goto cs
ct:
	dC = aN
	goto cu
cv:
	dD = dv
	goto cw
ca:
	dI = dH
	goto cb
bb:
	aW = 0
	goto t
bc:
	dL = dK
	goto bd
be:
	aQ = aP
	goto bf
bg:
	dM = 8
	goto bh
bi:
	aS = aR
	goto bj
bk:
	dN = 4
	goto bl
bm:
	aU = aT
	goto bn
bo:
	dO = 2
	goto bp
bq:
	dP = aV
	goto br
bs:
	I = 226
	goto c
bt:
	if n != 0 {
		goto cx
	}
cy:
	aX = n + 1
	goto bu
cx:
	base.MemoryFill(m, l3+1, int32(0), n)
	goto cy
bv:
	if uint32(aY+14) < 15 {
		goto cz
	}
	if o == 0 {
		goto by
	}
	base.MemoryFill(m, dR, int32(0), o)
	q = o
	goto j
cz:
	q = 0
	goto j
bw:
	q = 0
	goto j
bz:
	I = 236
	goto c
bA:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = a2 - 1
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if hr&4 != 0 {
		goto cA
	}
	if a2 == 0 {
		goto cB
	}
	ht = *(*int32)(unsafe.Add(a, uint32(e)))
	be = *(*int32)(unsafe.Add(a, uint32(ht+a3<<2)))
	em = 0
	en = 16
	bf = int32(uint32(be) >> (uint(en) % 32))
	if bf != 0 {
		goto cC
	}
	eo = em
cD:
	if bf != 0 {
		goto cE
	}
	bg = be
cF:
	bh = int32(uint32(bg) >> 8)
	if bh != 0 {
		goto cG
	}
	ep = 0
cH:
	if bh != 0 {
		goto cI
	}
	bi = bg
cJ:
	bj = int32(uint32(bi) >> 4)
	if bj != 0 {
		goto cK
	}
	eq = 0
cL:
	if bj != 0 {
		goto cM
	}
	bk = bi
cN:
	bl = int32(uint32(bk) >> 2)
	if bl != 0 {
		goto cO
	}
	er = 0
cP:
	if bl != 0 {
		goto cQ
	}
	es = bk
cR:
	bm = a3<<5 | base.B2i32(be != em) | eo | ep | eq | er + base.B2i32(1 < uint32(es))
x:
	et = base.I32_div_s(bm+7, int32(-8))
	E = et + i
	if uint32(i) < uint32(E) {
		goto cS
	}
	if E != 0 {
		goto cT
	}
	bn = A
cU:
	ev = l3 + bn
	ew = 0
	bo = Fn14336(m, e)
	a = m.M
	r = base.I32_div_s(bo+7, int32(8))
	ex = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ex == ew {
		goto cV
	}
	if uint32(bo+14) < 15 {
		goto cW
	}
	ey = 1
	ez = 0
	hu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eA = 2
	bp = ez - hu<<(uint(eA)%32)
	s = ez
	bq = r
	eB = ew
cX:
	eC = 31
	hv = *(*int32)(unsafe.Add(a, uint32(e)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv+s&-4)))
	eD = 255
	eE = bp >> (uint(eC) % 32) & int32(uint32(hw)>>(uint(s<<3)%32)) & eD
	eF = eE + eB
	*(*uint8)(unsafe.Add(a, uint32(bq+(ev-ey)))) = uint8(eF)
	eG = 1
	eH = bq - eG
	if eH != 0 {
		bp = bp + eG
		s = int32(uint32(s+(ey-ex<<(uint(eA)%32)))>>(uint(eC)%32)) + s
		bq = eH
		eB = base.B2i32(uint32(eF&eD) < uint32(eE))
		goto cX
	}
cY:
	F = r
m:
	eI = F + bn
	goto bB
cA:
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < d4 {
		goto cZ
	}
	ek = a1
c0:
	if a2 != 0 {
		goto c1
	}
	el = 0
c2:
	bm = el
	goto x
cZ:
	hs = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = hs
	D = a3
	d5 = a1
	d6 = d4
	d7 = a1
c3:
	if D != 0 {
		goto c4
	}
	a5 = -1
c5:
	d8 = 0
	d9 = 16
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a7 = int32(uint32(a6) >> (uint(d9) % 32))
	if a7 != 0 {
		goto c6
	}
	ea = d8
c7:
	eb = 0
	if a7 != 0 {
		goto c8
	}
	a8 = a6
c9:
	a9 = int32(uint32(a8) >> 8)
	if a9 != 0 {
		goto da
	}
	ec = eb
db:
	if a9 != 0 {
		goto dc
	}
	ba = a8
dd:
	bb = int32(uint32(ba) >> 4)
	if bb != 0 {
		goto de
	}
	ed = 0
df:
	if bb != 0 {
		goto dg
	}
	bc = ba
dh:
	bd = int32(uint32(bc) >> 2)
	if bd != 0 {
		goto di
	}
	ee = 0
dj:
	if bd != 0 {
		goto dk
	}
	ef = bc
dl:
	if D != 0 {
		goto dm
	}
	eg = ea | base.B2i32(a6 != eb) | ec | ed | ee + base.B2i32(1 < uint32(ef))
dn:
	eh = (a5^-1)&32 + d5 + eg
	ei = 1
	ej = d6 - ei
	if ej != 0 {
		a4 = a4 + 4
		D = D - ei
		d5 = eh
		d6 = ej
		d7 = a5
		goto c3
	}
	ek = eh
	goto c0
c4:
	a5 = d7
	goto c5
c6:
	ea = d9
	goto c7
c8:
	a8 = a7
	goto c9
da:
	ec = 8
	goto db
dc:
	ba = a9
	goto dd
de:
	ed = 4
	goto df
dg:
	bc = bb
	goto dh
di:
	ee = 2
	goto dj
dk:
	ef = bd
	goto dl
dm:
	eg = d8
	goto dn
c1:
	el = ek
	goto c2
cB:
	bm = 0
	goto x
cC:
	eo = en
	goto cD
cE:
	bg = bf
	goto cF
cG:
	ep = 8
	goto cH
cI:
	bi = bh
	goto cJ
cK:
	eq = 4
	goto cL
cM:
	bk = bj
	goto cN
cO:
	er = 2
	goto cP
cQ:
	es = bl
	goto cR
cS:
	I = 244
	goto c
cT:
	eu = dQ + q
	if E != 0 {
		goto do
	}
dp:
	bn = et + eu + dn + 1
	goto cU
do:
	base.MemoryFill(m, eu+l3+i+1, int32(0), E)
	goto dp
cV:
	if uint32(bo+14) < 15 {
		goto dq
	}
	if r == 0 {
		goto cY
	}
	base.MemoryFill(m, ev, int32(0), r)
	F = r
	goto m
dq:
	F = 0
	goto m
cW:
	F = 0
	goto m
bC:
	I = 256
	goto c
bD:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eJ != 0 {
		goto dr
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eK = hx - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eK
	br = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(hy+eK<<2)))
	if uint32(br) <= uint32(G) {
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = br - G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eL - H
	bs = 1
	bt = (eL - bs) & 15
	if H&bs == 0 {
		bu = H
		bv = bt
		goto z
	}
	eM = 1
	eN = H - eM
	if bt != 0 {
		bu = eN
		bv = bt - eM
		goto z
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hA
	bu = eN
	bv = 15
z:
	if br == G+bs {
		goto y
	}
	bw = bv
	eO = bu
ds:
	if bw == 0 {
		goto dt
	}
	bx = bw - 1
du:
	if bx != 0 {
		goto dv
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hE
	eP = 15
dw:
	eQ = eO - 2
	if eQ != 0 {
		bw = eP
		eO = eQ
		goto ds
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	goto u
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eJ - 1
	goto u
dt:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hC
	bx = 15
	goto du
dv:
	eP = bx - 1
	goto dw
bG:
	eU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eU != 0 {
		goto dx
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eV = hJ - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eV
	by = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(hK+eV<<2)))
	if uint32(by) <= uint32(J) {
		goto A
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = by - J
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eW - K
	bz = 1
	bA = (eW - bz) & 15
	if K&bz == 0 {
		bB = K
		bC = bA
		goto B
	}
	eX = 1
	eY = K - eX
	if bA != 0 {
		bB = eY
		bC = bA - eX
		goto B
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hM
	bB = eY
	bC = 15
B:
	if by == J+bz {
		goto A
	}
	bD = bC
	eZ = bB
dy:
	if bD == 0 {
		goto dz
	}
	bE = bD - 1
dA:
	if bE != 0 {
		goto dB
	}
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hQ
	e0 = 15
dC:
	e1 = eZ - 2
	if e1 != 0 {
		bD = e0
		eZ = e1
		goto dy
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	goto w
dx:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eU - 1
	goto w
dz:
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hO
	bE = 15
	goto dA
dB:
	e0 = bE - 1
	goto dC
C:
	Z = 0
	goto h
n:
	Fn14316(m, cP)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	goto C
O:
	e2 = base.B2i32(uint32(d) <= 6)
	goto P
Q:
	Fn14959(m)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	Fn14960(m, 8976565, 141, 8488054)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	bG = 0
	Fn14961(m, 16, 104, bG, bG)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	cP = bG
	goto n
b:
	if b != 0 {
		goto dD
	}
D:
	cP = bK
	goto n
d:
	Fn14959(m)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	Fn14960(m, 8976565, W, 8488054)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	gA = 0
	Fn14961(m, 16, 786691, gA, gA)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto b
R:
	if l3 == 0 {
		gz = 1
		goto aF
	}
	if l4 != 0 {
		h0 = 0
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(h0)
		Z = 1
		goto h
	}
	Fn14959(m)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	Fn14960(m, 8976565, 149, 8488054)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	e3 = 0
	Fn14961(m, 16, 100, e3, e3)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	Z = 0
	goto h
S:
	O = N
	goto T
U:
	gy = 0
	goto aE
V:
	Fn14959(m)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	Fn14960(m, 8976565, 164, 8488054)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	bI = 0
	Fn14961(m, 16, 100, bI, bI)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	cP = bI
	goto n
W:
	bJ = Fn14313(m)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	if bJ == 0 {
		goto C
	}
	bK = bJ
	b = bJ
	goto X
Y:
	e6 = 0
	goto Z
aa:
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < e7 {
		goto dE
	}
	fn = bL
dF:
	if bM != 0 {
		goto dG
	}
	fo = 0
dH:
	b6 = fo
	goto q
dE:
	ip = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = ip
	Q = bN
	e8 = bL
	e9 = e7
	fa = bL
dI:
	if Q != 0 {
		goto dJ
	}
	bP = -1
dK:
	fb = 0
	fc = 16
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	bR = int32(uint32(bQ) >> (uint(fc) % 32))
	if bR != 0 {
		goto dL
	}
	fd = fb
dM:
	fe = 0
	if bR != 0 {
		goto dN
	}
	bS = bQ
dO:
	bT = int32(uint32(bS) >> 8)
	if bT != 0 {
		goto dP
	}
	ff = fe
dQ:
	if bT != 0 {
		goto dR
	}
	bU = bS
dS:
	bV = int32(uint32(bU) >> 4)
	if bV != 0 {
		goto dT
	}
	fg = 0
dU:
	if bV != 0 {
		goto dV
	}
	bW = bU
dW:
	bX = int32(uint32(bW) >> 2)
	if bX != 0 {
		goto dX
	}
	fh = 0
dY:
	if bX != 0 {
		goto dZ
	}
	fi = bW
d0:
	if Q != 0 {
		goto d1
	}
	fj = fd | base.B2i32(bQ != fe) | ff | fg | fh + base.B2i32(1 < uint32(fi))
d2:
	fk = (bP^-1)&32 + e8 + fj
	fl = 1
	fm = e9 - fl
	if fm != 0 {
		bO = bO + 4
		Q = Q - fl
		e8 = fk
		e9 = fm
		fa = bP
		goto dI
	}
	fn = fk
	goto dF
dJ:
	bP = fa
	goto dK
dL:
	fd = fc
	goto dM
dN:
	bS = bR
	goto dO
dP:
	ff = 8
	goto dQ
dR:
	bU = bT
	goto dS
dT:
	fg = 4
	goto dU
dV:
	bW = bV
	goto dW
dX:
	fh = 2
	goto dY
dZ:
	fi = bX
	goto d0
d1:
	fj = fb
	goto d2
dG:
	fo = fn
	goto dH
ab:
	b6 = 0
	goto q
ac:
	fr = fq
	goto ad
ae:
	b0 = bZ
	goto af
ag:
	fs = 8
	goto ah
ai:
	b2 = b1
	goto aj
ak:
	ft = 4
	goto al
am:
	b4 = b3
	goto an
ao:
	fu = 2
	goto ap
aq:
	fv = b5
	goto ar
as:
	W = 199
	goto d
at:
	if t != 0 {
		goto d3
	}
d4:
	b7 = t + 1
	goto au
d3:
	base.MemoryFill(m, l3+1, int32(0), t)
	goto d4
av:
	if uint32(b8+14) < 15 {
		goto d5
	}
	if u == 0 {
		goto ay
	}
	base.MemoryFill(m, fx, int32(0), u)
	w = u
	goto g
d5:
	w = 0
	goto g
aw:
	w = 0
	goto g
az:
	W = 209
	goto d
aA:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = cc - 1
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if iu&4 != 0 {
		goto d6
	}
	if cc == 0 {
		goto d7
	}
	iw = *(*int32)(unsafe.Add(a, uint32(g)))
	co = *(*int32)(unsafe.Add(a, uint32(iw+cd<<2)))
	f2 = 0
	f3 = 16
	cp = int32(uint32(co) >> (uint(f3) % 32))
	if cp != 0 {
		goto d8
	}
	f4 = f2
d9:
	if cp != 0 {
		goto ea
	}
	cq = co
eb:
	cr = int32(uint32(cq) >> 8)
	if cr != 0 {
		goto ec
	}
	f5 = 0
ed:
	if cr != 0 {
		goto ee
	}
	cs = cq
ef:
	ct = int32(uint32(cs) >> 4)
	if ct != 0 {
		goto eg
	}
	f6 = 0
eh:
	if ct != 0 {
		goto ei
	}
	cu = cs
ej:
	cv = int32(uint32(cu) >> 2)
	if cv != 0 {
		goto ek
	}
	f7 = 0
el:
	if cv != 0 {
		goto em
	}
	f8 = cu
en:
	cw = cd<<5 | base.B2i32(co != f2) | f4 | f5 | f6 | f7 + base.B2i32(1 < uint32(f8))
E:
	f9 = base.I32_div_s(cw+7, int32(-8))
	S = f9 + j
	if uint32(j) < uint32(S) {
		goto eo
	}
	if S != 0 {
		goto ep
	}
	cx = N
eq:
	gb = l3 + cx
	gc = 0
	cy = Fn14336(m, g)
	a = m.M
	x = base.I32_div_s(cy+7, int32(8))
	gd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gd == gc {
		goto er
	}
	if uint32(cy+14) < 15 {
		goto es
	}
	ge = 1
	gf = 0
	ix = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gg = 2
	cz = gf - ix<<(uint(gg)%32)
	y = gf
	cA = x
	gh = gc
et:
	gi = 31
	iy = *(*int32)(unsafe.Add(a, uint32(g)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy+y&-4)))
	gj = 255
	gk = cz >> (uint(gi) % 32) & int32(uint32(iz)>>(uint(y<<3)%32)) & gj
	gl = gk + gh
	*(*uint8)(unsafe.Add(a, uint32(cA+(gb-ge)))) = uint8(gl)
	gm = 1
	gn = cA - gm
	if gn != 0 {
		cz = cz + gm
		y = int32(uint32(y+(ge-gd<<(uint(gg)%32)))>>(uint(gi)%32)) + y
		cA = gn
		gh = base.B2i32(uint32(gl&gj) < uint32(gk))
		goto et
	}
eu:
	T = x
o:
	gp = T + cx
	goto aB
d6:
	fK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < fK {
		goto ev
	}
	f0 = cb
ew:
	if cc != 0 {
		goto ex
	}
	f1 = 0
ey:
	cw = f1
	goto E
ev:
	iv = *(*int32)(unsafe.Add(a, uint32(g)))
	ce = iv
	R = cd
	fL = cb
	fM = fK
	fN = cb
ez:
	if R != 0 {
		goto eA
	}
	cf = -1
eB:
	fO = 0
	fP = 16
	cg = *(*int32)(unsafe.Add(a, uint32(ce)))
	ch = int32(uint32(cg) >> (uint(fP) % 32))
	if ch != 0 {
		goto eC
	}
	fQ = fO
eD:
	fR = 0
	if ch != 0 {
		goto eE
	}
	ci = cg
eF:
	cj = int32(uint32(ci) >> 8)
	if cj != 0 {
		goto eG
	}
	fS = fR
eH:
	if cj != 0 {
		goto eI
	}
	ck = ci
eJ:
	cl = int32(uint32(ck) >> 4)
	if cl != 0 {
		goto eK
	}
	fT = 0
eL:
	if cl != 0 {
		goto eM
	}
	cm = ck
eN:
	cn = int32(uint32(cm) >> 2)
	if cn != 0 {
		goto eO
	}
	fU = 0
eP:
	if cn != 0 {
		goto eQ
	}
	fV = cm
eR:
	if R != 0 {
		goto eS
	}
	fW = fQ | base.B2i32(cg != fR) | fS | fT | fU + base.B2i32(1 < uint32(fV))
eT:
	fX = (cf^-1)&32 + fL + fW
	fY = 1
	fZ = fM - fY
	if fZ != 0 {
		ce = ce + 4
		R = R - fY
		fL = fX
		fM = fZ
		fN = cf
		goto ez
	}
	f0 = fX
	goto ew
eA:
	cf = fN
	goto eB
eC:
	fQ = fP
	goto eD
eE:
	ci = ch
	goto eF
eG:
	fS = 8
	goto eH
eI:
	ck = cj
	goto eJ
eK:
	fT = 4
	goto eL
eM:
	cm = cl
	goto eN
eO:
	fU = 2
	goto eP
eQ:
	fV = cn
	goto eR
eS:
	fW = fO
	goto eT
ex:
	f1 = f0
	goto ey
d7:
	cw = 0
	goto E
d8:
	f4 = f3
	goto d9
ea:
	cq = cp
	goto eb
ec:
	f5 = 8
	goto ed
ee:
	cs = cr
	goto ef
eg:
	f6 = 4
	goto eh
ei:
	cu = ct
	goto ej
ek:
	f7 = 2
	goto el
em:
	f8 = cv
	goto en
eo:
	W = 217
	goto d
ep:
	ga = fw + w
	if S != 0 {
		goto eU
	}
eV:
	cx = f9 + ga + e4 + 1
	goto eq
eU:
	base.MemoryFill(m, ga+l3+j+1, int32(0), S)
	goto eV
er:
	if uint32(cy+14) < 15 {
		goto eW
	}
	if x == 0 {
		goto eu
	}
	base.MemoryFill(m, gb, int32(0), x)
	T = x
	goto o
eW:
	T = 0
	goto o
es:
	T = 0
	goto o
aC:
	W = 229
	goto d
aD:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if gq != 0 {
		goto eX
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gr = iA - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gr
	cB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	iB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = *(*int32)(unsafe.Add(a, uint32(iB+gr<<2)))
	if uint32(cB) <= uint32(U) {
		goto F
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = cB - U
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gs - V
	cC = 1
	cD = (gs - cC) & 15
	if V&cC == 0 {
		cE = V
		cF = cD
		goto G
	}
	gt = 1
	gu = V - gt
	if cD != 0 {
		cE = gu
		cF = cD - gt
		goto G
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iD
	cE = gu
	cF = 15
G:
	if cB == U+cC {
		goto F
	}
	cG = cF
	gv = cE
eY:
	if cG == 0 {
		goto eZ
	}
	cH = cG - 1
e0:
	if cH != 0 {
		goto e1
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iH
	gw = 15
e2:
	gx = gv - 2
	if gx != 0 {
		cG = gw
		gv = gx
		goto eY
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	goto r
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gq - 1
	goto r
eZ:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iF
	cH = 15
	goto e0
e1:
	gw = cH - 1
	goto e2
dD:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if gB != 0 {
		goto e3
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gC = iM - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gC
	cI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(iN+gC<<2)))
	if uint32(cI) <= uint32(X) {
		goto H
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = cI - X
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gD - Y
	cJ = 1
	cK = (gD - cJ) & 15
	if Y&cJ == 0 {
		cL = Y
		cM = cK
		goto I
	}
	gE = 1
	gF = Y - gE
	if cK != 0 {
		cL = gF
		cM = cK - gE
		goto I
	}
	iO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iP
	cL = gF
	cM = 15
I:
	if cI == X+cJ {
		goto H
	}
	cN = cM
	gG = cL
e4:
	if cN == 0 {
		goto e5
	}
	cO = cN - 1
e6:
	if cO != 0 {
		goto e7
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iT
	gH = 15
e8:
	gI = gG - 2
	if gI != 0 {
		cN = gH
		gG = gI
		goto e4
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	goto D
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gB - 1
	goto D
e5:
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iR
	cO = 15
	goto e6
e7:
	gH = cO - 1
	goto e8
}
func Fn16132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var f, a7, b, H, a8, a9, ag, ba, ah, bb, bc, ai, bd, be, aj, bf int32
	var ak, bg, bh, al, bi, bj, bk, bl, bm, g, bn, bo, am, bp, e, bq int32
	var v, an, br, bs, bt, bu, w, bv, bw, bx, by, I, bz, bA, ao, bB int32
	var J, ap, bC, aq, bD, bE, bF, bG, bH, bI, bJ, x, ar, as, bK, bL int32
	var bM, at, bN, K, bO, p, au, av, aw, L, bP, ax, ay, N, O, P int32
	var az, bQ, Q, bR, aA, aB, aC, aD, aE, aF, bS, o, bT, R, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, aG, aH, S, aI, T, aJ, b3, i, aK int32
	var c, b4, y, b5, b6, b7, b8, b9, ca, U, cb, cc, cd, ce, d, cf int32
	var z, V, aL, aM, A, aN, h, s, cg, q, B, t, ch, aO, W, aP int32
	var aQ, X, Y, Z, aR, C, u, aS, aT, aU, aV, aW, aa, aX, aY, ci int32
	var cj, aZ, a0, a1, a2, D, ck, E, a3, F, cl, cm, ab, a4, ac, a5 int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, r, ad, ae, cx, cy, a6 int32
	var cz, af, G, cA, cB, j, k, l, n, cC, cD, cE, cF, cG int32
	_ = bL
	f = 0
	a7 = m.G0
	b = a7 - 1120
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1112)) = f
	if l6 == f {
		ak = f
		goto i
	}
	H = Fn15108(m, l6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if H == 0 {
		goto e
	}
	if l6 == 0 {
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	ag = a9
r:
	if ag == 0 {
		goto e
	}
	if l6 == 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	ah = ba
t:
	if 16 < ah {
		goto e
	}
	bb = Fn27955(m, H)
	a = m.M
	if l6 == 0 {
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	ai = bc
v:
	if 4294966270 < uint32(bb+ai<<1-989) {
		ak = H
		goto i
	}
e:
	Fn14959(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn14960(m, 8987103, 342, 8716504)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	aj = 0
	Fn14961(m, 9, 113, aj, aj)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	v = f
f:
	an = 0
	j = an
	k = an
	l = f
	n = v
b:
	Fn15844(m, b+16, 64)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn15844(m, b, 16)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	Fn15059(m, l)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	Fn15844(m, b+80, 1024)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	Fn15843(m, k, n, 8987103, 420)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	m.G0 = b + 1120
	return j
w:
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = e
	if l0 != 0 {
		goto x
	}
	bt = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l5, b+1108, l2)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	w = bt
y:
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = w
	if l6 != 0 {
		goto z
	}
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(aH)
	S = w
	aI = aH
A:
	T = b + 80
	aJ = 0
	b3 = m.G0
	i = b3 - 16
	m.G0 = i
	aK = 524294
	c = Fn15047(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if c == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	y = Fn27955(m, l3)
	a = m.M
	b5 = Fn14242(m, l4, 9293999, 11)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 11 {
		goto d
	}
	b7 = Fn14242(m, l4, l3, y)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != y {
		goto d
	}
	b9 = Fn14242(m, l4, 9343155, 6)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 6 {
		goto d
	}
	if T == 0 {
		goto j
	}
	U = Fn27955(m, T)
	a = m.M
	if U <= 0 {
		goto j
	}
	cb = Fn14242(m, l4, T, U)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != U {
		goto d
	}
	cd = Fn14242(m, l4, 9355080, 1)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd != 1 {
		goto d
	}
j:
	d = Fn15743(m, 1024, 8, 8987103, 661)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if d == 0 {
		goto C
	}
	if 0 < S {
		goto D
	}
	a2 = aJ
E:
	D = 0
	ck = m.G0
	E = ck - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = D
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3 == D {
		ac = D
		goto k
	}
	F = Fn15046(m, c, d, c+4, a3, E+12)
	a = m.M
	if F == 0 {
		ac = D
		goto k
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if cl&1 != 0 {
		goto F
	}
	cm = 10
	*(*uint8)(unsafe.Add(a, uint32(d+F))) = uint8(cm)
	ab = F + 1
G:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+d))) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	ac = ab
k:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ac
	m.G0 = E + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 0 < a5 {
		goto H
	}
l:
	cq = Fn14242(m, l4, 9294925, 9)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq != 9 {
		r = d
		goto c
	}
	cs = Fn14242(m, l4, l3, y)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs != y {
		r = d
		goto c
	}
	cu = Fn14242(m, l4, 9343155, 6)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 6 {
		r = d
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = d
	G = cw + a2
m:
	Fn15048(m, c)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn15843(m, af, 8192, 8987103, 695)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	m.G0 = i + 16
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = G
	j = base.B2i32(0 < G)
	k = e
	l = aI
	n = g
	goto b
i:
	if l0|l1 == 0 {
		goto I
	}
	if l0 != 0 {
		goto J
	}
	bl = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, l5, 0, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	g = bl
K:
	if g <= 0 {
		goto L
	}
	e = Fn15838(m, g+32, 8987103, 359)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if e != 0 {
		goto w
	}
	v = g
	goto f
a:
	return 0
q:
	ag = 0
	goto r
s:
	ah = 0
	goto t
u:
	ai = 0
	goto v
I:
	Fn14959(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn14960(m, 8987103, 348, 8716504)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	al = 0
	Fn14961(m, 15, 109, al, al)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	v = f
	goto f
J:
	bj = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l5, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	g = bj
	goto K
L:
	Fn14959(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn14960(m, 8987103, 354, 8716504)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	am = 0
	Fn14961(m, 9, 524301, am, am)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	v = 0
	goto f
x:
	br = m.T0[l0].(func(*base.Module, int32, int32) int32)(m, l5, b+1108)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	w = br
	goto y
z:
	if l7 != 0 {
		J = l7
		ap = l8
		goto n
	}
	if l9 == 0 {
		goto M
	}
	bx = m.T0[l9].(func(*base.Module, int32, int32, int32, int32) int32)(m, b+80, 1024, 1, l10)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	I = bx
N:
	if 0 < I {
		J = b + 80
		ap = I
		goto n
	}
	Fn14959(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn14960(m, 8987103, 372, 8716504)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ao = 0
	Fn14961(m, 9, 111, ao, ao)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	j = 0
	k = e
	l = f
	n = g
	goto b
n:
	if l6 == 0 {
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	aq = bC
P:
	bD = Fn16295(m, b, aq)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD <= 0 {
		goto Q
	}
	bF = Fn16125(m, l6, 23469684, b, J, ap, b+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto R
	}
	if b+80 == J {
		goto S
	}
T:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(bI)
	bJ = m.G0
	x = bJ - 16
	m.G0 = x
	ar = b + 80
	as = Fn27955(m, ar)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	bL = Fn14270(m, as+ar, 1024-as, 9308546, x)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	m.G0 = x + 16
	at = b + 80
	if l6 == 0 {
		goto U
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l6)+12))
	K = bN
V:
	bO = m.G0
	p = bO - 32
	m.G0 = p
	au = Fn27955(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ak
	av = at + au
	aw = 1024 - au
	L = Fn14270(m, av, aw, 9225791, p+16)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if L <= 0 {
		goto g
	}
	ax = L + av
	ay = aw - L
	if 0 < K {
		goto W
	}
	aE = ay
	aF = ax
X:
	if aE < 2 {
		goto g
	}
	bS = 10
	*(*uint16)(unsafe.Add(a, uint32(aF))) = uint16(bS)
g:
	m.G0 = p + 32
	o = Fn15058(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if o == 0 {
		goto Y
	}
	R = 0
	bU = Fn15070(m, o, l6, b+16, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto Z
	}
	bW = Fn15065(m, o, e, b+1112, e, w)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto aa
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	bZ = Fn15068(m, o, e+bY, b+1116)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto ab
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+1116))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+1112))
	aG = b1 + b2
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = aG
	S = aG
	aI = o
	goto A
M:
	bv = Fn16126(m, b+80, 1024, 1, l10)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	I = bv
	goto N
O:
	aq = 0
	goto P
Q:
	j = 0
	k = e
	l = f
	n = g
	goto b
R:
	j = 0
	k = e
	l = f
	n = g
	goto b
S:
	Fn15844(m, b+80, 1024)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto T
U:
	K = 0
	goto V
W:
	N = b
	O = ay
	P = ax
	az = K
ac:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	Q = Fn14270(m, P, O, 9014780, p)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if Q <= 0 {
		goto g
	}
	aA = 1
	aB = P + Q
	aC = O - Q
	aD = az - aA
	if aD != 0 {
		N = N + aA
		O = aC
		P = aB
		az = aD
		goto ac
	}
	aE = aC
	aF = aB
	goto X
Y:
	j = 0
	k = e
	l = f
	n = g
	goto b
Z:
	j = R
	k = e
	l = o
	n = g
	goto b
aa:
	j = R
	k = e
	l = o
	n = g
	goto b
ab:
	j = R
	k = e
	l = o
	n = g
	goto b
h:
	Fn14959(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	Fn14960(m, 8987103, 693, 8634786)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a6 = 0
	Fn14961(m, 9, ae, a6, a6)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	af = ad
	G = f
	goto m
B:
	ad = 0
	ae = aK
	goto h
c:
	ad = r
	ae = 524320
	goto h
d:
	r = 0
	goto c
C:
	af = 0
	G = f
	goto m
D:
	z = S
	V = 0
	aL = aJ
ad:
	aM = i + 12
	A = V + e
	aN = 5120
	if uint32(aN) <= uint32(z) {
		goto ae
	}
	h = z
af:
	s = 0
	cg = m.G0
	q = cg - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(aM))) = s
	if h <= s {
		aa = s
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	t = 48 - B
	if h < t {
		goto ag
	}
	if B == 0 {
		goto ah
	}
	aO = c + 4
	if t != 0 {
		goto ai
	}
aj:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = W
	aP = Fn15046(m, c, d, aO, 48, q+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	aQ = d + aP
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(W)
	X = aQ
	Y = A + t
	Z = h - t
	aR = aP
ak:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = C
	u = base.I32_rem_s(Z, int32(48))
	aS = Z - u
	aT = Fn15046(m, c, X, Y, aS, q+8)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(X+aT))) = uint8(C)
	aU = aT + aR
	if C <= aU {
		goto al
	}
	aV = C
	aW = s
am:
	*(*int32)(unsafe.Add(a, uint32(aM))) = aW
	aa = aV
o:
	m.G0 = q + 16
	if aa == 0 {
		ad = d
		ae = aK
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aX == 0 {
		goto an
	}
	aY = Fn14242(m, l4, d, aX)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aY != cj {
		r = d
		goto c
	}
	aZ = aY
ao:
	a0 = aZ + aL
	a1 = z - h
	if 0 < a1 {
		z = a1
		V = V + h
		aL = a0
		goto ad
	}
	a2 = a0
	goto E
ae:
	h = aN
	goto af
ag:
	if h != 0 {
		goto ap
	}
aq:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + h
	aa = 1
	goto o
ap:
	base.MemoryCopy(m, c+B+4, A, h)
	goto aq
ah:
	X = d
	Y = A
	Z = h
	aR = s
	goto ak
ai:
	base.MemoryCopy(m, B+aO, A, t)
	goto aj
al:
	if u == 0 {
		goto p
	}
	if u == 0 {
		goto p
	}
	base.MemoryCopy(m, c+4, Y+aS, u)
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	aV = 1
	aW = aU
	goto am
an:
	aZ = 0
	goto ao
F:
	ab = F
	goto G
H:
	cn = Fn14242(m, l4, d, a5)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cn != cp {
		r = d
		goto c
	}
	goto l
	goto l
}
func Fn16205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, ap, b, aq, ar, K, as, l, at, au, av, L, aw, n, ax, ay int32
	var az, N, aA, aB, aC, aD, aE, O, P, aF, Q, R, aG, aH, aI, v int32
	var aJ, aK, aL, S, w, aM, aN, aO, T, aP, aQ, aR, U, o, aS, aT int32
	var x, aU, y, aV, aW, aX, aY, aZ, a0, a1, z, a2, a3, h, a4, a5 int32
	var a6, a7, a8, a9, ba, V, A, W, bb, bc, j, f, bd, X, p, s int32
	var be, bf, bg, e, bh, k, bi, bj, bk, bl, bm, bn, bo, bp, bq, Y int32
	var br, Z, aa, ab, bs, bt, bu, bv, bw, ac, B, bx, by, bz, ad, bA int32
	var bB, bC, bD, ae, af, bE, bF, bG, bH, bI, C, D, bJ, bK, E, bL int32
	var bM, bN, bO, F, bP, t, bQ, bR, bS, ag, bT, ah, bU, bV, bW, bX int32
	var bY, ai, bZ, b0, b1, b2, aj, b3, ak, b4, b5, al, b6, b7, q, b8 int32
	var b9, G, ca, cb, cc, cd, ce, cf, cg, ch, H, ci, cj, i, ck, cl int32
	var cm, cn, co, cp, cq, am, cr, cs, I, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, g, cI, cJ, cK, cL, cM, an, cN int32
	var r, cO, cP, cQ, cR, ao, cS, cT, cU, cV, cW, cX, J, cY, c, cZ int32
	var u int32
	_ = cS
	d = 0
	ap = m.G0
	b = ap - 80
	m.G0 = b
	if l0 == d {
		goto p
	}
	if l0 != 0 {
		goto q
	}
	l = 0
r:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if at == 0 {
		goto s
	}
	n = Fn15015(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if n == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = Fn16077(m, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	switch aC - 21 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	default:
	}
	Fn14959(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn14960(m, 8976244, 826, 8717688)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	al = 0
	Fn14961(m, 33, 112, al, al)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	c = d
b:
	Fn15016(m, n)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	u = c
g:
	m.G0 = b + 80
	return u
p:
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8976244, 747, 8717688)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 33, 143, K, K)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		u = d
		goto g
	}
a:
	return 0
q:
	l = l0 + 24
	goto r
s:
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8976244, 754, 8717688)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 33, 122, L, L)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = d
	goto g
t:
	Fn14959(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn14960(m, 8976244, 760, 8717688)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 33, 524294, N, N)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	u = d
	goto g
c:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cJ = Fn16077(m, cI)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 22 {
		goto i
	}
	cL = Fn16209(m, l0, 2, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		goto i
	}
	c = 1
	goto b
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if q == 0 {
		goto z
	}
	cb = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cc = Fn16077(m, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 21 {
		goto A
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cg = Fn16077(m, cf)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if uint32(cg-21) < 6 {
		i = d
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if H == 0 {
		i = d
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if ci != 4 {
		i = d
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	i = cj
d:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	cn = Fn16077(m, cm)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 21 {
		I = i
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cp == 0 {
		I = i
		goto j
	}
	Fn14084(m, i)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	am = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	*(*int32)(unsafe.Add(a, uint32(cs)+20)) = am
	I = am
j:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = Fn16077(m, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = Fn16206(m, b+8, l1, cw)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto k
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cB = Fn15025(m, cA, b+16, b+12)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		goto k
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cG = Fn14081(m, cE, b+16, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 0 {
		g = I
		goto c
	}
k:
	c = 0
	goto b
e:
	if f == 0 {
		g = j
		goto c
	}
	if f == 0 {
		goto B
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	X = bd
C:
	if X <= 0 {
		g = j
		goto c
	}
	p = d
D:
	s = 0
	if f == s {
		e = s
		goto h
	}
	if p < 0 {
		e = s
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if be <= p {
		e = s
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+p<<2)))
	e = bg
h:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bh == 0 {
		goto l
	}
	k = 0
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = Fn16077(m, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn16206(m, b+8, l1, bk)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		c = k
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bp = Fn15030(m, n, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		c = k
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Y == 0 {
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = br
F:
	if 0 < Z {
		goto G
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+28))
	F = Fn15623(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	if F == 0 {
		c = k
		goto b
	}
	t = Fn15838(m, F, 8976244, 864)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if t == 0 {
		c = k
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if l == 0 {
		goto H
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = bS
I:
	if l == 0 {
		goto J
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = bT
K:
	bU = Fn15627(m, n, t, b+16, bR, ag, ah)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU == 0 {
		goto L
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn14085(m, b0, t, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
l:
	aj = p + 1
	if f == 0 {
		goto M
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = b3
N:
	if aj < ak {
		p = aj
		goto D
	}
	g = j
	goto c
m:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	*(*int32)(unsafe.Add(a, uint32(bc+V))) = A
	j = A
	f = W
	goto e
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if o == 0 {
		goto O
	}
	y = *(*int32)(unsafe.Add(a, uint32(U)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aW = Fn16077(m, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 21 {
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a0 = Fn16077(m, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if uint32(a0-21) < 6 {
		h = d
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if z == 0 {
		h = d
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a2 != 4 {
		h = d
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	h = a3
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	a7 = Fn16077(m, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 21 {
		j = h
		f = y
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a9 == 0 {
		j = h
		f = y
		goto e
	}
	Fn14084(m, h)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	V = 20
	A = 0
	W = y
	goto m
w:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	S = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if S != 0 {
		g = S
		goto c
	}
	w = Fn14086(m, 4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if w == 0 {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = w
	g = w
	goto c
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(O)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if Q != 0 {
		j = Q
		f = P
		goto e
	}
	R = Fn14086(m, 4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if R != 0 {
		V = 8
		A = R
		W = P
		goto m
	}
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8976244, 778, 8717688)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 33, 524301, v, v)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = v
	goto b
u:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = aE
	goto c
Q:
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8976244, 790, 8717688)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 33, 524301, T, T)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = d
	goto b
O:
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8976244, 799, 8717688)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 33, 122, x, x)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = x
	goto b
P:
	aY = *(*int32)(unsafe.Add(a, uint32(o)+20))
	h = aY
	goto f
B:
	X = -1
	goto C
E:
	Z = -1
	goto F
G:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = Fn16813(m, aa, 52, -1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if 0 <= ab {
		goto R
	}
S:
	ac = 0
	B = Fn16918(m, ac, ac)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if B == 0 {
		goto T
	}
	bB = Fn16208(m, e, 52, 23, B)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		goto U
	}
	Fn14521(m, B)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ae = 0
V:
	af = ae
W:
	if af != 0 {
		goto n
	}
	C = 712
	D = 524321
o:
	Fn14959(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn14960(m, 8976244, C, 8991441)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 33, D, E, E)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	c = E
	goto b
X:
	bM = Fn16207(m, e)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != 0 {
		goto l
	}
	c = k
	goto b
n:
	bE = Fn15025(m, n, b+16, b+12)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto Y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bH = Fn16201(m, e, b+16, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto X
	}
	C = 723
	D = 524321
	goto o
R:
	bt = Fn16814(m, aa, ab)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = Fn16822(m, bt, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto n
	}
	goto S
T:
	Fn14959(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn14960(m, 8977748, 114, 8819889)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ad = 0
	Fn14961(m, 33, 524299, ad, ad)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	af = 0
	goto W
U:
	ae = 1
	goto V
Y:
	C = 719
	D = 524294
	goto o
H:
	ag = 0
	goto I
J:
	ah = 0
	goto K
L:
	Fn15841(m, t, 8976244, 870)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14960(m, 8976244, 871, 8717688)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 33, 524294, ai, ai)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	c = k
	goto b
M:
	ak = -1
	goto N
z:
	Fn14959(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn14960(m, 8976244, 813, 8717688)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	G = 0
	Fn14961(m, 33, 122, G, G)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	c = G
	goto b
A:
	ce = *(*int32)(unsafe.Add(a, uint32(q)+20))
	i = ce
	goto d
i:
	if g == 0 {
		goto Z
	}
	an = 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if cN&16 != 0 {
		c = an
		goto b
	}
	r = Fn14254(m, l1, 1025)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if r != 0 {
		goto aa
	}
	Fn14959(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn14960(m, 8976244, 901, 8717688)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 33, 107, J, J)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	c = J
	goto b
Z:
	c = 0
	goto b
aa:
	cP = Fn14237(m, r, 3, 0, b+16)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(r)+28))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = cR | 512
	ao = 0
	cS = Fn14237(m, r, 130, ao, ao)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn14085(m, g, cU, cP)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	c = an
	goto b
}
func Fn18921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, cb, i, bx, by, c, b, r, s, B, C, D, E, t, u, v int32
	var w, x, y, z, A, F, G, H, I, J, K, cc, cd, ce, cf, cg int32
	var ch, bz, bA, ci, aA, bB, cj, bC, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, bD, cw, bE, W, cx, cy, cz, L, N, e, f, g int32
	var h, O, P, Q, R, S, T, U, V, j, k, l, n, o, p, bF int32
	var bG, Z, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, aB int32
	var cN, aC, aD, cO, aE, bH, aF, cP, ai, bI, aG, aH, aI, bJ, aa, aj int32
	var ak, bK, bL, aJ, aK, bM, cQ, al, aL, cR, aM, cS, aN, aO, cT, aP int32
	var bN, aQ, cU, am, bO, aR, aS, aT, bP, ab, an, ao, bQ, bR, aU, aV int32
	var bS, cV, ap, aW, cW, aX, cX, aY, aq, cY, aZ, bT, ae, cZ, bU, a0 int32
	var a1, a2, bV, ac, ar, as, bW, bX, a3, a4, bY, c0, a5, bZ, a6, b0 int32
	var c1, a7, a8, a9, b1, ad, at, au, b2, b3, ba, bb, b4, c2, c3, af int32
	var av, bc, c4, aw, c5, Y, ax, ay, bd, c6, be, c7, X, c8, bf, ah int32
	var az, bg, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, b5, dl int32
	var ag, bh, b6, b7, b8, bi, dm, dn, do, dp, bj, b9, bk, dq, ca, dr int32
	var ds, dt, q int32
	var bl, bm, bn, du, dv, dw, dx, bo, bp, bq, dy, dz, dA, dB, br, bs int64
	var bt, bu, bv, bw, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN int64
	var dO, dP, dQ, dR, dS, dT, dU, dV int64
	d = 0
	cb = m.G0
	i = cb - 304
	m.G0 = i
	if l0 == d {
		goto f
	}
	bx = 1
	if l1 == 0 {
		q = bx
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	if by == 0 {
		q = bx
		goto b
	}
	c = l1
	b = by
	r = 0
	s = d
	B = d
	C = d
	D = d
	E = d
	t = d
	u = d
	v = d
	w = d
	x = d
	y = d
	z = d
	A = d
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
x:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch cc - 98 {
	case 0:
		goto y
	default:
		L = r
		N = s
		e = B
		f = C
		g = D
		h = E
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		V = A
		j = F
		k = G
		l = H
		n = I
		o = J
		p = K
	case 3:
		goto z
	case 9:
		goto A
	case 11:
		goto B
	case 14:
		goto C
	case 16:
		goto D
	case 17:
		goto E
	}
d:
	bF = c + 20
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if bG != 0 {
		c = bF
		b = bG
		r = L
		s = N
		B = e
		C = f
		D = g
		E = h
		t = O
		u = P
		v = Q
		w = R
		x = S
		y = T
		z = U
		A = V
		F = j
		G = k
		H = l
		I = n
		J = o
		K = p
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto F
	}
G:
	if o != 0 {
		goto H
	}
I:
	if l != 0 {
		goto J
	}
K:
	if p != 0 {
		goto L
	}
M:
	if g == 0 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if cM == 0 {
		goto h
	}
	aB = 0
	cN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cN != 5 {
		q = aB
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aD == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(cO) < uint32(aC) {
		q = aB
		goto b
	}
	aE = 0
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bH == aE {
		aL = aE
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if aC != cP {
		aL = aE
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(aF)+40))
	if 0 < bI {
		goto N
	}
O:
	cQ = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	al = aD + cQ
	du = *(*int64)(unsafe.Add(a, uint32(ai)+24))
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(al))) = dx
	aL = 1
l:
	if aL == 0 {
		q = aB
		goto b
	}
h:
	if e == 0 {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if cR == 0 {
		goto i
	}
	aM = 0
	cS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cS != 5 {
		q = aM
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aO == 0 {
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(cT) < uint32(aN) {
		q = aM
		goto b
	}
	aP = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bN == aP {
		aW = aP
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	cU = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if aN != cU {
		aW = aP
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	if 0 < bO {
		goto P
	}
Q:
	cV = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	ap = aO + cV
	dy = *(*int64)(unsafe.Add(a, uint32(am)+24))
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(am)+16))
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(am)+8))
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = dB
	aW = 1
m:
	if aW == 0 {
		q = aM
		goto b
	}
i:
	if f == 0 {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cW == 0 {
		goto j
	}
	aX = 0
	cX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cX != 5 {
		q = aX
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aY
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aq == 0 {
		goto j
	}
	cY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(cY) < uint32(aY) {
		q = aX
		goto b
	}
	aZ = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bT == aZ {
		bd = aZ
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aY != cZ {
		bd = aZ
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if 0 < bU {
		goto R
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = c3
	av = aq + c2
	bc = ae
o:
	c4 = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	aw = av + c4
	dC = *(*int64)(unsafe.Add(a, uint32(af)+24))
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(aw))) = dF
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	Y = av + c5
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dG = *(*int64)(unsafe.Add(a, uint32(ax)+24))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(ax)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = dJ
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	dK = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	*(*int64)(unsafe.Add(a, uint32(Y)+40)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+48)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(ay)+24))
	*(*int64)(unsafe.Add(a, uint32(Y)+56)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(ay)))
	*(*int64)(unsafe.Add(a, uint32(Y)+32)) = dN
	bd = 1
n:
	if bd == 0 {
		q = aX
		goto b
	}
j:
	if h == 0 {
		goto k
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c6 == 0 {
		goto k
	}
	be = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if c7 != 5 {
		q = be
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 64
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if X == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(c8) < 64 {
		q = be
		goto b
	}
	bf = 0
	if l0 == bf {
		bg = bf
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ah == 0 {
		bg = bf
		goto p
	}
	dO = *(*int64)(unsafe.Add(a, uint32(ah)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(ah)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(X))) = dR
	az = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	dS = *(*int64)(unsafe.Add(a, uint32(az)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+40)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(az)+16))
	*(*int64)(unsafe.Add(a, uint32(X)+48)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(az)+24))
	*(*int64)(unsafe.Add(a, uint32(X)+56)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(X)+32)) = dV
	bg = 1
p:
	if bg == 0 {
		q = be
		goto b
	}
k:
	if n != 0 {
		goto S
	}
T:
	if k == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	db = Fn15875(m, i+16, i+48, 256)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto c
	}
	dd = Fn18672(m, i+16)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto c
	}
	if dd == 0 {
		goto g
	}
	df = Fn18667(m, i+16, -1, 23759792, 13)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	if df == 0 {
		goto g
	}
	dh = Fn18673(m, i+16)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto c
	}
	if dh == 0 {
		goto g
	}
	if db&1 == 0 {
		goto g
	}
	dj = Fn15880(m, i+16)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto c
	}
	if dj != 0 {
		goto V
	}
	bk = 0
W:
	Fn15888(m, i+16)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto c
	}
	if bk == 0 {
		goto q
	}
	ca = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if ca == 0 {
		goto q
	}
	dr = Fn15929(m, k, bk, ca)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto c
	}
	if dr == 0 {
		goto f
	}
q:
	q = 1
b:
	m.G0 = i + 304
	return q
f:
	q = 0
	goto b
a:
	L = r
	N = s
	e = B
	f = C
	g = D
	h = E
	O = t
	P = u
	Q = v
	R = w
	S = x
	T = y
	U = z
	V = A
	j = F
	k = G
	l = H
	n = I
	o = J
	p = K
	goto d
e:
	Fn14959(m)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto c
	}
	Fn14960(m, 8964446, W, 8614552)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	Fn14961(m, 57, 252, 8908320, i)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto c
	}
	goto f
E:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cl != 101 {
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch cm - 99 {
	case 0:
		goto X
	default:
		L = r
		N = s
		e = B
		f = C
		g = D
		h = E
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		V = A
		j = F
		k = G
		l = H
		n = I
		o = J
		p = K
		goto d
	case 2:
		goto Y
	}
D:
	ck = Fn27948(m, 8808677, b+1)
	a = m.M
	if ck != 0 {
		goto a
	}
	if w == 0 {
		L = r
		N = s
		e = B
		f = C
		g = D
		h = E
		O = t
		P = u
		Q = v
		R = c
		S = x
		T = y
		U = z
		V = A
		j = F
		k = G
		l = H
		n = c
		o = J
		p = K
		goto d
	}
	W = 204
	goto e
C:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch ch - 114 {
	case 0:
		goto Z
	default:
		L = r
		N = s
		e = B
		f = C
		g = D
		h = E
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		V = A
		j = F
		k = G
		l = H
		n = I
		o = J
		p = K
		goto d
	case 3:
		goto aa
	}
B:
	cg = Fn27948(m, 8772980, b+1)
	a = m.M
	if cg != 0 {
		goto a
	}
	if y == 0 {
		L = r
		N = s
		e = B
		f = C
		g = D
		h = E
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = c
		U = z
		V = A
		j = F
		k = G
		l = c
		n = I
		o = J
		p = K
		goto d
	}
	W = 166
	goto e
A:
	cf = Fn27948(m, 8764930, b+1)
	a = m.M
	if cf != 0 {
		goto a
	}
	if z == 0 {
		L = r
		N = s
		e = B
		f = C
		g = D
		h = E
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = c
		V = A
		j = F
		k = c
		l = H
		n = I
		o = J
		p = K
		goto d
	}
	W = 155
	goto e
z:
	ce = Fn27948(m, 8407715, b+1)
	a = m.M
	if ce != 0 {
		goto a
	}
	if s == 0 {
		L = r
		N = c
		e = c
		f = C
		g = D
		h = E
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		V = A
		j = F
		k = G
		l = H
		n = I
		o = J
		p = K
		goto d
	}
	W = 144
	goto e
y:
	cd = Fn27948(m, 8507876, b+1)
	a = m.M
	if cd != 0 {
		goto a
	}
	if r == 0 {
		L = c
		N = s
		e = B
		f = C
		g = D
		h = E
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		V = A
		j = c
		k = G
		l = H
		n = I
		o = J
		p = K
		goto d
	}
	W = 133
	goto e
aa:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bB != 98 {
		goto ab
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	bC = cj
ac:
	if bC != 0 {
		goto a
	}
	if x == 0 {
		L = r
		N = s
		e = B
		f = C
		g = c
		h = E
		O = t
		P = u
		Q = v
		R = w
		S = c
		T = y
		U = z
		V = A
		j = F
		k = G
		l = H
		n = I
		o = J
		p = K
		goto d
	}
	W = 192
	goto e
Z:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if bz != 105 {
		goto ad
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bA != 118 {
		goto ae
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aA = ci
r:
	if aA != 0 {
		goto a
	}
	if A == 0 {
		L = r
		N = s
		e = B
		f = c
		g = D
		h = E
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		V = c
		j = F
		k = G
		l = H
		n = I
		o = J
		p = K
		goto d
	}
	W = 181
	goto e
ad:
	aA = 105 - bz
	goto r
ae:
	aA = 118 - bA
	goto r
ab:
	bC = 98 - bB
	goto ac
Y:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if bD != 100 {
		goto af
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bE = cw
ag:
	if bE != 0 {
		goto a
	}
	if t == 0 {
		L = r
		N = s
		e = B
		f = C
		g = D
		h = c
		O = c
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		V = A
		j = F
		k = G
		l = H
		n = I
		o = J
		p = K
		goto d
	}
	W = 280
	goto e
X:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if cn != 117 {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if co != 114 {
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if cp != 105 {
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if cq != 116 {
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if cr != 121 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cs != 45 {
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	switch ct - 98 {
	case 0:
		goto ah
	case 1:
	default:
		L = r
		N = s
		e = B
		f = C
		g = D
		h = E
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = z
		V = A
		j = F
		k = G
		l = H
		n = I
		o = J
		p = K
		goto d
	}
	cv = Fn27948(m, 8398961, b+10)
	a = m.M
	if cv != 0 {
		goto a
	}
	if u == 0 {
		L = r
		N = s
		e = B
		f = C
		g = D
		h = E
		O = t
		P = c
		Q = v
		R = w
		S = x
		T = y
		U = z
		V = A
		j = F
		k = G
		l = H
		n = I
		o = J
		p = c
		goto d
	}
	W = 262
	goto e
ah:
	cu = Fn27948(m, 8507876, b+10)
	a = m.M
	if cu != 0 {
		goto a
	}
	if v == 0 {
		L = r
		N = s
		e = B
		f = C
		g = D
		h = E
		O = t
		P = u
		Q = c
		R = w
		S = x
		T = y
		U = z
		V = A
		j = F
		k = G
		l = H
		n = I
		o = c
		p = K
		goto d
	}
	W = 251
	goto e
af:
	bE = 100 - bD
	goto ag
c:
	return 0
F:
	cA = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	cB = Fn15914(m, j, cA)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto c
	}
	if cB == 0 {
		goto f
	}
	goto G
H:
	cD = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	cE = Fn15914(m, o, cD)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	if cE == 0 {
		goto f
	}
	goto I
J:
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	cH = Fn15914(m, l, cG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto c
	}
	if cH == 0 {
		goto f
	}
	goto K
L:
	cJ = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	cK = Fn15909(m, p, cJ)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto c
	}
	if cK == 0 {
		goto f
	}
	goto M
N:
	aG = bH
	aH = bI
	aI = aD
ai:
	bJ = 0
	aa = bJ
	bl = 0
	aj = aI
	ak = bJ
aj:
	bK = aa + 12
	bm = int64(*(*uint16)(unsafe.Add(a, uint32(aG+ak))))
	if aa <= 51 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(aj))) = bm<<(uint(base.I64_extend_i32_u(aa))%64) | bl
	bL = aj + 8
	if bK == 64 {
		goto al
	}
	bn = int64(uint64(bm) >> (uint(base.I64_extend_i32_u(64-aa)) % 64))
	aJ = bL
	aK = aa - 52
s:
	if uint32(ak) < 510 {
		aa = aK
		bl = bn
		aj = aJ
		ak = ak + 2
		goto aj
	}
	bM = 1
	if bM < aH {
		aG = aG + 512
		aH = aH - bM
		aI = aI + 384
		goto ai
	}
	goto O
ak:
	bn = bm<<(uint(base.I64_extend_i32_u(aa))%64) | bl
	aJ = aj
	aK = bK
	goto s
al:
	bn = 0
	aJ = bL
	aK = 0
	goto s
P:
	aR = bN
	aS = bO
	aT = aO
am:
	bP = 0
	ab = bP
	bo = 0
	an = aT
	ao = bP
an:
	bQ = ab + 12
	bp = int64(*(*uint16)(unsafe.Add(a, uint32(aR+ao))))
	if ab <= 51 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(an))) = bp<<(uint(base.I64_extend_i32_u(ab))%64) | bo
	bR = an + 8
	if bQ == 64 {
		goto ap
	}
	bq = int64(uint64(bp) >> (uint(base.I64_extend_i32_u(64-ab)) % 64))
	aU = bR
	aV = ab - 52
t:
	if uint32(ao) < 510 {
		ab = aV
		bo = bq
		an = aU
		ao = ao + 2
		goto an
	}
	bS = 1
	if bS < aS {
		aR = aR + 512
		aS = aS - bS
		aT = aT + 384
		goto am
	}
	goto Q
ao:
	bq = bp<<(uint(base.I64_extend_i32_u(ab))%64) | bo
	aU = an
	aV = bQ
	goto t
ap:
	bq = 0
	aU = bR
	aV = 0
	goto t
R:
	a0 = bT
	a1 = bU
	a2 = aq
aq:
	bV = 0
	ac = bV
	br = 0
	ar = a2
	as = bV
ar:
	bW = ac + 12
	bs = int64(*(*uint16)(unsafe.Add(a, uint32(a0+as))))
	if ac <= 51 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(ar))) = bs<<(uint(base.I64_extend_i32_u(ac))%64) | br
	bX = ar + 8
	if bW == 64 {
		goto at
	}
	bt = int64(uint64(bs) >> (uint(base.I64_extend_i32_u(64-ac)) % 64))
	a3 = bX
	a4 = ac - 52
u:
	if uint32(as) < 510 {
		ac = a4
		br = bt
		ar = a3
		as = as + 2
		goto ar
	}
	bY = 1
	if bY < a1 {
		a0 = a0 + 512
		a1 = a1 - bY
		a2 = a2 + 384
		goto aq
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	a5 = aq + c0
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(a6)+40))
	if b0 <= 0 {
		af = bZ
		av = a5
		bc = a6
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a7 = c1
	a8 = b0
	a9 = a5
au:
	b1 = 0
	ad = b1
	bu = 0
	at = a9
	au = b1
av:
	b2 = ad + 12
	bv = int64(*(*uint16)(unsafe.Add(a, uint32(a7+au))))
	if ad <= 51 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(at))) = bv<<(uint(base.I64_extend_i32_u(ad))%64) | bu
	b3 = at + 8
	if b2 == 64 {
		goto ax
	}
	bw = int64(uint64(bv) >> (uint(base.I64_extend_i32_u(64-ad)) % 64))
	ba = b3
	bb = ad - 52
v:
	if uint32(au) < 510 {
		ad = bb
		bu = bw
		at = ba
		au = au + 2
		goto av
	}
	b4 = 1
	if b4 < a8 {
		a7 = a7 + 512
		a8 = a8 - b4
		a9 = a9 + 384
		goto au
	}
	af = bZ
	av = a5
	bc = a6
	goto o
as:
	bt = bs<<(uint(base.I64_extend_i32_u(ac))%64) | br
	a3 = ar
	a4 = bW
	goto u
at:
	bt = 0
	a3 = bX
	a4 = 0
	goto u
aw:
	bw = bv<<(uint(base.I64_extend_i32_u(ad))%64) | bu
	ba = at
	bb = b2
	goto v
ax:
	bw = 0
	ba = b3
	bb = 0
	goto v
S:
	c9 = Fn15909(m, n, 5)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto c
	}
	if c9 == 0 {
		goto f
	}
	goto T
U:
	q = 1
	goto b
g:
	Fn15888(m, i+16)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	goto f
V:
	b5 = i + 44
	if b5 == 0 {
		goto ay
	}
	dl = *(*int32)(unsafe.Add(a, uint32(i+16)+12))
	*(*int32)(unsafe.Add(a, uint32(b5))) = dl
ay:
	ag = i + 16
	bh = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if b6 == bh {
		goto az
	}
	bi = b6
aA:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+24)))
	if dm&1 != 0 {
		goto aB
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	bj = bi + dp
w:
	b9 = bj
aC:
	bk = b9
	goto W
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b7 == 0 {
		bj = bh
		goto w
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if b8 == 0 {
		bj = bh
		goto w
	}
	bi = b8
	goto aA
aB:
	dn = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	do = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	b9 = bi + dn - do
	goto aC
}
func Fn20206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var j, aY, b, k, W, aZ, X, a0, Y, a1, a2, a3, a4, e, d, a5 int32
	var h, Z, a6, aa, l, ab, ac, n, y, a7, ad, ae, af, ag, ah, a8 int32
	var a9, o, p, z, q, ai, A, B, aj, ak, i, C, D, al, am, r int32
	var an, E, ba, F, bb, ao, ap, c, aq, G, bc, bd, ar, as, be, bf int32
	var at, au, bg, bh, av, aw, bi, bj, ax, ay, bk, bl, az, aA, bm, bn int32
	var aB, aC, bo, bp, aD, aE, bq, br, H, aF, aG, I, J, K, aH, aI int32
	var s, L, aJ, aK, t, bs, bt, aL, bu, bv, aM, aN, bw, bx, by, bz int32
	var u, N, O, aO, bA, bB, bC, bD, v, w, aP, P, bE, bF, aQ, bG int32
	var aR, bH, aS, aT, bI, bJ, bK, bL, x, Q, R, aU, bM, bN, bO, bP int32
	var g int32
	var bQ, aV, f, S, aW, T, U, aX, V int64
	j = l2
	aY = m.G0
	b = aY - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(j)
	W = 8
	aZ = int32(uint32(j) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aZ)
	X = 16
	a0 = int32(uint32(j) >> (uint(X) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(a0)
	Y = 24
	a1 = int32(uint32(j) >> (uint(Y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(a1)
	a2 = int32(uint32(k) >> (uint(W) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(a2)
	a3 = int32(uint32(k) >> (uint(X) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a3)
	a4 = int32(uint32(k) >> (uint(Y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a4)
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if a5 == 0 {
		goto g
	}
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
h:
	f = l3 + 24
	aJ = 24
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if S <= l3 {
		N = b
		O = aJ
		T = l3
		goto c
	}
	if f < S {
		N = b
		O = aJ
		T = l3
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aW = S - l3
	t = base.I32_wrap_i64(aW)
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aL = m.T0[bt].(func(*base.Module, int32, int32, int32, int64) int32)(m, aK, b, t, l3)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if aL != 0 {
		g = aL
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = bv & 3
	if aM != 0 {
		goto i
	}
	u = 0
j:
	if t == 24 {
		v = u
		goto d
	}
	if u != 0 {
		v = u
		goto d
	}
	N = t + b
	O = 24 - t
	T = base.I64_extend32_s(aW) + l3
c:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aO)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	bC = m.T0[bB].(func(*base.Module, int32, int32, int32, int64) int32)(m, aO, N, O, T)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	v = bC
d:
	if v != 0 {
		g = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if U <= f {
		Q = w
		R = e
		V = f
		goto e
	}
	if f+base.I64_extend_i32_s(w) < U {
		Q = w
		R = e
		V = f
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = U - f
	P = base.I32_wrap_i64(aX)
	bE = *(*int32)(unsafe.Add(a, uint32(aP)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aQ = m.T0[bF].(func(*base.Module, int32, int32, int32, int64) int32)(m, aP, e, P, f)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if aQ != 0 {
		g = aQ
		goto b
	}
	aR = w - P
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aS = bH & 3
	if aS != 0 {
		goto k
	}
	x = 0
l:
	if aR == 0 {
		g = x
		goto b
	}
	if x != 0 {
		g = x
		goto b
	}
	Q = aR
	R = e + P
	V = base.I64_extend32_s(aX) + f
e:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aU)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	bO = m.T0[bN].(func(*base.Module, int32, int32, int32, int64) int32)(m, aU, R, Q, V)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	g = bO
b:
	m.G0 = b + 32
	return g
g:
	bQ = *(*int64)(unsafe.Add(a, uint32(d)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	h = d + 76
	Z = *(*int32)(unsafe.Add(a, uint32(d)+80))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+65)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa != 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = l
	ae = a7
n:
	af = ad + (Z + a6)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = ae + Z + af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ah = 0
	if h == ah {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	o = a8
	p = a9
p:
	z = e + ag
	if base.B2i32(aa == 0) == 0 {
		goto q
	}
	if ag&63 != 0 {
		goto r
	}
	c = e
	aq = p
	G = o
s:
	bc = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = bd + (aq + G)
	as = bc + G + ar
	be = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bf = *(*int32)(unsafe.Add(a, uint32(c+8)))
	at = ar + bf + as
	au = as + be + at
	bg = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = at + bh + au
	aw = au + bg + av
	bi = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bj = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ax = av + bj + aw
	ay = aw + bi + ax
	bk = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bl = *(*int32)(unsafe.Add(a, uint32(c+32)))
	az = ax + bl + ay
	aA = ay + bk + az
	bm = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bn = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aB = az + bn + aA
	aC = aA + bm + aB
	bo = *(*int32)(unsafe.Add(a, uint32(c+52)))
	bp = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aD = aB + bp + aC
	aE = aC + bo + aD
	bq = *(*int32)(unsafe.Add(a, uint32(c+60)))
	br = *(*int32)(unsafe.Add(a, uint32(c+56)))
	H = aD + br + aE
	aF = aE + bq + H
	aG = c - -64
	if uint32(aG) < uint32(z) {
		c = aG
		aq = H
		G = aF
		goto s
	}
	I = H
	J = aF
f:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	K = *(*int32)(unsafe.Add(a, uint32(d)+76))
	aH = 16
	aI = -16711936
	s = 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = int32(uint32((K^base.I32_rotr(K, aH))&aI)>>(uint(s)%32)) ^ base.I32_rotr(K, s)
	L = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = int32(uint32((L^base.I32_rotr(L, aH))&aI)>>(uint(s)%32)) ^ base.I32_rotr(L, s)
	goto h
m:
	ab = 16
	ac = -16711936
	n = 8
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = int32(uint32((l^base.I32_rotr(l, ab))&ac)>>(uint(n)%32)) ^ base.I32_rotr(l, n)
	ae = int32(uint32((y^base.I32_rotr(y, ab))&ac)>>(uint(n)%32)) ^ base.I32_rotr(y, n)
	goto n
o:
	o = ah
	p = 0
	goto p
q:
	q = e
	ai = p
	A = o
t:
	B = *(*int32)(unsafe.Add(a, uint32(q+4)))
	aj = 16
	ak = -16711936
	i = 8
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = ai + A + (int32(uint32((C^base.I32_rotr(C, aj))&ak)>>(uint(i)%32)) ^ base.I32_rotr(C, i))
	al = int32(uint32((B^base.I32_rotr(B, aj))&ak)>>(uint(i)%32)) ^ base.I32_rotr(B, i) + A + D
	am = q + i
	if uint32(am) < uint32(z) {
		q = am
		ai = D
		A = al
		goto t
	}
	I = D
	J = al
	goto f
r:
	r = e
	an = p
	E = o
u:
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	F = ba + (an + E)
	bb = *(*int32)(unsafe.Add(a, uint32(r+4)))
	ao = F + (bb + E)
	ap = r + 8
	if uint32(ap) < uint32(z) {
		r = ap
		an = F
		E = ao
		goto u
	}
	I = F
	J = ao
	goto f
a:
	return 0
i:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aN)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+20))
	by = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, aN, aM)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	u = by
	goto j
k:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	bK = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, aT, aS)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	x = bK
	goto l
}
func Fn20264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, aL, ab, aM, D, P, ac, Q, ad, aN, aO, aP, j, aQ, s int32
	var E, aR, aS, c, aT, aU, k, aV, F, g, aW, aX, aY, t, l, n int32
	var u, aZ, a0, a1, a2, a3, a4, ae, a5, a6, a7, a8, a9, ba, v, af int32
	var R, ag, ah, G, ai, S, bb, aj, bc, ak, h, o, w, bd, be, bf int32
	var bg, bh, bi, al, bj, bk, bl, bm, bn, bo, x, bp, am, bq, d, br int32
	var bs, an, bt, T, ao, U, bu, ap, bv, aq, bw, H, bx, V, ar, I int32
	var by, as, at, au, bz, bA, av, bB, bC, W, aw, ax, y, bD, bE, X int32
	var ay, bF, az, bG, bH, aA, bI, Y, bJ, Z, bK, bL, bM, aa, J, aB int32
	var bN, aC, p, bO, aD, bP, bQ, aE, aF, K, aG, bR, bS, e, f, q int32
	var r, bT, z, bU, L, bV, bW, bX, A, aH, B, bY, N, bZ, b0, b1 int32
	var O int32
	var b2, aI, b3, b4, aJ, b5, C, b6, aK, b7 int64
	i = m.G0
	b = i + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if 2 <= uint32(l2) {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 80074
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	ab = 11
	Fn19851(m, ab, 9005116, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	O = ab
e:
	m.G0 = b - -64
	return O
r:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 != 0 {
		goto s
	}
	Q = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(ad)+228))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+52))
	aP = *(*int32)(unsafe.Add(a, _consts[57]))
	j = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, aO, l2, Q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if j == 0 {
		t = Q
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(ad)+228))
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(E)))
	if aR != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aS
u:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 48
	aU = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aT
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if aV == 0 {
		c = k
		goto u
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = b6 + aK
	b7 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = b7 + aK
	if k == 0 {
		t = Q
		goto f
	}
	F = k
v:
	g = *(*int32)(unsafe.Add(a, uint32(F)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if l2 == aW {
		t = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = l0
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	aY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = aY
	t = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	l = t
w:
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	u = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	if aZ&4 == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if uint32(a0) < uint32(a1) {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+104))
	if a2 == 0 {
		goto x
	}
	a3 = Fn19946(m, n)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	v = a3
h:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	if v != 0 {
		e = l
		f = v
		goto b
	}
y:
	af = *(*int32)(unsafe.Add(a, uint32(D)+56))
	R = *(*int32)(unsafe.Add(a, uint32(af)+36))
	ag = 16
	ah = -16711936
	G = 8
	ai = int32(uint32((R^base.I32_rotr(R, ag))&ah)>>(uint(G)%32)) ^ base.I32_rotr(R, G)
	S = ai + 1
	*(*int32)(unsafe.Add(a, uint32(af)+36)) = int32(uint32((S^base.I32_rotr(S, ag))&ah)>>(uint(G)%32)) ^ base.I32_rotr(S, G)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bb&4 == 0 {
		d = l
		goto i
	}
	if l == 0 {
		goto z
	}
	h = l
A:
	o = *(*int32)(unsafe.Add(a, uint32(h)+72))
	w = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	if bd&4 == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if uint32(be) < uint32(bf) {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(w)+104))
	if bg == 0 {
		goto B
	}
	bh = Fn19946(m, o)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	x = bh
k:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	if x != 0 {
		q = h
		r = x
		goto d
	}
C:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+52))
	am = *(*int32)(unsafe.Add(a, uint32(bp)+36))
	if am == 0 {
		d = h
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)+56))
	base.MemoryFill(m, bq, int32(0), am)
	d = h
i:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if br != 0 {
		goto D
	}
E:
	if ai == 0 {
		goto F
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)+56))
	T = *(*int32)(unsafe.Add(a, uint32(bt)+32))
	ao = 8
	U = int32(uint32((T^base.I32_rotr(T, int32(16)))&-16711936)>>(uint(ao)%32)) ^ base.I32_rotr(T, ao)
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(bu) < uint32(U) {
		goto G
	}
	aq = Fn20173(m, l0, U, i+-4)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if aq != 0 {
		e = d
		f = aq
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bx = *(*int32)(unsafe.Add(a, uint32(H)+56))
	V = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ar = 8
	I = int32(uint32((V^base.I32_rotr(V, int32(16)))&-16711936)>>(uint(ar)%32)) ^ base.I32_rotr(V, ar)
	by = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	as = 2
	at = int32(uint32(by) >> (uint(as) % 32))
	if uint32(at-as) < uint32(I) {
		goto H
	}
	if uint32(at-8) <= uint32(I) {
		J = U
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(H)+72))
	av = Fn19956(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if av != 0 {
		e = d
		f = av
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)+56))
	W = I + 1
	aw = 16
	ax = -16711936
	y = 8
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = int32(uint32((W^base.I32_rotr(W, aw))&ax)>>(uint(y)%32)) ^ base.I32_rotr(W, y)
	bD = *(*int32)(unsafe.Add(a, uint32(H)+56))
	*(*int32)(unsafe.Add(a, uint32(bD+I<<2+y))) = int32(uint32((l2^base.I32_rotr(l2, aw))&ax)>>(uint(y)%32)) ^ base.I32_rotr(l2, y)
	if d == 0 {
		goto c
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bE&4 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ay = *(*int32)(unsafe.Add(a, uint32(X)+20))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+12)))
	if bF != 0 {
		goto c
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(X)+28)))
	if az&2 == 0 {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ay)+104))
	if bG != 0 {
		goto c
	}
	bH = az&65515 | 16
	*(*uint16)(unsafe.Add(a, uint32(X)+28)) = uint16(bH)
c:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aA != 0 {
		Z = aA
		goto m
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Y = Fn20119(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = Y
	if Y != 0 {
		Z = Y
		goto m
	}
	aa = 7
n:
	e = d
	f = aa
b:
	if e == 0 {
		A = f
		goto o
	}
	q = e
	r = f
d:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bT)
	z = *(*int32)(unsafe.Add(a, uint32(q)+72))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(z)+28)))
	if bU&32 != 0 {
		goto I
	}
	Fn19910(m, z)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	A = r
o:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		O = A
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+28)))
	if bY&32 != 0 {
		goto J
	}
	Fn19910(m, B)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	O = A
	goto e
p:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(l2) <= uint32(aL) {
		goto r
	}
	goto q
a:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	b2 = *(*int64)(unsafe.Add(a, uint32(P)+32))
	aI = 1
	*(*int64)(unsafe.Add(a, uint32(P)+32)) = b2 + aI
	ac = *(*int32)(unsafe.Add(a, uint32(P)+12))
	b3 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = b3 + aI
	l = l1
	goto w
t:
	b4 = *(*int64)(unsafe.Add(a, uint32(s)+16))
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = b4 + aJ
	b5 = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = b5 + aJ
	F = E
	goto v
g:
	ae = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if ae != 0 {
		e = l
		f = ae
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+156))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+168))
	if uint32(a6) < uint32(a5) {
		goto K
	}
	a9 = Fn19948(m, n)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	v = a9
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto y
K:
	a7 = Fn19947(m, n)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	v = a7
	goto h
z:
	aj = Fn20173(m, l0, l2, i+-8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj != 0 {
		e = ak
		f = aj
		goto b
	}
	h = ak
	goto A
j:
	al = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if al != 0 {
		q = h
		r = al
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(w)+156))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+168))
	if uint32(bk) < uint32(bj) {
		goto L
	}
	bn = Fn19948(m, o)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	x = bn
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto C
L:
	bl = Fn19947(m, o)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	x = bl
	goto k
D:
	Fn20218(m, l0, l2, 2, 0, i+-12)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an != 0 {
		e = d
		f = an
		goto b
	}
	goto E
l:
	if d == 0 {
		goto M
	}
	p = d
N:
	bO = *(*int32)(unsafe.Add(a, uint32(p)+72))
	aD = Fn19956(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if aD != 0 {
		q = p
		r = aD
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+56))
	aE = 16
	aF = -16711936
	K = 8
	*(*int32)(unsafe.Add(a, uint32(bQ))) = int32(uint32((J^base.I32_rotr(J, aE))&aF)>>(uint(K)%32)) ^ base.I32_rotr(J, K)
	aG = 0
	bR = *(*int32)(unsafe.Add(a, uint32(p)+56))
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aG
	bS = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(bS)+32)) = int32(uint32((l2^base.I32_rotr(l2, aE))&aF)>>(uint(K)%32)) ^ base.I32_rotr(l2, K)
	q = p
	r = aG
	goto d
F:
	J = 0
	goto l
G:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80121
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	ap = 11
	Fn19851(m, ap, 9005116, i+-48)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = d
	f = ap
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 80132
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	au = 11
	Fn19851(m, au, 9005116, i+-32)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	e = d
	f = au
	goto b
m:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(bK) < uint32(l2) {
		aa = 0
		goto n
	}
	bL = Fn20120(m, Z, l2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	aa = bL
	goto n
M:
	aB = Fn20173(m, l0, l2, i+-8)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aB != 0 {
		e = aC
		f = aB
		goto b
	}
	p = aC
	goto N
I:
	L = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(L)+144))
	*(*int32)(unsafe.Add(a, uint32(L)+144)) = z
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(L)+128))
	*(*int32)(unsafe.Add(a, uint32(L)+128)) = bW - 1
	A = r
	goto o
J:
	N = *(*int32)(unsafe.Add(a, uint32(B)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(N)+144))
	*(*int32)(unsafe.Add(a, uint32(N)+144)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(N)+128))
	*(*int32)(unsafe.Add(a, uint32(N)+128)) = b0 - 1
	O = A
	goto e
}
func Fn20413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, aS, g, b, N, O, p, P, Q, R, q, S, aT, aU, T, U int32
	var V, W, X, Y, Z, h, aV, aW, r, s, t, aa, aX, aY, ab, ac int32
	var u, ad, ae, aZ, v, w, a0, a1, a2, x, d, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, c, bp, af, bq, br, ag, ah, bs, bt, bu, bv, y, bw, bx, by int32
	var bz, bA, ai, aj, z, ak, al, am, A, an, bB, bC, ao, ap, aq, ar int32
	var as, at, au, i, bD, bE, B, C, D, av, bF, bG, aw, ax, E, ay int32
	var az, bH, e, bI, j, F, aA, aB, G, aC, aD, aE, H, bJ, aF, bK int32
	var bL, aG, aH, aI, aJ, aK, aL, aM, k, bM, bN, I, J, K, aN, bO int32
	var bP, aO, aP, L, bQ, aQ, bR, l, bS, aR, bT, n int32
	var f, bU, bV int64
	_, _, _ = bi, bk, bq
	o = 0
	aS = m.G0
	g = aS - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == o {
		goto q
	}
	w = l2
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if a0 != 0 {
		n = w
		goto b
	}
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if a1 == 0 {
		goto c
	}
	if l3 == 0 {
		goto j
	}
	a2 = Fn27955(m, l3)
	a = m.M
	x = a2 + 1
	d = Fn19876(m, b, base.I64_extend_i32_u(x))
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if d == 0 {
		goto s
	}
	if x != 0 {
		goto t
	}
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	m.T0[a5].(func(*base.Module, int32, int32, int32, int32))(m, a4, b, l1, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(a7) <= uint32(d) {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(a8) <= uint32(d) {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(ba) {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
c:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bo != 0 {
		goto w
	}
x:
	if l3 == 0 {
		goto j
	}
s:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ai == 0 {
		goto y
	}
	aj = ai
	z = l3 + 1
	ak = 0
z:
	al = (ak + aj&223) * -1640531535
	am = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if am != 0 {
		aj = am
		z = z + 1
		ak = al
		goto z
	}
	A = al
A:
	an = *(*int32)(unsafe.Add(a, uint32(b)+444))
	if an != 0 {
		goto B
	}
	ap = b + 436
	aq = b + 440
C:
	ar = 25702500
	as = *(*int32)(unsafe.Add(a, uint32(ap)))
	if as == 0 {
		E = ar
		goto d
	}
	at = as
	au = aq
D:
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if A != bD {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	B = bE
	C = l3
E:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == av {
		goto F
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[58]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[58]))))
	if bF != bG {
		goto l
	}
G:
	aw = 1
	B = B + aw
	C = C + aw
	goto E
b:
	m.G0 = g + 16
	return n
q:
	if l3 != 0 {
		goto H
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = aZ
I:
	if v == 0 {
		goto i
	}
	w = v
	goto r
H:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if N == 0 {
		goto J
	}
	O = N
	p = l3 + 1
	P = o
K:
	Q = (P + O&223) * -1640531535
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if R != 0 {
		O = R
		p = p + 1
		P = Q
		goto K
	}
	q = Q
L:
	S = *(*int32)(unsafe.Add(a, uint32(b)+444))
	if S != 0 {
		goto M
	}
	U = b + 436
	V = b + 440
N:
	W = 25702500
	X = *(*int32)(unsafe.Add(a, uint32(U)))
	if X == 0 {
		u = W
		goto e
	}
	Y = X
	Z = V
O:
	h = *(*int32)(unsafe.Add(a, uint32(Z)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if q != aV {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = aW
	s = l3
P:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t == aa {
		goto Q
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[58]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[58]))))
	if aX != aY {
		goto m
	}
R:
	ab = 1
	r = r + ab
	s = s + ab
	goto P
J:
	q = o
	goto L
M:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+432))
	aU = base.I32_rem_u_s(q, aT)
	T = S + aU<<3
	U = T
	V = T + 4
	goto N
e:
	ad = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ad == 0 {
		goto i
	}
	ae = 20
	v = ad + l1*ae - ae
	goto I
S:
	u = W
	goto e
m:
	ac = Y - 1
	if ac != 0 {
		Y = ac
		Z = h
		goto O
	}
	goto S
Q:
	if t != 0 {
		goto R
	}
	u = h
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = l3
	Fn19917(m, l0, 8574938, g)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 257
	n = 0
	goto b
n:
	if e == 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bI != 0 {
		n = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	F = 0
T:
	if j != 0 {
		goto U
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = bR
V:
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bS == 0 {
		goto W
	}
	bU = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bV
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	n = e
	goto b
j:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = bH
	goto n
a:
	return 0
t:
	base.MemoryCopy(m, d, l3, x)
	goto u
k:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if bc != 0 {
		goto X
	}
	be = *(*int32)(unsafe.Add(a, _consts[59]))
	if be != 0 {
		goto Y
	}
Z:
	bm = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[bm].(func(*base.Module, int32))(m, d)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto c
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto c
X:
	Fn19856(m, b, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto c
Y:
	bf = *(*int32)(unsafe.Add(a, _consts[61]))
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = 25702016
	bj = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = bj - bg
	bk = 25702052
	bl = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = bl - 1
	goto Z
w:
	c = Fn19876(m, b, 40)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(af)
	bq = Fn19921(m, c, l3, -1, af, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	ah = 514
	if ag&ah != ah {
		goto o
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if bs != 2 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = bt
aa:
	if y == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+288))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	by = *(*int32)(unsafe.Add(a, uint32(b)+284))
	m.T0[by].(func(*base.Module, int32, int32, int32, int32))(m, bw, b, bx, y)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
g:
	Fn19980(m, c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto x
o:
	if ag&1 != 0 {
		goto g
	}
	bu = Fn19870(m, c, 2)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	y = bu
	goto aa
y:
	A = 0
	goto A
B:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+432))
	bC = base.I32_rem_u_s(A, bB)
	ao = an + bC<<3
	ap = ao
	aq = ao + 4
	goto C
d:
	ay = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ay == 0 {
		goto f
	}
	az = 20
	e = ay + l1*az - az
	goto n
ab:
	E = ar
	goto d
l:
	ax = at - 1
	if ax != 0 {
		at = ax
		au = i
		goto D
	}
	goto ab
F:
	if D != 0 {
		goto G
	}
	E = i
	goto d
U:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aA == 0 {
		goto ac
	}
	aB = aA
	G = j + 1
	aC = 0
ad:
	aD = (aC + aB&223) * -1640531535
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aE != 0 {
		aB = aE
		G = G + 1
		aC = aD
		goto ad
	}
	H = aD
ae:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[64]))))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+444))
	if aF != 0 {
		goto af
	}
	aH = b + 436
	aI = b + 440
ag:
	aJ = 25702500
	aK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aK == 0 {
		L = aJ
		goto h
	}
	aL = aK
	aM = aI
ah:
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if H != bM {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	I = bN
	J = j
ai:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if K == aN {
		goto aj
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[58]))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[58]))))
	if bO != bP {
		goto p
	}
ak:
	aO = 1
	I = I + aO
	J = J + aO
	goto ai
ac:
	H = 0
	goto ae
af:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+432))
	bL = base.I32_rem_u_s(H, bK)
	aG = aF + bL<<3
	aH = aG
	aI = aG + 4
	goto ag
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aQ = 20
	l = bQ + bJ*aQ - aQ
	goto V
al:
	L = aJ
	goto h
p:
	aP = aL - 1
	if aP != 0 {
		aL = aP
		aM = k
		goto ah
	}
	goto al
aj:
	if K != 0 {
		goto ak
	}
	L = k
	goto h
W:
	aR = F + 1
	if aR == 3 {
		goto f
	}
	F = aR
	goto T
}
func Fn21027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, g, d, aF, i, t, aG, aH, N, q, aI, aJ, aK, aL, aM int32
	var O, P, aN, c, aO, aP, aQ, aR, aS, aT, B, aU, Q, aV, C, aW int32
	var aX, aY, R, aZ, a0, a1, S, T, a2, b, U, a3, u, D, V, W int32
	var E, a4, a5, a6, a7, a8, F, G, X, Y, a9, ba, bb, bc, bd, be int32
	var e, bf, v, bg, bh, H, Z, f, bi, aa, j, ab, ac, bj, ad, ae int32
	var bk, o, af, bl, ag, ah, ai, bm, bn, bo, aj, bp, bq, ak, al, h int32
	var am, an, br, ao, ap, bs, r, aq, bt, ar, as, at, bu, bv, bw, au int32
	var bx, by, bz, bA, w, bB, x, bC, bD, av, bE, bF, bG, k, bH, y int32
	var bI, aw, z, ax, ay, bJ, bK, bL, az, bM, bN, bO, bP, I, bQ, aA int32
	var bR, J, bS, bT, bU, bV, bW, A, bX, bY, s, l, bZ, p int32
	var aB, b0, b1, n, b2, aC, b3, b4, aD, b5 int64
	var K float64
	_, _, _, _, _, _, _, _, _ = aL, aO, aQ, aS, bd, bx, bJ, bM, bO
	L = 0
	aB = 0
	aE = m.G0
	g = aE - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	switch aF {
	case 0, 3:
		goto q
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(t))%64)&1347440720 != 0 {
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if aM == 0 {
		goto s
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = O
	P = Fn20998(m, l0, 7, g+12, O)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if P != 0 {
		p = P
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = Fn20025(m, c, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn20025(m, c, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn19905(m, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	b2 = *(*int64)(unsafe.Add(a, uint32(c)+136))
	if 0 < b2 {
		goto t
	}
u:
	Q = Fn19915(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(aW)
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aC
	aX = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(aX)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = C
	if Q == C {
		goto v
	}
w:
	R = Fn19916(m, B, Q)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if R != 0 {
		p = R
		goto d
	}
h:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	b3 = *(*int64)(unsafe.Add(a, uint32(a1)+40))
	*(*int64)(unsafe.Add(a, uint32(l3))) = b3
	p = 0
d:
	m.G0 = g + 16
	return p
q:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	T = Fn20998(m, l0, l1|4, g+8, S)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b == 0 {
		goto i
	}
	U = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if 0 < U {
		goto x
	}
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if a9 == 0 {
		goto i
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	bb = ba&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(bb)
i:
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bd = Fn20031(m, b, 1, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if T != 0 {
		l = T
		goto b
	}
	e = 2
z:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e <= bf+1 {
		goto A
	}
	bO = Fn19905(m, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if b == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < b4 {
		goto C
	}
D:
	aA = Fn19915(m, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(bS)
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	bT = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(bT)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	if aA == J {
		goto E
	}
j:
	bV = Fn19916(m, I, aA)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	l = bV
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	b5 = *(*int64)(unsafe.Add(a, uint32(bZ)+40))
	*(*int64)(unsafe.Add(a, uint32(l3))) = b5
	p = l
	goto d
r:
	if t&36 != 0 {
		goto F
	}
	if t&8 != 0 {
		goto G
	}
	if t&18 == 0 {
		n = aB
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aG == 0 {
		n = aB
		goto c
	}
	aH = m.G0
	N = 16
	q = aH - N
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	aL = Fn20042(m, aI, q+8, aJ, aK)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	m.G0 = q + N
	n = b1
c:
	*(*int64)(unsafe.Add(a, uint32(l3))) = n
	p = L
	goto d
F:
	b0 = *(*int64)(unsafe.Add(a, uint32(i)))
	n = b0
	goto c
G:
	K = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(K, float64(-9.223372036854775e+18)) != 0 {
		goto H
	}
	if base.F64_gt(K, float64(9.223372036854775e+18)) != 0 {
		goto I
	}
	n = base.I64_trunc_sat_f64_s(K)
	goto c
H:
	n = int64(-9223372036854775807 - 1)
	goto c
I:
	n = 9223372036854775807
	goto c
s:
	p = 20
	goto d
a:
	return 0
t:
	Fn19914(m, B, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto u
v:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+87)))
	if aY == 0 {
		goto h
	}
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	u = 16
	D = a3
	V = L
	W = U
J:
	E = u + D
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if a4&144 == 0 {
		goto K
	}
L:
	Fn19982(m, E-16)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	F = a8
	G = a7
M:
	X = 1
	*(*uint16)(unsafe.Add(a, uint32(u+F))) = uint16(X)
	Y = V + X
	if Y < base.I32_extend16_s(G) {
		u = u + 40
		D = F
		V = Y
		W = G
		goto J
	}
	goto y
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if a5 == 0 {
		F = D
		G = W
		goto M
	}
	goto L
N:
	l = s
	goto b
e:
	if s == 0 {
		e = e + 1
		goto z
	}
	goto N
f:
	bX = Fn20031(m, b, e, A)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	s = bX
	goto e
A:
	v = 0
	bg = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(bh+e-2))))
	if H != 0 {
		goto O
	}
	Z = bg
P:
	if Z != 0 {
		s = v
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2+e<<2)))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	aa = 1025
	if bi&aa != aa {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+120))
	if ab == 0 {
		goto l
	}
	ac = e - 1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(j)+144)))
	if uint32(bj) <= uint32(ac) {
		goto l
	}
	o = ab + ac*40
Q:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	if af&8192 != 0 {
		goto R
	}
S:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if ah == 0 {
		goto T
	}
U:
	bn = Fn19916(m, ag, ah)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aj = bn
V:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = aj
	bp = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bp == 0 {
		A = o
		goto f
	}
	if H&255 != 0 {
		A = o
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = bq + e
	al = 23766712
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		r = al
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if am == 0 {
		goto n
	}
	an = ak - 1
	br = int32(*(*uint16)(unsafe.Add(a, uint32(h)+144)))
	if uint32(br) <= uint32(an) {
		goto n
	}
	r = am + an*40
m:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	if aq&8192 != 0 {
		goto W
	}
X:
	if h != 0 {
		goto Y
	}
Z:
	bx = Fn20031(m, b, ak, r)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	A = o
	goto f
O:
	Z = v
	goto P
k:
	bz = Fn20990(m, d, f)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		A = f
		goto f
	}
	w = Fn19983(m, f)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if x&2 == 0 {
		goto o
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if bC != 1 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = bD
g:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if bH == 0 {
		z = 16
		goto p
	}
	if k == 17 {
		goto aa
	}
	y = 17
ab:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(y+w))))
	if bI == 0 {
		z = y
		goto p
	}
	aw = y + 1
	if k != aw {
		y = aw
		goto ab
	}
	l = 20
	goto b
l:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = 25
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = ae
	Fn19925(m, ad, ae)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	o = 23766712
	goto Q
R:
	bl = af&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(bl)
	goto S
T:
	ai = 0
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if bm == ai {
		aj = ai
		goto V
	}
	goto U
n:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = 25
	*(*int32)(unsafe.Add(a, uint32(ao)+64)) = ap
	Fn19925(m, ao, ap)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	r = al
	goto m
W:
	bt = aq&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(bt)
	goto X
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	as = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if as == 0 {
		goto ac
	}
ad:
	bv = Fn19916(m, ar, as)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	au = bv
ae:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = au
	goto Z
ac:
	at = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if bu == at {
		au = at
		goto ae
	}
	goto ad
o:
	if x&16 != 0 {
		goto af
	}
	if x&1 != 0 {
		k = 0
		goto g
	}
	bF = Fn19987(m, f, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	k = bF
	goto g
af:
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x&1024 == 0 {
		k = av
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	k = bE + av
	goto g
p:
	ax = 1
	ay = -1
	bJ = Fn20026(m, b, e, z+w+ax, base.I64_extend_i32_s(k+(z^ay)), ay, ax)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if H&255 != 0 {
		s = v
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = 16
	bM = Fn20026(m, b, bL+e, w+az, base.I64_extend_i32_s(z-az), -1, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	s = v
	goto e
aa:
	l = 20
	goto b
B:
	l = 0
	goto b
C:
	Fn19914(m, I, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto D
E:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if bU == 0 {
		l = 0
		goto b
	}
	goto j
	goto j
}
func Fn21339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, b, ar, as, c, at, D, E, F, au, av, aw, e, ax, ay, G int32
	var az, aA, H, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, I int32
	var J, t, i, aN, K, aO, aP, aQ, aR, aS, aT, u, j, aU, k, aV int32
	var L, N, O, P, Q, R, S, l, f, aW, T, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, U, a5, V, v, W, w, X, x, Y, a6, a7, a8, Z int32
	var a9, ba, bb, bc, bd, be, aa, bf, bg, bh, bi, bj, bk, ab, bl, ac int32
	var bm, ad, bn, g, bo, ae, bp, bq, br, bs, y, p, z, af, ag, q int32
	var bt, bu, bv, n, r, bw, bx, A, ah, ai, h, o, B, by, aj, ak int32
	var al, am, bz, bA, bB, bC, an, C, s, bD, bE, bF, bG, bH, bI, ao int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, d int32
	var ap, bR, bS int64
	_, _, _ = bt, bB, bH
	aq = m.G0
	b = aq - 384
	m.G0 = b
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ar&1 != 0 {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(at)
	D = -1
	E = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if E == D {
		goto q
	}
	u = 7
	j = E
r:
	ap = 0
	aU = m.G0
	k = aU - 32
	m.G0 = k
	if D&j == -1 {
		goto s
	}
	if j != -1 {
		goto t
	}
	N = 0
u:
	O = Fn21789(m, k, N, ap)
	a = m.M
	if O <= 0 {
		l = O
		goto h
	}
	P = 0
	if j == -1 {
		l = P
		goto h
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(k+0)+6)))
	R = P | Q&2
	if Q&29184 != 0 {
		goto v
	}
	S = R
w:
	l = S
h:
	m.G0 = k + 32
	switch l {
	case 0:
		goto x
	default:
	case 2:
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+441)))
	if a3&128 == 0 {
		goto z
	}
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 4
	U = b + 112
	a5 = Fn12013(m, a4, U, b+376)
	a = m.M
	if a5 != 0 {
		goto A
	}
	V = U
B:
	v = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = v
	if v != 0 {
		goto C
	}
	W = 0
D:
	if W != 0 {
		p = u
		goto i
	}
	w = l1 + 1056
	Fn22133(m, w)
	a = m.M
	bR = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = bS
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(X)+130)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(X)+178)) = uint16(x)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(Y)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	a7 = a6 | Y
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(a7)
	if l1 == x {
		goto E
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if a8&8 == 0 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if Z == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if 0 < a9 {
		goto m
	}
	d = 0
b:
	m.G0 = b + 384
	return d
p:
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(as)
	d = 0
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af)+130)) = uint8(ag)
	*(*uint16)(unsafe.Add(a, uint32(af)+178)) = uint16(ag)
	q = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if q != 0 {
		goto G
	}
	base.MemoryCopy(m, b+112, int32(8915349), int32(11))
	bv = 0
	*(*uint8)(unsafe.Add(a, uint32(b+123))) = uint8(bv)
H:
	n = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if n != -1 {
		goto I
	}
J:
	if l1 == 0 {
		goto k
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bI&8 == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ao != 0 {
		goto K
	}
n:
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+176)))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+178)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+232))
	bN = Fn22116(m, bM, b+112, 256)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 130
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 84
	Fn21450(m, l1, 8575978, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
k:
	bQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(bQ)
	d = z
	goto b
i:
	if p != 0 {
		z = p
		goto j
	}
	d = 0
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = i
	ad = 0
	bn = m.G0
	g = bn - 272
	m.G0 = g
	if i == 6 {
		y = ad
		goto o
	}
	if i == 26 {
		y = ad
		goto o
	}
	if l1 == 0 {
		goto l
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bo&8 == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ae != 0 {
		goto M
	}
N:
	bq = Fn22116(m, i, g+16, 256)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 84
	Fn21450(m, l1, 8571104, g)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+1580)) = i
	y = 7
o:
	m.G0 = g + 272
	p = y
	goto i
z:
	if l&4 == 0 {
		p = u
		goto i
	}
	if l1 == 0 {
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if be&8 == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aa != 0 {
		goto O
	}
P:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if bh <= 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	Fn21452(m, l1, l0, 8951255, b+32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
d:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 4
	ab = b + 112
	bl = Fn12013(m, bk, ab, b+376)
	a = m.M
	if bl != 0 {
		goto Q
	}
	ac = ab
R:
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = bm
	z = 7
	goto j
x:
	f = 0
	if l1 == f {
		d = f
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if aW&8 == 0 {
		d = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if T != 0 {
		goto S
	}
T:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ <= 0 {
		d = f
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	Fn21452(m, l1, l0, 8951228, b - -64)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = f
	goto b
q:
	F = Fn21340(m, l0, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if F != 0 {
		z = F
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if av&1 != 0 {
		goto U
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+440))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	G = *(*int32)(unsafe.Add(a, uint32(e)+80))
	if ay&32768 != 0 {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aL = Fn12004(m, G, e+32, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	I = aL
W:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(J)+178)) = uint16(t)
	*(*uint8)(unsafe.Add(a, uint32(J)+130)) = uint8(t)
	i = *(*int32)(unsafe.Add(a, _consts[65]))
	if l1 == t {
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if aN&8 == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if K != 0 {
		goto X
	}
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ <= 0 {
		goto e
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+178)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c + 130
	Fn21452(m, l1, l0, 9224841, b+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
e:
	if I == -1 {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	u = 0
	j = aT
	goto r
a:
	return 0
U:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aw)
	d = 0
	goto b
V:
	az = Fn12014(m, G, 6, 30, b+112, 4)
	a = m.M
	if l1 == 0 {
		goto c
	}
	if 0 <= az {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if aA&8 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if H != 0 {
		goto Z
	}
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if aD <= 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	Fn21452(m, l1, l0, 8958360, b+96)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
c:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aI = Fn12004(m, aG, e+32, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	I = aI
	goto W
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aB <= 0 {
		goto c
	}
	goto aa
X:
	aO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aO <= 0 {
		goto e
	}
	goto Y
s:
	aV = Fn22137(m, ap)
	a = m.M
	l = aV
	goto h
t:
	L = k + 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 514
	*(*int32)(unsafe.Add(a, uint32(L))) = j
	N = 1
	goto u
v:
	S = R | 4
	goto w
S:
	aX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if aX <= 0 {
		d = f
		goto b
	}
	goto T
A:
	V = 25709124
	goto B
C:
	W = base.B2i32(v != 30)
	goto D
E:
	d = 0
	goto b
F:
	d = 0
	goto b
m:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bb <= 0 {
		goto ab
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc
	Fn21452(m, l1, l0, 8951282, b+48)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = 0
	goto b
ab:
	d = 0
	goto b
O:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if bf <= 0 {
		goto d
	}
	goto P
Q:
	ac = 25709124
	goto R
M:
	bp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bp <= 0 {
		goto l
	}
	goto N
G:
	*(*int32)(unsafe.Add(a, _consts[65])) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+1580)) = q
	bt = Fn22116(m, q, b+112, 256)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto H
I:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto ac
	}
ad:
	bH = Fn12021(m, n)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = -1
	goto J
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(r)+264))
	if bw != 0 {
		goto af
	}
	Fn21653(m, l1, n)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto ad
af:
	Fn21653(m, l1, n)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	A = b + 376
	ah = 0
	ai = 16386
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(ah)
	if l1 == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h == 0 {
		goto f
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h)+84)))
	if o == 0 {
		goto ag
	}
	B = o << 1
ah:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(B+(h+84)))))
	if ai == by {
		goto f
	}
	aj = B - 2
	if aj != 0 {
		B = aj
		goto ah
	}
	if 14 < uint32(o) {
		goto f
	}
	ak = o
ai:
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(h+ak<<(uint(al)%32))+86)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	am = o + al
	*(*uint16)(unsafe.Add(a, uint32(h)+84)) = uint16(am)
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(am)
f:
	bz = *(*int32)(unsafe.Add(a, uint32(r)+268))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+264))
	bB = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, bz, n)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	an = b + 376
	C = int32(*(*uint16)(unsafe.Add(a, uint32(an)+4)))
	if C == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(an)))
	if s == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if bD != 764702 {
		goto g
	}
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(s)+84)))
	if uint32(bE) < uint32(C) {
		goto g
	}
	bF = C - 1
	*(*uint16)(unsafe.Add(a, uint32(s)+84)) = uint16(bF)
g:
	goto ae
ag:
	ak = ah
	goto ai
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bJ <= 0 {
		goto k
	}
	goto n
	goto n
}
func Fn21604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ad, b, c, w, ae, x, af, ag, ah, ai, aj, y, ak, al, z, am int32
	var an, ao, ap, aq, A, g, k, l, ar, as, B, n, o, p, at, au int32
	var C, q, D, r, av, aw, ax, ay, E, F, az, h, s, aA, G, aB int32
	var aC, aD, aE, aF, H, j, aG, I, aH, J, aI, t, aJ, aK, f, aL int32
	var K, aM, aN, aO, aP, aQ, i, aR, L, N, aS, aT, aU, O, P, aV int32
	var aW, aX, Q, aY, aZ, a0, a1, R, a2, a3, a4, S, T, a5, a6, a7 int32
	var U, V, a8, a9, ba, bb, bc, bd, e, be, W, bf, bg, bh, bi, bj int32
	var bk, d int32
	var X, bl, u, Y, Z, v, aa, bm, ab, ac, bn, bo int64
	ad = m.G0
	b = ad - 416
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	if w&2 != 0 {
		goto l
	}
	if w&1 != 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if 0 <= X {
		goto n
	}
	g = l3
o:
	k = c + 44
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l)+12))
	B = base.B2i32(uint32(as) <= uint32(ar))
q:
	if B == 0 {
		q = g
		D = k
		goto j
	}
	if 4 < uint32(g) {
		goto r
	}
	h = g
	s = k
s:
	if l0 == 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aA&8 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if G != 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, _consts[66]))
	if aD <= 0 {
		goto c
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	Fn21456(m, l0, 8626738, b+96)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
c:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
v:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(H)
	j = Fn21595(m, aF, b+144, 256, b+140, H)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if j == -2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = j
	if 256 < uint32(j) {
		f = h
		goto h
	}
	I = Fn21277(m, s, b+144, j, b+140)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if I == 0 {
		goto w
	}
	t = I
x:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	aK = aJ | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(aK)
	d = t
b:
	m.G0 = b + 416
	return d
l:
	if l0 == 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ae&8 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if x != 0 {
		goto y
	}
	ah = *(*int32)(unsafe.Add(a, _consts[66]))
	if ah <= 0 {
		goto d
	}
z:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l3
	Fn21456(m, l0, 9206830, b+128)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
d:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	ak = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d = ak
	goto b
y:
	af = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if af <= 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[66]))
	if 0 < ag {
		goto z
	}
	goto d
a:
	return 0
m:
	if l0 == 0 {
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if al&8 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if z != 0 {
		goto A
	}
	ao = *(*int32)(unsafe.Add(a, _consts[66]))
	if ao <= 0 {
		goto e
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l3
	Fn21456(m, l0, 9202371, b+112)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(aq)
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = A
	d = A
	goto b
A:
	am = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if am <= 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[66]))
	if 0 < an {
		goto B
	}
	goto e
h:
	if l0 == 0 {
		goto f
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aL&8 == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if K != 0 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, _consts[66]))
	if aO <= 0 {
		goto f
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aP = *(*int32)(unsafe.Add(a, uint32(b)+412))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	Fn21456(m, l0, 8428305, b+80)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+412))
	switch i + 2 {
	case 0, 1:
		goto E
	case 2:
		goto F
	default:
	}
	switch i - 268435456 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
	if uint32(f) < uint32(i) {
		goto I
	}
	bm = *(*int64)(unsafe.Add(a, uint32(c)+32))
	ab = bm + base.I64_extend_i32_u(i)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if 0 <= ac {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	bd = bc & 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(bd)
	e = 0
i:
	if l0 == 0 {
		d = e
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if be&8 == 0 {
		d = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if W != 0 {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, _consts[66]))
	if bh <= 0 {
		d = e
		goto b
	}
M:
	bn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bo = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(l4)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = bj
	*(*int32)(unsafe.Add(a, uint32(b+28))) = bi
	*(*int32)(unsafe.Add(a, uint32(b+24))) = e
	*(*int64)(unsafe.Add(a, uint32(b+16))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn21456(m, l0, 8961564, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	d = e
	goto b
r:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
N:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(E)
	F = Fn21595(m, ay, l2, g, b+144, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if F == -2 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = F
	f = g
	goto h
j:
	r = Fn21279(m, D, l2, q, b+412)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if r == 0 {
		f = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	ax = aw | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(ax)
	d = r
	goto b
O:
	n = 0
	o = c + 44
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == n {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)+8))
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = base.B2i32(uint32(au) <= uint32(at))
Q:
	if C != 0 {
		h = n
		s = o
		goto s
	}
	q = n
	D = o
	goto j
n:
	bl = *(*int64)(unsafe.Add(a, uint32(c)+32))
	u = X - bl
	if u <= 0 {
		goto O
	}
	Y = base.I64_extend_i32_u(l3)
	if uint64(u) < uint64(Y) {
		goto R
	}
	Z = Y
S:
	g = base.I32_wrap_i64(Z)
	goto o
R:
	Z = u
	goto S
p:
	B = 1
	goto q
P:
	C = 1
	goto Q
t:
	aB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aB <= 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, _consts[66]))
	if 0 < aC {
		goto u
	}
	goto c
w:
	J = Fn21279(m, s, l2, h, b+412)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if J == 0 {
		f = h
		goto h
	}
	t = J
	goto x
C:
	aM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aM <= 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, _consts[66]))
	if 0 < aN {
		goto D
	}
	goto f
E:
	Fn21447(m, l0, 8997332, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l4))) = S
	T = 26
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = T
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	a6 = a5 | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(a6)
	e = T
	goto i
H:
	if l0 == 0 {
		goto g
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aX&8 == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if Q != 0 {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[66]))
	if a0 <= 0 {
		goto g
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	Fn21456(m, l0, 8724393, b - -64)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
g:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l4))) = R
	a2 = Fn21901(m, l0, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = a2
	goto i
G:
	Fn21447(m, l0, 8724363, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	P = 42
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = P
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	aW = aV | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(aW)
	e = P
	goto i
F:
	v = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if v < 0 {
		goto k
	}
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if v <= aa {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn21447(m, l0, 8947887, b+48)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	d = 26
	goto b
k:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(L)
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = N
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	aT = aS | L
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(aT)
	e = N
	goto i
T:
	aY = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aY <= 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[66]))
	if 0 < aZ {
		goto U
	}
	goto g
I:
	Fn21447(m, l0, 8780572, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l4))) = U
	V = 26
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = V
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	a9 = a8 | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(a9)
	d = V
	goto b
J:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	bb = ba&254 | base.B2i32(ac <= ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(bb)
	goto K
L:
	bf = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if bf <= 0 {
		d = e
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, _consts[66]))
	if 0 < bg {
		goto M
	}
	d = e
	goto b
}
func Fn22024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aZ, c, n, i, t, a0, r, a1, a2, D, a3, E, a4, s, a5, a6 int32
	var S, a7, a8, a9, ba, e, bb, T, U, u, bc, bd, be, V, W, X int32
	var bf, bg, Y, v, bh, bi, bj, Z, aa, ab, bk, bl, ac, bm, bn, bo int32
	var F, j, bp, ad, bq, br, bs, ae, bt, bu, bv, bw, bx, by, bz, af int32
	var bA, bB, bC, ag, bD, bE, bF, bG, G, H, bH, bI, I, bJ, bK, ah int32
	var bL, bM, bN, bO, bP, J, bQ, bR, ai, bS, bT, bU, bV, bW, K, bX int32
	var f, bY, aj, ak, w, bZ, b0, b1, al, am, an, b2, b3, ao, x, b4 int32
	var b5, b6, ap, aq, ar, b7, b8, as, b9, ca, cb, L, k, g, cc, at int32
	var au, y, cd, ce, cf, av, aw, ax, cg, ch, ay, z, ci, cj, ck, az int32
	var aA, aB, cl, cm, aC, cn, co, cp, N, l, O, cq, cr, A, cs, ct int32
	var aD, cu, cv, cw, cx, h, cy, aE, aF, B, cz, cA, cB, aG, aH, aI int32
	var cC, cD, aJ, C, cE, cF, cG, aK, aL, aM, cH, cI, aN, cJ, cK, cL int32
	var P, d, cM, cN, cO, cP, aO, cQ, cR, cS, cT, aP, cU, cV, cW, aQ int32
	var cX, o, cY, aR, cZ, c0, c1, p, c2, aS, c3, c4, c5, aT, c6, c7 int32
	var aU, c8, c9, da, db, dc, dd, aV, aW, de, df, dg, dh, di, q, dj int32
	var aX, dk, dl, dm, Q, R, dn, b, do, aY, dp, dq, dr, ds int32
	aZ = m.G0
	c = aZ - 1072
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(n)+32))
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if t == 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if a0&2 != 0 {
		goto a
	}
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(n)+120)) = r
	if t == r {
		D = r
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if a1 != 0 {
		D = r
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+72))
	D = a2
x:
	if D&1 != 0 {
		goto m
	}
	Fn14946(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	E = 9
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = Fn13492(m, a4, c+48, 1024)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	if l1 == 0 {
		goto k
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if a6&8 == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if S != 0 {
		goto F
	}
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if a9 <= 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	Fn21452(m, l1, l0, 8959630, c+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
k:
	if 0 < s {
		goto H
	}
I:
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e != 0 {
		goto J
	}
	j = base.B2i32(s <= 0)
d:
	if s != 0 {
		goto m
	}
	if j != 6 {
		goto m
	}
	if l2 == 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(ae)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, ae, l1, c+47)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if bv != 0 {
		goto y
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+124)))
	by = bx | 1
	*(*uint8)(unsafe.Add(a, uint32(n)+124)) = uint8(by)
	if l1 == 0 {
		goto h
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bz&8 == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if af != 0 {
		goto L
	}
M:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if bC <= 0 {
		goto h
	}
	ag = 8654123
N:
	Fn21452(m, l1, l0, ag, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
h:
	bE = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(bE)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	bG = bF | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(bG)
n:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+124)))
	ds = dr & 251
	*(*uint8)(unsafe.Add(a, uint32(n)+124)) = uint8(ds)
O:
	m.G0 = c + 1072
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(n)+120)) = b
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	dp = do&253 + aY<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(dp)
	if aY != 0 {
		goto n
	}
	dq = *(*int32)(unsafe.Add(a, uint32(n)+120))
	if dq == 0 {
		goto O
	}
	goto n
o:
	Fn21452(m, l1, l0, R, 0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto b
	}
	b = Q
	goto c
P:
	q = 2
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if dj&8 == 0 {
		b = q
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aX != 0 {
		goto Q
	}
	if l0 == 0 {
		b = q
		goto c
	}
R:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	if dm <= 0 {
		b = q
		goto c
	}
	Q = q
	R = 8883295
	goto o
a:
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	di = dh | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(di)
	goto n
l:
	O = 9
S:
	Fn14946(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = Fn13492(m, cr, c+48, 1024)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto b
	}
	if l1 == 0 {
		goto i
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ct&8 == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aD != 0 {
		goto T
	}
	if l0 == 0 {
		goto i
	}
U:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if cw <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	Fn21452(m, l1, l0, 8959606, c+16)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
i:
	if 0 < A {
		goto V
	}
W:
	h = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if h != 0 {
		goto X
	}
	d = base.B2i32(A <= 0)
e:
	switch d {
	case 0, 2:
		goto Y
	default:
	case 3:
		goto Z
	case 6:
		goto aa
	}
	aT = Fn14949(m)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto b
	}
	if l1 == 0 {
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if c7&8 == 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aU != 0 {
		goto ab
	}
	if l0 == 0 {
		goto a
	}
ac:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	if da <= 0 {
		goto a
	}
	if aT != 0 {
		goto ad
	}
	if uint32(d) <= 11 {
		goto ae
	}
	aV = 8640600
af:
	aW = aV
ag:
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	de = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = de
	Fn21452(m, l1, l0, 8955868, c)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	goto a
y:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = 0
	if G == H {
		I = H
		goto z
	}
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if bH != 0 {
		I = H
		goto z
	}
	bI = *(*int32)(unsafe.Add(a, uint32(G)+72))
	I = bI
z:
	if I&1 != 0 {
		goto l
	}
	Fn14946(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	if l1 != 0 {
		goto ah
	}
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = Fn13497(m, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	if K == 1 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if f != 0 {
		goto ai
	}
	k = base.B2i32(K <= 0)
f:
	if k == 3 {
		b = 2
		goto c
	}
	goto l
m:
	if l2 == 0 {
		goto l
	}
	goto y
b:
	return 0
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if a7 <= 0 {
		goto k
	}
	goto G
H:
	if E != 0 {
		E = E - 1
		goto E
	}
	goto I
J:
	if 0 < s {
		F = 0
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	if bb != 0 {
		goto aj
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+124))
	switch T - 1 {
	case 0:
		F = T
		goto p
	case 1:
		goto q
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if U == 3 {
		goto ak
	}
	Y = U
al:
	if Y == 2 {
		goto am
	}
an:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ac = bl - 4
	if uint32(ac) < 5 {
		goto ao
	}
A:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+72)))
	if bm&2 == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+304))
	if bn != 0 {
		goto q
	}
	j = 6
	goto d
p:
	j = F
	goto d
aj:
	j = 1
	goto d
ao:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[67]))))
	F = bo
	goto p
q:
	j = 5
	goto d
ak:
	u = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bc = Fn14235(m, u, 1)
	a = m.M
	if bc != 0 {
		goto ap
	}
	bd = Fn14235(m, u, 2)
	a = m.M
	if bd != 0 {
		goto aq
	}
	be = Fn14235(m, u, 4)
	a = m.M
	if be != 0 {
		goto ar
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf != 0 {
		goto A
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+52))
	Y = bg
	goto al
ap:
	j = 2
	goto d
aq:
	j = 3
	goto d
ar:
	V = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if V == 3 {
		goto as
	}
	W = 5
at:
	if V == 2 {
		goto au
	}
	X = W
av:
	j = X
	goto d
as:
	W = 8
	goto at
au:
	X = 7
	goto av
am:
	v = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bh = Fn14235(m, v, 2)
	a = m.M
	if bh != 0 {
		goto aw
	}
	bi = Fn14235(m, v, 1)
	a = m.M
	if bi != 0 {
		goto ax
	}
	bj = Fn14235(m, v, 4)
	a = m.M
	if bj != 0 {
		goto ay
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if bk != 0 {
		goto A
	}
	goto an
aw:
	j = 3
	goto d
ax:
	j = 2
	goto d
ay:
	Z = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if Z == 3 {
		goto az
	}
	aa = 5
aA:
	if Z == 2 {
		goto aB
	}
	ab = aa
aC:
	j = ab
	goto d
az:
	aa = 8
	goto aA
aB:
	ab = 7
	goto aC
K:
	if l1 == 0 {
		goto h
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bp&8 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ad != 0 {
		goto aD
	}
aE:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if bs <= 0 {
		goto h
	}
	ag = 8763651
	goto N
aD:
	bq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bq <= 0 {
		goto h
	}
	goto aE
L:
	bA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bA <= 0 {
		goto h
	}
	goto M
aF:
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if g != 0 {
		goto aG
	}
	l = base.B2i32(J <= 0)
g:
	if l == 3 {
		goto P
	}
	goto l
ah:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bK&8 == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ah != 0 {
		goto aH
	}
	if l0 == 0 {
		goto j
	}
aI:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if bN <= 0 {
		goto j
	}
	Fn21452(m, l1, l0, 8404179, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto b
	}
j:
	bP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = Fn13497(m, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if J != 1 {
		goto aF
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bR&8 == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ai != 0 {
		goto aJ
	}
	if l0 == 0 {
		goto a
	}
aK:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if bU <= 0 {
		goto a
	}
	Fn21452(m, l1, l0, 8931659, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	goto a
aH:
	if l0 == 0 {
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if 0 < bL {
		goto aI
	}
	goto j
aJ:
	if l0 == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if 0 < bS {
		goto aK
	}
	goto a
ai:
	if 0 < K {
		L = 0
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if bY != 0 {
		goto aL
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+124))
	switch aj - 1 {
	case 0:
		L = aj
		goto r
	case 1:
		goto s
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if ak == 3 {
		goto aM
	}
	ao = ak
aN:
	if ao == 2 {
		goto aO
	}
aP:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	as = b8 - 4
	if uint32(as) < 5 {
		goto aQ
	}
B:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+72)))
	if b9&2 == 0 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+304))
	if ca != 0 {
		goto s
	}
	k = 6
	goto f
r:
	k = L
	goto f
aL:
	k = 1
	goto f
aQ:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[67]))))
	L = cb
	goto r
s:
	k = 5
	goto f
aM:
	w = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bZ = Fn14235(m, w, 1)
	a = m.M
	if bZ != 0 {
		goto aR
	}
	b0 = Fn14235(m, w, 2)
	a = m.M
	if b0 != 0 {
		goto aS
	}
	b1 = Fn14235(m, w, 4)
	a = m.M
	if b1 != 0 {
		goto aT
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b2 != 0 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ao = b3
	goto aN
aR:
	k = 2
	goto f
aS:
	k = 3
	goto f
aT:
	al = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if al == 3 {
		goto aU
	}
	am = 5
aV:
	if al == 2 {
		goto aW
	}
	an = am
aX:
	k = an
	goto f
aU:
	am = 8
	goto aV
aW:
	an = 7
	goto aX
aO:
	x = *(*int32)(unsafe.Add(a, uint32(f)+44))
	b4 = Fn14235(m, x, 2)
	a = m.M
	if b4 != 0 {
		goto aY
	}
	b5 = Fn14235(m, x, 1)
	a = m.M
	if b5 != 0 {
		goto aZ
	}
	b6 = Fn14235(m, x, 4)
	a = m.M
	if b6 != 0 {
		goto a0
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b7 != 0 {
		goto B
	}
	goto aP
aY:
	k = 3
	goto f
aZ:
	k = 2
	goto f
a0:
	ap = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if ap == 3 {
		goto a1
	}
	aq = 5
a2:
	if ap == 2 {
		goto a3
	}
	ar = aq
a4:
	k = ar
	goto f
a1:
	aq = 8
	goto a2
a3:
	ar = 7
	goto a4
aG:
	if 0 < J {
		N = 0
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	if cc != 0 {
		goto a5
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+124))
	switch at - 1 {
	case 0:
		N = at
		goto t
	case 1:
		goto u
	default:
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+52))
	if au == 3 {
		goto a6
	}
	ay = au
a7:
	if ay == 2 {
		goto a8
	}
a9:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aC = cm - 4
	if uint32(aC) < 5 {
		goto ba
	}
C:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+72)))
	if cn&2 == 0 {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(g)+304))
	if co != 0 {
		goto u
	}
	l = 6
	goto g
t:
	l = N
	goto g
a5:
	l = 1
	goto g
ba:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[67]))))
	N = cp
	goto t
u:
	l = 5
	goto g
a6:
	y = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cd = Fn14235(m, y, 1)
	a = m.M
	if cd != 0 {
		goto bb
	}
	ce = Fn14235(m, y, 2)
	a = m.M
	if ce != 0 {
		goto bc
	}
	cf = Fn14235(m, y, 4)
	a = m.M
	if cf != 0 {
		goto bd
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if cg != 0 {
		goto C
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ay = ch
	goto a7
bb:
	l = 2
	goto g
bc:
	l = 3
	goto g
bd:
	av = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if av == 3 {
		goto be
	}
	aw = 5
bf:
	if av == 2 {
		goto bg
	}
	ax = aw
bh:
	l = ax
	goto g
be:
	aw = 8
	goto bf
bg:
	ax = 7
	goto bh
a8:
	z = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ci = Fn14235(m, z, 2)
	a = m.M
	if ci != 0 {
		goto bi
	}
	cj = Fn14235(m, z, 1)
	a = m.M
	if cj != 0 {
		goto bj
	}
	ck = Fn14235(m, z, 4)
	a = m.M
	if ck != 0 {
		goto bk
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if cl != 0 {
		goto C
	}
	goto a9
bi:
	l = 3
	goto g
bj:
	l = 2
	goto g
bk:
	az = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if az == 3 {
		goto bl
	}
	aA = 5
bm:
	if az == 2 {
		goto bn
	}
	aB = aA
bo:
	l = aB
	goto g
bl:
	aA = 8
	goto bm
bn:
	aB = 7
	goto bo
T:
	if l0 == 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if 0 < cu {
		goto U
	}
	goto i
V:
	if O != 0 {
		O = O - 1
		goto S
	}
	goto W
Z:
	p = 2
	if l1 == 0 {
		b = p
		goto c
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if c2&8 == 0 {
		b = p
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aS != 0 {
		goto bp
	}
	if l0 == 0 {
		b = p
		goto c
	}
bq:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if c5 <= 0 {
		b = p
		goto c
	}
	Q = p
	R = 8929162
	goto o
Y:
	o = 1
	if l1 == 0 {
		b = o
		goto c
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cY&8 == 0 {
		b = o
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aR != 0 {
		goto br
	}
	if l0 == 0 {
		b = o
		goto c
	}
bs:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	if c1 <= 0 {
		b = o
		goto c
	}
	Q = o
	R = 8779405
	goto o
aa:
	cM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cN = Fn13497(m, cM)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	if cN == 1 {
		goto bt
	}
	if l1 == 0 {
		goto a
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cT&8 == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aP != 0 {
		goto bu
	}
	if l0 == 0 {
		goto a
	}
bv:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+8))
	if cW <= 0 {
		goto a
	}
	aQ = 8915242
bw:
	Fn21452(m, l1, l0, aQ, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	goto a
X:
	if 0 < A {
		P = 0
		goto v
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	if cy != 0 {
		goto bx
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+124))
	switch aE - 1 {
	case 0:
		P = aE
		goto v
	case 1:
		goto w
	default:
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if aF == 3 {
		goto by
	}
	aJ = aF
bz:
	if aJ == 2 {
		goto bA
	}
bB:
	cI = *(*int32)(unsafe.Add(a, uint32(h)+52))
	aN = cI - 4
	if uint32(aN) < 5 {
		goto bC
	}
D:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+72)))
	if cJ&2 == 0 {
		goto w
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)+304))
	if cK != 0 {
		goto w
	}
	d = 6
	goto e
v:
	d = P
	goto e
bx:
	d = 1
	goto e
bC:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[67]))))
	P = cL
	goto v
w:
	d = 5
	goto e
by:
	B = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cz = Fn14235(m, B, 1)
	a = m.M
	if cz != 0 {
		goto bD
	}
	cA = Fn14235(m, B, 2)
	a = m.M
	if cA != 0 {
		goto bE
	}
	cB = Fn14235(m, B, 4)
	a = m.M
	if cB != 0 {
		goto bF
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if cC != 0 {
		goto D
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)+52))
	aJ = cD
	goto bz
bD:
	d = 2
	goto e
bE:
	d = 3
	goto e
bF:
	aG = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if aG == 3 {
		goto bG
	}
	aH = 5
bH:
	if aG == 2 {
		goto bI
	}
	aI = aH
bJ:
	d = aI
	goto e
bG:
	aH = 8
	goto bH
bI:
	aI = 7
	goto bJ
bA:
	C = *(*int32)(unsafe.Add(a, uint32(h)+44))
	cE = Fn14235(m, C, 2)
	a = m.M
	if cE != 0 {
		goto bK
	}
	cF = Fn14235(m, C, 1)
	a = m.M
	if cF != 0 {
		goto bL
	}
	cG = Fn14235(m, C, 4)
	a = m.M
	if cG != 0 {
		goto bM
	}
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if cH != 0 {
		goto D
	}
	goto bB
bK:
	d = 3
	goto e
bL:
	d = 2
	goto e
bM:
	aK = *(*int32)(unsafe.Add(a, uint32(C)+32))
	if aK == 3 {
		goto bN
	}
	aL = 5
bO:
	if aK == 2 {
		goto bP
	}
	aM = aL
bQ:
	d = aM
	goto e
bN:
	aL = 8
	goto bO
bP:
	aM = 7
	goto bQ
bt:
	if l1 == 0 {
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cP&8 == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aO != 0 {
		goto bR
	}
	if l0 == 0 {
		goto a
	}
bS:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	if cS <= 0 {
		goto a
	}
	aQ = 8931659
	goto bw
bR:
	if l0 == 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if 0 < cQ {
		goto bS
	}
	goto a
bu:
	if l0 == 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if 0 < cU {
		goto bv
	}
	goto a
br:
	if l0 == 0 {
		b = o
		goto c
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if cZ <= 0 {
		b = o
		goto c
	}
	goto bs
bp:
	if l0 == 0 {
		b = p
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if c3 <= 0 {
		b = p
		goto c
	}
	goto bq
ab:
	if l0 == 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if 0 < c8 {
		goto ac
	}
	goto a
ad:
	db = Fn22016(m, aT, c+48, 1024)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	aW = db
	goto ag
ae:
	dd = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[68])))
	aV = dd
	goto af
Q:
	if l0 == 0 {
		b = q
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if 0 < dk {
		goto R
	}
	b = q
	goto c
}
func Fn22350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var H, bx, by, b, aA, j, k, bz, bA, bB, I, J, l, aB, aC, bC int32
	var aD, K, bD, bE, bF, bG, bH, L, n, aE, bI, aF, aG, N, bJ, bK int32
	var bL, bM, bN, o, p, aH, aI, O, aJ, bO, aK, P, bP, bQ, bR, bS int32
	var bT, aL, Q, bU, aM, R, bV, bW, bX, bY, bZ, q, r, s, aN, S int32
	var T, aO, aP, c, aQ, d, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var U, V, h, W, ca, cb, cc, cd, ce, X, Y, e, cf, Z, aa, ab int32
	var aR, aS, aT, cg, aU, aV, ac, aW, ad, ae, aX, aY, aZ, a0, f, ch int32
	var af, a1, ci, cj, a2, t, a3, ag, u, a4, ah, ck, a5, ai, cl, cm int32
	var cn, co, cp, aj, v, a6, cq, a7, a8, ak, cr, cs, ct, cu, cv, w int32
	var x, a9, ba, bb, y, al, z, am, bc, A, bd, an, B, be, ao, cw int32
	var bf, ap, cx, cy, cz, cA, cB, aq, C, bg, cC, bh, bi, ar, cD, cE int32
	var cF, cG, cH, D, E, bj, bk, bl, bm, bn, bo, bp, as, at, bq, cI int32
	var au, av, br, bs, bt, cJ, bu, bv, i, g, cK int32
	var F, bw, G, aw, ax, ay, az int64
	H = 0
	bx = m.G0
	m.G0 = bx - 32
	by = m.G0
	if by < H {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	k = *(*int32)(unsafe.Add(a, uint32(aA)))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if bz == 0 {
		q = k
		r = j
		G = F
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bA != 0 {
		q = k
		r = j
		G = F
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	I = base.I32_wrap_i64(int64(uint64(F) >> 32))
	if 0 < I {
		goto k
	}
	O = k
	aJ = j
l:
	bO = 255
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bO)
	aK = aJ - 1
	if aK != 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bQ = m.T0[bP].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	aL = bS
	Q = bT
o:
	bU = bB - 48
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(bU)
	bw = 0
	aM = aL - 1
	if aM != 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bW = m.T0[bV].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	q = bZ
	r = bY
	G = bw
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if s <= 0 {
		goto e
	}
	if s != 1 {
		goto r
	}
	V = H
s:
	h = 2
	W = b + 192 + V*12
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	cb = *(*int32)(unsafe.Add(a, uint32(l1+ca<<(uint(h)%32))))
	cc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cb+l2<<(uint(h)%32)+cc<<(uint(h)%32))))
	ce = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(b+148+V<<(uint(h)%32)))) = cd + ce*l3<<(uint(h)%32)
e:
	if l4 == 0 {
		goto t
	}
	X = q
	Y = r
	aw = G
	e = 0
u:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if 0 < cf {
		goto v
	}
	au = X
	av = Y
	az = aw
w:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(br))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = az
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if bs != 0 {
		goto x
	}
y:
	bv = e + 1
	if bv != l4 {
		X = au
		Y = av
		aw = az
		e = bv
		goto u
	}
	i = l4
c:
	g = i
b:
	cK = m.G0
	m.G0 = cK + 32
	return g
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	J = k
	l = int32(int64(base.I32_wrap_i64(F)) | int64(int32(127)<<(uint(17-I)%32)))
	aB = I + 15
	aC = j
z:
	bC = int32(uint32(l) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bC)
	aD = aC - 1
	if aD != 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bE = m.T0[bD].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto B
	}
	bG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bG
	n = bH
C:
	aE = 16711680
	if l&aE != aE {
		o = L
		p = n
		goto f
	}
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bI)
	aF = 1
	aG = L - aF
	if aG != 0 {
		o = aG
		p = n + aF
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	bK = m.T0[bJ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto D
	}
	bM = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(N)))
	o = bM
	p = bN
f:
	aH = 8
	aI = aB - aH
	if 15 < aI {
		J = p
		l = l << (uint(aH) % 32)
		aB = aI
		aC = o
		goto z
	}
	O = p
	aJ = o
	goto l
A:
	L = aD
	n = J + 1
	goto C
a:
	return 0
B:
	g = 0
	goto b
D:
	g = 0
	goto b
m:
	aL = aK
	Q = O + 1
	goto o
n:
	g = 0
	goto b
p:
	q = Q + 1
	r = aM
	G = bw
	goto d
q:
	g = 0
	goto b
r:
	aN = 0
	S = aN
	T = aN
	aO = H
E:
	aP = S + b
	c = 2
	aQ = l2 << (uint(c) % 32)
	d = T + b
	b0 = *(*int32)(unsafe.Add(a, uint32(d+192)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1+b0<<(uint(c)%32))))
	b2 = *(*int32)(unsafe.Add(a, uint32(d+196)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aQ+b1+b2<<(uint(c)%32))))
	b4 = *(*int32)(unsafe.Add(a, uint32(d+200)))
	*(*int32)(unsafe.Add(a, uint32(aP+148))) = b3 + b4*l3<<(uint(c)%32)
	b5 = *(*int32)(unsafe.Add(a, uint32(d+204)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l1+b5<<(uint(c)%32))))
	b7 = *(*int32)(unsafe.Add(a, uint32(d+208)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b6+aQ+b7<<(uint(c)%32))))
	b9 = *(*int32)(unsafe.Add(a, uint32(d+212)))
	*(*int32)(unsafe.Add(a, uint32(aP+152))) = b8 + b9*l3<<(uint(c)%32)
	U = aO + c
	if s&2147483646 != U {
		S = S + 8
		T = T + 24
		aO = U
		goto E
	}
	if s&1 == 0 {
		goto e
	}
	V = U
	goto s
t:
	g = 0
	goto b
v:
	Z = 0
	aa = X
	ab = Y
	ax = aw
F:
	aR = 2
	aS = Z << (uint(aR) % 32)
	aT = *(*int32)(unsafe.Add(a, uint32(b+52+aS)))
	cg = *(*int32)(unsafe.Add(a, uint32(aS+(b+312))))
	aU = b + 148 + cg<<(uint(aR)%32)
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV + 4
	ac = *(*int32)(unsafe.Add(a, uint32(aV)))
	if ac&32768 != 0 {
		goto G
	}
	ae = ac & 32767
	if ae != 0 {
		aY = ae
		aZ = ae
		goto g
	}
	aX = 0
	a0 = aX
	f = aX
H:
	ch = *(*int32)(unsafe.Add(a, uint32(aT+f<<2)))
	af = int32(*(*int8)(unsafe.Add(a, uint32(aT+f)+1024)))
	if af == 0 {
		goto I
	}
J:
	a2 = -1
	t = af + base.I32_wrap_i64(int64(uint64(ax)>>32))
	a3 = int32(int64(base.I32_wrap_i64(ax)) | int64(ch&int32(int64(a2<<(uint(af)%32))^int64(a2))<<(uint(24-t)%32)))
	if 8 <= t {
		goto K
	}
	y = aa
	al = a3
	z = ab
	am = t
L:
	if f&47 != 0 {
		goto M
	}
	as = y
	at = z
	ay = base.I64_extend_i32_u(al) | base.I64_extend_i32_u(am)<<32
N:
	bq = Z + 1
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if bq < cI {
		Z = bq
		aa = as
		ab = at
		ax = ay
		goto F
	}
	au = as
	av = at
	az = ay
	goto w
g:
	a0 = aY
	f = 32 - base.I32_clz(aZ)
	goto H
G:
	aW = (0 - ac) & 32767
	if aW != 0 {
		goto O
	}
	ad = 32768
P:
	aY = ad ^ -1
	aZ = ad
	goto g
O:
	ad = aW
	goto P
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a1)+20)) = 40
	ci = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.T0[ci].(func(*base.Module, int32))(m, l0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto J
K:
	ag = aa
	u = a3
	a4 = ab
	ah = t
Q:
	ck = int32(uint32(u) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ck)
	a5 = a4 - 1
	if a5 != 0 {
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		i = e
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = co
	v = cp
S:
	a6 = 16711680
	if u&a6 != a6 {
		w = aj
		x = v
		goto h
	}
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(cq)
	a7 = 1
	a8 = aj - a7
	if a8 != 0 {
		w = a8
		x = v + a7
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	cs = m.T0[cr].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		i = e
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(ak)))
	w = cu
	x = cv
h:
	a9 = 8
	ba = ah - a9
	bb = u << (uint(a9) % 32)
	if 15 < uint32(ah) {
		ag = x
		u = bb
		a4 = w
		ah = ba
		goto Q
	}
	y = x
	al = bb
	z = w
	am = ba
	goto L
R:
	aj = a5
	v = ag + 1
	goto S
M:
	bc = -1
	A = am + f
	bd = int32(int64(a0&int32(int64(bc<<(uint(f)%32))^int64(bc))<<(uint(24-A)%32)) | int64(al))
	if 8 <= A {
		goto T
	}
	bm = y
	bn = bd
	bo = z
	bp = A
U:
	as = bm
	at = bo
	ay = base.I64_extend_i32_u(bn) | base.I64_extend_i32_u(bp)<<32
	goto N
T:
	an = y
	B = bd
	be = z
	ao = A
V:
	cw = int32(uint32(B) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(cw)
	bf = be - 1
	if bf != 0 {
		goto W
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	cy = m.T0[cx].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		i = e
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = cA
	C = cB
X:
	bg = 16711680
	if B&bg != bg {
		D = aq
		E = C
		goto i
	}
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cC)
	bh = 1
	bi = aq - bh
	if bi != 0 {
		D = bi
		E = C + bh
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE == 0 {
		i = e
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ar)))
	D = cG
	E = cH
i:
	bj = 8
	bk = ao - bj
	bl = B << (uint(bj) % 32)
	if 15 < uint32(ao) {
		an = E
		B = bl
		be = D
		ao = bk
		goto V
	}
	bm = E
	bn = bl
	bo = D
	bp = bk
	goto U
W:
	aq = bf
	C = an + 1
	goto X
x:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bt != 0 {
		goto Y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = (cJ + 1) & 7
	bu = bs
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bu - 1
	goto y
Y:
	bu = bt
	goto Z
}
func Fn22688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aV, v, aW, aX, h, w, b, j, H, aY, C, aZ, I, J, a0, D int32
	var a1, K, E, L, a2, x, a3, k, a4, a5, y, z, N, O, a6, a7 int32
	var n, a8, a9, r, P, Q, ba, bb, o, R, S, bc, bd, s, T, U int32
	var V, W, c, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, d, i, F, be, e, p, aq, t, ar, q int32
	var as, u, at, au, av, aw, ax, ay, G, az, l, A, bf, B, aA, aB int32
	var f, g, bg, bh, aC, aD, aE, aF, aG, aH, bi, bj, aI, aJ, aK, bk int32
	var bl, aL, aM, aN, aO, bm, bn, aP, aQ, aR, bo, bp, aS, aT, bq, br int32
	var bs, aU int32
	aV = m.G0
	v = aV - 416
	m.G0 = v
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	w = 0
	for {
		b = w + v
		j = w + aX
		H = 192
		aY = *(*int32)(unsafe.Add(a, uint32(j+H)))
		C = 96
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(h+C))))
		I = aY * aZ
		J = 128
		a0 = *(*int32)(unsafe.Add(a, uint32(j+J)))
		D = -64
		a1 = int32(*(*int16)(unsafe.Add(a, uint32(h-D))))
		K = a0 * a1
		E = I + K
		L = E * 9465
		a2 = *(*int32)(unsafe.Add(a, uint32(j-D)))
		x = 32
		a3 = int32(*(*int16)(unsafe.Add(a, uint32(h+x))))
		k = a2 * a3
		a4 = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		a5 = *(*int32)(unsafe.Add(a, uint32(j)))
		y = a4*a5<<13 | 1024
		z = K - I
		N = y + z*793
		O = L + k*11249 + N
		a6 = *(*int32)(unsafe.Add(a, uint32(j+C)))
		a7 = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		n = a6 * a7
		a8 = *(*int32)(unsafe.Add(a, uint32(j+x)))
		a9 = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		r = a8 * a9
		P = (n + r) * 10832
		Q = 160
		ba = *(*int32)(unsafe.Add(a, uint32(j+Q)))
		bb = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		o = ba * bb
		R = (o + r) * 9534
		S = 224
		bc = *(*int32)(unsafe.Add(a, uint32(j+S)))
		bd = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		s = bc * bd
		T = s + r
		U = 7682
		V = T * U
		W = P + r*-16549 + R + V
		c = 11
		*(*int32)(unsafe.Add(a, uint32(b+384))) = (O - W) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b))) = (O + W) >> (uint(c) % 32)
		X = z*3989 + y
		Y = E * 2592
		Z = X + (k*8672 - Y)
		aa = (s + n) * -9534
		ab = (n + o) * -2773
		ac = aa + (P + n*6859 + ab)
		*(*int32)(unsafe.Add(a, uint32(b+352))) = (Z - ac) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+x))) = (Z + ac) >> (uint(c) % 32)
		ad = (s + o) * -5384
		ae = ab + o*-12879 + R + ad
		af = k*4108 - L + N
		*(*int32)(unsafe.Add(a, uint32(b-D))) = (ae + af) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+320))) = (af - ae) >> (uint(c) % 32)
		ag = aa + s*18068 + V + ad
		ah = z*-7678 + y
		ai = E * 3570
		aj = ah + (k*-1396 - ai)
		*(*int32)(unsafe.Add(a, uint32(b+C))) = (ag + aj) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+288))) = (aj - ag) >> (uint(c) % 32)
		ak = T*2773 + (o-n)*U
		al = ak + r*2611 + n*-3818
		am = ai + k*-6581 + ah
		*(*int32)(unsafe.Add(a, uint32(b+J))) = (al + am) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+256))) = (am - al) >> (uint(c) % 32)
		an = ak + o*3150 + s*-14273
		ao = Y + k*-10258 + X
		*(*int32)(unsafe.Add(a, uint32(b+Q))) = (an + ao) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+S))) = (ao - an) >> (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(b+H))) = ((z-k)*11585 + y) >> (uint(c) % 32)
		ap = w + 4
		if ap != x {
			h = h + 2
			w = ap
			continue
		}
		break
		break
	}
	d = aW + 128
	i = v
	F = 0
	for {
		be = *(*int32)(unsafe.Add(a, uint32(l3+F)))
		e = be + l4
		p = *(*int32)(unsafe.Add(a, uint32(i+12)))
		aq = 4
		t = *(*int32)(unsafe.Add(a, uint32(i+aq)))
		ar = (p + t) * 10832
		q = *(*int32)(unsafe.Add(a, uint32(i+20)))
		as = (q + t) * 9534
		u = *(*int32)(unsafe.Add(a, uint32(i+28)))
		at = u + t
		au = 7682
		av = at * au
		aw = ar + t*-16549 + as + av
		ax = *(*int32)(unsafe.Add(a, uint32(i+24)))
		ay = *(*int32)(unsafe.Add(a, uint32(i+16)))
		G = ax + ay
		az = G * 9465
		l = *(*int32)(unsafe.Add(a, uint32(i+8)))
		A = ay - ax
		bf = *(*int32)(unsafe.Add(a, uint32(i)))
		B = bf<<13 + 131072
		aA = A*793 + B
		aB = az + l*11249 + aA
		f = 18
		g = 1023
		bg = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aw+aB)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bg)
		bh = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aB-aw)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(bh)
		aC = (p + u) * -9534
		aD = (p + q) * -2773
		aE = aC + (ar + p*6859 + aD)
		aF = A*3989 + B
		aG = G * 2592
		aH = aF + (l*8672 - aG)
		bi = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aE+aH)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bi)
		bj = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aH-aE)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bj)
		aI = (q + u) * -5384
		aJ = aD + q*-12879 + as + aI
		aK = l*4108 - az + aA
		bk = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aJ+aK)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bk)
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aK-aJ)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(bl)
		aL = aC + u*18068 + av + aI
		aM = A*-7678 + B
		aN = G * 3570
		aO = aM + (l*-1396 - aN)
		bm = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aL+aO)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bm)
		bn = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aO-aL)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(bn)
		aP = at*2773 + (q-p)*au
		aQ = aP + t*2611 + p*-3818
		aR = aN + l*-6581 + aM
		bo = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aQ+aR)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bo)
		bp = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aR-aQ)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(bp)
		aS = aP + q*3150 + u*-14273
		aT = aG + l*-10258 + aF
		bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aS+aT)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(bq)
		br = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aT-aS)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(br)
		bs = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32((A-l)*11585+B)>>(uint(f)%32))&g))))
		*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bs)
		aU = F + aq
		if aU != 52 {
			i = i + 32
			F = aU
			continue
		}
		break
		break
	}
	m.G0 = v + 416
	return
}
func Fn22762(m *base.Module, l0 int32) {
	a := m.M
	var aI, aJ, b, t, aK, r, u, aL, v, c, aM, d, w, x, aN, aO int32
	var y, aP, aQ, aR, z, aS, aT, aU, A, aV, B, e, C, s, aW, aX int32
	var D, aY, aZ, a0, E, a1, a2, a3, f, F, G, a4, a5, H, a6, a7 int32
	var a8, I, a9, ba, bb, bc, bd, be, g, J, K, bf, bg, L, bh, bi int32
	var bj, N, bk, bl, bm, O, bn, P, h, Q, R, bo, S, bp, bq, br int32
	var T, bs, bt, bu, bv, i, U, V, bw, bx, W, by, bz, bA, X, bB int32
	var bC, bD, Y, j, Z, aa, bE, bF, ab, bG, bH, bI, ac, bJ, bK, k int32
	var ad, ae, bL, bM, af, bN, bO, bP, ag, bQ, bR, bS, ah, ai, bT, l int32
	var aj, ak, bU, bV, al, bW, bX, bY, am, bZ, b0, b1, an, b2, ao, n int32
	var ap, aq, b3, b4, ar, b5, b6, b7, as, b8, b9, ca, at, o, au, av int32
	var cb, cc, aw, cd, ce, cf, ax, cg, ch, ay, p, az, aA, ci, cj, aB int32
	var ck, cl, cm, aC, cn, co, cp, aD, q, aE, aF, cq, cr, aG, cs, ct int32
	var cu, aH, cv, cw, cx int32
	aI = m.G0
	m.G0 = aI - 32
	aJ = m.G0
	if aJ < 0 {
		goto u
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = (t + aK - 1) & -65536
	if r < t {
		goto v
	}
	u = r
w:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = u << (uint(aL) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 134217728 <= uint32(v) {
		goto x
	}
	if c == 0 {
		goto y
	}
	if c < 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if be != 0 {
		goto f
	}
	P = c
z:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + R
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(P)
	bo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = bo - R
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = S
	if S != 0 {
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = 24
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	m.T0[bs].(func(*base.Module, int32))(m, l0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
c:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bu == 0 {
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bv != 0 {
		goto h
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + aa
	bE = 255
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = bF - aa
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	if ab != 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = 24
	bJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.T0[bJ].(func(*base.Module, int32))(m, l0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad + ae
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	af = bM - ae
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = af
	if af != 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = m.T0[bN].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = 24
	bQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.T0[bQ].(func(*base.Module, int32))(m, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
k:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ah = bS - 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	if ah != 0 {
		goto i
	}
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ai&134215680 == 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bT != 0 {
		goto l
	}
	ao = ai
A:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + aq
	b3 = int32(uint32(ao) >> 19)
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ar = b4 - aq
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ar
	if ar != 0 {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = 24
	b8 = *(*int32)(unsafe.Add(a, uint32(as)))
	m.T0[b8].(func(*base.Module, int32))(m, l0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
m:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+20))
	at = 133693440
	if ca&at != at {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = au + av
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(cb)
	cc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aw = cc - av
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aw
	if aw != 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = 24
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.T0[cg].(func(*base.Module, int32))(m, l0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ay&522240 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = az + aA
	ci = int32(uint32(ay) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aB = cj - aA
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aB
	if aB != 0 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cl = m.T0[ck].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = 24
	cn = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.T0[cn].(func(*base.Module, int32))(m, l0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
n:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = 522240
	if cp&aD != aD {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + aF
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(cq)
	cr = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aG = cr - aF
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aG
	if aG != 0 {
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = 24
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.T0[cv].(func(*base.Module, int32))(m, l0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
b:
	cx = m.G0
	m.G0 = cx + 32
	return
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	u = r | 32768
	goto w
x:
	if c < 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aM != 0 {
		goto o
	}
	B = c
B:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = C + s
	aW = B + s
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = aX - s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	if D != 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = 24
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	m.T0[a1].(func(*base.Module, int32))(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a3 != 254 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = F + G
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = a5 - G
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	if H != 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 24
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	m.T0[a9].(func(*base.Module, int32))(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
d:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb + bc
	goto g
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w + x
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = aO - x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	if y != 0 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 24
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	m.T0[aS].(func(*base.Module, int32))(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
q:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = aU - 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	if A != 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = aV
	goto B
a:
	return
y:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd + 1
	goto c
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = J + K
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = bg - K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	if L != 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bi = m.T0[bh].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 24
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	m.T0[bk].(func(*base.Module, int32))(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
r:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = bm - 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	if O != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = bn
	goto z
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = U + V
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = bx - V
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = W
	if W != 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = 24
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	m.T0[bB].(func(*base.Module, int32))(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
s:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Y = bD - 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	if Y != 0 {
		goto h
	}
	goto i
l:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + ak
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = bV - ak
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = al
	if al != 0 {
		goto t
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bX = m.T0[bW].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = 24
	bZ = *(*int32)(unsafe.Add(a, uint32(am)))
	m.T0[bZ].(func(*base.Module, int32))(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	an = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	if an != 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ao = b2
	goto A
}
func Fn23025(m *base.Module, l0 int32) {
	a := m.M
	var d, aJ, b, aK, aL, e, f, aM, aN, g, h, aO, i, aP, j, k int32
	var aQ, aR, aS, l, aT, n, o, aU, aV, aW, p, aX, q, r, aY, aZ int32
	var a0, s, a1, t, u, a2, a3, a4, v, a5, w, x, a6, a7, a8, y int32
	var a9, z, A, ba, bb, bc, B, bd, C, D, be, bf, bg, E, bh, F int32
	var G, bi, bj, bk, H, bl, I, J, bm, bn, bo, K, bp, L, N, bq int32
	var br, bs, O, bt, P, Q, bu, bv, bw, R, bx, S, T, by, bz, bA int32
	var U, bB, V, W, bC, bD, bE, X, bF, Y, Z, bG, bH, bI, aa, bJ int32
	var ab, ac, bK, bL, bM, ad, bN, ae, af, bO, bP, bQ, bR, bS, ag, bT int32
	var ah, ai, bU, bV, bW, aj, bX, ak, al, bY, bZ, b0, am, b1, an, ao int32
	var b2, b3, b4, ap, b5, aq, ar, b6, b7, b8, as, b9, at, au, ca, cb int32
	var cc, av, cd, aw, ax, ce, cf, cg, ay, ch, az, aA, ci, cj, aB, aC int32
	var ck, aD, cl, aE, aF, cm, cn, co, aG, cp, aH, aI, cq, cr, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aM, aQ, aU, aY, a2, a6, ba, be, bi, bm, bq, bu, by, bC, bG, bK
	_, _, _, _, _, _, _, _, _, _ = bO, bU, bY, b2, b6, ca, ce, ci, cm, cq
	d = 0
	aJ = m.G0
	b = aJ - 16
	m.G0 = b
	aK = 46
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aK)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if e < d {
		goto b
	}
	f = e >> 5
c:
	aM = Fn26644(m, l0+4, d, f, b+14, 0, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	if g&1 != 0 {
		goto d
	}
	h = g & 30
e:
	*(*uint16)(unsafe.Add(a, uint32(l0)+72)) = uint16(h)
	aO = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aO)
	i = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if j < i {
		goto f
	}
	k = j >> 5
g:
	aQ = Fn26644(m, l0+132, i, k, b+14, 0, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 37
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aS)
	l = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+200)))
	if n < l {
		goto h
	}
	o = n >> 5
i:
	aU = Fn26644(m, l0+196, l, o, b+14, 0, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aW)
	p = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+264)))
	if q < p {
		goto j
	}
	r = q >> 5
k:
	aY = Fn26644(m, l0+260, p, r, b+14, 0, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 49
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(a0)
	s = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1160)))
	if t < s {
		goto l
	}
	u = t >> 5
m:
	a2 = Fn26644(m, l0+1156, s, u, b+14, 0, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 50
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(a4)
	v = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+1228))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1224)))
	if w < v {
		goto n
	}
	x = w >> 5
o:
	a6 = Fn26644(m, l0+1220, v, x, b+14, 0, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = 51
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(a8)
	y = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+1292))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1288)))
	if z < y {
		goto p
	}
	A = z >> 5
q:
	ba = Fn26644(m, l0+1284, y, A, b+14, 0, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 52
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bc)
	B = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+1356))
	C = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1352)))
	if C < B {
		goto r
	}
	D = C >> 5
s:
	be = Fn26644(m, l0+1348, B, D, b+14, 0, 1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 53
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bg)
	E = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+1420))
	F = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1416)))
	if F < E {
		goto t
	}
	G = F >> 5
u:
	bi = Fn26644(m, l0+1412, E, G, b+14, 0, 1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = 54
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bk)
	H = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+1484))
	I = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1480)))
	if I < H {
		goto v
	}
	J = I >> 5
w:
	bm = Fn26644(m, l0+1476, H, J, b+14, 0, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 55
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bo)
	K = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+1548))
	L = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1544)))
	if L < K {
		goto x
	}
	N = L >> 5
y:
	bq = Fn26644(m, l0+1540, K, N, b+14, 0, 1)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 56
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bs)
	O = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+1612))
	P = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1608)))
	if P < O {
		goto z
	}
	Q = P >> 5
A:
	bu = Fn26644(m, l0+1604, O, Q, b+14, 0, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = 57
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bw)
	R = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+1676))
	S = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1672)))
	if S < R {
		goto B
	}
	T = S >> 5
C:
	by = Fn26644(m, l0+1668, R, T, b+14, 0, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = 35
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bA)
	U = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	V = int32(*(*int16)(unsafe.Add(a, uint32(l0)+328)))
	if V < U {
		goto D
	}
	W = V >> 5
E:
	bC = Fn26644(m, l0+324, U, W, b+14, 0, 1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = 43
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bE)
	X = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+456)))
	if Y < X {
		goto F
	}
	Z = Y >> 5
G:
	bG = Fn26644(m, l0+452, X, Z, b+14, 0, 1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bI)
	aa = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+392)))
	if ab < aa {
		goto H
	}
	ac = ab >> 5
I:
	bK = Fn26644(m, l0+388, aa, ac, b+14, 0, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = 164
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bM)
	ad = 0
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+524))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l0)+520)))
	if ae < ad {
		goto J
	}
	af = ae >> 5
K:
	bO = Fn26644(m, l0+516, ad, af, b+14, 0, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23891424
	Fn26639(m, l0+580, 1, b+8, 2)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	bS = 46
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bS)
	ag = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(l0)+648)))
	if ah < ag {
		goto L
	}
	ai = ah >> 5
M:
	bU = Fn26644(m, l0+644, ag, ai, b+14, 0, 1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = 69
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(bW)
	aj = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(l0)+712)))
	if ak < aj {
		goto N
	}
	al = ak >> 5
O:
	bY = Fn26644(m, l0+708, aj, al, b+14, 0, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = 8240
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(b0)
	am = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	an = int32(*(*int16)(unsafe.Add(a, uint32(l0)+776)))
	if an < am {
		goto P
	}
	ao = an >> 5
Q:
	b2 = Fn26644(m, l0+772, am, ao, b+14, 0, 1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = 42
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(b4)
	ap = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(l0)+840)))
	if aq < ap {
		goto R
	}
	ar = aq >> 5
S:
	b6 = Fn26644(m, l0+836, ap, ar, b+14, 0, 1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = 8734
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(b8)
	as = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	at = int32(*(*int16)(unsafe.Add(a, uint32(l0)+904)))
	if at < as {
		goto T
	}
	au = at >> 5
U:
	ca = Fn26644(m, l0+900, as, au, b+14, 0, 1)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(cc)
	av = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+972))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(l0)+968)))
	if aw < av {
		goto V
	}
	ax = aw >> 5
W:
	ce = Fn26644(m, l0+964, av, ax, b+14, 0, 1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = 64
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(cg)
	ay = 0
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+1036))
	az = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1032)))
	if az < ay {
		goto X
	}
	aA = az >> 5
Y:
	ci = Fn26644(m, l0+1028, ay, aA, b+14, 0, 1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1096)))
	if aB&1 != 0 {
		goto Z
	}
	aC = aB & 30
aa:
	*(*uint16)(unsafe.Add(a, uint32(l0)+1096)) = uint16(aC)
	ck = 215
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ck)
	aD = 0
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+1740))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1736)))
	if aE < aD {
		goto ab
	}
	aF = aE >> 5
ac:
	cm = Fn26644(m, l0+1732, aD, aF, b+14, 0, 1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = 126
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(co)
	aG = 0
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+1804))
	aH = int32(*(*int16)(unsafe.Add(a, uint32(l0)+1800)))
	if aH < aG {
		goto ad
	}
	aI = aH >> 5
ae:
	cq = Fn26644(m, l0+1796, aG, aI, b+14, 0, 1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2426)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+1924)) = 48
	*(*uint16)(unsafe.Add(a, uint32(l0)+2424)) = uint16(c)
	m.G0 = b + 16
	return
b:
	f = aL
	goto c
a:
	return
d:
	h = 2
	goto e
f:
	k = aP
	goto g
h:
	o = aT
	goto i
j:
	r = aX
	goto k
l:
	u = a1
	goto m
n:
	x = a5
	goto o
p:
	A = a9
	goto q
r:
	D = bd
	goto s
t:
	G = bh
	goto u
v:
	J = bl
	goto w
x:
	N = bp
	goto y
z:
	Q = bt
	goto A
B:
	T = bx
	goto C
D:
	W = bB
	goto E
F:
	Z = bF
	goto G
H:
	ac = bJ
	goto I
J:
	af = bN
	goto K
L:
	ai = bT
	goto M
N:
	al = bX
	goto O
P:
	ao = b1
	goto Q
R:
	ar = b5
	goto S
T:
	au = b9
	goto U
V:
	ax = cd
	goto W
X:
	aA = ch
	goto Y
Z:
	aC = 2
	goto aa
ab:
	aF = cl
	goto ac
ad:
	aI = cp
	goto ae
}
func Fn23230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, af, bj, ag, ah, ai, aj, ak, B, bk, al, bl, bm, bn, u, v int32
	var C, bo, D, bp, am, an, E, ao, ap, w, F, G, c, aq, g, H int32
	var d, n, e, h, o, bq, br, ar, as, at, I, J, bs, bt, bu, bv int32
	var bw, au, av, bx, by, bz, bA, bB, bC, aw, ax, bD, bE, bF, bG, bH int32
	var ay, bI, az, bJ, bK, aA, aB, aC, aD, bL, bM, bN, bO, aE, aF, bP int32
	var bQ, aG, aH, aI, b, f, aJ, aK, bR, bS, bT, bU, aL, aM, p, bV int32
	var bW, K, aN, bX, q, bY, aO, bZ, b0, b1, b2, aP, aQ, r, b3, b4 int32
	var L, aR, aS, aT, s, aU, aV, aW, b5, b6, b7, N, x, aX, O, b8 int32
	var b9, y, ca, cb, cc, cd, aY, aZ, ce, a0, a1, a2, a3, cf, cg, ch int32
	var ci, a4, a5, cj, a6, t, P, a7, ck, cl, cm, cn, a8, a9, co, ba int32
	var i, j, k, bb, Q, R, S, T, U, V, z, W, X, Y, Z, aa int32
	var ab, bc, bd, be, bf, cp, ac, bg, cq, bh, bi int32
	var A, ad, cr, ae, cs int64
	l = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if af <= l {
		goto B
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	if base.I64_extend_i32_u(af) <= A {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ah = base.I32_wrap_i64(A)
	ai = *(*int32)(unsafe.Add(a, uint32(ag+ah<<4)+8))
	if A <= 0 {
		u = ai
		v = 0
		goto e
	}
	aj = ah
	ak = ag
	B = ai
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = ak + aj<<4
	bl = *(*int32)(unsafe.Add(a, uint32(al-16)))
	if bk != bl {
		u = B
		v = 0
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(al-12)))
	u = B
	v = base.B2i32(bm == bn)
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if l2&255 == 0 {
		D = l
		goto h
	}
	if C != int32(uint32(l2&240)>>4) {
		D = l
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = base.B2i32(bo == l2&15)
h:
	if C == 2 {
		goto E
	}
	am = l
F:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if an <= E {
		goto G
	}
	ac = E
	bg = C
H:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bg
	return 0
B:
	u = -1
	v = 0
	goto e
C:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aj = base.I32_wrap_i64(A)
	ak = bj
	B = -1
	goto D
E:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = base.B2i32(bp == 0)
	goto F
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g & 15
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = int32(uint32(g&240) >> 4)
	return 1
G:
	ao = l2 & 15
	ap = l0 + 8
	w = l0 + 88
	F = int32(uint32(l2&240) >> 4)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	c = an + G
	aq = G + E
	g = l
	H = G
	d = -1
	n = v
	e = u
	h = D
	o = am
I:
	if c < aq {
		goto J
	}
	as = 23895704
K:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	I = g & 255
	if I != 0 {
		goto L
	}
	if base.B2i32(H < c)&n == 0 {
		aI = n
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = bH - 1
	bI = *(*int32)(unsafe.Add(a, uint32(bG+ay<<4)+12))
	az = c - bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bK != 0 {
		goto M
	}
	aA = w
N:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(az+aA))))
	if aB != 49 {
		goto O
	}
	aC = 3
	aD = 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch bL {
	case 0:
		aE = aD
		goto k
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = bf
	bg = cp
	goto H
J:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if br != 0 {
		goto S
	}
	ar = w
T:
	as = ar + c
	goto K
S:
	ar = bq
	goto T
l:
	goto R
f:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	be = bc + bd
	if z < be {
		c = z + 1
		aq = be
		g = W
		H = bd
		d = X
		n = Y
		e = Z
		h = aa
		o = ab
		goto I
	}
	bf = bc
	goto l
g:
	z = Q
	W = 0
	X = R
	Y = S
	Z = T
	aa = U
	ab = V
	goto f
L:
	if at&255 == I {
		goto U
	}
	J = c - H
	if I == 38 {
		goto m
	}
	if g&240 == 48 {
		goto m
	}
	bs = Fn25960(m, 1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bw != 0 {
		goto V
	}
	au = ap
W:
	av = Fn26582(m, bs, bu<<1+au, J, 1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto c
	}
	if av <= d {
		goto n
	}
	by = Fn25960(m, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bC != 0 {
		goto X
	}
	aw = ap
Y:
	ax = 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bE = Fn26553(m, by, bA<<1+aw+d<<(uint(ax)%32), bD-d, ax)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto c
	}
	bh = av
	bi = bE + d
	goto i
U:
	z = c
	W = g
	X = d
	Y = n
	Z = e
	aa = h
	ab = o
	goto f
n:
	Q = c - 1
	R = -1
	S = n
	T = e
	U = h
	V = o
	goto g
m:
	if d < J {
		bh = J
		bi = d
		goto i
	}
	goto n
c:
	return 0
V:
	au = bv
	goto W
X:
	aw = bB
	goto Y
o:
	aK = 2
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch bR {
	case 0:
		aL = 1
		goto p
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b = c
	f = at
	aJ = aI
	goto o
M:
	aA = bJ
	goto N
O:
	b = az
	f = aB
	aJ = 1
	goto o
q:
	if aF == 0 {
		goto ab
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aG = *(*int32)(unsafe.Add(a, uint32(bQ+ay<<4)+12))
	aH = c - (bP + aG)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aG + aH
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 3
	return 1
k:
	aF = aE
	goto q
P:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aE = base.B2i32(bO == aC)
	goto k
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = base.B2i32(bM == aC) & base.B2i32(bN == aD)
	goto q
ab:
	aI = 0
	goto j
d:
	if l2&255 == 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch bZ {
	case 0:
		aP = 1
		goto r
	case 1:
		goto ac
	case 2:
		goto ad
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if aM == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if h|(base.B2i32(b <= p)|o) != 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bW != 0 {
		goto ae
	}
	K = w
af:
	aN = b - 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(K+aN))))
	switch bX - 32 {
	case 0, 6:
		goto ag
	default:
		goto d
	}
p:
	aM = aL
	goto s
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aL = base.B2i32(bU == aK)
	goto p
aa:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = base.B2i32(bS == aK) & base.B2i32(bT == 0)
	goto s
ag:
	switch f&255 - 32 {
	case 0, 6:
		goto d
	default:
	}
	q = aN
ah:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(q+K))))
	switch bY - 32 {
	case 0, 6:
		goto ai
	default:
		aO = q
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b - p
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aO - p + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 2
	return 1
ae:
	K = bV
	goto af
ak:
	aO = p - 1
	goto aj
ai:
	if p < q {
		q = q - 1
		goto ah
	}
	goto ak
a:
	if aJ != 0 {
		goto t
	}
	aW = f & 255
	if aW != 49 {
		goto al
	}
am:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	cr = int64(*(*int32)(unsafe.Add(a, uint32(l0)+280)))
	if cr <= ad {
		goto an
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	N = b7 + base.I32_wrap_i64(ad)<<4
	x = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	ae = ad + 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = ae
	cs = int64(*(*int32)(unsafe.Add(a, uint32(l0)+280)))
	if ae < cs {
		goto ao
	}
	y = e
ap:
	if x == 0 {
		goto aq
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch ca {
	case 0:
		aY = 1
		goto u
	case 1:
		goto ar
	case 2:
		goto as
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if aQ == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if h|base.B2i32(b <= r) != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b4 != 0 {
		goto at
	}
	L = w
au:
	aR = 1
	aS = b - aR
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(L+aS))))
	if base.B2i32(aT != aR)&base.B2i32(aT&240 != 32) != 0 {
		goto a
	}
	if f&255 == 1 {
		goto a
	}
	if f&240 == 32 {
		goto a
	}
	s = aS
av:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(s+L))))
	if base.B2i32(aU != 1)&base.B2i32(aU&240 != 32) != 0 {
		aV = s
		goto aw
	}
	if r < s {
		s = s - 1
		goto av
	}
	aV = r - 1
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = b - r
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aV - r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = F
	return 1
r:
	aQ = aP
	goto v
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aP = base.B2i32(b2 == F)
	goto r
ad:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = base.B2i32(b0 == F) & base.B2i32(b1 == ao)
	goto v
at:
	L = b3
	goto au
b:
	bb = 0
	Q = i
	R = d
	S = j
	T = k
	U = bb
	V = bb
	goto g
aq:
	Q = b - 1
	R = d
	S = 0
	T = y
	U = h
	V = o
	goto g
t:
	t = 0
	P = f & 255
	if uint32(P) < 16 {
		i = b
		j = t
		k = e
		goto b
	}
	if P == 32 {
		i = b
		j = t
		k = e
		goto b
	}
	if P == 255 {
		i = b
		j = t
		k = e
		goto b
	}
	a7 = int32(uint32(f&240) >> 4)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch ck {
	case 0:
		a8 = 1
		goto w
	case 1:
		goto ax
	case 2:
		goto ay
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if b-b5 != e {
		goto t
	}
	goto am
an:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	bf = b6
	goto l
ao:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+base.I32_wrap_i64(ae)<<4)+8))
	y = b9
	goto ap
x:
	if aZ != 0 {
		goto az
	}
	a1 = 0
	if aW != 49 {
		i = b
		j = a1
		k = y
		goto b
	}
	a2 = 3
	a3 = 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch cf {
	case 0:
		a4 = a3
		goto y
	case 1:
		goto aA
	case 2:
		goto aB
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aZ = aY
	goto x
ar:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aY = base.B2i32(cd == O)
	goto u
as:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = base.B2i32(cb == O) & base.B2i32(cc == aX)
	goto x
az:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	a0 = b - ce
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = a0 + x
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = O
	return 1
z:
	if a5 != 0 {
		goto aC
	}
	i = b + x - 1
	j = a1
	k = y
	goto b
y:
	a5 = a4
	goto z
aA:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a4 = base.B2i32(ci == a2)
	goto y
aB:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = base.B2i32(cg == a2) & base.B2i32(ch == a3)
	goto z
aC:
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	a6 = b - cj
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = a6 + x
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 3
	return 1
A:
	if a9 == 0 {
		i = b
		j = t
		k = e
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ba = 0
	z = b
	W = f
	X = b - co
	Y = t
	Z = e
	aa = ba
	ab = ba
	goto f
w:
	a9 = a8
	goto A
ax:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a8 = base.B2i32(cn == a7)
	goto w
ay:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = base.B2i32(cl == a7) & base.B2i32(cm == f&15)
	goto A
}
func Fn23587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, E, aa, F, i, G, H, ab, I, ac, ad, J, ae, c, af, K int32
	var ag, L, ah, u, ai, aj, N, n, ak, O, d, al, am, e, an, P int32
	var o, ao, v, w, ap, aq, ar, as, at, Q, j, p, au, R, av, aw int32
	var x, ax, y, ay, az, aA, aB, aC, aD, aE, aF, S, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, b, aX, z int32
	var aY, aZ, A, a0, a1, T, q, a2, U, f, a3, a4, k, a5, V, r int32
	var s, a6, a7, B, a8, a9, ba, bb, bc, l, t, bd, W, be, bf, C int32
	var bg, D, bh, bi, bj, bk, bl, bm, bn, bo, X, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by int32
	var Y, Z, g int64
	_, _, _, _, _, _, _, _, _, _ = am, aA, aI, aP, aR, aU, a4, bj, br, bv
	h = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if h < 0 {
		i = h
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if E < h {
		i = h
		goto b
	}
	if E <= 0 {
		i = h
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	F = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = F
	i = F
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if i != G {
		goto e
	}
	if G <= 0 {
		goto e
	}
	H = Fn25405(m, 464)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
	I = Fn23629(m, H, l0, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = -2147483648
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = I
	J = I
i:
	ae = m.G0
	c = ae - 416
	m.G0 = c
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(af)
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(K)
	ag = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23908748
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 24307284
	L = c + 36
	Fn26629(m, L)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = -2
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = u
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = u
	aj = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(aj)
	N = c + 200
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(N))) = 23912496
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 23911232
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(ak)
	O = 23909656
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = O
	*(*uint8)(unsafe.Add(a, uint32(c)+216)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = O
	d = c + 248
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(d)+68)) = uint16(n)
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(d))) = 23910712
	am = Fn23708(m, c+332)
	a = m.M
	e = c + 344
	an = 17
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(an)
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(e))) = 23903124
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+408)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = o
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = c + 376
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o < ao {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(J)))
	if v == 0 {
		goto j
	}
	w = l1 + 288
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	m.T0[aq].(func(*base.Module, int32, int32, int32, int32))(m, v, w, c+8, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn23642(m, c+156, w, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < at {
		goto c
	}
	Q = 4
	j = l1 + Q
	p = Fn23631(m, c+8|Q, w, j, 0, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+196))
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	x = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, R, j, 0, p, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+192))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 0 < ay {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, y, j, 0, x+p, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+188))
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, S, j, 0, x+aE+p, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
l:
	Fn23429(m, l1+352, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+364)) = aL
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23908748
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	if aM != 0 {
		goto m
	}
n:
	aP = Fn23435(m, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 23910712
	aR = Fn26647(m, c+252)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = 23911232
	Fn23744(m, c+232)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn26647(m, L)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	m.G0 = c + 416
o:
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bx <= 0 {
		goto p
	}
f:
	return
g:
	aW = m.G0
	b = aW - 464
	m.G0 = b
	aX = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(aX)
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(z)
	aY = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aY)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23908748
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 24307284
	Fn26629(m, b+36)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = -2
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = A
	a1 = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(a1)
	T = b + 200
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(T))) = 23912496
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 23911232
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+224)) = uint8(a2)
	U = 23909656
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = U
	*(*uint8)(unsafe.Add(a, uint32(b)+216)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = U
	f = b + 248
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = -4294967296
	*(*uint16)(unsafe.Add(a, uint32(f)+68)) = uint16(q)
	a3 = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(f))) = 23910712
	a4 = Fn23708(m, b+332)
	a = m.M
	k = b + 344
	a5 = 17
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(a5)
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(k))) = 23903124
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = g
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+408)) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = r
	*(*uint8)(unsafe.Add(a, uint32(b)+368)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b + 376
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = g
	s = Fn23630(m, b, l0, r, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a7 {
		goto d
	}
	if s == 0 {
		goto q
	}
	B = l1 + 288
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	m.T0[a9].(func(*base.Module, int32, int32, int32, int32))(m, s, B, b+8, l2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn23642(m, b+156, B, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bc {
		goto d
	}
	l = l1 + 4
	t = Fn23631(m, b+12, B, l, 0, l2)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+196))
	be = *(*int32)(unsafe.Add(a, uint32(W)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	C = m.T0[bf].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, W, l, 0, t, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if 0 < bh {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, D, l, 0, C+t, l2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bp = *(*int32)(unsafe.Add(a, uint32(X)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	br = m.T0[bq].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, X, l, 0, bn+C+t, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
s:
	Fn23429(m, l1+352, k)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(l1)+364)) = bu
d:
	bv = Fn23583(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	m.G0 = b + 464
	goto o
e:
	if 0 <= i {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	J = ad
	goto i
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto c
k:
	az = *(*int32)(unsafe.Add(a, uint32(c)+188))
	aA = Fn23766(m, c+144, y, az, j, x+p, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto l
m:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+360))
	Fn25407(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto n
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto d
r:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bj = Fn23766(m, b+144, D, bi, l, C+t, l2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto s
p:
	Fn23218(m, l1+4, l2)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn24612(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var l, n, e, d float64
	var s, t, o, p, u, v, w, x, y, z, A, B, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, f int32
	var am, g, h, b, an, q, r, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, i, a5, j, k, c, a6 int32
	_, _ = am, a5
	l = float64(-1)
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		d = l
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t <= 0 {
		goto h
	}
i:
	h = -1
d:
	b = h
a:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an <= 0 {
		goto j
	}
k:
	k = -1
e:
	c = k
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a6 {
		d = l
		goto c
	}
	n = base.F64_mul(base.F64_convert_i32_s(c+b), float64(0.5))
	if b <= c {
		d = n
		goto c
	}
	e = base.F64_add(n, float64(12))
	if base.F64_ge(e, float64(24)) == 0 {
		d = e
		goto c
	}
	d = base.F64_add(e, float64(-24))
c:
	return d
h:
	switch l1 {
	case 0:
		h = l1
		goto d
	case 1:
		goto l
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if base.B2i32(l1 == o)&base.B2i32(p == l1) == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l1 != u {
		b = 23
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l1 != v {
		b = 22
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if l1 != w {
		b = 21
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 != x {
		b = 20
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l1 != y {
		b = 19
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l1 != z {
		b = 18
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l1 != A {
		b = 17
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l1 != B {
		b = 16
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l1 != C {
		b = 15
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l1 != D {
		b = 14
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l1 != E {
		b = 13
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 != F {
		b = 12
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l1 != G {
		b = 11
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 != H {
		b = 10
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 != I {
		b = 9
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 != J {
		b = 8
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 != K {
		b = 7
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 != L {
		b = 6
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 != N {
		b = 5
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 != O {
		b = 4
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 != P {
		b = 3
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q == l1 {
		goto f
	}
	b = 2
	goto a
l:
	b = 12
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto i
n:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == R {
		b = 1
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 == S {
		b = 2
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 == T {
		b = 3
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 == U {
		b = 4
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 == V {
		b = 5
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 == W {
		b = 6
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 == X {
		b = 7
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 == Y {
		b = 8
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 == Z {
		b = 9
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l1 == aa {
		b = 10
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 == ab {
		b = 11
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l1 == ac {
		b = 12
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l1 == ad {
		b = 13
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l1 == ae {
		b = 14
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l1 == af {
		b = 15
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l1 == ag {
		b = 16
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l1 == ah {
		b = 17
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l1 == ai {
		b = 18
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 == aj {
		b = 19
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if l1 == ak {
		b = 20
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l1 == al {
		b = 21
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	am = base.B2i32(f == l1)
	if f == l1 {
		goto o
	}
	g = 23
p:
	if f == l1 {
		b = g
		goto a
	}
	if l1 == p {
		h = g
		goto d
	}
	goto f
m:
	if l1 != o {
		goto n
	}
	b = 0
	goto a
o:
	g = 22
	goto p
j:
	switch l1 {
	case 0:
		k = l1
		goto e
	case 1:
		goto q
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if base.B2i32(l1 == q)&base.B2i32(r == l1) == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 != ao {
		c = 1
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 != ap {
		c = 2
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 != aq {
		c = 3
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 != ar {
		c = 4
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 != as {
		c = 5
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 != at {
		c = 6
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 != au {
		c = 7
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 != av {
		c = 8
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 != aw {
		c = 9
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l1 != ax {
		c = 10
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 != ay {
		c = 11
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l1 != az {
		c = 12
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l1 != aA {
		c = 13
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l1 != aB {
		c = 14
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l1 != aC {
		c = 15
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l1 != aD {
		c = 16
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l1 != aE {
		c = 17
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l1 != aF {
		c = 18
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 != aG {
		c = 19
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if l1 != aH {
		c = 20
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l1 != aI {
		c = 21
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aJ == l1 {
		goto g
	}
	c = 22
	goto b
q:
	c = 12
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto k
s:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if l1 == aK {
		c = 23
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if l1 == aL {
		c = 22
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if l1 == aM {
		c = 21
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 == aN {
		c = 20
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l1 == aO {
		c = 19
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l1 == aP {
		c = 18
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l1 == aQ {
		c = 17
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l1 == aR {
		c = 16
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l1 == aS {
		c = 15
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l1 == aT {
		c = 14
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l1 == aU {
		c = 13
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 == aV {
		c = 12
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l1 == aW {
		c = 11
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l1 == aX {
		c = 10
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l1 == aY {
		c = 9
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 == aZ {
		c = 8
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l1 == a0 {
		c = 7
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l1 == a1 {
		c = 6
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l1 == a2 {
		c = 5
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 == a3 {
		c = 4
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 == a4 {
		c = 3
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a5 = base.B2i32(i == l1)
	if i == l1 {
		goto t
	}
	j = 1
u:
	if i == l1 {
		c = j
		goto b
	}
	if l1 == q {
		k = j
		goto e
	}
	goto g
r:
	if l1 != r {
		goto s
	}
	c = 24
	goto b
t:
	j = 2
	goto u
}
func Fn26148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ay, bZ, b, y, l, t, e, b0, az, aA, D, u, b1, b2, aB, b3 int32
	var aC, b4, b5, b6, b7, b8, W, X, E, h, f, n, o, b9, q, aD int32
	var aE, ca, cb, aF, cc, aG, cd, aH, aI, ce, F, aJ, cf, c, cg, Y int32
	var aK, aL, aM, aN, ch, aO, z, aP, Z, aQ, aa, j, aR, ab, ac, G int32
	var aS, H, A, aT, ci, aU, cj, ck, aV, cl, I, cm, aW, cn, co, aX int32
	var cp, cq, cr, cs, ct, aY, cu, aZ, cv, ad, J, ae, a0, a1, a2, af int32
	var cw, cx, a3, cy, cz, a4, v, ag, ah, cA, K, a5, w, a6, a7, cB int32
	var cC, a8, cD, a9, ba, cE, cF, cG, cH, r, i, p, bb, cI, bc, cJ int32
	var ai, bd, be, bf, cK, x, bg, bh, bi, bj, aj, ak, g, bk, L, al int32
	var N, cL, bl, am, bm, bn, O, bo, cM, cN, bp, bq, br, bs, bt, P int32
	var bu, bv, bw, cO, cP, cQ, s, Q, cR, bx, cS, by, an, bz, R, bA int32
	var cT, cU, cV, bB, bC, bD, cW, ao, bE, cX, cY, ap, bF, cZ, d, c0 int32
	var aq, bG, bH, bI, bJ, c1, bK, B, bL, ar, bM, as, k, bN, at, au int32
	var S, bO, T, C, bP, c2, bQ, c3, c4, bR, c5, U, c6, bS, c7, c8 int32
	var bT, c9, da, db, dc, dd, bU, de, bV, df, av, V, aw, bW, bX, bY int32
	var ax, dg, dh int32
	ay = 0
	bZ = m.G0
	b = bZ - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b0 == 1 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(b3)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if b4 != 0 {
		goto G
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+36)))
	if b5 != 1 {
		goto l
	}
	if uint32(l) <= uint32(y) {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(b6) <= uint32(aB) {
		goto l
	}
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+36)) = uint8(b7)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+37)))
	W = b8
	X = 2
q:
	E = X
	h = y
	f = t
	n = W
	o = aB
m:
	switch E {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	K = 65535
	a5 = n & K
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	a6 = w - 33
	if 93 < uint32((n+223)&254) {
		goto r
	}
	if 93 < uint32(a6&255) {
		goto r
	}
	a7 = 128
	cB = w | a7
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(cB)
	cC = n ^ a7
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(cC)
	a8 = h + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	cD = Fn26288(m, aC, b+4, 2)
	a = m.M
	r = a8
	i = a5<<8 | w
	p = cD
g:
	if p <= 65533 {
		goto J
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i&65535) < 256 {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(ai)+38)) = uint8(i)
	bd = int32(uint32(i&65280) >> 8)
	be = 2
L:
	*(*uint8)(unsafe.Add(a, uint32(ai)+37)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(ai)+36)) = uint8(be)
	if p == 65534 {
		goto M
	}
	bf = 12
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = bf
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	x = cK
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
i:
	m.G0 = b + 32
	return
s:
	aj = bj
	ak = l
	g = t
t:
	if aj == 0 {
		goto O
	}
	ap = 0
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ak) <= uint32(bF) {
		goto e
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aq = bF
	bG = c0
P:
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+36)))
	c1 = bJ + bH
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(c1)
	*(*uint8)(unsafe.Add(a, uint32(bJ+(g+37)))) = uint8(bI)
	bK = int32(*(*int8)(unsafe.Add(a, uint32(bI)+uint32(_consts[69]))))
	if bK == 0 {
		goto Q
	}
	B = bG<<5 + bK
	bL = 0
	ar = 74
	bM = bL
	as = bL
R:
	k = (ar + as) >> 1
	if k == bM {
		T = ap
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[70])))
	if bN <= B {
		goto S
	}
	at = k
	au = as
T:
	if at != au {
		ar = at
		bM = k
		as = au
		goto R
	}
	T = ap
n:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = T
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
U:
	av = int32(*(*int8)(unsafe.Add(a, uint32(g)+36)))
	if av < 2 {
		goto e
	}
	V = base.I32_extend8_s(av - cZ)
	aw = base.I32_extend8_s(av - 1)
	if aw <= V {
		goto V
	}
	bW = V - aw
	*(*uint8)(unsafe.Add(a, uint32(g)+254)) = uint8(bW)
	bX = 0
	bY = bX - base.I32_extend8_s(bW)
	if bY == bX {
		ax = V
		goto u
	}
	base.MemoryCopy(m, g+222, g+38, bY)
	ax = V
u:
	dg = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(dg)
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = dh - ax
e:
	aj = 0
	goto t
G:
	W = ay
	X = 1
	goto q
l:
	W = ay
	X = 0
	goto q
W:
	bj = 1
	goto s
F:
	az = 28
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(az) <= uint32(aA) {
		goto X
	}
	D = aA
Y:
	if D != 0 {
		goto Z
	}
aa:
	u = l0 + 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(D)
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if b2 != 0 {
		goto W
	}
	bj = 0
	goto s
X:
	D = az
	goto Y
Z:
	base.MemoryCopy(m, b+4, l0, D)
	goto aa
v:
	E = 0
	h = bg
	n = bh
	o = bi
	goto m
ab:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	x = h
	goto h
ac:
	if ag < 0 {
		r = v
		i = ah
		p = 65535
		goto g
	}
	cH = Fn26288(m, aC, q, 1)
	a = m.M
	r = v
	i = ah
	p = cH
	goto g
ad:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(cE)+37)) = uint8(ag)
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(cF)+36)) = uint8(cG)
	x = v
	goto h
ae:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+68)) = uint8(cz)
	a4 = 1
	v = q + a4
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	ag = base.I32_extend8_s(aD)
	ah = ag & 255
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+52)))
	if cA != a4 {
		goto ac
	}
	if uint32(l) <= uint32(v) {
		goto ad
	}
	E = 2
	h = v
	n = ah
	goto m
I:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+68)) = uint8(F)
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(l) <= uint32(aJ) {
		goto f
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Y = aJ
	aK = cg
af:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + aL
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aN = int32(*(*int8)(unsafe.Add(a, uint32(f)+36)))
	ch = aN + aL
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint32(aN+(f+37)))) = uint8(aM)
	aO = int32(*(*int8)(unsafe.Add(a, uint32(aM)+uint32(_consts[69]))))
	if aO == 0 {
		goto ag
	}
	z = aK<<5 + aO
	aP = 0
	Z = 74
	aQ = aP
	aa = aP
ah:
	j = (Z + aa) >> 1
	if j == aQ {
		H = F
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[70])))
	if aR <= z {
		goto ai
	}
	ab = j
	ac = aa
aj:
	if ab != ac {
		Z = ab
		aQ = j
		aa = ac
		goto ah
	}
	H = F
o:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
ak:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(f)+36)))
	if ad < 2 {
		goto f
	}
	J = base.I32_extend8_s(ad - cf)
	ae = base.I32_extend8_s(ad - 1)
	if ae <= J {
		goto al
	}
	a0 = J - ae
	*(*uint8)(unsafe.Add(a, uint32(f)+254)) = uint8(a0)
	a1 = 0
	a2 = a1 - base.I32_extend8_s(a0)
	if a2 == a1 {
		af = J
		goto w
	}
	base.MemoryCopy(m, f+222, f+38, a2)
	af = J
w:
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(cw)
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cx - af
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cy <= 0 {
		bg = a3
		bh = n
		bi = o
		goto v
	}
	x = a3
	goto h
H:
	if uint32(l) <= uint32(h) {
		x = h
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = h
am:
	if uint32(b9) <= uint32(o) {
		goto ab
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	switch aD - 14 {
	case 0:
		goto an
	case 1:
		goto ao
	default:
		goto ae
	case 13:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = 1
	f = ce
	goto m
ap:
	x = l
	goto h
x:
	aI = q + 1
	if aI != l {
		q = aI
		goto am
	}
	goto ap
an:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+68)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(e)+52)) = uint8(aH)
	goto x
ao:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+52)) = uint8(aE)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e)+68)))
	if ca == aE {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 18
	cb = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+68)) = uint8(cb)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = 15
	*(*uint8)(unsafe.Add(a, uint32(aF)+37)) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(aF)+256)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q + aG
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(cd)+36)) = uint8(aG)
	goto i
y:
	switch int32(0) {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[71]))))
	aT = base.I32_extend8_s(A)
	switch A - 1 {
	case 0, 1:
		goto as
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto at
	case 15:
		goto au
	default:
	}
	if A == 255 {
		goto c
	}
at:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aY = 1
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(ct<<(uint(aY)%32))+uint32(_consts[72]))))
	if int32(uint32(cu)>>(uint(aT)%32))&aY == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(A)
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aZ <= 0 {
		goto av
	}
	switch aZ - 18 {
	case 0:
		goto ak
	case 1:
		goto z
	default:
		goto f
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	goto y
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	if G == 0 {
		goto f
	}
	if G == 255 {
		goto k
	}
	goto y
ay:
	H = z
	goto o
ag:
	H = F
	goto o
az:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[73]))))
	if uint32(G-1) < 2 {
		goto aw
	}
	if G != 255 {
		goto aA
	}
	goto ay
ai:
	if z <= aR {
		goto az
	}
	ab = Z
	ac = j
	goto aj
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(l) <= uint32(aS) {
		goto ax
	}
	Y = aS
	aK = z
	goto af
z:
	*(*int32)(unsafe.Add(a, uint32(f)+256)) = 0
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 19
	goto z
aq:
	if j != 48 {
		goto c
	}
	goto a
ar:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))))
	switch I - 1 {
	case 0, 32:
		goto A
	case 1:
		goto aB
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31:
		goto aC
	case 15:
		goto aD
	case 16:
		goto aE
	case 33:
		goto aF
	default:
	}
	if I == 255 {
		goto c
	}
aC:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cs == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+51)) = uint8(I)
	goto a
as:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aV = 1
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(ck<<(uint(aV)%32))+uint32(_consts[72]))))
	if int32(uint32(cl)>>(uint(aT)%32))&aV == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(A)
	goto a
au:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if ci == 0 {
		goto k
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(c)+52)))
	if aU <= 1 {
		goto aG
	}
aH:
	cj = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(cj)
	goto a
aG:
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(aU)
	goto aH
aF:
	cr = 34
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(cr)
	goto a
A:
	*(*uint8)(unsafe.Add(a, uint32(c)+49)) = uint8(I)
	goto a
aB:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cq == 0 {
		goto c
	}
	goto A
aE:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	if co == 0 {
		goto k
	}
	aX = int32(*(*int8)(unsafe.Add(a, uint32(c)+52)))
	if aX <= 1 {
		goto aI
	}
aJ:
	cp = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(cp)
	goto a
aD:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if cm == 0 {
		goto k
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(c)+52)))
	if aW <= 1 {
		goto aK
	}
aL:
	cn = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(cn)
	goto a
aK:
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(aW)
	goto aL
aI:
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(aX)
	goto aJ
av:
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(cv)
	goto f
al:
	af = ae
	goto w
r:
	if uint32(a6&255) < 94 {
		r = h
		i = n
		p = K
		goto g
	}
	if int32(1)<<(uint(w)%32)&134266880 != 0 {
		goto aM
	}
	a9 = 0
aN:
	if a9 != 0 {
		r = h
		i = n
		p = K
		goto g
	}
	ba = h + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	r = ba
	i = a5<<8 | w
	p = K
	goto g
aM:
	a9 = base.B2i32(uint32(w) <= 31)
	goto aN
J:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bb != 0 {
		goto aO
	}
aP:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(p)
	bg = r
	bh = i
	bi = o + 2
	goto v
aO:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(i&65535) < 256 {
		goto aQ
	}
	bc = -2
aR:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(bb+(o-cI)<<1))) = bc + r - cJ
	goto aP
aQ:
	bc = -1
	goto aR
K:
	bd = i
	be = 1
	goto L
M:
	bf = 10
	goto N
O:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bk {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(al) <= uint32(L) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	N = L
aS:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cL == 27 {
		am = N
		goto aT
	}
	bl = N + 1
	if bl != al {
		N = bl
		goto aS
	}
	am = al
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	if am == L {
		ao = bk
		goto B
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = int32(*(*int8)(unsafe.Add(a, uint32(bn)+36)))
	if 0 < O {
		goto aU
	}
	bp = O
aV:
	*(*uint8)(unsafe.Add(a, uint32(bm)+36)) = uint8(bp)
	Fn26285(m, b+4, l1)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bq == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if y == br {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bt) <= uint32(bs) {
		goto p
	}
	P = bq
	bu = bs
aW:
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 0 <= bv {
		goto aX
	}
aY:
	bw = bu + 2
	if uint32(bw) < uint32(bt) {
		P = P + 4
		bu = bw
		goto aW
	}
p:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = cQ
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = int32(*(*int8)(unsafe.Add(a, uint32(s)+36)))
	if 0 < Q {
		goto aZ
	}
	by = Q
a0:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(an)+36)) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bz != 15 {
		ao = bz
		goto B
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(s)+65)))
	if R <= 0 {
		goto a1
	}
	if R != 0 {
		goto a2
	}
a3:
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(s)+65)))
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bB = cU
	bC = cT
	bD = cV
a4:
	*(*uint8)(unsafe.Add(a, uint32(bC)+65)) = uint8(bB)
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+65)) = uint8(cW)
	ao = bD
B:
	if 0 < ao {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bE == cX {
		goto i
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = 1
	ak = bE
	g = cY
	goto t
aU:
	if O != 0 {
		goto a5
	}
a6:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+36)))
	bp = cN
	goto aV
a5:
	bo = 37
	base.MemoryCopy(m, bm+bo, bn+bo, O)
	goto a6
aX:
	*(*int32)(unsafe.Add(a, uint32(P))) = bv + (br - y)
	goto aY
aZ:
	if Q != 0 {
		goto a7
	}
a8:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+36)))
	by = cS
	goto a0
a7:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bx = 37
	base.MemoryCopy(m, cR+bx, s+bx, Q)
	goto a8
a1:
	bB = R
	bC = an
	bD = 15
	goto a4
a2:
	bA = 116
	base.MemoryCopy(m, an+bA, s+bA, R)
	goto a3
C:
	switch int32(0) {
	case 0:
		goto a9
	case 1:
		goto ba
	default:
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[71]))))
	bP = base.I32_extend8_s(C)
	switch C - 1 {
	case 0, 1:
		goto bb
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto bc
	case 15:
		goto bd
	default:
	}
	if C == 255 {
		goto d
	}
bc:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bU = 1
	de = int32(*(*uint16)(unsafe.Add(a, uint32(dd<<(uint(bU)%32))+uint32(_consts[72]))))
	if int32(uint32(de)>>(uint(bP)%32))&bU == 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(C)
b:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bV <= 0 {
		goto be
	}
	switch bV - 18 {
	case 0:
		goto U
	case 1:
		goto D
	default:
		goto e
	}
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	goto C
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = B
	if S == 0 {
		goto e
	}
	if S == 255 {
		goto j
	}
	goto C
bh:
	T = B
	goto n
Q:
	T = ap
	goto n
bi:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[73]))))
	if uint32(S-1) < 2 {
		goto bf
	}
	if S != 255 {
		goto bj
	}
	goto bh
S:
	if B <= bN {
		goto bi
	}
	at = ar
	au = k
	goto T
bj:
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(ak) <= uint32(bO) {
		goto bg
	}
	aq = bO
	bG = B
	goto P
D:
	*(*int32)(unsafe.Add(a, uint32(g)+256)) = 0
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 19
	goto D
a9:
	if k != 48 {
		goto d
	}
	goto b
ba:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[74]))))
	switch U - 1 {
	case 0, 32:
		goto E
	case 1:
		goto bk
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31:
		goto bl
	case 15:
		goto bm
	case 16:
		goto bn
	case 33:
		goto bo
	default:
	}
	if U == 255 {
		goto d
	}
bl:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if dc == 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+51)) = uint8(U)
	goto b
bb:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	bR = 1
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(c4<<(uint(bR)%32))+uint32(_consts[72]))))
	if int32(uint32(c5)>>(uint(bP)%32))&bR == 0 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(C)
	goto b
bd:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	if c2 == 0 {
		goto j
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(d)+52)))
	if bQ <= 1 {
		goto bp
	}
bq:
	c3 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(c3)
	goto b
bp:
	*(*uint8)(unsafe.Add(a, uint32(d)+53)) = uint8(bQ)
	goto bq
bo:
	db = 34
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(db)
	goto b
E:
	*(*uint8)(unsafe.Add(a, uint32(d)+49)) = uint8(U)
	goto b
bk:
	da = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if da == 0 {
		goto d
	}
	goto E
bn:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+51)))
	if c8 == 0 {
		goto j
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(d)+52)))
	if bT <= 1 {
		goto br
	}
bs:
	c9 = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(c9)
	goto b
bm:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	if c6 == 0 {
		goto j
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(d)+52)))
	if bS <= 1 {
		goto bt
	}
bu:
	c7 = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+52)) = uint8(c7)
	goto b
bt:
	*(*uint8)(unsafe.Add(a, uint32(d)+53)) = uint8(bS)
	goto bu
br:
	*(*uint8)(unsafe.Add(a, uint32(d)+53)) = uint8(bT)
	goto bs
be:
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(df)
	goto e
V:
	ax = aw
	goto u
}
func Fn27435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var fH, b, cp, by, cq, bz, fI, bA, fJ, fK, cr, cs, ct, cu, fL, cv int32
	var A, cw, cx, bB, cy, bC, cz, cA, cB, cC, bD, bE, o, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, p, cM, cN, cO, cP, bF, cQ, bG, cR, cS int32
	var cT, cU, bH, bI, q, cV, cW, cX, bJ, cY, bK, cZ, c0, c1, c2, bL int32
	var bM, bN, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, e, f4, f5, c, bO, f6, H, a0, f7, a1, a2, f8 int32
	var a3, a4, f9, a5, bP, a6, ga, a7, c3, a8, gb, a9, bQ, ba, gc, bb int32
	var c4, bc, gd, bd, bR, be, ge, bf, bS, bg, gf, bh, gg, V, c5, c6 int32
	var c7, c8, c9, da, db, dc, bT, bU, f, g, ad, bV, gh, gi, bW, ae int32
	var gj, bX, gk, bi, gl, af, dd, gm, gn, gp, ag, gq, de, gr, df, gs int32
	var ah, dg, gt, gu, gv, ai, gw, gx, gy, aj, gz, gA, gB, ak, gC, gD int32
	var gE, al, gF, gG, gH, bj, gI, gJ, gK, gL, d, gM, bk, h, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, bY, bZ, i, j int32
	var am, b0, gN, gO, b1, an, gP, b2, gQ, bl, gR, ao, dv, gS, gT, gU int32
	var ap, gV, dw, gW, dx, gX, aq, dy, gY, gZ, g0, ar, g1, g2, g3, as int32
	var g4, g5, g6, at, g7, g8, g9, au, ha, hb, hc, bm, hd, he, hf, hg int32
	var hh, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, b3, b4 int32
	var k, l, av, b5, hi, dM, hj, b6, aw, hk, b7, hl, bn, hm, ax, dN int32
	var hn, ho, hp, ay, hq, dO, hr, dP, hs, az, dQ, ht, hu, hv, aA, hw int32
	var hx, hy, aB, hz, hA, hB, aC, hC, hD, hE, aD, hF, hG, hH, bo, hI int32
	var hJ, hK, hL, b8, hM, n, b9, bp, hN, hO, hP, hQ, hR, hS, hT, hU int32
	var hV, hW, hX, hY, dR, hZ, dS, dT int32
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int64
	var ih, ii, ij, ik, il, im, in, io, ip, dU, aE, dV, aF, dW, W, dX int64
	var aG, iq, dY, dZ, d0, d1, aH, d2, ir, d3, d4, is, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, it, iu, ed, ee, ef, eg, iv, eh, ei, iw, ix, ej int64
	var ek, iy, iz, B, ca, C, X, Y, r, I, s, J, bq, t, cb, br int64
	var aI, aJ, cc, el, K, em, L, en, aK, eo, aL, ep, eq, aM, iA, er int64
	var cd, ce, es, et, eu, ev, ew, ex, ey, iB, ez, eA, aN, iC, eB, eC int64
	var iD, eD, eE, eF, iE, eG, eH, eI, iF, iG, eJ, eK, iH, eL, eM, iI int64
	var iJ, D, cf, E, Z, aa, u, N, v, O, bs, w, cg, bt, aO, aP int64
	var ch, eN, P, eO, Q, eP, aQ, eQ, aR, eR, eS, aS, iK, eT, ci, cj int64
	var eU, eV, eW, eX, eY, eZ, e0, iL, e1, e2, aT, iM, e3, e4, iN, e5 int64
	var e6, e7, iO, e8, e9, fa, iP, iQ, fb, fc, iR, fd, fe, iS, iT, F int64
	var ck, G, ab, ac, x, R, y, S, bu, z, cl, bv, aU, aV, cm, ff int64
	var T, fg, U, fh, aW, fi, aX, fj, fk, aY, iU, fl, cn, co, fm, fn int64
	var fo, fp, fq, fr, fs, iV, ft, fu, aZ, iW, fv, fw, iX, fx, fy, fz int64
	var iY, fA, fB, fC, iZ, i0, fD, fE, i1, fF, fG, i2, i3, bw, bx int64
	fH = m.G0
	b = fH - 512
	m.G0 = b
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1+31))))
	by = 0
	cq = (cp ^ -1) & 127
	for {
		bz = l1 + by
		fI = int32(*(*uint8)(unsafe.Add(a, uint32(bz+30))))
		bA = 255
		fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bz+29))))
		fK = int32(*(*uint8)(unsafe.Add(a, uint32(bz+28))))
		cr = cq | (fI ^ bA) | (fJ ^ bA) | (fK ^ bA)
		cs = by - 3
		if cs != -30 {
			by = cs
			cq = cr
			continue
		}
		break
		break
	}
	ct = 1
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if (int32(uint32((cr-ct)&(236-cu))>>8)|(cu|(int32(uint32(fL)>>2)^int32(uint32(cp)>>7))))&ct == 0 {
		h0 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+31))))
		h1 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+30))))
		h2 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+29))))
		h3 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+6))))
		h4 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
		h5 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
		h6 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+9))))
		h7 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
		h8 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+7))))
		h9 = int64(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
		ia = int64(*(*uint8)(unsafe.Add(a, uint32(l1+11))))
		ib = int64(*(*uint8)(unsafe.Add(a, uint32(l1+10))))
		ic = int64(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
		id = int64(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
		ie = int64(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
		ig = int64(*(*uint8)(unsafe.Add(a, uint32(l1+28))))
		ih = int64(*(*uint8)(unsafe.Add(a, uint32(l1+27))))
		ii = int64(*(*uint8)(unsafe.Add(a, uint32(l1+26))))
		ij = int64(*(*uint8)(unsafe.Add(a, uint32(l1+25))))
		ik = int64(*(*uint8)(unsafe.Add(a, uint32(l1+24))))
		il = int64(*(*uint8)(unsafe.Add(a, uint32(l1+23))))
		im = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
		in = int64(*(*uint8)(unsafe.Add(a, uint32(l1+21))))
		io = int64(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
		ip = int64(*(*uint8)(unsafe.Add(a, uint32(l1+22))))
		dU = int64(*(*uint32)(unsafe.Add(a, uint32(l1+16))))
		aE = 16777216
		dV = dU + aE
		aF = 25
		dW = in<<15 | io<<7 | ip<<23 + int64(uint64(dV)>>(uint(aF)%64))
		W = 33554432
		dX = dW + W
		aG = 4227858432
		iq = dW - dX&aG
		*(*uint32)(unsafe.Add(a, uint32(b+360))) = uint32(iq)
		dY = 13
		dZ = 5
		d0 = 21
		d1 = ik<<(uint(dY)%64) | il<<(uint(dZ)%64) | ij<<(uint(d0)%64)
		aH = 26
		d2 = d1 + aE
		ir = d1 + int64(uint64(dX)>>(uint(aH)%64)) - d2&1040187392
		*(*uint32)(unsafe.Add(a, uint32(b+364))) = uint32(ir)
		d3 = ih<<12 | ii<<4 | ig<<20 + int64(uint64(d2)>>(uint(aF)%64))
		d4 = d3 + W
		is = d3 - d4&aG
		*(*uint32)(unsafe.Add(a, uint32(b+368))) = uint32(is)
		d5 = 10
		d6 = 2
		d7 = 18
		d8 = 19
		d9 = ia<<11 | ib<<3 | h9<<(uint(d8)%64)
		ea = d9 + aE
		eb = id<<(uint(d5)%64) | ie<<(uint(d6)%64) | ic<<(uint(d7)%64) + int64(uint64(ea)>>(uint(aF)%64))
		ec = eb + W
		it = dU - dV&4261412864 + int64(uint64(ec)>>(uint(aH)%64))
		*(*uint32)(unsafe.Add(a, uint32(b+356))) = uint32(it)
		iu = eb - ec&aG
		*(*uint32)(unsafe.Add(a, uint32(b+352))) = uint32(iu)
		ed = h4<<14 | h5<<6 | h3<<22
		ee = ed + aE
		ef = h7<<(uint(dY)%64) | h8<<(uint(dZ)%64) | h6<<(uint(d0)%64) + int64(uint64(ee)>>(uint(aF)%64))
		eg = ef + W
		iv = ef - eg&aG
		*(*uint32)(unsafe.Add(a, uint32(b+344))) = uint32(iv)
		eh = h0<<(uint(d7)%64)&33292288 | (h1<<(uint(d5)%64) | h2<<(uint(d6)%64))
		ei = eh + aE
		iw = eh + int64(uint64(d4)>>(uint(aH)%64)) - ei&W
		*(*uint32)(unsafe.Add(a, uint32(b+372))) = uint32(iw)
		ix = int64(uint64(eg)>>(uint(aH)%64)) + d9 - ea&234881024
		*(*uint32)(unsafe.Add(a, uint32(b+348))) = uint32(ix)
		ej = im + int64(uint64(ei)>>(uint(aF)%64))*d8
		ek = ej + W
		iy = ed - ee&2113929216 + int64(uint64(ek)>>(uint(aH)%64))
		*(*uint32)(unsafe.Add(a, uint32(b+340))) = uint32(iy)
		iz = ej - ek&aG
		*(*uint32)(unsafe.Add(a, uint32(b+336))) = uint32(iz)
		cv = *(*int32)(unsafe.Add(a, uint32(b+348)))
		A = 1
		B = base.I64_extend_i32_s(cv << (uint(A) % 32))
		ca = base.I64_extend_i32_s(cv)
		cw = *(*int32)(unsafe.Add(a, uint32(b+352)))
		C = base.I64_extend_i32_s(cw)
		cx = *(*int32)(unsafe.Add(a, uint32(b+344)))
		X = base.I64_extend_i32_s(cx << (uint(A) % 32))
		bB = *(*int32)(unsafe.Add(a, uint32(b+356)))
		Y = base.I64_extend_i32_s(bB << (uint(A) % 32))
		cy = *(*int32)(unsafe.Add(a, uint32(b+340)))
		r = base.I64_extend_i32_s(cy << (uint(A) % 32))
		bC = *(*int32)(unsafe.Add(a, uint32(b+360)))
		I = base.I64_extend_i32_s(bC)
		cz = *(*int32)(unsafe.Add(a, uint32(b+336)))
		s = base.I64_extend_i32_s(cz << (uint(A) % 32))
		cA = *(*int32)(unsafe.Add(a, uint32(b+368)))
		cB = 19
		J = base.I64_extend_i32_s(cA * cB)
		bq = base.I64_extend_i32_s(cA)
		cC = *(*int32)(unsafe.Add(a, uint32(b+372)))
		bD = 38
		t = base.I64_extend_i32_s(cC * bD)
		bE = *(*int32)(unsafe.Add(a, uint32(b+364)))
		cb = base.I64_extend_i32_s(bE << (uint(A) % 32))
		br = base.I64_extend_i32_s(bB)
		aI = base.I64_extend_i32_s(cx)
		aJ = base.I64_extend_i32_s(bE * bD)
		cc = base.I64_extend_i32_s(bE)
		el = r*B + aI*aI + s*C + aJ*cc + J*base.I64_extend_i32_s(bC<<(uint(A)%32)) + t*Y
		K = 33554432
		em = el + K
		L = 26
		en = r*C + X*ca + br*s + J*cb + t*I + em>>(uint(L)%64)
		aK = 16777216
		eo = en + aK
		aL = 25
		ep = B*ca + C*X + Y*r + I*s + J*bq + t*cb + eo>>(uint(aL)%64)
		eq = ep + K
		aM = 4227858432
		iA = ep - eq&aM
		*(*uint32)(unsafe.Add(a, uint32(b+312))) = uint32(iA)
		er = base.I64_extend_i32_s(cy)
		cd = base.I64_extend_i32_s(bC * cB)
		ce = base.I64_extend_i32_s(cw << (uint(A) % 32))
		es = base.I64_extend_i32_s(cz)
		et = base.I64_extend_i32_s(bB*bD)*br + es*es + cd*ce + B*aJ + J*X + r*t
		eu = et + K
		ev = Y*cd + s*er + C*aJ + J*B + t*aI + eu>>(uint(L)%64)
		ew = ev + aK
		ex = s*aI + r*er + cd*I + Y*aJ + J*ce + t*B + ew>>(uint(aL)%64)
		ey = ex + K
		iB = ex - ey&aM
		*(*uint32)(unsafe.Add(a, uint32(b+296))) = uint32(iB)
		ez = X*br + C*B + r*I + s*cc + t*bq + eq>>(uint(L)%64)
		eA = ez + aK
		aN = 4261412864
		iC = ez - eA&aN
		*(*uint32)(unsafe.Add(a, uint32(b+316))) = uint32(iC)
		eB = s*ca + r*aI + I*aJ + J*Y + t*C + ey>>(uint(L)%64)
		eC = eB + aK
		iD = eB - eC&aN
		*(*uint32)(unsafe.Add(a, uint32(b+300))) = uint32(iD)
		eD = base.I64_extend_i32_s(cC)
		eE = I*X + C*C + B*Y + r*cb + s*bq + t*eD + eA>>(uint(aL)%64)
		eF = eE + K
		iE = eE - eF&aM
		*(*uint32)(unsafe.Add(a, uint32(b+320))) = uint32(iE)
		eG = -67108864
		eH = el - em&eG + eC>>(uint(aL)%64)
		eI = eH + K
		iF = en - eo&aN + int64(uint64(eI)>>(uint(L)%64))
		*(*uint32)(unsafe.Add(a, uint32(b+308))) = uint32(iF)
		iG = eH - eI&aM
		*(*uint32)(unsafe.Add(a, uint32(b+304))) = uint32(iG)
		eJ = B*I + br*ce + X*cc + r*bq + s*eD + eF>>(uint(L)%64)
		eK = eJ + aK
		iH = eJ - eK&aN
		*(*uint32)(unsafe.Add(a, uint32(b+324))) = uint32(iH)
		eL = et - eu&eG + eK>>(uint(aL)%64)*19
		eM = eL + K
		iI = ev - ew&aN + int64(uint64(eM)>>(uint(L)%64))
		*(*uint32)(unsafe.Add(a, uint32(b+292))) = uint32(iI)
		iJ = eL - eM&aM
		*(*uint32)(unsafe.Add(a, uint32(b+288))) = uint32(iJ)
		o = 0
		cD = *(*int32)(unsafe.Add(a, uint32(b)+324))
		*(*int32)(unsafe.Add(a, uint32(b)+276)) = o - cD
		cE = *(*int32)(unsafe.Add(a, uint32(b)+320))
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = o - cE
		cF = *(*int32)(unsafe.Add(a, uint32(b)+316))
		*(*int32)(unsafe.Add(a, uint32(b)+268)) = o - cF
		cG = *(*int32)(unsafe.Add(a, uint32(b)+312))
		*(*int32)(unsafe.Add(a, uint32(b)+264)) = o - cG
		cH = *(*int32)(unsafe.Add(a, uint32(b)+308))
		*(*int32)(unsafe.Add(a, uint32(b)+260)) = o - cH
		cI = *(*int32)(unsafe.Add(a, uint32(b)+304))
		*(*int32)(unsafe.Add(a, uint32(b)+256)) = o - cI
		cJ = *(*int32)(unsafe.Add(a, uint32(b)+300))
		*(*int32)(unsafe.Add(a, uint32(b)+252)) = o - cJ
		cK = *(*int32)(unsafe.Add(a, uint32(b)+296))
		*(*int32)(unsafe.Add(a, uint32(b)+248)) = o - cK
		cL = *(*int32)(unsafe.Add(a, uint32(b)+292))
		*(*int32)(unsafe.Add(a, uint32(b)+244)) = o - cL
		p = 1
		cM = *(*int32)(unsafe.Add(a, uint32(b)+288))
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = p - cM
		cN = *(*int32)(unsafe.Add(a, uint32(b+252)))
		D = base.I64_extend_i32_s(cN << (uint(p) % 32))
		cf = base.I64_extend_i32_s(cN)
		cO = *(*int32)(unsafe.Add(a, uint32(b+256)))
		E = base.I64_extend_i32_s(cO)
		cP = *(*int32)(unsafe.Add(a, uint32(b+248)))
		Z = base.I64_extend_i32_s(cP << (uint(p) % 32))
		bF = *(*int32)(unsafe.Add(a, uint32(b+260)))
		aa = base.I64_extend_i32_s(bF << (uint(p) % 32))
		cQ = *(*int32)(unsafe.Add(a, uint32(b+244)))
		u = base.I64_extend_i32_s(cQ << (uint(p) % 32))
		bG = *(*int32)(unsafe.Add(a, uint32(b+264)))
		N = base.I64_extend_i32_s(bG)
		cR = *(*int32)(unsafe.Add(a, uint32(b+240)))
		v = base.I64_extend_i32_s(cR << (uint(p) % 32))
		cS = *(*int32)(unsafe.Add(a, uint32(b+272)))
		cT = 19
		O = base.I64_extend_i32_s(cS * cT)
		bs = base.I64_extend_i32_s(cS)
		cU = *(*int32)(unsafe.Add(a, uint32(b+276)))
		bH = 38
		w = base.I64_extend_i32_s(cU * bH)
		bI = *(*int32)(unsafe.Add(a, uint32(b+268)))
		cg = base.I64_extend_i32_s(bI << (uint(p) % 32))
		bt = base.I64_extend_i32_s(bF)
		aO = base.I64_extend_i32_s(cP)
		aP = base.I64_extend_i32_s(bI * bH)
		ch = base.I64_extend_i32_s(bI)
		eN = u*D + aO*aO + v*E + aP*ch + O*base.I64_extend_i32_s(bG<<(uint(p)%32)) + w*aa
		P = 33554432
		eO = eN + P
		Q = 26
		eP = u*E + Z*cf + bt*v + O*cg + w*N + eO>>(uint(Q)%64)
		aQ = 16777216
		eQ = eP + aQ
		aR = 25
		eR = D*cf + E*Z + aa*u + N*v + O*bs + w*cg + eQ>>(uint(aR)%64)
		eS = eR + P
		aS = 4227858432
		iK = eR - eS&aS
		*(*uint32)(unsafe.Add(a, uint32(b+168))) = uint32(iK)
		eT = base.I64_extend_i32_s(cQ)
		ci = base.I64_extend_i32_s(bG * cT)
		cj = base.I64_extend_i32_s(cO << (uint(p) % 32))
		eU = base.I64_extend_i32_s(cR)
		eV = base.I64_extend_i32_s(bF*bH)*bt + eU*eU + ci*cj + D*aP + O*Z + u*w
		eW = eV + P
		eX = aa*ci + v*eT + E*aP + O*D + w*aO + eW>>(uint(Q)%64)
		eY = eX + aQ
		eZ = v*aO + u*eT + ci*N + aa*aP + O*cj + w*D + eY>>(uint(aR)%64)
		e0 = eZ + P
		iL = eZ - e0&aS
		*(*uint32)(unsafe.Add(a, uint32(b+152))) = uint32(iL)
		e1 = Z*bt + E*D + u*N + v*ch + w*bs + eS>>(uint(Q)%64)
		e2 = e1 + aQ
		aT = 4261412864
		iM = e1 - e2&aT
		*(*uint32)(unsafe.Add(a, uint32(b+172))) = uint32(iM)
		e3 = v*cf + u*aO + N*aP + O*aa + w*E + e0>>(uint(Q)%64)
		e4 = e3 + aQ
		iN = e3 - e4&aT
		*(*uint32)(unsafe.Add(a, uint32(b+156))) = uint32(iN)
		e5 = base.I64_extend_i32_s(cU)
		e6 = N*Z + E*E + D*aa + u*cg + v*bs + w*e5 + e2>>(uint(aR)%64)
		e7 = e6 + P
		iO = e6 - e7&aS
		*(*uint32)(unsafe.Add(a, uint32(b+176))) = uint32(iO)
		e8 = -67108864
		e9 = eN - eO&e8 + e4>>(uint(aR)%64)
		fa = e9 + P
		iP = eP - eQ&aT + int64(uint64(fa)>>(uint(Q)%64))
		*(*uint32)(unsafe.Add(a, uint32(b+164))) = uint32(iP)
		iQ = e9 - fa&aS
		*(*uint32)(unsafe.Add(a, uint32(b+160))) = uint32(iQ)
		fb = D*N + bt*cj + Z*ch + u*bs + v*e5 + e7>>(uint(Q)%64)
		fc = fb + aQ
		iR = fb - fc&aT
		*(*uint32)(unsafe.Add(a, uint32(b+180))) = uint32(iR)
		fd = eV - eW&e8 + fc>>(uint(aR)%64)*19
		fe = fd + P
		iS = eX - eY&aT + int64(uint64(fe)>>(uint(Q)%64))
		*(*uint32)(unsafe.Add(a, uint32(b+148))) = uint32(iS)
		iT = fd - fe&aS
		*(*uint32)(unsafe.Add(a, uint32(b+144))) = uint32(iT)
		*(*int32)(unsafe.Add(a, uint32(b)+228)) = cD
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = cE
		*(*int32)(unsafe.Add(a, uint32(b)+220)) = cF
		*(*int32)(unsafe.Add(a, uint32(b)+216)) = cG
		*(*int32)(unsafe.Add(a, uint32(b)+212)) = cH
		*(*int32)(unsafe.Add(a, uint32(b)+208)) = cI
		*(*int32)(unsafe.Add(a, uint32(b)+204)) = cJ
		*(*int32)(unsafe.Add(a, uint32(b)+200)) = cK
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = cL
		q = 1
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = cM + q
		cV = *(*int32)(unsafe.Add(a, uint32(b+204)))
		F = base.I64_extend_i32_s(cV << (uint(q) % 32))
		ck = base.I64_extend_i32_s(cV)
		cW = *(*int32)(unsafe.Add(a, uint32(b+208)))
		G = base.I64_extend_i32_s(cW)
		cX = *(*int32)(unsafe.Add(a, uint32(b+200)))
		ab = base.I64_extend_i32_s(cX << (uint(q) % 32))
		bJ = *(*int32)(unsafe.Add(a, uint32(b+212)))
		ac = base.I64_extend_i32_s(bJ << (uint(q) % 32))
		cY = *(*int32)(unsafe.Add(a, uint32(b+196)))
		x = base.I64_extend_i32_s(cY << (uint(q) % 32))
		bK = *(*int32)(unsafe.Add(a, uint32(b+216)))
		R = base.I64_extend_i32_s(bK)
		cZ = *(*int32)(unsafe.Add(a, uint32(b+192)))
		y = base.I64_extend_i32_s(cZ << (uint(q) % 32))
		c0 = *(*int32)(unsafe.Add(a, uint32(b+224)))
		c1 = 19
		S = base.I64_extend_i32_s(c0 * c1)
		bu = base.I64_extend_i32_s(c0)
		c2 = *(*int32)(unsafe.Add(a, uint32(b+228)))
		bL = 38
		z = base.I64_extend_i32_s(c2 * bL)
		bM = *(*int32)(unsafe.Add(a, uint32(b+220)))
		cl = base.I64_extend_i32_s(bM << (uint(q) % 32))
		bv = base.I64_extend_i32_s(bJ)
		aU = base.I64_extend_i32_s(cX)
		aV = base.I64_extend_i32_s(bM * bL)
		cm = base.I64_extend_i32_s(bM)
		ff = x*F + aU*aU + y*G + aV*cm + S*base.I64_extend_i32_s(bK<<(uint(q)%32)) + z*ac
		T = 33554432
		fg = ff + T
		U = 26
		fh = x*G + ab*ck + bv*y + S*cl + z*R + fg>>(uint(U)%64)
		aW = 16777216
		fi = fh + aW
		aX = 25
		fj = F*ck + G*ab + ac*x + R*y + S*bu + z*cl + fi>>(uint(aX)%64)
		fk = fj + T
		aY = 4227858432
		iU = fj - fk&aY
		*(*uint32)(unsafe.Add(a, uint32(b+120))) = uint32(iU)
		fl = base.I64_extend_i32_s(cY)
		cn = base.I64_extend_i32_s(bK * c1)
		co = base.I64_extend_i32_s(cW << (uint(q) % 32))
		fm = base.I64_extend_i32_s(cZ)
		fn = base.I64_extend_i32_s(bJ*bL)*bv + fm*fm + cn*co + F*aV + S*ab + x*z
		fo = fn + T
		fp = ac*cn + y*fl + G*aV + S*F + z*aU + fo>>(uint(U)%64)
		fq = fp + aW
		fr = y*aU + x*fl + cn*R + ac*aV + S*co + z*F + fq>>(uint(aX)%64)
		fs = fr + T
		iV = fr - fs&aY
		*(*uint32)(unsafe.Add(a, uint32(b+104))) = uint32(iV)
		ft = ab*bv + G*F + x*R + y*cm + z*bu + fk>>(uint(U)%64)
		fu = ft + aW
		aZ = 4261412864
		iW = ft - fu&aZ
		*(*uint32)(unsafe.Add(a, uint32(b+124))) = uint32(iW)
		fv = y*ck + x*aU + R*aV + S*ac + z*G + fs>>(uint(U)%64)
		fw = fv + aW
		iX = fv - fw&aZ
		*(*uint32)(unsafe.Add(a, uint32(b+108))) = uint32(iX)
		fx = base.I64_extend_i32_s(c2)
		fy = R*ab + G*G + F*ac + x*cl + y*bu + z*fx + fu>>(uint(aX)%64)
		fz = fy + T
		iY = fy - fz&aY
		*(*uint32)(unsafe.Add(a, uint32(b+128))) = uint32(iY)
		fA = -67108864
		fB = ff - fg&fA + fw>>(uint(aX)%64)
		fC = fB + T
		iZ = fh - fi&aZ + int64(uint64(fC)>>(uint(U)%64))
		*(*uint32)(unsafe.Add(a, uint32(b+116))) = uint32(iZ)
		i0 = fB - fC&aY
		*(*uint32)(unsafe.Add(a, uint32(b+112))) = uint32(i0)
		fD = F*R + bv*co + ab*cm + x*bu + y*fx + fz>>(uint(U)%64)
		fE = fD + aW
		i1 = fD - fE&aZ
		*(*uint32)(unsafe.Add(a, uint32(b+132))) = uint32(i1)
		fF = fn - fo&fA + fE>>(uint(aX)%64)*19
		fG = fF + T
		i2 = fp - fq&aZ + int64(uint64(fG)>>(uint(U)%64))
		*(*uint32)(unsafe.Add(a, uint32(b+100))) = uint32(i2)
		i3 = fF - fG&aY
		*(*uint32)(unsafe.Add(a, uint32(b+96))) = uint32(i3)
		bN = b + 48
		Fn27416(m, bN, 24422848, b+144)
		a = m.M
		fM = *(*int32)(unsafe.Add(a, uint32(b)+96))
		fN = *(*int32)(unsafe.Add(a, uint32(b)+48))
		fO = *(*int32)(unsafe.Add(a, uint32(b)+100))
		fP = *(*int32)(unsafe.Add(a, uint32(b)+52))
		fQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
		fR = *(*int32)(unsafe.Add(a, uint32(b)+56))
		fS = *(*int32)(unsafe.Add(a, uint32(b)+108))
		fT = *(*int32)(unsafe.Add(a, uint32(b)+60))
		fU = *(*int32)(unsafe.Add(a, uint32(b)+112))
		fV = *(*int32)(unsafe.Add(a, uint32(b)+64))
		fW = *(*int32)(unsafe.Add(a, uint32(b)+116))
		fX = *(*int32)(unsafe.Add(a, uint32(b)+68))
		fY = *(*int32)(unsafe.Add(a, uint32(b)+120))
		fZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
		f0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
		f1 = *(*int32)(unsafe.Add(a, uint32(b)+76))
		f2 = *(*int32)(unsafe.Add(a, uint32(b)+128))
		f3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
		e = 0
		f4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
		f5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = e - (f4 + f5)
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = e - (f2 + f3)
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = e - (f0 + f1)
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = e - (fY + fZ)
		*(*int32)(unsafe.Add(a, uint32(b)+68)) = e - (fW + fX)
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = e - (fU + fV)
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = e - (fS + fT)
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = e - (fQ + fR)
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = e - (fP + fO)
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = e - (fM + fN)
		Fn27416(m, b, bN, b+96)
		a = m.M
		bw = 0
		*(*int64)(unsafe.Add(a, uint32(b)+388)) = bw
		c = 1
		*(*int32)(unsafe.Add(a, uint32(b)+384)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+396)) = bw
		*(*int64)(unsafe.Add(a, uint32(b)+404)) = bw
		*(*int64)(unsafe.Add(a, uint32(b)+412)) = bw
		*(*int32)(unsafe.Add(a, uint32(b)+420)) = e
		bO = b + 432
		f6 = Fn27436(m, bO, b+384, b)
		a = m.M
		Fn27416(m, l0, bO, b+192)
		a = m.M
		H = l0 + 40
		Fn27416(m, H, bO, l0)
		a = m.M
		Fn27416(m, H, H, bN)
		a = m.M
		Fn27416(m, l0, l0, b+336)
		a = m.M
		a0 = l0 + 36
		f7 = *(*int32)(unsafe.Add(a, uint32(a0)))
		a1 = f7 << (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(a0))) = a1
		a2 = l0 + 32
		f8 = *(*int32)(unsafe.Add(a, uint32(a2)))
		a3 = f8 << (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(a2))) = a3
		a4 = l0 + 28
		f9 = *(*int32)(unsafe.Add(a, uint32(a4)))
		a5 = f9 << (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(a4))) = a5
		bP = 24
		a6 = l0 + bP
		ga = *(*int32)(unsafe.Add(a, uint32(a6)))
		a7 = ga << (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(a6))) = a7
		c3 = 20
		a8 = l0 + c3
		gb = *(*int32)(unsafe.Add(a, uint32(a8)))
		a9 = gb << (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(a8))) = a9
		bQ = 16
		ba = l0 + bQ
		gc = *(*int32)(unsafe.Add(a, uint32(ba)))
		bb = gc << (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(ba))) = bb
		c4 = 12
		bc = l0 + c4
		gd = *(*int32)(unsafe.Add(a, uint32(bc)))
		bd = gd << (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(bc))) = bd
		bR = 8
		be = l0 + bR
		ge = *(*int32)(unsafe.Add(a, uint32(be)))
		bf = ge << (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(be))) = bf
		bS = 4
		bg = l0 + bS
		gf = *(*int32)(unsafe.Add(a, uint32(bg)))
		bh = gf << (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(bg))) = bh
		gg = *(*int32)(unsafe.Add(a, uint32(l0)))
		V = gg << (uint(c) % 32)
		*(*int32)(unsafe.Add(a, uint32(l0))) = V
		c5 = *(*int32)(unsafe.Add(a, uint32(a2)))
		c6 = *(*int32)(unsafe.Add(a, uint32(a4)))
		c7 = *(*int32)(unsafe.Add(a, uint32(a6)))
		c8 = *(*int32)(unsafe.Add(a, uint32(a8)))
		c9 = *(*int32)(unsafe.Add(a, uint32(ba)))
		da = *(*int32)(unsafe.Add(a, uint32(bc)))
		db = *(*int32)(unsafe.Add(a, uint32(be)))
		dc = *(*int32)(unsafe.Add(a, uint32(bg)))
		bT = *(*int32)(unsafe.Add(a, uint32(a0)))
		bU = 19
		f = 25
		g = 26
		ad = ((c5+(c6+(c7+(c8+(c9+(da+(db+(dc+(V+int32(uint32(bT*bU+16777216)>>(uint(f)%32)))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32)+bT)>>(uint(f)%32)*bU + V
		*(*uint8)(unsafe.Add(a, uint32(b+480))) = uint8(ad)
		bV = 2
		gh = int32(uint32(ad) >> (uint(bQ) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+482))) = uint8(gh)
		gi = int32(uint32(ad) >> (uint(bR) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+481))) = uint8(gi)
		bW = 5
		ae = dc + ad>>(uint(g)%32)
		gj = int32(uint32(ae) >> 14)
		*(*uint8)(unsafe.Add(a, uint32(b+485))) = uint8(gj)
		bX = 6
		gk = int32(uint32(ae) >> (uint(bX) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+484))) = uint8(gk)
		bi = 3
		gl = int32(uint32(ad)>>(uint(bP)%32))&bi | ae<<(uint(bV)%32)
		*(*uint8)(unsafe.Add(a, uint32(b+483))) = uint8(gl)
		af = db + ae>>(uint(f)%32)
		dd = 13
		gm = int32(uint32(af) >> (uint(dd) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+488))) = uint8(gm)
		gn = int32(uint32(af) >> (uint(bW) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+487))) = uint8(gn)
		gp = af<<(uint(bi)%32) | int32(uint32(ae&29360128)>>22)
		*(*uint8)(unsafe.Add(a, uint32(b+486))) = uint8(gp)
		ag = da + af>>(uint(g)%32)
		gq = int32(uint32(ag) >> 11)
		*(*uint8)(unsafe.Add(a, uint32(b+491))) = uint8(gq)
		de = 10
		gr = int32(uint32(ag) >> (uint(bi) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+490))) = uint8(gr)
		df = 21
		gs = ag<<(uint(bW)%32) | int32(uint32(af&65011712)>>(uint(df)%32))
		*(*uint8)(unsafe.Add(a, uint32(b+489))) = uint8(gs)
		ah = c9 + ag>>(uint(f)%32)
		dg = 18
		gt = int32(uint32(ah) >> (uint(dg) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+495))) = uint8(gt)
		gu = int32(uint32(ah) >> (uint(de) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+494))) = uint8(gu)
		gv = int32(uint32(ah) >> (uint(bV) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+493))) = uint8(gv)
		ai = c8 + ah>>(uint(g)%32)
		*(*uint8)(unsafe.Add(a, uint32(b+496))) = uint8(ai)
		gw = ah<<(uint(bX)%32) | int32(uint32(ag&33030144)>>(uint(bU)%32))
		*(*uint8)(unsafe.Add(a, uint32(b+492))) = uint8(gw)
		gx = int32(uint32(ai) >> (uint(bQ) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+498))) = uint8(gx)
		gy = int32(uint32(ai) >> (uint(bR) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+497))) = uint8(gy)
		aj = c7 + ai>>(uint(f)%32)
		gz = int32(uint32(aj) >> 15)
		*(*uint8)(unsafe.Add(a, uint32(b+501))) = uint8(gz)
		gA = int32(uint32(aj) >> 7)
		*(*uint8)(unsafe.Add(a, uint32(b+500))) = uint8(gA)
		gB = int32(uint32(ai)>>(uint(bP)%32))&c | aj<<(uint(c)%32)
		*(*uint8)(unsafe.Add(a, uint32(b+499))) = uint8(gB)
		ak = c6 + aj>>(uint(g)%32)
		gC = int32(uint32(ak) >> (uint(dd) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+504))) = uint8(gC)
		gD = int32(uint32(ak) >> (uint(bW) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+503))) = uint8(gD)
		gE = ak<<(uint(bi)%32) | int32(uint32(aj&58720256)>>23)
		*(*uint8)(unsafe.Add(a, uint32(b+502))) = uint8(gE)
		al = c5 + ak>>(uint(f)%32)
		gF = int32(uint32(al) >> (uint(c4) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+507))) = uint8(gF)
		gG = int32(uint32(al) >> (uint(bS) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+506))) = uint8(gG)
		gH = al<<(uint(bS)%32) | int32(uint32(ak&31457280)>>(uint(df)%32))
		*(*uint8)(unsafe.Add(a, uint32(b+505))) = uint8(gH)
		bj = bT + al>>(uint(g)%32)
		gI = int32(uint32(bj) >> (uint(de) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+510))) = uint8(gI)
		gJ = int32(uint32(bj) >> (uint(bV) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+509))) = uint8(gJ)
		gK = int32(uint32(bj&33292288) >> (uint(dg) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+511))) = uint8(gK)
		gL = bj<<(uint(bX)%32) | int32(uint32(al&66060288)>>(uint(c3)%32))
		*(*uint8)(unsafe.Add(a, uint32(b+508))) = uint8(gL)
		d = 0
		gM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+480)))
		bk = 1
		h = d - gM&bk
		*(*int32)(unsafe.Add(a, uint32(a0))) = h&(a1^(d-a1)) ^ a1
		*(*int32)(unsafe.Add(a, uint32(a2))) = (a3^(d-a3))&h ^ a3
		*(*int32)(unsafe.Add(a, uint32(a4))) = (a5^(d-a5))&h ^ a5
		*(*int32)(unsafe.Add(a, uint32(a6))) = (a7^(d-a7))&h ^ a7
		*(*int32)(unsafe.Add(a, uint32(a8))) = (a9^(d-a9))&h ^ a9
		*(*int32)(unsafe.Add(a, uint32(ba))) = (bb^(d-bb))&h ^ bb
		*(*int32)(unsafe.Add(a, uint32(bc))) = (bd^(d-bd))&h ^ bd
		*(*int32)(unsafe.Add(a, uint32(be))) = (bf^(d-bf))&h ^ bf
		*(*int32)(unsafe.Add(a, uint32(bg))) = (bh^(d-bh))&h ^ bh
		*(*int32)(unsafe.Add(a, uint32(l0))) = (V^(d-V))&h ^ V
		Fn27416(m, H, b+240, H)
		a = m.M
		bx = 0
		*(*int64)(unsafe.Add(a, uint32(l0+84))) = bx
		*(*int32)(unsafe.Add(a, uint32(l0+80))) = bk
		*(*int64)(unsafe.Add(a, uint32(l0+92))) = bx
		*(*int64)(unsafe.Add(a, uint32(l0+100))) = bx
		*(*int64)(unsafe.Add(a, uint32(l0+108))) = bx
		*(*int32)(unsafe.Add(a, uint32(l0+116))) = d
		dh = l0 + 120
		Fn27416(m, dh, l0, H)
		a = m.M
		di = *(*int32)(unsafe.Add(a, uint32(l0+152)))
		dj = *(*int32)(unsafe.Add(a, uint32(l0+148)))
		dk = 24
		dl = *(*int32)(unsafe.Add(a, uint32(l0+144)))
		dm = *(*int32)(unsafe.Add(a, uint32(l0+140)))
		dn = 16
		do = *(*int32)(unsafe.Add(a, uint32(l0+136)))
		dp = *(*int32)(unsafe.Add(a, uint32(l0+132)))
		dq = 8
		dr = *(*int32)(unsafe.Add(a, uint32(l0+128)))
		ds = 4
		dt = *(*int32)(unsafe.Add(a, uint32(l0+124)))
		du = *(*int32)(unsafe.Add(a, uint32(dh)))
		bY = *(*int32)(unsafe.Add(a, uint32(l0+156)))
		bZ = 19
		i = 25
		j = 26
		am = ((di+(dj+(dl+(dm+(do+(dp+(dr+(dt+(du+int32(uint32(bY*bZ+16777216)>>(uint(i)%32)))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32)+bY)>>(uint(i)%32)*bZ + du
		*(*uint8)(unsafe.Add(a, uint32(b+480))) = uint8(am)
		b0 = 2
		gN = int32(uint32(am) >> (uint(dn) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+482))) = uint8(gN)
		gO = int32(uint32(am) >> (uint(dq) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+481))) = uint8(gO)
		b1 = 5
		an = dt + am>>(uint(j)%32)
		gP = int32(uint32(an) >> 14)
		*(*uint8)(unsafe.Add(a, uint32(b+485))) = uint8(gP)
		b2 = 6
		gQ = int32(uint32(an) >> (uint(b2) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+484))) = uint8(gQ)
		bl = 3
		gR = int32(uint32(am)>>(uint(dk)%32))&bl | an<<(uint(b0)%32)
		*(*uint8)(unsafe.Add(a, uint32(b+483))) = uint8(gR)
		ao = dr + an>>(uint(i)%32)
		dv = 13
		gS = int32(uint32(ao) >> (uint(dv) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+488))) = uint8(gS)
		gT = int32(uint32(ao) >> (uint(b1) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+487))) = uint8(gT)
		gU = ao<<(uint(bl)%32) | int32(uint32(an&29360128)>>22)
		*(*uint8)(unsafe.Add(a, uint32(b+486))) = uint8(gU)
		ap = dp + ao>>(uint(j)%32)
		gV = int32(uint32(ap) >> 11)
		*(*uint8)(unsafe.Add(a, uint32(b+491))) = uint8(gV)
		dw = 10
		gW = int32(uint32(ap) >> (uint(bl) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+490))) = uint8(gW)
		dx = 21
		gX = ap<<(uint(b1)%32) | int32(uint32(ao&65011712)>>(uint(dx)%32))
		*(*uint8)(unsafe.Add(a, uint32(b+489))) = uint8(gX)
		aq = do + ap>>(uint(i)%32)
		dy = 18
		gY = int32(uint32(aq) >> (uint(dy) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+495))) = uint8(gY)
		gZ = int32(uint32(aq) >> (uint(dw) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+494))) = uint8(gZ)
		g0 = int32(uint32(aq) >> (uint(b0) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+493))) = uint8(g0)
		ar = dm + aq>>(uint(j)%32)
		*(*uint8)(unsafe.Add(a, uint32(b+496))) = uint8(ar)
		g1 = aq<<(uint(b2)%32) | int32(uint32(ap&33030144)>>(uint(bZ)%32))
		*(*uint8)(unsafe.Add(a, uint32(b+492))) = uint8(g1)
		g2 = int32(uint32(ar) >> (uint(dn) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+498))) = uint8(g2)
		g3 = int32(uint32(ar) >> (uint(dq) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+497))) = uint8(g3)
		as = dl + ar>>(uint(i)%32)
		g4 = int32(uint32(as) >> 15)
		*(*uint8)(unsafe.Add(a, uint32(b+501))) = uint8(g4)
		g5 = int32(uint32(as) >> 7)
		*(*uint8)(unsafe.Add(a, uint32(b+500))) = uint8(g5)
		g6 = int32(uint32(ar)>>(uint(dk)%32))&bk | as<<(uint(bk)%32)
		*(*uint8)(unsafe.Add(a, uint32(b+499))) = uint8(g6)
		at = dj + as>>(uint(j)%32)
		g7 = int32(uint32(at) >> (uint(dv) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+504))) = uint8(g7)
		g8 = int32(uint32(at) >> (uint(b1) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+503))) = uint8(g8)
		g9 = at<<(uint(bl)%32) | int32(uint32(as&58720256)>>23)
		*(*uint8)(unsafe.Add(a, uint32(b+502))) = uint8(g9)
		au = di + at>>(uint(i)%32)
		ha = int32(uint32(au) >> 12)
		*(*uint8)(unsafe.Add(a, uint32(b+507))) = uint8(ha)
		hb = int32(uint32(au) >> (uint(ds) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+506))) = uint8(hb)
		hc = au<<(uint(ds)%32) | int32(uint32(at&31457280)>>(uint(dx)%32))
		*(*uint8)(unsafe.Add(a, uint32(b+505))) = uint8(hc)
		bm = bY + au>>(uint(j)%32)
		hd = int32(uint32(bm) >> (uint(dw) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+510))) = uint8(hd)
		he = int32(uint32(bm) >> (uint(b0) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+509))) = uint8(he)
		hf = int32(uint32(bm&33292288) >> (uint(dy) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+511))) = uint8(hf)
		hg = bm<<(uint(b2)%32) | int32(uint32(au&66060288)>>20)
		*(*uint8)(unsafe.Add(a, uint32(b+508))) = uint8(hg)
		hh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+480)))
		dz = *(*int32)(unsafe.Add(a, uint32(l0+72)))
		dA = *(*int32)(unsafe.Add(a, uint32(l0+68)))
		dB = 24
		dC = *(*int32)(unsafe.Add(a, uint32(l0+64)))
		dD = *(*int32)(unsafe.Add(a, uint32(l0+60)))
		dE = 16
		dF = *(*int32)(unsafe.Add(a, uint32(l0+56)))
		dG = *(*int32)(unsafe.Add(a, uint32(l0+52)))
		dH = 8
		dI = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		dJ = 4
		dK = *(*int32)(unsafe.Add(a, uint32(l0+44)))
		dL = *(*int32)(unsafe.Add(a, uint32(H)))
		b3 = *(*int32)(unsafe.Add(a, uint32(l0+76)))
		b4 = 19
		k = 25
		l = 26
		av = ((dz+(dA+(dC+(dD+(dF+(dG+(dI+(dK+(dL+int32(uint32(b3*b4+16777216)>>(uint(k)%32)))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32)+b3)>>(uint(k)%32)*b4 + dL
		*(*uint8)(unsafe.Add(a, uint32(b+480))) = uint8(av)
		b5 = 2
		hi = int32(uint32(av) >> (uint(dE) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+482))) = uint8(hi)
		dM = 1
		hj = int32(uint32(av) >> (uint(dH) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+481))) = uint8(hj)
		b6 = 5
		aw = dK + av>>(uint(l)%32)
		hk = int32(uint32(aw) >> 14)
		*(*uint8)(unsafe.Add(a, uint32(b+485))) = uint8(hk)
		b7 = 6
		hl = int32(uint32(aw) >> (uint(b7) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+484))) = uint8(hl)
		bn = 3
		hm = int32(uint32(av)>>(uint(dB)%32))&bn | aw<<(uint(b5)%32)
		*(*uint8)(unsafe.Add(a, uint32(b+483))) = uint8(hm)
		ax = dI + aw>>(uint(k)%32)
		dN = 13
		hn = int32(uint32(ax) >> (uint(dN) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+488))) = uint8(hn)
		ho = int32(uint32(ax) >> (uint(b6) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+487))) = uint8(ho)
		hp = ax<<(uint(bn)%32) | int32(uint32(aw&29360128)>>22)
		*(*uint8)(unsafe.Add(a, uint32(b+486))) = uint8(hp)
		ay = dG + ax>>(uint(l)%32)
		hq = int32(uint32(ay) >> 11)
		*(*uint8)(unsafe.Add(a, uint32(b+491))) = uint8(hq)
		dO = 10
		hr = int32(uint32(ay) >> (uint(bn) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+490))) = uint8(hr)
		dP = 21
		hs = ay<<(uint(b6)%32) | int32(uint32(ax&65011712)>>(uint(dP)%32))
		*(*uint8)(unsafe.Add(a, uint32(b+489))) = uint8(hs)
		az = dF + ay>>(uint(k)%32)
		dQ = 18
		ht = int32(uint32(az) >> (uint(dQ) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+495))) = uint8(ht)
		hu = int32(uint32(az) >> (uint(dO) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+494))) = uint8(hu)
		hv = int32(uint32(az) >> (uint(b5) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+493))) = uint8(hv)
		aA = dD + az>>(uint(l)%32)
		*(*uint8)(unsafe.Add(a, uint32(b+496))) = uint8(aA)
		hw = az<<(uint(b7)%32) | int32(uint32(ay&33030144)>>(uint(b4)%32))
		*(*uint8)(unsafe.Add(a, uint32(b+492))) = uint8(hw)
		hx = int32(uint32(aA) >> (uint(dE) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+498))) = uint8(hx)
		hy = int32(uint32(aA) >> (uint(dH) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+497))) = uint8(hy)
		aB = dC + aA>>(uint(k)%32)
		hz = int32(uint32(aB) >> 15)
		*(*uint8)(unsafe.Add(a, uint32(b+501))) = uint8(hz)
		hA = int32(uint32(aB) >> 7)
		*(*uint8)(unsafe.Add(a, uint32(b+500))) = uint8(hA)
		hB = int32(uint32(aA)>>(uint(dB)%32))&dM | aB<<(uint(dM)%32)
		*(*uint8)(unsafe.Add(a, uint32(b+499))) = uint8(hB)
		aC = dA + aB>>(uint(l)%32)
		hC = int32(uint32(aC) >> (uint(dN) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+504))) = uint8(hC)
		hD = int32(uint32(aC) >> (uint(b6) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+503))) = uint8(hD)
		hE = aC<<(uint(bn)%32) | int32(uint32(aB&58720256)>>23)
		*(*uint8)(unsafe.Add(a, uint32(b+502))) = uint8(hE)
		aD = dz + aC>>(uint(k)%32)
		hF = int32(uint32(aD) >> 12)
		*(*uint8)(unsafe.Add(a, uint32(b+507))) = uint8(hF)
		hG = int32(uint32(aD) >> (uint(dJ) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+506))) = uint8(hG)
		hH = aD<<(uint(dJ)%32) | int32(uint32(aC&31457280)>>(uint(dP)%32))
		*(*uint8)(unsafe.Add(a, uint32(b+505))) = uint8(hH)
		bo = b3 + aD>>(uint(l)%32)
		hI = int32(uint32(bo) >> (uint(dO) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+510))) = uint8(hI)
		hJ = int32(uint32(bo) >> (uint(b5) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+509))) = uint8(hJ)
		hK = int32(uint32(bo&33292288) >> (uint(dQ) % 32))
		*(*uint8)(unsafe.Add(a, uint32(b+511))) = uint8(hK)
		hL = bo<<(uint(b7)%32) | int32(uint32(aD&66060288)>>20)
		*(*uint8)(unsafe.Add(a, uint32(b+508))) = uint8(hL)
		b8 = 0
		hM = m.G0
		n = hM - 16
		*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(b8)
		b9 = b8
		for {
			bp = b + 480 + b9
			hN = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
			hO = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
			hP = hN | hO
			*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(hP)
			hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bp+1))))
			hR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
			hS = hQ | hR
			*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(hS)
			hT = int32(*(*uint8)(unsafe.Add(a, uint32(bp+2))))
			hU = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
			hV = hT | hU
			*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(hV)
			hW = int32(*(*uint8)(unsafe.Add(a, uint32(bp+3))))
			hX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
			hY = hW | hX
			*(*uint8)(unsafe.Add(a, uint32(n)+15)) = uint8(hY)
			dR = b9 + 4
			if 32 != dR {
				b9 = dR
				continue
			}
			break
			break
		}
		hZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
		dS = 1
		dT = b8 - (int32(uint32(hZ-1)>>31) | (dS - f6 | hh&dS))
	} else {
		dT = -1
	}
	m.G0 = b + 512
	return dT
}
func Fn27981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, N, y, h, c, aw, j, A, ax, ay, q, O, P, Q, R, S int32
	var k, r, B, s, T, U, V, W, f, X, Y, az, aA, aB, aC, C int32
	var D, b, e, t, aD, aE, aF, Z, aG, aa, ab, aH, aI, z, u, l int32
	var E, aJ, aK, v, ac, ad, ae, af, ag, n, w, F, x, ah, ai, g int32
	var aj, ak, aL, aM, aN, aO, G, H, i, I, al, am, an, aP, J, ao int32
	var ap, p, K, aq, ar, as, aQ, L, o, aR, at, au, av int32
	_, _, _, _, _, _ = ax, aA, aE, aH, aJ, aM
	d = l0 + l1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N&1 != 0 {
		b = l0
		e = l1
		goto a
	}
	if N&2 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = y + l1
	c = l0 - y
	aw = *(*int32)(unsafe.Add(a, _consts[76]))
	if c != aw {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = 3
	if V&W != W {
		b = c
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V & -2
	*(*int32)(unsafe.Add(a, _consts[77])) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h | 1
	return
c:
	return
a:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if t&2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t & -2
	*(*int32)(unsafe.Add(a, uint32(b+e))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	i = e
j:
	if uint32(i) <= 255 {
		goto k
	}
	if uint32(i) <= 16777215 {
		goto l
	}
	p = 31
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	K = p << 2
	aq = *(*int32)(unsafe.Add(a, _consts[78]))
	ar = int32(1) << (uint(p) % 32)
	if aq&ar == 0 {
		goto n
	}
	if p != 31 {
		goto o
	}
	as = 0
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[79])))
	L = i << (uint(as) % 32)
	o = aQ
q:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aR&-8 == i {
		goto r
	}
	at = o + int32(uint32(L)>>29)&4
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if au != 0 {
		L = L << 1
		o = au
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(at+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	return
d:
	if q == 0 {
		b = c
		e = h
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Y = X << 2
	az = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[79])))
	if az == c {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if c == aC {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = f
u:
	if f == 0 {
		b = c
		e = h
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C != 0 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if D == 0 {
		b = c
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = f
	b = c
	e = h
	goto a
y:
	f = 0
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	b = c
	e = h
	goto a
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(y) <= 255 {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if c != j {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if P != 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Q == 0 {
		goto y
	}
	R = Q
	S = c + 16
D:
	r = R
	s = S
	k = r
	B = s
f:
	T = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if T != 0 {
		r = T
		s = k + 20
		k = r
		B = s
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if U != 0 {
		r = U
		s = k + 16
		k = r
		B = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	f = k
	goto d
A:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != A {
		goto z
	}
	ax = 25712060
	ay = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ay & base.I32_rotl(int32(-2), int32(uint32(y)>>3))
	b = c
	e = h
	goto a
B:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = O
	f = j
	goto d
C:
	R = P
	S = c + 20
	goto D
s:
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[79]))) = f
	if f != 0 {
		goto v
	}
	aA = 25712064
	aB = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = aB & base.I32_rotl(int32(-2), X)
	b = c
	e = h
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = f
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = f
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(b+u))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u | 1
	if b != ab {
		i = u
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[77])) = u
	return
e:
	if v == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ak = aj << 2
	aL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[79])))
	if aL == d {
		goto E
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if d == aO {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = g
G:
	if g == 0 {
		goto b
	}
H:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if G != 0 {
		goto I
	}
J:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if H == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = g
	goto b
K:
	g = 0
	goto e
i:
	aD = *(*int32)(unsafe.Add(a, _consts[81]))
	if aD == d {
		goto L
	}
	ab = *(*int32)(unsafe.Add(a, _consts[76]))
	if ab == d {
		goto M
	}
	u = t&-8 + e
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(t) <= 255 {
		goto N
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != d {
		goto O
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ad != 0 {
		goto P
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ae == 0 {
		goto K
	}
	af = ae
	ag = d + 16
Q:
	w = af
	x = ag
	n = w
	F = x
g:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ah != 0 {
		w = ah
		x = n + 20
		n = w
		F = x
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ai != 0 {
		w = ai
		x = n + 16
		n = w
		F = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	g = n
	goto e
L:
	*(*int32)(unsafe.Add(a, _consts[81])) = b
	aE = 25712072
	aF = *(*int32)(unsafe.Add(a, _consts[82]))
	Z = aF + e
	*(*int32)(unsafe.Add(a, _consts[82])) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z | 1
	aG = *(*int32)(unsafe.Add(a, _consts[76]))
	if b != aG {
		goto c
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = aa
	*(*int32)(unsafe.Add(a, _consts[76])) = aa
	return
M:
	*(*int32)(unsafe.Add(a, _consts[76])) = b
	aH = 25712068
	aI = *(*int32)(unsafe.Add(a, _consts[77]))
	z = aI + e
	*(*int32)(unsafe.Add(a, _consts[77])) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z | 1
	*(*int32)(unsafe.Add(a, uint32(b+z))) = z
	return
N:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if E != l {
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = E
		*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
		goto b
	}
	aJ = 25712060
	aK = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = aK & base.I32_rotl(int32(-2), int32(uint32(t)>>3))
	goto b
O:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	g = l
	goto e
P:
	af = ad
	ag = d + 20
	goto Q
E:
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[79]))) = g
	if g != 0 {
		goto H
	}
	aM = 25712064
	aN = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, _consts[78])) = aN & base.I32_rotl(int32(-2), aj)
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = g
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = g
	goto J
k:
	I = i & 248
	al = I + 25712100
	am = *(*int32)(unsafe.Add(a, _consts[80]))
	an = int32(1) << (uint(int32(uint32(i)>>3)) % 32)
	if am&an == 0 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[83])))
	J = aP
S:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[83]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	return
R:
	*(*int32)(unsafe.Add(a, _consts[80])) = int32(int64(an) | int64(am))
	J = al
	goto S
l:
	ao = base.I32_clz(int32(uint32(i) >> 8))
	ap = 1
	p = int32(uint32(i)>>(uint(38-ao)%32))&ap | ao<<(uint(ap)%32) ^ 62
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[79]))) = b
	*(*int32)(unsafe.Add(a, _consts[78])) = int32(int64(ar) | int64(aq))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K + 25712364
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	return
o:
	as = 25 - int32(uint32(p)>>1)
	goto p
r:
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	goto c
}
