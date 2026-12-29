//go:build !arm64 && !amd64

package p79

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p78"
	"math"
	"unsafe"
)

func Fn692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	ae = Fn652(m, ad, l0)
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
	N = Fn629(m, bb, j, bc, 0, (ba^-1)<<11&1073741824, p, bd)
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
	au = Fn11264(m, k+base.B2i32(at != 0))
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = au
	bn = Fn654(m, au, j, s, af, L, k, at, l6)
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
	bq = Fn10037(m, l2, l3)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn11805(m, o+-32)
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
	Fn11874(m, aF, 9229755, d)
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
	ah = Fn626(m, a7, a8)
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
	Fn627(m, p)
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
	Fn9443(m, f)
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
	B = Fn9495(m, h, 1, q, 24)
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
	Fn8929(m, ao, 8, 8536016, ao)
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
	U = Fn629(m, b3, j, aQ, aR, 1073741824, p, b4)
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
	Fn9443(m, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	g = y
	goto b
B:
	Fn11805(m, o+-32)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	f = b
	n = k
	goto c
p:
	Fn11805(m, o+-16)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	c = aw
	goto D
T:
	bu = Fn11650(m, o+-16)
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
	Fn9443(m, c)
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
	H = Fn629(m, bW, j, bX, e, -1073741816, p, bY)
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
	Fn11874(m, 1, 9229755, o+-48)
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
	u = Fn9507(m, b, 1, l, 24)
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
	z = Fn9502(m, l&-8+24)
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
	Fn9443(m, c)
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
	Fn9443(m, c)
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
	Fn9443(m, b)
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
	v = Fn9502(m, l&-8+24)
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
	Fn28045(m, b)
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
	w = Fn9490(m, q&-8+24)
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
func Fn790(m *base.Module, l0 int32, l1 int32) {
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
	dz = Fn9565(m, dy, 9132883, b - -64)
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
		n = 23161624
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
	D = Fn11258(m, n, 8714586, 5)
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
	aZ = Fn11639(m, u, b+95)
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
	Fn11882(m, 9161190, 0)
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
	Fn8929(m, aR, 8192, 8939722, aR)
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
	E = Fn11258(m, n, 8397549, 6)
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
	ba = Fn11639(m, v, b+95)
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
	Fn11882(m, 9161246, 0)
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
		a4 = 8710982
	}
Y:
	g = a4
c:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8714586
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 5
	Fn9537(m, 2, 8679376, b+48)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto b
W:
	a4 = 8705109
	goto Y
K:
	g = 8780740
	goto c
J:
	g = 8800673
	goto c
R:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	g = 8493992
	goto c
V:
	g = 8896023
	goto c
U:
	g = 8891287
	goto c
O:
	g = 8414685
	goto c
T:
	g = 8839066
	goto c
S:
	g = 8839331
	goto c
Q:
	g = 8869551
	goto c
N:
	g = 8758555
	goto c
M:
	g = 8494133
	goto c
L:
	g = 8459864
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
	F = Fn11258(m, n, 8424730, 6)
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
	bl = Fn11639(m, w, b+95)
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
	Fn11882(m, 9177787, 0)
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
		bf = 8710982
	}
at:
	h = bf
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8397549
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 6
	Fn9537(m, 2, 8679376, b+32)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto b
ar:
	bf = 8705109
	goto at
af:
	h = 8780740
	goto d
ae:
	h = 8800673
	goto d
am:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	h = 8493992
	goto d
aq:
	h = 8896023
	goto d
ap:
	h = 8891287
	goto d
aj:
	h = 8414685
	goto d
ao:
	h = 8839066
	goto d
an:
	h = 8839331
	goto d
al:
	h = 8869551
	goto d
ai:
	h = 8758555
	goto d
ah:
	h = 8494133
	goto d
ag:
	h = 8459864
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
	H = Fn11258(m, n, 8404113, 8)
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
	bu = Fn11639(m, x, b+95)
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
	Fn11882(m, 9010795, 0)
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
		bq = 8710982
	}
aO:
	i = bq
e:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8424730
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	Fn9537(m, 2, 8679376, b+16)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto b
aM:
	bq = 8705109
	goto aO
aA:
	i = 8780740
	goto e
az:
	i = 8800673
	goto e
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	i = 8493992
	goto e
aL:
	i = 8896023
	goto e
aK:
	i = 8891287
	goto e
aE:
	i = 8414685
	goto e
aJ:
	i = 8839066
	goto e
aI:
	i = 8839331
	goto e
aG:
	i = 8869551
	goto e
aD:
	i = 8758555
	goto e
aC:
	i = 8494133
	goto e
aB:
	i = 8459864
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
	Fn9538(m, 1, 9106202, 0)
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
		bz = 8710982
	}
a7:
	j = bz
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8404113
	*(*int32)(unsafe.Add(a, uint32(b))) = 8
	Fn9537(m, 2, 8679376, b)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto b
a5:
	bz = 8705109
	goto a7
aT:
	j = 8780740
	goto f
aS:
	j = 8800673
	goto f
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	j = 8493992
	goto f
a4:
	j = 8896023
	goto f
a3:
	j = 8891287
	goto f
aX:
	j = 8414685
	goto f
a2:
	j = 8839066
	goto f
a1:
	j = 8839331
	goto f
aZ:
	j = 8869551
	goto f
aW:
	j = 8758555
	goto f
aV:
	j = 8494133
	goto f
aU:
	j = 8459864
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
	ek = Fn785(m, n, b+84, b+80)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek == 0 {
		goto b
	}
	em = *(*int32)(unsafe.Add(a, _consts[6]))
	en = Fn9574(m, l1, em)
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
	ep = Fn13344(m, k, a5, 8, X, bg, U)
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
	Fn13347(m, c)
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
	Fn9443(m, l)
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
	Fn9443(m, l)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	Fn11805(m, l1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bC = 0
	Fn8929(m, bC, 2, 8435030, bC)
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
	Fn13347(m, c)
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
func Fn963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ac = 9903344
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
	R = 9903344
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
func Fn1000(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn9659(m, as, ar, bO, 0, b+184)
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
	bS = Fn8912(m, J)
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
	K = Fn9660(m, bU, bV, 8821760, 4, 0, b+184)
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
	N = Fn9660(m, bZ, b0, 8823312, 8, 0, b+184)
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
	Fn11805(m, ac)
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
	o = Fn9269(m, J, 8992232, 16, aL, aL)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if o != 0 {
		goto M
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+204))
	aN = Fn21655(m, cd)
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
	Q = Fn9462(m)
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
	aP = Fn21658(m, p, c+16)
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
	aQ = Fn21652(m, p, bu, 637, aO, 638, cj)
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
	aS = Fn21659(m, p, aR)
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
	aT = 8701135
T:
	aU = Fn21657(m, p, aT)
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
	Fn11522(m, cn+28, b+180)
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
	Fn9443(m, c)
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
	Fn9443(m, c)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
f:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn21640(m, ds)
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
	aa = Fn21653(m, bx)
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
	Fn11522(m, dn, b+204)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)))
	dq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b))) = dq
	bq = Fn21927(m, dp, 10269, b)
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
	bE = Fn11648(m, af)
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
	de = Fn9235(m, o, 3)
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
	Fn1040(m, c9, c, e)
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
	Fn9443(m, c)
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
	T = Fn9660(m, a7, a6, 8823312, 8, 0, b+32)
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
	U = Fn9660(m, cB, cC, 8821760, 4, 0, b+32)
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
	V = Fn9660(m, cI, cJ, 8999763, 4, 0, b+32)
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
	Fn11805(m, ac)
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
	q = Fn21655(m, cR)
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
	bd = Fn21658(m, q, c+16)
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
	be = Fn21643(m, q, bb+16, cU)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if be != 0 {
		C = be
		goto g
	}
	bf = Fn21659(m, q, cA+16)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if bf != 0 {
		C = bf
		goto g
	}
	bg = Fn21657(m, q, cH+16)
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
	Fn9443(m, c)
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
	Fn8929(m, 0, 2, 8563506, b+ax)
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
	b9 = Fn9247(m, o, b+32)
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
	aM = Fn21655(m, cb)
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
	Fn1040(m, c5, c, D)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aN
Z:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Fn11524(m, dl)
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
func Fn1745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l6))) = 8436128
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8641315
	if l3 != 0 {
		goto y
	}
	c = t + 8
z:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8400119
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
	f = Fn9498(m, 1, aQ)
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
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9167623
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = 9167600
	e = aU
a:
	if p != t+12 {
		aN = e
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	Fn9443(m, dj)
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
	Fn1752(m, l0, aQ)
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
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8689228
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8876577
	e = 1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9090212
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8730327
	e = 1
	goto a
au:
	Fn1752(m, l0, U)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto g
	}
	e = 1
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9247447
	*(*int32)(unsafe.Add(a, uint32(l5))) = 9165248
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
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9165866
	*(*int32)(unsafe.Add(a, uint32(l5))) = 9165248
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
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8689195
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8876524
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
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8689297
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8842568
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
	z = Fn9490(m, U)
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
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9128886
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8971328
	aM = 1
t:
	Fn9443(m, z)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto g
	}
	e = aM
	goto a
aF:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8689261
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8842515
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
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9160153
	*(*int32)(unsafe.Add(a, uint32(l5))) = 9206922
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
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9090186
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8476565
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
	*(*int32)(unsafe.Add(a, uint32(l6))) = 8400119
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
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9128872
	*(*int32)(unsafe.Add(a, uint32(l5))) = 8971328
	aM = 1
	goto t
}
func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cp, b, cq, a2, af, w, E, j, h, n, a3, a4, cr, a5, cs, o int32
	var a6, ct, a7, cu, a8, cv, a9, cw, ba, ag, ah, ai, aj, x, v, k int32
	var i, p, bb, bc, cx, bd, cy, q, be, cz, bf, cA, bg, cB, bh, cC int32
	var bi, ak, al, am, f, c, d, g, an, bj, F, y, ao, bk, ap, aq int32
	var cD, bl, ar, as, bm, at, au, cE, bn, av, P, aw, bo, bp, bq, ax int32
	var br, ay, bs, G, z, az, bt, aA, aB, cF, bu, aC, aD, bv, aE, aF int32
	var cG, bw, aG, Q, aH, bx, by, bz, aI, bA, R, bB, bC, A, S, bD int32
	var B, aJ, bE, bF, T, H, U, cH, I, aK, cI, bG, bH, bI, r, cJ int32
	var V, aL, C, aM, bJ, aN, bK, J, bL, bM, bN, bO, W, bP, aO, cK int32
	var bQ, bR, bS, aP, bT, cL, K, aQ, cM, bU, bV, bW, s, cN, X, aR int32
	var D, aS, bX, aT, bY, L, bZ, b0, b1, b2, Y, b3, aU, cO, b4, b5 int32
	var b6, aV, b7, b8, Z, b9, aW, cP, ca, cb, cc, aX, cd, ce, aa, cf int32
	var aY, cQ, cg, ch, ci, aZ, cj int32
	var ck, cl, cm, cn, l, N, cR, cS, cT, O, cU, a0, e, cV, ab, ac float64
	var cW, cX, cY, cZ, t, c0, ad, ae, c1, c2, c3, c4, u float64
	var co, a1 int64
	_, _ = cJ, cN
	cp = m.G0
	b = cp - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	if l5 == -7 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	af = b + 12
	w = b + 8
	E = b + 4
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	if n < j {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(E)))
	if h < n {
		goto q
	}
	if h < o {
		goto r
	}
	if j <= o {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	ba = a9 - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(a9-cw), base.F64_convert_i32_s(o-n)), base.F64_convert_i32_s(o-j)))
s:
	ag = j
	ah = ba
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	*(*int32)(unsafe.Add(a, uint32(E))) = ag
g:
	ai = 1
k:
	if ai == 0 {
		goto a
	}
	aj = b + 8
	x = b + 12
	v = b + 4
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	if p < k {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if i < p {
		goto u
	}
	if i < q {
		goto v
	}
	if k <= q {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	bi = bh - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bh-cC), base.F64_convert_i32_s(q-p)), base.F64_convert_i32_s(q-k)))
w:
	ak = k
	al = bi
l:
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
h:
	am = 1
m:
	if am == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == g {
		goto x
	}
	if c == f {
		goto y
	}
	R = c - f
	bB = 31
	bC = R >> (uint(bB) % 32)
	A = R ^ bC - bC
	l = base.F64_convert_i32_u(A)
	S = d - g
	bD = S >> (uint(bB) % 32)
	B = S ^ bD - bD
	N = base.F64_convert_i32_u(B)
	if base.F64_eq(N, N)&base.F64_eq(l, l) == 0 {
		goto z
	}
	co = base.I64_reinterpret_f64(N)
	aJ = base.I32_wrap_i64(int64(uint64(co) >> 32))
	bE = base.I32_wrap_i64(co)
	if aJ-1072693248|bE == 0 {
		goto A
	}
	bF = int32(uint32(aJ)>>30) & 2
	a1 = base.I64_reinterpret_f64(l)
	T = bF | base.I32_wrap_i64(int64(uint64(a1)>>63))
	H = base.I32_wrap_i64(int64(uint64(a1)>>32)) & 2147483647
	if H|base.I32_wrap_i64(a1) == 0 {
		goto B
	}
	U = aJ & 2147483647
	if U|bE == 0 {
		goto C
	}
	if U != 2146435072 {
		goto D
	}
	if H != 2146435072 {
		goto E
	}
	cS = *(*float64)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[24])))
	e = cS
b:
	if uint32(A) <= uint32(B) {
		goto F
	}
	cL = m.G0
	K = cL - 16
	m.G0 = K
	aQ = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(aQ) <= 1072243195 {
		goto G
	}
	if 2146435072 <= uint32(aQ) {
		goto H
	}
	cM = Fn27895(m, e, K)
	a = m.M
	ad = *(*float64)(unsafe.Add(a, uint32(K)+8))
	ae = *(*float64)(unsafe.Add(a, uint32(K)))
	switch cM&3 - 1 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	c1 = Fn27896(m, ae, ad, 1)
	a = m.M
	u = c1
c:
	m.G0 = K + 16
	if base.F64_ne(u, float64(0)) != 0 {
		goto L
	}
	s = 1
M:
	cN = base.B2i32(c < f)
	if c < f {
		goto N
	}
	X = g
O:
	aR = base.I32_div_s(s, int32(2))
	if f < c {
		goto P
	}
	D = c
Q:
	aS = B << 1
	if 0 < s {
		goto R
	}
S:
	if c < f {
		goto T
	}
	L = c
U:
	bZ = (B - A) << 1
	b0 = aS - A
	if c < f {
		goto V
	}
	b1 = S
W:
	if b1 <= 0 {
		goto X
	}
	if L <= D {
		goto a
	}
	b2 = D
	Y = b0
	b3 = X
Y:
	aU = b2 + 1
	cO = base.B2i32(0 <= Y)
	if 0 <= Y {
		goto Z
	}
	b4 = aS
aa:
	b5 = cO + b3
	if 0 < s {
		goto ab
	}
ac:
	if aU != L {
		b2 = aU
		Y = Y + b4
		b3 = b5
		goto Y
	}
a:
	m.G0 = b + 16
	return
o:
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	Fn2125(m, l0, l1, l2, l3, l4, cq)
	a = m.M
	goto a
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a3 < j {
		goto ad
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	ck = base.F64_div(base.F64_convert_i32_s(cr-a4), base.F64_convert_i32_s(a3-n))
	*(*int32)(unsafe.Add(a, uint32(w))) = a4 - base.I32_trunc_sat_f64_s(base.F64_mul(ck, base.F64_convert_i32_s(n-j)))
	*(*int32)(unsafe.Add(a, uint32(af))) = j
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a5 <= h {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = h
	ah = cs + base.I32_trunc_sat_f64_s(base.F64_mul(ck, base.F64_convert_i32_s(h-a5)))
	goto j
ad:
	ai = 0
	goto k
q:
	if h < o {
		goto ae
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	ct = *(*int32)(unsafe.Add(a, uint32(b)))
	cl = base.F64_div(base.F64_convert_i32_s(ct-a6), base.F64_convert_i32_s(o-n))
	*(*int32)(unsafe.Add(a, uint32(w))) = a6 + base.I32_trunc_sat_f64_s(base.F64_mul(cl, base.F64_convert_i32_s(h-n)))
	*(*int32)(unsafe.Add(a, uint32(af))) = h
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if j <= a7 {
		goto g
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = cu - base.I32_trunc_sat_f64_s(base.F64_mul(cl, base.F64_convert_i32_s(a7-j)))
	goto s
ae:
	ai = 0
	goto k
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	cv = *(*int32)(unsafe.Add(a, uint32(w)))
	ag = h
	ah = a8 + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(a8-cv), base.F64_convert_i32_s(o-n)), base.F64_convert_i32_s(h-o)))
	goto j
t:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if bb < k {
		goto af
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	cx = *(*int32)(unsafe.Add(a, uint32(v)))
	cm = base.F64_div(base.F64_convert_i32_s(cx-bc), base.F64_convert_i32_s(bb-p))
	*(*int32)(unsafe.Add(a, uint32(x))) = bc - base.I32_trunc_sat_f64_s(base.F64_mul(cm, base.F64_convert_i32_s(p-k)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = k
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	if bd <= i {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	ak = i
	al = cy + base.I32_trunc_sat_f64_s(base.F64_mul(cm, base.F64_convert_i32_s(i-bd)))
	goto l
af:
	am = 0
	goto m
u:
	if i < q {
		goto ag
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	cn = base.F64_div(base.F64_convert_i32_s(cz-be), base.F64_convert_i32_s(q-p))
	*(*int32)(unsafe.Add(a, uint32(x))) = be + base.I32_trunc_sat_f64_s(base.F64_mul(cn, base.F64_convert_i32_s(i-p)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = i
	bf = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= bf {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	bi = cA - base.I32_trunc_sat_f64_s(base.F64_mul(cn, base.F64_convert_i32_s(bf-k)))
	goto w
ag:
	am = 0
	goto m
v:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	ak = i
	al = bg + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bg-cB), base.F64_convert_i32_s(q-p)), base.F64_convert_i32_s(i-q)))
	goto l
x:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if 2 <= an {
		goto ah
	}
	if c < f {
		goto ai
	}
	bp = f
aj:
	if f < c {
		goto ak
	}
	bq = f
al:
	ax = bp
am:
	Fn2120(m, l0, d, ax, l5)
	a = m.M
	br = ax + 1
	if bq+1 != br {
		ax = br
		goto am
	}
e:
	goto a
ah:
	bj = int32(uint32(an) >> 1)
	F = d + an + (bj ^ -1)
	y = d - bj
	if f != c {
		goto an
	}
	if y == F {
		Fn2120(m, l0, y, c, l5)
		a = m.M
		goto e
	}
an:
	if f < c {
		goto ao
	}
	ao = c
ap:
	bk = 0
	if bk < ao {
		goto aq
	}
	ap = bk
ar:
	if c < f {
		goto as
	}
	aq = c
at:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bl = cD - 1
	if aq < bl {
		goto au
	}
	ar = bl
av:
	if ar < ap {
		goto e
	}
	if y < F {
		goto aw
	}
	as = F
ax:
	bm = 0
	if bm < as {
		goto ay
	}
	at = bm
az:
	if F < y {
		goto aA
	}
	au = F
aB:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = cE - 1
	if au < bn {
		goto aC
	}
	av = bn
aD:
	if av < at {
		goto e
	}
	P = ap
aE:
	aw = at
aF:
	Fn2120(m, l0, aw, P, l5)
	a = m.M
	bo = aw + 1
	if av+1 != bo {
		aw = bo
		goto aF
	}
	if P < ar {
		P = P + 1
		goto aE
	}
	goto e
ao:
	ao = f
	goto ap
aq:
	ap = ao
	goto ar
as:
	aq = f
	goto at
au:
	ar = aq
	goto av
aw:
	as = y
	goto ax
ay:
	at = as
	goto az
aA:
	au = y
	goto aB
aC:
	av = au
	goto aD
ai:
	bp = c
	goto aj
ak:
	bq = c
	goto al
y:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if 2 <= ay {
		goto aG
	}
	if d < g {
		goto aH
	}
	by = g
aI:
	if g < d {
		goto aJ
	}
	bz = g
aK:
	aI = by
aL:
	Fn2120(m, l0, aI, c, l5)
	a = m.M
	bA = aI + 1
	if bz+1 != bA {
		aI = bA
		goto aL
	}
f:
	goto a
aG:
	bs = int32(uint32(ay) >> 1)
	G = c + ay + (bs ^ -1)
	z = c - bs
	if g != d {
		goto aM
	}
	if z == G {
		Fn2120(m, l0, d, z, l5)
		a = m.M
		goto f
	}
aM:
	if g < d {
		goto aN
	}
	az = d
aO:
	bt = 0
	if bt < az {
		goto aP
	}
	aA = bt
aQ:
	if d < g {
		goto aR
	}
	aB = d
aS:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = cF - 1
	if aB < bu {
		goto aT
	}
	aC = bu
aU:
	if aC < aA {
		goto f
	}
	if z < G {
		goto aV
	}
	aD = G
aW:
	bv = 0
	if bv < aD {
		goto aX
	}
	aE = bv
aY:
	if G < z {
		goto aZ
	}
	aF = G
a0:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bw = cG - 1
	if aF < bw {
		goto a1
	}
	aG = bw
a2:
	if aG < aE {
		goto f
	}
	Q = aA
a3:
	aH = aE
a4:
	Fn2120(m, l0, Q, aH, l5)
	a = m.M
	bx = aH + 1
	if aG+1 != bx {
		aH = bx
		goto a4
	}
	if Q < aC {
		Q = Q + 1
		goto a3
	}
	goto f
aN:
	az = g
	goto aO
aP:
	aA = az
	goto aQ
aR:
	aB = g
	goto aS
aT:
	aC = aB
	goto aU
aV:
	aD = z
	goto aW
aX:
	aE = aD
	goto aY
aZ:
	aF = z
	goto a0
a1:
	aG = aF
	goto a2
aH:
	by = d
	goto aI
aJ:
	bz = d
	goto aK
z:
	e = base.F64_add(l, N)
	goto b
A:
	cR = Fn27891(m, l)
	a = m.M
	e = cR
	goto b
i:
	e = a0
	goto b
E:
	cU = *(*float64)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[25])))
	a0 = cU
	goto i
D:
	if base.B2i32(H != 2146435072)&base.B2i32(uint32(H) <= uint32(U+67108864)) == 0 {
		goto a5
	}
	if bF != 0 {
		goto a6
	}
a7:
	cT = Fn27891(m, base.F64_abs(base.F64_div(l, N)))
	a = m.M
	O = cT
a8:
	switch T - 1 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	default:
		a0 = O
		goto i
	}
bc:
	e = float64(-3.141592653589793)
	goto b
bd:
	e = float64(3.141592653589793)
	goto b
B:
	switch T - 2 {
	case 0:
		goto bd
	case 1:
		goto bc
	default:
		a0 = l
		goto i
	}
C:
	e = base.F64_copysign(float64(1.5707963267948966), l)
	goto b
a5:
	e = base.F64_copysign(float64(1.5707963267948966), l)
	goto b
a6:
	if uint32(H+67108864) < uint32(U) {
		O = float64(0)
		goto a8
	}
	goto a7
bb:
	e = base.F64_add(base.F64_add(O, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
ba:
	e = base.F64_sub(float64(3.141592653589793), base.F64_add(O, float64(-1.2246467991473532e-16)))
	goto b
a9:
	e = base.F64_neg(O)
	goto b
be:
	ce = C
	aa = bM
	cf = V
bf:
	aY = ce + 1
	cQ = base.B2i32(0 <= aa)
	if 0 <= aa {
		goto bg
	}
	cg = aM
bh:
	ch = cf - cQ
	if 0 < r {
		goto bi
	}
n:
	if aY != J {
		ce = aY
		aa = aa + cg
		cf = ch
		goto bf
	}
	goto a
F:
	cH = m.G0
	I = cH - 16
	m.G0 = I
	aK = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(aK) <= 1072243195 {
		goto bj
	}
	if 2146435072 <= uint32(aK) {
		t = base.F64_sub(e, e)
		goto d
	}
	cI = Fn27895(m, e, I)
	a = m.M
	ab = *(*float64)(unsafe.Add(a, uint32(I)+8))
	ac = *(*float64)(unsafe.Add(a, uint32(I)))
	switch cI&3 - 1 {
	case 0:
		goto bk
	case 1:
		goto bl
	case 2:
		goto bm
	default:
	}
	cW = Fn27894(m, ac, ab)
	a = m.M
	t = cW
d:
	m.G0 = I + 16
	if base.F64_ne(t, float64(0)) != 0 {
		goto bn
	}
	r = 1
bo:
	cJ = base.B2i32(d < g)
	if d < g {
		goto bp
	}
	V = f
bq:
	aL = base.I32_div_s(r, int32(2))
	if g < d {
		goto br
	}
	C = d
bs:
	aM = A << 1
	if 0 < r {
		goto bt
	}
bu:
	if d < g {
		goto bv
	}
	J = d
bw:
	bL = (A - B) << 1
	bM = aM - B
	if d < g {
		goto bx
	}
	bN = R
by:
	if bN <= 0 {
		goto bz
	}
	if J <= C {
		goto a
	}
	bO = C
	W = bM
	bP = V
bA:
	aO = bO + 1
	cK = base.B2i32(0 <= W)
	if 0 <= W {
		goto bB
	}
	bQ = aM
bC:
	bR = cK + bP
	if 0 < r {
		goto bD
	}
bE:
	if aO != J {
		bO = aO
		W = W + bQ
		bP = bR
		goto bA
	}
	goto a
bj:
	if uint32(aK) < 1044816030 {
		t = float64(1)
		goto d
	}
	cV = Fn27894(m, e, float64(0))
	a = m.M
	t = cV
	goto d
bm:
	cZ = Fn27896(m, ac, ab, 1)
	a = m.M
	t = cZ
	goto d
bl:
	cY = Fn27894(m, ac, ab)
	a = m.M
	t = base.F64_neg(cY)
	goto d
bk:
	cX = Fn27896(m, ac, ab, 1)
	a = m.M
	t = base.F64_neg(cX)
	goto d
bn:
	bG = 1
	bH = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(a2), t))
	if uint32(bH) <= uint32(bG) {
		goto bF
	}
	bI = bH
bG:
	r = bI
	goto bo
bF:
	bI = bG
	goto bG
bp:
	V = c
	goto bq
br:
	C = g
	goto bs
bt:
	bJ = V - aL
	aN = bJ
bH:
	Fn2120(m, l0, C, aN, l5)
	a = m.M
	bK = aN + 1
	if bK < bJ+r {
		aN = bK
		goto bH
	}
	goto bu
bv:
	J = g
	goto bw
bx:
	bN = 0 - R
	goto by
bz:
	if J <= C {
		goto a
	}
	goto be
bB:
	bQ = bL
	goto bC
bD:
	bS = bR - aL
	aP = bS
bI:
	Fn2120(m, l0, aO, aP, l5)
	a = m.M
	bT = aP + 1
	if bT < bS+r {
		aP = bT
		goto bI
	}
	goto bE
G:
	if uint32(aQ) < 1045430272 {
		u = e
		goto c
	}
	c0 = Fn27896(m, e, float64(0), 0)
	a = m.M
	u = c0
	goto c
H:
	u = base.F64_sub(e, e)
	goto c
K:
	c4 = Fn27894(m, ae, ad)
	a = m.M
	u = base.F64_neg(c4)
	goto c
J:
	c3 = Fn27896(m, ae, ad, 1)
	a = m.M
	u = base.F64_neg(c3)
	goto c
I:
	c2 = Fn27894(m, ae, ad)
	a = m.M
	u = c2
	goto c
L:
	bU = 1
	bV = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(a2), u))
	if uint32(bV) <= uint32(bU) {
		goto bJ
	}
	bW = bV
bK:
	s = bW
	goto M
bJ:
	bW = bU
	goto bK
N:
	X = d
	goto O
P:
	D = f
	goto Q
R:
	bX = X - aR
	aT = bX
bL:
	Fn2120(m, l0, aT, D, l5)
	a = m.M
	bY = aT + 1
	if bY < bX+s {
		aT = bY
		goto bL
	}
	goto S
T:
	L = f
	goto U
bM:
	b8 = D
	Z = b0
	b9 = X
bN:
	aW = b8 + 1
	cP = base.B2i32(0 <= Z)
	if 0 <= Z {
		goto bO
	}
	ca = aS
bP:
	cb = b9 - cP
	if 0 < s {
		goto bQ
	}
bR:
	if aW != L {
		b8 = aW
		Z = Z + ca
		b9 = cb
		goto bN
	}
	goto a
V:
	b1 = 0 - S
	goto W
X:
	if L <= D {
		goto a
	}
	goto bM
Z:
	b4 = bZ
	goto aa
ab:
	b6 = b5 - aR
	aV = b6
bS:
	Fn2120(m, l0, aV, aU, l5)
	a = m.M
	b7 = aV + 1
	if b7 < b6+s {
		aV = b7
		goto bS
	}
	goto ac
bO:
	ca = bZ
	goto bP
bQ:
	cc = cb - aR
	aX = cc
bT:
	Fn2120(m, l0, aX, aW, l5)
	a = m.M
	cd = aX + 1
	if cd < cc+s {
		aX = cd
		goto bT
	}
	goto bR
bg:
	cg = bL
	goto bh
bi:
	ci = ch - aL
	aZ = ci
