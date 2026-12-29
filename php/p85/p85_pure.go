//go:build !arm64 && !amd64

package p85

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p84"
	"unsafe"
)

func Fn1705(m *base.Module, l0 int32) {
	a := m.M
	var z, aU, aV, N, aW, aX, n, q, O, l, P, Q, aY, R, aZ, a0 int32
	var S, T, a1, a2, a3, U, V, A, B, W, X, Y, a4, a5, a6, Z int32
	var aa, f, a7, k, a8, ab, a9, ba, C, ac, ad, ae, af, ag, bb, bc int32
	var bd, be, c, g, D, bf, d, bg, bh, o, ah, ai, aj, ak, al, am int32
	var an, bi, bj, bk, E, ao, ap, aq, ar, r, bl, as, s, i, at, bm int32
	var bn, bo, p, au, j, bp, av, aw, F, bq, br, bs, ax, ay, b, az int32
	var G, aA, bt, e, bu, H, aB, aC, aD, t, aE, I, aF, aG, aH, u int32
	var aI, v, aJ, aK, w, J, bv, x, aL, aM, y, K, bw, bx, h, aN int32
	var by, bz, bA, aO, bB, aP, bC, L, aQ, aR, bD, aS int32
	var aT, bE int64
	z = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if aU == z {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if aV == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if N == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	if aW != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if 1 < uint32(aX-7) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	q = n*12 + 14
	if n <= 0 {
		f = q
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if n != 1 {
		goto i
	}
	W = z
	X = q
j:
	Y = O + W*24
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5<<2)+uint32(_consts[1])))
	Z = a4 * a6
	if 4 < Z {
		goto k
	}
	aa = 0
l:
	f = aa + X
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	k = Fn9495(m, a7, 1, N, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = k
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if ab != 0 {
		goto m
	}
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = a9 + f
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ba != 0 {
		goto o
	}
	aT = 34362509641
p:
	*(*int64)(unsafe.Add(a, uint32(k))) = aT
	C = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	ac = int32(uint32(C) >> 8)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ad != 0 {
		goto q
	}
	ae = C
r:
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(ae)
	if ad != 0 {
		goto s
	}
	af = ac
t:
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(af)
	ag = k + 10
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if 0 < bb {
		goto u
	}
	aS = ag
v:
	*(*int32)(unsafe.Add(a, uint32(aS))) = 0
b:
	return
i:
	l = O + 28
	P = z
	Q = q
w:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	R = 2
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l-R))))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<(uint(R)%32))+uint32(_consts[1])))
	S = aY * a0
	if 4 < S {
		goto x
	}
	T = 0
y:
	a1 = *(*int32)(unsafe.Add(a, uint32(l-24)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l-26))))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2<<2)+uint32(_consts[1])))
	U = a1 * a3
	if 4 < U {
		goto z
	}
	V = 0
A:
	A = T + (V + Q)
	B = P + 2
	if n&2147483646 != B {
		l = l + 48
		P = B
		Q = A
		goto w
	}
	if n&1 == 0 {
		f = A
		goto f
	}
	W = B
	X = A
	goto j
x:
	T = S
	goto y
z:
	V = U
	goto A
k:
	aa = Z
	goto l
e:
	return
m:
	base.MemoryCopy(m, k+f, k, ab)
	goto n
o:
	aT = 576460753008086349
	goto p
q:
	ae = ac
	goto r
s:
	af = C
	goto t
u:
	bc = int32(uint32(f) >> 8)
	bd = int32(uint32(f) >> 16)
	be = int32(uint32(f) >> 24)
	c = ag
	g = q
	D = 0
B:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	d = bf + D*24
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	ah = int32(uint32(o) >> 8)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ai != 0 {
		goto C
	}
	aj = o
D:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aj)
	if ai != 0 {
		goto E
	}
	ak = ah
F:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ak)
	if base.B2i32(o != 513)&base.B2i32(o != 273) == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bh<<2)+uint32(_consts[1])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	ao = int32(uint32(E) >> 8)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ap != 0 {
		goto H
	}
	aq = E
I:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(aq)
	if ap != 0 {
		goto J
	}
	ar = ao
K:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ar)
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bl != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
M:
	s = bg * bk
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	at = 4
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn<<2)+uint32(_consts[1])))
	p = bm * bo
	if uint32(p) <= uint32(at) {
		goto N
	}
	au = p
O:
	j = Fn9493(m, au, 1, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto e
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aw == av {
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	switch F - 2 {
	case 0, 5:
		goto g
	default:
	}
	if uint32(p) < 2 {
		goto P
	}
	switch F - 1 {
	case 0, 5:
		goto g
	default:
	}
Q:
	ax = d + 16
	ay = 0
	b = j
	az = base.B2i32(aw == 1)
	G = ay
	aA = ay
R:
	if az&1 == 0 {
		goto S
	}
	e = ax
T:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	switch bu - 3 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	default:
		h = b
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8:
		goto aa
	case 9:
		goto ab
	}
a:
	aN = aA + 1
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(aN) < uint32(by) {
		b = h
		az = 0
		G = G + 8
		aA = aN
		goto R
	}
c:
	if s <= 4 {
		goto ac
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bA != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
ae:
	if s != 0 {
		goto af
	}
ag:
	aP = s + g
ah:
	Fn9443(m, j)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto e
	}
	L = aP
h:
	aQ = c + 12
	aR = D + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if aR < bD {
		c = aQ
		g = L
		D = aR
		goto B
	}
	aS = aQ
	goto v
C:
	aj = ah
	goto D
E:
	ak = o
	goto F
G:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if al != 0 {
		goto ai
	}
	am = 4
aj:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(am)
	if al != 0 {
		goto ak
	}
	an = 0
al:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(an)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bi != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
an:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bj != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	L = g
	goto h
ai:
	am = 0
	goto aj
ak:
	an = 4
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16777216
	goto an
ao:
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(be)
	L = g
	goto h
H:
	aq = ao
	goto I
J:
	ar = E
	goto K
L:
	as = 8
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(as)%32)) ^ base.I32_rotr(r, as)
	goto M
N:
	au = at
	goto O
P:
	switch F - 1 {
	case 0:
		goto ap
	default:
		goto Q
	case 5:
		goto aq
	}
g:
	if p == 0 {
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, j, bq, p)
	goto c
aq:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bs)
	goto c
ap:
	br = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(br)
	goto c
S:
	bt = *(*int32)(unsafe.Add(a, uint32(ax)))
	e = bt + G
	goto T
d:
	h = b + 8
	goto a
ab:
	bE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bE
	goto d
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	h = b + 4
	goto a
Z:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	goto d
W:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	goto d
Y:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	h = b + 4
	goto a
X:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = int32(uint32(I) >> 8)
	if i != 0 {
		goto au
	}
	aG = I
av:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aG)
	if i != 0 {
		goto aw
	}
	aH = aF
ax:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aH)
	h = b + 2
	goto a
V:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if i != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	h = b + 4
	goto a
U:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = int32(uint32(H) >> 8)
	if i != 0 {
		goto az
	}
	aC = H
aA:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
	if i != 0 {
		goto aB
	}
	aD = aB
aC:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aD)
	h = b + 2
	goto a
az:
	aC = aB
	goto aA
aB:
	aD = H
	goto aC
ay:
	aE = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((t^base.I32_rotr(t, int32(16)))&-16711936)>>(uint(aE)%32)) ^ base.I32_rotr(t, aE)
	h = b + 4
	goto a
au:
	aG = aF
	goto av
aw:
	aH = I
	goto ax
at:
	aI = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((u^base.I32_rotr(u, int32(16)))&-16711936)>>(uint(aI)%32)) ^ base.I32_rotr(u, aI)
	h = b + 4
	goto a
as:
	aJ = 16
	aK = -16711936
	w = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((v^base.I32_rotr(v, aJ))&aK)>>(uint(w)%32)) ^ base.I32_rotr(v, w)
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32((J^base.I32_rotr(J, aJ))&aK)>>(uint(w)%32)) ^ base.I32_rotr(J, w)
	goto d
ar:
	aL = 16
	aM = -16711936
	y = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((x^base.I32_rotr(x, aL))&aM)>>(uint(y)%32)) ^ base.I32_rotr(x, y)
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32((K^base.I32_rotr(K, aL))&aM)>>(uint(y)%32)) ^ base.I32_rotr(K, y)
	goto d
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bz
	aP = g
	goto ah
ad:
	aO = 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(aO)%32)) ^ base.I32_rotr(g, aO)
	goto ae
af:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	base.MemoryCopy(m, bB+g, j, s)
	goto ag
}
func Fn3666(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, aQ, b, ad, aR, H, aS, aT, ae, af, aU, I, ag, ah, aV, aW int32
	var J, ai, aj, ak, aX, z, A, B, C, aY, aZ, D, q, a0, r, a1 int32
	var K, E, L, a2, N, al, s, a3, a4, a5, am, an, t, O, n, a6 int32
	var a7, a8, a9, ao, ap, F, d, j, k, ba, aq, e, u, l, ar, as int32
	var P, Q, R, at, S, au, av, aw, v, bb, T, bc, bd, ax, ay, be int32
	var az, aA, aB, U, aC, aD, bf, c, G, h, aE, V, W, bg, aF, aG int32
	var aH, w, bh, X, bi, bj, aI, aJ, bk, aK, g, f, Y, aL, x, bl int32
	var Z, aM, aa, ab, o, p, bm, bn, aN, bo, bp, bq, i, ac, aO, br int32
	var bs, bt, aP, bu int32
	var bv int64
	y = 0
	aQ = m.G0
	b = aQ - 1072
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ad&-2 != 2 {
		goto o
	}
	H = l0 + 48
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aS == 6 {
		goto p
	}
	ae = 1
	af = Fn9547(m, H, ae)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if af != 0 {
		I = af
		goto h
	}
	z = H
	A = 9
	B = ae
	C = 4
e:
	Fn9530(m, A, B, 0, C, z)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
f:
	m.G0 = b + 1072
	return
d:
	q = Fn3621(m, D, 3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if q == 0 {
		goto f
	}
	r = Fn3665(m, aW, b+4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	if r == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I + 16
	E = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bv = *(*int64)(unsafe.Add(a, _consts[2]))
	L = Fn9490(m, E+17)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(bv, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = L + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + E
	if E != 0 {
		goto q
	}
	i = L
	ac = N
r:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac - i - 16
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aO)
	if q != 22731904 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if br == 4 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bs | 512
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bt&64 != 0 {
		goto s
	}
	aP = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aP
	Fn9443(m, r)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	goto f
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	D = aZ
	goto d
o:
	Fn9529(m, 2, 3)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		z = y
		A = 1
		B = y
		C = 0
		goto e
	}
b:
	return
h:
	ag = l0 - -64
	ah = 9
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aV != 7 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ad == 2 {
		D = y
		goto d
	}
	J = l0 + 80
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ai == 6 {
		goto u
	}
	if ai == 1 {
		D = y
		goto d
	}
	aj = 3
	ak = Fn9547(m, J, aj)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if ak != 0 {
		D = ak
		goto d
	}
	z = J
	A = ah
	B = aj
	C = 5
	goto e
p:
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aT
	goto h
v:
	z = ag
	A = ah
	B = 2
	C = 6
	goto e
q:
	al = r + K<<2
	s = 0
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+32))
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+40, b+36, b+560+s<<2, 127-s, b+44)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	am = a4 + s
	an = am << 2
	t = an + (b + 560)
	*(*int32)(unsafe.Add(a, uint32(t))) = 38
	if s != 0 {
		goto x
	}
	O = -4
y:
	n = O + 4
	a6 = *(*int32)(unsafe.Add(a, uint32(O+b+564)))
	if a6 != 38 {
		O = n
		goto y
	}
	if an == n {
		goto z
	}
	if n != 0 {
		goto A
	}
B:
	ao = n
	ap = b + 560 + n
C:
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d = ap
	j = ao
D:
	k = b + 48 + j
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ba == 35 {
		goto E
	}
	ay = d + 4
	if ay != t {
		goto j
	}
	if F == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 38
	o = 1
	p = j
c:
	bm = *(*int32)(unsafe.Add(a, uint32(q)+36))
	m.T0[bm].(func(*base.Module, int32, int32, int32, int32))(m, b+48, p>>2, b+8, base.B2i32(F == 0))
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	aN = o
F:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bo != 0 {
		s = aN
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = bq
	ac = bp
	goto r
x:
	ao = 0
	ap = b + 560
	goto C
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+36))
	m.T0[a8].(func(*base.Module, int32, int32, int32, int32))(m, b+560, am, b+8, base.B2i32(a7 == 0))
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	aN = 0
	goto F
A:
	base.MemoryCopy(m, b+48, b+560, n)
	goto B
G:
	o = 0
	p = ab
	goto c
a:
	Y = -4
H:
	aL = 4
	x = Y + aL
	bl = *(*int32)(unsafe.Add(a, uint32(Y+f+aL)))
	if bl != 38 {
		Y = x
		goto H
	}
	Z = g + j
	aM = f + x
	if uint32(aM) <= uint32(f) {
		goto I
	}
	if x != 0 {
		goto J
	}
K:
	aa = aM
	ab = Z + x
L:
	if uint32(aa) < uint32(t) {
		d = aa
		j = ab
		goto D
	}
	goto G
M:
	aB = 8
	if uint32(aq-48) <= 9 {
		goto N
	}
	c = aB
O:
	G = c >> 2
	h = c + d
	if h != t {
		goto g
	}
	if F == 0 {
		goto g
	}
	if 13 <= G {
		goto g
	}
	if c == 0 {
		o = G
		p = j
		goto c
	}
	base.MemoryCopy(m, b+560, d, c)
	o = G
	p = j
	goto c
P:
	if e == 0 {
		g = e
		f = l
		goto a
	}
	base.MemoryCopy(m, k, d, e)
	g = e
	f = l
	goto a
k:
	g = 4
	f = aA
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if be == 59 {
		goto R
	}
	az = 0
S:
	aA = d + az + e
	goto k
E:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq != 120 {
		goto M
	}
	e = 12
	u = 3
T:
	l = e + d
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(ar-48) < 10 {
		goto l
	}
	switch ar - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto l
	default:
	}
	if l != t {
		goto m
	}
	if F == 0 {
		goto m
	}
	if uint32(e) < 48 {
		goto U
	}
m:
	if uint32(u-12) < 4294967288 {
		goto P
	}
	as = 0
	if 13 <= uint32(e) {
		goto V
	}
	aw = as
W:
	if K != 0 {
		goto X
	}
Y:
	if e == 0 {
		g = e
		f = l
		goto a
	}
	base.MemoryCopy(m, k, d, e)
	g = e
	f = l
	goto a
l:
	e = e + 4
	u = u + 1
	goto T
U:
	if e == 0 {
		o = u
		p = j
		goto c
	}
	base.MemoryCopy(m, b+560, d, e)
	o = u
	p = j
	goto c
V:
	P = d + 12
	Q = as
Z:
	R = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(R) <= 57 {
		S = Q<<4 - 48
		goto n
	}
	at = Q << 4
	if 97 <= uint32(R) {
		S = at - 87
		goto n
	}
	S = at - 55
n:
	au = S + R
	av = P + 4
	if uint32(av) < uint32(l) {
		P = av
		Q = au
		goto Z
	}
	aw = au
	goto W
X:
	v = r
aa:
	bb = *(*int32)(unsafe.Add(a, uint32(v+8)))
	T = aw - bb
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bc) <= uint32(T) {
		goto ab
	}
ac:
	ax = v + 16
	if uint32(ax) < uint32(al) {
		v = ax
		goto aa
	}
	goto Y
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if uint32(T) <= uint32(bd) {
		goto Q
	}
	goto ac
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = 38
	aA = ay
	goto k
R:
	az = 4
	goto S
N:
	U = aB
ad:
	aC = 4
	aD = U + aC
	bf = *(*int32)(unsafe.Add(a, uint32(U+d+aC)))
	if uint32(bf-48) < 10 {
		U = aD
		goto ad
	}
	c = aD
	goto O
g:
	if 4294967286 <= uint32(G-13) {
		goto ae
	}
	if c == 0 {
		g = c
		f = h
		goto a
	}
	base.MemoryCopy(m, k, d, c)
	g = c
	f = h
	goto a
ae:
	aE = 0
	if 9 <= c {
		goto af
	}
	aH = aE
ag:
	if K != 0 {
		goto ah
	}
ai:
	if c == 0 {
		g = c
		f = h
		goto a
	}
	base.MemoryCopy(m, k, d, c)
	g = c
	f = h
	goto a
af:
	V = d + 8
	W = aE
aj:
	if 429496730 <= uint32(W) {
		goto ak
	}
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	aF = bg + W*10 - 48
	aG = V + 4
	if uint32(aG) < uint32(h) {
		V = aG
		W = aF
		goto aj
	}
	aH = aF
	goto ag
ak:
	if c == 0 {
		g = c
		f = h
		goto a
	}
	base.MemoryCopy(m, k, d, c)
	g = c
	f = h
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	aJ = 4
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if bk == 59 {
		goto am
	}
	aK = 0
an:
	g = aJ
	f = h + aK
	goto a
ah:
	w = r
ao:
	bh = *(*int32)(unsafe.Add(a, uint32(w+8)))
	X = aH - bh
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(bi) <= uint32(X) {
		goto ap
	}
aq:
	aI = w + 16
	if uint32(aI) < uint32(al) {
		w = aI
		goto ao
	}
	goto ai
ap:
	bj = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if uint32(X) <= uint32(bj) {
		goto al
	}
	goto aq
am:
	aK = aJ
	goto an
I:
	aa = f
	ab = Z
	goto L
J:
	base.MemoryCopy(m, b+48+Z, f, x)
	goto K
s:
	aP = 6
	goto t
}
func Fn3896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Q = Fn9507(m, al, am, aq, 17)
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
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(K))%64)))&L)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(s+3))) = uint8(ce)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(z-18))%64)))&L)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(s+2))) = uint8(cf)
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(z-12))%64)))&L)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(s+1))) = uint8(cg)
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(z-6))%64)))&L)+uint32(_consts[3]))))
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
	T = Fn9507(m, aE, aF, aJ, 17)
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
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(h<<(uint(6-aN)%32)&63)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(b3)
	F = E + 1
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	aO = 255
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = r&aO<<(uint(aP)%32) | h&aO<<4 | aP
	Fn3937(m, b, 2918, l2)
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
	U = Fn9507(m, aQ, aR, aV, 17)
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
	W = Fn9507(m, a1, a2, a7, 17)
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
	X = Fn9507(m, bc, bd, bi, 17)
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
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(base.I64_extend_i32_u(Z))%64)))&63)+uint32(_consts[3]))))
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
	Fn3937(m, b, 2918, l2)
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
	ae = Fn9507(m, bA, bB, bF, 17)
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
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ai<<(uint(6-bO)%32)&63)+uint32(_consts[3]))))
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
	aj = Fn9507(m, bP, P, bT, 17)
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
func Fn4684(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn9530(m, 3, 1, bX+16, 0, R)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	return
v:
	aP = 3
	Fn9529(m, aP, aP)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Q = 0
	Fn9530(m, 1, Q, Q, Q, Q)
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
	aW = Fn9547(m, ap, 2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if aW != 0 {
		aq = aW
		goto h
	}
	Fn9530(m, 9, 2, 0, 4, ap)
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
	bV = *(*int32)(unsafe.Add(a, _consts[4]))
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
	Fn9530(m, 9, 1, 0, 18, R)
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
	aX = Fn9547(m, ar, 3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if aX != 0 {
		as = aX
		goto i
	}
	Fn9530(m, 9, 3, 0, 4, ar)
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
	dy = Fn28022(m, O)
	a = m.M
	aI = Fn27196(m, d, O, dy)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Fn28045(m, O)
	a = m.M
	if aI == 0 {
		P = b
		goto j
	}
	dA = Fn28022(m, V)
	a = m.M
	aJ = Fn27198(m, d, V, dA)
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
	Fn28045(m, aI)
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
	Fn27143(m, P)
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
	Fn9543(m, 2)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	return
H:
	Fn9543(m, 3)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	return
I:
	aY = 0
	Fn11878(m, aY, 8916859, aY)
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
	f = Fn27164(m, d, 8645587)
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
	Fn27143(m, f)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn27228(m, d, 9017087, 0)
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
	if a0 != 24332176 {
		goto Z
	}
	a2 = 256
	au = Fn28044(m, a2)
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
	*(*int32)(unsafe.Add(a, uint32(w))) = 24332176
	a3 = 0
	goto ab
S:
	a4 = 7
	goto T
U:
	Fn27143(m, f)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	k = b
	goto b
ac:
	a7 = 0
	g = Fn27188(m, f, a7, a7)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = Fn28022(m, g)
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
	Fn27143(m, f)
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
	cw = Fn28015(m, l, 8771463)
	a = m.M
	if cw != 0 {
		aa = l
		goto al
	}
ak:
	aa = 9176333
al:
	cx = Fn28015(m, aa, 9172979)
	a = m.M
	if cx == 0 {
		goto am
	}
	dq = Fn28015(m, aa, 9176333)
	a = m.M
	if dq == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aa
	Fn27228(m, d, 9280088, c+32)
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
	Fn27143(m, f)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn27228(m, d, 8751634, 0)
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
	cz = Fn27301(m, at, j+28)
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
	cC = Fn27372(m, j, 16)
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
	cG = Fn27304(m, br, 3, 32, j, 16, bq, e+80, i)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG < 0 {
		q = b
		goto c
	}
	cI = Fn27306(m, e+80, 3, 32, e+48, i)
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
	cK = Fn27305(m, bs, 3, 32, bs, i)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if cK < 0 {
		q = b
		goto c
	}
	cM = Fn27307(m, e+80, 3, 32, e+16, i)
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
	y = Fn28044(m, D+E+F+28)
	a = m.M
	if y == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	cR = Fn27382(m, y, 9159443, e)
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
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(G&aD)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+3)) = uint8(cU)
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>18))+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cV)
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>6)&aD)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(cW)
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(G)>>12)&aD)+uint32(_consts[5]))))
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
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(I&aF)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+3)) = uint8(c4)
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>18))+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>6)&aF)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(c6)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I)>>12)&aF)+uint32(_consts[5]))))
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
	de = int32(*(*uint8)(unsafe.Add(a, uint32(K&aH)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(de)
	df = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>18))+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(df)
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>6)&aH)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>12)&aH)+uint32(_consts[5]))))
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
	Fn28045(m, dn)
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
	Fn27228(m, d, 8575452, c)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 8397351
	N = 0
	goto t
at:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8473167
	cE = *(*int32)(unsafe.Add(a, uint32(j)+28))
	Fn28045(m, cE)
	a = m.M
	N = 0
	goto t
au:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8397351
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
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>18))+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cY)
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>12)&63)+uint32(_consts[5]))))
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
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>6)&63)+uint32(_consts[5]))))
	bv = c0
	goto aN
aK:
	base.MemoryFill(m, z, int32(0), D)
	goto aL
az:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8473235
	Fn28045(m, y)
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
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>18))+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(c8)
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>12)&63)+uint32(_consts[5]))))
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
	da = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>6)&63)+uint32(_consts[5]))))
	bz = da
	goto aR
aO:
	base.MemoryFill(m, A, int32(0), E)
	goto aP
aE:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8409437
	Fn28045(m, y)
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
	di = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>18))+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(di)
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>12)&63)+uint32(_consts[5]))))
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
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L)>>6)&63)+uint32(_consts[5]))))
	bD = dk
	goto aV
aS:
	base.MemoryFill(m, B, int32(0), F)
	goto aT
aJ:
	*(*int32)(unsafe.Add(a, uint32(i))) = 8407997
	Fn28045(m, y)
	a = m.M
	q = b
	goto c
an:
	ak = Fn28044(m, 36)
	a = m.M
	if ak != 0 {
		goto aW
	}
	Fn27228(m, d, 8397351, 0)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	k = b
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	dr = Fn28022(m, V)
	a = m.M
	ds = Fn27299(m, at, V, dr, ak, c+44)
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
	Fn27228(m, d, 8575452, c+16)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn28045(m, ak)
	a = m.M
	k = b
	goto b
aX:
	k = ak
	goto b
L:
	al = h + 20
	bE = 256
	aK = Fn28044(m, bE)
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
	dE = *(*int32)(unsafe.Add(a, _consts[6]))
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if bG != 24332176 {
		goto a0
	}
	bI = 256
	aM = Fn28044(m, bI)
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
	*(*int32)(unsafe.Add(a, _consts[6])) = dE
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = h
	dH = Fn27258(m, r, 8569616, h)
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
	dK = Fn27164(m, d, dJ)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aO = h + 20
	bK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if bK != 24332176 {
		goto a5
	}
