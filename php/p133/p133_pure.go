//go:build !arm64 && !amd64

package p133

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p132"
	"math"
	"unsafe"
)

func Fn368(m *base.Module, l0 int32) {
	a := m.M
	var aX, aY, p, aZ, a0, a1, i, j, k, d, R, S, T, U, V, W int32
	var q, X, Y, r, Z, aa, s, ab, ac, ad, ae, t, u, v, w, af int32
	var ag, x, ah, ai, aj, b, ak, y, al, a2, a3, a4, a5, a6, a7, am int32
	var z, A, an, a8, e, a9, ba, bb, bc, l, n, f, ao, ap, aq, ar int32
	var as, at, B, au, av, C, aw, ax, D, ay, az, aA, aB, E, F, G int32
	var H, aC, aD, I, aE, aF, aG, c, aH, J, aI, bd, be, bf, bg, bh int32
	var bi, aJ, K, L, aK, bj, g, bk, bl, bm, bn, bo, aL, bp, bq, aM int32
	var br, bs, aN, bt, bu, bv, bw, aO, bx, aP, by, aQ, bz, bA, aR, aS int32
	var aT, bB, bC, N, h, O, aU, P, bD, o, bE, bF, bG, bH, bI, bJ int32
	var bK, aV, bL, aW, bM, bN int32
	var Q int64
	_, _ = bb, bm
	aX = m.G0
	m.G0 = aX - 32
	aY = m.G0
	if aY < 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto o
	}
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch aZ - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	case 11:
		goto s
	case 13:
		goto t
	case 14, 15:
		goto b
	case 16:
		goto u
	case 17:
		goto v
	}
e:
	Fn12410(m, l0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
b:
	bN = m.G0
	m.G0 = bN + 32
	return
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto p
q:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aR == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	if aS&1 == 0 {
		goto j
	}
	aT = aS & -2
	bB = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	m.T0[bB].(func(*base.Module, int32, int32))(m, aT, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if N == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto e
	}
	O = N
w:
	aU = *(*int32)(unsafe.Add(a, uint32(O)))
	if aU != 0 {
		O = aU
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if P == 0 {
		goto x
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bL
	aW = P
y:
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto e
t:
	if p == 0 {
		goto A
	}
B:
	Fn12409(m, l0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
v:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aO != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	goto e
s:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aL != 0 {
		goto E
	}
F:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if aM != 0 {
		goto G
	}
H:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aN != 0 {
		goto I
	}
J:
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[bv].(func(*base.Module, int32))(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if a1 == 6 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+48))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = 0
	if j == d {
		e = d
		goto c
	}
	if k == 0 {
		e = d
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if R == 0 {
		e = d
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+16))
	T = base.I32_rotl(S, int32(15))
	U = S ^ 15104
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if V != 0 {
		goto K
	}
	s = U
	ab = T
L:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = s * 81
	ae = 7
	t = 5
	u = base.I32_rotl(ad+base.I32_rotl(ab+s*9, ae)*t, ae) * t
	v = u ^ ad + base.I32_rotl(u, int32(14))
	w = v ^ u + base.I32_rotl(v, int32(26))
	af = w ^ v + base.I32_rotl(w, t)
	ag = af ^ w + base.I32_rotl(af, int32(24))
	x = R - 1
	ah = ag & x
	ai = ac + ah*20
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		e = d
		goto c
	}
	b = ai
	ak = aj
	y = 0
M:
	if ak != ag|-2147483648 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a2 == 0 {
		goto g
	}
	if k != al {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a3 != 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a4 == 0 {
		goto l
	}
g:
	a5 = Fn27948(m, al, k)
	a = m.M
	if a5 != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a6 != 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a7 == 0 {
		goto l
	}
f:
	am = y + (ah + 1)
	if am&x != 0 {
		goto N
	}
	z = ac
O:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		e = d
		goto c
	}
	an = y + 1
	if uint32(an) <= uint32((am-A)&x) {
		b = z
		ak = A
		y = an
		goto M
	}
	e = d
c:
	if e == l0 {
		goto P
	}
Q:
	l = *(*int32)(unsafe.Add(a, uint32(i)+60))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 0
	if l == f {
		g = f
		goto d
	}
	if n == 0 {
		g = f
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ao == 0 {
		g = f
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aq = base.I32_rotl(ap, int32(15))
	ar = ap ^ 15104
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if as != 0 {
		goto R
	}
	D = ar
	ay = aq
S:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = D * 81
	aB = 7
	E = 5
	F = base.I32_rotl(aA+base.I32_rotl(ay+D*9, aB)*E, aB) * E
	G = F ^ aA + base.I32_rotl(F, int32(14))
	H = G ^ F + base.I32_rotl(G, int32(26))
	aC = H ^ G + base.I32_rotl(H, E)
	aD = aC ^ H + base.I32_rotl(aC, int32(24))
	I = ao - 1
	aE = aD & I
	aF = az + aE*20
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 0 {
		g = f
		goto d
	}
	c = aF
	aH = aG
	J = 0
T:
	if aH != aD|-2147483648 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bd == 0 {
		goto i
	}
	if n != aI {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if be != 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bf == 0 {
		goto m
	}
i:
	bg = Fn27948(m, aI, n)
	a = m.M
	if bg != 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bh != 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bi == 0 {
		goto m
	}
h:
	aJ = J + (aE + 1)
	if aJ&I != 0 {
		goto U
	}
	K = az
V:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 0 {
		g = f
		goto d
	}
	aK = J + 1
	if uint32(aK) <= uint32((aJ-L)&I) {
		c = K
		aH = L
		J = aK
		goto T
	}
	g = f
d:
	if g != l0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = Fn12238(m, bk, bl, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
k:
	Fn12165(m, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
r:
	Fn12414(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		goto b
	}
a:
	return
K:
	W = V
	q = k + 1
	X = U
	Y = T
W:
	r = (X + W&255) * 9
	Z = base.I32_rotl(r+Y, int32(7)) * 5
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aa != 0 {
		W = aa
		q = q + 1
		X = r
		Y = Z
		goto W
	}
	s = r
	ab = Z
	goto L
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = a8
	goto c
l:
	goto X
N:
	z = b + 20
	goto O
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bb = Fn12238(m, a9, ba, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto Q
R:
	at = as
	B = n + 1
	au = ar
	av = aq
Y:
	C = (au + at&255) * 9
	aw = base.I32_rotl(C+av, int32(7)) * 5
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ax != 0 {
		at = ax
		B = B + 1
		au = C
		av = aw
		goto Y
	}
	D = C
	ay = aw
	goto S
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = bj
	goto d
m:
	goto Z
U:
	K = c + 20
	goto V
E:
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[bp].(func(*base.Module, int32))(m, aL)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto F
G:
	br = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[br].(func(*base.Module, int32))(m, aM)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto H
I:
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[bt].(func(*base.Module, int32))(m, aN)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto J
C:
	Fn12405(m, aO)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto D
A:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn12233(m, aP, 178, aP)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn12233(m, aQ, 178, aQ)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto B
x:
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	o = m.T0[bD].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = o
	if o == 0 {
		goto z
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(o))) = Q
	bF = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = 18
	bG = Fn12622(m, 8873668)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bG
	bJ = Fn12622(m, 8708488)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bJ
	aW = aV
	goto y
}
func Fn408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, ak, e, b, al, am, an, ao, N, ap, aq, ar, as, y, at, au int32
	var av, aw, ax, ay, az, O, z, c, aA, aB, aC, aD, aE, A, aF, P int32
	var B, Q, C, j, k, D, aG, aH, R, S, T, t, u, aI, aJ, aK int32
	var l, aL, n, aM, U, aN, f, E, V, F, W, G, X, o, Y, aO int32
	var g, H, Z, I, aa, J, ab, p, aP, aQ, K, aR, aS, aT, aU, aV int32
	var aW, v, aX, ac, ad, ae, h, q, aY, af, aZ, a0, w, a1, ag, ah int32
	var ai, i, r, a2, aj, a3, a4, d, a5, a6, a7, a8, x, a9, s int32
	_, _, _, _, _ = ar, at, av, ax, az
	L = 0
	ak = m.G0
	e = ak - 16
	m.G0 = e
	b = -1
	al = Fn9248(m, l0, L, L)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		s = b
		goto c
	}
	an = Fn9241(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 60 {
		s = b
		goto c
	}
	N = 0
	ap = Fn9248(m, l0, N, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		s = b
		goto c
	}
	ar = 25695164
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	y = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = y
	at = 25695152
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = y
	av = 25695168
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = y
	ax = 25695172
	ay = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	az = 25695160
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = 1
	z = 0
	c = Fn12773(m, 201, z, l0, z, z, 2144)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = as
	*(*int32)(unsafe.Add(a, _consts[3])) = au
	*(*int32)(unsafe.Add(a, _consts[4])) = aw
	*(*int32)(unsafe.Add(a, _consts[5])) = ay
	*(*int32)(unsafe.Add(a, _consts[6])) = O
	if O == 0 {
		goto i
	}
j:
	if c == 0 {
		s = b
		goto c
	}
k:
	aB = Fn12729(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 1 {
		x = b
		goto f
	}
	aD = Fn12756(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 1 {
		goto k
	}
	A = Fn12758(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if A == 0 {
		x = b
		goto f
	}
	P = 8744767
	B = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Q == B {
		t = P
		u = B
		goto g
	}
	C = A + 1
	j = P
	k = Q
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D == 0 {
		goto m
	}
	if k == D {
		goto h
	}
	aG = Fn27806(m, k)
	a = m.M
	aH = Fn27806(m, D)
	a = m.M
	if aG == aH {
		goto h
	}
	t = j
	u = k
g:
	aI = Fn27806(m, u)
	a = m.M
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aK = Fn27806(m, aJ)
	a = m.M
	if aI-aK != 0 {
		x = b
		goto f
	}
	l = Fn12753(m, c, 8737465)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	n = Fn12753(m, c, 8478678)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l == 0 {
		d = b
		goto b
	}
	if n == 0 {
		d = b
		goto b
	}
	U = 0
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 9 < uint32((aN-48)&255) {
		o = U
		goto d
	}
	f = l + 1
n:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if E == 0 {
		goto o
	}
	if uint32((E-48)&255) < 10 {
		f = f + 1
		goto n
	}
	if 25 < uint32((E&223-65)&255) {
		o = U
		goto d
	}
o:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = f
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if V == 0 {
		o = 1
		goto d
	}
	F = f + 1
	W = V
p:
	G = base.B2i32(uint32((W&223-65)&255) < 26)
	if G == 0 {
		o = G
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if X != 0 {
		F = F + 1
		W = X
		goto p
	}
	o = G
d:
	if o == 0 {
		d = b
		goto b
	}
	Y = 0
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if 9 < uint32((aO-48)&255) {
		p = Y
		goto e
	}
	g = n + 1
q:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H == 0 {
		goto r
	}
	if uint32((H-48)&255) < 10 {
		g = g + 1
		goto q
	}
	if 25 < uint32((H&223-65)&255) {
		p = Y
		goto e
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = g
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Z == 0 {
		p = 1
		goto e
	}
	I = g + 1
	aa = Z
s:
	J = base.B2i32(uint32((aa&223-65)&255) < 26)
	if J == 0 {
		p = J
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ab != 0 {
		I = I + 1
		aa = ab
		goto s
	}
	p = J
e:
	if p == 0 {
		d = b
		goto b
	}
	if l1 == 0 {
		goto t
	}
	aP = Fn9493(m, 1, 24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	K = 0
	aR = Fn27940(m, l, K, 10)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aR
	aU = Fn27940(m, n, 0, 10)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aX != 0 {
		goto u
	}
v:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a1 == 0 {
		d = K
		goto b
	}
	if w == 0 {
		goto w
	}
	ag = Fn27955(m, w)
	a = m.M
	ah = 0
	if ah < ag {
		goto x
	}
	ai = ah
y:
	i = ai
z:
	r = Fn9485(m, i&-8+24)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aj = r + 16
	if i != 0 {
		goto A
	}
B:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(i+aj))) = uint8(a3)
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = r
	d = K
b:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[a5].(func(*base.Module, int32))(m, l)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[a7].(func(*base.Module, int32))(m, n)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	x = d
f:
	Fn12751(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	s = x
c:
	m.G0 = e + 16
	return s
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	goto j
C:
	t = S
	u = B
	goto g
m:
	t = j
	u = k
	goto g
h:
	R = 1
	S = j + R
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if T != 0 {
		C = C + R
		j = S
		k = T
		goto l
	}
	goto C
t:
	d = 0
	goto b
u:
	if v == 0 {
		goto D
	}
	ac = Fn27955(m, v)
	a = m.M
	ad = 0
	if ad < ac {
		goto E
	}
	ae = ad
F:
	h = ae
G:
	q = Fn9485(m, h&-8+24)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	af = q + 16
	if h != 0 {
		goto H
	}
I:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(h+af))) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = q
	goto v
D:
	h = 0
	goto G
E:
	ae = ac
	goto F
H:
	base.MemoryCopy(m, af, v, h)
	goto I
w:
	i = 0
	goto z
x:
	ai = ag
	goto y
A:
	base.MemoryCopy(m, aj, w, i)
	goto B
}
func Fn705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, e, v, w, x, c, y, j, z, k, A, g, B, C, D int32
	var E, F, l, n, G, H, I, J, K, L, N, O, h, o, P, p int32
	var d, f, Q, q, R, r, S, T, U, V, W, X, s, Y, Z, aa int32
	var ab, i, t, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	_, _, _, _ = N, aa, ai, at
	u = m.G0
	b = u - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 68
	w = Fn9560(m, v, 9051863, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	c = e - 72
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if A == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if C == 1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+27)))
	if E != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e-68)))
	l = 0
	n = Fn19908(m, F, k+16, l, l, b - -64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if n != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 96
	return
a:
	return
e:
	j = 0
	Fn11869(m, j, 8915167, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = Fn9569(m, b+72, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(h-12))) = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	p = 16
	d = h - p
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	f = e - 68
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = Fn19912(m, Q, q+p, R, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if r != 0 {
		goto i
	}
	s = h - 8
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = Fn9569(m, l1, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = i - 20
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(i-24))) = c
	*(*int64)(unsafe.Add(a, uint32(i-12))) = 4294967295
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = Fn19905(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad&-2 == 100 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	if ak == 0 {
		goto k
	}
d:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = Fn19911(m, as)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(av)
	Fn11796(m, l1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	Fn692(m, c, n, 8580213, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn19864(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
i:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	U = Fn19928(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	Fn692(m, c, r, 8570040, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	Fn11514(m, e-32, b+92)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = Fn19907(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
k:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	am = Fn20103(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = Fn19928(m, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	Fn692(m, c, am, 8570008, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, ak, b, al, F, am, o, G, H, an, p, ao, q, r, s, t int32
	var ap, aq, ar, as, at, au, I, c, k, i, J, av, aw, ax, K, ay int32
	var L, az, N, O, l, aA, aB, P, u, d, Q, R, aC, v, w, aD int32
	var j, S, aE, aF, aG, T, aH, U, aI, V, W, n, aJ, aK, X, x int32
	var e, Y, Z, aL, y, z, aM, aa, f, g, h, ab, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, ac, a0, a1, ad, a2, a3, ae, af, ag, ah, A, B, C, ai float64
	var D, aj, a4, a5, a6, a7, a8, a9 float64
	E = 0
	ak = m.G0
	b = ak - 176
	m.G0 = b
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al != 2 {
		goto j
	}
	o = l0 + 48
	G = 9
	H = 6
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an != 7 {
		q = H
		r = G
		s = o
		t = 1
		goto e
	}
	p = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 7 {
		goto k
	}
	q = H
	r = G
	s = p
	t = 2
e:
	Fn9525(m, r, t, 0, q, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = b + 176
	return
k:
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if ar != 6 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+24))
	if au == 6 {
		goto m
	}
	Fn9533(m, 2, 8505105, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
j:
	F = 2
	Fn9524(m, F, F)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		q = E
		r = 1
		s = E
		t = 0
		goto e
	}
a:
	return
l:
	Fn9533(m, 1, 8505105, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn9532(m, 2, 8733312, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn9532(m, 1, 8733312, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
m:
	I = 0
	c = I
	k = I
p:
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	J = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if av&4 != 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L+(az|c)<<2)))
	if N == -1 {
		u = J
		goto c
	}
	O = N
r:
	l = O + L
	aA = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aA != c {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aB != 0 {
		goto f
	}
	d = l
g:
	if d != 0 {
		goto s
	}
t:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	S = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aE&4 != 0 {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	V = *(*int32)(unsafe.Add(a, uint32(U+(aI|c)<<2)))
	if V == -1 {
		x = S
		goto d
	}
	W = V
v:
	n = W + U
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aJ != c {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aK != 0 {
		goto h
	}
	e = n
i:
	if e != 0 {
		goto w
	}
x:
	aa = c + 1
	if aa != 6 {
		c = aa
		k = k + 8
		goto p
	}
	f = b + 32
	g = b + 128
	h = b + 80
	a2 = *(*float64)(unsafe.Add(a, uint32(h)+32))
	a3 = *(*float64)(unsafe.Add(a, uint32(h)+40))
	ae = *(*float64)(unsafe.Add(a, uint32(g)+32))
	af = *(*float64)(unsafe.Add(a, uint32(g)+40))
	ag = *(*float64)(unsafe.Add(a, uint32(g)))
	ah = *(*float64)(unsafe.Add(a, uint32(g)+8))
	A = *(*float64)(unsafe.Add(a, uint32(h)))
	B = *(*float64)(unsafe.Add(a, uint32(h)+16))
	C = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ai = *(*float64)(unsafe.Add(a, uint32(g)+16))
	D = *(*float64)(unsafe.Add(a, uint32(h)+24))
	aj = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_add(base.F64_mul(C, ai), base.F64_mul(D, aj))
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = base.F64_add(base.F64_mul(A, ai), base.F64_mul(B, aj))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = base.F64_add(base.F64_mul(ag, C), base.F64_mul(ah, D))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_add(base.F64_mul(ag, A), base.F64_mul(ah, B))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = base.F64_add(a3, base.F64_add(base.F64_mul(C, ae), base.F64_mul(D, af)))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_add(a2, base.F64_add(base.F64_mul(A, ae), base.F64_mul(B, af)))
	ab = Fn11253(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	Fn11262(m, ab)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+32))
	Fn9583(m, l1, 0, a4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+40))
	Fn9583(m, l1, 1, a5)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+48))
	Fn9583(m, l1, 2, a6)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+56))
	Fn9583(m, l1, 3, a7)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	a8 = *(*float64)(unsafe.Add(a, uint32(b)+64))
	Fn9583(m, l1, 4, a8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+72))
	Fn9583(m, l1, 5, a9)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
c:
	d = u
	goto g
q:
	aw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(c) < uint32(aw) {
		goto y
	}
z:
	d = 0
	goto g
y:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+16))
	K = ax + c<<4
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if ay != 0 {
		u = K
		goto c
	}
	goto z
A:
	u = J
	goto c
f:
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if P != -1 {
		O = P
		goto r
	}
	goto A
s:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Q == 10 {
		goto B
	}
	v = d
	w = Q
C:
	if 2 < uint32((w-4)&255) {
		goto o
	}
	if w&255 == 5 {
		goto D
	}
	aZ = Fn11645(m, v)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ac = aZ
E:
	*(*float64)(unsafe.Add(a, uint32(b+128+k))) = ac
	goto t
B:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	v = R + 8
	w = aC
	goto C
D:
	aY = *(*float64)(unsafe.Add(a, uint32(v)))
	ac = aY
	goto E
d:
	e = x
	goto i
u:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(c) < uint32(aF) {
		goto F
	}
G:
	e = 0
	goto i
F:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	T = aG + c<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aH != 0 {
		x = T
		goto d
	}
	goto G
H:
	x = S
	goto d
h:
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if X != -1 {
		W = X
		goto v
	}
	goto H
w:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Y == 10 {
		goto I
	}
	y = e
	z = Y
J:
	if 2 < uint32((z-4)&255) {
		goto n
	}
	if z&255 == 5 {
		goto K
	}
	a1 = Fn11645(m, y)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	ad = a1
L:
	*(*float64)(unsafe.Add(a, uint32(b+80+k))) = ad
	goto x
I:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	y = Z + 8
	z = aL
	goto J
K:
	a0 = *(*float64)(unsafe.Add(a, uint32(y)))
	ad = a0
	goto L
}
func Fn2228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, p, j, c, q, d, r, s, t, e, u, g, v, w, k int32
	var x, h, y, l, C, i, n, o, z, A, D, E, F, f, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac int32
	B = m.G0
	b = B - 16
	m.G0 = b
	p = 56
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = int32(uint32(j)>>3) & 63
	if uint32(c) < uint32(p) {
		q = p
	} else {
		q = 120
	}
	d = q - c
	r = d << 3
	s = r + j
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = t + int32(uint32(d)>>29) + base.B2i32(uint32(s) < uint32(r))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	e = 64 - c
	if uint32(e) <= uint32(d) {
		u = l1 + 28
		if e != 0 {
			base.MemoryCopy(m, u+c, int32(20765968), e)
		} else {
		}
		Fn2227(m, l1, u)
		a = m.M
		if uint32(c^127) < uint32(d) {
			g = e
			for {
				Fn2227(m, l1, g+20765968)
				a = m.M
				v = g - -64
				if uint32(g+127) < uint32(d) {
					g = v
					continue
				}
				break
				break
			}
			w = v
		} else {
			w = e
		}
		k = w
		x = 0
	} else {
		k = 0
		x = c
	}
	h = l1 + 28
	y = d - k
	if y != 0 {
		base.MemoryCopy(m, x+h, k+20765968, y)
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l - -64
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = C + base.B2i32(4294967231 < uint32(l))
	i = int32(uint32(l)>>3) & 63
	if 56 <= uint32(i) {
		n = 64 - i
		if n != 0 {
			base.MemoryCopy(m, i+h, b+8, n)
		} else {
		}
		Fn2227(m, l1, h)
		a = m.M
		o = n
		z = 0
	} else {
		o = 0
		z = i
	}
	A = 8 - o
	if A != 0 {
		base.MemoryCopy(m, z+h, b+8+o, A)
	} else {
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 8
	G = int32(uint32(F) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = int32(uint32(K) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(O)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = int32(uint32(Q) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = int32(uint32(V) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(Y)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = int32(uint32(aa) >> (uint(f) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ac)
	base.MemoryFill(m, l1, int32(0), int32(92))
	m.G0 = b + 16
	return
}
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var j, aa, b, w, ab, I, ac, x, y, ad, J, z, ae, K, k, c int32
	var d, af, ag, L, ah, e, A, h, l, i, g, B, N, O, ai, aj int32
	var ak, f, al, am, C, P, Q, D, n, E, F, G, an, H, R, S int32
	var o, ao, ap, aq, T, ar, p, q, r, U, s, t, V, W, as, u int32
	var X, Y, Z, v int32
	_ = an
	j = 0
	aa = m.G0
	b = aa - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	w = Fn2337(m, l3, l4, b+8, 20812000, l6)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if w != 0 {
		goto i
	}
	x = Fn27810(m, 20812000)
	a = m.M
	if x == -1 {
		goto f
	}
	y = Fn27810(m, l6)
	a = m.M
	if y == -1 {
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[11]))))
	if uint32(ad) < 216 {
		goto j
	}
f:
	*(*int32)(unsafe.Add(a, _consts[12])) = 28
	c = -1
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == -1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if l2 == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = d + 16
	A = ah
	h = e
	l = j
	i = -1
	g = j
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	if B != 0 {
		goto n
	}
	N = 0
o:
	if B != 0 {
		goto p
	}
	O = 0
q:
	ai = Fn27811(m, c, N, O, b+16, b+12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aj == 4 {
		s = l
		t = g
		goto g
	}
	if ai != -1 {
		f = l
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[12]))
	switch ak - 1 {
	case 0:
		f = l
		goto c
	default:
	case 24:
		goto r
	case 27:
		goto s
	}
	f = 6
c:
	if uint32(g) < uint32(l5) {
		p = A
		q = h
		r = i
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if al == am {
		goto t
	}
	Q = 0
	D = h - e
	if 5 <= uint32(D) {
		goto u
	}
	o = Q
v:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if ao != ap {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	T = o + 4
	p = aq - T
	q = e + T
	r = int32(uint32(D-o)>>2) + i
d:
	U = g + 1
	if B != 0 {
		A = p
		h = q
		l = f
		i = r
		g = U
		goto m
	}
	s = f
	t = U
g:
	if d == 0 {
		u = s
		X = t
		goto w
	}
	V = s
	W = t
x:
	Fn9438(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	u = V
	X = W
w:
	if c&1 == 0 {
		goto y
	}
z:
	if uint32(X) < uint32(l5) {
		goto A
	}
	Y = u
B:
	if u != 0 {
		goto C
	}
	Z = Y
D:
	v = Z
e:
	m.G0 = b + 32
	return v
a:
	return 0
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == 0 {
		v = w
		goto e
	}
	Fn9438(m, I)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	v = w
	goto e
j:
	J = 1
	z = x<<(uint(J)%32) | y<<16 | J
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[11]))))
	K = ae - 202
	if 8 < uint32(K) {
		goto E
	}
	if int32(1)<<(uint(K)%32)&263 == 0 {
		goto F
	}
	k = Fn27977(m, 8)
	a = m.M
	if k == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	c = k
	goto b
E:
	c = z
	goto b
F:
	c = z
	goto b
G:
	c = -1
	goto b
k:
	if d != 0 {
		goto H
	}
I:
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	if ag == 28 {
		goto J
	}
	L = 1
K:
	v = L
	goto e
H:
	Fn9438(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto I
J:
	L = 2
	goto K
l:
	V = j
	W = j
	goto x
n:
	N = b + 24
	goto o
p:
	O = b + 20
	goto q
r:
	f = 4
	goto c
s:
	f = 5
	goto c
h:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = ar
	q = e
	r = -1
	goto d
t:
	if i == -1 {
		goto L
	}
	C = i
M:
	P = A - 4
	if P != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	if l7 == 0 {
		s = f
		t = g
		goto g
	}
	goto h
L:
	C = g
	goto M
N:
	p = P
	q = h + 4
	r = C
	goto d
u:
	n = Q
	E = 4
O:
	F = *(*int32)(unsafe.Add(a, uint32(e+E)))
	G = *(*int32)(unsafe.Add(a, uint32(e+n)))
	an = base.B2i32(F == G)
	if F == G {
		goto P
	}
	H = 0
Q:
	if F == G {
		goto R
	}
	R = n
S:
	S = E - R + 4
	if uint32(S) < uint32(D) {
		n = H
		E = S
		goto O
	}
	o = H
	goto v
P:
	H = n + 4
	goto Q
R:
	R = 0
	goto S
y:
	Fn27978(m, c)
	a = m.M
	goto z
A:
	Y = 9
	goto B
C:
	Z = u
	goto D
}
func Fn2644(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, u, b, v, w, x, y, k, z, A, B, g, c, C, l, n int32
	var o, D, h, E, F, G, H, I, d, J, e, K, p, L, N, O int32
	var f, P, Q, R, S, T, q, U, V, W, X, r, Y, Z, aa, ab int32
	var i, ac, ad, ae, af, s, ag, ah, ai int32
	var aj, t float64
	_, _ = S, ac
	j = 0
	u = m.G0
	b = u - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	Fn2371(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	y = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 92
	if x == 8 {
		goto d
	}
	k = 0
e:
	z = Fn9561(m, w, k, 9067766, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	c = g - 16
	Fn2371(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = g - 8
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto f
	}
	h = g - 12
	aj = Fn22818(m, n, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, _consts[14])) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < G {
		goto g
	}
	t = base.F64_div(aj, float64(1000))
	if base.F64_gt(base.F64_abs(t), float64(9.223372036854776e+18)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_trunc_sat_f64_s(t)
	d = Fn9109(m, b - -64, 22, 8728760, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = Fn9485(m, d&-8+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if d != 0 {
		goto i
	}
j:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d+p))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+136))
	f = Fn2558(m, O, c, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	S = Fn9569(m, l1, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(q)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+188))
	Fn10033(m, V, q, b+48, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	if X != 0 {
		goto l
	}
	Fn11796(m, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = 0
	ac = Fn11432(m, ab, i, i, 8816546, 11, b+96, 1, f, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	switch ae {
	case 0, 2:
		goto m
	default:
	}
n:
	Fn11796(m, f)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn11796(m, b+96)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
a:
	return
d:
	k = l0 + 16
	goto e
f:
	o = 0
	Fn11869(m, o, 8621991, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	Fn2379(m, c, 8923226)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	Fn2377(m, c, 1, 8607959)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	base.MemoryCopy(m, p, b - -64, d)
	goto j
k:
	Fn11796(m, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	Fn11796(m, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto n
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Y | 256
	Fn11796(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = b + 48
	goto c
m:
	Fn2377(m, c, 1, 8923185)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = l1
	goto c
}
func Fn2760(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, H, b, l, I, e, n, J, f, K, L, o, p, N, g, q int32
	var h, O, P, r, Q, R, i, S, T, s, U, V, t, u, v, w int32
	var x, y, z, A, B, W, C, X, D, Y, Z, aa, d, j, E, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, k, F, am, an, ao, ap int32
	var aq, ar, as, G, at, au, av, aw, ax int32
	_, _, _ = af, ar, av
	c = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Fn2380(m, l-16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-4) <= 4294967292 {
		goto e
	}
	f = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto f
	}
	o = 1
	p = Fn9542(m, f, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto d
	}
	v = f
	w = o
	x = 4
g:
	y = 9
	z = v
	A = x
	B = w
h:
	Fn9525(m, y, B, 0, A, z)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
c:
	C = l - 8
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if X != 0 {
		goto i
	}
	if q == 0 {
		goto j
	}
	if 157 <= uint32(q) {
		goto k
	}
	d = g + 16
l:
	j = 0
	E = Fn25527(m, b+36, d, j, j, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn25540(m, E)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	af = Fn25523(m, E)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if ae == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 3 <= uint32(ai) {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 3 <= uint32(ak) {
		goto o
	}
	k = 0
	F = Fn25527(m, b+36, d, k, k, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = Fn23401(m, F, an, ao, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap
	ar = Fn25523(m, F)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if G <= 0 {
		goto b
	}
	Fn2376(m, G, 8923501)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	av = Fn9980(m, au, 8923501, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
e:
	n = 1
	Fn9524(m, n, 3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	y = n
	z = c
	A = 0
	B = c
	goto h
d:
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e == 1 {
		goto c
	}
	h = l0 - -64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == 4 {
		goto p
	}
	r = 2
	Q = Fn9548(m, h, b+76, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		t = h
		u = r
		goto q
	}
r:
	if e != 3 {
		goto c
	}
	i = l0 + 80
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if S == 4 {
		goto s
	}
	s = 3
	U = Fn9548(m, i, b+72, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto c
	}
	t = i
	u = s
q:
	v = t
	w = u
	x = 0
	goto g
f:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	g = L
	goto d
p:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto r
s:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	goto c
i:
	D = 0
	Fn11869(m, D, 8905455, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 156
	Fn9533(m, 1, 8517878, b+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
j:
	Z = Fn2382(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn9533(m, 1, 8890938, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
n:
	Fn9533(m, 2, 9037970, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
o:
	Fn9533(m, 3, 9015220, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, U, b, V, r, s, W, k, t, X, u, Y, Z, aa, o, ab int32
	var ac, v, ad, ae, w, x, y, z, A, B, C, af, ag, ah, ai, aj int32
	var c, ak, al, D, am, an, ao, g, h, E, F, e, l, G, H, I int32
	var ap, J, aq, ar, p, K, L, N, as, O, at, au, i, d, av, aw int32
	var P, ax, Q, R, S, ay, q, az, f, aA, j, aB, T, aC int32
	n = 0
	U = m.G0
	b = U - 32
	m.G0 = b
	Fn2371(m, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(s-3) <= 4294967293 {
		goto j
	}
	k = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t != 6 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
h:
	if s == 1 {
		goto e
	}
	o = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 4 {
		goto l
	}
	v = 2
	ad = Fn9548(m, o, b+24, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto e
	}
	w = o
	x = v
	y = 9
m:
	z = w
	A = x
	B = y
	C = 0
n:
	Fn9525(m, B, A, 0, C, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	m.G0 = b + 32
	return
a:
	return
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ai = Fn2850(m, b+28, ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto o
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(c) <= 55295 {
		goto p
	}
	if uint32(c) <= 65535 {
		goto q
	}
	if 1114111 < uint32(c) {
		g = 3596
		goto d
	}
	if 919551 < uint32(c) {
		g = 13540
		goto d
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[17]))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+an<<1)+uint32(_consts[18]))))
	g = c&31 + ao<<2
d:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[18]))))
	if h&8 == 0 {
		goto r
	}
	E = int32(uint32(h)>>3) & 8190
	F = int32(*(*int16)(unsafe.Add(a, uint32(E)+uint32(_consts[19]))))
	if 0 <= F {
		goto g
	}
	if ak&7 == 0 {
		goto s
	}
	if c == 73 {
		goto t
	}
	if c != 304 {
		goto g
	}
	d = 105
b:
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if av != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto f
j:
	Fn9524(m, 1, 2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = n
	x = n
	y = 1
	goto m
k:
	if t == 4 {
		goto v
	}
	u = 1
	Y = Fn9555(m, k, b+20, b+16, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto h
	}
	z = k
	A = u
	B = 9
	C = 28
	goto n
v:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	goto h
l:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto f
c:
	d = i
	goto b
p:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[18]))))
	g = c&31 + al<<2
	goto d
q:
	if uint32(c) < 56320 {
		goto w
	}
	D = 0
x:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+D)+uint32(_consts[18]))))
	g = c&31 + am<<2
	goto d
w:
	D = 640
	goto x
r:
	if h&2 == 0 {
		i = c
		goto c
	}
	d = c + base.I32_extend16_s(h)>>7
	goto b
g:
	e = F & 65535
	if e&512 != 0 {
		i = c
		goto c
	}
	l = E + 24075186
	if e&16 != 0 {
		goto y
	}
	G = 0
z:
	if G == 0 {
		goto A
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[20]))))
	I = 0
	if e&256 == I {
		goto B
	}
	J = l + H<<2
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(J)+2)))
	p = aq<<16 | ar
C:
	if e&1024 != 0 {
		goto D
	}
	K = p
E:
	d = K + c
	goto b
s:
	if c == 73 {
		goto F
	}
	if c == 304 {
		i = c
		goto c
	}
	goto g
F:
	d = 105
	goto b
t:
	d = 305
	goto b
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(L)%32))^int64(int32(-1)))&e)+uint32(_consts[20]))))
	if e&256 == 0 {
		goto G
	}
	O = l + N<<2
	at = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	i = at<<16 | au
	goto c
H:
	if e&1 == 0 {
		i = c
		goto c
	}
	L = 0
	goto i
y:
	G = h & 2
	goto z
A:
	if e&2 == 0 {
		goto H
	}
	L = 1
	goto i
B:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(l+H<<1))))
	p = ap
	goto C
D:
	K = I - p
	goto E
G:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l+N<<1))))
	d = as
	goto b
u:
	if uint32(d) <= 127 {
		goto I
	}
	if uint32(d) <= 2047 {
		goto J
	}
	if uint32(d) <= 65535 {
		goto K
	}
	ax = int32(uint32(d)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ax)
	Q = b + 13
	R = int32(uint32(d)>>18) | -16
	S = 3
L:
	ay = int32(uint32(d)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(R)
	q = S
M:
	az = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+11+q))) = uint8(az)
	f = q + 1
N:
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(f+(b+11)))) = uint8(aA)
	j = Fn9459(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	T = j + 16
	if f != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(f+T))) = uint8(aC)
	goto f
I:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(d)
	f = 1
	goto N
J:
	aw = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aw)
	q = 1
	goto M
K:
	P = 12
	Q = b + P
	R = int32(uint32(d)>>(uint(P)%32)) | -32
	S = 2
	goto L
O:
	base.MemoryCopy(m, T, b+11, f)
	goto P
}
func Fn2981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, k, V, t, A, B, h, l, W, X, Y, n, C, D, Z int32
	var aa, o, ab, p, d, b, i, E, F, ac, G, ad, ae, H, u, q int32
	var I, v, J, af, K, ag, w, L, N, ah, ai, aj, ak, g, al, O int32
	var r, x, P, y, Q, am, an, ao, R, e, ap, S, z, T, U, aq int32
	var s, ar, j int32
	_ = Y
	f = 0
	c = (l1 + 3) & -4
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if V == f {
		goto f
	}
	t = k + 4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if A == 0 {
		goto d
	}
	B = f
	h = A
g:
	l = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if c == l {
		goto h
	}
	Y = base.B2i32(uint32(l) < uint32(c))
	if uint32(l) < uint32(c) {
		goto i
	}
	n = h
j:
	if uint32(l) < uint32(c) {
		goto k
	}
	C = 8
l:
	D = *(*int32)(unsafe.Add(a, uint32(h+C)))
	if D != 0 {
		B = n
		h = D
		goto g
	}
	if n == 0 {
		goto d
	}
	Z = Fn2956(m, k, n, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	o = Z
e:
	if o != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab + 1
		return o
	}
f:
	p = c + 4
	if p == 0 {
		j = f
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = i + p
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(E) <= uint32(F) {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac == -1 {
		j = f
		goto b
	}
	if i == 0 {
		goto n
	}
	K = (F - i) & -4
	if 5 <= uint32(K) {
		goto o
	}
p:
	g = Fn3531(m, 1, 20)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if g != 0 {
		goto q
	}
	e = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	if e == 0 {
		j = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap + 1
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = e
	T = S
	U = S + p
s:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = U
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	s = aq + T
t:
	if s == 0 {
		j = f
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	j = s + 4
b:
	return j
d:
	o = 0
	goto e
h:
	W = Fn2956(m, k, h, t)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		o = W
		goto e
	}
a:
	return 0
i:
	n = B
	goto j
k:
	C = 4
	goto l
m:
	z = b
	T = i
	U = E
	goto s
n:
	if d == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != 0 {
		goto u
	}
c:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	u = (c + 7) & -4
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(q) <= uint32(u^-1) {
		goto v
	}
	I = H
w:
	if uint32(q) < uint32(u) {
		goto x
	}
	v = q
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	J = Fn3529(m, v)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	s = J
	goto t
u:
	ad = Fn3532(m, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	goto c
v:
	I = q
	goto w
x:
	v = u + I
	goto y
o:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	w = 4
	L = K - w
	*(*int32)(unsafe.Add(a, uint32(ag+i))) = L
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2955(m, N, N+w, L, ah+ai+w)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	goto p
q:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = (c + 7) & -4
	if uint32(r) <= uint32(x^-1) {
		goto z
	}
	P = O
A:
	if uint32(r) < uint32(x) {
		goto B
	}
	y = r
C:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	Q = Fn3529(m, y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto D
	}
	an = Fn3532(m, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	R = an
E:
	e = R
	goto r
z:
	P = r
	goto A
B:
	y = P + x
	goto C
D:
	R = g
	goto E
}
func Fn3368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, n, w, x, o, y, z, A, h, B, C, D, p, E, F int32
	var c, G, H, I, J, K, L, N, q, O, P, Q, i, R, S, T int32
	var r, U, V, d, W, X, Y, s, j, k, t, g, Z, l, aa, b int32
	var ab int32
	var ac, e, ad, f int64
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch n - 45 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
		goto c
	case 17:
		goto f
	default:
	}
	if n != 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if J != 1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, K, L, 13)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = ad
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if O&16 == 0 {
		goto g
	}
	i = q
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i)+44)))
	if R&1 != 0 {
		goto i
	}
	r = i
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto k
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = Y
	b = l2
b:
	ab = m.G0
	m.G0 = ab + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(s) < uint32(j+1) {
		goto l
	}
	l = j
m:
	aa = 45
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2517
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l + 1
	b = l1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, w, l1, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = ac
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if y&16 == 0 {
		goto n
	}
	h = o
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if B&1 != 0 {
		goto p
	}
	p = h
q:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, p, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto r
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = I
	b = l1 + 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2518
	b = l1 + 1
	goto b
a:
	return 0
n:
	Fn3365(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = A
	goto o
p:
	Fn3366(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = D
	goto q
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if H == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
g:
	Fn3365(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = Q
	goto h
i:
	Fn3366(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = T
	goto j
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if X == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	t = s - k + 4097
	g = Fn3530(m, k, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	if g == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g + t
	l = g + (j - k)
	goto m
}
func Fn3720(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, x, e, n, i, y, j, o, p, q, f, g, h, z, A, r int32
	var b, c, B, C, D, E, s, d, t, u, v, k, w int32
	if uint32(l0) <= 1119 {
		e = l0<<1 + 22085152
		goto b
	}
	if l0 == 8254 {
		f = 65662
		goto a
	}
	if uint32(l0+-8192) <= 4351 {
		e = l0<<1 + 22071008
		goto b
	}
	if uint32(l0-19968) <= 20991 {
		e = l0<<1 + 22056160
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(l0) < uint32(l) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[22]))
	if uint32(x) <= uint32(l0) {
		goto e
	}
	e = (l0-l)<<1 + 22138080
b:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if n != 0 {
		j = n
		goto f
	}
i:
	if l0 <= 65292 {
		goto j
	}
	switch l0 - 65504 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	}
	if l0 != 65293 {
		goto n
	}
	return 8541
o:
	return 8514
g:
	return w + 11553
c:
	return k
a:
	g = 22138544
	h = 1
p:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if z == l0 {
		goto q
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(g+2))))
	if l0 == A {
		w = h
		goto g
	}
	r = h + 2
	if r != 95 {
		g = g + 4
		h = r
		goto p
	}
	b = 22139072
	c = 3
r:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if B != l0 {
		goto s
	}
	d = c - 3
d:
	t = 65535
	u = 94
	v = base.I32_div_u_s(d&t, u)
	k = (d - v*u + v<<8 + 31009) & t
	goto c
f:
	o = 65535
	p = j & o
	q = 32640
	if uint32((j+q)&o) <= uint32(q) {
		f = p
		goto a
	}
	k = p
	goto c
e:
	i = l0 - 57344
	if 1879 < uint32(i) {
		goto i
	}
	y = base.I32_div_u_s(i&65535, int32(94))
	j = y*162 + i + 32545
	goto f
h:
	f = 0
	goto a
t:
	if l0 == 8741 {
		goto o
	}
	goto h
j:
	if l0 == 0 {
		goto u
	}
	if l0 != 165 {
		goto t
	}
	f = 65628
	goto a
u:
	return l0
m:
	return 8780
l:
	return 8562
k:
	return 8561
n:
	if l0 != 65340 {
		goto h
	}
	return 8512
q:
	w = h - 1
	goto g
v:
	d = c - 1
	goto d
w:
	d = c - 2
	goto d
s:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if l0 == C {
		goto w
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	if l0 == D {
		goto v
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	if l0 == E {
		d = c
		goto d
	}
	s = c + 4
	if s != 379 {
		b = b + 8
		c = s
		goto r
	}
	k = f
	goto c
}
func Fn3725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, t, h, c, b, g, d, u, n, v, I, w, x, y, z, J int32
	var A, B, C, o, D, E, F, p, q, r, G, s, K, H, j, e int32
	var f, i, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = l + t
	if t == 0 {
		goto f
	}
	if l3 == 0 {
		goto f
	}
	c = l2
	b = l
j:
	g = b + 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch d - 14 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 13:
		goto m
	}
	if uint32((d-33)&255) <= 93 {
		goto n
	}
	if base.I32_extend8_s(d) < 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	H = K
o:
	if H != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	j = g
c:
	e = j
	f = c + 4
a:
	if uint32(h) <= uint32(e) {
		i = e
		k = f
		goto d
	}
	if uint32(f) < uint32(l2+l3<<2) {
		c = f
		b = e
		goto j
	}
	i = e
	k = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - i
	return (k - l2) >> 2
f:
	i = l
	k = l2
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = g
	f = c
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	e = g
	f = c
	goto a
m:
	if h-g <= 2 {
		goto p
	}
	x = b + 4
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if z != 36 {
		goto e
	}
	if y != 41 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if J != 67 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	e = x
	f = c
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	u = c + 4
	if uint32(h) <= uint32(g) {
		e = g
		f = u
		goto a
	}
	n = b + 2
	if uint32(n) < uint32(h) {
		goto q
	}
	v = n
r:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if I == 36 {
		goto s
	}
	w = n
t:
	e = w
	f = u
	goto a
q:
	v = b + 3
	goto r
s:
	w = v
	goto t
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	if z == 36 {
		goto u
	}
	A = b + 2
v:
	if y == 41 {
		goto w
	}
	B = A
x:
	j = B
	goto c
u:
	A = b + 3
	goto v
w:
	B = x
	goto x
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	j = g
	goto c
n:
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C != 1 {
		H = C
		goto o
	}
	if g == h {
		goto y
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 93 < uint32((o-33)&255) {
		s = -1
		goto h
	}
	if uint32(d) <= 70 {
		goto z
	}
	if d == 73 {
		goto b
	}
	if 125 < uint32(d) {
		goto b
	}
	p = -13414
	q = 22314288
	r = 188
i:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(q+d*r+o<<1+p))))
	if G != 0 {
		s = G
		goto h
	}
b:
	s = -1
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	j = b + 2
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = -1
	i = h
	k = c + 4
	goto d
z:
	D = -254
	E = 22287680
	F = 380
	if d != 34 {
		p = D
		q = E
		r = F
		goto i
	}
	if uint32(o) < 102 {
		p = D
		q = E
		r = F
		goto i
	}
	goto b
	goto b
}
func Fn4293(m *base.Module) {
	a := m.M
	var f, E, b, F, n, G, H, I, J, K, L, N, O, o, g, p int32
	var P, q, Q, r, s, t, c, R, h, u, S, T, U, v, V, w int32
	var W, x, y, i, X, Y, z, j, d, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, A, aj, ak, al, am, an, ao, k, e, B, C, ap, l int32
	var D, aq, ar, as, at, au, av, aw, ax int32
	_, _, _, _, _, _, _, _, _ = G, K, O, R, af, aj, an, au, aw
	f = 0
	E = m.G0
	b = E - 304
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if F == 1 {
		goto j
	}
k:
	m.G0 = b + 304
	return
j:
	n = 128
	base.MemoryFill(m, b+n, int32(255), n)
	G = Fn12083(m, 0, b+128, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	if I == 0 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if J&1 != 0 {
		goto c
	}
	K = 25639804
	L = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = L + 1
	N = 1
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(N)
	O = 25544136
	o = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, _consts[24])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	if g != 0 {
		goto l
	}
	r = f
	s = f
m:
	if o == 0 {
		e = f
		goto d
	}
	t = b + 288
	c = o
n:
	R = 25544080
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = 0
	S = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if S&4 != 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, _consts[28]))
	W = *(*int32)(unsafe.Add(a, _consts[29]))
	x = *(*int32)(unsafe.Add(a, uint32(w+(W|h)<<2)))
	if x == -1 {
		j = u
		goto b
	}
	y = x
p:
	i = y + w
	X = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if X != h {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if Y != 0 {
		goto e
	}
	d = i
f:
	if d == 0 {
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if Z == 4 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aa
	ab = Fn11253(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ab
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn4308(m, ad, c+8, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn10029(m, 0, d, b+256, 2, b+272)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn11796(m, b+256)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn11796(m, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = 25544144
	ak = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	*(*int32)(unsafe.Add(a, _consts[30])) = c
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	if al != 0 {
		e = A
		goto d
	}
	k = A
q:
	if k != 0 {
		c = k
		goto n
	}
	e = 0
d:
	if g == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[31]))
	if B != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[32])) = s
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	if C != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = g
h:
	if e != 0 {
		goto u
	}
	as = 0
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(as)
i:
	at = 0
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(at)
	au = 25639804
	av = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = av - 1
c:
	aw = Fn12083(m, 2, b, 0)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto k
	}
a:
	return
l:
	p = *(*int32)(unsafe.Add(a, _consts[31]))
	if p != 0 {
		goto v
	}
	q = f
w:
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	Q = *(*int32)(unsafe.Add(a, _consts[32]))
	r = q
	s = Q
	goto m
v:
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	q = P
	goto w
g:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = 25544144
	ao = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	*(*int32)(unsafe.Add(a, _consts[30])) = c
	k = am
	goto q
b:
	d = j
	goto f
o:
	T = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(h) < uint32(T) {
		goto x
	}
y:
	d = 0
	goto f
x:
	U = *(*int32)(unsafe.Add(a, _consts[28]))
	v = U + h<<4
	V = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if V != 0 {
		j = v
		goto b
	}
	goto y
z:
	j = u
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z != -1 {
		y = z
		goto p
	}
	goto z
r:
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	goto s
t:
	Fn9972(m, C, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
u:
	l = e
A:
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if D != 0 {
		l = D
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = l
	*(*int32)(unsafe.Add(a, _consts[24])) = e
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if aq != 1 {
		goto i
	}
	ar = 1
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(ar)
	goto i
}
func Fn4618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, d, f, n, r, s, t, u, Y, Z, v, aa, w, g, e, ab int32
	var x, ac, o, p, y, z, A, h, B, i, C, ad, D, E, F, G int32
	var ae, af, ag, j, ah, c, q, ai, H, I, aj, ak, al, am, an, J int32
	var ao, K, L, ap, N, O, aq, ar, as, P, b, at, Q, k, au, R int32
	var av, S, aw, ax, T, l, ay, U, az, V, aA, aB, W int32
	X = m.G0
	d = X - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f) <= 2 {
		goto i
	}
	Fn9524(m, 0, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = 0
	Fn9525(m, 1, j, j, j, j)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
e:
	if c != 0 {
		goto j
	}
	l = Fn27141(m, q)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if l == 0 {
		goto k
	}
	if l < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto c
i:
	if f != 0 {
		goto m
	}
	s = 0
n:
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	u = 0
	Fn8924(m, u, 8192, 8910371, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if t != 0 {
		goto o
	}
	v = 0
	Fn11869(m, v, 8479551, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto c
f:
	Fn9532(m, 1, 8933907, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto c
g:
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	g = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = *(*int32)(unsafe.Add(a, _consts[38]))
	if g != e {
		goto p
	}
	D = w
q:
	E = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if E != 0 {
		goto r
	}
	G = 0
	Fn11869(m, G, 8915501, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
s:
	if r&255 != 8 {
		goto f
	}
	goto g
m:
	n = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if f != 1 {
		goto s
	}
	if r&255 == 8 {
		goto g
	}
	s = n
	goto n
a:
	return
o:
	Z = *(*int32)(unsafe.Add(a, uint32(t-16)))
	c = s
	q = Z
	goto e
p:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ab&1 != 0 {
		goto t
	}
	A = g
u:
	h = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(h == e)
	if h == e {
		i = B
		goto d
	}
	if h != 0 {
		A = h
		goto u
	}
	i = B
d:
	C = i
v:
	if C == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	D = ad
	goto q
t:
	x = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if x == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)+288))
	o = ac
	p = x - 1
x:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = base.B2i32(y == e)
	if y == e {
		i = z
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto x
	}
	i = z
	goto d
w:
	C = 0
	goto v
r:
	if f == 2 {
		goto y
	}
	F = 0
z:
	c = F
	q = E
	goto e
y:
	F = l0 - -64
	goto z
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch ai - 4 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if K == 10 {
		goto C
	}
	N = c
	O = K
D:
	switch O&255 - 2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8, 9, 13, 15:
		goto M
	case 10:
		goto N
	case 11:
		goto O
	case 12:
		goto P
	case 14:
		goto Q
	case 16:
		goto R
	case 17:
		goto S
	default:
		P = 8710061
	}
T:
	b = P
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11871(m, 8677887, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
h:
	k = Fn27142(m, q, Q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if k == 0 {
		goto U
	}
	if k < 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto c
A:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= J {
		Q = J
		goto h
	}
	Fn11873(m, 8914128, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
B:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = H + 16
	aj = Fn27939(m, I, d+12, 10)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if al == I+am {
		Q = aj
		goto h
	}
	Fn11873(m, 8914128, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
R:
	P = 8704188
	goto T
F:
	b = 8779819
	goto b
E:
	b = 8799752
	goto b
M:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	b = 8493834
	goto b
Q:
	b = 8894789
	goto b
P:
	b = 8890053
	goto b
J:
	b = 8414624
	goto b
O:
	b = 8837936
	goto b
N:
	b = 8838188
	goto b
L:
	b = 8868385
	goto b
I:
	b = 8757634
	goto b
H:
	b = 8493975
	goto b
G:
	b = 8459706
	goto b
K:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	b = as + 16
	goto b
C:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	O = ap
	goto D
U:
	R = 0
	Fn8924(m, R, 2, 8491870, R)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
V:
	S = Fn11709(m, k)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	ax = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if ax&64 != 0 {
		goto W
	}
	T = 262
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	goto c
W:
	T = 6
	goto X
k:
	U = 0
	Fn8924(m, U, 2, 8491870, U)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
l:
	V = Fn11709(m, l)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	aB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aB&64 != 0 {
		goto Y
	}
	W = 262
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto c
Y:
	W = 6
	goto Z
}
func Fn4690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var au, k, b, av, J, aw, K, ax, L, N, s, ay, az, O, aA, aB int32
	var P, aC, Q, l, R, aD, n, d, S, t, g, u, i, T, v, U int32
	var V, o, p, W, X, aE, Y, c, aF, aG, Z, aa, w, aH, aI, ab int32
	var ac, x, y, z, ad, ae, af, A, ag, B, ah, aJ, q, ai, aj, r int32
	var C, ak, al, aK, aL, am, an, e, f, aM, ao, aN, D, E, aO, ap int32
	var aq, aP, F, G, aQ, ar, h, aR, H, aS, aT, as, j, at, aU, aV int32
	var aW, aX, aY, I int32
	_, _ = aK, aR
	au = m.G0
	k = au - 16
	m.G0 = k
	b = Fn9462(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	J = 0
	Fn11252(m, b, 64, J, J)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l1 != 1 {
		goto h
	}
	if K&255 != 47 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if ax != 0 {
		goto i
	}
e:
	aA = Fn9228(m, 22771068, b, 0, 8622652)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	I = aA
j:
	m.G0 = k + 16
	return I
b:
	return 0
c:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if P != 0 {
		goto n
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(b+32)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = aM & 4
	if ao == 0 {
		goto p
	}
	aq = 3
	if uint32(e) <= uint32(f) {
		j = aq
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = f
	G = aP + f<<4 + 8
q:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aQ != 0 {
		h = F
		goto f
	}
	ar = F + 1
	if e != ar {
		F = ar
		G = G + 16
		goto q
	}
	j = aq
d:
	at = j
r:
	if at != 3 {
		goto s
	}
	aX = Fn9228(m, 22771068, b, 0, 8622652)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	I = aX
	goto j
i:
	L = base.B2i32(K&255 == 47)
	N = l1 - L
	if uint32(N) < 5 {
		goto c
	}
	s = l0 + L
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s+4))))
	if ay^1634234414|(az^114) != 0 {
		goto c
	}
	if N == 5 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if O == 92 {
		goto e
	}
	if O != 47 {
		goto c
	}
	goto e
h:
	if l1 == 0 {
		goto c
	}
	goto i
n:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Q = l1 ^ -1
	l = aC + 20
	R = P * 24
t:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l-12))))
	if aD == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(d) <= uint32(l1) {
		goto u
	}
v:
	c = n + 16
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aF == 47 {
		goto w
	}
	x = 0
	if l1 == x {
		B = x
		goto k
	}
	y = c
	z = l0
	ad = l1
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ae == af {
		goto y
	}
	B = ae - af
k:
	if B != 0 {
		goto a
	}
	ah = l1 + c
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aJ != 47 {
		goto a
	}
	q = ah + 1
	ai = d + Q
	aj = Fn27941(m, q, 47, ai)
	a = m.M
	if aj == 0 {
		r = ai
		C = q
		goto l
	}
	r = aj + (l1 + (q + Q) ^ -1)
	C = q
l:
	if r == 0 {
		goto a
	}
	ak = r
	al = C
z:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	aK = Fn11292(m, b, al, ak, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
a:
	am = 24
	an = R - am
	if an != 0 {
		l = l + am
		R = an
		goto t
	}
	goto o
u:
	if d == 0 {
		goto a
	}
	if uint32(d) < uint32(l1) {
		goto a
	}
	if l1 == 0 {
		goto A
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if S == 0 {
		goto B
	}
	t = n + 17
	g = l0
	u = l1 - 1
	i = S
C:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if i != T {
		o = g
		p = i
		goto g
	}
	if T == 0 {
		o = g
		p = i
		goto g
	}
	if u == 0 {
		o = g
		p = i
		goto g
	}
	v = 1
	U = g + v
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if V != 0 {
		t = t + v
		g = U
		u = u - v
		i = V
		goto C
	}
	o = U
	p = 0
g:
	W = o
	X = p
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Y = X - aE
E:
	if Y == 0 {
		goto a
	}
	goto v
A:
	Y = 0
	goto E
B:
	W = l0
	X = 0
	goto D
w:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Z = base.B2i32(aG == 47)
	aa = d - Z
	if uint32(aa) < 5 {
		goto m
	}
	w = c + Z
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	if aH^1634234414|(aI^114) != 0 {
		goto m
	}
	if aa == 5 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+5)))
	if ab == 47 {
		goto a
	}
	if ab == 92 {
		goto a
	}
m:
	ac = Fn27941(m, c, 47, d)
	a = m.M
	if ac == 0 {
		ak = d
		al = c
		goto z
	}
	r = ac - c
	C = c
	goto l
y:
	A = 1
	ag = ad - A
	if ag != 0 {
		y = y + A
		z = z + A
		ad = ag
		goto x
	}
	B = x
	goto k
f:
	aR = base.B2i32(uint32(e) <= uint32(h))
	if uint32(e) <= uint32(h) {
		goto F
	}
	H = 2
G:
	if ao != 0 {
		j = H
		goto d
	}
	if uint32(e) <= uint32(h) {
		j = H
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+h*24)+20))
	if aT != 0 {
		goto H
	}
	as = 2
I:
	j = as
	goto d
p:
	if uint32(e) <= uint32(f) {
		h = f
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = f
	E = aN + f*24 + 8
J:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aO != 0 {
		h = D
		goto f
	}
	ap = D + 1
	if e != ap {
		D = ap
		E = E + 24
		goto J
	}
	at = 3
	goto r
F:
	H = 3
	goto G
H:
	as = 1
	goto I
s:
	Fn11338(m, b, 309, 3573, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = Fn9228(m, 22771068, b, 0, 8622652)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	I = aV
	goto j
}
func Fn5032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, s, Q, R, d int32
	var i, S, t, T, u, U, V, W, l, v, X, Y, Z, aa, g, ab int32
	var ac, w, x, n, e, o, h, y, p, z, A, j, k, B, C, ad int32
	var ae, af, q, ag, ah, ai, aj, ak, f, al, am, D, an, r, ao, E int32
	var ap int32
	_, _ = J, aj
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[39]))
	J = Fn9980(m, I, 8413189, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if P&2 != 0 {
		goto j
	}
	Fn5440(m, c, 0, 9027671, 5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if S&2 != 0 {
		goto k
	}
	X = Fn5446(m, b, i, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 <= X {
		goto d
	}
	Fn9438(m, i)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5545(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	s = 0
	Fn8924(m, s, 1, 9288477, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = Fn5458(m, b, c+12)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac == 6 {
		goto m
	}
	Fn9438(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
e:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if ah == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, _consts[39]))
	aj = Fn9980(m, ai, 9288296, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if al != 10 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t != 0 {
		goto p
	}
q:
	Fn11741(m, b+136, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = W
	v = V
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(T-u) {
		l = u
		v = t
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+v, i, d)
	goto t
m:
	w = 9027670
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if x == 0 {
		goto u
	}
	n = g + 1
	e = w
	o = 5
	h = x
v:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != y {
		j = e
		k = h
		goto c
	}
	if y == 0 {
		j = e
		k = h
		goto c
	}
	if o == 0 {
		j = e
		k = h
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		h = A
		goto v
	}
	j = z
	k = 0
c:
	B = j
	C = k
w:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9438(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if C-ad != 0 {
		goto e
	}
	Fn5546(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
u:
	B = w
	C = 0
	goto w
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
	goto b
}
func Fn5579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, u, g, aB, aC, aD, c, d, aE, aF, N, v, w, l, aG int32
	var O, i, P, e, aH, Q, R, n, S, x, y, aI, aJ, T, o, U int32
	var aK, z, V, W, X, Y, A, aL, Z, aM, aa, p, ab, B, C, aN int32
	var aO, ac, q, ad, aP, D, ae, af, ag, ah, E, aQ, ai, aR, aj, ak int32
	var F, al, G, H, aS, am, r, an, ao, I, aT, aU, J, ap, aq, K int32
	var aV, ar, aW, f, aX, aY, as, aZ, at, a0, au, L, a1, a2, av, a3 int32
	var a4, aw, ax, a5, a6, a7, a8, a9, ba, bb, bc, bd, ay, j, be, bf int32
	var bg, s, bh, h, bi, bj, k, bk, az, bl, bm, t int32
	aA = m.G0
	b = aA - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+108))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	c = u + aD
	d = Fn9485(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(aF)+108))
	v = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if v != 0 {
		goto f
	}
g:
	if u != 0 {
		goto h
	}
i:
	w = 0
	if c <= w {
		i = w
		goto e
	}
	l = w
j:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	if aG == 123 {
		i = l
		goto e
	}
	O = l + 1
	if c != O {
		l = O
		goto j
	}
k:
	if c <= 0 {
		goto l
	}
	R = 0
	if c != 1 {
		goto m
	}
	Y = d
	A = R
n:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = 8
	aM = int32(*(*uint16)(unsafe.Add(a, uint32((aL^int32(uint32(A&65280)>>(uint(Z)%32)))<<1)+uint32(_consts[40]))))
	f = aM ^ A<<(uint(Z)%32)
b:
	aX = Fn11410(m, 8739309, 27)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	av = 0
	a3 = Fn5471(m, av, av, b+44, 9028331, 8580241, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	aw = 1
	ax = a3
p:
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(aw)
	Fn9438(m, d)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a7 = Fn5927(m, g, base.I32_extend16_s(f&16383), a6, ax)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 0 <= a7 {
		goto q
	}
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = -1
d:
	m.G0 = b + 48
	return t
a:
	return 0
f:
	base.MemoryCopy(m, d, N+16, v)
	goto g
h:
	base.MemoryCopy(m, d+v, l1+16, u)
	goto i
s:
	if e <= 0 {
		goto t
	}
	aj = d + i
	ak = 0
	if e != 1 {
		goto u
	}
	aq = aj
	K = ak
v:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	ar = 8
	aW = int32(*(*uint16)(unsafe.Add(a, uint32((aV^int32(uint32(K&65280)>>(uint(ar)%32)))<<1)+uint32(_consts[40]))))
	f = aW ^ K<<(uint(ar)%32)
	goto b
c:
	if c <= 0 {
		goto w
	}
	aa = 0
	if c != 1 {
		goto x
	}
	ah = d
	E = aa
y:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = 8
	aR = int32(*(*uint16)(unsafe.Add(a, uint32((aQ^int32(uint32(E&65280)>>(uint(ai)%32)))<<1)+uint32(_consts[40]))))
	f = aR ^ E<<(uint(ai)%32)
	goto b
z:
	if i^-1+c == e {
		goto c
	}
	if e != 0 {
		goto s
	}
	goto c
e:
	if c == i {
		goto k
	}
	P = i + 1
	if c <= P {
		goto c
	}
	e = 0
A:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e+(d+P)))))
	if aH == 125 {
		goto z
	}
	Q = e + 1
	if i^-1+c != Q {
		e = Q
		goto A
	}
	goto c
l:
	f = 0
	goto b
m:
	n = d
	S = c & 2147483646
	x = R
B:
	y = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(n+y))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	T = 65280
	o = 8
	U = int32(*(*uint16)(unsafe.Add(a, uint32((aJ^int32(uint32(x&T)>>(uint(o)%32)))<<(uint(y)%32))+uint32(_consts[40]))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32((aI^int32(uint32((U^x<<(uint(o)%32))&T)>>(uint(o)%32)))<<(uint(y)%32))+uint32(_consts[40]))))
	z = aK ^ U<<(uint(o)%32)
	V = 2
	W = n + V
	X = S - V
	if X != 0 {
		n = W
		S = X
		x = z
		goto B
	}
	if c&1 == 0 {
		f = z
		goto b
	}
	Y = W
	A = z
	goto n
w:
	f = 0
	goto b
x:
	p = d
	ab = c & 2147483646
	B = aa
C:
	C = 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p+C))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ac = 65280
	q = 8
	ad = int32(*(*uint16)(unsafe.Add(a, uint32((aO^int32(uint32(B&ac)>>(uint(q)%32)))<<(uint(C)%32))+uint32(_consts[40]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32((aN^int32(uint32((ad^B<<(uint(q)%32))&ac)>>(uint(q)%32)))<<(uint(C)%32))+uint32(_consts[40]))))
	D = aP ^ ad<<(uint(q)%32)
	ae = 2
	af = p + ae
	ag = ab - ae
	if ag != 0 {
		p = af
		ab = ag
		B = D
		goto C
	}
	if c&1 == 0 {
		f = D
		goto b
	}
	ah = af
	E = D
	goto y
t:
	f = 0
	goto b
u:
	F = aj
	al = e & 2147483646
	G = ak
D:
	H = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F+H))))
	am = 65280
	r = 8
	an = int32(*(*uint16)(unsafe.Add(a, uint32((aS^int32(uint32(G&am)>>(uint(r)%32)))<<(uint(H)%32))+uint32(_consts[40]))))
	ao = 2
	I = F + ao
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((an^G<<(uint(r)%32))&am)>>(uint(r)%32))^aT)<<(uint(H)%32))+uint32(_consts[40]))))
	J = aU ^ an<<(uint(r)%32)
	ap = al - ao
	if ap != 0 {
		F = I
		al = ap
		G = J
		goto D
	}
	if e&1 == 0 {
		f = J
		goto b
	}
	aq = I
	K = J
	goto v
o:
	as = Fn11410(m, 8819475, 22)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if as <= 0 {
		goto E
	}
	au = as
F:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9013672
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	L = 0
	a1 = Fn5471(m, L, L, b+44, 9013271, 8876195, b+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	aw = L
	ax = a1
	goto p
E:
	at = 0
	Fn8924(m, at, 8, 8553716, at)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	au = 1440
	goto F
G:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ay = -1
	j = Fn5906(m, g, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if j == 0 {
		t = ay
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	if bf != 0 {
		goto H
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if s == 0 {
		goto I
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+96))
	if bj != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+36))) = h
		*(*int32)(unsafe.Add(a, uint32(b+40))) = s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	k = Fn9485(m, h&-8+24)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	az = k + 16
	if h != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(h+az))) = uint8(bl)
L:
	Fn5905(m, j, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	t = 0
	goto d
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	if a9 == 0 {
		goto G
	}
	goto r
H:
	Fn5905(m, j, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	t = ay
	goto d
I:
	bh = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bh
	goto L
J:
	base.MemoryCopy(m, az, s, h)
	goto K
}
func Fn6430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, av, b, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, t int32
	var aI, aJ, aK, aL, aM, aN, aO, G, aP, aQ, aR, k, aS, u, aT, aU int32
	var H, aV, g, I, aW, aX, v, w, aY, J, x, K, l, n, aZ, L int32
	var a0, a1, N, y, O, z, A, P, a2, a3, B, e, a4, a5, f, a6 int32
	var Q, C, a7, R, o, D, a8, S, a9, ba, T, p, U, bb, h, i int32
	var V, bc, E, W, X, bd, Y, be, Z, aa, ab, q, ac, r, ad, ae int32
	var af, ag, ah, ai, c, d, aj, ak, al, am, an, ao, ap, aq, j, bf int32
	var bg, bh, ar, bi, bj, as, s, bk, at, au, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv int64
	_, _, _, _, _, _ = aG, aI, aK, aM, aO, aW
	F = 0
	av = m.G0
	b = av - 48
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	ax = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(F)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	az = Fn9560(m, ay, 8993253, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == -1 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aB < 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if aE < 0 {
		goto k
	}
	aG = 25695164
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	t = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = t
	aI = 25695152
	aJ = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, _consts[3])) = t
	aK = 25695168
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, _consts[4])) = t
	aM = 25695172
	aN = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = 0
	aO = 25695160
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = 1
	aP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k = Fn12318(m, aP, aQ, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = aH
	*(*int32)(unsafe.Add(a, _consts[3])) = aJ
	*(*int32)(unsafe.Add(a, _consts[4])) = aL
	*(*int32)(unsafe.Add(a, _consts[5])) = aN
	*(*int32)(unsafe.Add(a, _consts[6])) = G
	if G == 0 {
		goto l
	}
m:
	if k == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		goto o
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aU == 2 {
		goto p
	}
q:
	B = 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = Fn9485(m, (a4-int32(uint32(a5^-1)>>30)&1)<<4+120)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Q = 72
	base.MemoryFill(m, f, int32(0), Q)
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = B
	C = f + Q
	Fn11593(m, C, e)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = R
	o = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if o == R {
		goto c
	}
	D = f + 104
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if a8&2 == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if S == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[44]))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+S)))
	T = ba
r:
	p = *(*int32)(unsafe.Add(a, uint32(T)))
	U = p + o<<4
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bb != 1 {
		goto s
	}
	ab = o & 3
	if ab != 0 {
		goto t
	}
	ah = D
	ai = p
u:
	if uint32((o-1)&268435455) < 3 {
		goto c
	}
	c = ah
	d = ai
v:
	bo = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bp
	aj = 24
	bq = *(*int64)(unsafe.Add(a, uint32(d+aj)))
	*(*int64)(unsafe.Add(a, uint32(c+aj))) = bq
	ak = 16
	br = *(*int64)(unsafe.Add(a, uint32(d+ak)))
	*(*int64)(unsafe.Add(a, uint32(c+ak))) = br
	al = 40
	bs = *(*int64)(unsafe.Add(a, uint32(d+al)))
	*(*int64)(unsafe.Add(a, uint32(c+al))) = bs
	am = 32
	bt = *(*int64)(unsafe.Add(a, uint32(d+am)))
	*(*int64)(unsafe.Add(a, uint32(c+am))) = bt
	an = 48
	bu = *(*int64)(unsafe.Add(a, uint32(d+an)))
	*(*int64)(unsafe.Add(a, uint32(c+an))) = bu
	ao = 56
	bv = *(*int64)(unsafe.Add(a, uint32(d+ao)))
	*(*int64)(unsafe.Add(a, uint32(c+ao))) = bv
	ap = -64
	aq = d - ap
	if aq != U {
		c = c - ap
		d = aq
		goto v
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bf != 0 {
		goto w
	}
	ar = 0
x:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ar
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bi
	Fn394(m, f, k)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if as == 0 {
		goto g
	}
	s = as
y:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bk == 1 {
		goto z
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if at != 0 {
		s = at
		goto y
	}
g:
	au = 0
A:
	Fn392(m, f, au, 0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = b + 48
	return
a:
	return
j:
	Fn9533(m, 1, 8750366, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
k:
	Fn9533(m, 4, 8750366, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[7])) = 1
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	aT = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT
	B = 0
	goto e
p:
	H = u + 44
	aV = *(*int32)(unsafe.Add(a, _consts[45]))
	g = *(*int32)(unsafe.Add(a, uint32(aV)+304))
	I = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if I == 0 {
		goto B
	}
	v = I
C:
	w = *(*int32)(unsafe.Add(a, uint32(H)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w+(aY|v)<<2)))
	if J == -1 {
		goto D
	}
	x = J + w
	K = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if K == g {
		z = x
		goto h
	}
	l = x
	n = K
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aZ != v {
		goto d
	}
	if n == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != a0 {
		goto d
	}
	a1 = Fn27942(m, n+16, g+16, L)
	a = m.M
	if a1 == 0 {
		z = l
		goto h
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N == -1 {
		goto F
	}
	y = N + w
	O = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if O != g {
		l = y
		n = O
		goto E
	}
	z = y
h:
	A = z
i:
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	a3 = *(*int32)(unsafe.Add(a, _consts[43]))
	if a2 != a3 {
		B = P
		goto e
	}
	goto q
B:
	aW = Fn11765(m, g)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = aX
	goto C
D:
	A = 0
	goto i
F:
	A = 0
	goto i
f:
	T = e + 32
	goto r
s:
	h = D
	i = p
G:
	V = 4
	bc = *(*int32)(unsafe.Add(a, uint32(i+V)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	W = 8
	X = *(*int32)(unsafe.Add(a, uint32(i+W)))
	*(*int32)(unsafe.Add(a, uint32(h+W))) = X
	*(*int32)(unsafe.Add(a, uint32(h+V))) = bc
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if X&65280 != 0 {
		goto H
	}
I:
	Y = 12
	be = *(*int32)(unsafe.Add(a, uint32(i+Y)))
	*(*int32)(unsafe.Add(a, uint32(h+Y))) = be
	Z = 16
	aa = i + Z
	if aa != U {
		h = h + Z
		i = aa
		goto G
	}
	goto c
H:
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bd + 1
	goto I
t:
	q = D
	ac = ab
	r = p
J:
	bm = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(q))) = bn
	ad = 16
	ae = q + ad
	af = r + ad
	ag = ac - 1
	if ag != 0 {
		q = ae
		ac = ag
		r = af
		goto J
	}
	ah = ae
	ai = af
	goto u
w:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bg&64 == 0 {
		goto K
	}
L:
	ar = j
	goto x
K:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bh + 1
	goto L
z:
	au = s
	goto A
}
func Fn6520(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, y, z, A, h, B, C int32
	var D, d, c, E, e, i, F, G, H, I, j, J, k, K, L, N int32
	var O, P, Q, R, S, T, U, l, V int32
	var n, f, o, g int64
	_, _, _ = C, P, T
	p = m.G0
	b = p - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	r = Fn9560(m, q, 8509542, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v != 16 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y != 16 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(h+57) <= 32 {
		goto g
	}
	d = h + 32
	c = Fn9485(m, d&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	i = b + 56
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if 4294967264 <= uint64(f) {
		goto c
	}
	if 4294967264 <= uint64(n) {
		goto c
	}
	j = base.I32_wrap_i64(f)
	J = *(*int32)(unsafe.Add(a, _consts[46]))
	k = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, e+j, 32, F, j, G, base.I32_wrap_i64(n), H, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
i:
	if k != 0 {
		goto j
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if base.B2i32(uint64(g) <= uint64(base.I64_extend_i32_u(d)))&base.B2i32(18446744069414584345 < uint64(g-4294967271)) == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	l = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l+e))) = uint8(V)
b:
	m.G0 = b + 80
	return
a:
	return
d:
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn6476(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, w, 3, 8749280, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, z, 4, 8746746, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, _consts[47]))
	C = Fn9980(m, B, 8424405, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
c:
	Fn27482(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if k != 0 {
		goto l
	}
	o = f + 32
m:
	*(*int64)(unsafe.Add(a, uint32(i))) = o
	goto i
l:
	o = 0
	goto m
j:
	Fn9438(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[47]))
	P = Fn9980(m, O, 8590594, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	Fn9438(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[47]))
	T = Fn9980(m, S, 8424405, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, y, z, A, h, B, C int32
	var D, d, c, E, e, i, F, G, H, I, j, J, k, K, L, N int32
	var O, P, Q, R, S, T, U, l, V int32
	var n, f, o, g int64
	_, _, _ = C, P, T
	p = m.G0
	b = p - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	r = Fn9560(m, q, 8509542, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if v != 32 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y != 32 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(h+57) <= 32 {
		goto g
	}
	d = h + 32
	c = Fn9485(m, d&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	i = b + 56
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if 4294967264 <= uint64(f) {
		goto c
	}
	if 4294967264 <= uint64(n) {
		goto c
	}
	j = base.I32_wrap_i64(f)
	J = *(*int32)(unsafe.Add(a, _consts[48]))
	k = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, e, e+j, 32, F, j, G, base.I32_wrap_i64(n), H, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
i:
	if k != 0 {
		goto j
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if base.B2i32(uint64(g) <= uint64(base.I64_extend_i32_u(d)))&base.B2i32(18446744069414584345 < uint64(g-4294967271)) == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	l = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l+e))) = uint8(V)
b:
	m.G0 = b + 80
	return
a:
	return
d:
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn6476(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, w, 3, 8749479, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, z, 4, 8747140, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, _consts[47]))
	C = Fn9980(m, B, 8424405, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
c:
	Fn27482(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if k != 0 {
		goto l
	}
	o = f + 32
m:
	*(*int64)(unsafe.Add(a, uint32(i))) = o
	goto i
l:
	o = 0
	goto m
j:
	Fn9438(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[47]))
	P = Fn9980(m, O, 8590594, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	Fn9438(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[47]))
	T = Fn9980(m, S, 8424405, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, F, G, q, r, s, H, d, I, J, K, L, N, t, O, P int32
	var b, h, j, k, u, v, i, Q, w, R, S, T, x, U, V, e int32
	var y, z, W, X, Y, A, l, f, g, n, Z, B, aa, C, ab, D int32
	var c, o, E, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au int64
	p = 0
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < p {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		o = -1
		goto b
	}
	r = 1
	s = int32(uint32(q-r) >> (uint(r) % 32))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H | 2
	if l1 != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[K].(func(*base.Module, int32))(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = N - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = t
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = O + P*t
	if s == 0 {
		goto g
	}
	h = p
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 1
	v = h << (uint(u) % 32)
	i = v | u
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != Q {
		goto i
	}
	e = i
	y = j
	z = k
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, b, z+e*y, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 <= X {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = A + l*e
	g = A + l*h
	if l == 32 {
		goto l
	}
	an = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ao
m:
	if uint32(e) < uint32(s) {
		h = e
		goto h
	}
	n = e
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = Z & -3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	if aa != 0 {
		goto n
	}
o:
	C = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = ab + D*n
	if c == b {
		o = C
		goto b
	}
	if D == 32 {
		goto p
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	o = C
b:
	E = o
q:
	ac = m.G0
	m.G0 = ac + 32
	return E
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I != 32 {
		ah = *(*int64)(unsafe.Add(a, uint32(d)+8))
		*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(d)))
		*(*int64)(unsafe.Add(a, uint32(l1))) = ai
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ag
	goto c
a:
	return 0
g:
	n = 0
	goto d
i:
	w = v + 2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, k+j*w, k+i*j, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if 0 < S {
		goto r
	}
	x = i
s:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = x
	y = V
	z = U
	goto j
r:
	x = w
	goto s
k:
	n = h
	goto d
l:
	aj = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = am
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B | 1
	goto o
p:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = as
	E = 0
	goto q
}
func Fn7029(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, F, G, H, b, I, p, J, e, K, c, q, L, N, O, d int32
	var P, i, Q, R, S, T, U, r, V, W, f, X, j, Y, s, Z int32
	var k, t, aa, u, ab, ac, ad, ae, v, af, w, g, ag, x, ah, y int32
	var l, ai, aj, ak, al, am, z, an, ao, h, ap, n, aq, A, ar, o int32
	var B, as, C, at, au, av, aw, D, ax int32
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if I == -1 {
		goto i
	}
	e = b - 120
	Fn6971(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = b - 96
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+64))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	m.T0[N].(func(*base.Module, int32))(m, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = b - 56
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+64))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto d
	}
	Fn6971(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(r)+64))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	f = m.T0[W].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b-80))) = s
	*(*int32)(unsafe.Add(a, uint32(b-84))) = Y
	*(*int32)(unsafe.Add(a, uint32(b-88))) = j
	if s&65280 == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Z + 1
e:
	k = b - 72
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = *(*int32)(unsafe.Add(a, uint32(t)+64))
	u = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if u != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	v = 4
k:
	*(*int32)(unsafe.Add(a, uint32(b+-64))) = v
c:
	ax = m.G0
	m.G0 = ax + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9523(m)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto c
	}
a:
	return
i:
	p = 0
	Fn11869(m, p, 8922423, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
b:
	goto c
d:
	Fn6971(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == w {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+64))
	x = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if x != 0 {
		goto l
	}
	l = g
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto b
	}
	Fn6971(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(z)+64))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+8))
	h = m.T0[ao].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if h == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b-80))) = A
	*(*int32)(unsafe.Add(a, uint32(b-84))) = aq
	*(*int32)(unsafe.Add(a, uint32(b-88))) = n
	if A&65280 == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ar + 1
f:
	o = b - 72
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(B)+64))
	C = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if C != 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	D = 4
o:
	*(*int32)(unsafe.Add(a, uint32(b+-64))) = D
	goto b
j:
	m.T0[u].(func(*base.Module, int32, int32))(m, t, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	if ac == 0 {
		goto b
	}
	Fn11796(m, k)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	v = 0
	goto k
l:
	m.T0[x].(func(*base.Module, int32))(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 0 {
		goto b
	}
	l = y
	goto m
n:
	m.T0[C].(func(*base.Module, int32, int32))(m, B, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	if au == 0 {
		goto b
	}
	Fn11796(m, o)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	D = 0
	goto o
}
func Fn7260(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, k, y, d, z, l, A, B, n, C, D, g, o, p, E int32
	var F, h, G, q, H, e, I, r, J, K, f, s, t, L, N, O int32
	var P, Q, R, S, c, u, T, U, i, j, V, v, W, w int32
	var X, Y, Z int64
	_ = P
	x = m.G0
	b = x - 112
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if k&-2 != 2 {
		goto e
	}
	l = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A != 7 {
		goto f
	}
	n = l0 - -64
	C = Fn9627(m, n, b+32, b+12, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto g
	}
	Fn9622(m, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k != 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if I == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 80
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = K
	s = r
i:
	t = f + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	P = Fn10030(m, b+32, b+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn11796(m, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch S {
	case 0:
		goto j
	default:
	case 10:
		goto k
	}
c:
	w = s - 1
	if w != 0 {
		f = f + (J<<1&8 ^ 24)
		s = w
		goto i
	}
b:
	m.G0 = b + 112
	return
e:
	Fn9524(m, 2, 3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto b
	}
a:
	return
f:
	Fn9525(m, 9, 1, 0, 6, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g != 0 {
		goto l
	}
	o = 9
m:
	if g != 0 {
		goto n
	}
	p = 12
o:
	Fn9525(m, o, 2, g, p, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	o = 2
	goto m
n:
	p = 0
	goto o
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if q&65280 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
k:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u - 1
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	v = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if v&65280 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	goto c
p:
	Z = *(*int64)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l1))) = Z
	Fn9481(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, ak, l, al, N, am, O, P, an, Q, ao, s, t, u, v, ap int32
	var n, w, o, aq, ar, as, at, R, au, av, d, e, S, T, x, aw int32
	var ax, U, f, y, ay, az, aA, aB, aC, aD, V, aE, g, h, W, z int32
	var p, aF, A, B, i, X, C, Y, D, Z, E, aa, ab, ac, F, aG int32
	var ad, G, ae, af, q, aH, c, aI, aJ, aK, aL, aM, k, aN, aO, ag int32
	var aP, b, aQ, j, H, aR, I, aS, ah, aT, J, K, ai, r, aj int32
	L = 0
	ak = m.G0
	l = ak - 16
	m.G0 = l
	al = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if al != 2 {
		goto j
	}
	O = 6
	P = 9
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if an != 7 {
		goto k
	}
	Q = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao == 7 {
		goto l
	}
	s = Q
	t = P
	u = O
	v = 2
g:
	Fn9525(m, t, v, 0, u, s)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	m.G0 = l + 16
	return
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(a, uint32(n)+24))
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if w != aq {
		goto m
	}
	if w == 0 {
		goto n
	}
	as = Fn11256(m, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	R = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if R == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)+8))
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	d = 0
	e = av
	S = R
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if T == 0 {
		r = d
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(x) <= uint32(d) {
		r = d
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	U = ax<<1&8 ^ 24
	f = aw + d*U
	y = d
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ay != 0 {
		goto q
	}
	ai = y + 1
	if x != ai {
		f = f + U
		y = ai
		goto p
	}
	r = x
f:
	aj = S - 1
	if aj != 0 {
		d = r
		e = e + (au<<1&8 ^ 24)
		S = aj
		goto o
	}
	goto c
j:
	N = 2
	Fn9524(m, N, N)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		s = L
		t = 1
		u = L
		v = 0
		goto g
	}
a:
	return
k:
	s = l0 + 48
	t = P
	u = O
	v = 1
	goto g
m:
	Fn9533(m, 1, 8504863, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto c
q:
	switch T - 4 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	V = Fn11646(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	g = V
	h = V
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < z {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if z <= 47 {
		goto u
	}
v:
	A = h + 16
	B = l + 12
	i = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = base.B2i32(X == 45)
	Y = A + C
	D = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	if base.B2i32(D == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		c = i
		goto b
	}
	Z = p - C
	if 10 < Z {
		c = i
		goto b
	}
	if base.B2i32(Z == 10)&base.B2i32(51 <= D) != 0 {
		c = i
		goto b
	}
	E = D - 48
	*(*int32)(unsafe.Add(a, uint32(B))) = E
	if X == 45 {
		goto w
	}
	aa = 1
x:
	if p != aa {
		goto y
	}
	q = E
z:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aH == 45 {
		goto A
	}
	if q < 0 {
		c = i
		goto b
	}
B:
	c = 1
b:
	if c == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aJ = Fn11302(m, W, aI, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	k = aJ
C:
	if g == 0 {
		b = k
		goto e
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aN&64 != 0 {
		b = k
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = aO - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		b = k
		goto e
	}
	Fn9438(m, g)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	b = k
e:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aQ == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aR != 10 {
		goto D
	}
	if H != 1 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if ah&65280 == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	J = aT
	K = I
i:
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
h:
	r = y + 1
	goto f
s:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 0
	h = aD
	goto t
r:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	aB = Fn11302(m, az, aA, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b = aB
	goto e
d:
	aL = Fn11285(m, W, h, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	k = aL
	goto C
u:
	if z != 45 {
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((aF-58)&255) < 246 {
		goto d
	}
	goto v
w:
	aa = 2
	goto x
y:
	ab = C ^ -1 + p
	ac = E
	F = Y + 1
F:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ad = (aG - 48) & 255
	if 9 < uint32(ad) {
		c = i
		goto b
	}
	G = ac*10 + ad
	*(*int32)(unsafe.Add(a, uint32(B))) = G
	ae = 1
	af = ab - ae
	if af != 0 {
		ab = af
		ac = G
		F = F + ae
		goto F
	}
	q = G
	goto z
A:
	if q-1 < 0 {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0 - q
	goto B
D:
	J = H
	K = j
	goto i
E:
	J = H
	K = j
	goto i
}
func Fn7306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, S, f, n, v, T, q, U, V, w, x, W, d, r, X, Y int32
	var y, Z, aa, o, z, A, B, ab, C, p, ac, ad, g, D, s, E int32
	var F, G, ae, i, j, k, H, I, J, K, af, ag, e, c, l, ah int32
	var t, L, ai, aj, ak, N, O, u, al, am, an, ao, ap, aq, ar, P int32
	var as, at, h, Q, R int32
	_ = ap
	b = 0
	S = m.G0
	f = S - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-5) <= 4294967291 {
		goto i
	}
	q = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto j
	}
	w = 1
	x = Fn9542(m, q, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x != 0 {
		d = x
		goto g
	}
	i = q
	j = w
	k = 4
d:
	H = 9
	I = i
	J = k
	K = j
k:
	Fn9525(m, H, K, 0, J, I)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
l:
	m.G0 = f + 16
	return
b:
	l = -1
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch ah - 1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	default:
	}
	Fn8920(m, d+16, 5)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	h = 0
c:
	Q = h
q:
	if Q != 0 {
		goto r
	}
	R = 3
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R
	goto l
t:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	e = ag
	c = g
	goto b
i:
	v = 1
	Fn9524(m, v, 4)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		H = v
		I = b
		J = 0
		K = b
		goto k
	}
a:
	return
g:
	if n == 1 {
		e = b
		c = b
		goto b
	}
	r = l0 - -64
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if X == 4 {
		goto u
	}
	y = 2
	Z = Fn9548(m, r, f+12, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto h
	}
	i = r
	j = y
	k = 0
	goto d
j:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	d = V
	goto g
h:
	if uint32(n) < 3 {
		e = b
		c = b
		goto b
	}
	o = l0 + 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z != 6 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if C == 0 {
		g = b
		goto f
	}
	p = C
w:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ad = Fn27955(m, p+16)
	a = m.M
	if ac == ad {
		g = p
		goto f
	}
	i = o
	j = 3
	k = 17
	goto d
u:
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Y
	goto h
f:
	D = 0
	if n != 4 {
		e = D
		c = g
		goto b
	}
	s = l0 + 96
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if E == 6 {
		goto t
	}
	if E == 1 {
		e = D
		c = g
		goto b
	}
	F = 4
	G = Fn9542(m, s, F)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if G != 0 {
		e = G
		c = g
		goto b
	}
	i = s
	j = F
	k = 5
	goto d
v:
	if z == 1 {
		g = b
		goto f
	}
	A = 3
	B = Fn9542(m, o, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if B != 0 {
		p = B
		goto w
	}
	i = o
	j = A
	k = 17
	goto d
p:
	P = *(*int32)(unsafe.Add(a, _consts[49]))
	if P == 0 {
		h = l
		goto c
	}
	m.T0[P].(func(*base.Module, int32, int32))(m, d+16, -1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto e
o:
	if c != 0 {
		goto x
	}
	N = 0
y:
	O = 0
	u = Fn9264(m, N, 9004428, 8, O, O)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if u == 0 {
		h = l
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = Fn9240(m, u, d+16, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn9230(m, u, 3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if an == ar {
		goto e
	}
	h = l
	goto c
n:
	Fn11873(m, 8761243, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Q = -1
	goto q
m:
	if c == 0 {
		h = l
		goto c
	}
	t = 16
	if e != 0 {
		goto z
	}
	L = 0
A:
	ai = Fn7672(m, c+t, 8848148, d+t, L, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto e
	}
	h = l
	goto c
z:
	L = e + t
	goto A
x:
	N = c + 16
	goto y
r:
	R = 2
	goto s
}
func Fn7783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, K, b, f, q, L, r, N, O, g, P, Q, R, S, s, t int32
	var u, v, w, c, h, x, y, z, T, U, V, A, B, C, i, W int32
	var X, D, Y, Z, E, F, G, j, k, l, n, aa, ab, ac, ad, ae int32
	var d, e, af, ag, ah, ai, H, aj, ak, al, am, o, an, ao, I, ap int32
	var J, aq int32
	p = 0
	K = m.G0
	b = K - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-4) <= 4294967292 {
		goto k
	}
	r = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 9 {
		goto l
	}
m:
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	if s != 0 {
		goto n
	}
	t = 14
o:
	u = 1
	if s != 0 {
		goto p
	}
	v = 9
q:
	j = v
	k = r
	l = u
	n = t
e:
	Fn9525(m, j, l, 0, n, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
f:
	Fn9208(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ae < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if e < 0 {
		goto g
	}
	if d <= e {
		goto g
	}
	af = Fn9248(m, c, d-e, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = af
r:
	if H == 0 {
		goto c
	}
	Fn9211(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	Fn8924(m, 0, 2, 8700697, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -2 < ab {
		goto f
	}
	Fn9533(m, 2, 9205471, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	goto f
d:
	if C == 0 {
		goto s
	}
	goto h
i:
	j = E
	k = F
	l = G
	n = 0
	goto e
k:
	q = 1
	Fn9524(m, q, 3)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		E = q
		F = p
		G = p
		goto i
	}
a:
	return
j:
	w = 1
	c = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if f == w {
		goto h
	}
	h = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 4 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	A = 0
	B = V
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	C = A
v:
	if f != 3 {
		goto d
	}
	i = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 4 {
		goto w
	}
	D = 3
	Y = Fn9548(m, i, b+8, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto d
	}
	E = 9
	F = i
	G = D
	goto i
l:
	O = *(*int32)(unsafe.Add(a, _consts[50]))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if O == P {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, _consts[51]))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if Q == R {
		goto j
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	t = 0
	goto o
p:
	v = u
	goto q
x:
	C = 0
	goto v
t:
	y = 1
	if x == y {
		A = w
		B = 0
		goto u
	}
	z = 2
	T = Fn9548(m, h, b+12, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto x
	}
	j = 9
	k = h
	l = z
	n = y
	goto e
w:
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	goto d
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn9252(m, c, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if o != 0 {
		goto y
	}
	ap = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ap
	J = 6
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	Fn9211(m, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
g:
	if e <= d {
		goto c
	}
	ah = Fn9248(m, c, d, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = ah
	goto r
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if ao&64 != 0 {
		goto A
	}
	I = 262
B:
	J = I
	goto z
A:
	I = 6
	goto B
}
func Fn7866(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ay, b, s, az, y, aA, aB, aC, U, aD, V, W, aE, aF, t, u int32
	var v, aG, z, aH, aI, aJ, X, aK, Y, aL, aM, A, o, Z, j, p int32
	var h, c, aN, aO, w, B, aa, ab, ac, aP, ad, aQ, C, q, aR, D int32
	var E, F, ae, af, ag, G, ah, H, ai, I, aS, d, aj, e, J, f int32
	var ak, al, am, k, K, x, aT, l, an, aU, aV, ao, aW, ap, L, N int32
	var O, P, aq, aX, Q, ar, R, i, r, aY, aZ, as, at, a0, a1, au int32
	var n, g, av, S, aw, ax, a2, T, a3 int32
	ay = m.G0
	b = ay - 32
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if az == 6 {
		t = l1
		u = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	if y&65280 != 0 {
		goto i
	}
	U = y
j:
	if U&255 == 6 {
		goto k
	}
	V = b + 16
	W = Fn9554(m, V, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if W != 0 {
		t = V
		u = W
		goto d
	}
	Fn9530(m, 1, 4, b+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aw = b + 16
	ax = l2
l:
	Fn11796(m, aw)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	T = ax
m:
	if T == b {
		goto n
	}
f:
	m.G0 = b + 32
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aG == 6 {
		A = l2
		o = v
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	if z&65280 != 0 {
		goto o
	}
	X = z
p:
	if X&255 == 6 {
		goto q
	}
	Y = Fn9554(m, b, 2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if Y != 0 {
		A = b
		o = Y
		goto e
	}
	Fn9530(m, 2, 4, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	S = b
r:
	if t != b+16 {
		T = S
		goto m
	}
	aw = t
	ax = S
	goto l
i:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	U = aC
	goto j
k:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = b + 16
	u = aD
	goto d
b:
	return
e:
	Z = 16
	j = o + Z
	p = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = u + Z
	c = *(*int32)(unsafe.Add(a, uint32(o)+12))
	switch c {
	case 0:
		g = h
		goto a
	case 1:
		goto s
	default:
	}
	w = 0
	if uint32(p) < uint32(c) {
		g = w
		goto a
	}
	B = h + p
	if base.B2i32(1023 < uint32(p))&base.B2i32(9 <= uint32(c)) == 0 {
		goto t
	}
	I = 0
	aS = m.G0
	d = aS - 1024
	m.G0 = d
	aj = c - 1
	if uint32(B-h) <= uint32(aj) {
		goto u
	}
	e = c + 1
	J = -1024
v:
	f = d + J
	*(*int32)(unsafe.Add(a, uint32(f+1052))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1048))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1044))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1040))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1036))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1032))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1028))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1024))) = e
	ak = J + 32
	if ak != 0 {
		J = ak
		goto v
	}
	al = 3
	am = c & al
	if uint32(al) <= uint32(aj) {
		goto w
	}
	N = I
x:
	O = c - N
	P = j + N
	aq = am
y:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*int32)(unsafe.Add(a, uint32(d+aX<<2))) = O
	Q = 1
	ar = aq - Q
	if ar != 0 {
		O = O - Q
		P = P + Q
		aq = ar
		goto y
	}
z:
	R = B - c
	if uint32(R) < uint32(h) {
		goto A
	}
	i = h
B:
	r = 0
C:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j+r))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+r))))
	if aY != aZ {
		goto D
	}
	as = r + 1
	if c != as {
		r = as
		goto C
	}
	n = i
c:
	m.G0 = d + 1024
	g = n
a:
	if g != 0 {
		goto E
	}
	av = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = av
	S = A
	goto r
o:
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aI + 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	X = aJ
	goto p
q:
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	A = b
	o = aK
	goto e
s:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	aO = Fn27941(m, h, aN, p)
	a = m.M
	g = aO
	goto a
t:
	if p-c < 0 {
		g = w
		goto a
	}
	aa = c - 2
	ab = B - c
	ac = 1
	aP = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	ad = c - ac
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+ad))))
	C = h
G:
	q = Fn27941(m, C, aP, ab+ac-C)
	a = m.M
	if q == 0 {
		g = w
		goto a
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q+ad))))
	if aQ != aR {
		goto g
	}
	D = 0
	if aa == D {
		H = D
		goto h
	}
	E = o + 17
	F = q + 1
	ae = aa
H:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if af == ag {
		goto I
	}
	H = af - ag
h:
	if H != 0 {
		goto g
	}
	g = q
	goto a
J:
	g = w
	goto a
g:
	ai = q + 1
	if uint32(ai) <= uint32(ab) {
		C = ai
		goto G
	}
	goto J
I:
	G = 1
	ah = ae - G
	if ah != 0 {
		E = E + G
		F = F + G
		ae = ah
		goto H
	}
	H = D
	goto h
u:
	n = I
	goto c
w:
	k = c
	K = I
K:
	x = j + K
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	l = 2
	*(*int32)(unsafe.Add(a, uint32(d+aT<<(uint(l)%32)))) = k
	an = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(x+an))))
	*(*int32)(unsafe.Add(a, uint32(d+aU<<(uint(l)%32)))) = k - an
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x+l))))
	*(*int32)(unsafe.Add(a, uint32(d+aV<<(uint(l)%32)))) = k - l
	ao = 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x+ao))))
	*(*int32)(unsafe.Add(a, uint32(d+aW<<(uint(l)%32)))) = k - ao
	ap = 4
	L = K + ap
	if c&-4 != L {
		k = k - ap
		K = L
		goto K
	}
	if am == 0 {
		goto z
	}
	N = L
	goto x
A:
	n = 0
	goto c
L:
	n = at
	goto c
D:
	if c == r {
		goto M
	}
	at = 0
	if i == R {
		n = at
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(i+c))))
	a1 = *(*int32)(unsafe.Add(a, uint32(d+a0<<2)))
	au = i + a1
	if uint32(au) <= uint32(R) {
		i = au
		goto B
	}
	goto L
M:
	n = i
	goto c
E:
	av = 3
	goto F
n:
	Fn11796(m, T)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn7897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, f, L, o, N, O, P, t, Q, u, v, R, S, g, h int32
	var i, T, p, U, V, W, w, X, x, y, Y, Z, c, j, k, aa int32
	var q, ab, ac, ad, z, ae, A, af, ag, l, n, ah, ai, B, C, D int32
	var E, F, aj, ak, G, d, e, H, I, J, al, r, s, am, an int32
	K = m.G0
	b = K - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if L == 6 {
		g = l1
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	if o&65280 != 0 {
		goto g
	}
	t = o
h:
	if t&255 == 6 {
		goto i
	}
	u = b + 32
	v = Fn9554(m, u, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if v != 0 {
		g = u
		h = v
		goto b
	}
	Fn9530(m, 1, 4, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	H = b + 32
	I = l2
	J = l3
j:
	Fn11796(m, H)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	r = I
	s = J
k:
	if b+16 == r {
		goto l
	}
m:
	if s == b {
		goto n
	}
f:
	m.G0 = b + 48
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if T == 6 {
		c = l2
		j = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	if p&65280 != 0 {
		goto o
	}
	w = p
p:
	if w&255 == 6 {
		goto q
	}
	x = b + 16
	y = Fn9554(m, x, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if y != 0 {
		c = x
		j = y
		goto c
	}
	Fn9530(m, 2, 4, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = b + 16
	e = l3
d:
	if g != b+32 {
		r = d
		s = e
		goto k
	}
	H = g
	I = d
	J = e
	goto j
g:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	t = P
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	g = b + 32
	h = Q
	goto b
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if aa == 6 {
		l = l3
		n = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if q&65280 != 0 {
		goto r
	}
	z = q
s:
	if z&255 == 6 {
		goto t
	}
	A = Fn9554(m, b, 3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if A != 0 {
		l = b
		n = A
		goto e
	}
	Fn9530(m, 3, 4, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = c
	e = b
	goto d
o:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	w = W
	goto p
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = b + 16
	j = X
	goto c
e:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ah == 0 {
		goto u
	}
	B = 16
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(C) < uint32(D) {
		goto v
	}
	E = D
w:
	F = Fn7892(m, h, j+B, n+B, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	ak = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ak&64 != 0 {
		goto x
	}
	G = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	d = c
	e = l
	goto d
r:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	z = ad
	goto s
t:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	l = b
	n = ae
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	ai = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	d = c
	e = l
	goto d
v:
	E = C
	goto w
x:
	G = 6
	goto y
l:
	Fn11796(m, r)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto m
n:
	Fn11796(m, s)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn8029(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, o, p, E, q, r, s, t, F, u, k, v, G, j, H int32
	var I, l, J, K, d, L, N, w, O, n, P, c, e, Q, R, S int32
	var g, T, U, h, V, x, y, z, A, W, X, Y, f, Z, B, aa int32
	var ab, ac, i, ad, ae, C, af int32
	_ = ab
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto f
	}
	if o == 1 {
		j = 0
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if q == 3 {
		j = 1
		goto c
	}
	r = 2
	if q == r {
		goto g
	}
	s = l0 - -64
	t = Fn9545(m, s, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if t != 2 {
		goto h
	}
	u = 9
	k = r
	v = s
i:
	Fn9525(m, u, k, 0, k, v)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	H = Fn8028(m, l0+48, 1, b+8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 0 {
		goto j
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == -1 {
		goto l
	}
	if j != 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = Fn8985(m, d+16, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ad&64 != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	C = ae - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto a
	}
	Fn9438(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
h:
	j = base.B2i32(t != 0)
	goto c
g:
	j = 0
	goto c
f:
	p = 1
	Fn9524(m, p, 2)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		u = p
		k = 0
		v = 0
		goto i
	}
b:
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l+J)+16)) = uint8(K)
	goto k
l:
	if d == 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if L&64 != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	w = N - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto a
m:
	if d != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, _consts[42]))
	f = Y
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z&64 != 0 {
		goto o
	}
	B = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	goto a
n:
	n = 0
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(d+P)+16)) = uint8(n)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == n {
		f = n
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(Q) <= uint32(e) {
		goto q
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if R&64 != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != 1 {
		goto e
	}
	g = Fn9490(m, c, 1, e, 24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U & -513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = g
	goto d
q:
	f = c
	goto d
e:
	h = Fn9485(m, e&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(x) {
		goto r
	}
	y = x
s:
	z = y + 1
	if z != 0 {
		goto t
	}
u:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if W&64 == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	f = h
	goto d
r:
	y = e
	goto s
t:
	A = 16
	base.MemoryCopy(m, h+A, c+A, z)
	goto u
v:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = X - 1
	goto w
o:
	B = 6
	goto p
}
func Fn8048(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, O, d, P, Q, k, l, R, n, e, S, T, o, p, U int32
	var q, r, f, g, h, s, t, u, V, v, w, W, X, Y, x, Z int32
	var aa, b, c, ab, ac, ad, y, ae, af, z, ag, A, ah, ai, B, aj int32
	var ak, C, al, am, an, D, ao, E, F, G, H, I, J, K, L, N int32
	var ap int32
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto l
	}
	d = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 6 {
		goto m
	}
	k = 1
	l = Fn9542(m, d, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l == 0 {
		E = d
		F = k
		goto c
	}
	n = l
n:
	e = l0 - -64
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if S == 6 {
		goto o
	}
	o = 2
	p = Fn9542(m, e, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if p == 0 {
		E = e
		F = o
		goto c
	}
	q = p
p:
	r = 16
	f = n + r
	g = q + r
	if j == 2 {
		goto d
	}
	h = l0 + 80
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if s != 6 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	w = Fn8046(m, f, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if v == 0 {
		x = w
		goto e
	}
	b = v
	c = w
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch ab - 1 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
f:
	Fn9533(m, 3, 8586547, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	return
g:
	Fn9525(m, N, L, 0, J, K)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
l:
	Fn9524(m, 2, 3)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		J = 0
		K = i
		L = i
		N = 1
		goto g
	}
a:
	return
h:
	J = I
	K = G
	L = H
	N = 9
	goto g
c:
	G = E
	H = F
	I = 4
	goto h
m:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	n = Q
	goto n
o:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	q = T
	goto p
u:
	Z = Fn8046(m, f, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = u
	c = Z
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	return
d:
	X = Fn8046(m, f, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = X
	goto e
q:
	if s == 1 {
		goto d
	}
	t = 3
	u = Fn9542(m, h, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if u != 0 {
		goto u
	}
	G = h
	H = t
	I = 5
	goto h
v:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if al == 15649 {
		goto i
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if am == 15932 {
		goto i
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if an != 25966 {
		goto f
	}
i:
	if c != 0 {
		goto w
	}
	D = 2
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	return
b:
	if c != 0 {
		goto y
	}
	C = 3
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	return
A:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if ah != 15678 {
		goto B
	}
C:
	if c == -1 {
		goto D
	}
	B = 3
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	return
j:
	if c == 1 {
		goto F
	}
	A = 2
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	return
H:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if ae != 15676 {
		goto I
	}
J:
	if c == 1 {
		goto K
	}
	z = 3
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	return
k:
	if c == -1 {
		goto M
	}
	y = 2
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	return
t:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if ad != 29804 {
		goto H
	}
	goto k
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch ac - 60 {
	case 0:
		goto k
	case 1:
		goto b
	case 2:
		goto j
	default:
		goto f
	}
M:
	y = 3
	goto N
O:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if ag != 29799 {
		goto A
	}
	goto j
I:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if af != 25964 {
		goto O
	}
	goto J
K:
	z = 2
	goto L
F:
	A = 3
	goto G
P:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if aj == 15677 {
		goto b
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if ak != 29029 {
		goto v
	}
	goto b
B:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if ai != 25959 {
		goto P
	}
	goto C
D:
	B = 2
	goto E
y:
	C = 2
	goto z
w:
	D = 3
	goto x
}
func Fn8418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, W, r, e, X, Y, Z, s, aa, ab, ac, ad, b, t, ae, u int32
	var d, v, af, ag, f, ah, g, ai, w, aj, ak, h, al, i, am, x int32
	var an, y, ao, z, A, ap, aq, B, ar, C, as, D, at, n, o, au int32
	var E, F, G, H, I, J, j, K, L, av, aw, ax, ay, N, k, p int32
	var q, O, P, az, Q, aA, aB, aC, R, aD, aE, S, aF, T, aG, aH int32
	var aI, aJ, U, aK, aL, c, V int32
	l = 0
	W = m.G0
	r = 16
	e = W - r
	m.G0 = e
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	Z = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	if Y == 8 {
		goto i
	}
	s = l
j:
	aa = Fn9561(m, X, s, 9067766, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == -1 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	b = *(*int32)(unsafe.Add(a, uint32(ad-8)))
	if b == 0 {
		goto k
	}
	u = 0
	d = -1
	if b == u {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	f = ag
m:
	if f == 0 {
		c = d
		goto a
	}
	if f == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = ah
o:
	if g == 0 {
		c = d
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch ai - 1 {
	case 0:
		z = u
		goto f
	case 1:
		goto p
	case 2:
		goto q
	default:
		c = d
	}
a:
	if c == -1 {
		goto r
	}
	V = 3
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
e:
	m.G0 = e + 16
	return
i:
	s = l0 + r
	goto j
b:
	return
k:
	t = 0
	Fn11869(m, t, 8490453, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto e
l:
	f = 0
	goto m
n:
	g = 0
	goto o
g:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = Fn12618(m, az, 9212657)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if Q < 0 {
		c = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	R = Fn12618(m, aB, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if R < 0 {
		c = d
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	S = Fn12618(m, aE, 9154849)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if S < 0 {
		c = d
		goto a
	}
	T = Q + O + R + S
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if aG != 0 {
		goto t
	}
	U = T
u:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12525(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	c = U
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	O = p
	P = q
	goto g
h:
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au == 0 {
		p = n
		q = o
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E == 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = F
	H = -1
w:
	I = H + 1
	J = *(*int32)(unsafe.Add(a, uint32(G)))
	if J != F {
		G = J
		H = I
		goto w
	}
	j = I
x:
	if j <= 0 {
		goto y
	}
	if j == 1 {
		goto z
	}
	K = j - 1
	L = K
A:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ax = Fn12618(m, av, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == -1 {
		k = -1
		goto d
	}
	N = L - 1
	if N != 0 {
		L = N
		goto A
	}
	k = K
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	O = k + n
	P = o
	goto g
q:
	D = b + 16
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if at == 0 {
		p = l
		q = D
		goto c
	}
	n = l
	o = D
	goto h
f:
	A = Fn13129(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if A < 0 {
		c = d
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	B = Fn12618(m, aq, 9154849)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if B < 0 {
		c = d
		goto a
	}
	C = A + z + B
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if as == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	n = C
	o = b + 16
	goto h
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w == 0 {
		goto C
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = ak
D:
	if h == 0 {
		c = d
		goto a
	}
	if h == 0 {
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = al
F:
	if i == 0 {
		c = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if am != 2 {
		c = d
		goto a
	}
	x = 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	y = Fn12586(m, an, x, b+28)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if y < 0 {
		c = d
		goto a
	}
	z = y
	goto f
C:
	h = 0
	goto D
E:
	i = 0
	goto F
B:
	p = C
	q = b + 16
	goto c
v:
	j = -1
	goto x
y:
	k = -1
	goto d
z:
	k = 0
	goto d
t:
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = Fn12618(m, aH, 9355080)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	U = aI + T
	goto u
r:
	V = 2
	goto s
}
func Fn9028(m *base.Module, l0 int32) {
	a := m.M
	var p, c, q, g, h, i, r, d, e, j, s, b, t, u, v, w int32
	var x, y, z, A, k, B, C, D, E, F, G, H, I, J, K, L int32
	var l, N, O, P, Q, R, S, T, U, V, W, X, f, n, o, Y int32
	_, _, _, _, _, _, _, _, _, _ = x, z, C, E, H, K, O, Q, T, W
	p = m.G0
	c = p - 16
	m.G0 = c
	if l0 != 0 {
		goto e
	}
	g = 0
f:
	h = *(*int32)(unsafe.Add(a, _consts[53]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = r
	e = 1
	j = i * 24
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if s == 0 {
		f = e
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if t != g {
		f = e
		goto c
	}
	if e&1 != 0 {
		goto h
	}
i:
	w = *(*int32)(unsafe.Add(a, _consts[54]))
	if w == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	O = Fn8985(m, l+16, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn8985(m, 9295112, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn9029(m, b, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn8985(m, 9295112, 4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn9029(m, b, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn8985(m, 9355080, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	f = 0
c:
	n = 24
	o = j - n
	if o != 0 {
		d = d + n
		e = f
		j = o
		goto g
	}
	if f&1 != 0 {
		goto b
	}
	Fn7599(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	g = q
	goto f
h:
	Fn7596(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8784197
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8784210
	*(*int32)(unsafe.Add(a, uint32(c))) = 8775646
	Fn7597(m, 3, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto i
	}
a:
	return
j:
	x = Fn8985(m, 9138440, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn8985(m, 9154836, 14)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(k)+12))
	C = Fn8985(m, k+16, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8985(m, 9154686, 19)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9029(m, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn8985(m, 9154686, 19)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn9029(m, b, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn8985(m, 9328690, 11)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, aB, b, c, L, aC, N, aD, O, y, z, P, aE, aF, aG, Q int32
	var aH, n, A, g, o, p, R, S, T, h, q, U, V, W, aI, X int32
	var aJ, B, C, Y, aK, Z, aa, aL, r, aM, D, ab, aN, ac, s, E int32
	var i, t, u, ad, ae, af, j, v, ag, ah, ai, aO, aj, aP, F, G int32
	var ak, aQ, al, am, aR, w, aS, H, an, ao, aT, k, aU, ap, aq, aV int32
	var aW, aX, aY, aZ, ar, as, I, e, at, J, l, a0, a1, au, K, a2 int32
	var a3, d int32
	var f, av, aw, a4, a5, ax, ay, az, a6, a7, aA int64
	_, _ = aD, aH
	x = 0
	aB = m.G0
	b = aB - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == x {
		d = x
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L == -1 {
		d = x
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC != 0 {
		goto n
	}
	N = 0
o:
	f = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aD = base.B2i32(f != -1)
	if f != -1 {
		goto p
	}
	O = 0
q:
	y = Fn12016(m, L, l1, l2, O)
	a = m.M
	if y <= 0 {
		goto r
	}
	e = y
s:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if at == 0 {
		d = e
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if J == 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(J)))
	if l == 0 {
		d = e
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if a0&1 == 0 {
		d = e
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	au = a1 + e
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = au
	K = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Fn9234(m, J, 7, K, K, K, au, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	d = e
a:
	m.G0 = b + 32
	return d
n:
	N = 64
	goto o
p:
	O = N
	goto q
r:
	z = y
t:
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	if P != 6 {
		k = P
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aE != 1 {
		goto u
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	Q = -1
	aH = base.B2i32(f == -1)
	if f == -1 {
		n = Q
		goto d
	}
	av = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if 2147482 < uint64(av) {
		n = Q
		goto d
	}
	aw = 1000
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	a5 = base.I64_div_s(a4, aw)
	n = base.I32_wrap_i64(av*aw + a5)
d:
	A = b + 24
	g = 1
	o = A
	p = 1
v:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 <= R {
		goto w
	}
	if uint32(p) < uint32(g) {
		goto e
	}
x:
	aL = Fn12024(m, A, g, n)
	a = m.M
	r = aL
f:
	aM = int32(*(*int16)(unsafe.Add(a, uint32(b)+30)))
	if 0 < r {
		goto y
	}
	D = r
z:
	if D == 0 {
		goto A
	}
	if 0 < D {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	if ab != 27 {
		k = ab
		goto c
	}
B:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	ac = -1
	if f == -1 {
		s = ac
		goto h
	}
	ay = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if 2147482 < uint64(ay) {
		s = ac
		goto h
	}
	az = 1000
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	a7 = base.I64_div_s(a6, az)
	s = base.I32_wrap_i64(ay*az + a7)
h:
	E = b + 24
	i = 1
	t = E
	u = 1
C:
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 <= ad {
		goto D
	}
	if uint32(u) < uint32(i) {
		goto i
	}
E:
	aR = Fn12024(m, E, i, s)
	a = m.M
	w = aR
j:
	aS = int32(*(*int16)(unsafe.Add(a, uint32(b)+30)))
	if 0 < w {
		goto F
	}
	H = w
G:
	if H == 0 {
		goto H
	}
	if 0 < H {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	if an == 27 {
		goto B
	}
	k = an
c:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if aU&1 != 0 {
		d = z
		goto a
	}
	ap = 0
	aq = Fn8972(m, k, ap, ap)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn9216(m, l0, 0, 2, 1, 54, 8568662, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	Fn9438(m, aq)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	d = z
	goto a
I:
	e = I
	goto s
g:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aZ != 0 {
		goto J
	}
	ar = 0
K:
	if f != -1 {
		goto L
	}
	as = 0
M:
	I = Fn12016(m, aY, l1, l2, as)
	a = m.M
	if I <= 0 {
		z = I
		goto t
	}
	goto I
u:
	d = 0
	goto a
e:
	o = o + 8
	p = p + 1
	goto v
k:
	if S == T {
		goto x
	}
	h = Fn27977(m, 8)
	a = m.M
	if h != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 48
	r = -1
	goto f
w:
	S = Fn12031(m, R)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(g) <= uint32(p) {
		goto k
	}
	if S != T {
		goto k
	}
	goto e
N:
	q = 0
	U = g
O:
	V = q + h
	ax = *(*int64)(unsafe.Add(a, uint32(A+q)))
	*(*int64)(unsafe.Add(a, uint32(V))) = ax
	W = base.I32_wrap_i64(ax)
	if 0 <= W {
		goto P
	}
Q:
	X = U - 1
	if X != 0 {
		q = q + 8
		U = X
		goto O
	}
	aJ = Fn12024(m, h, g, n)
	a = m.M
	B = h + 6
	C = b + 30
	Y = 1
R:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(aK)
	Z = 8
	aa = Y - 1
	if aa != 0 {
		B = B + Z
		C = C + Z
		Y = aa
		goto R
	}
	Fn27978(m, h)
	a = m.M
	r = aJ
	goto f
P:
	aI = Fn12031(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = aI
	goto Q
l:
	aT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aT)
	k = ao
	goto c
y:
	D = aM
	goto z
A:
	ao = 6
	goto l
i:
	t = t + 8
	u = u + 1
	goto C
m:
	if ae == af {
		goto E
	}
	j = Fn27977(m, 8)
	a = m.M
	if j != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, _consts[12])) = 48
	w = -1
	goto j
D:
	ae = Fn12031(m, ad)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(i) <= uint32(u) {
		goto m
	}
	if ae != af {
		goto m
	}
	goto i
S:
	v = 0
	ag = i
T:
	ah = v + j
	aA = *(*int64)(unsafe.Add(a, uint32(E+v)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = aA
	ai = base.I32_wrap_i64(aA)
	if 0 <= ai {
		goto U
	}
V:
	aj = ag - 1
	if aj != 0 {
		v = v + 8
		ag = aj
		goto T
	}
	aP = Fn12024(m, j, i, s)
	a = m.M
	F = j + 6
	G = b + 30
	ak = 1
W:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(aQ)
	al = 8
	am = ak - 1
	if am != 0 {
		F = F + al
		G = G + al
		ak = am
		goto W
	}
	Fn27978(m, j)
	a = m.M
	w = aP
	goto j
U:
	aO = Fn12031(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah))) = aO
	goto V
F:
	H = aS
	goto G
H:
	ao = 27
	goto l
b:
	return 0
J:
	ar = 64
	goto K
L:
	as = ar
	goto M
}
func Fn9941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, x, y, z, A, B, f, g, C, D, E, F, h, G, H, i int32
	var j, I, J, K, k, L, N, O, l, n, o, P, Q, p, q, r int32
	var d, R, S, s, c, t, u, T, b, U, v, V, w, W int32
	var X int64
	_, _ = y, Q
	switch l1 - 1 {
	case 0:
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+26)))
		if e == 1 {
			x = 1
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
			y = 25635612
			z = *(*int32)(unsafe.Add(a, _consts[55]))
			A = *(*int32)(unsafe.Add(a, uint32(z)+124))
			B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
			f = 4
			g = A + B<<(uint(f)%32)
			X = *(*int64)(unsafe.Add(a, uint32(g)))
			C = *(*int32)(unsafe.Add(a, uint32(g)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
			D = *(*int32)(unsafe.Add(a, _consts[55]))
			E = *(*int32)(unsafe.Add(a, uint32(D)+124))
			F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
			h = 0
			*(*int32)(unsafe.Add(a, uint32(E+F<<(uint(f)%32))+8)) = h
			*(*int32)(unsafe.Add(a, uint32(l3)+4)) = -1
			*(*int32)(unsafe.Add(a, uint32(l3)+24)) = h
			*(*int64)(unsafe.Add(a, uint32(l3)+8)) = -1
			return
		}
		G = 512
		*(*uint16)(unsafe.Add(a, uint32(l3)+26)) = uint16(G)
		H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
		*(*int32)(unsafe.Add(a, uint32(l3)+8)) = -1
		*(*int32)(unsafe.Add(a, uint32(l3)+4)) = H
		i = *(*int32)(unsafe.Add(a, _consts[55]))
		j = *(*int32)(unsafe.Add(a, uint32(i)+44))
		*(*int32)(unsafe.Add(a, uint32(i)+44)) = j + 1
		*(*int32)(unsafe.Add(a, uint32(l3)+12)) = j
		I = 2
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
		*(*uint8)(unsafe.Add(a, uint32(l3)+25)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l3)+16)) = 6
		J = 51
		*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(J)
		K = *(*int32)(unsafe.Add(a, uint32(l3)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K
		return
	case 1:
		k = 0
		*(*int32)(unsafe.Add(a, uint32(l3)+16)) = k
		L = 53
		*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(L)
		N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
		*(*uint8)(unsafe.Add(a, uint32(l3)+25)) = uint8(N)
		O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
		*(*int32)(unsafe.Add(a, uint32(l3)+4)) = O
		l = *(*int32)(unsafe.Add(a, _consts[55]))
		n = *(*int32)(unsafe.Add(a, uint32(l)+44))
		*(*int32)(unsafe.Add(a, uint32(l)+44)) = n + 1
		*(*int32)(unsafe.Add(a, uint32(l3)+12)) = n
		o = 2
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
		*(*uint8)(unsafe.Add(a, uint32(l3)+27)) = uint8(o)
		P = *(*int32)(unsafe.Add(a, uint32(l3)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
		*(*int32)(unsafe.Add(a, uint32(l2)+4)) = -1
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = k
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = -1
		return
	default:
		*(*int32)(unsafe.Add(a, uint32(l2)+16)) = l1
		Q = 25635612
		p = *(*int32)(unsafe.Add(a, _consts[55]))
		q = *(*int32)(unsafe.Add(a, uint32(p)+44))
		r = 1
		*(*int32)(unsafe.Add(a, uint32(p)+44)) = q + r
		*(*int32)(unsafe.Add(a, uint32(l3)+12)) = q
		d = 2
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(l3)+27)) = uint8(d)
		R = 56
		*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(R)
		S = *(*int32)(unsafe.Add(a, uint32(l3)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = S
		s = *(*int32)(unsafe.Add(a, _consts[55]))
		c = *(*int32)(unsafe.Add(a, uint32(s)+44))
		*(*int32)(unsafe.Add(a, uint32(s)+44)) = c + r
		*(*int32)(unsafe.Add(a, uint32(l3)+4)) = c
		t = l1<<(uint(d)%32) + 12
		if 32 <= uint32(t) {
			u = *(*int32)(unsafe.Add(a, _consts[55]))
			T = *(*int32)(unsafe.Add(a, uint32(u)+44))
			*(*int32)(unsafe.Add(a, uint32(u)+44)) = T + int32(uint32(t)>>4) - 1
		} else {
		}
		if l2 != l3 {
			b = l3 - 24
			for {
				U = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
				switch U - 54 {
				case 0:
					w = b + 8
					W = *(*int32)(unsafe.Add(a, uint32(w)))
					if W != -1 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(w))) = c
					}
				case 1:
					v = b + 8
					V = *(*int32)(unsafe.Add(a, uint32(v)))
					if V != -1 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b))) = c
						*(*int32)(unsafe.Add(a, uint32(v))) = c
					}
				default:
				}
				if b-4 != l2 {
					b = b - 28
					continue
				}
				break
				break
			}
		} else {
		}
		return
	}
}
func Fn10120(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, p, d, K, L, h, N, O, q, i, r, e, j, P, Q, k int32
	var R, S, s, t, u, v, l, T, w, U, V, x, n, W, o, X int32
	var Y, b, y, z, Z, aa, ab, ac, A, B, ad, ae, af, C, ag, g int32
	var ah, D, f, ai, aj, E, ak, al, am, an, ao, ap, c, F, aq, G int32
	var H, ar, as, at, I, au, av, aw, ax int32
	var ay int64
	_, _, _ = ap, ar, av
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	if J == 0 {
		goto f
	}
g:
	return
f:
	p = *(*int32)(unsafe.Add(a, _consts[31]))
	if p == 0 {
		goto b
	}
	d = p
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if K == 8 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		goto j
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if q != 0 {
		d = q
		goto h
	}
b:
	i = 0
l:
	if i != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	if r == 0 {
		goto c
	}
	e = r
n:
	j = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if P == 8 {
		goto o
	}
	if j != 0 {
		t = j
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k != 0 {
		goto q
	}
r:
	s = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if s != 0 {
		e = s
		goto n
	}
c:
	t = 0
p:
	u = t
s:
	v = u
	l = 1245184
t:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = T + 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if U != 1 {
		goto u
	}
	x = w
v:
	n = x << 4
	W = *(*int32)(unsafe.Add(a, _consts[56]))
	o = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(W-o) < uint32(n) {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = o + n
	b = o
	y = l
x:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	Z = *(*int32)(unsafe.Add(a, _consts[31]))
	if Z == z {
		goto y
	}
	aa = Fn10050(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[31]))
	A = aa
	B = ac
z:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ae != 0 {
		goto A
	}
B:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if C != 0 {
		f = C
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = Fn9485(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = g
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D == 0 {
		f = g
		goto d
	}
	base.MemoryFill(m, g, int32(0), D)
	f = g
d:
	if f&1 != 0 {
		goto C
	}
	E = f
D:
	*(*int32)(unsafe.Add(a, _consts[31])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	ak = *(*int32)(unsafe.Add(a, _consts[58]))
	if ak != -1 {
		goto E
	}
F:
	am = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[am].(func(*base.Module, int32))(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if ao&4 != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = b
	goto g
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i = L
	goto l
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N != 1 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if O != 0 {
		goto b
	}
	goto k
m:
	v = i
	l = 1245960
	goto t
o:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+16))
	u = Q
	goto s
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if R != 1 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if S != 0 {
		goto c
	}
	goto r
u:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	x = V + w
	goto v
w:
	X = Fn10053(m, n)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		b = X
		y = l | 262144
		goto x
	}
a:
	return
y:
	A = 25636192
	B = 0
	goto z
A:
	Fn10051(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto B
C:
	ai = *(*int32)(unsafe.Add(a, _consts[44]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+f)))
	E = aj
	goto D
E:
	Fn11603(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto F
G:
	ap = 25636336
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[60])) = F
	ay = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, _consts[57])) = ay
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = aq - c
	if G == 16384 {
		goto H
	}
	I = *(*int32)(unsafe.Add(a, _consts[61]))
	if 31 < uint32(I) {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, _consts[62]))
	if G != au {
		goto e
	}
	av = 25637460
	aw = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aw
	*(*int32)(unsafe.Add(a, _consts[61])) = I + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	return
H:
	H = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(H) <= 31 {
		goto I
	}
	Fn9438(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return
I:
	ar = 25637468
	as = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int32)(unsafe.Add(a, _consts[64])) = H + 1
	*(*int32)(unsafe.Add(a, _consts[65])) = c
	return
e:
	Fn9438(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return
}
func Fn10164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, E, h, F, c, b, g, G, l, H, I, n, J, K, o, L int32
	var p, N, q, O, r, s, e, P, Q, t, R, u, v, S, w, T int32
	var x, f, U, y, i, V, z, W, A, X, Y, B, Z, aa, ab, ac int32
	var ad, j, ae, C, af, D, ag, ah, ai, d, aj int32
	_ = ab
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if F == 6 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = Fn11668(m, l0+aa, h, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ae == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	D = af - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = ai
b:
	return d + 28
f:
	Fn11865(m, 1, 8663063, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = p & N & 512
	if p&64 != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O != 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(-25-r) < uint32(g) {
		goto f
	}
	s = g + r
	e = Fn9490(m, b, 1, s, 24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = Q & -513
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = R + 1
	if u != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t | q
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + S
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	d = l1
	goto b
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + G
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
	n = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J&64 != 0 {
		d = l1
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	o = K - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		d = l1
		goto b
	}
	Fn9438(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = l1
	goto b
j:
	n = 6
	goto k
a:
	return 0
d:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = T + g
	f = Fn9485(m, x&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	y = f + 16
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto l
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = V + 1
	if z != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q | 22
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + W
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 262
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if X&64 != 0 {
		d = l1
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	B = Y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		d = l1
		goto b
	}
	Fn9438(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = l1
	goto b
h:
	v = 16
	base.MemoryCopy(m, e+g+v, c+v, u)
	goto i
l:
	base.MemoryCopy(m, y, b+16, i)
	goto m
n:
	base.MemoryCopy(m, y+i, c+16, z)
	goto o
}
func Fn10343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, p, G, H, I, q, J, r, s, t, u, K, L, h, N int32
	var v, O, w, P, Q, R, S, T, c, x, U, g, y, V, i, W int32
	var X, j, Y, z, Z, A, aa, ab, ac, ad, k, ae, af, ag, ah, ai int32
	var B, aj, l, ak, f, al, d, am, n, an, ao, o, C, ap, e, aq int32
	var D, ar, as, at, au, E int32
	var av int64
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if G != 1 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch H {
	case 0:
		goto j
	case 1:
		goto e
	default:
	}
d:
	t = b + 12
	u = Fn10095(m, t, p, 1, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u != 0 {
		c = u
		x = t
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if N == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	w = O - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if R&6 != 0 {
		goto k
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = T
m:
	m.G0 = b + 16
	return E
f:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = l0 + U
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	V = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if V&33554431 != 0 {
		goto n
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if ac == 0 {
		f = c
		goto h
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ad == 10 {
		goto o
	}
	l = c
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	f = l
h:
	av = *(*int64)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(f))) = av
	d = f
b:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ao
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if C&65280 == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	D = aq - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if as&-1008 != 0 {
		goto c
	}
	Fn11207(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
c:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = au + 56
	goto m
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = J + p
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if s == 0 {
		goto d
	}
	c = s
	x = r + 8
	goto f
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = 1
	if uint32(q) < uint32(I&15-q) {
		goto d
	}
	goto e
a:
	return 0
k:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
	goto l
n:
	i = Fn10315(m, y, c, g, b+8, 1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Y == 0 {
		d = i
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	A = Z - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		d = i
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = i
	goto b
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ae != 0 {
		goto r
	}
	B = k + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if aj == 0 {
		f = B
		goto h
	}
	l = B
	goto p
r:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ah = Fn10099(m, c, g, 2, int32(uint32(ag)>>31), b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = ah
	goto b
q:
	Fn11795(m, e)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, e, E, h, F, G, b, H, o, I, p, J, q, c, K, L int32
	var N, f, O, P, r, Q, i, s, R, S, g, T, j, U, V, k int32
	var t, W, d, X, u, Y, v, Z, w, aa, x, y, ab, ac, l, ad int32
	var z, ae, A, af, ag, ah, n, ai, B, aj, C, ak, al, am int32
	var an int64
	D = m.G0
	e = D - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if F == 12 {
		goto h
	}
	b = h
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if I != 12 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K == 1 {
		goto k
	}
	if q&255 == 10 {
		goto d
	}
	f = Fn9460(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	an = *(*int64)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	i = f
	s = 2
l:
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if R != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	g = c
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + V
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if t&65280 == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
e:
	d = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	u = X - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if v == 26 {
		goto p
	}
	x = d
	y = v
q:
	if y&-1008 != 0 {
		goto b
	}
	Fn11207(m, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
b:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ad == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ae - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ai == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aj - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return am + 28
h:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	b = G
	goto i
j:
	p = 0
	Fn11869(m, p, 8491315, p)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		g = 25636024
		goto c
	}
a:
	return 0
d:
	if b == c {
		g = c
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	i = r
	s = Q + 1
	goto l
k:
	if q&255 == 10 {
		goto d
	}
	L = Fn10377(m, c, b, e+12, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	g = L
	goto c
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	goto n
o:
	Fn11795(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
p:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if Z&2 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = w
	y = aa
	goto q
}
func Fn10444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, J, c, t, u, K, L, N, v, O, P, d, e, Q, R int32
	var i, S, w, j, k, l, x, y, z, n, A, o, T, U, V, g int32
	var h, p, W, B, X, C, Y, Z, aa, ab, D, ac, ad, E, F, ae int32
	var af, ag, ah, G, ai, aj, H, I, ak, al, am, an, q int32
	var ao, ap, aq, ar, r, s float64
	_, _ = ac, ai
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + f
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + J
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 4 {
		goto j
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if u != 4 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if L != N {
		goto c
	}
g:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G != 34 {
		goto l
	}
	ai = 25491588
	aj = *(*int32)(unsafe.Add(a, _consts[66]))
	H = aj - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if H == 0 {
		goto m
	}
n:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if ak != 1 {
		q = I
		goto d
	}
	al = Fn10119(m, l0, I)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return al
d:
	return q
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D != 34 {
		goto o
	}
	return l1 + 56
b:
	aa = Fn10443(m, l0, l1, c, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = aa
	goto d
p:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if P != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto q
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if Q <= 57 {
		goto r
	}
s:
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i != S {
		goto t
	}
	w = 16
	j = 0
	if i == j {
		o = j
		goto h
	}
	k = d + w
	l = e + w
	x = i
u:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y == z {
		goto v
	}
	o = y - z
h:
	g = base.B2i32(o == 0)
	h = f
e:
	p = l0 + h
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if W == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	C = X - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
i:
	if g != 0 {
		goto g
	}
	goto c
f:
	if base.F64_eq(s, r) != 0 {
		goto g
	}
	goto c
w:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if v != 5 {
		goto x
	}
	aq = *(*float64)(unsafe.Add(a, uint32(c)))
	ar = *(*float64)(unsafe.Add(a, uint32(b)))
	r = aq
	s = ar
	goto f
j:
	switch t - 5 {
	case 0:
		goto w
	case 1:
		goto p
	default:
		goto b
	}
k:
	if u != 5 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = *(*float64)(unsafe.Add(a, uint32(b)))
	r = base.F64_convert_i32_s(K)
	s = ao
	goto f
x:
	if v != 4 {
		goto b
	}
	ap = *(*float64)(unsafe.Add(a, uint32(c)))
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	r = ap
	s = base.F64_convert_i32_s(O)
	goto f
q:
	g = 1
	h = f
	goto e
y:
	T = Fn11707(m, d, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = T
	h = V
	goto e
r:
	R = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if R < 58 {
		goto y
	}
	goto s
t:
	g = 0
	h = f
	goto e
v:
	n = 1
	A = x - n
	if A != 0 {
		k = k + n
		l = l + n
		x = A
		goto u
	}
	o = j
	goto h
a:
	return 0
o:
	if D != 18 {
		ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+ah)+8)) = 2
		return l1 + 28
	}
	ac = 25491588
	ad = *(*int32)(unsafe.Add(a, _consts[66]))
	E = ad - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if E == 0 {
		goto z
	}
A:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if ae != 1 {
		q = F
		goto d
	}
	af = Fn10119(m, l0, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return af
z:
	*(*int32)(unsafe.Add(a, _consts[66])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto A
B:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+an)+8)) = 3
	return l1 + 28
l:
	if G != 18 {
		goto B
	}
	return l1 + 56
m:
	*(*int32)(unsafe.Add(a, _consts[66])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, K, q, L, N, c, O, P, Q, R, r, S, T, b, U int32
	var h, V, W, X, Y, k, Z, d, f, aa, s, t, l, ab, ac, u int32
	var v, ad, ae, af, ag, w, x, n, ah, y, z, i, A, ai, B, C int32
	var D, E, F, o, aj, p, ak, al, e, G, H, am, j, an, g, ao int32
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = Fn10044(m, 0, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = l0 + N
	if q == 0 {
		goto e
	}
	P = Fn9569(m, c, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(r)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+64))
	b = m.T0[T].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t == 2 {
		goto h
	}
	w = t
i:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = n + ah + 3
	if w&255 == 1 {
		D = n
		E = x
		F = y
		goto j
	}
	z = y
	i = n
	A = x
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(B) < uint32(i) {
		goto l
	}
	C = i
m:
	D = i
	E = A
	F = ai + z - C
j:
	o = F << 4
	aj = *(*int32)(unsafe.Add(a, _consts[56]))
	p = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(aj-p) < uint32(o) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = p + o
	e = p
	G = 2097928
o:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	am = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = am + 1
	j = e
c:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	g = l1 + 28
b:
	ao = m.G0
	m.G0 = ao + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = O
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = R
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h != 0 {
		goto p
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+52)))
	if V == 60 {
		W = *(*int32)(unsafe.Add(a, uint32(l0)))
		g = W + 56
		goto b
	}
p:
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	if X != 0 {
		goto q
	}
	k = h<<4 + 48
	Z = *(*int32)(unsafe.Add(a, _consts[56]))
	d = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(Z-d) < uint32(k) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = d + k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 23143648
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	j = d
	goto c
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = Y
	goto b
r:
	f = Fn10053(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 262144
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 23143648
	j = f
	goto c
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l&1 != 0 {
		goto s
	}
	u = l
t:
	if u != 0 {
		goto u
	}
	Fn10109(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	w = ag
	goto i
s:
	ab = *(*int32)(unsafe.Add(a, _consts[44]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+l)))
	u = ac
	goto t
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	z = v + ad + 3
	i = v
	A = ae
	goto k
l:
	C = B
	goto m
n:
	ak = Fn10053(m, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = ak
	G = 2360072
	goto o
}
func Fn10584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, c, as, L, at, s, au, d, h, N, av, e, t, k, aw, u int32
	var v, i, O, w, P, x, Q, y, R, S, T, z, ax, U, A, V int32
	var W, l, ay, g, az, aA, aB, aC, aD, aE, b, X, aF, aG, B, C int32
	var aH, Y, D, Z, n, o, aI, aa, aJ, aK, ab, E, ac, F, p, aL int32
	var j, aM, aN, aO, ad, aP, ae, aQ, af, ag, q, aR, aS, ah, G, aT int32
	var H, aU, f, ai, aj, ak, aV, I, al, aW, r, aX, am, aY, aZ, J int32
	var a0, an, a1, ao, a2, a3, a4, K, a5, ap, a6, aq, a7, a8, a9 int32
	var ba int64
	_ = aF
	ar = m.G0
	c = ar - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = l0 + as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if au == 7 {
		goto n
	}
	Fn10583(m, s, L, l1, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
o:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = l0 + aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+9)))
	if a0 == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	a1 = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	if ao != 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	Fn11795(m, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = l0 + a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if a5 == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if aq != 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn11795(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return a9 + 28
c:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ai&65280 == 0 {
		r = f
		goto i
	}
	if ai&255 == 10 {
		goto p
	}
	I = f
q:
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aW + 1
	r = I
i:
	ba = *(*int64)(unsafe.Add(a, uint32(r)))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = l0 + aX
	aY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(am))) = ba
	goto o
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aM&4 != 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(ae+(aQ|j)<<2)))
	if af != -1 {
		goto s
	}
t:
	G = 0
u:
	if G != 0 {
		f = G
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = aT
j:
	Fn10080(m, H)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	f = 25636024
	goto c
k:
	f = 25636024
	goto c
d:
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X == 0 {
		goto v
	}
	B = X
w:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(C+(aH|B)<<2)))
	if Y == -1 {
		goto x
	}
	D = Y + C
	Z = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if Z == b {
		F = D
		goto l
	}
	n = D
	o = Z
y:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aI != B {
		goto f
	}
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa != aJ {
		goto f
	}
	aK = Fn27942(m, o+16, b+16, aa)
	a = m.M
	if aK == 0 {
		F = n
		goto l
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ab == -1 {
		goto z
	}
	E = ab + C
	ac = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if ac != b {
		n = E
		o = ac
		goto y
	}
	F = E
l:
	p = F
m:
	if p != 0 {
		f = p
		goto c
	}
	Fn10082(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto k
n:
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	h = L
A:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if N != 4 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	goto e
C:
	aA = Fn10089(m, d, h, c, l0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	switch aA - 4 {
	case 0:
		goto D
	default:
		goto k
	case 2:
		goto E
	}
F:
	goto C
G:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	h = az + 8
	goto A
H:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	t = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if 57 < t {
		b = e
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t <= 47 {
		goto I
	}
J:
	u = e + 16
	v = c + 12
	i = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	w = base.B2i32(O == 45)
	P = u + w
	x = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(k)) != 0 {
		g = i
		goto b
	}
	Q = k - w
	if 10 < Q {
		g = i
		goto b
	}
	if base.B2i32(Q == 10)&base.B2i32(51 <= x) != 0 {
		g = i
		goto b
	}
	y = x - 48
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	if O == 45 {
		goto K
	}
	R = 1
L:
	if k != R {
		goto M
	}
	l = y
N:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ay == 45 {
		goto O
	}
	if l < 0 {
		g = i
		goto b
	}
P:
	g = 1
b:
	if g != 0 {
		goto e
	}
	b = e
	goto d
B:
	switch N - 6 {
	case 0:
		goto H
	default:
		goto F
	case 4:
		goto G
	}
I:
	if t != 45 {
		b = e
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if uint32((aw-58)&255) < 246 {
		b = e
		goto d
	}
	goto J
K:
	R = 2
	goto L
M:
	S = w ^ -1 + k
	T = y
	z = P + 1
Q:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	U = (ax - 48) & 255
	if 9 < uint32(U) {
		g = i
		goto b
	}
	A = T*10 + U
	*(*int32)(unsafe.Add(a, uint32(v))) = A
	V = 1
	W = S - V
	if W != 0 {
		S = W
		T = A
		z = z + V
		goto Q
	}
	l = A
	goto N
O:
	if l-1 < 0 {
		g = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - l
	goto P
D:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	goto e
E:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	b = aC
	goto d
a:
	return 0
v:
	aF = Fn11765(m, b)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = aG
	goto w
x:
	p = 0
	goto m
z:
	p = 0
	goto m
r:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(aN) <= uint32(j) {
		H = j
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = aO + j<<4
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+8)))
	if aP == 0 {
		H = j
		goto j
	}
	f = ad
	goto c
s:
	ag = af
R:
	q = ag + ae
	aR = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aR != j {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aS == 0 {
		G = q
		goto u
	}
S:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ah != -1 {
		ag = ah
		goto R
	}
	goto t
p:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = aj + 8
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+17)))
	if aV == 0 {
		r = ak
		goto i
	}
	I = ak
	goto q
}
func Fn10593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, F, f, G, H, I, J, o, K, g, L, N, h, O, P int32
	var c, p, q, Q, R, S, b, T, U, V, r, W, X, s, t, u int32
	var Y, i, v, Z, e, aa, w, ab, ac, d, x, ad, ae, j, k, af int32
	var y, ag, ah, l, ai, z, aj, A, ak, al, am, n, an, B, ao, C int32
	var ap, aq, ar, as int32
	var at, au int64
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if G != 8 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if L == 6 {
		goto j
	}
	h = Fn11641(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if h != 0 {
		c = h
		p = h
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 0
a:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if ai == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aj - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if an == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	C = ao - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
f:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = m.G0
	m.G0 = as + 32
	return ar + 28
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9518(m, f, l0+H)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 1
		goto a
	}
b:
	return 0
d:
	q = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(o)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	b = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, p, q, q, l0+Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	r = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+X != b {
		goto k
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ac != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x == 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x - 1
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if y&65280 == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	goto a
j:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	p = N
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s&65280 == 0 {
		e = b
		goto g
	}
	if s&255 == 10 {
		goto m
	}
	i = b
n:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
	e = i
g:
	at = *(*int64)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(w))) = at
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = t + 8
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if Y == 0 {
		e = u
		goto g
	}
	i = u
	goto n
l:
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn9481(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, O, P, e, g, n, o, p, q, r, s, Q, t, u, R, S int32
	var v, T, U, w, x, y, z, A, V, W, h, B, X, i, Y, Z int32
	var c, C, D, aa, ab, ac, b, ad, ae, af, E, ag, ah, F, G, H int32
	var ai, j, I, aj, f, ak, J, al, am, d, K, an, ao, k, l, ap int32
	var L, aq, ar, as int32
	var at, au int64
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + P
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 8 {
		w = e
		goto d
	}
	if g == 10 {
		goto h
	}
	r = g
	s = e
i:
	if r == 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = l0 + t
	R = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if R != 0 {
		goto l
	}
	Fn10097(m, t, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 25636024
m:
	Fn9518(m, s, v)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 1
b:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = m.G0
	m.G0 = as + 32
	return ar + 28
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if A == 0 {
		goto n
	}
	h = z
	B = A
o:
	if B&255 == 6 {
		goto p
	}
	i = Fn11641(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if i != 0 {
		c = i
		C = i
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Z)+8)) = 0
	goto b
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	o = 8
	p = n + o
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if q == o {
		w = p
		goto d
	}
	r = q
	s = p
	goto i
j:
	Fn10091(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto k
	}
a:
	return 0
l:
	v = u
	goto m
n:
	Fn10097(m, y, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	h = 25636024
	B = W
	goto o
e:
	D = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	b = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, x, C, D, D, l0+aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ae&64 != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	E = af - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+ah != b {
		goto q
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if am != 10 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K == 1 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = K - 1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	L = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if L&65280 == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	goto b
p:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	c = 0
	C = X
	goto e
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F&65280 == 0 {
		f = b
		goto f
	}
	if F&255 == 10 {
		goto s
	}
	j = b
t:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
	f = j
f:
	at = *(*int64)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(J))) = at
	goto b
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = G + 8
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	if ai == 0 {
		f = H
		goto f
	}
	j = H
	goto t
r:
	au = *(*int64)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn9481(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, D, k, E, F, g, r, s, G, H, h, I, b, t, u int32
	var J, v, i, K, L, w, N, d, l, O, P, n, Q, R, S, e int32
	var T, U, j, V, W, X, Y, Z, x, aa, ab, y, ac, ad, z, ae int32
	var o, af, A, ag, f, ah, p, q, ai, B, aj, ak, al int32
	var am int64
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if E == 12 {
		goto g
	}
	g = k
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + r
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if G == 0 {
		goto i
	}
	h = s
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + I
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if t != 8 {
		goto k
	}
	v = g
l:
	i = *(*int32)(unsafe.Add(a, uint32(v)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if K == 6 {
		goto m
	}
	w = Fn11646(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = w
	l = w
n:
	O = *(*int32)(unsafe.Add(a, uint32(i)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+36))
	n = m.T0[P].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l, 5, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch Z {
	case 0:
		goto p
	default:
		x = n
	case 15:
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = x
b:
	if d == 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aa&64 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = l0 + ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if ae == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	A = af - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	if A != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ah != 12 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+4))
	B = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if B&65280 == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
e:
	Fn11795(m, o)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return al + 28
g:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	g = F
	goto h
i:
	Fn10097(m, r, l0)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		h = 25636024
		goto j
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
k:
	if t != 10 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if J != 8 {
		goto f
	}
	v = u + 8
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	l = L
	goto n
o:
	R = *(*int32)(unsafe.Add(a, uint32(i)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	e = m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l, 5, c, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == e {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	if Y == 0 {
		x = e
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if U != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V != 1 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(j)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(e))) = am
	Fn9481(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
}
func Fn10784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, Q, R, S, b, T, U, V, n, u, v, W, o, w, x, X int32
	var Y, Z, aa, ab, y, ac, ad, ae, af, c, ag, ah, ai, aj, ak, p int32
	var al, am, z, an, ao, ap, A, B, i, aq, C, ar, q, r, D, E int32
	var F, j, G, k, H, as, at, au, av, I, J, aw, ax, g, e, l int32
	var ay, K, az, aA, L, N, O, s, aB, t, aC, aD, d, P, aE, f int32
	var aF int32
	h = 0
	Q = m.G0
	m.G0 = Q - 32
	R = m.G0
	if R < h {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = Fn10044(m, 0, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + V
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if u != 6 {
		goto i
	}
	o = n
j:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if x == 0 {
		goto k
	}
	X = m.T0[x].(func(*base.Module, int32, int32) int32)(m, b, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = X
l:
	if c == 0 {
		goto m
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ak != 2 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if p&1 != 0 {
		goto n
	}
	z = p
o:
	if z != 0 {
		goto f
	}
	Fn10109(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
f:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ao&16 == 0 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = 1
	if uint32(I) < uint32(av&15-I) {
		g = b
		e = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aw != 8 {
		g = J
		e = h
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(J)+16))
	g = ax
	e = h
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+44))
	K = l + ay + 3
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if az != 1 {
		goto q
	}
	O = K
r:
	s = O << 4
	aB = *(*int32)(unsafe.Add(a, _consts[56]))
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(aB-t) < uint32(s) {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = t + s
	d = t
	P = e
t:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aE
	f = l1 + 28
b:
	aF = m.G0
	m.G0 = aF + 32
	return f
g:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = U
	goto b
k:
	ae = Fn11576(m, b, w, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = ae
	goto l
d:
	y = 0
	Fn11869(m, y, 8757181, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ad
	goto b
u:
	Fn10093(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	if aa == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ab
	goto b
i:
	switch u {
	case 0:
		goto u
	default:
		goto d
	case 10:
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if W != 6 {
		goto d
	}
	o = v + 8
	goto j
m:
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
	if ag == 0 {
		goto v
	}
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aj
	goto b
v:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn10083(m, b, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto w
n:
	al = *(*int32)(unsafe.Add(a, _consts[44]))
	am = *(*int32)(unsafe.Add(a, uint32(al+p)))
	z = am
	goto o
p:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ap != 8 {
		goto x
	}
	A = 776
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if b == i {
		goto y
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aq&1 != 0 {
		goto z
	}
	F = i
A:
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(j == b)
	if j == b {
		k = G
		goto e
	}
	if j != 0 {
		F = j
		goto A
	}
	k = G
e:
	H = k
B:
	if H != 0 {
		as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = as
		e = A
		goto c
	}
x:
	Fn10084(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = au
	goto b
y:
	g = B
	e = A
	goto c
z:
	C = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if C == 0 {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+288))
	q = ar
	r = C - 1
D:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	E = base.B2i32(D == b)
	if D == b {
		k = E
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto D
	}
	k = E
	goto e
C:
	H = 0
	goto B
q:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(L) < uint32(l) {
		goto E
	}
	N = l
F:
	O = aA + K - N
	goto r
E:
	N = L
	goto F
s:
	aC = Fn10053(m, s)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
	P = e | 262144
	goto t
}
func Fn10826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ap, F, G, i, aq, b, ar, as, H, v, I, J, f, at, au, av int32
	var aw, ax, ay, j, az, aA, K, aB, L, N, aC, O, aD, c, aE, k int32
	var aF, P, aG, w, x, Q, R, S, l, T, n, U, V, o, aH, aI int32
	var W, aJ, X, Y, aK, Z, aL, d, aM, p, aN, aa, aO, y, z, ab int32
	var ac, ad, q, ae, r, af, A, g, aP, aQ, aR, ag, h, B, aS, aT int32
	var C, aU, aV, ah, ai, e, aW, s, aX, aj, aY, D, E, ak, al, am int32
	var t, an, u, ao, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	G = F - 12
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if int32(uint32(i)>>(uint(ar)%32))&1 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if i&29360128 == 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if as != 8 {
		goto c
	}
	H = F - 16
	if i&4194304 != 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(H)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aH&32 != 0 {
		goto n
	}
	Z = Fn10044(m, o, 388)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if Z == 0 {
		goto c
	}
	d = Z
j:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if p == d {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aN&1 != 0 {
		goto o
	}
	ad = p
p:
	q = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = base.B2i32(q == d)
	if q == d {
		r = ae
		goto d
	}
	if q != 0 {
		ad = q
		goto p
	}
	r = ae
d:
	af = r
q:
	if af != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(G)))
	if A&4096 != 0 {
		goto r
	}
s:
	if A&32768 == 0 {
		goto e
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aR != 8 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[31]))
	if ag == 0 {
		goto f
	}
	h = ag
t:
	B = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if aS == 8 {
		goto u
	}
	if B != 0 {
		ai = B
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C != 0 {
		goto w
	}
x:
	ah = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if ah != 0 {
		h = ah
		goto t
	}
f:
	ai = 0
v:
	e = ai
y:
	if e == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	if s == e {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aX&1 != 0 {
		goto z
	}
	am = s
A:
	t = *(*int32)(unsafe.Add(a, uint32(am)+8))
	an = base.B2i32(t == e)
	if t == e {
		u = an
		goto g
	}
	if t != 0 {
		am = t
		goto A
	}
	u = an
g:
	ao = u
B:
	if ao != 0 {
		goto a
	}
e:
	aZ = *(*int32)(unsafe.Add(a, _consts[31]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a2 = Fn10057(m, A, b, int32(uint32(a1)>>31), 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if a2 != 0 {
		goto a
	}
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn10070(m, a8, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	return ba
l:
	return l1 + 28
a:
	return l1 + 28
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	a6 = Fn10069(m, v, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	if a6 == 0 {
		goto C
	}
	goto a
m:
	v = *(*int32)(unsafe.Add(a, uint32(H)))
	if i&524288 != 0 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if I == 0 {
		goto c
	}
	J = v + 4
	f = J
E:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	if at&8 != 0 {
		goto F
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if az&32 != 0 {
		goto G
	}
	O = Fn10044(m, j, 388)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if O == 0 {
		goto h
	}
	c = O
k:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if k == c {
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aF&1 != 0 {
		goto H
	}
	S = k
I:
	l = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = base.B2i32(l == c)
	if l == c {
		n = T
		goto i
	}
	if l != 0 {
		S = l
		goto I
	}
	n = T
i:
	U = n
J:
	if U != 0 {
		goto a
	}
h:
	V = f + 8
	if uint32(V) < uint32(J+I<<3) {
		f = V
		goto E
	}
	goto c
F:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+16))
	ax = Fn10069(m, au, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if ax == 0 {
		goto h
	}
	goto a
b:
	return 0
G:
	aA = *(*int32)(unsafe.Add(a, _consts[68]))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(int32(uint32(K-1)>>2)) < uint32(aA) {
		goto K
	}
L:
	N = Fn10036(m, j, 0, 128)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if N != 0 {
		c = N
		goto k
	}
	goto h
K:
	aB = *(*int32)(unsafe.Add(a, _consts[44]))
	L = *(*int32)(unsafe.Add(a, uint32(aB+K)))
	if L != 0 {
		c = L
		goto k
	}
	goto L
H:
	P = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if P == 0 {
		goto M
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)+288))
	w = aG
	x = P - 1
N:
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = base.B2i32(Q == c)
	if Q == c {
		n = R
		goto i
	}
	if x != 0 {
		w = w + 4
		x = x - 1
		goto N
	}
	n = R
	goto i
M:
	U = 0
	goto J
n:
	aI = *(*int32)(unsafe.Add(a, _consts[68]))
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(int32(uint32(W-1)>>2)) < uint32(aI) {
		goto O
	}
P:
	Y = Fn10036(m, o, 0, 128)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if Y != 0 {
		d = Y
		goto j
	}
	goto c
O:
	aJ = *(*int32)(unsafe.Add(a, _consts[44]))
	X = *(*int32)(unsafe.Add(a, uint32(aJ+W)))
	if X != 0 {
		d = X
		goto j
	}
	goto P
o:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if aa == 0 {
		goto Q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+288))
	y = aO
	z = aa - 1
R:
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	ac = base.B2i32(ab == d)
	if ab == d {
		r = ac
		goto d
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto R
	}
	r = ac
	goto d
Q:
	af = 0
	goto q
r:
	g = 0
	aP = Fn9626(m, b, g, g, g, g, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP != 0 {
		goto a
	}
	goto s
u:
	aT = *(*int32)(unsafe.Add(a, uint32(B)+16))
	e = aT
	goto y
w:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aU != 1 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aV != 0 {
		goto f
	}
	goto x
z:
	aj = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if aj == 0 {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+288))
	D = aY
	E = aj - 1
T:
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	al = base.B2i32(ak == e)
	if ak == e {
		u = al
		goto g
	}
	if E != 0 {
		D = D + 4
		E = E - 1
		goto T
	}
	u = al
	goto g
S:
	ao = 0
	goto B
}
func Fn10941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, x, y, z, A, B, l, c, f, C, D, n, E, F, d, G int32
	var H, o, I, J, e, p, g, h, K, q, L, N, O, r, P, Q int32
	var i, j, R, s, S, T, k, U, t, V, u, W, X, Y, v, Z int32
	var aa, ab, w int32
	var ac, ad int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if x&2 != 0 {
		goto e
	}
	Fn11796(m, b+56)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + l
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	if D&16 != 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	e = c
	p = f
h:
	if p&255 == 10 {
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if O == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + Q
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	if s&65280 != 0 {
		goto j
	}
k:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if U == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if Y != 4 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v <= Z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
d:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
e:
	y = Fn10924(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return y
	}
a:
	return 0
f:
	switch f {
	case 0:
		goto n
	default:
	case 10:
		goto o
	}
p:
	d = Fn9460(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	ac = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ac
	o = d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto p
o:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	o = F
	goto q
g:
	Fn10097(m, l, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	e = 25636024
	p = J
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if q&65280 == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	goto b
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + ab
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 1
	goto m
}
func Fn11050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, g, w, x, y, z, h, A, i, B, C, D, E, j, F int32
	var G, H, e, I, J, k, K, l, L, N, n, d, O, o, P, Q int32
	var R, p, f, S, q, T, U, V, W, X, Y, c, r, Z, s, t int32
	var aa, ab, ac, u, ad, ae, af, ag, ah int32
	var ai int64
	_, _, _ = Y, aa, ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if D&8 != 0 {
		goto f
	}
	j = 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(h)+104))
	Fn11715(m, l0+z, A, i, B, C, b+48, j, 0, F, l1+20, v+g&-4, y, g&3, w)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if H&8 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if I&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	k = J - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto d
	}
	Fn11314(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if L&4 != 0 {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n&2097152 != 0 {
		goto j
	}
	if n&4194304 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = p - 48
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	q = S - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(p-44)))
	if U&-1008 != 0 {
		goto b
	}
	Fn11207(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if X&4 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = b
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	return ah + 28
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = E
	goto g
a:
	return 0
h:
	Fn11569(m, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	o = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q&-1008 != 0 {
		goto b
	}
	Fn11207(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
m:
	Fn11591(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
k:
	Fn11591(m, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
l:
	Y = 25636336
	c = *(*int32)(unsafe.Add(a, _consts[60]))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, _consts[60])) = r
	ai = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, _consts[57])) = ai
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = Z - c
	if s == 16384 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, _consts[61]))
	if 31 < uint32(u) {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, _consts[62]))
	if s != ad {
		goto e
	}
	ae = 25637460
	af = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	*(*int32)(unsafe.Add(a, _consts[61])) = u + 1
	*(*int32)(unsafe.Add(a, _consts[63])) = c
	goto c
n:
	t = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(t) <= 31 {
		goto o
	}
	Fn9438(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
o:
	aa = 25637468
	ab = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int32)(unsafe.Add(a, _consts[64])) = t + 1
	*(*int32)(unsafe.Add(a, _consts[65])) = c
	goto c
e:
	Fn9438(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, i, b, d, j, w, x, e, y, z, c, A, B, p, q, C int32
	var D, k, f, l, E, g, F, G, H, I, r, J, K, L, N, O int32
	var P, n, s, Q, t, R, S, T, h, U, V, u, W, X, Y, Z int32
	var aa int32
	var o int64
	v = m.G0
	i = v - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = d + 32
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 1 {
		goto b
	}
	e = Fn9490(m, b, 1, j, 24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z & -513
	k = e
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	f = k + d
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(l)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, _consts[69])) = l
	*(*int32)(unsafe.Add(a, _consts[70])) = l
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = E + 16
	F = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if F == l {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = d
	*(*int32)(unsafe.Add(a, _consts[81])) = g
	G = Fn11531(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn11470(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[82]))
	if r != 0 {
		goto f
	}
	n = g
	s = d
g:
	*(*int32)(unsafe.Add(a, _consts[72])) = n
	*(*int32)(unsafe.Add(a, _consts[73])) = n + s
	Q = *(*int32)(unsafe.Add(a, _consts[69]))
	if Q != 0 {
		goto h
	}
	t = n
i:
	*(*int32)(unsafe.Add(a, _consts[69])) = t
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if R&64 == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, _consts[74])) = l1
	T = 0
	*(*uint8)(unsafe.Add(a, _consts[75])) = uint8(T)
	*(*int32)(unsafe.Add(a, _consts[76])) = 1
	*(*int64)(unsafe.Add(a, _consts[77])) = 0
	h = *(*int32)(unsafe.Add(a, _consts[78]))
	if h != 0 {
		goto l
	}
m:
	m.G0 = i + 16
	return
b:
	c = Fn9485(m, j&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = B + 1
	if p != 0 {
		goto n
	}
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if C&64 != 0 {
		k = c
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D - 1
	k = c
	goto c
a:
	return
n:
	q = 16
	base.MemoryCopy(m, c+q, b+q, p)
	goto o
p:
	X = *(*int32)(unsafe.Add(a, _consts[83]))
	Y = Fn11526(m, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	Fn11865(m, 64, 8762352, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, _consts[72])) = g
	*(*int32)(unsafe.Add(a, _consts[73])) = g + d
	t = g
	goto i
f:
	J = *(*int32)(unsafe.Add(a, _consts[81]))
	K = *(*int32)(unsafe.Add(a, _consts[80]))
	L = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, 25640796, 25640800, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == -1 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, _consts[84]))
	P = *(*int32)(unsafe.Add(a, _consts[79]))
	n = P
	s = O
	goto g
j:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + 1
	goto k
l:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if U&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	u = V - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto d
	}
	Fn9438(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[78])) = 0
	goto m
}
func Fn11576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aE, g, x, e, Q, aF, aG, y, z, aH, R, A, S, l, n, aI int32
	var T, aJ, aK, U, B, V, C, o, aL, W, aM, c, aN, X, D, E int32
	var F, aO, Y, f, aP, aQ, Z, aa, G, H, ab, I, ac, aR, ad, h int32
	var aS, aT, J, aU, aV, ae, p, i, aW, af, aX, K, L, ag, ah, ai int32
	var q, aj, r, ak, aY, al, aZ, am, an, ao, a0, a1, a2, ap, j, a3 int32
	var a4, N, a5, a6, aq, s, k, a7, ar, a8, O, P, as, at, au, t int32
	var av, u, aw, a9, ax, ba, ay, az, aA, bb, b, bc, bd, aB, be, bf int32
	var bg, bh, bi, v, bj, w, bk, bl, aC, bm, aD, bn, d int32
	_ = aF
	aE = m.G0
	g = aE - 16
	m.G0 = g
	x = l0 + 44
	if l2 != 0 {
		goto s
	}
	W = Fn11251(m, x, l1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if W == 0 {
		goto l
	}
	c = W
t:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aN&1 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[31]))
	if X != 0 {
		goto u
	}
v:
	f = 0
m:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == aP {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aQ&4 != 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z != 0 {
		goto w
	}
	aa = c
x:
	G = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if G != 0 {
		goto y
	}
z:
	if f == 0 {
		goto n
	}
	I = f
A:
	if I == G {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if ac != 0 {
		I = ac
		goto A
	}
n:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if aR == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, _consts[31]))
	if ad == 0 {
		goto e
	}
	h = ad
B:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if aS == 8 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if J != 0 {
		goto D
	}
E:
	ae = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if ae != 0 {
		h = ae
		goto B
	}
e:
	p = 0
F:
	if p == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if l0 != i {
		goto G
	}
	al = i
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(al)+216))
	an = aZ
I:
	ao = Fn11568(m, an, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if ao != 0 {
		b = ao
		goto f
	}
J:
	Fn11573(m, c, l1, f)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = g + 16
	return d
f:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bc&64 != 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+16)))
	if be&2 == 0 {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	Fn11863(m, 8192, 8476805, g)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[10]))
	if bi != 0 {
		goto o
	}
	d = b
	goto b
c:
	b = c
	goto f
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if a2 == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, _consts[31]))
	if ap == 0 {
		goto h
	}
	j = ap
M:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if a3 == 8 {
		goto N
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if N != 0 {
		goto O
	}
P:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if aq != 0 {
		j = aq
		goto M
	}
h:
	s = 0
Q:
	if s == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if l0 != k {
		goto R
	}
	ax = k
S:
	ba = *(*int32)(unsafe.Add(a, uint32(ax)+216))
	az = ba
T:
	aA = Fn11568(m, az, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if aA != 0 {
		b = aA
		goto f
	}
	d = 0
	goto b
s:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if Q == 0 {
		goto U
	}
	y = Q
V:
	z = *(*int32)(unsafe.Add(a, uint32(x)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = *(*int32)(unsafe.Add(a, uint32(z+(aH|y)<<2)))
	if R == -1 {
		goto W
	}
	A = R + z
	S = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if S == e {
		C = A
		goto p
	}
	l = A
	n = S
X:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aI != y {
		goto i
	}
	if n == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if T != aJ {
		goto i
	}
	aK = Fn27942(m, n+16, e+16, T)
	a = m.M
	if aK == 0 {
		C = l
		goto p
	}
i:
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U == -1 {
		goto Y
	}
	B = U + z
	V = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if V != e {
		l = B
		n = V
		goto X
	}
	C = B
p:
	o = C
q:
	if o == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	c = aL
	goto t
U:
	aF = Fn11765(m, e)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = aG
	goto V
W:
	o = 0
	goto q
Y:
	o = 0
	goto q
a:
	return 0
u:
	D = X
Z:
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if E != 0 {
		goto aa
	}
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if Y != 0 {
		D = Y
		goto Z
	}
	goto v
aa:
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aO != 1 {
		f = F
		goto m
	}
	if F != 0 {
		f = F
		goto m
	}
	goto ab
w:
	aa = Z
	goto x
y:
	H = G
ac:
	if H == f {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if ab != 0 {
		H = ab
		goto ac
	}
	goto z
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if am == 0 {
		goto J
	}
	an = am
	goto I
C:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	p = aT
	goto F
D:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aU != 1 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if aV != 0 {
		goto e
	}
	goto E
G:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aW&1 != 0 {
		goto ad
	}
	ai = i
ae:
	q = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(q == l0)
	if q == l0 {
		r = aj
		goto j
	}
	if q != 0 {
		ai = q
		goto ae
	}
	r = aj
j:
	ak = r
af:
	if ak == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	al = aY
	goto H
ad:
	af = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if af == 0 {
		goto ag
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+288))
	K = aX
	L = af - 1
ah:
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	ah = base.B2i32(ag == l0)
	if ag == l0 {
		r = ah
		goto j
	}
	if L != 0 {
		K = K + 4
		L = L - 1
		goto ah
	}
	r = ah
	goto j
ag:
	ak = 0
	goto af
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if ay != 0 {
		az = ay
		goto T
	}
	d = 0
	goto b
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	s = a4
	goto Q
O:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if a5 != 1 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if a6 != 0 {
		goto h
	}
	goto P
R:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if a7&1 != 0 {
		goto ai
	}
	au = k
aj:
	t = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = base.B2i32(t == l0)
	if t == l0 {
		u = av
		goto k
	}
	if t != 0 {
		au = t
		goto aj
	}
	u = av
k:
	aw = u
ak:
	if aw == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ax = a9
	goto S
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if ar == 0 {
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+288))
	O = a8
	P = ar - 1
am:
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	at = base.B2i32(as == l0)
	if as == l0 {
		u = at
		goto k
	}
	if P != 0 {
		O = O + 4
		P = P - 1
		goto am
	}
	u = at
	goto k
al:
	aw = 0
	goto ak
o:
	v = 0
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if bj&4 == v {
		d = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if bk&64 != 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	aC = bl - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto r
	}
	Fn9438(m, w)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
r:
	if b == 25637016 {
		goto an
	}
	Fn9438(m, b)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	d = v
	goto b
K:
	Fn11574(m, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto o
L:
	d = b
	goto b
an:
	aD = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = aD
	*(*int32)(unsafe.Add(a, _consts[86])) = aD
	d = v
	goto b
}
func Fn11912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var af, b, E, F, o, p, q, ag, G, H, I, r, c, s, d, t int32
	var ah, ai, u, J, K, L, j, k, aj, ak, al, N, v, O, w, P int32
	var x, Q, y, am, f, an, ao, e, ap, R, aq, z, ar, g, as, at int32
	var au, l, S, av, T, aw, ax, ay, A, h, az, aA, aB, aC, U, aD int32
	var V, aE, n, aF, aG, aH, aI, W, aJ, X, aK, aL, aM, aN, aO, Y int32
	var aP, Z, aQ, B, aR, i, aS, aT, aU, C, aa, aV, D, aW, aX int32
	var ab, ac, ad, ae, aY, aZ, a0 int64
	_, _, _, _, _ = an, at, aB, aH, aT
	af = m.G0
	b = af - 32
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	if l2 == 0 {
		goto d
	}
	E = b + 12
	if E != 0 {
		goto i
	}
	F = l2 + 24
j:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	if o != 0 {
		goto k
	}
	p = 0
l:
	if p == 0 {
		goto d
	}
	q = p
m:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 6 <= uint32(ag) {
		goto n
	}
o:
	N = b + 12
	if N != 0 {
		goto p
	}
	v = l2 + 24
q:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto s
	}
	P = 0
t:
	x = P
u:
	if x != 0 {
		q = x
		goto m
	}
d:
	Q = 16
	y = b + Q
	am = m.G0
	f = am - Q
	m.G0 = f
	if y != 0 {
		goto v
	}
w:
	m.G0 = f + 16
	aY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	e = Fn121(m, 8557084, 14, aY, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R == 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(R)+12))
	z = aq + 6
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(ar) {
		l = z
		goto e
	}
	g = z
y:
	if l1 != 0 {
		goto z
	}
	at = Fn11736(m, l0, g, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	l = g
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(S)+12))
	T = S + av
	aw = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aw
	ax = int32(*(*uint16)(unsafe.Add(a, _consts[88])))
	*(*uint16)(unsafe.Add(a, uint32(T)+20)) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = l
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = A + l
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(az) {
		goto f
	}
	if l1 != 0 {
		goto A
	}
	aB = Fn11736(m, l0, h, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	if A != 0 {
		goto B
	}
C:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = h
	n = h + 6
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(aF) {
		goto g
	}
	if l1 != 0 {
		goto D
	}
	aH = Fn11736(m, l0, n, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	X = W + aJ
	aK = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aK
	aL = int32(*(*uint16)(unsafe.Add(a, _consts[90])))
	*(*uint16)(unsafe.Add(a, uint32(X)+20)) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = n
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aN&64 != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = aO - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto b
	}
	Fn9438(m, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Z == 0 {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	B = aQ + 19
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(B) < uint32(aR) {
		C = B
		goto h
	}
	i = B
F:
	if l1 != 0 {
		goto G
	}
	aT = Fn11736(m, l0, i, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	C = i
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	D = aa + aV
	aZ = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = aZ
	a0 = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = a0
	aW = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(D)+31)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = C
	m.G0 = b + 32
	return
i:
	F = E
	goto j
k:
	p = o + 8
	goto l
n:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = 9157622
	I = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if I != 0 {
		goto H
	}
	L = H
I:
	j = L
	k = 0
c:
	aj = Fn27806(m, k)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	al = Fn27806(m, ak)
	a = m.M
	if aj-al == 0 {
		goto b
	}
	goto o
H:
	r = G + 1
	c = H
	s = 4
	d = I
J:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if t == 0 {
		j = c
		k = d
		goto c
	}
	if s == 0 {
		j = c
		k = d
		goto c
	}
	if d != t {
		goto K
	}
L:
	u = 1
	J = c + u
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if K != 0 {
		r = r + u
		c = J
		s = s - u
		d = K
		goto J
	}
	L = J
	goto I
K:
	ah = Fn27806(m, d)
	a = m.M
	ai = Fn27806(m, t)
	a = m.M
	if ah != ai {
		j = c
		k = d
		goto c
	}
	goto L
p:
	v = N
	goto q
r:
	x = 0
	goto u
s:
	P = w + 8
	goto t
v:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	an = Fn27713(m, 0, 1000, f+8)
	a = m.M
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ad = 1000000000
	ae = base.I64_div_u_s(ac, ad)
	*(*int64)(unsafe.Add(a, uint32(y))) = ae
	ao = base.I32_div_u_s(base.I32_wrap_i64(ac-ae*ad), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(ao)
	goto w
a:
	return
x:
	g = 6
	goto y
z:
	Fn11737(m, l0, g)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = g
	goto e
A:
	Fn11737(m, l0, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
B:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = 16
	base.MemoryCopy(m, U+aD+V, e+V, A)
	goto C
D:
	Fn11737(m, l0, n)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto g
E:
	i = 19
	goto F
G:
	Fn11737(m, l0, i)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	C = i
	goto h
}
func Fn12264(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, L, f, c, N, O, y, o, z, p, q, A, B, r, C, s int32
	var D, E, h, g, i, F, t, G, j, u, H, I, J, P, v, w int32
	var x, K, Q, R, a, k, l, S, n, T, d int32
	e = 0
	L = m.G0
	f = L - 32
	m.G0 = f
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == e {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if N != 38 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if O != 35 {
		goto f
	}
	y = c + 2
	o = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if o == 59 {
		goto i
	}
	if o != 120 {
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if E == 59 {
		goto k
	}
	h = e
	g = E
	i = c + 3
l:
	F = 255
	t = g & F
	G = 48
	if uint32((g-G)&F) <= 9 {
		j = t + h<<4 - G
		goto g
	}
	if uint32((g-97)&255) <= 5 {
		j = h<<4 + t - 87
		goto g
	}
	if 5 < uint32((g-65)&255) {
		goto m
	}
	j = h<<4 + t - 55
g:
	if 1114112 <= j {
		goto n
	}
	u = j
o:
	H = i + 1
	I = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if I != 59 {
		h = u
		g = I
		i = H
		goto l
	}
	a = u
	k = i + 2
c:
	*(*int32)(unsafe.Add(b, uint32(l1))) = k
	if 1114112 <= a {
		goto p
	}
	if a <= 255 {
		goto q
	}
	if uint32(a-65536) < 4294957056 {
		goto r
	}
	if 8190 <= uint32(a-57344) {
		goto d
	}
	d = a
a:
	m.G0 = f + 32
	return d
h:
	d = e
	goto a
f:
	Fn12329(m, l0, 8, 0)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	d = e
	goto a
m:
	K = 0
	Fn12329(m, l0, 6, K)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	a = K
	k = i
	goto c
e:
	a = v
	k = w + x
	goto c
i:
	v = e
	w = 1
	x = y
	goto e
s:
	J = 0
	Fn12329(m, l0, 7, J)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	v = J
	w = 0
	x = q
	goto e
j:
	z = e
	p = o
	q = y
t:
	if 9 < uint32((p-48)&255) {
		goto s
	}
	A = 1114112
	B = z*10 + p&255 - 48
	if A <= B {
		goto u
	}
	r = B
v:
	C = 1
	s = q + C
	D = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if D != 59 {
		z = r
		p = D
		q = s
		goto t
	}
	v = r
	w = C
	x = s
	goto e
u:
	r = A
	goto v
k:
	a = e
	k = c + 4
	goto c
n:
	u = 1114112
	goto o
b:
	return 0
p:
	*(*int32)(unsafe.Add(b, uint32(f))) = a
	l = 0
	Fn12326(m, l0, 1, 9, 3, l, l, l, a, 9307680, f)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	d = l
	goto a
d:
	*(*int32)(unsafe.Add(b, uint32(f)+16)) = a
	n = 0
	Fn12326(m, l0, 1, 9, 3, n, n, n, a, 9324982, f+16)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	d = n
	goto a
q:
	if 31 < a {
		goto w
	}
	if 13 < uint32(a) {
		goto d
	}
	if int32(1)<<(uint(a)%32)&9728 == 0 {
		goto d
	}
	d = a
	goto a
w:
	d = a
	goto a
r:
	d = a
	goto a
}
func Fn12686(m *base.Module) int32 {
	a := m.M
	var t, u, b, v, i, w, j, x, f, y, k, l, c, z, g, n int32
	var A, o, B, C, p, D, E, q, F, d, G, h, H int32
	var e, r, s int64
	Fn12395(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	b = m.T0[u].(func(*base.Module, int32) int32)(m, 520)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	return 0
a:
	return 0
d:
	base.MemoryFill(m, b, int32(0), int32(520))
	i = Fn12151(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto f
	}
	k = j
g:
	l = 0
	base.MemoryFill(m, k, l, int32(128))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == l {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8781
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = e
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8786
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8802
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8798
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 8796
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8795
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 8794
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8793
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 8792
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4294967296
	n = 8779
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8778
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8800
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 8799
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8811
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	o = m.T0[A].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o
	if o == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = r
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	p = m.T0[C].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	if p == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	q = m.T0[E].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 10
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8776
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8777
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b
	h = b + 72
	if h != 0 {
		goto h
	}
i:
	return b
b:
	Fn12355(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
f:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	f = m.T0[x].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		goto b
	}
	k = f
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	goto i
}
func Fn12916(m *base.Module, l0 int32) {
	a := m.M
	var f, u, v, g, w, h, x, i, y, j, z, k, A, l, B, n int32
	var C, o, D, b, E, c, p, F, G, H, q, I, r, J, K, L int32
	var N, d, s, O, P, e, t, Q, R, S, T, U, V, W int32
	f = 0
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < f {
		goto d
	}
	if l0 != 0 {
		goto e
	}
f:
	W = m.G0
	m.G0 = W + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g != 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h != 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i != 0 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto m
	}
n:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto o
	}
p:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l != 0 {
		goto q
	}
r:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if n != 0 {
		goto s
	}
t:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o != 0 {
		goto u
	}
v:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b != 0 {
		goto w
	}
x:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[O].(func(*base.Module, int32))(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	e = s
y:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto y
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn12153(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[U].(func(*base.Module, int32))(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
g:
	Fn12220(m, g, 0)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto h
	}
a:
	return
i:
	Fn12220(m, h, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto j
k:
	Fn12220(m, i, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
m:
	Fn12220(m, j, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto n
o:
	Fn12220(m, k, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto p
q:
	Fn12220(m, l, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto r
s:
	Fn12220(m, n, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto t
u:
	Fn12220(m, o, 8879)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto v
w:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < E {
		goto z
	}
A:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != 0 {
		goto B
	}
c:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[L].(func(*base.Module, int32))(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto x
z:
	c = 0
	p = f
C:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F+c)))
	Fn12918(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	q = p + 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q < I {
		c = c + 4
		p = q
		goto C
	}
	goto A
B:
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[J].(func(*base.Module, int32))(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12918(m *base.Module, l0 int32) {
	a := m.M
	var e, n, b, f, o, p, q, r, g, s, c, h, t, u, v, w int32
	var i, d, j, x, y, z, k, A, B, l, C, D, E int32
	if l0 != 0 {
		goto g
	}
h:
	return
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == 0 {
		goto b
	}
	Fn12919(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto i
	}
j:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g == 0 {
		goto c
	}
	Fn12919(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 0 {
		goto k
	}
l:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		goto m
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if z != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto e
	}
	Fn12417(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if l == 0 {
		goto f
	}
	Fn12916(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto h
	}
a:
	return
i:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[o].(func(*base.Module, int32))(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto j
k:
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[t].(func(*base.Module, int32))(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto l
m:
	d = i
n:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[x].(func(*base.Module, int32))(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j != 0 {
		d = j
		goto n
	}
	goto d
	goto d
}
func Fn13172(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, F, n, G, d, H, I, J, K, i, L, N, c, O, o int32
	var p, P, q, r, Q, R, S, T, U, V, s, t, u, j, g, v int32
	var W, e, X, w, Y, x, Z, aa, y, ab, ac, ad, ae, af, f, z int32
	var ag, A, ah, ai, aj, ak, k, B, al, C, am, D int32
	var h, l int64
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	b = m.T0[E].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	D = 0
h:
	return D
a:
	return 0
g:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if l0 == n {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	d = m.T0[G].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d == 0 {
		goto i
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 10
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if K == 18 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(am+C<<2))) = l0
d:
	D = b
	goto h
i:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[I].(func(*base.Module, int32))(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if L == 18 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	c = m.T0[N].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if c != 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 0 {
		goto o
	}
p:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[aj].(func(*base.Module, int32))(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return 0
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(al+B<<2))) = k
	goto d
k:
	k = l0
	goto c
l:
	k = l0
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	k = c
	goto c
m:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 18
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto q
	}
r:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto e
	}
	r = Fn12622(m, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	if r != 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[S].(func(*base.Module, int32))(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
s:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
q:
	p = Fn12622(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	if p == 0 {
		goto s
	}
	goto r
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < t {
		goto t
	}
	A = s
u:
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[ah].(func(*base.Module, int32))(m, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto p
t:
	u = 0
	j = u
	g = t
	v = u
v:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(W+j)))
	if e == 0 {
		f = g
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if X != 18 {
		f = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == 0 {
		f = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if Y == 18 {
		f = g
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x != 0 {
		goto w
	}
x:
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != 0 {
		goto y
	}
f:
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[ad].(func(*base.Module, int32))(m, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	f = af
b:
	z = v + 1
	if z < f {
		j = j + 4
		g = f
		v = z
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = ag
	goto u
w:
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[Z].(func(*base.Module, int32))(m, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto x
y:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[ab].(func(*base.Module, int32))(m, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn13365(m *base.Module, l0 int32) {
	a := m.M
	var g, n, o, p, q, h, c, i, j, d, r, s, t, e, k, l int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, f, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as int32
	var b int64
	g = 0
	if l0 == g {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto b
	}
	Fn13355(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+932))
	Fn15598(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+932)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if h != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+640)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if l != 0 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	Fn13508(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	Fn13507(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	Fn15841(m, z, 8987442, 3855)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	Fn16460(m, B, 9020)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	Fn15841(m, D, 8987442, 3857)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	Fn15843(m, F, G, 8987442, 3858)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	Fn15841(m, I, 8987442, 3859)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	Fn15841(m, K, 8987442, 3860)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	Fn15841(m, N, 8987442, 3861)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn13357(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+908))
	Fn15841(m, Q, 8987442, 3863)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+916))
	Fn15841(m, S, 8987442, 3864)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if f != 0 {
		goto g
	}
h:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+708))
	Fn15841(m, X, 8987442, 3868)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l0 != 0 {
		goto i
	}
j:
	base.MemoryFill(m, l0+224, int32(0), int32(716))
b:
	return
a:
	return
c:
	c = l0 + 616
	i = h
	j = g
k:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto l
	}
	e = i
m:
	k = j + 1
	if uint32(k) < uint32(e) {
		c = c + 4
		i = e
		j = k
		goto k
	}
	goto d
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+612))
	if d == r {
		goto n
	}
o:
	Fn15598(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	e = t
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = 0
	goto o
e:
	Fn15598(m, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = 0
	goto f
g:
	U = *(*int32)(unsafe.Add(a, uint32(f)+76))
	Fn14941(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15841(m, f, 8977292, 662)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto h
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	Fn15841(m, Z, 8978638, 65)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2692))
	Fn15841(m, ab, 8978638, 66)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	Fn14339(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2664))
	Fn14339(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	Fn14339(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	Fn14339(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	Fn14339(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+2680))
	Fn14339(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	Fn14339(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+2688))
	Fn14339(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2696)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2688)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2680)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2672)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2664)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2656)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2648)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+2640)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+2696)) = 1024
	goto j
}
func Fn13536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, S, d, u, b, T, U, V, v, W, X, w, e, j, f, k int32
	var x, y, Y, z, g, Z, A, aa, ab, B, C, D, h, l, E, ac int32
	var ad, F, G, ae, n, H, c, o, I, J, K, L, af, p, ag, N int32
	var ah, O, ai, q, r, i, P, Q, aj, ak, s, al, R, am, an, ao int32
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(t)+608))
	if S != 0 {
		goto d
	}
e:
	return 1
d:
	d = Fn27955(m, l0)
	a = m.M
	u = d + (l3+l5)<<1 + 3
	b = Fn15838(m, u, 8987124, 7278)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	if d != 0 {
		goto g
	}
h:
	X = 32
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(X)
	w = l3 & 62
	e = l2
	j = d
i:
	f = j + b
	k = 2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	y = 15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x&y)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(f+k))) = uint8(Y)
	z = 1
	g = 4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x)>>(uint(g)%32)))+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(Z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(A&y)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(f+g))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(g)%32)))+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(f+3))) = uint8(ab)
	B = j + g
	C = e + k
	D = w - k
	if D != 0 {
		w = D
		e = C
		j = B
		goto i
	}
	h = B + b
	l = h + 1
	if l3&1 == 0 {
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(E)>>4))+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E&15)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(ad)
	F = l
	G = h + 3
k:
	ae = 32
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ae)
	n = F + 3
	if l5 == 0 {
		s = n
		goto b
	}
	H = 0
	if l5 != 1 {
		goto l
	}
	i = n
	P = H
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+l4))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(Q&15)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(Q)>>4))+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ak)
	s = i + 2
b:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(al)
	R = *(*int32)(unsafe.Add(a, uint32(t)+608))
	if R != 0 {
		goto n
	}
c:
	Fn15843(m, b, u, 8987124, 7301)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto e
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8987124, 7279, 8459024)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	Fn13931(m, l1, 80, 524303, v, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
g:
	base.MemoryCopy(m, b, l0, d)
	goto h
j:
	F = h - 1
	G = l
	goto k
l:
	c = n
	o = H
o:
	I = 1
	J = o + l4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	L = 15
	af = int32(*(*uint8)(unsafe.Add(a, uint32(K&L)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(c+I))) = uint8(af)
	p = 4
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(p)%32)))+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ag)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(J+I))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(N&L)+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(ah)
	O = 2
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(p)%32)))+uint32(_consts[94]))))
	*(*uint8)(unsafe.Add(a, uint32(c+O))) = uint8(ai)
	q = c + p
	r = o + O
	if l5&-2 != r {
		c = q
		o = r
		goto o
	}
	if l5&1 == 0 {
		s = q
		goto b
	}
	i = q
	P = r
	goto m
n:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.T0[R].(func(*base.Module, int32, int32))(m, am, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13589(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, D, i, j, k, E, F, g, l, G, n, o, H, h, p, I int32
	var q, r, J, s, t, K, L, N, u, v, O, w, P, x, Q, y int32
	var z, R, A, S, B, T, e, f, U, V, C, W, X, d int32
	var c int64
	b = Fn15838(m, 808, 8976840, 139)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	d = 0
d:
	if d != 0 {
		goto h
	}
i:
	return d
a:
	return 0
f:
	base.MemoryCopy(m, b, l0, int32(792))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = i
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+772)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+788)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+796)) = 4294967296
	j = 524303
	k = b + 728
	E = Fn15809(m, 2, b, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	if g != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+676))
	if n == 0 {
		goto e
	}
	o = Fn16839(m, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = o
	if o != 0 {
		goto e
	}
	e = 195
	f = 524299
c:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8976840, e, 8642334)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 20, f, C, C)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	Fn13588(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto g
j:
	e = 180
	f = j
	goto c
k:
	l = *(*int32)(unsafe.Add(a, uint32(g)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+112)) = l + 1
	if base.B2i32(0 < l) != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+672))
		*(*int32)(unsafe.Add(a, uint32(b)+672)) = G
		goto l
	}
	e = 186
	f = 524299
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	if h != 0 {
		goto m
	}
n:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if q != 0 {
		goto o
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	if s != 0 {
		goto q
	}
r:
	L = Fn15810(m, 2, k, l0+728)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if u != 0 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if w != 0 {
		goto v
	}
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+772))
	if y != 0 {
		goto x
	}
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	if A == 0 {
		d = b
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	B = Fn15855(m, A, S, 8976840, 256)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+776)) = B
	if B != 0 {
		d = b
		goto d
	}
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = p + 1
	if base.B2i32(0 < p) == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = I
	goto n
o:
	r = Fn15852(m, q, 8976840, 208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = r
	if r == 0 {
		goto b
	}
	goto p
q:
	t = Fn15852(m, s, 8976840, 213)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = t
	if t == 0 {
		goto b
	}
	goto r
s:
	e = 221
	f = j
	goto c
t:
	v = Fn15852(m, u, 8976840, 226)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = v
	if v == 0 {
		goto b
	}
	goto u
v:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+764))
	x = Fn15855(m, w, P, 8976840, 242)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+760)) = x
	if x == 0 {
		goto b
	}
	goto w
x:
	z = Fn15852(m, y, 8976840, 249)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+772)) = z
	if z == 0 {
		goto b
	}
	goto y
h:
	*(*int32)(unsafe.Add(a, uint32(d)+664)) = 0
	goto i
}
func Fn13732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, G, H, i, I, J, j, K, u, L, k, N, O, e, P int32
	var c, v, l, f, Q, R, w, S, x, y, b, g, n, o, T, U int32
	var z, V, W, A, B, C, h, p, d, D, E, X, Y, Z, F, aa int32
	var ab, ac int32
	var q, r int64
	s = 0
	if uint32(l1) < 2 {
		goto h
	}
	t = s
i:
	if t != 0 {
		c = s
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2500))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H != 0 {
		goto j
	}
	i = 12
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2484))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = G + (i + I) + base.B2i32(J == 772)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+50)))
	if K&2 != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	if u == 0 {
		e = j + 1104
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	k = 0
	N = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, L, 15, k, k, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	e = j + 1104
e:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if P&8 != 0 {
		c = e
		goto c
	}
	c = e + i + 80
c:
	v = 0
	if l1 == v {
		h = v
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 != 0 {
		goto l
	}
	f = c
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if f != Q {
		goto n
	}
	if l != 0 {
		x = l
		goto o
	}
p:
	w = Fn15838(m, f, 8979225, 196)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	x = w
o:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f
	y = 1
	if l1 == y {
		h = y
		goto b
	}
	b = l0 + 96
	g = 1
q:
	n = b - 8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != T {
		goto r
	}
	if o != 0 {
		A = o
		goto g
	}
s:
	z = Fn15838(m, c, 8979225, 196)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if z != 0 {
		A = z
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	if uint32(g) <= uint32(W) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+988)) = g
f:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8979225, 205, 8608935)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn13731(m, l0, -1, 524303)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return 0
h:
	t = l2
	goto i
j:
	i = 21
	goto k
d:
	e = j + 80
	goto e
a:
	return 0
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+988))
	if uint32(h) < uint32(p) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+988)) = l1
	return 1
l:
	f = l2
	goto m
n:
	Fn15841(m, l, 8979225, 190)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto p
v:
	h = l1
	goto b
g:
	B = 4
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b-B))) = r
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	*(*int64)(unsafe.Add(a, uint32(b+12))) = r
	*(*int64)(unsafe.Add(a, uint32(b+B))) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	C = g + 1
	if l1 != C {
		b = b + 28
		g = C
		goto q
	}
	goto v
r:
	Fn15841(m, o, 8979225, 190)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto s
t:
	d = p*28 + l0 + 32
	D = p
w:
	E = d + 20
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if X != 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn15841(m, Y, 8979225, 136)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	F = D - 1
	if uint32(h) < uint32(F) {
		d = d - 28
		D = F
		goto w
	}
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto y
}
func Fn13878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var N, d, u, e, O, P, f, Q, v, R, S, k, T, U, V, w int32
	var b, W, X, l, Y, h, Z, x, aa, ab, y, ac, ad, n, ae, o int32
	var af, ag, ah, z, ai, aj, ak, A, B, al, am, an, ao, C, ap, aq int32
	var ar, D, as, E, p, at, i, au, g, j, F, G, av, H, aw, I int32
	var ax, ay, q, r, s, J, az, aA, K, L, t, c int32
	N = m.G0
	d = N - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(u) < 2 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	f = O<<8 | P
	if u-2 != f {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	v = e + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + f
	if f != 0 {
		goto g
	}
d:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14960(m, 8977694, 121, 8823955)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
	Fn13931(m, l0, 50, 110, k, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = k
b:
	m.G0 = d + 16
	return c
g:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if U != 0 {
		goto e
	}
	if uint32(f) < 3 {
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	b = V | w<<8
	if f-3 == b {
		goto h
	}
e:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8977694, 139, 8823955)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = 0
	Fn13931(m, l0, 50, 110, l, l)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		c = l
		goto b
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	h = e + 5
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if Z != 0 {
		goto i
	}
j:
	if w != 0 {
		goto k
	}
	o = 0
	af = Fn27941(m, h, o, b)
	a = m.M
	if af != 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	Fn15841(m, aj, 8977694, 162)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2092)) = 0
	A = d + 4
	B = l0 + 2092
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn15841(m, al, 8744584, 516)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = Fn15853(m, an, ao, 8744584, 519)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C == 0 {
		goto m
	}
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2576)) = E
	c = E
	goto b
c:
	p = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	i = *(*int32)(unsafe.Add(a, uint32(at)+736))
	if i == p {
		t = p
		goto f
	}
	au = Fn27955(m, i)
	a = m.M
	if au != b {
		t = p
		goto f
	}
	g = 0
	if b == g {
		goto n
	}
	if b != 1 {
		goto o
	}
	s = g
	J = g
p:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h+s))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i+s))))
	K = J | (az ^ aA)
q:
	L = K
r:
	t = base.B2i32(L == 0)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+2576)) = t
	c = 1
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(x)+116))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+40)))
	if ab&8 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < 772 {
		goto c
	}
	if y == 65536 {
		goto c
	}
	goto j
k:
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8977694, 149, 8823955)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = 0
	Fn13931(m, l0, 112, 110, n, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = n
	goto b
l:
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8977694, 154, 8823955)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = 0
	Fn13931(m, l0, 112, 110, z, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = o
	goto b
m:
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8977694, 165, 8823955)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	D = 0
	Fn13931(m, l0, 80, 786691, D, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = o
	goto b
n:
	L = 0
	goto r
o:
	j = g
	F = g
s:
	G = h + j
	av = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = i + j
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G+I))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(H+I))))
	q = F | (av ^ aw) | (ax ^ ay)
	r = j + 2
	if b&-2 != r {
		j = r
		F = q
		goto s
	}
	if b&1 == 0 {
		K = q
		goto q
	}
	s = r
	J = q
	goto p
}
func Fn14334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, O, b, P, Q, h, i, j, z, e, k, l, A, R, n, S int32
	var o, B, C, D, T, E, f, g, p, q, r, s, F, t, d, u int32
	var v, c, w, G, H, U, V, W, X, x, I, J, K, Y, L, N int32
	y = 0
	O = m.G0
	b = O - 16
	m.G0 = b
	P = Fn14345(m, l0, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		return 0
	}
	if P != 0 {
		h = int32(1) << (uint(l4) % 32)
		if uint32(l4) <= 3 {
			if l1 <= 0 {
			} else {
				i = l2
				j = y
				for {
					z = 0
					e = i
					k = l3
					l = z
					A = z
					for {
						R = *(*int32)(unsafe.Add(a, uint32(e)))
						if k != 0 {
							n = 0
						} else {
							n = -1
						}
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
						S = *(*int32)(unsafe.Add(a, uint32(e+4)))
						if l|1 == l3 {
							o = -1
						} else {
							o = 0
						}
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
						B = S&o | (R&n | A)
						C = 2
						D = l + C
						if D != h {
							e = e + 8
							k = k - C
							l = D
							A = B
							continue
						}
						break
						break
					}
					T = *(*int32)(unsafe.Add(a, uint32(l0)))
					*(*int32)(unsafe.Add(a, uint32(T+j<<2))) = B
					E = j + 1
					if E != l1 {
						i = i + h<<2
						j = E
						continue
					}
					break
					break
				}
			}
		} else {
			if l1 <= 0 {
			} else {
				f = l4 - 2
				g = l3 >> (uint(f) % 32)
				if g != 0 {
					p = 0
				} else {
					p = -1
				}
				if g == 3 {
					q = -1
				} else {
					q = 0
				}
				if g == 2 {
					r = -1
				} else {
					r = 0
				}
				if g == 1 {
					s = -1
				} else {
					s = 0
				}
				F = 1
				t = F << (uint(f) % 32)
				d = 2
				u = l2
				v = y
				for {
					c = u
					w = (t - F) & l3
					G = 0
					H = t
					for {
						U = *(*int32)(unsafe.Add(a, uint32(c)))
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
						V = *(*int32)(unsafe.Add(a, uint32(c+t<<(uint(d)%32))))
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
						W = *(*int32)(unsafe.Add(a, uint32(c+d<<(uint(f)%32)<<(uint(d)%32))))
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
						X = *(*int32)(unsafe.Add(a, uint32(c+int32(3)<<(uint(f)%32)<<(uint(d)%32))))
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
						if w != 0 {
							x = 0
						} else {
							x = -1
						}
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
						I = x&(X&q|(W&r|(s&V|U&p))) | G
						J = 1
						K = H - J
						if K != 0 {
							c = c + 4
							w = w - J
							G = I
							H = K
							continue
						}
						break
						break
					}
					Y = *(*int32)(unsafe.Add(a, uint32(l0)))
					*(*int32)(unsafe.Add(a, uint32(Y+v<<2))) = I
					L = v + 1
					if L != l1 {
						u = u + h<<(uint(d)%32)
						v = L
						continue
					}
					break
					break
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		N = 1
	} else {
		N = 0
	}
	m.G0 = b + 16
	return N
}
func Fn14669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aK, b7, b8, j, b9, g, ca, h, r, s, t, cb, aL, cc, u, k int32
	var aM, aN, aO, v, aP, aQ, w, x, aR, aS, y, z, aT, A, B, aU int32
	var C, D, aV, aW, aX, aY, aZ, a0, a1, a2, cd, E, a3, a4, F, a5 int32
	var G, H, a6, I, J, a7, K, L, a8, a9, N, d, i, O, P, Q int32
	var ce, ba, cf, R, l, bb, bc, bd, S, be, bf, T, U, bg, bh, V int32
	var W, bi, X, Y, bj, Z, aa, bk, bl, bm, bn, bo, bp, bq, br, cg int32
	var ab, bs, bt, ac, bu, ad, ae, bv, af, ag, bw, ah, ai, bx, by, aj int32
	var bz, bA, bB, bC, b, e, ch, ak, ci, al, cj, am, ck, an, cl, ao int32
	var cm, n, cn, co, cp, bD, cq, cr, ap, bE, cs, ct, cu, aq, cv, bF int32
	var cw, bG, cx, bH, cy, bI, cz, bJ, cA, bK, bL, o, f, cB, cC, bM int32
	var cD, cE, ar, bN, cF, cG, cH, as, bO, bP, at, au, av, bQ, bR, bS int32
	var aw, bT, ax, ay, az, aA, bU, bV, bW, aB, bX, aC, bY, c, cI, bZ int32
	var cJ, b0, aD, cK, p, b1, q, aE, aF, b2, b3, cL, cM, aG, aH, aI int32
	var b4, cN, cO, aJ, cP, cQ, b5, b6 int32
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn14317(m, l1)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = s - 1
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if cb&4 != 0 {
		goto o
	}
	if s == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(cd+t<<2)))
	a3 = 0
	a4 = 16
	F = int32(uint32(E) >> (uint(a4) % 32))
	if F != 0 {
		goto q
	}
	a5 = a3
r:
	if F != 0 {
		goto s
	}
	G = E
t:
	H = int32(uint32(G) >> 8)
	if H != 0 {
		goto u
	}
	a6 = 0
v:
	if H != 0 {
		goto w
	}
	I = G
x:
	J = int32(uint32(I) >> 4)
	if J != 0 {
		goto y
	}
	a7 = 0
z:
	if J != 0 {
		goto A
	}
	K = I
B:
	L = int32(uint32(K) >> 2)
	if L != 0 {
		goto C
	}
	a8 = 0
D:
	if L != 0 {
		goto E
	}
	a9 = K
F:
	N = t<<5 | base.B2i32(E != a3) | a5 | a6 | a7 | a8 + base.B2i32(1 < uint32(a9))
d:
	d = -1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = P - 1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if ce&4 != 0 {
		goto G
	}
	if P == 0 {
		goto H
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(cg+Q<<2)))
	bs = 0
	bt = 16
	ac = int32(uint32(ab) >> (uint(bt) % 32))
	if ac != 0 {
		goto I
	}
	bu = bs
J:
	if ac != 0 {
		goto K
	}
	ad = ab
L:
	ae = int32(uint32(ad) >> 8)
	if ae != 0 {
		goto M
	}
	bv = 0
N:
	if ae != 0 {
		goto O
	}
	af = ad
P:
	ag = int32(uint32(af) >> 4)
	if ag != 0 {
		goto Q
	}
	bw = 0
R:
	if ag != 0 {
		goto S
	}
	ah = af
T:
	ai = int32(uint32(ah) >> 2)
	if ai != 0 {
		goto U
	}
	bx = 0
V:
	if ai != 0 {
		goto W
	}
	by = ah
X:
	aj = Q<<5 | base.B2i32(ab != bs) | bu | bv | bw | bx + base.B2i32(1 < uint32(by))
e:
	bz = 7
	bA = 8
	bB = base.I32_div_s(aj+bz, bA)
	bC = base.I32_div_s(N+bz, bA)
	if bC < bB {
		goto Y
	}
	b = bC
Z:
	e = Fn15743(m, 6, b, 8984415, 3114)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto b
	}
	if e == 0 {
		c = d
		goto a
	}
	ak = Fn14319(m, l1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto b
	}
	if ak == 0 {
		c = d
		goto a
	}
	al = Fn14319(m, l1)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto b
	}
	if al == 0 {
		c = d
		goto a
	}
	am = Fn14319(m, l1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	if am == 0 {
		c = d
		goto a
	}
	an = Fn14319(m, l1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	if an == 0 {
		c = d
		goto a
	}
	ao = Fn14319(m, l1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto b
	}
	if ao == 0 {
		c = d
		goto a
	}
	n = Fn14319(m, l1)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto b
	}
	if n == 0 {
		c = d
		goto a
	}
	co = Fn14800(m, l0, ak, al, am, l1)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto b
	}
	if co == 0 {
		c = d
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bD == 0 {
		c = d
		goto a
	}
	cq = Fn14807(m, l0, bD, an, ao, l1)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto b
	}
	if cq == 0 {
		c = d
		goto a
	}
	ap = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bE == ap {
		aq = ap
		goto f
	}
	cs = Fn14344(m, n, bE)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto b
	}
	if cs == 0 {
		aq = ap
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aq = base.B2i32(base.B2i32(cu == 0) == 0)
f:
	if aq == 0 {
		c = d
		goto a
	}
	if b < 0 {
		goto aa
	}
	cv = Fn14352(m, ak, e, b, 0, 1)
	a = m.M
	bF = cv
ab:
	if bF <= 0 {
		c = d
		goto a
	}
	if b < 0 {
		goto ac
	}
	cw = Fn14352(m, al, b+e, b, 0, 1)
	a = m.M
	bG = cw
ad:
	if bG <= 0 {
		c = d
		goto a
	}
	if b < 0 {
		goto ae
	}
	cx = Fn14352(m, am, e+b<<1, b, 0, 1)
	a = m.M
	bH = cx
af:
	if bH <= 0 {
		c = d
		goto a
	}
	if b < 0 {
		goto ag
	}
	cy = Fn14352(m, an, e+b*3, b, 0, 1)
	a = m.M
	bI = cy
ah:
	if bI <= 0 {
		c = d
		goto a
	}
	if b < 0 {
		goto ai
	}
	cz = Fn14352(m, ao, e+b<<2, b, 0, 1)
	a = m.M
	bJ = cz
aj:
	if bJ <= 0 {
		c = d
		goto a
	}
	if b < 0 {
		goto ak
	}
	cA = Fn14352(m, n, e+b*5, b, 0, 1)
	a = m.M
	bK = cA
al:
	if bK <= 0 {
		c = d
		goto a
	}
	bL = b * 6
	o = -1312
am:
	f = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	if cB != b8 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b != cC {
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	if base.B2i32(aK <= 0)|base.B2i32(aK == bM) == 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if cE == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bN == 1 {
		goto an
	}
ao:
	as = base.B2i32(ar|bN == 0)
h:
	if as == 0 {
		goto c
	}
g:
	bO = f + 16
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bP == 0 {
		goto i
	}
	if j == 0 {
		goto i
	}
	if bP != j {
		goto c
	}
	at = 0
	if j == at {
		ax = at
		goto j
	}
	au = bO
	av = b9
	bQ = j
ap:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bR == bS {
		goto aq
	}
	ax = bR - bS
j:
	if ax != 0 {
		goto c
	}
i:
	ay = 0
	if bL == ay {
		aC = ay
		goto k
	}
	az = e
	aA = bO + cD
	bU = bL
ar:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bV == bW {
		goto as
	}
	aC = bV - bW
k:
	if aC == 0 {
		c = bM
		goto a
	}
c:
	bY = o + 16
	if bY != 0 {
		o = bY
		goto am
	}
	c = 0
a:
	Fn15841(m, e, 8984415, 3175)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto b
	}
	if l1 != 0 {
		goto at
	}
l:
	return c
b:
	return 0
o:
	aL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < aL {
		goto au
	}
	a1 = r
av:
	if s != 0 {
		goto aw
	}
	a2 = 0
ax:
	N = a2
	goto d
au:
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	u = cc
	k = t
	aM = r
	aN = aL
	aO = r
ay:
	if k != 0 {
		goto az
	}
	v = -1
aA:
	aP = 0
	aQ = 16
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	x = int32(uint32(w) >> (uint(aQ) % 32))
	if x != 0 {
		goto aB
	}
	aR = aP
aC:
	aS = 0
	if x != 0 {
		goto aD
	}
	y = w
aE:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto aF
	}
	aT = aS
aG:
	if z != 0 {
		goto aH
	}
	A = y
aI:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto aJ
	}
	aU = 0
aK:
	if B != 0 {
		goto aL
	}
	C = A
aM:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto aN
	}
	aV = 0
aO:
	if D != 0 {
		goto aP
	}
	aW = C
aQ:
	if k != 0 {
		goto aR
	}
	aX = aR | base.B2i32(w != aS) | aT | aU | aV + base.B2i32(1 < uint32(aW))
aS:
	aY = (v^-1)&32 + aM + aX
	aZ = 1
	a0 = aN - aZ
	if a0 != 0 {
		u = u + 4
		k = k - aZ
		aM = aY
		aN = a0
		aO = v
		goto ay
	}
	a1 = aY
	goto av
az:
	v = aO
	goto aA
aB:
	aR = aQ
	goto aC
aD:
	y = x
	goto aE
aF:
	aT = 8
	goto aG
aH:
	A = z
	goto aI
aJ:
	aU = 4
	goto aK
aL:
	C = B
	goto aM
aN:
	aV = 2
	goto aO
aP:
	aW = D
	goto aQ
aR:
	aX = aP
	goto aS
aw:
	a2 = a1
	goto ax
p:
	N = 0
	goto d
q:
	a5 = a4
	goto r
s:
	G = F
	goto t
u:
	a6 = 8
	goto v
w:
	I = H
	goto x
y:
	a7 = 4
	goto z
A:
	K = J
	goto B
C:
	a8 = 2
	goto D
E:
	a9 = L
	goto F
G:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < ba {
		goto aT
	}
	bq = O
aU:
	if P != 0 {
		goto aV
	}
	br = 0
aW:
	aj = br
	goto e
aT:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	R = cf
	l = Q
	bb = O
	bc = ba
	bd = O
aX:
	if l != 0 {
		goto aY
	}
	S = -1
aZ:
	be = 0
	bf = 16
	T = *(*int32)(unsafe.Add(a, uint32(R)))
	U = int32(uint32(T) >> (uint(bf) % 32))
	if U != 0 {
		goto a0
	}
	bg = be
a1:
	bh = 0
	if U != 0 {
		goto a2
	}
	V = T
a3:
	W = int32(uint32(V) >> 8)
	if W != 0 {
		goto a4
	}
	bi = bh
a5:
	if W != 0 {
		goto a6
	}
	X = V
a7:
	Y = int32(uint32(X) >> 4)
	if Y != 0 {
		goto a8
	}
	bj = 0
a9:
	if Y != 0 {
		goto ba
	}
	Z = X
bb:
	aa = int32(uint32(Z) >> 2)
	if aa != 0 {
		goto bc
	}
	bk = 0
bd:
	if aa != 0 {
		goto be
	}
	bl = Z
bf:
	if l != 0 {
		goto bg
	}
	bm = bg | base.B2i32(T != bh) | bi | bj | bk + base.B2i32(1 < uint32(bl))
bh:
	bn = (S^-1)&32 + bb + bm
	bo = 1
	bp = bc - bo
	if bp != 0 {
		R = R + 4
		l = l - bo
		bb = bn
		bc = bp
		bd = S
		goto aX
	}
	bq = bn
	goto aU
aY:
	S = bd
	goto aZ
a0:
	bg = bf
	goto a1
a2:
	V = U
	goto a3
a4:
	bi = 8
	goto a5
a6:
	X = W
	goto a7
a8:
	bj = 4
	goto a9
ba:
	Z = Y
	goto bb
bc:
	bk = 2
	goto bd
be:
	bl = aa
	goto bf
bg:
	bm = be
	goto bh
aV:
	br = bq
	goto aW
H:
	aj = 0
	goto e
I:
	bu = bt
	goto J
K:
	ad = ac
	goto L
M:
	bv = 8
	goto N
O:
	af = ae
	goto P
Q:
	bw = 4
	goto R
S:
	ah = ag
	goto T
U:
	bx = 2
	goto V
W:
	by = ai
	goto X
Y:
	b = bB
	goto Z
aa:
	bF = -1
	goto ab
ac:
	bG = -1
	goto ad
ae:
	bH = -1
	goto af
ag:
	bI = -1
	goto ah
ai:
	bJ = -1
	goto aj
ak:
	bK = -1
	goto al
bi:
	if ar == 0 {
		goto bj
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = base.B2i32(cH == 0)
	goto h
an:
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	if cG == ar {
		goto bi
	}
	goto ao
bj:
	as = 1
	goto h
aq:
	aw = 1
	bT = bQ - aw
	if bT != 0 {
		au = au + aw
		av = av + aw
		bQ = bT
		goto ap
	}
	ax = at
	goto j
as:
	aB = 1
	bX = bU - aB
	if bX != 0 {
		az = az + aB
		aA = aA + aB
		bU = bX
		goto ar
	}
	aC = ay
	goto k
at:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bZ != 0 {
		goto bk
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b0 = cJ - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b0
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = *(*int32)(unsafe.Add(a, uint32(cK+b0<<2)))
	if uint32(aD) <= uint32(p) {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = aD - p
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b1 - q
	aE = 1
	aF = (b1 - aE) & 15
	if q&aE == 0 {
		aG = q
		aH = aF
		goto n
	}
	b2 = 1
	b3 = q - b2
	if aF != 0 {
		aG = b3
		aH = aF - b2
		goto n
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cM
	aG = b3
	aH = 15
n:
	if aD == p+aE {
		goto m
	}
	aI = aH
	b4 = aG
bl:
	if aI == 0 {
		goto bm
	}
	aJ = aI - 1
bn:
	if aJ != 0 {
		goto bo
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cQ
	b5 = 15
bp:
	b6 = b4 - 2
	if b6 != 0 {
		aI = b5
		b4 = b6
		goto bl
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = p
	goto l
bk:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bZ - 1
	goto l
bm:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cO
	aJ = 15
	goto bn
bo:
	b5 = aJ - 1
	goto bp
}
func Fn15663(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, j, h, V, W, t, X, g, Y, Z, aa, ab, ac, ad, b, u int32
	var v, w, x, d, k, y, c, l, n, o, ae, z, A, af, ag, ah int32
	var B, C, ai, D, aj, E, ak, al, F, am, an, ao, G, H, I, J int32
	var ap, K, aq, L, p, e, ar, N, O, as, P, q, at, r, au, av int32
	var aw, ax, ay, i, az, aA, Q, R, aB, aC, aD, S, aE, s, aF, aG int32
	var aH, aI, T int32
	var f int64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if U&1 != 0 {
		goto l
	}
	T = 1
m:
	return T
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aH = Fn15657(m, l0, -1, aF, 15, aG, j)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = aH
	goto m
n:
	if l0 == 0 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto d
	}
	if g&2048 != 0 {
		goto p
	}
q:
	if g&49648 != 0 {
		goto r
	}
s:
	if g&1536 != 0 {
		goto t
	}
u:
	if g&6 != 0 {
		goto v
	}
w:
	if g&12288 == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ac == 0 {
		goto d
	}
c:
	ad = m.G0
	b = ad - 192
	m.G0 = b
	base.MemoryFill(m, b+88, int32(0), int32(104))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	u = 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		goto x
	}
	x = -1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	d = b + 48
	k = 23439904
	y = 0
	c = y
	l = y
z:
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	o = -1
	ae = base.B2i32(n == o)
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	if ae == base.B2i32(z != o) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	if A != -1 {
		goto A
	}
B:
	if n == o {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ag == n {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ah != z {
		goto b
	}
g:
	B = k + l*40
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if C != 0 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if D != 0 {
		goto D
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if I == 0 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	if J != 0 {
		goto F
	}
G:
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	if K == 0 {
		goto H
	}
	aq = Fn15864(m, I, K)
	a = m.M
	if aq == 0 {
		p = B
		goto e
	}
b:
	L = c + 40
	if 3440 != L {
		c = L
		l = l + 1
		goto z
	}
	e = 0
f:
	if e == 0 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = base.B2i32(ar != 0)
	N = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if N != 0 {
		goto J
	}
	O = 9992
K:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	P = as
	q = O
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	at = Fn27955(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 4, e, b+88)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if r <= 0 {
		i = r
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if av != 2 {
		i = r
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ax = Fn15654(m, l0, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	i = ax
h:
	if 0 < i {
		goto M
	}
	Q = i
N:
	R = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if R != 0 {
		goto O
	}
i:
	m.G0 = b + 192
	s = Q
j:
	return s
o:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8987182, 1112, 8458861)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 6, 147, t, t)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		s = -2
		goto j
	}
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn14960(m, 8987182, 1121, 8458861)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	S = 0
	Fn14961(m, 6, 147, S, S)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	s = -2
	goto j
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Y != 0 {
		goto c
	}
	goto q
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Z != 0 {
		goto c
	}
	goto s
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa != 0 {
		goto c
	}
	goto u
v:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ab != 0 {
		goto c
	}
	goto w
x:
	x = w
	goto y
e:
	e = p
	goto f
H:
	p = k + c
	goto e
A:
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af&A == 0 {
		goto b
	}
	goto B
C:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	if C != ai {
		goto b
	}
	p = B
	goto e
D:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	switch aj {
	case 0, 2:
	default:
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	if E == 0 {
		goto k
	}
	ak = Fn15864(m, D, E)
	a = m.M
	if ak != 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = 0
	H = al
P:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	e = k + c
	goto f
k:
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	if F == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = Fn15864(m, am, F)
	a = m.M
	if an != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	G = ao
	H = 0
	goto P
E:
	e = 0
	goto f
F:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap != J {
		goto b
	}
	goto G
I:
	P = u
	q = 9992
	goto L
J:
	O = N
	goto K
M:
	az = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, 5, e, b+88)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = az
	goto N
O:
	Fn15841(m, R, 8984482, 719)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn15678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, b, o, d, p, g, h, q, r, s, t, u, c, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, i, U, V, W, j, k, X, Y, Z, aa int32
	var ab, ac, ad, l, ae, e int32
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = Fn15839(m, 48, 8982297, 52)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		e = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	d = Fn15767(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	c = n
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	switch v {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	default:
	}
b:
	c = c + 8
	goto c
d:
	return e
a:
	return 0
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g - h
	if h < g {
		e = f
		goto d
	}
	Fn15841(m, 0, 8982297, 169)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15975(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15841(m, b, 8982297, 172)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if K == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N != 0 {
		goto p
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	Fn15841(m, d, 8982297, 169)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15975(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15841(m, b, 8982297, 172)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8982297, 116, 8695434)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 193, i, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	goto b
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	c = c + 8
	goto c
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	c = c + 8
	goto c
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	c = c + 8
	goto c
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	c = c + 8
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	c = c + 8
	goto c
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	c = c + 8
	goto c
p:
	V = Fn15978(m, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		e = b
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j - k
	if j <= k {
		goto q
	}
f:
	Fn14959(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14960(m, 8982297, 122, 8695434)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 134, l, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return 0
q:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, X, 8982297, 169)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15975(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15841(m, b, 8982297, 172)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn15701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, E, i, F, G, j, H, k, I, J, l, K, n, L, N int32
	var o, O, p, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, q, ag, ah, ai, r, aj, s, ak, al, am, f, t int32
	var u, c, an, g, ao, v, ap, aq, ar, e, as, w, at, au, av, x int32
	var aw, y, ax, ay, az, aA, z, aB, aC, A, aD, B, aE, aF, C, aG int32
	var D, aH, aI, b int32
	d = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto k
	}
l:
	if l2 == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Z = Fn15900(m, l1, X, 8418361, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		b = d
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ad = Fn15900(m, l1, ab, 8598469, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		b = d
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	q = af
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ah = Fn15900(m, l1, q, 8418354, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto p
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto r
	}
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = 0
	if l2 != 0 {
		goto t
	}
	w = e
u:
	at = Fn15900(m, l1, w, 8622813, ar&1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		b = e
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = 1
	if l2 != 0 {
		goto v
	}
	y = e
w:
	ax = Fn15900(m, l1, y, 8767564, int32(uint32(av)>>(uint(x)%32))&x)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		b = e
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l2 != 0 {
		goto x
	}
	z = e
y:
	aB = Fn15900(m, l1, z, 8412795, int32(uint32(az)>>2)&1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		b = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A != 0 {
		goto z
	}
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if C != 0 {
		goto B
	}
C:
	b = 1
b:
	return b
e:
	if l2 != 0 {
		goto D
	}
	i = d
E:
	F = Fn15903(m, l1, i, 8631466, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		b = d
		goto b
	}
	goto f
D:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = E
	goto E
a:
	return 0
g:
	if l2 != 0 {
		goto F
	}
	k = d
G:
	I = Fn15903(m, l1, k, 8623630, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		b = d
		goto b
	}
	goto h
F:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = H
	goto G
i:
	if l2 != 0 {
		goto H
	}
	n = d
I:
	L = Fn15903(m, l1, n, 8767588, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		b = d
		goto b
	}
	goto j
H:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = K
	goto I
k:
	if l2 != 0 {
		goto J
	}
	p = d
K:
	P = Fn15903(m, l1, p, 8725924, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		b = d
		goto b
	}
	goto l
J:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	p = O
	goto K
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = Fn15900(m, l1, 0, 8418361, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		b = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = Fn15900(m, l1, 0, 8598469, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		q = d
		goto n
	}
	b = d
	goto b
o:
	return 0
p:
	if l2 != 0 {
		goto L
	}
	s = d
M:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = Fn15902(m, l1, s, 8933146, r, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		b = 0
		goto b
	}
	goto q
L:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	s = aj
	goto M
r:
	t = 0
	switch f - 1126 {
	case 0:
		u = 23445328
		goto d
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85:
		goto R
	case 86:
		goto S
	case 87:
		goto T
	case 88:
		goto U
	case 89:
		goto V
	case 90:
		goto W
	case 91:
		goto X
	default:
	}
	switch f - 1 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
R:
	c = 0
c:
	if c == 0 {
		goto ab
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	g = an
ac:
	if g == 0 {
		b = t
		goto b
	}
	if l2 != 0 {
		goto ad
	}
	v = 0
ae:
	ap = Fn15901(m, l1, v, 8624315, g)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		b = t
		goto b
	}
	goto s
d:
	c = u
	goto c
aa:
	u = 23445692
	goto d
Z:
	c = 23445664
	goto c
Y:
	c = 23445636
	goto c
X:
	c = 23445608
	goto c
W:
	c = 23445580
	goto c
V:
	c = 23445552
	goto c
U:
	c = 23445524
	goto c
T:
	c = 23445496
	goto c
S:
	c = 23445468
	goto c
Q:
	c = 23445440
	goto c
P:
	c = 23445412
	goto c
O:
	c = 23445384
	goto c
N:
	c = 23445356
	goto c
ab:
	g = 0
	goto ac
ad:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	v = ao
	goto ae
t:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	w = as
	goto u
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	y = aw
	goto w
x:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	z = aA
	goto y
z:
	if l2 != 0 {
		goto af
	}
	B = e
ag:
	aE = Fn15901(m, l1, B, 8445505, A)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		b = e
		goto b
	}
	goto A
af:
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	B = aD
	goto ag
B:
	if l2 != 0 {
		goto ah
	}
	D = 0
ai:
	aH = Fn15901(m, l1, D, 8549431, C)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		b = e
		goto b
	}
	goto C
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+52))
	D = aG
	goto ai
}
func Fn15711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, J, b, K, q, e, L, r, s, t, N, O, P, Q, R, S int32
	var T, U, V, W, X, g, u, h, i, v, j, Y, k, Z, w, aa int32
	var ab, x, ac, ad, y, ae, af, z, A, ag, ah, ai, aj, ak, al, am int32
	var an, l, n, B, o, ao, p, ap, C, aq, ar, D, as, at, E, au int32
	var av, F, G, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, H int32
	var I, f, aI, aJ, c int32
	d = 0
	J = m.G0
	b = J - 304
	m.G0 = b
	if l3 != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		e = q
		goto d
	}
	c = d
b:
	m.G0 = b + 304
	return c
d:
	if e == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	r = 1
	s = int32(uint32(L)>>(uint(r)%32)) & r
i:
	if s != 0 {
		c = d
		goto b
	}
	if l1 != 0 {
		goto j
	}
k:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = Fn15030(m, aE, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	H = 0
	I = base.B2i32(aG != H)
	if l1 == H {
		c = I
		goto b
	}
	f = I
c:
	Fn15844(m, b, 144)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn15844(m, b+160, 144)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = f
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l3
	e = l3
	goto d
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 == K {
		goto e
	}
	if l1 == 0 {
		c = d
		goto b
	}
	if l2 < 0 {
		c = d
		goto b
	}
	goto e
h:
	s = 0
	goto i
j:
	t = Fn15110(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 144 < uint32(t) {
		c = d
		goto b
	}
	if t < l2 {
		goto l
	}
	if l2 < 0 {
		c = d
		goto b
	}
	if l2 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l2
	g = l2
o:
	if g == 144 {
		goto f
	}
	u = 144 - g
	if u == 0 {
		goto f
	}
	base.MemoryFill(m, g+b, int32(0), u)
f:
	h = -144
p:
	i = b + 160 + h
	v = 144
	j = b + h
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j+v))))
	k = 54
	Z = Y ^ k
	*(*uint8)(unsafe.Add(a, uint32(i+v))) = uint8(Z)
	w = 145
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j+w))))
	ab = aa ^ k
	*(*uint8)(unsafe.Add(a, uint32(i+w))) = uint8(ab)
	x = 146
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+x))))
	ad = ac ^ k
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(ad)
	y = 147
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j+y))))
	af = ae ^ k
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(af)
	z = h + 4
	if z != 0 {
		h = z
		goto p
	}
	A = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = Fn15022(m, ag, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		f = A
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = Fn15110(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = Fn15023(m, aj, b+160, ak)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		f = A
		goto c
	}
	l = -144
q:
	n = b + 160 + l
	B = 144
	o = b + l
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(o+B))))
	p = 92
	ap = ao ^ p
	*(*uint8)(unsafe.Add(a, uint32(n+B))) = uint8(ap)
	C = 145
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o+C))))
	ar = aq ^ p
	*(*uint8)(unsafe.Add(a, uint32(n+C))) = uint8(ar)
	D = 146
	as = int32(*(*uint8)(unsafe.Add(a, uint32(o+D))))
	at = as ^ p
	*(*uint8)(unsafe.Add(a, uint32(n+D))) = uint8(at)
	E = 147
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o+E))))
	av = au ^ p
	*(*uint8)(unsafe.Add(a, uint32(n+E))) = uint8(av)
	F = l + 4
	if F != 0 {
		l = F
		goto q
	}
	G = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = Fn15022(m, aw, e)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		f = G
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = Fn15110(m, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn15023(m, az, b+160, aA)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		f = G
		goto c
	}
	goto k
a:
	return 0
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = Fn15022(m, O, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		c = d
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = Fn15023(m, R, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		c = d
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = Fn15025(m, U, b, b+156)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		c = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g = X
	goto o
m:
	base.MemoryCopy(m, b, l1, l2)
	goto n
}
func Fn15989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, U, d, h, V, W, X, A, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, b, ai, aj, i, r, s, j, c, ak, al, am, e, an, ao int32
	var ap, aq, B, C, D, ar, E, t, as, F, G, H, I, J, at, f int32
	var K, u, k, v, au, av, aw, w, ax, ay, L, N, O, P, l, x int32
	var n, o, y, az, aA, aB, g, z, aC, Q, aD, aE, R, aF, aG, aH int32
	var S, T, aI, p int32
	_, _ = ab, aF
	q = 0
	U = m.G0
	d = U - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	h = Fn15762(m, l0, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
k:
	Z = Fn15761(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto l
	}
m:
	if h == 0 {
		goto n
	}
	ad = Fn15988(m, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		p = q
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if base.B2i32(ag == 1) == 0 {
		p = q
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = Fn16443(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if b == 0 {
		goto o
	}
	if b == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	i = aj
q:
	if i <= 0 {
		goto r
	}
	r = i
	s = i
s:
	j = 0
	c = r - 1
	if b == j {
		e = j
		goto c
	}
	if c < 0 {
		e = j
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak <= c {
		e = j
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al+c<<2)))
	e = am
c:
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if base.B2i32(ao == 1) == 0 {
		N = r
		O = j
		P = s
		goto h
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ap&2 != 0 {
		goto t
	}
	if b == 0 {
		goto d
	}
	if c < 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t <= c {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = as + c<<2
	if t-1 != c {
		goto u
	}
	I = t
	J = c
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(at != 0) | base.B2i32(I < 3)
d:
	f = s - 1
w:
	if 1 < uint32(r) {
		r = c
		s = f
		goto s
	}
	K = 1
	u = 0
	if f <= u {
		l = u
		x = K
		n = f
		goto e
	}
	k = 0
x:
	v = 0
	if b == v {
		w = v
		goto f
	}
	if k < 0 {
		w = v
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if au <= k {
		w = v
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(av+k<<2)))
	w = aw
f:
	ax = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, w, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto y
	}
	L = k + 1
	if f != L {
		k = L
		goto x
	}
	l = u
	x = K
	n = f
e:
	if n <= l {
		goto z
	}
	o = l
A:
	y = 0
	if b == y {
		g = y
		goto g
	}
	if o < 0 {
		g = y
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az <= o {
		g = y
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+o<<2)))
	g = aB
g:
	z = g + 16
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Q
	*(*int32)(unsafe.Add(a, uint32(d+12))) = Q
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aD <= 0 {
		goto B
	}
i:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = aH - 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	T = o + 1
	if n != T {
		o = T
		goto A
	}
z:
	Fn16448(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	p = x
b:
	m.G0 = d + 16
	return p
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8984816, 335, 8805532)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 15, 786691, A, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto k
l:
	ab = Fn15816(m, 64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto m
n:
	p = 1
	goto b
o:
	p = q
	goto b
h:
	l = N
	x = O
	n = P
	goto e
p:
	i = -1
	goto q
r:
	N = 0
	O = 1
	P = i
	goto h
t:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = 1
	C = aq + B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	D = e + 16
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ar + B
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	*(*int32)(unsafe.Add(a, uint32(d+12))) = E
	f = s
	goto w
u:
	G = (t + (c ^ -1)) << 2
	if G != 0 {
		goto C
	}
D:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = H
	J = H - 1
	goto v
C:
	base.MemoryCopy(m, F, F+4, G)
	goto D
y:
	l = u
	x = 0
	n = f
	goto e
B:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	R = aE + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = R
	*(*int32)(unsafe.Add(a, uint32(d+12))) = R
	aF = Fn15973(m, g, 0, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn16330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, q, g, r, s, t, u, v, w, x, y, z, A, f, B, C int32
	var D, E, k, F, G, H, I, J, K, L, N, O, P, Q, l, R int32
	var S, T, U, V, W, h, X, Y, Z, aa, ab, ac, ad, ae, d, af int32
	var ag, e, ah, ai, n, aj, ak, o, al, am, an, ao, ap, aq, ar, as int32
	var at, au, p, av, aw, ax, ay, az, aA, b, c, aB, i int32
	_, _, _ = af, ap, az
	j = 0
	q = m.G0
	g = q - 16
	m.G0 = g
	r = Fn14249(m, l0, l3, 128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	if l1 != 0 {
		goto f
	}
	if l2 != 0 {
		goto e
	}
	x = Fn14245(m, l0, 9344493)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = base.B2i32(0 < x)
d:
	m.G0 = g + 16
	return i
b:
	Fn14172(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	i = b
	goto d
c:
	b = 0
	c = j
	goto b
a:
	return 0
e:
	z = Fn14245(m, l0, 9355080)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		goto c
	}
	if l1 != 0 {
		goto g
	}
	f = l3
h:
	B = Fn14249(m, l0, f, 128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	D = Fn14245(m, l0, 9296344)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k != 0 {
		goto i
	}
	I = Fn14245(m, l0, 9229601)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I <= 0 {
		goto c
	}
j:
	K = Fn14245(m, l0, 9355080)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		goto c
	}
	N = Fn14249(m, l0, f, 128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto c
	}
	P = Fn14245(m, l0, 9296327)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P <= 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l != 0 {
		goto k
	}
	ad = Fn14245(m, l0, 9229591)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad <= 0 {
		goto l
	}
m:
	d = 0
n:
	af = Fn14245(m, l0, 9355080)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = 0
	ah = Fn14249(m, l0, f, 128)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		b = e
		c = d
		goto b
	}
	if l1 != 0 {
		goto o
	}
	n = 9355702
p:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	aj = Fn14268(m, l0, 8421932, g)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj <= 0 {
		b = e
		c = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o != 0 {
		goto q
	}
	an = Fn14245(m, l0, 9229578)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an <= 0 {
		b = e
		c = d
		goto b
	}
r:
	ap = Fn14245(m, l0, 9355080)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn14249(m, l0, f, 128)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		b = e
		c = d
		goto b
	}
	at = Fn14245(m, l0, 8421951)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		b = e
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if p != 0 {
		goto s
	}
	ax = Fn14245(m, l0, 9229616)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		b = e
		c = d
		goto b
	}
t:
	az = Fn14245(m, l0, 9355080)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b = 1
	c = d
	goto b
f:
	if l2 == 0 {
		goto u
	}
	v = Fn14245(m, l0, 9157021)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 < v {
		goto e
	}
	i = 0
	goto d
u:
	t = Fn14245(m, l0, 9306434)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = base.B2i32(0 < t)
	goto d
g:
	f = l3 + 2
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = Fn14043(m, l0, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto c
	}
	goto j
l:
	b = 0
	c = j
	goto b
k:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	S = Fn14043(m, l0, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S <= 0 {
		goto c
	}
	U = Fn14245(m, l0, 9292196)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U <= 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = Fn14181(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if h != 0 {
		goto v
	}
	ab = Fn14245(m, l0, 9120834)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 < ab {
		goto m
	}
	b = 0
	c = 0
	goto b
v:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = Fn14043(m, l0, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if 0 < Z {
		d = h
		goto n
	}
	b = 0
	c = h
	goto b
o:
	n = 8692832
	goto p
q:
	al = Fn14099(m, l0, o)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 0 < al {
		goto r
	}
	b = e
	c = d
	goto b
s:
	av = Fn14099(m, l0, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if 0 < av {
		goto t
	}
	b = e
	c = d
	goto b
}
func Fn17258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, D, E, F, G, o, p, q, H, I, k, J, r, K, c int32
	var w, b, L, N, O, P, Q, R, x, h, s, S, y, T, z, i int32
	var U, t, V, A, W, e, u, X, v, Y, Z, aa, ab, ac, ad, ae int32
	var j, af, ag, ah, ai, aj, f, ak, al, am, an, ao, ap, aq, ar, g int32
	var l int32
	var B, as, at, C, au, av int64
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn15057(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn15057(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 0
	o = int32(uint32(l2) >> 1)
	switch o - 16 {
	case 0:
		p = 9127981
		q = 9052519
		goto d
	default:
		l = d
	case 8:
		goto g
	case 16:
		goto h
	}
e:
	return l
a:
	return 0
d:
	H = Fn15078(m, n, p, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = H
	k = Fn15078(m, n, q, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if r == 0 {
		l = d
		goto e
	}
	if k == 0 {
		l = d
		goto e
	}
	K = m.G0
	c = K - 96
	m.G0 = c
	w = 16
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = w
	b = l0 + w
	if b == 0 {
		g = d
		goto c
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15059(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn15487(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15498(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	if l1 == x {
		g = d
		goto c
	}
	if r == 0 {
		g = d
		goto c
	}
	if k == 0 {
		g = d
		goto c
	}
	h = c + 32
	s = Fn15108(m, r)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = 0
	if s == y {
		z = y
		goto i
	}
	T = Fn27955(m, s)
	a = m.M
	z = T
i:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8607473
	i = c + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8410788
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	as = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = at
	t = c + 12
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	C = 0
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(t))) = C
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = V
	au = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = av
	A = Fn15058(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	e = 0
	if A == e {
		f = e
		goto b
	}
	u = Fn15496(m, n, 9128546, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	if u == 0 {
		f = e
		goto b
	}
	v = Fn15486(m, u)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	if v == 0 {
		f = e
		goto b
	}
	Z = Fn15493(m, v, c+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		f = e
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = Fn15070(m, ab, k, l1+o, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		f = e
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = Fn15488(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if j == 0 {
		f = e
		goto b
	}
	ag = Fn15491(m, j, 23607792, 16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto j
	}
f:
	f = j
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15059(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn15487(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn15487(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15498(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	g = d
c:
	m.G0 = c + 96
	l = g
	goto e
h:
	p = 9128023
	q = 9052561
	goto d
g:
	p = 9128234
	q = 9052611
	goto d
k:
	Fn15487(m, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 8589934591
	g = 1
	goto c
j:
	ai = Fn15492(m, j, b, c+92, 16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto k
	}
	goto f
	goto f
}
func Fn17401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, W, X, Y, D, dN, dO, dP, v, Z, aa, ab, ac, E, F, G int32
	var w, H, I, q, d, aU, e, dQ, ad, ae, r, J, aV, K, dR, s int32
	var dS, b, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, dT, L, N int32
	var x, O, af, ag, a7, ah, ai, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, f, bl, bm, g, bn, bo, bp, bq, br, bs, bt, h int32
	var bu, bv, i, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, aj, ak, al, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var am, an, ao, bW, bX, bY, bZ, b0, b1, b2, ap, aq, ar, b3, b4, b5 int32
	var b6, b7, b8, as, at, au, b9, ca, cb, cc, t, cd, y, ce, cf, dU int32
	var cg, dV, dW, av, dX, dY, dZ, aw, P, d0, d1, d2, ch, Q, ci, d3 int32
	var cj, ck, ax, ay, az, aA, j, d4, c, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, d5, R, S, z, T, aB, aC, cw, aD, aE, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, k, cK, cL, l, cM int32
	var cN, cO, cP, cQ, cR, cS, n, cT, cU, o, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aF, aG, aH, dd int32
	var de, df, dg, dh, di, dj, dk, aI, aJ, aK, dl, dm, dn, do, dp, dq int32
	var dr, aL, aM, aN, ds, dt, du, dv, dw, dx, aO, aP, aQ, dy, dz, dA int32
	var dB, u, dC, A, dD, dE, d6, dF, d7, d8, aR, d9, ea, eb, aS, U int32
	var ec, ed, ee, dG, ef, dH, eg, dI, B, dJ, dK, eh, dL, ei, ej, dM int32
	var ek, el, em, aT, V, en, eo, ep int32
	var p int64
	_ = dR
	C = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if C == 0 {
		goto e
	}
	if l3 == 0 {
		goto a
	}
	if 63 < uint32(C) {
		goto a
	}
	W = l1
	X = l2
	Y = l3
	D = C
f:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(D+(l0+176)))))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	dP = dN ^ dO
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(dP)
	v = 1
	Z = Y - v
	aa = W + v
	ab = D + v
	ac = X + v
	if Y == v {
		E = aa
		F = ac
		G = ab
		w = Z
		goto b
	}
	if uint32(D) < 63 {
		W = aa
		X = ac
		Y = Z
		D = ab
		goto f
	}
	E = aa
	F = ac
	G = ab
	w = Z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = G
	if w == 0 {
		goto c
	}
	if G != 64 {
		H = E
		I = F
		q = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = 0
	H = E
	I = F
	q = w
d:
	d = l0 + 160
	aU = q & -64
	if aU != 0 {
		goto g
	}
	ax = H
	ay = I
h:
	az = q & 63
	if az == 0 {
		goto c
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = p
	aA = l0 + 176
	j = l0 + 128
	d4 = m.G0
	c = d4 + -64
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	R = aA
	S = aA
	z = 64
	T = d5
i:
	aB = cv
	aC = cu
	cw = T
	aD = ct
	aE = cs
	cx = 1634760805
	cy = cr
	cz = 857760878
	cA = cn
	cB = 2036477234
	cC = cp
	cD = cl
	cE = co
	cF = cq
	cG = cm
	cH = 1797285236
	cI = 22
j:
	cJ = aE + cH
	k = 16
	cK = base.I32_rotl(cD^cJ, k)
	cL = cK + cE
	l = 12
	cM = base.I32_rotl(cL^aE, l)
	cN = cM + cJ
	cO = aB + cx
	cP = base.I32_rotl(cw^cO, k)
	cQ = cP + cy
	cR = base.I32_rotl(cQ^aB, l)
	cS = cR + cO
	n = 8
	cT = base.I32_rotl(cS^cP, n)
	cU = cT + cQ
	o = 7
	cV = base.I32_rotl(cU^cR, o)
	cW = cN + cV
	cX = aD + cB
	cY = base.I32_rotl(cG^cX, k)
	cZ = cY + cC
	c0 = base.I32_rotl(cZ^aD, l)
	c1 = c0 + cX
	c2 = base.I32_rotl(c1^cY, n)
	c3 = base.I32_rotl(cW^c2, k)
	c4 = aC + cz
	c5 = base.I32_rotl(cA^c4, k)
	c6 = c5 + cF
	c7 = base.I32_rotl(c6^aC, l)
	c8 = c7 + c4
	c9 = base.I32_rotl(c8^c5, n)
	da = c9 + c6
	db = c3 + da
	dc = base.I32_rotl(db^cV, l)
	aF = dc + cW
	aG = base.I32_rotl(aF^c3, n)
	aH = aG + db
	dd = base.I32_rotl(aH^dc, o)
	de = base.I32_rotl(cK^cN, n)
	df = de + cL
	dg = base.I32_rotl(df^cM, o)
	dh = dg + c1
	di = base.I32_rotl(dh^c9, k)
	dj = di + cU
	dk = base.I32_rotl(dj^dg, l)
	aI = dk + dh
	aJ = base.I32_rotl(aI^di, n)
	aK = aJ + dj
	dl = base.I32_rotl(aK^dk, o)
	dm = cZ + c2
	dn = base.I32_rotl(dm^c0, o)
	do = dn + c8
	dp = base.I32_rotl(do^cT, k)
	dq = dp + df
	dr = base.I32_rotl(dq^dn, l)
	aL = dr + do
	aM = base.I32_rotl(aL^dp, n)
	aN = aM + dq
	ds = base.I32_rotl(aN^dr, o)
	dt = base.I32_rotl(c7^da, o)
	du = dt + cS
	dv = base.I32_rotl(de^du, k)
	dw = dv + dm
	dx = base.I32_rotl(dw^dt, l)
	aO = dx + du
	aP = base.I32_rotl(aO^dv, n)
	aQ = aP + dw
	dy = base.I32_rotl(aQ^dx, o)
	dz = 2
	dA = cI - dz
	if uint32(dz) < uint32(dA) {
		aB = dd
		aC = dy
		cw = aM
		aD = ds
		aE = dl
		cx = aO
		cy = aK
		cz = aL
		cA = aJ
		cB = aI
		cC = aQ
		cD = aP
		cE = aN
		cF = aH
		cG = aG
		cH = aF
		cI = dA
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aP + cl
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aG + cm
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aJ + cn
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM + T
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aN + co
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aQ + cp
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aH + cq
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aK + cr
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dl + cs
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ds + ct
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dy + cu
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dd + cv
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aF + 1797285236
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI + 2036477234
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aL + 857760878
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1634760805
	dB = 64
	if uint32(dB) <= uint32(z) {
		goto k
	}
	u = z
l:
	dC = 0
	if z != 1 {
		goto m
	}
	U = dC
n:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(U+c))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(S+U))))
	ee = ec ^ ed
	*(*uint8)(unsafe.Add(a, uint32(R+U))) = uint8(ee)
o:
	dG = z - u
	if dG != 0 {
		R = R + u
		S = S + u
		z = dG
		T = T + 1
		goto i
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	dH = ef + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = dH
	if dH == 0 {
		goto p
	}
q:
	dI = 0
	if az != 1 {
		goto r
	}
	V = dI
s:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(V+aA))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(ay+V))))
	ep = en ^ eo
	*(*uint8)(unsafe.Add(a, uint32(ax+V))) = uint8(ep)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = az
c:
	return 1
e:
	H = l1
	I = l2
	q = l3
	goto d
a:
	E = l1
	F = l2
	G = C
	w = l3
	goto b
g:
	e = l0 + 128
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ad = H
	ae = I
	r = dQ
	J = aU
u:
	aV = 6
	K = r + int32(uint32(J)>>(uint(aV)%32))
	dR = base.B2i32(uint32(K) < uint32(r))
	if uint32(K) < uint32(r) {
		goto v
	}
	s = J
w:
	if s != 0 {
		goto x
	}
y:
	if uint32(K) < uint32(r) {
		goto z
	}
	Q = K
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	ci = J - s
	if Q == 0 {
		goto B
	}
C:
	cj = ad + s
	ck = ae + s
	if ci != 0 {
		ad = cj
		ae = ck
		r = Q
		J = ci
		goto u
	}
	ax = cj
	ay = ck
	goto h
v:
	s = 0 - r<<(uint(aV)%32)
	goto w
x:
	dS = m.G0
	b = dS + -64
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	L = ad
	N = ae
	x = s
	O = dT
D:
	af = a6
	ag = a5
	a7 = O
	ah = a4
	ai = a3
	a8 = 1634760805
	a9 = a2
	ba = 857760878
	bb = aY
	bc = 2036477234
	bd = a0
	be = aW
	bf = aZ
	bg = a1
	bh = aX
	bi = 1797285236
	bj = 22
E:
	bk = ai + bi
	f = 16
	bl = base.I32_rotl(be^bk, f)
	bm = bl + bf
	g = 12
	bn = base.I32_rotl(bm^ai, g)
	bo = bn + bk
	bp = af + a8
	bq = base.I32_rotl(a7^bp, f)
	br = bq + a9
	bs = base.I32_rotl(br^af, g)
	bt = bs + bp
	h = 8
	bu = base.I32_rotl(bt^bq, h)
	bv = bu + br
	i = 7
	bw = base.I32_rotl(bv^bs, i)
	bx = bo + bw
	by = ah + bc
	bz = base.I32_rotl(bh^by, f)
	bA = bz + bd
	bB = base.I32_rotl(bA^ah, g)
	bC = bB + by
	bD = base.I32_rotl(bC^bz, h)
	bE = base.I32_rotl(bx^bD, f)
	bF = ag + ba
	bG = base.I32_rotl(bb^bF, f)
	bH = bG + bg
	bI = base.I32_rotl(bH^ag, g)
	bJ = bI + bF
	bK = base.I32_rotl(bJ^bG, h)
	bL = bK + bH
	bM = bE + bL
	bN = base.I32_rotl(bM^bw, g)
	aj = bN + bx
	ak = base.I32_rotl(aj^bE, h)
	al = ak + bM
	bO = base.I32_rotl(al^bN, i)
	bP = base.I32_rotl(bl^bo, h)
	bQ = bP + bm
	bR = base.I32_rotl(bQ^bn, i)
	bS = bR + bC
	bT = base.I32_rotl(bS^bK, f)
	bU = bT + bv
	bV = base.I32_rotl(bU^bR, g)
	am = bV + bS
	an = base.I32_rotl(am^bT, h)
	ao = an + bU
	bW = base.I32_rotl(ao^bV, i)
	bX = bA + bD
	bY = base.I32_rotl(bX^bB, i)
	bZ = bY + bJ
	b0 = base.I32_rotl(bZ^bu, f)
	b1 = b0 + bQ
	b2 = base.I32_rotl(b1^bY, g)
	ap = b2 + bZ
	aq = base.I32_rotl(ap^b0, h)
	ar = aq + b1
	b3 = base.I32_rotl(ar^b2, i)
	b4 = base.I32_rotl(bI^bL, i)
	b5 = b4 + bt
	b6 = base.I32_rotl(bP^b5, f)
	b7 = b6 + bX
	b8 = base.I32_rotl(b7^b4, g)
	as = b8 + b5
	at = base.I32_rotl(as^b6, h)
	au = at + b7
	b9 = base.I32_rotl(au^b8, i)
	ca = 2
	cb = bj - ca
	if uint32(ca) < uint32(cb) {
		af = bO
		ag = b9
		a7 = aq
		ah = b3
		ai = bW
		a8 = as
		a9 = ao
		ba = ap
		bb = an
		bc = am
		bd = au
		be = at
		bf = ar
		bg = al
		bh = ak
		bi = aj
		bj = cb
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at + aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak + aX
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an + aY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + O
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au + a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + a1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + a2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bW + a3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b3 + a4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b9 + a5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bO + a6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj + 1797285236
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am + 2036477234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 857760878
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 1634760805
	cc = 64
	if uint32(cc) <= uint32(x) {
		goto F
	}
	t = x
G:
	cd = 0
	if x != 1 {
		goto H
	}
	P = cd
I:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(P+b))))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(N+P))))
	d2 = d0 ^ d1
	*(*uint8)(unsafe.Add(a, uint32(L+P))) = uint8(d2)
J:
	ch = x - t
	if ch != 0 {
		L = L + t
		N = N + t
		x = ch
		O = O + 1
		goto D
	}
	goto y
F:
	t = cc
	goto G
H:
	y = cd
K:
	ce = L + y
	cf = y + b
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	cg = N + y
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	dW = dU ^ dV
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(dW)
	av = 1
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(cf+av))))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(cg+av))))
	dZ = dX ^ dY
	*(*uint8)(unsafe.Add(a, uint32(ce+av))) = uint8(dZ)
	aw = y + 2
	if t&126 != aw {
		y = aw
		goto K
	}
	if t&1 == 0 {
		goto J
	}
	P = aw
	goto I
z:
	Q = 0
	goto A
B:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = d3 + 1
	goto C
k:
	u = dB
	goto l
m:
	A = dC
L:
	dD = R + A
	dE = A + c
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	dF = S + A
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	d8 = d6 ^ d7
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(d8)
	aR = 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(dE+aR))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aR))))
	eb = d9 ^ ea
	*(*uint8)(unsafe.Add(a, uint32(dD+aR))) = uint8(eb)
	aS = A + 2
	if u&126 != aS {
		A = aS
		goto L
	}
	if u&1 == 0 {
		goto o
	}
	U = aS
	goto n
p:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = eg + 1
	goto q
r:
	B = dI
M:
	dJ = ax + B
	dK = l0 + B
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(dK+176))))
	dL = ay + B
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	ej = eh ^ ei
	*(*uint8)(unsafe.Add(a, uint32(dJ))) = uint8(ej)
	dM = 1
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(dK+177))))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(dL+dM))))
	em = ek ^ el
	*(*uint8)(unsafe.Add(a, uint32(dJ+dM))) = uint8(em)
	aT = B + 2
	if q&62 != aT {
		B = aT
		goto M
	}
	if q&1 == 0 {
		goto t
	}
	V = aT
	goto s
}
func Fn18048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, c, r, s, t, u, g, v, w, h, x, y, z, i, A, B int32
	var C, b, D, E, F, j, G, H, I, J, k, K, L, N, l, O int32
	var P, Q, R, n, S, T, o, U, V, d, W, e, X, Y, p, Z int32
	var aa, ab, q, ac int32
	f = 0
	if uint32(l1) < 16 {
		e = f
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch r - 6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		e = f
	}
c:
	return e
b:
	Fn14959(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn14960(m, 8976176, 247, 8616061)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 9, 116, q, q)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return -1
k:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8976176, 184, 8616061)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 9, 120, p, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = h
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if x != 2 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b <= 843141969 {
		goto m
	}
	if base.B2i32(b != 843141970)&base.B2i32(b != 844321604) != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l5)))
	if H != 1 {
		goto f
	}
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8976176, 217, 8616061)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 9, 120, k, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
j:
	w = *(*int32)(unsafe.Add(a, uint32(l5)))
	if w == 1 {
		goto k
	}
	h = 0
	goto d
i:
	s = *(*int32)(unsafe.Add(a, uint32(l5)))
	if s != 0 {
		h = 1
		goto d
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8976176, 176, 8616061)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 9, 119, g, g)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return 0
	}
a:
	return 0
l:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8976176, 196, 8616061)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 9, 117, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
f:
	if b <= 843141969 {
		goto n
	}
	if b == 843141970 {
		goto g
	}
	if b != 844321604 {
		goto b
	}
o:
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P != 0 {
		o = 1
		goto h
	}
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8976176, 232, 8616061)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 9, 131, n, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8976176, 223, 8616061)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 9, 116, l, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return -1
m:
	if base.B2i32(b != 826364754)&base.B2i32(b != 827544388) != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l5)))
	if D != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8976176, 209, 8616061)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 9, 119, j, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
p:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8976176, 240, 8616061)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 9, 132, d, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = d
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(l4))) = o
	return 1
g:
	T = *(*int32)(unsafe.Add(a, uint32(l4)))
	if T == 1 {
		goto p
	}
	o = 0
	goto h
n:
	if b == 826364754 {
		goto g
	}
	if b == 827544388 {
		goto o
	}
	goto b
	goto b
}
func Fn18479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var R, aG, d, S, aH, aI, aJ, T, aK, U, aL, aM, l, aN, aO, n int32
	var aP, aQ, V, aR, e, W, aS, aT, f, aU, g, o, p, q, aV, X int32
	var aW, r, j, Y, Z, aa, s, ab, ac, t, u, ad, ae, v, w, af int32
	var x, y, ag, z, A, ah, ai, aj, ak, al, am, an, ao, aX, B, ap int32
	var aq, C, ar, D, E, as, F, G, at, H, I, au, av, J, aw, k int32
	var ax, K, aY, b, aZ, a0, c, a1, L, a2, ay, a3, az, N, a4, aA int32
	var a5, aB, O, aC, a6, a7, aD, a8, aE, h, aF, P, Q, i int32
	R = 0
	aG = m.G0
	d = aG - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S != 0 {
		goto f
	}
g:
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8982879, 197, 8777779)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 57, 128, T, T)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	i = R
b:
	m.G0 = d + 16
	return i
h:
	U = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if U == 0 {
		goto i
	}
	aL = Fn14336(m, U)
	a = m.M
	aM = base.I32_div_s(aL+7, int32(8))
	l = aM
j:
	if l1 == 0 {
		goto k
	}
	if uint32(l3) < uint32(l) {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = d + 12
	if V != 0 {
		goto m
	}
n:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l4 != 0 {
		goto o
	}
	K = 0
	aY = m.G0
	b = aY - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+100))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	c = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, l1, W, e)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if c <= 0 {
		P = c
		goto c
	}
	if c != 1 {
		goto p
	}
	aC = K
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+aC))))
	aD = a6 & base.B2i32(a7 == 0)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + a8
r:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = c - aE
	if h != 0 {
		goto s
	}
t:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aF == 0 {
		P = h
		goto c
	}
	base.MemoryFill(m, l1+h, int32(0), aF)
	P = h
c:
	m.G0 = b + 16
	Q = P
u:
	if Q <= 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	i = 1
	goto b
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aH != 0 {
		goto h
	}
	goto g
a:
	return 0
i:
	l = -1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	i = 1
	goto b
l:
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8982879, 207, 8777779)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 106, n, n)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	i = n
	goto b
m:
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+68))
	*(*int32)(unsafe.Add(a, uint32(V))) = aR
	goto n
o:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+100))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	f = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, l1, W, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if f <= 0 {
		goto w
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = p - 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aV&4 != 0 {
		goto x
	}
	if p == 0 {
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	B = *(*int32)(unsafe.Add(a, uint32(aX+q<<2)))
	ap = 0
	aq = 16
	C = int32(uint32(B) >> (uint(aq) % 32))
	if C != 0 {
		goto z
	}
	ar = ap
A:
	if C != 0 {
		goto B
	}
	D = B
C:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto D
	}
	as = 0
E:
	if E != 0 {
		goto F
	}
	F = D
G:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto H
	}
	at = 0
I:
	if G != 0 {
		goto J
	}
	H = F
K:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto L
	}
	au = 0
M:
	if I != 0 {
		goto N
	}
	av = H
O:
	J = q<<5 | base.B2i32(B != ap) | ar | as | at | au + base.B2i32(1 < uint32(av))
d:
	aw = base.I32_div_s(J+7, int32(8))
	k = aw - f
	if k <= 0 {
		goto e
	}
	if f != 0 {
		goto P
	}
Q:
	if k == 0 {
		goto e
	}
	base.MemoryFill(m, l1, int32(0), k)
e:
	ax = aw
R:
	Q = ax
	goto u
w:
	ax = f
	goto R
x:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < X {
		goto S
	}
	an = o
T:
	if p != 0 {
		goto U
	}
	ao = 0
V:
	J = ao
	goto d
S:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	r = aW
	j = q
	Y = o
	Z = X
	aa = o
W:
	if j != 0 {
		goto X
	}
	s = -1
Y:
	ab = 0
	ac = 16
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	u = int32(uint32(t) >> (uint(ac) % 32))
	if u != 0 {
		goto Z
	}
	ad = ab
aa:
	ae = 0
	if u != 0 {
		goto ab
	}
	v = t
ac:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto ad
	}
	af = ae
ae:
	if w != 0 {
		goto af
	}
	x = v
ag:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto ah
	}
	ag = 0
ai:
	if y != 0 {
		goto aj
	}
	z = x
ak:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto al
	}
	ah = 0
am:
	if A != 0 {
		goto an
	}
	ai = z
ao:
	if j != 0 {
		goto ap
	}
	aj = ad | base.B2i32(t != ae) | af | ag | ah + base.B2i32(1 < uint32(ai))
aq:
	ak = (s^-1)&32 + Y + aj
	al = 1
	am = Z - al
	if am != 0 {
		r = r + 4
		j = j - al
		Y = ak
		Z = am
		aa = s
		goto W
	}
	an = ak
	goto T
X:
	s = aa
	goto Y
Z:
	ad = ac
	goto aa
ab:
	v = u
	goto ac
ad:
	af = 8
	goto ae
af:
	x = w
	goto ag
ah:
	ag = 4
	goto ai
aj:
	z = y
	goto ak
al:
	ah = 2
	goto am
an:
	ai = A
	goto ao
ap:
	aj = ab
	goto aq
U:
	ao = an
	goto V
y:
	J = 0
	goto d
z:
	ar = aq
	goto A
B:
	D = C
	goto C
D:
	as = 8
	goto E
F:
	F = E
	goto G
H:
	at = 4
	goto I
J:
	H = G
	goto K
L:
	au = 2
	goto M
N:
	av = I
	goto O
P:
	base.MemoryCopy(m, k+l1, l1, f)
	goto Q
p:
	L = K
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ay = l1 + L
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	az = 0
	N = a2 & base.B2i32(a3 == az)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = N + a4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ay+1))))
	aB = N & base.B2i32(a5 == az)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB + aA
	O = L + 2
	if c&2147483646 != O {
		L = O
		goto ar
	}
	if c&1 == 0 {
		goto r
	}
	aC = O
	goto q
s:
	base.MemoryCopy(m, l1, aE+l1, h)
	goto t
v:
	i = 0
	goto b
}
func Fn19054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, n, o, p, q, f, r, g, h, s, t, u, i, v, w, b int32
	var c, x, j, y, z, A, B, C, D, E, k, l, F int32
	var G, H, I, J, d, K, L, N, O, P, Q, R, S int64
	e = l2
	n = Fn19055(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
e:
	return 0
b:
	w = m.G0
	b = w + -64
	m.G0 = b
	base.MemoryFill(m, l0+32, int32(0), int32(88))
	G = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	c = l0 + 120
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = x
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j ^ 1779033703
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y ^ -1150833019
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z ^ 1013904242
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A ^ -1521486534
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B ^ 1359893119
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C ^ -1694144372
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D ^ 528734635
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E ^ 1541459225
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	k = int32(uint32(j)>>8) & 255
	if k != 0 {
		goto f
	}
g:
	l = 64
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = S
	Fn15844(m, b, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b - -64
		return 1
	}
a:
	return 0
d:
	if l1 != 0 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+121)))
	if s != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8981143, 119, 8474659)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 114, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
h:
	if uint32(e-33) <= 4294967263 {
		goto i
	}
	g = l0 + 152
	if e != 0 {
		goto j
	}
k:
	if 31 < uint32(e) {
		goto c
	}
	h = 32 - e
	if h == 0 {
		goto c
	}
	base.MemoryFill(m, e+g, int32(0), h)
c:
	*(*uint8)(unsafe.Add(a, uint32(l0+120)+1)) = uint8(e)
	goto b
i:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8981143, 96, 8405556)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 105, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
j:
	base.MemoryCopy(m, g, l1, e)
	goto k
f:
	base.MemoryCopy(m, b, l0+152, k)
	goto g
}
func Fn19089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, H, p, u, n, e, f, j, g, h, I, J, K, L, N, O int32
	var P, q, Q, R, S, b, i, c, d, v, w, x, T, y, U, V int32
	var z, W, r, k, A, X, Y, B, C, s, Z, D, E, F, aa, ab int32
	var ac, ad, t, G, ae, af, ag, l int32
	o = 0
	H = m.G0
	p = H - 16
	m.G0 = p
	if l0 == o {
		goto j
	}
	if l1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto f
	}
	n = l1
	e = o
	f = o
	j = u
	g = o
	h = o
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch I - 100 {
	case 0:
		goto l
	default:
		b = e
		i = f
		c = g
		d = h
	case 7:
		goto m
	case 12:
		goto n
	case 16:
		goto o
	}
a:
	v = n + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		n = v
		e = b
		f = i
		j = w
		g = c
		h = d
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = T
q:
	if c == 0 {
		goto g
	}
	U = Fn17074(m, l0+8, c, i, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U != 0 {
		goto g
	}
	l = 0
c:
	m.G0 = p + 16
	return l
j:
	l = 0
	goto c
e:
	l = 1
	goto c
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
	}
r:
	goto e
d:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	Fn14960(m, 8963765, q, 8612147)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = j
	Fn14961(m, 57, 252, 8908320, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	l = 0
	goto c
o:
	P = Fn27948(m, 8773025, j+1)
	a = m.M
	if P != 0 {
		b = e
		i = f
		c = g
		d = h
		goto a
	}
	if h == 0 {
		b = e
		i = f
		c = g
		d = n
		goto a
	}
	q = 186
	goto d
n:
	O = Fn27948(m, 8549525, j+1)
	a = m.M
	if O != 0 {
		b = e
		i = f
		c = g
		d = h
		goto a
	}
	if f == 0 {
		b = e
		i = n
		c = g
		d = h
		goto a
	}
	q = 175
	goto d
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if K != 101 {
		b = e
		i = f
		c = g
		d = h
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if L != 121 {
		b = e
		i = f
		c = g
		d = h
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if N != 0 {
		b = e
		i = f
		c = g
		d = h
		goto a
	}
	if e == 0 {
		b = n
		i = f
		c = g
		d = h
		goto a
	}
	q = 162
	goto d
l:
	J = Fn27948(m, 8445567, j+1)
	a = m.M
	if J != 0 {
		b = e
		i = f
		c = g
		d = h
		goto a
	}
	if g == 0 {
		b = e
		i = f
		c = n
		d = h
		goto a
	}
	q = 128
	goto d
b:
	return 0
p:
	y = 0
	goto q
g:
	if b != 0 {
		goto s
	}
t:
	if d == 0 {
		goto e
	}
	ae = Fn15912(m, d, l0+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != 0 {
		goto e
	}
	l = 0
	goto c
s:
	z = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if W != 5 {
		l = z
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto u
	}
v:
	B = 1
	if uint32(k) <= uint32(B) {
		goto w
	}
	C = k
x:
	s = Fn15838(m, C, 8974064, 185)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	D = 0
	if s == D {
		G = D
		goto y
	}
	if k == 0 {
		goto h
	}
	if k == 0 {
		goto h
	}
	base.MemoryCopy(m, s, r, k)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r == 0 {
		goto z
	}
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = Fn15711(m, ab, r, k, E)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	t = ac
i:
	G = t
y:
	if G == 0 {
		l = z
		goto c
	}
	goto t
u:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15843(m, A, X, 8974064, 183)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto v
w:
	C = B
	goto x
z:
	F = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa != 0 {
		t = F
		goto i
	}
	if E == 0 {
		t = F
		goto i
	}
	goto A
	goto r
}
func Fn19904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, H, b, r, s, e, I, t, J, f, u, g, v, j, K, L int32
	var k, N, O, l, w, n, P, Q, x, R, c, h, S, T, y, o int32
	var z, A, U, B, V, W, X, p, C, D, E, Y, q, Z, i, aa int32
	var ab, F, G int32
	d = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l5))) = d
	if l0 == d {
		goto g
	}
	r = 8891348
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+97)))
	switch s - 109 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8:
		e = r
		goto b
	case 9:
		goto i
	default:
	}
	if s != 186 {
		e = r
		goto b
	}
h:
	e = 8921611
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	Fn19851(m, 21, 8598610, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 148759
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796037
	t = 21
	Fn19851(m, t, 9005116, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	G = t
k:
	m.G0 = b + 32
	return G
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f <= 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f != 1 {
		goto m
	}
	w = d
n:
	n = *(*int32)(unsafe.Add(a, uint32(u+w<<4)+4))
	if n == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = Q
c:
	x = Fn20078(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x != 0 {
		goto o
	}
p:
	q = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if Z == q {
		F = q
		goto q
	}
	i = q
d:
	aa = Fn19916(m, l0, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	F = aa
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+456)) = 0
	G = F
	goto k
i:
	if l1 != 0 {
		goto l
	}
	goto j
g:
	e = 9081039
	goto b
a:
	return 0
m:
	g = u + 20
	v = d
r:
	j = *(*int32)(unsafe.Add(a, uint32(g-16)))
	if j != 0 {
		goto s
	}
t:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k != 0 {
		goto u
	}
v:
	l = v + 2
	if f&2147483646 != l {
		g = g + 32
		v = l
		goto r
	}
	if f&1 == 0 {
		goto c
	}
	w = l
	goto n
s:
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = L
	goto t
u:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = O
	goto v
o:
	c = x
	h = 0
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if S != 0 {
		i = c
		goto d
	}
	if c != 513 {
		goto e
	}
	if 25 <= h {
		goto e
	}
	D = h + 1
x:
	E = Fn20078(m, l0, l1, l2, l3, l4, l5, l6)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if E != 0 {
		c = E
		h = D
		goto w
	}
	goto p
e:
	if c != 17 {
		i = c
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if T != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if y <= 0 {
		goto f
	}
	o = 12
	z = 0
	A = y
y:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(U+o)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(B)+78)))
	if V&8 != 0 {
		goto z
	}
	p = A
A:
	C = z + 1
	if C < p {
		o = o + 16
		z = C
		A = p
		goto y
	}
f:
	if h == 0 {
		D = 1
		goto x
	}
	i = 17
	goto d
z:
	Fn19953(m, B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = X
	goto A
}
func Fn19942(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, c, e, g, w, x, y, z, A, B, q, C, D, E, F int32
	var G, H, k, o, I, J, K, L, N, O, P, Q, R, l, h, f int32
	var S, T, r, i, d, U, V, s, W, X, j, Y, p, t, Z, aa int32
	var u, ab, ac, ad, ae, af, ag, n int32
	var ah, ai int64
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v != 0 {
		n = 0
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if w&4 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+28))
	y = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(x) < uint32(y) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+104))
	if z == 0 {
		goto f
	}
	A = Fn19946(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	k = A
d:
	if k != 0 {
		n = k
		goto a
	}
f:
	o = 0
	ah = *(*int64)(unsafe.Add(a, _consts[109]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(c))) = ai
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = int32(uint32(I) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+38)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(K)
	L = 257
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = 8256
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(P)
	Q = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(Q)
	R = O - N
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(R)
	base.MemoryFill(m, c+24, o, int32(76))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if S&12 == o {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+40))
	r = T - l
	if r == 0 {
		goto e
	}
	base.MemoryFill(m, h+l, int32(0), r)
e:
	i = h + l
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+7)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(i)+1)) = d
	U = 13
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(f)+40))
	s = 8
	W = int32(uint32(V) >> (uint(s) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+5)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*uint8)(unsafe.Add(a, uint32(i)+6)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(d)
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 14035
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 14036
	Y = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(Y)
	p = l + s
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h + p
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t)+21)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(t)+30))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = aa
	u = *(*int32)(unsafe.Add(a, uint32(f)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h + u
	ab = u - j
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(ab)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(d)
	ac = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = (ac - p) & 65535
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	ae = ad | 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(c)+54)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(d)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	*(*uint8)(unsafe.Add(a, uint32(c)+67)) = uint8(ag)
	*(*uint8)(unsafe.Add(a, uint32(c)+66)) = uint8(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+64)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(j)
	n = o
a:
	return n
b:
	q = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if q != 0 {
		n = q
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+156))
	D = *(*int32)(unsafe.Add(a, uint32(g)+168))
	if uint32(D) < uint32(C) {
		goto g
	}
	G = Fn19948(m, e)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		k = G
		goto d
	}
c:
	return 0
g:
	E = Fn19947(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	k = E
	goto d
}
func Fn20175(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var u, R, b, S, T, g, U, V, W, v, X, h, w, Y, Z, aa int32
	var e, ab, ac, x, ad, i, ae, af, y, ag, j, d, ah, k, ai, aj int32
	var z, ak, A, B, C, l, D, E, n, f, F, al, am, an, ao, o int32
	var p, G, H, I, q, J, ap, K, L, N, O, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, r, s, c int32
	var P, t, Q, aB, aC, aD int64
	_, _ = av, ax
	u = 0
	R = m.G0
	b = R - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+24))
	g = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l0, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if g != 0 {
		c = g
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if P < 16 {
		c = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	v = m.T0[W].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, b, 4, P-16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if v != 0 {
		c = v
		goto a
	}
	h = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	e = w | (Y<<16 | Z<<24 | aa<<8)
	t = base.I64_extend_i32_u(e)
	if uint64(l1) <= uint64(t) {
		c = h
		goto a
	}
	if e == 0 {
		c = h
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if Q-16 < t {
		c = h
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	x = m.T0[ac].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, b, 4, Q-12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if x != 0 {
		c = x
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	y = m.T0[af].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, b, 8, aB-8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if y != 0 {
		c = y
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)))
	if aC != -2926318169871755815 {
		c = 0
		goto a
	}
	j = e + 6
	d = Fn19863(m, base.I64_extend_i32_u(j))
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if d == 0 {
		goto e
	}
	if j != 0 {
		goto f
	}
g:
	k = d + 4
	aD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	z = m.T0[aj].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, k, e, aD-t-16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if z != 0 {
		goto c
	}
	A = 8
	B = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(A)%32)) ^ base.I32_rotr(i, A)
	C = 3
	l = w & C
	D = 0
	if uint32(C) <= uint32(e-1) {
		goto h
	}
	G = B
	H = D
i:
	I = G
	q = H + d + 4
	J = l
j:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	K = I - ap
	L = 1
	N = J - L
	if N != 0 {
		I = K
		q = q + L
		J = N
		goto j
	}
	O = K
k:
	if O != 0 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aq == 0 {
		goto c
	}
	r = 0
	s = k
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	c = r
a:
	m.G0 = b + 16
	return c
b:
	return 0
e:
	r = 7
	s = u
	goto d
f:
	base.MemoryFill(m, d, int32(0), j)
	goto g
c:
	ar = *(*int32)(unsafe.Add(a, _consts[111]))
	if ar != 0 {
		goto l
	}
m:
	az = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[az].(func(*base.Module, int32))(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	r = z
	s = 0
	goto d
h:
	E = B
	n = D
n:
	f = n + d
	F = 4
	al = int32(*(*int8)(unsafe.Add(a, uint32(f+F))))
	am = int32(*(*int8)(unsafe.Add(a, uint32(f+5))))
	an = int32(*(*int8)(unsafe.Add(a, uint32(f+6))))
	ao = int32(*(*int8)(unsafe.Add(a, uint32(f+7))))
	o = E - (al + am + an + ao)
	p = n + F
	if e-l != p {
		E = o
		n = p
		goto n
	}
	if l == 0 {
		O = o
		goto k
	}
	G = o
	H = p
	goto i
l:
	as = *(*int32)(unsafe.Add(a, _consts[113]))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = 25702016
	aw = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = aw - at
	ax = 25702052
	ay = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = ay - 1
	goto m
}
func Fn20299(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, b, D, E, l, n, d, F, o, G, p, q, H, r, I, h int32
	var J, K, i, e, s, t, L, f, N, O, j, u, P, v, w, Q int32
	var R, k, x, S, y, T, g, z, A, U, B, V, c int32
	C = m.G0
	b = C - 96
	m.G0 = b
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	d = l + n
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	o = 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	p = 1
	q = (F<<(uint(o)%32) | G - p) & 65535
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	r = q + H + p
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(I)+40))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	i = J | K<<(uint(o)%32)
	if i == 0 {
		g = r
		goto c
	}
	if uint32(i) <= uint32(q) {
		goto e
	}
	e = i
	s = r
f:
	if h-4 < e {
		goto g
	}
	f = e + l
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	j = N<<8 | O
	if uint32(j) <= 3 {
		goto h
	}
	v = e + j
	w = s + j
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = Q | R<<8
	if uint32(v+4) <= uint32(k) {
		e = k
		s = w
		goto f
	}
	if k != 0 {
		goto i
	}
	if uint32(v) <= uint32(h) {
		g = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 75380
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8645452
	y = 11
	Fn19851(m, y, 9005116, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	c = y
a:
	m.G0 = b + 96
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 75357
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8645452
	B = 11
	Fn19851(m, B, 9005116, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	c = B
	goto a
c:
	if g <= h {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 75392
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	A = 11
	Fn19851(m, A, 9005116, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	c = A
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 75362
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	t = 11
	Fn19851(m, t, 9005116, b+16)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = t
		goto a
	}
b:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 75368
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	u = 11
	Fn19851(m, u, 9005116, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = u
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 75376
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8645452
	x = 11
	Fn19851(m, x, 9005116, b - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	c = x
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (g - z) & 65535
	c = 0
	goto a
j:
	z = E + n + D<<1 + 8
	if z <= g {
		goto k
	}
	goto d
	goto d
}
func Fn20543(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, c, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	_, _, _, _, _, _ = r, t, I, K, aa, ac
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto k
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if b == 0 {
		goto b
	}
	if l0 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(f) <= uint32(b) {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(g) <= uint32(b) {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(i) {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if c != 0 {
		goto m
	}
n:
	if l0 == 0 {
		goto g
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(P) <= uint32(l1) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(Q) <= uint32(l1) {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(S) {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
d:
	ag = m.G0
	m.G0 = ag + 32
	return
k:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = *(*int32)(unsafe.Add(a, _consts[111]))
	if n != 0 {
		goto p
	}
q:
	v = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if k == 0 {
		goto e
	}
	Fn19856(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
a:
	return
p:
	o = *(*int32)(unsafe.Add(a, _consts[113]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 25702016
	s = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = s - p
	t = 25702052
	u = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = u - 1
	goto q
g:
	W = *(*int32)(unsafe.Add(a, _consts[111]))
	if W != 0 {
		goto r
	}
s:
	ae = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[ae].(func(*base.Module, int32))(m, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
m:
	if l0 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(x) <= uint32(c) {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(y) <= uint32(c) {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(A) {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	goto c
i:
	E = *(*int32)(unsafe.Add(a, _consts[111]))
	if E != 0 {
		goto u
	}
v:
	N = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[N].(func(*base.Module, int32))(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto n
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if C == 0 {
		goto i
	}
	Fn19856(m, l0, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
t:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto c
u:
	F = *(*int32)(unsafe.Add(a, _consts[113]))
	G = m.T0[F].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = 25702016
	J = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = J - G
	K = 25702052
	L = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = L - 1
	goto v
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if U == 0 {
		goto g
	}
	Fn19856(m, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	goto d
r:
	X = *(*int32)(unsafe.Add(a, _consts[113]))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 25702016
	ab = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = ab - Y
	ac = 25702052
	ad = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = ad - 1
	goto s
}
func Fn20760(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, f, k, l, n, o, p, q, r, s, t, u, v, j, w int32
	var g, c, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, h, b, T, U, V, W, X, Y, Z int32
	var d, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	_, _, _, _, _, _ = p, r, L, O, ae, ag
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if e&17408 == 0 {
		goto b
	}
	if e&1024 == 0 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if i&1 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if f != 0 {
		goto j
	}
	j = i
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	w = j & 254
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(w)
	return
b:
	return
e:
	if e&16384 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if g == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if c != 0 {
		goto l
	}
	h = g
m:
	if l0 == 0 {
		d = h
		goto f
	}
	b = h
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(T) <= uint32(b) {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(U) <= uint32(b) {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(W) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto b
j:
	k = *(*int32)(unsafe.Add(a, _consts[111]))
	if k != 0 {
		goto o
	}
p:
	t = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[t].(func(*base.Module, int32))(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	j = v
	goto k
o:
	l = *(*int32)(unsafe.Add(a, _consts[113]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = 25702016
		q = *(*int32)(unsafe.Add(a, _consts[114]))
		*(*int32)(unsafe.Add(a, _consts[114])) = q - n
		r = 25702052
		s = *(*int32)(unsafe.Add(a, _consts[115]))
		*(*int32)(unsafe.Add(a, _consts[115])) = s - 1
		goto p
	}
a:
	return
f:
	if d == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[111]))
	if aa != 0 {
		goto q
	}
r:
	ai = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[ai].(func(*base.Module, int32))(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
l:
	if l0 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(x) <= uint32(c) {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(y) <= uint32(c) {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(B) {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = D
	goto d
h:
	H = *(*int32)(unsafe.Add(a, _consts[111]))
	if H != 0 {
		goto t
	}
u:
	Q = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[Q].(func(*base.Module, int32))(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = S
	goto m
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if E == 0 {
		goto h
	}
	Fn19856(m, l0, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = G
	goto d
s:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	A = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = A
	goto d
t:
	I = *(*int32)(unsafe.Add(a, _consts[113]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25702016
	N = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = N - J
	O = 25702052
	P = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = P - 1
	goto u
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if Y == 0 {
		d = b
		goto f
	}
	Fn19856(m, l0, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
n:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto c
q:
	ab = *(*int32)(unsafe.Add(a, _consts[113]))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 25702016
	af = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = af - ac
	ag = 25702052
	ah = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = ah - 1
	goto r
}
func Fn20911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, P, Q, R, S, T, U, V, W, v float64
	var c, b, X, aV, j, w, g, d, aW, aX, aY, Y, Z, aa, C, D int32
	var ab, ac, ad, ae, E, k, af, aZ, a0, ag, ah, a1, ai, l, a2, a3 int32
	var n, x, h, e, a4, a5, a6, aj, ak, al, F, G, am, an, ao, ap int32
	var H, o, aq, a7, a8, ar, as, a9, at, p, au, ba, av, aw, ax, ay int32
	var I, az, y, bb, bc, bd, be, bf, aA, bg, z, aB, A, bh, bi, J int32
	var aC, bj, q, B, i, f, bk, bl, bm, aD, aE, aF, K, L, aG, aH int32
	var aI, aJ, N, r, aK, bn, bo, aL, aM, bp, aN, s, bq, br, aO, aP int32
	var bs, aQ, aR, bt, aS, O, aT, aU, bu, t int32
	u = float64(0)
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -16
	X = 1
	aV = m.G0
	j = aV - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c + -32
	w = l0
	g = 8875536
	d = 0
i:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	aX = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<1)+uint32(_consts[116]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Z == 48 {
		goto j
	}
	aa = Z - 49
	C = w
	D = aa
	ab = 0
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32((ac-58)&255) < 246 {
		l = d
		goto a
	}
	ad = 1
	ae = ab*10 + ac - 48
	if D&255 != 0 {
		C = C + ad
		D = D - ad
		ab = ae
		goto k
	}
	E = w + aa&255 + 1
	k = ae
l:
	if k < base.I32_extend8_s(aW-48) {
		l = d
		goto a
	}
	if aY < k {
		l = d
		goto a
	}
	if Y == 0 {
		goto m
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if Y != a0 {
		l = d
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag + ah
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = k
	ai = 1
	w = E + ai
	g = g + ah
	d = d + ai
	goto i
b:
	m.G0 = b - -64
	return t
n:
	if l != 2 {
		t = X
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if a2 == 58 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	y = l0 + 5
	v = u
e:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(bb)
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+42)) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	aA = bf & -2
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(aA)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*float64)(unsafe.Add(a, uint32(l1)+32)) = base.F64_add(v, base.F64_convert_i32_s(bg))
	z = y
p:
	aB = 1
	A = z + aB
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[117]))))
	if bi&aB != 0 {
		z = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(A-1))))
	switch J - 43 {
	case 0:
		goto q
	default:
	case 2:
		aC = -1
		goto f
	}
	if J&223 == 90 {
		aQ = aA
		aR = A
		goto g
	}
	t = base.B2i32(J != 0)
	goto b
a:
	goto n
j:
	E = w
	k = 0
	goto l
m:
	af = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af + 4
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = k
	l = d + 1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -20
	a3 = m.G0
	n = a3 - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c + -48
	x = l0 + 6
	h = 8875548
	e = 0
r:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<1)+uint32(_consts[116]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ak == 48 {
		goto s
	}
	al = ak - 49
	F = x
	G = al
	am = 0
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if uint32((an-58)&255) < 246 {
		p = e
		goto c
	}
	ao = 1
	ap = am*10 + an - 48
	if G&255 != 0 {
		F = F + ao
		G = G - ao
		am = ap
		goto t
	}
	H = x + al&255 + 1
	o = ap
u:
	if o < base.I32_extend8_s(a4-48) {
		p = e
		goto c
	}
	if a6 < o {
		p = e
		goto c
	}
	if aj == 0 {
		goto v
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aj != a8 {
		p = e
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+12))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar + as
	a9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = o
	at = 1
	x = H + at
	h = h + as
	e = e + at
	goto r
w:
	if p != 1 {
		t = X
		goto b
	}
	au = l0 + 8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ba != 46 {
		y = au
		v = u
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if uint32((av-58)&255) < 246 {
		y = au
		v = u
		goto e
	}
	aw = av
	ax = l0 + 9
	P = u
	Q = float64(1)
x:
	R = float64(10)
	ay = 255
	S = base.F64_add(base.F64_add(base.F64_mul(P, R), base.F64_convert_i32_u(aw&ay)), float64(-48))
	T = base.F64_mul(Q, R)
	I = ax + 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if 245 < uint32((az-58)&ay) {
		aw = az
		ax = I
		P = S
		Q = T
		goto x
	}
	U = float64(0.999)
	V = base.F64_div(S, T)
	if base.F64_gt(V, U) != 0 {
		goto y
	}
	W = V
z:
	y = I
	v = W
	goto e
c:
	goto w
s:
	H = x
	o = 0
	goto u
v:
	aq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aq + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = o
	p = e + 1
	goto c
y:
	W = U
	goto z
h:
	O = aS
A:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aU = 1
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[117]))))
	if bu&aU != 0 {
		O = O + aU
		goto A
	}
	t = base.B2i32(aT != 0)
	goto b
g:
	bt = aQ&231 | 8
	*(*uint8)(unsafe.Add(a, uint32(l1)+44)) = uint8(bt)
	aS = aR
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -4
	bj = m.G0
	q = bj - 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	B = A
	i = 8875544
	f = 0
B:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bl = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[116]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aE == 48 {
		goto C
	}
	aF = aE - 49
	K = B
	L = aF
	aG = 0
D:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if uint32((aH-58)&255) < 246 {
		s = f
		goto d
	}
	aI = 1
	aJ = aG*10 + aH - 48
	if L&255 != 0 {
		K = K + aI
		L = L - aI
		aG = aJ
		goto D
	}
	N = B + aF&255 + 1
	r = aJ
E:
	if r < base.I32_extend8_s(bk-48) {
		s = f
		goto d
	}
	if bm < r {
		s = f
		goto d
	}
	if aD == 0 {
		goto F
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aD != bo {
		s = f
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aL + aM
	bp = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = r
	aN = 1
	B = N + aN
	i = i + aM
	f = f + aN
	goto B
q:
	aC = 1
	goto f
G:
	if s != 2 {
		t = 1
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	br = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aO = bq + br*60
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = aO * aC
	aP = z + 6
	if aO != 0 {
		aS = aP
		goto h
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	aQ = bs
	aR = aP
	goto g
d:
	goto G
C:
	N = B
	r = 0
	goto E
F:
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aK + 4
	bn = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = r
	s = f + 1
	goto d
}
func Fn20921(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, s, y, z, i int64
	var f, c, W, X, Y, Z, aa, ab, ac, k, A, B, ad, ae, af, ag int32
	var g, j, o, ah, ai, C, aj, ak, al, am, l, h, D, an, ao, t int32
	var E, u, F, ap, v, b, d, G, aq, ar, p, H, I, as, at, au int32
	var av, aw, ax, J, K, L, ay, az, aA, aB, n, w, q, aC, N, O int32
	var P, Q, aD, aE, aF, aG, R, aH, aI, aJ, x, S, T, U, V, aK int32
	var r, aL, aM, aN int32
	e = 0
	f = m.G0
	c = f + -64
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = Fn20372(m, Y, f+-56)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k == 0 {
		goto d
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	B = 514
	if A&B != B {
		goto i
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if ad != 1 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	g = ae
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if o&2 == 0 {
		goto j
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	if ah != 1 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = ai
	h = g
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	D = Fn20373(m, f+-56, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if ao != 0 {
		goto g
	}
	if D <= 0 {
		goto g
	}
	t = D - 1
n:
	E = 1
	u = t + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t+h+E))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[118]))))
	if ap != 0 {
		t = u
		goto n
	}
	if F == 0 {
		i = e
		goto e
	}
	v = h + u
	b = 0
c:
	d = v + b
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch G - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto o
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto a
	case 38:
		goto p
	default:
	}
	switch G - 194 {
	case 0:
		goto q
	default:
	case 31:
		goto r
	case 32:
		goto s
	case 33:
		goto t
	case 45:
		goto u
	}
a:
	Q = b + u
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Q+h))))
	if aD != 0 {
		goto g
	}
	aE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+45)) = uint8(aE)
	if 0 < Q {
		i = e
		goto e
	}
g:
	Fn20375(m, f+-56)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if aG == 0 {
		goto v
	}
	Fn20375(m, f+-56)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	Fn19997(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
d:
	m.G0 = c - -64
	return
e:
	Fn20375(m, f+-56)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	if aL&144 != 0 {
		goto w
	}
	aN = 4
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(aN)
	*(*int64)(unsafe.Add(a, uint32(r))) = i
	goto d
b:
	return
l:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = Fn20385(m, f+-56, 0, ab, 1)
	a = m.M
	i = base.I64_extend_i32_u(ac)
	goto e
i:
	if A&1 != 0 {
		goto d
	}
	af = Fn19870(m, k, 1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	g = af
	goto m
j:
	if o&16 != 0 {
		goto x
	}
	if o&1 != 0 {
		l = 0
		h = g
		goto f
	}
	ak = Fn19987(m, j, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = ak
	h = am
	goto f
x:
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if o&1024 == 0 {
		l = C
		h = g
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	l = aj + C
	h = g
	goto f
y:
	n = b + 2
z:
	w = v + n
	q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if q != 226 {
		goto A
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if aC != 128 {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if N&254 == 168 {
		goto B
	}
h:
	n = n + 1
	goto z
q:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aB != 160 {
		goto a
	}
	b = b + 2
	goto c
r:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if az != 154 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aA != 128 {
		goto a
	}
	b = b + 3
	goto c
s:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch ax - 128 {
	case 0:
		goto C
	case 1:
		goto D
	default:
		goto a
	}
t:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if av != 128 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aw != 128 {
		goto a
	}
	b = b + 3
	goto c
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if at != 187 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if au != 191 {
		goto a
	}
	b = b + 3
	goto c
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	switch aq - 42 {
	case 0:
		goto E
	default:
		goto a
	case 5:
		goto y
	}
o:
	b = b + 1
	goto c
E:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ar == 0 {
		goto a
	}
	p = b + 4
F:
	H = v + p
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H-1))))
	if I != 47 {
		goto G
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H-2))))
	if as == 42 {
		b = p
		goto c
	}
H:
	p = p + 1
	goto F
G:
	if I == 0 {
		goto a
	}
	goto H
D:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if ay != 159 {
		goto a
	}
	b = b + 3
	goto c
C:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if 0 <= base.I32_extend8_s(J) {
		goto a
	}
	K = J & 255
	if 139 <= uint32(K) {
		goto I
	}
J:
	b = b + 3
	goto c
I:
	L = K - 168
	if 7 < uint32(L) {
		goto a
	}
	if int32(1)<<(uint(L)%32)&131 == 0 {
		goto a
	}
	goto J
k:
	b = O + base.B2i32(P != 0)
	goto c
B:
	O = n + 2
	P = N
	goto k
A:
	if 13 < uint32(q) {
		goto h
	}
	if int32(1)<<(uint(q)%32)&9217 == 0 {
		goto h
	}
	O = n
	P = q
	goto k
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = aJ
	S = R
	s = e
L:
	T = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if T != 0 {
		goto M
	}
	z = s
N:
	i = z + 1
	goto e
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if R != 0 {
		goto K
	}
	i = 1
	goto e
M:
	U = 1
	y = s + base.I64_extend_i32_u(base.B2i32(-65 < T))
	V = S - U
	if V != 0 {
		x = x + U
		S = V
		s = y
		goto L
	}
	z = y
	goto N
w:
	Fn19920(m, r, i)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn21053(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, c, o, p, q, i, r, s, j, C, D, E, F, G, H int32
	var I, J, K, L, N, k, t, O, P, Q, R, S, T, U, V, W int32
	var X, d, l, n, u, Y, v, f, w, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, g, x, y, z, ak, h, A, al, am, an, ao, ap int32
	var e int64
	_, _, _, _, _, _ = G, I, S, U, ad, af
	B = m.G0
	b = B - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if c != 0 {
		goto b
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto d
	}
e:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if am != 0 {
		goto f
	}
g:
	Fn21055(m, l0, 1, 9355702, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn21017(m, l0, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	m.G0 = b + 48
	return ap
b:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o - p
	if o <= p {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	goto c
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < q {
		goto j
	}
k:
	O = *(*int32)(unsafe.Add(a, _consts[111]))
	if O != 0 {
		goto l
	}
m:
	W = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[W].(func(*base.Module, int32))(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto i
j:
	i = c + 40
	r = q
	s = 0
n:
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto o
	}
	k = r
p:
	t = s + 1
	if t < k {
		i = i + 12
		r = k
		s = t
		goto n
	}
	goto k
o:
	C = *(*int32)(unsafe.Add(a, _consts[111]))
	if C != 0 {
		goto q
	}
r:
	K = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[K].(func(*base.Module, int32))(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k = N
	goto p
q:
	D = *(*int32)(unsafe.Add(a, _consts[113]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		G = 25702016
		H = *(*int32)(unsafe.Add(a, _consts[114]))
		*(*int32)(unsafe.Add(a, _consts[114])) = H - E
		I = 25702052
		J = *(*int32)(unsafe.Add(a, _consts[115]))
		*(*int32)(unsafe.Add(a, _consts[115])) = J - 1
		goto r
	}
a:
	return 0
l:
	P = *(*int32)(unsafe.Add(a, _consts[113]))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 25702016
	T = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = T - Q
	U = 25702052
	V = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = V - 1
	goto m
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < l {
		goto s
	}
	y = l
t:
	z = y << 2
	if z != 0 {
		goto u
	}
v:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	goto e
s:
	n = 0
	u = l
w:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+20))
	v = *(*int32)(unsafe.Add(a, uint32(Y+n<<2)))
	if v != 0 {
		goto x
	}
	g = u
y:
	x = n + 1
	if x < g {
		n = x
		u = g
		goto w
	}
	y = g
	goto t
x:
	f = v
z:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, _consts[111]))
	if Z != 0 {
		goto A
	}
B:
	ah = *(*int32)(unsafe.Add(a, _consts[112]))
	m.T0[ah].(func(*base.Module, int32))(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if w != 0 {
		f = w
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = aj
	goto y
A:
	aa = *(*int32)(unsafe.Add(a, _consts[113]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25702016
	ae = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = ae - ab
	af = 25702052
	ag = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, _consts[115])) = ag - 1
	goto B
u:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	base.MemoryFill(m, ak, int32(0), z)
	goto v
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	goto g
}
func Fn21163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a3, k, b, a4, S, T, B, U, V, W, e, C, X, Y, Z, D int32
	var aa, l, ab, r, ac, E, ad, ae, F, s, af, ag, ah, ai, aj, ak int32
	var a5, al, f, a6, t, n, c, a7, am, G, a8, a9, ba, an, ao, ap int32
	var g, H, aq, ar, as, I, at, o, au, u, av, J, aw, ax, K, v int32
	var ay, az, aA, aB, aC, aD, bb, aE, h, bc, w, p, aF, aG, d, L int32
	var aH, N, aI, aJ, aK, i, O, aL, aM, aN, P, aO, q, aP, x, aQ int32
	var Q, aR, aS, R, y, aT, aU, aV, aW, aX, aY, bd, aZ, j, be, z int32
	var A, a0, a1, a2 int32
	a3 = m.G0
	k = a3 - 16
	m.G0 = k
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(a4) <= uint32(b) {
		S = -1
		*(*int32)(unsafe.Add(a, uint32(l2))) = S
		a2 = S
	} else {
		T = int32(*(*int8)(unsafe.Add(a, uint32(b))))
		B = T & 255
		if 0 <= T {
			t = 1
			n = B
		} else {
			U = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
			V = U & 255
			if 0 <= U {
				t = 2
				n = B<<7&16256 | V
			} else {
				W = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
				if 0 <= W {
					t = 3
					n = V<<7&16256 | B<<14&2080768 | W
				} else {
					e = k + 8
					C = int32(*(*int8)(unsafe.Add(a, uint32(b))))
					if 0 <= C {
						*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(C) & 255
						f = 1
					} else {
						X = 255
						Y = C & X
						Z = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
						D = Z & X
						if 0 <= Z {
							*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(Y<<7&16256 | D)
							f = 2
						} else {
							aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
							l = (aa&127 | Y<<14) & 2080895
							if 0 <= aa {
								*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(l | D<<7&16256)
								f = 3
							} else {
								ab = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
								r = (D<<14 | ab&127) & 2080895
								if 0 <= ab {
									*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(r | l<<7)
									f = 4
								} else {
									ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
									E = ac | l<<14
									ad = base.I32_extend8_s(ac)
									if 0 <= ad {
										*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(E|r<<7) | base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
										f = 5
									} else {
										ae = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
										F = ae&255 | r<<14
										s = r | l<<7
										if 0 <= ae {
											*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(F|E<<7&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
											f = 6
										} else {
											af = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
											ag = af&255 | E<<14
											if 0 <= af {
												ah = 7
												*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(ag&-266354561|F<<(uint(ah)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(s)>>11))<<32
												f = ah
											} else {
												ai = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
												aj = ai&255 | F<<14
												ak = ag & 2080895
												if 0 <= ai {
													*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(aj&-266354561|ak<<7) | base.I64_extend_i32_u(int32(uint32(s)>>4))<<32
													f = 8
												} else {
													a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
													al = 15
													*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(aj<<8&532709120|(a5|ak<<(uint(al)%32))) | base.I64_extend_i32_u(int32(uint32(ad)>>3)&al|s<<4)<<32
													f = 9
												}
											}
										}
									}
								}
							}
						}
					}
					a6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
					t = f
					n = a6 & 2147483647
				}
			}
		}
		c = t + b
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		if n != 1 {
			a7 = *(*int32)(unsafe.Add(a, uint32(l3)))
			a0 = n
			a1 = a7
		} else {
			am = int32(*(*int8)(unsafe.Add(a, uint32(c))))
			G = am & 255
			a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
			a9 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
			ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
			if 0 <= am {
				w = 1
				p = G
			} else {
				an = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
				ao = an & 255
				if 0 <= an {
					w = 2
					p = G<<7&16256 | ao
				} else {
					ap = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
					if 0 <= ap {
						w = 3
						p = ao<<7&16256 | G<<14&2080768 | ap
					} else {
						g = k + 8
						H = int32(*(*int8)(unsafe.Add(a, uint32(c))))
						if 0 <= H {
							*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(H) & 255
							h = 1
						} else {
							aq = 255
							ar = H & aq
							as = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
							I = as & aq
							if 0 <= as {
								*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(ar<<7&16256 | I)
								h = 2
							} else {
								at = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
								o = (at&127 | ar<<14) & 2080895
								if 0 <= at {
									*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(o | I<<7&16256)
									h = 3
								} else {
									au = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
									u = (I<<14 | au&127) & 2080895
									if 0 <= au {
										*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(u | o<<7)
										h = 4
									} else {
										av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
										J = av | o<<14
										aw = base.I32_extend8_s(av)
										if 0 <= aw {
											*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(J|u<<7) | base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
											h = 5
										} else {
											ax = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
											K = ax&255 | u<<14
											v = u | o<<7
											if 0 <= ax {
												*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(K|J<<7&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
												h = 6
											} else {
												ay = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
												az = ay&255 | J<<14
												if 0 <= ay {
													aA = 7
													*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(az&-266354561|K<<(uint(aA)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(v)>>11))<<32
													h = aA
												} else {
													aB = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
													aC = aB&255 | K<<14
													aD = az & 2080895
													if 0 <= aB {
														*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aC&-266354561|aD<<7) | base.I64_extend_i32_u(int32(uint32(v)>>4))<<32
														h = 8
													} else {
														bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
														aE = 15
														*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aC<<8&532709120|(bb|aD<<(uint(aE)%32))) | base.I64_extend_i32_u(int32(uint32(aw)>>3)&aE|v<<4)<<32
														h = 9
													}
												}
											}
										}
									}
								}
							}
						}
						bc = *(*int32)(unsafe.Add(a, uint32(k)+8))
						w = h
						p = bc & 2147483647
					}
				}
			}
			aF = ba - 1
			if p < aF {
				aG = p
			} else {
				aG = aF
			}
			*(*int32)(unsafe.Add(a, uint32(l2))) = aG
			d = w + c
			*(*int32)(unsafe.Add(a, uint32(l1))) = d
			L = 0
			*(*int32)(unsafe.Add(a, uint32(l3))) = L
			aH = int32(*(*int8)(unsafe.Add(a, uint32(d))))
			N = aH & 255
			if L <= aH {
				z = 1
				A = N
			} else {
				aI = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
				aJ = aI & 255
				if 0 <= aI {
					z = 2
					A = N<<7&16256 | aJ
				} else {
					aK = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
					if 0 <= aK {
						z = 3
						A = aJ<<7&16256 | N<<14&2080768 | aK
					} else {
						i = k + 8
						O = int32(*(*int8)(unsafe.Add(a, uint32(d))))
						if 0 <= O {
							*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(O) & 255
							j = 1
						} else {
							aL = 255
							aM = O & aL
							aN = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
							P = aN & aL
							if 0 <= aN {
								*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aM<<7&16256 | P)
								j = 2
							} else {
								aO = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
								q = (aO&127 | aM<<14) & 2080895
								if 0 <= aO {
									*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(q | P<<7&16256)
									j = 3
								} else {
									aP = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
									x = (P<<14 | aP&127) & 2080895
									if 0 <= aP {
										*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(x | q<<7)
										j = 4
									} else {
										aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
										Q = aQ | q<<14
										aR = base.I32_extend8_s(aQ)
										if 0 <= aR {
											*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(Q|x<<7) | base.I64_extend_i32_u(int32(uint32(q)>>18))<<32
											j = 5
										} else {
											aS = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
											R = aS&255 | x<<14
											y = x | q<<7
											if 0 <= aS {
												*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(R|Q<<7&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
												j = 6
											} else {
												aT = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
												aU = aT&255 | Q<<14
												if 0 <= aT {
													aV = 7
													*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aU&-266354561|R<<(uint(aV)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
													j = aV
												} else {
													aW = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
													aX = aW&255 | R<<14
													aY = aU & 2080895
													if 0 <= aW {
														*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX&-266354561|aY<<7) | base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
														j = 8
													} else {
														bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
														aZ = 15
														*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(aX<<8&532709120|(bd|aY<<(uint(aZ)%32))) | base.I64_extend_i32_u(int32(uint32(aR)>>3)&aZ|y<<4)<<32
														j = 9
													}
												}
											}
										}
									}
								}
							}
						}
						be = *(*int32)(unsafe.Add(a, uint32(k)+8))
						z = j
						A = be & 2147483647
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l1))) = z + d
			a0 = A
			a1 = L
		}
		a2 = a0 + a1 - 2
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = a2
	m.G0 = k + 16
	return
}
func Fn21198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, Z, s, t, e, i, aa, u, v, w, n, f, o, x, y, z int32
	var A, B, j, ab, C, D, g, E, F, p, h, ac, G, H, q, k int32
	var ad, I, J, K, L, N, d, l, O, P, Q, R, S, T, U, V int32
	var r, ae, W, X, Y, b int32
	c = 0
	if l1 <= c {
		goto i
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	s = Z - 97
	if int32(1)<<(uint(s)%32)&1065233 != 0 {
		goto j
	}
	t = 0
k:
	if t != 0 {
		n = c
		goto b
	}
	e = 1
	if l1 == e {
		f = e
		o = e
		goto d
	}
	i = e
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+i))))
	u = aa - 97
	if int32(1)<<(uint(u)%32)&17842449 != 0 {
		goto m
	}
	v = 0
n:
	if v != 0 {
		n = i
		goto b
	}
	w = i + 1
	if l1 != w {
		i = w
		goto l
	}
	f = l1
	o = e
d:
	x = f + 1
	if l1 <= x {
		b = c
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+x))))
	z = y - 97
	if int32(1)<<(uint(z)%32)&1065233 != 0 {
		goto o
	}
	A = 0
p:
	if A == 0 {
		goto q
	}
r:
	B = f + 2
	if B == l1 {
		b = c
		goto a
	}
	j = B
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j))))
	C = ab - 97
	if 20 < uint32(C) {
		goto e
	}
	if int32(1)<<(uint(C)%32)&1065233 == 0 {
		goto e
	}
	D = j + 1
	if l1 != D {
		j = D
		goto s
	}
	b = c
a:
	return b
b:
	f = n
	o = 0
	goto d
i:
	n = c
	goto b
j:
	t = base.B2i32(uint32(s) <= 20)
	goto k
m:
	v = base.B2i32(uint32(u) <= 24)
	goto n
f:
	E = g + 2
	F = l0 + E
	p = 0
	h = l1 - E
	if h <= p {
		d = p
		l = 1
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	G = ac - 97
	if int32(1)<<(uint(G)%32)&17842449 != 0 {
		goto t
	}
	H = 0
u:
	if H == 0 {
		goto v
	}
	N = p
w:
	d = N
	l = 0
c:
	O = d + 1
	if h <= O {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(F+O))))
	Q = P - 97
	if int32(1)<<(uint(Q)%32)&1065233 != 0 {
		goto x
	}
	R = 0
y:
	if R == 0 {
		goto z
	}
h:
	if d+2 == h {
		goto g
	}
	T = d + g + 4
	U = 1
	V = T - l1
	r = l0 + T
A:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	W = ae - 97
	if 20 < uint32(W) {
		b = U
		goto a
	}
	if int32(1)<<(uint(W)%32)&1065233 == 0 {
		b = U
		goto a
	}
	X = 1
	Y = V + X
	if Y != 0 {
		V = Y
		r = r + X
		goto A
	}
g:
	b = 0
	goto a
o:
	A = base.B2i32(uint32(z) <= 20)
	goto p
q:
	if o^1|base.B2i32(y != 121) != 0 {
		g = f
		goto f
	}
	goto r
B:
	g = j - 1
	goto f
e:
	goto B
t:
	H = base.B2i32(uint32(G) <= 24)
	goto u
v:
	q = 1
	if h == q {
		d = q
		l = q
		goto c
	}
	k = 3
C:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k+(l0+g)))))
	I = ad - 97
	if int32(1)<<(uint(I)%32)&17842449 != 0 {
		goto D
	}
	J = 0
E:
	if J != 0 {
		goto F
	}
	K = 1
	L = k + K
	if l1-g != L {
		k = L
		goto C
	}
	d = h
	l = K
	goto c
F:
	N = k - 2
	goto w
D:
	J = base.B2i32(uint32(I) <= 24)
	goto E
x:
	R = base.B2i32(uint32(Q) <= 20)
	goto y
z:
	S = 1
	if l^S|base.B2i32(P != 121) != 0 {
		b = S
		goto a
	}
	goto h
	goto h
}
func Fn21664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, ap, aq, ar, as, q, at, g, au, av, aw, ax, ay, O, P, Q int32
	var az, aA, aB, R, S, T, aC, aD, U, aE, V, W, X, aF, aG, Y int32
	var aH, x, y, Z, aI, z, A, aa, B, c, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, r, ab, ac, ad, ae, af, aY int32
	var ag, ah, h, aZ, i, a0, C, d, D, j, a1, a2, s, a3, k, a4 int32
	var a5, t, a6, b, a7, a8, a9, ba, E, F, bb, G, H, bc, bd, p int32
	var e, I, J, l, be, bf, u, bg, n, bh, bi, v, bj, o, bk, bl int32
	var bm, bn, K, bo, w, bp, bq, br, bs, bt, bu, ai, bv, bw, bx, by int32
	var bz int32
	var bA, bB, aj, bC, bD, L, bE, bF, N, bG, bH, ak, al, f, am, bI int64
	var bJ, bK, bL, an, bM, bN, bO int64
	_ = ax
	ao = m.G0
	m.G0 = ao - 32
	ap = m.G0
	if ap < 0 {
		goto o
	}
	if uint32(l1) <= 9 {
		goto p
	}
q:
	q = l0 + 1056
	at = m.G0
	g = at - 32
	m.G0 = g
	au = Fn27705(m, 24457104, g+16)
	a = m.M
	if au == 0 {
		goto r
	}
	ax = Fn27704(m, g)
	a = m.M
	bB = *(*int64)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = bB
	O = ay
s:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(q))) = aj
	m.G0 = g + 32
	P = l0 + 1072
	bC = *(*int64)(unsafe.Add(a, uint32(q)))
	bD = *(*int64)(unsafe.Add(a, uint32(P)))
	L = bC - bD
	if 9223372036853 < L {
		goto t
	}
	if L < -9223372036853 {
		goto u
	}
	bE = int64(*(*int32)(unsafe.Add(a, uint32(q)+8)))
	bF = int64(*(*int32)(unsafe.Add(a, uint32(P)+8)))
	N = bE + L*1000000 - bF
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+1360)) = N
	if l0 == 0 {
		goto d
	}
	if 12 < uint32(l1) {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Q == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(Q)+280))
	if az == 0 {
		goto d
	}
	Fn21676(m, l0, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
d:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = aB + 36
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = int32(uint32(S) >> 6)
	aC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(T) < uint32(aC) {
		goto v
	}
w:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = aE + 60
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = int32(uint32(W) >> 6)
	aF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if uint32(X) < uint32(aF) {
		goto x
	}
y:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = aH + 36
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(Z) <= uint32(y) {
		B = 1
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	z = aI + y<<3
	A = y ^ -1 + Z
z:
	ak = *(*int64)(unsafe.Add(a, uint32(z)))
	al = 0
	aa = base.B2i32(ak == al)
	if ak != al {
		B = aa
		goto l
	}
	if A != 0 {
		z = z + 8
		A = A - 1
		goto z
	}
	B = aa
l:
	if B != 0 {
		goto A
	}
B:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)+444))
	if ab == 0 {
		goto e
	}
	ac = ab - 1
	*(*int32)(unsafe.Add(a, uint32(r)+444)) = ac
	if ac != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
e:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ae == ad {
		goto a
	}
	af = ae + 208
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1756)))
	ag = aY & 1
	if ag != 0 {
		goto C
	}
D:
	if ag == 0 {
		goto a
	}
	br = 12
	*(*uint8)(unsafe.Add(a, uint32(l0)+1868)) = uint8(br)
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1756)))
	bt = bs & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+1756)) = uint8(bt)
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if bO < 0 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bu&8 == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ai != 0 {
		goto E
	}
	bx = *(*int32)(unsafe.Add(a, _consts[119]))
	if bx <= 0 {
		goto a
	}
F:
	Fn21455(m, l0, 8918721, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
a:
	bz = m.G0
	m.G0 = bz + 32
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn21702(m, l0, 7)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	Fn21702(m, l0, 9)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	Fn21702(m, l0, 8)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto q
	}
b:
	return
r:
	bA = *(*int64)(unsafe.Add(a, uint32(g)+16))
	av = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aw = base.I32_div_s(av, int32(1000))
	aj = bA
	O = aw
	goto s
t:
	N = 9223372036854775807
	goto k
u:
	N = int64(-9223372036854775807 - 1)
	goto k
v:
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	U = aD + T<<3
	bG = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(U))) = bG & base.I64_rotl(int64(-2), base.I64_extend_i32_u(S))
	goto w
x:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	Y = aG + X<<3
	bH = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = bH & base.I64_rotl(int64(-2), base.I64_extend_i32_u(W))
	goto y
A:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+232))
	aK = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[aK].(func(*base.Module, int32))(m, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = 0
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+488)))
	aN = aM & 65503
	*(*uint16)(unsafe.Add(a, uint32(c)+488)) = uint16(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(c)+240))
	aP = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[aP].(func(*base.Module, int32))(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 0
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+488)))
	aS = aR & 65471
	*(*uint16)(unsafe.Add(a, uint32(c)+488)) = uint16(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(c)+248))
	aU = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[aU].(func(*base.Module, int32))(m, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = 0
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+488)))
	aX = aW & 65407
	*(*uint16)(unsafe.Add(a, uint32(c)+488)) = uint16(aX)
	goto B
C:
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	h = l0 + 1728
	aZ = m.G0
	i = aZ - 32
	m.G0 = i
	if ah == 0 {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	if a0&1 == 0 {
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	C = i
	d = ah
	D = i
m:
	am = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if f < am {
		goto G
	}
	if f <= am {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		goto f
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	if f <= bJ {
		goto H
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a5 == 0 {
		b = k
		goto g
	}
	t = k
I:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = t
	a6 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	C = t
	d = a6
	goto m
c:
	m.G0 = i + 32
	goto D
g:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	bK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bK != f {
		goto c
	}
	if b != h {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != 0 {
		goto K
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto L
	}
	if H != 0 {
		goto M
	}
	K = 0
N:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bo
	w = K
h:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+28)))
	bq = bp & 254
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(af))) = w
	goto c
O:
	b = d
	goto g
f:
	goto O
G:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto f
	}
	bI = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if bI <= f {
		goto P
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 == 0 {
		b = j
		goto g
	}
	s = j
Q:
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	d = a3
	D = s
	goto m
P:
	s = d
	goto Q
H:
	t = d
	goto I
J:
	E = b
R:
	F = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if F == 0 {
		goto c
	}
	if F != h {
		E = F
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	w = b
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	bL = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(G))) = bL
	w = G
	goto h
L:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = bc
	goto h
M:
	bd = m.G0
	p = bd - 32
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	e = H
	I = p
	J = p
n:
	an = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if f < an {
		goto S
	}
	if f <= an {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n == 0 {
		goto i
	}
	bN = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if f <= bN {
		goto T
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bi == 0 {
		o = n
		goto j
	}
	v = n
U:
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = v
	bj = *(*int32)(unsafe.Add(a, uint32(v+4)))
	e = bj
	I = v
	goto n
j:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bn
	K = o
	goto N
V:
	o = e
	goto j
i:
	goto V
S:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == 0 {
		goto i
	}
	bM = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if bM <= f {
		goto W
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if bf == 0 {
		o = l
		goto j
	}
	u = l
X:
	*(*int32)(unsafe.Add(a, uint32(J))) = u
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	e = bg
	J = u
	goto n
W:
	u = e
	goto X
T:
	v = e
	goto U
E:
	bv = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if bv <= 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, _consts[119]))
	if 0 < bw {
		goto F
	}
	goto a
	goto a
}
func Fn21957(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, c, v, d, w, x, y, e, f, z, g, h, A, i, B int32
	var j, C, D, E, k, l, F, n, o, G, H, p, I, J, K, q int32
	var r, L, s, t, N int32
	var O, P int64
	u = m.G0
	b = u - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	switch c {
	case 0:
		goto a
	case 1:
		goto c
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c < i {
		goto d
	}
	if l1 == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if H&8 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if p != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[121]))
	if K <= 0 {
		goto a
	}
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	r = q & 15
	if uint32(r) <= 10 {
		goto g
	}
	s = 9137611
h:
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b+56))) = P
	*(*int64)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	if 0 <= base.I32_extend8_s(q) {
		goto i
	}
	t = 9355702
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	Fn21461(m, l1, 9005777, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	m.G0 = b + 80
	return
c:
	if l1 == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if v&8 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if d != 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, _consts[121]))
	if y <= 0 {
		goto a
	}
l:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	f = e & 15
	if uint32(f) <= 10 {
		goto m
	}
	g = 9137611
n:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	if 0 <= base.I32_extend8_s(e) {
		goto o
	}
	h = 9355702
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	Fn21461(m, l1, 9005141, b - -64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w <= 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[121]))
	if 0 < x {
		goto l
	}
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[122])))
	g = z
	goto n
o:
	h = 9083803
	goto p
b:
	return
d:
	if l1 == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if B&8 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if j != 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, _consts[121]))
	if E <= 0 {
		goto a
	}
r:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = k & 15
	if uint32(l) <= 10 {
		goto s
	}
	n = 9137611
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	if 0 <= base.I32_extend8_s(k) {
		goto u
	}
	o = 9355702
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	Fn21461(m, l1, 9240555, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
q:
	C = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if C <= 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[121]))
	if 0 < D {
		goto r
	}
	goto a
s:
	F = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[122])))
	n = F
	goto t
u:
	o = 9083803
	goto v
e:
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if I <= 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[121]))
	if 0 < J {
		goto f
	}
	goto a
g:
	L = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[122])))
	s = L
	goto h
i:
	t = 9083803
	goto j
}
func Fn21990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, d, D, p, f, E, q, r, F, G, H, I, J, c, K int32
	var g, L, N, k, s, h, O, P, t, Q, u, v, e, l, i, n int32
	var R, S, T, o, U, V, W, w, j, X, Y, Z, aa, ab, ac, x int32
	var y, ad, z, ae, af, ag, ah, ai, aj, A, ak, B, al int32
	var am, an int64
	C = m.G0
	b = C - 304
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d == 0 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if D&8 == 0 {
		goto d
	}
	f = d + 128
h:
	if d == 0 {
		goto e
	}
	if f != d+128 {
		goto e
	}
	Fn21431(m, l0, 3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	if l1&3 == 0 {
		goto b
	}
	q = b + 24
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = Fn27955(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	G = 65
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = *(*int32)(unsafe.Add(a, _consts[123]))
	c = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 1, I+40)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
j:
	s = 0
	h = Fn21988(m, l0, c, l1, s, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if h != 0 {
		goto k
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B == 0 {
		goto c
	}
	if f != B+128 {
		goto c
	}
	Fn21433(m, l0, 3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
c:
	m.G0 = b + 304
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto c
	}
	f = p + 164
	goto h
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(L)
	if g == 0 {
		goto f
	}
	if g == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, c+37, N, g)
f:
	k = l0 + 1056
	Fn22133(m, k)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	goto j
l:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+28))
	x = 1
	y = ac + x
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = y - x
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ad&8 == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if z != 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, _consts[124]))
	if ag <= 0 {
		goto b
	}
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	if uint32(l1) <= 7 {
		goto o
	}
	A = 9137611
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	Fn21458(m, l0, 8560266, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(P)
	t = b + 36 | 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = 254
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(u) <= uint32(v) {
		goto q
	}
	e = v
r:
	if e == 0 {
		goto g
	}
	l = t
	i = Q
	n = e - 1
s:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if T == 0 {
		goto g
	}
	o = 1
	if n != 0 {
		l = l + o
		i = i + o
		n = n - o
		goto s
	}
g:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	V = Fn21616(m, e+t, 7, 8431160, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = V + e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = w
	j = Fn21482(m, f, b+36, w, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn21359(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[120]))
	m.T0[aa].(func(*base.Module, int32))(m, h)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
q:
	e = u
	goto r
m:
	ae = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ae <= 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[124]))
	if 0 < af {
		goto n
	}
	goto b
o:
	aj = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[126])))
	A = aj
	goto p
}
func Fn22367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, P, f, l, Q, R, b, e, n, o, p, q, r, s, g, h int32
	var i, t, u, v, w, x, y, z, d, A, c, B, C, D, j, E int32
	var F, G, H, I, S, J, k, T, K, U, V, W, L, N, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < 0 {
		goto d
	}
	f = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	l = -1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l4))) = int32(int64(f) + int64(l<<(uint(Q+(R^l))%32)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	e = l5 - 1
	if e == 0 {
		goto b
	}
	n = e & 3
	if n != 0 {
		goto e
	}
	w = l2
	x = f
	y = l4
	z = e
f:
	if uint32(l5-2) < 3 {
		goto b
	}
	d = w
	A = x
	c = y + 16
	B = z
g:
	C = int32(*(*int16)(unsafe.Add(a, uint32(d+2))))
	*(*int32)(unsafe.Add(a, uint32(c-12))) = C - A
	D = 8
	j = 4
	E = int32(*(*int16)(unsafe.Add(a, uint32(d+j))))
	*(*int32)(unsafe.Add(a, uint32(c-D))) = E - C
	F = int32(*(*int16)(unsafe.Add(a, uint32(d+6))))
	*(*int32)(unsafe.Add(a, uint32(c-j))) = F - E
	G = d + D
	H = int32(*(*int16)(unsafe.Add(a, uint32(G))))
	*(*int32)(unsafe.Add(a, uint32(c))) = H - F
	I = B - j
	if I != 0 {
		d = G
		A = H
		c = c + 16
		B = I
		goto g
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if S == 0 {
		goto c
	}
	J = b + l1<<2
	k = J + 52
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	K = T - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	W = base.I32_div_u_s(U, V)
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	*(*int32)(unsafe.Add(a, uint32(J+12))) = 15021
a:
	ag = m.G0
	m.G0 = ag + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = l2
	p = f
	q = l4
	r = n
	s = e
h:
	g = q + 4
	h = o + 2
	i = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - p
	t = 1
	u = s - t
	v = r - t
	if v != 0 {
		o = h
		p = i
		q = g
		r = v
		s = u
		goto h
	}
	w = h
	x = i
	y = g
	z = u
	goto f
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	switch L - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 16
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.T0[ae].(func(*base.Module, int32))(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto p
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15028
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15027
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15026
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15025
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15024
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15023
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15022
	goto a
p:
	return
}
func Fn22377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, P, f, l, Q, R, b, e, n, o, p, q, r, s, g, h int32
	var i, t, u, v, w, x, y, z, d, A, c, B, C, D, j, E int32
	var F, G, H, I, S, J, k, T, K, U, V, W, L, N, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag int32
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < 0 {
		goto d
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	l = -1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l4))) = int32(int64(f) + int64(l<<(uint(Q+(R^l))%32)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	e = l5 - 1
	if e == 0 {
		goto b
	}
	n = e & 3
	if n != 0 {
		goto e
	}
	w = l2
	x = f
	y = l4
	z = e
f:
	if uint32(l5-2) < 3 {
		goto b
	}
	d = w
	A = x
	c = y + 16
	B = z
g:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	*(*int32)(unsafe.Add(a, uint32(c-12))) = C - A
	D = 8
	j = 4
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+j))))
	*(*int32)(unsafe.Add(a, uint32(c-D))) = E - C
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	*(*int32)(unsafe.Add(a, uint32(c-j))) = F - E
	G = d + D
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	*(*int32)(unsafe.Add(a, uint32(c))) = H - F
	I = B - j
	if I != 0 {
		d = G
		A = H
		c = c + 16
		B = I
		goto g
	}
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if S == 0 {
		goto c
	}
	J = b + l1<<2
	k = J + 52
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	K = T - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	if K != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	W = base.I32_div_u_s(U, V)
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	*(*int32)(unsafe.Add(a, uint32(J+12))) = 15032
a:
	ag = m.G0
	m.G0 = ag + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = l2
	p = f
	q = l4
	r = n
	s = e
h:
	g = q + 4
	h = o + 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - p
	t = 1
	u = s - t
	v = r - t
	if v != 0 {
		o = h
		p = i
		q = g
		r = v
		s = u
		goto h
	}
	w = h
	x = i
	y = g
	z = u
	goto f
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	switch L - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	case 5:
		goto n
	case 6:
		goto o
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 16
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(ab)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.T0[ae].(func(*base.Module, int32))(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto p
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15039
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15038
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15037
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15036
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15035
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15034
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b+l1<<2+12))) = 15033
	goto a
p:
	return
}
func Fn23057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, k, h, y, s, z, c, A, t, B, C, D, p, l, E, n int32
	var F, u, i, G, H, I, J, f, d, e, g, b, K, v, o, L int32
	var N, O, P, Q, R, S, q, T, U, V, w, W, X, Y, Z int32
	var j, r int64
	_, _, _ = C, I, R
	x = m.G0
	k = x - 16
	m.G0 = k
	h = Fn23896(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = 23892036
	z = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if z == s {
		goto b
	}
	c = Fn25405(m, 4144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	t = 8
	B = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	C = Fn23058(m, c+t, B+t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+760)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+756)) = 2
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = p
	l = c + 768
	E = 17
	*(*uint8)(unsafe.Add(a, uint32(l)+10)) = uint8(E)
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l))) = 23903124
	n = c + 780
	F = 17
	*(*uint8)(unsafe.Add(a, uint32(n)+10)) = uint8(F)
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n))) = 23903124
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+860)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+840)) = -2
	G = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+828)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(c)+824)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+816)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+792)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+920)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+916)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(c)+908)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+884)) = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+880)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+872)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(c)+864)) = j
	H = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+852)) = uint16(H)
	*(*int64)(unsafe.Add(a, uint32(c)+888)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+896)) = j
	*(*uint16)(unsafe.Add(a, uint32(c)+904)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(c)+928)) = 12884901888
	I = Fn25525(m, c+936)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+992)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+984)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+976)) = r
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1266)) = uint8(f)
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+1204)) = uint16(d)
	e = 24307284
	*(*int32)(unsafe.Add(a, uint32(c)+1200)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+1140)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+1136)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+1076)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+1072)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+1012)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+1008)) = e
	g = 23910368
	*(*int32)(unsafe.Add(a, uint32(c)+1004)) = g
	b = c + 1268
	*(*uint8)(unsafe.Add(a, uint32(b)+2116)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+2114)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+2052)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1988)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1924)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1860)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+1850)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+1788)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1724)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1660)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1596)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+1586)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+1524)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1460)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1396)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1332)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+1322)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+1260)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1196)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1132)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+1068)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+1058)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+996)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+932)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+868)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+804)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+794)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+732)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+668)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+604)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+540)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+530)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+468)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+404)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+340)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+276)) = uint16(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+266)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+204)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+140)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+2048)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1984)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1920)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1856)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1852)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1784)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1720)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1656)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1592)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1588)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1392)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1324)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1256)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1192)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1128)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+992)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 23910512
	*(*int32)(unsafe.Add(a, uint32(c)+3388)) = 0
	Fn23575(m, c+3392)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	o = Fn25405(m, 2436)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)+744))
	if q != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = o
	if o == 0 {
		goto i
	}
	Fn23046(m, h, k+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = k + 16
	return h
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = 0
	goto b
e:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+156))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn23030(m, o, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
g:
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.T0[U].(func(*base.Module, int32))(m, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto h
i:
	w = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if w != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = 0
	goto b
j:
	W = Fn23047(m, w)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn24872(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var X, b, Y, o, Z, c, aa, x, y, z, A, ab, j, k, B, C int32
	var ac, l, n, d, ad, ae, af, ag, ah, ai, aj int32
	var D, p, f, E, F, G, H, g, q, r, I, J, K, L, s, t int64
	var N, O, h, P, Q, R, S, i, u, v, T, U, V, W, w, e int64
	X = m.G0
	b = X - 16
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < Y {
		goto c
	}
	if base.B2i32(l1 != 23)&base.B2i32(l1 != 2) == 0 {
		goto f
	}
	Fn22840(m, l0, l1, l2, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
f:
	o = Fn22823(m, l0, 2, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Fn22823(m, l0, 1, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	D = base.I64_extend_i32_s(o)
	if 0 < l2 {
		goto g
	}
	t = D + base.I64_extend_i32_s(l2)
	if t <= -235 {
		goto h
	}
	l = c
	h = t
i:
	P = base.I64_extend_i32_s(l)
	if o < 6 {
		i = h
		goto d
	}
	if 5 < h {
		i = h
		goto d
	}
	Q = 12
	R = base.I64_rem_s(P*Q+17, int64(19))
	if R < 0 {
		goto j
	}
	S = Q
k:
	i = h - base.I64_extend_i32_u(base.B2i32(R < S))
d:
	if 0 <= i {
		d = l
		e = i
		goto b
	}
	n = l - 1
	u = i
	v = P*12 + 5
l:
	T = u + 13
	if 18446744073709551608 < uint64(u) {
		goto m
	}
	U = base.I64_rem_s(v, int64(19))
	V = 12
	if U < 0 {
		goto n
	}
	W = V
o:
	w = T - base.I64_extend_i32_u(base.B2i32(U < W))
	if w < 0 {
		n = n - 1
		u = w
		v = v - V
		goto l
	}
	d = n
	e = w
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn22825(m, l0, 2, base.I32_wrap_i64(e))
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn22825(m, l0, 1, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+204))
	m.T0[ah].(func(*base.Module, int32, int32, int32))(m, l0, 5, l3)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		goto c
	}
a:
	return
g:
	p = D + base.I64_extend_i32_u(l2)
	if 235 <= p {
		goto p
	}
	j = c
	f = p
q:
	E = base.I64_extend_i32_s(j)
	if 4 < o {
		g = f
		goto e
	}
	if f < 5 {
		g = f
		goto e
	}
	F = 12
	G = base.I64_rem_s(E*F+17, int64(19))
	if G < 0 {
		goto r
	}
	H = F
s:
	g = f + base.I64_extend_i32_u(base.B2i32(G < H))
e:
	if g < 13 {
		d = j
		e = g
		goto b
	}
	k = j + 1
	q = g
	r = E*12 + 29
t:
	I = q - 13
	if q < 18 {
		goto u
	}
	J = base.I64_rem_s(r, int64(19))
	K = 12
	if J < 0 {
		goto v
	}
	L = K
w:
	s = I + base.I64_extend_i32_u(base.B2i32(J < L))
	if 13 <= uint64(s) {
		k = k + 1
		q = s
		r = r + K
		goto t
	}
	d = k
	e = s
	goto b
p:
	x = base.I32_wrap_i64(p)
	y = base.I32_div_u_s(x, int32(235))
	z = y * 19
	A = c + z
	*(*int32)(unsafe.Add(a, uint32(b+12))) = A
	if base.B2i32(z < 0)^base.B2i32(A < c) == 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
		j = ab
		f = base.I64_extend_i32_u(x - y*235)
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
r:
	H = -7
	goto s
u:
	d = k
	e = I
	goto b
v:
	L = -7
	goto w
h:
	N = 0 - t
	O = base.I64_div_u_s(N, int64(235))
	B = base.I32_wrap_i64(O) * -19
	C = c + B
	*(*int32)(unsafe.Add(a, uint32(b+12))) = C
	if base.B2i32(B < 0)^base.B2i32(C < c) == 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
		l = ac
		h = O*235 - N
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
j:
	S = -7
	goto k
m:
	d = n
	e = T
	goto b
n:
	W = -7
	goto o
}
func Fn23620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aI, b, aJ, aK, aL, aM, aN, aO, aP, w, W, g, aQ, X, h, Y int32
	var x, aR, aS, p, aT, Z, y, aU, aV, i, q, aa, z, ab, aW, ac int32
	var aX, aY, ad, ae, c, af, aZ, a0, a1, a2, r, A, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, f, ag, ah, ai, aj, s, ak, B, C, al, D, bb int32
	var bc, am, E, an, F, G, ao, bd, H, I, J, t, K, be, bf, ap int32
	var aq, L, N, O, P, ar, Q, as, bg, at, bh, bi, au, j, bj, bk int32
	var bl, bm, av, bn, bo, bp, bq, br, bs, aw, ax, ay, d, bt, e, bu int32
	var bv, bw, az, aA, aB, bx, k, by, bz, bA, bB, bC, bD, l, R, bE int32
	var aC, n, aD, S, bF, bG, u, bH, T, bI, bJ, o, v, aE, U, aF int32
	var bK, aG, bL, bM, aH, V, bN, bO, bP, bQ, bR int32
	var bS int64
	_ = bQ
	aI = m.G0
	b = aI - 144
	m.G0 = b
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	m.T0[aK].(func(*base.Module, int32, int32, int32))(m, b+120, l2, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aM {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aN < aO+aP {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -1
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	g = b + 120
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aQ <= w {
		ae = w
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X != 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = 0
	y = *(*int32)(unsafe.Add(a, uint32(aT+Z)))
	if Z <= y {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = p
	q = aV + y&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = q
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aa != 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+0)))
	ad = aY
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ad
	ae = 1
k:
	if ae == 0 {
		goto b
	}
	c = 1
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aZ = Fn27948(m, af, 8699448)
	a = m.M
	if aZ != 0 {
		goto q
	}
r:
	l = b + 120
	R = 0
	if c < R {
		V = R
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bE <= c {
		V = R
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if aC != 0 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bH+c<<2)))
	if 0 <= T {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	o = u
	v = bJ + T&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b+100))) = v
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aE != 0 {
		goto u
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+c<<2)))
	aH = bM
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aH
	V = 1
h:
	if V != 0 {
		c = c + 1
		goto p
	}
b:
	bQ = Fn23371(m, b+104)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
g:
	m.G0 = b + 144
	return
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
	goto g
l:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(X+0))))
	if !(x < Y) {
		aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
		i = h
		q = aS + x - Y
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = h
	q = aR + x
	goto e
m:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = p
	q = aU + y
	goto e
n:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(aa+0))))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if ab <= z {
		goto w
	}
	ac = z
x:
	ad = ac | 1610612736
	goto o
w:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ac = aW + (z - ab)
	goto x
y:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bN == 0 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto b
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(a0+a1<<2))) = af
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = b + 92
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	if A == 0 {
		goto z
	}
	a3 = Fn27955(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = a3
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bS = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bS
	Fn25364(m, a2, b, a4+a5, l4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+44))
	m.T0[a8].(func(*base.Module, int32, int32, int32))(m, b+68, l2, l4)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ba {
		goto b
	}
	f = b + 68
	ag = 8485566
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai != 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ao <= 0 {
		goto C
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = ao
	J = ah
D:
	t = int32(uint32(I+J) >> 1)
	K = *(*int32)(unsafe.Add(a, uint32(bd+t<<2)))
	if 0 <= K {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ap = bf + K&2147483647
F:
	aq = Fn27948(m, ag, ap)
	a = m.M
	if aq < 0 {
		goto G
	}
	if aq == 0 {
		O = t
		P = H
		goto i
	}
	L = I
	N = t + 1
H:
	if N < L {
		I = L
		J = N
		goto D
	}
	j = 0
c:
	if j == 0 {
		goto I
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	bl = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, l2, b - -64, l4)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 17
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(av)
	bn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn25404(m, b+8, bl, bn, l4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bp {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = -1
	bq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = Fn25360(m, b+104, br, bs)
	a = m.M
	if aw <= 1 {
		goto J
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ay = 1
	d = ax + ay
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	e = int32(uint32(bt) >> (uint(ay) % 32))
	if e <= 80 {
		goto K
	}
	if uint32(e) <= 107 {
		goto L
	}
	if uint32(e) <= 125 {
		goto M
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e == 126 {
		goto N
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	k = bx | (aA<<16 | aB<<24 | az<<8)
d:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(by+bz<<2))) = k
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bA + 1
O:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bB != 0 {
		goto P
	}
Q:
	if aw < 2 {
		goto b
	}
	goto r
z:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	goto A
i:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ar != 0 {
		goto R
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+O<<2)))
	au = bi
S:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = au
	j = 1
	goto c
B:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aj <= 0 {
		goto T
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+20))
	B = aj
	C = ah
U:
	al = B + C
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ai+al&-2))))
	if D < ak {
		goto V
	}
	bc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	am = bc + D + (0 - ak)
W:
	E = int32(uint32(al) >> 1)
	an = Fn27948(m, ag, am)
	a = m.M
	if an < 0 {
		goto X
	}
	if an == 0 {
		O = E
		P = s
		goto i
	}
	F = B
	G = E + 1
Y:
	if G < F {
		B = F
		C = G
		goto U
	}
	j = 0
	goto c
T:
	j = 0
	goto c
V:
	bb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	am = bb + D
	goto W
X:
	F = E
	G = C
	goto Y
C:
	j = 0
	goto c
E:
	be = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ap = be + K
	goto F
G:
	L = t
	N = J
	goto H
R:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(ar+O<<1))))
	as = *(*int32)(unsafe.Add(a, uint32(P)+32))
	if as <= Q {
		goto Z
	}
	at = Q
aa:
	au = at | 1610612736
	goto S
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(P)+28))
	at = bg + (Q - as)
	goto aa
I:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto O
K:
	k = e - 16
	goto d
L:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = bu | e<<8 - 20736
	goto d
M:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = bv | (e<<16 | bw<<8) - 7077888
	goto d
N:
	k = aA<<8 | aB<<16 | az
	goto d
P:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto Q
s:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+20))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(aC+c<<1))))
	if !(S < aD) {
		bG = *(*int32)(unsafe.Add(a, uint32(n)+12))
		o = n
		v = bG + S - aD
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	v = bF + S
	goto f
t:
	bI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	o = u
	v = bI + T
	goto f
u:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(aE+c<<1))))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aF <= U {
		goto ab
	}
	aG = U
ac:
	aH = aG | 1610612736
	goto v
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(o)+28))
	aG = bK + (U - aF)
	goto ac
}
func Fn23820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var r, Q, b, R, S, T, U, d, V, W, X, Y, Z, aa, ab, ac int32
	var s, t, g, h, u, v, i, ad, ae, af, ag, w, x, ah, j, k int32
	var y, z, A, c, ai, aj, B, ak, l, C, al, D, am, an, ao, e int32
	var E, n, F, ap, aq, G, o, H, ar, as, I, at, p, J, au, K int32
	var av, aw, ax, f, L, q, N, ay, az, O, P int32
	_, _, _, _ = am, ap, av, ay
	r = 0
	Q = m.G0
	b = Q - 16
	m.G0 = b
	if l2 == 1 {
		goto g
	}
	d = r
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		g = r
		h = l1
		goto b
	}
	if l2 == 2 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = ab & (l3 | d)
	if s != 0 {
		goto j
	}
	t = 0
k:
	g = t
	h = l1 & (s ^ 1)
b:
	if l1 != 0 {
		goto l
	}
	u = g
m:
	if l4 != 8 {
		goto n
	}
	v = 0
o:
	i = u | v
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l7)+4)))
	if w&1 != 0 {
		goto p
	}
	x = w & 30
q:
	*(*uint16)(unsafe.Add(a, uint32(l7)+4)) = uint16(x)
	ah = base.B2i32(l2 == 2)
	j = (ah | (l3 | d)) & h
	k = af + j
	if k <= 0 {
		goto c
	}
	if l2 == 2 {
		goto r
	}
	y = 23912284
s:
	if d != 0 {
		goto t
	}
	z = y
u:
	if d != 0 {
		goto v
	}
	A = 23912244
w:
	if l3 != 0 {
		goto x
	}
	c = A
y:
	if j == 0 {
		goto z
	}
A:
	l = 0
B:
	C = l + 2
	al = int32(*(*uint16)(unsafe.Add(a, uint32(c+l))))
	if al != 0 {
		l = C
		goto B
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if (C-2)>>1 == 1 {
		e = D
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(D)
	am = Fn26628(m, l7, b+12, 0, 1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	e = ao
d:
	if e&65535 == 37 {
		goto C
	}
	E = e
D:
	if l5 != 0 {
		goto E
	}
	n = e
F:
	if n&65535 == 164 {
		goto G
	}
	F = 0
H:
	if F == 0 {
		goto I
	}
J:
	if k == 1 {
		goto c
	}
	G = 1
	o = j ^ G
	H = k - G
K:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	I = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if I != 45 {
		f = I
		goto e
	}
	p = 0
L:
	J = p + 2
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c+p))))
	if au != 0 {
		p = J
		goto L
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if (J-2)>>1 == 1 {
		f = K
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(K)
	av = Fn26628(m, l7, b+12, 0, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	f = ax
e:
	if f&65535 == 37 {
		goto M
	}
	L = f
N:
	if l5 != 0 {
		goto O
	}
	q = f
P:
	if q&65535 == 164 {
		goto Q
	}
	N = 0
R:
	if N == 0 {
		goto S
	}
f:
	O = 1
	P = H - O
	if P != 0 {
		o = o + O
		H = P
		goto K
	}
c:
	m.G0 = b + 16
	return
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		d = T ^ 1
		goto h
	}
a:
	return
i:
	g = 512
	h = 0
	goto b
j:
	t = 512
	goto k
l:
	u = g | 256
	goto m
n:
	v = l4
	goto o
p:
	x = 2
	goto q
r:
	y = 23912278
	goto s
t:
	z = 23912272
	goto u
v:
	A = 23912248
	goto w
x:
	c = z
	goto y
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	B = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if B != 45 {
		e = B
		goto d
	}
	goto A
C:
	E = 8240
	goto D
E:
	n = E
	goto F
G:
	F = l6
	goto H
I:
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(n)
	ap = Fn26628(m, l7, b+14, 0, 1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto J
M:
	L = 8240
	goto N
O:
	q = L
	goto P
Q:
	N = l6
	goto R
S:
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(q)
	ay = Fn26628(m, l7, b+14, 0, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn24508(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, q, l, n, g, J, ak, K, r, L, N, d, O, e, al, P int32
	var am, an, ao, s, t, Q, u, v, R, w, S, ap, T, U, V, h int32
	var aq, ar, i, as, at, b, W, au, av, aw, X, ax, ay, Y, az, aA int32
	var aB, Z, o, aC, aa, aD, ab, x, aE, aF, aG, aH, y, z, aI, aJ int32
	var aK, aL, A, ac, B, c, aM, f, aN, aO, aP, aQ, ad, aR, aS, aT int32
	var ae, aU, aV, j, aW, af, p, aX, ag, aY, ah, C, aZ, a0, a1, a2 int32
	var D, E, a3, a4, a5, a6, F, ai, G, a7, a8, H, a9, ba, bb, I int32
	var aj int64
	_ = a7
	k = 0
	q = m.G0
	l = q + -64
	m.G0 = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(n)+44))
	J = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if J&12 != 0 {
		goto i
	}
	K = k
j:
	r = g ^ (J<<8 ^ K)
	if g <= 0 {
		h = r
		goto c
	}
	L = g & 3
	N = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if 4 <= uint32(g) {
		goto k
	}
	Q = r
	u = k
l:
	v = N + u<<2
	R = Q
	w = u
	S = L
m:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	T = int32(int64(ap<<(uint(w)%32)) ^ int64(R))
	U = 1
	V = S - U
	if V != 0 {
		v = v + 4
		R = T
		w = w + U
		S = V
		goto m
	}
	h = T
c:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if ar == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = 0
	i = Fn24507(m, l0, q+-4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if at <= 0 {
		goto o
	}
	H = k
p:
	if i == 0 {
		I = H
		goto d
	}
	a9 = Fn26540(m, i)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn24872(m, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	I = H
d:
	m.G0 = l - -64
	return I
i:
	K = ak
	goto j
k:
	d = N
	O = r
	e = k
q:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	P = 4
	am = *(*int32)(unsafe.Add(a, uint32(d+P)))
	an = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+12)))
	s = int32(int64(int32(int64(int32(int64(int32(int64(al<<(uint(e)%32))^int64(O)))^int64(am<<(uint(e+1)%32))))^int64(an<<(uint(e+2)%32)))) ^ int64(ao<<(uint(e+3)%32)))
	t = e + P
	if t != g&2147483644 {
		d = d + 16
		O = s
		e = t
		goto q
	}
	if L == 0 {
		h = s
		goto c
	}
	Q = s
	u = t
	goto l
n:
	I = h
	goto d
a:
	return 0
o:
	b = q + -52
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = 24326648
	if i == W {
		goto r
	}
	au = Fn26547(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au - 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aw = Fn26527(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4294967296
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ax < X {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = 0
	az = Fn26549(m, ay, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = Fn26548(m, aA, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
e:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o <= aC {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa < aD {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aI <= z {
		ac = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	aL = Fn27009(m, aK, z)
	a = m.M
	A = aL
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	ac = 1
u:
	if ac == 0 {
		goto v
	}
	B = h
w:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c < 0 {
		G = B
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(c) <= 55295 {
		goto x
	}
	if uint32(c) <= 65535 {
		goto y
	}
	if 1114111 < uint32(c) {
		j = 128
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if aS <= c {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(ae+int32(uint32(c)>>10)&4194302)+uint32(_consts[128]))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(ae+int32(uint32(c)>>4)&126+aU<<1))))
	j = c&31 + aV<<2
b:
	aW = *(*int32)(unsafe.Add(a, uint32(aN+j<<2)))
	af = B ^ aW
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if p <= aX {
		goto A
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ag < aY {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a3 <= E {
		ai = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+44))
	a6 = Fn27009(m, a5, E)
	a = m.M
	F = a6
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	ai = 1
C:
	if ai != 0 {
		B = af
		goto w
	}
	G = af
g:
	a7 = Fn26850(m, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	H = G
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aj = 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = aj
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 1
	A = 0
	goto f
t:
	ab = 1
	x = aa + ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aF = Fn26549(m, aE, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aH = Fn26548(m, aG, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aH
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + ab
	A = 0
	goto f
v:
	G = h
	goto g
x:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+int32(uint32(c)>>4)&268435454))))
	j = c&31 + aP<<2
	goto b
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(c) < 56320 {
		goto D
	}
	ad = 0
E:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+ad+int32(uint32(c)>>4)&268435454))))
	j = c&31 + aR<<2
	goto b
D:
	ad = 640
	goto E
z:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+36))
	j = aT
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 1
	F = 0
	goto h
B:
	ah = 1
	C = ag + ah
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a0 = Fn26549(m, aZ, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a2 = Fn26548(m, a1, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + ah
	F = 0
	goto h
}
func Fn24513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, F, G, j, H, I, k, l, n, J, K, f, L, N, o, d int32
	var O, e, P, c, Q, R, p, S, g, T, U, V, b, q, W, X int32
	var Y, Z, r, aa, ab, ac, h, ad, ae, s, i, t, af, ag, ah, ai int32
	var u, v, aj, ak, al, am, w, an, ao, ap, x, y, z, A, B, aq int32
	var ar, as, at, C, au, av, aw, D, ax, ay int32
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < E {
		goto i
	}
	switch l1 {
	case 0:
		f = 2048
		goto d
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		d = 16
		goto b
	case 7:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
i:
	return
b:
	if l2 == d {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if l2 != -1 {
		goto l
	}
	if e != c {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = Q & base.I32_rotl(int32(-2), l1)
	return
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if N&f != 0 {
		goto u
	}
	o = 16
v:
	d = o
	goto b
o:
	f = 1024
	goto d
r:
	f = 2
	goto d
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	d = K >> 12
	goto b
p:
	f = 1
	goto d
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	k = I & 768
	if k == 512 {
		goto w
	}
	l = 25
x:
	if k != 0 {
		goto y
	}
	n = 16
z:
	d = n
	goto b
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if G&12 != 0 {
		goto A
	}
	j = 21
B:
	d = j
	goto b
A:
	j = 20
	goto B
w:
	l = 24
	goto x
y:
	n = l
	goto z
u:
	o = 17
	goto v
t:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = int32(int64(O) | int64(int32(1)<<(uint(l1)%32)))
	return
l:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if R < 2 {
		goto C
	}
	p = Fn25405(m, 824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto j
	}
	if p == 0 {
		goto s
	}
	g = Fn24281(m, p, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto j
	}
	Fn25951(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V + 1
	b = g
D:
	switch l1 - 1 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	default:
	}
	q = 2048
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if X <= 0 {
		goto L
	}
a:
	au = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < au {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = Fn24299(m, av, b, b+56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	D = int32(1) << (uint(l1) % 32)
	if l2 == -1 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = int32(int64(ay) | int64(D))
	goto i
C:
	b = e
	goto D
j:
	return
K:
	B = 2
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ar <= 0 {
		goto N
	}
e:
	goto a
J:
	y = 1
	z = l2 + y
	if y<<(uint(z)%32)&393217 != 0 {
		goto O
	}
	A = 0
P:
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	return
I:
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ao <= 0 {
		goto Q
	}
k:
	goto a
H:
	v = 1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ak <= 0 {
		goto R
	}
f:
	goto a
G:
	t = 1024
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ag <= 0 {
		goto S
	}
g:
	goto a
F:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ae <= 0 {
		goto T
	}
c:
	goto a
E:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ab <= 0 {
		goto U
	}
h:
	goto a
L:
	switch l2 + 1 {
	case 0:
		goto V
	default:
	case 17:
		goto W
	case 18:
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
V:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = (W^r)&q ^ r
	goto a
W:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z & -2049
	goto a
X:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y | q
	goto a
U:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = ac & -13
	switch l2 + 1 {
	case 0:
		goto Y
	default:
	case 21:
		goto Z
	case 22:
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h | aa&12
	goto h
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h | 4
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	goto h
T:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = s & -769
	switch l2 + 1 {
	case 0:
		goto ab
	default:
	case 17:
		goto ac
	case 25:
		goto ad
	case 26:
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i | ad&768
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s | 768
	goto c
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i | 512
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	goto c
S:
	switch l2 + 1 {
	case 0:
		goto af
	default:
	case 17:
		goto ag
	case 18:
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto g
af:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = (af^u)&t ^ u
	goto g
ag:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai & -1025
	goto g
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah | t
	goto g
R:
	switch l2 + 1 {
	case 0:
		goto ai
	default:
	case 17:
		goto aj
	case 18:
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto f
ai:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = (aj^w)&v ^ w
	goto f
aj:
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am & -2
	goto f
ak:
	al = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al | v
	goto f
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = ap & -61441
	switch l2 + 1 {
	case 0:
		goto al
	case 1, 2, 3, 4, 16:
		goto am
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto k
al:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x | an&61440
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x | l2<<12
	goto k
O:
	A = base.B2i32(uint32(z) <= 18)
	goto P
N:
	switch l2 + 1 {
	case 0:
		goto an
	default:
	case 17:
		goto ao
	case 18:
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
an:
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = (aq^C)&B ^ C
	goto e
ao:
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at & -3
	goto e
ap:
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as | B
	goto e
M:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ax & int32(int64(D)^int64(int32(-1)))
	return
}
func Fn24524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, q, r, f, B, C, D, E, F, s, t, u, j, G, b int32
	var g, H, I, J, K, L, v, w, x, k, N, c, y, z, O, h int32
	var l, P, d, Q, i, n, R, e, A int32
	o = 8
	p = 20
	q = l2 + p
	r = l1 + p
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 0 <= f {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	b = E
e:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if 0 <= g {
		goto i
	}
j:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	c = K
f:
	if c == b {
		goto k
	}
	z = -2
	if b < 0 {
		d = z
		goto a
	}
	if b == 65534 {
		d = -1
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 0 <= O {
		goto l
	}
	h = Fn25692(m, l0, b, l1+o, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	if h == 0 {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 1
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if l&64512 != 55296 {
		d = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	P = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	d = P + l<<10 - 56613888
a:
	if c < 0 {
		e = z
		goto b
	}
	if c == 65534 {
		e = -1
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if 0 <= Q {
		goto m
	}
	i = Fn25692(m, l0, c, l2+o, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	if i == 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if n&64512 != 55296 {
		e = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = 2
	R = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	e = R + n<<10 - 56613888
b:
	if d < e {
		goto n
	}
	if d <= e {
		goto c
	}
	A = 1
o:
	return A
p:
	s = 1
	t = f + s
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(u+f<<(uint(s)%32)))))
	if j&64512 != 55296 {
		b = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = f + 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(u+t<<1))))
	b = G + j<<10 - 56613888
	goto e
g:
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if f != B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = -1
	goto h
d:
	return 0
q:
	v = 1
	w = g + v
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(x+g<<(uint(v)%32)))))
	if k&64512 != 55296 {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = g + 2
	N = int32(*(*uint16)(unsafe.Add(a, uint32(x+w<<1))))
	c = N + k<<10 - 56613888
	goto f
i:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if g != H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = -1
	goto j
k:
	y = 0
	if y <= b {
		goto c
	}
	A = y
	goto o
l:
	d = b
	goto a
m:
	e = c
	goto b
n:
	return -1
}
func Fn24963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, d, i, A, b, B, j, C, k, D, e, E, l, F, n int32
	var G, H, I, J, K, L, N, o, O, P, Q, R, c, S, f, g int32
	var T, p, U, q, r, V, h, W, X, s, t, Y, Z, aa, ab, ac int32
	var ad, u, v, ae, af, w, ag, ah, x, ai int32
	_, _ = H, ab
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto f
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	switch d {
	case 0:
		goto g
	default:
	case 2:
		goto h
	}
	if d < 3 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if f < 0 {
		goto i
	}
	g = f >> 5
j:
	if c == g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = c + 1
	if uint32(c) < uint32(g) {
		goto k
	}
	q = 65535
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(v)+8))
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af+w>>5<<1))))
	ah = *(*int32)(unsafe.Add(a, uint32(ae+ag<<4+w&31<<2)))
	x = ah
m:
	ai = m.G0
	m.G0 = ai + 32
	return x
f:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = u
	goto c
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if L == N {
		u = 0
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	O = *(*int32)(unsafe.Add(a, uint32(o)+44))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	R = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = R + 1
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	A = *(*int32)(unsafe.Add(a, uint32(i)+44))
	b = m.T0[A].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if 0 <= b {
		goto n
	}
o:
	x = 192
	goto m
b:
	return 0
n:
	if uint32(b) < 192 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>5))+uint32(_consts[129]))))
	if j == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[130])))
	if int32(uint32(C)>>(uint(b)%32))&1 == 0 {
		goto a
	}
	if b&2096897 != 3841 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	G = *(*int32)(unsafe.Add(a, uint32(n)+48))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = Fn24964(m, l0, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto o
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	D = *(*int32)(unsafe.Add(a, uint32(k)+40))
	e = m.T0[D].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if e < 768 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>5))+uint32(_consts[131]))))
	if l == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[132])))
	if int32(uint32(F)>>(uint(e)%32))&1 == 0 {
		goto a
	}
	goto q
d:
	switch d - 1 {
	case 0:
		goto r
	default:
	case 3:
		goto s
	}
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = ad
	u = 0
	goto e
i:
	g = S
	goto j
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if f&2 != 0 {
		goto u
	}
	p = T
v:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c<<1+p))))
	q = U
	goto l
u:
	p = l0 + 406
	goto v
s:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	aa = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, t, Y-Z, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	goto t
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	V = *(*int32)(unsafe.Add(a, uint32(r)+24))
	h = m.T0[V].(func(*base.Module, int32, int32) int32)(m, r, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = h
	X = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if h != X {
		goto w
	}
	s = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = s
	goto c
w:
	s = 2
	goto x
}
func Fn24964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, ap, c, aq, J, ar, as, at, au, K, av, b, aw, C, d, ax int32
	var ay, L, i, az, aA, aB, aC, aD, aE, aF, w, s, aG, D, aH, j int32
	var aI, aJ, N, k, aK, aL, l, aM, aN, aO, aP, aQ, aR, x, aS, g int32
	var O, P, aT, aU, aV, aW, Q, R, S, T, U, aX, t, n, V, y int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, W, a7, e, f, a8, a9, X int32
	var o, ba, bb, bc, bd, be, bf, bg, z, u, bh, E, bi, p, bj, bk int32
	var Y, q, bl, bm, r, bn, bo, bp, bq, br, bs, A, bt, h, Z, aa int32
	var bu, bv, bw, bx, ab, ac, ad, ae, af, by, v, F, bz, bA, bB, bC int32
	var bD, bE, ag, bF, bG, bH, bI, ah, ai, bJ, aj, ak, G, bK, al, H int32
	var bL, am, an, bM, bN, bO, I, bP, bQ, ao int32
	_, _, _, _, _, _, _ = aZ, a2, a4, bA, bC, bN, bP
	B = 0
	ap = m.G0
	c = ap + -64
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq <= B {
		goto s
	}
	ao = B
t:
	m.G0 = c - -64
	return ao
s:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ar = *(*int32)(unsafe.Add(a, uint32(J)+24))
	as = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, J, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = as
	au = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(au)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	K = B
u:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	b = Fn26403(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if b < 0 {
		goto l
	}
	C = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(b) < uint32(ax) {
		y = C
		goto f
	}
	if uint32(b) <= 65535 {
		goto v
	}
w:
	if b&-1024 != 55296 {
		goto x
	}
	D = 1
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(D) < uint32(aH) {
		g = D
		goto d
	}
	j = D
y:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	if uint32(aI) <= uint32(j) {
		t = 0
		goto b
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(aJ) <= uint32(j) {
		g = j
		goto d
	}
	N = j & 6
	if 3 <= uint32(N) {
		goto z
	}
	n = int32(uint32(N) >> 1)
m:
	V = int32(uint32(n) >> 8)
	if V != 0 {
		goto A
	}
	y = n
f:
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(aY) <= 31 {
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	a2 = Fn26404(m, a1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
l:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if al < 0 {
		goto C
	}
	H = al >> 5
D:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = H + bL
	am = 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bM = *(*int32)(unsafe.Add(a, uint32(an)+28))
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, an, 0-H, am)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 2
	I = am
n:
	bP = Fn26647(m, c)
	a = m.M
	bQ = m.ExcPending
	if bQ == 0 {
		ao = I
		goto t
	}
a:
	return 0
o:
	if G&255 != 0 {
		K = G
		goto u
	}
	goto l
A:
	a4 = Fn26658(m, c, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if uint32(V) < uint32(K&255) {
		goto p
	}
	switch n - 33154 {
	case 0, 2:
		goto p
	default:
		G = n
		goto o
	}
v:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+40))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>8)))))
	if L == 0 {
		y = C
		goto f
	}
	if int32(1)<<(uint(int32(uint32(b)>>5)&7)%32)&L == 0 {
		y = C
		goto f
	}
	goto w
b:
	n = t
	goto m
d:
	O = 0
	P = g & 65535
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if uint32(P) <= uint32(aT) {
		t = O
		goto b
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if P == aU|1 {
		t = O
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	if uint32(g&65535) < uint32(Q) {
		goto E
	}
	R = aW + (g - Q)
F:
	S = aV + R&65534
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	U = int32(uint32(T) >> 8)
	if T&128 == 0 {
		t = U
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(S-1))))
	t = aX<<8 | U
	goto b
x:
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(b) <= 65535 {
		goto G
	}
	if uint32(b) <= 1114111 {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = aF - 1
g:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(az+w<<1))))
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if uint32(s) < uint32(aG) {
		g = s
		goto d
	}
	if uint32(s) < 64512 {
		j = s
		goto y
	}
	n = int32(uint32(s)>>1) & 255 * 257
	goto m
G:
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(aA+int32(uint32(b)>>5)&134217726))))
	w = aB + b&63
	goto g
H:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if !(aC <= b) {
		aE = Fn26316(m, i, b)
		a = m.M
		w = aE
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	w = aD - 2
	goto g
z:
	k = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	l = b + int32(uint32(j)>>3) - aL
	if uint32(l) <= 65535 {
		goto I
	}
	if uint32(l) <= 1114111 {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = aR - 1
h:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aK+x<<1))))
	g = aS
	goto d
I:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM+int32(uint32(l)>>5)&134217726))))
	x = aN + l&63
	goto h
J:
	aO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if !(aO <= l) {
		aQ = Fn26316(m, k, l)
		a = m.M
		x = aQ
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = aP - 2
	goto h
E:
	R = g
	goto F
B:
	aZ = Fn26658(m, c, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	G = y
	goto o
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	W = Fn26403(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if W < 0 {
		goto q
	}
	e = W
K:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if uint32(e) < uint32(a8) {
		goto i
	}
	if uint32(e) <= 65535 {
		goto L
	}
M:
	if e&-1024 != 55296 {
		goto N
	}
	E = 1
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(E) < uint32(bi) {
		h = E
		goto e
	}
	p = E
O:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(f)+30)))
	if uint32(bj) <= uint32(p) {
		v = 0
		goto c
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(bk) <= uint32(p) {
		h = p
		goto e
	}
	Y = p & 6
	if 3 <= uint32(Y) {
		goto P
	}
	F = int32(uint32(Y) >> 1)
r:
	if 255 < uint32(F) {
		goto Q
	}
i:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	bA = Fn26404(m, bz)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
q:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	Fn25685(m, bG, c, l0+400, l1)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bI {
		I = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 3
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = ah
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = ai
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aj < ai {
		goto R
	}
	ak = aj >> 5
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = ah + ak
	I = 1
	goto n
Q:
	bC = Fn26658(m, c, e)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	ag = Fn26403(m, bE)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if 0 <= ag {
		e = ag
		goto K
	}
	goto q
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(a9+int32(uint32(e)>>8)))))
	if X == 0 {
		goto i
	}
	if int32(1)<<(uint(int32(uint32(e)>>5)&7)%32)&X == 0 {
		goto i
	}
	goto M
c:
	F = v
	goto r
e:
	Z = 0
	aa = h & 65535
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if uint32(aa) <= uint32(bu) {
		v = Z
		goto c
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	if aa == bv|1 {
		v = Z
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(f)+26)))
	if uint32(h&65535) < uint32(ab) {
		goto T
	}
	ac = bx + (h - ab)
U:
	ad = bw + ac&65534
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	af = int32(uint32(ae) >> 8)
	if ae&128 == 0 {
		v = af
		goto c
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ad-1))))
	v = by<<8 | af
	goto c
N:
	o = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(e) <= 65535 {
		goto V
	}
	if uint32(e) <= 1114111 {
		goto W
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	z = bg - 1
j:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(ba+z<<1))))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(f)+22)))
	if uint32(u) < uint32(bh) {
		h = u
		goto e
	}
	if uint32(u) < 64512 {
		p = u
		goto O
	}
	F = int32(uint32(u)>>1) & 255 * 257
	goto r
V:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb+int32(uint32(e)>>5)&134217726))))
	z = bc + e&63
	goto j
W:
	bd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if !(bd <= e) {
		bf = Fn26316(m, o, e)
		a = m.M
		z = bf
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)+12))
	z = be - 2
	goto j
P:
	q = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	r = e + int32(uint32(p)>>3) - bm
	if uint32(r) <= 65535 {
		goto X
	}
	if uint32(r) <= 1114111 {
		goto Y
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	A = bs - 1
k:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bl+A<<1))))
	h = bt
	goto e
X:
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(bn+int32(uint32(r)>>5)&134217726))))
	A = bo + r&63
	goto k
Y:
	bp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if !(bp <= r) {
		br = Fn26316(m, q, r)
		a = m.M
		A = br
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+12))
	A = bq - 2
	goto k
T:
	ac = h
	goto U
R:
	ak = bJ
	goto S
C:
	H = bK
	goto D
}
func Fn25801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, e, l, P, Q, R, S, T, U, V, x, b, c, f, W, X int32
	var g, d, y, z, h, A, B, i, j, C, D, E, F, G, n, Y int32
	var k, o, H, I, Z, aa, ab, p, J, q, ac, r, ad, ae, af, ag int32
	var s, K, t, L, u, ah, v, ai, aj, ak, al, am, w int32
	var an, N, ao int64
	_ = Y
	O = m.G0
	e = O - 16
	m.G0 = e
	l = l0 + 112
	an = Fn26917(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	N = base.I64_extend_i32_s(l1)
	if an < N {
		goto f
	}
	Fn26919(m, l, N)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ao = Fn26918(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	b = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	c = base.I32_wrap_i64(ao)
	f = e + 12
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if x < W {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if X != c {
		goto g
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < ac {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == ad {
		goto i
	}
	s = (r - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	K = *(*int32)(unsafe.Add(a, uint32(b+s<<2+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	t = s
	L = K
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*uint8)(unsafe.Add(a, uint32(u)+288)) = uint8(base.B2i32(r == t))
	*(*int32)(unsafe.Add(a, uint32(u)+232)) = L
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b+t<<1+536))))
	*(*int32)(unsafe.Add(a, uint32(u)+236)) = ah
b:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+288)))
	if al != 0 {
		w = -1
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	w = am
c:
	m.G0 = e + 16
	return w
a:
	return 0
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+44))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = S
	goto c
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+232)) = q
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+288)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b+aj<<1+536))))
	*(*int32)(unsafe.Add(a, uint32(v)+236)) = ak
	goto b
g:
	g = b + 24
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = g + d<<2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if c < z {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = g + h<<2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B < c {
		goto d
	}
	if c == z {
		goto l
	}
	if c == B {
		goto m
	}
	if d != h {
		goto n
	}
	H = d
o:
	I = (H - 1) & 127
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	p = g + I<<2
e:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	q = J
p:
	if q != c {
		goto k
	}
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	p = A
	goto e
d:
	Z = Fn25819(m, b, c, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = ab
	goto p
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	p = y
	goto e
n:
	i = d
	j = h
q:
	if j < i {
		goto r
	}
	C = 0
s:
	D = 2
	E = base.I32_div_s(i+j+C, D)
	F = 127
	G = E & F
	n = *(*int32)(unsafe.Add(a, uint32(g+G<<(uint(D)%32))))
	Y = base.B2i32(c < n)
	if c < n {
		goto t
	}
	k = (E + 1) & F
u:
	if c < n {
		goto v
	}
	o = j
w:
	if k != o {
		i = k
		j = o
		goto q
	}
	H = k
	goto o
r:
	C = 128
	goto s
t:
	k = i
	goto u
v:
	o = G
	goto w
i:
	Fn25822(m, b, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = ag
	L = af
	goto j
}
func Fn26144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, u, v, b, w, x, y, z, A, B, C, D, E, c, F, G int32
	var d, H, I, J, K, L, N, e, O, P, Q, R, f, S, g, T int32
	var h, U, i, j, V, k, W, l, X, n, Y, o, Z, p, aa, q int32
	var ab, r, ac, s, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v <= 0 {
		goto g
	}
h:
	aq = m.G0
	m.G0 = aq + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	switch w - 99 {
	case 0, 23:
		goto i
	default:
	case 7:
		goto j
	case 8:
		goto k
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g != 0 {
		goto n
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 0 {
		goto p
	}
q:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto r
	}
s:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l != 0 {
		goto t
	}
u:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o != 0 {
		goto v
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		goto x
	}
y:
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q != 0 {
		goto z
	}
A:
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r != 0 {
		goto B
	}
C:
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s != 0 {
		goto D
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[af].(func(*base.Module, int32, int32))(m, ae, 14)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[ai].(func(*base.Module, int32, int32))(m, ah, 15)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.T0[al].(func(*base.Module, int32, int32))(m, ak, 27)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.T0[ao].(func(*base.Module, int32, int32, int32))(m, an, 128, 159)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	O = *(*int32)(unsafe.Add(a, uint32(e)+24))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+60))
	m.T0[Q].(func(*base.Module, int32, int32, int32, int32))(m, e, l1, l2, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, K, 0, 127)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[y].(func(*base.Module, int32, int32))(m, x, 165)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[B].(func(*base.Module, int32, int32))(m, A, 8254)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if uint32(E) < 2 {
		goto E
	}
	c = 255
F:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, D, 0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d == 3 {
		goto d
	}
	if l2 == 1 {
		goto d
	}
	if d != 4 {
		goto b
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, H, 65377, 65439)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		goto b
	}
a:
	return
E:
	c = 127
	goto F
l:
	Fn26284(m, f, l1, l2, 0, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	Fn26284(m, g, l1, l2, 0, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto o
p:
	Fn26284(m, h, l1, l2, 0, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto q
r:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	if base.B2i32(j != 122)&base.B2i32(j != 99) != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V != 0 {
		goto e
	}
	k = 2
G:
	Fn26284(m, i, l1, l2, k, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto s
e:
	k = 0
	goto G
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+99)))
	if X == 106 {
		goto H
	}
	n = 0
I:
	Fn26284(m, l, l1, l2, n, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto u
H:
	n = 3
	goto I
v:
	Fn26284(m, o, l1, l2, 0, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto w
x:
	Fn26284(m, p, l1, l2, 0, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto y
z:
	Fn26284(m, q, l1, l2, 4, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto A
B:
	Fn26284(m, r, l1, l2, 0, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto C
D:
	Fn26284(m, s, l1, l2, 0, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, b, q, r, O, s, P, t, Q, R, S, T, u, v, U, w int32
	var g, x, j, k, y, z, A, V, W, X, Y, Z, aa, B, ab, l int32
	var ac, C, n, c, o, p, D, d, h, e, f, i, ad, ae, E, F int32
	var af, ag, G, ah, ai, H, aj, I, J, K, ak, L, al int32
	N = m.G0
	b = N - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q|r != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(O))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if s != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if t != 0 {
		goto h
	}
i:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = S
	v = T
j:
	if v|u != 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if U&1 != 0 {
		goto c
	}
	w = 0
	if w < l2 {
		goto k
	}
	g = w
l:
	x = 0
	if x < l1 {
		goto m
	}
	j = x
n:
	if 1114111 <= j {
		goto o
	}
	k = j
p:
	if uint32(k) <= uint32(g) {
		goto q
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if L == 0 {
		goto c
	}
	Fn25407(m, L)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
c:
	m.G0 = b + 16
	return l0
e:
	u = r
	v = q
	goto j
f:
	Fn25407(m, s)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto g
	}
a:
	return 0
h:
	Fn27001(m, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto i
k:
	g = l2
	goto l
m:
	j = l1
	goto n
o:
	k = 1114111
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	y = 1114111
	if uint32(y) <= uint32(g) {
		goto s
	}
	z = g
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z + 1
	A = b + 4
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if V|W != 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if X&1 != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = Fn26565(m, l0, Y+2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		goto b
	}
	B = 1
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	C = ab
	n = B
	c = ac
	o = 0
	p = B
u:
	D = 2
	d = C
	h = n
	e = o
	f = o << (uint(D) % 32)
	i = A + n<<(uint(D)%32)
v:
	if c < d {
		goto w
	}
	if d < c {
		goto x
	}
	if c != 1114112 {
		goto y
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(G+f))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if H == 0 {
		goto b
	}
	Fn25407(m, H)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
b:
	goto r
s:
	z = y
	goto t
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l+p<<2)))
	C = I
	n = J
	c = ak
	o = K
	p = p + 1
	goto u
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(ad+f))) = c
	I = d
	J = h
	K = e + 1
	goto d
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(ae+f))) = d
	E = 4
	F = 1
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	d = af
	h = h + F
	e = e + F
	f = f + E
	i = i + E
	goto v
y:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	I = ag
	J = h + 1
	K = e
	goto d
}
func Fn26678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var D, E, F, ak, G, g, H, c, r, b, al, I, h, J, s, K int32
	var t, L, u, am, N, i, O, d, P, Q, R, e, v, f, j, S int32
	var an, w, k, T, U, l, x, ao, y, n, ap, z, aq, o, V, W int32
	var A, X, Y, Z, aa, p, ar, ab, ac, as, ad, q, ae, af, B, ag int32
	var ah, ai, aj, at, au, C int32
	_ = at
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if D&1 != 0 {
		goto a
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if E&1 != 0 {
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if F&1 != 0 {
		goto a
	}
	if l3 < 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = base.I32_extend16_s(E)
	if G < 0 {
		goto b
	}
	g = G >> 5
c:
	H = 0
	if g <= H {
		goto d
	}
	c = H
e:
	r = g - c
	if l3 < r {
		goto f
	}
	b = r
g:
	if b == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = base.I32_extend16_s(D)
	if I < 0 {
		goto h
	}
	h = I >> 5
i:
	J = 0
	if h <= J {
		goto j
	}
	s = J
k:
	K = h - s
	if l1 < K {
		goto l
	}
	t = K
m:
	L = 0
	if L <= l1 {
		goto n
	}
	u = L
o:
	if u <= 0 {
		goto a
	}
	if u < b {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	N = base.I32_extend16_s(F)
	if N < 0 {
		goto p
	}
	i = N >> 5
q:
	O = 0
	if i <= O {
		goto r
	}
	d = O
s:
	P = i - d
	if l5 < P {
		goto t
	}
	Q = P
u:
	R = 0
	if R <= l5 {
		goto v
	}
	e = R
w:
	v = 6
	f = s
	j = t
x:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if S&1 != 0 {
		goto a
	}
	if r < 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = base.I32_extend16_s(S)
	if w < 0 {
		goto y
	}
	k = w >> 5
z:
	if c < k {
		goto A
	}
	T = k
B:
	U = 0
	if U <= c {
		goto C
	}
	l = U
D:
	x = k - l
	if x <= 0 {
		goto a
	}
	if l < 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if w&2 != 0 {
		goto E
	}
	y = ao
F:
	if y == 0 {
		goto a
	}
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n&1 != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&2 != 0 {
		goto G
	}
	z = ap
H:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n < 0 {
		goto I
	}
	o = n >> 5
J:
	if f < o {
		goto K
	}
	V = o
L:
	W = 0
	if W <= f {
		goto M
	}
	A = W
N:
	X = o - A
	if j < X {
		goto O
	}
	Y = X
P:
	if b < x {
		goto Q
	}
	Z = x
R:
	aa = Fn26890(m, z+A<<1, Y, y+l<<1, Z)
	a = m.M
	if aa == 0 {
		goto a
	}
	p = (aa - z) >> 1
	if p < 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if ab&2 != 0 {
		goto S
	}
	ac = ar
T:
	as = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	ad = base.I32_extend16_s(ab)
	if ad < 0 {
		goto U
	}
	q = ad >> 5
V:
	if d < q {
		goto W
	}
	ae = q
X:
	af = 0
	if af <= d {
		goto Y
	}
	B = af
Z:
	ag = q - B
	if e < ag {
		goto aa
	}
	ah = ag
ab:
	ai = 0
	if ai <= e {
		goto ac
	}
	aj = ai
ad:
	at = Fn26644(m, l0, p, b, ac, B, aj)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto ae
	}
	C = f + j - (b + p)
	if C <= 0 {
		goto a
	}
	if b <= C {
		f = e + p
		j = C
		goto x
	}
a:
	return
b:
	g = ak
	goto c
d:
	c = g
	goto e
f:
	b = l3
	goto g
h:
	h = al
	goto i
j:
	s = h
	goto k
l:
	t = l1
	goto m
n:
	u = t
	goto o
p:
	i = am
	goto q
r:
	d = i
	goto s
t:
	Q = l5
	goto u
v:
	e = Q
	goto w
y:
	k = an
	goto z
A:
	T = c
	goto B
C:
	l = T
	goto D
E:
	y = l2 + v
	goto F
G:
	z = l0 + v
	goto H
I:
	o = aq
	goto J
K:
	V = f
	goto L
M:
	A = V
	goto N
O:
	Y = j
	goto P
Q:
	Z = b
	goto R
S:
	ac = l4 + v
	goto T
U:
	q = as
	goto V
W:
	ae = d
	goto X
Y:
	B = ae
	goto Z
aa:
	ah = e
	goto ab
ac:
	aj = ah
	goto ad
ae:
	return
}
func Fn26976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, d, I, r, b, s, t, f, u, e, J, K, g, v, L, h int32
	var w, i, x, j, k, N, y, O, z, P, c, A, B, l, n, C int32
	var D, Q, E, F, G, o, R, H, S, p int32
	if l1&-1024 == 55296 {
		goto e
	}
f:
	q = l0 + l1>>11<<2
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[139])))
	if d == I {
		goto g
	}
	if 0 <= d {
		f = d
		goto a
	}
	return -1
b:
	return p
a:
	u = l0 + f<<2 + int32(uint32(l1)>>3)&252
	e = *(*int32)(unsafe.Add(a, uint32(u)+2176))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if e == J {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+e>>5<<2)+uint32(_consts[135])))
	if K != 1 {
		goto c
	}
	return e
e:
	if l2 != 0 {
		f = 2048
		goto a
	}
	goto f
g:
	r = -1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[140])))
	if 35424 < b {
		p = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[140]))) = b - -64
	s = l0 + 2176
	t = 2
	base.MemoryCopy(m, s+b<<(uint(t)%32), s+d<<(uint(t)%32), int32(256))
	if b < 0 {
		p = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	f = b
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if g != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
	w = h + 32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	if i < w {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137]))) = w
	c = h
	A = h >> 5
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	l = 2
	base.MemoryCopy(m, B+c<<(uint(l)%32), B+e<<(uint(l)%32), int32(128))
	n = l0 + 144172
	C = 0
	*(*int32)(unsafe.Add(a, uint32(n+A<<(uint(l)%32)))) = C
	if c < C {
		goto l
	}
	D = n + int32(uint32(c)>>3)&536870908
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + E
	F = u + 2176
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	o = n + G>>5<<2
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	H = R - E
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H == 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	p = c
	goto b
h:
	v = g >> 5
	L = *(*int32)(unsafe.Add(a, uint32(l0+v<<2)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))) = 0 - L
	c = g
	A = v
	goto k
i:
	x = 131072
	if i < x {
		j = x
		goto d
	}
	if uint32(i) <= 1115263 {
		j = 1115264
		goto d
	}
	return -1
d:
	k = Fn25405(m, j<<2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto o
	}
	if k == 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
	z = O << 2
	if z != 0 {
		goto q
	}
r:
	Fn25407(m, y)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138]))) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136]))) = k
		goto j
	}
o:
	return 0
p:
	return -1
q:
	base.MemoryCopy(m, k, y, z)
	goto r
l:
	return -1
m:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - S
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))) = G
	goto n
}
func Fn27398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, aT, aU, P, y, e, aV, Q, R, o, z, S, f, A int32
	var T, aW, aX, U, aY, V, W, X, B, g, aZ, Y, Z, p, C, aa int32
	var h, D, ab, a0, a1, ac, a2, ad, ae, a3, a4, af, a5, a6, ag, E int32
	var i, a7, ah, ai, q, F, aj, j, G, ak, a8, a9, al, ba, am, an int32
	var ao, H, k, bb, ap, aq, r, I, ar, l, J, as, bc, bd, at, be int32
	var au, av, bf, bg, aw, ax, K, c, ay, az, bh, bi, aA, aB, L, aC int32
	var s, aD, bj, bk, bl, n, d, bm, t, bn, bo, bp, aE int32
	var u, aF, aG, bq, aH, aI, v, aJ, aK, br, aL, w, aM, aN, bs, aO int64
	var aP, x, aQ, aR, bt, aS, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int64
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int64
	_ = a3
	N = m.G0
	b = (N - 576) & -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l1
	if uint32(l1) <= 64 {
		goto c
	}
	af = 0
	a5 = Fn27351(m, b+192, af, af, 64)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 < 0 {
		goto a
	}
	ag = b + 192
	E = b + 288
	i = b + 544
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	ah = ag - -64
	ai = b + 264
	q = b + 188
	w = 4
	F = a7
d:
	aj = E + F
	j = 256 - F
	aM = base.I64_extend_i32_u(j)
	if uint64(w) <= uint64(aM) {
		goto e
	}
	if j != 0 {
		goto f
	}
g:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = a9 + j
	aN = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = aN + 128
	bs = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = bs + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aN)))
	Fn27348(m, ag, E)
	a = m.M
	al = 128
	base.MemoryCopy(m, E, b+416, al)
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	am = ba - al
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	aO = w - aM
	if aO != 0 {
		q = q + j
		w = aO
		F = am
		goto d
	}
	an = 0
h:
	if an < 0 {
		goto a
	}
	ao = b + 192
	aP = base.I64_extend_i32_u(l3)
	if aP != 0 {
		goto i
	}
j:
	av = 0
k:
	if av < 0 {
		goto a
	}
	bf = Fn27353(m, b+192, b+112, 64)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf < 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	aw = 32
	ax = l0 + aw
	K = l1 - aw
	if 65 <= uint32(K) {
		goto l
	}
	aC = ax
	s = K
m:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bR
	aD = 0
	bj = Fn27350(m, b+112, s, b+48, 64, aD, aD)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	if bj < 0 {
		goto a
	}
	if s == 0 {
		goto a
	}
	base.MemoryCopy(m, aC, b+112, s)
a:
	bl = m.G0
	n = bl - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b + 192
	d = 0
n:
	bm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(bm+d))) = uint8(t)
	bn = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(bn+d+1))) = uint8(t)
	bo = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(bo+d+2))) = uint8(t)
	bp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(bp+d+3))) = uint8(t)
	aE = d + 4
	if 384 != aE {
		d = aE
		goto n
	}
	m.G0 = N
	return
c:
	O = 0
	aT = Fn27351(m, b+192, O, O, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if aT < 0 {
		goto a
	}
	P = b + 192
	y = b + 288
	e = b + 544
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = P - -64
	R = b + 264
	o = b + 188
	u = 4
	z = aV
o:
	S = y + z
	f = 256 - z
	aF = base.I64_extend_i32_u(f)
	if uint64(u) <= uint64(aF) {
		goto p
	}
	if f != 0 {
		goto q
	}
r:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aX + f
	aG = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = aG + 128
	bq = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(R))) = bq + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aG)))
	Fn27348(m, P, y)
	a = m.M
	U = 128
	base.MemoryCopy(m, y, b+416, U)
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	V = aY - U
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	aH = u - aF
	if aH != 0 {
		o = o + f
		u = aH
		z = V
		goto o
	}
	W = 0
s:
	if W < 0 {
		goto a
	}
	X = b + 192
	aI = base.I64_extend_i32_u(l3)
	if aI != 0 {
		goto t
	}
u:
	ae = 0
v:
	if ae < 0 {
		goto a
	}
	a3 = Fn27353(m, b+192, l0, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		goto a
	}
b:
	return
p:
	A = base.I32_wrap_i64(u)
	if A != 0 {
		goto w
	}
x:
	T = b + 544
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aW + A
	W = 0
	goto s
w:
	base.MemoryCopy(m, S, o, A)
	goto x
q:
	base.MemoryCopy(m, S, o, f)
	goto r
t:
	B = b + 288
	g = b + 544
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = X - -64
	Z = b + 264
	p = l2
	v = aI
	C = aZ
y:
	aa = B + C
	h = 256 - C
	aJ = base.I64_extend_i32_u(h)
	if uint64(v) <= uint64(aJ) {
		goto z
	}
	if h != 0 {
		goto A
	}
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + h
	aK = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = aK + 128
	br = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = br + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aK)))
	Fn27348(m, X, B)
	a = m.M
	ac = 128
	base.MemoryCopy(m, B, b+416, ac)
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = a2 - ac
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	aL = v - aJ
	if aL != 0 {
		p = p + h
		v = aL
		C = ad
		goto y
	}
	goto u
z:
	D = base.I32_wrap_i64(v)
	if D != 0 {
		goto C
	}
D:
	ab = b + 544
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a0 + D
	ae = 0
	goto v
C:
	base.MemoryCopy(m, aa, p, D)
	goto D
A:
	base.MemoryCopy(m, aa, p, h)
	goto B
e:
	G = base.I32_wrap_i64(w)
	if G != 0 {
		goto E
	}
F:
	ak = b + 544
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a8 + G
	an = 0
	goto h
E:
	base.MemoryCopy(m, aj, q, G)
	goto F
f:
	base.MemoryCopy(m, aj, q, j)
	goto g
i:
	H = b + 288
	k = b + 544
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = ao - -64
	aq = b + 264
	r = l2
	x = aP
	I = bb
G:
	ar = H + I
	l = 256 - I
	aQ = base.I64_extend_i32_u(l)
	if uint64(x) <= uint64(aQ) {
		goto H
	}
	if l != 0 {
		goto I
	}
J:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bd + l
	aR = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(ap))) = aR + 128
	bt = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = bt + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(aR)))
	Fn27348(m, ao, H)
	a = m.M
	at = 128
	base.MemoryCopy(m, H, b+416, at)
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	au = be - at
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	aS = x - aQ
	if aS != 0 {
		r = r + l
		x = aS
		I = au
		goto G
	}
	goto j
H:
	J = base.I32_wrap_i64(x)
	if J != 0 {
		goto K
	}
L:
	as = b + 544
	bc = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bc + J
	av = 0
	goto k
K:
	base.MemoryCopy(m, ar, r, J)
	goto L
I:
	base.MemoryCopy(m, ar, r, l)
	goto J
l:
	c = ax
	ay = K
M:
	by = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	az = 0
	bh = Fn27350(m, b+112, 64, b+48, 64, az, az)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	if bh < 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(c))) = bJ
	aA = 32
	aB = c + aA
	L = ay - aA
	if 64 < uint32(L) {
		c = aB
		ay = L
		goto M
	}
	aC = aB
	s = L
	goto m
}
func Fn27441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, b, p, q, L, r, aC, N, aD, O, aE, P, aF, Q, aG, aH int32
	var B, aI, aJ, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, C, al, am, an, s, ao, D, ap, t int32
	var aq, E, ar, u, as, v, at, au, F, w, c, d, e, x, aK, G int32
	var aL, y, f, av, aM, z, aN, g, aO, h, H, aP, aw, aQ, ax, aR int32
	var ay, i, aS, I, aT, J, aU, az, j, K, aV, aW, aX, k, aY, aZ int32
	var a0, l, a1, a2, a3, n, a4, aA, a5, a6, o, a7, a8, a9, A, ba int32
	var bb, bc, bd int32
	aB = m.G0
	b = aB - 304
	m.G0 = b
	p = -32
	for {
		q = l0 + p
		L = 32
		r = l1 + p
		aC = int32(*(*uint8)(unsafe.Add(a, uint32(r+L))))
		*(*uint8)(unsafe.Add(a, uint32(q+L))) = uint8(aC)
		N = 33
		aD = int32(*(*uint8)(unsafe.Add(a, uint32(r+N))))
		*(*uint8)(unsafe.Add(a, uint32(q+N))) = uint8(aD)
		O = 34
		aE = int32(*(*uint8)(unsafe.Add(a, uint32(r+O))))
		*(*uint8)(unsafe.Add(a, uint32(q+O))) = uint8(aE)
		P = 35
		aF = int32(*(*uint8)(unsafe.Add(a, uint32(r+P))))
		*(*uint8)(unsafe.Add(a, uint32(q+P))) = uint8(aF)
		Q = p + 4
		if Q != 0 {
			p = Q
			continue
		}
		break
		break
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aH = aG & 248
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aH)
	B = l0 + 31
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aJ = aI&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aJ)
	Fn27428(m, b+48, l0)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+128))
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
	af = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aj + ak
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ah + ai
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = af + ag
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ad + ae
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ab + ac
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Z + aa
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = X + Y
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = V + W
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = U + T
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = R + S
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ak - aj
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ah - ai
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = af - ag
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ad - ae
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ab - ac
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Z - aa
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = X - Y
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V - W
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = T - U
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = R - S
	C = b + 208
	Fn27414(m, C, C)
	a = m.M
	Fn27416(m, b, b+256, C)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b+32)))
	am = 28
	an = *(*int32)(unsafe.Add(a, uint32(b+am)))
	s = 24
	ao = *(*int32)(unsafe.Add(a, uint32(b+s)))
	D = 20
	ap = *(*int32)(unsafe.Add(a, uint32(b+D)))
	t = 16
	aq = *(*int32)(unsafe.Add(a, uint32(b+t)))
	E = 12
	ar = *(*int32)(unsafe.Add(a, uint32(b+E)))
	u = 8
	as = *(*int32)(unsafe.Add(a, uint32(b+u)))
	v = 4
	at = *(*int32)(unsafe.Add(a, uint32(b+v)))
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b+36)))
	w = 19
	c = 25
	d = 26
	e = ((al+(an+(ao+(ap+(aq+(ar+(as+(at+(au+int32(uint32(F*w+16777216)>>(uint(c)%32)))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32))>>(uint(c)%32))>>(uint(d)%32)+F)>>(uint(c)%32)*w + au
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	x = 2
	aK = int32(uint32(e) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+x))) = uint8(aK)
	G = 1
	aL = int32(uint32(e) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+G))) = uint8(aL)
	y = 5
	f = at + e>>(uint(d)%32)
	av = 14
	aM = int32(uint32(f) >> (uint(av) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+y))) = uint8(aM)
	z = 6
	aN = int32(uint32(f) >> (uint(z) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+v))) = uint8(aN)
	g = 3
	aO = int32(uint32(e)>>(uint(s)%32))&g | f<<(uint(x)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+g))) = uint8(aO)
	h = as + f>>(uint(c)%32)
	H = 13
	aP = int32(uint32(h) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+u))) = uint8(aP)
	aw = 7
	aQ = int32(uint32(h) >> (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+aw))) = uint8(aQ)
	ax = 22
	aR = h<<(uint(g)%32) | int32(uint32(f&29360128)>>(uint(ax)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+z))) = uint8(aR)
	ay = 11
	i = ar + h>>(uint(d)%32)
	aS = int32(uint32(i) >> (uint(ay) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+ay))) = uint8(aS)
	I = 10
	aT = int32(uint32(i) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+I))) = uint8(aT)
	J = 21
	aU = i<<(uint(y)%32) | int32(uint32(h&65011712)>>(uint(J)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+9))) = uint8(aU)
	az = 15
	j = aq + i>>(uint(c)%32)
	K = 18
	aV = int32(uint32(j) >> (uint(K) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+az))) = uint8(aV)
	aW = int32(uint32(j) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+av))) = uint8(aW)
	aX = int32(uint32(j) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+H))) = uint8(aX)
	k = ap + j>>(uint(d)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+t))) = uint8(k)
	aY = j<<(uint(z)%32) | int32(uint32(i&33030144)>>(uint(w)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+E))) = uint8(aY)
	aZ = int32(uint32(k) >> (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+K))) = uint8(aZ)
	a0 = int32(uint32(k) >> (uint(u) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+17))) = uint8(a0)
	l = ao + k>>(uint(c)%32)
	a1 = int32(uint32(l) >> (uint(az) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+J))) = uint8(a1)
	a2 = int32(uint32(l) >> (uint(aw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+D))) = uint8(a2)
	a3 = int32(uint32(k)>>(uint(s)%32))&G | l<<(uint(G)%32)
	*(*uint8)(unsafe.Add(a, uint32(l0+w))) = uint8(a3)
	n = an + l>>(uint(d)%32)
	a4 = int32(uint32(n) >> (uint(H) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+s))) = uint8(a4)
	aA = 23
	a5 = int32(uint32(n) >> (uint(y) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+aA))) = uint8(a5)
	a6 = n<<(uint(g)%32) | int32(uint32(l&58720256)>>(uint(aA)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+ax))) = uint8(a6)
	o = al + n>>(uint(c)%32)
	a7 = int32(uint32(o) >> (uint(E) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+27))) = uint8(a7)
	a8 = int32(uint32(o) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(a8)
	a9 = o<<(uint(v)%32) | int32(uint32(n&31457280)>>(uint(J)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+c))) = uint8(a9)
	A = F + o>>(uint(d)%32)
	ba = int32(uint32(A) >> (uint(I) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+30))) = uint8(ba)
	bb = int32(uint32(A) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+29))) = uint8(bb)
	bc = int32(uint32(A&33292288) >> (uint(K) % 32))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(bc)
	bd = A<<(uint(z)%32) | int32(uint32(o&66060288)>>(uint(D)%32))
	*(*uint8)(unsafe.Add(a, uint32(l0+am))) = uint8(bd)
	m.G0 = b + 304
	return 0
}
func Fn27846(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, h, i int64
	var j, b, k, l, e, z, A, n, o, p, B, C, D, E, F, G float64
	var H, I, J, q, K, r, s, L, N, O, c, t, u, v, f, P float64
	var Q, R, S, T, U, V, w float64
	var x, y, g int32
	d = base.I64_reinterpret_f64(l0)
	if uint64(d-4606800540372828160) <= 581272283906047 {
		goto a
	}
	x = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if uint32(x-32752) <= 4294934559 {
		goto b
	}
	h = d
c:
	i = h - 4604367669032910848
	g = base.I32_wrap_i64(int64(uint64(i)>>46)) & 63 << 4
	K = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	r = base.F64_add(K, base.F64_convert_i64_s(i>>52))
	s = *(*float64)(unsafe.Add(a, _consts[141]))
	L = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	N = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	O = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	c = base.F64_mul(L, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(h-i&-4503599627370496), N), O))
	t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	u = base.F64_mul(s, t)
	v = base.F64_add(r, u)
	f = base.F64_mul(c, c)
	P = *(*float64)(unsafe.Add(a, _consts[157]))
	Q = *(*float64)(unsafe.Add(a, _consts[158]))
	R = *(*float64)(unsafe.Add(a, _consts[159]))
	S = *(*float64)(unsafe.Add(a, _consts[160]))
	T = *(*float64)(unsafe.Add(a, _consts[161]))
	U = *(*float64)(unsafe.Add(a, _consts[162]))
	V = *(*float64)(unsafe.Add(a, _consts[152]))
	w = base.F64_add(v, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(base.F64_mul(f, f), base.F64_add(base.F64_mul(c, P), Q)), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(c, R), S)), base.F64_add(base.F64_mul(c, T), U)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(c, t), s), base.F64_mul(V, c)), base.F64_add(u, base.F64_sub(r, v)))))
d:
	return w
a:
	j = *(*float64)(unsafe.Add(a, _consts[141]))
	b = base.F64_add(l0, float64(-1))
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(b) & -4294967296)
	l = base.F64_mul(j, k)
	e = base.F64_mul(b, b)
	z = *(*float64)(unsafe.Add(a, _consts[142]))
	A = *(*float64)(unsafe.Add(a, _consts[143]))
	n = base.F64_mul(e, base.F64_add(base.F64_mul(b, z), A))
	o = base.F64_add(l, n)
	p = base.F64_mul(e, e)
	B = *(*float64)(unsafe.Add(a, _consts[144]))
	C = *(*float64)(unsafe.Add(a, _consts[145]))
	D = *(*float64)(unsafe.Add(a, _consts[146]))
	E = *(*float64)(unsafe.Add(a, _consts[147]))
	F = *(*float64)(unsafe.Add(a, _consts[148]))
	G = *(*float64)(unsafe.Add(a, _consts[149]))
	H = *(*float64)(unsafe.Add(a, _consts[150]))
	I = *(*float64)(unsafe.Add(a, _consts[151]))
	J = *(*float64)(unsafe.Add(a, _consts[152]))
	return base.F64_add(o, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, B), C)), base.F64_add(base.F64_mul(b, D), E))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(b, F), G)), base.F64_add(base.F64_mul(b, H), I)))), base.F64_add(base.F64_add(base.F64_mul(base.F64_sub(b, k), j), base.F64_mul(b, J)), base.F64_add(n, base.F64_sub(l, o)))))
b:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto e
	}
	if d == 9218868437227405312 {
		w = l0
		goto d
	}
	y = 32752
	if base.B2i32(x&y != y)&base.B2i32(0 <= d) == 0 {
		goto f
	}
	h = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) - 234187180623265792
	goto c
e:
	return math.Float64frombits(uint64(0xfff0000000000000))
f:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
}
func Fn27874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ak, o, al, D, E, p, F, am, G, H, an, I, J, K, L int32
	var k, ao, q, f, u, g, v, N, r, ap, O, s, l, P, Q, aq int32
	var R, j, ar, d, h, S, T, U, V, i, t, w, W, b, x, y int32
	var X, Y, Z, as, aa, z, ab, ac, ad, A, at, ae, af, ag, au, ah int32
	var n, c, av, ai, aw, aj, B, e int32
	_ = av
	C = 0
	ak = m.G0
	o = ak - 16
	m.G0 = o
	if l1 != 0 {
		goto k
	}
l:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	e = D
a:
	m.G0 = o + 16
	return e
m:
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch p - 63 {
	case 0:
		goto n
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27:
		i = l0
		t = p
		w = C
		goto i
	case 28:
		goto o
	case 29:
		goto p
	default:
	}
	if p == 42 {
		e = -5
		goto a
	}
	i = l0
	t = p
	w = C
i:
	if 0 <= base.I32_extend8_s(t) {
		B = t
		goto g
	}
	W = 0
	b = o + 12
	if i == W {
		goto q
	}
	if l1 == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	y = base.I32_extend8_s(x)
	if 0 <= y {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, _consts[163]))
	if X != 0 {
		goto s
	}
	Y = 25709480
	*(*int32)(unsafe.Add(a, _consts[163])) = Y
	Z = Y
t:
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if as == 0 {
		goto u
	}
	aa = x - 194
	if 50 < uint32(aa) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[164])))
	if uint32(l1) <= 3 {
		goto v
	}
w:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	ad = int32(uint32(ac) >> 3)
	if 7 < uint32(ad-16|(ad+z>>26)) {
		goto b
	}
	A = ac - 128 | z<<6
	if 0 <= A {
		goto x
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	ae = at - 128
	if 63 < uint32(ae) {
		goto b
	}
	af = A << 6
	ag = ae | af
	if 0 <= af {
		goto y
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	ah = au - 128
	if 63 < uint32(ah) {
		goto b
	}
	if b == 0 {
		n = 4
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ah | ag<<6
	c = 4
c:
	av = base.B2i32(c < 0)
	if c < 0 {
		goto z
	}
	ai = c + w
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	aw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if c < 0 {
		goto B
	}
	aj = aw
C:
	e = aj
	goto a
k:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if al != 0 {
		goto m
	}
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = 91
	goto a
g:
	e = B & 255
	goto a
n:
	e = -4
	goto a
o:
	if l1 != 1 {
		goto D
	}
	k = E
E:
	if uint32(k) < uint32(l1) {
		goto F
	}
	q = k
G:
	if uint32(l1) <= uint32(q) {
		h = q
		goto f
	}
	f = q
H:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	if u == 0 {
		h = f
		goto f
	}
	if u == 93 {
		h = f
		goto f
	}
	g = f + 1
	if uint32(l1) <= uint32(g) {
		d = g
		goto d
	}
	if u != 91 {
		d = g
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	if v == 0 {
		d = g
		goto d
	}
	N = v - 46
	if 15 < uint32(N) {
		d = g
		goto d
	}
	if int32(1)<<(uint(N)%32)&36865 == 0 {
		d = g
		goto d
	}
	r = f + 2
	if uint32(r) < uint32(l1) {
		goto I
	}
	s = r
J:
	if uint32(l1) <= uint32(s) {
		j = s
		goto h
	}
	l = s
K:
	P = l0 + l
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == 0 {
		j = l
		goto h
	}
	if Q == 93 {
		goto L
	}
M:
	R = l + 1
	if l1 != R {
		l = R
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = 91
	goto a
p:
	F = 92
	if l3&2 != 0 {
		B = F
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if am == 0 {
		B = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	G = 1
	H = l0 + G
	an = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	i = H
	t = an
	w = G
	goto i
D:
	I = 2
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if J == 33 {
		goto N
	}
	K = 1
O:
	if J == 94 {
		goto P
	}
	L = K
Q:
	k = L
	goto E
N:
	K = I
	goto O
P:
	L = I
	goto Q
F:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+k))))
	q = k + base.B2i32(ao == 93)
	goto G
f:
	if l1 == h {
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+h))))
	if S != 0 {
		goto R
	}
	T = 91
S:
	U = 1
	if S != 0 {
		goto T
	}
	V = U
U:
	*(*int32)(unsafe.Add(a, uint32(l2))) = V
	e = T
	goto a
V:
	h = d
	goto f
d:
	if uint32(d) < uint32(l1) {
		f = d
		goto H
	}
	goto V
I:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r))))
	if ap != 0 {
		goto W
	}
	O = r
X:
	s = O
	goto J
W:
	O = f + 3
	goto X
h:
	if l1 == j {
		goto j
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+j))))
	if ar == 0 {
		h = j
		goto f
	}
	d = j + 1
	goto d
L:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(P-1))))
	if aq == v {
		j = l
		goto h
	}
	goto M
R:
	T = -3
	goto S
T:
	V = h + U
	goto U
q:
	c = 0
	goto c
e:
	c = n
	goto c
b:
	*(*int32)(unsafe.Add(a, _consts[12])) = 25
	n = -1
	goto e
r:
	if b != 0 {
		goto Y
	}
Z:
	c = base.B2i32(y != 0)
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	goto Z
s:
	Z = X
	goto t
u:
	if b == 0 {
		n = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y & 57343
	c = 1
	goto c
v:
	ab = 6
	if z<<(uint(l1*ab-ab)%32) < 0 {
		goto b
	}
	goto w
x:
	if b == 0 {
		n = 2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	c = 2
	goto c
y:
	if b == 0 {
		n = 3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	c = 3
	goto c
z:
	ai = W
	goto A
B:
	aj = -2
	goto C
}
