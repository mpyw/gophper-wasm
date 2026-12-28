//go:build !arm64 && !amd64

package p100

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p99"
	"unsafe"
)

func Fn485(m *base.Module, l0 int32, l1 int32) {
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
	am = Fn9560(m, al, 8389614, b)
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
	h = Fn14229(m, 23329356)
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
	at = Fn14242(m, h, ar, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		goto m
	}
	i = Fn553(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
	O = Fn14949(m)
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
	S = Fn14949(m)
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
	aI = Fn14230(m, h)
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
	Fn9533(m, 1, 8750279, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
n:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = Fn16077(m, aK)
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
	W = Fn11253(m)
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
	Fn11797(m, l)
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
	bJ = Fn14230(m, h)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn14552(m, i)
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
	Fn16460(m, d, 221)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto b
m:
	I = Fn14949(m)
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
	N = Fn14949(m)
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
	K = Fn9514(m, 1, 72)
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
	Q = Fn9514(m, 1, 72)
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
	aO = Fn14566(m, i, j+12)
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
	Fn16448(m, x)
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
	aT = Fn14567(m, i, k+12)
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
	Fn16448(m, y)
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
	a1 = Fn9640(m, z, W)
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
	n = Fn14229(m, 23329356)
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
	bm = Fn14230(m, n)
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
	a8 = Fn16152(m, n, B)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto j
	}
	ba = Fn14237(m, n, 115, 0, b+12)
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
	q = Fn9485(m, p&-8+24)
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
	bh = Fn11300(m, bg, b+24)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
j:
	ab = 0
	bj = Fn14237(m, n, 1, ab, ab)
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
	r = Fn14229(m, 23329356)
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
	bH = Fn14230(m, r)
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
	bt = Fn16122(m, r, D)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto k
	}
	bv = Fn14237(m, r, 115, 0, b+12)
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
	u = Fn9485(m, t&-8+24)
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
	bC = Fn11300(m, bB, b+24)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
k:
	ah = 0
	bE = Fn14237(m, r, 1, ah, ah)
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
	Fn16460(m, c, 219)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = Fn1824(m, l0, l1, l2, l3)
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
	Fn11796(m, l0)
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
	q = Fn11250(m, bj, 8512771, 16)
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
	an = Fn11323(m, 25631888, h)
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
	c = Fn8075(m, f, ax+16, bw)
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
	aI = 8522692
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
	bL = Fn27948(m, bK, 8702695)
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
	bO = Fn1836(m, i+17, aO-2, 0)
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
	bQ = Fn27796(m, aS)
	a = m.M
	if bQ != 0 {
		goto R
	}
	d = 0
c:
	if d != 0 {
		goto e
	}
	Fn8076(m, c)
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	am = Fn11250(m, 25631888, 8702695, 9)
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
	Fn11873(m, 8783188, o)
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
	Fn11796(m, l0)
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
	au = 8675452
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	cd = Fn27948(m, cc, 8702695)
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
	ci = Fn27941(m, 9158064, v, 17)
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
	cl = Fn27805(m, ck)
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
	Fn8076(m, c)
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
	Fn11796(m, l0)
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
	Fn8076(m, c)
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
	Fn11796(m, l0)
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
	aA = 8625147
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
	Fn8076(m, c)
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	bV = Fn27796(m, Y)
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
	bS = Fn27796(m, bR)
	a = m.M
	if bS == 0 {
		goto aI
	}
	bT = Fn27796(m, aT)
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
	Fn11796(m, l0)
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
	Fn11796(m, l0)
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
	Fn8076(m, c)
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
	ce = Fn27941(m, 9158064, s, 17)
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
	ch = Fn27805(m, cg)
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
	Fn11796(m, l0)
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
func Fn1991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var o, aj, b, ak, al, c, p, h, B, q, am, an, ao, U, V, r int32
	var i, C, d, e, W, s, D, X, Y, Z, t, E, ap, F, G, j int32
	var k, H, aq, I, aa, ar, ab, J, u, f, v, w, x, K, as, L int32
	var ac, at, N, y, O, au, P, ad, av, z, ae, Q, aw, R, af, ax int32
	var A, S, ag, ah, l, g, n, ay, az, T int32
	var ai int64
	_ = ay
	o = 0
	aj = m.G0
	b = aj - 65888
	m.G0 = b
	base.MemoryFill(m, b+32, o, int32(65836))
	ak = Fn2053(m, b+65887, 1, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak != 1 {
		T = o
		goto f
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))))
	if 12 < uint32(c) {
		T = o
		goto f
	}
	p = l0 + 3088
	h = l4
	B = o
i:
	q = l0 + B
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h+256))))
	*(*int32)(unsafe.Add(a, uint32(q+1040))) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(h+512))))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(q+3088))) = U
	*(*int32)(unsafe.Add(a, uint32(q+2064))) = ao
	V = B + 4
	if V != 1024 {
		h = h + U
		B = V
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 256
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 8589934592
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	i = r << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + r
	C = 2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C << (uint(c) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = int32(int64(i) + int64(r))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(int64(i) + int64(C))
	if uint32(C) <= uint32(c) {
		goto j
	}
	s = b + 16432
	D = 0
k:
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	*(*int32)(unsafe.Add(a, uint32(s-16384))) = 0
	X = D + 1
	if i != X {
		s = s + 4
		D = X
		goto k
	}
l:
	if 11 < uint32(c) {
		goto g
	}
	Y = int32(4) << (uint(c) % 32)
	Z = int32(int64(Y) + int64(b+12))
	t = 16384 - Y
	E = 0
	ap = base.B2i32(t == E)
	if ap == E {
		goto m
	}
n:
	if t == E {
		goto g
	}
	base.MemoryFill(m, Z+36, int32(0), t)
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b + 32816
	F = 0
	G = F
	j = F
	k = F
o:
	H = Fn1992(m, l1, b+12, l6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if H < 0 {
		goto a
	}
	if uint32(H) <= 255 {
		goto p
	}
	I = 0
q:
	aa = p + I<<2
	ar = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ar != 0 {
		goto r
	}
s:
	Fn2115(m, l0, G, j, I)
	a = m.M
	ab = G + 1
	if ab != l2 {
		l = ab
		g = j
		n = k
		goto c
	}
	if l5 != 0 {
		goto t
	}
	ag = j + 1
	ah = k
u:
	l = 0
	g = ag
	n = ah
c:
	if g < l3 {
		G = l
		j = g
		k = n
		goto o
	}
a:
	ay = Fn1992(m, l1, b+12, l6)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	T = 1
f:
	m.G0 = b + 65888
	return T
b:
	return 0
j:
	d = b + 12
	e = 0
v:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))) = e
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(d+36))) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11]))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))) = e + 3
	*(*int64)(unsafe.Add(a, uint32(d+44))) = ai
	W = e + 4
	if W != i&65532 {
		d = d + 16
		e = W
		goto v
	}
	goto l
m:
	base.MemoryFill(m, Z+16420, int32(0), t)
	goto n
p:
	I = H
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	goto s
d:
	u = k
	f = j
	v = J