bU:
	Fn2120(m, l0, aY, aZ, l5)
	a = m.M
	cj = aZ + 1
	if cj < ci+r {
		aZ = cj
		goto bU
	}
	goto n
	goto n
}
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var cO, b, cP, cQ, as, H, U, l, j, p, bk, bl, cR, bm, cS, q int32
	var bn, cT, bo, cU, bp, cV, bq, cW, br, at, au, av, aw, I, z, n int32
	var k, r, bs, bt, cX, bu, cY, s, bv, cZ, bw, c0, bx, c1, by, c2 int32
	var bz, ax, ay, az, f, d, t, g, e, u, aA, bA, bB, ai, V, aj int32
	var bC, bD, bE, bF, c3, W, aB, c4, c5, X, aC, c6, bG, bH, bI, A int32
	var aD, bJ, Y, J, aE, bK, aF, aG, c7, bL, aH, aI, bM, aJ, aK, c8 int32
	var bN, aL, ak, aM, bO, bP, bQ, aN, bR, aO, bS, Z, K, aP, bT, aQ int32
	var aR, c9, bU, aS, aT, bV, aU, aV, da, bW, aW, al, aX, bX, bY, bZ int32
	var aY, b0, b1, b2, aZ, b3, a0, db, dc, b4, a1, h, aa, b5, b6, ab int32
	var am, B, dd, de, df, dg, dh, di, b7, dj, dk, dl, dm, dn, L, do int32
	var dp, b8, dq, N, b9, ca, v, a2, cb, cc, a3, cd, ce, C, dr, ds int32
	var dt, du, dv, dw, cf, dx, dy, dz, dA, dB, O, dC, dD, cg, dE, P int32
	var ch, ci, w, a4, cj, ck, a5, cl, cm, ac, a6, a7, cn, co, cp, a8 int32
	var a9, dF, dG, cq, ba, ad, i, cr, cs, ae, an, D, dH, dI, dJ, dK int32
	var dL, dM, ct, dN, dO, dP, dQ, dR, Q, dS, dT, cu, dU, R, cv, cw int32
	var x, bb, cx, cy, bc, cz, cA, E, dV, dW, dX, dY, dZ, d0, cB, d1 int32
	var d2, d3, d4, d5, S, d6, d7, cC, d8, T, cD, cE, y, bd, cF, cG int32
	var be, cH, cI, af, bf, bg int32
	var cJ, cK, cL, cM, o, ag, d9, ea, eb, ah, ec, bh, c, ed, ao, ap float64
	var ee, ef, eg, eh, F, ei, aq, ar, ej, ek, el, em, G, bi float64
	var cN, bj int64
	cO = m.G0
	b = cO - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if cP == 0 {
		goto t
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	as = b + 12
	H = b + 8
	U = b + 4
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	p = *(*int32)(unsafe.Add(a, uint32(as)))
	if p < l {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	if j < p {
		goto v
	}
	if j < q {
		goto w
	}
	if l <= q {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	cW = *(*int32)(unsafe.Add(a, uint32(H)))
	br = bq - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bq-cW), base.F64_convert_i32_s(q-p)), base.F64_convert_i32_s(q-l)))
x:
	at = l
	au = br
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	*(*int32)(unsafe.Add(a, uint32(U))) = at
k:
	av = 1
o:
	if av == 0 {
		goto b
	}
	aw = b + 8
	I = b + 12
	z = b + 4
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	r = *(*int32)(unsafe.Add(a, uint32(aw)))
	if r < n {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if k < r {
		goto z
	}
	if k < s {
		goto A
	}
	if n <= s {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	c2 = *(*int32)(unsafe.Add(a, uint32(I)))
	bz = by - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(by-c2), base.F64_convert_i32_s(s-r)), base.F64_convert_i32_s(s-n)))
B:
	ax = n
	ay = bz
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
l:
	az = 1
q:
	if az == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = f - d
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = g - e
	if t|u == 0 {
		goto C
	}
	o = base.F64_convert_i32_s(u)
	ag = base.F64_convert_i32_s(t)
	if base.F64_eq(ag, ag)&base.F64_eq(o, o) == 0 {
		goto D
	}
	cN = base.I64_reinterpret_f64(ag)
	aA = base.I32_wrap_i64(int64(uint64(cN) >> 32))
	bA = base.I32_wrap_i64(cN)
	if aA-1072693248|bA == 0 {
		goto E
	}
	bB = int32(uint32(aA)>>30) & 2
	bj = base.I64_reinterpret_f64(o)
	ai = bB | base.I32_wrap_i64(int64(uint64(bj)>>63))
	V = base.I32_wrap_i64(int64(uint64(bj)>>32)) & 2147483647
	if V|base.I32_wrap_i64(bj) == 0 {
		goto F
	}
	aj = aA & 2147483647
	if aj|bA == 0 {
		goto G
	}
	if aj != 2146435072 {
		goto H
	}
	if V != 2146435072 {
		goto I
	}
	ea = *(*float64)(unsafe.Add(a, uint32(ai<<3)+uint32(_consts[24])))
	c = ea
a:
	bC = 31
	bD = u >> (uint(bC) % 32)
	bE = t >> (uint(bC) % 32)
	bF = base.B2i32(uint32(t^bE-bE) <= uint32(u^bD-bD))
	if bF == 0 {
		goto J
	}
	c5 = m.G0
	X = c5 - 16
	m.G0 = X
	aC = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(aC) <= 1072243195 {
		goto K
	}
	if 2146435072 <= uint32(aC) {
		goto L
	}
	c6 = Fn27895(m, c, X)
	a = m.M
	aq = *(*float64)(unsafe.Add(a, uint32(X)+8))
	ar = *(*float64)(unsafe.Add(a, uint32(X)))
	switch c6&3 - 1 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto O
	default:
	}
	ej = Fn27896(m, ar, aq, 1)
	a = m.M
	G = ej
c:
	m.G0 = X + 16
	bi = G
P:
	if base.F64_eq(bi, float64(0)) != 0 {
		goto Q
	}
	bG = 1
	bH = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(cQ), base.F64_abs(bi)))
	if uint32(bH) <= uint32(bG) {
		goto R
	}
	bI = bH
S:
	A = bI
T:
	if t == 0 {
		goto U
	}
	if u == 0 {
		goto V
	}
	if bF == 0 {
		goto W
	}
	if 0 <= u {
		goto X
	}
	cn = e - g
	co = d - f
	cp = f
	a8 = g
	a9 = e
Y:
	dF = base.I32_div_s(co<<16, cn)
	if a9 < a8 {
		goto b
	}
	dG = base.I32_div_s(A, int32(-2))
	cq = 0
	ba = cq
	ad = cp
	i = a8
Z:
	if base.B2i32(A <= cq) == 0 {
		goto aa
	}
ab:
	af = ba + dF
	if 65536 <= af {
		goto ac
	}
	if 0 <= af {
		bf = af
		bg = ad
		goto r
	}
	bf = af + 65536
	bg = ad - 1
r:
	if i != a9 {
		ba = bf
		ad = bg
		i = i + 1
		goto Z
	}
b:
	m.G0 = b + 16
	return
t:
	Fn2124(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	goto b
u:
	bk = *(*int32)(unsafe.Add(a, uint32(U)))
	if bk < l {
		goto ad
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	cR = *(*int32)(unsafe.Add(a, uint32(b)))
	cJ = base.F64_div(base.F64_convert_i32_s(cR-bl), base.F64_convert_i32_s(bk-p))
	*(*int32)(unsafe.Add(a, uint32(H))) = bl - base.I32_trunc_sat_f64_s(base.F64_mul(cJ, base.F64_convert_i32_s(p-l)))
	*(*int32)(unsafe.Add(a, uint32(as))) = l
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if bm <= j {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	at = j
	au = cS + base.I32_trunc_sat_f64_s(base.F64_mul(cJ, base.F64_convert_i32_s(j-bm)))
	goto n
ad:
	av = 0
	goto o
v:
	if j < q {
		goto ae
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	cT = *(*int32)(unsafe.Add(a, uint32(b)))
	cK = base.F64_div(base.F64_convert_i32_s(cT-bn), base.F64_convert_i32_s(q-p))
	*(*int32)(unsafe.Add(a, uint32(H))) = bn + base.I32_trunc_sat_f64_s(base.F64_mul(cK, base.F64_convert_i32_s(j-p)))
	*(*int32)(unsafe.Add(a, uint32(as))) = j
	bo = *(*int32)(unsafe.Add(a, uint32(U)))
	if l <= bo {
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	br = cU - base.I32_trunc_sat_f64_s(base.F64_mul(cK, base.F64_convert_i32_s(bo-l)))
	goto x
ae:
	av = 0
	goto o
w:
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	cV = *(*int32)(unsafe.Add(a, uint32(H)))
	at = j
	au = bp + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bp-cV), base.F64_convert_i32_s(q-p)), base.F64_convert_i32_s(j-q)))
	goto n
y:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	if bs < n {
		goto af
	}
	bt = *(*int32)(unsafe.Add(a, uint32(I)))
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	cL = base.F64_div(base.F64_convert_i32_s(cX-bt), base.F64_convert_i32_s(bs-r))
	*(*int32)(unsafe.Add(a, uint32(I))) = bt - base.I32_trunc_sat_f64_s(base.F64_mul(cL, base.F64_convert_i32_s(r-n)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = n
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if bu <= k {
		goto l
	}
	cY = *(*int32)(unsafe.Add(a, uint32(z)))
	ax = k
	ay = cY + base.I32_trunc_sat_f64_s(base.F64_mul(cL, base.F64_convert_i32_s(k-bu)))
	goto p
af:
	az = 0
	goto q
z:
	if k < s {
		goto ag
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	cM = base.F64_div(base.F64_convert_i32_s(cZ-bv), base.F64_convert_i32_s(s-r))
	*(*int32)(unsafe.Add(a, uint32(I))) = bv + base.I32_trunc_sat_f64_s(base.F64_mul(cM, base.F64_convert_i32_s(k-r)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = k
	bw = *(*int32)(unsafe.Add(a, uint32(b)))
	if n <= bw {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(z)))
	bz = c0 - base.I32_trunc_sat_f64_s(base.F64_mul(cM, base.F64_convert_i32_s(bw-n)))
	goto B
ag:
	az = 0
	goto q
A:
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	c1 = *(*int32)(unsafe.Add(a, uint32(I)))
	ax = k
	ay = bx + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(bx-c1), base.F64_convert_i32_s(s-r)), base.F64_convert_i32_s(k-s)))
	goto p
C:
	Fn2120(m, l0, d, e, l5)
	a = m.M
	goto b
D:
	c = base.F64_add(o, ag)
	goto a
E:
	d9 = Fn27891(m, o)
	a = m.M
	c = d9
	goto a
m:
	c = bh
	goto a
I:
	ec = *(*float64)(unsafe.Add(a, uint32(ai<<3)+uint32(_consts[25])))
	bh = ec
	goto m
H:
	if base.B2i32(V != 2146435072)&base.B2i32(uint32(V) <= uint32(aj+67108864)) == 0 {
		goto ah
	}
	if bB != 0 {
		goto ai
	}
aj:
	eb = Fn27891(m, base.F64_abs(base.F64_div(o, ag)))
	a = m.M
	ah = eb
ak:
	switch ai - 1 {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	default:
		bh = ah
		goto m
	}
ao:
	c = float64(-3.141592653589793)
	goto a
ap:
	c = float64(3.141592653589793)
	goto a
F:
	switch ai - 2 {
	case 0:
		goto ap
	case 1:
		goto ao
	default:
		bh = o
		goto m
	}
G:
	c = base.F64_copysign(float64(1.5707963267948966), o)
	goto a
ah:
	c = base.F64_copysign(float64(1.5707963267948966), o)
	goto a
ai:
	if uint32(V+67108864) < uint32(aj) {
		ah = float64(0)
		goto ak
	}
	goto aj
an:
	c = base.F64_add(base.F64_add(ah, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
am:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(ah, float64(-1.2246467991473532e-16)))
	goto a
al:
	c = base.F64_neg(ah)
	goto a
J:
	c3 = m.G0
	W = c3 - 16
	m.G0 = W
	aB = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32)) & 2147483647
	if uint32(aB) <= 1072243195 {
		goto aq
	}
	if 2146435072 <= uint32(aB) {
		F = base.F64_sub(c, c)
		goto d
	}
	c4 = Fn27895(m, c, W)
	a = m.M
	ao = *(*float64)(unsafe.Add(a, uint32(W)+8))
	ap = *(*float64)(unsafe.Add(a, uint32(W)))
	switch c4&3 - 1 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	default:
	}
	ee = Fn27894(m, ap, ao)
	a = m.M
	F = ee
d:
	m.G0 = W + 16
	bi = F
	goto P
aq:
	if uint32(aB) < 1044816030 {
		F = float64(1)
		goto d
	}
	ed = Fn27894(m, c, float64(0))
	a = m.M
	F = ed
	goto d
at:
	eh = Fn27896(m, ap, ao, 1)
	a = m.M
	F = eh
	goto d
as:
	eg = Fn27894(m, ap, ao)
	a = m.M
	F = base.F64_neg(eg)
	goto d
ar:
	ef = Fn27896(m, ap, ao, 1)
	a = m.M
	F = base.F64_neg(ef)
	goto d
K:
	if uint32(aC) < 1045430272 {
		G = c
		goto c
	}
	ei = Fn27896(m, c, float64(0), 0)
	a = m.M
	G = ei
	goto c
L:
	G = base.F64_sub(c, c)
	goto c
O:
	em = Fn27894(m, ar, aq)
	a = m.M
	G = base.F64_neg(em)
	goto c
N:
	el = Fn27896(m, ar, aq, 1)
	a = m.M
	G = base.F64_neg(el)
	goto c
M:
	ek = Fn27894(m, ar, aq)
	a = m.M
	G = ek
	goto c
Q:
	A = 1
	goto T
R:
	bI = bG
	goto S
U:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if 2 <= aD {
		goto au
	}
	if g < e {
		goto av
	}
	bP = e
aw:
	if e < g {
		goto ax
	}
	bQ = e
ay:
	aN = bP
az:
	Fn2120(m, l0, d, aN, l5)
	a = m.M
	bR = aN + 1
	if bQ+1 != bR {
		aN = bR
		goto az
	}
i:
	goto b
au:
	bJ = int32(uint32(aD) >> 1)
	Y = d + aD + (bJ ^ -1)
	J = d - bJ
	if e != g {
		goto aA
	}
	if J == Y {
		Fn2120(m, l0, J, g, l5)
		a = m.M
		goto i
	}
aA:
	if e < g {
		goto aB
	}
	aE = g
aC:
	bK = 0
	if bK < aE {
		goto aD
	}
	aF = bK
aE:
	if g < e {
		goto aF
	}
	aG = g
aG:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bL = c7 - 1
	if aG < bL {
		goto aH
	}
	aH = bL
aI:
	if aH < aF {
		goto i
	}
	if J < Y {
		goto aJ
	}
	aI = Y
aK:
	bM = 0
	if bM < aI {
		goto aL
	}
	aJ = bM
aM:
	if Y < J {
		goto aN
	}
	aK = Y
aO:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bN = c8 - 1
	if aK < bN {
		goto aP
	}
	aL = bN
aQ:
	if aL < aJ {
		goto i
	}
	ak = aF
aR:
	aM = aJ
aS:
	Fn2120(m, l0, aM, ak, l5)
	a = m.M
	bO = aM + 1
	if aL+1 != bO {
		aM = bO
		goto aS
	}
	if ak < aH {
		ak = ak + 1
		goto aR
	}
	goto i
aB:
	aE = e
	goto aC
aD:
	aF = aE
	goto aE
aF:
	aG = e
	goto aG
aH:
	aH = aG
	goto aI
aJ:
	aI = J
	goto aK
aL:
	aJ = aI
	goto aM
aN:
	aK = J
	goto aO
aP:
	aL = aK
	goto aQ
av:
	bP = g
	goto aw
ax:
	bQ = g
	goto ay
V:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if 2 <= aO {
		goto aT
	}
	if f < d {
		goto aU
	}
	bY = d
aV:
	if d < f {
		goto aW
	}
	bZ = d
aX:
	aY = bY
aY:
	Fn2120(m, l0, aY, e, l5)
	a = m.M
	b0 = aY + 1
	if bZ+1 != b0 {
		aY = b0
		goto aY
	}
j:
	goto b
aT:
	bS = int32(uint32(aO) >> 1)
	Z = e + aO + (bS ^ -1)
	K = e - bS
	if d != f {
		goto aZ
	}
	if K == Z {
		Fn2120(m, l0, f, K, l5)
		a = m.M
		goto j
	}
aZ:
	if d < f {
		goto a0
	}
	aP = f
a1:
	bT = 0
	if bT < aP {
		goto a2
	}
	aQ = bT
a3:
	if f < d {
		goto a4
	}
	aR = f
a5:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = c9 - 1
	if aR < bU {
		goto a6
	}
	aS = bU
a7:
	if aS < aQ {
		goto j
	}
	if K < Z {
		goto a8
	}
	aT = Z
a9:
	bV = 0
	if bV < aT {
		goto ba
	}
	aU = bV
bb:
	if Z < K {
		goto bc
	}
	aV = Z
bd:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bW = da - 1
	if aV < bW {
		goto be
	}
	aW = bW
bf:
	if aW < aU {
		goto j
	}
	al = aQ
bg:
	aX = aU
bh:
	Fn2120(m, l0, al, aX, l5)
	a = m.M
	bX = aX + 1
	if aW+1 != bX {
		aX = bX
		goto bh
	}
	if al < aS {
		al = al + 1
		goto bg
	}
	goto j
a0:
	aP = d
	goto a1
a2:
	aQ = aP
	goto a3
a4:
	aR = d
	goto a5
a6:
	aS = aR
	goto a7
a8:
	aT = K
	goto a9
ba:
	aU = aT
	goto bb
bc:
	aV = K
	goto bd
be:
	aW = aV
	goto bf
aU:
	bY = f
	goto aV
aW:
	bZ = f
	goto aX
W:
	if 0 <= t {
		goto bi
	}
	b1 = e - g
	b2 = d - f
	aZ = f
	b3 = g
	a0 = d
bj:
	db = base.I32_div_s(b1<<16, b2)
	if a0 < aZ {
		goto b
	}
	dc = base.I32_div_s(A, int32(-2))
	b4 = 0
	a1 = b4
	h = aZ
	aa = b3
bk:
	if base.B2i32(A <= b4) == 0 {
		goto bl
	}
bm:
	ac = a1 + db
	if 65536 <= ac {
		goto bn
	}
	if 0 <= ac {
		a6 = ac
		a7 = aa
		goto s
	}
	a6 = ac + 65536
	a7 = aa - 1
s:
	if h != a0 {
		a1 = a6
		h = h + 1
		aa = a7
		goto bk
	}
	goto b
bi:
	b1 = u
	b2 = t
	aZ = d
	b3 = e
	a0 = f
	goto bj
bl:
	b5 = aa + dc
	b6 = 255
	ab = int32(uint32(a1)>>8) & b6
	am = ab ^ b6
	B = b5
bo:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if B < dd {
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if de < B {
		goto e
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	if h < df {
		goto e
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	if dg < h {
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if dh != 0 {
		goto bp
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l0)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+B<<2)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(dm+h))))
	L = dn
bq:
	if L == l5 {
		goto e
	}
	if ab != 0 {
		goto br
	}
bs:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	b8 = 2
	dq = *(*int32)(unsafe.Add(a, uint32(dp+B<<(uint(b8)%32))))
	N = 255
	b9 = l5 & N
	ca = (L&N - b9) * ab
	v = 8
	a2 = 128
	cb = int32(uint32(l5)>>(uint(v)%32)) & N
	cc = (int32(uint32(L)>>(uint(v)%32))&N - cb) * ab
	a3 = 16
	cd = int32(uint32(l5)>>(uint(a3)%32)) & N
	ce = (int32(uint32(L)>>(uint(a3)%32))&N - cd) * ab
	*(*int32)(unsafe.Add(a, uint32(dq+h<<(uint(b8)%32)))) = (ca+ca>>(uint(v)%32)+a2)>>(uint(v)%32) + b9 + (cc+cb<<(uint(v)%32)+cc>>(uint(v)%32)+a2)&-256 + (int32(uint32(ce+int32(uint32(ce)>>(uint(v)%32))+a2)>>(uint(v)%32))+cd)<<(uint(a3)%32)
e:
	C = B + 1
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if C < dr {
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if ds < C {
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	if h < dt {
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	if du < h {
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if dv != 0 {
		goto bt
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+C<<2)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(dA+h))))
	O = dB
bu:
	if O == l5 {
		goto f
	}
	if am != 0 {
		goto bv
	}
bw:
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	cg = 2
	dE = *(*int32)(unsafe.Add(a, uint32(dD+C<<(uint(cg)%32))))
	P = 255
	ch = l5 & P
	ci = (O&P - ch) * am
	w = 8
	a4 = 128
	cj = int32(uint32(l5)>>(uint(w)%32)) & P
	ck = (int32(uint32(O)>>(uint(w)%32))&P - cj) * am
	a5 = 16
	cl = int32(uint32(l5)>>(uint(a5)%32)) & P
	cm = (int32(uint32(O)>>(uint(a5)%32))&P - cl) * am
	*(*int32)(unsafe.Add(a, uint32(dE+h<<(uint(cg)%32)))) = (ci+ci>>(uint(w)%32)+a4)>>(uint(w)%32) + ch + (ck+cj<<(uint(w)%32)+ck>>(uint(w)%32)+a4)&-256 + (int32(uint32(cm+int32(uint32(cm)>>(uint(w)%32))+a4)>>(uint(w)%32))+cl)<<(uint(a5)%32)
f:
	if C < b5+A {
		B = C
		goto bo
	}
	goto bm
bp:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	b7 = 2
	dj = *(*int32)(unsafe.Add(a, uint32(di+B<<(uint(b7)%32))))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+h<<(uint(b7)%32))))
	L = dk
	goto bq
br:
	do = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	if L == do {
		goto e
	}
	goto bs
bt:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	cf = 2
	dx = *(*int32)(unsafe.Add(a, uint32(dw+C<<(uint(cf)%32))))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+h<<(uint(cf)%32))))
	O = dy
	goto bu
bv:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	if O == dC {
		goto f
	}
	goto bw
bn:
	a6 = ac - 65536
	a7 = aa + 1
	goto s
X:
	cn = u
	co = t
	cp = d
	a8 = e
	a9 = g
	goto Y
aa:
	cr = ad + dG
	cs = 255
	ae = int32(uint32(ba)>>8) & cs
	an = ae ^ cs
	D = cr
bx:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if i < dH {
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if dI < i {
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	if D < dJ {
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	if dK < D {
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if dL != 0 {
		goto by
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+i<<2)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ+D))))
	Q = dR
bz:
	if Q == l5 {
		goto g
	}
	if ae != 0 {
		goto bA
	}
bB:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	cu = 2
	dU = *(*int32)(unsafe.Add(a, uint32(dT+i<<(uint(cu)%32))))
	R = 255
	cv = l5 & R
	cw = (Q&R - cv) * ae
	x = 8
	bb = 128
	cx = int32(uint32(l5)>>(uint(x)%32)) & R
	cy = (int32(uint32(Q)>>(uint(x)%32))&R - cx) * ae
	bc = 16
	cz = int32(uint32(l5)>>(uint(bc)%32)) & R
	cA = (int32(uint32(Q)>>(uint(bc)%32))&R - cz) * ae
	*(*int32)(unsafe.Add(a, uint32(dU+D<<(uint(cu)%32)))) = (cw+cw>>(uint(x)%32)+bb)>>(uint(x)%32) + cv + (cy+cx<<(uint(x)%32)+cy>>(uint(x)%32)+bb)&-256 + (int32(uint32(cA+int32(uint32(cA)>>(uint(x)%32))+bb)>>(uint(x)%32))+cz)<<(uint(bc)%32)
g:
	E = D + 1
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
	if i < dV {
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[23])))
	if dW < i {
		goto h
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	if E < dX {
		goto h
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	if dY < E {
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[26])))
	if dZ != 0 {
		goto bC
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+i<<2)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+E))))
	S = d5
bD:
	if S == l5 {
		goto h
	}
	if an != 0 {
		goto bE
	}
bF:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	cC = 2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+i<<(uint(cC)%32))))
	T = 255
	cD = l5 & T
	cE = (S&T - cD) * an
	y = 8
	bd = 128
	cF = int32(uint32(l5)>>(uint(y)%32)) & T
	cG = (int32(uint32(S)>>(uint(y)%32))&T - cF) * an
	be = 16
	cH = int32(uint32(l5)>>(uint(be)%32)) & T
	cI = (int32(uint32(S)>>(uint(be)%32))&T - cH) * an
	*(*int32)(unsafe.Add(a, uint32(d8+E<<(uint(cC)%32)))) = (cE+cE>>(uint(y)%32)+bd)>>(uint(y)%32) + cD + (cG+cF<<(uint(y)%32)+cG>>(uint(y)%32)+bd)&-256 + (int32(uint32(cI+int32(uint32(cI)>>(uint(y)%32))+bd)>>(uint(y)%32))+cH)<<(uint(be)%32)
h:
	if E < cr+A {
		D = E
		goto bx
	}
	goto ab
by:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	ct = 2
	dN = *(*int32)(unsafe.Add(a, uint32(dM+i<<(uint(ct)%32))))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+D<<(uint(ct)%32))))
	Q = dO
	goto bz
bA:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	if Q == dS {
		goto g
	}
	goto bB
bC:
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
	cB = 2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+i<<(uint(cB)%32))))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+E<<(uint(cB)%32))))
	S = d2
	goto bD
bE:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[28])))
	if S == d6 {
		goto h
	}
	goto bF