a6:
	*(*int64)(unsafe.Add(a, uint32(aO)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = 24332176
	Fn28045(m, aJ)
	a = m.M
	bL = dK
	goto M
aY:
	*(*int32)(unsafe.Add(a, uint32(al))) = 24332176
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
	*(*int32)(unsafe.Add(a, uint32(r))) = 24332176
	aN = 0
	goto a2
a5:
	Fn28045(m, bK)
	a = m.M
	goto a6
N:
	bM = 7
	goto O
P:
	bN = 3
	goto Q
}
func Fn5062(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, cG, e, cH, cI, c, cJ, cK, cL, cM, cN, cO, cP, f, aV, u int32
	var aW, cQ, v, cR, cS, aX, aY, cT, b, g, cU, aZ, E, F, G, H int32
	var cV, a0, a1, a2, a3, I, J, a4, cW, a5, cX, a6, K, a7, L, cY int32
	var N, a8, a9, O, P, ba, cZ, bb, c0, bc, Q, bd, R, c1, S, be int32
	var bf, T, U, bg, c2, bh, c3, bi, V, bj, W, c4, X, bk, bl, bm int32
	var Y, Z, bn, c5, bo, c6, bp, aa, bq, ab, br, bs, bt, ac, ad, bu int32
	var c7, bv, c8, bw, ae, bx, af, c9, w, by, bz, ag, ah, bA, da, bB int32
	var db, bC, ai, bD, aj, dc, ak, bE, bF, al, am, bG, dd, bH, de, bI int32
	var an, bJ, ao, df, ap, bK, bL, aq, ar, bM, dg, bN, dh, bO, as, bP int32
	var at, bQ, di, bR, x, bS, au, av, bT, dj, bU, dk, bV, aw, bW, ax int32
	var bX, dl, bY, bZ, ay, az, b0, dm, b1, dn, b2, aA, b3, aB, b4, do int32
	var dp, q, b5, b6, aC, aD, b7, dq, b8, dr, b9, aE, ca, aF, cb, ds int32
	var dt, cc, cd, ce, aG, aH, cf, du, cg, dv, ch, aI, ci, aJ, dw, aK int32
	var dx, cj, ck, aL, k, aM, l, aN, dy, dz, aO, cl, cm, cn, y, z int32
	var dA, dB, dC, dD, d, dE, dF, co, r, cp, dG, s, dH, dI, dJ, dK int32
	var i, dL, cq, dM, cr, dN, cs, dO, dP, j, n, A, dQ, ct, dR, cu int32
	var dS, dT, dU, aP, cv, dV, dW, dX, dY, cw, dZ, d0, d1, B, d2, cx int32
	var cy, aQ, o, aR, t, cz, aS, cA, cB, C, D, cC, cD, d3, d4, d5 int32
	var aT, d6, d7, p, d8, d9, cE, ea, aU, eb, cF, ec int32
	_, _ = cK, d0
	h = 0
	cG = m.G0
	e = cG - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if cH == 8 {
		goto C
	}
D:
	cJ = *(*int32)(unsafe.Add(a, _consts[7]))
	cK = Fn9987(m, cJ, 8413250, 0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = e + 16
	return
F:
	cP = m.G0
	f = cP - 32
	m.G0 = f
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == aV {
		goto G
	}
	v = l0 + 48
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cR == 6 {
		goto H
	}
	aX = 1
	aY = Fn9547(m, v, aX)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if aY != 0 {
		b = aY
		goto j
	}
	E = 9
	F = v
	G = 4
	H = aX
k:
	Fn9530(m, E, H, 0, G, F)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	j = -1
d:
	m.G0 = f + 32
	if j == -1 {
		goto I
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if dQ&2 != 0 {
		goto J
	}
	dV = Fn5451(m, c, A, n)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if 0 <= dV {
		goto l
	}
	Fn9443(m, A)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
K:
	cM = Fn5550(m, c)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if 0 <= cM {
		goto F
	}
	Fn5017(m, c)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto E
C:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(cI-8)))
	if c != 0 {
		goto K
	}
	goto D
a:
	return
L:
	a0 = l0 - -64
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a1 == 3 {
		goto M
	}
	N = a1
N:
	if N == 4 {
		goto O
	}
	S = N
P:
	if S == 5 {
		goto Q
	}
	X = S
R:
	if X != 4 {
		w = X
		goto m
	}
	bk = -559038242
	bl = b + 16
	bm = 9126529
	if bl == bm {
		goto S
	}
	Y = bl
	Z = bm
	bn = 4
T:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[8]))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c6)+uint32(_consts[8]))))
	if bo == bp {
		goto U
	}
	ab = bo - bp
n:
	if ab == 0 {
		d = bk
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if br != 4 {
		w = br
		goto m
	}
	bs = b + 16
	bt = 9104314
	if bs == bt {
		goto V
	}
	ac = bs
	ad = bt
	bu = 4
W:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[8]))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+uint32(_consts[8]))))
	if bv == bw {
		goto X
	}
	af = bv - bw
o:
	if af == 0 {
		d = bk
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = c9
m:
	if w == 7 {
		goto Y
	}
	ak = w
Z:
	if ak == 6 {
		goto aa
	}
	ap = ak
ab:
	if ap != 7 {
		q = ap
		goto f
	}
	bK = b + 16
	bL = 9060521
	if bK == bL {
		goto ac
	}
	aq = bK
	ar = bL
	bM = 7
ad:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+uint32(_consts[8]))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[8]))))
	if bN == bO {
		goto ae
	}
	at = bN - bO
p:
	if at == 0 {
		goto af
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bR != 7 {
		q = bR
		goto f
	}
	x = b + 16
	bS = 9060537
	if x == bS {
		goto ag
	}
	au = x
	av = bS
	bT = 7
ah:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+uint32(_consts[8]))))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+uint32(_consts[8]))))
	if bU == bV {
		goto ai
	}
	ax = bU - bV
q:
	if ax == 0 {
		goto aj
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bY != 7 {
		q = bY
		goto f
	}
	bZ = 9060529
	if x == bZ {
		goto ak
	}
	ay = x
	az = bZ
	b0 = 7
al:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+uint32(_consts[8]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+uint32(_consts[8]))))
	if b1 == b2 {
		goto am
	}
	aB = b1 - b2
r:
	if aB == 0 {
		goto an
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = dp
f:
	if q == 6 {
		goto ao
	}
	cc = q
ap:
	if cc != 3 {
		goto s
	}
	cd = b + 16
	ce = 9095341
	if cd == ce {
		goto aq
	}
	aG = cd
	aH = ce
	cf = 3
ar:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[8]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[8]))))
	if cg == ch {
		goto as
	}
	aJ = cg - ch
t:
	if aJ != 0 {
		goto s
	}
	if g <= 0 {
		goto e
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if dw != 6 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(a0)))
	dx = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if dx != 5 {
		goto e
	}
	cj = 9029223
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(aK+16))))
	if ck != 0 {
		goto at
	}
	cn = cj
au:
	y = cn
	z = 0
g:
	dA = Fn27873(m, z)
	a = m.M
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	dC = Fn27873(m, dB)
	a = m.M
	if dA-dC != 0 {
		goto e
	}
	d = -559038242
b:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	Fn5445(m, f+16, u, 9084242, 3)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	Fn5484(m, f+16, b)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if 0 < g {
		goto av
	}
aw:
	dO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(e))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = dP
	j = 0
	goto d
G:
	aW = 1
	Fn9529(m, aW, -1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	E = aW
	F = h
	G = h
	H = h
	goto k
j:
	g = u - 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if cU&8 == 0 {
		goto L
	}
	if g != 0 {
		goto ax
	}
	aZ = 1
ay:
	E = 10
	F = v
	G = h
	H = aZ
	goto k
H:
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	b = cS
	goto j
ax:
	aZ = u
	goto ay
M:
	a2 = b + 16
	a3 = 9031340
	if a2 == a3 {
		goto az
	}
	I = a2
	J = a3
	a4 = 3
aA:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+uint32(_consts[8]))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+uint32(_consts[8]))))
	if a5 == a6 {
		goto aB
	}
	L = a5 - a6
u:
	if L == 0 {
		d = h
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = cY
	goto N
az:
	L = 0
	goto u
aC:
	L = 0
	goto u
aB:
	K = 1
	a7 = a4 - K
	if a7 != 0 {
		I = I + K
		J = J + K
		a4 = a7
		goto aA
	}
	goto aC
O:
	a8 = b + 16
	a9 = 9021096
	if a8 == a9 {
		goto aD
	}
	O = a8
	P = a9
	ba = 4
aE:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[8]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+uint32(_consts[8]))))
	if bb == bc {
		goto aF
	}
	R = bb - bc
v:
	if R == 0 {
		d = h
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = c1
	goto P
aD:
	R = 0
	goto v
aG:
	R = 0
	goto v
aF:
	Q = 1
	bd = ba - Q
	if bd != 0 {
		O = O + Q
		P = P + Q
		ba = bd
		goto aE
	}
	goto aG
Q:
	be = b + 16
	bf = 9041822
	if be == bf {
		goto aH
	}
	T = be
	U = bf
	bg = 5
aI:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[8]))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+uint32(_consts[8]))))
	if bh == bi {
		goto aJ
	}
	W = bh - bi
w:
	if W == 0 {
		d = h
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = c4
	goto R
aH:
	W = 0
	goto w
aK:
	W = 0
	goto w
aJ:
	V = 1
	bj = bg - V
	if bj != 0 {
		T = T + V
		U = U + V
		bg = bj
		goto aI
	}
	goto aK
S:
	ab = 0
	goto n
aL:
	ab = 0
	goto n
U:
	aa = 1
	bq = bn - aa
	if bq != 0 {
		Y = Y + aa
		Z = Z + aa
		bn = bq
		goto T
	}
	goto aL
V:
	af = 0
	goto o
aM:
	af = 0
	goto o
X:
	ae = 1
	bx = bu - ae
	if bx != 0 {
		ac = ac + ae
		ad = ad + ae
		bu = bx
		goto W
	}
	goto aM
Y:
	by = b + 16
	bz = 9040683
	if by == bz {
		goto aN
	}
	ag = by
	ah = bz
	bA = 7
aO:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[8]))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[8]))))
	if bB == bC {
		goto aP
	}
	aj = bB - bC
x:
	if aj == 0 {
		goto aQ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ak = dc
	goto Z
aN:
	aj = 0
	goto x
aR:
	aj = 0
	goto x
aP:
	ai = 1
	bD = bA - ai
	if bD != 0 {
		ag = ag + ai
		ah = ah + ai
		bA = bD
		goto aO
	}
	goto aR
aQ:
	d = -559038241
	goto b
aa:
	bE = b + 16
	bF = 9089868
	if bE == bF {
		goto aS
	}
	al = bE
	am = bF
	bG = 6
aT:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[8]))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(de)+uint32(_consts[8]))))
	if bH == bI {
		goto aU
	}
	ao = bH - bI
y:
	if ao == 0 {
		goto aV
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = df
	goto ab
aS:
	ao = 0
	goto y
aW:
	ao = 0
	goto y
aU:
	an = 1
	bJ = bG - an
	if bJ != 0 {
		al = al + an
		am = am + an
		bG = bJ
		goto aT
	}
	goto aW
aV:
	d = -559038241
	goto b
ac:
	at = 0
	goto p
aX:
	at = 0
	goto p
ae:
	as = 1
	bP = bM - as
	if bP != 0 {
		aq = aq + as
		ar = ar + as
		bM = bP
		goto ad
	}
	goto aX
af:
	if 0 < g {
		goto aY
	}
	bQ = 0
	Fn8929(m, bQ, 2, 8464196, bQ)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	j = -1
	goto d
aY:
	d = -559038242
	goto b
ag:
	ax = 0
	goto q
aZ:
	ax = 0
	goto q
ai:
	aw = 1
	bW = bT - aw
	if bW != 0 {
		au = au + aw
		av = av + aw
		bT = bW
		goto ah
	}
	goto aZ
aj:
	if 0 < g {
		goto a0
	}
	bX = 0
	Fn8929(m, bX, 2, 8464282, bX)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	j = -1
	goto d
a0:
	d = -559038240
	goto b
ak:
	aB = 0
	goto r
a1:
	aB = 0
	goto r
am:
	aA = 1
	b3 = b0 - aA
	if b3 != 0 {
		ay = ay + aA
		az = az + aA
		b0 = b3
		goto al
	}
	goto a1
an:
	if 0 < g {
		goto a2
	}
	b4 = 0
	Fn8929(m, b4, 2, 8464239, b4)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	j = -1
	goto d
a2:
	d = -559038239
	goto b
e:
	d = -559038238
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = b + 16
	Fn8929(m, 0, 2, 9264532, f)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	j = -1
	goto d
ao:
	b5 = b + 16
	b6 = 9069685
	if b5 == b6 {
		goto a3
	}
	aC = b5
	aD = b6
	b7 = 6
a4:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+uint32(_consts[8]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(dr)+uint32(_consts[8]))))
	if b8 == b9 {
		goto a5
	}
	aF = b8 - b9
z:
	if aF == 0 {
		goto a6
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cc = dt
	goto ap
a3:
	aF = 0
	goto z
a7:
	aF = 0
	goto z
a5:
	aE = 1
	ca = b7 - aE
	if ca != 0 {
		aC = aC + aE
		aD = aD + aE
		b7 = ca
		goto a4
	}
	goto a7
a6:
	if 1 < g {
		goto a8
	}
	cb = 0
	Fn8929(m, cb, 2, 8503749, cb)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	j = -1
	goto d
a8:
	d = -559038242
	goto b
aq:
	aJ = 0
	goto t
a9:
	aJ = 0
	goto t
as:
	aI = 1
	ci = cf - aI
	if ci != 0 {
		aG = aG + aI
		aH = aH + aI
		cf = ci
		goto ar
	}
	goto a9
at:
	aL = aK + 17
	k = cj
	aM = 4
	l = ck
ba:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aN == 0 {
		y = k
		z = l
		goto g
	}
	if aM == 0 {
		y = k
		z = l
		goto g
	}
	if l != aN {
		goto bb
	}
bc:
	aO = 1
	cl = k + aO
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if cm != 0 {
		aL = aL + aO
		k = cl
		aM = aM - aO
		l = cm
		goto ba
	}
	cn = cl
	goto au
bb:
	dy = Fn27873(m, l)
	a = m.M
	dz = Fn27873(m, aN)
	a = m.M
	if dy != dz {
		y = k
		z = l
		goto g
	}
	goto bc
av:
	if g != 0 {
		goto bd
	}
	co = 0
be:
	r = co
	cp = g
bf:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if dG == 6 {
		goto bg
	}
	dJ = Fn11655(m, r)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	i = dJ
A:
	Fn5484(m, f+16, i)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if cq&64 != 0 {
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, uint32(i)))
	cr = dM - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto h
	}
	if cq&128 != 0 {
		goto bh
	}
	Fn9443(m, i)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
h:
	cs = cp - 1
	if cs != 0 {
		r = r + 16
		cp = cs
		goto bf
	}
	goto aw
bd:
	co = a0
	goto be
bg:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if dH&64 != 0 {
		i = s
		goto A
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = dI + 1
	i = s
	goto A
bh:
	Fn28045(m, i)
	a = m.M
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
l:
	Fn9443(m, A)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if cw == 0 {
		goto bi
	}
	if cw&2 != 0 {
		goto B
	}
	B = Fn5463(m, c, e+12)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	if B != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
J:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if ct != 0 {
		goto bl
	}
bm:
	Fn11750(m, c+136, n)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+140))
	aP = dU
	cv = dT
bn:
	if n != 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n + aP
	goto l
bl:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+144))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(n) < uint32(dR-cu) {
		aP = cu
		cv = ct
		goto bn
	}
	goto bm
bo:
	base.MemoryCopy(m, aP+cv, A, n)
	goto bp