e:
	switch v {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	w = f + 4
	x = 2
h:
	if w < l3 {
		ag = w
		ah = x
		goto u
	}
	switch x {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		goto a
	}
B:
	J = 1
	goto d
C:
	J = 2
	goto d
D:
	J = 0
	goto d
t:
	switch k - 2 {
	case 0:
		goto C
	case 1:
		goto B
	default:
		goto D
	}
x:
	w = f + 2
	x = 3
	goto h
w:
	w = f + 8
	x = u
	goto h
z:
	if uint32(l3) <= 2 {
		goto a
	}
	Q = Fn1992(m, l1, b+12, l6)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if Q < 0 {
		goto a
	}
	if uint32(Q) <= 255 {
		goto E
	}
	R = 0
F:
	af = p + R<<2
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	if ax != 0 {
		goto G
	}
H:
	A = 2
	Fn2115(m, l0, 0, A, R)
	a = m.M
	S = 1
	if l2 != S {
		l = S
		g = A
		n = A
		goto c
	}
	u = S
	f = A
	v = 2
	goto e
A:
	if uint32(l3) <= 1 {
		goto a
	}
	O = Fn1992(m, l1, b+12, l6)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if O < 0 {
		goto a
	}
	if uint32(O) <= 255 {
		goto I
	}
	P = 0
J:
	ad = p + P<<2
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if av != 0 {
		goto K
	}
L:
	z = 1
	Fn2115(m, l0, 0, z, P)
	a = m.M
	if l2 == z {
		goto M
	}
	l = z
	g = 1
	n = 3
	goto c
y:
	if base.B2i32(4 < uint32(l3)) == 0 {
		goto a
	}
	K = Fn1992(m, l1, b+12, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if K < 0 {
		goto a
	}
	if uint32(K) <= 255 {
		goto N
	}
	L = 0
O:
	ac = p + L<<2
	at = *(*int32)(unsafe.Add(a, uint32(ac)))
	if at != 0 {
		goto P
	}
Q:
	N = 4
	Fn2115(m, l0, 0, N, L)
	a = m.M
	y = 1
	if l2 != y {
		l = y
		g = N
		n = y
		goto c
	}
	u = y
	f = N
	v = 0
	goto e
N:
	L = K
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	goto Q
I:
	P = O
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto L
M:
	ae = 1
	u = z
	f = ae
	v = ae
	goto e
E:
	R = Q
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	goto H
}
func Fn1994(m *base.Module, l0 int32) int32 {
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
	U = Fn2053(m, b+1552, 6, l0)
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
	ac = Fn2053(m, b+1552, 7, l0)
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
	al = Fn2053(m, b+1551, 1, l0)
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
	a4 = Fn2053(m, b+1551, 1, l0)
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
	ag = Fn2053(m, b+1568, 3, l0)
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
	aJ = Fn2053(m, b+1552, 9, l0)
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
	d = Fn2106(m, o, p)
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
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = K
	if base.I32_extend8_s(J) < 0 {
		goto t
	}
	if 0 <= t {
		goto u
	}
v:
	aY = Fn1991(m, d, l0, o, p, b+768, K, b+1568)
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
	ao = Fn2053(m, b+1551, 1, l0)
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
	at = Fn2053(m, b+1839, 1, l0)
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
	av = Fn2053(m, b+1568, D, l0)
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
	az = Fn2053(m, b+1839, 1, l0)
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
	aB = Fn2053(m, b+1568, E, l0)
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
	aF = Fn2053(m, b+1568, G, l0)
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
	ar = Fn2053(m, b+1839, 1, l0)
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
	aD = Fn2053(m, b+1839, 1, l0)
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
	aH = Fn2053(m, b+1839, 1, l0)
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
	Fn2108(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = c
	goto b
h:
	Fn2108(m, d)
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
	aQ = Fn2053(m, i+13, 3, l0)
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
	aW = Fn1991(m, d, l0, o, p, b, int32(uint32(aV)>>6)&1, b+1568)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if a0 != 0 {
		goto O
	}
	if 255 < uint32(f) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if Q != -1 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = f
	*(*int32)(unsafe.Add(a, uint32(d+f<<2)+uint32(_consts[16]))) = 127
d:
	goto y
N:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = -1
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = f
	goto d
P:
	*(*int32)(unsafe.Add(a, uint32(d+Q<<2)+uint32(_consts[16]))) = 0
	goto Q
z:
	z = q
	goto g
B:
	z = r
	goto g
}
func Fn2145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2175(m *base.Module, l0 int32, l1 int32) {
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
		P = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))))
		Q = *(*int32)(unsafe.Add(a, uint32(i+P<<(uint(h)%32))))
		R = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))))
		S = *(*int32)(unsafe.Add(a, uint32(i+R<<(uint(h)%32))))
		T = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))))
		U = *(*int32)(unsafe.Add(a, uint32(i+T<<(uint(h)%32))))
		V = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))))
		W = *(*int32)(unsafe.Add(a, uint32(i+V<<(uint(h)%32))))
		X = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[21]))))
		Y = *(*int32)(unsafe.Add(a, uint32(i+X<<(uint(h)%32))))
		Z = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))))
		v = *(*int32)(unsafe.Add(a, uint32(i+Z<<(uint(h)%32))))
		aa = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))))
		ab = *(*int32)(unsafe.Add(a, uint32(i+aa<<(uint(h)%32))))
		ac = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))))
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
	p = 20763840
	q = y
	for {
		j = b + 128
		z = -1
		d = 2
		ad = *(*int32)(unsafe.Add(a, uint32(p)))
		ae = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
		af = *(*int32)(unsafe.Add(a, uint32(b+ae<<(uint(d)%32))))
		ag = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))))
		ah = *(*int32)(unsafe.Add(a, uint32(j+ag<<(uint(d)%32))))
		ai = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
		l = *(*int32)(unsafe.Add(a, uint32(j+ai<<(uint(d)%32))))
		aj = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
		A = *(*int32)(unsafe.Add(a, uint32(j+aj<<(uint(d)%32))))
		ak = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
		B = *(*int32)(unsafe.Add(a, uint32(j+ak<<(uint(d)%32))))
		al = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
		C = *(*int32)(unsafe.Add(a, uint32(j+al<<(uint(d)%32))))
		am = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
		D = *(*int32)(unsafe.Add(a, uint32(j+am<<(uint(d)%32))))
		E = D & C
		an = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
		ao = *(*int32)(unsafe.Add(a, uint32(j+an<<(uint(d)%32))))
		ap = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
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
	r = 20764032
	s = H
	for {
		k = b + 128
		f = 2
		aq = *(*int32)(unsafe.Add(a, uint32(r)))
		ar = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
		as = *(*int32)(unsafe.Add(a, uint32(b+ar<<(uint(f)%32))))
		at = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))))
		I = *(*int32)(unsafe.Add(a, uint32(k+at<<(uint(f)%32))))
		au = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))))
		av = *(*int32)(unsafe.Add(a, uint32(k+au<<(uint(f)%32))))
		aw = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
		J = *(*int32)(unsafe.Add(a, uint32(k+aw<<(uint(f)%32))))
		ax = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
		t = *(*int32)(unsafe.Add(a, uint32(k+ax<<(uint(f)%32))))
		ay = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
		az = *(*int32)(unsafe.Add(a, uint32(k+ay<<(uint(f)%32))))
		aA = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))))
		aB = *(*int32)(unsafe.Add(a, uint32(k+aA<<(uint(f)%32))))
		aC = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))))
		K = *(*int32)(unsafe.Add(a, uint32(k+aC<<(uint(f)%32))))
		aD = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))))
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
func Fn2531(m *base.Module, l0 int32, l1 int32) {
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
	Q = Fn9542(m, v, P)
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
	Fn9525(m, N, L, 0, K, J)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
l:
	Fn9524(m, 2, 5)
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
	ar = Fn9548(m, x, b+12, R)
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
	av = Fn9548(m, y, b+4, S)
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
	az = Fn9548(m, z, b+8, T)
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
	Fn2376(m, 1, 8755256)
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
	Fn11797(m, k+8)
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
	Fn9634(m, k, W)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto F
z:
	Fn9533(m, 3, 9040742, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
A:
	Fn2376(m, 1, 8755971)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	aK = *(*int32)(unsafe.Add(a, _consts[27]))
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
	aS = Fn26928(m, b+16, c, base.I64_extend_i32_u(j), b)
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
	G = Fn2541(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn26021(m, G, b+16, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[28])))
	h = m.T0[aZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, G, aX, c, j)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn26927(m, b+16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn23931(m, G)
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
	Fn11797(m, r+8)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g + h
j:
	s = Fn9485(m, h&-8+24)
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
	Fn11797(m, p+8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g + f
k:
	q = Fn9485(m, f&-8+24)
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
	Fn9634(m, p, g+f)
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
	*(*int32)(unsafe.Add(a, _consts[29])) = ai
	Fn2372(m, 0, 8436000)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
O:
	Fn9634(m, r, g+h)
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
func Fn3433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn3530(m, r, l1+(F-f-r)+b+4096)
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
	aj = Fn3123(m, aH, ai, l1+(ah-ai)+b)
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
	Fn3114(m, aA, c, W)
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
	n = Fn3530(m, l, g+(x-d-l)+4096)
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
	o = Fn3530(m, z, V)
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
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(ay)
	az = int32(*(*uint16)(unsafe.Add(a, _consts[31])))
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
	k = Fn3530(m, j, l1+(u-e-j)+b+4096)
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
	O = Fn3123(m, ao, N, l1+(L-N)+b)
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
	q = Fn3530(m, D, ab)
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
func Fn4456(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, ad, b, ae, af, ag, y, c, ah, ai, aj, ak, al, am, an, z int32
	var i, ao, A, ap, aq, ar, j, as, B, at, f, au, C, av, aw, ax int32
	var D, E, F, ay, az, G, aA, aB, H, aC, aD, aE, aF, I, aG, aH int32
	var J, aI, aJ, d, aK, K, aL, L, aM, aN, N, aO, aP, aQ, e, aR int32
	var aS, aT, aU, aV, O, aW, P, Q, aX, q, aY, aZ, a0, a1, a2, r int32
	var a3, a4, a5, R, a6, S, T, a7, U, a8, a9, ba, bb, bc, bd, V int32
	var be, g, W, bf, X, k, Y, l, bg, s, bh, t, bi, bj, Z, bk int32
	var aa, u, bl, v, bm, ab, bn, w, bo, n, bp, bq, o, ac, p, br int32
	var x, bs, bt, bu, bv int32
	_, _, _, _, _ = aC, aI, a4, a8, bp
	h = 0
	ad = m.G0
	b = ad - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b+80))) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b+76))) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b+72))) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b+68))) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 140
	af = Fn9560(m, ae, 9286998, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(y-8)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if ah == 0 {
		goto j
	}
	al = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(al)
	am = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if an != 0 {
		goto k
	}
l:
	j = c + 32
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	B = 0
	at = *(*int32)(unsafe.Add(a, _consts[34]))
	f = Fn9264(m, as, 8990680, B, B, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	F = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if F != 0 {
		goto n
	}
	if D != 0 {
		goto o
	}
	I = 9
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	aG = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH != 0 {
		goto q
	}
	J = 9067852
r:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	aI = Fn11843(m, b+100, 0, 9260785, b+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
s:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	K = Fn27096(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if K != 0 {
		goto t
	}
u:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = Fn27097(m, aP, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9438(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if e == 0 {
		goto v
	}
	if e == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	O = aV
x:
	if O != 4 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn27076(m, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	P = 0
	Q = Fn9244(m, f, P, P, b+96)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if Q != 0 {
		goto y
	}
z:
	U = 3
	a8 = Fn9230(m, f, U)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = Fn27099(m, ba, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 1 {
		goto A
	}
	v = 0
	Fn4465(m, c, v, 7, v, v, 8978074, 912)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = 2
	bn = Fn27948(m, j, 9209722)
	a = m.M
	if bn == 0 {
		n = ab
		goto c
	}
	w = ab
e:
	Fn4327(m, c, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	n = w
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = b + 144
	return
a:
	return
j:
	ai = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
k:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = z
	i = *(*int32)(unsafe.Add(a, uint32(c)+92))
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	A = ao - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A == z {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aq&-1008 != 0 {
		goto f
	}
	Fn11207(m, i)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto l
B:
	Fn11591(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
m:
	C = 0
	Fn4465(m, c, C, 7, C, 8832933, 8978074, 866)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = Fn27948(m, j, 9209722)
	a = m.M
	if aw != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	Fn4327(m, c, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto D
n:
	if D != 0 {
		goto E
	}
	G = 9
F:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	aA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB != 0 {
		goto G
	}
	H = 9067852
H:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	aC = Fn11843(m, b+100, 0, 9260839, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto s
E:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+132))
	az = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	G = az
	goto F
G:
	H = aA
	goto H
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(aE))))
	I = aF
	goto p
q:
	J = aG
	goto r
t:
	L = K
I:
	Fn27076(m, L)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	N = Fn27096(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if N != 0 {
		L = N
		goto I
	}
	goto u
d:
	bp = Fn9230(m, f, 3)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	o = 0
	if e == o {
		x = o
		goto g
	}
	ac = e + 132
J:
	p = *(*int32)(unsafe.Add(a, uint32(ac)))
	if p == 0 {
		x = o
		goto g
	}
	br = int32(*(*int8)(unsafe.Add(a, uint32(p)+4)))
	if 67 != br {
		ac = p
		goto J
	}
	x = p + 5
g:
	Fn4465(m, c, o, 7, x, 0, 8978074, 929)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn27076(m, e)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn27948(m, j, 9209722)
	a = m.M
	if bu != 0 {
		goto K
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 0 {
	}
	goto d
w:
	O = 7
	goto x
y:
	q = Q
L:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a0 = Fn27107(m, aY, q, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn9438(m, q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a0 != 1 {
		goto M
	}
	S = 0
	T = Fn9244(m, f, S, S, b+96)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if T != 0 {
		q = T
		goto L
	}
	goto z
M:
	r = 0
	Fn4465(m, c, r, 7, r, r, 8978074, 902)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9230(m, f, 3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	R = 2
	a6 = Fn27948(m, j, 9209722)
	a = m.M
	if a6 != 0 {
		w = R
		goto e
	}
	n = R
	goto c
A:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	V = Fn27096(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if V != 0 {
		goto N
	}
	u = U
O:
	bl = Fn27948(m, j, 9209722)
	a = m.M
	if bl == 0 {
		n = u
		goto c
	}
	w = u
	goto e
N:
	g = V
	W = 0
P:
	if g == 0 {
		goto Q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+28))
	X = bf
R:
	if X != 1 {
		goto S
	}
	t = W
T:
	Fn27076(m, g)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = Fn27096(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if Z != 0 {
		g = Z
		W = t
		goto P
	}
	if t != 0 {
		goto U
	}
	aa = 3
V:
	u = aa
	goto O
Q:
	X = 7
	goto R
S:
	k = 0
	if g == k {
		s = k
		goto i
	}
	Y = g + 132
W:
	l = *(*int32)(unsafe.Add(a, uint32(Y)))
	if l == 0 {
		s = k
		goto i
	}
	bg = int32(*(*int8)(unsafe.Add(a, uint32(l)+4)))
	if 67 != bg {
		Y = l
		goto W
	}
	s = l + 5
i:
	Fn4465(m, c, k, 7, s, 0, 8978074, 919)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	t = 1
	goto T
U:
	aa = 2
	goto V
K:
	Fn4327(m, c, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4592(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, b, H, ax, l, ay, n, e, az, aA, o, aB, I, aC, y, z int32
	var J, K, L, p, N, q, O, aD, A, aE, B, aF, aG, aH, aI, P int32
	var aJ, aK, aL, Q, R, S, aM, aN, r, T, U, C, V, aO, W, aP int32
	var aQ, X, aR, aS, aT, c, aU, Y, aV, aW, Z, aX, aa, aY, aZ, a0 int32
	var ab, a1, ac, a2, ad, ae, s, a3, a4, af, D, t, u, a5, a6, ag int32
	var a7, a8, g, a9, h, ba, v, E, ah, ai, aj, bb, ak, al, w, am int32
	var x, bc, bd, be, an, bf, ao, ap, aq, bg, bh, bi, f, bj, i, bk int32
	var bl, ar, bm, as, F, bn, at, bo, au, G, bp, bq, j, d, br, av int32
	var bs, bt, bu, bv, bw, bx, k int32
	var by, bz, bA, bB, bC int64
	_, _, _, _ = aX, a7, bd, bt
	aw = m.G0
	b = aw - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H&-2 != 2 {
		goto l
	}
	n = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[35]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if az == 8 {
		goto m
	}
	A = e
n:
	if A != 0 {
		goto o
	}
	Fn9525(m, 9, 1, 0, 18, n)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
l:
	Fn9524(m, 2, 3)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	l = 0
	Fn9525(m, 1, l, l, l, l)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		goto b
	}
a:
	return
h:
	if H == 2 {
		r = 0
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Q == 3 {
		r = 1
		goto d
	}
	if Q != 2 {
		goto p
	}
	r = 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	U = T - 12
	C = *(*int32)(unsafe.Add(a, uint32(U)))
	if C == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if W < 0 {
		goto r
	}
	if C == 0 {
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = aQ
t:
	if X <= W {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn27116(m, aS, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if c == 0 {
		goto v
	}
	if r != 0 {
		goto w
	}
	aX = 25544752
	aa = 0
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if aY&4 != 0 {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, _consts[37]))
	a2 = *(*int32)(unsafe.Add(a, _consts[38]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+(a2|c)<<2)))
	if ad == -1 {
		D = aa
		goto e
	}
	ae = ad
y:
	s = ae + ac
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a3 != c {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if a4 != 0 {
		goto i
	}
	t = s
j:
	if t != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	ag = 0
	a7 = Fn11736(m, b, 39, ag)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 39
	h = a9 + g
	by = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bz
	bA = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(h)+47)) = bC
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(ba)
	v = c
	E = b + 16
	ah = ag
A:
	ai = 10
	aj = base.I32_div_u_s(v, ai)
	bb = v - aj*ai | 48
	*(*uint8)(unsafe.Add(a, uint32(E+30))) = uint8(bb)
	ak = 1
	al = E - ak
	w = ah + ak
	if 9 < uint32(v) {
		v = aj
		E = al
		ah = w
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	x = am + w
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(bc) <= uint32(x) {
		goto B
	}
	ao = am
	ap = g
C:
	if w != 0 {
		goto D
	}
E:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = x
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+x)+16)) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(T-16)))
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	f = Fn27097(m, bh, bi+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto F
	}
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	F = 2
	if f == as {
		k = F
		goto c
	}
	if f == 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	at = bn
I:
	if at != 2 {
		goto J
	}
	au = 0
	G = Fn27121(m, f, au, au)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if G == 0 {
		goto K
	}
	j = Fn27955(m, G)
	a = m.M
	d = Fn9485(m, j&-8+24)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	av = d + 16
	if j != 0 {
		goto L
	}
M:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(j+av))) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	bt = Fn11302(m, 25544752, c, b+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn27076(m, f)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bw&64 != 0 {
		goto N
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx + 1
	k = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto b
o:
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9525(m, 3, 1, aK+16, 0, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
f:
	B = l0 - -64
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aF == 4 {
		goto O
	}
	aH = Fn9548(m, B, b+12, 2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto h
	}
	P = 0
	Fn9525(m, 9, 2, P, P, B)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
m:
	if e == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if o == e {
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aB&1 != 0 {
		goto P
	}
	L = o
Q:
	p = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(p == e)
	if p == e {
		q = N
		goto g
	}
	if p != 0 {
		L = p
		goto Q
	}
	q = N
g:
	O = q
R:
	if O != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, _consts[35]))
	A = aD
	goto n
P:
	I = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if I == 0 {
		goto S
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+288))
	y = aC
	z = I - 1
T:
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	K = base.B2i32(J == e)
	if J == e {
		q = K
		goto g
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto T
	}
	q = K
	goto g
S:
	O = 0
	goto R
O:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG
	goto h
p:
	R = l0 + 80
	S = Fn9545(m, R, 3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if S != 2 {
		r = base.B2i32(S != 0)
		goto d
	}
	Fn9525(m, 9, 3, 0, 2, R)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
q:
	V = 0
	Fn11869(m, V, 8915411, V)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
r:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
s:
	X = 0
	goto t
u:
	Fn9533(m, 2, 8481998, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	if !(c < 0) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		goto b
	}
	Y = Fn11709(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Y
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if aW&64 != 0 {
		goto U
	}
	Z = 262
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Z
	goto b
U:
	Z = 6
	goto V
e:
	t = D
	goto j
x:
	aZ = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(c) < uint32(aZ) {
		goto W
	}
X:
	t = 0
	goto j
W:
	a0 = *(*int32)(unsafe.Add(a, _consts[37]))
	ab = a0 + c<<4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+8)))
	if a1 != 0 {
		D = ab
		goto e
	}
	goto X
Y:
	D = aa
	goto e
i:
	af = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if af != -1 {
		ae = af
		goto y
	}
	goto Y
z:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if a5&64 == 0 {
		a6 = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = a6 + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
B:
	bd = Fn11736(m, b, x, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	bf = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = bf
	ap = an
	goto C
D:
	base.MemoryCopy(m, ao+ap+16, al+31, w)
	goto E
F:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if bk&64 != 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = bl - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto k
	}
	Fn9438(m, i)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto G
H:
	at = 7
	goto I
J:
	Fn27076(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	k = F
	goto c
K:
	Fn27076(m, f)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	k = F
	goto c
L:
	base.MemoryCopy(m, av, G, j)
	goto M
N:
	k = 6
	goto c
}
func Fn4785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, af, b, t, v, ag, l, ah, w, x, ai, y, n, z, aj, ak int32
	var e, o, A, al, B, C, am, an, g, h, D, E, F, G, H, I int32
	var ao, J, K, L, p, q, r, s, ap, j, d, i, N, aq, ar, f int32
	var O, as, P, at, au, av, Q, R, aw, ax, ay, az, aA, aB, aC, aD int32
	var S, aE, T, aF, aG, U, aH, aI, aJ, V, W, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, X, aW, aX, k, Y, Z, aa, aY, u int32
	var ab, aZ, ac, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, ad, bk, ae, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by int32
	_, _, _, _, _, _, _, _, _, _, _, _ = at, aA, aC, aF, aI, aP, aT, a0, ba, bi, bq, bx
	c = 0
	af = m.G0
	b = af - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-4) <= 4294967292 {
		goto i
	}
	l = l0 + 48
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah != 6 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if y != 0 {
		n = y
		goto f
	}
	e = 0
k:
	if t == 1 {
		goto l
	}
	o = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A != 6 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	g = c
	h = an
d:
	D = 0
	if t != 3 {
		j = D
		d = g
		i = h
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if E == 3 {
		goto n
	}
	F = 2
	if E == F {
		j = D
		d = g
		i = h
		goto c
	}
	G = 3
	H = l0 + 80
	I = Fn9545(m, H, G)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if I != 2 {
		goto o
	}
	J = H
	K = F
	L = G
p:
	p = 9
	q = J
	r = K
	s = L
e:
	Fn9525(m, p, s, 0, r, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = b + 272
	return
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(N)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	f = N - ar
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if O == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = 0
	R = Fn9264(m, av+16, 8990680, 18, Q, Q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if R == 0 {
		goto r
	}
	aC = Fn9230(m, R, 3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S == 0 {
		goto s
	}
	if 4096 <= uint32(S) {
		goto t
	}
	V = e + 16
	W = 0
	aK = Fn9261(m, V, W, b+128, W)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		goto u
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if aR&64 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	aS = *(*int32)(unsafe.Add(a, _consts[45]))
	aT = Fn10001(m, aS, 0, 8396389, b+112)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
o:
	j = base.B2i32(I != 0)
	d = g
	i = h
	goto c
i:
	v = 1
	Fn9524(m, v, 3)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		p = v
		q = c
		r = c
		s = c
		goto e
	}
a:
	return
f:
	z = 16
	aj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ak = Fn27955(m, n+z)
	a = m.M
	if aj == ak {
		e = n
		goto k
	}
	J = l
	K = z
	L = 1
	goto p
j:
	w = 1
	x = Fn9542(m, l, w)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if x != 0 {
		n = x
		goto f
	}
	p = 9
	q = l
	r = 16
	s = w
	goto e
l:
	j = 0
	d = c
	i = c
	goto c
m:
	switch A - 1 {
	case 0:
		g = c
		h = c
		goto d
	default:
	case 6:
		goto v
	}
	B = 2
	C = Fn9542(m, o, B)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if C != 0 {
		g = c
		h = C
		goto d
	}
	p = 9
	q = o
	r = 27
	s = B
	goto e
v:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	g = al
	h = c
	goto d
n:
	j = 1
	d = g
	i = h
	goto c
q:
	as = *(*int32)(unsafe.Add(a, _consts[46]))
	P = 0
	at = Fn10001(m, as, P, 8490495, P)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
r:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, _consts[47]))
	aA = Fn10001(m, az, 0, 8881268, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
s:
	aE = *(*int32)(unsafe.Add(a, _consts[47]))
	T = 0
	aF = Fn10001(m, aE, T, 8736094, T)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
t:
	U = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + U
	aH = *(*int32)(unsafe.Add(a, _consts[47]))
	aI = Fn10001(m, aH, 0, 8697633, b+U)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
g:
	if d != 0 {
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = Fn4786(m, bk, i, e, j, b+124)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if ae == -1 {
		goto x
	}
	if ae != 0 {
		goto h
	}
	if i == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	bw = *(*int32)(unsafe.Add(a, _consts[48]))
	bx = Fn10001(m, bw, 0, 9283544, b - -64)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
u:
	aM = Fn9260(m, V, 511, 1, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	aO = *(*int32)(unsafe.Add(a, _consts[45]))
	aP = Fn10001(m, aO, 0, 8655456, b+32)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
w:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aV == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if X != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = aX
	Y = X
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	switch Z {
	case 0:
		goto C
	default:
		u = k
		ab = Z
	case 10:
		goto D
	}
E:
	if ab&255 != 6 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = Fn4786(m, a2, a3, e, j, b+124)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	switch a4 + 1 {
	case 0:
		goto G
	case 1:
		goto H
	default:
	}
C:
	ad = Y - 1
	if ad != 0 {
		k = k + (aW<<1&8 ^ 24)
		Y = ad
		goto B
	}
	goto A
D:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	u = aa + 8
	ab = aY
	goto E
F:
	aZ = *(*int32)(unsafe.Add(a, _consts[47]))
	ac = 0
	a0 = Fn10001(m, aZ, ac, 8782490, ac)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
H:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bh = *(*int32)(unsafe.Add(a, _consts[48]))
	bi = Fn10001(m, bh, 0, 9283544, b+96)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	a9 = *(*int32)(unsafe.Add(a, _consts[48]))
	ba = Fn10001(m, a9, 0, 8576353, b+80)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9438(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
x:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	bp = *(*int32)(unsafe.Add(a, _consts[48]))
	bq = Fn10001(m, bp, 0, 8576353, b+48)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9438(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn6724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	bo = *(*int32)(unsafe.Add(a, _consts[45]))
	ab = 0
	bp = Fn10001(m, bo, ab, 8831774, ab)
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
	g = Fn9485(m, (bs-int32(uint32(bt^-1)>>30)&1)<<4+4216)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.MemoryFill(m, g, int32(0), int32(116))
	bv = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bv
	bw = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bw
	ac = g + 4168
	Fn11593(m, ac, e)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52]))) = ad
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
	bz = *(*int32)(unsafe.Add(a, _consts[53]))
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
	bF = Fn6721(m, l1)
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
	bI = *(*int32)(unsafe.Add(a, _consts[51]))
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
	if bP != 23125776 {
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
	v = Fn9485(m, p&-8+24)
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
	cB = *(*int32)(unsafe.Add(a, _consts[45]))
	bk = 0
	cC = Fn10001(m, cB, bk, 8900376, bk)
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
	bW = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d + -44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + -1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + -48
	bX = Fn9560(m, l0, 9287424, b)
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
	f = Fn9485(m, (bZ-int32(uint32(b0^-1)>>30)&1)<<4+4216)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.MemoryFill(m, f, int32(0), int32(116))
	b2 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b2
	b3 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = b3
	aK = f + 4168
	Fn11593(m, aK, c)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))) = aL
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
	b6 = *(*int32)(unsafe.Add(a, _consts[53]))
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
	cc = Fn6721(m, l1)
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
	cg = *(*int32)(unsafe.Add(a, _consts[50]))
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
	if cn != 23125776 {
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
	w = Fn9485(m, t&-8+24)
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
	cw = *(*int32)(unsafe.Add(a, _consts[45]))
	bj = d + -24
	if bj != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[54])) = cw
	*(*int32)(unsafe.Add(a, _consts[55])) = 1
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	cy = Fn6725(m, f, cx)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(d+-24)))
	*(*int64)(unsafe.Add(a, _consts[54])) = base.I64_rotl(cZ, int64(32))
	if cy != -1 {
		goto b
	}
	Fn11796(m, l4)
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
	Fn10032(m, aD, bK, e, L, 1, d+-24, L, L)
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
	ck = Fn11432(m, cj, c, c+188, 8487828, 11, 0, 2, d+-24, d+-40)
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
	cY = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(bj))) = base.I64_rotl(cY, int64(32))
	goto U
}
func Fn6860(m *base.Module, l0 int32, l1 int32) {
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
	aF = Fn9560(m, aE, 8989356, b)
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
	p = Fn9499(m, j, 16, 0)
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
	ba = *(*int32)(unsafe.Add(a, _consts[56]))
	bb = Fn9569(m, l1, ba)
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
	a0 = *(*int32)(unsafe.Add(a, _consts[47]))
	ar = 0
	a1 = Fn10001(m, a0, ar, 8496446, ar)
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
	l = Fn9499(m, i, 16, 0)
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
	aM = *(*int32)(unsafe.Add(a, _consts[47]))
	R = 0
	aN = Fn10001(m, aM, R, 8905852, R)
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
func Fn7176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b6 = *(*int32)(unsafe.Add(a, _consts[57]))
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
	f = Fn11274(m, j, cf)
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
	v = Fn9460(m)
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
	Fn10103(m, v+24, am)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[58]))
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
	bw = Fn11278(m, A)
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
	Fn11869(m, bA, 8905902, bA)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	P = -1
i:
	d3 = *(*int32)(unsafe.Add(a, _consts[58]))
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
	d6 = *(*int32)(unsafe.Add(a, _consts[59]))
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
	Fn10088(m)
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
	cy = Fn11592(m, ba, e)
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
	ct = Fn11325(m, 25636660, cs)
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
	I = Fn9460(m)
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
	Fn9438(m, dw)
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
	Fn11871(m, 8490240, 0)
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
	dr = Fn10030(m, b+24, l0+48)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn11796(m, b+80)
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
	di = Fn7176(m, l0, z, l2, by)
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
	Fn11796(m, b+8)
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
	bE = *(*int32)(unsafe.Add(a, _consts[58]))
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
	dz = Fn11277(m, f, l1)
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
	Fn11276(m, f)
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
	Fn11276(m, f)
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
	Fn11276(m, f)
	a = m.M
	goto al
am:
	aR = 0
	if f == aR {
		aU = aR
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[58]))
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
	*(*int32)(unsafe.Add(a, _consts[59])) = aU
	goto an
bg:
	aU = aS
	goto G
}
func Fn7843(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aI = Fn9485(m, F)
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
	e = Fn9499(m, aj, ak, J&-8+24)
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
	Fn11207(m, l1)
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
	aA = *(*int32)(unsafe.Add(a, _consts[27]))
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
	aD = Fn11646(m, j)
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
	aR = Fn11646(m, f)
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
	Fn9438(m, b)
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
	Fn9438(m, r)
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
	Fn9438(m, A)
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
	Fn9438(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto A
B:
	Fn11795(m, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8141(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9542(m, h, o)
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
	Fn9525(m, s, q, 0, t, r)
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
	D = Fn11253(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	aP = *(*int32)(unsafe.Add(a, _consts[60]))
	aQ = Fn9569(m, b+80, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[60]))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9651(m, aS, aT, 8435126, 7, 9355702)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[61]))
	aW = Fn9970(m, aV, 8703197)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aY = *(*int32)(unsafe.Add(a, _consts[60]))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a0 = *(*int32)(unsafe.Add(a, _consts[62]))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	Fn9644(m, aY, aZ, a1, b - -64)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[60]))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9648(m, a3, a4, 8805118, 7, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn11300(m, D, b+80)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8821979
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9258761
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8703197
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 9258561
	a8 = *(*int32)(unsafe.Add(a, _consts[63]))
	E = Fn10001(m, a8, 0, 8558530, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)+16))
	Fn9645(m, ba, E, 8515591, 6, b+48)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn11796(m, b+48)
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
	Fn9650(m, bd, G, 8821979, 6, e)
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
	Fn9524(m, n, n)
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
	A = Fn11253(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	aq = *(*int32)(unsafe.Add(a, _consts[60]))
	ar = Fn9569(m, b+80, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[60]))
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9651(m, at, au, 8435126, 7, 9355702)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[61]))
	ax = Fn9970(m, aw, 8703197)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	az = *(*int32)(unsafe.Add(a, _consts[60]))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, _consts[62]))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	Fn9644(m, az, aA, aC, b - -64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[60]))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9648(m, aE, aF, 8805118, 7, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn11300(m, A, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8821979
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9258761
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8703197
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 9258561
	aJ = *(*int32)(unsafe.Add(a, _consts[63]))
	B = Fn10001(m, aJ, 0, 8558530, b+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)+16))
	Fn9645(m, aL, B, 8515591, 6, b+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn11796(m, b+48)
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
	y = Fn11253(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	R = *(*int32)(unsafe.Add(a, _consts[60]))
	S = Fn9569(m, b+80, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[60]))
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9651(m, U, V, 8435126, 7, 9355702)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[61]))
	Y = Fn9970(m, X, 8703197)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	aa = *(*int32)(unsafe.Add(a, _consts[60]))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, _consts[62]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	Fn9644(m, aa, ab, ad, b - -64)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[60]))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn9648(m, af, ag, 8805118, 7, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn11300(m, y, b+80)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8821979
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9258761
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8703197
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 9258561
	ak = *(*int32)(unsafe.Add(a, _consts[63]))
	z = Fn10001(m, ak, 0, 8558530, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Fn9645(m, am, z, 8515591, 6, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn11796(m, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn8229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, K, s, l, b, g, c, L, e, i, N, n, o, O, P, Q int32
	var p, R, t, S, T, U, V, W, X, Y, Z, aa, u, ab, ac, v int32
	var ad, ae, f, d, af, q, ag, ah, j, k, w, ai, h, aj, x, ak int32
	var al, am, an, ao, y, ap, z, aq, ar, as, at, A, B, au, av, aw int32
	var ax, ay, C, az, D, aA, aB, aC, aD, E, aE, aF, aG, aH, aI, aJ int32
	var F, G, aK, aL, aM, aN, aO, aP, aQ, aR, H, aS, aT, aU, aV, r int32
	var I, aW int32
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto t
	}
	s = 1
	if l0 == 0 {
		r = s
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		r = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	b = l
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	switch g + (c ^ -1) {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	if j != 0 {
		b = j
		goto e
	}
c:
	r = 1
h:
	I = r
x:
	aW = m.G0
	m.G0 = aW + 32
	return I
t:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if f != 0 {
		b = f
		goto e
	}
	goto c
i:
	if l2 == 0 {
		goto j
	}
	if c == g {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aS].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
j:
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aU].(func(*base.Module, int32, int32))(m, l3, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	goto c
y:
	if f != 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aP != 0 {
		goto A
	}
	if l2 == 0 {
		goto k
	}
	if c == g {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aQ].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
k:
	H = 9014876
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k != 0 {
		goto B
	}
	if f != 0 {
		goto C
	}
	if l2 == 0 {
		goto l
	}
	if c == g {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aI].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
l:
	F = 9014876
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
D:
	if l2 == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == aK {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aL].(func(*base.Module, int32, int32))(m, l3, G)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
m:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aN].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto f
E:
	if d == 0 {
		goto y
	}
	goto d
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ad != 46 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ae != 46 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l1 == 0 {
		goto E
	}
	if d == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if af-q != 2 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ag != 46 {
		goto d
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if ah != 46 {
		goto d
	}
	goto b
u:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L != 46 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b != N {
		goto n
	}
	if e == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != o {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if P != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Q == 0 {
		goto b
	}
g:
	if l1 == 0 {
		goto o
	}
	if uint32(o) <= uint32(n) {
		goto o
	}
	p = n
F:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if R == 58 {
		goto b
	}
	t = p + 1
	if t != o {
		p = t
		goto F
	}
n:
	if e == 0 {
		goto G
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	if i == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
I:
	if l2 == 0 {
		goto p
	}
	if c == g {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[S].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
p:
	U = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[U].(func(*base.Module, int32, int32))(m, l3, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if e != 0 {
		b = e
		goto e
	}
	goto c
G:
	if l2 == 0 {
		goto q
	}
	if c == g {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[W].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
q:
	if i == 0 {
		goto J
	}
	v = 9014876
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e
	goto I
a:
	return 0
J:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y != 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Z != 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa == 0 {
		goto K
	}
r:
	u = 9014876
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	goto c
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[ab].(func(*base.Module, int32, int32))(m, l3, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 0 {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	h = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, 16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if h == 0 {
		goto M
	}
	A = 9014876
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h
N:
	if l2 != 0 {
		goto O
	}
	D = b
P:
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aA].(func(*base.Module, int32, int32))(m, l3, D)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aC].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto f
L:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	goto N
M:
	if l2 != 0 {
		goto R
	}
	z = b
S:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aq].(func(*base.Module, int32, int32))(m, l3, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
T:
	as = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[as].(func(*base.Module, int32, int32))(m, l3, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	I = 0
	goto x
R:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x != ak {
		goto U
	}
V:
	an = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[an].(func(*base.Module, int32, int32))(m, l3, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == ap {
		goto T
	}
	z = y
	goto S
U:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[al].(func(*base.Module, int32, int32))(m, l3, x)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto V
O:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != au {
		goto W
	}
X:
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[ax].(func(*base.Module, int32, int32))(m, l3, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C == az {
		goto Q
	}
	D = C
	goto P
W:
	av = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[av].(func(*base.Module, int32, int32))(m, l3, B)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto X
C:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	if l2 == E {
		goto s
	}
	if c == g {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aE].(func(*base.Module, int32, int32))(m, l3, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
s:
	aG = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	m.T0[aG].(func(*base.Module, int32, int32))(m, l3, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto D
z:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	goto i
A:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto i
}
func Fn8726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if Q != 1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[65]))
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
	W = *(*int32)(unsafe.Add(a, _consts[66]))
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
	bb = *(*int32)(unsafe.Add(a, _consts[67]))
	m.T0[bb].(func(*base.Module, int32))(m, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto t
u:
	bd = *(*int32)(unsafe.Add(a, _consts[68]))
	be = *(*int32)(unsafe.Add(a, uint32(l5)+556))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	m.T0[bf].(func(*base.Module, int32, int32, int32, int32))(m, l5, 2006, 9209277, bd)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	R = 0
	goto v
}
func Fn8875(m *base.Module, l0 int32, l1 int32) int32 {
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
	ae = Fn8872(m, l1, x, aa, ab, ac, l0+692, b, ad, 4)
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
	az = *(*int32)(unsafe.Add(a, _consts[69]))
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
	Fn8924(m, 0, 2, 9228565, s)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	Y = 0
	Fn8924(m, Y, 2, 8906583, Y)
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
	B = Fn27941(m, k, Q, h)
	a = m.M
	if B == Q {
		goto C
	}
	R = B - k
	*(*int32)(unsafe.Add(a, uint32(l1)+572)) = R
	am = *(*int32)(unsafe.Add(a, _consts[69]))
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
	aq = *(*int32)(unsafe.Add(a, _consts[66]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(l1)+557)) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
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
	Fn8924(m, W, 2, 8773367, W)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	f = 1
	goto b
}
func Fn8896(m *base.Module, l0 int32) {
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
	Fn7596(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 8883084
	Fn7598(m, 2, b+240)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 9210321
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 8671076
	Fn7598(m, 2, b+224)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 8902355
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 8667627
	Fn7598(m, 2, b+208)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 8902355
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 9078474
	Fn7598(m, 2, b+192)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 8902355
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 9078483
	Fn7598(m, 2, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ab
	ac = Fn9111(m, b+256, 32, 8961680, b+160)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8773544
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 256
	Fn7598(m, 2, b+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	ag = Fn9111(m, b+256, 32, 8961680, b+128)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8773564
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 256
	Fn7598(m, 2, b+112)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = Fn9111(m, b+256, 32, 8961680, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8437632
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 256
	Fn7598(m, 2, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8554447
	an = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if an != 0 {
		goto f
	}
	s = 8640217
g:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	Fn7598(m, 2, b - -64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8554418
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if ap != 0 {
		goto h
	}
	t = 8640217
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	Fn7598(m, 2, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8764503
	u = *(*int32)(unsafe.Add(a, _consts[76]))
	if u != 0 {
		goto j
	}
	v = 9004377
k:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	Fn7598(m, 2, b+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 0
	w = *(*int32)(unsafe.Add(a, _consts[77]))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[78]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8527468
	if k != 0 {
		goto o
	}
	D = 9355702
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	Fn7598(m, 2, b+16)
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
	F = *(*int32)(unsafe.Add(a, _consts[79]))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8527129
	if q != 0 {
		goto w
	}
	S = 9355702
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	Fn7598(m, 2, b)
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
	Fn9438(m, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
c:
	Fn7599(m)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		m.G0 = b + 288
		return
	}
a:
	return
f:
	s = 8552754
	goto g
h:
	t = 8552754
	goto i
j:
	v = u
	goto k
l:
	z = Fn8897(m, c, b+248)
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
	Fn8924(m, A, 2, 8550070, A)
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
	Fn9438(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	goto r
s:
	aC = *(*int32)(unsafe.Add(a, _consts[80]))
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
	i = Fn27955(m, J)
	a = m.M
	if h != 0 {
		goto H
	}
	o = i
I:
	aN = Fn11736(m, b+248, o, 0)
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
	aH = Fn11736(m, b+248, g, 0)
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
func Fn10040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[81])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	y = q & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(y)
	Fn11612(m, c)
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
	Fn9483(m, c)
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
	Fn11853(m)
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
	Fn9438(m, k)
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
	f = Fn9485(m, l1&-8+24)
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
	Z = 25635680
	aa = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = F
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, _consts[83]))
	o = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, f, l2, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = aa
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
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(ae)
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
	ag = 25636280
	ah = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, _consts[81])) = b + 16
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
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+223)) = uint8(j)
	Fn11617(m, c)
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
	Fn11612(m, c)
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
	Fn9483(m, c)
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
	Fn11796(m, b+184)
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
	Fn10120(m, c, b+184)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = e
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
	Fn27978(m, k)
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
	Fn12098(m, z, U)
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
func Fn10112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, P, Q, k, s, o, b, t, h, d, u, R, S, T, v, U int32
	var f, e, w, p, x, y, z, i, A, V, B, W, C, X, Y, D int32
	var Z, j, aa, E, ab, ac, ad, ae, af, ag, g, F, l, ah, G, ai int32
	var aj, ak, n, al, am, H, an, ao, q, ap, aq, ar, as, c, I, at int32
	var J, K, au, av, aw, L, ax, ay, az, aA, N, O int32
	var aB int64
	_, _, _ = as, au, ay
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+68))
	k = Q + l1*28
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	switch s - 59 {
	case 0, 2, 9, 10, 53, 54, 59, 69:
		goto s
	case 1, 3, 4, 5, 6, 7, 8, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 55, 56, 57, 58, 60, 61, 62, 63, 64, 65, 66, 67, 68:
		o = k
		goto g
	default:
	}
	if s != 209 {
		o = k
		goto g
	}
s:
	o = k - 28
g:
	b = r
	t = o
t:
	h = 0
	d = t
h:
	u = d + 24
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch R - 50 {
	case 0, 15, 16, 17, 56, 66, 67, 70, 135:
		goto u
	default:
	case 9, 11, 18, 19, 62, 63, 68, 78, 159:
		goto v
	case 10, 79, 80, 81, 152, 162:
		goto w
	case 69, 115, 149:
		goto x
	}
i:
	d = d - 28
	goto h
f:
	return
j:
	h = h + O
	d = d - 28
	goto h
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U != 0 {
		goto y
	}
	x = d
z:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if z != 0 {
		goto A
	}
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if Z&32 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	E = aa - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ac&-1008 != 0 {
		goto e
	}
	Fn11207(m, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if ae&8 != 0 {
		goto D
	}
E:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if F&4194304 != 0 {
		goto F
	}
	if F&262144 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if al&64 != 0 {
		q = g
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	H = am - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		q = g
		goto k
	}
	Fn9438(m, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = ao
k:
	Fn11569(m, q)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if ar&4 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[85])) = b
b:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N != 0 {
		b = N
		t = x
		goto t
	}
	goto f
x:
	if h == 0 {
		goto d
	}
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	goto d
u:
	if h != 0 {
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+26))))
	if S == 1 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	v = T
	goto l
v:
	if h != 0 {
		O = -1
		goto j
	}
	v = 0
	goto l
w:
	O = 1
	goto j
y:
	f = u
	e = 0
m:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch w - 59 {
	case 0, 2, 9, 10, 53, 54, 59, 69:
		goto n
	case 1, 70, 71, 72:
		goto o
	case 3, 4, 5, 6, 7, 8, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 55, 56, 57, 58, 60, 61, 62, 63, 64, 65, 66, 67, 68:
		p = e
		goto p
	default:
	}
	switch w - 202 {
	case 0, 10:
		goto o
	default:
		p = e
	case 7:
		goto n
	}
p:
	f = f - 28
	e = p
	goto m
H:
	x = f - 52
	goto z
o:
	p = e + 1
	goto p
n:
	if e == 0 {
		goto H
	}
	f = f - 28
	e = e - 1
	goto m
A:
	i = y + 48
	A = z
I:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if V == 0 {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	C = W - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
q:
	D = A - 1
	if D != 0 {
		i = i + 16
		A = D
		goto I
	}
	goto B
a:
	return
C:
	Fn11591(m, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
D:
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10114(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto E
F:
	l = g - 48
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	if G == 0 {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g-44)))
	if aj&-1008 != 0 {
		goto c
	}
	Fn11207(m, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
J:
	Fn11591(m, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
G:
	as = 25636336
	c = *(*int32)(unsafe.Add(a, _consts[86]))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[86])) = I
	aB = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, _consts[85])) = aB
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = at - c
	if J == 16384 {
		goto K
	}
	L = *(*int32)(unsafe.Add(a, _consts[87]))
	if 31 < uint32(L) {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, _consts[88]))
	if J != ax {
		goto r
	}
	ay = 25637460
	az = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = az
	*(*int32)(unsafe.Add(a, _consts[87])) = L + 1
	*(*int32)(unsafe.Add(a, _consts[89])) = c
	goto b
K:
	K = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(K) <= 31 {
		goto L
	}
	Fn9438(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
L:
	au = 25637468
	av = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = av
	*(*int32)(unsafe.Add(a, _consts[90])) = K + 1
	*(*int32)(unsafe.Add(a, _consts[91])) = c
	goto b
r:
	Fn9438(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aF = Fn11278(m, s)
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
	bO = Fn10079(m, f, aa)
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
	Fn10093(m, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	H = 25636024
o:
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+28))
	d = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, H, 2, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if d == 25636024 {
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
	Fn11863(m, 8, 8492670, c+16)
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
	Fn11591(m, g)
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
	aK = Fn10094(m, l)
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
	aM = Fn11253(m)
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
	Fn10286(m)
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
	aP = Fn11173(m, l1, 2, l4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn10073(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
L:
	Fn10295(m)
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
	Fn11863(m, 8, 8492670, c)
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
	Fn9481(m, x)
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
	n = Fn11253(m)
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
	Fn11863(m, 8192, 8909013, 0)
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
	Fn11314(m, n)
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
	Fn10093(m, l4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
P:
	Fn10091(m, l4)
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
	ag = Fn11300(m, f, 25636024)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if ag != 0 {
		v = ag
		goto e
	}
	Fn10086(m)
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
	bD = Fn27942(m, B+16, e+16, au)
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
	bE = Fn10081(m, f, e)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ab = bE
	goto D
W:
	bu = Fn10090(m, f, p, c+32, l4)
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
	by = Fn11765(m, e)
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
func Fn10798(m *base.Module, l0 int32, l1 int32) int32 {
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
	ce = Fn10119(m, l0, x)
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
	Fn11795(m, b3)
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
	b8 = 25491588
	b9 = *(*int32)(unsafe.Add(a, _consts[92]))
	aU = b9 - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aU == 0 {
		goto P
	}
Q:
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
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
	bY = Fn10791(m, U, j, l0)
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
	bs = Fn27942(m, w+16, d+16, aA)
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
	bk = Fn10789(m, b, j, l0)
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
	bn = Fn11765(m, d)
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
	Fn11795(m, bz)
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
	bC = 25491588
	bD = *(*int32)(unsafe.Add(a, _consts[92]))
	aJ = bD - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aJ == 0 {
		goto aj
	}
ak:
	bE = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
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
	bF = 25491588
	bG = *(*int32)(unsafe.Add(a, _consts[92]))
	aL = bG - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aL == 0 {
		goto an
	}
ao:
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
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
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ak
am:
	c = l1 + 56
	goto a
an:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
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
	bQ = Fn11660(m, e)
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
	Fn11636(m, 18)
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
	bW = Fn10790(m, U, j, l0)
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
	cb = 25491588
	cc = *(*int32)(unsafe.Add(a, _consts[92]))
	aW = cc - 1
	*(*int32)(unsafe.Add(a, _consts[92])) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aW == 0 {
		goto aD
	}
aE:
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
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
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Q
aC:
	c = l1 + 56
	goto a
aD:
	*(*int32)(unsafe.Add(a, _consts[92])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aE
}
func Fn11647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, E, F, g, h, i, s, G, H, I, b, J, K, c, t int32
	var u, L, e, j, v, k, l, n, o, w, N, O, P, Q, x, R int32
	var S, T, U, y, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, z int32
	var ag, ah, ai, A, p, q, r, B, aj, ak, al, am, d, an, f, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA float64
	var aB, aC int64
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	g = E | F<<4&240
	if g != 68 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = i + h
	if base.B2i32(h < 0) != base.B2i32(s < i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	f = 0
c:
	ao = m.G0
	m.G0 = ao + 32
	return f
i:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11648(m, l0, l1, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	f = 0
	goto c
e:
	I = m.G0
	b = I - 32
	m.G0 = b
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if J == 10 {
		goto m
	}
	c = l1
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if t == 10 {
		goto o
	}
	e = l2
	j = t
p:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	k = (v<<4 | j) & 255
	if k != 68 {
		goto q
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	w = o + n
	if base.B2i32(n < l) != base.B2i32(w < o) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	d = l
a:
	m.G0 = b + 32
	f = d
	goto c
s:
	if g == 119 {
		goto l
	}
	goto e
t:
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(as, base.F64_convert_i32_s(H))
	f = 0
	goto c
u:
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ar, base.F64_convert_i32_s(G))
	f = 0
	goto c
v:
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aq, ap)
	f = 0
	goto c
j:
	switch g - 69 {
	case 0:
		goto u
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto e
	case 15:
		goto t
	case 16:
		goto v
	default:
		goto s
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(i), base.F64_convert_i32_s(h))
	f = 0
	goto c
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = K + 8
	goto n
o:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	e = u + 8
	j = L
	goto p
w:
	Fn11648(m, l0, c, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	d = 0
	goto a
f:
	if v != 8 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	if x == 0 {
		goto g
	}
	R = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, c, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R != 0 {
		goto d
	}
	d = 0
	goto a
x:
	if k == 119 {
		goto w
	}
	goto f
y:
	aw = *(*float64)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aw, base.F64_convert_i32_s(O))
	d = 0
	goto a
z:
	av = *(*float64)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(av, base.F64_convert_i32_s(N))
	d = 0
	goto a
A:
	at = *(*float64)(unsafe.Add(a, uint32(e)))
	au = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(au, at)
	d = 0
	goto a
q:
	switch k - 69 {
	case 0:
		goto z
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto f
	case 15:
		goto y
	case 16:
		goto A
	default:
		goto x
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(o), base.F64_convert_i32_s(n))
	d = l
	goto a
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if X&254 == 4 {
		goto B
	}
	Z = Fn11649(m, c, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z == -1 {
		goto C
	}
D:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ab&254 == 4 {
		goto E
	}
	ad = Fn11649(m, e, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad != -1 {
		goto h
	}
C:
	Fn11650(m, 9225998, c, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	z = -1
	if l0 == c {
		d = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = z
	goto a
g:
	if j&255 != 8 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	y = *(*int32)(unsafe.Add(a, uint32(U)+92))
	if y == 0 {
		goto d
	}
	V = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 1, l0, c, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto d
	}
	d = 0
	goto a
b:
	return 0
h:
	if l0 == c {
		goto F
	}
G:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	A = ah | ai<<4&240
	if A != 68 {
		goto H
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = r + q
	if base.B2i32(q < p) == base.B2i32(B < r) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_s(r), base.F64_convert_i32_s(q))
	d = p
	goto a
B:
	aB = *(*int64)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aB
	goto D
E:
	aC = *(*int64)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	goto h
F:
	Fn11796(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	d = p
	goto a
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn11648(m, l0, b+16, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	d = 0
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	aA = *(*float64)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(aA, base.F64_convert_i32_s(ak))
	d = 0
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	az = *(*float64)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(az, base.F64_convert_i32_s(aj))
	d = 0
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	ax = *(*float64)(unsafe.Add(a, uint32(b)+16))
	ay = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(ax, ay)
	d = 0
	goto a
H:
	switch A - 69 {
	case 0:
		goto M
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto J
	case 15:
		goto L
	case 16:
		goto N
	default:
		goto K
	}
}
func Fn11957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[94])) = bb
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = Fn12018(m, bM, u+y, ah-u)
	a = m.M
	if bb < ai {
		goto D
	}
	bc = *(*int32)(unsafe.Add(a, _consts[94]))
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
	*(*int32)(unsafe.Add(a, _consts[94])) = be
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = Fn12018(m, bN, v+(l2+a4), i-v)
	a = m.M
	if be < ak {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, _consts[94]))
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
	*(*int32)(unsafe.Add(a, _consts[94])) = aF
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = Fn12018(m, br, o+w, S-o)
	a = m.M
	if aF < T {
		goto W
	}
	aG = *(*int32)(unsafe.Add(a, _consts[94]))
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
	*(*int32)(unsafe.Add(a, _consts[94])) = aX
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = Fn12018(m, bE, s+x, ab-s)
	a = m.M
	if aX < ac {
		goto as
	}
	aY = *(*int32)(unsafe.Add(a, _consts[94]))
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
	*(*int32)(unsafe.Add(a, _consts[94])) = a0
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = Fn12018(m, bF, t+(l2+Y), 65528-t)
	a = m.M
	if a0 < a1 {
		goto av
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[94]))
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
func Fn12025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bb = Fn27703(m, l0, l1, l2, l3, 0)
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
	c = Fn27977(m, n)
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
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	return -1
t:
	B = 4
	f = l3 + B
	g = l2 + B
	h = l1 + B
	a3 = *(*int32)(unsafe.Add(a, _consts[95]))
	a4 = *(*int32)(unsafe.Add(a, _consts[96]))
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
		ba = Fn27703(m, l0, l1, l2, l3, i)
		a = m.M
		F = ba
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 28
	F = -1
	goto g
k:
	Fn27978(m, c)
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
	bn = Fn12024(m, c, b, J)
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
	l = Fn27977(m, b<<3)
	a = m.M
	if l != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	P = -1
	goto n
P:
	ax = Fn12031(m, aw)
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
	bh = Fn12024(m, l, b, J)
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
	Fn27978(m, l)
	a = m.M
	P = bh
	goto n
aj:
	bg = Fn12031(m, aB)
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
	Fn27978(m, c)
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
func Fn12223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	cg = *(*int32)(unsafe.Add(a, _consts[97]))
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
	cp = *(*int32)(unsafe.Add(a, _consts[98]))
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
	cE = *(*int32)(unsafe.Add(a, _consts[97]))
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
	cH = *(*int32)(unsafe.Add(a, _consts[97]))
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
	cM = *(*int32)(unsafe.Add(a, _consts[97]))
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
	b8 = Fn27948(m, be, l1)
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
	b9 = Fn27948(m, am, l2)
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
	ca = Fn27948(m, an, l3)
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
	bH = Fn12158(m, ct, l1, bG)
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
	bO = Fn12158(m, cx, l2, bN)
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
	bV = Fn12158(m, cB, l3, bU)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[cJ].(func(*base.Module, int32))(m, g)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto b
	}
	c = -1
	goto a
af:
	cO = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[cO].(func(*base.Module, int32))(m, g)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[98]))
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
func Fn13218(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn13171(m, d)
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
	Fn13168(m, bf, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	D = Fn13219(m, bi, C)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if D == 0 {
		goto s
	}
t:
	bl = *(*int32)(unsafe.Add(a, _consts[98]))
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
	Fn13167(m, l0, w)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
k:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8503715
	Fn13163(m, l0, 12, 9313814, c+32)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		goto b
	}
a:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8591548
	Fn13163(m, l0, 23, 9313814, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8884158
	Fn13163(m, l0, 10, 9313814, c+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
p:
	ao = *(*int32)(unsafe.Add(a, _consts[97]))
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
	Fn12202(m, aq, 0, ar, 12, o+136)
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
	p = Fn12456(m, av)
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
	Fn12202(m, ax, 0, ay, 12, q+136)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = aA
x:
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	b = Fn13219(m, aB, p)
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
	Fn12202(m, aD, 0, aE, 12, r+136)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
i:
	A = Fn13176(m, L, b)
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
	Fn12202(m, aH, 0, aI, 12, s+136)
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
	Fn13168(m, a2, d)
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
	Fn13167(m, l0, h)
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
	aX = *(*int32)(unsafe.Add(a, _consts[98]))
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
	aV = *(*int32)(unsafe.Add(a, _consts[98]))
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
	aR = *(*int32)(unsafe.Add(a, _consts[98]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aN].(func(*base.Module, int32))(m, T)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto I
J:
	aP = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aP].(func(*base.Module, int32))(m, U)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto K
A:
	aZ = *(*int32)(unsafe.Add(a, _consts[98]))
	m.T0[aZ].(func(*base.Module, int32))(m, p)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto B
f:
	ab = Fn13178(m, t)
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
	Fn13167(m, l0, ad)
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
	Fn12202(m, a9, ac, ba, 12, u+136)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ad = ac
	goto M
N:
	Fn13167(m, l0, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
q:
	Fn13161(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto r
s:
	Fn13161(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto t
d:
	ag = Fn13178(m, D)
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
	Fn12202(m, bq, ah, br, 12, v+136)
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
func Fn13301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, aF, aG, h, aH, D, i, j, E, k, aI, F, l, G, H, I int32
	var aJ, J, aK, aL, K, L, aM, N, n, O, o, aN, P, p, q, Q int32
	var R, aO, S, aP, aQ, T, U, V, e, b, aR, r, s, W, X, Y int32
	var aS, Z, aT, aU, aa, ab, ac, ad, ae, t, f, af, u, ag, ah, v int32
	var ai, w, aj, x, ak, al, aV, am, aW, aX, an, ao, ap, y, c, aY int32
	var z, A, aq, ar, as, aZ, at, a0, a1, au, av, a2, a3, d, aw, ax int32
	var a4, g, B, a5, ay, az, aA, aB, a6, aC, a7, a8, aD, aE, a9 int32
	C = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	if aF == C {
		goto b
	}
	h = C
c:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	D = aH + h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if j == 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[104]))))
	n = N << 2
	O = l1 + n
	o = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1030)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1028)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	q = int32(int64(aN) | int64(P<<(uint(p)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(q)
	if 16-o < p {
		goto e
	}
	e = q
	b = o + p
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = b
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
	ag = int32(uint32(u)>>7) + 23307232
j:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	v = ah << 2
	ai = l2 + v
	w = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+2)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	x = int32(int64(af) | int64(aj<<(uint(f)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(x)
	if 16-w < f {
		goto k
	}
	y = x
	c = f + w
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = c
	if uint32(ah) < 4 {
		aw = c
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	z = u - aY
	A = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108])))
	if 16-A < c {
		goto n
	}
	a3 = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(a3)
	d = c + A
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = d
	aw = d
m:
	ax = h + 3
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99])))
	if uint32(ax) < uint32(a4) {
		h = ax
		goto c
	}
	g = aw
o:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1026)))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1024)))
	az = int32(int64(a5) | int64(ay<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(az)
	if 16-B < g {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = g + B
	return
b:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	g = aG
	goto o
d:
	E = l1 + i<<2
	k = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	G = int32(int64(aI) | int64(F<<(uint(l)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(G)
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
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(a, uint32(J+aK))) = uint8(aL)
	K = 16
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	aM = int32(uint32(F) >> (uint(K-L) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(aM)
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
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(a, uint32(S+aP))) = uint8(aQ)
	T = 16
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	V = int32(uint32(P) >> (uint(T-U) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(V)
	e = V
	b = o + U - T
	goto f
g:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	r = i - aR
	s = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	if 16-s < b {
		goto q
	}
	ad = int32(int64(e) | int64(r<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(ad)
	ae = ad
	t = b + s
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = t
	f = t
	af = ae
	goto h
q:
	W = int32(int64(e) | int64(r<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X + Y
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(X+aS))) = uint8(W)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z + Y
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(a, uint32(Z+aT))) = uint8(aU)
	aa = 16
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	ac = int32(uint32(r&65535) >> (uint(aa-ab) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(ac)
	ae = ac
	t = ab + s - aa
	goto r
i:
	ag = 23306976 + u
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
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(a, uint32(am+aW))) = uint8(aX)
	an = 16
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	ap = int32(uint32(aj) >> (uint(an-ao) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(ap)
	y = ap
	c = ao + w - an
	goto l
n:
	aq = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ar + as
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ar+aZ))) = uint8(aq)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = at + as
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(a, uint32(at+a0))) = uint8(a1)
	au = 16
	av = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	a2 = int32(uint32(z&65535) >> (uint(au-av) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(a2)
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
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))))
	*(*uint8)(unsafe.Add(a, uint32(aC+a7))) = uint8(a8)
	aD = 16
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100])))
	a9 = int32(uint32(ay) >> (uint(aD-aE) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))) = aE + B - aD
	return
}
func Fn14582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aK = Fn16089(m, b+32, aG, H)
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
	aS = Fn16067(m, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn14173(m, l1, aS, u, 0)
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
	Fn15843(m, bk, d, 8979645, 287)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn15843(m, c, bm, 8979645, 288)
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
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8979645, 176, 8415909)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 13, 217, v, v)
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
	e = Fn14121(m, l4, b+220, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if e <= 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	a6 = Fn15483(m, l5, 0, b+212, a5, e)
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
	i = Fn15838(m, L, 8979645, 268)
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
	bc = Fn15483(m, l5, i, b+216, N, e)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto w
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn14085(m, l3, i, bh)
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
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8979645, 188, 8415909)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 13, 217, x, x)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8893003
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
	ae = Fn15652(m, l, b+160)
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
	q = Fn14170(m, A, j+12, o)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if q == 0 {
		goto D
	}
	av = Fn14178(m, l2, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14172(m, q)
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
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8979645, 200, 8415909)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 13, 198, y, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	p = Fn14170(m, 0, b+12, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if p == 0 {
		goto F
	}
	an = Fn14178(m, l1, p)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14172(m, p)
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
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8979645, 153, 9060303)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 13, 110, z, z)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
D:
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8979645, 153, 9060303)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 13, 110, B, B)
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
	Fn14959(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn14960(m, 8979645, 222, 8415909)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 13, 524294, F, F)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = 0
	d = E
	goto b
