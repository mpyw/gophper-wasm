//go:build !arm64 && !amd64

package p79

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p78"
	"math"
	"unsafe"
)

func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var r, o, d, a3, ad, ae, a4, af, L, ag, a5, a6, a7, a8, ah, a9 int32
	var p, ba, s, bb, j, bc, bd, N, be, ai, aj, ak, O, al, am, an int32
	var ao, bf, ap, t, b, aq, k, x, P, Q, bg, bh, y, bi, bj, ar int32
	var bk, bl, as, at, au, bm, bn, bo, bp, bq, br, bs, av, bt, bu, bv int32
	var aw, bw, c, bx, ax, ay, E, l, z, by, R, bz, bA, az, bB, bC int32
	var bD, u, bE, bF, v, bG, bH, aA, aB, bI, bJ, bK, bL, aC, bM, aD int32
	var bN, aE, bO, aF, bP, bQ, i, A, F, S, aG, aH, bR, bS, bT, aI int32
	var bU, G, e, bV, aJ, aK, bW, bX, bY, H, bZ, aL, aM, aN, b0, T int32
	var aO, b1, aP, b2, aQ, aR, aS, b3, b4, U, b5, aT, I, V, W, X int32
	var Y, h, Z, J, aa, b6, b7, b8, ab, q, b9, ca, B, cb, cc, w int32
	var cd, aU, aV, aW, aX, ce, cf, C, aY, cg, f, n, aZ, K, D, ch int32
	var ci, a0, cj, g, ck, cl, ac, a1 int32
	var a2 int64
	_ = bq
	r = 0
	o = m.G0
	d = o + -64
	m.G0 = d
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ad == r {
		af = r
		goto i
	}
	ae = Fn647(m, ad, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if ae != 0 {
		af = ae
		goto i
	}
	a1 = 0
u:
	m.G0 = d - -64
	return a1
i:
	L = a3 + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = 0
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if ag != 0 {
		goto j
	}
	if 32 < uint32(L) {
		goto j
	}
	a5 = 1
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	p = a6
v:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = p + 56
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = l1 + 16
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bd = *(*int32)(unsafe.Add(a, _consts[3]))
	N = Fn624(m, bb, j, bc, 0, (ba^-1)<<11&1073741824, p, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if N < 0 {
		goto k
	}
	if l4 == 0 {
		goto k
	}
	ai = l4
	aj = r
	ak = r
	O = N
	al = 0
	am = r
	an = j
w:
	if O == 0 {
		goto x
	}
	ap = O
y:
	t = 1 - ai
	b = aj
	aq = ak
	k = ap
	x = al
	P = am
	Q = an
z:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(bg) < uint32(bh) {
		goto A
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = bl + 1
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(p)+20))
	au = Fn11256(m, k+base.B2i32(at != 0))
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = au
	bn = Fn649(m, au, j, s, af, L, k, at, l6)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == -1 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l2)+36)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = o + -16
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = o + -32
	bq = Fn10030(m, l2, l3)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn11796(m, o+-32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if av != 6 {
		goto C
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+48))
	c = bt
D:
	if c == 0 {
		f = b
		n = k
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = bx + 24
	ay = x - aq + as
	a2 = base.I64_extend_i32_u(ax) + base.I64_extend_i32_u(ay)
	if uint64(a2) < 4294967296 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ax
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	Fn11865(m, aF, 9228203, d)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(ag)
	a1 = ac
	goto u
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, _consts[4]))
	ah = Fn621(m, a7, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if ah != 0 {
		p = ah
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 1
	ac = 0
	goto e
b:
	ck = *(*int32)(unsafe.Add(a, _consts[2]))
	if p == ck {
		ac = g
		goto e
	}
	Fn622(m, p)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ac = g
	goto e
c:
	switch n + 53 {
	case 0:
		goto F
	default:
	case 6:
		K = 2
		goto f
	case 17:
		goto G
	}
	if uint32(n+23) < 21 {
		goto H
	}
	aZ = 1
I:
	K = aZ
f:
	*(*int32)(unsafe.Add(a, _consts[0])) = K
	D = 0
	if f == D {
		g = D
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ch&64 != 0 {
		g = D
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = ci - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		g = D
		goto b
	}
	Fn9438(m, f)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	g = D
	goto b
g:
	if h == 0 {
		goto J
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = b8 - Z
	q = ab + J
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if b9&64 != 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if ca != 1 {
		goto l
	}
	B = Fn9490(m, h, 1, q, 24)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	cc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cc & -513
	C = B
m:
	aY = C + 16
	if ab != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = q
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(q+aY))) = uint8(cg)
	g = C
	goto b
n:
	if W == -1 {
		h = I
		Z = V
		J = X
		aa = Y
		goto g
	}
	if aT != 0 {
		f = I
		n = W
		goto c
	}
	h = I
	Z = V
	J = X
	aa = Y
	goto g
k:
	aT = l4
	I = r
	V = r
	W = N
	X = 0
	Y = j
	goto n
M:
	aT = 0 - t
	I = i
	V = e
	W = U
	X = G
	Y = aS
	goto n
x:
	ao = 0
	Fn8924(m, ao, 8, 8535820, ao)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ap = L
	goto y
o:
	aS = e + j
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b4 = *(*int32)(unsafe.Add(a, _consts[3]))
	U = Fn624(m, b3, j, aQ, aR, 1073741824, p, b4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if 0 <= U {
		goto N
	}
O:
	goto M
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = b2
	aR = e
	goto o
Q:
	if base.B2i32(H != -1)&base.B2i32(aJ != 1) != 0 {
		f = i
		n = H
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(aN) <= uint32(e) {
		h = i
		Z = e
		J = G
		aa = aK
		goto g
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if b0&8 != 0 {
		goto R
	}
	aP = 1
S:
	aQ = aN
	aR = aP + e
	goto o
A:
	*(*int32)(unsafe.Add(a, _consts[0])) = 1
	y = 0
	if b == y {
		g = y
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bi&64 != 0 {
		g = y
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = bj - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		g = y
		goto b
	}
	Fn9438(m, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	g = y
	goto b
B:
	Fn11796(m, o+-32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	f = b
	n = k
	goto c
p:
	Fn11796(m, o+-16)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c = aw
	goto D
T:
	bu = Fn11641(m, o+-16)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	aw = bu
	goto p
C:
	if av != 0 {
		goto T
	}
	aw = 0
	goto p
d:
	F = j + as - Q
	if 0 < F {
		goto U
	}
	S = x
V:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aG != 0 {
		goto W
	}
X:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bS&64 != 0 {
		goto q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = bT - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto q
	}
	Fn9438(m, c)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
q:
	G = bR + S
	e = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	if e != bV {
		goto P
	}
	aJ = t + 1
	aK = e + j
	bW = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bY = *(*int32)(unsafe.Add(a, _consts[3]))
	H = Fn624(m, bW, j, bX, e, -1073741816, p, bY)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aL = 0
	if t != 0 {
		goto Y
	}
	aM = aL
Z:
	if aM != 0 {
		t = aJ
		b = i
		aq = e
		k = H
		x = G
		P = A
		Q = aK
		goto z
	}
	goto Q
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 24
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	Fn11865(m, 1, 9228203, o+-48)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	E = base.I32_wrap_i64(a2) - 24
	if uint32(E) < uint32(P) {
		i = b
		A = P
		goto d
	}
	if 2147483636 <= uint32(E) {
		goto aa
	}
	l = E << 1
	if b == 0 {
		goto ab
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bC&64 != 0 {
		goto r
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	if bD != 1 {
		goto r
	}
	u = Fn9502(m, b, 1, l, 24)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if u == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	bF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bF & -513
	i = u
	A = l
	goto d
ab:
	z = Fn9497(m, l&-8+24)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if z != 0 {
		goto ac
	}
	R = 0
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bz&64 != 0 {
		f = R
		n = k
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	az = bA - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		f = R
		n = k
		goto c
	}
	Fn9438(m, c)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	f = R
	n = k
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	i = z
	A = l
	goto d
s:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bK&64 != 0 {
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = bL - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto t
	}
	Fn9438(m, c)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
t:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aD&64 != 0 {
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = bN - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		goto h
	}
	if aD&128 != 0 {
		goto ad
	}
	Fn9438(m, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
h:
	f = 0
	n = k
	goto c
r:
	v = Fn9497(m, l&-8+24)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if v == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = bH + 1
	if aA != 0 {
		goto ae
	}
af:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bI&64 == 0 {
		goto ag
	}
ah:
	i = v
	A = l
	goto d
ae:
	aB = 16
	base.MemoryCopy(m, v+aB, b+aB, aA)
	goto af
ag:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ - 1
	goto ah
ad:
	Fn27978(m, b)
	a = m.M
	goto h
U:
	if F != 0 {
		goto ai
	}
aj:
	S = F + x
	goto V
ai:
	base.MemoryCopy(m, i+x+16, Q, F)
	goto aj
W:
	aH = 16
	base.MemoryCopy(m, i+S+aH, c+aH, aG)
	goto X
Y:
	aM = base.B2i32(aL <= H)
	goto Z
R:
	T = 0
ak:
	aO = T + 1
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(T+(e+(l1+17))))))
	if b1 < -64 {
		T = aO
		goto ak
	}
	aP = aO
	goto S
N:
	if t != 0 {
		ai = 0 - t
		aj = i
		ak = e
		O = U
		al = G
		am = A
		an = aS
		goto w
	}
	goto O
J:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if b6&64 != 0 {
		g = l1
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b7 + 1
	g = l1
	goto b
l:
	w = Fn9485(m, q&-8+24)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(w))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(q) < uint32(aU) {
		goto al
	}
	aV = aU
am:
	aW = aV + 1
	if aW != 0 {
		goto an
	}
ao:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ce&64 != 0 {
		C = w
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cf - 1
	C = w
	goto m
al:
	aV = q
	goto am
an:
	aX = 16
	base.MemoryCopy(m, w+aX, h+aX, aW)
	goto ao
K:
	base.MemoryCopy(m, aY+J, aa, ab)
	goto L
G:
	K = 5
	goto f
F:
	K = 3
	goto f
H:
	aZ = 4
	goto I
}
func Fn785(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, dx, b, dy, dz, dA, R, aQ, aR, dB, dC, aS, dD, S, aT, dE int32
	var aU, dF, dG, dH, dI, n, aV, D, aW, aX, dJ, u, aY, aZ, dK, dL int32
	var a0, a1, dM, a2, a3, dN, dO, dP, a4, g, dQ, dR, a5, a6, E, a7 int32
	var a8, dS, v, a9, ba, dT, dU, bb, bc, dV, bd, be, dW, dX, dY, bf int32
	var h, dZ, d0, bg, bh, F, bi, bj, d1, w, bk, bl, d2, d3, bm, bn int32
	var d4, bo, bp, d5, d6, d7, bq, i, d8, d9, T, G, H, br, bs, ea int32
	var x, bt, bu, eb, ec, bv, bw, ed, bx, by, ee, ef, eg, bz, j, eh int32
	var ei, U, bA, ej, ek, el, em, en, eo, V, W, bB, X, k, ep, eq int32
	var l, er, es, bC, et, f, eu, ev, c, ew, I, Y, ex, bD, o, p int32
	var ey, Z, aa, bE, bF, bG, ab, bH, bI, bJ, bK, bL, ac, e, ez, bM int32
	var eA, bN, eB, bO, eC, bP, eD, bQ, eE, bR, eF, bS, eG, bT, eH, bU int32
	var eI, bV, eJ, bW, eK, bX, eL, bY, eM, bZ, eN, b0, eO, ad, b1, b2 int32
	var b3, J, K, b4, ae, q, b5, b6, b7, b8, d, b9, ca, cb, eP, cc int32
	var eQ, cd, eR, ce, eS, cf, eT, cg, eU, ch, eV, ci, eW, cj, eX, ck int32
	var eY, cl, eZ, cm, e0, cn, e1, co, e2, cp, e3, cq, cr, e4, L, af int32
	var cs, ct, N, ag, y, ah, ai, cu, cv, cw, aj, cx, cy, cz, ak, cA int32
	var cB, e5, al, cC, cD, cE, cF, am, an, cG, r, cH, cI, e6, cJ, e7 int32
	var cK, e8, cL, e9, ao, cM, cN, cO, z, ap, cP, fa, cQ, cR, aq, cS int32
	var cT, cU, ar, cV, cW, fb, as, cX, cY, cZ, c0, at, au, c1, s, c2 int32
	var c3, fc, c4, fd, c5, fe, c6, ff, av, c7, c8, c9, aw, ax, da, fg int32
	var fh, db, dc, dd, ay, de, fi, df, fj, az, dg, fk, O, fl, P, aA int32
	var aB, fm, fn, aC, A, dh, aD, aE, aF, aG, di, aH, B, aI, fo, aJ int32
	var dj, fp, aK, dk, dl, t, dm, dn, C, do, aL, fq, aM, dp, fr, dq int32
	var fs, aN, dr, ft, ds, dt, du, dv, aO, aP, fu, dw, fv int32
	_ = en
	Q = 0
	dx = m.G0
	b = dx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 76
	dz = Fn9560(m, dy, 9131331, b - -64)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if dz != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		n = 23159960
		goto j
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if aQ == 8 {
		goto y
	}
	S = R
	aT = aQ
z:
	if aT&255 == 7 {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(S)))
	dF = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+56))
	dH = m.T0[dG].(func(*base.Module, int32) int32)(m, aU)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	n = dH
j:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(aV)
	D = Fn11250(m, n, 8713665, 5)
	a = m.M
	if D == aV {
		goto k
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aW == 12 {
		goto B
	}
	u = D
	aY = aW
C:
	if aY&255 == 0 {
		goto k
	}
	aZ = Fn11630(m, u, b+95)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	if dL == 1 {
		goto D
	}
	if 4294967284 < uint32(aZ-10) {
		a5 = aZ
		goto l
	}
	Fn11873(m, 9159638, 0)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
y:
	aR = 0
	Fn8924(m, aR, 8192, 8938237, aR)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, _consts[5]))
	if dC != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	S = aS
	aT = dD
	goto z
A:
	dE = *(*int32)(unsafe.Add(a, uint32(S)))
	n = dE
	goto j
l:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(a6)
	E = Fn11250(m, n, 8397539, 6)
	a = m.M
	if E == a6 {
		goto m
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if a7 == 12 {
		goto E
	}
	v = E
	a9 = a7
F:
	if a9&255 == 0 {
		goto m
	}
	ba = Fn11630(m, v, b+95)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	if dU == 1 {
		goto G
	}
	if 4294967286 < uint32(ba-10) {
		bg = ba
		goto n
	}
	Fn11873(m, 9159694, 0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto b
k:
	a5 = -1
	goto l
B:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+8)))
	u = aX
	aY = dJ
	goto C
D:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if a0 == 10 {
		goto H
	}
	a2 = u
	a3 = a0
I:
	switch a3&255 - 2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	case 8, 9, 13, 15:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	case 12:
		goto U
	case 14:
		goto V
	case 16:
		goto W
	case 17:
		goto X
	default:
		a4 = 8710061
	}
Y:
	g = a4
c:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8713665
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 5
	Fn9532(m, 2, 8678595, b+48)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto b
W:
	a4 = 8704188
	goto Y
K:
	g = 8779819
	goto c
J:
	g = 8799752
	goto c
R:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	g = 8493834
	goto c
V:
	g = 8894789
	goto c
U:
	g = 8890053
	goto c
O:
	g = 8414624
	goto c
T:
	g = 8837936
	goto c
S:
	g = 8838188
	goto c
Q:
	g = 8868385
	goto c
N:
	g = 8757634
	goto c
M:
	g = 8493975
	goto c
L:
	g = 8459706
	goto c
P:
	dN = *(*int32)(unsafe.Add(a, uint32(a2)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	g = dP + 16
	goto c
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+16)))
	a2 = a1 + 8
	a3 = dM
	goto I
n:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(bh)
	F = Fn11250(m, n, 8424622, 6)
	a = m.M
	if F == bh {
		goto o
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if bi == 12 {
		goto Z
	}
	w = F
	bk = bi
aa:
	if bk&255 == 0 {
		goto o
	}
	bl = Fn11630(m, w, b+95)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	if d3 == 1 {
		goto ab
	}
	if 4294967287 < uint32(bl-16) {
		T = bl
		goto p
	}
	Fn11873(m, 9176235, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
m:
	bg = 8
	goto n
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+8)))
	v = a8
	a9 = dS
	goto F
G:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if bb == 10 {
		goto ac
	}
	bd = v
	be = bb
ad:
	switch be&255 - 2 {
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
	case 5:
		goto aj
	case 6:
		goto ak
	case 7:
		goto al
	case 8, 9, 13, 15:
		goto am
	case 10:
		goto an
	case 11:
		goto ao
	case 12:
		goto ap
	case 14:
		goto aq
	case 16:
		goto ar
	case 17:
		goto as
	default:
		bf = 8710061
	}
at:
	h = bf
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8397539
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 6
	Fn9532(m, 2, 8678595, b+32)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto b
ar:
	bf = 8704188
	goto at
af:
	h = 8779819
	goto d
ae:
	h = 8799752
	goto d
am:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	h = 8493834
	goto d
aq:
	h = 8894789
	goto d
ap:
	h = 8890053
	goto d
aj:
	h = 8414624
	goto d
ao:
	h = 8837936
	goto d
an:
	h = 8838188
	goto d
al:
	h = 8868385
	goto d
ai:
	h = 8757634
	goto d
ah:
	h = 8493975
	goto d
ag:
	h = 8459706
	goto d
ak:
	dW = *(*int32)(unsafe.Add(a, uint32(bd)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	h = dY + 16
	goto d
ac:
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+16)))
	bd = bc + 8
	be = dV
	goto ad
p:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(G)
	H = Fn11250(m, n, 8404103, 8)
	a = m.M
	if H == G {
		U = G
		goto h
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if br == 12 {
		goto au
	}
	x = H
	bt = br
av:
	if bt == 0 {
		U = G
		goto h
	}
	bu = Fn11630(m, x, b+95)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	if ec == 1 {
		goto aw
	}
	if uint32(bu) < 5 {
		U = bu
		goto h
	}
	Fn11873(m, 9009243, 0)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto b
o:
	T = 15
	goto p
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+8)))
	w = bj
	bk = d1
	goto aa
ab:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if bm == 10 {
		goto ax
	}
	bo = w
	bp = bm
ay:
	switch bp&255 - 2 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto aE
	case 6:
		goto aF
	case 7:
		goto aG
	case 8, 9, 13, 15:
		goto aH
	case 10:
		goto aI
	case 11:
		goto aJ
	case 12:
		goto aK
	case 14:
		goto aL
	case 16:
		goto aM
	case 17:
		goto aN
	default:
		bq = 8710061
	}
aO:
	i = bq
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8424622
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	Fn9532(m, 2, 8678595, b+16)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto b
aM:
	bq = 8704188
	goto aO
aA:
	i = 8779819
	goto e
az:
	i = 8799752
	goto e
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	i = 8493834
	goto e
aL:
	i = 8894789
	goto e
aK:
	i = 8890053
	goto e
aE:
	i = 8414624
	goto e
aJ:
	i = 8837936
	goto e
aI:
	i = 8838188
	goto e
aG:
	i = 8868385
	goto e
aD:
	i = 8757634
	goto e
aC:
	i = 8493975
	goto e
aB:
	i = 8459706
	goto e
aF:
	d5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	i = d7 + 16
	goto e
ax:
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+16)))
	bo = bn + 8
	bp = d4
	goto ay
h:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+88))
	switch bA - 15 {
	case 0, 16:
		goto q
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto aP
	default:
	}
	if bA == -15 {
		goto q
	}
aP:
	Fn9533(m, 1, 9104650, 0)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto b
au:
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	x = bs
	bt = ea
	goto av
aw:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if bv == 10 {
		goto aQ
	}
	bx = x
	by = bv
aR:
	switch by&255 - 2 {
	case 0:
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
	case 8, 9, 13, 15:
		goto a0
	case 10:
		goto a1
	case 11:
		goto a2
	case 12:
		goto a3
	case 14:
		goto a4
	case 16:
		goto a5
	case 17:
		goto a6
	default:
		bz = 8710061
	}
a7:
	j = bz
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8404103
	*(*int32)(unsafe.Add(a, uint32(b))) = 8
	Fn9532(m, 2, 8678595, b)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto b
a5:
	bz = 8704188
	goto a7
aT:
	j = 8779819
	goto f
aS:
	j = 8799752
	goto f
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	j = 8493834
	goto f
a4:
	j = 8894789
	goto f
a3:
	j = 8890053
	goto f
aX:
	j = 8414624
	goto f
a2:
	j = 8837936
	goto f
a1:
	j = 8838188
	goto f
aZ:
	j = 8868385
	goto f
aW:
	j = 8757634
	goto f
aV:
	j = 8493975
	goto f
aU:
	j = 8459706
	goto f
aY:
	ee = *(*int32)(unsafe.Add(a, uint32(bx)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	j = eg + 16
	goto f
aQ:
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+16)))
	bx = bw + 8
	by = ed
	goto aR
q:
	ek = Fn780(m, n, b+84, b+80)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek == 0 {
		goto b
	}
	em = *(*int32)(unsafe.Add(a, _consts[6]))
	en = Fn9569(m, l1, em)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(V-52))) = 435
	*(*int32)(unsafe.Add(a, uint32(V-56))) = 436
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bB = 15
	if W < 0 {
		goto a8
	}
	X = W + T - bB
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	k = V - 88
	ep = Fn13277(m, k, a5, 8, X, bg, U)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ep != 0 {
		goto ba
	}
	if l == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto g
	}
	eu = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if eu == 0 {
		goto g
	}
	ev = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if ev == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if c == 0 {
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if ew != k {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch I - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto r
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		goto g
	default:
	}
	if I == 666 {
		goto r
	}
	if I != 42 {
		goto g
	}
r:
	if l == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	switch Y - 1 {
	case 0:
		goto bb
	case 1:
		goto g
	default:
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if fi != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(f) < uint32(df) {
		goto bc
	}
	if Y != 0 {
		P = df
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	az = fj<<1 - 2
	dg = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fk = 0
	*(*uint16)(unsafe.Add(a, uint32(az+dg))) = uint16(fk)
	if az != 0 {
		goto bd
	}
be:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = O
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = O
	fl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	P = fl
s:
	aA = P
	aB = l + (f - P)
t:
	fm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aA
	fn = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	Fn13280(m, c)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if 3 <= uint32(aC) {
		goto bf
	}
	aP = aC
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = aP
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = fm
	*(*int32)(unsafe.Add(a, uint32(k))) = fn
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	fu = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dw = fu + aP
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dw
g:
	Fn9438(m, l)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	goto b
a8:
	X = W - T + bB
	goto a9
ba:
	Fn9438(m, l)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn11796(m, l1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bC = 0
	Fn8924(m, bC, 2, 8434922, bC)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
bb:
	if I != 42 {
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if ex != 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)+48))
	o = bD & 65535
	p = int32(uint32(bD) >> 16)
	if f == 1 {
		goto bh
	}
	if l != 0 {
		goto bi
	}
	dd = 1
bj:
	ay = dd
u:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ay
	de = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if uint32(de) <= uint32(f) {
		P = de
		goto s
	}
	aA = f
	aB = l
	goto t
bh:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	Z = o + ey
	if 65520 < uint32(Z) {
		goto bk
	}
	aa = Z
bl:
	bE = aa + p
	bF = bE << 16
	if 65520 < uint32(bE) {
		goto bm
	}
	bG = bF
bn:
	ay = bG | aa
	goto u
bk:
	aa = Z - 65521
	goto bl
bm:
	bG = bF + 983040
	goto bn
bi:
	if 16 <= uint32(f) {
		goto bo
	}
	if f == 0 {
		z = o
		ap = p
		goto v
	}
	cv = f & 3
	if cv == 0 {
		goto bp
	}
	cw = f
	aj = l
	cx = o
	cy = p
	cz = cv
bq:
	ak = 1
	cA = aj + ak
	cB = cw - ak
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	al = cx + e5
	cC = al + cy
	cD = cz - ak
	if cD != 0 {
		cw = cB
		aj = cA
		cx = al
		cy = cC
		cz = cD
		goto bq
	}
	cE = cB
	cF = cA
	am = al
	an = cC
br:
	if uint32(f) < 4 {
		z = am
		ap = an
		goto v
	}
	cG = cE
	r = cF
	cH = am
	cI = an
bs:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	cJ = cH + e6
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	cK = cJ + e7
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	cL = cK + e8
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	ao = cL + e9
	cM = ao + (cL + (cK + (cI + cJ)))
	cN = 4
	cO = cG - cN
	if cO != 0 {
		cG = cO
		r = r + cN
		cH = ao
		cI = cM
		goto bs
	}
	z = ao
	ap = cM
v:
	cP = 65521
	fa = base.I32_rem_u_s(ap, cP)
	if 65520 < uint32(z) {
		goto bt
	}
	cQ = z
bu:
	ay = fa<<16 | cQ
	goto u
w:
	dd = dc<<16 | db
	goto bj
i:
	da = 65521
	fg = base.I32_rem_u_s(ax, da)
	fh = base.I32_rem_u_s(aw, da)
	db = fh
	dc = fg
	goto w
x:
	if uint32(y) < 4 {
		aw = at
		ax = au
		goto i
	}
	c1 = cZ
	s = c0
	c2 = at
	c3 = au
bv:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	c4 = c2 + fc
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	c5 = c4 + fd
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	c6 = c5 + fe
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	av = c6 + ff
	c7 = av + (c6 + (c5 + (c3 + c4)))
	c8 = 4
	c9 = c1 - c8
	if c9 != 0 {
		c1 = c9
		s = s + c8
		c2 = av
		c3 = c7
		goto bv
	}
	aw = av
	ax = c7
	goto i
bw:
	cR = y
	aq = ag
	cS = ah
	cT = ai
	cU = cu
bx:
	ar = 1
	cV = aq + ar
	cW = cR - ar
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	as = cS + fb
	cX = as + cT
	cY = cU - ar
	if cY != 0 {
		cR = cW
		aq = cV
		cS = as
		cT = cX
		cU = cY
		goto bx
	}
	cZ = cW
	c0 = cV
	at = as
	au = cX
	goto x
bo:
	if 5552 <= uint32(f) {
		goto by
	}
	b5 = l
	b6 = f
	b7 = o
	b8 = p
bz:
	d = b5
	b9 = b6
	ca = b7
	cb = b8
bA:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cc = ca + eP
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	cd = cc + eQ
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	ce = cd + eR
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	cf = ce + eS
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	cg = cf + eT
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ch = cg + eU
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	ci = ch + eV
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	cj = ci + eW
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	ck = cj + eX
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	cl = ck + eY
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	cm = cl + eZ
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	cn = cm + e0
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	co = cn + e1
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	cp = co + e2
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	cq = cp + e3
	cr = 15
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+cr))))
	L = cq + e4
	af = cc + cb + cd + ce + cf + cg + ch + ci + cj + ck + cl + cm + cn + co + cp + cq + L
	cs = 16
	ct = d + cs
	N = b9 - cs
	if uint32(cr) < uint32(N) {
		d = ct
		b9 = N
		ca = L
		cb = af
		goto bA
	}
	if N == 0 {
		aw = L
		ax = af
		goto i
	}
	ag = ct
	y = N
	ah = L
	ai = af
bB:
	cu = y & 3
	if cu != 0 {
		goto bw
	}
	cZ = y
	c0 = ag
	at = ah
	au = ai
	goto x
by:
	ab = l
	bH = f
	bI = o
	bJ = p
bC:
	bK = bI
	bL = bJ
	ac = 0
bD:
	e = ab + ac
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bM = bK + ez
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	bN = bM + eA
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	bO = bN + eB
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	bP = bO + eC
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	bQ = bP + eD
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	bR = bQ + eE
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	bS = bR + eF
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	bT = bS + eG
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	bU = bT + eH
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	bV = bU + eI
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	bW = bV + eJ
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	bX = bW + eK
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	bY = bX + eL
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(e+13))))
	bZ = bY + eM
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(e+14))))
	b0 = bZ + eN
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(e+15))))
	ad = b0 + eO
	b1 = bM + bL + bN + bO + bP + bQ + bR + bS + bT + bU + bV + bW + bX + bY + bZ + b0 + ad
	b2 = ac + 16
	if b2 != 5552 {
		bK = ad
		bL = b1
		ac = b2
		goto bD
	}
	b3 = 65521
	J = base.I32_rem_u_s(b1, b3)
	K = base.I32_rem_u_s(ad, b3)
	b4 = 5552
	ae = ab + b4
	q = bH - b4
	if 5551 < uint32(q) {
		ab = ae
		bH = q
		bI = K
		bJ = J
		goto bC
	}
	if q == 0 {
		db = K
		dc = J
		goto w
	}
	if uint32(q) < 16 {
		ag = ae
		y = q
		ah = K
		ai = J
		goto bB
	}
	b5 = ae
	b6 = q
	b7 = K
	b8 = J
	goto bz
bp:
	cE = f
	cF = l
	am = o
	an = p
	goto br
bt:
	cQ = z - cP
	goto bu
bc:
	aA = f
	aB = l
	goto t
bd:
	base.MemoryFill(m, dg, int32(0), az)
	goto be
bf:
	A = aC
bE:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+84))
	di = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+88))
	B = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if A&1 != 0 {
		goto bF
	}
	aK = B
	dk = dh
	dl = A - 2
bG:
	if A != 3 {
		goto bH
	}
	du = aK
bI:
	dv = 2
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = dv
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = du
	Fn13280(m, c)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if uint32(dv) < uint32(aO) {
		A = aO
		goto bE
	}
	aP = aO
	goto bg
bF:
	aI = 1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(B+di+2))))
	aJ = int32(int64(fo)^int64(dh<<(uint(aH)%32))) & aG
	dj = aF + aJ<<(uint(aI)%32)
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(dj))))
	*(*uint16)(unsafe.Add(a, uint32(aE+B&aD<<(uint(aI)%32)))) = uint16(fp)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aJ
	*(*uint16)(unsafe.Add(a, uint32(dj))) = uint16(B)
	aK = B + aI
	dk = aJ
	dl = A - 3
	goto bG
bH:
	t = aK
	dm = dk
	dn = dl
bJ:
	C = 1
	do = t + di
	aL = 2
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(do+aL))))
	aM = int32(int64(fq)^int64(dm<<(uint(aH)%32))) & aG
	dp = aF + aM<<(uint(C)%32)
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(dp))))
	*(*uint16)(unsafe.Add(a, uint32(aE+t&aD<<(uint(C)%32)))) = uint16(fr)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aM
	*(*uint16)(unsafe.Add(a, uint32(dp))) = uint16(t)
	dq = t + C
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(do+3))))
	aN = int32(int64(fs)^int64(aM<<(uint(aH)%32))) & aG
	dr = aF + aN<<(uint(C)%32)
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	*(*uint16)(unsafe.Add(a, uint32(aE+aD&dq<<(uint(C)%32)))) = uint16(ft)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aN
	*(*uint16)(unsafe.Add(a, uint32(dr))) = uint16(dq)
	ds = t + aL
	dt = dn - aL
	if dt != 0 {
		t = ds
		dm = aN
		dn = dt
		goto bJ
	}
	du = ds
	goto bI
}
func Fn958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ak, bJ, c, al, C, am, N, an, ao, ap, aq, ar, as, O, at, au int32
	var av, aw, ax, ay, az, aA, aB, P, k, D, aC, aD, aE, aF, Q, R int32
	var bK, aG, aH, aI, r, f, g, S, aJ, bL, T, U, V, W, h, s int32
	var aK, i, e, j, aL, aM, aN, aO, l, t, aP, b, aQ, bM, aR, aS int32
	var bN, aT, aU, aV, u, n, X, aW, E, aX, aY, aZ, a0, v, o, a1 int32
	var a2, a3, a4, a5, a6, a7, Y, a8, bO, bP, a9, ba, bQ, bb, bR, bc int32
	var w, F, x, bd, be, bS, bf, bg, bh, bi, bj, bk, y, G, bl, bm int32
	var bn, bo, bp, bq, br, bs, bt, Z, H, bu, aa, bv, ab, ac, bw, bx int32
	var bT, by, bz, bA, ad, ae, I, af, ag, ah, J, z, p, ai, bB, bC int32
	var bD, bE, A, q, bF, aj, K, B, L, bG, bH, bI, d int32
	_ = bM
	ak = 0
	bJ = m.G0
	c = bJ - 16
	m.G0 = c
	if uint32(l0-324542847) <= 3970772446 {
		goto n
	}
	C = base.I32_div_u_s(l0-347687, int32(6940))
	am = C*45971 + 31524
	N = 16
	an = int32(uint32(am)>>(uint(N)%32)) + C*2744
	ao = 25920
	ap = base.I32_div_u_s(an, ao)
	aq = (ap*39616+an)<<(uint(N)%32) | am&65535
	ar = base.I32_div_u_s(aq, ao)
	as = ar*-25920 + aq
	O = ar | ap<<(uint(N)%32)
	at = l0 - 354627
	if O < at {
		goto o
	}
	k = O
	D = as
	aC = C
p:
	aD = l0 - 348071
	if k <= aD {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	bL = base.I32_rem_u_s(k, int32(7))
	T = k
	U = D
	V = bL
	W = ak
g:
	h = T
	s = U
	aK = 1
	i = V
	e = W
r:
	j = l0 - 347997
	if s <= 19439 {
		goto s
	}
	aM = 1
	aN = h + aM
	aO = i + aM
	if aO == 7 {
		aP = aN
		goto t
	}
	l = aN
	t = aO
c:
	if 5 < uint32(t) {
		b = l
		goto h
	}
	if int32(1)<<(uint(t)%32)&41 == 0 {
		b = l
		goto h
	}
	aP = l
t:
	b = aP + 1
h:
	aQ = aC * 19
	if b <= j {
		goto u
	}
	a2 = aQ + e
	*(*int32)(unsafe.Add(a, uint32(l1))) = a2
	if uint32(b) <= uint32(l0-347820) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	Y = j - b
	*(*int32)(unsafe.Add(a, uint32(l3))) = Y + 207
	a8 = 1
	bO = base.I32_rem_s(a2-a8, int32(19))
	if a8<<(uint(bO)%32)&337060 != 0 {
		goto w
	}
	if -207 < Y {
		goto b
	}
	ba = -2
x:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bQ + ba
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bb + 30
	if -30 < bb {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bR - 1
	bc = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bc + 29
	if -29 < bc {
		goto b
	}
	w = 0
	F = h - 365
	x = base.I32_div_s(F+310, int32(6940))
	if 324194849 < F {
		y = w
		G = w
		goto i
	}
	bd = x*45971 + 31524
	be = int32(uint32(bd) >> 16)
	bS = base.I32_div_u_s(be^2147483640, int32(2744))
	if uint32(bS) < uint32(x) {
		y = w
		G = w
		goto i
	}
	bf = be + x*2744
	bg = 25920
	bh = base.I32_div_u_s(bf, bg)
	bi = 16
	bj = bd&65535 | (bh*39616+bf)<<(uint(bi)%32)
	bk = base.I32_div_u_s(bj, bg)
	y = bk | bh<<(uint(bi)%32)
	G = bk*-25920 + bj
i:
	bl = F - 6630
	if y < bl {
		goto y
	}
	H = y
	bu = x
	aa = G
z:
	bv = F - 74
	if bv < H {
		af = w
		ag = H
		ah = aa
		goto j
	}
	ab = 0
	ac = 9901728
	bw = H
	bx = aa
A:
	bT = *(*int32)(unsafe.Add(a, uint32(ac)))
	by = bT*765433 + bx
	bz = 25920
	bA = base.I32_div_s(by, bz)
	ad = by - bA*bz
	ae = ab + 1
	I = bw + bA
	if 16 < uint32(ab) {
		af = ae
		ag = I
		ah = ad
		goto j
	}
	if I <= bv {
		ab = ae
		ac = ac + 4
		bw = I
		bx = ad
		goto A
	}
	af = ae
	ag = I
	ah = ad
j:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bu
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ag
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ah
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = base.I32_rem_s(z, int32(7))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai <= 19439 {
		goto B
	}
	bC = 1
	bD = z + bC
	bE = p + bC
	if bE == 7 {
		bF = bD
		goto C
	}
	A = bE
	q = bD
d:
	if 5 < uint32(A) {
		aj = q
		goto k
	}
	if int32(1)<<(uint(A)%32)&41 == 0 {
		aj = q
		goto k
	}
	bF = q
C:
	aj = bF + 1
k:
	K = b
	B = aj
e:
	L = j - B
	bG = L - 29
	bH = K - B
	if base.B2i32(bH != 385)&base.B2i32(bH != 355) == 0 {
		goto D
	}
	if L <= 58 {
		goto E
	}
	bI = -58
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	d = bI + L
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
b:
	m.G0 = c + 16
	return
n:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	d = ak
	goto a
o:
	au = O
	av = as
	aw = C
G:
	ax = av + 179876755
	ay = 25920
	az = base.I32_div_s(ax, ay)
	aA = ax - az*ay
	aB = aw + 1
	P = au + az
	if P < at {
		au = P
		av = aA
		aw = aB
		goto G
	}
	k = P
	D = aA
	aC = aB
	goto p
q:
	aE = k
	aF = D
	Q = 0
	R = 9901728
H:
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	aG = bK*765433 + aF
	aH = 25920
	aI = base.I32_div_s(aG, aH)
	r = aG - aI*aH
	f = Q + 1
	g = aE + aI
	if 16 < uint32(Q) {
		goto I
	}
	if g <= aD {
		aE = g
		aF = r
		Q = f
		R = R + 4
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	S = base.I32_rem_s(g, int32(7))
	if 18 < uint32(f) {
		T = g
		U = r
		V = S
		W = f
		goto g
	}
	aJ = 0
	if int32(1)<<(uint(f)%32)&337060 == aJ {
		T = g
		U = r
		V = S
		W = f
		goto g
	}
	h = g
	s = r
	aK = aJ
	i = S
	e = f
	goto r
s:
	if base.B2i32(i == 2)&aK&base.B2i32(9924 <= s) != 0 {
		goto J
	}
	if s < 16789 {
		goto K
	}
	if int32(base.Ui32(int32(149833))>>(uint(e)%32))&base.B2i32(uint32(e) < 18)&base.B2i32(i == 1) == 0 {
		l = h
		t = i
		goto c
	}
J:
	aL = 1
	l = h + aL
	t = i + aL
	goto c
K:
	l = h
	t = i
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aQ + e + 1
	if j < b+59 {
		goto L
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[9])))
	aT = bN*765433 + s
	aU = 25920
	aV = base.I32_div_s(aT, aU)
	u = aV + h
	n = base.I32_rem_s(u, int32(7))
	X = aT - aV*aU
	if X <= 19439 {
		goto M
	}
	aY = 1
	aZ = u + aY
	a0 = n + aY
	if a0 == 7 {
		a1 = aZ
		goto N
	}
	v = a0
	o = aZ
f:
	if 5 < uint32(v) {
		K = o
		B = b
		goto e
	}
	if int32(1)<<(uint(v)%32)&41 == 0 {
		K = o
		B = b
		goto e
	}
	a1 = o
N:
	K = a1 + 1
	B = b
	goto e
L:
	bM = base.B2i32(j < b+30)
	if j < b+30 {
		goto O
	}
	aR = 2
P:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aR
	if j < b+30 {
		goto Q
	}
	aS = -348026
R:
	d = l0 + aS - b
	goto a
O:
	aR = 1
	goto P
Q:
	aS = -347996
	goto R
M:
	if uint32(e) < 18 {
		goto S
	}
	aW = -18
T:
	E = aW + e
	if X < 9924 {
		goto l
	}
	if n != 2 {
		goto l
	}
	if (int32(base.Ui32(int32(187227))>>(uint(E)%32))|base.B2i32(18 < uint32(E)))&1 != 0 {
		goto U
	}
l:
	if X < 16789 {
		v = n
		o = u
		goto f
	}
	if int32(base.Ui32(int32(149833))>>(uint(E)%32))&base.B2i32(uint32(E) < 18)&base.B2i32(n == 1) == 0 {
		v = n
		o = u
		goto f
	}
U:
	aX = 1
	v = n + aX
	o = u + aX
	goto f
S:
	aW = 1
	goto T
v:
	a3 = l0 - 347967
	if uint32(b) < uint32(a3) {
		goto V
	}
	a4 = l0 - 347937
	if uint32(b) < uint32(a4) {
		goto W
	}
	a5 = l0 - 347908
	if uint32(b) < uint32(a5) {
		goto X
	}
	a6 = l0 - 347878
	if uint32(b) < uint32(a6) {
		goto Y
	}
	a7 = l0 - 347849
	if uint32(b) < uint32(a7) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	d = l0 - b - 347819
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 13
	d = a3 - b
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	d = a4 - b
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 11
	d = a5 - b
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 10
	d = a6 - b
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	d = a7 - b
	goto a
w:
	if -207 < Y {
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bP - 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a9 + 30
	if a9 <= -30 {
		ba = -1
		goto x
	}
	goto b
y:
	bm = y
	bn = x
	bo = G
aa:
	bp = bo + 179876755
	bq = 25920
	br = base.I32_div_s(bp, bq)
	bs = bp - br*bq
	bt = bn + 1
	Z = br + bm
	if Z < bl {
		bm = Z
		bn = bt
		bo = bs
		goto aa
	}
	H = Z
	bu = bt
	aa = bs
	goto z
B:
	if ai < 9924 {
		goto m
	}
	if p != 2 {
		goto m
	}
	if (int32(base.Ui32(int32(187227))>>(uint(J)%32))|base.B2i32(18 < uint32(J)))&1 != 0 {
		goto ab
	}
m:
	if ai < 16789 {
		A = p
		q = z
		goto d
	}
	if int32(base.Ui32(int32(149833))>>(uint(J)%32))&base.B2i32(uint32(J) < 18)&base.B2i32(p == 1) == 0 {
		A = p
		q = z
		goto d
	}
ab:
	bB = 1
	A = p + bB
	q = z + bB
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	d = bG
	goto a
D:
	if 59 < L {
		bI = -59
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	d = bG
	goto a
}
func Fn995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, bv, b, s, bw, bx, aa, by, ab, ac, bz, d, ad, ae, f, t int32
	var bA, bB, bC, af, j, ag, ah, bD, bE, bF, bG, bH, c, ai, aj, bI int32
	var e, E, ak, u, k, bJ, al, bK, F, G, am, an, ao, v, ap, w int32
	var aq, bL, bM, ar, as, bN, bO, H, bP, at, au, bQ, av, aw, ax, bR int32
	var I, n, J, bS, bT, bU, bV, K, bW, ay, az, bX, aA, aB, aC, bY int32
	var aD, L, bZ, b0, N, b1, aE, aF, b2, aG, aH, aI, b3, aJ, O, b4 int32
	var P, b5, aK, b6, aL, o, b7, b8, b9, ca, cb, aM, cc, cd, aN, ce int32
	var p, aO, Q, cf, cg, ch, aP, ci, cj, aQ, ck, aR, aS, cl, aT, aU int32
	var cm, aV, x, cn, co, aW, cp, cq, aX, cr, aY, aZ, y, l, cs, a0 int32
	var ct, R, S, a1, a2, a3, z, a4, A, a5, cu, cv, a6, a7, T, cw int32
	var B, cx, cy, cz, a8, cA, cB, cC, U, cD, cE, cF, cG, a9, cH, cI int32
	var cJ, V, cK, cL, cM, cN, ba, bb, cO, W, cP, bc, cQ, cR, q, cS int32
	var bd, cT, cU, be, cV, bf, cW, bg, cX, bh, C, cY, cZ, bi, c0, c1 int32
	var X, Y, bj, c2, c3, D, bk, c4, c5, c6, bl, c7, c8, bm, c9, da int32
	var db, dc, bn, dd, de, df, g, h, dg, dh, bo, di, i, bp, dj, dk int32
	var dl, dm, dn, do, dp, dq, bq, dr, br, ds, dt, bs int32
	var bt, du, Z, bu int64
	_ = de
	r = 0
	bv = m.G0
	b = bv - 208
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = r
	bw = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if bw != 0 {
		goto o
	}
p:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if ab == 0 {
		goto q
	}
	ac = l0 + 464
	bz = *(*int32)(unsafe.Add(a, uint32(s)+16))
	d = r
	ad = r
	ae = ab
	f = bz
	t = r
r:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if bA&4 != 0 {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	af = bC
	j = bB
	ag = t
	ah = f + 24
t:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bD == 0 {
		i = d
		goto c
	}
	if j == 0 {
		goto u
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bG&64 != 0 {
		c = j
		goto j
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bH + 1
	c = j
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ai == 10 {
		goto v
	}
	e = f
	E = ai
w:
	if E&255 != 8 {
		X = E
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	if u != k {
		goto x
	}
	ar = ak
	as = k
y:
	bN = *(*int32)(unsafe.Add(a, _consts[11]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+196))
	H = Fn9653(m, as, ar, bO, 0, b+184)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if at == 10 {
		goto z
	}
	av = H
	aw = at
A:
	if aw&255 != 6 {
		goto B
	}
	I = 11
	n = *(*int32)(unsafe.Add(a, uint32(av)))
	J = n + 16
	bS = Fn8907(m, J)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS != 0 {
		g = I
		h = d
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, _consts[10]))
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	K = Fn9654(m, bU, bV, 8820839, 4, 0, b+184)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if ay == 10 {
		goto C
	}
	aA = ay
	aB = K
D:
	if aA&255 == 6 {
		goto E
	}
	L = 0
F:
	bZ = *(*int32)(unsafe.Add(a, _consts[10]))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	N = Fn9654(m, bZ, b0, 8822391, 8, 0, b+184)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if aE == 10 {
		goto G
	}
	aG = aE
	aH = N
H:
	if aG&255 == 6 {
		goto I
	}
	O = 0
J:
	Fn11796(m, ac)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = aK
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = b5
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = P
	if aK&65280 != 0 {
		goto K
	}
L:
	aL = 0
	o = Fn9264(m, J, 8990680, 16, aL, aL)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if o != 0 {
		goto M
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aN = Fn21588(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if aN == 0 {
		g = I
		h = d
		goto b
	}
	p = aN
	bu = 4294967295
	aO = 0
N:
	Q = Fn9457(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Q
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cg&64 == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	aP = Fn21591(m, p, c+16)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aP != 0 {
		x = aP
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aQ = Fn21585(m, p, bu, 637, aO, 638, cj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if aQ != 0 {
		x = aQ
		goto e
	}
	if O != 0 {
		goto Q
	}
	aR = J
R:
	aS = Fn21592(m, p, aR)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if aS != 0 {
		x = aS
		goto e
	}
	if L != 0 {
		goto S
	}
	aT = 8700277
T:
	aU = Fn21590(m, p, aT)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if aU != 0 {
		goto U
	}
	aV = d
V:
	x = aV
e:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Fn11514(m, cn+28, b+180)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aW = x
W:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cp&64 != 0 {
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = cq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto k
	}
	Fn9438(m, c)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
k:
	g = 6
	h = aW
b:
	if g == 6 {
		i = h
		goto c
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if dg&64 != 0 {
		goto f
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	bo = dh - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto f
	}
	Fn9438(m, c)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
f:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn21573(m, ds)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
X:
	bs = -1
Y:
	m.G0 = b + 208
	return bs
o:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = Fn21586(m, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aa
	if aa == 0 {
		goto X
	}
	goto p
a:
	return 0
l:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk == 1 {
		goto Z
	}
aa:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Fn11514(m, dn, b+204)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	bq = Fn21860(m, dp, 10269, b)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = bq
	if bq != 0 {
		goto ab
	}
	br = 0
ac:
	bs = br
	goto Y
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = 0
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = i
	if i != 0 {
		goto f
	}
	goto l
s:
	af = t
	j = ad
	ag = t + 1
	ah = f + 16
	goto t
c:
	bp = ae - 1
	if bp != 0 {
		d = i
		ad = j
		ae = bp
		f = ah
		t = ag
		goto r
	}
	goto ad
u:
	bE = Fn11639(m, af)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	c = bE
	goto j
v:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	e = aj + 8
	E = bI
	goto w
ae:
	de = Fn9230(m, o, 3)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	g = I
	h = d
	goto b
d:
	if X&255 == 7 {
		goto af
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn1035(m, c9, c, e)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if db&64 != 0 {
		i = d
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = dc - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		i = d
		goto c
	}
ag:
	Fn9438(m, c)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	i = d
	goto c
ah:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aY != 8 {
		X = aY
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	if y != l {
		goto ai
	}
	a6 = aZ
	a7 = l
aj:
	T = Fn9654(m, a7, a6, 8822391, 8, 0, b+32)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	B = 11
	cx = *(*int32)(unsafe.Add(a, _consts[5]))
	if cx != 0 {
		g = B
		h = d
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if cy == 10 {
		goto ak
	}
	a8 = T
al:
	cA = *(*int32)(unsafe.Add(a, uint32(a8)))
	cB = *(*int32)(unsafe.Add(a, _consts[12]))
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	U = Fn9654(m, cB, cC, 8820839, 4, 0, b+32)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, _consts[5]))
	if cE != 0 {
		g = B
		h = d
		goto b
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(U)+8)))
	if cF == 10 {
		goto am
	}
	a9 = U
an:
	cH = *(*int32)(unsafe.Add(a, uint32(a9)))
	cI = *(*int32)(unsafe.Add(a, _consts[12]))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)))
	V = Fn9654(m, cI, cJ, 8998211, 4, 0, b+32)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, _consts[5]))
	if cL != 0 {
		g = B
		h = d
		goto b
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if cM == 10 {
		goto ao
	}
	ba = V
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	Fn11796(m, ac)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+464)) = W
	if bc&65280 != 0 {
		goto aq
	}
ar:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	q = Fn21588(m, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if q == 0 {
		g = B
		h = d
		goto b
	}
	bd = Fn21591(m, q, c+16)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if bd != 0 {
		C = bd
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	be = Fn21576(m, q, bb+16, cU)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if be != 0 {
		C = be
		goto g
	}
	bf = Fn21592(m, q, cA+16)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if bf != 0 {
		C = bf
		goto g
	}
	bg = Fn21590(m, q, cH+16)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if bg != 0 {
		goto as
	}
	bh = d
at:
	C = bh
g:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cY&64 != 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = cZ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto m
	}
	Fn9438(m, c)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
m:
	g = 6
	h = C
	goto b
x:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if bJ&1 != 0 {
		goto au
	}
	ao = u
av:
	v = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = base.B2i32(v == k)
	if v == k {
		w = ap
		goto h
	}
	if v != 0 {
		ao = v
		goto av
	}
	w = ap
h:
	aq = w
aw:
	if aq == 0 {
		goto ah
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	bM = *(*int32)(unsafe.Add(a, _consts[10]))
	ar = bL
	as = bM
	goto y
au:
	al = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if al == 0 {
		goto ax
	}
	bK = *(*int32)(unsafe.Add(a, uint32(u)+288))
	F = bK
	G = al - 1
ay:
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	an = base.B2i32(am == k)
	if am == k {
		w = an
		goto h
	}
	if G != 0 {
		F = F + 4
		G = G - 1
		goto ay
	}
	w = an
	goto h
ax:
	aq = 0
	goto aw
z:
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(au)+16)))
	av = au + 8
	aw = bQ
	goto A
B:
	ax = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + ax
	Fn8924(m, 0, 2, 8563284, b+ax)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aW = d
	goto W
C:
	az = *(*int32)(unsafe.Add(a, uint32(K)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	aA = bX
	aB = az + 8
	goto D
E:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	bY = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if bY != 0 {
		goto az
	}
	aD = 0
aA:
	L = aD
	goto F
az:
	aD = aC + 16
	goto aA
G:
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+16)))
	aG = b2
	aH = aF + 8
	goto H
I:
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if b3 != 0 {
		goto aB
	}
	aJ = 0
aC:
	O = aJ
	goto J
aB:
	aJ = aI + 16
	goto aC
K:
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = b6 + 1
	goto L
M:
	bt = 4294967295
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if b8 != 0 {
		Z = bt
		goto n
	}
	b9 = Fn9242(m, o, b+32)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		Z = bt
		goto n
	}
	du = int64(*(*uint32)(unsafe.Add(a, uint32(b)+80)))
	Z = du
n:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aM = Fn21588(m, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if aM == 0 {
		goto ae
	}
	p = aM
	bu = Z
	aO = 636
	goto N
O:
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ch + 1
	goto P
Q:
	aR = O
	goto R
S:
	aT = L
	goto T
U:
	aV = aU
	goto V
aD:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	X = c1
	goto d
ai:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if cs&1 != 0 {
		goto aE
	}
	a3 = y
aF:
	z = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	a4 = base.B2i32(z == l)
	if z == l {
		A = a4
		goto i
	}
	if z != 0 {
		a3 = z
		goto aF
	}
	A = a4
i:
	a5 = A
aG:
	if a5 == 0 {
		goto aD
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	cv = *(*int32)(unsafe.Add(a, _consts[12]))
	a6 = cu
	a7 = cv
	goto aj
aE:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+272))
	if a0 == 0 {
		goto aH
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)+288))
	R = ct
	S = a0 - 1
aI:
	a1 = *(*int32)(unsafe.Add(a, uint32(R)))
	a2 = base.B2i32(a1 == l)
	if a1 == l {
		A = a2
		goto i
	}
	if S != 0 {
		R = R + 4
		S = S - 1
		goto aI
	}
	A = a2
	goto i
aH:
	a5 = 0
	goto aG
ak:
	cz = *(*int32)(unsafe.Add(a, uint32(T)))
	a8 = cz + 8
	goto al
am:
	cG = *(*int32)(unsafe.Add(a, uint32(U)))
	a9 = cG + 8
	goto an
ao:
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	ba = cN + 8
	goto ap
aq:
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = cQ + 1
	goto ar
as:
	bh = bg
	goto at
af:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if bj != 0 {
		goto aJ
	}
aK:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if c7&64 != 0 {
		i = d
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = c8 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm == 0 {
		goto ag
	}
	i = d
	goto c
aJ:
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	D = c3
	bk = bj
aL:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(D+8))))
	if c4 != 0 {
		goto aM
	}
aN:
	bl = bk - 1
	if bl != 0 {
		D = D + (c2<<1&8 ^ 24)
		bk = bl
		goto aL
	}
	goto aK
aM:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn1035(m, c5, c, D)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aN
Z:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Fn11516(m, dl)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto aa
ab:
	br = -1
	goto ac
}
func Fn1740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var cq, t, b, aO, c, p, aP, d, U, aQ, f, cr, cs, aR, V, W int32
	var aS, ct, X, cu, cv, cw, cx, aT, aU, cy, cz, cA, aV, Y, I, Z int32
	var r, u, A, aW, g, aX, cB, aa, l, aY, aZ, a0, v, B, a1, C int32
	var a2, cC, cD, a3, J, a4, a5, ab, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, ac, K, L, bh, ad, ae, bi, bj, h, bk, cE, q, af int32
	var s, w, D, bl, i, bm, cF, ag, n, bn, bo, bp, x, E, bq, F int32
	var br, cG, cH, bs, N, bt, bu, ah, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, ai, O, P, bG, aj, ak, bH, bI, j, bJ, al, bK, cI int32
	var cJ, cK, cL, cM, cN, am, bL, an, G, ao, ap, cO, cP, cQ, aq, cR int32
	var cS, bM, bN, cT, bO, ar, cU, bP, k, cV, bQ, cW, cX, as, bR, at int32
	var H, bS, bT, bU, bV, cY, Q, y, cZ, bW, bX, bY, bZ, o, b0, c0 int32
	var b1, au, b2, av, c1, b3, aw, b4, ax, c2, b5, b6, ay, az, c3, b7 int32
	var aA, b8, aB, z, c4, b9, ca, R, S, T, c5, c6, cb, c7, c8, cc int32
	var c9, da, cd, db, dc, aC, aD, ce, aE, aF, dd, de, aG, cf, cg, ch int32
	var aH, ci, df, cj, ck, cl, cm, aI, cn, aJ, dg, co, aK, cp, aL, aM int32
	var dh, di, e, dj, dk, aN int32
	cq = m.G0
	t = cq - 16
	m.G0 = t
	b = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	if b == 0 {
		goto x
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l6))) = 8436020
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8640610
	if l3 != 0 {
		goto y
	}
	c = t + 8
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8400109
	if l2 != 0 {
		goto A
	}
	p = t + 12
B:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if uint32(aO) < uint32(aP) {
		goto C
	}
	d = aP
D:
	U = d + 1
	aQ = U << 2
	f = Fn9493(m, 1, aQ)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	if f == 0 {
		goto E
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if d == aR {
		goto f
	}
	V = 0
	W = f
F:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(V+b))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[13]))))
	if ct != 1 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aS
	X = V + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != d {
		V = X
		W = W + 4
		goto F
	}
	if uint32(d) < 5 {
		goto f
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cu != 43 {
		goto f
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cv != 47 {
		goto f
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if cw != 118 {
		goto f
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aT = cx - 43
	if 14 < uint32(aT) {
		goto f
	}
	aU = 1
	if aU<<(uint(aT)%32)&24593 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9166071
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = 9166048
	e = aU
a:
	if p != t+12 {
		aN = e
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn9438(m, dj)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto g
	}
	aN = e
k:
	m.G0 = t + 16
	return aN
x:
	aN = 0
	goto k
y:
	c = l3
	goto z
A:
	p = l2
	goto B
C:
	d = aO
	goto D
g:
	return 0
E:
	Fn1747(m, l0, aQ)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto g
	}
	e = 1
	goto a
G:
	if uint32(d) < 4 {
		q = f
		goto h
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cy != 239 {
		q = f
		goto h
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cz != 187 {
		q = f
		goto h
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if cA != 191 {
		q = f
		goto h
	}
	aV = 3
	Y = b + aV
	I = d - aV
	Z = 0
	if f != 0 {
		goto H
	}
I:
	if I == 0 {
		goto J
	}
	r = Z
	u = Z
	A = Z
K:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(Y+r))))
	g = aW & 255
	if 0 <= aW {
		goto L
	}
	l = -1
	if g&64 == 0 {
		h = l
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))))
	if aY == 241 {
		h = l
		goto c
	}
	aZ = g & 32
	if aZ == 0 {
		goto M
	}
	if g&16 == 0 {
		goto N
	}
	if g&8 == 0 {
		goto O
	}
	a0 = 4
	if g&a0 == 0 {
		v = a0
		B = 3
		goto i
	}
	if g&2 != 0 {
		h = l
		goto c
	}
	v = 5
	B = 1
i:
	a1 = r + 1
	if uint32(I) <= uint32(a1) {
		ad = u
		ae = A
		goto l
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(Y+a1))))
	a2 = int32(uint32(aY)>>3) & 30
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[15]))))
	if uint32(C) < uint32(cC) {
		h = l
		goto c
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[16]))))
	if uint32(cD) < uint32(C) {
		h = l
		goto c
	}
	if 0 <= base.I32_extend8_s(C) {
		h = l
		goto c
	}
	if C&64 != 0 {
		h = l
		goto c
	}
	a3 = C&63 | g&B<<6
	if aZ != 0 {
		goto P
	}
	a9 = a3
Q:
	ba = r + v
	bb = 1
	if f == 0 {
		ac = ba
		K = u
		L = bb
		goto m
	}
	bc = a9
	bd = ba
	be = u
	bf = bb
R:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
	*(*int32)(unsafe.Add(a, uint32(f+bg<<2))) = bc
	ac = bd
	K = be
	L = bf
m:
	bh = ac + 1
	if uint32(bh) < uint32(I) {
		r = bh
		u = K
		A = L
		goto K
	}
	ad = K
	ae = L
l:
	if ae != 0 {
		goto S
	}
	bi = 1
T:
	if ad != 0 {
		goto U
	}
	bj = bi
V:
	h = bj
c:
	bk = h
W:
	if 0 < bk {
		goto X
	}
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	q = cE
h:
	af = 0
	if q != 0 {
		goto Y
	}
Z:
	if d == 0 {
		goto aa
	}
	s = af
	w = af
	D = af
ab:
	bl = int32(*(*int8)(unsafe.Add(a, uint32(b+s))))
	i = bl & 255
	if 0 <= bl {
		goto ac
	}
	n = -1
	if i&64 == 0 {
		j = n
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))))
	if bn == 241 {
		j = n
		goto d
	}
	bo = i & 32
	if bo == 0 {
		goto ad
	}
	if i&16 == 0 {
		goto ae
	}
	if i&8 == 0 {
		goto af
	}
	bp = 4
	if i&bp == 0 {
		x = bp
		E = 3
		goto j
	}
	if i&2 != 0 {
		j = n
		goto d
	}
	x = 5
	E = 1
j:
	bq = s + 1
	if uint32(d) <= uint32(bq) {
		aj = w
		ak = D
		goto n
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+bq))))
	br = int32(uint32(bn)>>3) & 30
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[15]))))
	if uint32(F) < uint32(cG) {
		j = n
		goto d
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[16]))))
	if uint32(cH) < uint32(F) {
		j = n
		goto d
	}
	if 0 <= base.I32_extend8_s(F) {
		j = n
		goto d
	}
	if F&64 != 0 {
		j = n
		goto d
	}
	bs = F&63 | i&E<<6
	if bo != 0 {
		goto ag
	}
	by = bs
ah:
	bz = s + x
	bA = 1
	if q == 0 {
		ai = bz
		O = w
		P = bA
		goto o
	}
	bB = by
	bC = bz
	bD = w
	bE = bA
ai:
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
	*(*int32)(unsafe.Add(a, uint32(q+bF<<2))) = bB
	ai = bC
	O = bD
	P = bE
o:
	bG = ai + 1
	if uint32(bG) < uint32(d) {
		s = bG
		w = O
		D = P
		goto ab
	}
	aj = O
	ak = P
n:
	if ak != 0 {
		goto aj
	}
	bH = 1
ak:
	if aj != 0 {
		goto al
	}
	bI = bH
am:
	j = bI
d:
	bJ = j
an:
	if 2 <= bJ {
		goto ao
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(d) < 4 {
		goto b
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bK != 0 {
		goto ap
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cL != 0 {
		goto b
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if cM != 254 {
		goto b
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if cN != 255 {
		goto b
	}
	am = 0
aq:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if 8 <= uint32(d) {
		goto ar
	}
as:
	if am != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8688447
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8875411
	e = 1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9088660
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8729406
	e = 1
	goto a
au:
	Fn1747(m, l0, U)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto g
	}
	e = 1
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9245895
	*(*int32)(unsafe.Add(a, uint32(l5))) = 9163696
	e = 1
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto I
J:
	bk = 1
	goto W
L:
	aX = 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))))
	if cB != aX {
		goto av
	}
	aa = u
aw:
	if f != 0 {
		bc = g
		bd = r
		be = aa
		bf = A
		goto R
	}
	ac = r
	K = aa
	L = A
	goto m
av:
	aa = aX
	goto aw
M:
	v = 1
	B = 31
	goto i
N:
	v = 2
	B = 15
	goto i
O:
	v = 3
	B = 7
	goto i
P:
	J = r + 2
	a4 = a3
	a5 = v - 1
ax:
	if uint32(I) <= uint32(J) {
		ad = u
		ae = A
		goto l
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(Y+J))))
	if 0 <= ab {
		h = l
		goto c
	}
	if ab&64 != 0 {
		h = l
		goto c
	}
	a6 = ab&63 | a4<<6
	a7 = 1
	a8 = a5 - a7
	if a8 != 0 {
		J = J + a7
		a4 = a6
		a5 = a8
		goto ax
	}
	a9 = a6
	goto Q
S:
	bi = 2
	goto T
U:
	bj = 0
	goto V
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto Z
aa:
	bJ = 1
	goto an
ac:
	bm = 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))))
	if cF != bm {
		goto ay
	}
	ag = w
az:
	if q != 0 {
		bB = i
		bC = s
		bD = ag
		bE = D
		goto ai
	}
	ai = s
	O = ag
	P = D
	goto o
ay:
	ag = bm
	goto az
ad:
	x = 1
	E = 31
	goto j
ae:
	x = 2
	E = 15
	goto j
af:
	x = 3
	E = 7
	goto j
ag:
	N = s + 2
	bt = bs
	bu = x - 1
aA:
	if uint32(d) <= uint32(N) {
		aj = w
		ak = D
		goto n
	}
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b+N))))
	if 0 <= ah {
		j = n
		goto d
	}
	if ah&64 != 0 {
		j = n
		goto d
	}
	bv = ah&63 | bt<<6
	bw = 1
	bx = bu - bw
	if bx != 0 {
		N = N + bw
		bt = bv
		bu = bx
		goto aA
	}
	by = bv
	goto ah
aj:
	bH = 2
	goto ak
al:
	bI = 0
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9164314
	*(*int32)(unsafe.Add(a, uint32(l5))) = 9163696
	e = 1
	goto a
b:
	k = 0
	if uint32(d) < 2 {
		o = k
		goto e
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch cV - 254 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
		o = k
	}
e:
	b0 = o
aD:
	switch b0 {
	case 0:
		goto aE
	case 1:
		goto aF
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8688414
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8875358
	e = 1
	goto a
ap:
	if bK != 255 {
		goto b
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cI != 254 {
		goto b
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if cJ != 0 {
		goto b
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if cK != 0 {
		goto b
	}
	am = 1
	goto aq
ar:
	an = 0
	G = bL
	ao = 4
aG:
	if am == 0 {
		goto aH
	}
	aq = G + b
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aq+4))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aq+6))))
	bM = cR | cS<<16
	bN = aq + 7
aI:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(al+an<<2))) = cT<<24 | bM
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(al+bO<<2-4)))
	if ar == 65534 {
		goto b
	}
	if uint32(ar) <= 127 {
		goto aJ
	}
aK:
	bP = 4
	if uint32(G+11) < uint32(d) {
		an = bO
		G = G + bP
		ao = ao + bP
		goto aG
	}
	goto as
aH:
	ap = G + b
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ap+6))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ap+7))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(ap+5))))
	bM = cO<<8 | cP | cQ<<16
	bN = b + ao
	goto aI
aJ:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[13]))))
	if cU != 1 {
		goto b
	}
	goto aK
at:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8688516
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8841402
	e = 1
	goto a
aE:
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = b1
	if d == b1 {
		goto aL
	}
	au = b
	b2 = d
aM:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if 159 < uint32(av) {
		goto p
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[13]))))
	if c1 == 1 {
		goto p
	}
	ax = 0
q:
	if ax != 0 {
		goto aN
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = b5
	if d == b5 {
		aB = 1
		goto r
	}
	b6 = d
	ay = b
aO:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if 159 < uint32(az) {
		goto s
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[13]))))
	if c3&-3 == 1 {
		goto s
	}
	aB = 0
r:
	if aB != 0 {
		goto aP
	}
	z = Fn9485(m, U)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto g
	}
	if z == 0 {
		goto au
	}
	b9 = d & 3
	ca = 0
	if 4 <= uint32(d) {
		goto aQ
	}
	aD = ca
aR:
	ce = b9
	aE = aD + b
	aF = aD + z
aS:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(de)
	aG = 1
	cf = ce - aG
	if cf != 0 {
		ce = cf
		aE = aE + aG
		aF = aF + aG
		goto aS
	}
aT:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = cg
aU:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aH+z))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[13]))))
	if df != 1 {
		goto aV
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + ck
	*(*int32)(unsafe.Add(a, uint32(ch+cj<<2))) = ci
	cl = aH + ck
	if d != cl {
		aH = cl
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9127334
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8969802
	aM = 1
t:
	Fn9438(m, z)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto g
	}
	e = aM
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8688480
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8841349
	e = 1
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if 4 <= uint32(d) {
		goto aW
	}
aX:
	o = bR
	goto e
aB:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cX != 255 {
		b0 = 0
		goto aD
	}
	as = k
	bR = 2
	goto u
aC:
	bQ = 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cW == 254 {
		as = bQ
		bR = bQ
		goto u
	}
	o = k
	goto e
aW:
	at = k
	H = 3
aY:
	bS = H - 1
	if as != 0 {
		goto aZ
	}
	bT = bS
a0:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(b+bT))))
	if as != 0 {
		goto a1
	}
	bV = H
a2:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b+bV))))
	Q = bU<<8 | cY
	if 65533 < uint32(Q) {
		o = k
		goto e
	}
	if uint32(Q-64976) < 32 {
		o = k
		goto e
	}
	if at != 0 {
		goto a3
	}
	y = Q
a4:
	if uint32(y) <= 127 {
		goto a5
	}
a6:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
	*(*int32)(unsafe.Add(a, uint32(al+bW<<2))) = y
	bX = y & -1024
	if bX == 56320 {
		o = k
		goto e
	}
	if bX == 55296 {
		goto a7
	}
	bY = 0
a8:
	bZ = H + 2
	if uint32(bZ) < uint32(d) {
		at = bY
		H = bZ
		goto aY
	}
	goto aX
aZ:
	bT = H
	goto a0
a1:
	bV = bS
	goto a2
a3:
	if bU&252 != 220 {
		o = k
		goto e
	}
	y = at<<10 + Q - -8192
	goto a4
a5:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[13]))))
	if cZ != 1 {
		o = k
		goto e
	}
	goto a6
a7:
	bY = y - 55295
	goto a8
aL:
	ax = 1
	goto q
a9:
	ax = 1
	goto q
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + aw
	*(*int32)(unsafe.Add(a, uint32(c0+b3<<2))) = av
	b4 = b2 - aw
	if b4 != 0 {
		au = au + aw
		b2 = b4
		goto aM
	}
	goto a9
aN:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9158601
	*(*int32)(unsafe.Add(a, uint32(l5))) = 9205370
	e = 1
	goto a
ba:
	aB = 1
	goto r
s:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7 + aA
	*(*int32)(unsafe.Add(a, uint32(c2+b7<<2))) = az
	b8 = b6 - aA
	if b8 != 0 {
		b6 = b8
		ay = ay + aA
		goto aO
	}
	goto ba
aP:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9088634
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8476407
	e = 1
	goto a
aQ:
	R = ca
bb:
	S = R + z
	T = R + b
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(c6)
	cb = 1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(T+cb))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(S+cb))) = uint8(c8)
	cc = 2
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(T+cc))))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(S+cc))) = uint8(da)
	cd = 3
	db = int32(*(*uint8)(unsafe.Add(a, uint32(T+cd))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(S+cd))) = uint8(dc)
	aC = R + 4
	if d&-4 != aC {
		R = aC
		goto bb
	}
	if b9 == 0 {
		goto aT
	}
	aD = aC
	goto aR
aV:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if d == cm {
		goto bc
	}
	aI = z
	cn = d
bd:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if 159 < uint32(aJ) {
		goto v
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[13]))))
	if dg == 1 {
		goto v
	}
	aL = 0
w:
	if aL != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 8400109
	aM = 0
	goto t
bc:
	aL = 1
	goto w
bf:
	aL = 1
	goto w
v:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = co + aK
	*(*int32)(unsafe.Add(a, uint32(ch+co<<2))) = aJ
	cp = cn - aK
	if cp != 0 {
		aI = aI + aK
		cn = cp
		goto bd
	}
	goto bf
be:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9127320
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8969802
	aM = 1
	goto t
}
func Fn2193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, ap, b, k, w, x, n, l, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, K, aC, aD, aE, L, N, O, c, y, z, o, P int32
	var d, aF, aG, aH, aI, aJ, aK, t, aL, Q, aM, R, aN, S, aO, T int32
	var U, aP, aQ, aR, V, W, X, e, A, B, p, f, aS, aT, aU, aV int32
	var Y, aW, aX, aY, Z, aZ, C, a0, a1, a2, a3, a4, aa, a5, a6, ab int32
	var ac, g, D, E, q, h, a7, a8, a9, ba, bb, bc, s, bd, ad, be int32
	var F, bf, u, bg, ae, af, bh, v, ag, bi, ah, ai, aj, i, G, H int32
	var r, j, bj, bk, bl, bm, bn, bo, ak, bp, bq, br, al, bs, am, bt int32
	var an, bu, bv, bw, I, ao, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ int64
	J = 0
	ap = m.G0
	b = ap - 160
	m.G0 = b
	base.MemoryCopy(m, b, l1, int32(128))
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bQ
	k = J
	w = J
	x = b
	for {
		n = b + 128
		l = 2
		aq = *(*int32)(unsafe.Add(a, uint32(x)))
		ar = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[18]))))
		as = *(*int32)(unsafe.Add(a, uint32(n+ar<<(uint(l)%32))))
		at = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[19]))))
		au = *(*int32)(unsafe.Add(a, uint32(n+at<<(uint(l)%32))))
		av = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[20]))))
		aw = *(*int32)(unsafe.Add(a, uint32(n+av<<(uint(l)%32))))
		ax = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[21]))))
		ay = *(*int32)(unsafe.Add(a, uint32(n+ax<<(uint(l)%32))))
		az = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[22]))))
		aA = *(*int32)(unsafe.Add(a, uint32(n+az<<(uint(l)%32))))
		aB = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[23]))))
		K = *(*int32)(unsafe.Add(a, uint32(n+aB<<(uint(l)%32))))
		aC = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[24]))))
		aD = *(*int32)(unsafe.Add(a, uint32(n+aC<<(uint(l)%32))))
		aE = int32(*(*int16)(unsafe.Add(a, uint32(k)+uint32(_consts[25]))))
		L = *(*int32)(unsafe.Add(a, uint32(n+aE<<(uint(l)%32))))
		*(*int32)(unsafe.Add(a, uint32(n+(w^-1)&7<<(uint(l)%32)))) = aq + base.I32_rotl(as, int32(21)) + base.I32_rotl(au&aw^(ay&aA^K&aD)^L&K^L, int32(25))
		N = k + l
		if N != 64 {
			k = N
			w = w + 1
			x = x + 4
			continue
		}
		break
		break
	}
	O = 0
	c = O
	y = 20763840
	z = O
	for {
		o = b + 128
		P = -1
		d = 2
		aF = *(*int32)(unsafe.Add(a, uint32(y)))
		aG = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
		aH = *(*int32)(unsafe.Add(a, uint32(b+aG<<(uint(d)%32))))
		aI = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
		aJ = *(*int32)(unsafe.Add(a, uint32(o+aI<<(uint(d)%32))))
		aK = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
		t = *(*int32)(unsafe.Add(a, uint32(o+aK<<(uint(d)%32))))
		aL = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))))
		Q = *(*int32)(unsafe.Add(a, uint32(o+aL<<(uint(d)%32))))
		aM = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
		R = *(*int32)(unsafe.Add(a, uint32(o+aM<<(uint(d)%32))))
		aN = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
		S = *(*int32)(unsafe.Add(a, uint32(o+aN<<(uint(d)%32))))
		aO = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))))
		T = *(*int32)(unsafe.Add(a, uint32(o+aO<<(uint(d)%32))))
		U = T & S
		aP = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
		aQ = *(*int32)(unsafe.Add(a, uint32(o+aP<<(uint(d)%32))))
		aR = int32(*(*int16)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
		V = *(*int32)(unsafe.Add(a, uint32(o+aR<<(uint(d)%32))))
		*(*int32)(unsafe.Add(a, uint32(o+(z^P)&7<<(uint(d)%32)))) = aF + (aH + base.I32_rotl(aJ, int32(21))) + base.I32_rotl(t&(Q&(R^P))^S&Q^U&t^T&R^aQ&t^V&t^U^V, int32(25))
		W = c + d
		if W != 64 {
			c = W
			y = y + 4
			z = z + 1
			continue
		}
		break
		break
	}
	X = 0
	e = X
	A = X
	B = 20764032
	for {
		p = b + 128
		f = 2
		aS = *(*int32)(unsafe.Add(a, uint32(B)))
		aT = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))))
		aU = *(*int32)(unsafe.Add(a, uint32(b+aT<<(uint(f)%32))))
		aV = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))))
		Y = *(*int32)(unsafe.Add(a, uint32(p+aV<<(uint(f)%32))))
		aW = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))))
		aX = *(*int32)(unsafe.Add(a, uint32(p+aW<<(uint(f)%32))))
		aY = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))))
		Z = *(*int32)(unsafe.Add(a, uint32(p+aY<<(uint(f)%32))))
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))))
		C = *(*int32)(unsafe.Add(a, uint32(p+aZ<<(uint(f)%32))))
		a0 = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))))
		a1 = *(*int32)(unsafe.Add(a, uint32(p+a0<<(uint(f)%32))))
		a2 = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
		a3 = *(*int32)(unsafe.Add(a, uint32(p+a2<<(uint(f)%32))))
		a4 = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))))
		aa = *(*int32)(unsafe.Add(a, uint32(p+a4<<(uint(f)%32))))
		a5 = int32(*(*int16)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))))
		a6 = *(*int32)(unsafe.Add(a, uint32(p+a5<<(uint(f)%32))))
		*(*int32)(unsafe.Add(a, uint32(p+(A^-1)&7<<(uint(f)%32)))) = aS + (aU + (base.I32_rotl(Y&aX^Z&Y&C^a1&Z^a3&C^aa&C^aa, int32(25)) + base.I32_rotl(a6, int32(21))))
		ab = e + f
		if ab != 64 {
			e = ab
			A = A + 1
			B = B + 4
			continue
		}
		break
		break
	}
	ac = 0
	g = ac
	D = 20764224
	E = ac
	for {
		q = b + 128
		h = 2
		a7 = *(*int32)(unsafe.Add(a, uint32(D)))
		a8 = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))))
		a9 = *(*int32)(unsafe.Add(a, uint32(b+a8<<(uint(h)%32))))
		ba = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))))
		bb = *(*int32)(unsafe.Add(a, uint32(q+ba<<(uint(h)%32))))
		bc = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))))
		s = *(*int32)(unsafe.Add(a, uint32(q+bc<<(uint(h)%32))))
		bd = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[21]))))
		ad = *(*int32)(unsafe.Add(a, uint32(q+bd<<(uint(h)%32))))
		be = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))))
		F = *(*int32)(unsafe.Add(a, uint32(q+be<<(uint(h)%32))))
		bf = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))))
		u = *(*int32)(unsafe.Add(a, uint32(q+bf<<(uint(h)%32))))
		bg = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))))
		ae = *(*int32)(unsafe.Add(a, uint32(q+bg<<(uint(h)%32))))
		af = ae & s
		bh = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))))
		v = *(*int32)(unsafe.Add(a, uint32(q+bh<<(uint(h)%32))))
		ag = u & s
		bi = int32(*(*int16)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))))
		ah = *(*int32)(unsafe.Add(a, uint32(q+bi<<(uint(h)%32))))
		*(*int32)(unsafe.Add(a, uint32(q+(E^-1)&7<<(uint(h)%32)))) = a7 + (a9 + base.I32_rotl(bb, int32(21))) + base.I32_rotl(s&ad^F&ad&u^af&F^u&ae^v&ag^v&F^u&v^s&v^ah&s^af^ag^ah, int32(25))
		ai = g + h
		if ai != 64 {
			g = ai
			D = D + 4
			E = E + 1
			continue
		}
		break
		break
	}
	aj = 0
	i = aj
	G = aj
	H = 20764416
	for {
		r = b + 128
		j = 2
		bj = *(*int32)(unsafe.Add(a, uint32(H)))
		bk = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))))
		bl = *(*int32)(unsafe.Add(a, uint32(b+bk<<(uint(j)%32))))
		bm = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[18]))))
		bn = *(*int32)(unsafe.Add(a, uint32(r+bm<<(uint(j)%32))))
		bo = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[25]))))
		ak = *(*int32)(unsafe.Add(a, uint32(r+bo<<(uint(j)%32))))
		bp = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[23]))))
		bq = *(*int32)(unsafe.Add(a, uint32(r+bp<<(uint(j)%32))))
		br = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[22]))))
		al = *(*int32)(unsafe.Add(a, uint32(r+br<<(uint(j)%32))))
		bs = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[21]))))
		am = *(*int32)(unsafe.Add(a, uint32(r+bs<<(uint(j)%32))))
		bt = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[19]))))
		an = *(*int32)(unsafe.Add(a, uint32(r+bt<<(uint(j)%32))))
		bu = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[20]))))
		bv = *(*int32)(unsafe.Add(a, uint32(r+bu<<(uint(j)%32))))
		bw = int32(*(*int16)(unsafe.Add(a, uint32(i)+uint32(_consts[24]))))
		I = *(*int32)(unsafe.Add(a, uint32(r+bw<<(uint(j)%32))))
		*(*int32)(unsafe.Add(a, uint32(r+(G^-1)&7<<(uint(j)%32)))) = bj + (bl + base.I32_rotl(bn, int32(21))) + base.I32_rotl(ak&bq^(al&am^an&bv)^I&al^an&am&ak&I^I, int32(25))
		ao = i + j
		if ao != 64 {
			i = ao
			G = G + 1
			H = H + 4
			continue
		}
		break
		break
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(l0))) = bx + by
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bz + bA
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB + bC
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bD + bE
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bF + bG
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bH + bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bJ + bK
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bL + bM
	base.MemoryFill(m, b, int32(0), int32(128))
	m.G0 = b + 160
	return
}
func Fn2533(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, bc, b, t, k, bd, B, be, bf, ae, af, bg, l, C, bh, bi int32
	var ag, ah, bj, n, u, D, bk, bl, ai, bm, bn, E, bo, bp, aj, bq int32
	var br, F, bs, bt, ak, bu, bv, v, bw, al, am, bx, an, w, ao, by int32
	var bz, ap, o, aq, bA, G, bB, ar, bC, p, H, as, I, at, au, av int32
	var aw, J, ax, bD, bE, ay, bF, bG, bH, bI, az, bJ, bK, bL, K, bM int32
	var bN, bO, c, bP, bQ, bR, f, bS, aA, bT, d, bU, aB, bV, bW, bX int32
	var bY, aC, bZ, b0, b1, b2, aD, b3, aE, b4, aF, b5, aG, g, b6, L int32
	var b7, aH, aI, aJ, aK, h, i, j, aL, aM, N, O, P, Q, aN, aO int32
	var b8, b9, aP, ca, aQ, R, q, S, r, T, U, V, cb, cc, cd, ce int32
	var aR, cf, W, X, Y, aS, cg, aT, ch, ci, cj, ck, cl, aU, aV, cm int32
	var aW, cn, aX, co, aY, cp, aZ, a0, Z, a1, cq, cr, a2, cs, ct, cu int32
	var cv, a3, cw, a4, aa, cx, cy, a5, cz, cA, cB, cC, e, cD, cE, x int32
	var cF, cG, ab, ac, a6, a7, y, z, A, a8, a9, ba, bb, cH, s int32
	ad = 0
	bc = m.G0
	b = bc - 80
	m.G0 = b
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-7) <= 4294967290 {
		goto m
	}
	B = l0 + 48
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if be == 6 {
		goto n
	}
	ae = 1
	af = Fn9542(m, B, ae)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if af == 0 {
		a6 = B
		a7 = ae
		goto h
	}
	l = af
o:
	C = l0 - -64
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bh == 6 {
		goto p
	}
	ag = 2
	ah = Fn9542(m, C, ag)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if ah == 0 {
		a6 = C
		a7 = ag
		goto h
	}
	n = ah
q:
	u = 9355702
	if k == 2 {
		o = u
		goto c
	}
	D = l0 + 80
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bk == 4 {
		goto r
	}
	ai = 3
	bm = Fn9548(m, D, b+76, ai)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		ab = D
		ac = ai
		goto f
	}
s:
	if uint32(k) < 4 {
		o = u
		goto c
	}
	E = l0 + 96
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bo == 4 {
		goto t
	}
	aj = 4
	bq = Fn9548(m, E, b+72, aj)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		ab = E
		ac = aj
		goto f
	}
u:
	if k == 4 {
		o = u
		goto c
	}
	F = l0 + 112
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bs == 4 {
		goto v
	}
	ak = 5
	bu = Fn9548(m, F, b+68, ak)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		ab = F
		ac = ak
		goto f
	}
w:
	if k != 6 {
		o = u
		goto c
	}
	v = l0 + 128
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if bw != 6 {
		goto x
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if an != 0 {
		w = an
		goto i
	}
	ap = 0
y:
	o = ap + 16
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(aq-1073741824) <= 3221225472 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(G-1073741824) <= 3221225472 {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(ar-1073741824) <= 3221225472 {
		goto B
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	H = *(*int32)(unsafe.Add(a, uint32(l)+12))
	as = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(as) <= uint32(H) {
		goto C
	}
	I = base.B2i32(aq == G) & base.B2i32(G == ar)
	if I != 0 {
		goto D
	}
	at = H
E:
	if I != 0 {
		goto F
	}
	au = n
G:
	if I != 0 {
		goto H
	}
	av = l
I:
	aw = at
	J = au
	ax = av
J:
	Fn2363(m, b - -64, b+56, ax+16, aw, b+48)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, _consts[30]))
	if bE != 0 {
		x = b
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < ay {
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	Fn2363(m, b+60, b+52, J+16, bG, b+48)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, _consts[30]))
	if bI != 0 {
		e = b
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < az {
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = Fn2543(m, bK, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c = Fn2543(m, bN, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if K|c < 0 {
		goto M
	}
	if K == 0 {
		goto N
	}
	if c == 0 {
		goto O
	}
	f = Fn2541(m, b+48)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < aA {
		goto P
	}
	d = Fn2541(m, b+48)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < aB {
		goto Q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn26020(m, f, bW, bX, b+48)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < aC {
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn26020(m, d, b0, b1, b+48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < aD {
		goto S
	}
	aE = Fn24939(m, o, b+48)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < aF {
		goto T
	}
	aG = c + 1
	g = Fn9499(m, aG, 4, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	L = Fn9499(m, aG, 4, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if L != 0 {
		goto U
	}
	a5 = g
V:
	Fn9438(m, a5)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
k:
	Fn23931(m, aE)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
g:
	Fn23931(m, d)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
W:
	Fn23931(m, f)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e = b
b:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+60))
	Fn9438(m, cD)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	x = e
j:
	cF = *(*int32)(unsafe.Add(a, uint32(x)+64))
	Fn9438(m, cF)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	s = x
d:
	m.G0 = s + 80
	return
l:
	Fn9525(m, bb, ba, 0, a8, a9)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	s = b
	goto d
m:
	Fn9524(m, 2, 6)
	a = m.M
	bd = m.ExcPending
	if bd == 0 {
		a8 = 0
		a9 = ad
		ba = ad
		bb = t
		goto l
	}
a:
	return
e:
	a8 = y
	a9 = z
	ba = A
	bb = 9
	goto l
h:
	y = 4
	z = a6
	A = a7
	goto e
n:
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	l = bf
	goto o
p:
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	n = bi
	goto q
f:
	y = 0
	z = ab
	A = ac
	goto e
r:
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	goto s
t:
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	goto u
v:
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	goto w
i:
	ao = 16
	by = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bz = Fn27955(m, w+ao)
	a = m.M
	if by == bz {
		ap = w
		goto y
	}
	y = ao
	z = v
	A = 6
	goto e
x:
	al = 6
	am = Fn9542(m, v, al)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if am != 0 {
		w = am
		goto i
	}
	y = 16
	z = v
	A = al
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1073741823
	Fn9533(m, 3, 8955354, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	s = b
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1073741823
	Fn9533(m, 4, 8955354, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	s = b
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1073741823
	Fn9533(m, 5, 8955354, b+32)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	s = b
	goto d
C:
	aw = H
	J = n
	ax = l
	goto J
D:
	at = as
	goto E
F:
	au = l
	goto G
H:
	av = n
	goto I
K:
	*(*int32)(unsafe.Add(a, _consts[31])) = ay
	Fn2372(m, 0, 9173030)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	x = b
	goto j
L:
	*(*int32)(unsafe.Add(a, _consts[31])) = az
	Fn2372(m, 0, 9173030)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	e = b
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	e = b
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bQ * c
	e = b
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	bR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bR * K
	e = b
	goto b
P:
	*(*int32)(unsafe.Add(a, _consts[31])) = aA
	Fn2372(m, 0, 9248003)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto W
Q:
	*(*int32)(unsafe.Add(a, _consts[31])) = aB
	Fn2372(m, 0, 9247623)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
R:
	*(*int32)(unsafe.Add(a, _consts[31])) = aC
	Fn2372(m, 0, 9247954)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
S:
	*(*int32)(unsafe.Add(a, _consts[31])) = aD
	Fn2372(m, 0, 9247574)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
T:
	*(*int32)(unsafe.Add(a, _consts[31])) = aF
	Fn2372(m, 0, 8684813)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto k
U:
	aH = c + 1
	aI = 3
	aJ = aH & aI
	aK = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(aI) <= uint32(c) {
		goto X
	}
	O = aK
Y:
	P = h * O
	Q = g + O<<2
	aN = aJ
Z:
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	aO = aN - 1
	if aO != 0 {
		P = P + h
		Q = Q + 4
		aN = aO
		goto Z
	}
aa:
	b8 = Fn26022(m, f)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aP = Fn26023(m, f)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if aP == -1 {
		goto ab
	}
	R = aP
	S = L
	T = g
	V = b8
	aQ = R
	q = S
	r = T
	U = V
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cb + cc
	cd = Fn26022(m, d)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aR = Fn26023(m, d)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aR != -1 {
		goto ad
	}
ae:
	Fn26024(m, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn26022(m, f)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a3 = Fn26023(m, f)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if a3 != -1 {
		R = a3
		S = r
		T = q
		V = cu
		aQ = R
		q = S
		r = T
		U = V
		goto ac
	}
	a4 = r
	aa = q
af:
	cx = *(*int32)(unsafe.Add(a, uint32(aa+c<<2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = cx
	Fn9438(m, a4)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a5 = aa
	goto V
X:
	i = 0
	j = g
	aL = aK
ag:
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	*(*int32)(unsafe.Add(a, uint32(j+12))) = i + h*3
	*(*int32)(unsafe.Add(a, uint32(j+8))) = i + h<<1
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(j+aM))) = i + h
	N = aL + aM
	if aH&-4 != N {
		i = i + h<<2
		j = j + 16
		aL = N
		goto ag
	}
	if aJ == 0 {
		goto aa
	}
	O = N
	goto Y
ab:
	a4 = L
	aa = g
	goto af
ad:
	W = cd
	X = q
	Y = r
	aS = aR
ah:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aT = 1
	ch = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ci = Fn24316(m, aE, cg+U<<(uint(aT)%32), aQ-U, ch+W<<(uint(aT)%32), aS-W)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Y)))
	cl = *(*int32)(unsafe.Add(a, uint32(X)))
	aU = 4
	aV = X + aU
	cm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aW = cl + cm
	cn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aX = Y + aU
	co = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cn + co
	cp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ci != 0 {
		goto ai
	}
	aZ = 0
aj:
	a0 = ck + aZ
	if aY < a0 {
		goto ak
	}
	Z = a0
al:
	if aW < Z {
		goto am
	}
	a1 = Z
an:
	*(*int32)(unsafe.Add(a, uint32(aV))) = a1
	cq = Fn26022(m, d)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a2 = Fn26023(m, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if a2 != -1 {
		W = cq
		X = aV
		Y = aX
		aS = a2
		goto ah
	}
	goto ae
ai:
	aZ = cp
	goto aj
ak:
	Z = aY
	goto al
am:
	a1 = aW
	goto an
}
func Fn3151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, E, i, a4, F, G, a5, H, I, a6, J, a7, a8, a9, q, K int32
	var l, r, L, N, u, ba, v, O, P, bb, Q, bc, bd, be, R, S int32
	var bf, bg, T, U, V, W, X, Y, Z, aa, w, x, n, j, ab, bh int32
	var b, c, d, e, k, f, ac, bi, ad, ae, af, bj, bk, bl, ag, ah int32
	var ai, aj, ak, al, y, am, an, ao, ap, bm, bn, bo, aq, ar, z, as int32
	var at, au, av, bp, bq, br, aw, ax, ay, az, aA, A, aB, aC, aD, aE int32
	var bs, bt, bu, aF, aG, B, aH, aI, aJ, aK, bv, bw, bx, aL, aM, aN int32
	var aO, aP, by, bz, bA, aQ, aR, o, p, g, aS, s, h, aT, aU, aV int32
	var aW, aX, bB, aY, bC, bD, bE, bF, aZ, a0, a1, C, bG, a2, a3, D int32
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	E = 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if a4 == E {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q != 0 {
		goto m
	}
	R = t
	S = t
n:
	W = q
	X = R
	Y = i
	Z = S
	aa = 0
o:
	w = aa
	x = W
	n = X
	j = Y
	ab = Z
e:
	if w == 0 {
		goto p
	}
	s = x
	h = j
q:
	if uint32(l2) <= uint32(h) {
		goto r
	}
	aU = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if -64 <= aU {
		goto s
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aZ = aU&63 | bF<<6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aZ
	a0 = 1
	a1 = h + a0
	C = s - a0
	if C != 0 {
		s = C
		h = a1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n + 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bG+n<<2))) = aZ
	a2 = C
	a3 = a1
t:
	w = 0
	x = a2
	j = a3
	goto e
c:
	return D
k:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(F)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == F {
		D = E
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(a5) < uint32(H+I) {
		goto u
	}
	J = H << 2
	if J != 0 {
		goto v
	}
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = a8 + a9
	goto l
u:
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(a6)
	return 15
v:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, a7+I<<2, G, J)
	goto w
f:
	W = U
	X = l
	Y = V
	Z = r
	aa = 1
	goto o
x:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u&63 | bg<<6
	T = 1
	U = q - T
	V = i + T
	goto f
m:
	if uint32(l2) <= uint32(i) {
		goto y
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(r) <= uint32(l) {
		D = 15
		goto c
	}
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if N == L {
		U = q
		V = i
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(N) <= uint32(u) {
		goto z
	}
A:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(v)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O == v {
		goto B
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(r) < uint32(P+l) {
		goto C
	}
	Q = P << 2
	if Q != 0 {
		goto D
	}
E:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bd + be
	R = l
	S = r
	goto n
y:
	K = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = K
	D = K
	goto c
z:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(u) <= uint32(ba) {
		goto x
	}
	goto A
B:
	return 1
C:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	return 15
D:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bc+l<<2, O, Q)
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 15
d:
	goto F
p:
	if uint32(j) < uint32(l2) {
		goto G
	}
	aS = j
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aS
	return 0
G:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = bh
	c = j
I:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(d) <= uint32(b) {
		goto d
	}
	e = c + 1
	k = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = k & 255
	if 0 <= k {
		goto J
	}
	if uint32(k) <= 4294967263 {
		goto K
	}
	if uint32(k) <= 4294967279 {
		goto L
	}
	if uint32(k) <= 4294967284 {
		goto M
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aN == 0 {
		goto N
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(aO+b) {
		goto d
	}
	aP = aO << 2
	if aP != 0 {
		goto O
	}
P:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aQ = bz + bA
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ
	g = aQ
a:
	if l2 != e {
		b = g
		c = e
		goto I
	}
	aS = l2
	goto H
J:
	ac = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bi+b<<2))) = f
	g = ac
	goto a
b:
	w = 1
	x = o
	n = b
	j = p
	ab = d
	goto e
K:
	if !(uint32(k) <= 4294967233) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 31
		ah = 1
		o = ah
		p = c + ah
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(ae+b) {
		goto d
	}
	af = ae << 2
	if af != 0 {
		goto R
	}
S:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ag = bk + bl
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ag
	g = ag
	goto a
Q:
	return 1
R:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bj+b<<2, ad, af)
	goto S
g:
	o = aR
	p = c + 1
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 15
	if l2 == e {
		goto T
	}
	switch f - 224 {
	case 0:
		goto U
	default:
		aR = 2
		goto g
	case 13:
		goto V
	}
T:
	switch f - 224 {
	case 0:
		ai = 160
		aj = 191
		goto h
	default:
	case 13:
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	ak = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 2
	return ak
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ai)
	goto X
W:
	ai = 128
	aj = 159
	goto h
V:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -96 <= ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar&31 | 832
	o = 1
	p = c + 2
	goto b
U:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if !(uint32((al - -64)&255) <= 223) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = al & 63
		o = 1
		p = c + 2
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(y)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == y {
		goto Z
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(an+b) {
		goto aa
	}
	ap = an << 2
	if ap != 0 {
		goto ab
	}
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = bn + bo
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
	g = aq
	goto a
Z:
	return 1
aa:
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + ao
	return 15
ab:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bm+b<<2, am, ap)
	goto ac
Y:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(z)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as == z {
		goto ad
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(at+b) {
		goto ae
	}
	av = at << 2
	if av != 0 {
		goto af
	}
ag:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aw = bq + br
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw
	g = aw
	goto a
ad:
	return 1
ae:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + au
	return 15
af:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bp+b<<2, as, av)
	goto ag
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f & 7
	if l2 == e {
		goto ah
	}
	switch f - 240 {
	case 0:
		goto ai
	default:
		aR = 3
		goto g
	case 4:
		goto aj
	}
ah:
	switch f - 240 {
	case 0:
		ax = 144
		ay = 191
		goto i
	default:
	case 4:
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	az = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 3
	return az
i:
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(ax)
	goto al
ak:
	ax = 128
	ay = 143
	goto i
j:
	aM = 2
	o = aM
	p = c + aM
	goto b
aj:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -112 <= aG {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aG&15 | 256
	goto j
ai:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if !(uint32((aA - -64)&255) <= 207) {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aA & 63
		goto j
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(A)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aB == A {
		goto an
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(aC+b) {
		goto ao
	}
	aE = aC << 2
	if aE != 0 {
		goto ap
	}
aq:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = bt + bu
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF
	g = aF
	goto a
an:
	return 1
ao:
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + aD
	return 15
ap:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bs+b<<2, aB, aE)
	goto aq
am:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = B
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(B)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aH == B {
		goto ar
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(aI+b) {
		goto as
	}
	aK = aI << 2
	if aK != 0 {
		goto at
	}
au:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aL = bw + bx
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aL
	g = aL
	goto a
ar:
	return 1
as:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + aJ
	return 15
at:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bv+b<<2, aH, aK)
	goto au
N:
	return 1
O:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, by+b<<2, aN, aP)
	goto P
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	aT = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
	return aT
s:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aW == aV {
		goto av
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ab) < uint32(aX+n) {
		goto aw
	}
	aY = aX << 2
	if aY != 0 {
		goto ax
	}
ay:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bD + bE
	a2 = s
	a3 = h
	goto t
av:
	return 1
aw:
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return 15
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, bC+n<<2, aW, aY)
	goto ay
}
func Fn3485(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if g == 25538056 {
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
	cB = *(*int32)(unsafe.Add(a, uint32(bc<<5+25477440+bd<<2)))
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
	Fn3493(m, cC, l1, 25)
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
	Fn3493(m, cy, l1, 23)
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
	Fn3493(m, cG, l1, 22)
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
	cK = *(*int32)(unsafe.Add(a, uint32(bi<<5+25477440+bj<<2)))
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
	bV = Fn3527(m, l0, 181, l+12)
	a = m.M
	N = Fn3527(m, l0, 178, l+8)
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
	f = Fn3471(m, l0, c, 2)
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
	b8 = Fn2953(m, b5, b7, f)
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
	cl = Fn2953(m, dG, dH+1, f)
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
	i = Fn3471(m, l0, c, 2)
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
func Fn4995(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b2, d, aC, b3, F, b4, b5, ad, b6, aD, b7, ae, b8, aE, b9, G int32
	var e, ca, af, H, cb, aF, cc, ag, ah, aG, aH, aI, I, aJ, J, aK int32
	var cd, ai, ce, aL, cf, cg, aj, ch, aM, ci, cj, ck, K, cl, cm, L int32
	var aN, cn, co, cp, N, aO, cq, cr, aP, cs, O, aQ, ct, cu, cv, P int32
	var aR, cw, cx, aS, aT, cy int32
	var cz, ak, b, cA, al, c, aU, aV, i, aW, aX, Q, j, aY, aZ, R float64
	var f, am, a0, S, a1, a2, a3, u, a4, a5, k, a6, a7, T, l, a8 float64
	var a9, U, g, an, ba, V, bb, bc, v, bd, be, n, bf, bg, W, o float64
	var bh, bi, X, h, ao, bj, Y, bk, bl, bm, w, bn, bo, p, bp, bq float64
	var Z, q, br, bs, aa, r, ap, bt, ab, bu, bv, bw, bx, by, s float64
	var cB, x, aq, bz, bA, bB, y, ar, bC, bD, bE, as, cC, at, au, cD int64
	var z, av, bF, bG, bH, A, aw, bI, bJ, bK, cE, ax, t, cF, B, ay int64
	var bL, bM, bN, C, az, bO, bP, bQ, bR, cG, bS, ac, bT, cH, D, aA int64
	var bU, bV, bW, E, aB, bX, bY, bZ, b0, cI, cJ, b1 int64
	b2 = m.G0
	d = b2 - 32
	m.G0 = d
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aC&-2 != 2 {
		goto s
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = l0 + 48
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if b6 == 5 {
		goto t
	}
	aD = 1
	ak = Fn9551(m, ad, aD)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if base.F64_ne(ak, ak) != 0 {
		aS = ad
		aT = aD
		goto p
	}
	b = ak
u:
	ae = l0 - -64
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if b8 == 5 {
		goto v
	}
	aE = 2
	al = Fn9551(m, ae, aE)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if base.F64_ne(al, al) != 0 {
		aS = ae
		aT = aE
		goto p
	}
	c = al
w:
	if aC == 2 {
		goto x
	}
	G = l0 + 80
	e = *(*int32)(unsafe.Add(a, _consts[32]))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ca != 8 {
		aj = e
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(G)))
	if e == 0 {
		ai = af
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if H == e {
		ai = af
		goto r
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if cb&1 != 0 {
		goto y
	}
	aI = H
z:
	I = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aJ = base.B2i32(I == e)
	if I == e {
		J = aJ
		goto f
	}
	if I != 0 {
		aI = I
		goto z
	}
	J = aJ
f:
	aK = J
A:
	if aK == 0 {
		goto B
	}
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	ai = cd
r:
	ce = *(*int32)(unsafe.Add(a, uint32(ai-8)))
	aL = ce
C:
	if uint64(base.I64_reinterpret_f64(b)<<1) < 18437736874454810624 {
		goto D
	}
	Fn9533(m, 1, 8787181, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	return
s:
	Fn9524(m, 2, 3)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	F = 0
	Fn9525(m, 1, F, F, F, F)
	a = m.M
	b4 = m.ExcPending
	if b4 == 0 {
		goto b
	}
a:
	return
p:
	Fn9525(m, 9, aT, 0, 20, aS)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
t:
	cz = *(*float64)(unsafe.Add(a, uint32(ad)))
	b = cz
	goto u
v:
	cA = *(*float64)(unsafe.Add(a, uint32(ae)))
	c = cA
	goto w
D:
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto E
	}
	K = b5 - 16
	switch aL - 1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
		goto b
	}
q:
	if aj == 0 {
		goto J
	}
	aM = 3
	ci = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Fn9525(m, aM, aM, ci+16, 0, G)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
B:
	cg = *(*int32)(unsafe.Add(a, _consts[32]))
	aj = cg
	goto q
x:
	aL = 1
	goto C
y:
	aF = *(*int32)(unsafe.Add(a, uint32(H)+272))
	if aF == 0 {
		goto K
	}
	cc = *(*int32)(unsafe.Add(a, uint32(H)+288))
	ag = cc
	ah = aF - 1
L:
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	aH = base.B2i32(aG == e)
	if aG == e {
		J = aH
		goto f
	}
	if ah != 0 {
		ag = ag + 4
		ah = ah - 1
		goto L
	}
	J = aH
	goto f
K:
	aK = 0
	goto A
J:
	Fn9525(m, 9, 3, 0, 18, G)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
E:
	Fn9533(m, 2, 8787181, 0)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto b
I:
	if base.F64_ge(b, c) != 0 {
		goto M
	}
	cH = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cH
	cv = m.G0
	P = cv - 16
	m.G0 = P
	bn = base.F64_abs(b)
	bo = base.F64_abs(c)
	if base.F64_gt(bn, bo) != 0 {
		goto N
	}
	q = float64(-1.7976931348623157e+308)
	if base.F64_eq(c, c)&base.F64_eq(q, q) == 0 {
		goto O
	}
	E = base.I64_reinterpret_f64(c)
	aB = base.I64_reinterpret_f64(q)
	if E != aB {
		goto P
	}
	bs = q
Q:
	aa = bs
g:
	r = base.F64_sub(c, aa)
R:
	ap = base.F64_div(c, r)
	bt = base.F64_div(b, r)
	ab = base.F64_sub(ap, bt)
	aR = base.F64_le(bn, bo)
	if aR != 0 {
		goto S
	}
	bu = base.F64_sub(ap, base.F64_add(bt, ab))
T:
	bv = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ge(b, c) != 0 {
		s = bv
		goto h
	}
	bw = base.F64_ceil(ab)
	b0 = base.I64_extend_i32_u(base.F64_eq(ab, bw)&base.F64_gt(bu, float64(0))) + base.I64_trunc_sat_f64_u(bw)
	if uint64(b0) < 2 {
		s = bv
		goto h
	}
	cI = *(*int64)(unsafe.Add(a, uint32(d+24)))
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = cI
	cJ = Fn4967(m, P+8, b0-2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	b1 = cJ + 1
	bx = base.F64_mul(r, base.F64_convert_i64_u(b1&3))
	by = base.F64_mul(r, base.F64_convert_i64_u(int64(uint64(b1)>>2)))
	if aR != 0 {
		goto U
	}
	s = base.F64_add(bx, base.F64_mul(base.F64_add(base.F64_mul(b, float64(0.25)), by), float64(4)))
h:
	m.G0 = P + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = s
	if base.F64_eq(s, s) != 0 {
		goto b
	}
	Fn11873(m, 9227502, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto b
H:
	if base.F64_ge(b, c) != 0 {
		goto V
	}
	cF = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cF
	aP = 16
	cs = m.G0
	O = cs - aP
	m.G0 = O
	bd = base.F64_abs(b)
	be = base.F64_abs(c)
	if base.F64_gt(bd, be) != 0 {
		goto W
	}
	o = float64(-1.7976931348623157e+308)
	if base.F64_eq(c, c)&base.F64_eq(o, o) == 0 {
		goto X
	}
	C = base.I64_reinterpret_f64(c)
	az = base.I64_reinterpret_f64(o)
	if C != az {
		goto Y
	}
	bi = o
Z:
	X = bi
i:
	h = base.F64_sub(c, X)
aa:
	ao = base.F64_div(c, h)
	bj = base.F64_div(b, h)
	Y = base.F64_sub(ao, bj)
	aQ = base.F64_le(bd, be)
	if aQ != 0 {
		goto ab
	}
	bk = base.F64_sub(ao, base.F64_add(bj, Y))
ac:
	bl = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ge(b, c) != 0 {
		w = bl
		goto c
	}
	bm = base.F64_ceil(Y)
	bR = base.I64_extend_i32_u(base.F64_eq(Y, bm)&base.F64_gt(bk, float64(0))) + base.I64_trunc_sat_f64_u(bm)
	if bR == 0 {
		w = bl
		goto c
	}
	cG = *(*int64)(unsafe.Add(a, uint32(d+aP)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cG
	bS = bR - 1
	ac = Fn4967(m, O+8, bS)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if aQ != 0 {
		goto ad
	}
	if ac == bS {
		w = c
		goto c
	}
	bT = ac + 1
	w = base.F64_add(base.F64_mul(h, base.F64_convert_i64_u(bT&3)), base.F64_mul(base.F64_add(base.F64_mul(b, float64(0.25)), base.F64_mul(h, base.F64_convert_i64_u(int64(uint64(bT)>>2)))), float64(4)))
c:
	m.G0 = O + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = w
	goto b
G:
	if base.F64_gt(b, c) != 0 {
		goto ae
	}
	cD = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cD
	cp = m.G0
	N = cp - 16
	m.G0 = N
	a4 = base.F64_abs(b)
	a5 = base.F64_abs(c)
	if base.F64_gt(a4, a5) != 0 {
		goto af
	}
	l = float64(-1.7976931348623157e+308)
	if base.F64_eq(c, c)&base.F64_eq(l, l) == 0 {
		goto ag
	}
	A = base.I64_reinterpret_f64(c)
	aw = base.I64_reinterpret_f64(l)
	if A != aw {
		goto ah
	}
	a9 = l
ai:
	U = a9
j:
	g = base.F64_sub(c, U)
aj:
	an = base.F64_div(c, g)
	ba = base.F64_div(b, g)
	V = base.F64_sub(an, ba)
	aO = base.F64_le(a4, a5)
	if aO != 0 {
		goto ak
	}
	bb = base.F64_sub(an, base.F64_add(ba, V))
al:
	if base.F64_gt(b, c) != 0 {
		v = math.Float64frombits(uint64(0x7ff8000000000000))
		goto d
	}
	cE = *(*int64)(unsafe.Add(a, uint32(d+8)))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = cE
	bc = base.F64_ceil(V)
	ax = base.I64_extend_i32_u(base.F64_eq(V, bc)&base.F64_gt(bb, float64(0))) + base.I64_trunc_sat_f64_u(bc)
	t = Fn4967(m, N+8, ax)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if aO != 0 {
		goto am
	}
	if t == ax {
		v = c
		goto d
	}
	v = base.F64_add(base.F64_mul(g, base.F64_convert_i64_u(t&3)), base.F64_mul(base.F64_add(base.F64_mul(b, float64(0.25)), base.F64_mul(g, base.F64_convert_i64_u(int64(uint64(t)>>2)))), float64(4)))
d:
	m.G0 = N + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = v
	goto b
F:
	if base.F64_ge(b, c) != 0 {
		goto an
	}
	cB = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(d))) = cB
	cm = m.G0
	L = cm - 16
	m.G0 = L
	aU = base.F64_abs(b)
	aV = base.F64_abs(c)
	if base.F64_gt(aU, aV) != 0 {
		goto ao
	}
	j = float64(-1.7976931348623157e+308)
	if base.F64_eq(c, c)&base.F64_eq(j, j) == 0 {
		goto ap
	}
	y = base.I64_reinterpret_f64(c)
	ar = base.I64_reinterpret_f64(j)
	if y != ar {
		goto aq
	}
	aZ = j
ar:
	R = aZ
k:
	f = base.F64_sub(c, R)
as:
	am = base.F64_div(c, f)
	a0 = base.F64_div(b, f)
	S = base.F64_sub(am, a0)
	aN = base.F64_le(aU, aV)
	if aN != 0 {
		goto at
	}
	a1 = base.F64_sub(am, base.F64_add(a0, S))
au:
	a2 = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ge(b, c) != 0 {
		u = a2
		goto e
	}
	a3 = base.F64_ceil(S)
	as = base.I64_extend_i32_u(base.F64_eq(S, a3)&base.F64_gt(a1, float64(0))) + base.I64_trunc_sat_f64_u(a3)
	if as == 0 {
		u = a2
		goto e
	}
	cC = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = cC
	at = Fn4967(m, L+8, as-1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if aN != 0 {
		goto av
	}
	u = base.F64_add(base.F64_mul(f, base.F64_convert_i64_u(at&3)), base.F64_mul(base.F64_add(base.F64_mul(b, float64(0.25)), base.F64_mul(f, base.F64_convert_i64_u(int64(uint64(at)>>2)))), float64(4)))
e:
	m.G0 = L + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = u
	goto b
an:
	Fn9533(m, 2, 9235247, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
ao:
	i = float64(1.7976931348623157e+308)
	if base.F64_eq(b, b)&base.F64_eq(i, i) == 0 {
		goto aw
	}
	x = base.I64_reinterpret_f64(b)
	aq = base.I64_reinterpret_f64(i)
	if x != aq {
		goto ax
	}
	aX = i
ay:
	Q = aX
l:
	f = base.F64_sub(Q, b)
	goto as
aw:
	Q = base.F64_add(b, i)
	goto l
ax:
	bz = 9223372036854775807
	bA = aq & bz
	bB = x & bz
	if bB == 0 {
		goto az
	}
	if base.B2i32(0 <= x^aq)&base.B2i32(uint64(bB) <= uint64(bA)) == 0 {
		goto aA
	}
	aX = base.F64_reinterpret_i64(x + 1)
	goto ay
az:
	if bA == 0 {
		goto aB
	}
	aW = base.F64_copysign(float64(5e-324), i)
aC:
	Q = aW
	goto l
aB:
	aW = i
	goto aC
aA:
	Q = base.F64_reinterpret_i64(x - 1)
	goto l
ap:
	R = base.F64_add(c, j)
	goto k
aq:
	bC = 9223372036854775807
	bD = ar & bC
	bE = y & bC
	if bE == 0 {
		goto aD
	}
	if base.B2i32(0 <= y^ar)&base.B2i32(uint64(bE) <= uint64(bD)) == 0 {
		goto aE
	}
	aZ = base.F64_reinterpret_i64(y + 1)
	goto ar
aD:
	if bD == 0 {
		goto aF
	}
	aY = base.F64_copysign(float64(5e-324), j)
aG:
	R = aY
	goto k
aF:
	aY = j
	goto aG
aE:
	R = base.F64_reinterpret_i64(y - 1)
	goto k
at:
	a1 = base.F64_sub(base.F64_div(base.F64_neg(b), f), base.F64_sub(S, am))
	goto au
av:
	au = at + 1
	if au == as {
		u = b
		goto e
	}
	u = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(c, float64(0.25)), base.F64_mul(f, base.F64_convert_i64_u(int64(uint64(au)>>2)))), float64(4)), base.F64_mul(f, base.F64_convert_i64_u(au&3)))
	goto e
ae:
	Fn9533(m, 2, 9235195, 0)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto b
af:
	k = float64(1.7976931348623157e+308)
	if base.F64_eq(b, b)&base.F64_eq(k, k) == 0 {
		goto aH
	}
	z = base.I64_reinterpret_f64(b)
	av = base.I64_reinterpret_f64(k)
	if z != av {
		goto aI
	}
	a7 = k
aJ:
	T = a7
m:
	g = base.F64_sub(T, b)
	goto aj
aH:
	T = base.F64_add(b, k)
	goto m
aI:
	bF = 9223372036854775807
	bG = av & bF
	bH = z & bF
	if bH == 0 {
		goto aK
	}
	if base.B2i32(0 <= z^av)&base.B2i32(uint64(bH) <= uint64(bG)) == 0 {
		goto aL
	}
	a7 = base.F64_reinterpret_i64(z + 1)
	goto aJ
aK:
	if bG == 0 {
		goto aM
	}
	a6 = base.F64_copysign(float64(5e-324), k)
aN:
	T = a6
	goto m
aM:
	a6 = k
	goto aN
aL:
	T = base.F64_reinterpret_i64(z - 1)
	goto m
ag:
	U = base.F64_add(c, l)
	goto j
ah:
	bI = 9223372036854775807
	bJ = aw & bI
	bK = A & bI
	if bK == 0 {
		goto aO
	}
	if base.B2i32(0 <= A^aw)&base.B2i32(uint64(bK) <= uint64(bJ)) == 0 {
		goto aP
	}
	a9 = base.F64_reinterpret_i64(A + 1)
	goto ai
aO:
	if bJ == 0 {
		goto aQ
	}
	a8 = base.F64_copysign(float64(5e-324), l)
aR:
	U = a8
	goto j
aQ:
	a8 = l
	goto aR
aP:
	U = base.F64_reinterpret_i64(A - 1)
	goto j
ak:
	bb = base.F64_sub(base.F64_div(base.F64_neg(b), g), base.F64_sub(V, an))
	goto al
am:
	if t == ax {
		v = b
		goto d
	}
	v = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(c, float64(0.25)), base.F64_mul(g, base.F64_convert_i64_u(int64(uint64(t)>>2)))), float64(4)), base.F64_mul(g, base.F64_convert_i64_u(t&3)))
	goto d
V:
	Fn9533(m, 2, 9235247, 0)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
W:
	n = float64(1.7976931348623157e+308)
	if base.F64_eq(b, b)&base.F64_eq(n, n) == 0 {
		goto aS
	}
	B = base.I64_reinterpret_f64(b)
	ay = base.I64_reinterpret_f64(n)
	if B != ay {
		goto aT
	}
	bg = n
aU:
	W = bg
n:
	h = base.F64_sub(W, b)
	goto aa
aS:
	W = base.F64_add(b, n)
	goto n
aT:
	bL = 9223372036854775807
	bM = ay & bL
	bN = B & bL
	if bN == 0 {
		goto aV
	}
	if base.B2i32(0 <= B^ay)&base.B2i32(uint64(bN) <= uint64(bM)) == 0 {
		goto aW
	}
	bg = base.F64_reinterpret_i64(B + 1)
	goto aU
aV:
	if bM == 0 {
		goto aX
	}
	bf = base.F64_copysign(float64(5e-324), n)
aY:
	W = bf
	goto n
aX:
	bf = n
	goto aY
aW:
	W = base.F64_reinterpret_i64(B - 1)
	goto n
X:
	X = base.F64_add(c, o)
	goto i
Y:
	bO = 9223372036854775807
	bP = az & bO
	bQ = C & bO
	if bQ == 0 {
		goto aZ
	}
	if base.B2i32(0 <= C^az)&base.B2i32(uint64(bQ) <= uint64(bP)) == 0 {
		goto a0
	}
	bi = base.F64_reinterpret_i64(C + 1)
	goto Z
aZ:
	if bP == 0 {
		goto a1
	}
	bh = base.F64_copysign(float64(5e-324), o)
a2:
	X = bh
	goto i
a1:
	bh = o
	goto a2
a0:
	X = base.F64_reinterpret_i64(C - 1)
	goto i
ab:
	bk = base.F64_sub(base.F64_div(base.F64_neg(b), h), base.F64_sub(Y, ao))
	goto ac
ad:
	w = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(c, float64(0.25)), base.F64_mul(h, base.F64_convert_i64_u(int64(uint64(ac)>>2)))), float64(4)), base.F64_mul(h, base.F64_convert_i64_u(ac&3)))
	goto c
M:
	Fn9533(m, 2, 9235247, 0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto b
N:
	p = float64(1.7976931348623157e+308)
	if base.F64_eq(b, b)&base.F64_eq(p, p) == 0 {
		goto a3
	}
	D = base.I64_reinterpret_f64(b)
	aA = base.I64_reinterpret_f64(p)
	if D != aA {
		goto a4
	}
	bq = p
a5:
	Z = bq
o:
	r = base.F64_sub(Z, b)
	goto R
a3:
	Z = base.F64_add(b, p)
	goto o
a4:
	bU = 9223372036854775807
	bV = aA & bU
	bW = D & bU
	if bW == 0 {
		goto a6
	}
	if base.B2i32(0 <= D^aA)&base.B2i32(uint64(bW) <= uint64(bV)) == 0 {
		goto a7
	}
	bq = base.F64_reinterpret_i64(D + 1)
	goto a5
a6:
	if bV == 0 {
		goto a8
	}
	bp = base.F64_copysign(float64(5e-324), p)
a9:
	Z = bp
	goto o
a8:
	bp = p
	goto a9
a7:
	Z = base.F64_reinterpret_i64(D - 1)
	goto o
O:
	aa = base.F64_add(c, q)
	goto g
P:
	bX = 9223372036854775807
	bY = aB & bX
	bZ = E & bX
	if bZ == 0 {
		goto ba
	}
	if base.B2i32(0 <= E^aB)&base.B2i32(uint64(bZ) <= uint64(bY)) == 0 {
		goto bb
	}
	bs = base.F64_reinterpret_i64(E + 1)
	goto Q
ba:
	if bY == 0 {
		goto bc
	}
	br = base.F64_copysign(float64(5e-324), q)
bd:
	aa = br
	goto g
bc:
	br = q
	goto bd
bb:
	aa = base.F64_reinterpret_i64(E - 1)
	goto g
S:
	bu = base.F64_sub(base.F64_div(base.F64_neg(b), r), base.F64_sub(ab, ap))
	goto T
U:
	s = base.F64_sub(base.F64_mul(base.F64_sub(base.F64_mul(c, float64(0.25)), by), float64(4)), bx)
	goto h
}
func Fn5121(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, ds, f, dt, du, c, dv, dw, dx, dy, dz, dA, dB, e, a8, p int32
	var a9, dC, u, dD, dE, ba, bb, dF, b, d, dG, bc, A, bd, dH, be int32
	var bf, dI, j, bg, bh, bi, B, C, bj, dJ, bk, dK, bl, D, bm, E int32
	var bn, dL, dM, F, bo, bp, G, H, bq, dN, br, dO, bs, I, bt, J int32
	var dP, K, bu, bv, L, N, bw, dQ, bx, dR, by, O, bz, P, Q, bA int32
	var bB, bC, R, S, bD, dS, bE, dT, bF, T, bG, U, bH, dU, bI, bJ int32
	var bK, bL, V, W, bM, dV, bN, dW, bO, X, bP, Y, bQ, dX, dY, Z int32
	var bR, bS, aa, ab, bT, dZ, bU, d0, bV, ac, bW, ad, bX, v, bY, ae int32
	var af, bZ, d1, b0, d2, b1, ag, b2, ah, ai, aj, b3, b4, b5, ak, al int32
	var b6, d3, b7, d4, b8, am, b9, an, ca, d5, cb, cc, cd, ce, ao, ap int32
	var cf, d6, cg, d7, ch, aq, ci, ar, cj, d8, ck, d9, cl, cm, as, at int32
	var cn, ea, co, eb, cp, au, cq, av, aw, cr, ec, cs, ct, ax, ay, cu int32
	var ed, cv, ee, cw, az, cx, aA, cy, ef, eg, q, cz, cA, aB, aC, cB int32
	var eh, cC, ei, cD, aD, cE, aE, aF, cF, cG, cH, aG, aH, cI, ej, cJ int32
	var ek, cK, aI, cL, aJ, cM, el, aK, aL, cN, cO, aM, aN, cP, em, cQ int32
	var en, cR, aO, cS, aP, cT, eo, cU, cV, cW, cX, aQ, aR, cY, ep, cZ int32
	var eq, c0, aS, c1, aT, c2, er, es, c3, c4, c5, aU, aV, c6, et, c7 int32
	var eu, c8, aW, c9, aX, h, ev, ew, da, db, r, ex, s, ey, ez, eA int32
	var eB, i, eC, dc, eD, dd, eE, de, eF, eG, eH, eI, eJ, aY, aZ, a0 int32
	var a1, eK, g, k, w, eL, df, eM, dg, eN, eO, eP, dh, a2, eQ, eR int32
	var eS, eT, di, eU, eV, eW, x, eX, dj, dk, a3, l, a4, t, dl, a5 int32
	var dm, dn, y, z, do, dp, eY, eZ, e0, a6, e1, e2, n, e3, e4, dq int32
	var e5, a7, e6, dr, e7 int32
	_, _ = dw, eV
	o = 0
	ds = m.G0
	f = ds - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if dt == 8 {
		goto H
	}
I:
	dv = *(*int32)(unsafe.Add(a, _consts[33]))
	dw = Fn9980(m, dv, 8413189, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = f + 16
	return
K:
	dB = m.G0
	e = dB - 32
	m.G0 = e
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == a8 {
		goto L
	}
	u = l0 + 48
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if dD == 6 {
		goto M
	}
	ba = 1
	bb = Fn9542(m, u, ba)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if bb != 0 {
		b = bb
		goto i
	}
	aY = u
	aZ = 9
	a0 = ba
	a1 = 4
j:
	Fn9525(m, aZ, a0, 0, a1, aY)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = e + 32
	if g == -1 {
		goto N
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if eL&2 != 0 {
		goto O
	}
	eQ = Fn5446(m, c, w, k)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if 0 <= eQ {
		goto k
	}
	Fn9438(m, w)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
P:
	dy = Fn5545(m, c)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if 0 <= dy {
		goto K
	}
	Fn5012(m, c)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto J
H:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(du-8)))
	if c != 0 {
		goto P
	}
	goto I
a:
	return
L:
	a9 = 1
	Fn9524(m, a9, -1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	aY = o
	aZ = a9
	a0 = o
	a1 = o
	goto j
i:
	d = p - 1
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if dG&8 != 0 {
		goto Q
	}
	if d <= 0 {
		goto l
	}
	A = l0 + 72
	bd = d
R:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if dH == 6 {
		goto S
	}
	bf = 0
	Fn8924(m, bf, 2, 8464174, bf)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	g = -1
	goto b
M:
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	b = dE
	goto i
Q:
	if d != 0 {
		goto T
	}
	bc = 1
U:
	aY = u
	aZ = 10
	a0 = bc
	a1 = o
	goto j
T:
	bc = p
	goto U
l:
	j = l0 - -64
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bg == 6 {
		goto V
	}
	F = bg
W:
	if F == 4 {
		goto X
	}
	K = F
Y:
	if K == 5 {
		goto Z
	}
	Z = K
aa:
	if Z != 4 {
		q = Z
		goto f
	}
	bR = b + 16
	bS = 9081245
	if bR == bS {
		goto ab
	}
	aa = bR
	ab = bS
	bT = 4
ac:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[34]))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+uint32(_consts[34]))))
	if bU == bV {
		goto ad
	}
	ad = bU - bV
m:
	if ad == 0 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bX != 4 {
		q = bX
		goto f
	}
	v = b + 16
	bY = 9019544
	if v == bY {
		goto ae
	}
	ae = v
	af = bY
	bZ = 4
af:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[34]))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[34]))))
	if b0 == b1 {
		goto ag
	}
	ah = b0 - b1
n:
	if ah == 0 {
		goto ah
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cl != 4 {
		q = cl
		goto f
	}
	cm = 9124977
	if v == cm {
		goto ai
	}
	as = v
	at = cm
	cn = 4
aj:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[34]))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[34]))))
	if co == cp {
		goto ak
	}
	av = co - cp
o:
	if av == 0 {
		goto al
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = eg
f:
	if q == 7 {
		goto am
	}
	c3 = q
an:
	if c3 != 5 {
		goto p
	}
	c4 = b + 16
	c5 = 9038485
	if c4 == c5 {
		goto ao
	}
	aU = c4
	aV = c5
	c6 = 5
ap:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[34]))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[34]))))
	if c7 == c8 {
		goto aq
	}
	aX = c7 - c8
q:
	if aX != 0 {
		goto p
	}
	h = -559038241
e:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = h
d:
	Fn5440(m, e+16, p, 9070061, 8)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	Fn5479(m, e+16, b)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	if d <= 0 {
		goto r
	}
	if d != 0 {
		goto ar
	}
	da = 0
as:
	db = d
	r = da
at:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if ex == 6 {
		goto au
	}
	eA = Fn11646(m, r)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	i = eA
s:
	Fn5479(m, e+16, i)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if dc&64 != 0 {
		goto g
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i)))
	dd = eD - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = dd
	if dd != 0 {
		goto g
	}
	if dc&128 != 0 {
		goto av
	}
	Fn9438(m, i)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
g:
	de = db - 1
	if de != 0 {
		db = de
		r = r + 16
		goto at
	}
r:
	eH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(f))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = eI
	g = 0
	goto b
S:
	be = bd - 1
	if be != 0 {
		A = A + 16
		bd = be
		goto R
	}
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = b + 16
	Fn8924(m, 0, 2, 9262861, e)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	g = -1
	goto b
aw:
	Fn5440(m, e+16, p, 9070061, 8)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn5479(m, e+16, b)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto r
V:
	bh = b + 16
	bi = 9104188
	if bh == bi {
		goto ax
	}
	B = bh
	C = bi
	bj = 6
ay:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[34]))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[34]))))
	if bk == bl {
		goto az
	}
	E = bk - bl
t:
	if E == 0 {
		goto aA
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = dM
	goto W
ax:
	E = 0
	goto t
aB:
	E = 0
	goto t
az:
	D = 1
	bm = bj - D
	if bm != 0 {
		B = B + D
		C = C + D
		bj = bm
		goto ay
	}
	goto aB
aA:
	if 0 < d {
		goto d
	}
	bn = 0
	Fn8924(m, bn, 2, 8916523, bn)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	g = -1
	goto b
X:
	bo = b + 16
	bp = 9064189
	if bo == bp {
		goto aC
	}
	G = bo
	H = bp
	bq = 4
aD:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+uint32(_consts[34]))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[34]))))
	if br == bs {
		goto aE
	}
	J = br - bs
u:
	if J == 0 {
		goto aF
	}
	dP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = dP
	goto Y
aC:
	J = 0
	goto u
aG:
	J = 0
	goto u
aE:
	I = 1
	bt = bq - I
	if bt != 0 {
		G = G + I
		H = H + I
		bq = bt
		goto aD
	}
	goto aG
aF:
	h = -559038242
	goto e
Z:
	bu = b + 16
	bv = 9090736
	if bu == bv {
		goto aH
	}
	L = bu
	N = bv
	bw = 5
aI:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+uint32(_consts[34]))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[34]))))
	if bx == by {
		goto aJ
	}
	P = bx - by
v:
	if P == 0 {
		goto aK
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = dY
	goto aa
aH:
	P = 0
	goto v
aL:
	P = 0
	goto v
aJ:
	O = 1
	bz = bw - O
	if bz != 0 {
		L = L + O
		N = N + O
		bw = bz
		goto aI
	}
	goto aL
aK:
	if d <= 0 {
		goto aw
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bA == 4 {
		goto aM
	}
	bI = Q
	bJ = bA
aN:
	if bJ == 5 {
		goto aO
	}
aP:
	bQ = 0
	Fn8924(m, bQ, 2, 8464174, bQ)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	g = -1
	goto b
aM:
	bB = Q + 16
	bC = 9126373
	if bB == bC {
		goto aQ
	}
	R = bB
	S = bC
	bD = 4
aR:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[34]))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[34]))))
	if bE == bF {
		goto aS
	}
	U = bE - bF
w:
	if U == 0 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	dU = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bI = bH
	bJ = dU
	goto aN
aQ:
	U = 0
	goto w
aT:
	U = 0
	goto w
aS:
	T = 1
	bG = bD - T
	if bG != 0 {
		R = R + T
		S = S + T
		bD = bG
		goto aR
	}
	goto aT
aO:
	bK = bI + 16
	bL = 9126372
	if bK == bL {
		goto aU
	}
	V = bK
	W = bL
	bM = 5
aV:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[34]))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[34]))))
	if bN == bO {
		goto aW
	}
	Y = bN - bO
x:
	if Y == 0 {
		goto d
	}
	goto aP
aU:
	Y = 0
	goto x
aX:
	Y = 0
	goto x
aW:
	X = 1
	bP = bM - X
	if bP != 0 {
		V = V + X
		W = W + X
		bM = bP
		goto aV
	}
	goto aX
ab:
	ad = 0
	goto m
aY:
	ad = 0
	goto m
ad:
	ac = 1
	bW = bT - ac
	if bW != 0 {
		aa = aa + ac
		ab = ab + ac
		bT = bW
		goto ac
	}
	goto aY
ae:
	ah = 0
	goto n
aZ:
	ah = 0
	goto n
ag:
	ag = 1
	b2 = bZ - ag
	if b2 != 0 {
		ae = ae + ag
		af = af + ag
		bZ = b2
		goto af
	}
	goto aZ
ah:
	ai = -559038241
	if d <= 0 {
		h = ai
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if b3 == 11 {
		goto a0
	}
	cb = aj
	cc = b3
a1:
	if cc == 8 {
		goto a2
	}
a3:
	cj = 0
	Fn8924(m, cj, 2, 8464174, cj)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	g = -1
	goto b
a4:
	if d != 1 {
		h = ai
		goto e
	}
	ck = 0
	Fn8924(m, ck, 2, 8916523, ck)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	g = -1
	goto b
a0:
	b4 = aj + 16
	b5 = 9110984
	if b4 == b5 {
		goto a5
	}
	ak = b4
	al = b5
	b6 = 11
a6:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[34]))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+uint32(_consts[34]))))
	if b7 == b8 {
		goto a7
	}
	an = b7 - b8
y:
	if an == 0 {
		goto a4
	}
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	d5 = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = ca
	cc = d5
	goto a1
a5:
	an = 0
	goto y
a8:
	an = 0
	goto y
a7:
	am = 1
	b9 = b6 - am
	if b9 != 0 {
		ak = ak + am
		al = al + am
		b6 = b9
		goto a6
	}
	goto a8
a2:
	cd = cb + 16
	ce = 9115877
	if cd == ce {
		goto a9
	}
	ao = cd
	ap = ce
	cf = 8
ba:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[34]))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[34]))))
	if cg == ch {
		goto bb
	}
	ar = cg - ch
z:
	if ar == 0 {
		h = ai
		goto e
	}
	goto a3
a9:
	ar = 0
	goto z
bc:
	ar = 0
	goto z
bb:
	aq = 1
	ci = cf - aq
	if ci != 0 {
		ao = ao + aq
		ap = ap + aq
		cf = ci
		goto ba
	}
	goto bc
ai:
	av = 0
	goto o
bd:
	av = 0
	goto o
ak:
	au = 1
	cq = cn - au
	if cq != 0 {
		as = as + au
		at = at + au
		cn = cq
		goto aj
	}
	goto bd
al:
	if 0 < d {
		goto be
	}
bf:
	cy = 0
	Fn8924(m, cy, 2, 8916523, cy)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	g = -1
	goto b
be:
	aw = -559038242
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	ec = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	if ec != 7 {
		h = aw
		goto e
	}
	cs = cr + 16
	ct = 9116945
	if cs == ct {
		goto bg
	}
	ax = cs
	ay = ct
	cu = 7
bh:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[34]))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[34]))))
	if cv == cw {
		goto bi
	}
	aA = cv - cw
A:
	if d != 1 {
		h = aw
		goto e
	}
	if aA != 0 {
		h = aw
		goto e
	}
	goto bf
bg:
	aA = 0
	goto A
bj:
	aA = 0
	goto A
bi:
	az = 1
	cx = cu - az
	if cx != 0 {
		ax = ax + az
		ay = ay + az
		cu = cx
		goto bh
	}
	goto bj
am:
	cz = b + 16
	cA = 9106699
	if cz == cA {
		goto bk
	}
	aB = cz
	aC = cA
	cB = 7
bl:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+uint32(_consts[34]))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+uint32(_consts[34]))))
	if cC == cD {
		goto bm
	}
	aE = cC - cD
B:
	if aE == 0 {
		goto bn
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c3 = es
	goto an
bk:
	aE = 0
	goto B
bo:
	aE = 0
	goto B
bm:
	aD = 1
	cE = cB - aD
	if cE != 0 {
		aB = aB + aD
		aC = aC + aD
		cB = cE
		goto bl
	}
	goto bo
bn:
	if d <= 0 {
		goto C
	}
	if d == 1 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cF = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if cF == 5 {
		goto bp
	}
	aK = aF
	aL = cF
bq:
	if aL == 6 {
		goto br
	}
	cU = aK
	cV = aL
bs:
	if cV != 7 {
		goto C
	}
	cW = cU + 16
	cX = 9116945
	if cW == cX {
		goto bt
	}
	aQ = cW
	aR = cX
	cY = 7
bu:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+uint32(_consts[34]))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[34]))))
	if cZ == c0 {
		goto bv
	}
	aT = cZ - c0
D:
	if aT == 0 {
		goto d
	}
C:
	c2 = 0
	Fn8924(m, c2, 2, 8464174, c2)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	g = -1
	goto b
bp:
	cG = aF + 16
	cH = 9090736
	if cG == cH {
		goto bw
	}
	aG = cG
	aH = cH
	cI = 5
bx:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[34]))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[34]))))
	if cJ == cK {
		goto by
	}
	aJ = cJ - cK
E:
	if aJ == 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	el = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aK = cM
	aL = el
	goto bq
bw:
	aJ = 0
	goto E
bz:
	aJ = 0
	goto E
by:
	aI = 1
	cL = cI - aI
	if cL != 0 {
		aG = aG + aI
		aH = aH + aI
		cI = cL
		goto bx
	}
	goto bz
br:
	cN = aK + 16
	cO = 9119383
	if cN == cO {
		goto bA
	}
	aM = cN
	aN = cO
	cP = 6
bB:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[34]))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(en)+uint32(_consts[34]))))
	if cQ == cR {
		goto bC
	}
	aP = cQ - cR
F:
	if aP == 0 {
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eo = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	cU = cT
	cV = eo
	goto bs
bA:
	aP = 0
	goto F
bD:
	aP = 0
	goto F
bC:
	aO = 1
	cS = cP - aO
	if cS != 0 {
		aM = aM + aO
		aN = aN + aO
		cP = cS
		goto bB
	}
	goto bD
bt:
	aT = 0
	goto D
bE:
	aT = 0
	goto D
bv:
	aS = 1
	c1 = cY - aS
	if c1 != 0 {
		aQ = aQ + aS
		aR = aR + aS
		cY = c1
		goto bu
	}
	goto bE
ao:
	aX = 0
	goto q
bF:
	aX = 0
	goto q
aq:
	aW = 1
	c9 = c6 - aW
	if c9 != 0 {
		aU = aU + aW
		aV = aV + aW
		c6 = c9
		goto ap
	}
	goto bF
ar:
	da = j
	goto as
au:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ey&64 != 0 {
		i = s
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ez + 1
	i = s
	goto s
av:
	Fn27978(m, i)
	a = m.M
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	Fn9438(m, w)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(c)+120)))
	if di == 0 {
		goto bG
	}
	if di&2 != 0 {
		goto G
	}
	x = Fn5458(m, c, f+12)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if x != 0 {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
O:
	df = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if df != 0 {
		goto bJ
	}
bK:
	Fn11741(m, c+136, k)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+136))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+140))
	dh = eO
	a2 = eP
bL:
	if k != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = k + a2
	goto k
bJ:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+144))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(k) < uint32(eM-dg) {
		dh = df
		a2 = dg
		goto bL
	}
	goto bK
bM:
	base.MemoryCopy(m, dh+a2, w, k)
	goto bN
bG:
	eU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eV = Fn5518(m, l0, l1, c, 0, eU)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto c
G:
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = Fn5549(m, c)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = e0
	*(*int32)(unsafe.Add(a, uint32(a6))) = 3840
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	*(*uint8)(unsafe.Add(a, uint32(a6)+4)) = uint8(e2)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if e3 != 10 {
		goto bO
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dr
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e6
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	if dr&65280 == 0 {
		goto c
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = e7 + 1
	goto c
bH:
	dj = 9121617
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if dk == 0 {
		goto bP
	}
	a3 = x + 1
	l = dj
	a4 = 6
	t = dk
bQ:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if t != dl {
		y = l
		z = t
		goto h
	}
	if dl == 0 {
		y = l
		z = t
		goto h
	}
	if a4 == 0 {
		y = l
		z = t
		goto h
	}
	a5 = 1
	dm = l + a5
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if dn != 0 {
		a3 = a3 + a5
		l = dm
		a4 = a4 - a5
		t = dn
		goto bQ
	}
	y = dm
	z = 0
h:
	do = y
	dp = z
bR:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	Fn9438(m, x)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if dp-eY == 0 {
		goto G
	}
	goto bI
bP:
	do = dj
	dp = 0
	goto bR
bO:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dq
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e4
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if dq&65280 == 0 {
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e5 + 1
	goto c
}
func Fn5624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 float64, l9 float64, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	a := m.M
	var ak, al, z, bm, d, K, b, bn, L, bo, N, bp, j, am, bq, br int32
	var A, g, B, an, bs, ao, k, o, bt, ap, l, aq, bu, bv, O, C int32
	var p, P, ar, as, at, bw, au, av, aw, ax, ay, Q, az, aA, aB, aC int32
	var bx, aD, R, aE, aF, aG, by, aH, aI, aJ, aK, aL, bz, bA, bB, S int32
	var bC, aM, bD, aN, bE, bF, bG, bH, bI, aO, aP, D, E, aQ, bJ, bK int32
	var aR, aS, bL, T, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, q, cP, aT, cQ, aU, cR, aV, U, cS, r, cT int32
	var aW, cU, aX, cV, aY, V, cW, cX, cY, W, cZ, X, c0, Y, Z, c1 int32
	var aZ, aa, h, ab, ac, a0, c2, i, c3, ad, n, F, ae, a1, c4, af int32
	var a2, a3, s, c5, ag, t, c6, a4, ah, e, c, u, a5, a6, ai, c7 int32
	var a7, G, a8, c8, c9, a9, ba, bb, bc, bd, da, db, dc, dd, H, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int32
	var dv, f, dw, dx, dy, dz, be, bf, dA, I, v, w, aj, bg, dB, bh int32
	var dC, bi, dD, dE, x, bj, dF, bk, dG, bl, J, dH, dI, dJ, dK, y int32
	var dL, dM float64
	_, _, _, _ = bA, c5, c8, db
	ak = l4
	al = l5
	z = 0
	bm = m.G0
	d = bm - 448
	m.G0 = d
	if l0 == z {
		y = z
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K == 0 {
		y = z
		goto b
	}
	b = Fn9466(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	L = Fn9493(m, K, 4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	N = Fn9493(m, K, 16)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = l9
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = l8
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if am == j {
		J = N
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = br
	g = z
	B = N
	an = am
n:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(A+8))))
	switch bs {
	case 0:
		D = g
		E = B
		goto f
	default:
		I = g
		v = B
	case 6:
		goto o
	}
g:
	if I <= 0 {
		J = v
		goto c
	}
	w = v
	aj = L
	bg = 0
p:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(w+9))))
	if dB == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	dC = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = dC - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	if bi != 0 {
		goto h
	}
	dD = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn11795(m, dD)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(aj)))
	bj = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bj&64 != 0 {
		goto d
	}
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	bk = dF - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto d
	}
	if bj&128 != 0 {
		goto q
	}
	Fn9438(m, x)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
d:
	bl = bg + 1
	if bl < I {
		w = w + 16
		aj = aj + 4
		bg = bl
		goto p
	}
	J = v
c:
	Fn9438(m, J)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9438(m, dI)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	y = 0
b:
	m.G0 = d + 448
	return y
a:
	return 0
r:
	if b == 0 {
		I = D
		v = E
		goto g
	}
	if D == 0 {
		J = E
		goto c
	}
	if l3 != 0 {
		goto s
	}
	aR = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	aS = Fn9462(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	T = 0
	Fn11252(m, aS, T, T, T)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, bN, 9037432, 6)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, bP, 9028331, 3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, bR, 9026835, 6)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, bT, 9114433, 8)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, bV, 9037423, 7)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, bX, 9028210, 4)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, bZ, 9081758, 7)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, b1, 9036681, 5)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, b3, 9073945, 4)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, b5, 9028204, 5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, b7, 9043872, 5)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, b9, 9013471, 6)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cb, 9073905, 4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cd, 9114442, 6)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cf, 9029169, 6)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, ch, 9118597, 5)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cj, 9099567, 5)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cl, 9058511, 6)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cn, 9061196, 9)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cp, 9040646, 8)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cr, 9061265, 11)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, ct, 9073898, 6)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cv, 9072462, 6)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cx, 9107955, 4)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cz, 9118583, 5)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cB, 9022519, 6)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cD, 9114367, 6)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cF, 9085626, 5)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cH, 9114381, 9)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cJ, 9106947, 16)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cL, 9085648, 8)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11298(m, cN, 9106926, 6)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if cP != 10 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	if aV&65280 == 0 {
		goto i
	}
	U = aU
v:
	cS = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cS + 1
i:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if cT != 10 {
		goto w
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aX
	if aY&65280 == 0 {
		goto j
	}
	V = aX
x:
	cW = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = cW + 1
j:
	if l11 != 0 {
		goto y
	}
z:
	if l10 == 0 {
		y = b
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = Fn9493(m, 1, 8)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Y = W * 160
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = Fn9493(m, Y, 8)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = Z
	if 0 < W {
		goto A
	}
B:
	Fn27931(m, Z, Y, 8, 4215)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	y = b
	goto b
f:
	aQ = an - 1
	if aQ != 0 {
		A = A + (bq<<1&8 ^ 24)
		g = D
		B = E
		an = aQ
		goto n
	}
	goto r
o:
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	k = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	o = Fn9485(m, k&-8+24)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	ap = 16
	l = ao + ap
	aq = o + ap
	if k != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(L+g<<2))) = o
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(k+aq))) = uint8(bu)
	bv = Fn27955(m, l)
	a = m.M
	O = Fn27943(m, l, 58, bv+1)
	a = m.M
	if O != 0 {
		goto E
	}
	aF = 47
	aG = Fn27947(m, l, aF)
	a = m.M
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if by == aF {
		goto F
	}
	aH = 0
G:
	if aH != 0 {
		goto H
	}
	aI = 6379
I:
	aJ = k
	aK = aI
J:
	aL = g << 4
	bz = *(*int32)(unsafe.Add(a, _consts[35]))
	bA = Fn9569(m, B+aL, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(S+aL)))
	aM = bC - 8
	dL = *(*float64)(unsafe.Add(a, uint32(b)+64))
	dM = *(*float64)(unsafe.Add(a, uint32(b)+72))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	aN = Fn5544(m, l, aJ, aK, dL, dM, bD, 0, l6)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	Fn5436(m, aN, l12, l13)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l7 != 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aM)))
	bH = Fn5545(m, bG)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if 0 <= bH {
		goto k
	}
	aO = g + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	I = aO
	v = S
	goto g
C:
	base.MemoryCopy(m, aq, l, k)
	goto D
E:
	C = O + 1
l:
	p = C + 1
	P = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ar = P & 255
	if ar == 32 {
		C = p
		goto l
	}
	if 4294967290 < uint32(P-14) {
		C = p
		goto l
	}
	as = 1
	switch ar - 43 {
	case 0:
		at = as
		goto m
	default:
	case 2:
		goto K
	}
	au = p - 1
	av = P
	aw = as
L:
	ax = 0
	ay = av - 48
	if uint32(ay) <= 9 {
		goto M
	}
	R = ax
N:
	if aw != 0 {
		goto O
	}
	aE = R
P:
	aJ = O - l
	aK = base.I32_extend16_s(aE)
	goto J
m:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	au = p
	av = bw
	aw = at
	goto L
K:
	at = 0
	goto m
M:
	Q = au + 1
	az = ay
	aA = ax
Q:
	aB = 10
	aC = aA*aB - az
	bx = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	aD = bx - 48
	if uint32(aD) < uint32(aB) {
		Q = Q + 1
		az = aD
		aA = aC
		goto Q
	}
	R = aC
	goto N
O:
	aE = 0 - R
	goto P
F:
	aH = aG
	goto G
H:
	aI = -1
	goto I
k:
	aP = g + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	D = aP
	E = S
	goto f
s:
	bJ = Fn5624(m, l3, l1, l2, 0, ak, al, l6, l7, l8, l9, l10, l11, l12, l13)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aR = bJ
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cQ
	if aT&65280 != 0 {
		U = q
		goto v
	}
	goto i
w:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	cU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cU
	if aW&65280 != 0 {
		V = r
		goto x
	}
	goto j
y:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l11)+4)))
	if cX&64 == 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l11
	goto z
R:
	cY = *(*int32)(unsafe.Add(a, uint32(l11)))
	*(*int32)(unsafe.Add(a, uint32(l11))) = cY + 1
	goto S
A:
	aZ = 0
	aa = aZ
	h = aZ
T:
	ab = -1280
	ac = 0
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(cZ+h<<2)))
	c2 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a0 + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	i = Fn9111(m, d+192, 255, 8431266, d)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ad = d + 24
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(ad))) = 0
	n = d + 24
	F = d + 192
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = (ae + i) & 536870911
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c4 + base.B2i32(uint32(a1) < uint32(ae)) + int32(uint32(i)>>29)
	af = ae & 63
	if af != 0 {
		goto V
	}
	ag = F
	t = i
W:
	if uint32(t) < 64 {
		goto X
	}
	c6 = Fn7725(m, n, ag, t&-64)
	a = m.M
	a4 = c6
	ah = t & 63
Y:
	if ah == 0 {
		goto e
	}
	base.MemoryCopy(m, d+48, a4, ah)
e:
	e = d + 176
	c = d + 24
	u = d + 48
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = 63
	ai = a5 & a6
	c7 = 128
	*(*uint8)(unsafe.Add(a, uint32(u+ai))) = uint8(c7)
	a7 = ai + 1
	G = ai ^ a6
	if 7 < uint32(G) {
		goto Z
	}
	if G != 0 {
		goto aa
	}
ab:
	a8 = 64
	c8 = Fn7725(m, c, u, a8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = a8
	ba = c9
	bb = 0
ac:
	bc = a9 - 8
	if bc != 0 {
		goto ad
	}
ae:
	bd = ba << 3
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bd
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = da
	db = Fn7725(m, c, u, 64)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(dc)
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = 8
	de = int32(uint32(dd) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(de)
	df = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(df)
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(dg)
	dh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(dh)
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dj = int32(uint32(di) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(dj)
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(dk)
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(dl)
	dm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(dm)
	dn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	do = int32(uint32(dn) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(do)
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dt = int32(uint32(ds) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(dt)
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(dv)
	Fn22760(m, c, 152)
	a = m.M
	f = ab + (Z + aa<<3)
	*(*int32)(unsafe.Add(a, uint32(f+1284))) = h
	*(*int32)(unsafe.Add(a, uint32(f+1292))) = h
	*(*int32)(unsafe.Add(a, uint32(f+1300))) = h
	*(*int32)(unsafe.Add(a, uint32(f+1308))) = h
	dw = *(*int32)(unsafe.Add(a, uint32(d)+176))
	*(*int32)(unsafe.Add(a, uint32(f+1280))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+180))
	*(*int32)(unsafe.Add(a, uint32(f+1288))) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+184))
	*(*int32)(unsafe.Add(a, uint32(f+1296))) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+188))
	*(*int32)(unsafe.Add(a, uint32(f+1304))) = dz
	be = ab + 32
	if be != 0 {
		ab = be
		ac = ac + 1
		goto U
	}
	bf = h + 1
	if bf != W {
		aa = aa + 160
		h = bf
		goto T
	}
	goto B
V:
	a2 = d + 48
	a3 = a2 + af
	s = 64 - af
	if uint32(i) < uint32(s) {
		goto af
	}
	if s != 0 {
		goto ag
	}
ah:
	c5 = Fn7725(m, n, a2, 64)
	a = m.M
	ag = F + s
	t = i - s
	goto W
af:
	if i == 0 {
		goto e
	}
	base.MemoryCopy(m, a3, F, i)
	goto e
ag:
	base.MemoryCopy(m, a3, F, s)
	goto ah
X:
	a4 = ag
	ah = t
	goto Y
Z:
	a9 = G
	ba = a5
	bb = a7
	goto ac
aa:
	base.MemoryFill(m, u+a7, int32(0), G)
	goto ab
ad:
	base.MemoryFill(m, u+bb, int32(0), bc)
	goto ae
q:
	Fn27978(m, x)
	a = m.M
	goto d
}
func Fn7755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var bG, dQ, d, bH, bI, aC, j, aD, k, aE, dR, dS, aF, bJ, bK, bL int32
	var U, V, dT, dU, dV, bM, b, bN, bO, aG, l, aH, n, aI, dW, dX int32
	var aJ, bP, bQ, bR, W, X, dY, dZ, d0, bS, bT, aK, o, aL, p, aM int32
	var d1, d2, aN, bU, bV, bW, Y, Z, d3, d4, d5, bX, bY, d6, d7, bZ int32
	var d8, d9, b0, ea, eb, b1, aO, b2, aP, C, D, aQ, ec, ed, b3, b4 int32
	var b5, aa, ab, ee, ef, eg, eh, ei, ac, ad, ej, b6, ek, b7, b8, aR int32
	var el, em, b9, aS, ca, aT, E, F, aU, en, eo, cb, cc, cd, ae, af int32
	var ep, eq, er, ce, es, et, cf, aV, cg, aW, G, H, aX, eu, ev, ch int32
	var ci, cj, ag, ah, ew, ex, ey, ez, ck, eA, aY, eB, aZ, cl, eC, eD int32
	var eE, cm, eF, eG, eH, cn, a0, co, a1, I, J, a2, eI, eJ, cp, cq int32
	var cr, ai, aj, eK, eL, eM, eN, cs, eO, a3, eP, eQ, eR, eS, eT, ct int32
	var a4, cu, a5, K, L, a6, eU, eV, cv, cw, cx, ak, al, eW, eX, eY int32
	var a7, eZ, e0, e1, cy, e2, cz, a8, cA, a9, N, O, ba, e3, e4, cB int32
	var cC, cD, am, an, e5, e6, e7, bb, e8, e9, fa, cE, fb, cF, cG, bc int32
	var q, bd, r, be, fc, fd, bf, cH, cI, cJ, ao, ap, fe, ff, fg, fh int32
	var fi, fj, fk, fl, cK, aq, fm, cL, fn, fo, cM, fp, cN, fq, bg, cO int32
	var cP, cQ, cR, fr, fs, ft, fu, cS, cT, bh, s, bi, t, bj, fv, fw int32
	var bk, cU, cV, cW, ar, as, fx, fy, fz, cX, cY, fA, cZ, c0, c1, fB int32
	var c2, bl, c3, c4, fC, c5, c6, c7, fD, c8, c9, da, fE, db, bm, dc int32
	var fF, u, fG, bn, bo, fH, fI, i, fJ, fK, fL, dd, de, at, df, bp int32
	var fM, P, fN, dg, fO, bq, fP, fQ, Q, f, dh, di, br, v, bs, w int32
	var bt, fR, fS, bu, dj, dk, dl, au, av, fT, fU, fV, fW, fX, dm, dn int32
	var bv, x, bw, y, bx, fY, fZ, by, do, dp, dq, aw, ax, f0, f1, f2 int32
	var f3, f4, f5, f6, bz, dr, ay, bA, f7, R, f8, ds, f9, bB, ga, gb int32
	var S, gc, gd, ge, gf, gg, gh, dt, gi, gj, gk, du, gl, z, dv, dw int32
	var gm, g, e, dx, gn, gp, gq, bC, gr, T, gs, dy, gt, gu, gv, dz int32
	var az, dA, A, gw, h, bD, dB, B, gx, gy, gz, dC, aA, dD, dE, dF int32
	var gA, gB, dG, bE, dH, gC, aB, gD, dI, dJ, dK, dL, dM, bF, gE, gF int32
	var gG, dN, dO, dP, gH, gI, c int32
	_, _, _, _, _, _, _ = eC, e1, fa, gg, gj, gD, gI
	bG = 0
	dQ = m.G0
	d = dQ - 176
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = bG
	bH = 9214065
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bI != 0 {
		goto N
	}
	bL = bH
O:
	U = bL
	V = 0
f:
	dT = Fn27806(m, V)
	a = m.M
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	dV = Fn27806(m, dU)
	a = m.M
	if dT-dV != 0 {
		goto P
	}
	bM = 6
Q:
	b = l1 + bM
	bN = 8626918
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bO != 0 {
		goto R
	}
	bR = bN
S:
	W = bR
	X = 0
g:
	dY = Fn27806(m, X)
	a = m.M
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	d0 = Fn27806(m, dZ)
	a = m.M
	if dY-d0 == 0 {
		goto T
	}
	b1 = 8397539
	aO = 0
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if b2 == aO {
		aa = b1
		ab = aO
		goto h
	}
	aP = b + 1
	C = b1
	D = b2
U:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aQ == 0 {
		goto V
	}
	if D == aQ {
		goto v
	}
	ec = Fn27806(m, D)
	a = m.M
	ed = Fn27806(m, aQ)
	a = m.M
	if ec == ed {
		goto v
	}
	aa = C
	ab = D
h:
	ee = Fn27806(m, ab)
	a = m.M
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	eg = Fn27806(m, ef)
	a = m.M
	if ee-eg == 0 {
		goto W
	}
	b9 = 8436624
	aS = 0
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ca == aS {
		ae = b9
		af = aS
		goto i
	}
	aT = b + 1
	E = b9
	F = ca
X:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aU == 0 {
		goto Y
	}
	if F == aU {
		goto w
	}
	en = Fn27806(m, F)
	a = m.M
	eo = Fn27806(m, aU)
	a = m.M
	if en == eo {
		goto w
	}
	ae = E
	af = F
i:
	ep = Fn27806(m, af)
	a = m.M
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	er = Fn27806(m, eq)
	a = m.M
	if ep-er == 0 {
		goto Z
	}
	cf = 8436948
	aV = 0
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cg == aV {
		ag = cf
		ah = aV
		goto j
	}
	aW = b + 1
	G = cf
	H = cg
aa:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aX == 0 {
		goto ab
	}
	if H == aX {
		goto x
	}
	eu = Fn27806(m, H)
	a = m.M
	ev = Fn27806(m, aX)
	a = m.M
	if eu == ev {
		goto x
	}
	ag = G
	ah = H
j:
	ew = Fn27806(m, ah)
	a = m.M
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ey = Fn27806(m, ex)
	a = m.M
	if ew-ey == 0 {
		goto ac
	}
	cn = 8674390
	a0 = 0
	co = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if co == a0 {
		ai = cn
		aj = a0
		goto k
	}
	a1 = b + 1
	I = cn
	J = co
ad:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if a2 == 0 {
		goto ae
	}
	if J == a2 {
		goto y
	}
	eI = Fn27806(m, J)
	a = m.M
	eJ = Fn27806(m, a2)
	a = m.M
	if eI == eJ {
		goto y
	}
	ai = I
	aj = J
k:
	eK = Fn27806(m, aj)
	a = m.M
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	eM = Fn27806(m, eL)
	a = m.M
	if eK-eM == 0 {
		goto af
	}
	ct = 8437788
	a4 = 0
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cu == a4 {
		ak = ct
		al = a4
		goto l
	}
	a5 = b + 1
	K = ct
	L = cu
ag:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if a6 == 0 {
		goto ah
	}
	if L == a6 {
		goto z
	}
	eU = Fn27806(m, L)
	a = m.M
	eV = Fn27806(m, a6)
	a = m.M
	if eU == eV {
		goto z
	}
	ak = K
	al = L
l:
	eW = Fn27806(m, al)
	a = m.M
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	eY = Fn27806(m, eX)
	a = m.M
	if eW-eY == 0 {
		goto ai
	}
	cz = 8581761
	a8 = 0
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cA == a8 {
		am = cz
		an = a8
		goto m
	}
	a9 = b + 1
	N = cz
	O = cA
aj:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ba == 0 {
		goto ak
	}
	if O == ba {
		goto A
	}
	e3 = Fn27806(m, O)
	a = m.M
	e4 = Fn27806(m, ba)
	a = m.M
	if e3 == e4 {
		goto A
	}
	am = N
	an = O
m:
	e5 = Fn27806(m, an)
	a = m.M
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	e7 = Fn27806(m, e6)
	a = m.M
	if e5-e7 == 0 {
		goto al
	}
	cF = 9212558
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cG != 0 {
		goto am
	}
	cJ = cF
an:
	ao = cJ
	ap = 0
n:
	fe = Fn27806(m, ap)
	a = m.M
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	fg = Fn27806(m, ff)
	a = m.M
	if fe-fg == 0 {
		goto ao
	}
	cS = 9212453
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cT != 0 {
		goto ap
	}
	cW = cS
aq:
	ar = cW
	as = 0
o:
	fx = Fn27806(m, as)
	a = m.M
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	fz = Fn27806(m, fy)
	a = m.M
	if fx-fz == 0 {
		goto ar
	}
	du = 0
	Fn9215(m, l0, l5, l3, 2, 1, 61, 8931312, du)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	c = du
b:
	m.G0 = d + 176
	return c
N:
	aC = l1 + 1
	j = bH
	aD = 5
	k = bI
as:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aE == 0 {
		U = j
		V = k
		goto f
	}
	if aD == 0 {
		U = j
		V = k
		goto f
	}
	if k != aE {
		goto at
	}
au:
	aF = 1
	bJ = j + aF
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bK != 0 {
		aC = aC + aF
		j = bJ
		aD = aD - aF
		k = bK
		goto as
	}
	bL = bJ
	goto O
at:
	dR = Fn27806(m, k)
	a = m.M
	dS = Fn27806(m, aE)
	a = m.M
	if dR != dS {
		U = j
		V = k
		goto f
	}
	goto au
P:
	bM = bG
	goto Q
R:
	aG = b + 1
	l = bN
	aH = 3
	n = bO
av:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aI == 0 {
		W = l
		X = n
		goto g
	}
	if aH == 0 {
		W = l
		X = n
		goto g
	}
	if n != aI {
		goto aw
	}
ax:
	aJ = 1
	bP = l + aJ
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bQ != 0 {
		aG = aG + aJ
		l = bP
		aH = aH - aJ
		n = bQ
		goto av
	}
	bR = bP
	goto S
aw:
	dW = Fn27806(m, n)
	a = m.M
	dX = Fn27806(m, aI)
	a = m.M
	if dW != dX {
		W = l
		X = n
		goto g
	}
	goto ax
T:
	bS = 9156703
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if bT != 0 {
		goto ay
	}
	bW = bS
az:
	Y = bW
	Z = 0
p:
	d3 = Fn27806(m, Z)
	a = m.M
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	d5 = Fn27806(m, d4)
	a = m.M
	if d3-d5 != 0 {
		bZ = 2097152
		goto B
	}
	bX = 0
	bY = Fn27940(m, b+15, bX, 10)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if 0 <= bY {
		bZ = bY
		goto B
	}
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	c = bX
	goto b
B:
	d8 = Fn27946(m, l2, 97)
	a = m.M
	if d8 != 0 {
		goto aA
	}
	d9 = Fn27960(m, l2, 9225974)
	a = m.M
	b0 = base.B2i32(d9 == 0)
aB:
	ea = Fn9180(m, b0, bZ)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	c = ea
	goto b
ay:
	aK = b + 5
	o = bS
	aL = 10
	p = bT
aC:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aM == 0 {
		Y = o
		Z = p
		goto p
	}
	if aL == 0 {
		Y = o
		Z = p
		goto p
	}
	if p != aM {
		goto aD
	}
aE:
	aN = 1
	bU = o + aN
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if bV != 0 {
		aK = aK + aN
		o = bU
		aL = aL - aN
		p = bV
		goto aC
	}
	bW = bU
	goto az
aD:
	d1 = Fn27806(m, p)
	a = m.M
	d2 = Fn27806(m, aM)
	a = m.M
	if d1 != d2 {
		Y = o
		Z = p
		goto p
	}
	goto aE
a:
	return 0
aA:
	b0 = 4
	goto aB
aF:
	aa = b4
	ab = aO
	goto h
V:
	aa = C
	ab = D
	goto h
v:
	b3 = 1
	b4 = C + b3
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if b5 != 0 {
		aP = aP + b3
		C = b4
		D = b5
		goto U
	}
	goto aF
W:
	eh = Fn27946(m, l2, 97)
	a = m.M
	if eh != 0 {
		goto aG
	}
	ei = Fn27960(m, l2, 9225974)
	a = m.M
	ac = base.B2i32(ei == 0)
aH:
	ad = Fn9458(m)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b6
	ek = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ek
	if ac == 4 {
		goto aI
	}
	b7 = 8993324
aJ:
	if ac == 1 {
		goto aK
	}
	b8 = b7
aL:
	aR = Fn9228(m, 23125868, ad, b6, b8)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	*(*int32)(unsafe.Add(a, uint32(aR)+84)) = em | 2
	c = aR
	goto b
aG:
	ac = 4
	goto aH
aI:
	b7 = 8993332
	goto aJ
aK:
	b8 = 8990680
	goto aL
aM:
	ae = cc
	af = aS
	goto i
Y:
	ae = E
	af = F
	goto i
w:
	cb = 1
	cc = E + cb
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if cd != 0 {
		aT = aT + cb
		E = cc
		F = cd
		goto X
	}
	goto aM
Z:
	ce = 0
	es = Fn9228(m, 23079836, ce, ce, 8989422)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	c = es
	goto b
aN:
	ag = ci
	ah = aV
	goto j
ab:
	ag = G
	ah = H
	goto j
x:
	ch = 1
	ci = G + ch
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if cj != 0 {
		aW = aW + ch
		G = ci
		H = cj
		goto aa
	}
	goto aN
ac:
	if l3&128 == 0 {
		goto C
	}
	ez = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ez&1 != 0 {
		goto C
	}
	ck = 0
	Fn9215(m, l0, l5, l3, 2, 1, 15, 8659306, ck)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	c = ck
	goto b
C:
	aY = Fn9493(m, 1, 8)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		goto aO
	}
	eE = *(*int32)(unsafe.Add(a, _consts[39]))
	cm = Fn9179(m, eE)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = cm
	*(*int32)(unsafe.Add(a, uint32(aY))) = cm
aP:
	eG = Fn9228(m, 23079872, aY, 0, 8990680)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	c = eG
	goto b
aO:
	cl = 0
	eC = Fn9248(m, aZ, cl, cl)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto aP
c:
	c = 0
	goto b
e:
	dx = d + 24
	base.MemoryFill(m, dx, int32(0), int32(144))
	gn = Fn12035(m, g, dx)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if gn != 0 {
		goto q
	}
	gq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if gq&61440 != 49152 {
		goto q
	}
	bC = Fn8973(m, g)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if bC == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = 23126664
	c = bC
	goto b
d:
	dv = 0
	dw = Fn12034(m, z)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	if dw == -1 {
		c = dv
		goto b
	}
	g = dw
	e = dv
	goto e
aQ:
	ai = cq
	aj = a0
	goto k
ae:
	ai = I
	aj = J
	goto k
y:
	cp = 1
	cq = I + cp
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cr != 0 {
		a1 = a1 + cp
		I = cq
		J = cr
		goto ad
	}
	goto aQ
af:
	if l3&128 == 0 {
		goto D
	}
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if eN&1 != 0 {
		goto D
	}
	cs = 0
	Fn9215(m, l0, l5, l3, 2, 1, 15, 8659306, cs)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	c = cs
	goto b
D:
	a3 = 0
	eP = *(*int32)(unsafe.Add(a, _consts[40]))
	eQ = Fn27948(m, eP, 8728803)
	a = m.M
	if eQ != 0 {
		z = a3
		goto d
	}
	eR = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if eR != 0 {
		z = a3
		goto d
	}
	eS = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(eS)
	eT = *(*int32)(unsafe.Add(a, _consts[42]))
	g = a3
	e = eT
	goto e
aR:
	ak = cw
	al = a4
	goto l
ah:
	ak = K
	al = L
	goto l
z:
	cv = 1
	cw = K + cv
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if cx != 0 {
		a5 = a5 + cv
		K = cw
		L = cx
		goto ag
	}
	goto aR
ai:
	a7 = 1
	eZ = *(*int32)(unsafe.Add(a, _consts[40]))
	e0 = Fn27948(m, eZ, 8728803)
	a = m.M
	if e0 != 0 {
		z = a7
		goto d
	}
	e1 = 25562064
	cy = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = cy + 1
	if cy != 0 {
		z = a7
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 1
	e2 = *(*int32)(unsafe.Add(a, _consts[44]))
	g = a7
	e = e2
	goto e
aS:
	am = cC
	an = a8
	goto m
ak:
	am = N
	an = O
	goto m
A:
	cB = 1
	cC = N + cB
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cD != 0 {
		a9 = a9 + cB
		N = cC
		O = cD
		goto aj
	}
	goto aS
al:
	bb = 2
	e8 = *(*int32)(unsafe.Add(a, _consts[40]))
	e9 = Fn27948(m, e8, 8728803)
	a = m.M
	if e9 != 0 {
		z = bb
		goto d
	}
	fa = 25562068
	cE = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = cE + 1
	if cE != 0 {
		z = bb
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = 1
	fb = *(*int32)(unsafe.Add(a, _consts[46]))
	g = bb
	e = fb
	goto e
am:
	bc = b + 1
	q = cF
	bd = 2
	r = cG
aT:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if be == 0 {
		ao = q
		ap = r
		goto n
	}
	if bd == 0 {
		ao = q
		ap = r
		goto n
	}
	if r != be {
		goto aU
	}
aV:
	bf = 1
	cH = q + bf
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if cI != 0 {
		bc = bc + bf
		q = cH
		bd = bd - bf
		r = cI
		goto aT
	}
	cJ = cH
	goto an
aU:
	fc = Fn27806(m, r)
	a = m.M
	fd = Fn27806(m, be)
	a = m.M
	if fc != fd {
		ao = q
		ap = r
		goto n
	}
	goto aV
ao:
	fh = *(*int32)(unsafe.Add(a, _consts[40]))
	fi = Fn27948(m, fh, 8728803)
	a = m.M
	if fi != 0 {
		goto aW
	}
	if l3&128 == 0 {
		goto E
	}
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if fk&1 != 0 {
		goto E
	}
	Fn9215(m, l0, l5, l3, 2, 1, 15, 8659306, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto c
aW:
	Fn9215(m, l0, l5, l3, 2, 1, 15, 9065589, 0)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto c
E:
	cK = b + 3
	aq = Fn27940(m, cK, d+24, 10)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if cK != cL {
		goto aX
	}
aY:
	Fn9217(m, l0, l5, l3, 61, 9139693, 0)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto c
aZ:
	cM = 0
	if base.B2i32(aq < 1024)&base.B2i32(cM <= aq) == cM {
		goto a0
	}
	cN = Fn12034(m, aq)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if cN == -1 {
		goto a1
	}
	g = cN
	e = 0
	goto e
aX:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if fn == 0 {
		goto aZ
	}
	goto aY
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1024
	Fn9217(m, l0, l5, l3, 64, 8956367, d+16)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto c
a1:
	bg = *(*int32)(unsafe.Add(a, _consts[47]))
	cO = *(*int32)(unsafe.Add(a, _consts[48]))
	if cO == 0 {
		goto a2
	}
	cQ = cO
a3:
	if uint32(bg) <= 76 {
		goto a4
	}
	cR = 0
a5:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[49]))))
	fs = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	ft = Fn27816(m, fr+24457136, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	Fn9217(m, l0, l5, l3, 23, 8577312, d)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto c
a2:
	cP = 25709480
	*(*int32)(unsafe.Add(a, _consts[48])) = cP
	cQ = cP
	goto a3
a4:
	cR = bg
	goto a5
ap:
	bh = b + 1
	s = cS
	bi = 6
	t = cT
a6:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bj == 0 {
		ar = s
		as = t
		goto o
	}
	if bi == 0 {
		ar = s
		as = t
		goto o
	}
	if t != bj {
		goto a7
	}
a8:
	bk = 1
	cU = s + bk
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if cV != 0 {
		bh = bh + bk
		s = cU
		bi = bi - bk
		t = cV
		goto a6
	}
	cW = cU
	goto aq
a7:
	fv = Fn27806(m, t)
	a = m.M
	fw = Fn27806(m, bj)
	a = m.M
	if fv != fw {
		ar = s
		as = t
		goto o
	}
	goto a8
ar:
	cX = 114
	cY = Fn27947(m, l2, cX)
	a = m.M
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if fA == cX {
		goto a9
	}
	cZ = 0
ba:
	if cZ != 0 {
		goto F
	}
	c0 = 43
	c1 = Fn27947(m, l2, c0)
	a = m.M
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if fB == c0 {
		goto bb
	}
	c2 = 0
bc:
	if c2 != 0 {
		goto F
	}
	bl = 0
bd:
	c3 = 119
	c4 = Fn27947(m, l2, c3)
	a = m.M
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	if fC == c3 {
		goto be
	}
	c5 = 0
bf:
	if c5 != 0 {
		goto G
	}
	c6 = 43
	c7 = Fn27947(m, l2, c6)
	a = m.M
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if fD == c6 {
		goto bg
	}
	c8 = 0
bh:
	if c8 != 0 {
		goto G
	}
	c9 = 97
	da = Fn27947(m, l2, c9)
	a = m.M
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if fE == c9 {
		goto bi
	}
	db = 0
bj:
	if db == 0 {
		bm = bl
		goto bk
	}
G:
	bm = bl | 2
bk:
	dc = b + 6
	fF = Fn27955(m, dc)
	a = m.M
	u = Fn9495(m, dc, fF)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	bn = Fn27963(m, u, 9155220)
	a = m.M
	if bn == 0 {
		goto bl
	}
	i = Fn9264(m, bn+10, l2, l3, l4, l5)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if i == 0 {
		goto bm
	}
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(fL)
	dd = u + 1
	de = 9215187
	at = d + 172
	if dd != 0 {
		bp = dd
		goto H
	}
	df = *(*int32)(unsafe.Add(a, uint32(at)))
	if df != 0 {
		bp = df
		goto H
	}
	Q = 0
r:
	if Q != 0 {
		goto bn
	}
bo:
	Fn9438(m, u)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, _consts[5]))
	if gd != 0 {
		goto I
	}
	c = i
	goto b
F:
	bl = 1
	goto bd
a9:
	cZ = cY
	goto ba
bb:
	c2 = c1
	goto bc
be:
	c5 = c4
	goto bf
bg:
	c8 = c7
	goto bh
bi:
	db = da
	goto bj
bl:
	bo = 0
	Fn11869(m, bo, 8931060, bo)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	Fn9438(m, u)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	c = bo
	goto b
bm:
	Fn9438(m, u)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto c
bp:
	dt = 0
	Fn9217(m, l0, l5, l3, 20, 8516209, dt)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = Fn9230(m, i, 3)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	c = dt
	goto b
I:
	gg = Fn9230(m, i, 3)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto c
bq:
	Fn9438(m, u)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, _consts[5]))
	if gf == 0 {
		goto bp
	}
	goto I
H:
	fM = Fn27962(m, bp, de)
	a = m.M
	P = fM + bp
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if fN == 0 {
		goto br
	}
	fO = Fn27950(m, P, de)
	a = m.M
	bq = fO + P
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if fP != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	Q = P
	goto r
br:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(at))) = dg
	Q = dg
	goto r
bs:
	fQ = 0
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(fQ)
	*(*int32)(unsafe.Add(a, uint32(at))) = bq + 1
	Q = P
	goto r
bn:
	f = Q
bt:
	dh = 9155288
	di = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if di != 0 {
		goto bu
	}
	dl = dh
bv:
	au = dl
	av = 0
s:
	fT = Fn27806(m, av)
	a = m.M
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	fV = Fn27806(m, fU)
	a = m.M
	if fT-fV == 0 {
		goto bw
	}
	dm = 9155155
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dn != 0 {
		goto bx
	}
	dq = dm
by:
	aw = dq
	ax = 0
t:
	f0 = Fn27806(m, ax)
	a = m.M
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	f2 = Fn27806(m, f1)
	a = m.M
	if f0-f2 == 0 {
		goto bz
	}
	f5 = Fn7756(m, i, f, bm&1, bm&2, l5)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	bz = f5
J:
	if bz == -1 {
		goto bq
	}
	dr = 9215187
	ay = d + 172
	bA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bA != 0 {
		goto bA
	}
	S = 0
u:
	if S != 0 {
		f = S
		goto bt
	}
	goto bo
bu:
	br = f + 1
	v = dh
	bs = 4
	w = di
bB:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bt == 0 {
		au = v
		av = w
		goto s
	}
	if bs == 0 {
		au = v
		av = w
		goto s
	}
	if w != bt {
		goto bC
	}
bD:
	bu = 1
	dj = v + bu
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if dk != 0 {
		br = br + bu
		v = dj
		bs = bs - bu
		w = dk
		goto bB
	}
	dl = dj
	goto bv
bC:
	fR = Fn27806(m, w)
	a = m.M
	fS = Fn27806(m, bt)
	a = m.M
	if fR != fS {
		au = v
		av = w
		goto s
	}
	goto bD
bw:
	fW = Fn7756(m, i, f+5, 1, 0, l5)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	bz = fW
	goto J
bx:
	bv = f + 1
	x = dm
	bw = 5
	y = dn
bE:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bx == 0 {
		aw = x
		ax = y
		goto t
	}
	if bw == 0 {
		aw = x
		ax = y
		goto t
	}
	if y != bx {
		goto bF
	}
bG:
	by = 1
	do = x + by
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if dp != 0 {
		bv = bv + by
		x = do
		bw = bw - by
		y = dp
		goto bE
	}
	dq = do
	goto by
bF:
	fY = Fn27806(m, y)
	a = m.M
	fZ = Fn27806(m, bx)
	a = m.M
	if fY != fZ {
		aw = x
		ax = y
		goto t
	}
	goto bG
bz:
	f3 = Fn7756(m, i, f+6, 0, 1, l5)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	bz = f3
	goto J
bA:
	f7 = Fn27962(m, bA, dr)
	a = m.M
	R = f7 + bA
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if f8 == 0 {
		goto bH
	}
	f9 = Fn27950(m, R, dr)
	a = m.M
	bB = f9 + R
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if ga != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	S = R
	goto u
bH:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = ds
	S = ds
	goto u
bI:
	gb = 0
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(gb)
	*(*int32)(unsafe.Add(a, uint32(ay))) = bB + 1
	S = R
	goto u
q:
	if e != 0 {
		goto bJ
	}
	dO = 0
	dP = Fn9184(m, g, l2, dO, dO)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if dP != 0 {
		c = dP
		goto b
	}
	gI = Fn12021(m, g)
	a = m.M
	goto c
bJ:
	T = Fn9470(m)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	dy = 0
	base.MemoryFill(m, T+16, dy, int32(152))
	*(*int32)(unsafe.Add(a, uint32(T))) = e
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 34359738400
	gt = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if gt < dy {
		goto bK
	}
	gv = Fn27882(m, e)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if gv == 0 {
		az = dz
		goto K
	}
	Fn27883(m, e)
	a = m.M
	az = dz
K:
	if az < 0 {
		goto bL
	}
	dA = az
bM:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dA
	A = Fn9228(m, 25491440, T, 0, l2)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if A != 0 {
		goto bN
	}
bO:
	c = A
	goto b
bK:
	gu = *(*int32)(unsafe.Add(a, uint32(e)+56))
	az = gu
	goto K
bL:
	*(*int32)(unsafe.Add(a, _consts[47])) = 8
	dA = -1
	goto bM
bN:
	h = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dB < 0 {
		bF = bD
		goto L
	}
	if bD&4 == 0 {
		goto bP
	}
	dH = bD
bQ:
	gC = *(*int32)(unsafe.Add(a, uint32(h)+48))
	aB = gC & 61440
	gD = base.B2i32(aB == 4096)
	if aB == 4096 {
		goto bR
	}
	dI = 0
bS:
	dJ = 0
	if aB != 8192 {
		goto bT
	}
	dK = dJ
bU:
	if aB == 4096 {
		goto bV
	}
	dL = dK
bW:
	dM = dH&-35 | dI | dL
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dM
	bF = dM
L:
	if bF&32 == 0 {
		goto bX
	}
	gF = Fn27909(m, e)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	dN = gF
bY:
	*(*int32)(unsafe.Add(a, uint32(A)+104)) = dN
	goto bO
bP:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B != 0 {
		goto bZ
	}
	dE = dB
b0:
	dF = Fn12035(m, dE, h+24)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dF != 0 {
		goto b1
	}
	dG = 4
b2:
	bE = gB&-5 | dG
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bE
	if dF != 0 {
		bF = bE
		goto L
	}
	dH = bE
	goto bQ
bZ:
	gx = *(*int32)(unsafe.Add(a, uint32(B)+68))
	if gx < 0 {
		goto b3
	}
	gz = Fn27882(m, B)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(B)+56))
	if gz == 0 {
		aA = dC
		goto M
	}
	Fn27883(m, B)
	a = m.M
	aA = dC
M:
	if aA < 0 {
		goto b4
	}
	dD = aA
b5:
	dE = dD
	goto b0
b3:
	gy = *(*int32)(unsafe.Add(a, uint32(B)+56))
	aA = gy
	goto M
b4:
	*(*int32)(unsafe.Add(a, _consts[47])) = 8
	dD = -1
	goto b5
b1:
	dG = 0
	goto b2
bR:
	dI = 2
	goto bS
bT:
	dK = 32
	goto bU
bV:
	dL = dJ
	goto bW
bX:
	gE = *(*int32)(unsafe.Add(a, uint32(A)+84))
	*(*int32)(unsafe.Add(a, uint32(A)+84)) = gE | 1
	dN = -1
	goto bY
}
func Fn8298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, au, A, B, av, aw, ax, e, ay, az, C, D, aA, aB, aC, f int32
	var aD, E, F, aE, aF, aG, g, aH, aI, G, H, aJ, aK, aL, h, aM int32
	var I, J, aN, aO, aP, i, aQ, aR, K, L, aS, aT, aU, j, aV, N int32
	var O, aW, aX, aY, k, aZ, a0, P, Q, a1, a2, a3, l, a4, R, S int32
	var a5, a6, a7, n, a8, a9, T, U, ba, bb, bc, o, bd, V, W, be int32
	var bf, bg, p, bh, bi, X, Y, bj, bk, bl, q, bm, Z, aa, bn, bo int32
	var bp, r, bq, br, ab, ac, bs, bt, bu, s, bv, ad, ae, bw, bx, by int32
	var t, bz, bA, af, ag, bB, bC, bD, u, bE, ah, ai, bF, bG, bH, v int32
	var bI, bJ, aj, ak, bK, bL, bM, w, bN, al, am, bO, bP, bQ, x, bR int32
	var bS, an, ao, bT, bU, bV, y, bW, ap, aq, bX, bY, bZ, z, b0, b1 int32
	var ar, b2, b3, b4, c, b5, b6, b7, b8, b9, as, ca, cb, cc, d, cd int32
	var ce, cf, cg, at, ch, ci, cj int32
	b = 25637248
	au = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[51])) = au
	A = *(*int32)(unsafe.Add(a, uint32(l0-272)))
	if A != 0 {
		goto l
	}
m:
	az = *(*int32)(unsafe.Add(a, uint32(l0-268)))
	if az == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0-256)))
	if C != 0 {
		goto n
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0-252)))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	aE = *(*int32)(unsafe.Add(a, _consts[52]))
	if F == aE {
		goto p
	}
	g = F
q:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	aH = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aH + 16
b:
	aI = *(*int32)(unsafe.Add(a, uint32(l0-248)))
	if aI == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0-236)))
	if G != 0 {
		goto r
	}
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0-232)))
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[51]))
	aN = *(*int32)(unsafe.Add(a, _consts[52]))
	if J == aN {
		goto t
	}
	i = J
u:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	aQ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aQ + 16
c:
	aR = *(*int32)(unsafe.Add(a, uint32(l0-228)))
	if aR == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0-216)))
	if K != 0 {
		goto v
	}
w:
	N = *(*int32)(unsafe.Add(a, uint32(l0-212)))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[51]))
	aW = *(*int32)(unsafe.Add(a, _consts[52]))
	if O == aW {
		goto x
	}
	k = O
y:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	aZ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aZ + 16
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0-208)))
	if a0 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0-196)))
	if P != 0 {
		goto z
	}
A:
	R = *(*int32)(unsafe.Add(a, uint32(l0-192)))
	if R == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[51]))
	a5 = *(*int32)(unsafe.Add(a, _consts[52]))
	if S == a5 {
		goto B
	}
	n = S
C:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	a8 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = a8 + 16
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0-188)))
	if a9 == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0-176)))
	if T != 0 {
		goto D
	}
E:
	V = *(*int32)(unsafe.Add(a, uint32(l0-172)))
	if V == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, _consts[51]))
	be = *(*int32)(unsafe.Add(a, _consts[52]))
	if W == be {
		goto F
	}
	p = W
G:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	bh = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bh + 16
f:
	bi = *(*int32)(unsafe.Add(a, uint32(l0-168)))
	if bi == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0-156)))
	if X != 0 {
		goto H
	}
I:
	Z = *(*int32)(unsafe.Add(a, uint32(l0-152)))
	if Z == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[51]))
	bn = *(*int32)(unsafe.Add(a, _consts[52]))
	if aa == bn {
		goto J
	}
	r = aa
K:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	bq = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bq + 16
g:
	br = *(*int32)(unsafe.Add(a, uint32(l0-148)))
	if br == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0-136)))
	if ab != 0 {
		goto L
	}
M:
	ad = *(*int32)(unsafe.Add(a, uint32(l0-132)))
	if ad == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[51]))
	bw = *(*int32)(unsafe.Add(a, _consts[52]))
	if ae == bw {
		goto N
	}
	t = ae
O:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	bz = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bz + 16
h:
	bA = *(*int32)(unsafe.Add(a, uint32(l0-128)))
	if bA == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0-116)))
	if af != 0 {
		goto P
	}
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(l0-112)))
	if ah == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, _consts[51]))
	bF = *(*int32)(unsafe.Add(a, _consts[52]))
	if ai == bF {
		goto R
	}
	v = ai
S:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	bI = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bI + 16
i:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0-108)))
	if bJ == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0-96)))
	if aj != 0 {
		goto T
	}
U:
	al = *(*int32)(unsafe.Add(a, uint32(l0-92)))
	if al == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, _consts[51]))
	bO = *(*int32)(unsafe.Add(a, _consts[52]))
	if am == bO {
		goto V
	}
	x = am
W:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(x))) = al
	bR = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bR + 16
j:
	bS = *(*int32)(unsafe.Add(a, uint32(l0-88)))
	if bS == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0-76)))
	if an != 0 {
		goto X
	}
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l0-72)))
	if ap == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, _consts[51]))
	bX = *(*int32)(unsafe.Add(a, _consts[52]))
	if aq == bX {
		goto Z
	}
	z = aq
aa:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	b0 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = b0 + 16
k:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0-55))))
	if b1 != 0 {
		goto ab
	}
ac:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0-39))))
	if b9 != 0 {
		goto ad
	}
ae:
	at = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	ch = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (ch - at) >> 4
	ci = Fn11536(m, l0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	return ci
l:
	B = *(*int32)(unsafe.Add(a, _consts[51]))
	av = *(*int32)(unsafe.Add(a, _consts[52]))
	if B == av {
		goto af
	}
	e = B
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	ay = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = ay + 16
	goto m
af:
	Fn11217(m, b)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		ax = *(*int32)(unsafe.Add(a, _consts[51]))
		e = ax
		goto ag
	}
a:
	return 0
n:
	D = *(*int32)(unsafe.Add(a, _consts[51]))
	aA = *(*int32)(unsafe.Add(a, _consts[52]))
	if D == aA {
		goto ah
	}
	f = D
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	aD = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aD + 16
	goto o
ah:
	Fn11217(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[51]))
	f = aC
	goto ai
p:
	Fn11217(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[51]))
	g = aG
	goto q
r:
	H = *(*int32)(unsafe.Add(a, _consts[51]))
	aJ = *(*int32)(unsafe.Add(a, _consts[52]))
	if H == aJ {
		goto aj
	}
	h = H
ak:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	aM = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aM + 16
	goto s
aj:
	Fn11217(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[51]))
	h = aL
	goto ak
t:
	Fn11217(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[51]))
	i = aP
	goto u
v:
	L = *(*int32)(unsafe.Add(a, _consts[51]))
	aS = *(*int32)(unsafe.Add(a, _consts[52]))
	if L == aS {
		goto al
	}
	j = L
am:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aV = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aV + 16
	goto w
al:
	Fn11217(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[51]))
	j = aU
	goto am
x:
	Fn11217(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[51]))
	k = aY
	goto y
z:
	Q = *(*int32)(unsafe.Add(a, _consts[51]))
	a1 = *(*int32)(unsafe.Add(a, _consts[52]))
	if Q == a1 {
		goto an
	}
	l = Q
ao:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	a4 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = a4 + 16
	goto A
an:
	Fn11217(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[51]))
	l = a3
	goto ao
B:
	Fn11217(m, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[51]))
	n = a7
	goto C
D:
	U = *(*int32)(unsafe.Add(a, _consts[51]))
	ba = *(*int32)(unsafe.Add(a, _consts[52]))
	if U == ba {
		goto ap
	}
	o = U
aq:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	bd = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bd + 16
	goto E
ap:
	Fn11217(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[51]))
	o = bc
	goto aq
F:
	Fn11217(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[51]))
	p = bg
	goto G
H:
	Y = *(*int32)(unsafe.Add(a, _consts[51]))
	bj = *(*int32)(unsafe.Add(a, _consts[52]))
	if Y == bj {
		goto ar
	}
	q = Y
as:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	bm = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bm + 16
	goto I
ar:
	Fn11217(m, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[51]))
	q = bl
	goto as
J:
	Fn11217(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[51]))
	r = bp
	goto K
L:
	ac = *(*int32)(unsafe.Add(a, _consts[51]))
	bs = *(*int32)(unsafe.Add(a, _consts[52]))
	if ac == bs {
		goto at
	}
	s = ac
au:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	bv = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bv + 16
	goto M
at:
	Fn11217(m, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[51]))
	s = bu
	goto au
N:
	Fn11217(m, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[51]))
	t = by
	goto O
P:
	ag = *(*int32)(unsafe.Add(a, _consts[51]))
	bB = *(*int32)(unsafe.Add(a, _consts[52]))
	if ag == bB {
		goto av
	}
	u = ag
aw:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	bE = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bE + 16
	goto Q
av:
	Fn11217(m, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[51]))
	u = bD
	goto aw
R:
	Fn11217(m, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, _consts[51]))
	v = bH
	goto S
T:
	ak = *(*int32)(unsafe.Add(a, _consts[51]))
	bK = *(*int32)(unsafe.Add(a, _consts[52]))
	if ak == bK {
		goto ax
	}
	w = ak
ay:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	bN = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bN + 16
	goto U
ax:
	Fn11217(m, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[51]))
	w = bM
	goto ay
V:
	Fn11217(m, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[51]))
	x = bQ
	goto W
X:
	ao = *(*int32)(unsafe.Add(a, _consts[51]))
	bT = *(*int32)(unsafe.Add(a, _consts[52]))
	if ao == bT {
		goto az
	}
	y = ao
aA:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(y))) = an
	bW = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bW + 16
	goto Y
az:
	Fn11217(m, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, _consts[51]))
	y = bV
	goto aA
Z:
	Fn11217(m, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[51]))
	z = bZ
	goto aa
ab:
	ar = *(*int32)(unsafe.Add(a, _consts[51]))
	b2 = *(*int32)(unsafe.Add(a, _consts[52]))
	if ar == b2 {
		goto aB
	}
	c = ar
aC:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0-60)))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0+-64)))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(c))) = b6
	b8 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = b8 + 16
	goto ac
aB:
	Fn11217(m, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[51]))
	c = b4
	goto aC
ad:
	as = *(*int32)(unsafe.Add(a, _consts[51]))
	ca = *(*int32)(unsafe.Add(a, _consts[52]))
	if as == ca {
		goto aD
	}
	d = as
aE:
	cd = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	cf = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	cg = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = cg + 16
	goto ae
aD:
	Fn11217(m, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[51]))
	d = cc
	goto aE
}
func Fn12723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, a3, cc, as, a4, f, d, c, e, q, O, g, h, j, k, b int32
	var n, at, cd, a5, ce, cf, ag, cg, ch, au, ci, cj, ck, cl, cm, av int32
	var cn, co, aw, a6, ax, a7, cp, cq, a8, a9, cr, ay, cs, ct, cu, cv int32
	var cw, az, cx, K, H, i, l, ba, bb, bc, cy, bd, cz, be, ah, bf int32
	var ai, aA, aB, bg, bh, cA, aj, L, aC, aD, ak, aE, aF, C, S, bi int32
	var T, bj, cB, cC, aG, aH, bk, cD, bl, U, aI, aJ, bm, cE, bn, V int32
	var aK, aL, bo, cF, bp, W, bq, br, bs, cG, bt, al, cH, X, bu, cI int32
	var bv, Y, cJ, bw, aM, cK, cL, aN, cM, cN, aO, bx, by, bz, cO, am int32
	var bA, B, o, p, an, cP, bB, bC, bD, bE, I, J, D, E, bF, F int32
	var N, bG, bH, ao, P, G, Z, bI, aP, bJ, aQ, aR, bK, cQ, bL, aa int32
	var bM, cR, cS, aS, aT, bN, cT, bO, ab, aU, aV, bP, cU, bQ, ac, bR int32
	var aW, bS, ap, cV, ad, bT, cW, bU, ae, cX, bV, aX, cY, cZ, aY, c0 int32
	var c1, aZ, bW, bX, bY, bZ, c2, b0, a0, Q, R, aq, c3, c4, r, s int32
	var t, u, v, w, x, y, z, A, b1, b2, b3, b4, a1, b5, b6, b7 int32
	var b8, b9, ca, af, cb, ar int32
	a2 = 0
	a3 = -1
	if l0 == a2 {
		ar = a3
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if cc < 0 {
		ar = a3
		goto g
	}
	as = 0
	a4 = base.B2i32(l2 == as)
	f = l0
	d = l1
	c = l2
	e = l3
	q = as
	O = a2
	g = a4
	h = base.B2i32(l3 == 2)
	j = a4 & (base.B2i32(l1 == as) & base.B2i32(l3 == 1))
	k = base.B2i32(4294967293 < uint32(l3-3))
s:
	b = f
B:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j != 0 {
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if cq != 0 {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a8&1 == 0 {
		goto E
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	if a9 != 0 {
		b = a9
		goto B
	}
	return q
g:
	return ar
F:
	ar = af
	goto g
h:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if cb != 0 {
		f = cb
		q = af
		goto s
	}
	goto F
t:
	af = q
	goto h
u:
	ca = *(*int32)(unsafe.Add(a, uint32(b4)))
	if ca != 0 {
		f = ca
		d = b1
		c = b2
		e = b3
		q = a1
		O = b5
		g = b6
		h = b7
		j = b8
		k = b9
		goto s
	}
	ar = a1
	goto g
D:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ct != -1 {
		goto G
	}
	if k != 0 {
		goto v
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if cv&64 != 0 {
		goto v
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cw + 1
	r = d
	s = c
	t = e
	u = b
	v = q
	w = O
	x = g
	y = h
	z = j
	A = k
a:
	b1 = r
	b2 = s
	b3 = t
	b4 = u
	a1 = v
	b5 = w
	b6 = x
	b7 = y
	b8 = z
	b9 = A
	goto u
E:
	if h != 0 {
		ay = q
		goto w
	}
	if a8&6 != 0 {
		goto H
	}
I:
	ay = 1
w:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cs + 1
	b1 = d
	b2 = c
	b3 = e
	b4 = b
	a1 = ay
	b5 = O
	b6 = g
	b7 = h
	b8 = j
	b9 = k
	goto u
C:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = -1
	at = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if cd&128 == at {
		goto t
	}
	a5 = 1
	ce = *(*int32)(unsafe.Add(a, uint32(n)+4))
	switch ce {
	case 0:
		af = a5
		goto h
	case 1:
		goto J
	default:
	}
	cf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	au = cf
x:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ci&4 == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 < cj {
		goto K
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cm = *(*int32)(unsafe.Add(a, _consts[53]))
	av = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, cl, 32)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto o
	}
	if av == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = av
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = av
	a6 = co << 3
M:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(aw+a6))) = ax
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(aw+a7<<3+4))) = ax
	cp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ax < cp {
		af = q
		goto h
	}
	return -1
J:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if cg != 100 {
		au = ag
		goto x
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if ch&1 != 0 {
		af = a5
		goto h
	}
	au = ag
	goto x
K:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aw = ck
	a6 = 0
	goto M
o:
	return 0
L:
	return -1
H:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cr != 0 {
		ay = q
		goto w
	}
	goto I
G:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu + 1
	r = d
	s = c
	t = e
	u = b
	v = q
	w = O
	x = g
	y = h
	z = j
	A = k
	goto a
v:
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < az {
		goto N
	}
	F = q
	N = O
O:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bH = bG + 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH
	ao = *(*int32)(unsafe.Add(a, uint32(n)+12))
	P = *(*int32)(unsafe.Add(a, uint32(ao)))
	if P&4 != 0 {
		r = d
		s = c
		t = e
		u = b
		v = F
		w = N
		x = g
		y = h
		z = j
		A = k
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aP&7 == 0 {
		goto p
	}
	if bG == 0 {
		goto P
	}
	if P&1 != 0 {
		goto p
	}
	if bH != 2 {
		r = d
		s = c
		t = e
		u = b
		v = F
		w = N
		x = g
		y = h
		z = j
		A = k
		goto a
	}
	if aP&6 == 0 {
		r = d
		s = c
		t = e
		u = b
		v = F
		w = N
		x = g
		y = h
		z = j
		A = k
		goto a
	}
p:
	if bI != e {
		goto Q
	}
	if e == 100 {
		goto e
	}
	if Z == 0 {
		goto R
	}
	if d == 0 {
		goto f
	}
	bM = 0
	if g^base.B2i32(G != bM) == bM {
		goto f
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cR != cS {
		goto f
	}
	if Z == d {
		goto S
	}
	if Z == 0 {
		goto T
	}
	if d == 0 {
		goto U
	}
	aS = Z
	aT = d
V:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if bN != cT {
		goto W
	}
	bO = 1
	if bN != 0 {
		aS = aS + bO
		aT = aT + bO
		goto V
	}
	ab = 1
i:
	if ab == 0 {
		goto f
	}
	if c == G {
		goto e
	}
	if G == c {
		goto X
	}
	if G == 0 {
		goto Y
	}
	if c == 0 {
		goto Z
	}
	aU = G
	aV = c
aa:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if bP != cU {
		goto ab
	}
	bQ = 1
	if bP != 0 {
		aU = aU + bQ
		aV = aV + bQ
		goto aa
	}
	ac = 1
j:
	if ac != 0 {
		goto e
	}
f:
	bR = P & 2
ac:
	Q = F
	R = bR
	aq = 1
q:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if c3&1 != 0 {
		r = d
		s = c
		t = e
		u = b
		v = Q
		w = R
		x = g
		y = h
		z = j
		A = k
		goto a
	}
	if base.B2i32(R == 0)&(aq^-1) != 0 {
		goto ad
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4
	r = d
	s = c
	t = e
	u = b
	v = Q
	w = R
	x = g
	y = h
	z = j
	A = k
	goto a
N:
	cx = *(*int32)(unsafe.Add(a, uint32(n)+16))
	K = 0
	H = cx
	i = q
	l = O
ae:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bb = H & 65536
	if bb == 0 {
		goto af
	}
	be = ba + K<<3
	ah = *(*int32)(unsafe.Add(a, uint32(be)))
	if ah < 0 {
		I = K
		J = H
		D = i
		E = l
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ai < bf {
		I = K
		J = H
		D = i
		E = l
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+ah<<4)))
	if ai <= bf {
		aj = ah
		L = K
		aC = aA
		aD = ai
		ak = aB
		goto r
	}
	if aB&1 != 0 {
		aj = ah
		L = K
		aC = aA
		aD = ai
		ak = aB
		goto r
	}
	I = K
	J = H
	D = i
	E = l
c:
	bF = I + 1
	if bF < az {
		K = bF
		H = J
		i = D
		l = E
		goto ae
	}
	F = D
	N = E
	goto O
r:
	aE = aC + aj<<4
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if e != aF {
		goto ag
	}
	if e == 100 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	S = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if S == 0 {
		goto ah
	}
	T = 1
	if d == 0 {
		B = T
		o = l
		p = i
		goto b
	}
	bj = 0
	if g^base.B2i32(C != bj) == bj {
		B = T
		o = l
		p = i
		goto b
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cB != cC {
		B = T
		o = l
		p = i
		goto b
	}
	if S == d {
		goto ai
	}
	if S == 0 {
		goto aj
	}
	if d == 0 {
		goto ak
	}
	aG = S
	aH = d
al:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bk != cD {
		goto am
	}
	bl = 1
	if bk != 0 {
		aG = aG + bl
		aH = aH + bl
		goto al
	}
	U = 1
k:
	if U == 0 {
		B = T
		o = l
		p = i
		goto b
	}
	if c == C {
		goto d
	}
	if C == c {
		goto an
	}
	if C == 0 {
		goto ao
	}
	if c == 0 {
		goto ap
	}
	aI = C
	aJ = c
aq:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bm != cE {
		goto ar
	}
	bn = 1
	if bm != 0 {
		aI = aI + bn
		aJ = aJ + bn
		goto aq
	}
	V = 1
l:
	if V != 0 {
		goto d
	}
	B = T
	o = l
	p = i
b:
	an = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if an&65536 != 0 {
		goto as
	}
	if B|base.B2i32(o != 0) != 1 {
		goto at
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bB = an
	bC = p
	bD = o
	bE = cP
au:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bE + 1
	I = L
	J = bB
	D = bC
	E = bD
	goto c
av:
	bg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(bd-8)))
	cA = *(*int32)(unsafe.Add(a, uint32(bg+bh<<4)))
	aj = bh
	L = az
	aC = bg
	aD = bc
	ak = cA
	goto r
af:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = ba + cy<<3
	cz = *(*int32)(unsafe.Add(a, uint32(bd-4)))
	if bc <= cz {
		goto av
	}
	return -1
d:
	bq = ak & 2
	if bq != 0 {
		goto aw
	}
	br = 1
	bs = aj + br
	cG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bt = cG + br
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < al {
		goto ax
	}
ay:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if al < Y {
		goto az
	}
	if Y <= 0 {
		goto aA
	}
	if 268435455 < uint32(Y) {
		goto aB
	}
	bw = 1
	aM = int32(uint32(Y+bw)>>(uint(bw)%32)) + Y
aC:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cL = *(*int32)(unsafe.Add(a, _consts[53]))
	aN = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, cK, aM<<3)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto o
	}
	if aN == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	cN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aO = aN
	bx = cN
aE:
	by = 3
	*(*int32)(unsafe.Add(a, uint32(aO+bx<<(uint(by)%32)))) = bs
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz + 1
	*(*int32)(unsafe.Add(a, uint32(aO+bz<<(uint(by)%32)+4))) = bt
	cO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < cO {
		goto y
	}
	return -1
ag:
	if aF == 100 {
		goto d
	}
	if aF != 2 {
		I = L
		J = H
		D = i
		E = l
		goto c
	}
	if bb == 0 {
		bB = H
		bC = i
		bD = l
		bE = aD
		goto au
	}
	I = L
	J = H
	D = i
	E = l
	goto c
aF:
	if C == c {
		goto aG
	}
	if C == 0 {
		goto aH
	}
	if c == 0 {
		goto aI
	}
	aK = C
	aL = c
aJ:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bo != cF {
		goto aK
	}
	bp = 1
	if bo != 0 {
		aK = aK + bp
		aL = aL + bp
		goto aJ
	}
	W = 1
m:
	if W != 0 {
		goto d
	}
	B = bi
	o = l
	p = i
	goto b
ah:
	if C == 0 {
		goto d
	}
	bi = 1
	if c != 0 {
		goto aF
	}
	B = bi
	o = l
	p = i
	goto b
ai:
	U = 1
	goto k
aj:
	U = 0
	goto k
ak:
	U = 0
	goto k
am:
	U = 0
	goto k
an:
	V = 1
	goto l
ao:
	V = 0
	goto l
ap:
	V = 0
	goto l
ar:
	V = 0
	goto l
aG:
	W = 1
	goto m
aH:
	W = 0
	goto m
aI:
	W = 0
	goto m
aK:
	W = 0
	goto m
aw:
	B = 0
	o = bq
	p = 1
	goto b
y:
	am = 0
	bA = 1
	if i == bA {
		B = am
		o = am
		p = bA
		goto b
	}
	B = am
	o = am
	p = int32(uint32(ak)>>5) & 1
	goto b
ax:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = cH
	bu = al
aL:
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if cI < 0 {
		goto aM
	}
	bv = bu - 1
	if bv != 0 {
		X = X + 8
		bu = bv
		goto aL
	}
	goto ay
aM:
	*(*int32)(unsafe.Add(a, uint32(X))) = bs
	*(*int32)(unsafe.Add(a, uint32(X+4))) = bt
	goto y
az:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = cJ
	bx = al
	goto aE
aA:
	aM = 4
	goto aC
aB:
	return -1
aD:
	return -1
as:
	I = L
	J = an
	D = p
	E = o
	goto c
at:
	I = L
	J = an
	D = p
	E = 0
	goto c
P:
	if aP&6 == 0 {
		goto p
	}
	r = d
	s = c
	t = e
	u = b
	v = F
	w = N
	x = g
	y = h
	z = j
	A = k
	goto a
z:
	if aW != 0 {
		goto aN
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < ap {
		goto aO
	}
aP:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ap < ae {
		goto aQ
	}
	if ae <= 0 {
		goto aR
	}
	if 268435455 < uint32(ae) {
		goto aS
	}
	bV = 1
	aX = int32(uint32(ae+bV)>>(uint(bV)%32)) + ae
aT:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cZ = *(*int32)(unsafe.Add(a, _consts[53]))
	aY = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, cY, aX<<3)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto o
	}
	if aY == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = aY
	bW = c1
aV:
	bX = 3
	bY = 1
	*(*int32)(unsafe.Add(a, uint32(aZ+bW<<(uint(bX)%32)))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ + bY
	*(*int32)(unsafe.Add(a, uint32(aZ+bZ<<(uint(bX)%32)+4))) = bS
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < c2 {
		goto A
	}
	return -1
e:
	aW = P & 2
	goto z
Q:
	if h != 0 {
		r = d
		s = c
		t = e
		u = b
		v = F
		w = N
		x = g
		y = h
		z = j
		A = k
		goto a
	}
	if bI != 100 {
		r = d
		s = c
		t = e
		u = b
		v = F
		w = N
		x = g
		y = h
		z = j
		A = k
		goto a
	}
	goto e
R:
	if G == 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	bJ = P & 2
	if G == c {
		goto aW
	}
	if G == 0 {
		goto aX
	}
	if c == 0 {
		goto aY
	}
	aQ = G
	aR = c
aZ:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if bK != cQ {
		goto a0
	}
	bL = 1
	if bK != 0 {
		aQ = aQ + bL
		aR = aR + bL
		goto aZ
	}
	aa = 1
n:
	if aa != 0 {
		aW = bJ
		goto z
	}
	bR = bJ
	goto ac
aW:
	aa = 1
	goto n
aX:
	aa = 0
	goto n
aY:
	aa = 0
	goto n
a0:
	aa = 0
	goto n
S:
	ab = 1
	goto i
T:
	ab = 0
	goto i
U:
	ab = 0
	goto i
W:
	ab = 0
	goto i
X:
	ac = 1
	goto j
Y:
	ac = 0
	goto j
Z:
	ac = 0
	goto j
ab:
	ac = 0
	goto j
aN:
	Q = 1
	R = aW
	aq = 0
	goto q
A:
	b0 = 1
	a0 = 0
	if F == b0 {
		Q = b0
		R = a0
		aq = a0
		goto q
	}
	Q = int32(uint32(P)>>5) & 1
	R = a0
	aq = 0
	goto q
aO:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = cV
	bT = ap
a1:
	cW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cW < 0 {
		goto a2
	}
	bU = bT - 1
	if bU != 0 {
		ad = ad + 8
		bT = bU
		goto a1
	}
	goto aP
a2:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	*(*int32)(unsafe.Add(a, uint32(ad+4))) = bS
	goto A
aQ:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aZ = cX
	bW = ap
	goto aV
aR:
	aX = 4
	goto aT
aS:
	return -1
aU:
	return -1
ad:
	r = d
	s = c
	t = e
	u = b
	v = Q
	w = 0
	x = g
	y = h
	z = j
	A = k
	goto a
}
func Fn13635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, ch, c, f, g, i, j, k, ci, aN, u, cj, ck, cl, cm, aO int32
	var V, cn, aP, W, aQ, r, co, aR, v, cp, cq, cr, cs, aS, X, ct int32
	var aT, Y, aU, aV, w, cu, cv, cw, cx, aW, Z, cy, aX, aa, aY, aZ int32
	var x, cz, y, cA, ab, cB, cC, ac, a0, a1, cD, cE, cF, cG, cH, cI int32
	var D, E, F, ad, a2, a3, a4, ae, a5, a6, a7, G, n, d, s, t int32
	var a8, cJ, cK, a9, cL, cM, ba, cN, cO, bb, cP, cQ, af, z, cR, A int32
	var bc, cS, cT, H, ag, cU, ah, cV, bd, be, cW, bf, cX, cY, I, ai int32
	var cZ, aj, c0, bg, bh, c1, bi, bj, c2, c3, bk, J, ak, c4, al, c5 int32
	var bl, bm, c6, bn, K, am, c7, an, c8, bo, bp, c9, bq, L, ao, da int32
	var ap, db, br, bs, dc, bt, N, aq, dd, ar, de, bu, bv, df, bw, O int32
	var as, dg, at, dh, bx, by, di, bz, P, au, dj, av, dk, bA, bB, dl int32
	var bC, Q, aw, dm, ax, dn, bD, bE, do, bF, o, bG, dp, p, bH, bI int32
	var dq, ay, bJ, dr, bK, bL, R, ds, az, dt, aA, du, aB, S, q, h int32
	var bM, e, B, T, aC, bN, dv, dw, dx, bO, aD, aE, bP, dy, bQ, dz int32
	var bR, bS, bT, bU, bV, bW, bX, aF, bY, dA, dB, bZ, aG, b0, U, dC int32
	var dD, dE, b1, b2, dF, aH, b3, dG, aI, b4, dH, b5, aJ, dI, b6, b7 int32
	var b8, aK, dJ, aL, dK, b9, ca, dL, aM, cb, dM, cc, C, dN, dO, cd int32
	var dP, ce, cf, dQ, dR, dS, cg, dT, b int32
	l = 0
	ch = m.G0
	c = ch + -64
	m.G0 = c
	if l1 <= l {
		goto f
	}
	if l0 == 0 {
		goto f
	}
	if l2 == 0 {
		goto f
	}
	f = l0
	g = l1
	i = l
	j = l
	k = l
v:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	aN = Fn27941(m, 23322040, ci, 6)
	a = m.M
	if aN != 0 {
		aQ = aN
		goto j
	}
	u = 0
w:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[54]))))
	ck = Fn15801(m, cj)
	a = m.M
	cl = int32(*(*int8)(unsafe.Add(a, uint32(f+u))))
	cm = Fn15801(m, cl)
	a = m.M
	aO = ck - cm
	if aO != 0 {
		W = aO
		goto k
	}
	V = 0
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[54]))))
	if cn == V {
		W = V
		goto k
	}
	aP = u + 1
	if uint32(aP) < 1 {
		u = aP
		goto w
	}
	W = V
k:
	if W == 0 {
		aQ = 9125357
		goto j
	}
	G = f
	n = g
	d = i
	s = j
	t = k
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if a8 == cJ {
		goto x
	}
y:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if ba == cN {
		goto z
	}
A:
	if 63 < n {
		goto B
	}
	if n != 0 {
		goto C
	}
D:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(n+c))) = uint8(af)
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	cR = *(*int32)(unsafe.Add(a, uint32(z)+980))
	if cR == af {
		goto l
	}
	A = 16
	bc = af
E:
	cS = *(*int32)(unsafe.Add(a, uint32(z)+976))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+A-16)))
	H = cT
	ag = c
F:
	cU = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	ah = Fn15801(m, cU)
	a = m.M
	cV = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	bd = Fn15801(m, cV)
	a = m.M
	if ah != bd {
		bf = bd
		goto G
	}
	be = 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cW != 0 {
		H = H + be
		ag = ag + be
		goto F
	}
	bf = ah
G:
	if ah-bf == 0 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(z)+976))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+A-12)))
	I = cY
	ai = c
H:
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	aj = Fn15801(m, cZ)
	a = m.M
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	bg = Fn15801(m, c0)
	a = m.M
	if aj != bg {
		bi = bg
		goto I
	}
	bh = 1
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if c1 != 0 {
		I = I + bh
		ai = ai + bh
		goto H
	}
	bi = aj
I:
	if aj-bi == 0 {
		goto m
	}
	bj = bc + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+980))
	if uint32(bj) < uint32(c2) {
		A = A + 40
		bc = bj
		goto E
	}
l:
	J = c
	ak = 9136100
J:
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	al = Fn15801(m, c4)
	a = m.M
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	bl = Fn15801(m, c5)
	a = m.M
	if al != bl {
		bn = bl
		goto K
	}
	bm = 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if c6 != 0 {
		J = J + bm
		ak = ak + bm
		goto J
	}
	bn = al
K:
	if al-bn == 0 {
		o = 23322064
		goto c
	}
	K = c
	am = 9131060
L:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	an = Fn15801(m, c7)
	a = m.M
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	bo = Fn15801(m, c8)
	a = m.M
	if an != bo {
		bq = bo
		goto M
	}
	bp = 1
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if c9 != 0 {
		K = K + bp
		am = am + bp
		goto L
	}
	bq = an
M:
	if an-bq == 0 {
		o = 23322072
		goto c
	}
	L = c
	ao = 9128824
N:
	da = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ap = Fn15801(m, da)
	a = m.M
	db = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	br = Fn15801(m, db)
	a = m.M
	if ap != br {
		bt = br
		goto O
	}
	bs = 1
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dc != 0 {
		L = L + bs
		ao = ao + bs
		goto N
	}
	bt = ap
O:
	if ap-bt == 0 {
		o = 23322080
		goto c
	}
	N = c
	aq = 9125270
P:
	dd = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ar = Fn15801(m, dd)
	a = m.M
	de = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bu = Fn15801(m, de)
	a = m.M
	if ar != bu {
		bw = bu
		goto Q
	}
	bv = 1
	df = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if df != 0 {
		N = N + bv
		aq = aq + bv
		goto P
	}
	bw = ar
Q:
	if ar-bw == 0 {
		o = 23322088
		goto c
	}
	O = c
	as = 9136131
R:
	dg = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	at = Fn15801(m, dg)
	a = m.M
	dh = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bx = Fn15801(m, dh)
	a = m.M
	if at != bx {
		bz = bx
		goto S
	}
	by = 1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if di != 0 {
		O = O + by
		as = as + by
		goto R
	}
	bz = at
S:
	if at-bz == 0 {
		o = 23322096
		goto c
	}
	P = c
	au = 9131080
T:
	dj = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	av = Fn15801(m, dj)
	a = m.M
	dk = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bA = Fn15801(m, dk)
	a = m.M
	if av != bA {
		bC = bA
		goto U
	}
	bB = 1
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dl != 0 {
		P = P + bB
		au = au + bB
		goto T
	}
	bC = av
U:
	if av-bC == 0 {
		o = 23322104
		goto c
	}
	Q = c
	aw = 9128853
V:
	dm = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	ax = Fn15801(m, dm)
	a = m.M
	dn = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	bD = Fn15801(m, dn)
	a = m.M
	if ax != bD {
		bF = bD
		goto W
	}
	bE = 1
	do = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if do != 0 {
		Q = Q + bE
		aw = aw + bE
		goto V
	}
	bF = ax
W:
	if ax-bF != 0 {
		goto X
	}
	o = 23322112
c:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if bG != 0 {
		p = bG
		goto n
	}
X:
	if t == 0 {
		goto Y
	}
	if s != 0 {
		goto Z
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if dp != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 1
	b = d
a:
	m.G0 = c - -64
	return b
f:
	Fn14959(m)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	Fn14960(m, 8987455, 1320, 8993099)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto b
	}
	cg = 0
	Fn14961(m, 20, 414, cg, cg)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto b
	}
	b = l
	goto a
ab:
	if ae == 0 {
		b = r
		goto a
	}
	G = a4
	n = ae
	d = a5
	s = a6
	t = a7
	goto g
j:
	r = -1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	switch co - 42 {
	case 0:
		goto ac
	default:
	case 3:
		goto ad
	case 5, 16:
		b = r
		goto a
	case 21:
		goto ae
	}
	switch g - 7 {
	case 0:
		goto af
	default:
	case 8:
		goto ag
	}
	a4 = f
	ae = g
	a5 = i
	a6 = j
	a7 = k
ah:
	goto ab
h:
	ad = 1
	a2 = g - ad
	a3 = f + ad
	if ad < g {
		f = a3
		g = a2
		i = D
		j = E
		k = F
		goto v
	}
	a4 = a3
	ae = a2
	a5 = D
	a6 = E
	a7 = F
	goto ah
o:
	if i|j != 0 {
		b = r
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	cz = Fn27955(m, x)
	a = m.M
	y = Fn15838(m, cz+2, 8987455, 1383)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	if y == 0 {
		goto ai
	}
	ab = 0
	if k == ab {
		ac = ab
		goto p
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if cB == 42 {
		ac = ab
		goto p
	}
	cC = 42
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(cC)
	ac = 1
p:
	a0 = y + ac
	a1 = Fn27955(m, x)
	a = m.M
	if a1 != 0 {
		goto aj
	}
ak:
	cD = Fn27955(m, x)
	a = m.M
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(cD+a0))) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(l2)+44)) = 4294967297
	cG = Fn14645(m, y, 47, 1, 9122, l2)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = cF
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = 0
	Fn15841(m, y, 8987455, 1408)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	b = cG
	goto a
ag:
	aV = 0
	if g == aV {
		goto al
	}
	w = aV
am:
	cu = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[55]))))
	cv = Fn15801(m, cu)
	a = m.M
	cw = int32(*(*int8)(unsafe.Add(a, uint32(f+w))))
	cx = Fn15801(m, cw)
	a = m.M
	aW = cv - cx
	if aW != 0 {
		aa = aW
		goto q
	}
	Z = 0
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[55]))))
	if cy == Z {
		aa = Z
		goto q
	}
	aX = w + 1
	if uint32(aX) < uint32(g) {
		w = aX
		goto am
	}
	aa = Z
q:
	aY = aa
an:
	if aY != 0 {
		goto ao
	}
	aZ = 23322056
	goto o
af:
	aR = 0
	if g == aR {
		goto ap
	}
	v = aR
aq:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[56]))))
	cq = Fn15801(m, cp)
	a = m.M
	cr = int32(*(*int8)(unsafe.Add(a, uint32(f+v))))
	cs = Fn15801(m, cr)
	a = m.M
	aS = cq - cs
	if aS != 0 {
		Y = aS
		goto r
	}
	X = 0
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[56]))))
	if ct == X {
		Y = X
		goto r
	}
	aT = v + 1
	if uint32(aT) < uint32(g) {
		v = aT
		goto aq
	}
	Y = X
r:
	aU = Y
ar:
	if aU != 0 {
		goto as
	}
	aZ = 23322048
	goto o
ae:
	if i != 0 {
		b = r
		goto a
	}
	D = 1
	E = j
	F = k
	goto h
ad:
	if j != 0 {
		b = r
		goto a
	}
	D = i
	E = 1
	F = k
	goto h
ac:
	if k != 0 {
		b = r
		goto a
	}
	D = i
	E = j
	F = 1
	goto h
ap:
	aU = 0
	goto ar
as:
	G = f
	n = 7
	d = i
	s = j
	t = k
	goto g
al:
	aY = 0
	goto an
ao:
	G = f
	n = 15
	d = i
	s = j
	t = k
	goto g
b:
	return 0
ai:
	b = 0
	goto a
aj:
	base.MemoryCopy(m, a0, x, a1)
	goto ak
x:
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	a9 = Fn15746(m, cK, a8+32, 2, 8987455, 1430)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto b
	}
	if a9 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = a9
		cM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = cM + 32
		goto y
	}
	b = 0
	goto a
z:
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	bb = Fn15746(m, cO, ba+32, 2, 8987455, 1442)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	if bb != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bb
		cQ = *(*int32)(unsafe.Add(a, uint32(l2)+28))
		*(*int32)(unsafe.Add(a, uint32(l2)+28)) = cQ + 32
		goto A
	}
	b = 0
	goto a
B:
	b = -1
	goto a
C:
	base.MemoryCopy(m, c, G, n)
	goto D
n:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+980))
	if bI == 0 {
		goto s
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bH)+976))
	ay = dq + 16
	bJ = bI
at:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if p != dr {
		goto au
	}
	if s != 0 {
		goto av
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto i
	}
	aM = bL
	cb = R
aw:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if p != dM {
		goto ax
	}
	b = 1
	goto a
ay:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+976))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c3+A))))
	if bk != 0 {
		p = bk
		goto n
	}
	goto l
m:
	goto ay
Y:
	b = d
	goto a
Z:
	b = d
	goto a
aa:
	b = d
	goto a
i:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = R + C
	*(*uint16)(unsafe.Add(a, uint32(bL+R<<(uint(C)%32)))) = uint16(p)
	dN = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	cd = dN + dO<<2
	dP = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = dP + C
	if t == 0 {
		b = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = -1
	ce = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	cf = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = ce + cf
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*uint16)(unsafe.Add(a, uint32(dQ+ce<<(uint(cf)%32)))) = uint16(p)
	b = C
	goto a
av:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az == 0 {
		goto az
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	du = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = 0
	S = aB
	q = aB
	h = aB
	bM = du
	e = l
	B = l
	T = l
aA:
	aC = S + dt
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	if p != bN {
		goto aB
	}
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = az - aF
	bY = aA + e<<2
	dA = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = dA - aF
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bZ = (dB - q) << (uint(aF) % 32)
	if bZ != 0 {
		goto aC
	}
aD:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(aG) <= uint32(h) {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	U = b0 + h<<1
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if dC != p {
		goto d
	}
	if uint32(B) < uint32(T) {
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(dD) <= uint32(e) {
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(dE+e<<2)))
	if b1 == 0 {
		goto e
	}
	b2 = b1 + B
	if uint32(b2) <= uint32(q) {
		goto aE
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	b3 = h + 1
	if uint32(aG) <= uint32(b3) {
		aJ = aH
		goto t
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(b0+b3<<1))))
	aI = S + aH
	b4 = b2
aF:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if dH == dG {
		goto e
	}
	b5 = b4 - 1
	if q != b5 {
		aI = aI + 2
		b4 = b5
		goto aF
	}
	aJ = aH
t:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+B<<1))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(dI)
d:
	aK = 1
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	aL = dJ + e<<2
	dK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if dK != 0 {
		b = aK
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(b9) <= uint32(e) {
		b = aK
		goto a
	}
	ca = (b9 - e) << 2
	if ca != 0 {
		goto aG
	}
aH:
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = dL - 1
	b = aK
	goto a
s:
	if t == 0 {
		goto aI
	}
	if s != 0 {
		goto aJ
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if ds != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 1
	b = d
	goto a
au:
	bK = bJ - 1
	if bK != 0 {
		ay = ay + 40
		bJ = bK
		goto at
	}
	goto s
aI:
	b = d
	goto a
aJ:
	b = d
	goto a
aK:
	b = d
	goto a
az:
	b = 1
	goto a
aB:
	dv = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(dv) <= uint32(h) {
		aD = h
		aE = T
		goto u
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(dw+h<<1))))
	if bN != dx {
		aD = h
		aE = T
		goto u
	}
	bO = 1
	aD = h + bO
	aE = q + bO
u:
	bP = bM - 1
	if bP == 0 {
		goto aL
	}
	bT = bP
	bU = e
	bV = B
aM:
	bW = 1
	bX = q + bW
	if az != bX {
		S = S + 2
		q = bX
		h = aD
		bM = bT
		e = bU
		B = bV
		T = aE
		goto aA
	}
	b = bW
	goto a
aL:
	dy = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(e) < uint32(dy) {
		goto aN
	}
	bR = e
	bS = 0
aO:
	bT = bS
	bU = bR
	bV = q + 1
	goto aM
aN:
	bQ = e + 1
	dz = *(*int32)(unsafe.Add(a, uint32(aA+bQ<<2)))
	bR = bQ
	bS = dz
	goto aO
aC:
	base.MemoryCopy(m, aC, aC+2, bZ)
	goto aD
e:
	b6 = 1
	b7 = aG - b6
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = b7
	b8 = (b7 - h) << (uint(b6) % 32)
	if b8 == 0 {
		goto d
	}
	base.MemoryCopy(m, U, U+2, b8)
	goto d
aE:
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aJ = dF
	goto t
aG:
	base.MemoryCopy(m, aL, aL+4, ca)
	goto aH
ax:
	cc = cb - 1
	if cc != 0 {
		aM = aM + 2
		cb = cc
		goto aw
	}
	goto i
	goto i
}
func Fn13785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, a0, f, u, a1, a2, N, O, a3, a4, P, a5, v, Q, a6, a7 int32
	var a8, R, a9, ba, bb, S, o, T, U, h, V, W, bc, p, X, bd int32
	var Y, be, Z, bf, aa, ab, ac, q, ad, bg, ae, bh, bi, c, w, bj int32
	var x, af, y, r, bk, b, i, z, ag, bl, bm, A, ah, ai, s, j int32
	var aj, B, ak, bn, bo, C, g, bp, bq, br, D, bs, bt, al, bu, am int32
	var bv, E, an, ao, ap, F, G, bw, aq, bx, by, ar, bz, bA, bB, bC int32
	var bD, as, bE, bF, at, au, bG, bH, av, bI, bJ, bK, bL, aw, bM, bN int32
	var ax, bO, bP, bQ, bR, ay, bS, bT, bU, bV, bW, az, bX, bY, bZ, b0 int32
	var b1, b2, b3, aA, b4, aB, aC, b5, b6, b7, b8, b9, ca, cb, aD, cc int32
	var aE, cd, ce, cf, cg, ch, aF, aG, ci, cj, ck, aH, cl, H, I, aI int32
	var aJ, aK, k, t, l, cm, aL, cn, co, J, aM, K, n, aN, L, aO int32
	var aP, aQ, aR, cp, aS, aT, aU, cq, aV, cr, cs, aW, ct, cu, aX, cv int32
	var cw, aY, cx, cy, cz, aZ, cA, d int32
	e = 0
	a0 = m.G0
	f = a0 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	u = l2 & 32768
	a1 = Fn15871(m, l1, 2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto t
	}
u:
	if u != 0 {
		d = e
		goto d
	}
	Fn14959(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1064, 8526556)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	P = 0
	Fn13931(m, l0, 80, 786691, P, P)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	d = e
d:
	m.G0 = f + 16
	return d
l:
	v = l2 & 128
	if v == 0 {
		goto g
	}
	Q = Fn13972(m, l0, f+12, f+8)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if Q != 0 {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if ba != 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	S = bb + 68
	o = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if o == 0 {
		goto g
	}
	T = o & 3
	U = *(*int32)(unsafe.Add(a, uint32(S)))
	if 4 <= uint32(o) {
		goto w
	}
	ac = U
x:
	q = ac + 12
	ad = T
y:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bg & -4
	ae = ad - 1
	if ae != 0 {
		q = q + 36
		ad = ae
		goto y
	}
g:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bi = m.G0
	c = bi - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if bj == 0 {
		goto z
	}
	x = l2 & 32768
	af = l2 & 128
	y = e
A:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	bk = *(*int32)(unsafe.Add(a, uint32(w)+68))
	b = bk + y*36
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i&l2 == r {
		g = r
		goto f
	}
	z = l2 & 2048
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)+116))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+40))
	A = bm & 8
	if z|A == 0 {
		goto B
	}
	ai = int32(uint32(z) >> 11)
	if i&4 == 0 {
		j = ai
		goto m
	}
	s = 0
	if base.B2i32(A == s)&base.B2i32(z != s) == s {
		C = s
		goto i
	}
	j = ai
m:
	if i&16 == 0 {
		goto n
	}
	if j == 0 {
		goto n
	}
	g = 0
f:
	if g == 0 {
		goto e
	}
	if l2&73472 != 0 {
		goto C
	}
D:
	if af != 0 {
		goto E
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bF == 0 {
		goto e
	}
j:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if au != 0 {
		goto F
	}
	ax = at
G:
	bO = Fn15882(m, l1, base.I64_extend_i32_u(ax)&65535, 2)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto k
	}
	bQ = Fn15871(m, l1, 2)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if bQ == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ay != 0 {
		goto H
	}
I:
	bV = Fn15872(m, l1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto J
	}
k:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if az != 0 {
		goto K
	}
L:
	if x != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn14960(m, 8974993, 294, 8936062)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aA = 0
	Fn13931(m, l0, 80, 786691, aA, aA)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
c:
	H = 0
o:
	m.G0 = c + 16
	if H == 0 {
		d = e
		goto d
	}
	I = l2 & 2048
	aI = int32(uint32(I) >> 11)
	aJ = 1
	aK = e
M:
	k = 0
	t = 23324880
N:
	if int32(base.Ui32(int32(100466173))>>(uint(k)%32))&1 == aK {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2392)) = k
	l = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if l&l2 == 0 {
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aL)+116))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+40))
	J = co & 8
	if I|J == 0 {
		goto O
	}
	if l&4 == 0 {
		n = aI
		goto p
	}
	K = 0
	if base.B2i32(J == K)&base.B2i32(I != K) == K {
		goto b
	}
	n = aI
p:
	if n != 0 {
		goto P
	}
	aN = 0
Q:
	if aN != 0 {
		goto b
	}
	L = l & 32
	aO = 0
	if base.B2i32(L == aO)|base.B2i32(v != aO)|n != 1 {
		goto b
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n|base.B2i32(aQ == aP) != 0 {
		goto R
	}
	aR = L
S:
	if aR != 0 {
		goto b
	}
	if l&64 != 0 {
		goto T
	}
U:
	if v == 0 {
		goto q
	}
	if L == 0 {
		goto q
	}
	if cm < 772 {
		goto b
	}
	if J != 0 {
		goto b
	}
q:
	if aQ != 0 {
		goto V
	}
	aS = 28
W:
	aT = *(*int32)(unsafe.Add(a, uint32(t+aS)))
	if aT == 0 {
		goto b
	}
	aU = m.T0[aT].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, l4)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	switch aU {
	case 0:
		d = aU
		goto d
	case 1:
		goto X
	default:
	}
b:
	aW = k + 1
	if aW != 31 {
		k = aW
		t = t + 36
		goto N
	}
	if aJ != 0 {
		aJ = 0
		aK = 1
		goto M
	}
	if l2 != 128 {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ct != 0 {
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if cu == 0 {
		goto h
	}
	aX = 1
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if cv == aX {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if cw != 1 {
		d = aX
		goto d
	}
h:
	aY = Fn15872(m, l1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if aY|u != 0 {
		goto Y
	}
	Fn14959(m)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1151, 8526556)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	aZ = 0
	Fn13931(m, l0, 80, 786691, aZ, aZ)
	a = m.M
	cA = m.ExcPending
	if cA == 0 {
		d = 0
		goto d
	}
a:
	return 0
t:
	if l2&384 == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if N == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 2
	O = 1
aa:
	if O != 0 {
		goto l
	}
	goto u
Z:
	O = 0
	goto aa
v:
	if u != 0 {
		d = e
		goto d
	}
	Fn14959(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn14960(m, 8977024, 1072, 8526556)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	R = 0
	Fn13931(m, l0, 80, Q, R, R)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	d = e
	goto d
w:
	h = U
	V = o & -4
ab:
	W = h + 12
	bc = *(*int32)(unsafe.Add(a, uint32(W)))
	p = -4
	*(*int32)(unsafe.Add(a, uint32(W))) = bc & p
	X = h + 48
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bd & p
	Y = h + 84
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = be & p
	Z = h + 120
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf & p
	aa = h + 144
	ab = V - 4
	if ab != 0 {
		h = aa
		V = ab
		goto ab
	}
	if T == 0 {
		goto g
	}
	ac = aa
	goto x
z:
	H = 1
	goto o
ac:
	Fn14959(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn14960(m, 8974993, 237, 8936062)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aH = 0
	Fn13931(m, l0, 80, 110, aH, aH)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto c
r:
	goto ac
e:
	aF = 1
	aG = y + aF
	ci = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if uint32(aG) < uint32(ci) {
		y = aG
		goto A
	}
	H = aF
	goto o
i:
	g = C
	goto f
B:
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	j = base.B2i32(771 < ah) & base.B2i32(ah != 65536)
	goto m
n:
	aj = 0
	B = i & 32
	ak = l2 & 128
	if base.B2i32(B == aj)|int32(uint32(ak)>>7)|j != 1 {
		g = aj
		goto f
	}
	if B == 0 {
		goto ad
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j|base.B2i32(bn == 0) == 0 {
		g = 0
		goto f
	}
ad:
	if i&64 == 0 {
		goto ae
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if bo != 0 {
		g = 0
		goto f
	}
ae:
	if B == 0 {
		goto s
	}
	if ak == 0 {
		goto s
	}
	if bh < 772 {
		g = 0
		goto f
	}
	if A != 0 {
		C = 0
		goto i
	}
s:
	C = 1
	goto i
C:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if bp&1 == 0 {
		goto e
	}
	goto D
E:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	if bq != 1 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	switch br {
	case 0:
	case 1:
		goto af
	default:
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2572))
	if E == 0 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)+620))
	if an == 0 {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(E)+616))
	if ao != 0 {
		goto ag
	}
ah:
	Fn14959(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14960(m, 8974993, 248, 8936062)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ar = 0
	Fn13931(m, l0, 80, 110, ar, ar)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto c
af:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if !(20 <= uint32(D)) {
		am = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+2388)) = D + am
		bv = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
		*(*uint16)(unsafe.Add(a, uint32(l0+2348+D<<(uint(am)%32)))) = uint16(bv)
		goto j
	}
	Fn14959(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn14960(m, 8974993, 210, 8936062)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	al = 0
	Fn13931(m, l0, 80, 110, al, al)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
ai:
	bA = Fn13780(m, l0, ap, F, l1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 1 {
		goto e
	}
	Fn14959(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn14960(m, 8974993, 255, 8936062)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	as = 0
	Fn13931(m, l0, 80, 110, as, as)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto c
ag:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	F = 0
	G = an + 20
aj:
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	if bw == ap {
		goto ai
	}
	aq = F + 1
	if ao != aq {
		F = aq
		G = G + 28
		goto aj
	}
	goto ah
J:
	if af != 0 {
		goto ak
	}
al:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aE == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.T0[aE].(func(*base.Module, int32, int32, int32, int32, int32))(m, cd, ce, l2, cf, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto e
F:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, bG, at, l2, c+8, c+4, l3, l4, c+12, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if av < 0 {
		goto am
	}
	if av == 0 {
		goto e
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	ax = bN
	goto G
am:
	if x != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn14960(m, 8974993, 279, 8936062)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = 0
	Fn13931(m, l0, bL, 234, aw, aw)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto c
H:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = Fn15884(m, l1, bS, ay)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto k
	}
	goto I
K:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.T0[az].(func(*base.Module, int32, int32, int32, int32, int32))(m, bX, bY, l2, bZ, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto L
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aB&2 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB | 2
		goto al
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC != 0 {
		goto an
	}
ao:
	if x != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn14960(m, 8974993, 306, 8936062)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aD = 0
	Fn13931(m, l0, 80, 786691, aD, aD)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto c
an:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32))(m, b5, b6, l2, b7, b8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto ao
O:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	n = base.B2i32(771 < aM) & base.B2i32(aM != 65536)
	goto p
P:
	aN = l & 16
	goto Q
R:
	aR = aP
	goto S
T:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if cp != 0 {
		goto b
	}
	goto U
V:
	aS = 24
	goto W
X:
	if l2&24704 == 0 {
		goto b
	}
	aV = l0 + k + 2052
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cs = cr | 2
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cs)
	goto b
Y:
	d = base.B2i32(aY != 0)
	goto d
}
func Fn13891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, cr, b, cs, ct, cu, cv, cw, am, cx, a7, an, cy, cz, A, cA int32
	var cB, ao, cC, cD, ap, a8, B, C, cE, cF, a9, ba, cG, cH, cI, cJ int32
	var bb, bc, bd, cK, cL, D, cM, cN, be, cO, U, cP, cQ, cR, bf, cS int32
	var cT, cU, f, cV, cW, cX, bg, cY, c, cZ, V, n, aq, g, ar, c0 int32
	var c1, o, c2, c3, bh, c4, c5, bi, c6, p, bj, c7, c8, bk, c9, da int32
	var db, dc, dd, bl, de, bm, df, dg, bn, dh, di, dj, dk, bo, as, bp int32
	var bq, dl, W, br, dm, bs, X, at, dn, do, dp, bt, au, av, dq, aw int32
	var bu, dr, bv, ax, ds, dt, du, E, bw, bx, dv, q, r, dw, dx, d int32
	var ay, dy, e, dz, by, Y, az, bz, s, F, G, bA, aA, dA, dB, dC int32
	var dD, dE, dF, dG, bB, aB, bC, bD, dH, Z, bE, dI, bF, aa, aC, dJ int32
	var dK, dL, bG, aD, aE, dM, aF, bH, dN, bI, aG, dO, dP, dQ, H, aH int32
	var dR, I, h, t, bJ, bK, dS, dT, ab, u, bL, bM, J, bN, aI, dU int32
	var dV, dW, dX, dY, dZ, d0, bO, aJ, bP, bQ, d1, ac, bR, d2, bS, ad int32
	var aK, d3, d4, d5, bT, aL, aM, d6, aN, bU, d7, bV, aO, d8, d9, ea int32
	var K, aP, eb, L, i, bW, bX, bY, ae, v, bZ, b0, N, O, b1, aQ int32
	var ec, ed, ee, ef, eg, eh, ei, b2, aR, b3, b4, ej, af, b5, ek, b6 int32
	var ag, aS, el, em, en, b7, aT, aU, eo, aV, b8, ep, b9, aW, eq, er int32
	var es, P, ah, et, Q, j, w, ca, cb, eu, ev, ai, x, cc, cd, R int32
	var ce, aX, ew, ex, ey, ez, eA, eB, eC, cf, aY, cg, ch, eD, aj, ci int32
	var eE, cj, ak, aZ, eF, eG, eH, ck, a0, a1, eI, a2, cl, eJ, cm, a3 int32
	var eK, eL, eM, S, a4, eN, T, k, cn, co, cp, a5, cq, eO, al, eP int32
	var eQ, eR, eS, a6, eT, y, eU, eV, l int32
	var eW int64
	z = 0
	cr = m.G0
	b = cr - 32
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+936)) = uint16(z)
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if cs != 0 {
		goto B
	}
C:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	if cu != 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(a7) {
		goto E
	}
F:
	Fn14959(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn14960(m, 8977694, 849, 8806996)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ao = 0
	Fn13931(m, l0, 50, 159, ao, ao)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	l = ao
b:
	m.G0 = b + 32
	return l
B:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2224)))
	if ct&2 == 0 {
		l = 1
		goto b
	}
	goto C
D:
	Fn14959(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn14960(m, 8977694, 844, 8806996)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	am = 0
	Fn13931(m, l0, 80, 786691, am, am)
	a = m.M
	cx = m.ExcPending
	if cx == 0 {
		l = am
		goto b
	}
a:
	return 0
G:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ap
	a8 = an + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = a8 + A
	B = b + 12
	C = b + 4
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE)+18)))
	switch cF&3 - 1 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if a9 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+2156))
	*(*int32)(unsafe.Add(a, uint32(C))) = cI
e:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+2160))
	if cJ == 0 {
		goto L
	}
	bc = l0 + 2180
	bd = l0 + 2184
M:
	cK = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2164))
	if D == 0 {
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+2168))
	if A != 0 {
		goto t
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	if cP == 0 {
		goto t
	}
	Fn14959(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn14960(m, 8977694, 876, 8806996)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bf = 0
	Fn13931(m, l0, 47, 108, bf, bf)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	l = ap
	goto b
E:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	A = cy<<8 | cz
	if A == a7-2 {
		goto G
	}
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(B))) = 23321594
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(B))) = 23321592
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(B))) = 23321592
	*(*int32)(unsafe.Add(a, uint32(C))) = 2
	goto e
K:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ba)+400))
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(ba)+396))
	*(*int32)(unsafe.Add(a, uint32(C))) = cH
	goto e
L:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bc = bb + 412
	bd = bb + 416
	goto M
N:
	Fn14959(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn14960(m, 8977694, 866, 8806996)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	be = 0
	Fn13931(m, l0, 109, 209, be, be)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	l = ap
	goto b
t:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	f = Fn15743(m, 16, 2, 8977694, 680)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if f == 0 {
		goto O
	}
	c = Fn15743(m, 16, 12, 8977694, 686)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if c != 0 {
		goto P
	}
	Fn14959(m)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	Fn14960(m, 8977694, 688, 8544585)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	a6 = 0
	Fn13931(m, l0, 80, 786691, a6, a6)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	y = a6
c:
	Fn15841(m, f, 8977694, 769)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	Fn15841(m, y, 8977694, 770)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	l = 0
	goto b
O:
	Fn14959(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn14960(m, 8977694, 682, 8544585)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bg = 0
	Fn13931(m, l0, 80, 786691, bg, bg)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	y = z
	goto c
P:
	if A == 0 {
		r = z
		goto p
	}
	V = A
	n = a8
	aq = z
	g = z
Q:
	if uint32(V) < 2 {
		goto q
	}
	if V&-2 == 2 {
		goto q
	}
	ar = V - 4
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	o = c0 | c1<<8
	if uint32(ar) < uint32(o) {
		goto q
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cD
	bh = n + 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	if o != 0 {
		goto R
	}
q:
	Fn14959(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn14960(m, 8977694, 702, 8544585)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bi = 0
	Fn13931(m, l0, 50, 159, bi, bi)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	y = c
	goto c
f:
	Fn15841(m, f, 8977694, 989)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	Fn15841(m, c, 8977694, 990)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	l = al
	goto b
d:
	al = 1
	goto f
p:
	dw = *(*int32)(unsafe.Add(a, uint32(b)))
	if dw == 0 {
		goto d
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = dx
	ay = 0
S:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(dy+ay<<2)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if dz&64 != 0 {
		goto T
	}
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bY
	if e == bY {
		goto r
	}
	ae = 0
	v = r
	bZ = ae
	b0 = ae
	N = ae
	O = ae
U:
	b1 = 1
	aQ = d + bZ<<(uint(b1)%32)
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	ed = Fn13996(m, l0, ec, f, r, b1, b+20)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ed == 0 {
		Q = v
		j = N
		w = O
		goto g
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	eg = Fn13628(m, l0, ef, 131076)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg == 0 {
		Q = v
		j = N
		w = O
		goto g
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	b2 = 772
	aR = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+980))
	if b4 == aR {
		ag = aR
		goto u
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b3)+976))
	af = ej
	b5 = b4
V:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(af+16))))
	if ei != ek {
		goto W
	}
	ag = af
u:
	if ag == 0 {
		goto X
	}
	aS = 0
	el = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	em = *(*int32)(unsafe.Add(a, uint32(el)+116))
	en = *(*int32)(unsafe.Add(a, uint32(em)+40))
	b7 = ag + en&8
	aT = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if aT < aS {
		P = aS
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b7)+24))
	if aU < 0 {
		P = aS
		goto h
	}
	if aU != 0 {
		goto Y
	}
	aV = 1
Z:
	if aT != 0 {
		goto aa
	}
	aW = aV
ab:
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+116))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er)+40)))
	if es&8 != 0 {
		P = aW
		goto h
	}
	P = aW
h:
	if P == 0 {
		Q = v
		j = N
		w = O
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(v) <= uint32(ah) {
		Q = v
		j = N
		w = O
		goto g
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(f+ah<<1))))
	Q = ah
	j = et
	w = ah
g:
	ca = b0 + 1
	cb = ca & 65535
	if uint32(cb) < uint32(e) {
		v = Q
		bZ = cb
		b0 = ca
		N = j
		O = w
		goto U
	}
	if j&65535 != 0 {
		goto ac
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	x = D
	cc = ai
	cd = ai
	R = ai
ad:
	ce = 1
	aX = d + cc<<(uint(ce)%32)
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	ex = Fn13996(m, l0, ew, U, D, ce, b+20)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex == 0 {
		T = x
		k = R
		goto i
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	eA = Fn13628(m, l0, ez, 131076)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		T = x
		k = R
		goto i
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	cf = 772
	aY = 0
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+980))
	if ch == aY {
		ak = aY
		goto v
	}
	eD = *(*int32)(unsafe.Add(a, uint32(cg)+976))
	aj = eD
	ci = ch
ae:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(aj+16))))
	if eC != eE {
		goto af
	}
	ak = aj
v:
	if ak == 0 {
		goto ag
	}
	aZ = 0
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+116))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+40))
	ck = ak + eH&8
	a0 = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	if a0 < aZ {
		S = aZ
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ck)+24))
	if a1 < 0 {
		S = aZ
		goto j
	}
	if a1 != 0 {
		goto ah
	}
	a2 = 1
ai:
	if a0 != 0 {
		goto aj
	}
	a3 = a2
ak:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+116))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+40)))
	if eM&8 != 0 {
		S = a3
		goto j
	}
	S = a3
j:
	if S == 0 {
		T = x
		k = R
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(x) <= uint32(a4) {
		T = x
		k = R
		goto i
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(U+a4<<1))))
	T = a4
	k = eN
i:
	cn = cd + 1
	co = cn & 65535
	if uint32(co) < uint32(e) {
		x = T
		cc = co
		cd = cn
		R = k
		goto ad
	}
	if k&65535 == 0 {
		goto r
	}
	cp = k
al:
	*(*uint16)(unsafe.Add(a, uint32(l0)+936)) = uint16(cp)
	goto d
am:
	r = q
	goto p
R:
	p = c2<<8 | c3
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	if bj == 0 {
		goto w
	}
	if base.B2i32(o == ar)&base.B2i32(p == bj) != 0 {
		goto w
	}
	Fn14959(m)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Fn14960(m, 8977694, 713, 8544585)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bk = 0
	Fn13931(m, l0, 47, 108, bk, bk)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	y = c
	goto c
w:
	da = Fn13996(m, l0, p, U, D, 0, b+16)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da == 0 {
		goto an
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	if bm != 0 {
		goto ao
	}
	bn = ar - o
	dh = Fn13996(m, l0, p, cU, cT, 1, 0)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		q = g
		goto s
	}
	dj = Fn13628(m, l0, p, 131076)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if dj == 0 {
		q = g
		goto s
	}
	bo = 772
	as = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+980))
	if bq == as {
		X = as
		goto x
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bp)+976))
	W = dl
	br = bq
ap:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(W+16))))
	if p != dm {
		goto aq
	}
	X = W
x:
	if X == 0 {
		goto ar
	}
	at = 0
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+116))
	dp = *(*int32)(unsafe.Add(a, uint32(do)+40))
	bt = X + dp&8
	au = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if au < at {
		E = at
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(bt)+24))
	if av < 0 {
		E = at
		goto k
	}
	if av != 0 {
		goto as
	}
	aw = 1
at:
	if au != 0 {
		goto au
	}
	ax = aw
av:
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+116))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+40)))
	if du&8 != 0 {
		E = ax
		goto k
	}
	E = ax
k:
	if E == 0 {
		q = g
		goto s
	}
	bw = 1
	*(*uint16)(unsafe.Add(a, uint32(f+g<<(uint(bw)%32)))) = uint16(p)
	bx = c + g*12
	eW = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(bx))) = eW
	dv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = dv
	q = g + bw
s:
	if bn == 0 {
		r = q
		goto p
	}
	if uint32(aq) < 15 {
		V = bn
		n = o + bh
		aq = aq + 1
		g = q
		goto Q
	}
	goto am
an:
	Fn14959(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	Fn14960(m, 8977694, 726, 8544585)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bl = 0
	Fn13931(m, l0, 47, 108, bl, bl)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	y = c
	goto c
ao:
	df = Fn13892(m, l0, bm, b+20)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == 0 {
		y = c
		goto c
	}
	goto d
aq:
	bs = br - 1
	if bs != 0 {
		W = W + 40
		br = bs
		goto ap
	}
	X = as
	goto x
ar:
	E = 0
	goto k
as:
	dq = Fn13973(m, l0, bo, av)
	a = m.M
	aw = base.B2i32(dq <= 0)
	goto at
au:
	bu = 0
	dr = Fn13973(m, l0, bo, au)
	a = m.M
	if bu <= dr {
		goto aw
	}
	bv = bu
ax:
	ax = bv
	goto av
aw:
	bv = aw
	goto ax
ay:
	al = a5
	goto f
r:
	a5 = 1
	cq = ay + a5
	eO = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(cq) < uint32(eO) {
		d = d + e<<(uint(a5)%32)
		ay = cq
		goto S
	}
	goto ay
T:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	if r == by {
		goto y
	}
	Y = 0
	az = Y
	bz = Y
	s = e
	F = Y
	G = Y
az:
	bA = 1
	aA = f + az<<(uint(bA)%32)
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	dB = Fn13996(m, l0, dA, d, e, bA, b+20)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB == 0 {
		I = s
		h = F
		t = G
		goto l
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	dE = Fn13628(m, l0, dD, 131076)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE == 0 {
		I = s
		h = F
		t = G
		goto l
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	bB = 772
	aB = 0
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+980))
	if bD == aB {
		aa = aB
		goto z
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bC)+976))
	Z = dH
	bE = bD
aA:
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(Z+16))))
	if dG != dI {
		goto aB
	}
	aa = Z
z:
	if aa == 0 {
		goto aC
	}
	aC = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+116))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+40))
	bG = aa + dL&8
	aD = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if aD < aC {
		H = aC
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	if aE < 0 {
		H = aC
		goto m
	}
	if aE != 0 {
		goto aD
	}
	aF = 1
aE:
	if aD != 0 {
		goto aF
	}
	aG = aF
aG:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+116))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+40)))
	if dQ&8 != 0 {
		H = aG
		goto m
	}
	H = aG
m:
	if H == 0 {
		I = s
		h = F
		t = G
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(s) <= uint32(aH) {
		I = s
		h = F
		t = G
		goto l
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(d+aH<<1))))
	I = aH
	h = dR
	t = az
l:
	bJ = bz + 1
	bK = bJ & 65535
	if uint32(bK) < uint32(r) {
		az = bK
		bz = bJ
		s = I
		F = h
		G = t
		goto az
	}
	if h&65535 == 0 {
		goto y
	}
	dS = Fn13892(m, l0, h&65535, c+t*12)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if dS != 0 {
		goto d
	}
	al = 0
	goto f
y:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	u = e
	bL = ab
	bM = ab
	J = ab
aH:
	bN = 1
	aI = U + bL<<(uint(bN)%32)
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	dV = Fn13996(m, l0, dU, d, e, bN, b+20)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV == 0 {
		L = u
		i = J
		goto n
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	dY = Fn13628(m, l0, dX, 131076)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	if dY == 0 {
		L = u
		i = J
		goto n
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	bO = 772
	aJ = 0
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+980))
	if bQ == aJ {
		ad = aJ
		goto A
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bP)+976))
	ac = d1
	bR = bQ
aI:
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(ac+16))))
	if d0 != d2 {
		goto aJ
	}
	ad = ac
A:
	if ad == 0 {
		goto aK
	}
	aK = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+116))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+40))
	bT = ad + d5&8
	aL = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	if aL < aK {
		K = aK
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(bT)+24))
	if aM < 0 {
		K = aK
		goto o
	}
	if aM != 0 {
		goto aL
	}
	aN = 1
aM:
	if aL != 0 {
		goto aN
	}
	aO = aN
aO:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+116))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+40)))
	if ea&8 != 0 {
		K = aO
		goto o
	}
	K = aO
o:
	if K == 0 {
		L = u
		i = J
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(u) <= uint32(aP) {
		L = u
		i = J
		goto n
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(d+aP<<1))))
	L = aP
	i = eb
n:
	bW = bM + 1
	bX = bW & 65535
	if uint32(bX) < uint32(D) {
		u = L
		bL = bX
		bM = bW
		J = i
		goto aH
	}
	if i&65535 != 0 {
		cp = i
		goto al
	}
	goto r
aB:
	bF = bE - 1
	if bF != 0 {
		Z = Z + 40
		bE = bF
		goto aA
	}
	aa = aB
	goto z
aC:
	H = 0
	goto m
aD:
	dM = Fn13973(m, l0, bB, aE)
	a = m.M
	aF = base.B2i32(dM <= 0)
	goto aE
aF:
	bH = 0
	dN = Fn13973(m, l0, bB, aD)
	a = m.M
	if bH <= dN {
		goto aP
	}
	bI = bH
aQ:
	aG = bI
	goto aG
aP:
	bI = aF
	goto aQ
aJ:
	bS = bR - 1
	if bS != 0 {
		ac = ac + 40
		bR = bS
		goto aI
	}
	ad = aJ
	goto A
aK:
	K = 0
	goto o
aL:
	d6 = Fn13973(m, l0, bO, aM)
	a = m.M
	aN = base.B2i32(d6 <= 0)
	goto aM
aN:
	bU = 0
	d7 = Fn13973(m, l0, bO, aL)
	a = m.M
	if bU <= d7 {
		goto aR
	}
	bV = bU
aS:
	aO = bV
	goto aO
aR:
	bV = aN
	goto aS
W:
	b6 = b5 - 1
	if b6 != 0 {
		af = af + 40
		b5 = b6
		goto V
	}
	ag = aR
	goto u
X:
	P = 0
	goto h
Y:
	eo = Fn13973(m, l0, b2, aU)
	a = m.M
	aV = base.B2i32(eo <= 0)
	goto Z
aa:
	b8 = 0
	ep = Fn13973(m, l0, b2, aT)
	a = m.M
	if b8 <= ep {
		goto aT
	}
	b9 = b8
aU:
	aW = b9
	goto ab
aT:
	b9 = aV
	goto aU
ac:
	eu = Fn13892(m, l0, j&65535, c+w*12)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu != 0 {
		goto d
	}
	al = 0
	goto f
af:
	cj = ci - 1
	if cj != 0 {
		aj = aj + 40
		ci = cj
		goto ae
	}
	ak = aY
	goto v
ag:
	S = 0
	goto j
ah:
	eI = Fn13973(m, l0, cf, a1)
	a = m.M
	a2 = base.B2i32(eI <= 0)
	goto ai
aj:
	cl = 0
	eJ = Fn13973(m, l0, cf, a0)
	a = m.M
	if cl <= eJ {
		goto aV
	}
	cm = cl
aW:
	a3 = cm
	goto ak
aV:
	cm = a2
	goto aW
}
func Fn13893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ar, b, B, g, as, at, C, d, au, av, h, aw, ax, r, ay, az int32
	var k, l, i, aA, aB, aC, aD, n, aE, D, aF, aG, aH, aI, E, aJ int32
	var F, aK, aL, aM, aN, G, aO, aP, aQ, aR, aS, aT, aU, H, aV, aW int32
	var aX, I, q, J, K, aY, L, aZ, N, a0, a1, O, P, a2, a3, Q int32
	var a4, R, a5, a6, a7, a8, a9, ba, s, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, t, bk, bl, S, u, f, e, T, U, v, w, bm, bn, o int32
	var V, W, X, x, bo, bp, y, bq, Y, br, p, bs, bt, bu, bv, bw int32
	var bx, by, z, bz, j, bA, bB, bC, bD, Z, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, aa, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ab int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, ac, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, ad, cD, ae, cE, cF, cG int32
	var cH, cI, af, cJ, cK, cL, cM, A, cN, cO, ag, cP, c int32
	var cQ, ah, cR, ai, cS, aj, cT, ak, cU, al, cV, am, cW, an, cX, ao int64
	var cY, ap, aq, cZ, c0 int64
	_ = bs
	ar = m.G0
	b = ar - 4416
	m.G0 = b
	B = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if as == 0 {
		c = B
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if at&8 == 0 {
		c = B
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 2 <= uint32(C) {
		goto j
	}
k:
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1021, 8842009)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	r = 0
	Fn13931(m, l0, 50, 159, r, r)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = r
b:
	m.G0 = b + 4416
	return c
l:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	l = d + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = l
	if 32 <= uint32(h) {
		goto m
	}
	Fn14959(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1030, 8842009)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	ag = 0
	Fn13931(m, l0, 50, 159, ag, ag)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	c = k
	goto b
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	h = au<<8 | av
	if h == C-2 {
		goto l
	}
	goto k
a:
	return 0
m:
	i = Fn15015(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+672))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	n = Fn15600(m, aB, aC, aD+452, 32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if n != 0 {
		goto n
	}
	D = 0
o:
	if D == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 32
	F = 0
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+672))
	aM = Fn15475(m, i, F, 9171683, aK, aL, n, F)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM <= 0 {
		goto h
	}
	G = h - 32
	aO = Fn15483(m, i, b+4336, b+28, l, G)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO <= 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aQ == 32 {
		goto q
	}
h:
	Fn15016(m, i)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn15598(m, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1058, 8842009)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	H = 0
	Fn13931(m, l0, 80, 786691, H, H)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	c = k
	goto b
n:
	D = i
	goto o
p:
	Fn15016(m, i)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15598(m, n)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1044, 8842009)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 80, 524294, E, E)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = k
	goto b
q:
	Fn15016(m, i)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn15598(m, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	I = 0
	q = I
	J = I
r:
	K = b + 4336 + q
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = G + l + q
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(K+N))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(L+N))))
	O = J | (aY ^ aZ) | (a0 ^ a1)
	P = q + 2
	if 32 != P {
		q = P
		J = O
		goto r
	}
	if O != 0 {
		goto s
	}
	R = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if a5|a6<<8 != R {
		c = R
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a7|a8<<8 != 772 {
		goto t
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if bc == bd|be<<8 {
		goto u
	}
v:
	Fn14959(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1111, 8842009)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	t = 0
	Fn13931(m, l0, 47, 186, t, t)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	c = t
	goto b
s:
	Fn14959(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1066, 8842009)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Q = 0
	Fn13931(m, l0, 47, 308, Q, Q)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = k
	goto b
t:
	Fn14959(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1090, 8842009)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	s = 0
	Fn13931(m, l0, 47, 116, s, s)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	c = s
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = h - 9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = d + 11
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	S = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if 8 <= uint32(S) {
		goto x
	}
	T = 0
y:
	if T == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if uint32(U) < 2 {
		goto e
	}
	v = U - 2
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	o = bm<<8 | bn
	if uint32(v) < uint32(o) {
		goto e
	}
	if o == v {
		goto e
	}
	V = v + (o ^ -1)
	W = w + 2
	X = W + o
	x = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if uint32(V) < uint32(x) {
		goto e
	}
	if V-x == 32 {
		goto z
	}
e:
	Fn14959(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1120, 8842009)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	y = 0
	Fn13931(m, l0, 50, 159, y, y)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	c = y
	goto b
u:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	bg = Fn13440(m, l0, d+8, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bf == bg {
		goto w
	}
	goto v
z:
	Y = 1
	br = m.G0
	p = br - 16
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	ao = 1000000000
	bs = Fn27713(m, 0, ao, p+8)
	a = m.M
	cY = *(*int64)(unsafe.Add(a, uint32(p)+8))
	ap = base.I64_div_u_s(cY, ao)
	m.G0 = p + 16
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ap) < uint64(aq) {
		c = Y
		goto b
	}
	if 600 < uint64(ap-aq) {
		c = Y
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+148))
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, bt, X+1, x)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto A
	}
	j = 0
	bA = Fn15874(m, b+4376, b+32, 4300)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto B
	}
	bF = Fn15882(m, b+4376, 2, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto c
	}
	bH = Fn15871(m, b+4376, 3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto c
	}
	bJ = Fn15882(m, b+4376, 771, 2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto c
	}
	bL = Fn15884(m, b+4376, 23326096, 32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+1948))
	bO = Fn15885(m, b+4376, l0+1916, bN, 1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+96))
	bT = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, bQ, b+4376, b+20)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == 0 {
		goto c
	}
	bV = Fn15882(m, b+4376, 0, 1)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		goto c
	}
	bX = Fn15871(m, b+4376, 2)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto C
	}
c:
	Fn15888(m, b+4376)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1160, 8842009)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	aa = 0
	Fn13931(m, l0, 80, 786691, aa, aa)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	c = j
	goto b
x:
	u = 8
	f = b + u
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	ah = cQ << 56
	*(*int64)(unsafe.Add(a, uint32(f))) = ah
	cR = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ai = cR<<48 | ah
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	cS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aj = cS<<40 | ai
	*(*int64)(unsafe.Add(a, uint32(f))) = aj
	cT = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	ak = cT<<32 | aj
	*(*int64)(unsafe.Add(a, uint32(f))) = ak
	cU = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	al = cU<<24 | ak
	*(*int64)(unsafe.Add(a, uint32(f))) = al
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	am = cV<<16 | al
	*(*int64)(unsafe.Add(a, uint32(f))) = am
	cW = int64(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	an = cW<<8 | am
	*(*int64)(unsafe.Add(a, uint32(f))) = an
	cX = int64(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = S - u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = e + u
	*(*int64)(unsafe.Add(a, uint32(f))) = an | cX
	T = 1
	goto y
A:
	Fn14959(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1136, 8842009)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	z = 0
	Fn13931(m, l0, 47, 308, z, z)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c = z
	goto b
B:
	Fn14959(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1146, 8842009)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Z = 0
	Fn13931(m, l0, 80, 786691, Z, Z)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c = j
	goto b
C:
	b3 = Fn15882(m, b+4376, 43, 2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		goto f
	}
	b5 = Fn15871(m, b+4376, 2)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		goto f
	}
	cZ = int64(*(*int32)(unsafe.Add(a, uint32(l0)+36)))
	b7 = Fn15882(m, b+4376, cZ, 2)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		goto f
	}
	b9 = Fn15872(m, b+4376)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 != 0 {
		goto D
	}
f:
	Fn15888(m, b+4376)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1168, 8842009)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ab = 0
	Fn13931(m, l0, 80, 786691, ab, ab)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	c = j
	goto b
D:
	if bl&255 == 0 {
		goto i
	}
	cf = Fn15882(m, b+4376, 51, 2)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf == 0 {
		goto g
	}
	ch = Fn15871(m, b+4376, 2)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ch == 0 {
		goto g
	}
	c0 = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+930)))
	cj = Fn15882(m, b+4376, c0, 2)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		goto g
	}
	cl = Fn15872(m, b+4376)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl != 0 {
		goto i
	}
g:
	Fn15888(m, b+4376)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1177, 8842009)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ac = 0
	Fn13931(m, l0, 80, 786691, ac, ac)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	c = j
	goto b
i:
	cr = Fn15882(m, b+4376, 44, 2)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto d
	}
	ct = Fn15871(m, b+4376, 2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		goto d
	}
	cv = Fn15885(m, b+4376, l, h, 2)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		goto d
	}
	cx = Fn15872(m, b+4376)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto d
	}
	cz = Fn15872(m, b+4376)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz == 0 {
		goto d
	}
	cB = Fn15872(m, b+4376)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		goto d
	}
	ad = b + 24
	if ad == 0 {
		goto E
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(ad))) = cD
	ae = 1
F:
	if ae == 0 {
		goto d
	}
	cE = Fn15880(m, b+4376)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto G
	}
d:
	Fn15888(m, b+4376)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	Fn14960(m, 8977694, 1190, 8842009)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	af = 0
	Fn13931(m, l0, 80, 786691, af, af)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	c = j
	goto b
G:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cL = Fn13997(m, l0, W, o, b+32, cK)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL == 0 {
		c = j
		goto b
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2248)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = A
	c = A
	goto b
E:
	ae = 0
	goto F
}
func Fn13958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, ap, aq, ar, as, at, D, au, h, av, i, aw, ax, ay, az, aA int32
	var E, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, l int32
	var F, G, aP, H, aQ, aR, aS, aT, aU, aV, aW, aX, aY, I, aZ, a0 int32
	var a1, n, a2, J, a3, a4, K, a5, a6, a7, a8, a9, o, ba, bb, bc int32
	var bd, L, be, bf, N, bg, O, bh, bi, P, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, p, Q, R, by, S, bz, bA int32
	var bB, bC, bD, bE, bF, q, j, bG, bH, bI, e, r, bJ, bK, bL, bM int32
	var bN, T, bO, bP, U, bQ, bR, bS, s, bT, V, bU, bV, W, bW, bX int32
	var bY, bZ, b0, t, b1, X, b2, b3, u, b4, b5, b6, b7, v, b8, b9 int32
	var ca, cb, Y, cc, cd, Z, ce, cf, b, cg, c, aa, ab, ac, ch, ad int32
	var ci, ae, cj, ck, w, cl, cm, cn, co, cp, cq, cr, cs, ct, af, cu int32
	var ag, cv, f, cw, k, cx, cy, ah, cz, cA, ai, x, cB, cC, cD, aj int32
	var cE, cF, cG, cH, cI, y, ak, cJ, cK, z, cL, g, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, A, cX, cY, al, cZ, c0, am, c1, c2 int32
	var an, c3, c4, ao, c5, d, B, c6 int32
	_, _, _, _, _, _, _, _, _ = aD, aK, aR, aU, bm, bt, bA, bD, cx
	C = 0
	ap = m.G0
	m.G0 = ap - 32
	aq = m.G0
	if aq < C {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch ar - 4 {
	case 0, 1:
		goto u
	default:
	case 4, 39:
		goto v
	}
	Fn14959(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14960(m, 8975438, 1159, 8847290)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = 0
	Fn13931(m, l0, 80, 786691, D, D)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = 0
j:
	c6 = m.G0
	m.G0 = c6 + 32
	return B
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cg = m.G0
	c = cg - 16
	m.G0 = c
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	switch l1 - 4 {
	case 0:
		goto w
	case 1:
		goto e
	default:
	}
	Fn14959(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4223, 8793309)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	ao = 0
	Fn13931(m, l0, 80, 786691, ao, ao)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	d = C
d:
	m.G0 = c + 16
	B = d
	goto j
u:
	h = 0
	av = m.G0
	i = av - 16
	m.G0 = i
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2282)))
	if aw == 2 {
		goto x
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bl == 8 {
		goto y
	}
z:
	bm = Fn14963(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+676))
	bq = Fn13409(m, l0, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq <= 0 {
		goto A
	}
	bA = Fn14964(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bC != 8 {
		goto k
	}
	b = 4
b:
	m.G0 = i + 16
	B = b
	goto j
a:
	return 0
c:
	b = 2
	goto b
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+668))
	if ay == 0 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aC == 8 {
		goto C
	}
D:
	aD = Fn14963(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+668))
	aH = Fn13407(m, l0, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH <= 0 {
		goto E
	}
	aR = Fn14964(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aT != 8 {
		goto l
	}
	b = 4
	goto b
B:
	Fn14959(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn14960(m, 8975438, 2308, 8720134)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	Fn13931(m, l0, 47, 350, E, E)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	b = h
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	goto D
l:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+668))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = Fn13424(m, aX, i+12, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if I == 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+116))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+40)))
	if a4&8 != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K < 772 {
		goto m
	}
	if K != 65536 {
		goto n
	}
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if a6&a7 != 0 {
		goto n
	}
	Fn14959(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn14960(m, 8975438, 2342, 8720134)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	o = 0
	Fn13931(m, l0, 47, 351, o, o)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b = o
	goto b
G:
	aU = Fn14964(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto l
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	if aJ == 0 {
		goto G
	}
	aK = Fn14966(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn14960(m, 8975438, 2320, 8720134)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	l = 23326124
H:
	F = l + 8
	G = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if G == 0 {
		goto I
	}
	if aO != G {
		l = F
		goto H
	}
I:
	aP = *(*int32)(unsafe.Add(a, uint32(F)))
	H = 0
	Fn13931(m, l0, aP, 134, H, H)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b = h
	goto b
F:
	Fn14959(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn14960(m, 8975438, 2331, 8720134)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 47, 247, n, n)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b = n
	goto b
n:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+672))
	Fn17028(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(L)+672)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(L)+676))
	Fn16460(m, be, 219)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(N)+676)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	*(*int32)(unsafe.Add(a, uint32(N)+680)) = bg
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(O)+116))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+40)))
	if bi&8 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P < 772 {
		goto c
	}
	if P == 65536 {
		goto c
	}
	bj = Fn13530(m, l0, l0+1788, 64, l0+1852)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj != 0 {
		goto c
	}
	b = 0
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	goto z
k:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	q = *(*int32)(unsafe.Add(a, uint32(bF)+676))
	j = 0
	if q == j {
		e = j
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if bG <= j {
		e = j
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+0)))
	e = bI
o:
	r = Fn16834(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if r != 0 {
		goto J
	}
K:
	Fn14959(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn14960(m, 8975438, 2515, 8793373)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	T = 0
	Fn13931(m, l0, 80, 239, T, T)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	b = h
	goto b
L:
	bD = Fn14964(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto k
A:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	if bs == 0 {
		goto L
	}
	bt = Fn14966(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn14960(m, 8975438, 2498, 8793373)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	p = 23326124
M:
	Q = p + 8
	R = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if R == 0 {
		goto N
	}
	if bx != R {
		p = Q
		goto M
	}
N:
	by = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = 0
	Fn13931(m, l0, by, 134, S, S)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	b = h
	goto b
O:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = Fn13424(m, r, i+8, bP)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if U == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(V)+116))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+40)))
	if bV&8 != 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W < 772 {
		goto p
	}
	if W != 65536 {
		goto q
	}
p:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if bX&bY != 0 {
		goto q
	}
	Fn14959(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn14960(m, 8975438, 2532, 8793373)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	t = 0
	Fn13931(m, l0, 47, 383, t, t)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b = t
	goto b
J:
	bK = Fn15597(m, r)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto O
	}
	goto K
P:
	Fn14959(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn14960(m, 8975438, 2522, 8793373)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	s = 0
	Fn13931(m, l0, 47, 247, s, s)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	b = s
	goto b
q:
	X = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = X + 1
	if base.B2i32(0 < X) == 0 {
		goto Q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+672))
	Fn17028(m, b6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(v)+672)) = e
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	*(*int32)(unsafe.Add(a, uint32(v)+680)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+668))
	Fn15598(m, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(cb)+668)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(Y)+116))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+40)))
	if cd&8 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z < 772 {
		goto c
	}
	if Z == 65536 {
		goto c
	}
	ce = Fn13530(m, l0, l0+1788, 64, l0+1852)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto c
	}
	b = 0
	goto b
Q:
	Fn14959(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn14960(m, 8975438, 2538, 8793373)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	u = 0
	Fn13931(m, l0, 80, 786691, u, u)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b = u
	goto b
e:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(cu)+132))
	if ag == 0 {
		goto R
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, cv, c+12, c+8)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if f < 0 {
		goto S
	}
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = k
	cx = base.B2i32(f != k)
	if f != k {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cy == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah == 0 {
		goto g
	}
	cz = Fn13571(m, l0, ah)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 0 {
		goto T
	}
U:
	g = 0
f:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn17028(m, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15598(m, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	cQ = Fn13672(m, l0, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	if cS == 0 {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	if cU&196609 == 0 {
		goto r
	}
	cV = Fn13665(m, l0, -2)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV != 0 {
		goto r
	}
h:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2260)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = 2
	cX = Fn13359(m, l0, A)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == 0 {
		d = A
		goto d
	}
r:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(al)+116))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+40)))
	if c0&8 != 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am < 772 {
		goto i
	}
	if am == 65536 {
		goto i
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2012)))
	if c1&1 == 0 {
		goto V
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+2260)) = 0
V:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if c2 == 4 {
		goto W
	}
	an = 2
X:
	d = an
	goto d
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	if ac != 0 {
		goto Y
	}
Z:
	cm = Fn13672(m, l0, 0)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	if co == 0 {
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+16))
	if cq&196609 != 0 {
		goto aa
	}
ab:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if ct == 4 {
		goto ac
	}
	af = 2
ad:
	d = af
	goto d
Y:
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l0, ch)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if ad < 0 {
		goto ae
	}
	if ad == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	goto Z
ae:
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ae
	d = ae
	goto d
af:
	Fn14959(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4164, 8793309)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	w = 0
	Fn13931(m, l0, 80, 234, w, w)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = w
	goto d
aa:
	cr = Fn13665(m, l0, -2)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto e
	}
	goto ab
ac:
	af = 1
	goto ad
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	g = 0
	goto f
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 4
	d = 5
	goto d
g:
	if f != k {
		g = f
		goto f
	}
	Fn14959(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn14960(m, 8975438, 4198, 8793309)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 20, 106, z, z)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	g = z
	goto f
T:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = 0
	if l0 == x {
		y = x
		goto s
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cB != 0 {
		y = x
		goto s
	}
	if ai == 0 {
		goto ag
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cH = Fn13573(m, cF, ai, cG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	y = cH
s:
	ak = y
ah:
	if ak != 0 {
		g = 1
		goto f
	}
	goto U
ag:
	Fn14959(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn14960(m, 8987616, 163, 8410960)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aj = 0
	Fn14961(m, 20, 786690, aj, aj)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ak = 0
	goto ah
W:
	an = 1
	goto X
}
func Fn14728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, T, aK, aL, aM, U, aN, aO, aP, aQ, V, aR, i, aS, W, x int32
	var aT, aU, X, aV, aW, aX, Y, aY, aZ, f, e, a0, a1, a2, F, a3 int32
	var d, g, v, a4, a5, a6, a7, a8, Z, aa, a9, ba, bb, ab, bc, bd int32
	var w, be, bf, bg, ac, bh, bi, G, bj, bk, bl, bm, ad, bn, bo, ae int32
	var bp, bq, br, af, bs, bt, l, bu, bv, bw, ag, bx, by, bz, bA, A int32
	var bB, bC, bD, bE, bF, bG, bH, ah, y, B, bI, bJ, ai, bK, bL, aj int32
	var bM, bN, bO, ak, bP, bQ, bR, bS, H, bT, bU, bV, bW, al, bX, bY int32
	var am, bZ, b0, b1, b2, I, b3, b4, b5, an, b6, b7, ao, b8, b9, ca int32
	var ap, cb, cc, cd, ce, aq, cf, cg, ch, ci, cj, ck, cl, J, cm, C int32
	var n, cn, co, K, z, cp, h, cq, ar, cr, cs, ct, cu, o, j, cv int32
	var k, cw, as, cx, at, cy, au, D, av, cz, cA, cB, cC, cD, cE, L int32
	var cF, N, cG, O, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aw int32
	var cS, ax, cT, ay, P, cU, cV, cW, az, cX, cY, aA, aB, aC, cZ, aD int32
	var aE, aF, c0, p, q, r, s, t, c1, c2, aG, c3, Q, R, S, c4 int32
	var c5, c6, c7, b, c, c8, c9, aH, da, aI, db, E, dc, aJ int32
	u = 0
	if l1 == u {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aO {
	case 0:
		goto o
	case 1:
		goto p
	default:
		i = l1
	}
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aS == 1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	aZ = m.G0
	f = aZ - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	e = Fn14131(m, 23369096)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	d = 524304
	g = 396
	if l0 == 0 {
		b = g
		c = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v == 0 {
		b = g
		c = d
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn14046(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Fn14156(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	aa = Fn16067(m, Z)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa == 0 {
		goto s
	}
	switch Z - 406 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	Fn14959(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn14960(m, 8988728, 290, 8892115)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aq = 0
	Fn14961(m, 16, 131, aq, aq)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	Fn14339(m, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	b = g
	c = d
b:
	Fn14959(m)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	Fn14960(m, 8988728, b, 8516302)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aH = 0
	Fn14961(m, 16, c, aH, aH)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	aI = e
v:
	Fn14126(m, aI, 23369096)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	E = 0
h:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	if E != 0 {
		aJ = i
		goto w
	}
i:
	Fn14126(m, i, 23369256)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	aJ = 0
w:
	return aJ
n:
	T = Fn14131(m, 23369256)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if T != 0 {
		i = T
		goto d
	}
	Fn14959(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14960(m, 8988728, 466, 8516241)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 16, 524301, U, U)
	a = m.M
	aN = m.ExcPending
	if aN == 0 {
		return 0
	}
a:
	return 0
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V == 0 {
		i = l1
		goto d
	}
	Fn14126(m, V, 23369096)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	i = l1
	goto d
o:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn14046(m, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	i = l1
	goto d
q:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto i
	}
	x = Fn16067(m, W)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if x != 0 {
		goto x
	}
y:
	Fn14046(m, x)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn14960(m, 8988728, 487, 8516241)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Y = 0
	Fn14961(m, 16, 167, Y, Y)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	return i
x:
	if x == 0 {
		goto A
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	X = aU
B:
	if X != 0 {
		goto z
	}
	goto y
A:
	X = 0
	goto B
r:
	Fn14959(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn14960(m, 8988728, 385, 8516302)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 16, 524301, F, F)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aI = F
	goto v
s:
	Fn14959(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn14960(m, 8988728, 194, 8892115)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 16, 524296, ab, ab)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn14339(m, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	b = g
	c = d
	goto b
f:
	Fn14339(m, J)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	C = 402
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n == 0 {
		b = C
		c = d
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)))
	if cn == 0 {
		b = C
		c = d
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if co == 0 {
		b = C
		c = d
		goto b
	}
	K = 524291
	z = Fn14340(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if z == 0 {
		goto j
	}
	h = Fn14340(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	ar = 0
	cr = Fn14800(m, l0, ar, z, h, ar)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	if cr == 0 {
		goto C
	}
	ct = Fn14801(m, l0)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	o = base.I32_div_s(ct+7, int32(8))
	j = Fn15838(m, o, 8988728, 328)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if j == 0 {
		goto D
	}
	k = Fn15838(m, o, 8988728, 329)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if k == 0 {
		goto E
	}
	as = 333
	if o < 0 {
		goto F
	}
	cx = Fn14352(m, z, j, o, 0, 1)
	a = m.M
	at = cx
G:
	if at < 0 {
		p = h
		q = as
		r = j
		s = k
		t = K
		goto c
	}
	if o < 0 {
		goto H
	}
	cy = Fn14352(m, h, k, o, 0, 1)
	a = m.M
	au = cy
I:
	if au < 0 {
		p = h
		q = as
		r = j
		s = k
		t = K
		goto c
	}
	D = 524301
	av = 340
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	cA = Fn14081(m, cz, j, o)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		p = h
		q = av
		r = j
		s = k
		t = D
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cD = Fn14081(m, cC, k, o)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD == 0 {
		p = h
		q = av
		r = j
		s = k
		t = D
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if cF != 0 {
		goto J
	}
	Fn14084(m, L)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
K:
	Fn15841(m, j, 8988728, 365)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	Fn15841(m, k, 8988728, 366)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Fn14339(m, z)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn14339(m, h)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aw == 0 {
		goto L
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ax = Fn14826(m, l0, aw, cS, f, 0)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if ax <= 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ay != 0 {
		az = ay
		goto k
	}
	P = Fn14086(m, 4)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	if P != 0 {
		az = P
		goto k
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn15841(m, cV, 8988728, 420)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	b = 421
	c = 524301
	goto b
l:
	J = 0
	goto f
N:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(I))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = cl
	goto l
u:
	l = Fn14131(m, 23369452)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	if l == 0 {
		goto O
	}
	bz = Fn14801(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bz
	A = 0
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if bC != 407 {
		y = A
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bD == 0 {
		y = A
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bE == 0 {
		y = A
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bF == 0 {
		goto P
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bG == 0 {
		y = A
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if bH != 0 {
		goto Q
	}
	ah = 683
R:
	y = ah
e:
	B = y
S:
	if B == 0 {
		goto T
	}
	aj = Fn16067(m, B)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	if aj == 0 {
		goto U
	}
	switch B - 682 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	ao = Fn14131(m, 23328288)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ao
	if ao != 0 {
		J = 0
		goto f
	}
	Fn14959(m)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn14960(m, 8988728, 283, 8892115)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ap = 0
	Fn14961(m, 16, 524301, ap, ap)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	Fn14339(m, 0)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	b = g
	c = d
	goto b
t:
	w = Fn14340(m)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if w == 0 {
		goto X
	}
	G = 0
	bj = Fn14800(m, l0, w, G, G, G)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto Y
	}
	ae = Fn14034(m, w, 0)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ae
	if ae != 0 {
		J = w
		goto f
	}
	Fn14959(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn14960(m, 8988728, 211, 8892115)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	af = 0
	Fn14961(m, 16, 524301, af, af)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn14339(m, w)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	b = g
	c = d
	goto b
X:
	Fn14959(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn14960(m, 8988728, 200, 8892115)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ac = 0
	Fn14961(m, 16, 524291, ac, ac)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn14339(m, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	b = g
	c = d
	goto b
Y:
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8988728, 205, 8892115)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ad = 0
	Fn14961(m, 16, 524304, ad, ad)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn14339(m, w)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	b = g
	c = d
	goto b
O:
	Fn14959(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn14960(m, 8988728, 229, 8892115)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	ag = 0
	Fn14961(m, 16, 524301, ag, ag)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14339(m, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	b = g
	c = d
	goto b
P:
	B = 682
	goto S
Q:
	ah = 0
	goto R
T:
	Fn14959(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn14960(m, 8988728, 238, 8892115)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 16, 524304, ai, ai)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn14339(m, 0)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	b = g
	c = d
	goto b
U:
	Fn14959(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn14960(m, 8988728, 243, 8892115)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	ak = 0
	Fn14961(m, 16, 524296, ak, ak)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn14339(m, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	b = g
	c = d
	goto b
W:
	b1 = Fn14817(m, l0, f+12, f+8, f+4)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 != 0 {
		goto Z
	}
aa:
	Fn14339(m, 0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b = g
	c = d
	goto b
V:
	bR = Fn14816(m, l0, f+12)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto ab
	}
ac:
	Fn14339(m, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b = g
	c = d
	goto b
ab:
	H = Fn14086(m, 2)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = H
	if H != 0 {
		goto ad
	}
	al = 255
ae:
	Fn14959(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn14960(m, 8988728, al, 8892115)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	am = 0
	Fn14961(m, 16, 524301, am, am)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto ac
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bV = Fn14032(m, H, bU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto l
	}
	al = 259
	goto ae
Z:
	I = Fn14131(m, 23369356)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = I
	if I != 0 {
		goto N
	}
	Fn14959(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn14960(m, 8988728, 270, 8892115)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	an = 0
	Fn14961(m, 16, 524301, an, an)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto aa
g:
	Fn15841(m, R, 8988728, 365)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn15841(m, S, 8988728, 366)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	Fn14339(m, z)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Fn14339(m, Q)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	b = C
	c = d
	goto b
c:
	Fn14959(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn14960(m, 8988728, q, 8774893)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aG = 0
	Fn14961(m, 16, t, aG, aG)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Q = p
	R = r
	S = s
	goto g
j:
	p = 0
	q = 312
	r = u
	s = u
	t = K
	goto c
C:
	p = h
	q = 318
	r = u
	s = u
	t = 524304
	goto c
D:
	Q = h
	R = 0
	S = u
	goto g
E:
	Q = h
	R = j
	S = 0
	goto g
F:
	at = -1
	goto G
H:
	au = -1
	goto I
J:
	if L != 0 {
		O = L
		goto m
	}
	N = Fn14086(m, 3)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	if N != 0 {
		O = N
		goto m
	}
	p = h
	q = 348
	r = j
	s = k
	t = D
	goto c
m:
	cH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0 | cH&-16 | 8
	cI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cL = Fn14081(m, cI, cJ, cK)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto K
	}
	p = h
	q = 354
	r = j
	s = k
	t = D
	goto c
L:
	b = 408
	c = 113
	goto b
M:
	b = 416
	c = d
	goto b
k:
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn14085(m, az, cX, ax)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aA == 0 {
		goto af
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aC = Fn14034(m, aA, aB)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	if aC == 0 {
		goto ag
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aD == 0 {
		E = e
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aF = Fn14034(m, aD, aE)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aF
	if aF != 0 {
		E = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aE
	b = 445
	c = 524301
	goto b
af:
	b = 429
	c = d
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	b = 435
	c = 524301
	goto b
}
func Fn17184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, bL, b, e, bM, Q, bN, bO, bP, bQ, ay, c, R, az, S, T int32
	var U, V, W, bR, bS, aA, j, aB, X, aC, aD, Y, aE, aF, aG, aH int32
	var bT, bU, z, k, A, f, aI, aJ, Z, aK, B, aL, bV, l, aM, bW int32
	var bX, aa, aN, aO, ab, C, n, o, ac, D, aP, bY, E, aQ, bZ, b0 int32
	var ad, p, ae, aR, aS, b1, b2, aT, af, aU, aV, g, aW, aX, b3, aY int32
	var b4, aZ, a0, a1, b5, b6, a2, F, a3, G, ag, b7, b8, a4, q, a5 int32
	var a6, b9, ca, ah, cb, cc, cd, ce, a7, d, ai, a8, aj, ak, al, am int32
	var an, a9, cf, cg, r, ba, bb, ao, bc, ap, bd, be, bf, bg, ch, ci int32
	var H, s, I, h, bh, bi, J, bj, aq, bk, cj, ck, cl, t, bl, ar int32
	var bm, bn, as, u, v, K, at, L, cm, cn, bo, co, N, bp, au, w int32
	var av, bq, br, cp, cq, bs, aw, bt, bu, i, bv, bw, bx, by, bz, cr int32
	var cs, bA, bB, ct, cu, O, bC, P, ax, bD, cv, cw, x, bE, bF, cx int32
	var cy, y, cz int32
	var cA, bG, cB, cC, bH, cD, bI, cE, cF, bJ int64
	bK = m.G0
	m.G0 = bK - 32
	bL = m.G0
	if bL < 0 {
		goto h
	}
	b = l0 + 208
	e = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if bM&1 != 0 {
		goto i
	}
	if e != 0 {
		goto j
	}
	cx = Fn17181(m, b, l1, l3, l2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	if cx == 0 {
		goto b
	}
	y = 0
c:
	cz = m.G0
	m.G0 = cz + 32
	return y
h:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = 1
	goto c
i:
	if e != 0 {
		goto k
	}
	b9 = Fn17180(m, b, l1, l3, l2)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		goto b
	}
	y = 0
	goto c
k:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bG = cA + base.I64_extend_i32_u(l2)
	if uint64(bG) <= 68719476704 {
		goto l
	}
	a6 = -1
m:
	if a6 == 0 {
		goto b
	}
	y = 0
	goto c
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bN = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if bN == 0 {
		goto n
	}
	if l2 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 0
	cB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = cC
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	c = 16
p:
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = c & 15
	if az != 0 {
		goto q
	}
	if uint32(l2) < 16 {
		z = l1
		k = l2
		A = l3
		f = c
		goto f
	}
	if c == 0 {
		z = l1
		k = l2
		A = l3
		f = c
		goto f
	}
	aE = l1
	aF = l2
	aG = l3
	aH = c
r:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[bT].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, l0+588, aH)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	z = aE
	k = aF
	A = aG
	f = 0
f:
	aI = 8
	aJ = int32(uint32((R^base.I32_rotr(R, int32(16)))&-16711936)>>(uint(aI)%32)) ^ base.I32_rotr(R, aI)
	if 3072 <= uint32(k) {
		goto s
	}
	C = z
	n = k
	o = A
	ac = aJ
t:
	D = n & 4080
	if D != 0 {
		goto u
	}
	ad = C
	p = n
	ae = o
	aR = ac
v:
	if p == 0 {
		q = f
		goto d
	}
	aS = l0 + 224
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	m.T0[b1].(func(*base.Module, int32, int32, int32))(m, b, aS, Q)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aT = 1
	af = aR + aT
	aU = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((af^base.I32_rotr(af, int32(16)))&-16711936)>>(uint(aU)%32)) ^ base.I32_rotr(af, aU)
	aV = 0
	if p != aT {
		goto w
	}
	G = aV
	ag = f
x:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(G+aS))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+G))))
	a4 = b7 ^ b8
	*(*uint8)(unsafe.Add(a, uint32(ae+G))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(l0+588+ag))) = uint8(a4)
	q = ag + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = q
	a5 = 0
y:
	a6 = a5
	goto m
n:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+364))
	c = bO
	goto p
o:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.T0[bP].(func(*base.Module, int32, int32))(m, b - -64, l0+304)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		ay = 0
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = ay
		a5 = ay
		goto y
	}
a:
	return 0
q:
	if l2 == 0 {
		q = c
		goto d
	}
	S = l2
	T = l1
	U = l3
	V = az
	W = c
z:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(V+(l0+224)))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aA = bR ^ bS
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aA)
	*(*uint8)(unsafe.Add(a, uint32(W+(l0+588)))) = uint8(aA)
	j = 1
	aB = S - j
	X = W + j
	aC = U + j
	aD = T + j
	Y = (V + j) & 15
	if Y == 0 {
		goto A
	}
	if S != 1 {
		S = aB
		T = aD
		U = aC
		V = Y
		W = X
		goto z
	}
A:
	if Y == 0 {
		aE = aD
		aF = aB
		aG = aC
		aH = X
		goto r
	}
	q = X
	goto d
s:
	Z = z
	aK = k
	B = A
	aL = aJ
B:
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32))(m, Z, B, 192, Q, b)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	l = aL + 192
	aM = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(aM)%32)) ^ base.I32_rotr(l, aM)
	bW = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[bW].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, B, 3072)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aa = 3072
	aN = Z + aa
	aO = B + aa
	ab = aK - aa
	if 3071 < uint32(ab) {
		Z = aN
		aK = ab
		B = aO
		aL = l
		goto B
	}
	C = aN
	n = ab
	o = aO
	ac = l
	goto t
u:
	aP = int32(uint32(n) >> 4)
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32))(m, C, o, aP, Q, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	E = ac + aP
	aQ = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((E^base.I32_rotr(E, int32(16)))&-16711936)>>(uint(aQ)%32)) ^ base.I32_rotr(E, aQ)
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[bZ].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, o, D)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ad = D + C
	p = n & 15
	ae = D + o
	aR = E
	goto v
w:
	g = aV
C:
	aW = ae + g
	aX = b + g
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	aY = ad + g
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	aZ = b3 ^ b4
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(aZ)
	a0 = g + (b + f)
	*(*uint8)(unsafe.Add(a, uint32(a0+380))) = uint8(aZ)
	a1 = 1
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aX+17))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+a1))))
	a2 = b5 ^ b6
	*(*uint8)(unsafe.Add(a, uint32(aW+a1))) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(a0+381))) = uint8(a2)
	F = g + 2
	if p&-2 != F {
		g = F
		goto C
	}
	a3 = F + f
	if p&1 == 0 {
		q = a3
		goto d
	}
	G = F
	ag = a3
	goto x
j:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bI = cD + base.I64_extend_i32_u(l2)
	if uint64(bI) <= 68719476704 {
		goto D
	}
	bF = -1
E:
	if bF == 0 {
		goto b
	}
	y = 0
	goto c
D:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	cb = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if cb == 0 {
		goto F
	}
	if l2 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 0
	cE = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = cF
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	d = 16
H:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a8 = d & 15
	if a8 != 0 {
		goto I
	}
	if uint32(l2) < 16 {
		H = l1
		s = l2
		I = l3
		h = d
		goto g
	}
	if d == 0 {
		H = l1
		s = l2
		I = l3
		h = d
		goto g
	}
	bd = l1
	be = l2
	bf = l3
	bg = d
J:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[ch].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, l0+588, bg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	H = bd
	s = be
	I = bf
	h = 0
g:
	bh = 8
	bi = int32(uint32((ai^base.I32_rotr(ai, int32(16)))&-16711936)>>(uint(bh)%32)) ^ base.I32_rotr(ai, bh)
	if 3072 <= uint32(s) {
		goto K
	}
	u = H
	v = s
	K = I
	at = bi
L:
	L = v & 4080
	if L != 0 {
		goto M
	}
	au = u
	w = v
	av = K
	bq = at
N:
	if w == 0 {
		x = h
		goto e
	}
	br = l0 + 224
	cp = *(*int32)(unsafe.Add(a, uint32(b)+372))
	m.T0[cp].(func(*base.Module, int32, int32, int32))(m, b, br, ah)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bs = 1
	aw = bq + bs
	bt = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((aw^base.I32_rotr(aw, int32(16)))&-16711936)>>(uint(bt)%32)) ^ base.I32_rotr(aw, bt)
	bu = 0
	if w != bs {
		goto O
	}
	P = bu
	ax = h
P:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(au+P))))
	*(*uint8)(unsafe.Add(a, uint32(l0+588+ax))) = uint8(bD)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(P+br))))
	cw = bD ^ cv
	*(*uint8)(unsafe.Add(a, uint32(av+P))) = uint8(cw)
	x = ax + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = x
	bE = 0
Q:
	bF = bE
	goto E
F:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+364))
	d = cc
	goto H
G:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+360))
	m.T0[cd].(func(*base.Module, int32, int32))(m, b - -64, l0+304)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = a7
	bE = a7
	goto Q
I:
	if l2 == 0 {
		x = d
		goto e
	}
	aj = l2
	ak = l1
	al = l3
	am = a8
	an = d
R:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(an+(l0+588)))) = uint8(a9)
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(am+(l0+224)))))
	cg = a9 ^ cf
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cg)
	r = 1
	ba = aj - r
	bb = al + r
	ao = an + r
	bc = ak + r
	ap = (am + r) & 15
	if ap == 0 {
		goto S
	}
	if aj != 1 {
		aj = ba
		ak = bc
		al = bb
		am = ap
		an = ao
		goto R
	}
S:
	if ap == 0 {
		bd = bc
		be = ba
		bf = bb
		bg = ao
		goto J
	}
	x = ao
	goto e
K:
	J = H
	bj = s
	aq = I
	bk = bi
T:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[cj].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, J, 3072)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32))(m, J, aq, 192, ah, b)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	t = bk + 192
	bl = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((t^base.I32_rotr(t, int32(16)))&-16711936)>>(uint(bl)%32)) ^ base.I32_rotr(t, bl)
	ar = 3072
	bm = J + ar
	bn = aq + ar
	as = bj - ar
	if 3071 < uint32(as) {
		J = bm
		bj = as
		aq = bn
		bk = t
		goto T
	}
	u = bm
	v = as
	K = bn
	at = t
	goto L
M:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+356))
	m.T0[cm].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, l0+304, u, L)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	bo = int32(uint32(v) >> 4)
	m.T0[e].(func(*base.Module, int32, int32, int32, int32, int32))(m, u, K, bo, ah, b)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	N = at + bo
	bp = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((N^base.I32_rotr(N, int32(16)))&-16711936)>>(uint(bp)%32)) ^ base.I32_rotr(N, bp)
	au = L + u
	w = v & 15
	av = L + K
	bq = N
	goto N
O:
	i = bu
U:
	bv = i + (b + h)
	bw = au + i
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(bv+380))) = uint8(bx)
	by = av + i
	bz = b + i
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bz+16))))
	cs = bx ^ cr
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(cs)
	bA = 1
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bw+bA))))
	*(*uint8)(unsafe.Add(a, uint32(bv+381))) = uint8(bB)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bz+17))))
	cu = bB ^ ct
	*(*uint8)(unsafe.Add(a, uint32(by+bA))) = uint8(cu)
	O = i + 2
	if w&-2 != O {
		i = O
		goto U
	}
	bC = O + h
	if w&1 == 0 {
		x = bC
		goto e
	}
	P = O
	ax = bC
	goto P
}
func Fn20471(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, o, f, e, b, W, p, q, aU, aV, aW, X, aX, aY, Y, z int32
	var aZ, a0, a1, a2, a3, d, a4, Z, aa, A, ab, ac, a5, g, ad, a6 int32
	var ae, a7, a8, B, a9, ba, bb, bc, bd, be, bf, bg, c, h, bh, bi int32
	var bj, bk, af, C, bl, bm, bn, ag, bo, i, D, bp, E, bq, br, bs int32
	var r, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, j, bQ, s, bR, ah, bS, bT, bU int32
	var t, ai, F, bV, bW, bX, bY, aj, bZ, G, b0, b1, b2, b3, k, ak int32
	var b4, H, al, am, I, an, ao, ap, J, K, aq, ar, b5, b6, as, at int32
	var au, av, aw, ax, ay, u, b7, b8, L, N, O, az, b9, ca, aA, aB int32
	var P, Q, R, cb, cc, cd, v, aC, S, l, ce, cf, T, U, w, V int32
	var aD, aE, aF, cg, aG, x, aH, ch, ci, aI, aJ, aK, aL, aM, cj, ck int32
	var cl, cm, cn, co, aN, cp, cq, cr, cs, ct, cu, aO, cv, aP, cw, aQ int32
	var aR, n, cx, aS int32
	var aT int64
	_, _, _, _, _ = bm, bq, bJ, bL, b1
	y = 0
	o = m.G0
	f = o + -64
	m.G0 = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if e == y {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	if W != 0 {
		goto k
	}
l:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = X
	aX = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if aX <= X {
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+181)))
	if aY == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	H = *(*int32)(unsafe.Add(a, uint32(b4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if al == 0 {
		goto n
	}
	am = al
	I = H + 1
	an = y
o:
	ao = (an + am&223) * -1640531535
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ap != 0 {
		am = ap
		I = I + 1
		an = ao
		goto o
	}
	J = ao
p:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if ar != 0 {
		goto q
	}
	at = b + 392
	au = b + 396
r:
	av = 25702500
	aw = *(*int32)(unsafe.Add(a, uint32(at)))
	if aw == 0 {
		P = av
		goto f
	}
	ax = au
	ay = aw
s:
	u = *(*int32)(unsafe.Add(a, uint32(ax)))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if J != b7 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	L = b8
	N = H
t:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if O == az {
		goto u
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[61]))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[61]))))
	if b9 != ca {
		goto g
	}
v:
	aA = 1
	L = L + aA
	N = N + aA
	goto t
b:
	m.G0 = f - -64
	return
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	q = Fn19876(m, b, base.I64_extend_i32_s(p)+1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if q != 0 {
		goto w
	}
x:
	Fn20056(m, l0, e, q)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		goto l
	}
a:
	return
w:
	if p != 0 {
		goto y
	}
z:
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(p+q))) = uint8(aV)
	goto x
y:
	base.MemoryCopy(m, q, W, p)
	goto z
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if Y != 0 {
		goto A
	}
	z = l0
B:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(z)+27)))
	a0 = aZ | 2
	*(*uint16)(unsafe.Add(a, uint32(z)+27)) = uint16(a0)
	if l1 != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = l0 + 172
	d = Fn20047(m, b, 9029959, o+-16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if aa == 0 {
		goto E
	}
	A = Z + 12
	ab = -1
F:
	ac = ab + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a5 != aa {
		A = A + 16
		ab = ac
		goto F
	}
	g = ac
G:
	ad = g << 4
	a6 = *(*int32)(unsafe.Add(a, uint32(Z+ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	*(*int32)(unsafe.Add(a, uint32(o+-32))) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a6
	Fn20495(m, l0, 8952847, o+-48)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		goto H
	}
	c = B
	h = B
I:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+ad)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	af = bk + 1
	C = *(*int32)(unsafe.Add(a, uint32(h)+108))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if bl <= C {
		goto J
	}
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = C + ag
	bo = *(*int32)(unsafe.Add(a, uint32(h)+104))
	i = bo + C*20
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i))) = 102
K:
	D = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bp <= D {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = D + 1
	bs = *(*int32)(unsafe.Add(a, uint32(c)+104))
	r = bs + D*20
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(r)+1)) = aT
	bt = 168
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(bt)
	*(*int64)(unsafe.Add(a, uint32(r)+9)) = aT
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = 0
M:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	bv = Fn20047(m, b, 9062598, f)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn20497(m, c, g, bv, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(by) <= uint32(d) {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(bz) <= uint32(d) {
		goto N
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(d) < uint32(bB) {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d
e:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = bP + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bR <= s {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s + 1
	bU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	t = bU + s*20
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(t))) = 118
	F = s
P:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+87)))
	if bW == 0 {
		goto Q
	}
R:
	G = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if b0 <= G {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = G + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	k = b3 + G*20
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(k))) = 173
	goto b
A:
	z = Y
	goto B
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = a1 + (a2 - a3)
	goto D
E:
	g = -32768
	goto G
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if a9 != 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+80)))
	if bb&8 != 0 {
		goto i
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	bd = bc | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(bd)
i:
	be = Fn20048(m, l0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = be
	h = bg
	goto I
J:
	bm = Fn20060(m, h, 102, g, 1, af)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto K
L:
	E = 0
	bq = Fn20060(m, c, 168, E, E, E)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto M
h:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if bD != 0 {
		goto T
	}
	bF = *(*int32)(unsafe.Add(a, _consts[62]))
	if bF != 0 {
		goto U
	}
V:
	bN = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[bN].(func(*base.Module, int32))(m, d)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto e
N:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = d
	goto e
T:
	Fn19856(m, b, d)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto e
U:
	bG = *(*int32)(unsafe.Add(a, _consts[64]))
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = 25702016
	bK = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = bK - bH
	bL = 25702052
	bM = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = bM - 1
	goto V
O:
	ah = 0
	bS = Fn20060(m, c, 118, ah, j, ah)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	F = bS
	goto P
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if F < 0 {
		goto W
	}
	aj = F
X:
	Fn20051(m, c, bX+aj*20, bQ, 0)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto R
W:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aj = bY - 1
	goto X
S:
	b1 = Fn20060(m, c, 173, g, j, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
n:
	J = y
	goto p
q:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	b6 = base.I32_rem_u_s(J, b5)
	as = ar + b6<<3
	at = as
	au = as + 4
	goto r
f:
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if Q == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if cb < 3 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(R)+92))
	if cc == 0 {
		goto d
	}
	if K != 0 {
		goto Y
	}
	v = 0
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if aC == 0 {
		goto d
	}
	S = aC
aa:
	l = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l)+43)))
	if ce != 0 {
		goto c
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+29)))
	if cf&16 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if U != 0 {
		goto ab
	}
	if T != 0 {
		goto ac
	}
	aK = 0
ad:
	aL = aK
ae:
	if aL != 0 {
		goto c
	}
j:
	aM = U + v
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if cj != 95 {
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+92))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, aM+1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(l)+28))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = co | 4096
c:
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if aN != 0 {
		S = aN
		goto aa
	}
d:
	cp = Fn20100(m, aq+8, K, e)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if cp != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	goto b
ag:
	P = av
	goto f
g:
	aB = ay - 1
	if aB != 0 {
		ax = u
		ay = aB
		goto s
	}
	goto ag
u:
	if O != 0 {
		goto v
	}
	P = u
	goto f
Y:
	cd = Fn27955(m, K)
	a = m.M
	v = cd & 1073741823
	goto Z
ab:
	if T == 0 {
		goto c
	}
	if v == 0 {
		goto j
	}
	w = T
	V = U
	aD = v + 1
ah:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aE != 0 {
		goto ai
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[61]))))
	aI = 0
	aJ = ci
aj:
	aL = aI - aJ&255
	goto ae
ai:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[61]))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[61]))))
	if aF != aG {
		aI = aF
		aJ = aG
		goto aj
	}
	x = 1
	aH = aD - x
	if uint32(x) < uint32(aH) {
		w = w + x
		V = V + x
		aD = aH
		goto ah
	}
	goto j
ac:
	aK = -1
	goto ad
af:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if cr != 0 {
		goto b
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if cs != 0 {
		goto b
	}
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < cu {
		goto ak
	}
al:
	aO = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(aO)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cv + 1
	aP = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aP == aO {
		goto b
	}
	Fn19917(m, aP, 8397341, 0)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = 7
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+168))
	if aR == 0 {
		goto b
	}
	n = aR
am:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 7
	cx = *(*int32)(unsafe.Add(a, uint32(n)+40))
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = cx + 1
	aS = *(*int32)(unsafe.Add(a, uint32(n)+168))
	if aS != 0 {
		n = aS
		goto am
	}
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto al
}
func Fn20553(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, ay, b, r, az, c, s, aA, O, y, z, d, P, Q, aB, R int32
	var S, aC, T, U, V, g, aD, aE, aF, aG, aH, A, t, aI, W, aJ int32
	var aK, aL, u, B, X, Y, Z, v, aa, ab, ac, C, aM, aN, aO, aP int32
	var k, ad, aQ, ae, aR, af, ag, aS, j, ah, aT, aU, ai, D, w, E int32
	var aj, F, aV, aW, aX, aY, l, ak, G, aZ, a0, a1, a2, n, al, am int32
	var an, H, a3, a4, a5, ao, I, a6, a7, a8, a9, x, e, h, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, ap, bv, o, bw, aq, ar, bx, by, bz, bA, p, as, bB int32
	var bC, bD, bE, at, J, bF, bG, bH, bI, bJ, K, au, L, bK, bL, bM int32
	var bN, q, av, f, i, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, aw, b9, ax, ca int32
	_, _, _, _, _, _, _, _, _, _ = aN, aW, a0, a7, bn, bp, by, bL, b1, b3
	N = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ay <= N {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = l0 + 136
	az = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c = az
	s = N
h:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aA != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(O)+20))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	P = base.B2i32(d != 1)
	if P == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d <= T {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = V + d
	g = V + 1
e:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if aD != 0 {
		goto k
	}
	A = 0
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aI <= t {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = aL + t*20
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(u))) = 36
	B = t
n:
	X = 0
	Y = base.B2i32(d <= X)
	if Y == X {
		goto o
	}
p:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	if aQ == 0 {
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ae == 0 {
		goto q
	}
	ag = ae - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ag)
	aS = *(*int32)(unsafe.Add(a, uint32(r+ag&255<<2)))
	j = aS
r:
	ah = 0
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if aT == ah {
		goto s
	}
	ai = ah
t:
	if Y == 0 {
		goto u
	}
v:
	if j == 0 {
		goto f
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(H) {
		goto f
	}
	a3 = H + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(r+H<<2))) = j
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = a4 + (a5 + s)
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a6 <= I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	x = a9 + I*20
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(x))) = 164
x:
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ba != 0 {
		goto y
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ap = bt + bu*20
	*(*int32)(unsafe.Add(a, uint32(ap-4))) = e
	bv = 248
	*(*uint8)(unsafe.Add(a, uint32(ap-19))) = uint8(bv)
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < o {
		goto z
	}
A:
	aq = B + 1
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bx <= o {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o + 1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	p = bA + o*20
	as = 0
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(p))) = 40
C:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+87)))
	if bD != 0 {
		goto D
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	at = bE + B*20
E:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bB
	if P == 0 {
		goto F
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d <= bG {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
b:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if y != 0 {
		goto G
	}
	K = 0
H:
	au = bH + s + bI
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bK <= L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L + 1
	bN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = bN + L*20
	av = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(q))) = 167
J:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if bO != 0 {
		goto K
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aw = b7 + b8*20
	*(*int32)(unsafe.Add(a, uint32(aw-4))) = f
	b9 = 248
	*(*uint8)(unsafe.Add(a, uint32(aw-19))) = uint8(b9)
d:
	ax = s + 1
	ca = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ax < ca {
		c = c + 24
		s = ax
		goto h
	}
g:
	return
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if Q != 0 {
		S = Q - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(S)
		aC = *(*int32)(unsafe.Add(a, uint32(r+S&255<<2)))
		g = aC
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	R = aB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = R
	g = R
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T - d
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = U + d
	g = U
	goto e
k:
	aE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	A = aG + base.B2i32(aH == 0)
	goto l
m:
	W = 0
	aJ = Fn20060(m, b, 36, z, W, W)
	a = m.M
	aK = m.ExcPending
	if aK == 0 {
		B = aJ
		goto n
	}
a:
	return
o:
	Z = 1
	v = d
L:
	aa = v + (g - Z)
	ab = v + (A - Z)
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM <= C {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C + 1
	aP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = aP + C*20
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(k))) = 96
N:
	ad = v - 1
	if 0 < ad {
		v = ad
		goto L
	}
	goto p
M:
	aN = Fn20060(m, b, 96, ac, ab, aa)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto N
q:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	af = aR + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = af
	j = af
	goto r
s:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	ai = base.B2i32(aU == 0)
	goto t
u:
	D = 1
	w = ai + A + d<<(uint(D)%32) - D
	E = d
O:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aV <= F {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = aY + F*20
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l))) = 96
Q:
	ak = E + (g - D)
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ <= G {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = a2 + G*20
	al = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n))) = 184
S:
	am = 1
	an = E - am
	if 0 < an {
		w = w - am
		E = an
		goto O
	}
	goto v
P:
	aW = Fn20060(m, b, 96, aj, w, j)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto Q
R:
	a0 = Fn20060(m, b, 184, j, ak, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto S
w:
	a7 = Fn20060(m, b, 164, 0, g, ao)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto x
y:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bb&16 == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)+356))
	if uint32(bc) <= uint32(e) {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+348))
	if uint32(bd) <= uint32(e) {
		goto U
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+352))
	if !(uint32(e) < uint32(bf)) {
		bg = *(*int32)(unsafe.Add(a, uint32(h)+336))
		*(*int32)(unsafe.Add(a, uint32(e))) = bg
		*(*int32)(unsafe.Add(a, uint32(h)+336)) = e
		goto c
	}
T:
	bh = *(*int32)(unsafe.Add(a, uint32(h)+528))
	if bh != 0 {
		goto V
	}
	bj = *(*int32)(unsafe.Add(a, _consts[62]))
	if bj != 0 {
		goto W
	}
X:
	br = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[br].(func(*base.Module, int32))(m, e)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto c
U:
	be = *(*int32)(unsafe.Add(a, uint32(h)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	*(*int32)(unsafe.Add(a, uint32(h)+344)) = e
	goto c
V:
	Fn19856(m, h, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
W:
	bk = *(*int32)(unsafe.Add(a, _consts[64]))
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = 25702016
	bo = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = bo - bl
	bp = 25702052
	bq = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = bq - 1
	goto X
z:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(bw+o*20-18))) = uint16(d)
	goto A
B:
	by = Fn20060(m, b, 40, ar, aq, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto C
D:
	at = 25702520
	goto E
F:
	if g == 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(J) {
		goto b
	}
	bF = J + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(r+J<<2))) = g
	goto b
G:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	K = bJ
	goto H
I:
	bL = Fn20060(m, b, 167, au, K, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto J
K:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if bP&16 == 0 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+356))
	if uint32(bQ) <= uint32(f) {
		goto Y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+348))
	if uint32(bR) <= uint32(f) {
		goto Z
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)+352))
	if !(uint32(f) < uint32(bT)) {
		bU = *(*int32)(unsafe.Add(a, uint32(i)+336))
		*(*int32)(unsafe.Add(a, uint32(f))) = bU
		*(*int32)(unsafe.Add(a, uint32(i)+336)) = f
		goto d
	}
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+528))
	if bV != 0 {
		goto aa
	}
	bX = *(*int32)(unsafe.Add(a, _consts[62]))
	if bX != 0 {
		goto ab
	}
ac:
	b5 = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[b5].(func(*base.Module, int32))(m, f)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto d
Z:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	*(*int32)(unsafe.Add(a, uint32(i)+344)) = f
	goto d
aa:
	Fn19856(m, i, f)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto d
ab:
	bY = *(*int32)(unsafe.Add(a, _consts[64]))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = 25702016
	b2 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = b2 - bZ
	b3 = 25702052
	b4 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = b4 - 1
	goto ac
}
func Fn20919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, e, b, ah, d, ai, H, x, I, B, y, C, J, aj, ak, al int32
	var am, n, an, ao, ap, c, aq, ar, as, at, au, av, K, aw, ax, ay int32
	var z, L, az, aA, aB, aC, aD, r, s, aE, aF, N, O, aG, aH, aI int32
	var o, aJ, aK, aL, aM, P, aN, aO, aP, f, g, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, t, a8, a9 int32
	var h, ba, bb, Q, R, bc, bd, be, bf, S, T, bg, bh, bi, bj, p int32
	var u, U, bk, bl, bm, bn, v, V, W, bo, bp, bq, X, br, Y, bs int32
	var bt, bu, Z, bv, bw, bx, aa, by, ab, bz, bA, bB, i, bC, bD, ac int32
	var bE, bF, bG, bH, q, w, ad, bI, bJ, bK, bL, D, bM, bN, bO, bP int32
	var bQ, bR, ae, bS, bT, bU, bV, bW, bX, A, bY, bZ, j, b0, E, af int32
	var b1, b2, ag, b3, b4 int32
	var k, l, b5, b6, b7 int64
	var b8, b9, F float64
	_, _, _, _ = ax, aO, a1, a3
	G = l3
	e = m.G0
	b = e + -64
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = Fn20914(m, l0, ah, base.B2i32(l1 != 1))
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if 3 <= uint32(l1) {
		goto y
	}
z:
	Fn20915(m, l0, d)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn20410(m, d)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
d:
	m.G0 = b - -64
	return
a:
	return
j:
	Fn20410(m, d)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn20387(m, l0, n, ag)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	goto d
y:
	H = 1
	x = l2 + 8
	I = H
	B = 0
A:
	y = *(*int32)(unsafe.Add(a, uint32(x-4)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(y)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(C))%64)&-6148914691236517206 != 0 {
		E = B
		goto i
	}
	J = 514
	if C&J != J {
		goto k
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+18)))
	if aj != 1 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(y)+8))
	n = ak
B:
	if n != 0 {
		goto C
	}
D:
	Fn19997(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn20410(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
i:
	af = I + 2
	if uint32(af) < uint32(l1-H) {
		x = x + 8
		I = af
		B = E
		goto A
	}
	goto z
C:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ap != 36 {
		ag = B
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aq&63)+uint32(_consts[67]))))
	switch at - 1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25702540
I:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if bR == 0 {
		goto J
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+39)) = uint8(G)
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bX
	A = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(A)
	bY = Fn20376(m, d, A, n+1, A)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	j = bY
l:
	Fn20375(m, e+-56)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if j == -2 {
		E = j
		goto i
	}
	if 4294967290 < uint32(j) {
		ag = j
		goto j
	}
	E = j
	goto i
k:
	if C&1 != 0 {
		goto D
	}
	al = Fn19870(m, y, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	n = al
	goto B
c:
	Fn20375(m, e+-56)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn20410(m, d)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto d
b:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	if bN == 0 {
		goto I
	}
	Fn19997(m, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto c
E:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if i&2 == 0 {
		goto m
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if bC != 1 {
		goto m
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = i
	w = bD
e:
	ad = 514
	if q&ad != ad {
		goto n
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if bI != 1 {
		goto n
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = bJ
K:
	if D == 0 {
		goto c
	}
	Fn20390(m, e+-56, 3, base.I64_extend_i32_s(w), D)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
F:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if t&8 != 0 {
		goto L
	}
	if t&36 != 0 {
		h = t
		goto o
	}
	if t&18 == 0 {
		h = t
		goto o
	}
	b9 = Fn19869(m, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	F = b9
M:
	if base.F64_ne(F, F) != 0 {
		goto N
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	h = a9
o:
	if h&2 == 0 {
		goto p
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if ba != 1 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = h
	u = bb
f:
	U = 514
	if p&U != U {
		goto q
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if bk != 1 {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = bl
O:
	if v == 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if V != 45 {
		goto P
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if bu != 73 {
		goto r
	}
	b7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint64(b7) < uint64(base.I64_extend_i32_u(Z)+15) {
		goto Q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bx = 101
	*(*uint8)(unsafe.Add(a, uint32(bw+Z))) = uint8(bx)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 7
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = aa + by
	bz = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(ab+5))) = uint16(bz)
	bA = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(ab+1))) = bA
	goto b
G:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	L = 514
	if z&L != L {
		goto s
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if az != 1 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = z
	s = aA
t:
	if r&2 == 0 {
		goto u
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if aE != 1 {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = aF
g:
	if s == 0 {
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aJ&8 == 0 {
		goto v
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if aK != 74 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	aL = Fn20386(m, e+-56, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		goto b
	}
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = Fn19921(m, aN, 9068794, -1, P, -1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g == 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+356))
	if uint32(aQ) <= uint32(f) {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+348))
	if uint32(aR) <= uint32(f) {
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+352))
	if uint32(f) < uint32(aT) {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+336))
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	*(*int32)(unsafe.Add(a, uint32(g)+336)) = f
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	goto c
H:
	au = Fn20372(m, c, e+-56)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto b
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = Fn19921(m, aw, 8539319, -1, K, -1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
s:
	if z&1 != 0 {
		r = z
		s = 0
		goto t
	}
	aB = Fn19870(m, c, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	r = aD
	s = aB
	goto t
u:
	N = r & 65535
	if r&16 != 0 {
		goto S
	}
	if N&1 != 0 {
		o = 0
		goto g
	}
	aH = Fn19987(m, c, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	o = aH
	goto g
S:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N&1024 == 0 {
		o = O
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	o = aG + O
	goto g
v:
	Fn20390(m, e+-56, 10, base.I64_extend_i32_s(o), s)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
w:
	aX = *(*int32)(unsafe.Add(a, _consts[62]))
	if aX != 0 {
		goto T
	}
U:
	a5 = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[a5].(func(*base.Module, int32))(m, f)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto h
x:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+528))
	if aV == 0 {
		goto w
	}
	Fn19856(m, g, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto h
R:
	aS = *(*int32)(unsafe.Add(a, uint32(g)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+344)) = f
	goto h
T:
	aY = *(*int32)(unsafe.Add(a, _consts[64]))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 25702016
	a2 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = a2 - aZ
	a3 = 25702052
	a4 = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = a4 - 1
	goto U
p:
	S = h & 65535
	if h&16 != 0 {
		goto V
	}
	if S&1 != 0 {
		p = h
		u = 0
		goto f
	}
	bh = Fn19987(m, c, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	p = bj
	u = bh
	goto f
N:
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint64(b5) < uint64(base.I64_extend_i32_u(Q)+9) {
		goto W
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(bd+Q))) = uint8(be)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf + 1
	goto b
L:
	b8 = *(*float64)(unsafe.Add(a, uint32(c)))
	F = b8
	goto M
W:
	R = 0
	Fn20396(m, e+-56, R, 0, R)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
V:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S&1024 == 0 {
		p = h
		u = T
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	p = h
	u = bg + T
	goto f
q:
	if p&1 != 0 {
		goto c
	}
	bm = Fn19870(m, c, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	v = bm
	goto O
r:
	Fn20390(m, e+-56, 5, base.I64_extend_i32_s(u), v)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
P:
	if V != 73 {
		goto r
	}
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if !(uint64(b6) < uint64(base.I64_extend_i32_u(W)+14)) {
		bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bq = 85
		*(*uint8)(unsafe.Add(a, uint32(bp+W))) = uint8(bq)
		X = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 6
		br = *(*int32)(unsafe.Add(a, uint32(b)+8))
		Y = X + br
		bs = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
		*(*uint8)(unsafe.Add(a, uint32(Y+5))) = uint8(bs)
		bt = *(*int32)(unsafe.Add(a, _consts[71]))
		*(*int32)(unsafe.Add(a, uint32(Y+1))) = bt
		goto b
	}
	Fn20396(m, e+-56, 5, 5, 9158428)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
Q:
	Fn20396(m, e+-56, 5, 6, 9158427)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto b
m:
	if i&16 != 0 {
		goto X
	}
	if i&1 != 0 {
		q = i
		w = 0
		goto e
	}
	bF = Fn19987(m, c, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	q = bH
	w = bF
	goto e
X:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i&1024 == 0 {
		q = i
		w = ac
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	q = i
	w = bE + ac
	goto e
n:
	if q&1 != 0 {
		goto c
	}
	bK = Fn19870(m, c, 1)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	D = bK
	goto K
J:
	ae = 0
	switch G - 2 {
	case 0, 2:
	default:
		j = ae
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn20388(m, d, 0, bS, bT, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	j = ae
	goto l
}
func Fn20927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aP, p, b, f, e, g, K, q, c, L, N, O, P, aQ, Q, R int32
	var aR, aS, S, T, aT, aU, aV, aW, U, V, aX, W, aY, X, aZ, Y int32
	var a0, Z, a1, a2, a3, a4, h, i, a5, aa, ab, d, a6, a7, a8, a9 int32
	var ba, z, bb, w, bc, bd, be, bf, bg, bh, bi, ac, ad, ae, bj, bk int32
	var bl, bm, bn, bo, bp, x, bq, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, bB, af, bC, ag, r, ah, j, bD, bE, ai, bF, aj, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, ak, al, s, am, k, bP, bQ, an, bR, bS int32
	var bT, bU, A, bV, t, bW, bX, bY, bZ, b0, b1, b2, B, ao, ap, b3 int32
	var b4, b5, b6, b7, b8, b9, y, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, aq, cm, ar, cn, as, u, at, l, co, cp, au, cq, av int32
	var cr, cs, ct, cu, cv, cw, aw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var ax, ay, v, az, n, cG, cH, aA, cI, cJ, cK, cL, cM, cN, o int32
	var aB, C, cO, D, cP, aC, aD, aE, cQ, cR, cS, aF, cT, E, cU, aG int64
	var aH, cV, cW, F, cX, G, cY, H, cZ, aI, aJ, aK, c0, c1, c2, aL int64
	var c3, c4, aM, c5, I, c6, aN, aO, c7, c8, J, c9 int64
	_, _, _, _, _, _ = bm, bu, bw, b6, ce, cg
	aP = m.G0
	p = aP - 16
	m.G0 = p
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = p + 12
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(g) <= uint32(l1) {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	c = q + l1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	N = int32(uint32(L) >> 4)
	if uint32(L) <= 191 {
		h = N
		i = 1
		goto d
	}
	switch N - 12 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	U = l1 + 8
	if uint32(g) <= uint32(U) {
		goto s
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if aX != 0 {
		goto t
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if aY != 0 {
		goto u
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if aZ != 0 {
		goto v
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if a0 != 0 {
		goto w
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(U+q))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	h = a1 | (a2<<16 | a3<<24 | a4<<8)
	i = 9
d:
	aB = base.I64_extend_i32_u(i) + (base.I64_extend_i32_u(h) + base.I64_extend_i32_u(l1))
	if uint64(base.I64_extend_i32_u(g)) < uint64(aB) {
		goto x
	}
y:
	aa = h
	ab = i
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	d = ab
b:
	if d == 0 {
		goto A
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9+l1))))
	switch ba&15 - 11 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
	cM = Fn20401(m, f, l1, b)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	o = cM
c:
	m.G0 = p + 16
	return o
o:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	d = K
	goto b
r:
	S = l1 + 4
	if uint32(g) <= uint32(S) {
		goto D
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(S+q))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	h = aT | (aU<<16 | aV<<24 | aW<<8)
	i = 5
	goto d
q:
	Q = l1 + 2
	if uint32(g) <= uint32(Q) {
		goto E
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Q+q))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	h = aR | aS<<8
	i = 3
	goto d
p:
	O = l1 + 1
	if !(uint32(g) <= uint32(O)) {
		aQ = int32(*(*uint8)(unsafe.Add(a, uint32(O+q))))
		h = aQ
		i = 2
		goto d
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	d = P
	goto b
E:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	d = R
	goto b
D:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	d = T
	goto b
s:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	d = V
	goto b
t:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	d = W
	goto b
u:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	d = X
	goto b
v:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	d = Y
	goto b
w:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	d = Z
	goto b
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if uint64(base.I64_extend_i32_u(g-a5)) < uint64(aB) {
		aa = 0
		ab = 0
		goto z
	}
	goto y
A:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	a7 = a6 | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = a8 + 1
	goto c
C:
	A = l1 + d
	bV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	t = A + bV
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(cY) <= uint64(G) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G + 1
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bY = 123
	*(*uint8)(unsafe.Add(a, uint32(bX+base.I32_wrap_i64(G)))) = uint8(bY)
G:
	if uint32(t) <= uint32(A) {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(cZ) <= uint64(H) {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b1 = 10
	*(*uint8)(unsafe.Add(a, uint32(b0+base.I32_wrap_i64(H)))) = uint8(b1)
I:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	if 1000 <= uint32(B) {
		goto J
	}
	aq = B
K:
	*(*uint16)(unsafe.Add(a, uint32(f)+32)) = uint16(aq)
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cm != 0 {
		goto e
	}
	ar = A
L:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cn != 0 {
		goto M
	}
N:
	av = Fn20401(m, f, ar, b)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if uint32(t) < uint32(av) {
		goto O
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aL = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(c2) <= uint64(aL+2) {
		goto P
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cw = 8250
	*(*uint16)(unsafe.Add(a, uint32(cv+base.I32_wrap_i64(aL)))) = uint16(cw)
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c3 + 2
Q:
	aw = Fn20927(m, l0, av)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if uint32(t) <= uint32(aw) {
		goto e
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aM = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(c4) <= uint64(aM+2) {
		goto R
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cA = 2604
	*(*uint16)(unsafe.Add(a, uint32(cz+base.I32_wrap_i64(aM)))) = uint16(cA)
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c5 + 2
S:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cB == 0 {
		ar = aw
		goto L
	}
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(c6) <= uint64(I) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I + 1
	cD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cE = 10
	*(*uint8)(unsafe.Add(a, uint32(cD+base.I32_wrap_i64(I)))) = uint8(cE)
U:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = cF - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	if ax == 0 {
		goto f
	}
	ay = 0
V:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = *(*int64)(unsafe.Add(a, uint32(n)+16))
	aO = base.I64_extend_i32_u(v)
	c7 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if uint64(c7) <= uint64(aN+aO) {
		goto W
	}
	if v != 0 {
		goto X
	}
Y:
	c8 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = c8 + aO
g:
	aA = ay + 1
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(aA) < uint32(cI) {
		ay = aA
		goto V
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(c9) <= uint64(J) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J + 1
	cK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cL = 125
	*(*uint8)(unsafe.Add(a, uint32(cK+base.I32_wrap_i64(J)))) = uint8(cL)
	o = t
	goto c
B:
	z = l1 + d
	bb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	w = z + bb
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(cO) <= uint64(C) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C + 1
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = 91
	*(*uint8)(unsafe.Add(a, uint32(bd+base.I32_wrap_i64(C)))) = uint8(be)
ab:
	if uint32(w) <= uint32(z) {
		goto h
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(cP) <= uint64(D) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D + 1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = 10
	*(*uint8)(unsafe.Add(a, uint32(bg+base.I32_wrap_i64(D)))) = uint8(bh)
ad:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ac = bi + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ac
	if 1000 <= uint32(ac) {
		goto ae
	}
af:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if bB != 0 {
		goto i
	}
	af = z
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bC != 0 {
		goto ah
	}
ai:
	aj = Fn20927(m, l0, af)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if uint32(w) <= uint32(aj) {
		goto i
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(cS) <= uint64(aF+2) {
		goto aj
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = 2604
	*(*uint16)(unsafe.Add(a, uint32(bI+base.I32_wrap_i64(aF)))) = uint16(bJ)
	cT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT + 2
ak:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if bK == 0 {
		af = aj
		goto ag
	}
i:
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(cU) <= uint64(E) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E + 1
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = 10
	*(*uint8)(unsafe.Add(a, uint32(bM+base.I32_wrap_i64(E)))) = uint8(bN)
am:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = bO - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak
	if ak == 0 {
		goto h
	}
	al = 0
an:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int64)(unsafe.Add(a, uint32(k)+16))
	aH = base.I64_extend_i32_u(s)
	cV = *(*int64)(unsafe.Add(a, uint32(k)+8))
	if uint64(cV) <= uint64(aG+aH) {
		goto ao
	}
	if s != 0 {
		goto ap
	}
aq:
	cW = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = cW + aH
j:
	an = al + 1
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(an) < uint32(bR) {
		al = an
		goto an
	}
h:
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(cX) <= uint64(F) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F + 1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bU = 93
	*(*uint8)(unsafe.Add(a, uint32(bT+base.I32_wrap_i64(F)))) = uint8(bU)
	o = w
	goto c
aa:
	Fn20404(m, b, 91)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		goto ab
	}
a:
	return 0
ac:
	Fn20404(m, b, 10)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto ad
ae:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = ae
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	bk = bj | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	bm = Fn19921(m, bl, 8629764, -1, ae, -1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if bo != 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = bp - 8
	aC = *(*int64)(unsafe.Add(a, uint32(x)))
	if 2 <= uint64(aC) {
		goto as
	}
	bq = *(*int32)(unsafe.Add(a, _consts[62]))
	if bq != 0 {
		goto at
	}
au:
	by = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[by].(func(*base.Module, int32))(m, x)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
k:
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(bA)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	goto af
as:
	*(*int64)(unsafe.Add(a, uint32(x))) = aC - 1
	goto k
at:
	br = *(*int32)(unsafe.Add(a, _consts[64]))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = 25702016
	bv = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = bv - bs
	bw = 25702052
	bx = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = bx - 1
	goto au
ah:
	ag = 0
av:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int64)(unsafe.Add(a, uint32(j)+16))
	aE = base.I64_extend_i32_u(r)
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if uint64(cQ) <= uint64(aD+aE) {
		goto aw
	}
	if r != 0 {
		goto ax
	}
ay:
	cR = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cR + aE
l:
	ai = ag + 1
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(ai) < uint32(bF) {
		ag = ai
		goto av
	}
	goto ai
aw:
	Fn20377(m, j, ah, r)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto l
ax:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	base.MemoryCopy(m, bE+base.I32_wrap_i64(aD), ah, r)
	goto ay
aj:
	Fn20377(m, b, 9343321, 2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto ak
al:
	Fn20404(m, b, 10)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto am
ao:
	Fn20377(m, k, am, s)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto j
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	base.MemoryCopy(m, bQ+base.I32_wrap_i64(aG), am, s)
	goto aq
ar:
	Fn20404(m, b, 93)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	o = w
	goto c
F:
	Fn20404(m, b, 123)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto G
H:
	Fn20404(m, b, 10)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	goto I
J:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ap
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	b4 = b3 | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	b6 = Fn19921(m, b5, 8629764, -1, ap, -1)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if b8 != 0 {
		goto m
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = b9 - 8
	aI = *(*int64)(unsafe.Add(a, uint32(y)))
	if 2 <= uint64(aI) {
		goto az
	}
	ca = *(*int32)(unsafe.Add(a, _consts[62]))
	if ca != 0 {
		goto aA
	}
aB:
	ci = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[ci].(func(*base.Module, int32))(m, y)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
m:
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(ck)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = cl
	goto K
az:
	*(*int64)(unsafe.Add(a, uint32(y))) = aI - 1
	goto m
aA:
	cb = *(*int32)(unsafe.Add(a, _consts[64]))
	cc = m.T0[cb].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = 25702016
	cf = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = cf - cc
	cg = 25702052
	ch = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = ch - 1
	goto aB
M:
	as = 0
aC:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = *(*int64)(unsafe.Add(a, uint32(l)+16))
	aK = base.I64_extend_i32_u(u)
	c0 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if uint64(c0) <= uint64(aJ+aK) {
		goto aD
	}
	if u != 0 {
		goto aE
	}
aF:
	c1 = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = c1 + aK
n:
	au = as + 1
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(au) < uint32(cq) {
		as = au
		goto aC
	}
	goto N
aD:
	Fn20377(m, l, at, u)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	goto n
aE:
	cp = *(*int32)(unsafe.Add(a, uint32(l)+4))
	base.MemoryCopy(m, cp+base.I32_wrap_i64(aJ), at, u)
	goto aF
O:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	ct = cs | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(ct)
	goto e
P:
	Fn20377(m, b, 9297678, 2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto Q
R:
	Fn20377(m, b, 9343321, 2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto S
T:
	Fn20404(m, b, 10)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto U
W:
	Fn20377(m, n, az, v)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto g
X:
	cH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	base.MemoryCopy(m, cH+base.I32_wrap_i64(aN), az, v)
	goto Y
Z:
	Fn20404(m, b, 125)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	o = t
	goto c
}
func Fn21640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var be, b, r, ah, ai, aj, bf, ak, bg, bh, bi, bj, bk, al, bl, am int32
	var bm, bn, bo, bp, bq, br, e, l, bs, an, ao, d, bt, F, s, ap int32
	var bu, aq, ar, G, bv, as, at, au, t, u, bw, bx, H, g, by, bz int32
	var I, av, bA, bB, bC, bD, bE, bF, J, aw, bG, K, ax, L, bH, ay int32
	var bI, bJ, v, bK, az, bL, N, aA, O, bM, aB, aC, P, bN, w, aD int32
	var bO, bP, bQ, aE, bR, bS, bT, Q, aF, R, bU, aG, aH, S, T, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, aI, b5, b6, b7, aJ, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, n, U, ch, aK, aL, aM, c, x, o int32
	var aN, V, ci, cj, y, aO, z, p, ck, cl, aP, aQ, aR, f, cm, cn int32
	var j, aS, W, co, cp, cq, cr, aT, cs, aU, ct, cu, aV, cv, A, aW int32
	var aX, aY, X, cw, aZ, Y, B, C, cx, cy, a0, a1, D, a2, Z, a3 int32
	var k, aa, cz, cA, cB, cC, h, cD, cE, ab, cF, cG, i, cH, a4, cI int32
	var a5, cJ, cK int32
	var a6, ac, a7, a8, cL, cM, ad, cN, cO, cP, cQ, ae, cR, cS, a9, cT int64
	var cU, ba, bb, cV, cW, cX, cY, cZ, af, q, ag, bc, E, bd, c0 int64
	_ = bH
	be = m.G0
	b = be - 96
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)+444))
	if ah == 0 {
		goto j
	}
	ai = ah - 1
	*(*int32)(unsafe.Add(a, uint32(r)+444)) = ai
	if ai != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
j:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aj
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bf&8 == aj {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ak != 0 {
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, _consts[72]))
	if bi <= 0 {
		goto f
	}
F:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	Fn21455(m, l1, 8430448, b+80)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
f:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if al != 0 {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+2076))
	*(*int32)(unsafe.Add(a, uint32(l1)+2076)) = bq | 2048
	br = m.G0
	e = br - 48
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if l == 0 {
		goto m
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if bs&8 == 0 {
		goto m
	}
	d = l + 128
H:
	if d == 0 {
		goto g
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+728))
	if a6 == -1 {
		goto g
	}
	if l == 0 {
		goto n
	}
	if d != l+128 {
		goto n
	}
	Fn21431(m, l1, 3)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
n:
	ac = a6
I:
	F = l1 + 1056
	Fn22133(m, F)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(e))) = a8
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a8
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = a7
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = ac
	s = e + 16
	ap = 0
	if d == ap {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if bu == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aq == 0 {
		goto k
	}
	ar = aq
	G = ap
J:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	as = bv + G<<2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		goto K
	}
	K = ar
L:
	ax = G + 1
	if uint32(ax) < uint32(K) {
		ar = K
		G = ax
		goto J
	}
k:
	cP = *(*int64)(unsafe.Add(a, uint32(e)+32))
	cQ = base.I64_div_s(cP, int64(2))
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = base.B2i32(uint32(L) < 30000)
	if uint32(L) < 30000 {
		goto M
	}
	if uint32(L) < 30000 {
		goto N
	}
	ae = cQ
O:
	if ae != 0 {
		ac = ae
		goto I
	}
M:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ay == 0 {
		goto g
	}
	if d != ay+128 {
		goto g
	}
	Fn21433(m, l1, 3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
g:
	m.G0 = e + 48
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	if bJ&4|v&268435456 != 0 {
		w = v
		goto o
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if v&1 != 0 {
		goto p
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if az == 0 {
		goto p
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(az)+26)))
	if bL&1 == 0 {
		w = v
		goto o
	}
p:
	if bK&1 == 0 {
		goto q
	}
	N = 0
	if l0 == N {
		P = N
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if aA == 0 {
		P = N
		goto r
	}
	O = aA
P:
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	aB = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if aB&7 == 0 {
		goto Q
	}
R:
	P = int32(uint32(aB&4) >> 2)
r:
	if P != 0 {
		goto q
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	w = bN
o:
	if w&134217728 == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aD != 0 {
		goto S
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[72]))
	if bQ <= 0 {
		goto h
	}
T:
	cR = *(*int64)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+20)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	Q = 0
	if l0 == Q {
		S = Q
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if aF == 0 {
		S = Q
		goto s
	}
	R = aF
U:
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if aG&7 == 0 {
		goto V
	}
W:
	S = int32(uint32(aG&4) >> 2)
s:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = S
	T = 1
	*(*int32)(unsafe.Add(a, uint32(b+56))) = bT & T
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(bS)>>2) & T
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(w)>>28) & T
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE + 23
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cR
	Fn21455(m, l1, 8949834, b+32)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
h:
	if l0 == 0 {
		goto d
	}
	switch int32(1) {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
d:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	Fn21405(m, l1, l0, b0&1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
E:
	bg = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if bg <= 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, _consts[72]))
	if 0 < bh {
		goto F
	}
	goto f
a:
	return
G:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bl&8 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if am != 0 {
		goto aa
	}
	bo = *(*int32)(unsafe.Add(a, _consts[72]))
	if bo <= 0 {
		goto b
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	Fn21455(m, l1, 9286403, b - -64)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto b
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if bm <= 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, _consts[72]))
	if 0 < bn {
		goto ab
	}
	goto b
m:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if an != 0 {
		goto ac
	}
	ao = 0
ad:
	d = ao
	goto H
ac:
	ao = an + 164
	goto ad
K:
	au = at
	t = as
ae:
	u = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cL = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if cL != 0 {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bw != 0 {
		goto t
	}
	H = 0
u:
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	if H == 0 {
		J = g
		goto af
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bz - 1
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if I != 0 {
		goto ag
	}
ah:
	bE = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[bE].(func(*base.Module, int32))(m, g)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	J = t
af:
	aw = *(*int32)(unsafe.Add(a, uint32(J)))
	if aw != 0 {
		au = aw
		t = J
		goto ae
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = bG
	goto L
t:
	cM = Fn22134(m, s, u+8)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	ad = cM << (uint(base.I64_extend_i32_u(base.B2i32(bx == 0))) % 64)
	cN = *(*int64)(unsafe.Add(a, uint32(s)+24))
	if cN <= ad {
		goto ai
	}
	cO = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if cO < ad {
		goto aj
	}
ak:
	H = 0
	goto u
ai:
	H = 1
	goto u
aj:
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ad
	goto ak
ag:
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if av != 0 {
		goto al
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.T0[bC].(func(*base.Module, int32))(m, I)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
am:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto ah
al:
	bA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	m.T0[av].(func(*base.Module, int32, int32, int32))(m, g+16, bA, I)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto am
N:
	ae = ac
	goto O
q:
	b2 = Fn21328(m, l1, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto an
	}
	cg = m.G0
	n = cg - 16
	m.G0 = n
	U = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if U == 0 {
		goto v
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if ch&32 == 0 {
		goto v
	}
	c = U + 56
w:
	x = 1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if o == 0 {
		i = x
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(o)+476))
	if aN == 0 {
		goto ao
	}
	z = aN
	a9 = 0
ap:
	p = l1 + 1056
	Fn22133(m, p)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = cU
	ba = *(*int64)(unsafe.Add(a, uint32(p)+8))
	bb = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = bb
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = ba
	if c == 0 {
		i = x
		goto c
	}
	if z == 0 {
		i = x
		goto c
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if cl == 0 {
		goto aq
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aP != 0 {
		aR = aP
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aQ != 0 {
		aR = aQ
		goto x
	}
	j = l1
y:
	aS = ck & 1
	if aS == 0 {
		goto ar
	}
as:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(aT) <= uint32(z) {
		h = x
		goto l
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cs&8 == 0 {
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aU != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	Fn21450(m, l1, 8431164, n)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
z:
	aV = 0
	cv = m.G0
	A = cv - 16
	m.G0 = A
	aW = A + 4
	Fn21489(m, c, aW)
	a = m.M
	aX = Fn21490(m, aW)
	a = m.M
	if aX != 0 {
		goto av
	}
	k = aV
aw:
	m.G0 = A + 16
	aa = base.B2i32(k != l0)
	if k == 0 {
		h = aa
		goto l
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if cz != 0 {
		goto ax
	}
	Fn21406(m, c, j, k, 0)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	h = aa
l:
	if aS != 0 {
		i = h
		goto c
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	cE = cD & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(cE)
	ab = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ab == 0 {
		i = h
		goto c
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if cF&32 == 0 {
		i = h
		goto c
	}
	Fn21432(m, ab, j)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	i = h
c:
	m.G0 = n + 16
	if i != 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+1528)) = -1
	goto b
Q:
	aC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if aC != 0 {
		O = aC
		goto P
	}
	goto R
S:
	bO = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bO <= 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, _consts[72]))
	if 0 < bP {
		goto T
	}
	goto h
V:
	aH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aH != 0 {
		R = aH
		goto U
	}
	goto W
Z:
	bY = Fn21317(m, l0)
	a = m.M
	if bY != 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = bZ | 4
	goto d
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = bX | 4
	goto d
X:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = bW & -5
	goto d
an:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if b4&8 == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aI != 0 {
		goto az
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[72]))
	if b7 <= 0 {
		goto i
	}
aA:
	cS = *(*int64)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ + 23
	*(*int64)(unsafe.Add(a, uint32(b))) = cS
	Fn21455(m, l1, 8752698, b)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
i:
	if l0 == 0 {
		goto e
	}
	switch int32(1) {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
	}
e:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	Fn21405(m, l1, l0, ce&1)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
az:
	b5 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if b5 <= 0 {
		goto i
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[72]))
	if 0 < b6 {
		goto aA
	}
	goto i
aD:
	cc = Fn21317(m, l0)
	a = m.M
	if cc != 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = cd | 4
	goto e
aC:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = cb | 4
	goto e
aB:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+440)) = ca & -5
	goto e
v:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aK != 0 {
		goto aE
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aL != 0 {
		goto aF
	}
	aM = 0
aG:
	c = aM
	goto w
aE:
	c = aK + 368
	goto w
aF:
	aM = aL + 368
	goto aG
ao:
	V = 0
	if o == V {
		y = V
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(o)+144))
	if ci == 0 {
		y = V
		goto A
	}
	cj = *(*int32)(unsafe.Add(a, uint32(o+16)+12))
	y = cj - 1
A:
	if y < 0 {
		goto aH
	}
	aO = y << 1
aI:
	z = aO
	a9 = 1000
	goto ap
aH:
	aO = -1
	goto aI
aq:
	j = l1
	goto y
x:
	f = *(*int32)(unsafe.Add(a, uint32(aR)+144))
	if l1 != f {
		goto aJ
	}
aK:
	j = f
	goto y
aJ:
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+432))
	*(*int64)(unsafe.Add(a, uint32(f)+432)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l1)+440))
	*(*int64)(unsafe.Add(a, uint32(f)+440)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l1)+968))
	*(*int64)(unsafe.Add(a, uint32(f)+968)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l1)+920))
	*(*int64)(unsafe.Add(a, uint32(f)+920)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l1)+944))
	*(*int64)(unsafe.Add(a, uint32(f)+944)) = cZ
	cm = *(*int32)(unsafe.Add(a, uint32(f)+1029))
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	*(*int32)(unsafe.Add(a, uint32(f)+1029)) = cm&-1073741825 | cn&1073741824
	goto aK
ar:
	W = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if W == 0 {
		goto B
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if co&32 == 0 {
		goto B
	}
	Fn21430(m, W, j)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
B:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	cr = cq | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(cr)
	goto as
at:
	ct = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if ct <= 0 {
		goto z
	}
	goto au
av:
	aY = aX
	af = -1
	X = aV
aL:
	cw = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if aZ != 0 {
		goto aM
	}
	bd = af
	Z = X
aN:
	a3 = Fn21490(m, A+4)
	a = m.M
	if a3 != 0 {
		aY = a3
		af = bd
		X = Z
		goto aL
	}
	k = Z
	goto aw
aM:
	Y = aZ
	q = af
	B = X
aO:
	C = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+444))
	if cx != 0 {
		E = q
		D = B
		goto C
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(C)+440)))
	if cy&5 != 0 {
		E = q
		D = B
		goto C
	}
	ag = Fn22134(m, l0+120, C+120)
	a = m.M
	a0 = base.B2i32(q < ag) & base.B2i32(a9 <= ag)
	if a0 != 0 {
		goto aP
	}
	bc = q
aQ:
	if a0 != 0 {
		goto aR
	}
	a1 = B
aS:
	E = bc
	D = a1
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if a2 != 0 {
		Y = a2
		q = E
		B = D
		goto aO
	}
	bd = E
	Z = D
	goto aN
aP:
	bc = ag
	goto aQ
aR:
	a1 = C
	goto aS
ax:
	Fn21403(m, c, k)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn21394(m, j, k, 1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	h = aa
	goto l
ay:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cH&8 == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if a4 != 0 {
		goto aT
	}
D:
	c0 = *(*int64)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a5 + 23
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c0
	Fn21450(m, l1, 8492964, b+16)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto b
aT:
	cI = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if cI <= 0 {
		goto b
	}
	goto D
	goto D
}
func Fn22012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, a6, b, a7, a8, a9, R, S, z, ba, bb, T, U, bc, V, bd int32
	var be, bf, g, bg, bh, W, k, bi, bj, bk, A, X, bl, bm, bn, bo int32
	var bp, bq, Y, Z, br, bs, aa, ab, bt, B, ac, C, ad, bu, u, ae int32
	var af, bv, bw, bx, by, bz, d, bA, bB, bC, ag, ah, bD, bE, ai, aj int32
	var ak, n, bF, al, bG, bH, bI, bJ, bK, am, bL, an, bM, bN, ao, bO int32
	var bP, bQ, bR, bS, ap, aq, v, bT, bU, h, o, bV, ar, D, p, as int32
	var bW, w, bX, E, f, bY, bZ, b0, b1, at, au, q, F, x, b2, b3 int32
	var b4, r, av, b5, b6, G, aw, b7, b8, H, ax, b9, ay, az, aA, s int32
	var ca, cb, cc, t, cd, ce, aB, cf, cg, ch, aC, I, J, aD, ci, aE int32
	var aF, cj, ck, K, cl, cm, cn, aG, co, cp, cq, aH, cr, cs, ct, aI int32
	var aJ, cu, cv, cw, cx, cy, aK, cz, cA, cB, aL, cC, cD, cE, aM, L int32
	var cF, aN, cG, cH, aO, cI, cJ, cK, cL, N, cM, aP, cN, cO, l, cP int32
	var aQ, aR, cQ, i, cR, cS, cT, cU, aS, aT, aU, aV, aW, cV, cW, y int32
	var cX, cY, cZ, c0, c1, e, aX, c2, c3, aY, aZ, a0, c4, a1, c5, c6 int32
	var a2, a3, c7, c8, c9, da, O, db, a4, a5, dc, dd, c, de, df int32
	var dg, dh, P, Q, di, dj, dk int64
	_, _, _, _ = bg, bZ, cb, de
	j = 0
	a6 = m.G0
	b = a6 - 112
	m.G0 = b
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	R = 10
	if a9&R == R {
		goto x
	}
	S = 272
y:
	z = a7 + S
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	T = 10
	if bb&T == T {
		goto z
	}
	U = 520
A:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+720))
	if bc == 0 {
		g = j
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z)+78)))
	if V&1 == 0 {
		g = j
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if bd != 0 {
		g = j
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if be != 0 {
		g = j
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1+U)+32))
	if bf != 0 {
		g = j
		goto d
	}
	g = base.B2i32(V&8 == 0)
d:
	bg = Fn14963(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if W == 0 {
		goto c
	}
	k = Fn21484(m, W+316, 8807105, 19)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bj == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+720))
	if 0 <= bk {
		goto B
	}
C:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	Y = 10
	if bq&Y == Y {
		goto D
	}
	Z = 272
E:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aa = 10
	if bs&aa == aa {
		goto F
	}
	ab = 520
G:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ab)+92)))
	B = 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if int32(uint32(bt)>>4)&B != int32(uint32(ac)>>(uint(B)%32))&B {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(bo+Z)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if ad == 0 {
		goto H
	}
	if C == 0 {
		goto c
	}
	bu = Fn27948(m, ad, C)
	a = m.M
	if bu != 0 {
		goto c
	}
I:
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if base.B2i32(u == 0)|(g^1) != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+76))
	*(*int32)(unsafe.Add(a, uint32(u)+76)) = ae + 1
	if base.B2i32(0 < ae) == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	bv = *(*int32)(unsafe.Add(a, uint32(af)+20))
	Fn16858(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = u
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	by = bx&253 | ac<<1&2
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(by)
	c = 0
b:
	de = Fn14964(m)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	m.G0 = b + 112
	return c
x:
	S = 352
	goto y
z:
	U = 616
	goto A
a:
	return 0
c:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	ag = 10
	if bC&ag == ag {
		goto J
	}
	ah = 272
K:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ai = 10
	if bE&ai == ai {
		goto L
	}
	aj = 520
M:
	ak = l1 + aj
	n = *(*int32)(unsafe.Add(a, uint32(ak)+32))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if bF&8 == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if al != 0 {
		goto N
	}
	if l0 == 0 {
		goto e
	}
O:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if bI <= 0 {
		goto e
	}
	Fn21452(m, l1, l0, 8805668, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
e:
	if d == 0 {
		goto P
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	am = bK & 134217728
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bA+ah)+78)))
	if bL&1 == 0 {
		goto Q
	}
	if am == 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ao != 0 {
		goto R
	}
S:
	Fn21450(m, l1, 9156987, 0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
n:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	ap = 10
	if bS&ap == ap {
		goto T
	}
	aq = 272
U:
	v = bQ + aq
	bT = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if bT == 0 {
		goto V
	}
	h = j
W:
	o = *(*int32)(unsafe.Add(a, uint32(v)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	ar = bV | 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(ar)
	D = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if D != 0 {
		goto X
	}
	I = ar
Y:
	if h|o == 0 {
		L = I
		goto o
	}
	if h != 0 {
		goto Z
	}
	aJ = I
aa:
	if o == 0 {
		L = aJ
		goto o
	}
	cu = Fn16841(m, d, o)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu != 0 {
		goto h
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if cw&2 != 0 {
		goto ab
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cy&8 == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aK != 0 {
		goto ac
	}
ad:
	Fn21450(m, l1, 8413036, 0)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
h:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cB&8 == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aL != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	Fn21450(m, l1, 8572965, b+32)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
p:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	aM = cE & -3
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(aM)
	L = aM
o:
	if L&2 == 0 {
		goto i
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cF&8 == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aN != 0 {
		goto ag
	}
ah:
	Fn21450(m, l1, 8915883, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
i:
	if n == 0 {
		goto ai
	}
	aO = Fn16860(m, d, 25508736)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	if aO != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn21447(m, l1, 8574458, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	c = 82
	goto b
B:
	A = l1 + 1056
	Fn22133(m, A)
	a = m.M
	X = k + 8
	dg = *(*int64)(unsafe.Add(a, uint32(A)))
	dh = *(*int64)(unsafe.Add(a, uint32(X)))
	P = dg - dh
	if 9223372036854774 < P {
		goto al
	}
	if P < -9223372036854774 {
		goto am
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bn = base.I32_div_s(bl-bm, int32(1000))
	Q = base.I64_extend_i32_s(bn) + P*1000
q:
	di = int64(*(*int32)(unsafe.Add(a, uint32(l1)+720)))
	if di*1000 <= Q {
		goto c
	}
	goto C
al:
	Q = 9223372036854775807
	goto q
am:
	Q = int64(-9223372036854775807 - 1)
	goto q
D:
	Z = 352
	goto E
F:
	ab = 616
	goto G
H:
	if C == 0 {
		goto I
	}
	goto c
J:
	ah = 352
	goto K
L:
	aj = 616
	goto M
N:
	if l0 == 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if 0 < bG {
		goto O
	}
	goto e
P:
	c = 27
	goto b
f:
	i = 0
	if g == i {
		c = i
		goto b
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(l0)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	aS = 10
	if cU&aS == aS {
		goto an
	}
	aT = 272
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aU == 0 {
		c = i
		goto b
	}
	aV = aU + 316
	aW = Fn21484(m, aV, 8807105, 19)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if aW != 0 {
		e = aW
		goto r
	}
	cW = *(*int32)(unsafe.Add(a, _consts[74]))
	y = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, 1, 32)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	if y == 0 {
		c = i
		goto b
	}
	cY = Fn21481(m, aV, 8807105, 19, y, 14795)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		e = y
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[c0].(func(*base.Module, int32))(m, y)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c = i
	goto b
Q:
	if am == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if an != 0 {
		goto ap
	}
aq:
	Fn21450(m, l1, 8928052, 0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto f
ap:
	bM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if bM <= 0 {
		goto f
	}
	goto aq
R:
	bO = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if bO <= 0 {
		goto n
	}
	goto S
T:
	aq = 352
	goto U
V:
	bU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = bU
	goto W
X:
	p = 77
	as = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if as < 0 {
		t = p
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	w = Fn14289(m, bW, as)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if w == 0 {
		goto ar
	}
	E = 0
	f = Fn16124(m, w, E, E, E)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if f == 0 {
		goto as
	}
	if f == 0 {
		goto at
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	at = b1
au:
	if at <= 0 {
		s = p
		goto k
	}
	au = 0
	q = au
	F = au
av:
	x = 0
	if f == x {
		r = x
		goto l
	}
	if q < 0 {
		r = x
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b2 <= q {
		r = x
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3+q<<2)))
	r = b4
l:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if av != 0 {
		goto aw
	}
	G = F
ax:
	aw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aw != 0 {
		goto ay
	}
	H = G
az:
	ax = q + 1
	if f == 0 {
		goto aA
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = b9
aB:
	if ax < ay {
		q = ax
		F = H
		goto av
	}
	az = 0
	if H <= az {
		goto aC
	}
	aA = az
aD:
	s = aA
k:
	Fn16460(m, f, 10427)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = Fn14230(m, w)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if s == 0 {
		goto aE
	}
	t = s
j:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	Fn21447(m, l1, 8961401, b+96)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	c = t
	goto b
aE:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if ce&8 == 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aB != 0 {
		goto aF
	}
aG:
	Fn21450(m, l1, 8659477, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
s:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	aC = ch & -3
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(aC)
	I = aC
	goto Y
ar:
	t = 27
	goto j
as:
	bZ = Fn14230(m, w)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	t = p
	goto j
at:
	at = -1
	goto au
aw:
	b5 = Fn16863(m, d, av)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		s = p
		goto k
	}
	G = F + 1
	goto ax
ay:
	b7 = Fn16865(m, d, aw)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		s = p
		goto k
	}
	H = G + 1
	goto az
aA:
	ay = -1
	goto aB
aC:
	aA = 77
	goto aD
aF:
	cf = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if cf <= 0 {
		goto s
	}
	goto aG
Z:
	J = 0
	if h == J {
		K = J
		goto t
	}
	aD = Fn16860(m, d, 25508736)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if aD == 0 {
		K = J
		goto t
	}
	aE = 1
	aF = 0
	cj = Fn16851(m, aD, aE, h, aE, aF, aF)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	K = base.B2i32(0 < cj)
t:
	if K != 0 {
		goto m
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	if cl&2 != 0 {
		goto aH
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cn&8 == 0 {
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aG != 0 {
		goto aI
	}
aJ:
	Fn21450(m, l1, 8413086, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
m:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cq&8 == 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aH != 0 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	Fn21450(m, l1, 8574329, b - -64)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
u:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+20)))
	aI = ct & -3
	*(*uint8)(unsafe.Add(a, uint32(l2)+20)) = uint8(aI)
	aJ = aI
	goto aa
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	Fn21447(m, l1, 8574369, b+80)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	c = 77
	goto b
aI:
	co = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if co <= 0 {
		goto m
	}
	goto aJ
aK:
	cr = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if cr <= 0 {
		goto u
	}
	goto aL
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	Fn21447(m, l1, 8572978, b+48)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	c = 77
	goto b
ac:
	cz = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if cz <= 0 {
		goto h
	}
	goto ad
ae:
	cC = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if cC <= 0 {
		goto p
	}
	goto af
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if cG <= 0 {
		goto i
	}
	goto ah
g:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(ak)+92)))
	if int32(uint32(cP&16)>>4) != 0 {
		goto aM
	}
	aQ = l | 524288
aN:
	if n != 0 {
		goto aO
	}
	aR = aQ
aP:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Fn16946(m, cQ, aR)
	a = m.M
	goto f
ai:
	l = 32768
	goto g
aQ:
	N = 32780
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if cM&8 == 0 {
		l = N
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if aP != 0 {
		goto aR
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	Fn21450(m, l1, 8574316, b+16)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	l = N
	goto g
aj:
	cJ = Fn16516(m, aO, n, 1)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ != 0 {
		goto aQ
	}
	goto ak
aR:
	cN = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if cN <= 0 {
		l = N
		goto g
	}
	goto aS
aM:
	aQ = l
	goto aN
aO:
	aR = l
	goto aP
an:
	aT = 352
	goto ao
r:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aX + 1
	if base.B2i32(0 < aX) == 0 {
		c = i
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	aY = 10
	if c3&aY == aY {
		goto aT
	}
	aZ = 520
aU:
	a0 = *(*int32)(unsafe.Add(a, uint32(cS+aT)+4))
	if a0 == 0 {
		goto aV
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[75]))
	a1 = m.T0[c4].(func(*base.Module, int32) int32)(m, a0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if a1 != 0 {
		a2 = a1
		goto v
	}
	Fn16858(m, d)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c = i
	goto b
aT:
	aZ = 616
	goto aU
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a3 != 0 {
		goto aW
	}
w:
	O = l1 + 1056
	Fn22133(m, O)
	a = m.M
	dj = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	db = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	a4 = 1
	a5 = db&-2 | int32(uint32(cR)>>(uint(a4)%32))&a4
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(a5)
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aZ)+92)))
	dd = int32(uint32(dc)>>3)&2 | a5&253
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(dd)
	c = 0
	goto b
aV:
	a2 = 0
	goto v
aW:
	Fn16858(m, a3)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	c9 = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[c9].(func(*base.Module, int32))(m, c8)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn22776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, aU, aV, g, aW, G, aX, aY, aZ, a0, H, a1, a2, a3, I, u int32
	var o, J, a4, a5, a6, a7, i, v, a8, a9, ba, bb, K, L, bc, bd int32
	var N, be, bf, O, p, bg, k, w, bh, q, P, x, Q, bi, y, bj int32
	var z, bk, bl, R, A, bm, S, bn, bo, d, T, bp, bq, U, br, bs int32
	var V, bt, bu, W, bv, bw, X, bx, by, Y, bz, bA, Z, bB, bC, aa int32
	var bD, bE, ab, bF, bG, ac, bH, bI, ad, bJ, bK, ae, bL, bM, af, bN int32
	var bO, ag, bP, bQ, ah, bR, bS, b, c, ai, bT, aj, ak, bU, B, al int32
	var C, am, bV, bW, an, ao, ap, D, aq, bX, ar, bY, as, at, r, bZ int32
	var au, av, b0, b1, l, n, E, b2, b3, aw, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, ax, e, cc, cd, ay, ce, cf, az, cg, ch, aA, ci, cj, aB int32
	var ck, cl, aC, cm, cn, aD, co, cp, aE, cq, cr, aF, cs, ct, aG, cu int32
	var cv, aH, cw, cx, aI, cy, cz, aJ, cA, cB, aK, cC, cD, h, f, F int32
	var aL, cE, cF, aM, aN, aO, s, cG, aP, aQ, aR, cH, aS, cI, cJ, aT int32
	var cK int32
	var j int64
	t = 0
	aU = m.G0
	m.G0 = aU - 32
	aV = m.G0
	if aV < t {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if aW != 0 {
		goto k
	}
l:
	be = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if be == -1 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if bf <= 0 {
		goto e
	}
	O = g + 32
	p = t
m:
	if l1 != 0 {
		goto n
	}
	k = 0
o:
	w = 2
	bh = *(*int32)(unsafe.Add(a, uint32(l0+360+p<<(uint(w)%32))))
	q = bh << (uint(w) % 32)
	P = *(*int32)(unsafe.Add(a, uint32(l0+332+q)))
	x = *(*int32)(unsafe.Add(a, uint32(P)+20))
	Q = g + 68 + x<<(uint(w)%32)
	bi = *(*int32)(unsafe.Add(a, uint32(Q)))
	y = q + (g + 48)
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bi + bj
	bk = Fn22777(m, l0, z)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		goto p
	}
	R = 0
	A = Fn22777(m, l0, z+1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	S = z + A + 2
	bn = Fn22777(m, l0, S)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		b = R
		c = S
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(Q)))
	T = d + 20
	bp = Fn22777(m, l0, T)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto q
	}
	U = d + 21
	br = Fn22777(m, l0, U)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		goto r
	}
	V = d + 22
	bt = Fn22777(m, l0, V)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto s
	}
	W = d + 23
	bv = Fn22777(m, l0, W)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == 0 {
		goto t
	}
	X = d + 24
	bx = Fn22777(m, l0, X)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if bx == 0 {
		goto u
	}
	Y = d + 25
	bz = Fn22777(m, l0, Y)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		goto v
	}
	Z = d + 26
	bB = Fn22777(m, l0, Z)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		goto w
	}
	aa = d + 27
	bD = Fn22777(m, l0, aa)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == 0 {
		goto x
	}
	ab = d + 28
	bF = Fn22777(m, l0, ab)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto y
	}
	ac = d + 29
	bH = Fn22777(m, l0, ac)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		goto z
	}
	ad = d + 30
	bJ = Fn22777(m, l0, ad)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto A
	}
	ae = d + 31
	bL = Fn22777(m, l0, ae)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == 0 {
		goto B
	}
	af = d + 32
	bN = Fn22777(m, l0, af)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		goto C
	}
	ag = d + 33
	bP = Fn22777(m, l0, ag)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto D
	}
	ah = d + 34
	bR = Fn22777(m, l0, ah)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR != 0 {
		goto d
	}
	b = 16384
	c = ah
b:
	ai = 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(x+(l0+228)))))
	if b < ai<<(uint(bT)%32)>>(uint(ai)%32) {
		B = R
		goto f
	}
	aj = A << 2
	ak = 1
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(x+(l0+244)))))
	if ak<<(uint(bU)%32)>>(uint(ak)%32) < b {
		goto E
	}
	B = aj + 4
f:
	*(*int32)(unsafe.Add(a, uint32(y))) = B
	al = int32(uint32(b) >> 1)
	if al != 0 {
		goto F
	}
	D = b
G:
	aq = q + O
	bX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if A != 0 {
		goto H
	}
	ar = D + 1
I:
	*(*int32)(unsafe.Add(a, uint32(aq))) = (bX + ar) & 65535
J:
	if k != 0 {
		goto K
	}
L:
	as = *(*int32)(unsafe.Add(a, uint32(P)+24))
	at = g + 132 + as<<2
	r = 1
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(at)))
	au = 3
	av = bZ + r*au
	b0 = Fn22777(m, l0, av-au)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		goto N
	}
O:
	aR = p + 1
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if aR < cH {
		p = aR
		goto m
	}
e:
	aT = 1
P:
	cK = m.G0
	m.G0 = cK + 32
	return aT
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if G != 0 {
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto R
	}
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < a3 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = -16
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	N = bd
V:
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = N - 1
	goto l
Q:
	N = G
	goto V
a:
	return 0
R:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 24
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.T0[a1].(func(*base.Module, int32))(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto S
T:
	I = t
	u = l0 + 332
	o = g + 48
W:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if a4 != 0 {
		goto X
	}
Y:
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+20))
	i = *(*int32)(unsafe.Add(a, uint32(g+68+a7<<2)))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(i)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(i))) = j
	v = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o-16))) = v
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if a8 == v {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if a9 == 0 {
		goto h
	}
g:
	ba = *(*int32)(unsafe.Add(a, uint32(J)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(g+132+ba<<2)))
	base.MemoryFill(m, bb, int32(0), int32(256))
h:
	K = 4
	L = I + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if L < bc {
		I = L
		u = u + K
		o = o + K
		goto W
	}
	goto U
X:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if a5 != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if a6 != 0 {
		goto h
	}
	goto Y
d:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aS)+20)) = 126
	cI = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m.T0[cI].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = -1
	aT = 1
	goto P
n:
	bg = *(*int32)(unsafe.Add(a, uint32(l1+p<<2)))
	k = bg
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	goto J
q:
	b = 1
	c = T
	goto b
r:
	b = 2
	c = U
	goto b
s:
	b = 4
	c = V
	goto b
t:
	b = 8
	c = W
	goto b
u:
	b = 16
	c = X
	goto b
v:
	b = 32
	c = Y
	goto b
w:
	b = 64
	c = Z
	goto b
x:
	b = 128
	c = aa
	goto b
y:
	b = 256
	c = ab
	goto b
z:
	b = 512
	c = ac
	goto b
A:
	b = 1024
	c = ad
	goto b
B:
	b = 2048
	c = ae
	goto b
C:
	b = 4096
	c = af
	goto b
D:
	b = 8192
	c = ag
	goto b
E:
	B = aj + 12
	goto f
F:
	C = al
	am = b
Z:
	bV = Fn22777(m, l0, c+14)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		goto aa
	}
	an = 0
ab:
	ao = an | am
	ap = int32(uint32(C) >> 1)
	if ap != 0 {
		C = ap
		am = ao
		goto Z
	}
	D = ao
	goto G
aa:
	an = C
	goto ab
H:
	ar = D ^ -1
	goto I
K:
	bY = *(*int32)(unsafe.Add(a, uint32(q+O)))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(bY)
	goto L
N:
	l = av - 1
	n = r
	E = r<<2 + 23881648
ac:
	b2 = Fn22777(m, l0, l-1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		goto ad
	}
	b4 = Fn22777(m, l0, g+196)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = Fn22777(m, l0, l)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto ae
	}
	b8 = Fn22777(m, l0, l)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 == 0 {
		goto af
	}
	ca = *(*int32)(unsafe.Add(a, uint32(at)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0+260+as))))
	if cb < n {
		goto ag
	}
	ax = 189
ah:
	e = ca + ax
	cc = Fn22777(m, l0, e)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	if cc == 0 {
		h = e
		f = 2
		goto c
	}
	ay = e + 1
	ce = Fn22777(m, l0, ay)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce == 0 {
		goto ai
	}
	az = e + 2
	cg = Fn22777(m, l0, az)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	if cg == 0 {
		goto aj
	}
	aA = e + 3
	ci = Fn22777(m, l0, aA)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci == 0 {
		goto ak
	}
	aB = e + 4
	ck = Fn22777(m, l0, aB)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	if ck == 0 {
		goto al
	}
	aC = e + 5
	cm = Fn22777(m, l0, aC)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm == 0 {
		goto am
	}
	aD = e + 6
	co = Fn22777(m, l0, aD)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		goto an
	}
	aE = e + 7
	cq = Fn22777(m, l0, aE)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	if cq == 0 {
		goto ao
	}
	aF = e + 8
	cs = Fn22777(m, l0, aF)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs == 0 {
		goto ap
	}
	aG = e + 9
	cu = Fn22777(m, l0, aG)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 0 {
		goto aq
	}
	aH = e + 10
	cw = Fn22777(m, l0, aH)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto ar
	}
	aI = e + 11
	cy = Fn22777(m, l0, aI)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto as
	}
	aJ = e + 12
	cA = Fn22777(m, l0, aJ)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA == 0 {
		goto at
	}
	aK = e + 13
	cC = Fn22777(m, l0, aK)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	if cC != 0 {
		goto d
	}
	h = aK
	f = 16384
c:
	F = int32(uint32(f) >> 1)
	aL = f
au:
	cE = Fn22777(m, l0, h+14)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != 0 {
		goto av
	}
	aM = 0
aw:
	aN = aM | aL
	aO = int32(uint32(F) >> 1)
	if aO != 0 {
		F = aO
		aL = aN
		goto au
	}
	s = aN
i:
	if k != 0 {
		goto ax
	}
ay:
	if n < 63 {
		r = n + 1
		goto M
	}
	goto O
ad:
	aw = n + 1
	if aw != 64 {
		l = l + 3
		n = aw
		E = E + 4
		goto ac
	}
	goto d
ae:
	s = 0
	goto i
af:
	s = 1
	goto i
ag:
	ax = 217
	goto ah
ai:
	h = ay
	f = 4
	goto c
aj:
	h = az
	f = 8
	goto c
ak:
	h = aA
	f = 16
	goto c
al:
	h = aB
	f = 32
	goto c
am:
	h = aC
	f = 64
	goto c
an:
	h = aD
	f = 128
	goto c
ao:
	h = aE
	f = 256
	goto c
ap:
	h = aF
	f = 512
	goto c
aq:
	h = aG
	f = 1024
	goto c
ar:
	h = aH
	f = 2048
	goto c
as:
	h = aI
	f = 4096
	goto c
at:
	h = aJ
	f = 8192
	goto c
av:
	aM = F
	goto aw
ax:
	cG = *(*int32)(unsafe.Add(a, uint32(E)))
	aP = 1
	if b4 != 0 {
		goto az
	}
	aQ = s + aP
aA:
	*(*uint16)(unsafe.Add(a, uint32(k+cG<<(uint(aP)%32)))) = uint16(aQ)
	goto ay
az:
	aQ = s ^ -1
	goto aA
}
func Fn22838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ds, b, dt, a2, du, dv, dw, dx, a3, a4, a5, dy, a6, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, P, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, a7, dU, a8, a9, dV, dW, Q, dX, dY, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, R, d7, d8, d9, ea, eb, u, ba, bb, bc, ec, ed int32
	var o, ee, c, ef, bd, be, eg, bf, eh, ei, ej, ek, el, bg, bh, em int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, v, eA, bi int32
	var bj, S, T, bk, U, V, bl, W, bm, eB, bn, bo, bp, bq, X, br int32
	var eC, eD, eE, eF, eG, eH, eI, w, eJ, bs, bt, Y, Z, bu, aa, ab int32
	var bv, ac, bw, eK, bx, by, bz, bA, ad, bB, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, bC, ae, bD, bE, bF, bG, af, x, bH, bI, bJ, ag, y, bK int32
	var bL, ah, bM, bN, z, eT, bO, bP, eU, eV, ai, eW, eX, eY, eZ, bQ int32
	var aj, bR, bS, ak, bT, bU, bV, bW, al, A, bX, bY, bZ, am, B, b0 int32
	var b1, an, b2, b3, C, e0, b4, b5, e1, e2, ao, e3, e4, e5, e6, e7 int32
	var e8, e9, b6, b7, b8, fa, fb, b9, ap, ca, cb, cc, cd, aq, D, ce int32
	var cf, cg, ar, E, ch, ci, as, cj, ck, F, fc, cl, cm, fd, fe, at int32
	var ff, fg, cn, co, fh, fi, cp, d, fj, fk, fl, fm, fn, fo, fp int32
	var fq, cq, cr, cs, au, ct, fr, cu, cv, cw, cx, cy, p, av, h, cz int64
	var cA, cB, cC, aw, cD, cE, cF, ax, ay, az, cG, cH, aA, aB, G, aC int64
	var cI, aD, cJ, q, aE, i, cK, cL, cM, cN, aF, cO, cP, cQ, aG, aH int64
	var aI, cR, cS, aJ, aK, H, aL, cT, aM, cU, r, aN, j, cV, cW, cX int64
	var cY, aO, cZ, c0, c1, aP, aQ, aR, c2, c3, aS, aT, I, aU, c4, aV int64
	var c5 int64
	var fs, J, c6, c7, aW, ft, aX, c8, fu, k, s, c9, da, e, db, K float64
	var dc, dd, aY, de, df, l, L, dg, dh, f, di, N, dj, dk, aZ, dl float64
	var a0, dm, n, t, dn, do, g, dp, O, dq, dr, a1 float64
	ds = m.G0
	b = ds - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	if l2 == 0 {
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dt {
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a2&1 == 0 {
		goto z
	}
	a6 = a2
A:
	if a6&2 == 0 {
		goto B
	}
C:
	if 24 <= uint32(l1) {
		goto D
	}
	switch l1 {
	case 0, 5, 9, 12, 13, 14, 21:
		goto E
	case 1, 17:
		goto F
	case 2, 23:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 6:
		goto J
	case 7, 18:
		goto K
	case 8:
		goto L
	case 10, 11:
		goto M
	default:
	case 19:
		goto N
	case 20:
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
b:
	m.G0 = b + 16
	return
z:
	du = *(*int32)(unsafe.Add(a, uint32(l0)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+124))
	m.T0[dv].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dx {
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a3&20 == 4 {
		goto P
	}
	a4 = -12
Q:
	a5 = a4&a3 | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(a5)
	dy = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dy {
		goto b
	}
	a6 = a5
	goto A
a:
	return
P:
	a4 = -10
	goto Q
B:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+128))
	m.T0[dA].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dC {
		goto b
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	dE = dD | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(dE)
	dF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dF {
		goto b
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
c:
	Fn22825(m, l0, l1, d)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+204))
	m.T0[fl].(func(*base.Module, int32, int32, int32))(m, l0, 2, l3)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+204))
	m.T0[fo].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto b
k:
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	d = cp
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
O:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	co = l2 + cn
	*(*int32)(unsafe.Add(a, uint32(b+12))) = co
	if base.B2i32(cn < 0)^base.B2i32(co < l2) != 0 {
		goto S
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn22825(m, l0, 20, fh)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto b
L:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+88))
	e8 = m.T0[e7].(func(*base.Module, int32, int32, int32) int32)(m, l0, 5, l3)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	dl = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	b6 = 1
	b7 = 7
	b8 = base.I32_div_s(e5-b6, b7)
	a0 = float64(6.048e+08)
	dm = base.F64_sub(dl, base.F64_mul(base.F64_convert_i32_s(b8), a0))
	n = base.F64_sub(base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2), a0), dl), dm)
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	fb = base.I32_div_s(e8-fa, b7)
	t = base.F64_mul(base.F64_convert_i32_s(b8+fb+b6), a0)
	r = base.I64_reinterpret_f64(t)
	aN = r << 1
	if aN == 0 {
		goto l
	}
	if base.F64_ne(t, t) != 0 {
		goto l
	}
	j = base.I64_reinterpret_f64(n)
	b9 = 2047
	ap = base.I32_wrap_i64(int64(uint64(j)>>52)) & b9
	if ap != b9 {
		goto T
	}
l:
	dn = base.F64_mul(n, t)
	g = base.F64_div(dn, dn)
d:
	if base.F64_lt(g, float64(0)) != 0 {
		goto U
	}
	dp = g
V:
	O = base.F64_add(dm, dp)
	fc = *(*int32)(unsafe.Add(a, uint32(l3)))
	if fc <= 0 {
		goto W
	}
e:
	goto b
K:
	de = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	eY = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4))
	if l1 == 7 {
		goto X
	}
	bQ = 1
Y:
	aj = eY - bQ
	if aj < 0 {
		goto Z
	}
	bR = aj
aa:
	df = base.F64_add(de, base.F64_mul(base.F64_convert_i32_s(bR), float64(-8.64e+07)))
	l = base.F64_sub(base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2), float64(8.64e+07)), de), df)
	L = float64(6.048e+08)
	q = base.I64_reinterpret_f64(L)
	aE = q << 1
	if aE == 0 {
		goto m
	}
	if base.F64_ne(L, L) != 0 {
		goto m
	}
	i = base.I64_reinterpret_f64(l)
	bS = 2047
	ak = base.I32_wrap_i64(int64(uint64(i)>>52)) & bS
	if ak != bS {
		goto ab
	}
m:
	dg = base.F64_mul(l, L)
	f = base.F64_div(dg, dg)
f:
	if base.F64_lt(f, float64(0)) != 0 {
		goto ac
	}
	di = f
ad:
	N = base.F64_add(di, df)
	e0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e0 <= 0 {
		goto ae
	}
g:
	goto b
J:
	ft = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+88))
	eR = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, 6, l3)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	aX = float64(8.64e+07)
	c8 = base.F64_sub(ft, base.F64_mul(base.F64_convert_i32_s(eO-1), aX))
	fu = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	k = base.F64_sub(base.F64_add(base.F64_mul(base.F64_convert_i32_s(l2), aX), fu), c8)
	s = base.F64_mul(base.F64_convert_i32_s(eR), aX)
	p = base.I64_reinterpret_f64(s)
	av = p << 1
	if av == 0 {
		goto n
	}
	if base.F64_ne(s, s) != 0 {
		goto n
	}
	h = base.I64_reinterpret_f64(k)
	bC = 2047
	ae = base.I32_wrap_i64(int64(uint64(h)>>52)) & bC
	if ae != bC {
		goto af
	}
n:
	c9 = base.F64_mul(k, s)
	e = base.F64_div(c9, c9)
h:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ag
	}
	db = e
ah:
	K = base.F64_add(c8, db)
	eT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if eT <= 0 {
		goto ai
	}
i:
	goto b
H:
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+88))
	w = m.T0[eI].(func(*base.Module, int32, int32, int32) int32)(m, l0, 6, l3)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bs = 7
	bt = w + bs
	Y = eE - int32(uint32(eD)>>3)&15
	if Y < 0 {
		goto aj
	}
	Z = Y
ak:
	bu = 7
	aa = base.I32_rem_s(Z-eF+1, bu)
	if aa < 0 {
		goto al
	}
	ab = aa
am:
	if uint32(ab^7) < uint32(eG) {
		goto an
	}
	bv = 1
ao:
	ac = bv - ab
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eK = base.I32_rem_s(w-bw+Z, int32(7))
	bx = ac + eK
	if bt == bx {
		goto ap
	}
	by = 1
	bz = bt - bx
	cy = base.I64_rem_s(base.I64_extend_i32_s(0-ac)+base.I64_extend_i32_s(bw)+base.I64_extend_i32_s(l2)*7, base.I64_extend_i32_s(bz))
	bA = ac + base.I32_wrap_i64(cy) + base.I32_wrap_i64(cy>>63)&bz
	if bA <= by {
		goto aq
	}
	ad = bA
ar:
	if ad < w {
		goto as
	}
	bB = w
at:
	Fn22825(m, l0, 6, bB)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	Fn22831(m, l0, 2)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	Fn22831(m, l0, 23)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto b
I:
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+88))
	v = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, l0, 5, l3)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bi = 7
	bj = v + bi
	S = ev - int32(uint32(eu)>>3)&15
	if S < 0 {
		goto au
	}
	T = S
av:
	bk = 7
	U = base.I32_rem_s(T-ew+1, bk)
	if U < 0 {
		goto aw
	}
	V = U
ax:
	if uint32(V^7) < uint32(ex) {
		goto ay
	}
	bl = 1
az:
	W = bl - V
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	eB = base.I32_rem_s(v-bm+T, int32(7))
	bn = W + eB
	if bj == bn {
		goto aA
	}
	bo = 1
	bp = bj - bn
	cx = base.I64_rem_s(base.I64_extend_i32_s(0-W)+base.I64_extend_i32_s(bm)+base.I64_extend_i32_s(l2)*7, base.I64_extend_i32_s(bp))
	bq = W + base.I32_wrap_i64(cx) + base.I32_wrap_i64(cx>>63)&bp
	if bq <= bo {
		goto aB
	}
	X = bq
aC:
	if X < v {
		goto aD
	}
	br = v
aE:
	Fn22825(m, l0, 5, br)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto b
N:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bh = l2 + bg
	*(*int32)(unsafe.Add(a, uint32(b+12))) = bh
	if base.B2i32(bg < 0)^base.B2i32(bh < l2) != 0 {
		goto aF
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn22825(m, l0, 19, em)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(l0)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+204))
	m.T0[ep].(func(*base.Module, int32, int32, int32))(m, l0, 2, l3)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(l0)))
	es = *(*int32)(unsafe.Add(a, uint32(er)+204))
	m.T0[es].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto b
F:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if R != 0 {
		u = l2
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+132))
	d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		u = l2
		goto o
	}
	cw = base.I64_extend_i32_s(int32(-1)) * base.I64_extend_i32_s(l2)
	*(*uint32)(unsafe.Add(a, uint32(b+12))) = uint32(cw)
	if uint64(cw-2147483648) < 18446744069414584320 {
		goto R
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = eb
o:
	ba = *(*int32)(unsafe.Add(a, uint32(l0+4+l1<<2)))
	bb = u + ba
	*(*int32)(unsafe.Add(a, uint32(b+8))) = bb
	if base.B2i32(ba < 0)^base.B2i32(bb < u) != 0 {
		goto aG
	}
	if R <= 0 {
		goto aH
	}
aI:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+88))
	o = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o <= 32767 {
		goto aJ
	}
	if 0 < c {
		d = c
		goto c
	}
	goto k
G:
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+88))
	d1 = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, l0, 2, l3)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	fr = int64(*(*int32)(unsafe.Add(a, uint32(l0)+12)))
	cu = base.I64_extend_i32_s(d1 + 1)
	cv = base.I64_rem_s(fr+base.I64_extend_i32_s(l2), cu)
	Fn22825(m, l0, 2, base.I32_wrap_i64(cv>>63&cu+cv))
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+204))
	m.T0[d5].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto b
M:
	fs = Fn22818(m, l0, l3)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	cs = int64(*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4)))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+64))
	dS = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	a7 = dS + 1
	au = base.I64_rem_s(cs+base.I64_extend_i32_s(l2), base.I64_extend_i32_s(a7))
	if au < 0 {
		goto aK
	}
	ct = au
aL:
	J = base.F64_add(fs, base.F64_convert_i64_s((ct-cs)*3600000))
	dU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if dU <= 0 {
		goto aM
	}
j:
	goto b
E:
	dG = *(*int32)(unsafe.Add(a, uint32(l0)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+84))
	P = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+88))
	dL = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l3)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dN {
		goto b
	}
	fq = int64(*(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4)))
	cq = base.I64_extend_i32_s(dL - P + 1)
	cr = base.I64_rem_s(base.I64_extend_i32_s(l2)+(fq-base.I64_extend_i32_s(P)), cq)
	Fn22825(m, l0, l1, P+base.I32_wrap_i64(cr>>63&cq+cr))
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto b
aK:
	ct = base.I64_extend_i32_s(a7 + base.I32_wrap_i64(au))
	goto aL
aN:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto j
aM:
	c6 = float64(1.838821689216e+17)
	if base.F64_gt(J, c6) != 0 {
		goto aO
	}
	c7 = float64(-1.84303902528e+17)
	if base.F64_lt(J, c7) != 0 {
		goto aP
	}
	dV = Fn25718(m, J)
	a = m.M
	if dV != 0 {
		goto aN
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aW = J
	Q = dW
p:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = aW
	dX = Q&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(dX)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	dY = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(dY)
	goto j
aO:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a8&16 != 0 {
		aW = c6
		Q = a8
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto j
aP:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if a9&16 != 0 {
		aW = c7
		Q = a9
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto j
aG:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
aQ:
	if R != 0 {
		d = bc
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+132))
	ej = m.T0[ei].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != 0 {
		goto k
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = el
	goto c
aH:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bc <= 0 {
		goto aQ
	}
	goto aI
aJ:
	if c <= 0 {
		goto aR
	}
	if c <= o {
		d = c
		goto c
	}
	be = 1
	eg = base.I32_rem_s(c-be, o)
	bf = eg + be
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	d = bf
	goto c
aR:
	ef = base.I32_rem_s(c, o)
	bd = ef + o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	d = bd
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
au:
	T = S + bi
	goto av
aw:
	V = U + bk
	goto ax
ay:
	bl = 8
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
aB:
	X = bo
	goto aC
aD:
	br = X
	goto aE
aj:
	Z = Y + bs
	goto ak
al:
	ab = aa + bu
	goto am
an:
	bv = 8
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
aq:
	ad = by
	goto ar
as:
	bB = ad
	goto at
af:
	cz = h << 1
	if uint64(cz) <= uint64(av) {
		goto aS
	}
	bD = base.I32_wrap_i64(int64(uint64(p)>>52)) & 2047
	if ae == 0 {
		goto aT
	}
	x = ae
	aw = h&4503599627370495 | 4503599627370496
aU:
	if bD == 0 {
		goto aV
	}
	y = bD
	ax = p&4503599627370495 | 4503599627370496
aW:
	if y < x {
		goto aX
	}
	aA = aw
	ah = x
aY:
	aB = aA - ax
	if aB < 0 {
		G = aA
		goto q
	}
	if aB != 0 {
		G = aB
		goto q
	}
	e = base.F64_mul(k, float64(0))
	goto h
aS:
	if av == cz {
		goto aZ
	}
	da = k
a0:
	e = da
	goto h
aZ:
	da = base.F64_mul(k, float64(0))
	goto a0
aT:
	bE = 0
	cA = h << 12
	if 0 <= cA {
		goto a1
	}
	af = bE
a2:
	x = af
	aw = h << (uint(base.I64_extend_i32_u(1-af)) % 64)
	goto aU
a1:
	cB = cA
	bF = bE
a3:
	bG = bF - 1
	cC = cB << 1
	if 0 <= cC {
		cB = cC
		bF = bG
		goto a3
	}
	af = bG
	goto a2
aV:
	bH = 0
	cD = p << 12
	if 0 <= cD {
		goto a4
	}
	ag = bH
a5:
	y = ag
	ax = p << (uint(base.I64_extend_i32_u(1-ag)) % 64)
	goto aW
a4:
	cE = cD
	bI = bH
a6:
	bJ = bI - 1
	cF = cE << 1
	if 0 <= cF {
		cE = cF
		bI = bJ
		goto a6
	}
	ag = bJ
	goto a5
aX:
	ay = aw
	bK = x
a7:
	az = ay - ax
	if az < 0 {
		cG = ay
		goto r
	}
	if az != 0 {
		cG = az
		goto r
	}
	e = base.F64_mul(k, float64(0))
	goto h
a8:
	aA = cH
	ah = y
	goto aY
r:
	cH = cG << 1
	bL = bK - 1
	if y < bL {
		ay = cH
		bK = bL
		goto a7
	}
	goto a8
q:
	if uint64(G) <= 4503599627370495 {
		goto a9
	}
	aD = G
	z = ah
ba:
	if 0 < z {
		goto bb
	}
	cJ = int64(uint64(aD) >> (uint(base.I64_extend_i32_u(1-z)) % 64))
bc:
	e = base.F64_reinterpret_i64(cJ | h&int64(-9223372036854775807-1))
	goto h
a9:
	aC = G
	bM = ah
bd:
	bN = bM - 1
	cI = aC << 1
	if uint64(aC) < 2251799813685248 {
		aC = cI
		bM = bN
		goto bd
	}
	aD = cI
	z = bN
	goto ba
bb:
	cJ = aD - 4503599627370496 | base.I64_extend_i32_u(z)<<52
	goto bc
ag:
	db = base.F64_add(e, s)
	goto ah
be:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
ai:
	dc = float64(1.838821689216e+17)
	if base.F64_gt(K, dc) != 0 {
		goto bf
	}
	dd = float64(-1.84303902528e+17)
	if base.F64_lt(K, dd) != 0 {
		goto bg
	}
	eU = Fn25718(m, K)
	a = m.M
	if eU != 0 {
		goto be
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aY = K
	ai = eV
s:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = aY
	eW = ai&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(eW)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	eX = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(eX)
	goto i
bf:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bO&16 != 0 {
		aY = dc
		ai = bO
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
bg:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if bP&16 != 0 {
		aY = dd
		ai = bP
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
X:
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	bQ = int32(uint32(eZ)>>3) & 15
	goto Y
Z:
	bR = aj + 7
	goto aa
ab:
	cK = i << 1
	if uint64(cK) <= uint64(aE) {
		goto bh
	}
	bT = base.I32_wrap_i64(int64(uint64(q)>>52)) & 2047
	if ak == 0 {
		goto bi
	}
	A = ak
	aF = i&4503599627370495 | 4503599627370496
bj:
	if bT == 0 {
		goto bk
	}
	B = bT
	aG = q&4503599627370495 | 4503599627370496
bl:
	if B < A {
		goto bm
	}
	aJ = aF
	an = A
bn:
	aK = aJ - aG
	if aK < 0 {
		H = aJ
		goto t
	}
	if aK != 0 {
		H = aK
		goto t
	}
	f = base.F64_mul(l, float64(0))
	goto f
bh:
	if aE == cK {
		goto bo
	}
	dh = l
bp:
	f = dh
	goto f
bo:
	dh = base.F64_mul(l, float64(0))
	goto bp
bi:
	bU = 0
	cL = i << 12
	if 0 <= cL {
		goto bq
	}
	al = bU
br:
	A = al
	aF = i << (uint(base.I64_extend_i32_u(1-al)) % 64)
	goto bj
bq:
	cM = cL
	bV = bU
bs:
	bW = bV - 1
	cN = cM << 1
	if 0 <= cN {
		cM = cN
		bV = bW
		goto bs
	}
	al = bW
	goto br
bk:
	bX = 0
	cO = q << 12
	if 0 <= cO {
		goto bt
	}
	am = bX
bu:
	B = am
	aG = q << (uint(base.I64_extend_i32_u(1-am)) % 64)
	goto bl
bt:
	cP = cO
	bY = bX
bv:
	bZ = bY - 1
	cQ = cP << 1
	if 0 <= cQ {
		cP = cQ
		bY = bZ
		goto bv
	}
	am = bZ
	goto bu
bm:
	aH = aF
	b0 = A
bw:
	aI = aH - aG
	if aI < 0 {
		cR = aH
		goto u
	}
	if aI != 0 {
		cR = aI
		goto u
	}
	f = base.F64_mul(l, float64(0))
	goto f
bx:
	aJ = cS
	an = B
	goto bn
u:
	cS = cR << 1
	b1 = b0 - 1
	if B < b1 {
		aH = cS
		b0 = b1
		goto bw
	}
	goto bx
t:
	if uint64(H) <= 4503599627370495 {
		goto by
	}
	aM = H
	C = an
bz:
	if 0 < C {
		goto bA
	}
	cU = int64(uint64(aM) >> (uint(base.I64_extend_i32_u(1-C)) % 64))
bB:
	f = base.F64_reinterpret_i64(cU | i&int64(-9223372036854775807-1))
	goto f
by:
	aL = H
	b2 = an
bC:
	b3 = b2 - 1
	cT = aL << 1
	if uint64(aL) < 2251799813685248 {
		aL = cT
		b2 = b3
		goto bC
	}
	aM = cT
	C = b3
	goto bz
bA:
	cU = aM - 4503599627370496 | base.I64_extend_i32_u(C)<<52
	goto bB
ac:
	di = base.F64_add(f, float64(6.048e+08))
	goto ad
bD:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
ae:
	dj = float64(1.838821689216e+17)
	if base.F64_gt(N, dj) != 0 {
		goto bE
	}
	dk = float64(-1.84303902528e+17)
	if base.F64_lt(N, dk) != 0 {
		goto bF
	}
	e1 = Fn25718(m, N)
	a = m.M
	if e1 != 0 {
		goto bD
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aZ = N
	ao = e2
v:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = aZ
	e3 = ao&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(e3)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	e4 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(e4)
	goto g
bE:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if b4&16 != 0 {
		aZ = dj
		ao = b4
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
bF:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if b5&16 != 0 {
		aZ = dk
		ao = b5
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
T:
	cV = j << 1
	if uint64(cV) <= uint64(aN) {
		goto bG
	}
	ca = base.I32_wrap_i64(int64(uint64(r)>>52)) & 2047
	if ap == 0 {
		goto bH
	}
	D = ap
	aO = j&4503599627370495 | 4503599627370496
bI:
	if ca == 0 {
		goto bJ
	}
	E = ca
	aP = r&4503599627370495 | 4503599627370496
bK:
	if E < D {
		goto bL
	}
	aS = aO
	as = D
bM:
	aT = aS - aP
	if aT < 0 {
		I = aS
		goto w
	}
	if aT != 0 {
		I = aT
		goto w
	}
	g = base.F64_mul(n, float64(0))
	goto d
bG:
	if aN == cV {
		goto bN
	}
	do = n
bO:
	g = do
	goto d
bN:
	do = base.F64_mul(n, float64(0))
	goto bO
bH:
	cb = 0
	cW = j << 12
	if 0 <= cW {
		goto bP
	}
	aq = cb
bQ:
	D = aq
	aO = j << (uint(base.I64_extend_i32_u(1-aq)) % 64)
	goto bI
bP:
	cX = cW
	cc = cb
bR:
	cd = cc - 1
	cY = cX << 1
	if 0 <= cY {
		cX = cY
		cc = cd
		goto bR
	}
	aq = cd
	goto bQ
bJ:
	ce = 0
	cZ = r << 12
	if 0 <= cZ {
		goto bS
	}
	ar = ce
bT:
	E = ar
	aP = r << (uint(base.I64_extend_i32_u(1-ar)) % 64)
	goto bK
bS:
	c0 = cZ
	cf = ce
bU:
	cg = cf - 1
	c1 = c0 << 1
	if 0 <= c1 {
		c0 = c1
		cf = cg
		goto bU
	}
	ar = cg
	goto bT
bL:
	aQ = aO
	ch = D
bV:
	aR = aQ - aP
	if aR < 0 {
		c2 = aQ
		goto x
	}
	if aR != 0 {
		c2 = aR
		goto x
	}
	g = base.F64_mul(n, float64(0))
	goto d
bW:
	aS = c3
	as = E
	goto bM
x:
	c3 = c2 << 1
	ci = ch - 1
	if E < ci {
		aQ = c3
		ch = ci
		goto bV
	}
	goto bW
w:
	if uint64(I) <= 4503599627370495 {
		goto bX
	}
	aV = I
	F = as
bY:
	if 0 < F {
		goto bZ
	}
	c5 = int64(uint64(aV) >> (uint(base.I64_extend_i32_u(1-F)) % 64))
b0:
	g = base.F64_reinterpret_i64(c5 | j&int64(-9223372036854775807-1))
	goto d
bX:
	aU = I
	cj = as
b1:
	ck = cj - 1
	c4 = aU << 1
	if uint64(aU) < 2251799813685248 {
		aU = c4
		cj = ck
		goto b1
	}
	aV = c4
	F = ck
	goto bY
bZ:
	c5 = aV - 4503599627370496 | base.I64_extend_i32_u(F)<<52
	goto b0
U:
	dp = base.F64_add(g, t)
	goto V
b2:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
W:
	dq = float64(1.838821689216e+17)
	if base.F64_gt(O, dq) != 0 {
		goto b3
	}
	dr = float64(-1.84303902528e+17)
	if base.F64_lt(O, dr) != 0 {
		goto b4
	}
	fd = Fn25718(m, O)
	a = m.M
	if fd != 0 {
		goto b2
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	a1 = O
	at = fe
y:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = a1
	ff = at&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ff)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	fg = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(fg)
	goto e
b3:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if cl&16 != 0 {
		a1 = dq
		at = cl
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
b4:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if cm&16 != 0 {
		a1 = dr
		at = cm
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
S:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
}
func Fn22840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, aQ, b, aR, p, aS, aT, N, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, q, O, a5, a6, a7, a8, a9, P, Q, R, ba, S, bb int32
	var bc, bd, be, bf, bg, bh, r, T, U, bi, bj, bk, bl, bm, bn, bo int32
	var bp, V, bq, br, bs, bt, W, X, Y, bu, s, bv, bw, bx, by, bz int32
	var Z, bA, t, bB, bC, bD, bE, bF, aa, ab, ac, bG, u, bH, bI, bJ int32
	var bK, bL, ad, bM, v, bN, bO, bP, bQ, bR, ae, af, ag, bS, w, bT int32
	var bU, bV, bW, bX, ah, bY, x, ai, bZ, b0, b1, b2, aj, ak, al, b3 int32
	var g, b4, y, b5, am, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, an int32
	var cg, ch, ci, cj, ao, ap, aq, ck, h, cl, z, cm, cn, e, ar, co int32
	var cp, cq, cr, as, A, cs, at, ct, f, cu, au, av, cv, cw, B, cx int32
	var cy, cz, cA, cB, cC, aw, ax, cD, cE, C, cF, cG, cH, ay, az, cI int32
	var cJ, D, cK, cL, cM, cN, cO, cP, aA, aB, cQ, cR, E, cS, cT int32
	var i, F, aC, cU, j, aD, G, k, aE, cV, l, aF, H, c, n, aG float64
	var aH, I, aI, aJ, J, aK, aL, K, cW, aM, o, aN, aO, L float64
	var aP int64
	d = 0
	aQ = m.G0
	b = aQ - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if d < aR {
		goto a
	}
	if 24 <= uint32(l1) {
		goto q
	}
	if l2 == 0 {
		goto a
	}
	i = base.F64_convert_i32_s(l2)
	switch l1 {
	case 0:
		goto r
	case 1, 17:
		goto s
	case 2, 19, 23:
		goto d
	case 3, 4, 8:
		F = float64(6.048e+08)
		goto j
	case 5, 6, 7, 18, 20:
		goto t
	case 9:
		goto u
	case 10, 11:
		goto v
	case 12:
		goto w
	case 13:
		goto x
	case 14, 21:
		k = i
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
a:
	m.G0 = b + 16
	return
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
c:
	if e == ai {
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	ar = bB + bN
	co = Fn22823(m, l0, 16, l3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	cq = Fn22823(m, l0, 15, l3)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	as = co + cq
	if ar == as {
		goto a
	}
	A = ar - as
	if 0 <= A {
		goto y
	}
	at = 0
	ct = base.I32_rem_u_s(at-A, int32(86400000))
	f = at - ct
z:
	if f != 0 {
		goto A
	}
B:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	switch cB & 7 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
		goto a
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = d
	goto c
e:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if an&1 == 0 {
		goto H
	}
	h = an
I:
	aE = float64(1.838821689216e+17)
	cV = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	l = base.F64_add(k, cV)
	if base.F64_gt(l, aE) != 0 {
		goto J
	}
	aF = float64(-1.84303902528e+17)
	if base.F64_lt(l, aF) != 0 {
		goto K
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l)&9223372036854775807) {
		goto F
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	z = cl
	H = l
k:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = H
	cm = z&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(cm)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	cn = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cn)
	goto a
v:
	k = base.F64_mul(i, float64(3.6e+06))
	goto e
j:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if V&1 == 0 {
		goto L
	}
	s = V
M:
	if s&2 == 0 {
		goto N
	}
	t = s
O:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if t&1 == 0 {
		goto P
	}
	u = t
Q:
	if u&2 == 0 {
		goto R
	}
	v = u
S:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if v&1 == 0 {
		goto T
	}
	w = v
U:
	if w&2 == 0 {
		goto V
	}
	x = w
W:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if x&1 == 0 {
		goto X
	}
	g = x
Y:
	aC = float64(1.838821689216e+17)
	cU = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	j = base.F64_add(base.F64_mul(F, i), cU)
	if base.F64_gt(j, aC) != 0 {
		goto Z
	}
	aD = float64(-1.84303902528e+17)
	if base.F64_lt(j, aD) != 0 {
		goto aa
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(j)&9223372036854775807) {
		goto G
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	y = b4
	G = j
l:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = G
	b5 = y&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(b5)
	am = 0
	base.MemoryFill(m, l0+4, am, int32(120))
	b6 = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if am < b7 {
		e = d
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+128))
	m.T0[b9].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cb {
		e = d
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	cd = cc | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(cd)
	ce = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ce {
		e = d
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = cf
	goto c
u:
	F = float64(4.32e+07)
	goto j
x:
	k = base.F64_mul(i, float64(1000))
	goto e
w:
	k = base.F64_mul(i, float64(60000))
	goto e
t:
	F = float64(8.64e+07)
	goto j
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	O = q | 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(O)
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a5 {
		goto a
	}
	if q&1 == 0 {
		goto ab
	}
	S = O
ac:
	if S&2 == 0 {
		goto ad
	}
ae:
	r = *(*int32)(unsafe.Add(a, uint32(l0+l1<<2)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = r + T
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if base.B2i32(T < 0)^base.B2i32(U < r) != 0 {
		goto af
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn22825(m, l0, l1, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+204))
	m.T0[bl].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if q&16 != 0 {
		goto a
	}
	Fn22824(m, l0, l3)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bp = bo & 239
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bp)
	goto a
s:
	aZ = Fn22823(m, l0, 0, l3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+132))
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	if a3 == 0 {
		goto d
	}
	aP = base.I64_extend_i32_s(int32(-1)) * base.I64_extend_i32_s(l2)
	*(*uint32)(unsafe.Add(a, uint32(b+12))) = uint32(aP)
	if base.B2i32(uint64(aP-2147483648) < 18446744069414584320) == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
r:
	p = Fn22823(m, l0, 0, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aT {
		goto a
	}
	N = p + l2
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if base.B2i32(l2 < 0)^base.B2i32(N < p) != 0 {
		goto ag
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn22825(m, l0, 0, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+204))
	m.T0[aX].(func(*base.Module, int32, int32, int32))(m, l0, 0, l3)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		goto a
	}
b:
	return
ag:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
ab:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+124))
	m.T0[a7].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a9 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if P&20 == 4 {
		goto ah
	}
	Q = -12
ai:
	R = Q&P | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(R)
	ba = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ba {
		goto a
	}
	S = R
	goto ac
ah:
	Q = -10
	goto ai
ad:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	m.T0[bc].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < be {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	bg = bf | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bh {
		goto a
	}
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
L:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+124))
	m.T0[br].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bt {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if W&20 == 4 {
		goto aj
	}
	X = -12
ak:
	Y = X&W | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(Y)
	bu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bu {
		goto a
	}
	s = Y
	goto M
aj:
	X = -10
	goto ak
N:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+128))
	m.T0[bw].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < by {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	Z = bz | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(Z)
	bA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bA {
		goto a
	}
	t = Z
	goto O
P:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+124))
	m.T0[bD].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bF {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aa&20 == 4 {
		goto al
	}
	ab = -12
am:
	ac = ab&aa | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ac)
	bG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bG {
		goto a
	}
	u = ac
	goto Q
al:
	ab = -10
	goto am
R:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	m.T0[bI].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bK {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ad = bL | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ad)
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bM {
		goto a
	}
	v = ad
	goto S
T:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+124))
	m.T0[bP].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bR {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ae&20 == 4 {
		goto an
	}
	af = -12
ao:
	ag = af&ae | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ag)
	bS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bS {
		goto a
	}
	w = ag
	goto U
an:
	af = -10
	goto ao
V:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+128))
	m.T0[bU].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bW {
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	ah = bX | 6
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(ah)
	bY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bY {
		goto a
	}
	x = ah
	goto W
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+124))
	m.T0[b0].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b2 {
		e = d
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aj&20 == 4 {
		goto ap
	}
	ak = -12
aq:
	al = ak&aj | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(al)
	b3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b3 {
		e = d
		goto c
	}
	g = al
	goto Y
ap:
	ak = -10
	goto aq
Z:
	if g&16 != 0 {
		y = g
		G = aC
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = d
	goto c
aa:
	if g&16 != 0 {
		y = g
		G = aD
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = d
	goto c
H:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+124))
	m.T0[ch].(func(*base.Module, int32, int32))(m, l0, l3)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cj {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ao&20 == 4 {
		goto ar
	}
	ap = -12
as:
	aq = ap&ao | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aq)
	ck = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ck {
		goto a
	}
	h = aq
	goto I
ar:
	ap = -10
	goto as
J:
	if h&16 != 0 {
		z = h
		H = aE
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
K:
	if h&16 != 0 {
		z = h
		H = aF
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
y:
	cs = base.I32_rem_u_s(A, int32(86400000))
	f = cs
	goto z
A:
	n = base.F64_add(c, base.F64_convert_i32_s(f))
	cu = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cu <= 0 {
		goto at
	}
f:
	cz = Fn22823(m, l0, 21, l3)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	if cz == ai {
		goto a
	}
	goto B
au:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
at:
	aG = float64(1.838821689216e+17)
	if base.F64_gt(n, aG) != 0 {
		goto av
	}
	aH = float64(-1.84303902528e+17)
	if base.F64_lt(n, aH) != 0 {
		goto aw
	}
	cv = Fn25718(m, n)
	a = m.M
	if cv != 0 {
		goto au
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	I = n
	B = cw
m:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = I
	cx = B&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(cx)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	cy = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cy)
	goto f
av:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if au&16 != 0 {
		I = aG
		B = au
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
aw:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if av&16 != 0 {
		I = aH
		B = av
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
E:
	if 0 < f {
		goto ax
	}
	aM = c
ay:
	cM = Fn22841(m, l0, aM, b, l3)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto b
	}
	if cM == 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cO {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)))
	cP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cP <= 0 {
		goto az
	}
g:
	goto a
C:
	if 0 <= f {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cH <= 0 {
		goto aA
	}
h:
	goto a
D:
	if f <= 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cC <= 0 {
		goto aB
	}
i:
	goto a
aC:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
aB:
	aI = float64(1.838821689216e+17)
	if base.F64_gt(c, aI) != 0 {
		goto aD
	}
	aJ = float64(-1.84303902528e+17)
	if base.F64_lt(c, aJ) != 0 {
		goto aE
	}
	cD = Fn25718(m, c)
	a = m.M
	if cD != 0 {
		goto aC
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	J = c
	C = cE
n:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = J
	cF = C&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(cF)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	cG = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cG)
	goto i
aD:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aw&16 != 0 {
		J = aI
		C = aw
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
aE:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ax&16 != 0 {
		J = aJ
		C = ax
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
aF:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
aA:
	aK = float64(1.838821689216e+17)
	if base.F64_gt(c, aK) != 0 {
		goto aG
	}
	aL = float64(-1.84303902528e+17)
	if base.F64_lt(c, aL) != 0 {
		goto aH
	}
	cI = Fn25718(m, c)
	a = m.M
	if cI != 0 {
		goto aF
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	K = c
	D = cJ
o:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = K
	cK = D&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(cK)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	cL = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cL)
	goto h
aG:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if ay&16 != 0 {
		K = aK
		D = ay
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
aH:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if az&16 != 0 {
		K = aL
		D = az
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
ax:
	cW = *(*float64)(unsafe.Add(a, uint32(l0)+128))
	aM = cW
	goto ay
aI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
az:
	aN = float64(1.838821689216e+17)
	if base.F64_gt(o, aN) != 0 {
		goto aJ
	}
	aO = float64(-1.84303902528e+17)
	if base.F64_lt(o, aO) != 0 {
		goto aK
	}
	cQ = Fn25718(m, o)
	a = m.M
	if cQ != 0 {
		goto aI
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	L = o
	E = cR
p:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = L
	cS = E&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(cS)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	cT = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(cT)
	goto g
aJ:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aA&16 != 0 {
		L = aN
		E = aA
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
aK:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aB&16 != 0 {
		L = aO
		E = aB
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
}
func Fn23663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ap, aq, y, ar, as, at, au, b, av, i, L, j, aw, n, N, s int32
	var O, ax, P, Q, R, c, g, h, S, ay, az, z, o, t, k, A int32
	var e, B, T, aA, aB, aC, aD, aE, U, C, aF, aG, V, aH, aI, W int32
	var X, aJ, aK, D, aL, aM, Y, E, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, Z, a4, aa, ab, a5, a6, ac int32
	var ad, F, a7, a8, a9, ba, bb, bc, bd, be, G, H, bf, d, bg, ae int32
	var u, bh, f, I, v, bi, af, bj, bk, bl, bm, bn, bo, bp, bq, w int32
	var x, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, ag, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, p, bM, l, bN, ah, bO, bP, bQ, bR int32
	var bS, ai, bT, bU, bV, bW, aj, ak, J, bX, bY, al, bZ, b0, K, b1 int32
	var q, am, an, b2, b3, ao, r, b4, b5, b6, b7 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aJ, aL, aP, aX, aZ, a1, a5, a9, bh, bj, br, bt, bw, by, bA, bC
	_, _, _, _, _ = bO, bR, bT, bV, bX
	ap = m.G0
	m.G0 = ap - 32
	aq = m.G0
	if aq < 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != 0 {
		goto j
	}
k:
	au = m.G0
	b = au - 352
	m.G0 = b
	av = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	if av == 0 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 67108863 < uint32(i) {
		goto m
	}
	L = i<<6 | 4
n:
	j = Fn25405(m, L)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if j != 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b0 <= 0 {
		goto p
	}
q:
	K = l2 + 204
d:
	m.G0 = b + 352
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = K
	b1 = m.G0
	m.G0 = b1 + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	m.T0[as].(func(*base.Module, int32, int32, int32, int32))(m, y, l1, l2, l3)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto k
	}
a:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 16
	K = l2 + 204
	goto d
m:
	L = -1
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	n = j + 4
	if i == 0 {
		goto e
	}
	N = i & 7
	if N != 0 {
		goto r
	}
	R = n
s:
	if uint32((i-1)&67108863) < 7 {
		goto e
	}
	c = R
t:
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(c+452))) = uint16(g)
	h = 24307284
	*(*int32)(unsafe.Add(a, uint32(c+448))) = h
	*(*uint16)(unsafe.Add(a, uint32(c+388))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c+384))) = h
	*(*uint16)(unsafe.Add(a, uint32(c+324))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c+320))) = h
	*(*uint16)(unsafe.Add(a, uint32(c+260))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c+256))) = h
	*(*uint16)(unsafe.Add(a, uint32(c+196))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c+192))) = h
	*(*uint16)(unsafe.Add(a, uint32(c+132))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c+128))) = h
	*(*uint16)(unsafe.Add(a, uint32(c+68))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c - -64))) = h
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	S = c + 512
	if S != n+i<<6 {
		c = S
		goto t
	}
e:
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ay <= 0 {
		goto u
	}
	aj = l2 + 204
v:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if ak != 0 {
		goto w
	}
x:
	Fn24872(m, j)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	K = aj
	goto d
r:
	s = n
	O = N
y:
	ax = 2
	*(*uint16)(unsafe.Add(a, uint32(s+4))) = uint16(ax)
	*(*int32)(unsafe.Add(a, uint32(s))) = 24307284
	P = s - -64
	Q = O - 1
	if Q != 0 {
		s = P
		O = Q
		goto y
	}
	R = P
	goto s
u:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	if 0 < az {
		goto z
	}
A:
	bF = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+292)) = uint16(bF)
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 24307284
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn23404(m, bG, n, bH, b+288, l3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(bJ)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 24307284
	Fn25954(m, b+136, b+288, 0, 1, l3)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bL {
		goto B
	}
	p = b + 28
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(p))) = l0 + 4
	bM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	b4 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b4
	l = Fn23714(m, b+40, b+136, 0, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ah = l + 4
	bO = Fn26655(m, l2+244, ah)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 23910712
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+92))
	*(*int32)(unsafe.Add(a, uint32(l2)+332)) = bQ
	b5 = *(*int64)(unsafe.Add(a, uint32(l)+84))
	*(*int64)(unsafe.Add(a, uint32(l2)+324)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l)+76))
	*(*int64)(unsafe.Add(a, uint32(l2)+316)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l)+68))
	*(*int64)(unsafe.Add(a, uint32(l2)+308)) = b7
	bR = Fn26647(m, ah)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ai = l2 + 240
C:
	bT = Fn25953(m, b+136)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn26647(m, b+288)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aj = ai
	goto v
z:
	z = 0
	o = z
	t = n
	k = z
	A = z
D:
	e = b + 288
	q = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = q
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(B)
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(B)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = q
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23908372
	T = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	if o != 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+392))
	if o == aB {
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(T)))
	ao = b2
F:
	Fn23546(m, e, ao)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z == 0 {
		goto G
	}
	Fn24254(m, b+40, Z, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aa = Fn24664(m, b+40)
	a = m.M
	if aa < 0 {
		goto H
	}
	ab = aa
I:
	a5 = Fn26647(m, b+40)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ac = ab
J:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = Fn26640(m, b+136, ad+ac<<6+k)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if a8&1 == 0 {
		goto f
	}
	a9 = Fn26653(m, F, ad+k+320)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if bb&1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
f:
	bc = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 24307284
	Fn25954(m, b+40, F, 0, 1, l3)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 24307336
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b + 224
	G = b + 204
	H = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H < bf {
		w = H
		x = 1
		goto c
	}
	d = Fn25405(m, 368)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if d == 0 {
		goto K
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 23895680
	bh = Fn23205(m, d+4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = u
	*(*uint8)(unsafe.Add(a, uint32(d)+148)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = d + 152
	*(*uint8)(unsafe.Add(a, uint32(d)+136)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23911364
	f = d + 288
	r = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(I)
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = r
	*(*uint16)(unsafe.Add(a, uint32(f)+56)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(f))) = 23908372
	v = d + 352
	bi = 17
	*(*uint8)(unsafe.Add(a, uint32(v)+10)) = uint8(bi)
	af = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(v))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 9355702
	bj = Fn23533(m, f, e)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn23587(m, l0+24, d, l3)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bm <= 0 {
		w = d
		x = u
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	m.T0[bo].(func(*base.Module, int32))(m, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = 0
	x = bq
c:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(G))) = 23911332
	br = Fn23394(m, b+204, b+216, l3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn23758(m, b+204)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn25955(m, b+40, b+224, t, l3)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn26647(m, b+224)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn25953(m, b+40)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn26647(m, F)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
L:
	bC = Fn23530(m, e)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ag = o + 1
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	if ag < bE {
		o = ag
		t = t - -64
		k = k + 768
		A = A + 8
		goto D
	}
	goto A
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = Fn23532(m, b+136, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn23833(m, l2+96, C, l3)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	V = 5
	if U == 0 {
		D = V
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aH {
		D = V
		goto g
	}
	Fn24254(m, b+40, U, C)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = Fn24664(m, b+40)
	a = m.M
	if W < 0 {
		goto M
	}
	X = W
N:
	aJ = Fn26647(m, b+40)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	D = X
g:
	aL = Fn23530(m, C)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = Fn26640(m, b+136, Y+D<<6+k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if aO&1 == 0 {
		goto h
	}
	aP = Fn26653(m, E, Y+k+320)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if aR&1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
h:
	aS = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 24307284
	Fn25954(m, b+40, E, 0, 1, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 23909790
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 24307284
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	Fn26687(m, b+224, b+16)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn25955(m, b+40, b+224, t, l3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn26647(m, b+224)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn25953(m, b+40)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn26647(m, E)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto L
O:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aC&1 == 0 {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	aE = aD ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(aE)
	goto b
E:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+392))
	if o == aA {
		goto O
	}
	am = *(*int64)(unsafe.Add(a, uint32(T+A)))
	an = am >> 63
	ao = am ^ an - an
	goto F
M:
	X = 5
	goto N
G:
	ac = 5
	goto J
H:
	ab = 5
	goto I
K:
	ae = 7
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae
	w = H
	x = ae
	goto c
B:
	ai = l2 + 204
	goto C
w:
	J = ak << 6
P:
	bX = Fn26647(m, J+(j-60))
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	al = J + -64
	if al != 0 {
		J = al
		goto P
	}
	goto x
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto q
}
func Fn24368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var dy, c, dz, dA, bJ, dB, bK, bL, dC, aB, aC, dD, aD, i, bM, t int32
	var b, P, d, dE, u, dF, bN, dG, dH, dI, dJ, dK, dL, v, dM, bO int32
	var dN, dO, dP, bP, dQ, dR, dS, bQ, dT, dU, w, dV, dW, l, dX, dY int32
	var dZ, d0, d1, d2, bR, aE, d3, d4, n, d5, d6, bS, bT, aF, d7, Q int32
	var d8, d9, ea, eb, ec, ed, bU, ee, bV, ef, bW, aG, eg, aH, bX, eh int32
	var bY, ei, ej, bZ, ek, el, em, en, eo, ep, eq, b0, b1, er, b2, es int32
	var b3, aI, et, aJ, b4, eu, b5, ev, R, b6, b7, ew, b8, b9, ex, ca int32
	var S, aK, cb, cc, aL, j, cd, o, ey, x, ez, ce, aM, cf, eA, f int32
	var eB, y, eC, cg, aN, T, eD, z, ch, ci, aO, U, V, W, X, cj int32
	var ck, Y, Z, aP, aa, cl, aQ, eE, aR, ab, aS, aT, A, ac, aU, aV int32
	var ad, cm, cn, co, aW, aX, aY, aZ, a0, B, cp, cq, cr, cs, eF, ct int32
	var cu, eG, eH, eI, eJ, eK, eL, eM, a1, a2, eN, cv, a3, cw, ae, cx int32
	var cy, cz, eO, cA, cB, eP, cC, af, a4, cD, cE, a5, cF, p, eQ, C int32
	var eR, cG, a6, cH, eS, g, eT, D, eU, cI, a7, ag, eV, E, cJ, cK int32
	var a8, ah, ai, aj, ak, cL, cM, al, am, a9, an, cN, ba, eW, bb, ao int32
	var bc, bd, F, ap, be, bf, aq, cO, cP, cQ, bg, bh, bi, bj, bk, G int32
	var cR, cS, cT, cU, eX, cV, ar, cW, eY, eZ, e0, e1, e2, e3, cX, e4 int32
	var e5, bl, q, e6, e7, e8, e9, cY, fa, fb, fc, cZ, fd, fe, H, as int32
	var c0, ff, fg, fh, fi, c1, at, c2, fj, fk, fl, fm, I, c3, fn, fo int32
	var c4, bm, bn, fp, fq, fr, au, fs, ft, av, fu, fv, fw, fx, fy, fz int32
	var fA, fB, c5, bo, fC, fD, fE, bp, c6, bq, br, fF, fG, fH, aw, c7 int32
	var k, fI, e, fJ, c8, c9, fK, fL, da, fM, db, dc, fN, fO, dd, fP int32
	var de, df, fQ, fR, fS, fT, fU, fV, J, ax, K, fW, dg, r, fX, fY int32
	var fZ, f0, f1, f2, bs, f3, f4, f5, h, bt, dh, bu, f6, ay, f7, bv int32
	var bw, f8, L, di, bx, dj, f9, by, az, bz, dk, dl, dm, s, ga, dn int32
	var bA, gb, N, gc, bB, bC, do, dp, bD, dq, bE, dr, ds, dt, du, dv int32
	var O, bF, aA, gd, ge, bG, gf, gg, gh, bH, dw, gi, gj, gk, gl, gm int32
	var gn, gp, bI, gq, gr, gs, gt, dx, gu, gv, gw, gx int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ec, ep, eK, e2, e4, fv, fA, fQ, fY, gi, gk, gn, gq, gs, gu, gw
	dy = m.G0
	c = dy - 208
	m.G0 = c
	dz = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < dz {
		goto c
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if uint32(dA) <= 31 {
		goto R
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bJ != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 27
c:
	m.G0 = c + 208
	return
R:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
U:
	bK = 1
	bL = 0
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aB < bL {
		goto V
	}
	aC = aB >> 5
W:
	if uint32(aC) <= uint32(bL) {
		t = 65535
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if aB&2 != 0 {
		goto X
	}
	aD = dD
Y:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(aD+0))))
	if i&63488 != 55296 {
		t = i
		goto d
	}
	if i&1024 == 0 {
		goto Z
	}
	t = i
d:
	b = t
aa:
	if uint32(b) < 65536 {
		goto ab
	}
	P = 2
ac:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if dE != 0 {
		goto ad
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bO != 0 {
		goto ae
	}
	if 1114112 <= uint32(b) {
		goto af
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	if dX <= b {
		goto ag
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	if b&2096128 == 55296 {
		goto ah
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(b)>>9)&8388604)))
	bR = d2 + int32(uint32(b)>>5)&63
ai:
	aE = 2
	d3 = *(*int32)(unsafe.Add(a, uint32(l+bR<<(uint(aE)%32)+2176)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d1+d3<<(uint(aE)%32)+b&31<<(uint(aE)%32))))
	n = d4
e:
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(d5) <= 31 {
		goto aj
	}
	aF = bK
ak:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+609)))
	if d7 != 0 {
		goto al
	}
am:
	if n == 192 {
		goto an
	}
	I = n
ao:
	c3 = I & 207
	if aF != 0 {
		goto ap
	}
	if c3 == 199 {
		goto aq
	}
ar:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn26977(m, fn, b, l3, l4)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
u:
	gm = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+608)) = uint8(gm)
	goto c
S:
	dB = *(*int32)(unsafe.Add(a, uint32(bJ)+52))
	if base.B2i32(dB == 0) == 0 {
		goto U
	}
	goto T
V:
	aC = dC
	goto W
X:
	aD = l2 + 6
	goto Y
Z:
	if 1 == aC {
		t = i
		goto d
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(aD+2))))
	if bM&64512 != 56320 {
		t = i
		goto d
	}
	b = i<<10 + bM - 56613888
	goto aa
ab:
	P = bK
	goto ac
ad:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(b) <= 55295 {
		goto as
	}
	if uint32(b) <= 65535 {
		goto at
	}
	if 1114112 <= uint32(b) {
		goto au
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dI <= b {
		goto av
	}
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(u+int32(uint32(b)>>10)&4194302)+uint32(_consts[78]))))
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(u+int32(uint32(b)>>4)&126+dK<<1))))
	v = b&31 + dL<<2
f:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(u+v<<1))))
	n = dM
	goto e
as:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(u+int32(uint32(b)>>4)&268435454))))
	v = b&31 + dF<<2
	goto f
at:
	if uint32(b) < 56320 {
		goto aw
	}
	bN = 0
ax:
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(u+bN+int32(uint32(b)>>4)&268435454))))
	v = b&31 + dG<<2
	goto f
aw:
	bN = 640
	goto ax
au:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = dH + 128
	goto f
av:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	v = dJ
	goto f
ae:
	if uint32(b) <= 55295 {
		goto ay
	}
	if uint32(b) <= 65535 {
		goto az
	}
	if 1114111 < uint32(b) {
		w = 128
		goto g
	}
	dR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if dR <= b {
		goto aA
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+int32(uint32(b)>>10)&4194302)+uint32(_consts[78]))))
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+int32(uint32(b)>>4)&126+dT<<1))))
	w = b&31 + dU<<2
g:
	dV = *(*int32)(unsafe.Add(a, uint32(bO+w<<2)))
	n = dV
	goto e
ay:
	dN = *(*int32)(unsafe.Add(a, uint32(d)))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dN+int32(uint32(b)>>4)&268435454))))
	w = b&31 + dO<<2
	goto g
az:
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(b) < 56320 {
		goto aB
	}
	bP = 0
aC:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP+bP+int32(uint32(b)>>4)&268435454))))
	w = b&31 + dQ<<2
	goto g
aB:
	bP = 640
	goto aC
aA:
	dS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	w = dS
	goto g
af:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	n = dW
	goto e
ag:
	dY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	d0 = *(*int32)(unsafe.Add(a, uint32(dY+dZ<<2-16)))
	n = d0
	goto e
ah:
	bR = int32(uint32(b)>>5) + 320
	goto ai
aj:
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bS = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if bS < 0 {
		goto aD
	}
	bT = bS >> 5
aE:
	aF = base.B2i32(P < bT)
	goto ak
aD:
	bT = d6
	goto aE
h:
	gu = Fn26647(m, e)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = Fn26647(m, k)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = dx
	goto h
b:
	gs = Fn26647(m, c+144)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bI
	gq = Fn26647(m, c)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	gn = Fn26647(m, c)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	goto b
al:
	Q = Fn25623(m, l4)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 24307284
	d9 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(d9)
	ea = *(*int32)(unsafe.Add(a, uint32(Q)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	ec = m.T0[eb].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, l2, c+144, l4)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if bU&1 != 0 {
		goto aG
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(c)+148)))
	if bV&1 != 0 {
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bW = base.I32_extend16_s(bU)
	if bW < 0 {
		goto aH
	}
	aG = bW >> 5
aI:
	eg = *(*int32)(unsafe.Add(a, uint32(c)+152))
	aH = base.I32_extend16_s(bV)
	if aH < 0 {
		goto aJ
	}
	bX = aH >> 5
aK:
	if aG != bX {
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if aH&2 != 0 {
		goto aL
	}
	bY = eh
aM:
	ei = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if ej&2 != 0 {
		goto aN
	}
	bZ = ei
aO:
	ek = Fn27942(m, bZ, bY, aG<<1)
	a = m.M
	if base.B2i32(ek == 0) == 0 {
		goto b
	}
aP:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if 32 <= uint32(el) {
		goto aQ
	}
aR:
	eM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if a1 < 0 {
		goto aS
	}
	a2 = a1 >> 5
aT:
	if a2 <= P {
		goto x
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if a1&2 != 0 {
		goto aU
	}
	cv = eN
aV:
	a3 = cv
	cw = a2
aW:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if uint32((ae+21504)&65535) < 11172 {
		goto i
	}
	if uint32((ae-4519)&65535) < 28 {
		goto i
	}
	if uint32((ae-4352)&65535) < 19 {
		goto i
	}
	if uint32((ae-4449)&65535) <= 20 {
		goto i
	}
	cx = cw - 1
	if cx != 0 {
		a3 = a3 + 2
		cw = cx
		goto aW
	}
	cy = 0
	cz = 2147483647
	eO = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if cA&2 != 0 {
		goto aX
	}
	cB = eO
aY:
	eP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cC = base.I32_extend16_s(cA)
	if cC < 0 {
		goto aZ
	}
	af = cC >> 5
a0:
	if cy < af {
		goto a1
	}
	a4 = af
a2:
	cD = af - a4
	if cz < cD {
		goto a3
	}
	cE = cD
a4:
	a5 = Fn26901(m, cB+a4<<1, cE)
	a = m.M
	cF = 32
	p = 0
	eQ = m.G0
	C = eQ - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	eR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if eR <= p {
		goto a5
	}
	cV = p
a6:
	m.G0 = C + 16
	if a5 != cV {
		goto aF
	}
	if a5 < 3 {
		goto x
	}
	ar = c | 4
	cW = a5 - 2
a7:
	eY = *(*int32)(unsafe.Add(a, uint32(ar)))
	eZ = Fn25627(m, eY)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ == 0 {
		goto a8
	}
a9:
	cX = cW - 1
	if cX != 0 {
		ar = ar + 4
		cW = cX
		goto a7
	}
x:
	e4 = Fn26647(m, c+144)
	a = m.M
	e5 = m.ExcPending
	if e5 == 0 {
		goto am
	}
a:
	return
aG:
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(c)+148)))
	if ee&1 != 0 {
		goto aP
	}
	goto b
aH:
	aG = ef
	goto aI
aJ:
	bX = eg
	goto aK
aL:
	bY = c + 150
	goto aM
aN:
	bZ = l2 + 6
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	em = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(em)
	en = *(*int32)(unsafe.Add(a, uint32(Q)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+12))
	ep = m.T0[eo].(func(*base.Module, int32, int32, int32, int32) int32)(m, Q, l1, c, l4)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	b0 = 0
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if b1&1 != 0 {
		goto ba
	}
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if b2&1 != 0 {
		R = b0
		goto o
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = base.I32_extend16_s(b1)
	if b3 < 0 {
		goto bb
	}
	aI = b3 >> 5
bc:
	et = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aJ = base.I32_extend16_s(b2)
	if aJ < 0 {
		goto bd
	}
	b4 = aJ >> 5
be:
	if aI != b4 {
		R = b0
		goto o
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aJ&2 != 0 {
		goto bf
	}
	b5 = eu
bg:
	ev = Fn26659(m, l1, b5, aI)
	a = m.M
	R = base.B2i32(ev != 0)
o:
	if (R^-1)&1 != 0 {
		goto w
	}
	b6 = 0
	b7 = 2147483647
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if b8&2 != 0 {
		goto bh
	}
	b9 = ew
bi:
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = base.I32_extend16_s(b8)
	if ca < 0 {
		goto bj
	}
	S = ca >> 5
bk:
	if b6 < S {
		goto bl
	}
	aK = S
bm:
	cb = S - aK
	if b7 < cb {
		goto bn
	}
	cc = cb
bo:
	aL = Fn26901(m, b9+aK<<1, cc)
	a = m.M
	if 2 < aL {
		goto w
	}
	j = c + 128
	cd = 4
	o = 0
	ey = m.G0
	x = ey - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	ez = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ez <= o {
		goto bp
	}
	ct = o
bq:
	m.G0 = x + 16
	if ct != aL {
		bI = 27
		goto n
	}
	cu = 16
	eG = *(*int32)(unsafe.Add(a, uint32(c)+128))
	eH = Fn25627(m, eG)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH != 0 {
		bI = cu
		goto n
	}
	if aL == 2 {
		goto br
	}
bs:
	eK = Fn26647(m, c)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto aR
ba:
	er = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	R = er
	goto o
bb:
	aI = es
	goto bc
bd:
	b4 = et
	goto be
bf:
	b5 = c + 6
	goto bg
bh:
	b9 = l1 + 6
	goto bi
bj:
	S = ex
	goto bk
bl:
	aK = b6
	goto bm
bn:
	cc = b7
	goto bo
bp:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	aM = base.I32_extend16_s(ce)
	cf = x + 12
	if ce&17 != 0 {
		f = 0
		goto y
	}
	if aM&2 != 0 {
		f = l1 + 6
		goto y
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = eA
y:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aM < 0 {
		goto bt
	}
	y = aM >> 5
bu:
	eC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if eC <= 0 {
		goto bv
	}
z:
	eF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ct = eF
	goto bq
bt:
	y = eB
	goto bu
bv:
	if y < -1 {
		goto p
	}
	cg = 0
	if base.B2i32(f == cg)&base.B2i32(y != cg) != 0 {
		goto p
	}
	if base.B2i32(j == 0)&1 != 0 {
		goto p
	}
	if j != 0 {
		goto bw
	}
	aN = 0
bx:
	if y < 0 {
		goto by
	}
	if f != 0 {
		goto bz
	}
	ck = 0
bA:
	aR = j
	ab = ck
	aS = f
	aT = o
bB:
	if uint32(ab) <= uint32(aS) {
		aZ = aR
		a0 = aT
		goto A
	}
	A = aR
	ac = aS
	aU = aT
bC:
	aV = ac + 2
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if ad&63488 == 55296 {
		goto bD
	}
	cn = ad
bE:
	co = cn
	aW = aV
bF:
	if uint32(A) < uint32(aN) {
		goto bG
	}
	aX = A
	aY = aU + 1
bH:
	if uint32(aW) < uint32(ab) {
		A = aX
		ac = aW
		aU = aY
		goto bC
	}
	aZ = aX
	a0 = aY
A:
	B = (aZ-j)>>2 + a0
	if cf != 0 {
		goto bI
	}
bJ:
	if l4 == 0 {
		goto j
	}
	if B < 0 {
		goto j
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cp {
		goto j
	}
	if B < cd {
		goto bK
	}
	if cd == B {
		goto bL
	}
	cr = 15
bM:
	cs = cr
bN:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cs
j:
	goto z
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto z
bw:
	aN = c + 144
	goto bx
q:
	if aP != 0 {
		aZ = Y
		a0 = aa
		goto A
	}
	cl = Z
bO:
	aQ = cl + 2
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if eE != 0 {
		cl = aQ
		goto bO
	}
	aR = Y
	ab = aQ
	aS = Z
	aT = aa
	goto bB
B:
	Y = j
	Z = f
	aP = eD
	aa = o
	goto q
by:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	eD = base.B2i32(T == 0)
	if T == 0 {
		goto B
	}
	if T&63488 == 55296 {
		goto B
	}
	z = j
	ch = T
	ci = f
	aO = o
bP:
	if uint32(z) < uint32(aN) {
		goto bQ
	}
	U = z
	V = aO + 1
bR:
	W = ci + 2
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	cj = base.B2i32(X == 0)
	if X == 0 {
		Y = U
		Z = W
		aP = cj
		aa = V
		goto q
	}
	if X&63488 != 55296 {
		z = U
		ch = X
		ci = W
		aO = V
		goto bP
	}
	Y = U
	Z = W
	aP = cj
	aa = V
	goto q
bQ:
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	U = z + 4
	V = aO
	goto bR
bz:
	ck = f + y<<1
	goto bA
bD:
	if ad&1024 != 0 {
		goto C
	}
	if uint32(ab) <= uint32(aV) {
		goto C
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if cm&64512 == 56320 {
		co = ad<<10 + cm - 56613888
		aW = ac + 4
		goto bF
	}
C:
	cn = 65533
	goto bE
bG:
	*(*int32)(unsafe.Add(a, uint32(A))) = co
	aX = A + 4
	aY = aU
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(cf))) = B
	goto bJ
bK:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(j+B<<2))) = cq
	if cp == -124 {
		cs = cq
		goto bN
	}
	goto j
bL:
	cr = -124
	goto bM
br:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if 1 < uint32(eJ-12441) {
		bI = cu
		goto n
	}
	goto bs
aS:
	a2 = eM
	goto aT
aU:
	cv = l2 + 6
	goto aV
bS:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	goto b
i:
	goto bS
aX:
	cB = l2 + 6
	goto aY
aZ:
	af = eP
	goto a0
a1:
	a4 = cy
	goto a2
a3:
	cE = cz
	goto a4
a5:
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	a6 = base.I32_extend16_s(cG)
	cH = C + 12
	if cG&17 != 0 {
		g = 0
		goto D
	}
	if a6&2 != 0 {
		g = l2 + 6
		goto D
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = eS
D:
	eT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a6 < 0 {
		goto bT
	}
	D = a6 >> 5
bU:
	eU = *(*int32)(unsafe.Add(a, uint32(l4)))
	if eU <= 0 {
		goto bV
	}
E:
	eX = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cV = eX
	goto a6
bT:
	D = eT
	goto bU
bV:
	if D < -1 {
		goto r
	}
	cI = 0
	if base.B2i32(g == cI)&base.B2i32(D != cI) != 0 {
		goto r
	}
	if base.B2i32(c == 0)&1 != 0 {
		goto r
	}
	if c != 0 {
		goto bW
	}
	a7 = 0
bX:
	if D < 0 {
		goto bY
	}
	if g != 0 {
		goto bZ
	}
	cM = 0
b0:
	bb = c
	ao = cM
	bc = g
	bd = p
b1:
	if uint32(ao) <= uint32(bc) {
		bj = bb
		bk = bd
		goto F
	}
	F = bb
	ap = bc
	be = bd
b2:
	bf = ap + 2
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if aq&63488 == 55296 {
		goto b3
	}
	cP = aq
b4:
	cQ = cP
	bg = bf
b5:
	if uint32(F) < uint32(a7) {
		goto b6
	}
	bh = F
	bi = be + 1
b7:
	if uint32(bg) < uint32(ao) {
		F = bh
		ap = bg
		be = bi
		goto b2
	}
	bj = bh
	bk = bi
F:
	G = (bj-c)>>2 + bk
	if cH != 0 {
		goto b8
	}
b9:
	if l4 == 0 {
		goto k
	}
	if G < 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < cR {
		goto k
	}
	if G < cF {
		goto ca
	}
	if cF == G {
		goto cb
	}
	cT = 15
cc:
	cU = cT
cd:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cU
k:
	goto E
r:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto E
bW:
	a7 = c + 128
	goto bX
s:
	if a9 != 0 {
		bj = al
		bk = an
		goto F
	}
	cN = am
ce:
	ba = cN + 2
	eW = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if eW != 0 {
		cN = ba
		goto ce
	}
	bb = al
	ao = ba
	bc = am
	bd = an
	goto b1
G:
	al = c
	am = g
	a9 = eV
	an = p
	goto s
bY:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	eV = base.B2i32(ag == 0)
	if ag == 0 {
		goto G
	}
	if ag&63488 == 55296 {
		goto G
	}
	E = c
	cJ = ag
	cK = g
	a8 = p
cf:
	if uint32(E) < uint32(a7) {
		goto cg
	}
	ah = E
	ai = a8 + 1
ch:
	aj = cK + 2
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	cL = base.B2i32(ak == 0)
	if ak == 0 {
		al = ah
		am = aj
		a9 = cL
		an = ai
		goto s
	}
	if ak&63488 != 55296 {
		E = ah
		cJ = ak
		cK = aj
		a8 = ai
		goto cf
	}
	al = ah
	am = aj
	a9 = cL
	an = ai
	goto s
cg:
	*(*int32)(unsafe.Add(a, uint32(E))) = cJ
	ah = E + 4
	ai = a8
	goto ch
bZ:
	cM = g + D<<1
	goto b0
b3:
	if aq&1024 != 0 {
		goto H
	}
	if uint32(ao) <= uint32(bf) {
		goto H
	}
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if cO&64512 == 56320 {
		cQ = aq<<10 + cO - 56613888
		bg = ap + 4
		goto b5
	}
H:
	cP = 65533
	goto b4
b6:
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	bh = F + 4
	bi = be
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(cH))) = G
	goto b9
ca:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(c+G<<2))) = cS
	if cR == -124 {
		cU = cS
		goto cd
	}
	goto k
cb:
	cT = -124
	goto cc
a8:
	e1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	e2 = Fn26533(m, l0+456, e1)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto a9
ap:
	if c3 != 199 {
		goto ci
	}
	c6 = l0 + 60
	bq = int32(uint32(I) >> 13)
	br = 0
	if bq < br {
		aw = br
		goto I
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if fF <= bq {
		aw = br
		goto I
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(fG+bq<<2)))
	aw = fH
I:
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = 1
	c7 = aw
cj:
	k = Fn26643(m, c, l2, P)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	e = c + 144
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	c8 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if c8 < 0 {
		goto ck
	}
	c9 = int32(uint32(c8) >> 5)
cl:
	fK = c9 & 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(fK)
	fL = 34
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(fL)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	da = 0
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	db = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if db < da {
		goto cm
	}
	dc = db >> 5
cn:
	fN = Fn26686(m, e, l1, da, dc)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	dd = 0
	fP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	de = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if de < dd {
		goto co
	}
	df = de >> 5
cp:
	fQ = Fn26686(m, fN, k, dd, df)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+609)))
	if fS == 0 {
		goto t
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if uint32(fT) < 32 {
		goto t
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(fU) <= 31 {
		goto t
	}
	dx = 16
	goto v
aq:
	c4 = l0 + 60
	bm = int32(uint32(I) >> 13)
	bn = 0
	if bm < bn {
		au = bn
		goto J
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	if fp <= bm {
		au = bn
		goto J
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+bm<<2)))
	au = fr
J:
	*(*int32)(unsafe.Add(a, uint32(au)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = 1
	goto u
an:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(bl)))
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(b) <= 55295 {
		goto cq
	}
	if uint32(b) <= 65535 {
		goto cr
	}
	if 1114111 < uint32(b) {
		H = 128
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if fb <= b {
		goto cs
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(q)))
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(cZ+int32(uint32(b)>>10)&4194302)+uint32(_consts[78]))))
	fe = int32(*(*uint16)(unsafe.Add(a, uint32(cZ+int32(uint32(b)>>4)&126+fd<<1))))
	H = b&31 + fe<<2
l:
	as = *(*int32)(unsafe.Add(a, uint32(e6+H<<2)))
	c0 = 192
	if as&c0 != c0 {
		goto ct
	}
	switch as&15 - 10 {
	case 0:
		goto cu
	case 1:
		goto cv
	default:
	case 3:
		c1 = -1
		goto cw
	}
ct:
	c1 = as
cw:
	at = c1
K:
	if (aF^-1)&base.B2i32(at&206 != 200) != 0 {
		goto ar
	}
	c2 = Fn24369(m, l0, b, at, 1, l4)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn26977(m, fk, b, c2, l4)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fm {
		goto c
	}
	I = c2
	goto ao
cq:
	e7 = *(*int32)(unsafe.Add(a, uint32(q)))
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(e7+int32(uint32(b)>>4)&268435454))))
	H = b&31 + e8<<2
	goto l
cr:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(b) < 56320 {
		goto cx
	}
	cY = 0
cy:
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(e9+cY+int32(uint32(b)>>4)&268435454))))
	H = b&31 + fa<<2
	goto l
cx:
	cY = 640
	goto cy
cs:
	fc = *(*int32)(unsafe.Add(a, uint32(q)+36))
	H = fc
	goto l
cv:
	fh = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	at = fi
	goto K
cu:
	ff = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+int32(uint32(as)>>11)&2097148)))
	at = fg
	goto K
ci:
	fs = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(fs)
	ft = 34
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ft)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	av = Fn24367(m, l0, c, I, l4)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = Fn26647(m, c)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fx {
		goto c
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn26977(m, fy, b, av<<13|199, l4)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = Fn26533(m, l0+84, b)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	c5 = l0 + 60
	bo = 0
	if av < bo {
		bp = bo
		goto L
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if fC <= av {
		bp = bo
		goto L
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+av<<2)))
	bp = fE
L:
	c7 = bp
	goto cj
ck:
	c9 = fJ
	goto cl
cm:
	dc = fM
	goto cn
co:
	df = fP
	goto cp
t:
	Fn26567(m, l0+304, k)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	J = l0 + 60
	ax = c7
cz:
	K = *(*int32)(unsafe.Add(a, uint32(ax)+84))
	if K < 0 {
		goto cA
	}
	bs = 0
	if K < bs {
		h = bs
		goto M
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if f3 <= K {
		h = bs
		goto M
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+K<<2)))
	h = f5
M:
	bt = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if dh&1 != 0 {
		goto cB
	}
	bu = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bt < bu {
		goto cC
	}
	ay = bt >> 5
cD:
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bv = base.I32_extend16_s(dh)
	if bv&2 != 0 {
		goto cE
	}
	bw = f7
cF:
	f8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bv < 0 {
		goto cG
	}
	L = bv >> 5
cH:
	di = 0
	if di < L {
		goto cI
	}
	bx = di
cJ:
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dj&1 != 0 {
		O = 255
		goto m
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	by = base.I32_extend16_s(dj)
	if by < 0 {
		goto cK
	}
	az = by >> 5
cL:
	if bu < az {
		goto cM
	}
	bz = az
cN:
	dk = az - bz
	if ay < dk {
		goto cO
	}
	dl = dk
cP:
	dm = 0
	if dm <= ay {
		goto cQ
	}
	s = dm
cR:
	if bw == 0 {
		goto cS
	}
	ga = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dn = L & (L >> 31) << 1
	bA = bw + dn
	if bx < 0 {
		goto cT
	}
	N = bx
cU:
	gc = base.B2i32(s < N)
	bB = base.B2i32(N < s) - gc
	if s < N {
		goto cV
	}
	bC = N
cW:
	if bC <= 0 {
		O = bB
		goto m
	}
	if by&2 != 0 {
		goto cX
	}
	do = ga
cY:
	dp = bz<<1 + do
	if dp == bA {
		O = bB
		goto m
	}
	bD = dp
	dq = bC + 1
	bE = bA
cZ:
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	ds = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if dr == ds {
		goto c0
	}
	O = int32(uint32(dr-ds)>>15) | 1
m:
	bF = base.I32_extend8_s(O)
c1:
	if 0 <= bF {
		dw = bF
		goto N
	}
	aA = Fn24367(m, l0, e, l3, l4)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ge {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+84)) = aA
	bG = 0
	if aA < bG {
		bH = bG
		goto O
	}
	gf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if gf <= aA {
		bH = bG
		goto O
	}
	gg = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+aA<<2)))
	bH = gh
O:
	*(*int32)(unsafe.Add(a, uint32(bH)+84)) = K
P:
	gi = Fn26647(m, e)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	gk = Fn26647(m, k)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	goto u
c2:
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = l3
	goto P
cA:
	fW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < fW {
		goto h
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if 524287 < dg {
		goto c3
	}
	r = Fn25405(m, 88)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if r != 0 {
		goto c4
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < f0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
Q:
	Fn27005(m, J, r, l4)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < f2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+84)) = dg
	goto P
c3:
	dx = 15
	goto v
c4:
	fY = Fn26640(m, r+4, e)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(r)+80)) = -1
	*(*int64)(unsafe.Add(a, uint32(r)+72)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = l3
	goto Q
N:
	if dw != 0 {
		ax = h
		goto cz
	}
	goto c2
cB:
	dw = (bt ^ -1) & 1
	goto N
cC:
	ay = f6
	goto cD
cE:
	bw = h + 10
	goto cF
cG:
	L = f8
	goto cH
cI:
	bx = L
	goto cJ
cK:
	az = f9
	goto cL
cM:
	bz = bu
	goto cN
cO:
	dl = ay
	goto cP
cQ:
	s = dl
	goto cR
cS:
	bF = base.I32_extend8_s(base.B2i32(s != 0))
	goto c1
cT:
	gb = Fn26892(m, bA+dn)
	a = m.M
	N = gb
	goto cU
cV:
	bC = s
	goto cW
cX:
	do = c + 150
	goto cY
c0:
	dt = 2
	du = 1
	dv = dq - du
	if du < dv {
		bD = bD + dt
		dq = dv
		bE = bE + dt
		goto cZ
	}
	O = bB
	goto m
}
func Fn26329(m *base.Module) int32 {
	a := m.M
	var bD, e, bE, bF, bG, bH, f, bI, at, N, bJ, bK, bL, au, bM, bN int32
	var bO, bP, c, n, z, A, B, bQ, d, v, bR, bS, av, aw, ax, C int32
	var bT, b, ay, bU, bV, bW, az, bX, bY, aA, bZ, b0, b1, aB, D, b2 int32
	var aC, b3, aD, O, b4, b5, b6, b7, P, Q, b8, b9, ca, cb, R, aE int32
	var cc, cd, g, ce, aF, cf, aG, cg, aH, S, ch, T, aI, ci, aJ, cj int32
	var ck, aK, cl, cm, aL, cn, aM, co, aN, U, cp, V, aO, cq, aP, cr int32
	var cs, aQ, ct, t, cu, o, cv, aR, cw, aS, cx, aT, W, cy, X, aU int32
	var cz, aV, cA, cB, aW, cC, E, h, cD, i, cE, aX, cF, aY, cG, aZ int32
	var Y, cH, Z, a0, cI, a1, cJ, cK, a2, cL, j, p, r, a3, cM, a4 int32
	var cN, a5, aa, cO, ab, a6, cP, a7, cQ, cR, a8, cS, a9, cT, ba, cU int32
	var bb, ac, cV, ad, bc, cW, bd, cX, cY, be, cZ, ae, c0, q, c1, bf int32
	var c2, bg, c3, bh, af, c4, ag, bi, c5, bj, c6, c7, bk, c8, k, u int32
	var c9, l, da, bl, db, bm, dc, bn, ah, dd, ai, bo, de, bp, df, dg int32
	var bq, dh, s, F, di, dj, dk, br, dl, dm, dn, G, do, dp, dq, bs int32
	var dr, ds, dt, bt, H, du, dv, dw, bu, dx, dy, dz, I, dA, dB, dC int32
	var bv, dD, dE, dF, w, x, dG, aj, dH, dI, dJ, dK, dL, ak, dM, dN int32
	var dO, dP, dQ, y, al, dR, dS, dT, dU, dV, dW, dX, dY, dZ, J, d0 int32
	var bw, d1, bx, am, d2, d3, d4, d5, an, ao, d6, d7, d8, d9, ap, by int32
	var ea, eb, ec, ed, bz, ee, ef, K, aq, eg, bA, ar, bB, eh, ei, L int32
	var ej, as, ek int32
	var bC int64
	_, _, _, _, _, _, _, _, _, _, _, _ = dj, dp, dv, dB, dI, dN, dU, dW, dY, ea, ec, ee
	bD = m.G0
	e = bD - 192
	m.G0 = e
	bE = *(*int32)(unsafe.Add(a, _consts[80]))
	if bE == 2 {
		as = e
		goto s
	}
	bF = Fn26496(m, 25707260)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		as = e
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	Fn26125(m, 13, 18009)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	f = Fn25405(m, 56)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if f == 0 {
		L = e
		goto e
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	N = f + 4
	Fn26369(m, N, 15812, 15813, at, e+12)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bK <= 0 {
		goto D
	}
E:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au != 0 {
		goto F
	}
G:
	Fn24872(m, f)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	L = e
e:
	Fn26497(m, 25707260)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	as = L
s:
	ek = *(*int32)(unsafe.Add(a, _consts[81]))
	m.G0 = as + 192
	return ek
a:
	return 0
H:
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(bO)+20)) = 18011
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bP <= 0 {
		goto I
	}
	bA = e
	ar = f
J:
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bB != 0 {
		goto K
	}
t:
	Fn24872(m, ar)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	L = bA
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 15796
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bL <= 0 {
		goto H
	}
	goto E
F:
	Fn26371(m, au)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto G
L:
	*(*int32)(unsafe.Add(a, _consts[81])) = aq
	L = K
	goto e
I:
	c = e
	n = f
	z = e + 22
	A = e + 134
	B = 0
M:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[82])))
	d = c + 128
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[83])))
	bR = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bR)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	if uint32(v) <= 65535 {
		goto N
	}
	if 1114111 < uint32(v) {
		goto O
	}
	bS = int32(uint32(v)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(bS)
	av = v&1023 | -9216
	aw = 8
	ax = 66
P:
	*(*uint16)(unsafe.Add(a, uint32(d+aw))) = uint16(av)
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ax)
O:
	C = Fn25960(m, bQ)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if C == 0 {
		goto u
	}
	b = c + 80
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = 24326648
	if C == ay {
		goto Q
	}
	bU = Fn26547(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU - 1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bW = Fn26527(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bW
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4294967296
	bX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bX < az {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = 0
	bZ = Fn26549(m, bY, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b1 = Fn26548(m, b0, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1
v:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if D <= b2 {
		goto R
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC < b3 {
		goto S
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b8 <= Q {
		aE = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = Fn27009(m, ca, Q)
	a = m.M
	R = cb
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	aE = 1
T:
	if aE != 0 {
		goto x
	}
U:
	ea = Fn26850(m, b)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = Fn26647(m, d)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	bz = B + 8
	if bz != 40 {
		B = bz
		goto M
	}
	K = c
	aq = n
V:
	eg = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if eg <= 0 {
		goto L
	}
	bA = K
	ar = aq
	goto J
W:
	ee = Fn26647(m, d)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	K = c
	aq = n
	goto V
u:
	goto W
N:
	av = v
	aw = 6
	ax = 34
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bC = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = bC
	goto v
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 1
	R = 0
	goto w
S:
	aD = 1
	O = aC + aD
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b5 = Fn26549(m, b4, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	b7 = Fn26548(m, b6, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b7
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + aD
	R = 0
	goto w
x:
	cc = Fn26853(m, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	g = Fn26640(m, c+16, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if aF&1 != 0 {
		goto X
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if aG&1 != 0 {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = base.I32_extend16_s(aF)
	if aH < 0 {
		goto Y
	}
	S = aH >> 5
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(c)+136))
	T = base.I32_extend16_s(aG)
	if T < 0 {
		goto aa
	}
	aI = T >> 5
ab:
	if S != aI {
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if T&2 != 0 {
		goto ac
	}
	aJ = ci
ad:
	cj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if ck&2 != 0 {
		goto ae
	}
	aK = cj
af:
	cl = Fn27942(m, aK, aJ, S<<1)
	a = m.M
	if cl == 0 {
		goto g
	}
f:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < cm {
		goto y
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if aL&1 != 0 {
		goto ag
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if aM&1 != 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+136))
	aN = base.I32_extend16_s(aL)
	if aN < 0 {
		goto ah
	}
	U = aN >> 5
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	V = base.I32_extend16_s(aM)
	if V < 0 {
		goto aj
	}
	aO = V >> 5
ak:
	if U != aO {
		goto h
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if V&2 != 0 {
		goto al
	}
	aP = cq
am:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if cs&2 != 0 {
		goto an
	}
	aQ = cr
ao:
	ct = Fn27942(m, aQ, aP, U<<1)
	a = m.M
	if ct == 0 {
		goto b
	}
h:
	t = 0
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	o = Fn26376(m, cu, d)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if o == 0 {
		E = d
		h = t
		goto i
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if aR&1 != 0 {
		goto ap
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if aS&1 != 0 {
		goto j
	}
	cx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aT = base.I32_extend16_s(aR)
	if aT < 0 {
		goto aq
	}
	W = aT >> 5
ar:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+136))
	X = base.I32_extend16_s(aS)
	if X < 0 {
		goto as
	}
	aU = X >> 5
at:
	if W != aU {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if X&2 != 0 {
		goto au
	}
	aV = cz
av:
	cA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if cB&2 != 0 {
		goto aw
	}
	aW = cA
ax:
	cC = Fn27942(m, aW, aV, W<<1)
	a = m.M
	if cC == 0 {
		E = d
		h = t
		goto i
	}
j:
	E = o
	h = o
i:
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	i = Fn26376(m, cD, g)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if i == 0 {
		s = t
		goto k
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if aX&1 != 0 {
		goto ay
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if aY&1 != 0 {
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = base.I32_extend16_s(aX)
	if aZ < 0 {
		goto az
	}
	Y = aZ >> 5
aA:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = base.I32_extend16_s(aY)
	if Z < 0 {
		goto aB
	}
	a0 = Z >> 5
aC:
	if Y != a0 {
		goto l
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if Z&2 != 0 {
		goto aD
	}
	a1 = cI
aE:
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if cK&2 != 0 {
		goto aF
	}
	a2 = cJ
aG:
	cL = Fn27942(m, a2, a1, Y<<1)
	a = m.M
	if cL == 0 {
		s = t
		goto k
	}
l:
	if h == 0 {
		bt = i
		goto aH
	}
	j = i
	p = h
	r = E
m:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if a3&1 != 0 {
		goto aI
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if a4&1 != 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a5 = base.I32_extend16_s(a3)
	if a5 < 0 {
		goto aJ
	}
	aa = a5 >> 5
aK:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = base.I32_extend16_s(a4)
	if ab < 0 {
		goto aL
	}
	a6 = ab >> 5
aM:
	if aa != a6 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ab&2 != 0 {
		goto aN
	}
	a7 = cP
aO:
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if cR&2 != 0 {
		goto aP
	}
	a8 = cQ
aQ:
	cS = Fn27942(m, a8, a7, aa<<1)
	a = m.M
	if cS == 0 {
		goto b
	}
n:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if a9&1 != 0 {
		goto aR
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if ba&1 != 0 {
		goto o
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bb = base.I32_extend16_s(a9)
	if bb < 0 {
		goto aS
	}
	ac = bb >> 5
aT:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ad = base.I32_extend16_s(ba)
	if ad < 0 {
		goto aU
	}
	bc = ad >> 5
aV:
	if ac != bc {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ad&2 != 0 {
		goto aW
	}
	bd = cW
aX:
	cX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if cY&2 != 0 {
		goto aY
	}
	be = cX
aZ:
	cZ = Fn27942(m, be, bd, ac<<1)
	a = m.M
	if cZ == 0 {
		goto b
	}
o:
	ae = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	q = Fn26376(m, c0, r)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if q == 0 {
		k = ae
		u = r
		goto p
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if bf&1 != 0 {
		goto a0
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if bg&1 != 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bh = base.I32_extend16_s(bf)
	if bh < 0 {
		goto a1
	}
	af = bh >> 5
a2:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ag = base.I32_extend16_s(bg)
	if ag < 0 {
		goto a3
	}
	bi = ag >> 5
a4:
	if af != bi {
		goto q
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ag&2 != 0 {
		goto a5
	}
	bj = c5
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if c7&2 != 0 {
		goto a7
	}
	bk = c6
a8:
	c8 = Fn27942(m, bk, bj, af<<1)
	a = m.M
	if c8 == 0 {
		k = ae
		u = r
		goto p
	}
q:
	k = q
	u = q
p:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)))
	l = Fn26376(m, c9, j)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if bl&1 != 0 {
		goto a9
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if bm&1 != 0 {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bn = base.I32_extend16_s(bl)
	if bn < 0 {
		goto ba
	}
	ah = bn >> 5
bb:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ai = base.I32_extend16_s(bm)
	if ai < 0 {
		goto bc
	}
	bo = ai >> 5
bd:
	if ah != bo {
		goto z
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ai&2 != 0 {
		goto be
	}
	bp = de
bf:
	df = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(l)+4)))
	if dg&2 != 0 {
		goto bg
	}
	bq = df
bh:
	dh = Fn27942(m, bq, bp, ah<<1)
	a = m.M
	if k == 0 {
		goto c
	}
	if base.B2i32(dh == 0) == 0 {
		j = l
		p = k
		r = u
		goto m
	}
c:
	s = i
k:
	if s|h == 0 {
		goto bi
	}
	if s == 0 {
		goto bj
	}
	if h != 0 {
		goto bk
	}
	bt = s
aH:
	H = Fn25405(m, 64)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if H != 0 {
		goto bl
	}
bm:
	bu = Fn25405(m, 64)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if bu == 0 {
		y = H
		goto d
	}
	dy = Fn26640(m, bu, d)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	w = H
	x = dy
r:
	if w == 0 {
		goto bn
	}
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = Fn25405(m, 64)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if aj != 0 {
		goto bo
	}
bp:
	Fn26378(m, dG, aj, w, c+12)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = Fn25405(m, 64)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if ak != 0 {
		goto bq
	}
br:
	Fn26378(m, dL, ak, x, c+12)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
b:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dQ <= 0 {
		goto g
	}
y:
	dU = Fn26647(m, g)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = Fn26850(m, b)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto u
g:
	dY = Fn26647(m, g)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if J <= d0 {
		goto bs
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bw < d1 {
		goto bt
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if d6 <= ao {
		by = 0
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+44))
	d9 = Fn27009(m, d8, ao)
	a = m.M
	ap = d9
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	by = 1
bu:
	if by != 0 {
		goto x
	}
	goto U
X:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if cf&1 == 0 {
		goto f
	}
	goto g
Y:
	S = cg
	goto Z
aa:
	aI = ch
	goto ab
ac:
	aJ = A
	goto ad
ae:
	aK = g + 6
	goto af
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	goto y
C:
	dR = *(*int32)(unsafe.Add(a, uint32(al)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	m.T0[dS].(func(*base.Module, int32))(m, al)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto B
d:
	if y == 0 {
		goto B
	}
	al = y
	goto C
ag:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if cn&1 == 0 {
		goto h
	}
	goto b
ah:
	U = co
	goto ai
aj:
	aO = cp
	goto ak
al:
	aP = z
	goto am
an:
	aQ = c + 134
	goto ao
ap:
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if cw&1 == 0 {
		goto j
	}
	E = d
	h = t
	goto i
aq:
	W = cx
	goto ar
as:
	aU = cy
	goto at
au:
	aV = A
	goto av
aw:
	aW = o + 6
	goto ax
bk:
	I = Fn25405(m, 64)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if I != 0 {
		goto bv
	}
bw:
	bv = Fn25405(m, 64)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if bv == 0 {
		y = I
		goto d
	}
	dE = Fn26640(m, bv, h)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	w = I
	x = dE
	goto r
ay:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if cF&1 == 0 {
		goto l
	}
	s = t
	goto k
az:
	Y = cG
	goto aA
aB:
	a0 = cH
	goto aC
aD:
	a1 = z
	goto aE
aF:
	a2 = i + 6
	goto aG
aI:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if cM&1 == 0 {
		goto n
	}
	goto b
aJ:
	aa = cN
	goto aK
aL:
	a6 = cO
	goto aM
aN:
	a7 = z
	goto aO
aP:
	a8 = p + 6
	goto aQ
aR:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if cT&1 == 0 {
		goto o
	}
	goto b
aS:
	ac = cU
	goto aT
aU:
	bc = cV
	goto aV
aW:
	bd = A
	goto aX
aY:
	be = j + 6
	goto aZ
a0:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if c2&1 == 0 {
		goto q
	}
	k = ae
	u = r
	goto p
a1:
	af = c3
	goto a2
a3:
	bi = c4
	goto a4
a5:
	bj = A
	goto a6
a7:
	bk = q + 6
	goto a8
a9:
	if k == 0 {
		goto c
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if db&1 == 0 {
		j = l
		p = k
		r = u
		goto m
	}
	goto c
z:
	if k != 0 {
		j = l
		p = k
		r = u
		goto m
	}
	goto c
ba:
	ah = dc
	goto bb
bc:
	bo = dd
	goto bd
be:
	bp = z
	goto bf
bg:
	bq = l + 6
	goto bh
bi:
	F = Fn25405(m, 64)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if F != 0 {
		goto bx
	}
by:
	br = Fn25405(m, 64)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if br == 0 {
		y = F
		goto d
	}
	dm = Fn26640(m, br, d)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	w = F
	x = dm
	goto r
bx:
	dj = Fn26640(m, F, g)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto by
bj:
	G = Fn25405(m, 64)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if G != 0 {
		goto bz
	}
bA:
	bs = Fn25405(m, 64)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if bs == 0 {
		y = G
		goto d
	}
	ds = Fn26640(m, bs, h)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	w = G
	x = ds
	goto r
bz:
	dp = Fn26640(m, G, g)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto bA
bl:
	dv = Fn26640(m, H, bt)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto bm
bv:
	dB = Fn26640(m, I, s)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto bw
bn:
	al = x
	goto C
bo:
	dI = Fn26640(m, aj, d)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto bp
bq:
	dN = Fn26640(m, ak, g)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 1
	ap = 0
	goto A
bt:
	bx = 1
	am = bw + bx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d3 = Fn26549(m, d2, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d5 = Fn26548(m, d4, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d5
	an = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + bx
	ap = 0
	goto A
K:
	Fn26371(m, bB)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto t
	goto t
}
func Fn26347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, a7, b, a8, aj, ak, Q, g, R, j, al, S, am, an, A, B int32
	var ao, ap, a9, aq, ar, T, h, U, k, as, V, at, au, C, D, av int32
	var aw, ba, W, f, e, E, F, ax, bb, bc, bd, be, bf, bg, G, ay int32
	var az, bh, aA, bi, aB, aC, l, X, bj, bk, bl, bm, bn, n, bo, bp int32
	var bq, br, bs, aD, aE, bt, H, o, Y, bu, bv, bw, bx, by, I, aF int32
	var bz, bA, bB, bC, bD, bE, bF, bG, aG, J, aH, bH, bI, bJ, bK, bL int32
	var p, bM, bN, bO, bP, bQ, K, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, q int32
	var cf, cg, ch, ci, cj, ck, cl, r, cm, cn, co, cp, cq, cr, L, aI int32
	var cs, ct, cu, cv, cw, s, cx, cy, cz, cA, cB, N, aJ, cC, cD, cE int32
	var cF, cG, t, cH, cI, cJ, cK, cL, cM, aK, Z, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, aa, cY, d, cZ, i, O, aL, ab, c0, ac int32
	var aM, ad, ae, c1, aN, c2, aO, u, af, c3, aP, v, P, c4, c5, c6 int32
	var c7, c8, c9, da, aQ, db, dc, dd, ag, de, aR, aS, df, aT, dg, w int32
	var aU, dh, aV, di, aW, dj, dk, x, dl, aX, dm, aY, dn, aZ, do, dp int32
	var y, dq, a0, dr, a1, ds, dt, a2, du, a3, dv, ah, dw, ai, dx, a4 int32
	var a5, a6, c, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = be, bm, br, bx, bC, bE, bK, bP, bT, bX, b5, cb, ci, cp, cA, cK
	_ = c7
	z = 0
	a7 = m.G0
	b = a7 - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = z
	if l0 == z {
		goto c
	}
	a8 = Fn27948(m, l0, 9132303)
	a = m.M
	if a8 == 0 {
		goto c
	}
	aj = 9225420
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ak == 0 {
		goto q
	}
	Q = l0 + 1
	g = aj
	R = 8
	j = ak
r:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j != al {
		A = g
		B = j
		goto g
	}
	if al == 0 {
		A = g
		B = j
		goto g
	}
	if R == 0 {
		A = g
		B = j
		goto g
	}
	S = 1
	am = g + S
	an = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if an != 0 {
		Q = Q + S
		g = am
		R = R - S
		j = an
		goto r
	}
	A = am
	B = 0
g:
	ao = A
	ap = B
s:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if ap-a9 == 0 {
		goto c
	}
	aq = 9225523
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ar == 0 {
		goto t
	}
	T = l0 + 1
	h = aq
	U = 7
	k = ar
u:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if k != as {
		C = h
		D = k
		goto h
	}
	if as == 0 {
		C = h
		D = k
		goto h
	}
	if U == 0 {
		C = h
		D = k
		goto h
	}
	V = 1
	at = h + V
	au = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if au != 0 {
		T = T + V
		h = at
		U = U - V
		k = au
		goto u
	}
	C = at
	D = 0
h:
	av = C
	aw = D
v:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw-ba == 0 {
		goto c
	}
	W = 1
	f = 0
w:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e
	E = 40
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = E
	*(*uint16)(unsafe.Add(a, uint32(b)+284)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b + 285
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b + 229
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b + 173
	*(*uint16)(unsafe.Add(a, uint32(b)+172)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b + 117
	*(*uint16)(unsafe.Add(a, uint32(b)+116)) = uint16(e)
	if l0 == e {
		goto x
	}
	bg = Fn27955(m, l0)
	a = m.M
	G = Fn27943(m, l0, 47, bg+1)
	a = m.M
	ay = 47
	az = Fn27947(m, l0, ay)
	a = m.M
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bh == ay {
		goto y
	}
	aA = 0
z:
	if l0 != 0 {
		goto A
	}
	aB = 0
B:
	aC = 0
	if base.B2i32(G == aA)&base.B2i32(aB == aC) == aC {
		goto C
	}
	aD = 45
	aE = Fn27947(m, l0, aD)
	a = m.M
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bt == aD {
		goto D
	}
	H = 0
E:
	if H != 0 {
		goto F
	}
	if W == 0 {
		goto G
	}
	p = b + 52
	*(*int32)(unsafe.Add(a, uint32(p))) = l0
	if l0 == 0 {
		goto H
	}
	bM = Fn27955(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bM
I:
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	bO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bP = Fn25397(m, b+164, bN, bO, l5)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
d:
	K = l0
l:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bT = Fn25397(m, b+276, bR, bS, l5)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bX = Fn25397(m, b+220, bV, bW, l5)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+328))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if b0 != 0 {
		goto J
	}
K:
	cd = Fn25400(m, b+276, 47, l5)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	q = b + 44
	*(*int32)(unsafe.Add(a, uint32(q))) = l2
	if l2 == 0 {
		goto L
	}
	cf = Fn27955(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cf
M:
	cg = *(*int32)(unsafe.Add(a, uint32(q)))
	ch = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ci = Fn25397(m, cd, cg, ch, l5)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = Fn25400(m, b+220, 47, l5)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	r = b + 36
	*(*int32)(unsafe.Add(a, uint32(r))) = l2
	if l2 == 0 {
		goto N
	}
	cm = Fn27955(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cm
O:
	cn = *(*int32)(unsafe.Add(a, uint32(r)))
	co = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cp = Fn25397(m, ck, cn, co, l5)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	if l1 == 0 {
		goto m
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if cr == 0 {
		goto m
	}
	L = b + 28
	aI = 9225378
	*(*int32)(unsafe.Add(a, uint32(L))) = aI
	cs = Fn27955(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	cu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cv = Fn25397(m, b+276, ct, cu, l5)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	s = b + 20
	*(*int32)(unsafe.Add(a, uint32(s))) = l1
	if l1 == 0 {
		goto P
	}
	cx = Fn27955(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cx
Q:
	cy = *(*int32)(unsafe.Add(a, uint32(s)))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cA = Fn25397(m, cv, cy, cz, l5)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	N = b + 12
	aJ = 9225378
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ
	cC = Fn27955(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	cE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cF = Fn25397(m, b+220, cD, cE, l5)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	t = b + 4
	*(*int32)(unsafe.Add(a, uint32(t))) = l1
	if l1 == 0 {
		goto R
	}
	cH = Fn27955(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = cH
S:
	cI = *(*int32)(unsafe.Add(a, uint32(t)))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cK = Fn25397(m, cF, cI, cJ, l5)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
m:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+220))
	aK = cM + bZ + 1
	Z = Fn25725(m)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	cO = Fn27948(m, l1, 8544599)
	a = m.M
	if cO != 0 {
		goto e
	}
	cP = Fn27948(m, l2, 9180643)
	a = m.M
	if cP == 0 {
		goto i
	}
	cQ = Fn27948(m, l2, 8545032)
	a = m.M
	if cQ == 0 {
		goto i
	}
	cR = Fn27948(m, l2, 8545125)
	a = m.M
	if cR == 0 {
		goto i
	}
	cS = Fn27948(m, l2, 8545138)
	a = m.M
	if cS != 0 {
		goto e
	}
i:
	cT = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < cT {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, _consts[84]))
	if cU == 2 {
		goto n
	}
	cV = Fn26496(m, 25706096)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		goto n
	}
	cX = m.G0
	aa = cX - 16
	m.G0 = aa
	Fn26125(m, 24, 17610)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	d = Fn25405(m, 56)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if d == 0 {
		goto T
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(i)
	*(*int32)(unsafe.Add(a, _consts[85])) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 9
	O = 9057012
	Fn27733(m)
	a = m.M
	aL = Fn27947(m, O, 61)
	a = m.M
	if O == aL {
		goto U
	}
	ab = aL - O
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[86]))))
	if c0 != 0 {
		u = i
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, _consts[87]))
	if ac == 0 {
		u = i
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aM == 0 {
		u = i
		goto f
	}
	ad = aM
	ae = ac + 4
V:
	c1 = Fn27958(m, O, ad, ab)
	a = m.M
	if c1 == 0 {
		goto W
	}
X:
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aO != 0 {
		ad = aO
		ae = ae + 4
		goto V
	}
	u = i
f:
	af = u
Y:
	c3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < c3 {
		goto o
	}
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aP
	v = aa + 8
	if af != 0 {
		goto Z
	}
	P = 9355702
aa:
	*(*int32)(unsafe.Add(a, uint32(v))) = P
	if P == 0 {
		goto ab
	}
	c4 = Fn27955(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c4
ac:
	c5 = *(*int32)(unsafe.Add(a, uint32(v)))
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c7 = Fn25397(m, d, c5, c6, l5)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
o:
	m.G0 = aa + 16
	c9 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, _consts[88])) = c9
	Fn26497(m, 25706096)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
ad:
	db = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < db {
		goto j
	}
	dc = *(*int32)(unsafe.Add(a, _consts[85]))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ag = dd
ae:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if de == 0 {
		goto e
	}
	aR = 9355702
	aS = Fn26348(m, aR, ag, aK, aR, l1, l2, l3, l4, b+332, l5)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if aS != 0 {
		c = aS
		goto b
	}
	aT = 0
	dg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aT < dg {
		c = aT
		goto b
	}
e:
	if K != 0 {
		goto af
	}
	w = 8719032
ag:
	aU = *(*int32)(unsafe.Add(a, _consts[89]))
	if aU == 2 {
		goto ah
	}
	x = aU
ai:
	if x&-3 != 0 {
		y = x
		goto k
	}
	if Z != 0 {
		goto aj
	}
	if f != 0 {
		y = x
		goto k
	}
ak:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aY = Fn26348(m, dm, Z, aK, w, l1, l2, l3, l4, b+332, l5)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if aY != 0 {
		c = aY
		goto b
	}
	aZ = 0
	do = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aZ < do {
		c = aZ
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, _consts[89]))
	y = dp
k:
	if uint32(y) <= 1 {
		goto al
	}
	a2 = y
am:
	if a2 == 3 {
		goto an
	}
	ai = 0
	dx = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ai < dx {
		c = ai
		goto b
	}
	a4 = ai
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if a5 <= 0 {
		goto ap
	}
	a6 = a5
aq:
	*(*int32)(unsafe.Add(a, uint32(l5))) = a6
	c = a4
b:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+116)))
	if dy != 0 {
		goto ar
	}
as:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if dB != 0 {
		goto at
	}
au:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+228)))
	if dE != 0 {
		goto av
	}
aw:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	if dH != 0 {
		goto ax
	}
p:
	m.G0 = b + 336
	return c
c:
	W = z
	f = 1
	goto w
q:
	ao = aj
	ap = 0
	goto s
t:
	av = aq
	aw = 0
	goto v
x:
	F = b + 100
	ax = 8719032
	*(*int32)(unsafe.Add(a, uint32(F))) = ax
	bb = Fn27955(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(F)))
	bd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	be = Fn25397(m, b+164, bc, bd, l5)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		K = z
		goto l
	}
a:
	return 0
y:
	aA = az
	goto z
A:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aB = base.B2i32(bi == 47)
	goto B
C:
	if G != 0 {
		goto ay
	}
	n = b + 84
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	if l0 == 0 {
		goto az
	}
	bo = Fn27955(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bo
aA:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = Fn25397(m, b+164, bp, bq, l5)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto d
ay:
	l = b + 92
	X = G + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X == 0 {
		goto aB
	}
	bj = Fn27955(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bj
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bm = Fn25397(m, b+164, bk, bl, l5)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto d
aB:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto aC
az:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	goto aA
D:
	H = aE
	goto E
F:
	o = b + 76
	Y = H + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y == 0 {
		goto aD
	}
	bu = Fn27955(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bu
aE:
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bx = Fn25397(m, b+108, bv, bw, l5)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if W == 0 {
		goto aF
	}
	bE = Fn25397(m, b+164, l0, H-l0, l5)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if G != 0 {
		goto aG
	}
	aG = bG
aH:
	K = aG
	goto l
aD:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	goto aE
aF:
	I = b + 68
	aF = 8719032
	*(*int32)(unsafe.Add(a, uint32(I))) = aF
	bz = Fn27955(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(I)))
	bB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bC = Fn25397(m, b+164, bA, bB, l5)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto d
aG:
	aG = l0
	goto aH
G:
	J = b + 60
	aH = 8719032
	*(*int32)(unsafe.Add(a, uint32(J))) = aH
	bH = Fn27955(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bK = Fn25397(m, b+164, bI, bJ, l5)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	goto I
J:
	b1 = Fn25400(m, b+276, 47, l5)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	b5 = Fn25397(m, b1, b3, b4, l5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = Fn25400(m, b+220, 47, l5)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cb = Fn25397(m, b7, b9, ca, l5)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	goto S
j:
	ag = 9355702
	goto ae
n:
	aQ = *(*int32)(unsafe.Add(a, _consts[88]))
	if aQ <= 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aQ
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
	*(*int32)(unsafe.Add(a, _consts[85])) = 0
	goto o
U:
	af = 0
	goto Y
aI:
	u = aN + 1
	goto f
W:
	aN = ad + ab
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if c2 == 61 {
		goto aI
	}
	goto X
Z:
	P = af
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	goto ac
af:
	w = K
	goto ag
ah:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+276))
	aV = Fn26349(m, f, dh, w, l1, l2, l3, l4, b+332, l5)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if aV != 0 {
		c = aV
		goto b
	}
	aW = 0
	dj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if aW < dj {
		c = aW
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, _consts[89]))
	x = dk
	goto ai
aj:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aX = 0
	if f&base.B2i32(dl == aX) == aX {
		goto ak
	}
	y = x
	goto k
al:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	a0 = Fn26349(m, f, dq, w, l1, l2, l3, l4, b+332, l5)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if a0 != 0 {
		c = a0
		goto b
	}
	a1 = 0
	ds = *(*int32)(unsafe.Add(a, uint32(l5)))
	if a1 < ds {
		c = a1
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, _consts[89]))
	a2 = dt
	goto am
an:
	du = *(*int32)(unsafe.Add(a, uint32(b)+276))
	a3 = Fn26349(m, f, du, w, l1, l2, l3, l4, b+332, l5)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if a3 != 0 {
		c = a3
		goto b
	}
	ah = 0
	dw = *(*int32)(unsafe.Add(a, uint32(l5)))
	if dw <= ah {
		a4 = ah
		goto ao
	}
	c = ah
	goto b
ap:
	a6 = 4
	goto aq
ar:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn25407(m, dz)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto as
at:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn25407(m, dC)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto au
av:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn25407(m, dF)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto aw
ax:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn25407(m, dI)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto p
	goto p
}