bi:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d0 = Fn5540(m, l0, l1, c, 0, dZ)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto c
B:
	d5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = Fn5554(m, c)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(aT))) = 3836
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(aT)+4)) = uint8(d7)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if d8 != 10 {
		goto bq
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eb
	*(*int32)(unsafe.Add(a, uint32(l1))) = aU
	if cF&65280 == 0 {
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ec + 1
	goto c
bj:
	cx = 9123169
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cy == 0 {
		goto br
	}
	aQ = B + 1
	o = cx
	aR = 6
	t = cy
bs:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if t != cz {
		C = o
		D = t
		goto i
	}
	if cz == 0 {
		C = o
		D = t
		goto i
	}
	if aR == 0 {
		C = o
		D = t
		goto i
	}
	aS = 1
	cA = o + aS
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cB != 0 {
		aQ = aQ + aS
		o = cA
		aR = aR - aS
		t = cB
		goto bs
	}
	C = cA
	D = 0
i:
	cC = C
	cD = D
bt:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	Fn9443(m, B)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if cD-d3 == 0 {
		goto B
	}
	goto bk
br:
	cC = cx
	cD = 0
	goto bt
bq:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	if cE&65280 == 0 {
		goto c
	}
	ea = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ea + 1
	goto c
}
func Fn5266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, V, b, W, p, x, y, X, Y, Z, aa, z, ab, ac, c, ad int32
	var ae, af, ag, ah, ai, aj, A, ak, al, am, B, an, ao, ap, aq, q int32
	var ar, as, at, C, D, au, av, E, aw, F, ax, ay, az, aA, r, s int32
	var t, k, aB, u, G, H, I, J, K, L, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, g, l, aN, N, aO, O, aP, aQ, aR, v, P int32
	var aS, aT, aU, aV, aW, d, aX, aY, Q, aZ, n, a0, a1, h, i, R int32
	var a2, S, a3, j, a4, T, a5, o, a6, a7, a8, a9, w, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, U, bj, bk, e, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA int64
	_ = ae
	f = 0
	V = m.G0
	b = V - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if W == 8 {
		goto k
	}
	p = f
l:
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 108
	Z = Fn9566(m, y, p, 9291191, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = b + 128
	return
k:
	p = l0 + 16
	goto l
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if ab == 8 {
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	ae = Fn9987(m, ad, 8413250, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b+60))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 108
	X = Fn9566(m, y, p, 8719998, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
a:
	return
q:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if aj != 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bw = Fn5570(m, al, b+79)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	B = 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+79)))
	if an == B {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ao != 0 {
		goto t
	}
	q = B
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if ar&2 != 0 {
		goto v
	}
	C = 1
w:
	D = c + 136
x:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if au == 7 {
		goto y
	}
z:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if uint32(l2) <= 2 {
		goto A
	}
	u = 9076921
B:
	G = 0
	if G < s {
		goto C
	}
	H = G
D:
	if t <= 0 {
		goto E
	}
	I = 2
F:
	J = 0
	if J < r {
		goto G
	}
	K = J
H:
	if k != 0 {
		goto I
	}
	L = 0
J:
	aC = Fn28022(m, u)
	a = m.M
	Fn5445(m, b+112, H+I+K+L, u, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if t != 0 {
		goto K
	}
L:
	Fn5482(m, b+112, bx)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if r != 0 {
		goto M
	}
N:
	if s != 0 {
		goto O
	}
P:
	if k != 0 {
		goto Q
	}
R:
	g = *(*int32)(unsafe.Add(a, uint32(b)+116))
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if aN&2 != 0 {
		goto S
	}
	aS = Fn5451(m, c, l, g)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if 0 <= aS {
		goto f
	}
	Fn9443(m, l)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
T:
	ag = Fn5550(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 0 <= ag {
		goto q
	}
	Fn5017(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto p
n:
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	c = *(*int32)(unsafe.Add(a, uint32(ac-8)))
	if c != 0 {
		goto T
	}
	goto o
r:
	A = 0
	Fn8929(m, A, 1, 9289942, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
t:
	ap = Fn5478(m, c, b+96, b+92)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = base.B2i32(ap == 0)
	goto u
v:
	as = Fn5478(m, c, b+100, b+88)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	C = base.B2i32(as == 0)
	goto w
U:
	if C == 0 {
		goto V
	}
W:
	if q == 0 {
		goto X
	}
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Fn5569(m, bu, bA)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto c
y:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if av == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(E)))
	F = aw - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11804(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto z
A:
	aB = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[10])))
	u = aB
	goto B
C:
	H = 2
	goto D
E:
	I = 1
	goto F
G:
	K = 2
	goto H
I:
	L = 2
	goto J
K:
	Fn5446(m, b+112, aA, t)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto L
M:
	Fn5446(m, b+112, 9024139, 5)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn5481(m, b+112, r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto N
O:
	Fn5446(m, b+112, 9094397, 5)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn5446(m, b+112, az, s)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto P
Q:
	Fn5446(m, b+112, 9109507, 4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn5446(m, b+112, k+16, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto R
f:
	Fn9443(m, l)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = m.G0
	d = aW - 4128
	m.G0 = d
	aX = Fn5456(m, c, d+4124, d+4120)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if aX < 0 {
		goto i
	}
	if Q != 42 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if aZ == 2 {
		goto Y
	}
i:
	n = -1
	if Q != 45 {
		e = n
		goto b
	}
	a0 = Fn5449(m, c, d+16, 4096, d+12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		e = n
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if i != 0 {
		goto Z
	}
aa:
	if h <= 0 {
		e = n
		goto b
	}
	j = Fn9490(m, h&2147483640+24)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	T = j + 16
	if h != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = j
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(T+h))) = uint8(a5)
	e = n
b:
	m.G0 = d + 4128
	if e < 0 {
		goto ad
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if bn&1 == 0 {
		goto j
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if bz == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	if bp == 0 {
		goto x
	}
j:
	goto U
S:
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if N != 0 {
		goto ae
	}
af:
	Fn11750(m, D, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+140))
	v = aR
	P = aQ
ag:
	if g != 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = v + g
	goto f
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+144))
	O = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(g) < uint32(aO-O) {
		v = O
		P = N
		goto ag
	}
	goto af
ah:
	base.MemoryCopy(m, v+P, l, g)
	goto ai
Y:
	o = -1
	a6 = Fn5456(m, c, d+4124, d+4120)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 < 0 {
		e = o
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	if a8 != 36 {
		e = o
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	w = Fn5457(m, c, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if w == 0 {
		e = o
		goto b
	}
	by = Fn28004(m, w, 0, 10)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = by
	Fn9443(m, w)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	default:
		e = o
		goto b
	}
Z:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if R&64 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	S = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto d
	}
	if R&128 != 0 {
		goto an
	}
	Fn9443(m, i)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 0
	goto aa
an:
	Fn28045(m, i)
	a = m.M
	goto d
ab:
	base.MemoryCopy(m, T, d+16, h)
	goto ac
al:
	U = 0
	bj = Fn5460(m, l1, c, U, 2, U)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = bj
	goto b
am:
	bh = Fn5460(m, l1, c, 0, 1, 2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	e = bh
	goto b
ak:
	bf = Fn5459(m, d, l1, c, 0, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = bf
	goto b
aj:
	bd = Fn5458(m, d, l1, c, 0, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	e = bd
	goto b
ad:
	if q == 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9443(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9443(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto W
X:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9443(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6051(m *base.Module, l0 int32, l1 int32) {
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
	bv = Fn11751(m, l0, l1, -1)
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
	aL = 9357320
	e = Fn9693(m, aL, d+8, aL)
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
	bY = Fn11745(m, l0, G, 0)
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
	Fn9443(m, e)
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
	b6 = Fn11745(m, l0, J, 0)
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
	cQ = Fn11745(m, l0, ak, 0)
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
	bH = Fn11745(m, l0, C, 0)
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
	bK = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(aC)+19)) = bK
	bL = *(*int32)(unsafe.Add(a, _consts[14]))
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
	bN = Fn11745(m, l0, o, 0)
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
	bR = Fn11745(m, l0, p, 0)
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
	Fn28045(m, e)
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
	Fn6051(m, l0, f)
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
	cg = Fn11745(m, l0, Q, 0)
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
	cF = Fn11745(m, l0, ae, 0)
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
	cn = Fn11745(m, l0, T, 0)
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
	Fn11747(m, l0, j+16, cs)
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
	cw = Fn11745(m, l0, X, 0)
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
	cJ = Fn11745(m, l0, ah, 0)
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
func Fn7184(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, S, T, a3, U, V, a4, b, W, X, Y, Z, a5, p, a6, aa int32
	var a7, a8, ab, d, ac, ad, w, a9, ba, i, ae, af, ag, ah, ai, bb int32
	var aj, ak, bc, bd, be, bf, al, am, bg, an, x, ao, e, bh, bi, bj int32
	var ap, aq, j, ar, as, at, bk, au, av, aw, bl, bm, bn, bo, bp, ax int32
	var k, q, bq, br, f, ay, az, y, bs, bt, bu, l, aA, aB, aC, aD int32
	var bv, bw, bx, by, aE, bz, z, aF, g, aG, bA, bB, bC, aH, aI, n int32
	var aJ, aK, bD, bE, s, t, bF, bG, B, bH, aL, C, D, E, aM, aN int32
	var aO, F, aP, G, bI, bJ, bK, bL, aQ, bM, aR, c, A, aS, bN, bO int32
	var bP, aT, aU, o, aV, r, aW, bQ, u, v, bR, bS, H, bT, aX, I int32
	var J, K, aY, aZ, a0, L, a1, N, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, a2, b3, b4, O, P, Q, R, b5 int32
	var b6, b7, b8, b9 float64
	h = 0
	S = 2
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T&-2 != S {
		goto p
	}
	V = 9
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a4 != 7 {
		goto q
	}
	b = l0 + 48
	if T == 2 {
		goto g
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 3 {
		goto r
	}
	if W == 2 {
		goto g
	}
	X = 3
	Y = l0 + 80
	Z = Fn9550(m, Y, X)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto c
	}
	switch Z {
	case 0:
		goto g
	default:
	case 2:
		O = Y
		P = X
		Q = Z
		R = V
		goto h
	}
r:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a6 == 4 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if am == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)+16))
	an = am
	x = 0
	ao = h
	e = bg
t:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if bh&4 != 0 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = bj
	aq = x
	j = bi
	ar = e + 24
v:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch as {
	case 0:
		goto i
	default:
		au = e
		av = as
	case 10:
		goto w
	}
x:
	aw = av & 255
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aw != bl {
		goto i
	}
	if 4 <= uint32(aw) {
		goto y
	}
z:
	if l2 == 0 {
		goto A
	}
	if j != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	return
h:
	Fn9530(m, R, P, 0, Q, O)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto c
	}
	return
p:
	Fn9529(m, 2, 3)
	a = m.M
	a3 = m.ExcPending
	if a3 == 0 {
		U = 0
		O = U
		P = U
		Q = h
		R = 1
		goto h
	}
c:
	return
q:
	O = l0 - -64
	P = S
	Q = 6
	R = V
	goto h
l:
	if l2 == 0 {
		goto C
	}
	if l != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bq - 4 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
	if q == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aR = q
	c = bM
	A = h
	aS = h
G:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bN&4 != 0 {
		goto H
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = bP
	aU = A
	o = bO
	aV = c + 24
I:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 0 {
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aW != 4 {
		goto J
	}
	if r == 4 {
		goto K
	}
	if r == 5 {
		goto L
	}
j:
	bZ = Fn11685(m, b, c)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	if bZ != 0 {
		goto b
	}
d:
	if l2 == 0 {
		goto M
	}
	if o != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aT
	return
s:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aa == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ab = 0
	d = a8
	ac = ab
	ad = aa
	w = ab
O:
	if a7&4 != 0 {
		goto P
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = a9
	ae = ba
	af = w
	ag = d + 24
Q:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch ah {
	case 0:
		goto k
	default:
		aj = d
		ak = ah
	case 10:
		goto R
	}
S:
	if ak&255 != 4 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bc != bd {
		goto k
	}
	if l2 == 0 {
		goto T
	}
	if i != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	return
P:
	i = ac
	ae = w
	af = w + 1
	ag = d + 16
	goto Q
k:
	al = ad - 1
	if al != 0 {
		d = ag
		ac = i
		ad = al
		w = af
		goto O
	}
	goto a
R:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	aj = ai + 8
	ak = bb
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
U:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	be = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if be&64 == 0 {
		bf = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = bf + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
u:
	ap = x
	aq = x + 1
	j = ao
	ar = e + 16
	goto v
i:
	ax = an - 1
	if ax != 0 {
		an = ax
		x = aq
		ao = j
		e = ar
		goto t
	}
	goto a
w:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	au = at + 8
	av = bk
	goto x
y:
	bm = Fn11691(m, b, au)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	if bm == 0 {
		goto i
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bo&64 == 0 {
		bp = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
F:
	if q == 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	z = h
	aF = q
	g = bz
	aG = h
V:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bA&4 != 0 {
		goto W
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aH = bC
	aI = z
	n = bB
	aJ = g + 24
X:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aK != 6 {
		goto Y
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == t {
		goto e
	}
	bF = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	if bF <= 57 {
		goto Z
	}
aa:
	B = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if B != bH {
		goto f
	}
	aL = 16
	C = 0
	if B == C {
		G = C
		goto m
	}
	D = s + aL
	E = t + aL
	aM = B
ab:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aN == aO {
		goto ac
	}
	G = aN - aO
m:
	if G == 0 {
		goto e
	}
f:
	aQ = aF - 1
	if aQ != 0 {
		z = aI
		aF = aQ
		g = aJ
		aG = n
		goto V
	}
	goto a
E:
	if q == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(k)+16))
	f = br
	ay = h
	az = q
	y = 0
ad:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if bs&4 != 0 {
		goto ae
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+16))
	l = bt
	aA = bu
	aB = y
	aC = f + 24
af:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aD != 4 {
		goto ag
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if bx == by {
		goto l
	}
n:
	aE = az - 1
	if aE != 0 {
		f = aC
		ay = l
		az = aE
		y = aB
		goto ad
	}
	goto a
ae:
	l = ay
	aA = y
	aB = y + 1
	aC = f + 16
	goto af
ag:
	if aD == 0 {
		goto n
	}
	bv = Fn11685(m, b, f)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	if bv != 0 {
		goto n
	}
	goto l
W:
	aH = z
	aI = z + 1
	n = aG
	aJ = g + 16
	goto X
e:
	if l2 == 0 {
		goto ah
	}
	if n != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aH
	return
Y:
	if aK == 0 {
		goto f
	}
	bD = Fn11685(m, b, g)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto c
	}
	if bD != 0 {
		goto f
	}
	goto e
aj:
	bI = Fn11716(m, s, t)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	if bI == 0 {
		goto f
	}
	goto e
Z:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if bG < 58 {
		goto aj
	}
	goto aa
ac:
	F = 1
	aP = aM - F
	if aP != 0 {
		D = D + F
		E = E + F
		aM = aP
		goto ab
	}
	G = C
	goto m
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
ai:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bK&64 == 0 {
		bL = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = bL + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
H:
	aT = A
	aU = A + 1
	o = aS
	aV = c + 16
	goto I
b:
	a2 = aR - 1
	if a2 != 0 {
		aR = a2
		c = aV
		A = aU
		aS = o
		goto G
	}
	goto a
ak:
	b8 = *(*float64)(unsafe.Add(a, uint32(b)))
	b9 = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(b8, b9) != 0 {
		goto d
	}
	goto b
K:
	bX = *(*int32)(unsafe.Add(a, uint32(b)))
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if bX == bY {
		goto d
	}
	goto b
L:
	b7 = *(*float64)(unsafe.Add(a, uint32(c)))
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(b7, base.F64_convert_i32_s(bW)) != 0 {
		goto b
	}
	goto d
al:
	if r != 6 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == v {
		goto d
	}
	bR = int32(*(*int8)(unsafe.Add(a, uint32(u)+16)))
	if bR <= 57 {
		goto am
	}
an:
	H = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if H != bT {
		goto b
	}
	aX = 16
	I = 0
	if H == I {
		N = I
		goto o
	}
	J = u + aX
	K = v + aX
	aY = H
ao:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aZ == a0 {
		goto ap
	}
	N = aZ - a0
o:
	if N == 0 {
		goto d
	}
	goto b
aq:
	if r == 5 {
		goto ak
	}
	if r != 4 {
		goto j
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(b)))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(b6, base.F64_convert_i32_s(bQ)) != 0 {
		goto d
	}
	goto b
J:
	switch aW - 5 {
	case 0:
		goto aq
	case 1:
		goto al
	default:
		goto j
	}
ar:
	bU = Fn11716(m, u, v)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	if bU != 0 {
		goto d
	}
	goto b
am:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(v)+16)))
	if bS < 58 {
		goto ar
	}
	goto an
ap:
	L = 1
	a1 = aY - L
	if a1 != 0 {
		J = J + L
		K = K + L
		aY = a1
		goto ao
	}
	N = I
	goto o
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if b1&64 == 0 {
		b2 = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = b2 + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if b3&64 == 0 {
		b4 = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = b4 + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn7219(m *base.Module, l0 int32, l1 int32) {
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
	aS = Fn9553(m, B, c+12, Q)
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
	U = Fn11264(m, j)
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
	by = Fn11311(m, bx, k)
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
	bS = Fn11311(m, bR, k)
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
	Fn9530(m, I, J, 0, H, K)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	goto a
f:
	N = 3
	Fn9529(m, N, N)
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
	Fn9538(m, 2, 8774080, 0)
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
	a2 = Fn11271(m, U)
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
	bJ = Fn11311(m, aF, f)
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
	bH = Fn11296(m, aF, aD, f)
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
func Fn7549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bt = Fn28008(m, V, 38, aF)
	a = m.M
	if bt == 0 {
		goto z
	}
	if l1 == 0 {
		goto A
	}
	bw = Fn7550(m, l3, 0)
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
	u = Fn9490(m, W&-8+24)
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
	aG = 22924996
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
	g = Fn28008(m, t, 38, G)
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
	B = Fn28008(m, q, 59, aO)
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
		z = 23013360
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
	bD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>2))+uint32(_consts[15])))
	X = bD
	goto G
E:
	aG = 22924988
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
	c = Fn28007(m, bc, i+12, bd)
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
	bX = Fn28009(m, q, a8, x)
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
	z = 23014384
	O = 128
	goto f
ae:
	z = 23013872
	O = 128
	goto f
ad:
	if b == 127 {
		e = f
		goto b
	}
	z = 23012848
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
	aq = 23012840
	L = 23012736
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
	am = 23012728
	J = 23012624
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
func Fn8327(m *base.Module, l0 int32, l1 int32) {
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
	X = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b+164))) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b+160))) = b + 208
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 256
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 280
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 332
	Y = Fn9561(m, W, 9291257, b+144)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto e
	}
	Fn9628(m, b+256)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn9628(m, b+184)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	af = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	*(*int32)(unsafe.Add(a, uint32(b+128))) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b + 332
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 280
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b + 256
	ag = Fn9561(m, ae, 9053381, b+112)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	av = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b+96))) = b + 184
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 332
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b + 208
	aw = Fn9561(m, au, 9291248, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aL = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 332
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 180
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 176
	aM = Fn9561(m, aK, 9040283, b - -64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto h
	}
	Fn9628(m, b+256)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn9628(m, b+184)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a8 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 332
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 168
	a9 = Fn9565(m, a7, 8389328, b+48)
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
	Fn9537(m, S, 8710335, 0)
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
	Fn8328(m, d+12, b+256)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn8328(m, d+32, b+184)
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
	Fn8929(m, x, 8192, 9184059, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[17]))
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
	z = Fn11259(m, n+44, k)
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
	Fn9538(m, 3, 8440510, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
r:
	Fn9628(m, b+256)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn9628(m, b+184)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
p:
	Fn9628(m, b+256)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn9628(m, b+184)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
q:
	Fn9538(m, 3, 8880194, 0)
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
	Fn8929(m, C, 8192, 9184059, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[17]))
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
	E = Fn11259(m, q+44, o)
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
	Fn9538(m, 2, 8440510, b+r)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
u:
	Fn9628(m, b+256)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn9628(m, b+184)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
s:
	Fn9628(m, b+256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn9628(m, b+184)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
t:
	Fn9538(m, 2, 8880194, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto u
h:
	Fn9628(m, b+256)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn9628(m, b+184)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	F = 0
	Fn8929(m, F, 8192, 9184059, F)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[17]))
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
	N = Fn11259(m, v+44, u)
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
	I = Fn11259(m, t+44, s)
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
	Fn9538(m, 2, 8880194, 0)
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
	Fn9538(m, 2, 8440510, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
x:
	L = 0
	Fn9538(m, 3, 8880194, L)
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
	Fn9538(m, 3, 8440510, e)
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
	Fn9628(m, b+256)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn9628(m, b+184)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	T = 0
	Fn11878(m, T, 8754565, T)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, _consts[18]))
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
	*(*int32)(unsafe.Add(a, _consts[19])) = b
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
func Fn9917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, _consts[18]))
	v = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	if u != v {
		goto n
	}
o:
	C = 25637716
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
	l = *(*int32)(unsafe.Add(a, _consts[20]))
	D = *(*int32)(unsafe.Add(a, uint32(l)+64))
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = D + 1
	E = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(D) < uint32(E) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = E << 2
	aR = *(*int32)(unsafe.Add(a, uint32(l)+68))
	Z = Fn9491(m, aR, E*112)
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
	ab = *(*int32)(unsafe.Add(a, _consts[20]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	*(*int32)(unsafe.Add(a, uint32(ab)+44)) = ac + 1
	aT = *(*int32)(unsafe.Add(a, _consts[22]))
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
	af = *(*int32)(unsafe.Add(a, _consts[20]))
	aW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aW | 131072
j:
	bA = *(*int32)(unsafe.Add(a, _consts[23]))
	if uint32(bA) < uint32(b) {
		goto u
	}
	Fn9882(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = *(*int32)(unsafe.Add(a, _consts[24]))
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
	Fn11874(m, 64, 8434760, 0)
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
	I = Fn9925(m, b+24, e, l2, 0)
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
	K = Fn9866(m, ai, 156, b+24, ai)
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
	aj = *(*int32)(unsafe.Add(a, _consts[25]))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n = *(*int32)(unsafe.Add(a, _consts[24]))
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
	bm = *(*int32)(unsafe.Add(a, _consts[20]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	at = 0
	r = Fn9866(m, at, 198, b+24, at)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+25)))
	if bp != 1 {
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bw = Fn11755(m, 25637976, b)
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
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	N = *(*int32)(unsafe.Add(a, uint32(p)+64))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = N + 1
	O = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(N) < uint32(O) {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = O << 2
	bf = *(*int32)(unsafe.Add(a, uint32(p)+68))
	an = Fn9491(m, bf, O*112)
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
	bh = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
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
	bB = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn9910(m, b, Q)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn9911(m, bB, b, Q)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	c = Fn9927(m, l0, 82, b+24, b)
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
	ax = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn11647(m, aA)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = *(*int32)(unsafe.Add(a, _consts[20]))
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+124))
	aC = aB
	aD = bJ
	aE = bI
	goto X
Y:
	bL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bM = Fn11775(m, s+16, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bM
	bN = *(*int32)(unsafe.Add(a, _consts[20]))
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
func Fn10990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, e, aZ, a0, Q, R, a1, a2, r, a3, a4, S, a5, a6, s, a7 int32
	var T, a8, U, a9, ba, bb, bc, bd, c, h, V, t, be, bf, u, bg int32
	var bh, bi, g, W, bj, bk, X, bl, bm, v, bn, Y, bo, Z, bp, bq int32
	var br, d, bs, aa, ab, w, x, ac, bt, ad, bu, ae, y, af, z, bv int32
	var ag, i, bw, bx, ah, by, bz, A, bA, ai, bB, aj, bC, bD, bE, ak int32
	var bF, al, am, bG, bH, j, an, bI, bJ, B, C, bK, ao, D, ap, k int32
	var l, bL, aq, bM, bN, ar, E, as, F, n, b, bO, at, au, av, bP int32
	var bQ, bR, aw, ax, ay, az, aA, bS, bT, bU, aB, bV, bW, G, bX, aC int32
	var bY, aD, bZ, b0, b1, H, b2, b3, b4, aE, b5, b6, I, b7, aF, b8 int32
	var aG, b9, ca, cb, J, cc, cd, ce, cf, cg, ch, ci, cj, o, ck, cl int32
	var cm, cn, co, aH, cp, cq, K, cr, aI, cs, aJ, ct, cu, cv, cw, aK int32
	var cx, cy, L, cz, aL, cA, aM, cB, cC, cD, cE, cF, cG, cH, cI, aN int32
	var cJ, cK, N, cL, aO, cM, aP, cN, cO, cP, cQ, cR, cS, aQ, cT, cU int32
	var O, cV, aR, cW, aS, cX, cY, cZ, p, c0, c1, q, aT, aU, aV, c2 int32
	var c3, c4, c5, P, c6, aW, c7, aX, c8, c9, f int32
	_ = bI
	aY = m.G0
	e = aY - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(aZ+a0)))
	if Q == 0 {
		goto y
	}
	c = Q
z:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if V&6 != 0 {
		goto A
	}
	u = l0 + h
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	switch bg {
	case 0:
		goto B
	default:
		g = u
	case 10:
		goto C
	}
c:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if W != 6 {
		goto D
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bs != 5 {
		goto p
	}
	aa = d + 16
	ab = 8514011
	if aa == ab {
		goto E
	}
	w = aa
	x = ab
	ac = 5
F:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[8]))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[8]))))
	if ad == ae {
		goto G
	}
	z = ad - ae
q:
	if z != 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = l0 + bv
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ag))) = i
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bw&64 != 0 {
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + 1
	ah = 262
I:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ah
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if by&6 == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + bz
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bA == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bB - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn11804(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
e:
	f = l1 + 28
b:
	m.G0 = e + 48
	return f
y:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	r = Fn10055(m, a1, a2, 512)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if r == 0 {
		goto J
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(bc+bd))) = r
	c = r
	goto z
a:
	return 0
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = S
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if a5&6 == S {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if a7 == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
f:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bb
	goto b
A:
	if V == 2 {
		goto K
	}
	t = l0 + h
	be = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if be != 10 {
		g = t
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	g = bf + 8
	goto c
K:
	g = l0 + h
	goto c
C:
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	g = bi + 8
	goto c
B:
	Fn10105(m, h, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	g = 25638056
	goto c
D:
	Fn10070(m, W)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bk)+8)) = X
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bl&6 == X {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + bm
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bn == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	bo = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bo - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11804(m, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
g:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = br
	goto b
p:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if bE&1 == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if ak == 0 {
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, _consts[27]))
	al = *(*int32)(unsafe.Add(a, uint32(bF+ak)))
	if al != 0 {
		goto L
	}
M:
	bG = Fn9568(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	j = bG
s:
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if an == 0 {
		goto N
	}
	B = an
O:
	C = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(C+(bK|B)<<2)))
	if ao == -1 {
		goto P
	}
	D = ao + C
	ap = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ap == d {
		F = D
		goto t
	}
	k = D
	l = ap
Q:
	bL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bL != B {
		goto h
	}
	if l == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aq != bM {
		goto h
	}
	bN = Fn28009(m, l+16, d+16, aq)
	a = m.M
	if bN == 0 {
		F = k
		goto t
	}
h:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ar == -1 {
		goto R
	}
	E = ar + C
	as = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if as != d {
		k = E
		l = as
		goto Q
	}
	F = E
t:
	n = F
u:
	if n != 0 {
		goto S
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ
	Fn11878(m, 0, 9032113, e)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cS)+8)) = aQ
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cT&6 == aQ {
		goto i
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = l0 + cU
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(O)+9)))
	if cV == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	cW = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cW - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(O)))
	Fn11804(m, cX)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cZ
	goto b
E:
	z = 0
	goto q
T:
	z = 0
	goto q
G:
	y = 1
	af = ac - y
	if af != 0 {
		w = w + y
		x = x + y
		ac = af
		goto F
	}
	goto T
H:
	ah = 6
	goto I
r:
	j = c + 132
	goto s
L:
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if am != 0 {
		j = am
		goto s
	}
	goto M
v:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + c1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if aT&65280 == 0 {
		goto w
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aU&15 != 8 {
		goto U
	}
	aV = 0
V:
	if aV == 0 {
		goto W
	}
	Fn11809(m, q)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
w:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if c4&6 == 0 {
		goto j
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = l0 + c5
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if c6 == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = c7 - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	if aX != 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn11804(m, c8)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
j:
	f = l1 + 28
	goto b
N:
	bI = Fn11774(m, d)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = bJ
	goto O
P:
	n = 0
	goto u
R:
	n = 0
	goto u
S:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	au = 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if av&au != 0 {
		goto X
	}
	if av&4 != 0 {
		goto Y
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bR = Fn11575(m, bQ, at)
	a = m.M
	aw = bR
Z:
	ax = aw
aa:
	if ax == 0 {
		goto ab
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H&2 != 0 {
		goto ac
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J&2048 == 0 {
		o = H
		goto x
	}
	if J&16 != 0 {
		o = H
		goto x
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if cd == 2 {
		goto ad
	}
ae:
	Fn10085(m, b, d)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if cg == 2 {
		goto af
	}
ag:
	ci = *(*int32)(unsafe.Add(a, _consts[17]))
	if ci != 0 {
		goto ah
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = cj
x:
	if o&268435456 == 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if ck == 0 {
		goto d
	}
	if o&4096 != 0 {
		goto d
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cl != 2 {
		goto d
	}
	cm = Fn9570(m, c)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != -1 {
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0+co)+8)) = aH
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cp&6 == aH {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + cq
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if cr == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	cs = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cs - 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	if aJ != 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn11804(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
k:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cv
	goto b
X:
	aw = au
	goto Z
Y:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = base.B2i32(bP == at)
	goto aa
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ay&4 != 0 {
		goto ai
	}
	az = 8907126
aj:
	if ay&1 != 0 {
		goto ak
	}
	aA = az
al:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bS
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aA
	Fn11878(m, 0, 9031979, e+32)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(l0+bU)+8)) = aB
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if bV&6 == aB {
		goto l
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = l0 + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(G)+9)))
	if bX == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	bY = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bY - 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if aD != 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	Fn11804(m, bZ)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = b1
	goto b
ai:
	az = 8789122
	goto aj
ak:
	aA = 8970458
	goto al
ac:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b2
	Fn11878(m, 0, 8401122, e+16)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(l0+b4)+8)) = aE
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if b5&6 == aE {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+9)))
	if b7 == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = b8 - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	Fn11804(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
m:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cb
	goto b
d:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cE != 11 {
		goto v
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cG = Fn9569(m, b, d, cF)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cI)+8)) = aN
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cJ&6 == aN {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = l0 + cK
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(N)+9)))
	if cL == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(N)))
	cM = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = cM - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	if aP != 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn11804(m, cN)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
n:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cP
	goto b
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(l0+cw)+8)) = aK
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if cx&6 == aK {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + cy
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+9)))
	if cz == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	cA = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cA - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto o
	}
	cB = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn11804(m, cB)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
o:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = cD
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J | 16
	goto ae
af:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ch & -17
	goto ag
U:
	aV = aU & 128
	goto V
W:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c2 + 1
	goto w
}
func Fn11367(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ay = Fn28009(m, k+16, l1+16, C)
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
		bt = Fn11775(m, l1+16, bs)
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
	Fn11874(m, 64, 9034383, b+32)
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
	as = 8605473
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	if ar != 0 {
		goto z
	}
	at = 8907126
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	Fn11874(m, 64, 8562751, b)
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
	ao = 9357320
D:
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	if d&2048 != 0 {
		goto E
	}
	ap = 8899295
F:
	if d&4096 != 0 {
		goto G
	}
	aq = ap
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	Fn11874(m, 64, 8562808, b+48)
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
	am = 8401757
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	if L != 0 {
		goto L
	}
	an = 8401757
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	Fn11874(m, 64, 9033601, b+80)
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
	ak = 9294893
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	if H != 0 {
		goto Q
	}
	al = 9294893
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	Fn11874(m, 64, 9032559, b+112)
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
	Fn11874(m, 64, 9033139, b+144)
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
	Fn11371(m, l2, l0, c, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn11371(m, l2, l0, c, 1)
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
	aK = Fn9491(m, X, W)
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
	Fn11804(m, aR)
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
	aI = Fn9497(m, X, W)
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
	a7 = Fn11372(m, l0, c, o, 1, 0)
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
	ba = Fn11378(m, l2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	h = Fn9479(m)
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
	bd = Fn11308(m, ba, g)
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
	ak = 9294897
	goto P
Q:
	al = 9294897
	goto R
J:
	am = 8401880
	goto K
L:
	an = 8401880
	goto M
C:
	ao = 8605473
	goto D
E:
	ap = 9231404
	goto F
G:
	aq = 9231391
	goto H
x:
	as = 9357320
	goto y
z:
	at = 8970458
	goto A
}
func Fn11403(m *base.Module, l0 int32, l1 int32) {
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
	Fn9443(m, x)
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
	Fn9443(m, w)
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
	Fn9443(m, v)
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
	Fn9443(m, u)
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
	Fn9443(m, t)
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
	Fn9443(m, s)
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
	Fn9443(m, r)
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
	Fn9443(m, q)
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
	Fn9443(m, p)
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
	Fn9443(m, o)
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
	Fn9443(m, n)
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
	Fn9443(m, l)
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
	Fn9443(m, k)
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
	Fn9443(m, j)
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
	Fn9443(m, i)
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
	Fn9443(m, h)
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
	Fn9443(m, g)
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
	Fn9443(m, f)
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
	Fn9443(m, e)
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
	Fn9443(m, d)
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
	Fn9443(m, c)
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
	Fn9443(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	return
T:
	Fn28045(m, b)
	a = m.M
	return
b:
	return
S:
	Fn28045(m, c)
	a = m.M
	return
R:
	Fn28045(m, d)
	a = m.M
	return
Q:
	Fn28045(m, e)
	a = m.M
	return
P:
	Fn28045(m, f)
	a = m.M
	return
O:
	Fn28045(m, g)
	a = m.M
	return
N:
	Fn28045(m, h)
	a = m.M
	return
M:
	Fn28045(m, i)
	a = m.M
	return
L:
	Fn28045(m, j)
	a = m.M
	return
K:
	Fn28045(m, k)
	a = m.M
	return
J:
	Fn28045(m, l)
	a = m.M
	return
I:
	Fn28045(m, n)
	a = m.M
	return
H:
	Fn28045(m, o)
	a = m.M
	return
G:
	Fn28045(m, p)
	a = m.M
	return
F:
	Fn28045(m, q)
	a = m.M
	return
E:
	Fn28045(m, r)
	a = m.M
	return
D:
	Fn28045(m, s)
	a = m.M
	return
C:
	Fn28045(m, t)
	a = m.M
	return
B:
	Fn28045(m, u)
	a = m.M
	return
A:
	Fn28045(m, v)
	a = m.M
	return
z:
	Fn28045(m, w)
	a = m.M
	return
y:
	Fn28045(m, x)
	a = m.M
	return
}
func Fn11730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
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
	a8 = *(*int32)(unsafe.Add(a, _consts[18]))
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
	ap = Fn9680(m, 128)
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
	bf = *(*int32)(unsafe.Add(a, _consts[18]))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+316))
	bh = Fn9669(m, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = Fn9684(m, aq, bh)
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
	cE = *(*int32)(unsafe.Add(a, _consts[18]))
	z = *(*int32)(unsafe.Add(a, uint32(cE)+312))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if cF&64 == 0 {
		goto B
	}
C:
	aY = Fn9669(m, z)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(aY)+2)) = uint16(aZ)
	cI = *(*int32)(unsafe.Add(a, _consts[18]))
	A = *(*int32)(unsafe.Add(a, uint32(cI)+324))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if cJ&64 == aZ {
		goto D
	}
E:
	a0 = Fn9669(m, A)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = 0
	*(*uint16)(unsafe.Add(a, uint32(a0)+2)) = uint16(cM)
	a1 = 516
	a2 = 128
	cN = Fn9680(m, a2)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn9673(m, a1, aY, cN)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = Fn9670(m, l7)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn9682(m, a2, cP, cR)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = Fn9673(m, a1, a0, cT)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a3 = cV
F:
	cX = Fn9672(m, 258, a3)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = Fn9684(m, x, cX)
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
	a6 = Fn9669(m, E)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = 0
	*(*uint16)(unsafe.Add(a, uint32(a6)+2)) = uint16(dG)
	dH = Fn9673(m, 516, a6, e)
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
	dM = Fn9672(m, 278, j)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dO = Fn9684(m, l11, dM)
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
	a9 = Fn9680(m, 128)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		aq = a9
		goto v
	}
a:
	return 0
s:
	bc = Fn9680(m, 128)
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
	bD = Fn10075(m, ay, b+16, 1, 0)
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
	g = Fn9853(m, b+8, bF)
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
		aD = 8710982
	}
ai:
	c = aD
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 16
	Fn9542(m, l1, d+1, 8680334, b)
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
	Fn9443(m, g)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
c:
	Fn9690(m, f)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	aG = 0
	Fn9690(m, aG)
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
	cj = Fn9668(m, b+16)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ah = cj
n:
	cl = Fn9684(m, f, ah)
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
	bw = Fn9666(m, b+16, bv+S)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		goto h
	}
o:
	by = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn9540(m, by, l1, d+1, 8641346)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto c
am:
	bn = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn9540(m, bn, l1, d+1, 8915398)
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
	bU = Fn9669(m, q)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn9672(m, 256, bU)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn9684(m, f, bW)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	n = bY
	goto g
f:
	bO = Fn9668(m, b+16)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn9684(m, f, bO)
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
	aD = 8705109
	goto ai
U:
	c = 8780740
	goto b
T:
	c = 8800673
	goto b
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	c = 8493992
	goto b
af:
	c = 8896023
	goto b
ae:
	c = 8891287
	goto b
Y:
	c = 8414685
	goto b
ad:
	c = 8839066
	goto b
ac:
	c = 8839331
	goto b
aa:
	c = 8869551
	goto b
X:
	c = 8758555
	goto b
W:
	c = 8494133
	goto b
V:
	c = 8459864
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
	Fn28045(m, g)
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
	Fn11804(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn9684(m, f, v)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	n = ch
	goto g
at:
	t = (aR + 7) & -8
	l = *(*int32)(unsafe.Add(a, _consts[29]))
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
	i = Fn9490(m, af)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, _consts[29])) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + af
	ag = i + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + t
	cc = Fn9689(m, W, ag)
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
	b7 = Fn9688(m, aK)
	a = m.M
	aa = b7 + Z
	goto aG
aC:
	b8 = Fn9688(m, aP)
	a = m.M
	ae = b8 + ad
	goto aD
au:
	*(*int32)(unsafe.Add(a, uint32(l))) = u + t
	ca = Fn9689(m, W, u)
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
	cp = Fn9669(m, w)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = Fn9672(m, 256, cp)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = Fn9672(m, 258, cr)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn9684(m, ai, ct)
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
	cA = Fn9669(m, y)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = Fn9672(m, 256, cA)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[18]))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+320))
	a4 = Fn9669(m, c2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = 0
	*(*uint16)(unsafe.Add(a, uint32(a4)+2)) = uint16(c4)
	c5 = Fn9673(m, 516, a4, e)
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
	da = Fn9669(m, B)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = Fn9672(m, 256, da)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = Fn9673(m, 516, dc, e)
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
	dh = *(*int32)(unsafe.Add(a, _consts[18]))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+88))
	dj = Fn9669(m, di)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = Fn9672(m, 256, dj)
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
	dp = Fn9669(m, C)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	dr = Fn9676(m, 768, dl, dp, e)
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
	dt = *(*int32)(unsafe.Add(a, _consts[18]))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+84))
	a5 = Fn9669(m, du)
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
	dz = Fn9669(m, D)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = Fn9676(m, 770, a5, dz, e)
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
	dK = Fn9684(m, l11, j)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	aj = dK
	goto l
}
func Fn12337(m *base.Module, l0 int32, l1 int32) {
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
	bx = Fn12398(m, l0)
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
	a4 = Fn12402(m, l0, d+28)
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
	Fn12338(m, l0, bd, y, L)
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
	ak = Fn12203(m, cr, N-80)
	a = m.M
	if ak != 0 {
		goto F
	}
	bh = N
G:
	cs = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	Fn12215(m, cs, r, bh)
	a = m.M
m:
	al = L
l:
	bi = Fn12402(m, l0, d+28)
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
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(az&255)+uint32(_consts[30]))))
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
	Fn12338(m, l0, B, R, 1)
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
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[30]))))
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
	Fn12396(m, l0, 62, 0)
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
	Fn12338(m, l0, D, aa, 0)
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
	ae = Fn12203(m, bY, G-80)
	a = m.M
	if ae != 0 {
		goto ah
	}
	a0 = G