l:
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8979645, 231, 8415909)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 13, 217, s, s)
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
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8979645, 242, 8415909)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 13, 198, t, t)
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
	aX = Fn16067(m, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn14173(m, l2, aX, u, 0)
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
	Fn14959(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn14960(m, 8979645, 258, 8415909)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 13, 786691, J, J)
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
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8979645, 264, 8415909)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 13, 524294, K, K)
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
	Fn14959(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn14960(m, 8979645, 276, 8415909)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 13, 524294, P, P)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	c = i
	d = e
	goto b
}
func Fn14674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eh = Fn14384(m, l0, l1, 23367696, l3)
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
	ej = 23367696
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
	ac = *(*int32)(unsafe.Add(a, _consts[109]))
	el = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if el&4 == 0 {
		goto q
	}
r:
	v = *(*int32)(unsafe.Add(a, _consts[111]))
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
	r = 23368800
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
	d6 = 23368624
	bv = 0
	d7 = m.G0
	h = d7 - 16
	if l1 == 0 {
		goto af
	}
	P = *(*int32)(unsafe.Add(a, _consts[112]))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if d8&4 == 0 {
		goto ag
	}
ah:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, _consts[113]))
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
	ea = *(*int32)(unsafe.Add(a, _consts[113]))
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
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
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
	ad = *(*int32)(unsafe.Add(a, _consts[111]))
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
	eu = Fn14344(m, l0, l1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto d
	}
	L = base.B2i32(eu != 0)
	goto c
N:
	ew = Fn14345(m, l0, 17)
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
func Fn16172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	l = Fn16444(m)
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
	Fn14959(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn14960(m, 8976790, y, 8797328)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 35, w, H, H)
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
	Fn17028(m, z)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Fn16528(m, A)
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
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8976790, 49, 8797328)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 35, 105, I, I)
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
	aG = Fn16176(m, l0, B, B)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		g = B
		goto c
	}
	J = 9355702
	aI = Fn16176(m, l0, J, 0)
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
	aK = Fn16176(m, l0, l1, -1)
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
	aQ = Fn16077(m, aP)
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
	e = Fn14094(m, N, 23540684, P, Q)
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
	G = Fn14952(m)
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
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 10262
	goto A
I:
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8986052, 199, 8551513)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 35, 121, K, K)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = 0
	goto j
J:
	Fn14959(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14960(m, 8986052, 204, 8551513)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 35, 101, O, O)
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
	V = Fn15852(m, T, 8987398, 501)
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
	Fn16460(m, e, 10258)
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
	Fn15841(m, U, 8987398, 497)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	goto Y
k:
	Fn16214(m, f)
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
	Fn16460(m, d, 10258)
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
	Fn16448(m, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	return 1
m:
	Fn16460(m, d, 10258)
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
	bg = Fn16077(m, bf)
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
	bM = Fn16173(m, r, g, l2, b, bK, bL)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn16460(m, r, 10259)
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
	bw = Fn16077(m, bv)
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
	bj = Fn16077(m, bi)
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
	bt = Fn14094(m, ab, 23540636, ad, ae)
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
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8986052, 78, 8995841)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 35, 121, aa, aa)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	D = 0
	goto o
au:
	Fn14959(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn14960(m, 8986052, 83, 8995841)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	ac = 0
	Fn14961(m, 35, 101, ac, ac)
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
	bI = Fn16169(m, bC, 23540636, g, -1, bF, bG, bH)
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
	Fn14959(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn14960(m, 8986052, 159, 8994499)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 35, 101, ag, ag)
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
	bV = Fn14963(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	bY = Fn16836(m, h, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn14964(m)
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
	Fn17028(m, h)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto p
aG:
	b2 = Fn16829(m, l4, h, 0)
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
	Fn15598(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto C
D:
	cf = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn17028(m, cf)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto E
}
func Fn16672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	v = Fn16076(m, b+256, 80, u, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v <= 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 256
	x = Fn14268(m, l2, 9312383, b+240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x <= 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l3
	z = Fn14268(m, l2, 9336502, b+224)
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
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 9355702
	f = l3 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	D = Fn14268(m, l2, 8557551, b+208)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D <= 0 {
		c = d
		goto a
	}
	F = Fn14245(m, l2, 9355079)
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
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l3
	Q = Fn14268(m, l2, 9337275, b+160)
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
	T = Fn16076(m, b+336, 80, S, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T <= 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b + 336
	V = Fn14268(m, l2, 9312402, b+144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f
	X = Fn14268(m, l2, 9336514, b+128)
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
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l3
	J = Fn14268(m, l2, 9308026, b+192)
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
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l3
	O = Fn14268(m, l2, 9307981, b+176)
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
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	ai = Fn14268(m, l2, 9337124, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai <= 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 9355702
	k = l3 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	ak = Fn14268(m, l2, 9336932, b+96)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if ak <= 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = Fn16809(m, l2, am, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an <= 0 {
		goto n
	}
	ap = Fn14245(m, l2, 9355080)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	aa = Fn14268(m, l2, 9295486, b+16)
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
	ae = Fn14268(m, l2, 8558088, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae <= 0 {
		c = d
		goto a
	}
	ag = Fn14245(m, l2, 9355080)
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
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	as = Fn14268(m, l2, 9337200, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as <= 0 {
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	l = l3 + 16
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	au = Fn14268(m, l2, 9296285, b - -64)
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
	ay = Fn14043(m, l2, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay <= 0 {
		goto u
	}
	aA = Fn14245(m, l2, 9355080)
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	aM = Fn14268(m, l2, 9296605, b+32)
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
	aQ = Fn16810(m, l2, aO, aP)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	aE = Fn14268(m, l2, 9295879, b+48)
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
	aI = Fn16967(m, l2, n, aH, l3+20)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI <= 0 {
		c = n
		goto a
	}
	aK = Fn14245(m, l2, 9355080)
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
func Fn17158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = 23601072
i:
	b = r + l2
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 1020
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>22)&P)+uint32(_consts[115]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>14)&P)+uint32(_consts[116]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>6)&P)+uint32(_consts[117]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(g&255<<2)+uint32(_consts[118]))))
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
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(h&255<<2)+uint32(_consts[115]))))
	aO = *(*int32)(unsafe.Add(a, uint32(b+208)))
	T = 1020
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>22)&T)+uint32(_consts[116]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>14)&T)+uint32(_consts[117]))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>6)&T)+uint32(_consts[118]))))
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
	A = 23601072
j:
	d = l2 + z
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	i = *(*int32)(unsafe.Add(a, uint32(d+172)))
	B = 1020
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>14)&B)+uint32(_consts[116]))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>6)&B)+uint32(_consts[117]))))
	W = 16
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i&255<<2)+uint32(_consts[118]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>22)&B)+uint32(_consts[115]))))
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
	F = 23601072