ac:
	bf = af - 65536
	bg = ad + 1
	goto r
}
func Fn2323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, f, d, a5, a6, a7, a8, b, a9, ba, bb, bc, bd, be, G, bf int32
	var X, Y, bg, Z, q, aa, bh, ab, ac, ad, bi, bj, c, H, bk, bl int32
	var bm, e, bn, r, ae, af, I, ag, bo, s, ah, bp, bq, br, bs, bt int32
	var bu, t, ai, aj, J, k, bv, u, bw, ak, bx, by, al, bz, bA, am int32
	var bB, bC, K, an, v, ao, bD, bE, ap, aq, bF, g, bG, ar, bH, L int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, w, as, N, l, bR, x, bS int32
	var at, bT, bU, au, bV, bW, av, bX, bY, O, aw, y, ax, bZ, b0, ay int32
	var az, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, aA, aB, h, cb, cc int32
	var i, cd, ce, aC, aD, cf, P, n, j, aE, cg, ch, ci, cj, ck, cl int32
	var cm, z, aF, aG, Q, o, cn, A, co, aH, cp, cq, aI, cr, cs, aJ int32
	var ct, cu, R, aK, B, aL, cv, cw, aM, aN, cx, cy, cz, cA, cB, cC int32
	var cD, cE, S, aO, cF, cG, cH, cI, cJ, cK, C, aP, aQ, T, p, cL int32
	var D, cM, aR, cN, cO, aS, cP, cQ, aT, cR, cS, U, aU, E, aV, cT int32
	var cU, aW, aX, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, V, aY int32
	var W, aZ, a0, a1, a2, c6, c7, c8, a3, c9, da, db, dc, dd, de, a4 int32
	F = 0
	f = m.G0
	d = f + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = F
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(f+-32))) = f + -16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f + -8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f + -4
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f + -20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f + -12
	a6 = Fn9565(m, a5, 9040101, f+-48)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == -1 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	b = Fn11259(m, 25538200, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
m:
	Fn9538(m, 1, 8697499, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
b:
	m.G0 = d - -64
	return
a:
	return
n:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if bd == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if G < 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if G == 0 {
		goto q
	}
	Y = X * 255
	if G <= Y {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	Fn9538(m, 3, 8876764, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
l:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ba&1 != 0 {
		goto n
	}
	goto m
o:
	Fn9543(m, 2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
p:
	Fn9538(m, 3, 9212670, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if q != 0 {
		goto r
	}
	bi = Fn9498(m, 1, Z)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = bi
s:
	H = 0
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[bk].(func(*base.Module, int32, int32))(m, c, H)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e = Fn9490(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ae = r + 16
	if r == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ag != 0 {
		goto u
	}
v:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(bo) < uint32(I) {
		goto w
	}
	s = I
d:
	if s == 0 {
		goto e
	}
	if r != 0 {
		goto x
	}
	ah = 9357320
y:
	base.MemoryCopy(m, e, ah, s)
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t == 0 {
		goto f
	}
	ai = t & 3
	aj = 0
	if 4 <= uint32(t) {
		goto z
	}
	an = aj
A:
	v = an + e
	ao = ai
B:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bE = bD ^ 54
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bE)
	ap = 1
	aq = ao - ap
	if aq != 0 {
		v = v + ap
		ao = aq
		goto B
	}
f:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = Fn9490(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+60))
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	L = 0
	bI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[bI].(func(*base.Module, int32, int32))(m, c, L)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[bL].(func(*base.Module, int32, int32, int32))(m, c, e, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[bN].(func(*base.Module, int32, int32, int32))(m, c, ar+16, bH)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[bP].(func(*base.Module, int32, int32))(m, g, c)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w == 0 {
		goto g
	}
	as = w & 3
	if 4 <= uint32(w) {
		goto C
	}
	aw = L
D:
	y = aw + e
	ax = as
E:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	b0 = bZ ^ 106
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(b0)
	ay = 1
	az = ax - ay
	if az != 0 {
		y = y + ay
		ax = az
		goto E
	}
g:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[b2].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[b5].(func(*base.Module, int32, int32, int32))(m, c, e, b4)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[b7].(func(*base.Module, int32, int32, int32))(m, c, g, b1)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[b9].(func(*base.Module, int32, int32))(m, g, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aA != 0 {
		goto F
	}
G:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+44))
	h = Fn9490(m, aB&-8+24)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = Fn9490(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aC = 1
	aD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cf = base.I32_div_u_s(ce-aC, aD)
	P = cf + aC
	if P != 0 {
		goto H
	}
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if a0 != 0 {
		goto J
	}
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a1 != 0 {
		goto L
	}
M:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a2 != 0 {
		goto N
	}
O:
	Fn9443(m, e)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c7 != 0 {
		goto P
	}
	a3 = c
Q:
	Fn9443(m, a3)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	Fn9443(m, g)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Fn9443(m, i)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dd = 0
	*(*uint8)(unsafe.Add(a, uint32(h+dc+16))) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	de = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if de&64 != 0 {
		goto R
	}
	a4 = 262
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a4
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = X
	goto c
r:
	aa = Fn9498(m, 1, q+Z)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ab = 1
	ac = q - aa&(q-ab)
	ad = aa + ac
	*(*uint8)(unsafe.Add(a, uint32(ad-ab))) = uint8(ac)
	c = ad
	goto s
w:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[bp].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[br].(func(*base.Module, int32, int32, int32))(m, c, ae, I)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[bt].(func(*base.Module, int32, int32))(m, e, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto e
t:
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if af == 0 {
		s = H
		goto d
	}
	base.MemoryFill(m, e, int32(0), af)
	s = H
	goto d
u:
	base.MemoryFill(m, e, int32(0), ag)
	goto v
x:
	ah = ae
	goto y
z:
	J = aj
T:
	k = J + e
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = 54
	bw = bv ^ u
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bw)
	ak = k + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	by = bx ^ u
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(by)
	al = k + 2
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bA = bz ^ u
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bA)
	am = k + 3
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	bC = bB ^ u
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(bC)
	K = J + 4
	if t&-4 != K {
		J = K
		goto T
	}
	if ai == 0 {
		goto f
	}
	an = K
	goto A
C:
	N = L
U:
	l = N + e
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	x = 106
	bS = bR ^ x
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bS)
	at = l + 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bU = bT ^ x
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bU)
	au = l + 2
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bW = bV ^ x
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bW)
	av = l + 3
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bY = bX ^ x
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(bY)
	O = N + 4
	if w&-4 != O {
		N = O
		goto U
	}
	if as == 0 {
		goto g
	}
	aw = O
	goto D
F:
	base.MemoryFill(m, e, int32(0), aA)
	goto G
H:
	n = aD
	j = 1
V:
	*(*uint8)(unsafe.Add(a, uint32(d)+43)) = uint8(j)
	aE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aE != 0 {
		goto W
	}
X:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(cg) < uint32(n) {
		goto Y
	}
	if n == 0 {
		goto h
	}
	base.MemoryCopy(m, e, g, n)
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z == 0 {
		goto i
	}
	aF = z & 3
	aG = 0
	if 4 <= uint32(z) {
		goto Z
	}
	aK = aG
aa:
	B = aK + e
	aL = aF
ab:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	cw = cv ^ 54
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cw)
	aM = 1
	aN = aL - aM
	if aN != 0 {
		B = B + aM
		aL = aN
		goto ab
	}
i:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[cx].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[cA].(func(*base.Module, int32, int32, int32))(m, c, e, cz)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if 2 <= uint32(j) {
		goto ac
	}
ad:
	S = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if S == 0 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if aO == 0 {
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[cF].(func(*base.Module, int32, int32, int32))(m, c, S+16, aO)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
j:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[cH].(func(*base.Module, int32, int32, int32))(m, c, f+-21, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[cJ].(func(*base.Module, int32, int32))(m, i, c)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C == 0 {
		goto k
	}
	aP = C & 3
	aQ = 0
	if 4 <= uint32(C) {
		goto ae
	}
	aU = aQ
af:
	E = aU + e
	aV = aP
ag:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cU = cT ^ 106
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(cU)
	aW = 1
	aX = aV - aW
	if aX != 0 {
		E = E + aW
		aV = aX
		goto ag
	}
k:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[cW].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[cZ].(func(*base.Module, int32, int32, int32))(m, c, e, cY)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[c1].(func(*base.Module, int32, int32, int32))(m, c, i, cV)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[c3].(func(*base.Module, int32, int32))(m, i, c)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aY = V * (j - 1)
	if j == P {
		goto ah
	}
	W = V
ai:
	if W != 0 {
		goto aj
	}
ak:
	aZ = j + 1
	if uint32(aZ) <= uint32(P) {
		n = V
		j = aZ
		goto V
	}
	goto I
W:
	base.MemoryFill(m, e, int32(0), aE)
	goto X
Y:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[ch].(func(*base.Module, int32, int32))(m, c, 0)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[cj].(func(*base.Module, int32, int32, int32))(m, c, g, n)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[cl].(func(*base.Module, int32, int32))(m, e, c)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto h
Z:
	Q = aG
al:
	o = Q + e
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	A = 54
	co = cn ^ A
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(co)
	aH = o + 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cq = cp ^ A
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cq)
	aI = o + 2
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cs = cr ^ A
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(cs)
	aJ = o + 3
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	cu = ct ^ A
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cu)
	R = Q + 4
	if z&-4 != R {
		Q = R
		goto al
	}
	if aF == 0 {
		goto i
	}
	aK = R
	goto aa
ac:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[cD].(func(*base.Module, int32, int32, int32))(m, c, i, cC)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto ad
ae:
	T = aQ
am:
	p = T + e
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	D = 106
	cM = cL ^ D
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cM)
	aR = p + 1
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	cO = cN ^ D
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(cO)
	aS = p + 2
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	cQ = cP ^ D
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(cQ)
	aT = p + 3
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cS = cR ^ D
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cS)
	U = T + 4
	if C&-4 != U {
		T = U
		goto am
	}
	if aP == 0 {
		goto k
	}
	aU = U
	goto af
ah:
	W = c5 - aY
	goto ai
aj:
	base.MemoryCopy(m, aY+(h+16), i, W)
	goto ak
J:
	base.MemoryFill(m, e, int32(0), a0)
	goto K
L:
	base.MemoryFill(m, i, int32(0), a1)
	goto M
N:
	base.MemoryFill(m, g, int32(0), a2)
	goto O
P:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c-1))))
	a3 = c - c8
	goto Q
R:
	a4 = 6
	goto S
}
func Fn2324(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, a2, b, a3, a4, a5, a6, c, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, aa, q, ab, bg, ac, ad, ae, bh, bi, d, bj, bk, bl, bm, e int32
	var bn, bo, h, bp, bq, f, br, bs, k, bt, af, r, ag, bu, bv, bw int32
	var bx, by, bz, bA, s, ah, ai, I, l, bB, t, bC, aj, bD, bE, ak int32
	var bF, bG, al, bH, bI, J, am, u, an, bJ, bK, ao, ap, v, aq, ar int32
	var w, x, y, bL, z, bM, as, bN, bO, at, bP, bQ, au, bR, bS, K int32
	var L, N, O, av, bT, bU, P, aw, ax, Q, R, ay, S, az, n, aA int32
	var aB, aC, aD, A, bV, bW, o, bX, aE, bY, g, aF, aG, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var aH, ci, aI, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, B, aJ, aK, C, p, D, cD, cE, cF int32
	var aL, aM, cG, cH, cI, aN, aO, cJ, cK, cL, aP, aQ, cM, cN, cO, T int32
	var U, E, V, aR, cP, cQ, cR, W, aS, aT, cS, X, aU, aV, cT, aW int32
	var cU, cV, cW, cX, cY, aX, cZ, c0, c1, aY, i, c2, aZ, c3, F, G int32
	var H, a0, c4, c5, Y, c6, c7, a1, c8, Z, c9, da int32
	j = 0
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	*(*uint8)(unsafe.Add(a, uint32(b)+51)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 51
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 72
	a4 = Fn9565(m, a3, 8745422, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == -1 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = Fn11259(m, 25538200, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
j:
	Fn9538(m, 1, 8697499, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
k:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 2147483644 <= uint32(ba) {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bc <= 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if be < 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+40))
	q = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if q != 0 {
		goto o
	}
	bh = Fn9498(m, 1, aa)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	d = bh
p:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[bk].(func(*base.Module, int32, int32))(m, d, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e = Fn9490(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = Fn9490(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = Fn9490(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+32))
	k = Fn9490(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ag != 0 {
		goto q
	}
r:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(bu) < uint32(r) {
		goto s
	}
	if r == 0 {
		goto d
	}
	base.MemoryCopy(m, e, af, r)
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if s == 0 {
		goto c
	}
	ah = s & 3
	ai = 0
	if 4 <= uint32(s) {
		goto t
	}
	am = ai
u:
	u = am + e
	an = ah
v:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bK = bJ ^ 54
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bK)
	ao = 1
	ap = an - ao
	if ap != 0 {
		u = u + ao
		an = ap
		goto v
	}
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if v == 0 {
		goto c
	}
	aq = v & 3
	ar = 0
	if 4 <= uint32(v) {
		goto x
	}
	L = ar
y:
	N = L + e
	O = L + h
	av = aq
z:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	bU = bT ^ 106
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bU)
	P = 1
	aw = av - P
	if aw != 0 {
		N = N + P
		O = O + P
		av = aw
		goto z
	}
c:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto A
	}
	if ax&1 != 0 {
		n = Q
		goto e
	}
	S = Q
B:
	az = base.I32_div_s(S, int32(2))
	n = az + (S - az<<1)
e:
	aA = 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aC = base.I32_div_u_s(n-aA, aB)
	aD = aC + aA
	A = Fn9493(m, aD, aB, 0)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	o = Fn9493(m, bW, 1, 4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE != 0 {
		goto C
	}
D:
	if uint32(aC) <= 2147483646 {
		goto E
	}
F:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aU != 0 {
		goto G
	}
H:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aV != 0 {
		goto I
	}
J:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aW = cT + 4
	if aW != 0 {
		goto K
	}
L:
	Fn9443(m, e)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn9443(m, h)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn9443(m, o)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cX != 0 {
		goto M
	}
	aX = d
N:
	Fn9443(m, aX)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn9443(m, f)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Fn9443(m, k)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = Fn9490(m, aY&-8+24)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aZ = i + 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
	if c3 == 1 {
		goto O
	}
	if n != 0 {
		goto P
	}
f:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Z = c8
g:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(i+Z+16))) = uint8(c9)
	Fn9443(m, A)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
i:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if a8&1 != 0 {
		goto k
	}
	goto j
l:
	Fn9538(m, 3, 8542047, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
m:
	Fn9538(m, 4, 9213396, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
n:
	Fn9538(m, 5, 9212670, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
o:
	ab = Fn9498(m, 1, q+aa)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ac = 1
	ad = q - ab&(q-ac)
	ae = ab + ad
	*(*uint8)(unsafe.Add(a, uint32(ae-ac))) = uint8(ad)
	d = ae
	goto p
q:
	base.MemoryFill(m, e, int32(0), ag)
	goto r
s:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[bv].(func(*base.Module, int32, int32))(m, d, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[bx].(func(*base.Module, int32, int32, int32))(m, d, af, r)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[bz].(func(*base.Module, int32, int32))(m, e, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto d
t:
	I = ai
Q:
	l = I + e
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	t = 54
	bC = bB ^ t
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(bC)
	aj = l + 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bE = bD ^ t
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bE)
	ak = l + 2
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bG = bF ^ t
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bG)
	al = l + 3
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bI = bH ^ t
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bI)
	J = I + 4
	if s&-4 != J {
		I = J
		goto Q
	}
	if ah == 0 {
		goto w
	}
	am = J
	goto u
x:
	w = ar
R:
	x = w + h
	y = w + e
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	z = 106
	bM = bL ^ z
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bM)
	as = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(y+as))))
	bO = bN ^ z
	*(*uint8)(unsafe.Add(a, uint32(x+as))) = uint8(bO)
	at = 2
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(y+at))))
	bQ = bP ^ z
	*(*uint8)(unsafe.Add(a, uint32(x+at))) = uint8(bQ)
	au = 3
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(y+au))))
	bS = bR ^ z
	*(*uint8)(unsafe.Add(a, uint32(x+au))) = uint8(bS)
	K = w + 4
	if v&-4 != K {
		w = K
		goto R
	}
	if aq == 0 {
		goto c
	}
	L = K
	goto y
A:
	R = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	if ax&1 != 0 {
		n = R
		goto e
	}
	ay = R << 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	S = ay
	goto B
C:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	base.MemoryCopy(m, o, bY, aE)
	goto D
E:
	g = 1
S:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG = 8
	*(*int32)(unsafe.Add(a, uint32(o+aF))) = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(aG)%32)) ^ base.I32_rotr(g, aG)
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[bZ].(func(*base.Module, int32, int32))(m, d, 0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[b2].(func(*base.Module, int32, int32, int32))(m, d, e, b1)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[b4].(func(*base.Module, int32, int32, int32))(m, d, o, aF+4)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[b6].(func(*base.Module, int32, int32))(m, f, d)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[b9].(func(*base.Module, int32, int32))(m, d, 0)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[cc].(func(*base.Module, int32, int32, int32))(m, d, h, cb)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[ce].(func(*base.Module, int32, int32, int32))(m, d, f, b8)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[cg].(func(*base.Module, int32, int32))(m, f, d)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aH != 0 {
		goto T
	}
U:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 2 <= ci {
		goto V
	}
W:
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if X != 0 {
		goto X
	}
Y:
	if g < aD {
		g = g + 1
		goto S
	}
	goto F
T:
	base.MemoryCopy(m, k, f, aH)
	goto U
V:
	aI = 1
Z:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[ck].(func(*base.Module, int32, int32))(m, d, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[cn].(func(*base.Module, int32, int32, int32))(m, d, e, cm)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[cp].(func(*base.Module, int32, int32, int32))(m, d, f, cj)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[cr].(func(*base.Module, int32, int32))(m, f, d)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[cu].(func(*base.Module, int32, int32))(m, d, 0)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[cx].(func(*base.Module, int32, int32, int32))(m, d, h, cw)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[cz].(func(*base.Module, int32, int32, int32))(m, d, f, ct)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[cB].(func(*base.Module, int32, int32))(m, f, d)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if B == 0 {
		goto h
	}
	aJ = B & 3
	aK = 0
	if 4 <= uint32(B) {
		goto aa
	}
	U = aK
ab:
	E = U + k
	V = U + f
	aR = aJ
ac:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cR = cP ^ cQ
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(cR)
	W = 1
	aS = aR - W
	if aS != 0 {
		E = E + W
		V = V + W
		aR = aS
		goto ac
	}
h:
	aT = aI + 1
	cS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aT < cS {
		aI = aT
		goto Z
	}
	goto W
aa:
	C = aK
ad:
	p = C + k
	D = C + f
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cF = cD ^ cE
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(cF)
	aL = 1
	aM = p + aL
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(D+aL))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cI = cG ^ cH
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cI)
	aN = 2
	aO = p + aN
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(D+aN))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cL = cJ ^ cK
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(cL)
	aP = 3
	aQ = p + aP
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(D+aP))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cO = cM ^ cN
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(cO)
	T = C + 4
	if B&-4 != T {
		C = T
		goto ad
	}
	if aJ == 0 {
		goto h
	}
	U = T
	goto ab
X:
	base.MemoryCopy(m, A+X*(g-1), k, X)
	goto Y
G:
	base.MemoryFill(m, e, int32(0), aU)
	goto H
I:
	base.MemoryFill(m, h, int32(0), aV)
	goto J
K:
	base.MemoryFill(m, o, int32(0), aW)
	goto L
M:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	aX = d - cY
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		Z = F
		goto g
	}
	base.MemoryCopy(m, aZ, A, F)
	Z = F
	goto g
P:
	G = aZ
	H = A
	a0 = n
ae:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c4)>>4))+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(c5)
	Y = 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6&15)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(G+Y))) = uint8(c7)
	a1 = a0 - Y
	if a1 != 0 {
		G = G + 2
		H = H + Y
		a0 = a1
		goto ae
	}
	goto f
	goto f
}
func Fn2538(m *base.Module, l0 int32, l1 int32) {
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
	af = Fn9547(m, B, ae)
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
	ah = Fn9547(m, C, ag)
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
	u = 9357320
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
	bm = Fn9553(m, D, b+76, ai)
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
	bq = Fn9553(m, E, b+72, aj)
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
	bu = Fn9553(m, F, b+68, ak)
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
	Fn2368(m, b - -64, b+56, ax+16, aw, b+48)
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
	Fn2368(m, b+60, b+52, J+16, bG, b+48)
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
	K = Fn2548(m, bK, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c = Fn2548(m, bN, bO)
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
	f = Fn2546(m, b+48)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < aA {
		goto P
	}
	d = Fn2546(m, b+48)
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
	Fn26087(m, f, bW, bX, b+48)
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
	Fn26087(m, d, b0, b1, b+48)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < aD {
		goto S
	}
	aE = Fn25006(m, o, b+48)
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
	g = Fn9504(m, aG, 4, 0)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	L = Fn9504(m, aG, 4, 0)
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
	Fn9443(m, a5)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
k:
	Fn23998(m, aE)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
g:
	Fn23998(m, d)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
W:
	Fn23998(m, f)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e = b
b:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+60))
	Fn9443(m, cD)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	x = e
j:
	cF = *(*int32)(unsafe.Add(a, uint32(x)+64))
	Fn9443(m, cF)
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
	Fn9530(m, bb, ba, 0, a8, a9)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	s = b
	goto d
m:
	Fn9529(m, 2, 6)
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
	bz = Fn28022(m, w+ao)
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
	am = Fn9547(m, v, al)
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
	Fn9538(m, 3, 8956880, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	s = b
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1073741823
	Fn9538(m, 4, 8956880, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	s = b
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1073741823
	Fn9538(m, 5, 8956880, b+32)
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
	Fn2377(m, 0, 9174582)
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
	Fn2377(m, 0, 9174582)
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
	Fn2377(m, 0, 9249555)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto W
Q:
	*(*int32)(unsafe.Add(a, _consts[31])) = aB
	Fn2377(m, 0, 9249175)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
R:
	*(*int32)(unsafe.Add(a, _consts[31])) = aC
	Fn2377(m, 0, 9249506)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
S:
	*(*int32)(unsafe.Add(a, _consts[31])) = aD
	Fn2377(m, 0, 9249126)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
T:
	*(*int32)(unsafe.Add(a, _consts[31])) = aF
	Fn2377(m, 0, 8685594)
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
	b8 = Fn26089(m, f)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aP = Fn26090(m, f)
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
	cd = Fn26089(m, d)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aR = Fn26090(m, d)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if aR != -1 {
		goto ad
	}
ae:
	Fn26091(m, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn26089(m, f)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	a3 = Fn26090(m, f)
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
	Fn9443(m, a4)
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
	ci = Fn24383(m, aE, cg+U<<(uint(aT)%32), aQ-U, ch+W<<(uint(aT)%32), aS-W)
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
	cq = Fn26089(m, d)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	a2 = Fn26090(m, d)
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
func Fn3736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var y, C, v, w, k, b, j, h, z, d, Q, D, R, S, a, p int32
	var q, T, E, F, G, H, I, J, K, l, n, U, L, N, O, e int32
	var x, P, A, B, i, s, t, u, V, W, X, Y, Z, f, g, r int32
	var o int32
	y = *(*int32)(unsafe.Add(c, uint32(l0)))
	C = *(*int32)(unsafe.Add(c, uint32(l1)))
	v = y + C
	if C == 0 {
		goto y
	}
	w = l2 + l3<<2
	k = y
	b = l2
z:
	j = k + 1
	h = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if base.B2i32(129 <= uint32(h))&base.B2i32(h != 160) == 0 {
		goto A
	}
	if uint32((h+95)&255) <= 62 {
		goto B
	}
	if uint32(h) <= 237 {
		goto C
	}
	switch h - 253 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	default:
		O = j
	}
G:
	*(*int32)(unsafe.Add(c, uint32(b))) = -1
	e = O
a:
	f = e
	g = b + 4
b:
	if uint32(v) <= uint32(f) {
		r = g
		o = f
		goto f
	}
	if uint32(g) < uint32(w) {
		k = f
		b = g
		goto z
	}
	r = g
	o = f
f:
	*(*int32)(unsafe.Add(c, uint32(l0))) = o
	*(*int32)(unsafe.Add(c, uint32(l1))) = v - o
	return (r - l2) >> 2
y:
	r = l2
	o = y
	goto f
A:
	z = b + 4
	if h != 128 {
		goto H
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = 92
	f = j
	g = z
	goto b
I:
	*(*int32)(unsafe.Add(c, uint32(b))) = h
	f = j
	g = z
	goto b
H:
	if h != 92 {
		goto I
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = 165
	f = j
	g = z
	goto b
g:
	if (w-b)>>2 < s {
		goto J
	}
	V = int32(*(*uint16)(unsafe.Add(c, uint32(i)+2)))
	*(*int32)(unsafe.Add(c, uint32(b))) = V
	W = int32(*(*uint16)(unsafe.Add(c, uint32(i)+4)))
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = W
	X = int32(*(*uint16)(unsafe.Add(c, uint32(i)+6)))
	*(*int32)(unsafe.Add(c, uint32(b)+8)) = X
	if u != 0 {
		f = d
		g = b + 12
		goto b
	}
	Y = int32(*(*uint16)(unsafe.Add(c, uint32(i)+8)))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = Y
	if t != 0 {
		f = d
		g = b + 16
		goto b
	}
	Z = int32(*(*uint16)(unsafe.Add(c, uint32(i)+10)))
	*(*int32)(unsafe.Add(c, uint32(b)+16)) = Z
	f = d
	g = b + 20
	goto b
K:
	i = 22485052
	s = F
	t = G
	u = H
	goto g
j:
	i = B
	s = 3
	t = 0
	u = 1
	goto g
u:
	B = 22485064
	goto j
v:
	B = 22485076
	goto j
k:
	i = A
	s = 4
	t = 1
	u = 0
	goto g
l:
	A = 22485100
	goto k
m:
	A = 22485112
	goto k
n:
	A = 22485124
	goto k
i:
	P = 0
	i = x
	s = 5
	t = P
	u = P
	goto g
o:
	x = 22485136
	goto i
p:
	x = 22485148
	goto i
q:
	x = 22485160
	goto i
r:
	x = 22485172
	goto i
s:
	B = 22485088
	goto j
B:
	*(*int32)(unsafe.Add(c, uint32(b))) = h + 65216
	e = j
	goto a
d:
	U = *(*int32)(unsafe.Add(c, uint32(n<<2)+uint32(_consts[32])))
	L = 1
	N = int32(*(*uint16)(unsafe.Add(c, uint32(U+l<<(uint(L)%32)+a<<(uint(L)%32)))))
	if N == 0 {
		O = d
		goto G
	}
	if w-b < 5 {
		goto L
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = N
	if uint32(a-1086) <= 3 {
		goto M
	}
	switch a - 945 {
	case 0, 6:
		goto N
	default:
	}
	if base.B2i32(a != 1220)&base.B2i32(a&16382 != 1208) == 0 {
		goto O
	}
	switch a - 7897 {
	case 0, 1, 15, 26, 28, 29, 30, 31, 32, 33, 34, 44, 45, 63:
		goto P
	default:
	}
	if uint32(a) < 8178 {
		e = d
		goto a
	}
P:
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 63614
	f = d
	g = b + 8
	goto b
C:
	if j == v {
		goto Q
	}
	d = k + 2
	Q = int32(*(*uint8)(unsafe.Add(c, uint32(k)+1)))
	D = 1
	R = int32(*(*uint16)(unsafe.Add(c, uint32(Q<<(uint(D)%32))+uint32(_consts[33]))))
	S = int32(*(*uint16)(unsafe.Add(c, uint32(h<<(uint(D)%32))+uint32(_consts[34]))))
	a = R + S
	if uint32(a) <= 137 {
		goto R
	}
	if 179 < uint32(a-752) {
		goto w
	}
	if uint32(a) < 772 {
		goto S
	}
	if uint32(a) < 782 {
		goto c
	}
	if uint32(a) < 802 {
		goto T
	}
	if uint32(a) < 812 {
		goto c
	}
	if uint32(a) < 821 {
		goto U
	}
	if uint32(a) < 833 {
		goto w
	}
	if uint32(a) < 842 {
		goto V
	}
	if uint32(a) < 846 {
		goto c
	}
	if uint32(a) < 858 {
		goto W
	}
	if uint32(a) < 866 {
		goto X
	}
	if uint32(a) < 878 {
		goto Y
	}
	if uint32(a) < 906 {
		goto Z
	}
	p = 22485028
	q = -906
h:
	T = int32(*(*uint16)(unsafe.Add(c, uint32(p)+4)))
	*(*int32)(unsafe.Add(c, uint32(b))) = T + (a + q)
	e = d
	goto a
Q:
	*(*int32)(unsafe.Add(c, uint32(b))) = -1
	r = b + 4
	o = v
	goto f
x:
	*(*int32)(unsafe.Add(c, uint32(b))) = K
	e = d
	goto a
c:
	I = int32(*(*uint16)(unsafe.Add(c, uint32(a<<1)+uint32(_consts[35]))))
	if I != 0 {
		goto aa
	}
	J = -1
ab:
	K = J
	goto x
R:
	switch a - 28 {
	case 0:
		goto ac
	case 1, 2, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51:
		goto c
	case 3:
		goto ad
	case 4:
		goto ae
	case 5:
		goto af
	case 32:
		goto ag
	case 52:
		goto ah
	case 53:
		goto ai
	default:
	}
	if a != 137 {
		goto c
	}
	*(*int32)(unsafe.Add(c, uint32(b))) = 172
	e = d
	goto a
ai:
	*(*int32)(unsafe.Add(c, uint32(b))) = 163
	e = d
	goto a
ah:
	*(*int32)(unsafe.Add(c, uint32(b))) = 162
	e = d
	goto a
ag:
	*(*int32)(unsafe.Add(c, uint32(b))) = 8722
	e = d
	goto a
af:
	*(*int32)(unsafe.Add(c, uint32(b))) = 8214
	e = d
	goto a
ae:
	*(*int32)(unsafe.Add(c, uint32(b))) = 12316
	e = d
	goto a
ad:
	*(*int32)(unsafe.Add(c, uint32(b))) = 65340
	e = d
	goto a
ac:
	*(*int32)(unsafe.Add(c, uint32(b))) = 8212
	e = d
	goto a
e:
	if 7417 < uint32(a-940) {
		goto t
	}
	if uint32(a) <= 969 {
		goto aj
	}
	if uint32(a) < 1030 {
		goto c
	}
	if uint32(a) < 1057 {
		goto ak
	}
	if uint32(a) < 1074 {
		goto c
	}
	if uint32(a) < 1090 {
		goto al
	}
	if uint32(a) < 1128 {
		goto c
	}
	if uint32(a) < 1153 {
		goto am
	}
	if uint32(a) < 1208 {
		goto c
	}
	if uint32(a) < 1257 {
		goto an
	}
	if uint32(a) < 1292 {
		goto c
	}
	if uint32(a) < 1362 {
		goto ao
	}
	if uint32(a) < 7897 {
		goto t
	}
	if uint32(a) < 7961 {
		goto ap
	}
	if uint32(a) <= 8177 {
		goto t
	}
	l = -8178
	n = 7
	goto d
aq:
	if a == 969 {
		goto K
	}
	goto e
Z:
	if a <= 1032 {
		goto ar
	}
	switch a - 1314 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if a == 1033 {
		goto l
	}
	if a == 1081 {
		goto s
	}
	goto e
X:
	if a <= 1032 {
		goto as
	}
	switch a - 1314 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if a == 1033 {
		goto l
	}
	if a != 1081 {
		goto e
	}
	goto s
w:
	E = a - 832
	if 483 < uint32(E) {
		goto e
	}
	if a <= 1032 {
		goto at
	}
	switch a - 1314 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
	if a == 1033 {
		goto l
	}
	if a == 1081 {
		goto s
	}
	goto e
S:
	p = 22484992
	q = -752
	goto h
T:
	p = 22484998
	q = -782
	goto h
U:
	p = 22485004
	q = -812
	goto h
V:
	p = 22485010
	q = -833
	goto h
W:
	p = 22485016
	q = -846
	goto h
Y:
	p = 22485022
	q = -866
	goto h
at:
	F = 3
	G = 0
	H = 1
	switch E {
	case 0:
		i = 22485040
		s = F
		t = G
		u = H
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45:
		goto e
	case 26:
		goto o
	case 27:
		goto m
	case 28:
		goto u
	case 46:
		goto p
	case 47:
		goto n
	case 48:
		goto v
	default:
		goto aq
	}
as:
	switch a - 858 {
	case 0:
		goto o
	case 1:
		goto m
	case 2:
		goto u
	default:
		goto e
	case 20:
		goto p
	case 21:
		goto n
	case 22:
		i = 22485076
		s = 3
		t = 0
		u = 1
		goto g
	}
ar:
	switch a - 858 {
	case 0:
		goto o
	case 1:
		goto m
	default:
		goto e
	case 20:
		goto p
	case 21:
		goto n
	case 22:
		goto v
	}
t:
	if 7807 < uint32(a) {
		K = -1
		goto x
	}
	goto c
aj:
	l = -940
	n = 0
	goto d
ak:
	l = -1030
	n = 1
	goto d
al:
	l = -1074
	n = 2
	goto d
am:
	l = -1128
	n = 3
	goto d
an:
	l = -1208
	n = 4
	goto d
ao:
	l = -1292
	n = 5
	goto d
ap:
	l = -7897
	n = 6
	goto d
aa:
	J = I
	goto ab
F:
	if w-b < 5 {
		goto au
	}
	*(*int64)(unsafe.Add(c, uint32(b))) = 273224344543270
	f = j
	g = b + 8
	goto b
E:
	*(*int32)(unsafe.Add(c, uint32(b))) = 8482
	e = j
	goto a
D:
	*(*int32)(unsafe.Add(c, uint32(b))) = 169
	e = j
	goto a
au:
	r = b
	o = k
	goto f
L:
	r = b
	o = k
	goto f
M:
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 63610
	f = d
	g = b + 8
	goto b
N:
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 63615
	f = d
	g = b + 8
	goto b
O:
	*(*int32)(unsafe.Add(c, uint32(b)+4)) = 8413
	f = d
	g = b + 8
	goto b
J:
	r = b
	o = k
	goto f
}
func Fn4859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, ax, b, c, ay, s, az, aA, aB, aC, aD, E, F, t, u, G int32
	var aE, H, aF, I, v, J, w, aG, aH, aI, K, aJ, d, aK, aL, aM int32
	var aN, aO, L, aP, h, aQ, x, aR, N, aS, aT, aU, aV, aW, O, aX int32
	var aY, aZ, a0, a1, P, Q, a2, R, a3, a4, l, S, T, U, V, y int32
	var a5, a6, z, a7, W, a8, n, a9, X, ba, i, bb, bc, bd, Y, Z int32
	var aa, be, A, ab, bf, o, ac, ad, bg, ae, bh, bi, af, bj, bk, bl int32
	var bm, bn, bo, B, ag, bp, bq, C, e, br, bs, bt, ah, bu, ai, bv int32
	var bw, bx, by, p, bz, bA, bB, bC, bD, aj, ak, al, bE, bF, bG, am int32
	var f, bH, bI, an, bJ, bK, q, bL, bM, bN, bO, bP, r, bQ, bR, bS int32
	var ao, bT, bU, bV, ap, bW, bX, bY, bZ, b0, b1, b2, b3, aq, ar, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, as, ch, D, j int32
	var ci, cj, ck, cl, cm, at, au, cn, co, av, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, g int32
	var aw, cB, cC, cD, cE, cF int64
	_ = aQ
	k = 0
	ax = m.G0
	b = ax - 176
	m.G0 = b
	c = Fn4858(m, l0, l5, l1, l2, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c == 0 {
		g = k
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if az == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aA != 0 {
		goto r
	}
j:
	Fn7985(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9222(m, l0, l5, l3, 61, 9280347, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	g = k
b:
	m.G0 = b + 176
	return g
a:
	return 0
r:
	aD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aD == 4 {
		goto s
	}
t:
	Fn7985(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l1
	Fn9222(m, l0, l5, l3, 44, 9280168, b+160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	g = k
	goto b
u:
	Fn4834(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	d = Fn9500(m, K+17, aJ-1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch aL - 114 {
	case 0:
		goto v
	default:
	case 5:
		goto k
	}
w:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = l3 & 128
	if ag == 0 {
		goto l
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bp != 0 {
		goto l
	}
	bq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = 0
	e = Fn4882(m, B+16, bq, C, C, C)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if e == 0 {
		goto x
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(e)+228)))
	if ah&96 != 0 {
		goto y
	}
	if ah&256 != 0 {
		goto z
	}
	aj = e + 180
A:
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak != 0 {
		am = ak
		goto m
	}
	al = Fn4877(m, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if al != 0 {
		am = al
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	Fn9222(m, l0, l5, l3, 21, 9285084, b+96)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
h:
	Fn9443(m, d)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	Fn7985(m, c)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	g = 0
	goto b
s:
	E = s + 16
	F = 8621488
	if E == F {
		goto B
	}
	t = E
	u = F
	G = 4
C:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[36]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[36]))))
	if H == I {
		goto D
	}
	w = H - I
n:
	if w == 0 {
		goto u
	}
	goto t
B:
	w = 0
	goto n
E:
	w = 0
	goto n
D:
	v = 1
	J = G - v
	if J != 0 {
		t = t + v
		u = u + v
		G = J
		goto C
	}
	goto E
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aO = Fn28022(m, d)
	a = m.M
	L = 0
	aP = m.G0
	h = aP - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	aw = 1000000000
	aQ = Fn27780(m, L, aw, h+8)
	a = m.M
	cB = *(*int64)(unsafe.Add(a, uint32(h)+8))
	cC = base.I64_div_u_s(cB, aw)
	m.G0 = h + 16
	x = Fn4891(m, aN, d, aO, l2, L, b+168, base.I32_wrap_i64(cC))
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	if x == 0 {
		goto F
	}
	O = Fn9233(m, 22786232, x, 0, l2)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn7985(m, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if l5 == 0 {
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	if a0 == 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	P = Fn11258(m, a1, 8621488, 4)
	a = m.M
	if P == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	R = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if a3 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if a4 != 0 {
		goto c
	}
	l = Fn11258(m, Q, 8510286, 8)
	a = m.M
	if l == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if S == 12 {
		goto G
	}
	V = S
	y = l
H:
	if V != 4 {
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a5&-61441 != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	z = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	W = a7 & -61441
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = W
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = a8 | W
c:
	n = Fn11258(m, Q, 8996467, 8)
	a = m.M
	if n == 0 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if a9 == 12 {
		goto I
	}
	i = n
J:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	Fn4817(m, bc+24)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Y&65280 == 0 {
		o = i
		goto o
	}
	if Y&255 == 10 {
		goto K
	}
	A = i
L:
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf + 1
	o = A
o:
	cD = *(*int64)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(ad)+32)) = bg
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = cD
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+228)))
	bi = bh | 2
	*(*uint16)(unsafe.Add(a, uint32(ae)+228)) = uint16(bi)
d:
	if l4 == 0 {
		g = O
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bj = *(*int32)(unsafe.Add(a, uint32(af)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+48))
	bl = *(*int32)(unsafe.Add(a, uint32(af)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	bn = Fn11854(m, 4096, 9032305, b+144)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = bn
	g = O
	goto b
v:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if aM != 43 {
		goto w
	}
	goto k
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if N != 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	Fn9222(m, l0, l5, l3, 22, 9284901, b+112)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto h
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	Fn9222(m, l0, l5, l3, 22, 8580673, b+128)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9443(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto h
G:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if U == 0 {
		goto c
	}
	V = U
	y = T
	goto H
I:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if ba == 0 {
		goto d
	}
	i = X
	goto J
K:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = Z + 8
	be = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+17)))
	if be == 0 {
		o = aa
		goto o
	}
	A = aa
	goto L
p:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cx = Fn9233(m, 22786232, cw, 0, l2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	g = cx
	goto b
e:
	Fn9443(m, d)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto p
N:
	Fn7985(m, c)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+106)))
	if b4&1 != 0 {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	b6 = Fn4843(m, aq, b5, b+168, 2)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b8
	Fn9222(m, l0, l5, l3, 68, 8580673, b+32)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9443(m, ca)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn4821(m, cc)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	g = 0
	goto b
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ap != 0 {
		goto O
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	Fn9222(m, l0, l5, l3, 16, 9284856, b+48)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
P:
	Fn9443(m, d)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn7985(m, c)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	g = k
	goto b
l:
	bS = Fn28022(m, d)
	a = m.M
	ao = 0
	bT = Fn4883(m, b+172, B, d, bS, 8623239, ao, b+168, ao)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT == -1 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bV != 0 {
		goto N
	}
	goto f
x:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	Fn9222(m, l0, l5, l3, 71, 8779847, b+80)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto h
y:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = 0
	bv = Fn4883(m, b+172, bu, 8629929, 14, 8623239, ai, b+168, ai)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv == -1 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bx == 0 {
		goto f
	}
	Fn9443(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if l4 != 0 {
		goto Q
	}
R:
	Fn7985(m, c)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto p
Q:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bz&64 == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l4))) = p
	goto R
S:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = bA + 1
	goto T
m:
	f = Fn9498(m, 1, 112)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = 0
	bI = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bI
	an = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+106)))
	bK = bJ | 33
	*(*uint16)(unsafe.Add(a, uint32(f)+106)) = uint16(bK)
	q = Fn9498(m, 1, 20)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+229)))
	if bM&1 == 0 {
		goto U
	}