ai:
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	Fn12215(m, bZ, p, a0)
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
	b3 = Fn12398(m, l0)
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
	Fn12393(m, l0, 1, 9, 3, ao, ao, ao, b, 9326692, d)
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
	Fn12396(m, l0, 62, 0)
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
	Fn12338(m, l0, bk, j, bl)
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
	Fn12393(m, l0, 1, 9, 3, an, an, an, am, 9328167, d+16)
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
func Fn13351(m *base.Module, l0 int32, l1 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = aU + w
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+cK))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = aW + w
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(aW+cL))) = uint8(aV)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = aX + w
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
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
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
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
	Fn13366(m, l0, a3, V-W, 0)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cZ
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if a4 == 16 {
		goto E
	}
	if a4 < 8 {
		goto F
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9 + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(a9+c4))) = uint8(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = uint16(c6)
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	ba = c7 - 8
G:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ba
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = bf
	if l1 == 4 {
		goto O
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	Fn13366(m, l0, bu, I-Y, 0)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dC
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if bv == 16 {
		goto R
	}
	if bv < 8 {
		goto S
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bA + 1
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(bA+dH))) = uint8(dI)
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))) = uint16(dJ)
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	bB = dK - 8
T:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))) = bB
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
	Fn13347(m, l0)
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
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = aF + z
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	P = cl - cm
	*(*uint8)(unsafe.Add(a, uint32(aF+ck))) = uint8(P)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = aG + z
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	co = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aG+cn))) = uint8(co)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31]))) = aH + z
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	aI = O - 3
	*(*uint8)(unsafe.Add(a, uint32(aH+cp))) = uint8(aI)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aI&255)+uint32(_consts[38]))))
	aJ = l0 + 1176 + cq<<2
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	cs = cr + z
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(cs)
	Q = (P - z) & 65535
	if uint32(Q) < 256 {
		goto Z
	}
	aK = int32(uint32(Q)>>7) + 23309264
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
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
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
	aK = 23309008 + Q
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
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(a5+c0))) = uint8(c1)
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7 + a6
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(a7+c2))) = uint8(c3)
	a8 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = uint16(a8)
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
	Fn13366(m, l0, bh, I-X, 1)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = di
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	if bi == 16 {
		goto ae
	}
	if bi < 8 {
		goto af
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bn + 1
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(bn+dn))) = uint8(do)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = uint16(dp)
	dq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	bo = dq - 8
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = bo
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
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(bj+dj))) = uint8(dk)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl + bk
	dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(bl+dl))) = uint8(dm)
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = uint16(bm)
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
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(bw+dD))) = uint8(dE)
	by = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = by + bx
	dF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))))
	*(*uint8)(unsafe.Add(a, uint32(by+dF))) = uint8(dG)
	bz = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))) = uint16(bz)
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
func Fn14796(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, cR, cS, bi, cT, cU, cV, cW, cX, ai, cY, cZ, c0, bj, c1, aj int32
	var e, ak, c2, c3, H, al, am, bk, bl, c4, bm, c5, b, c6, c7, bn int32
	var c8, c9, c, da, bo, an, o, db, dc, dd, de, df, B, bp, d, dg int32
	var dh, di, dj, bq, br, bs, ao, dk, bt, T, dl, dm, dn, do, dp, dq int32
	var w, U, V, bu, bv, bw, bx, C, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, by, dE, dF, dG, bz, g, dH, bA, dI, dJ, ap int32
	var aq, ar, dK, bB, dL, as, W, bC, bD, bE, at, bF, bG, au, av, bH int32
	var bI, aw, ax, bJ, ay, az, bK, aA, aB, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, dM, aC, bT, bU, aD, bV, aE, aF, bW, aG, aH, bX, aI, aJ, bY int32
	var bZ, X, dN, dO, b0, p, b1, f, Y, dP, b2, dQ, dR, dS, dT, dU int32
	var dV, aK, dW, b3, b4, b5, dX, dY, dZ, Z, d0, aL, d1, d2, q, d3 int32
	var d4, d5, d6, b6, d7, d8, d9, ea, eb, ec, ed, ee, ef, aM, aN, aO int32
	var eg, b7, eh, aP, aa, b8, b9, ca, aQ, cb, cc, aR, aS, cd, ce, aT int32
	var aU, cf, aV, aW, cg, aX, aY, ch, ci, cj, ck, cl, cm, cn, co, ei int32
	var aZ, cp, cq, a0, cr, a1, a2, cs, a3, a4, ct, a5, a6, cu, cv, a7 int32
	var cw, ej, ek, el, s, em, en, x, eo, a8, t, ep, cx, eq, er, es int32
	var et, cy, eu, D, ev, ab, ew, ex, ey, cz, ez, eA, y, z, A, I int32
	var u, cA, cB, cC, cD, E, F, a9, ba, v, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, h, i, j, k, l, n, cN, J, K, L, N, O, P int32
	var Q, R, S, eB, eC, cO, eD, bb, bc, bd, be, bf, bg, bh, eE, G int32
	var ac, ad, ae, af, ag, ah, eF, eG, eH, eI, eJ, eK, eL, eM, cP, eN int32
	var eO, eP, cQ, eQ int32
	r = 0
	if l0 == r {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch cU {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	Fn15026(m)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	Fn15027(m, 8990280, 864, 8516427)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cQ = 0
	Fn15028(m, 16, 115, cQ, cQ)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
z:
	return 0
w:
	Fn15026(m)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn15027(m, 8990280, 840, 8516427)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	bi = 0
	Fn15028(m, 16, 124, bi, bi)
	a = m.M
	cT = m.ExcPending
	if cT == 0 {
		return 0
	}
a:
	return 0
y:
	aj = 523
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ak == 0 {
		v = aj
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if c2 == 0 {
		v = aj
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if c3 == 0 {
		v = aj
		goto c
	}
	H = 536
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if al == 0 {
		v = H
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		v = H
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if bk == 0 {
		v = H
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if bl == 0 {
		v = H
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if c4 == 0 {
		v = H
		goto c
	}
	bm = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(am)))
	b = Fn14416(m, bk, c5, bm)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if b == 0 {
		goto A
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	c = Fn14416(m, c8, c9, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c == 0 {
		goto B
	}
	an = 103
	o = 0
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = Fn16144(m, dc)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	switch dd - 406 {
	case 0:
		goto C
	case 1:
		goto D
	default:
		J = o
		K = 666
		L = o
		N = an
		O = r
		P = r
		Q = b
		R = c
		S = r
	}
h:
	Fn15026(m)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	Fn15027(m, 8990280, K, 8516486)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cO = 0
	Fn15028(m, 16, N, cO, cO)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bb = J
	bc = L
	bd = O
	be = P
	bf = Q
	bg = R
	bh = S
l:
	Fn14853(m, bb)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	G = 0
	ac = bc
	ad = bd
	ae = be
	af = bf
	ag = bg
	ah = bh
i:
	Fn14853(m, ah)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn14406(m, ac)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn14406(m, af)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	Fn14406(m, ag)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	Fn14854(m, ad)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	Fn14383(m, ae)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if G == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 0
	return G
x:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cW = Fn16144(m, cV)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	ai = Fn14734(m, cW)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if ai != 0 {
		*(*int32)(unsafe.Add(a, uint32(ai)+20)) = 1
		return ai
	}
	Fn15026(m)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn15027(m, 8990280, 848, 8516427)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	bj = 0
	Fn15028(m, 16, 119, bj, bj)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	return 0
b:
	cN = 0
	J = h
	K = i
	L = j
	N = k
	O = cN
	P = cN
	Q = l
	R = n
	S = r
	goto h
m:
	h = cI
	i = cJ
	j = cM
	k = cK
	l = cL
	n = 0
	goto b
n:
	cH = 0
	cI = cE
	cJ = cF
	cK = cG
	cL = cH
	cM = cH
	goto m
c:
	cE = 0
	cF = v
	cG = 115
	goto n
A:
	cE = bm
	cF = 541
	cG = 524291
	goto n
B:
	bo = 0
	cI = bo
	cJ = 546
	cK = 524291
	cL = b
	cM = bo
	goto m
j:
	h = o
	i = a9
	j = 0
	k = ba
	l = b
	n = c
	goto b
f:
	h = 0
	i = E
	j = d
	k = F
	l = b
	n = c
	goto b
o:
	cD = 0
	bb = cA
	bc = cB
	bd = cD
	be = cD
	bf = b
	bg = c
	bh = cC
	goto l
d:
	cA = u
	cB = d
	cC = 0
	goto o
p:
	cA = f
	cB = p
	cC = 0
	goto o
g:
	h = f
	i = I
	j = p
	k = 115
	l = b
	n = c
	goto b
e:
	J = f
	K = y
	L = p
	N = z
	O = q
	P = 0
	Q = b
	R = A
	S = r
	goto h
q:
	y = 722
	z = 122
	A = c
	goto e
r:
	em = Fn14860(m, f, q, b, s)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		goto F
	}
	x = Fn14380(m)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if x == 0 {
		goto G
	}
	a8 = 763
	t = Fn14859(m, f)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if t == 0 {
		ab = a8
		goto k
	}
	cx = 0
	eq = Fn14865(m, t, cx, cx)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq != 1 {
		ab = a8
		goto k
	}
	es = Fn14860(m, t, q, b, 0)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	if es == 0 {
		ab = a8
		goto k
	}
	cy = Fn14736(m, t, x)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if cy == 0 {
		goto H
	}
	D = Fn14734(m, cy)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if D != 0 {
		goto I
	}
	ab = 788
k:
	J = f
	K = ab
	L = p
	N = Y
	O = q
	P = x
	Q = b
	R = s
	S = t
	goto h
J:
	h = o
	i = 631
	j = d
	k = 115
	l = b
	n = c
	goto b
s:
	Y = 524304
	if f == 0 {
		goto K
	}
	dP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	if b2 != 0 {
		goto L
	}
M:
	Z = 699
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if d0 == 0 {
		I = Z
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aL == 0 {
		I = Z
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if d1 == 0 {
		I = Z
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if d2 == 0 {
		I = Z
		goto g
	}
	q = Fn14857(m, f)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if q == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d6 & 254
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	d9 = Fn14892(m, f, q, d7, d8, 0)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		goto N
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ec = Fn14102(m, eb, b)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		goto O
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ee != 0 {
		goto q
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ef == 0 {
		goto q
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = aN - 1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if eg&4 != 0 {
		goto P
	}
	if aN == 0 {
		goto Q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ei+aO<<2)))
	cp = 0
	cq = 16
	a0 = int32(uint32(aZ) >> (uint(cq) % 32))
	if a0 != 0 {
		goto R
	}
	cr = cp
S:
	if a0 != 0 {
		goto T
	}
	a1 = aZ
U:
	a2 = int32(uint32(a1) >> 8)
	if a2 != 0 {
		goto V
	}
	cs = 0
W:
	if a2 != 0 {
		goto X
	}
	a3 = a1
Y:
	a4 = int32(uint32(a3) >> 4)
	if a4 != 0 {
		goto Z
	}
	ct = 0
aa:
	if a4 != 0 {
		goto ab
	}
	a5 = a3
ac:
	a6 = int32(uint32(a5) >> 2)
	if a6 != 0 {
		goto ad
	}
	cu = 0
ae:
	if a6 != 0 {
		goto af
	}
	cv = a5
ag:
	a7 = aO<<5 | base.B2i32(aZ != cp) | cr | cs | ct | cu + base.B2i32(1 < uint32(cv))
t:
	if b1+1 < a7 {
		goto ah
	}
	cw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cw == 0 {
		goto ai
	}
	ek = Fn14102(m, cw, c)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek != 0 {
		s = c
		goto r
	}
	y = 735
	z = 524301
	A = c
	goto e
C:
	dG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if bz == 0 {
		goto aj
	}
	g = Fn14102(m, bz, 0)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if g == 0 {
		goto ak
	}
	bA = 653
	dI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if dI != 0 {
		h = o
		i = bA
		j = g
		k = an
		l = b
		n = c
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dJ == 0 {
		h = o
		i = bA
		j = g
		k = an
		l = b
		n = c
		goto b
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = aq - 1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if dK&4 != 0 {
		goto al
	}
	if aq == 0 {
		goto am
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(dM+ar<<2)))
	bT = 0
	bU = 16
	aD = int32(uint32(aC) >> (uint(bU) % 32))
	if aD != 0 {
		goto an
	}
	bV = bT
ao:
	if aD != 0 {
		goto ap
	}
	aE = aC
aq:
	aF = int32(uint32(aE) >> 8)
	if aF != 0 {
		goto ar
	}
	bW = 0
as:
	if aF != 0 {
		goto at
	}
	aG = aE
au:
	aH = int32(uint32(aG) >> 4)
	if aH != 0 {
		goto av
	}
	bX = 0
aw:
	if aH != 0 {
		goto ax
	}
	aI = aG
ay:
	aJ = int32(uint32(aI) >> 2)
	if aJ != 0 {
		goto az
	}
	bY = 0
aA:
	if aJ != 0 {
		goto aB
	}
	bZ = aI
aC:
	X = ar<<5 | base.B2i32(aC != bT) | bV | bW | bX | bY + base.B2i32(1 < uint32(bZ))
u:
	if 661 < X {
		goto aD
	}
	dN = Fn14789(m, g, b, c, 0)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	b0 = o
	p = g
	b1 = X
	f = dN
	goto s
D:
	df = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(df)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 661 < bp {
		goto aE
	}
	d = Fn14407(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if d == 0 {
		goto aF
	}
	dh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	di = Fn16144(m, dh)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	switch di - 681 {
	case 0:
		J = o
		K = 627
		L = d
		N = 126
		O = r
		P = r
		Q = b
		R = c
		S = r
		goto h
	case 1:
		goto aG
	case 2:
		goto aH
	default:
		goto J
	}
aE:
	a9 = 566
	ba = 143
	goto j
aF:
	a9 = 571
	ba = 524291
	goto j
v:
	dE = Fn14790(m, d, b, c, 0)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	b0 = by
	p = d
	b1 = bp
	f = dE
	goto s
aH:
	w = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if w == 0 {
		goto aI
	}
	U = 132
	V = 611
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	bv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bu <= bv {
		E = V
		F = U
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if bv <= bw {
		E = V
		F = U
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if bw <= bx {
		E = V
		F = U
		goto f
	}
	if bx <= 0 {
		E = V
		F = U
		goto f
	}
	C = 0
	dr = Fn14426(m, d, bu)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		u = C
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	du = Fn14426(m, d, dt)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du == 0 {
		u = C
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dx = Fn14426(m, d, dw)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		u = C
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dA = Fn14426(m, d, dz)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA == 0 {
		u = C
		goto d
	}
	dC = Fn14426(m, d, 0)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC == 0 {
		u = C
		goto d
	}
	by = C
	goto v
aG:
	bq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bq == 0 {
		goto aJ
	}
	br = 137
	bs = 589
	ao = Fn14100(m, bq)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if ao <= 0 {
		E = bs
		F = br
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if bt <= ao {
		E = bs
		F = br
		goto f
	}
	T = 0
	dl = Fn14426(m, d, bt)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		u = T
		goto d
	}
	dn = Fn14426(m, d, ao)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn == 0 {
		u = T
		goto d
	}
	dp = Fn14426(m, d, 0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		u = T
		goto d
	}
	by = T
	goto v
aJ:
	h = 0
	i = 582
	j = d
	k = 115
	l = b
	n = c
	goto b
aI:
	h = o
	i = 605
	j = d
	k = 115
	l = b
	n = c
	goto b
aj:
	a9 = 643
	ba = 115
	goto j
ak:
	h = o
	i = 648
	j = 0
	k = 524301
	l = b
	n = c
	goto b
al:
	bB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < bB {
		goto aK
	}
	bR = ap
aL:
	if aq != 0 {
		goto aM
	}
	bS = 0
aN:
	X = bS
	goto u
aK:
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	as = dL
	W = ar
	bC = ap
	bD = bB
	bE = ap
aO:
	if W != 0 {
		goto aP
	}
	at = -1
aQ:
	bF = 0
	bG = 16
	au = *(*int32)(unsafe.Add(a, uint32(as)))
	av = int32(uint32(au) >> (uint(bG) % 32))
	if av != 0 {
		goto aR
	}
	bH = bF
aS:
	bI = 0
	if av != 0 {
		goto aT
	}
	aw = au
aU:
	ax = int32(uint32(aw) >> 8)
	if ax != 0 {
		goto aV
	}
	bJ = bI
aW:
	if ax != 0 {
		goto aX
	}
	ay = aw
aY:
	az = int32(uint32(ay) >> 4)
	if az != 0 {
		goto aZ
	}
	bK = 0
a0:
	if az != 0 {
		goto a1
	}
	aA = ay
a2:
	aB = int32(uint32(aA) >> 2)
	if aB != 0 {
		goto a3
	}
	bL = 0
a4:
	if aB != 0 {
		goto a5
	}
	bM = aA
a6:
	if W != 0 {
		goto a7
	}
	bN = bH | base.B2i32(au != bI) | bJ | bK | bL + base.B2i32(1 < uint32(bM))
a8:
	bO = (at^-1)&32 + bC + bN
	bP = 1
	bQ = bD - bP
	if bQ != 0 {
		as = as + 4
		W = W - bP
		bC = bO
		bD = bQ
		bE = at
		goto aO
	}
	bR = bO
	goto aL
aP:
	at = bE
	goto aQ
aR:
	bH = bG
	goto aS
aT:
	aw = av
	goto aU
aV:
	bJ = 8
	goto aW
aX:
	ay = ax
	goto aY
aZ:
	bK = 4
	goto a0
a1:
	aA = az
	goto a2
a3:
	bL = 2
	goto a4
a5:
	bM = aB
	goto a6
a7:
	bN = bF
	goto a8
aM:
	bS = bR
	goto aN
am:
	X = 0
	goto u
an:
	bV = bU
	goto ao
ap:
	aE = aD
	goto aq
ar:
	bW = 8
	goto as
at:
	aG = aF
	goto au
av:
	bX = 4
	goto aw
ax:
	aI = aH
	goto ay
az:
	bY = 2
	goto aA
aB:
	bZ = aJ
	goto aC
aD:
	h = o
	i = 659
	j = g
	k = 143
	l = b
	n = c
	goto b
K:
	h = b0
	i = 671
	j = p
	k = Y
	l = b
	n = c
	goto b
L:
	dQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dQ == 0 {
		goto a9
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	Fn15908(m, dR, 8990280, 687)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	aK = Fn15905(m, dV, 8990280, 688)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aK
	if aK == 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 != 0 {
		goto ba
	}
bb:
	dY = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = dZ
	goto M
a9:
	I = 684
	goto g
ba:
	dX = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	base.MemoryCopy(m, aK, dX, b5)
	goto bb
N:
	y = 712
	z = Y
	A = c
	goto e
O:
	y = 718
	z = 524301
	A = c
	goto e
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < b7 {
		goto bc
	}
	cn = aM
bd:
	if aN != 0 {
		goto be
	}
	co = 0
bf:
	a7 = co
	goto t
bc:
	eh = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = eh
	aa = aO
	b8 = aM
	b9 = b7
	ca = aM
bg:
	if aa != 0 {
		goto bh
	}
	aQ = -1
bi:
	cb = 0
	cc = 16
	aR = *(*int32)(unsafe.Add(a, uint32(aP)))
	aS = int32(uint32(aR) >> (uint(cc) % 32))
	if aS != 0 {
		goto bj
	}
	cd = cb
bk:
	ce = 0
	if aS != 0 {
		goto bl
	}
	aT = aR
bm:
	aU = int32(uint32(aT) >> 8)
	if aU != 0 {
		goto bn
	}
	cf = ce
bo:
	if aU != 0 {
		goto bp
	}
	aV = aT
bq:
	aW = int32(uint32(aV) >> 4)
	if aW != 0 {
		goto br
	}
	cg = 0
bs:
	if aW != 0 {
		goto bt
	}
	aX = aV
bu:
	aY = int32(uint32(aX) >> 2)
	if aY != 0 {
		goto bv
	}
	ch = 0
bw:
	if aY != 0 {
		goto bx
	}
	ci = aX
by:
	if aa != 0 {
		goto bz
	}
	cj = cd | base.B2i32(aR != ce) | cf | cg | ch + base.B2i32(1 < uint32(ci))
bA:
	ck = (aQ^-1)&32 + b8 + cj
	cl = 1
	cm = b9 - cl
	if cm != 0 {
		aP = aP + 4
		aa = aa - cl
		b8 = ck
		b9 = cm
		ca = aQ
		goto bg
	}
	cn = ck
	goto bd
bh:
	aQ = ca
	goto bi
bj:
	cd = cc
	goto bk
bl:
	aT = aS
	goto bm
bn:
	cf = 8
	goto bo
bp:
	aV = aU
	goto bq
br:
	cg = 4
	goto bs
bt:
	aX = aW
	goto bu
bv:
	ch = 2
	goto bw
bx:
	ci = aY
	goto by
bz:
	cj = cb
	goto bA
be:
	co = cn
	goto bf
Q:
	a7 = 0
	goto t
R:
	cr = cq
	goto S
T:
	a1 = a0
	goto U
V:
	cs = 8
	goto W
X:
	a3 = a2
	goto Y
Z:
	ct = 4
	goto aa
ab:
	a5 = a4
	goto ac
ad:
	cu = 2
	goto ae
af:
	cv = a6
	goto ag
ah:
	y = 726
	z = 122
	A = c
	goto e
ai:
	Fn14406(m, c)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	s = 0
	goto r
F:
	y = 740
	z = Y
	A = s
	goto e
G:
	y = 757
	z = 524291
	A = s
	goto e
I:
	Fn14853(m, f)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+8))
	if ey != 0 {
		G = D
		ac = p
		ad = q
		ae = x
		af = b
		ag = s
		ah = t
		goto i
	}
	cz = 0
	ez = Fn14865(m, D, cz, cz)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 1 {
		G = D
		ac = p
		ad = q
		ae = x
		af = b
		ag = s
		ah = t
		goto i
	}
	bb = D
	bc = p
	bd = q
	be = x
	bf = b
	bg = s
	bh = t
	goto l
H:
	G = f
	ac = p
	ad = q
	ae = x
	af = b
	ag = s
	ah = t
	goto i
E:
	Fn15026(m)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn15027(m, 8990280, 856, 8516427)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cP = 0
	Fn15028(m, 16, 524304, cP, cP)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	return 0
}
func Fn17576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var c3, b, c, v, w, V, W, f, R, o, X, Y, Z, aa, x, S int32
	var g, ab, ac, y, ad, ae, af, ag, ah, z, ai, aj, A, ak, al, am int32
	var an, B, ao, ap, aq, ar, r, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, j, d, aK, c4, aL, aM, aN int32
	var c5, aO, aP, aQ, c6, aR, aS, aT, c7, aU, aV, aW, c8, aX, aY, aZ int32
	var a0, c9, a1, a2, a3, a4, da, a5, a6, a7, a8, db, a9, ba, bb, k int32
	var dc, s, dd, q, bc, de, bd, be, df, bf, bg, dg, bh, bi, bj, bk int32
	var dh, bl, bm, di, bn, bo, dj, bp, bq, br, dk, bs, dl, bt, bu, dm int32
	var dn, bv, do, bw, dp, bx, dq, by, dr, ds, dt, du, dv, C, D, bz int32
	var bA, bB, h, T, p, bC, bD, bE, bF, E, U, i, bG, bH, F, bI int32
	var bJ, bK, bL, bM, G, bN, bO, H, bP, bQ, bR, bS, I, bT, bU, bV int32
	var bW, t, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, l, e, cf, dw, cg, ch, ci, dx, cj, ck, cl, dy int32
	var cm, cn, co, dz, cp, cq, cr, dA, cs, ct, cu, cv, dB, cw, cx, cy int32
	var cz, dC, cA, cB, cC, cD, dD, u, cE, J, dE, cF, dF, cG, cH, dG int32
	var dH, cI, dI, cJ, dJ, cK, dK, cL, dL, dM, dN, dO, dP, K, L, n int32
	var dQ, N, dR, O, cM, dS, cN, cO, dT, cP, cQ, dU, cR, cS, cT, cU int32
	var dV, cV, cW, dW, cX, cY, dX, cZ, c0, c1, c2, P, Q int32
	c3 = m.G0
	b = c3 - 32
	m.G0 = b
	if l2 <= 64 {
		goto F
	}
G:
	m.G0 = b + 32
	return
F:
	c = int32(uint32(l2+7) >> 3)
	v = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l7)))
	if l8 != 0 {
		goto H
	}
	if uint32(l3) < uint32(c) {
		P = v
		Q = w
		goto a
	}
	bA = 8
	bB = base.I32_div_s(l2, bA)
	h = l2 - bB<<3
	if h != 0 {
		goto I
	}
	T = bA
J:
	p = 8 - h
	bC = c - 1
	bD = l0
	bE = l1
	bF = l3
	E = v
	U = w
K:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	i = b + 24
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = 4
	bI = 252645135
	bJ = (bG ^ int32(uint32(bH)>>(uint(F)%32))) & bI
	bK = bJ<<(uint(F)%32) ^ bH
	bL = 65535
	bM = bG ^ bJ
	G = 16
	bN = bK&bL ^ int32(uint32(bM)>>(uint(G)%32))
	bO = bN ^ bK
	H = 2
	bP = bN<<(uint(G)%32) ^ bM
	bQ = 858993459
	bR = (int32(uint32(bO)>>(uint(H)%32)) ^ bP) & bQ
	bS = bR ^ bP
	I = 8
	bT = bR<<(uint(H)%32) ^ bO
	bU = 16711935
	bV = (int32(uint32(bS)>>(uint(I)%32)) ^ bT) & bU
	bW = bV ^ bT
	t = 1
	bX = bV<<(uint(I)%32) ^ bS
	bY = 1431655765
	bZ = (int32(uint32(bW)>>(uint(t)%32)) ^ bX) & bY
	*(*int32)(unsafe.Add(a, uint32(i))) = bZ ^ bX
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bZ<<(uint(t)%32) ^ bW
	Fn17569(m, i, l4, t)
	a = m.M
	Fn17569(m, i, l5, 0)
	a = m.M
	Fn17569(m, i, l6, t)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b2 = (b0 ^ int32(uint32(b1)>>(uint(t)%32))) & bY
	b3 = b2 ^ b0
	b4 = b2<<(uint(t)%32) ^ b1
	b5 = (int32(uint32(b3)>>(uint(I)%32)) ^ b4) & bU
	b6 = b5 ^ b4
	b7 = b5<<(uint(I)%32) ^ b3
	b8 = (int32(uint32(b6)>>(uint(H)%32)) ^ b7) & bQ
	b9 = b8<<(uint(H)%32) ^ b6
	ca = b7 ^ b8
	cb = b9&bL ^ int32(uint32(ca)>>(uint(G)%32))
	cc = cb ^ b9
	cd = cb<<(uint(G)%32) ^ ca
	ce = (int32(uint32(cc)>>(uint(F)%32)) ^ cd) & bI
	*(*int32)(unsafe.Add(a, uint32(i))) = ce ^ cd
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ce<<(uint(F)%32) ^ cc
	l = bD + c
	e = 0
	switch bC {
	case 0:
		cA = e
		cB = l
		cC = e
		goto b
	case 1:
		cw = e
		cx = l
		cy = e
		goto c
	case 2:
		cs = e
		ct = l
		cu = e
		goto d
	case 3:
		cp = e
		cq = l
		goto e
	case 4:
		cm = e
		cn = l
		goto f
	case 5:
		cj = e
		ck = l
		goto g
	case 6:
		cg = e
		ch = l
		goto h
	case 7:
		goto L
	default:
		u = e
		cE = l
		J = e
	}
M:
	if l2 == 32 {
		goto N
	}
	if base.B2i32(l2 != 64) == 0 {
		K = u
		L = J
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if T != 0 {
		goto O
	}
P:
	if h != 0 {
		goto Q
	}
R:
	dO = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = dO
	L = dP
i:
	n = bE + c
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = dQ ^ J
	dR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = dR ^ u
	switch bC {
	case 0:
		cZ = n
		goto j
	case 1:
		cX = n
		goto k
	case 2:
		cV = n
		goto l
	case 3:
		cT = n
		goto m
	case 4:
		cR = n
		goto n
	case 5:
		cP = n
		goto o
	case 6:
		cN = n
		goto p
	case 7:
		goto S
	default:
		c1 = n
	}
T:
	c2 = bF - c
	if uint32(c) <= uint32(c2) {
		bD = cE + c
		bE = c1 + c
		bF = c2
		E = L
		U = K
		goto K
	}
	P = L
	Q = K
a:
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l7))) = Q
	goto G
H:
	if uint32(l3) < uint32(c) {
		P = v
		Q = w
		goto a
	}
	V = 8
	W = base.I32_div_s(l2, V)
	f = l2 - W<<3
	if f != 0 {
		goto U
	}
	R = V
V:
	o = 8 - f
	X = c - 1
	Y = l0
	Z = l1
	aa = l3
	x = v
	S = w
W:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	g = b + 24
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	y = 4
	ad = 252645135
	ae = (ab ^ int32(uint32(ac)>>(uint(y)%32))) & ad
	af = ae<<(uint(y)%32) ^ ac
	ag = 65535
	ah = ab ^ ae
	z = 16
	ai = af&ag ^ int32(uint32(ah)>>(uint(z)%32))
	aj = ai ^ af
	A = 2
	ak = ai<<(uint(z)%32) ^ ah
	al = 858993459
	am = (int32(uint32(aj)>>(uint(A)%32)) ^ ak) & al
	an = am ^ ak
	B = 8
	ao = am<<(uint(A)%32) ^ aj
	ap = 16711935
	aq = (int32(uint32(an)>>(uint(B)%32)) ^ ao) & ap
	ar = aq ^ ao
	r = 1
	as = aq<<(uint(B)%32) ^ an
	at = 1431655765
	au = (int32(uint32(ar)>>(uint(r)%32)) ^ as) & at
	*(*int32)(unsafe.Add(a, uint32(g))) = au ^ as
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = au<<(uint(r)%32) ^ ar
	Fn17569(m, g, l4, r)
	a = m.M
	Fn17569(m, g, l5, 0)
	a = m.M
	Fn17569(m, g, l6, r)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = (av ^ int32(uint32(aw)>>(uint(r)%32))) & at
	ay = ax ^ av
	az = ax<<(uint(r)%32) ^ aw
	aA = (int32(uint32(ay)>>(uint(B)%32)) ^ az) & ap
	aB = aA ^ az
	aC = aA<<(uint(B)%32) ^ ay
	aD = (int32(uint32(aB)>>(uint(A)%32)) ^ aC) & al
	aE = aD<<(uint(A)%32) ^ aB
	aF = aC ^ aD
	aG = aE&ag ^ int32(uint32(aF)>>(uint(z)%32))
	aH = aG ^ aE
	aI = aG<<(uint(z)%32) ^ aF
	aJ = (int32(uint32(aH)>>(uint(y)%32)) ^ aI) & ad
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ ^ aI
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aJ<<(uint(y)%32) ^ aH
	j = Y + c
	d = 0
	switch X {
	case 0:
		a5 = j
		a6 = d
		a7 = d
		goto q
	case 1:
		a1 = j
		a2 = d
		a3 = d
		goto r
	case 2:
		aX = j
		aY = d
		aZ = d
		goto s
	case 3:
		aU = j
		aV = d
		goto t
	case 4:
		aR = j
		aS = d
		goto u
	case 5:
		aO = j
		aP = d
		goto v
	case 6:
		aL = j
		aM = d
		goto w
	case 7:
		goto X
	default:
		a9 = j
		ba = d
		bb = d
	}
Y:
	k = Z + c
	dc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = dc ^ bb
	dd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = dd ^ ba
	switch X {
	case 0:
		bp = k
		goto x
	case 1:
		bn = k
		goto y
	case 2:
		bl = k
		goto z
	case 3:
		bj = k
		goto A
	case 4:
		bh = k
		goto B
	case 5:
		bf = k
		goto C
	case 6:
		bd = k
		goto D
	case 7:
		goto Z
	default:
		br = k
	}
aa:
	if l2 == 32 {
		goto ab
	}
	if base.B2i32(l2 != 64) == 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if R != 0 {
		goto ad
	}
ae:
	if f != 0 {
		goto af
	}
ag:
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = du
	D = dv
E:
	bz = aa - c
	if uint32(c) <= uint32(bz) {
		Y = a9 + c
		Z = br + c
		aa = bz
		x = D
		S = C
		goto W
	}
	P = D
	Q = C
	goto a
U:
	R = 9
	goto V
q:
	a8 = a5 - 1
	db = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	a9 = a8
	ba = a7 | db
	bb = a6
	goto Y
r:
	a4 = a1 - 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = a4
	a6 = a3
	a7 = da<<8 | a2
	goto q
s:
	a0 = aX - 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a1 = a0
	a2 = c9<<16 | aY
	a3 = aZ
	goto r
t:
	aW = aU - 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = aW
	aY = c8 << 24
	aZ = aV
	goto s
u:
	aT = aR - 1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	aU = aT
	aV = aS | c7
	goto t
v:
	aQ = aO - 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aR = aQ
	aS = c6<<8 | aP
	goto u
w:
	aN = aL - 1
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	aO = aN
	aP = c5<<16 | aM
	goto v
X:
	aK = j - 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aL = aK
	aM = c4 << 24
	goto w
x:
	bq = bp - 1
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(q)
	br = bq
	goto aa
y:
	bo = bn - 1
	dj = int32(uint32(q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(dj)
	bp = bo
	goto x
z:
	bm = bl - 1
	di = int32(uint32(q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(di)
	bn = bm
	goto y
A:
	bk = bj - 1
	dh = int32(uint32(q) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(dh)
	bl = bk
	goto z
B:
	bi = bh - 1
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(s)
	bj = bi
	goto A
C:
	bg = bf - 1
	dg = int32(uint32(s) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(dg)
	bh = bg
	goto B
D:
	be = bd - 1
	df = int32(uint32(s) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(df)
	bf = be
	goto C
Z:
	bc = k - 1
	de = int32(uint32(s) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(de)
	bd = bc
	goto D
ab:
	C = x
	D = q
	goto E
ac:
	C = q
	D = s
	goto E
ad:
	base.MemoryCopy(m, b, W+b, R)
	goto ae
af:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dl = int32(int64(dk<<(uint(f)%32)) | int64(int32(uint32(bs)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dl)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	dm = int32(int64(bt<<(uint(f)%32)) | int64(int32(uint32(bu)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dm)
	dn = int32(int64(bs<<(uint(f)%32)) | int64(int32(uint32(bt)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(dn)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	do = int32(int64(bu<<(uint(f)%32)) | int64(int32(uint32(bv)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(do)
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	dp = int32(int64(bv<<(uint(f)%32)) | int64(int32(uint32(bw)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dp)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	dq = int32(int64(bw<<(uint(f)%32)) | int64(int32(uint32(bx)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(dq)
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	dr = int32(int64(bx<<(uint(f)%32)) | int64(int32(uint32(by)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(dr)
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	dt = int32(int64(by<<(uint(f)%32)) | int64(int32(uint32(ds)>>(uint(o)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(dt)
	goto ag
I:
	T = 9
	goto J
b:
	cD = cB - 1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	u = cA | dD
	cE = cD
	J = cC
	goto M
c:
	cz = cx - 1
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	cA = dC<<8 | cw
	cB = cz
	cC = cy
	goto b
d:
	cv = ct - 1
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	cw = dB<<16 | cs
	cx = cv
	cy = cu
	goto c
e:
	cr = cq - 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	cs = dA << 24
	ct = cr
	cu = cp
	goto d
f:
	co = cn - 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	cp = cm | dz
	cq = co
	goto e
g:
	cl = ck - 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	cm = dy<<8 | cj
	cn = cl
	goto f
h:
	ci = ch - 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	cj = dx<<16 | cg
	ck = ci
	goto g
L:
	cf = l - 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	cg = dw << 24
	ch = cf
	goto h
N:
	K = E
	L = u
	goto i
O:
	base.MemoryCopy(m, b, bB+b, T)
	goto P
Q:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	dF = int32(int64(dE<<(uint(h)%32)) | int64(int32(uint32(cF)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	dG = int32(int64(cG<<(uint(h)%32)) | int64(int32(uint32(cH)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dG)
	dH = int32(int64(cF<<(uint(h)%32)) | int64(int32(uint32(cG)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(dH)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	dI = int32(int64(cH<<(uint(h)%32)) | int64(int32(uint32(cI)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dI)
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	dJ = int32(int64(cI<<(uint(h)%32)) | int64(int32(uint32(cJ)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(dJ)
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	dK = int32(int64(cJ<<(uint(h)%32)) | int64(int32(uint32(cK)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(dK)
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	dL = int32(int64(cK<<(uint(h)%32)) | int64(int32(uint32(cL)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(dL)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	dN = int32(int64(cL<<(uint(h)%32)) | int64(int32(uint32(dM)>>(uint(p)%32))))
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(dN)
	goto R
j:
	c0 = cZ - 1
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(O)
	c1 = c0
	goto T
k:
	cY = cX - 1
	dX = int32(uint32(O) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(dX)
	cZ = cY
	goto j
l:
	cW = cV - 1
	dW = int32(uint32(O) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(dW)
	cX = cW
	goto k
m:
	cU = cT - 1
	dV = int32(uint32(O) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(dV)
	cV = cU
	goto l
n:
	cS = cR - 1
	*(*uint8)(unsafe.Add(a, uint32(cS))) = uint8(N)
	cT = cS
	goto m
o:
	cQ = cP - 1
	dU = int32(uint32(N) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(dU)
	cR = cQ
	goto n
p:
	cO = cN - 1
	dT = int32(uint32(N) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(dT)
	cP = cO
	goto o
S:
	cM = n - 1
	dS = int32(uint32(N) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(dS)
	cN = cM
	goto p
}
func Fn19668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ao, bE, b, bF, ap, bG, aq, ar, J, bH, bI, bJ, as, bK, bL, bM int32
	var bN, bO, bP, at, bQ, bR, au, bS, bT, bU, bV, bW, av, bX, aw, bY int32
	var bZ, b0, b1, b2, ax, b3, ay, b4, b5, b6, b7, b8, az, b9, aA, ca int32
	var cb, cc, cd, ce, aB, cf, i, cg, K, aC, j, ch, ci, cj, ck, e int32
	var cl, cm, L, cn, co, v, cp, cq, N, cr, aD, cs, ct, cu, cv, cw int32
	var cx, cy, f, cz, cA, w, aE, x, O, cB, P, cC, aF, aG, cD, aH int32
	var cE, y, Q, cF, R, cG, aI, aJ, cH, aK, z, S, cI, T, cJ, aL int32
	var aM, cK, aN, cL, A, U, cM, V, cN, aO, aP, cO, aQ, cP, cQ, cR int32
	var cS, cT, cU, aR, cV, cW, aS, cX, cY, cZ, c0, c1, c2, c3, aT, c4 int32
	var c5, c6, c7, c8, c9, da, db, aU, dc, dd, de, df, aV, dg, dh, di int32
	var dj, dk, dl, dm, aW, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var W, l, dy, p, aX, dz, dA, dB, dC, aY, dD, g, dE, X, dF, aZ int32
	var a0, B, a1, dG, dH, dI, dJ, a2, Y, dK, a3, Z, a4, aa, dL, a5 int32
	var dM, dN, dO, ab, dP, ac, a6, dQ, n, a7, C, dR, dS, dT, ad, dU int32
	var dV, c, k, dW, u, a8, q, a9, dX, ba, bb, D, bc, bd, be, E int32
	var ae, af, dY, ag, dZ, r, bf, s, bg, d0, bh, bi, F, bj, bk, bl int32
	var G, ah, ai, d1, aj, d2, bm, t, bn, d3, bo, bp, H, bq, br, bs int32
	var I, ak, al, d4, am, d5, d, bt, bu, bv, d6, bw, an, bx, d7, d8 int32
	var by, bz, bA, d9, bB, ea, eb, o, bC, ec, ed, ee, ef, h int32
	var bD, eg, eh, ei, ej, ek, el, em int64
	_, _, _, _, _, _, _, _ = dj, dt, dv, dZ, d2, d5, d7, ea
	ao = 0
	bE = m.G0
	b = bE + -64
	m.G0 = b
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch bF {
	case 0:
		goto w
	case 1:
		goto x
	default:
		h = ao
	}
d:
	m.G0 = b - -64
	return h
x:
	dx = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	eg = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eg
	eh = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eh
	ei = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ei
	ej = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ej
	ek = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ek
	el = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = el
	em = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b))) = em
	W = l0 + 20
	l = l0 + 12
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = dy
y:
	if p == 0 {
		goto z
	}
	g = 0
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dE == 46 {
		d = g
		goto c
	}
	X = Fn28022(m, W)
	a = m.M
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if dF != 0 {
		goto A
	}
	n = p
B:
	a7 = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if dR != 0 {
		goto C
	}
	ad = a7
D:
	dU = Fn28022(m, C)
	a = m.M
	dV = Fn28022(m, n)
	a = m.M
	c = dU - ad + dV + 2
	k = Fn15906(m, c, 8986249, 602)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if k == 0 {
		h = a7
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = 0
	if c == a8 {
		goto E
	}
	q = a8
F:
	a9 = k + q
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if dX == 0 {
		goto G
	}
	ba = q + 1
	if c != ba {
		q = ba
		goto F
	}
	ag = u
j:
	dZ = Fn28022(m, ag)
	a = m.M
	if ad != 0 {
		goto H
	}
	r = 9216739
I:
	bf = 0
	if c == bf {
		goto J
	}
	s = bf
K:
	bg = k + s
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if d0 == 0 {
		goto L
	}
	bh = s + 1
	if c != bh {
		s = bh
		goto K
	}
	aj = r
k:
	d2 = Fn28022(m, aj)
	a = m.M
	bm = 0
	if c == bm {
		goto M
	}
	t = bm
N:
	bn = k + t
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if d3 == 0 {
		goto O
	}
	bo = t + 1
	if c != bo {
		t = bo
		goto N
	}
	am = n
l:
	d5 = Fn28022(m, am)
	a = m.M
	d = k
c:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bt != 0 {
		goto P
	}
	bu = 0
Q:
	if bu == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if bv != 0 {
		goto S
	}
	bw = Fn28046(m, 1, 4104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw == 0 {
		goto T
	}
	an = Fn27814(m, bt)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = an
	if an != 0 {
		bz = an
		goto m
	}
	d7 = 25711524
	d8 = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn28045(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[6])) = d8
	by = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	o = by
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bC
	if o != 0 {
		goto n
	}
	if bC != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
n:
	if d == 0 {
		p = o
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	ec = Fn28022(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ec
	ed = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, b, l2)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	Fn15908(m, d, 8986249, 724)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	h = ed
	goto d
w:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap == 0 {
		goto U
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = bG
V:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar == 0 {
		goto W
	}
	aU = ar
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	dc = Fn14975(m, aU, b)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		goto Y
	}
	h = 0
	goto d
U:
	aq = 0
	goto V
Y:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14997(m, dh, l3, l4)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = Fn15030(m)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = Fn14961(m, dl, dm)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dp = Fn14315(m, do)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		goto o
	}
	dr = Fn15019(m)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr != 503841036 {
		goto o
	}
	dt = Fn15031(m)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	h = aW
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
	h = 0
	goto d
p:
	Fn15026(m)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn15027(m, 8986249, 541, 8520548)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	aV = 0
	Fn15028(m, 57, 524348, aV, aV)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto b
W:
	J = Fn14988(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J
	if J == 0 {
		goto Z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bM = Fn14965(m, J, bL)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		goto aa
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch bR - 3 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	default:
		i = ao
	}
f:
	cg = *(*int32)(unsafe.Add(a, _consts[47]))
	if cg != 0 {
		goto af
	}
ag:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c0 = Fn14971(m, cY, aq, cZ)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		goto ah
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c6 = Fn14974(m, c5, 13837)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == 0 {
		goto p
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c9 = Fn14976(m, c8, 13838)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = db
	goto X
a:
	return 0
Z:
	Fn15026(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn15027(m, 8986249, 410, 8520548)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	as = 0
	Fn15028(m, 57, 524348, as, as)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
aa:
	Fn15026(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn15027(m, 8986249, 417, 8520548)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	at = 0
	Fn15028(m, 57, 524348, at, at)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
ae:
	aA = 8443599
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cb = Fn14966(m, ca, aA)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		i = aA
		goto f
	}
	Fn15026(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn15027(m, 8986249, 465, 8520548)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aB = 0
	Fn15028(m, 57, 524348, aB, aB)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
ad:
	ay = 8796736
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b5 = Fn14966(m, b4, ay)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		i = ay
		goto f
	}
	Fn15026(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn15027(m, 8986249, 457, 8520548)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	az = 0
	Fn15028(m, 57, 524348, az, az)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto b
ac:
	aw = 8637537
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bZ = Fn14966(m, bY, aw)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		i = aw
		goto f
	}
	Fn15026(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn15027(m, 8986249, 449, 8520548)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ax = 0
	Fn15028(m, 57, 524348, ax, ax)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
ab:
	au = 8639068
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = Fn14966(m, bS, au)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		i = au
		goto f
	}
	Fn15026(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Fn15027(m, 8986249, 432, 8520548)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	av = 0
	Fn15028(m, 57, 524348, av, av)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto b
af:
	K = 23722112
ai:
	aC = 0
	j = Fn14981(m, aC, K, aC)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if j == 0 {
		goto aj
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = m.G0
	e = ck - 48
	m.G0 = e
	if j == 0 {
		goto ak
	}
	co = *(*int32)(unsafe.Add(a, uint32(j)+24))
	v = m.T0[co].(func(*base.Module, int32) int32)(m, cj)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if v == 0 {
		goto al
	}
	if i == 0 {
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if cq == 0 {
		goto g
	}
	N = 0
	if i == N {
		aD = N
		goto am
	}
	cr = Fn28022(m, i)
	a = m.M
	aD = cr
am:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8803039
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bD
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bD
	cs = *(*int32)(unsafe.Add(a, uint32(j)+40))
	ct = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, v, e)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct != 0 {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)+28))
	m.T0[cv].(func(*base.Module, int32))(m, v)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	f = N
h:
	m.G0 = e + 48
	Fn14980(m, j)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	if f == 0 {
		goto an
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = cA
ao:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aE == 0 {
		goto q
	}
	x = w
	O = aE
ap:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	P = Fn15868(m, cB)
	a = m.M
	cC = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	aF = Fn15868(m, cC)
	a = m.M
	if P != aF {
		aH = aF
		goto aq
	}
	aG = 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cD != 0 {
		x = x + aG
		O = O + aG
		goto ap
	}
	aH = P
aq:
	if P-aH == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = cE
	Q = 9078472
ar:
	cF = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	R = Fn15868(m, cF)
	a = m.M
	cG = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aI = Fn15868(m, cG)
	a = m.M
	if R != aI {
		aK = aI
		goto as
	}
	aJ = 1
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cH != 0 {
		y = y + aJ
		Q = Q + aJ
		goto ar
	}
	aK = R
as:
	if R-aK != 0 {
		goto i
	}
	z = w
	S = 8617654
at:
	cI = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	T = Fn15868(m, cI)
	a = m.M
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aL = Fn15868(m, cJ)
	a = m.M
	if T != aL {
		aN = aL
		goto au
	}
	aM = 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cK != 0 {
		z = z + aM
		S = S + aM
		goto at
	}
	aN = T
au:
	if T-aN != 0 {
		goto i
	}
q:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cL != 7 {
		goto av
	}
aw:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cQ = Fn14970(m, cP, f)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		goto r
	}
	Fn14968(m, f)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn15027(m, 8986249, 522, 8520548)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aR = 0
	Fn15028(m, 57, 524348, aR, aR)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto b
aj:
	Fn14980(m, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	goto b
ak:
	Fn15026(m)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn15027(m, 8988405, 237, 8426085)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 60, 786690, L, L)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	f = L
	goto h
al:
	f = 0
	goto h
g:
	cx = Fn14967(m, j, v)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	f = cx
	goto h
an:
	w = 0
	goto ao
r:
	aS = K + 16
	cX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cX != 0 {
		K = aS
		goto ai
	}
	goto ag
i:
	Fn14968(m, f)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto r
av:
	A = w
	U = 8425754
ax:
	cM = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	V = Fn15868(m, cM)
	a = m.M
	cN = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aO = Fn15868(m, cN)
	a = m.M
	if V != aO {
		aQ = aO
		goto ay
	}
	aP = 1
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if cO != 0 {
		A = A + aP
		U = U + aP
		goto ax
	}
	aQ = V
ay:
	if V-aQ == 0 {
		goto i
	}
	goto aw
ah:
	Fn15026(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn15027(m, 8986249, 529, 8520548)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aT = 0
	Fn15028(m, 57, 524348, aT, aT)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
o:
	dv = Fn15033(m)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	h = aW
	goto d
z:
	aX = 0
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dz != 0 {
		h = aX
		goto d
	}
	Fn15026(m)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn15027(m, 8986249, 694, 8394956)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aY = 0
	Fn15028(m, 2, dC, aY, aY)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	h = aX
	goto d
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 6 < uint32(aZ) {
		d = g
		goto c
	}
	if int32(1)<<(uint(aZ)%32)&97 == 0 {
		d = g
		goto c
	}
	a0 = 0
	if X == a0 {
		goto az
	}
	B = a0
aA:
	a1 = p + B
	dG = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	dH = Fn15868(m, dG)
	a = m.M
	dI = int32(*(*int8)(unsafe.Add(a, uint32(W+B))))
	dJ = Fn15868(m, dI)
	a = m.M
	a2 = dH - dJ
	if a2 != 0 {
		Z = a2
		goto s
	}
	Y = 0
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if dK == Y {
		Z = Y
		goto s
	}
	a3 = B + 1
	if uint32(a3) < uint32(X) {
		B = a3
		goto aA
	}
	Z = Y
s:
	a4 = Z
aB:
	if a4 != 0 {
		d = g
		goto c
	}
	aa = p + X
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dL != 46 {
		d = g
		goto c
	}
	a5 = aa + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if dM == 114 {
		goto aC
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if dO == 6 {
		d = g
		goto c
	}
	ab = a5
aD:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 9 < uint32((dP-48)&255) {
		d = g
		goto c
	}
	ac = ab + 1
aE:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if uint32((a6-48)&255) < 10 {
		ac = ac + 1
		goto aE
	}
	if a6&255 != 0 {
		d = g
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = dQ
	goto B
az:
	a4 = 0
	goto aB
aC:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	switch dN {
	case 0, 6:
		ab = aa + 2
		goto aD
	default:
		d = g
		goto c
	}
C:
	dS = Fn28022(m, C)
	a = m.M
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS+C-1))))
	ad = base.B2i32(dT == 47)
	goto D
E:
	ag = u
	goto j
G:
	if q == c-1 {
		goto aF
	}
	bb = k + q
	D = 0
aG:
	bc = D + bb
	bd = u + D
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be == 0 {
		goto aH
	}
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(be)
	E = D + 1
	if q^-1+c != E {
		D = E
		goto aG
	}
	ae = u + E
	af = E + bb
t:
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(dY)
	ag = ae
	goto j
aF:
	ae = u
	af = a9
	goto t
aH:
	ae = bd
	af = bc
	goto t
H:
	r = 9357320
	goto I
J:
	aj = r
	goto k
L:
	if s == c-1 {
		goto aI
	}
	bi = k + s
	F = 0
aJ:
	bj = F + bi
	bk = r + F
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if bl == 0 {
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(bl)
	G = F + 1
	if s^-1+c != G {
		F = G
		goto aJ
	}
	ah = r + G
	ai = G + bi
u:
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(d1)
	aj = ah
	goto k
aI:
	ah = r
	ai = bg
	goto u
aK:
	ah = bk
	ai = bj
	goto u
M:
	am = n
	goto l
O:
	if t == c-1 {
		goto aL
	}
	bp = k + t
	H = 0
aM:
	bq = H + bp
	br = n + H
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if bs == 0 {
		goto aN
	}
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(bs)
	I = H + 1
	if t^-1+c != I {
		H = I
		goto aM
	}
	ak = n + I
	al = I + bp
v:
	d4 = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(d4)
	am = ak
	goto l
aL:
	ak = n
	al = bn
	goto v
aN:
	ak = br
	al = bq
	goto v
P:
	bu = l
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[6])) = 28
	o = 0
	goto e
m:
	bA = Fn27765(m, bz)
	a = m.M
	if bA == 0 {
		goto aO
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	bB = 4
	ea = Fn15923(m, d9+bB, bA+9, 4097)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	o = eb + bB
	goto e
S:
	d6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bz = d6
	goto m
T:
	*(*int32)(unsafe.Add(a, _consts[6])) = 48
	o = 0
	goto e
aO:
	o = 0
	goto e
}
func Fn20030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if k == 23767432 {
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
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32, int64) int32)(m, d, 23767520, 28, 0)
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
	Fn20033(m, bK)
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
	ce = Fn20029(m, l0, ap)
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
	Fn20033(m, aJ)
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
	P = 23767432
	if B == P {
		Q = P
		goto v
	}
	goto i
w:
	aQ = *(*int32)(unsafe.Add(a, _consts[48]))
	if aQ != 0 {
		goto W
	}
X:
	aY = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[aY].(func(*base.Module, int32))(m, C)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto x
W:
	aR = *(*int32)(unsafe.Add(a, _consts[50]))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 25704416
	aV = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aV - aS
	aW = 25704452
	aX = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = aX - 1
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
	a0 = *(*int32)(unsafe.Add(a, _consts[48]))
	if a0 != 0 {
		goto ab
	}
ac:
	a8 = *(*int32)(unsafe.Add(a, _consts[49]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[50]))
	a2 = m.T0[a1].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 25704416
	a5 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = a5 - a2
	a6 = 25704452
	a7 = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = a7 - 1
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
	bZ = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn20185(m, I, b5)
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
func Fn20297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, u, j, d, b, v, w, x, y, z, A, B, C, D, E int32
	var F, G, H, I, J, K, L, k, g, l, N, O, P, Q, R, S int32
	var T, U, V, W, e, n, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, f, o, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, p, ax, ay, q, h, r, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, i, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = G, I, R, T, Y, ae, ag, al, ar, at, aD, aF, aU, aW
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Fn20298(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+67)))
	if u != 0 {
		goto h
	}
i:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ay != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if q == 0 {
		goto c
	}
	h = q
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	az = *(*int32)(unsafe.Add(a, _consts[48]))
	if az != 0 {
		goto k
	}
l:
	aH = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[aH].(func(*base.Module, int32))(m, h)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if r != 0 {
		h = r
		goto j
	}
c:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if c != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	return
a:
	return
h:
	j = 0
o:
	d = l1 + 72 + j*88
	b = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if b == 0 {
		goto b
	}
	if l0 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(v) <= uint32(b) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(w) <= uint32(b) {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(y) {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k != 0 {
		goto q
	}
r:
	e = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if e != 0 {
		goto s
	}
t:
	f = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if f != 0 {
		goto u
	}
v:
	base.MemoryFill(m, d, int32(0), int32(88))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	p = j + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+67)))
	if uint32(p) < uint32(ax) {
		j = p
		goto o
	}
	goto i
d:
	C = *(*int32)(unsafe.Add(a, _consts[48]))
	if C != 0 {
		goto w
	}
x:
	K = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[K].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if A == 0 {
		goto d
	}
	Fn19923(m, l0, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
p:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
w:
	D = *(*int32)(unsafe.Add(a, _consts[50]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 25704416
	H = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = H - E
	I = 25704452
	J = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = J - 1
	goto x
q:
	g = k
y:
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = *(*int32)(unsafe.Add(a, _consts[48]))
	if N != 0 {
		goto z
	}
A:
	V = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[V].(func(*base.Module, int32))(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto y
	}
	goto r
z:
	O = *(*int32)(unsafe.Add(a, _consts[50]))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 25704416
	S = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = S - P
	T = 25704452
	U = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = U - 1
	goto A
s:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 0 {
		goto B
	}
C:
	aa = *(*int32)(unsafe.Add(a, _consts[48]))
	if aa != 0 {
		goto D
	}
E:
	ai = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[ai].(func(*base.Module, int32))(m, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto t
B:
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto C
D:
	ab = *(*int32)(unsafe.Add(a, _consts[50]))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 25704416
	af = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = af - ac
	ag = 25704452
	ah = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = ah - 1
	goto E
u:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		goto F
	}
G:
	an = *(*int32)(unsafe.Add(a, _consts[48]))
	if an != 0 {
		goto H
	}
I:
	av = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[av].(func(*base.Module, int32))(m, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto v
F:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+4))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto G
H:
	ao = *(*int32)(unsafe.Add(a, _consts[50]))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 25704416
	as = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = as - ap
	at = 25704452
	au = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = au - 1
	goto I
k:
	aA = *(*int32)(unsafe.Add(a, _consts[50]))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = 25704416
	aE = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aE - aB
	aF = 25704452
	aG = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = aG - 1
	goto l
m:
	if l0 == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aJ) <= uint32(c) {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(aK) <= uint32(c) {
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(aM) {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	return
f:
	aQ = *(*int32)(unsafe.Add(a, _consts[48]))
	if aQ != 0 {
		goto K
	}
L:
	aY = *(*int32)(unsafe.Add(a, _consts[49]))
	m.T0[aY].(func(*base.Module, int32))(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto n
g:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aO == 0 {
		goto f
	}
	Fn19923(m, l0, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	return
J:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	return
K:
	aR = *(*int32)(unsafe.Add(a, _consts[50]))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 25704416
	aV = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aV - aS
	aW = 25704452
	aX = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = aX - 1
	goto L
}
func Fn20790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, O, az, aA, aB, aC, aD, aE, aF, b, aG, P, y, aH, Q, R int32
	var S, T, U, aI, V, W, X, aJ, aK, d, Y, e, Z, p, aa, j int32
	var aL, aM, ab, ac, ad, ae, f, q, aN, af, aO, aP, aQ, r, ag, z int32
	var aR, ah, aS, aT, aU, s, ai, A, aV, aW, aX, aY, k, aj, B, aZ int32
	var a0, a1, a2, l, ak, C, a3, al, a4, a5, a6, t, am, u, a7, a8 int32
	var a9, an, ao, D, ba, bb, bc, bd, n, ap, aq, be, bf, v, bg, bh int32
	var bi, bj, o, ar, as, E, bk, bl, bm, bn, g, F, G, H, bo, bp int32
	var bq, br, h, I, w, bs, bt, bu, at, bv, bw, bx, by, i, J, bz int32
	var au, bA, bB, bC, av, bD, bE, bF, bG, aw, bH, K, bI, bJ, ax, ay int32
	var x, bK, bL, bM, bN, L, bO, N, bP int32
	_, _, _, _, _, _, _, _, _ = aS, aW, a0, a4, bb, be, bl, bp, bw
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto i
	}
	b = O
j:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if y == 0 {
		goto k
	}
	R = y - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(R)
	S = R & 255
	T = *(*int32)(unsafe.Add(a, uint32(c+S<<2)+136))
	if S != 0 {
		goto l
	}
	U = T
m:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+48))
	V = aI + 1
	d = U
	Y = V
	e = V
n:
	Z = 1
	p = Y + Z
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	aa = *(*int32)(unsafe.Add(a, uint32(c)+64))
	j = aa - Z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = j
	Fn20833(m, l0, l2, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn20833(m, l0, l4, e)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l1 == 55 {
		goto o
	}
	ab = 58
p:
	if l1 == 58 {
		goto q
	}
	ac = ab
r:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	ae = ad & 1
	if ae != 0 {
		goto s
	}
	f = l1
t:
	if ad&2 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN <= q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	r = aQ + q*20
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r))) = 52
	ag = q
v:
	switch f - 55 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	case 3:
		goto y
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a3 <= C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	t = a6 + C*20
	am = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(t))) = 9
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if a8 != 0 {
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	an = a9 + ag*20
C:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = u
	if f == 58 {
		goto D
	}
	ao = l5
E:
	if f == 55 {
		goto F
	}
	D = ao
G:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ba <= u {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = bd + u*20
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(n))) = 51
c:
	aq = 0
	be = Fn20544(m, b, 118, aq, p, aq, 9357320, -1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bg <= v {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v + 1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = bj + v*20
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o))) = 58
	as = v
J:
	if l1 != 58 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bk <= E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E + 1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = bn + E*20
	F = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(F)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(F)
d:
	if ae != 0 {
		goto L
	}
	G = 107
M:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bo <= H {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 1
	br = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = br + H*20
	I = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(I)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(I)
O:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+87)))
	if bt != 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	at = bu + as*20
Q:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = w
	bv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bv <= w {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w + 1
	by = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = by + w*20
	J = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(J)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(J)
S:
	bz = *(*int32)(unsafe.Add(a, uint32(P)+8))
	au = Fn20153(m, c, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if au == 0 {
		goto T
	}
	av = au
U:
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+87)))
	if bE == 0 {
		goto V
	}
W:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < K {
		goto X
	}
Y:
	ax = 0
	ay = ax - aa
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+64))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if bK+bL < ax {
		goto Z
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)+72))
	*(*int32)(unsafe.Add(a, uint32(bN+ay<<2))) = K
e:
	if d == 0 {
		goto f
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(L) {
		goto f
	}
	bO = L + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(c+L<<2)+136)) = d
f:
	if e == 0 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(N) {
		goto g
	}
	bP = N + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(c+N<<2)+136)) = e
g:
	return
i:
	az = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if az != 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+80)))
	if aB&8 != 0 {
		goto h
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+27)))
	aD = aC | 128
	*(*uint16)(unsafe.Add(a, uint32(c)+27)) = uint16(aD)
h:
	aE = Fn20115(m, c)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		b = aE
		goto j
	}
a:
	return
l:
	W = 2
	X = y - W
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(X)
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aK = *(*int32)(unsafe.Add(a, uint32(c+X&255<<(uint(W)%32))+136))
	d = T
	Y = aJ
	e = aK
	goto n
k:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	Q = aH + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Q
	U = Q
	goto m
o:
	ab = 57
	goto p
q:
	ac = 56
	goto r
s:
	f = ac
	goto t
u:
	af = 0
	aO = Fn20127(m, b, 52, d, af, af)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ag = aO
	goto v
x:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ <= B {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = a2 + B*20
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l))) = 51
	goto b
w:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV <= A {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = aY + A*20
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k))) = 52
	goto b
y:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(aR <= z) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + 1
		aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
		s = aU + z*20
		ai = 0
		*(*int32)(unsafe.Add(a, uint32(s)+16)) = ai
		*(*int32)(unsafe.Add(a, uint32(s)+12)) = ai
		*(*int32)(unsafe.Add(a, uint32(s)+8)) = l5
		*(*int64)(unsafe.Add(a, uint32(s))) = 9
		goto b
	}
	ah = 0
	aS = Fn20127(m, b, 9, ah, l5, ah)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
ab:
	aW = Fn20127(m, b, 52, e, l5, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
aa:
	a0 = Fn20127(m, b, 51, e, l5, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
z:
	al = 0
	a4 = Fn20127(m, b, 9, al, j, al)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto A
B:
	an = 25704920
	goto C
D:
	ao = j
	goto E
F:
	D = j
	goto G
H:
	bb = Fn20127(m, b, 51, e, D, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto c
I:
	bh = Fn20127(m, b, 58, p, 0, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	as = bh
	goto J
K:
	bl = Fn20127(m, b, f, e, l5, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto d
L:
	G = 108
	goto M
N:
	bp = Fn20127(m, b, G, l3, d, d)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto O
P:
	at = 25704920
	goto Q
R:
	bw = Fn20127(m, b, f, e, l5, d)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto S
T:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	av = bC
	goto U
V:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aw = bF + bG*20
	*(*int32)(unsafe.Add(a, uint32(aw-4))) = av
	bH = 254
	*(*uint8)(unsafe.Add(a, uint32(aw-19))) = uint8(bH)
	goto W
X:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bJ = 128
	*(*uint16)(unsafe.Add(a, uint32(bI+K*20-18))) = uint16(bJ)
	goto Y
Z:
	Fn20684(m, x, b, ay)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn20813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ak = Fn20647(m, K, ah)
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
	aN = Fn28022(m, L)
	a = m.M
	N = aN + 1
	aK = base.I64_extend_i32_u(N)
	if K != 0 {
		goto v
	}
	aQ = Fn19930(m, aK)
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
	aO = Fn19943(m, K, aK)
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
	aT = Fn20127(m, b, 77, 0, h, al)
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
	aX = Fn20127(m, b, P, l, am, am)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto D
E:
	S = 0
	a1 = Fn20127(m, b, 9, S, S, S)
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
	a6 = Fn20116(m, b, T, l, 0, h, f)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ap = a6
	goto J
K:
	aq = 25704920
	goto L
N:
	bf = Fn20127(m, b, 96, l, r, ar)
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
	o = Fn20809(m, l0, t, l1, d, l2, C)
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
	bm = Fn20127(m, b, 82, o, C, 0)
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
	bz = Fn20127(m, b, 51, ay, az, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto c
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bY = Fn20481(m, bX, 0)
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
func Fn21293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn21292(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	if l1 == 1 {
		goto m
	}
	J = Fn21296(m, g, 1, 0, f+12)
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
	aY = Fn19928(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto n
	}
	K = l3 * 24
	L = Fn19930(m, base.I64_extend_i32_u(K))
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
	ae = Fn20107(m, a3)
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
	R = Fn21295(m, l0, float64(0), (bq+1)&255)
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
	bu = Fn21297(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	e = bu
b:
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = Fn21298(m, g, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn21288(m, g)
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
	aK = Fn20109(m, aH, r+8, aI, aJ)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(r)+8))
	m.G0 = r + V
	aL = *(*int32)(unsafe.Add(a, uint32(l4)))
	k = aL
	h = an
e:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	p = 0
	aM = Fn20107(m, k)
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
	F = Fn21294(m, g, h, f+8, f)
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
	w = Fn21295(m, l0, float64(0), 0)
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
	bB = Fn19936(m, v)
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
	a9 = Fn28015(m, a8, 8746355)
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
	bb = Fn19928(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto M
	}
	b = Fn19930(m, base.I64_extend_i32_u(ba+80))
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
	bD = Fn19936(m, B)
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
	bn = Fn20109(m, bk, t+8, bl, bm)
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
func Fn22770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn23711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aA, b, I, aB, aC, aD, J, K, L, N, e, aE, aF, O, l, P int32
	var aG, aH, aI, aJ, aK, f, Q, aL, n, aM, aN, aO, aP, aQ, o, R int32
	var aR, aS, aT, aU, aV, y, aW, aX, c, S, p, T, aY, aZ, a0, a1 int32
	var a2, g, z, U, V, W, X, Y, a3, A, a4, h, a5, a6, a7, a8 int32
	var a9, q, Z, ba, bb, bc, bd, be, bf, bg, bh, B, bi, bj, aa, bk int32
	var bl, bm, ab, ac, r, bn, bo, bp, bq, br, bs, bt, bu, bv, i, C int32
	var ad, ae, af, ag, ah, bw, D, bx, j, by, bz, bA, bB, bC, E, s int32
	var ai, bD, aj, ak, bE, bF, bG, bH, al, t, am, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, u, an, bR, bS, bT, bU, bV, d, bW, bX, bY, bZ int32
	var ao, F, b0, b1, b2, ap, aq, v, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, ar, w, as, cg, ch, ci, cj, ck, cl, G, at int32
	var cm, H, au, cn, av, aw, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var ax, cy, cz, cA, cB, x, ay, cC, cD, cE, cF, cG, k, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, az, cU, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aJ, aP, aU, a1, a8, bd, bg, bs, bu, bB, bE, bL, bP, bU, bX, b8
	_, _, _, _, _, _, _ = ca, cj, cq, cu, cA, cF, cK
	aA = m.G0
	b = aA - 672
	m.G0 = b
	I = Fn23715(m, b+656, l4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch aC {
	case 0:
		L = 9357320
		goto c
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	e = Fn26851(m, 8473587, N, l5)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aF {
		goto e
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+608)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = b + 609
	l = b + 592
	P = 9216739
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	aG = Fn28022(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aJ = Fn25464(m, b+600, aH, aI, l5)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	f = b + 584
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if Q == -1 {
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(Q<<2)+uint32(_consts[54])))
	n = aL
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n == 0 {
		goto t
	}
	aM = Fn28022(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aM
u:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = Fn25464(m, b+600, aN, aO, l5)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	o = b + 576
	R = 9216739
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	aR = Fn28022(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aU = Fn25464(m, b+600, aS, aT, l5)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	y = Fn26851(m, 9133855, 8996467, l5)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = aX
	c = b + 460
	base.MemoryFill(m, c, int32(0), int32(112))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = b + 413
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(S)
	p = b + 396
	T = 9213846
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	aY = Fn28022(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a1 = Fn25464(m, b+404, aZ, a0, b+572)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	g = b + 388
	z = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if z == -1 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U != 0 {
		goto w
	}
	X = -1
	if z < 0 {
		A = X
		goto f
	}
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if Y < 0 {
		A = X
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[55])))
	A = a3 + Y
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[56])))
	h = a4
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h == 0 {
		goto x
	}
	a5 = Fn28022(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a5
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = Fn25464(m, b+404, a6, a7, b+572)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	q = b + 380
	Z = 8469377
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	ba = Fn28022(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bd = Fn25464(m, b+404, bb, bc, b+572)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+404))
	bg = Fn26853(m, y, bf, c, b+572)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = b + 333
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(B)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if bi <= B {
		goto z
	}
	i = b + 316
	C = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
	if C == -1 {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ad != 0 {
		goto B
	}
	ag = -1
	if C < 0 {
		D = ag
		goto h
	}
	ah = int32(*(*int16)(unsafe.Add(a, uint32(l1)+8)))
	if ah < 0 {
		D = ag
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[55])))
	D = bw + ah
h:
	bx = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[56])))
	j = bx
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j == 0 {
		goto C
	}
	by = Fn28022(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = by
D:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bB = Fn25464(m, b+324, bz, bA, l5)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
E:
	E = *(*int32)(unsafe.Add(a, uint32(b)+324))
	s = Fn28022(m, E)
	a = m.M
	if 8 <= s {
		goto F
	}
	ak = s
G:
	bE = Fn25464(m, b+600, E, ak, l5)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bG == 2 {
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bH
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b + 265
	*(*uint16)(unsafe.Add(a, uint32(b)+264)) = uint16(al)
	t = b + 248
	am = 8507219
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	bI = Fn28022(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	bK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bL = Fn25464(m, b+256, bJ, bK, b+312)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+600))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+652))
	bP = Fn25464(m, b+256, bN, bO, b+312)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	u = b + 240
	an = 8615637
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	bR = Fn28022(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bU = Fn25464(m, b+256, bS, bT, b+312)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d = b + 128
	base.MemoryFill(m, d, int32(0), int32(112))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	bX = Fn26853(m, e, bW, d, b+312)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+68)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 24309316
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ao
	F = b + 312
	if F != 0 {
		goto H
	}
I:
	v = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if b3 <= 0 {
		goto J
	}
	Fn26696(m, b - -64)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
K:
	b8 = Fn26722(m, l4+640, b - -64)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = Fn26714(m, b - -64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn26834(m, d)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if cd == 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn25474(m, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
j:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b + 137
	w = b + 56
	as = 8507219
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	cg = Fn28022(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cj = Fn25464(m, b+128, ch, ci, l5)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch cl {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
N:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+600))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+652))
	cu = Fn25464(m, b+128, cs, ct, l5)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cw != 2 {
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if cx == 0 {
		goto b
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 73
	cy = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cA = Fn25464(m, b - -64, cy, cz, l5)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	x = b + 32
	ay = 9214074
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	cC = Fn28022(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cF = Fn25464(m, b - -64, cD, cE, l5)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	k = b + 24
	*(*int32)(unsafe.Add(a, uint32(k))) = l3
	if l3 == 0 {
		goto O
	}
	cH = Fn28022(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = cH
P:
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cK = Fn25464(m, b - -64, cI, cJ, l5)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn26855(m, e, cM, I, b+256)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if cO == 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn25474(m, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn26855(m, e, cR, I, b - -64)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cT != 1 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az <= 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = az
l:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if cU != 0 {
		goto Q
	}
R:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+332)))
	if cX != 0 {
		goto S
	}
T:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+412)))
	if c0 != 0 {
		goto U
	}
V:
	Fn26834(m, c)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if y != 0 {
		goto W
	}
X:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+608)))
	if c5 == 0 {
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	Fn25474(m, c6)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
e:
	if e != 0 {
		goto Y
	}
m:
	m.G0 = b + 672
	return
c:
	N = L
	goto d
p:
	L = l0 + 19
	goto c
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if J != 0 {
		goto Z
	}
	K = 9357320
aa:
	N = K
	goto d
Z:
	K = J
	goto aa
r:
	n = 9357320
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	goto u
v:
	h = 9357320
	goto g
w:
	V = *(*int32)(unsafe.Add(a, uint32(U)+52))
	if V != 0 {
		goto ab
	}
	W = 9357320
ac:
	h = W
	goto g
ab:
	W = V
	goto ac
x:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto y
z:
	bj = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 24309316
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	if l5 != 0 {
		goto ad
	}
ae:
	r = 0
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	bn = *(*int32)(unsafe.Add(a, uint32(l5)))
	if bn <= 0 {
		goto af
	}
	Fn26696(m, b+128)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
ag:
	bs = Fn25470(m, b+324, b+128, l5)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn26714(m, b+128)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto E
ad:
	bk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < bk {
		r = aa
		goto n
	}
	if c != 0 {
		goto ah
	}
	ac = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ac
	goto ae
ah:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+88))
	ab = Fn26887(m, bl+20, bm, b - -64)
	a = m.M
	if ab != 0 {
		r = ab
		goto n
	}
	ac = 17
	goto ai
af:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = r
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn26706(m, b+128, 1, b+256, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq
	goto ag
A:
	j = 9357320
	goto i
B:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if ae != 0 {
		goto aj
	}
	af = 9357320
ak:
	j = af
	goto i
aj:
	af = ae
	goto ak
C:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	goto D
F:
	ai = s - 7
	bD = Fn28015(m, E+ai, 8643740)
	a = m.M
	if bD != 0 {
		goto al
	}
	aj = ai
am:
	ak = aj
	goto G
al:
	aj = s
	goto am
H:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 < b0 {
		v = ao
		goto k
	}
	if d != 0 {
		goto an
	}
	aq = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(F))) = aq
	goto I
an:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ap = Fn26887(m, b1+20, b2, b+668)
	a = m.M
	if ap != 0 {
		v = ap
		goto k
	}
	aq = 17
	goto ao
J:
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = v
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	Fn26706(m, b - -64, 1, b+664, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+664))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b6
	goto K
o:
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	cp = *(*int32)(unsafe.Add(a, uint32(av)))
	cq = Fn25464(m, b+128, co, cp, l5)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto N
M:
	H = b + 40
	au = 8448813
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	cn = Fn28022(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = cn
	av = b + 44
	aw = H
	goto o
L:
	G = b + 48
	at = 8423087
	*(*int32)(unsafe.Add(a, uint32(G))) = at
	cm = Fn28022(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = cm
	av = b + 52
	aw = G
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	goto P
Q:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn25474(m, cV)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto R
S:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+324))
	Fn25474(m, cY)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto T
U:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+404))
	Fn25474(m, c1)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto V
W:
	Fn26834(m, y)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto X
Y:
	Fn26834(m, e)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn24144(m *base.Module, l0 int32, l1 int32) {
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
	Fn24129(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 24309316
	aD = Fn26720(m, b+224, l0+4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 23921954
	c = b + 96
	aF = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	t = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if t == 0 {
		goto l
	}
	p = Fn26959(m, t)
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
	Fn26694(m, b+160, b+224, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn26714(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23921966
	d = b + 24
	aL = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	u = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if u == 0 {
		goto p
	}
	q = Fn26959(m, u)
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
	Fn26694(m, b+96, b+224, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn26714(m, d)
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
	N = Fn25472(m, 76)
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
	aT = Fn24948(m, N, O, aR*P, L*P)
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
	i = Fn25472(m, e<<3)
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
	Fn25474(m, i)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(l0)+128)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bh+bi))))
	ai = Fn25472(m, 24)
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
	br = Fn24980(m, ai, base.F64_mul(base.F64_convert_i64_s(E), float64(1000)), bo, bq)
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
	bN = Fn26720(m, b+224, bM+4)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ar = Fn25472(m, 344)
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
	bU = Fn24967(m, ar, b+224, bS, 0, b+8, 1, 2)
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
	h = Fn25472(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 23943252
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
	Fn24987(m, b3, b6)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	Fn24988(m, b9, at)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
c:
	cf = Fn26714(m, b+96)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn26714(m, b+160)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn26714(m, b+224)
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
	Fn24129(m, l0)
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
	Fn24129(m, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn25474(m, i)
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
	y = Fn25472(m, base.I32_extend16_s(j)<<2)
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
	ae = Fn25472(m, 344)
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
	bc = Fn24967(m, ae, af, a8*ag, ab*ag, i, n, 2)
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
	bW = Fn24982(m, f)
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 23943252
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
	Fn24129(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = Fn24982(m, f)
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
func Fn24259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, b, I, f, c, af, n, ag, ah, o, ai, aj, p, J, ak, al int32
	var am, an, q, ao, ap, aq, r, s, ar, t, K, u, g, L, N, as int32
	var at, au, av, v, aw, ax, ay, az, w, aA, aB, aC, aD, aE, x, aF int32
	var aG, aH, aI, aJ, d, aK, aL, y, aM, aN, aO, aP, z, h, aQ, aR int32
	var aS, aT, O, aU, aV, aW, P, Q, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, R, S, a6, a7, e, a8, a9, A, ba, bb, bc, B, i, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, j, bt int32
	var T, C, D, U, k, V, W, X, bu, bv, bw, Y, bx, by, bz, bA int32
	var Z, bB, bC, bD, E, bE, bF, bG, bH, bI, aa, F, ab, bJ, bK, bL int32
	var l, G, bM, bN int32
	var ac, H, ad int64
	_, _, _, _, _, _, _ = ap, ax, aG, aU, bB, bF, bK
	ae = m.G0
	b = ae - 400
	m.G0 = b
	I = 192
	if l3&I != I {
		l = l3
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = l3
g:
	switch c&15 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 6, 12:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 10:
		goto q
	case 11:
		goto r
	default:
	}
b:
	m.G0 = b + 400
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	m.T0[bN].(func(*base.Module, int32, int64))(m, G, base.I64_extend_i32_u(l<<8&65280)|(base.I64_extend_i32_u(l<<16&-16777216)|base.I64_extend_i32_u(l&-65536)<<32))
	a = m.M
	goto b
s:
	bK = Fn24238(m, b+8)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
t:
	Fn24260(m, l0, l1, l2, q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
d:
	F = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = 192
	if F&ab == ab {
		c = F
		goto g
	}
	l = F
	goto c
p:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = bI + int32(uint32(c)>>11)&2097148
	goto d
r:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bs != 0 {
		goto u
	}
v:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 31 < uint32(bD) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if bE == 0 {
		goto w
	}
	Fn24260(m, l0, l1, l2, E)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto b
q:
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aa = br
	goto d
o:
	a7 = m.G0
	e = a7 - 112
	m.G0 = e
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	A = a9 + int32(uint32(c)>>12)&1048574
	if c&256 == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A + 4
	B = l0 + 640
	i = Fn26159(m, e+12, e+8, B)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = be
	bf = Fn26161(m, i, B)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto e
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 0
	Fn26160(m, i)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	m.G0 = e + 112
	goto b
n:
	aJ = m.G0
	d = aJ - 112
	m.G0 = d
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	y = aL + int32(uint32(c)>>12)&1048574
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	Fn24259(m, l0, l1, l2, aM<<16|aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aP != 0 {
		goto A
	}
B:
	m.G0 = d + 112
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w != 0 {
		goto C
	}
D:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 31 < uint32(aE) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aF == 0 {
		goto E
	}
	Fn24260(m, l0, l1, l2, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto F
	}
G:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 31 < uint32(av) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aw == 0 {
		goto H
	}
	Fn24260(m, l0, l1, l2, v)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto I
	}
J:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 31 < uint32(an) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ao != 0 {
		goto t
	}
	if q == 0 {
		goto b
	}
	ap = Fn26597(m, q, l1, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	m.T0[aj].(func(*base.Module, int32, int64))(m, o, base.I64_extend_i32_u(c&-256))
	a = m.M
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	m.T0[ah].(func(*base.Module, int32, int64))(m, n, base.I64_extend_i32_u(c&-256)<<32|83887360)
	a = m.M
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if 0 < af {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 5
	goto b
I:
	J = -16777216
	*(*int64)(unsafe.Add(a, uint32(l0)+400)) = base.I64_extend_i32_u(c<<16&J | 1280)
	*(*int64)(unsafe.Add(a, uint32(l0)+392)) = base.I64_extend_i32_u(int32(uint32(c)>>8)&65280) | base.I64_extend_i32_u(c&J)<<32 | 83886080
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.T0[al].(func(*base.Module, int32, int32, int32))(m, p, l0+392, 2)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		goto J
	}
a:
	return
F:
	s = int32(uint32(c)>>8) & 31
	if s != 0 {
		goto K
	}
L:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	m.T0[at].(func(*base.Module, int32, int32, int32))(m, r, l0+392, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto G
K:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = ar + int32(uint32(c)>>11)&2097148
	K = s
	u = l0 + 392
M:
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	L = g & 255
	if uint32(L) <= 191 {
		goto N
	}
	ac = base.I64_extend_i32_u(g & -256)
	if g&15 != 1 {
		H = ac
		goto f
	}
	H = ac<<32 | 83887360
f:
	*(*int64)(unsafe.Add(a, uint32(u))) = H
	N = K - 1
	if N != 0 {
		t = t + 4
		K = N
		u = u + 8
		goto M
	}
	goto L
N:
	H = base.I64_extend_i32_u(L<<8) | (base.I64_extend_i32_u(g<<16&-16777216) | base.I64_extend_i32_u(g&-65536)<<32)
	goto f
H:
	if v == 0 {
		goto b
	}
	ax = Fn26597(m, v, l1, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
C:
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	m.T0[aC].(func(*base.Module, int32, int32, int32))(m, w, aA+int32(uint32(c)>>10)&4194296, int32(uint32(c)>>8)&31)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto D
E:
	if x == 0 {
		goto b
	}
	aG = Fn26597(m, x, l1, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y + 4
	z = l0 + 640
	h = Fn26159(m, d+12, d+8, z)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	aS = Fn26161(m, h, z)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto O
	}
P:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if R&1 != 0 {
		goto Q
	}
	S = R & 30
R:
	*(*uint16)(unsafe.Add(a, uint32(l0)+328)) = uint16(S)
	Fn26160(m, h)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto B
O:
	O = l0 + 324
S:
	aU = Fn26720(m, O, h+24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	P = int32(*(*int16)(unsafe.Add(a, uint32(l0)+328)))
	if P < 0 {
		goto T
	}
	Q = P >> 5
U:
	Fn26757(m, O, Q)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24260(m, l0, l1, l2, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn24260(m, l0, l1, l2, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	Fn24259(m, l0, l1, l2, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn26161(m, h, z)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto S
	}
	goto P
T:
	Q = aW
	goto U
Q:
	S = 2
	goto R
x:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(A)+2)))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	Fn24259(m, l0, l1, l2, ba|bb<<16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto y
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = i + 24
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24260(m, l0, l1, l2, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+328)))
	if 32 <= uint32(bj) {
		goto V
	}
W:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Fn24259(m, l0, l1, l2, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn26161(m, i, B)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != 0 {
		goto e
	}
	goto z
V:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn24260(m, l0, l1, l2, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto W
u:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = -1
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ad
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23944792
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt
	if l1 <= l2 {
		goto X
	}
Y:
	bB = Fn24238(m, b+8)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto v
X:
	T = l0 + 640
	C = l1
Z:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(C)
	D = b + 8
	U = 0
	*(*int32)(unsafe.Add(a, uint32(D)+360)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = U
	k = *(*int32)(unsafe.Add(a, uint32(D)+364))
	if k != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b + 8
	X = b + 6
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = X
	bu = Fn24241(m, b+8, T)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 0 < bw {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+12))
	m.T0[bz].(func(*base.Module, int32, int32, int32))(m, Y, bx, bu-1)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Z = C + 1
	if l2+1 != Z {
		C = Z
		goto Z
	}
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(k)+132)) = 0
	V = int32(*(*uint16)(unsafe.Add(a, uint32(k)+8)))
	if V&1 != 0 {
		goto ac
	}
	W = V & 30
ad:
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(W)
	goto ab
ac:
	W = 2
	goto ad
w:
	if E == 0 {
		goto b
	}
	bF = Fn26597(m, E, l1, l2)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24513(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, b, aP, aQ, x, aR, V, W, X, Y, Z, n, g, aS, aT, c int32
	var D, E, aa, ab, aU, ac, o, p, ad, aV, ae, F, aW, aX, aY, f int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, af, a9, ag, ba, ah, G int32
	var bb, H, ai, aj, bc, ak, bd, be, al, bf, bg, bh, bi, bj, d, am int32
	var I, an, bk, ao, ap, J, aq, bl, bm, bn, K, bo, bp, bq, br, ar int32
	var as, bs, bt, bu, y, bv, bw, bx, by, q, at, bz, bA, bB, L, bC int32
	var bD, bE, bF, au, bG, bH, bI, z, bJ, bK, bL, bM, s, N, bN, av int32
	var bO, bP, O, bQ, bR, bS, bT, bU, h, bV, aw, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, P, ax int32
	var ay, r, cf, az, cg, ch, Q, ci, cj, ck, cl, cm, cn, R, aA, co int32
	var cp, cq, t, aB, cr, cs, ct, u, cu, cv, cw, cx, cy, cz, aC, cA int32
	var cB, cC, cD, cE, cF, aD, i, cG, cH, j, cI, aE, A, v, B, aF int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, S int32
	var cY, cZ, c0, aG int32
	var w, k, aH, e, aI, l, aJ, C, T, aK, U, aL, aM, aN, c1 float64
	_, _, _, _, _, _, _ = bX, bZ, b1, b3, ca, cc, cN
	aO = m.G0
	b = aO - 144
	m.G0 = b
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aP {
		goto f
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if aQ != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if x != 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if V == 0 {
		goto g
	}
	X = V
	Y = l0 + 72
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if n <= 0 {
		goto t
	}
	g = Fn25472(m, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if g == 0 {
		goto u
	}
	if n != 0 {
		goto v
	}
w:
	c = Z
	w = float64(-1.84303902528e+17)
x:
	D = *(*int32)(unsafe.Add(a, uint32(c)+68))
	E = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(aa)
	ab = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn24945(m, c, b+72)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	ac = 0
	o = ac
	k = float64(1.838821689216e+17)
	p = ac
y:
	ad = o + g
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aV != 0 {
		e = k
		d = p
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(Y)))
	F = 0
	if o < F {
		f = F
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aW <= o {
		f = F
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+o<<2)))
	f = aY
j:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+36))
	a1 = m.T0[a0].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, f, w, D, E, 0, b+136)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto z
	}
	Fn24945(m, f, b+8)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		e = k
		d = p
		goto c
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if af&1 != 0 {
		goto A
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b)+76)))
	if ag&1 != 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = base.I32_extend16_s(af)
	if ah < 0 {
		goto B
	}
	G = ah >> 5
C:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	H = base.I32_extend16_s(ag)
	if H < 0 {
		goto D
	}
	ai = H >> 5
E:
	if G != ai {
		goto d
	}
	aj = b + 8
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H&2 != 0 {
		goto F
	}
	ak = bc
G:
	bd = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	if be&2 != 0 {
		goto H
	}
	al = bd
I:
	bf = Fn28009(m, al, ak, G<<1)
	a = m.M
	if base.B2i32(bf == 0) == 0 {
		goto d
	}
J:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+68))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if bg != bh {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if bi == bj {
		e = k
		d = p
		goto c
	}
d:
	aH = *(*float64)(unsafe.Add(a, uint32(b)+136))
	if base.F64_lt(aH, k) == 0 {
		e = k
		d = p
		goto c
	}
	e = aH
	d = f
c:
	am = o + 1
	if n != am {
		o = am
		k = e
		p = d
		goto y
	}
	if d != 0 {
		goto k
	}
	I = g
	an = n
K:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bk == 0 {
		goto k
	}
	ao = 1
	ap = an - ao
	if ap != 0 {
		I = I + ao
		an = ap
		goto K
	}
L:
	b1 = Fn26714(m, b+8)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = Fn26714(m, b+72)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn25474(m, g)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	P = b6
	ax = c
	aK = w
M:
	if P == 0 {
		goto g
	}
	ay = P
	r = ax
	U = aK
N:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if cf != 0 {
		goto O
	}
	az = Fn25472(m, 24)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if az == 0 {
		goto P
	}
	Q = Fn27066(m, az, 16760, 0, l1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = Q
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	R = cn
R:
	aA = 0
	co = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if co <= aA {
		t = aA
		goto S
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+0)))
	t = cq
S:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	cr = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if cr <= 1 {
		u = 0
		goto T
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+4)))
	u = ct
T:
	cu = *(*int32)(unsafe.Add(a, uint32(r)+68))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+72))
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+36))
	cy = m.T0[cx].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, t, U, cu, cv, 0, b+72)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aC = 0
	cA = *(*int32)(unsafe.Add(a, uint32(r)+68))
	cB = *(*int32)(unsafe.Add(a, uint32(r)+72))
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+36))
	cE = m.T0[cD].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, u, U, cA, cB, aC, b+8)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto U
	}
	aD = aC
V:
	if aD == 0 {
		goto W
	}
	i = Fn25472(m, 16)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if i != 0 {
		goto l
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cH {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
l:
	j = Fn25472(m, 16)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		goto m
	}
	if 0 < aE {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
n:
	if i == 0 {
		goto b
	}
	Fn24939(m, i)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if S != 0 {
		goto X
	}
o:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aG
f:
	m.G0 = b + 144
	return
p:
	Fn25474(m, g)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto b
Y:
	if j == 0 {
		goto n
	}
	Fn24939(m, j)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto n
g:
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(cU)
	goto f
Z:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ay = x
	r = ce
	U = float64(-1.84303902528e+17)
	goto N
aa:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if W == 0 {
		goto Z
	}
	X = W
	Y = l0 + 72
	goto s
r:
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aR == 2 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 27
	goto f
t:
	P = x
	ax = Z
	aK = float64(-1.84303902528e+17)
	goto M
a:
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Fn25474(m, g)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
v:
	base.MemoryFill(m, g, int32(0), n)
	goto w
z:
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(a3)
	e = k
	d = p
	goto c
A:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+76)))
	if a9&1 != 0 {
		goto J
	}
	goto d
B:
	G = ba
	goto C
D:
	ai = bb
	goto E
F:
	ak = b + 78
	goto G
H:
	al = b + 14
	goto I
ab:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(h))) = T
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn27072(m, b7, h, l1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = Fn26714(m, b+8)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = Fn26714(m, b+72)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if b9 <= 0 {
		c = N
		w = T
		goto x
	}
	goto p
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if J == 0 {
		C = e
		s = d
		goto h
	}
	aq = 0
	bl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bl <= aq {
		K = aq
		goto ac
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+0)))
	K = bn
ac:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	bq = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, K, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		l = e
		q = d
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	as = 0
	bs = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if bs <= as {
		y = as
		goto ad
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+0)))
	y = bu
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+36))
	bx = m.T0[bw].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, y, w, D, E, 0, b+136)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		l = e
		q = d
		goto i
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+136))
	if base.F64_lt(aI, e) == 0 {
		l = e
		q = d
		goto i
	}
	l = aI
	q = y
i:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bz = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bz <= 1 {
		L = 0
		goto ae
	}
	bA = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	L = bB
ae:
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, L, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		C = l
		s = q
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	bG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if bG <= 1 {
		z = 0
		goto af
	}
	bH = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	z = bI
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(z)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+36))
	bL = m.T0[bK].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, z, w, D, E, 0, b+136)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		C = l
		s = q
		goto h
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+136))
	if base.F64_lt(aJ, l) != 0 {
		N = z
		T = aJ
		goto ag
	}
	C = l
	s = q