k:
	e = p + l2
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 1020
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>22)&G)+uint32(_consts[115]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>14)&G)+uint32(_consts[116]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>6)&G)+uint32(_consts[117]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(f&255<<2)+uint32(_consts[118]))))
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
func Fn18434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn16444(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if b != 0 {
		goto v
	}
w:
	d = Fn16444(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if d != 0 {
		goto x
	}
y:
	e = Fn16444(m)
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
	Fn14959(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn14960(m, 8974891, 484, 8435589)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	as = 0
	Fn14961(m, 57, 524303, as, as)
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
	Fn16448(m, g)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn16448(m, h)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn16448(m, i)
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
	Fn14959(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn14960(m, 8974891, 475, 8435589)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ar = 0
	Fn14961(m, 57, 786690, ar, ar)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12698
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 12698
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 12698
	goto A
B:
	G = l2 & 1
	if G != 0 {
		goto C
	}
	if l2&2 == 0 {
		goto D
	}
	H = 9156962
	I = 9156827
	x = 8411316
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
	Fn16393(m, l1, b, d, e)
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
	bt = Fn14268(m, l0, 9343581, c+112)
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
	H = 9156953
	I = 9156821
	x = 8411301
	goto j
D:
	H = l
	I = l
	x = 8410621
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
	bw = Fn15132(m, l0, H, bv)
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
	bz = Fn15132(m, l0, I, by)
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
	bC = Fn15132(m, l0, 9156804, bB)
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
	bH = Fn15132(m, l0, 9158132, af)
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
	bM = Fn15132(m, l0, 9158113, ah)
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
	bR = Fn15132(m, l0, 9158121, ai)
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
	bW = Fn15132(m, l0, 9158102, ak)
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
	b1 = Fn15132(m, l0, 9156837, al)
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
	b4 = Fn14268(m, l0, 9157882, c+96)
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
	b9 = Fn15132(m, l0, s, D)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = r
	cb = Fn14268(m, l0, 9157855, c+80)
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
	cg = Fn15132(m, l0, t, E)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = r
	ci = Fn14268(m, l0, 9157867, c - -64)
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
	cn = Fn15132(m, l0, u, F)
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
	br = Fn14268(m, l0, 9343649, c+128)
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
	cv = *(*int32)(unsafe.Add(a, _consts[119]))
	cW = *(*int64)(unsafe.Add(a, uint32(k)))
	cX = *(*int64)(unsafe.Add(a, _consts[120]))
	cY = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	cZ = *(*int64)(unsafe.Add(a, _consts[121]))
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
	cD = Fn14268(m, l0, 9336751, 0)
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
		o = 23545632
		goto c
	}
	a0 = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a0
	if v == 64 {
		goto a6
	}
	a1 = 9355702
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	cG = Fn14268(m, l0, 9308197, c+48)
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
		p = 23545632
		goto d
	}
	a3 = 0
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a2
	a4 = 9355702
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
	cJ = Fn14268(m, l0, 9308165, c+32)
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
	a7 = 9355702
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a7
	cL = Fn14268(m, l0, 9308264, c+16)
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
	a8 = 9355702
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a8
	cN = Fn14268(m, l0, 9308051, c)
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
	cr = *(*int32)(unsafe.Add(a, _consts[119]))
	cS = *(*int64)(unsafe.Add(a, uint32(k)))
	cT = *(*int64)(unsafe.Add(a, _consts[120]))
	cU = *(*int64)(unsafe.Add(a, uint32(l1+56)))
	cV = *(*int64)(unsafe.Add(a, _consts[121]))
	aY = base.B2i32(base.I64_extend_i32_u(cq^cr)|(cS^cT|(cU^cV)) == 0)
bq:
	if aY != 0 {
		goto e
	}
	cs = Fn14268(m, l0, 9344493, 0)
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
	cw = Fn14268(m, l0, 9306434, 0)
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
	o = 23545680
	goto c
a3:
	o = 23545672
	goto c
a1:
	o = 23545664
	goto c
a0:
	o = 23545656
	goto c
aZ:
	o = 23545648
	goto c
a2:
	o = 23545640
	goto c
a6:
	a1 = 9229618
	goto a7
a8:
	a2 = 9201365
	goto a9
d:
	cI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a3 = cI
	goto bg
bf:
	p = 23545680
	goto d
be:
	p = 23545672
	goto d
bc:
	p = 23545664
	goto d
bb:
	p = 23545656
	goto d
ba:
	p = 23545648
	goto d
bd:
	p = 23545640
	goto d
bh:
	a5 = 9229618
	goto bi
bj:
	a6 = a4
	goto bk
bl:
	a7 = 9229618
	goto bm
bn:
	a8 = 9229618
	goto bo
}
func Fn18488(m *base.Module, l0 int32, l1 int32) int32 {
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
	aJ = Fn15924(m, h, c+108, T)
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
	Fn15012(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = Fn15034(m, aP, c+112, c+16)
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
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	Fn14960(m, 8982832, 311, 8529545)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	W = 0
	Fn14961(m, 57, 183, W, W)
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
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	Fn14960(m, 8965846, F, 8611571)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn14961(m, 57, 252, 8908320, c)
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
	an = Fn27948(m, 8867296, b+15)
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
	az = Fn27948(m, 8815412, b+5)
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
	ay = Fn27948(m, 8685522, b+5)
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
	ax = Fn27948(m, 8522728, b+11)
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
	aE = Fn15907(m, f, c+16)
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
	aG = Fn15924(m, j, c+108, 80)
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
	aY = Fn15926(m, k, c+16, J, c+12)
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
	Fn15841(m, a0, 8982832, 339)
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
	aL = Fn15924(m, g, c+108, 80)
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
	aV = Fn15912(m, i, c+16)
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
func Fn18572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, af, g, ag, ah, l, ai, aj, ak, al, v, am, an, ao, w, ap int32
	var aq, ar, x, as, at, au, av, p, y, aw, H, ax, ay, az, aA, aB int32
	var aC, aD, z, b, aE, I, aF, aG, aH, A, J, q, j, aI, K, L int32
	var aJ, r, N, O, P, Q, R, aK, aL, i, S, B, e, aM, aN, aO int32
	var T, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, C, a1, D int32
	var n, s, U, k, f, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, E, bh, V, W, c, d, bi, X, F, G, Y, Z int32
	var bj, bk, aa, bl, t, u, bm, ab, ac, ad, bn, o int32
	var ae, bo, bp, bq int64
	h = 0
	af = m.G0
	g = af - 80
	m.G0 = g
	ag = Fn18573(m, l0, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		o = h
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if at != 0 {
		goto k
	}
	b = Fn15489(m, l)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if I == 0 {
		goto e
	}
	if b == I {
		goto e
	}
	Y = 154
	Z = 347
m:
	Fn14959(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn14960(m, 8984205, Z, 8777926)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aa = 0
	Fn14961(m, 57, Y, aa, aa)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	t = b
	u = h
d:
	Fn15844(m, l1, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = t
	ac = u
	ad = 0
n:
	Fn15843(m, ac, ab, 8984205, 373)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	o = ad
c:
	m.G0 = g + 80
	return o
a:
	return 0
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ai != 0 {
		goto o
	}
p:
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8984205, 321, 8777926)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 57, 114, v, v)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	o = v
	goto c
q:
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8984205, 326, 8777926)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 57, 150, w, w)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	o = w
	goto c
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 0 {
		goto q
	}
	goto p
j:
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8984205, 332, 8777926)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 57, 105, x, x)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = x
	goto c
f:
	if X != 0 {
		ab = F
		ac = G
		ad = 1
		goto n
	}
	t = F
	u = G
	goto d
k:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = l2
	p = g + 32
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g + 76
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(p))) = 8773817
	y = g + 12
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(y))) = ae
	aw = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = aw
	bo = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+60)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = bp
	H = 0
	ax = Fn15493(m, l, g+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		z = H
		goto g
	}
	az = Fn15491(m, l, av, au)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		z = H
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+76))
	aC = Fn15492(m, l, l1, 0, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	z = base.B2i32(aC != 0)
g:
	X = z
	F = 0
	G = h
	goto f
l:
	t = 0
	u = h
	goto d
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aF != 0 {
		goto r
	}
	aG = base.I32_div_u_s(l2, b)
	bq = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	if int64(uint64(base.I64_extend_i32_u(aG))>>(uint(bq)%64)) != 0 {
		Y = 105
		Z = 355
		goto m
	}
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aH != 0 {
		goto s
	}
	q = 0
t:
	j = Fn15839(m, b, 8984205, 363)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if j == 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = m.G0
	i = aL - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+11)) = uint8(S)
	if r == S {
		goto h
	}
	if r == 0 {
		goto h
	}
	base.MemoryCopy(m, j, aJ, r)
h:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16777216
	B = base.I32_div_s(aK, int32(8))
	e = Fn15488(m, K)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if e == 0 {
		goto v
	}
	if L == 1 {
		goto w
	}
x:
	T = i - B + 8
	aP = Fn15491(m, e, T, B)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		c = e
		d = h
		goto b
	}
	aR = Fn15491(m, e, N, O)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		c = e
		d = h
		goto b
	}
	if R != 0 {
		goto y
	}
z:
	aV = Fn15491(m, e, P, Q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		c = e
		d = h
		goto b
	}
	if q != 0 {
		goto A
	}
B:
	aZ = Fn15492(m, e, j, 0, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		c = e
		d = h
		goto b
	}
	if uint32(l2) < uint32(b) {
		goto C
	}
	C = b
D:
	if C != 0 {
		goto E
	}
F:
	Fn15487(m, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if uint32(l2) <= uint32(b) {
		goto G
	}
	D = b
	n = 2
	s = l2 - b
H:
	U = 8
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = int32(uint32((n^base.I32_rotr(n, int32(16)))&-16711936)>>(uint(U)%32)) ^ base.I32_rotr(n, U)
	k = 0
	f = Fn15488(m, K)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if f == 0 {
		goto I
	}
	if base.B2i32(L != 1) == 0 {
		goto J
	}
K:
	a5 = Fn15491(m, f, T, B)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		c = f
		d = k
		goto b
	}
	a7 = Fn15491(m, f, N, O)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		c = f
		d = k
		goto b
	}
	if R != 0 {
		goto L
	}
M:
	bb = Fn15491(m, f, P, Q)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		c = f
		d = k
		goto b
	}
	if q != 0 {
		goto N
	}
O:
	bf = Fn15492(m, f, j, 0, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 0 {
		c = f
		d = k
		goto b
	}
	if uint32(s) < uint32(b) {
		goto P
	}
	E = b
Q:
	if E != 0 {
		goto R
	}
S:
	Fn15487(m, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	V = 1
	W = b + D
	if uint32(W) < uint32(l2) {
		D = W
		n = n + V
		s = s - b
		goto H
	}
	c = 0
	d = V
b:
	Fn15487(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	m.G0 = i + 16
	X = d
	F = b
	G = j
	goto f
s:
	A = l2 << 3
	J = 8
	q = int32(uint32((A^base.I32_rotr(A, int32(16)))&-16711936)>>(uint(J)%32)) ^ base.I32_rotr(A, J)
	goto t
u:
	t = b
	u = 0
	goto d
v:
	c = 0
	d = h
	goto b
w:
	aN = Fn15491(m, e, j, r)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		c = e
		d = h
		goto b
	}
	goto x
y:
	aT = Fn15491(m, e, i+11, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		c = e
		d = h
		goto b
	}
	goto z
A:
	aX = Fn15491(m, e, i+12, 4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		c = e
		d = h
		goto b
	}
	goto B
C:
	C = l2
	goto D
E:
	base.MemoryCopy(m, l1, j, C)
	goto F
G:
	c = 0
	d = 1
	goto b
I:
	c = 0
	d = k
	goto b
J:
	a3 = Fn15491(m, f, j, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		c = f
		d = k
		goto b
	}
	goto K
L:
	a9 = Fn15491(m, f, i+11, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		c = f
		d = k
		goto b
	}
	goto M
N:
	bd = Fn15491(m, f, i+12, 4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		c = f
		d = k
		goto b
	}
	goto O
P:
	E = s
	goto Q
R:
	base.MemoryCopy(m, l1+D, j, E)
	goto S
}
func Fn19133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn14959(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14960(m, 8983602, 379, 8791035)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 57, 185, A, A)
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
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8983602, 359, 8791035)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 57, 181, x, x)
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
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8983602, 371, 8791035)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 57, 195, y, y)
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
	s = Fn19137(m, l0, b+8, v, q, r, l2)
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
	ah = 23705328
v:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, bs, s, bt, i, ah, t)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn19138(m, l0, bx, s)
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
	bD = Fn27713(m, 0, aq, j+8)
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
	Fn14959(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn14960(m, 8983602, 377, 8791035)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 57, 192, z, z)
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
	N = Fn15762(m, L, 6)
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
	p = Fn15838(m, o, 8983602, 319)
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
	Fn15841(m, p, 8983602, 326)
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
	X = *(*int32)(unsafe.Add(a, _consts[122]))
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
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8983602, 423, 8791035)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 57, 190, ab, ab)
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
	u = Fn15838(m, f, 8983602, 394)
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
	Fn14959(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14960(m, 8983602, 400, 8791035)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 57, 190, F, F)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c = f
	goto b
J:
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8983602, 391, 8791035)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 57, 190, D, D)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = d
	goto b
K:
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8983602, 396, 8791035)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 57, 190, E, E)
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
	Y = *(*int32)(unsafe.Add(a, _consts[123]))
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
	Fn14959(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn14960(m, 8983602, 442, 8791035)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 57, 189, ag, ag)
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
	Fn14959(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn14960(m, 8983602, 449, 8791035)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 57, 188, ai, ai)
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
	an = *(*int32)(unsafe.Add(a, _consts[124]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[125]))
	if ao == 0 {
		goto Q
	}
	ap = ao
	goto P
}
func Fn19547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	n = Fn19541(m, l3, l4, l0+8, ba, bb, b, b+1036)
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
	bx = Fn19540(m, l, b+1124, b+1072, B, b+1136, b+1040)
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
	Fn15844(m, e, 32)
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
	Fn15844(m, b+1072, 49)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn15844(m, b+1040, 32)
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
	Fn15844(m, b, 1024)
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
	Fn14959(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn14960(m, 8987630, 177, 8716203)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 57, 128, z, z)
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
	bE = Fn17898(m, l, aS, b+1124, e, B, aT, e)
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
	Fn15843(m, n, aj, 8987630, 339)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	u = g
	goto d
}
func Fn20546(m *base.Module, l0 int32, l1 int32) int32 {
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
	aB = Fn20651(m, 0, S, l1, -1)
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
	aM = Fn19877(m, i, j, r)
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
	U = Fn20098(m, aR, aS, C, aG&255, 0)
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
	aZ = Fn20651(m, Z, aW, aY, Z)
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
	Fn20768(m, d, b, F+-56)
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
	ae = Fn20651(m, 0, l1, ad, H)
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
	Fn20768(m, d, b, l1)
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
	Fn19917(m, d, 8528196, c)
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
	aH = Fn19876(m, i, r)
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
func Fn20865(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, ep, h, eq, l, n, aA, er, es, b9, F, et, eu, ev, ew, G int32
	var ca, cb, ex, ey, ez, eA, o, cc, p, aB, eB, eC, cd, H, eD, eE int32
	var eF, eG, eH, eI, ce, cf, eJ, W, aC, aD, cg, eK, X, eL, eM, eN int32
	var eO, ch, eP, eQ, aE, i, ci, Y, eR, cj, Z, ck, eS, cl, aF, eT int32
	var cm, eU, eV, cn, eW, co, aG, eX, I, eY, aH, cp, aI, d, b, J int32
	var eZ, cq, aJ, e0, cr, e1, e2, aK, e3, e4, e5, cs, aa, ct, e6, cu int32
	var e7, e8, e9, fa, fb, cv, fc, cw, fd, cx, cy, fe, ff, fg, aL, aM int32
	var fh, aN, cz, aO, fi, cA, cB, aP, fj, aQ, ab, cC, fk, fl, cD, fm int32
	var fn, aR, cE, fo, fp, fq, cF, cG, cH, ac, aS, fr, fs, ft, aT, aU int32
	var fu, fv, cI, cJ, fw, fx, cK, aV, cL, fy, aW, aX, fz, fA, aY, fB int32
	var fC, ad, ae, K, cM, cN, cO, fD, cP, aZ, L, a0, a1, cQ, a2, a3 int32
	var cR, a4, cS, N, cT, cU, cV, fE, a5, a6, O, fF, a7, fG, fH, a8 int32
	var a9, ba, af, e, c, P, fI, cW, bb, fJ, cX, fK, fL, bc, fM, fN int32
	var fO, cY, ag, cZ, fP, c0, fQ, fR, fS, fT, fU, c1, fV, c2, fW, c3 int32
	var c4, fX, fY, fZ, bd, be, f0, bf, c5, bg, f1, c6, c7, bh, f2, bi int32
	var ah, c8, f3, f4, c9, f5, f6, bj, da, f7, f8, f9, db, dc, dd, ai int32
	var bk, ga, gb, gc, bl, bm, gd, ge, de, df, gf, gg, dg, bn, dh, gh int32
	var bo, bp, gi, gj, bq, gk, gl, aj, ak, Q, di, dj, dk, gm, dl, br int32
	var R, bs, bt, dm, bu, bv, dn, bw, do, S, dp, dq, dr, gn, bx, by int32
	var T, gp, bz, gq, gr, bA, al, ds, bB, am, bC, bD, gs, bE, dt, gt int32
	var du, dv, an, gu, dw, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG int32
	var dx, gH, gI, q, gJ, dy, gK, r, ao, U, dz, dA, bF, dB, ap, dC int64
	var dD, bG, aq, dE, bH, dF, bI, bJ, dG, dH, dI, s, y, bK, dJ, dK int64
	var dL, bL, bM, ar, bN, dM, dN, j, gL, gM, gN, gO, dO, dP, dQ, as int64
	var dR, bO, dS, dT, t, dU, dV, at, bP, bQ, dW, bR, z, bS, u, dX int64
	var dY, A, f, au, V, dZ, d0, bT, d1, av, d2, d3, bU, aw, d4, bV int64
	var d5, bW, bX, d6, d7, d8, v, B, bY, d9, ea, eb, bZ, b0, ax, b1 int64
	var ec, ed, k, gP, gQ, gR, gS, ee, ef, eg, ay, eh, b2, ei, ej, w int64
	var ek, el, az, b3, b4, em, b5, C, b6, x, en, eo, D, g int64
	var b7, b8 float64
	_, _, _, _ = ew, eG, gA, gC
	E = 0
	dx = 0
	ep = m.G0
	h = ep - 320
	m.G0 = h
	eq = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(eq)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if aA&36 != 0 {
		goto ac
	}
	if aA&8 != 0 {
		goto ad
	}
	if aA&18 == 0 {
		q = dx
		goto f
	}
	er = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if er == 0 {
		q = dx
		goto f
	}
	es = m.G0
	b9 = 16
	F = es - b9
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	ew = Fn20042(m, et, F+8, eu, ev)
	a = m.M
	gI = *(*int64)(unsafe.Add(a, uint32(F)+8))
	m.G0 = F + b9
	q = gI
f:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if G == 0 {
		o = E
		goto p
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(G)+16)))
	cb = 514
	if ca&cb != cb {
		goto w
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(G)+18)))
	if ex != 1 {
		goto w
	}
	ey = *(*int32)(unsafe.Add(a, uint32(G)+8))
	o = ey
p:
	cc = base.I32_wrap_i64(q)
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if aB&36 != 0 {
		goto ae
	}
	if aB&8 != 0 {
		goto af
	}
	dy = 0
	if aB&18 == 0 {
		r = dy
		goto g
	}
	eB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if eB == 0 {
		r = dy
		goto g
	}
	eC = m.G0
	cd = 16
	H = eC - cd
	m.G0 = H
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 0
	eD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+18)))
	eG = Fn20042(m, eD, H+8, eE, eF)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(H)+8))
	m.G0 = H + cd
	r = gK
g:
	eH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(eH+cc<<4)))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+364))
	*(*int32)(unsafe.Add(a, uint32(l)+364)) = 0
	cf = Fn20853(m, h+32, eI, l, o, base.B2i32(cc == 1))
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto e
	}
	if cf == 0 {
		goto ag
	}
	X = cf
ah:
	Fn20860(m, h+32)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(l)+364)) = ce
	eM = *(*int32)(unsafe.Add(a, uint32(l0)))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+16)))
	if eN&1 == 0 {
		goto x
	}
	if X != 2 {
		goto ai
	}
	ch = 8589549
aj:
	Fn19995(m, l0, ch, -1, 1, 0)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto e
	}
x:
	m.G0 = h + 320
	return
ac:
	gH = *(*int64)(unsafe.Add(a, uint32(n)))
	q = gH
	goto f
ad:
	b7 = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.F64_lt(b7, float64(-9.223372036854775e+18)) != 0 {
		goto ak
	}
	if base.F64_gt(b7, float64(9.223372036854775e+18)) != 0 {
		goto al
	}
	q = base.I64_trunc_sat_f64_s(b7)
	goto f
ak:
	q = int64(-9223372036854775807 - 1)
	goto f
al:
	q = 9223372036854775807
	goto f
w:
	if ca&1 != 0 {
		o = E
		goto p
	}
	ez = Fn19870(m, G, 1)
	a = m.M
	eA = m.ExcPending
	if eA == 0 {
		o = ez
		goto p
	}
e:
	return
ae:
	gJ = *(*int64)(unsafe.Add(a, uint32(p)))
	r = gJ
	goto g
af:
	b8 = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(b8, float64(-9.223372036854775e+18)) != 0 {
		goto am
	}
	if base.F64_gt(b8, float64(9.223372036854775e+18)) != 0 {
		goto an
	}
	r = base.I64_trunc_sat_f64_s(b8)
	goto g
am:
	r = int64(-9223372036854775807 - 1)
	goto g
an:
	r = 9223372036854775807
	goto g
ao:
	eQ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aE = eQ + aD*12
	i = *(*int32)(unsafe.Add(a, uint32(h)+312))
	if aD < aC-1 {
		goto ap
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aE-12)))
	eW = *(*int32)(unsafe.Add(a, uint32(i)))
	if cn != eW {
		goto aq
	}
	I = i
ar:
	eY = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aH = eY
as:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(h)+316)) = cp
	aI = cp
at:
	d = aI + aH
	b = h + 316
	ao = 0
	U = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[126]))))
	switch eZ {
	case 0:
		goto au
	case 1:
		goto av
	case 2, 27:
		t = U
		goto h
	case 3:
		goto y
	case 4, 5:
		goto aw
	case 6:
		goto ax
	case 7:
		goto ay
	case 8:
		goto az
	case 9:
		goto aA
	case 10:
		goto aB
	case 11:
		goto aC
	case 12:
		goto aD
	case 13:
		goto aE
	case 14:
		goto aF
	case 15:
		goto aG
	case 16:
		goto aH
	case 17:
		goto aI
	case 18:
		goto aJ
	case 19:
		goto aK
	case 20:
		goto aL
	case 21:
		goto aM
	case 22:
		goto aN
	case 23:
		goto aO
	case 24:
		goto aP
	case 25:
		goto aQ
	case 26:
		goto aR
	default:
	case 29:
		goto aS
	case 30:
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
c:
	A = 1
j:
	f = A
a:
	a8 = aI + base.I32_wrap_i64(f)
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+316))
	if a9&-2 == 184 {
		aI = a8
		goto at
	}
	if a9 != 22 {
		bC = a8
		bD = a9
		goto z
	}
	ba = a8
	af = 1
aU:
	e = ba + aH
	c = h + 316
	au = 0
	V = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[126]))))
	switch fI {
	case 0:
		goto aV
	case 1:
		goto aW
	case 2, 27:
		w = V
		goto i
	case 3:
		goto A
	case 4, 5:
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
	case 15:
		goto a7
	case 16:
		goto a8
	case 17:
		goto a9
	case 18:
		goto ba
	case 19:
		goto bb
	case 20:
		goto bc
	case 21:
		goto bd
	case 22:
		goto be
	case 23:
		goto bf
	case 24:
		goto bg
	case 25:
		goto bh
	case 26:
		goto bi
	default:
	case 29:
		goto bj
	case 30:
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
d:
	D = 1
k:
	g = D
b:
	bA = ba + base.I32_wrap_i64(g)
	al = *(*int32)(unsafe.Add(a, uint32(h)+316))
	switch al - 22 {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
	if al != 186 {
		bB = al
		am = af
		goto q
	}
	bC = bA
	bD = al
z:
	gs = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bE = gs + bC
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bE
	if bD != 25 {
		aH = bE
		goto as
	}
	dt = bE - 1
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = dt
	gt = *(*int32)(unsafe.Add(a, uint32(W)+44))
	du = dt
	dv = o + gt
bn:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = dv
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = du - o
	an = Fn20047(m, l, 8558252, h+16)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto e
	}
	dw = -1
	Fn19995(m, l0, an, dw, 1, dw)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto e
	}
	if an != 0 {
		goto bo
	}
bp:
	Fn20860(m, h+32)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+364)) = ce
	goto x
ag:
	W = *(*int32)(unsafe.Add(a, uint32(h)+280))
	if W == 0 {
		goto B
	}
	aC = int32(*(*int16)(unsafe.Add(a, uint32(W)+34)))
	if aC == 1 {
		goto B
	}
	aD = base.I32_wrap_i64(r)
	if aD < aC {
		goto ao
	}
B:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 122761
	*(*int32)(unsafe.Add(a, uint32(h))) = 8645452
	cg = 11
	Fn19851(m, cg, 9005116, h)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto e
	}
	X = cg
	goto ah
ai:
	eO = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[127])))
	ch = eO
	goto aj
ap:
	ci = *(*int32)(unsafe.Add(a, uint32(aE)))
	if ci == 0 {
		Z = E
		goto r
	}
	if i == 0 {
		Z = E
		goto r
	}
	Y = i
bq:
	eR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ci == eR {
		goto br
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if cj != 0 {
		Y = cj
		goto bq
	}
	Z = E
r:
	ck = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	eS = *(*int32)(unsafe.Add(a, uint32(i)))
	if ck != eS {
		goto bs
	}
	cm = i
bt:
	eU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	du = eU
	dv = eV
	goto bn
br:
	Z = Y
	goto r
bs:
	cl = i
bu:
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if eT != ck {
		cl = aF
		goto bu
	}
	cm = aF
	goto bt
aq:
	co = i
bv:
	aG = *(*int32)(unsafe.Add(a, uint32(co)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if eX != cn {
		co = aG
		goto bv
	}
	I = aG
	goto ar
l:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(O&255)+uint32(_consts[128]))))
	if fF&70 == 0 {
		A = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	a7 = base.I32_wrap_i64(u) + d + 1
	dX = u
bw:
	dY = dX + 1
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG)+uint32(_consts[128]))))
	if fH&70 != 0 {
		a7 = a7 + 1
		dX = dY
		goto bw
	}
	A = dY
	goto j
s:
	ad = 0
	at = ao
	ae = cy
	K = cx
bx:
	if uint32((ae-58)&255) <= 245 {
		goto by
	}
	cO = K
bz:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(d+1)))))
	ad = ad + 1
	at = at + 1
	ae = fD
	K = cO
	goto bx