V:
	bO = *(*int32)(unsafe.Add(a, uint32(f)+76))
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bO + 1
	Fn7985(m, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if l4 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if bQ&64 == 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	goto e
z:
	bC = *(*int32)(unsafe.Add(a, _consts[38]))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+224))
	aj = bC + bD*12
	goto A
U:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+176))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = bN + 1
	goto V
W:
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bR + 1
	goto X
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn9222(m, l0, l5, l3, 16, 8580673, b - -64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn9443(m, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto P
q:
	if ag == 0 {
		goto g
	}
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if cf&1 != 0 {
		goto g
	}
	cg = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(cg)
	as = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ch = *(*int32)(unsafe.Add(a, uint32(as)+16))
	D = *(*int32)(unsafe.Add(a, uint32(ch)+48))
	j = D + 16
	ci = *(*int32)(unsafe.Add(a, uint32(as)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+228)))
	if cj&96 == 0 {
		goto i
	}
	ck = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if ck != 14 {
		goto i
	}
	cE = *(*int64)(unsafe.Add(a, uint32(j)))
	cF = *(*int64)(unsafe.Add(a, uint32(D+22)))
	if cE^8391102699028377646|(cF^8099847274348508275) != 0 {
		goto i
	}
	cl = 0
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(cl)
g:
	if l4 == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cp = *(*int32)(unsafe.Add(a, uint32(av)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(av)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cq
	ct = Fn11854(m, 4096, 9032305, b+16)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = ct
	goto e
i:
	cm = Fn28022(m, j)
	a = m.M
	at = Fn28010(m, j, 47, cm+1)
	a = m.M
	if at == 0 {
		*(*int64)(unsafe.Add(a, _consts[40])) = 0
		goto g
	}
	au = at - j
	*(*int32)(unsafe.Add(a, _consts[41])) = au
	cn = Fn9500(m, j, au)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = cn
	goto g
}
func Fn5000(m *base.Module, l0 int32, l1 int32) {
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
	ak = Fn9556(m, ad, aD)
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
	al = Fn9556(m, ae, aE)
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
	e = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn9538(m, 1, 8788102, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
b:
	m.G0 = d + 32
	return
s:
	Fn9529(m, 2, 3)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	F = 0
	Fn9530(m, 1, F, F, F, F)
	a = m.M
	b4 = m.ExcPending
	if b4 == 0 {
		goto b
	}
a:
	return
p:
	Fn9530(m, 9, aT, 0, 20, aS)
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
	Fn9530(m, aM, aM, ci+16, 0, G)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
B:
	cg = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn9530(m, 9, 3, 0, 18, G)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
E:
	Fn9538(m, 2, 8788102, 0)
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
	cJ = Fn4972(m, P+8, b0-2)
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
	Fn11882(m, 9229054, 0)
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
	ac = Fn4972(m, O+8, bS)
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
	t = Fn4972(m, N+8, ax)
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
	at = Fn4972(m, L+8, as-1)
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
	Fn9538(m, 2, 9236799, 0)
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
	Fn9538(m, 2, 9236747, 0)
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
	Fn9538(m, 2, 9236799, 0)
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
	Fn9538(m, 2, 9236799, 0)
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
func Fn5126(m *base.Module, l0 int32, l1 int32) {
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
	dv = *(*int32)(unsafe.Add(a, _consts[43]))
	dw = Fn9987(m, dv, 8413250, 0)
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
	bb = Fn9547(m, u, ba)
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
	Fn9530(m, aZ, a0, 0, a1, aY)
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
	eQ = Fn5451(m, c, w, k)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	if 0 <= eQ {
		goto k
	}
	Fn9443(m, w)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
P:
	dy = Fn5550(m, c)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if 0 <= dy {
		goto K
	}
	Fn5017(m, c)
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
	Fn9529(m, a9, -1)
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
	Fn8929(m, bf, 2, 8464332, bf)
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
	bS = 9082797
	if bR == bS {
		goto ab
	}
	aa = bR
	ab = bS
	bT = 4
ac:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[36]))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+uint32(_consts[36]))))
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
	bY = 9021096
	if v == bY {
		goto ae
	}
	ae = v
	af = bY
	bZ = 4
af:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[36]))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+uint32(_consts[36]))))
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
	cm = 9126529
	if v == cm {
		goto ai
	}
	as = v
	at = cm
	cn = 4
aj:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[36]))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(eb)+uint32(_consts[36]))))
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
	c5 = 9040037
	if c4 == c5 {
		goto ao
	}
	aU = c4
	aV = c5
	c6 = 5
ap:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(et)+uint32(_consts[36]))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+uint32(_consts[36]))))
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
	Fn5445(m, e+16, p, 9071613, 8)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	Fn5484(m, e+16, b)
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
	eA = Fn11655(m, r)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	i = eA
s:
	Fn5484(m, e+16, i)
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
	Fn9443(m, i)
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
	Fn8929(m, 0, 2, 9264479, e)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	g = -1
	goto b
aw:
	Fn5445(m, e+16, p, 9071613, 8)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn5484(m, e+16, b)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto r
V:
	bh = b + 16
	bi = 9105740
	if bh == bi {
		goto ax
	}
	B = bh
	C = bi
	bj = 6
ay:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[36]))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[36]))))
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
	Fn8929(m, bn, 2, 8917881, bn)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	g = -1
	goto b
X:
	bo = b + 16
	bp = 9065741
	if bo == bp {
		goto aC
	}
	G = bo
	H = bp
	bq = 4
aD:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+uint32(_consts[36]))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[36]))))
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
	bv = 9092288
	if bu == bv {
		goto aH
	}
	L = bu
	N = bv
	bw = 5
aI:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+uint32(_consts[36]))))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dR)+uint32(_consts[36]))))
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
	Fn8929(m, bQ, 2, 8464332, bQ)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	g = -1
	goto b
aM:
	bB = Q + 16
	bC = 9127925
	if bB == bC {
		goto aQ
	}
	R = bB
	S = bC
	bD = 4
aR:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(dS)+uint32(_consts[36]))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+uint32(_consts[36]))))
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
	bL = 9127924
	if bK == bL {
		goto aU
	}
	V = bK
	W = bL
	bM = 5
aV:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+uint32(_consts[36]))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[36]))))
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
	Fn8929(m, cj, 2, 8464332, cj)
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
	Fn8929(m, ck, 2, 8917881, ck)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	g = -1
	goto b
a0:
	b4 = aj + 16
	b5 = 9112536
	if b4 == b5 {
		goto a5
	}
	ak = b4
	al = b5
	b6 = 11
a6:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+uint32(_consts[36]))))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+uint32(_consts[36]))))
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
	ce = 9117429
	if cd == ce {
		goto a9
	}
	ao = cd
	ap = ce
	cf = 8
ba:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+uint32(_consts[36]))))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[36]))))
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
	Fn8929(m, cy, 2, 8917881, cy)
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
	ct = 9118497
	if cs == ct {
		goto bg
	}
	ax = cs
	ay = ct
	cu = 7
bh:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[36]))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+uint32(_consts[36]))))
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
	cA = 9108251
	if cz == cA {
		goto bk
	}
	aB = cz
	aC = cA
	cB = 7
bl:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(eh)+uint32(_consts[36]))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+uint32(_consts[36]))))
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
	cX = 9118497
	if cW == cX {
		goto bt
	}
	aQ = cW
	aR = cX
	cY = 7
bu:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+uint32(_consts[36]))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+uint32(_consts[36]))))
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
	Fn8929(m, c2, 2, 8464332, c2)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	g = -1
	goto b
bp:
	cG = aF + 16
	cH = 9092288
	if cG == cH {
		goto bw
	}
	aG = cG
	aH = cH
	cI = 5
bx:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+uint32(_consts[36]))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(ek)+uint32(_consts[36]))))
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
	cO = 9120935
	if cN == cO {
		goto bA
	}
	aM = cN
	aN = cO
	cP = 6
bB:
	em = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(em)+uint32(_consts[36]))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(en)+uint32(_consts[36]))))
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
	Fn28045(m, i)
	a = m.M
	goto g
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
k:
	Fn9443(m, w)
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
	x = Fn5463(m, c, f+12)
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
	Fn11750(m, c+136, k)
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
	eV = Fn5523(m, l0, l1, c, 0, eU)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto c
G:
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a6 = Fn5554(m, c)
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
	dj = 9123169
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
	Fn9443(m, x)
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
func Fn5615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, a3, b, a4, B, a5, d, a6, a7, a8, a9, ba, k, bb, bc, S int32
	var C, bd, t, l, be, bf, T, U, V, bg, D, bh, bi, bj, W, bk int32
	var bl, bm, X, bn, bo, bp, bq, br, bs, u, e, E, bt, v, bu, bv int32
	var F, bw, Y, bx, by, n, w, Z, G, aa, bz, x, ab, bA, ac, bB int32
	var bC, ad, bD, ae, af, ag, ah, bE, bF, bG, ai, bH, aj, ak, al, c int32
	var bI, o, bJ, am, bK, i, bL, bM, bN, an, ao, H, I, ap, bO, y int32
	var p, bP, bQ, aq, ar, as, bR, J, bS, bT, bU, bV, at, au, bW, bX int32
	var bY, bZ, av, b0, aw, b1, b2, b3, ax, K, L, f, b4, q, ay, b5 int32
	var b6, b7, az, b8, aA, b9, aB, aC, z, ca, cb, aD, N, g, r, cc int32
	var cd, aE, aF, aG, ce, O, cf, cg, ch, aH, aI, ci, aJ, cj, aK, ck int32
	var cl, aL, cm, cn, aM, co, aN, cp, cq, cr, cs, j, aO, ct, cu, cv int32
	var aP, cw, aQ, cx, aR, aS, A, cy, cz, aT, P, h, s, cA, cB, aU int32
	var aV, aW, cC, Q, cD, cE, cF, cG, aX, cH, aY, cI, cJ, aZ, cK, a0 int32
	var cL, cM, cN, a1, cO, a2, cP, cQ, cR, cS int32
	_, _, _, _, _ = bi, bU, bX, cg, cF
	R = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if a4 == 8 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 128
	return
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a6 != 0 {
		goto x
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bp = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 120
	bq = Fn9566(m, bo, B, 9005873, b+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == -1 {
		goto y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	u = *(*int32)(unsafe.Add(a, uint32(bs)))
	e = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if e == 0 {
		goto z
	}
	E = Fn9498(m, e, 4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	v = Fn9498(m, e, 4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	F = Fn9498(m, bv, 4)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Y != 0 {
		goto A
	}
B:
	c = Fn11261(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	o = Fn9464(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1413826381
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if am < bK {
		goto C
	}
D:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	co = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = co - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	if aN != 0 {
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn11804(m, cp)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
g:
	cr = Fn11261(m)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = cr
	if 0 < e {
		goto E
	}
F:
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = cH - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto c
	}
	Fn11804(m, c)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
c:
	Fn9443(m, E)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn9443(m, v)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Fn9443(m, F)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
u:
	B = l0 + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	d = *(*int32)(unsafe.Add(a, uint32(a5-8)))
	if d != 0 {
		goto w
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a8 = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 88
	a9 = Fn9566(m, a7, B, 9227700, b+32)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == -1 {
		goto G
	}
	k = Fn11261(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if 0 < bc {
		goto H
	}
I:
	Fn5595(m, l0, l1, d, 9029757, 4, b+48, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	X = bm - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto b
	}
	Fn11804(m, k)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		goto b
	}
a:
	return
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	S = R
	C = 8
J:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	t = bd + C
	l = *(*int32)(unsafe.Add(a, uint32(t-8)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if be != 10 {
		goto K
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	bg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	if V&65280 == 0 {
		goto h
	}
	D = U
L:
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bh + 1
h:
	bi = Fn11308(m, k, b+104)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	W = S + 1
	bk = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if W < bk {
		S = W
		C = C + 16
		goto J
	}
	goto I
K:
	bf = *(*int32)(unsafe.Add(a, uint32(t-4)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	if T&65280 != 0 {
		D = l
		goto L
	}
	goto h
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
M:
	a2 = 0
	Fn8929(m, a2, 1, 8535738, a2)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto i
A:
	bx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	by = *(*int32)(unsafe.Add(a, uint32(u)+16))
	n = by
	w = R
	Z = Y
N:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if G != 0 {
		goto O
	}
	ak = w
P:
	al = Z - 1
	if al != 0 {
		n = n + (bx<<1&8 ^ 24)
		w = ak
		Z = al
		goto N
	}
	goto B
O:
	if G == 10 {
		goto Q
	}
	x = n
	ab = G
R:
	switch ab&255 - 4 {
	case 0:
		goto S
	default:
		goto M
	case 2:
		goto T
	}
j:
	ag = w << 2
	ah = v + ag
	bE = Fn5631(m, d, ae, af, ah)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ag+E))) = x
	bG = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = F + bG<<2
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bH + aj
	ak = w + aj
	goto P
T:
	ad = *(*int32)(unsafe.Add(a, uint32(x)))
	bD = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ad + 16
	af = bD
	goto j
S:
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	ac = b + 48
	bB = Fn9116(m, ac, 40, 8963206, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ae = ac
	af = bB
	goto j
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	x = aa + 8
	ab = bz
	goto R
U:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if cJ == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = cK - 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if a0 != 0 {
		goto k
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11804(m, cL)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
k:
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = cN - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 == 0 {
		goto V
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
C:
	i = 0
W:
	bL = *(*int32)(unsafe.Add(a, uint32(F+i<<2)))
	if bL == 0 {
		goto d
	}
	bM = Fn11261(m)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bM
	an = 0
	ao = base.B2i32(e <= an)
	if ao == an {
		goto X
	}
Y:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = Fn10036(m, bW+i<<4, b+104, b+48, 1, b+88)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+97)))
	if bZ == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	if aw != 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn11804(m, b1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
m:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if b3 != 7 {
		goto U
	}
	if ao == 0 {
		goto Z
	}
aa:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if ci == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cj - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	if aK != 0 {
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11804(m, ck)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
d:
	aL = i + 1
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL < cm {
		i = aL
		goto W
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if cn == 0 {
		goto g
	}
	goto D
X:
	H = v
	I = E
	ap = e
ab:
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if i == bO {
		goto ac
	}
ad:
	at = 4
	au = ap - 1
	if au != 0 {
		H = H + at
		I = I + at
		ap = au
		goto ab
	}
	goto Y
ac:
	y = *(*int32)(unsafe.Add(a, uint32(I)))
	p = *(*int32)(unsafe.Add(a, uint32(y)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if bP != 10 {
		goto ae
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	as = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	bR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	if as&65280 == 0 {
		goto n
	}
	J = ar
af:
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bS + 1
n:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bU = Fn11308(m, bT, b+48)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bQ
	if aq&65280 != 0 {
		J = p
		goto af
	}
	goto n
Z:
	ax = 0
	K = v
	L = ax
	f = ax
ag:
	b4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if i == b4 {
		goto ah
	}
	aH = f
ai:
	aI = L + 1
	if e != aI {
		K = K + 4
		L = aI
		f = aH
		goto ag
	}
	goto aa
ah:
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ay = 0
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if b5&4 != 0 {
		goto aj
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+(b9|f)<<2)))
	if aB == -1 {
		N = ay
		goto e
	}
	aC = aB
ak:
	z = aC + aA
	ca = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ca != f {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if cb != 0 {
		goto o
	}
	g = z
p:
	if g != 0 {
		goto al
	}
am:
	aH = f + 1
	goto ai
e:
	g = N
	goto p
aj:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(f) < uint32(b6) {
		goto an
	}
ao:
	g = 0
	goto p
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	az = b7 + f<<4
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if b8 != 0 {
		N = az
		goto e
	}
	goto ao
ap:
	N = ay
	goto e
o:
	aD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aD != -1 {
		aC = aD
		goto ak
	}
	goto ap
al:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if cc != 10 {
		goto aq
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	ce = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	if aG&65280 == 0 {
		goto q
	}
	O = aF
ar:
	cf = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = cf + 1
q:
	cg = Fn11310(m, c, L, b+88)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto am
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cd
	if aE&65280 != 0 {
		O = r
		goto ar
	}
	goto q
E:
	j = 0
as:
	aO = 0
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ct&4 != 0 {
		goto at
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+(cx|j)<<2)))
	if aR == -1 {
		P = aO
		goto f
	}
	aS = aR
au:
	A = aS + aQ
	cy = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if cy != j {
		goto r
	}
	cz = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if cz != 0 {
		goto r
	}
	h = A
s:
	if h != 0 {
		goto av
	}
aw:
	aX = j + 1
	if e != aX {
		j = aX
		goto as
	}
	goto F
f:
	h = P
	goto s
at:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(j) < uint32(cu) {
		goto ax
	}
ay:
	h = 0
	goto s
ax:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = cv + j<<4
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if cw != 0 {
		P = aP
		goto f
	}
	goto ay
az:
	P = aO
	goto f
r:
	aT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if aT != -1 {
		aS = aT
		goto au
	}
	goto az
av:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if cA != 10 {
		goto aA
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	cC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aV
	if aW&65280 == 0 {
		goto t
	}
	Q = aV
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = cD + 1
t:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = Fn11308(m, cE, b+88)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto aw
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	cB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	if aU&65280 != 0 {
		Q = s
		goto aB
	}
	goto t
V:
	Fn11804(m, c)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 float64, l9 float64, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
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
	b = Fn9471(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	L = Fn9498(m, K, 4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	N = Fn9498(m, K, 16)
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
	Fn11804(m, dD)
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
	Fn9443(m, x)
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
	Fn9443(m, J)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9443(m, dI)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	Fn9443(m, b)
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
	aS = Fn9467(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	T = 0
	Fn11260(m, aS, T, T, T)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, bN, 9038984, 6)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, bP, 9029883, 3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, bR, 9028387, 6)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, bT, 9115985, 8)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, bV, 9038975, 7)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, bX, 9029762, 4)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, bZ, 9083310, 7)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, b1, 9038233, 5)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, b3, 9075497, 4)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, b5, 9029756, 5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, b7, 9045424, 5)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, b9, 9015023, 6)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cb, 9075457, 4)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cd, 9115994, 6)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cf, 9030721, 6)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, ch, 9120149, 5)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cj, 9101119, 5)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cl, 9060063, 6)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cn, 9062748, 9)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cp, 9042198, 8)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cr, 9062817, 11)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, ct, 9075450, 6)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cv, 9074014, 6)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cx, 9109507, 4)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cz, 9120135, 5)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cB, 9024071, 6)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cD, 9115919, 6)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cF, 9087178, 5)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cH, 9115933, 9)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cJ, 9108499, 16)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cL, 9087200, 8)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn11306(m, cN, 9108478, 6)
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
	X = Fn9498(m, 1, 8)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Y = W * 160
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = Fn9498(m, Y, 8)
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
	Fn27998(m, Z, Y, 8, 4215)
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
	o = Fn9490(m, k&-8+24)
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
	bv = Fn28022(m, l)
	a = m.M
	O = Fn28010(m, l, 58, bv+1)
	a = m.M
	if O != 0 {
		goto E
	}
	aF = 47
	aG = Fn28014(m, l, aF)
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
	bz = *(*int32)(unsafe.Add(a, _consts[45]))
	bA = Fn9574(m, B+aL, bz)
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
	aN = Fn5549(m, l, aJ, aK, dL, dM, bD, 0, l6)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	Fn5441(m, aN, l12, l13)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if l7 != 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aM)))
	bH = Fn5550(m, bG)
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
	bJ = Fn5629(m, l3, l1, l2, 0, ak, al, l6, l7, l8, l9, l10, l11, l12, l13)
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
	i = Fn9116(m, d+192, 255, 8431374, d)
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
	c6 = Fn7730(m, n, ag, t&-64)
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
	c8 = Fn7730(m, c, u, a8)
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
	db = Fn7730(m, c, u, 64)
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
	Fn22827(m, c, 152)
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
	c5 = Fn7730(m, n, a2, 64)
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
	Fn28045(m, x)
	a = m.M
	goto d
}
func Fn7760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bH = 9215617
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if bI != 0 {
		goto N
	}
	bL = bH
O:
	U = bL
	V = 0
f:
	dT = Fn27873(m, V)
	a = m.M
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	dV = Fn27873(m, dU)
	a = m.M
	if dT-dV != 0 {
		goto P
	}
	bM = 6
Q:
	b = l1 + bM
	bN = 8627505
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bO != 0 {
		goto R
	}
	bR = bN
S:
	W = bR
	X = 0
g:
	dY = Fn27873(m, X)
	a = m.M
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	d0 = Fn27873(m, dZ)
	a = m.M
	if dY-d0 == 0 {
		goto T
	}
	b1 = 8397549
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
	ec = Fn27873(m, D)
	a = m.M
	ed = Fn27873(m, aQ)
	a = m.M
	if ec == ed {
		goto v
	}
	aa = C
	ab = D
h:
	ee = Fn27873(m, ab)
	a = m.M
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	eg = Fn27873(m, ef)
	a = m.M
	if ee-eg == 0 {
		goto W
	}
	b9 = 8436732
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
	en = Fn27873(m, F)
	a = m.M
	eo = Fn27873(m, aU)
	a = m.M
	if en == eo {
		goto w
	}
	ae = E
	af = F
i:
	ep = Fn27873(m, af)
	a = m.M
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	er = Fn27873(m, eq)
	a = m.M
	if ep-er == 0 {
		goto Z
	}
	cf = 8437056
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
	eu = Fn27873(m, H)
	a = m.M
	ev = Fn27873(m, aX)
	a = m.M
	if eu == ev {
		goto x
	}
	ag = G
	ah = H