h:
	if s == 0 {
		goto L
	}
	N = s
	T = C
ag:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bN == 0 {
		goto ah
	}
ai:
	h = Fn25472(m, 16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != 0 {
		goto q
	}
	if 0 < aw {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
e:
	bX = Fn26714(m, b+8)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = Fn26714(m, b+72)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto p
ah:
	av = Fn25472(m, 24)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if av == 0 {
		goto aj
	}
	O = Fn27066(m, av, 16760, 0, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bR {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = O
	goto ai
aj:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bP {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto e
ak:
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	m.T0[bT].(func(*base.Module, int32))(m, O)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto e
q:
	if aw <= 0 {
		goto ab
	}
	if h == 0 {
		goto e
	}
	Fn24939(m, h)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto e
O:
	R = ay
	goto R
P:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ch {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto b
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	m.T0[cl].(func(*base.Module, int32))(m, Q)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
U:
	aD = cy
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 27
	goto b
m:
	if 0 < aE {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	aL = *(*float64)(unsafe.Add(a, uint32(b)+72))
	aM = *(*float64)(unsafe.Add(a, uint32(b)+8))
	A = base.F64_lt(aL, aM)
	if A != 0 {
		goto al
	}
	v = u
am:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	if A != 0 {
		goto an
	}
	aN = aM
ao:
	*(*float64)(unsafe.Add(a, uint32(i))) = aN
	if A != 0 {
		goto ap
	}
	B = t
aq:
	if A != 0 {
		goto ar
	}
	aF = b + 8
as:
	c1 = *(*float64)(unsafe.Add(a, uint32(aF)))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+68))
	cK = *(*int32)(unsafe.Add(a, uint32(v)+72))
	cL = *(*int32)(unsafe.Add(a, uint32(B)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+36))
	cN = m.T0[cM].(func(*base.Module, int32, float64, int32, int32, int32, int32) int32)(m, B, c1, cJ, cK, 0, j)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn27072(m, cP, i, l1)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn27072(m, cR, j, l1)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < cT {
		goto b
	}
	goto g
al:
	v = t
	goto am
an:
	aN = aL
	goto ao
ap:
	B = u
	goto aq
ar:
	aF = b + 72
	goto as
X:
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	m.T0[cZ].(func(*base.Module, int32))(m, S)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn24639(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 24309316
	af = Fn26720(m, b+160, l0+4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+100)))
	if ah != 0 {
		goto r
	}
	L = Fn25472(m, 76)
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
	cy = Fn24948(m, L, b+160, cw, 0)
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
	cD = Fn26714(m, b+160)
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
	Fn24625(m, l0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Fn24625(m, l0)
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
	A = Fn25472(m, 88)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if A == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 23937416
	aD = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
	cF = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	Fn26754(m, b+16, b+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn26694(m, b+80, b+160, b+16)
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
	B = *(*int32)(unsafe.Add(a, _consts[57]))
	aP = Fn24955(m, A, b+80, aI, aM, l, aO, B)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aP
	aR = Fn26714(m, b+80)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn26714(m, b+16)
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
	Fn24625(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
B:
	e = Fn25472(m, 32)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 23921636
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 3
	l = e
	goto e
A:
	d = Fn25472(m, 32)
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 23921636
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 2
	l = d
	goto e
z:
	c = Fn25472(m, 32)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23921636
	l = c
	goto e
y:
	i = Fn25472(m, 32)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 23921636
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
	F = Fn25472(m, 88)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if F == 0 {
		goto N
	}
	G = Fn23722(m, b+16, 23937428)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn26694(m, b+80, b+160, G)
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
	bw = Fn24955(m, F, b+80, bt, 0, o, bv, B)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = bw
	by = Fn26714(m, b+80)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn26714(m, G)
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
	Fn24625(m, l0)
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
	h = Fn25472(m, 32)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 23921636
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 3
	o = h
	goto f
L:
	g = Fn25472(m, 32)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 23921636
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 2
	o = g
	goto f
K:
	f = Fn25472(m, 32)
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 23921636
	o = f
	goto f
J:
	j = Fn25472(m, 32)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = 23921636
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
	q = Fn25472(m, 76)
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
	J = Fn23722(m, b+16, 23937428)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn26694(m, b+80, b+160, J)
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
	cf = Fn24948(m, q, b+80, cd, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = cf
	ch = Fn26714(m, b+80)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn26714(m, J)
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
	Fn24625(m, l0)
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
	Fn24625(m, l0)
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
	H = Fn23722(m, b+16, 23937416)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn26694(m, b+80, b+160, H)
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
	bW = Fn24948(m, q, b+80, bS, bV)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bW
	bY = Fn26714(m, b+80)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn26714(m, H)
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
	Fn24625(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
V:
	I = Fn25472(m, 24)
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
	b7 = Fn24980(m, I, cI, b5, b6)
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
	K = Fn25472(m, 24)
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
	cq = Fn24980(m, K, cJ, co, cp)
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
func Fn25157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bL = Fn25774(m, v+w<<1, av-w)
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
	c = Fn25158(m, l0, l1)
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
	bT = Fn25774(m, y+z<<1, aD-z)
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
	bv = Fn25159(m, c, bu)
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
	ey = Fn26714(m, p+196)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = Fn26714(m, p+132)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = Fn26714(m, p+68)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = Fn26714(m, p+4)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn24939(m, p)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	r = at
	goto b
l:
	ep = Fn26714(m, q+196)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = Fn26714(m, q+132)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = Fn26714(m, q+68)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = Fn26714(m, q+4)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	Fn24939(m, q)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	at = bF
	p = bG
	goto k
e:
	ei = Fn26714(m, u+132)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = Fn26714(m, u+68)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = Fn26714(m, as)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn24939(m, u)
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
	eg = Fn26720(m, ar+132, bE+196)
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
	d8 = Fn26695(m, k+4, h+12, 0, 1)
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
	eb = Fn26753(m, d8, aq, bz, bB)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = 41
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(ed)
	ee = Fn26695(m, eb, h+14, 0, 1)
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
	dZ = Fn26695(m, j+4, h+8, 0, 1)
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
	d2 = Fn26753(m, dZ, ap, bw, by)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = 41
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(d4)
	d5 = Fn26695(m, d2, h+10, 0, 1)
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
	dW = Fn26720(m, ao+132, c+196)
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
	bb = 23945314
	if ba != bb {
		goto Z
	}
	if K == ag {
		goto n
	}
	N = int32(uint32(K-ag)>>24) | 1
f:
	m.G0 = I + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23945314
	if base.I32_extend8_s(N) != 0 {
		o = t
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cX {
		o = t
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, _consts[58]))
	if cY == 2 {
		goto o
	}
	cZ = Fn26563(m, 25707820)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if cZ == 0 {
		goto o
	}
	Fn25160(m, l3)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, _consts[59])) = c2
	Fn26564(m, 25707820)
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
	Fn26561(m, 25707828)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[60]))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	n = Fn26443(m, c7, c+68)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn27846(m, c9)
	a = m.M
	if n == 0 {
		o = aj
		goto c
	}
	da = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 24309316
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
	dl = Fn26753(m, b+92, n, bf, bh)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23945314
	e = b + 28
	dn = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(dn)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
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
	du = Fn26695(m, e, b+158, 0, 1)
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
	dx = Fn26753(m, du, n, bi, bk)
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
	i = Fn25472(m, 196)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if i != 0 {
		goto ar
	}
as:
	dR = Fn26714(m, e)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = Fn26714(m, b+92)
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
	g = Fn25159(m, d, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	a2 = 0
	k = Fn25159(m, l, a2)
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
	b0 = Fn25774(m, B+C<<1, aL-C)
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
	aR = Fn25158(m, l0, l1)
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
	cd = Fn26714(m, d+196)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = Fn26714(m, d+132)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = Fn26714(m, d+68)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = Fn26714(m, d+4)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	Fn24939(m, d)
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
	b8 = Fn25774(m, E+F<<1, aU-F)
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
	f = Fn25159(m, l, 0)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	a0 = 0
	j = Fn25159(m, d, a0)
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
	co = Fn26714(m, f+132)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = Fn26714(m, f+68)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = Fn26714(m, f+4)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn24939(m, f)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto bf
bg:
	cv = Fn26714(m, j+132)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn26714(m, j+68)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = Fn26714(m, j+4)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn24939(m, j)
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
	cE = Fn26714(m, g+132)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = Fn26714(m, g+68)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn26714(m, g+4)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn24939(m, g)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto ax
ay:
	cL = Fn26714(m, k+132)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = Fn26714(m, k+68)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn26714(m, k+4)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn24939(m, k)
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
	bc = Fn26940(m, ba, K, bb, ag, 65536, L, L, I+12)
	a = m.M
	if bc == L {
		goto n
	}
	N = int32(uint32(bc)>>24) | 1
	goto f
o:
	bd = *(*int32)(unsafe.Add(a, _consts[59]))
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
	dc = Fn26753(m, b+92, c+196, 0, ak)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto ae
af:
	df = Fn26695(m, b+92, 23945314, 0, 3)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(dh)
	di = Fn26695(m, df, b+28, 0, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23945314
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
	dB = Fn26695(m, b+92, b+158, 0, 1)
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
	dE = Fn26753(m, dB, bn, bo, bq)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = 47
	*(*uint16)(unsafe.Add(a, uint32(b)+158)) = uint16(dG)
	dH = Fn26695(m, e, b+158, 0, 1)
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
	dK = Fn26753(m, dH, bn, br, bt)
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
	an = 24309316
	*(*int32)(unsafe.Add(a, uint32(i)+132)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = an
	dN = Fn26720(m, i+4, b+92)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	dP = Fn26720(m, i+68, e)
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
func Fn26070(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn26072(m, l0, w, R, q)
	a = m.M
	Fn26072(m, l0, w, ak-aj, q)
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
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[62]))))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bR<<1)+uint32(_consts[63]))))
	D = c&31 + bS<<2
f:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[63]))))
	if aN&768 == 0 {
		goto p
	}
	aO = base.I32_extend16_s(aN) >> 13
	if aO != -4 {
		goto R
	}
	E = -156