h:
	aY = d + base.I32_wrap_i64(t)
	dU = t - 1
bA:
	dV = dU + 1
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+uint32(_consts[128]))))
	if fC&70 != 0 {
		aY = aY + 1
		dU = dV
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	f = dV
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = 110
	goto c
aS:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = 0
	goto a
aT:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fz != 187 {
		t = U
		goto h
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if fA != 191 {
		t = U
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	f = 3
	goto a
au:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fx != 39 {
		t = U
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 155
	cK = d + 1
	dQ = 1
bB:
	as = dQ + 1
	aV = cK + 1
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[128]))))
	if fy&8 != 0 {
		cK = aV
		dQ = as
		goto bB
	}
	if cL == 39 {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	aW = aV
	bO = as
bE:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if aX == 0 {
		goto D
	}
	if aX == 39 {
		goto D
	}
	aW = aW + 1
	bO = bO + 1
	goto bE
av:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+uint32(_consts[126]))))
	if 2 < uint32(fn) {
		t = U
		goto h
	}
	aR = d + 2
	dN = 1
bF:
	j = dN + 1
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[126]))))
	if uint32(fo) < 3 {
		aR = aR + 1
		dN = j
		goto bF
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+uint32(_consts[128]))))
	if fp&70 != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(j)-1))))
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(fq)+uint32(_consts[129]))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	gM = int64(*(*uint8)(unsafe.Add(a, uint32(cF)+uint32(_consts[129]))))
	gN = base.I64_rem_s(j^(gL*3^gM<<2), int64(127))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gN))+uint32(_consts[130]))))
	if cG != 0 {
		goto bH
	}
E:
	f = j
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cA == 0 {
		goto bI
	}
	cB = cA
	s = 1
	y = ao
bJ:
	aP = cB & 255
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[128]))))
	if fj&70 != 0 {
		goto bK
	}
	if aP != 40 {
		goto F
	}
	if y <= 0 {
		goto F
	}
	aQ = d + base.I32_wrap_i64(s) + 1
	bK = s + 1
bL:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if ab == 0 {
		goto bM
	}
	dJ = bK + 1
	if ab != 41 {
		goto bN
	}
bO:
	if ab == 41 {
		A = dJ
		goto j
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = bK
	goto a
ax:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	aO = d + 1
	dH = ao
bP:
	dI = dH + 1
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if 246 <= uint32((fi-58)&255) {
		aO = aO + 1
		dH = dI
		goto bP
	}
	A = dI
	goto j
bQ:
	aN = d + 1
	bJ = 1
bR:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if cz == 0 {
		goto bS
	}
	dG = bJ + 1
	if cz != 93 {
		aN = aN + 1
		bJ = dG
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	f = dG
	goto a
y:
	cx = 156
	*(*int32)(unsafe.Add(a, uint32(b))) = cx
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cy != 48 {
		goto s
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fe|32 != 120 {
		goto s
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[128]))))
	if fg&8 == 0 {
		goto s
	}
	aL = d + 3
	bI = 3
bT:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[128]))))
	if fh&8 == 0 {
		goto bU
	}
bV:
	aL = aL + 1
	bI = bI + 1
	goto bT
aR:
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 245 < uint32((fd-58)&255) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 142
	goto c
bW:
	if J == 39 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	f = aq
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = dF
	goto a
bY:
	bG = 1
	cv = cq
bZ:
	if J == cv&255 {
		goto b0
	}
	dE = bG
b1:
	bH = dE + 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bH)))))
	if cw != 0 {
		bG = bH
		cv = cw
		goto bZ
	}
	dF = bH
	goto G
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 115
	goto c
aP:
	*(*int32)(unsafe.Add(a, uint32(b))) = 103
	goto c
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	goto c
aB:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fb != 124 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 112
	f = 2
	goto a
aG:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fa != 61 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	f = 2
	goto a
aE:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch e9 - 61 {
	case 0:
		goto b4
	case 1:
		goto b5
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 55
	goto c
aD:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch e8 - 60 {
	case 0:
		goto b6
	case 1:
		goto b7
	case 2:
		goto b8
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 57
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(b))) = 54
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if e7 == 61 {
		goto b9
	}
	dD = 1
ca:
	f = dD
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(b))) = 111
	goto c
aH:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if e5 != 42 {
		goto C
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cs == 0 {
		goto C
	}
	aa = d + 3
	ap = 3
	ct = cs
cb:
	if ct&255 == 42 {
		goto cc
	}
cd:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cu == 0 {
		dC = ap
		goto H
	}
	aa = aa + 1
	ap = ap + 1
	ct = cu
	goto cb
aM:
	*(*int32)(unsafe.Add(a, uint32(b))) = 109
	goto c
aL:
	*(*int32)(unsafe.Add(a, uint32(b))) = 107
	goto c
aK:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto c
aJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	goto c
aI:
	*(*int32)(unsafe.Add(a, uint32(b))) = 22
	goto c
aC:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch e2 - 45 {
	case 0:
		goto ce
	default:
	case 17:
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 108
	goto c
ay:
	aJ = d + 1
	dz = ao
cg:
	dA = dz + 1
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	cr = 1
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[128]))))
	if e1&cr != 0 {
		aJ = aJ + cr
		dz = dA
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	f = dA
	goto a
az:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cq != 0 {
		goto bY
	}
	dF = 1
	goto G
aA:
	if J != 93 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	f = 1
	goto a
cf:
	*(*int32)(unsafe.Add(a, uint32(b))) = 113
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if e4 == 62 {
		goto ch
	}
	dB = 2
ci:
	f = dB
	goto a
ce:
	aK = d + 2
	bF = 2
cj:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	switch e3 {
	case 0, 10:
		goto ck
	default:
	}
	aK = aK + 1
	bF = bF + 1
	goto cj
ck:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	f = bF
	goto a
ch:
	dB = 3
	goto ci
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	f = dC
	goto a
cl:
	dC = ap + 1
	goto H
cc:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if e6 == 47 {
		goto cl
	}
	goto cd
b9:
	dD = 2
	goto ca
b6:
	*(*int32)(unsafe.Add(a, uint32(b))) = 105
	f = 2
	goto a
b8:
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	f = 2
	goto a
b7:
	*(*int32)(unsafe.Add(a, uint32(b))) = 56
	f = 2
	goto a
b5:
	*(*int32)(unsafe.Add(a, uint32(b))) = 106
	f = 2
	goto a
b4:
	*(*int32)(unsafe.Add(a, uint32(b))) = 58
	f = 2
	goto a
b3:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	goto c
b2:
	*(*int32)(unsafe.Add(a, uint32(b))) = 104
	goto c
b0:
	aq = bG + 1
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(aq)))))
	if fc != J {
		goto bW
	}
	dE = aq
	goto b1
bX:
	*(*int32)(unsafe.Add(a, uint32(b))) = 118
	f = aq
	goto a
bU:
	if aM != 95 {
		u = bI
		O = aM
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 183
	goto bV
bS:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = bJ
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = dM
	goto a
bI:
	dM = 1
	goto I
cm:
	if bN != 0 {
		A = ar
		goto j
	}
	dM = ar
	goto I
t:
	goto cm
J:
	bM = dL + 1
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bM)))))
	if cD != 0 {
		cB = cD
		s = bM
		y = bL
		goto bJ
	}
	ar = bM
	bN = bL
	goto t
bK:
	dL = s
	bL = y + 1
	goto J
F:
	if aP != 58 {
		ar = s
		bN = y
		goto t
	}
	dK = s + 1
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(dK)))))
	if fl != 58 {
		ar = s
		bN = y
		goto t
	}
	dL = dK
	bL = y
	goto J
bN:
	cC = 1
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[128]))))
	if fk&cC == 0 {
		aQ = aQ + cC
		bK = dJ
		goto bL
	}
	goto bO
bG:
	t = j + 1
	goto h
K:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[131]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = fw
	goto E
bH:
	cH = cG
cn:
	ac = cH & 255
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[132]))))
	if j != gO {
		goto n
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[133]))))
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[134]))))
	if cF&223 != fr {
		goto n
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[135]))))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fs != ft&223 {
		goto n
	}
	if j < 3 {
		goto K
	}
	dO = j - 2
	aT = d + 2
	aU = aS + 23762786
co:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if fu != fv&223 {
		goto n
	}
	cI = 1
	dP = dO - 1
	if dP != 0 {
		dO = dP
		aT = aT + cI
		aU = aU + cI
		goto co
	}
	goto K
n:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[136]))))
	if cJ != 0 {
		cH = cJ
		goto cn
	}
	goto E
L:
	f = dT + dS
	goto a
bC:
	dR = 1
	if as&dR == 0 {
		dS = as
		dT = dR
		goto L
	}
	goto bD
cp:
	dS = bO
	dT = base.I64_extend_i32_u(base.B2i32(aX != 0))
	goto L
D:
	goto cp
M:
	if (N|32)&255 != 101 {
		u = z
		O = N
		goto l
	}
	cU = d + cS
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU+1))))
	if uint32((cV-58)&255) <= 245 {
		goto cq
	}
cr:
	if cT == 156 {
		goto cs
	}
ct:
	a5 = base.I32_wrap_i64(z) + d + 2
	bS = z + 2
cu:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if uint32((a6-58)&255) <= 245 {
		goto cv
	}
cw:
	a5 = a5 + 1
	bS = bS + 1
	goto cu
N:
	L = cP
	bQ = at
	a1 = 154
	a2 = K
	aZ = L
	bP = bQ
	a0 = a1
	cQ = a2
O:
	if aZ == 0 {
		goto cx
	}
	a3 = base.I32_wrap_i64(bP)
	dW = bP
cy:
	cR = a3 + 1
	bR = dW + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3+(d+1)))))
	if 245 < uint32((a4-58)&255) {
		a3 = cR
		dW = bR
		goto cy
	}
	if a4&255 != 95 {
		cS = cR
		z = bR
		N = a4
		cT = cQ
		goto M
	}
	L = 0
	bQ = bR
	a1 = 183
	aZ = L
	bP = bQ
	a0 = a1
	goto O
cz:
	cP = 1
	goto N
by:
	cM = ae & 255
	if cM == 95 {
		cN = 183
		*(*int32)(unsafe.Add(a, uint32(b))) = cN
		cO = cN
		goto bz
	}
	if cM != 46 {
		cS = ad
		z = at
		N = ae
		cT = K
		goto M
	}
	if K != 156 {
		goto cz
	}
	cP = 0
	goto N
cx:
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	L = 1
	a2 = a0
	aZ = L
	cQ = a2
	goto O
cq:
	switch cV - 43 {
	case 0, 2:
	default:
		u = z
		O = N
		goto l
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(cU+2))))
	if uint32((fE-58)&255) < 246 {
		u = z
		O = N
		goto l
	}
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(b))) = 154
	goto ct
cv:
	if a6&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 183
		goto cw
	}
	u = bS
	O = a6
	goto l
cA:
	bC = bA
	bD = bB
	goto z
m:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(T&255)+uint32(_consts[128]))))
	if gp&70 == 0 {
		D = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	bz = base.I32_wrap_i64(x) + e + 1
	en = x
cB:
	eo = en + 1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[128]))))
	if gr&70 != 0 {
		bz = bz + 1
		en = eo
		goto cB
	}
	D = eo
	goto k
u:
	aj = 0
	az = au
	ak = c4
	Q = c3
cC:
	if uint32((ak-58)&255) <= 245 {
		goto cD
	}
	dk = Q
cE:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aj+(e+1)))))
	aj = aj + 1
	az = az + 1
	ak = gm
	Q = dk
	goto cC
i:
	bq = e + base.I32_wrap_i64(w)
	ek = w - 1
cF:
	el = ek + 1
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+uint32(_consts[128]))))
	if gl&70 != 0 {
		bq = bq + 1
		ek = el
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	g = el
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto d
bj:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = 0
	goto b
bk:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gi != 187 {
		w = V
		goto i
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if gj != 191 {
		w = V
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	g = 3
	goto b
aV:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gg != 39 {
		w = V
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	dg = e + 1
	eg = 1
cG:
	ay = eg + 1
	bn = dg + 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[128]))))
	if gh&8 != 0 {
		dg = bn
		eg = ay
		goto cG
	}
	if dh == 39 {
		goto cH
	}
cI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	bo = bn
	b2 = ay
cJ:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if bp == 0 {
		goto Q
	}
	if bp == 39 {
		goto Q
	}
	bo = bo + 1
	b2 = b2 + 1
	goto cJ
aW:
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(f5)+uint32(_consts[126]))))
	if 2 < uint32(f6) {
		w = V
		goto i
	}
	bj = e + 2
	ed = 1
cK:
	k = ed + 1
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[126]))))
	if uint32(f7) < 3 {
		bj = bj + 1
		ed = k
		goto cK
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(da)+uint32(_consts[128]))))
	if f8&70 != 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(k)-1))))
	gP = int64(*(*uint8)(unsafe.Add(a, uint32(f9)+uint32(_consts[129]))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	gQ = int64(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[129]))))
	gR = base.I64_rem_s(k^(gP*3^gQ<<2), int64(127))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(gR))+uint32(_consts[130]))))
	if dc != 0 {
		goto cM
	}
R:
	g = k
	goto b
aX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if c6 == 0 {
		goto cN
	}
	c7 = c6
	v = 1
	B = au
cO:
	bh = c7 & 255
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[128]))))
	if f2&70 != 0 {
		goto cP
	}
	if bh != 40 {
		goto S
	}
	if B <= 0 {
		goto S
	}
	bi = e + base.I32_wrap_i64(v) + 1
	bY = v + 1
cQ:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if ah == 0 {
		goto cR
	}
	d9 = bY + 1
	if ah != 41 {
		goto cS
	}
cT:
	if ah == 41 {
		D = d9
		goto k
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = bY
	goto b
aY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	bg = e + 1
	d7 = au
cU:
	d8 = d7 + 1
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if 246 <= uint32((f1-58)&255) {
		bg = bg + 1
		d7 = d8
		goto cU
	}
	D = d8
	goto k
cV:
	bf = e + 1
	bX = 1
cW:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if c5 == 0 {
		goto cX
	}
	d6 = bX + 1
	if c5 != 93 {
		bf = bf + 1
		bX = d6
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	g = d6
	goto b
A:
	c3 = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = c3
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c4 != 48 {
		goto u
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fX|32 != 120 {
		goto u
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[128]))))
	if fZ&8 == 0 {
		goto u
	}
	bd = e + 3
	bW = 3
cY:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[128]))))
	if f0&8 == 0 {
		goto cZ
	}
c0:
	bd = bd + 1
	bW = bW + 1
	goto cY
bi:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 245 < uint32((fW-58)&255) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto d
c1:
	if P == 39 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	g = aw
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = d5
	goto b
c3:
	bU = 1
	c1 = cW
c4:
	if P == c1&255 {
		goto c5
	}
	d4 = bU
c6:
	bV = d4 + 1
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(bV)))))
	if c2 != 0 {
		bU = bV
		c1 = c2
		goto c4
	}
	d5 = bV
	goto T
bh:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto d
bg:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto d
bf:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto d
a2:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fU != 124 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	g = 2
	goto b
a7:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fT != 61 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	g = 2
	goto b
a5:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch fS - 61 {
	case 0:
		goto c9
	case 1:
		goto da
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto d
a4:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch fR - 60 {
	case 0:
		goto db
	case 1:
		goto dc
	case 2:
		goto dd
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto d
a6:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fQ == 61 {
		goto de
	}
	d3 = 1
df:
	g = d3
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto d
a8:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fO != 42 {
		goto P
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cY == 0 {
		goto P
	}
	ag = e + 3
	av = 3
	cZ = cY
dg:
	if cZ&255 == 42 {
		goto dh
	}
di:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if c0 == 0 {
		d2 = av
		goto U
	}
	ag = ag + 1
	av = av + 1
	cZ = c0
	goto dg
bd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto d
bc:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto d
bb:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto d
ba:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto d
a9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto d
a3:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch fL - 45 {
	case 0:
		goto dj
	default:
	case 17:
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto d
aZ:
	bb = e + 1
	dZ = au
dl:
	d0 = dZ + 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cX = 1
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+uint32(_consts[128]))))
	if fK&cX != 0 {
		bb = bb + cX
		dZ = d0
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	g = d0
	goto b
a0:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cW != 0 {
		goto c3
	}
	d5 = 1
	goto T
a1:
	if P != 93 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	g = 1
	goto b
dk:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if fN == 62 {
		goto dm
	}
	d1 = 2
dn:
	g = d1
	goto b
dj:
	bc = e + 2
	bT = 2
do:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	switch fM {
	case 0, 10:
		goto dp
	default:
	}
	bc = bc + 1
	bT = bT + 1
	goto do
dp:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	g = bT
	goto b
dm:
	d1 = 3
	goto dn
U:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	g = d2
	goto b
dq:
	d2 = av + 1
	goto U
dh:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if fP == 47 {
		goto dq
	}
	goto di
de:
	d3 = 2
	goto df
db:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	g = 2
	goto b
dd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	g = 2
	goto b
dc:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	g = 2
	goto b
da:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	g = 2
	goto b
c9:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	g = 2
	goto b
c8:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto d
c7:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto d
c5:
	aw = bU + 1
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(aw)))))
	if fV != P {
		goto c1
	}
	d4 = aw
	goto c6
c2:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	g = aw
	goto b
cZ:
	if be != 95 {
		x = bW
		T = be
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto c0
cX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = bX
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = ec
	goto b
cN:
	ec = 1
	goto V
dr:
	if b1 != 0 {
		D = ax
		goto k
	}
	ec = ax
	goto V
v:
	goto dr
W:
	b0 = eb + 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(b0)))))
	if c9 != 0 {
		c7 = c9
		v = b0
		B = bZ
		goto cO
	}
	ax = b0
	b1 = bZ
	goto v
cP:
	eb = v
	bZ = B + 1
	goto W
S:
	if bh != 58 {
		ax = v
		b1 = B
		goto v
	}
	ea = v + 1
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(ea)))))
	if f4 != 58 {
		ax = v
		b1 = B
		goto v
	}
	eb = ea
	bZ = B
	goto W
cS:
	c8 = 1
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[128]))))
	if f3&c8 == 0 {
		bi = bi + c8
		bY = d9
		goto cQ
	}
	goto cT
cL:
	w = k + 1
	goto i
X:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[131]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	goto R
cM:
	dd = dc
ds:
	ai = dd & 255
	gS = int64(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[132]))))
	if k != gS {
		goto o
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ai<<1)+uint32(_consts[133]))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[134]))))
	if db&223 != ga {
		goto o
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[135]))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if gb != gc&223 {
		goto o
	}
	if k < 3 {
		goto X
	}
	ee = k - 2
	bl = e + 2
	bm = bk + 23762786
dt:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if gd != ge&223 {
		goto o
	}
	de = 1
	ef = ee - 1
	if ef != 0 {
		ee = ef
		bl = bl + de
		bm = bm + de
		goto dt
	}
	goto X
o:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[136]))))
	if df != 0 {
		dd = df
		goto ds
	}
	goto R
Y:
	g = ej + ei
	goto b
cH:
	eh = 1
	if ay&eh == 0 {
		ei = ay
		ej = eh
		goto Y
	}
	goto cI
du:
	ei = b2
	ej = base.I64_extend_i32_u(base.B2i32(bp != 0))
	goto Y
Q:
	goto du
Z:
	if (S|32)&255 != 101 {
		x = C
		T = S
		goto m
	}
	dq = e + do
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq+1))))
	if uint32((dr-58)&255) <= 245 {
		goto dv
	}
dw:
	if dp == 156 {
		goto dx
	}
dy:
	bx = base.I32_wrap_i64(C) + e + 2
	b6 = C + 2
dz:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if uint32((by-58)&255) <= 245 {
		goto dA
	}
dB:
	bx = bx + 1
	b6 = b6 + 1
	goto dz
aa:
	R = dl
	b4 = az
	bt = 154
	bu = Q
	br = R
	b3 = b4
	bs = bt
	dm = bu
ab:
	if br == 0 {
		goto dC
	}
	bv = base.I32_wrap_i64(b3)
	em = b3
dD:
	dn = bv + 1
	b5 = em + 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+(e+1)))))
	if 245 < uint32((bw-58)&255) {
		bv = dn
		em = b5
		goto dD
	}
	if bw&255 != 95 {
		do = dn
		C = b5
		S = bw
		dp = dm
		goto Z
	}
	R = 0
	b4 = b5
	bt = 183
	br = R
	b3 = b4
	bs = bt
	goto ab
dE:
	dl = 1
	goto aa
cD:
	di = ak & 255
	if di == 95 {
		dj = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = dj
		dk = dj
		goto cE
	}
	if di != 46 {
		do = aj
		C = az
		S = ak
		dp = Q
		goto Z
	}
	if Q != 156 {
		goto dE
	}
	dl = 0
	goto aa
dC:
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	R = 1
	bu = bs
	br = R
	dm = bu
	goto ab
dv:
	switch dr - 43 {
	case 0, 2:
	default:
		x = C
		T = S
		goto m
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(dq+2))))
	if uint32((gn-58)&255) < 246 {
		x = C
		T = S
		goto m
	}
	goto dw
dx:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto dy
dA:
	if by&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto dB
	}
	x = b6
	T = by
	goto m
q:
	if 0 < am {
		ba = bA
		af = am
		goto aU
	}
	goto cA
bm:
	ds = 22
	*(*int32)(unsafe.Add(a, uint32(h)+316)) = ds
	bB = ds
	am = af - 1
	goto q
bl:
	bB = 22
	am = af + 1
	goto q
bo:
	gw = *(*int32)(unsafe.Add(a, _consts[137]))
	if gw != 0 {
		goto dF
	}
dG:
	gE = *(*int32)(unsafe.Add(a, _consts[138]))
	m.T0[gE].(func(*base.Module, int32))(m, an)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto e
	}
	goto bp
dF:
	gx = *(*int32)(unsafe.Add(a, _consts[139]))
	gy = m.T0[gx].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto e
	}
	gA = 25702016
	gB = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = gB - gy
	gC = 25702052
	gD = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = gD - 1
	goto dG
}
func Fn21599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, cG, cH, cI, bl, ae, bm, z, A, af, bn, ag, ah, ai, aj int32
	var bo, cJ, cK, cL, bp, ak, al, B, bq, am, an, ao, cM, cN, cO, C int32
	var br, cP, bs, ap, cQ, bt, p, aq, cR, ar, D, E, q, bu, cS, cT int32
	var cU, bv, cV, cW, bw, cX, cY, cZ, bx, c0, c1, e, c2, v, as, F int32
	var G, r, by, c3, c4, c5, bz, c6, c7, bA, c8, c9, da, bB, db, dc int32
	var f, dd, w, de, bC, at, H, I, s, bD, df, dg, dh, bE, di, dj int32
	var bF, dk, dl, dm, bG, dn, do, g, dp, J, b, dq, au, bH, bI, bJ int32
	var K, dr, bK, L, ds, N, c, O, x, av, bL, P, Q, aw, bM, ax int32
	var ay, az, aA, bN, dt, du, dv, bO, aB, aC, R, bP, aD, aE, aF, dw int32
	var dx, dy, S, dz, dA, bQ, aG, dB, dC, bR, aH, bS, aI, aJ, aK, aL int32
	var bT, dD, dE, dF, bU, aM, aN, T, bV, aO, aP, aQ, dG, dH, dI, U int32
	var i, aR, bW, aS, aT, bX, dJ, dK, dL, bY, bZ, b0, b1, dM, aU, dN int32
	var dO, dP, l, dQ, dR, j, aV, dS, dT, aW, aX, b2, dU, b3, b4, b5 int32
	var aY, aZ, dV, a0, b6, V, dW, n, dX, dY, k, a1, dZ, d0, a2, a3 int32
	var b7, d1, b8, b9, ca, a4, a5, d2, a6, cb, W, d3, cc, cd, ce, d4 int32
	var t, cf, cg, d5, u, ch, ci, cj, ck, cl, cm, d6, d7, cn, a7, d8 int32
	var d9, ea, eb, co, cp, cq, ec, a8, cr, X, Y, a9, cs, ba, bb, bc int32
	var bd, ct, ed, ee, ef, cu, be, bf, Z, cv, bg, bh, bi, eg, eh, ei int32
	var aa, ej, ek, cw, cx, el, cy, cz, cA, em, en, eo, bj, ep, y, cB int32
	var eq, cC, ab, cD, cE, bk, cF, er, h int32
	var ac, ad int64
	_, _ = dQ, dX
	o = m.G0
	d = o + -64
	m.G0 = d
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn21869(m, cG)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if cI == 1 {
		goto N
	}
O:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bl != 0 {
		p = bl
		goto i
	}
	ae = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bm == ae {
		p = ae
		goto i
	}
	z = bm
P:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	af = 8815322
	bn = 12
	if A == 0 {
		goto Q
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ag == 0 {
		goto R
	}
	ah = A + 1
	ai = af
	aj = bn
	bo = ag
S:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[142]))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+uint32(_consts[142]))))
	if cJ != cL {
		goto T
	}
	bp = 1
	ak = ai + bp
	al = aj - bp
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if B == 0 {
		am = ak
		an = B
		ao = al
		goto y
	}
	bq = 1
	if aj != bq {
		ah = ah + bq
		ai = ak
		aj = al
		bo = B
		goto S
	}
	am = ak
	an = B
	ao = al
y:
	if ao == 0 {
		goto U
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[142]))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[142]))))
	C = base.B2i32(cM == cO)
j:
	if C == 0 {
		goto z
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(br)+12)))
	if cP != 58 {
		goto z
	}
	bs = br + 12
V:
	ap = bs + 1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if cQ == 32 {
		bs = ap
		goto V
	}
	p = ap
i:
	if p != 0 {
		goto W
	}
	aq = l2