j:
	ew = Fn27873(m, ah)
	a = m.M
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ey = Fn27873(m, ex)
	a = m.M
	if ew-ey == 0 {
		goto ac
	}
	cn = 8675171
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
	eI = Fn27873(m, J)
	a = m.M
	eJ = Fn27873(m, a2)
	a = m.M
	if eI == eJ {
		goto y
	}
	ai = I
	aj = J
k:
	eK = Fn27873(m, aj)
	a = m.M
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	eM = Fn27873(m, eL)
	a = m.M
	if eK-eM == 0 {
		goto af
	}
	ct = 8437896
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
	eU = Fn27873(m, L)
	a = m.M
	eV = Fn27873(m, a6)
	a = m.M
	if eU == eV {
		goto z
	}
	ak = K
	al = L
l:
	eW = Fn27873(m, al)
	a = m.M
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	eY = Fn27873(m, eX)
	a = m.M
	if eW-eY == 0 {
		goto ai
	}
	cz = 8582221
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
	e3 = Fn27873(m, O)
	a = m.M
	e4 = Fn27873(m, ba)
	a = m.M
	if e3 == e4 {
		goto A
	}
	am = N
	an = O
m:
	e5 = Fn27873(m, an)
	a = m.M
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	e7 = Fn27873(m, e6)
	a = m.M
	if e5-e7 == 0 {
		goto al
	}
	cF = 9214110
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cG != 0 {
		goto am
	}
	cJ = cF
an:
	ao = cJ
	ap = 0
n:
	fe = Fn27873(m, ap)
	a = m.M
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	fg = Fn27873(m, ff)
	a = m.M
	if fe-fg == 0 {
		goto ao
	}
	cS = 9214005
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cT != 0 {
		goto ap
	}
	cW = cS
aq:
	ar = cW
	as = 0
o:
	fx = Fn27873(m, as)
	a = m.M
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	fz = Fn27873(m, fy)
	a = m.M
	if fx-fz == 0 {
		goto ar
	}
	du = 0
	Fn9220(m, l0, l5, l3, 2, 1, 61, 8932797, du)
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
	dR = Fn27873(m, k)
	a = m.M
	dS = Fn27873(m, aE)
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
	dW = Fn27873(m, n)
	a = m.M
	dX = Fn27873(m, aI)
	a = m.M
	if dW != dX {
		W = l
		X = n
		goto g
	}
	goto ax
T:
	bS = 9158255
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if bT != 0 {
		goto ay
	}
	bW = bS
az:
	Y = bW
	Z = 0
p:
	d3 = Fn27873(m, Z)
	a = m.M
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	d5 = Fn27873(m, d4)
	a = m.M
	if d3-d5 != 0 {
		bZ = 2097152
		goto B
	}
	bX = 0
	bY = Fn28007(m, b+15, bX, 10)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if 0 <= bY {
		bZ = bY
		goto B
	}
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	c = bX
	goto b
B:
	d8 = Fn28013(m, l2, 97)
	a = m.M
	if d8 != 0 {
		goto aA
	}
	d9 = Fn28027(m, l2, 9227526)
	a = m.M
	b0 = base.B2i32(d9 == 0)
aB:
	ea = Fn9185(m, b0, bZ)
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
	d1 = Fn27873(m, p)
	a = m.M
	d2 = Fn27873(m, aM)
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
	eh = Fn28013(m, l2, 97)
	a = m.M
	if eh != 0 {
		goto aG
	}
	ei = Fn28027(m, l2, 9227526)
	a = m.M
	ac = base.B2i32(ei == 0)
aH:
	ad = Fn9463(m)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = b6
	ek = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ek
	if ac == 4 {
		goto aI
	}
	b7 = 8994876
aJ:
	if ac == 1 {
		goto aK
	}
	b8 = b7
aL:
	aR = Fn9233(m, 23127532, ad, b6, b8)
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
	b7 = 8994884
	goto aJ
aK:
	b8 = 8992232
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
	es = Fn9233(m, 23081500, ce, ce, 8990974)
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
	ez = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if ez&1 != 0 {
		goto C
	}
	ck = 0
	Fn9220(m, l0, l5, l3, 2, 1, 15, 8660061, ck)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	c = ck
	goto b
C:
	aY = Fn9498(m, 1, 8)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	if aZ != 0 {
		goto aO
	}
	eE = *(*int32)(unsafe.Add(a, _consts[48]))
	cm = Fn9184(m, eE)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = cm
	*(*int32)(unsafe.Add(a, uint32(aY))) = cm
aP:
	eG = Fn9233(m, 23081536, aY, 0, 8992232)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	c = eG
	goto b
aO:
	cl = 0
	eC = Fn9253(m, aZ, cl, cl)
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
	gn = Fn12044(m, g, dx)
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
	bC = Fn8978(m, g)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if bC == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = 23128328
	c = bC
	goto b
d:
	dv = 0
	dw = Fn12043(m, z)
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
	eN = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if eN&1 != 0 {
		goto D
	}
	cs = 0
	Fn9220(m, l0, l5, l3, 2, 1, 15, 8660061, cs)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	c = cs
	goto b
D:
	a3 = 0
	eP = *(*int32)(unsafe.Add(a, _consts[49]))
	eQ = Fn28015(m, eP, 8729724)
	a = m.M
	if eQ != 0 {
		z = a3
		goto d
	}
	eR = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if eR != 0 {
		z = a3
		goto d
	}
	eS = 1
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(eS)
	eT = *(*int32)(unsafe.Add(a, _consts[51]))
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
	eZ = *(*int32)(unsafe.Add(a, _consts[49]))
	e0 = Fn28015(m, eZ, 8729724)
	a = m.M
	if e0 != 0 {
		z = a7
		goto d
	}
	e1 = 25564096
	cy = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = cy + 1
	if cy != 0 {
		z = a7
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 1
	e2 = *(*int32)(unsafe.Add(a, _consts[53]))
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
	e8 = *(*int32)(unsafe.Add(a, _consts[49]))
	e9 = Fn28015(m, e8, 8729724)
	a = m.M
	if e9 != 0 {
		z = bb
		goto d
	}
	fa = 25564100
	cE = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = cE + 1
	if cE != 0 {
		z = bb
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 1
	fb = *(*int32)(unsafe.Add(a, _consts[55]))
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
	fc = Fn27873(m, r)
	a = m.M
	fd = Fn27873(m, be)
	a = m.M
	if fc != fd {
		ao = q
		ap = r
		goto n
	}
	goto aV
ao:
	fh = *(*int32)(unsafe.Add(a, _consts[49]))
	fi = Fn28015(m, fh, 8729724)
	a = m.M
	if fi != 0 {
		goto aW
	}
	if l3&128 == 0 {
		goto E
	}
	fk = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if fk&1 != 0 {
		goto E
	}
	Fn9220(m, l0, l5, l3, 2, 1, 15, 8660061, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto c
aW:
	Fn9220(m, l0, l5, l3, 2, 1, 15, 9067141, 0)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto c
E:
	cK = b + 3
	aq = Fn28007(m, cK, d+24, 10)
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
	Fn9222(m, l0, l5, l3, 61, 9141245, 0)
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
	cN = Fn12043(m, aq)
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
	Fn9222(m, l0, l5, l3, 64, 8957893, d+16)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto c
a1:
	bg = *(*int32)(unsafe.Add(a, _consts[56]))
	cO = *(*int32)(unsafe.Add(a, _consts[57]))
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
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(cR<<1)+uint32(_consts[58]))))
	fs = *(*int32)(unsafe.Add(a, uint32(cQ)+20))
	ft = Fn27883(m, fr+24459168, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	Fn9222(m, l0, l5, l3, 23, 8577772, d)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto c
a2:
	cP = 25711880
	*(*int32)(unsafe.Add(a, _consts[57])) = cP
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
	fv = Fn27873(m, t)
	a = m.M
	fw = Fn27873(m, bj)
	a = m.M
	if fv != fw {
		ar = s
		as = t
		goto o
	}
	goto a8
ar:
	cX = 114
	cY = Fn28014(m, l2, cX)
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
	c1 = Fn28014(m, l2, c0)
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
	c4 = Fn28014(m, l2, c3)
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
	c7 = Fn28014(m, l2, c6)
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
	da = Fn28014(m, l2, c9)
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
	fF = Fn28022(m, dc)
	a = m.M
	u = Fn9500(m, dc, fF)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	bn = Fn28030(m, u, 9156772)
	a = m.M
	if bn == 0 {
		goto bl
	}
	i = Fn9269(m, bn+10, l2, l3, l4, l5)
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
	de = 9216739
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
	Fn9443(m, u)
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
	Fn11878(m, bo, 8932545, bo)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	Fn9443(m, u)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	c = bo
	goto b
bm:
	Fn9443(m, u)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto c
bp:
	dt = 0
	Fn9222(m, l0, l5, l3, 20, 8516367, dt)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = Fn9235(m, i, 3)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	c = dt
	goto b
I:
	gg = Fn9235(m, i, 3)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	goto c
bq:
	Fn9443(m, u)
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
	fM = Fn28029(m, bp, de)
	a = m.M
	P = fM + bp
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if fN == 0 {
		goto br
	}
	fO = Fn28017(m, P, de)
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
	dh = 9156840
	di = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if di != 0 {
		goto bu
	}
	dl = dh
bv:
	au = dl
	av = 0
s:
	fT = Fn27873(m, av)
	a = m.M
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	fV = Fn27873(m, fU)
	a = m.M
	if fT-fV == 0 {
		goto bw
	}
	dm = 9156707
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dn != 0 {
		goto bx
	}
	dq = dm
by:
	aw = dq
	ax = 0
t:
	f0 = Fn27873(m, ax)
	a = m.M
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	f2 = Fn27873(m, f1)
	a = m.M
	if f0-f2 == 0 {
		goto bz
	}
	f5 = Fn7761(m, i, f, bm&1, bm&2, l5)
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
	dr = 9216739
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
	fR = Fn27873(m, w)
	a = m.M
	fS = Fn27873(m, bt)
	a = m.M
	if fR != fS {
		au = v
		av = w
		goto s
	}
	goto bD
bw:
	fW = Fn7761(m, i, f+5, 1, 0, l5)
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
	fY = Fn27873(m, y)
	a = m.M
	fZ = Fn27873(m, bx)
	a = m.M
	if fY != fZ {
		aw = x
		ax = y
		goto t
	}
	goto bG
bz:
	f3 = Fn7761(m, i, f+6, 0, 1, l5)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	bz = f3
	goto J
bA:
	f7 = Fn28029(m, bA, dr)
	a = m.M
	R = f7 + bA
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if f8 == 0 {
		goto bH
	}
	f9 = Fn28017(m, R, dr)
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
	dP = Fn9189(m, g, l2, dO, dO)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	if dP != 0 {
		c = dP
		goto b
	}
	gI = Fn12030(m, g)
	a = m.M
	goto c
bJ:
	T = Fn9475(m)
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
	gv = Fn27949(m, e)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if gv == 0 {
		az = dz
		goto K
	}
	Fn27950(m, e)
	a = m.M
	az = dz
K:
	if az < 0 {
		goto bL
	}
	dA = az
bM:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = dA
	A = Fn9233(m, 25493472, T, 0, l2)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = 8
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
	gF = Fn27976(m, e)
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
	dF = Fn12044(m, dE, h+24)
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
	gz = Fn27949(m, B)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(B)+56))
	if gz == 0 {
		aA = dC
		goto M
	}
	Fn27950(m, B)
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
	*(*int32)(unsafe.Add(a, _consts[56])) = 8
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
func Fn8303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 25639280
	au = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[60])) = au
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
	F = *(*int32)(unsafe.Add(a, _consts[60]))
	aE = *(*int32)(unsafe.Add(a, _consts[61]))
	if F == aE {
		goto p
	}
	g = F
q:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	aH = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = aH + 16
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
	J = *(*int32)(unsafe.Add(a, _consts[60]))
	aN = *(*int32)(unsafe.Add(a, _consts[61]))
	if J == aN {
		goto t
	}
	i = J
u:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	aQ = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = aQ + 16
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
	O = *(*int32)(unsafe.Add(a, _consts[60]))
	aW = *(*int32)(unsafe.Add(a, _consts[61]))
	if O == aW {
		goto x
	}
	k = O
y:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	aZ = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = aZ + 16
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
	S = *(*int32)(unsafe.Add(a, _consts[60]))
	a5 = *(*int32)(unsafe.Add(a, _consts[61]))
	if S == a5 {
		goto B
	}
	n = S
C:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	a8 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = a8 + 16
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
	W = *(*int32)(unsafe.Add(a, _consts[60]))
	be = *(*int32)(unsafe.Add(a, _consts[61]))
	if W == be {
		goto F
	}
	p = W
G:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	bh = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = bh + 16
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
	aa = *(*int32)(unsafe.Add(a, _consts[60]))
	bn = *(*int32)(unsafe.Add(a, _consts[61]))
	if aa == bn {
		goto J
	}
	r = aa
K:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	bq = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = bq + 16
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
	ae = *(*int32)(unsafe.Add(a, _consts[60]))
	bw = *(*int32)(unsafe.Add(a, _consts[61]))
	if ae == bw {
		goto N
	}
	t = ae
O:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	bz = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = bz + 16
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
	ai = *(*int32)(unsafe.Add(a, _consts[60]))
	bF = *(*int32)(unsafe.Add(a, _consts[61]))
	if ai == bF {
		goto R
	}
	v = ai
S:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	bI = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = bI + 16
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
	am = *(*int32)(unsafe.Add(a, _consts[60]))
	bO = *(*int32)(unsafe.Add(a, _consts[61]))
	if am == bO {
		goto V
	}
	x = am
W:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(x))) = al
	bR = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = bR + 16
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
	aq = *(*int32)(unsafe.Add(a, _consts[60]))
	bX = *(*int32)(unsafe.Add(a, _consts[61]))
	if aq == bX {
		goto Z
	}
	z = aq
aa:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	b0 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = b0 + 16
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
	at = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = at
	ch = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (ch - at) >> 4
	ci = Fn11544(m, l0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	return ci
l:
	B = *(*int32)(unsafe.Add(a, _consts[60]))
	av = *(*int32)(unsafe.Add(a, _consts[61]))
	if B == av {
		goto af
	}
	e = B
ag:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	ay = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = ay + 16
	goto m
af:
	Fn11225(m, b)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		ax = *(*int32)(unsafe.Add(a, _consts[60]))
		e = ax
		goto ag
	}
a:
	return 0
n:
	D = *(*int32)(unsafe.Add(a, _consts[60]))
	aA = *(*int32)(unsafe.Add(a, _consts[61]))
	if D == aA {
		goto ah
	}
	f = D
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	aD = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = aD + 16
	goto o
ah:
	Fn11225(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[60]))
	f = aC
	goto ai
p:
	Fn11225(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[60]))
	g = aG
	goto q
r:
	H = *(*int32)(unsafe.Add(a, _consts[60]))
	aJ = *(*int32)(unsafe.Add(a, _consts[61]))
	if H == aJ {
		goto aj
	}
	h = H
ak:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	aM = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = aM + 16
	goto s
aj:
	Fn11225(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[60]))
	h = aL
	goto ak
t:
	Fn11225(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[60]))
	i = aP
	goto u
v:
	L = *(*int32)(unsafe.Add(a, _consts[60]))
	aS = *(*int32)(unsafe.Add(a, _consts[61]))
	if L == aS {
		goto al
	}
	j = L
am:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	aV = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = aV + 16
	goto w
al:
	Fn11225(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[60]))
	j = aU
	goto am
x:
	Fn11225(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[60]))
	k = aY
	goto y
z:
	Q = *(*int32)(unsafe.Add(a, _consts[60]))
	a1 = *(*int32)(unsafe.Add(a, _consts[61]))
	if Q == a1 {
		goto an
	}
	l = Q
ao:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	a4 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = a4 + 16
	goto A
an:
	Fn11225(m, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[60]))
	l = a3
	goto ao
B:
	Fn11225(m, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[60]))
	n = a7
	goto C
D:
	U = *(*int32)(unsafe.Add(a, _consts[60]))
	ba = *(*int32)(unsafe.Add(a, _consts[61]))
	if U == ba {
		goto ap
	}
	o = U
aq:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	bd = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = bd + 16
	goto E
ap:
	Fn11225(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, _consts[60]))
	o = bc
	goto aq
F:
	Fn11225(m, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[60]))
	p = bg
	goto G
H:
	Y = *(*int32)(unsafe.Add(a, _consts[60]))
	bj = *(*int32)(unsafe.Add(a, _consts[61]))
	if Y == bj {
		goto ar
	}
	q = Y
as:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	bm = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = bm + 16
	goto I
ar:
	Fn11225(m, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, _consts[60]))
	q = bl
	goto as
J:
	Fn11225(m, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, _consts[60]))
	r = bp
	goto K
L:
	ac = *(*int32)(unsafe.Add(a, _consts[60]))
	bs = *(*int32)(unsafe.Add(a, _consts[61]))
	if ac == bs {
		goto at
	}
	s = ac
au:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	bv = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = bv + 16
	goto M
at:
	Fn11225(m, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, _consts[60]))
	s = bu
	goto au
N:
	Fn11225(m, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[60]))
	t = by
	goto O
P:
	ag = *(*int32)(unsafe.Add(a, _consts[60]))
	bB = *(*int32)(unsafe.Add(a, _consts[61]))
	if ag == bB {
		goto av
	}
	u = ag
aw:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	bE = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = bE + 16
	goto Q
av:
	Fn11225(m, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, _consts[60]))
	u = bD
	goto aw
R:
	Fn11225(m, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, _consts[60]))
	v = bH
	goto S
T:
	ak = *(*int32)(unsafe.Add(a, _consts[60]))
	bK = *(*int32)(unsafe.Add(a, _consts[61]))
	if ak == bK {
		goto ax
	}
	w = ak
ay:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	bN = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = bN + 16
	goto U
ax:
	Fn11225(m, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[60]))
	w = bM
	goto ay
V:
	Fn11225(m, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[60]))
	x = bQ
	goto W
X:
	ao = *(*int32)(unsafe.Add(a, _consts[60]))
	bT = *(*int32)(unsafe.Add(a, _consts[61]))
	if ao == bT {
		goto az
	}
	y = ao
aA:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(y))) = an
	bW = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = bW + 16
	goto Y
az:
	Fn11225(m, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, _consts[60]))
	y = bV
	goto aA
Z:
	Fn11225(m, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[60]))
	z = bZ
	goto aa
ab:
	ar = *(*int32)(unsafe.Add(a, _consts[60]))
	b2 = *(*int32)(unsafe.Add(a, _consts[61]))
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
	b8 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = b8 + 16
	goto ac
aB:
	Fn11225(m, b)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[60]))
	c = b4
	goto aC
ad:
	as = *(*int32)(unsafe.Add(a, _consts[60]))
	ca = *(*int32)(unsafe.Add(a, _consts[61]))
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
	cg = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = cg + 16
	goto ae
aD:
	Fn11225(m, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, _consts[60]))
	d = cc
	goto aE
}
func Fn8315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, c1, c, c2, c3, bo, c4, c5, bp, bq, c6, c7, br, c8, aw, bs int32
	var c9, U, da, db, ax, dc, dd, ay, de, df, az, dg, dh, bt, di, bu int32
	var dj, dk, dl, bv, dm, dn, b, do, dp, bw, aA, bx, dq, by, bz, bA int32
	var w, dr, aB, ds, dt, du, bB, bC, dv, r, bD, dw, dx, aC, aD, dy int32
	var bE, aE, bF, V, W, dz, bG, dA, dB, bH, aF, bI, aG, x, dC, X int32
	var f, Y, dD, dE, H, dF, dG, y, dH, aH, bJ, bK, bL, bM, dI, dJ int32
	var I, dK, bN, J, bO, z, A, d, bP, bQ, bR, aI, Z, bS, aJ, bT int32
	var aK, aa, bU, aL, bV, bW, aM, ab, bX, aN, bY, bZ, g, h, l, B int32
	var dL, aO, ac, ad, aP, b0, aQ, b1, b2, aR, ae, af, aS, b3, b4, b5 int32
	var aT, ag, aU, b6, aV, b7, b8, aW, n, s, dM, dN, b9, dO, dP, dQ int32
	var dR, ca, ah, dS, K, dT, dU, dV, dW, dX, cb, aX, aY, dY, aZ, a0 int32
	var dZ, o, cc, cd, ce, d0, d1, cf, d2, a1, d3, a2, d4, d5, d6, C int32
	var d7, cg, d8, d9, ea, eb, ai, ec, t, ch, ed, ee, a3, a4, ef, ci int32
	var a5, cj, aj, ak, eg, ck, eh, ei, cl, a6, cm, a7, L, al, i, am int32
	var ej, ek, N, el, em, D, en, a8, cn, co, cp, cq, eo, ep, O, eq int32
	var cr, P, cs, E, F, e, ct, cu, cv, a9, an, cw, ba, cx, bb, ao int32
	var cy, bc, cz, cA, bd, ap, cB, be, cC, cD, j, k, p, G, er, bf int32
	var aq, ar, bg, cE, bh, cF, cG, bi, as, at, bj, cH, cI, cJ, bk, au int32
	var bl, cK, bm, cL, cM, bn, q, u, es, et, cN, cO, eu, ev, ew, ex int32
	var ey, v, av, ez, eA, cP, eB, Q, R, eC, cQ, eD, S, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, eM, cR, eN, eO, eP, cS, eQ, cT, cU, cV, cW int32
	var cX, cY, cZ, c0 int32
	_, _, _ = dw, ed, eL
	T = 0
	c1 = m.G0
	c = c1 - 32
	m.G0 = c
	if l0 == T {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[5]))
	if c2 != 0 {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[30]))
	if c3 != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if bo != 0 {
		goto K
	}
	bv = 0
L:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+224)))
	if dm == 0 {
		goto b
	}
	if bv != 0 {
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn8311(m, l1, l2, dn)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+269)))
	if dp != 1 {
		w = T
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bw == 0 {
		w = T
		goto i
	}
	aA = b + 16
	bx = bw
M:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	by = dq - 9
	if 23 < uint32(by) {
		goto N
	}
	if int32(1)<<(uint(by)%32)&8388611 == 0 {
		goto O
	}
	bz = 1
	bA = bx - bz
	if bA != 0 {
		aA = aA + bz
		bx = bA
		goto M
	}
	w = T
i:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if dr == 1 {
		goto P
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if dS == 7 {
		goto Q
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if d0&64 != 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)))
	cf = d1 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	if cf == 0 {
		goto d
	}
b:
	m.G0 = c + 32
	return
K:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 280
	if l1 == 0 {
		goto R
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 != 0 {
		goto S
	}
	c5 = Fn28022(m, l1)
	a = m.M
	bp = c5
T:
	bq = Fn8311(m, l1, bp, c4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bq
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+4)))
	if c7&64 != 0 {
		goto U
	}
	br = 262
V:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aw = c8
	bs = br
W:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bs
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+6)))
	if c9&4 == 0 {
		ay = aw
		goto m
	}
	U = Fn9474(m)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, U, db, int32(156))
	ax = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+4)))
	if dc&64 != 0 {
		ay = U
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = dd + 1
	ay = U
m:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	az = 0
	Fn10039(m, ay, de, df, az, 2, c, az, az)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if dh == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	di = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = di - 1
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu
	if bu != 0 {
		goto n
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9443(m, dj)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
n:
	dl = *(*int32)(unsafe.Add(a, _consts[5]))
	bv = base.B2i32(dl != 0)
	goto L
R:
	aw = bo
	bs = 2
	goto W
S:
	bp = l2
	goto T
a:
	return
U:
	br = 6
	goto V
N:
	w = 1
	goto i
O:
	w = 1
	goto i
d:
	Fn9443(m, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto b
P:
	aB = Fn8314(m, l0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if aB == 0 {
		goto X
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aB)))
	dv = *(*int32)(unsafe.Add(a, _consts[11]))
	r = *(*int32)(unsafe.Add(a, uint32(dv)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bD == 0 {
		goto Y
	}
	aC = bD
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aD+(dy|aC)<<2)))
	if bE == -1 {
		goto aa
	}
	aE = bE + aD
	bF = *(*int32)(unsafe.Add(a, uint32(aE)+20))
	if bF == r {
		aG = aE
		goto o
	}
	V = aE
	W = bF
ab:
	dz = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if dz != aC {
		goto j
	}
	if W == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bG != dA {
		goto j
	}
	dB = Fn28009(m, W+16, r+16, bG)
	a = m.M
	if dB == 0 {
		aG = V
		goto o
	}
j:
	bH = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bH == -1 {
		goto ac
	}
	aF = bH + aD
	bI = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if bI != r {
		V = aF
		W = bI
		goto ab
	}
	aG = aF
o:
	x = aG
p:
	if x == 0 {
		goto q
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if dC != 6 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dD&64 != 0 {
		goto r
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if dE != 1 {
		goto r
	}
	H = Fn9495(m, f, 1, Y, X&-8+24)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = Y + X
	dG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = dG & -513
	I = H
s:
	*(*int32)(unsafe.Add(a, uint32(x))) = I
	dK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = I + dK - bN
	bO = 16
	z = J + bO
	A = b + bO
	d = bN + 1
	if (z^A)&3 != 0 {
		goto ad
	}
	bP = 0
	bQ = base.B2i32(d != bP)
	if A&3 == bP {
		goto ae
	}
	if d == 0 {
		goto af
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(bR)
	if bR == 0 {
		goto ag
	}
	cT = 17
	aI = J + cT
	Z = d - 1
	bS = 0
	aJ = b + cT
	if aJ&3 == bS {
		goto t
	}
	if Z == 0 {
		goto t
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(bT)
	if bT == 0 {
		n = Z
		s = aI
		goto e
	}
	cU = 18
	aK = J + cU
	aa = d - 2
	bU = 0
	aL = b + cU
	if aL&3 == bU {
		goto u
	}
	if aa == 0 {
		goto u
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(bV)
	if bV == 0 {
		n = aa
		s = aK
		goto e
	}
	bW = 3
	cV = 19
	aM = J + cV
	ab = d - bW
	bX = 0
	aN = b + cV
	if aN&bW == bX {
		goto v
	}
	if ab == 0 {
		goto v
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(bY)
	if bY == 0 {
		n = ab
		s = aM
		goto e
	}
	cW = 20
	bZ = d - 4
	g = bZ
	h = J + cW
	l = b + cW
	B = base.B2i32(bZ != 0)
g:
	if B == 0 {
		aW = h
		goto w
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if dL == 0 {
		goto ah
	}
	if uint32(g) < 4 {
		ae = g
		af = h
		aS = l
		goto x
	}
	aO = g
	ac = h
	ad = l
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(ad)))
	b0 = -2139062144
	if (16843008-aP|aP)&b0 != b0 {
		b3 = aO
		b4 = ac
		b5 = ad
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP
	aQ = 4
	b1 = ac + aQ
	b2 = ad + aQ
	aR = aO - aQ
	if 3 < uint32(aR) {
		aO = aR
		ac = b1
		ad = b2
		goto ai
	}
	ae = aR
	af = b1
	aS = b2
x:
	if ae == 0 {
		aW = af
		goto w
	}
	b3 = ae
	b4 = af
	b5 = aS
aj:
	aT = b3
	ag = b4
	aU = b5
ak:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(b6)
	if b6 == 0 {
		goto al
	}
	aV = 1
	b7 = ag + aV
	b8 = aT - aV
	if b8 != 0 {
		aT = b8
		ag = b7
		aU = aU + aV
		goto ak
	}
	aW = b7
w:
	n = 0
	s = aW
e:
	if n != 0 {
		goto am
	}
an:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dM&64 != 0 {
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)))
	b9 = dN - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	if b9 == 0 {
		goto d
	}
	goto b
X:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dt&64 != 0 {
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)))
	bB = du - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = bB
	if bB == 0 {
		goto d
	}
	goto b
q:
	if w == 0 {
		goto ao
	}
ap:
	Fn9581(m, aB, 8784536, 5, b)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto b
Y:
	dw = Fn11774(m, r)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aC = dx
	goto Z
aa:
	x = 0
	goto p
ac:
	x = 0
	goto p
r:
	y = Fn9493(m, 1, Y, X&-8+24)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	aH = Y + X
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aH
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(aH) < uint32(bJ) {
		goto aq
	}
	bK = bJ
ar:
	bL = bK + 1
	if bL != 0 {
		goto as
	}
at:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if dI&64 != 0 {
		I = y
		goto s
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ - 1
	I = y
	goto s
aq:
	bK = aH
	goto ar
as:
	bM = 16
	base.MemoryCopy(m, y+bM, f+bM, bL)
	goto at
ad:
	ae = d
	af = z
	aS = A
	goto x
ae:
	g = d
	h = z
	l = A
	B = bQ
	goto g
af:
	g = d
	h = z
	l = A
	B = bQ
	goto g
ag:
	n = d
	s = z
	goto e
t:
	g = Z
	h = aI
	l = aJ
	B = base.B2i32(Z != bS)
	goto g
u:
	g = aa
	h = aK
	l = aL
	B = base.B2i32(aa != bU)
	goto g
v:
	g = ab
	h = aM
	l = aN
	B = base.B2i32(ab != bX)
	goto g
ah:
	n = g
	s = h
	goto e
al:
	n = aT
	s = ag
	goto e
am:
	base.MemoryFill(m, s, int32(0), n)
	goto an
au:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if dQ&64 != 0 {
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)))
	ca = dR - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ca
	if ca == 0 {
		goto d
	}
	goto b
ao:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+269)))
	if dO != 0 {
		goto au
	}
	goto ap
c:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if uint32(cO-1) <= 254 {
		goto av
	}
	if cO != 256 {
		goto y
	}
	cR = 0
	Fn8929(m, cR, 2, 8909768, cR)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto b
aw:
	d2 = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = Fn11258(m, d2, 8815075, 4)
	a = m.M
	if a1 == 0 {
		goto c
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+8)))
	if d3 != 6 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	d4 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if d4 != 5 {
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+20))))
	if d5^1952539747|(d6^97) != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	d7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(d7) < 2 {
		goto ax
	}
	cg = Fn11286(m, C)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 775
	*(*int32)(unsafe.Add(a, uint32(o))) = cg
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if d9&64 != 0 {
		ai = cg
		goto z
	}
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ea - 1
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = eb
z:
	ec = *(*int32)(unsafe.Add(a, _consts[11]))
	t = *(*int32)(unsafe.Add(a, uint32(ec)+92))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ch == 0 {
		goto ay
	}
	a3 = ch
az:
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a4+(ef|a3)<<2)))
	if ci == -1 {
		goto aA
	}
	a5 = ci + a4
	cj = *(*int32)(unsafe.Add(a, uint32(a5)+20))
	if cj == t {
		a7 = a5
		goto A
	}
	aj = a5
	ak = cj
aB:
	eg = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if eg != a3 {
		goto k
	}
	if ak == 0 {
		goto k
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ck != eh {
		goto k
	}
	ei = Fn28009(m, ak+16, t+16, ck)
	a = m.M
	if ei == 0 {
		a7 = aj
		goto A
	}
k:
	cl = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if cl == -1 {
		goto aC
	}
	a6 = cl + a4
	cm = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	if cm != t {
		aj = a6
		ak = cm
		goto aB
	}
	a7 = a6
A:
	L = a7
B:
	if L == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ej&64 != 0 {
		goto C
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	if ek != 1 {
		goto C
	}
	N = Fn9495(m, i, 1, am, al&-8+24)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = al + am
	em = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = em & -513
	O = N
D:
	*(*int32)(unsafe.Add(a, uint32(L))) = O
	eq = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = O + eq - cr
	cs = 16
	E = P + cs
	F = b + cs
	e = cr + 1
	if (E^F)&3 != 0 {
		goto aD
	}
	ct = 0
	cu = base.B2i32(e != ct)
	if F&3 == ct {
		goto aE
	}
	if e == 0 {
		goto aF
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(cv)
	if cv == 0 {
		goto aG
	}
	cX = 17
	a9 = P + cX
	an = e - 1
	cw = 0
	ba = b + cX
	if ba&3 == cw {
		goto E
	}
	if an == 0 {
		goto E
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(cx)
	if cx == 0 {
		q = an
		u = a9
		goto f
	}
	cY = 18
	bb = P + cY
	ao = e - 2
	cy = 0
	bc = b + cY
	if bc&3 == cy {
		goto F
	}
	if ao == 0 {
		goto F
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cz)
	if cz == 0 {
		q = ao
		u = bb
		goto f
	}
	cA = 3
	cZ = 19
	bd = P + cZ
	ap = e - cA
	cB = 0
	be = b + cZ
	if be&cA == cB {
		goto G
	}
	if ap == 0 {
		goto G
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cC)
	if cC == 0 {
		q = ap
		u = bd
		goto f
	}
	c0 = 20
	cD = e - 4
	j = cD
	k = P + c0
	p = b + c0
	G = base.B2i32(cD != 0)
h:
	if G == 0 {
		bn = k
		goto H
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if er == 0 {
		goto aH
	}
	if uint32(j) < 4 {
		as = j
		at = k
		bj = p
		goto I
	}
	bf = j
	aq = k
	ar = p
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	cE = -2139062144
	if (16843008-bg|bg)&cE != cE {
		cH = bf
		cI = aq
		cJ = ar
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bg
	bh = 4
	cF = aq + bh
	cG = ar + bh
	bi = bf - bh
	if 3 < uint32(bi) {
		bf = bi
		aq = cF
		ar = cG
		goto aI
	}
	as = bi
	at = cF
	bj = cG
I:
	if as == 0 {
		bn = at
		goto H
	}
	cH = as
	cI = at
	cJ = bj
aJ:
	bk = cH
	au = cI
	bl = cJ
aK:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(cK)
	if cK == 0 {
		goto aL
	}
	bm = 1
	cL = au + bm
	cM = bk - bm
	if cM != 0 {
		bk = cM
		au = cL
		bl = bl + bm
		goto aK
	}
	bn = cL
H:
	q = 0
	u = bn
f:
	if q != 0 {
		goto aM
	}
aN:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if es&64 != 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)))
	cN = et - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cN
	if cN == 0 {
		goto d
	}
	goto b
Q:
	K = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(dT) < 2 {
		goto J
	}
	dU = Fn11286(m, K)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = dU
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	if dW&64 != 0 {
		goto J
	}
	dX = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = dX - 1
J:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	aX = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if aY == 0 {
		goto c
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aZ = dY << 1 & 8
	a0 = 24
	dZ = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	o = dZ + ((a0-aZ)*aY + aZ) - a0
	cc = aY
aO:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if cd == 7 {
		goto aw
	}
	if cd != 0 {
		goto c
	}
	ce = cc - 1
	if ce != 0 {
		o = o + (aZ - a0)
		cc = ce
		goto aO
	}
	goto c
ax:
	ai = C
	goto z
ay:
	ed = Fn11774(m, t)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a3 = ee
	goto az
aA:
	L = 0
	goto B
aC:
	L = 0
	goto B
C:
	D = Fn9493(m, 1, am, al&-8+24)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	a8 = al + am
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a8
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(a8) < uint32(cn) {
		goto aP
	}
	co = cn
aQ:
	cp = co + 1
	if cp != 0 {
		goto aR
	}
aS:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if eo&64 != 0 {
		O = D
		goto D
	}
	ep = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ep - 1
	O = D
	goto D
aP:
	co = a8
	goto aQ
aR:
	cq = 16
	base.MemoryCopy(m, D+cq, i+cq, cp)
	goto aS
aD:
	as = e
	at = E
	bj = F
	goto I
aE:
	j = e
	k = E
	p = F
	G = cu
	goto h
aF:
	j = e
	k = E
	p = F
	G = cu
	goto h
aG:
	q = e
	u = E
	goto f
E:
	j = an
	k = a9
	p = ba
	G = base.B2i32(an != cw)
	goto h
F:
	j = ao
	k = bb
	p = bc
	G = base.B2i32(ao != cy)
	goto h
G:
	j = ap
	k = bd
	p = be
	G = base.B2i32(ap != cB)
	goto h
aH:
	q = j
	u = k
	goto f
aL:
	q = bk
	u = au
	goto f
aM:
	base.MemoryFill(m, u, int32(0), q)
	goto aN
y:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if eO&64 != 0 {
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)))
	cS = eP - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = cS
	if cS != 0 {
		goto b
	}
	goto d
av:
	if w == 0 {
		goto aT
	}
aU:
	ev = Fn11261(m)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = ev
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	v = *(*int32)(unsafe.Add(a, uint32(ex+ey<<2-4)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	if av == 0 {
		goto aV
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(cP) <= uint32(av) {
		goto aW
	}
	Q = cP - av
	R = Fn9490(m, Q&-8+24)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 94489280513
	cQ = R + 16
	if Q != 0 {
		goto aX
	}
aY:
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+cQ))) = uint8(eD)
	S = R
l:
	Fn8312(m, l0, S)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	Fn9581(m, c, 8767714, 3, S)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	Fn9581(m, c, 8784536, 5, b)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn9582(m, c, 8815075, 4, 8996174)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	Fn9577(m, c, 8714586, 5, eI)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	eL = Fn11308(m, eK, c)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto b
aT:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+269)))
	if eu != 0 {
		goto y
	}
	goto aU
aV:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ez&64 == 0 {
		eA = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = eA + 1
		S = v
		goto l
	}
	S = v
	goto l
aW:
	eB = *(*int32)(unsafe.Add(a, _consts[37]))
	S = eB
	goto l
aX:
	base.MemoryCopy(m, cQ, v+av+16, Q)
	goto aY
}
func Fn9879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, aX, i, W, X, Y, w, Z, aY, aZ, a0, g, x, aa, a1, ab int32
	var a2, a3, a4, j, ac, ad, a5, ae, a6, af, h, k, ag, a7, a8, ah int32
	var f, a9, ai, aj, ak, y, z, al, ba, am, bb, an, A, ao, B, bc int32
	var ap, aq, ar, bd, be, C, D, bf, as, E, at, l, n, bg, au, bh int32
	var bi, av, F, aw, G, o, bj, bk, ax, bl, ay, az, bm, bn, H, I int32
	var bo, aA, J, aB, p, q, bp, aC, bq, br, aD, K, aE, L, r, aF int32
	var bs, d, N, s, bt, O, aG, P, Q, bu, bv, aH, bw, R, aI, t int32
	var bx, aJ, S, aK, aL, by, e, T, u, bz, bA, aM, aN, aO, bB, aP int32
	var bC, U, aQ, aR, bD, aS, v, bE, bF, aT, V, aU, aV, bG, aW, bH int32
	var b int32
	_, _ = bd, bm
	c = 0
	aX = m.G0
	i = aX - 16
	m.G0 = i
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, _consts[11]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+260))
	w = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if W == w {
		goto r
	}
	g = W
	x = X
s:
	aa = *(*int32)(unsafe.Add(a, uint32(x)+264))
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if a1 == g {
		goto t
	}
	j = g
	ac = x
u:
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if a5 != j {
		goto v
	}
	ae = 16
	a6 = Fn11678(m, l1+ae, j, ad+ae, j)
	a = m.M
	if a6 != 0 {
		goto w
	}
	af = 3
x:
	h = af
b:
	k = *(*int32)(unsafe.Add(a, _consts[62]))
	if k != 0 {
		goto y
	}
	if h != 0 {
		b = c
		goto a
	}
h:
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	if bj&64 != 0 {
		b = c
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, _consts[64]))
	ax = Fn11259(m, bk, l1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto c
	}
	if ax == 0 {
		b = c
		goto a
	}
	ay = ax + 132
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if az == 0 {
		goto z
	}
	H = az
A:
	I = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(I+(bo|H)<<2)))
	if aA == -1 {
		goto B
	}
	J = aA + I
	aB = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aB == l2 {
		L = J
		goto i
	}
	p = J
	q = aB
C:
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bp != H {
		goto d
	}
	if q == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if aC != bq {
		goto d
	}
	br = Fn28009(m, q+16, l2+16, aC)
	a = m.M
	if br == 0 {
		L = p
		goto i
	}
d:
	aD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aD == -1 {
		goto D
	}
	K = aD + I
	aE = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aE != l2 {
		p = K
		q = aE
		goto C
	}
	L = K
i:
	r = L
j:
	if r == 0 {
		b = c
		goto a
	}
	aF = r
E:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if bs&1 != 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N&2048 != 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if bt&2 != 0 {
		b = c
		goto a
	}
	if N&1 != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[62]))
	aG = N & 4
	if aG != 0 {
		goto k
	}
	if s == O {
		goto k
	}
	P = s
F:
	Q = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if Q == 0 {
		b = c
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(P)+18)))
	if bu&2 != 0 {
		goto G
	}
	bv = *(*int32)(unsafe.Add(a, _consts[64]))
	aH = Fn11259(m, bv, Q)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	if aH == 0 {
		b = c
		goto a
	}
	R = aH
H:
	if R != O {
		P = R
		goto F
	}
e:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if uint32(aI) <= 6 {
		goto I
	}
	if aI != 7 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 50
	T = i + 12
	u = 0
	bz = m.G0
	m.G0 = bz - 32
	bA = m.G0
	if bA < u {
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(aM) < uint32(aN) {
		v = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM - aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aO != 0 {
		goto K
	}
L:
	v = 1
f:
	bE = m.G0
	m.G0 = bE + 32
	if v == 0 {
		b = c
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	V = 1
	if aT&65280 == 0 {
		b = V
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aU&15 != 8 {
		goto M
	}
	aV = 0
N:
	if aV != 0 {
		aW = V
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
	b = V
a:
	m.G0 = i + 16
	return b
r:
	Z = 16
	aY = Fn11678(m, l1+Z, w, Y+Z, w)
	a = m.M
	if aY != 0 {
		aZ = *(*int32)(unsafe.Add(a, _consts[11]))
		a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = a0
		x = aZ
		goto s
	}
	h = 1
	goto b
t:
	ab = 16
	a2 = Fn11678(m, l1+ab, g, aa+ab, g)
	a = m.M
	if a2 != 0 {
		a3 = *(*int32)(unsafe.Add(a, _consts[11]))
		a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		j = a4
		ac = a3
		goto u
	}
	h = 2
	goto b
v:
	h = 0
	goto b
w:
	af = 0
	goto x
y:
	switch h {
	case 0:
		goto O
	case 1:
		goto P
	default:
		b = c
		goto a
	}
m:
	aq = ap + 132
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ar == 0 {
		goto Q
	}
	C = ar
R:
	D = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	as = *(*int32)(unsafe.Add(a, uint32(D+(bf|C)<<2)))
	if as == -1 {
		goto S
	}
	E = as + D
	at = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if at == l2 {
		G = E
		goto n
	}
	l = E
	n = at
T:
	bg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bg != C {
		goto g
	}
	if n == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if au != bh {
		goto g
	}
	bi = Fn28009(m, n+16, l2+16, au)
	a = m.M
	if bi == 0 {
		G = l
		goto n
	}
g:
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if av == -1 {
		goto U
	}
	F = av + D
	aw = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if aw != l2 {
		l = F
		n = aw
		goto T
	}
	G = F
n:
	o = G
o:
	if o != 0 {
		aF = o
		goto E
	}
	b = c
	goto a
O:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != a9 {
		goto h
	}
	ai = 16
	aj = l1 + ai
	ak = ah + ai
	if aj == ak {
		goto V
	}
	if f == 0 {
		goto p
	}
	y = aj
	z = ak
	al = f
W:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+uint32(_consts[36]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[36]))))
	if am == an {
		goto X
	}
	B = am - an
q:
	if B != 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, _consts[62]))
	ap = bc
	goto m
P:
	ag = *(*int32)(unsafe.Add(a, _consts[66]))
	if ag == 0 {
		b = c
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+6)))
	if a7&64 != 0 {
		b = c
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if a8&2 == 0 {
		ap = k
		goto m
	}
	b = c
	goto a
V:
	B = 0
	goto q
p:
	B = base.B2i32(uint32(f) < uint32(f)) - base.B2i32(uint32(f) < uint32(f))
	goto q
X:
	A = 1
	ao = al - A
	if ao != 0 {
		y = y + A
		z = z + A
		al = ao
		goto W
	}
	goto p
Q:
	bd = Fn11774(m, l2)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = be
	goto R
S:
	o = 0
	goto o
U:
	o = 0
	goto o
c:
	return 0
z:
	bm = Fn11774(m, l2)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = bn
	goto A
B:
	r = 0
	goto j
D:
	r = 0
	goto j
k:
	if s == O {
		goto e
	}
	if aG != 0 {
		b = c
		goto a
	}
	goto e
G:
	R = Q
	goto H
l:
	Fn11809(m, l0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto c
	}
	b = aW
	goto a
I:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	S = 1
	if aJ&65280 == 0 {
		b = S
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aK&15 != 8 {
		goto Y
	}
	aL = 0
Z:
	if aL != 0 {
		aW = S
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = by + 1
	b = S
	goto a
Y:
	aL = aK & 128
	goto Z
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = 8
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = bC + aP
	aQ = aO
aa:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if 7 <= uint32(aR) {
		goto ab
	}
ac:
	aS = aQ - 1
	if aS != 0 {
		U = U + (bB<<1&aP ^ 24)
		aQ = aS
		goto aa
	}
	goto L
ab:
	if aR != 7 {
		v = u
		goto f
	}
	bD = Fn9899(m, e, T)
	a = m.M
	if bD == 0 {
		v = u
		goto f
	}
	goto ac
M:
	aV = aU & 128
	goto N
}
func Fn12790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cm = *(*int32)(unsafe.Add(a, _consts[67]))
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
	cL = *(*int32)(unsafe.Add(a, _consts[67]))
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
	cZ = *(*int32)(unsafe.Add(a, _consts[67]))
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
func Fn13263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, ao, l, z, k, A, n, u, B, C, ap, v, aq, D, E, F int32
	var f, G, ar, H, I, d, J, K, L, w, as, at, x, N, O, au int32
	var av, P, aw, ax, ay, az, aA, aB, o, Q, R, S, aC, T, U, aD int32
	var V, aE, y, W, aF, aG, p, X, Y, Z, aH, aa, ab, aI, q, r int32
	var aJ, ac, s, ad, ae, af, ag, t, ah, ai, aj, ak, b, aK, aL, aM int32
	var aN, h int32
	var e, c, i, g, al, am, an float64
	j = 0
	ao = m.G0
	l = ao - 16
	m.G0 = l
	if l0 == j {
		h = j
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		h = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= 0 {
		w = j
		goto d
	}
	A = 1
	n = k - A
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k == A {
		goto n
	}
	v = 2
	aq = *(*int32)(unsafe.Add(a, uint32(u+k<<(uint(v)%32)-8)))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aq
	D = k - v
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	E = n << (uint(v) % 32)
	F = u + E
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 1 {
		goto o
	}
	H = j
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	I = G + D<<2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if f != 0 {
		goto q
	}
	K = J
r:
	if K != 0 {
		goto s
	}
	if d != 0 {
		goto t
	}
	L = f
u:
	w = L
d:
	Fn13235(m, z, w)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 8885386
	Fn13230(m, l0, 10, 9315432, l)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	h = j
c:
	m.G0 = l + 16
	return h
s:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	switch x - 1 {
	case 0, 8:
		goto e
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	switch N - 1 {
	case 0, 8:
		goto v
	default:
	case 2:
		y = d
		W = x
		goto w
	}
	Fn13234(m, l0, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	Fn13262(m, l0, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o <= 0 {
		goto x
	}
	Q = 1
	R = o - Q
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != Q {
		goto y
	}
	T = 0
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = T
	U = S + R<<2
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	V = aD
A:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	y = V
	W = aE
w:
	if W == 3 {
		q = f
		goto f
	}
	Fn13234(m, l0, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	Fn13262(m, l0, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p <= 0 {
		goto B
	}
	X = 1
	Y = p - X
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != X {
		goto C
	}
	aa = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = Z + Y<<2
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	q = aI
f:
	r = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ != 0 {
		b = r
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(y)+16))
	if base.F64_ne(e, e) != 0 {
		b = r
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(q)+16))
	if base.F64_ne(c, c) != 0 {
		b = r
		goto a
	}
	i = base.F64_abs(c)
	if base.F64_gt(e, float64(0)) != 0 {
		goto E
	}
	ac = -1
F:
	g = base.F64_abs(e)
	if base.F64_eq(g, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto G
	}
	s = 0
H:
	if l1 == 0 {
		goto g
	}
	if l2 == 0 {
		goto g
	}
	ad = base.F64_ne(i, math.Float64frombits(uint64(0x7ff0000000000000)))
	if s != -1 {
		goto h
	}
	if base.F64_gt(c, float64(0))|ad == 0 {
		goto h
	}
	b = 1
a:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aK, y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aM, q)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	h = b
	goto c
n:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B
	C = u + n<<2
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	w = ap
	goto d
o:
	ar = *(*int32)(unsafe.Add(a, uint32(G+E-8)))
	H = ar
	goto p
q:
	K = d
	goto r
t:
	L = d
	goto u
b:
	return 0
i:
	switch P - 1 {
	case 0, 8:
		goto I
	default:
	}
	ay = Fn13265(m, l0, base.B2i32(l1 == 0), l2, f, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	h = ay
	goto c
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	switch O - 1 {
	case 0, 8:
		goto J
	default:
		P = O
		goto i
	}
v:
	if x != 1 {
		P = N
		goto i
	}
	goto e
J:
	au = Fn13264(m, l0, l1, l2, d, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	h = au
	goto c
I:
	aw = Fn13265(m, l0, l1, l2, d, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	h = aw
	goto c
x:
	V = 0
	goto A
y:
	aC = *(*int32)(unsafe.Add(a, uint32(S+o<<2-8)))
	T = aC
	goto z
B:
	q = 0
	goto f
C:
	aH = *(*int32)(unsafe.Add(a, uint32(Z+p<<2-8)))
	aa = aH
	goto D
E:
	ac = 1
	goto F
G:
	s = ac
	goto H
g:
	if l1 == 0 {
		goto j
	}
	if l2 != 0 {
		goto j
	}
	af = 1
	if s == -1 {
		b = af
		goto a
	}
	if base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000)))&base.F64_gt(c, float64(0)) != 0 {
		b = af
		goto a
	}
	al = math.Float64frombits(uint64(0x7ff0000000000000))
	b = base.F64_ne(i, al) & base.F64_ne(g, al) & base.F64_ge(c, e)
	goto a
h:
	ae = 1
	if s == ae {
		goto k
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto k
	}
	if base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		b = ae
		goto a
	}
k:
	b = base.F64_gt(c, e) & ad & base.F64_ne(g, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto a
j:
	if base.F64_gt(c, float64(0)) != 0 {
		goto K
	}
	ag = -1
L:
	if base.F64_eq(i, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto M
	}
	t = 0
N:
	if l1 != 0 {
		goto l
	}
	if l2 == 0 {
		goto l
	}
	ah = 1
	ai = base.F64_gt(e, float64(0))
	if ai == 0 {
		goto m
	}
	if t == 1 {
		goto m
	}
	if base.F64_eq(g, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		b = ah
		goto a
	}
m:
	aj = -1
	if base.B2i32((ai^aj)&base.F64_eq(g, math.Float64frombits(uint64(0x7ff0000000000000))) == 0)&base.B2i32(t == aj) != 0 {
		b = ah
		goto a
	}
	am = math.Float64frombits(uint64(0x7ff0000000000000))
	b = base.F64_ne(i, am) & base.F64_ne(g, am) & base.F64_lt(c, e)
	goto a
K:
	ag = 1
	goto L
M:
	t = ag
	goto N
l:
	if l1|l2 != 0 {
		goto O
	}
	ak = 1
	if base.F64_eq(g, math.Float64frombits(uint64(0x7ff0000000000000)))&base.F64_gt(e, float64(0)) != 0 {
		b = ak
		goto a
	}
	if t == -1 {
		b = ak
		goto a
	}
	an = math.Float64frombits(uint64(0x7ff0000000000000))
	b = base.F64_ne(i, an) & base.F64_ne(g, an) & base.F64_le(c, e)
	goto a
O:
	b = r
	goto a
}
func Fn13265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, v, d, k, w, x, y, z, A, e, B, l, q, C, D, n int32
	var E, F, G, H, I, J, r, K, L, N, O, P, Q, f, R, S int32
	var T, s, U, g, V, W, X, Y, Z, aa, ab, ac, ad, ae, h, af int32
	var o, t, ag, ah, p, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var i, at, au, av, u, aw, j, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, c int32
	b = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch k - 1 {
	case 0, 8:
		goto g
	default:
		c = b
	}
b:
	m.G0 = d + 16
	return c
g:
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch w - 1 {
	case 0, 8:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aG, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aI, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8814681
	Fn13230(m, l0, 11, 9315432, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = b
	goto b
i:
	Fn13234(m, l0, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn13267(m, l0, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn13234(m, l0, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn13263(m, l0, l1, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = aE
	goto b
k:
	switch k - 1 {
	case 0, 8:
		goto l
	default:
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, ab, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, ad, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = b
	goto b
h:
	Z = Fn13264(m, l0, l1, l2, l3, l4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
	goto b
j:
	switch k - 1 {
	case 0, 8:
		goto m
	default:
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, x, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, z, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = b
	goto b
m:
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if e == 0 {
		g = b
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B <= 0 {
		g = b
		goto c
	}
	l = 0
	q = b
n:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C+l)))
	n = Fn12523(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+132))
	S = *(*int32)(unsafe.Add(a, uint32(f)+128))
	Fn12269(m, R, 0, S, 12, f+136)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	s = q + 1
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if s < U {
		l = l + 4
		q = s
		goto n
	}
	g = 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, V, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, X, l4)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		c = g
		goto b
	}
a:
	return 0
o:
	F = Fn13261(m, l0, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn13234(m, l0, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[68]))
	m.T0[I].(func(*base.Module, int32))(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 1
	Fn13262(m, l0, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn13266(m, l0, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn13234(m, l0, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn13263(m, l0, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto e
	}
	g = r
	goto c
l:
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if h == 0 {
		j = b
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if af <= 0 {
		j = b
		goto d
	}
	o = b
	t = b
p:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+o)))
	p = Fn12523(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if p != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+132))
	au = *(*int32)(unsafe.Add(a, uint32(i)+128))
	Fn12269(m, at, 0, au, 12, i+136)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	u = t + 1
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if u < aw {
		o = o + 4
		t = u
		goto p
	}
	j = 0
d:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, ax, l3)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, az, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = j
	goto b
q:
	aj = Fn13261(m, l0, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn13234(m, l0, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[68]))
	m.T0[am].(func(*base.Module, int32))(m, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn13266(m, l0, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn13234(m, l0, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn13263(m, l0, l1, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto f
	}
	j = 1
	goto d
}
func Fn13702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aN = Fn28008(m, 23324072, ci, 6)
	a = m.M
	if aN != 0 {
		aQ = aN
		goto j
	}
	u = 0
w:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(u)+uint32(_consts[69]))))
	ck = Fn15868(m, cj)
	a = m.M
	cl = int32(*(*int8)(unsafe.Add(a, uint32(f+u))))
	cm = Fn15868(m, cl)
	a = m.M
	aO = ck - cm
	if aO != 0 {
		W = aO
		goto k
	}
	V = 0
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[69]))))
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
		aQ = 9126909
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
	ah = Fn15868(m, cU)
	a = m.M
	cV = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	bd = Fn15868(m, cV)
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
	aj = Fn15868(m, cZ)
	a = m.M
	c0 = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	bg = Fn15868(m, c0)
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
	ak = 9137652
J:
	c4 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	al = Fn15868(m, c4)
	a = m.M
	c5 = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	bl = Fn15868(m, c5)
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
		o = 23324096
		goto c
	}
	K = c
	am = 9132612
L:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	an = Fn15868(m, c7)
	a = m.M
	c8 = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	bo = Fn15868(m, c8)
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
		o = 23324104
		goto c
	}
	L = c
	ao = 9130376
N:
	da = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	ap = Fn15868(m, da)
	a = m.M
	db = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	br = Fn15868(m, db)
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
		o = 23324112
		goto c
	}
	N = c
	aq = 9126822
P:
	dd = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ar = Fn15868(m, dd)
	a = m.M
	de = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	bu = Fn15868(m, de)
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
		o = 23324120
		goto c
	}
	O = c
	as = 9137683
R:
	dg = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	at = Fn15868(m, dg)
	a = m.M
	dh = int32(*(*int8)(unsafe.Add(a, uint32(as))))
	bx = Fn15868(m, dh)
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
		o = 23324128
		goto c
	}
	P = c
	au = 9132632
T:
	dj = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	av = Fn15868(m, dj)
	a = m.M
	dk = int32(*(*int8)(unsafe.Add(a, uint32(au))))
	bA = Fn15868(m, dk)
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
		o = 23324136
		goto c
	}
	Q = c
	aw = 9130405
V:
	dm = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	ax = Fn15868(m, dm)
	a = m.M
	dn = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	bD = Fn15868(m, dn)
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
	o = 23324144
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
	Fn15026(m)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto b
	}
	Fn15027(m, 8989007, 1320, 8994651)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto b
	}
	cg = 0
	Fn15028(m, 20, 414, cg, cg)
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
	cz = Fn28022(m, x)
	a = m.M
	y = Fn15905(m, cz+2, 8989007, 1383)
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
	a1 = Fn28022(m, x)
	a = m.M
	if a1 != 0 {
		goto aj
	}
ak:
	cD = Fn28022(m, x)
	a = m.M
	cE = 0
	*(*uint8)(unsafe.Add(a, uint32(cD+a0))) = uint8(cE)
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(l2)+44)) = 4294967297
	cG = Fn14712(m, y, 47, 1, 9145, l2)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+48)) = cF
	*(*int32)(unsafe.Add(a, uint32(l2)+44)) = 0
	Fn15908(m, y, 8989007, 1408)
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
	cu = int32(*(*int8)(unsafe.Add(a, uint32(w)+uint32(_consts[70]))))
	cv = Fn15868(m, cu)
	a = m.M
	cw = int32(*(*int8)(unsafe.Add(a, uint32(f+w))))
	cx = Fn15868(m, cw)
	a = m.M
	aW = cv - cx
	if aW != 0 {
		aa = aW
		goto q
	}
	Z = 0
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[70]))))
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
	aZ = 23324088
	goto o
af:
	aR = 0
	if g == aR {
		goto ap
	}
	v = aR