S:
	aP = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[64])))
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
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[62]))))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bW<<1)+uint32(_consts[63]))))
	F = c&31 + bX<<2
g:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[65]))))
	if bY&3 != 1 {
		goto a
	}
	aS = t & 65535
	if aS != 12297 {
		goto W
	}
	b1 = Fn26073(m, l0, 9002, l1)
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
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[63]))))
	D = c&31 + bP<<2
	goto f
Q:
	if uint32(c) < 56320 {
		goto ac
	}
	aM = 0
ad:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aM)+uint32(_consts[63]))))
	D = c&31 + bQ<<2
	goto f
ac:
	aM = 640
	goto ad
T:
	bT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>19)&8188)+uint32(_consts[66])))
	t = bT & 2097151
	goto q
U:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[63]))))
	F = c&31 + bU<<2
	goto g
V:
	if uint32(c) < 56320 {
		goto ae
	}
	aR = 0
af:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aR)+uint32(_consts[63]))))
	F = c&31 + bV<<2
	goto g
ae:
	aR = 640
	goto af
i:
	b3 = Fn26073(m, l0, t&65535, l1)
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
	bZ = Fn26073(m, l0, 12297, l1)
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
func Fn26662(m *base.Module, l0 int32, l1 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	if an == 2 {
		goto g
	}
	E = e + 25710212
	ao = Fn26563(m, E)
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
	c = Fn25472(m, 152)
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309032
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18101
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 18102
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18103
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
	b3 = Fn26607(m, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn24939(m, b3)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
e:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = b9
	Fn26564(m, E)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
h:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	C = cb
f:
	m.G0 = b + 32
	return C
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	C = i
	goto f
H:
	b6 = Fn26642(m, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = c
	Fn26192(m, 16, 18100)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto e
g:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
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
	B = Fn26387(m, 24136932, z, A, A, A, y+12)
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
	Fn26781(m, l0, b+8, l1)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
D:
	bR = Fn26600(m, c, 12286)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = Fn26600(m, c, 12288)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
C:
	ab = Fn26658(m, l1)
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
	ad = Fn26387(m, bK, n, n, n, n, l+12)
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
	Fn26781(m, l0, b+8, l1)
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
	Fn27041(m, 24046352, 0, 17831, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	k = -160
M:
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	S = bh & 2097151
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.T0[bi].(func(*base.Module, int32, int32, int32))(m, bg, S, S+1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))))
	if V != r&255 {
		goto O
	}
	s = r
P:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[73]))))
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
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[74]))))
	if Y != u&255 {
		goto V
	}
	v = u
W:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[75]))))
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
	Fn26095(m, b+8, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
A:
	f = Fn25692(m, l1)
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
	aY = Fn26563(m, p)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto k
	}
	Fn25749(m, f, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = a1
	Fn26564(m, p)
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
	L = Fn26387(m, a5, q, q, q, 17627, j+12)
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
	R = Fn26387(m, bb, P, Q, Q, 17627, j+12)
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
	aP = Fn25534(m, l1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aR {
		goto c
	}
	Fn25748(m, aP, b+8)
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
	aG = *(*int32)(unsafe.Add(a, _consts[76]))
	if aG == 2 {
		goto m
	}
	aH = Fn26563(m, 25708156)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto m
	}
	Fn25527(m, 8969432, l1)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[77])) = aK
	Fn26564(m, 25708156)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
n:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn25748(m, o, b+8)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
x:
	aB = Fn25692(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aD {
		goto c
	}
	Fn25748(m, aB, b+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
w:
	aw = Fn25692(m, l1)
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
	Fn26095(m, b+8, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
v:
	Fn26128(m, b+8, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn26129(m, b+8, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
s:
	Fn26129(m, b+8, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
r:
	Fn26128(m, b+8, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
ab:
	Fn25748(m, aw, b+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto ac
m:
	G = *(*int32)(unsafe.Add(a, _consts[77]))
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
	ah = Fn26387(m, bP, ag, x, x, x, l+12)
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
func Fn26932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[79]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+bd<<1)+uint32(_consts[80]))))
	Q = b&31 + be<<2
k:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[80]))))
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
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[81]))))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+bi<<1)+uint32(_consts[82]))))
	H = b&31 + bj<<2
g:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[82]))))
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
	ac = Fn26105(m, ab, 18233, i+4, i, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	g = Fn26934(m, l3, S, l4, ac, bn, r-s, l1, l7)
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
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>10)&4194302)+uint32(_consts[79]))))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&126+bt<<1)+uint32(_consts[80]))))
	V = h&31 + bu<<2
n:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[80]))))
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
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[81]))))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+a8<<1)+uint32(_consts[82]))))
	G = b&31 + a9<<2
h:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[82]))))
	if ba&3 == 0 {
		goto o
	}
	I = f
	x = w
	goto l
ak:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[82]))))
	G = b&31 + a6<<2
	goto h
al:
	if uint32(b) < 56320 {
		goto am
	}
	ax = 0
an:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+ax)+uint32(_consts[82]))))
	G = b&31 + a7<<2
	goto h
am:
	ax = 640
	goto an
L:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[80]))))
	Q = b&31 + bb<<2
	goto k
M:
	if uint32(b) < 56320 {
		goto ao
	}
	ay = 0
ap:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+ay)+uint32(_consts[80]))))
	Q = b&31 + bc<<2
	goto k
ao:
	ay = 640
	goto ap
N:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[82]))))
	H = b&31 + bg<<2
	goto g
O:
	if uint32(b) < 56320 {
		goto aq
	}
	aA = 0
ar:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+aA)+uint32(_consts[82]))))
	H = b&31 + bh<<2
	goto g
aq:
	aA = 640
	goto ar
ag:
	Fn25486(m, l7, L)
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
	br = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454)+uint32(_consts[80]))))
	V = h&31 + br<<2
	goto n
aa:
	if uint32(h) < 56320 {
		goto aK
	}
	aM = 0
aL:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(h)>>4)&268435454+aM)+uint32(_consts[80]))))
	V = h&31 + bs<<2
	goto n
aK:
	aM = 640
	goto aL
av:
	p = g
	goto i
aw:
	Fn25486(m, l7, u)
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
	Fn25487(m, l7, aQ, aQ)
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
	Fn25486(m, l7, 1)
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
	bA = Fn26935(m, l0, l1, aU, l4-c, l5, i+4, e, d, l7, l8)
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
	Fn25486(m, l7, O)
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
func Fn27484(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn27483(m, y, l0, l2)
	a = m.M
	Fn27483(m, c, c, l2+d)
	a = m.M
	z = 120
	A = l0 + z
	Fn27483(m, A, l2+z, l1+z)
	a = m.M
	Fn27483(m, l0, l1+x, l2+x)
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
func Fn27490(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn27483(m, y, l0, l2+d)
	a = m.M
	Fn27483(m, c, c, l2)
	a = m.M
	z = 120
	A = l0 + z
	Fn27483(m, A, l2+z, l1+z)
	a = m.M
	Fn27483(m, l0, l1+x, l2+x)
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
func Fn27600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cm = Fn28044(m, 24)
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
	cc = Fn27738(m, cb, W+12, 64, Q)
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
	s = Fn27583(m, ce, base.I64_extend_i32_u(cd))
	a = m.M
	if s == ce {
		goto be
	}
	Fn27590(m, s, 1)
	a = m.M
	eW = Fn27735(m, cb)
	a = m.M
	Fn27588(m, s, eW)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn27586(m, s, cc, eX)
	a = m.M
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if eY == 0 {
		goto bf
	}
	g1 = Fn27585(m, s)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e0 = Fn27624(m, 25461, base.I32_wrap_i64(g1)&65535, eZ)
	a = m.M
	cf = e0
bg:
	Fn27574(m, s)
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
	b7 = Fn27738(m, b6, U+12, 64, O)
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
	r = Fn27583(m, b9, base.I64_extend_i32_u(b8))
	a = m.M
	if r == b9 {
		goto cb
	}
	Fn27590(m, r, 1)
	a = m.M
	eP = Fn27735(m, b6)
	a = m.M
	Fn27588(m, r, eP)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn27586(m, r, b7, eQ)
	a = m.M
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if eR == 0 {
		goto cc
	}
	g0 = Fn27585(m, r)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eT = Fn27624(m, 28789, base.I32_wrap_i64(g0)&65535, eS)
	a = m.M
	ca = eT
cd:
	Fn27574(m, r)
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
	Fn27619(m, aG, 18, 0)
	a = m.M
	V = O
	goto o
cb:
	Fn27619(m, aG, 14, 0)
	a = m.M
	V = O
	goto o
cc:
	Fn27619(m, aG, 20, 0)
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
	Fn27619(m, aH, 18, 0)
	a = m.M
	R = Q
	goto n
be:
	Fn27619(m, aH, 14, 0)
	a = m.M
	R = Q
	goto n
bf:
	Fn27619(m, aH, 20, 0)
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
	Fn28045(m, e1)
	a = m.M
	Fn28045(m, aj)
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
	cN = Fn28044(m, 24)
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
	cP = 9357300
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
	gH = Fn27658(m, l0, f, ex)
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
	gM = Fn27741(m, l0, dO)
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
	cz = Fn28044(m, 24)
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
	u = Fn28044(m, 16)
	a = m.M
	if u == 0 {
		goto dr
	}
	*(*uint16)(unsafe.Add(a, uint32(u)+10)) = uint16(cJ)
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(fA)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 768
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	cK = Fn27659(m, f, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = cK
	if cK != 0 {
		goto ds
	}
	Fn28045(m, u)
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
	l = Fn28044(m, 16)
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
	aK = Fn28044(m, base.I32_wrap_i64(dV))
	a = m.M
	if aK == 0 {
		aL = ck
		goto t
	}
	cl = Fn28044(m, 24)
	a = m.M
	if cl != 0 {
		D = cl
		cn = aK
		goto aT
	}
	Fn28045(m, aK)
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
	Fn28045(m, c)
	a = m.M
	goto x
dI:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn28045(m, ff)
	a = m.M
	goto dJ
a8:
	ak = t
dK:
	ct = *(*int32)(unsafe.Add(a, uint32(ak)))
	fg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	Fn28045(m, fg)
	a = m.M
	Fn28045(m, ak)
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
	cu = Fn27659(m, f, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cu
	if cu != 0 {
		goto dA
	}
	Fn28045(m, l)
	a = m.M
	X = 0
	goto al
dB:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fi == 1 {
		goto dL
	}
dM:
	Fn28045(m, c)
	a = m.M
	goto dC
dL:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn28045(m, fj)
	a = m.M
	goto dM
di:
	aP = Fn28044(m, base.I32_wrap_i64(d5))
	a = m.M
	if aP == 0 {
		aQ = cx
		goto ab
	}
	cy = Fn28044(m, 24)
	a = m.M
	if cy != 0 {
		E = cy
		cA = aP
		goto dj
	}
	Fn28045(m, aP)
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
	base.MemoryCopy(m, cE+base.I32_wrap_i64(bf), int32(9119093), cD)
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
	Fn28045(m, d)
	a = m.M
	goto dS
dT:
	fz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn28045(m, fz)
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
	Fn28045(m, d)
	a = m.M
	goto du
dV:
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn28045(m, fC)
	a = m.M
	goto dW
ci:
	aV = Fn28044(m, base.I32_wrap_i64(d9))
	a = m.M
	if aV == 0 {
		aW = cL
		goto C
	}
	cM = Fn28044(m, 24)
	a = m.M
	if cM != 0 {
		F = cM
		cO = aV
		goto cj
	}
	Fn28045(m, aV)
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
	cP = 9357295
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
	Fn28045(m, b)
	a = m.M
	goto eh
ei:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, gF)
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
	Fn28045(m, b)
	a = m.M
	goto de
ek:
	gK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, gK)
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
	Fn28045(m, gL)
	a = m.M
	Fn28045(m, ar)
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
	gP = Fn27631(m, l0, e, 768)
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
	Fn28045(m, gO)
	a = m.M
	Fn28045(m, as)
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
	gU = Fn27631(m, l0, dS, l2)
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
	gX = Fn27741(m, l0, dT)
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
	Fn28045(m, gR)
	a = m.M
	Fn28045(m, at)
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
	Fn28045(m, gS)
	a = m.M
	Fn28045(m, au)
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
	Fn28045(m, gZ)
	a = m.M
	Fn28045(m, av)
	a = m.M
	if dU != 0 {
		av = dU
		goto ew
	}
	goto B
	goto B
}
