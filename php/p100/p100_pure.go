//go:build !arm64 && !amd64

package p100

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p99"
	"unsafe"
)

func Fn490(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, ak, b, al, am, an, ao, ap, h, aq, ar, as, at, au, I, av int32
	var J, K, aw, e, L, ax, v, ay, az, N, aA, i, aB, O, aC, P int32
	var Q, aD, f, R, aE, w, aF, aG, S, aH, aI, aJ, aK, aL, aM, aN int32
	var j, aO, aP, x, aQ, T, aR, E, U, F, aS, k, aT, aU, y, aV int32
	var V, aW, G, c, d, H, W, aX, aY, z, aZ, l, a0, a1, a2, X int32
	var n, a3, a4, Y, o, A, a5, a6, a7, B, a8, a9, ba, bb, Z, bc int32
	var p, q, bd, aa, be, bf, bg, bh, bi, ab, bj, bk, ac, bl, ad, bm int32
	var bn, r, bo, bp, ae, s, C, bq, br, bs, D, bt, bu, bv, bw, af int32
	var bx, t, u, by, ag, bz, bA, bB, bC, bD, ah, bE, bF, ai, bG, aj int32
	var bH, bI, bJ, bK, bL, bM, bN int32
	_, _, _, _, _, _, _, _ = aI, bh, bj, bm, bC, bE, bH, bJ
	g = 0
	ak = m.G0
	b = ak - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	am = Fn9565(m, al, 8389624, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao < 0 {
		goto l
	}
	h = Fn14296(m, 23331388)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = Fn14309(m, h, ar, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		goto m
	}
	i = Fn558(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
	O = Fn15016(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if P == 0 {
		goto o
	}
	f = P
p:
	R = O
q:
	aE = *(*int32)(unsafe.Add(a, uint32(f)+64))
	w = base.I32_rem_s(aE+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = w
	aF = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if aF == w {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(f+w<<2))) = R
	S = Fn15016(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if S != 0 {
		R = S
		goto q
	}
c:
	aI = Fn14297(m, h)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
l:
	Fn9538(m, 1, 8751200, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
n:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = Fn16144(m, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	switch aL - 22 {
	case 0, 2:
		goto t
	default:
		c = g
		d = g
	}
u:
	H = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = Fn11261(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if aY == 10 {
		goto v
	}
	l = H
w:
	Fn11806(m, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	X = l
x:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	if c != 0 {
		goto y
	}
z:
	if d != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
d:
	bJ = Fn14297(m, h)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn14619(m, i)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if c != 0 {
		goto C
	}
g:
	if d == 0 {
		goto b
	}
	Fn16527(m, d, 221)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
m:
	I = Fn15016(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if J == 0 {
		goto D
	}
	e = J
E:
	L = I
F:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+64))
	v = base.I32_rem_s(ax+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = v
	ay = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if ay == v {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(e+v<<2))) = L
	N = Fn15016(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if N != 0 {
		L = N
		goto F
	}
	goto c
D:
	K = Fn9519(m, 1, 72)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	e = K
	goto E
G:
	az = base.I32_rem_s(base.I32_extend8_s(v+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = az
	goto H
o:
	Q = Fn9519(m, 1, 72)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = Q
	f = Q
	goto p
r:
	aG = base.I32_rem_s(base.I32_extend8_s(w+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = aG
	goto s
t:
	aN = m.G0
	j = aN - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	aO = Fn14633(m, i, j+12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		E = g
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if x == 0 {
		goto I
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	T = aQ
J:
	if T != 0 {
		goto K
	}
	Fn16515(m, x)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	E = g
h:
	U = 16
	m.G0 = j + U
	F = 0
	aS = m.G0
	k = aS - U
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = F
	aT = Fn14634(m, i, k+12)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		G = F
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if y == 0 {
		goto L
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	V = aV
M:
	if V != 0 {
		goto N
	}
	Fn16515(m, y)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	G = F
i:
	m.G0 = k + 16
	c = E
	d = G
	goto u
I:
	T = -1
	goto J
K:
	E = x
	goto h
L:
	V = -1
	goto M
N:
	G = y
	goto i
O:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto d
P:
	a1 = Fn9646(m, z, W)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == -1 {
		goto O
	}
	X = z + 8
	goto x
v:
	z = *(*int32)(unsafe.Add(a, uint32(H)))
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if aZ != 0 {
		goto P
	}
	l = z + 8
	goto w
y:
	n = Fn14296(m, 23331388)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	if c == 0 {
		goto Q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = a4
R:
	if 0 < Y {
		goto S
	}
T:
	bm = Fn14297(m, n)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto z
Q:
	Y = -1
	goto R
S:
	o = 0
U:
	A = 0
	if c == A {
		B = A
		goto e
	}
	if o < 0 {
		B = A
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5 <= o {
		B = A
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+o<<2)))
	B = a7
e:
	a8 = Fn16219(m, n, B)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto j
	}
	ba = Fn14304(m, n, 115, 0, b+12)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba <= 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	q = Fn9490(m, p&-8+24)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	aa = q + 16
	if p != 0 {
		goto V
	}
W:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(p+aa))) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = Fn11308(m, bg, b+24)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
j:
	ab = 0
	bj = Fn14304(m, n, 1, ab, ab)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ac = o + 1
	if c == 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = bl
Y:
	if ac < ad {
		o = ac
		goto U
	}
	goto T
V:
	base.MemoryCopy(m, aa, bc, p)
	goto W
X:
	ad = -1
	goto Y
A:
	r = Fn14296(m, 23331388)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	if d == 0 {
		goto Z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = bp
aa:
	if 0 < ae {
		goto ab
	}
ac:
	bH = Fn14297(m, r)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto B
Z:
	ae = -1
	goto aa
ab:
	s = 0
ad:
	C = 0
	if d == C {
		D = C
		goto f
	}
	if s < 0 {
		D = C
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq <= s {
		D = C
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br+s<<2)))
	D = bs
f:
	bt = Fn16189(m, r, D)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto k
	}
	bv = Fn14304(m, r, 115, 0, b+12)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv <= 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(af)+4))
	t = *(*int32)(unsafe.Add(a, uint32(af)))
	u = Fn9490(m, t&-8+24)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	ag = u + 16
	if t != 0 {
		goto ae
	}
af:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(t+ag))) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	bA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = Fn11308(m, bB, b+24)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
k:
	ah = 0
	bE = Fn14304(m, r, 1, ah, ah)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ai = s + 1
	if d == 0 {
		goto ag
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = bG
ah:
	if ai < aj {
		s = ai
		goto ad
	}
	goto ac
ae:
	base.MemoryCopy(m, ag, bx, t)
	goto af
ag:
	aj = -1
	goto ah
C:
	Fn16527(m, c, 219)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, o, a9, ba, bb, bc, bd, be, bf, y, bg, bh, bi, p, bj, q int32
	var ai, aj, bk, ak, al, bl, h, am, an, ao, bm, f, z, A, B, ap int32
	var aq, bn, bo, bp, ar, bq, C, as, at, au, av, br, D, aw, bs, E int32
	var bt, bu, bv, F, ax, bw, c, bx, by, bz, bA, r, ay, az, aA, G int32
	var H, aB, bB, aC, bC, aD, I, aE, J, aF, bD, K, aG, aH, aI, L int32
	var N, aJ, bE, aK, bF, aL, O, aM, P, i, bG, Q, bH, bI, bJ, bK int32
	var bL, aN, bM, aO, bN, bO, R, S, T, U, V, aP, aQ, bP, aR, W int32
	var aS, bQ, e, X, Y, aT, bR, bS, bT, bU, bV, aU, d, bW, Z, bX int32
	var bY, bZ, aV, g, b0, b1, b2, b3, b4, b5, b6, b7, b8, aa, b9, ca int32
	var cb, cc, cd, ab, aW, ac, aX, j, aY, ad, s, ce, t, cf, cg, ch int32
	var u, aZ, a0, k, a1, ae, a2, af, a3, l, a4, ag, v, ci, w, cj int32
	var ck, cl, x, a5, a6, n, a7, cm, ah, cn, co, cp, cq, b int32
	_ = bb
	a8 = m.G0
	o = a8 - 16
	m.G0 = o
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bb = Fn1829(m, l0, l1, l2, l3)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bd == 6 {
		goto x
	}
y:
	y = 0
	bg = *(*int32)(unsafe.Add(a, _consts[1]))
	if bg != 0 {
		b = y
		goto a
	}
	if l1&268435456 != 0 {
		goto z
	}
	Fn11805(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = y
a:
	m.G0 = o + 16
	return b
b:
	return 0
B:
	p = 0
	if l2 == p {
		h = p
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = Fn11258(m, bj, 8512929, 16)
	a = m.M
	if q == 0 {
		h = p
		goto i
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if ai == 10 {
		goto C
	}
	ak = q
	al = ai
D:
	if al&255 != 6 {
		h = p
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ak)))
	h = bl
i:
	if h == 0 {
		goto E
	}
	an = Fn11331(m, 25633920, h)
	a = m.M
	if an != 0 {
		ao = an
		goto m
	}
	f = 0
n:
	if f == 0 {
		goto F
	}
	F = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	c = Fn8080(m, f, ax+16, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if c == 0 {
		goto G
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ay == 4 {
		goto H
	}
	K = r
	aG = ay
I:
	if aG != 5 {
		g = K
		goto o
	}
	aH = K + 16
	aI = 8522850
	if aH == aI {
		goto J
	}
	L = aH
	N = aI
	aJ = 5
K:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[2]))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[2]))))
	if aK == aL {
		goto L
	}
	P = aK - aL
p:
	if P != 0 {
		goto e
	}
M:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i == 0 {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = Fn28015(m, bK, 8703616)
	a = m.M
	if bL != 0 {
		goto e
	}
	aN = 0
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bM != 91 {
		R = aN
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(i+aO+15))))
	if bN != 93 {
		R = aN
		goto q
	}
	bO = Fn1841(m, i+17, aO-2, 0)
	a = m.M
	R = bO
q:
	if R != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = S + 16
	U = *(*int32)(unsafe.Add(a, uint32(S)+12))
	V = T + U
	if U != 0 {
		goto O
	}
	W = V
P:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aS == 46 {
		goto Q
	}
	bQ = Fn27863(m, aS)
	a = m.M
	if bQ != 0 {
		goto R
	}
	d = 0
c:
	if d != 0 {
		goto e
	}
	Fn8081(m, c)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	Z = 0
	bX = *(*int32)(unsafe.Add(a, _consts[1]))
	if bX != 0 {
		b = Z
		goto a
	}
	if l1&268435456 != 0 {
		goto S
	}
	Fn11805(m, l0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = Z
	goto a
x:
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if ba == bf {
		goto B
	}
	goto y
z:
	Fn11805(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = y
	goto a
C:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	ak = aj + 8
	al = bk
	goto D
m:
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	f = bm
	goto n
E:
	am = Fn11258(m, 25633920, 8703616, 9)
	a = m.M
	if am != 0 {
		ao = am
		goto m
	}
	f = 0
	goto n
F:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if A == z {
		D = z
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ap == 1 {
		av = B
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+24)))
	if bn&252 == 204 {
		goto U
	}
	C = B
	as = ap
V:
	switch as - 1 {
	case 0:
		av = C
		goto s
	case 1:
		goto W
	default:
		D = z
	}
r:
	aw = D
X:
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	Fn11882(m, 8784109, o)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	E = 0
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	if bt != 0 {
		b = E
		goto a
	}
	if l1&268435456 != 0 {
		goto Y
	}
	Fn11805(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = E
	goto a
s:
	br = *(*int32)(unsafe.Add(a, uint32(av)+8))
	D = br + 16
	goto r
W:
	at = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if at != 0 {
		goto aa
	}
	au = 8676233
ab:
	aw = au
	goto X
U:
	bo = *(*int32)(unsafe.Add(a, _consts[4]))
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(bo+bp<<2)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	C = ar
	as = bq
	goto V
aa:
	au = at + 16
	goto ab
Y:
	Fn11805(m, l0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = E
	goto a
G:
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	if by != 0 {
		b = F
		goto a
	}
	if l1&268435456 != 0 {
		goto ac
	}
	Fn11805(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = F
	goto a
ac:
	Fn11805(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = F
	goto a
t:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	cd = Fn28015(m, cc, 8703616)
	a = m.M
	if cd != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab != 0 {
		goto ae
	}
af:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ae == 0 {
		goto j
	}
	a2 = 0
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if af == a2 {
		goto ag
	}
	a3 = ae + 16
	l = a3
	a4 = a2
ah:
	ag = 1
	v = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if uint32((v-48)&255) < 10 {
		x = ag
		goto k
	}
	if uint32((v|32-97)&255) < 26 {
		x = ag
		goto k
	}
	ci = Fn28008(m, 9159616, v, 17)
	a = m.M
	if ci != 0 {
		x = ag
		goto k
	}
	w = 0
	if uint32(af-3) < uint32(a4) {
		n = w
		goto f
	}
	if v != 37 {
		n = w
		goto f
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 9 < uint32((cj-48)&255) {
		n = w
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cl = Fn27872(m, ck)
	a = m.M
	if cl == 0 {
		n = w
		goto f
	}
	x = 3
k:
	a5 = l + x
	a6 = a5 - a3
	if uint32(a6) < uint32(af) {
		l = a5
		a4 = a6
		goto ah
	}
	n = 1
f:
	a7 = n
ai:
	if a7 != 0 {
		goto j
	}
aj:
	Fn8081(m, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	ah = 0
	cn = *(*int32)(unsafe.Add(a, _consts[1]))
	if cn != 0 {
		b = ah
		goto a
	}
	if l1&268435456 != 0 {
		goto ak
	}
	Fn11805(m, l0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = ah
	goto a
d:
	Fn8081(m, c)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	aa = 0
	b9 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b9 != 0 {
		b = aa
		goto a
	}
	if l1&268435456 != 0 {
		goto am
	}
	Fn11805(m, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = aa
	goto a
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b0 != 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch b1 - 4 {
	case 0:
		goto ao
	default:
		goto d
	case 2:
		goto ap
	}
e:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV == 0 {
		goto d
	}
	g = aV
	goto o
H:
	az = r + 16
	aA = 8625734
	if az == aA {
		goto aq
	}
	G = az
	H = aA
	aB = 4
ar:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[2]))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[2]))))
	if aC == aD {
		goto as
	}
	J = aC - aD
u:
	if J == 0 {
		goto M
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	K = aF
	aG = bD
	goto I
aq:
	J = 0
	goto u
at:
	J = 0
	goto u
as:
	I = 1
	aE = aB - I
	if aE != 0 {
		G = G + I
		H = H + I
		aB = aE
		goto ar
	}
	goto at
J:
	P = 0
	goto p
au:
	P = 0
	goto p
L:
	O = 1
	aM = aJ - O
	if aM != 0 {
		L = L + O
		N = N + O
		aJ = aM
		goto K
	}
	goto au
N:
	Fn8081(m, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	Q = 0
	bH = *(*int32)(unsafe.Add(a, _consts[1]))
	if bH != 0 {
		b = Q
		goto a
	}
	if l1&268435456 != 0 {
		goto av
	}
	Fn11805(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = Q
	goto a
av:
	Fn11805(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = Q
	goto a
O:
	aP = V - 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	bP = base.B2i32(aQ == 46)
	if 253 < uint32(U-bP) {
		goto ax
	}
	if aQ == 46 {
		goto ay
	}
	aR = V
az:
	W = aR
	goto P
ax:
	d = 0
	goto c
ay:
	aR = aP
	goto az
Q:
	d = 0
	goto c
R:
	if uint32(W) <= uint32(T) {
		goto aA
	}
	e = S + 17
	X = 1
aB:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	if Y == 46 {
		goto aC
	}
	if 63 < uint32(X&255) {
		goto aD
	}
	if Y == 45 {
		goto aE
	}
aF:
	bV = Fn27863(m, Y)
	a = m.M
	if bV != 0 {
		goto v
	}
	d = 0
	goto c
aA:
	d = 1
	goto c
aG:
	d = 1
	goto c
w:
	if e != W {
		e = e + 1
		X = aU
		goto aB
	}
	goto aG
aC:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aT == 46 {
		goto aH
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(e-2))))
	bS = Fn27863(m, bR)
	a = m.M
	if bS == 0 {
		goto aI
	}
	bT = Fn27863(m, aT)
	a = m.M
	if bT != 0 {
		aU = 1
		goto w
	}
	d = 0
	goto c
aH:
	d = 0
	goto c
aI:
	d = 0
	goto c
aD:
	d = 0
	goto c
v:
	aU = X + 1
	goto w
aE:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bU != 0 {
		goto v
	}
	goto aF
S:
	Fn11805(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = Z
	goto a
g:
	if l1&262144 != 0 {
		goto aJ
	}
aK:
	if l1&524288 == 0 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b7 != 0 {
		goto t
	}
	goto d
ao:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if b4 == 1937204590 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if b5 != 1701603686 {
		goto d
	}
	goto g
ap:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(g+20))))
	if b2^1818845549|(b3^28532) == 0 {
		goto g
	}
	goto d
aJ:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b6 == 0 {
		goto d
	}
	goto aK
am:
	Fn11805(m, l0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = aa
	goto a
j:
	Fn8081(m, c)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	b = 0
	goto a
ae:
	aW = 0
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ac == aW {
		goto aL
	}
	aX = ab + 16
	j = aX
	aY = aW
aM:
	ad = 1
	s = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if uint32((s-48)&255) < 10 {
		u = ad
		goto l
	}
	if uint32((s|32-97)&255) < 26 {
		u = ad
		goto l
	}
	ce = Fn28008(m, 9159616, s, 17)
	a = m.M
	if ce != 0 {
		u = ad
		goto l
	}
	t = 0
	if uint32(ac-3) < uint32(aY) {
		k = t
		goto h
	}
	if s != 37 {
		k = t
		goto h
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 9 < uint32((cf-48)&255) {
		k = t
		goto h
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	ch = Fn27872(m, cg)
	a = m.M
	if ch == 0 {
		k = t
		goto h
	}
	u = 3
l:
	aZ = j + u
	a0 = aZ - aX
	if uint32(a0) < uint32(ac) {
		j = aZ
		aY = a0
		goto aM
	}
	k = 1
h:
	a1 = k
aN:
	if a1 == 0 {
		goto aj
	}
	goto af
aL:
	a1 = 1
	goto aN
ag:
	a7 = 1
	goto ai
ak:
	Fn11805(m, l0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = ah
	goto a
}
func Fn1999(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, T, b, s, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var t, j, A, ag, ah, ai, aj, ak, B, C, al, am, k, f, an, ao int32
	var ap, aq, ar, as, at, au, D, av, aw, u, ax, ay, l, az, aA, E int32
	var aB, aC, F, aD, aE, G, aF, aG, H, aH, aI, I, aJ, aK, o, aL int32
	var p, aM, J, d, aN, aO, K, v, aP, i, L, n, aQ, aR, aS, aT int32
	var aU, N, O, P, aV, aW, aX, w, aY, aZ, a0, Q, q, r, x, a1 int32
	var R, y, z, a2, a3, S, g, h, a4, a5, e int32
	_ = av
	c = 0
	T = m.G0
	b = T - 1840
	m.G0 = b
	s = 768
	base.MemoryFill(m, b+s, c, s)
	base.MemoryFill(m, b, c, s)
	U = Fn2058(m, b+1552, 6, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 6 {
		e = c
		goto b
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1552)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1554)))
	if W^18759|(X^70) != 0 {
		e = c
		goto b
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1555)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1557)))
	if Y^14136|(Z^97) != 0 {
		goto l
	}
m:
	ac = Fn2058(m, b+1552, 7, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 7 {
		e = c
		goto b
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1554)))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1552)))
	t = int32(*(*int8)(unsafe.Add(a, uint32(b)+1556)))
	if t < 0 {
		goto n
	}
o:
	al = Fn2058(m, b+1551, 1, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 1 {
		e = c
		goto b
	}
	k = 0
	f = -1
p:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1551)))
	switch an - 33 {
	case 0:
		goto q
	default:
		g = k
		h = f
	case 11:
		goto r
	case 26:
		e = c
		goto b
	}
c:
	a4 = Fn2058(m, b+1551, 1, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 1 {
		k = g
		f = h
		goto p
	}
	e = c
b:
	m.G0 = b + 1840
	return e
a:
	return 0
l:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1555)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1557)))
	if aa^14648|(ab^97) != 0 {
		e = c
		goto b
	}
	goto m
n:
	j = b + 768
	A = int32(2) << (uint(t&7) % 32)
s:
	ag = Fn2058(m, b+1568, 3, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 3 {
		e = c
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1568)))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1569)))
	*(*uint8)(unsafe.Add(a, uint32(j+256))) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1570)))
	*(*uint8)(unsafe.Add(a, uint32(j+512))) = uint8(ak)
	B = 1
	C = A - B
	if C != 0 {
		j = j + B
		A = C
		goto s
	}
	goto o
e:
	g = 1
	h = S
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+1568)) = k
	aJ = Fn2058(m, b+1552, 9, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 9 {
		e = c
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1556)))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1552)))
	if uint32(af) < uint32(o+aL) {
		e = c
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1558)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1554)))
	if uint32(ae) < uint32(p+aM) {
		e = c
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1560)))
	d = Fn2111(m, o, p)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1560)))
	K = int32(uint32(aO)>>6) & 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))) = K
	if base.I32_extend8_s(J) < 0 {
		goto t
	}
	if 0 <= t {
		goto u
	}
v:
	aY = Fn1996(m, d, l0, o, p, b+768, K, b+1568)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto f
	}
w:
	if f != -1 {
		goto x
	}
y:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q <= 0 {
		goto z
	}
	r = q
	x = q<<2 + d + 3084
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a1 == 0 {
		goto B
	}
	R = 1
	y = r - R
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	if uint32(R) < uint32(r) {
		r = y
		x = x - 4
		goto A
	}
	z = y
g:
	if z == 0 {
		goto h
	}
	e = d
	goto b
q:
	ao = Fn2058(m, b+1551, 1, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 1 {
		e = c
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1551)))
	if aq != 249 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1568)) = 0
	at = Fn2058(m, b+1839, 1, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 1 {
		u = k
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1839)))
	if D == 0 {
		goto D
	}
	av = Fn2058(m, b+1568, D, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = 0
i:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1571)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1568)))
	if ay&1 != 0 {
		goto E
	}
	l = f
F:
	az = Fn2058(m, b+1839, 1, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 1 {
		g = u
		h = l
		goto c
	}
G:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1839)))
	if E == 0 {
		S = l
		goto e
	}
	aB = Fn2058(m, b+1568, E, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1839)))
	if aB == F {
		goto H
	}
I:
	g = 0
	h = l
	goto c
j:
	g = 0
	h = I
	goto c
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1839)))
	if G == 0 {
		S = f
		goto e
	}
	aF = Fn2058(m, b+1568, G, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1839)))
	if aF == H {
		goto J
	}
K:
	g = 0
	h = f
	goto c
C:
	ar = Fn2058(m, b+1839, 1, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 1 {
		goto k
	}
	g = k
	h = f
	goto c
D:
	u = 1
	goto i
E:
	l = ax
	goto F
H:
	if F == 0 {
		I = l
		goto j
	}
	aD = Fn2058(m, b+1839, 1, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 1 {
		goto G
	}
	goto I
J:
	if H == 0 {
		I = f
		goto j
	}
	aH = Fn2058(m, b+1839, 1, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 1 {
		goto k
	}
	goto K
f:
	Fn2113(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = c
	goto b
h:
	Fn2113(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	e = c
	goto b
t:
	v = 1
	aP = m.G0
	i = aP - 16
	m.G0 = i
	L = v << (uint(J&7+v) % 32)
	n = b
L:
	aQ = Fn2058(m, i+13, 3, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 3 {
		P = v
		goto M
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+13)))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aS)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+14)))
	*(*uint8)(unsafe.Add(a, uint32(n+256))) = uint8(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	*(*uint8)(unsafe.Add(a, uint32(n+512))) = uint8(aU)
	N = 1
	O = L - N
	if O != 0 {
		L = O
		n = n + N
		goto L
	}
	P = 0
M:
	m.G0 = i + 16
	if P != 0 {
		goto h
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1560)))
	aW = Fn1996(m, d, l0, o, p, b, int32(uint32(aV)>>6)&1, b+1568)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto w
	}
	goto f
u:
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+1281)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+1025)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+769)) = uint8(w)
	goto v
x:
	if f == -1 {
		goto N
	}
	if f < -1 {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if a0 != 0 {
		goto O
	}
	if 255 < uint32(f) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	if Q != -1 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = f
	*(*int32)(unsafe.Add(a, uint32(d+f<<2)+uint32(_consts[8]))) = 127
d:
	goto y
N:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = -1
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = f
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(d+Q<<2)+uint32(_consts[8]))) = 0
	goto Q
z:
	z = q
	goto g
B:
	z = r
	goto g
}
func Fn2150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bd, b, Y, c, h, Z, be, i, n, o, aa, ab, p, ac, ad, ae int32
	var q, af, ag, r, j, ah, ai, aj, ak, s, t, u, v, al, am, bf int32
	var an, ao, ap, k, bg, w, aq, ar, as, x, at, au, av, y, aw, ax int32
	var ay, z, az, aA, aB, aC, aD, A, B, C, D, aE, bh, aF, aG, d int32
	var e, bi, E, aH, aI, aJ, F, aK, aL, aM, G, aN, aO, aP, H, aQ int32
	var aR, aS, aT, aU, I, J, K, L, aV, bj, aW, l, f, N, aX, g int32
	var O, aY, bk, P, aZ, a0, a1, Q, a2, a3, a4, R, a5, a6, S, T int32
	var a7, a8, a9, ba, U, V, W, X, bb, bl, bc int32
	bd = m.G0
	b = bd - 16
	m.G0 = b
	if l2 == 0 {
		Y = int32(uint32(l3) >> 3)
		if 0 <= Y-1 {
			c = l0
			h = l1
			Z = Y
			for {
				be = *(*int32)(unsafe.Add(a, uint32(c)))
				i = 4
				n = *(*int32)(unsafe.Add(a, uint32(h+i)))
				o = 1
				aa = 572662306
				ab = 3
				p = (int32(uint32(n)>>(uint(o)%32))^n)&aa*ab ^ n
				ac = 2
				ad = 202116108
				ae = 5
				q = (int32(uint32(p)>>(uint(ac)%32))^p)&ad*ae ^ p
				af = 15728880
				ag = 17
				r = (int32(uint32(q)>>(uint(i)%32))^q)&af*ag ^ q
				j = 8
				ah = 65280
				ai = 257
				aj = (int32(uint32(r)>>(uint(j)%32))^r)&ah*ai ^ r
				ak = 16
				s = *(*int32)(unsafe.Add(a, uint32(h)))
				t = (int32(uint32(s)>>(uint(o)%32))^s)&aa*ab ^ s
				u = (int32(uint32(t)>>(uint(ac)%32))^t)&ad*ae ^ t
				v = (int32(uint32(u)>>(uint(i)%32))^u)&af*ag ^ u
				al = (int32(uint32(v)>>(uint(j)%32))^v)&ah*ai ^ v
				*(*int32)(unsafe.Add(a, uint32(c))) = be ^ (aj<<(uint(ak)%32) | al&65535)
				am = c + i
				bf = *(*int32)(unsafe.Add(a, uint32(am)))
				*(*int32)(unsafe.Add(a, uint32(am))) = bf ^ (aj&-65536 | int32(uint32(al)>>(uint(ak)%32)))
				an = Z - o
				if an != 0 {
					c = c + j
					h = h + j
					Z = an
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		ao = l3 & -8
		ap = l3 & 7
		if ap != 0 {
			base.MemoryCopy(m, b+8, l1+ao, ap)
		} else {
		}
		k = l0 + ao
		bg = *(*int32)(unsafe.Add(a, uint32(k)))
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		aq = 1
		ar = 572662306
		as = 3
		x = (int32(uint32(w)>>(uint(aq)%32))^w)&ar*as ^ w
		at = 2
		au = 202116108
		av = 5
		y = (int32(uint32(x)>>(uint(at)%32))^x)&au*av ^ x
		aw = 4
		ax = 15728880
		ay = 17
		z = (int32(uint32(y)>>(uint(aw)%32))^y)&ax*ay ^ y
		az = 8
		aA = 65280
		aB = 257
		aC = (int32(uint32(z)>>(uint(az)%32))^z)&aA*aB ^ z
		aD = 16
		A = *(*int32)(unsafe.Add(a, uint32(b)+8))
		B = (int32(uint32(A)>>(uint(aq)%32))^A)&ar*as ^ A
		C = (int32(uint32(B)>>(uint(at)%32))^B)&au*av ^ B
		D = (int32(uint32(C)>>(uint(aw)%32))^C)&ax*ay ^ C
		aE = (int32(uint32(D)>>(uint(az)%32))^D)&aA*aB ^ D
		*(*int32)(unsafe.Add(a, uint32(k))) = bg ^ (aC<<(uint(aD)%32) | aE&65535)
		bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = bh ^ (aC&-65536 | int32(uint32(aE)>>(uint(aD)%32)))
	} else {
		if l3 == 0 {
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
			aF = l2 & 7
			aG = 8 - aF
			if uint32(aG) < uint32(l3) {
				d = aG
			} else {
				d = l3
			}
			if d != 0 {
				base.MemoryCopy(m, b+8|aF, l1, d)
			} else {
			}
			e = l0 + l2&-8
			bi = *(*int32)(unsafe.Add(a, uint32(e)))
			E = *(*int32)(unsafe.Add(a, uint32(b)+12))
			aH = 1
			aI = 572662306
			aJ = 3
			F = (int32(uint32(E)>>(uint(aH)%32))^E)&aI*aJ ^ E
			aK = 2
			aL = 202116108
			aM = 5
			G = (int32(uint32(F)>>(uint(aK)%32))^F)&aL*aM ^ F
			aN = 4
			aO = 15728880
			aP = 17
			H = (int32(uint32(G)>>(uint(aN)%32))^G)&aO*aP ^ G
			aQ = 8
			aR = 65280
			aS = 257
			aT = (int32(uint32(H)>>(uint(aQ)%32))^H)&aR*aS ^ H
			aU = 16
			I = *(*int32)(unsafe.Add(a, uint32(b)+8))
			J = (int32(uint32(I)>>(uint(aH)%32))^I)&aI*aJ ^ I
			K = (int32(uint32(J)>>(uint(aK)%32))^J)&aL*aM ^ J
			L = (int32(uint32(K)>>(uint(aN)%32))^K)&aO*aP ^ K
			aV = (int32(uint32(L)>>(uint(aQ)%32))^L)&aR*aS ^ L
			*(*int32)(unsafe.Add(a, uint32(e))) = bi ^ (aT<<(uint(aU)%32) | aV&65535)
			bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
			*(*int32)(unsafe.Add(a, uint32(e)+4)) = bj ^ (aT&-65536 | int32(uint32(aV)>>(uint(aU)%32)))
			aW = l3 - d
			if aW == 0 {
			} else {
				l = aW
				f = e + 12
				N = l1 + d
				for {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					aX = 8
					if uint32(aX) <= uint32(l) {
						g = aX
					} else {
						g = l
					}
					if g != 0 {
						base.MemoryCopy(m, b+8, N, g)
					} else {
					}
					O = 4
					aY = f - O
					bk = *(*int32)(unsafe.Add(a, uint32(aY)))
					P = *(*int32)(unsafe.Add(a, uint32(b)+12))
					aZ = 1
					a0 = 572662306
					a1 = 3
					Q = (int32(uint32(P)>>(uint(aZ)%32))^P)&a0*a1 ^ P
					a2 = 2
					a3 = 202116108
					a4 = 5
					R = (int32(uint32(Q)>>(uint(a2)%32))^Q)&a3*a4 ^ Q
					a5 = 15728880
					a6 = 17
					S = (int32(uint32(R)>>(uint(O)%32))^R)&a5*a6 ^ R
					T = 8
					a7 = 65280
					a8 = 257
					a9 = (int32(uint32(S)>>(uint(T)%32))^S)&a7*a8 ^ S
					ba = 16
					U = *(*int32)(unsafe.Add(a, uint32(b)+8))
					V = (int32(uint32(U)>>(uint(aZ)%32))^U)&a0*a1 ^ U
					W = (int32(uint32(V)>>(uint(a2)%32))^V)&a3*a4 ^ V
					X = (int32(uint32(W)>>(uint(O)%32))^W)&a5*a6 ^ W
					bb = (int32(uint32(X)>>(uint(T)%32))^X)&a7*a8 ^ X
					*(*int32)(unsafe.Add(a, uint32(aY))) = bk ^ (a9<<(uint(ba)%32) | bb&65535)
					bl = *(*int32)(unsafe.Add(a, uint32(f)))
					*(*int32)(unsafe.Add(a, uint32(f))) = bl ^ (a9&-65536 | int32(uint32(bb)>>(uint(ba)%32)))
					bc = l - g
					if bc != 0 {
						l = bc
						f = f + T
						N = g + N
						continue
					}
					break
					break
				}
			}
		}
	}
	m.G0 = b + 16
	return
}
func Fn2180(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, N, b, g, n, o, i, h, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, v, aa, ab, ac, w, x, y, c, p, q, j, z int32
	var d, ad, ae, af, ag, ah, ai, l, aj, A, ak, B, al, C, am, D int32
	var E, an, ao, ap, F, G, H, e, r, s, k, f, aq, ar, as, at int32
	var I, au, av, aw, J, ax, t, ay, az, aA, aB, aC, K, aD, aE, L int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY int64
	u = 0
	N = m.G0
	b = N - 160
	m.G0 = b
	base.MemoryCopy(m, b, l1, int32(128))
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aY
	g = u
	n = b
	o = u
	for {
		i = b + 128
		h = 2
		O = *(*int32)(unsafe.Add(a, uint32(n)))
		P = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))))
		Q = *(*int32)(unsafe.Add(a, uint32(i+P<<(uint(h)%32))))
		R = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))))
		S = *(*int32)(unsafe.Add(a, uint32(i+R<<(uint(h)%32))))
		T = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
		U = *(*int32)(unsafe.Add(a, uint32(i+T<<(uint(h)%32))))
		V = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))))
		W = *(*int32)(unsafe.Add(a, uint32(i+V<<(uint(h)%32))))
		X = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))))
		Y = *(*int32)(unsafe.Add(a, uint32(i+X<<(uint(h)%32))))
		Z = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))))
		v = *(*int32)(unsafe.Add(a, uint32(i+Z<<(uint(h)%32))))
		aa = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))))
		ab = *(*int32)(unsafe.Add(a, uint32(i+aa<<(uint(h)%32))))
		ac = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))))
		w = *(*int32)(unsafe.Add(a, uint32(i+ac<<(uint(h)%32))))
		*(*int32)(unsafe.Add(a, uint32(i+(o^-1)&7<<(uint(h)%32)))) = O + base.I32_rotl(Q, int32(21)) + base.I32_rotl(S&U^(W&Y^v&ab)^w&v^w, int32(25))
		x = g + h
		if x != 64 {
			g = x
			n = n + 4
			o = o + 1
			continue
		}
		break
		break
	}
	y = 0
	c = y
	p = 20765456
	q = y
	for {
		j = b + 128
		z = -1
		d = 2
		ad = *(*int32)(unsafe.Add(a, uint32(p)))
		ae = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
		af = *(*int32)(unsafe.Add(a, uint32(b+ae<<(uint(d)%32))))
		ag = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
		ah = *(*int32)(unsafe.Add(a, uint32(j+ag<<(uint(d)%32))))
		ai = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
		l = *(*int32)(unsafe.Add(a, uint32(j+ai<<(uint(d)%32))))
		aj = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
		A = *(*int32)(unsafe.Add(a, uint32(j+aj<<(uint(d)%32))))
		ak = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))))
		B = *(*int32)(unsafe.Add(a, uint32(j+ak<<(uint(d)%32))))
		al = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
		C = *(*int32)(unsafe.Add(a, uint32(j+al<<(uint(d)%32))))
		am = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
		D = *(*int32)(unsafe.Add(a, uint32(j+am<<(uint(d)%32))))
		E = D & C
		an = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
		ao = *(*int32)(unsafe.Add(a, uint32(j+an<<(uint(d)%32))))
		ap = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
		F = *(*int32)(unsafe.Add(a, uint32(j+ap<<(uint(d)%32))))
		*(*int32)(unsafe.Add(a, uint32(j+(q^z)&7<<(uint(d)%32)))) = ad + (af + base.I32_rotl(ah, int32(21))) + base.I32_rotl(l&(A&(B^z))^C&A^E&l^D&B^ao&l^F&l^E^F, int32(25))
		G = c + d
		if G != 64 {
			c = G
			p = p + 4
			q = q + 1
			continue
		}
		break
		break
	}
	H = 0
	e = H
	r = 20765648
	s = H
	for {
		k = b + 128
		f = 2
		aq = *(*int32)(unsafe.Add(a, uint32(r)))
		ar = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
		as = *(*int32)(unsafe.Add(a, uint32(b+ar<<(uint(f)%32))))
		at = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))))
		I = *(*int32)(unsafe.Add(a, uint32(k+at<<(uint(f)%32))))
		au = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
		av = *(*int32)(unsafe.Add(a, uint32(k+au<<(uint(f)%32))))
		aw = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))))
		J = *(*int32)(unsafe.Add(a, uint32(k+aw<<(uint(f)%32))))
		ax = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))))
		t = *(*int32)(unsafe.Add(a, uint32(k+ax<<(uint(f)%32))))
		ay = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))))
		az = *(*int32)(unsafe.Add(a, uint32(k+ay<<(uint(f)%32))))
		aA = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))))
		aB = *(*int32)(unsafe.Add(a, uint32(k+aA<<(uint(f)%32))))
		aC = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))))
		K = *(*int32)(unsafe.Add(a, uint32(k+aC<<(uint(f)%32))))
		aD = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))))
		aE = *(*int32)(unsafe.Add(a, uint32(k+aD<<(uint(f)%32))))
		*(*int32)(unsafe.Add(a, uint32(k+(s^-1)&7<<(uint(f)%32)))) = aq + (as + (base.I32_rotl(I&av^J&I&t^az&J^aB&t^K&t^K, int32(25)) + base.I32_rotl(aE, int32(21))))
		L = e + f
		if L != 64 {
			e = L
			r = r + 4
			s = s + 1
			continue
		}
		break
		break
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF + aG
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aH + aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ + aK
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aL + aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aN + aO
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aP + aQ
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aR + aS
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aT + aU
	base.MemoryFill(m, b, int32(0), int32(128))
	m.G0 = b + 160
	return
}
func Fn2536(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, ak, b, O, t, al, v, am, an, P, Q, ao, w, x, u, ap int32
	var aq, R, ar, as, y, at, au, S, av, aw, z, ax, ay, T, az, aA int32
	var U, e, A, V, W, k, aB, aC, aD, aE, aF, aG, aH, i, X, aI int32
	var B, aJ, aK, l, C, Y, n, D, Z, aa, aL, g, c, ab, j, o int32
	var ac, E, ad, ae, aM, af, F, ag, f, p, aN, aO, aP, q, aQ, ah int32
	var aR, aS, aT, ai, aU, G, aV, aW, aX, aY, aZ, h, a0, a1, a2, r int32
	var a3, a4, a5, s, a6, aj, a7, H, I, J, K, L, N, a8 int32
	_ = aS
	d = 0
	ak = m.G0
	b = ak - 128
	m.G0 = b
	O = 112
	base.MemoryFill(m, b+16, d, O)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 878368812
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-6) <= 4294967291 {
		goto l
	}
	v = l0 + 48
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if am == 6 {
		goto m
	}
	P = 1
	Q = Fn9547(m, v, P)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if Q != 0 {
		w = Q
		goto e
	}
	J = v
	K = 4
	L = P
	N = 9
f:
	Fn9530(m, N, L, 0, K, J)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
l:
	Fn9529(m, 2, 5)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		J = d
		K = d
		L = d
		N = 1
		goto f
	}
a:
	return
e:
	x = l0 - -64
	u = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ap == 4 {
		goto n
	}
	R = 2
	ar = Fn9553(m, x, b+12, R)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		H = x
		I = R
		goto d
	}
o:
	if t == 2 {
		e = d
		goto g
	}
	y = l0 + 80
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if at == 4 {
		goto p
	}
	S = 3
	av = Fn9553(m, y, b+4, S)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		H = y
		I = S
		goto d
	}
q:
	if uint32(t) < 4 {
		e = d
		goto g
	}
	z = l0 + 96
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ax == 4 {
		goto r
	}
	T = 4
	az = Fn9553(m, z, b+8, T)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		H = z
		I = T
		goto d
	}
s:
	if t == 5 {
		goto t
	}
	U = 0
u:
	e = U
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A < 0 {
		goto v
	}
	W = A
w:
	if e != 0 {
		goto x
	}
y:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 3 <= uint32(aG) {
		goto z
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = 0
	if base.B2i32(X <= i)&base.B2i32(uint32(i) < uint32(u)) == X {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B < 0 {
		goto B
	}
	if B == 0 {
		goto C
	}
	l = w + 16
	C = l + i
	Y = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if 0 <= Y {
		g = i
		c = C
		goto c
	}
	if uint32((Y+62)&255) < 51 {
		g = i
		c = C
		goto c
	}
	n = i
D:
	D = n + l
	Z = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if 0 <= Z {
		g = n
		c = D
		goto c
	}
	if 204 < uint32((Z+11)&255) {
		g = n
		c = D
		goto c
	}
	aa = n + 1
	if uint32(l+aa) < uint32(l+u) {
		n = aa
		goto D
	}
	Fn2381(m, 1, 8756177)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	w = an
	goto e
d:
	J = H
	K = 0
	L = I
	N = 9
	goto f
n:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	goto o
p:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	goto q
r:
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	goto s
t:
	U = l0 + 112
	goto u
v:
	V = A + u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	W = V
	goto w
x:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aB != 0 {
		goto E
	}
	Fn11806(m, k+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 4
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aE
F:
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if aF != 0 {
		goto b
	}
	goto y
E:
	Fn9640(m, k, W)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto F
z:
	Fn9538(m, 3, 9042294, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
A:
	Fn2381(m, 1, 8756892)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	aK = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	goto b
c:
	ab = B + 1
	j = l - c + u
	if uint32(ab) < uint32(j) {
		goto G
	}
	o = j
H:
	ac = 0
	if o == ac {
		goto I
	}
	E = ac
J:
	ad = c + E
	ae = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	if ae < 0 {
		goto h
	}
	if ae == 13 {
		goto K
	}
L:
	af = E + 1
	if o != af {
		E = af
		goto J
	}
	F = o
i:
	if F != -1 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aS = Fn26995(m, b+16, c, base.I64_extend_i32_u(j), b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	G = Fn2546(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn26088(m, G, b+16, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[20])))
	h = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, aX, c, j)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn26994(m, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn23998(m, G)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if a3 != 0 {
		goto O
	}
	Fn11806(m, r+8)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g + h
j:
	s = Fn9490(m, h&-8+24)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 94489280513
	aj = s + 16
	if h != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(h+aj))) = uint8(a7)
	goto b
G:
	o = ab
	goto H
I:
	F = o
	goto i
h:
	F = -1
	goto i
K:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ad+1))))
	if aM == 10 {
		goto h
	}
	goto L
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ag) < uint32(j) {
		goto R
	}
	f = j
S:
	if e == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if aN != 0 {
		goto T
	}
	Fn11806(m, p+8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g + f
k:
	q = Fn9490(m, f&-8+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	ah = q + 16
	if f != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ah))) = uint8(aR)
	goto b
R:
	f = ag
	goto S
T:
	Fn9640(m, p, g+f)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto k
U:
	base.MemoryCopy(m, ah, c, f)
	goto V
N:
	*(*int32)(unsafe.Add(a, _consts[21])) = ai
	Fn2377(m, 0, 8436108)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
O:
	Fn9640(m, r, g+h)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto j
P:
	base.MemoryCopy(m, aj, c, h)
	goto Q
}
func Fn3438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, c, al, u, v, e, j, k, am, I, an, w, J, K, L int32
	var ao, N, O, ap, aq, P, ar, as, at, au, x, g, y, d, l, n int32
	var av, Q, aw, h, R, S, T, U, z, V, o, ax, p, ay, az, W int32
	var aA, aB, X, Y, Z, aC, A, B, aa, C, i, D, ab, q, aD, ac int32
	var aE, ad, E, F, G, f, r, s, aF, ae, aG, H, af, ag, ah, aH int32
	var ai, aj, aI, aJ, ak int32
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto c
	}
	t = l1
	b = 0
d:
	c = l1 + b
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch al {
	case 0:
		goto e
	default:
	case 9, 10, 12, 13, 32, 47, 62:
		goto f
	case 34, 39, 60:
		W = 42
		goto b
	case 61:
		goto g
	}
h:
	X = 1
	Y = b + X
	Z = l1 + Y
	if Z != l2 {
		t = t + X
		b = Y
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	A = aC
	B = Z
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = B - A
	if uint32(aa) < uint32(C+i) {
		goto j
	}
	ad = A
	E = C
k:
	if i != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = E + i
	return B
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(c+(G-f)) <= uint32(F) {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = Fn3535(m, r, l1+(F-f-r)+b+4096)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto o
	}
	ae = s + (G - r)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + (F - r - f) + l1 + b + 4096
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	H = ae
	af = aG
t:
	ag = c - f
	if ag != 0 {
		goto u
	}
v:
	ah = H - f
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ah + l1 + b
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aj = Fn3128(m, aH, ai, l1+(ah-ai)+b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aj == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2584
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ak = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = c
	return c + 1
c:
	A = l1
	B = l1
	goto i
b:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, aA, c, W)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto h
e:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ar == 1 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = l1 + b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(g+(y-d)) <= uint32(x) {
		goto y
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	n = Fn3535(m, l, g+(x-d-l)+4096)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = n
	if n == 0 {
		goto q
	}
	Q = n + (y - l)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = n + (x - l - d) + l1 + b + 4096
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = Q
	R = aw
z:
	S = g - d
	if S != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = g + 1
	T = g + (h - d)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(T+3) <= uint32(U) {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	V = U - z + 4099
	o = Fn3535(m, z, V)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = o
	if o == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o + V
	p = o + (h - z - d) + l1 + b
D:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(ay)
	az = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p + 3
	W = 45
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if uint32(c+(v-e)) <= uint32(u) {
		goto E
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = Fn3535(m, j, l1+(u-e-j)+b+4096)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = k
	if k == 0 {
		goto r
	}
	I = k + (v - j)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = k + (u - j - e) + l1 + b + 4096
	an = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	w = I
	J = an
F:
	K = c - e
	if K != 0 {
		goto G
	}
H:
	L = w - e
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L + l1 + b
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	O = Fn3128(m, ao, N, l1+(L-N)+b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if O == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2583
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	P = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = c
	return c
E:
	w = v
	J = e
	goto F
a:
	return 0
G:
	base.MemoryCopy(m, w, J, K)
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2583
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	at = *(*int32)(unsafe.Add(a, uint32(as)+28))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = au
	return c
y:
	h = y
	R = d
	goto z
A:
	base.MemoryCopy(m, h, R, S)
	goto B
C:
	p = h + (t - d)
	goto D
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ab = i + aa - D + 4096
	q = Fn3535(m, D, ab)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + ab
	ac = q + (C - D)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ac
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ad = aE
	E = ac
	goto k
l:
	base.MemoryCopy(m, E, ad, i)
	goto m
s:
	H = G
	af = f
	goto t
u:
	base.MemoryCopy(m, H, af, ag)
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
}
func Fn3443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, az, d, b, U, V, z, h, A, W, q, aA, X, aB, Y, B int32
	var aC, r, f, i, j, C, Z, s, aD, aa, aE, ab, D, k, E, ac int32
	var t, aF, ad, aG, ae, F, af, u, ag, G, aH, H, ah, aI, aJ, aK int32
	var aL, v, ai, aM, aj, ak, l, I, al, w, aN, am, aO, an, J, ao int32
	var ap, aP, n, K, aq, aQ, aR, aS, L, aT, aU, aV, ar, aW, aX, N int32
	var aY, aZ, e, a0, as, at, o, x, O, P, Q, au, R, p, S, av int32
	var y, a1, aw, a2, ax, T, c, a3 int32
	var g int64
	_ = aH
	ay = m.G0
	m.G0 = ay - 32
	az = m.G0
	if az < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 == l2 {
		goto g
	}
	d = l1
	b = l1
h:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch U {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		o = d
		x = b
		goto c
	case 13:
		goto j
	default:
	}
	if U != 93 {
		o = d
		x = b
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = b - d
	if uint32(V) < uint32(z+h) {
		goto k
	}
	Y = d
	B = z
l:
	if h != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h + B
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2589
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = b
	c = b + 1
a:
	a3 = m.G0
	m.G0 = a3 + 32
	return c
f:
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = Q - P
	if uint32(au) < uint32(R+p) {
		goto t
	}
	ax = P
	T = R
u:
	if p != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p + T
	c = Q
	goto a
g:
	P = l1
	Q = l1
	goto d
x:
	P = o
	Q = O
	goto d
c:
	O = x + 1
	if O != l2 {
		d = o
		b = O
		goto h
	}
	goto x
i:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if aI == 1 {
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	at = *(*int32)(unsafe.Add(a, uint32(as)+36))
	if at == -1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(as)+36)) = at + 1
	o = d
	x = b
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = b + 1
	if uint32(l2) <= uint32(i) {
		goto A
	}
	k = i - d
	if uint32(r) < uint32(f+k) {
		goto B
	}
	ae = d
	F = f
C:
	if k != 0 {
		goto D
	}
E:
	af = F + k
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	u = 10
	*(*uint8)(unsafe.Add(a, uint32(af-1))) = uint8(u)
	ag = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = ag
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aH = base.B2i32(G == u)
	if G == u {
		goto F
	}
	H = i
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = H
	if G == u {
		goto H
	}
	ah = b
I:
	o = H
	x = ah
	goto c
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	W = h + V - A + 4096
	q = Fn3535(m, A, W)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + W
	X = q + (z - A)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = X
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Y = aB
	B = X
	goto l
b:
	return 0
m:
	base.MemoryCopy(m, B, Y, h)
	goto n
A:
	j = b - d
	if uint32(r) < uint32(f+j) {
		goto J
	}
	ab = d
	D = f
K:
	if j != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2588
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2521
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D + j
	c = i
	goto a
J:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = j + r - C + 4096
	s = Fn3535(m, C, Z)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + Z
	aa = s + (f - C)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aa
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = aE
	D = aa
	goto K
L:
	base.MemoryCopy(m, D, ab, j)
	goto M
B:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = k + r - E + 4096
	t = Fn3535(m, E, ac)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t
	if t == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = t + ac
	ad = t + (f - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ad
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ae = aG
	F = ad
	goto C
D:
	base.MemoryCopy(m, F, ae, k)
	goto E
F:
	H = ag
	goto G
H:
	ah = i
	goto I
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, aJ, aK, 12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aM != 0 {
		goto N
	}
	n = ai
	K = v
O:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = K
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aq
	if K == aq {
		e = n
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aQ&16 == 0 {
		goto P
	}
	L = n
Q:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(L)+44)))
	if aT&1 != 0 {
		goto R
	}
	ar = L
S:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, l0, ar, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = N
	if N != 0 {
		e = N
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if aZ != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
N:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = b - ak
	if uint32(aj) < uint32(v+l) {
		goto U
	}
	an = ak
	J = v
V:
	if l != 0 {
		goto W
	}
X:
	ao = J + l
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aP
	n = ap
	K = ao
	goto O
U:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	al = l + aj - I + 4096
	w = Fn3535(m, I, al)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w + al
	am = w + (v - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = am
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	an = aO
	J = am
	goto V
W:
	base.MemoryCopy(m, J, an, l)
	goto X
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a0
	c = l2
	goto a
P:
	Fn3370(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = aS
	goto Q
R:
	Fn3371(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = aV
	goto S
T:
	c = l2
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 13
	c = l2
	goto a
t:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	av = p + au - S + 4096
	y = Fn3535(m, S, av)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + av
	aw = y + (R - S)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aw
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ax = a2
	T = aw
	goto u
v:
	base.MemoryCopy(m, T, ax, p)
	goto w
}
func Fn3490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aP, s, c, cm, aQ, cn, B, aR, aS, co, cp, Q, cq, cr, aT, R int32
	var cs, S, aU, ct, aV, aW, aX, aY, aZ, a0, T, cu, U, a1, V, W int32
	var g, cv, a2, a3, X, a4, Y, cw, Z, aa, cx, a5, a6, a7, C, a8 int32
	var a9, ab, cy, cz, ba, ac, t, cA, ad, bb, ae, bc, bd, af, cB, ag int32
	var be, cC, cD, bf, ah, cE, cF, cG, cH, cI, cJ, ai, aj, bg, D, bh int32
	var bi, bj, cK, ak, E, al, bk, h, F, am, cL, an, ao, cM, ap, bl int32
	var G, bm, u, bn, cN, bo, bp, bq, br, cO, cP, bs, H, b, o, bt int32
	var p, aq, bu, ar, cQ, as, at, cR, bv, bw, bx, I, by, bz, J, au int32
	var bA, K, bB, v, bC, cS, bD, bE, bF, bG, cT, bH, L, bI, w, bJ int32
	var cU, bK, bL, bM, bN, cV, cW, i, cX, bO, cY, x, cZ, c0, c1, c2 int32
	var av, aw, bP, ax, ay, az, c3, y, c4, c5, c6, c7, aA, aB, bQ, c8 int32
	var l, bR, bS, bT, c9, da, j, db, dc, dd, bU, bV, N, de, df, dg int32
	var bW, dh, di, dj, dk, dl, bX, bY, dm, dn, do, n, k, dp, dq, dr int32
	var e, ds, aC, dt, aD, aE, aF, du, f, dv, bZ, d, b0, z, dw, dx int32
	var dy, dz, aG, aH, aI, aJ, O, aK, aL, b1, b2, b3, dA, b4, b5, b6 int32
	var b7, b8, dB, b9, P, ca, A, cb, dC, cc, cd, ce, cf, dD, aM, cg int32
	var ch, dE, aN, aO, dF, ci, cj, ck, dG, dH, cl, dI int32
	var q, r int64
	aP = 0
	s = m.G0
	c = s + -64
	m.G0 = c
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(cn)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aP
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	co = *(*int32)(unsafe.Add(a, uint32(aS)))
	cp = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(co+cp<<2-4)))
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if aR != cq {
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if cr != 2 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if R == 0 {
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aT)))
	S = cs + R<<2 - 4
	aU = 1 - R
E:
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if Q != ct {
		goto F
	}
	aX = 1
G:
	if aX != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if aZ == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aZ - 1
a:
	m.G0 = c - -64
	return
f:
	a0 = 4
	T = aP
H:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	if U == 0 {
		goto a
	}
	a1 = 1
	V = aQ - a0 + U<<2
	W = a1 - U
I:
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	if g == 25540088 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aR != cv {
		goto J
	}
	X = s + -4
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if Y == 0 {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a4)))
	Z = cw + Y<<2 - 4
	aa = 1 - Y
K:
	cx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if g != cx {
		goto L
	}
	a7 = 1
	if X == 0 {
		ab = a7
		goto j
	}
	a8 = a7
	a9 = 0 - aa
M:
	*(*int32)(unsafe.Add(a, uint32(X))) = a9
	ab = a8
j:
	if ab == 0 {
		goto N
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if ac == 0 {
		goto k
	}
	t = 0 - W
	cA = *(*int32)(unsafe.Add(a, uint32(ba)))
	ad = cA + ac<<2 - 4
	bb = ac
O:
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == g {
		goto P
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = 8
	if 197 < uint32(bc) {
		ag = af
		goto l
	}
	if 7 < uint32(bd) {
		ag = af
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bc<<5+25479472+bd<<2)))
	ag = base.B2i32(cB&af != 0)
l:
	if ag&1 != 0 {
		goto k
	}
	be = bb - 1
	if be != 0 {
		ad = ad - 4
		bb = be
		goto O
	}
k:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn3498(m, cC, l1, 25)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	goto a
h:
	aX = 0
	goto G
F:
	aV = 1
	aW = aU + aV
	if aW != aV {
		S = S - 4
		aU = aW
		goto E
	}
	goto h
Q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto a
J:
	a2 = 1
	a3 = W + a2
	if a3 == a2 {
		goto a
	}
	V = V - 4
	W = a3
	goto I
R:
	if E != 0 {
		goto S
	}
T:
	goto a
m:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if G == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	u = 0
	bn = G
U:
	cN = *(*int32)(unsafe.Add(a, uint32(u+(bm+G<<2)-4)))
	if g != cN {
		goto V
	}
	bp = 0 - u
	if bp != 0 {
		goto W
	}
X:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(br)+8))
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cO - 1
n:
	goto a
i:
	C = 0
	if X == C {
		ab = C
		goto j
	}
	a8 = C
	a9 = C
	goto M
L:
	a5 = 1
	a6 = aa + a5
	if a6 != a5 {
		Z = Z - 4
		aa = a6
		goto K
	}
	goto i
N:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn3498(m, cy, l1, 23)
	a = m.M
	cz = m.ExcPending
	if cz == 0 {
		goto m
	}
b:
	return
P:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if ah != 0 {
		goto Y
	}
Z:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn3498(m, cG, l1, 22)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	ai = cJ
aa:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aj
	if uint32(ai) <= uint32(aj) {
		goto o
	}
	bg = aj
ab:
	D = 2
	bh = *(*int32)(unsafe.Add(a, uint32(B+bg<<(uint(D)%32))))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if 197 < uint32(bi) {
		ak = D
		goto p
	}
	if 7 < uint32(bj) {
		ak = D
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bi<<5+25479472+bj<<2)))
	ak = base.B2i32(cK&D != 0)
p:
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ak&1 != 0 {
		goto ac
	}
	al = E + 1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = al
	if uint32(al) < uint32(ai) {
		bg = al
		goto ab
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if am != 0 {
		goto ad
	}
q:
	goto m
Y:
	cE = *(*int32)(unsafe.Add(a, uint32(bf)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE+ah<<2-4)))
	if g == cF {
		ai = ah
		goto aa
	}
	goto Z
ac:
	bk = E << 2
	h = *(*int32)(unsafe.Add(a, uint32(B+bk)))
	if h != 0 {
		goto R
	}
	goto o
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	an = cL + am<<2 - 4
	ao = am
ae:
	cM = *(*int32)(unsafe.Add(a, uint32(an)))
	if g != cM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ao - 1
	goto q
ag:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ap
	goto q
af:
	ap = ao - 1
	if ap != 0 {
		an = an - 4
		ao = ap
		goto ae
	}
	goto ag
V:
	bo = bn - 1
	if bo != 0 {
		u = u - 4
		bn = bo
		goto U
	}
	goto n
W:
	bq = bm + G<<2 + u
	base.MemoryCopy(m, bq-4, bq, bp)
	goto X
ah:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c3 != 0 {
		goto ai
	}
aj:
	bQ = s + -12
	c8 = m.G0
	l = c8 - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	if bs != 0 {
		j = bs
		goto r
	}
	bR = 0
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	if bT == bR {
		j = bR
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bS)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+bT<<2-4)))
	j = da
r:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if db != 1 {
		n = j
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dc != 2 {
		k = j
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = dd - 178
	if 11 < uint32(bU) {
		k = j
		goto d
	}
	if int32(1)<<(uint(bU)%32)&2371 == 0 {
		k = j
		goto d
	}
	bV = Fn3532(m, l0, 181, l+12)
	a = m.M
	N = Fn3532(m, l0, 178, l+8)
	a = m.M
	if bV != 0 {
		goto ak
	}
	if N != 0 {
		goto s
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if dh == 0 {
		goto al
	}
	di = *(*int32)(unsafe.Add(a, uint32(bW)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	n = dj
c:
	if n != 0 {
		k = n
		goto d
	}
	e = 0
e:
	m.G0 = l + 16
	if e == 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ds == 1 {
		goto am
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aF != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = b
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = b
ap:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	du = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = du
	f = Fn3476(m, l0, c, 2)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto b
	}
	if f == 0 {
		goto aq
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if bZ != 0 {
		goto ar
	}
as:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if aJ != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = f
au:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = f
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(t) < uint32(aK) {
		goto av
	}
aw:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if uint32(o) < uint32(b6) {
		goto ax
	}
	b7 = b6
ay:
	b8 = Fn2958(m, b5, b7, f)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = b8
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if P == 0 {
		goto t
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	A = 0
	cb = P
az:
	dC = *(*int32)(unsafe.Add(a, uint32(A+(ca+P<<2)-4)))
	if g != dC {
		goto aA
	}
	cd = 0 - A
	if cd != 0 {
		goto aB
	}
aC:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(cf)+8))
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = dD - 1
t:
	aM = s + -8
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if ch != 0 {
		goto aD
	}
aE:
	cj = 0
	if aM == cj {
		goto g
	}
	ck = cj
aF:
	*(*int32)(unsafe.Add(a, uint32(aM))) = ck
g:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cl = Fn2958(m, dG, dH+1, f)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cl
	if cl != 0 {
		goto a
	}
	if uint32(T&65535) < 7 {
		T = T + a1
		goto H
	}
	goto a
S:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bs = *(*int32)(unsafe.Add(a, uint32(B+cP<<2-4)))
	H = bk + (B - a0)
	b = h
	o = t
	bt = 0
aG:
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	if p == g {
		goto ah
	}
	aq = s + -12
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	if ar == 0 {
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	as = cQ + ar<<2 - 4
	at = 1 - ar
aH:
	cR = *(*int32)(unsafe.Add(a, uint32(as)))
	if p != cR {
		goto aI
	}
	bx = 1
	if aq == 0 {
		J = bx
		goto v
	}
	by = bx
	bz = 0 - at
aJ:
	*(*int32)(unsafe.Add(a, uint32(aq))) = bz
	J = by
v:
	au = bt + 1
	if uint32(au) < 4 {
		goto w
	}
	if J == 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if K == 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	v = 0
	bC = K
aK:
	cS = *(*int32)(unsafe.Add(a, uint32(v+(bB+K<<2)-4)))
	if p != cS {
		goto aL
	}
	bE = 0 - v
	if bE != 0 {
		goto aM
	}
aN:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = cT - 1
x:
	ay = b
	az = o
y:
	if E != au {
		H = H - 4
		b = ay
		o = az
		bt = au
		goto aG
	}
	goto T
u:
	I = 0
	if aq == I {
		J = I
		goto v
	}
	by = I
	bz = I
	goto aJ
aI:
	bv = 1
	bw = at + bv
	if bw != bv {
		as = as - 4
		at = bw
		goto aH
	}
	goto u
w:
	if J == 0 {
		goto aO
	}
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	cW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cW
	i = Fn3476(m, l0, c, 2)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto b
	}
	if i == 0 {
		goto Q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(aQ+bO<<2))) = i
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	cY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cY != 0 {
		goto aP
	}
aQ:
	if b == h {
		goto aR
	}
	bP = o
aS:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if ax != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = b
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = b
	ay = i
	az = bP
	goto y
aL:
	bD = bC - 1
	if bD != 0 {
		v = v - 4
		bC = bD
		goto aK
	}
	goto x
aM:
	bF = bB + K<<2 + v
	base.MemoryCopy(m, bF-4, bF, bE)
	goto aN
aO:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if L == 0 {
		goto z
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	w = 0
	bJ = L
aV:
	cU = *(*int32)(unsafe.Add(a, uint32(w+(bI+L<<2)-4)))
	if p != cU {
		goto aW
	}
	bL = 0 - w
	if bL != 0 {
		goto aX
	}
aY:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = cV - 1
z:
	ay = b
	az = o
	goto y
aW:
	bK = bJ - 1
	if bK != 0 {
		w = w - 4
		bJ = bK
		goto aV
	}
	goto z
aX:
	bM = bI + L<<2 + w
	base.MemoryCopy(m, bM-4, bM, bL)
	goto aY
aP:
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x == 0 {
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if b == cZ {
		goto aZ
	}
a0:
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if c1 != b {
		goto A
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = c2
A:
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aw != 0 {
		goto a1
	}
a2:
	if av != 0 {
		goto a3
	}
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto aQ
aZ:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = c0
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = av
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = aw
	goto a4
aR:
	bP = bO + 1
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = b
	goto aU
ai:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto B
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if b == c4 {
		goto a5
	}
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if c6 != b {
		goto B
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = c7
B:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aB != 0 {
		goto a7
	}
a8:
	if aA != 0 {
		goto a9
	}
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto aj
a5:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = c5
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = aA
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = aB
	goto ba
d:
	dp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dp != 181 {
		e = k
		goto e
	}
	dq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if dq != 2 {
		e = k
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(k)+92))
	e = dr
	goto e
s:
	dk = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if dk != 0 {
		goto bb
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bX = dl - 1
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if uint32(dm) <= uint32(bX) {
		goto bc
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bY)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+bX<<2)))
	n = do
	goto c
ak:
	if N != 0 {
		goto bd
	}
be:
	dg = *(*int32)(unsafe.Add(a, uint32(bV)+92))
	e = dg
	goto e
bd:
	de = *(*int32)(unsafe.Add(a, uint32(l)+12))
	df = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(de) <= uint32(df) {
		goto s
	}
	goto be
al:
	n = 0
	goto c
bb:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 1
	n = N
	goto c
bc:
	n = 0
	goto c
am:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aC != 0 {
		goto bf
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aD == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+32)) = b
	aE = aD
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b
	goto ap
bf:
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = b
	dt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aE = dt
	goto C
bg:
	aE = 0
	goto C
an:
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = b
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	goto a
ar:
	d = bZ
bh:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if z == 0 {
		goto D
	}
	dw = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if d == dw {
		goto bi
	}
bj:
	dy = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if dy != d {
		goto D
	}
	dz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = dz
D:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aH != 0 {
		goto bk
	}
bl:
	if aG != 0 {
		goto bm
	}
bn:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aI != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = d
	if b0 != 0 {
		d = b0
		goto bh
	}
	goto as
bi:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = dx
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = aG
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = aH
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = d
	goto bp
at:
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = f
	goto au
av:
	aL = t + 1
	if uint32(aL) < uint32(aK) {
		goto bq
	}
	b4 = t
br:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = b4
	goto aw
bq:
	b1 = (aK - aL) << 2
	if b1 != 0 {
		goto bs
	}
bt:
	dA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	b4 = dA - 1
	goto br
bs:
	b2 = *(*int32)(unsafe.Add(a, uint32(O)))
	b3 = 2
	base.MemoryCopy(m, b2+t<<(uint(b3)%32), b2+aL<<(uint(b3)%32), b1)
	goto bt
ax:
	b7 = o
	goto ay
aA:
	cc = cb - 1
	if cc != 0 {
		A = A - 4
		cb = cc
		goto az
	}
	goto t
aB:
	ce = ca + P<<2 + A
	base.MemoryCopy(m, ce-4, ce, cd)
	goto aC
aD:
	dE = *(*int32)(unsafe.Add(a, uint32(cg)))
	aN = dE
	aO = 0
bu:
	dF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if h == dF {
		goto bv
	}
	ci = aO + 1
	if ch != ci {
		aN = aN + 4
		aO = ci
		goto bu
	}
	goto aE
bv:
	if aM != 0 {
		ck = aO
		goto aF
	}
	goto g
	goto g
}
func Fn5956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a1, b, R, a2, S, a3, a4, B, a5, a6, a7, a8, a9, d, f, ba int32
	var bb, bc, T, bd, U, be, V, W, q, bf, bg, X, C, r, Y, Z int32
	var D, aa, E, g, h, F, bh, bi, ab, ac, ad, s, t, bj, bk, bl int32
	var bm, ae, bn, af, bo, bp, bq, br, ag, bs, ah, bt, bu, bv, ai, bw int32
	var aj, bx, by, ak, bz, bA, bB, bC, al, bD, bE, am, an, ao, G, bF int32
	var ap, bG, aq, H, bH, bI, bJ, bK, bL, bM, bN, bO, bP, e, i, bQ int32
	var bR, bS, ar, bT, as, bU, at, au, u, bV, bW, av, I, v, j, bX int32
	var bY, bZ, b0, aw, b1, ax, ay, k, J, az, b2, b3, b4, aA, b5, aB int32
	var b6, aC, aD, w, b7, b8, aE, K, x, L, c, l, aF, b9, ca, cb int32
	var aG, cc, aH, cd, aI, aJ, y, ce, cf, aK, N, n, o, z, aL, cg int32
	var ch, ci, aM, cj, aN, ck, aO, aP, A, cl, cm, aQ, O, p, P, Q int32
	var cn, co, cp, cq, aR, cr, aS, cs, ct, cu, cv, cw, cx, aT, cy, aU int32
	var cz, cA, cB int32
	var cC, aV, aW, aX, cD, aY, aZ, a0, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM int64
	_ = bL
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = R - 1
	if R == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[24])))
	if a2 != 42 {
		goto c
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[25])))
	if cC == -1 {
		goto c
	}
	S = Fn11261(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	aV = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[25])))
	if aV != 0 {
		goto E
	}
	d = S
F:
	f = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ba&4 != 0 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U+(be|f)<<2)))
	if V == -1 {
		C = f
		goto e
	}
	W = V
H:
	q = W + U
	bf = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if bf != f {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if bg != 0 {
		goto l
	}
	r = q
m:
	if r != 0 {
		goto I
	}
J:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if bm == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = bn - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11804(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
n:
	Fn9443(m, l3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
o:
	m.G0 = b + 128
	return
k:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+uint32(_consts[26]))))
	*(*uint16)(unsafe.Add(a, uint32(l2)+uint32(_consts[27]))) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = b
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = b + 72
	al = l2 + 83024
	bD = Fn5917(m, l2, al)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD < 0 {
		goto b
	}
	am = 16
	an = l0 + am
	ao = b + 32
	G = b + am
K:
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[24])))
	if bF != 42 {
		goto b
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[25])))
	if cD == -1 {
		goto b
	}
	ap = Fn11261(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aY = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[25])))
	if aY != 0 {
		goto L
	}
	e = ap
M:
	i = 0
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bQ&4 != 0 {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as+(bU|i)<<2)))
	if at == -1 {
		I = i
		goto f
	}
	au = at
O:
	u = au + as
	bV = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bV != i {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bW != 0 {
		goto p
	}
	v = u
q:
	if v == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	switch bX - 7 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
r:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if b0 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = b1 - 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	if ax == 0 {
		goto s
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	cu = Fn5917(m, l2, al)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if 0 <= cu {
		goto K
	}
b:
	cw = 65535
	*(*uint16)(unsafe.Add(a, uint32(l2)+uint32(_consts[27]))) = uint16(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if cx == 0 {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cy = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cy - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aU != 0 {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11804(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
t:
	Fn9443(m, l3)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto o
R:
	Fn9443(m, l3)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto o
c:
	goto R
a:
	return
S:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if bv == 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bw = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bw - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto u
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11804(m, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ak - 1
	if ak == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	bz = Fn5917(m, l2, l2+83024)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if 0 <= bz {
		goto D
	}
	goto c
T:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if br == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = bs - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11804(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[28])))
	aW = aV
U:
	B = Fn5463(m, a4, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if B == 0 {
		goto T
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9598(m, b+88, B, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn9443(m, B)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aX = aW - 1
	if aX != 0 {
		aW = aX
		goto U
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = a9
	goto F
e:
	r = C
	goto m
G:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(f) < uint32(bb) {
		goto V
	}
W:
	r = 0
	goto m
V:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = bc + 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if bd != 0 {
		C = T
		goto e
	}
	goto W
X:
	C = f
	goto e
l:
	X = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if X != -1 {
		W = X
		goto H
	}
	goto X
I:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Y+16))))
	if aa == D {
		s = Z
		t = D
		goto g
	}
	E = Y + 17
	g = Z
	h = aa
Y:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F == 0 {
		goto Z
	}
	if h == F {
		goto v
	}
	bh = Fn27873(m, h)
	a = m.M
	bi = Fn27873(m, F)
	a = m.M
	if bh == bi {
		goto v
	}
	s = g
	t = h
g:
	bj = Fn27873(m, t)
	a = m.M
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bl = Fn27873(m, bk)
	a = m.M
	if bj-bl == 0 {
		goto S
	}
	goto J
aa:
	s = ac
	t = D
	goto g
Z:
	s = g
	t = h
	goto g
v:
	ab = 1
	ac = g + ab
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ad != 0 {
		E = E + ab
		g = ac
		h = ad
		goto Y
	}
	goto aa
L:
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[28])))
	aZ = aY
ab:
	H = Fn5463(m, aq, b+124)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if H != 0 {
		goto ac
	}
	Fn9593(m, b+88, 0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
ad:
	a0 = aZ - 1
	if a0 != 0 {
		aZ = a0
		goto ab
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = bP
	goto M
ac:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5464(m, aq, H, bI, b+104)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bL = Fn11308(m, bK, b+104)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn9443(m, H)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto ad
f:
	v = I
	goto q
N:
	bR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(i) < uint32(bR) {
		goto ae
	}
af:
	v = 0
	goto q
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = bS + 0
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if bT != 0 {
		I = ar
		goto f
	}
	goto af
ag:
	I = i
	goto f
p:
	av = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if av != -1 {
		au = av
		goto O
	}
	goto ag
s:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11804(m, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto d
w:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if ay != 112 {
		goto ah
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = 1
	az = 0
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if b2&4 != 0 {
		goto ai
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+(b6|J)<<2)))
	if aC == -1 {
		K = az
		goto h
	}
	aD = aC
aj:
	w = aD + aB
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if b7 != J {
		goto x
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if b8 != 0 {
		goto x
	}
	x = w
y:
	if x == 0 {
		goto b
	}
	L = x
	c = 2
ak:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aF = 0
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if b9&4 != 0 {
		goto al
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+(cd|c)<<2)))
	if aI == -1 {
		N = aF
		goto i
	}
	aJ = aI
am:
	y = aJ + aH
	ce = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if ce != c {
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if cf != 0 {
		goto z
	}
	n = y
A:
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	z = c + 1
	aL = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if cg&4 != 0 {
		goto an
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+(ck|z)<<2)))
	if aO == -1 {
		O = aL
		goto j
	}
	aP = aO
ao:
	A = aP + aN
	cl = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if cl != z {
		goto B
	}
	cm = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if cm != 0 {
		goto B
	}
	p = A
C:
	if p == 0 {
		goto b
	}
	cF = *(*int64)(unsafe.Add(a, uint32(an)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(b))) = cG
	if ay == 112 {
		goto ap
	}
	P = G
	Q = ao
aq:
	cJ = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(P))) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(l3)+44)) = c + 2
	cn = Fn10037(m, l3+8, l3+56)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		goto b
	}
	Fn11805(m, b+72)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if cq == 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cr = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cr - 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	if aS != 0 {
		goto d
	}
	goto s
P:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(j+19)))
	if bY^1936942445|(bZ^1701273971) == 0 {
		goto w
	}
	goto r
Q:
	cE = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if cE != 7306916068917079408 {
		goto r
	}
	goto w
ah:
	L = 0
	c = 1
	goto ak
h:
	x = K
	goto y
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(J) < uint32(b3) {
		goto ar
	}
as:
	x = 0
	goto y
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aA = b4 + 16
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if b5 != 0 {
		K = aA
		goto h
	}
	goto as
at:
	K = az
	goto h
x:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aE != -1 {
		aD = aE
		goto aj
	}
	goto at
i:
	n = N
	goto A
al:
	ca = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(c) < uint32(ca) {
		goto au
	}
av:
	n = 0
	goto A
au:
	cb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aG = cb + c<<4
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if cc != 0 {
		N = aG
		goto i
	}
	goto av
aw:
	N = aF
	goto i
z:
	aK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aK != -1 {
		aJ = aK
		goto am
	}
	goto aw
j:
	p = O
	goto C
an:
	ch = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(z) < uint32(ch) {
		goto ax
	}
ay:
	p = 0
	goto C
ax:
	ci = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aM = ci + z<<4
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if cj != 0 {
		O = aM
		goto j
	}
	goto ay
az:
	O = aL
	goto j
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aQ != -1 {
		aP = aQ
		goto ao
	}
	goto az
ap:
	cH = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(G))) = cI
	P = ao
	Q = b + 48
	goto aq
}
func Fn6729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bl, d, b, bm, bn, bo, ab, bp, bq, br, e, bs, bt, g, bu, bv int32
	var bw, ac, bx, ad, y, J, by, ae, bz, bA, af, z, ag, bB, l, n int32
	var ah, bC, K, ai, aj, bD, ak, bE, al, am, an, A, ao, B, ap, aq int32
	var ar, as, at, au, h, i, av, aw, ax, ay, az, aA, aB, aC, bF, bG int32
	var o, aD, bH, bI, bJ, aE, bK, L, bL, bM, bN, bO, N, bP, O, P int32
	var Q, R, bQ, C, aF, aG, aH, aI, p, v, bR, aJ, bS, q, bT, bU int32
	var S, bV, c, bW, bX, bY, bZ, b0, f, b1, b2, b3, aK, b4, aL, D int32
	var T, b5, aM, b6, b7, aN, E, aO, b8, r, s, aP, b9, U, aQ, aR int32
	var ca, aS, cb, aT, aU, aV, F, aW, G, aX, aY, aZ, a0, a1, a2, j int32
	var k, a3, a4, a5, a6, a7, a8, a9, ba, cc, cd, V, ce, cf, cg, ch int32
	var bb, bc, ci, bd, cj, ck, cl, cm, W, cn, X, Y, Z, aa, co, H int32
	var be, bf, bg, bh, t, w, cp, bi, cq, u, cr, cs, x, I, ct, cu int32
	var cv, cw, bj, cx, cy, cz, cA, cB, bk, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int64
	var cU, cV, cW, cX, cY, cZ int64
	_, _, _ = bp, ck, cC
	bl = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bm != 1 {
		goto i
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if bn != 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, _consts[29]))
	ab = 0
	bp = Fn10008(m, bo, ab, 8832904, ab)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
i:
	switch l2 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	if l3 == 0 {
		goto p
	}
	e = l3
q:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g = Fn9490(m, (bs-int32(uint32(bt^-1)>>30)&1)<<4+4216)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.MemoryFill(m, g, int32(0), int32(116))
	bv = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bv
	bw = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bw
	ac = g + 4168
	Fn11602(m, ac, e)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))) = ad
	y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if y == ad {
		goto d
	}
	J = g + 4200
	by = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if by&2 == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if ae == 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, _consts[34]))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+ae)))
	af = bA
r:
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = z + y<<4
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bB != 1 {
		goto s
	}
	an = y & 3
	if an != 0 {
		goto t
	}
	at = J
	au = z
u:
	if uint32((y-1)&268435455) < 3 {
		goto d
	}
	h = at
	i = au
v:
	cG = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = cH
	av = 24
	cI = *(*int64)(unsafe.Add(a, uint32(i+av)))
	*(*int64)(unsafe.Add(a, uint32(h+av))) = cI
	aw = 16
	cJ = *(*int64)(unsafe.Add(a, uint32(i+aw)))
	*(*int64)(unsafe.Add(a, uint32(h+aw))) = cJ
	ax = 40
	cK = *(*int64)(unsafe.Add(a, uint32(i+ax)))
	*(*int64)(unsafe.Add(a, uint32(h+ax))) = cK
	ay = 32
	cL = *(*int64)(unsafe.Add(a, uint32(i+ay)))
	*(*int64)(unsafe.Add(a, uint32(h+ay))) = cL
	az = 48
	cM = *(*int64)(unsafe.Add(a, uint32(i+az)))
	*(*int64)(unsafe.Add(a, uint32(h+az))) = cM
	aA = 56
	cN = *(*int64)(unsafe.Add(a, uint32(i+aA)))
	*(*int64)(unsafe.Add(a, uint32(h+aA))) = cN
	aB = -64
	aC = i - aB
	if aC != ag {
		h = h - aB
		i = aC
		goto v
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l4))) = ac
	bF = Fn6726(m, l1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+188))
	bH = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bI = *(*int32)(unsafe.Add(a, _consts[32]))
	if bH != bI {
		goto w
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bM&64 == 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if bO != 1 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if N == 0 {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(N)))
	if bP != 23127440 {
		goto e
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	P = d + -24
	Q = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if Q == O {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	if R == 0 {
		goto k
	}
	if P == 0 {
		aH = R
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)+60))
	aF = bQ
	aG = R
A:
	*(*int32)(unsafe.Add(a, uint32(P))) = aF
	aH = aG
z:
	aI = aH
B:
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if p == 0 {
		S = O
		goto f
	}
	v = Fn9490(m, p&-8+24)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	aJ = v + 16
	if p != 0 {
		goto C
	}
D:
	bS = 0
	*(*uint8)(unsafe.Add(a, uint32(p+aJ))) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	goto b
a:
	return
n:
	cB = *(*int32)(unsafe.Add(a, _consts[29]))
	bk = 0
	cC = Fn10008(m, cB, bk, 8901610, bk)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto b
o:
	if l3 == 0 {
		goto E
	}
	c = l3
F:
	bW = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d + -44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + -48
	bX = Fn9565(m, l0, 9289042, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == -1 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = Fn9490(m, (bZ-int32(uint32(b0^-1)>>30)&1)<<4+4216)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.MemoryFill(m, f, int32(0), int32(116))
	b2 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b2
	b3 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = b3
	aK = f + 4168
	Fn11602(m, aK, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = aL
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if D == aL {
		goto g
	}
	T = f + 4200
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if b5&2 == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if aM == 0 {
		goto l
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[34]))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+aM)))
	aN = b7
G:
	E = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = E + D<<4
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b8 != 1 {
		goto H
	}
	aV = D & 3
	if aV != 0 {
		goto I
	}
	a1 = T
	a2 = E
J:
	if uint32((D-1)&268435455) < 3 {
		goto g
	}
	j = a1
	k = a2
K:
	cQ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(j))) = cR
	a3 = 24
	cS = *(*int64)(unsafe.Add(a, uint32(k+a3)))
	*(*int64)(unsafe.Add(a, uint32(j+a3))) = cS
	a4 = 16
	cT = *(*int64)(unsafe.Add(a, uint32(k+a4)))
	*(*int64)(unsafe.Add(a, uint32(j+a4))) = cT
	a5 = 40
	cU = *(*int64)(unsafe.Add(a, uint32(k+a5)))
	*(*int64)(unsafe.Add(a, uint32(j+a5))) = cU
	a6 = 32
	cV = *(*int64)(unsafe.Add(a, uint32(k+a6)))
	*(*int64)(unsafe.Add(a, uint32(j+a6))) = cV
	a7 = 48
	cW = *(*int64)(unsafe.Add(a, uint32(k+a7)))
	*(*int64)(unsafe.Add(a, uint32(j+a7))) = cW
	a8 = 56
	cX = *(*int64)(unsafe.Add(a, uint32(k+a8)))
	*(*int64)(unsafe.Add(a, uint32(j+a8))) = cX
	a9 = -64
	ba = k - a9
	if ba != aO {
		j = j - a9
		k = ba
		goto K
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l4))) = aK
	cc = Fn6726(m, l1)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == -1 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+188))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	cg = *(*int32)(unsafe.Add(a, _consts[31]))
	if cf != cg {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if cm != 1 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if W == 0 {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(W)))
	if cn != 23127440 {
		goto h
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = d + -24
	Z = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if Z == X {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	if aa == 0 {
		goto m
	}
	if Y == 0 {
		bg = aa
		goto M
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	be = co
	bf = aa
N:
	*(*int32)(unsafe.Add(a, uint32(Y))) = be
	bg = bf
M:
	bh = bg
O:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t == 0 {
		x = X
		goto c
	}
	w = Fn9490(m, t&-8+24)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	bi = w + 16
	if t != 0 {
		goto P
	}
Q:
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(bi+t))) = uint8(cq)
	x = w
c:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if ct&64 == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = I
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = cv
	cw = *(*int32)(unsafe.Add(a, _consts[29]))
	bj = d + -24
	if bj != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[35])) = cw
	*(*int32)(unsafe.Add(a, _consts[36])) = 1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	cy = Fn6730(m, f, cx)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(d+-24)))
	*(*int64)(unsafe.Add(a, _consts[35])) = base.I64_rotl(cZ, int64(32))
	if cy != -1 {
		goto b
	}
	Fn11805(m, l4)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 1
	goto b
p:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = br
	goto q
j:
	af = e + 32
	goto r
s:
	l = J
	n = z
V:
	ah = 4
	bC = *(*int32)(unsafe.Add(a, uint32(n+ah)))
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = 8
	aj = *(*int32)(unsafe.Add(a, uint32(n+ai)))
	*(*int32)(unsafe.Add(a, uint32(l+ai))) = aj
	*(*int32)(unsafe.Add(a, uint32(l+ah))) = bC
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if aj&65280 != 0 {
		goto W
	}
X:
	ak = 12
	bE = *(*int32)(unsafe.Add(a, uint32(n+ak)))
	*(*int32)(unsafe.Add(a, uint32(l+ak))) = bE
	al = 16
	am = n + al
	if am != ag {
		l = l + al
		n = am
		goto V
	}
	goto d
W:
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bD + 1
	goto X
t:
	A = J
	ao = an
	B = z
Y:
	cE = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(A))) = cF
	ap = 16
	aq = A + ap
	ar = B + ap
	as = ao - 1
	if as != 0 {
		A = aq
		ao = as
		B = ar
		goto Y
	}
	at = aq
	au = ar
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bJ&64 != 0 {
		goto Z
	}
	aE = 262
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	bK = *(*int32)(unsafe.Add(a, uint32(l4)))
	L = 0
	Fn10039(m, aD, bK, e, L, 1, d+-24, L, L)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
Z:
	aE = 6
	goto aa
x:
	bN = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bN + 1
	goto y
f:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto ab
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bT&64 != 0 {
		S = q
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bU + 1
	S = q
	goto f
k:
	C = 0
	if P == C {
		aI = C
		goto B
	}
	aF = C
	aG = C
	goto A
C:
	base.MemoryCopy(m, aJ, aI, p)
	goto D
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	goto b
E:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c = bV
	goto F
l:
	aN = c + 32
	goto G
H:
	r = T
	s = E
ac:
	aP = 4
	b9 = *(*int32)(unsafe.Add(a, uint32(s+aP)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = 8
	aR = *(*int32)(unsafe.Add(a, uint32(s+aQ)))
	*(*int32)(unsafe.Add(a, uint32(r+aQ))) = aR
	*(*int32)(unsafe.Add(a, uint32(r+aP))) = b9
	*(*int32)(unsafe.Add(a, uint32(r))) = U
	if aR&65280 != 0 {
		goto ad
	}
ae:
	aS = 12
	cb = *(*int32)(unsafe.Add(a, uint32(s+aS)))
	*(*int32)(unsafe.Add(a, uint32(r+aS))) = cb
	aT = 16
	aU = s + aT
	if aU != aO {
		r = r + aT
		s = aU
		goto ac
	}
	goto g
ad:
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ca + 1
	goto ae
I:
	F = T
	aW = aV
	G = E
af:
	cO = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(F))) = cP
	aX = 16
	aY = F + aX
	aZ = G + aX
	a0 = aW - 1
	if a0 != 0 {
		F = aY
		aW = a0
		G = aZ
		goto af
	}
	a1 = aY
	a2 = aZ
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	ch = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if ch&64 != 0 {
		goto ag
	}
	bb = 262
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bc
	ci = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if ci&64 != 0 {
		goto ai
	}
	bd = 262
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bd
	cj = *(*int32)(unsafe.Add(a, uint32(l4)))
	ck = Fn11440(m, cj, c, c+188, 8487986, 11, 0, 2, d+-24, d+-40)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
ag:
	bb = 6
	goto ah
ai:
	bd = 6
	goto aj
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto ak
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if cr&64 != 0 {
		x = u
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cs + 1
	x = u
	goto c
m:
	H = 0
	if Y == H {
		bh = H
		goto O
	}
	be = H
	bf = H
	goto N
P:
	base.MemoryCopy(m, bi, bh, t)
	goto Q
ak:
	x = 0
	goto c
R:
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cu + 1
	goto S
T:
	cY = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(bj))) = base.I64_rotl(cY, int64(32))
	goto U
}
func Fn6865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, aC, b, aD, aE, aF, aG, K, aH, k, i, aI, L, aJ, o, s int32
	var N, aK, aL, z, O, t, P, Q, aM, R, aN, aO, A, j, p, aP int32
	var S, B, T, U, V, W, X, c, f, Y, aQ, Z, aR, l, aS, aa int32
	var C, ab, ac, ad, ae, af, d, g, ag, aT, D, ah, aU, aV, n, u int32
	var ai, aj, aW, ak, al, am, aX, E, an, aY, v, ao, aZ, ap, aq, a0 int32
	var ar, a1, a2, F, w, G, H, a3, e, x, as, a4, a5, at, au, av int32
	var a6, aw, ax, ay, a7, I, az, a8, y, aA, a9, aB, q, r, ba, bb int32
	var bc, J int32
	var bd, be int64
	_, _, _ = aN, a1, bb
	h = 0
	aC = m.G0
	b = aC - 16
	m.G0 = b
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 11
	aF = Fn9565(m, aE, 8990908, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == -1 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	i = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if i <= 0 {
		goto d
	}
	if K&1 == 0 {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aI&4 == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if A <= 0 {
		goto j
	}
	j = A
e:
	p = Fn9504(m, j, 16, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	S = j & 7
	if S != 0 {
		goto k
	}
	X = p
l:
	if 7 <= uint32((j-1)&268435455) {
		goto m
	}
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	F = aR
	w = p
	G = j
	H = Z
o:
	if F == 0 {
		q = w
		r = G
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	e = a3
	x = 0
	as = F
p:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if a4&4 != 0 {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = a5
	au = x
	av = e + 24
r:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if a6 != 0 {
		goto s
	}
t:
	aB = as - 1
	if aB != 0 {
		e = av
		x = au
		as = aB
		goto p
	}
	q = w
	r = G
c:
	ba = *(*int32)(unsafe.Add(a, _consts[37]))
	bb = Fn9574(m, l1, ba)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(J-8))) = -1
	*(*int32)(unsafe.Add(a, uint32(J-12))) = q
	*(*int32)(unsafe.Add(a, uint32(J-16))) = r
b:
	m.G0 = b + 16
	return
a:
	return
j:
	F = A
	w = h
	G = h
	H = k
	goto o
f:
	a0 = *(*int32)(unsafe.Add(a, _consts[38]))
	ar = 0
	a1 = Fn10008(m, a0, ar, 8496604, ar)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
d:
	if i <= 0 {
		goto u
	}
	if K&1 != 0 {
		q = h
		r = h
		goto c
	}
	l = Fn9504(m, i, 16, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	aa = i & 7
	if aa != 0 {
		goto v
	}
	af = l
w:
	if 7 <= uint32((i-1)&268435455) {
		goto x
	}
y:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aT)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ah != 0 {
		goto z
	}
A:
	q = l
	r = i
	goto c
i:
	L = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if L == 0 {
		j = 1
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	o = aJ + 16
	s = h
	N = L * 24
B:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o-8))))
	if aK != 0 {
		goto C
	}
	t = s
D:
	P = 24
	Q = N - P
	if Q != 0 {
		o = o + P
		s = t
		N = Q
		goto B
	}
	if uint32(t) < 2147483647 {
		j = t + 1
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, _consts[38]))
	R = 0
	aN = Fn10008(m, aM, R, 8907148, R)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
C:
	aL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if aL != 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 0 {
		goto f
	}
	if uint32(s) < uint32(z) {
		goto E
	}
	O = s
F:
	t = O
	goto D
E:
	O = z
	goto F
k:
	B = p
	T = S
G:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(B+8))) = U
	V = B + 16
	W = T - U
	if W != 0 {
		B = V
		T = W
		goto G
	}
	X = V
	goto l
m:
	c = X
H:
	f = 1
	*(*int32)(unsafe.Add(a, uint32(c+120))) = f
	*(*int32)(unsafe.Add(a, uint32(c+104))) = f
	*(*int32)(unsafe.Add(a, uint32(c+88))) = f
	*(*int32)(unsafe.Add(a, uint32(c+72))) = f
	*(*int32)(unsafe.Add(a, uint32(c+56))) = f
	*(*int32)(unsafe.Add(a, uint32(c+40))) = f
	*(*int32)(unsafe.Add(a, uint32(c+24))) = f
	*(*int32)(unsafe.Add(a, uint32(c+8))) = f
	Y = c + 128
	if Y != p+j<<4 {
		c = Y
		goto H
	}
	goto n
u:
	q = h
	r = h
	goto c
v:
	C = l
	ab = aa
I:
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(C+8))) = ac
	ad = C + 16
	ae = ab - ac
	if ae != 0 {
		C = ad
		ab = ae
		goto I
	}
	af = ad
	goto w
x:
	d = af
J:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(d+120))) = g
	*(*int32)(unsafe.Add(a, uint32(d+104))) = g
	*(*int32)(unsafe.Add(a, uint32(d+88))) = g
	*(*int32)(unsafe.Add(a, uint32(d+72))) = g
	*(*int32)(unsafe.Add(a, uint32(d+56))) = g
	*(*int32)(unsafe.Add(a, uint32(d+40))) = g
	*(*int32)(unsafe.Add(a, uint32(d+24))) = g
	*(*int32)(unsafe.Add(a, uint32(d+8))) = g
	ag = d + 128
	if ag != l+i<<4 {
		d = ag
		goto J
	}
	goto y
z:
	aU = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(D)+16))
	n = aV
	u = 0
	ai = ah
K:
	aj = n + 8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if aW != 0 {
		goto L
	}
	ap = u
M:
	aq = ai - 1
	if aq != 0 {
		n = n + (aU<<1&8 ^ 24)
		u = ap
		ai = aq
		goto K
	}
	goto A
L:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak&65280 == 0 {
		v = n
		goto g
	}
	if ak&255 == 10 {
		goto N
	}
	E = n
O:
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	aY = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aY + 1
	v = E
g:
	bd = *(*int64)(unsafe.Add(a, uint32(v)))
	ao = l + u<<4
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(ao))) = bd
	ap = u + 1
	goto M
N:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	am = al + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(al)+17)))
	if aX == 0 {
		v = am
		goto g
	}
	E = am
	goto O
q:
	at = x
	au = x + 1
	av = e + 16
	goto r
s:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aw&65280 == 0 {
		y = e
		goto h
	}
	if aw&255 == 10 {
		goto P
	}
	I = e
Q:
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
	y = I
h:
	be = *(*int64)(unsafe.Add(a, uint32(y)))
	aA = w + at<<4
	a9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(aA))) = be
	goto t
P:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	ay = ax + 8
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+17)))
	if a7 == 0 {
		y = ay
		goto h
	}
	I = ay
	goto Q
}
func Fn7092(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, b, I, aq, ar, as, at, g, au, av, k, aw, ax, w, ay, az int32
	var aA, aB, aC, aD, J, x, d, K, l, aE, y, aF, L, aG, aH, aI int32
	var N, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, c, O, aT, aU, z int32
	var A, aV, P, B, Q, n, o, aW, R, aX, aY, S, C, T, D, p int32
	var q, U, aZ, a0, a1, V, a2, W, a3, X, Y, r, a4, a5, Z, E int32
	var s, a6, a7, F, a8, a9, aa, ba, t, bb, bc, bd, be, bf, bg, ab int32
	var ac, bh, bi, bj, bk, bl, bm, h, i, bn, j, u, ad, ae, e, af int32
	var ag, bo, ah, bp, ai, bq, br, G, aj, v, ak, bs, al, am, bt, an int32
	var ao, bu, f, bv, bw, bx, H, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO int32
	_, _ = aT, bN
	ap = m.G0
	b = ap - 80
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 76
	ar = Fn9565(m, aq, 8580701, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == -1 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	au = Fn8017(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aw != 120 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ax != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 2
	w = Fn8022(m, b - -64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aA = Fn8023(m, w, b+68, g+az, b - -64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if aC != 4 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	J = aD - 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x < 0 {
		goto b
	}
	if x != 0 {
		goto o
	}
	f = J
p:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bv != 59 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f + 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bw != 109 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f + 2
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if bx != 58 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f + 3
	H = Fn8022(m, b - -64)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bA = Fn8023(m, H, b+68, g+bz, b - -64)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto b
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if bC != 7 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	Fn9573(m, I, bD)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8018(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
c:
	m.G0 = b + 80
	return
a:
	return
b:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8018(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = bK - bL
	bM = *(*int32)(unsafe.Add(a, _consts[39]))
	bN = Fn10008(m, bM, 0, 8541100, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
o:
	d = I + -64
	K = x + 1
q:
	l = Fn8022(m, b - -64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aF != 59 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	switch L - 67 {
	case 0, 12:
		goto r
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto b
	default:
	}
	if L != 114 {
		goto b
	}
r:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = Fn8023(m, l, b+68, g+aG, b - -64)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aJ == 44 {
		goto s
	}
t:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aN != 8 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = Fn7071(m, b+56, d, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == -1 {
		goto u
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if c != 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aZ&4 != 0 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(W+(a3|q)<<2)))
	if X == -1 {
		E = U
		goto d
	}
	Y = X
x:
	r = Y + W
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a4 != q {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if a5 != 0 {
		goto g
	}
	s = r
h:
	if s == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	t = a6
y:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if bb != 0 {
		goto z
	}
A:
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	Fn8021(m, b - -64, b+24)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
i:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if bg != 0 {
		goto B
	}
	ab = 0
C:
	ac = Fn7069(m, d, bf, ab)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if ac != 0 {
		goto D
	}
	Fn11805(m, b+40)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	if bj == 0 {
		goto b
	}
E:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8018(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto c
F:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = bu
	goto p
D:
	h = b + 40
	i = ac + 8
	bn = *(*int32)(unsafe.Add(a, uint32(b - -64)))
	j = bn + 32
G:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u <= 0 {
		goto j
	}
	ad = u & 3
	ae = 0
	if 4 <= uint32(u) {
		goto H
	}
	aj = ae
I:
	v = j + aj<<2 + 8
	ak = ad
J:
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if h == bs {
		goto K
	}
L:
	al = ak - 1
	if al != 0 {
		v = v + 4
		ak = al
		goto J
	}
j:
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if am != 0 {
		j = am
		goto G
	}
	Fn11805(m, b+40)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	an = 1
	ao = K - an
	if uint32(an) < uint32(ao) {
		K = ao
		goto q
	}
	goto F
f:
	Fn11805(m, b+40)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aL = Fn8023(m, b+40, b+68, g+aK, b - -64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto f
	}
	goto t
u:
	Fn11805(m, b+40)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	if aS != 0 {
		goto E
	}
	goto b
k:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a8&64 != 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto l
	}
	Fn9443(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
l:
	if F == 0 {
		goto i
	}
	t = F
	goto y
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	F = a7
	goto k
v:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		goto N
	}
	z = O
O:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(A+(aV|z)<<2)))
	if P == -1 {
		goto P
	}
	B = P + A
	Q = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if Q == c {
		D = B
		goto m
	}
	n = B
	o = Q
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aW != z {
		goto e
	}
	if o == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != aX {
		goto e
	}
	aY = Fn28009(m, o+16, c+16, R)
	a = m.M
	if aY == 0 {
		D = n
		goto m
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S == -1 {
		goto R
	}
	C = S + A
	T = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if T != c {
		n = C
		o = T
		goto Q
	}
	D = C
m:
	p = D
n:
	if p != 0 {
		goto M
	}
	F = 0
	goto k
N:
	aT = Fn11774(m, c)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = aU
	goto O
P:
	p = 0
	goto n
R:
	p = 0
	goto n
d:
	s = E
	goto h
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(q) < uint32(a0) {
		goto S
	}
T:
	s = 0
	goto h
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	V = a1 + q<<4
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if a2 != 0 {
		E = V
		goto d
	}
	goto T
U:
	E = U
	goto d
g:
	Z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if Z != -1 {
		Y = Z
		goto x
	}
	goto U
z:
	Fn8021(m, b - -64, t+8)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto A
B:
	ab = b + 40
	goto C
H:
	e = j + 20
	af = ae
V:
	ag = e - 12
	bo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if h == bo {
		goto W
	}
X:
	ah = e - 8
	bp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if h == bp {
		goto Y
	}
Z:
	ai = e - 4
	bq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if h == bq {
		goto aa
	}
ab:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == br {
		goto ac
	}
ad:
	G = af + 4
	if u&2147483644 != G {
		e = e + 16
		af = G
		goto V
	}
	if ad == 0 {
		goto j
	}
	aj = G
	goto I
W:
	*(*int32)(unsafe.Add(a, uint32(ag))) = i
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(ah))) = i
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(ai))) = i
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	goto ad
K:
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	goto L
}
func Fn7181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bZ, b, b0, b1, aW, b2, b3, b4, b5, j, b6, b7, b8, k, b9 int32
	var aX, Y, D, ca, cb, Z, aa, cc, aY, cd, ab, ac, ce, aZ, ad, cf int32
	var f, cg, ae, c, E, F, s, ch, a0, ci, af, ag, cj, a1, ck, ah int32
	var ai, cl, a2, Q, a3, t, G, cm, e, cn, co, u, cp, r, aj, a4 int32
	var cq, cr, a5, a6, ak, cs, ct, cu, a7, cv, H, a8, cw, cx, a9, ba int32
	var cy, R, cz, cA, bb, bc, bd, cB, S, be, cC, bf, cD, bg, bh, bi int32
	var al, am, cE, v, cF, cG, cH, d, cI, I, cJ, cK, J, w, cL, bj int32
	var cM, an, ao, cN, bk, bl, cO, ap, aq, cP, bm, bn, T, cQ, bo, K int32
	var cR, cS, cT, ar, bp, h, x, cU, bq, cV, as, at, cW, br, cX, au int32
	var av, cY, bs, l, bt, cZ, c0, aw, ax, c1, bu, ay, az, c2, bv, y int32
	var c3, c4, aA, c5, c6, c7, c8, c9, z, A, da, bw, db, dc, dd, de int32
	var n, df, bx, dg, by, dh, di, dj, bz, dk, dl, dm, dn, bA, do, dp int32
	var dq, dr, ds, dt, U, du, bB, dv, bC, dw, dx, dy, dz, dA, dB, bD int32
	var dC, dD, g, dE, bE, o, L, bF, bG, aB, dF, bH, dG, bI, dH, dI int32
	var bJ, dJ, V, bK, dK, bL, dL, N, p, dM, dN, aC, aD, dO, bM, dP int32
	var aE, aF, dQ, bN, O, dR, bO, dS, bP, i, B, dT, bQ, dU, aG, aH int32
	var dV, bR, dW, aI, aJ, dX, bS, q, bT, dY, dZ, aK, aL, d0, bU, aM int32
	var aN, d1, bV, C, W, aO, d2, P, d3, aP, aQ, bW, d4, d5, d6, aR int32
	var d7, bX, aS, aT, d8, bY, aU, aV int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei int64
	X = 0
	bZ = m.G0
	b = bZ - 144
	m.G0 = b
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch b0 - 7 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		j = X
	}
o:
	d9 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ee
	b6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(b) <= uint32(b6) {
		goto J
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if b8 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k = b + 112
	if l2 != 0 {
		goto L
	}
	aX = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 96
	Y = b + 76
	D = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ca&4 != 0 {
		goto N
	}
	if D != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
p:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = Fn11282(m, j, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ae = X
	c = j
P:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b+76)))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a0 = ch & 4
	if a0 != 0 {
		goto Q
	}
	if uint32(F) <= uint32(s) {
		t = E
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = s
	ai = ck + s*24 + 8
R:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cl != 0 {
		Q = ah
		goto q
	}
	a2 = ah + 1
	if F != a2 {
		ah = a2
		ai = ai + 24
		goto R
	}
	t = E
b:
	G = t
S:
	if G == 0 {
		P = ae
		goto i
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if cm != 12 {
		d = G
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch cn {
	case 0:
		goto T
	default:
	case 10:
		d = e
		goto c
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if co != 8 {
		d = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(u)+15)))
	if cp&64 != 0 {
		goto U
	}
	cz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+184))
	bb = *(*int32)(unsafe.Add(a, uint32(cA+(e-u-32)>>2)))
	if bb != 0 {
		am = bb
		goto V
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+108))
	if bd != 0 {
		goto W
	}
X:
	bi = 0
Y:
	al = bi
Z:
	if al == 0 {
		d = e
		goto c
	}
	am = al
V:
	cE = *(*int32)(unsafe.Add(a, uint32(am)+28))
	if cE&33554431 == 0 {
		d = e
		goto c
	}
	v = Fn9465(m)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v))) = 111669149697
	eg = *(*int64)(unsafe.Add(a, uint32(e)))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = cG
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = eg
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	Fn10111(m, v+24, am)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	d = e
c:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cI != 10 {
		goto aa
	}
ab:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = *(*int32)(unsafe.Add(a, uint32(b+76)))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = cL & 4
	if bj != 0 {
		goto ac
	}
	if uint32(w) < uint32(J) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
d:
	bp = b + 76
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = *(*int32)(unsafe.Add(a, uint32(bp)))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bq = cU & 4
	if bq != 0 {
		goto ae
	}
	if uint32(h) <= uint32(x) {
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = x
	av = cX + x*24 + 8
af:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if cY != 0 {
		l = au
		goto r
	}
	bs = au + 1
	if h != bs {
		au = bs
		av = av + 24
		goto af
	}
e:
	c3 = *(*int32)(unsafe.Add(a, _consts[41]))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c3+f*12)+4)) = c4
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if l3 == 0 {
		goto s
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	if c5 != 7 {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c6
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if c8 == 10 {
		goto ag
	}
	z = d
ah:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	da = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(da) < 2 {
		goto ai
	}
	bw = Fn11286(m, A)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if dc&64 != 0 {
		n = bw
		goto t
	}
	dd = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = dd - 1
	de = *(*int32)(unsafe.Add(a, uint32(z)))
	n = de
t:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if df&32 == 0 {
		goto aj
	}
	bA = 0
	Fn11878(m, bA, 8907198, bA)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	P = -1
i:
	d3 = *(*int32)(unsafe.Add(a, _consts[41]))
	aP = d3 + f*12
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 4294967293 < uint32(aQ-1) {
		goto u
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+10)))
	if bW == 255 {
		goto u
	}
	d4 = bW - 1
	*(*uint8)(unsafe.Add(a, uint32(aQ)+10)) = uint8(d4)
u:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if f != d5 {
		goto ak
	}
al:
	d6 = *(*int32)(unsafe.Add(a, _consts[42]))
	if d6-1 == f {
		goto am
	}
an:
	aV = P
v:
	m.G0 = b + 144
	return aV
I:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+56))
	b4 = m.T0[b3].(func(*base.Module, int32) int32)(m, aW)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	j = b4
	goto o
H:
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = b1
	goto o
a:
	return 0
J:
	Fn10096(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aV = -1
	goto v
K:
	aV = X
	goto v
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b9
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ef
	aX = 3
	goto M
k:
	*(*int32)(unsafe.Add(a, uint32(Y))) = ad
	goto p
w:
	ad = D
	goto k
O:
	cd = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ab = 0
	ac = cd + 8
ao:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ce != 0 {
		ad = ab
		goto k
	}
	aZ = ab + 1
	if D != aZ {
		ab = aZ
		ac = ac + 24
		goto ao
	}
	goto w
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Z = 0
	aa = cb + 8
aq:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cc != 0 {
		ad = Z
		goto k
	}
	aY = Z + 1
	if D != aY {
		Z = aY
		aa = aa + 16
		goto aq
	}
	goto w
N:
	if D != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	goto p
q:
	if uint32(F) <= uint32(Q) {
		t = E
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a0 != 0 {
		goto ar
	}
	t = a3 + Q*24
	goto b
Q:
	if uint32(F) <= uint32(s) {
		t = E
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = s
	ag = ci + s<<4 + 8
as:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cj != 0 {
		Q = af
		goto q
	}
	a1 = af + 1
	if F != a1 {
		af = a1
		ag = ag + 16
		goto as
	}
	t = E
	goto b
ar:
	G = a3 + Q<<4
	goto S
l:
	d2 = *(*int32)(unsafe.Add(a, _consts[1]))
	if d2 == 0 {
		ae = W
		c = aO
		goto P
	}
	P = W
	goto i
T:
	bP = b + 76
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = *(*int32)(unsafe.Add(a, uint32(bP)))
	dT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bQ = dT & 4
	if bQ != 0 {
		goto at
	}
	if uint32(i) <= uint32(B) {
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = B
	aJ = dW + B*24 + 8
au:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if dX != 0 {
		q = aI
		goto x
	}
	bS = aI + 1
	if i != bS {
		aI = bS
		aJ = aJ + 24
		goto au
	}
f:
	W = ae
	aO = c
	goto l
U:
	r = u
av:
	aj = (e - r - 32) >> 4
	if aj < 0 {
		goto y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(a4)+24))
	if cq <= aj {
		goto y
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a4)+184))
	a5 = *(*int32)(unsafe.Add(a, uint32(cr+aj<<2)))
	if a5 == 0 {
		ba = r
		goto z
	}
	R = a5
m:
	al = R
	goto Z
z:
	cy = Fn11601(m, ba, e)
	a = m.M
	R = cy
	goto m
aw:
	cw = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+184))
	a9 = *(*int32)(unsafe.Add(a, uint32(cx+(e-H-32)>>2)))
	if a9 != 0 {
		R = a9
		goto m
	}
	ba = H
	goto z
y:
	a6 = 0
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ak < a6 {
		R = a6
		goto m
	}
	if 1073741824 <= uint32(ak) {
		goto ax
	}
	H = r
	a8 = ak
ay:
	if a8&1073741824 != 0 {
		r = H
		goto av
	}
	goto aw
ax:
	cs = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ct = Fn11333(m, 25638692, cs)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	H = a7
	a8 = cv
	goto ay
W:
	cB = *(*int32)(unsafe.Add(a, uint32(bc)+104))
	S = cB
	be = bd * 24
az:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(S+8))))
	if cC != 0 {
		goto aA
	}
aB:
	bg = 24
	bh = be - bg
	if bh != 0 {
		S = S + bg
		be = bh
		goto az
	}
	goto X
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(S)))
	cD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cD == e-u {
		bi = bf
		goto Y
	}
	goto aB
aa:
	I = Fn9465(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = 111669149697
	eh = *(*int64)(unsafe.Add(a, uint32(d)))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cK
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = eh
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	goto ab
n:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ar
	goto d
A:
	if uint32(J) <= uint32(T) {
		goto aC
	}
	if bj != 0 {
		goto aD
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bo = cQ + T*24
	K = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if K != 0 {
		goto aE
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	*(*int32)(unsafe.Add(a, uint32(k))) = cT
aF:
	ar = 4
	goto n
ad:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = w
	aq = cO + w*24 + 8
aG:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if cP != 0 {
		T = ap
		goto A
	}
	bm = 1
	bn = ap + bm
	if J != bn {
		ap = bn
		aq = aq + 24
		goto aG
	}
	ar = bm
	goto n
aH:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = w
	ao = cM + w<<4 + 8
aI:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if cN != 0 {
		T = an
		goto A
	}
	bk = 1
	bl = an + bk
	if J != bl {
		an = bl
		ao = ao + 16
		goto aI
	}
	ar = bk
	goto n
ac:
	if uint32(w) < uint32(J) {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	goto d
aC:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	goto d
aD:
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	goto aF
aE:
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if cR&64 == 0 {
		cS = *(*int32)(unsafe.Add(a, uint32(K)))
		*(*int32)(unsafe.Add(a, uint32(K))) = cS + 1
		*(*int32)(unsafe.Add(a, uint32(k)+8)) = 262
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 6
	goto d
r:
	if uint32(h) <= uint32(l) {
		goto e
	}
	bt = h - 1
	if bq != 0 {
		goto aJ
	}
	if l == bt {
		y = h
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = c0 + l*24 + 32
	az = l + 1
aK:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if c2 == 0 {
		goto aL
	}
	y = az
g:
	*(*int32)(unsafe.Add(a, uint32(bp))) = y
	goto e
ae:
	if uint32(h) <= uint32(x) {
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = x
	at = cV + x<<4 + 8
aM:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cW != 0 {
		l = as
		goto r
	}
	br = as + 1
	if h != br {
		as = br
		at = at + 16
		goto aM
	}
	goto e
aN:
	aw = cZ + l<<4 + 24
	ax = l + 1
aO:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if c1 == 0 {
		goto aP
	}
	y = ax
	goto g
aJ:
	if l == bt {
		y = h
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto aN
aP:
	bu = ax + 1
	if bu != h {
		aw = aw + 16
		ax = bu
		goto aO
	}
	y = h
	goto g
aL:
	bv = az + 1
	if bv != h {
		ay = ay + 24
		az = bv
		goto aK
	}
	y = h
	goto g
B:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+121)))
	if du == 0 {
		goto C
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dv = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dv - 1
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	if bC != 0 {
		goto C
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn9443(m, dw)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
C:
	if U == -1 {
		goto aQ
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch dy - 7 {
	case 0:
		goto aR
	case 1:
		goto aS
	default:
	}
	Fn11880(m, 8490398, 0)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	P = -1
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aA
	dp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dq
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dp
	dr = Fn10037(m, b+24, l0+48)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn11805(m, b+80)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	U = dr
	goto B
ag:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)))
	z = c9 + 8
	goto ah
ai:
	n = A
	goto t
aj:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = dg + by
	dh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dh | 32
	di = Fn7181(m, l0, z, l2, by)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+16)))
	if dk != 7 {
		goto D
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if n != dl {
		goto D
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dm & -33
D:
	Fn11805(m, b+8)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	U = di
	goto B
aQ:
	P = -1
	goto i
aS:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	dC = *(*int32)(unsafe.Add(a, uint32(bD)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+56))
	g = m.T0[dD].(func(*base.Module, int32) int32)(m, bD)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, _consts[41]))
	o = bE + f*12
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if g != L {
		goto aT
	}
aU:
	dR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bO = dR
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	W = U
	aO = g
	goto l
aR:
	dz = Fn11285(m, f, l1)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dz
	dB = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = U
	aO = dB
	goto l
aT:
	bF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f != bF {
		goto aW
	}
	V = L
aX:
	if 4294967293 < uint32(V-1) {
		goto E
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(V)+10)))
	if bK == 255 {
		goto E
	}
	dK = bK - 1
	*(*uint8)(unsafe.Add(a, uint32(V)+10)) = uint8(dK)
E:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if bL != 255 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	N = *(*int32)(unsafe.Add(a, uint32(g)+20))
	p = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dM&4 != 0 {
		goto a0
	}
	if uint32(N) <= uint32(p) {
		O = p
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aE = p
	aF = dP + p*24 + 8
a1:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if dQ != 0 {
		O = aE
		goto j
	}
	bN = aE + 1
	if N != bN {
		aE = bN
		aF = aF + 24
		goto a1
	}
a2:
	O = N
j:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	goto aU
aW:
	bG = bF
a3:
	aB = bE + bG*12
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if g == dF {
		goto a4
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if bJ != f {
		bG = bJ
		goto a3
	}
	Fn11284(m, f)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(o)))
	V = dJ
	goto aX
a4:
	if 4294967293 < uint32(L-1) {
		goto F
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(L)+10)))
	if bH == 255 {
		goto F
	}
	dG = bH - 1
	*(*uint8)(unsafe.Add(a, uint32(L)+10)) = uint8(dG)
F:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if bI != 255 {
		goto a5
	}
a6:
	ei = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(o))) = ei
	Fn11284(m, f)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bO = dI
	goto aV
a5:
	dH = bI + 1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(dH)
	goto a6
aY:
	dL = bL + 1
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(dL)
	goto aZ
a0:
	if uint32(N) <= uint32(p) {
		O = p
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aC = p
	aD = dN + p<<4 + 8
a7:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if dO != 0 {
		O = aC
		goto j
	}
	bM = aC + 1
	if N != bM {
		aC = bM
		aD = aD + 16
		goto a7
	}
	goto a2
x:
	if uint32(i) <= uint32(q) {
		goto f
	}
	bT = i - 1
	if bQ != 0 {
		goto a8
	}
	if q == bT {
		C = i
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = dZ + q*24 + 32
	aN = q + 1
a9:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if d1 == 0 {
		goto ba
	}
	C = aN
h:
	*(*int32)(unsafe.Add(a, uint32(bP))) = C
	goto f
at:
	if uint32(i) <= uint32(B) {
		goto f
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = B
	aH = dU + B<<4 + 8
bb:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if dV != 0 {
		q = aG
		goto x
	}
	bR = aG + 1
	if i != bR {
		aG = bR
		aH = aH + 16
		goto bb
	}
	goto f
bc:
	aK = dY + q<<4 + 24
	aL = q + 1
bd:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if d0 == 0 {
		goto be
	}
	C = aL
	goto h
a8:
	if q == bT {
		C = i
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto bc
be:
	bU = aL + 1
	if bU != i {
		aK = aK + 16
		aL = bU
		goto bd
	}
	C = i
	goto h
ba:
	bV = aN + 1
	if bV != i {
		aM = aM + 24
		aN = bV
		goto a9
	}
	C = i
	goto h
ak:
	Fn11284(m, f)
	a = m.M
	goto al
am:
	aR = 0
	if f == aR {
		aU = aR
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[41]))
	bX = 12
	aS = f
	aT = d7 + f*bX - bX
bf:
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if d8 != 0 {
		goto bg
	}
	bY = aS - 1
	if bY != 0 {
		aS = bY
		aT = aT - 12
		goto bf
	}
	aU = aR
G:
	*(*int32)(unsafe.Add(a, _consts[42])) = aU
	goto an
bg:
	aU = aS
	goto G
}
func Fn7848(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, E, aA, R, aB, aC, j, S, T, aD, aE, k, aF, aG, v, aH int32
	var U, V, F, aI, aJ, W, X, b, G, aK, aL, aM, Y, Z, aN, aO int32
	var c, f, w, l, aa, ab, aP, x, H, ac, ad, I, ae, af, aQ, aR int32
	var aS, ag, y, aT, aU, n, o, p, ah, z, J, ai, aj, ak, e, aV int32
	var q, r, aW, aX, aY, al, aZ, a0, am, an, ao, ap, aq, g, d, h int32
	var K, L, s, a1, A, a2, a3, ar, a4, a5, N, B, as, O, at, au int32
	var a6, C, P, av, aw, a7, Q, a8, ax, t, D, u, a9, ba, ay, bb int32
	var az, bc, bd int32
	i = m.G0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	switch E {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
k:
	F = E << 3
	if uint32(F) < 32769 {
		W = F
		goto g
	}
	aI = Fn9490(m, F)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	b = aI
	G = 1
l:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aL&64 == 0 {
		goto m
	}
n:
	Y = aK & 512
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if Z == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = b
	f = aO
	w = 0
	l = Y
	aa = Z
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ab != 6 {
		goto q
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = 0
	y = aP
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	aT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = c + 8
	o = aT + w
	p = l & aU & 512
e:
	ah = aa - 1
	if ah != 0 {
		c = n
		f = f + (aN<<1&8 ^ 24)
		w = o
		l = p
		aa = ah
		goto p
	}
	z = n
	J = o
	ai = p
s:
	aj = E - 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = Fn9504(m, aj, ak, J&-8+24)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if e == 0 {
		goto t
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai | 22
	an = aj*ak + J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	ao = an + e
	*(*uint8)(unsafe.Add(a, uint32(ao)+16)) = uint8(am)
	ap = 16
	aq = l0 + ap
	g = z
	d = ao + ap
f:
	h = g - 8
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K != 0 {
		goto u
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	N = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if 0 <= N {
		goto v
	}
	C = 0 - N
	P = d - 1
w:
	av = 10
	aw = base.I32_div_u_s(C, av)
	a7 = C - aw*av | 48
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(a7)
	Q = P - 1
	if 9 < uint32(C) {
		C = aw
		P = Q
		goto w
	}
	a8 = 45
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(a8)
	ax = Q
x:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a5)
	t = ax
b:
	if h != b {
		goto y
	}
	if G != 0 {
		goto z
	}
A:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ay&64 != 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = bb - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	if az == 0 {
		goto B
	}
	if ay&-1008 != 0 {
		goto c
	}
	Fn11215(m, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
C:
	m.G0 = i
	return
g:
	X = i - (W+15)&-16
	m.G0 = X
	b = X
	G = 0
	goto l
j:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if R == 0 {
		W = 8
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = aC
	S = R
D:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if T != 6 {
		goto E
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aF&64 != 0 {
		v = k
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + 1
	v = k
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	aH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aH&64 != 0 {
		goto F
	}
	U = 262
G:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = U
	m.G0 = i
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	aA = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aA
	m.G0 = i
	return
H:
	V = S - 1
	if V != 0 {
		j = j + (aB<<1&8 ^ 24)
		S = V
		goto D
	}
	goto k
E:
	if T == 0 {
		goto H
	}
	aD = Fn11655(m, j)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		v = aD
		goto h
	}
a:
	return
F:
	U = 6
	goto G
m:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM + 1
	goto n
o:
	z = b
	J = 0
	ai = Y
	goto s
I:
	aR = Fn11655(m, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	ag = 1
	y = aR
	goto r
J:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	ac = c + 8
	ad = w + base.B2i32(x <= H)
	if x == H {
		n = ac
		o = ad
		p = l
		goto e
	}
	I = x
	ae = ad
K:
	af = ae + 1
	aQ = base.I32_div_s(I, int32(10))
	if 19 <= uint32(I+9) {
		I = aQ
		ae = af
		goto K
	}
	n = ac
	o = af
	p = l
	goto e
q:
	switch ab {
	case 0:
		n = c
		o = w
		p = l
		goto e
	default:
		goto I
	case 4:
		goto J
	}
t:
	if uint32(b) < uint32(z) {
		goto L
	}
M:
	if G == 0 {
		goto C
	}
	Fn9443(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	m.G0 = i
	return
L:
	q = z - 8
N:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aW == 0 {
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aX&64 != 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	al = aY - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto d
	}
	Fn9443(m, r)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
d:
	if uint32(b) < uint32(q) {
		q = q - 8
		goto N
	}
	goto M
u:
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = d - L
	if L != 0 {
		goto O
	}
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if a1 == 0 {
		t = s
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if a2&64 != 0 {
		t = s
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	ar = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		t = s
		goto b
	}
	Fn9443(m, A)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	t = s
	goto b
O:
	base.MemoryCopy(m, s, K+16, L)
	goto P
v:
	B = N
	as = d
Q:
	O = as - 1
	at = 10
	au = base.I32_div_u_s(B, at)
	a6 = B - au*at | 48
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(a6)
	if 9 < uint32(B) {
		B = au
		as = O
		goto Q
	}
	ax = O
	goto x
y:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = t - D
	if D == 1 {
		goto R
	}
	if D == 0 {
		g = h
		d = u
		goto f
	}
	base.MemoryCopy(m, u, aq, D)
	g = h
	d = u
	goto f
R:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(a9)
	g = h
	d = u
	goto f
z:
	Fn9443(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto A
B:
	Fn11804(m, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8146(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, l, I, n, J, h, K, L, o, p, N, q, r, s, t, O int32
	var e, P, b, u, v, i, j, d, w, x, y, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var z, al, am, an, ao, f, A, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, B, aK, aL, aM int32
	var aN, c, C, D, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, E, a9, ba, bb, bc, F, G int32
	var bd, be, k, bf, H, bg int32
	_, _, _, _, _, _ = S, ai, ar, aH, aQ, a6
	g = 0
	l = 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != l {
		goto f
	}
	h = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto g
	}
	o = 1
	p = Fn9547(m, h, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p != 0 {
		e = p
		goto e
	}
	q = o
	r = h
	s = 9
	t = 4
h:
	Fn9530(m, s, q, 0, t, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	return
e:
	P = m.G0
	b = P - 96
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if u != 0 {
		goto i
	}
j:
	D = Fn11261(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	aP = *(*int32)(unsafe.Add(a, _consts[43]))
	aQ = Fn9574(m, b+80, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[43]))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9657(m, aS, aT, 8435234, 7, 9357320)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[44]))
	aW = Fn9977(m, aV, 8704118)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aY = *(*int32)(unsafe.Add(a, _consts[43]))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a0 = *(*int32)(unsafe.Add(a, _consts[45]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	Fn9650(m, aY, aZ, a1, b - -64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[43]))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9654(m, a3, a4, 8806039, 7, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn11308(m, D, b+80)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8822900
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9260379
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8704118
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9260179
	a8 = *(*int32)(unsafe.Add(a, _consts[46]))
	E = Fn10008(m, a8, 0, 8558726, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Fn9651(m, ba, E, 8515749, 6, b+48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn11805(m, b+48)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
d:
	F = -1
k:
	m.G0 = b + 96
	if F == -1 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(G)+16))
	Fn9656(m, bd, G, 8822900, 6, e)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if H&65280 == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bg + 1
	goto c
f:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		q = g
		r = g
		s = l
		t = 0
		goto h
	}
a:
	return
g:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	e = L
	goto e
i:
	v = e + 16
	i = v
	j = g
l:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if int32(1)<<(uint(d)%32)&9728 != 0 {
		goto m
	}
	w = 0
n:
	if w != 0 {
		c = j
		goto b
	}
	x = d & 223
	if j == 0 {
		goto o
	}
	f = 1
	if 245 < uint32((d-58)&255) {
		c = f
		goto b
	}
	if 229 < uint32((x-91)&255) {
		c = f
		goto b
	}
	if uint32(d-45) < 2 {
		c = f
		goto b
	}
	if d == 43 {
		c = f
		goto b
	}
	A = Fn11261(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	aq = *(*int32)(unsafe.Add(a, _consts[43]))
	ar = Fn9574(m, b+80, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[43]))
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9657(m, at, au, 8435234, 7, 9357320)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[44]))
	ax = Fn9977(m, aw, 8704118)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	az = *(*int32)(unsafe.Add(a, _consts[43]))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, _consts[45]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	Fn9650(m, az, aA, aC, b - -64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[43]))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9654(m, aE, aF, 8806039, 7, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn11308(m, A, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8822900
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9260379
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8704118
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 9260179
	aJ = *(*int32)(unsafe.Add(a, _consts[46]))
	B = Fn10008(m, aJ, 0, 8558726, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)+16))
	Fn9651(m, aL, B, 8515749, 6, b+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn11805(m, b+48)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto d
p:
	if c != 0 {
		F = 0
		goto k
	}
	goto j
b:
	C = i + 1
	if uint32(C) < uint32(v+u) {
		i = C
		j = c
		goto l
	}
	goto p
m:
	w = base.B2i32(uint32(d) <= 13)
	goto n
o:
	if uint32((x-65)&255) < 26 {
		c = 1
		goto b
	}
	y = Fn11261(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	R = *(*int32)(unsafe.Add(a, _consts[43]))
	S = Fn9574(m, b+80, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[43]))
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9657(m, U, V, 8435234, 7, 9357320)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[44]))
	Y = Fn9977(m, X, 8704118)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	aa = *(*int32)(unsafe.Add(a, _consts[43]))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, _consts[45]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	Fn9650(m, aa, ab, ad, b - -64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[43]))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9654(m, af, ag, 8806039, 7, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn11308(m, y, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8822900
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9260379
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8704118
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 9260179
	ak = *(*int32)(unsafe.Add(a, _consts[46]))
	z = Fn10008(m, ak, 0, 8558726, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Fn9651(m, am, z, 8515749, 6, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn11805(m, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var U, d, C, V, D, E, W, X, Y, Z, F, b, k, c, s, i int32
	var p, j, aa, G, f, ab, ac, ad, ae, H, g, af, ag, ah, ai, aj int32
	var ak, al, t, l, am, an, ao, ap, aq, ar, as, at, u, au, av, I int32
	var aw, ax, ay, az, J, aA, aB, aC, K, q, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, v, aL, aM, h, L, aN, aO, aP, aQ, aR, aS, w, n, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, x, a1, a2, a3, a4, a5, a6, y, a7 int32
	var a8, o, r, a9, ba, N, O, P, z, Q, e, A, B, bb, bc, bd int32
	var be, bf, bg, R int32
	var S, bh, bi, bj, bk, T, bl, bm, bn, bo int64
	_ = aJ
	U = m.G0
	d = U - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if V == 1 {
		goto j
	}
	F = C
	b = 0
k:
	k = b + 7
	c = l2
	s = F
	i = l3
	p = 2
	j = 8
d:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	G = 16777215
	if uint32(G) <= uint32(i) {
		goto l
	}
	f = i
m:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	ab = int32(uint32(f) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ab)
	ac = int32(uint32(f) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ae)
	if aa == 1 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+116))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, c, f+4, l4, l5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+25)))
	a8 = a7 + 1
	*(*uint8)(unsafe.Add(a, uint32(y)+25)) = uint8(a8)
	o = y
	r = a5
e:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	ba = a9 + 1
	*(*uint8)(unsafe.Add(a, uint32(o)+24)) = uint8(ba)
	if 0 < r {
		goto o
	}
p:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if Q != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[48]))
	if e == 0 {
		goto b
	}
	S = base.I64_extend_i32_u(j)
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == 0 {
		goto q
	}
	bi = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bi + base.I64_extend_i32_u(l3+j)
	if A == 5 {
		goto f
	}
	bj = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bj + S
	if A == 2 {
		goto b
	}
f:
	bk = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = bk + base.I64_extend_i32_u(p)
b:
	if l4 == 0 {
		goto c
	}
	if Q == 0 {
		goto c
	}
	T = base.I64_extend_i32_u(j)
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if B == 0 {
		goto r
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bm + base.I64_extend_i32_u(l3+j)
	if B == 5 {
		goto g
	}
	bn = *(*int64)(unsafe.Add(a, uint32(l4)+48))
	*(*int64)(unsafe.Add(a, uint32(l4)+48)) = bn + T
	if B == 2 {
		goto c
	}
g:
	bo = *(*int64)(unsafe.Add(a, uint32(l4)+24))
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = bo + base.I64_extend_i32_u(p)
c:
	if b != 0 {
		goto s
	}
t:
	if r <= 0 {
		goto u
	}
	R = r
v:
	m.G0 = d + 16
	return R
j:
	D = 16777215
	if uint32(D) <= uint32(l3) {
		goto w
	}
	E = l3
x:
	W = *(*int32)(unsafe.Add(a, _consts[49]))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, E+11)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = Z
	b = X
	goto k
w:
	E = D
	goto x
a:
	return 0
l:
	f = G
	goto m
n:
	if uint32(i) <= 16777211 {
		goto y
	}
	I = 8192
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+48))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, d+8, c, I)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(J)
	if ay == J {
		goto z
	}
	aC = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aC)
	K = 8192
	base.MemoryCopy(m, k, c, K)
	q = K
A:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
	aD = int32(uint32(q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aD)
	aE = int32(uint32(q) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+25)))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+116))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b, q+7, l4, l5)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+25)))
	aM = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(v)+25)) = uint8(aM)
	h = f - 8188
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	L = c - -8192
	aN = *(*int32)(unsafe.Add(a, uint32(v)+48))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, d+12, L, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto B
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(w)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(w)
	if h == w {
		n = h
		goto h
	}
	base.MemoryCopy(m, k, L, h)
	n = h
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	aT = int32(uint32(n) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aT)
	aU = int32(uint32(n) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+25)))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+116))
	aZ = m.T0[aY].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b, n+7, l4, l5)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+25)))
	a2 = a1 + 1
	*(*uint8)(unsafe.Add(a, uint32(x)+25)) = uint8(a2)
	o = x
	r = aZ
	goto e
y:
	H = 4
	g = f + H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+48))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, d+H, c, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto C
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(t)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(t)
	if g == t {
		l = g
		goto i
	}
	base.MemoryCopy(m, k, c, g)
	l = g
i:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	am = int32(uint32(l) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(am)
	an = int32(uint32(l) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+25)))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+116))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b, l+7, l4, l5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u)+25)))
	av = au + 1
	*(*uint8)(unsafe.Add(a, uint32(u)+25)) = uint8(av)
	o = u
	r = as
	goto e
C:
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(g)
	aj = int32(uint32(g) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aj)
	ak = int32(uint32(g) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = al
	goto i
z:
	aA = 32
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = aB
	goto A
B:
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(h)
	aQ = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aQ)
	aR = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = aS
	goto h
o:
	N = p + 1
	O = j + 4
	P = c + f
	z = i - f
	if 16777214 < uint32(i) {
		c = P
		s = o
		i = z
		p = N
		j = O
		goto d
	}
	if z != 0 {
		c = P
		s = o
		i = z
		p = N
		j = O
		goto d
	}
	goto p
q:
	bh = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = bh + S
	goto f
r:
	bl = *(*int64)(unsafe.Add(a, uint32(l4)+48))
	*(*int64)(unsafe.Add(a, uint32(l4)+48)) = bl + T
	goto g
s:
	bb = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[bb].(func(*base.Module, int32))(m, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto t
u:
	bd = *(*int32)(unsafe.Add(a, _consts[51]))
	be = *(*int32)(unsafe.Add(a, uint32(l5)+556))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.T0[bf].(func(*base.Module, int32, int32, int32, int32))(m, l5, 2006, 9210829, bd)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	R = 0
	goto v
}
func Fn8880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, s, H, x, aa, ab, ac, b, ad, ae, af, g, I, J, k, h int32
	var y, ag, ah, K, ai, aj, L, ak, al, z, N, A, O, l, n, P int32
	var Q, B, R, am, an, ao, ap, S, C, t, aq, T, ar, U, D, d int32
	var u, v, E, c, as, at, o, V, F, G, au, av, aw, ax, p, w int32
	var j, i, W, ay, X, az, aA, aB, e, aC, Y, aD, f int32
	var aE, aF, aG, aH, q, aI, aJ, aK, aL, r int64
	Z = m.G0
	s = Z - 16
	m.G0 = s
	H = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	ad = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ae = Fn8877(m, l1, x, aa, ab, ac, l0+692, b, ad, 4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if ae != 0 {
		f = H
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto j
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(I)
	if g == 1 {
		goto k
	}
	J = 1
	k = b + J
	h = g - J
	switch I - 254 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32(D) <= 250 {
		goto n
	}
	switch D - 251 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	if uint32(h) < 9 {
		goto r
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2))
	q = aH
	d = b + 10
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = q
	u = 783
	v = b - d + g
	if v == 0 {
		e = u
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(E) <= 250 {
		goto s
	}
	switch E - 251 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	if uint32(v) < 9 {
		e = u
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(d)+1))
	r = aL
	c = d + 9
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = r
	if uint32(g) < uint32(c-b+4) {
		goto w
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(as)
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+34)) = uint16(at)
	o = c + 4
	V = o - b
	if uint32(g) <= uint32(V) {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(F) <= 250 {
		p = F
		w = c + 5
		goto h
	}
	G = g - V
	switch F - 251 {
	case 0:
		goto x
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	if uint32(G) < 9 {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+5))
	p = ax
	w = c + 13
h:
	if p == 0 {
		goto i
	}
	j = w
	i = p
f:
	if uint32(g+(b-j)) < uint32(i) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = i
	X = 0
	az = *(*int32)(unsafe.Add(a, _consts[52]))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, j, i, X)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aA
	f = X
b:
	m.G0 = s + 16
	return f
c:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	Fn8929(m, 0, 2, 9230117, s)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	Y = 0
	Fn8929(m, Y, 2, 8907879, Y)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	f = H
	goto b
j:
	e = 736
	goto a
k:
	e = 741
	goto a
l:
	Q = 0
	B = Fn28008(m, k, Q, h)
	a = m.M
	if B == Q {
		goto C
	}
	R = B - k
	*(*int32)(unsafe.Add(a, uint32(l1)+572)) = R
	am = *(*int32)(unsafe.Add(a, _consts[52]))
	an = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, k, R, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+568)) = an
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = B + 1
	C = ap + (b - S)
	*(*int32)(unsafe.Add(a, uint32(l1)+580)) = C
	t = 0
	if C == t {
		f = t
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, _consts[49]))
	T = m.T0[aq].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+576)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+580))
	if U == 0 {
		f = t
		goto b
	}
	base.MemoryCopy(m, T, S, U)
	f = t
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+564)) = 2000
	y = 0
	ag = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(l1)+557)) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+561)) = uint8(ah)
	K = l1 + 44
	if uint32(h) < 3 {
		n = y
		goto g
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+564)) = ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aj != 35 {
		goto D
	}
	if uint32(h) < 8 {
		n = y
		goto g
	}
	L = l1 + 557
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(L)+4)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(L))) = al
	z = b + 9
E:
	N = 0
	A = k - z + h
	if A == N {
		n = N
		goto g
	}
	O = 512
	if O <= A {
		goto F
	}
	l = A
G:
	if l == 0 {
		n = l
		goto g
	}
	base.MemoryCopy(m, K, z, l)
	n = l
g:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+562)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(n+K))) = uint8(P)
	f = y
	goto b
D:
	z = b + 3
	goto E
F:
	l = O
	goto G
C:
	e = 756
	goto a
n:
	q = base.I64_extend_i32_u(D)
	d = b + 2
	goto d
q:
	if uint32(h) < 4 {
		goto H
	}
	aF = int64(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	q = aF | aG<<16
	d = b + 5
	goto d
p:
	if uint32(h) < 3 {
		goto I
	}
	aE = int64(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	q = aE
	d = b + 4
	goto d
o:
	q = 4294967295
	d = b + 2
	goto d
I:
	e = 777
	goto a
H:
	e = 777
	goto a
r:
	e = 777
	goto a
s:
	r = base.I64_extend_i32_u(E)
	c = d + 1
	goto e
v:
	if uint32(v) < 4 {
		e = u
		goto a
	}
	aJ = int64(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	r = aJ | aK<<16
	c = d + 4
	goto e
u:
	if uint32(v) < 3 {
		e = u
		goto a
	}
	aI = int64(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	r = aI
	c = d + 3
	goto e
t:
	r = 4294967295
	c = d + 1
	goto e
w:
	e = 787
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l1)+36)) = 0
	f = 0
	goto b
z:
	if uint32(G) < 4 {
		goto J
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	p = av | aw<<16
	w = c + 8
	goto h
y:
	if uint32(G) < 3 {
		goto K
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	p = au
	w = c + 7
	goto h
x:
	j = c + 5
	i = -1
	goto f
K:
	j = o
	i = -2
	goto f
J:
	j = o
	i = -2
	goto f
A:
	j = o
	i = -2
	goto f
B:
	W = 0
	Fn8929(m, W, 2, 8774288, W)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	f = 1
	goto b
}
func Fn8901(m *base.Module, l0 int32) {
	a := m.M
	var r, U, b, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, aj, ak, al, am, an, s, ao, ap, t, aq, u, v, ar, w, x int32
	var y, c, as, z, at, A, au, B, C, j, av, aw, ax, k, D, ay int32
	var d, az, aA, E, aB, F, aC, f, G, aD, aE, l, aF, g, aG, aH int32
	var aI, aJ, H, aK, I, h, aL, J, i, K, n, aM, o, aN, aO, L int32
	var aP, N, O, P, aQ, Q, R, p, aR, aS, aT, q, S, aU, e, aV int32
	var aW, T, aX, aY int32
	_, _, _, _, _ = ac, ag, ak, aH, aN
	r = 0
	U = m.G0
	b = U - 288
	m.G0 = b
	Fn7601(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 8930257
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 8884271
	Fn7603(m, 2, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 9211873
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 8671857
	Fn7603(m, 2, b+224)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 8903589
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 8668408
	Fn7603(m, 2, b+208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 8903589
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 9080026
	Fn7603(m, 2, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 8903589
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 9080035
	Fn7603(m, 2, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = Fn9116(m, b+256, 32, 8963206, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8774465
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 256
	Fn7603(m, 2, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	ag = Fn9116(m, b+256, 32, 8963206, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8774485
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 256
	Fn7603(m, 2, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = Fn9116(m, b+256, 32, 8963206, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8437740
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 256
	Fn7603(m, 2, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8554643
	an = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if an != 0 {
		goto f
	}
	s = 8640853
g:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	Fn7603(m, 2, b - -64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8554614
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if ap != 0 {
		goto h
	}
	t = 8640853
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	Fn7603(m, 2, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8765424
	u = *(*int32)(unsafe.Add(a, _consts[59]))
	if u != 0 {
		goto j
	}
	v = 9005929
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	Fn7603(m, 2, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 0
	w = *(*int32)(unsafe.Add(a, _consts[60]))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[61]))
	y = x + w*24
	c = x
d:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if as != 0 {
		goto l
	}
	C = c + 24
	if C != y {
		c = C
		goto d
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if j != 0 {
		goto m
	}
	k = r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8527664
	if k != 0 {
		goto o
	}
	D = 9357320
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	Fn7603(m, 2, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if d != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	F = *(*int32)(unsafe.Add(a, _consts[62]))
	if F != 0 {
		goto s
	}
t:
	p = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if p != 0 {
		goto u
	}
	q = r
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8527325
	if q != 0 {
		goto w
	}
	S = 9357320
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	Fn7603(m, 2, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if e == 0 {
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aV&64 != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	T = aW - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto c
	}
	Fn9443(m, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
c:
	Fn7604(m)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		m.G0 = b + 288
		return
	}
a:
	return
f:
	s = 8552950
	goto g
h:
	t = 8552950
	goto i
j:
	v = u
	goto k
l:
	z = Fn8902(m, c, b+248)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if z&1 != 0 {
		goto y
	}
z:
	if z&2 != 0 {
		goto b
	}
	B = c + 24
	if B != y {
		c = B
		goto d
	}
	goto b
y:
	A = 0
	Fn8929(m, A, 2, 8550266, A)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto z
m:
	av = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(j+av)+16)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+248))
	k = ax
	goto n
o:
	D = k + 16
	goto p
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if az&64 != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	E = aA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto e
	}
	Fn9443(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto r
s:
	aC = *(*int32)(unsafe.Add(a, _consts[63]))
	f = aC
	G = F * 24
A:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if aD != 0 {
		goto B
	}
C:
	Q = 24
	R = G - Q
	if R != 0 {
		f = f + Q
		G = R
		goto A
	}
	goto t
B:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if l == 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g = aF + 1
	aG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if uint32(aG) <= uint32(g) {
		goto E
	}
	H = l
F:
	aK = 44
	*(*uint8)(unsafe.Add(a, uint32(H+g+15))) = uint8(aK)
	I = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = g
	h = I
G:
	aL = *(*int32)(unsafe.Add(a, uint32(aE)))
	J = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	i = Fn28022(m, J)
	a = m.M
	if h != 0 {
		goto H
	}
	o = i
I:
	aN = Fn11745(m, b+248, o, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+248))
	aP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = L
	O = o
	P = aP
J:
	if i != 0 {
		goto K
	}
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = O
	goto C
D:
	h = 0
	goto G
E:
	aH = Fn11745(m, b+248, g, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	H = aJ
	goto F
H:
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = K + i
	aM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if uint32(n) < uint32(aM) {
		N = h
		O = n
		P = K
		goto J
	}
	o = n
	goto I
K:
	base.MemoryCopy(m, N+P+16, J, i)
	goto L
u:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(p+aR)+16)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	q = aT
	goto v
w:
	S = q + 16
	goto x
}
func Fn9186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var az, b, aA, aB, n, o, aC, aD, c, j, p, X, aE, k, f, C int32
	var Y, aF, D, aG, aH, aI, Z, aJ, aK, aL, E, F, v, aa, ab, g int32
	var q, r, l, aM, aN, aO, ac, aP, w, G, ad, aQ, ae, H, af, I int32
	var aR, ag, aS, aT, J, x, aU, aV, ah, aW, aX, aY, aZ, K, ai, a0 int32
	var aj, L, s, a1, N, t, h, O, P, a2, Q, a3, R, a4, ak, al int32
	var a5, y, S, am, an, T, a6, u, U, ao, z, a7, ap, d, a8, a9 int32
	var V, ba, bb, i, bc, bd, aq, be, bf, bg, bh, W, ar, as, bi, bj int32
	var bk, bl, bm, bn, bo, A, at, au, av, B, bp, bq, br, aw, bs, ax int32
	var bt, bu, bv, ay, bw, e int32
	var bx, by, bz int64
	_, _ = bg, bi
	az = m.G0
	b = az - 16
	m.G0 = b
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if aA^1635017060|(aB^58) != 0 {
		e = 0
		goto b
	}
	n = l1 + 5
	o = Fn28022(m, n)
	a = m.M
	if uint32(o) < 2 {
		c = n
		j = o
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aC != 47 {
		c = n
		j = o
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aD != 47 {
		c = n
		j = o
		goto d
	}
	c = l1 + 7
	j = o - 2
d:
	p = Fn28008(m, c, 44, j)
	a = m.M
	if p == 0 {
		goto k
	}
	if p != c {
		goto l
	}
	aY = Fn11261(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	K = j
g:
	ai = 0
	Fn9579(m, b, 9182267, 6, ai)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aj = 1
	L = K - aj
	s = Fn9500(m, p+aj, L)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if L != 0 {
		goto m
	}
	T = s
n:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(a6)
	u = ai
	U = s
	ao = T - s
o:
	z = Fn9498(m, 1, 40)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = 4294967295
	d = Fn9233(m, 23127568, z, ap, 8994876)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a9 | 2
	V = Fn9463(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(V)+4)) = 0
	bb = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(V))) = bb
	i = Fn9233(m, 23127532, V, 0, 8994876)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	bd = *(*int32)(unsafe.Add(a, uint32(i)+84))
	aq = bd | 2
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = d
	be = int32(*(*uint16)(unsafe.Add(a, uint32(i)+64)))
	bf = be | 16
	*(*uint16)(unsafe.Add(a, uint32(i)+64)) = uint16(bf)
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = aq | 128
	bg = Fn9176(m, d, U, ao)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if ar != 0 {
		goto p
	}
	A = W
q:
	at = d + 66
	au = 15
	av = Fn28022(m, l2)
	a = m.M
	if uint32(au) <= uint32(av) {
		goto r
	}
	B = av
s:
	if B != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23127604
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(B+at))) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if bq == 114 {
		goto v
	}
	aw = 0
w:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aw
	bz = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = bz
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = bs
	if u != 0 {
		goto x
	}
	Fn9443(m, U)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	e = d
b:
	m.G0 = b + 16
	return e
k:
	X = 0
	Fn9222(m, l0, l5, l3, 61, 9080397, X)
	a = m.M
	aE = m.ExcPending
	if aE == 0 {
		e = X
		goto b
	}
a:
	return 0
e:
	Fn11805(m, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	ay = 0
	Fn9222(m, l0, l5, l3, 61, 8814920, ay)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	e = ay
	goto b
l:
	k = p - c
	f = Fn28008(m, c, 59, k)
	a = m.M
	C = Fn28008(m, c, 47, k)
	a = m.M
	if f|C == 0 {
		goto y
	}
	D = j - k
	aG = Fn11261(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	if f == 0 {
		goto z
	}
	if C == 0 {
		goto h
	}
	if uint32(f) <= uint32(C) {
		goto h
	}
	Z = f - c
	Fn9583(m, b, 8808552, 9, c, Z)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	E = f
	F = k - Z
A:
	if E != f {
		I = F
		goto f
	}
	v = E
	aa = F
B:
	ab = 1
	g = v + ab
	q = aa - ab
	r = Fn28008(m, g, 61, q)
	a = m.M
	l = Fn28008(m, g, 59, q)
	a = m.M
	if r != 0 {
		goto C
	}
D:
	if q == 6 {
		goto E
	}
F:
	Fn11805(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ac = 0
	Fn9222(m, l0, l5, l3, 64, 8601377, ac)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	e = ac
	goto b
y:
	Y = 0
	Fn9222(m, l0, l5, l3, 61, 8814920, Y)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = Y
	goto b
z:
	Fn9583(m, b, 8808552, 9, c, k)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = D
	goto g
h:
	if k != 7 {
		goto e
	}
	if c != f {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(c+3)))
	if aK^1935761979|(aL^875980147) != 0 {
		goto e
	}
	E = c
	F = 7
	goto A
G:
	Fn9579(m, b, 9182267, 6, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	J = 1
	x = Fn7286(m, p+J, D-J, J)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if x == 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	u = x
	U = x + 16
	ao = aX
	goto o
f:
	if I == 0 {
		K = D
		goto g
	}
	Fn11805(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ag = 0
	Fn9222(m, l0, l5, l3, 61, 9080460, ag)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = ag
	goto b
I:
	I = H
	goto f
i:
	w = r - g
	if l != 0 {
		goto J
	}
	G = q - w
K:
	if w == 9 {
		goto L
	}
M:
	ad = 1
	Fn9583(m, b, g, w, r+ad, G-ad)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
N:
	ae = w + G
	H = q - ae
	if l == 0 {
		I = H
		goto f
	}
	af = g + ae
	if l == af {
		v = af
		aa = H
		goto B
	}
	goto I
C:
	if l == 0 {
		goto i
	}
	if uint32(r) <= uint32(l) {
		goto i
	}
	goto D
E:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(v+5))))
	if aM^1702060386|(aN^13366) == 0 {
		goto G
	}
	goto F
J:
	G = l - r
	goto K
L:
	bx = *(*int64)(unsafe.Add(a, uint32(g)))
	by = int64(*(*uint8)(unsafe.Add(a, uint32(v+9))))
	if bx^8104636966158755181|(by^101) == 0 {
		goto N
	}
	goto M
H:
	Fn11805(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ah = 0
	Fn9222(m, l0, l5, l3, 70, 8866385, ah)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	e = ah
	goto b
m:
	N = L
	t = s
	h = s
O:
	O = N - 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if P == 43 {
		goto P
	}
	if uint32(O) < 2 {
		goto c
	}
	if P != 37 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	a3 = Fn27872(m, Q)
	a = m.M
	if a3 == 0 {
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	a4 = Fn27872(m, R)
	a = m.M
	if a4 == 0 {
		goto c
	}
	ak = 6
	al = 9
	a5 = int32(uint32(R)>>(uint(ak)%32))*al + (R&15 | (int32(uint32(Q)>>(uint(ak)%32))*al+Q)<<4)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a5)
	y = N - 3
	S = h + 2
j:
	am = 1
	an = t + am
	if y != 0 {
		N = y
		t = an
		h = S + am
		goto O
	}
	T = an
	goto n
P:
	a2 = 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a2)
	y = O
	S = h
	goto j
c:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(P)
	y = O
	S = h
	goto j
p:
	as = 0
	bi = Fn9253(m, ar, as, as)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(W)))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+64)))
	bn = bl&65527 | bm&8
	*(*uint16)(unsafe.Add(a, uint32(d)+64)) = uint16(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = bo
	goto q
r:
	B = au
	goto s
t:
	base.MemoryCopy(m, at, l2, B)
	goto u
v:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	aw = base.B2i32(br != 43)
	goto w
x:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if ax&64 != 0 {
		e = d
		goto b
	}
	if ax&128 != 0 {
		goto Q
	}
	Fn9443(m, u)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	e = d
	goto b
Q:
	Fn28045(m, u)
	a = m.M
	e = d
	goto b
}
func Fn9269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, Y, c, Z, C, w, aa, D, ab, ac, ad, ae, af, ag, ah, ai int32
	var q, aj, E, F, j, f, d, k, ak, G, al, am, H, an, I, ao int32
	var J, ap, K, n, aq, ar, as, at, o, au, av, aw, b, ax, ay, az int32
	var aA, aB, L, aC, aD, aE, aF, e, x, aG, aH, aI, aJ, aK, aL, aM int32
	var y, aN, aO, z, aP, N, p, aQ, aR, aS, aT, aU, aV, u, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, O, a4, a5, r, a6, A, a7, a8, a9, ba int32
	var bb, bc, bd, B, P, be, bf, bg, bh, Q, bi, R, S, bj, T, bk int32
	var U, bl, bm, bn, g, h, bo, l, i, bp, bq, V, br, s, bs, bt int32
	var W, bu, X, t int32
	_, _, _, _, _ = aD, aZ, a1, a4, bf
	v = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	if l3 != 0 {
		goto q
	}
	w = v
r:
	if l0 != 0 {
		goto s
	}
t:
	D = 0
	Fn11882(m, 8391841, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	t = D
d:
	m.G0 = c + 16
	return t
q:
	if l2&65536 != 0 {
		goto u
	}
	C = v
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	w = C
	goto r
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	C = Z
	goto v
w:
	if l2&1 != 0 {
		goto x
	}
	j = l0
	f = v
	d = l2
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	k = Fn9264(m, j, c+12, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if k == 0 {
		goto z
	}
	if d&256 == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if am != 0 {
		goto i
	}
	H = 0
	Fn9220(m, k, l4, d, 2, 1, 44, 8557005, H)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	l = H
	i = f
c:
	if i == 0 {
		goto g
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bp&64 != 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	V = bq - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto g
	}
	Fn9443(m, i)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
g:
	if l3 == 0 {
		t = l
		goto d
	}
	if l != 0 {
		t = l
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s == 0 {
		goto A
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bs&64 != 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	W = bt - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = W
	if W != 0 {
		goto j
	}
	Fn9443(m, s)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
j:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = X
	t = X
	goto d
s:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aa != 0 {
		goto w
	}
	goto t
a:
	return 0
x:
	if w != 0 {
		goto B
	}
	af = Fn28022(m, l0)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[65]))
	ah = Fn8913(m, l0, af, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	q = ah
C:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	if aj != 0 {
		l = 0
		i = q
		goto c
	}
	if q != 0 {
		goto D
	}
	E = l0
E:
	if q != 0 {
		goto F
	}
	F = l2
G:
	j = E
	f = q
	d = F
	goto y
B:
	ac = *(*int32)(unsafe.Add(a, _consts[64]))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	q = ad
	goto C
D:
	E = q + 16
	goto E
F:
	F = l2&-16386 | 16384
	goto G
z:
	G = 0
	Fn9217(m, 9002701, l4, d, 21, 8883596, G)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = G
	i = f
	goto c
i:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if ao == 0 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(I)+20))
	n = l2 & 2048
	if n != 0 {
		goto I
	}
	as = Fn9499(m, K)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	o = as
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	b = m.T0[aw].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, k, au, l1, d&-9, l3, l4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if b == 0 {
		goto K
	}
	Fn9226(m, o)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if n == 0 {
		goto k
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if aB&1 != 0 {
		goto k
	}
	L = 0
	Fn9220(m, k, l4, d, 2, 1, 41, 8531784, L)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn9235(m, b, 3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn28045(m, o)
	a = m.M
	l = L
	i = f
	goto c
H:
	J = 0
	Fn9220(m, k, l4, d, 2, 1, 40, 8685820, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = J
	i = f
	goto c
I:
	aq = Fn9520(m, K)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	o = aq
	goto J
b:
	if n != 0 {
		goto L
	}
	Fn9443(m, o)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	l = g
	i = h
	goto c
K:
	if d&8 != 0 {
		goto M
	}
N:
	Fn9226(m, o)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = 0
	h = f
	goto b
M:
	Fn9225(m, o, l4, 8701440)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto N
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if l3 == 0 {
		e = f
		goto h
	}
	if f == 0 {
		e = f
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aF != 0 {
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	e = 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x != 0 {
		goto O
	}
	if n == 0 {
		goto l
	}
	aI = Fn9520(m, j)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	y = aI
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	if l4 == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aN != 0 {
		goto e
	}
	if n != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, _consts[66]))
	if l4 == aO {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aP + 1
e:
	if d&16 != 0 {
		goto P
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	if Q == 0 {
		g = b
		h = e
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if bi&1 != 0 {
		g = b
		h = e
		goto b
	}
	R = 97
	S = Fn28014(m, l1, R)
	a = m.M
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bj == R {
		goto Q
	}
	T = 0
R:
	if T == 0 {
		g = b
		h = e
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bk != 0 {
		g = b
		h = e
		goto b
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	bl = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, U, 1, c+8)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		g = b
		h = e
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	g = b
	h = e
	goto b
l:
	aL = Fn9499(m, j)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	y = aL
	goto m
S:
	Fn9443(m, x)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto l
O:
	if n == 0 {
		goto S
	}
	Fn28045(m, x)
	a = m.M
	aG = Fn9520(m, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = aG
	goto m
P:
	N = int32(uint32(d)>>5) & 1
	p = c + 8
	if p == 0 {
		r = 2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if N&2 != 0 {
		goto n
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if aR == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	r = 0
f:
	switch r {
	case 0:
		g = b
		h = e
		goto b
	case 1:
		goto T
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	Fn9220(m, k, l4, d, 2, 1, 6, 8579243, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = Fn9235(m, b, 3)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = 0
	h = e
	goto b
T:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(a6)+96))
	if A != 0 {
		goto U
	}
	if n == 0 {
		goto o
	}
	a9 = Fn9520(m, j)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	B = a9
p:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+96)) = B
	g = P
	h = e
	goto b
n:
	if N&1 != 0 {
		goto V
	}
	aU = Fn9185(m, 0, 2097152)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	u = aU
W:
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	if u == 0 {
		r = 2
		goto f
	}
	aW = Fn9258(m, b, u, -1, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		goto X
	}
	a1 = Fn9235(m, b, 3)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	O = 0
	a4 = Fn9253(m, a3, O, O)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	r = 1
	goto f
V:
	aS = Fn9188(m, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	u = aS
	goto W
X:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	aZ = Fn9235(m, aY, 3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	r = 3
	goto f
o:
	bc = Fn9499(m, j)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	B = bc
	goto p
Y:
	Fn9443(m, A)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto o
U:
	if n == 0 {
		goto Y
	}
	Fn28045(m, A)
	a = m.M
	a7 = Fn9520(m, j)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	B = a7
	goto p
Q:
	T = S
	goto R
L:
	Fn28045(m, o)
	a = m.M
	l = g
	i = h
	goto c
A:
	t = 0
	goto d
}
func Fn10047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, X, b, l, r, n, B, s, d, C, D, t, f, Y, E, F int32
	var Z, aa, ab, ac, o, ad, ae, u, G, v, w, x, af, H, p, ag int32
	var ah, I, J, e, g, c, h, K, q, j, ai, aj, y, ak, al, am int32
	var an, ao, ap, aq, ar, as, L, k, N, O, P, Q, R, at, S, au int32
	var av, aw, T, U, z, V, W, ax, A, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG int64
	_, _ = Z, ag
	i = 0
	X = m.G0
	b = X - 224
	m.G0 = b
	l = i
	r = i
	n = i
	B = -1
	s = i
	d = i
	C = i
	D = i
g:
	if B != 1 {
		goto h
	}
	e = l
	g = r
	c = n
	h = s
	K = C
	q = D
i:
	if K == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	y = q & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(y)
	Fn11621(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(y)
	Fn9488(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(y)
	Fn11862(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = b + 224
	return Q
b:
	goto k
a:
	aw = int32(m.ExcTag)
	aG = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aw == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return 0
e:
	R = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if R&64 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	S = at - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto b
	}
	if R&128 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	au = P & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(au)
	Fn9443(m, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
h:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(t)
	f = Fn9490(m, l1&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	E = f + 16
	if l1 != 0 {
		goto o
	}
p:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+E))) = uint8(F)
	Z = 25637712
	aa = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, _consts[69]))
	o = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, f, l2, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = aa
	if o == 0 {
		L = l
		k = f
		N = o
		O = f
		P = t
		Q = -1
		goto e
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(ae)
	u = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if G == u {
		p = u
		goto d
	}
	v = G
q:
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != 0 {
		goto r
	}
s:
	H = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if H != 0 {
		v = H
		goto q
	}
	p = 0
d:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = p
	ag = 25638312
	ah = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, _consts[67])) = b + 16
	I = b + 16
	J = b + 12
	if J == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	e = ah
	g = f
	c = o
	h = f
	K = u
	q = t
	goto i
o:
	base.MemoryCopy(m, E, l0, l1)
	goto p
r:
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if af != 1 {
		p = x
		goto d
	}
	if x != 0 {
		p = x
		goto d
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ap = 0
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(j)
	Fn11626(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(j)
	Fn11621(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(j)
	Fn9488(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	L = e
	k = g
	N = c
	O = h
	P = q
	Q = 0
	goto e
u:
	if j == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(j)
	Fn11805(m, b+184)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	j = q & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(j)
	Fn10128(m, c, b+184)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = e
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if aj != 0 {
		goto u
	}
	if j != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, 8)) = 1
	goto c
v:
	an = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, 8)) = an
	aF = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, 0)) = aF
	goto c
n:
	Fn28045(m, k)
	a = m.M
	goto b
l:
	T = int32(aG)
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	z = *(*int32)(unsafe.Add(a, uint32(T)))
	V = b + 12
	W = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if W == 0 {
		goto f
	}
	if V == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if ax == V {
		goto w
	}
	A = 0
x:
	if A != 0 {
		goto y
	}
	Fn12165(m, z, U)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	A = W
	goto x
y:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+223)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+216))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+212))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+208))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	l = aD
	r = aB
	n = aC
	B = A
	s = aA
	d = az
	C = U
	D = ay
	goto g
}
func Fn10325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aA, f, aB, x, aC, aD, o, T, U, aE, aF, b, V, W, aG, X int32
	var c, Y, aH, aI, q, aJ, r, aK, aL, i, aM, y, aN, aO, d, z int32
	var aP, aQ, aR, aS, j, Z, aT, aa, aU, A, B, ab, aV, ac, C, ad int32
	var s, t, aW, ae, aX, aY, af, D, ag, E, u, ah, aZ, a0, a1, ai int32
	var aj, a2, a3, F, ak, a4, k, a5, a6, a7, a8, G, a9, ba, H, al int32
	var bb, I, bc, am, bd, be, bf, J, an, K, bg, bh, bi, g, bj, bk int32
	var L, bl, bm, bn, bo, bp, ao, bq, N, br, h, bs, bt, v, O, bu int32
	var ap, bv, p, bw, P, bx, by, Q, aq, bz, l, bA, bB, bC, bD, ar int32
	var bE, bF, bG, bH, bI, bJ, e, bK, as, at, au, bL, R, av, bM, w int32
	var bN, aw, bO, n, bP, ax, bQ, bR, bS, bT, S, bU, ay, bV, az, bW int32
	var bX, bY int32
	var bZ int64
	_, _ = aR, a6
	aA = m.G0
	f = aA - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if aC == 12 {
		goto q
	}
	o = x
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = l0 + T
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if aE == 0 {
		goto s
	}
	b = U
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if V != 8 {
		goto u
	}
	X = o
v:
	c = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = aH + aI
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if Y != aJ {
		l = c
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 16 <= r {
		goto w
	}
	if r < 0 {
		goto x
	}
	if r&4 == 0 {
		l = c
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if bc&33554431 != 0 {
		goto y
	}
	am = 0
z:
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	J = am
	an = bd
A:
	K = c + an
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if bg == 0 {
		l = c
		goto c
	}
	if J == 0 {
		g = K
		goto g
	}
	bh = Fn10323(m, J, K, b, f+12, 0, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	e = bh
e:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bK == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if as&65280 == 0 {
		w = e
		goto h
	}
	if as&255 == 10 {
		goto B
	}
	R = e
C:
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bM + 1
	w = R
h:
	bZ = *(*int64)(unsafe.Add(a, uint32(w)))
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = l0 + bN
	bO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(aw))) = bZ
b:
	n = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if n == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = bP - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax == 0 {
		goto D
	}
	bR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bR&-1008 != 0 {
		goto d
	}
	Fn11215(m, n)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
d:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = l0 + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if bU == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bV - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	if az != 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn11804(m, bW)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
i:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return bY + 56
q:
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	o = aD
	goto r
s:
	Fn10105(m, T, l0)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		b = 25638056
		goto t
	}
a:
	return 0
c:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bC == 10 {
		goto E
	}
	ar = b
F:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, bB, ar, bE+bF)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	e = bI
	goto e
g:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bj == 0 {
		h = g
		goto j
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bk == 10 {
		goto G
	}
	N = g
H:
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = br
	h = N
j:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bs == 10 {
		goto I
	}
	v = b
J:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if ap&65280 == 0 {
		p = h
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bv + 1
	p = h
k:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bw == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = l0 + by
	aq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	if aq&65280 == 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bz + 1
	goto b
l:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10322(m, o, be, l1, l0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	e = 25638056
	goto e
u:
	if V != 10 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if aG != 8 {
		goto l
	}
	X = W + 8
	goto v
w:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	J = aK
	an = r
	goto A
x:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(aM) {
		goto K
	}
	d = c
	z = Y
L:
	aP = *(*int32)(unsafe.Add(a, uint32(z)+204))
	if aP != 0 {
		goto m
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if aQ&128 == 0 {
		goto m
	}
	aR = Fn11542(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if j != 0 {
		goto M
	}
N:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)+204))
	if aZ != 0 {
		l = d
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	if a0&128 == 0 {
		l = d
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a1 == 10 {
		goto O
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if a3 == 0 {
		k = b
		goto n
	}
	F = b
P:
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 + 1
	k = F
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a6 = Fn11292(m, a5, i, k)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a8 == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + ba
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if al&65280 == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bb + 1
	goto b
K:
	y = Fn11500(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if y == 0 {
		e = 25638056
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)+16))
	d = y
	z = aO
	goto L
M:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(Z) {
		goto Q
	}
	A = j
R:
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(B+(ab|aV)<<2)))
	if ac == -1 {
		goto S
	}
	C = ac + B
	ad = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ad == i {
		E = C
		goto o
	}
	s = C
	t = ad
T:
	aW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aW != ab {
		goto f
	}
	if t == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ae != aX {
		goto f
	}
	aY = Fn28009(m, t+16, i+16, ae)
	a = m.M
	if aY == 0 {
		E = s
		goto o
	}
f:
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if af == -1 {
		goto U
	}
	D = af + B
	ag = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ag != i {
		s = D
		t = ag
		goto T
	}
	E = D
o:
	u = E
p:
	if u != 0 {
		g = u
		goto g
	}
	goto N
Q:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aT&64 == 0 {
		goto V
	}
W:
	aa = Fn11286(m, j)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	A = aa
	goto R
V:
	*(*int32)(unsafe.Add(a, uint32(j))) = Z - 1
	goto W
S:
	u = 0
	goto p
U:
	u = 0
	goto p
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = ai + 8
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if a2 != 0 {
		F = aj
		goto P
	}
	k = aj
	goto n
y:
	am = I
	goto z
G:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if bl != 0 {
		goto X
	}
	ao = L + 8
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(L)+17)))
	if bq == 0 {
		h = ao
		goto j
	}
	N = ao
	goto H
X:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	bo = Fn10107(m, g, b, 8, int32(uint32(bn)>>31), f+12)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	p = bo
	goto k
I:
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	v = bt + 8
	goto J
E:
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = bD + 8
	goto F
B:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	au = at + 8
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(at)+17)))
	if bL == 0 {
		w = au
		goto h
	}
	R = au
	goto C
D:
	Fn11804(m, n)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, aI, b, aJ, d, aK, aL, aM, aN, C, n, aO, D, aP, aQ, aR int32
	var aS, aT, aU, aV, E, F, g, aW, o, p, i, aX, aY, G, aZ, a0 int32
	var H, t, I, a1, J, K, L, N, h, O, P, q, Q, R, S, T int32
	var u, U, V, W, X, v, Y, Z, aa, j, ab, ac, ad, a2, r, ae int32
	var af, w, x, ag, ah, ai, aj, ak, c, al, f, am, an, y, a3, a4 int32
	var ao, ap, a5, aq, a6, a7, a8, a9, ar, as, ba, at, bb, bc, bd, au int32
	var be, bf, av, k, aw, bg, ax, bh, ay, bi, bj, az, bk, bl, bm, s int32
	var z, bn, l, bo, aA, bp, bq, br, bs, bt, e, aB, bu, aC, aD, bv int32
	var bw, bx, aE, by, bz, bA, bB, bC, A, bD, aF, aG, B, bE int32
	var bF, bG, bH, bI int64
	_, _, _, _ = bc, bt, bv, bz
	aH = m.G0
	m.G0 = aH - 32
	aI = m.G0
	if aI < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aJ
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if aK&8 == 0 {
		goto f
	}
	Fn10082(m, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	if aM == 0 {
		goto f
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if aN&64 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = C - 48
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	D = aO - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	if D == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C-44)))
	if aQ&-1008 != 0 {
		goto c
	}
	Fn11215(m, n)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
c:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aS&6 == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aT)+8)) = 0
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if av != 0 {
		goto p
	}
q:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if bk&8 == 0 {
		s = l0
		z = l1
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10122(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	s = l0
	z = l1
h:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if bn&32 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = bo - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA == 0 {
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bq&-1008 != 0 {
		goto d
	}
	Fn11215(m, l)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
d:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if bs&4 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = b
b:
	bC = *(*int32)(unsafe.Add(a, _consts[1]))
	if bC != 0 {
		goto t
	}
	aG = z + 28
u:
	B = aG
i:
	bE = m.G0
	m.G0 = bE + 32
	return B
n:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aU == 2 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = l0 + a9
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 1
	as = *(*int32)(unsafe.Add(a, _consts[72]))
	if as != 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+56))
	at = ba
x:
	m.T0[at].(func(*base.Module, int32, int32))(m, b, ar)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 25493620
	bd = *(*int32)(unsafe.Add(a, _consts[73]))
	au = bd - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = au
	if au == 0 {
		goto y
	}
z:
	be = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if be == 1 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, _consts[3])) = l0
	goto g
a:
	return 0
o:
	Fn11600(m, n)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
v:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + aV
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aW) < uint32(g) {
		goto C
	}
	if F&256 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + g*28
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(r) <= uint32(g) {
		goto j
	}
	ae = b + g<<4 + 48
	af = r - g
	w = af & 7
	if w != 0 {
		goto D
	}
	aj = ae
	ak = af
E:
	if 4294967288 < uint32(g-r) {
		goto j
	}
	c = aj
	al = ak
F:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = f
	*(*int32)(unsafe.Add(a, uint32(c+104))) = f
	*(*int32)(unsafe.Add(a, uint32(c+88))) = f
	*(*int32)(unsafe.Add(a, uint32(c+72))) = f
	*(*int32)(unsafe.Add(a, uint32(c+56))) = f
	*(*int32)(unsafe.Add(a, uint32(c+40))) = f
	*(*int32)(unsafe.Add(a, uint32(c+24))) = f
	am = 8
	*(*int32)(unsafe.Add(a, uint32(c+am))) = f
	an = al - am
	if an != 0 {
		c = c + 128
		al = an
		goto F
	}
j:
	y = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if y&1 != 0 {
		goto G
	}
	ao = y
H:
	*(*int32)(unsafe.Add(a, _consts[3])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int32)(unsafe.Add(a, _consts[75]))
	if ap == 7408 {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7 | 131072
	m.T0[ap].(func(*base.Module, int32))(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	s = aq
	z = a6
	goto h
C:
	if F&262144 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if aX&1 == 0 {
		goto J
	}
K:
	G = o << 4
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+60))
	H = aZ + a0
	if i == H {
		goto L
	}
	K = b + G
	L = (H - i) << 4
	if i+1 == o {
		goto M
	}
	N = o - i
	h = K
	O = 0
	P = N & -2
N:
	q = h + L
	Q = 40
	R = h + Q
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(q+Q))) = S
	T = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	u = 32
	bF = *(*int64)(unsafe.Add(a, uint32(h+u)))
	*(*int64)(unsafe.Add(a, uint32(q+u))) = bF
	U = 24
	V = h + U
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(q+U))) = W
	X = 16
	bG = *(*int64)(unsafe.Add(a, uint32(h+X)))
	*(*int64)(unsafe.Add(a, uint32(q+X))) = bG
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	v = W | (O | S)
	Y = h - u
	Z = P - 2
	if Z != 0 {
		h = Y
		O = v
		P = Z
		goto N
	}
	if N&1 == 0 {
		ad = v
		goto O
	}
	aa = v
	j = Y + 32
P:
	ab = L + j
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ac
	bH = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = bH
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	ad = aa | ac
O:
	if ad&65280 == 0 {
		goto k
	}
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2 | 524288
k:
	goto e
J:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + i*28
	goto K
L:
	t = b + G + 41
	I = i - o
R:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a1 != 0 {
		goto Q
	}
	J = I + 1
	if J != 0 {
		t = t - 16
		I = J
		goto R
	}
	goto k
M:
	aa = 0
	j = K + 32
	goto P
D:
	x = ae
	ag = w
S:
	*(*int32)(unsafe.Add(a, uint32(x+8))) = 0
	ah = x + 16
	ai = ag - 1
	if ai != 0 {
		x = ah
		ag = ai
		goto S
	}
	aj = ah
	ak = r - g - w
	goto E
G:
	a3 = *(*int32)(unsafe.Add(a, _consts[34]))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+y)))
	ao = a4
	goto H
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	B = a5 | 1
	goto i
w:
	at = as
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
A:
	Fn10114(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto B
p:
	k = b + 48
	aw = av
T:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	if bg == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	bh = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bh - 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if ay != 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
l:
	az = aw - 1
	if az != 0 {
		k = k + 16
		aw = az
		goto T
	}
	goto q
r:
	Fn11600(m, l)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
s:
	bt = 25638368
	e = *(*int32)(unsafe.Add(a, _consts[76]))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[76])) = aB
	bI = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, _consts[71])) = bI
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = bu - e
	if aC == 16384 {
		goto U
	}
	aE = *(*int32)(unsafe.Add(a, _consts[77]))
	if 31 < uint32(aE) {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, _consts[78]))
	if aC != by {
		goto m
	}
	bz = 25639492
	bA = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bA
	*(*int32)(unsafe.Add(a, _consts[77])) = aE + 1
	*(*int32)(unsafe.Add(a, _consts[79])) = e
	goto b
U:
	aD = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(aD) <= 31 {
		goto V
	}
	Fn9443(m, e)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto b
V:
	bv = 25639500
	bw = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bw
	*(*int32)(unsafe.Add(a, _consts[80])) = aD + 1
	*(*int32)(unsafe.Add(a, _consts[81])) = e
	goto b
m:
	Fn9443(m, e)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
t:
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+24)))
	if bD == 149 {
		aG = A
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = A
	aF = 25638744
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	B = aF
	goto i
}
func Fn10634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aC, c, aD, b, E, l, F, G, i, s, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, j, t, aO, aP, aQ, aR, g, aS, aT, aU, aV, ac int32
	var H, aW, aX, d, aY, aZ, a0, a1, ad, I, a2, J, a3, a4, w, K int32
	var a5, a6, a7, x, a8, a9, ba, u, bb, ae, bc, bd, n, be, bf, bg int32
	var bh, bi, af, bj, bk, bl, bm, o, f, ag, bn, bo, p, ah, bp, h int32
	var L, y, bq, N, O, q, ai, P, aj, Q, ak, R, al, am, an, S int32
	var br, ao, T, ap, aq, z, bs, k, bt, bu, bv, bw, bx, e, ar, by int32
	var bz, U, V, bA, as, W, at, A, B, bB, au, bC, bD, av, X, aw int32
	var Y, C, bE, bF, r, bG, bH, bI, ax, bJ, ay, bK, az, aA, D, bL int32
	var bM, aB, Z, bN, aa, bO, bP, ab, v int32
	var bQ int64
	_, _ = aP, by
	aC = m.G0
	c = aC - 48
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b = l4 + aD
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if E != 7 {
		goto v
	}
	i = l0
w:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(aE) < 2 {
		o = i
		goto d
	}
	aF = Fn11286(m, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aH&64 != 0 {
		o = i
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aI - 1
	o = i
d:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 == 0 {
		goto x
	}
	p = l1
y:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ah != 4 {
		goto z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bp
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bG&4 != 0 {
		goto A
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay+(bK|r)<<2)))
	if az != -1 {
		goto B
	}
k:
	Z = 0
C:
	if Z != 0 {
		v = Z
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aa = bN
l:
	bO = Fn10087(m, f, aa)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	ab = bO
D:
	if ab != 0 {
		v = ab
		goto e
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
b:
	m.G0 = c + 48
	return
m:
	if t != 8 {
		goto F
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aS + 1
	if l1 == 0 {
		goto n
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aT != 0 {
		goto n
	}
	Fn10101(m, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	H = 25638056
o:
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	d = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, H, 2, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if d == 25638056 {
		goto G
	}
	if d == 0 {
		goto p
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch ad {
	case 0:
		goto p
	default:
	case 10:
		goto H
	}
	if d == b {
		w = d
		K = ad
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if J&65280 == 0 {
		w = b
		K = J
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a3 + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	w = b
	K = a4
q:
	if K&255 == 8 {
		u = w
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
	Fn11872(m, 8, 8492828, c+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	u = w
g:
	if u == b {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = u
h:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = bb - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto b
	}
	Fn11600(m, g)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
I:
	if 2 < uint32(G) {
		j = F
		t = G
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if aJ == 0 {
		goto r
	}
	aK = Fn10102(m, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
v:
	if E != 10 {
		j = l0
		t = E
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = l + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if G != 7 {
		goto I
	}
	i = F
	goto w
a:
	return
r:
	aM = Fn11261(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aM
	o = F
	goto d
J:
	if uint32(t) <= 2 {
		goto K
	}
	Fn10294(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
F:
	if t != 6 {
		goto J
	}
	if l1 == 0 {
		goto L
	}
	aP = Fn11181(m, l1, 2, l4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn10081(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
L:
	Fn10303(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto M
n:
	if l2 != 1 {
		H = l1
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aV == 1 {
		goto N
	}
	ac = 0
O:
	H = l1 + ac
	goto o
N:
	ac = 16
	goto O
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	Fn11872(m, 8, 8492828, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto h
H:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a8 != 1 {
		u = d
		goto g
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(x)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(d))) = bQ
	Fn9486(m, x)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	u = d
	goto g
K:
	if t == 0 {
		goto P
	}
Q:
	n = Fn11261(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	if bf != 2 {
		o = j
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bg + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	af = bi - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		o = j
		goto d
	}
	Fn11322(m, n)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if l1 == 0 {
		goto s
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bk != 0 {
		goto s
	}
	Fn10101(m, l4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
P:
	Fn10099(m, l4)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto Q
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	goto b
x:
	ag = Fn11308(m, f, 25638056)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ag != 0 {
		v = ag
		goto e
	}
	Fn10094(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
f:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar == 0 {
		goto R
	}
	U = ar
S:
	V = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(V+(bA|U)<<2)))
	if as == -1 {
		goto T
	}
	W = as + V
	at = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if at == e {
		Y = W
		goto t
	}
	A = W
	B = at
U:
	bB = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if bB != U {
		goto i
	}
	if B == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if au != bC {
		goto i
	}
	bD = Fn28009(m, B+16, e+16, au)
	a = m.M
	if bD == 0 {
		Y = A
		goto t
	}
i:
	av = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if av == -1 {
		goto V
	}
	X = av + V
	aw = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aw != e {
		A = X
		B = aw
		goto U
	}
	Y = X
t:
	C = Y
u:
	if C != 0 {
		v = C
		goto e
	}
	bE = Fn10089(m, f, e)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ab = bE
	goto D
W:
	bu = Fn10098(m, f, p, c+32, l4)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	switch bu - 4 {
	case 0:
		goto X
	default:
		goto E
	case 2:
		goto Y
	}
Z:
	goto W
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	p = bt + 8
	goto y
ab:
	h = *(*int32)(unsafe.Add(a, uint32(p)))
	L = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < L {
		e = h
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L <= 47 {
		goto ac
	}
ad:
	N = h + 16
	O = c + 44
	q = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = base.B2i32(ai == 45)
	aj = N + P
	Q = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if base.B2i32(Q == 48)&base.B2i32(2 <= uint32(y)) != 0 {
		k = q
		goto c
	}
	ak = y - P
	if 10 < ak {
		k = q
		goto c
	}
	if base.B2i32(ak == 10)&base.B2i32(51 <= Q) != 0 {
		k = q
		goto c
	}
	R = Q - 48
	*(*int32)(unsafe.Add(a, uint32(O))) = R
	if ai == 45 {
		goto ae
	}
	al = 1
af:
	if y != al {
		goto ag
	}
	z = R
ah:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bs == 45 {
		goto ai
	}
	if z < 0 {
		k = q
		goto c
	}
aj:
	k = 1
c:
	if k != 0 {
		goto j
	}
	e = h
	goto f
z:
	switch ah - 6 {
	case 0:
		goto ab
	default:
		goto Z
	case 4:
		goto aa
	}
ac:
	if L != 45 {
		e = h
		goto f
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((bq-58)&255) < 246 {
		e = h
		goto f
	}
	goto ad
ae:
	al = 2
	goto af
ag:
	am = P ^ -1 + y
	an = R
	S = aj + 1
ak:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	ao = (br - 48) & 255
	if 9 < uint32(ao) {
		k = q
		goto c
	}
	T = an*10 + ao
	*(*int32)(unsafe.Add(a, uint32(O))) = T
	ap = 1
	aq = am - ap
	if aq != 0 {
		am = aq
		an = T
		S = S + ap
		goto ak
	}
	z = T
	goto ah
ai:
	if z-1 < 0 {
		k = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 0 - z
	goto aj
X:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bx
	goto j
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = bw
	goto f
R:
	by = Fn11774(m, e)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = bz
	goto S
T:
	C = 0
	goto u
V:
	C = 0
	goto u
A:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(bH) <= uint32(r) {
		aa = r
		goto l
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = bI + r<<4
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if bJ == 0 {
		aa = r
		goto l
	}
	v = ax
	goto e
B:
	aA = az
al:
	D = aA + ay
	bL = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bL != r {
		goto am
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if bM == 0 {
		Z = D
		goto C
	}
am:
	aB = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aB != -1 {
		aA = aB
		goto al
	}
	goto k
	goto k
}
func Fn10806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aZ, n, a0, j, a1, p, X, Y, Z, a2, aa, b, ab, o, ac, a3 int32
	var a4, a5, ad, a6, ae, a7, af, ag, q, a8, a9, ah, y, z, d, A int32
	var r, ba, B, C, k, ai, D, aj, E, ak, F, al, am, an, G, bb int32
	var ao, H, ap, aq, s, bc, h, t, ar, bd, be, bf, as, bg, at, bh int32
	var au, av, u, bi, bj, aw, I, J, bk, bl, bm, ax, bn, bo, K, L int32
	var bp, ay, N, az, v, w, bq, aA, br, bs, aB, O, aC, P, Q, g int32
	var aD, bt, R, aE, bu, bv, l, bw, S, bx, aF, by, aG, bz, bA, aH int32
	var bB, aI, bC, bD, aJ, aK, bE, bF, bG, aL, aM, bH, e, aN, bI, bJ int32
	var aO, aP, T, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, f, bU, U int32
	var bV, bW, bX, bY, bZ, i, b0, V, b1, aQ, b2, aR, b3, b4, b5, b6 int32
	var aS, b7, aT, b8, b9, aU, aV, ca, cb, cc, aW, aX, cd, x, ce, cf int32
	var c int32
	var W, cg, aY float64
	_, _, _, _, _ = bn, bC, bF, b8, cb
	aZ = m.G0
	n = aZ - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + a1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if X != 7 {
		goto w
	}
	aa = p
x:
	b = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ab != 6 {
		goto y
	}
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < A {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A <= 47 {
		goto z
	}
A:
	B = d + 16
	C = n + 12
	k = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = base.B2i32(ai == 45)
	aj = B + D
	E = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if base.B2i32(E == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		h = k
		goto d
	}
	ak = r - D
	if 10 < ak {
		h = k
		goto d
	}
	if base.B2i32(ak == 10)&base.B2i32(51 <= E) != 0 {
		h = k
		goto d
	}
	F = E - 48
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	if ai == 45 {
		goto B
	}
	al = 1
C:
	if r != al {
		goto D
	}
	s = F
E:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bc == 45 {
		goto F
	}
	if s < 0 {
		h = k
		goto d
	}
G:
	h = 1
d:
	if h == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ar = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bd&4 != 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at+(bh|t)<<2)))
	if au == -1 {
		I = ar
		goto i
	}
	av = au
I:
	u = av + at
	bi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bi != t {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bj != 0 {
		goto n
	}
	J = u
o:
	g = J
j:
	aD = 1
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bt&aD == 0 {
		goto J
	}
	if g == 0 {
		i = aD
		goto e
	}
	e = g
K:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aN != 10 {
		goto L
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bU + 8
	goto K
a:
	m.G0 = n + 16
	return c
g:
	ce = Fn10127(m, l0, x)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto b
	}
	c = ce
	goto a
e:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = l0 + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+9)))
	if b1 == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(V)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	if aR != 0 {
		goto p
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn11804(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto b
	}
p:
	b5 = *(*int32)(unsafe.Add(a, _consts[1]))
	if b5 != 0 {
		goto M
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aS != 18 {
		goto N
	}
	if i != 0 {
		goto O
	}
	b8 = 25493620
	b9 = *(*int32)(unsafe.Add(a, _consts[73]))
	aU = b9 - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aU == 0 {
		goto P
	}
Q:
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if ca == 1 {
		x = aV
		goto g
	}
	c = aV
	goto a
q:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bV&1 == 0 {
		goto R
	}
	bY = Fn10799(m, U, j, l0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	i = bY
	goto e
w:
	if X != 10 {
		U = p
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = Y + 8
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if a2 != 7 {
		U = Z
		goto q
	}
	aa = Z
	goto x
f:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax == 0 {
		goto S
	}
	K = ax
T:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(L+(bp|K)<<2)))
	if ay == -1 {
		goto U
	}
	N = ay + L
	az = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if az == d {
		P = N
		goto r
	}
	v = N
	w = az
V:
	bq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bq != K {
		goto k
	}
	if w == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aA != br {
		goto k
	}
	bs = Fn28009(m, w+16, d+16, aA)
	a = m.M
	if bs == 0 {
		P = v
		goto r
	}
k:
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aB == -1 {
		goto W
	}
	O = aB + L
	aC = *(*int32)(unsafe.Add(a, uint32(O)+20))
	if aC != d {
		v = O
		w = aC
		goto V
	}
	P = O
r:
	Q = P
s:
	g = Q
	goto j
X:
	bk = Fn10797(m, b, j, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	if bm == 0 {
		g = bk
		goto j
	}
	i = 0
	goto e
y:
	if ab != 4 {
		goto X
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	ac = 0
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a3&4 != 0 {
		goto Y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = *(*int32)(unsafe.Add(a, uint32(ae+(a7|o)<<2)))
	if af == -1 {
		y = ac
		goto l
	}
	ag = af
Z:
	q = ag + ae
	a8 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if a8 != o {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if a9 != 0 {
		goto t
	}
	z = q
u:
	g = z
	goto j
l:
	z = y
	goto u
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(o) < uint32(a4) {
		goto aa
	}
ab:
	z = 0
	goto u
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = a5 + o<<4
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if a6 != 0 {
		y = ad
		goto l
	}
	goto ab
ac:
	y = ac
	goto l
t:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ah != -1 {
		ag = ah
		goto Z
	}
	goto ac
z:
	if A != 45 {
		goto f
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((ba-58)&255) < 246 {
		goto f
	}
	goto A
B:
	al = 2
	goto C
D:
	am = D ^ -1 + r
	an = F
	G = aj + 1
ad:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ao = (bb - 48) & 255
	if 9 < uint32(ao) {
		h = k
		goto d
	}
	H = an*10 + ao
	*(*int32)(unsafe.Add(a, uint32(C))) = H
	ap = 1
	aq = am - ap
	if aq != 0 {
		am = aq
		an = H
		G = G + ap
		goto ad
	}
	s = H
	goto E
F:
	if s-1 < 0 {
		h = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0 - s
	goto G
i:
	J = I
	goto o
H:
	be = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(t) < uint32(be) {
		goto ae
	}
af:
	J = 0
	goto o
ae:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = bf + t<<4
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	if bg != 0 {
		I = as
		goto i
	}
	goto af
ag:
	I = ar
	goto i
n:
	aw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aw != -1 {
		av = aw
		goto I
	}
	goto ag
b:
	return 0
S:
	bn = Fn11774(m, d)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = bo
	goto T
U:
	Q = 0
	goto s
W:
	Q = 0
	goto s
J:
	R = 0
	if g == R {
		l = R
		goto m
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if uint32(aE) < 2 {
		l = R
		goto m
	}
	if aE != 10 {
		l = 1
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+16)))
	l = base.B2i32(bv != 1)
m:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = l0 + bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if bx == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	by = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = by - 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	if aG != 0 {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn11804(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
v:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH != 18 {
		goto ah
	}
	if l != 0 {
		goto ai
	}
	bC = 25493620
	bD = *(*int32)(unsafe.Add(a, _consts[73]))
	aJ = bD - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aJ == 0 {
		goto aj
	}
ak:
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if bE == 1 {
		x = aK
		goto g
	}
	c = aK
	goto a
al:
	if l == 0 {
		goto am
	}
	bF = 25493620
	bG = *(*int32)(unsafe.Add(a, _consts[73]))
	aL = bG - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aL == 0 {
		goto an
	}
ao:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if bH == 1 {
		x = aM
		goto g
	}
	c = aM
	goto a
ah:
	if aH == 34 {
		goto al
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto ap
	}
	aI = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+bB)+8)) = aI
	c = l1 + 28
	goto a
ap:
	aI = 3
	goto aq
ai:
	c = l1 + 56
	goto a
aj:
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ak
am:
	c = l1 + 56
	goto a
an:
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ao
L:
	switch aN - 3 {
	case 0:
		goto h
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	case 5:
		goto av
	case 6:
		goto aw
	default:
	}
ax:
	f = 0
c:
	i = f ^ 1
	goto e
aw:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	f = base.B2i32(bT != 0)
	goto c
av:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if bP == 3283 {
		goto ay
	}
	bQ = Fn11669(m, e)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	f = bQ
	goto c
au:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+24))
	f = base.B2i32(bM != 0)
	goto c
h:
	f = 1
	goto c
at:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if 1 < uint32(aP) {
		goto h
	}
	T = 0
	if aP == T {
		f = T
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	if bK == 48 {
		f = T
		goto c
	}
	goto h
as:
	W = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(W, W) != 0 {
		goto az
	}
	aY = W
aA:
	if base.F64_ne(aY, float64(0)) != 0 {
		goto h
	}
	goto ax
ar:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	f = base.B2i32(bI != 0)
	goto c
az:
	Fn11645(m, 18)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	cg = *(*float64)(unsafe.Add(a, uint32(e)))
	aY = cg
	goto aA
ay:
	f = 1
	goto c
R:
	bW = Fn10798(m, U, j, l0)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	i = bW
	goto e
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = b6
	goto a
aB:
	if i == 0 {
		goto aC
	}
	cb = 25493620
	cc = *(*int32)(unsafe.Add(a, _consts[73]))
	aW = cc - 1
	*(*int32)(unsafe.Add(a, _consts[73])) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aW == 0 {
		goto aD
	}
aE:
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if cd != 1 {
		c = aX
		goto a
	}
	x = aX
	goto g
N:
	if aS == 34 {
		goto aB
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto aF
	}
	aT = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+b7)+8)) = aT
	c = l1 + 28
	goto a
aF:
	aT = 3
	goto aG
O:
	c = l1 + 56
	goto a
P:
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Q
aC:
	c = l1 + 56
	goto a
aD:
	*(*int32)(unsafe.Add(a, _consts[73])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aE
}
func Fn11543(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, d, x, b, y, z, A, n, i, j, o, B, k, C, g, D int32
	var p, E, q, e, F, r, G, s, c, t, H, f, I, J, K, L int32
	var N, O, P, Q, u, R, v, S, T, U, V, W, h, w int32
	var X int64
	l = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b = Fn11264(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if z == 0 {
		goto b
	}
	Fn11272(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n <= 0 {
		goto b
	}
	i = n
	j = l
	o = l
d:
	B = *(*int32)(unsafe.Add(a, uint32(d)+184))
	k = *(*int32)(unsafe.Add(a, uint32(B+j)))
	if k == 0 {
		h = i
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	g = l0 + C
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch D {
	case 0:
		h = i
		goto c
	default:
		e = g
	case 10:
		goto e
	}
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if F != 0 {
		goto g
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 1
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	t = s * 24
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = t + H
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(f))) = X
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K & -17
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 == 0 {
		goto j
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O == 0 {
		P = *(*int32)(unsafe.Add(a, uint32(c)+12))
		Q = Fn11775(m, c+16, P)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = u
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = (u | R) << 2
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(v+S)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(U+v))) = t
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V + 1
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = W
c:
	w = o + 1
	if w < h {
		i = h
		j = j + 4
		o = w
		goto d
	}
b:
	return b
a:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E == 1 {
		goto l
	}
	q = g
m:
	e = q
	goto f
l:
	q = p + 8
	goto m
g:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	goto h
j:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
	goto k
}
func Fn11966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, L, d, bg, bh, bi, ao, ap, N, aq, l, bj, bk, ar, z, bl int32
	var as, b, c, at, au, av, aw, f, ax, O, A, ay, P, Q, g, bm int32
	var bn, az, R, aA, n, bo, bp, aB, B, bq, aC, aD, aE, w, S, o int32
	var aF, br, T, aG, C, aH, U, V, W, bs, bt, aI, X, aJ, p, bu int32
	var bv, aK, D, bw, aL, aM, aN, aO, Y, q, aP, bx, aQ, by, Z, h int32
	var bz, bA, aR, aa, aS, r, bB, bC, aT, E, bD, aU, aV, aW, x, ab int32
	var s, aX, bE, ac, aY, F, aZ, ad, t, a0, bF, a1, a2, G, ae, a3 int32
	var bG, e, k, a4, a5, bH, af, a6, a7, bI, H, a8, I, bJ, a9, i int32
	var bK, ba, ag, bL, y, ah, u, bb, bM, ai, bc, J, bd, aj, v, be int32
	var bN, ak, bf, K, al, am, an int32
	_ = bJ
	j = l1
	L = 0
	if l3 <= L {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d == 0 {
		b = L
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bg == j {
		goto n
	}
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(bh)
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bi)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	N = 8
	aq = d + N
	l = ap - aq
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(l)
	bj = int32(uint32(ao) >> (uint(N) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bj)
	bk = int32(uint32(l) >> (uint(N) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bk)
	ar = (l + 7) & -8
	z = ar - l
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(z)
	if l != ar {
		goto o
	}
	as = ap
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z + as
	b = L
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	at = l0 - c
	au = at + 8228
	av = 0
	if av < au {
		goto q
	}
	aw = av
r:
	if b != 0 {
		goto s
	}
	f = aw
t:
	if l3 < f {
		goto u
	}
	A = l3 - f
	if A <= 8183 {
		goto v
	}
	if b != 0 {
		goto w
	}
	aN = c
x:
	aO = 0
	if 65536 <= uint32(l3) {
		goto y
	}
	e = aN
	k = l3
	a4 = aO
z:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(j)
	bH = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bH)
	af = 8
	a6 = e + af
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(a7)
	bI = int32(uint32(a7) >> (uint(af) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bI)
	H = (k + 7) & -8
	a8 = k - H
	I = a8 + af
	bJ = base.B2i32(k == H)
	if k == H {
		goto A
	}
	a9 = I
B:
	i = k - a9
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(i)
	bK = int32(uint32(i) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bK)
	ba = (i + 7) & -8
	ag = ba - i
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(ag)
	if i == ba {
		goto d
	}
	if ag == 0 {
		goto d
	}
	base.MemoryFill(m, i+a6, int32(0), ag)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = l0 + 44
	ah = bL - y
	u = 0
C:
	bb = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = bb
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = Fn12027(m, bM, u+y, ah-u)
	a = m.M
	if bb < ai {
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, _consts[83]))
	if bc == 27 {
		J = u
		goto e
	}
	if bc != 0 {
		goto E
	}
	J = u
e:
	if J != ah {
		u = J
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	aj = 1
f:
	if aj == 0 {
		goto a
	}
	v = 0
F:
	be = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = be
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = Fn12027(m, bN, v+(l2+a4), i-v)
	a = m.M
	if be < ak {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, _consts[83]))
	if bf == 27 {
		K = v
		goto g
	}
	if bf != 0 {
		goto H
	}
	K = v
g:
	if K != i {
		v = K
		goto F
	}
I:
	if k == H {
		an = l3
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = al
	*(*uint8)(unsafe.Add(a, uint32(al)+1)) = uint8(j)
	am = al + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = am
	if I != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = am + I
	return l3
m:
	return 0
n:
	b = d
	goto c
o:
	if z != 0 {
		goto L
	}
M:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	as = bl
	goto p
L:
	base.MemoryFill(m, l+aq, int32(0), z)
	goto M
q:
	aw = au
	goto r
s:
	f = at + 8236
	goto t
u:
	if b == 0 {
		goto N
	}
	O = c
O:
	if l3 != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l3 + O
	return l3
N:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	ax = c + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ax
	O = ax
	goto O
P:
	base.MemoryCopy(m, O, l2, l3)
	goto Q
b:
	return an
a:
	an = -1
	goto b
v:
	if 0 < f {
		goto R
	}
S:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g != 0 {
		goto T
	}
	aE = Q
U:
	w = l0 + 44
	S = aE - w
	o = 0
V:
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = aF
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = Fn12027(m, br, o+w, S-o)
	a = m.M
	if aF < T {
		goto W
	}
	aG = *(*int32)(unsafe.Add(a, _consts[83]))
	if aG == 27 {
		C = o
		goto h
	}
	if aG != 0 {
		goto X
	}
	C = o
h:
	if C != S {
		o = C
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	U = 1
i:
	if U == 0 {
		goto a
	}
	if l3 <= f {
		an = l3
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = V
	*(*uint8)(unsafe.Add(a, uint32(V)+1)) = uint8(j)
	W = V + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = W
	if A != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = W + A
	return l3
R:
	if b == 0 {
		goto aa
	}
	P = c
ab:
	if f != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = P + f
	goto S
aa:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	ay = c + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ay
	P = ay
	goto ab
ac:
	base.MemoryCopy(m, P, l2, f)
	goto ad
T:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(bm)
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bn)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(az)
	R = 8
	aA = g + R
	n = Q - aA
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(n)
	bo = int32(uint32(az) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bo)
	bp = int32(uint32(n) >> (uint(R) % 32))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(bp)
	aB = (n + 7) & -8
	B = aB - n
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(B)
	if aB != n {
		goto ae
	}
	aC = Q
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	aD = aC + B
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aD
	aE = aD
	goto U
ae:
	if B != 0 {
		goto ag
	}
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = bq
	goto af
ag:
	base.MemoryFill(m, n+aA, int32(0), B)
	goto ah
X:
	if S == T {
		goto ai
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	U = aH
	goto i
W:
	C = o + T
	goto h
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	U = 1
	goto i
Y:
	base.MemoryCopy(m, W, l2+f, A)
	goto Z
w:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(bs)
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bt)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aI)
	X = 8
	aJ = b + X
	p = c - aJ
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(p)
	bu = int32(uint32(aI) >> (uint(X) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bu)
	bv = int32(uint32(p) >> (uint(X) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bv)
	aK = (p + 7) & -8
	D = aK - p
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(D)
	if p != aK {
		goto aj
	}
	aL = c
ak:
	aM = aL + D
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aM
	aN = aM
	goto x
aj:
	if D != 0 {
		goto al
	}
am:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aL = bw
	goto ak
al:
	base.MemoryFill(m, p+aJ, int32(0), D)
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto a
y:
	Y = aO
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(q)+3)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 63743
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(j)
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(bx)
	aQ = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q + aQ
	by = int32(uint32(aP) >> (uint(aQ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(by)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h != 0 {
		goto ap
	}
	aW = Z
aq:
	x = l0 + 44
	ab = aW - x
	s = 0
ar:
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = aX
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = Fn12027(m, bE, s+x, ab-s)
	a = m.M
	if aX < ac {
		goto as
	}
	aY = *(*int32)(unsafe.Add(a, _consts[83]))
	if aY == 27 {
		F = s
		goto j
	}
	if aY != 0 {
		goto at
	}
	F = s
j:
	if F != ab {
		s = F
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x
	ad = 1
k:
	if ad == 0 {
		goto a
	}
	t = 0
au:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[83])) = a0
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = Fn12027(m, bF, t+(l2+Y), 65528-t)
	a = m.M
	if a0 < a1 {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[83]))
	if a2 == 27 {
		G = t
		goto l
	}
	if a2 != 0 {
		goto an
	}
	G = t
l:
	if G != 65528 {
		t = G
		goto au
	}
	ae = Y + 65528
	a3 = l3 - ae
	if 65535 < a3 {
		Y = ae
		goto ao
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = bG
	k = a3
	a4 = ae
	goto z
ap:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(bz)
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bA)
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aR)
	aa = 8
	aS = h + aa
	r = Z - aS
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(r)
	bB = int32(uint32(aR) >> (uint(aa) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bB)
	bC = int32(uint32(r) >> (uint(aa) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(bC)
	aT = (r + 7) & -8
	E = aT - r
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(E)
	if aT != r {
		goto aw
	}
	aU = Z
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	aV = aU + E
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aV
	aW = aV
	goto aq
aw:
	if E != 0 {
		goto ay
	}
az:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aU = bD
	goto ax
ay:
	base.MemoryFill(m, r+aS, int32(0), E)
	goto az
at:
	if ab == ac {
		goto aA
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x
	ad = aZ
	goto k
as:
	F = s + ac
	goto j
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = x
	ad = 1
	goto k
av:
	G = t + a1
	goto l
A:
	a9 = a5
	goto B
E:
	if ah == ai {
		goto aB
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	aj = bd
	goto f
D:
	J = u + ai
	goto e
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	aj = 1
	goto f
H:
	if i == ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto a
G:
	K = v + ak
	goto g
J:
	base.MemoryCopy(m, am, l2+l3-a8-8, I)
	goto K
}
func Fn12034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, B, f, g, h, a3, a4, d, a5, Z, C, a6, aa, ab, D, a7 int32
	var ac, ad, E, a8, ae, af, a9, i, ba, bb, F, ag, ah, ai, aj, n int32
	var c, bc, ak, j, r, al, am, an, G, bd, ao, e, ap, H, be, aq int32
	var k, ar, I, bf, as, at, au, b, av, J, K, s, t, aw, ax, ay int32
	var l, u, az, aA, aB, bg, aC, aD, bh, v, aE, w, aF, x, bi, aG int32
	var bj, aH, bk, aI, bl, L, aJ, aK, N, O, aL, bm, aM, aN, bn, P int32
	var y, Q, o, R, S, T, aO, aP, U, bo, aQ, p, V, aR, aS, W int32
	var bp, aT, q, X, aU, aV, Y, bq, aW, z, aX, aY int32
	var aZ, br, a0, bs, a1, bt, bu, a2 int64
	A = 0
	if A < l0 {
		goto t
	}
u:
	a9 = m.G0
	i = a9 - 16
	m.G0 = i
	if l4 != 0 {
		goto v
	}
	bb = Fn27770(m, l0, l1, l2, l3, 0)
	a = m.M
	F = bb
g:
	m.G0 = i + 16
	return F
b:
	ag = 8
	ah = 0
	if l0 == ah {
		n = ah
		goto h
	}
	a0 = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(ag)
	ai = base.I32_wrap_i64(a0)
	if uint32(l0|ag) < 65536 {
		n = ai
		goto h
	}
	if base.I32_wrap_i64(int64(uint64(a0)>>32)) != 0 {
		goto w
	}
	aj = ai
x:
	n = aj
h:
	c = Fn28044(m, n)
	a = m.M
	if c == 0 {
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c-4))))
	if bc&3 == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	base.MemoryFill(m, c, int32(0), n)
c:
	if c != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 48
	return -1
t:
	B = 4
	f = l3 + B
	g = l2 + B
	h = l1 + B
	a3 = *(*int32)(unsafe.Add(a, _consts[84]))
	a4 = *(*int32)(unsafe.Add(a, _consts[85]))
	d = A
z:
	if a4 <= d {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+d*12))))
	if a5 != 1 {
		goto a
	}
	if l1 == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Z == 0 {
		goto i
	}
	C = h
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a6 == d {
		goto b
	}
	aa = C + 4
	if uint32(aa) < uint32(h+Z<<2) {
		C = aa
		goto A
	}
i:
	if l2 == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ab == 0 {
		goto j
	}
	D = g
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a7 == d {
		goto b
	}
	ac = D + 4
	if uint32(ac) < uint32(g+ab<<2) {
		D = ac
		goto B
	}
j:
	if l3 == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ad == 0 {
		goto a
	}
	E = f
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a8 == d {
		goto b
	}
	ae = E + 4
	if uint32(ae) < uint32(f+ad<<2) {
		E = ae
		goto C
	}
a:
	af = d + 1
	if af < l0 {
		d = af
		goto z
	}
	goto u
v:
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if !(1000000 <= uint64(aZ)) {
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
		br = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(i))) = br
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = base.I32_wrap_i64(aZ) * 1000
		ba = Fn27770(m, l0, l1, l2, l3, i)
		a = m.M
		F = ba
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 28
	F = -1
	goto g
k:
	Fn28045(m, c)
	a = m.M
	return aY
w:
	aj = -1
	goto x
y:
	ak = 0
	j = ak
	r = ak
D:
	al = 0
	if l1 == al {
		e = al
		goto d
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if an == am {
		e = am
		goto d
	}
	G = h
E:
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if bd == j {
		goto F
	}
	ao = G + 4
	if uint32(ao) < uint32(h+an<<2) {
		G = ao
		goto E
	}
	e = 0
d:
	if l2 == 0 {
		k = e
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ap == 0 {
		k = e
		goto e
	}
	H = g
G:
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if j != be {
		goto H
	}
	k = e | 2
e:
	if l3 == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ar == 0 {
		goto f
	}
	I = f
I:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if j != bf {
		goto J
	}
	at = k | 512
K:
	au = c + r<<3
	*(*uint16)(unsafe.Add(a, uint32(au)+4)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	b = r + 1
L:
	av = j + 1
	if av != l0 {
		j = av
		r = b
		goto D
	}
	if l4 != 0 {
		goto M
	}
	J = -1
N:
	K = 0
	if b == K {
		goto l
	}
	s = c
	t = 1
O:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 0 <= aw {
		goto P
	}
	if uint32(t) < uint32(b) {
		goto m
	}
l:
	bn = Fn12033(m, c, b, J)
	a = m.M
	P = bn
n:
	if P < 0 {
		goto Q
	}
	if l1 != 0 {
		goto R
	}
S:
	if l2 != 0 {
		goto T
	}
U:
	if l3 != 0 {
		goto V
	}
W:
	if b <= 0 {
		goto X
	}
	y = 0
	Q = A
Y:
	o = c + Q<<3
	R = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if S&1 == 0 {
		p = y
		goto o
	}
	if R&12289 == 0 {
		p = y
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = h + T<<2
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if T != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	*(*int32)(unsafe.Add(a, uint32(l1))) = T + 1
ab:
	p = y + 1
o:
	if S&2 == 0 {
		q = p
		goto p
	}
	if R&4098 == 0 {
		q = p
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	aR = g + V<<2
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if V != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	*(*int32)(unsafe.Add(a, uint32(l2))) = V + 1
ae:
	q = p + 1
p:
	if S&512 == 0 {
		z = q
		goto q
	}
	if R&512 == 0 {
		z = q
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	aU = f + X<<2
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if X != 0 {
		goto af
	}
r:
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV
	*(*int32)(unsafe.Add(a, uint32(l3))) = X + 1
ag:
	z = q + 1
q:
	aX = Q + 1
	if b != aX {
		y = z
		Q = aX
		goto Y
	}
	aY = z
	goto k
F:
	e = 1
	goto d
H:
	aq = H + 4
	if uint32(aq) < uint32(g+ap<<2) {
		H = aq
		goto G
	}
	k = e
	goto e
f:
	if k == 0 {
		b = r
		goto L
	}
	at = k
	goto K
J:
	as = I + 4
	if uint32(as) < uint32(f+ar<<2) {
		I = as
		goto I
	}
	goto f
M:
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	a1 = 1000
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bu = base.I64_div_s(bt+999, a1)
	J = base.I32_wrap_i64(bs*a1 + bu)
	goto N
m:
	s = s + 8
	t = t + 1
	goto O
s:
	if ax == ay {
		goto l
	}
	l = Fn28044(m, b<<3)
	a = m.M
	if l != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = 48
	P = -1
	goto n
P:
	ax = Fn12040(m, aw)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(b) <= uint32(t) {
		goto s
	}
	if ax != ay {
		goto s
	}
	goto m
ah:
	u = 0
	az = b
ai:
	aA = u + l
	a2 = *(*int64)(unsafe.Add(a, uint32(c+u)))
	*(*int64)(unsafe.Add(a, uint32(aA))) = a2
	aB = base.I32_wrap_i64(a2)
	if 0 <= aB {
		goto aj
	}
ak:
	aC = az - 1
	if aC != 0 {
		u = u + 8
		az = aC
		goto ai
	}
	aD = b & 3
	bh = Fn12033(m, l, b, J)
	a = m.M
	if 4 <= uint32(b) {
		goto al
	}
	aJ = K
am:
	aK = aJ<<3 | 6
	N = l + aK
	O = c + aK
	aL = aD
an:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(bm)
	aM = 8
	aN = aL - 1
	if aN != 0 {
		N = N + aM
		O = O + aM
		aL = aN
		goto an
	}
ao:
	Fn28045(m, l)
	a = m.M
	P = bh
	goto n
aj:
	bg = Fn12040(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA))) = bg
	goto ak
al:
	v = 0
	aE = K
ap:
	w = c + v
	aF = 6
	x = v + l
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(x+aF))))
	*(*uint16)(unsafe.Add(a, uint32(w+aF))) = uint16(bi)
	aG = 14
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(x+aG))))
	*(*uint16)(unsafe.Add(a, uint32(w+aG))) = uint16(bj)
	aH = 22
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(x+aH))))
	*(*uint16)(unsafe.Add(a, uint32(w+aH))) = uint16(bk)
	aI = 30
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(x+aI))))
	*(*uint16)(unsafe.Add(a, uint32(w+aI))) = uint16(bl)
	L = aE + 4
	if b&-4 != L {
		v = v + 32
		aE = L
		goto ap
	}
	if aD == 0 {
		goto ao
	}
	aJ = L
	goto am
Q:
	Fn28045(m, c)
	a = m.M
	return -1
R:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto W
X:
	aY = 0
	goto k
Z:
	U = h
aq:
	bo = *(*int32)(unsafe.Add(a, uint32(U)))
	if bo == aP {
		goto ab
	}
	aQ = U + 4
	if uint32(aQ) < uint32(aO) {
		U = aQ
		goto aq
	}
	goto aa
ac:
	W = g
ar:
	bp = *(*int32)(unsafe.Add(a, uint32(W)))
	if bp == aS {
		goto ae
	}
	aT = W + 4
	if uint32(aT) < uint32(aR) {
		W = aT
		goto ar
	}
	goto ad
af:
	Y = f
as:
	bq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bq == aV {
		goto ag
	}
	aW = Y + 4
	if uint32(aW) < uint32(aU) {
		Y = aW
		goto as
	}
	goto r
	goto r
}
func Fn12290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var y, b3, d, aF, h, aG, aH, aI, aJ, S, aK, aL, aM, T, aN, aO int32
	var aP, aQ, aR, z, U, aS, aT, V, aU, aV, aW, W, aX, aY, X, aZ int32
	var Y, Z, aa, A, ab, a0, a1, ac, a2, a3, a4, ad, a5, a6, ae, a7 int32
	var af, ag, q, ah, ai, a8, B, r, C, a9, ba, b4, aj, bb, ak, bc int32
	var al, bd, e, be, b5, b6, b7, b8, am, b9, an, ca, bf, s, ao, bg int32
	var ap, aq, t, cb, cc, cd, ce, cf, bh, i, ar, cg, f, ch, as, bi int32
	var u, bj, ci, bk, bl, D, cj, bm, bn, j, bo, bp, at, ck, bq, br int32
	var E, cl, F, cm, bs, cn, bt, bu, co, cp, cq, G, bv, au, cr, av int32
	var bw, bx, v, by, bz, b, bA, bB, H, bC, I, cs, bD, bE, aw, bF int32
	var bG, ct, bH, cu, J, ax, cv, bI, K, bJ, L, cw, bK, bL, ay, bM int32
	var bN, cx, bO, cy, w, cz, bP, N, bQ, O, cA, bR, bS, az, bT, bU int32
	var cB, bV, cC, cD, aA, cE, g, cF, aB, cG, aC, cH, P, cI, cJ, cK int32
	var k, cL, aD, cM, Q, cN, cO, cP, cQ, cR, l, n, o, cS, x, cT int32
	var bW, bX, bY, p, cU, bZ, aE, R, cV, b0, b1, b2, cW, c int32
	var cX, cY, cZ, c0 int64
	y = 0
	b3 = m.G0
	d = b3 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	if l0 == y {
		goto t
	}
	if l1 == 0 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = d + 16
	aG = base.I32_rotl(aF, int32(15))
	aH = aF ^ 15104
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aI == 0 {
		goto v
	}
	aJ = aH
	S = 0
	aK = aG
	aL = aI
w:
	aM = S + 1
	T = (aJ + aL) * 9
	aN = base.I32_rotl(T+aK, int32(7)) * 5
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1+S))))
	if aO != 0 {
		aJ = T
		S = aM
		aK = aN
		aL = aO
		goto w
	}
	aP = T
	aQ = aM
	aR = aN
x:
	if h != 0 {
		goto y
	}
z:
	z = aP * 9
	U = base.I32_rotl(aR+z, int32(7)) * 5
	if l2 == 0 {
		Z = z
		aa = U
		goto h
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aS == 0 {
		goto A
	}
	aT = z
	V = 0
	aU = U
	aV = aS
B:
	aW = V + 1
	W = (aT + aV) * 9
	aX = base.I32_rotl(W+aU, int32(7)) * 5
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2+1+V))))
	if aY != 0 {
		aT = W
		V = aW
		aU = aX
		aV = aY
		goto B
	}
	X = W
	aZ = aW
	Y = aX
C:
	if h == 0 {
		Z = X
		aa = Y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aZ
	Z = X
	aa = Y
h:
	A = Z * 9
	ab = base.I32_rotl(aa+A, int32(7)) * 5
	if l3 == 0 {
		ag = A
		q = ab
		goto i
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if a0 == 0 {
		goto D
	}
	a1 = A
	ac = 0
	a2 = ab
	a3 = a0
E:
	a4 = ac + 1
	ad = (a1 + a3) * 9
	a5 = base.I32_rotl(ad+a2, int32(7)) * 5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+1+ac))))
	if a6 != 0 {
		a1 = ad
		ac = a4
		a2 = a5
		a3 = a6
		goto E
	}
	ae = ad
	a7 = a4
	af = a5
F:
	if h == 0 {
		ag = ae
		q = af
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a7
	ag = ae
	q = af
i:
	ah = ag ^ q + base.I32_rotl(q, int32(14))
	ai = ah ^ q + base.I32_rotl(ah, int32(26))
	a8 = ai ^ ah + base.I32_rotl(ai, int32(5))
	B = a8 ^ ai + base.I32_rotl(a8, int32(24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r != 0 {
		goto G
	}
	i = 8
H:
	ar = i * 20
	cg = *(*int32)(unsafe.Add(a, _consts[86]))
	f = m.T0[cg].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if f == 0 {
		goto I
	}
	if ar != 0 {
		goto J
	}
K:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if as == 0 {
		goto L
	}
	bi = 20
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = u + as*bi
	ci = *(*int32)(unsafe.Add(a, uint32(u)))
	if ci == 0 {
		goto M
	}
	bk = u
N:
	bl = bk + 20
	if uint32(bl) < uint32(bj) {
		goto O
	}
	D = u
P:
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	if cj != 0 {
		bk = D
		goto N
	}
	bm = D
Q:
	bn = i - 1
	j = bm
	bo = 0
R:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if bp != 0 {
		goto S
	}
T:
	bs = j + 20
	if uint32(bj) <= uint32(bs) {
		goto U
	}
	bt = bs
V:
	bu = bo + 1
	if bu != as {
		j = bt
		bo = bu
		goto R
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)))
	cp = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[cp].(func(*base.Module, int32))(m, co)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	G = bn
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	bv = G & B
	au = f + bv*20
	cr = *(*int32)(unsafe.Add(a, uint32(au)))
	if cr == 0 {
		b = au
		goto e
	}
	av = 0
	bw = au
X:
	bx = av + (bv + 1)
	if bx&G != 0 {
		goto Y
	}
	v = f
Z:
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if by == 0 {
		b = v
		goto e
	}
	bz = av + 1
	if uint32(bz) <= uint32((bx-by)&G) {
		av = bz
		bw = v
		goto X
	}
	b = v
e:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bA != 0 {
		goto aa
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = cD + 1
	cE = *(*int32)(unsafe.Add(a, _consts[86]))
	g = m.T0[cE].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	if g == 0 {
		goto ab
	}
	if aA != 0 {
		goto ac
	}
ad:
	aB = 0
	if l2 == aB {
		k = aB
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aC = cG + 1
	cH = *(*int32)(unsafe.Add(a, _consts[86]))
	P = m.T0[cH].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	if P == 0 {
		goto ae
	}
	if aC == 0 {
		k = P
		goto j
	}
	base.MemoryCopy(m, P, l2, aC)
	k = P
j:
	if l3 == 0 {
		l = k
		n = aB
		o = g
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aD = cL + 1
	cM = *(*int32)(unsafe.Add(a, _consts[86]))
	Q = m.T0[cM].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	if Q == 0 {
		goto af
	}
	if aD == 0 {
		l = k
		n = Q
		o = g
		goto c
	}
	base.MemoryCopy(m, Q, l3, aD)
	l = k
	n = Q
	o = g
c:
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	if cS == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = x + cT*20
	bX = b
ag:
	bY = bX + 20
	if uint32(bY) < uint32(bW) {
		goto ah
	}
	p = x
ai:
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if cU != 0 {
		bX = p
		goto ag
	}
	if uint32(p) < uint32(b) {
		goto aj
	}
	b0 = p
ak:
	b1 = b0 - b
	if b1 == 0 {
		goto k
	}
	base.MemoryCopy(m, b+20, b, b1)
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = B | -2147483648
	b2 = 1
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cW + b2
	c = b2
a:
	m.G0 = d + 32
	return c
t:
	c = -1
	goto a
u:
	c = -1
	goto a
v:
	aP = aH
	aQ = 0
	aR = aG
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	goto z
A:
	X = z
	aZ = 0
	Y = U
	goto C
D:
	ae = A
	a7 = 0
	af = ab
	goto F
G:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	a9 = d + 12
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = b4 - 1
	bb = aj & B
	ak = ba + bb*20
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bc == C {
		goto al
	}
	al = 0
	bd = bc
	e = ak
am:
	if bd != B|-2147483648 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b5 == 0 {
		goto f
	}
	if l1 != be {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b6 != l2 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b7 == l3 {
		goto g
	}
f:
	b8 = Fn28015(m, be, l1)
	a = m.M
	if b8 != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l2 == 0 {
		goto l
	}
	if am == 0 {
		goto l
	}
	b9 = Fn28015(m, am, l2)
	a = m.M
	if b9 == 0 {
		goto m
	}
d:
	bf = al + (bb + 1)
	if bf&aj != 0 {
		goto an
	}
	s = ba
ao:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if ao == 0 {
		ap = s
		aq = C
		goto n
	}
	bg = al + 1
	if uint32(bg) <= uint32((bf-ao)&aj) {
		al = bg
		bd = ao
		e = s
		goto am
	}
	ap = s
	aq = C
n:
	*(*int32)(unsafe.Add(a, uint32(a9))) = aq
	t = ap
ap:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cb != 0 {
		goto aq
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(cf+1) <= uint32(int32(uint32(r)>>3)*7) {
		b = t
		goto e
	}
	bh = -1
	if r < 0 {
		c = bh
		goto a
	}
	if 107374182 < uint32(r) {
		c = bh
		goto a
	}
	i = r << 1
	goto H
al:
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	t = ak
	goto ap
g:
	ap = e
	aq = 1
	goto n
m:
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l3 == 0 {
		goto o
	}
	if an == 0 {
		goto o
	}
	ca = Fn28015(m, an, l3)
	a = m.M
	if ca != 0 {
		goto d
	}
	goto g
l:
	if l2|am != 0 {
		goto d
	}
	goto m
o:
	if l3|an != 0 {
		goto d
	}
	goto g
an:
	s = e + 20
	goto ao
aq:
	if l6 == 0 {
		c = y
		goto a
	}
	if l5 != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l4
	c = y
	goto a
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m.T0[l5].(func(*base.Module, int32, int32))(m, cc, cd)
	a = m.M
	ce = m.ExcPending
	if ce == 0 {
		goto as
	}
b:
	return 0
I:
	c = -1
	goto a
J:
	base.MemoryFill(m, f, int32(0), ar)
	goto K
L:
	G = i - 1
	goto W
M:
	bm = u
	goto Q
O:
	D = bl
	goto P
S:
	at = f + bp&bn*20
	ck = *(*int32)(unsafe.Add(a, uint32(at)))
	if ck != 0 {
		goto at
	}
	F = at
au:
	cm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = cm
	cX = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(F))) = cY
	goto T
at:
	bq = at
av:
	br = bq + 20
	if uint32(br) < uint32(f+i*bi) {
		goto aw
	}
	E = f
ax:
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if cl != 0 {
		bq = E
		goto av
	}
	F = E
	goto au
aw:
	E = br
	goto ax
U:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = cn
	goto V
Y:
	v = bw + 20
	goto Z
aa:
	bB = -1
	if l1 == 0 {
		aw = bB
		goto p
	}
	H = bA
ay:
	if H == 0 {
		aw = bB
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bC != 0 {
		goto az
	}
aA:
	bE = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if bE != 0 {
		H = bE
		goto ay
	}
	aw = 0
p:
	bF = aw
aB:
	if bF != 0 {
		goto aC
	}
	bG = -1
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = Fn12225(m, ct, l1, bG)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto b
	}
	if bH == 0 {
		c = bG
		goto a
	}
	J = bH
aD:
	ax = 0
	if l2 == ax {
		w = ax
		goto q
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bI = -1
	if l2 == 0 {
		ay = bI
		goto r
	}
	K = cv
aE:
	if K == 0 {
		ay = bI
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if bJ != 0 {
		goto aF
	}
aG:
	bL = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bL != 0 {
		K = bL
		goto aE
	}
	ay = 0
r:
	bM = ay
aH:
	if bM != 0 {
		goto aI
	}
	bN = -1
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bO = Fn12225(m, cx, l2, bN)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto b
	}
	if bO == 0 {
		c = bN
		goto a
	}
	w = bO
q:
	if l3 == 0 {
		l = w
		n = ax
		o = J
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bP = -1
	if l3 == 0 {
		az = bP
		goto s
	}
	N = cz
aJ:
	if N == 0 {
		az = bP
		goto s
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if bQ != 0 {
		goto aK
	}
aL:
	bS = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if bS != 0 {
		N = bS
		goto aJ
	}
	az = 0
s:
	bT = az
aM:
	if bT != 0 {
		goto aN
	}
	bU = -1
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bV = Fn12225(m, cB, l3, bU)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	if bV != 0 {
		l = w
		n = bV
		o = J
		goto c
	}
	c = bU
	goto a
az:
	I = bC
aO:
	if uint32(l1) < uint32(I+20) {
		goto aP
	}
	cs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if !(uint32(cs) < uint32(l1)) {
		bF = 1
		goto aB
	}
aP:
	bD = *(*int32)(unsafe.Add(a, uint32(I)))
	if bD != 0 {
		I = bD
		goto aO
	}
	goto aA
aC:
	J = l1
	goto aD
aF:
	L = bJ
aQ:
	if uint32(l2) < uint32(L+20) {
		goto aR
	}
	cw = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if !(uint32(cw) < uint32(l2)) {
		bM = 1
		goto aH
	}
aR:
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	if bK != 0 {
		L = bK
		goto aQ
	}
	goto aG
aI:
	w = l2
	goto q
aK:
	O = bQ
aS:
	if uint32(l3) < uint32(O+20) {
		goto aT
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if !(uint32(cA) < uint32(l3)) {
		bT = 1
		goto aM
	}
aT:
	bR = *(*int32)(unsafe.Add(a, uint32(O)))
	if bR != 0 {
		O = bR
		goto aS
	}
	goto aL
aN:
	l = w
	n = l3
	o = J
	goto c
ab:
	c = -1
	goto a
ac:
	base.MemoryCopy(m, g, l1, aA)
	goto ad
ae:
	cJ = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[cJ].(func(*base.Module, int32))(m, g)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	c = -1
	goto a
af:
	cO = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[cO].(func(*base.Module, int32))(m, g)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[cQ].(func(*base.Module, int32))(m, k)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	c = -1
	goto a
ah:
	p = bY
	goto ai
aj:
	bZ = p - x
	if bZ != 0 {
		goto aU
	}
aV:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = bW - 20
	cV = *(*int32)(unsafe.Add(a, uint32(R)+16))
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = cV
	cZ = *(*int64)(unsafe.Add(a, uint32(R)+8))
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(aE))) = c0
	b0 = R
	goto ak
aU:
	base.MemoryCopy(m, x+20, x, bZ)
	goto aV
}
func Fn13033(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, aU, b, aa, i, aV, w, ab, x, y, ac, aW, ad, l, ae, af int32
	var aX, aY, ag, ah, aZ, ai, a0, a1, a2, a3, a4, a5, z, aj, a6, c int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, d, bh, j, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, ak, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, al, h, am, A, an, B, C int32
	var ao, bJ, ap, n, D, aq, E, F, ar, bK, as, o, G, at, H, I int32
	var au, bL, av, p, bM, aw, ax, k, bN, J, ay, K, L, az, bO, aA int32
	var q, aB, bP, bQ, f, bR, N, aC, O, P, aD, bS, aE, r, bT, Q int32
	var aF, R, S, aG, bU, aH, s, bV, bW, bX, bY, bZ, b0, b1, e, b2 int32
	var T, aI, U, V, aJ, b3, aK, t, b4, W, aL, X, Y, aM, b5, aN int32
	var u, b6, b7, aO, v, aP, b8, b9, aQ, aR, ca, aS, cb, cc int32
	var g, aT int64
	_, _, _ = aX, bP, b8
	Z = 0
	aU = m.G0
	b = aU - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aa != 0 {
		goto r
	}
s:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	aX = Fn13005(m, b+44, af, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	ag = 8827883
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	Fn13013(m, l0, l2, 3036, 2, ah, ag, 0, 9342479, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ai == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[a0].(func(*base.Module, int32))(m, ai)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
t:
	a2 = Fn13157(m, 22)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn13016(m, l0, i, a2, b+40)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if z == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a6 = *(*int32)(unsafe.Add(a, _consts[86]))
	c = m.T0[a6].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if c == 0 {
		goto u
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = 16
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bd == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bg = *(*int32)(unsafe.Add(a, _consts[86]))
	d = m.T0[bg].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if d != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bj + 1
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, bk, bl, bm, 16, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	bo = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[bo].(func(*base.Module, int32))(m, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
r:
	i = aa
x:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if aV == 0 {
		goto y
	}
z:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ae != 0 {
		i = ae
		goto x
	}
	goto s
y:
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = 8827883
	if w == ab {
		goto A
	}
	if w == 0 {
		goto B
	}
	x = w
	y = ab
C:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ac != aW {
		goto D
	}
	ad = 1
	if ac != 0 {
		x = x + ad
		y = y + ad
		goto C
	}
	l = 1
d:
	if l != 0 {
		goto t
	}
	goto z
A:
	l = 1
	goto d
B:
	l = 0
	goto d
D:
	l = 0
	goto d
a:
	return
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a8 + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, a9, ba, bb, 16, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
p:
	br = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	bs = Fn13035(m, br+44, 5, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs < 0 {
		goto E
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bC = Fn13035(m, bB+20, 10, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC < 0 {
		goto F
	}
G:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if al == 0 {
		goto e
	}
	h = al
H:
	am = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if am == 0 {
		goto I
	}
	G = *(*int32)(unsafe.Add(a, uint32(am)+8))
	at = 9003429
	if G == at {
		goto J
	}
	if G == 0 {
		goto K
	}
	H = G
	I = at
L:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if au != bL {
		goto M
	}
	av = 1
	if au != 0 {
		H = H + av
		I = I + av
		goto L
	}
	p = 1
f:
	if p == 0 {
		goto g
	}
N:
	Fn13020(m, l0, h)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aw != 0 {
		h = aw
		goto H
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ax == 0 {
		goto e
	}
	k = ax
O:
	bN = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if bN == 0 {
		goto P
	}
Q:
	aB = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aB != 0 {
		k = aB
		goto O
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bR == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = 8657701
	if N == aC {
		goto R
	}
	if N == 0 {
		goto S
	}
	O = N
	P = aC
T:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aD != bS {
		goto U
	}
	aE = 1
	if aD != 0 {
		O = O + aE
		P = P + aE
		goto T
	}
	r = 1
h:
	if r == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	aF = 9003429
	if Q == aF {
		goto V
	}
	if Q == 0 {
		goto W
	}
	R = Q
	S = aF
X:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aG != bU {
		goto Y
	}
	aH = 1
	if aG != 0 {
		R = R + aH
		S = S + aH
		goto X
	}
	s = 1
i:
	if s == 0 {
		goto c
	}
	bV = Fn13019(m, l0, f, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bV
	bX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX
c:
	bY = Fn13107(m, l0, l1, b+36, c+56, 16, b+32)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if b0 != 0 {
		goto Z
	}
aa:
	if bY == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e == 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if b2 == 0 {
		v = e
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = 8786724
	if T == aI {
		goto ab
	}
	if T == 0 {
		goto ac
	}
	U = T
	V = aI
ad:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aJ != b3 {
		goto ae
	}
	aK = 1
	if aJ != 0 {
		U = U + aK
		V = V + aK
		goto ad
	}
	t = 1
k:
	if t == 0 {
		v = e
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	W = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	aL = 9003429
	if W == aL {
		goto af
	}
	if W == 0 {
		goto ag
	}
	X = W
	Y = aL
ah:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if aM != b5 {
		goto ai
	}
	aN = 1
	if aM != 0 {
		X = X + aN
		Y = Y + aN
		goto ah
	}
	u = 1
l:
	if u == 0 {
		v = e
		goto j
	}
	b6 = Fn13108(m, l0, l1, e)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b6
	aO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aO == 0 {
		goto b
	}
	v = aO
j:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aP
	b8 = Fn13005(m, b+44, aP, l2)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aQ = 9251275
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	Fn13013(m, l0, v, 3033, 2, aR, aQ, 0, 9341130, b+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aS == 0 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[cb].(func(*base.Module, int32))(m, aS)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
v:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ak = be
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = d
	ak = j
	goto p
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(bq))) = d
	goto q
w:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = aT
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bf
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if bi != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = d
	goto q
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, bv, bw, bx, 16, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[bz].(func(*base.Module, int32))(m, c)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bE + 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, bF, bG, bH, 16, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto G
I:
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = 8827883
	if A == an {
		goto ak
	}
	if A == 0 {
		goto al
	}
	B = A
	C = an
am:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ao != bJ {
		goto an
	}
	ap = 1
	if ao != 0 {
		B = B + ap
		C = C + ap
		goto am
	}
	n = 1
m:
	if n != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aq = 8894451
	if D == aq {
		goto ao
	}
	if D == 0 {
		goto ap
	}
	E = D
	F = aq
aq:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ar != bK {
		goto ar
	}
	as = 1
	if ar != 0 {
		E = E + as
		F = F + as
		goto aq
	}
	o = 1
n:
	if o == 0 {
		goto N
	}
	goto g
ak:
	n = 1
	goto m
al:
	n = 0
	goto m
an:
	n = 0
	goto m
ao:
	o = 1
	goto n
ap:
	o = 0
	goto n
ar:
	o = 0
	goto n
J:
	p = 1
	goto f
K:
	p = 0
	goto f
M:
	p = 0
	goto f
as:
	bP = Fn13015(m, l0, k)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto e
P:
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ay = 8894451
	if J == ay {
		goto at
	}
	if J == 0 {
		goto au
	}
	K = J
	L = ay
av:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if az != bO {
		goto aw
	}
	aA = 1
	if az != 0 {
		K = K + aA
		L = L + aA
		goto av
	}
	q = 1
o:
	if q != 0 {
		goto as
	}
	goto Q
at:
	q = 1
	goto o
au:
	q = 0
	goto o
aw:
	q = 0
	goto o
R:
	r = 1
	goto h
S:
	r = 0
	goto h
U:
	r = 0
	goto h
V:
	s = 1
	goto i
W:
	s = 0
	goto i
Y:
	s = 0
	goto i
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b1 | 16
	goto aa
ab:
	t = 1
	goto k
ac:
	t = 0
	goto k
ae:
	t = 0
	goto k
af:
	u = 1
	goto l
ag:
	u = 0
	goto l
ai:
	u = 0
	goto l
}
func Fn13034(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bo, c, aq, i, bp, z, ar, A, B, as, bq, at, l, au, av, br int32
	var bs, aw, ax, bt, ay, bu, bv, bw, bx, by, bz, C, az, bA, d, bB int32
	var bC, bD, bE, bF, bG, aA, bH, bI, bJ, bK, e, bL, j, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, aB, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, aC, g, aD, D, aE, E, F int32
	var aF, cd, aG, n, G, aH, H, I, aI, ce, aJ, o, J, aK, K, L int32
	var aL, cf, aM, p, cg, aN, aO, k, ch, N, aP, O, P, aQ, ci, aR int32
	var q, aS, cj, ck, f, cl, Q, aT, R, S, aU, cm, aV, r, cn, T int32
	var aW, U, V, aX, co, aY, s, cp, cq, aZ, b, cr, W, a0, X, Y int32
	var a1, cs, a2, t, ct, Z, a3, aa, ab, a4, cu, a5, u, cv, ac, a6 int32
	var ad, ae, a7, cw, a8, v, cx, af, a9, ag, ah, ba, cy, bb, w, cz int32
	var ai, bc, aj, ak, bd, cA, be, x, cB, al, bf, am, an, bg, cC, bh int32
	var y, ao, cD, cE, bi, h, bj, cF, cG, bk, bl, cH, bm, cI, cJ int32
	var ap, bn int64
	_, _, _ = br, cj, cF
	bo = m.G0
	c = bo - 32
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aq != 0 {
		goto y
	}
z:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av
	br = Fn13005(m, c+28, av, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aw = 8827883
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	Fn13013(m, l0, l2, 3036, 2, ax, aw, 0, 9342479, c)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ay == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[bu].(func(*base.Module, int32))(m, ay)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
A:
	bw = Fn13157(m, 22)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn13016(m, l0, i, bw, c+24)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C == 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bA = *(*int32)(unsafe.Add(a, _consts[86]))
	d = m.T0[bA].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if d == 0 {
		goto B
	}
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = ap
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aA
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(d))) = 17
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = az
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bH == aA {
		goto C
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bK = *(*int32)(unsafe.Add(a, _consts[86]))
	e = m.T0[bK].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if e != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bN + 1
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, bO, bP, bQ, 16, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	bS = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[bS].(func(*base.Module, int32))(m, d)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
y:
	i = aq
E:
	bp = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if bp == 0 {
		goto F
	}
G:
	au = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if au != 0 {
		i = au
		goto E
	}
	goto z
F:
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ar = 8827883
	if z == ar {
		goto H
	}
	if z == 0 {
		goto I
	}
	A = z
	B = ar
J:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if as != bq {
		goto K
	}
	at = 1
	if as != 0 {
		A = A + at
		B = B + at
		goto J
	}
	l = 1
d:
	if l != 0 {
		goto A
	}
	goto G
H:
	l = 1
	goto d
I:
	l = 0
	goto d
K:
	l = 0
	goto d
a:
	return
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bC + 1
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, bD, bE, bF, 16, 0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto b
t:
	bV = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	bW = Fn13035(m, bV+44, 5, d)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW < 0 {
		goto L
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b6 = Fn13035(m, b5+20, 10, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 < 0 {
		goto M
	}
N:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aC == 0 {
		goto e
	}
	g = aC
O:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if aD == 0 {
		goto P
	}
	J = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aK = 9003429
	if J == aK {
		goto Q
	}
	if J == 0 {
		goto R
	}
	K = J
	L = aK
S:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aL != cf {
		goto T
	}
	aM = 1
	if aL != 0 {
		K = K + aM
		L = L + aM
		goto S
	}
	p = 1
f:
	if p == 0 {
		goto g
	}
U:
	Fn13020(m, l0, g)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
g:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aN != 0 {
		g = aN
		goto O
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aO == 0 {
		goto e
	}
	k = aO
V:
	ch = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if ch == 0 {
		goto W
	}
X:
	aS = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if aS != 0 {
		k = aS
		goto V
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if f == 0 {
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if cl == 0 {
		b = f
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = 8657701
	if Q == aT {
		goto Y
	}
	if Q == 0 {
		goto Z
	}
	R = Q
	S = aT
aa:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aU != cm {
		goto ab
	}
	aV = 1
	if aU != 0 {
		R = R + aV
		S = S + aV
		goto aa
	}
	r = 1
i:
	if r == 0 {
		b = f
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+36))
	T = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	aW = 9003429
	if T == aW {
		goto ac
	}
	if T == 0 {
		goto ad
	}
	U = T
	V = aW
ae:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aX != co {
		goto af
	}
	aY = 1
	if aX != 0 {
		U = U + aY
		V = V + aY
		goto ae
	}
	s = 1
j:
	if s == 0 {
		b = f
		goto h
	}
	cp = Fn13019(m, l0, f, 1)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = cp
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if aZ == 0 {
		goto b
	}
	b = aZ
h:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cr == 0 {
		h = b
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = 8713214
	if W == a0 {
		goto ag
	}
	if W == 0 {
		goto ah
	}
	X = W
	Y = a0
ai:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if a1 != cs {
		goto aj
	}
	a2 = 1
	if a1 != 0 {
		X = X + a2
		Y = Y + a2
		goto ai
	}
	t = 1
k:
	if t == 0 {
		goto u
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	a3 = 9003429
	if Z == a3 {
		goto ak
	}
	if Z == 0 {
		goto al
	}
	aa = Z
	ab = a3
am:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if a4 != cu {
		goto an
	}
	a5 = 1
	if a4 != 0 {
		aa = aa + a5
		ab = ab + a5
		goto am
	}
	u = 1
l:
	if u == 0 {
		goto u
	}
	ao = 8
v:
	cD = Fn13106(m, l0, l1, b, ao, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cD
	bi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bi == 0 {
		goto b
	}
	h = bi
c:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bj
	cF = Fn13005(m, c+28, bj, l2)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	bk = 9248380
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bl
	Fn13013(m, l0, h, 3033, 2, bl, bk, 0, 9341130, c+16)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bm == 0 {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[cI].(func(*base.Module, int32))(m, bm)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
C:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aB = bI
	goto t
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = e
	aB = j
	goto t
ao:
	bU = *(*int32)(unsafe.Add(a, uint32(j)+32))
	*(*int32)(unsafe.Add(a, uint32(bU))) = e
	goto w
D:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = bn
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if bM != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = e
	goto w
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bY + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, bZ, b0, b1, 16, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[b3].(func(*base.Module, int32))(m, d)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b8 + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, b9, ca, cb, 16, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto N
P:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = 8827883
	if D == aE {
		goto ap
	}
	if D == 0 {
		goto aq
	}
	E = D
	F = aE
ar:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aF != cd {
		goto as
	}
	aG = 1
	if aF != 0 {
		E = E + aG
		F = F + aG
		goto ar
	}
	n = 1
m:
	if n != 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = 8894451
	if G == aH {
		goto at
	}
	if G == 0 {
		goto au
	}
	H = G
	I = aH
av:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aI != ce {
		goto aw
	}
	aJ = 1
	if aI != 0 {
		H = H + aJ
		I = I + aJ
		goto av
	}
	o = 1
n:
	if o == 0 {
		goto U
	}
	goto g
ap:
	n = 1
	goto m
aq:
	n = 0
	goto m
as:
	n = 0
	goto m
at:
	o = 1
	goto n
au:
	o = 0
	goto n
aw:
	o = 0
	goto n
Q:
	p = 1
	goto f
R:
	p = 0
	goto f
T:
	p = 0
	goto f
ax:
	cj = Fn13015(m, l0, k)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto e
W:
	N = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = 8894451
	if N == aP {
		goto ay
	}
	if N == 0 {
		goto az
	}
	O = N
	P = aP
aA:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aQ != ci {
		goto aB
	}
	aR = 1
	if aQ != 0 {
		O = O + aR
		P = P + aR
		goto aA
	}
	q = 1
o:
	if q != 0 {
		goto ax
	}
	goto X
ay:
	q = 1
	goto o
az:
	q = 0
	goto o
aB:
	q = 0
	goto o
Y:
	r = 1
	goto i
Z:
	r = 0
	goto i
ab:
	r = 0
	goto i
ac:
	s = 1
	goto j
ad:
	s = 0
	goto j
af:
	s = 0
	goto j
u:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cv == 0 {
		h = b
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a6 = 8874268
	if ac == a6 {
		goto aC
	}
	if ac == 0 {
		goto aD
	}
	ad = ac
	ae = a6
aE:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a7 != cw {
		goto aF
	}
	a8 = 1
	if a7 != 0 {
		ad = ad + a8
		ae = ae + a8
		goto aE
	}
	v = 1
p:
	if v == 0 {
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	af = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	a9 = 9003429
	if af == a9 {
		goto aG
	}
	if af == 0 {
		goto aH
	}
	ag = af
	ah = a9
aI:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ba != cy {
		goto aJ
	}
	bb = 1
	if ba != 0 {
		ag = ag + bb
		ah = ah + bb
		goto aI
	}
	w = 1
q:
	if w == 0 {
		goto x
	}
	ao = 7
	goto v
ag:
	t = 1
	goto k
ah:
	t = 0
	goto k
aj:
	t = 0
	goto k
ak:
	u = 1
	goto l
al:
	u = 0
	goto l
an:
	u = 0
	goto l
x:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cz == 0 {
		h = b
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = 8870661
	if ai == bc {
		goto aK
	}
	if ai == 0 {
		goto aL
	}
	aj = ai
	ak = bc
aM:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bd != cA {
		goto aN
	}
	be = 1
	if bd != 0 {
		aj = aj + be
		ak = ak + be
		goto aM
	}
	x = 1
r:
	if x == 0 {
		h = b
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	bf = 9003429
	if al == bf {
		goto aO
	}
	if al == 0 {
		goto aP
	}
	am = al
	an = bf
aQ:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bg != cC {
		goto aR
	}
	bh = 1
	if bg != 0 {
		am = am + bh
		an = an + bh
		goto aQ
	}
	y = 1
s:
	if y == 0 {
		h = b
		goto c
	}
	ao = 6
	goto v
aC:
	v = 1
	goto p
aD:
	v = 0
	goto p
aF:
	v = 0
	goto p
aG:
	w = 1
	goto q
aH:
	w = 0
	goto q
aJ:
	w = 0
	goto q
aK:
	x = 1
	goto r
aL:
	x = 0
	goto r
aN:
	x = 0
	goto r
aO:
	y = 1
	goto s
aP:
	y = 0
	goto s
aR:
	y = 0
	goto s
}
func Fn13285(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, ai, c, aj, n, ak, E, F, G, al, H, I, d, J, am, an int32
	var ao, e, ap, o, aq, ar, as, y, at, K, L, z, au, av, p, aw int32
	var q, ax, ay, az, aA, N, aB, b, aC, r, aD, aE, aF, A, aG, s int32
	var aH, aI, aJ, O, P, Q, B, R, j, aK, f, aL, S, aM, T, aN int32
	var aO, U, aP, aQ, aR, aS, aT, g, V, aU, W, aV, aW, aX, aY, aZ int32
	var a0, X, Y, a1, t, a2, a3, Z, k, h, aa, a4, a5, a6, ab, a7 int32
	var u, a8, ac, a9, ba, bb, ad, bc, C, bd, be, bf, bg, bh, bi, D int32
	var bj, bk, bl, bm, ae, l, i, af, bn, bo, ag, bp, v, ah, bq, br int32
	var bs, w, bt int32
	x = 0
	ai = m.G0
	c = ai - 48
	m.G0 = c
	if l0 == x {
		goto b
	}
	if l1 != 1 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= 0 {
		goto l
	}
	E = 1
	F = n - E
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != E {
		goto m
	}
	H = x
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	I = G + F<<2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if d == J {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	switch an - 1 {
	case 0, 8:
		goto p
	default:
	}
	C = Fn13238(m, d)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if C == 0 {
		goto q
	}
r:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, bf, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	D = Fn13286(m, bi, C)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if D == 0 {
		goto s
	}
t:
	bl = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[bl].(func(*base.Module, int32))(m, C)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ae == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(ae)+200))
	if l == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	af = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	bn = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bo - af
	w = i
e:
	Fn13234(m, l0, w)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8503873
	Fn13230(m, l0, 12, 9315432, c+32)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		goto b
	}
a:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8592135
	Fn13230(m, l0, 23, 9315432, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
m:
	al = *(*int32)(unsafe.Add(a, uint32(G+n<<2-8)))
	H = al
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8885386
	Fn13230(m, l0, 10, 9315432, c+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
p:
	ao = *(*int32)(unsafe.Add(a, _consts[86]))
	e = m.T0[ao].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if e != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+132))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+128))
	Fn12269(m, aq, 0, ar, 12, o+136)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == 0 {
		t = e
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at <= 0 {
		t = e
		goto h
	}
	K = y
	L = e
	z = x
v:
	au = *(*int32)(unsafe.Add(a, uint32(K)+8))
	av = *(*int32)(unsafe.Add(a, uint32(au+z<<2)))
	p = Fn12523(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	ax = *(*int32)(unsafe.Add(a, uint32(q)+132))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+128))
	Fn12269(m, ax, 0, ay, 12, q+136)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = aA
x:
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	b = Fn13286(m, aB, p)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)+132))
	aE = *(*int32)(unsafe.Add(a, uint32(r)+128))
	Fn12269(m, aD, 0, aE, 12, r+136)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
i:
	A = Fn13243(m, L, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if A != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)+132))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+128))
	Fn12269(m, aH, 0, aI, 12, s+136)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
	if b != 0 {
		goto y
	}
z:
	if p != 0 {
		goto A
	}
B:
	X = z + 1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if X < a1 {
		K = Y
		L = A
		z = X
		goto v
	}
	t = A
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, a2, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(Z)+200))
	if k == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = a5 - aa
	Fn13234(m, l0, h)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto g
w:
	N = q
	goto x
y:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != 0 {
		goto C
	}
D:
	aX = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[aX].(func(*base.Module, int32))(m, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto z
C:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < P {
		goto E
	}
	W = O
F:
	aV = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[aV].(func(*base.Module, int32))(m, W)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto D
E:
	Q = 0
	B = Q
	R = Q
	j = P
G:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(aK+B)))
	if f == 0 {
		g = j
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aL != 18 {
		g = j
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S == 0 {
		g = j
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aM == 18 {
		g = j
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if T != 0 {
		goto H
	}
I:
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if U != 0 {
		goto J
	}
K:
	aR = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[aR].(func(*base.Module, int32))(m, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	g = aT
c:
	V = R + 1
	if V < g {
		B = B + 4
		R = V
		j = g
		goto G
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = aU
	goto F
H:
	aN = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[aN].(func(*base.Module, int32))(m, T)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto I
J:
	aP = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[aP].(func(*base.Module, int32))(m, U)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto K
A:
	aZ = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[aZ].(func(*base.Module, int32))(m, p)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto B
f:
	ab = Fn13245(m, t)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if ab == 0 {
		goto L
	}
	ad = ab
M:
	Fn13234(m, l0, ad)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto N
	}
	ac = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+132))
	ba = *(*int32)(unsafe.Add(a, uint32(u)+128))
	Fn12269(m, a9, ac, ba, 12, u+136)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ad = ac
	goto M
N:
	Fn13234(m, l0, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
q:
	Fn13228(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto r
s:
	Fn13228(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto t
d:
	ag = Fn13245(m, D)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if ag != 0 {
		w = ag
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto O
	}
	ah = 0
	bq = *(*int32)(unsafe.Add(a, uint32(v)+132))
	br = *(*int32)(unsafe.Add(a, uint32(v)+128))
	Fn12269(m, bq, ah, br, 12, v+136)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	w = ah
	goto e
O:
	w = 0
	goto e
}
func Fn13368(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, aF, aG, h, aH, D, i, j, E, k, aI, F, l, G, H, I int32
	var aJ, J, aK, aL, K, L, aM, N, n, O, o, aN, P, p, q, Q int32
	var R, aO, S, aP, aQ, T, U, V, e, b, aR, r, s, W, X, Y int32
	var aS, Z, aT, aU, aa, ab, ac, ad, ae, t, f, af, u, ag, ah, v int32
	var ai, w, aj, x, ak, al, aV, am, aW, aX, an, ao, ap, y, c, aY int32
	var z, A, aq, ar, as, aZ, at, a0, a1, au, av, a2, a3, d, aw, ax int32
	var a4, g, B, a5, ay, az, aA, aB, a6, aC, a7, a8, aD, aE, a9 int32
	C = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if aF == C {
		goto b
	}
	h = C
c:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90])))
	D = aH + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if j == 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[93]))))
	n = N << 2
	O = l1 + n
	o = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1030)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1028)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	q = int32(int64(aN) | int64(P<<(uint(p)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(q)
	if 16-o < p {
		goto e
	}
	e = q
	b = o + p
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = b
	if 236 <= uint32((N-28)&255) {
		goto g
	}
	f = b
	af = e
h:
	u = j - 1
	if uint32(j) < 257 {
		goto i
	}
	ag = int32(uint32(u)>>7) + 23309264
j:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	v = ah << 2
	ai = l2 + v
	w = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+2)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	x = int32(int64(af) | int64(aj<<(uint(f)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(x)
	if 16-w < f {
		goto k
	}
	y = x
	c = f + w
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = c
	if uint32(ah) < 4 {
		aw = c
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	z = u - aY
	A = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	if 16-A < c {
		goto n
	}
	a3 = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(a3)
	d = c + A
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = d
	aw = d
m:
	ax = h + 3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if uint32(ax) < uint32(a4) {
		h = ax
		goto c
	}
	g = aw
o:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1026)))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1024)))
	az = int32(int64(a5) | int64(ay<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(az)
	if 16-B < g {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = g + B
	return
b:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	g = aG
	goto o
d:
	E = l1 + i<<2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	G = int32(int64(aI) | int64(F<<(uint(l)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(G)
	if !(16-k < l) {
		d = k + l
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H + I
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(H+aJ))) = uint8(G)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J + I
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(J+aK))) = uint8(aL)
	K = 16
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	aM = int32(uint32(F) >> (uint(K-L) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(aM)
	d = k + L - K
	goto a
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q + R
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(Q+aO))) = uint8(q)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S + R
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(S+aP))) = uint8(aQ)
	T = 16
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	V = int32(uint32(P) >> (uint(T-U) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(V)
	e = V
	b = o + U - T
	goto f
g:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[94])))
	r = i - aR
	s = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	if 16-s < b {
		goto q
	}
	ad = int32(int64(e) | int64(r<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(ad)
	ae = ad
	t = b + s
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = t
	f = t
	af = ae
	goto h
q:
	W = int32(int64(e) | int64(r<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X + Y
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(X+aS))) = uint8(W)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z + Y
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(Z+aT))) = uint8(aU)
	aa = 16
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	ac = int32(uint32(r&65535) >> (uint(aa-ab) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(ac)
	ae = ac
	t = ab + s - aa
	goto r
i:
	ag = 23309008 + u
	goto j
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak + al
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ak+aV))) = uint8(x)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am + al
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(am+aW))) = uint8(aX)
	an = 16
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	ap = int32(uint32(aj) >> (uint(an-ao) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(ap)
	y = ap
	c = ao + w - an
	goto l
n:
	aq = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar + as
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ar+aZ))) = uint8(aq)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at + as
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(at+a0))) = uint8(a1)
	au = 16
	av = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	a2 = int32(uint32(z&65535) >> (uint(au-av) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(a2)
	d = av + A - au
	goto a
p:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aA + aB
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aA+a6))) = uint8(az)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC + aB
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(aC+a7))) = uint8(a8)
	aD = 16
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	a9 = int32(uint32(ay) >> (uint(aD-aE) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = aE + B - aD
	return
}
func Fn14649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, T, b, U, k, V, g, W, X, v, Y, w, l, Z, aa, ab int32
	var x, ac, h, n, ad, ae, af, o, ag, ah, y, ai, p, aj, ak, al int32
	var z, am, an, ao, ap, aq, j, A, q, ar, as, at, B, au, av, aw int32
	var ax, C, D, r, ay, az, E, aA, aB, F, aC, aD, aE, s, aF, G int32
	var aG, aH, aI, aJ, H, aK, aL, aM, aN, t, aO, aP, aQ, u, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, I, e, a1, a2, a3, J, a4, a5 int32
	var a6, a7, a8, a9, K, ba, L, i, bb, N, O, bc, bd, be, bf, P int32
	var bg, bh, bi, Q, bj, R, c, d, bk, bl, bm, bn, bo int32
	var S, bp, bq int64
	f = 0
	T = m.G0
	b = T - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	if l5 == f {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l5)))
	k = U
g:
	V = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	g = *(*int32)(unsafe.Add(a, uint32(V)+64))
	if g == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if w == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(w)+108))
	if D != 0 {
		goto j
	}
k:
	if k == 0 {
		goto l
	}
	G = 1172
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH != G {
		goto m
	}
	H = G
n:
	aK = Fn16156(m, b+32, aG, H)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if aQ&4 != 0 {
		goto p
	}
	u = -1
q:
	if l1 == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aS = Fn16134(m, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn14240(m, l1, aS, u, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto e
	}
	c = 0
	d = 0
b:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn15910(m, bk, d, 8981171, 287)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn15910(m, c, bm, 8981171, 288)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+216))
	m.G0 = b + 224
	return bo
f:
	k = 0
	goto g
h:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8981171, 176, 8415970)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 13, 217, v, v)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		c = 0
		d = f
		goto b
	}
a:
	return 0
c:
	R = 0
	c = R
	d = R
	goto b
d:
	I = 0
	e = Fn14188(m, l4, b+220, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if e <= 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	a6 = Fn15550(m, l5, 0, b+212, a5, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = L
	i = Fn15905(m, L, 8981171, 268)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if i != 0 {
		goto t
	}
	O = 0
u:
	if O == 0 {
		goto v
	}
	bc = Fn15550(m, l5, i, b+216, N, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn14152(m, l3, i, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Q = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = Q | bj&-16 | 8
	c = Q
	d = e
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	if l != 0 {
		goto x
	}
y:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8981171, 188, 8415970)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 13, 217, x, x)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
z:
	h = b + 160
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 128
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(h))) = 8894237
	n = b + 12
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	S = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(n))) = S
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ad
	bp = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = bq
	ae = Fn15719(m, l, b+160)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae <= 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if o == 0 {
		goto A
	}
	if l1 != 0 {
		goto B
	}
C:
	if l2 == 0 {
		goto d
	}
	aq = m.G0
	j = aq - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b + 32
	A = 0
	q = Fn14237(m, A, j+12, o)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if q == 0 {
		goto D
	}
	av = Fn14245(m, l2, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14239(m, q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = av
E:
	m.G0 = j + 16
	if C != 0 {
		goto d
	}
	goto c
x:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if Z&49648 != 0 {
		goto z
	}
	goto y
A:
	Fn15026(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn15027(m, 8981171, 200, 8415970)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 13, 198, y, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	p = Fn14237(m, 0, b+12, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if p == 0 {
		goto F
	}
	an = Fn14245(m, l1, p)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14239(m, p)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if an == 0 {
		goto c
	}
	goto C
F:
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8981171, 153, 9061855)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 13, 110, z, z)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
D:
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8981171, 153, 9061855)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 13, 110, B, B)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	C = A
	goto E
j:
	r = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l5, l0, l4, l1, l2, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if r == 1 {
		goto G
	}
	E = 0
	if r <= E {
		goto H
	}
	if r != 2 {
		goto d
	}
	goto k
G:
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = az
	goto c
H:
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8981171, 222, 8415970)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 13, 524294, F, F)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = 0
	d = E
	goto b
l:
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8981171, 231, 8415970)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 13, 217, s, s)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = 0
	d = s
	goto b
m:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	H = aJ
	goto n
o:
	Fn15026(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15027(m, 8981171, 242, 8415970)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 13, 198, t, t)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = 0
	d = t
	goto b
p:
	u = 5
	goto q
e:
	if l2 == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aX = Fn16134(m, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn14240(m, l2, aX, u, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto d
	}
	c = 0
	d = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	Fn15026(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15027(m, 8981171, 258, 8415970)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 13, 786691, J, J)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = I
	d = 0
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	Fn15026(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15027(m, 8981171, 264, 8415970)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 13, 524294, K, K)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = I
	d = e
	goto b
t:
	O = N
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	c = i
	d = e
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	Fn15026(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn15027(m, 8981171, 276, 8415970)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	P = 0
	Fn15028(m, 13, 524294, P, P)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c = i
	d = e
	goto b
}
func Fn14741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, d4, b, d, O, d5, d6, bv, d7, h, P, Q, d8, d9, t, u int32
	var k, aC, bw, aD, bx, A, B, by, bz, aE, bA, bB, aF, bC, bD, bE int32
	var bF, bG, R, ea, bH, aG, bI, aH, bJ, aI, bK, bL, bM, bN, bO, S int32
	var bP, eb, T, bQ, bR, aJ, aK, U, bS, bT, ec, V, bU, bV, ed, W int32
	var bW, bX, bY, bZ, C, b0, ee, X, b1, aL, aM, Y, b2, b3, ef, Z int32
	var b4, b5, eg, aa, b6, b7, b8, n, b9, eh, ei, ej, aN, ek, i, ca int32
	var ab, ac, el, em, v, w, l, aO, cb, aP, cc, D, E, cd, ce, aQ int32
	var cf, cg, aR, ch, ci, cj, ck, cl, ad, en, cm, aS, cn, aT, co, aU int32
	var cp, cq, cr, cs, ct, ae, cu, eo, af, cv, cw, aV, aW, ag, cx, cy int32
	var ep, ah, cz, cA, eq, ai, cB, cC, cD, cE, F, cF, er, aj, cG, aX int32
	var aY, ak, cH, cI, es, al, cJ, cK, et, am, cL, cM, cN, o, aZ, cO int32
	var eu, ev, ew, ex, e, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, eM, eN, eO, c, a0, cP, cQ, an, cR, ao, ap, eP, cS int32
	var eQ, eR, eS, a1, cT, cU, a2, a3, cV, eT, cW, cX, cY, cZ, c0, c1 int32
	var j, eU, g, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, eV, x, y, z, dh, G, a4, a5, a6, a7, a8, a9, H, I int32
	var di, aq, ba, dj, dk, J, ar, as, at, au, bb, bc, dl, p, q, r int32
	var dm, bd, dn, do, dp, dq, av, dr, be, ds, bf, dt, bg, du, bh, dv int32
	var bi, dw, K, bj, bk, bl, bm, s, dx, dy, dz, dA, dB, dC, bn, dD int32
	var aw, ax, ay, bo, dE, dF, dG, dH, bp, dI, dJ, dK, dL, dM, bq, dN int32
	var br, f, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, dO, fd, az, bs, fe, dP, bt, L, bu int32
	var dQ, ff, fg, dR, fh, fi, aA, dS, fj, fk, dT, fl, fm, dU, dV, dW int64
	var fn, fo, dX, dY, dZ, fp, fq, d0, fr, fs, aB, d1, ft, fu, d2, fv int64
	var fw, d3 int64
	_ = d6
	N = 0
	d4 = m.G0
	b = d4 - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(d5 != N) == 0 {
		goto k
	}
l:
	eh = Fn14451(m, l0, l1, 23369728, l3)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto d
	}
	L = eh
c:
	m.G0 = b + 80
	return L
m:
	ej = 23369728
	aN = 0
	ek = m.G0
	i = ek - 16
	if l1 != 0 {
		goto n
	}
	ca = aN
o:
	if ca == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, _consts[98]))
	el = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if el&4 == 0 {
		goto q
	}
r:
	v = *(*int32)(unsafe.Add(a, _consts[100]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v < w {
		goto s
	}
	l = w
t:
	if l <= 0 {
		ae = aN
		goto u
	}
	aO = ac
	cb = aN
	aP = ab
	cc = l
v:
	D = *(*int32)(unsafe.Add(a, uint32(aO)))
	E = *(*int32)(unsafe.Add(a, uint32(aP)))
	cd = D ^ E
	ce = 31
	aQ = (D - E ^ E | cd ^ D) >> (uint(ce) % 32)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aQ
	cf = -1
	cg = aQ ^ cf
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cg
	aR = (E ^ (D ^ (E - D) | cd)) >> (uint(ce) % 32)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aR
	ch = aR ^ cf
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ch
	ci = 1
	cj = ch&(aQ|cb&cg) | aR&ci
	ck = 4
	cl = cc - ci
	if cl != 0 {
		aO = aO + ck
		cb = cj
		aP = aP + ck
		cc = cl
		goto v
	}
	ae = cj
u:
	if v <= w {
		F = ae
		goto e
	}
	cu = v - l
	if cu&1 != 0 {
		goto w
	}
	aV = ae
	aW = l
x:
	if cu == 1 {
		F = aV
		goto e
	}
	ag = ac + aW<<2
	cx = v - aW
	cy = aV
y:
	ep = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ep != 0 {
		goto z
	}
	ah = -1
A:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ah
	cz = -1
	cA = ah ^ cz
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cA
	eq = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if eq != 0 {
		goto B
	}
	ai = cz
C:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ai
	cB = ai ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cB
	cC = 1
	cD = cB&cC | ai&(cA&cC|cy&ah)
	cE = cx - 2
	if cE != 0 {
		ag = ag + 8
		cx = cE
		cy = cD
		goto y
	}
	F = cD
e:
	if w <= v {
		o = F
		goto a
	}
	cF = w - l
	if cF&1 != 0 {
		goto D
	}
	aX = F
	aY = l
E:
	if cF == 1 {
		o = aX
		goto a
	}
	ak = ab + aY<<2
	cH = w - aY
	cI = aX
F:
	es = *(*int32)(unsafe.Add(a, uint32(ak)))
	if es != 0 {
		goto G
	}
	al = -1
H:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = al
	cJ = -1
	cK = al ^ cJ
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cK
	et = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if et != 0 {
		goto I
	}
	am = cJ
J:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = am
	cL = am ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cL
	cM = cL | am&(cK|cI&al)
	cN = cH - 2
	if cN != 0 {
		ak = ak + 8
		cH = cN
		cI = cM
		goto F
	}
	o = cM
a:
	aZ = o
K:
	if aZ == 0 {
		goto L
	}
	if 0 < aZ {
		goto M
	}
	if l0 != l1 {
		goto N
	}
	c = d
O:
	if 17 <= O {
		goto P
	}
	cY = N
Q:
	cZ = cY << 2
	c0 = 68 - cZ
	if c0 == 0 {
		goto f
	}
	base.MemoryFill(m, cZ+b, int32(0), c0)
f:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = 23
	eU = *(*int32)(unsafe.Add(a, uint32(b)))
	g = 9
	*(*int32)(unsafe.Add(a, uint32(b))) = c1<<(uint(j)%32) | int32(uint32(eU)>>(uint(g)%32))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2<<(uint(j)%32) | int32(uint32(c3)>>(uint(g)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3<<(uint(j)%32) | int32(uint32(c1)>>(uint(g)%32))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c4<<(uint(j)%32) | int32(uint32(c2)>>(uint(g)%32))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c5<<(uint(j)%32) | int32(uint32(c4)>>(uint(g)%32))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c6<<(uint(j)%32) | int32(uint32(c5)>>(uint(g)%32))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c7<<(uint(j)%32) | int32(uint32(c6)>>(uint(g)%32))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c8<<(uint(j)%32) | int32(uint32(c7)>>(uint(g)%32))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c9<<(uint(j)%32) | int32(uint32(c8)>>(uint(g)%32))
	da = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = da<<(uint(j)%32) | int32(uint32(c9)>>(uint(g)%32))
	db = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = db<<(uint(j)%32) | int32(uint32(da)>>(uint(g)%32))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc<<(uint(j)%32) | int32(uint32(db)>>(uint(g)%32))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dd<<(uint(j)%32) | int32(uint32(dc)>>(uint(g)%32))
	de = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = de<<(uint(j)%32) | int32(uint32(dd)>>(uint(g)%32))
	df = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = df<<(uint(j)%32) | int32(uint32(de)>>(uint(g)%32))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = int32(uint32(dg) >> (uint(g) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dg<<(uint(j)%32) | int32(uint32(df)>>(uint(g)%32))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eV & 511
	x = c
	y = c
	z = b
	dh = 17
	dQ = 0
R:
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	dR = ff + (dQ + fg)
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(dR)
	G = 4
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(z+G))))
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(y+G))))
	aA = 32
	dS = fh + fi + int64(uint64(dR)>>(uint(aA)%64))
	*(*uint32)(unsafe.Add(a, uint32(x+G))) = uint32(dS)
	a4 = 8
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(z+a4))))
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(y+a4))))
	dT = fj + fk + int64(uint64(dS)>>(uint(aA)%64))
	*(*uint32)(unsafe.Add(a, uint32(x+a4))) = uint32(dT)
	a5 = 12
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(z+a5))))
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(y+a5))))
	dU = fl + fm + int64(uint64(dT)>>(uint(aA)%64))
	*(*uint32)(unsafe.Add(a, uint32(x+a5))) = uint32(dU)
	dV = int64(uint64(dU) >> (uint(aA) % 64))
	a6 = 16
	a7 = x + a6
	a8 = z + a6
	a9 = y + a6
	H = dh - G
	if uint32(G) <= uint32(H) {
		x = a7
		y = a9
		z = a8
		dh = H
		dQ = dV
		goto R
	}
	if H == 0 {
		goto g
	}
	dW = dV
	I = 0
	di = H
S:
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(a8+I))))
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(a9+I))))
	dX = fn + (dW + fo)
	*(*uint32)(unsafe.Add(a, uint32(a7+I))) = uint32(dX)
	dY = int64(uint64(dX) >> 32)
	aq = I + 4
	ba = di - 1
	if ba != 0 {
		dW = dY
		I = aq
		di = ba
		goto S
	}
	if uint32(H) < 4 {
		goto g
	}
	dj = 0
	dk = dj
	dZ = dY
	J = dj
T:
	ar = J + (a7 + aq)
	as = J + (a8 + aq)
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(as))))
	at = J + (a9 + aq)
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(at))))
	d0 = fp + (dZ + fq)
	*(*uint32)(unsafe.Add(a, uint32(ar))) = uint32(d0)
	au = 4
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(as+au))))
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(at+au))))
	aB = 32
	d1 = fr + (fs + int64(uint64(d0)>>(uint(aB)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ar+au))) = uint32(d1)
	bb = 8
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(as+bb))))
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(at+bb))))
	d2 = ft + (fu + int64(uint64(d1)>>(uint(aB)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ar+bb))) = uint32(d2)
	bc = 12
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(as+bc))))
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(at+bc))))
	d3 = fv + (fw + int64(uint64(d2)>>(uint(aB)%64)))
	*(*uint32)(unsafe.Add(a, uint32(ar+bc))) = uint32(d3)
	dl = dk + au
	if ba != dl {
		dk = dl
		dZ = int64(uint64(d3) >> (uint(aB) % 64))
		J = J + 16
		goto T
	}
g:
	p = b
	q = c
	r = 23370832
	dm = 17
	bd = 0
U:
	dn = *(*int32)(unsafe.Add(a, uint32(q)))
	do = dn - bd
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(p))) = do - dp
	if uint32(dn) < uint32(bd) {
		goto V
	}
	dq = 0
W:
	av = 4
	dr = *(*int32)(unsafe.Add(a, uint32(q+av)))
	be = dq - base.B2i32(uint32(do) < uint32(dp)) + dr
	ds = *(*int32)(unsafe.Add(a, uint32(r+av)))
	*(*int32)(unsafe.Add(a, uint32(p+4))) = be - ds
	bf = 8
	dt = *(*int32)(unsafe.Add(a, uint32(q+bf)))
	bg = dt - base.B2i32(uint32(be) < uint32(ds)) - base.B2i32(uint32(dr) < uint32(be))
	du = *(*int32)(unsafe.Add(a, uint32(r+bf)))
	*(*int32)(unsafe.Add(a, uint32(p+bf))) = bg - du
	bh = 12
	dv = *(*int32)(unsafe.Add(a, uint32(q+bh)))
	bi = dv - base.B2i32(uint32(bg) < uint32(du)) - base.B2i32(uint32(dt) < uint32(bg))
	dw = *(*int32)(unsafe.Add(a, uint32(r+bh)))
	*(*int32)(unsafe.Add(a, uint32(p+bh))) = bi - dw
	K = base.B2i32(uint32(bi) < uint32(dw)) + base.B2i32(uint32(dv) < uint32(bi))
	bj = 16
	bk = p + bj
	bl = r + bj
	bm = q + bj
	s = dm - av
	if uint32(av) <= uint32(s) {
		p = bk
		q = bm
		r = bl
		dm = s
		bd = K
		goto U
	}
	if s == 0 {
		br = K
		goto h
	}
	if s&1 != 0 {
		goto X
	}
	dA = bk
	dB = bm
	dC = bl
	bn = K
	dD = s
Y:
	if s == 1 {
		br = bn
		goto h
	}
	aw = dA
	ax = dB
	ay = dC
	bo = bn
	dE = dD
Z:
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	dG = dF - bo
	dH = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dG - dH
	bp = 4
	dI = *(*int32)(unsafe.Add(a, uint32(ax+bp)))
	dJ = base.B2i32(uint32(dG) < uint32(dH)) + base.B2i32(uint32(dF) < uint32(bo))
	dK = dI - dJ
	dL = *(*int32)(unsafe.Add(a, uint32(ay+bp)))
	*(*int32)(unsafe.Add(a, uint32(aw+bp))) = dK - dL
	dM = base.B2i32(uint32(dK) < uint32(dL)) + base.B2i32(uint32(dI) < uint32(dJ))
	bq = 8
	dN = dE - 2
	if dN != 0 {
		aw = aw + bq
		ax = ax + bq
		ay = ay + bq
		bo = dM
		dE = dN
		goto Z
	}
	br = dM
h:
	if br != 0 {
		goto aa
	}
	f = b
ab:
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(f)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fc
	dO = 17
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dO
	fd = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = dO
	bs = fd + 68 - 4
ac:
	fe = *(*int32)(unsafe.Add(a, uint32(bs)))
	if fe != 0 {
		bt = az
		goto ad
	}
	dP = 1
	if dP < az {
		az = az - dP
		bs = bs - 4
		goto ac
	}
	bt = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bt
	if bt == 0 {
		goto ae
	}
i:
	L = 1
	goto c
k:
	d6 = 23370656
	bv = 0
	d7 = m.G0
	h = d7 - 16
	if l1 == 0 {
		goto af
	}
	P = *(*int32)(unsafe.Add(a, _consts[101]))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if d8&4 == 0 {
		goto ag
	}
ah:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, _consts[102]))
	if t < u {
		goto ai
	}
	k = u
aj:
	if k <= 0 {
		S = bv
		goto ak
	}
	aC = Q
	bw = bv
	aD = P
	bx = k
al:
	A = *(*int32)(unsafe.Add(a, uint32(aC)))
	B = *(*int32)(unsafe.Add(a, uint32(aD)))
	by = A ^ B
	bz = 31
	aE = (A - B ^ B | by ^ A) >> (uint(bz) % 32)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aE
	bA = -1
	bB = aE ^ bA
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bB
	aF = (B ^ (A ^ (B - A) | by)) >> (uint(bz) % 32)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aF
	bC = aF ^ bA
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bC
	bD = 1
	bE = bC&(aE|bw&bB) | aF&bD
	bF = 4
	bG = bx - bD
	if bG != 0 {
		aC = aC + bF
		bw = bE
		aD = aD + bF
		bx = bG
		goto al
	}
	S = bE
ak:
	if t <= u {
		C = S
		goto j
	}
	bP = t - k
	if bP&1 != 0 {
		goto am
	}
	aJ = S
	aK = k
an:
	if bP == 1 {
		C = aJ
		goto j
	}
	U = Q + aK<<2
	bS = t - aK
	bT = aJ
ao:
	ec = *(*int32)(unsafe.Add(a, uint32(U)))
	if ec != 0 {
		goto ap
	}
	V = -1
aq:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	bU = -1
	bV = V ^ bU
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bV
	ed = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if ed != 0 {
		goto ar
	}
	W = bU
as:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	bW = W ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bW
	bX = 1
	bY = bW&bX | W&(bV&bX|bT&V)
	bZ = bS - 2
	if bZ != 0 {
		U = U + 8
		bS = bZ
		bT = bY
		goto ao
	}
	C = bY
j:
	if u <= t {
		n = C
		goto b
	}
	b0 = u - k
	if b0&1 != 0 {
		goto at
	}
	aL = C
	aM = k
au:
	if b0 == 1 {
		n = aL
		goto b
	}
	Y = P + aM<<2
	b2 = u - aM
	b3 = aL
av:
	ef = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ef != 0 {
		goto aw
	}
	Z = -1
ax:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	b4 = -1
	b5 = Z ^ b4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b5
	eg = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if eg != 0 {
		goto ay
	}
	aa = b4
az:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	b6 = aa ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b6
	b7 = b6 | aa&(b5|b3&Z)
	b8 = b2 - 2
	if b8 != 0 {
		Y = Y + 8
		b2 = b8
		b3 = b7
		goto av
	}
	n = b7
b:
	b9 = n
aA:
	if b9 < 0 {
		goto m
	}
	goto l
af:
	b9 = 0 - base.B2i32(l1 == 0)
	goto aA
aB:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ea = *(*int32)(unsafe.Add(a, _consts[102]))
	bH = R - ea
	if bH != 0 {
		n = bH
		goto b
	}
	aG = 0
	if R <= aG {
		n = aG
		goto b
	}
	bI = R<<2 - 4
	aH = bI + P
	bJ = R + 1
	aI = Q + bI
aC:
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	bL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bK == bL {
		goto aD
	}
	if uint32(bL) < uint32(bK) {
		goto aE
	}
	bO = -1
aF:
	n = bO
	goto b
ag:
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if d9&4 == 0 {
		goto aB
	}
	goto ah
ai:
	k = t
	goto aj
aD:
	bM = 4
	bN = bJ - 1
	if 2 <= bN {
		aH = aH - bM
		bJ = bN
		aI = aI - bM
		goto aC
	}
	n = aG
	goto b
aE:
	bO = 1
	goto aF
am:
	eb = *(*int32)(unsafe.Add(a, uint32(Q+k<<2)))
	if eb != 0 {
		goto aG
	}
	T = -1
aH:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	bQ = T ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bQ
	bR = 1
	aJ = bQ&bR | T&S
	aK = k + bR
	goto an
aG:
	T = 0
	goto aH
ap:
	V = 0
	goto aq
ar:
	W = 0
	goto as
at:
	ee = *(*int32)(unsafe.Add(a, uint32(P+k<<2)))
	if ee != 0 {
		goto aI
	}
	X = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	b1 = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b1
	aL = b1 | X&C
	aM = k + 1
	goto au
aI:
	X = 0
	goto aJ
aw:
	Z = 0
	goto ax
ay:
	aa = 0
	goto az
d:
	return 0
n:
	ca = ej
	goto o
p:
	aZ = base.B2i32(l1 == 0) - 0
	goto K
aK:
	ad = *(*int32)(unsafe.Add(a, _consts[100]))
	en = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = ad - en
	if cm != 0 {
		o = cm
		goto a
	}
	aS = 0
	if ad <= aS {
		o = aS
		goto a
	}
	cn = ad<<2 - 4
	aT = cn + ab
	co = ad + 1
	aU = ac + cn
aL:
	cp = *(*int32)(unsafe.Add(a, uint32(aU)))
	cq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cp == cq {
		goto aM
	}
	if uint32(cq) < uint32(cp) {
		goto aN
	}
	ct = -1
aO:
	o = ct
	goto a
q:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if em&4 == 0 {
		goto aK
	}
	goto r
s:
	l = v
	goto t
aM:
	cr = 4
	cs = co - 1
	if 2 <= cs {
		aT = aT - cr
		co = cs
		aU = aU - cr
		goto aL
	}
	o = aS
	goto a
aN:
	ct = 1
	goto aO
w:
	eo = *(*int32)(unsafe.Add(a, uint32(ac+l<<2)))
	if eo != 0 {
		goto aP
	}
	af = -1
aQ:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	cv = af ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cv
	cw = 1
	aV = cv&cw | af&ae
	aW = l + cw
	goto x
aP:
	af = 0
	goto aQ
z:
	ah = 0
	goto A
B:
	ai = 0
	goto C
D:
	er = *(*int32)(unsafe.Add(a, uint32(ab+l<<2)))
	if er != 0 {
		goto aR
	}
	aj = -1
aS:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aj
	cG = aj ^ -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cG
	aX = cG | aj&F
	aY = l + 1
	goto E
aR:
	aj = 0
	goto aS
G:
	al = 0
	goto H
I:
	am = 0
	goto J
L:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cO
	goto i
M:
	if l0 == l1 {
		L = 1
		goto c
	}
	eu = Fn14411(m, l0, l1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto d
	}
	L = base.B2i32(eu != 0)
	goto c
N:
	ew = Fn14412(m, l0, 17)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto d
	}
	if ew != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		ey = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(e))) = ey
		ez = *(*int32)(unsafe.Add(a, uint32(d)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = ez
		eA = *(*int32)(unsafe.Add(a, uint32(d)+8))
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = eA
		eB = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = eB
		eC = *(*int32)(unsafe.Add(a, uint32(d)+16))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = eC
		eD = *(*int32)(unsafe.Add(a, uint32(d)+20))
		*(*int32)(unsafe.Add(a, uint32(e)+20)) = eD
		eE = *(*int32)(unsafe.Add(a, uint32(d)+24))
		*(*int32)(unsafe.Add(a, uint32(e)+24)) = eE
		eF = *(*int32)(unsafe.Add(a, uint32(d)+28))
		*(*int32)(unsafe.Add(a, uint32(e)+28)) = eF
		eG = *(*int32)(unsafe.Add(a, uint32(d)+32))
		*(*int32)(unsafe.Add(a, uint32(e)+32)) = eG
		eH = *(*int32)(unsafe.Add(a, uint32(d)+36))
		*(*int32)(unsafe.Add(a, uint32(e)+36)) = eH
		eI = *(*int32)(unsafe.Add(a, uint32(d)+40))
		*(*int32)(unsafe.Add(a, uint32(e)+40)) = eI
		eJ = *(*int32)(unsafe.Add(a, uint32(d)+44))
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = eJ
		eK = *(*int32)(unsafe.Add(a, uint32(d)+48))
		*(*int32)(unsafe.Add(a, uint32(e)+48)) = eK
		eL = *(*int32)(unsafe.Add(a, uint32(d)+52))
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = eL
		eM = *(*int32)(unsafe.Add(a, uint32(d)+56))
		*(*int32)(unsafe.Add(a, uint32(e)+56)) = eM
		eN = *(*int32)(unsafe.Add(a, uint32(d)+60))
		*(*int32)(unsafe.Add(a, uint32(e)+60)) = eN
		eO = *(*int32)(unsafe.Add(a, uint32(d)+64))
		*(*int32)(unsafe.Add(a, uint32(e)+64)) = eO
		c = e
		goto O
	}
	L = 0
	goto c
P:
	a0 = O - 16
	cP = 3
	cQ = O & cP
	if uint32(cP) <= uint32(O-17) {
		goto aT
	}
	cT = N
aU:
	cU = cT << 2
	a2 = cU + d - -64
	a3 = cU + b
	cV = cQ
aV:
	eT = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = eT
	cW = 4
	cX = cV - 1
	if cX != 0 {
		a2 = a2 + cW
		a3 = a3 + cW
		cV = cX
		goto aV
	}
aW:
	if 16 < uint32(a0) {
		goto f
	}
	cY = a0
	goto Q
aT:
	an = 0
	cR = N
aX:
	ao = an + b
	ap = an + d
	eP = *(*int32)(unsafe.Add(a, uint32(ap - -64)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = eP
	cS = 4
	eQ = *(*int32)(unsafe.Add(a, uint32(ap+68)))
	*(*int32)(unsafe.Add(a, uint32(ao+cS))) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(ap+72)))
	*(*int32)(unsafe.Add(a, uint32(ao+8))) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(ap+76)))
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = eS
	a1 = cR + cS
	if a0&-4 != a1 {
		an = an + 16
		cR = a1
		goto aX
	}
	if cQ == 0 {
		goto aW
	}
	cT = a1
	goto aU
V:
	dq = -1
	goto W
X:
	dx = *(*int32)(unsafe.Add(a, uint32(bm)))
	dy = dx - K
	dz = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = dy - dz
	bu = 20
	dA = p + bu
	dB = q + bu
	dC = r + bu
	bn = base.B2i32(uint32(dy) < uint32(dz)) + base.B2i32(uint32(dx) < uint32(K))
	dD = s - 1
	goto Y
aa:
	f = c
	goto ab
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto i
}
func Fn16239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, aB, aC, I, aD, aE, aF, B, aG, aH, J, aI, aJ, aK, aL, aM int32
	var g, l, aN, b, aO, aP, aQ, aR, aS, aT, K, aU, L, N, aV, aW int32
	var O, aX, n, aY, P, aZ, Q, e, a0, a1, R, i, o, a2, a3, a4 int32
	var f, S, a5, T, U, a6, V, a7, a8, W, X, a9, Y, ba, C, d int32
	var bb, Z, j, p, bc, bd, be, c, bf, bg, bh, bi, bj, bk, bl, bm int32
	var aa, bn, ab, bo, bp, ac, bq, q, br, ad, bs, ae, bt, bu, D, bv int32
	var bw, bx, af, by, bz, ag, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var ah, ai, r, bK, bL, bM, bN, bO, aj, bP, ak, bQ, s, al, E, bR int32
	var am, an, ao, ap, aq, ar, bS, t, h, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, u, as, F, b5, at, au, av, aw, ax, ay, b6 int32
	var v, b7, b8, az, G, b9, aA, w, x, y, ca, cb, H, cc, z, A int32
	var cd, ce, cf, cg, ch, ci int32
	_, _ = bV, b0
	k = 0
	if l2 != 0 {
		goto r
	}
s:
	if l3 != 0 {
		goto t
	}
u:
	if l0 == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aE != 0 {
		goto w
	}
	if l1 != 0 {
		goto x
	}
y:
	g = 0
c:
	if l3|l4 == 0 {
		b = k
		goto h
	}
	l = Fn16511(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if l != 0 {
		goto z
	}
A:
	if l != 0 {
		b = l
		goto h
	}
	w = 524303
	x = 0
	y = 81
d:
	Fn15026(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15027(m, 8978316, y, 8798249)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 35, w, H, H)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	z = H
	A = x
e:
	if l2 != 0 {
		goto B
	}
C:
	if l3 != 0 {
		goto D
	}
E:
	Fn17095(m, z)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn16595(m, A)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto u
v:
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8978316, 49, 8798249)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 35, 105, I, I)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		return 0
	}
a:
	return 0
w:
	if l1 != 0 {
		goto F
	}
G:
	B = 0
	aG = Fn16243(m, l0, B, B)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		g = B
		goto c
	}
	J = 9357320
	aI = Fn16243(m, l0, J, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		g = J
		goto c
	}
	w = 113
	x = k
	y = 67
	goto d
H:
	aK = Fn16243(m, l0, l1, -1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		g = l1
		goto c
	}
	w = 113
	x = k
	y = 71
	goto d
F:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aF != 0 {
		goto H
	}
	goto G
x:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aM != 0 {
		g = l1
		goto c
	}
	goto y
h:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	aQ = Fn16144(m, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 21 {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if N == 0 {
		goto J
	}
	n = L + 24
	if n == 0 {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	P = aY
L:
	if n == 0 {
		goto M
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Q = aZ
N:
	e = Fn14161(m, N, 23542716, P, Q)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if e != 0 {
		goto O
	}
P:
	C = 0
i:
	d = C
j:
	if d != 0 {
		goto Q
	}
R:
	az = 0
	G = Fn15019(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if G&-8388608 == 50331648 {
		z = az
		A = b
		goto e
	}
	if G < 0 {
		goto S
	}
	aA = 8388607
T:
	if aA&G == 156 {
		z = az
		A = b
		goto e
	}
	w = 114
	x = b
	y = 90
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 10285
	goto A
I:
	Fn15026(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15027(m, 8987604, 199, 8551709)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 35, 121, K, K)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = 0
	goto j
J:
	Fn15026(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15027(m, 8987604, 204, 8551709)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 35, 101, O, O)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = 0
	goto j
K:
	P = 0
	goto L
M:
	Q = 0
	goto N
O:
	if e == 0 {
		goto U
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	R = a1
V:
	if R <= 0 {
		C = e
		goto i
	}
	i = 0
W:
	o = 0
	if e == o {
		f = o
		goto f
	}
	if i < 0 {
		f = o
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a2 <= i {
		f = o
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+i<<2)))
	f = a4
f:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a5
	T = *(*int32)(unsafe.Add(a, uint32(S)+28))
	U = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if U != 0 {
		goto X
	}
Y:
	if T == 0 {
		goto k
	}
	V = Fn15919(m, T, 8988950, 501)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	if V != 0 {
		goto k
	}
	W = 0
Z:
	if W != 0 {
		goto aa
	}
	Fn16527(m, e, 10281)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto P
U:
	R = -1
	goto V
X:
	Fn15908(m, U, 8988950, 497)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	goto Y
k:
	Fn16281(m, f)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	W = 1
	goto Z
aa:
	X = i + 1
	if e == 0 {
		goto ab
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = a9
ac:
	if X < Y {
		i = X
		goto W
	}
	C = e
	goto i
ab:
	Y = -1
	goto ac
Q:
	if d == 0 {
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = bb
ae:
	if 0 < Z {
		goto af
	}
ag:
	Fn16527(m, d, 10281)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	s = 0
	if b == s {
		t = s
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if al == 0 {
		t = s
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(E)))
	am = 1
	an = al - am
	if an != 0 {
		goto ah
	}
	aq = am
	ar = s
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	bS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq | base.B2i32(bS != 0)
	t = bR
l:
	if t != 0 {
		goto aj
	}
ak:
	Fn16515(m, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	return 1
m:
	Fn16527(m, d, 10281)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto R
ad:
	Z = -1
	goto ae
af:
	j = k
al:
	p = 0
	if d == p {
		c = p
		goto g
	}
	if j < 0 {
		c = p
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc <= j {
		c = p
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd+j<<2)))
	c = be
g:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = Fn16144(m, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	switch bg - 21 {
	case 0:
		goto am
	default:
	case 5:
		goto an
	}
ao:
	aj = j + 1
	if d == 0 {
		goto ap
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = bP
aq:
	if aj < ak {
		j = aj
		goto al
	}
	goto ag
n:
	if r == 0 {
		goto m
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bM = Fn16240(m, r, g, l2, b, bK, bL)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn16527(m, r, 10282)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bM == 0 {
		goto m
	}
	goto ao
an:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bw = Fn16144(m, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 26 {
		goto ar
	}
	ai = 0
as:
	r = ai
	goto n
am:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = Fn16144(m, bi)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 21 {
		goto at
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ab == 0 {
		goto au
	}
	q = c + 24
	if q == 0 {
		goto av
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = br
aw:
	if q == 0 {
		goto ax
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ae = bs
ay:
	bt = Fn14161(m, ab, 23542668, ad, ae)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	D = bt
o:
	r = D
	goto n
at:
	Fn15026(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15027(m, 8987604, 78, 8997393)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aa = 0
	Fn15028(m, 35, 121, aa, aa)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	D = 0
	goto o
au:
	Fn15026(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn15027(m, 8987604, 83, 8997393)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ac = 0
	Fn15028(m, 35, 101, ac, ac)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	D = 0
	goto o
av:
	ad = 0
	goto aw
ax:
	ae = 0
	goto ay
ar:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if af == 0 {
		goto az
	}
	bB = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bI = Fn16236(m, bC, 23542668, g, -1, bF, bG, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ah = bI
aA:
	ai = ah
	goto as
az:
	Fn15026(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn15027(m, 8987604, 159, 8996051)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 35, 101, ag, ag)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ah = 0
	goto aA
ap:
	ak = -1
	goto aq
ah:
	ao = an << 2
	if ao != 0 {
		goto aB
	}
aC:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = base.B2i32(ap < 3)
	ar = ap - 1
	goto ai
aB:
	base.MemoryCopy(m, E, E+4, ao)
	goto aC
aj:
	h = t
aD:
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bT == 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bU != 0 {
		goto b
	}
	bV = Fn15030(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	bY = Fn16903(m, h, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn15031(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if bY == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
p:
	u = 0
	if b == u {
		v = u
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if as == 0 {
		v = u
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)))
	at = 1
	au = as - at
	if au != 0 {
		goto aE
	}
	ax = at
	ay = u
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax | base.B2i32(b6 != 0)
	v = b5
q:
	if v != 0 {
		h = v
		goto aD
	}
	goto ak
b:
	if l4 != 0 {
		goto aG
	}
	Fn17095(m, h)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto p
aG:
	b2 = Fn16896(m, l4, h, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		z = h
		A = b
		goto e
	}
	goto p
aE:
	av = au << 2
	if av != 0 {
		goto aH
	}
aI:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = base.B2i32(aw < 3)
	ay = aw - 1
	goto aF
aH:
	base.MemoryCopy(m, F, F+4, av)
	goto aI
S:
	aA = 2147483647
	goto T
B:
	cd = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn15665(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto C
D:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn17095(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto E
}
func Fn16739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, t, b, u, v, w, x, y, z, A, p, B, C, f, D, E int32
	var F, G, g, H, I, J, K, h, L, N, O, P, Q, R, q, S int32
	var T, U, V, W, X, Y, r, i, Z, aa, ab, s, ac, ad, ae, af int32
	var ag, ah, ai, aj, j, k, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var e, l, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, n, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, o, aO, aP, aQ, aR, c int32
	d = 0
	t = m.G0
	b = t - 416
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = Fn16143(m, b+256, 80, u, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v <= 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 256
	x = Fn14335(m, l2, 9314001, b+240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x <= 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l3
	z = Fn14335(m, l2, 9338120, b+224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z <= 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 9357320
	f = l3 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	D = Fn14335(m, l2, 8557747, b+208)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D <= 0 {
		c = d
		goto a
	}
	F = Fn14312(m, l2, 9356697)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F <= 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l3
	Q = Fn14335(m, l2, 9338893, b+160)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if Q <= 0 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	T = Fn16143(m, b+336, 80, S, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 336
	V = Fn14335(m, l2, 9314020, b+144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	X = Fn14335(m, l2, 9338132, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X <= 0 {
		goto i
	}
	r = l3 + 8
	i = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	switch Z {
	case 0:
		goto j
	case 1:
		goto k
	default:
		c = d
	}
a:
	m.G0 = b + 416
	return c
b:
	return 0
c:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l3
	J = Fn14335(m, l2, 9309644, b+192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J <= 0 {
		c = d
		goto a
	}
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l3
	O = Fn14335(m, l2, 9309599, b+176)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O <= 0 {
		c = d
		goto a
	}
	goto f
g:
	c = d
	goto a
h:
	c = d
	goto a
i:
	c = d
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	ai = Fn14335(m, l2, 9338742, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai <= 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9357320
	k = l3 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	ak = Fn14335(m, l2, 9338550, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak <= 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = Fn16876(m, l2, am, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an <= 0 {
		goto n
	}
	ap = Fn14312(m, l2, 9356698)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap <= 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ar != 0 {
		goto p
	}
q:
	c = 1
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	aa = Fn14335(m, l2, 9297104, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa <= 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ae = Fn14335(m, l2, 8558284, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae <= 0 {
		c = d
		goto a
	}
	ag = Fn14312(m, l2, 9356698)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	c = base.B2i32(0 < ag)
	goto a
r:
	c = d
	goto a
l:
	c = d
	goto a
m:
	c = 0
	goto a
n:
	c = 0
	goto a
o:
	c = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	as = Fn14335(m, l2, 9338818, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as <= 0 {
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	l = l3 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	au = Fn14335(m, l2, 9297903, b - -64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au <= 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = Fn14110(m, l2, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay <= 0 {
		goto u
	}
	aA = Fn14312(m, l2, 9356698)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA <= 0 {
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if aD != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	aM = Fn14335(m, l2, 9298223, b+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM <= 0 {
		goto y
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o == 0 {
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = Fn16877(m, l2, aO, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ <= 0 {
		c = 0
		goto a
	}
	goto q
s:
	c = 0
	goto a
t:
	c = 0
	goto a
u:
	c = 0
	goto a
v:
	c = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	aE = Fn14335(m, l2, 9297497, b+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE <= 0 {
		goto A
	}
	n = 0
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aI = Fn17034(m, l2, n, aH, l3+20)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI <= 0 {
		c = n
		goto a
	}
	aK = Fn14312(m, l2, 9356698)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK <= 0 {
		c = n
		goto a
	}
	goto x
A:
	c = 0
	goto a
y:
	c = 0
	goto a
z:
	c = 0
	goto a
}
func Fn16965(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, ad, b, O, ae, af, ag, g, ah, j, ai, aj, A, P, ak, al int32
	var am, Q, B, an, ao, ap, h, aq, R, ar, i, as, C, o, at, p int32
	var v, au, av, aw, w, k, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, D, aK, aL, S, aM, aN, q, aO, aP, c, aQ, aR, r int32
	var aS, T, aT, U, s, x, aU, aV, aW, d, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, y, a5, E, a6, F, z, a7, a8, a9, l, V, G, ba, bb int32
	var n, bc, bd, be, bf, bg, bh, bi, bj, bk, W, bl, bm, bn, bo, X int32
	var Y, bp, Z, e, bq, t, br, bs, bt, f, bu, bv, bw, H, bx, by int32
	var I, J, bz, aa, ab, bA, bB, K, bC, ac, bD, L, bE, bF, bG, N int32
	u = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if O != 0 {
		N = O
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if base.B2i32(af == 1) == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if ag != 0 {
		goto d
	}
	g = Fn15905(m, 20, 8986744, 94)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = g
	j = Fn16915(m, l0, 401, b+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if j == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if ak == 258 {
		goto r
	}
	al = Fn14100(m, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Q == 0 {
		goto j
	}
	B = Q
s:
	an = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if an == 258 {
		goto t
	}
	ao = Fn14100(m, B)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ao
j:
	h = Fn16915(m, l0, 89, b+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 0 {
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if h == 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	C = as
w:
	if C <= 0 {
		goto x
	}
	o = Fn16514(m, 10725)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if o != 0 {
		goto y
	}
z:
	if o != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	if o == 0 {
		goto C
	}
	p = u
D:
	v = 0
	if h == v {
		w = v
		goto e
	}
	if p < 0 {
		w = v
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if au <= p {
		w = v
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+p<<2)))
	w = aw
e:
	k = Fn16963(m, w, 0, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if k == 0 {
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	az = Fn16144(m, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 746 {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aD = Fn16522(m, aC, k)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if 0 <= aD {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = Fn16524(m, aF, k)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto l
	}
	Fn15026(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15027(m, 8986744, 61, 8792499)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 34, 524303, D, D)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	I = k
	J = D
m:
	Fn16962(m, I)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ac = J
G:
	Fn16527(m, h, 10463)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if L != 0 {
		goto H
	}
I:
	Fn16527(m, L, 10724)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	Fn16778(m, j)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
d:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	N = bG
i:
	m.G0 = b + 16
	return N
o:
	N = 0
	goto i
a:
	return 0
n:
	Fn15026(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn15027(m, 8986744, aa, 8792499)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	K = 0
	Fn15028(m, 34, ab, K, K)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ac = K
	goto G
f:
	Fn16778(m, j)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14151(m, H)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto d
J:
	bv = Fn14100(m, t)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bv
	H = t
	goto f
b:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = bu | 2048
	H = f
	goto f
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aj == -1 {
		goto j
	}
	f = u
	goto b
q:
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if P != 0 {
		B = P
		goto s
	}
	f = 0
	goto b
r:
	f = 0
	goto b
t:
	f = 0
	goto b
u:
	if R != -1 {
		goto K
	}
	Fn16778(m, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
K:
	f = 0
	goto b
v:
	C = -1
	goto w
x:
	I = 0
	J = u
	goto m
y:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 10726
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 10723
	goto B
C:
	aa = 38
	ab = 524303
	goto n
L:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn16531(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	q = 0
	Fn16962(m, q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn16527(m, h, 10463)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	c = Fn16915(m, l0, 747, b+12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if c == 0 {
		goto M
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if c == 0 {
		goto N
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aS
O:
	if T == 0 {
		goto P
	}
	if c == 0 {
		goto Q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	U = aT
R:
	if U <= 0 {
		e = 1
		goto c
	}
	s = u
S:
	x = 0
	if c == x {
		d = x
		goto g
	}
	if s < 0 {
		d = x
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU <= s {
		d = x
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+s<<2)))
	d = aW
g:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = Fn16144(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 746 {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = Fn16144(m, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 746 {
		goto U
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = m.G0
	y = a4 - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a3
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	E = Fn16522(m, a5, y)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(r)+4))
	z = 0
	if F == z {
		l = z
		goto h
	}
	if E < 0 {
		l = z
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a7 <= E {
		l = z
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+E<<2)))
	l = a9
h:
	m.G0 = y + 16
	if l == 0 {
		goto V
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bk | 1
	W = l
W:
	bl = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = Fn16524(m, bl, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
Y:
	X = 1
	Y = s + X
	if c == 0 {
		goto Z
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = bp
aa:
	if Y < Z {
		s = Y
		goto S
	}
	e = X
c:
	Fn16527(m, c, 10635)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e <= 0 {
		f = q
		goto b
	}
ab:
	t = Fn16915(m, l0, 748, b+12)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if t == 0 {
		goto ac
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bt != 258 {
		goto J
	}
	f = t
	goto b
E:
	aa = 45
	ab = 524299
	goto n
l:
	S = p + 1
	if C != S {
		p = S
		goto D
	}
	goto L
k:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = aL | 2048
	I = k
	J = -1
	goto m
F:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto l
M:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aR == -1 {
		goto ab
	}
	f = q
	goto b
N:
	T = -1
	goto O
P:
	e = -1
	goto c
Q:
	U = -1
	goto R
T:
	e = -1
	goto c
U:
	e = -1
	goto c
V:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if V == 0 {
		goto Y
	}
	G = 0
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	n = Fn16963(m, G, ba, bb&16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if n == 0 {
		e = G
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bf | 6
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bh = Fn16524(m, bg, n)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		W = n
		goto W
	}
	Fn16962(m, n)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	e = G
	goto c
X:
	e = 0
	goto c
Z:
	Z = -1
	goto aa
ac:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bs != -1 {
		f = q
		goto b
	}
	H = q
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = 10723
	goto I
}
func Fn17225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, s, k, l, c, n, t, u, v, w, x, y, z, V, A, d int32
	var av, i, B, aw, ax, W, ay, az, C, aA, X, aB, Y, Z, D, aa int32
	var ab, o, E, ac, p, f, ad, ae, af, ag, F, e, aC, G, aD, aE int32
	var aF, aG, H, I, J, K, aH, ah, ai, L, aj, ak, q, N, al, am int32
	var r, g, an, ao, ap, aq, O, b, aI, P, aJ, aK, aL, aM, Q, R int32
	var S, h, aN, aO, T, aP, aQ, aR, ar, aS, as, aT, at, au, j int32
	U = -1
	if l0 == 0 {
		j = U
		goto a
	}
	if l2 == 0 {
		j = U
		goto a
	}
	if l1 == 128 {
		goto b
	}
	if l1 == 256 {
		goto b
	}
	if l1 == 192 {
		goto b
	}
	return -2
a:
	return j
b:
	if l1 == 128 {
		goto e
	}
	if l1 == 192 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 14
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 16
	l = -16711936
	c = 8
	n = int32(uint32((s^base.I32_rotr(s, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(s, c)
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(uint32((t^base.I32_rotr(t, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(t, c)
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(uint32((v^base.I32_rotr(v, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(v, c)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = int32(uint32((x^base.I32_rotr(x, k))&l)>>(uint(c)%32)) ^ base.I32_rotr(x, c)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = y
	if l1 == 128 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = 16
	ab = -16711936
	o = 8
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = int32(uint32((D^base.I32_rotr(D, aa))&ab)>>(uint(o)%32)) ^ base.I32_rotr(D, o)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = int32(uint32((E^base.I32_rotr(E, aa))&ab)>>(uint(o)%32)) ^ base.I32_rotr(E, o)
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ac
	if l1 == 192 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aj = 16
	ak = -16711936
	q = 8
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = int32(uint32((L^base.I32_rotr(L, aj))&ak)>>(uint(q)%32)) ^ base.I32_rotr(L, q)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	al = int32(uint32((N^base.I32_rotr(N, aj))&ak)>>(uint(q)%32)) ^ base.I32_rotr(N, q)
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = al
	am = 0
	if l1 != 256 {
		j = am
		goto a
	}
	r = -192
	g = al
	an = y
	ao = n
	ap = u
	aq = w
	O = 23603104
i:
	b = r + l2
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 1020
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>22)&P)+uint32(_consts[104]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>14)&P)+uint32(_consts[105]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&P)+uint32(_consts[106]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g&255<<2)+uint32(_consts[107]))))
	Q = aI ^ (aJ ^ (aK<<24 ^ ao ^ aL<<16 ^ aM<<8))
	*(*int32)(unsafe.Add(a, uint32(b+224))) = Q
	R = Q ^ ap
	*(*int32)(unsafe.Add(a, uint32(b+228))) = R
	S = R ^ aq
	*(*int32)(unsafe.Add(a, uint32(b+232))) = S
	h = an ^ S
	*(*int32)(unsafe.Add(a, uint32(b+236))) = h
	if r == 0 {
		j = am
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h&255<<2)+uint32(_consts[104]))))
	aO = *(*int32)(unsafe.Add(a, uint32(b+208)))
	T = 1020
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>22)&T)+uint32(_consts[105]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>14)&T)+uint32(_consts[106]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&T)+uint32(_consts[107]))))
	ar = aN ^ (aO ^ aP<<24 ^ aQ<<16 ^ aR<<8)
	*(*int32)(unsafe.Add(a, uint32(b+240))) = ar
	aS = *(*int32)(unsafe.Add(a, uint32(b+212)))
	as = aS ^ ar
	*(*int32)(unsafe.Add(a, uint32(b+244))) = as
	aT = *(*int32)(unsafe.Add(a, uint32(b+216)))
	at = aT ^ as
	*(*int32)(unsafe.Add(a, uint32(b+248))) = at
	au = g ^ at
	*(*int32)(unsafe.Add(a, uint32(b+252))) = au
	r = r + 32
	g = au
	an = h
	ao = Q
	ap = R
	aq = S
	O = O + 4
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 10
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+240)) = 12
	goto c
d:
	j = 0
	goto a
g:
	z = -160
	V = n
	A = 23603104
j:
	d = l2 + z
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	i = *(*int32)(unsafe.Add(a, uint32(d+172)))
	B = 1020
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&B)+uint32(_consts[105]))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&B)+uint32(_consts[106]))))
	W = 16
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[107]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&B)+uint32(_consts[104]))))
	C = av ^ (aw<<24 ^ V ^ ax<<(uint(W)%32) ^ ay<<8 ^ az)
	*(*int32)(unsafe.Add(a, uint32(d+176))) = C
	aA = *(*int32)(unsafe.Add(a, uint32(d+164)))
	X = aA ^ C
	*(*int32)(unsafe.Add(a, uint32(d+180))) = X
	aB = *(*int32)(unsafe.Add(a, uint32(d+168)))
	Y = aB ^ X
	*(*int32)(unsafe.Add(a, uint32(d+184))) = Y
	*(*int32)(unsafe.Add(a, uint32(d+188))) = i ^ Y
	Z = z + W
	if Z != 0 {
		z = Z
		V = C
		A = A + 4
		goto j
	}
	goto d
h:
	p = -168
	f = ac
	ad = y
	ae = n
	af = u
	ag = w
	F = 23603104
k:
	e = p + l2
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 1020
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>22)&G)+uint32(_consts[104]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>14)&G)+uint32(_consts[105]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>6)&G)+uint32(_consts[106]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f&255<<2)+uint32(_consts[107]))))
	H = aC ^ (aD ^ (aE<<24 ^ ae ^ aF<<16 ^ aG<<8))
	*(*int32)(unsafe.Add(a, uint32(e+192))) = H
	I = H ^ af
	*(*int32)(unsafe.Add(a, uint32(e+196))) = I
	J = I ^ ag
	*(*int32)(unsafe.Add(a, uint32(e+200))) = J
	K = ad ^ J
	*(*int32)(unsafe.Add(a, uint32(e+204))) = K
	if p == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e+184)))
	ah = aH ^ K
	*(*int32)(unsafe.Add(a, uint32(e+208))) = ah
	ai = f ^ ah
	*(*int32)(unsafe.Add(a, uint32(e+212))) = ai
	p = p + 24
	f = ai
	ad = K
	ae = H
	af = I
	ag = J
	F = F + 4
	goto k
}
func Fn17276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var an, b, P, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, L, c, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, Q, d, aU, p, R, S, aV, T, U, n, V int32
	var W, aW, aX, X, Y, Z, aa, ab, ac, ad, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var f, q, r, s, t, u, v, w, g, h, x, y, z, A, B, C int64
	var D, i, be, bf, N, O, bg, ae, e, bh, l, bi, o, bj, af, bk int64
	var bl, ag, bm, ah, bn, ai, bo, aj, bp, ak, bq, al, br, am, bs, bt int64
	var bu, bv, bw, bx, by, bz, j, E, F, G, H, I, J, K, k int64
	an = m.G0
	b = an - 32
	m.G0 = b
	P = l1 & 7
	if P != 0 {
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
		*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ao)
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
		*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(ap)
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
		*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(aq)
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
		*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(ar)
		as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
		*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(as)
		at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
		*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(at)
		au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
		*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(au)
		av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
		*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(av)
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
		*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(aw)
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
		*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(ax)
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
		*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(ay)
		az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
		*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(az)
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
		*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aA)
		aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
		*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(aB)
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
		*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(aC)
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aD)
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		q = 56
		r = 65280
		s = 40
		t = 16711680
		u = 24
		v = 4278190080
		w = 8
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f<<(uint(q)%64) | f&r<<(uint(s)%64) | (f&t<<(uint(u)%64) | f&v<<(uint(w)%64)) | (int64(uint64(f)>>(uint(w)%64))&v | int64(uint64(f)>>(uint(u)%64))&t | (int64(uint64(f)>>(uint(s)%64))&r | int64(uint64(f)>>(uint(q)%64))))
		g = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = g<<(uint(q)%64) | g&r<<(uint(s)%64) | (g&t<<(uint(u)%64) | g&v<<(uint(w)%64)) | (int64(uint64(g)>>(uint(w)%64))&v | int64(uint64(g)>>(uint(u)%64))&t | (int64(uint64(g)>>(uint(s)%64))&r | int64(uint64(g)>>(uint(q)%64))))
	}
	if l3 != 0 {
		L = 0
		for {
			c = l2 + L
			if l2&7 != 0 {
				aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
				*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aE)
				aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
				*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aF)
				aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
				*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aG)
				aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
				*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aH)
				aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
				*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aI)
				aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
				*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(aJ)
				aK = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
				*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aK)
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
				*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aL)
				aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
				*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(aM)
				aN = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
				*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aN)
				aO = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
				*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aO)
				aP = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
				*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aP)
				aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aQ)
				aR = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aR)
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aS)
				aT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aT)
			} else {
				h = *(*int64)(unsafe.Add(a, uint32(c)))
				x = 56
				y = 65280
				z = 40
				A = 16711680
				B = 24
				C = 4278190080
				D = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = h<<(uint(x)%64) | h&y<<(uint(z)%64) | (h&A<<(uint(B)%64) | h&C<<(uint(D)%64)) | (int64(uint64(h)>>(uint(D)%64))&C | int64(uint64(h)>>(uint(B)%64))&A | (int64(uint64(h)>>(uint(z)%64))&y | int64(uint64(h)>>(uint(x)%64))))
				i = *(*int64)(unsafe.Add(a, uint32(c+8)))
				*(*int64)(unsafe.Add(a, uint32(b))) = i<<(uint(x)%64) | i&y<<(uint(z)%64) | (i&A<<(uint(B)%64) | i&C<<(uint(D)%64)) | (int64(uint64(i)>>(uint(D)%64))&C | int64(uint64(i)>>(uint(B)%64))&A | (int64(uint64(i)>>(uint(z)%64))&y | int64(uint64(i)>>(uint(x)%64))))
			}
			Q = 16
			d = b + Q
			aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
			p = b
			R = Q
			S = aU
			for {
				aV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
				T = aV ^ S&255
				U = l0 + T&15<<4
				be = *(*int64)(unsafe.Add(a, uint32(U)+8))
				bf = *(*int64)(unsafe.Add(a, uint32(U)))
				n = 14
				N = bf
				V = T
				O = be
				for {
					W = l0 + V&-16
					bg = *(*int64)(unsafe.Add(a, uint32(W)+8))
					ae = 4
					e = bg ^ (N<<60 | int64(uint64(O)>>(uint(ae)%64)))
					bh = *(*int64)(unsafe.Add(a, uint32(W)))
					l = bh ^ int64(uint64(N)>>(uint(ae)%64))
					bi = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&15<<2)+uint32(_consts[108]))))
					o = l ^ bi<<32
					if base.B2i32(n == -1) == 0 {
						aW = int32(*(*uint8)(unsafe.Add(a, uint32(p+n))))
						aX = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
						X = aW ^ aX
						Y = 15
						Z = l0 + X&Y<<4
						bj = *(*int64)(unsafe.Add(a, uint32(Z)+8))
						af = 4
						bk = *(*int64)(unsafe.Add(a, uint32(Z)))
						bl = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e)&Y<<2)+uint32(_consts[108]))))
						n = n - 1
						N = bk ^ int64(uint64(o)>>(uint(af)%64)) ^ bl<<32
						V = X
						O = bj ^ (l<<60 | int64(uint64(e)>>(uint(af)%64)))
						continue
					}
					break
					break
				}
				*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(l)
				aa = base.I32_wrap_i64(e)
				*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aa)
				ag = 8
				bm = int64(uint64(e) >> (uint(ag) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(bm)
				ah = 16
				bn = int64(uint64(e) >> (uint(ah) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(bn)
				ai = 24
				bo = int64(uint64(e) >> (uint(ai) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(bo)
				aj = 32
				bp = int64(uint64(e) >> (uint(aj) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(bp)
				ak = 40
				bq = int64(uint64(e) >> (uint(ak) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(bq)
				al = 48
				br = int64(uint64(e) >> (uint(al) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(br)
				am = 56
				bs = int64(uint64(e) >> (uint(am) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bs)
				bt = int64(uint64(l) >> (uint(ag) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(bt)
				bu = int64(uint64(l) >> (uint(ah) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(bu)
				bv = int64(uint64(l) >> (uint(ai) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bv)
				bw = int64(uint64(o) >> (uint(aj) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bw)
				bx = int64(uint64(o) >> (uint(ak) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bx)
				by = int64(uint64(o) >> (uint(al) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(by)
				bz = int64(uint64(o) >> (uint(am) % 64))
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bz)
				ab = 16
				ac = R - ab
				if ac != 0 {
					p = p + ab
					R = ac
					S = aa
					continue
				}
				break
				break
			}
			ad = L + 16
			if uint32(ad) < uint32(l3) {
				L = ad
				continue
			}
			break
			break
		}
	} else {
	}
	if P != 0 {
		aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(aY)
		aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(aZ)
		a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(a0)
		a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(a1)
		a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(a2)
		a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(a3)
		a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+6)) = uint8(a4)
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+7)) = uint8(a5)
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(a6)
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a7)
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(a8)
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+11)) = uint8(a9)
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(ba)
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(bb)
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+14)) = uint8(bc)
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		*(*uint8)(unsafe.Add(a, uint32(l1)+15)) = uint8(bd)
	} else {
		j = *(*int64)(unsafe.Add(a, uint32(b)+24))
		E = 56
		F = 65280
		G = 40
		H = 16711680
		I = 24
		J = 4278190080
		K = 8
		*(*int64)(unsafe.Add(a, uint32(l1))) = j<<(uint(E)%64) | j&F<<(uint(G)%64) | (j&H<<(uint(I)%64) | j&J<<(uint(K)%64)) | (int64(uint64(j)>>(uint(K)%64))&J | int64(uint64(j)>>(uint(I)%64))&H | (int64(uint64(j)>>(uint(G)%64))&F | int64(uint64(j)>>(uint(E)%64))))
		k = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k<<(uint(E)%64) | k&F<<(uint(G)%64) | (k&H<<(uint(I)%64) | k&J<<(uint(K)%64)) | (int64(uint64(k)>>(uint(K)%64))&J | int64(uint64(k)>>(uint(I)%64))&H | (int64(uint64(k)>>(uint(G)%64))&F | int64(uint64(k)>>(uint(E)%64))))
	}
	m.G0 = b + 32
	return
}
func Fn18135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, Z, b, aa, r, ab, ac, ad, ae, af, C, ag, ah, ai, aj, ak int32
	var al, c, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, g, aE, aF, e, aG, aH, h, s, D, aI, E, t int32
	var aJ, F, n, u, aK, v, aL, G, H, aM, I, o, w, aN, x, aO int32
	var J, K, aP, L, aQ, aR, N, aS, O, aT, aU, P, Q, p, y, aV int32
	var z, aW, R, S, aX, T, aY, aZ, a0, U, a1, V, a2, a3, d, i int32
	var j, W, a4, X, a5, k, a6, a7, a8, q, a9, A, ba, bb, bc, l int32
	var bd, be, bf, bg, bh, bi, B int32
	var bj, bk, bl, bm, bn, bo, Y, bp, bq int64
	_ = ae
	f = 0
	Z = m.G0
	b = Z - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn17133(m, aa, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if r == 0 {
		goto k
	}
	ac = Fn16202(m, r, b+156, b+152, b+148, b+144)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn14297(m, r)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ac <= 0 {
		B = 1
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ag = Fn28022(m, C)
	a = m.M
	if uint32(ag) < 11 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	ah = Fn16197(m, C, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto l
	}
m:
	l = 0
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15908(m, bd, 8979775, 262)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn15908(m, bf, 8979775, 263)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn15908(m, bh, 8979775, 264)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	B = l
e:
	m.G0 = b + 160
	return B
a:
	return 0
k:
	B = 1
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+156))
	am = Fn28015(m, c, 9012159)
	a = m.M
	if am == 0 {
		goto n
	}
	an = Fn28015(m, c, 9012442)
	a = m.M
	if an == 0 {
		goto o
	}
	ao = Fn28015(m, c, 9013095)
	a = m.M
	if ao != 0 {
		goto p
	}
	P = 23658880
	Q = 8639068
q:
	if l2&2 != 0 {
		goto g
	}
	p = l0 + 4
	y = 8639068
r:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	z = Fn15868(m, aV)
	a = m.M
	aW = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	R = Fn15868(m, aW)
	a = m.M
	if z != R {
		T = R
		goto s
	}
	S = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aX != 0 {
		p = p + S
		y = y + S
		goto r
	}
	T = z
s:
	if z-T == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	d = b + 32
	i = Q
h:
	j = b + 12
	W = 0
	if i == W {
		X = W
		goto t
	}
	a4 = Fn28022(m, i)
	a = m.M
	X = a4
t:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(j))) = 8803039
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a5
	bj = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = bk
	k = b + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(k))) = 8999763
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a8
	bl = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = bm
	q = b + 12
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = 8815075
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = a9
	bn = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bo
	A = b + 12
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 0
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(A))) = Y
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ba
	bp = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = bq
	bb = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b+32, l4)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	l = bb
	goto c
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ak = Fn16198(m, b+32, aj, b+144, 11808, b+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto f
	}
	goto m
i:
	if l2&1 != 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	F = l0 + 4
	n = F
	u = 8637537
u:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	v = Fn15868(m, aK)
	a = m.M
	aL = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	G = Fn15868(m, aL)
	a = m.M
	if v != G {
		I = G
		goto v
	}
	H = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aM != 0 {
		n = n + H
		u = u + H
		goto u
	}
	I = v
v:
	if v-I == 0 {
		goto j
	}
	o = F
	w = 8638262
w:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	x = Fn15868(m, aN)
	a = m.M
	aO = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	J = Fn15868(m, aO)
	a = m.M
	if x != J {
		L = J
		goto x
	}
	K = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aP != 0 {
		o = o + K
		w = w + K
		goto w
	}
	L = x
x:
	if x-L != 0 {
		P = t
		Q = aJ
		goto q
	}
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N == 0 {
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = aS
z:
	aT = Fn18109(m, aQ, aR, l3, l4, l5, l6, O, l0+36)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	l = aT
	goto c
n:
	t = 23658848
	goto i
o:
	t = 23658864
	goto i
b:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = b + 32
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = 0
	if s == D {
		E = D
		goto A
	}
	aI = Fn28022(m, s)
	a = m.M
	E = aI
A:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8809701
	d = b + 52
	i = aH
	goto h
d:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = b + 32
	i = aF
	goto h
p:
	ap = Fn28015(m, c, 9041718)
	a = m.M
	if ap == 0 {
		goto B
	}
	aq = Fn28015(m, c, 9041712)
	a = m.M
	if aq == 0 {
		goto C
	}
	ar = Fn28015(m, c, 9012212)
	a = m.M
	if ar == 0 {
		goto D
	}
	as = Fn28015(m, c, 9012876)
	a = m.M
	if as == 0 {
		goto E
	}
	at = Fn28015(m, c, 9041746)
	a = m.M
	if at == 0 {
		goto F
	}
	au = Fn28015(m, c, 9012181)
	a = m.M
	if au == 0 {
		goto G
	}
	av = Fn28015(m, c, 9041732)
	a = m.M
	if av == 0 {
		goto H
	}
	aw = Fn28015(m, c, 9012415)
	a = m.M
	if aw == 0 {
		goto I
	}
	ax = Fn28015(m, c, 9041761)
	a = m.M
	if ax == 0 {
		goto J
	}
	ay = Fn28015(m, c, 9012196)
	a = m.M
	if ay == 0 {
		goto K
	}
	az = Fn28015(m, c, 9012861)
	a = m.M
	if az == 0 {
		goto L
	}
	aA = Fn28015(m, c, 9106755)
	a = m.M
	if aA == 0 {
		goto M
	}
	aB = Fn28015(m, c, 9106730)
	a = m.M
	if aB == 0 {
		goto N
	}
	aC = Fn28015(m, c, 9106750)
	a = m.M
	if aC == 0 {
		goto O
	}
	aD = Fn28015(m, c, 9080836)
	a = m.M
	if aD != 0 {
		l = 1
		goto c
	}
	g = 23659120
	goto d
B:
	e = 23658896
	goto b
C:
	e = 23658912
	goto b
D:
	e = 23658928
	goto b
E:
	e = 23658944
	goto b
F:
	e = 23658960
	goto b
G:
	e = 23658976
	goto b
H:
	e = 23658992
	goto b
I:
	e = 23659008
	goto b
J:
	e = 23659024
	goto b
K:
	e = 23659040
	goto b
L:
	e = 23659056
	goto b
M:
	g = 23659072
	goto d
N:
	g = 23659088
	goto d
O:
	g = 23659104
	goto d
y:
	O = 0
	goto z
g:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U == 0 {
		goto P
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = a1
Q:
	a2 = Fn18147(m, aZ, a0, l3, l4, V, l0+36)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	l = a2
	goto c
P:
	V = 0
	goto Q
}
func Fn18501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, a9, c, k, aq, ba, bb, ar, bc, b, bd, d, be, e, bf, bg int32
	var bh, as, bi, G, H, I, x, at, au, av, bj, bk, bl, bm, bn, aw int32
	var q, J, K, L, bo, ax, bp, N, y, ay, az, aA, O, aB, aC, P int32
	var Q, aD, aE, R, S, aF, T, U, aG, V, W, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, bq, X, aP, aQ, Y, aR, Z, aa, aS, ab, ac, aT, ad int32
	var ae, aU, aV, z, br, bs, bt, bu, j, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, A, bE, bF, bG, af, bH, bI, ag, bJ, bK, bL, ah, bM, bN int32
	var B, bO, bP, bQ, ai, bR, bS, aj, bT, bU, bV, ak, bW, bX, C, bY int32
	var bZ, b0, al, b1, b2, n, b3, aW, r, b4, b5, s, b6, b7, b8, D int32
	var b9, ca, cb, cc, t, cd, ce, cf, E, cg, ch, ci, cj, u, am, ck int32
	var cl, cm, F, cn, co, cp, aX, cq, cr, aY, cs, ct, cu, cv, aZ, cw int32
	var cx, cy, v, cz, an, cA, w, cB, ao, cC, ap, cD, cE, o, cF, a0 int32
	var a1, cG, cH, a2, p, cI, a3, a4, a5, a6, cJ, cK, a7, cL, cM, a8 int32
	var cN, cO, f, g, h, i, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ int64
	l = 0
	a9 = m.G0
	c = a9 - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = l
	k = l1 + 48
	if l1 != 0 {
		goto s
	}
	aq = 0
t:
	if aq == 0 {
		goto u
	}
	b = Fn16511(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if b != 0 {
		goto v
	}
w:
	d = Fn16511(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if d != 0 {
		goto x
	}
y:
	e = Fn16511(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if e != 0 {
		goto z
	}
A:
	if b == 0 {
		goto i
	}
	if d == 0 {
		goto i
	}
	if e != 0 {
		goto B
	}
i:
	Fn15026(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15027(m, 8976417, 484, 8435697)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	as = 0
	Fn15028(m, 57, 524303, as, as)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	f = l
	g = b
	h = d
	i = e
b:
	Fn16515(m, g)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn16515(m, h)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn16515(m, i)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	m.G0 = c + 160
	return f
s:
	aq = l0
	goto t
u:
	Fn15026(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn15027(m, 8976417, 475, 8435697)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ar = 0
	Fn15028(m, 57, 786690, ar, ar)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		f = l
		g = l
		h = l
		i = l
		goto b
	}
a:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12721
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 12721
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 12721
	goto A
B:
	G = l2 & 1
	if G != 0 {
		goto C
	}
	if l2&2 == 0 {
		goto D
	}
	H = 9158514
	I = 9158379
	x = 8411326
j:
	at = c + 152
	au = c + 148
	av = c + 156
	if at != 0 {
		goto E
	}
F:
	if au != 0 {
		goto G
	}
H:
	if av != 0 {
		goto I
	}
J:
	Fn16460(m, l1, b, d, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if b == 0 {
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = bn
L:
	q = *(*int32)(unsafe.Add(a, uint32(c)+152))
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L = K - 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if bo&4 != 0 {
		goto M
	}
	if K == 0 {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	X = *(*int32)(unsafe.Add(a, uint32(bq+L<<2)))
	aP = 0
	aQ = 16
	Y = int32(uint32(X) >> (uint(aQ) % 32))
	if Y != 0 {
		goto O
	}
	aR = aP
P:
	if Y != 0 {
		goto Q
	}
	Z = X
R:
	aa = int32(uint32(Z) >> 8)
	if aa != 0 {
		goto S
	}
	aS = 0
T:
	if aa != 0 {
		goto U
	}
	ab = Z
V:
	ac = int32(uint32(ab) >> 4)
	if ac != 0 {
		goto W
	}
	aT = 0
X:
	if ac != 0 {
		goto Y
	}
	ad = ab
Z:
	ae = int32(uint32(ad) >> 2)
	if ae != 0 {
		goto aa
	}
	aU = 0
ab:
	if ae != 0 {
		goto ac
	}
	aV = ad
ad:
	z = L<<5 | base.B2i32(X != aP) | aR | aS | aT | aU + base.B2i32(1 < uint32(aV))
k:
	if G != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = x
	bt = Fn14335(m, l0, 9345199, c+112)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if 0 < bt {
		goto l
	}
	f = 0
	g = b
	h = d
	i = e
	goto b
C:
	H = 9158505
	I = 9158373
	x = 8411311
	goto j
D:
	H = l
	I = l
	x = 8410631
	goto j
E:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(at))) = bj
	goto F
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(au))) = bk
	goto H
I:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(av))) = bl
	goto J
K:
	aw = -1
	goto L
M:
	ax = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 < ax {
		goto af
	}
	aN = J
ag:
	if K != 0 {
		goto ah
	}
	aO = 0
ai:
	z = aO
	goto k
af:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	N = bp
	y = L
	ay = J
	az = ax
	aA = J
aj:
	if y != 0 {
		goto ak
	}
	O = -1
al:
	aB = 0
	aC = 16
	P = *(*int32)(unsafe.Add(a, uint32(N)))
	Q = int32(uint32(P) >> (uint(aC) % 32))
	if Q != 0 {
		goto am
	}
	aD = aB
an:
	aE = 0
	if Q != 0 {
		goto ao
	}
	R = P
ap:
	S = int32(uint32(R) >> 8)
	if S != 0 {
		goto aq
	}
	aF = aE
ar:
	if S != 0 {
		goto as
	}
	T = R
at:
	U = int32(uint32(T) >> 4)
	if U != 0 {
		goto au
	}
	aG = 0
av:
	if U != 0 {
		goto aw
	}
	V = T
ax:
	W = int32(uint32(V) >> 2)
	if W != 0 {
		goto ay
	}
	aH = 0
az:
	if W != 0 {
		goto aA
	}
	aI = V
aB:
	if y != 0 {
		goto aC
	}
	aJ = aD | base.B2i32(P != aE) | aF | aG | aH + base.B2i32(1 < uint32(aI))
aD:
	aK = (O^-1)&32 + ay + aJ
	aL = 1
	aM = az - aL
	if aM != 0 {
		N = N + 4
		y = y - aL
		ay = aK
		az = aM
		aA = O
		goto aj
	}
	aN = aK
	goto ag
ak:
	O = aA
	goto al
am:
	aD = aC
	goto an
ao:
	R = Q
	goto ap
aq:
	aF = 8
	goto ar
as:
	T = S
	goto at
au:
	aG = 4
	goto av
aw:
	V = U
	goto ax
ay:
	aH = 2
	goto az
aA:
	aI = W
	goto aB
aC:
	aJ = aB
	goto aD
ah:
	aO = aN
	goto ai
N:
	z = 0
	goto k
O:
	aR = aQ
	goto P
Q:
	Z = Y
	goto R
S:
	aS = 8
	goto T
U:
	ab = aa
	goto V
W:
	aT = 4
	goto X
Y:
	ad = ac
	goto Z
aa:
	aU = 2
	goto ab
ac:
	aV = ae
	goto ad
l:
	j = 0
	bv = *(*int32)(unsafe.Add(a, uint32(c)+152))
	bw = Fn15199(m, l0, H, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bz = Fn15199(m, l0, I, by)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
	if G == 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+156))
	bC = Fn15199(m, l0, 9158356, bB)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
	A = 0
	if b == A {
		af = A
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	if bE <= A {
		af = A
		goto n
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+0)))
	af = bG
n:
	bH = Fn15199(m, l0, 9159684, af)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
	ag = 0
	if b == ag {
		ah = ag
		goto o
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if bJ <= 1 {
		ah = ag
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	ah = bL
o:
	bM = Fn15199(m, l0, 9159665, ah)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
	B = 0
	if d == B {
		ai = B
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO <= B {
		ai = B
		goto p
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+0)))
	ai = bQ
p:
	bR = Fn15199(m, l0, 9159673, ai)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
	aj = 0
	if d == aj {
		ak = aj
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if bT <= 1 {
		ak = aj
		goto q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+4)))
	ak = bV
q:
	bW = Fn15199(m, l0, 9159654, ak)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if bW == 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
	C = 0
	if e == C {
		al = C
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if bY <= C {
		al = C
		goto r
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ+0)))
	al = b0
r:
	b1 = Fn15199(m, l0, 9158389, al)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
	n = 2
aE:
	if b == 0 {
		goto aF
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	aW = b3
aG:
	if aW <= n {
		goto m
	}
	r = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = r
	b4 = Fn14335(m, l0, 9159434, c+96)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 <= 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
	s = 0
	if b == s {
		D = s
		goto f
	}
	if n < 0 {
		D = s
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if b6 <= n {
		D = s
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7+n<<2)))
	D = b8
f:
	b9 = Fn15199(m, l0, s, D)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = r
	cb = Fn14335(m, l0, 9159407, c+80)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb <= 0 {
		goto aI
	}
	t = 0
	if d == t {
		E = t
		goto g
	}
	if n < 0 {
		E = t
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	if cd <= n {
		E = t
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+n<<2)))
	E = cf
g:
	cg = Fn15199(m, l0, t, E)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r
	ci = Fn14335(m, l0, 9159419, c - -64)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci <= 0 {
		goto aK
	}
	u = 0
	am = r - 2
	if e == u {
		F = u
		goto h
	}
	if am < 0 {
		F = u
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if ck <= am {
		F = u
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+am<<2)))
	F = cm
h:
	cn = Fn15199(m, l0, u, F)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		n = r
		goto aE
	}
	f = j
	g = b
	h = d
	i = e
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = x
	br = Fn14335(m, l0, 9345267, c+128)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if 0 < br {
		goto l
	}
	f = 0
	g = b
	h = d
	i = e
	goto b
m:
	if l2&128 == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aX = cp & 61440
	if aX != 4096 {
		goto aL
	}
	if k == 0 {
		goto aM
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	cv = *(*int32)(unsafe.Add(a, _consts[109]))
	cW = *(*int64)(unsafe.Add(a, uint32(k)))
	cX = *(*int64)(unsafe.Add(a, _consts[110]))
	cY = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	cZ = *(*int64)(unsafe.Add(a, _consts[111]))
	aZ = base.B2i32(base.I64_extend_i32_u(cu^cv)|(cW^cX|(cY^cZ)) == 0)
aN:
	if aZ != 0 {
		goto aO
	}
	if k == 0 {
		goto aP
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)))
	v = cy
aQ:
	if k == 0 {
		goto aR
	}
	cz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = cz
aS:
	if k == 0 {
		goto aT
	}
	cA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	w = cA
aU:
	if k == 0 {
		goto aV
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ao = cB
aW:
	if k == 0 {
		goto aX
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ap = cC
aY:
	cD = Fn14335(m, l0, 9338369, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD <= 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
	switch v - 672 {
	case 0:
		goto aZ
	case 1:
		goto a0
	case 2:
		goto a1
	case 3:
		goto a2
	default:
	}
	switch v - 1094 {
	case 0:
		goto a3
	case 1:
		goto a4
	default:
	}
	if v == 64 {
		o = 23547664
		goto c
	}
	a0 = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a0
	if v == 64 {
		goto a6
	}
	a1 = 9357320
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	cG = Fn14335(m, l0, 9309815, c+48)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG <= 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
	if an == 911 {
		goto a8
	}
	a2 = 0
a9:
	switch w - 672 {
	case 0:
		goto ba
	case 1:
		goto bb
	case 2:
		goto bc
	case 3:
		goto bd
	default:
	}
	switch w - 1094 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
	}
	if w == 64 {
		p = 23547664
		goto d
	}
	a3 = 0
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	a4 = 9357320
	if w == 64 {
		goto bh
	}
	a5 = a4
bi:
	if an != 911 {
		goto bj
	}
	a6 = a5
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a6
	cJ = Fn14335(m, l0, 9309783, c+32)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ <= 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao
	if ao == 20 {
		goto bl
	}
	a7 = 9357320
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a7
	cL = Fn14335(m, l0, 9309882, c+16)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL <= 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap == 1 {
		goto bn
	}
	a8 = 9357320
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a8
	cN = Fn14335(m, l0, 9309669, c)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN <= 0 {
		f = j
		g = b
		h = d
		i = e
		goto b
	}
e:
	f = 1
	g = b
	h = d
	i = e
	goto b
aF:
	aW = -1
	goto aG
aH:
	f = j
	g = b
	h = d
	i = e
	goto b
aI:
	f = j
	g = b
	h = d
	i = e
	goto b
aJ:
	f = j
	g = b
	h = d
	i = e
	goto b
aK:
	f = j
	g = b
	h = d
	i = e
	goto b
aL:
	if aX != 0 {
		goto e
	}
	if k == 0 {
		goto bp
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1+64)))
	cr = *(*int32)(unsafe.Add(a, _consts[109]))
	cS = *(*int64)(unsafe.Add(a, uint32(k)))
	cT = *(*int64)(unsafe.Add(a, _consts[110]))
	cU = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	cV = *(*int64)(unsafe.Add(a, _consts[111]))
	aY = base.B2i32(base.I64_extend_i32_u(cq^cr)|(cS^cT|(cU^cV)) == 0)
bq:
	if aY != 0 {
		goto e
	}
	cs = Fn14335(m, l0, 9346111, 0)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if 0 < cs {
		goto e
	}
	f = j
	g = b
	h = d
	i = e
	goto b
bp:
	aY = 1
	goto bq
aM:
	aZ = 1
	goto aN
aO:
	cw = Fn14335(m, l0, 9308052, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if 0 < cw {
		goto e
	}
	f = j
	g = b
	h = d
	i = e
	goto b
aP:
	v = 64
	goto aQ
aR:
	an = 911
	goto aS
aT:
	w = 64
	goto aU
aV:
	ao = 20
	goto aW
aX:
	ap = 1
	goto aY
c:
	cF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a0 = cF
	goto a5
a4:
	o = 23547712
	goto c
a3:
	o = 23547704
	goto c
a1:
	o = 23547696
	goto c
a0:
	o = 23547688
	goto c
aZ:
	o = 23547680
	goto c
a2:
	o = 23547672
	goto c
a6:
	a1 = 9231170
	goto a7
a8:
	a2 = 9202917
	goto a9
d:
	cI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3 = cI
	goto bg
bf:
	p = 23547712
	goto d
be:
	p = 23547704
	goto d
bc:
	p = 23547696
	goto d
bb:
	p = 23547688
	goto d
ba:
	p = 23547680
	goto d
bd:
	p = 23547672
	goto d
bh:
	a5 = 9231170
	goto bi
bj:
	a6 = a4
	goto bk
bl:
	a7 = 9231170
	goto bm
bn:
	a8 = 9231170
	goto bo
}
func Fn18555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, X, c, K, e, b, l, n, o, p, q, r, s, t, u, v int32
	var w, x, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, L, ax, ay, az, N int32
	var O, aA, I, F, aB, aC, aD, y, z, A, B, C, D, f, g, h int32
	var i, j, k, P, Q, aE, aF, R, aG, aH, aI, S, G, T, aJ, aK int32
	var aL, aM, aN, aO, aP, H, aQ, aR, U, V, aS, aT, W, aU, aV, aW int32
	var aX, J, aY, aZ, a0, a1, a2, a3, E int32
	var a4 int64
	d = 0
	X = m.G0
	c = X - 192
	m.G0 = c
	base.MemoryFill(m, c+112, d, int32(80))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
	if l0 == d {
		E = d
		goto d
	}
	if l1 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 0 {
		goto g
	}
	e = l1
	b = K
	l = d
	n = d
	o = d
	p = d
	q = d
	r = d
	s = d
	t = d
	u = d
	v = d
	w = d
	x = d
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch Y - 101 {
	case 0:
		goto k
	default:
		y = l
		z = n
		A = o
		B = p
		C = q
		D = r
		f = s
		g = t
		h = u
		i = v
		j = w
		k = x
	case 6:
		goto l
	}
c:
	P = e + 20
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		e = P
		b = Q
		l = y
		n = z
		o = A
		p = B
		q = C
		r = D
		s = f
		t = g
		u = h
		v = i
		w = j
		x = k
		goto j
	}
	if f != 0 {
		goto m
	}
n:
	if j != 0 {
		goto o
	}
p:
	if h == 0 {
		goto h
	}
	G = 0
	T = 80
	base.MemoryFill(m, c+16, G, T)
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c + 112
	aJ = Fn15991(m, h, c+108, T)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ == 0 {
		E = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c + 16
	if g != 0 {
		goto q
	}
r:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15079(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = Fn15101(m, aP, c+112, c+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	if H == 0 {
		E = G
		goto d
	}
	if H == 0 {
		goto s
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)+12))
	U = 1
	V = int32(uint32(aR)>>(uint(U)%32)) & U
t:
	if V == 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	Fn15027(m, 8984384, 311, 8529741)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	W = 0
	Fn15028(m, 57, 183, W, W)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	E = G
d:
	m.G0 = c + 192
	return E
e:
	E = 0
	goto d
g:
	E = 1
	goto d
a:
	y = l
	z = n
	A = o
	B = p
	C = q
	D = r
	f = s
	g = t
	h = u
	i = v
	j = w
	k = x
	goto c
f:
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	Fn15027(m, 8967372, F, 8612158)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn15028(m, 57, 252, 8909657, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto e
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ao != 100 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ap != 102 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if aq != 45 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch ar - 100 {
	case 0:
		goto u
	default:
		y = l
		z = n
		A = o
		B = p
		C = q
		D = r
		f = s
		g = t
		h = u
		i = v
		j = w
		k = x
		goto c
	case 11:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	}
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Z != 99 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aa != 100 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ab != 104 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ac != 45 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ad != 99 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if ae != 111 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if af != 102 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ag != 97 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ah != 99 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if ai != 116 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if aj != 111 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ak != 114 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if al != 45 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if am != 109 {
		goto a
	}
	an = Fn28015(m, 8868462, b+15)
	a = m.M
	if an != 0 {
		goto a
	}
	if n == 0 {
		y = l
		z = e
		A = o
		B = p
		C = q
		D = r
		f = e
		g = t
		h = u
		i = v
		j = w
		k = x
		goto c
	}
	F = 152
	goto f
x:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if N != 107 {
		goto y
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if O != 109 {
		goto z
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	I = aA
i:
	if I != 0 {
		goto a
	}
	if r == 0 {
		y = l
		z = n
		A = o
		B = p
		C = q
		D = e
		f = s
		g = t
		h = u
		i = v
		j = w
		k = e
		goto c
	}
	F = 264
	goto f
w:
	az = Fn28015(m, 8816333, b+5)
	a = m.M
	if az != 0 {
		goto a
	}
	if o == 0 {
		y = l
		z = n
		A = e
		B = p
		C = q
		D = r
		f = s
		g = t
		h = u
		i = v
		j = e
		k = x
		goto c
	}
	F = 253
	goto f
v:
	ay = Fn28015(m, 8686303, b+5)
	a = m.M
	if ay != 0 {
		goto a
	}
	if p == 0 {
		y = l
		z = n
		A = o
		B = e
		C = q
		D = r
		f = s
		g = t
		h = u
		i = e
		j = w
		k = x
		goto c
	}
	F = 242
	goto f
u:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if as != 105 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if at != 103 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if au != 101 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if av != 115 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aw != 116 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if L != 0 {
		goto A
	}
	if q == 0 {
		y = l
		z = n
		A = o
		B = p
		C = e
		D = r
		f = s
		g = t
		h = e
		i = v
		j = w
		k = x
		goto c
	}
	F = 226
	goto f
A:
	if L != 45 {
		goto a
	}
	ax = Fn28015(m, 8522886, b+11)
	a = m.M
	if ax != 0 {
		goto a
	}
	if l == 0 {
		y = e
		z = n
		A = o
		B = p
		C = q
		D = r
		f = s
		g = e
		h = u
		i = v
		j = w
		k = x
		goto c
	}
	F = 217
	goto f
y:
	I = 107 - N
	goto i
z:
	I = 109 - O
	goto i
b:
	return 0
m:
	aE = Fn15974(m, f, c+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(R-2) < 4294967293 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = c + 112
	aG = Fn15991(m, j, c+108, 80)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG == 0 {
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if aI != 0 {
		goto B
	}
	S = 0
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = S
	goto p
B:
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	if a4 != 19778338142173528 {
		goto e
	}
	S = 1
	goto C
h:
	if i != 0 {
		goto D
	}
E:
	if k == 0 {
		goto g
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	aY = Fn15993(m, k, c+16, J, c+12)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY == 0 {
		E = J
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15908(m, a0, 8984384, 339)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a3
	goto g
q:
	aL = Fn15991(m, g, c+108, 80)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL == 0 {
		E = G
		goto d
	}
	goto r
s:
	V = 0
	goto t
D:
	aV = Fn15979(m, i, c+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aX
	goto E
}
func Fn19200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, ar, b, e, as, at, x, au, t, av, aw, ax, y, ay, az, aA int32
	var aB, z, aC, aD, aE, A, aF, k, l, n, B, C, aG, f, aH, aI int32
	var aJ, D, aK, u, aL, aM, aN, E, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, F, aY, aZ, G, H, I, J, a0, a1, g, K, a2, L, N int32
	var a3, O, P, Q, a4, a5, o, a6, p, a7, a8, a9, ba, bb, bc, bd int32
	var be, R, S, bf, T, U, V, bg, W, X, Y, Z, bh, bi, aa, h int32
	var bj, bk, bl, bm, ab, bn, q, i, v, r, w, ac, ad, ae, af, s int32
	var bo, bp, bq, ag, br, bs, bt, ah, bu, bv, bw, bx, by, bz, bA, ai int32
	var bB, aj, bC, j, bD, bE, c, ak, al, bF, am, an, ao, ap, bG, bH int32
	var aq, bI, bJ int64
	_ = bD
	d = 0
	ar = m.G0
	b = ar - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(e) < uint32(l1) {
		goto f
	}
	if l3 != 0 {
		goto g
	}
	t = 29
h:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if uint32(av) < uint32(t) {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch az {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8985154, 379, 8791956)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 57, 185, A, A)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = d
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak != 0 {
		goto l
	}
m:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	m.G0 = b + 16
	return base.B2i32(bH == 1)
f:
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8985154, 359, 8791956)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 57, 181, x, x)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		c = d
		goto b
	}
a:
	return 0
g:
	t = l4
	goto h
i:
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8985154, 371, 8791956)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 57, 195, y, y)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = d
	goto b
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 2
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if n != 0 {
		goto n
	}
	G = l
	H = e
	I = k
o:
	q = G
	i = d
	v = H
	r = I
d:
	w = 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ad = ac + w
	if uint32(ad) <= uint32(w) {
		goto p
	}
	ae = ad
q:
	if ac != 0 {
		goto r
	}
	af = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = af
	s = Fn19204(m, l0, b+8, v, q, r, l2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if base.B2i32(uint32(q) <= uint32(s))&base.B2i32(uint32(s) <= uint32(r)) == 0 {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l3 != 0 {
		goto u
	}
	ah = 23707360
v:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, bs, s, bt, i, ah, t)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn19205(m, l0, bx, s)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bv == 0 {
		goto w
	}
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = aj
	bC = m.G0
	j = bC - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	aq = 1000000000
	bD = Fn27780(m, 0, aq, j+8)
	a = m.M
	bI = *(*int64)(unsafe.Add(a, uint32(j)+8))
	bJ = base.I64_div_u_s(bI, aq)
	m.G0 = j + 16
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = bJ
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bE
	c = i
	goto b
k:
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8985154, 377, 8791956)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 57, 192, z, z)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = d
	goto b
x:
	J = b + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	a1 = m.G0
	g = a1 - 16
	m.G0 = g
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 0 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = a2
z:
	N = Fn15829(m, L, 6)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if N == 0 {
		h = d
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if P == 0 {
		goto c
	}
	Q = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, O, Q, Q, a4, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	p = Fn15905(m, o, 8985154, 319)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bc = m.T0[bb].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, a8, p, 0, a9, ba)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == o {
		goto A
	}
	Fn15908(m, p, 8985154, 326)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l0
	R = 4
	S = N + R
	bf = *(*int32)(unsafe.Add(a, uint32(S)))
	T = bf + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	*(*int32)(unsafe.Add(a, uint32(g+8|R))) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if V == U {
		goto B
	}
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bg
C:
	X = *(*int32)(unsafe.Add(a, _consts[112]))
	if X == 0 {
		goto D
	}
	Z = X
E:
	bh = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, W, J, n, a0, g+8, 8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aa = bh
F:
	h = aa
e:
	m.G0 = g + 16
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if uint32(bj) <= uint32(h) {
		goto G
	}
H:
	Fn15026(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15027(m, 8985154, 423, 8791956)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = 0
	Fn15028(m, 57, 190, ab, ab)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	c = h
	goto b
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if C != 0 {
		goto I
	}
	if B == 0 {
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	G = l + n
	H = int32(uint32(e)>>1) + e
	I = aZ + k
	goto o
I:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	f = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, B, 0, e, n, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if f == 0 {
		goto J
	}
	u = Fn15905(m, f, 8985154, 394)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if u == 0 {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aP, u, aQ, aR, aS)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == f {
		goto L
	}
	Fn15026(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn15027(m, 8985154, 400, 8791956)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 57, 190, F, F)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c = f
	goto b
J:
	Fn15026(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15027(m, 8985154, 391, 8791956)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 57, 190, D, D)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = d
	goto b
K:
	Fn15026(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15027(m, 8985154, 396, 8791956)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 57, 190, E, E)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = f
	goto b
L:
	q = l
	i = f
	v = e
	r = k
	goto d
y:
	L = 0
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(J))) = p
	h = o
	goto e
B:
	W = 0
	goto C
D:
	Y = *(*int32)(unsafe.Add(a, _consts[113]))
	if Y == 0 {
		aa = U
		goto F
	}
	Z = Y
	goto E
G:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if uint32(h) <= uint32(bk) {
		q = l
		i = h
		v = e
		r = k
		goto d
	}
	goto H
p:
	ae = w
	goto q
r:
	af = ae
	goto s
t:
	Fn15026(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn15027(m, 8985154, 442, 8791956)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 57, 189, ag, ag)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c = i
	goto b
u:
	ah = l3
	goto v
w:
	Fn15026(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn15027(m, 8985154, 449, 8791956)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ai = 0
	Fn15028(m, 57, 188, ai, ai)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c = i
	goto b
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if al == 0 {
		goto M
	}
	bF = *(*int32)(unsafe.Add(a, uint32(al)))
	am = bF
N:
	an = *(*int32)(unsafe.Add(a, _consts[114]))
	if an == 0 {
		goto O
	}
	ap = an
P:
	m.T0[ap].(func(*base.Module, int32, int32, int32))(m, am, ak, c)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
Q:
	goto m
M:
	am = 0
	goto N
O:
	ao = *(*int32)(unsafe.Add(a, _consts[115]))
	if ao == 0 {
		goto Q
	}
	ap = ao
	goto P
}
func Fn19614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, T, a0, a1, U, a2, V, a3, v, W, X, a4, Y, Z, w, aa int64
	var ab, ac, a5, a6, ad, a7, ae, a8, x, af, ag, a9, ah, ai, o, y int64
	var l, ba, bb, bc, b, n, bd, aj, d, be, bf, bg, z, bh, c, h int32
	var bi, p, bj, A, bk, bl, bm, bn, bo, ak, B, al, bp, bq, br, am int32
	var an, ao, ap, aq, q, ar, i, as, r, C, at, au, j, av, aw, ax int32
	var ay, az, D, aA, aB, E, aC, aD, aE, k, aF, aG, aH, aI, aJ, F int32
	var aK, aL, G, aM, bs, bt, bu, bv, bw, bx, by, s, e, aN, H, aO int32
	var aP, t, I, bz, bA, aQ, aR, J, K, aS, L, bB, bC, aT, bD, bE int32
	var bF, aU, N, O, P, aV, aW, aX, Q, aY, R, aZ, bG, bH, f, bI int32
	var bJ, g, bK, bL, u int32
	S = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	bc = m.G0
	b = bc - 1168
	m.G0 = b
	n = Fn19608(m, l3, l4, l0+8, ba, bb, b, b+1036)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if be == 0 {
		goto g
	}
	c = 0
	if l2 < c {
		g = c
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+144))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if l2 != bi {
		g = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+148))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+152))
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = l1
	if uint32(l2) < uint32(A) {
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = l2 - A
	*(*int32)(unsafe.Add(a, uint32(b)+1124)) = l1 + A
	bm = *(*int32)(unsafe.Add(a, uint32(p)+36))
	m.T0[bm].(func(*base.Module, int32))(m, b+1136)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+144))
	ak = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	B = d + ak<<1
	al = d + ak*3
	bp = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l, l1, B, al, n, aj, b+1072, 49)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		f = c
		goto b
	}
	am = bl*bk + 7
	if 399 < uint32(am) {
		f = c
		goto b
	}
	an = 3
	ao = int32(uint32(am) >> (uint(an) % 32))
	ap = 49 - ao
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ar = aq - q + 7
	i = int32(uint32(ar) >> (uint(an) % 32))
	if uint32(ap) < uint32(i) {
		f = c
		goto b
	}
	as = q + 7
	r = int32(uint32(as) >> 3)
	if uint32(ap-i) < uint32(r) {
		f = c
		goto b
	}
	C = b + 1072 + ao
	if i != 0 {
		goto h
	}
	w = 0
i:
	E = 0
	if r != 0 {
		goto j
	}
	G = E
k:
	aM = b + 1136
	bs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[bs].(func(*base.Module, int32, int64))(m, aM, w)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	m.T0[bt].(func(*base.Module, int32, int32))(m, aM, 3)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	m.T0[bv].(func(*base.Module, int32, int32))(m, b+1136, G)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn19607(m, l, b+1124, b+1072, B, b+1136, b+1040)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		f = E
		goto b
	}
	s = m.G0
	e = s + -64
	m.G0 = e
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(aN)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(H)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(H)+24))
	t = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = *(*int32)(unsafe.Add(a, uint32(aN)+148))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+36))
	m.T0[bz].(func(*base.Module, int32))(m, s+-32)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if t != 0 {
		goto l
	}
m:
	if aO != 0 {
		goto n
	}
o:
	N = 0
	if t == N {
		R = N
		goto e
	}
	O = e
	P = al
	aV = t
p:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aW == aX {
		goto q
	}
	R = aW - aX
e:
	aZ = base.B2i32(R == 0)
r:
	Fn15911(m, e, 32)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	m.G0 = e - -64
	if aZ == 0 {
		f = E
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+1132))
	f = base.B2i32(bH == 0)
b:
	Fn15911(m, b+1072, 49)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn15911(m, b+1040, 32)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	g = f
c:
	if l3 == n {
		u = g
		goto d
	}
	if b != n {
		goto s
	}
	Fn15911(m, b, 1024)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	u = g
d:
	m.G0 = b + 1168
	return u
a:
	return 0
f:
	u = 0
	goto d
g:
	Fn15026(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn15027(m, 8989182, 177, 8717124)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 57, 128, z, z)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	g = z
	goto c
h:
	at = i & 3
	if 32 <= uint32(ar) {
		goto t
	}
	ay = C
	W = S
u:
	az = at
	D = ay
	X = W
v:
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(D))))
	Y = a4 | X<<8
	aA = 1
	aB = az - aA
	if aB != 0 {
		az = aB
		D = D + aA
		X = Y
		goto v
	}
	Z = Y
w:
	w = Z & int64(base.Ui64(int64(-1))>>(uint(base.I64_extend_i32_u(q-aq - -64))%64))
	goto i
t:
	au = i & 536870908
	j = C
	T = S
x:
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(j+3))))
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	U = 16
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(j))))
	V = 8
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	v = a0 | ((a1|(T<<(uint(U)%64)|a2<<(uint(V)%64)))<<(uint(U)%64) | a3<<(uint(V)%64))
	av = 4
	aw = j + av
	ax = au - av
	if ax != 0 {
		au = ax
		j = aw
		T = v
		goto x
	}
	if at == 0 {
		Z = v
		goto w
	}
	ay = aw
	W = v
	goto u
j:
	aC = C + i
	aa = -1
	aD = r & 3
	ab = 0
	if 32 <= uint32(as) {
		goto y
	}
	aI = aC
	af = ab
z:
	aJ = aD
	F = aI
	ag = af
A:
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(F))))
	ah = a9 | ag<<8
	aK = 1
	aL = aJ - aK
	if aL != 0 {
		aJ = aL
		F = F + aK
		ag = ah
		goto A
	}
	ai = ah
B:
	G = base.I32_wrap_i64(ai & (aa<<(uint(base.I64_extend_i32_u(q))%64) ^ aa))
	goto k
y:
	aE = r & 536870908
	k = aC
	ac = ab
C:
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	ad = 16
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	ae = 8
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	x = a5 | ((a6|(ac<<(uint(ad)%64)|a7<<(uint(ae)%64)))<<(uint(ad)%64) | a8<<(uint(ae)%64))
	aF = 4
	aG = k + aF
	aH = aE - aF
	if aH != 0 {
		aE = aH
		k = aG
		ac = x
		goto C
	}
	if aD == 0 {
		ai = x
		goto B
	}
	aI = aG
	af = x
	goto z
l:
	base.MemoryCopy(m, e, b+1040, t)
	goto m
n:
	aQ = -1
	aR = 0
	K = aR
	L = G
	y = w
	J = K
	aS = L
	o = y
D:
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	m.T0[bB].(func(*base.Module, int32, int32))(m, s+-32, J)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aT = s + -32
	bD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.T0[bD].(func(*base.Module, int32, int64))(m, aT, o)
	a = m.M
	bE = Fn17965(m, l, aS, b+1124, e, B, aT, e)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		aZ = aR
		goto r
	}
	aU = J + 1
	if aO != aU {
		K = aU
		L = base.I32_wrap_i64(o) & int32(int64(aQ<<(uint(aP)%32))^int64(aQ))
		y = int64(uint64(o) >> (uint(base.I64_extend_i32_u(aP)) % 64))
		J = K
		aS = L
		o = y
		goto D
	}
	goto o
q:
	Q = 1
	aY = aV - Q
	if aY != 0 {
		O = O + Q
		P = P + Q
		aV = aY
		goto p
	}
	R = N
	goto e
s:
	Fn15910(m, n, aj, 8989182, 339)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	u = g
	goto d
}
func Fn20613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, F, c, o, b, p, d, ab, ac, G, h, H, ad, ae, af, I int32
	var ag, J, ah, u, K, ai, L, aj, N, ak, al, am, an, ao, ap, O int32
	var aq, P, ar, Q, v, as, at, R, au, av, aw, ax, ay, w, az, aA int32
	var s, x, S, aB, aC, y, aD, k, aE, aF, i, aG, j, t, aH, aI int32
	var aJ, aK, aL, aM, aN, z, A, B, aO, l, aP, e, T, aQ, C, aR int32
	var aS, U, aT, V, aU, W, X, Y, aV, Z, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, aa, q, f int32
	var n, D, r, ba, E int64
	g = 0
	F = m.G0
	c = F + -64
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = *(*int32)(unsafe.Add(a, uint32(o)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch ab - 168 {
	case 0, 2, 11:
		goto m
	case 1:
		goto n
	default:
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o)+26)))
	if ac&2 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if G == 0 {
		goto c
	}
	h = G
o:
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 0 <= H {
		goto p
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if I != 0 {
		h = I
		goto o
	}
c:
	f = 0
a:
	m.G0 = c - -64
	return f
i:
	f = 1
	goto a
n:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o)+26)))
	if au&2 != 0 {
		f = g
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if av != aw {
		f = g
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ax != 0 {
		f = g
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(ay)+128))
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if az <= 0 {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	s = 0
	x = aA
s:
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S == l1 {
		k = s
		goto e
	}
	aB = Fn20718(m, 0, S, l1, -1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if aB == 0 {
		k = s
		goto e
	}
	y = s + 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y < aD {
		s = y
		x = x + 24
		goto s
	}
	k = y
e:
	if w < k {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if k < aF {
		q = k
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	D = base.I64_extend_i32_s(t)
	if D&(D-1) != 0 {
		goto f
	}
	if t != 0 {
		goto u
	}
	r = 24
v:
	if j == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+356))
	if uint32(aJ) <= uint32(j) {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)+348))
	if uint32(aK) <= uint32(j) {
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+352))
	if uint32(j) < uint32(aL) {
		goto g
	}
	ba = int64(*(*uint16)(unsafe.Add(a, uint32(i)+310)))
	if uint64(r) <= uint64(ba) {
		goto f
	}
g:
	aM = Fn19944(m, i, j, r)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	z = aM
y:
	if z != 0 {
		A = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	l = -1
z:
	if l < 0 {
		q = l
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e = aP + l*24
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if T != 0 {
		goto A
	}
	C = 0
B:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = Fn20165(m, aR, aS, C, aG&255, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if V == 0 {
		goto k
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if aU&32 != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = W
	X = 1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = W + X
	if C != X {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(V)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aV != 1 {
		goto h
	}
	Z = 0
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aZ = Fn20718(m, Z, aW, aY, Z)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ != 0 {
		goto h
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	a3 = int32(uint32(a2)>>2) & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(a3)
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a7 = int32(uint32(a6)>>20) & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(a7)
D:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if a8&4 == 0 {
		goto l
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+21)))
	if a9 != 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aa + 1
	q = l
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = b
	*(*uint16)(unsafe.Add(a, uint32(l1)+34)) = uint16(q)
	goto i
m:
	if p == 0 {
		f = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if P <= 0 {
		f = g
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Q = P
	v = p + 24
E:
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if as == ar {
		goto F
	}
	R = Q - 1
	if R != 0 {
		Q = R
		v = v + 48
		goto E
	}
	f = g
	goto a
G:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if ag&3 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if J <= 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = p + 24
	K = J
H:
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah != ai {
		goto I
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if aj != 0 {
		goto c
	}
	N = 2
	ak = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ak != 0 {
		f = N
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	al = 170
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(an)
	Fn20835(m, d, b, F+-56)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if ap != 0 {
		f = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = b
	O = int32(*(*int16)(unsafe.Add(a, uint32(c)+42)))
	*(*uint16)(unsafe.Add(a, uint32(l1)+34)) = uint16(O)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(aq+O*20)+4)) = l1
	goto i
p:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = Fn20718(m, 0, l1, ad, H)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		goto G
	}
	goto q
b:
	return 0
I:
	L = K - 1
	if L != 0 {
		u = u + 48
		K = L
		goto H
	}
	goto c
F:
	Fn20835(m, d, b, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	f = g
	goto a
r:
	k = 0
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	Fn19984(m, d, 8528392, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	q = w
	goto d
j:
	B = A + t*24
	E = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(B))) = E
	aO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	l = t
	goto z
f:
	A = j
	goto j
u:
	r = D * 48
	goto v
w:
	aH = Fn19943(m, i, r)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	z = aH
	goto y
x:
	if uint64(r) < 129 {
		goto f
	}
	goto g
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	C = aQ
	goto B
k:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	goto D
h:
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(a4)
	goto C
l:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = -1
	q = l
	goto d
}
func Fn20905(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, ai, E, aj, ak, al, am, b, F, an, ao, ap, G, aq, H, I int32
	var J, w, ar, as, K, c, L, N, at, au, av, aw, ax, g, l, q int32
	var ay, az, O, aA, aB, aC, d, x, P, Q, aD, aE, aF, r, y, aG int32
	var s, aH, aI, aJ, j, aK, z, R, S, T, e, A, U, h, V, B int32
	var W, C, X, Y, t, aL, aM, Z, aN, aO, aP, n, aa, aQ, aR, aS int32
	var ab, aT, aU, aV, aW, o, u, ac, aX, k, ad, ae, aY, aZ, a0, a1 int32
	var a2, i, p, v, a3, a4, af, a5, a6, a7, f, ag, ah, a8, a9, ba int32
	var bb, bc, bd int64
	D = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	bb = int64(*(*uint16)(unsafe.Add(a, uint32(ai)+16)))
	if int64(1)<<(uint(bb)%64)&-6148914691236517206 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(E)+16)))
	if 0 <= aj {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b = am
t:
	if b == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	if l1 == 1 {
		goto u
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if F != 0 {
		goto v
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if t&2 == 0 {
		goto i
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aL != 1 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = aM
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
b:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX + 1
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	ae = 514
	if ad&ae != ae {
		goto j
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if aY != 1 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	i = k
	p = aZ
k:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if v&2 == 0 {
		goto l
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if a3 != 1 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	f = a4
e:
	if p == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = ag + f
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(a8) <= uint32(ah) {
		goto w
	}
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	if f == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, ba+ag, p, f)
c:
	return
s:
	ak = Fn20083(m, l0, 36)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		b = ak
		goto t
	}
a:
	return
u:
	if F == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
		goto b
	}
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	if uint64(bc) <= uint64(bd+1) {
		goto x
	}
	H = 1
y:
	I = H + 1
z:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + w
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	as = 44
	*(*uint8)(unsafe.Add(a, uint32(J+ar))) = uint8(as)
	K = I - w
	if uint32(w) < uint32(K) {
		I = K
		goto z
	}
	goto b
x:
	G = Fn19938(m, b, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if G <= 0 {
		goto b
	}
	H = G
	goto y
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 0 < ac {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	goto b
g:
	aU = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aV == 0 {
		goto b
	}
	Fn19940(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = Fn19928(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		goto g
	}
	ab = Fn19932(m, y, base.I64_extend_i32_u(aQ<<2))
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ab != 0 {
		o = ab
		u = aa
		goto f
	}
	goto g
v:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	N = 514
	if L&N != N {
		goto n
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if at != 1 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = c
	l = au
o:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if q&2 == 0 {
		goto p
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if ay != 1 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = az
h:
	x = 0
	if l == x {
		r = x
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = P + d
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aD) <= uint32(Q) {
		goto C
	}
	if d == 0 {
		r = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	if d == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, aF+P, l, d)
r:
	r = d
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aG == r {
		goto D
	}
	s = b + 32
	if y != 0 {
		aa = s
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aI = Fn19928(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		goto g
	}
	j = Fn19930(m, base.I64_extend_i32_u(aH<<2+4))
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z < 2 {
		o = j
		u = s
		goto f
	}
	R = z - 1
	S = 7
	T = R & S
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(S) <= uint32(z-2) {
		goto E
	}
	W = D
F:
	C = j + W<<2
	X = T
G:
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	Y = X - 1
	if Y != 0 {
		C = C + 4
		X = Y
		goto G
	}
	o = j
	u = s
	goto f
n:
	if L&1 != 0 {
		g = c
		l = 0
		goto o
	}
	av = Fn19937(m, c, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = ax
	l = av
	goto o
p:
	if q&16 != 0 {
		goto H
	}
	if q&1 != 0 {
		d = 0
		goto h
	}
	aB = Fn20054(m, g, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = aB
	goto h
H:
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q&1024 == 0 {
		d = O
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	d = aA + O
	goto h
C:
	Fn19934(m, b, l, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto r
D:
	if y == 0 {
		goto b
	}
	aa = b + 32
	goto m
E:
	A = 0
	U = D
I:
	h = A + j
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h+28))) = e
	*(*int32)(unsafe.Add(a, uint32(h+24))) = e
	*(*int32)(unsafe.Add(a, uint32(h+20))) = e
	*(*int32)(unsafe.Add(a, uint32(h+16))) = e
	*(*int32)(unsafe.Add(a, uint32(h+12))) = e
	V = 8
	*(*int32)(unsafe.Add(a, uint32(h+V))) = e
	*(*int32)(unsafe.Add(a, uint32(h+4))) = e
	B = U + V
	if R&-8 != B {
		A = A + 32
		U = B
		goto I
	}
	if T == 0 {
		o = j
		u = s
		goto f
	}
	W = B
	goto F
i:
	if t&16 != 0 {
		goto J
	}
	if t&1 != 0 {
		n = 0
		goto d
	}
	aO = Fn20054(m, c, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = aO
	goto d
J:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t&1024 == 0 {
		n = Z
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aN + Z
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(o+ac<<2-4))) = r
	goto B
j:
	if ad&1 != 0 {
		i = k
		p = 0
		goto k
	}
	a0 = Fn19937(m, k, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = a2
	p = a0
	goto k
l:
	if v&16 != 0 {
		goto K
	}
	if v&1 != 0 {
		f = 0
		goto e
	}
	a6 = Fn20054(m, i, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	f = a6
	goto e
K:
	af = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if v&1024 == 0 {
		f = af
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	f = a5 + af
	goto e
w:
	Fn19934(m, b, p, f)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return
}
func Fn21698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aw, e, ax, ay, K, w, az, aA, aB, aC, L, aD, aE, x, N, O int32
	var aF, y, P, Q, aG, z, R, S, aH, A, T, U, aI, V, aJ, c int32
	var f, aK, W, X, Y, Z, aa, ab, B, g, aL, ac, aM, aN, aO, aP int32
	var i, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, n, j, ad, k, ae int32
	var C, o, a0, p, D, a1, af, a2, q, E, a3, ag, ah, F, ai, l int32
	var aj, a4, a5, a6, ak, a7, a8, a9, al, ba, bb, bc, bd, be, bf, r int32
	var am, s, bg, bh, an, bi, bj, G, bk, ao, ap, d, H, bl, bm, bn int32
	var bo, bp, bq, I, br, bs, aq, J, t, u, bt, bu, ar, bv, as, bw int32
	var bx, by, v, bz, bA, h, bB, at, bC, bD, bE, bF, bG, bH, bI, b int32
	var bJ, bK, au, av, bL, bM, bN int64
	aw = m.G0
	e = aw - 48
	m.G0 = e
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ax != 0 {
		goto n
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+488)))
	if ay&16 != 0 {
		goto o
	}
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if V != 0 {
		goto q
	}
r:
	c = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 4294967293 < uint32(f) {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	W = 4
	X = int32(uint32(f) >> 3)
	if uint32(X) <= uint32(W) {
		goto s
	}
	Y = X
t:
	if uint32(Y) <= uint32(f-aK) {
		goto g
	}
	Z = 128
	aa = int32(uint32(f) >> 1)
	if uint32(aa) <= uint32(Z) {
		goto u
	}
	ab = aa
v:
	if 4096 <= uint32(f) {
		goto w
	}
	B = ab
x:
	if uint32(-2-B) <= uint32(f) {
		goto y
	}
	g = B + f
z:
	if uint32(g) <= uint32(f) {
		goto g
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if aL&8 == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ac != 0 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, _consts[116]))
	if aO <= 0 {
		goto d
	}
B:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g
	Fn21522(m, l1, 8431813, e+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
d:
	i = 3
	aQ = Fn21971(m, l0+36, g)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ != 0 {
		b = i
		goto a
	}
	aS = Fn21971(m, l0+48, g)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS != 0 {
		b = i
		goto a
	}
	aU = Fn21971(m, l0+60, g)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU != 0 {
		b = i
		goto a
	}
	aW = Fn21971(m, l0+72, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		b = i
		goto a
	}
	aY = Fn21990(m, c, g)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY != 0 {
		b = i
		goto a
	}
g:
	n = l1 + 4
	j = 0
	if l1 == j {
		l = j
		goto c
	}
	if n == 0 {
		l = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = -1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad == k {
		l = j
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(ae) < uint32(k) {
		goto C
	}
	C = k
D:
	o = C + 1
	if uint32(o) < uint32(k) {
		goto E
	}
F:
	if o == 0 {
		l = j
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	q = a2
	E = 0
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a3 == 0 {
		ah = q
		F = E
		goto i
	}
	ag = E + 1
	if o != ag {
		q = q + 4
		E = ag
		goto G
	}
	aj = 0
H:
	if aj == 0 {
		goto I
	}
	a4 = 12
	*(*uint8)(unsafe.Add(a, uint32(l1)+1868)) = uint8(a4)
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1756)))
	a6 = a5 & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+1756)) = uint8(a6)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if ak != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(l1)+1580)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a8 != 0 {
		goto L
	}
M:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+2076))
	*(*int32)(unsafe.Add(a, uint32(l1)+2076)) = bf & -3
	r = l0 + 36
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(uint32(am) >> 6)
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(bg) <= uint32(s) {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(r)))
	an = bh + s<<3
	bJ = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(an))) = bJ | int64(1)<<(uint(base.I64_extend_i32_u(am))%64)
	bi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(bi) <= uint32(s) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
j:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bj + 1
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = bK + 1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if G == 0 {
		goto k
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(G)+4)))
	if bk&32 == 0 {
		goto k
	}
	d = G + 56
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if H == 0 {
		goto m
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if bl&32 == 0 {
		goto m
	}
	Fn21497(m, H, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
m:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	bo = bn | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(bo)
	au = *(*int64)(unsafe.Add(a, uint32(d)+40))
	av = au + 1
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = au
	if av == 9223372036854775807 {
		goto N
	}
O:
	*(*int64)(unsafe.Add(a, uint32(l1)+1528)) = -1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	bq = bp & 254
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(bq)
	I = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if I == 0 {
		goto h
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if br&32 == 0 {
		goto h
	}
	Fn21499(m, I, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aq == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if J == -1 {
		goto e
	}
	t = aq + 48
	u = int32(uint32(J) >> 6)
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if uint32(bt) <= uint32(u) {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = bu + u<<3
	bL = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = bL | int64(1)<<(uint(base.I64_extend_i32_u(J))%64)
	bv = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(bv) <= uint32(u) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
e:
	as = Fn21700(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	if as != 0 {
		goto P
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bM = *(*int64)(unsafe.Add(a, uint32(l1)+920))
	*(*int64)(unsafe.Add(a, uint32(v)+920)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+944))
	*(*int64)(unsafe.Add(a, uint32(v)+944)) = bN
	bz = *(*int32)(unsafe.Add(a, uint32(v)+1029))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	*(*int32)(unsafe.Add(a, uint32(v)+1029)) = bz&-1073741825 | bA&1073741824
	h = 0
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bB&8 == h {
		b = h
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if at != 0 {
		goto Q
	}
	bE = *(*int32)(unsafe.Add(a, _consts[116]))
	if bE <= 0 {
		b = h
		goto a
	}
R:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	Fn21522(m, l1, 8430462, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	b = h
a:
	m.G0 = e + 48
	return b
n:
	b = 7
	goto a
o:
	K = 11
	w = l0 + 16
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if az != 1 {
		b = K
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aA != 0 {
		goto S
	}
	L = 0
T:
	if L == 0 {
		b = K
		goto a
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+488)))
	aE = aD & 65519
	*(*uint16)(unsafe.Add(a, uint32(l0)+488)) = uint16(aE)
	x = l0 + 36
	N = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if N != 0 {
		goto U
	}
V:
	y = l0 + 48
	P = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if P != 0 {
		goto W
	}
X:
	z = l0 + 60
	R = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if R != 0 {
		goto Y
	}
Z:
	A = l0 + 72
	T = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if T != 0 {
		goto aa
	}
ab:
	goto p
S:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	L = base.B2i32(aC != 0)
	goto T
U:
	O = N << 3
	if O != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = -1
	goto V
ac:
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	base.MemoryFill(m, aF, int32(0), O)
	goto ad
W:
	Q = P << 3
	if Q != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = -1
	goto X
ae:
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	base.MemoryFill(m, aG, int32(0), Q)
	goto af
Y:
	S = R << 3
	if S != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = -1
	goto Z
ag:
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryFill(m, aH, int32(0), S)
	goto ah
aa:
	U = T << 3
	if U != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = -1
	goto ab
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	base.MemoryFill(m, aI, int32(0), U)
	goto aj
q:
	Fn21699(m, V)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
		goto r
	}
b:
	return 0
s:
	Y = W
	goto t
u:
	ab = Z
	goto v
w:
	B = 2048
	goto x
y:
	g = -2
	goto z
A:
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aM <= 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, _consts[116]))
	if 0 < aN {
		goto B
	}
	goto d
c:
	aj = l
	goto H
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad + ai
	*(*int32)(unsafe.Add(a, uint32(ah))) = l1
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	l = ai
	goto c
C:
	C = ae
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	p = a0 + C<<2 + 4
	D = o
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a1 == 0 {
		ah = p
		F = D
		goto i
	}
	af = D + 1
	if k != af {
		p = p + 4
		D = af
		goto ak
	}
	goto F
I:
	b = 3
	goto a
J:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(a7)
	goto K
L:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if a9&8 == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if al != 0 {
		goto al
	}
	bc = *(*int32)(unsafe.Add(a, _consts[116]))
	if bc <= 0 {
		goto f
	}
am:
	bd = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bd
	Fn21522(m, l1, 9006941, e+16)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto M
al:
	ba = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if ba <= 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, _consts[116]))
	if 0 < bb {
		goto am
	}
	goto f
an:
	*(*int64)(unsafe.Add(a, uint32(l1)+1528)) = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = 0
	goto h
k:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ao != 0 {
		goto ao
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ap == 0 {
		goto an
	}
	d = ap + 368
	goto l
ao:
	d = ao + 368
	goto l
N:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn21994(m, c, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
	b = as
	goto a
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if bC <= 0 {
		b = h
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[116]))
	if 0 < bD {
		goto R
	}
	b = h
	goto a
}
func Fn22295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, e, D, E, an, ao, F, G, ap, H, aq, ar, j, as, q, at int32
	var au, l, av, i, aw, I, J, ax, K, ay, az, n, aA, aB, L, aC int32
	var N, O, P, aD, r, s, o, k, aE, aF, t, aG, c, Q, b, aH int32
	var aI, aJ, aK, R, h, aL, S, aM, T, aN, U, V, u, v, W, aO int32
	var X, w, x, y, aP, aQ, aR, d, f, z, Y, Z, aS, aT, aU, aV int32
	var A, B, aW, aX, C, aa, ab, aY, aZ, a0, ac, a1, p, a2, a3, a4 int32
	var a5, ad, ae, a6, af, a7, ag, ah, ai, aj, ak, a8, a9, ba, al, bb int32
	var bc, bd, be, g int32
	_, _, _ = an, aq, bb
	am = m.G0
	e = am - 16
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	switch D {
	case 0:
		goto d
	case 1:
		goto i
	default:
	}
	F = 1
	G = D - F
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = G
	if G != F {
		goto d
	}
	Fn22234(m, l0, 9027338)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	H = 0
	aq = Fn22261(m, l0, l2, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	g = H
b:
	m.G0 = e + 16
	return g
d:
	j = l2 + 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+792))
	if uint32(as) < uint32(j) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	if q != 0 {
		goto j
	}
k:
	l = Fn22250(m, l0, j)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	if j != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+824)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+820)) = l
	i = l
n:
	Fn22254(m, l0, i, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if l2 == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	J = 768
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if ax&32 != 0 {
		goto o
	}
	K = base.B2i32(I&2048 == 0)
p:
	if K == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	az = Fn13342(m, ay, i, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = az
f:
	n = 0
	aA = Fn22261(m, l0, n, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		g = n
		goto b
	}
	L = l2 + i
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aC)
	N = Fn28022(m, i)
	a = m.M
	if 2 <= uint32(l2) {
		goto q
	}
r:
	Fn22234(m, l0, 8721880)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = n
	goto b
i:
	E = 0
	an = Fn22261(m, l0, l2, E)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		g = E
		goto b
	}
a:
	return 0
s:
	Fn22234(m, l0, 8397202)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = 0
	goto b
e:
	al = 0
	bb = Fn22261(m, l0, l2, al)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn22242(m, l0, 8397351)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	g = al
	goto b
j:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	if uint32(j) <= uint32(at) {
		i = q
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+820)) = 0
	Fn22247(m, l0, q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto k
l:
	base.MemoryFill(m, l, int32(0), j)
	goto m
o:
	K = base.B2i32(I&J != J)
	goto p
t:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(r)
	s = l2 - N - 2
	if r == 8 {
		goto u
	}
	o = 10
v:
	k = base.I32_div_u_s(s, o)
	if s != k*o {
		goto w
	}
	if 429496730 <= uint32(k) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	t = Fn22252(m, l0, k*10)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	if t == 0 {
		goto s
	}
	if uint32(o) <= uint32(s) {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if e == 0 {
		goto c
	}
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	y = Fn22251(m, l0, w, x, 1, 16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if y == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+212)) = y
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = aR | 32
	d = e
	f = y + x<<4
	z = x
	Y = 1
B:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z != 0 {
		goto C
	}
D:
	Fn22241(m, l0, 9027371)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	ah = d
	ai = f
	aj = z
E:
	ak = Y - 1
	if ak != 0 {
		d = ah
		f = ai
		z = aj
		Y = ak
		goto B
	}
	Fn22247(m, l0, w)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn22247(m, l0, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	g = 3
	goto b
q:
	O = N + i
	P = O + 1
	if uint32(P) <= uint32(L-2) {
		goto t
	}
	goto r
u:
	o = 6
	goto v
w:
	Fn22234(m, l0, 8737870)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = 0
	goto b
x:
	Fn22234(m, l0, 8751400)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	g = 0
	goto b
y:
	c = t
	Q = k
	b = O
F:
	if base.B2i32(r&255 != 8) == 0 {
		goto G
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	h = 8
	aL = R<<(uint(h)%32) | int32(uint32(R)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aL)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	aM = S<<(uint(h)%32) | int32(uint32(S)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(c+2))) = uint16(aM)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	aN = T<<(uint(h)%32) | int32(uint32(T)>>(uint(h)%32))
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(aN)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+8)))
	V = U<<(uint(h)%32) | int32(uint32(U)>>(uint(h)%32))
	u = b + 10
H:
	*(*uint16)(unsafe.Add(a, uint32(c+6))) = uint16(V)
	v = 8
	W = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	aO = W<<(uint(v)%32) | int32(uint32(W)>>(uint(v)%32))
	*(*uint16)(unsafe.Add(a, uint32(c+v))) = uint16(aO)
	X = Q - 1
	if X != 0 {
		c = c + 10
		Q = X
		b = u
		goto F
	}
	goto z
G:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint16)(unsafe.Add(a, uint32(c+2))) = uint16(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	V = aK
	u = b + 6
	goto H
A:
	Fn22243(m, l0, 8533741)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
I:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(aU)
	aV = Fn28022(m, Z)
	a = m.M
	A = aV + 1
	B = Fn22250(m, l0, A)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto J
	}
K:
	Fn22247(m, l0, w)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn22243(m, l0, 8397291)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto c
C:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS != 0 {
		goto I
	}
	goto D
L:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad
	ae = ad * 10
	if ae != 0 {
		goto M
	}
N:
	af = z + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+216)) = af
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a7 | 8192
	ag = 16
	ah = d + ag
	ai = f + ag
	aj = af
	goto E
J:
	if A != 0 {
		goto O
	}
P:
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < C {
		goto Q
	}
	Fn22232(m, l0, 8964452)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, B, aX, A)
	goto P
g:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	if p != 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn22247(m, l0, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto K
Q:
	if int64(uint64(base.I64_extend_i32_u(C)*10)>>32) == 0 {
		goto R
	}
	ac = 0
S:
	p = ac
	goto g
R:
	aa = C * 10
	if l0 == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ab == 0 {
		goto h
	}
	aY = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l0, aa)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	p = aY
	goto g
h:
	a0 = Fn28044(m, aa)
	a = m.M
	ac = a0
	goto S
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	base.MemoryCopy(m, p, a6, ae)
	goto N
}
func Fn22773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, v, w, x, aq, ar, as, at, y, e, au, av, z, aw, ax, ay int32
	var az, aA, aB, A, B, f, g, C, D, E, aC, aD, h, aE, aF, F int32
	var aG, aH, aI, aJ, aK, aL, G, H, aM, aN, I, i, j, J, K, L int32
	var aO, aP, k, aQ, aR, N, aS, aT, aU, aV, aW, aX, O, P, aY, aZ int32
	var Q, l, n, R, S, T, a0, a1, o, a2, a3, U, a4, a5, a6, a7 int32
	var a8, a9, V, W, ba, bb, X, p, q, bc, Y, Z, aa, bd, be, r int32
	var bf, bg, ab, bh, bi, bj, bk, bl, bm, ac, ad, bn, bo, ae, s, t int32
	var c, bp, u, af, ag, ah, ai, aj, bq, br, ak, bs, d, al, am, an int32
	var ao, bt, bu, ap int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l2)+16)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+48)))
	if (v|w)&65535 != 0 {
		e = w
		goto b
	}
	x = 0
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+80)))
	if aq != 0 {
		e = x
		goto b
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+112)))
	if ar != 0 {
		e = x
		goto b
	}
	as = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	y = as * at << 2
	f = y
	g = y
h:
	C = int32(*(*int16)(unsafe.Add(a, uint32(l2)+18)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+50)))
	if (C|D)&65535 != 0 {
		h = D
		goto d
	}
	E = 0
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+82)))
	if aC != 0 {
		h = E
		goto d
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+114)))
	if aD == 0 {
		goto i
	}
	h = E
d:
	aE = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = aE*aF<<15 | 4096
	aG = int32(*(*int16)(unsafe.Add(a, uint32(l2)+82)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aI = int32(*(*int16)(unsafe.Add(a, uint32(l2)+114)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	G = aG*aH*6967 + aI*aJ*-5906 + aK*base.I32_extend16_s(h)*-10426 + C*aL*29692
	H = 13
	i = (F - G) >> (uint(H) % 32)
	j = (G + F) >> (uint(H) % 32)
j:
	J = int32(*(*int16)(unsafe.Add(a, uint32(l2)+22)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+54)))
	if (J|K)&65535 != 0 {
		k = K
		goto e
	}
	L = 0
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+86)))
	if aO != 0 {
		k = L
		goto e
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+118)))
	if aP == 0 {
		goto k
	}
	k = L
e:
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(l2)+6)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = aQ*aR<<15 | 4096
	aS = int32(*(*int16)(unsafe.Add(a, uint32(l2)+86)))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(l2)+118)))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+236))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	O = aS*aT*6967 + aU*aV*-5906 + aW*base.I32_extend16_s(k)*-10426 + J*aX*29692
	P = 13
	l = (N - O) >> (uint(P) % 32)
	n = (N + O) >> (uint(P) % 32)
l:
	R = int32(*(*int16)(unsafe.Add(a, uint32(l2)+26)))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+58)))
	if (R|S)&65535 != 0 {
		o = S
		goto f
	}
	T = 0
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+90)))
	if a0 != 0 {
		o = T
		goto f
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+122)))
	if a1 == 0 {
		goto m
	}
	o = T
f:
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+10)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	U = a2*a3<<15 | 4096
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+90)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+122)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	V = a4*a5*6967 + a6*a7*-5906 + a8*base.I32_extend16_s(o)*-10426 + R*a9*29692
	W = 13
	p = (U - V) >> (uint(W) % 32)
	q = (V + U) >> (uint(W) % 32)
n:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l2)+30)))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+62)))
	if (Y|Z)&65535 != 0 {
		r = Z
		goto g
	}
	aa = 0
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+94)))
	if bd != 0 {
		r = aa
		goto g
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+126)))
	if be == 0 {
		goto o
	}
	r = aa
g:
	bf = int32(*(*int16)(unsafe.Add(a, uint32(l2)+14)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = bf*bg<<15 | 4096
	bh = int32(*(*int16)(unsafe.Add(a, uint32(l2)+94)))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+188))
	bj = int32(*(*int16)(unsafe.Add(a, uint32(l2)+126)))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = bh*bi*6967 + bj*bk*-5906 + bl*base.I32_extend16_s(r)*-10426 + Y*bm*29692
	ad = 13
	s = (ab - ac) >> (uint(ad) % 32)
	t = (ac + ab) >> (uint(ad) % 32)
p:
	c = bc + 128
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = bp + l4
	if j != 0 {
		goto a
	}
	if n != 0 {
		goto a
	}
	if q != 0 {
		goto a
	}
	if t != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(g+16)>>5)&1023))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(af)
	ak = af
q:
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(ak)
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d = bs + l4
	if i != 0 {
		goto c
	}
	if l != 0 {
		goto c
	}
	if p != 0 {
		goto c
	}
	if s == 0 {
		goto r
	}
c:
	al = f<<15 + 524288
	am = s*-5906 + i*29692 + p*6967 + l*-10426
	an = 20
	ao = 1023
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(al+am)>>(uint(an)%32))&ao))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(al-am)>>(uint(an)%32))&ao))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bu)
	return
b:
	au = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	z = au*av<<15 | 4096
	aw = int32(*(*int16)(unsafe.Add(a, uint32(l2)+80)))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(l2)+112)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+224))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = aw*ax*6967 + ay*az*-5906 + aA*base.I32_extend16_s(e)*-10426 + v*aB*29692
	B = 13
	f = (z - A) >> (uint(B) % 32)
	g = (A + z) >> (uint(B) % 32)
	goto h
i:
	aM = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = aM * aN << 2
	i = I
	j = I
	goto j
k:
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l2)+6)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = aY * aZ << 2
	l = Q
	n = Q
	goto l
m:
	ba = int32(*(*int16)(unsafe.Add(a, uint32(l2)+10)))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = ba * bb << 2
	p = X
	q = X
	goto n
o:
	bn = int32(*(*int16)(unsafe.Add(a, uint32(l2)+14)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ae = bn * bo << 2
	s = ae
	t = ae
	goto p
a:
	ag = g<<15 + 524288
	ah = t*-5906 + j*29692 + q*6967 + n*-10426
	ai = 20
	aj = 1023
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(ag+ah)>>(uint(ai)%32))&aj))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(ag-ah)>>(uint(ai)%32))&aj))))
	ak = br
	goto q
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(f+16)>>5)&1023))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(ap)
	return
}
func Fn25152(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aT, s, l, t, Z, I, e, p, C, n, aa, aU, ab, ac, aV, ad int32
	var u, aW, ae, af, ag, ah, J, D, E, aX, ai, K, v, F, aY, q int32
	var w, r, G, h, L, aj, aZ, ak, al, a0, am, H, a1, an, ao, ap int32
	var aq, N, O, ar, a2, as, x, a3, at, au, P, a4, Q, R, a5, S int32
	var av, i, aw, ax, ay, o, T, az, a6, aA, a7, aB, aC, aD, b, f int32
	var g, aE, a8, aF, y, U, j, k, z, V, aG, a9, aH, aI, ba, aJ int32
	var W, bb, aK, aL, aM, aN, aO, aP, A, bc, aQ, d, aR, bd, X, Y int32
	var aS, B, be, bf, c int32
f:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	switch aT {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
	}
p:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = aC
	aD = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = aD
	goto f
r:
	return c
a:
	goto r
b:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>5))+uint32(_consts[118]))))
	if aE == 0 {
		c = b
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[119])))
	if int32(uint32(a8)>>(uint(g)%32))&1 == 0 {
		c = b
		goto a
	}
	if b&2096897 == 3841 {
		goto h
	}
	if f == l {
		c = b
		goto a
	}
	aF = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(y+U))))
	if uint32(j) < 204 {
		X = aF
		goto i
	}
	if j != 234 {
		goto s
	}
t:
	k = 65533
	z = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if z == V {
		d = k
		goto c
	}
	if 224 <= uint32(j) {
		goto u
	}
	aP = z
	A = j & 31
v:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(aP+y))))
	aQ = bc ^ -128
	if 63 < uint32(aQ&255) {
		d = k
		goto c
	}
	if 1023 < uint32(A) {
		goto w
	}
	if uint32(A) < 12 {
		goto x
	}
	d = aQ&255 | A<<6
c:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>5))+uint32(_consts[120]))))
	if aR == 0 {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[121])))
	X = int32(uint32(bd)>>(uint(d)%32)) & 1
i:
	Y = X
j:
	if Y == 0 {
		c = b
		goto a
	}
	if uint32(b) < 128 {
		B = -1
		goto e
	}
	if 2048 <= uint32(b) {
		goto h
	}
	B = -2
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = B + f
	be = Fn25149(m, l0, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto z
	}
	if be != 0 {
		goto f
	}
	c = -1
	goto a
g:
	b = 65533
	f = l
	g = n
	goto b
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = aA
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if aA != a7 {
		goto A
	}
	aB = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = aB
	goto f
o:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	at = int32(*(*int16)(unsafe.Add(a, uint32(l0)+408)))
	if at < 0 {
		goto C
	}
	au = at >> 5
D:
	if x == au {
		goto p
	}
	P = l0 + 404
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(P)+4)))
	if Q < 0 {
		goto E
	}
	R = Q >> 5
F:
	if uint32(R) <= uint32(x) {
		o = 65535
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if Q&2 != 0 {
		goto G
	}
	S = a5
H:
	av = S + x<<1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if i&63488 != 55296 {
		o = i
		goto d
	}
	if i&1024 == 0 {
		goto I
	}
	if x <= 0 {
		o = i
		goto d
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(av-2))))
	if ay&64512 != 55296 {
		o = i
		goto d
	}
	o = i + ay<<10 - 56613888
d:
	T = o
J:
	if uint32(T) < 65536 {
		goto K
	}
	az = 2
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = az + a6
	return T
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	if F == aY {
		aD = 0
		goto q
	}
	q = F + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = q
	w = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	r = int32(*(*int8)(unsafe.Add(a, uint32(w+F))))
	G = r & 255
	if 0 <= r {
		goto M
	}
	h = 65533
	L = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if q == L {
		c = h
		goto a
	}
	if 4294967264 <= uint32(r) {
		goto N
	}
	if uint32(r) < 4294967234 {
		c = h
		goto a
	}
	O = q
	ar = G & 31
O:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(O+w))))
	as = (a2 ^ -128) & 255
	if 63 < uint32(as) {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = O + 1
	return ar<<6 | as
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if s == l {
		goto P
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	Z = t + s
	I = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	if 0 <= l {
		goto k
	}
	if I != 0 {
		goto k
	}
	return -1
P:
	return -1
k:
	if 0 <= I {
		goto Q
	}
	e = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = e
	p = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	C = p & 255
	if 0 <= p {
		c = C
		goto a
	}
	n = 65533
	if e == l {
		goto g
	}
	if 4294967264 <= uint32(p) {
		goto R
	}
	if uint32(p) < 4294967234 {
		goto S
	}
	D = e
	E = C & 31
T:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D+t))))
	ai = (aX ^ -128) & 255
	if 63 < uint32(ai) {
		goto U
	}
	K = D + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = K
	v = E<<6 | ai
	if 1023 < uint32(E) {
		goto V
	}
	if uint32(v) < 192 {
		c = v
		goto a
	}
	b = v
	f = K
	g = v
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = s + 1
	return I
R:
	if uint32(p) <= 4294967279 {
		goto W
	}
	if 4294967284 < uint32(p) {
		goto X
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e+t))))
	aV = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ac)>>4))+uint32(_consts[122]))))
	ad = C - 240
	if int32(uint32(aV)>>(uint(ad)%32))&1 == 0 {
		goto Y
	}
	u = s + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = u
	if u == l {
		goto g
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(u+t))))
	ae = aW ^ -128
	if 63 < uint32(ae&255) {
		goto Z
	}
	af = ae
	ag = u
	ah = ac&63 | ad<<6
aa:
	J = ag + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = J
	if J == l {
		goto g
	}
	D = J
	E = af&255 | ah<<6
	goto T
W:
	aa = C & 15
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[123]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+t))))
	if int32(uint32(aU)>>(uint(int32(uint32(ab)>>5))%32))&1 != 0 {
		af = ab & 63
		ag = e
		ah = aa
		goto aa
	}
	b = 65533
	f = e
	g = n
	goto b
X:
	b = 65533
	f = e
	g = n
	goto b
Y:
	b = 65533
	f = e
	g = n
	goto b
Z:
	b = 65533
	f = u
	g = n
	goto b
S:
	b = 65533
	f = e
	g = n
	goto b
U:
	b = 65533
	f = D
	g = n
	goto b
V:
	b = v
	f = K
	g = int32(uint32(E)>>4) + 55232
	goto b
M:
	return G
N:
	if uint32(r) <= 4294967279 {
		goto ab
	}
	if 4294967284 < uint32(r) {
		c = h
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(q+w))))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(al)>>4))+uint32(_consts[122]))))
	am = G - 240
	if int32(uint32(a0)>>(uint(am)%32))&1 == 0 {
		c = h
		goto a
	}
	H = F + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = H
	if H == L {
		c = h
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(H+w))))
	an = a1 ^ -128
	if 63 < uint32(an&255) {
		c = h
		goto a
	}
	ao = an
	ap = H
	aq = al&63 | am<<6
ac:
	N = ap + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = N
	if N == L {
		c = h
		goto a
	}
	O = N
	ar = ao&255 | aq<<6
	goto O
ab:
	aj = G & 15
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[123]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q+w))))
	if int32(uint32(aZ)>>(uint(int32(uint32(ak)>>5))%32))&1 == 0 {
		c = h
		goto a
	}
	ao = ak & 63
	ap = q
	aq = aj
	goto ac
C:
	au = a3
	goto D
E:
	R = a4
	goto F
G:
	S = l0 + 410
	goto H
I:
	aw = x + 1
	if aw == R {
		o = i
		goto d
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(S+aw<<1))))
	if ax&64512 != 56320 {
		o = i
		goto d
	}
	T = i<<10 + ax - 56613888
	goto J
K:
	az = 1
	goto L
A:
	aB = 2
	goto B
h:
	if uint32(b) < 55296 {
		B = -3
		goto e
	}
	if uint32(b-1114112) < 4293910528 {
		B = 0
		goto e
	}
	if uint32(b) < 65536 {
		goto ad
	}
	aS = -4
ae:
	B = aS
	goto e
s:
	if uint32((j+28)&255) < 10 {
		X = aF
		goto i
	}
	goto t
u:
	if uint32(j) <= 239 {
		goto af
	}
	if 244 < uint32(j) {
		d = k
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(z+y))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aI)>>4))+uint32(_consts[122]))))
	aJ = j - 240
	if int32(uint32(ba)>>(uint(aJ)%32))&1 == 0 {
		d = k
		goto c
	}
	W = U + 2
	if W == V {
		d = k
		goto c
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(W+y))))
	aK = bb ^ -128
	if 63 < uint32(aK&255) {
		d = k
		goto c
	}
	aL = aK
	aM = W
	aN = aI&63 | aJ<<6
ag:
	aO = aM + 1
	if aO == V {
		d = k
		goto c
	}
	aP = aO
	A = aL&255 | aN<<6
	goto v
af:
	aG = j & 15
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[123]))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(z+y))))
	if int32(uint32(a9)>>(uint(int32(uint32(aH)>>5))%32))&1 == 0 {
		d = k
		goto c
	}
	aL = aH & 63
	aM = z
	aN = aG
	goto ag
w:
	d = int32(uint32(A)>>4) + 55232
	goto c
x:
	Y = 0
	goto j
y:
	Y = 0
	goto j
ad:
	aS = -3
	goto ae
z:
	return 0
}
func Fn26323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, av, aw, F, b3, ax, ay, b4, az, aA, aB, aC, R, n, o, t int32
	var g, p, aD, S, u, aE, v, w, h, aF, aG, T, aH, aI, U, aJ int32
	var aK, x, G, H, I, b5, J, b6, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var V, b, e, f, k, q, r, y, z, K, j, L, W, aT, aU, aV int32
	var c, l, b7, aW, aX, aY, aZ, a0, a1, X, a2, a3, Y, a4, a5, N int32
	var a6, a7, b8, a8, a9, ba, bb, bc, Z, b9, bd, aa, be, bf, ab, ca int32
	var bg, cb, ac, cc, bh, ad, bi, bj, ae, cd, bk, bl, af, ce, bm, cf int32
	var bn, bo, bp, bq, br, bs, bt, bu, bv, ag, cg, bw, bx, ah, by, ai int32
	var bz, bA, O, ch, bB, bC, bD, bE, bF, bG, bH, bI, aj, ci, bJ, bK int32
	var ak, bL, al, bM, bN, P, cj, bO, bP, bQ, am, bR, an, Q, ck, bS int32
	var cl, bT, d, bU, A, B, cm, cn, bV, bW, ao, co, ap, cp, bX, aq int32
	var cq, ar, cr, as, bY, bZ, b0, b1, b2, at, au, C, s, D, E int32
	_ = b6
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if av != 0 {
		goto q
	}
	aw = 64
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+56))
	ay = 0
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = b4 - az
	if ay < aA {
		goto s
	}
	aB = ay
t:
	if aB != 0 {
		goto u
	}
	aC = 0
v:
	R = aC
	n = az
	o = ax
	t = aA
	g = b3
	p = aw
e:
	if R == 0 {
		goto w
	}
	if uint32(g) < uint32(F) {
		goto x
	}
	C = n
	s = 0 - o
	D = g
	E = p
b:
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0 - s&(s>>31)
	return
q:
	aw = av
	goto r
s:
	aB = ax
	goto t
u:
	aC = 1
	goto v
f:
	V = aN
	b = aO
	e = aP
	f = aQ
	k = aR
	q = aS
g:
	if V == 0 {
		goto y
	}
	c = e - q
	if uint32(e-55204) <= 4294924443 {
		l = e&-128 | 64
		goto c
	}
	if uint32(e) < 12448 {
		l = 12400
		goto c
	}
	if uint32(e-19968) < 20902 {
		l = 30481
		goto c
	}
	if 44031 < uint32(e) {
		l = 49617
		goto c
	}
	l = e&65408 | 64
c:
	if uint32(c - -64) <= 127 {
		goto z
	}
	if 21025 < uint32(c+10513) {
		goto h
	}
	if uint32(f) < 2 {
		goto h
	}
	if 0 <= c {
		goto A
	}
	X = 243
	a2 = -64 - c
	a3 = base.I32_div_u_s(a2, X)
	Y = a2 - a3*X
	if Y != 0 {
		goto B
	}
	a4 = 0
C:
	a5 = a4 - a3 + 80
	if Y == 0 {
		goto D
	}
	N = X - Y
	a6 = a5
E:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a6)
	if N < 20 {
		a7 = N
		goto i
	}
	a8 = N + 13
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a8)
	a9 = 2
	at = b + a9
	au = f - a9
j:
	V = 0
	b = at
	f = au
	q = l
	goto g
w:
	aD = (F - g) >> 1
	if t < aD {
		goto G
	}
	S = aD
H:
	if S <= 0 {
		x = n
		G = o
		H = g
		I = p
		goto d
	}
	u = n
	aE = S + 1
	v = g
	w = p
I:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if 12287 < uint32(h) {
		x = u
		G = h
		H = v
		I = w
		goto d
	}
	if uint32(h) <= 32 {
		goto J
	}
	aG = h - w
	if 127 < uint32(aG - -64) {
		x = u
		G = h
		H = v
		I = w
		goto d
	}
	T = h&16256 | 64
	aH = aG - 112
K:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aH)
	aI = v + 2
	U = 1
	aJ = u + U
	aK = aE - U
	if U < aK {
		u = aJ
		aE = aK
		v = aI
		w = T
		goto I
	}
	x = aJ
	G = h
	H = aI
	I = T
d:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aN = 0
	aO = x
	aP = G
	aQ = b5 - x
	aR = H
	aS = I
	goto f
G:
	S = t
	goto H
J:
	if h != 32 {
		goto L
	}
	aF = w
M:
	T = aF
	aH = h
	goto K
L:
	aF = 64
	goto M
x:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	b6 = base.B2i32(J&64512 == 56320)
	if J&64512 == 56320 {
		goto N
	}
	aL = o
O:
	if J&64512 == 56320 {
		goto P
	}
	aM = 0
Q:
	aN = 1
	aO = n
	aP = aL
	aQ = t
	aR = g + aM
	aS = p
	goto f
N:
	aL = J + o<<10 - 56613888
	goto O
P:
	aM = 2
	goto Q
R:
	V = 1
	b = r
	e = j
	f = y
	k = aV
	q = K
	goto g
S:
	R = 0
	n = aY
	o = e
	t = aX
	g = k
	p = l
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	C = bZ
	s = b0
	D = b1
	E = b2
	goto b
T:
	bZ = aU
	b0 = j
	b1 = W
	b2 = L
	goto k
y:
	if uint32(F) <= uint32(k) {
		C = b
		s = e
		D = k
		E = q
		goto b
	}
	if f <= 0 {
		bZ = b
		b0 = e
		b1 = k
		b2 = q
		goto k
	}
	r = b
	y = f
	z = k
	K = q
U:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if 32 < uint32(j) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(j)
	if j != 32 {
		goto W
	}
	L = K
X:
	W = z + 2
	if uint32(W) < uint32(F) {
		goto Y
	}
	C = r + 1
	s = j
	D = z + 2
	E = L
	goto b
V:
	aV = z + 2
	if j&64512 != 55296 {
		goto R
	}
	R = 1
	n = r
	o = j
	t = y
	g = aV
	p = K
	goto e
W:
	L = 64
	goto X
Y:
	aT = 1
	aU = r + aT
	if y < 2 {
		goto T
	}
	r = aU
	y = y - aT
	z = W
	K = L
	goto U
z:
	b7 = c - 112
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b7)
	aW = 1
	aX = f - aW
	aY = b + aW
	if e < 12288 {
		goto S
	}
	at = aY
	au = aX
	goto j
h:
	if -64 <= c {
		goto Z
	}
	if 4294956783 <= uint32(c) {
		goto aa
	}
	if 4294779636 <= uint32(c) {
		goto ab
	}
	bK = -187660 - c
	ak = 243
	bL = base.I32_div_u_s(bK, ak)
	al = bK - bL*ak
	bM = 0
	bN = bL + base.B2i32(al != bM)
	if al != 0 {
		goto ac
	}
	P = bM
ad:
	if 20 <= uint32(P) {
		goto ae
	}
	cj = int32(*(*int8)(unsafe.Add(a, uint32(P)+uint32(_consts[124]))))
	bO = cj
af:
	bP = 243
	bQ = base.I32_div_u_s(bN, bP)
	am = bN - bQ*bP
	if am != 0 {
		goto ag
	}
	bR = 0
ah:
	an = bR - bQ
	if am != 0 {
		goto ai
	}
	Q = 0
aj:
	if 20 <= uint32(Q) {
		goto ak
	}
	ck = int32(*(*int8)(unsafe.Add(a, uint32(Q)+uint32(_consts[124]))))
	bS = ck
al:
	if -223 <= an {
		goto am
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(an)+uint32(_consts[125]))))
	bT = cl
an:
	d = bO | bS<<8 | bT<<16 | 553648128
a:
	bU = d >> 24
	if 67108864 <= uint32(d) {
		goto ao
	}
	A = bU
ap:
	if A <= f {
		goto aq
	}
	bW = i + 76
	ao = A - f
	switch ao - 1 {
	case 0:
		bX = bW
		goto l
	case 1:
		ap = bW
		goto m
	case 2:
		goto ar
	default:
	}
as:
	*(*uint8)(unsafe.Add(a, uint32(i)+63)) = uint8(ao)
	aq = d >> (uint(ao<<3) % 32)
	switch f - 1 {
	case 0:
		as = b
		goto n
	case 1:
		ar = b
		goto o
	case 2:
		goto at
	default:
		bY = b
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	C = bY
	s = e
	D = k
	E = l
	goto b
i:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[124]))))
	a8 = b8
	goto F
D:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a5)
	a7 = 0
	goto i
A:
	aZ = c + -64
	a0 = 243
	a1 = base.I32_div_s(base.I32_extend16_s(aZ), a0)
	N = base.I32_extend16_s(aZ - a1*a0)
	a6 = (a1 + 208) & 65535
	goto E
B:
	a4 = -1
	goto C
Z:
	if c <= 10512 {
		goto av
	}
	if uint32(c) <= 187659 {
		goto aw
	}
	ad = c - 187660
	bi = 243
	bj = base.I32_div_u_s(ad, bi)
	ae = ad - bj*bi
	if 20 <= uint32(ae) {
		goto ax
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(ae)+uint32(_consts[124]))))
	bk = cd
ay:
	bl = base.I32_div_u_s(ad, int32(59049))
	af = base.I32_rem_u_s(bj, int32(243))
	if 20 <= uint32(af) {
		goto az
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(af)+uint32(_consts[124]))))
	bm = ce
aA:
	if 1368640 <= uint32(c) {
		goto aB
	}
	cf = int32(*(*int8)(unsafe.Add(a, uint32(bl)+uint32(_consts[124]))))
	bn = cf
aC:
	d = bk | bm<<8 | bn<<16 | -33554432
	goto a
av:
	ba = c + -64
	bb = 243
	bc = base.I32_div_s(base.I32_extend16_s(ba), bb)
	Z = base.I32_extend16_s(ba - bc*bb)
	if 20 <= Z {
		goto aD
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(Z)+uint32(_consts[124]))))
	bd = b9
aE:
	d = bd | (bc&65535<<8 + 53248) | 33554432
	goto a
aD:
	bd = Z + 13
	goto aE
aw:
	aa = c - 10513
	be = 243
	bf = base.I32_div_u_s(aa, be)
	ab = aa - bf*be
	if 20 <= uint32(ab) {
		goto aF
	}
	ca = int32(*(*int8)(unsafe.Add(a, uint32(ab)+uint32(_consts[124]))))
	bg = ca
aG:
	cb = base.I32_div_u_s(aa, int32(59049))
	ac = base.I32_rem_u_s(bf&65535, int32(243))
	if 20 <= uint32(ac) {
		goto aH
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(ac)+uint32(_consts[124]))))
	bh = cc
aI:
	d = bg | (cb<<16 + 16449536) | bh<<8 | 50331648
	goto a
aF:
	bg = ab + 13
	goto aG
aH:
	bh = ac + 13
	goto aI
ax:
	bk = ae + 13
	goto ay
az:
	bm = af + 13
	goto aA
aB:
	bn = bl + 13
	goto aC
aa:
	bo = -64 - c
	bp = 65535
	bq = 243
	br = base.I32_div_u_s(bo&bp, bq)
	bs = bo - br*bq
	bt = bs & bp
	if bt != 0 {
		goto aJ
	}
	bu = 0
aK:
	if bt != 0 {
		goto aL
	}
	bv = 0
aM:
	ag = bv & 65535
	if 20 <= uint32(ag) {
		goto aN
	}
	cg = int32(*(*int8)(unsafe.Add(a, uint32(ag)+uint32(_consts[124]))))
	bw = cg
aO:
	d = bw | ((bu-br)<<8 + 20480) | 33554432
	goto a
aJ:
	bu = -1
	goto aK
aL:
	bv = 243 - bs
	goto aM
aN:
	bw = ag + 13
	goto aO
ab:
	bx = -10513 - c
	ah = 243
	by = base.I32_div_u_s(bx, ah)
	ai = bx - by*ah
	bz = 0
	bA = by + base.B2i32(ai != bz)
	if ai != 0 {
		goto aP
	}
	O = bz
aQ:
	if 20 <= uint32(O) {
		goto aR
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[124]))))
	bB = ch
aS:
	bC = 65535
	bD = 243
	bE = base.I32_div_u_s(bA&bC, bD)
	bF = bA - bE*bD
	bG = bF & bC
	if bG != 0 {
		goto aT
	}
	bH = 0
aU:
	if bG != 0 {
		goto aV
	}
	bI = 0
aW:
	aj = bI & 65535
	if 20 <= uint32(aj) {
		goto aX
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(aj)+uint32(_consts[124]))))
	bJ = ci
aY:
	d = bB | ((bH-bE)<<16 + 2424832) | bJ<<8 | 50331648
	goto a
aP:
	O = ah - ai
	goto aQ
aR:
	bB = O + 13
	goto aS
aT:
	bH = -1
	goto aU
aV:
	bI = 243 - bF
	goto aW
aX:
	bJ = aj + 13
	goto aY
ac:
	P = ak - al
	goto ad
ae:
	bO = P + 13
	goto af
ag:
	bR = -1
	goto ah
ai:
	Q = 243 - am
	goto aj
ak:
	bS = Q + 13
	goto al
am:
	bT = an + 256
	goto an
ao:
	A = 4
	goto ap
aq:
	switch A - 3 {
	case 0:
		B = b
		goto p
	case 1:
		goto aZ
	default:
		bV = b
	}
a0:
	at = bV
	au = f - A
	goto j
p:
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(d)
	cm = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(cm)
	cn = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cn)
	bV = B + 3
	goto a0
aZ:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bU)
	B = b + 1
	goto p
l:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(d)
	goto as
m:
	cp = int32(uint32(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(cp)
	bX = ap + 1
	goto l
ar:
	co = int32(uint32(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(i)+76)) = uint8(co)
	ap = i + 77
	goto m
n:
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(aq)
	bY = as + 1
	goto au
o:
	cr = int32(uint32(aq) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cr)
	as = ar + 1
	goto n
at:
	cq = int32(uint32(aq) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cq)
	ar = b + 1
	goto o
}
func Fn26576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ar, cN, b, cO, cP, cQ, C, j, k, as, W, at, D, bu, au, av int32
	var E, bv, bw, bx, by, aw, ax, ay, X, az, aA, d, bz, cR, aB, aC int32
	var aD, cS, bA, cT, bB, aE, bC, aF, Y, cU, F, G, bD, aG, bE, aH int32
	var Z, cV, H, I, bF, aI, bG, aJ, aa, cW, v, l, ab, bH, bI, J int32
	var aK, c, e, n, bJ, bK, bL, w, bM, cX, cY, bN, ac, K, aL, x int32
	var cZ, L, aM, bO, bP, bQ, y, bR, c0, c1, bS, ad, N, aN, aO, aP int32
	var bT, aQ, aR, aS, aT, aU, aV, bU, ae, aW, aX, bV, bW, bX, aY, aZ int32
	var bY, bZ, b0, a0, a1, a2, af, a3, z, o, p, q, r, f, g, h int32
	var c2, a4, b1, b2, a5, b3, ag, c3, a6, c4, b4, b5, b6, ah, a7, a8 int32
	var b7, b8, a9, ba, b9, ca, cb, ai, bb, cc, c5, cd, bc, bd, ce, cf int32
	var be, cg, ch, ci, aj, bf, ak, cj, bg, ck, bh, cl, c6, cm, c7, al int32
	var c8, c9, cn, A, co, da, cp, db, O, cq, dc, bi, bj, dd, cr, bk int32
	var cs, bl, am, de, P, Q, ct, bm, cu, bn, an, df, R, S, cv, bo int32
	var cw, bp, ao, dg, s, B, cx, i, cy, bq, T, cz, cA, cB, t, dh int32
	var cC, di, dj, cD, U, cE, ap, cF, cG, dk, dl, br, aq, cH, cI, dm int32
	var cJ, cK, bs, bt, cL, u, dn, cM, V int32
	ar = 0
	cN = m.G0
	b = cN - 368
	m.G0 = b
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	C = ar
	j = b + 208
	k = b + 288
	as = ar
	W = ar
	at = cO + (l0 + cP + cQ<<16)
w:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if 12 <= uint32(as&65535) {
		goto x
	}
	if 191 < uint32(D&255) {
		goto y
	}
	au = int32(uint32(D&240) >> 4)
z:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(au)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(C)
	av = C + au
	E = D & 15
	if 11 < uint32(E) {
		goto A
	}
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(E)
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(av)
	bw = 4
	aw = av + E
	ax = j + bw
	ay = E
	X = W + 2
	az = k + bw
i:
	aA = at + 1
	if uint32(X&65535) < 32 {
		C = aw
		j = ax
		k = az
		as = ay
		W = X
		at = aA
		goto w
	}
	if l4 != 0 {
		goto B
	}
	if l3 < l2 {
		V = 1
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l5)))
	co = l0 + 18
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	db = base.B2i32(l6 == 2)
	O = l2
C:
	cq = O << 1 & 62
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(cq+(b+288)))))
	bi = aA + dc
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(b+208+cq))))
	if l6&-3 == 0 {
		s = bj
		B = bi
		goto e
	}
	if 60 <= uint32(cp) {
		goto D
	}
E:
	if bj&65535 == 0 {
		goto F
	}
	cr = bj
	bk = bi
G:
	cs = 1
	bl = bk + cs
	am = cr - cs
	de = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if de == 59 {
		P = am
		Q = bl
		goto j
	}
	if am&65535 != 0 {
		cr = am
		bk = bl
		goto G
	}
	P = am
	Q = bl
j:
	if l6 < 2 {
		s = P
		B = Q
		goto e
	}
	if P&65535 == 0 {
		goto H
	}
	ct = P
	bm = Q
I:
	cu = 1
	bn = bm + cu
	an = ct - cu
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if df == 59 {
		R = an
		S = bn
		goto k
	}
	if an&65535 != 0 {
		ct = an
		bm = bn
		goto I
	}
	R = an
	S = bn
k:
	if l6 == 2 {
		s = R
		B = S
		goto e
	}
	if R&65535 == 0 {
		goto J
	}
	cv = R
	bo = S
K:
	cw = 1
	bp = bo + cw
	ao = cv - cw
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if dg == 59 {
		s = ao
		B = bp
		goto e
	}
	if ao&65535 != 0 {
		cv = ao
		bo = bp
		goto K
	}
	s = ao
	B = bp
e:
	if s&65535 == 0 {
		u = A
		goto b
	}
	cx = s
	i = A
	cy = B
L:
	bq = cx
	T = cy
M:
	cz = 1
	cA = T + cz
	cB = bq - cz
	t = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32(cp) <= uint32(t) {
		goto N
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(co+t<<1))))
	if cC == 65534 {
		goto O
	}
	U = cB
	cE = cC
	ap = cA
P:
	cF = 65535
	cG = cE & cF
	if cG != cF {
		goto Q
	}
	if t != 59 {
		goto R
	}
	if db&base.B2i32(i == A) == 0 {
		u = i
		goto b
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if dl != 65535 {
		goto S
	}
	if U&65535 != 0 {
		bq = U
		T = ap
		goto M
	}
	u = A
b:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dn != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = O
	V = 0
f:
	m.G0 = b + 368
	return V
y:
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(C)
	bx = D&63 + 12
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bx)
	by = 2
	aw = C + bx
	ax = j + by
	ay = 0
	X = W + 1
	az = k + by
	goto i
x:
	bu = 4
	au = as<<(uint(bu)%32)&48 | int32(uint32(D&240)>>(uint(bu)%32)) + 12
	goto z
A:
	bv = 2
	aw = av
	ax = j + bv
	ay = E
	X = W + 1
	az = k + bv
	goto i
B:
	if l2 <= l3 {
		goto T
	}
U:
	V = 1
	goto f
V:
	V = 0
	goto f
T:
	d = l2
W:
	bz = d << 1 & 62
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(bz+(b+288)))))
	aB = aA + cR
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b+208+bz))))
	aD = 200
	cS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if l6&-3 == 0 {
		v = aB
		l = aC
		goto c
	}
	if uint32(bA&65535) < 60 {
		goto l
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if cT == 65535 {
		goto l
	}
	f = b
	g = aD
	h = 0
a:
	if g&65535 != 0 {
		goto X
	}
Y:
	a4 = h & 65535
	if l6 != 2 {
		al = a4
		goto m
	}
	if a4 != 0 {
		al = a4
		goto m
	}
	if d < 64976 {
		goto n
	}
	b1 = 30
	if uint32(d) < 65008 {
		ag = b1
		goto h
	}
	if 1114111 < uint32(d) {
		goto n
	}
	b2 = 65534
	if d&b2 == b2 {
		ag = b1
		goto h
	}
n:
	a5 = Fn26108(m, d)
	a = m.M
	if a5 == 18 {
		goto Z
	}
	if 32 < uint32(a5) {
		a6 = 8641315
		goto aa
	}
	ag = a5
h:
	c3 = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[126])))
	a6 = c3
aa:
	c4 = 60
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c4)
	b4 = b + 1
	b5 = 199
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if b6 != 0 {
		goto ab
	}
	ai = b4
	bb = b5
	cc = 3
ac:
	if bb&65535 != 0 {
		goto ad
	}
	bc = ai
	bd = 0
ae:
	if d != 0 {
		goto af
	}
	aj = 4
ag:
	if bd&65535 == 0 {
		goto o
	}
	bf = d
	ak = aj
	cj = bd
ah:
	bg = bf & 15
	if uint32(bg) < 10 {
		goto ai
	}
	ck = bg + 55
aj:
	*(*uint8)(unsafe.Add(a, uint32(ak+(bc-1)))) = uint8(ck)
	bh = cj - 1
	cl = bf >> 4
	if base.B2i32(cl == 0)&base.B2i32(ak < 2) != 0 {
		goto ak
	}
	if bh&65535 != 0 {
		bf = cl
		ak = ak - 1
		cj = bh
		goto ah
	}
ak:
	if bh&65535 == 0 {
		goto o
	}
	c6 = 62
	*(*uint8)(unsafe.Add(a, uint32(bc+aj))) = uint8(c6)
o:
	cm = (aj + cc) & 65535
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b+cm))) = uint8(c7)
	al = cm
m:
	if al != 0 {
		goto al
	}
am:
	cn = d + 1
	if l3+1 != cn {
		d = cn
		goto W
	}
	goto U
c:
	if l&65535 == 0 {
		goto an
	}
	ab = l0 + 18
	bH = l0 + cS
	bI = bA & 65535
	J = v
	aK = l
	c = b
	e = aD
	n = 0
ao:
	bJ = 1
	bK = J + bJ
	bL = aK - bJ
	w = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if uint32(bI) <= uint32(w) {
		goto ap
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(ab+w<<1))))
	if bM == 65534 {
		goto aq
	}
	ac = bK
	K = bL
	aL = bM
ar:
	if aL != 65535 {
		goto as
	}
	if w != 59 {
		goto at
	}
	if l6 != 2 {
		f = c
		g = e
		h = n
		goto a
	}
	if n&65535 != 0 {
		f = c
		g = e
		h = n
		goto a
	}
	x = 0
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if cZ != 65535 {
		f = c
		g = e
		h = x
		goto a
	}
	if K&65535 == 0 {
		f = c
		g = e
		h = x
		goto a
	}
	L = ac
	aM = K
au:
	bO = 1
	bP = L + bO
	bQ = aM - bO
	y = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if uint32(bI) <= uint32(y) {
		goto av
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(ab+y<<1))))
	if bR == 65534 {
		goto aw
	}
	ad = bP
	N = bQ
	aN = bR
ax:
	if aN != 65535 {
		goto ay
	}
	if y != 59 {
		goto az
	}
	if N&65535 != 0 {
		L = ad
		aM = N
		goto au
	}
	f = c
	g = e
	h = x
	goto a
l:
	if aC == 0 {
		goto aA
	}
	bB = aC
	aE = aB
aB:
	bC = 1
	aF = aE + bC
	Y = bB - bC
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if cU == 59 {
		F = aF
		G = Y
		goto p
	}
	if Y&65535 != 0 {
		bB = Y
		aE = aF
		goto aB
	}
	F = aF
	G = Y
p:
	if l6 < 2 {
		v = F
		l = G
		goto c
	}
	if G&65535 == 0 {
		goto aC
	}
	bD = G
	aG = F
aD:
	bE = 1
	aH = aG + bE
	Z = bD - bE
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if cV == 59 {
		H = aH
		I = Z
		goto q
	}
	if Z&65535 != 0 {
		bD = Z
		aG = aH
		goto aD
	}
	H = aH
	I = Z
q:
	if l6 == 2 {
		v = H
		l = I
		goto c
	}
	if I&65535 == 0 {
		goto aE
	}
	bF = I
	aI = H
aF:
	bG = 1
	aJ = aI + bG
	aa = bF - bG
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if cW == 59 {
		v = aJ
		l = aa
		goto c
	}
	if aa&65535 != 0 {
		bF = aa
		aI = aJ
		goto aF
	}
	v = aJ
	l = aa
	goto c
aA:
	F = aB
	G = 0
	goto p
aC:
	H = F
	I = 0
	goto q
aE:
	v = H
	l = 0
	goto c
an:
	f = b
	g = aD
	h = 0
	goto a
aG:
	f = p
	g = q
	h = r
	goto a
d:
	if o&65535 != 0 {
		J = z
		aK = o
		c = p
		e = q
		n = r
		goto ao
	}
	goto aG
r:
	if a2 == 59 {
		f = c
		g = e
		h = af
		goto a
	}
	if e&65535 == 0 {
		goto aH
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(a2)
	a3 = 1
	z = a0
	o = a1
	p = c + a3
	q = e - a3
	r = af + a3
	goto d
ap:
	a0 = bK
	a1 = bL
	a2 = w
	af = n
	goto r
aq:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(ab+w<<9+cX<<1))))
	bN = 2
	ac = J + bN
	K = aK - bN
	aL = cY
	goto ar
s:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(bH+aV))))
	if bU == 0 {
		z = aS
		o = aT
		p = c
		q = e
		r = aU
		goto d
	}
	ae = c
	aW = e
	aX = aV + (bH + 1)
	bV = aU
	bW = bU
aI:
	if aW&65535 != 0 {
		goto aJ
	}
	aY = ae
	aZ = 0
aK:
	bY = 1
	bZ = bV + bY
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if b0 != 0 {
		ae = aY
		aW = aZ
		aX = aX + bY
		bV = bZ
		bW = b0
		goto aI
	}
	z = aS
	o = aT
	p = aY
	q = aZ
	r = bZ
	goto d
as:
	aS = ac
	aT = K
	aU = n
	aV = aL
	goto s
t:
	if e&65535 == 0 {
		goto aL
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bT)
	aR = 1
	z = aO
	o = aP
	p = c + aR
	q = e - aR
	r = aQ + aR
	goto d
at:
	aO = ac
	aP = K
	bT = w
	aQ = n
	goto t
av:
	a0 = bP
	a1 = bQ
	a2 = y
	af = x
	goto r
aw:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(ab+y<<9+c0<<1))))
	bS = 2
	ad = L + bS
	N = aM - bS
	aN = c1
	goto ax
ay:
	aS = ad
	aT = N
	aU = x
	aV = aN
	goto s
az:
	aO = ad
	aP = N
	bT = y
	aQ = x
	goto t
aL:
	z = aO
	o = aP
	p = c
	q = 0
	r = aQ + 1
	goto d
aJ:
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bW)
	bX = 1
	aY = ae + bX
	aZ = aW - bX
	goto aK
aH:
	z = a0
	o = a1
	p = c
	q = 0
	r = af + 1
	goto d
X:
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(c2)
	goto Y
Z:
	if d&-1024 == 55296 {
		goto aM
	}
	b3 = 32
aN:
	ag = b3
	goto h
aM:
	b3 = 31
	goto aN
ab:
	ah = b4
	a7 = b5
	a8 = 1
	b7 = b6
aO:
	if a7&65535 != 0 {
		goto aP
	}
	a9 = ah
	ba = 0
aQ:
	b9 = 1
	ca = a8 + b9
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a6+ca&65535-b9))))
	if cb != 0 {
		ah = a9
		a7 = ba
		a8 = ca
		b7 = cb
		goto aO
	}
	ai = a9
	bb = ba
	cc = a8 + 3
	goto ac
aP:
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(b7)
	b8 = 1
	a9 = ah + b8
	ba = a7 - b8
	goto aQ
ad:
	c5 = 45
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(c5)
	cd = 1
	bc = ai + cd
	bd = bb - cd
	goto ae
af:
	ce = 0
	cf = d
aR:
	be = ce + 1
	cg = cf >> 4
	if cg != 0 {
		ce = be
		cf = cg
		goto aR
	}
	ch = 4
	if uint32(be) <= uint32(ch) {
		goto aS
	}
	ci = be
aT:
	aj = ci
	goto ag
aS:
	ci = ch
	goto aT
ai:
	ck = bg | 48
	goto aj
al:
	c8 = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l5, d, l6, b, al)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto aU
	}
	if c8 == 0 {
		goto V
	}
	goto am
aU:
	return 0
aV:
	V = cM
	goto f
g:
	cM = 1
	if l3 != O {
		O = O + cM
		goto C
	}
	goto aV
D:
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	if dd != 65535 {
		u = A
		goto b
	}
	goto E
F:
	P = 0
	Q = bi
	goto j
H:
	R = 0
	S = Q
	goto k
J:
	s = 0
	B = S
	goto e
aW:
	u = bs
	goto b
u:
	if bt&65535 != 0 {
		cx = bt
		i = bs
		cy = cL
		goto L
	}
	goto aW
v:
	bs = i + 1
	bt = cJ
	cL = cK
	goto u
Q:
	br = cG + (l0 + da)
	aq = i
aX:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cH == 0 {
		bs = aq
		bt = U
		cL = ap
		goto u
	}
	cI = 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if dm == cH {
		br = br + cI
		aq = aq + cI
		goto aX
	}
	goto g
N:
	if t == 59 {
		u = i
		goto b
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t != dh {
		goto g
	}
	cJ = cB
	cK = cA
	goto v
O:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(co+t<<9+di<<1))))
	cD = 2
	U = bq - cD
	cE = dj
	ap = T + cD
	goto P
R:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == dk {
		cJ = U
		cK = ap
		goto v
	}
	goto g
S:
	u = A
	goto b
}
func Fn27047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, aK, A, X, aL, d, Y, B, C, Z, D, aa, ab, k, aM, ac int32
	var t, E, F, ad, ae, af, l, u, G, g, H, b, I, v, ag, ah int32
	var n, w, J, K, L, h, N, x, aN, o, ai, aj, O, ak, aO, al int32
	var am, an, aP, aQ, P, y, aR, Q, R, ao, ap, aq, S, ar, aS, T int32
	var c, as, p, aT, U, V, at, f, au, aU, av, aw, q, aV, ax, z int32
	var ay, az, e, i, aA, W, aB, aC, aW, aX, r, aD, aE, j, aF, aG int32
	var aH, aI, aJ int32
	s = 0
	if l4 == s {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aK <= 0 {
		goto k
	}
	aJ = 0
l:
	return aJ
j:
	return 0
k:
	if l0 == 0 {
		goto d
	}
	if l1 < -1 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	if l3 == 0 {
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	return 0
e:
	if l1 == -1 {
		goto m
	}
	d = l1
n:
	if 2001 <= d {
		goto o
	}
	if d <= 0 {
		goto p
	}
	Y = d<<1 - 2
	B = d
	C = l0 + Y
	Z = l2 + Y
q:
	D = 2
	aa = Z - D
	ab = C - D
	k = B - 1
	if uint32(B) < uint32(D) {
		goto r
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aM&65535 != 45 {
		B = k
		C = ab
		Z = aa
		goto q
	}
r:
	ac = k + 1
	if ac < 2 {
		l = k
		u = s
		goto f
	}
	t = k
	E = ab
	F = aa
s:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if 128 <= uint32(ad) {
		goto t
	}
	if t <= l3 {
		goto u
	}
v:
	ae = 1
	af = 2
	if uint32(ae) < uint32(t) {
		t = t - ae
		E = E - af
		F = F - af
		goto s
	}
	l = k
	u = ac
f:
	if u < d {
		goto w
	}
	j = l
x:
	if l4 == 0 {
		goto a
	}
	if j < 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aF {
		goto a
	}
	if j < l3 {
		goto y
	}
	if l3 == j {
		goto z
	}
	aH = 15
A:
	aI = aH
B:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aI
a:
	aJ = j
	goto l
m:
	A = 0
C:
	X = A + 2
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0+A))))
	if aL != 0 {
		A = X
		goto C
	}
	d = (X - 2) >> 1
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 31
	return 0
p:
	l = d
	u = s
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 10
	return 0
u:
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(ad)
	goto v
w:
	G = 72
	g = l
	H = 128
	b = 1000000000
	I = u
	v = s
	ag = l
D:
	ah = 1
	n = ah
	w = 36
	J = v
	K = l0 + I<<(uint(ah)%32)
	L = I
E:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if uint32(h) <= 90 {
		goto F
	}
	if 122 < uint32(h) {
		goto g
	}
	N = h - 97
G:
	if 0 <= N {
		x = N
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 10
	return 0
H:
	j = V
	goto x
I:
	am = o - v
	an = 0
	if v != 0 {
		goto J
	}
	aQ = base.I32_div_s(am, int32(700))
	P = aQ
K:
	y = ag + 1
	aR = base.I32_div_s(P, y)
	Q = P + aR
	if 456 <= Q {
		goto L
	}
	S = Q
	ar = an
M:
	aS = base.I32_div_s(S*36, S+38)
	T = base.I32_div_s(o, y)
	if H^2147483647 < T {
		goto N
	}
	c = T + H
	if base.B2i32(c <= 1114111)&base.B2i32(c&-2048 != 55296) == 0 {
		goto O
	}
	as = T * y
	p = o - as
	aT = base.B2i32(65535 < uint32(c))
	if 65535 < uint32(c) {
		goto P
	}
	U = 1
Q:
	V = U + g
	if l2 == 0 {
		r = b
		goto b
	}
	if l3 < V {
		r = b
		goto b
	}
	if p <= b {
		goto R
	}
	if p-b <= 0 {
		goto S
	}
	f = b
	au = o - as - b + 1
T:
	if f < g {
		goto U
	}
	if 0 <= g {
		e = f
		i = b
		goto c
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l2+f<<1))))
	if av == 0 {
		e = f
		i = b
		goto c
	}
	aw = av
V:
	q = f + 1
	if aw&64512 != 55296 {
		z = q
		goto i
	}
	if q == g {
		z = q
		goto i
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l2+q<<1))))
	if aV&64512 == 56320 {
		goto W
	}
	ax = q
X:
	z = ax
i:
	ay = 1
	az = au - ay
	if ay < az {
		f = z
		au = az
		goto T
	}
	e = z
	i = b
c:
	if e < g {
		goto Y
	}
	if aT == 0 {
		goto Z
	}
aa:
	aC = l2 + e<<1
	aW = int32(uint32(c)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(aW)
	aX = c&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aC+2))) = uint16(aX)
	r = i
b:
	aD = 1
	aE = L + aD
	if aE < d {
		G = ar + aS
		g = V
		H = c
		b = r
		I = aE
		v = p + aD
		ag = y
		goto D
	}
	goto H
ab:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 12
	return 0
h:
	aN = base.I32_div_s(J^2147483647, n)
	if aN < x {
		goto ac
	}
	o = n*x + J
	ai = w + (0 - G)
	if G+26 <= w {
		goto ad
	}
	aj = ai
ae:
	if ai <= 0 {
		goto af
	}
	O = aj
ag:
	if x < O {
		goto I
	}
	ak = 36 - O
	aO = base.I32_div_u_s(int32(2147483647), ak)
	if aO < n {
		goto ah
	}
	al = L + 1
	if al < d {
		n = n * ak
		w = w + 36
		J = o
		K = K + 2
		L = al
		goto E
	}
	goto ab
F:
	if !(uint32(h) <= 57) {
		N = h - 65
		goto G
	}
	if uint32(h) < 48 {
		goto g
	}
	x = h - 22
	goto h
ac:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 12
	return 0
ad:
	aj = 26
	goto ae
af:
	O = 1
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 12
	return 0
J:
	aP = base.I32_div_s(am, int32(2))
	P = aP
	goto K
L:
	R = Q
	ao = an
ai:
	ap = ao + 36
	aq = base.I32_div_u_s(R, int32(35))
	if 15959 < uint32(R) {
		R = aq
		ao = ap
		goto ai
	}
	S = aq
	ar = ap
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 12
	return 0
O:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 12
	return 0
P:
	U = 2
	goto Q
R:
	if 65535 < uint32(c) {
		goto aj
	}
	at = b + 1
ak:
	e = p
	i = at
	goto c
aj:
	at = p
	goto ak
S:
	e = b
	i = b
	goto c
U:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l2+f<<1))))
	aw = aU
	goto V
W:
	ax = f + 2
	goto X
Z:
	*(*uint16)(unsafe.Add(a, uint32(l2+e<<1))) = uint16(c)
	r = i
	goto b
Y:
	aA = 1
	W = l2 + e<<(uint(aA)%32)
	aB = (g - e) << (uint(aA) % 32)
	if aB != 0 {
		goto al
	}
am:
	if 65535 < uint32(c) {
		goto aa
	}
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(c)
	r = i
	goto b
al:
	base.MemoryCopy(m, W+U<<1, W, aB)
	goto am
y:
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+j<<1))) = uint16(aG)
	if aF == -124 {
		aI = aG
		goto B
	}
	goto a
z:
	aH = -124
	goto A
}
func Fn27568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var H, I, aG, aH, c, e, J, K, L, r, g, aI, N, s, O, t int32
	var u, P, b, aJ, v, j, Q, w, R, d, f, S, k, l, n, T int32
	var x, U, y, V, W, X, Y, Z, o, aa, ab, z, A, ac, h, aK int32
	var p, aL, B, ad, aM, aN, ae, af, aO, aP, ag, ah, aQ, aR, ai, aj int32
	var C, D, ak, i, aS, q, aT, E, al, aU, aV, am, an, aW, aX, ao int32
	var ap, aY, aZ, aq, ar, F, as, G, at, au, av, aw, ax, ay, a0, az int32
	var aA, aB, a1, a2, aC, aD, aE, a3, a4, aF, a5, a6 int64
	H = 0
	if 1073741824 <= uint64(base.I64_extend_i32_u(l7)*base.I64_extend_i32_u(l6)) {
		goto c
	}
	if 4294967296 <= uint64(l5) {
		goto d
	}
	aA = 2
	if base.B2i32(uint64(base.I64_popcnt(l5)) < uint64(aA))&base.B2i32(uint64(aA) <= uint64(l5)) == 0 {
		goto e
	}
	if l7 != 0 {
		goto f
	}
	I = 0
g:
	if I == 0 {
		goto h
	}
	aG = base.I32_div_u_s(int32(33554431), l7)
	if 16777215 < uint32(l6) {
		goto a
	}
	if uint32(aG) < uint32(l6) {
		goto a
	}
	aH = base.I32_div_u_s(int32(33554431), l6)
	if uint64(l5) <= uint64(base.I64_extend_i32_u(aH)) {
		goto i
	}
a:
	*(*int32)(unsafe.Add(a, _consts[83])) = 48
	return -1
c:
	*(*int32)(unsafe.Add(a, _consts[83])) = 22
	return -1
d:
	*(*int32)(unsafe.Add(a, _consts[83])) = 22
	return -1
e:
	*(*int32)(unsafe.Add(a, _consts[83])) = 28
	return -1
f:
	I = l6
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[83])) = 28
	return -1
i:
	c = l6 << 7
	e = c * l7
	J = base.I32_wrap_i64(l5)
	K = c * J
	L = e + K
	if uint32(L) < uint32(e) {
		goto j
	}
	r = l6 << 8
	g = L + r - -64
	if uint32(g) <= uint32(r) {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(aI) < uint32(g) {
		goto l
	}
m:
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn27567(m, l1, l2, l3, l4, b, e)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	v = 7
	j = l7 << (uint(v) % 32)
	Q = j + J<<(uint(v)%32)
	w = l6 * Q
	R = 128
	d = b + e + K
	f = d + l6<<(uint(v)%32)
	S = -64
	aB = l5 - 1
	k = l6 << 5
	l = r + d
	n = H
	T = H
n:
	x = w
	U = k
	y = n
o:
	V = x + b
	W = y + b
	a1 = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(V))) = a1
	X = 8
	a2 = *(*int64)(unsafe.Add(a, uint32(W+X)))
	*(*int64)(unsafe.Add(a, uint32(V+X))) = a2
	Y = 16
	Z = U - 4
	if Z != 0 {
		x = x + Y
		U = Z
		y = y + Y
		goto o
	}
	o = b
	aC = 0
p:
	aa = 0
	ab = base.B2i32(c == aa)
	if ab == aa {
		goto q
	}
r:
	Fn27569(m, d, f, l, l6)
	a = m.M
	if ab == 0 {
		goto s
	}
t:
	Fn27569(m, f, d, l, l6)
	a = m.M
	aD = aC + 2
	if uint64(aD) < uint64(l5) {
		o = o + l6<<8
		aC = aD
		goto p
	}
	aE = 0
u:
	a3 = *(*int64)(unsafe.Add(a, uint32(d+c+S)))
	z = l6 * (j + base.I32_wrap_i64(a3&aB)<<7)
	A = w
	ac = k
v:
	h = b + A
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	p = z + b
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aK ^ aL
	B = 4
	ad = h + B
	aM = *(*int32)(unsafe.Add(a, uint32(ad)))
	aN = *(*int32)(unsafe.Add(a, uint32(p+B)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM ^ aN
	ae = 8
	af = h + ae
	aO = *(*int32)(unsafe.Add(a, uint32(af)))
	aP = *(*int32)(unsafe.Add(a, uint32(p+ae)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aO ^ aP
	ag = 12
	ah = h + ag
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	aR = *(*int32)(unsafe.Add(a, uint32(p+ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ ^ aR
	ai = 16
	aj = ac - B
	if aj != 0 {
		z = z + ai
		A = A + ai
		ac = aj
		goto v
	}
	Fn27569(m, d, f, l, l6)
	a = m.M
	a4 = *(*int64)(unsafe.Add(a, uint32(f+c+S)))
	C = l6 * (j + base.I32_wrap_i64(a4&aB)<<7)
	D = l6 * (Q + R)
	ak = k
w:
	i = b + D
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	q = C + b
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aS ^ aT
	E = 4
	al = i + E
	aU = *(*int32)(unsafe.Add(a, uint32(al)))
	aV = *(*int32)(unsafe.Add(a, uint32(q+E)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aU ^ aV
	am = 8
	an = i + am
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	aX = *(*int32)(unsafe.Add(a, uint32(q+am)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aW ^ aX
	ao = 12
	ap = i + ao
	aY = *(*int32)(unsafe.Add(a, uint32(ap)))
	aZ = *(*int32)(unsafe.Add(a, uint32(q+ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aY ^ aZ
	aq = 16
	ar = ak - E
	if ar != 0 {
		C = C + aq
		D = D + aq
		ak = ar
		goto w
	}
	Fn27569(m, f, d, l, l6)
	a = m.M
	aF = aE + 2
	if uint64(aF) < uint64(l5) {
		aE = aF
		goto u
	}
	F = w
	as = k
	G = n
x:
	at = G + b
	au = F + b
	a5 = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(at))) = a5
	av = 8
	a6 = *(*int64)(unsafe.Add(a, uint32(au+av)))
	*(*int64)(unsafe.Add(a, uint32(at+av))) = a6
	aw = 16
	ax = as - 4
	if ax != 0 {
		F = F + aw
		as = ax
		G = G + aw
		goto x
	}
	ay = T + 1
	if ay != l7 {
		n = c + n
		T = ay
		goto n
	}
	Fn27567(m, l1, l2, b, e, l8, l9)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	az = 0
y:
	return az
j:
	*(*int32)(unsafe.Add(a, _consts[83])) = 48
	return -1
k:
	*(*int32)(unsafe.Add(a, _consts[83])) = 48
	return -1
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != 0 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	if 4294967233 <= uint32(g) {
		goto B
	}
	s = Fn28044(m, g+63)
	a = m.M
	if s != 0 {
		goto C
	}
D:
	O = 0
	t = O
	u = O
E:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	if t != 0 {
		goto F
	}
	P = 0
G:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = P
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = u
	if u == 0 {
		az = -1
		goto y
	}
	goto m
z:
	Fn28045(m, N)
	a = m.M
	goto A
C:
	t = s
	u = (s + 63) & -64
	goto E
B:
	*(*int32)(unsafe.Add(a, _consts[83])) = 48
	goto D
F:
	P = g
	goto G
b:
	return 0
q:
	base.MemoryCopy(m, o+e, d, c)
	goto r
s:
	base.MemoryCopy(m, o+l6*(j+R), f, c)
	goto t
}