X:
	if aq != 0 {
		b = aq
		goto f
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch cR - 2 {
	case 0:
		goto Y
	default:
	case 2:
		b = 8894725
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	H = 0
	if at == H {
		J = H
		goto k
	}
	I = Fn27955(m, at)
	a = m.M
	if uint32(I) < 4 {
		J = H
		goto k
	}
	s = at + I
	bD = s - 4
	df = Fn21886(m, bD, 8770267)
	a = m.M
	if df != 0 {
		g = 23802992
		goto b
	}
	dg = Fn21886(m, bD, 8745452)
	a = m.M
	if dg != 0 {
		g = 23803000
		goto b
	}
	if I == 4 {
		goto A
	}
	dh = Fn21886(m, s-5, 8766192)
	a = m.M
	if dh == 0 {
		goto A
	}
	g = 23803008
b:
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = dp
k:
	b = J
f:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dq == 4 {
		goto Z
	}
	bI = 0
	if p != 0 {
		N = b
		goto l
	}
	if b == 0 {
		N = b
		goto l
	}
	bJ = 10
	K = 0
	if b == K {
		L = K
		goto m
	}
	dr = Fn21887(m, b, 8675506, bJ)
	a = m.M
	if dr == 0 {
		L = K
		goto m
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b+bJ))))
	if 59 < uint32(bK) {
		L = K
		goto m
	}
	L = base.I32_wrap_i64(int64(base.Ui64(int64(576460756598400513)) >> (uint(base.I64_extend_i32_u(bK)) % 64)))
m:
	if L&1 == 0 {
		N = b
		goto l
	}
	if l4 != 0 {
		goto aa
	}
ab:
	N = 0
l:
	c = N
	O = bI
	x = 0
B:
	av = l1 + 40
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if bL != 0 {
		goto ac
	}
ad:
	if l3 != 0 {
		i = l3
		goto n
	}
	aG = 8466197
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dB != 0 {
		i = aG
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if dC != 0 {
		i = aG
		goto n
	}
	bR = 0
	if c == bR {
		a8 = bR
		goto o
	}
	aH = 9212283
	bS = 10
	if c == 0 {
		goto ae
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aI == 0 {
		goto af
	}
	aJ = c + 1
	aK = aH
	aL = bS
	bT = aI
ag:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[142]))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+uint32(_consts[142]))))
	if dD != dF {
		goto ah
	}
	bU = 1
	aM = aK + bU
	aN = aL - bU
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if T == 0 {
		aO = aM
		aP = T
		aQ = aN
		goto C
	}
	bV = 1
	if aL != bV {
		aJ = aJ + bV
		aK = aM
		aL = aN
		bT = T
		goto ag
	}
	aO = aM
	aP = T
	aQ = aN
C:
	if aQ == 0 {
		goto ai
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[142]))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+uint32(_consts[142]))))
	U = base.B2i32(dG == dI)
p:
	if U != 0 {
		goto D
	}
	i = aG
n:
	aR = 8466197
	if i == 0 {
		goto aj
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bW != 0 {
		goto ak
	}
	b1 = aR
al:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	aU = base.B2i32(dM == 0)
E:
	if aU == 0 {
		goto F
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if dN != 0 {
		goto F
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if dO == 0 {
		goto q
	}
F:
	if l4 != 0 {
		goto am
	}
an:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if l == 0 {
		goto G
	}
	dQ = 9350794
	dR = m.G0
	j = dR - 32
	m.G0 = j
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if aV != 0 {
		goto ao
	}
ap:
	dT = Fn27947(m, l, base.I32_extend8_s(aV))
	a = m.M
	V = dT
r:
	m.G0 = j + 32
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(V-l+l))))
	if dW == 0 {
		goto G
	}
	h = 43
c:
	m.G0 = d - -64
	return h
a:
	return 0
N:
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = 0
	goto O
aq:
	p = ae
	goto i
z:
	bt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if bt != 0 {
		z = bt
		goto P
	}
	goto aq
Q:
	C = base.B2i32(A|af == 0) & 1
	goto j
R:
	am = af
	an = ag
	ao = bn
	goto y
T:
	C = 0
	goto j
U:
	C = 1
	goto j
W:
	aq = p
	goto X
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	D = 0
	if ar == D {
		v = D
		goto s
	}
	E = Fn27955(m, ar)
	a = m.M
	if uint32(E) < 4 {
		v = D
		goto s
	}
	q = ar + E
	bu = q - 4
	cS = Fn21886(m, bu, 8770267)
	a = m.M
	if cS != 0 {
		e = 23802992
		goto d
	}
	cT = Fn21886(m, bu, 8745452)
	a = m.M
	if cT != 0 {
		e = 23803000
		goto d
	}
	if E == 4 {
		goto H
	}
	cU = Fn21886(m, q-5, 8766192)
	a = m.M
	if cU == 0 {
		goto H
	}
	e = 23803008
d:
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = c2
s:
	if v != 0 {
		b = v
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = 0
	if as == F {
		w = F
		goto t
	}
	G = Fn27955(m, as)
	a = m.M
	if uint32(G) < 4 {
		w = F
		goto t
	}
	r = as + G
	by = r - 4
	c3 = Fn21886(m, by, 8770267)
	a = m.M
	if c3 != 0 {
		f = 23802992
		goto e
	}
	c4 = Fn21886(m, by, 8745452)
	a = m.M
	if c4 != 0 {
		f = 23803000
		goto e
	}
	if G == 4 {
		goto I
	}
	c5 = Fn21886(m, r-5, 8766192)
	a = m.M
	if c5 == 0 {
		goto I
	}
	f = 23803008
e:
	dd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = dd
t:
	if w != 0 {
		b = w
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if de != 0 {
		goto ar
	}
	bC = 0
as:
	b = bC
	goto f
H:
	bv = q - 4
	cV = Fn21886(m, bv, 8745852)
	a = m.M
	if cV != 0 {
		e = 23803016
		goto d
	}
	cW = Fn21886(m, bv, 8744766)
	a = m.M
	if cW != 0 {
		e = 23803024
		goto d
	}
	bw = q - 4
	cX = Fn21886(m, bw, 8433325)
	a = m.M
	if cX != 0 {
		e = 23803032
		goto d
	}
	cY = Fn21886(m, bw, 8693021)
	a = m.M
	if cY != 0 {
		e = 23803040
		goto d
	}
	if E == 4 {
		goto at
	}
	cZ = Fn21886(m, q-5, 8708660)
	a = m.M
	if cZ != 0 {
		e = 23803048
		goto d
	}
at:
	bx = q - 4
	c0 = Fn21886(m, bx, 8771155)
	a = m.M
	if c0 != 0 {
		e = 23803056
		goto d
	}
	c1 = Fn21886(m, bx, 8705153)
	a = m.M
	if c1 == 0 {
		v = D
		goto s
	}
	e = 23803064
	goto d
I:
	bz = r - 4
	c6 = Fn21886(m, bz, 8745852)
	a = m.M
	if c6 != 0 {
		f = 23803016
		goto e
	}
	c7 = Fn21886(m, bz, 8744766)
	a = m.M
	if c7 != 0 {
		f = 23803024
		goto e
	}
	bA = r - 4
	c8 = Fn21886(m, bA, 8433325)
	a = m.M
	if c8 != 0 {
		f = 23803032
		goto e
	}
	c9 = Fn21886(m, bA, 8693021)
	a = m.M
	if c9 != 0 {
		f = 23803040
		goto e
	}
	if G == 4 {
		goto au
	}
	da = Fn21886(m, r-5, 8708660)
	a = m.M
	if da != 0 {
		f = 23803048
		goto e
	}
au:
	bB = r - 4
	db = Fn21886(m, bB, 8771155)
	a = m.M
	if db != 0 {
		f = 23803056
		goto e
	}
	dc = Fn21886(m, bB, 8705153)
	a = m.M
	if dc == 0 {
		w = F
		goto t
	}
	f = 23803064
	goto e
ar:
	bC = 8700277
	goto as
A:
	bE = s - 4
	di = Fn21886(m, bE, 8745852)
	a = m.M
	if di != 0 {
		g = 23803016
		goto b
	}
	dj = Fn21886(m, bE, 8744766)
	a = m.M
	if dj != 0 {
		g = 23803024
		goto b
	}
	bF = s - 4
	dk = Fn21886(m, bF, 8433325)
	a = m.M
	if dk != 0 {
		g = 23803032
		goto b
	}
	dl = Fn21886(m, bF, 8693021)
	a = m.M
	if dl != 0 {
		g = 23803040
		goto b
	}
	if I == 4 {
		goto av
	}
	dm = Fn21886(m, s-5, 8708660)
	a = m.M
	if dm != 0 {
		g = 23803048
		goto b
	}
av:
	bG = s - 4
	dn = Fn21886(m, bG, 8771155)
	a = m.M
	if dn != 0 {
		g = 23803056
		goto b
	}
	do = Fn21886(m, bG, 8705153)
	a = m.M
	if do == 0 {
		J = H
		goto k
	}
	g = 23803064
	goto b
Z:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if au != 0 {
		goto aw
	}
	bH = 0
ax:
	c = b
	O = au
	x = bH
	goto B
aw:
	bH = au + 12
	goto ax
aa:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ds != 0 {
		c = b
		O = bI
		x = 0
		goto B
	}
	goto ab
o:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cr != 0 {
		goto ay
	}
az:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cx == 0 {
		goto aA
	}
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cy == 0 {
		goto g
	}
	cz = cy
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = cz
	cA = Fn21597(m, av, 8573271, d)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	if cA != 0 {
		h = cA
		goto c
	}
g:
	en = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if en == 1 {
		goto aC
	}
aD:
	bj = 0
	if O == bj {
		h = bj
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ep != 4 {
		h = bj
		goto c
	}
	y = 0
	cB = 19
	if c == y {
		ab = y
		goto u
	}
	eq = Fn21887(m, c, 8995948, cB)
	a = m.M
	if eq == 0 {
		ab = y
		goto u
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c+cB))))
	if 59 < uint32(cC) {
		ab = y
		goto u
	}
	ab = base.I32_wrap_i64(int64(base.Ui64(int64(576460756598400513)) >> (uint(base.I64_extend_i32_u(cC)) % 64)))
u:
	if ab&1 != 0 {
		goto aE
	}
	cD = y
aF:
	cE = O
aG:
	bk = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	if bk == 0 {
		goto aH
	}
	cF = Fn21599(m, l0, bk, 0, cD, l4)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if cF == 0 {
		cE = bk
		goto aG
	}
	h = cF
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	if x != 0 {
		goto aI
	}
	co = 9355702
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = co
	if x != 0 {
		goto aK
	}
	cp = 9355702
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = cp
	cq = Fn21597(m, av, 8558711, o+-48)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if cq != 0 {
		h = cq
		goto c
	}
	a8 = 1
	goto o
q:
	if c != 0 {
		goto D
	}
	a8 = 0
	goto o
ac:
	P = bL
aM:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	aw = 8648359
	bM = 19
	if Q == 0 {
		goto aN
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ax == 0 {
		goto aO
	}
	ay = Q + 1
	az = aw
	aA = bM
	bN = ax
aP:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[142]))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[142]))))
	if dt != dv {
		goto aQ
	}
	bO = 1
	aB = az + bO
	aC = aA - bO
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if R == 0 {
		aD = aB
		aE = R
		aF = aC
		goto J
	}
	bP = 1
	if aA != bP {
		ay = ay + bP
		az = aB
		aA = aC
		bN = R
		goto aP
	}
	aD = aB
	aE = R
	aF = aC
J:
	if aF == 0 {
		goto aR
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[142]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+uint32(_consts[142]))))
	S = base.B2i32(dw == dy)
v:
	if S != 0 {
		goto aS
	}
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if bQ != 0 {
		P = bQ
		goto aM
	}
	goto ad
aN:
	S = base.B2i32(Q|aw == 0) & 1
	goto v
aO:
	aD = aw
	aE = ax
	aF = bM
	goto J
aQ:
	S = 0
	goto v
aR:
	S = 1
	goto v
aS:
	dz = *(*int32)(unsafe.Add(a, uint32(P)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+19)))
	if dA == 58 {
		goto q
	}
	goto aT
ae:
	U = base.B2i32(c|aH == 0) & 1
	goto p
af:
	aO = aH
	aP = aI
	aQ = bS
	goto C
ah:
	U = 0
	goto p
ai:
	U = 1
	goto p
aj:
	aU = base.B2i32(i|aR == 0)
	goto E
ak:
	aS = i + 1
	aT = aR
	bX = bW
aU:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[142]))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[142]))))
	if dJ != dL {
		goto aV
	}
	bY = 1
	bZ = aT + bY
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if b0 != 0 {
		aS = aS + bY
		aT = bZ
		bX = b0
		goto aU
	}
	b1 = bZ
	goto al
aV:
	aU = 0
	goto E
h:
	cc = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if cd == cc {
		t = 0
		goto K
	}
	ce = Fn21601(m, l0, cd, l4)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if ce != 0 {
		t = ce
		goto K
	}
	h = 27
	goto c
am:
	if l0 == 0 {
		goto h
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if dP&4 == 0 {
		goto h
	}
	goto an
G:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if n == 0 {
		goto h
	}
	dX = 9350794
	dY = m.G0
	k = dY - 32
	m.G0 = k
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if a1 != 0 {
		goto aW
	}
aX:
	d0 = Fn27947(m, n, base.I32_extend8_s(a1))
	a = m.M
	W = d0
w:
	m.G0 = k + 32
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(W-n+n))))
	if d3 == 0 {
		goto h
	}
	h = 43
	goto c
aY:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ac
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ac
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(j))) = ac
	aW = 9350795
	aX = aV
aZ:
	b2 = j + int32(uint32(aX)>>3)&28
	dU = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = int32(int64(dU) | int64(b3<<(uint(aX)%32)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if b4 != 0 {
		aW = aW + b3
		aX = b4
		goto aZ
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if b5 == 0 {
		V = l
		goto r
	}
	aY = l
	aZ = b5
a0:
	dV = *(*int32)(unsafe.Add(a, uint32(j+int32(uint32(aZ)>>3)&28)))
	if int32(uint32(dV)>>(uint(aZ)%32))&1 != 0 {
		V = aY
		goto r
	}
	a0 = aY + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if b6 != 0 {
		aY = a0
		aZ = b6
		goto a0
	}
	V = a0
	goto r
ao:
	dS = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if dS != 0 {
		goto aY
	}
	goto ap
a1:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(k))) = ad
	a2 = 9350795
	a3 = a1
a2:
	b7 = k + int32(uint32(a3)>>3)&28
	d1 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = int32(int64(d1) | int64(b8<<(uint(a3)%32)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if b9 != 0 {
		a2 = a2 + b8
		a3 = b9
		goto a2
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ca == 0 {
		W = n
		goto w
	}
	a4 = n
	a5 = ca
a3:
	d2 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(a5)>>3)&28)))
	if int32(uint32(d2)>>(uint(a5)%32))&1 != 0 {
		W = a4
		goto w
	}
	a6 = a4 + 1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cb != 0 {
		a4 = a6
		a5 = cb
		goto a3
	}
	W = a6
	goto w
aW:
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	if dZ != 0 {
		goto a1
	}
	goto aX
K:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if cf == 0 {
		u = cc
		goto L
	}
	cg = Fn21601(m, l0, cf, l4)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if cg != 0 {
		u = cg
		goto L
	}
	cn = 0
	a7 = 27
a4:
	d8 = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[d8].(func(*base.Module, int32))(m, t)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, _consts[145]))
	m.T0[ea].(func(*base.Module, int32))(m, cn)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if a7 != 0 {
		h = a7
		goto c
	}
	goto q
L:
	if u != 0 {
		goto a5
	}
	ch = 9355702
a6:
	*(*int32)(unsafe.Add(a, uint32(o+-8))) = ch
	if u != 0 {
		goto a7
	}
	ci = 9355702
a8:
	*(*int32)(unsafe.Add(a, uint32(o+-12))) = ci
	if u != 0 {
		goto a9
	}
	cj = 9355702
ba:
	*(*int32)(unsafe.Add(a, uint32(o+-16))) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i
	if t != 0 {
		goto bb
	}
	ck = 9355702
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ck
	if t != 0 {
		goto bd
	}
	cl = 9355702
be:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = cl
	if t != 0 {
		goto bf
	}
	cm = 9355702
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cm
	d6 = Fn21597(m, av, 8558388, o+-32)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cn = u
	a7 = d6
	goto a4
a5:
	ch = 9286291
	goto a6
a7:
	ci = u
	goto a8
a9:
	cj = 9283955
	goto ba
bb:
	ck = 9286291
	goto bc
bd:
	cl = t
	goto be
bf:
	cm = 9283968
	goto bg
aI:
	co = x
	goto aJ
aK:
	cp = 9154851
	goto aL
ay:
	X = cr
bh:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	a9 = 8763035
	cs = 25
	if Y == 0 {
		goto bi
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ba == 0 {
		goto bj
	}
	bb = Y + 1
	bc = a9
	bd = cs
	ct = ba
bk:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[142]))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[142]))))
	if ed != ef {
		goto bl
	}
	cu = 1
	be = bc + cu
	bf = bd - cu
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if Z == 0 {
		bg = be
		bh = Z
		bi = bf
		goto M
	}
	cv = 1
	if bd != cv {
		bb = bb + cv
		bc = be
		bd = bf
		ct = Z
		goto bk
	}
	bg = be
	bh = Z
	bi = bf
M:
	if bi == 0 {
		goto bm
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[142]))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+uint32(_consts[142]))))
	aa = base.B2i32(eg == ei)
x:
	if aa != 0 {
		goto bn
	}
bo:
	cw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if cw != 0 {
		X = cw
		goto bh
	}
	goto az
bi:
	aa = base.B2i32(Y|a9 == 0) & 1
	goto x
bj:
	bg = a9
	bh = ba
	bi = cs
	goto M
bl:
	aa = 0
	goto x
bm:
	aa = 1
	goto x
bn:
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+25)))
	if ek == 58 {
		goto g
	}
	goto bo
aA:
	if l4|(a8^1) != 0 {
		goto g
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if el != 4 {
		cz = 8476477
		goto aB
	}
	goto g
aC:
	*(*int64)(unsafe.Add(a, uint32(l1)+80)) = 0
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = eo
	goto aD
aE:
	cD = 8995958
	goto aF
aH:
	h = 0
	goto c
}
func Fn21631(m *base.Module, l0 int32, l1 int32) int32 {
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
	aO = *(*int32)(unsafe.Add(a, _consts[146]))
	if aO <= 0 {
		goto d
	}
B:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = g
	Fn21455(m, l1, 8431705, e+32)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
d:
	i = 3
	aQ = Fn21904(m, l0+36, g)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ != 0 {
		b = i
		goto a
	}
	aS = Fn21904(m, l0+48, g)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if aS != 0 {
		b = i
		goto a
	}
	aU = Fn21904(m, l0+60, g)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU != 0 {
		b = i
		goto a
	}
	aW = Fn21904(m, l0+72, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		b = i
		goto a
	}
	aY = Fn21923(m, c, g)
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
	Fn21430(m, H, l1)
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
	Fn21432(m, I, l1)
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
	as = Fn21633(m, l0)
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
	bE = *(*int32)(unsafe.Add(a, _consts[146]))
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
	Fn21455(m, l1, 8430354, e)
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
	Fn21632(m, V)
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
	aN = *(*int32)(unsafe.Add(a, _consts[146]))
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
	bc = *(*int32)(unsafe.Add(a, _consts[146]))
	if bc <= 0 {
		goto f
	}
am:
	bd = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bd
	Fn21455(m, l1, 9005389, e+16)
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
	bb = *(*int32)(unsafe.Add(a, _consts[146]))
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
	Fn21927(m, c, bx)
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
	bD = *(*int32)(unsafe.Add(a, _consts[146]))
	if 0 < bD {
		goto R
	}
	b = h
	goto a
}
func Fn22228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn22167(m, l0, 9025786)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	H = 0
	aq = Fn22194(m, l0, l2, H)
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
	l = Fn22183(m, l0, j)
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
	Fn22187(m, l0, i, l2)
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
	az = Fn13275(m, ay, i, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = az
f:
	n = 0
	aA = Fn22194(m, l0, n, n)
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
	N = Fn27955(m, i)
	a = m.M
	if 2 <= uint32(l2) {
		goto q
	}
r:
	Fn22167(m, l0, 8720959)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = n
	goto b
i:
	E = 0
	an = Fn22194(m, l0, l2, E)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		g = E
		goto b
	}
a:
	return 0
s:
	Fn22167(m, l0, 8397192)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	g = 0
	goto b
e:
	al = 0
	bb = Fn22194(m, l0, l2, al)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn22175(m, l0, 8397341)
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
	Fn22180(m, l0, q)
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
	t = Fn22185(m, l0, k*10)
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
	y = Fn22184(m, l0, w, x, 1, 16)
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
	Fn22174(m, l0, 9025819)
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
	Fn22180(m, l0, w)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn22180(m, l0, a9)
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
	Fn22167(m, l0, 8736949)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = 0
	goto b
x:
	Fn22167(m, l0, 8750479)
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
	Fn22176(m, l0, 8533545)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
I:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(aU)
	aV = Fn27955(m, Z)
	a = m.M
	A = aV + 1
	B = Fn22183(m, l0, A)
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
	Fn22180(m, l0, w)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn22176(m, l0, 8397281)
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
	Fn22165(m, l0, 8962926)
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
	Fn22180(m, l0, a2)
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
	a0 = Fn27977(m, aa)
	a = m.M
	ac = a0
	goto S
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	base.MemoryCopy(m, p, a6, ae)
	goto N
}
func Fn22300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, e, aG, aH, aI, aJ, aK, aL, aM, T, U, v, V, w, x, y int32
	var W, X, l, z, A, B, C, Y, aN, Z, D, f, g, aa, aO, aP int32
	var ab, aQ, aR, ac, E, ad, ae, F, G, af, aS, ag, n, ah, H, I int32
	var J, K, L, ai, aj, ak, al, am, d, o, p, an, q, aT, j, aU int32
	var r, aV, aW, aX, aY, ao, N, s, ap, O, aZ, a0, a1, aq, P, Q int32
	var R, t, ar, as, at, au, av, aw, c, h, ax, ay, a2, az, i, a3 int32
	var aA, aB, a4, aC, a5, a6, a7, a8, a9, aD, S, k, aE, u, ba, bb int32
	var bc, bd, aF int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	switch e - 3 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	if l4 <= 0 {
		goto a
	}
	if e <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	T = 1
	U = e << (uint(T) % 32)
	v = 3
	V = b & v
	w = l1
	x = l3
	y = l4
d:
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	X = 0
	l = X
	z = e * 6
	A = X
	B = e << 2
	C = U
e:
	Y = 2
	aN = *(*int32)(unsafe.Add(a, uint32(l2+A<<(uint(Y)%32))))
	Z = *(*int32)(unsafe.Add(a, uint32(aN+x<<(uint(Y)%32))))
	D = 0
	if base.B2i32(uint32(b-T) < uint32(v)) == D {
		goto f
	}
	ad = W
	ae = D
g:
	F = ad + l
	G = Z + ae<<1
	af = V
h:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(aS)
	ag = af - 1
	if ag != 0 {
		F = F + U
		G = G + 2
		af = ag
		goto h
	}
i:
	n = 2
	ah = A + 1
	if ah != e {
		l = l + n
		z = z + n
		A = ah
		B = B + n
		C = C + n
		goto e
	}
	H = 1
	if H < y {
		w = w + 4
		x = x + H
		y = y - H
		goto d
	}
a:
	return
j:
	P = l1
	Q = l3
	R = l4
k:
	t = Q << 2
	ar = *(*int32)(unsafe.Add(a, uint32(aG+t)))
	as = *(*int32)(unsafe.Add(a, uint32(t+aH)))
	at = *(*int32)(unsafe.Add(a, uint32(t+aI)))
	au = *(*int32)(unsafe.Add(a, uint32(t+aJ)))
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	aw = 0
	if b != 1 {
		goto l
	}
	k = av
	aE = aw
m:
	u = aE << 1
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	*(*uint16)(unsafe.Add(a, uint32(au+u))) = uint16(ba)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	*(*uint16)(unsafe.Add(a, uint32(u+at))) = uint16(bb)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	*(*uint16)(unsafe.Add(a, uint32(u+as))) = uint16(bc)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	*(*uint16)(unsafe.Add(a, uint32(u+ar))) = uint16(bd)
n:
	aF = 1
	if 2 <= R {
		P = P + 4
		Q = Q + aF
		R = R - aF
		goto k
	}
	goto a
o:
	I = l1
	J = l3
	K = l4
p:
	L = J << 2
	ai = *(*int32)(unsafe.Add(a, uint32(aK+L)))
	aj = *(*int32)(unsafe.Add(a, uint32(L+aL)))
	ak = *(*int32)(unsafe.Add(a, uint32(L+aM)))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	am = 0
	if b != 1 {
		goto q
	}
	s = al
	ap = am
r:
	O = ap << 1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	*(*uint16)(unsafe.Add(a, uint32(ak+O))) = uint16(aZ)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+2)))
	*(*uint16)(unsafe.Add(a, uint32(O+aj))) = uint16(a0)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	*(*uint16)(unsafe.Add(a, uint32(O+ai))) = uint16(a1)
s:
	aq = 1
	if 2 <= K {
		I = I + 4
		J = J + aq
		K = K - aq
		goto p
	}
	goto a
b:
	if l4 <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	goto o
c:
	if l4 <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	goto j
f:
	f = W
	g = Z
	aa = D
t:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(f+l))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(f+C))))
	*(*uint16)(unsafe.Add(a, uint32(g+2))) = uint16(aP)
	ab = 4
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(f+B))))
	*(*uint16)(unsafe.Add(a, uint32(g+ab))) = uint16(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(f+z))))
	*(*uint16)(unsafe.Add(a, uint32(g+6))) = uint16(aR)
	ac = f + e<<(uint(v)%32)
	E = aa + ab
	if b&-4 != E {
		f = ac
		g = g + 8
		aa = E
		goto t
	}
	if V == 0 {
		goto i
	}
	ad = ac
	ae = E
	goto g
q:
	d = al
	o = ai
	p = aj
	an = am
	q = ak
u:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aT)
	j = 2
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(d+j))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aU)
	r = 4
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(d+r))))
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	*(*uint16)(unsafe.Add(a, uint32(q+j))) = uint16(aW)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d+8))))
	*(*uint16)(unsafe.Add(a, uint32(p+j))) = uint16(aX)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(d+10))))
	*(*uint16)(unsafe.Add(a, uint32(o+j))) = uint16(aY)
	ao = d + 12
	N = an + j
	if b&-2 != N {
		d = ao
		o = o + r
		p = p + r
		an = N
		q = q + r
		goto u
	}
	if b&1 == 0 {
		goto s
	}
	s = ao
	ap = N
	goto r
