//go:build !arm64 && !amd64

package p80

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p79"
	"math"
	"unsafe"
)

func Fn2920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, q, bd, b, A, r, be, B, C, j, W, D, X, E, Y, F int32
	var Z, aa, ab, G, bf, ac, H, ad, ae, s, bg, h, c, af, ag, bh int32
	var ah, bi, bj, bk, k, bl, bm, bn, bo, bp, e, bq, br, bs, bt, bu int32
	var bv, bw, t, bx, by, ai, bz, aj, bA, d, bB, bC, ak, bD, al, am int32
	var an, I, ao, bE, ap, bF, aq, ar, u, bG, bH, as, bI, bJ, bK, at int32
	var au, av, l, bL, aw, bM, bN, bO, ax, ay, bP, bQ, v, az, aA, J int32
	var aB, aC, K, aD, aE, aF, aG, aH, bR, bS, n, aI, bT, bU, f, bV int32
	var bW, bX, aJ, bY, bZ, L, aK, b0, aL, N, aM, w, x, b1, O, b2 int32
	var P, Q, R, aN, aO, aP, S, aQ, T, aR, U, aS, o, aT, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, aU, aV, cg, aW, aX int32
	var p, aY, ch, aZ, ci, cj, ck, cl, a0, a1, y, z, a2, a3, cm, cn int32
	var co, cp, a4, cq, cr, a5, cs, a6, ct, cu, cv, a7, a8, cw, a9, cx int32
	var cy, cz, cA, cB, cC, ba, cD, cE, V, cF, cG, bb, cH, i int32
	var g, cI, cJ, cK int64
	_ = cA
	bc = m.G0
	q = bc - 16
	m.G0 = q
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bd == 7 {
		goto x
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if cm == 0 {
		goto m
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if cn != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 9
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if co&64 != 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l2)))
	a4 = cp - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = a4
	if a4 != 0 {
		goto n
	}
	Fn9438(m, l2)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
n:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if cr == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	cs = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = cs - 1
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6
	if a6 != 0 {
		goto o
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn11795(m, ct)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
o:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if cv == 0 {
		goto p
	}
	a7 = -1
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cw - 1
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9
	if a9 != 0 {
		i = a7
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11795(m, cx)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	i = a7
c:
	m.G0 = q + 16
	return i
q:
	V = 0
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cF&64 != 0 {
		i = V
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bb = cG - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb
	if bb != 0 {
		i = V
		goto c
	}
	Fn9438(m, l2)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	i = V
	goto c
x:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(l2)+16)))
	if 57 < A {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if A <= 47 {
		goto y
	}
z:
	B = l2 + 16
	C = q + 12
	j = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = base.B2i32(W == 45)
	X = B + D
	E = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(E == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		h = j
		goto d
	}
	Y = r - D
	if 10 < Y {
		h = j
		goto d
	}
	if base.B2i32(Y == 10)&base.B2i32(51 <= E) != 0 {
		h = j
		goto d
	}
	F = E - 48
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	if W == 45 {
		goto A
	}
	Z = 1
B:
	if r != Z {
		goto C
	}
	s = F
D:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bg == 45 {
		goto E
	}
	if s < 0 {
		h = j
		goto d
	}
F:
	h = 1
d:
	if h == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(q)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if af&4 != 0 {
		goto G
	}
	if af&8 != 0 {
		goto H
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+(bF|c)<<2)))
	if aq != -1 {
		goto I
	}
J:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(bI) < uint32(bE) {
		goto e
	}
	bJ = Fn11287(m, b, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == -1 {
		v = -1
		goto g
	}
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	av = at * 24
	l = au + av
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = (bL | c) << 2
	bM = *(*int32)(unsafe.Add(a, uint32(au+aw)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bN+aw))) = av
	bO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bO <= c {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	bP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bP + 1
	cI = *(*int64)(unsafe.Add(a, uint32(l3)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = bQ
	*(*int64)(unsafe.Add(a, uint32(l))) = cI
	v = l
g:
	f = v
b:
	a2 = f
M:
	a3 = -1
	if a2 == a3 {
		i = a3
		goto c
	}
	goto q
f:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bV == 0 {
		goto N
	}
O:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aJ&12 != 0 {
		goto P
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(L+(aK|b0)<<2)))
	if aL == -1 {
		goto h
	}
	N = aL + L
	aM = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aM == l2 {
		o = N
		goto r
	}
	w = N
	x = aM
Q:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if b1 != aK {
		goto i
	}
	if x == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if O != b2 {
		goto i
	}
	P = 0
	if O == P {
		T = P
		goto s
	}
	Q = x + 16
	R = l2 + 16
	aN = O
R:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aO == aP {
		goto S
	}
	T = aO - aP
s:
	if T == 0 {
		o = w
		goto r
	}
i:
	aR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aR == -1 {
		goto h
	}
	U = aR + L
	aS = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if aS != l2 {
		w = U
		x = aS
		goto Q
	}
	o = U
r:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aT != 0 {
		goto T
	}
U:
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	a0 = b5
	a1 = b4
	y = o
V:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a1
	z = y
j:
	a2 = z
	goto M
y:
	if A != 45 {
		goto f
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if uint32((be-58)&255) < 246 {
		goto f
	}
	goto z
A:
	Z = 2
	goto B
C:
	aa = D ^ -1 + r
	ab = F
	G = X + 1
W:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ac = (bf - 48) & 255
	if 9 < uint32(ac) {
		h = j
		goto d
	}
	H = ab*10 + ac
	*(*int32)(unsafe.Add(a, uint32(C))) = H
	ad = 1
	ae = aa - ad
	if ae != 0 {
		aa = ae
		ab = H
		G = G + ad
		goto W
	}
	s = H
	goto D
E:
	if s-1 < 0 {
		h = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = 0 - s
	goto F
t:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aI != 0 {
		goto X
	}
Y:
	cK = *(*int64)(unsafe.Add(a, uint32(l3)))
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(n))) = cK
	f = n
	goto b
k:
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = c << 4
	J = az + aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aB) < uint32(c) {
		goto Z
	}
aa:
	aG = 1
	aH = c + aG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aH
	bR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bR + aG
	cJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(J))) = cJ
	f = J
	goto b
G:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(c) < uint32(ag) {
		goto ab
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) < uint32(k) {
		goto k
	}
	if uint32(k) <= uint32(int32(uint32(c)>>1)) {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(bl) <= uint32(int32(uint32(k)>>1)) {
		goto u
	}
	bm = Fn11259(m, b, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != -1 {
		goto k
	}
	v = -1
	goto g
ab:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ah = bh + c<<4
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if bi != 0 {
		n = ah
		goto t
	}
	bj = Fn11266(m, b, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != -1 {
		goto e
	}
	v = -1
	goto g
a:
	return 0
u:
	if uint32(k) <= uint32(ag) {
		goto ac
	}
ad:
	bo = Fn11266(m, b, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	f = -1
	goto b
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k << 1
	goto ad
H:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) < uint32(e) {
		goto ae
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bz&128 != 0 {
		goto af
	}
	if e == 8 {
		goto ag
	}
	ak = Fn9497(m, e<<5)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if ak != 0 {
		al = ak
		goto v
	}
	f = -1
	goto b
ae:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bq&128 != 0 {
		goto ah
	}
	if e == 8 {
		goto ai
	}
	bv = Fn9497(m, e<<4|8)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	t = bv
w:
	if t == 0 {
		f = -1
		goto b
	}
	bx = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = t - by<<2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(ai-8))) = -1
	goto k
ah:
	br = Fn9436(m, e<<4|8)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	t = br
	goto w
ai:
	bt = Fn9497(m, 136)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	t = bt
	goto w
v:
	am = 0
	an = am - e<<1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16
	I = e << 3
	ao = al + I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	if I == am {
		goto e
	}
	base.MemoryFill(m, ao+an<<2, int32(255), I)
	goto e
af:
	aj = Fn9436(m, e<<5)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if aj != 0 {
		al = aj
		goto v
	}
	f = -1
	goto b
ag:
	d = Fn9497(m, 256)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if d == 0 {
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -16
	bC = 16
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(bC)
	g = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d - -64
	goto e
I:
	ar = aq
aj:
	u = ar + ap
	bG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if c == bG {
		goto ak
	}
al:
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if as != -1 {
		ar = as
		goto aj
	}
	goto J
ak:
	bH = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if bH == 0 {
		n = u
		goto t
	}
	goto al
K:
	ax = c + 1
	if ax < c {
		goto am
	}
	ay = ax
an:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	goto L
am:
	ay = 2147483647
	goto an
Z:
	aC = aB << 4
	K = az + aC + 8
	aD = aA - aC
ao:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	aE = 16
	aF = aD - aE
	if aF != 0 {
		K = K + aE
		aD = aF
		goto ao
	}
	goto aa
X:
	m.T0[aI].(func(*base.Module, int32))(m, n)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto Y
N:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bX = Fn11766(m, l2+16, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bX
	goto O
l:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if cd&64 == 0 {
		goto ap
	}
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU + aV
	cg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cg + aV
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = aU * 24
	p = aW + aX
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aY
	ch = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = aW + (aY|ch)<<2
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aX
	cj = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cl
	a0 = ck
	a1 = cj
	y = p
	goto V
h:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(b9) < uint32(ca) {
		goto l
	}
	cb = Fn11287(m, b, 1)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb == -1 {
		z = -1
		goto j
	}
	goto l
ar:
	b7 = Fn11266(m, b, 1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == -1 {
		z = -1
		goto j
	}
	goto h
P:
	if aJ&8 == 0 {
		goto ar
	}
	bY = Fn11265(m, b, 1)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY != -1 {
		goto l
	}
	z = -1
	goto j
S:
	S = 1
	aQ = aN - S
	if aQ != 0 {
		Q = Q + S
		R = R + S
		aN = aQ
		goto R
	}
	T = P
	goto s
T:
	m.T0[aT].(func(*base.Module, int32))(m, o)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto U
ap:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ce + 1
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cf & -17
	goto aq
p:
	i = -1
	goto c
m:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cA = Fn11554(m, cz, l2, l3, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	if cC != 0 {
		goto as
	}
at:
	cE = *(*int32)(unsafe.Add(a, _consts[0]))
	if cE == 0 {
		goto q
	}
	goto p
as:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	cD = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = cD - 1
	goto at
}
func Fn3399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, aR, b, l, T, U, z, A, B, V, q, aS, W, aT, X, r int32
	var aU, Y, Z, aa, aV, ab, ac, aW, ad, C, D, E, ae, s, aX, af int32
	var aY, ag, t, aZ, ah, ai, aj, a0, ak, al, a1, g, am, an, ao, ap int32
	var a2, a3, a4, F, a5, a6, a7, aq, a8, a9, G, ba, bb, ar, u, H int32
	var I, as, v, bc, at, bd, w, au, be, av, aw, ax, bf, h, ay, bg int32
	var az, aA, aB, bh, bi, bj, J, bk, bl, bm, aC, bn, bo, K, bp, bq int32
	var e, n, br, bs, bt, bu, bv, bw, aD, bx, by, bz, aE, bA, bB, d int32
	var bC, bD, bE, bF, aF, L, N, O, aG, x, bG, aH, bH, aI, P, aJ int32
	var aK, aL, aM, Q, o, R, aN, y, bI, aO, bJ, aP, S, f, bK, p int32
	var bL, bM, bN, c, bO int32
	var i, j, k int64
	aQ = m.G0
	m.G0 = aQ - 32
	aR = m.G0
	if aR < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 != l2 {
		goto h
	}
	aK = l1
	aL = l1
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = aK - l1
	if uint32(aM) < uint32(Q+o) {
		goto j
	}
	aP = l1
	S = Q
k:
	if o != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = aL
a:
	bO = m.G0
	m.G0 = bO + 32
	return c
g:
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
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bK
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l - 4096
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = bN | 1
	c = l - 4095
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
h:
	b = 4096
s:
	l = l1 + b
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l-4096))))
	switch T - 9 {
	case 0, 1, 3, 4, 23:
		goto t
	default:
	case 38:
		goto u
	case 53:
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[1])))
	if bF != 255 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = b - 4096
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(aF) < uint32(L+N) {
		goto x
	}
	aI = l1
	P = N
y:
	if L != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + P - 4096
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2543
	c = l - 4096
	goto a
B:
	aK = l2
	aL = l2
	goto i
w:
	aJ = b + 1
	if l1+aJ-4096 != l2 {
		b = aJ
		goto s
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = b - 4096
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(u+H) <= uint32(ar) {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = ar - I
	v = Fn3530(m, I, as+b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto o
	}
	at = v + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + as + b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	w = at
	au = bd
E:
	if u != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + w - 4096
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ax = Fn3535(m, be, av+aw+2, w-aw-av+b-4098)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if ax == 0 {
		goto H
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ay
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ay != bg {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	az = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aB = az + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aB
	if aA == 0 {
		e = h
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bh&16 == 0 {
		goto I
	}
	J = h
J:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+44)))
	if bk&1 != 0 {
		goto K
	}
	aC = J
L:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, l0, aC, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	if K != 0 {
		e = K
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bq != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ap = an + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ap
	if ao == 0 {
		f = g
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a2&16 == 0 {
		goto N
	}
	F = g
O:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+44)))
	if a5&1 != 0 {
		goto P
	}
	aq = F
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l0, aq, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	if G != 0 {
		f = G
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bb == 0 {
		goto r
	}
	c = l2
	goto a
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = b - 4096
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(ad) < uint32(C+D) {
		goto R
	}
	ag = l1
	t = D
S:
	if C != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + t - 4096
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aj = Fn3535(m, aZ, ah+ai+2, t-ai-ah+b-4098)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aj == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = al
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if al != a1 {
		goto c
	}
	g = ak
	am = 2548
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = b - 4096
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(U) < uint32(z+A) {
		goto W
	}
	X = l1
	r = A
X:
	if z != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + r - 4096
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = Fn3535(m, aU, Y+Z+2, r-Z-Y+b-4098)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aa == 0 {
		goto aa
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = ac
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != aW {
		goto c
	}
	g = ab
	am = 2547
	goto f
W:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	V = U - B
	q = Fn3530(m, B, V+b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto q
	}
	W = q + (A - B)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + V + b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = aT
	r = W
	goto X
b:
	return 0
Y:
	base.MemoryCopy(m, r, X, z)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
R:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = ad - E
	s = Fn3530(m, E, ae+b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto p
	}
	af = s + (D - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + ae + b
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ag = aY
	t = af
	goto S
T:
	base.MemoryCopy(m, t, ag, C)
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
N:
	Fn3365(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = a4
	goto O
P:
	Fn3366(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = a7
	goto Q
D:
	w = H
	au = l1
	goto E
F:
	base.MemoryCopy(m, w, au, u)
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1 + u
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bt | 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bv&16 == 0 {
		goto ab
	}
ac:
	Fn3366(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bz
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto ae
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bE
	c = l - 4095
	goto a
I:
	Fn3365(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = bj
	goto J
K:
	Fn3366(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aC = bm
	goto L
M:
	c = l2
	goto a
ab:
	Fn3365(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+44)))
	if bx&1 == 0 {
		aE = aD
		goto ad
	}
	goto ac
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bD == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto a
	}
	c = l2
	goto a
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = aF - O
	x = Fn3530(m, O, aG+b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto C
	}
	aH = x + (N - O)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aG + b
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = bH
	P = aH
	goto y
z:
	base.MemoryCopy(m, P, aI, L)
	goto A
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aN = o + aM - R + 4096
	y = Fn3530(m, R, aN)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aN
	aO = y + (Q - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aO
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aP = bJ
	S = aO
	goto k
l:
	base.MemoryCopy(m, S, aP, o)
	goto m
}
func Fn3404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, aR, b, l, T, U, z, A, B, V, p, aS, W, aT, X, q int32
	var aU, Y, Z, aa, aV, ab, ac, aW, ad, C, D, E, ae, r, aX, af int32
	var aY, ag, s, aZ, ah, ai, aj, a0, ak, al, a1, g, am, an, ao, ap int32
	var a2, a3, a4, F, a5, a6, a7, aq, a8, a9, G, ba, bb, ar, t, H int32
	var I, as, u, bc, at, bd, v, au, be, av, aw, ax, bf, h, ay, bg int32
	var az, aA, aB, bh, bi, bj, J, bk, bl, bm, aC, bn, bo, K, bp, bq int32
	var e, n, br, bs, bt, bu, bv, bw, aD, bx, by, bz, aE, bA, bB, d int32
	var bC, bD, bE, bF, aF, L, N, O, aG, w, bG, aH, bH, aI, P, aJ int32
	var aK, aL, aM, Q, o, R, aN, x, bI, aO, bJ, aP, S, f, bK, y int32
	var bL, bM, c, bN int32
	var i, j, k int64
	aQ = m.G0
	m.G0 = aQ - 32
	aR = m.G0
	if aR < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 != l2 {
		goto h
	}
	aK = l1
	aL = l1
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = aK - l1
	if uint32(aM) < uint32(Q+o) {
		goto j
	}
	aP = l1
	S = Q
k:
	if o != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = aL
a:
	bN = m.G0
	m.G0 = bN + 32
	return c
g:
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
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bK
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l - 4096
	bM = *(*int32)(unsafe.Add(a, uint32(y)+44))
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = bM | 1
	c = l - 4095
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
h:
	b = 4096
s:
	l = l1 + b
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l-4096))))
	switch T - 9 {
	case 0, 1, 3, 4, 23:
		goto t
	default:
	case 38:
		goto u
	case 53:
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[1])))
	if bF != 255 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = b - 4096
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(aF) < uint32(L+N) {
		goto x
	}
	aI = l1
	P = N
y:
	if L != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + P - 4096
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2549
	c = l - 4096
	goto a
B:
	aK = l2
	aL = l2
	goto i
w:
	aJ = b + 1
	if l1+aJ-4096 != l2 {
		b = aJ
		goto s
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	t = b - 4096
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(t+H) <= uint32(ar) {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = ar - I
	u = Fn3530(m, I, as+b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = u
	if u == 0 {
		goto o
	}
	at = u + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = u + as + b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	v = at
	au = bd
E:
	if t != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + v - 4096
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ax = Fn3535(m, be, av+aw+2, v-aw-av+b-4098)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if ax == 0 {
		goto H
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ay
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ay != bg {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	az = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aB = az + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aB
	if aA == 0 {
		e = h
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bh&16 == 0 {
		goto I
	}
	J = h
J:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+44)))
	if bk&1 != 0 {
		goto K
	}
	aC = J
L:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, l0, aC, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	if K != 0 {
		e = K
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bq != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ap = an + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ap
	if ao == 0 {
		f = g
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a2&16 == 0 {
		goto N
	}
	F = g
O:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+44)))
	if a5&1 != 0 {
		goto P
	}
	aq = F
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l0, aq, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	if G != 0 {
		f = G
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bb == 0 {
		goto r
	}
	c = l2
	goto a
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = b - 4096
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(ad) < uint32(C+D) {
		goto R
	}
	ag = l1
	s = D
S:
	if C != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + s - 4096
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aj = Fn3535(m, aZ, ah+ai+2, s-ai-ah+b-4098)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aj == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = al
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if al != a1 {
		goto c
	}
	g = ak
	am = 2548
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = b - 4096
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(U) < uint32(z+A) {
		goto W
	}
	X = l1
	q = A
X:
	if z != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + q - 4096
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = Fn3535(m, aU, Y+Z+2, q-Z-Y+b-4098)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aa == 0 {
		goto aa
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = ac
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != aW {
		goto c
	}
	g = ab
	am = 2547
	goto f
W:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	V = U - B
	p = Fn3530(m, B, V+b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = p
	if p == 0 {
		goto q
	}
	W = p + (A - B)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = p + V + b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = aT
	q = W
	goto X
b:
	return 0
Y:
	base.MemoryCopy(m, q, X, z)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
R:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = ad - E
	r = Fn3530(m, E, ae+b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	if r == 0 {
		goto p
	}
	af = r + (D - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = r + ae + b
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ag = aY
	s = af
	goto S
T:
	base.MemoryCopy(m, s, ag, C)
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
N:
	Fn3365(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = a4
	goto O
P:
	Fn3366(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = a7
	goto Q
D:
	v = H
	au = l1
	goto E
F:
	base.MemoryCopy(m, v, au, t)
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1 + t
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bt | 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bv&16 == 0 {
		goto ab
	}
ac:
	Fn3366(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bz
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto ae
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bE
	c = l - 4095
	goto a
I:
	Fn3365(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = bj
	goto J
K:
	Fn3366(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aC = bm
	goto L
M:
	c = l2
	goto a
ab:
	Fn3365(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+44)))
	if bx&1 == 0 {
		aE = aD
		goto ad
	}
	goto ac
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bD == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto a
	}
	c = l2
	goto a
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = aF - O
	w = Fn3530(m, O, aG+b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	if w == 0 {
		goto C
	}
	aH = w + (N - O)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w + aG + b
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = bH
	P = aH
	goto y
z:
	base.MemoryCopy(m, P, aI, L)
	goto A
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aN = o + aM - R + 4096
	x = Fn3530(m, R, aN)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aN
	aO = x + (Q - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aO
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aP = bJ
	S = aO
	goto k
l:
	base.MemoryCopy(m, S, aP, o)
	goto m
}
func Fn3410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, aR, b, l, T, U, z, A, B, V, q, aS, W, aT, X, r int32
	var aU, Y, Z, aa, aV, ab, ac, aW, ad, C, D, E, ae, s, aX, af int32
	var aY, ag, t, aZ, ah, ai, aj, a0, ak, al, a1, g, am, an, ao, ap int32
	var a2, a3, a4, F, a5, a6, a7, aq, a8, a9, G, ba, bb, ar, u, H int32
	var I, as, v, bc, at, bd, w, au, be, av, aw, ax, bf, h, ay, bg int32
	var az, aA, aB, bh, bi, bj, J, bk, bl, bm, aC, bn, bo, K, bp, bq int32
	var e, n, br, bs, bt, bu, bv, bw, aD, bx, by, bz, aE, bA, bB, d int32
	var bC, bD, bE, bF, aF, L, N, O, aG, x, bG, aH, bH, aI, P, aJ int32
	var aK, aL, aM, Q, o, R, aN, y, bI, aO, bJ, aP, S, f, bK, p int32
	var bL, bM, bN, c, bO int32
	var i, j, k int64
	aQ = m.G0
	m.G0 = aQ - 32
	aR = m.G0
	if aR < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 != l2 {
		goto h
	}
	aK = l1
	aL = l1
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = aK - l1
	if uint32(aM) < uint32(Q+o) {
		goto j
	}
	aP = l1
	S = Q
k:
	if o != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = aL
a:
	bO = m.G0
	m.G0 = bO + 32
	return c
g:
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
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bK
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l - 4096
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = bN | 1
	c = l - 4095
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
h:
	b = 4096
s:
	l = l1 + b
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l-4096))))
	switch T - 9 {
	case 0, 1, 3, 4, 23:
		goto t
	default:
	case 38:
		goto u
	case 53:
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[1])))
	if bF != 255 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = b - 4096
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(aF) < uint32(L+N) {
		goto x
	}
	aI = l1
	P = N
y:
	if L != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + P - 4096
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2554
	c = l - 4096
	goto a
B:
	aK = l2
	aL = l2
	goto i
w:
	aJ = b + 1
	if l1+aJ-4096 != l2 {
		b = aJ
		goto s
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = b - 4096
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(u+H) <= uint32(ar) {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = ar - I
	v = Fn3530(m, I, as+b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto o
	}
	at = v + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + as + b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	w = at
	au = bd
E:
	if u != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + w - 4096
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ax = Fn3535(m, be, av+aw+2, w-aw-av+b-4098)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if ax == 0 {
		goto H
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ay
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ay != bg {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	az = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aB = az + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aB
	if aA == 0 {
		e = h
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bh&16 == 0 {
		goto I
	}
	J = h
J:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+44)))
	if bk&1 != 0 {
		goto K
	}
	aC = J
L:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, l0, aC, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	if K != 0 {
		e = K
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bq != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ap = an + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ap
	if ao == 0 {
		f = g
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a2&16 == 0 {
		goto N
	}
	F = g
O:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+44)))
	if a5&1 != 0 {
		goto P
	}
	aq = F
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l0, aq, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	if G != 0 {
		f = G
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bb == 0 {
		goto r
	}
	c = l2
	goto a
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = b - 4096
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(ad) < uint32(C+D) {
		goto R
	}
	ag = l1
	t = D
S:
	if C != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + t - 4096
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aj = Fn3535(m, aZ, ah+ai+2, t-ai-ah+b-4098)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aj == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = al
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if al != a1 {
		goto c
	}
	g = ak
	am = 2548
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = b - 4096
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(U) < uint32(z+A) {
		goto W
	}
	X = l1
	r = A
X:
	if z != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + r - 4096
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = Fn3535(m, aU, Y+Z+2, r-Z-Y+b-4098)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aa == 0 {
		goto aa
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = ac
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != aW {
		goto c
	}
	g = ab
	am = 2547
	goto f
W:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	V = U - B
	q = Fn3530(m, B, V+b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto q
	}
	W = q + (A - B)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + V + b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = aT
	r = W
	goto X
b:
	return 0
Y:
	base.MemoryCopy(m, r, X, z)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
R:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = ad - E
	s = Fn3530(m, E, ae+b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto p
	}
	af = s + (D - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + ae + b
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ag = aY
	t = af
	goto S
T:
	base.MemoryCopy(m, t, ag, C)
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
N:
	Fn3365(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = a4
	goto O
P:
	Fn3366(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = a7
	goto Q
D:
	w = H
	au = l1
	goto E
F:
	base.MemoryCopy(m, w, au, u)
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1 + u
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bt | 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bv&16 == 0 {
		goto ab
	}
ac:
	Fn3366(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bz
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto ae
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bE
	c = l - 4095
	goto a
I:
	Fn3365(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = bj
	goto J
K:
	Fn3366(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aC = bm
	goto L
M:
	c = l2
	goto a
ab:
	Fn3365(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+44)))
	if bx&1 == 0 {
		aE = aD
		goto ad
	}
	goto ac
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bD == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto a
	}
	c = l2
	goto a
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = aF - O
	x = Fn3530(m, O, aG+b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto C
	}
	aH = x + (N - O)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aG + b
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = bH
	P = aH
	goto y
z:
	base.MemoryCopy(m, P, aI, L)
	goto A
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aN = o + aM - R + 4096
	y = Fn3530(m, R, aN)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aN
	aO = y + (Q - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aO
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aP = bJ
	S = aO
	goto k
l:
	base.MemoryCopy(m, S, aP, o)
	goto m
}
func Fn3418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aQ, aR, b, l, T, U, z, A, B, V, q, aS, W, aT, X, r int32
	var aU, Y, Z, aa, aV, ab, ac, aW, ad, C, D, E, ae, s, aX, af int32
	var aY, ag, t, aZ, ah, ai, aj, a0, ak, al, a1, g, am, an, ao, ap int32
	var a2, a3, a4, F, a5, a6, a7, aq, a8, a9, G, ba, bb, ar, u, H int32
	var I, as, v, bc, at, bd, w, au, be, av, aw, ax, bf, h, ay, bg int32
	var az, aA, aB, bh, bi, bj, J, bk, bl, bm, aC, bn, bo, K, bp, bq int32
	var e, n, br, bs, bt, bu, bv, bw, aD, bx, by, bz, aE, bA, bB, d int32
	var bC, bD, bE, bF, aF, L, N, O, aG, x, bG, aH, bH, aI, P, aJ int32
	var aK, aL, aM, Q, o, R, aN, y, bI, aO, bJ, aP, S, f, bK, p int32
	var bL, bM, bN, c, bO int32
	var i, j, k int64
	aQ = m.G0
	m.G0 = aQ - 32
	aR = m.G0
	if aR < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l1
	if l1 != l2 {
		goto h
	}
	aK = l1
	aL = l1
i:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = aK - l1
	if uint32(aM) < uint32(Q+o) {
		goto j
	}
	aP = l1
	S = Q
k:
	if o != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o + S
	c = aL
a:
	bO = m.G0
	m.G0 = bO + 32
	return c
g:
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
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bK
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = bL
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l - 4096
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(p))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = bN | 1
	c = l - 4095
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
h:
	b = 4096
s:
	l = l1 + b
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l-4096))))
	switch T - 9 {
	case 0, 1, 3, 4, 23:
		goto t
	default:
	case 38:
		goto u
	case 53:
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T<<2)+uint32(_consts[1])))
	if bF != 255 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	L = b - 4096
	N = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(aF) < uint32(L+N) {
		goto x
	}
	aI = l1
	P = N
y:
	if L != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + P - 4096
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2562
	c = l - 4096
	goto a
B:
	aK = l2
	aL = l2
	goto i
w:
	aJ = b + 1
	if l1+aJ-4096 != l2 {
		b = aJ
		goto s
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
v:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = b - 4096
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(u+H) <= uint32(ar) {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = ar - I
	v = Fn3530(m, I, as+b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = v
	if v == 0 {
		goto o
	}
	at = v + (H - I)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = v + as + b
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	w = at
	au = bd
E:
	if u != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + w - 4096
	be = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ax = Fn3535(m, be, av+aw+2, w-aw-av+b-4098)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if ax == 0 {
		goto H
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ay
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ay != bg {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	az = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aB = az + aA
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aB
	if aA == 0 {
		e = h
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bh&16 == 0 {
		goto I
	}
	J = h
J:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J)+44)))
	if bk&1 != 0 {
		goto K
	}
	aC = J
L:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, l0, aC, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
	if K != 0 {
		e = K
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bq != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	c = l2
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ap = an + ao
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ap
	if ao == 0 {
		f = g
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if a2&16 == 0 {
		goto N
	}
	F = g
O:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+44)))
	if a5&1 != 0 {
		goto P
	}
	aq = F
Q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, l0, aq, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	if G != 0 {
		f = G
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bb == 0 {
		goto r
	}
	c = l2
	goto a
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = b - 4096
	D = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(ad) < uint32(C+D) {
		goto R
	}
	ag = l1
	t = D
S:
	if C != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + t - 4096
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aj = Fn3535(m, aZ, ah+ai+2, t-ai-ah+b-4098)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aj == 0 {
		goto V
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	*(*int32)(unsafe.Add(a, uint32(ak)+40)) = al
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if al != a1 {
		goto c
	}
	g = ak
	am = 2548
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	z = b - 4096
	A = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(U) < uint32(z+A) {
		goto W
	}
	X = l1
	r = A
X:
	if z != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b + r - 4096
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = Fn3535(m, aU, Y+Z+2, r-Z-Y+b-4098)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aa == 0 {
		goto aa
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	*(*int32)(unsafe.Add(a, uint32(ab)+40)) = ac
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != aW {
		goto c
	}
	g = ab
	am = 2547
	goto f
W:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	V = U - B
	q = Fn3530(m, B, V+b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = q
	if q == 0 {
		goto q
	}
	W = q + (A - B)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = q + V + b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = aT
	r = W
	goto X
b:
	return 0
Y:
	base.MemoryCopy(m, r, X, z)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
R:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ae = ad - E
	s = Fn3530(m, E, ae+b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if s == 0 {
		goto p
	}
	af = s + (D - E)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = s + ae + b
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ag = aY
	t = af
	goto S
T:
	base.MemoryCopy(m, t, ag, C)
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
N:
	Fn3365(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	F = a4
	goto O
P:
	Fn3366(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = a7
	goto Q
D:
	w = H
	au = l1
	goto E
F:
	base.MemoryCopy(m, w, au, u)
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	c = l2
	goto a
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(e))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1 + u
	br = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = bt | 1
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bu
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bv&16 == 0 {
		goto ab
	}
ac:
	Fn3366(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = bz
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, l0, aE, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto ae
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bE
	c = l - 4095
	goto a
I:
	Fn3365(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	J = bj
	goto J
K:
	Fn3366(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aC = bm
	goto L
M:
	c = l2
	goto a
ab:
	Fn3365(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+44)))
	if bx&1 == 0 {
		aE = aD
		goto ad
	}
	goto ac
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if bD == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto a
	}
	c = l2
	goto a
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = aF - O
	x = Fn3530(m, O, aG+b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
	if x == 0 {
		goto C
	}
	aH = x + (N - O)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + aG + b
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aI = bH
	P = aH
	goto y
z:
	base.MemoryCopy(m, P, aI, L)
	goto A
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aN = o + aM - R + 4096
	y = Fn3530(m, R, aN)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y
	if y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = y + aN
	aO = y + (Q - R)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aO
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aP = bJ
	S = aO
	goto k
l:
	base.MemoryCopy(m, S, aP, o)
	goto m
}
func Fn3913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, B, aA, aB, aC, aD, aE, aF, Q, bY, bZ, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, o, C, e, g, f, c, b, b0, aR, aS int32
	var b1, aT, h, i, aU, b2, b3, H, I, aV, aW, aX, aY, aZ, a0, R int32
	var b4, b5, a1, a2, S, T, a3, U, a4, V, W, X, b6, a5, Y, Z int32
	var a6, aa, a7, ab, ac, ad, b7, a8, ae, af, a9, ag, ba, ah, ai, aj int32
	var b8, D, E, F, p, q, d, bb, b9, bc, ca, bd, cb, be, cc, bf int32
	var cd, bg, ce, bh, cf, bi, cg, r, s, ch, x, t, j, bj, bk, bl int32
	var ak, al, am, an, bm, bn, bo, bp, bq, br, ao, ci, cj, bs, bt, J int32
	var bu, ck, cl, cm, K, L, bv, bw, bx, by, bz, bA, ap, cn, co, bB int32
	var bC, aq, ar, N, bD, as, O, at, bE, bF, bG, bH, bI, bJ, au, cp int32
	var cq, bK, bL, G, bM, bN, bO, cr, cs, ct, av, P, y, aw, bP, bQ int32
	var bR, bS, bT, bU, ax, cu, cv, bV, bW, z, bX, ay, az, cw, cx, cy int32
	var cz, u, k, l, n, v, w int32
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(A-B) < uint32(l1) {
		goto o
	}
	if l1 == 0 {
		v = B
		w = A
		goto d
	}
	aI = B
	aJ = A
p:
	aK = l3 + 42
	aL = l3 + 36
	aM = l3 + 30
	aN = l3 + 24
	aO = l3 + 18
	aP = l3 + 12
	aQ = l3 + 6
	o = l0
	C = l1
	e = aI
	g = aJ
q:
	f = o + 4
	c = C - 1
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(b) <= 1114111 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3932(m, b, l5, l2)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(K-L) {
		u = f
		k = c
		l = L
		n = K
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bw = 1
	bx = K - bv - 16
	by = int32(uint32(bx) >> (uint(bw) % 32))
	if uint32(c) < uint32(by) {
		goto s
	}
	bz = c
t:
	bA = bz + bx
	ap = Fn9502(m, bv, bw, bA, 17)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto c
	}
	if ap == 0 {
		v = L
		w = K
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ap
	bB = 16
	bC = ap + bB
	u = f
	k = c
	l = bC + (L - co) - bB
	n = bC + bA
e:
	if k != 0 {
		o = u
		C = k
		e = l
		g = n
		goto q
	}
	v = l
	w = n
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	return
o:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aB = 1
	aC = A - aA - 16
	aD = int32(uint32(aC) >> (uint(aB) % 32))
	if uint32(l1) < uint32(aD) {
		goto u
	}
	aE = l1
v:
	aF = aE + aC
	Q = Fn9502(m, aA, aB, aF, 17)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto c
	}
	if Q == 0 {
		v = B
		w = A
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = Q
	aG = 16
	aH = Q + aG
	aI = aH + (B - bZ) - aG
	aJ = aH + aF
	goto p
u:
	aE = aD
	goto v
c:
	return
i:
	aw = P + 4
	if uint32(g-e) < uint32(aw) {
		goto w
	}
	z = e
	bX = g
x:
	ay = 63
	az = 128
	cw = y&ay | az
	*(*uint8)(unsafe.Add(a, uint32(z)+3)) = uint8(cw)
	cx = int32(uint32(y)>>6)&ay | az
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(cx)
	cy = int32(uint32(y)>>12)&ay | az
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(cy)
	cz = int32(uint32(y)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(cz)
	u = av
	k = P
	l = z + 4
	n = bX
	goto e
k:
	at = as + 3
	if uint32(g-e) < uint32(at) {
		goto y
	}
	G = e
	bM = g
z:
	bN = 63
	bO = 128
	cr = O&bN | bO
	*(*uint8)(unsafe.Add(a, uint32(G)+2)) = uint8(cr)
	cs = int32(uint32(O)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(cs)
	ct = int32(uint32(O)>>6)&bN | bO
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(ct)
	u = bD
	k = as
	l = G + 3
	n = bM
	goto e
l:
	if 65535 < uint32(N) {
		av = aq
		P = ar
		y = N
		goto i
	}
	bD = aq
	as = ar
	O = N
	goto k
r:
	if b != 35 {
		goto A
	}
	aS = 35
	if c == 0 {
		goto B
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b1 != 8419 {
		ak = f
		al = c
		am = aS
		goto m
	}
	p = o + 8
	q = C - 2
	d = 9660
g:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	if bb <= d {
		goto C
	}
D:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if bc <= d {
		goto E
	}
F:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if bd <= d {
		goto G
	}
H:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if be <= d {
		goto I
	}
J:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if bf <= d {
		goto K
	}
L:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if bg <= d {
		goto M
	}
N:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if bh <= d {
		goto O
	}
P:
	if l4 == 7 {
		x = p
		t = q
		j = b
		goto h
	}
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if d < bi {
		x = p
		t = q
		j = b
		goto h
	}
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+44)))
	if uint32(cg) < uint32(d) {
		x = p
		t = q
		j = b
		goto h
	}
	r = bi
	s = aK
f:
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	x = p
	t = q
	j = ch + (d - r)
h:
	if 127 < uint32(j) {
		goto Q
	}
	bj = x
	bk = t
	bl = j
R:
	ak = bj
	al = bk
	am = bl
m:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(am)
	u = ak
	k = al
	l = e + 1
	n = g
	goto e
Q:
	if 2047 < uint32(j) {
		aq = x
		ar = t
		N = j
		goto l
	}
	an = t + 2
	if uint32(g-e) < uint32(an) {
		goto S
	}
	J = e
	bu = g
T:
	ck = j&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(ck)
	cl = int32(uint32(j)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(cl)
	u = x
	k = t
	l = J + 2
	n = bu
	goto e
n:
	aT = b - 127464
	if uint32(aT) <= 18 {
		goto U
	}
	switch b - 169 {
	case 0:
		p = f
		q = c
		d = 10204
		goto g
	default:
	case 5:
		goto V
	}
	if uint32(b-8194) <= 4759 {
		goto W
	}
	if uint32(b-126980) <= 1724 {
		goto X
	}
	if 1565 < uint32(b-1042477) {
		x = f
		t = c
		j = b
		goto h
	}
	a8 = b - 983040
	ae = 13
	af = 0
Y:
	a9 = ae + af
	ag = int32(uint32(a9) >> 1)
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9&-2)+uint32(_consts[2]))))
	if a8 < ba {
		goto Z
	}
	if uint32(a8) <= uint32(ba) {
		aj = ag
		goto aa
	}
	ah = ae
	ai = ag + 1
ab:
	if ai <= ah {
		ae = ah
		af = ai
		goto Y
	}
	aj = -1
aa:
	if aj < 0 {
		av = f
		P = c
		y = b
		goto i
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aj<<1)+uint32(_consts[3]))))
	D = f
	E = c
	F = b8
j:
	if F != 0 {
		p = D
		q = E
		d = F
		goto g
	}
	aq = D
	ar = E
	N = b
	goto l
A:
	if c == 0 {
		goto n
	}
	if 10 <= uint32(b-48) {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b0 != 8419 {
		bj = f
		bk = c
		bl = b
		goto R
	}
	if b == 48 {
		goto ac
	}
	aR = b + 10101
ad:
	p = o + 8
	q = C - 2
	d = aR
	goto g
ac:
	aR = 10288
	goto ad
B:
	ak = f
	al = 0
	am = aS
	goto m
V:
	p = f
	q = c
	d = 10205
	goto g
U:
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 19 < uint32(h-127463) {
		goto a
	}
	switch aT {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto ah
	case 4:
		goto ai
	default:
	case 6:
		goto aj
	case 7:
		goto ak
	case 8:
		goto al
	case 15:
		goto am
	case 18:
		goto an
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3932(m, b, l5, l2)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) <= uint32(H-I) {
		u = f
		k = c
		l = I
		n = H
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aW = 1
	aX = H - aV - 16
	aY = int32(uint32(aX) >> (uint(aW) % 32))
	if uint32(c) < uint32(aY) {
		goto ao
	}
	aZ = c
ap:
	a0 = aZ + aX
	R = Fn9502(m, aV, aW, a0, 17)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto c
	}
	if R == 0 {
		v = I
		w = H
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = R
	a1 = 16
	a2 = R + a1
	u = f
	k = c
	l = a2 + (I - b5) - a1
	n = a2 + a0
	goto e
b:
	aU = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(i<<(uint(aU)%32))+uint32(_consts[4])))
	D = o + 8
	E = C - aU
	F = b2
	goto j
an:
	if h != 127480 {
		goto a
	}
	i = 9
	goto b
am:
	if h != 127482 {
		goto a
	}
	i = 8
	goto b
al:
	if h != 127479 {
		goto a
	}
	i = 7
	goto b
ak:
	if h != 127477 {
		goto a
	}
	i = 6
	goto b
aj:
	if h != 127481 {
		goto a
	}
	i = 5
	goto b
ai:
	if h != 127463 {
		goto a
	}
	i = 4
	goto b
ah:
	if h != 127479 {
		goto a
	}
	i = 3
	goto b
ag:
	if h != 127480 {
		goto a
	}
	i = 2
	goto b
af:
	if h != 127466 {
		goto a
	}
	i = 1
	goto b
ae:
	if h != 127475 {
		goto a
	}
	i = 0
	goto b
ao:
	aZ = aY
	goto ap
W:
	S = 111
	T = 0
aq:
	a3 = S + T
	U = int32(uint32(a3) >> 1)
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3&-2)+uint32(_consts[5]))))
	if b < a4 {
		goto ar
	}
	if uint32(b) <= uint32(a4) {
		X = U
		goto as
	}
	V = S
	W = U + 1
at:
	if W <= V {
		S = V
		T = W
		goto aq
	}
	X = -1
as:
	if X < 0 {
		bD = f
		as = c
		O = b
		goto k
	}
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[6]))))
	D = f
	E = c
	F = b6
	goto j
ar:
	V = U - 1
	W = T
	goto at
X:
	a5 = b - 65536
	Y = 507
	Z = 0
au:
	a6 = Y + Z
	aa = int32(uint32(a6) >> 1)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(a6&-2)+uint32(_consts[7]))))
	if a5 < a7 {
		goto av
	}
	if uint32(a5) <= uint32(a7) {
		ad = aa
		goto aw
	}
	ab = Y
	ac = aa + 1
ax:
	if ac <= ab {
		Y = ab
		Z = ac
		goto au
	}
	ad = -1
aw:
	if ad < 0 {
		av = f
		P = c
		y = b
		goto i
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[8]))))
	D = f
	E = c
	F = b7
	goto j
av:
	ab = aa - 1
	ac = Z
	goto ax
Z:
	ah = ag - 1
	ai = af
	goto ab
C:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+2)))
	if uint32(d) <= uint32(b9) {
		r = bb
		s = l3
		goto f
	}
	goto D
E:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+8)))
	if uint32(d) <= uint32(ca) {
		r = bc
		s = aQ
		goto f
	}
	goto F
G:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+14)))
	if uint32(d) <= uint32(cb) {
		r = bd
		s = aP
		goto f
	}
	goto H
I:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+20)))
	if uint32(d) <= uint32(cc) {
		r = be
		s = aO
		goto f
	}
	goto J
K:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+26)))
	if uint32(d) <= uint32(cd) {
		r = bf
		s = aN
		goto f
	}
	goto L
M:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+32)))
	if uint32(d) <= uint32(ce) {
		r = bg
		s = aM
		goto f
	}
	goto N
O:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+38)))
	if uint32(d) <= uint32(cf) {
		r = bh
		s = aL
		goto f
	}
	goto P
S:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bn = 1
	bo = g - bm - 16
	bp = int32(uint32(bo) >> (uint(bn) % 32))
	if uint32(an) < uint32(bp) {
		goto ay
	}
	bq = an
az:
	br = bq + bo
	ao = Fn9502(m, bm, bn, br, 17)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto c
	}
	if ao == 0 {
		v = e
		w = g
		goto d
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ao
	bs = 16
	bt = ao + bs
	J = bt + (e - cj) - bs
	bu = bt + br
	goto T
ay:
	bq = bp
	goto az
s:
	bz = by
	goto t
y:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bF = 1
	bG = g - bE - 16
	bH = int32(uint32(bG) >> (uint(bF) % 32))
	if uint32(at) < uint32(bH) {
		goto aA
	}
	bI = at
aB:
	bJ = bI + bG
	au = Fn9502(m, bE, bF, bJ, 17)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto c
	}
	if au == 0 {
		v = e
		w = g
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = au
	bK = 16
	bL = au + bK
	G = bL + (e - cq) - bK
	bM = bL + bJ
	goto z
aA:
	bI = bH
	goto aB
w:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bQ = 1
	bR = g - bP - 16
	bS = int32(uint32(bR) >> (uint(bQ) % 32))
	if uint32(aw) < uint32(bS) {
		goto aC
	}
	bT = aw
aD:
	bU = bT + bR
	ax = Fn9502(m, bP, bQ, bU, 17)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto c
	}
	if ax == 0 {
		v = e
		w = g
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = ax
	bV = 16
	bW = ax + bV
	z = bW + (e - cv) - bV
	bX = bW + bU
	goto x
aC:
	bT = bS
	goto aD
}
func Fn4868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, bb, b, ae, bc, bd, be, af, bf, bg, l, v, ag, ah, bh, bi int32
	var ai, bj, bk, w, aj, ak, N, al, am, bl, bm, O, bn, bo, bp, an int32
	var P, d, c, bq, f, br, ao, bs, g, bt, Q, bu, R, bv, bw, bx int32
	var ap, by, aq, bz, ar, bA, as, bB, at, bC, au, bD, av, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, p, q, r, S, aw, T, ax int32
	var D, ay, U, az, E, aA, V, aB, F, aC, j, i, k, x, bQ, G int32
	var H, W, X, aD, Y, aE, aF, Z, y, z, A, s, t, u, I, J int32
	var aG, aH, aa, aI, aJ, aK, B, K, bR, bS, aL, aM, bT, bU, bV, aN int32
	var bW, bX, bY, aO, bZ, b0, aP, ab, aQ, L, b1, b2, b3, b4, h, aR int32
	var n, o, b5, b6, b7, b8, b9, ca, cb, aS, aT, aU, cc, cd, ce, aV int32
	var cf, cg, ch, ci, cj, ck, cl, aW, aX, cm, cn, co, aY, cp, cq, cr int32
	var aZ, cs, C, ct, cu, cv, a0, cw, cx, a1, cy, cz, cA, a2, cB, cC int32
	var cD, cE, cF, cG, cH, cI, a3, cJ, cK, cL, a4, cM, cN, a5, cO, a6 int32
	var cP, cQ, a7, a8, cR, cS, cT, cU, cV, cW, ac, a9, cX, cY, cZ, c0 int32
	var ba, e int32
	_, _, _, _, _, _, _, _, _ = bj, bn, bW, cf, cp, cB, cM, cP, cZ
	ad = 0
	bb = m.G0
	b = bb - 1136
	m.G0 = b
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	if ae&16 != 0 {
		e = ad
		goto a
	}
	if ae&4 != 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bf = *(*int32)(unsafe.Add(a, uint32(af)+12))
	Fn4887(m, be, af+16, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	base.MemoryFill(m, b+624, int32(0), int32(512))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if 101 <= uint32(v) {
		goto m
	}
	if v == 0 {
		goto f
	}
	base.MemoryCopy(m, b+624, l+16, v)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = 808464432
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 7
	c = 48
	bq = P&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+730)) = uint8(bq)
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = f&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+758)) = uint8(br)
	ao = 30
	bs = int32(uint32(f)>>(uint(ao)%32)) | c
	*(*uint8)(unsafe.Add(a, uint32(b)+748)) = uint8(bs)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bt = g&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+770)) = uint8(bt)
	Q = 3
	bu = int32(uint32(P)>>(uint(Q)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+729)) = uint8(bu)
	R = 6
	bv = int32(uint32(P)>>(uint(R)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+728)) = uint8(bv)
	bw = int32(uint32(f)>>(uint(Q)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+757)) = uint8(bw)
	bx = int32(uint32(f)>>(uint(R)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+756)) = uint8(bx)
	ap = 9
	by = int32(uint32(f)>>(uint(ap)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+755)) = uint8(by)
	aq = 12
	bz = int32(uint32(f)>>(uint(aq)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+754)) = uint8(bz)
	ar = 15
	bA = int32(uint32(f)>>(uint(ar)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+753)) = uint8(bA)
	as = 18
	bB = int32(uint32(f)>>(uint(as)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+752)) = uint8(bB)
	at = 21
	bC = int32(uint32(f)>>(uint(at)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+751)) = uint8(bC)
	au = 24
	bD = int32(uint32(f)>>(uint(au)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+750)) = uint8(bD)
	av = 27
	bE = int32(uint32(f)>>(uint(av)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+749)) = uint8(bE)
	bF = int32(uint32(g)>>(uint(R)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+768)) = uint8(bF)
	bG = int32(uint32(g)>>(uint(Q)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+769)) = uint8(bG)
	bH = int32(uint32(g)>>(uint(ap)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+767)) = uint8(bH)
	bI = int32(uint32(g)>>(uint(aq)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+766)) = uint8(bI)
	bJ = int32(uint32(g)>>(uint(ar)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+765)) = uint8(bJ)
	bK = int32(uint32(g)>>(uint(as)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+764)) = uint8(bK)
	bL = int32(uint32(g)>>(uint(at)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+763)) = uint8(bL)
	bM = int32(uint32(g)>>(uint(au)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+762)) = uint8(bM)
	bN = int32(uint32(g)>>(uint(av)%32))&d | c
	*(*uint8)(unsafe.Add(a, uint32(b)+761)) = uint8(bN)
	bO = int32(uint32(g)>>(uint(ao)%32)) | c
	*(*uint8)(unsafe.Add(a, uint32(b)+760)) = uint8(bO)
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	*(*uint8)(unsafe.Add(a, uint32(b)+780)) = uint8(bP)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if p == 0 {
		goto i
	}
	q = b + 781
	r = p + 16
	S = 99
	if (q^r)&3 != 0 {
		goto n
	}
	if r&3 == 0 {
		goto o
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aw)
	if aw == 0 {
		goto p
	}
	T = b + 782
	ax = 98
	D = p + 17
	if D&3 == 0 {
		j = T
		i = D
		k = ax
		x = 1
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ay)
	if ay == 0 {
		s = T
		t = D
		u = ax
		goto c
	}
	U = b + 783
	az = 97
	E = p + 18
	if E&3 == 0 {
		j = U
		i = E
		k = az
		x = 1
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aA)
	if aA == 0 {
		s = U
		t = E
		u = az
		goto c
	}
	V = b + 784
	aB = 96
	F = p + 19
	if F&3 == 0 {
		j = V
		i = F
		k = aB
		x = 1
		goto d
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aC)
	if aC == 0 {
		s = V
		t = F
		u = aB
		goto c
	}
	j = b + 785
	i = p + 20
	k = 95
	x = 1
d:
	if x == 0 {
		B = j
		K = i
		goto g
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bQ == 0 {
		y = j
		z = i
		A = k
		goto h
	}
	if uint32(k) < 4 {
		y = j
		z = i
		A = k
		goto h
	}
	G = j
	H = i
	W = k
q:
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	aD = -2139062144
	if (16843008-X|X)&aD != aD {
		s = G
		t = H
		u = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X
	Y = 4
	aE = G + Y
	aF = H + Y
	Z = W - Y
	if 3 < uint32(Z) {
		G = aE
		H = aF
		W = Z
		goto q
	}
	y = aE
	z = aF
	A = Z
h:
	if A == 0 {
		B = y
		K = z
		goto g
	}
	s = y
	t = z
	u = A
c:
	I = s
	J = t
	aG = u
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aH)
	if aH == 0 {
		B = I
		K = J
		goto g
	}
	aa = 1
	aI = I + aa
	aJ = J + aa
	aK = aG - aa
	if aK != 0 {
		I = aI
		J = aJ
		aG = aK
		goto r
	}
	B = aI
	K = aJ
g:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bR)
	bS = Fn27955(m, K)
	a = m.M
	if uint32(bS+(B-q)) < 100 {
		goto i
	}
	aL = 2
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aM == 0 {
		e = aL
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aN = 16
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bV + aN
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU + aN
	bW = Fn11843(m, aM, 4096, 8494416, b+96)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto b
	}
	e = aL
a:
	m.G0 = b + 1136
	return e
l:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if bc != 0 {
		e = ad
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	e = base.B2i32(bd == 0)
	goto a
b:
	return 0
m:
	if 257 <= uint32(v) {
		goto s
	}
	w = v
t:
	aj = w + l
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj-85))))
	if ak == 0 {
		goto u
	}
	if ak != 47 {
		goto v
	}
	N = w - 101
	if N < 156 {
		goto w
	}
u:
	al = 2
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if am == 0 {
		e = al
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	O = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm + O
	bn = Fn11843(m, am, 4096, 8494767, b+O)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	e = al
	goto a
s:
	ag = 2
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ah == 0 {
		e = ag
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ai = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + ai
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + ai
	bj = Fn11843(m, ah, 4096, 8494767, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	e = ag
	goto a
w:
	if N != 0 {
		goto x
	}
y:
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	an = bp - w + 100
	if an == 0 {
		goto f
	}
	base.MemoryCopy(m, b+624, aj-84, an)
	goto f
v:
	w = w + 1
	goto t
x:
	base.MemoryCopy(m, b+969, l+16, N)
	goto y
i:
	bY = 12336
	*(*uint16)(unsafe.Add(a, uint32(b)+887)) = uint16(bY)
	*(*int64)(unsafe.Add(a, uint32(b)+772)) = 2314885530818453536
	aO = 0
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	*(*uint8)(unsafe.Add(a, uint32(b)+885)) = uint8(bZ)
	b0 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+881)) = b0
	aP = b + 772
	ab = aO
	aQ = aO
z:
	L = b + 624 + ab
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(L+1))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(L+2))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(L+3))))
	h = aQ + b1 + b2 + b3 + b4
	aR = ab + 4
	if aR != 512 {
		ab = aR
		aQ = h
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	n = 7
	o = 48
	b5 = h&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+778)) = uint8(b5)
	b6 = int32(uint32(h)>>3)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+777)) = uint8(b6)
	b7 = int32(uint32(h)>>6)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+776)) = uint8(b7)
	b8 = int32(uint32(h)>>9)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+775)) = uint8(b8)
	b9 = int32(uint32(h)>>12)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+774)) = uint8(b9)
	ca = int32(uint32(h)>>15)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+773)) = uint8(ca)
	cb = int32(uint32(h)>>18)&n | o
	*(*uint8)(unsafe.Add(a, uint32(b)+772)) = uint8(cb)
	if 2097152 <= uint32(h) {
		goto A
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = Fn9240(m, cj, b+624, 512)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	if ck != 512 {
		goto B
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cr)+104))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cs != 0 {
		goto C
	}
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if a8 == 0 {
		goto E
	}
	switch a7 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
E:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	cW = cV & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(cW)
	if a7 != 2 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cX = *(*int32)(unsafe.Add(a, uint32(a9)+180))
	if ac == cX {
		goto e
	}
	cY = *(*int32)(unsafe.Add(a, uint32(a9)+184))
	if ac == cY {
		goto e
	}
	if a8 == 0 {
		goto H
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aZ
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ba
	e = ba
	goto a
n:
	y = q
	z = r
	A = S
	goto h
o:
	j = q
	i = r
	k = S
	x = 1
	goto d
p:
	s = q
	t = r
	u = S
	goto c
A:
	aS = 926365495
	*(*int32)(unsafe.Add(a, uint32(aP)+3)) = aS
	*(*int32)(unsafe.Add(a, uint32(aP))) = aS
	aT = 2
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aU == 0 {
		e = aT
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aV = 16
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce + aV
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cd + aV
	cf = Fn11843(m, aU, 4096, 8494852, b+80)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto b
	}
	e = aT
	goto a
B:
	aW = 2
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aX == 0 {
		e = aW
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co + aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cn + aY
	cp = Fn11843(m, aX, 4096, 8684046, b - -64)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto b
	}
	e = aW
	goto a
C:
	C = 2
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cu = Fn4882(m, l0, ct, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto b
	}
	if cu == -1 {
		e = C
		goto a
	}
	a0 = 0
	cw = Fn4873(m, l0, a0, a0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	if cw == -1 {
		goto I
	}
	cD = Fn4871(m, l0, 0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)))
	cH = Fn9253(m, cD, cF, cG, 0)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	if cH != 0 {
		goto J
	}
	a5 = b + 112
	base.MemoryFill(m, a5, int32(0), int32(512))
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cP = Fn9240(m, cO, a5, (a6+511)&-512-a6)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto b
	}
	goto D
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a1 == 0 {
		e = C
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a2 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cA + a2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cz + a2
	cB = Fn11843(m, a1, 4096, 8925021, b+32)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	e = C
	goto a
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if a3 == 0 {
		e = C
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a4 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL + a4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK + a4
	cM = Fn11843(m, a3, 4096, 8684127, b+48)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	e = C
	goto a
k:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	cU = cT & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(cU)
	goto e
G:
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(cS)
	goto k
F:
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+8)) = uint8(cR)
	goto k
H:
	cZ = Fn9230(m, ac, 3)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto b
	}
	goto j
	goto j
}
func Fn6044(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, bK, b, bL, aw, bM, B, ax, bN, ay, bO, bP, bQ, j, q, bR int32
	var az, T, bS, bT, bU, bV, s, t, bW, bX, bY, aA, bZ, aB, b0, aC int32
	var aD, C, b1, b2, aE, U, k, u, V, aF, b3, b4, b5, aG, b6, aH int32
	var b7, aI, aJ, D, b8, b9, aK, W, r, ca, cb, cc, cd, ce, cf, v int32
	var cg, ch, aL, ci, d, w, cj, ck, cl, cm, aM, cn, aN, co, aO, cp int32
	var aP, cq, h, cr, x, cs, ct, aQ, cu, e, c, cv, cw, cx, cy, aR int32
	var n, cz, aS, aT, aU, X, Y, aV, cA, aW, cB, aX, Z, aY, aa, cC int32
	var aZ, cD, a0, a1, cE, cF, ab, ac, cG, a2, ad, a3, E, F, cH, a4 int32
	var cI, cJ, a5, ae, a6, af, G, cK, y, a7, cL, a8, cM, cN, cO, cP int32
	var a9, cQ, ba, cR, bb, cS, bc, cT, cU, bd, cV, be, cW, bf, z, cX int32
	var bg, bh, cY, bi, cZ, o, bj, c0, c1, ag, ah, c2, bk, ai, bl, H int32
	var I, c3, bm, c4, c5, bn, aj, bo, ak, J, c6, c7, c8, c9, da, db int32
	var bp, bq, dc, br, bs, dd, de, df, bt, f, dg, dh, g, p, l, di int32
	var dj, al, am, K, bu, an, L, N, ao, dk, ap, aq, ar, bv, bw, bx int32
	var as, by, at, bz, dl, dm, dn, bA, do, dp, dq, dr, bB, bC, au, O int32
	var ds, P, dt, du, bD, dv, dw, dx, A, dy, av, dz, dA, dB, dC, dD int32
	var bE, Q, dE, dF, R, dG, dH, dI, S, dJ, dK, bF, dL, dM, dN, bG int32
	var bH, bI, bJ, dO int32
	_, _, _, _, _, _, _, _, _ = bU, cb, cl, cE, cO, c0, c9, dm, dq
	i = 0
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bL != 2 {
		goto K
	}
	B = l0 - -64
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ax != 6 {
		goto L
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bQ
m:
	j = l0 + 48
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch bR - 6 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	db = *(*int32)(unsafe.Add(a, _consts[11]))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bp == 10 {
		goto P
	}
	br = j
	bs = bp
Q:
	switch bs&255 - 2 {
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
	case 5:
		goto W
	case 6:
		goto X
	case 7:
		goto Y
	case 8, 9, 13, 15:
		goto Z
	case 10:
		goto aa
	case 11:
		goto ab
	case 12:
		goto ac
	case 14:
		goto ad
	case 16:
		goto ae
	case 17:
		goto af
	default:
		bt = 8710061
	}
ag:
	f = bt
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn9536(m, db, 1, 8679143, b)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
n:
	Fn9525(m, bI, bJ, 0, bH, bG)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto b
K:
	aw = 2
	Fn9524(m, aw, aw)
	a = m.M
	bM = m.ExcPending
	if bM == 0 {
		bG = 0
		bH = i
		bI = 1
		bJ = i
		goto n
	}
a:
	return
L:
	if ax == 4 {
		goto ah
	}
	ay = 2
	bO = Fn9555(m, B, b+76, b+72, ay)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto m
	}
	bG = B
	bH = 28
	bI = 9
	bJ = ay
	goto n
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	goto m
d:
	di = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = di + int32(uint32(dj)>>14)&1
	am = *(*int32)(unsafe.Add(a, uint32(g)+28))
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K != 0 {
		goto ai
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bA < 0 {
		goto aj
	}
	if uint32(bA) < uint32(al) {
		goto o
	}
	dp = *(*int32)(unsafe.Add(a, _consts[11]))
	dq = Fn9980(m, dp, 8881574, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
p:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if dI&4 != 0 {
		goto ak
	}
q:
	if l == 0 {
		goto b
	}
	Fn11796(m, j)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto b
al:
	dh = *(*int32)(unsafe.Add(a, uint32(T)+12))
	g = T
	p = dh
	l = i
	goto d
O:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	cX = *(*int32)(unsafe.Add(a, _consts[12]))
	if z == cX {
		goto am
	}
	bi = z + 44
	cZ = *(*int32)(unsafe.Add(a, _consts[13]))
	o = *(*int32)(unsafe.Add(a, uint32(cZ)+100))
	bj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bj == 0 {
		goto an
	}
	ag = bj
ao:
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(ah+(c2|ag)<<2)))
	if bk == -1 {
		goto ap
	}
	ai = bk + ah
	bl = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if bl == o {
		ak = ai
		goto r
	}
	H = ai
	I = bl
aq:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if c3 != ag {
		goto g
	}
	if I == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bm != c4 {
		goto g
	}
	c5 = Fn27942(m, I+16, o+16, bm)
	a = m.M
	if c5 == 0 {
		ak = H
		goto r
	}
g:
	bn = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if bn == -1 {
		goto ar
	}
	aj = bn + ah
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if bo != o {
		H = aj
		I = bo
		goto aq
	}
	ak = aj
r:
	J = ak
s:
	if J != 0 {
		goto as
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8841448
	c8 = *(*int32)(unsafe.Add(a, _consts[11]))
	c9 = Fn10001(m, c8, 0, 8440433, b - -64)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
N:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = 0
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bW&4 != 0 {
		goto at
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+(b0|t)<<2)))
	if aC == -1 {
		U = t
		goto h
	}
	aD = aC
au:
	C = aD + aB
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if b1 != t {
		goto t
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if b2 != 0 {
		goto t
	}
	k = C
u:
	if k != 0 {
		goto av
	}
aw:
	ca = *(*int32)(unsafe.Add(a, _consts[11]))
	cb = Fn9980(m, ca, 9238305, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto b
M:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	T = Fn10107(m, az)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if T != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	bT = *(*int32)(unsafe.Add(a, _consts[11]))
	bU = Fn10001(m, bT, 0, 8440527, b+16)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
ax:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch cd - 6 {
	case 0:
		goto ay
	default:
	case 2:
		goto az
	}
	aL = Fn11641(m, k)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aL == 0 {
		goto b
	}
	d = aL
v:
	w = Fn10037(m, d)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if w == 0 {
		goto aA
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aO&64 != 0 {
		h = w
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = cp - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		h = w
		goto e
	}
	if aO&128 != 0 {
		goto aB
	}
	Fn9438(m, d)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	h = w
e:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if cr == 6 {
		goto aC
	}
	aQ = Fn11641(m, r)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
	e = aQ
w:
	c = Fn11703(m, e, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if cw != 8 {
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, _consts[12]))
	if h != cx {
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, _consts[13]))
	aR = *(*int32)(unsafe.Add(a, uint32(cy)+100))
	n = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != cz {
		goto f
	}
	aS = 16
	aT = c + aS
	aU = aR + aS
	if aT == aU {
		goto aD
	}
	if n == 0 {
		goto x
	}
	X = aT
	Y = aU
	aV = n
aE:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[14]))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+uint32(_consts[14]))))
	if aW == aX {
		goto aF
	}
	aa = aW - aX
y:
	if aa != 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	aZ = Fn9816(m, cC)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if aZ != 0 {
		y = aZ
		goto aG
	}
f:
	a0 = h + 44
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 == 0 {
		goto aH
	}
	ab = a1
aI:
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac+(cG|ab)<<2)))
	if a2 == -1 {
		goto aJ
	}
	ad = a2 + ac
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if a3 == c {
		af = ad
		goto z
	}
	E = ad
	F = a3
aK:
	cH = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if cH != ab {
		goto i
	}
	if F == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a4 != cI {
		goto i
	}
	cJ = Fn27942(m, F+16, c+16, a4)
	a = m.M
	if cJ == 0 {
		af = E
		goto z
	}
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if a5 == -1 {
		goto aL
	}
	ae = a5 + ac
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if a6 != c {
		E = ae
		F = a6
		goto aK
	}
	af = ae
z:
	G = af
A:
	if G == 0 {
		goto aM
	}
	cK = *(*int32)(unsafe.Add(a, uint32(G)))
	y = cK
aG:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a7&64 != 0 {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto j
	}
	if a7&128 == 0 {
		goto aN
	}
	Fn27978(m, e)
	a = m.M
j:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bd&64 != 0 {
		g = y
		p = h
		l = i
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	be = cV - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		g = y
		p = h
		l = i
		goto d
	}
	if bd&128 != 0 {
		goto aO
	}
	Fn9438(m, c)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	g = y
	p = h
	l = i
	goto d
h:
	k = U
	goto u
at:
	bX = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if uint32(t) < uint32(bX) {
		goto aP
	}
aQ:
	k = 0
	goto u
aP:
	bY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aA = bY + 0
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if bZ != 0 {
		U = aA
		goto h
	}
	goto aQ
aR:
	U = t
	goto h
t:
	aE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aE != -1 {
		aD = aE
		goto au
	}
	goto aR
av:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	V = 1
	aF = 0
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if b3&4 != 0 {
		goto aS
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(aH+(b7|V)<<2)))
	if aI == -1 {
		W = aF
		goto k
	}
	aJ = aI
aT:
	D = aJ + aH
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if b8 != V {
		goto B
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if b9 != 0 {
		goto B
	}
	r = D
C:
	if r != 0 {
		goto ax
	}
	goto aw
k:
	r = W
	goto C
aS:
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if uint32(V) < uint32(b4) {
		goto aU
	}
aV:
	r = 0
	goto C
aU:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	aG = b5 + 16
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+8)))
	if b6 != 0 {
		W = aG
		goto k
	}
	goto aV
aW:
	W = aF
	goto k
B:
	aK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aK != -1 {
		aJ = aK
		goto aT
	}
	goto aW
ay:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if cg&64 != 0 {
		d = v
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ch + 1
	d = v
	goto v
az:
	ce = *(*int32)(unsafe.Add(a, uint32(k)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+16))
	h = cf
	goto e
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	ck = *(*int32)(unsafe.Add(a, _consts[11]))
	cl = Fn10001(m, ck, 0, 8440587, b+32)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aM&64 != 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = cn - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto b
	}
	if aM&128 != 0 {
		goto aX
	}
	Fn9438(m, d)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
aX:
	Fn27978(m, d)
	a = m.M
	goto b
aB:
	Fn27978(m, d)
	a = m.M
	h = w
	goto e
aC:
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if cs&64 != 0 {
		e = x
		goto w
	}
	ct = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ct + 1
	e = x
	goto w
aN:
	Fn9438(m, e)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto j
aM:
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	cN = *(*int32)(unsafe.Add(a, _consts[11]))
	cO = Fn10001(m, cN, 0, 8440494, b+48)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a9&64 != 0 {
		goto l
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	ba = cQ - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto l
	}
	if a9&128 != 0 {
		goto aY
	}
	Fn9438(m, e)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
l:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bb&64 != 0 {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = cS - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto b
	}
	if bb&128 != 0 {
		goto aZ
	}
	Fn9438(m, c)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto b
aD:
	aa = 0
	goto y
x:
	aa = base.B2i32(uint32(n) < uint32(n)) - base.B2i32(uint32(n) < uint32(n))
	goto y
aF:
	Z = 1
	aY = aV - Z
	if aY != 0 {
		X = X + Z
		Y = Y + Z
		aV = aY
		goto aE
	}
	goto x
aH:
	cE = Fn11765(m, c)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = cF
	goto aI
aJ:
	G = 0
	goto A
aL:
	G = 0
	goto A
aY:
	Fn27978(m, e)
	a = m.M
	goto l
aZ:
	Fn27978(m, c)
	a = m.M
	goto b
aO:
	Fn27978(m, c)
	a = m.M
	g = y
	p = h
	l = i
	goto d
am:
	bg = 1
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	cY = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = cY + bg
	g = bf + 48
	p = z
	l = bg
	goto d
an:
	c0 = Fn11765(m, o)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = c1
	goto ao
ap:
	J = 0
	goto s
ar:
	J = 0
	goto s
as:
	c6 = *(*int32)(unsafe.Add(a, uint32(J)))
	g = c6
	p = z
	l = i
	goto d
ae:
	bt = 8704188
	goto ag
S:
	f = 8779819
	goto c
R:
	f = 8799752
	goto c
Z:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	f = 8493834
	goto c
ad:
	f = 8894789
	goto c
ac:
	f = 8890053
	goto c
W:
	f = 8414624
	goto c
ab:
	f = 8837936
	goto c
aa:
	f = 8838188
	goto c
Y:
	f = 8868385
	goto c
V:
	f = 8757634
	goto c
U:
	f = 8493975
	goto c
T:
	f = 8459706
	goto c
X:
	dd = *(*int32)(unsafe.Add(a, uint32(br)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+16))
	df = *(*int32)(unsafe.Add(a, uint32(de)+4))
	f = df + 16
	goto c
P:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	br = bq + 8
	bs = dc
	goto Q
o:
	bB = q - 32
	bC = q - 16
	au = *(*int32)(unsafe.Add(a, uint32(bC)))
	if au != 0 {
		goto a0
	}
a1:
	A = Fn9458(m)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(A))) = av
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = am + av*20
	dz = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(q-12))) = p
	*(*int32)(unsafe.Add(a, uint32(q-8))) = 4
	*(*int32)(unsafe.Add(a, uint32(bC))) = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	*(*uint8)(unsafe.Add(a, uint32(A)+4)) = uint8(base.B2i32(uint32(av) < uint32(dz)))
	Fn11796(m, bB)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if l != 0 {
		goto a2
	}
	bE = 0
a3:
	*(*int32)(unsafe.Add(a, uint32(q-24))) = bE
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11796(m, Q+32)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(am+dF*20)))
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = R
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if dG&64 != 0 {
		goto a4
	}
	dH = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = dH + 1
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = 262
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	if al == 0 {
		goto D
	}
	bu = 0
	an = am
	L = bu
a5:
	N = *(*int32)(unsafe.Add(a, uint32(an)))
	if N == 0 {
		goto E
	}
	if N == K {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ao != dk {
		goto E
	}
	ap = 0
	if ao == ap {
		at = ap
		goto G
	}
	aq = K + 16
	ar = N + 16
	bv = ao
a6:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bw == bx {
		goto a7
	}
	at = bw - bx
G:
	if at == 0 {
		goto F
	}
E:
	bz = L - 1
	if bu-al != bz {
		an = an + 20
		L = bz
		goto a5
	}
D:
	dl = *(*int32)(unsafe.Add(a, _consts[11]))
	dm = Fn9980(m, dl, 8882176, 0)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto p
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0 - L
	if L != 1 {
		goto o
	}
	goto D
F:
	goto a8
a7:
	as = 1
	by = bv - as
	if by != 0 {
		aq = aq + as
		ar = ar + as
		bv = by
		goto a6
	}
	at = ap
	goto G
aj:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto p
a0:
	O = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if O == 0 {
		goto H
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(O)+6)))
	if ds&4 == 0 {
		goto H
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if dt&64 != 0 {
		goto I
	}
	du = *(*int32)(unsafe.Add(a, uint32(P)))
	bD = du - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		goto I
	}
	Fn9438(m, P)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
I:
	Fn11569(m, O)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
H:
	Fn9438(m, au)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto a1
a2:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(q-28))) = dD
	*(*int32)(unsafe.Add(a, uint32(bB))) = dC
	bE = dB
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(Q)+40)) = 6
	goto b
ak:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if dJ&64 != 0 {
		goto J
	}
	dK = *(*int32)(unsafe.Add(a, uint32(S)))
	bF = dK - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		goto J
	}
	Fn9438(m, S)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
J:
	Fn11569(m, g)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto q
	goto q
}
func Fn7841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, bx, h, P, aA, by, aa, bz, bA, aB, aC, bB, i, ab, aD, ac int32
	var bC, bD, aE, bE, bF, ad, bG, bH, aF, aG, bI, ae, Q, R, aH, aI int32
	var aJ, aK, aL, bJ, b, e, s, f, bK, bL, af, ag, bM, B, bN, aM int32
	var aN, S, aO, aP, ah, aQ, ai, o, v, C, aR, aS, aT, D, E, aU int32
	var bO, aj, J, bP, aV, aW, aX, K, bQ, aY, bR, ak, al, aZ, a0, a1 int32
	var L, a2, c, am, j, g, an, d, w, ao, ap, bS, bT, N, bU, bV int32
	var F, bW, bX, G, bY, bZ, a3, a4, b0, b1, a5, a6, b2, b3, a7, p int32
	var t, a8, aq, a9, b4, ar, ba, bb, as, H, at, O, bc, au, bd, be int32
	var T, U, bf, bg, b5, bh, av, q, aw, bi, bj, bk, bl, bm, bn, ax int32
	var bo, bp, bq, x, k, y, l, z, V, br, ay, bs, r, u, bt, b6 int32
	var b7, b8, I, b9, ca, A, cb, bu, cc, cd, az, bv, bw, W, X, Y int32
	var Z, ce int32
	n = 0
	bx = m.G0
	h = bx - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 75
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(P-5) <= 4294967291 {
		goto p
	}
	aa = l0 + 48
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bz == 6 {
		goto q
	}
	aB = 1
	aC = Fn9542(m, aa, aB)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if aC == 0 {
		bv = aa
		bw = aB
		goto i
	}
	i = aC
r:
	ab = 1
	aD = 9355080
	if P == ab {
		b = ab
		e = aD
		s = n
		goto c
	}
	ac = l0 - -64
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bC == 4 {
		goto s
	}
	aE = 2
	bE = Fn9548(m, ac, h+12, aE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto j
	}
	W = 9
	X = 0
	Y = ac
	Z = aE
f:
	Fn9525(m, W, Z, 0, X, Y)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
p:
	aA = 1
	Fn9524(m, aA, 4)
	a = m.M
	by = m.ExcPending
	if by == 0 {
		W = aA
		X = 0
		Y = n
		Z = n
		goto f
	}
a:
	return
i:
	W = 9
	X = 4
	Y = bv
	Z = bw
	goto f
q:
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	i = bA
	goto r
c:
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if f == 0 {
		goto t
	}
	if b == 0 {
		goto u
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.B2i32(s == af)|base.B2i32(ag != af) == af {
		goto v
	}
	if base.B2i32(b != 1)|s == 0 {
		goto w
	}
	if 0 < ag {
		goto x
	}
	aX = b + 1
	K = Fn9499(m, f, aX, 24)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(K))) = 94489280513
	aY = f * aX
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = bR
	al = K
	aZ = f
	a0 = aY
y:
	if ak <= 0 {
		goto z
	}
	a1 = 1
	L = i + 16
	a2 = 0
	c = a2
	am = ak
	j = al
	g = n
	an = aZ
	d = a2
	w = n
	ao = a0 + a1
A:
	if an == 0 {
		goto B
	}
	a7 = am
	p = j
	t = an
	a8 = ao
C:
	aq = c + L
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a9 != b4 {
		goto g
	}
	ar = c + b
	if uint32(a7) < uint32(ar) {
		goto g
	}
	if b == 0 {
		goto D
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ba == 0 {
		goto E
	}
	bb = 1
	as = aq + bb
	H = e
	at = b - bb
	O = ba
F:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if O != bc {
		T = H
		U = O
		goto h
	}
	if bc == 0 {
		T = H
		U = O
		goto h
	}
	if at == 0 {
		T = H
		U = O
		goto h
	}
	au = 1
	bd = H + au
	be = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if be != 0 {
		as = as + au
		H = bd
		at = at - au
		O = be
		goto F
	}
	T = bd
	U = 0
h:
	bf = T
	bg = U
G:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bh = bg - b5
H:
	if bh != 0 {
		goto g
	}
	av = c - d + b
	if av != 0 {
		goto I
	}
J:
	x = c + (b - a1)
	k = av + g
	y = t - 1
	l = ar
	z = ar
d:
	V = x + 1
	br = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if V < br {
		c = V
		am = br
		j = p
		g = k
		an = y
		d = l
		w = z
		ao = a8
		goto A
	}
	if V == l {
		r = p
		u = k
		goto k
	}
	ay = V - l
	if ay != 0 {
		goto K
	}
L:
	r = p
	u = ay + k
k:
	bt = r + 16
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(bt+u))) = uint8(b6)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if b7&64 != 0 {
		goto l
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b8 != 1 {
		goto l
	}
	I = Fn9502(m, r, 1, u, 24)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = u
	ca = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ca & -513
	az = I
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = az
	goto b
j:
	if uint32(P) < 3 {
		b = ab
		e = aD
		s = n
		goto c
	}
	ad = l0 + 80
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bG == 6 {
		goto M
	}
	aF = 3
	aG = Fn9542(m, ad, aF)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if aG == 0 {
		bv = ad
		bw = aF
		goto i
	}
	ae = aG
N:
	Q = ae + 16
	R = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if P != 4 {
		b = R
		e = Q
		s = n
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aH == 3 {
		goto O
	}
	aI = 2
	if aH == aI {
		b = R
		e = Q
		s = n
		goto c
	}
	aJ = 4
	aK = l0 + 96
	aL = Fn9545(m, aK, aJ)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aL == 2 {
		goto P
	}
	b = R
	e = Q
	s = base.B2i32(aL != 0)
	goto c
s:
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bD
	goto j
M:
	bH = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = bH
	goto N
O:
	b = R
	e = Q
	s = 1
	goto c
P:
	W = 9
	X = aI
	Y = aK
	Z = aJ
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	bK = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bK
	goto b
u:
	Fn9538(m, 3)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto b
v:
	Fn9533(m, 4, 9210782, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
w:
	B = Fn9499(m, f, 1, 24)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	aM = 16
	aN = i + aM
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	S = B + aM
	if f != 0 {
		goto Q
	}
R:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(f+S))) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aO < aP {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	goto b
Q:
	base.MemoryCopy(m, S, aN, f)
	goto R
S:
	ah = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = ah
	v = ah
	C = ah
U:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o+aN))))
	if ai == aR {
		goto V
	}
	aT = o - C
	if aR == 32 {
		goto W
	}
	if aT < aQ {
		D = v
		E = C
		goto e
	}
	if v == C {
		D = v
		E = C
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(v+S))) = uint8(ai)
	D = v
	E = v + 1
e:
	aU = o + 1
	if aU < aP {
		o = aU
		v = D
		C = E
		goto U
	}
	goto T
V:
	aS = o + 1
	D = aS
	E = aS
	goto e
W:
	if aT < aQ {
		D = o
		E = C
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(o+S))) = uint8(ai)
	D = o
	E = o + 1
	goto e
x:
	bO = base.I32_div_u_s(f, ag)
	aj = bO + 1
	J = Fn9499(m, aj, b, f&-8+24)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(J))) = 94489280513
	aV = b * aj
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aV + f
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ak = aW
	al = J
	aZ = aj
	a0 = aW + aV
	goto y
z:
	r = al
	u = n
	goto k
B:
	ap = 1
	bS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bT = base.I32_div_u_s(am-c+ap, bS)
	N = ao + (bT+ap)*b + ap
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bU&64 != 0 {
		goto n
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	if bV != 1 {
		goto n
	}
	F = Fn9502(m, j, 1, N, 24)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = N
	bX = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bX & -513
	a5 = F
X:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b3 = base.I32_div_u_s(a6-c, b2)
	a7 = a6
	p = a5
	t = b3 + 1
	a8 = N
	goto C
n:
	G = Fn9497(m, N&-8+24)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(G))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a3 = bZ + 1
	if a3 != 0 {
		goto Y
	}
Z:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if b0&64 == 0 {
		goto aa
	}
ab:
	a5 = G
	goto X
Y:
	a4 = 16
	base.MemoryCopy(m, G+a4, j+a4, a3)
	goto Z
aa:
	b1 = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b1 - 1
	goto ab
g:
	q = c - d
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if a9 == 32 {
		goto ac
	}
	if s&base.B2i32(aw <= q) == 0 {
		goto o
	}
	if d < w {
		goto o
	}
	bl = p + 16
	if q != 0 {
		goto ad
	}
ae:
	bm = q + g
	if b != 0 {
		goto af
	}
ag:
	x = c
	k = bm + b
	y = t - 1
	l = c
	z = c
	goto d
D:
	bh = 0
	goto H
E:
	bf = e
	bg = 0
	goto G
I:
	base.MemoryCopy(m, p+g+16, d+L, av)
	goto J
ac:
	if q < aw {
		goto ah
	}
	bi = p + 16
	if q != 0 {
		goto ai
	}
aj:
	bj = q + g
	if b != 0 {
		goto ak
	}
al:
	bk = 1
	x = c
	k = bj + b
	y = t - bk
	l = c + bk
	z = c
	goto d
ah:
	x = c
	k = g
	y = t
	l = d
	z = c
	goto d
ai:
	base.MemoryCopy(m, g+bi, d+L, q)
	goto aj
ak:
	base.MemoryCopy(m, bj+bi, e, b)
	goto al
o:
	if q < aw {
		x = c
		k = g
		y = t
		l = d
		z = w
		goto d
	}
	if w <= d {
		x = c
		k = g
		y = t
		l = d
		z = w
		goto d
	}
	bn = p + 16
	ax = w - d
	if ax != 0 {
		goto am
	}
an:
	bo = ax + g
	if b != 0 {
		goto ao
	}
ap:
	bp = 1
	bq = w + bp
	x = c
	k = bo + b
	y = t - bp
	l = bq
	z = bq
	goto d
ad:
	base.MemoryCopy(m, g+bl, d+L, q)
	goto ae
af:
	base.MemoryCopy(m, bm+bl, e, b)
	goto ag
am:
	base.MemoryCopy(m, g+bn, d+L, ax)
	goto an
ao:
	base.MemoryCopy(m, bo+bn, e, b)
	goto ap
K:
	bs = 16
	base.MemoryCopy(m, p+k+bs, l+i+bs, ay)
	goto L
l:
	A = Fn9497(m, u&-8+24)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	bu = u + 1
	if bu != 0 {
		goto aq
	}
ar:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if cc&64 != 0 {
		az = A
		goto m
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cd - 1
	az = A
	goto m
aq:
	base.MemoryCopy(m, A+16, bt, bu)
	goto ar
}
func Fn8608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var l, d, b, B, C, ak, al, am, D, an, ao, ap, t, n, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, E, aA, F, o, aB, p, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, q, u, aK, G, aL, aM, aN, aO, aP, aQ int32
	var v, w, aR, H, I, aS, aT, J, aU, K, aV, aW, aX, g, x, aY int32
	var aZ, L, a0, a1, a2, a3, a4, a5, a6, a7, N, a8, O, a9, P, Q int32
	var ba, bb, j, bc, bd, be, bf, R, S, bg, bh, T, bi, bj, bk, bl int32
	var bm, bn, U, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, V, by, bz int32
	var bA, bB, bC, bD, W, bE, bF, bG, X, bH, bI, bJ, Y, bK, bL, bM int32
	var Z, bN, bO, bP, bQ, bR, bS, bT, aa, c, ab, y, ac, e, ad, z int32
	var ae, bU, A, bV, af, bW, h, i, bX, bY, bZ, ag, b0, b1, ah, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, k, ai, r, cc, s, cd, aj int32
	var f int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	_, _, _, _, _, _ = as, aF, aP, bg, bw, b0
	l = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(l)
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ak = *(*int32)(unsafe.Add(a, uint32(C)+556))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.T0[al].(func(*base.Module, int32))(m, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	an = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	m.T0[ao].(func(*base.Module, int32))(m, D)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l0 + 692
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.T0[av].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1073741824
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+144))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, l0, 210, d+-12)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	v = l
	w = l
g:
	if t != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 9
	H = 8438660
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	I = H
u:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aS == 0 {
		goto v
	}
w:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aT == 0 {
		goto x
	}
y:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	if J != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9355702
	K = l7
B:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+252))
	cg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cg
	m.T0[aW].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, d+-12, l0, d+-24, l6, l5, d+-1, d+-2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+228))
	L = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, l0, K)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+232))
	a3 = m.T0[a2].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, d+-12, l2, l3, l4, L)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 1 {
		goto C
	}
	h = g
	i = base.B2i32(g == 0)
c:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+520))
	if bY == 0 {
		goto D
	}
E:
	if i == 0 {
		goto F
	}
G:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+148))
	m.T0[ca].(func(*base.Module, int32))(m, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	k = 1
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if ai != k {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[17]))
	if r == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if cc == 51 {
		goto d
	}
	co = *(*int64)(unsafe.Add(a, uint32(r)+416))
	*(*int64)(unsafe.Add(a, uint32(r)+416)) = co + 1
d:
	if ai == 0 {
		f = k
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if s == 0 {
		f = k
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if cd == 51 {
		f = k
		goto b
	}
	cp = *(*int64)(unsafe.Add(a, uint32(s)+416))
	*(*int64)(unsafe.Add(a, uint32(s)+416)) = cp + 1
	f = k
b:
	m.G0 = b - -64
	return f
a:
	return 0
r:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	E = m.T0[az].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if uint32(E) <= 5 {
		goto H
	}
I:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+148))
	m.T0[aI].(func(*base.Module, int32))(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(B)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if u == 1 {
		goto J
	}
K:
	G = base.B2i32(uint32(E) < 6)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if aL != 1 {
		v = u
		w = G
		goto g
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+5)) = uint8(aM)
	v = u
	w = G
	goto g
H:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if F != 1 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	if o == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if aB == 58 {
		goto e
	}
	ce = *(*int64)(unsafe.Add(a, uint32(o)+472))
	*(*int64)(unsafe.Add(a, uint32(o)+472)) = ce + 1
e:
	if F == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if p == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if aC == 58 {
		goto f
	}
	cf = *(*int64)(unsafe.Add(a, uint32(p)+472))
	*(*int64)(unsafe.Add(a, uint32(p)+472)) = cf + 1
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+180))
	aF = m.T0[aE].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto I
J:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(aK)
	goto K
s:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aR != 0 {
		I = t
		goto u
	}
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9355702
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 9355702
	goto y
L:
	K = l7 | 8
	goto B
z:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aU != 0 {
		goto L
	}
	goto A
h:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj == 54 {
		goto i
	}
	cq = *(*int64)(unsafe.Add(a, uint32(e)+440))
	*(*int64)(unsafe.Add(a, uint32(e)+440)) = cq + 1
	if aj != 56 {
		goto i
	}
	f = 0
	goto b
j:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bN = *(*int32)(unsafe.Add(a, uint32(Z)+556))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.T0[bO].(func(*base.Module, int32))(m, Z)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 6915
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 6916
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 6917
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6918
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+224))
	bS = m.T0[bR].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == 1 {
		h = j
		i = 1
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	c = *(*int32)(unsafe.Add(a, _consts[17]))
	ab = 0
	y = aa & base.B2i32(c != ab)
	if y == ab {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac != 50 {
		goto M
	}
N:
	ci = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = ci + 1
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	ad = 0
	z = aa & base.B2i32(e != ad)
	if z == ad {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae != 50 {
		goto O
	}
P:
	ck = *(*int64)(unsafe.Add(a, uint32(e)+448))
	*(*int64)(unsafe.Add(a, uint32(e)+448)) = ck + 1
l:
	if w == 0 {
		goto m
	}
	if y == 0 {
		goto Q
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if bU == 53 {
		goto m
	}
	cl = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = cl + 1
m:
	A = 0
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	if bV == A {
		f = A
		goto b
	}
	if y == 0 {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af != 54 {
		goto R
	}
S:
	cn = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(c)+456)) = cn + 1
n:
	if z == 0 {
		f = A
		goto b
	}
	goto h
o:
	h = j
	i = 1
	goto c
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	m.T0[a6].(func(*base.Module, int32, int32))(m, n, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if v != 0 {
		goto T
	}
U:
	O = 1
	a9 = int32(uint32(L)>>5) & O
	*(*uint8)(unsafe.Add(a, uint32(N)+4)) = uint8(a9)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Q != 0 {
		goto V
	}
W:
	j = 0
	if g == j {
		h = j
		i = O
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, _consts[18]))
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, g, x, P&1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd
	Fn9438(m, g)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = l5
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	if S != 0 {
		goto p
	}
	if R&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	bg = Fn11843(m, d+-12, 0, 9064979, d+-32)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T != 0 {
		goto X
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bo = *(*int32)(unsafe.Add(a, uint32(U)+556))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	m.T0[bp].(func(*base.Module, int32, int32, int32, int32))(m, U, 2008, 9209277, 8397355)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto o
T:
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+4)) = uint8(a8)
	goto U
V:
	ba = *(*int32)(unsafe.Add(a, _consts[19]))
	m.T0[ba].(func(*base.Module, int32, int32))(m, Q, P&1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto W
p:
	if S != 0 {
		goto Y
	}
	if R&1 != 0 {
		goto Z
	}
	X = 0
	Fn8924(m, X, 2, 9287681, X)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
q:
	bI = *(*int32)(unsafe.Add(a, uint32(l6)))
	if bI != 0 {
		goto aa
	}
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+556))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	m.T0[bL].(func(*base.Module, int32, int32, int32, int32))(m, Y, 2008, 9209277, 8397355)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	h = j
	i = 1
	goto c
X:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	bj = *(*int32)(unsafe.Add(a, _consts[20]))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, T, bi)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bk
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9438(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto j
Y:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	bs = *(*int32)(unsafe.Add(a, _consts[20]))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, 8484511, br)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bt
	goto q
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bv
	bw = Fn11843(m, d+-12, 0, 8816218, d+-48)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V != 0 {
		goto ac
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	bE = *(*int32)(unsafe.Add(a, uint32(W)+556))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	m.T0[bF].(func(*base.Module, int32, int32, int32, int32))(m, W, 2008, 9209277, 8397355)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto o
ac:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	bz = *(*int32)(unsafe.Add(a, _consts[20]))
	bA = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, V, by)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bA
	bC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9438(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto q
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bJ != 0 {
		goto j
	}
	goto ab
M:
	ch = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = ch + 1
	if ac == 55 {
		goto k
	}
	goto N
O:
	cj = *(*int64)(unsafe.Add(a, uint32(e)+408))
	*(*int64)(unsafe.Add(a, uint32(e)+408)) = cj + 1
	if ae == 55 {
		goto l
	}
	goto P
Q:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	if z&bW != 0 {
		goto h
	}
	f = 0
	goto b
R:
	cm = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = cm + 1
	if af == 56 {
		goto n
	}
	goto S
D:
	if i != 0 {
		goto ad
	}
	ag = h
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	b0 = Fn11843(m, d+-12, 0, 8568818, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)+556))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	m.T0[b4].(func(*base.Module, int32, int32, int32, int32))(m, ah, 2002, 9209277, b2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn9438(m, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto E
ad:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = bZ
	goto ae
F:
	Fn9438(m, h)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto G
i:
	cr = *(*int64)(unsafe.Add(a, uint32(e)+456))
	*(*int64)(unsafe.Add(a, uint32(e)+456)) = cr + 1
	f = 0
	goto b
}
func Fn9331(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, al, F, q, S, f, am, an, ao, T, k, by, ap, aq, ar int32
	var w, G, b, H, U, g, as, at, au, V, l, bz, av, aw, ax, I int32
	var W, J, X, ay, az, Y, r, bA, aA, s, aB, Z, bB, aC, aD, x int32
	var bC, aE, bD, aF, y, bE, aG, aH, aI, aJ, z, aa, d, ab, e, ac int32
	var bF, ad, bG, aK, aL, K, bH, aM, aN, t, bI, A, aO, L, aP, bJ int32
	var aQ, ae, N, aR, aS, bK, aT, aU, aV, bL, aW, af, aX, aY, ag, B int32
	var bM, aZ, n, a0, bN, a1, a2, O, a3, bO, ah, a4, a5, a6, o, bP int32
	var a7, bQ, a8, a9, ai, C, bR, ba, h, bb, bS, bc, bd, be, D, bT int32
	var bf, bU, bg, P, bh, aj, E, bV, bi, i, bj, bW, bk, bl, u, bX int32
	var bm, bn, bo, bY, bp, bZ, bq, br, bs, ak, b0, bt, bu, b1, p, bv int32
	var bw, Q, b2, R, v, b3, b4, bx, b5 int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	al = int32(uint32(c+31) >> 3)
	F = (al + 4) & 1073741816
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(F) <= uint32(S-f) {
		goto l
	}
	an = F + 16
	ao = S - q
	if uint32(ao) < uint32(an) {
		goto m
	}
	T = ao
n:
	k = Fn9485(m, T)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ap = k + T
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ap
	aq = k + 16
	ar = aq + F
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	w = k
	G = ap
	b = aq
	H = ar
o:
	U = c << 2
	g = (U + 4) & -8
	if uint32(g) <= uint32(G-H) {
		goto p
	}
	at = g + 16
	au = G - w
	if uint32(au) < uint32(at) {
		goto q
	}
	V = au
r:
	l = Fn9485(m, V)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	av = V + l
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = av
	aw = l + 16
	ax = aw + g
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	I = l
	W = av
	J = ax
	X = aw
s:
	if uint32(g) <= uint32(W-J) {
		goto t
	}
	ay = g + 16
	az = W - I
	if uint32(az) < uint32(ay) {
		goto u
	}
	Y = az
v:
	r = Fn9485(m, Y)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r + Y
	aA = r + 16
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + g
	s = aA
w:
	if U != 0 {
		goto x
	}
y:
	aB = al & 536870908
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aC = 28
	aD = Z + bB*aC - aC
	if uint32(Z) <= uint32(aD) {
		goto z
	}
A:
	if aB != 0 {
		goto B
	}
C:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aG = 28
	aH = y + bE*aG
	aI = aH - aG
	if uint32(y) <= uint32(aI) {
		goto D
	}
	bw = 0
E:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(Q) < uint32(f) {
		goto F
	}
e:
	R = Q
f:
	v = *(*int32)(unsafe.Add(a, uint32(R)+8))
	Fn9438(m, R)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(f) <= uint32(v) {
		R = v
		goto f
	}
	if uint32(b4) < uint32(f) {
		R = v
		goto f
	}
	bx = v
G:
	*(*int32)(unsafe.Add(a, uint32(bx))) = f
	b5 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bw + base.B2i32(b5 != -1)
	return
l:
	am = F + f
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	w = q
	G = S
	b = f
	H = am
	goto o
m:
	T = an
	goto n
c:
	return
p:
	as = g + H
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	I = w
	W = G
	J = as
	X = H
	goto s
q:
	V = at
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(I))) = g + J
	s = J
	goto w
u:
	Y = ay
	goto v
x:
	base.MemoryFill(m, s, int32(255), U)
	goto y
z:
	x = aD
H:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(x+27))))
	if bC&6 != 0 {
		goto I
	}
J:
	aF = x - 28
	if uint32(Z) <= uint32(aF) {
		x = aF
		goto H
	}
	goto A
I:
	aE = 12
	bD = *(*int32)(unsafe.Add(a, uint32(x+aE)))
	*(*int32)(unsafe.Add(a, uint32(X+(int32(uint32(bD)>>4)-j)<<2-aE))) = x
	goto J
B:
	base.MemoryFill(m, b, int32(0), aB)
	goto C
D:
	aJ = -3 - j
	aa = aI
	ab = aH
	ac = -1
	z = aa
	d = ab
	e = ac
K:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
	if bF&6 == 0 {
		o = e
		goto d
	}
	ad = d - 24
	bG = *(*int32)(unsafe.Add(a, uint32(ad)))
	aK = 4
	aL = int32(uint32(bG)>>(uint(aK)%32)) + aJ
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d-aK))))
	if K == 56 {
		goto L
	}
	aU = s + aL<<2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV == -1 {
		goto M
	}
	a5 = aV
	a6 = e
N:
	*(*int32)(unsafe.Add(a, uint32(ad))) = (a5+j)<<4 + 48
	o = a6
d:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
	if bP&6 != 0 {
		goto O
	}
	D = o
P:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	if bT&6 == 0 {
		p = D
		goto b
	}
	bf = d - 16
	bU = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = (int32(uint32(bU)>>4) + aJ) << 2
	P = s + bg
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if bh == -1 {
		goto Q
	}
	bl = bh
	u = D
R:
	*(*int32)(unsafe.Add(a, uint32(bf))) = (bl+j)<<4 + 48
	bX = *(*int32)(unsafe.Add(a, uint32(bg+X)))
	if bX != z {
		p = u
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d-4))))
	if bm == 162 {
		p = u
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(P)))
	bo = b + int32(uint32(bn)>>3)&536870908
	bY = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bY & base.I32_rotl(int32(-2), bn)
	if bm != 54 {
		p = u
		goto b
	}
	bp = 12
	bZ = *(*int32)(unsafe.Add(a, uint32(d-bp)))
	bq = bZ<<2 + bp
	if uint32(bq) < 32 {
		p = u
		goto b
	}
	br = int32(uint32(bq) >> 4)
S:
	bs = 1
	ak = br - bs
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	bt = ak + b0
	bu = b + int32(uint32(bt)>>3)&536870908
	b1 = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = b1 & base.I32_rotl(int32(-2), bt)
	if uint32(bs) < uint32(ak) {
		br = ak
		goto S
	}
	p = u
b:
	bv = z - 28
	if uint32(y) <= uint32(bv) {
		aa = bv
		ab = z
		ac = p
		z = aa
		d = ab
		e = ac
		goto K
	}
	bw = p + 1
	goto E
L:
	bH = *(*int32)(unsafe.Add(a, uint32(d-12)))
	aM = bH<<2 + 16
	aN = int32(uint32(aM) >> 4)
	if e < 0 {
		A = e
		goto g
	}
	t = e
T:
	bI = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(t)>>3)&536870908)))
	if int32(uint32(bI)>>(uint(t)%32))&1 != 0 {
		goto U
	}
	if 0 < t {
		t = t - 1
		goto T
	}
	A = -1
g:
	aO = 1
	L = A + aO
	*(*int32)(unsafe.Add(a, uint32(s+aL<<2))) = L
	aP = b + int32(uint32(L)>>3)&536870908
	bJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = int32(int64(bJ) | int64(aO<<(uint(L)%32)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = (L+j)<<4 + 48
	aQ = aN + A
	if aQ < e {
		goto V
	}
	ae = aQ
W:
	if uint32(aM) < 32 {
		o = ae
		goto d
	}
	N = aN
X:
	aR = N + A
	aS = b + int32(uint32(aR)>>3)&536870908
	bK = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(aS))) = int32(int64(bK) | int64(aT<<(uint(aR)%32)))
	if 2 < N {
		N = N - aT
		goto X
	}
	o = ae
	goto d
U:
	A = t
	goto g
V:
	ae = e
	goto W
M:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if bL&128 == 0 {
		goto a
	}
	switch K - 62 {
	case 0, 8:
		goto h
	case 1, 2, 3, 4, 5, 6, 7:
		goto a
	default:
	}
	switch K - 111 {
	case 0, 16:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto a
	default:
	}
	if K != 161 {
		goto a
	}
h:
	aW = z - 28
	if uint32(aW) < uint32(y) {
		goto a
	}
	af = aW
Y:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(af+24))))
	switch aX - 124 {
	case 0, 3, 35:
		goto Z
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37:
		goto a
	case 38:
		goto aa
	default:
	}
	if aX != 70 {
		goto a
	}
Z:
	aY = af - 28
	if uint32(y) <= uint32(aY) {
		af = aY
		goto Y
	}
a:
	ag = 0
	if c == ag {
		n = ag
		goto i
	}
	B = ag
ab:
	bM = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(B)>>3)&536870908)))
	if int32(uint32(bM)>>(uint(B)%32))&1 == 0 {
		n = B
		goto i
	}
	aZ = B + 1
	if c != aZ {
		B = aZ
		goto ab
	}
	n = c
i:
	a0 = b + int32(uint32(n)>>3)&536870908
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = int32(int64(bN) | int64(int32(1)<<(uint(n)%32)))
	if e < n {
		goto ac
	}
	a1 = e
ad:
	ah = n
	a4 = a1
ae:
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah
	a5 = ah
	a6 = a4
	goto N
aa:
	a2 = 1
	O = e + a2
	a3 = b + int32(uint32(O)>>3)&536870908
	bO = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = int32(int64(bO) | int64(a2<<(uint(O)%32)))
	ah = O
	a4 = O
	goto ae
ac:
	a1 = n
	goto ad
O:
	a7 = d - 20
	bQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = s + (int32(uint32(bQ)>>4)-j)<<2 - 12
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if a9 == -1 {
		goto af
	}
	bd = a9
	be = o
ag:
	*(*int32)(unsafe.Add(a, uint32(a7))) = (bd+j)<<4 + 48
	D = be
	goto P
af:
	ai = 0
	if c == ai {
		h = ai
		goto j
	}
	C = ai
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(C)>>3)&536870908)))
	if int32(uint32(bR)>>(uint(C)%32))&1 == 0 {
		h = C
		goto j
	}
	ba = C + 1
	if c != ba {
		C = ba
		goto ah
	}
	h = c
j:
	bb = b + int32(uint32(h)>>3)&536870908
	bS = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = int32(int64(bS) | int64(int32(1)<<(uint(h)%32)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = h
	if o < h {
		goto ai
	}
	bc = o
aj:
	bd = h
	be = bc
	goto ag
ai:
	bc = h
	goto aj
Q:
	aj = 0
	if c == aj {
		i = aj
		goto k
	}
	E = aj
ak:
	bV = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(E)>>3)&536870908)))
	if int32(uint32(bV)>>(uint(E)%32))&1 == 0 {
		i = E
		goto k
	}
	bi = E + 1
	if c != bi {
		E = bi
		goto ak
	}
	i = c
k:
	bj = b + int32(uint32(i)>>3)&536870908
	bW = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = int32(int64(bW) | int64(int32(1)<<(uint(i)%32)))
	*(*int32)(unsafe.Add(a, uint32(P))) = i
	if D < i {
		goto al
	}
	bk = D
am:
	bl = i
	u = bk
	goto R
al:
	bk = i
	goto am
F:
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(f) <= uint32(b2) {
		bx = Q
		goto G
	}
	goto e
	goto e
}
func Fn9486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bb, bc, b, bd, be, bf, bg, af, bh, bi, bj, bk, d, bl, ag, f int32
	var s, ah, t, u, ai, g, bm, E, aj, F, ak, al, bn, G, am, an int32
	var ao, ap, v, H, bo, aq, bp, I, ar, as, bq, J, w, at, K, au int32
	var av, br, L, aw, ax, ay, x, N, bs, az, bt, O, aA, aB, bu, e int32
	var aC, y, aD, l, bv, P, aE, bw, n, z, aF, bx, aG, aH, o, Q int32
	var A, aI, aJ, by, aK, aL, aM, bz, R, aN, bA, B, S, k, aO, i int32
	var j, T, bB, aP, U, C, bC, V, aQ, bD, aR, bE, aS, bF, W, aT int32
	var bG, X, bH, aU, aV, aW, aX, p, Y, D, aY, aZ, bI, a0, a1, Z int32
	var aa, ab, a2, bJ, bK, bL, bM, bN, bO, h, a3, bP, bQ, ac, bR, ad int32
	var a4, q, a5, bS, a6, a7, bT, ae, bU, a8, r, a9, bV, ba, bW, c int32
	var bX int32
	bb = m.G0
	m.G0 = bb - 32
	bc = m.G0
	if bc < 0 {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, _consts[22]))
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd != 0 {
		goto k
	}
	af = l0 & 2097151
	if af == 0 {
		goto l
	}
	d = l0 & -2097152
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == bl {
		goto m
	}
	Fn9435(m, 8903246)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bX = m.G0
	m.G0 = bX + 32
	return c
k:
	be = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bf = m.T0[be].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	bg = m.ExcPending
	if bg == 0 {
		c = bf
		goto b
	}
a:
	return 0
l:
	if l0 == 0 {
		goto n
	}
	bj = Fn9452(m, b, l0, l1, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c = bj
	goto b
n:
	bh = Fn9446(m, b, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	c = bh
	goto b
e:
	if f != 0 {
		goto o
	}
p:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU - g
	a8 = ao + u<<2
	r = *(*int32)(unsafe.Add(a, uint32(a8)))
	if r != l0 {
		goto q
	}
	Fn9435(m, 9238065)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if g != 0 {
		goto r
	}
s:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = bR - g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	a4 = ax + u<<2
	q = *(*int32)(unsafe.Add(a, uint32(a4)))
	if q != l0 {
		goto t
	}
	Fn9435(m, 9238065)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if uint32(h) < uint32(l1) {
		goto u
	}
	a3 = l1
v:
	bP = Fn9453(m, b, l0, f, a3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c = bP
	goto b
w:
	Fn9435(m, 8903246)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn9435(m, 8903246)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn9435(m, 8903246)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Fn9435(m, 8903246)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ag = 8
	if uint32(l1) <= uint32(ag) {
		goto A
	}
	f = l1
B:
	s = int32(uint32(af) >> 12)
	ah = d | s<<2
	t = *(*int32)(unsafe.Add(a, uint32(ah)+432))
	if t < 0 {
		goto C
	}
	if uint32(t) <= 1073741823 {
		goto x
	}
	if l0&4095 != 0 {
		goto w
	}
	e = t << 12 & 4190208
	if 2089983 < uint32(l1-3073) {
		h = e
		goto c
	}
	aC = f + 4095
	y = aC & 4190208
	if y == e {
		goto d
	}
	aD = ah + 432
	l = int32(uint32(aC) >> 12)
	if uint32(y) < uint32(e) {
		goto D
	}
	S = s + l
	if 512 < uint32(S) {
		h = e
		goto c
	}
	k = d + 368
	aO = int32(uint32(e) >> 12)
	i = aO + s
	j = int32(uint32(i) >> 5)
	T = l - aO
	if T == 1 {
		goto E
	}
	aP = i & 31
	U = S - 1
	C = int32(uint32(U) >> 5)
	if C != j {
		goto F
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	W = -1
	aT = bF & (W << (uint(aP) % 32) & int32(uint32(W)>>(uint(U^W)%32)))
G:
	if aT != 0 {
		h = e
		goto c
	}
H:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = bG + (y - e)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bH - T
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(X) < uint32(aU) {
		goto I
	}
	aV = X
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	if T == 1 {
		goto K
	}
	aW = i & 31
	aX = 5
	p = int32(uint32(i) >> (uint(aX) % 32))
	Y = S - 1
	D = int32(uint32(Y) >> (uint(aX) % 32))
	if p != D {
		goto L
	}
	Z = -1
	aa = p
	ab = Z << (uint(aW) % 32) & int32(uint32(Z)>>(uint(Y^Z)%32))
g:
	a2 = k + aa<<2
	bJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bJ | ab
	*(*int32)(unsafe.Add(a, uint32(aD))) = l | 1073741824
d:
	c = l0
	goto b
A:
	f = ag
	goto B
C:
	u = t & 31
	ai = u << 2
	g = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[23])))
	if uint32(f) <= uint32(g) {
		goto M
	}
	if 3072 < uint32(l1) {
		h = g
		goto c
	}
	J = f - 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l1) <= 64 {
		goto N
	}
	at = base.I32_clz(J)
	K = int32(uint32(J)>>(uint(29-at)%32)) - at<<2 + 104
O:
	au = K << 2
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[23])))
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = av + br
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if uint32(L) < uint32(w) {
		goto P
	}
	aw = L
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	ax = b + 20
	ay = ax + au
	x = *(*int32)(unsafe.Add(a, uint32(ay)))
	if x != 0 {
		goto R
	}
	aB = Fn9447(m, b, K)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if aB != 0 {
		ac = aB
		goto f
	}
	c = 0
	goto b
M:
	if u == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[24])))
	if uint32(bm) < uint32(f) {
		goto d
	}
	E = f - 1
	if uint32(l1) <= 64 {
		goto S
	}
	aj = base.I32_clz(E)
	F = int32(uint32(E)>>(uint(29-aj)%32)) - aj<<2 + 104
T:
	ak = F << 2
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[23])))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = al + bn
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(G) < uint32(am) {
		goto U
	}
	an = G
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	ao = b + 20
	ap = ao + ak
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	if v != 0 {
		goto W
	}
	as = Fn9447(m, b, F)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if as != 0 {
		ae = as
		goto e
	}
	c = 0
	goto b
S:
	F = int32(uint32(E) >> 3)
	goto T
U:
	an = am
	goto V
W:
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if H != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(ap))) = H
	ae = v
	goto e
X:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = v + al - 4
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	I = bo ^ (bp ^ aq)
	ar = 8
	if H != int32(uint32((I^base.I32_rotr(I, int32(16)))&-16711936)>>(uint(ar)%32))^base.I32_rotr(I, ar) {
		goto z
	}
	goto Y
N:
	K = int32(uint32(J) >> 3)
	goto O
P:
	aw = w
	goto Q
R:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if N != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(ay))) = N
	ac = x
	goto f
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	az = x + av - 4
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	O = bs ^ (bt ^ az)
	aA = 8
	if N != int32(uint32((O^base.I32_rotr(O, int32(16)))&-16711936)>>(uint(aA)%32))^base.I32_rotr(O, aA) {
		goto y
	}
	goto aa
D:
	*(*int32)(unsafe.Add(a, uint32(aD))) = l | 1073741824
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = e - y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv - P
	aE = int32(uint32(P) >> 12)
	bw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aE + bw
	n = s + l
	z = d + 368
	if P == 4096 {
		goto ab
	}
	aG = n & 31
	aH = 5
	o = int32(uint32(n) >> (uint(aH) % 32))
	Q = n + aE - 1
	A = int32(uint32(Q) >> (uint(aH) % 32))
	if o != A {
		goto ac
	}
	aN = z + o<<2
	bA = *(*int32)(unsafe.Add(a, uint32(aN)))
	B = -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = bA & (B<<(uint(aG)%32)&int32(uint32(B)>>(uint(Q^B)%32)) ^ B)
	c = l0
	goto b
ab:
	aF = z + int32(uint32(n)>>3)&262140
	bx = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bx & base.I32_rotl(int32(-2), n)
	c = l0
	goto b
ac:
	aI = o << 2
	aJ = z + aI
	by = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = by & int32(int64(aK<<(uint(aG)%32))^int64(aK))
	if o+1 == A {
		goto h
	}
	aL = (A + (o ^ -1)) << 2
	if aL == 0 {
		goto h
	}
	base.MemoryFill(m, d+aI+372, int32(0), aL)
h:
	aM = z + A<<2
	bz = *(*int32)(unsafe.Add(a, uint32(aM)))
	R = -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bz & (int32(uint32(R)>>(uint(Q^R)%32)) ^ R)
	c = l0
	goto b
E:
	bB = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if int32(uint32(bB)>>(uint(i)%32))&1 == 0 {
		goto H
	}
	h = e
	goto c
F:
	bC = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if int32(uint32(bC)>>(uint(aP)%32)) != 0 {
		h = e
		goto c
	}
	if C != j+1 {
		goto ad
	}
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(k+C<<2)))
	aS = -1
	aT = bE & int32(uint32(aS)>>(uint(U^aS)%32))
	goto G
ad:
	V = j<<2 + d + 372
	aQ = j - C + 1
af:
	bD = *(*int32)(unsafe.Add(a, uint32(V)))
	if bD != 0 {
		h = e
		goto c
	}
	aR = aQ + 1
	if aR != 0 {
		V = V + 4
		aQ = aR
		goto af
	}
	goto ae
I:
	aV = aU
	goto J
K:
	aa = int32(uint32(i) >> 5)
	ab = int32(1) << (uint(i) % 32)
	goto g
L:
	aY = p << 2
	aZ = k + aY
	bI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = int32(int64(bI) | int64(int32(-1)<<(uint(aW)%32)))
	if p+1 == D {
		goto i
	}
	a0 = (D + (p ^ -1)) << 2
	if a0 == 0 {
		goto i
	}
	base.MemoryFill(m, d+aY+372, int32(255), a0)
i:
	a1 = -1
	aa = D
	ab = int32(uint32(a1) >> (uint(Y^a1) % 32))
	goto g
u:
	a3 = h
	goto v
r:
	base.MemoryCopy(m, ac, l0, g)
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	a5 = l0 + g - 4
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a6 = 8
	*(*int32)(unsafe.Add(a, uint32(a5))) = bS ^ (a5 ^ (int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(a6)%32)) ^ base.I32_rotr(q, a6)))
	if uint32(ad) < uint32(w) {
		goto ag
	}
	a7 = ad
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(a4))) = l0
	c = ac
	goto b
ag:
	a7 = w
	goto ah
o:
	base.MemoryCopy(m, ae, l0, f)
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	a9 = l0 + g - 4
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = 8
	*(*int32)(unsafe.Add(a, uint32(a9))) = bV ^ (a9 ^ (int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(ba)%32)) ^ base.I32_rotr(r, ba)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = l0
	c = ae
	goto b
}
func Fn9487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bd, be, b, bf, bg, bh, bi, ah, bj, bk, bl, bm, d, bn, ai, f int32
	var s, aj, t, u, ak, g, bo, E, al, F, am, an, bp, G, ao, ap int32
	var aq, ar, v, H, bq, as, br, I, at, au, bs, J, w, av, K, aw int32
	var ax, bt, L, ay, az, aA, x, N, bu, aB, bv, O, aC, aD, bw, e int32
	var aE, y, aF, l, bx, P, aG, by, n, z, aH, bz, aI, aJ, o, Q int32
	var A, aK, aL, bA, aM, aN, aO, bB, R, aP, bC, B, S, k, aQ, i int32
	var j, T, bD, aR, U, C, bE, V, aS, bF, aT, bG, aU, bH, W, aV int32
	var bI, X, bJ, aW, aX, aY, aZ, p, Y, D, a0, a1, bK, a2, a3, Z int32
	var aa, ab, a4, bL, bM, bN, bO, bP, bQ, h, a5, bR, bS, ac, ad, bT int32
	var ae, a6, q, a7, bU, a8, a9, bV, af, ag, bW, ba, r, bb, bX, bc int32
	var bY, c, bZ int32
	bd = m.G0
	m.G0 = bd - 32
	be = m.G0
	if be < 0 {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, _consts[22]))
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	if bf != 0 {
		goto k
	}
	ah = l0 & 2097151
	if ah == 0 {
		goto l
	}
	d = l0 & -2097152
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == bn {
		goto m
	}
	Fn9435(m, 8903246)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bZ = m.G0
	m.G0 = bZ + 32
	return c
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	bi = m.ExcPending
	if bi == 0 {
		c = bh
		goto b
	}
a:
	return 0
l:
	if l0 == 0 {
		goto n
	}
	bl = Fn9452(m, b, l0, l1, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	c = bl
	goto b
n:
	bj = Fn9446(m, b, l1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c = bj
	goto b
e:
	if uint32(f) < uint32(l2) {
		goto o
	}
	ag = l2
p:
	if ag != 0 {
		goto q
	}
r:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW - g
	ba = aq + u<<2
	r = *(*int32)(unsafe.Add(a, uint32(ba)))
	if r != l0 {
		goto s
	}
	Fn9435(m, 9238065)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if uint32(g) < uint32(l2) {
		goto t
	}
	ad = l2
u:
	if ad != 0 {
		goto v
	}
w:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = bT - g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	a6 = az + u<<2
	q = *(*int32)(unsafe.Add(a, uint32(a6)))
	if q != l0 {
		goto x
	}
	Fn9435(m, 9238065)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if uint32(h) < uint32(l2) {
		goto y
	}
	a5 = l2
z:
	bR = Fn9453(m, b, l0, f, a5)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	c = bR
	goto b
A:
	Fn9435(m, 8903246)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn9435(m, 8903246)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	Fn9435(m, 8903246)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	Fn9435(m, 8903246)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ai = 8
	if uint32(l1) <= uint32(ai) {
		goto E
	}
	f = l1
F:
	s = int32(uint32(ah) >> 12)
	aj = d | s<<2
	t = *(*int32)(unsafe.Add(a, uint32(aj)+432))
	if t < 0 {
		goto G
	}
	if uint32(t) <= 1073741823 {
		goto B
	}
	if l0&4095 != 0 {
		goto A
	}
	e = t << 12 & 4190208
	if 2089983 < uint32(l1-3073) {
		h = e
		goto c
	}
	aE = f + 4095
	y = aE & 4190208
	if y == e {
		goto d
	}
	aF = aj + 432
	l = int32(uint32(aE) >> 12)
	if uint32(y) < uint32(e) {
		goto H
	}
	S = s + l
	if 512 < uint32(S) {
		h = e
		goto c
	}
	k = d + 368
	aQ = int32(uint32(e) >> 12)
	i = aQ + s
	j = int32(uint32(i) >> 5)
	T = l - aQ
	if T == 1 {
		goto I
	}
	aR = i & 31
	U = S - 1
	C = int32(uint32(U) >> 5)
	if C != j {
		goto J
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	W = -1
	aV = bH & (W << (uint(aR) % 32) & int32(uint32(W)>>(uint(U^W)%32)))
K:
	if aV != 0 {
		h = e
		goto c
	}
L:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = bI + (y - e)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bJ - T
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(X) < uint32(aW) {
		goto M
	}
	aX = X
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	if T == 1 {
		goto O
	}
	aY = i & 31
	aZ = 5
	p = int32(uint32(i) >> (uint(aZ) % 32))
	Y = S - 1
	D = int32(uint32(Y) >> (uint(aZ) % 32))
	if p != D {
		goto P
	}
	Z = -1
	aa = p
	ab = Z << (uint(aY) % 32) & int32(uint32(Z)>>(uint(Y^Z)%32))
g:
	a4 = k + aa<<2
	bL = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = bL | ab
	*(*int32)(unsafe.Add(a, uint32(aF))) = l | 1073741824
d:
	c = l0
	goto b
E:
	f = ai
	goto F
G:
	u = t & 31
	ak = u << 2
	g = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[23])))
	if uint32(f) <= uint32(g) {
		goto Q
	}
	if 3072 < uint32(l1) {
		h = g
		goto c
	}
	J = f - 1
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l1) <= 64 {
		goto R
	}
	av = base.I32_clz(J)
	K = int32(uint32(J)>>(uint(29-av)%32)) - av<<2 + 104
S:
	aw = K << 2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[23])))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = ax + bt
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if uint32(L) < uint32(w) {
		goto T
	}
	ay = L
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	az = b + 20
	aA = az + aw
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	if x != 0 {
		goto V
	}
	aD = Fn9447(m, b, K)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if aD != 0 {
		ac = aD
		goto f
	}
	c = 0
	goto b
Q:
	if u == 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[24])))
	if uint32(bo) < uint32(f) {
		goto d
	}
	E = f - 1
	if uint32(l1) <= 64 {
		goto W
	}
	al = base.I32_clz(E)
	F = int32(uint32(E)>>(uint(29-al)%32)) - al<<2 + 104
X:
	am = F << 2
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[23])))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = an + bp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(G) < uint32(ao) {
		goto Y
	}
	ap = G
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	aq = b + 20
	ar = aq + am
	v = *(*int32)(unsafe.Add(a, uint32(ar)))
	if v != 0 {
		goto aa
	}
	au = Fn9447(m, b, F)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if au != 0 {
		af = au
		goto e
	}
	c = 0
	goto b
W:
	F = int32(uint32(E) >> 3)
	goto X
Y:
	ap = ao
	goto Z
aa:
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if H != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(ar))) = H
	af = v
	goto e
ab:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = v + an - 4
	br = *(*int32)(unsafe.Add(a, uint32(as)))
	I = bq ^ (br ^ as)
	at = 8
	if H != int32(uint32((I^base.I32_rotr(I, int32(16)))&-16711936)>>(uint(at)%32))^base.I32_rotr(I, at) {
		goto D
	}
	goto ac
R:
	K = int32(uint32(J) >> 3)
	goto S
T:
	ay = w
	goto U
V:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if N != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(aA))) = N
	ac = x
	goto f
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = x + ax - 4
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	O = bu ^ (bv ^ aB)
	aC = 8
	if N != int32(uint32((O^base.I32_rotr(O, int32(16)))&-16711936)>>(uint(aC)%32))^base.I32_rotr(O, aC) {
		goto C
	}
	goto ae
H:
	*(*int32)(unsafe.Add(a, uint32(aF))) = l | 1073741824
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = e - y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx - P
	aG = int32(uint32(P) >> 12)
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aG + by
	n = s + l
	z = d + 368
	if P == 4096 {
		goto af
	}
	aI = n & 31
	aJ = 5
	o = int32(uint32(n) >> (uint(aJ) % 32))
	Q = n + aG - 1
	A = int32(uint32(Q) >> (uint(aJ) % 32))
	if o != A {
		goto ag
	}
	aP = z + o<<2
	bC = *(*int32)(unsafe.Add(a, uint32(aP)))
	B = -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = bC & (B<<(uint(aI)%32)&int32(uint32(B)>>(uint(Q^B)%32)) ^ B)
	c = l0
	goto b
af:
	aH = z + int32(uint32(n)>>3)&262140
	bz = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bz & base.I32_rotl(int32(-2), n)
	c = l0
	goto b
ag:
	aK = o << 2
	aL = z + aK
	bA = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bA & int32(int64(aM<<(uint(aI)%32))^int64(aM))
	if o+1 == A {
		goto h
	}
	aN = (A + (o ^ -1)) << 2
	if aN == 0 {
		goto h
	}
	base.MemoryFill(m, aK+d+372, int32(0), aN)
h:
	aO = z + A<<2
	bB = *(*int32)(unsafe.Add(a, uint32(aO)))
	R = -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bB & (int32(uint32(R)>>(uint(Q^R)%32)) ^ R)
	c = l0
	goto b
I:
	bD = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if int32(uint32(bD)>>(uint(i)%32))&1 == 0 {
		goto L
	}
	h = e
	goto c
J:
	bE = *(*int32)(unsafe.Add(a, uint32(k+j<<2)))
	if int32(uint32(bE)>>(uint(aR)%32)) != 0 {
		h = e
		goto c
	}
	if C != j+1 {
		goto ah
	}
ai:
	bG = *(*int32)(unsafe.Add(a, uint32(k+C<<2)))
	aU = -1
	aV = bG & int32(uint32(aU)>>(uint(U^aU)%32))
	goto K
ah:
	V = j<<2 + d + 372
	aS = j - C + 1
aj:
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	if bF != 0 {
		h = e
		goto c
	}
	aT = aS + 1
	if aT != 0 {
		V = V + 4
		aS = aT
		goto aj
	}
	goto ai
M:
	aX = aW
	goto N
O:
	aa = int32(uint32(i) >> 5)
	ab = int32(1) << (uint(i) % 32)
	goto g
P:
	a0 = p << 2
	a1 = k + a0
	bK = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = int32(int64(bK) | int64(int32(-1)<<(uint(aY)%32)))
	if p+1 == D {
		goto i
	}
	a2 = (D + (p ^ -1)) << 2
	if a2 == 0 {
		goto i
	}
	base.MemoryFill(m, a0+d+372, int32(255), a2)
i:
	a3 = -1
	aa = D
	ab = int32(uint32(a3) >> (uint(Y^a3) % 32))
	goto g
y:
	a5 = h
	goto z
t:
	ad = g
	goto u
v:
	base.MemoryCopy(m, ac, l0, ad)
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	a7 = l0 + g - 4
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = 8
	*(*int32)(unsafe.Add(a, uint32(a7))) = bU ^ (a7 ^ (int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(a8)%32)) ^ base.I32_rotr(q, a8)))
	if uint32(ae) < uint32(w) {
		goto ak
	}
	a9 = ae
al:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(a6))) = l0
	c = ac
	goto b
ak:
	a9 = w
	goto al
o:
	ag = f
	goto p
q:
	base.MemoryCopy(m, af, l0, ag)
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	bb = l0 + g - 4
	bX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = 8
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX ^ (bb ^ (int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(bc)%32)) ^ base.I32_rotr(r, bc)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = l0
	c = af
	goto b
}
func Fn9607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, i, b, j, c, k, d, l, e, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if f != 95 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if g != 95 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch h - 5 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	case 5:
		goto e
	case 6:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	}
a:
	return
h:
	O = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	P = *(*int64)(unsafe.Add(a, uint32(l2+21)))
	if O^7598247067776278367|(P^7312272859201106533) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = l1
	goto a
i:
	J = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	if J^7595168362051952479|(K^8027224784820855397) == 0 {
		goto j
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	N = *(*int64)(unsafe.Add(a, uint32(l2+19)))
	if L^7809639168886398815|(N^7312272859201106533) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = l1
	return
k:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	I = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
	if H^7598263560467406687|(I^26478) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l1
	return
g:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l2+24))))
	if F^8391169743467536223|(G^1667855457) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = l1
	return
l:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if u^1853185887|(v^1952805742) == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l2+19)))
	if x^1936285535|(y^1952805747) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z | 1073741824
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l2+20))))
	if s^1633902431|(t^27756) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = l1
	return
b:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	e = l2 + 20
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l^1701273439|(n^116) == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if p^1702059871|(q^116) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r | 1073741824
	return
e:
	D = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	d = l2 + 24
	E = int64(*(*uint16)(unsafe.Add(a, uint32(d))))
	if D^8462954688753721183|(E^29795) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = l1
	return
f:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	c = l2 + 19
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	if B^8247343735774601055|(C^8386676065534439023) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k | 2097152
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	b = l2 + 19
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if i^1818451807|(j^1701736300) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = l1
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o | 1073741824
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w | 1073741824
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A | 1073741824
	return
}
func Fn9897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, aA, b, aB, aC, d, t, O, c, aD, P, Q, u, R, p, i int32
	var e, S, T, U, aE, aF, aG, q, V, v, w, W, aH, X, aI, Y int32
	var x, Z, j, aJ, aa, y, z, ab, aK, ac, aL, ad, A, ae, B, C int32
	var aM, af, aN, aO, aP, aQ, aR, aS, aT, aU, f, aV, aW, aX, aY, aZ int32
	var ag, l, n, a0, ah, a1, D, a2, a3, a4, a5, a6, a7, ai, a8, a9 int32
	var r, ba, bb, bc, g, aj, bd, E, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, s, ak, bp, bq, br, al, am, bs, bt, F, G, bu, bv int32
	var bw, H, bx, an, o, ao, I, ap, aq, J, h, by, K, bz, ar, as int32
	var bA, bB, k, at, bC, au, bD, av, bE, bF, L, bG, bH, aw, bI, ax int32
	var bJ, ay, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf int32
	var az, cg, ch int64
	_ = aY
	N = 0
	aA = m.G0
	b = aA - 176
	m.G0 = b
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aB&128 == N {
		goto m
	}
	Fn11865(m, 64, 8401773, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11865(m, 64, 8391615, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11865(m, 64, 9283660, b)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	Fn11865(m, 64, 8780931, b+80)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b7
	Fn11865(m, 64, 8969827, b+96)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b3
	Fn11865(m, 64, 8869768, b+112)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	Fn11865(m, 64, 8517003, b+128)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bY
	Fn11865(m, 64, 8442658, b+32)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	Fn11865(m, 64, 9272818, b+144)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn11865(m, 64, 8411895, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn11865(m, 64, 8788020, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn11865(m, 64, 8411845, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Fn11865(m, 64, 8788112, 0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn11865(m, 64, 8390792, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC == 0 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, _consts[25]))
	t = l3 + 12
	O = N
z:
	c = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, _consts[26])) = aD
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u&7 == Q {
		goto A
	}
	R = 1
B:
	p = P | R
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	if u&16 != 0 {
		goto y
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	S = P & 32
	T = p & 4
	if T != 0 {
		goto C
	}
	U = 0
D:
	if U != 0 {
		goto x
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aE&1 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p | 64
	if i != 0 {
		goto w
	}
F:
	if T != 0 {
		goto v
	}
	if S == 0 {
		goto d
	}
	Fn11865(m, 64, 8717581, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+280))
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = bL + 1
	bM = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if bM == 0 {
		goto H
	}
I:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if bO == 0 {
		goto J
	}
e:
	m.G0 = b + 176
	return
A:
	R = Q
	goto B
C:
	U = S
	goto D
d:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aG != 3 {
		goto b
	}
	q = e + 16
	V = 8486121
	if q == V {
		goto K
	}
	v = q
	w = V
	W = 3
L:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[14]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[14]))))
	if X == Y {
		goto M
	}
	j = X - Y
f:
	if j != 0 {
		goto N
	}
	C = 0
O:
	if i == 0 {
		goto g
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if aM != 287 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 0 {
		goto P
	}
	aP = *(*int32)(unsafe.Add(a, _consts[13]))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+88))
	aR = Fn9663(m, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn9666(m, 256, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if aV != 0 {
		goto Q
	}
	aY = Fn9852(m, f, b+172, b+168, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+168))
	l = Fn27955(m, ag)
	a = m.M
	n = Fn9485(m, l&-8+24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ah = n + 16
	if l != 0 {
		goto R
	}
S:
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l+ah))) = uint8(a1)
	D = n
h:
	a2 = Fn9663(m, D)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9667(m, 513, aT, a2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = Fn9667(m, 518, a4, af)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ai = a6
T:
	a8 = Fn9675(m, 132, ai)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a8
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j == 0 {
		goto U
	}
	if r != 0 {
		goto V
	}
	bk = *(*int32)(unsafe.Add(a, _consts[13]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+92))
	bm = Fn9663(m, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	bo = m.G0
	s = bo - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b + 48
	ak = Fn9672(m, 0, s+12)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	m.G0 = s + 16
	bq = Fn9675(m, 136, ak)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bq
	al = ak + 8
W:
	am = Fn9669(m, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = am
	bt = 14
	*(*uint16)(unsafe.Add(a, uint32(am)+2)) = uint16(bt)
	F = al
	G = 0
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	bu = Fn11845(m, 0, 9030377, b+16)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = Fn9877(m, 0, c, 1, bw, C)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = l0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if an != 0 {
		goto Y
	}
	o = *(*int32)(unsafe.Add(a, _consts[27]))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 8 <= uint32(ao-I) {
		goto Z
	}
	ap = 24
	aq = ao - o
	if uint32(aq) <= uint32(ap) {
		goto aa
	}
	J = aq
ab:
	h = Fn9485(m, J)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	*(*int32)(unsafe.Add(a, _consts[27])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + J
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 24
	K = h + 16
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = K
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ar = bz
ad:
	as = ar + C<<2
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	if bA != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = H
	if j == 0 {
		goto i
	}
	bB = m.G0
	k = bB - 16
	m.G0 = k
	at = *(*int32)(unsafe.Add(a, uint32(H)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if bC&33554431 == 0 {
		L = 2
		goto j
	}
	au = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bD&33554431 == au {
		L = au
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cg = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(at+4)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ch
	bE = Fn11352(m, av, k+8, av, k)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	L = bE
j:
	m.G0 = k + 16
	switch L + 1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
i:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw&64 != 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = bI - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto c
	}
	if aw&128 != 0 {
		goto ag
	}
	Fn9438(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
c:
	if G != 0 {
		goto ah
	}
ai:
	if F != 0 {
		goto aj
	}
ak:
	ay = O + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(ay) < uint32(bK) {
		t = t + 4
		O = ay
		goto z
	}
	goto G
k:
	if i == 0 {
		goto u
	}
	goto d
E:
	if u&64 == 0 {
		goto k
	}
	if i != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p | 64
	goto F
a:
	return
K:
	j = 0
	goto f
al:
	j = 0
	goto f
M:
	x = 1
	Z = W - x
	if Z != 0 {
		v = v + x
		w = w + x
		W = Z
		goto L
	}
	goto al
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aJ != 3 {
		goto b
	}
	aa = 8483238
	if q == aa {
		goto am
	}
	y = q
	z = aa
	ab = 3
an:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[14]))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[14]))))
	if ac == ad {
		goto ao
	}
	B = ac - ad
l:
	if B != 0 {
		goto b
	}
	C = 1
	goto O
am:
	B = 0
	goto l
ap:
	B = 0
	goto l
ao:
	A = 1
	ae = ab - A
	if ae != 0 {
		y = y + A
		z = z + A
		ab = ae
		goto an
	}
	goto ap
P:
	aN = Fn9666(m, 278, af)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	ai = aN
	goto T
Q:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aW&64 != 0 {
		D = f
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aX + 1
	D = f
	goto h
R:
	base.MemoryCopy(m, ah, ag, l)
	goto S
U:
	if r != 0 {
		goto t
	}
	ba = Fn9674(m, 136)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ba
	F = 0
	G = c + 36
	goto X
V:
	bc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bc != 1 {
		goto s
	}
	g = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if aj&8 != 0 {
		goto r
	}
	if aj&16 != 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bd != 0 {
		goto p
	}
	E = 0
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.B2i32(be == E)^base.B2i32(l2 != E) != 0 {
		al = E
		goto W
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11350(m, bg, bh, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ar = an
	goto ad
Z:
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 8
	K = I
	goto ac
aa:
	J = ap
	goto ab
ae:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+284))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = bH + 1
	goto i
af:
	Fn11351(m, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn27978(m, e)
	a = m.M
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	goto ak
H:
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = 3179
	goto I
J:
	Fn11349(m, d, l0, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn11267(m *base.Module, l0 int32) {
	a := m.M
	var P, bE, bF, aq, bG, ar, as, bH, at, bI, au, Q, R, av, aw, bJ int32
	var ax, G, ay, bK, az, aA, aB, aC, c, bL, bM, bN, bO, aD, bP, aE int32
	var aF, bQ, t, u, bR, aG, H, aH, aI, bS, bT, aJ, bU, bV, bW, aK int32
	var bX, bY, I, aL, S, bZ, b0, aM, b1, b2, b3, T, U, aN, b4, b int32
	var d, v, b5, aO, j, aP, V, k, h, aQ, aR, b6, b7, aS, b8, b9 int32
	var ca, aT, cb, W, X, aU, aV, aW, w, Y, aX, aY, cc, cd, Z, aZ int32
	var a0, a1, a2, aa, l, x, ce, ab, a3, a4, y, cf, ac, a5, a6, ad int32
	var a7, ae, a8, i, a9, z, A, e, n, ba, bb, cg, ch, bc, ci, cj int32
	var ck, bd, cl, f, J, B, af, be, bf, ag, cm, bg, C, cn, co, cp int32
	var K, o, cq, bh, cr, cs, bi, ct, bj, g, ah, cu, ai, bk, bl, aj int32
	var L, D, p, cv, ak, bm, bn, E, cw, al, bo, bp, am, bq, br, N int32
	var q, bs, bt, bu, an, bv, ao, bw, F, O, cx, bx, r, ap, by, bz int32
	var cy, cz, cA, bA, s, cB, bB, cC, cD, bC, cE, bD int32
	var cF, cG int64
	P = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bE == P {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = bP << 2
	aF = 0 - aE
	if aF != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == bR {
		goto r
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if bY == 0 {
		goto s
	}
	I = 0
	aL = P
t:
	S = I + t
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(S+16)))
	aM = (bZ | b0) << 2
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(aM+b1)))
	*(*int32)(unsafe.Add(a, uint32(S+12))) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b3+aM))) = I
	T = aL + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(U) <= uint32(T) {
		goto u
	}
	aN = I + 24
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(S+32))))
	if b4 != 0 {
		I = aN
		aL = T
		goto t
	}
	b = U
	d = T
	v = aN + t
v:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if b5 == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, _consts[28]))
	if aW == 0 {
		ae = b
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[29]))
	Y = 12
	aX = aW * Y
	aY = aX - Y
	cc = base.I32_div_u_s(aY, Y)
	if cc&1 == 0 {
		goto x
	}
	a2 = w
	aa = b
y:
	if uint32(aY) < 12 {
		ae = aa
		goto e
	}
	l = a2
	x = aa
z:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if l0 == ce {
		goto A
	}
	y = x
B:
	cf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if l0 == cf {
		goto C
	}
	ad = y
D:
	a7 = l + 24
	if a7 != w+aX {
		l = a7
		x = ad
		goto z
	}
	ae = ad
e:
	a8 = d + 1
	if uint32(b) <= uint32(a8) {
		F = d
		goto b
	}
	i = v
	a9 = b
	z = a8
	A = ae
	e = d
	n = v
E:
	ba = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if ba != 0 {
		goto F
	}
	bu = i
	an = a9
	bv = A
	ao = e
G:
	bw = z + 1
	if uint32(bw) < uint32(an) {
		i = bu
		a9 = an
		z = bw
		A = bv
		e = ao
		n = n + 24
		goto E
	}
	F = ao
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F
	O = F
H:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cx == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[28]))
	if bx == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[29]))
	ap = 12
	by = bx * ap
	bz = by - ap
	cy = base.I32_div_u_s(bz, ap)
	if cy&1 == 0 {
		goto I
	}
	bA = r
J:
	if uint32(bz) < 12 {
		goto a
	}
	s = bA
K:
	cB = *(*int32)(unsafe.Add(a, uint32(s)))
	if cB != l0 {
		goto f
	}
	bB = s + 4
	cC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if cC != u {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = O
f:
	cD = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if cD != l0 {
		goto g
	}
	bC = s + 16
	cE = *(*int32)(unsafe.Add(a, uint32(bC)))
	if cE != u {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = O
g:
	bD = s + 24
	if bD != by+r {
		s = bD
		goto K
	}
a:
	return
o:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bF&8 != 0 {
		goto a
	}
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = bG << 2
	as = aq - ar
	if as != 0 {
		goto L
	}
M:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = at
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if bI == at {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[28]))
	if au == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[29]))
	R = 12
	av = au * R
	aw = av - R
	bJ = base.I32_div_u_s(aw, R)
	ax = (bJ + 1) & 3
	if ax != 0 {
		goto N
	}
	aC = Q
O:
	if uint32(aw) < 36 {
		goto a
	}
	c = aC
P:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 == bL {
		goto Q
	}
R:
	bM = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if l0 == bM {
		goto S
	}
T:
	bN = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if l0 == bN {
		goto U
	}
V:
	bO = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if l0 == bO {
		goto W
	}
X:
	aD = c + 48
	if aD != av+Q {
		c = aD
		goto P
	}
	goto a
L:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, bH+ar, int32(255), as)
	goto M
N:
	G = Q
	ay = ax * 12
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if l0 == bK {
		goto Z
	}
aa:
	az = 12
	aA = G + az
	aB = ay - az
	if aB != 0 {
		G = aA
		ay = aB
		goto Y
	}
	aC = aA
	goto O
Z:
	*(*int32)(unsafe.Add(a, uint32(G+4))) = 0
	goto aa
Q:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 0
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 0
	goto X
p:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, bQ+aE, int32(255), aF)
	goto q
r:
	aG = 0
	H = aG
	aH = aG
ab:
	aI = H + t
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aI+16)))
	aJ = (bS | bT) << 2
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(aJ+bU)))
	*(*int32)(unsafe.Add(a, uint32(aI+12))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(bW+aJ))) = H
	aK = aH + 1
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aK) < uint32(bX) {
		H = H + 24
		aH = aK
		goto ab
	}
	goto a
u:
	O = U
	goto H
s:
	b = u
	d = P
	v = t
	goto v
w:
	aO = d + 1
	if uint32(b) <= uint32(aO) {
		F = d
		goto b
	}
	j = v + 24
	aP = b
	V = aO
	k = d
	h = v
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aQ != 0 {
		goto ad
	}
	W = aP
	X = k
	aU = h
ae:
	aV = V + 1
	if uint32(aV) < uint32(W) {
		j = j + 24
		aP = W
		V = aV
		k = X
		h = aU
		goto ac
	}
	F = X
	goto b
ad:
	cF = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(h))) = cF
	aR = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aR
	b6 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aS = (aR | b7) << 2
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(aS+b8)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ca+aS))) = k * 24
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(aT) <= uint32(k) {
		goto h
	}
	if uint32(V) < uint32(aT) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
h:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = cb
	X = k + 1
	aU = h + 24
	goto ae
x:
	cd = *(*int32)(unsafe.Add(a, uint32(w)))
	if l0 == cd {
		goto af
	}
	a1 = b
ag:
	a2 = w + 12
	aa = a1
	goto y
af:
	Z = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(Z) < uint32(b) {
		goto ah
	}
	aZ = b
ai:
	if uint32(d) < uint32(Z) {
		goto aj
	}
	a0 = b
ak:
	a1 = a0
	goto ag
ah:
	aZ = Z
	goto ai
aj:
	a0 = aZ
	goto ak
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if uint32(ab) < uint32(x) {
		goto al
	}
	a3 = x
am:
	if uint32(d) < uint32(ab) {
		goto an
	}
	a4 = x
ao:
	y = a4
	goto B
al:
	a3 = ab
	goto am
an:
	a4 = a3
	goto ao
C:
	ac = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if uint32(ac) < uint32(y) {
		goto ap
	}
	a5 = y
aq:
	if uint32(d) < uint32(ac) {
		goto ar
	}
	a6 = y
as:
	ad = a6
	goto D
ap:
	a5 = ac
	goto aq
ar:
	a6 = a5
	goto as
F:
	cG = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(i))) = cG
	bb = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bb
	cg = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = (bb | ch) << 2
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(bc+ci)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ck+bc))) = e * 24
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(bd) <= uint32(e) {
		goto i
	}
	if uint32(z) < uint32(bd) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
i:
	if uint32(z) < uint32(A) {
		goto at
	}
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	J = 12
	B = f + J
	af = *(*int32)(unsafe.Add(a, _consts[28]))
	be = af * J
	bf = f + be
	ag = be - J
	cm = base.I32_div_u_s(ag, J)
	bg = cm & 1
	C = A
au:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cn == 0 {
		goto j
	}
	if af == 0 {
		goto av
	}
	if bg != 0 {
		K = f
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	if co != l0 {
		K = B
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cp != C {
		K = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	K = B
c:
	if uint32(ag) < 12 {
		goto j
	}
	o = K
aw:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if cq != l0 {
		goto k
	}
	bh = o + 4
	cr = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cr != C {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = e
k:
	cs = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cs != l0 {
		goto l
	}
	bi = o + 16
	ct = *(*int32)(unsafe.Add(a, uint32(bi)))
	if ct != C {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = e
l:
	bj = o + 24
	if bj != bf {
		o = bj
		goto aw
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if af == 0 {
		goto ax
	}
	ah = C + 1
	if bg != 0 {
		aj = f
		L = g
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if cu != l0 {
		aj = B
		L = g
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(ai) < uint32(g) {
		goto ay
	}
	bk = g
az:
	if uint32(ai) < uint32(ah) {
		goto aA
	}
	bl = bk
aB:
	aj = B
	L = bl
m:
	if uint32(ag) < 12 {
		N = g
		q = L
		goto d
	}
	D = L
	p = aj
aC:
	cv = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == cv {
		goto aD
	}
	E = D
aE:
	cw = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if l0 == cw {
		goto aF
	}
	am = E
aG:
	bq = p + 24
	if bq != bf {
		D = am
		p = bq
		goto aC
	}
	N = g
	q = am
d:
	if uint32(q) <= uint32(z) {
		C = q
		goto au
	}
	bs = N
	bt = q
aH:
	bu = i + 24
	an = bs
	bv = bt
	ao = e + 1
	goto G
at:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bs = cl
	bt = A
	goto aH
av:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = br
	q = br
	goto d
ax:
	N = g
	q = g
	goto d
ay:
	bk = ai
	goto az
aA:
	bl = g
	goto aB
aD:
	ak = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if uint32(ak) < uint32(D) {
		goto aI
	}
	bm = D
aJ:
	if uint32(ak) < uint32(ah) {
		goto aK
	}
	bn = bm
aL:
	E = bn
	goto aE
aI:
	bm = ak
	goto aJ
aK:
	bn = D
	goto aL
aF:
	al = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if uint32(al) < uint32(E) {
		goto aM
	}
	bo = E
aN:
	if uint32(al) < uint32(ah) {
		goto aO
	}
	bp = bo
aP:
	am = bp
	goto aG
aM:
	bo = al
	goto aN
aO:
	bp = E
	goto aP
I:
	cz = *(*int32)(unsafe.Add(a, uint32(r)))
	if cz != l0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if cA != u {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
n:
	bA = r + 12
	goto J
}
func Fn12376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, dy, F, bG, dz, Q, bH, dA, bI, k, f, v, dB, e, i, dC int32
	var bJ, bK, dD, bL, aw, dE, B, bM, bN, R, S, T, dF, U, dG, bO int32
	var bP, bQ, bR, ax, bS, bT, bU, ay, bV, bW, bX, bY, V, az, bZ, aA int32
	var b0, b1, b2, aB, b3, b4, aC, aD, aE, b5, b6, aF, aG, aH, b7, dH int32
	var dI, dJ, o, dK, dL, dM, dN, dO, dP, dQ, dR, G, W, X, dS, Y int32
	var dT, b8, b9, ca, cb, aI, cc, cd, ce, aJ, cf, cg, ch, ci, Z, aK int32
	var cj, aL, ck, cl, cm, aM, cn, co, aN, aO, aP, cp, cq, aQ, aR, aS int32
	var cr, dU, dV, dW, s, dX, dY, aT, dZ, d0, cs, d1, d2, d3, d, d4 int32
	var ct, d5, d6, d7, cu, d8, d9, ea, g, eb, ec, cv, ed, ee, aU, ef int32
	var eg, eh, cw, ei, ej, ek, aa, el, ab, cx, em, en, c, eo, ep, w int32
	var eq, j, aV, er, b, es, et, aW, eu, cy, p, C, ev, aX, ew, cz int32
	var h, x, y, ex, aY, aZ, a0, cA, ey, cB, H, a1, ez, a2, a3, a4 int32
	var cC, eA, cD, I, ac, eB, a5, ad, eC, eD, cE, eE, eF, a6, eG, a7 int32
	var a8, a9, cF, eH, cG, J, eI, ba, eJ, bb, bc, bd, cH, eK, cI, K int32
	var ae, eL, be, af, eM, eN, cJ, eO, eP, L, cK, l, cL, q, eQ, r int32
	var eR, eS, eT, eU, bf, eV, eW, eX, N, eY, cM, ag, ah, ai, eZ, aj int32
	var e0, cN, cO, cP, cQ, bg, cR, cS, cT, bh, cU, cV, cW, cX, ak, bi int32
	var cY, bj, cZ, c0, c1, bk, c2, c3, bl, bm, bn, c4, c5, bo, bp, bq int32
	var c6, e1, e2, e3, t, al, am, br, bs, c7, e4, c8, O, e5, c9, an int32
	var e6, e7, n, da, ao, ap, aq, e8, ar, e9, db, dc, dd, de, bt, df int32
	var dg, dh, bu, di, dj, dk, dl, as, bv, dm, bw, dn, do, dp, bx, dq int32
	var dr, by, bz, bA, ds, dt, bB, bC, bD, du, fa, fb, fc, u, at, au int32
	var bE, bF, dv, fd, dw, P, fe, dx, av, ff, fg, D, fh, fi, fj, z int32
	var fk int32
	var A int64
	_, _, _, _, _, _, _ = dZ, eC, eE, eM, eO, e6, ff
	E = 0
	dy = m.G0
	F = dy - 16
	m.G0 = F
	if l0 == E {
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bG == 0 {
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch dz - 1 {
	case 0:
		bI = 44
		goto w
	case 1:
		goto G
	default:
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(F))) = l1
	bH = 1
	Fn12326(m, l0, bH, bH, 3, l1, Q, Q, Q, 9304537, F)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
c:
	m.G0 = F + 16
	return
w:
	k = l0 + 108
	f = *(*int32)(unsafe.Add(a, uint32(bI+bG)))
	v = 0
	dB = m.G0
	e = dB - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	if f == v {
		c = v
		goto d
	}
	if l1 == 0 {
		c = v
		goto d
	}
	switch l2 - 1 {
	case 0, 1:
		goto H
	case 2, 3:
		goto I
	default:
		c = v
	}
d:
	m.G0 = e + 16
	if c == 0 {
		goto J
	}
K:
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if eo == 0 {
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ep == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w == 0 {
		goto c
	}
	eq = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if eq == 0 {
		goto c
	}
	j = l0 + 108
	aV = 0
	er = m.G0
	b = er - 96
	m.G0 = b
	if w == aV {
		z = aV
		goto e
	}
	es = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if es == 0 {
		goto L
	}
M:
	if c == 0 {
		goto N
	}
	aW = 1
	eu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if eu != 3 {
		q = aW
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cy == 0 {
		q = aW
		goto j
	}
	p = cy
	C = aW
O:
	ev = *(*int32)(unsafe.Add(a, uint32(p)))
	if ev != 4 {
		q = C
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aX == 0 {
		q = C
		goto j
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aX)))
	if ew != 2 {
		l = C
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cz == 0 {
		l = C
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	x = cz
	y = C
P:
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	if ex == 2 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if a6 == 0 {
		l = y
		goto b
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if eG != 2 {
		l = y
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if a7 == h {
		goto R
	}
	if a7 == 0 {
		goto S
	}
	if h == 0 {
		goto T
	}
	a8 = a7
	a9 = h
U:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cF != eH {
		goto V
	}
	cG = 1
	if cF != 0 {
		a8 = a8 + cG
		a9 = a9 + cG
		goto U
	}
	J = 1
k:
	if J == 0 {
		L = y
		goto v
	}
	eI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(eI)+24))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(eJ)+24))
	if ba == bb {
		goto W
	}
	if ba == 0 {
		goto X
	}
	if bb == 0 {
		goto Y
	}
	bc = ba
	bd = bb
Z:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cH != eK {
		goto aa
	}
	cI = 1
	if cH != 0 {
		bc = bc + cI
		bd = bd + cI
		goto Z
	}
	K = 1
l:
	if K == 0 {
		L = y
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	be = *(*int32)(unsafe.Add(a, uint32(eL)+24))
	if be == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
	cJ = 0
	eO = Fn12533(m, j, c, 503, 2, ae, be, h, cJ, 9308331, b+80)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	L = cJ
v:
	cK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if cK != 0 {
		x = cK
		y = L
		goto P
	}
	l = L
b:
	cL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if cL != 0 {
		p = cL
		C = l
		goto O
	}
	q = l
j:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = Fn12400(m, eQ, b+92)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if r == 0 {
		goto ac
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if cM == 0 {
		n = q
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(cM)+40))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ai = 0
	eZ = m.G0
	aj = eZ - 16
	m.G0 = aj
	if ag == ai {
		t = ai
		goto m
	}
	if r == 0 {
		t = ai
		goto m
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if e0 == 0 {
		t = ai
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	cO = base.I32_rotl(cN, int32(15))
	cP = cN ^ 15104
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cQ != 0 {
		goto ad
	}
	cW = cO
	cX = cP
ae:
	ak = cX * 9
	bi = base.I32_rotl(cW+ak, int32(7)) * 5
	if ah == 0 {
		bl = bi
		bm = ak
		goto x
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cY == 0 {
		bl = bi
		bm = ak
		goto x
	}
	bj = ah + 1
	cZ = cY
	c0 = bi
	c1 = ak
af:
	bk = (c1 + cZ&255) * 9
	c2 = base.I32_rotl(bk+c0, int32(7)) * 5
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if c3 != 0 {
		bj = bj + 1
		cZ = c3
		c0 = c2
		c1 = bk
		goto af
	}
	bl = c2
	bm = bk
x:
	bn = 0
	c4 = bm * 9
	c5 = 5
	bo = base.I32_rotl(bl+c4, int32(7)) * c5
	bp = bo ^ c4 + base.I32_rotl(bo, int32(14))
	bq = bp ^ bo + base.I32_rotl(bp, int32(26))
	c6 = bq ^ bp + base.I32_rotl(bq, c5)
	e1 = Fn12225(m, ag, r, ah, bn, c6^bq+base.I32_rotl(c6, int32(24)), aj+12)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if e2 == bn {
		t = bn
		goto m
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e1)+16))
	t = e3
m:
	m.G0 = aj + 16
	if t == 0 {
		n = q
		goto h
	}
	if c == t {
		n = q
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)+48))
	am = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if al != am {
		goto ag
	}
ah:
	e5 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if e5 == 0 {
		n = q
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c9
	an = 0
	e6 = Fn12533(m, j, c, 509, 2, c9, an, an, an, 9309728, b+16)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	n = an
h:
	da = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if da == 0 {
		D = n
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(da)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aq = 0
	e8 = m.G0
	ar = e8 - 16
	m.G0 = ar
	if ao == aq {
		u = aq
		goto n
	}
	if r == 0 {
		u = aq
		goto n
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if e9 == 0 {
		u = aq
		goto n
	}
	db = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	dc = base.I32_rotl(db, int32(15))
	dd = db ^ 15104
	de = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if de != 0 {
		goto ai
	}
	dk = dc
	dl = dd
aj:
	as = dl * 9
	bv = base.I32_rotl(dk+as, int32(7)) * 5
	if ap == 0 {
		by = bv
		bz = as
		goto y
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if dm == 0 {
		by = bv
		bz = as
		goto y
	}
	bw = ap + 1
	dn = dm
	do = bv
	dp = as
ak:
	bx = (dp + dn&255) * 9
	dq = base.I32_rotl(bx+do, int32(7)) * 5
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if dr != 0 {
		bw = bw + 1
		dn = dr
		do = dq
		dp = bx
		goto ak
	}
	by = dq
	bz = bx
y:
	bA = 0
	ds = bz * 9
	dt = 5
	bB = base.I32_rotl(by+ds, int32(7)) * dt
	bC = bB ^ ds + base.I32_rotl(bB, int32(14))
	bD = bC ^ bB + base.I32_rotl(bC, int32(26))
	du = bD ^ bC + base.I32_rotl(bD, dt)
	fa = Fn12225(m, ao, r, ap, bA, du^bD+base.I32_rotl(du, int32(24)), ar+12)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if fb == bA {
		u = bA
		goto n
	}
	fc = *(*int32)(unsafe.Add(a, uint32(fa)+16))
	u = fc
n:
	m.G0 = ar + 16
	if u == 0 {
		D = n
		goto i
	}
	if c == u {
		D = n
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+48))
	au = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if at != au {
		goto al
	}
am:
	fe = *(*int32)(unsafe.Add(a, uint32(u)+36))
	if fe == 0 {
		D = n
		goto i
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = dx
	av = 0
	ff = Fn12533(m, j, c, 509, 2, dx, av, av, av, 9309728, b)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	D = av
i:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fi = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[fi].(func(*base.Module, int32))(m, fh)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	z = D
e:
	m.G0 = b + 96
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = fk & z
	goto c
G:
	bI = 48
	goto w
a:
	return
z:
	i = Fn12400(m, l1, e+12)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if i == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if bJ == 0 {
		goto an
	}
	B = bJ
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bM == 0 {
		G = E
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+44))
	if bN == 0 {
		G = E
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(bN)+40))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = 0
	dF = m.G0
	U = dF - 16
	m.G0 = U
	if R == T {
		o = T
		goto p
	}
	if i == 0 {
		o = T
		goto p
	}
	dG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if dG == 0 {
		o = T
		goto p
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bP = base.I32_rotl(bO, int32(15))
	bQ = bO ^ 15104
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bR != 0 {
		goto ap
	}
	bX = bP
	bY = bQ
aq:
	V = bY * 9
	az = base.I32_rotl(bX+V, int32(7)) * 5
	if S == 0 {
		aC = az
		aD = V
		goto A
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bZ == 0 {
		aC = az
		aD = V
		goto A
	}
	aA = S + 1
	b0 = bZ
	b1 = az
	b2 = V
ar:
	aB = (b2 + b0&255) * 9
	b3 = base.I32_rotl(aB+b1, int32(7)) * 5
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if b4 != 0 {
		aA = aA + 1
		b0 = b4
		b1 = b3
		b2 = aB
		goto ar
	}
	aC = b3
	aD = aB
A:
	aE = 0
	b5 = aD * 9
	b6 = 5
	aF = base.I32_rotl(aC+b5, int32(7)) * b6
	aG = aF ^ b5 + base.I32_rotl(aF, int32(14))
	aH = aG ^ aF + base.I32_rotl(aG, int32(26))
	b7 = aH ^ aG + base.I32_rotl(aH, b6)
	dH = Fn12225(m, R, i, S, aE, b7^aH+base.I32_rotl(b7, int32(24)), U+12)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if dI == aE {
		o = aE
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	o = dJ
p:
	m.G0 = U + 16
	if o == 0 {
		G = E
		goto o
	}
	dK = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if dK != 0 {
		G = E
		goto o
	}
	dL = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+44))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+40))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn12240(m, dO, i, dP)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn12537(m, o)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	G = dL
o:
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = 0
	dS = m.G0
	Y = dS - 16
	m.G0 = Y
	if B == X {
		s = X
		goto q
	}
	if i == 0 {
		s = X
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if dT == 0 {
		s = X
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	b9 = base.I32_rotl(b8, int32(15))
	ca = b8 ^ 15104
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if cb != 0 {
		goto as
	}
	ch = b9
	ci = ca
at:
	Z = ci * 9
	aK = base.I32_rotl(ch+Z, int32(7)) * 5
	if W == 0 {
		aN = aK
		aO = Z
		goto B
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cj == 0 {
		aN = aK
		aO = Z
		goto B
	}
	aL = W + 1
	ck = cj
	cl = aK
	cm = Z
au:
	aM = (cm + ck&255) * 9
	cn = base.I32_rotl(aM+cl, int32(7)) * 5
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if co != 0 {
		aL = aL + 1
		ck = co
		cl = cn
		cm = aM
		goto au
	}
	aN = cn
	aO = aM
B:
	aP = 0
	cp = aO * 9
	cq = 5
	aQ = base.I32_rotl(aN+cp, int32(7)) * cq
	aR = aQ ^ cp + base.I32_rotl(aQ, int32(14))
	aS = aR ^ aQ + base.I32_rotl(aR, int32(26))
	cr = aS ^ aR + base.I32_rotl(aS, cq)
	dU = Fn12225(m, B, i, W, aP, cr^aS+base.I32_rotl(cr, int32(24)), Y+12)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if dV == aP {
		s = aP
		goto q
	}
	dW = *(*int32)(unsafe.Add(a, uint32(dU)+16))
	s = dW
q:
	m.G0 = Y + 16
	if s != 0 {
		goto av
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[31]))
	d = m.T0[d3].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 15
	ct = Fn12622(m, i)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ct
	if ct == 0 {
		goto aw
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cu
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	d8 = Fn12226(m, B, i, cu, d)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 <= 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = G
	g = d
C:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l2
	if l3 == 0 {
		goto D
	}
	if k == 0 {
		goto E
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if eb&2 == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = l3
D:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	ee = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ee
	aU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aU == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	ab = g
F:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cx == 0 {
		c = ab
		goto d
	}
	em = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[em].(func(*base.Module, int32))(m, cx)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	c = ab
	goto d
I:
	if l3 == 0 {
		c = v
		goto d
	}
	goto z
H:
	if l3 == 0 {
		goto z
	}
	c = v
	goto d
g:
	ab = 0
	goto F
f:
	if k != 0 {
		goto az
	}
	aa = 0
	Fn12202(m, aa, aa, aa, 23, aa)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto g
an:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bK != 0 {
		goto aA
	}
	bL = 0
aB:
	aw = Fn12219(m, 0, bL)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if aw == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aw
	B = aw
	goto ao
aA:
	dD = *(*int32)(unsafe.Add(a, uint32(bK)+80))
	bL = dD
	goto aB
ap:
	ax = i + 1
	bS = bR
	bT = bP
	bU = bQ
aC:
	ay = (bU + bS&255) * 9
	bV = base.I32_rotl(ay+bT, int32(7)) * 5
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bW != 0 {
		ax = ax + 1
		bS = bW
		bT = bV
		bU = ay
		goto aC
	}
	bX = bV
	bY = ay
	goto aq
as:
	aI = i + 1
	cc = cb
	cd = b9
	ce = ca
aD:
	aJ = (ce + cc&255) * 9
	cf = base.I32_rotl(aJ+cd, int32(7)) * 5
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if cg != 0 {
		aI = aI + 1
		cc = cg
		cd = cf
		ce = aJ
		goto aD
	}
	ch = cf
	ci = aJ
	goto at
av:
	dX = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if dX != 0 {
		goto aE
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cs == 0 {
		g = s
		goto C
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[d1].(func(*base.Module, int32))(m, cs)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	g = s
	goto C
aE:
	if k == 0 {
		goto g
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if dY&4 == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	aT = 0
	dZ = Fn12533(m, k, f, 509, 2, l1, aT, aT, aT, 9309728, e)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto g
aw:
	d6 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.T0[d6].(func(*base.Module, int32))(m, d)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto f
ax:
	Fn12537(m, d)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto f
E:
	ec = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cv = Fn12536(m, ec, l3)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = cv
	if cv == 0 {
		goto f
	}
	goto D
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	ab = g
	goto F
az:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if ef&2 != 0 {
		goto aF
	}
	cw = 0
	ei = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn12202(m, cw, ei, ej, 23, cw)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto g
aF:
	eg = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn12324(m, eg)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto K
L:
	et = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if et == 0 {
		z = aV
		goto e
	}
	goto M
N:
	z = 1
	goto e
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aY == h {
		goto aG
	}
	if aY == 0 {
		goto aH
	}
	if h == 0 {
		goto aI
	}
	aZ = aY
	a0 = h
aJ:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if cA != ey {
		goto aK
	}
	cB = 1
	if cA != 0 {
		aZ = aZ + cB
		a0 = a0 + cB
		goto aJ
	}
	H = 1
r:
	if H == 0 {
		l = y
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ez)+24))
	if a1 == a2 {
		goto aL
	}
	if a1 == 0 {
		goto aM
	}
	if a2 == 0 {
		goto aN
	}
	a3 = a1
	a4 = a2
aO:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if cC != eA {
		goto aP
	}
	cD = 1
	if cC != 0 {
		a3 = a3 + cD
		a4 = a4 + cD
		goto aO
	}
	I = 1
s:
	if I == 0 {
		l = y
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(eB)+24))
	if a5 == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	cE = 0
	eE = Fn12533(m, j, c, 503, 2, ac, a5, h, cE, 9308383, b+48)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	l = cE
	goto b
aG:
	H = 1
	goto r
aH:
	H = 0
	goto r
aI:
	H = 0
	goto r
aK:
	H = 0
	goto r
aL:
	I = 1
	goto s
aM:
	I = 0
	goto s
aN:
	I = 0
	goto s
aP:
	I = 0
	goto s
aQ:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	eC = Fn12533(m, j, c, 503, 2, ac, h, ad, ad, 9310670, b+32)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	l = ad
	goto b
R:
	J = 1
	goto k
S:
	J = 0
	goto k
T:
	J = 0
	goto k
V:
	J = 0
	goto k
W:
	K = 1
	goto l
X:
	K = 0
	goto l
Y:
	K = 0
	goto l
aa:
	K = 0
	goto l
ab:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	eM = Fn12533(m, j, c, 503, 2, ae, h, af, af, 9310070, b - -64)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	L = af
	goto v
ac:
	if j != 0 {
		goto aR
	}
	N = 0
	Fn12202(m, N, N, N, 23, N)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	z = N
	goto e
aR:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if eS&2 != 0 {
		goto aS
	}
	bf = 0
	eV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn12202(m, bf, eV, eW, 23, bf)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	z = bf
	goto e
aS:
	eT = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn12324(m, eT)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	z = 0
	goto e
ad:
	bg = r + 1
	cR = cQ
	cS = cO
	cT = cP
aT:
	bh = (cT + cR&255) * 9
	cU = base.I32_rotl(bh+cS, int32(7)) * 5
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if cV != 0 {
		bg = bg + 1
		cR = cV
		cS = cU
		cT = bh
		goto aT
	}
	cW = cU
	cX = bh
	goto ae
ag:
	if al == am {
		goto aU
	}
	if al == 0 {
		goto aV
	}
	if am == 0 {
		goto aW
	}
	br = al
	bs = am
aX:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if c7 != e4 {
		goto aY
	}
	c8 = 1
	if c7 != 0 {
		br = br + c8
		bs = bs + c8
		goto aX
	}
	O = 1
t:
	if O == 0 {
		n = q
		goto h
	}
	goto ah
aU:
	O = 1
	goto t
aV:
	O = 0
	goto t
aW:
	O = 0
	goto t
aY:
	O = 0
	goto t
ai:
	bt = r + 1
	df = de
	dg = dc
	dh = dd
aZ:
	bu = (dh + df&255) * 9
	di = base.I32_rotl(bu+dg, int32(7)) * 5
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if dj != 0 {
		bt = bt + 1
		df = dj
		dg = di
		dh = bu
		goto aZ
	}
	dk = di
	dl = bu
	goto aj
al:
	if at == au {
		goto a0
	}
	if at == 0 {
		goto a1
	}
	if au == 0 {
		goto a2
	}
	bE = at
	bF = au
a3:
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if dv != fd {
		goto a4
	}
	dw = 1
	if dv != 0 {
		bE = bE + dw
		bF = bF + dw
		goto a3
	}
	P = 1
u:
	if P == 0 {
		D = n
		goto i
	}
	goto am
a0:
	P = 1
	goto u
a1:
	P = 0
	goto u
a2:
	P = 0
	goto u
a4:
	P = 0
	goto u
}
func Fn13283(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var jE, c3, c4, c5, jF, c6, aS, ad, c7, jG, c8, c9, da, bw, jH, aT int32
	var db, aU, w, dc, aV, aW, jI, dd, de, df, jJ, dg, jK, jL, dh, di int32
	var jM, dj, bx, aX, dk, dl, jN, dm, jO, jP, dn, jQ, by, jR, do, ae int32
	var jS, dp, jT, dq, jU, jV, dr, jW, jX, jY, jZ, j0, j1, j2, ds, j3 int32
	var j4, j5, dt, j6, j7, j8, D, c, du, dv, dw, j9, ka, dx, kb, kc int32
	var dy, dz, kd, ke, kf, kg, dA, dB, dC, x, kh, ki, kj, kk, kl, km int32
	var dD, kn, K, ko, kp, kq, kr, ks, af, kt, ku, kv, W, u, f, aY int32
	var e, kw, kx, ky, dE, ag, ah, kz, bz, bA, dF, dG, dH, bB, dI, dJ int32
	var dK, dL, dM, bC, q, kA, dN, kB, dO, kC, dP, kD, dQ, kE, dR, kF int32
	var dS, kG, dT, kH, dU, kI, dV, kJ, dW, kK, dX, kL, dY, kM, dZ, kN int32
	var d0, kO, d1, kP, bD, d2, d3, d4, aZ, a0, d5, bE, ai, d6, d7, d8 int32
	var d9, o, ea, eb, ec, kQ, ed, kR, ee, kS, ef, kT, eg, kU, eh, kV int32
	var ei, kW, ej, kX, ek, kY, el, kZ, em, k0, en, k1, eo, k2, ep, k3 int32
	var eq, k4, er, es, k5, a1, bF, et, eu, a2, bG, aA, bH, bI, ev, ew int32
	var ex, bJ, ey, ez, eA, bK, eB, eC, k6, bL, eD, eE, eF, eG, bM, bN int32
	var eH, aj, eI, eJ, k7, eK, k8, eL, k9, eM, la, bO, eN, eO, eP, aB int32
	var bP, eQ, lb, eR, eS, bQ, eT, eU, eV, bR, eW, eX, lc, bS, eY, eZ int32
	var e0, e1, bT, bU, e2, ak, e3, e4, ld, e5, le, e6, lf, e7, lg, bV int32
	var e8, e9, fa, bW, bX, fb, lh, li, fc, fd, fe, bY, lj, E, a3, lk int32
	var ll, bZ, ff, fg, fh, lm, b0, ln, b1, fi, fj, lo, lp, b2, fk, fl int32
	var fm, lq, lr, fn, X, al, am, b3, fo, fp, Y, fq, fr, fs, ft, fu int32
	var ls, a4, aC, s, lt, aD, lu, aE, lv, aF, aG, lw, fv, lx, a5, ly int32
	var lz, lA, lB, fw, lC, a6, lD, lE, lF, lG, fx, lH, a7, lI, lJ, lK int32
	var lL, fy, lM, a8, lN, lO, lP, lQ, fz, fA, fB, Z, fC, fD, fE, fF int32
	var fG, lR, lS, lT, lU, lV, fH, g, h, i, lW, fI, lX, fJ, lY, fK int32
	var lZ, fL, l2, fM, l3, fN, l4, fO, l5, fP, l6, fQ, l7, fR, l8, fS int32
	var l9, fT, ma, fU, mb, fV, mc, fW, md, fX, me, fY, mf, fZ, mg, f0 int32
	var mh, b4, a9, b5, y, f1, b6, mi, L, F, mj, z, f2, mk, ml, f3 int32
	var mm, mn, f4, mo, mp, f5, mq, mr, f6, ms, mt, f7, mu, mv, f8, f9 int32
	var mw, mx, ga, gb, b7, N, O, ba, my, mz, b8, mA, gc, mB, b9, mC int32
	var mD, ca, mE, mF, cb, mG, mH, cc, mI, mJ, cd, mK, mL, P, gd, mM int32
	var mN, ge, mO, an, gf, mP, mQ, mR, ao, aH, gg, mS, Q, ap, mT, mU int32
	var ce, mV, cf, cg, gh, gi, bb, mW, ch, mX, mY, mZ, m0, gj, m1, gk int32
	var gl, gm, ci, R, m2, m3, m4, m5, m6, bc, m7, m8, gn, bd, cj, gp int32
	var gq, m9, gr, be, na, aI, aJ, v, ck, b, nb, n, nc, nd, ne, gs int32
	var aq, ar, nf, cl, cm, gt, gu, gv, cn, gw, gx, gy, gz, gA, co, r int32
	var ng, gB, nh, gC, ni, gD, nj, gE, nk, gF, nl, gG, nm, gH, nn, gI int32
	var no, gJ, np, gK, nq, gL, nr, gM, ns, gN, nt, gO, nu, gP, nv, cp int32
	var gQ, gR, gS, bf, bg, gT, cq, as, gU, gV, gW, gX, p, gY, gZ, g0 int32
	var nw, g1, nx, g2, ny, g3, nz, g4, nA, g5, nB, g6, nC, g7, nD, g8 int32
	var nE, g9, nF, ha, nG, hb, nH, hc, nI, hd, nJ, he, nK, hf, hg, nL int32
	var bh, cr, hh, hi, bi, cs, aK, ct, cu, hj, hk, hl, cv, hm, hn, ho int32
	var cw, hp, hq, nM, cx, hr, hs, ht, hu, cy, cz, hv, at, hw, hx, nN int32
	var hy, nO, hz, nP, hA, nQ, cA, hB, hC, hD, aL, cB, hE, nR, hF, hG int32
	var cC, hH, hI, hJ, cD, hK, hL, nS, cE, hM, hN, hO, hP, cF, cG, hQ int32
	var au, hR, hS, nT, hT, nU, hU, nV, hV, nW, cH, hW, hX, hY, cI, cJ int32
	var hZ, nX, nY, h0, h1, h2, cK, nZ, G, bj, n0, n1, cL, h3, h4, h5 int32
	var n2, cM, n3, cN, h6, h7, n4, n5, cO, h8, h9, ia, n6, n7, ib, aa int32
	var av, aw, cP, ic, id, ab, ie, ig, ih, ii, ij, n8, bk, aM, t, n9 int32
	var aN, oa, aO, ob, aP, aQ, oc, ik, od, bl, oe, of, og, oh, il, oi int32
	var bm, oj, ok, ol, om, im, on, bn, oo, op, oq, or, in, os, bo, ot int32
	var ou, ov, ow, io, ip, iq, ac, ir, is, it, iu, iv, ox, oy, oz, oA int32
	var oB, iw, j, k, l, oC, ix, oD, iy, oE, iz, oF, iA, oG, iB, oH int32
	var iC, oI, iD, oJ, iE, oK, iF, oL, iG, oM, iH, oN, iI, oO, iJ, oP int32
	var iK, oQ, iL, oR, iM, oS, iN, oT, iO, oU, iP, oV, cQ, bp, cR, A int32
	var iQ, cS, oW, S, H, oX, B, iR, oY, oZ, iS, o0, o1, iT, o2, o3 int32
	var iU, o4, o5, iV, o6, o7, iW, o8, o9, iX, iY, pa, pb, iZ, i0, cT int32
	var T, U, bq, pc, pd, cU, pe, i1, pf, cV, pg, ph, cW, pi, pj, cX int32
	var pk, pl, cY, pm, pn, cZ, po, pp, V, i2, pq, pr, ps, i3, pt, i4 int32
	var i5, i6, aR, pu, c0, br, i7, pv, pw, i8, ax, i9, ja, bs, px, py int32
	var I, jb, pz, pA, ay, pB, bt, pC, jc, jd, je, pD, jf, pE, pF, jg int32
	var jh, pG, ji, c1, bu, jj, jk, pH, jl, pI, pJ, jm, pK, c2, pL, jn int32
	var az, pM, jo, pN, jp, pO, jq, pP, jr, js, pQ, pR, pS, pT, pU, pV int32
	var J, d, jt, ju, jv, pW, pX, jw, pY, pZ, jx, jy, p0, p1, p2, p3 int32
	var jz, jA, jB, C, p4, p5, p6, p7, p8, p9, jC, qa, jD, bv int32
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c3 = jE - 5
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(c3) < uint32(c4) {
		goto H
	}
	c5 = c4
I:
	jF = *(*int32)(unsafe.Add(a, uint32(l0)))
	c6 = *(*int32)(unsafe.Add(a, uint32(jF)+4))
J:
	aS = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	c8 = int32(uint32(jG+42) >> 3)
	if uint32(c7) < uint32(c8) {
		ao = ad
		aH = aS
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bw = c9 - da
	jH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aT = bw + jH
	db = c7 - c8
	if uint32(aT) < uint32(db) {
		goto K
	}
	aU = db
L:
	if 65535 <= uint32(aU) {
		goto M
	}
	w = aU
N:
	if uint32(w) < uint32(c5) {
		goto O
	}
P:
	dc = 0
	aV = base.B2i32(l1 == 4) & base.B2i32(aT == w)
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	if 14 <= aW {
		goto Q
	}
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	dj = int32(int64(jM) | int64(aV<<(uint(aW)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = uint16(dj)
	bx = dj
	aX = aW + 3
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = aX
	if 9 <= aX {
		goto S
	}
	if aX <= 0 {
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dn + 1
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(dn+jQ))) = uint8(bx)
j:
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = uint16(by)
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = by
	do = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = do + ae
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = (jR-ae)&7 + ae
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(do+jS))) = uint8(dc)
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dp + ae
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(dp+jT))) = uint8(by)
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dq + ae
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jV = 65535
	*(*uint8)(unsafe.Add(a, uint32(dq+jU))) = uint8(jV)
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dr + ae
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jX = 255
	*(*uint8)(unsafe.Add(a, uint32(dr+jW))) = uint8(jX)
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jY + dc
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(jZ+j0-4))) = uint8(w)
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ds = 8
	j3 = int32(uint32(w) >> (uint(ds) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j1+j2-3))) = uint8(j3)
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dt = w ^ -1
	*(*uint8)(unsafe.Add(a, uint32(j4+j5-2))) = uint8(dt)
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j8 = int32(uint32(dt) >> (uint(ds) % 32))
	*(*uint8)(unsafe.Add(a, uint32(j6+j7-1))) = uint8(j8)
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(D)+28))
	du = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	if du == 16 {
		goto T
	}
	if du < 8 {
		goto U
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dz + 1
	kd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(dz+kd))) = uint8(ke)
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = uint16(kf)
	kg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	dA = kg - 8
V:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = dA
U:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if uint32(dB) < uint32(dC) {
		goto W
	}
	x = dC
X:
	if x == 0 {
		goto k
	}
	if x != 0 {
		goto Y
	}
Z:
	kj = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = kj + x
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kk + x
	kl = *(*int32)(unsafe.Add(a, uint32(D)+20))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = kl + x
	km = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = km - x
	dD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dD - x
	if dD != x {
		goto k
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = kn
k:
	if c9 != da {
		goto aa
	}
	W = w
ab:
	if W != 0 {
		goto ac
	}
ad:
	if aV == 0 {
		goto J
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = mR
	aH = 0
c:
	gg = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if gg == c6 {
		goto ae
	}
	Q = c6 - gg
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(ap) <= uint32(Q) {
		goto af
	}
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if uint32(Q) < uint32(mV-cf) {
		ch = cf
		goto l
	}
	cg = cf - ap
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cg
	if cg != 0 {
		goto ag
	}
ah:
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36])))
	if uint32(gi) <= 1 {
		goto ai
	}
aj:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37])))
	if uint32(mW) <= uint32(bb) {
		ch = bb
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = bb
	ch = bb
l:
	if Q != 0 {
		goto ak
	}
al:
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	gj = m0 + Q
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = gj
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37])))
	gl = m1 - gk
	if uint32(Q) < uint32(gl) {
		goto am
	}
	gm = gl
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = gm + gk
	ci = gj
ao:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ci
	R = ci
ap:
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	if uint32(m2) < uint32(R) {
		goto aq
	}
ar:
	if aH != 0 {
		goto as
	}
	jD = 3
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = 8
	bv = jD
f:
	return bv
H:
	c5 = c3
	goto I
K:
	aU = aT
	goto L
M:
	w = 65535
	goto N
O:
	if base.B2i32(l1 != 4)&base.B2i32(aU == 0) != 0 {
		ao = ad
		aH = aS
		goto c
	}
	if aT != w {
		ao = ad
		aH = aS
		goto c
	}
	if l1 == 0 {
		ao = ad
		aH = aS
		goto c
	}
	goto P
Q:
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	dd = int32(int64(jI) | int64(aV<<(uint(aW)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = uint16(dd)
	de = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	df = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = de + df
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(de+jJ))) = uint8(dd)
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dg + df
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(dg+jK))) = uint8(jL)
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	di = int32(uint32(aV&65535) >> (uint(16-dh) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = uint16(di)
	bx = di
	aX = dh - 13
	goto R
S:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dk + dl
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(dk+jN))) = uint8(bx)
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dm + dl
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(dm+jO))) = uint8(jP)
	goto j
T:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dv + dw
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(dv+j9))) = uint8(ka)
	dx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dx + dw
	kb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(dx+kb))) = uint8(kc)
	dy = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = uint16(dy)
	dA = dy
	goto V
W:
	x = dB
	goto X
Y:
	kh = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, kh, ki, x)
	goto Z
aa:
	if uint32(bw) < uint32(w) {
		goto au
	}
	K = w
av:
	if K != 0 {
		goto aw
	}
ax:
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ks + K
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	kt = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = kt + K
	ku = *(*int32)(unsafe.Add(a, uint32(af)+16))
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = ku - K
	kv = *(*int32)(unsafe.Add(a, uint32(af)+20))
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = kv + K
	W = w - K
	goto ab
au:
	K = bw
	goto av
aw:
	ko = *(*int32)(unsafe.Add(a, uint32(l0)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+12))
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, kp, kq+kr, K)
	goto ax
ac:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if aY != 0 {
		goto ay
	}
	an = u
	gf = f
az:
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = W + gf
	mP = *(*int32)(unsafe.Add(a, uint32(an)+16))
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = mP - W
	mQ = *(*int32)(unsafe.Add(a, uint32(an)+20))
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = mQ + W
	goto ad
ay:
	if uint32(aY) < uint32(W) {
		goto aA
	}
	e = W
aB:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aY - e
	if e != 0 {
		goto aC
	}
aD:
	kx = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+24))
	switch ky - 1 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
m:
	mM = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = mM + e
	mN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = mN + e
	ge = *(*int32)(unsafe.Add(a, uint32(l0)))
	mO = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	an = ge
	gf = mO
	goto az
aA:
	e = aY
	goto aB
aC:
	kw = *(*int32)(unsafe.Add(a, uint32(u)))
	base.MemoryCopy(m, f, kw, e)
	goto aD
aF:
	lj = *(*int32)(unsafe.Add(a, uint32(u)+48))
	E = 0
	if f == E {
		goto aG
	}
	a3 = lj ^ -1
	if 23 <= uint32(e) {
		goto aH
	}
	b4 = f
	a9 = e
	b5 = a3
aI:
	if 8 <= uint32(a9) {
		goto aJ
	}
	N = b4
	O = a9
	ba = b5
aK:
	if O == 0 {
		P = ba
		goto a
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	mz = *(*int32)(unsafe.Add(a, uint32((my^ba)&255<<2)+uint32(_consts[39])))
	b8 = mz ^ int32(uint32(ba)>>8)
	if O == 1 {
		P = b8
		goto a
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	gc = 2
	mB = *(*int32)(unsafe.Add(a, uint32((mA^b8)&255<<(uint(gc)%32))+uint32(_consts[39])))
	b9 = mB ^ int32(uint32(b8)>>8)
	if O == gc {
		P = b9
		goto a
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	mD = *(*int32)(unsafe.Add(a, uint32((mC^b9)&255<<2)+uint32(_consts[39])))
	ca = mD ^ int32(uint32(b9)>>8)
	if O == 3 {
		P = ca
		goto a
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(N)+3)))
	mF = *(*int32)(unsafe.Add(a, uint32((mE^ca)&255<<2)+uint32(_consts[39])))
	cb = mF ^ int32(uint32(ca)>>8)
	if O == 4 {
		P = cb
		goto a
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	mH = *(*int32)(unsafe.Add(a, uint32((mG^cb)&255<<2)+uint32(_consts[39])))
	cc = mH ^ int32(uint32(cb)>>8)
	if O == 5 {
		P = cc
		goto a
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(N)+5)))
	mJ = *(*int32)(unsafe.Add(a, uint32((mI^cc)&255<<2)+uint32(_consts[39])))
	cd = mJ ^ int32(uint32(cc)>>8)
	if O == 6 {
		P = cd
		goto a
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(N)+6)))
	mL = *(*int32)(unsafe.Add(a, uint32((mK^cd)&255<<2)+uint32(_consts[39])))
	P = mL ^ int32(uint32(cd)>>8)
a:
	gd = P ^ -1
aL:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = gd
	goto m
aE:
	dE = *(*int32)(unsafe.Add(a, uint32(u)+48))
	ag = dE & 65535
	ah = int32(uint32(dE) >> 16)
	if e == 1 {
		goto aM
	}
	if f != 0 {
		goto aN
	}
	fe = 1
aO:
	bY = fe
n:
	*(*int32)(unsafe.Add(a, uint32(u)+48)) = bY
	goto m
aM:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bz = ag + kz
	if 65520 < uint32(bz) {
		goto aP
	}
	bA = bz
aQ:
	dF = bA + ah
	dG = dF << 16
	if 65520 < uint32(dF) {
		goto aR
	}
	dH = dG
aS:
	bY = dH | bA
	goto n
aP:
	bA = bz - 65521
	goto aQ
aR:
	dH = dG + 983040
	goto aS
aN:
	if 16 <= uint32(e) {
		goto aT
	}
	if e == 0 {
		aB = ag
		bP = ah
		goto o
	}
	ew = e & 3
	if ew == 0 {
		goto aU
	}
	ex = e
	bJ = f
	ey = ag
	ez = ah
	eA = ew
aV:
	bK = 1
	eB = bJ + bK
	eC = ex - bK
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	bL = ey + k6
	eD = bL + ez
	eE = eA - bK
	if eE != 0 {
		ex = eC
		bJ = eB
		ey = bL
		ez = eD
		eA = eE
		goto aV
	}
	eF = eC
	eG = eB
	bM = bL
	bN = eD
aW:
	if uint32(e) < 4 {
		aB = bM
		bP = bN
		goto o
	}
	eH = eF
	aj = eG
	eI = bM
	eJ = bN
aX:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	eK = eI + k7
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	eL = eK + k8
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(aj+2))))
	eM = eL + k9
	la = int32(*(*uint8)(unsafe.Add(a, uint32(aj+3))))
	bO = eM + la
	eN = bO + (eM + (eL + (eJ + eK)))
	eO = 4
	eP = eH - eO
	if eP != 0 {
		eH = eP
		aj = aj + eO
		eI = bO
		eJ = eN
		goto aX
	}
	aB = bO
	bP = eN
o:
	eQ = 65521
	lb = base.I32_rem_u_s(bP, eQ)
	if 65520 < uint32(aB) {
		goto aY
	}
	eR = aB
aZ:
	bY = lb<<16 | eR
	goto n
p:
	fe = fd<<16 | fc
	goto aO
g:
	fb = 65521
	lh = base.I32_rem_u_s(bX, fb)
	li = base.I32_rem_u_s(bW, fb)
	fc = li
	fd = lh
	goto p
q:
	if uint32(aA) < 4 {
		bW = bT
		bX = bU
		goto g
	}
	e2 = e0
	ak = e1
	e3 = bT
	e4 = bU
a0:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	e5 = e3 + ld
	le = int32(*(*uint8)(unsafe.Add(a, uint32(ak+1))))
	e6 = e5 + le
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(ak+2))))
	e7 = e6 + lf
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(ak+3))))
	bV = e7 + lg
	e8 = bV + (e7 + (e6 + (e4 + e5)))
	e9 = 4
	fa = e2 - e9
	if fa != 0 {
		e2 = fa
		ak = ak + e9
		e3 = bV
		e4 = e8
		goto a0
	}
	bW = bV
	bX = e8
	goto g
a1:
	eS = aA
	bQ = bG
	eT = bH
	eU = bI
	eV = ev
a2:
	bR = 1
	eW = bQ + bR
	eX = eS - bR
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	bS = eT + lc
	eY = bS + eU
	eZ = eV - bR
	if eZ != 0 {
		eS = eX
		bQ = eW
		eT = bS
		eU = eY
		eV = eZ
		goto a2
	}
	e0 = eX
	e1 = eW
	bT = bS
	bU = eY
	goto q
aT:
	if 5552 <= uint32(e) {
		goto a3
	}
	d6 = f
	d7 = e
	d8 = ag
	d9 = ah
a4:
	o = d6
	ea = d7
	eb = d8
	ec = d9
a5:
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ed = eb + kQ
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	ee = ed + kR
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	ef = ee + kS
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	eg = ef + kT
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(o+4))))
	eh = eg + kU
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	ei = eh + kV
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(o+6))))
	ej = ei + kW
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	ek = ej + kX
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	el = ek + kY
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	em = el + kZ
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(o+10))))
	en = em + k0
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(o+11))))
	eo = en + k1
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(o+12))))
	ep = eo + k2
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+13))))
	eq = ep + k3
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+14))))
	er = eq + k4
	es = 15
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+es))))
	a1 = er + k5
	bF = ed + ec + ee + ef + eg + eh + ei + ej + ek + el + em + en + eo + ep + eq + er + a1
	et = 16
	eu = o + et
	a2 = ea - et
	if uint32(es) < uint32(a2) {
		o = eu
		ea = a2
		eb = a1
		ec = bF
		goto a5
	}
	if a2 == 0 {
		bW = a1
		bX = bF
		goto g
	}
	bG = eu
	aA = a2
	bH = a1
	bI = bF
a6:
	ev = aA & 3
	if ev != 0 {
		goto a1
	}
	e0 = aA
	e1 = bG
	bT = bH
	bU = bI
	goto q
a3:
	bB = f
	dI = e
	dJ = ag
	dK = ah
a7:
	dL = dJ
	dM = dK
	bC = 0
a8:
	q = bB + bC
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	dN = dL + kA
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	dO = dN + kB
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	dP = dO + kC
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	dQ = dP + kD
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(q+4))))
	dR = dQ + kE
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	dS = dR + kF
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(q+6))))
	dT = dS + kG
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	dU = dT + kH
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(q+8))))
	dV = dU + kI
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(q+9))))
	dW = dV + kJ
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(q+10))))
	dX = dW + kK
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(q+11))))
	dY = dX + kL
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	dZ = dY + kM
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(q+13))))
	d0 = dZ + kN
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(q+14))))
	d1 = d0 + kO
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(q+15))))
	bD = d1 + kP
	d2 = dN + dM + dO + dP + dQ + dR + dS + dT + dU + dV + dW + dX + dY + dZ + d0 + d1 + bD
	d3 = bC + 16
	if d3 != 5552 {
		dL = bD
		dM = d2
		bC = d3
		goto a8
	}
	d4 = 65521
	aZ = base.I32_rem_u_s(d2, d4)
	a0 = base.I32_rem_u_s(bD, d4)
	d5 = 5552
	bE = bB + d5
	ai = dI - d5
	if 5551 < uint32(ai) {
		bB = bE
		dI = ai
		dJ = a0
		dK = aZ
		goto a7
	}
	if ai == 0 {
		fc = a0
		fd = aZ
		goto p
	}
	if uint32(ai) < 16 {
		bG = bE
		aA = ai
		bH = a0
		bI = aZ
		goto a6
	}
	d6 = bE
	d7 = ai
	d8 = a0
	d9 = aZ
	goto a4
aU:
	eF = e
	eG = f
	bM = ag
	bN = ah
	goto aW
aY:
	eR = aB - eQ
	goto aZ
aG:
	gd = 0
	goto aL
aH:
	if f&3 == 0 {
		X = f
		al = e
		am = a3
		goto d
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ll = *(*int32)(unsafe.Add(a, uint32((lk^a3)&255<<2)+uint32(_consts[39])))
	bZ = ll ^ int32(uint32(a3)>>8)
	ff = 1
	fg = f + ff
	fh = e - ff
	if fh == 0 {
		goto r
	}
	if fg&3 == 0 {
		goto r
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	b0 = 2
	ln = *(*int32)(unsafe.Add(a, uint32((lm^bZ)&255<<(uint(b0)%32))+uint32(_consts[39])))
	b1 = ln ^ int32(uint32(bZ)>>8)
	fi = f + b0
	fj = e - b0
	if fj == 0 {
		goto s
	}
	if fi&3 == 0 {
		goto s
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	lp = *(*int32)(unsafe.Add(a, uint32((lo^b1)&255<<2)+uint32(_consts[39])))
	b2 = lp ^ int32(uint32(b1)>>8)
	fk = 3
	fl = f + fk
	fm = e - fk
	if fm == 0 {
		goto t
	}
	if fl&3 == 0 {
		goto t
	}
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	lr = *(*int32)(unsafe.Add(a, uint32((lq^b2)&255<<2)+uint32(_consts[39])))
	fn = 4
	X = f + fn
	al = e - fn
	am = lr ^ int32(uint32(b2)>>8)
d:
	b3 = base.I32_div_u_s(al, int32(20))
	fo = b3 - 1
	if fo == 0 {
		goto a9
	}
	fp = am
	Y = X
	fq = E
	fr = E
	fs = E
	ft = E
	fu = fo
ba:
	ls = *(*int32)(unsafe.Add(a, uint32(Y)))
	a4 = ls ^ fp
	aC = 22
	s = 1020
	lt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(aC)%32))&s)+uint32(_consts[40])))
	aD = 14
	lu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(aD)%32))&s)+uint32(_consts[41])))
	aE = 6
	lv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a4)>>(uint(aE)%32))&s)+uint32(_consts[42])))
	aF = 255
	aG = 2
	lw = *(*int32)(unsafe.Add(a, uint32(a4&aF<<(uint(aG)%32))+uint32(_consts[43])))
	fv = lt ^ (lu ^ (lv ^ lw))
	lx = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	a5 = lx ^ ft
	ly = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(aC)%32))&s)+uint32(_consts[40])))
	lz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(aD)%32))&s)+uint32(_consts[41])))
	lA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a5)>>(uint(aE)%32))&s)+uint32(_consts[42])))
	lB = *(*int32)(unsafe.Add(a, uint32(a5&aF<<(uint(aG)%32))+uint32(_consts[43])))
	fw = ly ^ (lz ^ (lA ^ lB))
	lC = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	a6 = lC ^ fs
	lD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(aC)%32))&s)+uint32(_consts[40])))
	lE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(aD)%32))&s)+uint32(_consts[41])))
	lF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a6)>>(uint(aE)%32))&s)+uint32(_consts[42])))
	lG = *(*int32)(unsafe.Add(a, uint32(a6&aF<<(uint(aG)%32))+uint32(_consts[43])))
	fx = lD ^ (lE ^ (lF ^ lG))
	lH = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	a7 = lH ^ fq
	lI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(aC)%32))&s)+uint32(_consts[40])))
	lJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(aD)%32))&s)+uint32(_consts[41])))
	lK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a7)>>(uint(aE)%32))&s)+uint32(_consts[42])))
	lL = *(*int32)(unsafe.Add(a, uint32(a7&aF<<(uint(aG)%32))+uint32(_consts[43])))
	fy = lI ^ (lJ ^ (lK ^ lL))
	lM = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	a8 = lM ^ fr
	lN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(aC)%32))&s)+uint32(_consts[40])))
	lO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(aD)%32))&s)+uint32(_consts[41])))
	lP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(a8)>>(uint(aE)%32))&s)+uint32(_consts[42])))
	lQ = *(*int32)(unsafe.Add(a, uint32(a8&aF<<(uint(aG)%32))+uint32(_consts[43])))
	fz = lN ^ (lO ^ (lP ^ lQ))
	fA = fu - 1
	if fA != 0 {
		fp = fv
		Y = Y + 20
		fq = fy
		fr = fz
		fs = fx
		ft = fw
		fu = fA
		goto ba
	}
	fB = 20
	Z = X + b3*fB - fB
	fC = fv
	fD = fy
	fE = fz
	fF = fx
	fG = fw
bb:
	lR = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	lS = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	lT = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	lU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(Z)))
	fH = lV ^ fC
	g = 8
	h = 255
	i = 2
	lW = *(*int32)(unsafe.Add(a, uint32(fH&h<<(uint(i)%32))+uint32(_consts[39])))
	fI = int32(uint32(fH)>>(uint(g)%32)) ^ lW
	lX = *(*int32)(unsafe.Add(a, uint32(fI&h<<(uint(i)%32))+uint32(_consts[39])))
	fJ = int32(uint32(fI)>>(uint(g)%32)) ^ lX
	lY = *(*int32)(unsafe.Add(a, uint32(fJ&h<<(uint(i)%32))+uint32(_consts[39])))
	fK = int32(uint32(fJ)>>(uint(g)%32)) ^ lY
	lZ = *(*int32)(unsafe.Add(a, uint32(fK&h<<(uint(i)%32))+uint32(_consts[39])))
	fL = lU ^ (lZ ^ fE) ^ int32(uint32(fK)>>(uint(g)%32))
	l2 = *(*int32)(unsafe.Add(a, uint32(fL&h<<(uint(i)%32))+uint32(_consts[39])))
	fM = int32(uint32(fL)>>(uint(g)%32)) ^ l2
	l3 = *(*int32)(unsafe.Add(a, uint32(fM&h<<(uint(i)%32))+uint32(_consts[39])))
	fN = int32(uint32(fM)>>(uint(g)%32)) ^ l3
	l4 = *(*int32)(unsafe.Add(a, uint32(fN&h<<(uint(i)%32))+uint32(_consts[39])))
	fO = int32(uint32(fN)>>(uint(g)%32)) ^ l4
	l5 = *(*int32)(unsafe.Add(a, uint32(fO&h<<(uint(i)%32))+uint32(_consts[39])))
	fP = lT ^ (l5 ^ fD) ^ int32(uint32(fO)>>(uint(g)%32))
	l6 = *(*int32)(unsafe.Add(a, uint32(fP&h<<(uint(i)%32))+uint32(_consts[39])))
	fQ = int32(uint32(fP)>>(uint(g)%32)) ^ l6
	l7 = *(*int32)(unsafe.Add(a, uint32(fQ&h<<(uint(i)%32))+uint32(_consts[39])))
	fR = int32(uint32(fQ)>>(uint(g)%32)) ^ l7
	l8 = *(*int32)(unsafe.Add(a, uint32(fR&h<<(uint(i)%32))+uint32(_consts[39])))
	fS = int32(uint32(fR)>>(uint(g)%32)) ^ l8
	l9 = *(*int32)(unsafe.Add(a, uint32(fS&h<<(uint(i)%32))+uint32(_consts[39])))
	fT = lS ^ (l9 ^ fF) ^ int32(uint32(fS)>>(uint(g)%32))
	ma = *(*int32)(unsafe.Add(a, uint32(fT&h<<(uint(i)%32))+uint32(_consts[39])))
	fU = int32(uint32(fT)>>(uint(g)%32)) ^ ma
	mb = *(*int32)(unsafe.Add(a, uint32(fU&h<<(uint(i)%32))+uint32(_consts[39])))
	fV = int32(uint32(fU)>>(uint(g)%32)) ^ mb
	mc = *(*int32)(unsafe.Add(a, uint32(fV&h<<(uint(i)%32))+uint32(_consts[39])))
	fW = int32(uint32(fV)>>(uint(g)%32)) ^ mc
	md = *(*int32)(unsafe.Add(a, uint32(fW&h<<(uint(i)%32))+uint32(_consts[39])))
	fX = lR ^ (md ^ fG) ^ int32(uint32(fW)>>(uint(g)%32))
	me = *(*int32)(unsafe.Add(a, uint32(fX&h<<(uint(i)%32))+uint32(_consts[39])))
	fY = int32(uint32(fX)>>(uint(g)%32)) ^ me
	mf = *(*int32)(unsafe.Add(a, uint32(fY&h<<(uint(i)%32))+uint32(_consts[39])))
	fZ = int32(uint32(fY)>>(uint(g)%32)) ^ mf
	mg = *(*int32)(unsafe.Add(a, uint32(fZ&h<<(uint(i)%32))+uint32(_consts[39])))
	f0 = int32(uint32(fZ)>>(uint(g)%32)) ^ mg
	mh = *(*int32)(unsafe.Add(a, uint32(f0&h<<(uint(i)%32))+uint32(_consts[39])))
	b4 = Z + 20
	a9 = al + b3*-20
	b5 = int32(uint32(f0)>>(uint(g)%32)) ^ mh
	goto aI
r:
	X = fg
	al = fh
	am = bZ
	goto d
s:
	X = fi
	al = fj
	am = b1
	goto d
t:
	X = fl
	al = fm
	am = b2
	goto d
a9:
	Z = X
	fC = am
	fD = E
	fE = E
	fF = E
	fG = E
	goto bb
aJ:
	y = b4
	f1 = a9
	b6 = b5
bc:
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	L = 255
	F = 2
	mj = *(*int32)(unsafe.Add(a, uint32((mi^b6)&L<<(uint(F)%32))+uint32(_consts[39])))
	z = 8
	f2 = mj ^ int32(uint32(b6)>>(uint(z)%32))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	ml = *(*int32)(unsafe.Add(a, uint32((mk^f2)&L<<(uint(F)%32))+uint32(_consts[39])))
	f3 = int32(uint32(f2)>>(uint(z)%32)) ^ ml
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(y+F))))
	mn = *(*int32)(unsafe.Add(a, uint32((mm^f3)&L<<(uint(F)%32))+uint32(_consts[39])))
	f4 = int32(uint32(f3)>>(uint(z)%32)) ^ mn
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	mp = *(*int32)(unsafe.Add(a, uint32((mo^f4)&L<<(uint(F)%32))+uint32(_consts[39])))
	f5 = int32(uint32(f4)>>(uint(z)%32)) ^ mp
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(y+4))))
	mr = *(*int32)(unsafe.Add(a, uint32((mq^f5)&L<<(uint(F)%32))+uint32(_consts[39])))
	f6 = int32(uint32(f5)>>(uint(z)%32)) ^ mr
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(y+5))))
	mt = *(*int32)(unsafe.Add(a, uint32((ms^f6)&L<<(uint(F)%32))+uint32(_consts[39])))
	f7 = int32(uint32(f6)>>(uint(z)%32)) ^ mt
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(y+6))))
	mv = *(*int32)(unsafe.Add(a, uint32((mu^f7)&L<<(uint(F)%32))+uint32(_consts[39])))
	f8 = int32(uint32(f7)>>(uint(z)%32)) ^ mv
	f9 = 7
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(y+f9))))
	mx = *(*int32)(unsafe.Add(a, uint32((mw^f8)&L<<(uint(F)%32))+uint32(_consts[39])))
	ga = int32(uint32(f8)>>(uint(z)%32)) ^ mx
	gb = y + z
	b7 = f1 - z
	if uint32(f9) < uint32(b7) {
		y = gb
		f1 = b7
		b6 = ga
		goto bc
	}
	N = gb
	O = b7
	ba = ga
	goto aK
ae:
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	R = mS
	goto ap
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))) = 2
	if ap != 0 {
		goto bd
	}
be:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = ce
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ce
	ci = ce
	goto ao
bd:
	mT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	mU = *(*int32)(unsafe.Add(a, uint32(ao)))
	base.MemoryCopy(m, mT, mU-ap, ap)
	goto be
ag:
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, gh, ap+gh, cg)
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))) = gi + 1
	goto aj
ak:
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	mY = *(*int32)(unsafe.Add(a, uint32(l0)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	base.MemoryCopy(m, mX+ch, mZ-Q, Q)
	goto al
am:
	gm = Q
	goto an
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))) = R
	goto ar
bf:
	return 0
as:
	switch l1 {
	case 0, 4:
		goto u
	default:
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	if m4 != 0 {
		goto u
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if R == m5 {
		return 1
	}
u:
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bc = m6 - R
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+4))
	if uint32(m8) <= uint32(bc) {
		aI = bc
		aJ = R
		goto h
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if gn < bd {
		aI = bc
		aJ = R
		goto h
	}
	cj = R - bd
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = cj
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = gn - bd
	if cj != 0 {
		goto bg
	}
bh:
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36])))
	if uint32(gq) <= 1 {
		goto bi
	}
bj:
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	gr = m9 + bc
	be = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	na = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37])))
	if uint32(na) <= uint32(be) {
		aI = gr
		aJ = be
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = be
	aI = gr
	aJ = be
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if uint32(aI) < uint32(ck) {
		goto bk
	}
	b = ck
bl:
	if b != 0 {
		goto bm
	}
	aR = aJ
bn:
	pu = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	if uint32(pu) < uint32(aR) {
		goto bo
	}
bp:
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	br = aR - c0
	i7 = 65535
	pv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	pw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	i8 = pv - int32(uint32(pw+42)>>3)
	if uint32(i7) <= uint32(i8) {
		goto bq
	}
	ax = i8
br:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(ax) < uint32(i9) {
		goto bs
	}
	ja = i9
bt:
	if uint32(br) < uint32(ja) {
		goto bu
	}
bv:
	if uint32(br) < uint32(ax) {
		goto bw
	}
	I = ax
bx:
	jb = 0
	if l1 != 4 {
		ay = jb
		goto v
	}
	pz = *(*int32)(unsafe.Add(a, uint32(l0)))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+4))
	if pA != 0 {
		ay = jb
		goto v
	}
	ay = base.B2i32(uint32(br) <= uint32(ax))
v:
	pB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	if 14 <= bt {
		goto by
	}
	pG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	ji = int32(int64(pG) | int64(ay<<(uint(bt)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = uint16(ji)
	c1 = ji
	bu = bt + 3
bz:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = bu
	if 9 <= bu {
		goto bA
	}
	if bu <= 0 {
		goto w
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jm + 1
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(jm+pK))) = uint8(c1)
w:
	c2 = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = uint16(c2)
	pL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32]))) = c2
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jn + az
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = (pL-az)&7 + az
	pM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(jn+pM))) = uint8(I)
	jo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jo + az
	pN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jp = 8
	pO = int32(uint32(I) >> (uint(jp) % 32))
	*(*uint8)(unsafe.Add(a, uint32(jo+pN))) = uint8(pO)
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jq + az
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jr = I ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(jq+pP))) = uint8(jr)
	js = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = js + az
	pQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	pR = int32(uint32(jr) >> (uint(jp) % 32))
	*(*uint8)(unsafe.Add(a, uint32(js+pQ))) = uint8(pR)
	if I == c2 {
		goto x
	}
	if I == 0 {
		goto x
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	pT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, pS+pT, pB+c0, I)
x:
	pU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pU + I
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = pV + I
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(J)+28))
	jt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if jt == 16 {
		goto bB
	}
	if jt < 8 {
		goto bC
	}
	jy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jy + 1
	p0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(jy+p0))) = uint8(p1)
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = uint16(p2)
	p3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	jz = p3 - 8
bD:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32]))) = jz
bC:
	jA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jB = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if uint32(jA) < uint32(jB) {
		goto bE
	}
	C = jB
bF:
	if C == 0 {
		goto y
	}
	if C != 0 {
		goto bG
	}
bH:
	p6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = p6 + C
	p7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p7 + C
	p8 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = p8 + C
	p9 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p9 - C
	jC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jC - C
	if C != jC {
		goto y
	}
	qa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = qa
y:
	if ay == 0 {
		goto bf
	}
	jD = 2
	goto at
bg:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	base.MemoryCopy(m, gp, bd+gp, cj)
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))) = gq + 1
	goto bj
bk:
	b = aI
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ck - b
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = nb + aJ
	if b != 0 {
		goto bI
	}
bJ:
	nd = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+24))
	switch ne - 1 {
	case 0:
		goto bK
	case 1:
		goto bL
	default:
	}
z:
	pq = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = pq + b
	pr = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = pr + b
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	i3 = ps + b
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = i3
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37])))
	i5 = pt - i4
	if uint32(b) < uint32(i5) {
		goto bM
	}
	i6 = i5
bN:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = i6 + i4
	aR = i3
	goto bn
bI:
	nc = *(*int32)(unsafe.Add(a, uint32(v)))
	base.MemoryCopy(m, n, nc, b)
	goto bJ
bL:
	nZ = *(*int32)(unsafe.Add(a, uint32(v)+48))
	G = 0
	if n == G {
		goto bO
	}
	bj = nZ ^ -1
	if 23 <= uint32(b) {
		goto bP
	}
	cQ = n
	bp = b
	cR = bj
bQ:
	if 8 <= uint32(bp) {
		goto bR
	}
	T = cQ
	U = bp
	bq = cR
bS:
	if U == 0 {
		V = bq
		goto b
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	pd = *(*int32)(unsafe.Add(a, uint32((pc^bq)&255<<2)+uint32(_consts[39])))
	cU = pd ^ int32(uint32(bq)>>8)
	if U == 1 {
		V = cU
		goto b
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	i1 = 2
	pf = *(*int32)(unsafe.Add(a, uint32((pe^cU)&255<<(uint(i1)%32))+uint32(_consts[39])))
	cV = pf ^ int32(uint32(cU)>>8)
	if U == i1 {
		V = cV
		goto b
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	ph = *(*int32)(unsafe.Add(a, uint32((pg^cV)&255<<2)+uint32(_consts[39])))
	cW = ph ^ int32(uint32(cV)>>8)
	if U == 3 {
		V = cW
		goto b
	}
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	pj = *(*int32)(unsafe.Add(a, uint32((pi^cW)&255<<2)+uint32(_consts[39])))
	cX = pj ^ int32(uint32(cW)>>8)
	if U == 4 {
		V = cX
		goto b
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	pl = *(*int32)(unsafe.Add(a, uint32((pk^cX)&255<<2)+uint32(_consts[39])))
	cY = pl ^ int32(uint32(cX)>>8)
	if U == 5 {
		V = cY
		goto b
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(T)+5)))
	pn = *(*int32)(unsafe.Add(a, uint32((pm^cY)&255<<2)+uint32(_consts[39])))
	cZ = pn ^ int32(uint32(cY)>>8)
	if U == 6 {
		V = cZ
		goto b
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(T)+6)))
	pp = *(*int32)(unsafe.Add(a, uint32((po^cZ)&255<<2)+uint32(_consts[39])))
	V = pp ^ int32(uint32(cZ)>>8)
b:
	i2 = V ^ -1
bT:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = i2
	goto z
bK:
	gs = *(*int32)(unsafe.Add(a, uint32(v)+48))
	aq = gs & 65535
	ar = int32(uint32(gs) >> 16)
	if b == 1 {
		goto bU
	}
	if n != 0 {
		goto bV
	}
	h2 = 1
bW:
	cK = h2
A:
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = cK
	goto z
bU:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	cl = aq + nf
	if 65520 < uint32(cl) {
		goto bX
	}
	cm = cl
bY:
	gt = cm + ar
	gu = gt << 16
	if 65520 < uint32(gt) {
		goto bZ
	}
	gv = gu
b0:
	cK = gv | cm
	goto A
bX:
	cm = cl - 65521
	goto bY
bZ:
	gv = gu + 983040
	goto b0
bV:
	if 16 <= uint32(b) {
		goto b1
	}
	if b == 0 {
		aL = aq
		cB = ar
		goto B
	}
	hk = b & 3
	if hk == 0 {
		goto b2
	}
	hl = b
	cv = n
	hm = aq
	hn = ar
	ho = hk
b3:
	cw = 1
	hp = cv + cw
	hq = hl - cw
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	cx = hm + nM
	hr = cx + hn
	hs = ho - cw
	if hs != 0 {
		hl = hq
		cv = hp
		hm = cx
		hn = hr
		ho = hs
		goto b3
	}
	ht = hq
	hu = hp
	cy = cx
	cz = hr
b4:
	if uint32(b) < 4 {
		aL = cy
		cB = cz
		goto B
	}
	hv = ht
	at = hu
	hw = cy
	hx = cz
b5:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	hy = hw + nN
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	hz = hy + nO
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(at+2))))
	hA = hz + nP
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	cA = hA + nQ
	hB = cA + (hA + (hz + (hx + hy)))
	hC = 4
	hD = hv - hC
	if hD != 0 {
		hv = hD
		at = at + hC
		hw = cA
		hx = hB
		goto b5
	}
	aL = cA
	cB = hB
B:
	hE = 65521
	nR = base.I32_rem_u_s(cB, hE)
	if 65520 < uint32(aL) {
		goto b6
	}
	hF = aL
b7:
	cK = nR<<16 | hF
	goto A
C:
	h2 = h1<<16 | h0
	goto bW
i:
	hZ = 65521
	nX = base.I32_rem_u_s(cJ, hZ)
	nY = base.I32_rem_u_s(cI, hZ)
	h0 = nY
	h1 = nX
	goto C
D:
	if uint32(aK) < 4 {
		cI = cF
		cJ = cG
		goto i
	}
	hQ = hO
	au = hP
	hR = cF
	hS = cG
b8:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	hT = hR + nT
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(au+1))))
	hU = hT + nU
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(au+2))))
	hV = hU + nV
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(au+3))))
	cH = hV + nW
	hW = cH + (hV + (hU + (hS + hT)))
	hX = 4
	hY = hQ - hX
	if hY != 0 {
		hQ = hY
		au = au + hX
		hR = cH
		hS = hW
		goto b8
	}
	cI = cH
	cJ = hW
	goto i
b9:
	hG = aK
	cC = cs
	hH = ct
	hI = cu
	hJ = hj
ca:
	cD = 1
	hK = cC + cD
	hL = hG - cD
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	cE = hH + nS
	hM = cE + hI
	hN = hJ - cD
	if hN != 0 {
		hG = hL
		cC = hK
		hH = cE
		hI = hM
		hJ = hN
		goto ca
	}
	hO = hL
	hP = hK
	cF = cE
	cG = hM
	goto D
b1:
	if 5552 <= uint32(b) {
		goto cb
	}
	gU = n
	gV = b
	gW = aq
	gX = ar
cc:
	p = gU
	gY = gV
	gZ = gW
	g0 = gX
cd:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	g1 = gZ + nw
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	g2 = g1 + nx
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	g3 = g2 + ny
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	g4 = g3 + nz
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(p+4))))
	g5 = g4 + nA
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	g6 = g5 + nB
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(p+6))))
	g7 = g6 + nC
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	g8 = g7 + nD
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	g9 = g8 + nE
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(p+9))))
	ha = g9 + nF
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(p+10))))
	hb = ha + nG
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(p+11))))
	hc = hb + nH
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(p+12))))
	hd = hc + nI
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(p+13))))
	he = hd + nJ
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(p+14))))
	hf = he + nK
	hg = 15
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(p+hg))))
	bh = hf + nL
	cr = g1 + g0 + g2 + g3 + g4 + g5 + g6 + g7 + g8 + g9 + ha + hb + hc + hd + he + hf + bh
	hh = 16
	hi = p + hh
	bi = gY - hh
	if uint32(hg) < uint32(bi) {
		p = hi
		gY = bi
		gZ = bh
		g0 = cr
		goto cd
	}
	if bi == 0 {
		cI = bh
		cJ = cr
		goto i
	}
	cs = hi
	aK = bi
	ct = bh
	cu = cr
ce:
	hj = aK & 3
	if hj != 0 {
		goto b9
	}
	hO = aK
	hP = cs
	cF = ct
	cG = cu
	goto D
cb:
	cn = n
	gw = b
	gx = aq
	gy = ar
cf:
	gz = gx
	gA = gy
	co = 0
cg:
	r = cn + co
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	gB = gz + ng
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	gC = gB + nh
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	gD = gC + ni
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	gE = gD + nj
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(r+4))))
	gF = gE + nk
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(r+5))))
	gG = gF + nl
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(r+6))))
	gH = gG + nm
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(r+7))))
	gI = gH + nn
	no = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	gJ = gI + no
	np = int32(*(*uint8)(unsafe.Add(a, uint32(r+9))))
	gK = gJ + np
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(r+10))))
	gL = gK + nq
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(r+11))))
	gM = gL + nr
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(r+12))))
	gN = gM + ns
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(r+13))))
	gO = gN + nt
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(r+14))))
	gP = gO + nu
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(r+15))))
	cp = gP + nv
	gQ = gB + gA + gC + gD + gE + gF + gG + gH + gI + gJ + gK + gL + gM + gN + gO + gP + cp
	gR = co + 16
	if gR != 5552 {
		gz = cp
		gA = gQ
		co = gR
		goto cg
	}
	gS = 65521
	bf = base.I32_rem_u_s(gQ, gS)
	bg = base.I32_rem_u_s(cp, gS)
	gT = 5552
	cq = cn + gT
	as = gw - gT
	if 5551 < uint32(as) {
		cn = cq
		gw = as
		gx = bg
		gy = bf
		goto cf
	}
	if as == 0 {
		h0 = bg
		h1 = bf
		goto C
	}
	if uint32(as) < 16 {
		cs = cq
		aK = as
		ct = bg
		cu = bf
		goto ce
	}
	gU = cq
	gV = as
	gW = bg
	gX = bf
	goto cc
b2:
	ht = b
	hu = n
	cy = aq
	cz = ar
	goto b4
b6:
	hF = aL - hE
	goto b7
bO:
	i2 = 0
	goto bT
bP:
	if n&3 == 0 {
		aa = n
		av = b
		aw = bj
		goto e
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	n1 = *(*int32)(unsafe.Add(a, uint32((n0^bj)&255<<2)+uint32(_consts[39])))
	cL = n1 ^ int32(uint32(bj)>>8)
	h3 = 1
	h4 = n + h3
	h5 = b - h3
	if h5 == 0 {
		goto E
	}
	if h4&3 == 0 {
		goto E
	}
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	cM = 2
	n3 = *(*int32)(unsafe.Add(a, uint32((n2^cL)&255<<(uint(cM)%32))+uint32(_consts[39])))
	cN = n3 ^ int32(uint32(cL)>>8)
	h6 = n + cM
	h7 = b - cM
	if h7 == 0 {
		goto F
	}
	if h6&3 == 0 {
		goto F
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	n5 = *(*int32)(unsafe.Add(a, uint32((n4^cN)&255<<2)+uint32(_consts[39])))
	cO = n5 ^ int32(uint32(cN)>>8)
	h8 = 3
	h9 = n + h8
	ia = b - h8
	if ia == 0 {
		goto G
	}
	if h9&3 == 0 {
		goto G
	}
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	n7 = *(*int32)(unsafe.Add(a, uint32((n6^cO)&255<<2)+uint32(_consts[39])))
	ib = 4
	aa = n + ib
	av = b - ib
	aw = n7 ^ int32(uint32(cO)>>8)
e:
	cP = base.I32_div_u_s(av, int32(20))
	ic = cP - 1
	if ic == 0 {
		goto ch
	}
	id = aw
	ab = aa
	ie = G
	ig = G
	ih = G
	ii = G
	ij = ic
ci:
	n8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	bk = n8 ^ id
	aM = 22
	t = 1020
	n9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aM)%32))&t)+uint32(_consts[40])))
	aN = 14
	oa = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aN)%32))&t)+uint32(_consts[41])))
	aO = 6
	ob = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bk)>>(uint(aO)%32))&t)+uint32(_consts[42])))
	aP = 255
	aQ = 2
	oc = *(*int32)(unsafe.Add(a, uint32(bk&aP<<(uint(aQ)%32))+uint32(_consts[43])))
	ik = n9 ^ (oa ^ (ob ^ oc))
	od = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	bl = od ^ ii
	oe = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(aM)%32))&t)+uint32(_consts[40])))
	of = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(aN)%32))&t)+uint32(_consts[41])))
	og = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bl)>>(uint(aO)%32))&t)+uint32(_consts[42])))
	oh = *(*int32)(unsafe.Add(a, uint32(bl&aP<<(uint(aQ)%32))+uint32(_consts[43])))
	il = oe ^ (of ^ (og ^ oh))
	oi = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	bm = oi ^ ih
	oj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(aM)%32))&t)+uint32(_consts[40])))
	ok = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(aN)%32))&t)+uint32(_consts[41])))
	ol = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bm)>>(uint(aO)%32))&t)+uint32(_consts[42])))
	om = *(*int32)(unsafe.Add(a, uint32(bm&aP<<(uint(aQ)%32))+uint32(_consts[43])))
	im = oj ^ (ok ^ (ol ^ om))
	on = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	bn = on ^ ie
	oo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(aM)%32))&t)+uint32(_consts[40])))
	op = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(aN)%32))&t)+uint32(_consts[41])))
	oq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bn)>>(uint(aO)%32))&t)+uint32(_consts[42])))
	or = *(*int32)(unsafe.Add(a, uint32(bn&aP<<(uint(aQ)%32))+uint32(_consts[43])))
	in = oo ^ (op ^ (oq ^ or))
	os = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	bo = os ^ ig
	ot = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(aM)%32))&t)+uint32(_consts[40])))
	ou = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(aN)%32))&t)+uint32(_consts[41])))
	ov = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bo)>>(uint(aO)%32))&t)+uint32(_consts[42])))
	ow = *(*int32)(unsafe.Add(a, uint32(bo&aP<<(uint(aQ)%32))+uint32(_consts[43])))
	io = ot ^ (ou ^ (ov ^ ow))
	ip = ij - 1
	if ip != 0 {
		id = ik
		ab = ab + 20
		ie = in
		ig = io
		ih = im
		ii = il
		ij = ip
		goto ci
	}
	iq = 20
	ac = aa + cP*iq - iq
	ir = ik
	is = in
	it = io
	iu = im
	iv = il
cj:
	ox = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	oy = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	oz = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	oA = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(ac)))
	iw = oB ^ ir
	j = 8
	k = 255
	l = 2
	oC = *(*int32)(unsafe.Add(a, uint32(iw&k<<(uint(l)%32))+uint32(_consts[39])))
	ix = int32(uint32(iw)>>(uint(j)%32)) ^ oC
	oD = *(*int32)(unsafe.Add(a, uint32(ix&k<<(uint(l)%32))+uint32(_consts[39])))
	iy = int32(uint32(ix)>>(uint(j)%32)) ^ oD
	oE = *(*int32)(unsafe.Add(a, uint32(iy&k<<(uint(l)%32))+uint32(_consts[39])))
	iz = int32(uint32(iy)>>(uint(j)%32)) ^ oE
	oF = *(*int32)(unsafe.Add(a, uint32(iz&k<<(uint(l)%32))+uint32(_consts[39])))
	iA = oA ^ (oF ^ it) ^ int32(uint32(iz)>>(uint(j)%32))
	oG = *(*int32)(unsafe.Add(a, uint32(iA&k<<(uint(l)%32))+uint32(_consts[39])))
	iB = int32(uint32(iA)>>(uint(j)%32)) ^ oG
	oH = *(*int32)(unsafe.Add(a, uint32(iB&k<<(uint(l)%32))+uint32(_consts[39])))
	iC = int32(uint32(iB)>>(uint(j)%32)) ^ oH
	oI = *(*int32)(unsafe.Add(a, uint32(iC&k<<(uint(l)%32))+uint32(_consts[39])))
	iD = int32(uint32(iC)>>(uint(j)%32)) ^ oI
	oJ = *(*int32)(unsafe.Add(a, uint32(iD&k<<(uint(l)%32))+uint32(_consts[39])))
	iE = oz ^ (oJ ^ is) ^ int32(uint32(iD)>>(uint(j)%32))
	oK = *(*int32)(unsafe.Add(a, uint32(iE&k<<(uint(l)%32))+uint32(_consts[39])))
	iF = int32(uint32(iE)>>(uint(j)%32)) ^ oK
	oL = *(*int32)(unsafe.Add(a, uint32(iF&k<<(uint(l)%32))+uint32(_consts[39])))
	iG = int32(uint32(iF)>>(uint(j)%32)) ^ oL
	oM = *(*int32)(unsafe.Add(a, uint32(iG&k<<(uint(l)%32))+uint32(_consts[39])))
	iH = int32(uint32(iG)>>(uint(j)%32)) ^ oM
	oN = *(*int32)(unsafe.Add(a, uint32(iH&k<<(uint(l)%32))+uint32(_consts[39])))
	iI = oy ^ (oN ^ iu) ^ int32(uint32(iH)>>(uint(j)%32))
	oO = *(*int32)(unsafe.Add(a, uint32(iI&k<<(uint(l)%32))+uint32(_consts[39])))
	iJ = int32(uint32(iI)>>(uint(j)%32)) ^ oO
	oP = *(*int32)(unsafe.Add(a, uint32(iJ&k<<(uint(l)%32))+uint32(_consts[39])))
	iK = int32(uint32(iJ)>>(uint(j)%32)) ^ oP
	oQ = *(*int32)(unsafe.Add(a, uint32(iK&k<<(uint(l)%32))+uint32(_consts[39])))
	iL = int32(uint32(iK)>>(uint(j)%32)) ^ oQ
	oR = *(*int32)(unsafe.Add(a, uint32(iL&k<<(uint(l)%32))+uint32(_consts[39])))
	iM = ox ^ (oR ^ iv) ^ int32(uint32(iL)>>(uint(j)%32))
	oS = *(*int32)(unsafe.Add(a, uint32(iM&k<<(uint(l)%32))+uint32(_consts[39])))
	iN = int32(uint32(iM)>>(uint(j)%32)) ^ oS
	oT = *(*int32)(unsafe.Add(a, uint32(iN&k<<(uint(l)%32))+uint32(_consts[39])))
	iO = int32(uint32(iN)>>(uint(j)%32)) ^ oT
	oU = *(*int32)(unsafe.Add(a, uint32(iO&k<<(uint(l)%32))+uint32(_consts[39])))
	iP = int32(uint32(iO)>>(uint(j)%32)) ^ oU
	oV = *(*int32)(unsafe.Add(a, uint32(iP&k<<(uint(l)%32))+uint32(_consts[39])))
	cQ = ac + 20
	bp = av + cP*-20
	cR = int32(uint32(iP)>>(uint(j)%32)) ^ oV
	goto bQ
E:
	aa = h4
	av = h5
	aw = cL
	goto e
F:
	aa = h6
	av = h7
	aw = cN
	goto e
G:
	aa = h9
	av = ia
	aw = cO
	goto e
ch:
	ac = aa
	ir = aw
	is = G
	it = G
	iu = G
	iv = G
	goto cj
bR:
	A = cQ
	iQ = bp
	cS = cR
ck:
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	S = 255
	H = 2
	oX = *(*int32)(unsafe.Add(a, uint32((oW^cS)&S<<(uint(H)%32))+uint32(_consts[39])))
	B = 8
	iR = oX ^ int32(uint32(cS)>>(uint(B)%32))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
	oZ = *(*int32)(unsafe.Add(a, uint32((oY^iR)&S<<(uint(H)%32))+uint32(_consts[39])))
	iS = int32(uint32(iR)>>(uint(B)%32)) ^ oZ
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(A+H))))
	o1 = *(*int32)(unsafe.Add(a, uint32((o0^iS)&S<<(uint(H)%32))+uint32(_consts[39])))
	iT = int32(uint32(iS)>>(uint(B)%32)) ^ o1
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(A+3))))
	o3 = *(*int32)(unsafe.Add(a, uint32((o2^iT)&S<<(uint(H)%32))+uint32(_consts[39])))
	iU = int32(uint32(iT)>>(uint(B)%32)) ^ o3
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(A+4))))
	o5 = *(*int32)(unsafe.Add(a, uint32((o4^iU)&S<<(uint(H)%32))+uint32(_consts[39])))
	iV = int32(uint32(iU)>>(uint(B)%32)) ^ o5
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(A+5))))
	o7 = *(*int32)(unsafe.Add(a, uint32((o6^iV)&S<<(uint(H)%32))+uint32(_consts[39])))
	iW = int32(uint32(iV)>>(uint(B)%32)) ^ o7
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(A+6))))
	o9 = *(*int32)(unsafe.Add(a, uint32((o8^iW)&S<<(uint(H)%32))+uint32(_consts[39])))
	iX = int32(uint32(iW)>>(uint(B)%32)) ^ o9
	iY = 7
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(A+iY))))
	pb = *(*int32)(unsafe.Add(a, uint32((pa^iX)&S<<(uint(H)%32))+uint32(_consts[39])))
	iZ = int32(uint32(iX)>>(uint(B)%32)) ^ pb
	i0 = A + B
	cT = iQ - B
	if uint32(iY) < uint32(cT) {
		A = i0
		iQ = cT
		cS = iZ
		goto ck
	}
	T = i0
	U = cT
	bq = iZ
	goto bS
bM:
	i6 = b
	goto bN
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38]))) = aR
	goto bp
bq:
	ax = i7
	goto br
bs:
	ja = ax
	goto bt
bu:
	bs = 0
	if l1 == bs {
		bv = bs
		goto f
	}
	if base.B2i32(l1 == 4)|base.B2i32(aR != c0) == 0 {
		bv = bs
		goto f
	}
	px = *(*int32)(unsafe.Add(a, uint32(l0)))
	py = *(*int32)(unsafe.Add(a, uint32(px)+4))
	if py != 0 {
		bv = bs
		goto f
	}
	goto bv
bw:
	I = br
	goto bx
by:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))))
	jc = int32(int64(pC) | int64(ay<<(uint(bt)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = uint16(jc)
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	je = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jd + je
	pD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(jd+pD))) = uint8(jc)
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jf + je
	pE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(jf+pE))) = uint8(pF)
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	jh = int32(uint32(ay&65535) >> (uint(16-jg) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = uint16(jh)
	c1 = jh
	bu = jg - 13
	goto bz
bA:
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jj + jk
	pH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(jj+pH))) = uint8(c1)
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jl + jk
	pI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(jl+pI))) = uint8(pJ)
	goto w
bB:
	ju = *(*int32)(unsafe.Add(a, uint32(d)+20))
	jv = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ju + jv
	pW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))))
	*(*uint8)(unsafe.Add(a, uint32(ju+pW))) = uint8(pX)
	jw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jw + jv
	pY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(jw+pY))) = uint8(pZ)
	jx = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = uint16(jx)
	jz = jx
	goto bD
bE:
	C = jA
	goto bF
bG:
	p4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, p4, p5, C)
	goto bH
}
func Fn15251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, kZ, e, k0, X, k1, k2, k3, fb, k4, b5, b6, b7, k5, fc, k6 int32
	var b8, aS, fd, fe, ff, b9, fg, fh, ca, cb, fi, fj, cc, cd, fk, ce int32
	var cf, fl, cg, ch, fm, fn, fo, fp, fq, fr, fs, ft, k7, ci, fu, fv int32
	var cj, fw, ck, cl, fx, cm, cn, fy, co, cp, fz, fA, Y, k8, k9, fB int32
	var la, at, cq, cr, cs, lb, fC, lc, ct, aT, fD, fE, fF, cu, fG, fH int32
	var cv, cw, fI, fJ, cx, cy, fK, cz, cA, fL, cB, cC, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, ld, cD, fU, fV, cE, fW, cF, cG, fX, cH, cI, fY int32
	var cJ, cK, fZ, f0, cL, le, lf, f1, lg, d, lh, c, li, g, lj, b int32
	var lk, f2, f3, ll, lm, Q, ln, lo, lp, lq, Z, aa, cM, lr, j, f4 int32
	var f5, aU, aV, ls, lt, ab, ac, w, cN, f6, cO, f7, au, av, f8, f9 int32
	var cP, ga, gb, cQ, gc, gd, ge, gf, gg, aW, lu, gh, cR, gi, cS, gj int32
	var cT, gk, gl, gm, gn, gp, aX, gq, lv, aY, gr, gs, cU, cV, aZ, gt int32
	var gu, lw, a0, gv, gw, lx, a1, gx, gy, gz, gA, aw, gB, ly, a2, gC int32
	var cW, cX, a3, gD, gE, lz, a4, gF, gG, lA, a5, gH, gI, gJ, R, gK int32
	var lB, lC, lD, lE, ad, ae, cY, lF, k, gL, gM, a6, a7, lG, lH, af int32
	var ag, x, cZ, gN, c0, gO, ax, ay, gP, gQ, c1, gR, gS, c2, gT, gU int32
	var gV, gW, gX, a8, lI, gY, c3, gZ, c4, g0, c5, g1, g2, g3, g4, g5 int32
	var a9, g6, lJ, ba, g7, g8, c6, c7, bb, g9, ha, lK, bc, hb, hc, lL int32
	var bd, hd, he, hf, hg, az, hh, lM, be, hi, c8, c9, bf, hj, hk, lN int32
	var bg, hl, hm, lO, bh, hn, ho, hp, S, hq, lP, lQ, lR, lS, hr, hs int32
	var lT, lU, lV, lW, lX, lY, lZ, l4, l5, l6, l7, l8, ht, l9, aA, h int32
	var B, C, ma, hu, mb, mc, md, I, me, mf, mg, hv, mh, mi, hw, mj int32
	var da, db, dc, mk, hx, ml, dd, bi, hy, hz, hA, de, hB, hC, df, dg int32
	var hD, hE, dh, di, hF, dj, dk, hG, dl, dm, hH, hI, hJ, hK, hL, hM int32
	var hN, hO, mm, dn, hP, hQ, do, hR, dp, dq, hS, dr, ds, hT, dt, du int32
	var hU, hV, E, dv, dw, dx, mn, hW, mo, dy, bj, hX, hY, hZ, dz, h0 int32
	var h1, dA, dB, h2, h3, dC, dD, h4, dE, dF, h5, dG, dH, h6, h7, h8 int32
	var h9, ia, ib, ic, id, mp, dI, ie, ig, dJ, ih, dK, dL, ii, dM, dN int32
	var ij, dO, dP, ik, il, F, mq, mr, ms, bk, mt, G, mu, ah, mv, T int32
	var mw, bl, mx, my, mz, f, im, in, ai, io, aj, mA, dQ, mB, l, ip int32
	var iq, bm, bn, mC, mD, ak, al, y, dR, ir, dS, is, aB, aC, it, iu int32
	var dT, iv, iw, dU, ix, iy, iz, iA, iB, bo, mE, iC, dV, iD, dW, iE int32
	var dX, iF, iG, iH, iI, iJ, bp, iK, mF, bq, iL, iM, dY, dZ, br, iN int32
	var iO, mG, bs, iP, iQ, mH, bt, iR, iS, iT, iU, aD, iV, mI, bu, iW int32
	var d0, d1, bv, iX, iY, mJ, bw, iZ, i0, mK, bx, i1, i2, i3, U, i4 int32
	var mL, mM, d2, mN, mO, mP, mQ, mR, d3, d4, i5, d5, mS, mT, mU, mV int32
	var mW, d6, mX, n, i6, i7, by, bz, mY, mZ, am, an, z, d7, i8, d8 int32
	var i9, aE, aF, ja, jb, d9, jc, jd, ea, je, jf, jg, jh, ji, bA, m0 int32
	var jj, eb, jk, ec, jl, ed, jm, jn, jo, jp, jq, bB, jr, m1, bC, js int32
	var jt, ee, ef, bD, ju, jv, m2, bE, jw, jx, m3, bF, jy, jz, jA, jB int32
	var aG, jC, m4, bG, jD, eg, eh, bH, jE, jF, m5, bI, jG, jH, m6, bJ int32
	var jI, jJ, jK, V, jL, m7, m8, ei, m9, na, nb, nc, nd, ej, ek, jM int32
	var el, ne, nf, ng, nh, ni, nj, aH, em, en, eo, ep, eq, aI, bK, er int32
	var es, nk, nl, H, et, jN, nm, nn, no, eu, aJ, ev, jO, np, nq, nr int32
	var ew, ex, ey, jP, jQ, jR, jS, aK, jT, ez, jU, ns, nt, nu, eA, jV int32
	var jW, ao, aL, eB, jX, nv, nw, nx, eC, aM, eD, jY, ny, nz, nA, eE int32
	var eF, eG, jZ, j0, j1, j2, aN, j3, eH, j4, nB, nC, nD, eI, j5, j6 int32
	var ap, aO, eJ, nE, nF, nG, eK, bL, j7, nH, nI, nJ, eL, eM, eN, nK int32
	var nL, j8, o, q, eO, eP, nM, j9, ka, nN, kb, eQ, nO, bM, kc, bN int32
	var eR, eS, kd, ke, nP, nQ, eT, eU, eV, kf, nR, nS, eW, nT, nU, kg int32
	var kh, eX, bO, bP, D, eY, bQ, nV, nW, nX, aq, eZ, nY, p, ki, kj int32
	var bR, bS, nZ, n0, ar, as, A, e0, kk, e1, kl, aP, aQ, km, kn, e2 int32
	var ko, kp, e3, kq, kr, ks, kt, ku, bT, n1, kv, e4, kw, e5, kx, e6 int32
	var ky, kz, kA, kB, kC, bU, kD, n2, bV, kE, kF, e7, e8, bW, kG, kH int32
	var n3, bX, kI, kJ, n4, bY, kK, kL, kM, kN, aR, kO, n5, bZ, kP, e9 int32
	var fa, b0, kQ, kR, n6, b1, kS, kT, n7, b2, kU, kV, kW, W, kX, r int32
	var s, t, u, v, n8, n9, kY, oa, J, K, L, N, O, P, ob, oc int32
	var od, oe, b3, b4 int32
	i = 0
	kZ = m.G0
	e = kZ - 16
	m.G0 = e
	k0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k0 == i {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if X == 0 {
		goto q
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if k1 != 0 {
		goto O
	}
q:
	Fn14959(m)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	Fn14960(m, 8980864, 367, 8404524)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	fb = 0
	Fn14961(m, 10, 101, fb, fb)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	b3 = -1
	b4 = e
j:
	m.G0 = b4 + 16
	return b3
O:
	b5 = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b7 = b6 - 1
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if k5&4 != 0 {
		goto P
	}
	if b6 == 0 {
		goto Q
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(X)))
	ci = *(*int32)(unsafe.Add(a, uint32(k7+b7<<2)))
	fu = 0
	fv = 16
	cj = int32(uint32(ci) >> (uint(fv) % 32))
	if cj != 0 {
		goto R
	}
	fw = fu
S:
	if cj != 0 {
		goto T
	}
	ck = ci
U:
	cl = int32(uint32(ck) >> 8)
	if cl != 0 {
		goto V
	}
	fx = 0
W:
	if cl != 0 {
		goto X
	}
	cm = ck
Y:
	cn = int32(uint32(cm) >> 4)
	if cn != 0 {
		goto Z
	}
	fy = 0
aa:
	if cn != 0 {
		goto ab
	}
	co = cm
ac:
	cp = int32(uint32(co) >> 2)
	if cp != 0 {
		goto ad
	}
	fz = 0
ae:
	if cp != 0 {
		goto af
	}
	fA = co
ag:
	Y = b7<<5 | base.B2i32(ci != fu) | fw | fx | fy | fz + base.B2i32(1 < uint32(fA))
r:
	if Y == 160 {
		goto k
	}
	if Y == 224 {
		goto k
	}
	if Y == 256 {
		goto k
	}
	Fn14959(m)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	Fn14960(m, 8980864, 374, 8404524)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	fB = 0
	Fn14961(m, 10, 102, fB, fB)
	a = m.M
	la = m.ExcPending
	if la == 0 {
		b3 = -1
		b4 = e
		goto j
	}
a:
	return 0
k:
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cq = 0
	cr = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cs = cr - 1
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	if lb&4 != 0 {
		goto ah
	}
	if cr == 0 {
		goto ai
	}
	ld = *(*int32)(unsafe.Add(a, uint32(at)))
	cD = *(*int32)(unsafe.Add(a, uint32(ld+cs<<2)))
	fU = 0
	fV = 16
	cE = int32(uint32(cD) >> (uint(fV) % 32))
	if cE != 0 {
		goto aj
	}
	fW = fU
ak:
	if cE != 0 {
		goto al
	}
	cF = cD
am:
	cG = int32(uint32(cF) >> 8)
	if cG != 0 {
		goto an
	}
	fX = 0
ao:
	if cG != 0 {
		goto ap
	}
	cH = cF
aq:
	cI = int32(uint32(cH) >> 4)
	if cI != 0 {
		goto ar
	}
	fY = 0
as:
	if cI != 0 {
		goto at
	}
	cJ = cH
au:
	cK = int32(uint32(cJ) >> 2)
	if cK != 0 {
		goto av
	}
	fZ = 0
aw:
	if cK != 0 {
		goto ax
	}
	f0 = cJ
ay:
	cL = cs<<5 | base.B2i32(cD != fU) | fW | fX | fY | fZ + base.B2i32(1 < uint32(f0))
s:
	if 10001 <= cL {
		goto az
	}
	d = Fn14340(m)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	c = Fn14340(m)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	g = Fn14340(m)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	b = Fn14312(m, 0)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if d == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	if c == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	if g == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	if b == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	f2 = e + 12
	f3 = e + 8
	if f2 != 0 {
		goto aA
	}
aB:
	if f3 != 0 {
		goto aC
	}
aD:
	Q = 0
	ln = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+4))
	if lo == Q {
		J = Q
		K = b
		L = e
		N = d
		O = c
		P = g
		goto d
	}
	lp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+12))
	if lq != 0 {
		J = Q
		K = b
		L = e
		N = d
		O = c
		P = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cM = 0
	lr = m.G0
	j = lr - 16
	if aa != 0 {
		goto aE
	}
	f4 = cM
aF:
	if f4 == 0 {
		goto aG
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if ls&4 == 0 {
		goto aH
	}
aI:
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if ab < ac {
		goto aJ
	}
	w = ac
aK:
	if w <= 0 {
		aX = cM
		goto aL
	}
	cN = aV
	f6 = cM
	cO = aU
	f7 = w
aM:
	au = *(*int32)(unsafe.Add(a, uint32(cN)))
	av = *(*int32)(unsafe.Add(a, uint32(cO)))
	f8 = au ^ av
	f9 = 31
	cP = (au - av ^ av | f8 ^ au) >> (uint(f9) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cP
	ga = -1
	gb = cP ^ ga
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gb
	cQ = (av ^ (au ^ (av - au) | f8)) >> (uint(f9) % 32)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cQ
	gc = cQ ^ ga
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gc
	gd = 1
	ge = gc&(cP|f6&gb) | cQ&gd
	gf = 4
	gg = f7 - gd
	if gg != 0 {
		cN = cN + gf
		f6 = ge
		cO = cO + gf
		f7 = gg
		goto aM
	}
	aX = ge
aL:
	if ab <= ac {
		aw = aX
		goto t
	}
	gq = ab - w
	if gq&1 != 0 {
		goto aN
	}
	cU = aX
	cV = w
aO:
	if gq == 1 {
		aw = cU
		goto t
	}
	aZ = aV + cV<<2
	gt = ab - cV
	gu = cU
aP:
	lw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if lw != 0 {
		goto aQ
	}
	a0 = -1
aR:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a0
	gv = -1
	gw = a0 ^ gv
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gw
	lx = *(*int32)(unsafe.Add(a, uint32(aZ+4)))
	if lx != 0 {
		goto aS
	}
	a1 = gv
aT:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a1
	gx = a1 ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gx
	gy = 1
	gz = gx&gy | a1&(gw&gy|gu&a0)
	gA = gt - 2
	if gA != 0 {
		aZ = aZ + 8
		gt = gA
		gu = gz
		goto aP
	}
	aw = gz
t:
	if ac <= ab {
		R = aw
		goto e
	}
	gB = ac - w
	if gB&1 != 0 {
		goto aU
	}
	cW = aw
	cX = w
aV:
	if gB == 1 {
		R = cW
		goto e
	}
	a3 = aU + cX<<2
	gD = ac - cX
	gE = cW
aW:
	lz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if lz != 0 {
		goto aX
	}
	a4 = -1
aY:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a4
	gF = -1
	gG = a4 ^ gF
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gG
	lA = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if lA != 0 {
		goto aZ
	}
	a5 = gF
a0:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a5
	gH = a5 ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gH
	gI = gH | a5&(gG|gE&a4)
	gJ = gD - 2
	if gJ != 0 {
		a3 = a3 + 8
		gD = gJ
		gE = gI
		goto aW
	}
	R = gI
e:
	gK = R
a1:
	if 0 <= gK {
		J = Q
		K = b
		L = e
		N = d
		O = c
		P = g
		goto d
	}
	lB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	if lC == 0 {
		J = Q
		K = b
		L = e
		N = d
		O = c
		P = g
		goto d
	}
	lD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+12))
	if lE != 0 {
		J = Q
		K = b
		L = e
		N = d
		O = c
		P = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	cY = 0
	lF = m.G0
	k = lF - 16
	if ae != 0 {
		goto a2
	}
	gL = cY
a3:
	if gL == 0 {
		goto a4
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	if lG&4 == 0 {
		goto a5
	}
a6:
	af = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if af < ag {
		goto a7
	}
	x = ag
a8:
	if x <= 0 {
		a9 = cY
		goto a9
	}
	cZ = a7
	gN = cY
	c0 = a6
	gO = x
ba:
	ax = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ay = *(*int32)(unsafe.Add(a, uint32(c0)))
	gP = ax ^ ay
	gQ = 31
	c1 = (ax - ay ^ ay | gP ^ ax) >> (uint(gQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c1
	gR = -1
	gS = c1 ^ gR
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gS
	c2 = (ay ^ (ax ^ (ay - ax) | gP)) >> (uint(gQ) % 32)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c2
	gT = c2 ^ gR
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = gT
	gU = 1
	gV = gT&(c1|gN&gS) | c2&gU
	gW = 4
	gX = gO - gU
	if gX != 0 {
		cZ = cZ + gW
		gN = gV
		c0 = c0 + gW
		gO = gX
		goto ba
	}
	a9 = gV
a9:
	if af <= ag {
		az = a9
		goto u
	}
	g6 = af - x
	if g6&1 != 0 {
		goto bb
	}
	c6 = a9
	c7 = x
bc:
	if g6 == 1 {
		az = c6
		goto u
	}
	bb = a7 + c7<<2
	g9 = af - c7
	ha = c6
bd:
	lK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if lK != 0 {
		goto be
	}
	bc = -1
bf:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bc
	hb = -1
	hc = bc ^ hb
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hc
	lL = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	if lL != 0 {
		goto bg
	}
	bd = hb
bh:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bd
	hd = bd ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hd
	he = 1
	hf = hd&he | bd&(hc&he|ha&bc)
	hg = g9 - 2
	if hg != 0 {
		bb = bb + 8
		g9 = hg
		ha = hf
		goto bd
	}
	az = hf
u:
	if ag <= af {
		S = az
		goto f
	}
	hh = ag - x
	if hh&1 != 0 {
		goto bi
	}
	c8 = az
	c9 = x
bj:
	if hh == 1 {
		S = c8
		goto f
	}
	bf = a6 + c9<<2
	hj = ag - c9
	hk = c8
bk:
	lN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if lN != 0 {
		goto bl
	}
	bg = -1
bm:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bg
	hl = -1
	hm = bg ^ hl
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hm
	lO = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	if lO != 0 {
		goto bn
	}
	bh = hl
bo:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bh
	hn = bh ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hn
	ho = hn | bh&(hm|hk&bg)
	hp = hj - 2
	if hp != 0 {
		bf = bf + 8
		hj = hp
		hk = ho
		goto bk
	}
	S = ho
f:
	hq = S
bp:
	if 0 <= hq {
		J = Q
		K = b
		L = e
		N = d
		O = c
		P = g
		goto d
	}
	lP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	lQ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	lR = Fn14396(m, c, lP, lQ, b)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if lR == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	hr = int32(uint32(Y) >> 3)
	if l1 < hr {
		goto bq
	}
	hs = hr
br:
	lT = Fn14349(m, l0, hs, d)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	if lT == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	lV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	lW = Fn14391(m, d, d, c, lV, b)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	if lW == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	lY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lZ = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	l4 = Fn14391(m, c, lY, c, lZ, b)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	if l4 == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+72)))
	if l6&1 != 0 {
		goto bs
	}
	aA = 0
bt:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ma = *(*int32)(unsafe.Add(a, uint32(l3)+92))
	hu = *(*int32)(unsafe.Add(a, uint32(ma)+16))
	if hu != 0 {
		goto bu
	}
	md = m.G0
	I = md - 256
	m.G0 = I
	me = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if me <= 0 {
		goto bv
	}
	mf = *(*int32)(unsafe.Add(a, uint32(h)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	hv = mg & 1
bw:
	if hv == 0 {
		goto bx
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dc = db - 1
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if mk&4 != 0 {
		goto by
	}
	if db == 0 {
		goto bz
	}
	mm = *(*int32)(unsafe.Add(a, uint32(d)))
	dn = *(*int32)(unsafe.Add(a, uint32(mm+dc<<2)))
	hP = 0
	hQ = 16
	do = int32(uint32(dn) >> (uint(hQ) % 32))
	if do != 0 {
		goto bA
	}
	hR = hP
bB:
	if do != 0 {
		goto bC
	}
	dp = dn
bD:
	dq = int32(uint32(dp) >> 8)
	if dq != 0 {
		goto bE
	}
	hS = 0
bF:
	if dq != 0 {
		goto bG
	}
	dr = dp
bH:
	ds = int32(uint32(dr) >> 4)
	if ds != 0 {
		goto bI
	}
	hT = 0
bJ:
	if ds != 0 {
		goto bK
	}
	dt = dr
bL:
	du = int32(uint32(dt) >> 2)
	if du != 0 {
		goto bM
	}
	hU = 0
bN:
	if du != 0 {
		goto bO
	}
	hV = dt
bP:
	E = dc<<5 | base.B2i32(dn != hP) | hR | hS | hT | hU + base.B2i32(1 < uint32(hV))
v:
	dv = 0
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = dw - 1
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if mn&4 != 0 {
		goto bQ
	}
	if dw == 0 {
		goto bR
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c)))
	dI = *(*int32)(unsafe.Add(a, uint32(mp+dx<<2)))
	ie = 0
	ig = 16
	dJ = int32(uint32(dI) >> (uint(ig) % 32))
	if dJ != 0 {
		goto bS
	}
	ih = ie
bT:
	if dJ != 0 {
		goto bU
	}
	dK = dI
bV:
	dL = int32(uint32(dK) >> 8)
	if dL != 0 {
		goto bW
	}
	ii = 0
bX:
	if dL != 0 {
		goto bY
	}
	dM = dK
bZ:
	dN = int32(uint32(dM) >> 4)
	if dN != 0 {
		goto b0
	}
	ij = 0
b1:
	if dN != 0 {
		goto b2
	}
	dO = dM
b3:
	dP = int32(uint32(dO) >> 2)
	if dP != 0 {
		goto b4
	}
	ik = 0
b5:
	if dP != 0 {
		goto b6
	}
	il = dO
b7:
	F = dx<<5 | base.B2i32(dI != ie) | ih | ii | ij | ik + base.B2i32(1 < uint32(il))
w:
	if E|F == 0 {
		goto b8
	}
	Fn14317(m, b)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	bk = Fn14319(m, b)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	G = Fn14319(m, b)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	ah = Fn14319(m, b)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+128)) = ah
	T = Fn14319(m, b)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = T
	if T == 0 {
		o = i
		q = i
		goto b
	}
	if aA == 0 {
		goto b9
	}
	f = aA
ca:
	im = 6
	if 671 < E {
		ai = im
		goto l
	}
	if 239 < E {
		ai = 5
		goto l
	}
	if 79 < E {
		ai = 4
		goto l
	}
	if 23 < E {
		goto cb
	}
	in = 1
cc:
	ai = in
l:
	if 671 < F {
		aj = im
		goto m
	}
	if 239 < F {
		goto cd
	}
	if 79 < F {
		goto ce
	}
	if 23 < F {
		goto cf
	}
	io = 1
cg:
	aj = io
m:
	mA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if mA == 0 {
		goto ch
	}
ci:
	mL = Fn14329(m, 0, ah, C, h, b)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	if mL == 0 {
		o = i
		q = f
		goto b
	}
	d2 = ah
cj:
	mN = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	if mN == 0 {
		goto x
	}
	mO = Fn14374(m, ah, d2, f, b)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	if mO == 0 {
		o = i
		q = f
		goto b
	}
	if 2 <= uint32(ai) {
		goto ck
	}
cl:
	mW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if mW == 0 {
		goto cm
	}
cn:
	m7 = Fn14329(m, 0, T, B, h, b)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	if m7 == 0 {
		goto n
	}
	ei = T
co:
	m9 = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	if m9 == 0 {
		goto x
	}
	na = Fn14374(m, T, ei, f, b)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	if na == 0 {
		o = i
		q = f
		goto b
	}
	if 2 <= uint32(aj) {
		goto cp
	}
cq:
	ni = Fn14374(m, G, 23344248, f, b)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	if ni == 0 {
		o = i
		q = f
		goto b
	}
	if F < E {
		goto cr
	}
	aH = F
cs:
	if 0 < aH {
		goto ct
	}
cu:
	nK = Fn14401(m, g, G, f, b)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	o = base.B2i32(nK != 0)
	q = f
b:
	if aA != 0 {
		j9 = o
		goto cv
	}
	eO = o
	eP = q
y:
	Fn14405(m, eP)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	j9 = eO
cv:
	if b != 0 {
		goto cw
	}
z:
	eX = j9
A:
	m.G0 = I + 256
	if eX == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	bO = b
	bP = e
	D = d
	eY = c
	bQ = g
cx:
	nV = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	nW = Fn14329(m, 0, D, bQ, nV, bO)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	if nW == 0 {
		r = bO
		s = bP
		t = D
		u = eY
		v = bQ
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	eZ = 0
	nY = m.G0
	p = nY - 16
	if aq != 0 {
		goto cy
	}
	ki = eZ
cz:
	if ki == 0 {
		goto cA
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aq)))
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if nZ&4 == 0 {
		goto cB
	}
cC:
	ar = *(*int32)(unsafe.Add(a, uint32(D)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar < as {
		goto cD
	}
	A = as
cE:
	if A <= 0 {
		bU = eZ
		goto cF
	}
	e0 = bS
	kk = eZ
	e1 = bR
	kl = A
cG:
	aP = *(*int32)(unsafe.Add(a, uint32(e0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e1)))
	km = aP ^ aQ
	kn = 31
	e2 = (aP - aQ ^ aQ | km ^ aP) >> (uint(kn) % 32)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e2
	ko = -1
	kp = e2 ^ ko
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kp
	e3 = (aQ ^ (aP ^ (aQ - aP) | km)) >> (uint(kn) % 32)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e3
	kq = e3 ^ ko
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kq
	kr = 1
	ks = kq&(e2|kk&kp) | e3&kr
	kt = 4
	ku = kl - kr
	if ku != 0 {
		e0 = e0 + kt
		kk = ks
		e1 = e1 + kt
		kl = ku
		goto cG
	}
	bU = ks
cF:
	if ar <= as {
		aR = bU
		goto B
	}
	kD = ar - A
	if kD&1 != 0 {
		goto cH
	}
	e7 = bU
	e8 = A
cI:
	if kD == 1 {
		aR = e7
		goto B
	}
	bW = bS + e8<<2
	kG = ar - e8
	kH = e7
cJ:
	n3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if n3 != 0 {
		goto cK
	}
	bX = -1
cL:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bX
	kI = -1
	kJ = bX ^ kI
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kJ
	n4 = *(*int32)(unsafe.Add(a, uint32(bW+4)))
	if n4 != 0 {
		goto cM
	}
	bY = kI
cN:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bY
	kK = bY ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kK
	kL = 1
	kM = kK&kL | bY&(kJ&kL|kH&bX)
	kN = kG - 2
	if kN != 0 {
		bW = bW + 8
		kG = kN
		kH = kM
		goto cJ
	}
	aR = kM
B:
	if as <= ar {
		W = aR
		goto g
	}
	kO = as - A
	if kO&1 != 0 {
		goto cO
	}
	e9 = aR
	fa = A
cP:
	if kO == 1 {
		W = e9
		goto g
	}
	b0 = bR + fa<<2
	kQ = as - fa
	kR = e9
cQ:
	n6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if n6 != 0 {
		goto cR
	}
	b1 = -1
cS:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b1
	kS = -1
	kT = b1 ^ kS
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kT
	n7 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	if n7 != 0 {
		goto cT
	}
	b2 = kS
cU:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b2
	kU = b2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kU
	kV = kU | b2&(kT|kR&b1)
	kW = kQ - 2
	if kW != 0 {
		b0 = b0 + 8
		kQ = kW
		kR = kV
		goto cQ
	}
	W = kV
g:
	kX = W
cV:
	J = base.B2i32(kX == 0)
	K = bO
	L = bP
	N = D
	O = eY
	P = bQ
d:
	Fn14316(m, K)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	Fn14339(m, N)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	Fn14339(m, O)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	Fn14339(m, P)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	b3 = J
	b4 = L
	goto j
P:
	fc = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if 0 < fc {
		goto cW
	}
	fs = b5
cX:
	if b6 != 0 {
		goto cY
	}
	ft = 0
cZ:
	Y = ft
	goto r
cW:
	k6 = *(*int32)(unsafe.Add(a, uint32(X)))
	b8 = k6
	aS = b7
	fd = b5
	fe = fc
	ff = b5
c0:
	if aS != 0 {
		goto c1
	}
	b9 = -1
c2:
	fg = 0
	fh = 16
	ca = *(*int32)(unsafe.Add(a, uint32(b8)))
	cb = int32(uint32(ca) >> (uint(fh) % 32))
	if cb != 0 {
		goto c3
	}
	fi = fg
c4:
	fj = 0
	if cb != 0 {
		goto c5
	}
	cc = ca
c6:
	cd = int32(uint32(cc) >> 8)
	if cd != 0 {
		goto c7
	}
	fk = fj
c8:
	if cd != 0 {
		goto c9
	}
	ce = cc
da:
	cf = int32(uint32(ce) >> 4)
	if cf != 0 {
		goto db
	}
	fl = 0
dc:
	if cf != 0 {
		goto dd
	}
	cg = ce
de:
	ch = int32(uint32(cg) >> 2)
	if ch != 0 {
		goto df
	}
	fm = 0
dg:
	if ch != 0 {
		goto dh
	}
	fn = cg
di:
	if aS != 0 {
		goto dj
	}
	fo = fi | base.B2i32(ca != fj) | fk | fl | fm + base.B2i32(1 < uint32(fn))
dk:
	fp = (b9^-1)&32 + fd + fo
	fq = 1
	fr = fe - fq
	if fr != 0 {
		b8 = b8 + 4
		aS = aS - fq
		fd = fp
		fe = fr
		ff = b9
		goto c0
	}
	fs = fp
	goto cX
c1:
	b9 = ff
	goto c2
c3:
	fi = fh
	goto c4
c5:
	cc = cb
	goto c6
c7:
	fk = 8
	goto c8
c9:
	ce = cd
	goto da
db:
	fl = 4
	goto dc
dd:
	cg = cf
	goto de
df:
	fm = 2
	goto dg
dh:
	fn = ch
	goto di
dj:
	fo = fg
	goto dk
cY:
	ft = fs
	goto cZ
Q:
	Y = 0
	goto r
R:
	fw = fv
	goto S
T:
	ck = cj
	goto U
V:
	fx = 8
	goto W
X:
	cm = cl
	goto Y
Z:
	fy = 4
	goto aa
ab:
	co = cn
	goto ac
ad:
	fz = 2
	goto ae
af:
	fA = cp
	goto ag
ah:
	fC = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if 0 < fC {
		goto dl
	}
	fS = cq
dm:
	if cr != 0 {
		goto dn
	}
	fT = 0
do:
	cL = fT
	goto s
dl:
	lc = *(*int32)(unsafe.Add(a, uint32(at)))
	ct = lc
	aT = cs
	fD = cq
	fE = fC
	fF = cq
dp:
	if aT != 0 {
		goto dq
	}
	cu = -1
dr:
	fG = 0
	fH = 16
	cv = *(*int32)(unsafe.Add(a, uint32(ct)))
	cw = int32(uint32(cv) >> (uint(fH) % 32))
	if cw != 0 {
		goto ds
	}
	fI = fG
dt:
	fJ = 0
	if cw != 0 {
		goto du
	}
	cx = cv
dv:
	cy = int32(uint32(cx) >> 8)
	if cy != 0 {
		goto dw
	}
	fK = fJ
dx:
	if cy != 0 {
		goto dy
	}
	cz = cx
dz:
	cA = int32(uint32(cz) >> 4)
	if cA != 0 {
		goto dA
	}
	fL = 0
dB:
	if cA != 0 {
		goto dC
	}
	cB = cz
dD:
	cC = int32(uint32(cB) >> 2)
	if cC != 0 {
		goto dE
	}
	fM = 0
dF:
	if cC != 0 {
		goto dG
	}
	fN = cB
dH:
	if aT != 0 {
		goto dI
	}
	fO = fI | base.B2i32(cv != fJ) | fK | fL | fM + base.B2i32(1 < uint32(fN))
dJ:
	fP = (cu^-1)&32 + fD + fO
	fQ = 1
	fR = fE - fQ
	if fR != 0 {
		ct = ct + 4
		aT = aT - fQ
		fD = fP
		fE = fR
		fF = cu
		goto dp
	}
	fS = fP
	goto dm
dq:
	cu = fF
	goto dr
ds:
	fI = fH
	goto dt
du:
	cx = cw
	goto dv
dw:
	fK = 8
	goto dx
dy:
	cz = cy
	goto dz
dA:
	fL = 4
	goto dB
dC:
	cB = cA
	goto dD
dE:
	fM = 2
	goto dF
dG:
	fN = cC
	goto dH
dI:
	fO = fG
	goto dJ
dn:
	fT = fS
	goto do
ai:
	cL = 0
	goto s
aj:
	fW = fV
	goto ak
al:
	cF = cE
	goto am
an:
	fX = 8
	goto ao
ap:
	cH = cG
	goto aq
ar:
	fY = 4
	goto as
at:
	cJ = cI
	goto au
av:
	fZ = 2
	goto aw
ax:
	f0 = cK
	goto ay
az:
	Fn14959(m)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	Fn14960(m, 8980864, 379, 8404524)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	f1 = 0
	Fn14961(m, 10, 103, f1, f1)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	b3 = -1
	b4 = e
	goto j
c:
	Fn14959(m)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	Fn14960(m, 8980864, 453, 8404524)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	kY = 0
	Fn14961(m, 10, 524291, kY, kY)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	J = -1
	K = r
	L = s
	N = t
	O = u
	P = v
	goto d
aA:
	ll = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = ll
	goto aB
aC:
	lm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(f3))) = lm
	goto aD
aE:
	f4 = Z
	goto aF
aG:
	f5 = 0
	gK = base.B2i32(aa == f5) - base.B2i32(Z == f5)
	goto a1
dK:
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gh = aW - lu
	if gh != 0 {
		R = gh
		goto e
	}
	cR = 0
	if aW <= cR {
		R = cR
		goto e
	}
	gi = aW<<2 - 4
	cS = gi + aU
	gj = aW + 1
	cT = aV + gi
dL:
	gk = *(*int32)(unsafe.Add(a, uint32(cT)))
	gl = *(*int32)(unsafe.Add(a, uint32(cS)))
	if gk == gl {
		goto dM
	}
	if uint32(gl) < uint32(gk) {
		goto dN
	}
	gp = -1
dO:
	R = gp
	goto e
aH:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if lt&4 == 0 {
		goto dK
	}
	goto aI
aJ:
	w = ab
	goto aK
dM:
	gm = 4
	gn = gj - 1
	if 2 <= gn {
		cS = cS - gm
		gj = gn
		cT = cT - gm
		goto dL
	}
	R = cR
	goto e
dN:
	gp = 1
	goto dO
aN:
	lv = *(*int32)(unsafe.Add(a, uint32(aV+w<<2)))
	if lv != 0 {
		goto dP
	}
	aY = -1
dQ:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aY
	gr = aY ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gr
	gs = 1
	cU = gr&gs | aY&aX
	cV = w + gs
	goto aO
dP:
	aY = 0
	goto dQ
aQ:
	a0 = 0
	goto aR
aS:
	a1 = 0
	goto aT
aU:
	ly = *(*int32)(unsafe.Add(a, uint32(aU+w<<2)))
	if ly != 0 {
		goto dR
	}
	a2 = -1
dS:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2
	gC = a2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = gC
	cW = gC | a2&aw
	cX = w + 1
	goto aV
dR:
	a2 = 0
	goto dS
aX:
	a4 = 0
	goto aY
aZ:
	a5 = 0
	goto a0
a2:
	gL = ad
	goto a3
a4:
	gM = 0
	hq = base.B2i32(ae == gM) - base.B2i32(ad == gM)
	goto bp
dT:
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gY = a8 - lI
	if gY != 0 {
		S = gY
		goto f
	}
	c3 = 0
	if a8 <= c3 {
		S = c3
		goto f
	}
	gZ = a8<<2 - 4
	c4 = gZ + a6
	g0 = a8 + 1
	c5 = a7 + gZ
dU:
	g1 = *(*int32)(unsafe.Add(a, uint32(c5)))
	g2 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if g1 == g2 {
		goto dV
	}
	if uint32(g2) < uint32(g1) {
		goto dW
	}
	g5 = -1
dX:
	S = g5
	goto f
a5:
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if lH&4 == 0 {
		goto dT
	}
	goto a6
a7:
	x = af
	goto a8
dV:
	g3 = 4
	g4 = g0 - 1
	if 2 <= g4 {
		c4 = c4 - g3
		g0 = g4
		c5 = c5 - g3
		goto dU
	}
	S = c3
	goto f
dW:
	g5 = 1
	goto dX
bb:
	lJ = *(*int32)(unsafe.Add(a, uint32(a7+x<<2)))
	if lJ != 0 {
		goto dY
	}
	ba = -1
dZ:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ba
	g7 = ba ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g7
	g8 = 1
	c6 = g7&g8 | ba&a9
	c7 = x + g8
	goto bc
dY:
	ba = 0
	goto dZ
be:
	bc = 0
	goto bf
bg:
	bd = 0
	goto bh
bi:
	lM = *(*int32)(unsafe.Add(a, uint32(a6+x<<2)))
	if lM != 0 {
		goto d0
	}
	be = -1
d1:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = be
	hi = be ^ -1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = hi
	c8 = hi | be&az
	c9 = x + 1
	goto bj
d0:
	be = 0
	goto d1
bl:
	bg = 0
	goto bm
bn:
	bh = 0
	goto bo
bq:
	hs = l1
	goto br
bs:
	l7 = *(*int32)(unsafe.Add(a, uint32(l3)+96))
	l8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ht = Fn14408(m, l3+76, l7, l8, b)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	if ht == 0 {
		r = b
		s = e
		t = d
		u = c
		v = g
		goto c
	}
	aA = ht
	goto bt
bu:
	mb = m.T0[hu].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l3, g, C, d, B, c, h, b, aA)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	if mb != 0 {
		bO = b
		bP = e
		D = d
		eY = c
		bQ = g
		goto cx
	}
	r = b
	s = e
	t = d
	u = c
	v = g
	goto c
bv:
	hv = 0
	goto bw
bx:
	Fn14959(m)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	Fn14960(m, 8988478, 35, 8456663)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	hw = 0
	Fn14961(m, 3, 102, hw, hw)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	eX = i
	goto A
by:
	hx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < hx {
		goto d2
	}
	hN = da
d3:
	if db != 0 {
		goto d4
	}
	hO = 0
d5:
	E = hO
	goto v
d2:
	ml = *(*int32)(unsafe.Add(a, uint32(d)))
	dd = ml
	bi = dc
	hy = da
	hz = hx
	hA = da
d6:
	if bi != 0 {
		goto d7
	}
	de = -1
d8:
	hB = 0
	hC = 16
	df = *(*int32)(unsafe.Add(a, uint32(dd)))
	dg = int32(uint32(df) >> (uint(hC) % 32))
	if dg != 0 {
		goto d9
	}
	hD = hB
ea:
	hE = 0
	if dg != 0 {
		goto eb
	}
	dh = df
ec:
	di = int32(uint32(dh) >> 8)
	if di != 0 {
		goto ed
	}
	hF = hE
ee:
	if di != 0 {
		goto ef
	}
	dj = dh
eg:
	dk = int32(uint32(dj) >> 4)
	if dk != 0 {
		goto eh
	}
	hG = 0
ei:
	if dk != 0 {
		goto ej
	}
	dl = dj
ek:
	dm = int32(uint32(dl) >> 2)
	if dm != 0 {
		goto el
	}
	hH = 0
em:
	if dm != 0 {
		goto en
	}
	hI = dl
eo:
	if bi != 0 {
		goto ep
	}
	hJ = hD | base.B2i32(df != hE) | hF | hG | hH + base.B2i32(1 < uint32(hI))
eq:
	hK = (de^-1)&32 + hy + hJ
	hL = 1
	hM = hz - hL
	if hM != 0 {
		dd = dd + 4
		bi = bi - hL
		hy = hK
		hz = hM
		hA = de
		goto d6
	}
	hN = hK
	goto d3
d7:
	de = hA
	goto d8
d9:
	hD = hC
	goto ea
eb:
	dh = dg
	goto ec
ed:
	hF = 8
	goto ee
ef:
	dj = di
	goto eg
eh:
	hG = 4
	goto ei
ej:
	dl = dk
	goto ek
el:
	hH = 2
	goto em
en:
	hI = dm
	goto eo
ep:
	hJ = hB
	goto eq
d4:
	hO = hN
	goto d5
bz:
	E = 0
	goto v
bA:
	hR = hQ
	goto bB
bC:
	dp = do
	goto bD
bE:
	hS = 8
	goto bF
bG:
	dr = dq
	goto bH
bI:
	hT = 4
	goto bJ
bK:
	dt = ds
	goto bL
bM:
	hU = 2
	goto bN
bO:
	hV = du
	goto bP
bQ:
	hW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < hW {
		goto er
	}
	ic = dv
es:
	if dw != 0 {
		goto et
	}
	id = 0
eu:
	F = id
	goto w
er:
	mo = *(*int32)(unsafe.Add(a, uint32(c)))
	dy = mo
	bj = dx
	hX = dv
	hY = hW
	hZ = dv
ev:
	if bj != 0 {
		goto ew
	}
	dz = -1
ex:
	h0 = 0
	h1 = 16
	dA = *(*int32)(unsafe.Add(a, uint32(dy)))
	dB = int32(uint32(dA) >> (uint(h1) % 32))
	if dB != 0 {
		goto ey
	}
	h2 = h0
ez:
	h3 = 0
	if dB != 0 {
		goto eA
	}
	dC = dA
eB:
	dD = int32(uint32(dC) >> 8)
	if dD != 0 {
		goto eC
	}
	h4 = h3
eD:
	if dD != 0 {
		goto eE
	}
	dE = dC
eF:
	dF = int32(uint32(dE) >> 4)
	if dF != 0 {
		goto eG
	}
	h5 = 0
eH:
	if dF != 0 {
		goto eI
	}
	dG = dE
eJ:
	dH = int32(uint32(dG) >> 2)
	if dH != 0 {
		goto eK
	}
	h6 = 0
eL:
	if dH != 0 {
		goto eM
	}
	h7 = dG
eN:
	if bj != 0 {
		goto eO
	}
	h8 = h2 | base.B2i32(dA != h3) | h4 | h5 | h6 + base.B2i32(1 < uint32(h7))
eP:
	h9 = (dz^-1)&32 + hX + h8
	ia = 1
	ib = hY - ia
	if ib != 0 {
		dy = dy + 4
		bj = bj - ia
		hX = h9
		hY = ib
		hZ = dz
		goto ev
	}
	ic = h9
	goto es
ew:
	dz = hZ
	goto ex
ey:
	h2 = h1
	goto ez
eA:
	dC = dB
	goto eB
eC:
	h4 = 8
	goto eD
eE:
	dE = dD
	goto eF
eG:
	h5 = 4
	goto eH
eI:
	dG = dF
	goto eJ
eK:
	h6 = 2
	goto eL
eM:
	h7 = dH
	goto eN
eO:
	h8 = h0
	goto eP
et:
	id = ic
	goto eu
bR:
	F = 0
	goto w
bS:
	ih = ig
	goto bT
bU:
	dK = dJ
	goto bV
bW:
	ii = 8
	goto bX
bY:
	dM = dL
	goto bZ
b0:
	ij = 4
	goto b1
b2:
	dO = dN
	goto b3
b4:
	ik = 2
	goto b5
b6:
	il = dP
	goto b7
b8:
	mq = Fn14348(m, g, 1)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	eX = mq
	goto A
b9:
	bl = Fn14404(m)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	if bl == 0 {
		goto eQ
	}
	my = Fn14406(m, bl, h, b)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if my == 0 {
		eO = i
		eP = bl
		goto y
	}
	f = bl
	goto ca
eQ:
	eO = i
	eP = 0
	goto y
cb:
	in = 3
	goto cc
cd:
	aj = 5
	goto m
ce:
	aj = 4
	goto m
cf:
	io = 3
	goto cg
ch:
	dQ = 0
	mB = m.G0
	l = mB - 16
	if h != 0 {
		goto eR
	}
	ip = dQ
eS:
	if ip == 0 {
		goto eT
	}
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if mC&4 == 0 {
		goto eU
	}
eV:
	ak = *(*int32)(unsafe.Add(a, uint32(C)+4))
	al = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ak < al {
		goto eW
	}
	y = al
eX:
	if y <= 0 {
		bp = dQ
		goto eY
	}
	dR = bn
	ir = dQ
	dS = bm
	is = y
eZ:
	aB = *(*int32)(unsafe.Add(a, uint32(dR)))
	aC = *(*int32)(unsafe.Add(a, uint32(dS)))
	it = aB ^ aC
	iu = 31
	dT = (aB - aC ^ aC | it ^ aB) >> (uint(iu) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dT
	iv = -1
	iw = dT ^ iv
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iw
	dU = (aC ^ (aB ^ (aC - aB) | it)) >> (uint(iu) % 32)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = dU
	ix = dU ^ iv
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ix
	iy = 1
	iz = ix&(dT|ir&iw) | dU&iy
	iA = 4
	iB = is - iy
	if iB != 0 {
		dR = dR + iA
		ir = iz
		dS = dS + iA
		is = iB
		goto eZ
	}
	bp = iz
eY:
	if ak <= al {
		aD = bp
		goto C
	}
	iK = ak - y
	if iK&1 != 0 {
		goto e0
	}
	dY = bp
	dZ = y
e1:
	if iK == 1 {
		aD = dY
		goto C
	}
	br = bn + dZ<<2
	iN = ak - dZ
	iO = dY
e2:
	mG = *(*int32)(unsafe.Add(a, uint32(br)))
	if mG != 0 {
		goto e3
	}
	bs = -1
e4:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bs
	iP = -1
	iQ = bs ^ iP
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iQ
	mH = *(*int32)(unsafe.Add(a, uint32(br+4)))
	if mH != 0 {
		goto e5
	}
	bt = iP
e6:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bt
	iR = bt ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iR
	iS = 1
	iT = iR&iS | bt&(iQ&iS|iO&bs)
	iU = iN - 2
	if iU != 0 {
		br = br + 8
		iN = iU
		iO = iT
		goto e2
	}
	aD = iT
C:
	if al <= ak {
		U = aD
		goto h
	}
	iV = al - y
	if iV&1 != 0 {
		goto e7
	}
	d0 = aD
	d1 = y
e8:
	if iV == 1 {
		U = d0
		goto h
	}
	bv = bm + d1<<2
	iX = al - d1
	iY = d0
e9:
	mJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if mJ != 0 {
		goto fa
	}
	bw = -1
fb:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bw
	iZ = -1
	i0 = bw ^ iZ
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i0
	mK = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	if mK != 0 {
		goto fc
	}
	bx = iZ
fd:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bx
	i1 = bx ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i1
	i2 = i1 | bx&(i0|iY&bw)
	i3 = iX - 2
	if i3 != 0 {
		bv = bv + 8
		iX = i3
		iY = i2
		goto e9
	}
	U = i2
h:
	i4 = U
fe:
	if i4 < 0 {
		d2 = C
		goto cj
	}
	goto ci
eR:
	ip = C
	goto eS
eT:
	iq = 0
	i4 = base.B2i32(h == iq) - base.B2i32(C == iq)
	goto fe
ff:
	bo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iC = bo - mE
	if iC != 0 {
		U = iC
		goto h
	}
	dV = 0
	if bo <= dV {
		U = dV
		goto h
	}
	iD = bo<<2 - 4
	dW = iD + bm
	iE = bo + 1
	dX = bn + iD
fg:
	iF = *(*int32)(unsafe.Add(a, uint32(dX)))
	iG = *(*int32)(unsafe.Add(a, uint32(dW)))
	if iF == iG {
		goto fh
	}
	if uint32(iG) < uint32(iF) {
		goto fi
	}
	iJ = -1
fj:
	U = iJ
	goto h
eU:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if mD&4 == 0 {
		goto ff
	}
	goto eV
eW:
	y = ak
	goto eX
fh:
	iH = 4
	iI = iE - 1
	if 2 <= iI {
		dW = dW - iH
		iE = iI
		dX = dX - iH
		goto fg
	}
	U = dV
	goto h
fi:
	iJ = 1
	goto fj
e0:
	mF = *(*int32)(unsafe.Add(a, uint32(bn+y<<2)))
	if mF != 0 {
		goto fk
	}
	bq = -1
fl:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bq
	iL = bq ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iL
	iM = 1
	dY = iL&iM | bq&bp
	dZ = y + iM
	goto e1
fk:
	bq = 0
	goto fl
e3:
	bs = 0
	goto e4
e5:
	bt = 0
	goto e6
e7:
	mI = *(*int32)(unsafe.Add(a, uint32(bm+y<<2)))
	if mI != 0 {
		goto fm
	}
	bu = -1
fn:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bu
	iW = bu ^ -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = iW
	d0 = iW | bu&aD
	d1 = y + 1
	goto e8
fm:
	bu = 0
	goto fn
fa:
	bw = 0
	goto fb
fc:
	bx = 0
	goto fd
x:
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j8
	o = 1
	q = f
	goto b
ck:
	mQ = Fn14398(m, bk, ah, ah, f, b)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	if mQ == 0 {
		o = i
		q = f
		goto b
	}
	d3 = I + 128
	d4 = 2
fo:
	i5 = d3 + 4
	d5 = Fn14319(m, b)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i5))) = d5
	if d5 == 0 {
		o = i
		q = f
		goto b
	}
	mT = *(*int32)(unsafe.Add(a, uint32(d3)))
	mU = Fn14398(m, d5, mT, bk, f, b)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if mU == 0 {
		o = i
		q = f
		goto b
	}
	if int32(uint32(d4)>>(uint(ai-1)%32)) == 0 {
		d3 = i5
		d4 = d4 + 1
		goto fo
	}
	goto cl
n:
	o = 0
	q = f
	goto b
cm:
	d6 = 0
	mX = m.G0
	n = mX - 16
	if h != 0 {
		goto fp
	}
	i6 = d6
fq:
	if i6 == 0 {
		goto fr
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if mY&4 == 0 {
		goto fs
	}
ft:
	am = *(*int32)(unsafe.Add(a, uint32(B)+4))
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if am < an {
		goto fu
	}
	z = an
fv:
	if z <= 0 {
		bB = d6
		goto fw
	}
	d7 = bz
	i8 = d6
	d8 = by
	i9 = z
fx:
	aE = *(*int32)(unsafe.Add(a, uint32(d7)))
	aF = *(*int32)(unsafe.Add(a, uint32(d8)))
	ja = aE ^ aF
	jb = 31
	d9 = (aE - aF ^ aF | ja ^ aE) >> (uint(jb) % 32)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = d9
	jc = -1
	jd = d9 ^ jc
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jd
	ea = (aF ^ (aE ^ (aF - aE) | ja)) >> (uint(jb) % 32)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ea
	je = ea ^ jc
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = je
	jf = 1
	jg = je&(d9|i8&jd) | ea&jf
	jh = 4
	ji = i9 - jf
	if ji != 0 {
		d7 = d7 + jh
		i8 = jg
		d8 = d8 + jh
		i9 = ji
		goto fx
	}
	bB = jg
fw:
	if am <= an {
		aG = bB
		goto D
	}
	jr = am - z
	if jr&1 != 0 {
		goto fy
	}
	ee = bB
	ef = z
fz:
	if jr == 1 {
		aG = ee
		goto D
	}
	bD = bz + ef<<2
	ju = am - ef
	jv = ee
fA:
	m2 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if m2 != 0 {
		goto fB
	}
	bE = -1
fC:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bE
	jw = -1
	jx = bE ^ jw
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jx
	m3 = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if m3 != 0 {
		goto fD
	}
	bF = jw
fE:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bF
	jy = bF ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jy
	jz = 1
	jA = jy&jz | bF&(jx&jz|jv&bE)
	jB = ju - 2
	if jB != 0 {
		bD = bD + 8
		ju = jB
		jv = jA
		goto fA
	}
	aG = jA
D:
	if an <= am {
		V = aG
		goto i
	}
	jC = an - z
	if jC&1 != 0 {
		goto fF
	}
	eg = aG
	eh = z
fG:
	if jC == 1 {
		V = eg
		goto i
	}
	bH = by + eh<<2
	jE = an - eh
	jF = eg
fH:
	m5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if m5 != 0 {
		goto fI
	}
	bI = -1
fJ:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bI
	jG = -1
	jH = bI ^ jG
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jH
	m6 = *(*int32)(unsafe.Add(a, uint32(bH+4)))
	if m6 != 0 {
		goto fK
	}
	bJ = jG
fL:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bJ
	jI = bJ ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jI
	jJ = jI | bJ&(jH|jF&bI)
	jK = jE - 2
	if jK != 0 {
		bH = bH + 8
		jE = jK
		jF = jJ
		goto fH
	}
	V = jJ
i:
	jL = V
fM:
	if jL < 0 {
		ei = B
		goto co
	}
	goto cn
fp:
	i6 = B
	goto fq
fr:
	i7 = 0
	jL = base.B2i32(h == i7) - base.B2i32(B == i7)
	goto fM
fN:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jj = bA - m0
	if jj != 0 {
		V = jj
		goto i
	}
	eb = 0
	if bA <= eb {
		V = eb
		goto i
	}
	jk = bA<<2 - 4
	ec = jk + by
	jl = bA + 1
	ed = bz + jk
fO:
	jm = *(*int32)(unsafe.Add(a, uint32(ed)))
	jn = *(*int32)(unsafe.Add(a, uint32(ec)))
	if jm == jn {
		goto fP
	}
	if uint32(jn) < uint32(jm) {
		goto fQ
	}
	jq = -1
fR:
	V = jq
	goto i
fs:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if mZ&4 == 0 {
		goto fN
	}
	goto ft
fu:
	z = am
	goto fv
fP:
	jo = 4
	jp = jl - 1
	if 2 <= jp {
		ec = ec - jo
		jl = jp
		ed = ed - jo
		goto fO
	}
	V = eb
	goto i
fQ:
	jq = 1
	goto fR
fy:
	m1 = *(*int32)(unsafe.Add(a, uint32(bz+z<<2)))
	if m1 != 0 {
		goto fS
	}
	bC = -1
fT:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bC
	js = bC ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = js
	jt = 1
	ee = js&jt | bC&bB
	ef = z + jt
	goto fz
fS:
	bC = 0
	goto fT
fB:
	bE = 0
	goto fC
fD:
	bF = 0
	goto fE
fF:
	m4 = *(*int32)(unsafe.Add(a, uint32(by+z<<2)))
	if m4 != 0 {
		goto fU
	}
	bG = -1
fV:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bG
	jD = bG ^ -1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = jD
	eg = jD | bG&aG
	eh = z + 1
	goto fG
fU:
	bG = 0
	goto fV
fI:
	bI = 0
	goto fJ
fK:
	bJ = 0
	goto fL
cp:
	nc = Fn14398(m, bk, T, T, f, b)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	if nc == 0 {
		o = i
		q = f
		goto b
	}
	ej = I
	ek = 2
fW:
	jM = ej + 4
	el = Fn14319(m, b)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = el
	if el == 0 {
		o = i
		q = f
		goto b
	}
	nf = *(*int32)(unsafe.Add(a, uint32(ej)))
	ng = Fn14398(m, el, nf, bk, f, b)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	if ng == 0 {
		o = i
		q = f
		goto b
	}
	if int32(uint32(ek)>>(uint(aj-1)%32)) == 0 {
		ej = jM
		ek = ek + 1
		goto fW
	}
	goto cq
cr:
	aH = E
	goto cs
ct:
	em = 0
	en = aH - aj
	eo = em
	ep = aH - ai
	eq = i
	aI = aH
	bK = 1
	er = em
	es = em
fX:
	if bK == 0 {
		goto fY
	}
fZ:
	H = aI - 1
	if eq != 0 {
		ao = eq
		aL = er
		goto o
	}
	et = 0
	if H < et {
		eu = et
		goto E
	}
	jN = int32(uint32(H) >> 5)
	nm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if nm <= jN {
		eu = et
		goto E
	}
	nn = *(*int32)(unsafe.Add(a, uint32(d)))
	no = *(*int32)(unsafe.Add(a, uint32(nn+jN<<2)))
	eu = int32(uint32(no)>>(uint(H)%32)) & 1
E:
	if eu == 0 {
		goto f0
	}
	aJ = ep
f1:
	ev = 0
	if aJ < ev {
		ew = ev
		goto F
	}
	jO = int32(uint32(aJ) >> 5)
	np = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if np <= jO {
		ew = ev
		goto F
	}
	nq = *(*int32)(unsafe.Add(a, uint32(d)))
	nr = *(*int32)(unsafe.Add(a, uint32(nq+jO<<2)))
	ew = int32(uint32(nr)>>(uint(aJ)%32)) & 1
F:
	ex = aJ + 1
	if ew == 0 {
		aJ = ex
		goto f1
	}
	ey = 1
	jP = ex - ey
	jQ = 2
	jR = aI - jQ
	jS = ex - jQ
	if jR <= jS {
		ao = ey
		aL = jP
		goto o
	}
	aK = jR
	jT = ey
f2:
	ez = 0
	if aK < ez {
		eA = ez
		goto G
	}
	jU = int32(uint32(aK) >> 5)
	ns = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ns <= jU {
		eA = ez
		goto G
	}
	nt = *(*int32)(unsafe.Add(a, uint32(d)))
	nu = *(*int32)(unsafe.Add(a, uint32(nt+jU<<2)))
	eA = int32(uint32(nu)>>(uint(aK)%32)) & 1
G:
	jV = jT<<1 | base.B2i32(eA != 0)
	jW = aK - 1
	if jS < jW {
		aK = jW
		jT = jV
		goto f2
	}
	ao = jV
	aL = jP
o:
	if eo != 0 {
		ap = eo
		aO = es
		goto p
	}
	eB = 0
	if H < eB {
		eC = eB
		goto H
	}
	jX = int32(uint32(H) >> 5)
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if nv <= jX {
		eC = eB
		goto H
	}
	nw = *(*int32)(unsafe.Add(a, uint32(c)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw+jX<<2)))
	eC = int32(uint32(nx)>>(uint(H)%32)) & 1
H:
	if eC == 0 {
		goto f3
	}
	aM = en
f4:
	eD = 0
	if aM < eD {
		eE = eD
		goto I
	}
	jY = int32(uint32(aM) >> 5)
	ny = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ny <= jY {
		eE = eD
		goto I
	}
	nz = *(*int32)(unsafe.Add(a, uint32(c)))
	nA = *(*int32)(unsafe.Add(a, uint32(nz+jY<<2)))
	eE = int32(uint32(nA)>>(uint(aM)%32)) & 1
I:
	eF = aM + 1
	if eE == 0 {
		aM = eF
		goto f4
	}
	eG = 1
	jZ = eF - eG
	j0 = 2
	j1 = aI - j0
	j2 = eF - j0
	if j1 <= j2 {
		ap = eG
		aO = jZ
		goto p
	}
	aN = j1
	j3 = eG
f5:
	eH = 0
	if aN < eH {
		eI = eH
		goto J
	}
	j4 = int32(uint32(aN) >> 5)
	nB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if nB <= j4 {
		eI = eH
		goto J
	}
	nC = *(*int32)(unsafe.Add(a, uint32(c)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC+j4<<2)))
	eI = int32(uint32(nD)>>(uint(aN)%32)) & 1
J:
	j5 = j3<<1 | base.B2i32(eI != 0)
	j6 = aN - 1
	if j2 < j6 {
		aN = j6
		j3 = j5
		goto f5
	}
	ap = j5
	aO = jZ
p:
	if ao == 0 {
		goto f6
	}
	if H != aL {
		eK = ao
		bL = bK
		goto K
	}
	eJ = 0
	nE = *(*int32)(unsafe.Add(a, uint32(I+128+ao<<1&-4)))
	nF = Fn14398(m, G, G, nE, f, b)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	if nF == 0 {
		o = eJ
		q = f
		goto b
	}
	eK = eJ
	bL = eJ
K:
	if ap == 0 {
		goto f7
	}
	if H != aO {
		eL = ap
		eM = bL
		goto L
	}
	j7 = 0
	nH = *(*int32)(unsafe.Add(a, uint32(I+ap<<1&-4)))
	nI = Fn14398(m, G, G, nH, f, b)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	if nI == 0 {
		goto n
	}
	eL = j7
	eM = j7
L:
	eN = 1
	if uint32(eN) < uint32(aI) {
		en = en - eN
		eo = eL
		ep = ep - eN
		eq = eK
		aI = H
		bK = eM
		er = aL
		es = aO
		goto fX
	}
	goto cu
fY:
	nk = Fn14398(m, G, G, G, f, b)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if nk == 0 {
		goto n
	}
	goto fZ
f0:
	ao = 0
	aL = er
	goto o
f3:
	ap = 0
	aO = es
	goto p
f6:
	eK = 0
	bL = bK
	goto K
f7:
	eL = 0
	eM = bL
	goto L
cw:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ka != 0 {
		goto f8
	}
	nN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	kb = nN - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = kb
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(nO+kb<<2)))
	if uint32(eQ) <= uint32(bM) {
		goto M
	}
	kc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bN = eQ - bM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kc - bN
	eR = 1
	eS = (kc - eR) & 15
	if bN&eR == 0 {
		eT = bN
		eU = eS
		goto N
	}
	kd = 1
	ke = bN - kd
	if eS != 0 {
		eT = ke
		eU = eS - kd
		goto N
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nQ
	eT = ke
	eU = 15
N:
	if eQ == bM+eR {
		goto M
	}
	eV = eU
	kf = eT
f9:
	if eV == 0 {
		goto ga
	}
	eW = eV - 1
gb:
	if eW != 0 {
		goto gc
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nU
	kg = 15
gd:
	kh = kf - 2
	if kh != 0 {
		eV = kg
		kf = kh
		goto f9
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	goto z
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ka - 1
	goto z
ga:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nS
	eW = 15
	goto gb
gc:
	kg = eW - 1
	goto gd
cy:
	ki = D
	goto cz
cA:
	kj = 0
	kX = base.B2i32(aq == kj) - base.B2i32(D == kj)
	goto cV
ge:
	bT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	kv = bT - n1
	if kv != 0 {
		W = kv
		goto g
	}
	e4 = 0
	if bT <= e4 {
		W = e4
		goto g
	}
	kw = bT<<2 - 4
	e5 = kw + bR
	kx = bT + 1
	e6 = bS + kw
gf:
	ky = *(*int32)(unsafe.Add(a, uint32(e6)))
	kz = *(*int32)(unsafe.Add(a, uint32(e5)))
	if ky == kz {
		goto gg
	}
	if uint32(kz) < uint32(ky) {
		goto gh
	}
	kC = -1
gi:
	W = kC
	goto g
cB:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	if n0&4 == 0 {
		goto ge
	}
	goto cC
cD:
	A = ar
	goto cE
gg:
	kA = 4
	kB = kx - 1
	if 2 <= kB {
		e5 = e5 - kA
		kx = kB
		e6 = e6 - kA
		goto gf
	}
	W = e4
	goto g
gh:
	kC = 1
	goto gi
cH:
	n2 = *(*int32)(unsafe.Add(a, uint32(bS+A<<2)))
	if n2 != 0 {
		goto gj
	}
	bV = -1
gk:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bV
	kE = bV ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kE
	kF = 1
	e7 = kE&kF | bV&bU
	e8 = A + kF
	goto cI
gj:
	bV = 0
	goto gk
cK:
	bX = 0
	goto cL
cM:
	bY = 0
	goto cN
cO:
	n5 = *(*int32)(unsafe.Add(a, uint32(bR+A<<2)))
	if n5 != 0 {
		goto gl
	}
	bZ = -1
gm:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bZ
	kP = bZ ^ -1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = kP
	e9 = kP | bZ&aR
	fa = A + 1
	goto cP
gl:
	bZ = 0
	goto gm
cR:
	b1 = 0
	goto cS
cT:
	b2 = 0
	goto cU
}
func Fn15344(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bG, c, n, q, bH, bI, ab, bJ, bK, bL, bM, bN, d, e, bO, o int64
	var p, r, bP, bQ, ac, bR, bS, bT, bU, bV, bW, s, bX, bY, ad, bZ int64
	var b0, b1, b2, b3, g, b4, h, t, b5, b6, ae, b7, b8, b9, ca, cb int64
	var i, k, cc, j, l, u, cd, ce, af, cf, cg, ch, ci, cj, ck, v int64
	var cl, cm, ag, cn, co, cp, cq, cr, aw, cs, w, ct, cu, ah, cv, cw int64
	var cx, cy, cz, ax, cA, x, cB, cC, ai, cD, cE, cF, cG, cH, cI, O int64
	var ay, az, aA, cJ, cK, cL, cM, cN, P, aB, aC, aD, cO, cP, cQ, cR int64
	var cS, Q, aE, aF, aG, cT, cU, cV, cW, aH, cX, y, cY, cZ, aj, c0 int64
	var c1, c2, c3, c4, c5, R, aI, aJ, aK, c6, c7, c8, c9, da, S, aL int64
	var aM, aN, db, dc, dd, de, df, T, aO, aP, aQ, dg, dh, di, dj, aR int64
	var dk, z, dl, dm, ak, dn, do, dp, dq, dr, aS, ds, A, dt, du, al int64
	var dv, dw, dx, dy, dz, aT, dA, B, dB, dC, am, dD, dE, dF, dG, dH int64
	var dI, C, D, dJ, dK, an, dL, dM, dN, dO, dP, dQ, E, F, dR, dS int64
	var ao, dT, dU, dV, dW, dX, dY, G, H, dZ, d0, ap, d1, d2, d3, d4 int64
	var d5, aq, d6, d7, d8, aU, f8, aV, d9, aW, aX, ea, f9, aY, eb, ec int64
	var ga, aZ, ed, ee, gb, U, ef, gc, a0, ar, gd, ge, gf, gg, eg, eh int64
	var ei, a1, a2, ej, gh, gi, ek, el, gj, gk, gl, em, en, a3, eo, ep int64
	var eq, a4, gm, a5, er, es, gn, a6, gp, a7, a8, gq, a9, gr, ba, gs int64
	var gt, et, bb, gu, gv, gw, eu, bc, ev, V, bd, be, bf, ew, ex, ey int64
	var ez, eA, W, bg, bh, bi, eB, eC, eD, eE, eF, X, bj, bk, bl, eG int64
	var eH, eI, eJ, eK, I, eL, eM, as, eN, eO, eP, eQ, eR, eS, J, eT int64
	var eU, at, eV, eW, eX, eY, eZ, e0, K, e1, e2, au, e3, e4, e5, e6 int64
	var e7, e8, Y, bm, bn, bo, e9, fa, fb, fc, fd, Z, bp, bq, br, fe int64
	var ff, fg, fh, fi, aa, bs, bt, bu, fj, fk, fl, fm, bv, fn, fo, fp int64
	var gx, av, bw, gy, bx, gz, by, gA, fq, fr, gB, f, fs, L, bz, N int64
	var ft, bA, gC, bB, fu, gD, bC, gE, gF, fv, bD, gG, gH, gI, gJ, fw int64
	var fx, gK, fy, fz, fA, fB, bE, gL, gM, gN, fC, fD, bF, fE int64
	var gO, b, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	bG = 0
	gO = m.G0
	b = gO - 480
	m.G0 = b
	fF = b + 176
	c = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	q = 32
	bH = int64(uint64(n) >> (uint(q) % 64))
	bI = int64(uint64(c) >> (uint(q) % 64))
	ab = 4294967295
	bJ = n & ab
	bK = c & ab
	bL = bJ * bK
	bM = int64(uint64(bL)>>(uint(q)%64)) + bJ*bI
	bN = bK*bH + bM&ab
	*(*int64)(unsafe.Add(a, uint32(fF)+8)) = c*bG + bG*n + bH*bI + int64(uint64(bM)>>(uint(q)%64)) + int64(uint64(bN)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(fF))) = bL&ab | bN<<(uint(q)%64)
	fG = b + 112
	d = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	e = c + d
	bO = 0
	o = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	p = n + o
	r = 32
	bP = int64(uint64(p) >> (uint(r) % 64))
	bQ = int64(uint64(e) >> (uint(r) % 64))
	ac = 4294967295
	bR = p & ac
	bS = e & ac
	bT = bR * bS
	bU = int64(uint64(bT)>>(uint(r)%64)) + bR*bQ
	bV = bS*bP + bU&ac
	*(*int64)(unsafe.Add(a, uint32(fG)+8)) = e*bO + bO*p + bP*bQ + int64(uint64(bU)>>(uint(r)%64)) + int64(uint64(bV)>>(uint(r)%64))
	*(*int64)(unsafe.Add(a, uint32(fG))) = bT&ac | bV<<(uint(r)%64)
	fH = b + 48
	bW = 0
	s = 32
	bX = int64(uint64(o) >> (uint(s) % 64))
	bY = int64(uint64(d) >> (uint(s) % 64))
	ad = 4294967295
	bZ = o & ad
	b0 = d & ad
	b1 = bZ * b0
	b2 = int64(uint64(b1)>>(uint(s)%64)) + bZ*bY
	b3 = b0*bX + b2&ad
	*(*int64)(unsafe.Add(a, uint32(fH)+8)) = d*bW + bW*o + bX*bY + int64(uint64(b2)>>(uint(s)%64)) + int64(uint64(b3)>>(uint(s)%64))
	*(*int64)(unsafe.Add(a, uint32(fH))) = b1&ad | b3<<(uint(s)%64)
	fI = b + 320
	g = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	b4 = 0
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	t = 32
	b5 = int64(uint64(h) >> (uint(t) % 64))
	b6 = int64(uint64(g) >> (uint(t) % 64))
	ae = 4294967295
	b7 = h & ae
	b8 = g & ae
	b9 = b7 * b8
	ca = int64(uint64(b9)>>(uint(t)%64)) + b7*b6
	cb = b8*b5 + ca&ae
	*(*int64)(unsafe.Add(a, uint32(fI)+8)) = g*b4 + b4*h + b5*b6 + int64(uint64(ca)>>(uint(t)%64)) + int64(uint64(cb)>>(uint(t)%64))
	*(*int64)(unsafe.Add(a, uint32(fI))) = b9&ae | cb<<(uint(t)%64)
	fJ = b + 272
	i = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	k = g + i
	cc = 0
	j = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	l = h + j
	u = 32
	cd = int64(uint64(l) >> (uint(u) % 64))
	ce = int64(uint64(k) >> (uint(u) % 64))
	af = 4294967295
	cf = l & af
	cg = k & af
	ch = cf * cg
	ci = int64(uint64(ch)>>(uint(u)%64)) + cf*ce
	cj = cg*cd + ci&af
	*(*int64)(unsafe.Add(a, uint32(fJ)+8)) = k*cc + cc*l + cd*ce + int64(uint64(ci)>>(uint(u)%64)) + int64(uint64(cj)>>(uint(u)%64))
	*(*int64)(unsafe.Add(a, uint32(fJ))) = ch&af | cj<<(uint(u)%64)
	fK = b + 224
	ck = 0
	v = 32
	cl = int64(uint64(j) >> (uint(v) % 64))
	cm = int64(uint64(i) >> (uint(v) % 64))
	ag = 4294967295
	cn = j & ag
	co = i & ag
	cp = cn * co
	cq = int64(uint64(cp)>>(uint(v)%64)) + cn*cm
	cr = co*cl + cq&ag
	*(*int64)(unsafe.Add(a, uint32(fK)+8)) = i*ck + ck*j + cl*cm + int64(uint64(cq)>>(uint(v)%64)) + int64(uint64(cr)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(fK))) = cp&ag | cr<<(uint(v)%64)
	fL = b + 96
	aw = l << 1
	cs = 0
	w = 32
	ct = int64(uint64(e) >> (uint(w) % 64))
	cu = int64(uint64(aw) >> (uint(w) % 64))
	ah = 4294967295
	cv = e & ah
	cw = aw & ah
	cx = cv * cw
	cy = int64(uint64(cx)>>(uint(w)%64)) + cv*cu
	cz = cw*ct + cy&ah
	*(*int64)(unsafe.Add(a, uint32(fL)+8)) = aw*cs + cs*e + ct*cu + int64(uint64(cy)>>(uint(w)%64)) + int64(uint64(cz)>>(uint(w)%64))
	*(*int64)(unsafe.Add(a, uint32(fL))) = cx&ah | cz<<(uint(w)%64)
	fM = b + 32
	ax = j << 1
	cA = 0
	x = 32
	cB = int64(uint64(d) >> (uint(x) % 64))
	cC = int64(uint64(ax) >> (uint(x) % 64))
	ai = 4294967295
	cD = d & ai
	cE = ax & ai
	cF = cD * cE
	cG = int64(uint64(cF)>>(uint(x)%64)) + cD*cC
	cH = cE*cB + cG&ai
	*(*int64)(unsafe.Add(a, uint32(fM)+8)) = ax*cA + cA*d + cB*cC + int64(uint64(cG)>>(uint(x)%64)) + int64(uint64(cH)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(fM))) = cF&ai | cH<<(uint(x)%64)
	fN = b + 256
	cI = k * 0
	O = 32
	ay = int64(uint64(k) >> (uint(O) % 64))
	az = 4294967295
	aA = k & az
	cJ = aA * aA
	cK = aA * ay
	cL = int64(uint64(cJ)>>(uint(O)%64)) + cK
	cM = cK + cL&az
	*(*int64)(unsafe.Add(a, uint32(fN)+8)) = cI + cI + ay*ay + int64(uint64(cL)>>(uint(O)%64)) + int64(uint64(cM)>>(uint(O)%64))
	*(*int64)(unsafe.Add(a, uint32(fN))) = cJ&az | cM<<(uint(O)%64)
	fO = b + 208
	cN = i * 0
	P = 32
	aB = int64(uint64(i) >> (uint(P) % 64))
	aC = 4294967295
	aD = i & aC
	cO = aD * aD
	cP = aD * aB
	cQ = int64(uint64(cO)>>(uint(P)%64)) + cP
	cR = cP + cQ&aC
	*(*int64)(unsafe.Add(a, uint32(fO)+8)) = cN + cN + aB*aB + int64(uint64(cQ)>>(uint(P)%64)) + int64(uint64(cR)>>(uint(P)%64))
	*(*int64)(unsafe.Add(a, uint32(fO))) = cO&aC | cR<<(uint(P)%64)
	fP = b + 464
	cS = n * 0
	Q = 32
	aE = int64(uint64(n) >> (uint(Q) % 64))
	aF = 4294967295
	aG = n & aF
	cT = aG * aG
	cU = aG * aE
	cV = int64(uint64(cT)>>(uint(Q)%64)) + cU
	cW = cU + cV&aF
	*(*int64)(unsafe.Add(a, uint32(fP)+8)) = cS + cS + aE*aE + int64(uint64(cV)>>(uint(Q)%64)) + int64(uint64(cW)>>(uint(Q)%64))
	*(*int64)(unsafe.Add(a, uint32(fP))) = cT&aF | cW<<(uint(Q)%64)
	fQ = b + 160
	aH = h << 1
	cX = 0
	y = 32
	cY = int64(uint64(c) >> (uint(y) % 64))
	cZ = int64(uint64(aH) >> (uint(y) % 64))
	aj = 4294967295
	c0 = c & aj
	c1 = aH & aj
	c2 = c0 * c1
	c3 = int64(uint64(c2)>>(uint(y)%64)) + c0*cZ
	c4 = c1*cY + c3&aj
	*(*int64)(unsafe.Add(a, uint32(fQ)+8)) = aH*cX + cX*c + cY*cZ + int64(uint64(c3)>>(uint(y)%64)) + int64(uint64(c4)>>(uint(y)%64))
	*(*int64)(unsafe.Add(a, uint32(fQ))) = c2&aj | c4<<(uint(y)%64)
	fR = b + 304
	c5 = g * 0
	R = 32
	aI = int64(uint64(g) >> (uint(R) % 64))
	aJ = 4294967295
	aK = g & aJ
	c6 = aK * aK
	c7 = aK * aI
	c8 = int64(uint64(c6)>>(uint(R)%64)) + c7
	c9 = c7 + c8&aJ
	*(*int64)(unsafe.Add(a, uint32(fR)+8)) = c5 + c5 + aI*aI + int64(uint64(c8)>>(uint(R)%64)) + int64(uint64(c9)>>(uint(R)%64))
	*(*int64)(unsafe.Add(a, uint32(fR))) = c6&aJ | c9<<(uint(R)%64)
	fS = b + 448
	da = p * 0
	S = 32
	aL = int64(uint64(p) >> (uint(S) % 64))
	aM = 4294967295
	aN = p & aM
	db = aN * aN
	dc = aN * aL
	dd = int64(uint64(db)>>(uint(S)%64)) + dc
	de = dc + dd&aM
	*(*int64)(unsafe.Add(a, uint32(fS)+8)) = da + da + aL*aL + int64(uint64(dd)>>(uint(S)%64)) + int64(uint64(de)>>(uint(S)%64))
	*(*int64)(unsafe.Add(a, uint32(fS))) = db&aM | de<<(uint(S)%64)
	fT = b + 432
	df = o * 0
	T = 32
	aO = int64(uint64(o) >> (uint(T) % 64))
	aP = 4294967295
	aQ = o & aP
	dg = aQ * aQ
	dh = aQ * aO
	di = int64(uint64(dg)>>(uint(T)%64)) + dh
	dj = dh + di&aP
	*(*int64)(unsafe.Add(a, uint32(fT)+8)) = df + df + aO*aO + int64(uint64(di)>>(uint(T)%64)) + int64(uint64(dj)>>(uint(T)%64))
	*(*int64)(unsafe.Add(a, uint32(fT))) = dg&aP | dj<<(uint(T)%64)
	fU = b + 80
	aR = k << 1
	dk = 0
	z = 32
	dl = int64(uint64(e) >> (uint(z) % 64))
	dm = int64(uint64(aR) >> (uint(z) % 64))
	ak = 4294967295
	dn = e & ak
	do = aR & ak
	dp = dn * do
	dq = int64(uint64(dp)>>(uint(z)%64)) + dn*dm
	dr = do*dl + dq&ak
	*(*int64)(unsafe.Add(a, uint32(fU)+8)) = aR*dk + dk*e + dl*dm + int64(uint64(dq)>>(uint(z)%64)) + int64(uint64(dr)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(fU))) = dp&ak | dr<<(uint(z)%64)
	fV = b + 144
	aS = g << 1
	ds = 0
	A = 32
	dt = int64(uint64(c) >> (uint(A) % 64))
	du = int64(uint64(aS) >> (uint(A) % 64))
	al = 4294967295
	dv = c & al
	dw = aS & al
	dx = dv * dw
	dy = int64(uint64(dx)>>(uint(A)%64)) + dv*du
	dz = dw*dt + dy&al
	*(*int64)(unsafe.Add(a, uint32(fV)+8)) = aS*ds + ds*c + dt*du + int64(uint64(dy)>>(uint(A)%64)) + int64(uint64(dz)>>(uint(A)%64))
	*(*int64)(unsafe.Add(a, uint32(fV))) = dx&al | dz<<(uint(A)%64)
	fW = b + 16
	aT = i << 1
	dA = 0
	B = 32
	dB = int64(uint64(d) >> (uint(B) % 64))
	dC = int64(uint64(aT) >> (uint(B) % 64))
	am = 4294967295
	dD = d & am
	dE = aT & am
	dF = dD * dE
	dG = int64(uint64(dF)>>(uint(B)%64)) + dD*dC
	dH = dE*dB + dG&am
	*(*int64)(unsafe.Add(a, uint32(fW)+8)) = aT*dA + dA*d + dB*dC + int64(uint64(dG)>>(uint(B)%64)) + int64(uint64(dH)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(fW))) = dF&am | dH<<(uint(B)%64)
	fX = b + 416
	dI = 0
	C = n << 1
	D = 32
	dJ = int64(uint64(C) >> (uint(D) % 64))
	dK = int64(uint64(h) >> (uint(D) % 64))
	an = 4294967295
	dL = C & an
	dM = h & an
	dN = dL * dM
	dO = int64(uint64(dN)>>(uint(D)%64)) + dL*dK
	dP = dM*dJ + dO&an
	*(*int64)(unsafe.Add(a, uint32(fX)+8)) = h*dI + dI*C + dJ*dK + int64(uint64(dO)>>(uint(D)%64)) + int64(uint64(dP)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(fX))) = dN&an | dP<<(uint(D)%64)
	fY = b + 384
	dQ = 0
	E = p << 1
	F = 32
	dR = int64(uint64(E) >> (uint(F) % 64))
	dS = int64(uint64(l) >> (uint(F) % 64))
	ao = 4294967295
	dT = E & ao
	dU = l & ao
	dV = dT * dU
	dW = int64(uint64(dV)>>(uint(F)%64)) + dT*dS
	dX = dU*dR + dW&ao
	*(*int64)(unsafe.Add(a, uint32(fY)+8)) = l*dQ + dQ*E + dR*dS + int64(uint64(dW)>>(uint(F)%64)) + int64(uint64(dX)>>(uint(F)%64))
	*(*int64)(unsafe.Add(a, uint32(fY))) = dV&ao | dX<<(uint(F)%64)
	fZ = b + 352
	dY = 0
	G = o << 1
	H = 32
	dZ = int64(uint64(G) >> (uint(H) % 64))
	d0 = int64(uint64(j) >> (uint(H) % 64))
	ap = 4294967295
	d1 = G & ap
	d2 = j & ap
	d3 = d1 * d2
	d4 = int64(uint64(d3)>>(uint(H)%64)) + d1*d0
	d5 = d2*dZ + d4&ap
	*(*int64)(unsafe.Add(a, uint32(fZ)+8)) = j*dY + dY*G + dZ*d0 + int64(uint64(d4)>>(uint(H)%64)) + int64(uint64(d5)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(fZ))) = d3&ap | d5<<(uint(H)%64)
	aq = *(*int64)(unsafe.Add(a, uint32(b)+416))
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	d7 = aq - d6
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	aU = d7 + d8
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	aV = aU + f8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	aW = *(*int64)(unsafe.Add(a, uint32(b)+464))
	aX = d9 + aW
	ea = *(*int64)(unsafe.Add(a, uint32(b)+160))
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	aY = ea + f9
	eb = aX - aY
	ec = *(*int64)(unsafe.Add(a, uint32(b)+256))
	ga = *(*int64)(unsafe.Add(a, uint32(b)+96))
	aZ = ec + ga
	ed = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ee = *(*int64)(unsafe.Add(a, uint32(b)+320))
	gb = *(*int64)(unsafe.Add(a, uint32(b)+176))
	U = ee + gb
	ef = ed - U
	gc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	a0 = ef + gc
	ar = 55
	gd = *(*int64)(unsafe.Add(a, uint32(b)+280))
	ge = *(*int64)(unsafe.Add(a, uint32(b)+120))
	gf = *(*int64)(unsafe.Add(a, uint32(b)+328))
	gg = *(*int64)(unsafe.Add(a, uint32(b)+184))
	eg = base.I64_extend_i32_u(base.B2i32(uint64(U) < uint64(ee))) + (gf + gg)
	eh = base.I64_extend_i32_u(base.B2i32(uint64(a0) < uint64(ef))) + (gd + (ge - eg - base.I64_extend_i32_u(base.B2i32(uint64(ed) < uint64(U)))))
	ei = 9
	a1 = aZ + (int64(uint64(a0)>>(uint(ar)%64)) | eh<<(uint(ei)%64))
	a2 = eb + a1
	ej = 56
	gh = *(*int64)(unsafe.Add(a, uint32(b)+264))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ek = base.I64_extend_i32_u(base.B2i32(uint64(a1) < uint64(aZ))) + (base.I64_extend_i32_u(base.B2i32(uint64(aZ) < uint64(ec))) + (gh + gi) + int64(uint64(eh)>>(uint(ar)%64)))
	el = *(*int64)(unsafe.Add(a, uint32(b)+472))
	gj = *(*int64)(unsafe.Add(a, uint32(b)+440))
	gk = *(*int64)(unsafe.Add(a, uint32(b)+168))
	gl = *(*int64)(unsafe.Add(a, uint32(b)+312))
	em = base.I64_extend_i32_u(base.B2i32(uint64(a2) < uint64(eb))) + (ek + (base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(d9))) + (el + gj) - (base.I64_extend_i32_u(base.B2i32(uint64(aY) < uint64(ea))) + (gk + gl)) - base.I64_extend_i32_u(base.B2i32(uint64(aX) < uint64(aY)))))
	en = 8
	a3 = aV + (int64(uint64(a2)>>(uint(ej)%64)) | em<<(uint(en)%64))
	eo = 72057594037927935
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3 & eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+384))
	eq = ep - aq
	a4 = d8 + eq
	gm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	a5 = a4 + gm
	er = *(*int64)(unsafe.Add(a, uint32(b)+448))
	es = er - aW
	gn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	a6 = es + gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+208))
	a7 = a6 + gp
	a8 = a7 + a1
	gq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a9 = U + gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+224))
	ba = a9 + gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+232))
	gt = *(*int64)(unsafe.Add(a, uint32(b)+56))
	et = base.I64_extend_i32_u(base.B2i32(uint64(ba) < uint64(a9))) + (gs + (base.I64_extend_i32_u(base.B2i32(uint64(a9) < uint64(U))) + (eg + gt)))
	bb = a8 + (int64(uint64(ba)>>(uint(ar)%64)) | et<<(uint(ei)%64))
	gu = *(*int64)(unsafe.Add(a, uint32(b)+216))
	gv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	gw = *(*int64)(unsafe.Add(a, uint32(b)+456))
	eu = base.I64_extend_i32_u(base.B2i32(uint64(bb) < uint64(a8))) + (base.I64_extend_i32_u(base.B2i32(uint64(a8) < uint64(a7))) + (base.I64_extend_i32_u(base.B2i32(uint64(a7) < uint64(a6))) + (gu + (base.I64_extend_i32_u(base.B2i32(uint64(a6) < uint64(es))) + (gv + (gw - el - base.I64_extend_i32_u(base.B2i32(uint64(er) < uint64(aW))))))) + ek) + int64(uint64(et)>>(uint(ar)%64)))
	bc = a5 + (int64(uint64(bb)>>(uint(ej)%64)) | eu<<(uint(en)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bc & eo
	f0 = b - -64
	ev = e * 0
	V = 32
	bd = int64(uint64(e) >> (uint(V) % 64))
	be = 4294967295
	bf = e & be
	ew = bf * bf
	ex = bf * bd
	ey = int64(uint64(ew)>>(uint(V)%64)) + ex
	ez = ex + ey&be
	*(*int64)(unsafe.Add(a, uint32(f0)+8)) = ev + ev + bd*bd + int64(uint64(ey)>>(uint(V)%64)) + int64(uint64(ez)>>(uint(V)%64))
	*(*int64)(unsafe.Add(a, uint32(f0))) = ew&be | ez<<(uint(V)%64)
	f1 = b + 128
	eA = c * 0
	W = 32
	bg = int64(uint64(c) >> (uint(W) % 64))
	bh = 4294967295
	bi = c & bh
	eB = bi * bi
	eC = bi * bg
	eD = int64(uint64(eB)>>(uint(W)%64)) + eC
	eE = eC + eD&bh
	*(*int64)(unsafe.Add(a, uint32(f1)+8)) = eA + eA + bg*bg + int64(uint64(eD)>>(uint(W)%64)) + int64(uint64(eE)>>(uint(W)%64))
	*(*int64)(unsafe.Add(a, uint32(f1))) = eB&bh | eE<<(uint(W)%64)
	eF = d * 0
	X = 32
	bj = int64(uint64(d) >> (uint(X) % 64))
	bk = 4294967295
	bl = d & bk
	eG = bl * bl
	eH = bl * bj
	eI = int64(uint64(eG)>>(uint(X)%64)) + eH
	eJ = eH + eI&bk
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eF + eF + bj*bj + int64(uint64(eI)>>(uint(X)%64)) + int64(uint64(eJ)>>(uint(X)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = eG&bk | eJ<<(uint(X)%64)
	f2 = b + 288
	eK = 0
	I = 32
	eL = int64(uint64(C) >> (uint(I) % 64))
	eM = int64(uint64(g) >> (uint(I) % 64))
	as = 4294967295
	eN = C & as
	eO = g & as
	eP = eN * eO
	eQ = int64(uint64(eP)>>(uint(I)%64)) + eN*eM
	eR = eO*eL + eQ&as
	*(*int64)(unsafe.Add(a, uint32(f2)+8)) = g*eK + eK*C + eL*eM + int64(uint64(eQ)>>(uint(I)%64)) + int64(uint64(eR)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(f2))) = eP&as | eR<<(uint(I)%64)
	f3 = b + 240
	eS = 0
	J = 32
	eT = int64(uint64(E) >> (uint(J) % 64))
	eU = int64(uint64(k) >> (uint(J) % 64))
	at = 4294967295
	eV = E & at
	eW = k & at
	eX = eV * eW
	eY = int64(uint64(eX)>>(uint(J)%64)) + eV*eU
	eZ = eW*eT + eY&at
	*(*int64)(unsafe.Add(a, uint32(f3)+8)) = k*eS + eS*E + eT*eU + int64(uint64(eY)>>(uint(J)%64)) + int64(uint64(eZ)>>(uint(J)%64))
	*(*int64)(unsafe.Add(a, uint32(f3))) = eX&at | eZ<<(uint(J)%64)
	f4 = b + 192
	e0 = 0
	K = 32
	e1 = int64(uint64(G) >> (uint(K) % 64))
	e2 = int64(uint64(i) >> (uint(K) % 64))
	au = 4294967295
	e3 = G & au
	e4 = i & au
	e5 = e3 * e4
	e6 = int64(uint64(e5)>>(uint(K)%64)) + e3*e2
	e7 = e4*e1 + e6&au
	*(*int64)(unsafe.Add(a, uint32(f4)+8)) = i*e0 + e0*G + e1*e2 + int64(uint64(e6)>>(uint(K)%64)) + int64(uint64(e7)>>(uint(K)%64))
	*(*int64)(unsafe.Add(a, uint32(f4))) = e5&au | e7<<(uint(K)%64)
	f5 = b + 400
	e8 = h * 0
	Y = 32
	bm = int64(uint64(h) >> (uint(Y) % 64))
	bn = 4294967295
	bo = h & bn
	e9 = bo * bo
	fa = bo * bm
	fb = int64(uint64(e9)>>(uint(Y)%64)) + fa
	fc = fa + fb&bn
	*(*int64)(unsafe.Add(a, uint32(f5)+8)) = e8 + e8 + bm*bm + int64(uint64(fb)>>(uint(Y)%64)) + int64(uint64(fc)>>(uint(Y)%64))
	*(*int64)(unsafe.Add(a, uint32(f5))) = e9&bn | fc<<(uint(Y)%64)
	f6 = b + 368
	fd = l * 0
	Z = 32
	bp = int64(uint64(l) >> (uint(Z) % 64))
	bq = 4294967295
	br = l & bq
	fe = br * br
	ff = br * bp
	fg = int64(uint64(fe)>>(uint(Z)%64)) + ff
	fh = ff + fg&bq
	*(*int64)(unsafe.Add(a, uint32(f6)+8)) = fd + fd + bp*bp + int64(uint64(fg)>>(uint(Z)%64)) + int64(uint64(fh)>>(uint(Z)%64))
	*(*int64)(unsafe.Add(a, uint32(f6))) = fe&bq | fh<<(uint(Z)%64)
	f7 = b + 336
	fi = j * 0
	aa = 32
	bs = int64(uint64(j) >> (uint(aa) % 64))
	bt = 4294967295
	bu = j & bt
	fj = bu * bu
	fk = bu * bs
	fl = int64(uint64(fj)>>(uint(aa)%64)) + fk
	fm = fk + fl&bt
	*(*int64)(unsafe.Add(a, uint32(f7)+8)) = fi + fi + bs*bs + int64(uint64(fl)>>(uint(aa)%64)) + int64(uint64(fm)>>(uint(aa)%64))
	*(*int64)(unsafe.Add(a, uint32(f7))) = fj&bt | fm<<(uint(aa)%64)
	bv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	fn = *(*int64)(unsafe.Add(a, uint32(b)+128))
	fo = bv - fn
	fp = *(*int64)(unsafe.Add(a, uint32(b)+288))
	gx = *(*int64)(unsafe.Add(a, uint32(b)+400))
	av = fp + gx
	bw = fo + av
	gy = *(*int64)(unsafe.Add(a, uint32(b)+336))
	bx = bw + gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+192))
	by = bx + gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+360))
	fq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fr = *(*int64)(unsafe.Add(a, uint32(b)+424))
	gB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	f = 56
	fs = base.I64_extend_i32_u(base.B2i32(uint64(a3) < uint64(aV))) + (base.I64_extend_i32_u(base.B2i32(uint64(aV) < uint64(aU))) + (gA + (base.I64_extend_i32_u(base.B2i32(uint64(aU) < uint64(d7))) + (fq + (fr - gB - base.I64_extend_i32_u(base.B2i32(uint64(aq) < uint64(d6))))))) + int64(uint64(em)>>(uint(f)%64)))
	L = 8
	bz = by + (fs<<(uint(L)%64) | int64(uint64(a3)>>(uint(f)%64)))
	N = 72057594037927935
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bz & N
	ft = *(*int64)(unsafe.Add(a, uint32(b)))
	bA = bv + ft
	gC = *(*int64)(unsafe.Add(a, uint32(b)+368))
	bB = bA + gC
	fu = bB - av
	gD = *(*int64)(unsafe.Add(a, uint32(b)+240))
	bC = fu + gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	gF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	fv = base.I64_extend_i32_u(base.B2i32(uint64(bc) < uint64(a5))) + (base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(a4))) + (gE + (base.I64_extend_i32_u(base.B2i32(uint64(a4) < uint64(eq))) + (fq + (gF - fr - base.I64_extend_i32_u(base.B2i32(uint64(ep) < uint64(aq))))))) + int64(uint64(eu)>>(uint(f)%64)))
	bD = bC + (int64(uint64(bc)>>(uint(f)%64)) | fv<<(uint(L)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bD & N
	gG = *(*int64)(unsafe.Add(a, uint32(b)+200))
	gH = *(*int64)(unsafe.Add(a, uint32(b)+344))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+296))
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+408))
	fw = base.I64_extend_i32_u(base.B2i32(uint64(av) < uint64(fp))) + (gI + gJ)
	fx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	gK = *(*int64)(unsafe.Add(a, uint32(b)+136))
	fy = base.I64_extend_i32_u(base.B2i32(uint64(bz) < uint64(by))) + (base.I64_extend_i32_u(base.B2i32(uint64(by) < uint64(bx))) + (gG + (base.I64_extend_i32_u(base.B2i32(uint64(bx) < uint64(bw))) + (gH + (base.I64_extend_i32_u(base.B2i32(uint64(bw) < uint64(fo))) + (fw + (fx - gK - base.I64_extend_i32_u(base.B2i32(uint64(bv) < uint64(fn))))))))) + int64(uint64(fs)>>(uint(f)%64)))
	fz = fy<<(uint(L)%64) | int64(uint64(bz)>>(uint(f)%64))
	fA = 1
	fB = 72057594037927934
	bE = fz + ba<<(uint(fA)%64)&fB
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bE & N
	gL = *(*int64)(unsafe.Add(a, uint32(b)+248))
	gM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	gN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fC = base.I64_extend_i32_u(base.B2i32(uint64(bD) < uint64(bC))) + (base.I64_extend_i32_u(base.B2i32(uint64(bC) < uint64(fu))) + (gL + (base.I64_extend_i32_u(base.B2i32(uint64(bB) < uint64(bA))) + (gM + (base.I64_extend_i32_u(base.B2i32(uint64(bA) < uint64(ft))) + (fx + gN))) - fw - base.I64_extend_i32_u(base.B2i32(uint64(bB) < uint64(av))))) + int64(uint64(fv)>>(uint(f)%64)))
	fD = fC<<(uint(L)%64) | int64(uint64(bD)>>(uint(f)%64))
	bF = fD + a0<<(uint(fA)%64)&fB
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bF & N
	fE = (base.I64_extend_i32_u(base.B2i32(uint64(bF) < uint64(fD)))+int64(uint64(fC)>>(uint(f)%64)))<<(uint(L)%64) | int64(uint64(bF)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fE + (bb&N + ((base.I64_extend_i32_u(base.B2i32(uint64(bE) < uint64(fz)))+int64(uint64(fy)>>(uint(f)%64)))<<(uint(L)%64) | int64(uint64(bE)>>(uint(f)%64))))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2&N + fE
	m.G0 = b + 480
	return
}
func Fn18768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, at, b, ag, f, d, g, h, i, j, k, l, n, o, p, q int32
	var r, D, E, F, G, H, I, J, K, L, N, O, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, ah, ai, bd, ac, be, bf, bg int32
	var bh, bi, bj, bk, P, Q, R, S, T, U, V, W, X, Y, Z, s int32
	var t, u, v, w, x, y, z, A, B, C, aj, ak, bl, bm, al, bn int32
	var bo, am, bp, bq, an, br, bs, ab, bt, ad, ao, bu, bv, bw, ap, bx int32
	var aq, by, bz, ae, bA, bB, bC, bD, ar, bE, af, bF, bG, bH, bI, as int32
	var bJ, e int32
	var aa int64
	c = 0
	at = m.G0
	b = at - 240
	m.G0 = b
	if l0 == c {
		e = c
		goto b
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	if l1 == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto f
	}
	f = l1
	d = ag
	g = c
	h = c
	i = c
	j = c
	k = c
	l = c
	n = c
	o = c
	p = c
	q = c
	r = c
	D = c
	E = c
	F = c
	G = c
	H = c
	I = c
	J = c
	K = c
	L = c
	N = c
	O = c
i:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch au - 100 {
	case 0:
		goto j
	default:
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
	case 3:
		goto k
	case 4:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	}
c:
	aj = f + 20
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		f = aj
		d = ak
		g = P
		h = Q
		i = R
		j = S
		k = T
		l = U
		n = V
		o = W
		p = X
		q = Y
		r = Z
		D = s
		E = t
		F = u
		G = v
		H = w
		I = x
		J = y
		K = z
		L = A
		N = B
		O = C
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = s
f:
	bl = Fn18747(m, l0, b+192)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl == 0 {
		e = c
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if al != 0 {
		goto q
	}
r:
	am = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if am != 0 {
		goto s
	}
t:
	an = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if an != 0 {
		goto u
	}
v:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if ab == 0 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bt != 5 {
		e = c
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15843(m, bu, bv, 8975895, 608)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	if ao == 0 {
		goto e
	}
	if ad == 0 {
		goto e
	}
	ap = Fn15855(m, ao, ad, 8975895, 612)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ap
	if ap == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ad
e:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aq != 0 {
		goto w
	}
x:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if ae != 0 {
		goto y
	}
z:
	af = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if af != 0 {
		goto A
	}
g:
	e = 1
b:
	m.G0 = b + 240
	return e
B:
	if h == 0 {
		P = g
		Q = f
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = f
		goto c
	}
	Fn14959(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn14960(m, 8964497, 552, 8614175)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d
	Fn14961(m, 57, 252, 8908320, b+176)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = c
	goto b
d:
	P = g
	Q = h
	R = i
	S = j
	T = k
	U = l
	V = n
	W = o
	X = p
	Y = q
	Z = r
	s = D
	t = E
	u = F
	v = G
	w = H
	x = I
	y = J
	z = K
	A = L
	B = N
	C = O
	goto c
p:
	bh = Fn27948(m, 8815412, d+1)
	a = m.M
	if bh == 0 {
		goto B
	}
	goto d
o:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch a8 - 97 {
	case 0:
		goto C
	default:
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	case 4:
		goto D
	}
n:
	a4 = Fn27948(m, 8507795, d+1)
	a = m.M
	if a4 != 0 {
		goto d
	}
	if i == 0 {
		P = g
		Q = h
		R = f
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = f
		B = N
		C = O
		goto c
	}
	Fn14959(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn14960(m, 8964497, 517, 8614175)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	Fn14961(m, 57, 252, 8908320, b+128)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = c
	goto b
m:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aM - 98 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	case 16:
		goto G
	}
l:
	aI = Fn27948(m, 8418649, d+1)
	a = m.M
	if aI != 0 {
		goto d
	}
	if o == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = f
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = f
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn14959(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn14960(m, 8964497, 452, 8614175)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Fn14961(m, 57, 252, 8908320, b+48)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = c
	goto b
k:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch az - 105 {
	case 0:
		goto H
	default:
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	case 9:
		goto I
	}
j:
	av = Fn27948(m, 8445567, d+1)
	a = m.M
	if av != 0 {
		goto d
	}
	if g == 0 {
		P = f
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = f
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8964497, 414, 8614175)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		e = c
		goto b
	}
a:
	return 0
I:
	aE = Fn27948(m, 8624470, d+2)
	a = m.M
	if aE != 0 {
		goto d
	}
	if p == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = f
		Y = q
		Z = r
		s = D
		t = E
		u = f
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14960(m, 8964497, 440, 8614175)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	Fn14961(m, 57, 252, 8908320, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = c
	goto b
H:
	aA = Fn27948(m, 8418950, d+2)
	a = m.M
	if aA != 0 {
		goto d
	}
	if q == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = f
		Z = r
		s = D
		t = f
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8964497, 429, 8614175)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn14961(m, 57, 252, 8908320, b+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = c
	goto b
G:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	switch aV - 105 {
	case 0:
		goto J
	default:
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	case 6:
		goto K
	}
F:
	aR = Fn27948(m, 8598537, d+2)
	a = m.M
	if aR != 0 {
		goto d
	}
	if l == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = f
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = f
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14960(m, 8964497, 478, 8614175)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	Fn14961(m, 57, 252, 8908320, b+80)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	e = c
	goto b
E:
	aN = Fn27948(m, 8507876, d+2)
	a = m.M
	if aN != 0 {
		goto d
	}
	if n == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = f
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = f
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn14959(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn14960(m, 8964497, 467, 8614175)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Fn14961(m, 57, 252, 8908320, b - -64)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = c
	goto b
K:
	a0 = Fn27948(m, 8549527, d+3)
	a = m.M
	if a0 != 0 {
		goto d
	}
	if j == 0 {
		P = g
		Q = h
		R = i
		S = f
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = f
		A = L
		B = N
		C = O
		goto c
	}
	Fn14959(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn14960(m, 8964497, 504, 8614175)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	Fn14961(m, 57, 252, 8908320, b+112)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = c
	goto b
J:
	aW = Fn27948(m, 8686036, d+3)
	a = m.M
	if aW != 0 {
		goto d
	}
	if k == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = f
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = f
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn14959(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn14960(m, 8964497, 493, 8614175)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	Fn14961(m, 57, 252, 8908320, b+96)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = c
	goto b
D:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ah != 101 {
		goto L
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ai != 100 {
		goto M
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	ac = bd
h:
	if ac != 0 {
		goto d
	}
	if r == 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = f
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = f
		C = O
		goto c
	}
	Fn14959(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn14960(m, 8964497, 540, 8614175)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	Fn14961(m, 57, 252, 8908320, b+160)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = c
	goto b
C:
	a9 = Fn27948(m, 8586647, d+2)
	a = m.M
	if a9 != 0 {
		P = g
		Q = h
		R = i
		S = j
		T = k
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		s = D
		t = E
		u = F
		v = G
		w = H
		x = I
		y = J
		z = K
		A = L
		B = N
		C = O
		goto c
	}
	Fn14959(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn14960(m, 8964497, 531, 8614175)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	Fn14961(m, 57, 524556, 8898576, b+144)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	e = c
	goto b
L:
	ac = 101 - ah
	goto h
M:
	ac = 100 - ai
	goto h
q:
	bn = Fn15907(m, al, l0+32)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		e = c
		goto b
	}
	goto r
s:
	bp = Fn15907(m, am, l0+44)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		e = c
		goto b
	}
	goto t
u:
	br = Fn15907(m, an, l0+48)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		e = c
		goto b
	}
	goto v
w:
	by = Fn15912(m, aq, l0+20)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		e = c
		goto b
	}
	goto x
y:
	bA = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bA != 4 {
		e = c
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn15841(m, bB, 8975895, 699)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ar = Fn15852(m, bD, 8975895, 700)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ar
	if ar == 0 {
		e = c
		goto b
	}
	goto z
A:
	bF = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if bF != 4 {
		e = c
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn15841(m, bG, 8975895, 708)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(af)+8))
	as = Fn15852(m, bI, 8975895, 709)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = as
	if as == 0 {
		e = c
		goto b
	}
	goto g
	goto g
}
func Fn19833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var s, bT, l, b, an, bU, d, n, t, C, bV, D, e, ao, ap, E int32
	var aq, ar, as, F, u, bW, at, bX, au, bY, G, av, aw, ax, ay, v int32
	var az, aA, bZ, b0, aB, aC, aD, H, b1, b2, f, b3, aE, b4, aF, aG int32
	var aH, aI, b5, aJ, aK, aL, b6, aM, aN, aO, b7, aP, aQ, b8, aR, aS int32
	var b9, aT, aU, ca, aV, aW, cb, cc, aX, w, I, J, cd, K, aY, g int32
	var aZ, a0, ce, a1, cf, a2, a3, a4, cg, ch, L, ci, cj, a5, a6, ck int32
	var cl, N, o, cm, cn, a7, a8, co, cp, cq, a9, cr, ba, cs, c, h int32
	var i, O, ct, P, j, bb, bc, Q, bd, be, bf, R, x, cu, bg, cv int32
	var bh, cw, S, bi, bj, bk, bl, y, bm, bn, cx, cy, bo, bp, bq, T int32
	var cz, cA, br, z, bs, A, cB, cC, U, cD, V, cE, W, cF, X, cG int32
	var Y, cH, Z, cI, aa, cJ, cK, cL, ab, bt, bu, ac, ad, p, ae, cM int32
	var af, bv, k, bw, bx, cN, by, cO, bz, bA, bB, cP, cQ, ag, cR, cS int32
	var bC, bD, cT, cU, ah, q, cV, cW, bE, bF, cX, cY, cZ, bG, c0, bH int32
	var bI, c1, bJ, bK, r, B, bL, bM, c2, bN, c3, bO, c4, c5, ai, aj int32
	var ak, bP, c6, c7, bQ, bR, c8, bS int32
	var c9, da, db, dc, dd, de, df, al, dg, dh, am, di, dj, dk, dl, dm int64
	s = 0
	bT = m.G0
	l = bT - 16
	m.G0 = l
	b = l0 + 56
	an = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if an != 0 {
		goto h
	}
	cs = m.G0
	c = cs - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O&64 == 0 {
		goto i
	}
j:
	P = O & 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
	j = P ^ 15
	if P == 0 {
		T = s
		goto e
	}
	bb = 14
	bc = bb - j
	if uint32(bc) <= uint32(bb) {
		goto k
	}
	Q = 0
l:
	bd = Q + 1
	be = 3
	bf = bd & be
	if uint32(be) <= uint32(Q) {
		goto m
	}
	bk = s
	bl = j
n:
	y = bl + b
	bm = bk
	bn = bf
o:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cy)
	bo = 1
	bp = (cx | bm) << 8
	bq = bn - bo
	if bq != 0 {
		y = y + bo
		bm = bp
		bn = bq
		goto o
	}
	T = bp
e:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	cA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(cA)
	if l3 == T|cz {
		goto p
	}
	bH = -1
q:
	m.G0 = c + 16
	bI = bH
r:
	if bI != 0 {
		goto d
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	bJ = 2
	if int32(uint32(c1)>>(uint(bJ)%32))&14+bJ == l5 {
		goto s
	}
	bK = 0
t:
	if bK == 0 {
		goto d
	}
	r = 0
	if l5 == r {
		goto u
	}
	if l5 != 1 {
		goto v
	}
	ak = r
	bP = r
w:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l+ak))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4+ak))))
	bQ = bP | (c6 ^ c7)
x:
	bR = bQ
y:
	if bR != 0 {
		goto d
	}
	bS = 1
z:
	m.G0 = l + 16
	return bS
d:
	Fn15844(m, l2, l3)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bS = 0
	goto z
h:
	bU = m.G0
	d = bU - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if C&64 == 0 {
		goto A
	}
B:
	D = C & 7
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	e = D ^ 15
	if D == 0 {
		H = s
		goto f
	}
	ao = 14
	ap = ao - e
	if uint32(ap) <= uint32(ao) {
		goto C
	}
	E = 0
D:
	aq = E + 1
	ar = 3
	as = aq & ar
	if uint32(ar) <= uint32(E) {
		goto E
	}
	ax = s
	ay = e
F:
	v = ay + b
	az = ax
	aA = as
G:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(b0)
	aB = 1
	aC = (az | bZ) << 8
	aD = aA - aB
	if aD != 0 {
		v = v + aB
		az = aC
		aA = aD
		goto G
	}
	H = aC
f:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(b2)
	if l3 == H|b1 {
		goto H
	}
	ba = -1
I:
	m.G0 = d + 16
	bI = ba
	goto r
A:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, b, l0+72, n)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		goto B
	}
a:
	return 0
C:
	E = ap
	goto D
E:
	F = 0
J:
	u = e + b + F
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	at = 0
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(at)
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	au = u + 2
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint16)(unsafe.Add(a, uint32(au))) = uint16(at)
	G = F + 4
	if aq&-4 != G {
		F = G
		goto J
	}
	av = 8
	aw = (bW<<16 | bY<<(uint(av)%32) | bX) << (uint(av) % 32)
	if as == 0 {
		H = aw
		goto f
	}
	ax = aw
	ay = G + e
	goto F
H:
	f = int32(uint32(l3) >> 4)
	if f != 0 {
		goto K
	}
	if l3 == 0 {
		goto g
	}
	w = l3
	I = l2
	J = l1
L:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, b, d, n)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	K = l0 + 72
	aY = 0
	if w != 1 {
		goto M
	}
	o = aY
N:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(o+J))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(o+d))))
	a7 = cm ^ cn
	*(*uint8)(unsafe.Add(a, uint32(o+I))) = uint8(a7)
	a8 = o + K
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cp = co ^ a7
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cp)
O:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, K, K, n)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
g:
	a9 = 16 - e
	if a9 != 0 {
		goto P
	}
Q:
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, b, d, n)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(C)
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	da = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c9 ^ da
	db = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dc = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db ^ dc
	ba = 0
	goto I
K:
	m.T0[an].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l1, l2, f, n, b, l0+72)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aE = l3 & 15
	if aE == 0 {
		goto g
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aF = b4 + f&255
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(aF)
	aG = 8
	aH = int32(uint32(f) >> (uint(aG) % 32))
	aI = int32(uint32(aF) >> (uint(aG) % 32))
	if aH|aI == 0 {
		goto b
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	aJ = b5 + (aI + aH&255)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aJ)
	aK = int32(uint32(f) >> 16)
	aL = int32(uint32(aJ) >> 8)
	if aK|aL == 0 {
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	aM = b6 + (aL + aK&255)
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aM)
	aN = int32(uint32(f) >> 24)
	aO = int32(uint32(aM) >> 8)
	if aN|aO == 0 {
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aP = b7 + (aN + aO)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aP)
	aQ = int32(uint32(aP) >> 8)
	if aQ == 0 {
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aR = aQ + b8
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aR)
	aS = int32(uint32(aR) >> 8)
	if aS == 0 {
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	aT = aS + b9
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aT)
	aU = int32(uint32(aT) >> 8)
	if aU == 0 {
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aV = aU + ca
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aV)
	aW = int32(uint32(aV) >> 8)
	if aW == 0 {
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	cc = cb + aW
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(cc)
b:
	aX = l3 & -16
	w = aE
	I = aX + l2
	J = l1 + aX
	goto L
M:
	g = aY
R:
	aZ = g + I
	a0 = g + J
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a1 = g + d
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	a2 = ce ^ cf
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(a2)
	a3 = g + b
	a4 = a3 + 16
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	ch = cg ^ a2
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(ch)
	L = 1
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a0+L))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(a1+L))))
	a5 = ci ^ cj
	*(*uint8)(unsafe.Add(a, uint32(aZ+L))) = uint8(a5)
	a6 = a3 + 17
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	cl = ck ^ a5
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(cl)
	N = g + 2
	if w&14 != N {
		g = N
		goto R
	}
	if w&1 == 0 {
		goto O
	}
	o = N
	goto N
P:
	base.MemoryFill(m, b+e, int32(0), a9)
	goto Q
i:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, b, l0+72, h)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto j
k:
	Q = bc
	goto l
m:
	R = 0
S:
	x = R + (j + b)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(bg)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(x+3))))
	bh = x + 2
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*uint16)(unsafe.Add(a, uint32(bh))) = uint16(bg)
	S = R + 4
	if bd&-4 != S {
		R = S
		goto S
	}
	bi = 8
	bj = (cu<<16 | cw<<(uint(bi)%32) | cv) << (uint(bi) % 32)
	if bf == 0 {
		T = bj
		goto e
	}
	bk = bj
	bl = S + j
	goto n
p:
	if 16 <= uint32(l3) {
		goto T
	}
	ad = l2
	p = l3
	ae = l1
U:
	if p != 0 {
		goto V
	}
W:
	bG = 16 - j
	if bG != 0 {
		goto X
	}
Y:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, b, c, h)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(O)
	dj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	dk = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dj ^ dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dl ^ dm
	bH = 0
	goto q
T:
	br = l0 + 72
	z = l2
	bs = l3
	A = l1
Z:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, b, c, h)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	U = cC + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(U)
	if U&255 == U {
		goto c
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	V = cD + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(V)
	if V&255 == V {
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	W = cE + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(W)
	if W&255 == W {
		goto c
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	X = cF + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(X)
	if X&255 == X {
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	Y = cG + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(Y)
	if Y&255 == Y {
		goto c
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	Z = cH + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(Z)
	if Z&255 == Z {
		goto c
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aa = cI + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aa)
	if aa&255 == aa {
		goto c
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	cK = cJ + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(cK)
c:
	dd = *(*int64)(unsafe.Add(a, uint32(A+8)))
	de = *(*int64)(unsafe.Add(a, uint32(c)))
	df = *(*int64)(unsafe.Add(a, uint32(A)))
	al = de ^ df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al ^ dg
	dh = *(*int64)(unsafe.Add(a, uint32(c)+8))
	am = dd ^ dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am ^ di
	*(*int64)(unsafe.Add(a, uint32(z))) = al
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(c))) = al
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = am
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, br, br, h)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ab = 16
	bt = z + ab
	bu = A + ab
	ac = bs - ab
	if 15 < uint32(ac) {
		z = bt
		bs = ac
		A = bu
		goto Z
	}
	ad = bt
	p = ac
	ae = bu
	goto U
V:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, b, c, h)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	af = l0 + 72
	bv = 0
	if p != 1 {
		goto aa
	}
	q = bv
ab:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(q+ae))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(q+c))))
	bE = cV ^ cW
	*(*uint8)(unsafe.Add(a, uint32(q+ad))) = uint8(bE)
	bF = q + af
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	cY = cX ^ bE
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(cY)
ac:
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, af, af, h)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	goto W
aa:
	k = bv
ad:
	bw = k + ad
	bx = k + ae
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	by = k + c
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	bz = cN ^ cO
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(bz)
	bA = k + b
	bB = bA + 16
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	cQ = cP ^ bz
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(cQ)
	ag = 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bx+ag))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(by+ag))))
	bC = cR ^ cS
	*(*uint8)(unsafe.Add(a, uint32(bw+ag))) = uint8(bC)
	bD = bA + 17
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	cU = cT ^ bC
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(cU)
	ah = k + 2
	if p&14 != ah {
		k = ah
		goto ad
	}
	if p&1 == 0 {
		goto ac
	}
	q = ah
	goto ab
X:
	base.MemoryFill(m, b+j, int32(0), bG)
	goto Y
s:
	if l5 != 0 {
		goto ae
	}
af:
	bK = l5
	goto t
ae:
	base.MemoryCopy(m, l, l0+72, l5)
	goto af
u:
	bR = 0
	goto y
v:
	B = r
	bL = r
ag:
	bM = l + B
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	bN = l4 + B
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	bO = 1
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bM+bO))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bN+bO))))
	ai = bL | (c2 ^ c3) | (c4 ^ c5)
	aj = B + 2
	if l5&-2 != aj {
		B = aj
		bL = ai
		goto ag
	}
	if l5&1 == 0 {
		bQ = ai
		goto x
	}
	ak = aj
	bP = ai
	goto w
}
func Fn20109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, f, j, W, bm, bn, bo, s, bp, G, bq, br, bs, X, bt, ax int32
	var bu, bv, Y, bw, Z, ay, g, bx, by, H, az, bz, bA, aA, k, aa int32
	var bB, b, c, l, aB, aC, ab, bC, ac, bD, aD, aE, aF, aG, ad, d int32
	var bE, I, J, v, bF, aH, aI, aJ, aK, w, x, y, aL, aM, aN, bG int32
	var aO, aP, bH, aQ, bI, t, n, h, aR, u, K, bJ, bK, bL, bM, bN int32
	var ae, aS, aT, af, aU, L, ag, bO, ah, ai, aj, aV, aW, aX, ak, aY int32
	var al, aZ, am, bP, bQ, bR, bS, q, r, a0, bT, a1, bU, bV, an, bW int32
	var a2, ao, z, A, B, bX, bY, ap, N, O, bZ, b0, a3, b1, b2, P int32
	var Q, R, S, o, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, aq, ar, as, C int32
	var T, a4, a5, a6, a7, at, au, a8, a9, ba, bb, bc, bd, be, bf, U int64
	var bg, ch, ci, V, av, i, e, aw, bh, p, D, bi, bj, E, bk, bl int64
	_, _ = cb, cd
	F = m.G0
	f = F + -64
	m.G0 = f
	j = Fn27955(m, l1)
	a = m.M
	T = base.I64_extend_i32_u(j)
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W&64 == 0 {
		goto x
	}
	if uint32(j) < 5 {
		goto f
	}
y:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if bn^1701603686|(bo^58) != 0 {
		goto f
	}
	a4 = T & 3
	a5 = T + 8
	if uint32(j-1) < 3 {
		goto z
	}
	s = l1
	a6 = a5
	a7 = 0
A:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	G = 38
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	at = base.I64_extend_i32_u(base.B2i32(bp == G)) + (base.I64_extend_i32_u(base.B2i32(bq == G)) + (base.I64_extend_i32_u(base.B2i32(br == G)) + (a6 + base.I64_extend_i32_u(base.B2i32(bs == G)))))
	au = a7 + 4
	if T&4294967292 != au {
		s = s + 4
		a6 = at
		a7 = au
		goto A
	}
	if a4 == 0 {
		be = at
		goto B
	}
	a8 = at
	a9 = au
C:
	X = l1 + base.I32_wrap_i64(a9)
	ba = a8
	bb = a4
D:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bc = ba + base.I64_extend_i32_u(base.B2i32(bt == 38))
	bd = bb - 1
	if bd != 0 {
		X = X + 1
		ba = bc
		bb = bd
		goto D
	}
	be = bc
B:
	ax = 7
	bu = Fn19861(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		C = ax
		goto c
	}
	Y = Fn19863(m, be)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if Y == 0 {
		C = ax
		goto c
	}
	Z = W | 64
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay
	g = Y + 4
	bf = 5
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if bx != 47 {
		V = bf
		goto g
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if by != 47 {
		V = bf
		goto g
	}
	H = 0
	U = 7
E:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(H+(l1+7)))))
	if az == 0 {
		goto o
	}
	if az == 47 {
		goto o
	}
	H = H + 1
	U = U + 1
	goto E
c:
	m.G0 = f - -64
	return C
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ar
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	C = aq
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l5))) = S
	o = Q - 4
F:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(o+3))))
	if b3 != 0 {
		goto j
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(o+2))))
	if b4 != 0 {
		goto j
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(o+1))))
	if b5 != 0 {
		goto j
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if b6 == 0 {
		goto G
	}
j:
	o = o - 1
	goto F
k:
	bX = Fn19861(m)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
J:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	b1 = Fn19881(m, 8570888, F+-48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	P = 1
	Q = A
	R = B
	S = b1
	goto h
f:
	a1 = 7
	bU = Fn19861(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if bU != 0 {
		C = a1
		goto c
	}
	an = Fn19863(m, T+8)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if an == 0 {
		C = a1
		goto c
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = a2
	ao = an + 4
	if j == a2 {
		goto p
	}
	if j == 0 {
		goto p
	}
	base.MemoryCopy(m, ao, l1, j)
p:
	*(*int32)(unsafe.Add(a, uint32(j+ao))) = 0
	z = l0
	A = ao
	B = W & -65
	goto k
x:
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if bm == 0 {
		goto f
	}
	if 4 < uint32(j) {
		goto y
	}
	goto f
z:
	a8 = a5
	a9 = 0
	goto C
a:
	return 0
g:
	av = V
	aA = ay
	i = 0
K:
	k = base.I32_wrap_i64(i)
	aa = g + k
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1+base.I32_wrap_i64(av)))))
	b = bB
	e = av
	c = aA
b:
	l = b & 255
	if l == 0 {
		goto q
	}
	if l == 35 {
		goto q
	}
	aB = base.I32_wrap_i64(e)
	aC = l1 + aB
	aw = e + 1
	if l != 37 {
		goto l
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1+base.I32_wrap_i64(aw)))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[45]))))
	if bC&8 == 0 {
		goto l
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aC+2))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[45]))))
	if bD&8 == 0 {
		goto l
	}
	bh = e + 3
	aD = 1
	aE = 7
	aF = 9
	aG = (int32(uint32(base.I32_extend8_s(ac<<(uint(aD)%32)))>>(uint(aE)%32))&aF+ac)&15 | (int32(uint32(base.I32_extend8_s(ab<<(uint(aD)%32)))>>(uint(aE)%32))&aF+ab)<<4
	if aG&255 != 0 {
		aL = k
		aM = aG
		aN = c
		bk = i
		bl = bh
		goto r
	}
	ad = l1 + 3 + aB
	p = bh
L:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if d == 0 {
		b = d
		e = p
		goto b
	}
	if d == 35 {
		b = d
		e = p
		goto b
	}
	if base.B2i32(c == 0)&base.B2i32(d == 63) != 0 {
		b = d
		e = p
		goto b
	}
	if c == 1 {
		goto M
	}
	if c != 2 {
		goto s
	}
	if d == 38 {
		b = d
		e = p
		goto b
	}
s:
	ad = ad + 1
	p = p + 1
	goto L
N:
	bg = U - 7
	if 9 < uint64(bg) {
		goto m
	}
	switch base.I32_wrap_i64(bg) - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		goto m
	case 8:
		goto O
	default:
		V = U
		goto g
	}
o:
	goto N
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1 + 7
	bz = Fn19881(m, 8557827, f)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	P = 1
	Q = g
	R = Z
	S = bz
	goto h
O:
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+7))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	if ch^8317981851476258668|(ci^116) != 0 {
		goto m
	}
	V = 16
	goto g
P:
	if c == 1 {
		goto Q
	}
	aO = k
R:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(aO+g))) = aP
	bH = Fn27955(m, g)
	a = m.M
	aQ = bH + g + 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if bI == aP {
		z = l0
		A = g
		B = Z
		goto k
	}
	t = l0
	n = aQ
	h = Z
S:
	aR = Fn27955(m, n)
	a = m.M
	u = n + aR + 1
	K = Fn27955(m, u)
	a = m.M
	switch aR - 3 {
	case 0:
		goto T
	case 1:
		goto U
	case 2:
		goto V
	default:
		q = t
		r = h
	}
d:
	a0 = u + K + 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if bT != 0 {
		t = q
		n = a0
		h = r
		goto S
	}
	z = q
	A = g
	B = r
	goto k
q:
	goto P
r:
	*(*uint8)(unsafe.Add(a, uint32(aL+g))) = uint8(aM)
	av = bl
	aA = aN
	i = bk + 1
	goto K
e:
	aL = w
	aM = x
	aN = y
	bk = E
	bl = aw
	goto r
t:
	w = aJ
	x = aK
	y = 1
	E = bj
	goto e
W:
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aI)
	bi = i + 1
	aJ = base.I32_wrap_i64(bi)
	aK = aI
	bj = bi
	goto t
X:
	aH = 0
	if base.B2i32(c == aH)&base.B2i32(l == 63) == aH {
		goto Y
	}
Z:
	w = k
	x = 0
	y = 1
	E = i
	goto e
aa:
	if l == 38 {
		goto W
	}
	w = k
	x = 0
	y = 2
	E = i
	goto e
l:
	if c != 1 {
		goto X
	}
	if base.B2i32(l != 61)&base.B2i32(l != 38) != 0 {
		aJ = k
		aK = b
		bj = i
		goto t
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aa-1))))
	if bE == 0 {
		goto ab
	}
	goto aa
M:
	if d == 38 {
		b = d
		e = p
		goto b
	}
	if d == 61 {
		b = d
		e = p
		goto b
	}
	goto s
ab:
	I = aC
	D = aw
ac:
	J = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(I+J))))
	if v == 0 {
		goto ad
	}
	if v == 35 {
		goto ae
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if bF == 38 {
		goto af
	}
	I = I + 1
	D = D + 1
	goto ac
ad:
	b = v
	e = D
	c = J
	goto b
ae:
	b = v
	e = D
	c = J
	goto b
af:
	b = v
	e = D
	c = J
	goto b
Y:
	if c != 2 {
		w = k
		x = b
		y = c
		E = i
		goto e
	}
	if l != 38 {
		w = k
		x = b
		y = c
		E = i
		goto e
	}
	goto Z
Q:
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bG)
	aO = base.I32_wrap_i64(i) + 1
	goto R
ag:
	if aS < am&-129 {
		goto ah
	}
	q = t
	r = am | h&aT
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae
	bP = Fn19881(m, 8574903, F+-32)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	P = 1
	Q = g
	R = h
	S = bP
	goto h
u:
	aU = *(*int32)(unsafe.Add(a, uint32(af)))
	if aU == 0 {
		goto n
	}
	L = af + 4
	ag = aU
ai:
	bO = Fn27955(m, ag)
	a = m.M
	if bO == K {
		goto aj
	}
ak:
	aZ = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if aZ != 0 {
		L = L + 8
		ag = aZ
		goto ai
	}
	goto n
U:
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if bN != 1701080941 {
		q = t
		r = h
		goto d
	}
	ae = 8511984
	aS = h & 135
	aT = -136
	af = 23784976
	goto u
V:
	bL = *(*int32)(unsafe.Add(a, uint32(n)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(n+4))))
	if bL^1751343459|(bM^101) != 0 {
		q = t
		r = h
		goto d
	}
	ae = 8843017
	aS = 393216
	aT = -393217
	af = 23784944
	goto u
T:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	if bJ^26230|(bK^115) != 0 {
		q = t
		r = h
		goto d
	}
	q = u
	r = h
	goto d
al:
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if am != 0 {
		goto ag
	}
	goto n
aj:
	ah = 0
	if K == ah {
		al = ah
		goto v
	}
	ai = u
	aj = ag
	aV = K
am:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if aW == aX {
		goto an
	}
	al = aW - aX
v:
	if al == 0 {
		goto al
	}
	goto ak
an:
	ak = 1
	aY = aV - ak
	if aY != 0 {
		ai = ai + ak
		aj = aj + ak
		aV = aY
		goto am
	}
	al = ah
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ae
	bR = Fn19881(m, 8575234, F+-16)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	P = 3
	Q = g
	R = h
	S = bR
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	if N != 0 {
		aq = ap
		ar = A
		as = B
		goto i
	}
	goto J
H:
	ap = 0
	N = *(*int32)(unsafe.Add(a, _consts[46]))
	if z == ap {
		goto w
	}
	if N == 0 {
		goto w
	}
	O = N
ao:
	bZ = *(*int32)(unsafe.Add(a, uint32(O)+16))
	b0 = Fn27948(m, z, bZ)
	a = m.M
	if b0 == 0 {
		goto ap
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if a3 != 0 {
		O = a3
		goto ao
	}
	goto I
ap:
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	aq = ap
	ar = A
	as = B
	goto i
G:
	b7 = *(*int32)(unsafe.Add(a, _consts[47]))
	if b7 != 0 {
		goto aq
	}
ar:
	cf = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[cf].(func(*base.Module, int32))(m, o)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aq = P
	ar = 0
	as = R
	goto i
aq:
	b8 = *(*int32)(unsafe.Add(a, _consts[49]))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = 25702016
	cc = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = cc - b9
	cd = 25702052
	ce = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = ce - 1
	goto ar
}
func Fn20383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, e, c, k, o, Y, x, i, Z, aa, ab, ac, aW, ad, ae int32
	var aX, aY, af, ag, aZ, a0, a1, a2, ah, ai, a3, aj, a4, ak, a5, al int32
	var a6, am, a7, a8, a9, ba, s, t, bb, an, ao, f, ap, bc, bd, be int32
	var p, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, C, u int32
	var aq, q, D, ar, d, bs, bt, as, bu, bv, J, at, y, K, bw, L int32
	var N, O, P, au, bx, av, aw, by, bz, ax, bA, bB, ay, z, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var E, bU, bV, bW, bX, F, bY, bZ, b0, az, b1, aA, v, Q, b2, aB int32
	var g, b3, aC, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, w, cm, cn, co, cp, cq, cr, G, cs, ct, cu int32
	var cv, l, aD, A, j, aE, aF, cw, h, aG, cx, cy, R, aH, aI, cz int32
	var cA, cB, H, S, T, cC, cD, cE, cF, B, aJ, U, aK, V, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, aL, cQ, cR, n, aM, cS, cT int32
	var aN, aO, aP, aQ, aR, I, W, aS, r int64
	var aT, aU, X float64
	_, _, _, _, _, _, _, _ = bc, bN, bP, bX, cg, ci, cO, cS
	aV = m.G0
	b = aV - 208
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, uint32(e)+20))
	k = b + 20
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) <= uint32(l1) {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = x + l1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aa = int32(uint32(Z) >> 4)
	if uint32(Z) <= 191 {
		s = aa
		t = 1
		goto f
	}
	switch aa - 12 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	ah = l1 + 8
	if uint32(o) <= uint32(ah) {
		goto x
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	if a3 != 0 {
		goto y
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if a4 != 0 {
		goto z
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	if a5 != 0 {
		goto A
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if a6 != 0 {
		goto B
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+x))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	s = a7 | (a8<<16 | a9<<24 | ba<<8)
	t = 9
f:
	aN = base.I64_extend_i32_u(t) + (base.I64_extend_i32_u(s) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(o)) < uint64(aN) {
		goto C
	}
D:
	an = s
	ao = t
E:
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	f = ao
c:
	if f == 0 {
		goto F
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = be + l1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch bf & 15 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	case 3, 4:
		goto J
	case 5, 6:
		goto K
	case 7, 10:
		goto L
	case 8, 9:
		goto M
	case 11, 12:
		goto N
	default:
		n = e
	}
d:
	aM = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = aM
	cS = Fn19921(m, n, 9068794, -1, aM, -1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
b:
	m.G0 = b + 208
	return
t:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	f = Y
	goto c
w:
	af = l1 + 4
	if uint32(o) <= uint32(af) {
		goto O
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(af+x))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	s = aZ | (a0<<16 | a1<<24 | a2<<8)
	t = 5
	goto f
v:
	ad = l1 + 2
	if uint32(o) <= uint32(ad) {
		goto P
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(ad+x))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	s = aX | aY<<8
	t = 3
	goto f
u:
	ab = l1 + 1
	if !(uint32(o) <= uint32(ab)) {
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(ab+x))))
		s = aW
		t = 2
		goto f
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	f = ac
	goto c
P:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	f = ae
	goto c
O:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	f = ag
	goto c
x:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	f = ai
	goto c
y:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	f = aj
	goto c
z:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	f = ak
	goto c
A:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	f = al
	goto c
B:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	f = am
	goto c
C:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if uint64(base.I64_extend_i32_u(o-bb)) < uint64(aN) {
		an = 0
		ao = 0
		goto E
	}
	goto D
F:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = ap
	bc = Fn19921(m, e, 9068794, -1, ap, -1)
	a = m.M
	bd = m.ExcPending
	if bd == 0 {
		goto b
	}
a:
	return
e:
	Fn19997(m, l2)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
N:
	switch l3 {
	case 0:
		goto Q
	default:
	case 2:
		goto h
	}
R:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cM + f
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	cN = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(cN)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 50
	cO = Fn20401(m, b+152, 0, b+24)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aL = 0
	Fn20402(m, b+24, aL, aL)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
M:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aS = base.I64_extend_i32_u(G) + 1
	if c != 0 {
		goto S
	}
	cu = Fn19863(m, aS)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	l = cu
T:
	if l == 0 {
		goto e
	}
	aD = 0
	if G != 0 {
		goto U
	}
	V = aD
V:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(V+l))) = uint8(cG)
	Fn19995(m, l2, l, V, 1, 14031)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto b
L:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn19995(m, l2, f+p, cq, 1, -1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = b2 + l1 + Q
	if aB == 0 {
		goto e
	}
	g = Fn19876(m, c, base.I64_extend_i32_s(v)+1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	if v != 0 {
		goto W
	}
X:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(g+v))) = uint8(aC)
	b4 = Fn20121(m, g, b+8)
	a = m.M
	if c == aC {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(b5) <= uint32(g) {
		goto m
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(b6) <= uint32(g) {
		goto Y
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(g) < uint32(b8) {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(g))) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = g
j:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b4 <= 0 {
		n = w
		goto d
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+8))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+17)))
	if cm&144 != 0 {
		goto Z
	}
	co = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(co)
aa:
	if base.F64_ne(X, X) != 0 {
		goto b
	}
	cp = 8
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(cp)
	*(*float64)(unsafe.Add(a, uint32(w))) = X
	goto b
K:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aA == 0 {
		n = e
		goto d
	}
	v = aA
	Q = f
	goto i
J:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C == 0 {
		n = e
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f+p))))
	if u == 45 {
		goto ab
	}
	q = C
	D = f
ac:
	ar = D + p
	if ar == 0 {
		goto e
	}
	d = Fn19876(m, c, base.I64_extend_i32_s(q)+1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	if q != 0 {
		goto ad
	}
ae:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(q+d))) = uint8(bt)
	as = b + 24
	aO = 0
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bu != 48 {
		goto n
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bv|32 != 120 {
		goto n
	}
	J = 1
af:
	at = 1
	y = J + at
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+J+at))))
	if K == 48 {
		J = y
		goto af
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[45]))))
	if bw&8 == 0 {
		goto ag
	}
	L = K
	N = y
	aP = aO
ah:
	O = 1
	aQ = base.I64_extend_i32_u((int32(uint32(base.I32_extend8_s(L<<(uint(O)%32)))>>7)&9+L)&15) | aP<<4
	P = N + O
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d+N+O))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[45]))))
	if bx&8 != 0 {
		L = au
		N = P
		aP = aQ
		goto ah
	}
	av = P
	aR = aQ
	aw = d + P
ai:
	*(*int64)(unsafe.Add(a, uint32(as))) = aR
	if 16 < av-y {
		ay = 2
		goto o
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	z = base.B2i32(by != 0)
aj:
	if c == 0 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(bC) <= uint32(d) {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(bD) <= uint32(d) {
		goto ak
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(d) < uint32(bF) {
		goto q
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = d
k:
	if z == 0 {
		goto al
	}
	bX = base.B2i32(u != 45)
	if u != 45 {
		goto r
	}
	if z != 3 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	if bY&144 != 0 {
		goto am
	}
	b0 = 4
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(b0)
	*(*int64)(unsafe.Add(a, uint32(F))) = int64(-9223372036854775807 - 1)
	goto b
I:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bo != 0 {
		n = e
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if bp&144 != 0 {
		goto an
	}
	br = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(br)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto b
H:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bk != 0 {
		n = e
		goto d
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if bl&144 != 0 {
		goto ao
	}
	bn = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bn)
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	goto b
G:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bg != 0 {
		n = e
		goto d
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if bh&144 == 0 {
		bj = 1
		*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(bj)
		goto b
	}
	Fn19922(m, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
ao:
	Fn19920(m, e, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
an:
	Fn19920(m, e, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
ab:
	if C == 1 {
		n = e
		goto d
	}
	aq = 1
	q = C - aq
	D = f + aq
	goto ac
ad:
	base.MemoryCopy(m, d, ar, q)
	goto ae
o:
	z = ay
	goto aj
n:
	bz = Fn27962(m, d, 9158554)
	a = m.M
	ax = bz & 1073741823
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d+ax))))
	bB = Fn20042(m, d, as, ax+base.B2i32(bA != 0), 1)
	a = m.M
	ay = bB
	goto o
ag:
	av = y
	aR = aO
	aw = d + y
	goto ai
p:
	bJ = *(*int32)(unsafe.Add(a, _consts[47]))
	if bJ != 0 {
		goto ap
	}
aq:
	bR = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[bR].(func(*base.Module, int32))(m, d)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto k
q:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if bH == 0 {
		goto p
	}
	Fn19856(m, c, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto k
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
	goto k
ap:
	bK = *(*int32)(unsafe.Add(a, _consts[49]))
	bL = m.T0[bK].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = 25702016
	bO = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bO - bL
	bP = 25702052
	bQ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bQ - 1
	goto aq
al:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if I < 0 {
		goto ar
	}
	if u == 45 {
		goto as
	}
	W = I
at:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if bU&144 != 0 {
		goto au
	}
	bW = 4
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(bW)
	*(*int64)(unsafe.Add(a, uint32(E))) = W
	goto b
ar:
	aT = base.F64_convert_i64_u(I)
	if u == 45 {
		goto av
	}
	aU = aT
aw:
	Fn19999(m, l2, aU)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto b
av:
	aU = base.F64_neg(aT)
	goto aw
as:
	W = 0 - I
	goto at
au:
	Fn19920(m, E, W)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
r:
	if u != 45 {
		goto s
	}
	if z == 1 {
		goto s
	}
	az = 1
	v = q + az
	Q = D - az
	goto i
am:
	Fn19920(m, F, int64(-9223372036854775807-1))
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto b
s:
	if z != 1 {
		v = q
		Q = D
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = b1
	goto d
W:
	base.MemoryCopy(m, g, aB, v)
	goto X
l:
	cc = *(*int32)(unsafe.Add(a, _consts[47]))
	if cc != 0 {
		goto ax
	}
ay:
	ck = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[ck].(func(*base.Module, int32))(m, g)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto j
m:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if ca == 0 {
		goto l
	}
	Fn19856(m, c, g)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto j
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = g
	goto j
ax:
	cd = *(*int32)(unsafe.Add(a, _consts[49]))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = 25702016
	ch = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = ch - ce
	ci = 25702052
	cj = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = cj - 1
	goto ay
Z:
	Fn19922(m, w)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto aa
S:
	cs = Fn19876(m, c, aS)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	l = cs
	goto T
U:
	A = 0
	j = aD
az:
	aE = A + (f + p)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF == 92 {
		goto aA
	}
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(aF)
	aJ = A
	U = j + 1
aB:
	aK = aJ + 1
	if uint32(aK) < uint32(G) {
		A = aK
		j = U
		goto az
	}
	V = U
	goto V
aA:
	cw = Fn20394(m, aE, G-A, b+24)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(h) <= 127 {
		goto aC
	}
	if uint32(h) <= 2047 {
		goto aD
	}
	if uint32(h) <= 65535 {
		goto aE
	}
	if h == 629145 {
		B = j
		goto g
	}
	H = j + l
	S = 63
	T = 128
	cC = h&S | T
	*(*uint8)(unsafe.Add(a, uint32(H+3))) = uint8(cC)
	cD = int32(uint32(h)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(cD)
	cE = int32(uint32(h)>>6)&S | T
	*(*uint8)(unsafe.Add(a, uint32(H+2))) = uint8(cE)
	cF = int32(uint32(h)>>12)&S | T
	*(*uint8)(unsafe.Add(a, uint32(H+1))) = uint8(cF)
	B = j + 4
g:
	aJ = A + cw - 1
	U = B
	goto aB
aC:
	*(*uint8)(unsafe.Add(a, uint32(j+l))) = uint8(h)
	B = j + 1
	goto g
aD:
	aG = j + l
	cx = h&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(aG+1))) = uint8(cx)
	cy = int32(uint32(h)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(cy)
	B = j + 2
	goto g
aE:
	R = j + l
	aH = 63
	aI = 128
	cz = h&aH | aI
	*(*uint8)(unsafe.Add(a, uint32(R+2))) = uint8(cz)
	cA = int32(uint32(h)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(cA)
	cB = int32(uint32(h)>>6)&aH | aI
	*(*uint8)(unsafe.Add(a, uint32(R+1))) = uint8(cB)
	B = j + 3
	goto g
h:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn19995(m, l2, p, cK+f, 0, -1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
Q:
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI)+8)))
	if cJ&16 == 0 {
		goto R
	}
	goto h
	goto h
}
func Fn21102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bx, et, c, eu, ev, i, N, by, aH, ew, e, bz, aI, bA, bB, bC int32
	var k, aJ, bD, bE, bF, aK, bG, O, bH, af, bI, aL, bJ, bK, aM, ag int32
	var bL, bM, bN, bO, bP, ex, bQ, ey, ah, f, bR, aN, ai, bS, bT, bU int32
	var l, aO, bV, bW, bX, aP, bY, P, bZ, aj, b0, aQ, b1, b2, aR, ak int32
	var b3, b4, b5, b6, b7, b8, ez, b9, n, eA, o, p, aS, ca, cb, cc int32
	var aT, cd, Q, ce, al, cf, aU, cg, ch, aV, am, ci, cj, ck, cl, cm int32
	var cn, eB, co, q, H, I, J, eC, r, cp, R, eD, D, K, aW, cq int32
	var cr, S, s, aX, cs, ct, cu, aY, cv, T, cw, an, cx, aZ, cy, cz int32
	var a0, ao, cA, cB, cC, cD, cE, cF, eE, cG, t, a1, ap, eF, eG, g int32
	var cH, a2, cI, cJ, cK, u, a3, cL, cM, cN, a4, cO, U, cP, aq, cQ int32
	var a5, cR, cS, a6, ar, cT, cU, cV, cW, cX, cY, eH, cZ, v, eI, as int32
	var eJ, eK, h, c0, a7, c1, c2, c3, w, a8, c4, c5, c6, a9, c7, V int32
	var c8, at, c9, ba, da, db, bb, au, dc, dd, de, df, dg, dh, eL, di int32
	var x, eM, L, av, W, aw, ax, eN, eO, eP, dj, eQ, eR, dk, dl, ay int32
	var dm, dn, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, az int32
	var e5, y, e6, e7, e8, do, dp, dq, bc, dr, e9, ds, bd, fa, fb, fc int32
	var aA, dt, be, du, dv, dw, fd, fe, bf, bg, bh, dx, dy, ff, X, fg int32
	var bi, fh, b, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, E, Y, G int32
	var fs, ft, dz, dA, fu, fv, fw, Z, F, dB, bj, dC, fx, fy, dD, fz int32
	var dE, fA, fB, dF, aa, dG, dH, bk, dI, dJ, j, fC, dK, dL, bl, fD int32
	var dM, fE, fF, fG, bm, fH, fI, dN, dO, fJ, z, bn, dP, dQ, dR, bo int32
	var dS, ab, dT, aB, dU, bp, dV, dW, bq, aC, dX, dY, dZ, d0, d1, d2 int32
	var fK, d3, A, d4, d5, fL, d, d6, d7, br, d8, d9, ea, B, bs, eb int32
	var ec, ed, bt, ee, ac, ef, aD, eg, bu, eh, ei, bv, aE, ej, ek, el int32
	var em, en, eo, fM, ep, C, fN, aF, bw, eq, fO int32
	var fP, fQ, fR, ad, er, ae, es, aG int64
	_, _, _, _, _ = eX, eZ, fm, fo, fy
	bx = 0
	et = m.G0
	c = et - 32
	m.G0 = c
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = eu + ev
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	by = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if i < by {
		goto z
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eC == 0 {
		goto A
	}
	r = l1 + 88
	cp = 0
	R = bx
B:
	if cp != 0 {
		goto C
	}
	Fn21084(m, l0, l1)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if D == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	cr = 8
	S = (cq<<(uint(cr)%32) | int32(uint32(cq)>>(uint(cr)%32))) & 65535
	if S == 0 {
		goto s
	}
	if K <= S {
		goto s
	}
	s = S + aW
	aX = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 0 <= aX {
		goto D
	}
	cs = 255
	ct = aX & cs
	cu = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	aY = cu & cs
	if 0 <= cu {
		goto E
	}
	cv = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	T = (cv&127 | ct<<14) & 2080895
	if 0 <= cv {
		goto F
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(s)+3)))
	an = (aY<<14 | cw&127) & 2080895
	if 0 <= cw {
		goto G
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	aZ = cx | T<<14
	cy = base.I32_extend8_s(cx)
	if 0 <= cy {
		goto H
	}
	cz = int32(*(*int8)(unsafe.Add(a, uint32(s)+5)))
	a0 = cz&255 | an<<14
	ao = an | T<<7
	if 0 <= cz {
		goto I
	}
	cA = int32(*(*int8)(unsafe.Add(a, uint32(s)+6)))
	cB = cA&255 | aZ<<14
	if 0 <= cA {
		goto J
	}
	cD = int32(*(*int8)(unsafe.Add(a, uint32(s)+7)))
	cE = cD&255 | a0<<14
	cF = cB & 2080895
	if 0 <= cD {
		goto K
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	cG = 15
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(cE<<8&532709120|(eE|cF<<(uint(cG)%32))) | base.I64_extend_i32_u(int32(uint32(cy)>>3)&cG|ao<<4)<<32
	t = 9
c:
	a1 = t + S
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_u(a1)
	ap = *(*int32)(unsafe.Add(a, uint32(D)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if eF <= ap {
		W = a1
		aw = ap
		ax = R
		goto n
	}
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	g = eG + ap
	cH = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	a2 = cH & 255
	if 0 <= cH {
		goto L
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	cJ = cI & 255
	if 0 <= cI {
		goto M
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	if 0 <= cK {
		goto N
	}
	u = c + 24
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= a3 {
		goto O
	}
	cL = 255
	cM = a3 & cL
	cN = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	a4 = cN & cL
	if 0 <= cN {
		goto P
	}
	cO = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	U = (cO&127 | cM<<14) & 2080895
	if 0 <= cO {
		goto Q
	}
	cP = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	aq = (a4<<14 | cP&127) & 2080895
	if 0 <= cP {
		goto R
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	a5 = cQ | U<<14
	cR = base.I32_extend8_s(cQ)
	if 0 <= cR {
		goto S
	}
	cS = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	a6 = cS&255 | aq<<14
	ar = aq | U<<7
	if 0 <= cS {
		goto T
	}
	cT = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	cU = cT&255 | a5<<14
	if 0 <= cT {
		goto U
	}
	cW = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	cX = cW&255 | a6<<14
	cY = cU & 2080895
	if 0 <= cW {
		goto V
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	cZ = 15
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(cX<<8&532709120|(eH|cY<<(uint(cZ)%32))) | base.I64_extend_i32_u(int32(uint32(cR)>>3)&cZ|ar<<4)<<32
	v = 9
d:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = eI & 2147483647
	as = v
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = ap + as
	eJ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	W = a1
	aw = eJ
	ax = R
n:
	if W <= aw {
		cp = W
		R = ax
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	dj = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eP
	*(*int32)(unsafe.Add(a, uint32(c))) = eN
	Fn21031(m, dj, 9280791, c)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
t:
	es = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ae + es
	fL = *(*int32)(unsafe.Add(a, uint32(d5)))
	d = fL + base.I32_wrap_i64(ae)
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if d6 < 0 {
		goto W
	}
	bw = d6
X:
	eq = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32(bw) >> (uint(eq) % 32))
	fO = bw & eq
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(fO)
	goto b
A:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if fg&1 == 0 {
		goto Y
	}
Z:
	fi = *(*int32)(unsafe.Add(a, _consts[47]))
	if fi != 0 {
		goto aa
	}
ab:
	fq = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[fq].(func(*base.Module, int32))(m, N)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto b
u:
	if dn == 0 {
		goto ac
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if eS&1 != 0 {
		goto ad
	}
	Fn21103(m, l0, l1, dm)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	e4 = m.G0
	az = e4 - 16
	m.G0 = az
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e5 == 0 {
		goto ae
	}
af:
	m.G0 = az + 16
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
z:
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ew <= i {
		goto ag
	}
	o = i + aH
	p = c + 24
	aS = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if 0 <= aS {
		goto ah
	}
	ca = 255
	cb = aS & ca
	cc = int32(*(*int8)(unsafe.Add(a, uint32(o)+1)))
	aT = cc & ca
	if 0 <= cc {
		goto ai
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(o)+2)))
	Q = (cd&127 | cb<<14) & 2080895
	if 0 <= cd {
		goto aj
	}
	ce = int32(*(*int8)(unsafe.Add(a, uint32(o)+3)))
	al = (aT<<14 | ce&127) & 2080895
	if 0 <= ce {
		goto ak
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	aU = cf | Q<<14
	cg = base.I32_extend8_s(cf)
	if 0 <= cg {
		goto al
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(o)+5)))
	aV = ch&255 | al<<14
	am = al | Q<<7
	if 0 <= ch {
		goto am
	}
	ci = int32(*(*int8)(unsafe.Add(a, uint32(o)+6)))
	cj = ci&255 | aU<<14
	if 0 <= ci {
		goto an
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(o)+7)))
	cm = cl&255 | aV<<14
	cn = cj & 2080895
	if 0 <= cl {
		goto ao
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	co = 15
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cm<<8&532709120|(eB|cn<<(uint(co)%32))) | base.I64_extend_i32_u(int32(uint32(cg)>>3)&co|am<<4)<<32
	q = 9
e:
	fP = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	fQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = fP + fQ
	H = i + q
	I = 0
	J = bx
k:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(H)
	ay = N
	dm = I
	dn = J
	goto u
ag:
	e = by + aH
	bz = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aI = bz & 255
	if 0 <= bz {
		ah = aI
		goto p
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	bB = bA & 255
	if 0 <= bA {
		goto ap
	}
	bC = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if 0 <= bC {
		goto aq
	}
	k = c + 24
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= aJ {
		goto ar
	}
	bD = 255
	bE = aJ & bD
	bF = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	aK = bF & bD
	if 0 <= bF {
		goto as
	}
	bG = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	O = (bG&127 | bE<<14) & 2080895
	if 0 <= bG {
		goto at
	}
	bH = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	af = (aK<<14 | bH&127) & 2080895
	if 0 <= bH {
		goto au
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	aL = bI | O<<14
	bJ = base.I32_extend8_s(bI)
	if 0 <= bJ {
		goto av
	}
	bK = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	aM = bK&255 | af<<14
	ag = af | O<<7
	if 0 <= bK {
		goto aw
	}
	bL = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	bM = bL&255 | aL<<14
	if 0 <= bL {
		goto ax
	}
	bN = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	bO = bN&255 | aM<<14
	bP = bM & 2080895
	if 0 <= bN {
		goto ay
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	bQ = 15
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bO<<8&532709120|(ex|bP<<(uint(bQ)%32))) | base.I64_extend_i32_u(int32(uint32(bJ)>>3)&bQ|ag<<4)<<32
f:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = ey & 2147483647
p:
	if i == ah {
		goto az
	}
	f = i + aH
	bR = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aN = bR & 255
	ai = 1
	if 0 <= bR {
		goto aA
	}
	bS = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	bT = bS & 255
	if 0 <= bS {
		goto aB
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	if 0 <= bU {
		goto aC
	}
	l = c + 24
	aO = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= aO {
		goto aD
	}
	bV = 255
	bW = aO & bV
	bX = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	aP = bX & bV
	if 0 <= bX {
		goto aE
	}
	bY = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	P = (bY&127 | bW<<14) & 2080895
	if 0 <= bY {
		goto aF
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	aj = (aP<<14 | bZ&127) & 2080895
	if 0 <= bZ {
		goto aG
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	aQ = b0 | P<<14
	b1 = base.I32_extend8_s(b0)
	if 0 <= b1 {
		goto aH
	}
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	aR = b2&255 | aj<<14
	ak = aj | P<<7
	if 0 <= b2 {
		goto aI
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	b4 = b3&255 | aQ<<14
	if 0 <= b3 {
		goto aJ
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	b7 = b6&255 | aR<<14
	b8 = b4 & 2080895
	if 0 <= b6 {
		goto aK
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	b9 = 15
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(b7<<8&532709120|(ez|b8<<(uint(b9)%32))) | base.I64_extend_i32_u(int32(uint32(b1)>>3)&b9|ak<<4)<<32
	n = 9
g:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = i + n
	I = eA & 2147483647
	J = ai
	goto k
ap:
	ah = aI<<7&16256 | bB
	goto p
aq:
	ah = bB<<7&16256 | aI<<14&2080768 | bC
	goto p
ar:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aJ) & 255
	goto f
as:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bE<<7&16256 | aK)
	goto f
at:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(O | aK<<7&16256)
	goto f
au:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(af | O<<7)
	goto f
av:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aL|af<<7) | base.I64_extend_i32_u(int32(uint32(O)>>18))<<32
	goto f
aw:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(aM|aL<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ag)>>18))<<32
	goto f
ax:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bM&-266354561|aM<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ag)>>11))<<32
	goto f
ay:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(bO&-266354561|bP<<7) | base.I64_extend_i32_u(int32(uint32(ag)>>4))<<32
	goto f
az:
	H = i
	I = 0
	J = 1
	goto k
aA:
	H = i + 1
	I = aN
	J = ai
	goto k
aB:
	H = i + 2
	I = aN<<7&16256 | bT
	J = ai
	goto k
aC:
	H = i + 3
	I = bT<<7&16256 | aN<<14&2080768 | bU
	J = ai
	goto k
aD:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aO) & 255
	n = 1
	goto g
aE:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(bW<<7&16256 | aP)
	n = 2
	goto g
aF:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(P | aP<<7&16256)
	n = 3
	goto g
aG:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aj | P<<7)
	n = 4
	goto g
aH:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aQ|aj<<7) | base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
	n = 5
	goto g
aI:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(aR|aQ<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ak)>>18))<<32
	n = 6
	goto g
aJ:
	b5 = 7
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(b4&-266354561|aR<<(uint(b5)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ak)>>11))<<32
	n = b5
	goto g
aK:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(b7&-266354561|b8<<7) | base.I64_extend_i32_u(int32(uint32(ak)>>4))<<32
	n = 8
	goto g
ah:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aS) & 255
	q = 1
	goto e
ai:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cb<<7&16256 | aT)
	q = 2
	goto e
aj:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(Q | aT<<7&16256)
	q = 3
	goto e
ak:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(al | Q<<7)
	q = 4
	goto e
al:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aU|al<<7) | base.I64_extend_i32_u(int32(uint32(Q)>>18))<<32
	q = 5
	goto e
am:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(aV|aU<<7&266354560) | base.I64_extend_i32_u(int32(uint32(am)>>18))<<32
	q = 6
	goto e
an:
	ck = 7
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cj&-266354561|aV<<(uint(ck)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(am)>>11))<<32
	q = ck
	goto e
ao:
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_extend_i32_u(cm&-266354561|cn<<7) | base.I64_extend_i32_u(int32(uint32(am)>>4))<<32
	q = 8
	goto e
C:
	dk = 0
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if dl == dk {
		goto b
	}
	ay = dl
	dm = dk
	dn = R
	goto u
a:
	return
s:
	eK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if eK <= K {
		W = S
		aw = K
		ax = R
		goto n
	}
	h = K + aW
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	a7 = c0 & 255
	if 0 <= c0 {
		goto aL
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	c2 = c1 & 255
	if 0 <= c1 {
		goto aM
	}
	c3 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	if 0 <= c3 {
		goto aN
	}
	w = c + 24
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 0 <= a8 {
		goto aO
	}
	c4 = 255
	c5 = a8 & c4
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	a9 = c6 & c4
	if 0 <= c6 {
		goto aP
	}
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	V = (c7&127 | c5<<14) & 2080895
	if 0 <= c7 {
		goto aQ
	}
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	at = (a9<<14 | c8&127) & 2080895
	if 0 <= c8 {
		goto aR
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	ba = c9 | V<<14
	da = base.I32_extend8_s(c9)
	if 0 <= da {
		goto aS
	}
	db = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	bb = db&255 | at<<14
	au = at | V<<7
	if 0 <= db {
		goto aT
	}
	dc = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	dd = dc&255 | ba<<14
	if 0 <= dc {
		goto aU
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	dg = df&255 | bb<<14
	dh = dd & 2080895
	if 0 <= df {
		goto aV
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	di = 15
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dg<<8&532709120|(eL|dh<<(uint(di)%32))) | base.I64_extend_i32_u(int32(uint32(da)>>3)&di|au<<4)<<32
	x = 9
h:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	L = eM & 2147483647
	av = x
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = L
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_u(L)
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = av + K
	W = L
	aw = K
	ax = 1
	goto n
D:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(aX) & 255
	t = 1
	goto c
E:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(ct<<7&16256 | aY)
	t = 2
	goto c
F:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(T | aY<<7&16256)
	t = 3
	goto c
G:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(an | T<<7)
	t = 4
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(aZ|an<<7) | base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
	t = 5
	goto c
I:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(a0|aZ<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ao)>>18))<<32
	t = 6
	goto c
J:
	cC = 7
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(cB&-266354561|a0<<(uint(cC)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ao)>>11))<<32
	t = cC
	goto c
K:
	*(*int64)(unsafe.Add(a, uint32(r))) = base.I64_extend_i32_u(cE&-266354561|cF<<7) | base.I64_extend_i32_u(int32(uint32(ao)>>4))<<32
	t = 8
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = a2
	as = 1
	goto o
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = a2<<7&16256 | cJ
	as = 2
	goto o
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = cJ<<7&16256 | a2<<14&2080768 | cK
	as = 3
	goto o
O:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(a3) & 255
	v = 1
	goto d
P:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(cM<<7&16256 | a4)
	v = 2
	goto d
Q:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(U | a4<<7&16256)
	v = 3
	goto d
R:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(aq | U<<7)
	v = 4
	goto d
S:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(a5|aq<<7) | base.I64_extend_i32_u(int32(uint32(U)>>18))<<32
	v = 5
	goto d
T:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(a6|a5<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ar)>>18))<<32
	v = 6
	goto d
U:
	cV = 7
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(cU&-266354561|a6<<(uint(cV)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ar)>>11))<<32
	v = cV
	goto d
V:
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(cX&-266354561|cY<<7) | base.I64_extend_i32_u(int32(uint32(ar)>>4))<<32
	v = 8
	goto d
aL:
	L = a7
	av = 1
	goto q
aM:
	L = a7<<7&16256 | c2
	av = 2
	goto q
aN:
	L = c2<<7&16256 | a7<<14&2080768 | c3
	av = 3
	goto q
aO:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(a8) & 255
	x = 1
	goto h
aP:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(c5<<7&16256 | a9)
	x = 2
	goto h
aQ:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(V | a9<<7&16256)
	x = 3
	goto h
aR:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(at | V<<7)
	x = 4
	goto h
aS:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(ba|at<<7) | base.I64_extend_i32_u(int32(uint32(V)>>18))<<32
	x = 5
	goto h
aT:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(bb|ba<<7&266354560) | base.I64_extend_i32_u(int32(uint32(au)>>18))<<32
	x = 6
	goto h
aU:
	de = 7
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dd&-266354561|bb<<(uint(de)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(au)>>11))<<32
	x = de
	goto h
aV:
	*(*int64)(unsafe.Add(a, uint32(w))) = base.I64_extend_i32_u(dg&-266354561|dh<<7) | base.I64_extend_i32_u(int32(uint32(au)>>4))<<32
	x = 8
	goto h
ac:
	fR = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	d5 = ay
	ae = fR
	goto t
ad:
	eT = *(*int32)(unsafe.Add(a, _consts[47]))
	if eT != 0 {
		goto aW
	}
aX:
	e1 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[e1].(func(*base.Module, int32))(m, ay)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	goto b
aW:
	eU = *(*int32)(unsafe.Add(a, _consts[49]))
	eV = m.T0[eU].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = 25702016
	eY = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = eY - eV
	eZ = 25702052
	e0 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = e0 - 1
	goto aX
ae:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+68))
	if e7 == 1 {
		goto aY
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aA = fc + y
	dt = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	be = dt & 255
	if 0 <= dt {
		goto aZ
	}
	du = int32(*(*int8)(unsafe.Add(a, uint32(aA)+1)))
	dv = du & 255
	if 0 <= du {
		goto a0
	}
	dw = int32(*(*int8)(unsafe.Add(a, uint32(aA)+2)))
	if 0 <= dw {
		goto a1
	}
	fd = Fn21085(m, aA, az+8)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(az)+8))
	bf = fd
	bg = fe & 2147483647
v:
	bh = bg
	dx = bf + y
a2:
	dy = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = int32(uint32(bh) >> (uint(dy) % 32))
	ff = bh & dy
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(ff)
	X = dx
l:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = base.I64_extend_i32_s(X)
	goto af
aY:
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(e8)
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	do = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	dp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if do < dq {
		goto a3
	}
	bc = dq
a4:
	if bc <= y {
		goto a5
	}
	dr = *(*int32)(unsafe.Add(a, uint32(dp)))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(dr+y))))
	if e9 != 0 {
		goto a6
	}
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+100)) = uint8(ds)
	bd = y + ds
	if bc <= bd {
		goto w
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bd+dr))))
	if fa != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 1
	X = y + 2
	goto l
a3:
	bc = do
	goto a4
a5:
	X = y
	goto l
a6:
	X = y
	goto l
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 0
	X = bd
	goto l
aZ:
	bh = be
	dx = y + 1
	goto a2
a0:
	bf = 2
	bg = be<<7&16256 | dv
	goto v
a1:
	bf = 3
	bg = dv<<7&16256 | be<<14&2080768 | dw
	goto v
a7:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y == 0 {
		goto a8
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(bi)))
	if fs == 1 {
		goto a9
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	Z = G + (Y ^ -1)
	F = fw + Z<<1
	if F <= 127 {
		goto ba
	}
	if 16384 <= uint32(F) {
		goto bb
	}
	if Z != 0 {
		goto bc
	}
bd:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dE = b + fz
	fA = F & 127
	*(*uint8)(unsafe.Add(a, uint32(dE)+1)) = uint8(fA)
	fB = int32(uint32(F)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(fB)
	dF = 2
be:
	aa = G + dF - 1
m:
	dG = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
a8:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = dH
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dI = 40
	dJ = b + dI
	j = E + dJ
	*(*int32)(unsafe.Add(a, uint32(bk))) = j
	fC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dK = fC - E
	dL = dK - dI
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = dL
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = dK - 39
	if E == dH {
		goto x
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if uint32(E) <= uint32(bl) {
		goto bf
	}
	if bl != 0 {
		goto bg
	}
	dM = 64
bh:
	ad = base.I64_extend_i32_s(dM)
bi:
	if uint64(ad) < uint64(base.I64_extend_i32_u(E)) {
		ad = ad << 1
		goto bi
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	fF = Fn19861(m)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if fF != 0 {
		goto y
	}
	bm = Fn19865(m, fE, ad)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if bm == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = bm
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(ad)
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	dN = bm
	dO = fI
bj:
	if E != 0 {
		goto bk
	}
bl:
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = fJ + E
x:
	z = l1 + 88
	bn = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if 0 <= bn {
		goto bm
	}
	dP = 255
	dQ = bn & dP
	dR = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bo = dR & dP
	if 0 <= dR {
		goto bn
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	ab = (dS&127 | dQ<<14) & 2080895
	if 0 <= dS {
		goto bo
	}
	dT = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	aB = (bo<<14 | dT&127) & 2080895
	if 0 <= dT {
		goto bp
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	bp = dU | ab<<14
	dV = base.I32_extend8_s(dU)
	if 0 <= dV {
		goto bq
	}
	dW = int32(*(*int8)(unsafe.Add(a, uint32(j)+5)))
	bq = dW&255 | aB<<14
	aC = aB | ab<<7
	if 0 <= dW {
		goto br
	}
	dX = int32(*(*int8)(unsafe.Add(a, uint32(j)+6)))
	dY = dX&255 | bp<<14
	if 0 <= dX {
		goto bs
	}
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(j)+7)))
	d1 = d0&255 | bq<<14
	d2 = dY & 2080895
	if 0 <= d0 {
		goto bt
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	d3 = 15
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(d1<<8&532709120|(fK|d2<<(uint(d3)%32))) | base.I64_extend_i32_u(int32(uint32(dV)>>3)&d3|aC<<4)<<32
	A = 9
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	er = base.I64_extend_i32_u(A)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = er
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d4 == 0 {
		goto b
	}
	d5 = d4
	ae = er
	goto t
Y:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	b = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+16)) = b
	if b != 0 {
		goto a7
	}
	goto Z
aa:
	fj = *(*int32)(unsafe.Add(a, _consts[49]))
	fk = m.T0[fj].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = 25702016
	fn = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = fn - fk
	fo = 25702052
	fp = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = fp - 1
	goto ab
a9:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ft == 0 {
		aa = G
		goto m
	}
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(G+b))) = uint8(dz)
	dA = G + 1
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if fu != dz {
		fv = 0
		*(*uint8)(unsafe.Add(a, uint32(dA+b))) = uint8(fv)
		aa = G + 2
		goto m
	}
	aa = dA
	goto m
ba:
	*(*uint8)(unsafe.Add(a, uint32(Y+b))) = uint8(F)
	aa = G
	goto m
bb:
	if uint32(F) < 268435456 {
		goto bu
	}
	dB = 5
bv:
	if uint32(F) < 2097152 {
		goto bw
	}
	bj = dB
bx:
	if Z != 0 {
		goto by
	}
bz:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fy = Fn20280(m, b+fx, base.I64_extend_i32_u(F))
	a = m.M
	dF = bj
	goto be
bu:
	dB = 4
	goto bv
bw:
	bj = 3
	goto bx
by:
	dC = Y + b
	base.MemoryCopy(m, dC+bj, dC+1, Z)
	goto bz
bc:
	dD = Y + b
	base.MemoryCopy(m, dD+2, dD+1, Z)
	goto bd
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto x
bf:
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	dN = fD
	dO = 0
	goto bj
bg:
	dM = bl
	goto bh
bk:
	base.MemoryCopy(m, dN+dO, dJ, E)
	goto bl
bm:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(bn) & 255
	A = 1
	goto i
bn:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(dQ<<7&16256 | bo)
	A = 2
	goto i
bo:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(ab | bo<<7&16256)
	A = 3
	goto i
bp:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(aB | ab<<7)
	A = 4
	goto i
bq:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(bp|aB<<7) | base.I64_extend_i32_u(int32(uint32(ab)>>18))<<32
	A = 5
	goto i
br:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(bq|bp<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aC)>>18))<<32
	A = 6
	goto i
bs:
	dZ = 7
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(dY&-266354561|bq<<(uint(dZ)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aC)>>11))<<32
	A = dZ
	goto i
bt:
	*(*int64)(unsafe.Add(a, uint32(z))) = base.I64_extend_i32_u(d1&-266354561|d2<<7) | base.I64_extend_i32_u(int32(uint32(aC)>>4))<<32
	A = 8
	goto i
W:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ae
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	br = d7 & 255
	if 0 <= d7 {
		aF = br
		aG = es
		goto r
	}
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	d9 = d8 & 255
	if 0 <= d8 {
		goto bA
	}
	ea = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if 0 <= ea {
		goto bB
	}
	B = c + 24
	bs = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= bs {
		goto bC
	}
	eb = 255
	ec = bs & eb
	ed = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	bt = ed & eb
	if 0 <= ed {
		goto bD
	}
	ee = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	ac = (ee&127 | ec<<14) & 2080895
	if 0 <= ee {
		goto bE
	}
	ef = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	aD = (bt<<14 | ef&127) & 2080895
	if 0 <= ef {
		goto bF
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bu = eg | ac<<14
	eh = base.I32_extend8_s(eg)
	if 0 <= eh {
		goto bG
	}
	ei = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	bv = ei&255 | aD<<14
	aE = aD | ac<<7
	if 0 <= ei {
		goto bH
	}
	ej = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	ek = ej&255 | bu<<14
	if 0 <= ej {
		goto bI
	}
	em = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	en = em&255 | bv<<14
	eo = ek & 2080895
	if 0 <= em {
		goto bJ
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ep = 15
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(en<<8&532709120|(fM|eo<<(uint(ep)%32))) | base.I64_extend_i32_u(int32(uint32(eh)>>3)&ep|aE<<4)<<32
	C = 9
j:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aF = fN & 2147483647
	aG = base.I64_extend_i32_u(C)
r:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ae + aG
	bw = aF
	goto X
bA:
	aF = br<<7&16256 | d9
	aG = 2
	goto r
bB:
	aF = d9<<7&16256 | br<<14&2080768 | ea
	aG = 3
	goto r
bC:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(bs) & 255
	C = 1
	goto j
bD:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(ec<<7&16256 | bt)
	C = 2
	goto j
bE:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(ac | bt<<7&16256)
	C = 3
	goto j
bF:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(aD | ac<<7)
	C = 4
	goto j
bG:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(bu|aD<<7) | base.I64_extend_i32_u(int32(uint32(ac)>>18))<<32
	C = 5
	goto j
bH:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(bv|bu<<7&266354560) | base.I64_extend_i32_u(int32(uint32(aE)>>18))<<32
	C = 6
	goto j
bI:
	el = 7
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(ek&-266354561|bv<<(uint(el)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(aE)>>11))<<32
	C = el
	goto j
bJ:
	*(*int64)(unsafe.Add(a, uint32(B))) = base.I64_extend_i32_u(en&-266354561|eo<<7) | base.I64_extend_i32_u(int32(uint32(aE)>>4))<<32
	C = 8
	goto j
}
func Fn21106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var f, aK, cn, aL, co, aM, aN, s, cp, cq, b, cr, aO, aP, aa, e int32
	var cs, ct, cu, aQ, ab, v, aR, cv, cw, aS, c, J, K, aT, w, q int32
	var cx, cy, aU, aV, cz, cA, cB, x, n, aW, ac, aX, cC, cD, aY, cE int32
	var aZ, cF, cG, a0, y, a1, a2, ad, cH, a3, cI, cJ, cK, cL, cM, a4 int32
	var cN, cO, cP, L, cQ, cR, cS, cT, cU, ae, cV, cW, cX, af, cY, cZ int32
	var a5, c0, c1, a6, a7, ag, ah, a8, N, z, c2, a9, c3, ba, c4, bb int32
	var c5, ai, bc, bd, be, bf, bg, aj, bh, ak, c6, bi, bj, bk, al, O int32
	var c7, c8, bl, d, c9, am, an, ao, bm, bn, bo, ap, bp, aq, bq, da int32
	var br, db, dc, bs, P, A, dd, Q, bt, ar, B, o, r, de, df, bu int32
	var bv, dg, dh, di, C, p, bw, as, bx, dj, dk, by, dl, bz, dm, dn int32
	var bA, t, do, bB, bC, bD, bE, dp, bF, at, bG, au, dq, dr, bH, D int32
	var R, g, E, h, bI, av, ds, bJ, dt, du, dv, aw, dw, dx, bK, bL int32
	var dy, i, j, ax, bM, bN, bO, ay, bP, F, bQ, S, bR, az, bS, bT int32
	var aA, T, bU, bV, bW, bX, bY, bZ, dz, b0, k, dA, dB, dC, dD, U int32
	var dE, l, dF, dG, dH, b1, b2, b3, aB, b4, dI, b5, aC, dJ, dK, dL int32
	var V, b6, aD, b7, b8, b9, dM, dN, aE, aF, aG, ca, cb, dO, G, dP int32
	var aH, dQ, dR, H, cc, W, X, Y, cd, ce, Z, aI, dS, cf, dT, dU int32
	var cg, ch, ci, dV, dW, dX int32
	var u, aJ, cj, ck, cl, cm, I int64
	_, _, _ = cD, cW, dk
	f = l0 + 44
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aK != 0 {
		s = 0
		goto m
	}
	if l6 < 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1+l6*12)+36))
	if aM < l7 {
		goto y
	}
	aN = l7
z:
	s = aN
m:
	u = 2
A:
	if u < base.I64_extend_i32_s(s) {
		u = u << 1
		goto A
	}
	if aK != 0 {
		goto n
	}
	aJ = u*104 + u<<2 + 80
	cp = Fn19861(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp == 0 {
		goto B
	}
C:
	if aJ <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
n:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	return
x:
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aL = 0
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = cn + base.B2i32(l2&64 == aL)&base.B2i32(co != aL)
	goto m
y:
	aN = aM
	goto z
D:
	aO = base.I32_wrap_i64(aJ)
	if aO != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 14169
	*(*int32)(unsafe.Add(a, uint32(l8))) = b
	aP = base.I32_wrap_i64(u)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = int32(uint32(l2)>>(uint(aa)%32)) & aa
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	e = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e + aP*104
	cs = int32(uint32(l2)>>4) & aa
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cs)
	if l2&32 == 0 {
		goto G
	}
H:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if cu != 0 {
		goto o
	}
	if l6 < 0 {
		goto I
	}
	if s <= 0 {
		goto h
	}
	bF = 56
	at = s*bF - bF
	bG = s
	au = e
J:
	dq = *(*int32)(unsafe.Add(a, uint32(l1+l6*12)+40))
	Fn21117(m, l0, dq+at, au)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bH = bG - 1
	if bH != 0 {
		at = at - 56
		bG = bH
		au = au + 104
		goto J
	}
h:
	dV = *(*int32)(unsafe.Add(a, uint32(f)))
	if dV != 0 {
		goto o
	}
	Fn21114(m, l0, b)
	a = m.M
	dW = m.ExcPending
	if dW == 0 {
		return
	}
a:
	return
B:
	b = Fn19863(m, aJ)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if b != 0 {
		goto D
	}
	goto C
E:
	base.MemoryFill(m, b, int32(0), aO)
	goto F
G:
	Fn21105(m, f, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto H
o:
	Fn21060(m, b)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	return
c:
	if aQ <= 0 {
		goto h
	}
	cc = l1 + 32
	W = cc
	X = H
K:
	Y = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if 0 < Y {
		goto L
	}
	ch = X
M:
	ci = W + 12
	if uint32(ci) < uint32(cc+aQ*12) {
		W = ci
		X = ch
		goto K
	}
	goto h
d:
	if g == 0 {
		goto p
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bI
	if h == bI {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(h) <= uint32(av) {
		goto N
	}
	if av != 0 {
		goto O
	}
	bJ = 64
P:
	I = base.I64_extend_i32_s(bJ)
Q:
	if uint64(I) < uint64(base.I64_extend_i32_u(h)) {
		I = I << 1
		goto Q
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	du = Fn19861(m)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du != 0 {
		goto r
	}
	aw = Fn19865(m, dt, I)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if aw == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*uint32)(unsafe.Add(a, uint32(b)+160)) = uint32(I)
	dx = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bK = aw
	bL = dx
R:
	if h != 0 {
		goto S
	}
T:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dy + h
q:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	j = b + 168
	ax = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if 0 <= ax {
		goto U
	}
	bM = 255
	bN = ax & bM
	bO = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	ay = bO & bM
	if 0 <= bO {
		goto V
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	F = (bP&127 | bN<<14) & 2080895
	if 0 <= bP {
		goto W
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	S = (ay<<14 | bQ&127) & 2080895
	if 0 <= bQ {
		goto X
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	az = bR | F<<14
	bS = base.I32_extend8_s(bR)
	if 0 <= bS {
		goto Y
	}
	bT = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	aA = bT&255 | S<<14
	T = S | F<<7
	if 0 <= bT {
		goto Z
	}
	bU = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	bV = bU&255 | az<<14
	if 0 <= bU {
		goto aa
	}
	bX = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	bY = bX&255 | aA<<14
	bZ = bV & 2080895
	if 0 <= bX {
		goto ab
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	b0 = 15
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(bY<<8&532709120|(dz|bZ<<(uint(b0)%32))) | base.I64_extend_i32_u(int32(uint32(bS)>>3)&b0|T<<4)<<32
	k = 9
b:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = base.I64_extend_i32_u(k)
	dA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dA
	if l2&2 != 0 {
		goto ac
	}
	dD = m.G0
	U = dD - 16
	m.G0 = U
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if dE == 0 {
		goto ad
	}
ae:
	m.G0 = U + 16
p:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if dP&2 != 0 {
		goto af
	}
	aH = 1
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+68))
	if dR == aH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 14172
	H = aH
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + K
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	R = ad
	g = D
	E = a3
	h = K
	goto d
I:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ab = 0
	if l2&64 != 0 {
		H = ab
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		H = ab
		goto c
	}
	if l4 != 0 {
		goto ah
	}
	aR = 1
ai:
	if aR != 0 {
		goto aj
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if l5 <= 0 {
		goto ak
	}
	a6 = l5 & 3
	a7 = 13
	if 4 <= uint32(l5) {
		goto al
	}
	bf = l5
	bg = a7
am:
	aj = bf + l4 - 1
	bh = a6
	ak = bg
an:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bi = c6 ^ ak<<3 ^ ak
	bj = 1
	bk = bh - bj
	if bk != 0 {
		aj = aj - bj
		bh = bk
		ak = bi
		goto an
	}
	al = bi
s:
	O = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	c8 = base.I32_rem_u_s(al, c1)
	bl = *(*int32)(unsafe.Add(a, uint32(c7+c8<<2)))
	if bl == O {
		Q = O
		goto j
	}
	d = bl
ao:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c9 == l5 {
		goto ap
	}
aq:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq != 0 {
		d = bq
		goto ao
	}
	Q = O
j:
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	bD = 0
	bE = O
ar:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dp | 1
	R = l4
	g = bD
	E = bE
	h = l5
	goto d
ah:
	aR = l2 & 8
	goto ai
aj:
	cv = Fn21115(m, v, l4, l5)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cv
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if c == 0 {
		goto as
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w == aT {
		goto at
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cx == 1 {
		goto au
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	x = q + (w ^ -1)
	n = cB + x<<1
	if n <= 127 {
		goto av
	}
	if 16384 <= uint32(n) {
		goto aw
	}
	if x != 0 {
		goto ax
	}
ay:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = c + cE
	cF = n & 127
	*(*uint8)(unsafe.Add(a, uint32(aZ)+1)) = uint8(cF)
	cG = int32(uint32(n)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(cG)
	a0 = 2
az:
	y = q + a0 - 1
e:
	a1 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
at:
	a2 = 40
	ad = c + a2
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = cH - K - a2
	cI = *(*int32)(unsafe.Add(a, uint32(f)))
	if cI == 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	R = ad
	g = aT
	E = a3
	h = K
	goto d
as:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	R = J
	g = J
	E = J
	h = ab
	goto d
au:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if cy == 0 {
		y = q
		goto e
	}
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(q+c))) = uint8(aU)
	aV = q + 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if cz != aU {
		cA = 0
		*(*uint8)(unsafe.Add(a, uint32(aV+c))) = uint8(cA)
		y = q + 2
		goto e
	}
	y = aV
	goto e
av:
	*(*uint8)(unsafe.Add(a, uint32(w+c))) = uint8(n)
	y = q
	goto e
aw:
	if uint32(n) < 268435456 {
		goto aC
	}
	aW = 5
aD:
	if uint32(n) < 2097152 {
		goto aE
	}
	ac = aW
aF:
	if x != 0 {
		goto aG
	}
aH:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cD = Fn20280(m, c+cC, base.I64_extend_i32_u(n))
	a = m.M
	a0 = ac
	goto az
aC:
	aW = 4
	goto aD
aE:
	ac = 3
	goto aF
aG:
	aX = w + c
	base.MemoryCopy(m, aX+ac, aX+1, x)
	goto aH
ax:
	aY = w + c
	base.MemoryCopy(m, aY+2, aY+1, x)
	goto ay
aA:
	cJ = Fn19861(m)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, _consts[47]))
	if cL != 0 {
		goto aI
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[52]))
	a5 = m.T0[cZ].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if a5 != 0 {
		D = a5
		goto i
	}
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto aB
aI:
	cM = *(*int32)(unsafe.Add(a, _consts[53]))
	a4 = m.T0[cM].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(cO) <= 11 {
		goto aJ
	}
aK:
	cj = *(*int64)(unsafe.Add(a, _consts[55]))
	if cj <= 0 {
		goto l
	}
	ck = base.I64_extend_i32_s(a4)
	cl = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if cj-ck <= cl {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 0
l:
	cP = *(*int32)(unsafe.Add(a, _consts[52]))
	L = m.T0[cP].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if L == 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, _consts[49]))
	cS = m.T0[cR].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, _consts[50]))
	ae = cS + cU
	*(*int32)(unsafe.Add(a, _consts[50])) = ae
	cV = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(cV) < uint32(ae) {
		goto aM
	}
aN:
	cW = 25702052
	cX = *(*int32)(unsafe.Add(a, _consts[51]))
	af = cX + 1
	*(*int32)(unsafe.Add(a, _consts[51])) = af
	cY = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(af) <= uint32(cY) {
		D = L
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = af
	D = L
	goto i
aJ:
	*(*int32)(unsafe.Add(a, _consts[54])) = 12
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[56])) = 1
	cm = *(*int64)(unsafe.Add(a, _consts[59]))
	if cm == 0 {
		goto l
	}
	if cl < cm-ck {
		goto l
	}
	goto k
aM:
	*(*int32)(unsafe.Add(a, _consts[57])) = ae
	goto aN
ak:
	al = 13
	goto s
al:
	ag = l5
	ah = a7
	a8 = l5 & 2147483644
aO:
	N = ag + (l4 - 4)
	z = 3
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(N+z))))
	a9 = c2 ^ ah<<(uint(z)%32) ^ ah
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	ba = a9<<(uint(z)%32) ^ c3 ^ a9
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	bb = ba<<(uint(z)%32) ^ c4 ^ ba
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ai = bb<<(uint(z)%32) ^ c5 ^ bb
	bc = 4
	bd = ag - bc
	be = a8 - bc
	if be != 0 {
		ag = bd
		ah = ai
		a8 = be
		goto aO
	}
	if a6 == 0 {
		al = ai
		goto s
	}
	bf = bd
	bg = ai
	goto am
aP:
	bt = A + 12
	if P != 0 {
		goto aQ
	}
aR:
	ar = A - l5 - 28
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == 0 {
		goto aS
	}
	if ar != 0 {
		goto aT
	}
	o = d
aU:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	de = *(*int32)(unsafe.Add(a, uint32(v)))
	if de == 1 {
		goto aV
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	C = r + (B ^ -1)
	p = di + C<<1
	if p <= 127 {
		goto aW
	}
	if 16384 <= uint32(p) {
		goto aX
	}
	if C != 0 {
		goto aY
	}
aZ:
	dl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bz = o + dl
	dm = p & 127
	*(*uint8)(unsafe.Add(a, uint32(bz)+1)) = uint8(dm)
	dn = int32(uint32(p)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(dn)
	bA = 2
a0:
	t = r + bA - 1
f:
	do = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ar == 0 {
		goto a1
	}
a2:
	bC = t - do
a3:
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	bD = A
	bE = bC + P
	goto ar
a4:
	da = *(*int32)(unsafe.Add(a, uint32(d)+16))
	br = 7
	db = Fn19861(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if db != 0 {
		Q = br
		goto j
	}
	bs = l5 + 40
	P = da - bs
	A = Fn19863(m, base.I64_extend_i32_s(P+22))
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if A != 0 {
		goto aP
	}
	Q = br
	goto j
ap:
	am = 0
	if l5 == am {
		aq = am
		goto t
	}
	an = d + 40
	ao = l4
	bm = l5
a5:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bn == bo {
		goto a6
	}
	aq = bn - bo
t:
	if aq == 0 {
		goto a4
	}
	goto aq
a6:
	ap = 1
	bp = bm - ap
	if bp != 0 {
		an = an + ap
		ao = ao + ap
		bm = bp
		goto a5
	}
	aq = am
	goto t
aQ:
	base.MemoryCopy(m, bt, d+bs, P)
	goto aR
aS:
	bC = 0
	goto a3
aT:
	o = ar
	goto aU
aV:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if df == 0 {
		t = r
		goto f
	}
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(r+o))) = uint8(bu)
	bv = r + 1
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if dg != bu {
		dh = 0
		*(*uint8)(unsafe.Add(a, uint32(bv+o))) = uint8(dh)
		t = r + 2
		goto f
	}
	t = bv
	goto f
aW:
	*(*uint8)(unsafe.Add(a, uint32(B+o))) = uint8(p)
	t = r
	goto f
aX:
	if uint32(p) < 268435456 {
		goto a7
	}
	bw = 5
a8:
	if uint32(p) < 2097152 {
		goto a9
	}
	as = bw
ba:
	if C != 0 {
		goto bb
	}
bc:
	dj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dk = Fn20280(m, o+dj, base.I64_extend_i32_u(p))
	a = m.M
	bA = as
	goto a0
a7:
	bw = 4
	goto a8
a9:
	as = 3
	goto ba
bb:
	bx = B + o
	base.MemoryCopy(m, bx+as, bx+1, C)
	goto bc
aY:
	by = B + o
	base.MemoryCopy(m, by+2, by+1, C)
	goto aZ
a1:
	bB = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+24)) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	goto a2
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = 7
	goto q
N:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bK = ds
	bL = 0
	goto R
O:
	bJ = av
	goto P
S:
	base.MemoryCopy(m, bK+bL, R, h)
	goto T
U:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(ax) & 255
	k = 1
	goto b
V:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(bN<<7&16256 | ay)
	k = 2
	goto b
W:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(F | ay<<7&16256)
	k = 3
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(S | F<<7)
	k = 4
	goto b
Y:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(az|S<<7) | base.I64_extend_i32_u(int32(uint32(F)>>18))<<32
	k = 5
	goto b
Z:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(aA|az<<7&266354560) | base.I64_extend_i32_u(int32(uint32(T)>>18))<<32
	k = 6
	goto b
aa:
	bW = 7
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(bV&-266354561|aA<<(uint(bW)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(T)>>11))<<32
	k = bW
	goto b
ab:
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(bY&-266354561|bZ<<7) | base.I64_extend_i32_u(int32(uint32(T)>>4))<<32
	k = 8
	goto b
ac:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dB | 2
	Fn21094(m, l0, e)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto p
ad:
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dF = *(*int32)(unsafe.Add(a, uint32(l0)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+68))
	if dG == 1 {
		goto bd
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	V = dL + l
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aD = b6 & 255
	if 0 <= b6 {
		goto be
	}
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(V)+1)))
	b8 = b7 & 255
	if 0 <= b7 {
		goto bf
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(V)+2)))
	if 0 <= b9 {
		goto bg
	}
	dM = Fn21085(m, V, U+8)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aE = dM
	aF = dN & 2147483647
u:
	aG = aF
	ca = aE + l
bh:
	cb = 1
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = int32(uint32(aG) >> (uint(cb) % 32))
	dO = aG & cb
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(dO)
	G = ca
g:
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = base.I64_extend_i32_s(G)
	goto ae
bd:
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 1
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if b1 < b3 {
		goto bi
	}
	aB = b3
bj:
	if aB <= l {
		goto bk
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b4+l))))
	if dI != 0 {
		goto bl
	}
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+100)) = uint8(b5)
	aC = l + b5
	if aB <= aC {
		goto v
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aC+b4))))
	if dJ != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 1
	G = l + 2
	goto g
bi:
	aB = b1
	goto bj
bk:
	G = l
	goto g
bl:
	G = l
	goto g
v:
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 0
	G = aC
	goto g
be:
	aG = aD
	ca = l + 1
	goto bh
bf:
	aE = 2
	aF = aD<<7&16256 | b8
	goto u
bg:
	aE = 3
	aF = b8<<7&16256 | aD<<14&2080768 | b9
	goto u
af:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 14170
	H = 1
	goto c
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 14171
	H = aH
	goto c
L:
	cd = 56
	ce = Y
	Z = b + 80 + X*104
	aI = Y*cd - cd
bm:
	dS = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cf = dS + aI
	if l4 == 0 {
		goto bn
	}
	Fn21099(m, l0, l4, l5, l2, cf, Z)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
w:
	cg = ce - 1
	if cg != 0 {
		ce = cg
		Z = Z + 104
		aI = aI - 56
		goto bm
	}
	ch = Y + X
	goto M
bn:
	Fn21117(m, l0, cf, Z)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn21729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, an, c, r, ao, ap, b, aq, K, ar, as, at, L, au, av, aw int32
	var ax, h, ay, az, aA, aB, s, aC, aD, aE, A, N, O, l, o, B int32
	var aF, P, Q, R, S, aG, aH, aI, aJ, T, C, t, aK, aL, aM, aN int32
	var aO, aP, U, aQ, aR, aS, u, aT, aU, aV, aW, aX, aY, aZ, a0, V int32
	var a1, W, X, a2, a3, Y, Z, a4, aa, a5, a6, g, a7, v, a8, w int32
	var a9, ba, ab, bb, bc, bd, be, bf, bg, bh, i, bi, bj, bk, bl, bm int32
	var bn, bo, bp, bq, ac, br, bs, n, bt, ad, bu, bv, bw, bx, by, bz int32
	var bA, bB, e, bC, bD, bE, D, E, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, ae, bQ, bR, bS, bT, bU, bV, x, bW, bX, j, af, bY int32
	var bZ, b0, b1, b2, b3, d, b4, b5, ag, ah, F, y, ai, b6, aj, b7 int32
	var G, ak, b8, b9, ca, al, p, f, cb, am, cc, cd, ce, cf, cg, ch int32
	var k int32
	var ci, cj, ck, cl, z, H, I, J, cm, cn, co, cp int64
	_ = aI
	q = 0
	an = m.G0
	c = an - 160
	m.G0 = c
	r = Fn21473(m, l0, 8394622)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn21941(m, ap, 8673079)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if r == 0 {
		k = q
		goto d
	}
	if b == 0 {
		k = q
		goto d
	}
	switch l1 {
	case 0, 9, 10, 12, 13, 17, 18, 19, 23, 25, 30, 36, 63, 78:
		goto x
	default:
	}
y:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	as = ar&235 | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if at&8 == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if L != 0 {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, _consts[60]))
	if aw <= 0 {
		goto j
	}
A:
	Fn21459(m, l0, 8865661, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto e
	}
	switch int32(1) {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
e:
	s = l1
E:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2076)))
	if aC&128 != 0 {
		goto F
	}
G:
	if s == 0 {
		goto H
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	bj = bi & 251
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(bj)
	if i == 0 {
		goto f
	}
	switch int32(1) {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
f:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bp = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[bp].(func(*base.Module, int32))(m, bo)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(br+4)+192))
	if base.B2i32(bs != ac) == 0 {
		d = s
		goto b
	}
	n = s
k:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bt&8 == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ad != 0 {
		goto L
	}
	bw = *(*int32)(unsafe.Add(a, _consts[60]))
	if bw <= 0 {
		goto l
	}
M:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	by = *(*int32)(unsafe.Add(a, uint32(bx<<2)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = by
	Fn21459(m, l0, 8654371, c+96)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
l:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn21295(m, l0, bA, 1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if n != 0 {
		d = n
		goto b
	}
N:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bC != 0 {
		goto c
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if bD&4 == 0 {
		goto c
	}
	if l2 != 0 {
		goto c
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if bE&2 == 0 {
		goto c
	}
	D = l0 + 1056
	Fn22133(m, D)
	a = m.M
	cj = *(*int64)(unsafe.Add(a, uint32(D)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ck
	E = Fn21730(m, l0, c+148, c+156)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if bG != 0 {
		goto t
	}
	if E != 28 {
		goto t
	}
	Fn21447(m, l0, 8948228, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	bJ = bI & 251
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(bJ)
	if e == 0 {
		goto g
	}
	switch int32(1) {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
g:
	d = 28
b:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	b5 = b4 & 253
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(b5)
	if l2 != 0 {
		f = d
		goto m
	}
	if l1 != 0 {
		f = d
		goto m
	}
	if d != 0 {
		f = d
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	if ag == 0 {
		goto R
	}
	ah = b + 16
	F = ag
S:
	y = *(*int32)(unsafe.Add(a, uint32(F)))
	if y == 0 {
		goto p
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	b6 = base.B2i32(ai == 42)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y + b6
	aj = Fn21717(m, l0, b, 8580213, c+32)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if aj != 0 {
		p = aj
		goto q
	}
	G = l0 + 1056
	Fn22133(m, G)
	a = m.M
	co = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = cp
	ak = Fn21730(m, l0, c+148, c+156)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if ak != 0 {
		p = ak
		goto q
	}
	if ai == 42 {
		goto p
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if b9 < 400 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn21447(m, l0, 8575258, c+16)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	p = 21
q:
	if l0 == 0 {
		k = p
		goto d
	}
	f = p
m:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if cb&8 == 0 {
		k = f
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if am != 0 {
		goto T
	}
	ce = *(*int32)(unsafe.Add(a, _consts[60]))
	if ce <= 0 {
		k = f
		goto d
	}
U:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	cg = *(*int32)(unsafe.Add(a, uint32(cf<<2)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	Fn21459(m, l0, 8950010, c)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	k = f
d:
	m.G0 = c + 160
	return k
a:
	return 0
x:
	K = 0
	if l2 == K {
		s = K
		goto E
	}
	goto y
z:
	au = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if au <= 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, _consts[60]))
	if 0 < av {
		goto A
	}
	goto j
D:
	aA = Fn21317(m, h)
	a = m.M
	if aA != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+440))
	*(*int32)(unsafe.Add(a, uint32(h)+440)) = aB | 4
	goto e
C:
	az = *(*int32)(unsafe.Add(a, uint32(h)+440))
	*(*int32)(unsafe.Add(a, uint32(h)+440)) = az | 4
	goto e
B:
	ay = *(*int32)(unsafe.Add(a, uint32(h)+440))
	*(*int32)(unsafe.Add(a, uint32(h)+440)) = ay & -5
	goto e
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+900))
	if aD == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE == 0 {
		goto u
	}
	A = c + 148
	N = 0
	O = 16385
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(N)
	if l0 == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto n
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l)+84)))
	if o == 0 {
		goto V
	}
	B = o << 1
W:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(B+(l+84)))))
	if O == aF {
		goto n
	}
	P = B - 2
	if P != 0 {
		B = P
		goto W
	}
	if 14 < uint32(o) {
		goto n
	}
	Q = o
X:
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(l+Q<<(uint(R)%32))+86)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	S = o + R
	*(*uint16)(unsafe.Add(a, uint32(l)+84)) = uint16(S)
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(S)
n:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+912))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+900))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, aG)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = c + 148
	C = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if C == 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(T)))
	if t == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if aK != 764702 {
		goto o
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(t)+84)))
	if uint32(aL) < uint32(C) {
		goto o
	}
	aM = C - 1
	*(*uint16)(unsafe.Add(a, uint32(t)+84)) = uint16(aM)
o:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aO = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[aO].(func(*base.Module, int32))(m, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aR = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[aR].(func(*base.Module, int32))(m, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
u:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -1
	goto G
V:
	Q = N
	goto X
H:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto v
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1018)))
	if aT == 2 {
		goto Y
	}
Z:
	aV = Fn27955(m, u)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aX = *(*int32)(unsafe.Add(a, _consts[61]))
	m.T0[aX].(func(*base.Module, int32))(m, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if aZ&16 != 0 {
		goto aa
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1018)))
	if a0 != 2 {
		goto ab
	}
	X = q
ac:
	a2 = Fn22113(m, u, X)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Y = a2
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
v:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z == 0 {
		goto r
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if a4&8 == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aa != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = Z
	Fn21450(m, l0, 9273717, c+144)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
r:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(g+4)+192))
	if base.B2i32(a7 != 0) == 0 {
		goto N
	}
	v = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if a8&2 == v {
		n = v
		goto k
	}
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	if ci <= 0 {
		n = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 9056859
	w = Fn21717(m, l0, b, 8580213, c+128)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if w == 0 {
		n = v
		goto k
	}
	if uint32(w) <= 101 {
		goto ag
	}
	ab = 8589576
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = ab
	Fn21447(m, l0, 8575122, c+112)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	bd = bc & 251
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(bd)
	if g == 0 {
		goto h
	}
	switch int32(1) {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	default:
	}
h:
	n = w
	goto k
Y:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aU == 47 {
		goto v
	}
	goto Z
aa:
	Y = q
	goto ad
ab:
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if V != 0 {
		goto al
	}
	W = 0
am:
	X = aV - W
	goto ac
al:
	a1 = Fn27955(m, V)
	a = m.M
	W = a1
	goto am
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if a5 <= 0 {
		goto r
	}
	goto af
ag:
	ba = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[63])))
	ab = ba
	goto ah
ak:
	bg = Fn21317(m, g)
	a = m.M
	if bg != 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = bh | 4
	goto h
aj:
	bf = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = bf | 4
	goto h
ai:
	be = *(*int32)(unsafe.Add(a, uint32(g)+440))
	*(*int32)(unsafe.Add(a, uint32(g)+440)) = be & -5
	goto h
K:
	bm = Fn21317(m, i)
	a = m.M
	if bm != 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)+440))
	*(*int32)(unsafe.Add(a, uint32(i)+440)) = bn | 4
	goto f
J:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+440))
	*(*int32)(unsafe.Add(a, uint32(i)+440)) = bl | 4
	goto f
I:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+440))
	*(*int32)(unsafe.Add(a, uint32(i)+440)) = bk & -5
	goto f
L:
	bu = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bu <= 0 {
		goto l
	}
	bv = *(*int32)(unsafe.Add(a, _consts[60]))
	if 0 < bv {
		goto M
	}
	goto l
c:
	j = 0
	if l2 != 0 {
		d = j
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	if af&65536 != 0 {
		goto an
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	if I == -1 {
		goto s
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	if I == J {
		goto s
	}
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	if cm == J {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = J
	Fn21447(m, l0, 8541198, c+48)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d = 18
	goto b
t:
	if E != 0 {
		d = E
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if bO&2 != 0 {
		goto ao
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if x == 226 {
		goto c
	}
	if x == 250 {
		goto c
	}
	if x == 552 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = x
	Fn21447(m, l0, 8953748, c+80)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d = 18
	goto b
Q:
	bM = Fn21317(m, e)
	a = m.M
	if bM != 0 {
		goto g
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = bN | 4
	goto g
P:
	bL = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = bL | 4
	goto g
O:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = bK & -5
	goto g
ao:
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	if cl <= 0 {
		goto c
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bP&8 == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ae != 0 {
		goto aq
	}
ar:
	Fn21450(m, l0, 8653987, 0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
w:
	if e == 0 {
		goto i
	}
	switch int32(1) {
	case 0:
		goto as
	case 1:
		goto at
	case 2:
		goto au
	default:
	}
i:
	goto c
aq:
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bQ <= 0 {
		goto w
	}
	goto ar
au:
	bU = Fn21317(m, e)
	a = m.M
	if bU != 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = bV | 4
	goto i
at:
	bT = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = bT | 4
	goto i
as:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+440))
	*(*int32)(unsafe.Add(a, uint32(e)+440)) = bS & -5
	goto i
ap:
	Fn21447(m, l0, 8663101, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d = 70
	goto b
an:
	bY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bY != 0 {
		d = j
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+1888))
	if z == -1 {
		d = j
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if bZ&64|af&8192 == 0 {
		goto av
	}
	if z <= H {
		d = j
		goto b
	}
aw:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = H
	Fn21447(m, l0, 9230907, c - -64)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	d = 18
	goto b
av:
	if z != H {
		goto aw
	}
	d = j
	goto b
s:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if b2&2 != 0 {
		d = j
		goto b
	}
	if I <= 0 {
		d = j
		goto b
	}
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	if cn != 0 {
		d = j
		goto b
	}
	Fn21447(m, l0, 8897400, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d = 19
	goto b
R:
	f = 0
	goto m
ax:
	p = 0
	goto q
p:
	al = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if al != 0 {
		F = al
		goto S
	}
	goto ax
T:
	cc = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if cc <= 0 {
		k = f
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, _consts[60]))
	if 0 < cd {
		goto U
	}
	k = f
	goto d
}
func Fn22190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, V, bu, g, z, s, W, X, Y, Z, l, t, A, aa, ab, bv int32
	var ac, ad, bw, ae, bx, n, af, by, B, ag, ah, ai, aj, C, ak, al int32
	var am, an, o, u, D, ao, bz, bA, bB, ap, bC, p, bD, bE, E, aq int32
	var ar, as, at, F, au, av, aw, ax, v, G, h, ay, bF, az, aA, bG int32
	var aB, aC, bH, aD, aE, aF, bI, H, aG, aH, aI, aJ, aK, aL, aM, bJ int32
	var aN, bK, bL, bM, bN, I, bO, bP, f, i, aO, bQ, bR, bS, aP, aQ int32
	var bT, J, bU, bV, aR, aS, w, aT, aU, bW, d, c, aV, bX, bY, bZ int32
	var b0, b1, b2, K, aW, b3, aX, b4, aY, b5, aZ, b6, L, b7, b8, a0 int32
	var b9, ca, cb, a1, N, a2, a3, a4, cc, cd, a5, a6, a7, a8, ce, a9 int32
	var e, O, ba, q, bb, bc, bd, be, bf, r, P, bg, bh, cf, bi, bj int32
	var cg, x, ch, bk, Q, ci, bl, R, bm, bn, bo, cj, bp, ck, bq, j int32
	var k, br, cl, cm, S, T, cn, co, bs, cp, cq, cr, bt, U, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if V == 0 {
		goto k
	}
	if l2 == 0 {
		goto e
	}
	if V != 2 {
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch bL - 8 {
	case 0:
		goto l
	default:
	case 8:
		goto m
	}
d:
	b9 = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(b9)
	ca = 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ca)
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	a1 = cb << 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(a1)
	N = a1 & 252
	if 8 <= uint32(N) {
		goto n
	}
	y = int32(uint32(N*b+4) >> 3)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
e:
	return
g:
	if l2 == 0 {
		goto e
	}
	switch ba - 8 {
	case 0:
		goto o
	default:
	case 8:
		goto p
	}
b:
	cp = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(cp)
	cq = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(cq)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	bt = cr << 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(bt)
	U = bt & 254
	if 8 <= uint32(U) {
		goto q
	}
	y = int32(uint32(U*b+6) >> 3)
	goto f
a:
	O = 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	ba = O
	q = e
	goto g
h:
	a8 = 1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if int32(uint32(ce)>>(uint(a5)%32))&a8 != 0 {
		goto r
	}
	a9 = 0
s:
	*(*uint8)(unsafe.Add(a, uint32(a6-a8))) = uint8(a9)
	e = s
	goto a
i:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	cd = int32(uint32(cc)>>(uint(a2)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(a3-1))) = uint8(cd)
	e = C
	goto a
k:
	if l2 != 0 {
		goto t
	}
	g = 0
u:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if 7 < uint32(z) {
		ba = z
		q = g
		goto g
	}
	switch z - 1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		e = g
		goto a
	case 3:
		goto x
	}
t:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+8)))
	g = bu
	goto u
x:
	F = g & 15 * 17
	if b == 0 {
		e = F
		goto a
	}
	au = b << 2 & 4
	av = 1
	aw = b - av
	ax = l1 + int32(uint32(aw)>>(uint(av)%32))
	if aw != 0 {
		goto y
	}
	aK = ax
	aL = au
	aM = l1 + b
z:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	aN = int32(uint32(bJ) >> (uint(aL) % 32))
	bK = aN&15 | aN<<4
	*(*uint8)(unsafe.Add(a, uint32(aM-1))) = uint8(bK)
	e = F
	goto a
w:
	C = g & 3 * 85
	if b == 0 {
		e = C
		goto a
	}
	ak = 6
	al = b * ak & ak
	am = b - 1
	an = l1 + int32(uint32(am)>>2)
	if am == 0 {
		goto A
	}
	o = al
	u = l1 + b - 2
	D = an
	ao = b & -2
B:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bA = int32(uint32(bz)>>(uint(o)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(u+1))) = uint8(bA)
	bB = base.B2i32(o == 6)
	ap = D - bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if o == 6 {
		goto C
	}
	p = o + 2
D:
	bD = int32(uint32(bC)>>(uint(p)%32)) & 3 * 85
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bD)
	bE = base.B2i32(p == 6)
	if p == 6 {
		goto E
	}
	E = p + 2
F:
	aq = ap - bE
	ar = 2
	as = u - ar
	at = ao - ar
	if at != 0 {
		o = E
		u = as
		D = aq
		ao = at
		goto B
	}
	if b&1 == 0 {
		e = C
		goto a
	}
	a2 = E
	a3 = as + 2
	a4 = aq
	goto i
v:
	if g&1 != 0 {
		goto G
	}
	s = 0
H:
	if b == 0 {
		e = s
		goto a
	}
	W = 0
	X = (W - b) & 7
	Y = b - 1
	Z = l1 + int32(uint32(Y)>>3)
	if Y == W {
		goto I
	}
	l = X
	t = l1 + b - 2
	A = Z
	aa = b & -2
J:
	ab = 1
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if int32(uint32(bv)>>(uint(l)%32))&ab != 0 {
		goto K
	}
	ac = 0
L:
	*(*uint8)(unsafe.Add(a, uint32(t+ab))) = uint8(ac)
	ad = 0
	bw = base.B2i32(l == 7)
	ae = A - bw
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if l == 7 {
		goto M
	}
	n = l + 1
N:
	if int32(uint32(bx)>>(uint(n)%32))&1 != 0 {
		goto O
	}
	af = ad
P:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(af)
	by = base.B2i32(n == 7)
	if n == 7 {
		goto Q
	}
	B = n + 1
R:
	ag = ae - by
	ah = 2
	ai = t - ah
	aj = aa - ah
	if aj != 0 {
		l = B
		t = ai
		A = ag
		aa = aj
		goto J
	}
	if b&1 == 0 {
		e = s
		goto a
	}
	a5 = B
	a6 = ai + 2
	a7 = ag
	goto h
G:
	s = 255
	goto H
I:
	a5 = X
	a6 = l1 + b
	a7 = Z
	goto h
K:
	ac = -1
	goto L
M:
	n = ad
	goto N
O:
	af = -1
	goto P
Q:
	B = 0
	goto R
A:
	a2 = al
	a3 = l1 + b
	a4 = an
	goto i
C:
	p = 0
	goto D
E:
	E = 0
	goto F
y:
	v = l1 + b - 2
	G = ax
	h = au
	ay = b & -2
S:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	az = int32(uint32(bF) >> (uint(h) % 32))
	aA = 4
	bG = az&15 | az<<(uint(aA)%32)
	*(*uint8)(unsafe.Add(a, uint32(v+1))) = uint8(bG)
	aB = 0
	aC = G - base.B2i32(h != aB)
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if h != 0 {
		goto T
	}
	aD = aA
U:
	aE = int32(uint32(bH) >> (uint(aD) % 32))
	aF = 4
	bI = aE&15 | aE<<(uint(aF)%32)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bI)
	if h != 0 {
		goto V
	}
	H = 0
W:
	aG = 2
	aH = v - aG
	aI = aC - base.B2i32(h == 0)
	aJ = ay - aG
	if aJ != 0 {
		v = aH
		G = aI
		h = H
		ay = aJ
		goto S
	}
	if b&1 == 0 {
		e = F
		goto a
	}
	aK = aI
	aL = H
	aM = aH + 2
	goto z
T:
	aD = aB
	goto U
V:
	H = aF
	goto W
m:
	if b == 0 {
		goto d
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	w = 8
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = b<<3 + l1 - w
	c = bW + l1 - 6
	aV = b
X:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if int32(uint32(aU)>>(uint(w)%32)) != bX {
		goto c
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if bY != aU&255 {
		goto c
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if int32(uint32(aT)>>(uint(w)%32)) != bZ {
		goto c
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if b0 != aT&255 {
		goto c
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if int32(uint32(aS)>>(uint(w)%32)) != b1 {
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if b2 == aS&255 {
		K = 0
		goto Y
	}
c:
	K = 255
Y:
	*(*uint8)(unsafe.Add(a, uint32(d+6))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(d+7))) = uint8(K)
	aW = 5
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aW))))
	*(*uint8)(unsafe.Add(a, uint32(d+aW))) = uint8(b3)
	aX = 4
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aX))))
	*(*uint8)(unsafe.Add(a, uint32(d+aX))) = uint8(b4)
	aY = 3
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aY))))
	*(*uint8)(unsafe.Add(a, uint32(d+aY))) = uint8(b5)
	aZ = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(d+aZ))) = uint8(b6)
	L = 1
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	*(*uint8)(unsafe.Add(a, uint32(d+L))) = uint8(b7)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b8)
	a0 = aV - L
	if a0 != 0 {
		d = d - 8
		c = c - 6
		aV = a0
		goto X
	}
	goto d
l:
	if b == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	I = 255
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+6)))
	f = bM + l1 - 3
	i = b<<2 + l1 - 4
	aO = b
Z:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bQ != bN&I {
		goto j
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if bR != bO&I {
		goto j
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if bS == bP&I {
		aP = 0
		goto aa
	}
j:
	aP = 255
aa:
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(aP)
	aQ = 2
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f+aQ))))
	*(*uint8)(unsafe.Add(a, uint32(i+aQ))) = uint8(bT)
	J = 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f+J))))
	*(*uint8)(unsafe.Add(a, uint32(i+J))) = uint8(bU)
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(bV)
	aR = aO - J
	if aR != 0 {
		f = f - 3
		i = i - 4
		aO = aR
		goto Z
	}
	goto d
n:
	y = int32(uint32(N)>>3) * b
	goto f
r:
	a9 = -1
	goto s
p:
	if b == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = bq<<1 + l1 - 4
	k = bq + l1 - 2
	br = b
ab:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cl == int32(uint32(q)>>8) {
		goto ac
	}
ad:
	S = 255
ae:
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(S)
	T = 1
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(k+T))))
	*(*uint8)(unsafe.Add(a, uint32(j+T))) = uint8(cn)
	co = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(co)
	bs = br - T
	if bs != 0 {
		j = j - 4
		k = k - 2
		br = bs
		goto ab
	}
	goto b
o:
	if b == 0 {
		goto b
	}
	bb = l1 + b
	bc = 1
	bd = l1 + b<<(uint(bc)%32)
	if b != bc {
		goto af
	}
	R = bd
	bm = bb
ag:
	bn = 1
	bo = bm - bn
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cj != q&255 {
		goto ah
	}
	bp = 0
ai:
	*(*uint8)(unsafe.Add(a, uint32(R-bn))) = uint8(bp)
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	*(*uint8)(unsafe.Add(a, uint32(R-2))) = uint8(ck)
	goto b
af:
	be = q & 255
	bf = b & -2
	r = bd
	P = bb
aj:
	bg = 1
	bh = P - bg
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cf != be {
		goto ak
	}
	bi = 0
al:
	*(*uint8)(unsafe.Add(a, uint32(r-bg))) = uint8(bi)
	bj = 2
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	*(*uint8)(unsafe.Add(a, uint32(r-bj))) = uint8(cg)
	x = P - bj
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ch != be {
		goto am
	}
	bk = 0
an:
	*(*uint8)(unsafe.Add(a, uint32(r-3))) = uint8(bk)
	Q = r - 4
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ci)
	bl = bf - 2
	if bl != 0 {
		bf = bl
		r = Q
		P = x
		goto aj
	}
	if b&1 == 0 {
		goto b
	}
	R = Q
	bm = x
	goto ag
ak:
	bi = -1
	goto al
am:
	bk = -1
	goto an
ah:
	bp = -1
	goto ai
ac:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if cm == q&255 {
		S = 0
		goto ae
	}
	goto ad
q:
	y = int32(uint32(U)>>3) * b
	goto f
}
func Fn22335(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, bM, b, L, i, l, n, N, O, d, g, P, Q, R, S, T int32
	var e, v, h, j, o, f, bN, U, V, W, X, Y, k, w, Z, aa int32
	var x, ab, ac, ad, bO, bP, ae, bQ, af, bR, ag, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, ah, y, ai, b9 int32
	var z, aj, ca, ak, cb, al, am, an, ao, ap, cc, aq, ar, as, at, cd int32
	var A, B, C, au, av, aw, ax, ce, ay, az, aA, aB, aC, D, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, cf, a9 int32
	var cg, ba, ch, bb, ci, bc, cj, bd, ck, be, cl, bf, cm, bg, cn, bh int32
	var co, bi, cp, bj, cq, bk, cr, bl, cs, E, p, q, bm, bn, bo, F int32
	var r, ct, bp, cu, cv, G, cw, cx, cy, bq, cz, cA, br, bs, bt, H int32
	var bu, cB, cC, I, bv, bw, bx, s, t, by, bz, cD, J, bA, bB, bC int32
	var cE, bD, cF, bE, bF, cG, bG, K, bH, bI, bJ, cH, bK, bL, cI int32
	var u, cJ, cK int64
	_ = bN
	c = 0
	bM = m.G0
	b = bM - 3312
	m.G0 = b
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = u
	*(*uint16)(unsafe.Add(a, uint32(b)+3296)) = uint16(c)
	L = 1028
	base.MemoryFill(m, b+2080, c, L)
	base.MemoryFill(m, b, int32(255), L)
	*(*int32)(unsafe.Add(a, uint32(l2)+1024)) = 1
	i = c
	l = l2
	n = c
d:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N != 0 {
		goto e
	}
	d = n
f:
	if i == 256 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if az != 0 {
		goto h
	}
	aC = d
i:
	i = i + 2
	l = l + 8
	n = aC
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+3124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+3128)) = D
	aT = D + aS
	*(*int32)(unsafe.Add(a, uint32(b)+3132)) = aT
	aU = aT + aR
	*(*int32)(unsafe.Add(a, uint32(b)+3136)) = aU
	aV = aU + aQ
	*(*int32)(unsafe.Add(a, uint32(b)+3140)) = aV
	aW = aV + aP
	*(*int32)(unsafe.Add(a, uint32(b)+3144)) = aW
	aX = aW + aO
	*(*int32)(unsafe.Add(a, uint32(b)+3148)) = aX
	aY = aX + aN
	*(*int32)(unsafe.Add(a, uint32(b)+3152)) = aY
	aZ = aY + aM
	*(*int32)(unsafe.Add(a, uint32(b)+3156)) = aZ
	a0 = aZ + aL
	*(*int32)(unsafe.Add(a, uint32(b)+3160)) = a0
	a1 = a0 + aK
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = a1
	a2 = a1 + aJ
	*(*int32)(unsafe.Add(a, uint32(b)+3168)) = a2
	a3 = a2 + aI
	*(*int32)(unsafe.Add(a, uint32(b)+3172)) = a3
	a4 = a3 + aH
	*(*int32)(unsafe.Add(a, uint32(b)+3176)) = a4
	a5 = a4 + aG
	*(*int32)(unsafe.Add(a, uint32(b)+3180)) = a5
	a6 = a5 + aF
	*(*int32)(unsafe.Add(a, uint32(b)+3184)) = a6
	a7 = a6 + aE
	*(*int32)(unsafe.Add(a, uint32(b)+3188)) = a7
	a8 = a7 + aD
	*(*int32)(unsafe.Add(a, uint32(b)+3192)) = a8
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3282)))
	a9 = a8 + cf
	*(*int32)(unsafe.Add(a, uint32(b)+3196)) = a9
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3283)))
	ba = a9 + cg
	*(*int32)(unsafe.Add(a, uint32(b)+3200)) = ba
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3284)))
	bb = ba + ch
	*(*int32)(unsafe.Add(a, uint32(b)+3204)) = bb
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3285)))
	bc = bb + ci
	*(*int32)(unsafe.Add(a, uint32(b)+3208)) = bc
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3286)))
	bd = bc + cj
	*(*int32)(unsafe.Add(a, uint32(b)+3212)) = bd
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3287)))
	be = bd + ck
	*(*int32)(unsafe.Add(a, uint32(b)+3216)) = be
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3288)))
	bf = be + cl
	*(*int32)(unsafe.Add(a, uint32(b)+3220)) = bf
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3289)))
	bg = bf + cm
	*(*int32)(unsafe.Add(a, uint32(b)+3224)) = bg
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3290)))
	bh = bg + cn
	*(*int32)(unsafe.Add(a, uint32(b)+3228)) = bh
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3291)))
	bi = bh + co
	*(*int32)(unsafe.Add(a, uint32(b)+3232)) = bi
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3292)))
	bj = bi + cp
	*(*int32)(unsafe.Add(a, uint32(b)+3236)) = bj
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3293)))
	bk = bj + cq
	*(*int32)(unsafe.Add(a, uint32(b)+3240)) = bk
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3294)))
	bl = bk + cr
	*(*int32)(unsafe.Add(a, uint32(b)+3244)) = bl
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3295)))
	*(*int32)(unsafe.Add(a, uint32(b)+3248)) = bl + cs
	E = b + 3296
	p = 32
k:
	q = b + 3264 + p
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bm != 0 {
		goto l
	}
m:
	bs = 1
	if 17 < uint32(p) {
		E = E - bs
		p = p - bs
		goto k
	}
	bt = b + 3281
n:
	H = bt - 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bu == 0 {
		bt = H
		goto n
	}
	cB = bu - 1
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(cB)
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(l1))) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = cK
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3280)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(cC)
	if d < 2 {
		goto a
	}
	I = l1 + 17
	bv = 0
	if d != 2 {
		goto o
	}
	bH = bv
p:
	bI = 2
	bJ = bH << (uint(bI) % 32)
	cH = *(*int32)(unsafe.Add(a, uint32(bJ+(b+2080))))
	bK = b + 3120 + cH<<(uint(bI)%32)
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	cI = *(*int32)(unsafe.Add(a, uint32(b+1040+bJ)))
	*(*uint8)(unsafe.Add(a, uint32(I+bL))) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL + 1
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+276)) = 0
	m.G0 = b + 3312
	return
e:
	O = n << 2
	*(*int32)(unsafe.Add(a, uint32(l2+O))) = N
	*(*int32)(unsafe.Add(a, uint32(b+1040+O))) = i
	d = n + 1
	goto f
b:
	goto j
g:
	g = 0
	if d <= g {
		D = g
		aD = g
		aE = g
		aF = g
		aG = c
		aH = c
		aI = c
		aJ = c
		aK = c
		aL = c
		aM = c
		aN = c
		aO = c
		aP = c
		aQ = c
		aR = c
		aS = c
		goto b
	}
	P = 1000000000
	Q = P
	R = -1
	S = g
	T = P
q:
	e = Q
	v = R
	h = S
	j = -1
	o = T
c:
	f = *(*int32)(unsafe.Add(a, uint32(l2+h<<2)))
	if f <= o {
		goto r
	}
	Y = e
	k = v
	w = j
	Z = o
s:
	aa = h + 1
	if aa != d {
		e = Y
		v = k
		h = aa
		j = w
		o = Z
		goto c
	}
	if k < 0 {
		goto t
	}
	ah = 2
	y = w << (uint(ah) % 32)
	ai = l2 + y
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	z = k << (uint(ah) % 32)
	aj = l2 + z
	ca = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9 + ca
	ak = b + 2080 + y
	cb = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1000000001
	al = y + b
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 0 <= am {
		goto u
	}
	as = al
v:
	*(*int32)(unsafe.Add(a, uint32(as))) = k
	at = b + 2080 + z
	cd = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cd + 1
	A = 0
	B = 1000000000
	C = -1
	au = *(*int32)(unsafe.Add(a, uint32(b+z)))
	if au < A {
		e = B
		v = C
		h = A
		j = C
		o = B
		goto c
	}
	av = au
w:
	aw = av << 2
	ax = aw + (b + 2080)
	ce = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = ce + 1
	ay = *(*int32)(unsafe.Add(a, uint32(aw+b)))
	if 0 <= ay {
		av = ay
		goto w
	}
	Q = 1000000000
	R = C
	S = A
	T = B
	goto q
r:
	bN = base.B2i32(e < f)
	if e < f {
		goto x
	}
	U = e
y:
	if e < f {
		goto z
	}
	V = j
A:
	if e < f {
		goto B
	}
	W = h
C:
	if f < e {
		goto D
	}
	X = e
E:
	Y = X
	k = V
	w = W
	Z = U
	goto s
x:
	U = f
	goto y
z:
	V = h
	goto A
B:
	W = j
	goto C
D:
	X = f
	goto E
t:
	x = b + 2080
	ab = d
F:
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 33 <= ac {
		goto G
	}
H:
	ae = b + 3264 + ac
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	af = 1
	bR = bQ + af
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bR)
	ag = ab - af
	if ag != 0 {
		x = x + 4
		ab = ag
		goto F
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3281)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3280)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3279)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3278)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3277)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3276)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3275)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3274)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3273)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3272)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3271)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3270)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3269)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3268)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3267)))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3266)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3265)))
	D = b8
	aD = bS
	aE = bT
	aF = bU
	aG = bV
	aH = bW
	aI = bX
	aJ = bY
	aK = bZ
	aL = b0
	aM = b1
	aN = b2
	aO = b3
	aP = b4
	aQ = b5
	aR = b6
	aS = b7
	goto b
G:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = 39
	bO = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.T0[bO].(func(*base.Module, int32))(m, l0)
	a = m.M
	bP = m.ExcPending
	if bP == 0 {
		goto H
	}
	return
u:
	an = am
I:
	ao = an << 2
	ap = ao + (b + 2080)
	cc = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = cc + 1
	aq = ao + b
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 0 <= ar {
		an = ar
		goto I
	}
	as = aq
	goto v
h:
	aA = d << 2
	*(*int32)(unsafe.Add(a, uint32(l2+aA))) = az
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(b+1040+aA))) = i + aB
	aC = d + aB
	goto i
l:
	bn = q - 1
	bo = bm
J:
	F = E
K:
	r = F - 1
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(F-2))))
	if ct == 0 {
		F = r
		goto K
	}
	bp = 2
	cu = bo - bp
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cu)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	G = 1
	cw = cv + G
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(cw)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	cy = cx + bp
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(cy)
	bq = r - G
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	cA = cz - G
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(cA)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if br != 0 {
		bo = br
		goto J
	}
	goto m
o:
	bw = 1
	bx = d - bw
	s = b + 1040
	t = b + 2080
	by = bv
L:
	bz = b + 3120
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	J = 2
	bA = bz + cD<<(uint(J)%32)
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB + bC
	cE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*uint8)(unsafe.Add(a, uint32(bB+I))) = uint8(cE)
	bD = 4
	cF = *(*int32)(unsafe.Add(a, uint32(t+bD)))
	bE = bz + cF<<(uint(J)%32)
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF + bC
	cG = *(*int32)(unsafe.Add(a, uint32(s+bD)))
	*(*uint8)(unsafe.Add(a, uint32(bF+I))) = uint8(cG)
	bG = 8
	K = by + J
	if bx&-2 != K {
		s = s + bG
		t = t + bG
		by = K
		goto L
	}
	if bx&bw == 0 {
		goto a
	}
	bH = K
	goto p
}
func Fn22704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var br, u, bs, bt, bu, bv, G, j, c, bw, h, v, d, k, z, bx int32
	var w, by, A, H, bz, B, bA, C, I, J, K, L, bB, bC, N, O int32
	var bD, bE, x, P, Q, bF, bG, l, bH, bI, n, R, S, bJ, bK, o int32
	var T, U, V, bL, bM, p, W, X, e, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, i, D, bN, f, q int32
	var aG, r, aH, s, aI, aJ, t, aK, aL, E, F, aM, aN, aO, bO, y int32
	var b, aP, aQ, aR, aS, g, bP, bQ, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, bR, bS, a2, a3, a4, a5, a6, bT, bU, a7, a8, a9, ba, bV, bW int32
	var bb, bc, bd, be, bf, bg, bX, bY, bh, bi, bj, bk, bZ, b0, bl, bm int32
	var bn, b1, b2, bo, bp, b3, b4, bq int32
	br = m.G0
	u = br - 512
	m.G0 = u
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+124))
	if bu == 8 {
		bv = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if bv == 12 {
			G = 16
		} else {
			G = 1
		}
		j = G
	} else {
		j = 1
	}
	c = bs + 4096
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	h = l2
	v = 0
	for {
		d = v + u
		k = v + bw
		z = -64
		bx = *(*int32)(unsafe.Add(a, uint32(k-z)))
		w = 32
		by = int32(*(*int16)(unsafe.Add(a, uint32(h+w))))
		A = bx * (j * by)
		H = 192
		bz = *(*int32)(unsafe.Add(a, uint32(k+H)))
		B = 96
		bA = int32(*(*int16)(unsafe.Add(a, uint32(h+B))))
		C = bz * (j * bA)
		I = A - C
		J = I * 11363
		K = J + C*20995
		L = 128
		bB = *(*int32)(unsafe.Add(a, uint32(k+L)))
		bC = int32(*(*int16)(unsafe.Add(a, uint32(h-z))))
		N = bB * (j * bC)
		O = N * 10703
		bD = *(*int32)(unsafe.Add(a, uint32(k)))
		bE = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		x = bD*(j<<13*bE) | 2048
		P = O + x
		Q = K + P
		bF = *(*int32)(unsafe.Add(a, uint32(k+B)))
		bG = int32(*(*int16)(unsafe.Add(a, uint32(h+48))))
		l = bF * (j * bG)
		bH = *(*int32)(unsafe.Add(a, uint32(k+w)))
		bI = int32(*(*int16)(unsafe.Add(a, uint32(h+16))))
		n = bH * (j * bI)
		R = (l + n) * 11086
		S = 160
		bJ = *(*int32)(unsafe.Add(a, uint32(k+S)))
		bK = int32(*(*int16)(unsafe.Add(a, uint32(h+80))))
		o = bJ * (j * bK)
		T = o + n
		U = T * 10217
		V = 224
		bL = *(*int32)(unsafe.Add(a, uint32(k+V)))
		bM = int32(*(*int16)(unsafe.Add(a, uint32(h+112))))
		p = bL * (j * bM)
		W = (p + n) * 8956
		X = R + n*-18730 + U + W
		e = 12
		*(*int32)(unsafe.Add(a, uint32(d+480))) = (Q - X) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (Q + X) >> (uint(e) % 32)
		Y = I * 2260
		Z = Y + A*7373
		aa = N * 4433
		ab = aa + x
		ac = Z + ab
		ad = p + l
		ae = ad * -5461
		af = (o + l) * 1136
		ag = ae + (R + l*589 + af)
		*(*int32)(unsafe.Add(a, uint32(d+448))) = (ac - ag) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+w))) = (ac + ag) >> (uint(e) % 32)
		ah = (p + o) * -11086
		ai = af + o*-9222 + U + ah
		aj = J + A*-4926
		ak = x - aa
		al = aj + ak
		*(*int32)(unsafe.Add(a, uint32(d-z))) = (ai + al) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+416))) = (al - ai) >> (uint(e) % 32)
		am = ae + p*8728 + W + ah
		an = Y + C*-4176
		ao = x - O
		ap = an + ao
		*(*int32)(unsafe.Add(a, uint32(d+B))) = (am + ap) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+384))) = (ap - am) >> (uint(e) % 32)
		aq = (n - p) * 7350
		ar = ad * -10217
		as = 3363
		at = (p - o) * as
		au = aq + (ar + p*25733) + at
		av = ao - an
		*(*int32)(unsafe.Add(a, uint32(d+L))) = (au + av) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+352))) = (av - au) >> (uint(e) % 32)
		aw = (o - l) * 11529
		ax = T * 5461
		ay = aw + o*-6278 + ax + at
		az = ak - aj
		*(*int32)(unsafe.Add(a, uint32(d+S))) = (ay + az) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+320))) = (az - ay) >> (uint(e) % 32)
		aA = (n - l) * as
		aB = aA + l*16154 + aw + ar
		aC = ab - Z
		*(*int32)(unsafe.Add(a, uint32(d+H))) = (aB + aC) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+288))) = (aC - aB) >> (uint(e) % 32)
		aD = aA + n*-15038 + ax + aq
		aE = P - K
		*(*int32)(unsafe.Add(a, uint32(d+V))) = (aD + aE) >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+256))) = (aE - aD) >> (uint(e) % 32)
		aF = v + 4
		if aF != w {
			h = h + 2
			v = aF
			continue
		}
		break
		break
	}
	i = u
	D = 0
	for {
		bN = *(*int32)(unsafe.Add(a, uint32(l3+D)))
		f = bN + l4<<1
		q = *(*int32)(unsafe.Add(a, uint32(i+12)))
		aG = 4
		r = *(*int32)(unsafe.Add(a, uint32(i+aG)))
		aH = (q + r) * 11086
		s = *(*int32)(unsafe.Add(a, uint32(i+20)))
		aI = s + r
		aJ = aI * 10217
		t = *(*int32)(unsafe.Add(a, uint32(i+28)))
		aK = (t + r) * 8956
		aL = aH + r*-18730 + aJ + aK
		E = *(*int32)(unsafe.Add(a, uint32(i+8)))
		F = *(*int32)(unsafe.Add(a, uint32(i+24)))
		aM = E - F
		aN = aM * 11363
		aO = aN + F*20995
		bO = *(*int32)(unsafe.Add(a, uint32(i)))
		y = bO<<13 + 65536
		b = 16
		aP = *(*int32)(unsafe.Add(a, uint32(i+b)))
		aQ = aP * 10703
		aR = y + aQ
		aS = aO + aR
		g = 32766
		bP = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aL+aS)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bP)
		bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aS-aL)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+30)) = uint16(bQ)
		aT = q + t
		aU = aT * -5461
		aV = (q + s) * 1136
		aW = aU + (aH + q*589 + aV)
		aX = aM * 2260
		aY = aX + E*7373
		aZ = aP * 4433
		a0 = y + aZ
		a1 = aY + a0
		bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(aW+a1)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(bR)
		bS = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a1-aW)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(bS)
		a2 = (s + t) * -11086
		a3 = aV + s*-9222 + aJ + a2
		a4 = aN + E*-4926
		a5 = y - aZ
		a6 = a4 + a5
		bT = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a3+a6)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bT)
		bU = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a6-a3)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+26)) = uint16(bU)
		a7 = aU + t*8728 + aK + a2
		a8 = aX + F*-4176
		a9 = y - aQ
		ba = a8 + a9
		bV = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(a7+ba)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(bV)
		bW = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(ba-a7)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+24)) = uint16(bW)
		bb = (r - t) * 7350
		bc = aT * -10217
		bd = 3363
		be = (t - s) * bd
		bf = bb + (bc + t*25733) + be
		bg = a9 - a8
		bX = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bf+bg)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(bX)
		bY = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bg-bf)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+22)) = uint16(bY)
		bh = (s - q) * 11529
		bi = aI * 5461
		bj = bh + s*-6278 + bi + be
		bk = a5 - a4
		bZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bj+bk)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(bZ)
		b0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bk-bj)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(b0)
		bl = (r - q) * bd
		bm = bl + q*16154 + bh + bc
		bn = a0 - aY
		b1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bm+bn)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(b1)
		b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bn-bm)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(b2)
		bo = bl + r*-15038 + bi + bb
		bp = aR - aO
		b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bo+bp)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+14)) = uint16(b3)
		b4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(bp-bo)>>(uint(b)%32))&g))))
		*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(b4)
		bq = D + aG
		if bq != 64 {
			i = i + 32
			D = bq
			continue
		}
		break
		break
	}
	m.G0 = u + 512
	return
}
func Fn24221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var eC, c, eD, bU, eE, aI, l, E, eF, b, aJ, bV, bW, bX, bY, Z int32
	var u, bZ, F, f, b0, aK, eG, b1, G, eH, b2, aL, eI, eJ, eK, aa int32
	var eL, aM, eM, v, eN, b3, aN, ab, b4, b5, aO, b6, b7, b8, aP, b9 int32
	var aQ, aR, eO, eP, eQ, ca, ac, h, w, eR, cb, ad, d, cc, ae, cd int32
	var H, eS, af, I, ag, eT, eU, aS, eV, ah, ce, cf, aT, cg, ch, ci int32
	var cj, ck, cl, cm, n, eW, eX, ai, cn, J, eY, aj, K, ak, eZ, e0 int32
	var aU, e1, al, co, cp, aV, cq, cr, cs, ct, cu, cv, cw, x, L, e2 int32
	var cx, cy, e3, cz, cA, e4, e5, e6, e7, am, e8, aW, e9, y, fa, cB int32
	var aX, an, cC, cD, aY, cE, cF, cG, aZ, cH, a0, a1, fb, fc, fd, fe int32
	var ff, fg, o, fh, fi, N, p, fj, cI, cJ, fk, fl, fm, fn, fo, ao int32
	var e, fp, cK, ap, aq, a2, cL, ar, fq, fr, a3, fs, as, cM, cN, a4 int32
	var cO, cP, cQ, cR, cS, cT, i, a5, cU, ft, cV, a6, cW, cX, O, cY int32
	var a7, cZ, at, fu, fv, a8, fw, au, c0, c1, a9, c2, c3, c4, c5, c6 int32
	var c7, ba, av, bb, fx, z, fy, c8, bc, aw, bd, c9, da, db, be, dc int32
	var bf, bg, fz, fA, bh, dd, fB, A, fC, de, bi, ax, df, dg, bj, dh int32
	var bk, di, bl, bm, fD, fE, dj, fF, fG, bn, g, bo, fH, bp, dk, bq int32
	var dl, fI, br, ay, dm, dn, bs, do, dp, dq, B, fJ, dr, bt, fK, P int32
	var fL, bu, bv, ds, dt, bw, du, bx, dv, dw, dx, dy, dz, Q, dA, dB int32
	var dC, fM, fN, by, j, fO, bz, dD, bA, dE, fP, bB, az, dF, dG, bC int32
	var dH, dI, dJ, C, fQ, dK, bD, fR, R, fS, bE, bF, dL, dM, bG, dN int32
	var bH, dO, dP, dQ, dR, dS, S, dT, dU, fT, dV, bI, fU, dW, dX, dY int32
	var fV, fW, fX, fY, fZ, dZ, d0, k, f0, d1, d2, bJ, d3, d4, d5, T int32
	var bK, d6, f1, bL, q, aA, d7, U, f2, aB, d8, bM, V, aC, f3, f4 int32
	var bN, f5, aD, d9, ea, bO, eb, ec, ed, ee, ef, eg, eh, D, f6, ei int32
	var ej, bP, ek, el, em, W, en, f7, bQ, r, aE, eo, X, f8, aF, ep int32
	var bR, Y, aG, f9, ga, bS, gb, aH, eq, er, bT, es, et, eu, ev, ew int32
	var ex, ey, s, gc, gd, ez, eA, ge, gf, gg, gh, eB, gi, gj, t int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = eO, e4, fb, fd, ff, fh, fl, fn, fz, fD, ge, gg, gi
	eC = m.G0
	c = eC - 240
	m.G0 = c
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if eD != 0 {
		goto y
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fV = *(*int32)(unsafe.Add(a, uint32(dY)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+100))
	fX = m.T0[fW].(func(*base.Module, int32) int32)(m, dY)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dZ = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if dZ < 0 {
		goto z
	}
	d0 = dZ >> 5
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d0
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if fX == 0 {
		goto B
	}
	if l3 < 0 {
		goto C
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ej = k >> 5
	if k < 0 {
		goto D
	}
	bP = ej
E:
	if l3 < bP {
		goto F
	}
	ek = bP
G:
	el = ei
	em = ej
	W = ek
H:
	en = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if en&1 != 0 {
		goto j
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bQ = base.I32_extend16_s(en)
	if bQ < 0 {
		goto I
	}
	r = bQ >> 5
J:
	if r < 0 {
		goto j
	}
	aE = r & (r >> 31)
	eo = r - aE
	if uint32(r) < uint32(eo) {
		goto K
	}
	X = eo
L:
	if X == 0 {
		goto j
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bQ&2 != 0 {
		goto M
	}
	aF = f8
N:
	if k < 0 {
		goto O
	}
	ep = em
P:
	bR = ep - W
	Y = -1
	if X == 0 {
		s = Y
		goto d
	}
	if aE < 0 {
		s = Y
		goto d
	}
	if aF == 0 {
		s = Y
		goto d
	}
	aG = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aG&1 != 0 {
		s = Y
		goto d
	}
	if X < 0 {
		goto Q
	}
R:
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aG&2 != 0 {
		goto S
	}
	bS = ga
T:
	gb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aG < 0 {
		goto U
	}
	aH = aG >> 5
V:
	if W < aH {
		goto W
	}
	eq = aH
X:
	er = 0
	if er <= W {
		goto Y
	}
	bT = er
Z:
	es = aH - bT
	if bR < es {
		goto aa
	}
	et = es
ab:
	eu = 0
	if eu <= bR {
		goto ac
	}
	ev = eu
ad:
	ew = 1
	ex = Fn26890(m, bS+bT<<1, ev, aF+aE<<(uint(ew)%32), X)
	a = m.M
	if ex != 0 {
		goto ae
	}
	ey = -1
af:
	s = ey
d:
	if 0 <= s {
		t = s
		goto b
	}
j:
	gc = Fn24222(m, l0, l1, l2, l3, l4)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	t = gc
b:
	m.G0 = c + 240
	return t
m:
	gi = Fn23181(m, bU)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	t = eB
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	eB = -1
	goto m
o:
	ge = Fn26647(m, c)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = Fn26647(m, c - -64)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	if eA == 0 {
		eB = ez
		goto m
	}
	goto n
p:
	ez = e
	eA = 1
	goto o
y:
	bU = Fn23174(m, c+144)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 23895588
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = l3
	l = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	E = c + 128
	eF = m.G0
	b = eF - 256
	m.G0 = b
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if aJ == aI {
		goto ag
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bW = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+196)) = uint16(bW)
	bX = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bX
	*(*uint16)(unsafe.Add(a, uint32(b)+132)) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bX
	if aJ <= 0 {
		goto q
	}
	bY = 0
	if bY < bV {
		goto ah
	}
	Z = bY
ai:
	u = l + 120
	bZ = b + 70
	F = 0
	f = -1
aj:
	b0 = F + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l)+188))
	eG = *(*int32)(unsafe.Add(a, uint32(aK+F<<4)))
	if eG != 11 {
		goto ak
	}
	b1 = F + 2
	G = aK + b0<<4
	eH = *(*int32)(unsafe.Add(a, uint32(G)))
	if eH != 0 {
		goto al
	}
	b2 = F + 3
	aL = aK + b1<<4
	eI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eI != 1 {
		N = b2
		p = f
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(G)+8)))
	aa = eJ + eK
	eL = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = eL - aa
	eM = m.G0
	v = eM - 16
	m.G0 = v
	eN = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	aN = base.I32_extend16_s(b3)
	if aN < 0 {
		goto am
	}
	ab = aN >> 5
an:
	if aa < ab {
		goto ao
	}
	b4 = ab
ap:
	b5 = 0
	if b5 <= aa {
		goto aq
	}
	aO = b5
ar:
	if b3&17 == 0 {
		goto as
	}
at:
	aQ = -2
	aR = l + 126
r:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aR + aO<<1
	eO = Fn26636(m, b - -64, 0, v+12, aQ)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = eP
	m.G0 = v + 16
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ca < 0 {
		goto au
	}
	ac = ca >> 5
av:
	if Z < ac {
		goto aw
	}
	h = ac
ax:
	w = ac - h
	eR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	ad = base.I32_extend16_s(cb)
	if ad < 0 {
		goto ay
	}
	d = ad >> 5
az:
	cc = cb & 1
	if l0 != 0 {
		goto aA
	}
	if cc != 0 {
		o = f
		goto c
	}
	if d < 0 {
		o = f
		goto c
	}
	ai = d & (d >> 31)
	cn = d - ai
	if uint32(d) < uint32(cn) {
		goto aB
	}
	J = cn
aC:
	if J == 0 {
		o = f
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad&2 != 0 {
		goto aD
	}
	aj = eY
aE:
	K = -1
	if J == 0 {
		x = K
		goto e
	}
	if ai < 0 {
		x = K
		goto e
	}
	if aj == 0 {
		x = K
		goto e
	}
	ak = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ak&1 != 0 {
		x = K
		goto e
	}
	if J < 0 {
		goto aF
	}
aG:
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ak&2 != 0 {
		goto aH
	}
	aU = e0
aI:
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ak < 0 {
		goto aJ
	}
	al = ak >> 5
aK:
	if h < al {
		goto aL
	}
	co = al
aM:
	cp = 0
	if cp <= h {
		goto aN
	}
	aV = cp
aO:
	cq = al - aV
	if w < cq {
		goto aP
	}
	cr = cq
aQ:
	cs = 0
	if cs <= w {
		goto aR
	}
	ct = cs
aS:
	cu = 1
	cv = Fn26890(m, aU+aV<<1, ct, aj+ai<<(uint(cu)%32), J)
	a = m.M
	if cv != 0 {
		goto aT
	}
	cw = -1
aU:
	x = cw
e:
	L = x
s:
	if L < 0 {
		o = f
		goto c
	}
	if L < f {
		o = f
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cx = int32(*(*int16)(unsafe.Add(a, uint32(b)+68)))
	if cx < 0 {
		goto aV
	}
	cy = cx >> 5
aW:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cz = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if cz < 0 {
		goto aX
	}
	cA = cz >> 5
aY:
	if cy <= cA {
		o = f
		goto c
	}
	e4 = Fn26653(m, b+128, b - -64)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+8)))
	am = e6 + e7
	e8 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aW = e8 - am
	e9 = m.G0
	y = e9 - 16
	m.G0 = y
	fa = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	aX = base.I32_extend16_s(cB)
	if aX < 0 {
		goto aZ
	}
	an = aX >> 5
a0:
	if am < an {
		goto a1
	}
	cC = an
a2:
	cD = 0
	if cD <= am {
		goto a3
	}
	aY = cD
a4:
	if cB&17 == 0 {
		goto a5
	}
a6:
	a0 = -2
	a1 = l + 126
t:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = a1 + aY<<1
	fb = Fn26636(m, b, 0, y+12, a0)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fc
	m.G0 = y + 16
	fd = Fn26655(m, b+192, b)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ff = Fn26647(m, b)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	o = L
c:
	fh = Fn26647(m, b - -64)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	N = b2
	p = o
k:
	if N < aJ {
		F = N
		f = p
		goto aj
	}
	if p < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = p
	fj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cI = int32(*(*int16)(unsafe.Add(a, uint32(b)+132)))
	if cI < 0 {
		goto a7
	}
	cJ = cI >> 5
a8:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = cJ + p
	Fn23191(m, bU, b+192)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
a9:
	fl = Fn26647(m, b+128)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = Fn26647(m, b+192)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
ba:
	m.G0 = b + 256
	ao = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if ao < 0 {
		goto n
	}
	e = l0 + 16
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cK = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if cK < 0 {
		goto bb
	}
	ap = cK >> 5
bc:
	aq = ap & (ap >> 31)
	a2 = ap - aq
	cL = -1
	ar = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if ar&1 != 0 {
		i = cL
		goto u
	}
	fq = int32(*(*uint16)(unsafe.Add(a, _consts[64])))
	if fq == 0 {
		i = cL
		goto u
	}
	fr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ar&2 != 0 {
		goto bd
	}
	a3 = fr
be:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar < 0 {
		goto bf
	}
	as = ar >> 5
bg:
	if aq < as {
		goto bh
	}
	cM = as
bi:
	cN = 0
	if cN <= aq {
		goto bj
	}
	a4 = cN
bk:
	cO = as - a4
	if a2 < cO {
		goto bl
	}
	cP = cO
bm:
	cQ = 0
	if cQ <= a2 {
		goto bn
	}
	cR = cQ
bo:
	cS = Fn26890(m, a3+a4<<1, cR, 23927194, -1)
	a = m.M
	if cS != 0 {
		goto bp
	}
	cT = -1
bq:
	i = cT
u:
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	cU = a5 >> 5
	if i < 0 {
		goto br
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a5 < 0 {
		goto bs
	}
	a6 = cU
bt:
	if i < a6 {
		goto bu
	}
	cW = a6
bv:
	cX = cV
	O = cW
bw:
	if a5 < 0 {
		goto bx
	}
	cY = cU
by:
	a7 = cY - O
	cZ = -1
	at = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if at&1 != 0 {
		ba = cZ
		goto v
	}
	fu = int32(*(*uint16)(unsafe.Add(a, _consts[65])))
	if fu == 0 {
		ba = cZ
		goto v
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if at&2 != 0 {
		goto bz
	}
	a8 = fv
bA:
	fw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if at < 0 {
		goto bB
	}
	au = at >> 5
bC:
	if O < au {
		goto bD
	}
	c0 = au
bE:
	c1 = 0
	if c1 <= O {
		goto bF
	}
	a9 = c1
bG:
	c2 = au - a9
	if a7 < c2 {
		goto bH
	}
	c3 = c2
bI:
	c4 = 0
	if c4 <= a7 {
		goto bJ
	}
	c5 = c4
bK:
	c6 = Fn26890(m, a8+a9<<1, c5, 23927200, -1)
	a = m.M
	if c6 != 0 {
		goto bL
	}
	c7 = -1
bM:
	ba = c7
v:
	av = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bb = 0
	fx = m.G0
	z = fx - 16
	m.G0 = z
	fy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bc = base.I32_extend16_s(c8)
	if bc < bb {
		goto bN
	}
	aw = bc >> 5
bO:
	if bb < aw {
		goto bP
	}
	bd = aw
bQ:
	if c8&17 == 0 {
		goto bR
	}
bS:
	bf = -2
	bg = l0 + 22
w:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bg + bd<<1
	fz = Fn26636(m, c - -64, 0, z+12, bf)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = fA
	m.G0 = z + 16
	bh = ba + 2
	dd = 2147483647
	fB = m.G0
	A = fB - 16
	m.G0 = A
	fC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	de = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bi = base.I32_extend16_s(de)
	if bi < 0 {
		goto bT
	}
	ax = bi >> 5
bU:
	if bh < ax {
		goto bV
	}
	df = ax
bW:
	dg = 0
	if dg <= bh {
		goto bX
	}
	bj = dg
bY:
	if de&17 == 0 {
		goto bZ
	}
b0:
	bl = -2
	bm = l0 + 22
x:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bm + bj<<1
	fD = Fn26636(m, c, 0, A+12, bl)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = fE
	m.G0 = A + 16
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if dj&1 != 0 {
		goto b1
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bn = base.I32_extend16_s(dj)
	if bn < 0 {
		goto b2
	}
	g = bn >> 5
b3:
	bo = ao - g
	fH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if bn&2 != 0 {
		goto b4
	}
	bp = fH
b5:
	dk = 0
	if dk < g {
		goto b6
	}
	bq = dk
b7:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if dl&1 != 0 {
		Q = 255
		goto h
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	br = base.I32_extend16_s(dl)
	if br < 0 {
		goto b8
	}
	ay = br >> 5
b9:
	if bo < ay {
		goto ca
	}
	dm = ay
cb:
	dn = 0
	if dn <= bo {
		goto cc
	}
	bs = dn
cd:
	do = ay - bs
	if g < do {
		goto ce
	}
	dp = do
cf:
	dq = 0
	if dq <= g {
		goto cg
	}
	B = dq
ch:
	if bp == 0 {
		goto ci
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dr = g & (g >> 31) << 1
	bt = bp + dr
	if bq < 0 {
		goto cj
	}
	P = bq
ck:
	fL = base.B2i32(B < P)
	bu = base.B2i32(P < B) - fL
	if B < P {
		goto cl
	}
	bv = P
cm:
	if bv <= 0 {
		Q = bu
		goto h
	}
	if br&2 != 0 {
		goto cn
	}
	ds = fJ
co:
	dt = bs<<1 + ds
	if dt == bt {
		Q = bu
		goto h
	}
	bw = dt
	du = bv + 1
	bx = bt
cp:
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if dv == dw {
		goto cq
	}
	Q = int32(uint32(dv-dw)>>15) | 1
h:
	dA = base.I32_extend8_s(Q)
cr:
	dB = dA
cs:
	if dB != 0 {
		goto p
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if dC&1 != 0 {
		goto ct
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = base.I32_extend16_s(dC)
	if by < 0 {
		goto cu
	}
	j = by >> 5
cv:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if by&2 != 0 {
		goto cw
	}
	bz = fO
cx:
	dD = 0
	if dD < j {
		goto cy
	}
	bA = dD
cz:
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if dE&1 != 0 {
		S = 255
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = base.I32_extend16_s(dE)
	if bB < 0 {
		goto cA
	}
	az = bB >> 5
cB:
	if av < az {
		goto cC
	}
	dF = az
cD:
	dG = 0
	if dG <= av {
		goto cE
	}
	bC = dG
cF:
	dH = az - bC
	if j < dH {
		goto cG
	}
	dI = dH
cH:
	dJ = 0
	if dJ <= j {
		goto cI
	}
	C = dJ
cJ:
	if bz == 0 {
		goto cK
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dK = j & (j >> 31) << 1
	bD = bz + dK
	if bA < 0 {
		goto cL
	}
	R = bA
cM:
	fS = base.B2i32(C < R)
	bE = base.B2i32(R < C) - fS
	if C < R {
		goto cN
	}
	bF = R
cO:
	if bF <= 0 {
		S = bE
		goto i
	}
	if bB&2 != 0 {
		goto cP
	}
	dL = fQ
cQ:
	dM = bC<<1 + dL
	if dM == bD {
		S = bE
		goto i
	}
	bG = dM
	dN = bF + 1
	bH = bD
cR:
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(bG))))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if dO == dP {
		goto cS
	}
	S = int32(uint32(dO-dP)>>15) | 1
i:
	dT = base.I32_extend8_s(S)
cT:
	dU = dT
cU:
	if dU != 0 {
		goto p
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dV = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if dV < 0 {
		goto cV
	}
	bI = dV >> 5
cW:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dW = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if dW < 0 {
		goto cX
	}
	dX = dW >> 5
cY:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bI + (av - ao) + dX
	ez = ao - bI
	eA = 0
	goto o
a:
	return 0
ag:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = -1
	goto ba
q:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = -1
	goto a9
ah:
	Z = bV
	goto ai
ak:
	N = b0
	p = f
	goto k
al:
	N = b1
	p = f
	goto k
am:
	ab = eN
	goto an
ao:
	b4 = aa
	goto ap
aq:
	aO = b4
	goto ar
as:
	b6 = ab - aO
	if aM < b6 {
		goto cZ
	}
	b7 = b6
c0:
	b8 = 0
	if b8 <= aM {
		goto c1
	}
	aP = b8
c2:
	if aN&2 != 0 {
		goto c3
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if b9 != 0 {
		aQ = aP
		aR = b9
		goto r
	}
	goto at
cZ:
	b7 = aM
	goto c0
c1:
	aP = b7
	goto c2
c3:
	aQ = aP
	aR = l + 126
	goto r
au:
	ac = eQ
	goto av
aw:
	h = Z
	goto ax
ay:
	d = eR
	goto az
aA:
	if cc != 0 {
		goto l
	}
	if d < 0 {
		goto l
	}
	ae = d & (d >> 31)
	cd = d - ae
	if uint32(d) < uint32(cd) {
		goto c4
	}
	H = cd
c5:
	if H == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad&2 != 0 {
		goto c6
	}
	af = eS
c7:
	I = -1
	if H == 0 {
		n = I
		goto f
	}
	if ae < 0 {
		n = I
		goto f
	}
	if af == 0 {
		n = I
		goto f
	}
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if ag&1 != 0 {
		n = I
		goto f
	}
	if H < 0 {
		goto c8
	}
c9:
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ag&2 != 0 {
		goto da
	}
	aS = eU
db:
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ag < 0 {
		goto dc
	}
	ah = ag >> 5
dd:
	if h < ah {
		goto de
	}
	ce = ah
df:
	cf = 0
	if cf <= h {
		goto dg
	}
	aT = cf
dh:
	cg = ah - aT
	if w < cg {
		goto di
	}
	ch = cg
dj:
	ci = 0
	if ci <= w {
		goto dk
	}
	cj = ci
dl:
	ck = 1
	cl = Fn26890(m, aS+aT<<1, cj, af+ae<<(uint(ck)%32), H)
	a = m.M
	if cl != 0 {
		goto dm
	}
	cm = -1
dn:
	n = cm
f:
	if 0 <= n {
		L = n
		goto s
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	eW = Fn24222(m, l0, l1, b - -64, Z, b)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	L = eW
	goto s
c4:
	H = d
	goto c5
c6:
	af = bZ
	goto c7
c8:
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(af+ae<<1))))
	if eT == 0 {
		n = I
		goto f
	}
	goto c9
da:
	aS = l1 + 6
	goto db
dc:
	ah = eV
	goto dd
de:
	ce = h
	goto df
dg:
	aT = ce
	goto dh
di:
	ch = w
	goto dj
dk:
	cj = ch
	goto dl
dm:
	cm = (cl - aS) >> (uint(ck) % 32)
	goto dn
aB:
	J = d
	goto aC
aD:
	aj = bZ
	goto aE
aF:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(aj+ai<<1))))
	if eZ == 0 {
		x = K
		goto e
	}
	goto aG
aH:
	aU = l1 + 6
	goto aI
aJ:
	al = e1
	goto aK
aL:
	co = h
	goto aM
aN:
	aV = co
	goto aO
aP:
	cr = w
	goto aQ
aR:
	ct = cr
	goto aS
aT:
	cw = (cv - aU) >> (uint(cu) % 32)
	goto aU
aV:
	cy = e2
	goto aW
aX:
	cA = e3
	goto aY
aZ:
	an = fa
	goto a0
a1:
	cC = am
	goto a2
a3:
	aY = cC
	goto a4
a5:
	cE = an - aY
	if aW < cE {
		goto do
	}
	cF = cE
dp:
	cG = 0
	if cG <= aW {
		goto dq
	}
	aZ = cG
dr:
	if aX&2 != 0 {
		goto ds
	}
	cH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if cH != 0 {
		a0 = aZ
		a1 = cH
		goto t
	}
	goto a6
do:
	cF = aW
	goto dp
dq:
	aZ = cF
	goto dr
ds:
	a0 = aZ
	a1 = l + 126
	goto t
a7:
	cJ = fj
	goto a8
bb:
	ap = fp
	goto bc
bd:
	a3 = l0 + 22
	goto be
bf:
	as = fs
	goto bg
bh:
	cM = aq
	goto bi
bj:
	a4 = cM
	goto bk
bl:
	cP = a2
	goto bm
bn:
	cR = cP
	goto bo
bp:
	cT = (cS - a3) >> 1
	goto bq
br:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cX = ft
	O = 0
	goto bw
bs:
	a6 = cV
	goto bt
bu:
	cW = i
	goto bv
bx:
	cY = cX
	goto by
bz:
	a8 = l0 + 22
	goto bA
bB:
	au = fw
	goto bC
bD:
	c0 = O
	goto bE
bF:
	a9 = c0
	goto bG
bH:
	c3 = a7
	goto bI
bJ:
	c5 = c3
	goto bK
bL:
	c7 = (c6 - a8) >> 1
	goto bM
bN:
	aw = fy
	goto bO
bP:
	bd = bb
	goto bQ
bR:
	c9 = aw - bd
	if i < c9 {
		goto dt
	}
	da = c9
du:
	db = 0
	if db <= i {
		goto dv
	}
	be = db
dw:
	if bc&2 != 0 {
		goto dx
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if dc != 0 {
		bf = be
		bg = dc
		goto w
	}
	goto bS
dt:
	da = i
	goto du
dv:
	be = da
	goto dw
dx:
	bf = be
	bg = l0 + 22
	goto w
bT:
	ax = fC
	goto bU
bV:
	df = bh
	goto bW
bX:
	bj = df
	goto bY
bZ:
	dh = ax - bj
	if dd < dh {
		goto dy
	}
	bk = dh
dz:
	if bi&2 != 0 {
		goto dA
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if di != 0 {
		bl = bk
		bm = di
		goto x
	}
	goto b0
dy:
	bk = dd
	goto dz
dA:
	bl = bk
	bm = l0 + 22
	goto x
b1:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	dB = (fF ^ -1) & 1
	goto cs
b2:
	g = fG
	goto b3
b4:
	bp = c + 70
	goto b5
b6:
	bq = g
	goto b7
b8:
	ay = fI
	goto b9
ca:
	dm = bo
	goto cb
cc:
	bs = dm
	goto cd
ce:
	dp = g
	goto cf
cg:
	B = dp
	goto ch
ci:
	dA = base.I32_extend8_s(base.B2i32(B != 0))
	goto cr
cj:
	fK = Fn26892(m, bt+dr)
	a = m.M
	P = fK
	goto ck
cl:
	bv = B
	goto cm
cn:
	ds = l1 + 6
	goto co
cq:
	dx = 2
	dy = 1
	dz = du - dy
	if dy < dz {
		bw = bw + dx
		du = dz
		bx = bx + dx
		goto cp
	}
	Q = bu
	goto h
ct:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	dU = (fM ^ -1) & 1
	goto cU
cu:
	j = fN
	goto cv
cw:
	bz = c + 6
	goto cx
cy:
	bA = j
	goto cz
cA:
	az = fP
	goto cB
cC:
	dF = av
	goto cD
cE:
	bC = dF
	goto cF
cG:
	dI = j
	goto cH
cI:
	C = dI
	goto cJ
cK:
	dT = base.I32_extend8_s(base.B2i32(C != 0))
	goto cT
cL:
	fR = Fn26892(m, bD+dK)
	a = m.M
	R = fR
	goto cM
cN:
	bF = C
	goto cO
cP:
	dL = l1 + 6
	goto cQ
cS:
	dQ = 2
	dR = 1
	dS = dN - dR
	if dR < dS {
		bG = bG + dQ
		dN = dS
		bH = bH + dQ
		goto cR
	}
	S = bE
	goto i
cV:
	bI = fT
	goto cW
cX:
	dX = fU
	goto cY
z:
	d0 = fZ
	goto A
B:
	if l3 < 0 {
		goto dB
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d2 = k >> 5
	if k < 0 {
		goto dC
	}
	bJ = d2
dD:
	if l3 < bJ {
		goto dE
	}
	d3 = bJ
dF:
	d4 = d2
	d5 = d1
	T = d3
dG:
	bK = -1
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if d6&1 != 0 {
		t = bK
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bL = base.I32_extend16_s(d6)
	if bL < 0 {
		goto dH
	}
	q = bL >> 5
dI:
	if q < 0 {
		t = bK
		goto b
	}
	aA = q & (q >> 31)
	d7 = q - aA
	if uint32(q) < uint32(d7) {
		goto dJ
	}
	U = d7
dK:
	if U == 0 {
		t = bK
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if bL&2 != 0 {
		goto dL
	}
	aB = f2
dM:
	if k < 0 {
		goto dN
	}
	d8 = d4
dO:
	bM = d8 - T
	V = -1
	if U == 0 {
		D = V
		goto g
	}
	if aA < 0 {
		D = V
		goto g
	}
	if aB == 0 {
		D = V
		goto g
	}
	aC = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if aC&1 != 0 {
		D = V
		goto g
	}
	if U < 0 {
		goto dP
	}
dQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aC&2 != 0 {
		goto dR
	}
	bN = f4
dS:
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC < 0 {
		goto dT
	}
	aD = aC >> 5
dU:
	if T < aD {
		goto dV
	}
	d9 = aD
dW:
	ea = 0
	if ea <= T {
		goto dX
	}
	bO = ea
dY:
	eb = aD - bO
	if bM < eb {
		goto dZ
	}
	ec = eb
d0:
	ed = 0
	if ed <= bM {
		goto d1
	}
	ee = ed
d2:
	ef = 1
	eg = Fn26890(m, bN+bO<<1, ee, aB+aA<<(uint(ef)%32), U)
	a = m.M
	if eg != 0 {
		goto d3
	}
	eh = -1
d4:
	D = eh
g:
	t = D
	goto b
dB:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d4 = k >> 5
	d5 = f0
	T = 0
	goto dG
dC:
	bJ = d1
	goto dD
dE:
	d3 = l3
	goto dF
dH:
	q = f1
	goto dI
dJ:
	U = q
	goto dK
dL:
	aB = l2 + 6
	goto dM
dN:
	d8 = d5
	goto dO
dP:
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(aB+aA<<1))))
	if f3 == 0 {
		D = V
		goto g
	}
	goto dQ
dR:
	bN = l1 + 6
	goto dS
dT:
	aD = f5
	goto dU
dV:
	d9 = T
	goto dW
dX:
	bO = d9
	goto dY
dZ:
	ec = bM
	goto d0
d1:
	ee = ec
	goto d2
d3:
	eh = (eg - bN) >> (uint(ef) % 32)
	goto d4
C:
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	el = f6
	em = k >> 5
	W = 0
	goto H
D:
	bP = ei
	goto E
F:
	ek = l3
	goto G
I:
	r = f7
	goto J
K:
	X = r
	goto L
M:
	aF = l2 + 6
	goto N
O:
	ep = el
	goto P
Q:
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(aF+aE<<1))))
	if f9 == 0 {
		s = Y
		goto d
	}
	goto R
S:
	bS = l1 + 6
	goto T
U:
	aH = gb
	goto V
W:
	eq = W
	goto X
Y:
	bT = eq
	goto Z
aa:
	et = bR
	goto ab
ac:
	ev = et
	goto ad
ae:
	ey = (ex - bS) >> (uint(ew) % 32)
	goto af
}
func Fn24624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bg, nw, nx, f3, ny, f4, nz, f5, bh, nA, bi, f6, f7, nB, f8, nC int32
	var nD, f9, nE, b, c, bj, R, nF, nG, nH, nI, nJ, nK, nL, nM, nN int32
	var nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2, n3 int32
	var n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj int32
	var ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz int32
	var oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, ga, gb, oM, oN int32
	var gc, gd, ge, gf, bk, bl, S, gg, bm, gh, oO, bn, T, gi, oP, gj int32
	var bo, oQ, bp, gk, oR, gl, oS, gm, bq, gn, d, gp, gq, gr, br, gs int32
	var bs, bt, U, gt, bu, gu, oT, bv, V, gv, oU, gw, bw, oV, bx, gx int32
	var oW, gy, oX, gz, by, gA, e, gB, gC, gD, bz, gE, bA, bB, W, gF int32
	var bC, gG, oY, bD, X, gH, oZ, gI, bE, o0, bF, gJ, o1, gK, o2, gL int32
	var bG, gM, f, gN, gO, gP, bH, gQ, bI, bJ, Y, gR, bK, gS, o3, bL int32
	var Z, gT, o4, gU, bM, o5, bN, gV, o6, gW, o7, gX, bO, gY, g, gZ int32
	var g0, g1, bP, g2, bQ, bR, aa, g3, bS, g4, o8, bT, ab, g5, o9, g6 int32
	var bU, pa, bV, g7, pb, g8, pc, g9, bW, ha, h, hb, hc, hd, bX, he int32
	var bY, bZ, ac, hf, b0, hg, pd, b1, ad, hh, pe, hi, b2, pf, b3, hj int32
	var pg, hk, ph, hl, b4, hm, i, hn, ho, hp, b5, hq, b6, b7, ae, hr int32
	var b8, hs, pi, b9, af, ht, pj, hu, ca, pk, cb, hv, pl, hw, pm, hx int32
	var cc, hy, j, hz, hA, hB, cd, hC, ce, cf, ag, hD, cg, hE, pn, ch int32
	var ah, hF, po, hG, ci, pp, cj, hH, pq, hI, pr, hJ, ck, hK, k, hL int32
	var hM, hN, cl, hO, cm, cn, ai, hP, co, hQ, ps, cp, aj, hR, pt, hS int32
	var cq, pu, cr, hT, pv, hU, pw, hV, cs, hW, l, hX, hY, hZ, ct, h0 int32
	var cu, cv, ak, h1, cw, h2, px, cx, al, h3, py, h4, cy, pz, cz, h5 int32
	var pA, h6, pB, h7, cA, h8, n, h9, ia, ib, cB, ic, cC, cD, am, id int32
	var cE, ie, pC, cF, an, ig, pD, ih, cG, pE, cH, ii, pF, ij, pG, ik int32
	var cI, il, o, im, in, io, cJ, ip, cK, cL, ao, iq, cM, ir, pH, cN int32
	var ap, is, pI, it, cO, pJ, cP, iu, pK, iv, pL, iw, cQ, ix, p, iy int32
	var iz, iA, cR, iB, cS, cT, aq, iC, cU, iD, pM, cV, ar, iE, pN, iF int32
	var cW, pO, cX, iG, pP, iH, pQ, iI, cY, iJ, q, iK, iL, iM, cZ, iN int32
	var c0, c1, as, iO, c2, iP, pR, c3, at, iQ, pS, iR, c4, pT, c5, iS int32
	var pU, iT, pV, iU, c6, iV, r, iW, iX, iY, c7, iZ, c8, c9, au, i0 int32
	var da, i1, pW, db, av, i2, pX, i3, dc, pY, dd, i4, pZ, i5, p0, i6 int32
	var de, i7, s, i8, i9, ja, df, jb, dg, dh, aw, jc, di, jd, p1, dj int32
	var ax, je, p2, jf, dk, p3, dl, jg, p4, jh, p5, ji, dm, jj, t, jk int32
	var jl, jm, dn, jn, do, dp, ay, jo, dq, jp, p6, dr, az, jq, p7, jr int32
	var ds, p8, dt, js, p9, jt, qa, ju, du, jv, u, jw, jx, jy, dv, jz int32
	var dw, dx, aA, jA, dy, jB, qb, dz, aB, jC, qc, jD, dA, qd, dB, jE int32
	var qe, jF, qf, jG, dC, jH, v, jI, jJ, jK, dD, jL, dE, dF, aC, jM int32
	var dG, jN, qg, dH, aD, jO, qh, jP, dI, qi, dJ, jQ, qj, jR, qk, jS int32
	var dK, jT, w, jU, jV, jW, dL, jX, dM, dN, aE, jY, dO, jZ, ql, dP int32
	var aF, j0, qm, j1, dQ, qn, dR, j2, qo, j3, qp, j4, dS, j5, x, j6 int32
	var j7, dT, aG, j8, j9, qq, ka, qr, kb, dU, qs, dV, kc, qt, kd, qu int32
	var aH, ke, kf, dW, kg, dX, dY, aI, kh, dZ, ki, qv, d0, aJ, kj, qw int32
	var kk, d1, qx, d2, kl, qy, km, qz, kn, d3, ko, y, kp, kq, kr, d4 int32
	var ks, d5, d6, aK, kt, d7, ku, qA, d8, aL, kv, qB, kw, d9, qC, ea int32
	var kx, qD, ky, qE, kz, eb, kA, z, kB, kC, kD, ec, kE, ed, ee, aM int32
	var kF, ef, kG, qF, eg, aN, kH, qG, kI, eh, qH, ei, kJ, qI, kK, qJ int32
	var kL, ej, kM, A, kN, kO, kP, ek, kQ, el, em, aO, kR, en, kS, qK int32
	var eo, aP, kT, qL, kU, ep, qM, eq, kV, qN, kW, qO, kX, er, kY, B int32
	var kZ, k0, k1, es, k2, et, eu, aQ, k3, ev, k4, qP, ew, aR, k5, qQ int32
	var k6, ex, qR, ey, k7, qS, k8, qT, k9, ez, la, C, lb, lc, ld, eA int32
	var le, eB, eC, aS, lf, eD, lg, qU, eE, aT, lh, qV, li, eF, qW, eG int32
	var lj, qX, lk, qY, ll, eH, lm, D, ln, lo, lp, eI, lq, eJ, eK, aU int32
	var lr, eL, ls, qZ, eM, aV, lt, q0, lu, eN, q1, eO, lv, q2, lw, q3 int32
	var lx, eP, ly, E, lz, lA, lB, eQ, lC, eR, eS, aW, lD, eT, lE, q4 int32
	var eU, aX, lF, q5, lG, eV, q6, eW, lH, q7, lI, q8, lJ, eX, lK, F int32
	var lL, lM, lN, eY, lO, eZ, e0, aY, lP, e1, lQ, q9, e2, aZ, lR, ra int32
	var lS, e3, rb, e4, lT, rc, lU, rd, lV, e5, lW, G, lX, lY, lZ, e6 int32
	var l2, e7, e8, a0, l3, e9, l4, re, fa, a1, l5, rf, l6, fb, rg, fc int32
	var l7, rh, l8, ri, l9, fd, ma, H, mb, mc, md, fe, me, ff, fg, a2 int32
	var mf, fh, mg, rj, fi, a3, mh, rk, mi, fj, rl, fk, mj, rm, mk, rn int32
	var ml, fl, mm, I, mn, mo, mp, fm, mq, fn, fo, a4, mr, fp, ms, ro int32
	var fq, a5, mt, rp, mu, fr, rq, fs, mv, rr, mw, rs, mx, ft, my, J int32
	var mz, mA, mB, fu, mC, fv, fw, a6, mD, fx, mE, rt, fy, a7, mF, ru int32
	var mG, fz, rv, fA, mH, rw, mI, rx, mJ, fB, mK, K, mL, mM, mN, fC int32
	var mO, fD, fE, a8, mP, fF, mQ, ry, fG, a9, mR, rz, mS, fH, rA, fI int32
	var mT, rB, mU, rC, mV, fJ, mW, L, mX, mY, mZ, fK, m0, fL, fM, ba int32
	var m1, fN, m2, rD, fO, bb, m3, rE, m4, fP, rF, fQ, m5, rG, m6, rH int32
	var m7, fR, m8, N, m9, na, rI, nb, nc, nd, ne, rJ, rK, nf, ng, fS int32
	var rL, rM, nh, ni, fT, rN, nj, rO, rP, rQ, bc, fU, rR, nk, rS, nl int32
	var fV, nm, fW, fX, bd, nn, fY, no, rT, fZ, be, np, rU, nq, f0, rV int32
	var f1, nr, rW, ns, rX, nt, f2, nu, O, bf, rY, P, nv, rZ, r0, Q int32
	var r1, r2, r3, r4, r5, r6 int64
	var r7, r8 float64
	bg = 0
	nw = Fn22987(m, l0, l1)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto Q
	}
	if nw == 0 {
		goto R
	}
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+96)))
	if f3&1 != 0 {
		goto S
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+96)))
	if f4&1 != 0 {
		Q = bg
		goto L
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	f5 = base.I32_extend16_s(f3)
	if f5 < 0 {
		goto T
	}
	bh = f5 >> 5
U:
	nA = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	bi = base.I32_extend16_s(f4)
	if bi < 0 {
		goto V
	}
	f6 = bi >> 5
W:
	if bh != f6 {
		Q = bg
		goto L
	}
	f7 = l0 + 92
	nB = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if bi&2 != 0 {
		goto X
	}
	f8 = nB
Y:
	nC = *(*int32)(unsafe.Add(a, uint32(f7)+16))
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(f7)+4)))
	if nD&2 != 0 {
		goto Z
	}
	f9 = nC
aa:
	nE = Fn27942(m, f9, f8, bh<<1)
	a = m.M
	if base.B2i32(nE == 0) == 0 {
		Q = bg
		goto L
	}
ab:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if b == 0 {
		goto ac
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	if c == 0 {
		goto ad
	}
	bj = 1
	if b == c {
		P = bj
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != nF {
		goto a
	}
	nG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if nG != nH {
		goto a
	}
	nI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if nI != nJ {
		goto a
	}
	nK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	nL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if nK != nL {
		goto a
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if nM != nN {
		goto a
	}
	nO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	nP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if nO != nP {
		goto a
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if nQ != nR {
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if nS != nT {
		goto a
	}
	nU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	nV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if nU != nV {
		goto a
	}
	nW = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if nW != nX {
		goto a
	}
	nY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if nY != nZ {
		goto a
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if n0 != n1 {
		goto a
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if n2 != n3 {
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if n4 != n5 {
		goto a
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if n6 != n7 {
		goto a
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if n8 != n9 {
		goto a
	}
	oa = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ob = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if oa != ob {
		goto a
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	od = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if oc != od {
		goto a
	}
	oe = *(*int32)(unsafe.Add(a, uint32(b)+152))
	of = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if oe != of {
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oh = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if og != oh {
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, uint32(b)+232))
	oj = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if oi != oj {
		goto a
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if ok != ol {
		goto a
	}
	om = *(*int32)(unsafe.Add(a, uint32(b)+248))
	on = *(*int32)(unsafe.Add(a, uint32(c)+248))
	if om != on {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(b)+256))
	op = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if oo != op {
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(b)+264))
	or = *(*int32)(unsafe.Add(a, uint32(c)+264))
	if oq != or {
		goto a
	}
	os = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ot = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if os != ot {
		goto a
	}
	ou = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ov = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if ou != ov {
		goto a
	}
	ow = *(*int32)(unsafe.Add(a, uint32(b)+288))
	ox = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if ow != ox {
		goto a
	}
	oy = *(*int32)(unsafe.Add(a, uint32(b)+296))
	oz = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if oy != oz {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, uint32(b)+448))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+448))
	if oA != oB {
		goto a
	}
	oC = *(*int32)(unsafe.Add(a, uint32(b)+456))
	oD = *(*int32)(unsafe.Add(a, uint32(c)+456))
	if oC != oD {
		goto a
	}
	oE = *(*int32)(unsafe.Add(a, uint32(b)+464))
	oF = *(*int32)(unsafe.Add(a, uint32(c)+464))
	if oE != oF {
		goto a
	}
	oG = *(*int32)(unsafe.Add(a, uint32(b)+472))
	oH = *(*int32)(unsafe.Add(a, uint32(c)+472))
	if oG != oH {
		goto a
	}
	oI = *(*int32)(unsafe.Add(a, uint32(b)+480))
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+480))
	if oI != oJ {
		goto a
	}
	oK = *(*int32)(unsafe.Add(a, uint32(b)+488))
	oL = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if oK != oL {
		goto a
	}
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	r2 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	ga = 424
	r3 = *(*int64)(unsafe.Add(a, uint32(b+ga)))
	r4 = *(*int64)(unsafe.Add(a, uint32(c+ga)))
	gb = 440
	oM = *(*int32)(unsafe.Add(a, uint32(b+gb)))
	oN = *(*int32)(unsafe.Add(a, uint32(c+gb)))
	gc = 432
	r5 = *(*int64)(unsafe.Add(a, uint32(b+gc)))
	r6 = *(*int64)(unsafe.Add(a, uint32(c+gc)))
	if r1^r2|(r3^r4)|(base.I64_extend_i32_u(oM^oN)|(r5^r6)) != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gf = 1
	if gd == ge {
		d = gf
		goto b
	}
	if R <= 0 {
		d = gf
		goto b
	}
	bk = R << 6
	bl = gd
	S = ge
	gg = R + 1
ae:
	bm = bl + bk
	gh = int32(*(*uint16)(unsafe.Add(a, uint32(bm-60))))
	if gh&1 != 0 {
		goto af
	}
	bn = 0
	T = S + bk
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(T-60))))
	if gi&1 != 0 {
		d = bn
		goto b
	}
	oP = *(*int32)(unsafe.Add(a, uint32(bm-56)))
	gj = base.I32_extend16_s(gh)
	if gj < 0 {
		goto ag
	}
	bo = gj >> 5
ah:
	oQ = *(*int32)(unsafe.Add(a, uint32(T-56)))
	bp = base.I32_extend16_s(gi)
	if bp < 0 {
		goto ai
	}
	gk = bp >> 5
aj:
	if bo != gk {
		d = bn
		goto b
	}
	oR = *(*int32)(unsafe.Add(a, uint32(T-48)))
	if bp&2 != 0 {
		goto ak
	}
	gl = oR
al:
	oS = Fn26659(m, bm+-64, gl, bo)
	a = m.M
	if oS == 0 {
		d = bn
		goto b
	}
am:
	gm = -64
	bq = 1
	gn = gg - bq
	if bq < gn {
		bl = bl + gm
		S = S + gm
		gg = gn
		goto ae
	}
	d = bq
b:
	gp = d
an:
	if gp == 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gs = 1
	if gq == gr {
		e = gs
		goto c
	}
	if br <= 0 {
		e = gs
		goto c
	}
	bs = br << 6
	bt = gq
	U = gr
	gt = br + 1
ao:
	bu = bt + bs
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(bu-60))))
	if gu&1 != 0 {
		goto ap
	}
	bv = 0
	V = U + bs
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(V-60))))
	if gv&1 != 0 {
		e = bv
		goto c
	}
	oU = *(*int32)(unsafe.Add(a, uint32(bu-56)))
	gw = base.I32_extend16_s(gu)
	if gw < 0 {
		goto aq
	}
	bw = gw >> 5
ar:
	oV = *(*int32)(unsafe.Add(a, uint32(V-56)))
	bx = base.I32_extend16_s(gv)
	if bx < 0 {
		goto as
	}
	gx = bx >> 5
at:
	if bw != gx {
		e = bv
		goto c
	}
	oW = *(*int32)(unsafe.Add(a, uint32(V-48)))
	if bx&2 != 0 {
		goto au
	}
	gy = oW
av:
	oX = Fn26659(m, bu+-64, gy, bw)
	a = m.M
	if oX == 0 {
		e = bv
		goto c
	}
aw:
	gz = -64
	by = 1
	gA = gt - by
	if by < gA {
		bt = bt + gz
		U = U + gz
		gt = gA
		goto ao
	}
	e = by
c:
	gB = e
ax:
	if gB == 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	gE = 1
	if gC == gD {
		f = gE
		goto d
	}
	if bz <= 0 {
		f = gE
		goto d
	}
	bA = bz << 6
	bB = gC
	W = gD
	gF = bz + 1
ay:
	bC = bB + bA
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(bC-60))))
	if gG&1 != 0 {
		goto az
	}
	bD = 0
	X = W + bA
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(X-60))))
	if gH&1 != 0 {
		f = bD
		goto d
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(bC-56)))
	gI = base.I32_extend16_s(gG)
	if gI < 0 {
		goto aA
	}
	bE = gI >> 5
aB:
	o0 = *(*int32)(unsafe.Add(a, uint32(X-56)))
	bF = base.I32_extend16_s(gH)
	if bF < 0 {
		goto aC
	}
	gJ = bF >> 5
aD:
	if bE != gJ {
		f = bD
		goto d
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(X-48)))
	if bF&2 != 0 {
		goto aE
	}
	gK = o1
aF:
	o2 = Fn26659(m, bC+-64, gK, bE)
	a = m.M
	if o2 == 0 {
		f = bD
		goto d
	}
aG:
	gL = -64
	bG = 1
	gM = gF - bG
	if bG < gM {
		bB = bB + gL
		W = W + gL
		gF = gM
		goto ay
	}
	f = bG
d:
	gN = f
aH:
	if gN == 0 {
		goto a
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	gQ = 1
	if gO == gP {
		g = gQ
		goto e
	}
	if bH <= 0 {
		g = gQ
		goto e
	}
	bI = bH << 6
	bJ = gO
	Y = gP
	gR = bH + 1
aI:
	bK = bJ + bI
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(bK-60))))
	if gS&1 != 0 {
		goto aJ
	}
	bL = 0
	Z = Y + bI
	gT = int32(*(*uint16)(unsafe.Add(a, uint32(Z-60))))
	if gT&1 != 0 {
		g = bL
		goto e
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(bK-56)))
	gU = base.I32_extend16_s(gS)
	if gU < 0 {
		goto aK
	}
	bM = gU >> 5
aL:
	o5 = *(*int32)(unsafe.Add(a, uint32(Z-56)))
	bN = base.I32_extend16_s(gT)
	if bN < 0 {
		goto aM
	}
	gV = bN >> 5
aN:
	if bM != gV {
		g = bL
		goto e
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(Z-48)))
	if bN&2 != 0 {
		goto aO
	}
	gW = o6
aP:
	o7 = Fn26659(m, bK+-64, gW, bM)
	a = m.M
	if o7 == 0 {
		g = bL
		goto e
	}
aQ:
	gX = -64
	bO = 1
	gY = gR - bO
	if bO < gY {
		bJ = bJ + gX
		Y = Y + gX
		gR = gY
		goto aI
	}
	g = bO
e:
	gZ = g
aR:
	if gZ == 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g2 = 1
	if g0 == g1 {
		h = g2
		goto f
	}
	if bP <= 0 {
		h = g2
		goto f
	}
	bQ = bP << 6
	bR = g0
	aa = g1
	g3 = bP + 1
aS:
	bS = bR + bQ
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(bS-60))))
	if g4&1 != 0 {
		goto aT
	}
	bT = 0
	ab = aa + bQ
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(ab-60))))
	if g5&1 != 0 {
		h = bT
		goto f
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(bS-56)))
	g6 = base.I32_extend16_s(g4)
	if g6 < 0 {
		goto aU
	}
	bU = g6 >> 5
aV:
	pa = *(*int32)(unsafe.Add(a, uint32(ab-56)))
	bV = base.I32_extend16_s(g5)
	if bV < 0 {
		goto aW
	}
	g7 = bV >> 5
aX:
	if bU != g7 {
		h = bT
		goto f
	}
	pb = *(*int32)(unsafe.Add(a, uint32(ab-48)))
	if bV&2 != 0 {
		goto aY
	}
	g8 = pb
aZ:
	pc = Fn26659(m, bS+-64, g8, bU)
	a = m.M
	if pc == 0 {
		h = bT
		goto f
	}
a0:
	g9 = -64
	bW = 1
	ha = g3 - bW
	if bW < ha {
		bR = bR + g9
		aa = aa + g9
		g3 = ha
		goto aS
	}
	h = bW
f:
	hb = h
a1:
	if hb == 0 {
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	he = 1
	if hc == hd {
		i = he
		goto g
	}
	if bX <= 0 {
		i = he
		goto g
	}
	bY = bX << 6
	bZ = hc
	ac = hd
	hf = bX + 1
a2:
	b0 = bZ + bY
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(b0-60))))
	if hg&1 != 0 {
		goto a3
	}
	b1 = 0
	ad = ac + bY
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(ad-60))))
	if hh&1 != 0 {
		i = b1
		goto g
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b0-56)))
	hi = base.I32_extend16_s(hg)
	if hi < 0 {
		goto a4
	}
	b2 = hi >> 5
a5:
	pf = *(*int32)(unsafe.Add(a, uint32(ad-56)))
	b3 = base.I32_extend16_s(hh)
	if b3 < 0 {
		goto a6
	}
	hj = b3 >> 5
a7:
	if b2 != hj {
		i = b1
		goto g
	}
	pg = *(*int32)(unsafe.Add(a, uint32(ad-48)))
	if b3&2 != 0 {
		goto a8
	}
	hk = pg
a9:
	ph = Fn26659(m, b0+-64, hk, b2)
	a = m.M
	if ph == 0 {
		i = b1
		goto g
	}
ba:
	hl = -64
	b4 = 1
	hm = hf - b4
	if b4 < hm {
		bZ = bZ + hl
		ac = ac + hl
		hf = hm
		goto a2
	}
	i = b4
g:
	hn = i
bb:
	if hn == 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hq = 1
	if ho == hp {
		j = hq
		goto h
	}
	if b5 <= 0 {
		j = hq
		goto h
	}
	b6 = b5 << 6
	b7 = ho
	ae = hp
	hr = b5 + 1
bc:
	b8 = b7 + b6
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(b8-60))))
	if hs&1 != 0 {
		goto bd
	}
	b9 = 0
	af = ae + b6
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(af-60))))
	if ht&1 != 0 {
		j = b9
		goto h
	}
	pj = *(*int32)(unsafe.Add(a, uint32(b8-56)))
	hu = base.I32_extend16_s(hs)
	if hu < 0 {
		goto be
	}
	ca = hu >> 5
bf:
	pk = *(*int32)(unsafe.Add(a, uint32(af-56)))
	cb = base.I32_extend16_s(ht)
	if cb < 0 {
		goto bg
	}
	hv = cb >> 5
bh:
	if ca != hv {
		j = b9
		goto h
	}
	pl = *(*int32)(unsafe.Add(a, uint32(af-48)))
	if cb&2 != 0 {
		goto bi
	}
	hw = pl
bj:
	pm = Fn26659(m, b8+-64, hw, ca)
	a = m.M
	if pm == 0 {
		j = b9
		goto h
	}
bk:
	hx = -64
	cc = 1
	hy = hr - cc
	if cc < hy {
		b7 = b7 + hx
		ae = ae + hx
		hr = hy
		goto bc
	}
	j = cc
h:
	hz = j
bl:
	if hz == 0 {
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hB = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hC = 1
	if hA == hB {
		k = hC
		goto i
	}
	if cd <= 0 {
		k = hC
		goto i
	}
	ce = cd << 6
	cf = hA
	ag = hB
	hD = cd + 1
bm:
	cg = cf + ce
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(cg-60))))
	if hE&1 != 0 {
		goto bn
	}
	ch = 0
	ah = ag + ce
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(ah-60))))
	if hF&1 != 0 {
		k = ch
		goto i
	}
	po = *(*int32)(unsafe.Add(a, uint32(cg-56)))
	hG = base.I32_extend16_s(hE)
	if hG < 0 {
		goto bo
	}
	ci = hG >> 5
bp:
	pp = *(*int32)(unsafe.Add(a, uint32(ah-56)))
	cj = base.I32_extend16_s(hF)
	if cj < 0 {
		goto bq
	}
	hH = cj >> 5
br:
	if ci != hH {
		k = ch
		goto i
	}
	pq = *(*int32)(unsafe.Add(a, uint32(ah-48)))
	if cj&2 != 0 {
		goto bs
	}
	hI = pq
bt:
	pr = Fn26659(m, cg+-64, hI, ci)
	a = m.M
	if pr == 0 {
		k = ch
		goto i
	}
bu:
	hJ = -64
	ck = 1
	hK = hD - ck
	if ck < hK {
		cf = cf + hJ
		ag = ag + hJ
		hD = hK
		goto bm
	}
	k = ck
i:
	hL = k
bv:
	if hL == 0 {
		goto a
	}
	hM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hO = 1
	if hM == hN {
		l = hO
		goto j
	}
	if cl <= 0 {
		l = hO
		goto j
	}
	cm = cl << 6
	cn = hM
	ai = hN
	hP = cl + 1
bw:
	co = cn + cm
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(co-60))))
	if hQ&1 != 0 {
		goto bx
	}
	cp = 0
	aj = ai + cm
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(aj-60))))
	if hR&1 != 0 {
		l = cp
		goto j
	}
	pt = *(*int32)(unsafe.Add(a, uint32(co-56)))
	hS = base.I32_extend16_s(hQ)
	if hS < 0 {
		goto by
	}
	cq = hS >> 5
bz:
	pu = *(*int32)(unsafe.Add(a, uint32(aj-56)))
	cr = base.I32_extend16_s(hR)
	if cr < 0 {
		goto bA
	}
	hT = cr >> 5
bB:
	if cq != hT {
		l = cp
		goto j
	}
	pv = *(*int32)(unsafe.Add(a, uint32(aj-48)))
	if cr&2 != 0 {
		goto bC
	}
	hU = pv
bD:
	pw = Fn26659(m, co+-64, hU, cq)
	a = m.M
	if pw == 0 {
		l = cp
		goto j
	}
bE:
	hV = -64
	cs = 1
	hW = hP - cs
	if cs < hW {
		cn = cn + hV
		ai = ai + hV
		hP = hW
		goto bw
	}
	l = cs
j:
	hX = l
bF:
	if hX == 0 {
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+80))
	h0 = 1
	if hY == hZ {
		n = h0
		goto k
	}
	if ct <= 0 {
		n = h0
		goto k
	}
	cu = ct << 6
	cv = hY
	ak = hZ
	h1 = ct + 1
bG:
	cw = cv + cu
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(cw-60))))
	if h2&1 != 0 {
		goto bH
	}
	cx = 0
	al = ak + cu
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(al-60))))
	if h3&1 != 0 {
		n = cx
		goto k
	}
	py = *(*int32)(unsafe.Add(a, uint32(cw-56)))
	h4 = base.I32_extend16_s(h2)
	if h4 < 0 {
		goto bI
	}
	cy = h4 >> 5
bJ:
	pz = *(*int32)(unsafe.Add(a, uint32(al-56)))
	cz = base.I32_extend16_s(h3)
	if cz < 0 {
		goto bK
	}
	h5 = cz >> 5
bL:
	if cy != h5 {
		n = cx
		goto k
	}
	pA = *(*int32)(unsafe.Add(a, uint32(al-48)))
	if cz&2 != 0 {
		goto bM
	}
	h6 = pA
bN:
	pB = Fn26659(m, cw+-64, h6, cy)
	a = m.M
	if pB == 0 {
		n = cx
		goto k
	}
bO:
	h7 = -64
	cA = 1
	h8 = h1 - cA
	if cA < h8 {
		cv = cv + h7
		ak = ak + h7
		h1 = h8
		goto bG
	}
	n = cA
k:
	h9 = n
bP:
	if h9 == 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ib = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ic = 1
	if ia == ib {
		o = ic
		goto l
	}
	if cB <= 0 {
		o = ic
		goto l
	}
	cC = cB << 6
	cD = ia
	am = ib
	id = cB + 1
bQ:
	cE = cD + cC
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(cE-60))))
	if ie&1 != 0 {
		goto bR
	}
	cF = 0
	an = am + cC
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(an-60))))
	if ig&1 != 0 {
		o = cF
		goto l
	}
	pD = *(*int32)(unsafe.Add(a, uint32(cE-56)))
	ih = base.I32_extend16_s(ie)
	if ih < 0 {
		goto bS
	}
	cG = ih >> 5
bT:
	pE = *(*int32)(unsafe.Add(a, uint32(an-56)))
	cH = base.I32_extend16_s(ig)
	if cH < 0 {
		goto bU
	}
	ii = cH >> 5
bV:
	if cG != ii {
		o = cF
		goto l
	}
	pF = *(*int32)(unsafe.Add(a, uint32(an-48)))
	if cH&2 != 0 {
		goto bW
	}
	ij = pF
bX:
	pG = Fn26659(m, cE+-64, ij, cG)
	a = m.M
	if pG == 0 {
		o = cF
		goto l
	}
bY:
	ik = -64
	cI = 1
	il = id - cI
	if cI < il {
		cD = cD + ik
		am = am + ik
		id = il
		goto bQ
	}
	o = cI
l:
	im = o
bZ:
	if im == 0 {
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)+92))
	io = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ip = 1
	if in == io {
		p = ip
		goto m
	}
	if cJ <= 0 {
		p = ip
		goto m
	}
	cK = cJ << 6
	cL = in
	ao = io
	iq = cJ + 1
b0:
	cM = cL + cK
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(cM-60))))
	if ir&1 != 0 {
		goto b1
	}
	cN = 0
	ap = ao + cK
	is = int32(*(*uint16)(unsafe.Add(a, uint32(ap-60))))
	if is&1 != 0 {
		p = cN
		goto m
	}
	pI = *(*int32)(unsafe.Add(a, uint32(cM-56)))
	it = base.I32_extend16_s(ir)
	if it < 0 {
		goto b2
	}
	cO = it >> 5
b3:
	pJ = *(*int32)(unsafe.Add(a, uint32(ap-56)))
	cP = base.I32_extend16_s(is)
	if cP < 0 {
		goto b4
	}
	iu = cP >> 5
b5:
	if cO != iu {
		p = cN
		goto m
	}
	pK = *(*int32)(unsafe.Add(a, uint32(ap-48)))
	if cP&2 != 0 {
		goto b6
	}
	iv = pK
b7:
	pL = Fn26659(m, cM+-64, iv, cO)
	a = m.M
	if pL == 0 {
		p = cN
		goto m
	}
b8:
	iw = -64
	cQ = 1
	ix = iq - cQ
	if cQ < ix {
		cL = cL + iw
		ao = ao + iw
		iq = ix
		goto b0
	}
	p = cQ
m:
	iy = p
b9:
	if iy == 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	iA = *(*int32)(unsafe.Add(a, uint32(c)+100))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iB = 1
	if iz == iA {
		q = iB
		goto n
	}
	if cR <= 0 {
		q = iB
		goto n
	}
	cS = cR << 6
	cT = iz
	aq = iA
	iC = cR + 1
ca:
	cU = cT + cS
	iD = int32(*(*uint16)(unsafe.Add(a, uint32(cU-60))))
	if iD&1 != 0 {
		goto cb
	}
	cV = 0
	ar = aq + cS
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(ar-60))))
	if iE&1 != 0 {
		q = cV
		goto n
	}
	pN = *(*int32)(unsafe.Add(a, uint32(cU-56)))
	iF = base.I32_extend16_s(iD)
	if iF < 0 {
		goto cc
	}
	cW = iF >> 5
cd:
	pO = *(*int32)(unsafe.Add(a, uint32(ar-56)))
	cX = base.I32_extend16_s(iE)
	if cX < 0 {
		goto ce
	}
	iG = cX >> 5
cf:
	if cW != iG {
		q = cV
		goto n
	}
	pP = *(*int32)(unsafe.Add(a, uint32(ar-48)))
	if cX&2 != 0 {
		goto cg
	}
	iH = pP
ch:
	pQ = Fn26659(m, cU+-64, iH, cW)
	a = m.M
	if pQ == 0 {
		q = cV
		goto n
	}
ci:
	iI = -64
	cY = 1
	iJ = iC - cY
	if cY < iJ {
		cT = cT + iI
		aq = aq + iI
		iC = iJ
		goto ca
	}
	q = cY
n:
	iK = q
cj:
	if iK == 0 {
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	iN = 1
	if iL == iM {
		r = iN
		goto o
	}
	if cZ <= 0 {
		r = iN
		goto o
	}
	c0 = cZ << 6
	c1 = iL
	as = iM
	iO = cZ + 1
ck:
	c2 = c1 + c0
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(c2-60))))
	if iP&1 != 0 {
		goto cl
	}
	c3 = 0
	at = as + c0
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(at-60))))
	if iQ&1 != 0 {
		r = c3
		goto o
	}
	pS = *(*int32)(unsafe.Add(a, uint32(c2-56)))
	iR = base.I32_extend16_s(iP)
	if iR < 0 {
		goto cm
	}
	c4 = iR >> 5
cn:
	pT = *(*int32)(unsafe.Add(a, uint32(at-56)))
	c5 = base.I32_extend16_s(iQ)
	if c5 < 0 {
		goto co
	}
	iS = c5 >> 5
cp:
	if c4 != iS {
		r = c3
		goto o
	}
	pU = *(*int32)(unsafe.Add(a, uint32(at-48)))
	if c5&2 != 0 {
		goto cq
	}
	iT = pU
cr:
	pV = Fn26659(m, c2+-64, iT, c4)
	a = m.M
	if pV == 0 {
		r = c3
		goto o
	}
cs:
	iU = -64
	c6 = 1
	iV = iO - c6
	if c6 < iV {
		c1 = c1 + iU
		as = as + iU
		iO = iV
		goto ck
	}
	r = c6
o:
	iW = r
ct:
	if iW == 0 {
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	iY = *(*int32)(unsafe.Add(a, uint32(c)+116))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	iZ = 1
	if iX == iY {
		s = iZ
		goto p
	}
	if c7 <= 0 {
		s = iZ
		goto p
	}
	c8 = c7 << 6
	c9 = iX
	au = iY
	i0 = c7 + 1
cu:
	da = c9 + c8
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(da-60))))
	if i1&1 != 0 {
		goto cv
	}
	db = 0
	av = au + c8
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(av-60))))
	if i2&1 != 0 {
		s = db
		goto p
	}
	pX = *(*int32)(unsafe.Add(a, uint32(da-56)))
	i3 = base.I32_extend16_s(i1)
	if i3 < 0 {
		goto cw
	}
	dc = i3 >> 5
cx:
	pY = *(*int32)(unsafe.Add(a, uint32(av-56)))
	dd = base.I32_extend16_s(i2)
	if dd < 0 {
		goto cy
	}
	i4 = dd >> 5
cz:
	if dc != i4 {
		s = db
		goto p
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(av-48)))
	if dd&2 != 0 {
		goto cA
	}
	i5 = pZ
cB:
	p0 = Fn26659(m, da+-64, i5, dc)
	a = m.M
	if p0 == 0 {
		s = db
		goto p
	}
cC:
	i6 = -64
	de = 1
	i7 = i0 - de
	if de < i7 {
		c9 = c9 + i6
		au = au + i6
		i0 = i7
		goto cu
	}
	s = de
p:
	i8 = s
cD:
	if i8 == 0 {
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+124))
	df = *(*int32)(unsafe.Add(a, uint32(b)+128))
	jb = 1
	if i9 == ja {
		t = jb
		goto q
	}
	if df <= 0 {
		t = jb
		goto q
	}
	dg = df << 6
	dh = i9
	aw = ja
	jc = df + 1
cE:
	di = dh + dg
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(di-60))))
	if jd&1 != 0 {
		goto cF
	}
	dj = 0
	ax = aw + dg
	je = int32(*(*uint16)(unsafe.Add(a, uint32(ax-60))))
	if je&1 != 0 {
		t = dj
		goto q
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(di-56)))
	jf = base.I32_extend16_s(jd)
	if jf < 0 {
		goto cG
	}
	dk = jf >> 5
cH:
	p3 = *(*int32)(unsafe.Add(a, uint32(ax-56)))
	dl = base.I32_extend16_s(je)
	if dl < 0 {
		goto cI
	}
	jg = dl >> 5
cJ:
	if dk != jg {
		t = dj
		goto q
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(ax-48)))
	if dl&2 != 0 {
		goto cK
	}
	jh = p4
cL:
	p5 = Fn26659(m, di+-64, jh, dk)
	a = m.M
	if p5 == 0 {
		t = dj
		goto q
	}
cM:
	ji = -64
	dm = 1
	jj = jc - dm
	if dm < jj {
		dh = dh + ji
		aw = aw + ji
		jc = jj
		goto cE
	}
	t = dm
q:
	jk = t
cN:
	if jk == 0 {
		goto a
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b)+132))
	jm = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+136))
	jn = 1
	if jl == jm {
		u = jn
		goto r
	}
	if dn <= 0 {
		u = jn
		goto r
	}
	do = dn << 6
	dp = jl
	ay = jm
	jo = dn + 1
cO:
	dq = dp + do
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(dq-60))))
	if jp&1 != 0 {
		goto cP
	}
	dr = 0
	az = ay + do
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(az-60))))
	if jq&1 != 0 {
		u = dr
		goto r
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(dq-56)))
	jr = base.I32_extend16_s(jp)
	if jr < 0 {
		goto cQ
	}
	ds = jr >> 5
cR:
	p8 = *(*int32)(unsafe.Add(a, uint32(az-56)))
	dt = base.I32_extend16_s(jq)
	if dt < 0 {
		goto cS
	}
	js = dt >> 5
cT:
	if ds != js {
		u = dr
		goto r
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(az-48)))
	if dt&2 != 0 {
		goto cU
	}
	jt = p9
cV:
	qa = Fn26659(m, dq+-64, jt, ds)
	a = m.M
	if qa == 0 {
		u = dr
		goto r
	}
cW:
	ju = -64
	du = 1
	jv = jo - du
	if du < jv {
		dp = dp + ju
		ay = ay + ju
		jo = jv
		goto cO
	}
	u = du
r:
	jw = u
cX:
	if jw == 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+140))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+144))
	jz = 1
	if jx == jy {
		v = jz
		goto s
	}
	if dv <= 0 {
		v = jz
		goto s
	}
	dw = dv << 6
	dx = jx
	aA = jy
	jA = dv + 1
cY:
	dy = dx + dw
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(dy-60))))
	if jB&1 != 0 {
		goto cZ
	}
	dz = 0
	aB = aA + dw
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(aB-60))))
	if jC&1 != 0 {
		v = dz
		goto s
	}
	qc = *(*int32)(unsafe.Add(a, uint32(dy-56)))
	jD = base.I32_extend16_s(jB)
	if jD < 0 {
		goto c0
	}
	dA = jD >> 5
c1:
	qd = *(*int32)(unsafe.Add(a, uint32(aB-56)))
	dB = base.I32_extend16_s(jC)
	if dB < 0 {
		goto c2
	}
	jE = dB >> 5
c3:
	if dA != jE {
		v = dz
		goto s
	}
	qe = *(*int32)(unsafe.Add(a, uint32(aB-48)))
	if dB&2 != 0 {
		goto c4
	}
	jF = qe
c5:
	qf = Fn26659(m, dy+-64, jF, dA)
	a = m.M
	if qf == 0 {
		v = dz
		goto s
	}
c6:
	jG = -64
	dC = 1
	jH = jA - dC
	if dC < jH {
		dx = dx + jG
		aA = aA + jG
		jA = jH
		goto cY
	}
	v = dC
s:
	jI = v
c7:
	if jI == 0 {
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jL = 1
	if jJ == jK {
		w = jL
		goto t
	}
	if dD <= 0 {
		w = jL
		goto t
	}
	dE = dD << 6
	dF = jJ
	aC = jK
	jM = dD + 1
c8:
	dG = dF + dE
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(dG-60))))
	if jN&1 != 0 {
		goto c9
	}
	dH = 0
	aD = aC + dE
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(aD-60))))
	if jO&1 != 0 {
		w = dH
		goto t
	}
	qh = *(*int32)(unsafe.Add(a, uint32(dG-56)))
	jP = base.I32_extend16_s(jN)
	if jP < 0 {
		goto da
	}
	dI = jP >> 5
db:
	qi = *(*int32)(unsafe.Add(a, uint32(aD-56)))
	dJ = base.I32_extend16_s(jO)
	if dJ < 0 {
		goto dc
	}
	jQ = dJ >> 5
dd:
	if dI != jQ {
		w = dH
		goto t
	}
	qj = *(*int32)(unsafe.Add(a, uint32(aD-48)))
	if dJ&2 != 0 {
		goto de
	}
	jR = qj
df:
	qk = Fn26659(m, dG+-64, jR, dI)
	a = m.M
	if qk == 0 {
		w = dH
		goto t
	}
dg:
	jS = -64
	dK = 1
	jT = jM - dK
	if dK < jT {
		dF = dF + jS
		aC = aC + jS
		jM = jT
		goto c8
	}
	w = dK
t:
	jU = w
dh:
	if jU == 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jW = *(*int32)(unsafe.Add(a, uint32(c)+156))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jX = 1
	if jV == jW {
		x = jX
		goto u
	}
	if dL <= 0 {
		x = jX
		goto u
	}
	dM = dL << 6
	dN = jV
	aE = jW
	jY = dL + 1
di:
	dO = dN + dM
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(dO-60))))
	if jZ&1 != 0 {
		goto dj
	}
	dP = 0
	aF = aE + dM
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(aF-60))))
	if j0&1 != 0 {
		x = dP
		goto u
	}
	qm = *(*int32)(unsafe.Add(a, uint32(dO-56)))
	j1 = base.I32_extend16_s(jZ)
	if j1 < 0 {
		goto dk
	}
	dQ = j1 >> 5
dl:
	qn = *(*int32)(unsafe.Add(a, uint32(aF-56)))
	dR = base.I32_extend16_s(j0)
	if dR < 0 {
		goto dm
	}
	j2 = dR >> 5
dn:
	if dQ != j2 {
		x = dP
		goto u
	}
	qo = *(*int32)(unsafe.Add(a, uint32(aF-48)))
	if dR&2 != 0 {
		goto do
	}
	j3 = qo
dp:
	qp = Fn26659(m, dO+-64, j3, dQ)
	a = m.M
	if qp == 0 {
		x = dP
		goto u
	}
dq:
	j4 = -64
	dS = 1
	j5 = jY - dS
	if dS < j5 {
		dN = dN + j4
		aE = aE + j4
		jY = j5
		goto di
	}
	x = dS
u:
	j6 = x
dr:
	if j6 == 0 {
		goto a
	}
	j7 = 164
	dT = b + j7
	aG = c + j7
	j8 = 0
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(dT)+4)))
	if j9&1 != 0 {
		goto ds
	}
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+4)))
	if ka&1 != 0 {
		aH = j8
		goto N
	}
	qr = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	kb = base.I32_extend16_s(j9)
	if kb < 0 {
		goto dt
	}
	dU = kb >> 5
du:
	qs = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	dV = base.I32_extend16_s(ka)
	if dV < 0 {
		goto dv
	}
	kc = dV >> 5
dw:
	if dU != kc {
		aH = j8
		goto N
	}
	qt = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if dV&2 != 0 {
		goto dx
	}
	kd = qt
dy:
	qu = Fn26659(m, dT, kd, dU)
	a = m.M
	aH = base.B2i32(qu != 0)
N:
	if aH&1 == 0 {
		goto a
	}
	ke = *(*int32)(unsafe.Add(a, uint32(b)+228))
	kf = *(*int32)(unsafe.Add(a, uint32(c)+228))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+232))
	kg = 1
	if ke == kf {
		y = kg
		goto v
	}
	if dW <= 0 {
		y = kg
		goto v
	}
	dX = dW << 6
	dY = ke
	aI = kf
	kh = dW + 1
dz:
	dZ = dY + dX
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(dZ-60))))
	if ki&1 != 0 {
		goto dA
	}
	d0 = 0
	aJ = aI + dX
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(aJ-60))))
	if kj&1 != 0 {
		y = d0
		goto v
	}
	qw = *(*int32)(unsafe.Add(a, uint32(dZ-56)))
	kk = base.I32_extend16_s(ki)
	if kk < 0 {
		goto dB
	}
	d1 = kk >> 5
dC:
	qx = *(*int32)(unsafe.Add(a, uint32(aJ-56)))
	d2 = base.I32_extend16_s(kj)
	if d2 < 0 {
		goto dD
	}
	kl = d2 >> 5
dE:
	if d1 != kl {
		y = d0
		goto v
	}
	qy = *(*int32)(unsafe.Add(a, uint32(aJ-48)))
	if d2&2 != 0 {
		goto dF
	}
	km = qy
dG:
	qz = Fn26659(m, dZ+-64, km, d1)
	a = m.M
	if qz == 0 {
		y = d0
		goto v
	}
dH:
	kn = -64
	d3 = 1
	ko = kh - d3
	if d3 < ko {
		dY = dY + kn
		aI = aI + kn
		kh = ko
		goto dz
	}
	y = d3
v:
	kp = y
dI:
	if kp == 0 {
		goto a
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b)+236))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+236))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ks = 1
	if kq == kr {
		z = ks
		goto w
	}
	if d4 <= 0 {
		z = ks
		goto w
	}
	d5 = d4 << 6
	d6 = kq
	aK = kr
	kt = d4 + 1
dJ:
	d7 = d6 + d5
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(d7-60))))
	if ku&1 != 0 {
		goto dK
	}
	d8 = 0
	aL = aK + d5
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(aL-60))))
	if kv&1 != 0 {
		z = d8
		goto w
	}
	qB = *(*int32)(unsafe.Add(a, uint32(d7-56)))
	kw = base.I32_extend16_s(ku)
	if kw < 0 {
		goto dL
	}
	d9 = kw >> 5
dM:
	qC = *(*int32)(unsafe.Add(a, uint32(aL-56)))
	ea = base.I32_extend16_s(kv)
	if ea < 0 {
		goto dN
	}
	kx = ea >> 5
dO:
	if d9 != kx {
		z = d8
		goto w
	}
	qD = *(*int32)(unsafe.Add(a, uint32(aL-48)))
	if ea&2 != 0 {
		goto dP
	}
	ky = qD
dQ:
	qE = Fn26659(m, d7+-64, ky, d9)
	a = m.M
	if qE == 0 {
		z = d8
		goto w
	}
dR:
	kz = -64
	eb = 1
	kA = kt - eb
	if eb < kA {
		d6 = d6 + kz
		aK = aK + kz
		kt = kA
		goto dJ
	}
	z = eb
w:
	kB = z
dS:
	if kB == 0 {
		goto a
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b)+244))
	kD = *(*int32)(unsafe.Add(a, uint32(c)+244))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	kE = 1
	if kC == kD {
		A = kE
		goto x
	}
	if ec <= 0 {
		A = kE
		goto x
	}
	ed = ec << 6
	ee = kC
	aM = kD
	kF = ec + 1
dT:
	ef = ee + ed
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(ef-60))))
	if kG&1 != 0 {
		goto dU
	}
	eg = 0
	aN = aM + ed
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(aN-60))))
	if kH&1 != 0 {
		A = eg
		goto x
	}
	qG = *(*int32)(unsafe.Add(a, uint32(ef-56)))
	kI = base.I32_extend16_s(kG)
	if kI < 0 {
		goto dV
	}
	eh = kI >> 5
dW:
	qH = *(*int32)(unsafe.Add(a, uint32(aN-56)))
	ei = base.I32_extend16_s(kH)
	if ei < 0 {
		goto dX
	}
	kJ = ei >> 5
dY:
	if eh != kJ {
		A = eg
		goto x
	}
	qI = *(*int32)(unsafe.Add(a, uint32(aN-48)))
	if ei&2 != 0 {
		goto dZ
	}
	kK = qI
d0:
	qJ = Fn26659(m, ef+-64, kK, eh)
	a = m.M
	if qJ == 0 {
		A = eg
		goto x
	}
d1:
	kL = -64
	ej = 1
	kM = kF - ej
	if ej < kM {
		ee = ee + kL
		aM = aM + kL
		kF = kM
		goto dT
	}
	A = ej
x:
	kN = A
d2:
	if kN == 0 {
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	kP = *(*int32)(unsafe.Add(a, uint32(c)+252))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+256))
	kQ = 1
	if kO == kP {
		B = kQ
		goto y
	}
	if ek <= 0 {
		B = kQ
		goto y
	}
	el = ek << 6
	em = kO
	aO = kP
	kR = ek + 1
d3:
	en = em + el
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(en-60))))
	if kS&1 != 0 {
		goto d4
	}
	eo = 0
	aP = aO + el
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(aP-60))))
	if kT&1 != 0 {
		B = eo
		goto y
	}
	qL = *(*int32)(unsafe.Add(a, uint32(en-56)))
	kU = base.I32_extend16_s(kS)
	if kU < 0 {
		goto d5
	}
	ep = kU >> 5
d6:
	qM = *(*int32)(unsafe.Add(a, uint32(aP-56)))
	eq = base.I32_extend16_s(kT)
	if eq < 0 {
		goto d7
	}
	kV = eq >> 5
d8:
	if ep != kV {
		B = eo
		goto y
	}
	qN = *(*int32)(unsafe.Add(a, uint32(aP-48)))
	if eq&2 != 0 {
		goto d9
	}
	kW = qN
ea:
	qO = Fn26659(m, en+-64, kW, ep)
	a = m.M
	if qO == 0 {
		B = eo
		goto y
	}
eb:
	kX = -64
	er = 1
	kY = kR - er
	if er < kY {
		em = em + kX
		aO = aO + kX
		kR = kY
		goto d3
	}
	B = er
y:
	kZ = B
ec:
	if kZ == 0 {
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+260))
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	es = *(*int32)(unsafe.Add(a, uint32(b)+264))
	k2 = 1
	if k0 == k1 {
		C = k2
		goto z
	}
	if es <= 0 {
		C = k2
		goto z
	}
	et = es << 6
	eu = k0
	aQ = k1
	k3 = es + 1
ed:
	ev = eu + et
	k4 = int32(*(*uint16)(unsafe.Add(a, uint32(ev-60))))
	if k4&1 != 0 {
		goto ee
	}
	ew = 0
	aR = aQ + et
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(aR-60))))
	if k5&1 != 0 {
		C = ew
		goto z
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(ev-56)))
	k6 = base.I32_extend16_s(k4)
	if k6 < 0 {
		goto ef
	}
	ex = k6 >> 5
eg:
	qR = *(*int32)(unsafe.Add(a, uint32(aR-56)))
	ey = base.I32_extend16_s(k5)
	if ey < 0 {
		goto eh
	}
	k7 = ey >> 5
ei:
	if ex != k7 {
		C = ew
		goto z
	}
	qS = *(*int32)(unsafe.Add(a, uint32(aR-48)))
	if ey&2 != 0 {
		goto ej
	}
	k8 = qS
ek:
	qT = Fn26659(m, ev+-64, k8, ex)
	a = m.M
	if qT == 0 {
		C = ew
		goto z
	}
el:
	k9 = -64
	ez = 1
	la = k3 - ez
	if ez < la {
		eu = eu + k9
		aQ = aQ + k9
		k3 = la
		goto ed
	}
	C = ez
z:
	lb = C
em:
	if lb == 0 {
		goto a
	}
	lc = *(*int32)(unsafe.Add(a, uint32(b)+268))
	ld = *(*int32)(unsafe.Add(a, uint32(c)+268))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+272))
	le = 1
	if lc == ld {
		D = le
		goto A
	}
	if eA <= 0 {
		D = le
		goto A
	}
	eB = eA << 6
	eC = lc
	aS = ld
	lf = eA + 1
en:
	eD = eC + eB
	lg = int32(*(*uint16)(unsafe.Add(a, uint32(eD-60))))
	if lg&1 != 0 {
		goto eo
	}
	eE = 0
	aT = aS + eB
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(aT-60))))
	if lh&1 != 0 {
		D = eE
		goto A
	}
	qV = *(*int32)(unsafe.Add(a, uint32(eD-56)))
	li = base.I32_extend16_s(lg)
	if li < 0 {
		goto ep
	}
	eF = li >> 5
eq:
	qW = *(*int32)(unsafe.Add(a, uint32(aT-56)))
	eG = base.I32_extend16_s(lh)
	if eG < 0 {
		goto er
	}
	lj = eG >> 5
es:
	if eF != lj {
		D = eE
		goto A
	}
	qX = *(*int32)(unsafe.Add(a, uint32(aT-48)))
	if eG&2 != 0 {
		goto et
	}
	lk = qX
eu:
	qY = Fn26659(m, eD+-64, lk, eF)
	a = m.M
	if qY == 0 {
		D = eE
		goto A
	}
ev:
	ll = -64
	eH = 1
	lm = lf - eH
	if eH < lm {
		eC = eC + ll
		aS = aS + ll
		lf = lm
		goto en
	}
	D = eH
A:
	ln = D
ew:
	if ln == 0 {
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b)+276))
	lp = *(*int32)(unsafe.Add(a, uint32(c)+276))
	eI = *(*int32)(unsafe.Add(a, uint32(b)+280))
	lq = 1
	if lo == lp {
		E = lq
		goto B
	}
	if eI <= 0 {
		E = lq
		goto B
	}
	eJ = eI << 6
	eK = lo
	aU = lp
	lr = eI + 1
ex:
	eL = eK + eJ
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(eL-60))))
	if ls&1 != 0 {
		goto ey
	}
	eM = 0
	aV = aU + eJ
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(aV-60))))
	if lt&1 != 0 {
		E = eM
		goto B
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(eL-56)))
	lu = base.I32_extend16_s(ls)
	if lu < 0 {
		goto ez
	}
	eN = lu >> 5
eA:
	q1 = *(*int32)(unsafe.Add(a, uint32(aV-56)))
	eO = base.I32_extend16_s(lt)
	if eO < 0 {
		goto eB
	}
	lv = eO >> 5
eC:
	if eN != lv {
		E = eM
		goto B
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(aV-48)))
	if eO&2 != 0 {
		goto eD
	}
	lw = q2
eE:
	q3 = Fn26659(m, eL+-64, lw, eN)
	a = m.M
	if q3 == 0 {
		E = eM
		goto B
	}
eF:
	lx = -64
	eP = 1
	ly = lr - eP
	if eP < ly {
		eK = eK + lx
		aU = aU + lx
		lr = ly
		goto ex
	}
	E = eP
B:
	lz = E
eG:
	if lz == 0 {
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lB = *(*int32)(unsafe.Add(a, uint32(c)+284))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	lC = 1
	if lA == lB {
		F = lC
		goto C
	}
	if eQ <= 0 {
		F = lC
		goto C
	}
	eR = eQ << 6
	eS = lA
	aW = lB
	lD = eQ + 1
eH:
	eT = eS + eR
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(eT-60))))
	if lE&1 != 0 {
		goto eI
	}
	eU = 0
	aX = aW + eR
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(aX-60))))
	if lF&1 != 0 {
		F = eU
		goto C
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(eT-56)))
	lG = base.I32_extend16_s(lE)
	if lG < 0 {
		goto eJ
	}
	eV = lG >> 5
eK:
	q6 = *(*int32)(unsafe.Add(a, uint32(aX-56)))
	eW = base.I32_extend16_s(lF)
	if eW < 0 {
		goto eL
	}
	lH = eW >> 5
eM:
	if eV != lH {
		F = eU
		goto C
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(aX-48)))
	if eW&2 != 0 {
		goto eN
	}
	lI = q7
eO:
	q8 = Fn26659(m, eT+-64, lI, eV)
	a = m.M
	if q8 == 0 {
		F = eU
		goto C
	}
eP:
	lJ = -64
	eX = 1
	lK = lD - eX
	if eX < lK {
		eS = eS + lJ
		aW = aW + lJ
		lD = lK
		goto eH
	}
	F = eX
C:
	lL = F
eQ:
	if lL == 0 {
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	lN = *(*int32)(unsafe.Add(a, uint32(c)+292))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lO = 1
	if lM == lN {
		G = lO
		goto D
	}
	if eY <= 0 {
		G = lO
		goto D
	}
	eZ = eY << 6
	e0 = lM
	aY = lN
	lP = eY + 1
eR:
	e1 = e0 + eZ
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(e1-60))))
	if lQ&1 != 0 {
		goto eS
	}
	e2 = 0
	aZ = aY + eZ
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(aZ-60))))
	if lR&1 != 0 {
		G = e2
		goto D
	}
	ra = *(*int32)(unsafe.Add(a, uint32(e1-56)))
	lS = base.I32_extend16_s(lQ)
	if lS < 0 {
		goto eT
	}
	e3 = lS >> 5
eU:
	rb = *(*int32)(unsafe.Add(a, uint32(aZ-56)))
	e4 = base.I32_extend16_s(lR)
	if e4 < 0 {
		goto eV
	}
	lT = e4 >> 5
eW:
	if e3 != lT {
		G = e2
		goto D
	}
	rc = *(*int32)(unsafe.Add(a, uint32(aZ-48)))
	if e4&2 != 0 {
		goto eX
	}
	lU = rc
eY:
	rd = Fn26659(m, e1+-64, lU, e3)
	a = m.M
	if rd == 0 {
		G = e2
		goto D
	}
eZ:
	lV = -64
	e5 = 1
	lW = lP - e5
	if e5 < lW {
		e0 = e0 + lV
		aY = aY + lV
		lP = lW
		goto eR
	}
	G = e5
D:
	lX = G
e0:
	if lX == 0 {
		goto a
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+444))
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+444))
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	l2 = 1
	if lY == lZ {
		H = l2
		goto E
	}
	if e6 <= 0 {
		H = l2
		goto E
	}
	e7 = e6 << 6
	e8 = lY
	a0 = lZ
	l3 = e6 + 1
e1:
	e9 = e8 + e7
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(e9-60))))
	if l4&1 != 0 {
		goto e2
	}
	fa = 0
	a1 = a0 + e7
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(a1-60))))
	if l5&1 != 0 {
		H = fa
		goto E
	}
	rf = *(*int32)(unsafe.Add(a, uint32(e9-56)))
	l6 = base.I32_extend16_s(l4)
	if l6 < 0 {
		goto e3
	}
	fb = l6 >> 5
e4:
	rg = *(*int32)(unsafe.Add(a, uint32(a1-56)))
	fc = base.I32_extend16_s(l5)
	if fc < 0 {
		goto e5
	}
	l7 = fc >> 5
e6:
	if fb != l7 {
		H = fa
		goto E
	}
	rh = *(*int32)(unsafe.Add(a, uint32(a1-48)))
	if fc&2 != 0 {
		goto e7
	}
	l8 = rh
e8:
	ri = Fn26659(m, e9+-64, l8, fb)
	a = m.M
	if ri == 0 {
		H = fa
		goto E
	}
e9:
	l9 = -64
	fd = 1
	ma = l3 - fd
	if fd < ma {
		e8 = e8 + l9
		a0 = a0 + l9
		l3 = ma
		goto e1
	}
	H = fd
E:
	mb = H
fa:
	if mb == 0 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b)+452))
	md = *(*int32)(unsafe.Add(a, uint32(c)+452))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+456))
	me = 1
	if mc == md {
		I = me
		goto F
	}
	if fe <= 0 {
		I = me
		goto F
	}
	ff = fe << 6
	fg = mc
	a2 = md
	mf = fe + 1
fb:
	fh = fg + ff
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(fh-60))))
	if mg&1 != 0 {
		goto fc
	}
	fi = 0
	a3 = a2 + ff
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(a3-60))))
	if mh&1 != 0 {
		I = fi
		goto F
	}
	rk = *(*int32)(unsafe.Add(a, uint32(fh-56)))
	mi = base.I32_extend16_s(mg)
	if mi < 0 {
		goto fd
	}
	fj = mi >> 5
fe:
	rl = *(*int32)(unsafe.Add(a, uint32(a3-56)))
	fk = base.I32_extend16_s(mh)
	if fk < 0 {
		goto ff
	}
	mj = fk >> 5
fg:
	if fj != mj {
		I = fi
		goto F
	}
	rm = *(*int32)(unsafe.Add(a, uint32(a3-48)))
	if fk&2 != 0 {
		goto fh
	}
	mk = rm
fi:
	rn = Fn26659(m, fh+-64, mk, fj)
	a = m.M
	if rn == 0 {
		I = fi
		goto F
	}
fj:
	ml = -64
	fl = 1
	mm = mf - fl
	if fl < mm {
		fg = fg + ml
		a2 = a2 + ml
		mf = mm
		goto fb
	}
	I = fl
F:
	mn = I
fk:
	if mn == 0 {
		goto a
	}
	mo = *(*int32)(unsafe.Add(a, uint32(b)+460))
	mp = *(*int32)(unsafe.Add(a, uint32(c)+460))
	fm = *(*int32)(unsafe.Add(a, uint32(b)+464))
	mq = 1
	if mo == mp {
		J = mq
		goto G
	}
	if fm <= 0 {
		J = mq
		goto G
	}
	fn = fm << 6
	fo = mo
	a4 = mp
	mr = fm + 1
fl:
	fp = fo + fn
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(fp-60))))
	if ms&1 != 0 {
		goto fm
	}
	fq = 0
	a5 = a4 + fn
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(a5-60))))
	if mt&1 != 0 {
		J = fq
		goto G
	}
	rp = *(*int32)(unsafe.Add(a, uint32(fp-56)))
	mu = base.I32_extend16_s(ms)
	if mu < 0 {
		goto fn
	}
	fr = mu >> 5
fo:
	rq = *(*int32)(unsafe.Add(a, uint32(a5-56)))
	fs = base.I32_extend16_s(mt)
	if fs < 0 {
		goto fp
	}
	mv = fs >> 5
fq:
	if fr != mv {
		J = fq
		goto G
	}
	rr = *(*int32)(unsafe.Add(a, uint32(a5-48)))
	if fs&2 != 0 {
		goto fr
	}
	mw = rr
fs:
	rs = Fn26659(m, fp+-64, mw, fr)
	a = m.M
	if rs == 0 {
		J = fq
		goto G
	}
ft:
	mx = -64
	ft = 1
	my = mr - ft
	if ft < my {
		fo = fo + mx
		a4 = a4 + mx
		mr = my
		goto fl
	}
	J = ft
G:
	mz = J
fu:
	if mz == 0 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)+468))
	mB = *(*int32)(unsafe.Add(a, uint32(c)+468))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+472))
	mC = 1
	if mA == mB {
		K = mC
		goto H
	}
	if fu <= 0 {
		K = mC
		goto H
	}
	fv = fu << 6
	fw = mA
	a6 = mB
	mD = fu + 1
fv:
	fx = fw + fv
	mE = int32(*(*uint16)(unsafe.Add(a, uint32(fx-60))))
	if mE&1 != 0 {
		goto fw
	}
	fy = 0
	a7 = a6 + fv
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(a7-60))))
	if mF&1 != 0 {
		K = fy
		goto H
	}
	ru = *(*int32)(unsafe.Add(a, uint32(fx-56)))
	mG = base.I32_extend16_s(mE)
	if mG < 0 {
		goto fx
	}
	fz = mG >> 5
fy:
	rv = *(*int32)(unsafe.Add(a, uint32(a7-56)))
	fA = base.I32_extend16_s(mF)
	if fA < 0 {
		goto fz
	}
	mH = fA >> 5
fA:
	if fz != mH {
		K = fy
		goto H
	}
	rw = *(*int32)(unsafe.Add(a, uint32(a7-48)))
	if fA&2 != 0 {
		goto fB
	}
	mI = rw
fC:
	rx = Fn26659(m, fx+-64, mI, fz)
	a = m.M
	if rx == 0 {
		K = fy
		goto H
	}
fD:
	mJ = -64
	fB = 1
	mK = mD - fB
	if fB < mK {
		fw = fw + mJ
		a6 = a6 + mJ
		mD = mK
		goto fv
	}
	K = fB
H:
	mL = K
fE:
	if mL == 0 {
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b)+476))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+476))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+480))
	mO = 1
	if mM == mN {
		L = mO
		goto I
	}
	if fC <= 0 {
		L = mO
		goto I
	}
	fD = fC << 6
	fE = mM
	a8 = mN
	mP = fC + 1
fF:
	fF = fE + fD
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(fF-60))))
	if mQ&1 != 0 {
		goto fG
	}
	fG = 0
	a9 = a8 + fD
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(a9-60))))
	if mR&1 != 0 {
		L = fG
		goto I
	}
	rz = *(*int32)(unsafe.Add(a, uint32(fF-56)))
	mS = base.I32_extend16_s(mQ)
	if mS < 0 {
		goto fH
	}
	fH = mS >> 5
fI:
	rA = *(*int32)(unsafe.Add(a, uint32(a9-56)))
	fI = base.I32_extend16_s(mR)
	if fI < 0 {
		goto fJ
	}
	mT = fI >> 5
fK:
	if fH != mT {
		L = fG
		goto I
	}
	rB = *(*int32)(unsafe.Add(a, uint32(a9-48)))
	if fI&2 != 0 {
		goto fL
	}
	mU = rB
fM:
	rC = Fn26659(m, fF+-64, mU, fH)
	a = m.M
	if rC == 0 {
		L = fG
		goto I
	}
fN:
	mV = -64
	fJ = 1
	mW = mP - fJ
	if fJ < mW {
		fE = fE + mV
		a8 = a8 + mV
		mP = mW
		goto fF
	}
	L = fJ
I:
	mX = L
fO:
	if mX == 0 {
		goto a
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b)+484))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+484))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+480))
	m0 = 1
	if mY == mZ {
		N = m0
		goto J
	}
	if fK <= 0 {
		N = m0
		goto J
	}
	fL = fK << 6
	fM = mY
	ba = mZ
	m1 = fK + 1
fP:
	fN = fM + fL
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(fN-60))))
	if m2&1 != 0 {
		goto fQ
	}
	fO = 0
	bb = ba + fL
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(bb-60))))
	if m3&1 != 0 {
		N = fO
		goto J
	}
	rE = *(*int32)(unsafe.Add(a, uint32(fN-56)))
	m4 = base.I32_extend16_s(m2)
	if m4 < 0 {
		goto fR
	}
	fP = m4 >> 5
fS:
	rF = *(*int32)(unsafe.Add(a, uint32(bb-56)))
	fQ = base.I32_extend16_s(m3)
	if fQ < 0 {
		goto fT
	}
	m5 = fQ >> 5
fU:
	if fP != m5 {
		N = fO
		goto J
	}
	rG = *(*int32)(unsafe.Add(a, uint32(bb-48)))
	if fQ&2 != 0 {
		goto fV
	}
	m6 = rG
fW:
	rH = Fn26659(m, fN+-64, m6, fP)
	a = m.M
	if rH == 0 {
		N = fO
		goto J
	}
fX:
	m7 = -64
	fR = 1
	m8 = m1 - fR
	if fR < m8 {
		fM = fM + m7
		ba = ba + m7
		m1 = m8
		goto fP
	}
	N = fR
J:
	m9 = N
fY:
	if m9 == 0 {
		goto a
	}
	na = *(*int32)(unsafe.Add(a, uint32(c)+300))
	rI = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if rI == 0 {
		goto fZ
	}
	if na == 0 {
		goto a
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+308))
	rO = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if nj != rO {
		goto a
	}
	rP = *(*int32)(unsafe.Add(a, uint32(b)+312))
	rQ = *(*int32)(unsafe.Add(a, uint32(c)+312))
	if rP != rQ {
		goto a
	}
	if nj <= 0 {
		P = bj
		goto M
	}
	bc = 0
	fU = 1
f0:
	rR = *(*int32)(unsafe.Add(a, uint32(b)+300))
	nk = *(*int32)(unsafe.Add(a, uint32(rR+bc)))
	rS = *(*int32)(unsafe.Add(a, uint32(c)+300))
	nl = *(*int32)(unsafe.Add(a, uint32(rS+bc)))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+312))
	nm = 1
	if nk == nl {
		O = nm
		goto K
	}
	if fV <= 0 {
		O = nm
		goto K
	}
	fW = fV << 6
	fX = nk
	bd = nl
	nn = fV + 1
f1:
	fY = fX + fW
	no = int32(*(*uint16)(unsafe.Add(a, uint32(fY-60))))
	if no&1 != 0 {
		goto f2
	}
	fZ = 0
	be = bd + fW
	np = int32(*(*uint16)(unsafe.Add(a, uint32(be-60))))
	if np&1 != 0 {
		O = fZ
		goto K
	}
	rU = *(*int32)(unsafe.Add(a, uint32(fY-56)))
	nq = base.I32_extend16_s(no)
	if nq < 0 {
		goto f3
	}
	f0 = nq >> 5
f4:
	rV = *(*int32)(unsafe.Add(a, uint32(be-56)))
	f1 = base.I32_extend16_s(np)
	if f1 < 0 {
		goto f5
	}
	nr = f1 >> 5
f6:
	if f0 != nr {
		O = fZ
		goto K
	}
	rW = *(*int32)(unsafe.Add(a, uint32(be-48)))
	if f1&2 != 0 {
		goto f7
	}
	ns = rW
f8:
	rX = Fn26659(m, fY+-64, ns, f0)
	a = m.M
	if rX == 0 {
		O = fZ
		goto K
	}
f9:
	nt = -64
	f2 = 1
	nu = nn - f2
	if f2 < nu {
		fX = fX + nt
		bd = bd + nt
		nn = nu
		goto f1
	}
	O = f2
K:
	bf = O
ga:
	if bf == 0 {
		P = bf
		goto M
	}
	rY = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if fU < rY {
		bc = bc + 4
		fU = fU + 1
		goto f0
	}
	P = bf
M:
	nv = P
gb:
	if nv == 0 {
		goto gc
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+352)))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+352)))
	if rZ != r0 {
		Q = 0
		goto L
	}
	r7 = *(*float64)(unsafe.Add(a, uint32(l0)+328))
	r8 = *(*float64)(unsafe.Add(a, uint32(l1)+328))
	Q = base.F64_eq(r7, r8)
L:
	return Q
Q:
	return 0
R:
	return 0
S:
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+96)))
	if ny&1 != 0 {
		goto ab
	}
	return 0
T:
	bh = nz
	goto U
V:
	f6 = nA
	goto W
X:
	f8 = l1 + 98
	goto Y
Z:
	f9 = l0 + 98
	goto aa
ac:
	return 0
ad:
	return 0
a:
	nv = 0
	goto gb
af:
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(S+bk-60))))
	if oO&1 != 0 {
		goto am
	}
	gp = 0
	goto an
ag:
	bo = oP
	goto ah
ai:
	gk = oQ
	goto aj
ak:
	gl = T - 58
	goto al
ap:
	oT = int32(*(*uint16)(unsafe.Add(a, uint32(U+bs-60))))
	if oT&1 != 0 {
		goto aw
	}
	gB = 0
	goto ax
aq:
	bw = oU
	goto ar
as:
	gx = oV
	goto at
au:
	gy = V - 58
	goto av
az:
	oY = int32(*(*uint16)(unsafe.Add(a, uint32(W+bA-60))))
	if oY&1 != 0 {
		goto aG
	}
	gN = 0
	goto aH
aA:
	bE = oZ
	goto aB
aC:
	gJ = o0
	goto aD
aE:
	gK = X - 58
	goto aF
aJ:
	o3 = int32(*(*uint16)(unsafe.Add(a, uint32(Y+bI-60))))
	if o3&1 != 0 {
		goto aQ
	}
	gZ = 0
	goto aR
aK:
	bM = o4
	goto aL
aM:
	gV = o5
	goto aN
aO:
	gW = Z - 58
	goto aP
aT:
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(aa+bQ-60))))
	if o8&1 != 0 {
		goto a0
	}
	hb = 0
	goto a1
aU:
	bU = o9
	goto aV
aW:
	g7 = pa
	goto aX
aY:
	g8 = ab - 58
	goto aZ
a3:
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(ac+bY-60))))
	if pd&1 != 0 {
		goto ba
	}
	hn = 0
	goto bb
a4:
	b2 = pe
	goto a5
a6:
	hj = pf
	goto a7
a8:
	hk = ad - 58
	goto a9
bd:
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(ae+b6-60))))
	if pi&1 != 0 {
		goto bk
	}
	hz = 0
	goto bl
be:
	ca = pj
	goto bf
bg:
	hv = pk
	goto bh
bi:
	hw = af - 58
	goto bj
bn:
	pn = int32(*(*uint16)(unsafe.Add(a, uint32(ag+ce-60))))
	if pn&1 != 0 {
		goto bu
	}
	hL = 0
	goto bv
bo:
	ci = po
	goto bp
bq:
	hH = pp
	goto br
bs:
	hI = ah - 58
	goto bt
bx:
	ps = int32(*(*uint16)(unsafe.Add(a, uint32(ai+cm-60))))
	if ps&1 != 0 {
		goto bE
	}
	hX = 0
	goto bF
by:
	cq = pt
	goto bz
bA:
	hT = pu
	goto bB
bC:
	hU = aj - 58
	goto bD
bH:
	px = int32(*(*uint16)(unsafe.Add(a, uint32(ak+cu-60))))
	if px&1 != 0 {
		goto bO
	}
	h9 = 0
	goto bP
bI:
	cy = py
	goto bJ
bK:
	h5 = pz
	goto bL
bM:
	h6 = al - 58
	goto bN
bR:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(am+cC-60))))
	if pC&1 != 0 {
		goto bY
	}
	im = 0
	goto bZ
bS:
	cG = pD
	goto bT
bU:
	ii = pE
	goto bV
bW:
	ij = an - 58
	goto bX
b1:
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(ao+cK-60))))
	if pH&1 != 0 {
		goto b8
	}
	iy = 0
	goto b9
b2:
	cO = pI
	goto b3
b4:
	iu = pJ
	goto b5
b6:
	iv = ap - 58
	goto b7
cb:
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(aq+cS-60))))
	if pM&1 != 0 {
		goto ci
	}
	iK = 0
	goto cj
cc:
	cW = pN
	goto cd
ce:
	iG = pO
	goto cf
cg:
	iH = ar - 58
	goto ch
cl:
	pR = int32(*(*uint16)(unsafe.Add(a, uint32(as+c0-60))))
	if pR&1 != 0 {
		goto cs
	}
	iW = 0
	goto ct
cm:
	c4 = pS
	goto cn
co:
	iS = pT
	goto cp
cq:
	iT = at - 58
	goto cr
cv:
	pW = int32(*(*uint16)(unsafe.Add(a, uint32(au+c8-60))))
	if pW&1 != 0 {
		goto cC
	}
	i8 = 0
	goto cD
cw:
	dc = pX
	goto cx
cy:
	i4 = pY
	goto cz
cA:
	i5 = av - 58
	goto cB
cF:
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(aw+dg-60))))
	if p1&1 != 0 {
		goto cM
	}
	jk = 0
	goto cN
cG:
	dk = p2
	goto cH
cI:
	jg = p3
	goto cJ
cK:
	jh = ax - 58
	goto cL
cP:
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(ay+do-60))))
	if p6&1 != 0 {
		goto cW
	}
	jw = 0
	goto cX
cQ:
	ds = p7
	goto cR
cS:
	js = p8
	goto cT
cU:
	jt = az - 58
	goto cV
cZ:
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(aA+dw-60))))
	if qb&1 != 0 {
		goto c6
	}
	jI = 0
	goto c7
c0:
	dA = qc
	goto c1
c2:
	jE = qd
	goto c3
c4:
	jF = aB - 58
	goto c5
c9:
	qg = int32(*(*uint16)(unsafe.Add(a, uint32(aC+dE-60))))
	if qg&1 != 0 {
		goto dg
	}
	jU = 0
	goto dh
da:
	dI = qh
	goto db
dc:
	jQ = qi
	goto dd
de:
	jR = aD - 58
	goto df
dj:
	ql = int32(*(*uint16)(unsafe.Add(a, uint32(aE+dM-60))))
	if ql&1 != 0 {
		goto dq
	}
	j6 = 0
	goto dr
dk:
	dQ = qm
	goto dl
dm:
	j2 = qn
	goto dn
do:
	j3 = aF - 58
	goto dp
ds:
	qq = int32(*(*uint16)(unsafe.Add(a, uint32(aG)+4)))
	aH = qq
	goto N
dt:
	dU = qr
	goto du
dv:
	kc = qs
	goto dw
dx:
	kd = c + 170
	goto dy
dA:
	qv = int32(*(*uint16)(unsafe.Add(a, uint32(aI+dX-60))))
	if qv&1 != 0 {
		goto dH
	}
	kp = 0
	goto dI
dB:
	d1 = qw
	goto dC
dD:
	kl = qx
	goto dE
dF:
	km = aJ - 58
	goto dG
dK:
	qA = int32(*(*uint16)(unsafe.Add(a, uint32(aK+d5-60))))
	if qA&1 != 0 {
		goto dR
	}
	kB = 0
	goto dS
dL:
	d9 = qB
	goto dM
dN:
	kx = qC
	goto dO
dP:
	ky = aL - 58
	goto dQ
dU:
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(aM+ed-60))))
	if qF&1 != 0 {
		goto d1
	}
	kN = 0
	goto d2
dV:
	eh = qG
	goto dW
dX:
	kJ = qH
	goto dY
dZ:
	kK = aN - 58
	goto d0
d4:
	qK = int32(*(*uint16)(unsafe.Add(a, uint32(aO+el-60))))
	if qK&1 != 0 {
		goto eb
	}
	kZ = 0
	goto ec
d5:
	ep = qL
	goto d6
d7:
	kV = qM
	goto d8
d9:
	kW = aP - 58
	goto ea
ee:
	qP = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+et-60))))
	if qP&1 != 0 {
		goto el
	}
	lb = 0
	goto em
ef:
	ex = qQ
	goto eg
eh:
	k7 = qR
	goto ei
ej:
	k8 = aR - 58
	goto ek
eo:
	qU = int32(*(*uint16)(unsafe.Add(a, uint32(aS+eB-60))))
	if qU&1 != 0 {
		goto ev
	}
	ln = 0
	goto ew
ep:
	eF = qV
	goto eq
er:
	lj = qW
	goto es
et:
	lk = aT - 58
	goto eu
ey:
	qZ = int32(*(*uint16)(unsafe.Add(a, uint32(aU+eJ-60))))
	if qZ&1 != 0 {
		goto eF
	}
	lz = 0
	goto eG
ez:
	eN = q0
	goto eA
eB:
	lv = q1
	goto eC
eD:
	lw = aV - 58
	goto eE
eI:
	q4 = int32(*(*uint16)(unsafe.Add(a, uint32(aW+eR-60))))
	if q4&1 != 0 {
		goto eP
	}
	lL = 0
	goto eQ
eJ:
	eV = q5
	goto eK
eL:
	lH = q6
	goto eM
eN:
	lI = aX - 58
	goto eO
eS:
	q9 = int32(*(*uint16)(unsafe.Add(a, uint32(aY+eZ-60))))
	if q9&1 != 0 {
		goto eZ
	}
	lX = 0
	goto e0
eT:
	e3 = ra
	goto eU
eV:
	lT = rb
	goto eW
eX:
	lU = aZ - 58
	goto eY
e2:
	re = int32(*(*uint16)(unsafe.Add(a, uint32(a0+e7-60))))
	if re&1 != 0 {
		goto e9
	}
	mb = 0
	goto fa
e3:
	fb = rf
	goto e4
e5:
	l7 = rg
	goto e6
e7:
	l8 = a1 - 58
	goto e8
fc:
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(a2+ff-60))))
	if rj&1 != 0 {
		goto fj
	}
	mn = 0
	goto fk
fd:
	fj = rk
	goto fe
ff:
	mj = rl
	goto fg
fh:
	mk = a3 - 58
	goto fi
fm:
	ro = int32(*(*uint16)(unsafe.Add(a, uint32(a4+fn-60))))
	if ro&1 != 0 {
		goto ft
	}
	mz = 0
	goto fu
fn:
	fr = rp
	goto fo
fp:
	mv = rq
	goto fq
fr:
	mw = a5 - 58
	goto fs
fw:
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(a6+fv-60))))
	if rt&1 != 0 {
		goto fD
	}
	mL = 0
	goto fE
fx:
	fz = ru
	goto fy
fz:
	mH = rv
	goto fA
fB:
	mI = a7 - 58
	goto fC
fG:
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(a8+fD-60))))
	if ry&1 != 0 {
		goto fN
	}
	mX = 0
	goto fO
fH:
	fH = rz
	goto fI
fJ:
	mT = rA
	goto fK
fL:
	mU = a9 - 58
	goto fM
fQ:
	rD = int32(*(*uint16)(unsafe.Add(a, uint32(ba+fL-60))))
	if rD&1 != 0 {
		goto fX
	}
	m9 = 0
	goto fY
fR:
	fP = rE
	goto fS
fT:
	m5 = rF
	goto fU
fV:
	m6 = bb - 58
	goto fW
fZ:
	if na != 0 {
		goto a
	}
	nb = 316
	nc = b + nb
	nd = c + nb
	ne = 9355702
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(nd)+4)))
	switch rJ {
	case 0:
		fS = ne
		goto O
	case 1:
		goto gd
	case 2:
		goto ge
	default:
	}
gf:
	base.Wasm_trap_unreachable()
	for {
	}
gg:
	if rN == 0 {
		P = bj
		goto M
	}
	goto a
P:
	rN = Fn27948(m, fS, fT)
	a = m.M
	goto gg
gh:
	fT = b + 335
	goto P
O:
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(nc)+4)))
	switch rL {
	case 0:
		fT = ne
		goto P
	case 1:
		goto gh
	case 2:
		goto gi
	default:
		goto gf
	}
gd:
	fS = c + 335
	goto O
ge:
	rK = *(*int32)(unsafe.Add(a, uint32(nd)+28))
	nf = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	if nf != 0 {
		goto gj
	}
	ng = 9355702
gk:
	fS = ng
	goto O
gj:
	ng = nf
	goto gk
gi:
	rM = *(*int32)(unsafe.Add(a, uint32(nc)+28))
	nh = *(*int32)(unsafe.Add(a, uint32(rM)+4))
	if nh != 0 {
		goto gl
	}
	ni = 9355702
gm:
	fT = ni
	goto P
gl:
	ni = nh
	goto gm
f2:
	rT = int32(*(*uint16)(unsafe.Add(a, uint32(bd+fW-60))))
	if rT&1 != 0 {
		goto f9
	}
	bf = 0
	goto ga
f3:
	f0 = rU
	goto f4
f5:
	nr = rV
	goto f6
f7:
	ns = be - 58
	goto f8
gc:
	return 0
}
func Fn24976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aH, bv, b, bw, bx, by, bz, bA, z, aI, bB, aJ, A, aK, ai, bC int32
	var bD, O, bE, aL, aj, bF, bG, B, P, aM, ak, aN, bH, aO, bI, bJ int32
	var aP, aQ, aR, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var C, aS, bX, aT, D, aU, al, bY, bZ, Q, b0, aV, am, b1, b2, E int32
	var R, aW, an, aX, b3, aY, b4, b5, aZ, a0, j, F, b6, b7, b8, b9 int32
	var ca, d, k, cb, S, cc, cd, ce, cf, cg, r, T, a1, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, e, l, cr, U, cs, ct, cu, cv, cw int32
	var s, V, a2, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, f, n, cH int32
	var W, cI, cJ, cK, cL, cM, t, X, a3, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, cW, g, o, cX, Y, cY, cZ, c0, c1, c2, u, Z, a4, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, h, p, dd, aa, de, df, dg int32
	var dh, di, v, ab, a5, dj, dk, dl, dm, dn, G, ao, do, a6, H, a7 int32
	var ap, dp, dq, ac, dr, aq, ds, dt, I, ad, a8, ar, a9, du, ba, dv int32
	var dw, bb, as, ae, dx, dy, dz, dA, bc, i, w, dB, x, at, dC, bd int32
	var au, be, bf, dD, dE, dF, dG, dH, y, dI, bg, dJ, c, bh, J, dK int32
	var dL, dM, dN, av, dO, dP, dQ, dR, aw, dS, dT, dU, dV, dW, dX, bi int32
	var dY, dZ, ax, bj, d0, ay, bk, az, bl, d1, d2, d3, d4, aA, bm, bn int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, bo, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, af, en, eo, ep, eq, er, es, et, eu, ev, ew, K, q int32
	var aB, ex, bp, L, bq, aC, ey, ez, ag, eA, aD, eB, eC, N, ah, br int32
	var aE, bs, eD, bt, eE, eF, bu, aF int32
	var aG, eG int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ci, ck, cy, cA, cO, cQ, c4, c6, dk, dm, dY, d1, en, ep, er, et
	_ = ev
	aH = 0
	bv = m.G0
	b = bv - 544
	m.G0 = b
	bw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aH < bw {
		goto c
	}
	bx = Fn27948(m, l1, 8507067)
	a = m.M
	if bx != 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+44))
	m.T0[bz].(func(*base.Module, int32, int32, int32))(m, b+516, l2, l4)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	z = b + 516
	aI = 0
	bB = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bB <= aI {
		aQ = aI
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ != 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aL = 0
	aj = *(*int32)(unsafe.Add(a, uint32(bE+aL)))
	if aL <= aj {
		goto J
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)+12))
	B = O
	P = bG + aj&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(b+512))) = P
	aM = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if aM != 0 {
		goto K
	}
	bI = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+0)))
	aP = bJ
L:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aP
	aQ = 1
H:
	if aQ == 0 {
		goto c
	}
	aR = aH
M:
	bK = *(*int32)(unsafe.Add(a, uint32(l2)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+44))
	m.T0[bL].(func(*base.Module, int32, int32, int32))(m, b+488, l2, l4)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+424)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 24307284
	Fn26629(m, b+420)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+360)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 24307284
	Fn26629(m, b+356)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+296)) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 24307284
	Fn26629(m, b+292)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+232)) = uint16(bT)
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 24307284
	Fn26629(m, b+228)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+168)) = uint16(bV)
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 24307284
	Fn26629(m, b+164)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	C = b + 488
	aS = 0
	bX = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bX <= aS {
		a0 = aS
		goto N
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if aT != 0 {
		goto O
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aV = 0
	am = *(*int32)(unsafe.Add(a, uint32(b0+aV)))
	if aV <= am {
		goto P
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	E = Q
	R = b2 + am&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+484))) = R
	aW = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if aW != 0 {
		goto Q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+0)))
	aZ = b5
R:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aZ
	a0 = 1
N:
	if a0 != 0 {
		goto S
	}
T:
	ae = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ae < dx {
		af = ae
		goto f
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if dy&1 == 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	af = ae
f:
	en = Fn26647(m, b+164)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = Fn26647(m, b+228)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = Fn26647(m, b+292)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = Fn26647(m, b+356)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = Fn26647(m, b+420)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if af == 0 {
		goto c
	}
	K = b + 516
	q = aR + 1
	aB = 0
	if q < aB {
		aF = aB
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if ex <= q {
		aF = aB
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if bp != 0 {
		goto W
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(eA+q<<2)))
	if 0 <= aD {
		goto X
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	N = ag
	ah = eC + aD&2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b+512))) = ah
	br = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if br != 0 {
		goto Y
	}
	eE = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(eE+q<<2)))
	bu = eF
Z:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bu
	aF = 1
o:
	if aF != 0 {
		aR = q
		goto M
	}
c:
	m.G0 = b + 544
	return
G:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
a:
	return
I:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+0))))
	if !(ai < aK) {
		bD = *(*int32)(unsafe.Add(a, uint32(A)+12))
		B = A
		P = bD + ai - aK
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = A
	P = bC + ai
	goto d
J:
	bF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	B = O
	P = bF + aj
	goto d
K:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aM+0))))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if aN <= ak {
		goto aa
	}
	aO = ak
ab:
	aP = aO | 1610612736
	goto L
aa:
	bH = *(*int32)(unsafe.Add(a, uint32(B)+28))
	aO = bH + (ak - aN)
	goto ab
O:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(D)+20))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(aT+0))))
	if !(al < aU) {
		bZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
		E = D
		R = bZ + al - aU
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = D
	R = bY + al
	goto e
P:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	E = Q
	R = b1 + am
	goto e
Q:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(aW+0))))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if aX <= an {
		goto ac
	}
	aY = an
ad:
	aZ = aY | 1610612736
	goto R
ac:
	b3 = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aY = b3 + (an - aX)
	goto ad
S:
	j = 1
ae:
	F = *(*int32)(unsafe.Add(a, uint32(b)+484))
	b6 = Fn27948(m, F, 8485566)
	a = m.M
	if b6 == 0 {
		goto af
	}
	cm = Fn27948(m, F, 8584823)
	a = m.M
	if cm == 0 {
		goto ag
	}
	cC = Fn27948(m, F, 8480698)
	a = m.M
	if cC == 0 {
		goto ah
	}
	cS = Fn27948(m, F, 8718373)
	a = m.M
	if cS == 0 {
		goto ai
	}
	c8 = Fn27948(m, F, 8528547)
	a = m.M
	if c8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = db
	h = b + 100
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dd = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(dd)
	*(*int32)(unsafe.Add(a, uint32(h))) = 24307284
	aa = *(*int32)(unsafe.Add(a, uint32(b+540)))
	if aa == 0 {
		goto aj
	}
	if p < -1 {
		goto h
	}
	if 0&base.B2i32(p == -1) != 0 {
		goto h
	}
	if p == -1 {
		goto ak
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(aa+p<<1))))
	if df != 0 {
		goto h
	}
	v = p
	ab = 8
p:
	if v <= 1023 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	a5 = ab | -32
am:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v + 1
q:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dj
	dk = Fn26655(m, b+164, h)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = Fn26647(m, h)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
b:
	G = b + 488
	ao = 0
	if j < ao {
		as = ao
		goto r
	}
	do = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if do <= j {
		as = ao
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a6 != 0 {
		goto an
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(dr+j<<2)))
	if 0 <= aq {
		goto ao
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	I = ac
	ad = dt + aq&2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b+484))) = ad
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if a8 != 0 {
		goto ap
	}
	dv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+j<<2)))
	bb = dw
aq:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bb
	as = 1
r:
	if as != 0 {
		j = j + 1
		goto ae
	}
	goto T
af:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	b9 = m.T0[b8].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = b9
	d = b + 100
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cb = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cb)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	S = *(*int32)(unsafe.Add(a, uint32(b+540)))
	if S == 0 {
		goto ar
	}
	if k < -1 {
		goto j
	}
	if 0&base.B2i32(k == -1) != 0 {
		goto j
	}
	if k == -1 {
		goto as
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(S+k<<1))))
	if cd != 0 {
		goto j
	}
	r = k
	T = 8
s:
	if r <= 1023 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	a1 = T | -32
au:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a1)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 1
t:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ch
	ci = Fn26655(m, b+420, d)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn26647(m, d)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
ar:
	cc = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(cc)
	goto t
as:
	if k != -1 {
		r = k
		T = 8
		goto s
	}
	cf = Fn26892(m, S)
	a = m.M
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	r = cf
	T = cg
	goto s
j:
	ce = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ce)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto t
at:
	a1 = T&31 | r<<5
	goto au
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l2)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	cp = m.T0[co].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cp
	e = b + 100
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cr = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cr)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	U = *(*int32)(unsafe.Add(a, uint32(b+540)))
	if U == 0 {
		goto av
	}
	if l < -1 {
		goto k
	}
	if 0&base.B2i32(l == -1) != 0 {
		goto k
	}
	if l == -1 {
		goto aw
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(U+l<<1))))
	if ct != 0 {
		goto k
	}
	s = l
	V = 8
u:
	if s <= 1023 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	a2 = V | -32
ay:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(a2)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s + 1
v:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cx
	cy = Fn26655(m, b+356, e)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = Fn26647(m, e)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto b
av:
	cs = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cs)
	goto v
aw:
	if l != -1 {
		s = l
		V = 8
		goto u
	}
	cv = Fn26892(m, U)
	a = m.M
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	s = cv
	V = cw
	goto u
k:
	cu = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(cu)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto v
ax:
	a2 = V&31 | s<<5
	goto ay
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(l2)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	cF = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cF
	f = b + 100
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cH = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cH)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	W = *(*int32)(unsafe.Add(a, uint32(b+540)))
	if W == 0 {
		goto az
	}
	if n < -1 {
		goto l
	}
	if 0&base.B2i32(n == -1) != 0 {
		goto l
	}
	if n == -1 {
		goto aA
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(W+n<<1))))
	if cJ != 0 {
		goto l
	}
	t = n
	X = 8
w:
	if t <= 1023 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	a3 = X | -32
aC:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = t + 1
x:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	cO = Fn26655(m, b+292, f)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = Fn26647(m, f)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto b
az:
	cI = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cI)
	goto x
aA:
	if n != -1 {
		t = n
		X = 8
		goto w
	}
	cL = Fn26892(m, W)
	a = m.M
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	t = cL
	X = cM
	goto w
l:
	cK = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(cK)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto x
aB:
	a3 = X&31 | t<<5
	goto aC
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(l2)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	cV = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+44, l4)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cV
	g = b + 100
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cX = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(g))) = 24307284
	Y = *(*int32)(unsafe.Add(a, uint32(b+540)))
	if Y == 0 {
		goto aD
	}
	if o < -1 {
		goto m
	}
	if 0&base.B2i32(o == -1) != 0 {
		goto m
	}
	if o == -1 {
		goto aE
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(Y+o<<1))))
	if cZ != 0 {
		goto m
	}
	u = o
	Z = 8
y:
	if u <= 1023 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	a4 = Z | -32
aG:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Y
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u + 1
z:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+540))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c3
	c4 = Fn26655(m, b+228, g)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = Fn26647(m, g)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto b
aD:
	cY = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(cY)
	goto z
aE:
	if o != -1 {
		u = o
		Z = 8
		goto y
	}
	c1 = Fn26892(m, Y)
	a = m.M
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	u = c1
	Z = c2
	goto y
m:
	c0 = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(c0)
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	goto z
aF:
	a4 = Z&31 | u<<5
	goto aG
aj:
	de = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(de)
	goto q
ak:
	if p != -1 {
		v = p
		ab = 8
		goto p
	}
	dh = Fn26892(m, aa)
	a = m.M
	di = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	v = dh
	ab = di
	goto p
h:
	dg = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(dg)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	goto q
al:
	a5 = ab&31 | v<<5
	goto am
an:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(a6+j<<1))))
	if !(ap < a7) {
		dq = *(*int32)(unsafe.Add(a, uint32(H)+12))
		I = H
		ad = dq + ap - a7
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = H
	ad = dp + ap
	goto i
ao:
	ds = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	I = ac
	ad = ds + aq
	goto i
ap:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(a8+j<<1))))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if a9 <= ar {
		goto aH
	}
	ba = ar
aI:
	bb = ba | 1610612736
	goto aq
aH:
	du = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ba = du + (ar - a9)
	goto aI
A:
	bc = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == dB {
		goto aJ
	}
aK:
	y = Fn25405(m, 28)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if y != 0 {
		goto aL
	}
aM:
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bg + 1
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(dJ+bg<<2))) = y
	c = y
B:
	if c == 0 {
		goto aN
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+512))
	J = Fn27955(m, bh)
	a = m.M
	if J == 0 {
		goto aO
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn24872(m, dM)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	av = Fn25405(m, J+1)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = av
	if av != 0 {
		goto aP
	}
aQ:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+512))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if dQ != 0 {
		goto C
	}
D:
	Fn25455(m, b+420, c+8, l4)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dW {
		goto n
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if dX&1 != 0 {
		goto n
	}
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 53
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(bi)
	dY = Fn25403(m, b+44, b+356, l4)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 109
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(ax)
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ax < bj {
		goto aR
	}
aS:
	Fn25392(m, b+44, b+100)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if d6 != 0 {
		goto aT
	}
aU:
	d9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < d9 {
		goto E
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eb
	eG = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eG
	Fn24767(m, c+12, b+8)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bo = 0
	ee = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if base.B2i32(ed == bo)^base.B2i32(ee != bo) != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
E:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	if ef == 0 {
		goto n
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn25407(m, eg)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
n:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+296)))
	if ei&1 == 0 {
		goto aV
	}
aW:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	if ek&1 == 0 {
		goto aX
	}
aY:
	Fn25455(m, b+164, c+24, l4)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	af = 1
	goto f
U:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if dz&1 == 0 {
		goto A
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	if dA&1 == 0 {
		goto A
	}
	goto V
aJ:
	if w == 8 {
		goto aZ
	}
	x = w << 1
a0:
	if x <= 0 {
		c = bc
		goto B
	}
	at = Fn25405(m, x<<2)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if at == 0 {
		c = bc
		goto B
	}
	if w <= 0 {
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if w < bd {
		goto a1
	}
	au = bd
a2:
	if au < x {
		goto a3
	}
	be = x
a4:
	bf = be << 2
	if bf == 0 {
		goto F
	}
	dD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	base.MemoryCopy(m, at, dD, bf)
F:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+12)))
	if dE != 0 {
		goto a5
	}
a6:
	dH = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = at
	goto aK
aZ:
	x = 32
	goto a0
a1:
	au = w
	goto a2
a3:
	be = au
	goto a4
a5:
	dF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn25407(m, dF)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto a6
aL:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = aG
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = aG
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = aG
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	af = ae
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto D
aP:
	if J != 0 {
		goto a7
	}
a8:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(dR+J))) = uint8(aw)
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+512))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if base.B2i32(dS == aw)^base.B2i32(dU != aw) != 0 {
		goto D
	}
	goto C
aO:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn24872(m, dK)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto aQ
a7:
	base.MemoryCopy(m, av, bh, J)
	goto a8
aR:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ay = 0
	bk = bj
	az = d0
a9:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(ay+az))))
	if bl != 32 {
		goto ba
	}
	aA = bk
	bm = az
bb:
	bn = ay + 1
	if bn < aA {
		ay = bn
		bk = aA
		az = bm
		goto a9
	}
	goto aS
ba:
	d1 = Fn25400(m, b+100, bl, l4)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aA = d4
	bm = d3
	goto bb
aT:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn25407(m, d7)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto aU
aV:
	Fn25455(m, b+292, c+16, l4)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto aW
aX:
	Fn25455(m, b+228, c+20, l4)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto aY
W:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+20))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(bp+q<<1))))
	if !(aC < bq) {
		ez = *(*int32)(unsafe.Add(a, uint32(L)+12))
		N = L
		ah = ez + aC - bq
		goto g
	}
	ey = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = L
	ah = ey + aC
	goto g
X:
	eB = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	N = ag
	ah = eB + aD
	goto g
Y:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(br+q<<1))))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+32))
	if bs <= aE {
		goto bc
	}
	bt = aE
bd:
	bu = bt | 1610612736
	goto Z
bc:
	eD = *(*int32)(unsafe.Add(a, uint32(N)+28))
	bt = eD + (aE - bs)
	goto bd
}
func Fn24977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bu, c4, k, c5, c6, c7, c8, c9, C, bv, da, bw, D, bx, aD, db int32
	var dc, ae, dd, by, aE, de, df, E, af, bz, aF, bA, dg, bB, dh, di int32
	var bC, bD, ag, c, e, b, dj, bE, dk, dl, dm, F, bF, dn, bG, G int32
	var bH, aG, do, dp, ah, dq, bI, aH, dr, ds, H, ai, bJ, aI, bK, dt int32
	var bL, du, dv, bM, bN, bO, dw, dx, dy, I, bP, dz, bQ, J, bR, aJ int32
	var dA, dB, aj, dC, bS, aK, dD, dE, K, ak, bT, aL, bU, dF, bV, dG int32
	var dH, bW, bX, bY, dI, dJ, dK, dL, dM, f, dN, dO, bZ, dP, L, v int32
	var dQ, w, aM, dR, b0, aN, b1, b2, dS, dT, dU, dV, dW, d, dX, al int32
	var aO, dY, am, aP, dZ, an, aQ, d0, n, d1, d2, aR, d3, d4, d5, d6 int32
	var d7, d8, b3, d9, aS, ea, b4, b5, eb, b6, aT, ec, aU, ed, b7, ee int32
	var ef, b8, eg, eh, ei, aV, aW, b9, ej, ca, aX, cb, cc, ek, cd, el int32
	var em, ce, cf, cg, ch, g, x, en, y, aY, eo, ci, aZ, cj, ck, ep int32
	var eq, er, es, et, p, eu, ev, cl, ew, z, ex, ey, ez, eA, N, cm int32
	var eB, cn, O, co, a0, eC, eD, ao, eE, cp, a1, eF, eG, P, ap, cq int32
	var a2, cr, eH, cs, eI, eJ, ct, cu, o, a3, eK, eL, eM, eN, eO, h int32
	var q, eP, aq, eQ, eR, eS, eT, eU, A, ar, cv, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, cw, e4, e5, i, a4, as, a5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, ff, fg, fh, fi, j, r, fj, at, fk, fl, fm, fn int32
	var fo, B, au, cx, fp, fq, fr, fs, ft, Q, a6, fu, cy, R, cz, a7 int32
	var fv, fw, av, fx, a8, fy, fz, S, aw, cA, a9, cB, fA, cC, fB, fC int32
	var cD, ba, bb, T, bc, fD, cE, bd, cF, cG, fE, cH, fF, fG, cI, be int32
	var U, s, bf, fH, cJ, V, cK, bg, fI, fJ, ax, fK, bh, fL, fM, W int32
	var ay, cL, bi, cM, fN, cN, fO, fP, cO, bj, X, t, bk, fQ, cP, Y int32
	var cQ, bl, fR, fS, az, fT, bm, fU, fV, Z, aA, cR, bn, cS, fW, cT int32
	var fX, fY, cU, bo, aa, u, bp, fZ, cV, ab, cW, bq, f0, f1, aB, f2 int32
	var br, f3, f4, ac, aC, cX, bs, cY, f5, cZ, f6, f7, c0, bt, l int32
	var c1, c2, c3, ad, f8 int64
	var f9 float64
	_, _, _, _, _, _, _ = d3, d5, d7, eX, e9, fq, fs
	bu = 0
	c4 = m.G0
	k = c4 - 288
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+280)) = l1
	c5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bu < c5 {
		l = k
		goto b
	}
	c6 = Fn27948(m, l1, 8998898)
	a = m.M
	if c6 != 0 {
		goto C
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+44))
	m.T0[c8].(func(*base.Module, int32, int32, int32))(m, k+256, l2, l4)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	C = k + 256
	bv = 0
	da = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if da <= bv {
		bD = bv
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if bw != 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	by = 0
	aE = *(*int32)(unsafe.Add(a, uint32(dd+by)))
	if by <= aE {
		goto F
	}
	df = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	E = ae
	af = df + aE&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(k+252))) = af
	bz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bz != 0 {
		goto G
	}
	dh = *(*int32)(unsafe.Add(a, uint32(C)+12))
	di = *(*int32)(unsafe.Add(a, uint32(dh+0)))
	bC = di
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bC
	bD = 1
D:
	if bD == 0 {
		l = k
		goto b
	}
	ag = l0
	c = l2
	e = l4
	b = k
	dj = k + 41
	bE = bu
I:
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+44))
	m.T0[dl].(func(*base.Module, int32, int32, int32))(m, b+228, c, e)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	F = b + 228
	bF = 0
	dn = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if dn <= bF {
		bN = bF
		goto J
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	if bG != 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bI = 0
	aH = *(*int32)(unsafe.Add(a, uint32(dq+bI)))
	if bI <= aH {
		goto L
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	H = ah
	ai = ds + aH&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+224))) = ai
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if bJ != 0 {
		goto M
	}
	du = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(du+0)))
	bM = dv
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM
	bN = 1
J:
	if bN != 0 {
		goto O
	}
P:
	aa = b + 256
	u = bE + 1
	bp = 0
	if u < bp {
		bt = bp
		goto n
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if fZ <= u {
		bt = bp
		goto n
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if cV != 0 {
		goto Q
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	br = *(*int32)(unsafe.Add(a, uint32(f2+u<<2)))
	if 0 <= br {
		goto R
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	ac = aB
	aC = f4 + br&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b+252))) = aC
	cX = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if cX != 0 {
		goto S
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6+u<<2)))
	c0 = f7
T:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c0
	bt = 1
n:
	if bt != 0 {
		bE = u
		goto I
	}
	l = b
b:
	m.G0 = l + 288
	return
C:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	l = k
	goto b
a:
	return
E:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(D)+20))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(bw+0))))
	if !(aD < bx) {
		dc = *(*int32)(unsafe.Add(a, uint32(D)+12))
		E = D
		af = dc + aD - bx
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = D
	af = db + aD
	goto d
F:
	de = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	E = ae
	af = de + aE
	goto d
G:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(bz+0))))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if bA <= aF {
		goto U
	}
	bB = aF
V:
	bC = bB | 1610612736
	goto H
U:
	dg = *(*int32)(unsafe.Add(a, uint32(E)+28))
	bB = dg + (aF - bA)
	goto V
K:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(G)+20))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(bG+0))))
	if !(aG < bH) {
		dp = *(*int32)(unsafe.Add(a, uint32(G)+12))
		H = G
		ai = dp + aG - bH
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = G
	ai = do + aG
	goto e
L:
	dr = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	H = ah
	ai = dr + aH
	goto e
M:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(bJ+0))))
	bK = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if bK <= aI {
		goto W
	}
	bL = aI
X:
	bM = bL | 1610612736
	goto N
W:
	dt = *(*int32)(unsafe.Add(a, uint32(H)+28))
	bL = dt + (aI - bK)
	goto X
O:
	bO = 0
Y:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+44))
	m.T0[dx].(func(*base.Module, int32, int32, int32))(m, b+200, c, e)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	I = b + 200
	bP = 0
	dz = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if dz <= bP {
		bX = bP
		goto Z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if bQ != 0 {
		goto aa
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bS = 0
	aK = *(*int32)(unsafe.Add(a, uint32(dC+bS)))
	if bS <= aK {
		goto ab
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	K = aj
	ak = dE + aK&2147483647
g:
	*(*int32)(unsafe.Add(a, uint32(b+196))) = ak
	bT = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bT != 0 {
		goto ac
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+0)))
	bW = dH
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bW
	bX = 1
Z:
	if bX != 0 {
		goto ae
	}
af:
	X = b + 228
	t = bO + 1
	bk = 0
	if t < bk {
		bo = bk
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if fQ <= t {
		bo = bk
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	if cP != 0 {
		goto ag
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(fT+t<<2)))
	if 0 <= bm {
		goto ah
	}
	fV = *(*int32)(unsafe.Add(a, uint32(az)+12))
	Z = az
	aA = fV + bm&2147483647
h:
	*(*int32)(unsafe.Add(a, uint32(b+224))) = aA
	cR = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if cR != 0 {
		goto ai
	}
	fX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(fX+t<<2)))
	cU = fY
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cU
	bo = 1
o:
	if bo != 0 {
		bO = t
		goto Y
	}
	goto P
aa:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+20))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+0))))
	if !(aJ < bR) {
		dB = *(*int32)(unsafe.Add(a, uint32(J)+12))
		K = J
		ak = dB + aJ - bR
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = J
	ak = dA + aJ
	goto g
ab:
	dD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	K = aj
	ak = dD + aK
	goto g
ac:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(bT+0))))
	bU = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if bU <= aL {
		goto ak
	}
	bV = aL
al:
	bW = bV | 1610612736
	goto ad
ak:
	dF = *(*int32)(unsafe.Add(a, uint32(K)+28))
	bV = dF + (aL - bU)
	goto al
ae:
	bY = 0
am:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+40))
	m.T0[dJ].(func(*base.Module, int32, int32, int32))(m, b+180, c, e)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < dL {
		l = b
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dM
	f = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dO
	bZ = 0
	dP = m.G0
	L = dP - 32
	m.G0 = L
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == dQ {
		goto an
	}
ao:
	d = Fn25405(m, 180)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if d != 0 {
		goto ap
	}
aq:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b3 + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(d9+b3<<2))) = d
	aS = d
p:
	m.G0 = L + 32
	if aS == 0 {
		goto ar
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < ea {
		l = b
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if b5 < 2 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	b6 = eb + b5<<2
	aT = *(*int32)(unsafe.Add(a, uint32(b6-8)))
	ec = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b6-4)))
	ed = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	b7 = Fn27948(m, ec, ed)
	a = m.M
	if b7 != 0 {
		aV = b7
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aT)+60))
	ef = *(*int32)(unsafe.Add(a, uint32(aU)+60))
	b8 = Fn27948(m, ee, ef)
	a = m.M
	if b8 != 0 {
		aV = b8
		goto r
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aT)+116))
	eh = *(*int32)(unsafe.Add(a, uint32(aU)+116))
	ei = Fn27948(m, eg, eh)
	a = m.M
	aV = ei
r:
	if aV < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	l = b
	goto b
an:
	if v == 8 {
		goto as
	}
	w = v << 1
at:
	if w <= 0 {
		aS = bZ
		goto p
	}
	aM = Fn25405(m, w<<2)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if aM == 0 {
		aS = bZ
		goto p
	}
	if v <= 0 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v < b0 {
		goto au
	}
	aN = b0
av:
	if aN < w {
		goto aw
	}
	b1 = w
ax:
	b2 = b1 << 2
	if b2 == 0 {
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, aM, dS, b2)
s:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if dT != 0 {
		goto ay
	}
az:
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aM
	goto ao
as:
	w = 32
	goto at
au:
	aN = v
	goto av
aw:
	b1 = aN
	goto ax
ay:
	dU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn25407(m, dU)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto az
ap:
	al = L + 24
	aO = *(*int32)(unsafe.Add(a, uint32(b+252)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aO
	if aO == 0 {
		goto aA
	}
	dY = Fn27955(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = dY
aB:
	am = L + 16
	aP = *(*int32)(unsafe.Add(a, uint32(b+224)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aP
	if aP == 0 {
		goto aC
	}
	dZ = Fn27955(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = dZ
aD:
	an = L + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(b+196)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ
	if aQ == 0 {
		goto aE
	}
	d0 = Fn27955(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = d0
aF:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = d + 69
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = d + 125
	d1 = *(*int32)(unsafe.Add(a, uint32(b+88)))
	d2 = *(*int32)(unsafe.Add(a, uint32(b+176)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = n
	aR = 40
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR
	c1 = *(*int64)(unsafe.Add(a, uint32(an)))
	c2 = *(*int64)(unsafe.Add(a, uint32(am)))
	c3 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 13
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aR
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = aR
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+125)) = uint8(n)
	d3 = Fn25397(m, d+4, base.I32_wrap_i64(c3), base.I32_wrap_i64(int64(uint64(c3)>>32)), e)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	d5 = Fn25397(m, d+60, base.I32_wrap_i64(c2), base.I32_wrap_i64(int64(uint64(c2)>>32)), e)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = Fn25397(m, d+116, base.I32_wrap_i64(c1), base.I32_wrap_i64(int64(uint64(c1)>>32)), e)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = d2
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = d1
	goto aq
aA:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 0
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 0
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 0
	goto aF
ar:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	l = b
	goto b
q:
	aW = b + 180
	b9 = 0
	ej = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if ej <= b9 {
		cf = b9
		goto aG
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aW)))
	if ca != 0 {
		goto aH
	}
	el = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	em = *(*int32)(unsafe.Add(a, uint32(el+0)))
	ce = em
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ce
	cf = 1
aG:
	if cf != 0 {
		goto aJ
	}
aK:
	U = b + 200
	s = bY + 1
	bf = 0
	if s < bf {
		bj = bf
		goto t
	}
	fH = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if fH <= s {
		bj = bf
		goto t
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if cJ != 0 {
		goto aL
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(fK+s<<2)))
	if 0 <= bh {
		goto aM
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	W = ax
	ay = fM + bh&2147483647
i:
	*(*int32)(unsafe.Add(a, uint32(b+196))) = ay
	cL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if cL != 0 {
		goto aN
	}
	fO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(fO+s<<2)))
	cO = fP
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cO
	bj = 1
t:
	if bj != 0 {
		bY = s
		goto am
	}
	goto af
aH:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(ca+0))))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+32))
	if cc <= aX {
		goto aP
	}
	cd = aX
aQ:
	ce = cd | 1610612736
	goto aI
aP:
	ek = *(*int32)(unsafe.Add(a, uint32(cb)+28))
	cd = ek + (aX - cc)
	goto aQ
aJ:
	cg = 0
aR:
	ch = 0
	g = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	en = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == en {
		goto aS
	}
aT:
	p = Fn25405(m, 80)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if p != 0 {
		goto aU
	}
aV:
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cl + 1
	ew = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(ew+cl<<2))) = p
	z = p
u:
	if z == 0 {
		goto aW
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+44))
	m.T0[ey].(func(*base.Module, int32, int32, int32))(m, b+152, c, e)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < eA {
		l = b
		goto b
	}
	N = b + 152
	cm = 0
	eB = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if eB <= cm {
		cu = cm
		goto aX
	}
	cn = *(*int32)(unsafe.Add(a, uint32(N)))
	if cn != 0 {
		goto aY
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cp = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(eE+cp)))
	if cp <= a1 {
		goto aZ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = ao
	ap = eG + a1&2147483647
j:
	*(*int32)(unsafe.Add(a, uint32(b+280))) = ap
	cq = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if cq != 0 {
		goto a0
	}
	eI = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+0)))
	ct = eJ
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ct
	cu = 1
aX:
	if cu != 0 {
		goto a2
	}
a3:
	bb = b + 180
	T = cg + 1
	bc = 0
	if T < bc {
		be = bc
		goto v
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if fD <= T {
		be = bc
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cE != 0 {
		goto a4
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+T<<2)))
	cI = fG
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cI
	be = 1
v:
	if be != 0 {
		cg = T
		goto aR
	}
	goto aK
aS:
	if x == 8 {
		goto a6
	}
	y = x << 1
a7:
	if y <= 0 {
		z = ch
		goto u
	}
	aY = Fn25405(m, y<<2)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if aY == 0 {
		z = ch
		goto u
	}
	if x <= 0 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x < ci {
		goto a8
	}
	aZ = ci
a9:
	if aZ < y {
		goto ba
	}
	cj = y
bb:
	ck = cj << 2
	if ck == 0 {
		goto w
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)+4))
	base.MemoryCopy(m, aY, ep, ck)
w:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if eq != 0 {
		goto bc
	}
bd:
	et = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(et)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aY
	goto aT
a6:
	y = 32
	goto a7
a8:
	aZ = x
	goto a9
ba:
	cj = aZ
	goto bb
bc:
	er = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn25407(m, er)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto bd
aU:
	ev = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+20)) = uint16(ev)
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4607182418800017408
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 24307284
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	l = b
	goto b
aY:
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = *(*int32)(unsafe.Add(a, uint32(O)+20))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(cn+0))))
	if !(a0 < co) {
		eD = *(*int32)(unsafe.Add(a, uint32(O)+12))
		P = O
		ap = eD + a0 - co
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = O
	ap = eC + a0
	goto j
aZ:
	eF = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	P = ao
	ap = eF + a1
	goto j
a0:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(cq+0))))
	cr = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if cr <= a2 {
		goto be
	}
	cs = a2
bf:
	ct = cs | 1610612736
	goto a1
be:
	eH = *(*int32)(unsafe.Add(a, uint32(P)+28))
	cs = eH + (a2 - cr)
	goto bf
a2:
	o = 1
bg:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	eK = Fn27948(m, a3, 8473506)
	a = m.M
	if eK == 0 {
		goto bh
	}
	eZ = Fn27948(m, a3, 8623338)
	a = m.M
	if eZ == 0 {
		goto bi
	}
	fe = Fn27948(m, a3, 8642874)
	a = m.M
	if fe != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+16))
	fh = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, c, b+32, e)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fh
	j = b + 88
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	fj = 8
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(fj)
	*(*int32)(unsafe.Add(a, uint32(j))) = 24307284
	at = *(*int32)(unsafe.Add(a, uint32(b+284)))
	if at == 0 {
		goto bj
	}
	if r < -1 {
		goto k
	}
	if 0&base.B2i32(r == -1) != 0 {
		goto k
	}
	if r == -1 {
		goto bk
	}
	fl = int32(*(*uint16)(unsafe.Add(a, uint32(at+r<<1))))
	if fl != 0 {
		goto k
	}
	B = r
	au = 8
x:
	if B <= 1023 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = B
	cx = au | -32
bm:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = at
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(cx)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B + 1
y:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fp
	fq = Fn26655(m, z+16, j)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = Fn26647(m, j)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
c:
	Q = b + 152
	a6 = 0
	if o < a6 {
		ba = a6
		goto z
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if fu <= o {
		ba = a6
		goto z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if cy != 0 {
		goto bn
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(fx+o<<2)))
	if 0 <= a8 {
		goto bo
	}
	fz = *(*int32)(unsafe.Add(a, uint32(av)+12))
	S = av
	aw = fz + a8&2147483647
l:
	*(*int32)(unsafe.Add(a, uint32(b+280))) = aw
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if cA != 0 {
		goto bp
	}
	fB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(fB+o<<2)))
	cD = fC
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cD
	ba = 1
z:
	if ba != 0 {
		o = o + 1
		goto bg
	}
	goto a3
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+16))
	eN = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, c, b+32, e)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eN
	h = b + 88
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eP = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(eP)
	*(*int32)(unsafe.Add(a, uint32(h))) = 24307284
	aq = *(*int32)(unsafe.Add(a, uint32(b+284)))
	if aq == 0 {
		goto br
	}
	if q < -1 {
		goto m
	}
	if 0&base.B2i32(q == -1) != 0 {
		goto m
	}
	if q == -1 {
		goto bs
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(aq+q<<1))))
	if eR != 0 {
		goto m
	}
	A = q
	ar = 8
A:
	if A <= 1023 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	cv = ar | -32
bu:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aq
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(cv)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A + 1
B:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eV
	Fn25455(m, h, z+4, e)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	eX = Fn26647(m, h)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto c
br:
	eQ = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(eQ)
	goto B
bs:
	if q != -1 {
		A = q
		ar = 8
		goto A
	}
	eT = Fn26892(m, aq)
	a = m.M
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	A = eT
	ar = eU
	goto A
m:
	eS = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(eS)
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = 0
	goto B
bt:
	cv = ar&31 | A<<5
	goto bu
bi:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+16))
	e2 = m.T0[e1].(func(*base.Module, int32, int32, int32) int32)(m, c, b+284, e)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dj
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(cw)
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn25404(m, b+32, e2, e4, e)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	i = b + 88
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ad
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(a4)
	*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(a4)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = ad
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ad
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = ad
	*(*uint16)(unsafe.Add(a, uint32(i)+56)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(i))) = 23908372
	as = b + 24
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(as))) = a5
	if a5 == 0 {
		goto bv
	}
	e6 = Fn27955(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = e6
bw:
	f8 = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f8
	Fn23568(m, i, b+8, e)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	f9 = Fn23553(m, i)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(z)+8)) = f9
	e9 = Fn23530(m, i)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if fb == 0 {
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn25407(m, fc)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto c
bv:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 0
	goto bw
bj:
	fk = 2
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(fk)
	goto y
bk:
	if r != -1 {
		B = r
		au = 8
		goto x
	}
	fn = Fn26892(m, at)
	a = m.M
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	B = fn
	au = fo
	goto x
k:
	fm = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(fm)
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	goto y
bl:
	cx = au&31 | B<<5
	goto bm
bn:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(R)+20))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(cy+o<<1))))
	if !(a7 < cz) {
		fw = *(*int32)(unsafe.Add(a, uint32(R)+12))
		S = R
		aw = fw + a7 - cz
		goto l
	}
	fv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = R
	aw = fv + a7
	goto l
bo:
	fy = *(*int32)(unsafe.Add(a, uint32(av)+4))
	S = av
	aw = fy + a8
	goto l
bp:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(cA+o<<1))))
	cB = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if cB <= a9 {
		goto bx
	}
	cC = a9
by:
	cD = cC | 1610612736
	goto bq
bx:
	fA = *(*int32)(unsafe.Add(a, uint32(S)+28))
	cC = fA + (a9 - cB)
	goto by
a4:
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(cE+T<<1))))
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+32))
	if cG <= bd {
		goto bz
	}
	cH = bd
bA:
	cI = cH | 1610612736
	goto a5
bz:
	fE = *(*int32)(unsafe.Add(a, uint32(cF)+28))
	cH = fE + (bd - cG)
	goto bA
aL:
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(V)+20))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(cJ+s<<1))))
	if !(bg < cK) {
		fJ = *(*int32)(unsafe.Add(a, uint32(V)+12))
		W = V
		ay = fJ + bg - cK
		goto i
	}
	fI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = V
	ay = fI + bg
	goto i
aM:
	fL = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	W = ax
	ay = fL + bh
	goto i
aN:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(cL+s<<1))))
	cM = *(*int32)(unsafe.Add(a, uint32(W)+32))
	if cM <= bi {
		goto bB
	}
	cN = bi
bC:
	cO = cN | 1610612736
	goto aO
bB:
	fN = *(*int32)(unsafe.Add(a, uint32(W)+28))
	cN = fN + (bi - cM)
	goto bC
ag:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(cP+t<<1))))
	if !(bl < cQ) {
		fS = *(*int32)(unsafe.Add(a, uint32(Y)+12))
		Z = Y
		aA = fS + bl - cQ
		goto h
	}
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = Y
	aA = fR + bl
	goto h
ah:
	fU = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Z = az
	aA = fU + bm
	goto h
ai:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(cR+t<<1))))
	cS = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if cS <= bn {
		goto bD
	}
	cT = bn
bE:
	cU = cT | 1610612736
	goto aj
bD:
	fW = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	cT = fW + (bn - cS)
	goto bE
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(cV+u<<1))))
	if !(bq < cW) {
		f1 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
		ac = ab
		aC = f1 + bq - cW
		goto f
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = ab
	aC = f0 + bq
	goto f
R:
	f3 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ac = aB
	aC = f3 + br
	goto f
S:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(cX+u<<1))))
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	if cY <= bs {
		goto bF
	}
	cZ = bs
bG:
	c0 = cZ | 1610612736
	goto T
bF:
	f5 = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	cZ = f5 + (bs - cY)
	goto bG
}
func Fn24981(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32) {
	a := m.M
	var B, cz, b, ab, a3, C, cA, cB, a4, a5, cC, cD, cE, cF, cG, cH int32
	var cI, a6, cJ, ac, a7, ad, ae, af, cK, d, a8, a9, cL, cM, ba, bb int32
	var cN, ag, ah, D, bc, ai, aj, cO, cP, bd, be, cQ, c, u, ak, cR int32
	var cS, cT, cU, z, bf, bg, cV, g, al, am, cW, bh, cX, an, ao, E int32
	var bi, ap, aq, cY, cZ, e, bj, bk, c0, c1, bl, bm, c2, ar, as, F int32
	var bn, at, au, c3, bo, bp, c4, bq, av, br, G, c5, h, aw, ax, c6 int32
	var bs, c7, ay, az, H, bt, aA, aB, c8, c9, f, bu, bv, da, db, bw int32
	var bx, dc, aC, aD, I, by, aE, aF, dd, bz, de, bA, bB, bC, bD, bE int32
	var df, dg, dh, aG, di, bF, dj, dk, dl, dm, dn, do, aH, j, dp, bG int32
	var dq, aI, dr, ds, dt, du, dv, dw, dx, bH, bI, aJ, bJ, bK, dy, bL int32
	var dz, dA, aK, bM, dB, dC, dD, aL, dE, dF, dG, dH, bN, dI, dJ, dK int32
	var dL, bO, dM, aM, dN, dO, dP, dQ, dR, dS, dT, bP, bQ, aN, bR, bS int32
	var dU, bT, dV, dW, aO, bU, dX, dY, dZ, aP, d0, d1, d2, d3, bV, d4 int32
	var d5, d6, d7, bW, bX, J, bY, d8, d9, ea, bZ, v, eb, w, aQ, ec int32
	var b0, aR, b1, b2, ed, ee, ef, eg, eh, K, ei, ej, ek, b3, el, aS int32
	var em, en, aT, eo, ep, eq, b4, er, es, et, eu, ev, ew int32
	var b5, L, l, ex, ey, b6, b7, b8, ez, eA, n, N, eB, eC, eD, eE float64
	var eF, eG, eH, eI, aU, O, o, b9, ca, cb, aV, cc, eJ, eK, eL, i float64
	var cd, ce, cf, eM, eN, eO, eP, p, P, eQ, eR, eS, eT, cg, eU, eV float64
	var eW, eX, aW, Q, x, eY, eZ, ch, ci, cj, e0, e1, q, R, e2, e3 float64
	var e4, e5, e6, e7, e8, e9, aX, S, T, fa, k, ck, cl, cm, fb, fc float64
	var fd, fe, r, U, ff, fg, fh, fi, cn, fj, fk, fl, fm, aY, V, y float64
	var fn, fo, co, cp, cq, fp, fq, s, W, fr, fs, ft, fu, fv, fw, fx float64
	var fy, aZ, X, t, Y, Z, cr, aa, cs, ct, cu, fz float64
	var a0, A, a1, fA, cv, cw, a2, cx, fB, fC, cy, fD int64
	_, _, _, _ = df, dK, d6, ej
	B = 0
	cz = m.G0
	b = cz - 256
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0 + 16
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = 1
	if base.F64_lt(l2, float64(0)) == B {
		L = l2
		C = a3
		goto p
	}
	if ab < 2 {
		L = l2
		C = a3
		goto p
	}
	b5 = base.F64_neg(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+248)) = b5
	L = b5
	C = -1
p:
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b + 208
	if ab < 7 {
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cB {
		goto f
	}
	a4 = ab - 1
	a5 = Fn25405(m, a4<<3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if a5 == 0 {
		goto f
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if cD != 0 {
		goto E
	}
F:
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+200)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5
f:
	cH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cH {
		goto q
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = cI<<3 - 8
	if a6 != 0 {
		goto G
	}
H:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < ac {
		goto I
	}
	cc = L
J:
	*(*float64)(unsafe.Add(a, uint32(b)+248)) = cc
	be = b + 192
	cQ = m.G0
	c = cQ + -64
	m.G0 = c
	u = b + 248
	eJ = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_eq(base.F64_abs(eJ), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto g
	}
	eK = *(*float64)(unsafe.Add(a, uint32(u)))
	if l3 == 0 {
		goto g
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(eK)&9223372036854775807) {
		goto g
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ak)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ak)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = A
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23908372
	eL = *(*float64)(unsafe.Add(a, uint32(u)))
	Fn23566(m, c, eL)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn23833(m, l3, c, l4)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cT {
		goto b
	}
	i = Fn23553(m, c)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(u))) = i
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bf = z - 1
	if bf == 0 {
		goto b
	}
	bg = bf << 2
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(bg+cV)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+144))
	am = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if al|am != 0 {
		goto K
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+184)))
	if cY == 1 {
		goto L
	}
	cg = i
M:
	eU = *(*float64)(unsafe.Add(a, uint32(g)+176))
	eV = *(*float64)(unsafe.Add(a, uint32(g)+160))
	eW = *(*float64)(unsafe.Add(a, uint32(g)+152))
	eX = *(*float64)(unsafe.Add(a, uint32(g)+168))
	aW = base.F64_sub(base.F64_mul(base.F64_add(cg, eU), base.F64_div(eV, eW)), eX)
r:
	Q = aW
h:
	a1 = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(Q, float64(1.0000000000000002))))
	if a1 <= 0 {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(cZ+bg)))
	x = base.F64_convert_i64_u(a1)
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if bk == bj {
		goto N
	}
	c1 = Fn27948(m, bk, 8448661)
	a = m.M
	if c1 != 0 {
		q = x
		goto s
	}
	if base.F64_lt(x, float64(0)) != 0 {
		goto O
	}
	ch = x
P:
	ci = base.F64_add(ch, float64(0.5))
	if base.F64_gt(ci, float64(17)) != 0 {
		goto Q
	}
	cj = ci
R:
	bl = base.I32_trunc_sat_f64_s(cj) << 3
	e0 = *(*float64)(unsafe.Add(a, uint32(bl)+uint32(_consts[66])))
	e1 = *(*float64)(unsafe.Add(a, uint32(bl)+uint32(_consts[67])))
	q = base.F64_mul(base.F64_add(e0, e1), float64(0.5))
s:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if bm != 0 {
		goto S
	}
	e4 = *(*float64)(unsafe.Add(a, uint32(e)+160))
	e5 = *(*float64)(unsafe.Add(a, uint32(e)+152))
	T = base.F64_div(base.F64_mul(q, e4), e5)
i:
	fa = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_sub(fa, T)
	bo = 3
	bp = z << (uint(bo) % 32)
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	bq = bp + c4 - 16
	fA = *(*int64)(unsafe.Add(a, uint32(bq)))
	cv = fA + a1
	*(*int64)(unsafe.Add(a, uint32(bq))) = cv
	if z < bo {
		goto b
	}
	av = bp
	br = z - 1
	G = z<<2 - 8
	cw = cv
T:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c5+G)))
	k = base.F64_convert_i64_s(cw)
	aw = *(*int32)(unsafe.Add(a, uint32(h)+144))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+148))
	if aw|ax != 0 {
		goto U
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+184)))
	if c8 == 1 {
		goto V
	}
	cn = k
W:
	fj = *(*float64)(unsafe.Add(a, uint32(h)+176))
	fk = *(*float64)(unsafe.Add(a, uint32(h)+160))
	fl = *(*float64)(unsafe.Add(a, uint32(h)+152))
	fm = *(*float64)(unsafe.Add(a, uint32(h)+168))
	aY = base.F64_sub(base.F64_mul(base.F64_add(cn, fj), base.F64_div(fk, fl)), fm)
t:
	V = aY
j:
	a2 = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(V, float64(1.0000000000000002))))
	if a2 <= 0 {
		goto b
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c9+G)))
	y = base.F64_convert_i64_u(a2)
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if bv == bu {
		goto X
	}
	db = Fn27948(m, bv, 8448661)
	a = m.M
	if db != 0 {
		s = y
		goto u
	}
	if base.F64_lt(y, float64(0)) != 0 {
		goto Y
	}
	co = y
Z:
	cp = base.F64_add(co, float64(0.5))
	if base.F64_gt(cp, float64(17)) != 0 {
		goto aa
	}
	cq = cp
ab:
	bw = base.I32_trunc_sat_f64_s(cq) << 3
	fp = *(*float64)(unsafe.Add(a, uint32(bw)+uint32(_consts[66])))
	fq = *(*float64)(unsafe.Add(a, uint32(bw)+uint32(_consts[67])))
	s = base.F64_mul(base.F64_add(fp, fq), float64(0.5))
u:
	bx = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if bx != 0 {
		goto ac
	}
	ft = *(*float64)(unsafe.Add(a, uint32(f)+160))
	fu = *(*float64)(unsafe.Add(a, uint32(f)+152))
	t = base.F64_div(base.F64_mul(s, ft), fu)
k:
	cx = base.I64_reinterpret_f64(t)
	bz = base.I32_wrap_i64(int64(uint64(cx)>>52)) & 2047
	if uint32(bz) <= 1074 {
		goto ad
	}
	ct = t
ae:
	cu = ct
af:
	de = *(*int32)(unsafe.Add(a, uint32(be)))
	bA = de + av
	bB = bA - 16
	fB = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = fB - base.I64_trunc_sat_f64_s(cu)
	bC = bA - 24
	fC = *(*int64)(unsafe.Add(a, uint32(bC)))
	cy = fC + a2
	*(*int64)(unsafe.Add(a, uint32(bC))) = cy
	bD = 1
	bE = br - bD
	if bD < bE {
		av = av - 8
		br = bE
		G = G - 4
		cw = cy
		goto T
	}
b:
	df = Fn23530(m, c)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
g:
	m.G0 = c - -64
	dh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(dh)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + 176
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aG < 5 {
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < di {
		goto l
	}
	bF = Fn25405(m, aG<<2)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if bF == 0 {
		goto l
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if dk != 0 {
		goto ag
	}
ah:
	dn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(dn)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bF
l:
	do = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < do {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aH <= 0 {
		goto m
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+248))
	j = 0
ai:
	if j < aH-1 {
		goto aj
	}
	bO = Fn23175(m, b - -64, base.F64_mul(fz, base.F64_convert_i32_s(C)))
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aM = Fn25405(m, 12)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if aM == 0 {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+j<<2)))
	Fn23428(m, b, dP+8, l4)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	Fn23606(m, aM, b, l4)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24872(m, dS)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < bP {
		goto ak
	}
al:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dX == 0 {
		goto v
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, dY)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
v:
	aP = Fn25405(m, 112)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if aP != 0 {
		goto am
	}
an:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bV = 2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+j<<(uint(bV)%32))))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d2+d5<<(uint(bV)%32)))) = aP
	d6 = Fn23181(m, bO)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
ao:
	bW = j + 1
	if bW != aH {
		j = bW
		goto ai
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bX <= 0 {
		goto m
	}
	J = 0
	bY = bX
ap:
	d8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < d8 {
		goto n
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ea = *(*int32)(unsafe.Add(a, uint32(d9+J)))
	bZ = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == eb {
		goto aq
	}
ar:
	K = Fn25405(m, 112)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if K != 0 {
		goto as
	}
at:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b3 + 1
	el = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(el+b3<<2))) = K
	aS = K
w:
	if aS != 0 {
		goto n
	}
	em = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < em {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
n:
	en = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aT = *(*int32)(unsafe.Add(a, uint32(en+J)))
	if aT != 0 {
		goto au
	}
av:
	b4 = bY - 1
	if b4 != 0 {
		J = J + 4
		bY = b4
		goto ap
	}
m:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if er == 0 {
		goto q
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn25407(m, es)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
q:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if eu != 0 {
		goto aw
	}
x:
	m.G0 = b + 256
	return
a:
	return
E:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn25407(m, cE)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto F
G:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	base.MemoryFill(m, cJ, int32(0), a6)
	goto H
I:
	a7 = 0
	l = L
	ad = a7
	ae = a7
	af = B
ax:
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(cK+ad)))
	a8 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if a9 == a8 {
		goto ay
	}
	cM = Fn27948(m, a9, 8448661)
	a = m.M
	if cM != 0 {
		n = l
		goto y
	}
	if base.F64_lt(l, float64(0)) != 0 {
		goto az
	}
	b6 = l
aA:
	b7 = base.F64_add(b6, float64(0.5))
	if base.F64_gt(b7, float64(17)) != 0 {
		goto aB
	}
	b8 = b7
aC:
	ba = base.I32_trunc_sat_f64_s(b8) << 3
	ez = *(*float64)(unsafe.Add(a, uint32(ba)+uint32(_consts[66])))
	eA = *(*float64)(unsafe.Add(a, uint32(ba)+uint32(_consts[67])))
	n = base.F64_mul(base.F64_add(ez, eA), float64(0.5))
y:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if bb != 0 {
		goto aD
	}
	eD = *(*float64)(unsafe.Add(a, uint32(d)+160))
	eE = *(*float64)(unsafe.Add(a, uint32(d)+152))
	o = base.F64_div(base.F64_mul(n, eD), eE)
o:
	if ae < ac-1 {
		goto aE
	}
	aV = o
aF:
	bd = ae + 1
	if ac != bd {
		l = aV
		ad = ad + 4
		ae = bd
		af = af + 8
		goto ax
	}
	cc = aV
	goto J
c:
	o = O
	goto o
aG:
	eF = *(*float64)(unsafe.Add(a, uint32(d)+168))
	eG = *(*float64)(unsafe.Add(a, uint32(d)+152))
	eH = *(*float64)(unsafe.Add(a, uint32(d)+160))
	eI = *(*float64)(unsafe.Add(a, uint32(d)+176))
	aU = base.F64_sub(base.F64_mul(base.F64_add(l, eF), base.F64_div(eG, eH)), eI)
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+184)))
	if cO != 1 {
		O = aU
		goto c
	}
	if base.F64_eq(aU, float64(0)) != 0 {
		goto aH
	}
	O = base.F64_div(float64(1), aU)
	goto c
ay:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if cL == 0 {
		goto aG
	}
	ex = *(*float64)(unsafe.Add(a, uint32(d)+152))
	ey = *(*float64)(unsafe.Add(a, uint32(d)+160))
	n = base.F64_div(base.F64_mul(l, ex), ey)
	goto y
az:
	b6 = base.F64_neg(l)
	goto aA
aB:
	b8 = float64(17)
	goto aC
aD:
	cN = Fn27948(m, bb, 8448661)
	a = m.M
	if cN != 0 {
		O = n
		goto c
	}
	if base.F64_lt(n, float64(0)) != 0 {
		goto aI
	}
	N = n
aJ:
	if base.F64_ge(N, float64(55.8)) != 0 {
		O = float64(17)
		goto c
	}
	ag = 18
	ah = a8
aK:
	D = int32(uint32(ag+ah) >> 1)
	eB = *(*float64)(unsafe.Add(a, uint32(D<<3)+uint32(_consts[66])))
	if base.F64_lt(N, eB) == 0 {
		goto aL
	}
	ai = D
	aj = ah
aM:
	if aj < ai {
		ag = ai
		ah = aj
		goto aK
	}
aN:
	o = base.F64_convert_i32_u(D)
	goto o
aI:
	N = base.F64_neg(n)
	goto aJ
aL:
	bc = D + 1
	eC = *(*float64)(unsafe.Add(a, uint32(bc<<3)+uint32(_consts[66])))
	if base.F64_gt(N, eC) == 0 {
		goto aN
	}
	ai = ag
	aj = bc
	goto aM
aH:
	o = math.Float64frombits(uint64(0x7ff0000000000000))
	goto o
aE:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(o)&9223372036854775807) {
		goto aO
	}
	a0 = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_mul(o, float64(1.0000000000000002))))
aP:
	*(*int64)(unsafe.Add(a, uint32(cP+af))) = a0
	b9 = float64(0)
	ca = base.F64_sub(o, base.F64_convert_i64_s(a0))
	if base.F64_lt(ca, b9) != 0 {
		goto aQ
	}
	cb = ca
aR:
	aV = cb
	goto aF
aO:
	a0 = 0
	goto aP
aQ:
	cb = b9
	goto aR
K:
	if am != 0 {
		goto aS
	}
	eO = *(*float64)(unsafe.Add(a, uint32(g)+152))
	eP = *(*float64)(unsafe.Add(a, uint32(g)+160))
	p = base.F64_div(base.F64_mul(i, eO), eP)
z:
	if al != 0 {
		goto aT
	}
	eS = *(*float64)(unsafe.Add(a, uint32(g)+160))
	eT = *(*float64)(unsafe.Add(a, uint32(g)+152))
	Q = base.F64_div(base.F64_mul(p, eS), eT)
	goto h
aS:
	cW = Fn27948(m, am, 8448661)
	a = m.M
	if cW != 0 {
		p = i
		goto z
	}
	if base.F64_lt(i, float64(0)) != 0 {
		goto aU
	}
	cd = i
aV:
	ce = base.F64_add(cd, float64(0.5))
	if base.F64_gt(ce, float64(17)) != 0 {
		goto aW
	}
	cf = ce
aX:
	bh = base.I32_trunc_sat_f64_s(cf) << 3
	eM = *(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[66])))
	eN = *(*float64)(unsafe.Add(a, uint32(bh)+uint32(_consts[67])))
	p = base.F64_mul(base.F64_add(eM, eN), float64(0.5))
	goto z
aU:
	cd = base.F64_neg(i)
	goto aV
aW:
	cf = float64(17)
	goto aX
aT:
	cX = Fn27948(m, al, 8448661)
	a = m.M
	if cX != 0 {
		aW = p
		goto r
	}
	if base.F64_lt(p, float64(0)) != 0 {
		goto aY
	}
	P = p
aZ:
	if base.F64_ge(P, float64(55.8)) != 0 {
		aW = float64(17)
		goto r
	}
	an = 0
	ao = 18
a0:
	E = int32(uint32(an+ao) >> 1)
	eQ = *(*float64)(unsafe.Add(a, uint32(E<<3)+uint32(_consts[66])))
	if base.F64_lt(P, eQ) == 0 {
		goto a1
	}
	ap = E
	aq = an
a2:
	if aq < ap {
		an = aq
		ao = ap
		goto a0
	}
a3:
	Q = base.F64_convert_i32_u(E)
	goto h
aY:
	P = base.F64_neg(p)
	goto aZ
a1:
	bi = E + 1
	eR = *(*float64)(unsafe.Add(a, uint32(bi<<3)+uint32(_consts[66])))
	if base.F64_gt(P, eR) == 0 {
		goto a3
	}
	ap = ao
	aq = bi
	goto a2
L:
	if base.F64_eq(i, float64(0)) == 0 {
		cg = base.F64_div(float64(1), i)
		goto M
	}
	Q = math.Float64frombits(uint64(0x7ff0000000000000))
	goto h
d:
	T = S
	goto i
a4:
	e6 = *(*float64)(unsafe.Add(a, uint32(e)+168))
	e7 = *(*float64)(unsafe.Add(a, uint32(e)+152))
	e8 = *(*float64)(unsafe.Add(a, uint32(e)+160))
	e9 = *(*float64)(unsafe.Add(a, uint32(e)+176))
	aX = base.F64_sub(base.F64_mul(base.F64_add(x, e6), base.F64_div(e7, e8)), e9)
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+184)))
	if c3 != 1 {
		S = aX
		goto d
	}
	if base.F64_eq(aX, float64(0)) != 0 {
		goto a5
	}
	S = base.F64_div(float64(1), aX)
	goto d
N:
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if c0 == 0 {
		goto a4
	}
	eY = *(*float64)(unsafe.Add(a, uint32(e)+152))
	eZ = *(*float64)(unsafe.Add(a, uint32(e)+160))
	q = base.F64_div(base.F64_mul(x, eY), eZ)
	goto s
O:
	ch = base.F64_neg(x)
	goto P
Q:
	cj = float64(17)
	goto R
S:
	c2 = Fn27948(m, bm, 8448661)
	a = m.M
	if c2 != 0 {
		S = q
		goto d
	}
	if base.F64_lt(q, float64(0)) != 0 {
		goto a6
	}
	R = q
a7:
	if base.F64_ge(R, float64(55.8)) != 0 {
		S = float64(17)
		goto d
	}
	ar = 18
	as = bj
a8:
	F = int32(uint32(ar+as) >> 1)
	e2 = *(*float64)(unsafe.Add(a, uint32(F<<3)+uint32(_consts[66])))
	if base.F64_lt(R, e2) == 0 {
		goto a9
	}
	at = F
	au = as
ba:
	if au < at {
		ar = at
		as = au
		goto a8
	}
bb:
	T = base.F64_convert_i32_u(F)
	goto i
a6:
	R = base.F64_neg(q)
	goto a7
a9:
	bn = F + 1
	e3 = *(*float64)(unsafe.Add(a, uint32(bn<<3)+uint32(_consts[66])))
	if base.F64_gt(R, e3) == 0 {
		goto bb
	}
	at = ar
	au = bn
	goto ba
a5:
	T = math.Float64frombits(uint64(0x7ff0000000000000))
	goto i
U:
	if ax != 0 {
		goto bc
	}
	fd = *(*float64)(unsafe.Add(a, uint32(h)+152))
	fe = *(*float64)(unsafe.Add(a, uint32(h)+160))
	r = base.F64_div(base.F64_mul(k, fd), fe)
A:
	if aw != 0 {
		goto bd
	}
	fh = *(*float64)(unsafe.Add(a, uint32(h)+160))
	fi = *(*float64)(unsafe.Add(a, uint32(h)+152))
	V = base.F64_div(base.F64_mul(r, fh), fi)
	goto j
bc:
	c6 = Fn27948(m, ax, 8448661)
	a = m.M
	if c6 != 0 {
		r = k
		goto A
	}
	if base.F64_lt(k, float64(0)) != 0 {
		goto be
	}
	ck = k
bf:
	cl = base.F64_add(ck, float64(0.5))
	if base.F64_gt(cl, float64(17)) != 0 {
		goto bg
	}
	cm = cl
bh:
	bs = base.I32_trunc_sat_f64_s(cm) << 3
	fb = *(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[66])))
	fc = *(*float64)(unsafe.Add(a, uint32(bs)+uint32(_consts[67])))
	r = base.F64_mul(base.F64_add(fb, fc), float64(0.5))
	goto A
be:
	ck = base.F64_neg(k)
	goto bf
bg:
	cm = float64(17)
	goto bh
bd:
	c7 = Fn27948(m, aw, 8448661)
	a = m.M
	if c7 != 0 {
		aY = r
		goto t
	}
	if base.F64_lt(r, float64(0)) != 0 {
		goto bi
	}
	U = r
bj:
	if base.F64_ge(U, float64(55.8)) != 0 {
		aY = float64(17)
		goto t
	}
	ay = 0
	az = 18
bk:
	H = int32(uint32(ay+az) >> 1)
	ff = *(*float64)(unsafe.Add(a, uint32(H<<3)+uint32(_consts[66])))
	if base.F64_lt(U, ff) == 0 {
		goto bl
	}
	aA = H
	aB = ay
bm:
	if aB < aA {
		ay = aB
		az = aA
		goto bk
	}
bn:
	V = base.F64_convert_i32_u(H)
	goto j
bi:
	U = base.F64_neg(r)
	goto bj
bl:
	bt = H + 1
	fg = *(*float64)(unsafe.Add(a, uint32(bt<<3)+uint32(_consts[66])))
	if base.F64_gt(U, fg) == 0 {
		goto bn
	}
	aA = az
	aB = bt
	goto bm
V:
	if base.F64_eq(k, float64(0)) == 0 {
		cn = base.F64_div(float64(1), k)
		goto W
	}
	V = math.Float64frombits(uint64(0x7ff0000000000000))
	goto j
e:
	t = X
	goto k
bo:
	fv = *(*float64)(unsafe.Add(a, uint32(f)+168))
	fw = *(*float64)(unsafe.Add(a, uint32(f)+152))
	fx = *(*float64)(unsafe.Add(a, uint32(f)+160))
	fy = *(*float64)(unsafe.Add(a, uint32(f)+176))
	aZ = base.F64_sub(base.F64_mul(base.F64_add(y, fv), base.F64_div(fw, fx)), fy)
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+184)))
	if dd != 1 {
		X = aZ
		goto e
	}
	if base.F64_eq(aZ, float64(0)) != 0 {
		goto bp
	}
	X = base.F64_div(float64(1), aZ)
	goto e
X:
	da = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if da == 0 {
		goto bo
	}
	fn = *(*float64)(unsafe.Add(a, uint32(f)+152))
	fo = *(*float64)(unsafe.Add(a, uint32(f)+160))
	s = base.F64_div(base.F64_mul(y, fn), fo)
	goto u
Y:
	co = base.F64_neg(y)
	goto Z
aa:
	cq = float64(17)
	goto ab
ac:
	dc = Fn27948(m, bx, 8448661)
	a = m.M
	if dc != 0 {
		X = s
		goto e
	}
	if base.F64_lt(s, float64(0)) != 0 {
		goto bq
	}
	W = s
br:
	if base.F64_ge(W, float64(55.8)) != 0 {
		X = float64(17)
		goto e
	}
	aC = 18
	aD = bu
bs:
	I = int32(uint32(aC+aD) >> 1)
	fr = *(*float64)(unsafe.Add(a, uint32(I<<3)+uint32(_consts[66])))
	if base.F64_lt(W, fr) == 0 {
		goto bt
	}
	aE = I
	aF = aD
bu:
	if aF < aE {
		aC = aE
		aD = aF
		goto bs
	}
bv:
	t = base.F64_convert_i32_u(I)
	goto k
bq:
	W = base.F64_neg(s)
	goto br
bt:
	by = I + 1
	fs = *(*float64)(unsafe.Add(a, uint32(by<<3)+uint32(_consts[66])))
	if base.F64_gt(W, fs) == 0 {
		goto bv
	}
	aE = aC
	aF = by
	goto bu
bp:
	t = math.Float64frombits(uint64(0x7ff0000000000000))
	goto k
ad:
	if uint32(bz) <= 1021 {
		goto bw
	}
	Y = base.F64_abs(t)
	Z = base.F64_sub(base.F64_add(base.F64_add(Y, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), Y)
	if base.F64_gt(Z, float64(0.5)) != 0 {
		goto bx
	}
	cr = base.F64_add(Y, Z)
	if base.F64_le(Z, float64(-0.5)) == 0 {
		aa = cr
		goto B
	}
	aa = base.F64_add(cr, float64(1))
B:
	if cx < 0 {
		goto by
	}
	cs = aa
bz:
	ct = cs
	goto ae
bw:
	cu = base.F64_mul(t, float64(0))
	goto af
bx:
	aa = base.F64_add(base.F64_add(Y, Z), float64(-1))
	goto B
by:
	cs = base.F64_neg(aa)
	goto bz
ag:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn25407(m, dl)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto ah
aj:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+192))
	fD = *(*int64)(unsafe.Add(a, uint32(dp+j<<3)))
	bG = Fn23176(m, b - -64, fD*base.I64_extend_i32_s(C))
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	aI = Fn25405(m, 12)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if aI == 0 {
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+j<<2)))
	Fn23428(m, b, dt+8, l4)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn23606(m, aI, b, l4)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24872(m, dw)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < bH {
		goto bA
	}
bB:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if dB == 0 {
		goto C
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, dC)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
C:
	aL = Fn25405(m, 112)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	if aL != 0 {
		goto bC
	}
bD:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	bN = 2
	dI = *(*int32)(unsafe.Add(a, uint32(dH+j<<(uint(bN)%32))))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dG+dJ<<(uint(bN)%32)))) = aL
	dK = Fn23181(m, bG)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto ao
bA:
	bI = 0
	aJ = bI
	bJ = bI
	bK = bH
bE:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(dy+aJ)))
	if bL != 0 {
		goto bF
	}
	aK = bK
bG:
	bM = bJ + 1
	if bM < aK {
		aJ = aJ + 4
		bJ = bM
		bK = aK
		goto bE
	}
	goto bB
bF:
	Fn24872(m, bL)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = dA
	goto bG
bC:
	Fn23442(m, aL, bG, aI, l4)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto bD
ak:
	bQ = 0
	aN = bQ
	bR = bQ
	bS = bP
bH:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(dU+aN)))
	if bT != 0 {
		goto bI
	}
	aO = bS
bJ:
	bU = bR + 1
	if bU < aO {
		aN = aN + 4
		bR = bU
		bS = aO
		goto bH
	}
	goto al
bI:
	Fn24872(m, bT)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = dW
	goto bJ
am:
	Fn23442(m, aP, bO, aM, l4)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto an
aq:
	if v == 8 {
		goto bK
	}
	w = v << 1
bL:
	if w <= 0 {
		aS = bZ
		goto w
	}
	aQ = Fn25405(m, w<<2)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if aQ == 0 {
		aS = bZ
		goto w
	}
	if v <= 0 {
		goto D
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v < b0 {
		goto bM
	}
	aR = b0
bN:
	if aR < w {
		goto bO
	}
	b1 = w
bP:
	b2 = b1 << 2
	if b2 == 0 {
		goto D
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aQ, ed, b2)
D:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ee != 0 {
		goto bQ
	}
bR:
	eh = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(eh)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aQ
	goto ar
bK:
	w = 32
	goto bL
bM:
	aR = v
	goto bN
bO:
	b1 = aR
	goto bP
bQ:
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25407(m, ef)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto bR
as:
	ej = Fn23443(m, K, ea)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto at
au:
	eo = *(*int32)(unsafe.Add(a, uint32(aT)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	m.T0[ep].(func(*base.Module, int32))(m, aT)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto av
aw:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn25407(m, ev)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto x
	goto x
}
func Fn25691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Y, aS, j, aT, b, e, o, s, Z, aU, aa, t, aV, ab, aW, aX int32
	var aY, ac, aZ, ad, u, a0, ae, v, a1, I, af, p, a2, a3, ag, J int32
	var a4, a5, w, a6, ah, a7, ai, aj, K, ak, al, a8, L, am, an, a9 int32
	var ao, ba, ap, aq, bb, ar, bc, bd, be, f, bf, bg, q, c, k, as int32
	var g, bh, bi, N, bj, x, y, bk, bl, at, bm, bn, O, bo, bp, au int32
	var av, z, bq, br, bs, bt, aw, bu, bv, A, bw, ax, bx, by, P, bz int32
	var bA, bB, B, bC, h, bD, bE, bF, bG, C, bH, ay, bI, az, aA, Q int32
	var aB, aC, bJ, R, aD, aE, bK, aF, bL, aG, bM, D, bN, aH, bO, i int32
	var l, n, aI, E, bP, bQ, bR, bS, aJ, bT, bU, bV, bW, S, bX, bY int32
	var F, aK, bZ, b0, b1, b2, G, b3, H, b4, aL, b5, b6, T, b7, b8 int32
	var b9, r, U, ca, cb, aM, aN, cc, cd, aO, ce, aP, cf, cg, ch, ci int32
	var aQ, aR, V, W, cj, X, ck, cl, cm, cn, co, cp, cq, d int32
	Y = 0
	aS = m.G0
	j = aS - 16
	m.G0 = j
	aT = *(*int32)(unsafe.Add(a, uint32(l6)))
	if Y < aT {
		d = Y
		goto a
	}
	if uint32(l2) <= uint32(l1) {
		goto q
	}
	b = l1
f:
	e = b + 1
	o = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	s = o & 255
	if 0 <= o {
		goto r
	}
	if e == l2 {
		f = e
		goto b
	}
	if 4294967264 <= uint32(o) {
		goto s
	}
	if uint32(o) < 4294967234 {
		f = e
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ar = (bb ^ -128) & 255
	if 63 < uint32(ar) {
		f = e
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(bd+s&31<<1))))
	q = be + ar
	c = b + 2
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(as+q<<1))))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(bh) <= uint32(g) {
		goto t
	}
	aH = -1
	if l3 == 0 {
		i = g
		l = aH
		goto j
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(g) < uint32(bO) {
		d = b
		goto a
	}
	i = g
	l = aH
j:
	n = i & 65535
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(n) < uint32(aI) {
		goto u
	}
	if n != aI {
		goto v
	}
w:
	if 0 <= l {
		r = l
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch b ^ -1 + c {
	case 0:
		r = H
		goto e
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	default:
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = j + 16
	return d
q:
	d = l1
	goto a
A:
	d = c
	goto a
r:
	q = s
	c = e
	goto d
b:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	q = bg - 1
	c = f
	goto d
s:
	if uint32(o) <= 4294967279 {
		goto B
	}
	if 4294967284 < uint32(o) {
		f = e
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ac)>>4))+uint32(_consts[68]))))
	ad = s - 240
	if int32(uint32(aZ)>>(uint(ad)%32))&1 == 0 {
		f = e
		goto b
	}
	u = b + 2
	if u == l2 {
		f = u
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = (a0 ^ -128) & 255
	if 63 < uint32(ae) {
		f = u
		goto b
	}
	v = b + 3
	if v == l2 {
		f = v
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	I = (a1 ^ -128) & 255
	if 63 < uint32(I) {
		f = v
		goto b
	}
	af = ac&63 | ad<<6
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+20)))
	if uint32(a2) <= uint32(af) {
		goto C
	}
	ag = af << 12
	J = ae<<6 | I | ag
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if a4 <= J {
		goto D
	}
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+22)))
	if a6 != 0 {
		goto E
	}
	ah = 2040
F:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(w+ag>>14<<1+ah))))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(w+int32(uint32(J)>>8)&62+a7<<1))))
	aj = ai & 65535
	K = int32(uint32(J) >> 4)
	ak = K & 31
	if 0 <= ai {
		goto G
	}
	L = 1
	am = 2
	an = w + aj&32767<<(uint(L)%32) + K&24<<(uint(L)%32) + int32(uint32(ak)>>(uint(am)%32))&6
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	ao = K & 7 << (uint(L) % 32)
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(an+ao)+2)))
	ap = a9<<(uint(ao+am)%32)&196608 | ba
H:
	aq = ap + I&15
I:
	q = aq
	c = b + 4
	goto d
B:
	Z = s & 15
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[69]))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if int32(uint32(aU)>>(uint(int32(uint32(aa)>>5))%32))&1 == 0 {
		f = e
		goto b
	}
	t = b + 2
	if t == l2 {
		f = t
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ab = (aV ^ -128) & 255
	if 63 < uint32(ab) {
		f = t
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX+Z<<7+aa&63<<1))))
	q = aY + ab
	c = b + 3
	goto d
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = a3 - 2
	c = b + 4
	goto d
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aq = a5 - 2
	goto I
E:
	ah = 128
	goto F
G:
	al = 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(w+ak<<(uint(al)%32)+aj<<(uint(al)%32)))))
	ap = a8
	goto H
g:
	if uint32(c) < uint32(l2) {
		b = c
		goto f
	}
	goto A
l:
	switch l3 - 1 {
	case 0:
		goto J
	case 1:
		goto K
	default:
		goto g
	}
L:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(n) < uint32(aQ) {
		goto M
	}
	aR = ci + (i - aQ)
N:
	V = ch + aR&65534
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if W&128 != 0 {
		goto O
	}
	X = 0
P:
	if base.B2i32(X&255 == 0)&base.B2i32(l3 == 1) != 0 {
		d = b
		goto a
	}
	ck = Fn25674(m, l5, V+2, W&31, 1, X&255, int32(uint32(W)>>8), l6)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto c
	}
	if ck != 0 {
		goto l
	}
	d = 0
	goto a
e:
	U = r - 44032
	ca = base.I32_div_s(U, int32(588))
	cb = ca + 4352
	*(*uint16)(unsafe.Add(a, uint32(j)+10)) = uint16(cb)
	aM = 28
	aN = base.I32_div_s(U, aM)
	cc = base.I32_rem_s(aN, int32(21))
	cd = cc + 4449
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(cd)
	aO = U - aN*aM
	if aO != 0 {
		goto Q
	}
	aP = j + 14
R:
	cf = Fn25676(m, l5, j+10, aP, l6)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto c
	}
	if cf != 0 {
		goto l
	}
	d = 0
	goto a
x:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	r = b9&63 | H&31<<6
	goto e
t:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(bi) <= uint32(g) {
		goto S
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(bv) <= uint32(g) {
		i = g
		l = -1
		goto j
	}
	if l3 != 0 {
		d = b
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch b ^ -1 + c {
	case 0:
		B = A
		goto h
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	default:
		goto k
	}
S:
	N = 1
	bj = base.B2i32(l3 != N)
	if 64511 < uint32(g) {
		goto W
	}
	x = 0
X:
	if bj|x&255 == 0 {
		d = b
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch b ^ -1 + c {
	case 0:
		z = y
		goto i
	case 1:
		goto Y
	case 2:
		goto Z
	case 3:
		goto aa
	default:
		goto k
	}
W:
	x = int32(uint32(g) >> (uint(N) % 32))
	goto X
o:
	if aw == 0 {
		goto ab
	}
	if l3 != N {
		goto g
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+24)))
	if 2 <= uint32(bu) {
		goto g
	}
	d = c
	goto a
ac:
	bs = Fn25673(m, l5, av, x&255, l6)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto c
	}
	aw = bs
	goto o
i:
	bq = Fn25675(m, l5, z, x&255, l6)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	aw = bq
	goto o
aa:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	O = 63
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	au = bp&O<<12 | y&7<<18
	av = bn&O | bo&O<<6 | au
	if 65535 < uint32(au) {
		goto ac
	}
	z = av
	goto i
Z:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	at = 63
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	z = bl&at | (y<<12&61440 | bm&at<<6)
	goto i
Y:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	z = bk&63 | y&31<<6
	goto i
c:
	return 0
ab:
	d = 0
	goto a
h:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	h = B + int32(uint32(g)>>3) - bC
	if uint32(h) <= 65535 {
		goto ad
	}
	if uint32(h) <= 1114111 {
		goto ae
	}
	bM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	D = bM - 1
m:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(as+D<<1))))
	i = bN
	l = h
	goto j
T:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	B = bB&63 | A&31<<6
	goto h
V:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	P = 63
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	B = by&P | (bz&P<<12 | A&7<<18 | bA&P<<6)
	goto h
U:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ax = 63
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	B = bw&ax | (A<<12&61440 | bx&ax<<6)
	goto h
ad:
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(bD+int32(uint32(h)>>5)&134217726))))
	D = bE + h&63
	goto m
ae:
	bF = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if bF <= h {
		goto af
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+22)))
	if bH != 0 {
		goto ag
	}
	ay = 2040
ah:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(C+h>>14<<1+ay))))
	az = int32(*(*int16)(unsafe.Add(a, uint32(C+int32(uint32(h)>>8)&62+bI<<1))))
	aA = az & 65535
	Q = int32(uint32(h) >> 4)
	aB = Q & 31
	if 0 <= az {
		goto ai
	}
	R = 1
	aD = 2
	aE = C + aA&32767<<(uint(R)%32) + Q&24<<(uint(R)%32) + int32(uint32(aB)>>(uint(aD)%32))&6
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	aF = Q & 7 << (uint(R) % 32)
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aE+aF)+2)))
	aG = bK<<(uint(aF+aD)%32)&196608 | bL
aj:
	D = aG + h&15
	goto m
af:
	bG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	D = bG - 2
	goto m
ag:
	ay = 128
	goto ah
ai:
	aC = 1
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(C+aB<<(uint(aC)%32)+aA<<(uint(aC)%32)))))
	aG = bJ
	goto aj
u:
	if l < 0 {
		goto ak
	}
	F = l
al:
	if 65535 < uint32(F) {
		goto am
	}
	aK = F
an:
	bZ = Fn25675(m, l5, aK, 0, l6)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto c
	}
	G = bZ
n:
	if G != 0 {
		goto l
	}
	d = 0
	goto a
am:
	b1 = Fn25673(m, l5, F, 0, l6)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto c
	}
	G = b1
	goto n
ak:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch b ^ -1 + c {
	case 0:
		aK = E
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
	default:
		goto k
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	S = 63
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	F = bW&S | (bX&S<<12 | E&7<<18 | bY&S<<6)
	goto al
ap:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aJ = 63
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bU = Fn25675(m, l5, bS&aJ|(E<<12&61440|bT&aJ<<6), 0, l6)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	G = bU
	goto n
ao:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bQ = Fn25675(m, l5, bP&63|E&31<<6, 0, l6)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto c
	}
	G = bQ
	goto n
v:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if n != b3|1 {
		goto L
	}
	goto w
z:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	T = 63
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	r = b6&T | (b7&T<<12 | H&7<<18 | b8&T<<6)
	goto e
y:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aL = 63
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	r = b4&aL | (H<<12&61440 | b5&aL<<6)
	goto e
Q:
	ce = aO + 4519
	*(*uint16)(unsafe.Add(a, uint32(j)+14)) = uint16(ce)
	aP = j + 16
	goto R
M:
	aR = i
	goto N
O:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(V-1))))
	X = cj
	goto P
J:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+24)))
	if uint32(cq) < 2 {
		goto aq
	}
	if uint32(c) < uint32(l2) {
		b = c
		goto f
	}
	d = c
	goto a
K:
	if i&1 == 0 {
		goto g
	}
	if l4 == 0 {
		goto ar
	}
	if n == 1 {
		goto as
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(n) < uint32(cm) {
		goto p
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(cn) <= uint32(n) {
		goto p
	}
	if uint32(i&6) < 3 {
		goto at
	}
	if uint32(c) < uint32(l2) {
		b = c
		goto f
	}
	d = c
	goto a
ar:
	d = c
	goto a
as:
	d = c
	goto a
p:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(co+i&65534))))
	if uint32(cp) < 512 {
		goto au
	}
	if uint32(c) < uint32(l2) {
		b = c
		goto f
	}
	d = c
	goto a
at:
	d = c
	goto a
au:
	d = c
	goto a
aq:
	d = c
	goto a
}
