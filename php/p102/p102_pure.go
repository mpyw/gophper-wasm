//go:build !arm64 && !amd64

package p102

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p101"
	"unsafe"
)

func Fn485(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, af, b, ag, ah, ai, aj, ak, i, al, am, an, ao, ap, D, aq int32
	var E, F, ar, f, G, as, u, at, au, H, av, aw, j, ax, ay, I int32
	var az, J, aA, aB, K, aC, g, L, aD, N, O, aE, h, P, aF, v int32
	var aG, aH, Q, aI, aJ, aK, aL, aM, aN, B, aO, aP, c, d, C, R int32
	var aQ, aR, w, aS, k, aT, aU, aV, S, l, aW, aX, T, n, x, aY int32
	var aZ, a0, y, a1, a2, a3, a4, U, a5, o, p, a6, V, a7, a8, a9 int32
	var ba, bb, W, bc, bd, X, be, Y, bf, bg, q, bh, bi, Z, r, z int32
	var bj, bk, bl, A, bm, bn, bo, bp, aa, bq, s, t, br, ab, bs, bt int32
	var bu, bv, bw, ac, bx, by, ad, bz, ae, bA, bB, bC, bD, bE int32
	_, _, _, _, _, _, _, _ = aJ, ba, bc, bf, bv, bx, bA, bC
	e = 0
	af = m.G0
	b = af - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	ah = Fn9565(m, ag, 8389624, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aj < 0 {
		goto k
	}
	i = Fn14296(m, 23331388)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if i == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+20))
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = Fn14309(m, i, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao <= 0 {
		goto l
	}
	aw = m.G0
	j = aw - 16
	m.G0 = j
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn16252(m, ax, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	if I == 0 {
		g = e
		goto g
	}
	J = 0
	aA = Fn16206(m, 10260, 9166283, i, j+12, J, J)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aA != 0 {
		goto m
	}
	Fn16253(m, K)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = e
g:
	m.G0 = j + 16
	if g != 0 {
		goto n
	}
	L = Fn15016(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if N == 0 {
		goto o
	}
	h = N
p:
	P = L
q:
	aF = *(*int32)(unsafe.Add(a, uint32(h)+64))
	v = base.I32_rem_s(aF+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = v
	aG = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if aG == v {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(h+v<<2))) = P
	Q = Fn15016(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if Q != 0 {
		P = Q
		goto q
	}
b:
	aJ = Fn14297(m, i)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	m.G0 = b + 48
	return
a:
	return
k:
	Fn9538(m, 1, 8751200, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
n:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = Fn16144(m, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	switch aM - 22 {
	case 0, 2:
		goto t
	default:
		c = e
		d = e
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = Fn11261(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aR == 10 {
		goto u
	}
	k = C
v:
	Fn11806(m, k)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	S = k
w:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	if c != 0 {
		goto x
	}
y:
	if d != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
d:
	bC = Fn14297(m, i)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn16253(m, g)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto c
l:
	D = Fn15016(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if E == 0 {
		goto B
	}
	f = E
C:
	G = D
D:
	as = *(*int32)(unsafe.Add(a, uint32(f)+64))
	u = base.I32_rem_s(as+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = u
	at = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if at == u {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(f+u<<2))) = G
	H = Fn15016(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if H != 0 {
		G = H
		goto D
	}
	goto b
B:
	F = Fn9519(m, 1, 72)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = F
	f = F
	goto C
E:
	au = base.I32_rem_s(base.I32_extend8_s(u+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = au
	goto F
m:
	g = K
	goto g
o:
	O = Fn9519(m, 1, 72)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = O
	h = O
	goto p
r:
	aH = base.I32_rem_s(base.I32_extend8_s(v+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = aH
	goto s
t:
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if B == 0 {
		c = e
		d = e
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c = aP
	d = aO
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto d
H:
	aU = Fn9646(m, w, R)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == -1 {
		goto G
	}
	S = w + 8
	goto w
u:
	w = *(*int32)(unsafe.Add(a, uint32(C)))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if aS != 0 {
		goto H
	}
	k = w + 8
	goto v
x:
	l = Fn14296(m, 23331388)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	if c == 0 {
		goto I
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aX
J:
	if 0 < T {
		goto K
	}
L:
	bf = Fn14297(m, l)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto y
I:
	T = -1
	goto J
K:
	n = 0
M:
	x = 0
	if c == x {
		y = x
		goto e
	}
	if n < 0 {
		y = x
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY <= n {
		y = x
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+n<<2)))
	y = a0
e:
	a1 = Fn16219(m, l, y)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto i
	}
	a3 = Fn14304(m, l, 115, 0, b+12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 <= 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	p = Fn9490(m, o&-8+24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	V = p + 16
	if o != 0 {
		goto N
	}
O:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+V))) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = Fn11308(m, a9, b+24)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
i:
	W = 0
	bc = Fn14304(m, l, 1, W, W)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	X = n + 1
	if c == 0 {
		goto P
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = be
Q:
	if X < Y {
		n = X
		goto M
	}
	goto L
N:
	base.MemoryCopy(m, V, a5, o)
	goto O
P:
	Y = -1
	goto Q
z:
	q = Fn14296(m, 23331388)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	if d == 0 {
		goto R
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = bi
S:
	if 0 < Z {
		goto T
	}
U:
	bA = Fn14297(m, q)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto A
R:
	Z = -1
	goto S
T:
	r = 0
V:
	z = 0
	if d == z {
		A = z
		goto f
	}
	if r < 0 {
		A = z
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if bj <= r {
		A = z
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+r<<2)))
	A = bl
f:
	bm = Fn16189(m, q, A)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto j
	}
	bo = Fn14304(m, q, 115, 0, b+12)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo <= 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	t = Fn9490(m, s&-8+24)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	ab = t + 16
	if s != 0 {
		goto W
	}
X:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(s+ab))) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	bt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = Fn11308(m, bu, b+24)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
j:
	ac = 0
	bx = Fn14304(m, q, 1, ac, ac)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ad = r + 1
	if d == 0 {
		goto Y
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = bz
Z:
	if ad < ae {
		r = ad
		goto V
	}
	goto U
W:
	base.MemoryCopy(m, ab, bq, s)
	goto X
Y:
	ae = -1
	goto Z
}
func Fn612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var A, bO, bP, aA, c, bQ, aB, aC, bR, aD, bS, aE, B, bT, aF, aG int32
	var aH, bU, N, aI, bV, bW, aJ, aK, bX, bY, aL, C, aM, aN, aO, aP int32
	var x, aQ, g, l, aR, n, o, O, h, aS, bZ, aT, b0, aU, aV, aW int32
	var P, Q, aX, aY, p, R, d, D, aZ, b1, a0, b2, a1, b3, a2, b4 int32
	var b5, b6, E, a3, a4, a5, a6, F, S, G, b7, T, a7, a8, a9, U int32
	var b8, b9, ba, V, W, ca, bb, bc, y, i, b, q, k, bd, be, bf int32
	var X, cb, cc, H, bg, bh, cd, Y, ce, bi, bj, Z, bk, j, r, cf int32
	var z, aa, ab, ac, ad, cg, bl, e, bm, bn, ae, af, bo, ch, bp, ag int32
	var bq, br, ah, bs, bt, s, bu, t, I, J, ci, cj, ck, cl, ai, bv int32
	var bw, aj, ak, bx, al, by, cm, cn, bz, u, am, an, ao, ap, co, bA int32
	var f, bB, bC, aq, ar, bD, cp, bE, as, bF, bG, at, bH, bI, v, bJ int32
	var w, K, L, cq, cr, cs, ct, au, bK, bL, av, aw, bM, ax, bN, cu int32
	var cv, ay, az, cw int32
	A = 0
	bO = m.G0
	m.G0 = bO - 32
	bP = m.G0
	if bP < A {
		goto k
	}
	aA = 255
	if uint32(aA) <= uint32(l6) {
		goto l
	}
	c = l6
m:
	if l2&8 == 0 {
		y = l2
		i = l5
		b = l6
		q = c
		k = A
		goto a
	}
	if l2&655360 == 0 {
		goto n
	}
	C = l2 & -9
	aM = l5
	aN = l6
	aO = c
	aP = A
	x = l5
o:
	aQ = aM
	g = aN
	l = aO
	aR = aP
p:
	n = aQ
	o = aR
b:
	if uint32(g) < uint32(n) {
		goto q
	}
	O = n<<1 + 9813936
	h = n
r:
	aS = base.I32_div_s(h, int32(128))
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[3]))))
	aT = 8
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(O+(bZ<<(uint(aT)%32)-aS<<(uint(aT)%32))))))
	aU = b0 * 12
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[4]))))
	if aV != 0 {
		goto s
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[5])))
	if Q != 0 {
		goto u
	}
	aX = h + 1
	if uint32(aX) <= uint32(g) {
		O = O + 2
		h = aX
		goto r
	}
	y = C
	i = x
	b = g
	q = l
	k = o
a:
	bd = 255
	if uint32(bd) <= uint32(b) {
		goto v
	}
	be = b
w:
	bf = y & 524288
	if bf != 0 {
		goto x
	}
	X = be
y:
	cb = *(*int32)(unsafe.Add(a, uint32(l4)+148))
	if uint32(cb) < uint32(i) {
		goto z
	}
A:
	if uint32(i) <= uint32(q) {
		goto B
	}
	Z = k
C:
	bk = 256
	if uint32(i) <= uint32(bk) {
		goto D
	}
	j = i
E:
	if uint32(X) < uint32(j) {
		az = Z
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bf == 0 {
		ay = r
		goto d
	}
	if uint32(j) < uint32(b) {
		goto F
	}
	if b != j {
		ay = r
		goto d
	}
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bz)
	u = r + bz
G:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	if an <= am {
		av = b
		aw = am
		goto e
	}
	ao = am
	ap = 9769648
H:
	co = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b <= co {
		f = ao
		goto I
	}
	bA = ao + 1
	if an != bA {
		ao = bA
		ap = ap + 4
		goto H
	}
	f = an
I:
	bB = u + f
	if f <= 0 {
		bM = b
		ax = f
		bN = bB
		goto J
	}
	bC = f & 3
	if bC == 0 {
		goto K
	}
	aq = b
	ar = f
	bD = bC
L:
	cp = aq&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(u+ar))) = uint8(cp)
	bE = 1
	as = ar - bE
	bF = int32(uint32(aq) >> 6)
	bG = bD - bE
	if bG != 0 {
		aq = bF
		ar = as
		bD = bG
		goto L
	}
	at = bF
	bH = as
	bI = u + as
M:
	if uint32(f) < 4 {
		av = at
		aw = f
		goto e
	}
	v = at
	bJ = bH + 4
	w = bI
N:
	K = 63
	L = 128
	cq = v&K | L
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cq)
	cr = int32(uint32(v)>>6)&K | L
	*(*uint8)(unsafe.Add(a, uint32(w-1))) = uint8(cr)
	cs = int32(uint32(v)>>12)&K | L
	*(*uint8)(unsafe.Add(a, uint32(w-2))) = uint8(cs)
	ct = int32(uint32(v)>>18)&K | L
	*(*uint8)(unsafe.Add(a, uint32(w-3))) = uint8(ct)
	au = 4
	bK = int32(uint32(v) >> 24)
	bL = bJ - au
	if au < bL {
		v = bK
		bJ = bL
		w = w - au
		goto N
	}
	av = bK
	aw = f
e:
	bM = av
	ax = aw
	bN = u
J:
	cu = *(*int32)(unsafe.Add(a, uint32(ax<<2)+uint32(_consts[7])))
	cv = cu | bM
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(cv)
	ay = ax + 1 + u
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	az = Z
c:
	cw = m.G0
	m.G0 = cw + 32
	return az
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c = aA
	goto m
n:
	if uint32(c) < uint32(l5) {
		y = l2
		i = l5
		b = l6
		q = c
		k = A
		goto a
	}
	if (c+l5)&1 == 0 {
		goto O
	}
	aE = l5
P:
	if l5 != c {
		goto Q
	}
R:
	y = l2
	i = l5
	b = l6
	q = c
	k = c + 1 - l5
	goto a
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+l5))))
	aC = l0 + int32(uint32(aB)>>3)
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aD = 1
	bS = int32(int64(bR) | int64(aD<<(uint(aB&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(bS)
	aE = l5 + aD
	goto P
Q:
	B = aE
S:
	bT = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bT+B))))
	aG = 3
	aH = l0 + int32(uint32(aF)>>(uint(aG)%32))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	N = 1
	aI = 7
	bV = int32(int64(bU) | int64(N<<(uint(aF&aI)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bW+B+N))))
	aK = l0 + int32(uint32(aJ)>>(uint(aG)%32))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	bY = int32(int64(bX) | int64(N<<(uint(aJ&aI)%32)))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bY)
	aL = B + 2
	if c+1 != aL {
		B = aL
		goto S
	}
	goto R
T:
	aM = p + 1
	aN = g
	aO = l
	aP = o
	x = E
	goto o
q:
	y = C
	i = x
	b = g
	q = l
	k = o
	goto a
f:
	n = bb
	o = bc + o
	goto b
g:
	ca = Fn612(m, l0, l1, C, l3, l4, E, d)
	a = m.M
	bb = p + 1
	bc = ca
	goto f
h:
	a6 = h + 1
	if P == -1 {
		n = a6
		goto b
	}
	F = P
	S = 0
	G = aW + 9776512
U:
	if F == h {
		goto V
	}
	T = G + 4
	a7 = 0
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(T)))
	a9 = T + 4
	U = a7 + 1
	if a8 == F+U {
		T = a9
		a7 = U
		goto W
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a9-8)))
	b9 = Fn612(m, l0, l1, C, l3, l4, F, b8)
	a = m.M
	ba = U
	V = b9 + S
	W = a8
X:
	if W != -1 {
		F = W
		S = V
		G = G + ba<<2
		goto U
	}
	bb = a6
	bc = V
	goto f
u:
	aY = h + Q
	p = h
	R = h<<1 + 9813938
	d = aY
Y:
	D = p + 1
	if uint32(g) < uint32(D) {
		goto i
	}
	aZ = base.I32_div_s(D, int32(128))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[3]))))
	a0 = 8
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(R+(b1<<(uint(a0)%32)-aZ<<(uint(a0)%32))))))
	a1 = b2 * 12
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[4]))))
	if b3 != 0 {
		goto i
	}
	a2 = d + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	if a2 == b4+D {
		p = D
		R = R + 2
		d = a2
		goto Y
	}
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(l4)+148))
	if uint32(b5) <= uint32(aY) {
		goto Z
	}
aa:
	E = Q + h
	if base.B2i32(uint32(E) < uint32(x))&base.B2i32(uint32(x-1) <= uint32(d)) != 0 {
		goto T
	}
	if uint32(d) <= uint32(g) {
		goto g
	}
	if uint32(g+1) < uint32(E) {
		goto g
	}
	a3 = 255
	if uint32(a3) <= uint32(d) {
		goto ab
	}
	a4 = d
ac:
	if uint32(l) < uint32(d) {
		goto ad
	}
	a5 = l
ae:
	aQ = p + 1
	g = d
	l = a5
	aR = o
	goto p
s:
	aW = aV << 2
	P = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[8])))
	if l3&128 == 0 {
		goto h
	}
	if 127 < uint32(P) {
		goto h
	}
	goto t
Z:
	b6 = *(*int32)(unsafe.Add(a, uint32(l4)+152))
	if uint32(d) <= uint32(b6) {
		n = p + 1
		goto b
	}
	goto aa
ab:
	a4 = a3
	goto ac
ad:
	a5 = a4
	goto ae
V:
	b7 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ba = 1
	V = S
	W = b7
	goto X
v:
	be = bd
	goto w
x:
	X = b
	goto y
z:
	cc = *(*int32)(unsafe.Add(a, uint32(l4)+152))
	if uint32(X) < uint32(cc) {
		az = k
		goto c
	}
	goto A
B:
	H = i
	bg = k
af:
	bh = l0 + int32(uint32(H)>>3)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	Y = 1
	ce = int32(int64(cd) | int64(Y<<(uint(H&7)%32)))
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(ce)
	bi = bg + Y
	bj = H + Y
	if uint32(bj) <= uint32(q) {
		H = bj
		bg = bi
		goto af
	}
	Z = bi
	goto C
D:
	j = bk
	goto E
F:
	cf = 2
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cf)
	z = r + 1
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	if ab <= aa {
		aj = j
		ak = aa
		goto j
	}
	ac = aa
	ad = 9769648
ag:
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if j <= cg {
		e = ac
		goto ah
	}
	bl = ac + 1
	if ab != bl {
		ac = bl
		ad = ad + 4
		goto ag
	}
	e = ab
ah:
	bm = z + e
	if e <= 0 {
		bx = j
		al = e
		by = bm
		goto ai
	}
	bn = e & 3
	if bn == 0 {
		goto aj
	}
	ae = j
	af = e
	bo = bn
ak:
	ch = ae&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(z+af))) = uint8(ch)
	bp = 1
	ag = af - bp
	bq = int32(uint32(ae) >> 6)
	br = bo - bp
	if br != 0 {
		ae = bq
		af = ag
		bo = br
		goto ak
	}
	ah = bq
	bs = ag
	bt = z + ag
al:
	if uint32(e) < 4 {
		aj = ah
		ak = e
		goto j
	}
	s = ah
	bu = bs + 4
	t = bt
am:
	I = 63
	J = 128
	ci = s&I | J
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ci)
	cj = int32(uint32(s)>>6)&I | J
	*(*uint8)(unsafe.Add(a, uint32(t-1))) = uint8(cj)
	ck = int32(uint32(s)>>12)&I | J
	*(*uint8)(unsafe.Add(a, uint32(t-2))) = uint8(ck)
	cl = int32(uint32(s)>>18)&I | J
	*(*uint8)(unsafe.Add(a, uint32(t-3))) = uint8(cl)
	ai = 4
	bv = int32(uint32(s) >> 24)
	bw = bu - ai
	if ai < bw {
		s = bv
		bu = bw
		t = t - ai
		goto am
	}
	aj = bv
	ak = e
j:
	bx = aj
	al = ak
	by = z
ai:
	cm = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[7])))
	cn = cm | bx
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(cn)
	u = al + 1 + z
	goto G
aj:
	ah = j
	bs = e
	bt = bm
	goto al
K:
	at = b
	bH = f
	bI = bB
	goto M
}
func Fn1923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, b, aw, R, ax, r, ay, s, h, az, aA, t, aB, S, aC, C int32
	var D, T, U, V, u, W, v, X, aD, E, aE, F, aF, aG, aH, aI int32
	var Y, aJ, aK, aL, G, aM, aN, aO, aP, Z, aQ, H, aR, aS, aT, aU int32
	var aa, aV, I, aW, aX, aY, aZ, ab, a0, J, a1, ac, a2, a3, ad, a4 int32
	var a5, c, i, k, a6, d, e, j, l, f, g, n, o, p, K, ae int32
	var w, q, x, af, ag, L, N, ah, ai, aj, ak, al, am, O, P, an int32
	var ao, ap, aq, ar, as, y, z, A, B, Q, at, au int32
	av = m.G0
	b = av - 32
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aw != 6 {
		goto m
	}
	s = l0 + 48
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az == 8 {
		goto n
	}
	E = h
o:
	if E != 0 {
		goto p
	}
	Fn9530(m, 9, 1, 0, 18, s)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
m:
	R = 6
	Fn9529(m, R, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	r = 0
	Fn9530(m, 1, r, r, r, r)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		goto b
	}
a:
	return
g:
	G = l0 + 80
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aM == 4 {
		goto q
	}
	aO = Fn9553(m, G, b+24, 3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto h
	}
	Z = 0
	Fn9530(m, 9, 3, Z, Z, G)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
p:
	aK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn9530(m, 3, 1, aK+16, 0, s)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
c:
	F = l0 - -64
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aF == 4 {
		goto r
	}
	aH = Fn9553(m, F, b+28, 2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto g
	}
	Y = 0
	Fn9530(m, 9, 2, Y, Y, F)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
n:
	if h == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if t == h {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aB&1 != 0 {
		goto s
	}
	V = t
t:
	u = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = base.B2i32(u == h)
	if u == h {
		v = W
		goto d
	}
	if u != 0 {
		V = u
		goto t
	}
	v = W
d:
	X = v
u:
	if X != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	E = aD
	goto o
s:
	S = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if S == 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)+288))
	C = aC
	D = S - 1
w:
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	U = base.B2i32(T == h)
	if T == h {
		v = U
		goto d
	}
	if D != 0 {
		C = C + 4
		D = D - 1
		goto w
	}
	v = U
	goto d
v:
	X = 0
	goto u
r:
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	goto g
h:
	H = l0 + 96
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aR == 4 {
		goto x
	}
	aT = Fn9553(m, H, b+20, 4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto i
	}
	aa = 0
	Fn9530(m, 9, 4, aa, aa, H)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
q:
	aN = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	goto h
i:
	I = l0 + 112
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aW == 4 {
		goto y
	}
	aY = Fn9553(m, I, b+16, 5)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto j
	}
	ab = 0
	Fn9530(m, 9, 5, ab, ab, I)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
x:
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aS
	goto i
j:
	J = l0 + 128
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if a1 == 4 {
		goto z
	}
	a2 = Fn9553(m, J, b+12, 6)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = a5
B:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	d = *(*int32)(unsafe.Add(a, uint32(a6-8)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j != l {
		goto e
	}
	if i != k {
		goto e
	}
	if e != 1 {
		goto e
	}
	Fn2120(m, d, j, i, c)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
y:
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	goto j
z:
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	c = ac
	goto B
A:
	ad = 0
	Fn9530(m, 9, 6, ad, ad, J)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
e:
	if l < j {
		goto C
	}
	f = j
D:
	if j < l {
		goto E
	}
	g = j
F:
	if k < i {
		goto G
	}
	n = i
H:
	if i < k {
		goto I
	}
	o = i
J:
	if 2 <= e {
		goto K
	}
	if base.B2i32(j != l)&base.B2i32(i != k) == 0 {
		goto L
	}
	Fn2124(m, d, f, n, g, n, c)
	a = m.M
	Fn2124(m, d, f, o, g, o, c)
	a = m.M
	aq = 1
	ar = n + aq
	as = o - aq
	Fn2124(m, d, f, ar, f, as, c)
	a = m.M
	Fn2124(m, d, g, ar, g, as, c)
	a = m.M
f:
	goto k
C:
	f = l
	goto D
E:
	g = l
	goto F
G:
	n = k
	goto H
I:
	o = k
	goto J
l:
	if y < w {
		goto f
	}
	z = w
M:
	A = q
N:
	Fn2120(m, d, A, z, c)
	a = m.M
	if A < q+e {
		A = A + 1
		goto N
	}
	if z < y {
		z = z + 1
		goto M
	}
	if x <= x+(e^-1) {
		goto f
	}
	B = w
O:
	Q = 0 - e
P:
	Fn2120(m, d, Q+x, B, c)
	a = m.M
	at = 1
	au = Q + at
	if au != at {
		Q = au
		goto P
	}
	if B < y {
		B = B + 1
		goto O
	}
	goto f
Q:
	y = K - e
	goto l
K:
	p = int32(uint32(e) >> 1)
	K = p + o
	ae = n - p
	w = ae + e
	q = f - p
	x = g + p
	if x < q {
		goto Q
	}
	af = 1
	ag = w
R:
	L = ag - 1
	N = q
	ah = g + p<<(uint(af)%32) - f + af
S:
	Fn2120(m, d, N, L, c)
	a = m.M
	ai = 1
	aj = ah - ai
	if aj != 0 {
		N = N + ai
		ah = aj
		goto S
	}
	if ae < L {
		ag = L
		goto R
	}
	ak = 1
	al = K - e
	am = al
T:
	O = am + 1
	P = q
	an = g + p<<(uint(ak)%32) - f + ak
U:
	Fn2120(m, d, P, O, c)
	a = m.M
	ao = 1
	ap = an - ao
	if ap != 0 {
		P = P + ao
		an = ap
		goto U
	}
	if O < K {
		am = O
		goto T
	}
	y = al
	goto l
L:
	Fn2124(m, d, f, n, g, o, c)
	a = m.M
	goto k
}
func Fn1995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, aH, aI, d, aJ, aK, ac, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, ad, A, ae, c, aU, B, h, aV, af, r, aW, s, aX, C, ag int32
	var ah, t, aY, ai, D, aZ, aj, a0, ak, a1, a2, al, a3, i, f, j int32
	var am, an, a4, ao, ap, E, F, G, aq, ar, u, k, H, as, I, at int32
	var l, au, n, g, v, J, a5, K, o, L, w, a6, av, a7, x, a8 int32
	var a9, ba, bb, bc, bd, N, aw, O, P, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, ax, p, ay, az, bn, bo, bp, aA, bq, br, aB, aC, bs, bt int32
	var bu, bv, q, aD, Q, aE, R, bw, bx, by, bz, y, aF, bA, bB, bC int32
	var bD, aG, bE, bF, S, T, U, V, W, bG, X, Y, Z, aa, bH, bI int32
	var z, ab, bJ, bK int32
	_, _, _ = a1, by, bE
	e = 0
	b = Fn2041(m, l1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	return
a:
	return
g:
	aI = m.G0
	d = aI - 16
	m.G0 = d
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	Fn2048(m, 103, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn2048(m, 100, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn2048(m, 50, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn2048(m, 0, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn2049(m, 2, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn2049(m, aQ, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn2049(m, aS, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ad = 64
	if l2 <= ad {
		goto i
	}
	A = l2
j:
	if 4096 <= A {
		goto k
	}
	ae = A
l:
	if l2 != 0 {
		goto m
	}
	c = 128
n:
	Fn2049(m, c, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if uint32(l3-3) < 4294967294 {
		goto o
	}
	B = l3
p:
	if ac != 0 {
		goto q
	}
	h = B
r:
	Fn2049(m, h, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	af = c - 1
	r = base.I32_div_s(aK+af, c)
	Fn2049(m, r, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	s = base.I32_div_s(af+aJ, c)
	Fn2049(m, s, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	switch h - 2 {
	case 0, 2:
		goto s
	default:
		i = 0
		f = e
		j = e
		am = e
		an = e
	}
t:
	Fn1989(m, l0, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 0 < s {
		goto u
	}
	R = e
v:
	switch h - 2 {
	case 0, 2:
		goto w
	default:
	}
x:
	if f == 0 {
		X = b
		Y = i
		Z = j
		aa = d
		goto y
	}
	S = b
	T = i
	U = f
	V = j
	W = d
d:
	Fn9443(m, U)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	X = S
	Y = T
	Z = V
	aa = W
y:
	if Z != 0 {
		goto z
	}
e:
	if Y == 0 {
		z = X
		ab = aa
		goto f
	}
	Fn9443(m, Y)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	z = X
	ab = aa
f:
	m.G0 = ab + 16
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.T0[bJ].(func(*base.Module, int32))(m, z)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto h
i:
	A = ad
	goto j
k:
	ae = 4096
	goto l
m:
	c = ae
	goto n
o:
	B = 2
	goto p
q:
	h = B + 2
	goto r
s:
	C = 0
	if ac != 0 {
		goto A
	}
	ag = C
B:
	ah = c << (uint(ag) % 32) * c
	t = Fn9503(m, ah, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if t == 0 {
		z = b
		ab = d
		goto f
	}
	ai = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_u(ah), float32(1.02))) + 12
	D = Fn9503(m, ai, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if D == 0 {
		goto C
	}
	aj = Fn2060(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ak = r * s
	a1 = Fn2059(m, b, aj+ak<<3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	al = Fn9503(m, ak<<6, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if al == 0 {
		S = b
		T = C
		U = t
		V = D
		W = d
		goto d
	}
	i = al
	f = t
	j = D
	am = ai
	an = aj
	goto t
A:
	ag = 2
	goto B
C:
	S = b
	T = C
	U = t
	V = 0
	W = d
	goto d
u:
	ao = 2
	ap = h - ao
	E = e
	F = e
D:
	if base.B2i32(r <= 0) == 0 {
		goto E
	}
	Q = E
F:
	aE = F + 1
	if aE != s {
		E = Q
		F = aE
		goto D
	}
	R = Q
	goto v
E:
	G = c * F
	aq = G + c
	ar = 0
	u = ar
	k = E
	H = ar
G:
	as = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G < I {
		goto H
	}
	az = as
I:
	switch ap {
	case 0, 2:
		goto J
	default:
		q = k
	}
b:
	aD = H + 1
	if aD != r {
		u = u + c<<(uint(ao)%32)
		k = q
		H = aD
		goto G
	}
	Q = q
	goto F
H:
	if aq < I {
		goto K
	}
	at = I
L:
	l = c * H
	au = l + c
	n = as
	g = G
M:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if au < v {
		goto N
	}
	J = v
O:
	switch ap {
	case 0, 2:
		goto P
	default:
	}
	if v <= l {
		p = n
		goto c
	}
	O = u
	P = l
Q:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if be != 0 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+g<<2)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk+P))))
	Fn2048(m, bl, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
S:
	ax = P + 1
	if ax < J {
		O = O + 4
		P = ax
		goto Q
	}
	p = n
c:
	ay = g + 1
	if ay < at {
		n = p
		g = ay
		goto M
	}
	az = p
	goto I
K:
	at = aq
	goto L
N:
	J = au
	goto O
P:
	if v <= l {
		p = n
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	K = u
	o = n
	L = l
T:
	if a5 != 0 {
		goto U
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb+g<<2)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+L))))
	*(*uint8)(unsafe.Add(a, uint32(o+f))) = uint8(bd)
	N = o + 1
V:
	aw = L + 1
	if aw < J {
		K = K + 4
		o = N
		L = aw
		goto T
	}
	p = N
	goto c
U:
	w = o + f
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	av = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+g<<(uint(av)%32))))
	x = *(*int32)(unsafe.Add(a, uint32(a7+K)))
	*(*uint8)(unsafe.Add(a, uint32(w+3))) = uint8(x)
	a8 = int32(uint32(x) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(w+av))) = uint8(a8)
	a9 = int32(uint32(x) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(w+1))) = uint8(a9)
	ba = int32(uint32(x)>>24) & 127
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ba)
	N = o + 4
	goto V
R:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+g<<2)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+O)))
	Fn2050(m, bh, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto S
J:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	bn = Fn13371(m, j, d+12, f, az)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto W
	}
	aA = i + k<<3
	bq = Fn2060(m, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bq
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aB
	aC = k + 1
	bs = Fn2057(m, j, aB, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if 0 < bs {
		q = aC
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	Fn2109(m, 2, 8788034, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	q = aC
	goto b
W:
	Fn2108(m, 8754359, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	q = k
	goto b
w:
	bw = Fn2060(m, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn2059(m, b, an)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if 0 < R {
		goto X
	}
Y:
	bE = Fn2059(m, b, bw)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto x
X:
	y = i
	aF = R
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn2050(m, bA, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y+4)))
	Fn2050(m, bC, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	aG = aF - 1
	if aG != 0 {
		y = y + 8
		aF = aG
		goto Z
	}
	goto Y
z:
	Fn9443(m, Z)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2289(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, A, d, e, f, B, C, D, E, F, G, H, I, J, K int64
	var p, q, r, s, L, g, h, i, t, N, u, O, v, P, w int64
	var c, Q, j, x, R, k, b, n, l, o int32
	if l1 == 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y + base.I64_extend_i32_u(l2)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(c+l2) <= 31 {
		goto b
	}
	j = l1 + l2
	if c != 0 {
		goto c
	}
	k = l1
d:
	if uint32(k+32) <= uint32(j) {
		goto e
	}
	l = k
f:
	if uint32(j) <= uint32(l) {
		goto a
	}
	o = j - l
	if o != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
a:
	return
b:
	if l2 != 0 {
		goto i
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = Q + l2
	return
i:
	base.MemoryCopy(m, l0+c+40, l1, l2)
	goto j
c:
	x = 32 - c
	if x != 0 {
		goto k
	}
l:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	d = -4417276706812531889
	e = 31
	f = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_rotl(z+A*d, e) * f
	B = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_rotl(B+C*d, e) * f
	D = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(D+E*d, e) * f
	F = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_rotl(F+G*d, e) * f
	k = l1 - R + 32
	goto d
k:
	base.MemoryCopy(m, l0+40+c, l1, x)
	goto l
e:
	H = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	b = k
	p = H
	q = I
	r = J
	s = K
m:
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	g = -4417276706812531889
	h = 31
	i = -7046029288634856825
	t = base.I64_rotl(L*g+s, h) * i
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	N = *(*int64)(unsafe.Add(a, uint32(b+8)))
	u = base.I64_rotl(N*g+r, h) * i
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
	O = *(*int64)(unsafe.Add(a, uint32(b+16)))
	v = base.I64_rotl(O*g+q, h) * i
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	P = *(*int64)(unsafe.Add(a, uint32(b+24)))
	w = base.I64_rotl(P*g+p, h) * i
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w
	n = b + 32
	if uint32(n) <= uint32(j-32) {
		b = n
		p = w
		q = v
		r = u
		s = t
		goto m
	}
	l = n
	goto f
g:
	base.MemoryCopy(m, l0+40, l, o)
	goto h
}
func Fn2417(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, e, b, aa, ab, ac, ad, w, ae, af, ag, t, h, ah, x, ai int32
	var y, aj, ak, al, c, am, d, z, an, i, A, ao, n, f, o, B int32
	var ap, aq, ar, C, D, p, E, F, G, as, at, au, av, aw, ax, ay int32
	var az, aA, H, aB, aC, I, aD, aE, J, K, aF, aG, aH, aI, L, N int32
	var O, aJ, aK, aL, aM, aN, aO, u, P, aP, aQ, aR, v, aS, j, Q int32
	var aT, q, g, R, r, aU, aV, aW, S, T, s, U, V, W, aX, X int32
	var aY, aZ, a0, a1, a2, a3, Y, a4, a5, Z, a6, a7, l, a8, a9, ba int32
	var bb int32
	var bc int64
	_, _, _, _, _, _ = aw, ay, aF, aH, aZ, a1
	k = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	Fn2376(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b))) = e + -20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + -16
	if ac == 8 {
		goto g
	}
	w = 0
h:
	ae = Fn9566(m, ab, w, 8702577, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	h = t - 16
	Fn2376(m, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = t - 8
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if ai == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	c = Fn11286(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	d = t - 12
	z = 0
	an = m.G0
	i = an - 16
	m.G0 = i
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if A == z {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = z
	f = ao
	o = A - 1
	B = k
j:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ap&4 != 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = ar
	D = n
	p = aq
	E = f + 24
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F != 0 {
		goto m
	}
	if o == 0 {
		goto c
	}
n:
	n = D
	f = E
	o = o - 1
	B = p
	goto j
a:
	return
b:
	m.G0 = b - -64
	return
g:
	w = l1 + 16
	goto h
i:
	y = 0
	Fn11878(m, y, 8895340, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
c:
	m.G0 = i + 16
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < H {
		goto o
	}
	I = H
p:
	*(*int32)(unsafe.Add(a, _consts[15])) = I
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aD {
		goto q
	}
	J = e + -8
	if J != 0 {
		goto r
	}
	K = 25538388
s:
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	aF = 25538368
	bc = *(*int64)(unsafe.Add(a, _consts[16]))
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, _consts[16])) = aG
	aH = 25538380
	aI = *(*int32)(unsafe.Add(a, _consts[17]))
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if L == 1 {
		goto t
	}
	N = 1807
u:
	if L == 2 {
		goto v
	}
	O = N
w:
	*(*int32)(unsafe.Add(a, _consts[17])) = O
	*(*int32)(unsafe.Add(a, _consts[18])) = e + -8
	Fn11346(m, c, 309, 1808, base.B2i32(l0 != 0))
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = aI
	*(*int64)(unsafe.Add(a, _consts[16])) = bc
	aK = *(*int32)(unsafe.Add(a, _consts[19]))
	if aK != 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 0 < aN {
		goto y
	}
	Fn2376(m, e+-8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	v = 0
	aS = m.G0
	j = aS - 16
	m.G0 = j
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Q == v {
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = v
	g = aT
	R = v
	r = Q - 1
z:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aU&4 != 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	S = aW
	T = q
	s = aV
	U = g + 24
B:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if V != 0 {
		goto C
	}
	if r == 0 {
		goto d
	}
D:
	q = T
	g = U
	R = s
	r = r - 1
	goto z
k:
	C = n
	D = n + 1
	p = B
	E = f + 16
	goto l
m:
	if F != 6 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(G)+12))
	at = Fn2369(m, G+16, as, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < av {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if p != 0 {
		goto E
	}
	ay = Fn11310(m, c, C, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
e:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < aA {
		goto c
	}
	if o != 0 {
		goto n
	}
	goto c
E:
	aw = Fn11293(m, c, p, i)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
o:
	Fn11322(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	I = aC
	goto p
q:
	Fn2384(m, h, 9174909)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
r:
	K = J
	goto s
t:
	N = 1806
	goto u
v:
	O = 1805
	goto w
x:
	Fn11322(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn2376(m, e+-8)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
y:
	Fn11322(m, c)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P != 0 {
		goto F
	}
	if h != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, _consts[15])) = u
I:
	Fn2376(m, e+-8)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
F:
	Fn2382(m, h, u, P+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto I
G:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	goto H
d:
	m.G0 = j + 16
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < Y {
		goto J
	}
	Z = Y
K:
	*(*int32)(unsafe.Add(a, _consts[15])) = Z
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < a6 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ba
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	Fn11805(m, e+-40)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 3
	goto b
A:
	S = q
	T = q + 1
	s = R
	U = g + 16
	goto B
C:
	if V != 6 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = Fn2370(m, W+16, int32(uint32(aX)>>1), d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if X == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if s != 0 {
		goto M
	}
	a1 = Fn11310(m, c, S, j)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < a3 {
		goto d
	}
	if r != 0 {
		goto D
	}
	goto d
M:
	aZ = Fn11293(m, c, s, j)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto f
J:
	Fn11322(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = a5
	goto K
L:
	Fn2384(m, h, 9165675)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
}
func Fn4419(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, e, Q, an, R, s, i, ao, t, u, S, v, T, ap, U, w int32
	var aq, j, x, k, ar, y, h, V, z, W, X, A, l, as, B, C int32
	var D, E, F, f, at, Y, Z, aa, n, au, G, H, I, J, g, ab int32
	var av, ac, ad, ae, o, aw, ax, af, K, p, ay, L, az, ag, N, ah int32
	var O, q, aA, ai, r, aB, P, aj, ak, al, a, b, am int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	Q = e - d
	if Q <= 1 {
		goto e
	}
f:
	an = int32(*(*uint8)(unsafe.Add(c, uint32(d))))
	switch an {
	case 0:
		goto b
	default:
	case 34:
		goto g
	case 39:
		goto h
	case 45:
		goto i
	case 47:
		goto j
	case 58:
		goto k
	case 63:
		goto l
	}
	R = 6
	s = d + 1
	if uint32(e) <= uint32(s) {
		a = s
		b = R
		goto a
	}
	i = s
m:
	ao = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	switch ao {
	case 0, 34, 39, 45, 47, 58, 63:
		goto n
	default:
	}
	t = i + 1
	if uint32(t) < uint32(e) {
		i = t
		goto m
	}
	a = t
	b = R
a:
	*(*int32)(unsafe.Add(c, uint32(l0)+4)) = a
	am = b
o:
	return am
e:
	if uint32(e-1) <= uint32(d) {
		am = 6
		goto o
	}
	goto f
b:
	al = 1
	a = d + al
	b = al
	goto a
c:
	if ak == 0 {
		goto b
	}
	a = aj
	b = 1
	goto a
k:
	az = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	switch az - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
		goto p
	case 10:
		goto q
	default:
		goto b
	}
l:
	ax = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if ax != 63 {
		goto r
	}
	af = 6
	K = d + 2
	if uint32(e) <= uint32(K) {
		a = K
		b = af
		goto a
	}
	p = K
s:
	ay = int32(*(*uint8)(unsafe.Add(c, uint32(p))))
	if ay == 63 {
		goto t
	}
	a = p
	b = 1
	goto a
u:
	G = u
	H = 0
	I = u
	J = S
v:
	if J != 34 {
		goto w
	}
	g = I + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = g
	if uint32(e) <= uint32(g) {
		goto x
	}
	ab = 1
	av = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if av != 34 {
		a = g
		b = ab
		goto a
	}
	ac = g
	ad = ab
	ae = g
y:
	o = ae + 1
	if uint32(e) <= uint32(o) {
		goto z
	}
	aw = int32(*(*uint8)(unsafe.Add(c, uint32(o))))
	G = ac
	H = ad
	I = o
	J = aw
	goto v
A:
	C = v
	D = 0
	E = v
	F = T
B:
	if F != 39 {
		goto C
	}
	f = E + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = f
	if uint32(e) <= uint32(f) {
		goto D
	}
	at = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if at != 39 {
		goto E
	}
	Y = f
	Z = 2
	aa = f
F:
	n = aa + 1
	if uint32(e) <= uint32(n) {
		goto G
	}
	au = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	C = Y
	D = Z
	E = n
	F = au
	goto B
H:
	l = w
I:
	as = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	if as != 10 {
		goto J
	}
	a = l
	b = 1
	goto a
n:
	a = i
	b = 1
	goto a
j:
	aq = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if aq != 42 {
		goto b
	}
	j = 6
	x = d + 2
	if uint32(e) <= uint32(x) {
		a = x
		b = j
		goto a
	}
	k = x
K:
	ar = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if ar != 42 {
		X = k
		goto d
	}
	y = k + 1
	if uint32(e) <= uint32(y) {
		a = y
		b = j
		goto a
	}
	h = y
L:
	V = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if V == 42 {
		goto M
	}
	if V != 47 {
		X = h
		goto d
	}
	W = 1
	a = h + W
	b = W
	goto a
i:
	ap = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if ap != 45 {
		goto b
	}
	U = 6
	w = d + 2
	if uint32(e) <= uint32(w) {
		a = w
		b = U
		goto a
	}
	goto H
h:
	v = d + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = v
	T = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if T == 0 {
		goto b
	}
	goto A
g:
	u = d + 1
	*(*int32)(unsafe.Add(c, uint32(l0))) = u
	S = int32(*(*uint8)(unsafe.Add(c, uint32(d)+1)))
	if S == 0 {
		goto b
	}
	goto u
N:
	a = A
	b = j
	goto a
d:
	A = X + 1
	if uint32(A) < uint32(e) {
		k = A
		goto K
	}
	goto N
M:
	z = h + 1
	if uint32(z) < uint32(e) {
		h = z
		goto L
	}
	a = z
	b = j
	goto a
J:
	B = l + 1
	if uint32(B) < uint32(e) {
		l = B
		goto I
	}
	a = B
	b = U
	goto a
E:
	a = f
	b = 1
	goto a
C:
	if F == 0 {
		aj = C
		ak = D
		goto c
	}
	Y = C
	Z = D
	aa = E
	goto F
D:
	a = f
	b = 6
	goto a
G:
	a = n
	b = 6
	goto a
x:
	a = g
	b = 6
	goto a
w:
	if J == 0 {
		aj = G
		ak = H
		goto c
	}
	ac = G
	ad = H
	ae = I
	goto y
z:
	a = o
	b = 6
	goto a
r:
	a = d + 1
	b = 3
	goto a
t:
	L = p + 1
	if uint32(L) < uint32(e) {
		p = L
		goto s
	}
	a = L
	b = af
	goto a
O:
	a = q
	b = 2
	goto a
P:
	r = N
Q:
	aB = int32(*(*uint8)(unsafe.Add(c, uint32(r))))
	if aB == 58 {
		goto R
	}
	a = r
	b = 1
	goto a
p:
	ah = 6
	O = d + 2
	if uint32(e) <= uint32(O) {
		a = O
		b = ah
		goto a
	}
	q = O
S:
	aA = int32(*(*uint8)(unsafe.Add(c, uint32(q))))
	switch aA - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 47, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74:
		goto T
	default:
		goto O
	}
q:
	ag = 6
	N = d + 2
	if uint32(e) <= uint32(N) {
		a = N
		b = ag
		goto a
	}
	goto P
U:
	a = d + Q
	b = ah
	goto a
T:
	ai = q + 1
	if ai != e {
		q = ai
		goto S
	}
	goto U
R:
	P = r + 1
	if uint32(P) < uint32(e) {
		r = P
		goto Q
	}
	a = P
	b = ag
	goto a
}
func Fn4462(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, N, b, O, P, Q, p, c, R, S, T, U, V, W, X, q int32
	var h, Y, r, Z, aa, ab, i, d, ac, s, ad, g, ae, af, t, ag int32
	var u, ah, ai, v, aj, w, x, y, z, ak, al, am, an, ao, A, ap int32
	var aq, B, ar, as, at, au, C, av, aw, D, ax, ay, az, aA, e, aB int32
	var aC, aD, aE, aF, E, aG, aH, F, aI, j, aJ, aK, aL, G, aM, aN int32
	var aO, aP, aQ, n, aR, aS, aT, aU, aV, aW, aX, H, aY, aZ, a0, a1 int32
	var I, a2, J, a3, a4, K, a5, a6, a7, k, L, l, a8, o, a9, ba int32
	var bb, bc int32
	_, _, _, _, _, _ = ar, ax, aO, aS, aZ, a6
	f = 0
	N = m.G0
	b = N - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b+80))) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b+76))) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b+72))) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b+68))) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 140
	P = Fn9565(m, O, 9288616, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(p-8)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if R == 0 {
		goto j
	}
	V = int32(*(*uint16)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(V)
	W = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if X != 0 {
		goto k
	}
l:
	i = c + 32
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+124))
	s = 0
	ad = *(*int32)(unsafe.Add(a, _consts[22]))
	g = Fn9269(m, ac, 8990974, s, s, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if g != 0 {
		goto m
	}
	z = 0
	Fn4470(m, c, z, 7, z, 8753018, 8979600, 971)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn28015(m, i, 9211274)
	a = m.M
	if al != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 144
	return
a:
	return
j:
	S = *(*int32)(unsafe.Add(a, uint32(p)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
k:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = q
	h = *(*int32)(unsafe.Add(a, uint32(c)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	r = Y - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r == q {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa&-1008 != 0 {
		goto c
	}
	Fn11215(m, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto l
p:
	Fn11600(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
d:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = Fn27164(m, az, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9443(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if e == 0 {
		goto q
	}
	if e == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	E = aF
s:
	if E != 3 {
		goto e
	}
	Fn27143(m, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	F = Fn27175(m, aH, b+96)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if F != -1 {
		goto t
	}
u:
	aZ = Fn9235(m, g, 3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	I = Fn27163(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if I != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
x:
	if w != 0 {
		goto y
	}
	C = 9
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	av = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw != 0 {
		goto A
	}
	D = 9069404
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	ax = Fn11852(m, b+100, 0, 9262294, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq != 0 {
		goto C
	}
	B = 9069404
D:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	ar = Fn11852(m, b+100, 0, 9262346, b+32)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
E:
	an = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	A = ao
	goto f
m:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	t = Fn27163(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if t != 0 {
		goto F
	}
G:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto x
	}
	if w != 0 {
		goto E
	}
	A = 9
	goto f
F:
	u = t
H:
	Fn27143(m, u)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	v = Fn27163(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if v != 0 {
		u = v
		goto H
	}
	goto G
n:
	Fn4332(m, c, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto o
C:
	B = ap
	goto D
y:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	au = int32(*(*int8)(unsafe.Add(a, uint32(at))))
	C = au
	goto z
A:
	D = av
	goto B
e:
	a6 = Fn9235(m, g, 3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	k = 0
	if e == k {
		o = k
		goto g
	}
	L = e + 132
I:
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	if l == 0 {
		o = k
		goto g
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(l)+4)))
	if 67 != a8 {
		L = l
		goto I
	}
	o = l + 5
g:
	Fn4470(m, c, k, 7, o, 0, 8979600, 1028)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn27143(m, e)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn28015(m, i, 9211274)
	a = m.M
	if bb != 0 {
		goto J
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE != 0 {
	}
	goto e
r:
	E = 7
	goto s
t:
	j = F
K:
	if 0 < j {
		goto L
	}
	n = 0
	Fn4470(m, c, n, 7, n, n, 8979600, 1014)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn9235(m, g, 3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn28015(m, i, 9211274)
	a = m.M
	if aU == 0 {
		goto i
	}
M:
	Fn4332(m, c, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
N:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn28045(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	H = Fn27175(m, aX, b+96)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if H != -1 {
		j = H
		goto K
	}
	goto u
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = Fn9245(m, g, aJ, j)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == j {
		goto N
	}
	G = 0
	Fn4470(m, c, G, 7, G, 8832660, 8979600, 1005)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn28045(m, aN)
	a = m.M
	aO = Fn9235(m, g, 3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn28015(m, i, 9211274)
	a = m.M
	if aQ != 0 {
		goto M
	}
	goto i
v:
	J = I
O:
	Fn27143(m, J)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	K = Fn27163(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if K != 0 {
		J = K
		goto O
	}
	goto w
J:
	Fn4332(m, c, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5092(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, b, aj, ak, al, c, am, an, ao, ap, aq, ar, as, at, e, n int32
	var au, H, av, I, aw, ax, ay, v, J, az, aA, aB, aC, aD, d, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, f, o, aM, K, aN, L, aO, aP, aQ int32
	var w, N, aR, aS, aT, aU, aV, O, aW, aX, aY, p, aZ, P, Q, x int32
	var g, y, k, R, z, S, T, q, r, U, V, a0, a1, a2, A, a3 int32
	var a4, h, a5, a6, W, a7, B, a8, X, a9, ba, Y, bb, bc, bd, s int32
	var be, Z, aa, C, i, D, l, ab, E, ac, ad, t, u, ae, af, bf int32
	var bg, bh, F, bi, bj, j, bk, bl, ag, bm, G, bn, ah, bo int32
	_, _, _, _ = an, aF, aX, bc
	ai = m.G0
	b = ai - 16
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch aj - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	Fn9522(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	Fn9443(m, n)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if Y == 0 {
		goto k
	}
	if Y&2 != 0 {
		goto f
	}
	s = Fn5463(m, c, b+12)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if s != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	Fn9443(m, o)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d)+120)))
	if O == 0 {
		goto n
	}
	if O&2 != 0 {
		goto h
	}
	p = Fn5463(m, d, b+12)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if p != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aC == 8 {
		goto q
	}
r:
	aE = *(*int32)(unsafe.Add(a, _consts[23]))
	aF = Fn9987(m, aE, 8413250, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ak == 8 {
		goto t
	}
u:
	am = *(*int32)(unsafe.Add(a, _consts[23]))
	an = Fn9987(m, am, 8413250, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	as = Fn5323(m, l0, c, 9065622, b, b+4, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == -1 {
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if au&2 != 0 {
		goto y
	}
	az = Fn5451(m, c, n, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 <= az {
		goto e
	}
	Fn9443(m, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	ap = Fn5550(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 <= ap {
		goto w
	}
	Fn5017(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto v
t:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(al-8)))
	if c != 0 {
		goto z
	}
	goto u
a:
	return
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	H = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if H != 0 {
		goto A
	}
B:
	Fn11750(m, c+136, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+140))
	v = ay
	J = ax
C:
	if e != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e + v
	goto e
A:
	av = *(*int32)(unsafe.Add(a, uint32(c)+144))
	I = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(e) < uint32(av-I) {
		v = I
		J = H
		goto C
	}
	goto B
D:
	base.MemoryCopy(m, v+J, n, e)
	goto E
F:
	aK = Fn5320(m, l0, d, 9065622, b, b+4, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == -1 {
		goto G
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	if aM&2 != 0 {
		goto H
	}
	aR = Fn5451(m, d, o, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 <= aR {
		goto g
	}
	Fn9443(m, o)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	aH = Fn5550(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 <= aH {
		goto F
	}
	Fn5017(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto s
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(aD-8)))
	if d != 0 {
		goto I
	}
	goto r
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	K = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if K != 0 {
		goto J
	}
K:
	Fn11750(m, d+136, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+136))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+140))
	w = aQ
	N = aP
L:
	if f != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = f + w
	goto g
J:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+144))
	L = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if uint32(f) < uint32(aN-L) {
		w = L
		N = K
		goto L
	}
	goto K
M:
	base.MemoryCopy(m, w+N, o, f)
	goto N
n:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = Fn5459(m, l0, l1, d, 0, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = Fn5554(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(A))) = 3827
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+172)))
	*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(a4)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if a5 != 10 {
		goto O
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if X&65280 == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a9 + 1
	goto b
o:
	P = 9123169
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Q == 0 {
		goto P
	}
	x = p + 1
	g = P
	y = 6
	k = Q
Q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != R {
		q = g
		r = k
		goto c
	}
	if R == 0 {
		q = g
		r = k
		goto c
	}
	if y == 0 {
		q = g
		r = k
		goto c
	}
	z = 1
	S = g + z
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if T != 0 {
		x = x + z
		g = S
		y = y - z
		k = T
		goto Q
	}
	q = S
	r = 0
c:
	U = q
	V = r
R:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	Fn9443(m, p)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if V-a0 == 0 {
		goto h
	}
	goto p
P:
	U = P
	V = 0
	goto R
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if W&65280 == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a7 + 1
	goto b
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = Fn5495(m, l0, l1, c, 0, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = Fn5554(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(F))) = 3822
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(F)+4)) = uint8(bj)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bk != 10 {
		goto S
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if ah&65280 == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bo + 1
	goto b
l:
	Z = 9123169
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aa == 0 {
		goto T
	}
	C = s + 1
	i = Z
	D = 6
	l = aa
U:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if l != ab {
		t = i
		u = l
		goto d
	}
	if ab == 0 {
		t = i
		u = l
		goto d
	}
	if D == 0 {
		t = i
		u = l
		goto d
	}
	E = 1
	ac = i + E
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ad != 0 {
		C = C + E
		i = ac
		D = D - E
		l = ad
		goto U
	}
	t = ac
	u = 0
d:
	ae = t
	af = u
V:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	Fn9443(m, s)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if af-bf == 0 {
		goto f
	}
	goto m
T:
	ae = Z
	af = 0
	goto V
S:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if ag&65280 == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bm + 1
	goto b
}
func Fn5168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, b, aj, ak, al, c, am, an, ao, ap, aq, ar, as, at, e, n int32
	var au, H, av, I, aw, ax, ay, v, J, az, aA, aB, aC, aD, d, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, f, o, aM, K, aN, L, aO, aP, aQ int32
	var w, N, aR, aS, aT, aU, aV, O, aW, aX, aY, p, aZ, P, Q, x int32
	var g, y, k, R, z, S, T, q, r, U, V, a0, a1, a2, A, a3 int32
	var a4, h, a5, a6, W, a7, B, a8, X, a9, ba, Y, bb, bc, bd, s int32
	var be, Z, aa, C, i, D, l, ab, E, ac, ad, t, u, ae, af, bf int32
	var bg, bh, F, bi, bj, j, bk, bl, ag, bm, G, bn, ah, bo int32
	_, _, _, _ = an, aF, aX, bc
	ai = m.G0
	b = ai - 16
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch aj - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	Fn9522(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	Fn9443(m, n)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if Y == 0 {
		goto k
	}
	if Y&2 != 0 {
		goto f
	}
	s = Fn5463(m, c, b+12)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if s != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	Fn9443(m, o)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d)+120)))
	if O == 0 {
		goto n
	}
	if O&2 != 0 {
		goto h
	}
	p = Fn5463(m, d, b+12)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if p != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aC == 8 {
		goto q
	}
r:
	aE = *(*int32)(unsafe.Add(a, _consts[23]))
	aF = Fn9987(m, aE, 8413250, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ak == 8 {
		goto t
	}
u:
	am = *(*int32)(unsafe.Add(a, _consts[23]))
	an = Fn9987(m, am, 8413250, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	as = Fn5323(m, l0, c, 9016060, b, b+4, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == -1 {
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if au&2 != 0 {
		goto y
	}
	az = Fn5451(m, c, n, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 <= az {
		goto e
	}
	Fn9443(m, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	ap = Fn5550(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 <= ap {
		goto w
	}
	Fn5017(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto v
t:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(al-8)))
	if c != 0 {
		goto z
	}
	goto u
a:
	return
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	H = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if H != 0 {
		goto A
	}
B:
	Fn11750(m, c+136, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+140))
	v = ay
	J = ax
C:
	if e != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e + v
	goto e
A:
	av = *(*int32)(unsafe.Add(a, uint32(c)+144))
	I = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(e) < uint32(av-I) {
		v = I
		J = H
		goto C
	}
	goto B
D:
	base.MemoryCopy(m, v+J, n, e)
	goto E
F:
	aK = Fn5320(m, l0, d, 9016060, b, b+4, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == -1 {
		goto G
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	if aM&2 != 0 {
		goto H
	}
	aR = Fn5451(m, d, o, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 <= aR {
		goto g
	}
	Fn9443(m, o)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	aH = Fn5550(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 <= aH {
		goto F
	}
	Fn5017(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto s
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(aD-8)))
	if d != 0 {
		goto I
	}
	goto r
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	K = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if K != 0 {
		goto J
	}
K:
	Fn11750(m, d+136, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+136))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+140))
	w = aQ
	N = aP
L:
	if f != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = f + w
	goto g
J:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+144))
	L = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if uint32(f) < uint32(aN-L) {
		w = L
		N = K
		goto L
	}
	goto K
M:
	base.MemoryCopy(m, w+N, o, f)
	goto N
n:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = Fn5465(m, l0, l1, d, 0, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = Fn5554(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(A))) = 3848
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+172)))
	*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(a4)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if a5 != 10 {
		goto O
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if X&65280 == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a9 + 1
	goto b
o:
	P = 9123169
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Q == 0 {
		goto P
	}
	x = p + 1
	g = P
	y = 6
	k = Q
Q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != R {
		q = g
		r = k
		goto c
	}
	if R == 0 {
		q = g
		r = k
		goto c
	}
	if y == 0 {
		q = g
		r = k
		goto c
	}
	z = 1
	S = g + z
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if T != 0 {
		x = x + z
		g = S
		y = y - z
		k = T
		goto Q
	}
	q = S
	r = 0
c:
	U = q
	V = r
R:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	Fn9443(m, p)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if V-a0 == 0 {
		goto h
	}
	goto p
P:
	U = P
	V = 0
	goto R
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if W&65280 == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a7 + 1
	goto b
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = Fn5465(m, l0, l1, c, 0, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = Fn5554(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(F))) = 3848
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(F)+4)) = uint8(bj)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bk != 10 {
		goto S
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if ah&65280 == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bo + 1
	goto b
l:
	Z = 9123169
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aa == 0 {
		goto T
	}
	C = s + 1
	i = Z
	D = 6
	l = aa
U:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if l != ab {
		t = i
		u = l
		goto d
	}
	if ab == 0 {
		t = i
		u = l
		goto d
	}
	if D == 0 {
		t = i
		u = l
		goto d
	}
	E = 1
	ac = i + E
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ad != 0 {
		C = C + E
		i = ac
		D = D - E
		l = ad
		goto U
	}
	t = ac
	u = 0
d:
	ae = t
	af = u
V:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	Fn9443(m, s)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if af-bf == 0 {
		goto f
	}
	goto m
T:
	ae = Z
	af = 0
	goto V
S:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if ag&65280 == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bm + 1
	goto b
}
func Fn5169(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ai, b, aj, ak, al, c, am, an, ao, ap, aq, ar, as, at, e, n int32
	var au, H, av, I, aw, ax, ay, v, J, az, aA, aB, aC, aD, d, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, f, o, aM, K, aN, L, aO, aP, aQ int32
	var w, N, aR, aS, aT, aU, aV, O, aW, aX, aY, p, aZ, P, Q, x int32
	var g, y, k, R, z, S, T, q, r, U, V, a0, a1, a2, A, a3 int32
	var a4, h, a5, a6, W, a7, B, a8, X, a9, ba, Y, bb, bc, bd, s int32
	var be, Z, aa, C, i, D, l, ab, E, ac, ad, t, u, ae, af, bf int32
	var bg, bh, F, bi, bj, j, bk, bl, ag, bm, G, bn, ah, bo int32
	_, _, _, _ = an, aF, aX, bc
	ai = m.G0
	b = ai - 16
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch aj - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	Fn9522(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	Fn9443(m, n)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if Y == 0 {
		goto k
	}
	if Y&2 != 0 {
		goto f
	}
	s = Fn5463(m, c, b+12)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if s != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	Fn9443(m, o)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d)+120)))
	if O == 0 {
		goto n
	}
	if O&2 != 0 {
		goto h
	}
	p = Fn5463(m, d, b+12)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if p != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aC == 8 {
		goto q
	}
r:
	aE = *(*int32)(unsafe.Add(a, _consts[23]))
	aF = Fn9987(m, aE, 8413250, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ak == 8 {
		goto t
	}
u:
	am = *(*int32)(unsafe.Add(a, _consts[23]))
	an = Fn9987(m, am, 8413250, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	as = Fn5323(m, l0, c, 9074685, b, b+4, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == -1 {
		goto x
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if au&2 != 0 {
		goto y
	}
	az = Fn5451(m, c, n, e)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 <= az {
		goto e
	}
	Fn9443(m, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	ap = Fn5550(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 <= ap {
		goto w
	}
	Fn5017(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto v
t:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(al-8)))
	if c != 0 {
		goto z
	}
	goto u
a:
	return
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	H = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if H != 0 {
		goto A
	}
B:
	Fn11750(m, c+136, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+140))
	v = ay
	J = ax
C:
	if e != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = e + v
	goto e
A:
	av = *(*int32)(unsafe.Add(a, uint32(c)+144))
	I = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(e) < uint32(av-I) {
		v = I
		J = H
		goto C
	}
	goto B
D:
	base.MemoryCopy(m, v+J, n, e)
	goto E
F:
	aK = Fn5320(m, l0, d, 9074685, b, b+4, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == -1 {
		goto G
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+120)))
	if aM&2 != 0 {
		goto H
	}
	aR = Fn5451(m, d, o, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 <= aR {
		goto g
	}
	Fn9443(m, o)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
I:
	aH = Fn5550(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if 0 <= aH {
		goto F
	}
	Fn5017(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto s
q:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(aD-8)))
	if d != 0 {
		goto I
	}
	goto r
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	K = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if K != 0 {
		goto J
	}
K:
	Fn11750(m, d+136, f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+136))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+140))
	w = aQ
	N = aP
L:
	if f != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = f + w
	goto g
J:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+144))
	L = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if uint32(f) < uint32(aN-L) {
		w = L
		N = K
		goto L
	}
	goto K
M:
	base.MemoryCopy(m, w+N, o, f)
	goto N
n:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = Fn5465(m, l0, l1, d, 0, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = Fn5554(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(A))) = 3848
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+172)))
	*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(a4)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if a5 != 10 {
		goto O
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if X&65280 == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a9 + 1
	goto b
o:
	P = 9123169
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Q == 0 {
		goto P
	}
	x = p + 1
	g = P
	y = 6
	k = Q
Q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if k != R {
		q = g
		r = k
		goto c
	}
	if R == 0 {
		q = g
		r = k
		goto c
	}
	if y == 0 {
		q = g
		r = k
		goto c
	}
	z = 1
	S = g + z
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if T != 0 {
		x = x + z
		g = S
		y = y - z
		k = T
		goto Q
	}
	q = S
	r = 0
c:
	U = q
	V = r
R:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	Fn9443(m, p)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if V-a0 == 0 {
		goto h
	}
	goto p
P:
	U = P
	V = 0
	goto R
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if W&65280 == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a7 + 1
	goto b
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = Fn5465(m, l0, l1, c, 0, bb)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = Fn5554(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(F))) = 3848
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(F)+4)) = uint8(bj)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if bk != 10 {
		goto S
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	if ah&65280 == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bo + 1
	goto b
l:
	Z = 9123169
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aa == 0 {
		goto T
	}
	C = s + 1
	i = Z
	D = 6
	l = aa
U:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if l != ab {
		t = i
		u = l
		goto d
	}
	if ab == 0 {
		t = i
		u = l
		goto d
	}
	if D == 0 {
		t = i
		u = l
		goto d
	}
	E = 1
	ac = i + E
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ad != 0 {
		C = C + E
		i = ac
		D = D - E
		l = ad
		goto U
	}
	t = ac
	u = 0
d:
	ae = t
	af = u
V:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	Fn9443(m, s)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if af-bf == 0 {
		goto f
	}
	goto m
T:
	ae = Z
	af = 0
	goto V
S:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if ag&65280 == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bm + 1
	goto b
}
func Fn7331(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, bi, b, F, bj, bk, G, aq, ar, as, bl, bm, c, at, au, av int32
	var aw, ax, bn, H, I, J, K, bo, k, bp, ay, bq, az, br, bs, L int32
	var N, bt, aA, O, aB, v, w, bu, aC, bv, bw, aD, P, aE, Q, x int32
	var bx, by, bz, R, y, bA, bB, aF, aG, bC, l, aH, bD, aI, d, bE int32
	var bF, bG, bH, n, bI, bJ, bK, o, bL, bM, bN, bO, p, bP, bQ, bR int32
	var bS, aJ, aK, bT, bU, bV, bW, bX, aL, q, S, z, bY, T, U, h int32
	var aM, V, aN, W, aO, X, aP, aQ, aR, Y, bZ, aS, Z, aT, aU, A int32
	var b0, e, b1, b2, b3, b4, b5, r, b6, b7, aV, aW, s, aa, B, b8 int32
	var ab, ac, i, aX, ad, aY, ae, aZ, af, a0, a1, a2, ag, b9, a3, ah int32
	var a4, a5, C, ca, f, cb, cc, cd, ce, cf, a6, t, ai, D, cg, aj int32
	var ak, j, a7, al, a8, am, a9, an, ba, bb, bc, ao, ch, bd, ap, be int32
	var bf, E, ci, g, cj, ck, cl, cm, cn, bg, bh int32
	_, _, _, _, _, _, _, _ = bq, br, b2, b4, cc, ce, ck, cm
	u = 0
	bi = m.G0
	b = bi - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(F) {
		goto r
	}
	if F == 0 {
		goto s
	}
	G = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq != 6 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	c = bm
m:
	at = 1
	if F != 2 {
		k = at
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if au == 3 {
		k = at
		goto f
	}
	av = 2
	if au == av {
		goto u
	}
	aw = l0 - -64
	ax = Fn9550(m, aw, 2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ax != 2 {
		goto v
	}
	H = av
	I = aw
	J = 2
	K = 9
n:
	Fn9530(m, K, J, 0, H, I)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
j:
	m.G0 = b + 32
	return
k:
	bA = Fn11261(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bA
	aF = *(*int32)(unsafe.Add(a, _consts[24]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if aG == 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	l = bC
	aH = aG * 24
w:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if bD == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l+20)))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if y != 0 {
		goto x
	}
y:
	if aI != 0 {
		goto z
	}
A:
	if R != 0 {
		goto B
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if r != 0 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(t)+16)))
	if 57 < ai {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ai <= 47 {
		goto D
	}
E:
	aj = t + 16
	ak = b + 8
	j = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	al = base.B2i32(a7 == 45)
	a8 = aj + al
	am = int32(*(*int8)(unsafe.Add(a, uint32(a8))))
	if base.B2i32(am == 48)&base.B2i32(2 <= uint32(D)) != 0 {
		g = j
		goto c
	}
	a9 = D - al
	if 10 < a9 {
		g = j
		goto c
	}
	if base.B2i32(a9 == 10)&base.B2i32(51 <= am) != 0 {
		g = j
		goto c
	}
	an = am - 48
	*(*int32)(unsafe.Add(a, uint32(ak))) = an
	if a7 == 45 {
		goto F
	}
	ba = 1
G:
	if D != ba {
		goto H
	}
	E = an
I:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ci == 45 {
		goto J
	}
	if E < 0 {
		g = j
		goto c
	}
K:
	g = 1
c:
	if g == 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ck = Fn11310(m, a6, cj, 25638056)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
b:
	bg = 24
	bh = aH - bg
	if bh != 0 {
		l = l + bg
		aH = bh
		goto w
	}
	goto j
f:
	Fn11410(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ay = 0
	if c == ay {
		R = k
		y = ay
		goto k
	}
	bq = 25637252
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if az == 0 {
		goto L
	}
	L = az
M:
	N = *(*int32)(unsafe.Add(a, _consts[25]))
	bt = *(*int32)(unsafe.Add(a, _consts[26]))
	aA = *(*int32)(unsafe.Add(a, uint32(N+(bt|L)<<2)))
	if aA == -1 {
		goto N
	}
	O = aA + N
	aB = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aB == c {
		Q = O
		goto o
	}
	v = O
	w = aB
O:
	bu = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bu != L {
		goto l
	}
	if w == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aC != bv {
		goto l
	}
	bw = Fn28009(m, w+16, c+16, aC)
	a = m.M
	if bw == 0 {
		Q = v
		goto o
	}
l:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aD == -1 {
		goto P
	}
	P = aD + N
	aE = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aE != c {
		v = P
		w = aE
		goto O
	}
	Q = P
o:
	x = Q
p:
	if x == 0 {
		goto Q
	}
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+84))
	R = k
	y = bz
	goto k
v:
	k = base.B2i32(ax != 0)
	goto f
u:
	k = 0
	goto f
r:
	Fn9529(m, 0, 2)
	a = m.M
	bj = m.ExcPending
	if bj == 0 {
		H = u
		I = u
		J = u
		K = 1
		goto n
	}
a:
	return
s:
	Fn11410(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	R = 1
	y = 0
	goto k
t:
	ar = 1
	if aq == ar {
		c = u
		goto m
	}
	as = Fn9547(m, G, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if as != 0 {
		c = as
		goto m
	}
	H = 5
	I = G
	J = ar
	K = 9
	goto n
L:
	br = Fn11774(m, c)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = bs
	goto M
N:
	x = 0
	goto p
P:
	x = 0
	goto p
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn8929(m, 0, 2, 8882616, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto j
x:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if bE != y {
		goto b
	}
	goto y
z:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+16)))
	if bF == 0 {
		goto b
	}
	goto A
B:
	bG = Fn11261(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != 0 {
		goto R
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if o != 0 {
		goto S
	}
	Fn9578(m, b+8, 8781188, 12)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
q:
	p = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if p != 0 {
		goto T
	}
	Fn9578(m, b+8, 8781176, 11)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	if aK != 0 {
		goto V
	}
	Fn9578(m, b+8, 8781085, 21)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
W:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	Fn9577(m, b+8, 8512142, 6, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	S = int32(*(*int8)(unsafe.Add(a, uint32(q)+16)))
	if 57 < S {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if S <= 47 {
		goto X
	}
Y:
	T = q + 16
	U = b + 28
	h = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	V = base.B2i32(aM == 45)
	aN = T + V
	W = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	if base.B2i32(W == 48)&base.B2i32(2 <= uint32(z)) != 0 {
		e = h
		goto d
	}
	aO = z - V
	if 10 < aO {
		e = h
		goto d
	}
	if base.B2i32(aO == 10)&base.B2i32(51 <= W) != 0 {
		e = h
		goto d
	}
	X = W - 48
	*(*int32)(unsafe.Add(a, uint32(U))) = X
	if aM == 45 {
		goto Z
	}
	aP = 1
aa:
	if z != aP {
		goto ab
	}
	A = X
ac:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b0 == 45 {
		goto ad
	}
	if A < 0 {
		e = h
		goto d
	}
ae:
	e = 1
d:
	if e == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b2 = Fn11310(m, aL, b1, b+8)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto b
R:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bI&64 == 0 {
		goto af
	}
ag:
	Fn9581(m, b+8, 8781188, 12, n)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto q
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ + 1
	goto ag
S:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bL&64 == 0 {
		goto ah
	}
ai:
	Fn9581(m, b+8, 8781188, 12, o)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto q
ah:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bM + 1
	goto ai
T:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bP&64 == 0 {
		goto aj
	}
ak:
	Fn9581(m, b+8, 8781176, 11, p)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto U
aj:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ + 1
	goto ak
V:
	bT = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	Fn9583(m, b+8, 8781085, 21, aK, bT)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto W
h:
	b4 = Fn11293(m, aL, q, b+8)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto b
X:
	if S != 45 {
		goto h
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if uint32((bY-58)&255) < 246 {
		goto h
	}
	goto Y
Z:
	aP = 2
	goto aa
ab:
	aQ = V ^ -1 + z
	aR = X
	Y = aN + 1
al:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aS = (bZ - 48) & 255
	if 9 < uint32(aS) {
		e = h
		goto d
	}
	Z = aR*10 + aS
	*(*int32)(unsafe.Add(a, uint32(U))) = Z
	aT = 1
	aU = aQ - aT
	if aU != 0 {
		aQ = aU
		aR = Z
		Y = Y + aT
		goto al
	}
	A = Z
	goto ac
ad:
	if A-1 < 0 {
		e = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 0 - A
	goto ae
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if b6&64 != 0 {
		goto am
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b7 + 1
	aV = 262
an:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	if 57 < aa {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aa <= 47 {
		goto ao
	}
ap:
	ab = s + 16
	ac = b + 28
	i = 0
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ad = base.B2i32(aX == 45)
	aY = ab + ad
	ae = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if base.B2i32(ae == 48)&base.B2i32(2 <= uint32(B)) != 0 {
		f = i
		goto e
	}
	aZ = B - ad
	if 10 < aZ {
		f = i
		goto e
	}
	if base.B2i32(aZ == 10)&base.B2i32(51 <= ae) != 0 {
		f = i
		goto e
	}
	af = ae - 48
	*(*int32)(unsafe.Add(a, uint32(ac))) = af
	if aX == 45 {
		goto aq
	}
	a0 = 1
ar:
	if B != a0 {
		goto as
	}
	C = af
at:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ca == 45 {
		goto au
	}
	if C < 0 {
		f = i
		goto e
	}
av:
	f = 1
e:
	if f == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cc = Fn11310(m, aW, cb, b+8)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
am:
	aV = 6
	goto an
i:
	ce = Fn11293(m, aW, s, b+8)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
ao:
	if aa != 45 {
		goto i
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if uint32((b8-58)&255) < 246 {
		goto i
	}
	goto ap
aq:
	a0 = 2
	goto ar
as:
	a1 = ad ^ -1 + B
	a2 = af
	ag = aY + 1
aw:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	a3 = (b9 - 48) & 255
	if 9 < uint32(a3) {
		f = i
		goto e
	}
	ah = a2*10 + a3
	*(*int32)(unsafe.Add(a, uint32(ac))) = ah
	a4 = 1
	a5 = a1 - a4
	if a5 != 0 {
		a1 = a5
		a2 = ah
		ag = ag + a4
		goto aw
	}
	C = ah
	goto at
au:
	if C-1 < 0 {
		f = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0 - C
	goto av
g:
	cm = Fn11293(m, a6, t, 25638056)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
D:
	if ai != 45 {
		goto g
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if uint32((cg-58)&255) < 246 {
		goto g
	}
	goto E
F:
	ba = 2
	goto G
H:
	bb = al ^ -1 + D
	bc = an
	ao = a8 + 1
ax:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bd = (ch - 48) & 255
	if 9 < uint32(bd) {
		g = j
		goto c
	}
	ap = bc*10 + bd
	*(*int32)(unsafe.Add(a, uint32(ak))) = ap
	be = 1
	bf = bb - be
	if bf != 0 {
		bb = bf
		bc = ap
		ao = ao + be
		goto ax
	}
	E = ap
	goto I
J:
	if E-1 < 0 {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 0 - E
	goto K
}
func Fn7505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, ai, aZ, aj, a0, a1, a2, I, a3, a4, a5, a6, o, p, l, f int32
	var b, g, c, h, d, i, e, t, j, u, k, v, q, J, w, x int32
	var ak, n, y, K, al, am, an, r, ao, ap, aq, L, ar, as, a7, a8 int32
	var a9, N, O, z, P, A, at, au, av, Q, aw, ax, ay, R, ba, bb int32
	var bc, S, az, aA, aB, T, bd, aC, aD, be, D, E, aE, bf, bg, B int32
	var F, C, aF, bh, bi, U, aG, aH, aI, aJ, G, H, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, aY int32
	s = 0
	if l2 != 0 {
		goto q
	}
	ai = s
r:
	if ai == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
t:
	switch a1 {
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
	case 5:
		goto z
	case 6:
		goto A
	default:
		goto t
	}
q:
	ai = l1
	goto r
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aZ != 0 {
		goto B
	}
	aj = 0
C:
	return aj
B:
	aj = 4
	goto C
a:
	f = p
	g = a3
	h = a4
	i = I
	t = a6
	u = a2
	v = o
	J = a5
	x = a0
	l = f
	b = g
	c = h
	d = i
	e = t
	j = u
	k = v
	q = J
	w = x
b:
	switch l {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	default:
	}
	B = d
	F = j
	C = q
J:
	if uint32(e) <= uint32(C) {
		goto K
	}
	if F != 0 {
		goto L
	}
	aL = 6
	aM = B
	aN = C
M:
	aO = aL
	aP = aM
	aQ = 0
	aR = aN
	aS = 2
N:
	V = aO
	W = b
	X = c
	Y = aS
	Z = aQ
	aa = aP
	ab = aR
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(l4))) = Z
	*(*int32)(unsafe.Add(a, uint32(l3))) = aa
	return Y
A:
	o = s
	p = 6
	goto a
y:
	o = s
	p = 2
	goto a
x:
	o = s
	p = 4
	goto a
w:
	o = s
	p = 3
	goto a
u:
	o = s
	p = 0
	goto a
z:
	o = I
	p = 5
	goto a
v:
	o = I
	p = 1
	goto a
O:
	aY = 1
	f = aY
	g = n ^ -1 + b
	h = K + aY
	u = y + j
	v = al
	l = f
	b = g
	c = h
	j = u
	k = v
	goto b
e:
	f = 0
	g = ac
	h = ad
	i = ae
	t = af
	u = ag
	J = ah
	l = f
	b = g
	c = h
	d = i
	e = t
	j = u
	q = J
	goto b
j:
	V = aV
	W = 0
	X = c
	Y = aX
	Z = j
	aa = aW
	ab = q
	goto i
k:
	aV = aU
	aW = k
	aX = 0
	goto j
l:
	aV = aT
	aW = d
	aX = 0
	goto j
P:
	f = 5
	g = b - aK
	h = c + aK
	t = H
	v = G
	l = f
	b = g
	c = h
	e = t
	k = v
	goto b
Q:
	f = 4
	g = aw
	h = ax
	i = z
	x = av
	l = f
	b = g
	c = h
	d = i
	w = x
	goto b
c:
	aK = 1
	goto P
R:
	G = k
	H = e + 1
	goto c
m:
	V = 0
	W = aH
	X = K
	Y = aJ
	Z = aI
	aa = n + d
	ab = q
	goto i
S:
	aG = 0
	aH = aG
	aI = y + j
	aJ = aG
	goto m
T:
	aH = b + y
	aI = 0
	aJ = 2
	goto m
U:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(T+e))))
	if bf == bg {
		goto R
	}
	f = 6
	i = k
	l = f
	d = i
	goto b
d:
	aE = 0
	ac = D
	ad = E
	ae = k
	af = aE
	ag = j
	ah = aE
	goto e
I:
	if b == 0 {
		goto V
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if T != 0 {
		goto f
	}
	if e != 1 {
		goto f
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bd != 10 {
		goto f
	}
	aC = 1
	D = b - aC
	E = c + aC
	goto d
W:
	G = d
	H = e + 1
	goto c
n:
	aO = aA
	aP = aB
	aQ = j
	aR = q
	aS = 3
	goto N
g:
	az = 1
	f = 2
	g = b - az
	h = c + az
	i = S
	l = f
	b = g
	c = h
	d = i
	goto b
X:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e) < uint32(ba) {
		goto Y
	}
Z:
	if R == 9 {
		S = d
		goto g
	}
	if R != 32 {
		aA = ao
		aB = d
		goto n
	}
	S = d
	goto g
H:
	if j != 0 {
		goto aa
	}
	aL = 3
	aM = d
	aN = q
	goto M
h:
	A = O & 255
	if base.B2i32(uint32(A-48) < 10)|base.B2i32(uint32(A|32-97) < 6) == 0 {
		aA = N
		aB = z
		goto n
	}
	if 64 < uint32(A) {
		goto ab
	}
	at = -48
ac:
	if 96 < uint32(A) {
		goto ad
	}
	au = at
ae:
	av = au + A | w<<4
	Q = 1
	aw = b - Q
	ax = c + Q
	if P&Q != 0 {
		goto Q
	}
	f = 3
	g = aw
	h = ax
	i = z
	x = av
	l = f
	b = g
	c = h
	d = i
	w = x
	goto b
G:
	if b == 0 {
		goto af
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	N = 2
	O = a9
	z = d
	P = 1
	goto h
ag:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = base.B2i32(ap|e == 0)
	if r != 13 {
		goto o
	}
	if aq == 0 {
		goto o
	}
	G = k
	H = 1
	goto c
p:
	S = k
	goto g
ah:
	if r != 32 {
		goto ag
	}
	goto p
F:
	ao = 4
	if b != 0 {
		goto X
	}
	aT = ao
	goto l
E:
	if b == 0 {
		goto ai
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r != 9 {
		goto ah
	}
	goto p
D:
	ak = 0
	n = ak
	y = ak
aj:
	K = n + c
	if n == b {
		goto S
	}
	al = n + d
	am = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if am == 61 {
		goto O
	}
	if n == j {
		goto T
	}
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(am)
	an = 1
	n = n + an
	y = y - an
	goto aj
ai:
	aU = 1
	goto k
o:
	L = 1
	if aq^L|base.B2i32(r != 10) == 0 {
		goto ak
	}
	as = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(a7) <= uint32(e) {
		goto al
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+ap))))
	if a8 != r {
		goto am
	}
	G = k
	H = e + 1
	goto c
ak:
	ar = 1
	D = b - ar
	E = c + ar
	goto d
al:
	N = L
	O = r
	z = k
	P = as
	goto h
am:
	N = L
	O = r
	z = k
	P = as
	goto h
af:
	aT = 2
	goto l
ab:
	at = -55
	goto ac
ad:
	au = -87
	goto ae
aa:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(w)
	ay = 1
	ac = b
	ad = c
	ae = d + ay
	af = e
	ag = j - ay
	ah = q
	goto e
Y:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb+e))))
	if R == bc {
		goto W
	}
	goto Z
V:
	aU = 5
	goto k
f:
	if e != 0 {
		goto an
	}
	aD = 1
ao:
	if aD == 0 {
		D = b
		E = c
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(e) < uint32(be) {
		goto U
	}
	D = b
	E = c
	goto d
an:
	aD = T
	goto ao
K:
	aF = 0
	ac = b
	ad = c
	ae = B
	af = aF
	ag = F
	ah = aF
	goto e
L:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh+C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bi)
	U = 1
	B = B + U
	F = F - U
	C = C + U
	goto J
}
func Fn7510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, ah, c, ai, l, n, aj, K, p, aO, L, B, e, ak, aP, r int32
	var s, t, b, o, g, C, u, w, q, f, h, D, d, V, x, W int32
	var al, X, am, Y, an, E, ao, Z, ap, aq, ar, F, aa, as, G, at int32
	var ab, ac, au, av, aw, N, ax, aQ, ay, az, aA, ad, aB, aC, aR, aD int32
	var O, ae, H, aS, y, aE, aF, aT, af, aG, aH, aU, aI, aJ, ag, v int32
	var z, I, J, P, Q, R, S, T, i, j, k, aK, U, aL, aM, aN int32
	A = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah == A {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = ah
	l = A
	n = A
	aj = A
n:
	K = 0
	p = Fn9150(m, ai)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if L == 0 {
		i = K
		j = l
		k = n
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)+12))
	e = B + L
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch ak {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	case 8:
		i = K
		j = l
		k = n
		goto a
	case 9:
		Q = K
		R = L
		S = l
		T = n
		goto d
	default:
	}
x:
	goto x
g:
	if l4 != 0 {
		goto y
	}
z:
	return 2
m:
	aN = A
	goto g
A:
	aN = aK
	goto g
a:
	aK = aj + L
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = i
	U = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if p != U {
		goto B
	}
C:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aM != 0 {
		ai = aM
		l = j
		n = k
		aj = aK
		goto n
	}
	goto A
o:
	return 0
d:
	i = Q + R
	j = S
	k = T
	goto a
b:
	o = B
	C = K
	w = B
	f = t
	D = r
	V = s
	W = B
	X = ak
	Y = 0
	b = o
	g = C
	u = w
	q = f
	h = D
	d = V
	x = W
	al = X
	am = Y
c:
	switch q {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	default:
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aI = aU
K:
	if aI&255 == 10 {
		goto L
	}
	v = b
	z = x
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 9
	if uint32(e) <= uint32(v) {
		i = g
		j = h
		k = d
		goto a
	}
	I = e - v
	if v == z {
		Q = g
		R = I
		S = h
		T = d
		goto d
	}
	if I == 0 {
		Q = g
		R = I
		S = h
		T = d
		goto d
	}
	base.MemoryCopy(m, z, v, I)
	Q = g
	R = I
	S = h
	T = d
	goto d
w:
	r = l
	s = n
	t = 7
	goto b
v:
	r = l
	s = n
	t = 6
	goto b
t:
	r = l
	s = n
	t = 4
	goto b
s:
	r = l
	s = n
	t = 3
	goto b
r:
	r = l
	s = n
	t = 2
	goto b
q:
	r = l
	s = n
	t = 1
	goto b
p:
	r = l
	s = n
	t = 0
	goto b
u:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	r = aP
	s = B
	t = 5
	goto b
f:
	if J == e {
		i = g
		j = h
		k = d
		goto a
	}
	o = J
	w = P
	f = 2
	b = o
	u = w
	q = f
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	J = ag
	P = ag
	goto f
M:
	if am != 0 {
		v = b
		z = x
		goto e
	}
	ag = b
	goto h
N:
	o = aH
	f = 7
	b = o
	q = f
	goto c
O:
	o = aF
	C = aE
	f = 6
	D = y
	W = b + y
	b = o
	g = C
	q = f
	h = D
	x = W
	goto c
P:
	f = 5
	D = O
	V = ae
	q = f
	h = D
	d = V
	goto c
Q:
	w = aC
	f = 4
	u = w
	q = f
	goto c
J:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aG != 13 {
		aI = aG
		goto K
	}
	aH = b + 1
	if aH != e {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 7
	i = g
	j = h
	k = d
	goto a
I:
	H = e - d
	if uint32(h) <= uint32(H) {
		goto R
	}
	if b != d {
		goto S
	}
	af = h
T:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = af - H
	i = g + H
	j = af
	k = d
	goto a
i:
	if aD&255 != 10 {
		goto U
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto V
	}
	ae = u + 1
	if ae != e {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	i = g
	j = O
	k = ae
	goto a
H:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aD = aR
	goto i
G:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aB != 13 {
		aD = aB
		goto i
	}
	aC = u + 1
	if aC != e {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	i = g
	j = h
	k = d
	goto a
F:
	if uint32(e) <= uint32(b) {
		aA = b
		goto j
	}
	N = b
	ax = e - b
W:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	switch aQ - 10 {
	case 0, 3:
		aA = N
		goto j
	default:
	}
	ay = 1
	az = ax - ay
	if az != 0 {
		N = N + ay
		ax = az
		goto W
	}
	ad = e
X:
	if ad == e {
		i = g
		j = h
		k = d
		goto a
	}
	o = x
	w = ad
	f = 3
	b = o
	u = w
	q = f
	goto c
E:
	if uint32(e) <= uint32(b) {
		J = b
		P = b
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ao = (E - 48) & 255
	if uint32(ao) < 10 {
		Z = ao
		goto k
	}
	if 6 <= uint32((E-65)&255) {
		goto Y
	}
	Z = E - 55
k:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 268435455 < uint32(ap) {
		v = b
		z = x
		goto e
	}
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aq
	ar = ap<<4 + Z
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if e-b == aq {
		J = e
		P = b
		goto f
	}
	F = b + 1
	aa = ar
	as = b ^ -1 + e
Z:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	at = (G - 48) & 255
	if uint32(at) <= 9 {
		ab = at
		goto l
	}
	if uint32((G-65)&255) <= 5 {
		goto aa
	}
	if 5 < uint32((G-97)&255) {
		goto ab
	}
	ab = G - 87
l:
	if 268435455 < uint32(aa) {
		goto ac
	}
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	au = aa<<4 + ab
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	av = F + ac
	aw = as - ac
	if aw != 0 {
		F = av
		aa = au
		as = aw
		goto Z
	}
	J = av
	P = b
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	an = 1
	C = al
	f = an
	Y = an
	g = C
	q = f
	am = Y
	goto c
Y:
	if 5 < uint32((E-97)&255) {
		goto M
	}
	Z = E - 87
	goto k
aa:
	ab = G - 55
	goto l
ab:
	ag = F
	goto h
ac:
	v = F
	z = x
	goto e
j:
	ad = aA
	goto X
U:
	v = u
	z = b
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8
	i = g
	j = O
	k = d
	goto a
R:
	if b != d {
		goto ad
	}
	y = h
ae:
	aE = g + y
	aF = y + d
	if aF != e {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 6
	i = aE
	j = y
	k = d
	goto a
ad:
	if h != 0 {
		goto af
	}
ag:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	y = aS
	goto ae
af:
	base.MemoryCopy(m, b, d, h)
	goto ag
S:
	if H != 0 {
		goto ah
	}
ai:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	af = aT
	goto T
ah:
	base.MemoryCopy(m, b, d, H)
	goto ai
L:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	aJ = b + 1
	if uint32(e) <= uint32(aJ) {
		i = g
		j = h
		k = d
		goto a
	}
	o = aJ
	f = 0
	X = g
	b = o
	q = f
	al = X
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = U
	if U != 0 {
		goto aj
	}
	aL = l3
ak:
	*(*int32)(unsafe.Add(a, uint32(aL))) = p
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = p
	goto C
aj:
	aL = U
	goto ak
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aN
	goto z
}
func Fn7645(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var az, d, P, aA, l, aB, A, e, aC, aD, n, aE, Q, aF, B, C int32
	var R, S, T, o, U, p, V, aG, D, aH, aI, aJ, aK, aL, E, W int32
	var q, X, r, F, s, aM, aN, h, G, Y, aO, Z, t, g, aP, aa int32
	var aQ, H, I, ab, ac, ad, u, ae, v, af, aR, ag, aS, i, ah, aT int32
	var c, aU, aV, aW, aX, ai, j, aj, aY, aZ, a0, ak, a1, al, a2, am int32
	var an, w, a3, a4, ao, J, x, a5, ap, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, b, aq, y, bg, K, bh, ar, bi, bj, bk, bl, as, bm int32
	var L, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, N, at, z int32
	var au, bz, av, bA, k, bB, bC, bD, bE, aw, bF, bG, bH, f, bI, ax int32
	var bJ, bK, bL, bM, bN, O, bO, bP, bQ, ay, bR, bS int32
	_, _, _, _, _, _, _ = aW, ba, be, bo, br, bv, bR
	az = m.G0
	d = az - 32
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P&-2 != 2 {
		goto n
	}
	A = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[27]))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aC == 8 {
		goto o
	}
	D = e
p:
	if D != 0 {
		goto q
	}
	Fn9530(m, 9, 1, 0, 18, A)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	return
n:
	Fn9529(m, 2, 3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = 0
	Fn9530(m, 1, l, l, l, l)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		goto b
	}
a:
	return
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	W = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if W == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	X = 8
	r = q - X
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = F - 16
	aM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h = aN
	G = 0
	Y = W
s:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	switch aO {
	case 0:
		i = G
		goto i
	default:
	case 8:
		goto t
	}
c:
	Fn9537(m, 2, 8528136, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
q:
	aK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn9530(m, 3, 1, aK+16, 0, A)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
d:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aI == 7 {
		goto r
	}
	Fn9530(m, 9, 2, 0, 6, l0 - -64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
o:
	if e == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	n = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if n == e {
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aE&1 != 0 {
		goto u
	}
	T = n
v:
	o = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = base.B2i32(o == e)
	if o == e {
		p = U
		goto e
	}
	if o != 0 {
		T = o
		goto v
	}
	p = U
e:
	V = p
w:
	if V != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, _consts[27]))
	D = aG
	goto p
u:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+272))
	if Q == 0 {
		goto x
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)+288))
	B = aF
	C = Q - 1
y:
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	S = base.B2i32(R == e)
	if R == e {
		p = S
		goto e
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto y
	}
	p = S
	goto e
x:
	V = 0
	goto w
z:
	c = Fn9142(m, r)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if c == -1 {
		goto A
	}
	ai = F - 12
	j = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aY&4 != 0 {
		goto B
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al+(a2|c)<<2)))
	if am == -1 {
		J = aj
		goto f
	}
	an = am
C:
	w = an + al
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if a3 != c {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if a4 != 0 {
		goto j
	}
	x = w
k:
	if x != 0 {
		goto D
	}
E:
	bd = *(*int32)(unsafe.Add(a, _consts[28]))
	be = Fn9574(m, l1, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b-48))) = 0
	aq = b - 52
	*(*int32)(unsafe.Add(a, uint32(aq))) = i
	y = b - 56
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bg + 1
	if P != 2 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b-32))) = 1
l:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	bk = Fn9133(m, bj, c, i, y)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bt + 1
	bu = *(*int32)(unsafe.Add(a, uint32(ai)))
	bv = Fn11307(m, bu, c, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b-12))) = c
	*(*int32)(unsafe.Add(a, uint32(b-16))) = s
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(b-24))) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	N = 0
	at = *(*int32)(unsafe.Add(a, _consts[29]))
	if at <= N {
		k = N
		goto m
	}
	z = 25636784
	au = at
H:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if by != bz {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z+4)))
	k = bA
m:
	*(*int32)(unsafe.Add(a, uint32(b-20))) = k
	if k == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if bB == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bC&65 != 1 {
		goto g
	}
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(F-8))) = uint8(bD)
g:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if bE != 25491148 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q-4)))
	if aw == 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aw)))
	bG = *(*int32)(unsafe.Add(a, _consts[30]))
	bH = *(*int32)(unsafe.Add(a, _consts[31]))
	f = Fn11509(m, bF, 0, bG, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+136))
	if ax == 0 {
		goto J
	}
	ay = ax
K:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	bR = Fn11307(m, ay, base.I32_rotl(y, int32(29)), d+16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b-8))) = f
	goto b
L:
	if i != 0 {
		goto z
	}
	goto c
i:
	ah = Y - 1
	if ah != 0 {
		h = h + (aM<<1&X ^ 24)
		G = i
		Y = ah
		goto s
	}
	goto L
t:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	g = *(*int32)(unsafe.Add(a, _consts[32]))
	if t != g {
		goto M
	}
	ag = Z
N:
	aS = *(*int32)(unsafe.Add(a, uint32(ag-8)))
	i = int32(int64(int32(1)<<(uint(aS-1)%32)) | int64(G))
	goto i
M:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aP&1 != 0 {
		goto O
	}
	ad = t
P:
	u = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = base.B2i32(u == g)
	if u == g {
		v = ae
		goto h
	}
	if u != 0 {
		ad = u
		goto P
	}
	v = ae
h:
	af = v
Q:
	if af == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = aR
	goto N
O:
	aa = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if aa == 0 {
		goto R
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+288))
	H = aQ
	I = aa - 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	ac = base.B2i32(ab == g)
	if ab == g {
		v = ac
		goto h
	}
	if I != 0 {
		H = H + 4
		I = I - 1
		goto S
	}
	v = ac
	goto h
R:
	af = 0
	goto Q
A:
	aV = *(*int32)(unsafe.Add(a, _consts[33]))
	aW = Fn9987(m, aV, 8760982, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
f:
	x = J
	goto k
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(c) < uint32(aZ) {
		goto T
	}
U:
	x = 0
	goto k
T:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ak = a0 + c<<4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+8)))
	if a1 != 0 {
		J = ak
		goto f
	}
	goto U
V:
	J = aj
	goto f
j:
	ao = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ao != -1 {
		an = ao
		goto C
	}
	goto V
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = a5 - 56
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	a7 = Fn9142(m, a6)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == c {
		goto W
	}
	Fn7624(m, s, ap)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto E
W:
	a9 = *(*int32)(unsafe.Add(a, _consts[34]))
	ba = Fn9987(m, a9, 8936735, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
F:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b-32))) = ar
	*(*int32)(unsafe.Add(a, uint32(b-36))) = bh
	*(*int32)(unsafe.Add(a, uint32(b-40))) = K
	if ar&65280 == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bi + 1
	goto l
G:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if as == 0 {
		goto X
	}
	bm = *(*int32)(unsafe.Add(a, uint32(as)+8))
	L = bm
Y:
	if L == 4 {
		goto Z
	}
	bq = *(*int32)(unsafe.Add(a, _consts[35]))
	br = Fn9987(m, bq, 8835725, L)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
X:
	L = 3
	goto Y
Z:
	bn = *(*int32)(unsafe.Add(a, _consts[34]))
	bo = Fn9987(m, bn, 8936735, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
I:
	av = au - 1
	if av != 0 {
		z = z + 8
		au = av
		goto H
	}
	k = N
	goto m
J:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	if bJ&1 != 0 {
		goto aa
	}
	bM = Fn9467(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	O = bM
ab:
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = O
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+64)))
	Fn11260(m, O, 4, 0, bO&1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+136))
	ay = bQ
	goto K
aa:
	bK = Fn9441(m, 44)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	O = bK
	goto ab
}
func Fn9143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, c, e, ab, ac, ad, v, ae, af, ag, ah, h, ai, aj, ak, w int32
	var al, am, x, an, y, ao, ap, aq, ar, as, z, at, A, B, p, C int32
	var f, g, q, i, j, D, k, r, E, au, F, l, av, s, n, G int32
	var H, aw, ax, I, b, J, K, L, ay, N, az, O, P, t, o, aA int32
	var aB, Q, aC, aD, aE, R, S, aF, aG, aH, T, U, aI, aJ, V, aK int32
	var aL, W, aM, aN, X, aO, aP, aQ, aR, Y, aS, Z, aT, aU, u, aV int32
	var aW, d int32
	var aX, aY, aZ, a0 int64
	_, _, _, _ = ab, ag, aD, aV
	aa = m.G0
	c = aa - 48
	m.G0 = c
	e = l1 & 536870911
	if l2 == 0 {
		goto d
	}
	if 4294967292 < uint32(e-6) {
		goto d
	}
	ab = Fn9251(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if v == 0 {
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if ae&1 != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ag = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, af, 0, c+40)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
d:
	if e == 4 {
		goto p
	}
	if e == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aG == 0 {
		goto r
	}
	switch e - 3 {
	case 0, 2:
		goto f
	default:
	}
s:
	T = -1
	if l3 == 0 {
		d = T
		goto b
	}
	U = 0
	Fn9221(m, l0, U, 2, 1, 51, 8698763, U)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = T
b:
	m.G0 = c + 48
	return d
a:
	return 0
p:
	h = -1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ai != 0 {
		d = h
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj != 0 {
		d = h
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if w == 0 {
		d = h
		goto b
	}
	al = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l0, 4, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		d = h
		goto b
	}
	d = 0
	goto b
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	Y = aQ - aR
	if Y <= 0 {
		goto g
	}
	if l1&536870912 != 0 {
		goto g
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if aS&96 == 64 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	Z = 0
	Fn9221(m, l0, Z, 2, Z, 53, 9289139, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
g:
	if e != 0 {
		goto h
	}
	if l2 == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aU
h:
	u = 0
	if l1&1073741824 == u {
		d = u
		goto b
	}
	aV = Fn9235(m, l0, 7)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = u
	goto b
q:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x != 0 {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an != 25493472 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[36]))
	if y == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ao != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ap != 0 {
		goto e
	}
	aq = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, 0, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if aq == 0 {
		goto c
	}
u:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+66)))
	z = (as - 97) & 255
	if uint32(z) <= 22 {
		goto v
	}
	A = 119
w:
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(A)
	B = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+67)))
	if p == 0 {
		s = B
		goto i
	}
	if p == 98 {
		f = B
		g = 0
		goto j
	}
	if p == 43 {
		goto x
	}
	C = 0
	f = C
	g = C
j:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if q == 0 {
		k = g
		r = f
		goto k
	}
	if q == 98 {
		goto y
	}
	if q != 43 {
		i = g
		j = f
		goto l
	}
	i = 1
	j = f
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if D == 98 {
		E = i
		goto m
	}
	if D != 43 {
		k = i
		r = j
		goto k
	}
	k = 1
	r = j
k:
	if r != 0 {
		E = k
		goto m
	}
	F = k
	l = 1
z:
	if F == 0 {
		s = l
		goto i
	}
	av = 43
	*(*uint8)(unsafe.Add(a, uint32(c+40+l))) = uint8(av)
	s = l + 1
i:
	n = c + 40
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(n+s))) = uint8(G)
	aX = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aY
	H = c + 16
	aw = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	ax = Fn28008(m, 8995088, aw, 4)
	a = m.M
	if ax == G {
		goto A
	}
	I = 0
	b = Fn28044(m, 1184)
	a = m.M
	if b == I {
		o = I
		goto n
	}
	J = 0
	base.MemoryFill(m, b, J, int32(128))
	K = 43
	L = Fn28014(m, n, K)
	a = m.M
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ay == K {
		goto B
	}
	N = J
C:
	if N == 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0
	P = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 18454
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 18455
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 18456
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 18457
	aZ = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 156
	t = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	if t != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[39])) = b
	o = b
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	if o != 0 {
		goto H
	}
	R = 0
	S = 1
	Fn9221(m, l0, R, S, S, 50, 8927436, R)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = -1
	goto b
t:
	if l2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	goto c
e:
	if l2 == 0 {
		goto c
	}
	goto u
v:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[40]))))
	A = at
	goto w
x:
	f = 0
	g = 1
	goto j
m:
	au = 98
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(au)
	F = E
	l = 2
	goto z
y:
	i = g
	j = 1
	goto l
A:
	*(*int32)(unsafe.Add(a, _consts[13])) = 28
	o = 0
	goto n
B:
	N = L
	goto C
D:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if az == 114 {
		goto I
	}
	O = 4
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	goto E
I:
	O = 8
	goto J
F:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = b
	goto G
H:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	aB = aA&65439 | 64
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(aB)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if Q <= 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = Fn27975(m, aC, Q, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	if V != 0 {
		goto K
	}
o:
	W = -1
	if l3 == 0 {
		d = W
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	X = 2
	aO = *(*int32)(unsafe.Add(a, uint32(e<<(uint(X)%32))+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aN
	Fn9221(m, l0, 0, X, 1, 51, 8569199, c+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	d = W
	goto b
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aH == 0 {
		goto f
	}
	switch e - 3 {
	case 0, 2:
		goto f
	default:
		goto s
	}
K:
	aK = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto c
	}
	goto o
	goto o
}
func Fn9214(m *base.Module, l0 int32) {
	a := m.M
	var W, r, f, X, aG, Y, s, aH, aI, H, aJ, d, Z, aa, ab, aK int32
	var aL, ac, aM, aN, aO, k, aP, ad, t, g, aQ, ae, aR, I, J, af int32
	var ag, ah, u, ai, v, aj, aS, ak, al, am, an, aT, c, ao, ap, aU int32
	var aV, aq, aW, aX, aY, l, aZ, ar, w, h, a0, as, a1, K, L, at int32
	var au, av, x, aw, y, ax, a2, ay, N, a3, a4, z, e, i, j, O int32
	var P, az, a5, aA, a6, aB, a7, a8, A, a9, Q, ba, bb, R, bc, aC int32
	var bd, be, B, bf, S, n, o, b, C, D, E, T, aD, bg, bh, aE int32
	var aF, U, V, F, p, q, G, bi, bj, bk, bl, bm, bn, bo int32
	_, _, _, _, _ = aG, a5, bc, bj, bl
	W = *(*int32)(unsafe.Add(a, _consts[42]))
	if W != 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, _consts[43]))
	if r == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	aG = 25563384
	Y = *(*int32)(unsafe.Add(a, _consts[44]))
	s = Y - 1
	*(*int32)(unsafe.Add(a, _consts[44])) = s
	aH = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(s) <= uint32(aH) {
		H = X
		goto h
	}
	if uint32(s) <= 8 {
		H = s*12 + 25563392
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, _consts[46]))
	H = aI + Y*12 - 120
h:
	*(*int32)(unsafe.Add(a, _consts[43])) = H
	if f == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	if l0 != 0 {
		goto q
	}
	d = aJ
r:
	if d == 0 {
		goto s
	}
	aa = 8702188
	ab = 8852748
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = Fn28022(m, aa)
	a = m.M
	ac = Fn11258(m, aK, aa, aL)
	a = m.M
	if ac == 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	aN = Fn28022(m, ab)
	a = m.M
	aO = Fn11258(m, aM, ab, aN)
	a = m.M
	k = aO
u:
	if k == 0 {
		goto v
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aP != 8 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	t = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	g = *(*int32)(unsafe.Add(a, _consts[47]))
	if t != g {
		goto w
	}
	ak = ad
x:
	al = *(*int32)(unsafe.Add(a, uint32(ak-8)))
	if al == 3 {
		goto y
	}
	am = base.B2i32(al == 2)
z:
	c = am
j:
	ao = 8702188
	ap = 8806441
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = Fn28022(m, ao)
	a = m.M
	aq = Fn11258(m, aU, ao, aV)
	a = m.M
	if aq == 0 {
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aq)))
	aX = Fn28022(m, ap)
	a = m.M
	aY = Fn11258(m, aW, ap, aX)
	a = m.M
	l = aY
B:
	if l != 0 {
		goto C
	}
	z = int32(base.Ui32(int32(262657)) >> (uint(c<<3) % 32))
d:
	e = c
	i = base.B2i32(c == 0)
	j = z
b:
	O = f
D:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+20)))
	if P == 0 {
		goto E
	}
F:
	if d != 0 {
		goto G
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[43])) = R
	bc = 25563388
	aC = *(*int32)(unsafe.Add(a, _consts[45]))
	bd = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[45])) = bd
	Fn9215(m, R, f, e, P)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = aC
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(B) <= uint32(aC) {
		S = R
		goto k
	}
	if uint32(B) <= 8 {
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, _consts[46]))
	S = bf + B*12 - 108
k:
	*(*int32)(unsafe.Add(a, _consts[43])) = S
I:
	if i != 0 {
		goto J
	}
	n = 0
	o = n
	b = f
	C = n
	D = n
	E = n
	T = n
K:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch j&255 - 2 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto e
	default:
	}
l:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	if C == aE {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = b
	U = o
	V = b
	F = D
	p = E
	q = T
m:
	if aD != 0 {
		o = U
		b = aD
		C = V
		D = F
		E = p
		T = q
		goto K
	}
	if p != 0 {
		goto O
	}
P:
	if q == 0 {
		goto c
	}
	Fn9211(m, q)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
c:
	return
p:
	*(*int32)(unsafe.Add(a, _consts[42])) = W - 1
	return
J:
	Fn9211(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	return
q:
	d = l0
	goto r
s:
	Z = 1
	e = 0
	i = Z
	j = Z
	goto b
t:
	k = 0
	goto u
v:
	c = 0
	goto j
i:
	an = 0
	Fn11880(m, 8867720, an)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = an
	goto j
w:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aQ&1 != 0 {
		goto Q
	}
	ah = t
R:
	u = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = base.B2i32(u == g)
	if u == g {
		v = ai
		goto f
	}
	if u != 0 {
		ah = u
		goto R
	}
	v = ai
f:
	aj = v
S:
	if aj == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = aS
	goto x
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if ae == 0 {
		goto T
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)+288))
	I = aR
	J = ae - 1
U:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = base.B2i32(af == g)
	if af == g {
		v = ag
		goto f
	}
	if J != 0 {
		I = I + 4
		J = J - 1
		goto U
	}
	v = ag
	goto f
T:
	aj = 0
	goto S
y:
	am = 2
	goto z
a:
	return
n:
	Fn11880(m, 8806653, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	z = int32(base.Ui32(int32(262657)) >> (uint(c<<3) % 32))
	goto d
V:
	z = int32(base.Ui32(int32(262657)) >> (uint(c<<3) % 32))
	goto d
W:
	z = int32(base.Ui32(int32(262657)) >> (uint(c<<3) % 32))
	goto d
A:
	l = 0
	goto B
C:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aZ != 8 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	h = *(*int32)(unsafe.Add(a, _consts[48]))
	if w != h {
		goto X
	}
	ay = ar
Y:
	N = 1
	a3 = *(*int32)(unsafe.Add(a, uint32(ay-8)))
	switch a3 - N {
	case 0:
		goto W
	case 1:
		e = c
		i = N
		j = N
		goto b
	case 2:
		goto Z
	case 3:
		goto aa
	case 4:
		goto ab
	default:
		goto V
	}
X:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if a0&1 != 0 {
		goto ac
	}
	av = w
ad:
	x = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aw = base.B2i32(x == h)
	if x == h {
		y = aw
		goto g
	}
	if x != 0 {
		av = x
		goto ad
	}
	y = aw
g:
	ax = y
ae:
	if ax == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = a2
	goto Y
ac:
	as = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if as == 0 {
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+288))
	K = a1
	L = as - 1
ag:
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	au = base.B2i32(at == h)
	if at == h {
		y = au
		goto g
	}
	if L != 0 {
		K = K + 4
		L = L - 1
		goto ag
	}
	y = au
	goto g
af:
	ax = 0
	goto ae
ab:
	e = c
	i = 0
	j = 4
	goto b
Z:
	e = c
	i = 0
	j = 2
	goto b
aa:
	e = c
	i = 0
	j = 3
	goto b
E:
	az = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if az != 0 {
		O = az
		goto D
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	a5 = 25563388
	aA = *(*int32)(unsafe.Add(a, _consts[45]))
	a6 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[45])) = a6
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = a7 + 1
	Fn9215(m, d, f, e, P)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = aA
	A = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(A) <= uint32(aA) {
		Q = 0
		goto o
	}
	if uint32(A) <= 8 {
		goto ah
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[46]))
	Q = a9 + A*12 - 108
o:
	*(*int32)(unsafe.Add(a, _consts[43])) = Q
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn11505(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto I
ah:
	Q = A*12 + 25563392
	goto o
H:
	S = B*12 + 25563392
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if o != 0 {
		goto ai
	}
	aF = b
aj:
	U = b
	V = C
	F = D + 1
	p = aF
	q = T
	goto m
L:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bh == 0 {
		goto e
	}
	goto l
M:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bg != 1 {
		goto l
	}
	goto e
N:
	U = o
	V = b
	F = D
	p = E
	q = b
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = b
	aF = E
	goto aj
O:
	G = Fn9463(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	bj = 25563396
	bk = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, _consts[49])) = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bk
	bl = 25563400
	bm = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bm + 1
	goto P
}
func Fn9376(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, d, K, c, b, L, N, O, P, x, Q, R, S, g, T, U int32
	var V, h, W, X, Y, i, Z, aa, ab, j, ac, ad, ae, k, af, ag int32
	var ah, l, ai, aj, ak, n, al, am, an, o, ao, ap, aq, p, ar, as int32
	var at, e, au, av, aw, f, ax, ay, az, q, aA, aB, aC, y, aD, aE int32
	var z, A, aF, aG, aH, aI, aJ, aK, r, aL, aM, s, aN, aO, aP, t int32
	var aQ, aR, aS, B, aT, aU, aV, aW, aX, aY, aZ, a0, u, C, a1, a2 int32
	var a3, a4, D, a5, a6, a7, E, a8, a9, F, ba, bb, G, bc, bd, v int32
	var be, bf, bg, H, w, bh, bi, bj, I, bk, bl int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = L, O, Q, T, W, Z, ac, af, ai, al, ao, ar, au, ax, aA, aD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aF, aH, aJ, aO, aR, aT, aY, a3, a6, a8, ba, bc, be, bh, bk
	J = m.G0
	d = J - 176
	m.G0 = d
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = K + l1*56
	b = *(*int32)(unsafe.Add(a, _consts[51]))
	if 0 < l1 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = l1
	O = Fn27967(m, b, 9158215, d+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&1 != 0 {
		goto f
	}
	g = x
g:
	if g&4096 != 0 {
		goto h
	}
	h = g
i:
	if h&2 != 0 {
		goto j
	}
	i = h
k:
	if i&4 != 0 {
		goto l
	}
	j = i
m:
	if j&8 != 0 {
		goto n
	}
	k = j
o:
	if k&4112 != 0 {
		goto p
	}
	l = k
q:
	if l&32 != 0 {
		goto r
	}
	n = l
s:
	if n&64 != 0 {
		goto t
	}
	o = n
u:
	if o&128 != 0 {
		goto v
	}
	p = o
w:
	if p&256 != 0 {
		goto x
	}
	e = p
y:
	if l2&1 != 0 {
		f = e
		goto b
	}
	if e < 0 {
		f = e
		goto b
	}
	au = Fn27978(m, 8841272, 12, 1, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aw
b:
	if f&2048 != 0 {
		goto z
	}
	q = f
A:
	if q&65536 != 0 {
		goto B
	}
	y = q
C:
	if y&131072 != 0 {
		goto D
	}
E:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z != 0 {
		goto F
	}
	aH = Fn27978(m, 8392108, 6, 1, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
G:
	aJ = Fn27970(m, 10, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != 0 {
		goto H
	}
I:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aV != 0 {
		goto J
	}
K:
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 <= E {
		goto L
	}
M:
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 0 <= F {
		goto N
	}
O:
	G = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 <= G {
		goto P
	}
Q:
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if 0 <= v {
		goto R
	}
S:
	m.G0 = d + 176
	return
d:
	L = Fn27970(m, 10, b)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto e
	}
a:
	return
f:
	Q = Fn27978(m, 8450528, 6, 1, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = S
	goto g
h:
	T = Fn27978(m, 8427194, 5, 1, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = V
	goto i
j:
	W = Fn27978(m, 8424117, 7, 1, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = Y
	goto k
l:
	Z = Fn27978(m, 8485723, 7, 1, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = ab
	goto m
n:
	ac = Fn27978(m, 8473349, 5, 1, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = ae
	goto o
p:
	af = Fn27978(m, 8395284, 6, 1, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = ah
	goto q
r:
	ai = Fn27978(m, 8395416, 4, 1, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = ak
	goto s
t:
	al = Fn27978(m, 8743590, 6, 1, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = an
	goto u
v:
	ao = Fn27978(m, 8403057, 8, 1, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = aq
	goto w
x:
	ar = Fn27978(m, 8884938, 12, 1, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = at
	goto y
z:
	ax = Fn27978(m, 8851389, 17, 1, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = az
	goto A
B:
	aA = Fn27978(m, 8616401, 12, 1, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = aC
	goto C
D:
	aD = Fn27978(m, 8837054, 12, 1, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto E
F:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = z + A - 1
	aF = Fn27967(m, b, 9007545, d+144)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto G
H:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	s = aL + aM<<2
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = aN
	aO = Fn27967(m, b, 8951269, d+128)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if r != 1 {
		goto T
	}
U:
	aT = Fn27978(m, 9346527, 2, 1, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto I
T:
	t = s + 4
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = aQ
	aR = Fn27967(m, b, 8951287, d+112)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	B = t + 4
	if uint32(B) < uint32(s+r<<2) {
		t = B
		goto V
	}
	goto U
J:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aX
	aY = Fn27967(m, b, 8951231, d+96)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 2 <= uint32(a0) {
		goto W
	}
X:
	a6 = Fn27978(m, 9346527, 2, 1, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto K
W:
	u = 4
	C = 1
Y:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+u)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = a2
	a3 = Fn27967(m, b, 8951287, d+80)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	D = C + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(D) < uint32(a5) {
		u = u + 4
		C = D
		goto Y
	}
	goto X
L:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = E
	a8 = Fn27967(m, b, 9326094, d - -64)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = F
	ba = Fn27967(m, b, 9326204, d+48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = G
	bc = Fn27967(m, b, 9326170, d+32)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	be = Fn27967(m, b, 8951247, d+16)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(bg+v*56)+44))
	if 0 <= H {
		goto Z
	}
c:
	bk = Fn27978(m, 9346527, 2, 1, b)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto S
Z:
	w = H
aa:
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	bh = Fn27967(m, b, 8951287, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(bj+w*56)+44))
	if 0 <= I {
		w = I
		goto aa
	}
	goto c
	goto c
}
func Fn9907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, an, t, ao, u, ap, aq, c, g, j, v, e, ar, w, x int32
	var F, as, G, at, H, y, I, z, J, au, K, k, av, aw, L, N int32
	var ax, A, ay, az, aA, O, h, P, Q, R, B, S, aB, aC, aD, l int32
	var C, T, aE, U, aF, aG, aH, q, V, W, aI, X, aJ, Y, d, n int32
	var r, aK, D, aL, Z, aa, aM, aN, aO, aP, ab, aQ, aR, aS, aT, ac int32
	var aU, aV, ad, ae, i, af, aW, aX, f, aY, aZ, o, a0, a1, a2, ag int32
	var a3, a4, a5, a6, a7, s, ah, ai, a8, a9, ba, E, bb, bc, bd, aj int32
	var be, bf, bg, bh, ak, al, am int32
	var bi int64
	p = m.G0
	b = p + -64
	m.G0 = b
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if an == 1 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = c + 16
	j = 23143016
	v = 8710982
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(j-4)))
	if e == ar {
		goto s
	}
t:
	J = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if J != 0 {
		j = j + 12
		v = J
		goto r
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	O = au
u:
	if O&65535 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = *(*int32)(unsafe.Add(a, _consts[52]))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+260))
	B = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if P == B {
		goto v
	}
	l = P
	C = Q
w:
	T = *(*int32)(unsafe.Add(a, uint32(C)+264))
	aE = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if aE == l {
		goto x
	}
	q = l
	V = C
y:
	W = *(*int32)(unsafe.Add(a, uint32(V)+84))
	aI = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if aI != q {
		goto z
	}
	X = 16
	aJ = Fn11678(m, h+X, q, W+X, q)
	a = m.M
	if aJ != 0 {
		goto A
	}
	Y = 3
B:
	d = Y
g:
	if d == 0 {
		goto i
	}
	n = 0
	r = *(*int32)(unsafe.Add(a, _consts[53]))
	if r == n {
		i = n
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	if aK&64 != 0 {
		i = n
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[54]))
	if D != 0 {
		goto C
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aL == 0 {
		goto e
	}
	if d == 2 {
		goto D
	}
	Z = 8969803
E:
	if d == 1 {
		goto F
	}
	aa = Z
G:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	Fn11874(m, 64, 8777424, p+-32)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b - -64
	return
j:
	*(*int32)(unsafe.Add(a, uint32(am))) = int32(1) << (uint(al) % 32)
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(A))) = 2097152
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(A))) = ak
	goto c
I:
	ak = 1022
	goto k
J:
	ay = Fn11712(m, c, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	Fn11874(m, 64, 8931463, p+-16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	A = l0 + 4
	switch t - 13 {
	case 0:
		goto H
	default:
		al = t
		am = A
		goto j
	case 3:
		goto I
	case 5:
		ak = 12
		goto k
	}
K:
	Fn11874(m, 64, 8777726, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if t != 15 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, _consts[54]))
	if ao != 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, _consts[53]))
	if u == 0 {
		goto m
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(u)+6)))
	if ap&64 != 0 {
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aq != 0 {
		goto K
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	al = 15
	am = l0 + 4
	goto j
L:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == 0 {
		O = K
		goto u
	}
	if K&1 == 0 {
		goto J
	}
	if k == 13 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if k == 16 {
		goto N
	}
	L = int32(1) << (uint(k) % 32)
O:
	if k == 18 {
		goto P
	}
	N = L
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N
	goto c
s:
	if g == v {
		goto R
	}
	if e == 0 {
		goto n
	}
	w = g
	x = v
	F = e
S:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[55]))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[55]))))
	if G == H {
		goto T
	}
	z = G - H
o:
	if z == 0 {
		goto L
	}
	goto t
R:
	z = 0
	goto o
n:
	z = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto o
T:
	y = 1
	I = F - y
	if I != 0 {
		w = w + y
		x = x + y
		F = I
		goto S
	}
	goto n
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 18874496
	av = *(*int32)(unsafe.Add(a, _consts[52]))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+256))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw
	goto c
N:
	L = 1022
	goto O
P:
	N = 12
	goto Q
a:
	return
U:
	Fn11874(m, 64, 8462955, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn11874(m, 64, 8826403, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if a0 != 1 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch a1 - 6 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	default:
	}
b:
	bd = *(*int32)(unsafe.Add(a, _consts[56]))
	aj = m.T0[bd].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn11888(m, aj)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(l0))) = aj
	goto c
d:
	if d == 1 {
		goto Z
	}
	if i == 0 {
		f = c
		goto p
	}
	af = 8
aa:
	aW = *(*int32)(unsafe.Add(a, _consts[54]))
	aX = *(*int32)(unsafe.Add(a, uint32(af+aW)))
	f = aX
p:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aY&64 != 0 {
		o = f
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ + 1
	o = f
	goto h
e:
	ac = *(*int32)(unsafe.Add(a, _consts[54]))
	if ac == 0 {
		goto ab
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if ad&2 != 0 {
		i = n
		goto d
	}
	ae = ad
ac:
	i = base.B2i32(ae&4 == 0)
	goto d
C:
	if d != 2 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if aS&2 != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if aT == 0 {
		goto U
	}
	goto e
i:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aN != 6 {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	ab = Fn9884(m, aO, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn9837(m, ab, 8827402)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	o = ab
	goto h
v:
	S = 16
	aB = Fn11678(m, h+S, B, R+S, B)
	a = m.M
	if aB != 0 {
		aC = *(*int32)(unsafe.Add(a, _consts[52]))
		aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
		l = aD
		C = aC
		goto w
	}
	d = 1
	goto g
x:
	U = 16
	aF = Fn11678(m, h+U, l, T+U, l)
	a = m.M
	if aF != 0 {
		aG = *(*int32)(unsafe.Add(a, _consts[52]))
		aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
		q = aH
		V = aG
		goto y
	}
	d = 2
	goto g
z:
	d = 0
	goto g
A:
	Y = 0
	goto B
D:
	Z = 8463135
	goto E
F:
	aa = 8771016
	goto G
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aU == 0 {
		i = n
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, 16))
	ae = aV
	goto ac
Z:
	if i == 0 {
		f = c
		goto p
	}
	af = 4
	goto aa
f:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ai = *(*int32)(unsafe.Add(a, _consts[57]))
	if ai != 0 {
		goto ad
	}
ae:
	ba = *(*int32)(unsafe.Add(a, _consts[58]))
	if ba != 0 {
		goto af
	}
	E = 9357320
ag:
	if ah != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn11872(m, 128, 8759877, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
Y:
	bi = *(*int64)(unsafe.Add(a, uint32(g)))
	if bi != 7305808869231650162 {
		goto b
	}
	s = 23143220
	goto f
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+20))))
	if a6^1651863396|(a7^25964) != 0 {
		goto b
	}
	s = 23143208
	goto f
X:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = c + 19
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a2^1819242338|(a3^1851876716) == 0 {
		s = 23143184
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a4^1702129257|(a5^1919248229) != 0 {
		goto b
	}
	s = 23143196
	goto f
ad:
	a8 = Fn11259(m, ai, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto b
	}
	goto ae
af:
	E = 9283876
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn11872(m, 128, 8759775, p+-48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, L, b, r, j, s, k, t, N, O, f, P, Q, R, S, u int32
	var T, U, V, W, v, g, d, X, Y, Z, h, c, aa, ab, ac, ad int32
	var ae, af, ag, w, ah, x, ai, y, z, aj, l, n, i, e, A, ak int32
	var B, C, D, E, al, F, am, G, o, an, ao, H, ap, aq, ar, I int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, J, aF, aG int32
	var aH, aI, aJ, aK, p, K, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW int64
	_, _ = as, aN
	q = 0
	L = m.G0
	b = L - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == q {
		goto d
	}
	j = l1 + 12
	s = r
m:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		goto n
	}
	t = s - 1
	if t != 0 {
		j = j + 4
		s = t
		goto m
	}
	f = 0
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if P != 1 {
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if Q != 6 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	S = *(*int32)(unsafe.Add(a, _consts[56]))
	u = m.T0[S].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = u
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if U&64 == 0 {
		goto e
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+17)) = uint8(V)
e:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == 0 {
		goto d
	}
	v = 0
	g = q
o:
	d = *(*int32)(unsafe.Add(a, uint32(l1+12+g<<2)))
	if d == 0 {
		goto p
	}
q:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if Y == 258 {
		goto r
	}
s:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto t
	}
	if h != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ag)
w:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if w != 1 {
		goto h
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if ah == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ai + 1
h:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if y != 129 {
		goto x
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if z == 2 {
		goto y
	}
	if l3 == z {
		goto c
	}
	Fn11874(m, 64, 9252572, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn11874(m, 64, 8442565, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if N != 526 {
		f = 0
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = base.B2i32(O != 0)
	goto g
a:
	return
b:
	Fn11874(m, 64, 8539338, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn11874(m, 64, 8942948, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn9882(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if p&1 == 0 {
		goto d
	}
	if l0 != 0 {
		goto A
	}
	Fn9897(m, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	m.G0 = b + 80
	return
j:
	K = g + 1
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(K) < uint32(aL) {
		v = p
		g = K
		goto o
	}
	goto z
p:
	if f == 0 {
		p = v
		goto j
	}
	Fn11872(m, 64, 8465688, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto q
r:
	Fn11872(m, 64, 8504392, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto s
t:
	if h == 0 {
		goto B
	}
C:
	ab = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(b) <= uint32(ab) {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn9910(m, b+8, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9911(m, ac, b+8, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto w
B:
	Fn11872(m, 64, 8504334, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto C
u:
	Fn11872(m, 64, 8504334, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto v
c:
	if w == 8 {
		goto D
	}
	F = -101
E:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if am != 0 {
		goto F
	}
	G = 98
G:
	o = Fn9866(m, b+32, G&255, l2, b+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if ao == 98 {
		goto H
	}
I:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ap == 1 {
		goto J
	}
K:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if ar != 0 {
		goto L
	}
M:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if au == 129 {
		goto N
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if ax != 0 {
		goto O
	}
	aD = Fn9667(m, b+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	J = Fn9673(m, 518, c, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(b) <= uint32(aG) {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn9910(m, b+56, J)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn9911(m, aH, b+56, J)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn9897(m, b+56)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
k:
	p = 1
	goto j
x:
	l = y
	n = c
	i = 0
P:
	e = l & 65535
	if uint32(e-512) < 2 {
		goto Q
	}
	if e != 257 {
		goto R
	}
	if i&1 == 0 {
		goto b
	}
	goto c
Q:
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	l = ak
	n = A
	i = base.B2i32(e == 513) | i
	goto P
R:
	if base.B2i32(e == 517)&i != 0 {
		goto c
	}
	switch e - 514 {
	case 0, 1, 2, 36:
		goto l
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35:
		goto b
	default:
	}
	if uint32(e-768) < 3 {
		goto l
	}
	if e != 256 {
		goto b
	}
l:
	B = l
	C = n
S:
	D = B & 65535
	switch D - 512 {
	case 0, 1, 3:
		goto T
	case 2:
		goto b
	default:
	}
	switch D - 768 {
	case 0, 2:
	case 1:
		goto b
	default:
		goto c
	}
T:
	E = *(*int32)(unsafe.Add(a, uint32(C)+8))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	B = al
	C = E
	goto S
D:
	F = 84
	goto E
F:
	G = F
	goto G
H:
	H = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+27)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(H)
	goto I
J:
	Fn9929(m, o, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto K
L:
	I = b + 32
	as = Fn9866(m, I, 140, I, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto M
N:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	Fn9922(m, 0, c, b+32, av, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto k
O:
	ay = Fn9667(m, b+32)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = Fn9673(m, 519, c, ay)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn9888(m, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto k
A:
	switch l4 {
	case 0, 3:
		goto U
	default:
	}
V:
	aU = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aW
	goto f
U:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aM != 4 {
		goto V
	}
	aN = Fn9906(m, l0, 31, l2, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn10307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, e, af, o, B, C, ag, j, l, D, E, F, G, b, p, H int32
	var ah, ai, aj, ak, q, al, I, am, J, an, ao, f, ap, aq, K, ar int32
	var as, L, at, au, av, r, aw, N, ax, O, ay, az, aA, P, aB, Q int32
	var aC, aD, aE, R, aF, aG, aH, s, aI, S, aJ, T, aK, aL, aM, aN int32
	var g, aO, aP, aQ, aR, aS, U, aT, aU, V, aV, aW, c, h, aX, W int32
	var aY, aZ, a0, a1, t, a2, d, a3, a4, u, a5, a6, v, a7, a8, a9 int32
	var ba, bb, X, bc, w, bd, k, be, n, bf, x, bg, bh, y, Y, bi int32
	var i, bj, Z, bk, bl, bm, bn, z, bo, aa, bp, ab, bq, br, bs, bt int32
	var bu, A, bv, ac, bw, ad, bx, by, bz int32
	var bA int64
	ae = m.G0
	e = ae - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + af
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if B == 12 {
		goto m
	}
	j = o
	l = B
n:
	D = l & 255
	if D == 7 {
		goto o
	}
	if D == 10 {
		goto p
	}
	b = j
	p = l
q:
	H = p & 255
	if H != 8 {
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ap + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if ar != 0 {
		goto s
	}
	Fn10101(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = 25638056
t:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, f, L, l0+at, l1, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aw == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	O = ax - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	P = aA - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto b
	}
	Fn11600(m, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
b:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bv == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = bw - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if ad != 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn11804(m, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
g:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return bz + 56
m:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	j = C
	l = ag
	goto n
c:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bo == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bp - 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	if ab != 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn11804(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
h:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bs == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bt)+8)) = 1
	goto b
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aX) < 2 {
		goto u
	}
	W = Fn11286(m, h)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aZ&64 != 0 {
		t = W
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a0 - 1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	t = a1
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10299(m, t, l0+a2, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if a5 == 0 {
		k = d
		goto j
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a6 == 10 {
		goto v
	}
	w = d
w:
	bd = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bd
	k = w
j:
	bA = *(*int64)(unsafe.Add(a, uint32(u)))
	be = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(k))) = bA
	n = k
x:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bf == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + bh
	Y = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if Y&65280 == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bi + 1
k:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = bj - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z == 0 {
		goto y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bl&-1008 != 0 {
		goto b
	}
	Fn11215(m, i)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
o:
	c = j
	goto d
p:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		c = F
		goto d
	}
	b = F
	p = G
	goto q
z:
	if uint32(p&255) <= 2 {
		goto A
	}
	Fn10294(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0+V)+8)))
	if aV != 0 {
		goto c
	}
	Fn10105(m, V, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
r:
	if H != 6 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, l0+ah, l0+ai, l1, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if al == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	J = am - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, an)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto b
	}
a:
	return 0
s:
	L = K
	goto t
A:
	if l&255 != 10 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aC == 0 {
		goto e
	}
	aD = Fn10102(m, Q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+R)+8)))
	if aF == 0 {
		goto B
	}
C:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aI == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
l:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aM&6 == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aN)+8)) = 0
	goto b
e:
	g = Fn11261(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if aP != 2 {
		c = b
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	U = aS - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		c = b
		goto d
	}
	Fn11322(m, g)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
B:
	Fn10105(m, R, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto C
u:
	t = h
	goto i
v:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a7 != 0 {
		goto D
	}
	X = v + 8
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if bc == 0 {
		k = X
		goto j
	}
	w = X
	goto w
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = Fn10107(m, d, u, 2, int32(uint32(a9)>>31), e+12)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	n = ba
	goto x
y:
	Fn11804(m, i)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, ax, f, ay, p, S, T, az, aA, b, U, V, aB, W, c, X int32
	var aC, aD, q, aE, r, aF, aG, i, aH, x, aI, aJ, d, y, aK, aL int32
	var aM, aN, j, Y, aO, Z, aP, z, A, aa, aQ, ab, B, ac, s, t int32
	var aR, ad, aS, aT, ae, C, af, D, u, ag, aU, aV, aW, ah, ai, aX int32
	var aY, E, aj, aZ, k, a0, a1, a2, a3, F, a4, a5, G, ak, a6, H int32
	var a7, al, a8, a9, ba, I, am, J, bb, bc, bd, g, be, bf, K, bg int32
	var bh, bi, bj, bk, an, bl, L, bm, h, bn, bo, v, N, bp, ao, bq int32
	var o, br, O, bs, bt, P, ap, bu, l, bv, bw, bx, by, aq, bz, bA int32
	var bB, bC, bD, bE, e, bF, ar, as, at, bG, Q, au, bH, w, bI, av int32
	var bJ, n, bK, aw, bL, bM, bN, bO int32
	var bP int64
	_, _ = aM, a1
	R = 0
	ax = m.G0
	f = ax - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + ay
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	T = l0 + S
	az = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if az == R {
		goto p
	}
	b = T
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if U != 8 {
		goto r
	}
	W = p
s:
	c = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = aC + aD
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if X != aE {
		l = c
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto t
	}
	if r < 0 {
		goto u
	}
	if r&4 == 0 {
		l = c
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if a7&33554431 != 0 {
		goto v
	}
	al = 0
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	I = al
	am = a8
x:
	J = c + am
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if bb == 0 {
		l = c
		goto c
	}
	if I == 0 {
		g = J
		goto g
	}
	bc = Fn10323(m, I, J, b, f+12, 0, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = bc
e:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bF == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar&65280 == 0 {
		w = e
		goto h
	}
	if ar&255 == 10 {
		goto y
	}
	Q = e
z:
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	bH = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bH + 1
	w = Q
h:
	bP = *(*int64)(unsafe.Add(a, uint32(w)))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = l0 + bI
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(av))) = bP
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = bK - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw == 0 {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bM&-1008 != 0 {
		goto d
	}
	Fn11215(m, n)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
d:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return bO + 56
p:
	Fn10105(m, S, l0)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		b = 25638056
		goto q
	}
a:
	return 0
c:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bx == 10 {
		goto B
	}
	aq = b
C:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+24))
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bw, aq, bz+bA)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	e = bD
	goto e
g:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if be == 0 {
		h = g
		goto i
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bf == 10 {
		goto D
	}
	L = g
E:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bm
	h = L
i:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bn == 10 {
		goto F
	}
	v = b
G:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if ao&65280 == 0 {
		o = h
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bq + 1
	o = h
j:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if br == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = l0 + bt
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	if ap&65280 == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bu + 1
	goto b
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10322(m, p, a9, l1, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = 25638056
	goto e
r:
	if U != 10 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if aB != 8 {
		goto k
	}
	W = V + 8
	goto s
t:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+8))
	I = aF
	am = r
	goto x
u:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(aH) {
		goto H
	}
	d = c
	y = X
I:
	aK = *(*int32)(unsafe.Add(a, uint32(y)+204))
	if aK != 0 {
		goto l
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if aL&128 == 0 {
		goto l
	}
	aM = Fn11542(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto J
	}
K:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)+204))
	if aU != 0 {
		l = d
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if aV&128 == 0 {
		l = d
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aW == 10 {
		goto L
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aY == 0 {
		k = b
		goto m
	}
	E = b
M:
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ + 1
	k = E
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a1 = Fn11292(m, a0, i, k)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a3 == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + a5
	ak = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	if ak&65280 == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = a6 + 1
	goto b
H:
	x = Fn11500(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if x == 0 {
		e = 25638056
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	d = x
	y = aJ
	goto I
J:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(Y) {
		goto N
	}
	z = j
O:
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(A+(aa|aQ)<<2)))
	if ab == -1 {
		goto P
	}
	B = ab + A
	ac = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ac == i {
		D = B
		goto n
	}
	s = B
	t = ac
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aR != aa {
		goto f
	}
	if t == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ad != aS {
		goto f
	}
	aT = Fn28009(m, t+16, i+16, ad)
	a = m.M
	if aT == 0 {
		D = s
		goto n
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ae == -1 {
		goto R
	}
	C = ae + A
	af = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if af != i {
		s = C
		t = af
		goto Q
	}
	D = C
n:
	u = D
o:
	if u != 0 {
		g = u
		goto g
	}
	goto K
N:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aO&64 == 0 {
		goto S
	}
T:
	Z = Fn11286(m, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	z = Z
	goto O
S:
	*(*int32)(unsafe.Add(a, uint32(j))) = Y - 1
	goto T
P:
	u = 0
	goto o
R:
	u = 0
	goto o
L:
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = ah + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if aX != 0 {
		E = ai
		goto M
	}
	k = ai
	goto m
v:
	al = H
	goto w
D:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if bg != 0 {
		goto U
	}
	an = K + 8
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(K)+17)))
	if bl == 0 {
		h = an
		goto i
	}
	L = an
	goto E
U:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bj = Fn10107(m, g, b, 8, int32(uint32(bi)>>31), f+12)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	o = bj
	goto j
F:
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	v = bo + 8
	goto G
B:
	by = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = by + 8
	goto C
y:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = as + 8
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	if bG == 0 {
		w = at
		goto h
	}
	Q = at
	goto z
A:
	Fn11804(m, n)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, d, aj, b, z, k, A, B, g, q, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, h, t, au, av, aw, ax, e, ay, az, aA, aB, S int32
	var C, aC, aD, c, aE, aF, aG, aH, T, D, aI, E, aJ, aK, u, F int32
	var aL, aM, aN, v, aO, aP, aQ, r, aR, U, aS, l, aT, aU, aV, aW int32
	var aX, V, aY, aZ, a0, a1, n, i, W, a2, a3, o, X, a4, f, G int32
	var w, a5, H, I, p, Y, J, Z, K, aa, L, ab, ac, ad, N, a6 int32
	var ae, O, af, ag, x, a7, j, a8, a9, ba, bb, bc, s, bd, be, bf int32
	var P, y, bg, bh, bi, ah, bj, bk, bl, Q, R int32
	var bm int64
	_ = av
	ai = m.G0
	d = ai - 48
	m.G0 = d
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b = l4 + aj
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if z != 7 {
		goto q
	}
	g = l0
r:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(ak) < 2 {
		n = g
		goto d
	}
	al = Fn11286(m, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	an = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if an&64 != 0 {
		n = g
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ao - 1
	n = g
d:
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	if l1 == 0 {
		goto s
	}
	o = l1
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if X != 4 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	P = a4
v:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = P
	y = P
w:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bg&4 == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(bh) <= uint32(y) {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ah = bi + y<<4
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if bj != 0 {
		R = ah
		goto f
	}
i:
	bk = Fn11312(m, i, y)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Q = bk
x:
	if Q != 0 {
		R = Q
		goto f
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
b:
	m.G0 = d + 48
	return
j:
	if t != 8 {
		goto z
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ay + 1
	if l1 == 0 {
		goto k
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if az != 0 {
		goto k
	}
	Fn10101(m, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	C = 25638056
l:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	c = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, C, 1, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if c == 25638056 {
		goto A
	}
	if c == 0 {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch T {
	case 0:
		goto m
	default:
	case 10:
		goto B
	}
	if c == b {
		u = c
		F = T
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if E&65280 == 0 {
		u = b
		F = E
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ + 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	u = b
	F = aK
n:
	if F&255 == 8 {
		r = u
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aM
	Fn11872(m, 8, 8492828, d+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	r = u
g:
	if r == b {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = r
h:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	U = aR - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto b
	}
	Fn11600(m, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
C:
	if 2 < uint32(B) {
		h = A
		t = B
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ap == 0 {
		goto o
	}
	aq = Fn10102(m, k)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
q:
	if z != 10 {
		h = l0
		t = z
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = k + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if B != 7 {
		goto C
	}
	g = A
	goto r
a:
	return
o:
	as = Fn11261(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = as
	n = A
	goto d
D:
	if uint32(t) <= 2 {
		goto E
	}
	Fn10294(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
z:
	if t != 6 {
		goto D
	}
	if l1 == 0 {
		goto F
	}
	av = Fn11181(m, l1, 1, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn10081(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
F:
	Fn10303(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto G
k:
	if l2 != 1 {
		C = l1
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aB == 1 {
		goto H
	}
	S = 0
I:
	C = l1 + S
	goto l
H:
	S = 16
	goto I
A:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	Fn11872(m, 8, 8492828, d)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto h
B:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if aO != 1 {
		r = c
		goto g
	}
	bm = *(*int64)(unsafe.Add(a, uint32(v)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(c))) = bm
	Fn9486(m, v)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	r = c
	goto g
E:
	l = Fn11261(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	if aU != 2 {
		n = h
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aV + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	V = aX - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		n = h
		goto d
	}
	Fn11322(m, l)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if l1 == 0 {
		goto p
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aZ != 0 {
		goto p
	}
	Fn10101(m, l4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	goto b
s:
	W = Fn11308(m, i, 25638056)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if W != 0 {
		R = W
		goto f
	}
	Fn10094(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
J:
	bf = *(*int32)(unsafe.Add(a, uint32(d)+32))
	P = bf
	goto v
e:
	bd = Fn11297(m, i, s)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Q = bd
	goto x
K:
	ba = Fn10098(m, i, o, d+32, l4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	switch ba - 4 {
	case 0:
		goto J
	default:
		goto y
	case 2:
		goto L
	}
M:
	goto K
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)))
	o = a9 + 8
	goto t
O:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	G = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < G {
		s = f
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G <= 47 {
		goto P
	}
Q:
	H = f + 16
	I = d + 44
	p = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	J = base.B2i32(Y == 45)
	Z = H + J
	K = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if base.B2i32(K == 48)&base.B2i32(2 <= uint32(w)) != 0 {
		j = p
		goto c
	}
	aa = w - J
	if 10 < aa {
		j = p
		goto c
	}
	if base.B2i32(aa == 10)&base.B2i32(51 <= K) != 0 {
		j = p
		goto c
	}
	L = K - 48
	*(*int32)(unsafe.Add(a, uint32(I))) = L
	if Y == 45 {
		goto R
	}
	ab = 1
S:
	if w != ab {
		goto T
	}
	x = L
U:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a7 == 45 {
		goto V
	}
	if x < 0 {
		j = p
		goto c
	}
W:
	j = 1
c:
	if j == 0 {
		s = f
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	y = a8
	goto w
u:
	switch X - 6 {
	case 0:
		goto O
	default:
		goto M
	case 4:
		goto N
	}
P:
	if G != 45 {
		s = f
		goto e
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((a5-58)&255) < 246 {
		s = f
		goto e
	}
	goto Q
R:
	ab = 2
	goto S
T:
	ac = J ^ -1 + w
	ad = L
	N = Z + 1
X:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ae = (a6 - 48) & 255
	if 9 < uint32(ae) {
		j = p
		goto c
	}
	O = ad*10 + ae
	*(*int32)(unsafe.Add(a, uint32(I))) = O
	af = 1
	ag = ac - af
	if ag != 0 {
		ac = ag
		ad = O
		N = N + af
		goto X
	}
	x = O
	goto U
V:
	if x-1 < 0 {
		j = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = 0 - x
	goto W
L:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	s = bc
	goto e
}
func Fn10800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, n, aV, j, p, aW, b, W, o, X, aX, aY, aZ, Y, a0, Z int32
	var a1, aa, ab, q, a2, a3, ac, y, z, d, A, r, a4, B, C, k int32
	var ad, D, ae, E, af, F, ag, ah, ai, G, a5, aj, H, ak, al, s int32
	var a6, h, t, am, a7, a8, a9, an, ba, ao, bb, ap, aq, u, bc, bd int32
	var ar, I, J, be, bf, bg, as, bh, bi, K, L, bj, at, N, au, v int32
	var w, bk, av, bl, bm, aw, O, ax, P, Q, g, ay, bn, R, az, bo int32
	var bp, l, bq, S, br, aA, bs, aB, bt, bu, aC, bv, aD, bw, bx, aE int32
	var aF, by, bz, bA, aG, aH, bB, e, aI, bC, bD, aJ, aK, T, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, f, bO, bP, bQ, bR, bS, bT, i int32
	var bU, U, bV, aL, bW, aM, bX, bY, bZ, b0, aN, b1, aO, b2, b3, aP int32
	var aQ, b4, b5, b6, aR, aS, b7, x, b8, b9, c int32
	var V, ca, aT float64
	_, _, _, _, _ = bh, bw, bz, b2, b5
	aU = m.G0
	n = aU - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + aV
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aW == 7 {
		goto v
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bP&1 == 0 {
		goto w
	}
	bS = Fn10799(m, p, j, l0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	i = bS
e:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = l0 + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if bV == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(U)))
	bW = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = bW - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	if aM != 0 {
		goto n
	}
	bX = *(*int32)(unsafe.Add(a, uint32(U)))
	Fn11804(m, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
n:
	bZ = *(*int32)(unsafe.Add(a, _consts[19]))
	if bZ != 0 {
		goto x
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN != 18 {
		goto y
	}
	if i != 0 {
		goto z
	}
	b2 = 25493620
	b3 = *(*int32)(unsafe.Add(a, _consts[61]))
	aP = b3 - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aP == 0 {
		goto A
	}
B:
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if b4 == 1 {
		x = aQ
		goto f
	}
	c = aQ
a:
	m.G0 = n + 16
	return c
f:
	b8 = Fn10127(m, l0, x)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	c = b8
	goto a
v:
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if W != 6 {
		goto C
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < A {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A <= 47 {
		goto D
	}
E:
	B = d + 16
	C = n + 12
	k = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = base.B2i32(ad == 45)
	ae = B + D
	E = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	if base.B2i32(E == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		h = k
		goto d
	}
	af = r - D
	if 10 < af {
		h = k
		goto d
	}
	if base.B2i32(af == 10)&base.B2i32(51 <= E) != 0 {
		h = k
		goto d
	}
	F = E - 48
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	if ad == 45 {
		goto F
	}
	ag = 1
G:
	if r != ag {
		goto H
	}
	s = F
I:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if a6 == 45 {
		goto J
	}
	if s < 0 {
		h = k
		goto d
	}
K:
	h = 1
d:
	if h == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+12))
	am = 0
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a7&4 != 0 {
		goto L
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+(bb|t)<<2)))
	if ap == -1 {
		I = am
		goto i
	}
	aq = ap
M:
	u = aq + ao
	bc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bc != t {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bd != 0 {
		goto o
	}
	J = u
p:
	g = J
j:
	ay = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bn&ay == 0 {
		goto N
	}
	if g == 0 {
		i = ay
		goto e
	}
	e = g
O:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aI != 10 {
		goto P
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bO + 8
	goto O
g:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if as == 0 {
		goto Q
	}
	K = as
R:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(L+(bj|K)<<2)))
	if at == -1 {
		goto S
	}
	N = at + L
	au = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if au == d {
		P = N
		goto q
	}
	v = N
	w = au
T:
	bk = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bk != K {
		goto k
	}
	if w == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av != bl {
		goto k
	}
	bm = Fn28009(m, w+16, d+16, av)
	a = m.M
	if bm == 0 {
		P = v
		goto q
	}
k:
	aw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aw == -1 {
		goto U
	}
	O = aw + L
	ax = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if ax != d {
		v = O
		w = ax
		goto T
	}
	P = O
q:
	Q = P
r:
	g = Q
	goto j
V:
	be = Fn10797(m, b, j, l0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, _consts[19]))
	if bg == 0 {
		g = be
		goto j
	}
	i = 0
	goto e
C:
	if W != 4 {
		goto V
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	X = 0
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aX&4 != 0 {
		goto W
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+(a1|o)<<2)))
	if aa == -1 {
		y = X
		goto l
	}
	ab = aa
X:
	q = ab + Z
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if a2 != o {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if a3 != 0 {
		goto s
	}
	z = q
t:
	g = z
	goto j
l:
	z = y
	goto t
W:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(o) < uint32(aY) {
		goto Y
	}
Z:
	z = 0
	goto t
Y:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = aZ + o<<4
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if a0 != 0 {
		y = Y
		goto l
	}
	goto Z
aa:
	y = X
	goto l
s:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ac != -1 {
		ab = ac
		goto X
	}
	goto aa
D:
	if A != 45 {
		goto g
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((a4-58)&255) < 246 {
		goto g
	}
	goto E
F:
	ag = 2
	goto G
H:
	ah = D ^ -1 + r
	ai = F
	G = ae + 1
ab:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aj = (a5 - 48) & 255
	if 9 < uint32(aj) {
		h = k
		goto d
	}
	H = ai*10 + aj
	*(*int32)(unsafe.Add(a, uint32(C))) = H
	ak = 1
	al = ah - ak
	if al != 0 {
		ah = al
		ai = H
		G = G + ak
		goto ab
	}
	s = H
	goto I
J:
	if s-1 < 0 {
		h = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0 - s
	goto K
i:
	J = I
	goto p
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(t) < uint32(a8) {
		goto ac
	}
ad:
	J = 0
	goto p
ac:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = a9 + t<<4
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if ba != 0 {
		I = an
		goto i
	}
	goto ad
ae:
	I = am
	goto i
o:
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ar != -1 {
		aq = ar
		goto M
	}
	goto ae
b:
	return 0
Q:
	bh = Fn11774(m, d)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = bi
	goto R
S:
	Q = 0
	goto r
U:
	Q = 0
	goto r
N:
	R = 0
	if g == R {
		l = R
		goto m
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if uint32(az) < 2 {
		l = R
		goto m
	}
	if az != 10 {
		l = 1
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+16)))
	l = base.B2i32(bp != 1)
m:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = l0 + bq
	br = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if br == 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	bs = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bs - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto u
	}
	bt = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn11804(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
u:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC != 18 {
		goto af
	}
	if l != 0 {
		goto ag
	}
	bw = 25493620
	bx = *(*int32)(unsafe.Add(a, _consts[61]))
	aE = bx - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aE == 0 {
		goto ah
	}
ai:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if by == 1 {
		x = aF
		goto f
	}
	c = aF
	goto a
aj:
	if l == 0 {
		goto ak
	}
	bz = 25493620
	bA = *(*int32)(unsafe.Add(a, _consts[61]))
	aG = bA - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aG == 0 {
		goto al
	}
am:
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if bB == 1 {
		x = aH
		goto f
	}
	c = aH
	goto a
af:
	if aC == 34 {
		goto aj
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto an
	}
	aD = 2
ao:
	*(*int32)(unsafe.Add(a, uint32(l0+bv)+8)) = aD
	c = l1 + 28
	goto a
an:
	aD = 3
	goto ao
ag:
	c = l1 + 56
	goto a
ah:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ai
ak:
	c = l1 + 56
	goto a
al:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto am
P:
	switch aI - 3 {
	case 0:
		goto h
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	case 5:
		goto at
	case 6:
		goto au
	default:
	}
av:
	f = 0
c:
	i = f ^ 1
	goto e
au:
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	f = base.B2i32(bN != 0)
	goto c
at:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if bJ == 3283 {
		goto aw
	}
	bK = Fn11669(m, e)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	f = bK
	goto c
as:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+24))
	f = base.B2i32(bG != 0)
	goto c
h:
	f = 1
	goto c
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	if 1 < uint32(aK) {
		goto h
	}
	T = 0
	if aK == T {
		f = T
		goto c
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	if bE == 48 {
		f = T
		goto c
	}
	goto h
aq:
	V = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(V, V) != 0 {
		goto ax
	}
	aT = V
ay:
	if base.F64_ne(aT, float64(0)) != 0 {
		goto h
	}
	goto av
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	f = base.B2i32(bC != 0)
	goto c
ax:
	Fn11645(m, 18)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	ca = *(*float64)(unsafe.Add(a, uint32(e)))
	aT = ca
	goto ay
aw:
	f = 1
	goto c
w:
	bQ = Fn10798(m, p, j, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	i = bQ
	goto e
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = b0
	goto a
az:
	if i == 0 {
		goto aA
	}
	b5 = 25493620
	b6 = *(*int32)(unsafe.Add(a, _consts[61]))
	aR = b6 - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aR == 0 {
		goto aB
	}
aC:
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if b7 != 1 {
		c = aS
		goto a
	}
	x = aS
	goto f
y:
	if aN == 34 {
		goto az
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto aD
	}
	aO = 2
aE:
	*(*int32)(unsafe.Add(a, uint32(l0+b1)+8)) = aO
	c = l1 + 28
	goto a
aD:
	aO = 3
	goto aE
z:
	c = l1 + 56
	goto a
A:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto B
aA:
	c = l1 + 56
	goto a
aB:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aC
}
func Fn10856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aF, g, b, c, aG, t, aH, aI, E, u, aJ, aK, v, aL, aM, aN int32
	var F, h, aO, o, p, k, aP, aQ, G, aR, aS, H, w, I, aT, J int32
	var K, L, N, i, O, P, q, Q, R, S, T, x, U, V, W, X int32
	var y, Y, Z, aa, l, ab, ac, ad, aU, aV, r, ae, af, z, A, ag int32
	var ah, ai, aj, ak, d, al, f, am, an, B, aW, aX, ao, aY, aZ, a0 int32
	var a1, a2, ap, a3, a4, aq, n, ar, a5, as, a6, at, a7, a8, au, C int32
	var a9, ba, bb, e, av, bc, aw, ax, bd, be, bf, ay, bg, bh, bi, bj int32
	var bk, j, bl, az, bm, aA, bn, aB, bo, aC, aD, bp, bq, D, br, aE int32
	var s int32
	var bs, bt, bu, bv int64
	_, _, _, _ = a1, bb, bd, bh
	aF = m.G0
	g = aF - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aG
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&536872960 == 0 {
		goto e
	}
	if t&2048 != 0 {
		goto l
	}
	E = t
m:
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	if E&536870912 == 0 {
		v = u
		goto f
	}
	if u != 0 {
		v = u
		goto f
	}
	Fn10084(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[19]))
	v = aK
f:
	if v == 0 {
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL&6 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aq != 0 {
		goto q
	}
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C&134479872 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = b
b:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bk == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	az = bl - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az == 0 {
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aA == 26 {
		goto u
	}
	aC = j
	aD = aA
v:
	if aD&-1008 != 0 {
		goto c
	}
	Fn11215(m, aC)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
c:
	bq = *(*int32)(unsafe.Add(a, _consts[19]))
	if bq != 0 {
		goto w
	}
	s = l1 + 28
d:
	m.G0 = g + 16
	return s
e:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aN == 2 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.T0[aZ].(func(*base.Module, int32, int32))(m, b, g)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 25493620
	a2 = *(*int32)(unsafe.Add(a, _consts[61]))
	ap = a2 - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = ap
	if ap == 0 {
		goto y
	}
z:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if a3 == 1 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[64])) = l0
	goto p
l:
	Fn10082(m, c)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
		E = aI
		goto m
	}
a:
	return 0
n:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 0
	goto o
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(aO) < uint32(h) {
		goto C
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aV&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + h*28
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(r) <= uint32(h) {
		goto h
	}
	ae = b + h<<4 + 48
	af = r - h
	z = af & 7
	if z != 0 {
		goto D
	}
	aj = ae
	ak = af
E:
	if 4294967288 < uint32(h-r) {
		goto h
	}
	d = aj
	al = ak
F:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d+120))) = f
	*(*int32)(unsafe.Add(a, uint32(d+104))) = f
	*(*int32)(unsafe.Add(a, uint32(d+88))) = f
	*(*int32)(unsafe.Add(a, uint32(d+72))) = f
	*(*int32)(unsafe.Add(a, uint32(d+56))) = f
	*(*int32)(unsafe.Add(a, uint32(d+40))) = f
	*(*int32)(unsafe.Add(a, uint32(d+24))) = f
	am = 8
	*(*int32)(unsafe.Add(a, uint32(d+am))) = f
	an = al - am
	if an != 0 {
		d = d + 128
		al = an
		goto F
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if B&1 != 0 {
		goto G
	}
	ao = B
H:
	*(*int32)(unsafe.Add(a, _consts[64])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	s = aY | 1
	goto d
C:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if aP&1 == 0 {
		goto I
	}
J:
	G = o << 4
	aR = *(*int32)(unsafe.Add(a, uint32(p)+44))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+60))
	H = aR + aS
	if k == H {
		goto K
	}
	K = b + G
	L = (H - k) << 4
	if k+1 == o {
		goto L
	}
	N = o - k
	i = K
	O = 0
	P = N & -2
M:
	q = i + L
	Q = 40
	R = i + Q
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(q+Q))) = S
	T = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	x = 32
	bs = *(*int64)(unsafe.Add(a, uint32(i+x)))
	*(*int64)(unsafe.Add(a, uint32(q+x))) = bs
	U = 24
	V = i + U
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(q+U))) = W
	X = 16
	bt = *(*int64)(unsafe.Add(a, uint32(i+X)))
	*(*int64)(unsafe.Add(a, uint32(q+X))) = bt
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	y = W | (O | S)
	Y = i - x
	Z = P - 2
	if Z != 0 {
		i = Y
		O = y
		P = Z
		goto M
	}
	if N&1 == 0 {
		ad = y
		goto N
	}
	aa = y
	l = Y + 32
O:
	ab = L + l
	ac = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ac
	bu = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = bu
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	ad = aa | ac
N:
	if ad&65280 == 0 {
		goto i
	}
P:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU | 524288
i:
	goto g
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ + k*28
	goto J
K:
	w = b + G + 41
	I = k - o
Q:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aT != 0 {
		goto P
	}
	J = I + 1
	if J != 0 {
		w = w - 16
		I = J
		goto Q
	}
	goto i
L:
	aa = 0
	l = K + 32
	goto O
D:
	A = ae
	ag = z
R:
	*(*int32)(unsafe.Add(a, uint32(A+8))) = 0
	ah = A + 16
	ai = ag - 1
	if ai != 0 {
		A = ah
		ag = ai
		goto R
	}
	aj = ah
	ak = r - h - z
	goto E
G:
	aW = *(*int32)(unsafe.Add(a, _consts[65]))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+B)))
	ao = aX
	goto H
y:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
A:
	Fn10114(m, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto B
q:
	n = b + 48
	ar = aq
S:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if a5 == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	at = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	if at != 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11804(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
j:
	au = ar - 1
	if au != 0 {
		n = n + 16
		ar = au
		goto S
	}
	goto r
s:
	if C&134217728 != 0 {
		goto T
	}
U:
	if C&262144 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	goto b
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10122(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto U
V:
	bb = 25638368
	e = *(*int32)(unsafe.Add(a, _consts[66]))
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[66])) = av
	bv = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, _consts[63])) = bv
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = bc - e
	if aw == 16384 {
		goto W
	}
	ay = *(*int32)(unsafe.Add(a, _consts[67]))
	if 31 < uint32(ay) {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, _consts[68]))
	if aw != bg {
		goto k
	}
	bh = 25639492
	bi = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bi
	*(*int32)(unsafe.Add(a, _consts[67])) = ay + 1
	*(*int32)(unsafe.Add(a, _consts[69])) = e
	goto b
W:
	ax = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(ax) <= 31 {
		goto X
	}
	Fn9443(m, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
X:
	bd = 25639500
	be = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = be
	*(*int32)(unsafe.Add(a, _consts[70])) = ax + 1
	*(*int32)(unsafe.Add(a, _consts[71])) = e
	goto b
k:
	Fn9443(m, e)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
t:
	Fn11804(m, j)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
u:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if bn&2 == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = aB
	aD = bo
	goto v
w:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if br == 149 {
		s = D
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = D
	aE = 25638744
	*(*int32)(unsafe.Add(a, uint32(l0))) = aE
	s = aE
	goto d
}
func Fn11005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aA, e, aB, c, k, t, f, u, D, aC, E, v, F, l, n, aD int32
	var G, aE, aF, H, w, I, x, g, J, aG, K, aH, aI, L, N, aJ int32
	var aK, aL, O, P, aM, aN, o, Q, aO, aP, aQ, R, aR, S, aS, T int32
	var U, p, aT, aU, V, y, h, W, aV, X, aW, aX, Y, Z, aY, aZ int32
	var a0, aa, ab, a1, i, z, ac, a2, ad, A, ae, q, r, a3, af, a4 int32
	var a5, ag, B, ah, C, j, ai, a6, aj, a7, a8, ak, al, a9, ba, bb int32
	var am, an, bc, ao, bd, s, ap, be, aq, bf, ar, bg, bh, bi, as, bj int32
	var bk, at, au, bl, bm, av, aw, bn, ax, bo, bp, ay, az, bq, br, bs int32
	var d, bt, bu, b int32
	_, _, _, _, _, _, _, _ = aH, aK, aW, aZ, a7, ba, bj, bo
	aA = m.G0
	e = aA - 16
	m.G0 = e
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(aB)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if t == 6 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aN != 0 {
		goto q
	}
	if uint32(t) <= 2 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ao == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = bd + 20
	ap = ao * 24
s:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(s-12))))
	if be == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	bf = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bf&64 != 0 {
		goto t
	}
	ar = 262
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar
	bg = Fn11685(m, k, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto h
	}
	if bg != 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, _consts[19]))
	if bi != 0 {
		goto i
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as == 18 {
		goto v
	}
	if as == 34 {
		goto w
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bm)+8)) = 3
	b = l1 + 28
a:
	m.G0 = e + 16
	return b
b:
	bt = Fn10127(m, l0, d)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto h
	}
	b = bt
	goto a
p:
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(u+(D|aC)<<2)))
	if E == -1 {
		goto x
	}
	v = E + u
	F = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if F == f {
		x = v
		goto j
	}
	l = v
	n = F
y:
	aD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aD != D {
		goto d
	}
	if n == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if G != aE {
		goto d
	}
	aF = Fn28009(m, n+16, f+16, G)
	a = m.M
	if aF == 0 {
		x = l
		goto j
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if H == -1 {
		goto z
	}
	w = H + u
	I = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if I != f {
		l = w
		n = I
		goto y
	}
	x = w
j:
	g = x
k:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if J != 18 {
		goto A
	}
	if g != 0 {
		goto B
	}
	aH = 25493620
	aI = *(*int32)(unsafe.Add(a, _consts[61]))
	L = aI - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if L == 0 {
		goto C
	}
D:
	aJ = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if aJ != 1 {
		b = N
		goto a
	}
	d = N
	goto b
x:
	g = 0
	goto k
z:
	g = 0
	goto k
E:
	if g == 0 {
		goto F
	}
	aK = 25493620
	aL = *(*int32)(unsafe.Add(a, _consts[61]))
	O = aL - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if O == 0 {
		goto G
	}
H:
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if aM == 1 {
		d = P
		goto b
	}
	b = P
	goto a
A:
	if J == 34 {
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto I
	}
	K = 2
J:
	*(*int32)(unsafe.Add(a, uint32(l0+aG)+8)) = K
	b = l1 + 28
	goto a
I:
	K = 3
	goto J
B:
	b = l1 + 56
	goto a
C:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto D
F:
	b = l1 + 56
	goto a
G:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto H
i:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = bs
	goto a
c:
	bn = *(*int32)(unsafe.Add(a, _consts[19]))
	if bn != 0 {
		goto i
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ax != 18 {
		goto K
	}
	bo = 25493620
	bp = *(*int32)(unsafe.Add(a, _consts[61]))
	ay = bp - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ay == 0 {
		goto L
	}
M:
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if bq == 1 {
		d = az
		goto b
	}
	b = az
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto c
q:
	if t != 4 {
		goto N
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = 0
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aO&4 != 0 {
		goto O
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(S+(aS|o)<<2)))
	if T == -1 {
		y = Q
		goto e
	}
	U = T
P:
	p = U + S
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != o {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if aU != 0 {
		goto l
	}
	h = p
m:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if W != 18 {
		goto Q
	}
	if h != 0 {
		goto R
	}
	aW = 25493620
	aX = *(*int32)(unsafe.Add(a, _consts[61]))
	Y = aX - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if Y == 0 {
		goto S
	}
T:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if aY == 1 {
		d = Z
		goto b
	}
	b = Z
	goto a
e:
	h = y
	goto m
O:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(o) < uint32(aP) {
		goto U
	}
V:
	h = 0
	goto m
U:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = aQ + o<<4
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aR != 0 {
		y = R
		goto e
	}
	goto V
W:
	y = Q
	goto e
l:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if V != -1 {
		U = V
		goto P
	}
	goto W
X:
	if h == 0 {
		goto Y
	}
	aZ = 25493620
	a0 = *(*int32)(unsafe.Add(a, _consts[61]))
	aa = a0 - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aa == 0 {
		goto Z
	}
aa:
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if a1 == 1 {
		d = ab
		goto b
	}
	b = ab
	goto a
Q:
	if W == 34 {
		goto X
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto ab
	}
	X = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(l0+aV)+8)) = X
	b = l1 + 28
	goto a
ab:
	X = 3
	goto ac
R:
	b = l1 + 56
	goto a
S:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto T
Y:
	b = l1 + 56
	goto a
Z:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aa
r:
	i = *(*int32)(unsafe.Add(a, _consts[73]))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(z+(ac|a2)<<2)))
	if ad == -1 {
		goto ad
	}
	A = ad + z
	ae = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ae == i {
		C = A
		goto n
	}
	q = A
	r = ae
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if a3 != ac {
		goto f
	}
	if r == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if af != a4 {
		goto f
	}
	a5 = Fn28009(m, r+16, i+16, af)
	a = m.M
	if a5 == 0 {
		C = q
		goto n
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ag == -1 {
		goto af
	}
	B = ag + z
	ah = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ah != i {
		q = B
		r = ah
		goto ae
	}
	C = B
n:
	j = C
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai != 18 {
		goto ag
	}
	if j != 0 {
		goto ah
	}
	a7 = 25493620
	a8 = *(*int32)(unsafe.Add(a, _consts[61]))
	ak = a8 - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ak == 0 {
		goto ai
	}
aj:
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if a9 == 1 {
		d = al
		goto b
	}
	b = al
	goto a
ad:
	j = 0
	goto o
af:
	j = 0
	goto o
ak:
	if j == 0 {
		goto al
	}
	ba = 25493620
	bb = *(*int32)(unsafe.Add(a, _consts[61]))
	am = bb - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if am == 0 {
		goto am
	}
an:
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if bc == 1 {
		d = an
		goto b
	}
	b = an
	goto a
ag:
	if ai == 34 {
		goto ak
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j != 0 {
		goto ao
	}
	aj = 2
ap:
	*(*int32)(unsafe.Add(a, uint32(l0+a6)+8)) = aj
	b = l1 + 28
	goto a
ao:
	aj = 3
	goto ap
ah:
	b = l1 + 56
	goto a
ai:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aj
al:
	b = l1 + 56
	goto a
am:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto an
v:
	b = l1 + 56
	goto a
g:
	av = 24
	aw = ap - av
	if aw != 0 {
		s = s + av
		ap = aw
		goto s
	}
	goto c
t:
	ar = 6
	goto u
h:
	return 0
w:
	bj = 25493620
	bk = *(*int32)(unsafe.Add(a, _consts[61]))
	at = bk - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if at == 0 {
		goto aq
	}
ar:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if bl == 1 {
		d = au
		goto b
	}
	b = au
	goto a
aq:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ar
as:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+br)+8)) = 2
	b = l1 + 28
	goto a
K:
	if ax != 34 {
		goto as
	}
	b = l1 + 56
	goto a
L:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto M
}
func Fn11325(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, aC, e, o, aD, E, p, aE, f, aF, F, aG, aH, G, H, l int32
	var I, aI, aJ, t, u, aK, q, c, J, K, aL, L, g, v, N, O int32
	var aM, aN, P, Q, R, h, aO, S, T, U, aP, V, W, X, Y, aQ int32
	var aR, aS, aT, aU, w, Z, aa, x, r, aV, b, aW, ab, aX, ac, aY int32
	var aZ, ad, ae, af, ag, y, i, ah, a0, ai, a1, aj, a2, a3, a4, a5 int32
	var ak, al, n, a6, a7, z, A, a8, s, d, am, an, a9, ao, j, B int32
	var ap, aq, ba, bb, ar, as, at, k, bc, au, av, aw, bd, ax, ay, az int32
	var aA, be, bf, bg, bh, bi, C, aB int32
	var bj, bk int64
	D = 0
	aC = m.G0
	e = aC - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aD&4 != 0 {
		goto j
	}
	if o == 0 {
		goto a
	}
	aa = o
	x = D
k:
	r = x * 24
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = r + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aW != 0 {
		goto l
	}
	C = aa
m:
	aB = x + 1
	if uint32(aB) < uint32(C) {
		aa = C
		x = aB
		goto k
	}
a:
	m.G0 = e + 16
	return
j:
	if o == 0 {
		goto a
	}
	E = o
	p = D
n:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = aE + p<<4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aF != 0 {
		goto o
	}
	w = E
p:
	Z = p + 1
	if uint32(Z) < uint32(w) {
		E = w
		p = Z
		goto n
	}
	goto a
o:
	F = m.T0[l1].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if F&1 == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aH - G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = H - G
	I = 24
	aI = base.I32_div_u_s(p*I, I)
	if l != aI {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	if l == 0 {
		c = l
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = l
	u = aJ + H<<4 - 24
q:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aK != 0 {
		c = t
		goto h
	}
	q = t - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	if q != 0 {
		t = q
		u = u - 16
		goto q
	}
	c = q
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(J) < uint32(c) {
		goto r
	}
	K = c
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aL == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[74]))
	if L == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[75]))
	v = 12
	N = L * v
	O = N - v
	aM = base.I32_div_u_s(O, v)
	if aM&1 == 0 {
		goto t
	}
	R = g
u:
	if uint32(O) < 12 {
		goto c
	}
	h = R
v:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == aO {
		goto w
	}
x:
	aP = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if l0 == aP {
		goto y
	}
z:
	Y = h + 24
	if Y != g+N {
		h = Y
		goto v
	}
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aQ != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
g:
	if F&2 != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = aU
	goto p
b:
	return
r:
	K = J
	goto s
t:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 == aN {
		goto B
	}
C:
	R = g + 12
	goto u
B:
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(P) < uint32(c) {
		goto D
	}
	Q = c
E:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q
	goto C
D:
	Q = P
	goto E
w:
	S = h + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(T) < uint32(c) {
		goto F
	}
	U = c
G:
	*(*int32)(unsafe.Add(a, uint32(S))) = U
	goto x
F:
	U = T
	goto G
y:
	V = h + 16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(W) < uint32(c) {
		goto H
	}
	X = c
I:
	*(*int32)(unsafe.Add(a, uint32(V))) = X
	goto z
H:
	X = W
	goto I
A:
	bj = *(*int64)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(e))) = bj
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aS].(func(*base.Module, int32))(m, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto g
l:
	ab = m.T0[l1].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if ab&1 == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+(aY|aZ)<<2)))
	if r != ad {
		goto J
	}
	y = 0
K:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i != 0 {
		goto L
	}
M:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != 0 {
		goto N
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(a2+(a3|a4)<<2))) = aj
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a5 - ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = al - ak
	a6 = base.I32_div_u_s(r, int32(24))
	if n != a6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	if n == 0 {
		d = n
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = n
	A = a7 + al*24 - 40
P:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a8 != 0 {
		d = z
		goto i
	}
	s = z - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	if s != 0 {
		z = s
		A = A - 24
		goto P
	}
	d = s
i:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(am) < uint32(d) {
		goto Q
	}
	an = d
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = an
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if a9 == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[74]))
	if ao == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[75]))
	B = 12
	ap = ao * B
	aq = ap - B
	ba = base.I32_div_u_s(aq, B)
	if ba&1 == 0 {
		goto S
	}
	at = j
T:
	if uint32(aq) < 12 {
		goto d
	}
	k = at
U:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == bc {
		goto V
	}
W:
	bd = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if l0 == bd {
		goto X
	}
Y:
	aA = k + 24
	if aA != j+ap {
		k = aA
		goto U
	}
d:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if be != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
e:
	if ab&2 != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = bi
	goto m
J:
	ae = ad
aa:
	af = ae + ac
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if ag != r {
		ae = ag
		goto aa
	}
	y = af
	goto K
L:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ah&64 != 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto f
	}
	if ah&128 != 0 {
		goto ab
	}
	Fn9443(m, i)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto M
ab:
	Fn28045(m, i)
	a = m.M
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aj
	goto O
Q:
	an = am
	goto R
S:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == bb {
		goto ac
	}
ad:
	at = j + 12
	goto T
ac:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ar) < uint32(d) {
		goto ae
	}
	as = d
af:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = as
	goto ad
ae:
	as = ar
	goto af
V:
	au = k + 4
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(av) < uint32(d) {
		goto ag
	}
	aw = d
ah:
	*(*int32)(unsafe.Add(a, uint32(au))) = aw
	goto W
ag:
	aw = av
	goto ah
X:
	ax = k + 16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ay) < uint32(d) {
		goto ai
	}
	az = d
aj:
	*(*int32)(unsafe.Add(a, uint32(ax))) = az
	goto Y
ai:
	az = ay
	goto aj
Z:
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(e))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bg].(func(*base.Module, int32))(m, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn11326(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, aC, e, o, aD, E, p, aE, f, aF, F, aG, aH, G, H, l int32
	var I, aI, aJ, t, u, aK, q, c, J, K, aL, L, g, v, N, O int32
	var aM, aN, P, Q, R, h, aO, S, T, U, aP, V, W, X, Y, aQ int32
	var aR, aS, aT, aU, w, Z, aa, x, r, aV, b, aW, ab, aX, ac, aY int32
	var aZ, ad, ae, af, ag, y, i, ah, a0, ai, a1, aj, a2, a3, a4, a5 int32
	var ak, al, n, a6, a7, z, A, a8, s, d, am, an, a9, ao, j, B int32
	var ap, aq, ba, bb, ar, as, at, k, bc, au, av, aw, bd, ax, ay, az int32
	var aA, be, bf, bg, bh, bi, C, aB int32
	var bj, bk int64
	D = 0
	aC = m.G0
	e = aC - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aD&4 != 0 {
		goto j
	}
	if o == 0 {
		goto a
	}
	aa = o
	x = D
k:
	r = x * 24
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = r + aV
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aW != 0 {
		goto l
	}
	C = aa
m:
	aB = x + 1
	if uint32(aB) < uint32(C) {
		aa = C
		x = aB
		goto k
	}
a:
	m.G0 = e + 16
	return
j:
	if o == 0 {
		goto a
	}
	E = o
	p = D
n:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = aE + p<<4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aF != 0 {
		goto o
	}
	w = E
p:
	Z = p + 1
	if uint32(Z) < uint32(w) {
		E = w
		p = Z
		goto n
	}
	goto a
o:
	F = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if F&1 == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aH - G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = H - G
	I = 24
	aI = base.I32_div_u_s(p*I, I)
	if l != aI {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	if l == 0 {
		c = l
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = l
	u = aJ + H<<4 - 24
q:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aK != 0 {
		c = t
		goto h
	}
	q = t - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	if q != 0 {
		t = q
		u = u - 16
		goto q
	}
	c = q
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(J) < uint32(c) {
		goto r
	}
	K = c
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aL == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[74]))
	if L == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[75]))
	v = 12
	N = L * v
	O = N - v
	aM = base.I32_div_u_s(O, v)
	if aM&1 == 0 {
		goto t
	}
	R = g
u:
	if uint32(O) < 12 {
		goto c
	}
	h = R
v:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == aO {
		goto w
	}
x:
	aP = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if l0 == aP {
		goto y
	}
z:
	Y = h + 24
	if Y != g+N {
		h = Y
		goto v
	}
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aQ != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
g:
	if F&2 != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = aU
	goto p
b:
	return
r:
	K = J
	goto s
t:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 == aN {
		goto B
	}
C:
	R = g + 12
	goto u
B:
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(P) < uint32(c) {
		goto D
	}
	Q = c
E:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Q
	goto C
D:
	Q = P
	goto E
w:
	S = h + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(T) < uint32(c) {
		goto F
	}
	U = c
G:
	*(*int32)(unsafe.Add(a, uint32(S))) = U
	goto x
F:
	U = T
	goto G
y:
	V = h + 16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(W) < uint32(c) {
		goto H
	}
	X = c
I:
	*(*int32)(unsafe.Add(a, uint32(V))) = X
	goto z
H:
	X = W
	goto I
A:
	bj = *(*int64)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(e))) = bj
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aS].(func(*base.Module, int32))(m, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	goto g
l:
	ab = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, b, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if ab&1 == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+(aY|aZ)<<2)))
	if r != ad {
		goto J
	}
	y = 0
K:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i != 0 {
		goto L
	}
M:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != 0 {
		goto N
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(a2+(a3|a4)<<2))) = aj
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a5 - ak
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = al - ak
	a6 = base.I32_div_u_s(r, int32(24))
	if n != a6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	if n == 0 {
		d = n
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = n
	A = a7 + al*24 - 40
P:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a8 != 0 {
		d = z
		goto i
	}
	s = z - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	if s != 0 {
		z = s
		A = A - 24
		goto P
	}
	d = s
i:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(am) < uint32(d) {
		goto Q
	}
	an = d
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = an
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if a9 == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[74]))
	if ao == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[75]))
	B = 12
	ap = ao * B
	aq = ap - B
	ba = base.I32_div_u_s(aq, B)
	if ba&1 == 0 {
		goto S
	}
	at = j
T:
	if uint32(aq) < 12 {
		goto d
	}
	k = at
U:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == bc {
		goto V
	}
W:
	bd = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if l0 == bd {
		goto X
	}
Y:
	aA = k + 24
	if aA != j+ap {
		k = aA
		goto U
	}
d:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if be != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
e:
	if ab&2 != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = bi
	goto m
J:
	ae = ad
aa:
	af = ae + ac
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if ag != r {
		ae = ag
		goto aa
	}
	y = af
	goto K
L:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ah&64 != 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto f
	}
	if ah&128 != 0 {
		goto ab
	}
	Fn9443(m, i)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto M
ab:
	Fn28045(m, i)
	a = m.M
	goto f
N:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aj
	goto O
Q:
	an = am
	goto R
S:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == bb {
		goto ac
	}
ad:
	at = j + 12
	goto T
ac:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ar) < uint32(d) {
		goto ae
	}
	as = d
af:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = as
	goto ad
ae:
	as = ar
	goto af
V:
	au = k + 4
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(av) < uint32(d) {
		goto ag
	}
	aw = d
ah:
	*(*int32)(unsafe.Add(a, uint32(au))) = aw
	goto W
ag:
	aw = av
	goto ah
X:
	ax = k + 16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(ay) < uint32(d) {
		goto ai
	}
	az = d
aj:
	*(*int32)(unsafe.Add(a, uint32(ax))) = az
	goto Y
ai:
	az = ay
	goto aj
Z:
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bf
	*(*int64)(unsafe.Add(a, uint32(e))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[bg].(func(*base.Module, int32))(m, e)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn11327(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, e, q, ay, u, az, f, g, aA, D, aB, aC, E, F, n, G int32
	var aD, aE, v, w, aF, r, c, H, I, aG, J, h, x, K, L, aH int32
	var aI, N, O, P, i, aJ, Q, R, S, aK, T, U, V, W, aL, aM int32
	var aN, aO, y, o, s, aP, b, aQ, X, aR, Y, aS, aT, Z, aa, ab int32
	var ac, z, j, ad, aU, ae, aV, af, aW, aX, aY, aZ, ag, ah, p, a0 int32
	var a1, A, B, a2, t, d, ai, aj, a3, ak, k, C, al, am, a4, a5 int32
	var an, ao, ap, l, a6, aq, ar, as, a7, at, au, av, aw, a8, a9, ba int32
	var bb int32
	var bc, bd int64
	ax = m.G0
	e = ax - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ay&4 != 0 {
		goto l
	}
	if q == 0 {
		goto a
	}
	y = q
g:
	o = y - 1
	s = o * 24
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = s + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aQ == 0 {
		goto m
	}
	X = m.T0[l1].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if X&1 == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+(aS|aT)<<2)))
	if s != Z {
		goto n
	}
	z = 0
o:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j != 0 {
		goto p
	}
q:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z != 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aW+(aX|aY)<<2))) = af
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aZ - ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = ah - ag
	a0 = base.I32_div_u_s(s, int32(24))
	if p != a0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	if p == 0 {
		d = p
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = a1 + ah*24 - 40
	B = p
t:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a2 != 0 {
		d = B
		goto h
	}
	t = B - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	if t != 0 {
		A = A - 24
		B = t
		goto t
	}
	d = t
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ai) < uint32(d) {
		goto u
	}
	aj = d
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aj
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if a3 == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[74]))
	if ak == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[75]))
	C = 12
	al = ak * C
	am = al - C
	a4 = base.I32_div_u_s(am, C)
	if a4&1 == 0 {
		goto w
	}
	ap = k
x:
	if uint32(am) < 12 {
		goto c
	}
	l = ap
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == a6 {
		goto z
	}
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if l0 == a7 {
		goto B
	}
C:
	aw = l + 24
	if aw != k+al {
		l = aw
		goto y
	}
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if a8 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
e:
	if o == 0 {
		goto a
	}
	if X&2 == 0 {
		y = o
		goto g
	}
a:
	m.G0 = e + 16
	return
E:
	u = q
i:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = u - 1
	g = az + f<<4
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aA == 0 {
		goto F
	}
	D = m.T0[l1].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if D&1 == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aC - E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = F - E
	G = 24
	aD = base.I32_div_u_s(f*G, G)
	if n != aD {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	if n == 0 {
		c = n
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = aE + F<<4 - 24
	w = n
G:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aF != 0 {
		c = w
		goto k
	}
	r = w - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	if r != 0 {
		v = v - 16
		w = r
		goto G
	}
	c = r
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(H) < uint32(c) {
		goto H
	}
	I = c
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aG == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[74]))
	if J == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[75]))
	x = 12
	K = J * x
	L = K - x
	aH = base.I32_div_u_s(L, x)
	if aH&1 == 0 {
		goto J
	}
	P = h
K:
	if uint32(L) < 12 {
		goto d
	}
	i = P
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == aJ {
		goto M
	}
N:
	aK = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if l0 == aK {
		goto O
	}
P:
	W = i + 24
	if W != h+K {
		i = W
		goto L
	}
d:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aL != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
j:
	if f == 0 {
		goto a
	}
	if D&2 == 0 {
		u = f
		goto i
	}
	goto a
l:
	if q == 0 {
		goto a
	}
	goto E
F:
	if f == 0 {
		goto a
	}
	u = f
	goto i
b:
	return
H:
	I = H
	goto I
J:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == aI {
		goto R
	}
S:
	P = h + 12
	goto K
R:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(N) < uint32(c) {
		goto T
	}
	O = c
U:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	goto S
T:
	O = N
	goto U
M:
	Q = i + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(R) < uint32(c) {
		goto V
	}
	S = c
W:
	*(*int32)(unsafe.Add(a, uint32(Q))) = S
	goto N
V:
	S = R
	goto W
O:
	T = i + 16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(U) < uint32(c) {
		goto X
	}
	V = c
Y:
	*(*int32)(unsafe.Add(a, uint32(T))) = V
	goto P
X:
	V = U
	goto Y
Q:
	bc = *(*int64)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(e))) = bc
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aN].(func(*base.Module, int32))(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	goto j
m:
	if o == 0 {
		goto a
	}
	y = o
	goto g
n:
	aa = Z
Z:
	ab = aa + Y
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ac != s {
		aa = ac
		goto Z
	}
	z = ab
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ad&64 != 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = aU - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto f
	}
	if ad&128 != 0 {
		goto aa
	}
	Fn9443(m, j)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto q
aa:
	Fn28045(m, j)
	a = m.M
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = af
	goto s
u:
	aj = ai
	goto v
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == a5 {
		goto ab
	}
ac:
	ap = k + 12
	goto x
ab:
	an = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(an) < uint32(d) {
		goto ad
	}
	ao = d
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	goto ac
ad:
	ao = an
	goto ae
z:
	aq = l + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(ar) < uint32(d) {
		goto af
	}
	as = d
ag:
	*(*int32)(unsafe.Add(a, uint32(aq))) = as
	goto A
af:
	as = ar
	goto ag
B:
	at = l + 16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(au) < uint32(d) {
		goto ah
	}
	av = d
ai:
	*(*int32)(unsafe.Add(a, uint32(at))) = av
	goto C
ah:
	av = au
	goto ai
D:
	bd = *(*int64)(unsafe.Add(a, uint32(b)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(e))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[ba].(func(*base.Module, int32))(m, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn11802(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, aO, j, aP, e, aQ, R, k, b, aR, d, aS, S, t, aT, T int32
	var U, aU, aV, l, n, V, aW, aX, aY, aZ, c, W, X, i, a0, Y int32
	var Z, u, aa, v, ab, ac, ad, a1, ae, af, ag, w, ah, x, ai, aj int32
	var ak, al, a2, f, am, y, z, an, ao, A, ap, aq, B, ar, as, C int32
	var at, D, au, E, av, aw, ax, F, G, ay, H, az, aA, aB, aC, aD int32
	var g, o, a3, a4, I, aE, a5, aF, aG, J, aH, K, aI, aJ, aK, L int32
	var a6, a7, h, N, O, aL, a8, a9, P, p, Q, aM, ba, bb, bc, q int32
	var r, aN, bd, be int32
	_, _, _ = aQ, aT, aU
	s = l2
	aO = l3
	j = 0
	aP = m.G0
	e = aP - 16
	m.G0 = e
	aQ = base.B2i32(l1 < j)
	if l1 < j {
		goto g
	}
	R = 2
h:
	if l1 < j {
		goto i
	}
	k = l1
j:
	b = Fn11800(m, l0, R, k, e+12, e+11, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d == 9999 {
		goto k
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if aY == 1 {
		goto l
	}
	c = l4
m:
	if 0 <= d {
		goto n
	}
	if 4294967292 < uint32(d) {
		goto o
	}
	X = 45
	i = 1 - d
p:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a0)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Y == 0 {
		goto q
	}
	Z = 2
	u = c + Z
	aa = Y
	v = b + Z
r:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aa)
	ab = 1
	ac = u + ab
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ad != 0 {
		u = ac
		aa = ad
		v = v + ab
		goto r
	}
	h = ac
s:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aO)
	if 10 <= uint32(i) {
		goto t
	}
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(bb)
	bc = i | 48
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(bc)
a:
	q = b - 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(1) << (uint(r) % 32)
	if 8 <= r {
		goto u
	}
	aN = r << 2
	bd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[76]))) = q
v:
	be = *(*int32)(unsafe.Add(a, _consts[77]))
	if b != be {
		goto d
	}
w:
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
d:
	m.G0 = e + 16
	return l4
g:
	R = j
	goto h
i:
	k = 17
	goto j
c:
	return 0
k:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	if aS != 0 {
		goto x
	}
	S = 9357320
y:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aT = base.B2i32(t == 73)
	if t == 73 {
		goto z
	}
	T = 9357320
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if t == 73 {
		goto B
	}
	U = 9076268
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	aU = Fn27984(m, l4, k+1, 8559703, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	l = b - 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(1) << (uint(n) % 32)
	if 8 <= n {
		goto D
	}
	V = n << 2
	aW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[76]))) = l
E:
	aX = *(*int32)(unsafe.Add(a, _consts[77]))
	if b == aX {
		goto w
	}
	goto d
x:
	S = 9227324
	goto y
z:
	T = S
	goto A
B:
	U = 9100823
	goto C
D:
	Fn28045(m, l)
	a = m.M
	goto E
l:
	aZ = 45
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(aZ)
	c = l4 + 1
	goto m
q:
	a7 = 48
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(a7)
	h = c + 3
	goto s
b:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a3 == 0 {
		L = g
		goto e
	}
	if o == b {
		goto F
	}
	I = g
G:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(s)
	aE = I + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = b + a5
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG == 0 {
		L = aE
		goto e
	}
	J = aE
	aH = aG
	K = aF + 1
H:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(aH)
	aI = 1
	aJ = J + aI
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aK != 0 {
		J = aJ
		aH = aK
		K = K + aI
		goto H
	}
	L = aJ
e:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(a6)
	goto a
f:
	F = aw
	G = ax
	ay = W
I:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H != 0 {
		goto J
	}
	az = 48
K:
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(az)
	aA = 1
	aB = F + aA
	aC = G + base.B2i32(H != 0)
	aD = ay - aA
	if aD != 0 {
		F = aB
		G = aC
		ay = aD
		goto I
	}
	g = aB
	o = aC
	goto b
L:
	f = c
	am = d & 2147483644
	y = b
M:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z != 0 {
		goto N
	}
	an = 48
O:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(an)
	ao = y + base.B2i32(z != 0)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if A != 0 {
		goto P
	}
	ap = 48
Q:
	*(*uint8)(unsafe.Add(a, uint32(f+1))) = uint8(ap)
	aq = ao + base.B2i32(A != 0)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if B != 0 {
		goto R
	}
	ar = 48
S:
	*(*uint8)(unsafe.Add(a, uint32(f+2))) = uint8(ar)
	as = aq + base.B2i32(B != 0)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if C != 0 {
		goto T
	}
	at = 48
U:
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(at)
	D = as + base.B2i32(C != 0)
	au = 4
	E = f + au
	av = am - au
	if av != 0 {
		f = E
		am = av
		y = D
		goto M
	}
	if W == 0 {
		g = E
		o = D
		goto b
	}
	aw = E
	ax = D
	goto f
o:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(s)
	a1 = 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a1)
	ae = 0 - d
	if ae != 0 {
		goto V
	}
W:
	af = c - d + 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ag != 0 {
		goto X
	}
	al = af
Y:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(a2)
	goto a
Z:
	X = 43
	i = d - 1
	goto p
n:
	if uint32(k) < uint32(d) {
		goto Z
	}
	if d == 0 {
		goto aa
	}
	W = d & 3
	if 4 <= uint32(d) {
		goto L
	}
	aw = c
	ax = b
	goto f
aa:
	g = c
	o = b
	goto b
V:
	base.MemoryFill(m, c+2, int32(48), ae)
	goto W
X:
	w = af
	ah = ag
	x = b + 1
ab:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ah)
	ai = 1
	aj = w + ai
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ak != 0 {
		w = aj
		ah = ak
		x = x + ai
		goto ab
	}
	al = aj
	goto Y
N:
	an = z
	goto O
P:
	ap = A
	goto Q
R:
	ar = B
	goto S
T:
	at = C
	goto U
J:
	az = H
	goto K
F:
	a4 = 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a4)
	I = g + 1
	goto G
t:
	N = h + 2
	O = i
ac:
	aL = N + 1
	a8 = base.I32_div_u_s(O, int32(10))
	if 99 < uint32(O) {
		N = aL
		O = a8
		goto ac
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(N+2))) = uint8(a9)
	P = aL
	p = i
ad:
	Q = 10
	aM = base.I32_div_u_s(p, Q)
	ba = p - aM*Q | 48
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ba)
	if base.B2i32(uint32(p) < uint32(Q)) == 0 {
		P = P - 1
		p = aM
		goto ad
	}
	goto a
u:
	Fn28045(m, q)
	a = m.M
	goto v
}
func Fn12250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aS, c, s, aT, d, b, F, aU, aV, aW, t, G, H, I, aX, aY int32
	var u, J, ah, aZ, a0, K, a1, a2, a3, L, N, ai, aj, O, P, a4 int32
	var a5, a6, v, Q, a7, a8, w, x, a9, ba, bb, bc, bd, be, R, o int32
	var bf, ak, bg, bh, al, bi, bj, am, an, bk, bl, bm, h, ao, S, bn int32
	var bo, T, U, bp, bq, f, i, p, y, z, br, bs, bt, ap, bu, V int32
	var bv, aq, bw, bx, ar, by, as, bz, W, e, bA, at, au, av, g, k int32
	var aw, ax, bB, bC, bD, bE, bF, bG, ay, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, X, bU, bV, Y, bW, bX, bY, Z, aa, ab int32
	var bZ, b0, b1, A, B, b2, b3, b4, b5, b6, b7, az, aA, b8, q, b9 int32
	var aB, ca, cb, aC, cc, cd, aD, aE, ce, cf, cg, aF, ac, ch, ci, cj int32
	var ad, ae, aG, ck, cl, aH, aI, cm, cn, co, af, j, n, aJ, r, cp int32
	var aK, aL, C, ag, cq, cr, cs, D, E, ct, aM, cu, cv, aN, cw, aO int32
	var cx, cy, aP, cz, cA, aQ, aR, cB, cC, cD, l int32
	_, _, _ = bU, cu, cx
	aS = m.G0
	c = aS - 48
	m.G0 = c
	s = -1
	if l0 == 0 {
		l = s
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aT == 0 {
		l = s
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		l = s
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		l = s
		goto c
	}
	F = 0
	if b == F {
		t = F
		goto q
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if aU&3 != 0 {
		t = F
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = aV - aW
q:
	if l1 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == C {
		D = C
		goto r
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cq&3 != 0 {
		D = C
		goto r
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = cr + cs
r:
	E = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+24)))
	if ct&2 != 0 {
		goto H
	}
	if E == 0 {
		goto I
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	aO = 0
	cx = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, cw, D, c+40, aO, c+44, aO)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
h:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == 0 {
		goto i
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cz&7 != 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(cA-aQ) < uint32(aP) {
		goto i
	}
	aR = aP + aQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	cB = 0
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(cC+aR))) = uint8(cB)
i:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	l = cD
c:
	m.G0 = c + 48
	return l
G:
	G = t
	H = 0
J:
	I = 0
	if d == I {
		u = I
		goto s
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if aX&3 != 0 {
		u = I
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = aY
s:
	if 65536 <= uint32(u) {
		goto K
	}
	J = u
L:
	ah = J << 2
	if uint32(G) <= uint32(ah) {
		goto M
	}
	N = G
N:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J
	ai = 262144
	if uint32(ai) <= uint32(N) {
		goto O
	}
	aj = N
P:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aj
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = 0
	if b == P {
		v = P
		goto t
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if a4&3 != 0 {
		v = P
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = a5 + a6
t:
	Q = 0
	if d == Q {
		w = Q
		goto u
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if a7&3 != 0 {
		w = Q
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	w = a8
u:
	x = *(*int32)(unsafe.Add(a, uint32(O)+8))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+24)))
	if a9&2 != 0 {
		goto Q
	}
	if x == 0 {
		goto v
	}
	bc = *(*int32)(unsafe.Add(a, uint32(O)+16))
	bd = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, bc, v, c+40, w, c+44, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	R = bd
R:
	o = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if d == 0 {
		goto e
	}
	if o == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if bf&3 != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ak) < uint32(o) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ak - o
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bg + o
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bh - o
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == 0 {
		goto j
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bi&7 != 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bj-am) < uint32(al) {
		goto j
	}
	an = al + am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(bl+an))) = uint8(bk)
j:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	h = bm + H
	ao = R & (R >> 31)
	switch ao + 3 {
	case 0:
		aF = h
		goto w
	case 1:
		goto S
	default:
		j = ao
		n = h
	}
f:
	aJ = 0
	if base.B2i32(j != aJ)&base.B2i32(n <= aJ) != 0 {
		r = j
		goto x
	}
	if j != -4 {
		l = n
		goto c
	}
	r = j
x:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cp == 0 {
		goto T
	}
U:
	l = r
	goto c
k:
	j = -1
	n = af
	goto f
V:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ae
	if d != ae {
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == 0 {
		goto l
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ck&7 != 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(cl-aH) < uint32(aG) {
		goto l
	}
	aI = aG + aH
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(cn+aI))) = uint8(cm)
l:
	co = *(*int32)(unsafe.Add(a, uint32(c)+40))
	af = co + H
	goto k
K:
	J = 65536
	goto L
M:
	aZ = Fn12204(m, b, ah)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ < 0 {
		goto W
	}
	K = 0
	if b == K {
		L = K
		goto y
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if a1&3 != 0 {
		L = K
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = a2 - a3
y:
	N = L
	goto N
b:
	return 0
W:
	r = -4
	goto x
O:
	aj = ai
	goto P
v:
	goto V
Q:
	if x == 0 {
		goto v
	}
	ba = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, c+40, w, c+44)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	R = ba
	goto R
w:
	ac = 0
	if b == ac {
		ad = ac
		goto z
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if ch&3 != 0 {
		ad = ac
		goto z
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = ci - cj
z:
	G = ad
	H = aF
	goto J
S:
	S = 0
	if d == S {
		T = S
		goto A
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bn&3 != 0 {
		T = S
		goto A
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = bo
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	U = 0
	if d == U {
		f = U
		goto B
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if bp&3 != 0 {
		f = U
		goto B
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	f = bq
B:
	i = c + 12
	if f == 0 {
		goto C
	}
	if i == 0 {
		goto C
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	y = p & 255
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= p {
		goto X
	}
	if z < 2 {
		goto a
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if -65 < br {
		goto a
	}
	if uint32(p) <= 4294967263 {
		goto Y
	}
	if z == 2 {
		goto a
	}
	bt = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if -65 < bt {
		goto a
	}
	if uint32(p) <= 4294967279 {
		goto Z
	}
	if uint32(z) < 4 {
		goto a
	}
	bw = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	if -65 < bw {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 4
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	ar = y<<18&1835008 | bx&63<<12
	if uint32(ar-1114112) < 4293918720 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	as = 63
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	e = by&as | bz&as<<6 | ar
m:
	if e <= 0 {
		goto aa
	}
	bA = 8998
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(bA)
	if uint32(e) < 10 {
		goto ab
	}
	at = 2
ac:
	if uint32(e) <= 99 {
		g = at
		goto n
	}
	if uint32(e) < 1000 {
		goto ad
	}
	au = 4
ae:
	if uint32(e) <= 9999 {
		g = au
		goto n
	}
	if 999999 < uint32(e) {
		g = 7
		goto n
	}
	if uint32(e) < 100000 {
		goto af
	}
	av = 6
ag:
	g = av
n:
	k = c + 16 | 2 + g
	aw = 10
	ax = base.I32_div_u_s(e, aw)
	bB = e - ax*aw | 48
	*(*uint8)(unsafe.Add(a, uint32(k-1))) = uint8(bB)
	if uint32(g) < 2 {
		goto d
	}
	bC = base.I32_rem_u_s(ax, int32(10))
	bD = bC | 48
	*(*uint8)(unsafe.Add(a, uint32(c+16|g))) = uint8(bD)
	if g == 2 {
		goto d
	}
	bE = base.I32_div_u_s(e, int32(100))
	bF = base.I32_rem_u_s(bE, int32(10))
	bG = bF | 48
	*(*uint8)(unsafe.Add(a, uint32(k-3))) = uint8(bG)
	if uint32(g) < 4 {
		goto d
	}
	ay = 4
	bH = base.I32_div_u_s(e, int32(1000))
	bI = base.I32_rem_u_s(bH, int32(10))
	bJ = bI | 48
	*(*uint8)(unsafe.Add(a, uint32(k-ay))) = uint8(bJ)
	if g == ay {
		goto d
	}
	bK = base.I32_div_u_s(e, int32(10000))
	bL = base.I32_rem_u_s(bK, int32(10))
	bM = bL | 48
	*(*uint8)(unsafe.Add(a, uint32(k-5))) = uint8(bM)
	if uint32(g) < 6 {
		goto d
	}
	bN = base.I32_div_u_s(e, int32(100000))
	bO = base.I32_rem_u_s(bN, int32(10))
	bP = bO | 48
	*(*uint8)(unsafe.Add(a, uint32(k-6))) = uint8(bP)
	if g != 7 {
		goto d
	}
	bQ = base.I32_div_u_s(e, int32(1000000))
	bR = base.I32_rem_u_s(bQ, int32(10))
	bS = bR | 48
	*(*uint8)(unsafe.Add(a, uint32(k-7))) = uint8(bS)
d:
	bT = 59
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bT)
	X = g + 3
	bU = Fn12204(m, b, X<<2)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	Y = 0
	if b == Y {
		Z = Y
		goto D
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bW&3 != 0 {
		Z = Y
		goto D
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = bX - bY
D:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = 0
	if b == ab {
		A = ab
		goto E
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bZ&3 != 0 {
		A = ab
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = b0 + b1
E:
	B = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+24)))
	if b2&2 != 0 {
		goto ah
	}
	if B == 0 {
		af = h
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	b6 = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b5, A, c+40, c+16, c+44, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	az = b6
ai:
	aA = -1
	if az < 0 {
		j = aA
		n = h
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if b8 != X {
		j = aA
		n = h
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto g
	}
	if q == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if b9&3 != 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(aB) < uint32(q) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB - q
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ca + q
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cb - q
g:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b == 0 {
		goto o
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if cc&7 != 0 {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(cd-aD) < uint32(aC) {
		goto o
	}
	aE = aC + aD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	ce = 0
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(cf+aE))) = uint8(ce)
o:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aF = cg + h
	goto w
p:
	e = W
	goto m
F:
	W = -1
	goto p
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto F
C:
	if i == 0 {
		goto F
	}
	goto a
X:
	if z <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	e = y
	goto m
Y:
	if uint32(p) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 2
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	e = y<<6&1984 | bs&63
	goto m
Z:
	*(*int32)(unsafe.Add(a, uint32(i))) = 3
	ap = y << 12 & 61440
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	V = ap | bu&63<<6
	if uint32(V) < 2048 {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aq = V | bv&63
	if uint32(V) < 55296 {
		W = aq
		goto p
	}
	if uint32(ap) < 57344 {
		goto a
	}
	W = aq
	goto p
aa:
	j = -2
	n = h
	goto f
ab:
	at = 1
	goto ac
ad:
	au = 3
	goto ae
af:
	av = 5
	goto ag
ah:
	if B == 0 {
		af = h
		goto k
	}
	b3 = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, c+40, c+16, c+44)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
	az = b3
	goto ai
T:
	if r == -2 {
		goto aj
	}
	aK = 1
ak:
	if r == -4 {
		goto al
	}
	aL = aK
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aL
	goto U
aj:
	aK = 81
	goto ak
al:
	aL = 2
	goto am
H:
	if E == 0 {
		goto an
	}
	cu = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, c+40, 0, c+44)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	goto h
an:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aM
	goto h
I:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aN
	goto h
}
func Fn12408(m *base.Module, l0 int32) {
	b := m.M
	var ae, d, af, ag, e, ah, c, k, p, ai, aj, C, ak, al, am, an int32
	var ao, ap, D, aq, ar, as, at, au, av, aw, ax, ay, E, az, aA, F int32
	var aB, aC, aD, q, G, H, r, g, I, J, s, t, u, aE, K, L int32
	var v, N, O, aF, l, P, Q, h, w, R, n, o, S, aG, aH, aI int32
	var T, aJ, aK, U, aL, x, V, aM, aN, aO, aP, W, aQ, aR, aS, f int32
	var X, a, Y, Z, aa, ab, ac, y, aT, aU, ad, aV, aW, aX, z, A int32
	var B, i, j, aY int32
	ae = m.G0
	d = ae - 240
	m.G0 = d
	af = Fn12398(m, l0)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if af < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	ah = *(*int32)(unsafe.Add(b, uint32(e)+20))
	c = *(*int32)(unsafe.Add(b, uint32(e)+16))
	if ah-c < 4 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	p = *(*int32)(unsafe.Add(b, uint32(e)+52))
	if p&1 != 0 {
		goto q
	}
	switch k - 239 {
	case 0:
		goto r
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto b
	case 15:
		goto s
	case 16:
		goto t
	default:
	}
	switch k - 60 {
	case 0:
		goto u
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto b
	case 16:
		goto v
	default:
	}
	if k != 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	ak = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if ak != 0 {
		goto i
	}
	if C&255 != 0 {
		goto i
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if al != 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if am != 60 {
		goto b
	}
	i = 5
	j = 8
e:
	*(*int32)(unsafe.Add(b, uint32(e)+52)) = j | p
	Fn12404(m, l0, i)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto c
	}
b:
	m.G0 = d + 240
	return
c:
	return
q:
	if k != 239 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if ai != 187 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if aj != 191 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = c + 3
	goto b
f:
	*(*int32)(unsafe.Add(b, uint32(e)+16)) = c + A
	i = B
	j = z
	goto e
r:
	aW = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aW != 187 {
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if aX != 191 {
		goto b
	}
	z = 2
	A = 3
	B = 1
	goto f
s:
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aV != 255 {
		goto b
	}
	z = 6
	A = 2
	B = 3
	goto f
t:
	aU = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if aU != 254 {
		goto b
	}
	ad = 2
	z = 4
	A = ad
	B = ad
	goto f
v:
	at = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if at != 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if au != 111 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if av != 167 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if aw != 148 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+52)) = p | 8
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+512))
	ay = *(*int32)(unsafe.Add(b, uint32(l0)+516))
	E = Fn12245(m, 9167018, 1, ax, ay, d+28)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if E != 0 {
		f = E
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(d)+20)) = 199
	aA = *(*int32)(unsafe.Add(b, uint32(e)+20))
	F = *(*int32)(unsafe.Add(b, uint32(e)+16))
	*(*int32)(unsafe.Add(b, uint32(d)+24)) = aA - F
	aB = *(*int32)(unsafe.Add(b, uint32(d)+28))
	aC = Fn12248(m, aB, d+32, d+20, F, d+24, 0)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if aC < 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(b, uint32(d)+20))
	G = 0
	*(*uint8)(unsafe.Add(b, uint32(q+(d+32)))) = uint8(G)
	if q <= G {
		goto d
	}
	H = q
	r = 0
w:
	g = d + 32 + r
	I = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if I != 101 {
		goto x
	}
	J = 8763725
	if g == J {
		goto j
	}
	if g == 0 {
		goto y
	}
	s = g
	t = J
	u = 7
z:
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	K = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	L = aE - K
	if L != 0 {
		N = L
		goto A
	}
	if u == 0 {
		goto j
	}
	v = 1
	if K != 0 {
		s = s + v
		t = t + v
		u = u - v
		goto z
	}
j:
	N = 0
A:
	O = N
B:
	if O != 0 {
		goto C
	}
	l = g + 9
D:
	P = int32(*(*uint8)(unsafe.Add(b, uint32(l-1))))
	Q = P - 9
	if 23 < uint32(Q) {
		goto k
	}
	if int32(1)<<(uint(Q)%32)&8388627 == 0 {
		goto k
	}
	l = l + 1
	goto D
u:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if ap != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	aq = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if aq != 0 {
		goto l
	}
	if D&255 != 0 {
		goto l
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if ar != 0 {
		goto b
	}
	i = 4
	j = 8
	goto e
i:
	if C&255 != 60 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if an != 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if ao != 63 {
		goto b
	}
	i = 3
	j = 6
	goto e
l:
	if D&255 != 63 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if as != 0 {
		goto b
	}
	i = 2
	j = 4
	goto e
g:
	switch f - 1 {
	case 0:
		goto E
	case 1, 2, 9, 10, 11, 12, 13, 14, 15, 16, 21, 25, 26, 27, 28, 29, 30, 34, 39, 40, 41, 44, 46, 52, 57, 62, 64, 65, 67, 71, 75, 76, 86, 89, 90, 92, 93, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 110, 111, 112:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		X = 8783152
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8:
		goto L
	case 17:
		goto M
	case 18:
		goto N
	case 19:
		goto O
	case 20:
		goto P
	case 22:
		goto Q
	case 23:
		goto R
	case 24:
		goto S
	case 31:
		goto T
	case 32:
		goto U
	case 33:
		goto V
	case 35, 36:
		goto W
	case 37:
		goto X
	case 38:
		goto Y
	case 42:
		goto Z
	case 43:
		goto aa
	case 45:
		goto ab
	case 47:
		goto ac
	case 48:
		goto ad
	case 49:
		goto ae
	case 50:
		goto af
	case 51:
		goto ag
	case 53:
		goto ah
	case 54:
		goto ai
	case 55:
		goto aj
	case 56:
		goto ak
	case 58:
		goto al
	case 59:
		goto am
	case 60:
		goto an
	case 61:
		goto ao
	case 63:
		goto ap
	case 66:
		goto aq
	case 68:
		goto ar
	case 69:
		goto as
	case 70:
		goto at
	case 72:
		goto au
	case 73:
		goto av
	case 74:
		goto aw
	case 77:
		goto ax
	case 78:
		goto ay
	case 79:
		goto az
	case 80:
		goto aA
	case 81:
		goto aB
	case 82:
		goto aC
	case 83:
		goto aD
	case 84:
		goto aE
	case 85:
		goto aF
	case 87:
		goto aG
	case 88:
		goto aH
	case 91:
		goto aI
	case 94:
		goto aJ
	case 95:
		goto aK
	case 109:
		goto aL
	case 113:
		goto aM
	case 114:
		goto m
	case 115:
		goto aN
	case 116:
		goto aO
	case 117:
		goto aP
	default:
	}
	switch f - 1500 {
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
	case 8:
		goto aY
	case 9:
		goto aZ
	case 10:
		goto a0
	case 11:
		goto a1
	case 12:
		goto a2
	case 13:
		goto a3
	case 14:
		goto a4
	case 15:
		goto m
	case 16:
		goto a5
	case 17:
		goto a6
	case 18:
		goto a7
	case 19:
		goto a8
	case 20:
		goto a9
	case 21:
		goto ba
	case 22:
		goto bb
	case 23:
		goto bc
	case 24:
		goto bd
	case 25:
		goto be
	case 26:
		goto bf
	case 27:
		goto bg
	case 28:
		goto bh
	case 29:
		goto bi
	case 30:
		goto bj
	case 31:
		goto bk
	case 32:
		goto bl
	case 33:
		goto bm
	case 34:
		goto bn
	case 35:
		goto bo
	case 36:
		goto bp
	case 37:
		goto bq
	case 38:
		goto br
	case 39:
		goto bs
	case 40:
		goto bt
	case 41:
		goto bu
	case 42:
		goto bv
	case 43:
		goto bw
	case 44:
		goto bx
	case 45:
		goto by
	case 46:
		goto bz
	case 47:
		goto bA
	case 48:
		goto bB
	case 49:
		goto bC
	case 50:
		goto bD
	case 51:
		goto bE
	case 52:
		goto bF
	case 53:
		goto bG
	case 54:
		goto bH
	case 55:
		goto bI
	case 56:
		goto bJ
	case 57:
		goto bK
	default:
	}
F:
	X = 8849150
I:
	a = X
a:
	Y = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	*(*int32)(unsafe.Add(b, uint32(d)+4)) = 9329769
	*(*int32)(unsafe.Add(b, uint32(d))) = a
	if Y != 0 {
		goto bL
	}
	Z = 1
bM:
	aa = 3
	if Y != 0 {
		goto bN
	}
	ab = aa
bO:
	if f != 32 {
		goto bP
	}
	ac = ab
bQ:
	y = 0
	Fn12393(m, l0, Z, f, ac, 9329769, y, y, y, 9313836, d)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	goto b
n:
	aR = *(*int32)(unsafe.Add(b, uint32(d)+28))
	Fn12406(m, l0, aR)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	goto b
d:
	aM = *(*int32)(unsafe.Add(b, uint32(d)+28))
	Fn12251(m, aM)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(b, uint32(l0)+512))
	aP = *(*int32)(unsafe.Add(b, uint32(l0)+516))
	W = Fn12245(m, 9167018, 1, aO, aP, d+28)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	if W != 0 {
		f = W
		goto g
	}
	goto n
o:
	V = r + 1
	if V < x {
		H = x
		r = V
		goto w
	}
	goto d
x:
	if I == 62 {
		goto d
	}
	x = H
	goto o
y:
	O = -1
	goto B
C:
	aF = *(*int32)(unsafe.Add(b, uint32(d)+20))
	x = aF
	goto o
bR:
	if P != 61 {
		goto d
	}
	h = l
bS:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	R = w - 9
	if 23 < uint32(R) {
		goto p
	}
	if int32(1)<<(uint(R)%32)&8388627 == 0 {
		goto p
	}
	h = h + 1
	goto bS
k:
	goto bR
bT:
	switch w - 34 {
	case 0, 5:
		goto bU
	default:
		goto d
	}
p:
	goto bT
bU:
	n = h + 1
bV:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if uint32((o-48)&255) < 10 {
		goto h
	}
	if uint32((o&-33-65)&255) < 26 {
		goto h
	}
	S = o & 255
	if uint32(S-45) < 2 {
		goto h
	}
	if S != 95 {
		goto bW
	}
h:
	n = n + 1
	goto bV
bW:
	if o&255 != w {
		goto d
	}
	aG = 0
	*(*uint8)(unsafe.Add(b, uint32(n))) = uint8(aG)
	aH = *(*int32)(unsafe.Add(b, uint32(d)+28))
	Fn12251(m, aH)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	T = 1
	aJ = *(*int32)(unsafe.Add(b, uint32(l0)+512))
	aK = *(*int32)(unsafe.Add(b, uint32(l0)+516))
	U = Fn12245(m, h+T, T, aJ, aK, d+28)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	if U == 0 {
		goto n
	}
	f = U
	goto g
bK:
	a = 8705372
	goto a
bJ:
	a = 8403390
	goto a
bI:
	a = 8797792
	goto a
bH:
	a = 8797866
	goto a
bG:
	a = 8720747
	goto a
bF:
	a = 8914424
	goto a
bE:
	a = 8908609
	goto a
bD:
	a = 8484656
	goto a
bC:
	a = 8591578
	goto a
bB:
	a = 8711045
	goto a
bA:
	a = 8436836
	goto a
bz:
	a = 8591656
	goto a
by:
	a = 8591383
	goto a
bx:
	a = 8589915
	goto a
bw:
	a = 8392765
	goto a
bv:
	a = 8722360
	goto a
bu:
	a = 8438022
	goto a
bt:
	a = 8511833
	goto a
bs:
	a = 8723254
	goto a
br:
	a = 8698931
	goto a
bq:
	a = 8844622
	goto a
bp:
	a = 8817127
	goto a
bo:
	a = 8899119
	goto a
bn:
	a = 8510796
	goto a
bm:
	a = 8660561
	goto a
bl:
	a = 8903238
	goto a
bk:
	a = 8391061
	goto a
bj:
	a = 8396221
	goto a
bi:
	a = 8905222
	goto a
bh:
	a = 8873814
	goto a
bg:
	a = 8875556
	goto a
bf:
	a = 8839939
	goto a
be:
	a = 8589450
	goto a
bd:
	a = 8395835
	goto a
bc:
	a = 8873838
	goto a
bb:
	a = 8698858
	goto a
ba:
	a = 8751694
	goto a
a9:
	a = 8736943
	goto a
a8:
	a = 8533830
	goto a
a7:
	a = 8547924
	goto a
a6:
	a = 8396347
	goto a
a5:
	a = 8589069
	goto a
a4:
	a = 8712721
	goto a
a3:
	a = 8510709
	goto a
a2:
	a = 8845017
	goto a
a1:
	a = 8510917
	goto a
a0:
	a = 8501176
	goto a
aZ:
	a = 8590756
	goto a
aY:
	a = 8935961
	goto a
aX:
	a = 8543838
	goto a
aW:
	a = 8929153
	goto a
aV:
	a = 8394606
	goto a
aU:
	a = 8849449
	goto a
aT:
	a = 8583321
	goto a
aS:
	a = 8839376
	goto a
aR:
	a = 8931064
	goto a
aQ:
	a = 8592838
	goto a
L:
	a = 8602389
	goto a
T:
	a = 8763428
	goto a
aO:
	a = 8392796
	goto a
aN:
	a = 8552143
	goto a
m:
	a = 8464349
	goto a
aM:
	a = 8936248
	goto a
aA:
	a = 8763089
	goto a
aL:
	a = 8751793
	goto a
aK:
	a = 8670256
	goto a
aF:
	a = 8721832
	goto a
aE:
	a = 8937337
	goto a
H:
	a = 8464831
	goto a
G:
	a = 8391081
	goto a
ax:
	a = 9266922
	goto a
ay:
	a = 8827326
	goto a
U:
	a = 9287843
	goto a
V:
	a = 9272893
	goto a
aw:
	a = 9270200
	goto a
av:
	a = 8881637
	goto a
an:
	a = 8908880
	goto a
Q:
	a = 9270217
	goto a
aB:
	a = 8818044
	goto a
ak:
	a = 8908325
	goto a
aj:
	a = 8918549
	goto a
al:
	a = 8916617
	goto a
aJ:
	a = 8907959
	goto a
am:
	a = 8481290
	goto a
aP:
	a = 8481430
	goto a
aC:
	a = 8908250
	goto a
au:
	a = 9270187
	goto a
P:
	a = 8481369
	goto a
ai:
	a = 8908404
	goto a
ah:
	a = 8908442
	goto a
ar:
	a = 8908287
	goto a
ag:
	a = 8908364
	goto a
af:
	a = 8661045
	goto a
aq:
	a = 8661005
	goto a
ae:
	a = 8660963
	goto a
aI:
	a = 8896529
	goto a
aD:
	a = 8918363
	goto a
ad:
	a = 8661506
	goto a
ac:
	a = 8807457
	goto a
ap:
	a = 8827872
	goto a
ab:
	a = 8826295
	goto a
az:
	a = 9236958
	goto a
at:
	a = 8753954
	goto a
as:
	a = 8754105
	goto a
ao:
	a = 8460419
	goto a
aa:
	a = 8908507
	goto a
Z:
	a = 8908477
	goto a
X:
	a = 8539076
	goto a
Y:
	a = 8908583
	goto a
aG:
	a = 8481327
	goto a
W:
	a = 8908554
	goto a
aH:
	a = 8626875
	goto a
S:
	a = 9270242
	goto a
R:
	a = 8826919
	goto a
O:
	a = 8746451
	goto a
N:
	a = 8746413
	goto a
M:
	a = 8464776
	goto a
E:
	a = 8591181
	goto a
K:
	a = 8784159
	goto a
J:
	a = 8783187
	goto a
bL:
	Z = 5
	goto bM
bN:
	ab = 2
	goto bO
bP:
	ac = aa
	goto bQ
}
func Fn14009(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, e, x, y, f, g, z, A, B, h, C, D, E, F, i int32
	var j, G, H, I, k, J, K, L, N, O, P, Q, c, R, S, T int32
	var U, V, W, X, l, Y, Z, aa, ab, n, ac, ad, ae, af, o, ag int32
	var ah, ai, p, aj, ak, al, q, r, am, s, an, t, ao, ap, aq, ar int32
	var as, u, at, au, av, aw, d, b, ax int32
	var ay, az, aA, aB, aC int64
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(e)+116))
	y = *(*int32)(unsafe.Add(a, uint32(x)+40))
	f = y & 8
	if f != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 772 {
		goto d
	}
	if g == 65536 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch z - 1 {
	case 0:
		goto o
	default:
	case 7:
		goto p
	case 9, 19, 46, 48:
		goto e
	case 11:
		goto q
	case 13, 14:
		goto r
	case 16:
		goto s
	case 17, 51:
		goto f
	case 50:
		goto t
	}
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	Fn15027(m, 8976964, 448, 8649545)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	h = 0
	Fn13998(m, l0, 80, 786691, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	b = 0
a:
	ax = m.G0
	m.G0 = ax + 32
	return b
n:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = d
	b = d
	goto a
e:
	d = 1
	goto g
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch Z {
	case 0:
		goto h
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	default:
	case 9:
		goto x
	case 12:
		goto y
	case 13:
		goto z
	case 14:
		goto A
	case 16:
		goto B
	case 17:
		goto C
	case 18:
		goto D
	case 19:
		goto E
	case 20:
		goto F
	case 45:
		goto G
	case 50:
		goto H
	}
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn15027(m, 8976964, 553, 8649473)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	n = 0
	Fn13998(m, l0, 80, 786691, n, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	b = 0
	goto a
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if Y == -1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 47
	b = 1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 20
	b = 1
	goto a
r:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if X == 1 {
		goto J
	}
	l = 20
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l
	b = 1
	goto a
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if U == 0 {
		goto L
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	if V != 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+2260))
	if W == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 15
	b = 1
	goto a
t:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+2232))
	if S != 2 {
		goto f
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if T&32 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 52
	b = 1
	goto a
q:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	switch K - 3 {
	case 0, 4:
		c = 51
		goto c
	default:
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if L&16 == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if N != 0 {
		goto j
	}
	c = 18
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c
	ay = Fn16118(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ay
	b = 1
	goto a
p:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if D == 4 {
		goto M
	}
	j = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G&j != 0 {
		d = j
		goto g
	}
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	Fn15027(m, 8976964, 465, 8649545)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	k = 0
	Fn13998(m, l0, 80, 786691, k, k)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		b = 0
		goto a
	}
b:
	return 0
M:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	if E == 0 {
		goto N
	}
O:
	i = 14
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = i
	b = 1
	goto a
N:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2260))
	if F != 0 {
		i = 15
		goto P
	}
	goto O
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if O == 0 {
		goto Q
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2280)))
	if P != 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+2260))
	if Q == 0 {
		goto k
	}
	c = 15
	goto c
Q:
	c = 20
	goto c
k:
	c = 14
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 20
	b = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 14
	b = 1
	goto a
J:
	l = 17
	goto K
I:
	b = 2
	goto a
G:
	u = 1
	at = Fn13444(m, l0, u)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at == 0 {
		d = u
		goto g
	}
	av = Fn14037(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 13
	b = 1
	goto a
y:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if as == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 18
	b = 1
	goto a
F:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if ar != 0 {
		goto e
	}
	b = 2
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 20
	b = 1
	goto a
D:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if ao == 1 {
		goto S
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if ap == 2 {
		goto T
	}
	if f != 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+904))
	if aq == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 19
	b = 1
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 18
	b = 1
	goto a
B:
	r = 18
	am = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if am == 1 {
		goto U
	}
	s = r
V:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if an&16 != 0 {
		goto W
	}
	t = s
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = t
	b = 1
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 16
	b = 1
	goto a
x:
	aC = Fn16118(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aC
	al = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if al != 0 {
		goto Y
	}
	q = 16
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = q
	b = 1
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 13
	b = 1
	goto a
H:
	aB = Fn16118(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = aB
	b = 2
	goto a
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if ah&16 != 0 {
		goto aa
	}
ab:
	p = 13
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = p
	b = 1
	goto a
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if ae != 2 {
		goto m
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if af&32 != 0 {
		goto m
	}
	az = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	if az&1048576 == 0 {
		goto ad
	}
	o = 18
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = o
	b = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 13
	b = 1
	goto a
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if ad != 0 {
		goto h
	}
	b = 2
	goto a
m:
	aA = Fn16118(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = aA
	b = 2
	goto a
ad:
	o = 50
	goto ae
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if ai != 7 {
		p = 18
		goto ac
	}
	goto ab
Y:
	q = 14
	goto Z
U:
	s = 17
	goto V
W:
	t = r
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 13
	b = 1
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 50
	b = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 20
	b = 1
	goto a
R:
	b = 0
	goto a
}
func Fn15405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, c, e, f, d, aK, g, h, aL int32
	var i, j, aM, k, l, aN, aO, aP, aQ, aR, aS, aT, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, b, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = W + X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y + Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa + ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ae + af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag + ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai + aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ak + al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = am + an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao + ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aq - ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = as - at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = au - av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aw - ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ay - az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aA - aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aC - aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aE - aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aG - aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aI - aJ
	c = 80
	Fn15398(m, l0+c, l0, l2)
	a = m.M
	e = 40
	f = l0 + e
	Fn15398(m, f, f, l2+e)
	a = m.M
	d = 120
	Fn15398(m, l0+d, l2+d, l1+d)
	a = m.M
	Fn15398(m, l0, l1+c, l2+c)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g - h
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i - j
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k - l
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n - o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p - q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r - s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t - u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v - w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x - y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = v + w
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t + u
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = r + s
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = p + q
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n + o
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k + l
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i + j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g + h
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = z + A
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A - z
	B = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	b = 1
	C = aK << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = B + C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	E = aL << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = D + E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	G = aM << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = F + G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	I = aT << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = H + I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	K = aS << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = J + K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	N = aR << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = L + N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	P = aQ << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = O + P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	R = aP << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = Q + R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	T = aO << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = S + T
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = C - B
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = E - D
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = G - F
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = I - H
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = K - J
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = N - L
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = P - O
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = R - Q
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = T - S
	U = aN << (uint(b) % 32)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = U - V
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = U + V
	return
}
func Fn16338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, w, x, y, k, z, g, A, l, n, B, C, D, E int32
	var F, o, d, e, c, f, h, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, p, q int32
	var au, av, aw, ax, ay, az, r, aA, aB, aC, s, t, aD, aE, aF, aG int32
	var aH, aI, aJ, u, aK, v int32
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn15906(m, 100, 8987268, 81)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	g = Fn15834(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	o = 0
	d = o
	e = o
	c = j
	f = i
	h = i
c:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	switch G {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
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
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	case 16:
		goto z
	case 17:
		goto A
	case 18:
		goto B
	case 19:
		goto C
	default:
	}
b:
	c = c + 8
	goto c
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8987268, 129, 8696548)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 524294, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
e:
	return v
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l - n
	if n < l {
		v = 0
		goto e
	}
	Fn15908(m, 0, 8987268, 73)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16042(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15908(m, b, 8987268, 76)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
j:
	if e != 3 {
		goto d
	}
	if d != 3 {
		goto d
	}
	if 1 < uint32(h) {
		goto d
	}
	if f&-3 == 0 {
		goto D
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p - q
	if p <= q {
		goto E
	}
F:
	Fn15026(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15027(m, 8987268, 268, 8696548)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 6, 193, r, r)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return 0
C:
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	goto b
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	c = c + 8
	goto c
A:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	c = c + 8
	goto c
z:
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	c = c + 8
	goto c
y:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	d = d + 1
	c = c + 8
	goto c
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	c = c + 8
	goto c
w:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	c = c + 8
	goto c
v:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	c = c + 8
	goto c
u:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	c = c + 8
	goto c
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	c = c + 8
	f = f + 1
	goto c
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	c = c + 8
	f = f + 1
	goto c
r:
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	c = c + 8
	h = h + 1
	goto c
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	c = c + 8
	goto c
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T
	c = c + 8
	goto c
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	e = e + 1
	c = c + 8
	goto c
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P
	e = e + 1
	c = c + 8
	goto c
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	e = e + 1
	c = c + 8
	goto c
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	d = d + 1
	c = c + 8
	goto c
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	d = d + 1
	c = c + 8
	goto c
D:
	if l2 == 0 {
		goto f
	}
	aB = Fn16045(m, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s - t
	if s <= t {
		goto G
	}
g:
	Fn15026(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15027(m, 8987268, 274, 8696548)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 6, 786691, u, u)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	return 0
E:
	Fn15908(m, g, 8987268, 73)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16042(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15908(m, b, 8987268, 76)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto F
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	v = b
	goto e
G:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15908(m, aD, 8987268, 73)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn16042(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15908(m, b, 8987268, 76)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn16443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bC, b, bD, bE, c, bF, d, bG, av, s, bH, e, bI, f, bJ int32
	var bK, bL, bM, bN, bO, bP, z, bQ, bR, bS, t, V, bT, bU, bV, A int32
	var bW, aw, p, bX, bY, bZ, b0, b1, b2, b3, b4, W, b5, b6, ax, b7 int32
	var b8, B, b9, ca, cb, C, cc, cd, X, ce, cf, ay, cg, ch, az, ci int32
	var aA, cj, ck, cl, cm, cn, co, cp, aB, u, D, cq, cr, cs, E, g int32
	var ct, cu, cv, cw, cx, cy, cz, aC, cA, cB, aD, cC, aE, v, cD, w int32
	var cE, Y, i, cF, cG, cH, cI, aF, cJ, cK, cL, cM, cN, cO, aG, cP int32
	var cQ, cR, aH, Z, aa, F, cS, cT, cU, G, x, cV, cW, cX, cY, cZ int32
	var aI, c0, c1, aJ, c2, aK, H, c3, ab, c4, c5, c6, ac, I, c7, c8 int32
	var c9, ad, da, db, dc, aL, dd, de, df, aM, q, ae, J, dg, dh, di int32
	var K, L, dj, N, dk, dl, dm, O, dn, do, dp, aN, dq, dr, aO, aP int32
	var aQ, ds, aR, aS, aT, r, aU, P, af, aV, Q, aW, aX, y, ag, aY int32
	var j, k, l, n, o, aZ, a0, a1, a2, a3, a4, ah, ai, aj, ak, al int32
	var am, an, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, R, S, dt, du, dv int32
	var dw, dx, dy, bu, dz, bv, ao, dA, T, bw, U, ap, aq, bx, by, dB int32
	var dC, ar, as, at, bz, dD, dE, au, dF, dG, bA, bB, dH, dI, dJ, dK int32
	h = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn14379(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	Fn14384(m, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c = Fn16511(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if c != 0 {
		goto z
	}
A:
	if c == 0 {
		goto j
	}
	d = Fn16511(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if d != 0 {
		goto B
	}
C:
	if d == 0 {
		goto D
	}
	s = Fn14386(m, b)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	e = Fn14386(m, b)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	f = Fn14386(m, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bK | 4
	bL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bL | 4
	bM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bM | 4
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bO = Fn14411(m, e, bN)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto b
	}
	z = 0
	if l1 == z {
		t = z
		goto k
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bQ <= z {
		t = z
		goto k
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+0)))
	t = bS
k:
	V = 0
	if l1 == V {
		A = V
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bT <= 1 {
		A = V
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	A = bV
l:
	if l1 == 0 {
		goto E
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = bW
F:
	if 0 < aw {
		goto G
	}
H:
	cj = Fn14450(m, e, t, 23346280)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		Q = h
		goto d
	}
	cl = Fn14450(m, f, A, 23346280)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto b
	}
	cn = Fn14480(m, s, e, f, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn == 0 {
		goto b
	}
	if l1 == 0 {
		goto I
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = cp
J:
	if 3 <= aB {
		goto K
	}
L:
	v = Fn14408(m)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	w = Fn14408(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if w == 0 {
		goto M
	}
	i = 0
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cG = Fn14396(m, i, v, cF, e, b)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG == 0 {
		goto m
	}
	if l2 == 0 {
		goto N
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = cI
O:
	cJ = Fn16519(m, l2, v, aF)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cM = Fn14396(m, 0, w, cL, f, b)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if cM == 0 {
		goto n
	}
	if l2 == 0 {
		goto P
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l2)))
	aG = cO
Q:
	cP = Fn16519(m, l2, w, aG)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		goto n
	}
	if l1 == 0 {
		goto R
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = cR
S:
	if aH < 3 {
		goto o
	}
	Z = 2
T:
	aa = Z - 2
	F = 0
	if d == F {
		G = F
		goto e
	}
	if aa < 0 {
		G = F
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if cS <= aa {
		G = F
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+aa<<2)))
	G = cU
e:
	x = Fn14407(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cX = Fn14396(m, 0, x, cW, G, b)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		goto U
	}
	if l2 == 0 {
		goto V
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = cZ
W:
	c0 = Fn16519(m, l2, x, aI)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != 0 {
		goto X
	}
	j = 0
	k = x
	l = i
	n = c
	o = d
c:
	aZ = j
	a0 = k
	a1 = 0
	a2 = l
	a3 = n
	a4 = o
Y:
	ah = aZ
	ai = a0
	aj = a1
	ak = a2
	al = 0
	am = a3
	an = a4
p:
	a5 = ah
	a6 = ai
	a7 = aj
	a8 = 0
	a9 = ak
	ba = al
	bb = am
	bc = an
Z:
	bd = a5
	be = a6
	bf = 0
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
aa:
	bm = bd
	bn = 0
	bo = be
	bp = bf
	bq = bg
	br = bh
	bs = bi
	bt = bj
	R = bk
	S = bl
ab:
	Fn14406(m, bm)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	Fn14406(m, bo)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn14406(m, bs)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	Fn14406(m, bp)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if R != 0 {
		goto ac
	}
ad:
	Fn16527(m, R, 10390)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if S != 0 {
		goto ae
	}
af:
	Fn16527(m, S, 10390)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if b != 0 {
		goto ag
	}
q:
	Fn14383(m, b)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	Fn14404(m, bq)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Fn14404(m, bt)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn14404(m, br)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	return bn
j:
	aY = 0
	j = aY
	k = h
	l = h
	n = aY
	o = h
	goto c
a:
	return 0
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10386
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10386
	goto C
D:
	av = 0
	j = av
	k = h
	l = h
	n = c
	o = av
	goto c
b:
	ag = 0
	j = ag
	k = ag
	l = ag
	n = c
	o = d
	goto c
r:
	y = 0
	bd = y
	be = y
	bf = aX
	bg = y
	bh = y
	bi = h
	bj = y
	bk = c
	bl = d
	goto aa
E:
	aw = -1
	goto F
G:
	p = h
ah:
	switch p {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
	B = 0
	if l1 == B {
		C = B
		goto f
	}
	if p < 0 {
		C = B
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b9 <= p {
		C = B
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+p<<2)))
	C = cb
f:
	cc = Fn14480(m, e, e, C, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		goto b
	}
	X = Fn14410(m, e)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if X == 0 {
		goto b
	}
	if c == 0 {
		goto ak
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = cf
al:
	cg = Fn16519(m, c, X, ay)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		aX = X
		goto r
	}
s:
	az = p + 1
	if l1 == 0 {
		goto am
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = ci
an:
	if az < aA {
		p = az
		goto ah
	}
	goto H
aj:
	b3 = Fn14480(m, e, t, A, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto b
	}
	W = Fn14410(m, e)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	if c == 0 {
		goto ao
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = b6
ap:
	b7 = Fn16519(m, c, W, ax)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 != 0 {
		goto s
	}
	aX = W
	goto r
ai:
	bX = Fn14450(m, f, t, 23346280)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bZ | 4
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b1 = Fn14463(m, e, f, b0, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		goto b
	}
	goto s
ao:
	ax = -1
	goto ap
ak:
	ay = -1
	goto al
am:
	aA = -1
	goto an
d:
	aW = 0
	j = aW
	k = aW
	l = Q
	n = c
	o = d
	goto c
I:
	aB = -1
	goto J
K:
	u = 2
aq:
	D = 0
	if l1 == D {
		E = D
		goto g
	}
	if u < 0 {
		E = D
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cq <= u {
		E = D
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+u<<2)))
	E = cs
g:
	g = Fn14407(m)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cu | 4
	cv = Fn14450(m, g, E, 23346280)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		Q = g
		goto d
	}
	cx = Fn14480(m, s, s, g, b)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		Q = g
		goto d
	}
	if d == 0 {
		goto ar
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = cz
as:
	cA = Fn16519(m, d, g, aC)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		Q = g
		goto d
	}
	aD = u + 1
	if l1 == 0 {
		goto at
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = cC
au:
	if aD < aE {
		u = aD
		goto aq
	}
	goto L
ar:
	aC = -1
	goto as
at:
	aE = -1
	goto au
M:
	Y = 0
	aZ = Y
	a0 = Y
	a1 = v
	a2 = Y
	a3 = c
	a4 = d
	goto Y
m:
	aV = 0
	ah = aV
	ai = aV
	aj = v
	ak = i
	al = w
	am = c
	an = d
	goto p
N:
	aF = -1
	goto O
n:
	af = 0
	ah = af
	ai = af
	aj = af
	ak = i
	al = w
	am = c
	an = d
	goto p
P:
	aG = -1
	goto Q
o:
	H = Fn14407(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	ab = 0
	if l1 == ab {
		ac = ab
		goto t
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c4 <= 1 {
		ac = ab
		goto t
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+4)))
	ac = c6
t:
	I = 0
	if l1 == I {
		ad = I
		goto u
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c7 <= I {
		ad = I
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+0)))
	ad = c9
u:
	da = Fn14463(m, H, ac, ad, b)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		goto v
	}
	if l3 == 0 {
		goto av
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l3)))
	aL = dc
aw:
	dd = Fn16519(m, l3, H, aL)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == 0 {
		goto v
	}
	if l1 == 0 {
		goto ax
	}
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = df
ay:
	if aM < 3 {
		goto az
	}
	q = 2
aA:
	ae = q - 2
	J = 0
	if c == J {
		K = J
		goto h
	}
	if ae < 0 {
		K = J
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	if dg <= ae {
		K = J
		goto h
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh+ae<<2)))
	K = di
h:
	L = Fn14407(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	N = 0
	if l1 == N {
		O = N
		goto i
	}
	if q < 0 {
		O = N
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dk <= q {
		O = N
		goto i
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+q<<2)))
	O = dm
i:
	dn = Fn14463(m, L, K, O, b)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn == 0 {
		goto w
	}
	if l3 == 0 {
		goto aB
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l3)))
	aN = dp
aC:
	dq = Fn16519(m, l3, L, aN)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq == 0 {
		goto w
	}
	aO = 1
	aP = 0
	aQ = q + aO
	if l1 == aP {
		goto aD
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = ds
aE:
	if aQ < aR {
		q = aQ
		goto aA
	}
	aS = aO
	aT = aP
aF:
	r = 0
	bm = r
	bn = aS
	bo = r
	bp = r
	bq = r
	br = r
	bs = aT
	bt = r
	R = c
	S = d
	goto ab
R:
	aH = -1
	goto S
U:
	j = 0
	k = x
	l = i
	n = c
	o = d
	goto c
V:
	aI = -1
	goto W
X:
	aJ = Z + 1
	if l1 == 0 {
		goto aG
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = c2
aH:
	if aK <= aJ {
		goto o
	}
	Z = aJ
	goto T
aG:
	aK = -1
	goto aH
v:
	P = 0
	a5 = P
	a6 = P
	a7 = P
	a8 = H
	a9 = i
	ba = P
	bb = c
	bc = d
	goto Z
av:
	aL = -1
	goto aw
w:
	aU = 0
	j = L
	k = aU
	l = aU
	n = c
	o = d
	goto c
ax:
	aM = -1
	goto ay
az:
	aS = 1
	aT = i
	goto aF
aB:
	aN = -1
	goto aC
aD:
	aR = -1
	goto aE
ac:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 10386
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = 10386
	goto af
ag:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bu != 0 {
		goto aI
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bv = dz - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bv
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	T = *(*int32)(unsafe.Add(a, uint32(dA+bv<<2)))
	if uint32(ao) <= uint32(T) {
		goto x
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = ao - T
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw - U
	ap = 1
	aq = (bw - ap) & 15
	if U&ap == 0 {
		ar = U
		as = aq
		goto y
	}
	bx = 1
	by = U - bx
	if aq != 0 {
		ar = by
		as = aq - bx
		goto y
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dC
	ar = by
	as = 15
y:
	if ao == T+ap {
		goto x
	}
	at = as
	bz = ar
aJ:
	if at == 0 {
		goto aK
	}
	au = at - 1
aL:
	if au != 0 {
		goto aM
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dG
	bA = 15
aN:
	bB = bz - 2
	if bB != 0 {
		at = bA
		bz = bB
		goto aJ
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	goto q
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu - 1
	goto q
aK:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	au = 15
	goto aL
aM:
	bA = au - 1
	goto aN
}
func Fn16579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, aa, b, z, L, c, ab, ac, ad, N, ae, j, k, af, ag, O int32
	var P, ah, Q, ai, A, B, r, aj, ak, al, d, am, an, ao, ap, aq int32
	var ar, C, as, h, at, au, av, aw, s, ax, D, t, ay, az, aA, l int32
	var aB, R, S, n, u, aC, aD, aE, aF, aG, aH, aI, aJ, T, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var E, a2, a3, a4, a5, a6, o, a7, a8, a9, F, ba, bb, bc, bd, i int32
	var G, be, v, bf, bg, bh, w, x, bi, bj, bk, H, bl, bm, bn, I int32
	var bo, J, y, bp, bq, br, p, q, bs, bt, bu, bv, bw, bx, by, U int32
	var bz, bA, bB, K, bC, bD, bE, bF, bG, V, W, bH, X, bI, bJ, Y int32
	var bK, e, f, bL, Z int32
	_, _, _, _, _, _, _ = aF, aN, aR, aV, aX, a2, bk
	g = 0
	aa = m.G0
	b = aa - 448
	m.G0 = b
	if l2 == g {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l1
	if l1 == 1 {
		goto n
	}
	if l1 != 2 {
		goto o
	}
	z = 8623239
	L = b + 236
p:
	*(*int32)(unsafe.Add(a, uint32(L))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = b + 224
	c = Fn14499(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if c == 0 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = Fn16893(m, l2, l4, l5, b+220)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ag == 0 {
		goto c
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = O
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if P == O {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ah
s:
	if Q <= 0 {
		e = g
		f = c
		goto b
	}
	ai = base.B2i32(l1 != 2)
t:
	A = *(*int32)(unsafe.Add(a, uint32(j)+4))
	B = *(*int32)(unsafe.Add(a, uint32(b)+220))
	r = 0
	if A == r {
		d = r
		goto d
	}
	if B < 0 {
		d = r
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if aj <= B {
		d = r
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak+B<<2)))
	d = al
d:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = Fn28022(m, am)
	a = m.M
	ao = Fn14501(m, c, an+17)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto u
	}
	h = 0
	if l1 != 2 {
		n = h
		u = h
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	au = *(*int32)(unsafe.Add(a, uint32(j)+8))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if base.B2i32(av == 1) == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = Fn16522(m, aw, b+204)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if s < 0 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = 0
	if D == t {
		l = t
		goto e
	}
	if s < 0 {
		l = t
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if ay <= s {
		l = t
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az+s<<2)))
	l = aA
e:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = aB
	S = l
x:
	n = R
	u = S
h:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 47
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = Fn14337(m, aD, aC, 8951023, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = Fn12074(m, aH, b+56)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if 0 <= aI {
		goto y
	}
	o = n
z:
	if o <= 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+80))
	a9 = Fn16109(m, a8)
	a = m.M
	if a9 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ba != 0 {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)+8))
	i = bd
B:
	if i != 0 {
		goto C
	}
	x = 0
D:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+80))
	bk = Fn16109(m, bj)
	a = m.M
	if ai == 0 {
		goto E
	}
F:
	if x == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bE
	Fn15013(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	e = 1
	f = c
b:
	Fn14500(m, f)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Z = e
G:
	m.G0 = b + 448
	return Z
m:
	Z = g
	goto G
o:
	Fn15026(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn15027(m, 8979514, 250, 8419563)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Y = 0
	Fn15028(m, 11, 112, Y, Y)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	e = g
	f = g
	goto b
n:
	z = 9357320
	L = b + 264
	goto p
a:
	return 0
q:
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8979514, 255, 8419563)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 11, 524295, N, N)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	e = g
	f = 0
	goto b
c:
	e = 0
	f = c
	goto b
r:
	Q = -1
	goto s
u:
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15027(m, 8979514, 271, 8419563)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 11, 524295, C, C)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = C
	f = c
	goto b
v:
	n = h
	u = h
	goto h
w:
	R = h
	S = h
	goto x
y:
	T = n
H:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = Fn12073(m, aK, b+56)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if 0 <= aL {
		goto I
	}
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	E = T + 1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 47
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = Fn14337(m, a0, aZ, 8951023, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = Fn12074(m, a4, b+56)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if 0 <= a5 {
		T = E
		goto H
	}
	o = E
	goto z
I:
	aN = Fn15030(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if l1 == 1 {
		goto K
	}
	if l1 != 2 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = Fn16583(m, l0, aT, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
j:
	aX = Fn15031(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto J
K:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = Fn16582(m, l0, aP, aQ, l4, l5)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto j
i:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+220))
	V = bG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = V
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if W == 0 {
		goto L
	}
	bH = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bH
M:
	if V < X {
		goto t
	}
	goto c
A:
	bb = Fn16929(m, F, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	i = bb
	goto B
C:
	G = Fn16522(m, i, b+212)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	v = 0
	if i == v {
		w = v
		goto f
	}
	if G < 0 {
		w = v
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if bf <= G {
		w = v
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+G<<2)))
	w = bh
f:
	x = w
	goto D
E:
	H = 0
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if base.B2i32(bm == 1) == 0 {
		e = H
		f = c
		goto b
	}
	if u != 0 {
		K = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = Fn16522(m, bn, b+204)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = 0
	if J == y {
		p = y
		goto g
	}
	if I < 0 {
		p = y
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if bp <= I {
		p = y
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq+I<<2)))
	p = br
g:
	if p != 0 {
		K = p
		goto k
	}
	q = Fn15905(m, 8, 8979514, 397)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if q == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = Fn16524(m, bt, q)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto O
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn16531(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
l:
	goto F
k:
	bC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if o <= bC {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = o
	goto l
N:
	e = H
	f = c
	goto b
O:
	Fn15908(m, q, 8979514, 407)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn15027(m, 8979514, 408, 8419563)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	U = 0
	Fn15028(m, 11, 524303, U, U)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	e = H
	f = c
	goto b
L:
	X = -1
	goto M
}
func Fn17010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, aj, ak, e, b, f, d, al, g, am, an, w, x, ao, y, z int32
	var ap, h, A, B, aq, C, i, D, E, F, G, H, ar, j, as, at int32
	var au, av, aw, I, ax, k, J, ay, K, az, aA, l, aB, L, N, O int32
	var aC, n, aD, P, Q, aE, R, aF, aG, o, aH, S, T, U, aI, p int32
	var aJ, V, W, aK, X, aL, aM, q, aN, Y, Z, aa, aO, r, aP, ab int32
	var ac, aQ, ad, aR, aS, s, aT, ae, af, ag, aU, aV, t, ah, ai, aW int32
	var u, c int32
	var aX, aY int64
	v = 1
	if l1 == 0 {
		c = v
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = aj | ak
	if e&16 != 0 {
		goto F
	}
G:
	if e&8 != 0 {
		c = v
		goto b
	}
	b = e & 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d = e & 2
	if d == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	am = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = am
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aX
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = an
I:
	E = D & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aY
	F = E
J:
	if e&4 != 0 {
		goto K
	}
	H = F
L:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H | ar
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if d == 0 {
		goto M
	}
	av = Fn17011(m, l0, j)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto N
	}
	return 0
b:
	return c
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto G
c:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if z != -1 {
		goto O
	}
P:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h == -1 {
		goto i
	}
	if b != 0 {
		C = h
		goto Q
	}
	B = h
R:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aq != -1 {
		goto i
	}
	C = B
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = C
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i&2 != 0 {
		F = i
		goto J
	}
	D = i
	goto I
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = y
	goto c
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ao != 0 {
		goto c
	}
	y = x
	goto o
S:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if w == 0 {
		goto c
	}
	x = w
	goto p
H:
	if f != 0 {
		goto T
	}
U:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if g == 0 {
		goto c
	}
	if b != 0 {
		y = g
		goto o
	}
	x = g
	goto p
T:
	if b == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	goto U
V:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if al != 0 {
		goto S
	}
	goto W
X:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if A == -1 {
		goto i
	}
	B = A
	goto R
O:
	if b == 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = z
	goto P
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ap != -1 {
		goto X
	}
	goto Z
K:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	H = G
	goto L
d:
	c = 1
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u
	goto d
q:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aW != 0 {
		goto d
	}
	u = ai
	goto j
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if ah == 0 {
		goto d
	}
	ai = ah
	goto q
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if t == 0 {
		goto d
	}
	if b == 0 {
		ai = t
		goto q
	}
	u = t
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if s != 0 {
		goto ab
	}
ac:
	Fn16527(m, s, 10743)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if af != 0 {
		goto ad
	}
s:
	if d == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	u = aV
	goto j
e:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if aR == 0 {
		goto r
	}
	if b != 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aS != 0 {
		goto aa
	}
	goto k
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ad
	goto e
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aQ != 0 {
		goto e
	}
	ad = ac
	goto t
ae:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if ab == 0 {
		goto e
	}
	ac = ab
	goto u
af:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aP
	goto k
v:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if r == 0 {
		goto e
	}
	if b != 0 {
		ad = r
		goto t
	}
	ac = r
	goto u
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if q != 0 {
		goto ag
	}
ah:
	Fn16527(m, q, 10743)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if Z != 0 {
		goto ai
	}
aj:
	if d != 0 {
		goto af
	}
	goto v
f:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if aL == 0 {
		goto v
	}
	if b != 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aM != 0 {
		goto ae
	}
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = X
	goto f
x:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aK != 0 {
		goto f
	}
	X = W
	goto w
ak:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if V == 0 {
		goto f
	}
	W = V
	goto x
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aJ
	goto l
y:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if p == 0 {
		goto f
	}
	if b != 0 {
		X = p
		goto w
	}
	W = p
	goto x
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if o != 0 {
		goto am
	}
an:
	Fn16527(m, o, 10743)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if T != 0 {
		goto ao
	}
ap:
	if d != 0 {
		goto al
	}
	goto y
g:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if aF == 0 {
		goto y
	}
	if b != 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aG != 0 {
		goto ak
	}
	goto m
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = R
	goto g
A:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aE != 0 {
		goto g
	}
	R = Q
	goto z
aq:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if P == 0 {
		goto g
	}
	Q = P
	goto A
ar:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aD
	goto m
B:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if n == 0 {
		goto g
	}
	if b != 0 {
		R = n
		goto z
	}
	Q = n
	goto A
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if l != 0 {
		goto as
	}
at:
	Fn16527(m, l, 10743)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if N != 0 {
		goto au
	}
av:
	if d != 0 {
		goto ar
	}
	goto B
h:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if az == 0 {
		goto B
	}
	if b != 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aA != 0 {
		goto aq
	}
	goto n
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = K
	goto h
D:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ay != 0 {
		goto h
	}
	K = J
	goto C
E:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if k == 0 {
		goto h
	}
	if b != 0 {
		K = k
		goto C
	}
	J = k
	goto D
N:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ax
	goto n
aw:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if I != 0 {
		J = I
		goto D
	}
	goto h
M:
	if j == 0 {
		goto E
	}
	if b == 0 {
		goto ax
	}
ay:
	at = Fn17011(m, l0, j)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto E
	}
	return 0
ax:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if as != 0 {
		goto aw
	}
	goto ay
a:
	return 0
as:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 10742
	goto at
au:
	O = Fn16509(m, N, 10744, 10743)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = O
	if O == 0 {
		c = L
		goto b
	}
	goto av
am:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 10742
	goto an
ao:
	U = Fn16509(m, T, 10744, 10743)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = U
	if U == 0 {
		c = S
		goto b
	}
	goto ap
ag:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = 10742
	goto ah
ai:
	aa = Fn16509(m, Z, 10744, 10743)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aa
	if aa == 0 {
		c = Y
		goto b
	}
	goto aj
ab:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 10742
	goto ac
ad:
	ag = Fn16509(m, af, 10744, 10743)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ag
	if ag == 0 {
		c = ae
		goto b
	}
	goto s
	goto s
}
func Fn17060(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, aV, c, aW, aX, aa, ab, aY, ac, b, aZ, ad, a0, ae, a1, a2 int32
	var af, a3, ag, F, j, G, v, a4, a5, a6, h, a7, i, a8, a9, ba int32
	var bb, bc, bd, H, be, bf, I, ah, g, bg, bh, bi, J, bj, bk, ai int32
	var bl, bm, bn, K, bo, k, L, aj, bp, ak, l, n, bq, al, w, o int32
	var am, br, an, N, x, ao, bs, ap, O, aq, ar, bt, p, P, q, y int32
	var bu, as, bv, at, au, av, aw, Q, ax, bw, ay, R, az, aA, aB, S int32
	var aC, bx, aD, aE, by, bz, bA, bB, aF, aG, bC, aH, bD, bE, T, bF int32
	var z, bG, aI, U, r, A, bH, bI, bJ, B, aJ, V, bK, aK, aL, bL int32
	var aM, W, X, bM, C, bN, aN, aO, s, Y, D, bO, bP, bQ, E, aP int32
	var Z, bR, aQ, bS, aR, t, aS, d, e, f, bT, bU, aT, aU int32
	u = 0
	aV = m.G0
	c = aV - 16
	m.G0 = c
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15908(m, aW, 8986585, 319)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ab == aa {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aY
l:
	if ac == 0 {
		goto m
	}
	b = Fn16511(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if b != 0 {
		goto n
	}
o:
	if b != 0 {
		goto p
	}
	Fn15026(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn15027(m, 8986585, 328, 8644819)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	af = 0
	Fn15028(m, 11, 524303, af, af)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	d = u
	e = u
	f = c
b:
	Fn14193(m, e, 23566812)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if b != 0 {
		goto q
	}
r:
	Fn16527(m, b, 10762)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aT = d
	aU = f
s:
	m.G0 = aU + 16
	return aT
a:
	return 0
k:
	ac = -1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = 1
	aU = c
	goto s
d:
	aS = 0
	d = aS
	e = aS
	f = c
	goto b
h:
	z = 0
	if b == z {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = bG
u:
	if 0 < aI {
		goto v
	}
	W = z
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	X = Fn15905(m, W, 8986585, 369)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
	if X == 0 {
		t = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X
	C = 1
	if b == 0 {
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = bN
y:
	if aN <= 0 {
		t = C
		goto c
	}
	aO = 0
	s = aO
	Y = aO
z:
	D = 0
	if b == D {
		E = D
		goto e
	}
	if s < 0 {
		E = D
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	if bO <= s {
		E = D
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+s<<2)))
	E = bQ
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	aP = -1
	Z = Fn14187(m, c+12, c+4, 23567000, aP, aP)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if Z < 0 {
		t = C
		goto c
	}
	if Z^2147483647 < Y {
		t = C
		goto c
	}
	aQ = s + 1
	if b == 0 {
		goto A
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = bS
B:
	if aQ < aR {
		s = aQ
		Y = Y + Z
		goto z
	}
	t = C
c:
	d = t
	e = 0
	f = c
	goto b
C:
	ag = u
	F = -1
	j = u
D:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 0
	if G == v {
		h = v
		goto f
	}
	if j < 0 {
		h = v
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a4 <= j {
		h = v
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+j<<2)))
	h = a6
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if F != a7 {
		goto E
	}
	I = ag
	ah = F
F:
	g = Fn14198(m, 23566812)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if g == 0 {
		goto G
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = Fn16151(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai == 0 {
		goto H
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if uint32(aj) <= 30 {
		goto I
	}
	ak = 0
J:
	if ak&10582 != 0 {
		goto K
	}
	by = Fn14147(m, k, L)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto i
	}
	d = 0
	e = g
	f = c
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10760
	goto o
p:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ad == 0 {
		goto L
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = a0
M:
	if ae <= 0 {
		goto h
	}
	goto C
L:
	ae = -1
	goto M
N:
	Fn15026(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn15027(m, 8986585, 357, 8644819)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	T = 0
	Fn15028(m, 11, 524303, T, T)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	d = T
	e = g
	f = c
	goto b
E:
	i = Fn16511(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if i != 0 {
		goto O
	}
P:
	if i == 0 {
		goto d
	}
	a9 = Fn16524(m, b, i)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto Q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	I = i
	ah = bf
	goto F
O:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 10759
	goto P
Q:
	Fn16515(m, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn15027(m, 8986585, 339, 8644819)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 11, 524303, H, H)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	d = 0
	e = H
	f = c
	goto b
G:
	Fn15026(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn15027(m, 8986585, 346, 8644819)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 11, 524301, J, J)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	d = 0
	e = J
	f = c
	goto b
H:
	Fn15026(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn15027(m, 8986585, 351, 8644819)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 11, 524296, K, K)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	d = K
	e = g
	f = c
	goto b
i:
	bA = Fn16524(m, I, g)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != 0 {
		goto R
	}
	goto N
I:
	bp = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[78])))
	ak = bp
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 12
	l = k + 8
	n = Fn14128(m, l, L)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	if n == -1 {
		goto S
	}
	if n <= 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	w = al
	o = n
T:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if uint32(am) <= 127 {
		goto U
	}
	an = 0
V:
	if an != 0 {
		goto W
	}
	x = 0
X:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(n+al-1+x))))
	if uint32(ao) <= 127 {
		goto Y
	}
	ap = 0
Z:
	if ap == 0 {
		goto aa
	}
	O = 1
	aq = x - O
	if O < o+aq+O {
		x = aq
		goto X
	}
j:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = ar
	aE = ar
ab:
	*(*int32)(unsafe.Add(a, uint32(k))) = aE - aD
	goto i
S:
	d = 0
	e = g
	f = c
	goto b
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(l)))
	p = w
	P = 0
	q = bt
ac:
	y = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if y < 0 {
		goto ad
	}
	if uint32(y) <= 127 {
		goto ae
	}
	as = 0
af:
	if as != 0 {
		goto ag
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32(R-65) < 26 {
		goto ah
	}
	az = R
ai:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(az)
aj:
	aA = 1
	aB = p + aA
	S = P + aA
ak:
	aC = q + 1
	if S < o+x {
		p = aB
		P = S
		q = aC
		goto ac
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	aD = bx
	aE = aC
	goto ab
U:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(am<<1)+uint32(_consts[79]))))
	an = base.B2i32(8&br != 0)
	goto V
W:
	N = 1
	if N < o {
		w = w + N
		o = o - N
		goto T
	}
	goto j
Y:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ao<<1)+uint32(_consts[79]))))
	ap = base.B2i32(8&bs != 0)
	goto Z
ad:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(y)
	goto aj
ae:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[79]))))
	as = base.B2i32(8&bu != 0)
	goto af
ag:
	bv = 32
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bv)
	at = p
	au = P
al:
	av = 1
	aw = au + av
	Q = at + av
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if uint32(ax) <= 127 {
		goto am
	}
	ay = 0
an:
	if ay != 0 {
		at = Q
		au = aw
		goto al
	}
	aB = Q
	S = aw
	goto ak
am:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[79]))))
	ay = base.B2i32(8&bw != 0)
	goto an
ah:
	az = R ^ 32
	goto ai
R:
	aF = j + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aG == 0 {
		goto ao
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bC
ap:
	if aH <= aF {
		goto h
	}
	ag = I
	F = ah
	j = aF
	goto D
ao:
	aH = -1
	goto ap
t:
	aI = -1
	goto u
v:
	U = z
	r = 0
aq:
	A = 0
	if b == A {
		B = A
		goto g
	}
	if r < 0 {
		B = A
		goto g
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	if bH <= r {
		B = A
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+r<<2)))
	B = bJ
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	aJ = -1
	V = Fn14187(m, c+8, 0, 23567000, aJ, aJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if V < 0 {
		goto d
	}
	if V^2147483647 < U {
		goto d
	}
	aK = U + V
	aL = r + 1
	if b == 0 {
		goto ar
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = bL
as:
	if aL < aM {
		U = aK
		r = aL
		goto aq
	}
	W = aK
	goto w
ar:
	aM = -1
	goto as
x:
	aN = -1
	goto y
A:
	aR = -1
	goto B
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10760
	goto r
}
func Fn17754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, a4, n, an, ao, e, o, p, j, q, s, r, t, u, v, a5 int32
	var a6, a7, a8, a9, ap, ba, aq, C, bb, bc, bd, w, x, y, c, z int32
	var d, f, k, ar, as, at, be, bf, au, bg, av, bh, bi, P, aw, bj int32
	var B, bk, bl, D, bm, bn, ax, bo, ay, bp, bq, Q, br, az, A, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, R, g, E, S, bD, T int32
	var bE, aA, aB, bF, aC, F, U, bG, V, bH, aD, aE, bI, aF, G, W int32
	var bJ, X, bK, aG, aH, bL, aI, H, Y, bM, Z, bN, aJ, aK, bO, aL int32
	var I, aa, bP, ab, bQ, aM, aN, bR, aO, J, ac, bS, ad, bT, aP, aQ int32
	var bU, aR, K, ae, bV, af, bW, aS, aT, bX, aU, L, ag, bY, ah, bZ int32
	var aV, aW, b0, aX, N, ai, b1, aj, b2, aY, aZ, b3, a0, O, ak, b4 int32
	var al, b5, a1, a2, b6, a3, h, i, am, b7, b8, b9, ca, cb, b int32
	l = 0
	a4 = m.G0
	n = a4 - 32
	m.G0 = n
	if l0 == l {
		goto e
	}
	an = 1
	if l1 == 0 {
		b = an
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao == 0 {
		b = an
		goto b
	}
	e = l1
	o = l
	p = 0
	j = ao
	q = l
	s = l
	r = l
	t = l
	u = l
	v = l
k:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch a5 - 99 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		w = o
		x = p
		y = q
		c = s
		z = r
		d = t
		f = u
		k = v
	case 13:
		goto n
	}
d:
	ar = e + 20
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		e = ar
		o = w
		p = x
		j = as
		q = y
		s = c
		r = z
		t = d
		u = f
		v = k
		goto k
	}
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = l0 + 16
	at = l0 + 272
	be = Fn15993(m, k, n+28, 255, at)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto i
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	b = au
b:
	m.G0 = n + 32
	return b
e:
	b = 0
	goto b
f:
	Fn15026(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15027(m, 8965095, C, 8611411)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = j
	Fn15028(m, 57, 252, 8909657, n+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto e
o:
	if r == 0 {
		w = o
		x = p
		y = q
		c = e
		z = e
		d = t
		f = u
		k = v
		goto d
	}
	C = 152
	goto f
g:
	w = o
	x = p
	y = q
	c = s
	z = r
	d = t
	f = u
	k = v
	goto d
n:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch a8 - 114 {
	case 0:
		goto p
	default:
		w = o
		x = p
		y = q
		c = s
		z = r
		d = t
		f = u
		k = v
		goto d
	case 3:
		goto q
	}
m:
	a7 = Fn28015(m, 8445725, j+1)
	a = m.M
	if a7 != 0 {
		goto g
	}
	if o == 0 {
		w = e
		x = p
		y = q
		c = s
		z = r
		d = e
		f = u
		k = v
		goto d
	}
	C = 126
	goto f
l:
	a6 = Fn28015(m, 8755867, j+1)
	a = m.M
	if a6 != 0 {
		goto g
	}
	if p == 0 {
		w = o
		x = e
		y = q
		c = s
		z = r
		d = t
		f = u
		k = e
		goto d
	}
	C = 115
	goto f
q:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ap != 98 {
		goto r
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	aq = 0 - ba
s:
	if aq == 0 {
		goto o
	}
	goto g
p:
	a9 = Fn28015(m, 8549722, j+2)
	a = m.M
	if a9 != 0 {
		goto g
	}
	if q == 0 {
		w = o
		x = p
		y = e
		c = s
		z = r
		d = t
		f = e
		k = v
		goto d
	}
	C = 141
	goto f
r:
	aq = 98 - ap
	goto s
a:
	return 0
i:
	if f == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bg != 4 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, bh, 8975264, 149)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	if av == P {
		goto j
	}
	aw = Fn15919(m, av, 8975264, 152)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aw
	if aw == 0 {
		b = P
		goto b
	}
j:
	if c != 0 {
		goto t
	}
u:
	if d == 0 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bC != 4 {
		b = 0
		goto b
	}
	R = 64
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = g
	S = 9173049
w:
	bD = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	T = Fn15868(m, bD)
	a = m.M
	bE = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	aA = Fn15868(m, bE)
	a = m.M
	if T != aA {
		aC = aA
		goto x
	}
	aB = 1
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bF != 0 {
		E = E + aB
		S = S + aB
		goto w
	}
	aC = T
x:
	if T-aC == 0 {
		h = R
		i = 23761969
		goto c
	}
	F = g
	U = 9164478
y:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	V = Fn15868(m, bG)
	a = m.M
	bH = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aD = Fn15868(m, bH)
	a = m.M
	if V != aD {
		aF = aD
		goto z
	}
	aE = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bI != 0 {
		F = F + aE
		U = U + aE
		goto y
	}
	aF = V
z:
	if V-aF == 0 {
		goto A
	}
	G = g
	W = 9183080
B:
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	X = Fn15868(m, bJ)
	a = m.M
	bK = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	aG = Fn15868(m, bK)
	a = m.M
	if X != aG {
		aI = aG
		goto C
	}
	aH = 1
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bL != 0 {
		G = G + aH
		W = W + aH
		goto B
	}
	aI = X
C:
	if X-aI == 0 {
		goto D
	}
	H = g
	Y = 9173081
E:
	bM = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	Z = Fn15868(m, bM)
	a = m.M
	bN = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	aJ = Fn15868(m, bN)
	a = m.M
	if Z != aJ {
		aL = aJ
		goto F
	}
	aK = 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bO != 0 {
		H = H + aK
		Y = Y + aK
		goto E
	}
	aL = Z
F:
	if Z-aL == 0 {
		goto G
	}
	I = g
	aa = 9181801
H:
	bP = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	ab = Fn15868(m, bP)
	a = m.M
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	aM = Fn15868(m, bQ)
	a = m.M
	if ab != aM {
		aO = aM
		goto I
	}
	aN = 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bR != 0 {
		I = I + aN
		aa = aa + aN
		goto H
	}
	aO = ab
I:
	if ab-aO == 0 {
		goto J
	}
	J = g
	ac = 9194776
K:
	bS = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ad = Fn15868(m, bS)
	a = m.M
	bT = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	aP = Fn15868(m, bT)
	a = m.M
	if ad != aP {
		aR = aP
		goto L
	}
	aQ = 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bU != 0 {
		J = J + aQ
		ac = ac + aQ
		goto K
	}
	aR = ad
L:
	if ad-aR == 0 {
		h = R
		i = 23761892
		goto c
	}
	K = g
	ae = 9183225
M:
	bV = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	af = Fn15868(m, bV)
	a = m.M
	bW = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	aS = Fn15868(m, bW)
	a = m.M
	if af != aS {
		aU = aS
		goto N
	}
	aT = 1
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bX != 0 {
		K = K + aT
		ae = ae + aT
		goto M
	}
	aU = af
N:
	if af-aU == 0 {
		goto O
	}
	L = g
	ag = 9173226
P:
	bY = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ah = Fn15868(m, bY)
	a = m.M
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	aV = Fn15868(m, bZ)
	a = m.M
	if ah != aV {
		aX = aV
		goto Q
	}
	aW = 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if b0 != 0 {
		L = L + aW
		ag = ag + aW
		goto P
	}
	aX = ah
Q:
	if ah-aX == 0 {
		goto R
	}
	N = g
	ai = 9181946
S:
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aj = Fn15868(m, b1)
	a = m.M
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	aY = Fn15868(m, b2)
	a = m.M
	if aj != aY {
		a0 = aY
		goto T
	}
	aZ = 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if b3 != 0 {
		N = N + aZ
		ai = ai + aZ
		goto S
	}
	a0 = aj
T:
	if aj-a0 == 0 {
		goto U
	}
	O = g
	ak = 9194921
V:
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	al = Fn15868(m, b4)
	a = m.M
	b5 = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	a1 = Fn15868(m, b5)
	a = m.M
	if al != a1 {
		a3 = a1
		goto W
	}
	a2 = 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if b6 != 0 {
		O = O + a2
		ak = ak + a2
		goto V
	}
	a3 = al
W:
	if al-a3 != 0 {
		am = 0
		goto X
	}
	h = R
	i = 23761947
c:
	*(*int32)(unsafe.Add(a, uint32(l0+348))) = 11
	*(*int32)(unsafe.Add(a, uint32(l0+344))) = i
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = h
	am = 1
X:
	if am != 0 {
		goto Y
	}
	Fn15026(m)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn15027(m, 8975264, 232, 8529349)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	Fn15028(m, 57, 122, 8900879, n)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto e
t:
	B = 0
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bk != 5 {
		b = B
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D == 1312 {
		goto h
	}
	if D == 1952 {
		goto h
	}
	if D == 2592 {
		goto h
	}
	Fn15026(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn15027(m, 8975264, 175, 8407547)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ax = 0
	Fn15028(m, 57, 105, ax, ax)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	b = B
	goto b
h:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ay == 0 {
		goto Z
	}
	az = ay
aa:
	A = Fn15082(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if A == 0 {
		b = B
		goto b
	}
	bt = Fn15089(m, A, az)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto ab
	}
ac:
	Fn15083(m, A)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	b = B
	goto b
Z:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = Fn15101(m, bp, 9169352, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
	if Q == 0 {
		b = B
		goto b
	}
	az = Q
	goto aa
ad:
	by = Fn15093(m, A, l0+276, 64)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn15083(m, A)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if by == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = bB
	goto u
ab:
	bv = Fn15090(m, A, bl, D)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		goto ad
	}
	goto ac
v:
	b = 1
	goto b
A:
	h = 32
	i = 23761958
	goto c
D:
	h = 28
	i = 23761903
	goto c
G:
	h = 32
	i = 23761870
	goto c
J:
	h = 48
	i = 23761881
	goto c
O:
	h = 28
	i = 23761914
	goto c
R:
	h = 32
	i = 23761925
	goto c
U:
	h = 48
	i = 23761936
	goto c
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = b7
	b = am
	goto b
}
func Fn18434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, Y, w, Z, d, x, y, e, aa, z, ab, ac, ad, ae, af, ag int32
	var ah, ai, A, h, aj, ak, k, al, i, p, t, am, B, an, C, c int32
	var D, E, ao, F, ap, aq, ar, as, at, q, b, au, av, G, H, aw int32
	var u, I, j, ax, J, K, L, N, ay, az, f, O, aA, aB, aC, aD int32
	var l, aE, P, Q, v, R, aF, S, r, aG, aH, aI, aJ, T, aK, n int32
	var aL, aM, aN, aO, aP, aQ, aR, U, aS, V, W, aT, aU, aV, aW, aX int32
	var g, aY, X, aZ, o int32
	var a0, a1, a2, a3 int64
	s = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	Z = m.G0
	d = Z - 96
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = aa - 1457
	if 2 < uint32(z) {
		o = s
		goto c
	}
	if y == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[80])))
	if w == 0 {
		goto j
	}
	A = w
	h = x
k:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(af)+4))
	k = Fn18538(m, aj, ak, 8436732, A)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if k == 0 {
		o = s
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == 0 {
		goto f
	}
	if h != 0 {
		goto f
	}
	p = i
	t = k + 8
l:
	am = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if am != 0 {
		goto m
	}
	c = p
	D = p + 24
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if E != 0 {
		goto o
	}
p:
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if F == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if F == ap {
		goto g
	}
d:
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15027(m, 8979164, 333, 8405387)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = as
	Fn15028(m, 57, 245, 8509446, d+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = 0
b:
	Fn15908(m, k, 8979164, 407)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	X = g
q:
	Fn15908(m, X, 8979164, 409)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	o = 0
c:
	m.G0 = d + 96
	return o
i:
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8979164, 306, 8405387)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	Fn15028(m, 57, 221, 8840264, d)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		o = s
		goto c
	}
a:
	return 0
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	ah = Fn19892(m, Y, 8509214, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = ah
	h = ag << 30 >> 31 & x
	goto k
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l1 == 0 {
		goto r
	}
	b = Fn15905(m, q, 8979164, 345)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if b == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch av {
	case 0:
		goto t
	default:
	case 2:
		goto u
	case 4:
		j = b
		goto e
	}
	Fn15026(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn15027(m, 8979164, 358, 8405387)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aW
	Fn15028(m, 57, 786691, 8408521, d+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	g = b
	goto b
f:
	if i == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)+24))
	C = 32
	if an|C != C {
		goto d
	}
	c = i
	D = i + 24
	goto n
m:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B != 0 {
		p = B
		t = t + 8
		goto l
	}
	goto d
o:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if E != ao {
		goto d
	}
	goto p
h:
	Fn15908(m, k, 8979164, 407)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if q == 0 {
		X = W
		goto q
	}
	o = q
	goto c
r:
	W = 0
	goto h
s:
	g = 0
	goto b
e:
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if ax != 0 {
		goto v
	}
	l = j
w:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aE != 0 {
		goto x
	}
	n = l
y:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aL != 0 {
		goto z
	}
	V = n
A:
	if V != b+q {
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	W = b
	goto h
t:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = 8
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((u^base.I32_rotr(u, int32(16)))&-16711936)>>(uint(I)%32)) ^ base.I32_rotr(u, I)
	j = b + 4
	goto e
u:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	H = 8
	aw = G<<(uint(H)%32) | int32(uint32(G)>>(uint(H)%32))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aw)
	j = b + 2
	goto e
v:
	J = j + 2
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if J != b+K {
		goto B
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	N = 8
	ay = L<<(uint(N)%32) | int32(uint32(L)>>(uint(N)%32))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = J
	O = az
C:
	if b+O != f {
		goto D
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f))) = a3
	l = f + 32
	goto w
B:
	f = j
	O = K
	goto C
D:
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8979164, 371, 8405387)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aC
	Fn15028(m, 57, 786691, 8408521, d+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = b
	goto b
x:
	P = l + 4
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if P != b+Q {
		goto E
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	R = 8
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(uint32((v^base.I32_rotr(v, int32(16)))&-16711936)>>(uint(R)%32)) ^ base.I32_rotr(v, R)
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	S = aF
	r = P
F:
	if b+S != r {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if T != 0 {
		goto H
	}
I:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+48))
	n = r + aK
	goto y
E:
	S = Q
	r = l
	goto F
G:
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15027(m, 8979164, 382, 8405387)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aI
	Fn15028(m, 57, 786691, 8408521, d - -64)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = b
	goto b
H:
	base.MemoryCopy(m, r, y, T)
	goto I
z:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if b+aM != n {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	U = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if U != 0 {
		goto K
	}
L:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+52))
	V = n + aS
	goto A
J:
	Fn15026(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15027(m, 8979164, 393, 8405387)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aP
	Fn15028(m, 57, 786691, 8408521, d+48)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = b
	goto b
K:
	base.MemoryCopy(m, n, aR, U)
	goto L
}
func Fn18483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, ap, b, J, aq, ar, K, as, d, at, au, L, av, aw, ax, ay int32
	var N, az, O, aA, P, aB, Q, n, e, o, aC, aD, aE, u, aF, aG int32
	var R, aH, S, aI, aJ, aK, aL, aM, aN, T, aO, aP, U, V, aQ, aR int32
	var aS, aT, v, p, aU, aV, aW, aX, W, h, aY, q, aZ, a0, c, a1 int32
	var a2, a3, a4, X, g, w, a5, Y, Z, a6, a7, a8, a9, aa, ba, ab int32
	var bb, x, bc, bd, be, bf, bg, r, bh, bi, bj, bk, bl, bm, bn, ac int32
	var l, y, bo, bp, bq, br, ad, bs, bt, bu, bv, bw, bx, ae, af, ag int32
	var z, A, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, f, ah int32
	var bK, ai, B, bL, s, aj, t, C, D, ak, al, bM, bN, E, F, G int32
	var am, bO, bP, H, bQ, bR, an, ao, bS, i, j, bT, bU, bV, bW, I int32
	k = 0
	ap = m.G0
	b = ap - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if l1 != 0 {
		goto o
	}
	J = k
p:
	if J == 0 {
		goto q
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto r
	}
	if l2&1 == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aw == 0 {
		goto t
	}
	O = Fn14848(m, l1, b+88)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if O != 0 {
		n = k
		e = O
		o = 8411311
		goto e
	}
	i = k
	j = 0
d:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn15910(m, bT, j, 8976417, 380)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn15908(m, bV, 8976417, 381)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	I = i
h:
	m.G0 = b + 96
	return I
o:
	J = l0
	goto p
q:
	Fn15026(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15027(m, 8976417, 324, 8435686)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 57, 786690, K, K)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		I = k
		goto h
	}
a:
	return 0
r:
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8976417, 329, 8435686)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 57, 158, L, L)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = k
	goto h
e:
	if l2&3 == 0 {
		S = k
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aC == 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = Fn14844(m, l1, aG, b+84)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if R != 0 {
		S = R
		goto i
	}
	i = 0
	j = e
	goto d
v:
	P = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = base.B2i32(P == 1172)
	if P == 1172 {
		goto w
	}
	Q = 8517635
x:
	n = aB
	e = k
	o = Q
	goto e
s:
	if l2&2 != 0 {
		n = k
		e = k
		o = 8411326
		goto e
	}
	if l2&4 != 0 {
		goto v
	}
	n = 1
	e = k
	o = 0
	goto e
t:
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8976417, 345, 8435686)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 57, 221, N, N)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	i = k
	j = k
	goto d
w:
	Q = 0
	goto x
i:
	if n != 0 {
		goto j
	}
	aI = Fn14868(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn14862(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aM = Fn14335(m, l0, 9345522, b - -64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if 0 < aM {
		goto j
	}
	i = 0
	j = e
	goto d
u:
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8976417, 356, 8435686)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 57, 220, u, u)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = u
	j = e
	goto d
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto y
	}
	aO = Fn15200(m, l0, 9158318, T, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		i = 0
		j = e
		goto d
	}
y:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U != 0 {
		goto z
	}
	if l2&4 == 0 {
		i = 0
		j = e
		goto d
	}
A:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aT&1 != 0 {
		goto B
	}
	c = Fn14379(m, aS)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if c == 0 {
		goto C
	}
	Fn14384(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == 0 {
		goto D
	}
	g = 0
	w = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if w != 0 {
		goto E
	}
	Y = g
F:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a6 = Fn16136(m, a4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	a8 = Fn14335(m, l0, 9314178, b+16)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 <= 0 {
		f = g
		goto b
	}
	aa = Fn14386(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ab = Fn14386(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	x = Fn14386(m, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if x == 0 {
		f = g
		goto b
	}
	bd = Fn14867(m, d, aa, ab, x, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		f = g
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if bg != 407 {
		goto G
	}
	r = 0
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if bi != 407 {
		l = r
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bj == 0 {
		l = r
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if bk == 0 {
		l = r
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if bl == 0 {
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if bm == 0 {
		l = r
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if bn != 0 {
		goto I
	}
	ac = 683
J:
	l = ac
f:
	y = l
K:
	if y == 0 {
		f = g
		goto b
	}
	bo = Fn16136(m, y)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bq = Fn14335(m, l0, 9314162, b)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq <= 0 {
		f = g
		goto b
	}
	ad = 9158968
L:
	bs = Fn15199(m, l0, ad, aa)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		f = g
		goto b
	}
	bu = Fn15199(m, l0, 9299998, ab)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		f = g
		goto b
	}
	bw = Fn15199(m, l0, 9299992, x)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		f = g
		goto b
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ag == ae {
		f = g
		goto b
	}
	switch af - 2 {
	case 0:
		z = 9159749
		goto g
	default:
		f = g
	case 2:
		goto M
	case 4:
		goto N
	}
b:
	if c != 0 {
		goto O
	}
k:
	Fn14383(m, c)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	i = f
	j = e
	goto d
z:
	V = 0
	aQ = Fn15200(m, l0, 9159475, U, S)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if l2&4 == 0 {
		i = V
		j = e
		goto d
	}
	if aQ == 0 {
		i = V
		j = e
		goto d
	}
	goto A
B:
	v = 0
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if p == v {
		i = v
		j = e
		goto d
	}
	aU = Fn16136(m, p)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 9122068
	aW = Fn14335(m, l0, 9313836, b+48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW <= 0 {
		i = v
		j = e
		goto d
	}
	W = 0
	switch p - 713 {
	case 0:
		goto P
	case 1, 4, 5, 6, 7, 9, 11, 12, 15:
		q = W
		goto l
	case 2:
		goto Q
	case 3:
		goto R
	case 8:
		goto S
	case 10:
		h = 23376224
		goto c
	case 13:
		goto T
	case 14:
		goto U
	case 16:
		goto V
	case 17:
		goto W
	case 18:
		goto X
	case 19:
		goto Y
	case 20:
		goto Z
	case 21:
		goto aa
	default:
	}
	switch p - 409 {
	case 0:
		goto ab
	default:
		q = W
	case 6:
		goto ac
	}
l:
	if q == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9102961
	aZ = Fn14335(m, l0, 9313836, b+32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	i = base.B2i32(0 < aZ)
	j = e
	goto d
c:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	q = aY
	goto l
R:
	h = 23376336
	goto c
Q:
	h = 23376328
	goto c
ac:
	h = 23376320
	goto c
P:
	h = 23376312
	goto c
ab:
	h = 23376304
	goto c
Z:
	h = 23376296
	goto c
X:
	h = 23376288
	goto c
V:
	h = 23376280
	goto c
T:
	h = 23376272
	goto c
S:
	h = 23376264
	goto c
aa:
	h = 23376256
	goto c
Y:
	h = 23376248
	goto c
W:
	h = 23376240
	goto c
U:
	h = 23376232
	goto c
ad:
	i = 1
	j = e
	goto d
C:
	i = 0
	j = e
	goto d
D:
	f = 0
	goto b
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	Y = a5
	goto F
G:
	ad = 9159304
	goto L
H:
	y = 682
	goto K
I:
	ac = 0
	goto J
g:
	A = Fn14893(m, d, ag, af, b+92, c)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if A == 0 {
		f = g
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bA = Fn15200(m, l0, z, bz, A)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15910(m, bC, A, 8976417, 246)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bA == 0 {
		f = g
		goto b
	}
	bE = Fn15199(m, l0, 9297584, X)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		f = g
		goto b
	}
	if Z != 0 {
		goto ae
	}
af:
	if w != 0 {
		goto ag
	}
ah:
	f = 1
	goto b
N:
	z = 9159703
	goto g
M:
	z = 9159723
	goto g
ae:
	bG = Fn15199(m, l0, 9297422, Z)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		f = g
		goto b
	}
	goto af
ag:
	bI = Fn15200(m, l0, 9159395, w, Y)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		f = g
		goto b
	}
	goto ah
O:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ah != 0 {
		goto ai
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ai = bK - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ai
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = *(*int32)(unsafe.Add(a, uint32(bL+ai<<2)))
	if uint32(B) <= uint32(s) {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = B - s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj - t
	C = 1
	D = (aj - C) & 15
	if t&C == 0 {
		E = t
		F = D
		goto n
	}
	ak = 1
	al = t - ak
	if D != 0 {
		E = al
		F = D - ak
		goto n
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bN
	E = al
	F = 15
n:
	if B == s+C {
		goto m
	}
	G = F
	am = E
aj:
	if G == 0 {
		goto ak
	}
	H = G - 1
al:
	if H != 0 {
		goto am
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR
	an = 15
an:
	ao = am - 2
	if ao != 0 {
		G = an
		am = ao
		goto aj
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	goto k
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah - 1
	goto k
ak:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bP
	H = 15
	goto al
am:
	an = H - 1
	goto an
}
func Fn18713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, F, b, s, t, u, h, c, d, G, H, I, J, K, L, N int32
	var O, P, Q, v, R, S, T, U, V, W, X, Y, Z, w, x, y int32
	var aa, k, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var z, A, ap, l, aq, ar, as, at, au, av, aw, ax, ay, e, B, C int32
	var az, aA, aB, n, o, p, q, j, D, aC, r, aD, aE, E, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, g int32
	var i int64
	f = 0
	F = m.G0
	b = F - 176
	m.G0 = b
	if l0 == f {
		g = f
		goto c
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	s = 0
	if l1 == s {
		n = f
		o = f
		p = s
		goto d
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == t {
		n = f
		o = f
		p = t
		goto d
	}
	h = l1
	c = u
	d = f
j:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch G - 100 {
	case 0:
		goto k
	default:
		e = d
	case 5:
		goto l
	case 7:
		goto m
	case 9:
		goto n
	case 12:
		goto o
	case 15:
		goto p
	}
b:
	B = h + 20
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C != 0 {
		h = B
		c = C
		d = e
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n = az
	o = aA
	p = aB
d:
	q = l0 + 4
	j = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == j {
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	r = aC
r:
	aD = Fn17144(m, q, p, j, o, n, j, j, r)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		g = f
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if E == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(E)))
	aG = Fn15561(m, aF, 9164412)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto s
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 1
e:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aN = Fn16005(m, aM, l0+32, l0+36)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		g = f
		goto c
	}
	aP = Fn18716(m, l0, b+128, r)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	g = aP
c:
	m.G0 = b + 176
	return g
g:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	e = d
	goto b
p:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch ao - 97 {
	case 0:
		goto t
	default:
		e = d
		goto b
	case 4:
		goto u
	}
o:
	aj = Fn28015(m, 8549721, c+1)
	a = m.M
	if aj != 0 {
		e = d
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	e = d
	goto b
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if Y != 97 {
		e = d
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if Z != 99 {
		e = d
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if w != 0 {
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if af != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	e = d
	goto b
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if R != 101 {
		e = d
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if S != 121 {
		e = d
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if T != 0 {
		e = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if U == 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8967904, 107, 8612389)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	Fn15028(m, 57, 252, 8909657, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = f
	goto c
l:
	N = Fn28015(m, 8640225, c+1)
	a = m.M
	if N != 0 {
		e = d
		goto b
	}
	if 5 <= d {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+152+d<<2))) = h
	v = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = v
	e = v
	goto b
k:
	H = Fn28015(m, 8445725, c+1)
	a = m.M
	if H != 0 {
		e = d
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if I == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
		e = d
		goto b
	}
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8967904, 62, 8612389)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		g = f
		goto c
	}
a:
	return 0
y:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8967904, 73, 8612389)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn15028(m, 57, 126, 8546604, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = f
	goto c
w:
	if w != 108 {
		e = d
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x != 101 {
		goto z
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if y != 110 {
		goto A
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	k = aa
h:
	if k != 0 {
		e = d
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ab != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	e = d
	goto b
z:
	k = 101 - x
	goto h
A:
	k = 110 - y
	goto h
B:
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8967904, 132, 8612389)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn15028(m, 57, 252, 8909657, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = f
	goto c
x:
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8967904, 141, 8612389)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Fn15028(m, 57, 252, 8909657, b - -64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = f
	goto c
v:
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8967904, 154, 8612389)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn15028(m, 57, 252, 8909657, b+80)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = f
	goto c
u:
	au = Fn28015(m, 8483720, c+2)
	a = m.M
	if au != 0 {
		e = d
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if av == 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8967904, 180, 8612389)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	Fn15028(m, 57, 252, 8909657, b+112)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = f
	goto c
t:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if z != 108 {
		goto C
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if A != 116 {
		goto D
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	l = ap
i:
	if l != 0 {
		e = d
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aq != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	e = d
	goto b
C:
	l = 108 - z
	goto i
D:
	l = 116 - A
	goto i
E:
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn15027(m, 8967904, 169, 8612389)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	Fn15028(m, 57, 252, 8909657, b+96)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = f
	goto c
q:
	r = 0
	goto r
s:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = Fn15561(m, aJ, 9169402)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto e
	}
	goto f
	goto f
}
func Fn19455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, a7, u, v, a8, a9, L, ba, C, bb, bc, N, bd, w, O, be int32
	var bf, bg, bh, bi, P, bj, bk, Q, bl, bm, bn, R, bo, D, x, E int32
	var y, S, F, T, U, V, G, n, bp, b, l, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, W, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, e, X, Y, bM, bN, H, s, Z, bO, aa, ab, bP, ac, ad int32
	var f, bQ, g, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, d int32
	var aq, bR, bS, I, t, J, bT, ar, bU, as, at, h, bV, i, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, c, j, aG, cd, aH int32
	var ce, cf, z, A, B, cg, ch, ci, cj, ck, aI, cl, cm, cn, o, co int32
	var aJ, cp, cq, K, cr, p int32
	var q, aK, cs, aL, ct, aM, aN, aO, aP, cu, aQ, cv, aR, aS, aT, cw int64
	var cx, aU, cy, cz, k, aV, cA, cB, aW, cC, cD, aX, cE, cF, aY, cG int64
	var cH, aZ, cI, cJ, a0, cK, cL, a1, cM, cN, a2, cO, cP, a3, cQ, cR int64
	var a4, cS, cT, a5, cU, cV, a6, cW, cX, cY, cZ, c0, c1, c2 int64
	r = 0
	a7 = m.G0
	u = a7 + -64
	m.G0 = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == r {
		goto f
	}
	if uint32(l3) <= 113 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(v)+68))
	if C == 0 {
		goto h
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	O = w & 2
	if w&8 != 0 {
		goto i
	}
	if O == 0 {
		D = w
		x = l4
		E = C
		y = l5
		goto d
	}
	Fn15026(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn15027(m, 8984867, 582, 8677468)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	R = 0
	Fn15028(m, 57, 243, R, R)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	p = r
b:
	m.G0 = u - -64
	return p
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 114
	p = 1
	goto b
g:
	Fn15026(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15027(m, 8984867, 543, 8677468)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 57, 106, L, L)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		p = r
		goto b
	}
a:
	return 0
h:
	Fn15026(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15027(m, 8984867, 547, 8677468)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 57, 221, N, N)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	p = r
	goto b
d:
	S = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = int32(uint32(D)>>3) & S
	U = l0 + 273
	V = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	G = *(*int32)(unsafe.Add(a, uint32(v)+4))
	n = 0
	bp = m.G0
	b = bp - 512
	m.G0 = b
	l = Fn15082(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+376)) = uint8(br)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	if l != 0 {
		goto j
	}
	aJ = n
k:
	m.G0 = b + 512
	if aJ != -1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 114
	p = S
	goto b
i:
	if O == 0 {
		goto m
	}
	P = 64
	if l5 == P {
		D = w
		x = l4
		E = C
		y = P
		goto d
	}
	Fn15026(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn15027(m, 8984867, 576, 8677468)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 57, 166, Q, Q)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	p = r
	goto b
m:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = Fn19456(m, be, l4, l5, u)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		p = r
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+272)))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+68))
	D = bh
	x = u
	E = bi
	y = 64
	goto d
j:
	bs = Fn15435(m, F, b, 114, E, G)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto n
	}
o:
	o = n
c:
	Fn15083(m, l)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aJ = o
	goto k
p:
	Fn15911(m, b, 114)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn15093(m, l, b, 114)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		o = n
		goto c
	}
	Fn15424(m, b+384, b, 114)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn15911(m, b, 114)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	e = b + 256
	X = b + 384
	Y = 0
	bM = m.G0
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	H = Y - bN&1
	*(*int32)(unsafe.Add(a, uint32(bM-16)+12)) = H
	s = Y
	aK = 0
q:
	Z = e + s
	bO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[81])))
	aa = X + s
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(aa))))
	aL = base.I64_extend_i32_u(bO&H) + (aK + cs)
	*(*uint32)(unsafe.Add(a, uint32(Z))) = uint32(aL)
	ab = 4
	bP = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(aa+ab))))
	aM = 32
	aN = base.I64_extend_i32_u(bP&H) + (ct + int64(uint64(aL)>>(uint(aM)%64)))
	*(*uint32)(unsafe.Add(a, uint32(Z+ab))) = uint32(aN)
	aO = int64(uint64(aN) >> (uint(aM) % 64))
	ac = s + 8
	if ac != 56 {
		s = ac
		aK = aO
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = 31
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad<<(uint(f)%32) | int32(uint32(bQ)>>(uint(g)%32))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae<<(uint(f)%32) | int32(uint32(af)>>(uint(g)%32))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af<<(uint(f)%32) | int32(uint32(ad)>>(uint(g)%32))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag<<(uint(f)%32) | int32(uint32(ae)>>(uint(g)%32))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah<<(uint(f)%32) | int32(uint32(ag)>>(uint(g)%32))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai<<(uint(f)%32) | int32(uint32(ah)>>(uint(g)%32))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aj<<(uint(f)%32) | int32(uint32(ai)>>(uint(g)%32))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak<<(uint(f)%32) | int32(uint32(aj)>>(uint(g)%32))
	al = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = al<<(uint(f)%32) | int32(uint32(ak)>>(uint(g)%32))
	am = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = am<<(uint(f)%32) | int32(uint32(al)>>(uint(g)%32))
	an = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = an<<(uint(f)%32) | int32(uint32(am)>>(uint(g)%32))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ao<<(uint(f)%32) | int32(uint32(an)>>(uint(g)%32))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = base.I32_wrap_i64(aO)<<(uint(f)%32) | int32(uint32(ap)>>(uint(g)%32))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ap<<(uint(f)%32) | int32(uint32(ao)>>(uint(g)%32))
	d = b + 256
	aq = 0
	bR = m.G0
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	I = aq - bS&1
	*(*int32)(unsafe.Add(a, uint32(bR-16)+12)) = I
	t = aq
	aP = 0
r:
	J = d + t
	bT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[81])))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	aQ = base.I64_extend_i32_u(bT&I) + (aP + cu)
	*(*uint32)(unsafe.Add(a, uint32(J))) = uint32(aQ)
	ar = J + 4
	bU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[82])))
	cv = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	aR = 32
	aS = base.I64_extend_i32_u(bU&I) + (cv + int64(uint64(aQ)>>(uint(aR)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ar))) = uint32(aS)
	aT = int64(uint64(aS) >> (uint(aR) % 64))
	as = t + 8
	if as != 56 {
		t = as
		aP = aT
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = 31
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at<<(uint(h)%32) | int32(uint32(bV)>>(uint(i)%32))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = au<<(uint(h)%32) | int32(uint32(av)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = av<<(uint(h)%32) | int32(uint32(at)>>(uint(i)%32))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw<<(uint(h)%32) | int32(uint32(au)>>(uint(i)%32))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ax<<(uint(h)%32) | int32(uint32(aw)>>(uint(i)%32))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ay<<(uint(h)%32) | int32(uint32(ax)>>(uint(i)%32))
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az<<(uint(h)%32) | int32(uint32(ay)>>(uint(i)%32))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aA<<(uint(h)%32) | int32(uint32(az)>>(uint(i)%32))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aB<<(uint(h)%32) | int32(uint32(aA)>>(uint(i)%32))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aC<<(uint(h)%32) | int32(uint32(aB)>>(uint(i)%32))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aD<<(uint(h)%32) | int32(uint32(aC)>>(uint(i)%32))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aE<<(uint(h)%32) | int32(uint32(aD)>>(uint(i)%32))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = base.I32_wrap_i64(aT)<<(uint(h)%32) | int32(uint32(aF)>>(uint(i)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aF<<(uint(h)%32) | int32(uint32(aE)>>(uint(i)%32))
	bW = *(*int32)(unsafe.Add(a, _consts[83]))
	Fn15427(m, b, bW, b+256)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15429(m, b+320, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn15430(m, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn15423(m, b+256)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = Fn15436(m, F, l, T, U, V, G)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		o = n
		goto c
	}
	b3 = Fn15090(m, l, b+320, 57)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		o = n
		goto c
	}
	b5 = Fn15090(m, l, v+9, 57)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		o = n
		goto c
	}
	b7 = Fn15090(m, l, x, y)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		o = n
		goto c
	}
	b9 = Fn15093(m, l, b, 114)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		o = n
		goto c
	}
	Fn15424(m, b+256, b, 114)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn15911(m, b, 114)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	c = b + 256
	Fn15420(m, c, c, b+448)
	a = m.M
	Fn15420(m, c, c, 23417360)
	a = m.M
	j = b + 384
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = aG + cd
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	cw = int64(*(*uint32)(unsafe.Add(a, uint32(j)+4)))
	cx = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	aU = cw + (cx + base.I64_extend_i32_u(base.B2i32(uint32(aH) < uint32(aG))))
	*(*uint32)(unsafe.Add(a, uint32(c)+4)) = uint32(aU)
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(j)+8)))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	k = 32
	aV = cy + (cz + int64(uint64(aU)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(aV)
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	aW = cA + (cB + int64(uint64(aV)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+12)) = uint32(aW)
	cC = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	cD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	aX = cC + (cD + int64(uint64(aW)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(aX)
	cE = int64(*(*uint32)(unsafe.Add(a, uint32(j)+20)))
	cF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	aY = cE + (cF + int64(uint64(aX)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(aY)
	cG = int64(*(*uint32)(unsafe.Add(a, uint32(j)+24)))
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	aZ = cG + (cH + int64(uint64(aY)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+24)) = uint32(aZ)
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(j)+28)))
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	a0 = cI + (cJ + int64(uint64(aZ)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(a0)
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(j)+32)))
	cL = int64(*(*uint32)(unsafe.Add(a, uint32(c)+32)))
	a1 = cK + (cL + int64(uint64(a0)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(a1)
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(j)+36)))
	cN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+36)))
	a2 = cM + (cN + int64(uint64(a1)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+36)) = uint32(a2)
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(j)+40)))
	cP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+40)))
	a3 = cO + (cP + int64(uint64(a2)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+40)) = uint32(a3)
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(j)+44)))
	cR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+44)))
	a4 = cQ + (cR + int64(uint64(a3)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+44)) = uint32(a4)
	cS = int64(*(*uint32)(unsafe.Add(a, uint32(j)+48)))
	cT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+48)))
	a5 = cS + (cT + int64(uint64(a4)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(a5)
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(j)+52)))
	cV = int64(*(*uint32)(unsafe.Add(a, uint32(c)+52)))
	a6 = cU + (cV + int64(uint64(a5)>>(uint(k)%64)))
	*(*uint32)(unsafe.Add(a, uint32(c)+52)) = uint32(a6)
	Fn15421(m, c, c, 23417424, base.I32_wrap_i64(int64(uint64(a6)>>(uint(k)%64))))
	a = m.M
	Fn15911(m, l1, 114)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+376)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+56)) = uint8(cf)
	cW = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c2
	z = 0
s:
	A = z + (l1 + 57)
	B = b + 256 + z
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(cg)
	ch = *(*int32)(unsafe.Add(a, uint32(B)))
	ci = int32(uint32(ch) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(ci)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(B)+2)))
	*(*uint8)(unsafe.Add(a, uint32(A+2))) = uint8(cj)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(B)+3)))
	*(*uint8)(unsafe.Add(a, uint32(A+3))) = uint8(ck)
	aI = z + 4
	if aI != 56 {
		z = aI
		goto s
	}
	Fn15423(m, b+448)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	Fn15423(m, b+384)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn15423(m, b+256)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	o = -1
	goto c
n:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bw = bv & 252
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bw)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	by = bx | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(by)
	Fn15424(m, b+448, b, 57)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn15436(m, F, l, T, U, V, G)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto e
	}
	W = 57
	bC = Fn15090(m, l, b+W, W)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto e
	}
	bE = Fn15090(m, l, x, y)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto p
	}
e:
	Fn15911(m, b, 114)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto o
l:
	Fn15026(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	Fn15027(m, 8984867, 591, 8677468)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 57, 175, K, K)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	p = K
	goto b
}
func Fn20605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aq, j, ar, k, as, c, K, at, au, av, aw, ax, ay, az, b, aA int32
	var aB, aC, d, r, aD, aE, aF, aG, g, L, s, aH, N, aI, aJ, aK int32
	var l, O, t, P, Q, R, u, S, T, U, aL, V, W, X, v, Y int32
	var Z, w, aM, aa, ab, x, aN, aO, aP, y, aQ, ac, aR, aS, aT, n int32
	var z, aU, aV, aW, aX, h, ad, ae, af, aY, ag, ah, e, A, aZ, B int32
	var a0, ai, a1, a2, a3, o, C, a4, a5, a6, a7, i int32
	var f, D, aj, p, E, ak, al, F, am, q, G, an, H, ao, I, ap int64
	var J int64
	_, _, _, _, _, _ = aE, aI, aR, aV, a1, a5
	aq = m.G0
	j = aq - 16
	m.G0 = j
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ar != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if k == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = as + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K == 0 {
		goto g
	}
	b = K
h:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aB = Fn20636(m, aA, j+12, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn20546(m, l0, aO, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ <= y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y + 1
	aT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = aT + y*20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = 13
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aU <= z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z + 1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = aX + z*20
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = 17
b:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ag == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	e = ah + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
	A = ah + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = A
	Fn20546(m, l0, ag, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a0 <= B {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = a3 + B*20
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o))) = 13
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a4 <= C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	i = a7 + C*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = 162
c:
	m.G0 = j + 16
	return
g:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if at != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+80)))
	if av&8 != 0 {
		goto d
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	ax = aw | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(ax)
d:
	ay = Fn20115(m, l0)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		b = ay
		goto h
	}
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(l1)+2)) = uint16(af)
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aY | 16384
	goto b
p:
	ae = 0
	if t <= ae {
		goto b
	}
	af = ae
	goto e
i:
	d = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD <= r {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r + 1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = aG + r*20
	L = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = 73
r:
	if d == 0 {
		goto s
	}
	if d < 0 {
		goto b
	}
	f = base.I64_extend_i32_u(d)
	t = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if 8 <= uint32(d) {
		goto t
	}
	if d == 1 {
		goto p
	}
	w = 40
	H = f
u:
	ao = H << 1
	if uint64(H) < 4 {
		w = w - 10
		H = ao
		goto u
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(ao)&6<<1)+uint32(_consts[84]))))
	if t <= base.I32_extend16_s(w+aM-20) {
		goto b
	}
	aa = 40
	I = f
v:
	ap = I << 1
	ab = aa - 10
	if uint64(I) < 4 {
		aa = ab
		I = ap
		goto v
	}
	x = ab
	J = ap
f:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(J)&7<<1)+uint32(_consts[84]))))
	af = x + aN - 10
	goto e
q:
	aE = Fn20127(m, b, 73, d, c, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto r
s:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(aH <= s) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = s + 1
		aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
		l = aK + s*20
		O = 0
		*(*int32)(unsafe.Add(a, uint32(l)+16)) = O
		*(*int32)(unsafe.Add(a, uint32(l)+12)) = O
		*(*int32)(unsafe.Add(a, uint32(l)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(l))) = 9
		goto b
	}
	N = 0
	aI = Fn20127(m, b, 9, N, l2, N)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
t:
	P = 40
	if 256 <= uint32(d) {
		goto w
	}
	u = P
	p = f
x:
	if 16 <= uint64(p) {
		goto y
	}
	U = u
	al = p
z:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(al)&7<<1)+uint32(_consts[84]))))
	if t <= base.I32_extend16_s(U+aL-10) {
		goto b
	}
	V = 40
	if 256 <= uint32(d) {
		goto A
	}
	v = V
	q = f
B:
	if uint64(q) < 16 {
		x = v
		J = q
		goto f
	}
	Y = v
	G = q
C:
	an = int64(uint64(G) >> 1)
	Z = Y + 10
	if 31 < uint64(G) {
		Y = Z
		G = an
		goto C
	}
	x = Z
	J = an
	goto f
w:
	Q = P
	D = f
D:
	aj = int64(uint64(D) >> 4)
	R = Q + 40
	if 4095 < uint64(D) {
		Q = R
		D = aj
		goto D
	}
	u = R
	p = aj
	goto x
y:
	S = u
	E = p
E:
	ak = int64(uint64(E) >> 1)
	T = S + 10
	if 31 < uint64(E) {
		S = T
		E = ak
		goto E
	}
	U = T
	al = ak
	goto z
A:
	W = V
	F = f
F:
	am = int64(uint64(F) >> 4)
	X = W + 40
	if 4095 < uint64(F) {
		W = X
		F = am
		goto F
	}
	v = X
	q = am
	goto B
j:
	ac = 0
	aR = Fn20127(m, b, 13, c, ac, ac)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto k
l:
	aV = Fn20127(m, b, 17, c, l2, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
m:
	ai = 0
	a1 = Fn20127(m, b, 13, e, ai, ai)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto n
o:
	a5 = Fn20127(m, b, 162, c, A, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20899(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, aq, f, ar, as, h, j, n, o, p, J, at, K, au, q, r int64
	var s, L, av int64
	var aw, b, N, ax, ay, az, aA, c, aB, O, aC, aD, g, u, aE, aF int32
	var P, k, aG, aH, aI, aJ, aK, e, i, aL, aM, Q, l, aN, aO, aP int32
	var aQ, aR, d, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aS, aj, ak, al int32
	var v, am, w, x, y, aT, aU, aV, aW, aX, z, A, aY, aZ, a0, a1 float64
	var a2, B, C, a3, a4, a5, a6, a7, D, an, a8, a9, ba, bb, bc, E float64
	var ao, bd, be, bf, bg, bh, F, ap, bi, bj, bk, bl, bm, bn, bo, t float64
	var G, H, bp, bq, br, bs, bt float64
	_, _ = aJ, aQ
	I = 0
	aw = m.G0
	b = aw - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(N)+16)))
	if 0 <= ax {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c = aA
m:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = Fn20107(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	if c == 0 {
		goto a
	}
	if O == 5 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aq - 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if aD == 0 {
		goto n
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if O == 1 {
		goto p
	}
	if i&8 != 0 {
		goto q
	}
	if i&36 != 0 {
		goto r
	}
	if i&18 == 0 {
		t = float64(0)
		goto c
	}
	bo = Fn19936(m, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto f
	}
	t = bo
c:
	G = base.F64_neg(t)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(H, G)
	aj = base.F64_gt(base.F64_abs(H), base.F64_abs(G))
	if aj != 0 {
		goto s
	}
	ak = b + 24
t:
	bp = *(*float64)(unsafe.Add(a, uint32(ak)))
	bq = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if aj != 0 {
		goto u
	}
	al = b + 16
v:
	br = *(*float64)(unsafe.Add(a, uint32(al)))
	bs = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(bq, base.F64_add(br, base.F64_sub(bp, bs)))
	bt = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(c))) = bt
a:
	m.G0 = b + 32
	return
l:
	ay = Fn20083(m, l0, 40)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		c = ay
		goto m
	}
f:
	return
n:
	f = *(*int64)(unsafe.Add(a, uint32(c)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if u&36 != 0 {
		goto w
	}
	if u&8 != 0 {
		goto x
	}
	if u&18 == 0 {
		j = I
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aE == 0 {
		j = I
		goto d
	}
	aF = m.G0
	P = 16
	k = aF - P
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	aJ = Fn20109(m, aG, k+8, aH, aI)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + P
	h = as
g:
	if h != int64(-9223372036854775807-1) {
		goto y
	}
z:
	if !(0 <= f) {
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = f & 9223372036854775807
		goto a
	}
h:
	aK = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(aK)
	p = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if uint64(p-4503599627370496) <= 18437736874454810624 {
		goto A
	}
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i64_s(p)
	am = float64(0)
B:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = am
	goto o
b:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f - o
	goto a
i:
	if 0 <= f {
		o = n
		goto b
	}
	if 1-n < -9223372036854775807-f {
		goto h
	}
	o = n
	goto b
d:
	if f <= 0 {
		o = j
		goto b
	}
	if uint64(0-j) <= uint64(f^9223372036854775807) {
		o = j
		goto b
	}
	goto h
y:
	if 0 < h {
		n = h
		goto i
	}
	j = h
	goto d
w:
	ar = *(*int64)(unsafe.Add(a, uint32(g)))
	h = ar
	goto g
x:
	v = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(v, float64(-9.223372036854775e+18)) != 0 {
		goto z
	}
	if base.F64_gt(v, float64(9.223372036854775e+18)) != 0 {
		n = 9223372036854775807
		goto i
	}
	h = base.I64_trunc_sat_f64_s(v)
	goto g
A:
	J = base.I64_rem_s(p, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i64_s(p - J)
	am = base.F64_convert_i64_s(J)
	goto B
p:
	if i&36 != 0 {
		goto C
	}
	if i&8 != 0 {
		goto D
	}
	K = 0
	if i&18 == 0 {
		r = K
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aL == 0 {
		r = K
		goto e
	}
	aM = m.G0
	Q = 16
	l = aM - Q
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	aQ = Fn20109(m, aN, l+8, aO, aP)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(l)+8))
	m.G0 = l + Q
	q = au
j:
	if q == int64(-9223372036854775807-1) {
		goto k
	}
	r = q
e:
	s = 0 - r
	aR = m.G0
	d = aR - 32
	if uint64(s-4503599627370496) <= 18437736874454810624 {
		goto E
	}
	B = base.F64_convert_i64_s(s)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = B
	C = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = C
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(C, B)
	X = base.F64_gt(base.F64_abs(C), base.F64_abs(B))
	if X != 0 {
		goto F
	}
	Y = d + 24
G:
	a3 = *(*float64)(unsafe.Add(a, uint32(Y)))
	a4 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if X != 0 {
		goto H
	}
	Z = d + 16
I:
	a5 = *(*float64)(unsafe.Add(a, uint32(Z)))
	a6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(a4, base.F64_add(a5, base.F64_sub(a3, a6)))
	a7 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(c))) = a7
J:
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4890909195324358640
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = D
	an = *(*float64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(D, an)
	aa = base.F64_gt(base.F64_abs(D), base.F64_abs(an))
	if aa != 0 {
		goto K
	}
	ab = b + 24
L:
	a8 = *(*float64)(unsafe.Add(a, uint32(ab)))
	a9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if aa != 0 {
		goto M
	}
	ac = b + 16
N:
	ba = *(*float64)(unsafe.Add(a, uint32(ac)))
	bb = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(a9, base.F64_add(ba, base.F64_sub(a8, bb)))
	bc = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(c))) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4670232263827390464
	E = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = E
	ao = *(*float64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(E, ao)
	ad = base.F64_gt(base.F64_abs(E), base.F64_abs(ao))
	if ad != 0 {
		goto O
	}
	ae = b + 24
P:
	bd = *(*float64)(unsafe.Add(a, uint32(ae)))
	be = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if ad != 0 {
		goto Q
	}
	af = b + 16
R:
	bf = *(*float64)(unsafe.Add(a, uint32(af)))
	bg = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(be, base.F64_add(bf, base.F64_sub(bd, bg)))
	bh = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(c))) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4607182418800017408
	F = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = F
	ap = *(*float64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(F, ap)
	ag = base.F64_gt(base.F64_abs(F), base.F64_abs(ap))
	if ag != 0 {
		goto S
	}
	ah = b + 24
T:
	bi = *(*float64)(unsafe.Add(a, uint32(ah)))
	bj = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if ag != 0 {
		goto U
	}
	ai = b + 16
V:
	bk = *(*float64)(unsafe.Add(a, uint32(ai)))
	bl = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(bj, base.F64_add(bk, base.F64_sub(bi, bl)))
	bm = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(c))) = bm
	goto a
C:
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	q = at
	goto j
D:
	w = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(w, float64(-9.223372036854775e+18)) != 0 {
		goto k
	}
	if base.F64_gt(w, float64(9.223372036854775e+18)) != 0 {
		r = 9223372036854775807
		goto e
	}
	q = base.I64_trunc_sat_f64_s(w)
	goto j
E:
	L = base.I64_rem_s(s, int64(16384))
	x = base.F64_convert_i64_s(s - L)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = x
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = y
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(y, x)
	R = base.F64_gt(base.F64_abs(y), base.F64_abs(x))
	if R != 0 {
		goto W
	}
	S = d + 24
X:
	aT = *(*float64)(unsafe.Add(a, uint32(S)))
	aU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if R != 0 {
		goto Y
	}
	T = d + 16
Z:
	aV = *(*float64)(unsafe.Add(a, uint32(T)))
	aW = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(aU, base.F64_add(aV, base.F64_sub(aT, aW)))
	aX = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(c))) = aX
	z = base.F64_convert_i64_s(L)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = z
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = A
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(A, z)
	U = base.F64_gt(base.F64_abs(A), base.F64_abs(z))
	if U != 0 {
		goto aa
	}
	V = d + 24
ab:
	aY = *(*float64)(unsafe.Add(a, uint32(V)))
	aZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if U != 0 {
		goto ac
	}
	W = d + 16
ad:
	a0 = *(*float64)(unsafe.Add(a, uint32(W)))
	a1 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(aZ, base.F64_add(a0, base.F64_sub(aY, a1)))
	a2 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(c))) = a2
	goto J
W:
	S = d + 16
	goto X
Y:
	T = d + 24
	goto Z
aa:
	V = d + 16
	goto ab
ac:
	W = d + 24
	goto ad
F:
	Y = d + 16
	goto G
H:
	Z = d + 24
	goto I
K:
	ab = b + 16
	goto L
M:
	ac = b + 24
	goto N
O:
	ae = b + 16
	goto P
Q:
	af = b + 24
	goto R
S:
	ah = b + 16
	goto T
U:
	ai = b + 24
	goto V
q:
	bn = *(*float64)(unsafe.Add(a, uint32(e)))
	t = bn
	goto c
r:
	av = *(*int64)(unsafe.Add(a, uint32(e)))
	t = base.F64_convert_i64_s(av)
	goto c
s:
	ak = b + 16
	goto t
u:
	al = b + 24
	goto v
}
func Fn21006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, U, c, V, u, v, W, X, Y, Z, b, aa, ab, ac, ad, w int32
	var ae, x, af, y, z, A, ag, j, ah, ai, B, aj, C, ak, al, am int32
	var f, D, an, k, h, o, ao, E, ap, F, aq, G, ar, as, l, at int32
	var au, d, av, aw, ax, p, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, H, I, aJ, J, aK, aL, aM, aN, aO, aP, q, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, s, a1, a2, a3 int32
	var a4, K, a5, a6, L, a7, N, a8, e, g, O, P, i, n, Q, a9 int64
	var r, R, S, ba, bb, T int64
	_, _, _, _ = aC, aE, aU, aW
	t = 0
	U = m.G0
	c = U - 128
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(V)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(v)+16)))
	if t <= W {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b = Z
l:
	if b != 0 {
		goto m
	}
	if u&16 != 0 {
		goto n
	}
	Fn20062(m, l0, 8388773, 2, 1, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	a1 = 74
	*(*uint8)(unsafe.Add(a, uint32(s)+19)) = uint8(a1)
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	a3 = a2 | 2048
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(a3)
e:
	m.G0 = c + 128
	return
f:
	if u&16 != 0 {
		goto o
	}
	H = base.I32_wrap_i64(R)
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l1 != 0 {
		goto p
	}
	Fn20062(m, l0, I, H, 1, -1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if aN != 0 {
		goto b
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bb - 1
b:
	if b == d {
		goto d
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if aO != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = aP - 8
	T = *(*int64)(unsafe.Add(a, uint32(q)))
	if 2 <= uint64(T) {
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[85]))
	if aQ != 0 {
		goto r
	}
s:
	aY = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aY].(func(*base.Module, int32))(m, q)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
g:
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 26
	goto d
h:
	an = 123
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(an)
	N = 1
	a8 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if 2 <= uint64(a8) {
		goto t
	}
	r = N
u:
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(at+base.I32_wrap_i64(r)))) = uint8(au)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = r
	d = f
	R = r
	goto f
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a7 - 1
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = c
	D = am
	goto h
k:
	X = Fn20083(m, l0, 0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		b = X
		goto l
	}
a:
	return
m:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(a4) <= uint64(K+2) {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = 125
	*(*uint16)(unsafe.Add(a, uint32(ab+base.I32_wrap_i64(K)))) = uint16(ac)
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a5 + 2
w:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if ad != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	L = a6 - 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if af == 123 {
		d = b
		R = L
		goto f
	}
	if l1 != 0 {
		f = b
		D = x
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	y = c + 26
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 100
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = ag + z
	if uint32(j) <= 99 {
		goto y
	}
	Fn20444(m, c, A, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if ai == 0 {
		goto i
	}
	B = 0
	Fn20469(m, c, B, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto e
v:
	Fn20444(m, b, 8389020, 2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	w = 0
	Fn20469(m, b, w, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
y:
	if j != 0 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(j)
	goto i
z:
	base.MemoryCopy(m, y, A, j)
	goto A
n:
	C = 0
	Fn20062(m, l0, 23788272, 1, C, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto d
t:
	e = N
	g = 1
	k = t
B:
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(g)))))
	if o != 92 {
		goto C
	}
	E = base.I32_wrap_i64(e)
	ap = 92
	*(*uint8)(unsafe.Add(a, uint32(h+E))) = uint8(ap)
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = g + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(F+base.I32_wrap_i64(O)))))
	*(*uint8)(unsafe.Add(a, uint32(F+E+1))) = uint8(aq)
	i = e + 2
	n = O
	l = k
c:
	Q = n + 1
	a9 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if uint64(Q) < uint64(a9) {
		e = i
		g = Q
		k = l
		goto B
	}
	r = i
	goto u
D:
	if o != 64 {
		goto j
	}
	if k != 0 {
		goto j
	}
	G = 0
	P = g + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(P)))))
	if ar == 44 {
		goto E
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(e)-1))))
	i = e - base.I64_extend_i32_u(base.B2i32(as == 44))
	n = g
	l = G
	goto c
C:
	if o != 34 {
		goto D
	}
	ao = 34
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(e)))) = uint8(ao)
	i = e + 1
	n = g
	l = base.B2i32(k == 0)
	goto c
j:
	*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(e)))) = uint8(o)
	i = e + 1
	n = g
	l = k
	goto c
E:
	i = e
	n = P
	l = G
	goto c
o:
	Fn20474(m, d)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if l1 != 0 {
		goto F
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if aI != 0 {
		goto b
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba - 1
	goto b
F:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if aw != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = ax - 8
	S = *(*int64)(unsafe.Add(a, uint32(p)))
	if 2 <= uint64(S) {
		goto G
	}
	ay = *(*int32)(unsafe.Add(a, _consts[85]))
	if ay != 0 {
		goto H
	}
I:
	aG = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aG].(func(*base.Module, int32))(m, p)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
G:
	*(*int64)(unsafe.Add(a, uint32(p))) = S - 1
	goto b
H:
	az = *(*int32)(unsafe.Add(a, _consts[87]))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 25704416
	aD = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aD - aA
	aE = 25704452
	aF = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aF - 1
	goto I
p:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if aJ != 0 {
		goto J
	}
	J = 14053
K:
	Fn20062(m, l0, I, H, 1, J)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(aL)
	goto b
J:
	J = -1
	goto K
q:
	*(*int64)(unsafe.Add(a, uint32(q))) = T - 1
	goto g
r:
	aR = *(*int32)(unsafe.Add(a, _consts[87]))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 25704416
	aV = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aV - aS
	aW = 25704452
	aX = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aX - 1
	goto s
}
func Fn21055(m *base.Module, l0 int32) {
	a := m.M
	var p, f, z, A, B, C, D, E, F, G, H, I, g, J, K, L int32
	var N, O, P, Q, R, S, T, b, U, V, W, q, r, X, h, Y int32
	var s, Z, i, aa, ab, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, d, av, aw, j, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, t, c, u, v, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, k, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var l, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, n, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, o, w, bB, bC, x int32
	var bD, y int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = D, F, O, Q, ad, af, ai, ao, aq, aB, aD, aL, aN, aX, aZ, a4
	_, _, _, _, _, _, _ = ba, bc, bl, bn, bv, bx, bB
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if f != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if g != 0 {
		goto h
	}
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if V == 5 {
		goto j
	}
	q = 2
k:
	r = U + q<<2
	X = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if X == 0 {
		goto l
	}
	af = Fn19978(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if e != 0 {
		goto m
	}
n:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if au == 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if d == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn21067(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if j != 0 {
		goto o
	}
p:
	aH = *(*int32)(unsafe.Add(a, _consts[85]))
	if aH != 0 {
		goto q
	}
r:
	aP = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aP].(func(*base.Module, int32))(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if t != 0 {
		goto s
	}
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a4 = Fn19978(m, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if k != 0 {
		goto u
	}
v:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if bg&16 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l != 0 {
		goto w
	}
x:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if n == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, _consts[85]))
	if br != 0 {
		goto y
	}
z:
	bz = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[bz].(func(*base.Module, int32))(m, n)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(p)+16))
	w = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if w != 0 {
		goto A
	}
e:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = x
	base.MemoryFill(m, l0+24, x, int32(96))
	return
f:
	z = *(*int32)(unsafe.Add(a, _consts[85]))
	if z != 0 {
		goto B
	}
C:
	H = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[H].(func(*base.Module, int32))(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
B:
	A = *(*int32)(unsafe.Add(a, _consts[87]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = 25704416
		E = *(*int32)(unsafe.Add(a, _consts[88]))
		*(*int32)(unsafe.Add(a, _consts[88])) = E - B
		F = 25704452
		G = *(*int32)(unsafe.Add(a, _consts[89]))
		*(*int32)(unsafe.Add(a, _consts[89])) = G - 1
		goto C
	}
a:
	return
h:
	J = *(*int32)(unsafe.Add(a, _consts[85]))
	if J != 0 {
		goto D
	}
E:
	S = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[S].(func(*base.Module, int32))(m, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto i
D:
	K = *(*int32)(unsafe.Add(a, _consts[87]))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = 25704416
	P = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = P - L
	Q = 25704452
	R = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = R - 1
	goto E
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = base.B2i32(W != 0)
	goto k
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < bD {
		goto F
	}
G:
	s = Fn19982(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(aa)
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	ab = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(ab)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	if s == i {
		goto H
	}
I:
	ad = Fn19983(m, h, s)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(r+32))) = b
	goto b
F:
	Fn19981(m, h, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto G
H:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ac == 0 {
		goto J
	}
	goto I
m:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = Fn19978(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[85]))
	if ak != 0 {
		goto K
	}
L:
	as = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[as].(func(*base.Module, int32))(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto n
K:
	al = *(*int32)(unsafe.Add(a, _consts[87]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25704416
	ap = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = ap - am
	aq = 25704452
	ar = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = ar - 1
	goto L
o:
	ax = *(*int32)(unsafe.Add(a, _consts[85]))
	if ax != 0 {
		goto M
	}
N:
	aF = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aF].(func(*base.Module, int32))(m, j)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto p
M:
	ay = *(*int32)(unsafe.Add(a, _consts[87]))
	az = m.T0[ay].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 25704416
	aC = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aC - az
	aD = 25704452
	aE = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aE - 1
	goto N
q:
	aI = *(*int32)(unsafe.Add(a, _consts[87]))
	aJ = m.T0[aI].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 25704416
	aM = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aM - aJ
	aN = 25704452
	aO = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aO - 1
	goto r
s:
	c = t
O:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 0 {
		goto P
	}
Q:
	aT = *(*int32)(unsafe.Add(a, _consts[85]))
	if aT != 0 {
		goto R
	}
S:
	a1 = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[a1].(func(*base.Module, int32))(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if u != 0 {
		c = u
		goto O
	}
	goto t
P:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[v].(func(*base.Module, int32))(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto Q
R:
	aU = *(*int32)(unsafe.Add(a, _consts[87]))
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 25704416
	aY = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aY - aV
	aZ = 25704452
	a0 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = a0 - 1
	goto S
u:
	a6 = *(*int32)(unsafe.Add(a, _consts[85]))
	if a6 != 0 {
		goto T
	}
U:
	be = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[be].(func(*base.Module, int32))(m, k)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto v
T:
	a7 = *(*int32)(unsafe.Add(a, _consts[87]))
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = 25704416
	bb = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = bb - a8
	bc = 25704452
	bd = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = bd - 1
	goto U
w:
	bh = *(*int32)(unsafe.Add(a, _consts[85]))
	if bh != 0 {
		goto V
	}
W:
	bp = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[bp].(func(*base.Module, int32))(m, l)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto x
V:
	bi = *(*int32)(unsafe.Add(a, _consts[87]))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = 25704416
	bm = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = bm - bj
	bn = 25704452
	bo = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = bo - 1
	goto W
y:
	bs = *(*int32)(unsafe.Add(a, _consts[87]))
	bt = m.T0[bs].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = 25704416
	bw = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = bw - bt
	bx = 25704452
	by = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = by - 1
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = 0
	bB = Fn20134(m, w)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn21127(m *base.Module, l0 int32) {
	a := m.M
	var r, F, G, H, e, b, s, f, I, J, K, L, N, O, P, Q int32
	var R, S, g, T, U, V, W, X, Y, Z, aa, ab, ac, h, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, c, t, u, v, i, w, x, j int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, k, y, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, d, z, l, A, B, n, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, o, C, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, p, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, D int32
	var bd, E, q, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = N, P, X, Z, ah, aj, ar, at, aC, aE, aM, aO, aX, aZ, a7, a9
	_, _, _, _ = bi, bk, bs, bu
	r = 0
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < r {
		goto c
	}
	if l0 != 0 {
		goto d
	}
e:
	by = m.G0
	m.G0 = by + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < H {
		goto f
	}
g:
	E = l0 + 32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	bo = *(*int32)(unsafe.Add(a, _consts[85]))
	if bo != 0 {
		goto j
	}
k:
	bw = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[bw].(func(*base.Module, int32))(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto e
f:
	e = r
l:
	b = l0 + 80 + e*104
	s = b + 72
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h != 0 {
		goto q
	}
r:
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t - u
	if u < t {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < v {
		goto s
	}
t:
	ay = *(*int32)(unsafe.Add(a, _consts[85]))
	if ay != 0 {
		goto u
	}
v:
	aG = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aG].(func(*base.Module, int32))(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d != 0 {
		goto w
	}
x:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p != 0 {
		goto y
	}
z:
	base.MemoryFill(m, b, int32(0), int32(104))
	D = e + 1
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if D < bd {
		e = D
		goto l
	}
	goto g
m:
	I = *(*int32)(unsafe.Add(a, _consts[85]))
	if I != 0 {
		goto A
	}
B:
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[R].(func(*base.Module, int32))(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto n
A:
	J = *(*int32)(unsafe.Add(a, _consts[87]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = 25704416
		O = *(*int32)(unsafe.Add(a, _consts[88]))
		*(*int32)(unsafe.Add(a, _consts[88])) = O - K
		P = 25704452
		Q = *(*int32)(unsafe.Add(a, _consts[89]))
		*(*int32)(unsafe.Add(a, _consts[89])) = Q - 1
		goto B
	}
a:
	return
o:
	T = *(*int32)(unsafe.Add(a, _consts[85]))
	if T != 0 {
		goto C
	}
D:
	ab = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[ab].(func(*base.Module, int32))(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto p
C:
	U = *(*int32)(unsafe.Add(a, _consts[87]))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = 25704416
	Y = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = Y - V
	Z = 25704452
	aa = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aa - 1
	goto D
q:
	ad = *(*int32)(unsafe.Add(a, _consts[85]))
	if ad != 0 {
		goto E
	}
F:
	al = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[al].(func(*base.Module, int32))(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto r
E:
	ae = *(*int32)(unsafe.Add(a, _consts[87]))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 25704416
	ai = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = ai - af
	aj = 25704452
	ak = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = ak - 1
	goto F
s:
	i = c + 8
	w = 0
	x = v
G:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto H
	}
	k = x
I:
	y = w + 1
	if y < k {
		i = i + 4
		w = y
		x = k
		goto G
	}
	goto t
H:
	an = *(*int32)(unsafe.Add(a, _consts[85]))
	if an != 0 {
		goto J
	}
K:
	av = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[av].(func(*base.Module, int32))(m, j)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = ax
	goto I
J:
	ao = *(*int32)(unsafe.Add(a, _consts[87]))
	ap = m.T0[ao].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 25704416
	as = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = as - ap
	at = 25704452
	au = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = au - 1
	goto K
u:
	az = *(*int32)(unsafe.Add(a, _consts[87]))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 25704416
	aD = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aD - aA
	aE = 25704452
	aF = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aF - 1
	goto v
w:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < z {
		goto L
	}
M:
	aT = *(*int32)(unsafe.Add(a, _consts[85]))
	if aT != 0 {
		goto N
	}
O:
	a1 = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[a1].(func(*base.Module, int32))(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto x
L:
	l = d + 8
	A = 0
	B = z
P:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		goto Q
	}
	o = B
R:
	C = A + 1
	if C < o {
		l = l + 32
		A = C
		B = o
		goto P
	}
	goto M
Q:
	aI = *(*int32)(unsafe.Add(a, _consts[85]))
	if aI != 0 {
		goto S
	}
T:
	aQ = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[aQ].(func(*base.Module, int32))(m, n)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	o = aS
	goto R
S:
	aJ = *(*int32)(unsafe.Add(a, _consts[87]))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 25704416
	aN = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aN - aK
	aO = 25704452
	aP = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aP - 1
	goto T
N:
	aU = *(*int32)(unsafe.Add(a, _consts[87]))
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 25704416
	aY = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = aY - aV
	aZ = 25704452
	a0 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = a0 - 1
	goto O
y:
	a3 = *(*int32)(unsafe.Add(a, _consts[85]))
	if a3 != 0 {
		goto U
	}
V:
	bb = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[bb].(func(*base.Module, int32))(m, p)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto z
U:
	a4 = *(*int32)(unsafe.Add(a, _consts[87]))
	a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 25704416
	a8 = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = a8 - a5
	a9 = 25704452
	ba = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = ba - 1
	goto V
h:
	be = *(*int32)(unsafe.Add(a, _consts[85]))
	if be != 0 {
		goto W
	}
X:
	bm = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[bm].(func(*base.Module, int32))(m, q)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto i
W:
	bf = *(*int32)(unsafe.Add(a, _consts[87]))
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = 25704416
	bj = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = bj - bg
	bk = 25704452
	bl = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = bl - 1
	goto X
j:
	bp = *(*int32)(unsafe.Add(a, _consts[87]))
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 25704416
	bt = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = bt - bq
	bu = 25704452
	bv = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = bv - 1
	goto k
}
func Fn21253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var a7, cm, cn, i, a8, a9, ba, aa, bb, ab, bc, bd, j, ac, F, G int32
	var H, be, bf, ad, I, bg, bh, bi, bj, o, ae, af, bk, bl, bm, g int32
	var J, ag, bn, bo, bp, x, ah, ai, bq, br, aj, K, co, L, ak, al int32
	var am, bs, bt, bu, bv, bw, p, cp, bx, cq, an, ao, by, ap, N, cr int32
	var aq, ar, as, cs, bz, at, bA, bB, bC, bD, c, au, b, n, av, O int32
	var y, k, z, bE, bF, aw, bG, ax, P, Q, ct, ay, az, aA, aB, cu int32
	var bH, bI, cv, h, bJ, aC, bK, aD, R, S, cw, A, aE, aF, cx, bL int32
	var cy, bM, bN, T, d, cz, cA, bO, bP, cB, cC, cD, aG, aH, cE, cF int32
	var cG, cH, bQ, bR, l, f, bS, cI, cJ, q, cK, bT, aI, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, aJ, r, s, t, u, B, U, V, bU int32
	var W, aK, bV, bW, bX, bY, bZ, aL, v, aM, b0, b1, b2, C, e, aN int32
	var b3, b4, b5, D, aO, aP, b6, b7, aQ, X, cV, Y, aR, aS, aT, b8 int32
	var b9, ca, cb, cc, w, cW, cd, cX, aU, aV, ce, aW, Z, cY, aX, aY int32
	var aZ, cZ, cf, cg, c0, ch, ci, cj, ck, a0, a1, E, a2, a3, a4, c1 int32
	var cl, a5, a6, c2 int32
	_, _, _, _, _, _, _, _, _ = co, cr, ct, cw, cP, cR, cV, cY, cZ
	a7 = 0
	cm = m.G0
	m.G0 = cm - 32
	cn = m.G0
	if cn < a7 {
		goto s
	}
	i = l3 + l4
	a8 = i - 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	aa = l3
	bb = a7
	ab = a9
	bc = ba
	bd = a9 + ba - 6
t:
	if uint32(i) <= uint32(aa) {
		goto u
	}
	j = aa
	ac = bb
v:
	F = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	G = F & 255
	if F < 0 {
		goto w
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0+G))))
	if cs != 0 {
		goto x
	}
	bz = ac
	at = j + 1
y:
	if uint32(at) < uint32(i) {
		j = at
		ac = bz
		goto v
	}
	a6 = 0
h:
	c2 = m.G0
	m.G0 = c2 + 32
	return a6
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a6 = 0
	goto h
i:
	c = ab
	au = j
	b = bA
	n = bB
	av = bD
	O = ab
	y = F
	k = bc
	z = bd
j:
	if av == 0 {
		goto z
	}
	if uint32((y-65)&255) < 26 {
		goto A
	}
	bQ = y
B:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bQ)
	bR = au + 1
C:
	l = c + 1
	f = bR
d:
	if uint32(i) <= uint32(f) {
		ch = l
		ci = O
		cj = k
		ck = z
		goto k
	}
	if uint32(z) < uint32(l) {
		goto D
	}
	r = l
	s = O
	t = k
	u = z
E:
	B = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	U = B & 255
	if B < 0 {
		goto F
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+U))))
	if c0 == 0 {
		ch = r
		ci = s
		cj = t
		ck = u
		goto k
	}
	c = r
	au = f
	b = U
	n = f
	av = 1
	O = s
	y = B
	k = t
	z = u
	goto j
x:
	bA = G
	bB = ac
	bC = j - l3
	bD = 1
	goto i
G:
	bA = g
	bB = J
	bC = j - l3
	bD = 0
	goto i
w:
	H = j + 1
	if 4294967232 <= uint32(F) {
		goto H
	}
	g = G
	J = H
I:
	ag = 0
	if 1048575 < uint32(g) {
		p = ag
		goto a
	}
	bn = int32(uint32(g)>>15) & 131070
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+uint32(_consts[90]))))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+uint32(_consts[91]))))
	if uint32(bo) <= uint32(bp) {
		p = ag
		goto a
	}
	x = g & 65535
	ah = bo
	ai = bp
	bq = -1
J:
	br = ah + ai
	aj = int32(uint32(br) >> 1)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(br&-2)+uint32(_consts[92]))))
	co = base.B2i32(uint32(x) < uint32(K))
	if uint32(x) < uint32(K) {
		goto K
	}
	L = aj
L:
	if uint32(x) < uint32(K) {
		goto M
	}
	ak = ah
N:
	if uint32(x) < uint32(K) {
		goto O
	}
	al = aj + 1
P:
	if al < ak {
		ah = ak
		ai = al
		bq = L
		goto J
	}
	am = 0
	if L < am {
		p = am
		goto a
	}
	bs = L << 1
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs)+uint32(_consts[93]))))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bs)+uint32(_consts[92]))))
	if uint32(int32(uint32(bt)>>5)+bu) <= uint32(x) {
		p = am
		goto a
	}
	bv = bt & 31
	if bv != 30 {
		p = bv
		goto a
	}
	if (g-bu)&1 != 0 {
		goto Q
	}
	bw = 9
R:
	p = bw
a:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(p+(l0+148)))))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if bx <= 0 {
		as = ag
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	an = bx - 1
	ao = 0
S:
	by = 1
	ap = int32(uint32(an+ao) >> (uint(by) % 32))
	N = *(*int32)(unsafe.Add(a, uint32(cq+ap<<2)))
	if g == N {
		as = by
		goto l
	}
	cr = base.B2i32(N < g)
	if N < g {
		goto T
	}
	aq = ap - 1
U:
	if N < g {
		goto V
	}
	ar = ao
W:
	if ar <= aq {
		an = aq
		ao = ar
		goto S
	}
	as = 0
l:
	if cp^as != 0 {
		goto G
	}
	bz = J
	at = J
	goto y
H:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[94]))))
	if uint32(i) <= uint32(H) {
		o = be
		ae = H
		goto m
	}
	bf = a8 - j
	ad = be
	I = H
X:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bg&192 != 128 {
		o = ad
		ae = I
		goto m
	}
	bh = bg&63 | ad<<6
	bi = 1
	bj = bf - bi
	if bj != 0 {
		bf = bj
		ad = bh
		I = I + bi
		goto X
	}
	o = bh
	ae = i
m:
	af = 65533
	if o&-2048 == 55296 {
		goto Y
	}
	bk = o
Z:
	if uint32(o) < 128 {
		goto aa
	}
	bl = bk
ab:
	if o&-2 == 65534 {
		goto ac
	}
	bm = bl
ad:
	g = bm
	J = ae
	goto I
Y:
	bk = af
	goto Z
aa:
	bl = af
	goto ab
ac:
	bm = af
	goto ad
K:
	L = bq
	goto L
M:
	ak = aj
	goto N
O:
	al = ai
	goto P
Q:
	bw = 5
	goto R
T:
	aq = an
	goto U
V:
	ar = ap + 1
	goto W
z:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if b <= 127 {
		goto ae
	}
	if uint32(b) <= 65535 {
		goto af
	}
	bM = 40
	if uint32(b-66560) < uint32(bM) {
		goto ag
	}
	bN = b
ah:
	T = bN
e:
	d = T
n:
	if d == 0 {
		l = c
		f = n
		goto d
	}
	if uint32(d) <= 127 {
		goto ai
	}
	if uint32(d) <= 2047 {
		goto aj
	}
	if uint32(d) <= 65535 {
		goto ak
	}
	aG = 63
	aH = 128
	cE = d&aG | aH
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(cE)
	cF = int32(uint32(d)>>6)&aG | aH
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cF)
	cG = int32(uint32(d)>>12)&aG | aH
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(cG)
	cH = int32(uint32(d)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cH)
	l = c + 4
	f = n
	goto d
ae:
	if uint32(b-65) < 26 {
		goto al
	}
	bF = b
am:
	d = bF
	goto n
al:
	bF = b | 32
	goto am
af:
	aw = 0
	bG = -1
	ax = 162
an:
	P = int32(uint32(aw+ax) >> 1)
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[95]))))
	ct = base.B2i32(uint32(b) < uint32(Q))
	if uint32(b) < uint32(Q) {
		goto ao
	}
	ay = P
ap:
	if uint32(b) < uint32(Q) {
		goto aq
	}
	az = ax
ar:
	if uint32(b) < uint32(Q) {
		goto as
	}
	aA = P + 1
at:
	if aA <= az {
		aw = aA
		bG = ay
		ax = az
		goto an
	}
	aB = ay << 2
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[96]))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aB)+uint32(_consts[95]))))
	if uint32(cu+bH) <= uint32(b) {
		h = b
		goto o
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[97]))))
	if bI&(b^bH)&1 != 0 {
		h = b
		goto o
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(bI&254)+uint32(_consts[98]))))
	h = (cv + b) & 65535
o:
	if bE == 0 {
		T = h
		goto e
	}
	bJ = 0
	aC = 125
	bK = bJ
	aD = bJ
au:
	R = base.I32_div_s(aC+aD, int32(2))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[99]))))
	cw = base.B2i32(uint32(h<<3|7) < uint32(S))
	if uint32(h<<3|7) < uint32(S) {
		goto av
	}
	A = R
aw:
	if uint32(h<<3|7) < uint32(S) {
		goto ax
	}
	aE = aC
ay:
	if uint32(h<<3|7) < uint32(S) {
		goto az
	}
	aF = R + 1
aA:
	if aF <= aE {
		aC = aE
		bK = A
		aD = aF
		goto au
	}
	if bE != 2 {
		goto aB
	}
aC:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[99]))))
	if uint32(int32(uint32(bL)>>3)+bL&7) < uint32(h) {
		T = h
		goto e
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[100]))))
	d = cy & 127
	goto n
ao:
	ay = bG
	goto ap
aq:
	az = P - 1
	goto ar
as:
	aA = aw
	goto at
av:
	A = bK
	goto aw
ax:
	aE = R - 1
	goto ay
az:
	aF = aD
	goto aA
aB:
	cx = int32(*(*int8)(unsafe.Add(a, uint32(A)+uint32(_consts[100]))))
	if cx < 0 {
		T = h
		goto e
	}
	goto aC
ag:
	bN = b + bM
	goto ah
ai:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d)
	bR = n
	goto C
aj:
	cz = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(cz)
	cA = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cA)
	l = c + 2
	f = n
	goto d
ak:
	bO = 63
	bP = 128
	cB = d&bO | bP
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(cB)
	cC = int32(uint32(d)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cC)
	cD = int32(uint32(d)>>6)&bO | bP
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(cD)
	l = c + 3
	f = n
	goto d
A:
	bQ = y + 32
	goto B
p:
	c = r
	au = C
	b = e
	n = C
	av = 0
	O = s
	y = B
	k = t
	z = u
	goto j
f:
	a6 = a5
	goto h
g:
	a4 = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, 0, E, a0-E, bC, f-l3)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto b
	}
	if a4 == 0 {
		aa = a1
		bb = f
		ab = E
		bc = a2
		bd = a3
		goto t
	}
	if a4 != 101 {
		goto aD
	}
	cl = 0
aE:
	a5 = cl
	goto f
k:
	a0 = ch
	a1 = f
	E = ci
	a2 = cj
	a3 = ck
	goto g
D:
	bS = 7
	cI = Fn19928(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto b
	}
	if cI != 0 {
		a5 = bS
		goto f
	}
	q = Fn19930(m, base.I64_extend_i32_s(k)<<1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	if q == 0 {
		a5 = bS
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if k != 0 {
		goto aF
	}
aG:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aI != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = q
	aJ = k << 1
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aJ
	r = q + (l - bT)
	s = q
	t = aJ
	u = q + aJ - 6
	goto E
b:
	return 0
aF:
	base.MemoryCopy(m, q, bT, k)
	goto aG
aH:
	cL = *(*int32)(unsafe.Add(a, _consts[85]))
	if cL != 0 {
		goto aJ
	}
aK:
	cT = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[cT].(func(*base.Module, int32))(m, aI)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto b
	}
	goto aI
aJ:
	cM = *(*int32)(unsafe.Add(a, _consts[87]))
	cN = m.T0[cM].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto b
	}
	cP = 25704416
	cQ = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, _consts[88])) = cQ - cN
	cR = 25704452
	cS = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = cS - 1
	goto aK
F:
	V = f + 1
	if 4294967232 <= uint32(B) {
		goto aL
	}
	C = V
	e = U
aM:
	aN = 0
	if 1048575 < uint32(e) {
		w = aN
		goto c
	}
	b3 = int32(uint32(e)>>15) & 131070
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+uint32(_consts[90]))))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+uint32(_consts[91]))))
	if uint32(b4) <= uint32(b5) {
		w = aN
		goto c
	}
	D = e & 65535
	aO = b4
	aP = b5
	b6 = -1
aN:
	b7 = aO + aP
	aQ = int32(uint32(b7) >> 1)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(b7&-2)+uint32(_consts[92]))))
	cV = base.B2i32(uint32(D) < uint32(X))
	if uint32(D) < uint32(X) {
		goto aO
	}
	Y = aQ
aP:
	if uint32(D) < uint32(X) {
		goto aQ
	}
	aR = aO
aR:
	if uint32(D) < uint32(X) {
		goto aS
	}
	aS = aQ + 1
aT:
	if aS < aR {
		aO = aR
		aP = aS
		b6 = Y
		goto aN
	}
	aT = 0
	if Y < aT {
		w = aT
		goto c
	}
	b8 = Y << 1
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+uint32(_consts[93]))))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+uint32(_consts[92]))))
	if uint32(int32(uint32(b9)>>5)+ca) <= uint32(D) {
		w = aT
		goto c
	}
	cb = b9 & 31
	if cb != 30 {
		w = cb
		goto c
	}
	if (e-ca)&1 != 0 {
		goto aU
	}
	cc = 9
aV:
	w = cc
c:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(w+(l0+148)))))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if cd <= 0 {
		aZ = aN
		goto q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aU = cd - 1
	aV = 0
aW:
	ce = 1
	aW = int32(uint32(aU+aV) >> (uint(ce) % 32))
	Z = *(*int32)(unsafe.Add(a, uint32(cX+aW<<2)))
	if e == Z {
		aZ = ce
		goto q
	}
	cY = base.B2i32(Z < e)
	if Z < e {
		goto aX
	}
	aX = aW - 1
aY:
	if Z < e {
		goto aZ
	}
	aY = aV
a0:
	if aY <= aX {
		aU = aX
		aV = aY
		goto aW
	}
	aZ = 0
q:
	if cW^aZ != 0 {
		goto p
	}
	if uint32(e-818) < 4294967246 {
		a0 = r
		a1 = C
		E = s
		a2 = t
		a3 = u
		goto g
	}
	cZ = base.B2i32(uint32(e) < 800)
	if uint32(e) < 800 {
		goto a1
	}
	cf = 221688
a2:
	if uint32(e) < 800 {
		goto a3
	}
	cg = -800
a4:
	if int32(uint32(cf)>>(uint(e+cg)%32))&1 == 0 {
		a0 = r
		a1 = C
		E = s
		a2 = t
		a3 = u
		goto g
	}
	goto p
aL:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[94]))))
	if uint32(i) <= uint32(V) {
		aL = V
		v = bU
		goto r
	}
	W = V
	aK = bU
	bV = a8 - f
a5:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bW&192 != 128 {
		aL = W
		v = aK
		goto r
	}
	bX = bW&63 | aK<<6
	bY = 1
	bZ = bV - bY
	if bZ != 0 {
		W = W + bY
		aK = bX
		bV = bZ
		goto a5
	}
	aL = i
	v = bX
r:
	aM = 65533
	if v&-2048 == 55296 {
		goto a6
	}
	b0 = v
a7:
	if uint32(v) < 128 {
		goto a8
	}
	b1 = b0
a9:
	if v&-2 == 65534 {
		goto ba
	}
	b2 = b1
bb:
	C = aL
	e = b2
	goto aM
a6:
	b0 = aM
	goto a7
a8:
	b1 = aM
	goto a9
ba:
	b2 = aM
	goto bb
aO:
	Y = b6
	goto aP
aQ:
	aR = aQ
	goto aR
aS:
	aS = aP
	goto aT
aU:
	cc = 5
	goto aV
aX:
	aX = aU
	goto aY
aZ:
	aY = aW + 1
	goto a0
a1:
	cf = 134389727
	goto a2
a3:
	cg = -768
	goto a4
aD:
	cl = a4
	goto aE
}
func Fn21704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, aH, c, p, U, aI, D, E, F, V, W, X, Y, Z, G int32
	var q, aJ, aK, aL, H, aM, r, aN, aa, aO, aP, aQ, aR, aS, s, aT int32
	var ab, aU, aV, aW, aX, aY, ac, ad, aZ, a0, ae, I, a1, d, a2, a3 int32
	var a4, a5, a6, af, ag, ah, a7, a8, ai, a9, J, aj, K, l, L, ak int32
	var al, N, O, am, an, ao, t, u, v, ba, e, bb, bc, bd, be, bf int32
	var ap, w, bg, j, P, x, k, y, i, bh, bi, n, Q, z, f, bj int32
	var bk, bl, aq, ar, bm, as, A, o, R, bn, bo, bp, g, bq, B, br int32
	var at, bs, bt, bu, bv, bw, bx, au, by, bz, av, bA, aw, ax, bB, bC int32
	var ay, bD, bE, bF, az, bG, bH, bI, aA, aB, bJ, bK, aC, bL, bM, bN int64
	var bO, bP, S, bQ, bR, T, aD, C, bS, aE, bT, aF, aG int64
	_, _ = a5, be
	h = m.G0
	b = h + -64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+488)))
	if aH&16 != 0 {
		goto k
	}
	c = l0 + 48
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(p) < uint32(U) {
		goto l
	}
m:
	W = -1
	X = -1
	Y = 0
n:
	*(*int32)(unsafe.Add(a, uint32(h+-4))) = X
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	if Y != 0 {
		goto o
	}
p:
	v = l0 + 192
	ba = m.G0
	e = ba - 32
	m.G0 = e
	bb = Fn27772(m, 24459136, e+16)
	a = m.M
	if bb == 0 {
		goto q
	}
	be = Fn27771(m, e)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = bK
	ap = bf
r:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(v))) = aC
	m.G0 = e + 32
	w = h + -4
	bg = m.G0
	j = bg - 16
	m.G0 = j
	P = l0 + 208
	x = *(*int32)(unsafe.Add(a, uint32(P)))
	if x != 0 {
		goto s
	}
	if w != 0 {
		goto t
	}
u:
	as = -1
	if l1 == 0 {
		A = as
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	A = as
f:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == -1 {
		goto a
	}
	R = l0 + 16
	bn = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(o) < uint32(bn) {
		goto v
	}
	g = 0
w:
	if g != 0 {
		goto x
	}
y:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if B == 0 {
		goto d
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1032)))
	if br&8 == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)+2024))
	if at != 0 {
		goto z
	}
	bu = *(*int32)(unsafe.Add(a, _consts[101]))
	if bu <= 0 {
		goto d
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn21522(m, B, 8430585, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
d:
	Fn21994(m, R, o)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
a:
	m.G0 = b - -64
	return
k:
	if l1 != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
B:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	goto C
l:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	D = p
	E = aI + p<<3
	F = 0 - p<<6
D:
	ay = *(*int64)(unsafe.Add(a, uint32(E)))
	if ay != 0 {
		goto E
	}
	V = D + 1
	if U != V {
		D = V
		E = E + 8
		F = F + -64
		goto D
	}
	goto m
E:
	W = D
	X = base.I32_wrap_i64(base.I64_ctz(ay)) - F
	Y = 1
	goto n
o:
	Z = l0 + 36
	G = l0 + 16
F:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(q) < uint32(aJ) {
		goto G
	}
	H = 0
H:
	if H != 0 {
		goto I
	}
J:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r == 0 {
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1032)))
	if aN&8 == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)+2024))
	if aa != 0 {
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[101]))
	if aQ <= 0 {
		goto e
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	Fn21522(m, r, 8430585, h+-16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
e:
	Fn21994(m, G, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if s == 0 {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1032)))
	if aT&8 == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)+2024))
	if ab != 0 {
		goto M
	}
	aW = *(*int32)(unsafe.Add(a, _consts[101]))
	if aW <= 0 {
		goto c
	}
N:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn21522(m, s, 8882033, h+-32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ah = int32(uint32(ag) >> 6)
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(ah) < uint32(a7) {
		goto O
	}
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J = 0
	aj = -1
	K = a9 + 1
	l = int32(uint32(K) >> 6)
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(L) <= uint32(l) {
		t = aj
		u = J
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int64)(unsafe.Add(a, uint32(ak+l<<3)))
	aA = int64(uint64(bI) >> (uint(base.I64_extend_i32_u(K)) % 64))
	if aA == 0 {
		goto Q
	}
	ao = K + base.I32_wrap_i64(base.I64_ctz(aA))
R:
	t = ao
	u = 1
g:
	*(*int32)(unsafe.Add(a, uint32(h+-4))) = t
	if u != 0 {
		goto F
	}
	goto p
S:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = int32(uint32(ac) >> 6)
	aZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if uint32(ad) < uint32(aZ) {
		goto T
	}
	ae = 0
U:
	if ae == 0 {
		goto c
	}
	if l1 != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto a
G:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+q<<2)))
	H = aL
	goto H
I:
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if aM == -1059136595 {
		goto S
	}
	goto J
K:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aO <= 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, _consts[101]))
	if 0 < aP {
		goto L
	}
	goto e
b:
	return
M:
	aU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aU <= 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, _consts[101]))
	if 0 < aV {
		goto N
	}
	goto c
T:
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	bD = *(*int64)(unsafe.Add(a, uint32(a0+ad<<3)))
	ae = base.I32_wrap_i64(int64(uint64(bD)>>(uint(base.I64_extend_i32_u(ac))%64))) & 1
	goto U
V:
	I = l0 + 192
	a1 = m.G0
	d = a1 - 32
	m.G0 = d
	a2 = Fn27772(m, 24459136, d+16)
	a = m.M
	if a2 == 0 {
		goto X
	}
	a5 = Fn27771(m, d)
	a = m.M
	bF = *(*int64)(unsafe.Add(a, uint32(d)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	az = bF
	af = a6
Y:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(I))) = az
	m.G0 = d + 32
	bG = Fn22202(m, I, l0+216)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l1))) = bG
	goto W
X:
	bE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a4 = base.I32_div_s(a3, int32(1000))
	az = bE
	af = a4
	goto Y
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = a8 + ah<<3
	bH = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = bH & base.I64_rotl(int64(-2), base.I64_extend_i32_u(ag))
	goto P
Z:
	N = l<<3 + ak + 8
	O = al << 6
	am = al + L
aa:
	aB = *(*int64)(unsafe.Add(a, uint32(N)))
	if aB == 0 {
		goto ab
	}
	ao = base.I32_wrap_i64(base.I64_ctz(aB)) - O
	goto R
Q:
	if l == L-1 {
		t = aj
		u = J
		goto g
	}
	al = l ^ -1
	goto Z
ab:
	an = am - 1
	if an != 0 {
		N = N + 8
		O = O + -64
		am = an
		goto aa
	}
	t = -1
	u = J
	goto g
q:
	bJ = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bd = base.I32_div_s(bc, int32(1000))
	aC = bJ
	ap = bd
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	bL = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if bL == int64(-9223372036854775807-1) {
		z = j + 8
		f = x
		goto h
	}
	k = x
	y = j + 8
ac:
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == 0 {
		goto ad
	}
	bM = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if bM == int64(-9223372036854775807-1) {
		goto ae
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if bi != 0 {
		n = i
		goto i
	}
	z = y
	f = i
h:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(z))) = bk
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(P))) = f
	aq = l0 + 216
	bO = *(*int64)(unsafe.Add(a, uint32(v)))
	bP = *(*int64)(unsafe.Add(a, uint32(aq)))
	S = bO - bP
	if 9223372036853 < S {
		goto af
	}
	if S < -9223372036853 {
		goto ag
	}
	bQ = int64(*(*int32)(unsafe.Add(a, uint32(v)+8)))
	bR = int64(*(*int32)(unsafe.Add(a, uint32(aq)+8)))
	T = bQ + S*1000000 - bR
j:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	aD = *(*int64)(unsafe.Add(a, uint32(ar)+16))
	if w != 0 {
		goto ah
	}
ai:
	C = aD - T
	if l1 != 0 {
		goto aj
	}
ak:
	if C <= 0 {
		goto al
	}
	if C <= 0 {
		goto am
	}
	bS = base.I64_rem_u_s(C, int64(1000))
	aE = base.I64_extend_i32_u(base.B2i32(bS != 0))
an:
	bT = base.I64_div_s(C, int64(1000))
	aF = aE + bT
	if 2147483647 <= aF {
		goto ao
	}
	aG = aF
ap:
	A = base.I32_wrap_i64(aG)
	goto f
aq:
	z = n
	f = Q
	goto h
ad:
	z = y
	f = k
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	bN = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	if bN != int64(-9223372036854775807-1) {
		k = Q
		y = n
		goto ac
	}
	goto aq
ae:
	n = k
	goto i
af:
	T = 9223372036854775807
	goto j
ag:
	T = int64(-9223372036854775807 - 1)
	goto j
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	goto ai
aj:
	*(*int64)(unsafe.Add(a, uint32(l1))) = aD
	goto ak
al:
	A = 0
	goto f
am:
	aE = 0
	goto an
ao:
	aG = 2147483647
	goto ap
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = -1
	goto u
ar:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1032)))
	if bx&8 == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+2024))
	if au != 0 {
		goto as
	}
	bA = *(*int32)(unsafe.Add(a, _consts[102]))
	if bA <= 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1868)))
	if 12 <= uint32(aw) {
		goto a
	}
	ax = aw
at:
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB
	Fn21520(m, g, ax, 8529134, h+-48)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	goto a
v:
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+o<<2)))
	g = bp
	goto w
x:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if bq == -1059136595 {
		goto ar
	}
	goto y
z:
	bs = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bs <= 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, _consts[101]))
	if 0 < bt {
		goto A
	}
	goto d
as:
	by = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if by <= 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[102]))
	if bz <= 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1868)))
	if uint32(av) <= 11 {
		ax = av
		goto at
	}
	goto a
	goto a
}
func Fn22742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aI, l, f, aJ, b, n, A, e, c, B, C, o, aK, aL, aM, aN int32
	var aO, aP, k, aQ, D, p, aR, E, q, aS, aT, F, aU, G, H, aV int32
	var I, J, K, r, d, aW, g, L, h, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, N, O int32
	var a5, i, a6, j, P, a7, Q, R, a8, S, a9, T, s, U, ba, V float32
	var bb, W, X, bc, Y, bd, Z, aa, t, ab, ac, ad, ae, af, ag, ah float32
	var u, ai, v, aj, ak, al, be, am, an, ao, ap, aq, w, ar, as, at float32
	var au, av, aw, ax, x, ay, az, aA, aB, aC, aD, aE, y, aF, z, aG float32
	var aH float32
	aI = m.G0
	l = aI - 256
	m.G0 = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	n = 0
	A = 9
b:
	e = n + aJ
	c = n + l
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b+16))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	if B|C != 0 {
		k = C
		goto a
	}
	o = 0
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(b+48))))
	if aK != 0 {
		k = o
		goto a
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b - -64))))
	if aL != 0 {
		k = o
		goto a
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b+80))))
	if aM != 0 {
		k = o
		goto a
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b+96))))
	if aN != 0 {
		k = o
		goto a
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(b+112))))
	if aO != 0 {
		k = o
		goto a
	}
	a5 = *(*float32)(unsafe.Add(a, uint32(e)))
	aP = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	i = base.F32_mul(base.F32_mul(a5, float32(0.125)), base.F32_convert_i32_s(aP))
	*(*float32)(unsafe.Add(a, uint32(c))) = i
	*(*float32)(unsafe.Add(a, uint32(c+192))) = i
	*(*float32)(unsafe.Add(a, uint32(c+160))) = i
	*(*float32)(unsafe.Add(a, uint32(c+128))) = i
	*(*float32)(unsafe.Add(a, uint32(c+96))) = i
	*(*float32)(unsafe.Add(a, uint32(c - -64))) = i
	*(*float32)(unsafe.Add(a, uint32(c+32))) = i
	al = i
	I = 224
c:
	*(*float32)(unsafe.Add(a, uint32(l+(I+n)))) = al
	J = 1
	K = A - J
	if uint32(J) < uint32(K) {
		b = b + 2
		n = n + 4
		A = K
		goto b
	}
	r = 0
	d = l
d:
	aW = *(*int32)(unsafe.Add(a, uint32(r+l3)))
	g = aW + l4
	be = *(*float32)(unsafe.Add(a, uint32(d)))
	am = base.F32_add(be, float32(128.5))
	an = *(*float32)(unsafe.Add(a, uint32(d+16)))
	ao = base.F32_add(am, an)
	ap = *(*float32)(unsafe.Add(a, uint32(d+8)))
	aq = *(*float32)(unsafe.Add(a, uint32(d+24)))
	w = base.F32_add(ap, aq)
	ar = base.F32_add(ao, w)
	as = *(*float32)(unsafe.Add(a, uint32(d+20)))
	at = *(*float32)(unsafe.Add(a, uint32(d+12)))
	au = base.F32_add(as, at)
	L = 4
	av = *(*float32)(unsafe.Add(a, uint32(d+L)))
	aw = *(*float32)(unsafe.Add(a, uint32(d+28)))
	ax = base.F32_add(av, aw)
	x = base.F32_add(au, ax)
	h = 1023
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f32_s(base.F32_add(ar, x))&h))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f32_s(base.F32_sub(ar, x))&h))))
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(aY)
	ay = base.F32_sub(am, an)
	az = float32(1.4142135)
	aA = base.F32_sub(base.F32_mul(base.F32_sub(ap, aq), az), w)
	aB = base.F32_add(ay, aA)
	aC = base.F32_sub(as, at)
	aD = base.F32_sub(av, aw)
	aE = base.F32_mul(base.F32_add(aC, aD), float32(1.847759))
	y = base.F32_sub(base.F32_add(aE, base.F32_mul(aC, float32(-2.613126))), x)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f32_s(base.F32_add(aB, y))&h))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f32_s(base.F32_sub(aB, y))&h))))
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(a0)
	aF = base.F32_sub(ay, aA)
	z = base.F32_sub(base.F32_mul(base.F32_sub(ax, au), az), y)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f32_s(base.F32_add(aF, z))&h))))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f32_s(base.F32_sub(aF, z))&h))))
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(a2)
	aG = base.F32_sub(ao, w)
	aH = base.F32_sub(base.F32_add(aE, base.F32_mul(aD, float32(-1.0823922))), z)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f32_s(base.F32_add(aG, aH))&h))))
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f32_s(base.F32_sub(aG, aH))&h))))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(a4)
	N = 32
	O = r + L
	if O != N {
		r = O
		d = d + N
		goto d
	}
	m.G0 = l + 256
	return
a:
	a6 = *(*float32)(unsafe.Add(a, uint32(e)))
	j = float32(0.125)
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	P = base.F32_mul(base.F32_mul(a6, j), base.F32_convert_i32_s(aQ))
	D = 128
	a7 = *(*float32)(unsafe.Add(a, uint32(e+D)))
	p = -64
	aR = int32(*(*int16)(unsafe.Add(a, uint32(b-p))))
	Q = base.F32_mul(base.F32_mul(a7, j), base.F32_convert_i32_s(aR))
	R = base.F32_add(P, Q)
	a8 = *(*float32)(unsafe.Add(a, uint32(e-p)))
	S = base.F32_mul(base.F32_mul(a8, j), base.F32_convert_i32_s(base.I32_extend16_s(k)))
	E = 192
	a9 = *(*float32)(unsafe.Add(a, uint32(e+E)))
	q = 96
	aS = int32(*(*int16)(unsafe.Add(a, uint32(b+q))))
	T = base.F32_mul(base.F32_mul(a9, j), base.F32_convert_i32_s(aS))
	s = base.F32_add(S, T)
	U = base.F32_add(R, s)
	ba = *(*float32)(unsafe.Add(a, uint32(e+q)))
	aT = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
	V = base.F32_mul(base.F32_mul(ba, j), base.F32_convert_i32_s(aT))
	F = 160
	bb = *(*float32)(unsafe.Add(a, uint32(e+F)))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
	W = base.F32_mul(base.F32_mul(bb, j), base.F32_convert_i32_s(aU))
	X = base.F32_add(V, W)
	G = 32
	bc = *(*float32)(unsafe.Add(a, uint32(e+G)))
	Y = base.F32_mul(base.F32_mul(bc, j), base.F32_convert_i32_s(base.I32_extend16_s(B)))
	H = 224
	bd = *(*float32)(unsafe.Add(a, uint32(e+H)))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
	Z = base.F32_mul(base.F32_mul(bd, j), base.F32_convert_i32_s(aV))
	aa = base.F32_add(Y, Z)
	t = base.F32_add(X, aa)
	*(*float32)(unsafe.Add(a, uint32(c))) = base.F32_add(U, t)
	*(*float32)(unsafe.Add(a, uint32(c+H))) = base.F32_sub(U, t)
	ab = base.F32_sub(P, Q)
	ac = float32(1.4142135)
	ad = base.F32_sub(base.F32_mul(base.F32_sub(S, T), ac), s)
	ae = base.F32_add(ab, ad)
	af = base.F32_sub(W, V)
	ag = base.F32_sub(Y, Z)
	ah = base.F32_mul(base.F32_add(af, ag), float32(1.847759))
	u = base.F32_sub(base.F32_add(ah, base.F32_mul(af, float32(-2.613126))), t)
	*(*float32)(unsafe.Add(a, uint32(c+E))) = base.F32_sub(ae, u)
	*(*float32)(unsafe.Add(a, uint32(c+G))) = base.F32_add(ae, u)
	ai = base.F32_sub(ab, ad)
	v = base.F32_sub(base.F32_mul(base.F32_sub(aa, X), ac), u)
	*(*float32)(unsafe.Add(a, uint32(c+F))) = base.F32_sub(ai, v)
	*(*float32)(unsafe.Add(a, uint32(c-p))) = base.F32_add(ai, v)
	aj = base.F32_sub(R, s)
	ak = base.F32_sub(base.F32_add(ah, base.F32_mul(ag, float32(-1.0823922))), v)
	*(*float32)(unsafe.Add(a, uint32(c+q))) = base.F32_add(aj, ak)
	al = base.F32_sub(aj, ak)
	I = D
	goto c
}
func Fn22816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, V, W, c, b, X, A, B, C, D, E, Y, Z, aa, ab, ac int32
	var r, F, ad, ae, G, af, H, I, ag, ah, ai, aj, d, ak, e, f int32
	var s, t, j, J, K, k, L, N, O, P, l, n, o, u, Q, R int32
	var S, h, i, T, v, w, p, q, x, U, y, z, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	g = 0
	V = m.G0
	m.G0 = V - 32
	W = m.G0
	if W < g {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	b = *(*int32)(unsafe.Add(a, uint32(c)+28))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if X == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 2
	if l1 != 0 {
		goto b
	}
	A = 15477
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15478
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if B <= 0 {
		goto g
	}
	if uint32(B) < 4097 {
		goto h
	}
	C = 4096
	D = 57
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.T0[Z].(func(*base.Module, int32))(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ab != 2 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	r = ac*12 + 24
	F = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if F == 0 {
		goto k
	}
	H = F
l:
	if r != 0 {
		goto m
	}
n:
	I = 40
	ag = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ag != 0 {
		y = g
		z = I
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	d = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 32764)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+44)) = d + 16380
	e = -3
	f = 0
	s = g
	t = g
o:
	j = d + s
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103]))) = f
	J = 2
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104]))) = f + J
	K = 1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105]))) = f + K
	k = d + t
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106]))) = e + J
	L = 3
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103]))) = e + L
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107]))) = e + K
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108]))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109]))) = f + L
	N = 16
	O = 4
	P = f + O
	if P != 256 {
		e = e - O
		f = P
		s = s + N
		t = t - N
		goto o
	}
	l = 256
	n = -256
	o = d + 15352
	u = 0
p:
	Q = d + u
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[110]))) = l
	*(*int32)(unsafe.Add(a, uint32(o+4))) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[111]))) = l
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	R = 8
	S = 1
	h = n - S
	i = l + S
	T = u + R
	if T != 2048 {
		l = i
		n = h
		o = o - R
		u = T
		goto p
	}
	v = 13312
	w = 0
q:
	p = d + w
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112]))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113]))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114]))) = i
	q = d + v
	*(*int32)(unsafe.Add(a, uint32(q-8))) = h
	*(*int32)(unsafe.Add(a, uint32(q-4))) = h
	*(*int32)(unsafe.Add(a, uint32(q-12))) = h
	x = 16
	*(*int32)(unsafe.Add(a, uint32(q-x))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115]))) = i
	U = v - x
	if U != 0 {
		v = U
		w = w + x
		goto q
	}
	y = g
	z = I
c:
	*(*int32)(unsafe.Add(a, uint32(c+z))) = y
j:
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if al != 0 {
		goto r
	}
s:
	aS = m.G0
	m.G0 = aS + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15479
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 15480
	y = 1
	z = 32
	goto c
e:
	if l1 != 0 {
		goto b
	}
	A = 15476
	goto f
g:
	C = 1
	D = 56
	goto i
a:
	return
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	G = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, r)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	H = G
	goto l
m:
	base.MemoryFill(m, H, int32(0), r)
	goto n
r:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryFill(m, am, int32(0), int32(4096))
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryFill(m, an, int32(0), int32(4096))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryFill(m, ao, int32(0), int32(4096))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryFill(m, ap, int32(0), int32(4096))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryFill(m, aq, int32(0), int32(4096))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryFill(m, ar, int32(0), int32(4096))
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryFill(m, as, int32(0), int32(4096))
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryFill(m, at, int32(0), int32(4096))
	au = *(*int32)(unsafe.Add(a, uint32(b)+32))
	base.MemoryFill(m, au, int32(0), int32(4096))
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	base.MemoryFill(m, av, int32(0), int32(4096))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	base.MemoryFill(m, aw, int32(0), int32(4096))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	base.MemoryFill(m, ax, int32(0), int32(4096))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+48))
	base.MemoryFill(m, ay, int32(0), int32(4096))
	az = *(*int32)(unsafe.Add(a, uint32(b)+52))
	base.MemoryFill(m, az, int32(0), int32(4096))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	base.MemoryFill(m, aA, int32(0), int32(4096))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	base.MemoryFill(m, aB, int32(0), int32(4096))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	base.MemoryFill(m, aC, int32(0), int32(4096))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	base.MemoryFill(m, aD, int32(0), int32(4096))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	base.MemoryFill(m, aE, int32(0), int32(4096))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	base.MemoryFill(m, aF, int32(0), int32(4096))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	base.MemoryFill(m, aG, int32(0), int32(4096))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	base.MemoryFill(m, aH, int32(0), int32(4096))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	base.MemoryFill(m, aI, int32(0), int32(4096))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	base.MemoryFill(m, aJ, int32(0), int32(4096))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	base.MemoryFill(m, aK, int32(0), int32(4096))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	base.MemoryFill(m, aL, int32(0), int32(4096))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	base.MemoryFill(m, aM, int32(0), int32(4096))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	base.MemoryFill(m, aN, int32(0), int32(4096))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+112))
	base.MemoryFill(m, aO, int32(0), int32(4096))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	base.MemoryFill(m, aP, int32(0), int32(4096))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	base.MemoryFill(m, aQ, int32(0), int32(4096))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	base.MemoryFill(m, aR, int32(0), int32(4096))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	goto s
}
func Fn22840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, ab, ac, e, ad, s, ae, af, ag, ah, t, ai, aj, ak, u, n int32
	var j, v, al, am, an, ao, f, o, ap, aq, ar, as, w, x, at, au int32
	var y, av, z, aw, ax, ay, A, B, k, az, C, D, aA, aB, i, h int32
	var p, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, E, b, aN, aO int32
	var F, aP, aQ, G, aR, aS, H, aT, aU, I, aV, aW, J, aX, aY, K int32
	var aZ, a0, L, a1, a2, N, a3, a4, O, a5, a6, P, a7, a8, Q, a9 int32
	var ba, R, bb, bc, S, bd, be, d, c, q, T, bf, bg, U, V, W int32
	var l, bh, X, Y, bi, bj, bk, Z, bl, bm, aa, bn int32
	var g int64
	r = 0
	ab = m.G0
	m.G0 = ab - 32
	ac = m.G0
	if ac < r {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if ad != 0 {
		goto i
	}
j:
	av = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if av == -1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if aw < z {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	A = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	B = e + A<<2 + 132
	k = z
k:
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 3
	D = az + k*C
	aA = Fn22844(m, l0, D-C)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto c
	}
	i = D - 1
	h = k
	p = k<<2 + 23883680
l:
	aC = Fn22844(m, l0, i-1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto m
	}
	aF = Fn22844(m, l0, e+196)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn22844(m, l0, i)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto n
	}
	aJ = Fn22844(m, l0, i)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto o
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0+A+260))))
	if aM < h {
		goto p
	}
	E = 189
q:
	b = aL + E
	aN = Fn22844(m, l0, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		d = b
		c = 2
		goto b
	}
	F = b + 1
	aP = Fn22844(m, l0, F)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto r
	}
	G = b + 2
	aR = Fn22844(m, l0, G)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto s
	}
	H = b + 3
	aT = Fn22844(m, l0, H)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		goto t
	}
	I = b + 4
	aV = Fn22844(m, l0, I)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto u
	}
	J = b + 5
	aX = Fn22844(m, l0, J)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto v
	}
	K = b + 6
	aZ = Fn22844(m, l0, K)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto w
	}
	L = b + 7
	a1 = Fn22844(m, l0, L)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto x
	}
	N = b + 8
	a3 = Fn22844(m, l0, N)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		goto y
	}
	O = b + 9
	a5 = Fn22844(m, l0, O)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		goto z
	}
	P = b + 10
	a7 = Fn22844(m, l0, P)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto A
	}
	Q = b + 11
	a9 = Fn22844(m, l0, Q)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		goto B
	}
	R = b + 12
	bb = Fn22844(m, l0, R)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto C
	}
	S = b + 13
	bd = Fn22844(m, l0, S)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto d
	}
	d = S
	c = 16384
b:
	q = int32(uint32(c) >> 1)
	T = c
D:
	bf = Fn22844(m, l0, d+14)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto E
	}
	U = 0
F:
	V = U | T
	W = int32(uint32(q) >> 1)
	if W != 0 {
		q = W
		T = V
		goto D
	}
	l = V
e:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	X = 1
	if aF != 0 {
		goto G
	}
	Y = l + X
H:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	bj = Y << (uint(bi) % 32)
	*(*uint16)(unsafe.Add(a, uint32(ax+bh<<(uint(X)%32)))) = uint16(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if h < bk {
		k = h + 1
		goto k
	}
c:
	aa = 1
I:
	bn = m.G0
	m.G0 = bn + 32
	return aa
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if s != 0 {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ag = m.T0[af].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto K
	}
L:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < ak {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = -16
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	y = au
O:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = y - 1
	goto j
J:
	y = s
	goto O
a:
	return 0
K:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 24
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[ai].(func(*base.Module, int32))(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto L
M:
	u = r
	n = l0 + 332
	j = e + 48
P:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if al != 0 {
		goto Q
	}
R:
	ao = *(*int32)(unsafe.Add(a, uint32(v)+20))
	f = *(*int32)(unsafe.Add(a, uint32(e+68+ao<<2)))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(f))) = g
	o = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j-16))) = o
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if ap == o {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if aq == 0 {
		goto g
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(v)+24))
	as = *(*int32)(unsafe.Add(a, uint32(e+132+ar<<2)))
	base.MemoryFill(m, as, int32(0), int32(256))
g:
	w = 4
	x = u + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if x < at {
		u = x
		n = n + w
		j = j + w
		goto P
	}
	goto N
Q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if am != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if an != 0 {
		goto g
	}
	goto R
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = 126
	bl = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	m.T0[bl].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = -1
	aa = 1
	goto I
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if h < aE {
		i = i + 3
		h = h + 1
		p = p + 4
		goto l
	}
	goto d
n:
	l = 0
	goto e
o:
	l = 1
	goto e
p:
	E = 217
	goto q
r:
	d = F
	c = 4
	goto b
s:
	d = G
	c = 8
	goto b
t:
	d = H
	c = 16
	goto b
u:
	d = I
	c = 32
	goto b
v:
	d = J
	c = 64
	goto b
w:
	d = K
	c = 128
	goto b
x:
	d = L
	c = 256
	goto b
y:
	d = N
	c = 512
	goto b
z:
	d = O
	c = 1024
	goto b
A:
	d = P
	c = 2048
	goto b
B:
	d = Q
	c = 4096
	goto b
C:
	d = R
	c = 8192
	goto b
E:
	U = q
	goto F
G:
	Y = l ^ -1
	goto H
}
func Fn23473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var az, bA, b, bB, aA, o, aB, bC, z, bD, A, bE, bF, B, bG, bH int32
	var aC, l, n, C, D, bI, e, bJ, aD, E, p, F, aE, aF, aG, G int32
	var aH, H, I, bK, bL, bM, bN, bO, bP, aI, J, q, bQ, K, bR, f int32
	var bS, aJ, L, r, aK, aL, N, aM, aN, aO, O, aP, P, Q, bT, bU int32
	var bV, bW, bX, bY, bZ, aQ, b0, b1, b2, b3, b4, aR, aS, b5, aT, R int32
	var S, aU, b6, g, b7, aV, T, s, aW, aX, U, aY, V, aZ, W, X int32
	var b8, b9, ca, cb, cc, cd, ce, Y, Z, cf, h, cg, a0, aa, t, a1 int32
	var a2, ab, a3, a4, a5, ac, a6, ad, ae, ch, ci, cj, ck, cl, cm, cn int32
	var co, cp, c, cq, a7, a8, cr, i, a9, af, cs, ba, bb, ag, ah, bc int32
	var bd, ct, cu, cv, cw, d, be, bf, bg, bh, bi, ai, u, bj, cx, v int32
	var bk, cy, aj, bl, bm, bn, w, cz, cA, ak, al, am, cB, j, cC, bo int32
	var an, x, ao, bp, bq, br, ap, bs, aq, ar, cD, cE, cF, cG, cH, cI int32
	var bt, as, at, bu, cJ, k, cK, bv, au, y, bw, bx, av, by, aw, bz int32
	var ax, ay, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, cX, cY, cZ int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bK, bM, bO, bT, bW, bY, b1, b8, cb, cd, ch, cj, cl, co, cD, cF
	_, _, _, _, _ = cH, cL, cO, cQ, cS
	az = 0
	bA = m.G0
	b = bA - 144
	m.G0 = b
	bB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if az < bB {
		goto b
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	o = base.I32_extend16_s(aA)
	aB = aA & 17
	if aB != 0 {
		z = az
		goto c
	}
	if o&2 != 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	z = bC
c:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o < 0 {
		goto n
	}
	A = o >> 5
o:
	if A != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
b:
	m.G0 = b + 144
	return
m:
	z = l1 + 10
	goto c
r:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	if aB != 0 {
		B = 0
		goto d
	}
	if o&2 != 0 {
		B = l1 + 10
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	B = bF
d:
	Fn26026(m, b+72, B, A, b+136, 2)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = bH + 4
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if l <= n {
		goto s
	}
	Y = b + 72
	Z = l - n
	cf = m.G0
	h = cf - 16
	m.G0 = h
	cg = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	aa = base.I32_extend16_s(a0)
	if aa < 0 {
		goto t
	}
	t = aa >> 5
u:
	if n < t {
		goto v
	}
	a1 = t
w:
	a2 = 0
	if a2 <= n {
		goto x
	}
	ab = a2
y:
	if a0&17 == 0 {
		goto z
	}
A:
	ad = -2
	ae = b + 78
e:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae + ab<<1
	ch = Fn26703(m, b+8, 0, h+12, ad)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ci
	m.G0 = h + 16
	cj = Fn23281(m, aC, 0, b+8, 48, l4)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = Fn26714(m, b+8)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	co = Fn23281(m, cn+4, 0, l2, 49, l4)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if a7 < 0 {
		goto B
	}
	a8 = a7 >> 5
C:
	cr = *(*int32)(unsafe.Add(a, uint32(l4)))
	if cr <= 0 {
		goto D
	}
E:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = b + 72
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cB = m.G0
	j = cB - 16
	m.G0 = j
	cC = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+4)))
	an = base.I32_extend16_s(bo)
	if an < al {
		goto F
	}
	x = an >> 5
G:
	if al < x {
		goto H
	}
	ao = x
I:
	if bo&17 == 0 {
		goto J
	}
K:
	aq = -2
	ar = b + 78
f:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ar + ao<<1
	cD = Fn26703(m, b+8, 0, j+12, aq)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cE
	m.G0 = j + 16
	cF = Fn23281(m, cA+4, 0, b+8, 48, l4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn26714(m, b+8)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = b + 72
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bu = 2147483647
	cJ = m.G0
	k = cJ - 16
	m.G0 = k
	cK = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(as)+4)))
	au = base.I32_extend16_s(bv)
	if au < 0 {
		goto L
	}
	y = au >> 5
M:
	if at < y {
		goto N
	}
	bw = y
O:
	bx = 0
	if bx <= at {
		goto P
	}
	av = bx
Q:
	if bv&17 == 0 {
		goto R
	}
S:
	ax = -2
	ay = b + 78
g:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ay + av<<1
	cL = Fn26703(m, b+8, 0, k+12, ax)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cM
	m.G0 = k + 16
	cN = *(*int32)(unsafe.Add(a, uint32(bt)+132))
	cO = Fn23281(m, bt+4, cN, b+8, 48, l4)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn26714(m, b+8)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
T:
	cS = Fn26714(m, b+72)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
n:
	A = bD
	goto o
p:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if bE == 2 {
		goto r
	}
	goto q
a:
	return
s:
	C = b + 72
	D = 0
	bI = m.G0
	e = bI - 16
	m.G0 = e
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	E = base.I32_extend16_s(aD)
	if E < D {
		goto U
	}
	p = E >> 5
V:
	if D < p {
		goto W
	}
	F = p
X:
	if aD&17 == 0 {
		goto Y
	}
Z:
	H = -2
	I = b + 78
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I + F<<1
	bK = Fn26703(m, b+8, 0, e+12, H)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bL
	m.G0 = e + 16
	bM = Fn23281(m, aC, 0, b+8, 48, l4)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn26714(m, b+8)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = b + 72
	q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	K = bQ - q
	bR = m.G0
	f = bR - 16
	m.G0 = f
	bS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	L = base.I32_extend16_s(aJ)
	if L < 0 {
		goto aa
	}
	r = L >> 5
ab:
	if q < r {
		goto ac
	}
	aK = r
ad:
	aL = 0
	if aL <= q {
		goto ae
	}
	N = aL
af:
	if aJ&17 == 0 {
		goto ag
	}
ah:
	P = -2
	Q = b + 78
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q + N<<1
	bT = Fn26703(m, b+8, 0, f+12, P)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bU
	m.G0 = f + 16
	bV = *(*int32)(unsafe.Add(a, uint32(aI)+132))
	bW = Fn23281(m, aI+4, bV, b+8, 48, l4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn26714(m, b+8)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)+132))
	b1 = Fn23281(m, aQ+4, b0, l2, 49, l4)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aR < 0 {
		goto ai
	}
	aS = aR >> 5
aj:
	Fn23300(m, b3, 4099, l3, -1, aS, l4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = b + 72
	S = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aU = 2147483647
	b6 = m.G0
	g = b6 - 16
	m.G0 = g
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	T = base.I32_extend16_s(aV)
	if T < 0 {
		goto ak
	}
	s = T >> 5
al:
	if S < s {
		goto am
	}
	aW = s
an:
	aX = 0
	if aX <= S {
		goto ao
	}
	U = aX
ap:
	if aV&17 == 0 {
		goto aq
	}
ar:
	W = -2
	X = b + 78
j:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X + U<<1
	b8 = Fn26703(m, b+8, 0, g+12, W)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b9
	m.G0 = g + 16
	ca = *(*int32)(unsafe.Add(a, uint32(aT)+132))
	cb = Fn23281(m, aT+4, ca, b+8, 48, l4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = Fn26714(m, b+8)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto T
U:
	p = bJ
	goto V
W:
	F = D
	goto X
Y:
	aE = p - F
	if l < aE {
		goto as
	}
	aF = aE
at:
	aG = 0
	if aG <= l {
		goto au
	}
	G = aG
av:
	if E&2 != 0 {
		goto aw
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aH != 0 {
		H = G
		I = aH
		goto h
	}
	goto Z
as:
	aF = l
	goto at
au:
	G = aF
	goto av
aw:
	H = G
	I = b + 78
	goto h
aa:
	r = bS
	goto ab
ac:
	aK = q
	goto ad
ae:
	N = aK
	goto af
ag:
	aM = r - N
	if K < aM {
		goto ax
	}
	aN = aM
ay:
	aO = 0
	if aO <= K {
		goto az
	}
	O = aO
aA:
	if L&2 != 0 {
		goto aB
	}
	aP = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if aP != 0 {
		P = O
		Q = aP
		goto i
	}
	goto ah
ax:
	aN = K
	goto ay
az:
	O = aN
	goto aA
aB:
	P = O
	Q = b + 78
	goto i
ai:
	aS = b4
	goto aj
ak:
	s = b7
	goto al
am:
	aW = S
	goto an
ao:
	U = aW
	goto ap
aq:
	aY = s - U
	if aU < aY {
		goto aC
	}
	V = aY
aD:
	if T&2 != 0 {
		goto aE
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if aZ != 0 {
		W = V
		X = aZ
		goto j
	}
	goto ar
aC:
	V = aU
	goto aD
aE:
	W = V
	X = b + 78
	goto j
t:
	t = cg
	goto u
v:
	a1 = n
	goto w
x:
	ab = a1
	goto y
z:
	a3 = t - ab
	if Z < a3 {
		goto aF
	}
	a4 = a3
aG:
	a5 = 0
	if a5 <= Z {
		goto aH
	}
	ac = a5
aI:
	if aa&2 != 0 {
		goto aJ
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if a6 != 0 {
		ad = ac
		ae = a6
		goto e
	}
	goto A
aF:
	a4 = Z
	goto aG
aH:
	ac = a4
	goto aI
aJ:
	ad = ac
	ae = b + 78
	goto e
B:
	a8 = cq
	goto C
D:
	i = *(*int32)(unsafe.Add(a, uint32(c)+144))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if i == a9 {
		goto aK
	}
	d = a9
aL:
	if d <= 0 {
		goto k
	}
	if d&1 != 0 {
		goto aM
	}
	ai = d
aN:
	if d == 1 {
		goto k
	}
	u = ai<<4 - 16
	bj = ai + 2
aO:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+140))
	v = cx + u
	cW = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(v+24))) = cW
	bk = 16
	cX = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(v+bk))) = cX
	cy = *(*int32)(unsafe.Add(a, uint32(c)+140))
	aj = cy + u
	bl = aj - bk
	cY = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(bl)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = cZ
	bm = 2
	bn = bj - bm
	if bm < bn {
		u = u - 32
		bj = bn
		goto aO
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(w))) = 4099
	cz = *(*int32)(unsafe.Add(a, uint32(c)+280))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = cz + 1
aP:
	goto E
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto aP
aK:
	if i <= 0 {
		goto l
	}
	af = Fn25472(m, i<<5)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if af == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if i < bb {
		goto aQ
	}
	ag = bb
aR:
	ah = i << 1
	if ag < ah {
		goto aS
	}
	bc = ah
aT:
	bd = bc << 4
	if bd != 0 {
		goto aU
	}
aV:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+148)))
	if ct != 0 {
		goto aW
	}
aX:
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = af
	cw = *(*int32)(unsafe.Add(a, uint32(c)+280))
	d = cw
	goto aL
aQ:
	ag = i
	goto aR
aS:
	bc = ag
	goto aT
aU:
	base.MemoryCopy(m, af, ba, bd)
	goto aV
aW:
	Fn25474(m, ba)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto aX
aM:
	be = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bf = 4
	bg = be + d<<(uint(bf)%32)
	bh = d - 1
	bi = be + bh<<(uint(bf)%32)
	cU = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(bg))) = cV
	ai = bh
	goto aN
F:
	x = cC
	goto G
H:
	ao = al
	goto I
J:
	bp = x - ao
	if am < bp {
		goto aY
	}
	bq = bp
aZ:
	br = 0
	if br <= am {
		goto a0
	}
	ap = br
a1:
	if an&2 != 0 {
		goto a2
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if bs != 0 {
		aq = ap
		ar = bs
		goto f
	}
	goto K
aY:
	bq = am
	goto aZ
a0:
	ap = bq
	goto a1
a2:
	aq = ap
	ar = b + 78
	goto f
L:
	y = cK
	goto M
N:
	bw = at
	goto O
P:
	av = bw
	goto Q
R:
	by = y - av
	if bu < by {
		goto a3
	}
	aw = by
a4:
	if au&2 != 0 {
		goto a5
	}
	bz = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if bz != 0 {
		ax = aw
		ay = bz
		goto g
	}
	goto S
a3:
	aw = bu
	goto a4
a5:
	ax = aw
	ay = b + 78
	goto g
}
func Fn25132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, aX, aY, ag, n, ah, s, aZ, W, a0, D, X, ai, h, e int32
	var aj, a1, Y, ak, a2, al, a3, a4, a5, t, am, an, j, k, b, a6 int32
	var a7, ao, ap, aq, u, f, v, a8, a9, ba, bb, bc, bd, be, K, E int32
	var bf, Z, bg, w, bh, bi, ar, x, bj, bk, y, bl, bm, bn, bo, bp int32
	var bq, L, br, o, as, at, bs, bt, bu, bv, au, av, aw, ax, ay, bw int32
	var F, p, az, N, O, bx, aA, aB, q, aC, aD, G, l, c, by, bz int32
	var aE, aF, aG, P, g, z, bA, bB, bC, bD, bE, bF, bG, Q, H, bH int32
	var aa, bI, A, bJ, bK, aH, B, bL, bM, C, bN, bO, bP, bQ, bR, bS int32
	var R, bT, r, aI, aJ, bU, bV, bW, bX, aK, aL, aM, aN, aO, bY, I int32
	var S, bZ, ab, b0, aP, b1, T, b2, U, b3, aQ, aR, J, aS, aT, aU int32
	var b4, ac, b5, V, b6, d, i, b7, aV, aW, ad int32
	ae = 0
	af = int32(*(*int8)(unsafe.Add(a, uint32(l0)+472)))
	if af < ae {
		goto w
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if af != 0 {
		goto x
	}
y:
	if n != ag {
		V = n - 2
		goto z
	}
	if s == ag {
		W = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = s
	W = s
n:
	a0 = 255
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = ah
	D = W
	X = ah
A:
	ai = -1
	if D == X {
		ad = ai
		goto o
	}
	h = D - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = h
	e = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(e) < 768 {
		d = e
		i = h
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>5))+uint32(_consts[116]))))
	if aj == 0 {
		d = e
		i = h
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aj<<2)+uint32(_consts[117])))
	if int32(uint32(a1)>>(uint(e)%32))&1 == 0 {
		d = e
		i = h
		goto a
	}
	if e&65281 != 3841 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = D
	al = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if al < a3 {
		ac = al
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	t = a5
	am = a4
	an = ae
D:
	j = t - 2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(k) < uint32(a6) {
		goto E
	}
	if k&64512 != 56320 {
		goto F
	}
	if uint32(j) <= uint32(am) {
		u = j
		f = k
		goto g
	}
	ap = t - 4
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if aq&64512 != 55296 {
		u = j
		f = k
		goto g
	}
	u = ap
	f = k + aq<<10 - 56613888
g:
	if f&-1024 != 55296 {
		goto G
	}
	Z = 1
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(Z) < uint32(bg) {
		o = Z
		goto e
	}
	w = Z
H:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+30)))
	if uint32(bh) <= uint32(w) {
		F = 0
		goto b
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(bi) <= uint32(w) {
		o = w
		goto e
	}
	ar = w & 6
	if 3 <= uint32(ar) {
		goto I
	}
	p = int32(uint32(ar) >> 1)
q:
	az = p & 255
	if az != 0 {
		goto J
	}
	N = u
	O = p
h:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if t == bx {
		J = N
		aS = O
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = t
s:
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(b4)
	ac = 1
p:
	if ac == 0 {
		ad = ai
		goto o
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	V = b5 - 2
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = V
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	d = b6
	i = V
a:
	if d&64512 != 56320 {
		goto K
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	if b7 == i {
		goto L
	}
	aV = i - 2
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if aW&64512 != 55296 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aV
	ad = d + aW<<10 - 56613888
o:
	return ad
w:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	D = aY
	X = aX
	goto A
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = n
	if s == n {
		W = n
		goto n
	}
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(aZ)
	goto y
B:
	if h == X {
		d = e
		i = h
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(D-4))))
	if uint32(Y) < 192 {
		d = e
		i = h
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Y)>>5))+uint32(_consts[118]))))
	if ak == 0 {
		d = e
		i = h
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[119])))
	if int32(uint32(a2)>>(uint(Y)%32))&1 == 0 {
		d = e
		i = h
		goto a
	}
	goto C
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = J
	goto s
r:
	aT = int32(uint32(aS) >> 8)
	if aT != 0 {
		goto O
	}
P:
	goto N
J:
	aA = an & 255
	if uint32(aA) < uint32(az) {
		goto Q
	}
	aB = 0
R:
	if aB != 0 {
		goto t
	}
	switch p - 33154 {
	case 0, 2:
		goto t
	default:
		J = u
		aS = p
		goto r
	}
E:
	N = j
	O = 0
	goto h
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(a7+int32(uint32(k)>>8)))))
	if ao == 0 {
		goto S
	}
	if int32(1)<<(uint(int32(uint32(k)>>5)&7)%32)&ao != 0 {
		u = j
		f = k
		goto g
	}
	N = j
	O = 0
	goto h
S:
	N = j
	O = 0
	goto h
b:
	p = F
	goto q
e:
	as = 0
	at = o & 65535
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if uint32(at) <= uint32(bs) {
		F = as
		goto b
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	if at == bt|1 {
		F = as
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(o&65535) < uint32(au) {
		goto T
	}
	av = bv + (o - au)
U:
	aw = bu + av&65534
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	ay = int32(uint32(ax) >> 8)
	if ax&128 == 0 {
		F = ay
		goto b
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aw-1))))
	F = bw<<8 | ay
	goto b
G:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(f) <= 65535 {
		goto V
	}
	if uint32(f) <= 1114111 {
		goto W
	}
	be = *(*int32)(unsafe.Add(a, uint32(v)+12))
	K = be - 1
i:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(a8+K<<1))))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(E) < uint32(bf) {
		o = E
		goto e
	}
	if uint32(E) < 64512 {
		w = E
		goto H
	}
	p = int32(uint32(E)>>1) & 255 * 257
	goto q
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9+int32(uint32(f)>>5)&134217726))))
	K = ba + f&63
	goto i
W:
	bb = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if !(bb <= f) {
		bd = Fn26383(m, v, f)
		a = m.M
		K = bd
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	K = bc - 2
	goto i
I:
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	y = f + int32(uint32(w)>>3) - bk
	if uint32(y) <= 65535 {
		goto X
	}
	if uint32(y) <= 1114111 {
		goto Y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	L = bq - 1
j:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bj+L<<1))))
	o = br
	goto e
X:
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl+int32(uint32(y)>>5)&134217726))))
	L = bm + y&63
	goto j
Y:
	bn = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if !(bn <= y) {
		bp = Fn26383(m, x, y)
		a = m.M
		L = bp
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(x)+12))
	L = bo - 2
	goto j
T:
	av = o
	goto U
t:
	q = u
	aC = p
Z:
	if uint32(aC&65535) < 256 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if q == aD {
		goto c
	}
	G = q - 2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(l) < uint32(by) {
		goto c
	}
	if l&64512 != 56320 {
		goto aa
	}
	if uint32(G) <= uint32(aD) {
		P = G
		g = l
		goto k
	}
	aF = q - 4
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if aG&64512 != 55296 {
		P = G
		g = l
		goto k
	}
	P = aF
	g = l + aG<<10 - 56613888
k:
	if g&-1024 != 55296 {
		goto ab
	}
	aa = 1
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(aa) < uint32(bI) {
		r = aa
		goto f
	}
	A = aa
ac:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+30)))
	if uint32(bJ) <= uint32(A) {
		I = 0
		goto d
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(bK) <= uint32(A) {
		r = A
		goto f
	}
	aH = A & 6
	if 3 <= uint32(aH) {
		goto ad
	}
	S = int32(uint32(aH) >> 1)
u:
	if S != 0 {
		q = P
		aC = S
		goto Z
	}
c:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	Fn25754(m, bZ, q, ab, l0+408, (ab-q)>>1, l1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto ae
	}
	aP = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aP < b1 {
		ac = aP
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+396)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = q
	T = int32(*(*int16)(unsafe.Add(a, uint32(l0)+412)))
	if T&17 != 0 {
		U = 0
		goto v
	}
	if T&2 != 0 {
		U = l0 + 414
		goto v
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	U = b2
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = U
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if T < 0 {
		goto af
	}
	aQ = T >> 5
ag:
	aR = U + aQ<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aR
	goto s
Q:
	aB = aA
	goto R
aa:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(l)>>8)))))
	if aE == 0 {
		goto c
	}
	if int32(1)<<(uint(int32(uint32(l)>>5)&7)%32)&aE != 0 {
		P = G
		g = l
		goto k
	}
	goto c
d:
	S = I
	goto u
f:
	aI = 0
	aJ = r & 65535
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if uint32(aJ) <= uint32(bU) {
		I = aI
		goto d
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if aJ == bV|1 {
		I = aI
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
	if uint32(r&65535) < uint32(aK) {
		goto ah
	}
	aL = bX + (r - aK)
ai:
	aM = bW + aL&65534
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	aO = int32(uint32(aN) >> 8)
	if aN&128 == 0 {
		I = aO
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aM-1))))
	I = bY<<8 | aO
	goto d
ab:
	z = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if uint32(g) <= 65535 {
		goto aj
	}
	if uint32(g) <= 1114111 {
		goto ak
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Q = bG - 1
l:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(bA+Q<<1))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	if uint32(H) < uint32(bH) {
		r = H
		goto f
	}
	if uint32(H) < 64512 {
		A = H
		goto ac
	}
	S = int32(uint32(H)>>1) & 255 * 257
	goto u
aj:
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB+int32(uint32(g)>>5)&134217726))))
	Q = bC + g&63
	goto l
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if !(bD <= g) {
		bF = Fn26383(m, z, g)
		a = m.M
		Q = bF
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	Q = bE - 2
	goto l
ad:
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	C = g + int32(uint32(A)>>3) - bM
	if uint32(C) <= 65535 {
		goto al
	}
	if uint32(C) <= 1114111 {
		goto am
	}
	bS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	R = bS - 1
m:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bL+R<<1))))
	r = bT
	goto f
al:
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bN+int32(uint32(C)>>5)&134217726))))
	R = bO + C&63
	goto m
am:
	bP = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if !(bP <= C) {
		bR = Fn26383(m, B, C)
		a = m.M
		R = bR
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	R = bQ - 2
	goto m
ah:
	aL = r
	goto ai
ae:
	return 0
af:
	aQ = b3
	goto ag
O:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if aU != J {
		t = J
		am = aU
		an = aT
		goto D
	}
	goto P
K:
	return d
L:
	return d
M:
	return d
}
func Fn27567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, az, c, d, aA, b, h, e, U, x, n, aB, y, aC, aD, V int32
	var W, aE, aF, aG, X, Y, aH, aI, aJ, Z, aa, aK, aL, aM, H, I int32
	var z, J, ab, aN, aO, aP, K, ac, o, ad, ae, A, p, aQ, B, aR int32
	var aS, af, ag, aT, aU, aV, ah, ai, aW, aX, aY, aj, ak, aZ, a0, a1 int32
	var L, N, C, O, al, a2, a3, a4, P, am, an, a5, q, i, a6, D int32
	var a7, a8, a9, ao, ba, r, j, bb, E, bc, bd, be, ap, bf, aq, Q int32
	var s, ar, as, R, at, bg, t, au, bh, u, k, bi, F, bj, bk, bl int32
	var av, S, aw, T, ax, bm, v, l, bn, G, bo, bp, bq, ay int32
	var br, bs, bt, bu, bv, bw, bx, by, f, bz, bA, bB, bC, g, bD, bE int64
	var bF, bG int64
	w = 0
	az = m.G0
	c = az - 496
	m.G0 = c
	d = c + 288
	aA = m.G0
	b = aA - 96
	m.G0 = b
	if 65 <= uint32(l1) {
		goto d
	}
	if l0 != 0 {
		h = l0
		e = l1
		goto a
	}
	if l1 != 0 {
		goto e
	}
	h = l0
	e = l1
a:
	*(*int64)(unsafe.Add(a, uint32(c+320))) = 0
	bv = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = by
	f = 3906369333256140342
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	if e == 0 {
		goto b
	}
	U = e & 3
	if 4 <= uint32(e) {
		goto f
	}
	I = w
g:
	z = b + 32 + I
	J = h + I
	ab = U
h:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aP = aN ^ aO
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aP)
	K = 1
	ac = ab - K
	if ac != 0 {
		z = z + K
		J = J + K
		ab = ac
		goto h
	}
b:
	Fn27564(m, d, b+32, 64)
	a = m.M
	o = c + 392
	*(*int64)(unsafe.Add(a, uint32(c+424))) = 0
	bz = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(o))) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = bC
	g = 6655295901103053916
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	if e == 0 {
		goto c
	}
	ad = e & 3
	ae = 0
	if 4 <= uint32(e) {
		goto i
	}
	N = ae
j:
	C = b + 32 + N
	O = h + N
	al = ad
k:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	a4 = a2 ^ a3
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(a4)
	P = 1
	am = al - P
	if am != 0 {
		C = C + P
		O = O + P
		al = am
		goto k
	}
c:
	an = b + 32
	Fn27564(m, o, an, 64)
	a = m.M
	a5 = m.G0
	q = a5 - 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = an
	i = 0
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(a6+i))) = uint8(D)
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(a7+i+1))) = uint8(D)
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(a8+i+2))) = uint8(D)
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*uint8)(unsafe.Add(a, uint32(a9+i+3))) = uint8(D)
	ao = i + 4
	if 64 != ao {
		i = ao
		goto l
	}
	ba = m.G0
	r = ba - 16
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	j = 0
m:
	bb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(bb+j))) = uint8(E)
	bc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(bc+j+1))) = uint8(E)
	bd = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(bd+j+2))) = uint8(E)
	be = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(be+j+3))) = uint8(E)
	ap = j + 4
	if 32 != ap {
		j = ap
		goto m
	}
	m.G0 = b + 96
	Fn27564(m, c+288, l2, base.I64_extend_i32_u(l3))
	a = m.M
	if l5 != 0 {
		goto n
	}
o:
	bm = m.G0
	v = bm - 16
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c + 288
	l = 0
p:
	bn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(bn+l))) = uint8(G)
	bo = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*uint8)(unsafe.Add(a, uint32(bo+l+1))) = uint8(G)
	bp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*uint8)(unsafe.Add(a, uint32(bp+l+2))) = uint8(G)
	bq = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*uint8)(unsafe.Add(a, uint32(bq+l+3))) = uint8(G)
	ay = l + 4
	if 208 != ay {
		l = ay
		goto p
	}
	m.G0 = c + 496
	return
e:
	Fn27549(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(c+320))) = 0
	br = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(d))) = br
	bs = *(*int64)(unsafe.Add(a, _consts[121]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bt
	bu = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bu
	Fn27564(m, d, l0, base.I64_extend_i32_u(l1))
	a = m.M
	Fn27566(m, d, b)
	a = m.M
	h = b
	e = 32
	goto a
f:
	x = w
r:
	n = b + 32 + x
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	y = h + x
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aD = aB ^ aC
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aD)
	V = 1
	W = n + V
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(y+V))))
	aG = aE ^ aF
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aG)
	X = 2
	Y = n + X
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(y+X))))
	aJ = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aJ)
	Z = 3
	aa = n + Z
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(y+Z))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aM)
	H = x + 4
	if e&124 != H {
		x = H
		goto r
	}
	if U == 0 {
		goto b
	}
	I = H
	goto g
i:
	A = ae
s:
	p = b + 32 + A
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	B = h + A
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aS = aQ ^ aR
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aS)
	af = 1
	ag = p + af
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(B+af))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aV)
	ah = 2
	ai = p + ah
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(B+ah))))
	aY = aW ^ aX
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aY)
	aj = 3
	ak = p + aj
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(B+aj))))
	a1 = aZ ^ a0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(a1)
	L = A + 4
	if e&124 != L {
		A = L
		goto s
	}
	if ad == 0 {
		goto c
	}
	N = L
	goto j
q:
	return
n:
	aq = w
	Q = w
t:
	s = aq + 1
	ar = 16
	as = 8
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = int32(uint32((s^base.I32_rotr(s, ar))&-16711936)>>(uint(as)%32)) ^ base.I32_rotr(s, as)
	R = c + 80
	base.MemoryCopy(m, R, c+288, int32(208))
	Fn27564(m, R, c+76, 4)
	a = m.M
	at = 32
	bg = m.G0
	t = bg - at
	m.G0 = t
	Fn27566(m, R, t)
	a = m.M
	au = c + 184
	Fn27564(m, au, t, 32)
	a = m.M
	Fn27566(m, au, c+at)
	a = m.M
	bh = m.G0
	u = bh - ar
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	k = 0
u:
	bi = *(*int32)(unsafe.Add(a, uint32(u)+12))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(bi+k))) = uint8(F)
	bj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(bj+k+1))) = uint8(F)
	bk = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(bk+k+2))) = uint8(F)
	bl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(bl+k+3))) = uint8(F)
	av = k + 4
	if 32 != av {
		k = av
		goto u
	}
	S = 32
	m.G0 = t + S
	bD = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = bG
	aw = l5 - Q
	if uint32(S) <= uint32(aw) {
		goto v
	}
	T = aw
w:
	if T != 0 {
		goto x
	}
y:
	ax = s << 5
	if uint32(ax) < uint32(l5) {
		aq = s
		Q = ax
		goto t
	}
	goto o
v:
	T = S
	goto w
x:
	base.MemoryCopy(m, l4+Q, c, T)
	goto y
}
func Fn27728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var e, G, ag, ah, k, H, I, ai, J, l, r, K, L, N, O, s int64
	var P, t, aj, ak, Q, R, u, al, n, am, S, an, ao, v, ap, aq int64
	var ar, T, as, U, at, au, av, f, w, aw, d, ax, ay, az, aA, aB int64
	var aC, o, aD, aE, aF, aG, p, aH, aI, aJ, aK, aL, aM, aN, aO, x int64
	var b int64
	var aP, y, V, aQ, aR, W, q, aS, X, aT, aU, g, Y, aV, aW, Z int32
	var z, aX, aY, aZ, a0, h, aa, a1, a2, ab, a3, A, a4, B, a5, C int32
	var a6, a7, a8, i, ac, a9, ba, ad, bb, j, ae, bc, bd, af, D, be int32
	var bf, bg, c, bh, bi, bj, bk, bl, bm, E, F, bn, bo, bp int32
	_ = be
	e = 0
	aP = m.G0
	y = aP + -8192
	m.G0 = y
	switch l4 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		b = e
		goto a
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	default:
	case 14:
		goto t
	case 19:
		goto u
	case 21:
		goto v
	}
	aO = Fn27710(m, l0, l2, l3, l4)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	b = aO
a:
	m.G0 = y - -8192
	return b
c:
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = x
	b = e
	goto a
s:
	aM = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	aN = *(*int64)(unsafe.Add(a, uint32(l1)))
	b = aM - aN
	goto a
t:
	aL = *(*int64)(unsafe.Add(a, uint32(l1)+160))
	b = aL
	goto a
v:
	if uint64(l3) <= 3 {
		goto w
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	if bn != 1 {
		b = e
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bo
	b = 4
	goto a
u:
	if uint64(l3) <= 23 {
		goto x
	}
	aI = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aK
	b = 24
	goto a
o:
	c = l1 + 40
	d = *(*int64)(unsafe.Add(a, uint32(c)))
	if d&2 != 0 {
		goto y
	}
z:
	if d&4 != 0 {
		goto A
	}
B:
	if d&8 != 0 {
		goto C
	}
D:
	if d&16 != 0 {
		goto E
	}
F:
	if d&32 != 0 {
		goto G
	}
H:
	if d&64 != 0 {
		goto I
	}
J:
	if d&128 != 0 {
		goto K
	}
L:
	if d&256 != 0 {
		goto M
	}
N:
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aB | d
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bl&4 != 0 {
		goto O
	}
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bm == 1 {
		goto P
	}
	if o&4 == 0 {
		p = o
		goto d
	}
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	aG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aF - aG
	p = o
d:
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	*(*int64)(unsafe.Add(a, uint32(l2))) = p & (aH ^ -1)
	b = e
	goto a
r:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a5 != 0 {
		goto g
	}
	if uint64(l3) <= 15 {
		goto Q
	}
	if l2 == 0 {
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 != 2 {
		goto g
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	a7 = Fn27720(m, l0, ao, 2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	if a7 < 0 {
		goto S
	}
	v = Fn27725(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if v < 0 {
		goto T
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(v) < uint64(ap) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = v
	b = e
	goto a
n:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aX == 1 {
		goto V
	}
	u = l3
W:
	if u == 0 {
		b = e
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	if aY != 1 {
		goto h
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	aZ = Fn27720(m, l0, al, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if 0 <= aZ {
		goto h
	}
	h = l1 + 144
	if l0 == 0 {
		goto X
	}
	aa = Fn27692(m, l0)
	a = m.M
	if h == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = a2
Y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
i:
	b = -1
	goto a
m:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if W == 0 {
		goto Z
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	q = l1 + 144
	k = Fn27637(m, W, ah, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if k == 0 {
		goto aa
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(H^-1) < uint64(k) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k + H
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	J = ai + k
	*(*int64)(unsafe.Add(a, uint32(l1))) = J
	l = J
ac:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	if aT != 0 {
		x = l
		goto c
	}
	if l == 0 {
		goto ad
	}
	r = 0
	K = l
ae:
	L = 8192
	N = K - r
	if uint64(L) <= uint64(N) {
		goto af
	}
	O = N
ag:
	s = Fn27718(m, l0, y, O)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if s < 0 {
		goto ah
	}
	if s != 0 {
		goto ai
	}
	z = l1 + 144
	if z != 0 {
		goto aj
	}
ak:
	b = -1
	goto a
q:
	Fn28045(m, l1)
	a = m.M
	b = e
	goto a
p:
	V = l1 + 144
	if 8 <= uint64(l3) {
		goto al
	}
	G = -1
am:
	b = G
	goto a
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aR
	G = 8
	goto am
Z:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	l = ag
	goto ac
b:
	return 0
aa:
	b = -1
	goto a
ab:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if 8388607 < uint64(I) {
		goto an
	}
	X = base.I32_wrap_i64(I)<<8 | 4
ao:
	if q != 0 {
		goto ap
	}
aq:
	b = -1
	goto a
an:
	X = 2147483396
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(q))) = 21
	goto aq
ad:
	x = 0
	goto c
af:
	O = L
	goto ag
ah:
	g = l1 + 144
	if l0 == 0 {
		goto ar
	}
	Y = Fn27692(m, l0)
	a = m.M
	if g == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = aW
as:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Z
j:
	b = -1
	goto a
ar:
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 18
	Z = 0
	goto as
ai:
	P = r + s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(t) <= uint64(P) {
		x = t
		goto c
	}
	r = P
	K = t
	goto ae
aj:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = 17
	goto ak
V:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	Q = aj - ak
	if uint64(l3) < uint64(Q) {
		goto at
	}
	R = Q
au:
	u = R
	goto W
at:
	R = l3
	goto au
h:
	n = Fn27718(m, l0, l2, u)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if n < 0 {
		goto av
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	S = am + n
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = S
	if n != 0 {
		b = n
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a4 != 1 {
		goto aw
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(an) <= uint64(S) {
		b = 0
		goto a
	}
	B = l1 + 144
	if B != 0 {
		goto ax
	}
ay:
	b = -1
	goto a
X:
	if h == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 18
	ab = 0
	goto Y
av:
	A = l1 + 144
	if A != 0 {
		goto az
	}
aA:
	b = -1
	goto a
az:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = 17
	goto aA
aw:
	b = 0
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = 17
	goto ay
g:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	U = as - T
	if uint64(l3) < 16 {
		goto e
	}
	if l2 == 0 {
		goto aB
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch bg {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
	}
e:
	Fn27619(m, l1+144, 18, 0)
	a = m.M
aB:
	w = -1
aF:
	if w < 0 {
		goto aG
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = aw + w
	b = e
	goto a
Q:
	C = l1 + 144
	if C != 0 {
		goto aH
	}
aI:
	b = -1
	goto a
aH:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = 18
	goto aI
R:
	b = -1
	goto a
S:
	i = l1 + 144
	if l0 == 0 {
		goto aJ
	}
	ac = Fn27692(m, l0)
	a = m.M
	if i == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = ba
aK:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ad
k:
	b = -1
	goto a
aJ:
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 18
	ad = 0
	goto aK
T:
	j = l1 + 144
	if l0 == 0 {
		goto aL
	}
	ae = Fn27692(m, l0)
	a = m.M
	if j == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = bd
aM:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = af
l:
	b = -1
	goto a
aL:
	if j == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 18
	af = 0
	goto aM
U:
	D = l1 + 144
	if D != 0 {
		goto aN
	}
aO:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	be = Fn27720(m, l0, aq, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	b = -1
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = 18
	goto aO
f:
	if f < 0 {
		goto e
	}
	if uint64(f) <= uint64(U) {
		w = f
		goto aF
	}
	goto e
aC:
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	f = av
	goto f
aE:
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	f = au + U
	goto f
aD:
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	f = at + (ar - T)
	goto f
aG:
	b = -1
	goto a
y:
	ax = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = ax
	goto z
A:
	ay = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = ay
	goto B
C:
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = az
	goto D
E:
	aA = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = aA
	goto F
G:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = bh
	goto H
I:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+52)) = uint16(bi)
	goto J
K:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+54)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+54)) = uint16(bj)
	goto L
M:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = bk
	goto N
O:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	p = aC
	goto d
P:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = aD - aE
	p = o | 4
	goto d
x:
	E = l1 + 144
	if E != 0 {
		goto aP
	}
aQ:
	b = -1
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = 18
	goto aQ
w:
	F = l1 + 144
	if F != 0 {
		goto aR
	}
aS:
	b = -1
	goto a
aR:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = 18
	goto aS
}