l:
	c = av
	h = 0
	ax = aw
v:
	ay = h + au
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(a2)
	az = h + at
	i = 2
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i))))
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(a3)
	aA = h + as
	aB = 4
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+aB))))
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(a4)
	aC = h + ar
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(a5)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+8))))
	*(*uint16)(unsafe.Add(a, uint32(ay+i))) = uint16(a6)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+10))))
	*(*uint16)(unsafe.Add(a, uint32(az+i))) = uint16(a7)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+12))))
	*(*uint16)(unsafe.Add(a, uint32(aA+i))) = uint16(a8)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+14))))
	*(*uint16)(unsafe.Add(a, uint32(aC+i))) = uint16(a9)
	aD = c + 16
	S = ax + i
	if b&-2 != S {
		c = aD
		h = h + aB
		ax = S
		goto v
	}
	if b&1 == 0 {
		goto n
	}
	k = aD
	aE = S
	goto m
}
func Fn22510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, e, aG, aH, aI, aJ, aK, aL, aM, T, U, v, V, w, x, y int32
	var W, X, l, z, A, B, C, Y, aN, Z, D, f, g, aa, aO, aP int32
	var ab, aQ, aR, ac, E, ad, ae, F, G, af, aS, ag, n, ah, H, I int32
	var J, K, L, ai, aj, ak, al, am, d, o, p, an, q, aT, j, aU int32
	var r, aV, aW, aX, aY, ao, N, s, ap, O, aZ, a0, a1, aq, P, Q int32
	var R, t, ar, as, at, au, av, aw, c, h, ax, ay, a2, i, az, a3 int32
	var aA, aB, a4, aC, a5, a6, a7, a8, a9, aD, S, k, aE, u, ba, bb int32
	var bc, bd, aF int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	switch e - 3 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	}
	if l4 <= 0 {
		goto a
	}
	if e <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	T = 1
	U = e << (uint(T) % 32)
	v = 3
	V = b & v
	w = l2
	x = l3
	y = l4
d:
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	X = 0
	l = X
	z = e * 6
	A = X
	B = e << 2
	C = U
e:
	Y = 2
	aN = *(*int32)(unsafe.Add(a, uint32(l1+A<<(uint(Y)%32))))
	Z = *(*int32)(unsafe.Add(a, uint32(aN+w<<(uint(Y)%32))))
	D = 0
	if base.B2i32(uint32(b-T) < uint32(v)) == D {
		goto f
	}
	ad = W
	ae = D
g:
	F = ad + l
	G = Z + ae<<1
	af = V
h:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(aS)
	ag = af - 1
	if ag != 0 {
		F = F + U
		G = G + 2
		af = ag
		goto h
	}
i:
	n = 2
	ah = A + 1
	if ah != e {
		l = l + n
		z = z + n
		A = ah
		B = B + n
		C = C + n
		goto e
	}
	H = 1
	if H < y {
		w = w + H
		x = x + 4
		y = y - H
		goto d
	}
a:
	return
j:
	P = l2
	Q = l3
	R = l4
k:
	t = P << 2
	ar = *(*int32)(unsafe.Add(a, uint32(aG+t)))
	as = *(*int32)(unsafe.Add(a, uint32(t+aH)))
	at = *(*int32)(unsafe.Add(a, uint32(t+aI)))
	au = *(*int32)(unsafe.Add(a, uint32(t+aJ)))
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	aw = 0
	if b != 1 {
		goto l
	}
	k = av
	aE = aw
m:
	u = aE << 1
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(au+u))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ba)
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(u+at))))
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(bb)
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(u+as))))
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(bc)
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(u+ar))))
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(bd)
n:
	aF = 1
	if 2 <= R {
		P = P + aF
		Q = Q + 4
		R = R - aF
		goto k
	}
	goto a
o:
	I = l2
	J = l3
	K = l4
p:
	L = I << 2
	ai = *(*int32)(unsafe.Add(a, uint32(aK+L)))
	aj = *(*int32)(unsafe.Add(a, uint32(L+aL)))
	ak = *(*int32)(unsafe.Add(a, uint32(L+aM)))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	am = 0
	if b != 1 {
		goto q
	}
	s = al
	ap = am
r:
	O = ap << 1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ak+O))))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(aZ)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(O+aj))))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(a0)
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(O+ai))))
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(a1)
s:
	aq = 1
	if 2 <= K {
		I = I + aq
		J = J + 4
		K = K - aq
		goto p
	}
	goto a
b:
	if l4 <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	goto o
c:
	if l4 <= 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	goto j
f:
	f = W
	g = Z
	aa = D
t:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(f+l))) = uint16(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	*(*uint16)(unsafe.Add(a, uint32(f+C))) = uint16(aP)
	ab = 4
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(g+ab))))
	*(*uint16)(unsafe.Add(a, uint32(f+B))) = uint16(aQ)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(g+6))))
	*(*uint16)(unsafe.Add(a, uint32(f+z))) = uint16(aR)
	ac = f + e<<(uint(v)%32)
	E = aa + ab
	if b&-4 != E {
		f = ac
		g = g + 8
		aa = E
		goto t
	}
	if V == 0 {
		goto i
	}
	ad = ac
	ae = E
	goto g
q:
	d = al
	o = ai
	p = aj
	an = am
	q = ak
u:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aT)
	j = 2
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	*(*uint16)(unsafe.Add(a, uint32(d+j))) = uint16(aU)
	r = 4
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(d+r))) = uint16(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(q+j))))
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(aW)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(p+j))))
	*(*uint16)(unsafe.Add(a, uint32(d+8))) = uint16(aX)
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(o+j))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(aY)
	ao = d + 12
	N = an + j
	if b&-2 != N {
		d = ao
		o = o + r
		p = p + r
		an = N
		q = q + r
		goto u
	}
	if b&1 == 0 {
		goto s
	}
	s = ao
	ap = N
	goto r
l:
	c = av
	h = 0
	ax = aw
v:
	ay = h + au
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a2)
	i = 2
	az = h + at
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	*(*uint16)(unsafe.Add(a, uint32(c+i))) = uint16(a3)
	aA = 4
	aB = h + as
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	*(*uint16)(unsafe.Add(a, uint32(c+aA))) = uint16(a4)
	aC = h + ar
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	*(*uint16)(unsafe.Add(a, uint32(c+6))) = uint16(a5)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ay+i))))
	*(*uint16)(unsafe.Add(a, uint32(c+8))) = uint16(a6)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(az+i))))
	*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(a7)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(aB+i))))
	*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(a8)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(aC+i))))
	*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(a9)
	aD = c + 16
	S = ax + i
	if b&-2 != S {
		c = aD
		h = h + aA
		ax = S
		goto v
	}
	if b&1 == 0 {
		goto n
	}
	k = aD
	aE = S
	goto m
}
func Fn22706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn25085(m *base.Module, l0 int32, l1 int32) int32 {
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
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>5))+uint32(_consts[148]))))
	if aE == 0 {
		c = b
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[149])))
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>5))+uint32(_consts[150]))))
	if aR == 0 {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(aR<<2)+uint32(_consts[151])))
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
	be = Fn25082(m, l0, l1)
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
	aV = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ac)>>4))+uint32(_consts[152]))))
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
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[153]))))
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
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(al)>>4))+uint32(_consts[152]))))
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
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[153]))))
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
	ba = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aI)>>4))+uint32(_consts[152]))))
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
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[153]))))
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
func Fn26509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	a5 = Fn26041(m, d)
	a = m.M
	if a5 == 18 {
		goto Z
	}
	if 32 < uint32(a5) {
		a6 = 8640610
		goto aa
	}
	ag = a5
h:
	c3 = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[154])))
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
func Fn27096(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, h, W, k, t, X, Y, Z, aa, ab, ac, ad, ae, af, u, ag int32
	var ah, ai, v, aj, ak, al, am, an, l, d, i, ao, ap, aq, ar, w int32
	var as, at, au, av, aw, ax, ay, x, az, aA, aB, y, aC, aD, e, aE int32
	var aF, c, z, aG, A, B, aH, aI, aJ, aK, C, aL, n, aM, aN, D int32
	var aO, aP, aQ, E, aR, F, aS, o, aT, aU, G, aV, aW, aX, H, aY int32
	var I, aZ, p, a0, a1, J, a2, a3, a4, K, a5, L, a6, a7, a8, a9 int32
	var N, ba, bb, bc, O, bd, be, q, b, bf, P, bg, f, Q, R, j int32
	var S, bh, r, bi, T, bj, bk, bl, bm, bn, bo, bp, s, U, bq, g int32
	V = m.G0
	h = V - 16
	m.G0 = h
	if l0 == 0 {
		goto b
	}
	Fn27167(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if k != 1 {
		goto k
	}
l:
	t = Fn27162(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 < t {
		goto m
	}
	if t != 0 {
		goto f
	}
	aa = Fn27163(m, 1, 0, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto f
	}
	ac = Fn27159(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 <= ac {
		goto n
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	Fn27076(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = u
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27076(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(ai)
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = v
	aj = Fn27082(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = aj
e:
	m.G0 = h + 16
	return g
b:
	g = 0
	goto e
a:
	return 0
o:
	Fn27091(m, l0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
c:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bf <= 0 {
		g = b
		goto e
	}
	P = 0
	bg = m.G0
	f = bg - 16
	m.G0 = f
	if b == P {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q <= 0 {
		goto i
	}
	R = P
	j = 16
	S = Q
p:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	r = bh + j
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bi == 0 {
		goto q
	}
	s = S
r:
	U = R + 1
	if U < s {
		R = U
		j = j + 20
		S = s
		goto p
	}
i:
	m.G0 = f + 16
	g = b
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 1
	b = e
	goto c
j:
	if q != 0 {
		b = q
		goto c
	}
	goto b
d:
	bd = Fn27082(m, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	q = bd
	goto j
t:
	*(*int32)(unsafe.Add(a, uint32(h))) = k
	Fn27161(m, l0, 8960388, h)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	Fn27076(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = N
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27076(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(bc)
	O = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = O
	goto d
u:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if a0 != 0 {
		goto v
	}
	if p != 0 {
		goto w
	}
x:
	L = Fn27073(m, l0, 8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if L != 0 {
		b = L
		goto c
	}
	goto b
y:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if aT != 0 {
		goto z
	}
	if o != 0 {
		goto A
	}
B:
	I = Fn27073(m, l0, 3)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if I != 0 {
		b = I
		goto c
	}
	goto b
C:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if aM != 0 {
		goto D
	}
	if n != 0 {
		goto E
	}
F:
	F = Fn27073(m, l0, 4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if F != 0 {
		b = F
		goto c
	}
	goto b
G:
	C = Fn27082(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 1
	if C != 0 {
		b = C
		goto c
	}
	goto b
H:
	e = Fn27082(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	if aF != 0 {
		q = e
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if c == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if base.B2i32(aG == 10)|base.B2i32(z != 4) == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = A
	if A == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B != 0 {
		goto K
	}
L:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = c
g:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if aI == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aJ != 10 {
		b = e
		goto c
	}
	Fn27091(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b = e
	goto c
M:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if l != 0 {
		goto N
	}
	Fn27161(m, l0, 8923552, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
O:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	Fn27076(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = x
	az = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27076(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(aB)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = y
	aC = Fn27082(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = aC
	goto e
k:
	switch k {
	case 0:
		goto b
	default:
		goto t
	case 2:
		goto H
	case 3:
		goto G
	case 4:
		goto C
	case 5:
		goto y
	case 6:
		goto u
	case 7:
		goto o
	}
n:
	Fn27167(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+478)))
	if am != 1 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if an != 1 {
		goto h
	}
	goto M
m:
	Y = Fn27163(m, 0, 1, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto l
	}
	goto f
N:
	d = l0 + 724
	i = Fn27955(m, l)
	a = m.M
	ao = Fn27190(m, d, i)
	a = m.M
	if ao != 0 {
		goto P
	}
Q:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(av)
	goto O
P:
	if i != 0 {
		goto R
	}
S:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = ar + i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(as+w))) = uint8(at)
	goto Q
R:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, ap+aq, l, i)
	goto S
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = 0
	goto J
K:
	Fn27978(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto L
D:
	Fn27076(m, n)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = D
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27076(m, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(aQ)
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = E
	goto d
E:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if aR == 4 {
		goto d
	}
	goto F
z:
	Fn27076(m, o)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = G
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27076(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(aX)
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = H
	goto d
A:
	aY = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if aY == 3 {
		goto d
	}
	goto B
v:
	Fn27076(m, p)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = J
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	Fn27076(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+684)) = uint8(a4)
	K = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = K
	goto d
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if a5 == 8 {
		goto d
	}
	goto x
q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l0
	T = 8
	bj = *(*int32)(unsafe.Add(a, uint32(r-T)))
	bk = *(*int32)(unsafe.Add(a, uint32(r-16)))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, 3, f+T, bj)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto T
	}
U:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+120))
	s = bp
	goto r
T:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(bn+j))) = uint8(bo)
	goto U
}
func Fn27110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, ak, s, al, g, D, E, F, w, am, G, an, ao, ap, aq, ar int32
	var as, at, au, c, av, H, I, aw, ax, ay, J, az, aA, aB, aC, aD int32
	var aE, aF, aG, h, K, aH, aI, aJ, n, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, L, N, aU, aV, aW, aX, aY, aZ, o, d, a0, a1, a2 int32
	var a3, t, f, a4, a5, a6, O, a7, a8, p, a9, ba, x, P, y, bb int32
	var Q, R, S, z, q, r, T, U, V, bc, W, bd, X, i, be, Y int32
	var bf, Z, j, bg, aa, A, B, bh, bi, bj, k, bk, bl, bm, bn, bo int32
	var ab, bp, bq, ac, br, bs, bt, bu, bv, u, ad, C, bw, bx, by, ae int32
	var bz, af, bA, ag, ah, bB, bC, bD, bE, bF, ai, bG, aj, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, l, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var e, v int32
	b = 0
	ak = m.G0
	s = ak - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	if l0 == b {
		v = b
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if al == 0 {
		goto r
	}
s:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if an != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if ap == -1 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if aq != 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	if ar != 0 {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+684)))
	if as != 1 {
		goto u
	}
h:
	Fn27161(m, l0, 8788910, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = b
g:
	m.G0 = s + 16
	return v
r:
	g = l0 + 724
	if g != 0 {
		goto v
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
	goto s
v:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D != 24330144 {
		goto w
	}
	F = 256
	w = Fn27977(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w == 0 {
		goto x
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(am)
	G = F
y:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	goto l
w:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(E)
	goto l
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = 24330144
	G = 0
	goto y
t:
	*(*int32)(unsafe.Add(a, uint32(s))) = 8676973
	Fn27161(m, l0, 8853451, s)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		v = b
		goto g
	}
a:
	return 0
u:
	au = m.G0
	c = au - 16
	m.G0 = c
	av = 70
	H = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	I = H + 5
	aw = Fn27147(m, I, l0)
	a = m.M
	if aw != 0 {
		goto z
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(ax+ay))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = H + 1
	J = 0
A:
	if J < 0 {
		e = b
		goto b
	}
	az = Fn27153(m, l1, 4, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az < 0 {
		e = b
		goto b
	}
	aB = Fn27153(m, 1, 2, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB < 0 {
		e = b
		goto b
	}
	aD = Fn27153(m, 1, 2, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 0 {
		e = b
		goto b
	}
	aF = Fn27153(m, l7, 2, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		e = b
		goto b
	}
	if 0 < l7 {
		goto B
	}
C:
	aU = Fn27153(m, 1, 2, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU < 0 {
		e = b
		goto b
	}
	aW = Fn27157(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		e = b
		goto b
	}
	aY = Fn27162(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		e = b
		goto b
	}
	o = 7
D:
	d = 0
c:
	if d&1 != 0 {
		goto E
	}
F:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = t
	f = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if t < a4 {
		goto G
	}
	O = -1
H:
	if O != 0 {
		d = f
		goto c
	}
	a7 = Fn27152(m, c+8, 4, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		d = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p <= 3 {
		goto I
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	P = base.I32_extend8_s(x)
	if uint32(p) < 30001 {
		goto m
	}
	switch x - 65 {
	case 0, 3, 4, 13, 19, 21, 35, 51:
		goto m
	default:
	}
	Fn27168(m, l0, P, p)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
f:
	Fn27081(m, l0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
e:
	bX = Fn27082(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	e = bX
b:
	m.G0 = c + 16
	v = e
	goto g
z:
	J = -1
	goto A
B:
	h = l6
	K = l7
J:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = Fn27153(m, aH, 4, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		e = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == -1 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aK != 0 {
		goto K
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	aQ = Fn27147(m, aP+n, l0)
	a = m.M
	if aQ != 0 {
		goto L
	}
	if n != 0 {
		goto M
	}
N:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = aT + n
	L = 0
O:
	if L != 0 {
		e = b
		goto b
	}
n:
	N = K - 1
	if N != 0 {
		h = h + 12
		K = N
		goto J
	}
	goto C
K:
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aM = Fn27153(m, aL, n, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto n
	}
	e = b
	goto b
L:
	L = -1
	goto O
M:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, aR+aS, aO, n)
	goto N
P:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+684)))
	if bQ == 1 {
		goto Q
	}
o:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn27155(m, l0, bS+bT+5)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	o = l
	goto D
E:
	a0 = Fn27163(m, 1, 0, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto f
	}
	a2 = Fn27159(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 < 0 {
		goto f
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = t + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+t))))
	*(*uint8)(unsafe.Add(a, uint32(c+15))) = uint8(a6)
	O = 0
	goto H
I:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	Fn27168(m, l0, a9, p)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto f
m:
	y = p - 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if bb-Q < y {
		goto R
	}
	switch x - 65 {
	case 0:
		goto S
	default:
	case 4:
		goto T
	case 13:
		goto U
	case 18:
		goto V
	case 21:
		goto W
	case 25:
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Fn27161(m, l0, 8422013, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn27081(m, l0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = bM + bN + 5
	goto e
R:
	R = Q + y
	S = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	if uint32(R) <= uint32(z) {
		A = S
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	r = R - q
	T = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if q < T {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+644)) = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
aa:
	if uint32(r) <= uint32(z) {
		A = S
		goto i
	}
	X = z
ab:
	i = X << 1
	if 0 < i {
		goto ac
	}
ad:
	if uint32(i) < uint32(r) {
		goto j
	}
	if i <= 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	Y = Fn27980(m, be, i)
	a = m.M
	if Y == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = Y
	B = 0
p:
	if B == 0 {
		d = f
		goto c
	}
	Fn27173(m, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto f
i:
	B = A
	goto p
Y:
	if q <= 0 {
		goto aa
	}
	U = T - q
	if U != 0 {
		goto ae
	}
af:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = bc - W
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = bd - W
	goto Z
ae:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, V, q+V, U)
	goto af
ac:
	if uint32(i) < uint32(r) {
		X = i
		goto ab
	}
	goto ad
j:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+636))
	Z = bf
ag:
	j = Z - -8192
	if 0 < j {
		goto ah
	}
ai:
	if uint32(j) < uint32(r) {
		goto k
	}
	if j <= 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	aa = Fn27980(m, bg, j)
	a = m.M
	if aa == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+636)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+632)) = aa
	B = 0
	goto p
ah:
	if uint32(j) < uint32(r) {
		Z = j
		goto ag
	}
	goto ai
k:
	Fn27193(m, l0+724, 9314277)
	a = m.M
	A = -1
	goto i
d:
	goto P
S:
	bO = Fn27169(m, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		d = f
		goto c
	}
	l = o
	goto d
V:
	bI = Fn27171(m, l0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		d = f
		goto c
	}
	l = o
	goto d
X:
	bv = m.G0
	u = bv - 16
	m.G0 = u
	ad = -1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	if C < bw {
		goto aj
	}
	ae = ad
ak:
	if ae == 0 {
		goto al
	}
	ah = ad
am:
	m.G0 = u + 16
	if ah != 0 {
		d = f
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn27155(m, l0, bB+bC+5)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	if bE != 0 {
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+684)))
	if bF != 0 {
		goto e
	}
	if o != 1 {
		goto an
	}
	ai = Fn27073(m, l0, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = ai
	if ai != 0 {
		goto e
	}
	aj = 8397341
ao:
	Fn27161(m, l0, aj, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto f
U:
	bt = Fn27170(m, l0, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		d = f
		goto c
	}
	l = o
	goto d
T:
	br = Fn27170(m, l0, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		d = f
		goto c
	}
	l = 7
	goto d
W:
	bi = Fn27152(m, l4, 4, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		d = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	if k == -1 {
		goto ap
	}
	if l5 != 0 {
		goto aq
	}
	if l3 == -1 {
		goto q
	}
	if k <= l3 {
		goto q
	}
	Fn27161(m, l0, 8997030, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn27173(m, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto e
ap:
	l = 1
	goto d
aq:
	bk = Fn27152(m, l2, k, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		d = f
		goto c
	}
	l = 1
	goto d
q:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if uint32(k) <= uint32(bo-ab) {
		goto ar
	}
	ac = -1
as:
	if ac != 0 {
		d = f
		goto c
	}
	l = 1
	goto d
ar:
	if k != 0 {
		goto at
	}
au:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = bq + k
	ac = 0
	goto as
at:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	base.MemoryCopy(m, l2, bp+ab, k)
	goto au
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = C + 1
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+C))))
	*(*uint8)(unsafe.Add(a, uint32(u+15))) = uint8(by)
	ae = 0
	goto ak
al:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(u)+15)))
	af = (bz - 69) & 255
	if uint32(af) <= 15 {
		goto av
	}
	ag = 4
aw:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = ag
	ah = 0
	goto am
av:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[155]))))
	ag = bA
	goto aw
an:
	aj = 8471747
	goto ao
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if bR == 1 {
		goto e
	}
	goto o
	goto o
}
func Fn27501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	return -1
c:
	*(*int32)(unsafe.Add(a, _consts[94])) = 22
	return -1
d:
	*(*int32)(unsafe.Add(a, _consts[94])) = 22
	return -1
e:
	*(*int32)(unsafe.Add(a, _consts[94])) = 28
	return -1
f:
	I = l6
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[94])) = 28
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
	Fn27500(m, l1, l2, l3, l4, b, e)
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
	Fn27502(m, d, f, l, l6)
	a = m.M
	if ab == 0 {
		goto s
	}
t:
	Fn27502(m, f, d, l, l6)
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
	Fn27502(m, d, f, l, l6)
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
	Fn27502(m, f, d, l, l6)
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
	Fn27500(m, l1, l2, b, e, l8, l9)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	az = 0
y:
	return az
j:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	return -1
k:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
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
	s = Fn27977(m, g+63)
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
	Fn27978(m, N)
	a = m.M
	goto A
C:
	t = s
	u = (s + 63) & -64
	goto E
B:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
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
func Fn27696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var f, F, G, bh, bi, ap, r, s, aq, ar, t, H, I, bj, J, k int64
	var as, bk, bl, o, p, u, g, at, au, av, aw, K, bm, bn, ax, v int64
	var w, ay, az, x, L, N, bo, O, P, aA, aB, bp, aC, aD, bq, Q int64
	var aE, aF, br, b int64
	var bs, h, bt, l, aG, aH, y, bu, bv, R, aI, bw, bx, z, aJ, by int32
	var S, T, aK, aL, i, aM, bz, A, U, bA, bB, aN, e, bC, aO, bD int32
	var aP, aQ, aR, V, aS, W, bE, aT, B, bF, bG, n, bH, bI, q, aU int32
	var bJ, bK, aV, c, aW, X, C, aX, bL, Y, bM, Z, bN, aa, bO, ab int32
	var bP, ac, bQ, ad, bR, ae, bS, bT, aY, bU, bV, bW, af, aZ, bX, bY int32
	var bZ, b0, b1, b2, b3, a0, ag, b4, b5, D, b6, b7, ah, b8, b9, ai int32
	var aj, a1, a2, j, a3, ca, ak, d, al, cb, a4, cc, a5, a6, a7, am int32
	var a8, a9, an, cd, ba, ce, bb, ao, bc, bd, cf, cg, be, bf, ch, bg int32
	var ci, E, cj, ck, cl, cm, cn int32
	f = 0
	bs = m.G0
	h = bs - 32
	m.G0 = h
	switch l4 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		b = f
		goto a
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	default:
	case 14:
		goto s
	case 19:
		goto t
	}
	br = Fn27643(m, l0, l2, l3, l4)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	b = br
a:
	m.G0 = h + 32
	return b
r:
	if l1 == 0 {
		b = f
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = Fn27955(m, be)
	a = m.M
	if bf != 0 {
		goto u
	}
v:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn27978(m, ch)
	a = m.M
	bg = l1 + 40
	ci = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	Fn27978(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if E != 0 {
		goto w
	}
x:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn27692(m, cl)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	Fn27978(m, l1)
	a = m.M
	b = f
	goto a
q:
	bd = l1 + 40
	if 8 <= uint64(l3) {
		goto y
	}
	aF = -1
z:
	b = aF
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(h+24))) = -1
	ba = 16
	*(*int64)(unsafe.Add(a, uint32(h+ba))) = 81604378629
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 17179869187
	*(*int64)(unsafe.Add(a, uint32(h))) = 8589934593
	ce = m.G0
	bb = ce - ba
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = h
	ao = h
	Q = int64(1) << (uint(base.I64_extend_i32_u(int32(0))) % 64)
A:
	bc = ao + 4
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = bc
	aE = int64(*(*int32)(unsafe.Add(a, uint32(ao))))
	if 0 <= aE {
		ao = bc
		Q = Q | int64(1)<<(uint(aE)%64)
		goto A
	}
	b = Q
	goto a
t:
	if uint64(l3) <= 23 {
		goto B
	}
	cd = 51
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(cd)
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bq | 4
	b = f
	goto a
p:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l2)+54)) = uint16(a8)
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aB | 128
	if aB&8 == 0 {
		b = f
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	a9 = a8 & 65535
	if a9 == 258 {
		goto C
	}
	aC = 28
D:
	if a9 == 257 {
		goto E
	}
	aD = aC
F:
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = bp + aD
	b = f
	goto a
o:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if e == 0 {
		n = l2
		o = l3
		p = f
		goto e
	}
	G = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bC != 1 {
		k = G
		goto f
	}
	bh = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int64)(unsafe.Add(a, uint32(e)+16))
	ap = bh - bi
	if uint64(ap) < uint64(l3) {
		goto G
	}
	r = l3
H:
	if r == 0 {
		k = G
		goto f
	}
	s = G
I:
	aq = 4294967295
	ar = r - s
	if uint64(aq) <= uint64(ar) {
		goto J
	}
	t = ar
K:
	aO = base.I32_wrap_i64(t)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bD != 1 {
		goto g
	}
	H = *(*int64)(unsafe.Add(a, uint32(e)+16))
	I = H + t
	if uint64(I) < uint64(H) {
		goto g
	}
	bj = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if uint64(I) <= uint64(bj) {
		goto L
	}
g:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aP)
	V = aP
h:
	if aO != 0 {
		goto M
	}
N:
	J = t + s
	if uint64(J) < uint64(r) {
		s = J
		goto I
	}
	k = J
f:
	as = l3 - k
	aS = l2 + base.I32_wrap_i64(k)
	W = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bE == 1 {
		goto O
	}
	aT = 0
P:
	if aT == 0 {
		n = aS
		o = as
		p = k
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if B != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	n = aS
	o = as
	p = k
e:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if bH != 0 {
		goto S
	}
	u = -1
	g = Fn27651(m, l0, n, o)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if g < 0 {
		goto T
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if g != 0 {
		goto U
	}
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	b2 = Fn15491(m, b1, n, base.I32_wrap_i64(g))
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
	a0 = base.B2i32(b2 == 1)
W:
	if a0 == 0 {
		goto X
	}
	if uint64(g) < uint64(o) {
		goto Y
	}
	aA = p
Z:
	b = aA + g
	goto a
n:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(bt)
	l = l1 + 6
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aG == 258 {
		goto aa
	}
	aH = 16
ab:
	if aG == 257 {
		goto ac
	}
	y = aH
ad:
	bu = Fn27689(m, l, y)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if bu == 0 {
		goto ae
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bw = Fn27955(m, aI)
	a = m.M
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	z = l1 + 40
	aJ = Fn27690(m, aI, base.I64_extend_i32_u(bw), l, bx, l+y, z)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aJ
	if aJ == 0 {
		goto af
	}
	F = base.I64_extend_i32_u(y | 2)
	S = 0
	if 4294967295 < uint64(F) {
		A = S
		goto d
	}
	if l == 0 {
		goto ag
	}
	aL = Fn27977(m, 24)
	a = m.M
	if aL == 0 {
		A = S
		goto d
	}
	i = aL
	aM = l
ah:
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aM
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(base.B2i32(l == 0))
	A = i
d:
	U = A
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = U
	if U != 0 {
		b = f
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn27692(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = aN
	if z != 0 {
		goto aj
	}
ak:
	b = -1
	goto a
aa:
	aH = 12
	goto ab
ac:
	y = 8
	goto ad
b:
	return 0
ae:
	R = l1 + 40
	if R != 0 {
		goto al
	}
am:
	b = -1
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = 20
	goto am
af:
	b = -1
	goto a
ag:
	T = Fn27977(m, base.I32_wrap_i64(F))
	a = m.M
	if T == 0 {
		A = S
		goto d
	}
	aK = Fn27977(m, 24)
	a = m.M
	if aK != 0 {
		i = aK
		aM = T
		goto ah
	}
	Fn27978(m, T)
	a = m.M
	U = 0
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(z))) = 14
	goto ak
G:
	r = ap
	goto H
J:
	t = aq
	goto K
L:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aR == aQ {
		V = aQ
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = I
	V = aR + base.I32_wrap_i64(H)
	goto h
M:
	base.MemoryCopy(m, l2+base.I32_wrap_i64(s), V, aO)
	goto N
O:
	bk = *(*int64)(unsafe.Add(a, uint32(W)+16))
	bl = *(*int64)(unsafe.Add(a, uint32(W)+8))
	aT = base.B2i32(bk == bl)
	goto P
Q:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if bF == 1 {
		goto an
	}
ao:
	Fn27978(m, B)
	a = m.M
	goto R
an:
	bG = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn27978(m, bG)
	a = m.M
	goto ao
S:
	b = p
	goto a
T:
	q = l1 + 40
	if l0 == 0 {
		goto ap
	}
	aU = Fn27625(m, l0)
	a = m.M
	if q == 0 {
		goto i
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aV = bK
aq:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aV
i:
	b = u
	goto a
ap:
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 18
	aV = 0
	goto aq
U:
	aW = c + 24
	X = c + 8
	C = n
	at = g
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aX == 16 {
		goto as
	}
	af = aX
at:
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = af + aZ
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(af+aW))))
	bZ = bX ^ bY
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bZ)
	au = at - 1
	if au != 0 {
		C = C + aZ
		at = au
		goto ar
	}
	goto V
as:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	Y = bL + 1
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(Y)
	if Y&255 == Y {
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	Z = bM + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(Z)
	if Z&255 == Z {
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	aa = bN + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aa)
	if aa&255 == aa {
		goto c
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	ab = bO + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ab)
	if ab&255 == ab {
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	ac = bP + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ac)
	if ac&255 == ac {
		goto c
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	ad = bQ + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ad)
	if ad&255 == ad {
		goto c
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	ae = bR + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ae)
	if ae&255 == ae {
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	bT = bS + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bT)
c:
	aY = 0
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = Fn27688(m, bU, X, aW)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if bV == 0 {
		a0 = aY
		goto W
	}
	af = aY
	goto at
X:
	ag = l1 + 40
	if ag != 0 {
		goto au
	}
av:
	b = u
	goto a
au:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = 20
	goto av
Y:
	b4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	D = l1 + 6
	b6 = Fn27691(m, b5, D)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	if b6 == 0 {
		goto aw
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn27692(m, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto b
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = ai
	av = 10
	if D == 0 {
		goto ax
	}
	a2 = Fn27977(m, 24)
	a = m.M
	if a2 == 0 {
		ak = ai
		goto j
	}
	j = a2
	a3 = D
ay:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a3
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ca)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(base.B2i32(D == 0))
	ak = j
j:
	d = ak
az:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d
	if d == 0 {
		goto aA
	}
	aw = o - g
	K = 0
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cb != 1 {
		P = K
		goto k
	}
	bm = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ax = bm - bn
	if uint64(ax) < uint64(aw) {
		goto aB
	}
	v = aw
aC:
	if v == 0 {
		P = K
		goto k
	}
	w = K
aD:
	ay = 4294967295
	az = v - w
	if uint64(ay) <= uint64(az) {
		goto aE
	}
	x = az
aF:
	a4 = base.I32_wrap_i64(x)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cc != 1 {
		goto l
	}
	L = *(*int64)(unsafe.Add(a, uint32(d)+16))
	N = L + x
	if uint64(N) < uint64(L) {
		goto l
	}
	bo = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if uint64(N) <= uint64(bo) {
		goto aG
	}
l:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a5)
	am = a5
m:
	if a4 != 0 {
		goto aH
	}
aI:
	O = x + w
	if uint64(O) < uint64(v) {
		w = O
		goto aD
	}
	P = O
k:
	aA = P + p
	goto Z
aw:
	ah = l1 + 40
	if ah != 0 {
		goto aJ
	}
aK:
	b = u
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ah))) = 20
	goto aK
ax:
	aj = Fn27977(m, base.I32_wrap_i64(av))
	a = m.M
	if aj == 0 {
		ak = ai
		goto j
	}
	a1 = Fn27977(m, 24)
	a = m.M
	if a1 != 0 {
		j = a1
		a3 = aj
		goto ay
	}
	Fn27978(m, aj)
	a = m.M
	d = 0
	goto az
aA:
	al = l1 + 40
	if al != 0 {
		goto aL
	}
aM:
	b = u
	goto a
aL:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = 14
	goto aM
aB:
	v = ax
	goto aC
aE:
	x = ay
	goto aF
aG:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a7 == a6 {
		am = a6
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = N
	am = a7 + base.I32_wrap_i64(L)
	goto m
aH:
	base.MemoryCopy(m, n+base.I32_wrap_i64(g)+base.I32_wrap_i64(w), am, a4)
	goto aI
C:
	aC = 24
	goto D
E:
	aD = 20
	goto F
B:
	an = l1 + 40
	if an != 0 {
		goto aN
	}
aO:
	b = -1
	goto a
aN:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = 18
	goto aO
y:
	cf = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cg
	aF = 8
	goto z
u:
	base.MemoryFill(m, be, int32(0), bf)
	goto v
w:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if cj == 1 {
		goto aP
	}
aQ:
	Fn27978(m, E)
	a = m.M
	goto x
aP:
	ck = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn27978(m, ck)
	a = m.M
	goto aQ
}
func Fn27764(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, a1, b, ad, ae, v, af, ag, f, c, g, w, I, d, a2, J int32
	var ah, a3, ai, a4, a5, K, aj, x, ak, y, al, am, z, an, j, L int32
	var ao, N, ap, aq, ar, O, P, as, Q, at, B, au, h, R, k, a6 int32
	var a7, av, aw, a8, C, r, D, a9, e, S, ax, ba, bb, ay, E, l int32
	var bc, s, bd, az, aA, aB, be, aC, aD, aE, bf, T, bg, U, aF, bh int32
	var aG, V, aH, aI, bi, aJ, W, aK, bj, bk, aL, X, aM, F, Y, aN int32
	var G, bl, aO, aP, aQ, aR, aS, aT, Z, aU, aV, A, H, aW, aX, bm int32
	var bn, t, aY, bo, aa, ab, aZ, n, o, p, q, ac, a0, bp, i int32
	u = 0
	a1 = m.G0
	b = a1 - 8208
	m.G0 = b
	if l0 == u {
		goto q
	}
	ad = 4097
	ae = Fn27941(m, l0, 0, ad)
	a = m.M
	if ae != 0 {
		goto r
	}
	v = ad
s:
	if v == 0 {
		goto t
	}
	if 4096 <= uint32(v) {
		goto d
	}
	af = 4096 - v
	ag = v + 1
	if ag != 0 {
		goto u
	}
v:
	f = af
	c = u
	g = u
	w = u
	I = u
f:
	d = b + 4096 + f
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a2 == 47 {
		goto w
	}
	if d&3 == 0 {
		j = d
		goto e
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aj == 0 {
		goto x
	}
	if aj != 47 {
		goto y
	}
	R = d
h:
	k = R - d
	if k|w != 0 {
		goto z
	}
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(aI)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bi == 47 {
		goto i
	}
	aJ = b + 4096
	W = *(*int32)(unsafe.Add(a, _consts[156]))
	if aJ == 0 {
		goto A
	}
	bj = Fn27955(m, W)
	a = m.M
	if 4097 < uint32(bj+1) {
		goto B
	}
	bk = Fn27949(m, aJ, W)
	a = m.M
	aL = bk
C:
	X = aL
j:
	if X == 0 {
		i = aI
		goto b
	}
	aM = Fn27955(m, b+4096)
	a = m.M
	if g == 0 {
		goto D
	}
	F = aM
	Y = 0
	aN = g
E:
	if 2 <= uint32(F) {
		goto F
	}
	aQ = F
G:
	aR = aQ
	aS = 0
H:
	aT = Y + 2
	if uint32(aT) < uint32(c) {
		goto I
	}
	Z = aT
J:
	aU = aR + aS
	aV = aN - 1
	if aV != 0 {
		F = aU
		Y = Z
		aN = aV
		goto E
	}
	A = aU
	H = Z
K:
	aW = c - H
	if H == c {
		t = A
		goto k
	}
	aX = b + 4096 + A
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aX-1))))
	if bm == 47 {
		t = A
		goto k
	}
	bn = 47
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(bn)
	t = A + 1