aq:
	cp = int32(*(*int8)(unsafe.Add(a, uint32(v)+uint32(_consts[71]))))
	cq = Fn15868(m, cp)
	a = m.M
	cr = int32(*(*int8)(unsafe.Add(a, uint32(f+v))))
	cs = Fn15868(m, cr)
	a = m.M
	aS = cq - cs
	if aS != 0 {
		Y = aS
		goto r
	}
	X = 0
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[71]))))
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
	aZ = 23324080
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
	a9 = Fn15813(m, cK, a8+32, 2, 8989007, 1430)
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
	bb = Fn15813(m, cO, ba+32, 2, 8989007, 1442)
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
func Fn13958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn15026(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn15027(m, 8979220, 849, 8807917)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ao = 0
	Fn13998(m, l0, 50, 159, ao, ao)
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
	Fn15026(m)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	Fn15027(m, 8979220, 844, 8807917)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	am = 0
	Fn13998(m, l0, 80, 786691, am, am)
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
	Fn15026(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn15027(m, 8979220, 876, 8807917)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	bf = 0
	Fn13998(m, l0, 47, 108, bf, bf)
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
	*(*int32)(unsafe.Add(a, uint32(B))) = 23323626
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(B))) = 23323624
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(B))) = 23323624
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
	Fn15026(m)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn15027(m, 8979220, 866, 8807917)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	be = 0
	Fn13998(m, l0, 109, 209, be, be)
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
	f = Fn15810(m, 16, 2, 8979220, 680)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if f == 0 {
		goto O
	}
	c = Fn15810(m, 16, 12, 8979220, 686)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if c != 0 {
		goto P
	}
	Fn15026(m)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	Fn15027(m, 8979220, 688, 8544781)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	a6 = 0
	Fn13998(m, l0, 80, 786691, a6, a6)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	y = a6
c:
	Fn15908(m, f, 8979220, 769)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	Fn15908(m, y, 8979220, 770)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	l = 0
	goto b
O:
	Fn15026(m)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	Fn15027(m, 8979220, 682, 8544781)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bg = 0
	Fn13998(m, l0, 80, 786691, bg, bg)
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
	Fn15026(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn15027(m, 8979220, 702, 8544781)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bi = 0
	Fn13998(m, l0, 50, 159, bi, bi)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	y = c
	goto c
f:
	Fn15908(m, f, 8979220, 989)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	Fn15908(m, c, 8979220, 990)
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
	ed = Fn14063(m, l0, ec, f, r, b1, b+20)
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
	eg = Fn13695(m, l0, ef, 131076)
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
	ex = Fn14063(m, l0, ew, U, D, ce, b+20)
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
	eA = Fn13695(m, l0, ez, 131076)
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
	Fn15026(m)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	Fn15027(m, 8979220, 713, 8544781)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bk = 0
	Fn13998(m, l0, 47, 108, bk, bk)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	y = c
	goto c
w:
	da = Fn14063(m, l0, p, U, D, 0, b+16)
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
	dh = Fn14063(m, l0, p, cU, cT, 1, 0)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		q = g
		goto s
	}
	dj = Fn13695(m, l0, p, 131076)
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
	Fn15026(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	Fn15027(m, 8979220, 726, 8544781)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bl = 0
	Fn13998(m, l0, 47, 108, bl, bl)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	y = c
	goto c
ao:
	df = Fn13959(m, l0, bm, b+20)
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
	dq = Fn14040(m, l0, bo, av)
	a = m.M
	aw = base.B2i32(dq <= 0)
	goto at
au:
	bu = 0
	dr = Fn14040(m, l0, bo, au)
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
	dB = Fn14063(m, l0, dA, d, e, bA, b+20)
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
	dE = Fn13695(m, l0, dD, 131076)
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
	dS = Fn13959(m, l0, h&65535, c+t*12)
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
	dV = Fn14063(m, l0, dU, d, e, bN, b+20)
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
	dY = Fn13695(m, l0, dX, 131076)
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
	dM = Fn14040(m, l0, bB, aE)
	a = m.M
	aF = base.B2i32(dM <= 0)
	goto aE
aF:
	bH = 0
	dN = Fn14040(m, l0, bB, aD)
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
	d6 = Fn14040(m, l0, bO, aM)
	a = m.M
	aN = base.B2i32(d6 <= 0)
	goto aM
aN:
	bU = 0
	d7 = Fn14040(m, l0, bO, aL)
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
	eo = Fn14040(m, l0, b2, aU)
	a = m.M
	aV = base.B2i32(eo <= 0)
	goto Z
aa:
	b8 = 0
	ep = Fn14040(m, l0, b2, aT)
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
	eu = Fn13959(m, l0, j&65535, c+w*12)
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
	eI = Fn14040(m, l0, cf, a1)
	a = m.M
	a2 = base.B2i32(eI <= 0)
	goto ai
aj:
	cl = 0
	eJ = Fn14040(m, l0, cf, a0)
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
func Fn14025(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1159, 8848456)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	D = 0
	Fn13998(m, l0, 80, 786691, D, D)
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
	Fn15026(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4223, 8794230)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	ao = 0
	Fn13998(m, l0, 80, 786691, ao, ao)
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
	bm = Fn15030(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+676))
	bq = Fn13476(m, l0, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq <= 0 {
		goto A
	}
	bA = Fn15031(m)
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
	aD = Fn15030(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+668))
	aH = Fn13474(m, l0, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH <= 0 {
		goto E
	}
	aR = Fn15031(m)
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
	Fn15026(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15027(m, 8976964, 2308, 8721055)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 47, 350, E, E)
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
	I = Fn13491(m, aX, i+12, aY)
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
	Fn15026(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn15027(m, 8976964, 2342, 8721055)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	o = 0
	Fn13998(m, l0, 47, 351, o, o)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	b = o
	goto b
G:
	aU = Fn15031(m)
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
	aK = Fn15033(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15027(m, 8976964, 2320, 8721055)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	l = 23328156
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
	Fn13998(m, l0, aP, 134, H, H)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	b = h
	goto b
F:
	Fn15026(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15027(m, 8976964, 2331, 8721055)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	n = 0
	Fn13998(m, l0, 47, 247, n, n)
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
	Fn17095(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(L)+672)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(L)+676))
	Fn16527(m, be, 219)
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
	bj = Fn13597(m, l0, l0+1788, 64, l0+1852)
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
	r = Fn16901(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if r != 0 {
		goto J
	}
K:
	Fn15026(m)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn15027(m, 8976964, 2515, 8794294)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	T = 0
	Fn13998(m, l0, 80, 239, T, T)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	b = h
	goto b
L:
	bD = Fn15031(m)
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
	bt = Fn15033(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15027(m, 8976964, 2498, 8794294)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+1992))
	p = 23328156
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
	Fn13998(m, l0, by, 134, S, S)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	b = h
	goto b
O:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = Fn13491(m, r, i+8, bP)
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
	Fn15026(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn15027(m, 8976964, 2532, 8794294)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	t = 0
	Fn13998(m, l0, 47, 383, t, t)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b = t
	goto b
J:
	bK = Fn15664(m, r)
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
	Fn15026(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn15027(m, 8976964, 2522, 8794294)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	s = 0
	Fn13998(m, l0, 47, 247, s, s)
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
	Fn17095(m, b6)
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
	Fn15665(m, b9)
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
	ce = Fn13597(m, l0, l0+1788, 64, l0+1852)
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
	Fn15026(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn15027(m, 8976964, 2538, 8794294)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	u = 0
	Fn13998(m, l0, 80, 786691, u, u)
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
	cz = Fn13638(m, l0, ah)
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
	Fn17095(m, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15665(m, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	cQ = Fn13739(m, l0, 0)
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
	cV = Fn13732(m, l0, -2)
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
	cX = Fn13426(m, l0, A)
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
	cm = Fn13739(m, l0, 0)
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
	Fn15026(m)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4164, 8794230)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	w = 0
	Fn13998(m, l0, 80, 234, w, w)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	d = w
	goto d
aa:
	cr = Fn13732(m, l0, -2)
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
	Fn15026(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	Fn15027(m, 8976964, 4198, 8794230)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 20, 106, z, z)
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
	cH = Fn13640(m, cF, ai, cG)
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
	Fn15026(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	Fn15027(m, 8989168, 163, 8410970)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aj = 0
	Fn15028(m, 20, 786690, aj, aj)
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
func Fn17530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, bj, bk, ae, af, ag, bl, bm, ah, bn, c, p, ai, q, bo, aj int32
	var bp, bq, ak, br, b, al, bs, bt, bu, am, r, E, s, t, bv, bw int32
	var bx, F, an, ao, G, f, j, k, ap, l, aq, by, ar, H, bz, I int32
	var bA, as, bB, J, u, bC, at, bD, bE, bF, bG, au, av, v, aw, ax int32
	var bH, bI, bJ, ay, n, az, aA, bK, aB, K, bL, aC, bM, aD, bN, L int32
	var N, aE, bO, aF, bP, bQ, bR, bS, O, aG, aH, bT, g, aI, bU int32
	var aJ, bV, bW, bX, bY, aK, aL, bZ, b0, h, b1, P, d, b2, Q, aM int64
	var aN, w, aO, aP, x, aQ, y, aR, aS, z, aT, aU, aV, aW, aX, R int64
	var A, aY, aZ, B, C, S, T, a0, a1, U, a2, a3, a4, a5, a6, b3 int64
	var b4, a7, a8, b5, b6, b7, b8, b9, ca, a9, cb, D, cc, V, cd, ce int64
	var cf, cg, W, ba, ch, bb, o, ci, cj, ck, cl, cm, cn, bc, i, X int64
	var Y, Z, aa, ab, ac, ad, bd, co, be, cp, cq, bf, cr, bg, cs, ct int64
	var bh, bi, cu, cv, cw, cx, cy, cz, cA, cB int64
	e = 0
	aJ = 0
	bj = m.G0
	m.G0 = bj - 32
	bk = m.G0
	if bk < e {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ae == 0 {
		g = e
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if af == 0 {
		g = e
		goto b
	}
	if uint32(l5) < 16 {
		g = e
		goto b
	}
	if l4 == 0 {
		g = e
		goto b
	}
	if l1 == 0 {
		g = e
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if ag&4 == 0 {
		g = e
		goto b
	}
	if 16777217 <= uint32(l5) {
		goto f
	}
	c = l0 + 388
	p = l0 + 32
	ai = 1
	q = int32(uint32(ag)>>(uint(ai)%32)) & ai
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if bo != 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if ak != 0 {
		aH = ak
		goto d
	}
	br = m.G0
	b = br - 32
	m.G0 = b
	if uint32(l5) < 16 {
		goto h
	}
	bV = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	al = b + 16
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.T0[bt].(func(*base.Module, int32, int32, int32))(m, al, al, bs)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if l5&15 != 0 {
		goto i
	}
	am = l5
j:
	if q != 0 {
		goto k
	}
	r = am
l:
	if 16 <= uint32(r) {
		goto m
	}
	f = r
	j = l1
	k = l4
	a5 = aJ
	a6 = aJ
n:
	if q != 0 {
		goto o
	}
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	cb = int64(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	D = 16
	cc = int64(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	V = 24
	cd = int64(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	ce = int64(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	cf = int64(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	W = 8
	ba = 32
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	bb = 1
	o = a9<<63 | int64(uint64(base.I64_extend_i32_u(au)|(cb<<(uint(D)%64)|cc<<(uint(V)%64)|(cd|(ce<<(uint(D)%64)|cf<<(uint(V)%64)|cg<<(uint(W)%64)))<<(uint(ba)%64)|ch<<(uint(W)%64)))>>(uint(bb)%64))
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	cm = int64(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	bc = int64(uint64(ci<<40|(cj|(base.I64_extend_i32_u(av<<24)|ck<<(uint(D)%64)))<<(uint(ba)%64)|cl<<(uint(V)%64)|cm<<(uint(D)%64)|cn<<(uint(W)%64)|a9) >> (uint(bb) % 64))
	if au&1 != 0 {
		goto p
	}
	i = bc
q:
	X = 56
	Y = 65280
	Z = 40
	aa = 16711680
	ab = 24
	ac = 4278190080
	ad = 8
	bd = i<<(uint(X)%64) | i&Y<<(uint(Z)%64) | (i&aa<<(uint(ab)%64) | i&ac<<(uint(ad)%64)) | (int64(uint64(i)>>(uint(ad)%64))&ac | int64(uint64(i)>>(uint(ab)%64))&aa | (int64(uint64(i)>>(uint(Z)%64))&Y | int64(uint64(i)>>(uint(X)%64))))
	co = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd ^ co
	v = base.I32_wrap_i64(o)
	aw = 8
	ax = 24
	be = int64(uint64(o)>>(uint(Z)%64))&Y | (int64(uint64(o)>>(uint(ad)%64))&ac | (int64(uint64(o)>>(uint(ab)%64))&aa | int64(uint64(o)>>(uint(X)%64)))) | base.I64_extend_i32_u(v<<(uint(aw)%32)&16711680|v<<(uint(ax)%32)|int32(uint32(v)>>(uint(aw)%32))&65280|int32(uint32(v)>>(uint(ax)%32)))<<32
	cp = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be ^ cp
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[bI].(func(*base.Module, int32, int32, int32))(m, b, b, bH)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)))
	bf = cq ^ bd
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	cr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bg = cr ^ be
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bg
	if f != 0 {
		goto r
	}
	bh = bf
	bi = bg
s:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bh ^ cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bi ^ cv
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[bR].(func(*base.Module, int32, int32, int32))(m, b, b, bQ)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)))
	cx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = cw ^ cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cy ^ cz
	O = j
t:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(O))) = cB
u:
	aG = 0
v:
	m.G0 = b + 32
	if aG == 0 {
		goto c
	}
	g = e
b:
	aI = g
w:
	bU = m.G0
	m.G0 = bU + 32
	return aI
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn15026(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15027(m, 8978210, 142, 8607608)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	ah = 0
	Fn15028(m, 57, 148, ah, ah)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		aI = 0
		goto w
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l5
	g = 1
	goto b
d:
	m.T0[aH].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, l4, l1, l5, ae, af, p, q)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto c
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if aj != 0 {
		aH = aj
		goto d
	}
	bp = Fn17368(m, c, p, l4, l1, l5, q)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp == 0 {
		goto c
	}
	g = e
	goto b
h:
	aG = -1
	goto v
i:
	am = l5 - 16
	goto j
k:
	r = l5
	goto l
m:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	E = r
	s = l1
	t = l4
	aK = bX
	aL = bY
x:
	bZ = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ ^ aL
	b0 = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b0 ^ aK
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[bw].(func(*base.Module, int32, int32, int32))(m, b, b, bv)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)))
	P = h ^ b1
	*(*int64)(unsafe.Add(a, uint32(s))) = P
	d = *(*int64)(unsafe.Add(a, uint32(b)+24))
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Q = d ^ b2
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	if E == 16 {
		goto u
	}
	aM = 56
	aN = h << (uint(aM) % 64)
	w = 65280
	aO = 40
	aP = aN | h&w<<(uint(aO)%64)
	x = 16711680
	aQ = 24
	y = 4278190080
	aR = 8
	aS = int64(uint64(h) >> (uint(aM) % 64))
	z = aP | (h&x<<(uint(aQ)%64) | h&y<<(uint(aR)%64)) | (int64(uint64(h)>>(uint(aR)%64))&y | int64(uint64(h)>>(uint(aQ)%64))&x | (aS | int64(uint64(h)>>(uint(aO)%64))&w))
	aT = int64(uint64(z) >> 25)
	aU = int64(uint64(z) >> 9)
	aV = int64(uint64(aN) >> 57)
	if d&72057594037927936 == 0 {
		goto y
	}
	aW = aV ^ 225
z:
	aX = aT&x | aU&y | (aT&255|(aU&w|(z<<7&x|z<<23&y)))<<32 | int64(uint64(aP)>>41)&w | aW
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	R = 56
	A = 65280
	aY = 40
	aZ = d<<(uint(R)%64) | d&A<<(uint(aY)%64)
	B = 16711680
	C = 24
	S = 4278190080
	T = 8
	a0 = aZ | (d&B<<(uint(C)%64) | d&S<<(uint(T)%64)) | (int64(uint64(d)>>(uint(T)%64))&S | int64(uint64(d)>>(uint(C)%64))&B | (int64(uint64(d)>>(uint(aY)%64))&A | int64(uint64(d)>>(uint(R)%64))))
	a1 = int64(uint64(a0) >> 1)
	U = aS<<63 | a1
	a2 = int64(uint64(U) >> (uint(C) % 64))
	a3 = int64(uint64(U) >> (uint(T) % 64))
	a4 = a2&B | a3&S | (a2&255|(a3&A|(a0<<7&B|a1<<(uint(C)%64))))<<32 | int64(uint64(aZ)>>41)&A | int64(uint64(U)>>(uint(R)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a4
	F = 16
	an = t + F
	ao = s + F
	G = E - F
	if 15 < uint32(G) {
		E = G
		s = ao
		t = an
		aK = a4
		aL = aX
		goto x
	}
	f = G
	j = ao
	k = an
	a5 = P
	a6 = Q
	goto n
y:
	aW = aV
	goto z
o:
	if f != 0 {
		goto A
	}
	a7 = a5
	a8 = a6
B:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = a7 ^ b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8 ^ b6
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.T0[bF].(func(*base.Module, int32, int32, int32))(m, b, b, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)))
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7 ^ b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b9 ^ ca
	O = j - 16
	goto t
A:
	ap = 0
	if f != 1 {
		goto C
	}
	u = ap
D:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(k+u))))
	at = b + u
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(j+u))) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bC)
E:
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	b4 = *(*int64)(unsafe.Add(a, uint32(b)))
	a7 = b4
	a8 = b3
	goto B
C:
	l = ap
F:
	aq = k + l
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	ar = j + l
	H = b + l
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(by)
	I = 1
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aq+I))))
	as = H + I
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	*(*uint8)(unsafe.Add(a, uint32(ar+I))) = uint8(bB)
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bA)
	J = l + 2
	if f&14 != J {
		l = J
		goto F
	}
	if f&1 == 0 {
		goto E
	}
	u = J
	goto D
p:
	i = bc&72057594037927935 | base.I64_extend_i32_u(int32(uint32(av&254)>>1)^225)<<56
	goto q
r:
	ay = 0
	if f != 1 {
		goto G
	}
	N = ay
H:
	aE = N + 16
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(k+aE))))
	aF = b + N
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(aE+j))) = uint8(bP)
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(bO)
I:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ct = *(*int64)(unsafe.Add(a, uint32(b)))
	bh = ct
	bi = cs
	goto s
G:
	n = ay
J:
	az = k + n
	aA = 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(az+aA))))
	aB = j + n
	K = b + n
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(aB+aA))) = uint8(bL)
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(bK)
	aC = 17
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(az+aC))))
	aD = K + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	*(*uint8)(unsafe.Add(a, uint32(aB+aC))) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(bM)
	L = n + 2
	if f&14 != L {
		n = L
		goto J
	}
	if f&1 == 0 {
		goto I
	}
	N = L
	goto H
}
func Fn17720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, a0, b, y, V, z, a1, a2, W, X, Y, a3, a4, a5, a6, Z int32
	var A, r, B, a7, aa, ab, C, a8, D, ac, E, ad, a9, ba, bb, ae int32
	var F, af, bc, bd, be, ag, bf, bg, ah, G, bh, e, H, I, s, J int32
	var t, K, bi, ai, u, h, aj, l, ak, al, i, L, j, am, k, an int32
	var ao, N, ap, aq, ar, O, as, at, au, P, av, aw, ax, Q, ay, az int32
	var aA, R, aB, aC, aD, S, aE, aF, aG, T, aH, aI, aJ, bj, bk, U int32
	var bl, f, bm, p, bn, n, q, bo, o, bp, bq, br, aK, aL, bs, bt int32
	var bu, bv, aM, v, bw, aN, w, aO, aP, bx, aQ, by, aR, bz, bA, aS int32
	var aT, aU, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, g, aV int32
	var bN, bO, aW, aX, aY, aZ, bP, bQ, bR, bS, bT, bU, d int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int64
	var x, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int64
	var cq int64
	c = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(y)+28))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	Fn15915(m, a1, 32, 8978442, 773)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if l1 != X {
		goto h
	}
	Y = W
i:
	if Y != 0 {
		d = c
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if a3 != 0 {
		d = c
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	if l2 != a5 {
		d = c
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if a6 != 0 {
		C = c
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	r = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	B = Fn15814(m, A+r<<1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = B
	if B == 0 {
		C = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = r
	aa = 10
	ab = B + A<<(uint(aa)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = ab + r<<(uint(aa)%32)
	C = 1
e:
	if C == 0 {
		d = c
		goto b
	}
	if l2 < 0 {
		d = c
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(y)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	if uint32(l2) < 32 {
		d = c
		goto b
	}
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bY
	if l2 < 64 {
		d = c
		goto b
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = b2
	if l2 < 128 {
		d = c
		goto b
	}
	if a8 == 4 {
		goto j
	}
	D = 11393
k:
	b3 = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ca
	ac = 128
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2 - ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 + ac
	if V != 0 {
		goto l
	}
m:
	if z != 0 {
		goto n
	}
o:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bj != 0 {
		d = c
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if bk != 0 {
		goto f
	}
	U = Fn15905(m, l2, 8978442, 809)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = U
	if U == 0 {
		d = c
		goto b
	}
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, U, l1, l2)
f:
	f = 0
	bm = m.G0
	p = bm - 16
	m.G0 = p
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(bn)+24))
	q = Fn15810(m, n, 1024, 8745561, 35)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	if q != 0 {
		goto p
	}
	aW = f
q:
	m.G0 = p + 16
	if aW == 0 {
		goto g
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aX = 56
	ce = *(*int64)(unsafe.Add(a, uint32(l0+aX)))
	cf = *(*int64)(unsafe.Add(a, uint32(b+32)))
	aY = -64
	cg = *(*int64)(unsafe.Add(a, uint32(l0-aY)))
	ch = *(*int64)(unsafe.Add(a, uint32(b+40)))
	aZ = 72
	ci = *(*int64)(unsafe.Add(a, uint32(l0+aZ)))
	cj = *(*int64)(unsafe.Add(a, uint32(b+48)))
	ck = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	cl = *(*int64)(unsafe.Add(a, uint32(b+aX)))
	cm = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	cn = *(*int64)(unsafe.Add(a, uint32(b-aY)))
	co = *(*int64)(unsafe.Add(a, uint32(l0+96)))
	cp = *(*int64)(unsafe.Add(a, uint32(b+aZ)))
	cq = *(*int64)(unsafe.Add(a, uint32(l0+104)))
	if cb^cc|(cd^ce)|(cf^cg|(ch^ci))|(cj^ck|(cl^cm)|(cn^co|(cp^cq))) != 0 {
		goto g
	}
	d = 1
b:
	m.G0 = b + 96
	return d
a:
	return 0
h:
	Y = X
	goto i
j:
	D = 11392
	goto k
d:
	d = c
	goto b
l:
	E = 0
	ad = V
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ba = m.T0[D].(func(*base.Module, int32, int32) int32)(m, a9+E, b+4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto d
	}
	ae = ad - 1
	if ae != 0 {
		E = E + 1024
		ad = ae
		goto r
	}
	goto m
n:
	F = 0
	af = z
s:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	bd = m.T0[D].(func(*base.Module, int32, int32) int32)(m, bc+F, b+4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		goto d
	}
	ag = af - 1
	if ag != 0 {
		F = F + 1024
		af = ag
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = bg
	G = c
t:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = bf + G<<10
	H = ah
	I = 0
u:
	if uint32(H) < 13 {
		d = c
		goto b
	}
	s = 13
	J = H - s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	t = I + bh
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + s
	K = 12
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t+K))))
	ai = 8
	u = *(*int32)(unsafe.Add(a, uint32(t+ai)))
	h = 4096
	x = *(*int64)(unsafe.Add(a, uint32(t)))
	aj = base.I32_wrap_i64(x)
	l = 8191
	ak = aj & l
	al = h - ak
	i = 31
	L = al >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	j = -1
	am = L ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	k = 8384513
	*(*int32)(unsafe.Add(a, uint32(e))) = am&al | L&(k-ak)
	an = int32(uint32(aj)>>(uint(s)%32)) & l
	ao = h - an
	N = ao >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	ap = N ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	*(*int32)(unsafe.Add(a, uint32(e+4))) = ap&ao | N&(k-an)
	aq = base.I32_wrap_i64(int64(uint64(x)>>26)) & l
	ar = h - aq
	O = ar >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	as = O ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(e+ai))) = as&ar | O&(k-aq)
	at = base.I32_wrap_i64(int64(uint64(x)>>39)) & l
	au = h - at
	P = au >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	av = P ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	*(*int32)(unsafe.Add(a, uint32(e+K))) = av&au | P&(k-at)
	aw = base.I32_wrap_i64(int64(uint64(x)>>52)) | u<<(uint(K)%32)&h
	ax = h - aw
	Q = ax >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	ay = Q ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ay&ax | Q&(k-aw)
	az = int32(uint32(u)>>1) & l
	aA = h - az
	R = aA >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	aB = R ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(e+20))) = aB&aA | R&(k-az)
	aC = int32(uint32(u)>>14) & l
	aD = h - aC
	S = aD >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	aE = S ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	*(*int32)(unsafe.Add(a, uint32(e+24))) = aE&aD | S&(k-aC)
	aF = bi<<5 | int32(uint32(u)>>27)
	aG = h - aF
	T = aG >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	aH = T ^ j
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aH
	*(*int32)(unsafe.Add(a, uint32(e+28))) = aH&aG | T&(k-aF)
	aI = I + s
	if aI != 416 {
		e = e + 32
		H = J
		I = aI
		goto u
	}
	aJ = G + 1
	if aJ != z {
		ah = J
		G = aJ
		goto t
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = n
	o = Fn15082(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if o == 0 {
		g = f
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if bq != 0 {
		g = f
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(br)+24))
	aL = Fn15810(m, aK, 1024, 8745561, 35)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = aL
	if aL == 0 {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = aK
	bt = Fn17744(m, l0, o, l0+160, p+8)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		g = f
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n != bv {
		g = f
		goto c
	}
	if n != 0 {
		goto v
	}
w:
	bB = Fn17716(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		g = f
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+52))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bH = Fn15085(m, o, bG, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 1 {
		g = f
		goto c
	}
	bJ = Fn15090(m, o, bD, bF)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 1 {
		g = f
		goto c
	}
	bL = Fn15095(m, o, l0+48, 64)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	g = base.B2i32(bL == 1)
c:
	aV = n << 10
	if aV != 0 {
		goto x
	}
y:
	Fn15908(m, q, 8745561, 53)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	Fn15083(m, o)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aW = g
	goto q
v:
	aM = n
	v = 0
z:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aN = 0
	w = aN
	aO = aN
A:
	aP = q + v + w
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = bw + v + w
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	aR = 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aR))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+aR))))
	aS = aO | (bx ^ by) | (bz ^ bA)
	aT = w + 2
	if 1024 != aT {
		w = aT
		aO = aS
		goto A
	}
	if aS != 0 {
		g = f
		goto c
	}
	aU = aM - 1
	if aU != 0 {
		aM = aU
		v = v + 1024
		goto z
	}
	goto w
x:
	base.MemoryFill(m, q, int32(0), aV)
	goto y
g:
	Fn15026(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn15027(m, 8978442, 820, 8866086)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	Fn15028(m, 57, 158, 8450637, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn17741(m, l0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn17987(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, a1, b, a2, a3, A, a4, o, q, a5, a6, a7, a8, a9, e, ba int32
	var bb, r, bc, bd, s, be, ac, t, bf, ad, bg, c, bh, f, u, bi int32
	var bj, v, bk, bl, bm, B, ae, bn, bo, bp, bq, br, C, af, ag, ah int32
	var D, w, E, F, l, G, H, I, ai, bs, aj, ak, al, am, an, ao int32
	var ap, aq, J, ar, as, bt, bu, bv, at, au, K, av, aw, ax, ay, L int32
	var az, aA, bw, N, O, P, n, Q, R, aB, aC, bx, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, S, aL, aM, by, bz, bA, aN, aO, T, aP, aQ, aR int32
	var aS, U, aT, aU, bB, V, aV, bC, bD, bE, bF, bG, bH, W, aW, k int32
	var x, y, aX, aY, X, Y, bI, bJ, aZ, bK, bL, bM, a0, bN, bO, bP int32
	var z, p, g, h, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, i int32
	var b3, b4, b5, b6, b7, b8, b9, ca, j, cb, cc, cd, ce, cf, cg, ch int64
	var ci, Z, aa, ab, cj, ck, cl, cm, cn, co, cp, cq int64
	d = 0
	a1 = m.G0
	b = a1 + -64
	m.G0 = b
	if l0 == d {
		i = d
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if a2 != 0 {
		i = d
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if a3 != 0 {
		i = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if a4 != 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+52))
	a8 = Fn16356(m, a6, b, 64, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 <= 0 {
		i = d
		goto b
	}
j:
	e = Fn15082(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if e == 0 {
		i = d
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)+16))
	r = Fn15905(m, bb, 8981648, 1944)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	s = Fn15905(m, bd, 8981648, 1945)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	if s == 0 {
		goto d
	}
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l0 + 88
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l0 + 56
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+40))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = j
	ad = bf << 9
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s + ad
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ad + r
	bg = m.G0
	c = bg - 528
	m.G0 = c
	bh = *(*int32)(unsafe.Add(a, uint32(t)+32))
	f = *(*int32)(unsafe.Add(a, uint32(t)+40))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ac)
	cb = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ce
	u = 1
	bi = Fn17988(m, c - -64, c+16, 33, e, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		g = u
		h = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cf = *(*int64)(unsafe.Add(a, uint32(c)+88))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(v))) = ci
	bk = Fn17985(m, e, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk == 0 {
		g = u
		h = d
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if bh == 1454 {
		goto k
	}
	B = 11604
l:
	ae = c + 96
	bn = Fn17991(m, bm, B, c+15, ae, f, e, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		g = u
		h = d
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bq = Fn17991(m, bp, B, c+15, ae, f, e, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		g = u
		h = d
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 < f {
		goto m
	}
n:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bG = Fn15089(m, e, bF)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		goto e
	}
	W = C
o:
	aW = 0
	k = aW
	x = c + 128
	y = aW
	Z = 0
p:
	aX = k + 12
	aa = int64(*(*uint16)(unsafe.Add(a, uint32(W+y))))
	if k <= 51 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = aa<<(uint(base.I64_extend_i32_u(k))%64) | Z
	aY = x + 8
	if aX == 64 {
		goto r
	}
	X = aY
	ab = int64(uint64(aa) >> (uint(base.I64_extend_i32_u(64-k)) % 64))
	Y = k - 52
f:
	if uint32(y) < 510 {
		k = Y
		x = X
		y = y + 2
		Z = ab
		goto p
	}
	bI = Fn15090(m, e, c+128, 384)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		goto e
	}
	aZ = W + 512
	if uint32(aZ) < uint32(C+bD<<9) {
		W = aZ
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bL = Fn15090(m, e, bK, 32)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL != 0 {
		goto s
	}
e:
	g = 1
	h = d
c:
	Fn15911(m, c+16, 33)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15911(m, c - -64, 64)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if g != 0 {
		goto t
	}
g:
	m.G0 = c + 528
	Fn15911(m, b, 64)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn15083(m, e)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	i = 1
b:
	m.G0 = b - -64
	return i
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o == 0 {
		i = d
		goto b
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b6
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	b7 = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ca
	Fn17975(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 == 0 {
		goto j
	}
a:
	return 0
h:
	Fn17975(m, l0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	i = 0
	goto b
d:
	Fn15908(m, r, 8981648, 1587)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn15908(m, s, 8981648, 1588)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	Fn15911(m, b, 64)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn15083(m, e)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto h
k:
	B = 11603
	goto l
m:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ah = f << 9
	D = f
	w = C
	E = ag
	F = ag + ah
u:
	l = 0
	G = 23649824
v:
	H = l + w
	I = 2
	ai = H + I
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	aj = l + af
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+I))))
	al = l + E
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(al+I))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	ap = bs + (ak*am + an*ao)
	aq = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ap)*5039)>>24))*62207 + ap
	J = base.I32_extend16_s(aq - 3329)
	ar = 0
	if ar < J {
		goto w
	}
	as = ar
x:
	bt = int32(uint32(J)>>15)&aq | as
	*(*uint16)(unsafe.Add(a, uint32(ai))) = uint16(bt)
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	at = an * ak
	au = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(at)*5039)>>24))*62207 + at
	K = base.I32_extend16_s(au - 3329)
	av = 0
	if av < K {
		goto y
	}
	aw = av
z:
	ax = bu + ao*am + bv*((int32(uint32(K)>>15)&au|aw)&65535)
	ay = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ax)*5039)>>24))*62207 + ax
	L = base.I32_extend16_s(ay - 3329)
	az = 0
	if az < L {
		goto A
	}
	aA = az
B:
	bw = int32(uint32(L)>>15)&ay | aA
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(bw)
	if uint32(l) < 508 {
		l = l + 4
		G = G + 2
		goto v
	}
	if base.B2i32(f == 1) == 0 {
		goto C
	}
D:
	V = 512
	aV = 1
	if aV < D {
		D = D - aV
		w = w + V
		E = E + V
		F = F + V
		goto u
	}
	goto n
w:
	as = J
	goto x
y:
	aw = K
	goto z
A:
	aA = L
	goto B
C:
	N = af
	O = F
	P = f
E:
	n = 0
	Q = 23649824
F:
	R = n + w
	aB = 2
	aC = R + aB
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	aD = n + N
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD+514))))
	aF = n + O
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aF+aB))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aD+512))))
	aJ = bx + (aE*aG + aH*aI)
	aK = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aJ)*5039)>>24))*62207 + aJ
	S = base.I32_extend16_s(aK - 3329)
	aL = 0
	if aL < S {
		goto G
	}
	aM = aL
H:
	by = int32(uint32(S)>>15)&aK | aM
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(by)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	aN = aH * aE
	aO = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aN)*5039)>>24))*62207 + aN
	T = base.I32_extend16_s(aO - 3329)
	aP = 0
	if aP < T {
		goto I
	}
	aQ = aP
J:
	aR = bz + aI*aG + bA*((int32(uint32(T)>>15)&aO|aQ)&65535)
	aS = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(aR)*5039)>>24))*62207 + aR
	U = base.I32_extend16_s(aS - 3329)
	aT = 0
	if aT < U {
		goto K
	}
	aU = aT
L:
	bB = int32(uint32(U)>>15)&aS | aU
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bB)
	if uint32(n) < 508 {
		n = n + 4
		Q = Q + 2
		goto F
	}
	if 2 < P {
		N = N + 512
		O = O + ah
		P = P - 1
		goto E
	}
	goto D
G:
	aM = S
	goto H
I:
	aQ = T
	goto J
K:
	aU = U
	goto L
s:
	a0 = 1
	bN = Fn15092(m, e, bE, c+524)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		g = a0
		h = d
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+524))
	if bP != 32 {
		g = a0
		h = d
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(z))) = cm
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = p + 32
	cn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+56)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = cq
	g = 0
	h = 1
	goto c
q:
	X = x
	ab = aa<<(uint(base.I64_extend_i32_u(k))%64) | Z
	Y = aX
	goto f
r:
	X = aY
	ab = 0
	Y = 0
	goto f
t:
	Fn15026(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn15027(m, 8981648, 1445, 8406115)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	Fn15028(m, 15, 786691, 8408445, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn20538(m *base.Module, l0 int32, l1 int32) {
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
	av = 25704900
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
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[72]))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[72]))))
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
	q = Fn19943(m, b, base.I64_extend_i32_s(p)+1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if q != 0 {
		goto w
	}
x:
	Fn20123(m, l0, e, q)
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
	d = Fn20114(m, b, 9031511, o+-16)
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
	Fn20562(m, l0, 8954373, o+-48)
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
	bv = Fn20114(m, b, 9064150, f)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn20564(m, c, g, bv, 0)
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
	be = Fn20115(m, l0)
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
	bm = Fn20127(m, h, 102, g, 1, af)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto K
L:
	E = 0
	bq = Fn20127(m, c, 168, E, E, E)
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
	bF = *(*int32)(unsafe.Add(a, _consts[73]))
	if bF != 0 {
		goto U
	}
V:
	bN = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn19923(m, b, d)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto e
U:
	bG = *(*int32)(unsafe.Add(a, _consts[75]))
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = 25704416
	bK = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = bK - bH
	bL = 25704452
	bM = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = bM - 1
	goto V
O:
	ah = 0
	bS = Fn20127(m, c, 118, ah, j, ah)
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
	Fn20118(m, c, bX+aj*20, bQ, 0)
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
	b1 = Fn20127(m, c, 173, g, j, 0)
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
	cp = Fn20167(m, aq+8, K, e)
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
	cd = Fn28022(m, K)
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
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[72]))))
	aI = 0
	aJ = ci
aj:
	aL = aI - aJ&255
	goto ae
ai:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[72]))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[72]))))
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
	Fn19984(m, aP, 8397351, 0)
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
func Fn20620(m *base.Module, l0 int32, l1 int32) {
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
	aJ = Fn20127(m, b, 36, z, W, W)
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
	aN = Fn20127(m, b, 96, ac, ab, aa)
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
	aW = Fn20127(m, b, 96, aj, w, j)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto Q
R:
	a0 = Fn20127(m, b, 184, j, ak, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto S
w:
	a7 = Fn20127(m, b, 164, 0, g, ao)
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
	bj = *(*int32)(unsafe.Add(a, _consts[73]))
	if bj != 0 {
		goto W
	}
X:
	br = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn19923(m, h, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto c
W:
	bk = *(*int32)(unsafe.Add(a, _consts[75]))
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = 25704416
	bo = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = bo - bl
	bp = 25704452
	bq = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = bq - 1
	goto X
z:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*uint16)(unsafe.Add(a, uint32(bw+o*20-18))) = uint16(d)
	goto A
B:
	by = Fn20127(m, b, 40, ar, aq, 0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto C
D:
	at = 25704920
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
	bL = Fn20127(m, b, 167, au, K, 0)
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
	bX = *(*int32)(unsafe.Add(a, _consts[73]))
	if bX != 0 {
		goto ab
	}
ac:
	b5 = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn19923(m, i, f)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto d
ab:
	bY = *(*int32)(unsafe.Add(a, _consts[75]))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = 25704416
	b2 = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = b2 - bZ
	b3 = 25704452
	b4 = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = b4 - 1
	goto ac
}
func Fn20994(m *base.Module, l0 int32, l1 int32) int32 {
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
	cM = Fn20468(m, f, l1, b)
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
	av = Fn20468(m, f, ar, b)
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
	aw = Fn20994(m, l0, av)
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
	aj = Fn20994(m, l0, af)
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
	Fn20471(m, b, 91)
	a = m.M
	bc = m.ExcPending
	if bc == 0 {
		goto ab
	}
a:
	return 0
ac:
	Fn20471(m, b, 10)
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
	bm = Fn19988(m, bl, 8630351, -1, ae, -1)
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
	bq = *(*int32)(unsafe.Add(a, _consts[73]))
	if bq != 0 {
		goto at
	}
au:
	by = *(*int32)(unsafe.Add(a, _consts[74]))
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
	br = *(*int32)(unsafe.Add(a, _consts[75]))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = 25704416
	bv = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = bv - bs
	bw = 25704452
	bx = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = bx - 1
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
	Fn20444(m, j, ah, r)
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
	Fn20444(m, b, 9344939, 2)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto ak
al:
	Fn20471(m, b, 10)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto am
ao:
	Fn20444(m, k, am, s)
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
	Fn20471(m, b, 93)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	o = w
	goto c
F:
	Fn20471(m, b, 123)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto G
H:
	Fn20471(m, b, 10)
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
	b6 = Fn19988(m, b5, 8630351, -1, ap, -1)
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
	ca = *(*int32)(unsafe.Add(a, _consts[73]))
	if ca != 0 {
		goto aA
	}
aB:
	ci = *(*int32)(unsafe.Add(a, _consts[74]))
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
	cb = *(*int32)(unsafe.Add(a, _consts[75]))
	cc = m.T0[cb].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = 25704416
	cf = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = cf - cc
	cg = 25704452
	ch = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = ch - 1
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
	Fn20444(m, l, at, u)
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
	Fn20444(m, b, 9299296, 2)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto Q
R:
	Fn20444(m, b, 9344939, 2)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto S
T:
	Fn20471(m, b, 10)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto U
W:
	Fn20444(m, n, az, v)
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
	Fn20471(m, b, 125)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	o = t
	goto c
}
func Fn21707(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bi = *(*int32)(unsafe.Add(a, _consts[78]))
	if bi <= 0 {
		goto f
	}
F:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	Fn21522(m, l1, 8430556, b+80)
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
	Fn21498(m, l1, 3)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
n:
	ac = a6
I:
	F = l1 + 1056
	Fn22200(m, F)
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
	Fn21500(m, l1, 3)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn21522(m, l1, 8951360, b+32)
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
	Fn21472(m, l1, l0, b0&1)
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
	bh = *(*int32)(unsafe.Add(a, _consts[78]))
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
	bo = *(*int32)(unsafe.Add(a, _consts[78]))
	if bo <= 0 {
		goto b
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	Fn21522(m, l1, 9288021, b - -64)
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
	bn = *(*int32)(unsafe.Add(a, _consts[78]))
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
	bE = *(*int32)(unsafe.Add(a, _consts[79]))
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
	cM = Fn22201(m, s, u+8)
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
	b2 = Fn21395(m, l1, l0)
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
	Fn22200(m, p)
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
	Fn21517(m, l1, 8431272, n)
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
	Fn21556(m, c, aW)
	a = m.M
	aX = Fn21557(m, aW)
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
	Fn21473(m, c, j, k, 0)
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
	Fn21499(m, ab, j)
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
	bP = *(*int32)(unsafe.Add(a, _consts[78]))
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
	bY = Fn21384(m, l0)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[78]))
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
	Fn21522(m, l1, 8753619, b)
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
	Fn21472(m, l1, l0, ce&1)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[78]))
	if 0 < b6 {
		goto aA
	}
	goto i
aD:
	cc = Fn21384(m, l0)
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
	Fn21497(m, W, j)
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
	a3 = Fn21557(m, A+4)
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
	ag = Fn22201(m, l0+120, C+120)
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
	Fn21470(m, c, k)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	Fn21461(m, j, k, 1)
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
	Fn21517(m, l1, 8493122, b+16)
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
func Fn22079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bg = Fn15030(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if W == 0 {
		goto c
	}
	k = Fn21551(m, W+316, 8808026, 19)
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
	bu = Fn28015(m, ad, C)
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
	Fn16925(m, bv)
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
	de = Fn15031(m)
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
	Fn21519(m, l1, l0, 8806589, 0)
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
	Fn21517(m, l1, 9158539, 0)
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
	cu = Fn16908(m, d, o)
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
	Fn21517(m, l1, 8413097, 0)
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
	Fn21517(m, l1, 8573382, b+32)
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
	Fn21517(m, l1, 8917241, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
i:
	if n == 0 {
		goto ai
	}
	aO = Fn16927(m, d, 25510768)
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
	Fn21514(m, l1, 8574875, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	c = 82
	goto b
B:
	A = l1 + 1056
	Fn22200(m, A)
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
	aW = Fn21551(m, aV, 8808026, 19)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	if aW != 0 {
		e = aW
		goto r
	}
	cW = *(*int32)(unsafe.Add(a, _consts[80]))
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
	cY = Fn21548(m, aV, 8808026, 19, y, 14818)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY != 0 {
		e = y
		goto r
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[79]))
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
	Fn21517(m, l1, 8929537, 0)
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
	w = Fn14356(m, bW, as)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if w == 0 {
		goto ar
	}
	E = 0
	f = Fn16191(m, w, E, E, E)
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
	Fn16527(m, f, 10450)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = Fn14297(m, w)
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
	Fn21514(m, l1, 8962927, b+96)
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
	Fn21517(m, l1, 8660232, 0)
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
	bZ = Fn14297(m, w)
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
	b5 = Fn16930(m, d, av)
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
	b7 = Fn16932(m, d, aw)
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
	aD = Fn16927(m, d, 25510768)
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
	cj = Fn16918(m, aD, aE, h, aE, aF, aF)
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
	Fn21517(m, l1, 8413147, 0)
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
	Fn21517(m, l1, 8574746, b - -64)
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
	Fn21514(m, l1, 8574786, b+80)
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
	Fn21514(m, l1, 8573395, b+48)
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
	Fn17013(m, cQ, aR)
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
	Fn21517(m, l1, 8574733, b+16)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	l = N
	goto g
aj:
	cJ = Fn16583(m, aO, n, 1)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[81]))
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
	Fn16925(m, d)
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
	Fn22200(m, O)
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
	Fn16925(m, a3)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(e)))
	c9 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.T0[c9].(func(*base.Module, int32))(m, c8)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn22482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, bv, c, bw, s, bx, b, by, Q, bz, bA, bB, bC, bD, bE, t int32
	var bF, bG, bH, u, bI, bJ, bK, bL, i, R, S, T, U, v, f, w int32
	var bM, bN, V, bO, W, bP, X, bQ, bR, x, Y, Z, bS, bT, bU, bV int32
	var aa, j, ab, k, y, ac, ad, bW, bX, ae, af, ag, bY, bZ, b0, ah int32
	var ai, b1, b2, aj, ak, al, b3, b4, am, an, ao, b5, b6, b7, ap, aq int32
	var b8, b9, ar, as, at, au, av, aw, z, ax, ca, cb, A, ay, cc, az int32
	var cd, aA, ce, aB, aC, cf, cg, ch, ci, aD, aE, l, B, aF, C, aG int32
	var aH, aI, aJ, aK, D, E, F, g, n, G, d, h, o, H, aL, I int32
	var J, aM, cj, ck, aN, cl, cm, aO, cn, aP, aQ, aR, aS, K, aT, aU int32
	var co, aV, cp, cq, L, aW, aX, cr, cs, ct, cu, aY, p, aZ, q, N int32
	var a0, a1, cv, cw, a2, a3, a4, cx, cy, cz, a5, a6, cA, cB, a7, a8 int32
	var a9, cC, cD, ba, bb, bc, cE, cF, cG, bd, be, cH, cI, bf, bg, bh int32
	var bi, bj, bk, cJ, r, O, bl, cK, cL, P, bm, cM, bn, cN, bo, cO int32
	var bp, bq, cP, cQ, cR, cS, cT, br, cU, cV, bs, bt, cW, bu int32
	var cX, cY, cZ, c0, c1, c2 int64
	e = 0
	bv = m.G0
	c = bv - 304
	m.G0 = c
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	by = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cX = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cX
	Q = bx - s + 1
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if bA == e {
		t = s
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bB != 0 {
		t = s
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn22489(m, b, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	t = bE
b:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.T0[bG].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, bF, t<<2+23883680, Q, bw, c+16, c+8)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u|bI == 0 {
		i = u
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bJ == 0 {
		i = u
		goto c
	}
	Fn22491(m, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = bL
c:
	R = bz + 2
	if i == 0 {
		goto k
	}
	S = b + 92
	T = b + 108
	U = c + 16
	v = i
l:
	f = base.I32_ctz(v)
	w = U + f<<1
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(w)+128)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if 16 <= uint32(f) {
		goto m
	}
	aw = f
n:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[82]))))
	if R < z {
		goto o
	}
p:
	A = aw<<4 + z
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cc != 0 {
		goto q
	}
	aB = 2
	aC = *(*int32)(unsafe.Add(a, uint32(S+ay<<(uint(aB)%32))))
	cf = *(*int32)(unsafe.Add(a, uint32(aC+A<<(uint(aB)%32))))
	cg = int32(*(*int8)(unsafe.Add(a, uint32(A+aC)+1024)))
	Fn22490(m, b, cf, cg)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
r:
	Fn22490(m, b, bM, z)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aD = w + 2
	aE = int32(uint32(int32(uint32(v)>>(uint(f)%32))) >> 1)
	if aE != 0 {
		U = aD
		v = aE
		goto l
	}
	l = aD
s:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B == 0 {
		goto t
	}
	aF = base.I32_ctz(B)
	C = 1
	aG = aF + (c-l+80)>>(uint(C)%32)
	aH = aG
	aI = l + aG<<(uint(C)%32)
	aJ = int32(uint32(B) >> (uint(aF) % 32))
	aK = C
u:
	E = l
	g = aK
	G = e
	h = aH
	H = aI
	I = aJ
	D = E
	F = g
	n = G
	d = h
	o = H
	aL = I
d:
	if F == 0 {
		goto v
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(o)+128)))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if d < 16 {
		r = d
		goto e
	}
	aN = b + 108
	cl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cl == 0 {
		goto w
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+cm<<2)))
	cn = *(*int32)(unsafe.Add(a, uint32(aO)+960))
	aP = d - 31
	if uint32(aP) <= uint32(d) {
		goto x
	}
	aQ = 0
y:
	aR = aQ + 15
	*(*int32)(unsafe.Add(a, uint32(aO)+960)) = cn + int32(uint32(aR)>>4) + 1
	r = d - aR&2147483632 - 16
e:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+uint32(_consts[82]))))
	if R < O {
		goto z
	}
A:
	P = r<<4 + O
	bm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cM != 0 {
		goto B
	}
	bp = 2
	bq = *(*int32)(unsafe.Add(a, uint32(b+bm<<(uint(bp)%32)+92)))
	cP = *(*int32)(unsafe.Add(a, uint32(bq+P<<(uint(bp)%32))))
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(P+bq+1024))))
	Fn22490(m, b, cP, cQ)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
C:
	Fn22490(m, b, cj, O)
	a = m.M
	cS = m.ExcPending
	if cS == 0 {
		E = o + 2
		g = 0
		G = int32(uint32(aL) >> 1)
		h = r
		D = E
		F = g
		n = G
		d = h
		goto d
	}
a:
	return 0
k:
	l = c + 16
	goto s
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bO != 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(S+V<<2)))
	bQ = *(*int32)(unsafe.Add(a, uint32(X)+960))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = int32(*(*int8)(unsafe.Add(a, uint32(X)+1264)))
	if x == 0 {
		goto E
	}
F:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aa = -1
	j = x + bR
	ab = int32(int64(bV) | int64(bQ&int32(int64(aa<<(uint(x)%32))^int64(aa))<<(uint(24-j)%32)))
	if 8 <= j {
		goto G
	}
	au = ab
	av = j
H:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
f:
	aw = f - 16
	goto n
D:
	W = *(*int32)(unsafe.Add(a, uint32(T+V<<2)))
	bP = *(*int32)(unsafe.Add(a, uint32(W)+960))
	*(*int32)(unsafe.Add(a, uint32(W)+960)) = bP + 1
	goto f
E:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = 40
	bS = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.T0[bS].(func(*base.Module, int32))(m, Y)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bU != 0 {
		goto f
	}
	goto F
G:
	k = ab
	y = j
I:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac + ad
	bW = int32(uint32(k) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ae = bX - ad
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	if ae == 0 {
		goto J
	}
K:
	aj = 16711680
	if k&aj != aj {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + al
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(b3)
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	am = b4 - al
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am
	if am != 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		goto L
	}
M:
	cZ = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cZ
g:
	ar = 8
	as = y - ar
	at = k << (uint(ar) % 32)
	if 15 < y {
		k = at
		y = as
		goto I
	}
	au = at
	av = as
	goto H
J:
	af = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, af)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ == 0 {
		goto N
	}
O:
	cY = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cY
	goto K
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = 24
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.T0[b1].(func(*base.Module, int32))(m, ah)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto O
L:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = 24
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.T0[b8].(func(*base.Module, int32))(m, ap)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = 6
	ca = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.T0[ca].(func(*base.Module, int32))(m, l0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto p
q:
	az = 2
	cd = *(*int32)(unsafe.Add(a, uint32(T+ay<<(uint(az)%32))))
	aA = cd + A<<(uint(az)%32)
	ce = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = ce + 1
	goto r
t:
	aH = e
	aI = e
	aJ = e
	aK = 0
	goto u
P:
	if uint32(c+16+Q<<1) <= uint32(D) {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = cT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	if br != 32767 {
		goto h
	}
	Fn22491(m, b)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
h:
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(cV))) = c2
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if bs != 0 {
		goto Q
	}
R:
	m.G0 = c + 304
	return 1
v:
	if n == 0 {
		goto P
	}
	J = base.I32_ctz(n)
	aM = 1
	g = aM
	h = J
	H = D + J<<(uint(aM)%32)
	I = int32(uint32(n) >> (uint(J) % 32))
	F = g
	d = h
	o = H
	aL = I
	goto d
w:
	aS = 0
	K = d
S:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aS != 0 {
		goto T
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b+92+aT<<2)))
	cp = *(*int32)(unsafe.Add(a, uint32(aV)+960))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	L = int32(*(*int8)(unsafe.Add(a, uint32(aV)+1264)))
	if L == 0 {
		goto U
	}
V:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aY = -1
	p = L + cq
	aZ = int32(int64(cu) | int64(cp&int32(int64(aY<<(uint(L)%32))^int64(aY))<<(uint(24-p)%32)))
	if 8 <= p {
		goto W
	}
	bi = aZ
	bj = p
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bi
i:
	bk = K - 16
	if 31 < K {
		goto Y
	}
	r = bk
	goto e
x:
	aQ = aP
	goto y
T:
	aU = *(*int32)(unsafe.Add(a, uint32(aN+aT<<2)))
	co = *(*int32)(unsafe.Add(a, uint32(aU)+960))
	*(*int32)(unsafe.Add(a, uint32(aU)+960)) = co + 1
	goto i
U:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX)+20)) = 40
	cr = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.T0[cr].(func(*base.Module, int32))(m, aW)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ct != 0 {
		goto i
	}
	goto V
W:
	q = aZ
	N = p
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0 + a1
	cv = int32(uint32(q) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a2 = cw - a1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	if a2 == 0 {
		goto aa
	}
ab:
	a7 = 16711680
	if q&a7 != a7 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8 + a9
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cC)
	cD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ba = cD - a9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ba
	if ba != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	cF = m.T0[cE].(func(*base.Module, int32) int32)(m, bb)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		goto ac
	}
ad:
	c1 = *(*int64)(unsafe.Add(a, uint32(bc)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c1
j:
	bf = 8
	bg = N - bf
	bh = q << (uint(bf) % 32)
	if 15 < N {
		q = bh
		N = bg
		goto Z
	}
	bi = bh
	bj = bg
	goto X
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	cy = m.T0[cx].(func(*base.Module, int32) int32)(m, a3)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	if cy == 0 {
		goto ae
	}
af:
	c0 = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c0
	goto ab
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = 24
	cA = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.T0[cA].(func(*base.Module, int32))(m, a5)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto af
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+48))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be)+20)) = 24
	cH = *(*int32)(unsafe.Add(a, uint32(be)))
	m.T0[cH].(func(*base.Module, int32))(m, bd)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto ad
Y:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = cJ
	K = bk
	goto S
z:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bl)+20)) = 6
	cK = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.T0[cK].(func(*base.Module, int32))(m, l0)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto A
B:
	bn = 2
	cN = *(*int32)(unsafe.Add(a, uint32(b+bm<<(uint(bn)%32)+108)))
	bo = cN + P<<(uint(bn)%32)
	cO = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = cO + 1
	goto C
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bt != 0 {
		goto ag
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = (cW + 1) & 7
	bu = bs
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu - 1
	goto R
ag:
	bu = bt
	goto ah
}
func Fn22907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	co = Fn22890(m, l0, 16, l3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	cq = Fn22890(m, l0, 15, l3)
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
	Fn22892(m, l0, l1, bi)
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
	Fn22891(m, l0, l3)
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
	aZ = Fn22890(m, l0, 0, l3)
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
	p = Fn22890(m, l0, 0, l3)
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
	Fn22892(m, l0, 0, aU)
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
	cz = Fn22890(m, l0, 21, l3)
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
	cv = Fn25785(m, n)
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
	cM = Fn22908(m, l0, aM, b, l3)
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
	cD = Fn25785(m, c)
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
	cI = Fn25785(m, c)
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
	cQ = Fn25785(m, o)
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
func Fn23730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	j = Fn25472(m, L)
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
	h = 24309316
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
	Fn24939(m, j)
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
	*(*int32)(unsafe.Add(a, uint32(s))) = 24309316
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
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = 24309316
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn23471(m, bG, n, bH, b+288, l3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(bJ)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 24309316
	Fn26021(m, b+136, b+288, 0, 1, l3)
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
	l = Fn23781(m, b+40, b+136, 0, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	ah = l + 4
	bO = Fn26722(m, l2+244, ah)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 23912744
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+92))
	*(*int32)(unsafe.Add(a, uint32(l2)+332)) = bQ
	b5 = *(*int64)(unsafe.Add(a, uint32(l)+84))
	*(*int64)(unsafe.Add(a, uint32(l2)+324)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l)+76))
	*(*int64)(unsafe.Add(a, uint32(l2)+316)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(l)+68))
	*(*int64)(unsafe.Add(a, uint32(l2)+308)) = b7
	bR = Fn26714(m, ah)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	ai = l2 + 240
C:
	bT = Fn26020(m, b+136)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	bV = Fn26714(m, b+288)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 23910404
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
	Fn23613(m, e, ao)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Z == 0 {
		goto G
	}
	Fn24321(m, b+40, Z, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aa = Fn24731(m, b+40)
	a = m.M
	if aa < 0 {
		goto H
	}
	ab = aa
I:
	a5 = Fn26714(m, b+40)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ac = ab
J:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = Fn26707(m, b+136, ad+ac<<6+k)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if a8&1 == 0 {
		goto f
	}
	a9 = Fn26720(m, F, ad+k+320)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 24309316
	Fn26021(m, b+40, F, 0, 1, l3)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(be)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 24309368
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = b + 224
	G = b + 204
	H = 0
	bf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if H < bf {
		w = H
		x = 1
		goto c
	}
	d = Fn25472(m, 368)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if d == 0 {
		goto K
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 23897712
	bh = Fn23272(m, d+4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+280)) = u
	*(*uint8)(unsafe.Add(a, uint32(d)+148)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = d + 152
	*(*uint8)(unsafe.Add(a, uint32(d)+136)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23913396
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 23910404
	v = d + 352
	bi = 17
	*(*uint8)(unsafe.Add(a, uint32(v)+10)) = uint8(bi)
	af = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(v))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 9357320
	bj = Fn23600(m, f, e)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn23654(m, l0+24, d, l3)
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
	*(*int32)(unsafe.Add(a, uint32(G))) = 23913364
	br = Fn23461(m, b+204, b+216, l3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn23825(m, b+204)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn26022(m, b+40, b+224, t, l3)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn26714(m, b+224)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn26020(m, b+40)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn26714(m, F)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
L:
	bC = Fn23597(m, e)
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
	C = Fn23599(m, b+136, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn23900(m, l2+96, C, l3)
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
	Fn24321(m, b+40, U, C)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = Fn24731(m, b+40)
	a = m.M
	if W < 0 {
		goto M
	}
	X = W
N:
	aJ = Fn26714(m, b+40)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	D = X
g:
	aL = Fn23597(m, C)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = Fn26707(m, b+136, Y+D<<6+k)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if aO&1 == 0 {
		goto h
	}
	aP = Fn26720(m, E, Y+k+320)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 24309316
	Fn26021(m, b+40, E, 0, 1, l3)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 23911822
	aU = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 24309316
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+204))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b3
	Fn26754(m, b+224, b+16)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn26022(m, b+40, b+224, t, l3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = Fn26714(m, b+224)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn26020(m, b+40)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = Fn26714(m, E)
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
	bX = Fn26714(m, J+(j-60))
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