k:
	if uint32(aW+t-4095) < 4294963200 {
		goto d
	}
	aY = aW + 1
	if aY != 0 {
		goto L
	}
M:
	if t == 0 {
		goto i
	}
	base.MemoryCopy(m, b, b+4096, t)
i:
	bo = Fn27955(m, b)
	a = m.M
	aa = bo + 1
	ab = Fn27977(m, aa)
	a = m.M
	if ab == 0 {
		goto l
	}
	if aa == 0 {
		goto l
	}
	base.MemoryCopy(m, ab, b, aa)
l:
	i = ab
b:
	m.G0 = b + 8208
	return i
q:
	*(*int32)(unsafe.Add(a, _consts[94])) = 28
	i = 0
	goto b
r:
	v = ae - l0
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	i = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, _consts[94])) = 37
	i = 0
	goto b
u:
	base.MemoryCopy(m, b+4096+af, l0, ag)
	goto v
c:
	ac = n
N:
	a0 = ac + 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b+4096+ac))))
	if bp == 47 {
		ac = a0
		goto N
	}
	f = a0 - 1
	c = o
	g = p
	w = q
	goto f
w:
	J = 1
	ah = f + J
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+(b+4096)))))
	ai = 47
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ai)
	if a3 != ai {
		K = J
		goto m
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if a4 == 47 {
		K = J
		goto m
	}
	a5 = 47
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a5)
	K = 2
m:
	n = ah
	o = K
	p = 0
	q = 0
	goto c
n:
	aZ = 0
	n = e
	o = aZ
	p = g
	q = aZ
	goto c
a:
	R = h
	goto h
e:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = -2139062144
	if (16843008-L|L)&ao != ao {
		Q = j
		goto o
	}
	N = j
	ap = L
O:
	aq = ap ^ 791621423
	ar = -2139062144
	if (16843008-aq|aq)&ar != ar {
		Q = N
		goto o
	}
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	as = -2139062144
	if (16843008-P|P)&as == as {
		N = O
		ap = P
		goto O
	}
	Q = O
o:
	at = Q - 1
P:
	B = at + 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if au == 0 {
		h = B
		goto a
	}
	if au != 47 {
		at = B
		goto P
	}
	h = B
	goto a
y:
	x = d + 1
	if x&3 == 0 {
		goto Q
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ak == 0 {
		h = x
		goto a
	}
	if ak == 47 {
		h = x
		goto a
	}
	y = d + 2
	if y&3 == 0 {
		goto R
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if al == 0 {
		h = y
		goto a
	}
	if al == 47 {
		h = y
		goto a
	}
	am = 3
	z = d + am
	if z&am == 0 {
		goto S
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if an == 0 {
		h = z
		goto a
	}
	if an == 47 {
		h = z
		goto a
	}
	j = d + 4
	goto e
x:
	R = d
	goto h
Q:
	j = x
	goto e
R:
	j = y
	goto e
S:
	j = z
	goto e
z:
	if k != 1 {
		goto T
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a6 == 46 {
		n = f + 1
		o = c
		p = g
		q = w
		goto c
	}
T:
	if c == 0 {
		C = f
		r = k
		goto p
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+c-1))))
	if a7 == 47 {
		C = f
		r = k
		goto p
	}
	if f == 0 {
		goto d
	}
	av = 1
	aw = f - av
	a8 = 47
	*(*uint8)(unsafe.Add(a, uint32(aw+(b+4096)))) = uint8(a8)
	C = aw
	r = k + av
p:
	D = c + r
	if 4095 < uint32(D) {
		goto d
	}
	if r != 0 {
		goto U
	}
V:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(b+D))) = uint8(a9)
	e = r + C
	S = 1
	if k != 2 {
		E = S
		goto g
	}
	ax = b + 4096 + e
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ax-2))))
	if ba != 46 {
		E = S
		goto g
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ax-1))))
	if bb != 46 {
		E = S
		goto g
	}
	if uint32(c) <= uint32(g*3) {
		goto W
	}
	ay = 0
	if w == ay {
		goto X
	}
	E = ay
g:
	l = Fn27741(m, b, b+4096, e)
	a = m.M
	if l == e {
		goto d
	}
	if l == 0 {
		goto Y
	}
	if 0 <= l {
		goto Z
	}
	bc = *(*int32)(unsafe.Add(a, _consts[94]))
	if bc != 28 {
		i = 0
		goto b
	}
	if E != 0 {
		goto aa
	}
	if c == 0 {
		goto n
	}
X:
	s = c
ab:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s+(b-1)))))
	if bd != 47 {
		goto ac
	}
	aA = 0
	if s == 1 {
		goto ad
	}
	aB = s - 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if be == 47 {
		goto ae
	}
	aC = aB
af:
	if s != 2 {
		goto ag
	}
	aD = aC
ah:
	n = e
	o = aD
	p = g
	q = aA
	goto c
U:
	base.MemoryCopy(m, b+c, b+4096+C, r)
	goto V
Z:
	T = I + 1
	if T == 40 {
		goto ai
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l+b+4095))))
	if bg == 47 {
		goto aj
	}
	aG = e
ak:
	V = aG - l
	if l == 0 {
		f = V
		I = T
		goto f
	}
	aH = b + 4096
	base.MemoryCopy(m, aH+V, aH, l)
	f = V
	I = T
	goto f
aa:
	if k != 0 {
		goto al
	}
	aE = c
am:
	bf = int32(*(*int8)(unsafe.Add(a, uint32(b+4096+e))))
	n = e
	o = aE
	p = g
	q = bf
	goto c
W:
	n = e
	o = D
	p = g + 1
	q = w
	goto c
Y:
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	i = 0
	goto b
ac:
	az = s - 1
	if az != 0 {
		s = az
		goto ab
	}
	goto n
ad:
	n = e
	o = 1
	p = g
	q = aA
	goto c
ae:
	aC = 2
	goto af
ag:
	aD = aB
	goto ah
al:
	aE = D
	goto am
ai:
	*(*int32)(unsafe.Add(a, _consts[94])) = 32
	i = 0
	goto b
aj:
	U = e
an:
	aF = U + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+4096+U))))
	if bh == 47 {
		U = aF
		goto an
	}
	aG = aF - 1
	goto ak
A:
	aK = Fn27951(m, W)
	a = m.M
	if aK != 0 {
		aL = aK
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	X = 0
	goto j
B:
	*(*int32)(unsafe.Add(a, _consts[94])) = 68
	X = 0
	goto j
D:
	A = aM
	H = 0
	goto K
F:
	G = F
ao:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+4095+G))))
	if bl == 47 {
		aR = G
		aS = -1
		goto H
	}
	aO = 1
	aP = G - aO
	if uint32(aO) < uint32(aP) {
		G = aP
		goto ao
	}
	aQ = 1
	goto G
I:
	Z = Y + 3
	goto J
L:
	base.MemoryCopy(m, t+b, b+H, aY)
	goto M
}
func Fn27766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, aY, aZ, c, ab, a0, a1, ac, a2, a3, ad, a4, a5, ae, a6 int32
	var a7, af, a8, ag, a9, ah, ai, ba, bb, bc, aj, bd, be, bf, bg, bh int32
	var bi, bj, bk, ak, l, bl, bm, e, y, bn, z, A, al, bo, am, an int32
	var ao, B, C, bp, D, ap, E, F, aq, bq, p, G, ar, as, n, f int32
	var g, o, br, bs, h, H, bt, I, J, at, bu, au, av, aw, K, L int32
	var bv, N, ax, O, P, ay, bw, i, bx, az, aA, Q, R, aB, aC, q int32
	var S, aD, T, by, aE, bz, j, bA, aF, aG, U, aH, aI, V, aJ, aK int32
	var aL, W, aM, d, k, r, aN, aO, aP, X, aQ, aR, Y, s, aS, Z int32
	var t, u, aa, aT, aU, aV, aW, bB, bC, bD, bE, bF, bG, v int32
	var bH, bI, w, x int64
	_, _, _, _, _ = bd, bi, bl, br, bx
	aX = m.G0
	b = aX - 208
	m.G0 = b
	switch l0 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 5
	v = 0
c:
	m.G0 = b + 208
	return v
e:
	*(*int32)(unsafe.Add(a, _consts[94])) = 51
	v = 0
	goto c
l:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	bF = Fn27917(m, l2, l3, 8952310, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto f
	}
	if uint32(bF) < uint32(l3) {
		v = l2
		goto c
	}
	goto e
m:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	c = 8
	ab = aY | aZ<<(uint(c)%32)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	ac = a0 | a1<<(uint(c)%32)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ad = a2 | a3<<(uint(c)%32)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	ae = a4 | a5<<(uint(c)%32)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	af = a6 | a7<<(uint(c)%32)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	ag = l1 + c
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ah = a8 | a9<<(uint(c)%32)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	if bH|(bI^4294901760) != 0 {
		goto n
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*int32)(unsafe.Add(a, uint32(b+52))) = bh
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bg
	*(*int32)(unsafe.Add(a, uint32(b+44))) = bf
	*(*int32)(unsafe.Add(a, uint32(b+40))) = ai
	*(*int32)(unsafe.Add(a, uint32(b+36))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+32))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	bi = Fn27917(m, b+96, 100, 8952292, b+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto f
	}
o:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bk == 0 {
		goto d
	}
	ak = 2
	l = b + 96
	bl = 9207316
	bm = m.G0
	e = bm - 32
	w = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	y = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if y == 0 {
		goto p
	}
	bn = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if bn != 0 {
		goto q
	}
	F = 0
r:
	aq = F + 1
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l+F))))
	if bq == y {
		F = aq
		goto r
	}
	p = aq - 1
g:
	if p <= 3 {
		goto s
	}
	G = p
t:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if ar == 0 {
		goto u
	}
	as = ar
	n = 2
	f = G
	g = 0
v:
	if as&255 == 58 {
		goto w
	}
	Q = f
	R = g
x:
	aB = n + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b+96+n))))
	if aC != 0 {
		as = aC
		n = aB
		f = Q
		g = R
		goto v
	}
	q = Q
	S = R
	aD = aB
y:
	if q < 4 {
		goto d
	}
	T = b + 96 + S
	by = 14906
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(by)
	aE = aD - (q + S)
	if aE == 0 {
		goto d
	}
	base.MemoryCopy(m, T+2, T+q, aE)
d:
	bz = Fn27955(m, b+96)
	a = m.M
	if uint32(l3) <= uint32(bz) {
		goto e
	}
	j = b + 96
	if (j^l2)&3 != 0 {
		goto z
	}
	if j&3 == 0 {
		d = j
		k = l2
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aF)
	if aF == 0 {
		goto a
	}
	aG = l2 + 1
	U = b + 97
	if U&3 == 0 {
		goto A
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aH)
	if aH == 0 {
		goto a
	}
	aI = l2 + 2
	V = b + 98
	if V&3 == 0 {
		goto B
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aJ)
	if aJ == 0 {
		goto a
	}
	aK = 3
	aL = l2 + aK
	W = b + 99
	if W&aK == 0 {
		goto C
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(aM)
	if aM == 0 {
		goto a
	}
	d = b + 100
	k = l2 + 4
b:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = -2139062144
	if (16843008-r|r)&aN != aN {
		Z = d
		t = r
		u = k
		goto h
	}
	aO = d
	aP = r
	X = k
D:
	*(*int32)(unsafe.Add(a, uint32(X))) = aP
	aQ = 4
	aR = X + aQ
	Y = aO + aQ
	s = *(*int32)(unsafe.Add(a, uint32(Y)))
	aS = -2139062144
	if (16843008-s|s)&aS == aS {
		aO = Y
		aP = s
		X = aR
		goto D
	}
	Z = Y
	t = s
	u = aR
h:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(t)
	if t&255 == 0 {
		goto a
	}
	aa = Z + 1
	aT = u
E:
	aU = 1
	aV = aT + aU
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(aW)
	if aW != 0 {
		aa = aa + aU
		aT = aV
		goto E
	}
a:
	v = l2
	goto c
n:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+14)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+13)))
	*(*int32)(unsafe.Add(a, uint32(b+84))) = ab
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ah
	aj = 8
	*(*int32)(unsafe.Add(a, uint32(b+88))) = bc | ai<<(uint(aj)%32)
	*(*int32)(unsafe.Add(a, uint32(b+92))) = ba | bb<<(uint(aj)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	bd = Fn27917(m, b+96, 100, 8422167, b - -64)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		goto o
	}
f:
	return 0
p:
	p = 0
	goto g
q:
	z = 9207317
	A = y
F:
	al = e + int32(uint32(A)>>3)&28
	bo = *(*int32)(unsafe.Add(a, uint32(al)))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(al))) = int32(int64(bo) | int64(am<<(uint(A)%32)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if an != 0 {
		z = z + am
		A = an
		goto F
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ao == 0 {
		E = l
		goto i
	}
	B = l
	C = ao
G:
	bp = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(C)>>3)&28)))
	if int32(uint32(bp)>>(uint(C)%32))&1 == 0 {
		E = B
		goto i
	}
	D = B + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ap != 0 {
		B = D
		C = ap
		goto G
	}
	E = D
i:
	p = E - l
	goto g
s:
	G = ak
	goto t
u:
	q = G
	S = 0
	aD = ak
	goto y
w:
	o = n + b + 95
	br = 9207316
	bs = m.G0
	h = bs - 32
	x = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(h))) = x
	H = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if H == 0 {
		goto H
	}
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if bt != 0 {
		goto I
	}
	P = 0
J:
	ay = P + 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(o+P))))
	if bw == H {
		P = ay
		goto J
	}
	i = ay - 1
j:
	bx = base.B2i32(f+base.B2i32(g == 0) < i)
	if f+base.B2i32(g == 0) < i {
		goto K
	}
	az = g
L:
	if f+base.B2i32(g == 0) < i {
		goto M
	}
	aA = f
N:
	Q = aA
	R = az
	goto x
H:
	i = 0
	goto j
I:
	I = 9207317
	J = H
O:
	at = h + int32(uint32(J)>>3)&28
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	au = 1
	*(*int32)(unsafe.Add(a, uint32(at))) = int32(int64(bu) | int64(au<<(uint(J)%32)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if av != 0 {
		I = I + au
		J = av
		goto O
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aw == 0 {
		O = o
		goto k
	}
	K = o
	L = aw
P:
	bv = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(L)>>3)&28)))
	if int32(uint32(bv)>>(uint(L)%32))&1 == 0 {
		O = K
		goto k
	}
	N = K + 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ax != 0 {
		K = N
		L = ax
		goto P
	}
	O = N
k:
	i = O - o
	goto j
K:
	az = n - 1
	goto L
M:
	aA = i
	goto N
z:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	Z = j
	t = bA
	u = l2
	goto h
A:
	d = U
	k = aG
	goto b
B:
	d = V
	k = aI
	goto b
C:
	d = W
	k = aL
	goto b
}
