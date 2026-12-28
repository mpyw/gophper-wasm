//go:build !arm64 && !amd64

package p114

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p113"
	"unsafe"
)

func Fn744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, R, S, T, q, U, V, c, W, X, r, s, Y, Z, aa, e int32
	var ab, t, u, ac, ad, ae, f, af, v, b, ag, w, x, ah, ai, aj int32
	var g, ak, y, z, al, am, an, h, ao, ap, A, B, aq, ar, as, i int32
	var at, C, D, au, av, aw, j, ax, ay, E, F, az, aA, aB, k, aC int32
	var G, H, aD, aE, aF, l, aG, I, J, d, aH, K, L, aI, aJ, aK int32
	var n, aL, N, O, aM, aN, aO, o, aP, P, Q, aQ, aR, aS, aT, aU int32
	var aV int32
	p = l0 + -64
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0-60)))
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	if T != 0 {
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	U = Fn11538(m, l0, l1, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return U
b:
	c = 25637248
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	if X == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if r != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0-40)))
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if u == ac {
		goto k
	}
	f = u
l:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = af + 16
c:
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if v != 0 {
		goto m
	}
n:
	J = *(*int32)(unsafe.Add(a, uint32(l0-60)))
	if J != 0 {
		goto o
	}
p:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aQ - Q) >> 4
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aR != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	if aT != 0 {
		goto d
	}
	return 0
a:
	return 0
i:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if s == Y {
		goto q
	}
	e = s
r:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ab + 16
	goto j
q:
	Fn11217(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	e = aa
	goto r
k:
	Fn11217(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	f = ae
	goto l
m:
	b = v
s:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ag == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w != 0 {
		goto t
	}
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	if z == al {
		goto v
	}
	h = z
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ao + 16
e:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ap == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A != 0 {
		goto x
	}
y:
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	if D == au {
		goto z
	}
	j = D
A:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ax + 16
f:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ay == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if E != 0 {
		goto B
	}
C:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	if H == aD {
		goto D
	}
	l = H
E:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aG + 16
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		b = I
		goto s
	}
	goto n
t:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if x == ah {
		goto F
	}
	g = x
G:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ak + 16
	goto u
F:
	Fn11217(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	g = aj
	goto G
v:
	Fn11217(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	h = an
	goto w
x:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	if B == aq {
		goto H
	}
	i = B
I:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = at + 16
	goto y
H:
	Fn11217(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	i = as
	goto I
z:
	Fn11217(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	j = aw
	goto A
B:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	if F == az {
		goto J
	}
	k = F
K:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aC + 16
	goto C
J:
	Fn11217(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	k = aB
	goto K
D:
	Fn11217(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	l = aF
	goto E
o:
	d = J
L:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aH == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if K != 0 {
		goto M
	}
N:
	N = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if N == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	if O == aM {
		goto O
	}
	o = O
P:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aP + 16
h:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != 0 {
		d = P
		goto L
	}
	goto p
M:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	if L == aI {
		goto Q
	}
	n = L
R:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aL + 16
	goto N
Q:
	Fn11217(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	n = aK
	goto R
O:
	Fn11217(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	o = aO
	goto P
d:
	aU = Fn11536(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	return aU
}
func Fn1329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, c, af, ag, ah, ai, F, aj, ak, al, b, l, r, G, am, an int32
	var ao, ap, H, aq, ar, as, at, I, J, au, av, aw, ax, u, ay, az int32
	var aA, n, aB, K, aC, aD, aE, aF, aG, aH, L, aI, aJ, aK, d, N int32
	var aL, v, O, P, aM, s, aN, Q, aO, aP, w, x, aQ, f, h, aR int32
	var aS, aT, o, aU, aV, j, aW, R, S, T, U, aX, aY, aZ, y, a0 int32
	var V, a1, t, a2, W, a3, a4, z, A, a5, X, B, a6, a7, a8, a9 int32
	var Y, ba, bb, bc, p, bd, be, Z, bf, C, bg, bh, D, E, bi, g int32
	var i, bj, bk, bl, q, bm, bn, k, bo, aa, ab, ac, ad, bp, bq, br int32
	var e int32
	var bs, bt, bu int64
	_ = aO
	ae = m.G0
	c = ae - 32
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag == 13 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	y = Fn12704(m, 725, c+8, 9164328, 32)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if y != 0 {
		goto n
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != 0 {
		goto p
	}
q:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	bg = *(*int32)(unsafe.Add(a, _consts[3]))
	if bg != 0 {
		e = C
		goto c
	}
	Fn1200(m, 12, 8922090, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	e = C
c:
	m.G0 = c + 32
	return e
m:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 723
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 724
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	F = c + 8
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	switch aj - 1 {
	case 0:
		goto r
	default:
	case 8, 10, 12:
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if w != 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[4]))
	e = aZ
	goto c
e:
	aL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	v = 0
	O = *(*int32)(unsafe.Add(a, uint32(aL)+60))
	if O == v {
		s = v
		goto g
	}
	P = Fn11325(m, O, base.I32_rotl(l1, int32(29)))
	a = m.M
	if P == 0 {
		s = v
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(P)))
	s = aM
g:
	if s != 0 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = aN
u:
	aO = Fn1325(m, F, Q, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto f
r:
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	al = Fn1352(m, l1, ak)
	a = m.M
	if al == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = Fn27955(m, b)
	a = m.M
	switch l - 2 {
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
	default:
	}
d:
	N = 0
C:
	if N != 0 {
		goto f
	}
	goto e
a:
	N = d
	goto C
h:
	d = 1
	goto a
A:
	bu = *(*int64)(unsafe.Add(a, uint32(b)))
	if bu != 28268948331128674 {
		goto d
	}
	goto h
B:
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	bt = *(*int64)(unsafe.Add(a, uint32(b)))
	if bs|(bt^8389765641417220450) != 0 {
		goto d
	}
	goto h
z:
	L = 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b+3)))
	if aI^1920298867|(aJ^6644594) == 0 {
		d = L
		goto a
	}
	aK = Fn27942(m, b, 8687335, l+1)
	a = m.M
	if aK == 0 {
		d = L
		goto a
	}
	goto d
y:
	n = 1
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	K = b + 4
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if aB^1700949349|(aC^100) == 0 {
		d = n
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if aD^1970302569|(aE^116) == 0 {
		d = n
		goto a
	}
	aF = Fn27942(m, b, 8724017, l+1)
	a = m.M
	if aF == 0 {
		d = n
		goto a
	}
	aG = Fn27942(m, b, 8822255, l+1)
	a = m.M
	if aG == 0 {
		d = n
		goto a
	}
	aH = Fn27942(m, b, 8699761, l+1)
	a = m.M
	if aH != 0 {
		goto d
	}
	d = n
	goto a
w:
	u = 1
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	if ay == 7106403 {
		d = u
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az == 6778217 {
		d = u
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if aA != 7496311 {
		goto d
	}
	d = u
	goto a
v:
	I = 1
	J = b + 2
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if au|(av^29282) == 0 {
		d = I
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if aw|(ax^29288) != 0 {
		goto d
	}
	d = I
	goto a
x:
	r = 1
	G = b + 4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if am|(an^1634038369) == 0 {
		d = r
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao|(ap^1702060386) == 0 {
		d = r
		goto a
	}
	H = b + 4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq|(ar^1802398060) == 0 {
		d = r
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if as|(at^1635018093) != 0 {
		goto d
	}
	d = r
	goto a
t:
	Q = s
	goto u
b:
	return 0
s:
	x = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(w+aQ)+16)) = uint8(x)
	f = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if f == x {
		e = x
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(aR) <= uint32(h) {
		goto D
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aS&64 != 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if aT != 1 {
		goto i
	}
	o = Fn9490(m, f, 1, h, 24)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aV & -513
	e = o
	goto c
D:
	e = f
	goto c
i:
	j = Fn9485(m, h&-8+24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(h) < uint32(R) {
		goto E
	}
	S = R
F:
	T = S + 1
	if T != 0 {
		goto G
	}
H:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aX&64 != 0 {
		e = j
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aY - 1
	e = j
	goto c
E:
	S = h
	goto F
G:
	U = 16
	base.MemoryCopy(m, j+U, f+U, T)
	goto H
I:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D != 0 {
		goto J
	}
	br = *(*int32)(unsafe.Add(a, _consts[4]))
	e = br
	goto c
n:
	V = Fn12180(m, 9164328)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	t = Fn12606(m, 725, 0, c+8, V)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	if t != 0 {
		goto K
	}
	Y = -1
L:
	ba = Fn12719(m, y)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	Fn12184(m, V)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if 0 <= ba|Y {
		goto I
	}
	goto o
K:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if W == 0 {
		goto M
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	z = W
N:
	A = Fn1616(m, y, t, z, 0, 1, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if X == 0 {
		B = A
		goto j
	}
	if A == 0 {
		z = X
		goto N
	}
	B = A
j:
	a6 = Fn12597(m, t)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = Fn12596(m, t)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	Y = a6 | B | a8
	goto L
M:
	B = 0
	goto j
p:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bd&64 != 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = be - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto k
	}
	Fn9438(m, p)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto q
J:
	E = 0
	bi = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*uint8)(unsafe.Add(a, uint32(D+bi)+16)) = uint8(E)
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == E {
		e = E
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(bj) <= uint32(i) {
		goto O
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bk&64 != 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if bl != 1 {
		goto l
	}
	q = Fn9490(m, g, 1, i, 24)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	bn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bn & -513
	e = q
	goto c
O:
	e = g
	goto c
l:
	k = Fn9485(m, i&-8+24)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(i) < uint32(aa) {
		goto P
	}
	ab = aa
Q:
	ac = ab + 1
	if ac != 0 {
		goto R
	}
S:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bp&64 != 0 {
		e = k
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bq - 1
	e = k
	goto c
P:
	ab = i
	goto Q
R:
	ad = 16
	base.MemoryCopy(m, k+ad, g+ad, ac)
	goto S
}
func Fn1359(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, f, am, O, c, h, v, i, P, w, x, y, Q, an, R, j int32
	var ao, ap, b, aq, p, ar, as, at, S, au, T, av, aw, ax, ay, U int32
	var az, aA, aB, aC, aD, V, q, z, W, k, aE, aF, aG, aH, aI, aJ int32
	var d, aK, r, aL, aM, aN, X, aO, aP, aQ, aR, Y, aS, aT, Z, aa int32
	var A, s, g, B, l, ab, C, D, E, ac, aU, ad, n, aV, t, ae int32
	var F, G, H, I, J, af, aW, ag, o, aX, aY, e, aZ, u, a0, a1 int32
	var a2, ah, a3, a4, a5, a6, ai, a7, a8, aj, ak int32
	var K, L, N int64
	_ = aF
	al = m.G0
	f = al - 16
	m.G0 = f
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if am != 1 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if O != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aE == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	d = m.T0[aJ].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	r = Fn11304(m, l0, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if aM == 1 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	X = aN + 1
n:
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	L = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 18
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = Fn12622(m, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aQ
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if Y != 0 {
		goto o
	}
	Z = 0
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if aa == 0 {
		goto g
	}
	A = l1 + 48
	s = aa
q:
	g = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if g == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	if B == l {
		goto b
	}
	if B&1 != 0 {
		goto r
	}
	ab = B
s:
	if ab == 0 {
		goto t
	}
	t = g
u:
	ae = A
v:
	F = *(*int32)(unsafe.Add(a, uint32(ae)))
	if F == 0 {
		goto w
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if G == H {
		goto x
	}
	if G == 0 {
		goto y
	}
	if H == 0 {
		goto z
	}
	I = G
	J = H
A:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if af != aW {
		goto B
	}
	ag = 1
	if af != 0 {
		I = I + ag
		J = J + ag
		goto A
	}
	o = 1
c:
	if o == 0 {
		ae = F
		goto v
	}
b:
	ak = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if ak != 0 {
		s = ak
		goto q
	}
g:
	m.G0 = f + 16
	return
j:
	c = O
C:
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	if v == i {
		goto i
	}
	if v&1 != 0 {
		goto D
	}
	P = v
E:
	if P != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if w == i {
		goto F
	}
	if w == 0 {
		goto G
	}
	if i == 0 {
		goto H
	}
	x = w
	y = i
I:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if Q != an {
		goto J
	}
	R = 1
	if Q != 0 {
		x = x + R
		y = y + R
		goto I
	}
	j = 1
e:
	if j == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ao != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
i:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	b = m.T0[ap].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	p = Fn11304(m, l0, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if as == 1 {
		goto K
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	S = at + 1
L:
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	au = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	T = Fn398(m, c, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aw != 0 {
		goto M
	}
	ax = Fn12622(m, T)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	U = ax
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if aA != 0 {
		goto O
	}
	V = 0
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if z != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = q
R:
	if q == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = z
d:
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if W != 0 {
		c = W
		goto C
	}
	goto k
D:
	P = 0
	goto E
F:
	j = 1
	goto e
G:
	j = 0
	goto e
H:
	j = 0
	goto e
J:
	j = 0
	goto e
a:
	return
K:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 4
	S = 1
	goto L
M:
	U = T
	goto N
O:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = Fn12622(m, aB)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	V = aC
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = q
	goto R
l:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	aF = Fn11299(m, l0, l1|1, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn12479(m, l1, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aH
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
	X = 1
	goto n
o:
	aS = Fn12622(m, Y)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Z = aS
	goto p
w:
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	e = m.T0[aY].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	u = Fn11304(m, l0, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if a1 == 1 {
		goto S
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = a2 + 1
T:
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	N = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = N
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 18
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	a5 = Fn12622(m, a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a5
	ai = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ai != 0 {
		goto U
	}
	aj = 0
V:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	goto b
W:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l
	goto b
r:
	ab = 0
	goto s
t:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if C == l {
		goto X
	}
	if C == 0 {
		goto Y
	}
	if l == 0 {
		goto Z
	}
	D = C
	E = l
aa:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ac != aU {
		goto ab
	}
	ad = 1
	if ac != 0 {
		D = D + ad
		E = E + ad
		goto aa
	}
	n = 1
f:
	if n != 0 {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)+36))
	t = aV
	goto u
X:
	n = 1
	goto f
Y:
	n = 0
	goto f
Z:
	n = 0
	goto f
ab:
	n = 0
	goto f
x:
	o = 1
	goto c
y:
	o = 0
	goto c
z:
	o = 0
	goto c
B:
	o = 0
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 4
	ah = 1
	goto T
U:
	a7 = Fn12622(m, ai)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aj = a7
	goto V
}
func Fn1857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, aq, K, ar, j, as, k, c, at, au, l, av, L, aw, x, y int32
	var N, O, P, n, Q, o, R, S, z, ax, ay, az, d, A, aA, B int32
	var p, aB, T, aC, C, D, U, V, W, q, X, r, Y, aD, Z, aE int32
	var aF, aG, E, aH, aa, ab, ac, aI, aJ, s, ad, e, aK, g, aL, aM int32
	var ae, aN, aO, aP, aQ, aR, t, aS, af, ag, ah, aT, aU, u, F, G int32
	var ai, aV, aW, b, aX, aj, aY, aZ, v, H, a0, a1, a2, ak, al, am int32
	var an, f, ao, h, i, a3, a4, a5, a6, a7, a8, a9, ba, ap, bb, I int32
	var w, bc, bd, be, bf int32
	J = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aq != 2 {
		goto j
	}
	k = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 8 {
		goto k
	}
	z = c
l:
	if z == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn9525(m, 3, 1, ay+16, 0, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return
j:
	K = 2
	Fn9524(m, K, K)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = 0
	Fn9525(m, 1, j, j, j, j)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		return
	}
a:
	return
b:
	ad = 8
	e = *(*int32)(unsafe.Add(a, uint32(s-ad)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(aK-ad)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if aL == 0 {
		w = -1
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if aM != 0 {
		w = -2
		goto c
	}
	ae = -3
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aN != aO {
		I = ae
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aP != aQ {
		I = ae
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aR <= 0 {
		w = -4
		goto c
	}
	t = Fn9497(m, 5120)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	af = 0
	base.MemoryFill(m, t, af, int32(5120))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ag <= af {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ah <= 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	u = J
n:
	F = aU
	G = aT
	ai = ah
o:
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+u))))
	b = t + aW*20
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aX + aj
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	v = *(*int32)(unsafe.Add(a, uint32(aZ+u<<2)))
	H = 255
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + int32(uint32(v)>>16)&H
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0 + int32(uint32(v)>>8)&H
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1 + v&H
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2 + int32(uint32(v)>>24)&127
	ak = 4
	al = ai - aj
	if al != 0 {
		F = F + ak
		G = G + ak
		ai = al
		goto o
	}
	am = u + 1
	if am != ag {
		u = am
		goto n
	}
g:
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < an {
		goto p
	}
q:
	Fn9438(m, t)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	I = 0
f:
	w = I
c:
	switch w + 4 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	s = aJ
	goto b
h:
	if E == 0 {
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aa = 0
	ab = aH + 16
	ac = 3
x:
	Fn9525(m, ac, 2, ab, aa, A)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return
y:
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	E = aG
	goto h
z:
	Z = l0 - -64
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aE == 8 {
		goto v
	}
	Fn9525(m, 9, 2, 0, 18, Z)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return
i:
	A = l0 - -64
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aA != 8 {
		E = d
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if d == 0 {
		s = B
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if p == d {
		s = B
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aB&1 != 0 {
		goto A
	}
	W = p
B:
	q = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(q == d)
	if q == d {
		r = X
		goto d
	}
	if q != 0 {
		W = q
		goto B
	}
	r = X
d:
	Y = r
C:
	if Y == 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	s = aD
	goto b
k:
	if c == 0 {
		goto z
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if l == c {
		d = c
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if av&1 != 0 {
		goto D
	}
	P = l
E:
	n = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = base.B2i32(n == c)
	if n == c {
		o = Q
		goto e
	}
	if n != 0 {
		P = n
		goto E
	}
	o = Q
e:
	R = o
F:
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if R != 0 {
		d = S
		goto i
	}
	z = S
	goto l
D:
	L = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if L == 0 {
		goto G
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+288))
	x = aw
	y = L - 1
H:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	O = base.B2i32(N == c)
	if N == c {
		o = O
		goto e
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto H
	}
	o = O
	goto e
G:
	R = 0
	goto F
m:
	Fn9525(m, 9, 1, 0, 18, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	return
A:
	T = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if T == 0 {
		goto I
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)+288))
	C = aC
	D = T - 1
J:
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	V = base.B2i32(U == d)
	if U == d {
		r = V
		goto d
	}
	if D != 0 {
		C = C + 4
		D = D - 1
		goto J
	}
	r = V
	goto d
I:
	Y = 0
	goto C
w:
	aa = 18
	ab = J
	ac = 9
	goto x
r:
	Fn9533(m, 2, 8593478, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	return
s:
	Fn9533(m, 2, 9247910, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	return
t:
	Fn9533(m, 2, 8786409, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	return
u:
	Fn9533(m, 1, 8593529, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	return
p:
	f = t
	ao = an
	h = e + 6200
K:
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < i {
		goto L
	}
M:
	ap = ao - 1
	if ap != 0 {
		f = f + 20
		ao = ap
		h = h + 4
		goto K
	}
	goto q
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	a4 = base.I32_div_u_s(a3, i)
	*(*int32)(unsafe.Add(a, uint32(h-6184))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	a6 = base.I32_div_u_s(a5, i)
	*(*int32)(unsafe.Add(a, uint32(h-5160))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	a8 = base.I32_div_u_s(a7, i)
	*(*int32)(unsafe.Add(a, uint32(h-4136))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ba = base.I32_div_u_s(a9, i)
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	goto M
}
func Fn1914(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, G, ad, l, ae, n, c, af, ag, o, ah, H, ai, u, v, I int32
	var J, K, p, L, q, N, aj, w, ak, al, am, x, an, ao, ap, y int32
	var aq, ar, as, at, au, av, aw, ax, b, ay, O, az, P, z, d, e int32
	var r, aA, aB, aC, aD, aE, aF, Q, aG, aH, aI, aJ, aK, j, k, A int32
	var R, S, T, U, aL, B, V, W, X, f, Y, aM, Z, aN, aa, aO int32
	var ab int32
	var aP, C, s, aQ, D, t, g, h, aR, E, aS, aT, i, aU, F, aV float64
	var aW float64
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != 3 {
		goto h
	}
	n = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if af == 8 {
		goto i
	}
	w = c
j:
	if w == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Fn9525(m, 3, 1, al+16, 0, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	return
h:
	G = 3
	Fn9524(m, G, G)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = 0
	Fn9525(m, 1, l, l, l, l)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		return
	}
a:
	return
c:
	x = l0 - -64
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if an == 5 {
		goto l
	}
	C = Fn9551(m, x, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if base.F64_eq(C, C) != 0 {
		s = C
		goto e
	}
	Fn9525(m, 9, 2, 0, 20, x)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
i:
	if c == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if o == c {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ah&1 != 0 {
		goto m
	}
	K = o
n:
	p = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(p == c)
	if p == c {
		q = L
		goto d
	}
	if p != 0 {
		K = p
		goto n
	}
	q = L
d:
	N = q
o:
	if N != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	w = aj
	goto j
m:
	H = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if H == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+288))
	u = ai
	v = H - 1
q:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	J = base.B2i32(I == c)
	if I == c {
		q = J
		goto d
	}
	if v != 0 {
		u = u + 4
		v = v - 1
		goto q
	}
	q = J
	goto d
p:
	N = 0
	goto o
k:
	Fn9525(m, 9, 1, 0, 18, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return
e:
	y = l0 + 80
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aq == 5 {
		goto r
	}
	D = Fn9551(m, y, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if base.F64_eq(D, D) != 0 {
		t = D
		goto f
	}
	Fn9525(m, 9, 3, 0, 20, y)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	return
l:
	aP = *(*float64)(unsafe.Add(a, uint32(x)))
	s = aP
	goto e
f:
	if base.F64_le(s, float64(0)) != 0 {
		goto s
	}
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(s)<<1) {
		goto t
	}
	if base.F64_le(t, float64(0)) != 0 {
		goto u
	}
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(t)<<1) {
		goto v
	}
	g = base.F64_div(s, t)
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	b = *(*int32)(unsafe.Add(a, uint32(ax-8)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if ay != 0 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < X {
		goto x
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
r:
	aQ = *(*float64)(unsafe.Add(a, uint32(y)))
	t = aQ
	goto f
s:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return
t:
	Fn9533(m, 2, 8787181, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
u:
	Fn9533(m, 3, 9211844, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return
v:
	Fn9533(m, 3, 8787181, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < O {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
y:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = O
	z = az
	d = 0
A:
	if 0 < z {
		goto B
	}
	B = P
	V = z
C:
	W = d + 1
	if W < B {
		P = B
		z = V
		d = W
		goto A
	}
	goto z
B:
	e = 0
D:
	r = 0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if d < aA {
		j = r
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if aB < d {
		j = r
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if e < aC {
		j = r
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if aD < e {
		j = r
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if aE != 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+d<<2)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+e))))
	j = aK
b:
	k = j
F:
	A = 255
	h = float64(255)
	aR = Fn27848(m, base.F64_div(base.F64_convert_i32_u(k&A), h), g)
	a = m.M
	E = float64(0.5)
	R = 16
	aS = Fn27848(m, base.F64_div(base.F64_convert_i32_u(int32(uint32(k)>>(uint(R)%32))&A), h), g)
	a = m.M
	S = 8
	aT = Fn27848(m, base.F64_div(base.F64_convert_i32_u(int32(uint32(k)>>(uint(S)%32))&A), h), g)
	a = m.M
	Fn2115(m, b, e, d, k&2130706432+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aR, h), E))+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aS, h), E))<<(uint(R)%32)+base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aT, h), E))<<(uint(S)%32))
	a = m.M
	T = e + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T < U {
		e = T
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = aL
	V = U
	goto C
E:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	Q = 2
	aG = *(*int32)(unsafe.Add(a, uint32(aF+d<<(uint(Q)%32))))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+e<<(uint(Q)%32))))
	k = aH
	goto F
x:
	f = b + 2064
	Y = 0
G:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	i = float64(255)
	aU = Fn27848(m, base.F64_div(base.F64_convert_i32_s(aM), i), g)
	a = m.M
	F = float64(0.5)
	*(*int32)(unsafe.Add(a, uint32(f))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aU, i), F))
	Z = f - 2048
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	aV = Fn27848(m, base.F64_div(base.F64_convert_i32_s(aN), i), g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aV, i), F))
	aa = f - 1024
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	aW = Fn27848(m, base.F64_div(base.F64_convert_i32_s(aO), i), g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa))) = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(aW, i), F))
	ab = Y + 1
	if ab < X {
		f = f + 4
		Y = ab
		goto G
	}
	goto g
	goto g
}
func Fn2101(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, aN, b, aO, aP, aQ, aR, G, d, H, W, X, v, Y, Z, j int32
	var aa, I, ab, f, aS, k, ac, aT, aU, aV, aW, ad, aX, aY, aZ, w int32
	var ae, x, a0, a1, af, p, ag, a2, a3, a4, a5, l, n, y, J, a6 int32
	var a7, a8, a9, ah, ai, ba, aj, K, bb, ak, bc, al, am, bd, be, bf int32
	var bg, an, bh, bi, bj, bk, o, L, ao, bl, ap, aq, bm, z, A, B int32
	var C, bn, bo, ar, as, D, E, c, bp, N, at, bq, q, O, P, br int32
	var au, av, r, aw, s, bs, t, Q, R, bt, ax, ay, u, az, S, i int32
	var aA, aB, F, aC, aD, bu, aE, bv, aF, bw, aG, bx, aH, by, bz, bA int32
	var T, U, bB, V, bC, aI, aJ, bD, aK, aL, aM, g, bE, bF, h int32
	_ = aY
	e = 0
	aN = m.G0
	b = aN - 624
	m.G0 = b
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e <= aO {
		goto k
	}
	Fn27906(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3 & -33
g:
	a4 = Fn27893(m, b+368, 255, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		h = e
		goto b
	}
	l = e
	n = e
	y = e
	J = e
l:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+622)) = uint8(a6)
	a7 = Fn27955(m, b+368)
	a = m.M
	if a7 == 254 {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 112
	a8 = Fn27919(m, b+368, 8954480, b+80)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 2 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 112
	am = 128
	bd = Fn27919(m, b+368, 8389206, b - -64)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 1 {
		o = am
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 112
	bf = Fn27919(m, b+368, 8389234, b+48)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf == 1 {
		o = am
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 112
	an = 32768
	bh = Fn27919(m, b+368, 8389157, b+32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 1 {
		o = an
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 112
	bj = Fn27919(m, b+368, 8389186, b+16)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 1 {
		o = an
		goto d
	}
	if y != 0 {
		o = y
		goto d
	}
	z = l
	A = n
	B = 0
	C = J
h:
	bn = Fn27893(m, b+368, 255, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		l = z
		n = A
		y = B
		J = C
		goto l
	}
	ar = z
	as = A
	D = B
	E = C
n:
	if E == 0 {
		h = e
		goto b
	}
	if D == 0 {
		h = e
		goto b
	}
	c = Fn2106(m, as, ar)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if c == 0 {
		h = e
		goto b
	}
	N = 255
	at = 0
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	if bq == at {
		goto o
	}
p:
	s = 0
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	if bs == s {
		goto q
	}
r:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(b)+102)) = uint8(S)
	i = 8787358
	if E <= S {
		g = i
		goto c
	}
	aA = 0
	aB = aA
	F = aA
	aC = e
i:
	aD = Fn27892(m, l0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if aD == -1 {
		g = i
		goto c
	}
	if aD != 120 {
		goto i
	}
	aE = Fn27892(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if aE == -1 {
		g = i
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(aE)
	aF = Fn27892(m, l0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if aF == -1 {
		g = i
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+101)) = uint8(aF)
	if base.B2i32(D != 32768) == 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	bz = Fn27919(m, b+100, 8422325, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 1 {
		goto u
	}
	T = 1
	U = aB
v:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn2115(m, c, U, F, base.B2i32(bB&T != 0))
	a = m.M
	V = U + 1
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if V == bC {
		goto j
	}
	aI = T << 1
	if aI <= D {
		T = aI
		U = V
		goto v
	}
	aK = V
	aL = F
w:
	aM = aC + 1
	if aM != E {
		aB = aK
		F = aL
		aC = aM
		goto i
	}
	g = i
c:
	Fn2103(m, g, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn2108(m, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	h = e
b:
	m.G0 = b + 624
	return h
k:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aQ = 25709512
	aR = *(*int32)(unsafe.Add(a, _consts[15]))
	if aR != aQ {
		goto x
	}
y:
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	if aP&-1073741825 == G {
		x = 0
		goto f
	}
	d = l0 + 68
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H != 0 {
		goto z
	}
	W = G
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	X = 1
	if H == 0 {
		x = X
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = G | 1073741824
	if v != 0 {
		goto B
	}
	Z = Y
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if v == 0 {
		x = X
		goto f
	}
	j = v
D:
	if j&1073741824 == 0 {
		goto E
	}
	f = j
F:
	aS = m.G0
	k = aS - 16
	m.G0 = k
	ac = -100
G:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT != f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV != f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW != f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	ad = ac + 4
	if ad != 0 {
		ac = ad
		goto G
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX != f {
		goto e
	}
H:
	aY = Fn27966(m, d, f, 0)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aZ == f {
		goto H
	}
e:
	m.G0 = k + 16
I:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != 0 {
		goto J
	}
	ae = Y
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if w != 0 {
		j = w
		goto D
	}
	x = 1
f:
	Fn27906(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a1 & -33
	if x == 0 {
		goto g
	}
	af = l0 + 68
L:
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	if p != p {
		goto M
	}
	ag = 0
N:
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if p != p {
		goto L
	}
	goto g
x:
	Fn27768(m)
	a = m.M
	goto y
z:
	W = H
	goto A
B:
	Z = v
	goto C
E:
	aa = j | 1073741824
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == I {
		goto O
	}
	ab = I
P:
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if j != I {
		goto I
	}
	f = aa
	goto F
O:
	ab = aa
	goto P
J:
	ae = w
	goto K
a:
	return 0
M:
	ag = p
	goto N
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ai = b + 112
	ba = Fn27955(m, ai)
	a = m.M
	aj = Fn27943(m, ai, 95, ba+1)
	a = m.M
	if aj != 0 {
		goto Q
	}
	K = b + 112
R:
	bb = Fn27948(m, 8737465, K)
	a = m.M
	if bb != 0 {
		goto S
	}
	ak = ah
T:
	bc = Fn27948(m, 8478678, K)
	a = m.M
	if bc != 0 {
		goto U
	}
	al = ah
V:
	z = al
	A = ak
	B = y
	C = J
	goto h
Q:
	K = aj + 1
	goto R
S:
	ak = n
	goto T
U:
	al = l
	goto V
d:
	L = int32(uint32(n+7)>>3) * l
	if L == 0 {
		h = e
		goto b
	}
	ao = b + 112
	bl = Fn27955(m, ao)
	a = m.M
	ap = Fn27943(m, ao, 95, bl+1)
	a = m.M
	if ap != 0 {
		goto W
	}
	aq = b + 112
X:
	bm = Fn27948(m, 9006022, aq)
	a = m.M
	if bm == 0 {
		ar = l
		as = n
		D = o
		E = L
		goto n
	}
	z = l
	A = n
	B = o
	C = L
	goto h
W:
	aq = ap + 1
	goto X
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < q {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 1
	av = q
aa:
	r = c + av<<2
	*(*int32)(unsafe.Add(a, uint32(r+1040))) = N
	*(*int32)(unsafe.Add(a, uint32(r+16))) = N
	*(*int32)(unsafe.Add(a, uint32(r+2064))) = N
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[17]))) = aw
	*(*int32)(unsafe.Add(a, uint32(r+3088))) = aw
ab:
	goto p
Y:
	O = c + 3088
	P = at
ac:
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if br != 0 {
		goto ad
	}
	au = P + 1
	if q != au {
		O = O + 4
		P = au
		goto ac
	}
	if q == 256 {
		goto ab
	}
	goto Z
ad:
	av = P
	goto aa
q:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < t {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + 1
	ay = t
ag:
	u = c + ay<<2
	*(*int32)(unsafe.Add(a, uint32(u+1040))) = s
	*(*int32)(unsafe.Add(a, uint32(u+16))) = s
	*(*int32)(unsafe.Add(a, uint32(u+2064))) = s
	az = 0
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17]))) = az
	*(*int32)(unsafe.Add(a, uint32(u+3088))) = az
ah:
	goto r
ae:
	Q = c + 3088
	R = s
ai:
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bt != 0 {
		goto aj
	}
	ax = R + 1
	if t != ax {
		Q = Q + 4
		R = ax
		goto ai
	}
	if t == 256 {
		goto ah
	}
	goto af
aj:
	ay = R
	goto ag
s:
	aG = Fn27892(m, l0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aG == -1 {
		g = i
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+102)) = uint8(aG)
	aH = Fn27892(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if aH == -1 {
		g = i
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+103)) = uint8(aH)
	goto t
u:
	g = 9077753
	goto c
j:
	aJ = F + 1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aJ != bD {
		aK = 0
		aL = aJ
		goto w
	}
	h = c
	goto b
	goto j
}
func Fn2181(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, q, r, c, s, d, t, u, v, N, w, O, P, Q, h int32
	var x, R, S, i, T, U, y, z, l, A, j, B, n, V, k, o int32
	var W, X, p, C, D, Y, e, E, f, F, Z, G, H, aa, I, ab int32
	var J, ac, ad, K, ae, g, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG int32
	var aH int64
	L = m.G0
	b = L - 16
	m.G0 = b
	aH = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	q = 118
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = int32(uint32(r)>>3) & 127
	if uint32(c) < uint32(q) {
		goto b
	}
	s = 246
c:
	d = s - c
	t = 3
	u = d << (uint(t) % 32)
	v = u + r
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = v
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = N + int32(uint32(d)>>29) + base.B2i32(uint32(v) < uint32(u))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+170)))
	O = int32(uint32(w) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+168)))
	Q = P<<(uint(t)%32)&56 | w<<6 | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(Q)
	h = 128 - c
	if uint32(h) <= uint32(d) {
		goto d
	}
	l = 0
	A = c
e:
	j = l1 + 40
	B = d - l
	if B != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = n + 80
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = V + base.B2i32(4294967215 < uint32(n))
	k = int32(uint32(n)>>3) & 127
	if 118 <= uint32(k) {
		goto h
	}
	p = 0
	C = k
i:
	D = 10 - p
	if D != 0 {
		goto j
	}
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = 31
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	F = 992
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Y + (e&E | f&F)
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = 65011712
	H = -67108864
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = Z + int32(uint32(e&G|f&H)>>21)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = 2031616
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aa + int32(uint32(e&I|f&G)>>16)
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = 64512
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ab + int32(uint32(e&J|f&I)>>10)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac + int32(uint32(e&F|f&J)>>5)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = ad + base.I32_rotl(e&H|f&E, int32(6))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 8
	af = int32(uint32(ae) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(af)
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = int32(uint32(aj) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(ak)
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = int32(uint32(ao) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(ap)
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = int32(uint32(at) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(au)
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = int32(uint32(ay) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(az)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aE = int32(uint32(aD) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(aE)
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(aG)
	base.MemoryFill(m, l1, int32(0), int32(176))
	m.G0 = b + 16
	return
b:
	s = q
	goto c
d:
	x = l1 + 40
	if h != 0 {
		goto l
	}
m:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[R].(func(*base.Module, int32, int32))(m, l1, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if uint32(c^255) < uint32(d) {
		goto n
	}
	z = h
o:
	l = z
	A = 0
	goto e
l:
	base.MemoryCopy(m, x+c, int32(20764544), h)
	goto m
a:
	return
n:
	i = h
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[T].(func(*base.Module, int32, int32))(m, l1, i+20764544)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = i + 128
	if uint32(i+255) < uint32(d) {
		i = y
		goto p
	}
	z = y
	goto o
f:
	base.MemoryCopy(m, A+j, l+20764544, B)
	goto g
h:
	o = 128 - k
	if o != 0 {
		goto q
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	m.T0[W].(func(*base.Module, int32, int32))(m, l1, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	p = o
	C = 0
	goto i
q:
	base.MemoryCopy(m, k+j, b+6, o)
	goto r
j:
	base.MemoryCopy(m, C+j, b+6+p, D)
	goto k
}
func Fn2288(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, E, d, e, F, G, h, r, H, s, I, J, K, t, u, i int32
	var L, N, f, O, P, v, Q, R, g, S, T, w, U, c, j, x int32
	var V, y, W, X, z, Y, k, A, B, Z, C, aa, D int32
	var b, l, ab, p, n, o int64
	q = 0
	E = m.G0
	d = E - 48
	m.G0 = d
	base.MemoryFill(m, l0, q, int32(576))
	if l1 == q {
		goto c
	}
	e = Fn11250(m, l1, 8933146, 4)
	a = m.M
	if e != 0 {
		goto g
	}
	u = Fn11250(m, l1, 8483519, 6)
	a = m.M
	if u == 0 {
		goto c
	}
	i = u
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if L == 10 {
		goto i
	}
	f = i
j:
	if e != 0 {
		goto k
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if P != 6 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if S&64 != 0 {
		c = g
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
	c = g
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) <= 135 {
		goto n
	}
	if 257 <= uint32(j) {
		goto o
	}
	k = j
p:
	A = l0 + 576
	if k != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	C = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	if B&128 != 0 {
		goto s
	}
	Fn9438(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	D = k + -64
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = int32(uint32(D) >> 3)
b:
	m.G0 = d + 48
	return
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 20809728
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int64)(unsafe.Add(a, uint32(l0)+536)) = 549755813904
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F == 10 {
		goto t
	}
	h = e
u:
	r = Fn11250(m, l1, 8483519, 6)
	a = m.M
	if r != 0 {
		i = r
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if H != 4 {
		goto v
	}
w:
	b = int64(*(*int32)(unsafe.Add(a, uint32(h))))
	if l0 != 0 {
		goto x
	}
y:
	goto b
t:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	h = G + 8
	goto u
v:
	s = 0
	Fn8924(m, s, 8192, 8916075, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J != 4 {
		goto c
	}
	goto w
a:
	return
x:
	if b == 0 {
		goto z
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	if ab == b {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = 9097354517224871855 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = b + 2883454493032893253
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = -3588858202114426737 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = b - 242834301215959509
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = -7032137544937171245 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = b + 5321830579834785047
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = -1485321483350670907 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = b - 4329134394285701654
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = 7238261902898274248 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b + 3556072174620004746
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 2111919702937427193 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = b + 4554437623014685352
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = -2833645246901970632 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = b + 5690594596133299313
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = -6688317018830679928 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b - 3818837453329782724
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 5487137525590930912 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = b - 8204357891075471176
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = 2410270004345854594 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b + 8711581037947681227
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 2262974939099578482 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b - 2623469361688619810
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 2066345149520216444 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b - 4734510112055689544
C:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 1
	t = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+536)) = 549755813904
	goto y
z:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	t = 20809728
	goto D
A:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if K == 0 {
		goto C
	}
	goto B
i:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	f = N + 8
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 9185626
	Fn11869(m, 0, 8655963, d+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
E:
	w = Fn11641(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	c = w
	goto f
l:
	v = 0
	Fn8924(m, v, 8192, 8535180, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if R != 6 {
		goto E
	}
	goto m
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto e
	}
	if x&128 != 0 {
		goto F
	}
	Fn9438(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 136
	*(*int32)(unsafe.Add(a, uint32(d))) = 9185626
	Fn11869(m, 0, 8914072, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
F:
	Fn27978(m, c)
	a = m.M
	goto e
o:
	z = 256
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 9185626
	Fn8924(m, 0, 2, 8933211, d+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = z
	goto p
q:
	base.MemoryCopy(m, A, c+16, k)
	goto r
s:
	Fn27978(m, c)
	a = m.M
	goto d
}
func Fn2294(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, E, d, e, F, G, h, r, H, s, I, J, K, t, u, i int32
	var L, N, f, O, P, v, Q, R, g, S, T, w, U, c, j, x int32
	var V, y, W, X, z, Y, k, A, B, Z, C, aa, D int32
	var b, l, ab, p, n, o int64
	q = 0
	E = m.G0
	d = E - 48
	m.G0 = d
	base.MemoryFill(m, l0, q, int32(576))
	if l1 == q {
		goto c
	}
	e = Fn11250(m, l1, 8933146, 4)
	a = m.M
	if e != 0 {
		goto g
	}
	u = Fn11250(m, l1, 8483519, 6)
	a = m.M
	if u == 0 {
		goto c
	}
	i = u
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if L == 10 {
		goto i
	}
	f = i
j:
	if e != 0 {
		goto k
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if P != 6 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if S&64 != 0 {
		c = g
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
	c = g
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j) <= 135 {
		goto n
	}
	if 257 <= uint32(j) {
		goto o
	}
	k = j
p:
	A = l0 + 576
	if k != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	C = Z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto d
	}
	if B&128 != 0 {
		goto s
	}
	Fn9438(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = A
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	D = k + -64
	*(*int32)(unsafe.Add(a, uint32(l0)+540)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = int32(uint32(D) >> 3)
b:
	m.G0 = d + 48
	return
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = 20809728
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int64)(unsafe.Add(a, uint32(l0)+536)) = 549755813904
	goto b
g:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if F == 10 {
		goto t
	}
	h = e
u:
	r = Fn11250(m, l1, 8483519, 6)
	a = m.M
	if r != 0 {
		i = r
		goto h
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if H != 4 {
		goto v
	}
w:
	b = int64(*(*int32)(unsafe.Add(a, uint32(h))))
	if l0 != 0 {
		goto x
	}
y:
	goto b
t:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	h = G + 8
	goto u
v:
	s = 0
	Fn8924(m, s, 8192, 8916075, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if J != 4 {
		goto c
	}
	goto w
a:
	return
x:
	if b == 0 {
		goto z
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+544))
	if ab == b {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = 9097354517224871855 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = b + 2883454493032893253
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = -3588858202114426737 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = b - 242834301215959509
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = -7032137544937171245 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = b + 5321830579834785047
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = -1485321483350670907 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = b - 4329134394285701654
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = 7238261902898274248 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b + 3556072174620004746
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 2111919702937427193 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = b + 4554437623014685352
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = -2833645246901970632 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = b + 5690594596133299313
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = -6688317018830679928 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b - 3818837453329782724
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 5487137525590930912 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = b - 8204357891075471176
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = 2410270004345854594 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b + 8711581037947681227
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = 2262974939099578482 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b - 2623469361688619810
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 2066345149520216444 - b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b - 4734510112055689544
C:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = 1
	t = 0
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+560)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+536)) = 549755813904
	goto y
z:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+520)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+512)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+544)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 2870177450012600261
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 2246822519
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = -8796714831421723037
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 1609587929392839161
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = -4417276706812531889
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -7046029288634856825
	*(*int64)(unsafe.Add(a, uint32(l0))) = 3266489917
	t = 20809728
	goto D
A:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if K == 0 {
		goto C
	}
	goto B
i:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	f = N + 8
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 9162507
	Fn11869(m, 0, 8655963, d+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
E:
	w = Fn11641(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	c = w
	goto f
l:
	v = 0
	Fn8924(m, v, 8192, 8535180, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if R != 6 {
		goto E
	}
	goto m
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x&64 != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	y = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto e
	}
	if x&128 != 0 {
		goto F
	}
	Fn9438(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 136
	*(*int32)(unsafe.Add(a, uint32(d))) = 9162507
	Fn11869(m, 0, 8914072, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
F:
	Fn27978(m, c)
	a = m.M
	goto e
o:
	z = 256
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 9162507
	Fn8924(m, 0, 2, 8933211, d+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	k = z
	goto p
q:
	base.MemoryCopy(m, A, c+16, k)
	goto r
s:
	Fn27978(m, c)
	a = m.M
	goto d
}
func Fn3422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, y, z, k, l, A, f, X, B, Y, C, n, D, E, o int32
	var p, F, g, Z, G, aa, H, q, I, J, r, s, K, h, ab, L int32
	var ac, N, t, O, ad, ae, af, ag, d, P, Q, ah, ai, aj, ak, u int32
	var al, am, an, R, ao, ap, v, aq, ar, c, as, S, w, x, T, i int32
	var at, j, au, av, aw, ax, U, b, ay int32
	var e int64
	V = m.G0
	m.G0 = V - 32
	W = m.G0
	if W < 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch y - 45 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16:
		goto f
	case 15:
		goto g
	case 17:
		goto h
	default:
	}
	if y == 0 {
		goto i
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2567
	U = l1
j:
	b = U
a:
	ay = m.G0
	m.G0 = ay + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
i:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if ad == 1 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(S) < uint32(w+3) {
		goto m
	}
	j = w
n:
	au = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(au)
	av = int32(*(*uint16)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j + 3
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, aw, l1, 45)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2567
	b = l1 + 1
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(J) < uint32(r+1) {
		goto r
	}
	N = 62
	t = r
s:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2554
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = t + O
	b = l1 + O
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(E) < uint32(o+1) {
		goto t
	}
	H = 60
	q = o
u:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2569
	I = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = q + I
	b = l1 + I
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(z) < uint32(k+1) {
		goto v
	}
	C = 45
	n = k
w:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(C)
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = n + D
	b = l1 + D
	goto a
v:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = z - l + 4097
	f = Fn3530(m, l, A)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if f == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f + A
	B = f + (k - l)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = B
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	C = Y
	n = B
	goto w
b:
	return 0
t:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = E - p + 4097
	g = Fn3530(m, p, F)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	if g == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g + F
	G = g + (o - p)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = G
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	H = aa
	q = G
	goto u
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = J - s + 4097
	h = Fn3530(m, s, K)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	if h == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h + K
	L = h + (r - s)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = L
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	N = ac
	t = L
	goto s
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, ae, af, 15)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ah
	if Q == P {
		c = d
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ai&16 == 0 {
		goto x
	}
	u = d
y:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(u)+44)))
	if al&1 != 0 {
		goto z
	}
	R = u
A:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, l0, R, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	if v != 0 {
		c = v
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ar != 0 {
		U = l2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	b = l2
	goto a
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = as
	b = l2
	goto a
x:
	Fn3365(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = ak
	goto y
z:
	Fn3366(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = an
	goto A
m:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	T = S - x + 4099
	i = Fn3530(m, x, T)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = i + T
	j = i + (w - x)
	goto n
}
func Fn3461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, i, v, q, w, r, f, x, y, c, g, z, A, B, C, b int32
	var D, E, F, G, d, H, I, J, K, j, s, k, e, L, N, t int32
	var u, O, P, Q, l, n, R, S, T, U, h, o, V, W, X, Y int32
	var Z int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	q = i + v
	if uint32(p) < uint32(q+4) {
		goto h
	}
	c = q
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if g == 0 {
		goto j
	}
	if 1114111 < uint32(g) {
		goto k
	}
	if g&2095104 == 55296 {
		goto l
	}
	if uint32(g-64976) <= 31 {
		goto m
	}
	b = g
n:
	if b <= 589821 {
		goto o
	}
	if b <= 851965 {
		goto p
	}
	if b <= 983037 {
		goto q
	}
	if uint32(b-983038) < 2 {
		goto a
	}
	if uint32(b-1114110) < 2 {
		goto a
	}
	if 1 < uint32(b-1048574) {
		d = b
		goto b
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn3114(m, D, E, 35)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = G
b:
	if uint32(d) <= 31 {
		goto r
	}
	if 32 < uint32(d-127) {
		j = d
		goto s
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn3114(m, H, I, 7)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j = K
s:
	if 159 < uint32(j) {
		e = j
		goto g
	}
	s = j
t:
	k = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = k
	if 127 < uint32(k) {
		e = k
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
	h = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h + c
	return l1
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = p - i + 4100
	f = Fn3530(m, i, r)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if f == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f + r
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f + (w - i)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	c = f + y
	goto i
c:
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn3114(m, V, W, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(Y)
	Z = int32(*(*uint16)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c + 3
	return l1
j:
	o = 38
	goto e
k:
	o = 5
	goto e
l:
	o = 39
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn3114(m, z, A, 35)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b = C
	goto n
o:
	if b <= 327677 {
		goto v
	}
	if b <= 458749 {
		goto w
	}
	if uint32(b-458750) < 2 {
		goto a
	}
	if uint32(b-524286) < 2 {
		goto a
	}
	d = b
	goto b
v:
	if b <= 196605 {
		goto x
	}
	if uint32(b-196606) < 2 {
		goto a
	}
	if uint32(b-262142) < 2 {
		goto a
	}
	d = b
	goto b
x:
	if uint32(b-65534) < 2 {
		goto a
	}
	if uint32(b-131070) < 2 {
		goto a
	}
	d = b
	goto b
w:
	if uint32(b-327678) < 2 {
		goto a
	}
	if uint32(b-393214) < 2 {
		goto a
	}
	d = b
	goto b
p:
	if b <= 720893 {
		goto y
	}
	if uint32(b-720894) < 2 {
		goto a
	}
	if uint32(b-786430) < 2 {
		goto a
	}
	d = b
	goto b
y:
	if uint32(b-589822) < 2 {
		goto a
	}
	if uint32(b-655358) < 2 {
		goto a
	}
	d = b
	goto b
q:
	if uint32(b-851966) < 2 {
		goto a
	}
	if uint32(b-917502) < 2 {
		goto a
	}
	d = b
	goto b
g:
	if uint32(e) <= 2047 {
		goto z
	}
	if uint32(e) <= 65535 {
		goto A
	}
	if 2097151 < uint32(e) {
		h = 0
		goto d
	}
	l = 63
	n = 128
	R = e&l | n
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(R)
	S = int32(uint32(e)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(S)
	T = int32(uint32(e)>>6)&l | n
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(T)
	U = int32(uint32(e)>>12)&l | n
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(U)
	h = 4
	goto d
r:
	if 12 < uint32(d) {
		goto f
	}
	if int32(1)<<(uint(d)%32)&5632 == 0 {
		goto f
	}
	s = d
	goto t
z:
	L = e&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(L)
	N = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	h = 2
	goto d
A:
	t = 63
	u = 128
	O = e&t | u
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(O)
	P = int32(uint32(e)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(P)
	Q = int32(uint32(e)>>6)&t | u
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(Q)
	h = 3
	goto d
}
func Fn3776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, j, s, e, d, k, t, g, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, l, K, h, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, f, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, n, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, c, aD, i, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, o, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, b, p, aY int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto k
	}
	if uint32(l0) <= 1119 {
		e = l0<<1 + 22085152
		goto e
	}
	if l0 == 8254 {
		k = 126
		goto l
	}
	if uint32(l0+-8192) <= 4351 {
		e = l0<<1 + 22071008
		goto e
	}
	if uint32(l0-19968) <= 20991 {
		e = l0<<1 + 22056160
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	if l0 < j {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[22]))
	if s <= l0 {
		goto f
	}
	e = (l0-j)<<1 + 22138080
e:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if d != 0 {
		goto m
	}
f:
	if 65292 < l0 {
		goto n
	}
	if l0 == 0 {
		goto o
	}
	if l0 != 165 {
		goto p
	}
	k = 92
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if t<<8 != 1024 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1024
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, k, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if 0 <= I {
		goto d
	}
g:
	b = -1
b:
	p = b
s:
	aY = m.G0
	m.G0 = aY + 32
	return p
k:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = 0
	goto s
c:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if aD<<8 != 512 {
		goto t
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	o = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, int32(uint32(c)>>8)&127, aQ)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS < 0 {
		b = o
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c&127, aU)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW < 0 {
		b = o
		goto b
	}
	goto d
u:
	c = 8514
	goto c
i:
	aB = Fn3927(m, l0, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 <= aB {
		goto d
	}
	goto g
p:
	if l0 == 8741 {
		goto u
	}
	goto i
v:
	if uint32(d) <= 32895 {
		c = d
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if ac<<8 != 768 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 768
	n = -1
	at = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, int32(uint32(d)>>8)&127, at)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av < 0 {
		b = n
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d&127, ax)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az < 0 {
		b = n
		goto b
	}
	goto d
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if K != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, l, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 <= aa {
		goto d
	}
	goto g
m:
	if 127 < uint32(d) {
		goto v
	}
	l = d
	goto j
n:
	switch l0 - 65504 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	if l0 != 65293 {
		goto D
	}
	c = 8541
	goto c
o:
	l = l0
	goto j
q:
	g = -1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, 27, u)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		b = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, 40, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 0 {
		b = g
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, 74, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 0 {
		b = g
		goto b
	}
	goto r
a:
	return 0
C:
	c = 8780
	goto c
B:
	c = 8562
	goto c
A:
	c = 8561
	goto c
D:
	if l0 == 65340 {
		c = 8512
		goto c
	}
	goto i
y:
	h = -1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, 27, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		b = h
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, 40, Q)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S < 0 {
		b = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = m.T0[V].(func(*base.Module, int32, int32) int32)(m, 66, U)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		b = h
		goto b
	}
	goto z
w:
	f = -1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, 27, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		b = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, 36, ah)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj < 0 {
		b = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, 40, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		b = f
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, 68, ap)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 0 {
		b = f
		goto b
	}
	goto x
t:
	i = -1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, 27, aE)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG < 0 {
		b = i
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, 36, aI)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		b = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, 66, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO < 0 {
		b = i
		goto b
	}
	goto h
	goto h
}
func Fn3868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aH, aa, ab, h, p, ac, K, ad, L, N, O, ae, af, s, ag, B int32
	var j, t, C, ah, ai, aj, i, q, ak, P, al, Q, R, aI, am, u int32
	var an, D, k, v, E, ao, F, r, f, S, ap, aq, w, ar, as, at int32
	var T, au, U, V, aJ, av, x, aw, G, l, y, H, ax, ay, g, n int32
	var az, aA, aB, W, aC, X, Y, Z, aD, aE, z, aF, I, o, A, J int32
	var aG, c, b, d, e int32
	aH = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch aH - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(r) < 4 {
		goto f
	}
	f = F + 4
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = 8
	aq = int32(uint32((S^base.I32_rotr(S, int32(16)))&-16711936)>>(uint(ap)%32)) ^ base.I32_rotr(S, ap)
	if aq != 65279 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	ay = r - 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ay
	g = f
	n = ay
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	az = 0
	aA = base.B2i32(l3 != az)
	aB = n & -4
	W = g + aB
	if l3 == az {
		goto k
	}
	if aB == 0 {
		o = l2
		A = g
		J = aA
		goto b
	}
	aC = l2 + l3<<2
	X = l2
	Y = g
l:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aD = 8
	*(*int32)(unsafe.Add(a, uint32(X))) = int32(uint32((Z^base.I32_rotr(Z, int32(16)))&-16711936)>>(uint(aD)%32)) ^ base.I32_rotr(Z, aD)
	aE = 4
	z = X + aE
	aF = base.B2i32(uint32(z) < uint32(aC))
	I = Y + aE
	if uint32(W) <= uint32(I) {
		o = z
		A = I
		J = aF
		goto b
	}
	if uint32(z) < uint32(aC) {
		X = z
		Y = I
		goto l
	}
	o = z
	A = I
	J = aF
b:
	if A != W {
		c = o
		b = A
		d = g
		e = n
		goto a
	}
	aG = 0
	if J&base.B2i32(n&3 != aG) == aG {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = -1
	c = o + 4
	b = g + n
	d = g
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + e - b
	return (c - l2) >> 2
h:
	ai = 0
	aj = base.B2i32(l3 != ai)
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = q & -4
	P = i + ak
	if l3 == ai {
		goto n
	}
	if ak == 0 {
		k = l2
		v = i
		E = aj
		goto c
	}
	al = l2 + l3<<2
	Q = l2
	R = i
o:
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aI
	am = 4
	u = Q + am
	an = base.B2i32(uint32(u) < uint32(al))
	D = R + am
	if uint32(P) <= uint32(D) {
		k = u
		v = D
		E = an
		goto c
	}
	if uint32(u) < uint32(al) {
		Q = u
		R = D
		goto o
	}
	k = u
	v = D
	E = an
c:
	if v != P {
		c = k
		b = v
		d = i
		e = q
		goto a
	}
	ao = 0
	if E&base.B2i32(q&3 != ao) == ao {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = -1
	c = k + 4
	b = i + q
	d = i
	e = q
	goto a
g:
	aa = 0
	ab = base.B2i32(l3 != aa)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = p & -4
	K = h + ac
	if l3 == aa {
		goto q
	}
	if ac == 0 {
		j = l2
		t = h
		C = ab
		goto d
	}
	ad = l2 + l3<<2
	L = l2
	N = h
r:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	ae = 8
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(uint32((O^base.I32_rotr(O, int32(16)))&-16711936)>>(uint(ae)%32)) ^ base.I32_rotr(O, ae)
	af = 4
	s = L + af
	ag = base.B2i32(uint32(s) < uint32(ad))
	B = N + af
	if uint32(K) <= uint32(B) {
		j = s
		t = B
		C = ag
		goto d
	}
	if uint32(s) < uint32(ad) {
		L = s
		N = B
		goto r
	}
	j = s
	t = B
	C = ag
d:
	if t != K {
		c = j
		b = t
		d = h
		e = p
		goto a
	}
	ah = 0
	if C&base.B2i32(p&3 != ah) == ah {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	c = j + 4
	b = h + p
	d = h
	e = p
	goto a
q:
	j = l2
	t = h
	C = ab
	goto d
s:
	c = j
	b = K
	d = h
	e = p
	goto a
n:
	k = l2
	v = i
	E = aj
	goto c
p:
	c = k
	b = P
	d = i
	e = q
	goto a
f:
	g = F
	n = r
	goto j
i:
	if aq != -131072 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	w = r - 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	ar = 0
	as = base.B2i32(l3 != ar)
	at = w & -4
	T = f + at
	if l3 == ar {
		goto t
	}
	if at == 0 {
		l = l2
		y = f
		H = as
		goto e
	}
	au = l2 + l3<<2
	U = l2
	V = f
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aJ
	av = 4
	x = U + av
	aw = base.B2i32(uint32(x) < uint32(au))
	G = V + av
	if uint32(T) <= uint32(G) {
		l = x
		y = G
		H = aw
		goto e
	}
	if uint32(x) < uint32(au) {
		U = x
		V = G
		goto u
	}
	l = x
	y = G
	H = aw
e:
	if y != T {
		c = l
		b = y
		d = f
		e = w
		goto a
	}
	ax = 0
	if H&base.B2i32(r&3 != ax) == ax {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = -1
	c = l + 4
	b = r + F
	d = f
	e = w
	goto a
t:
	l = l2
	y = f
	H = as
	goto e
v:
	c = l
	b = T
	d = f
	e = w
	goto a
k:
	o = l2
	A = g
	J = aA
	goto b
m:
	c = o
	b = W
	d = g
	e = n
	goto a
}
func Fn4346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, e, c, y, j, b, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, p, h, O, q, P, Q, R, r, s, S, T, U int32
	var V, W, t, X, f, g, Y, Z, aa, ab, l, ac, n, ad, ae, d int32
	var af, ag, ah, ai, i, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, k, u, ax, ay, az, aA, aB, aC, aD, v, aE, aF, aG int32
	var aH, aI, w, x, aJ, aK, aL, aM, aN, aO, aP int32
	o = 0
	e = m.G0
	c = e + -64
	m.G0 = c
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(j-8)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(e+-32))) = e + -20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e + -4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e + -8
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e + -9
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e + -16
	A = Fn9560(m, z, 9226322, e+-48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+60))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto j
	}
	K = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(K)
	L = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	s = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if S == s {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if T != 0 {
		goto d
	}
	t = 8503529
m:
	Fn11869(m, s, t, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = c - -64
	return
a:
	return
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 16
	Fn11869(m, 0, 8893807, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	Fn9538(m, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
k:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	q = O - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	if q == p {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Q&-1008 != 0 {
		goto e
	}
	Fn11207(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto l
n:
	Fn11591(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
o:
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Y&64 == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(f-12))) = g
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aa&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(f-8))) = g
	l = f - 24
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+38)))
	*(*int32)(unsafe.Add(a, uint32(f-52))) = ac
	n = f - 20
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+60))
	d = f - 88
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, ae, d, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto t
	}
	aN = Fn27948(m, b+32, 9209722)
	a = m.M
	if aN != 0 {
		goto u
	}
f:
	Fn11796(m, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	U = Fn9569(m, l1, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	if W != 0 {
		goto b
	}
	t = 8512906
	goto m
p:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
	goto q
r:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ab + 1
	goto s
t:
	i = f - 80
	aj = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	if al == 0 {
		goto v
	}
w:
	ar = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	av = m.T0[au].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto c
	}
	k = f - 74
	u = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if u&1 != 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	if ay&8 == 0 {
		goto x
	}
	aA = Fn4357(m, d)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aD = aC | 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aD)
	if aA == 0 {
		goto c
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if aE == 7 {
		goto y
	}
	Fn4333(m, d, l1, v, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ - 1
	aK = Fn27948(m, i, 9209722)
	a = m.M
	if aK == x {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn4327(m, aL, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)+56))
	an = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ap = Fn4384(m, d, am, 2, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto c
	}
	goto w
x:
	az = u | 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(az)
	goto h
y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4333(m, d, l1, v, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
u:
	Fn4327(m, b, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, e, b, I, f, J, c, am, p, an, j, ao, q, ap, K, L int32
	var r, N, s, aq, t, ar, as, O, at, P, Q, R, au, k, av, aw int32
	var l, u, S, v, ax, w, ay, az, T, aA, U, V, W, aB, g, aC int32
	var d, aD, aE, X, Y, n, aF, x, aG, Z, aa, y, aH, z, aI, A int32
	var aJ, aK, aL, h, ab, aM, ac, B, aN, aO, aP, ad, aQ, ae, af, aR int32
	var o, aS, aT, C, aU, D, aV, E, aW, aX, aY, i, ag, aZ, ah, F int32
	var G, a0, a1, a2, ai, a3, aj, ak, a4, H int32
	_, _, _, _, _, _ = ar, ay, aJ, aO, aW, a1
	al = m.G0
	e = al - 32
	m.G0 = e
	b = l2 + 16
	I = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f = Fn27941(m, b, 46, I)
	a = m.M
	J = f - b
	if f != 0 {
		goto g
	}
	c = I
h:
	if uint32(c) < 3 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if am != 34 {
		goto b
	}
	p = c - 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+p))))
	if an != 34 {
		goto b
	}
	j = 1
i:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j+b))))
	if ao == 34 {
		goto j
	}
	K = j
k:
	L = K + 1
	if uint32(L) < uint32(p) {
		j = L
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto l
	}
	t = c
m:
	ar = Fn11736(m, l0, t, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = t
	Q = O
	R = at
n:
	if c != 0 {
		goto o
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = P
	if f != 0 {
		goto e
	}
d:
	H = 0
f:
	m.G0 = e + 32
	return H
e:
	g = f + 1
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	d = aC + (J ^ -1)
	if uint32(d) < 3 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aD != 34 {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	if aE != 34 {
		goto c
	}
	X = 1
	Y = d - X
	n = X
q:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(n+g))))
	if aF == 34 {
		goto r
	}
	Z = n
s:
	aa = Z + 1
	if uint32(aa) < uint32(Y) {
		n = aa
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = aH + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(aI) {
		h = z
		ab = y
		goto u
	}
	A = z
v:
	aJ = Fn11736(m, l0, A, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = A
	ab = aL
u:
	aM = 46
	*(*uint8)(unsafe.Add(a, uint32(h+ab+15))) = uint8(aM)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = h
	B = h + d
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aN) <= uint32(B) {
		goto w
	}
	ae = h
	af = ac
x:
	if d != 0 {
		goto y
	}
z:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = B
	goto d
b:
	k = Fn27131(m, l1, b, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if k == 0 {
		goto A
	}
	l = Fn27955(m, k)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto B
	}
	w = l
C:
	ay = Fn11736(m, l0, w, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = w
	V = T
	W = aA
D:
	if l != 0 {
		goto E
	}
F:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = U
	Fn27978(m, k)
	a = m.M
	if f == 0 {
		goto d
	}
	goto e
g:
	c = J
	goto h
j:
	q = j + 1
	if q == p {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q+b))))
	if ap != 34 {
		goto b
	}
	K = q
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = N + c
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(aq) {
		P = s
		Q = r
		R = N
		goto n
	}
	t = s
	goto m
a:
	return 0
o:
	base.MemoryCopy(m, Q+R+16, b, c)
	goto p
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	Fn8924(m, 0, 8, 9268338, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	H = -1
	goto f
B:
	S = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = S + l
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(v) < uint32(ax) {
		U = v
		V = u
		W = S
		goto D
	}
	w = v
	goto C
E:
	base.MemoryCopy(m, V+W+16, k, l)
	goto F
c:
	o = Fn27131(m, l1, g, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if o == 0 {
		goto G
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == 0 {
		goto H
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = aU + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(aV) {
		i = D
		ag = C
		goto I
	}
	E = D
J:
	aW = Fn11736(m, l0, E, 0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = E
	ag = aY
I:
	aZ = 46
	*(*uint8)(unsafe.Add(a, uint32(i+ag+15))) = uint8(aZ)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = i
	F = Fn27955(m, o)
	a = m.M
	G = F + i
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(a0) <= uint32(G) {
		goto K
	}
	aj = ah
	ak = i
L:
	if F != 0 {
		goto M
	}
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = G
	Fn27978(m, o)
	a = m.M
	goto d
r:
	x = n + 1
	if x == Y {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(x+g))))
	if aG != 34 {
		goto c
	}
	Z = x
	goto s
t:
	A = 1
	goto v
w:
	aO = Fn11736(m, l0, B, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = aQ
	af = ad
	goto x
y:
	base.MemoryCopy(m, ae+af+16, g, d)
	goto z
G:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l2
	Fn8924(m, 0, 8, 9268338, e+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	H = -1
	goto f
H:
	E = 1
	goto J
K:
	a1 = Fn11736(m, l0, G, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = ai
	ak = a3
	goto L
M:
	base.MemoryCopy(m, aj+ak+16, o, F)
	goto N
}
func Fn4886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var y, ao, b, ap, I, J, aq, K, z, ar, as, at, L, A, B, h int32
	var f, C, au, av, aw, c, e, ax, N, O, P, ay, Q, R, az, aA int32
	var S, T, U, r, s, aB, V, W, p, D, aC, aD, aE, aF, aG, X int32
	var Y, t, Z, aa, ab, k, l, aH, ac, ad, aI, i, aJ, aK, ae, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, n, aT, af, u, aU, aV, aW, aX, E int32
	var ag, ah, g, aY, aZ, a0, q, o, a1, F, ai, G, aj, a2, H, a3 int32
	var ak, a4, al, a5, a6, a7, a8, a9, ba, bb, am, bc, bd, be, bf, bg int32
	var bh, d, v, an, bi, bj, j int32
	var w, x, bk, bl, bm, bn int64
	_, _, _, _, _, _ = aB, aL, aR, a3, a9, bc
	y = 0
	ao = m.G0
	b = ao - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l1
	if l2 != 0 {
		goto o
	}
	I = y
p:
	J = l0 + 16
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = 0
	z = Fn4877(m, J, aq, K, K, l5)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	if z == 0 {
		j = y
		goto c
	}
	as = Fn4878(m, b+60, l0, l1, l2, l3, l4, l5, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == -1 {
		j = y
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L != 0 {
		j = L
		goto c
	}
	A = b + 108
	B = b + 104
	h = b + 56
	f = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	switch C - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
g:
	c = f
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(e) <= 91 {
		goto s
	}
	if 236 < uint32(e) {
		goto t
	}
	if 193 < uint32(e) {
		goto u
	}
	if e == 92 {
		goto v
	}
	if base.I32_extend8_s(e) < 0 {
		goto b
	}
h:
	c = c + 1
	goto d
o:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	I = base.B2i32(ap == 47)
	goto p
a:
	return 0
c:
	m.G0 = b + 128
	return j
e:
	if 2 <= uint32(i) {
		goto w
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z)+229)))
	if aN&1 == 0 {
		goto k
	}
	aO = Fn4880(m, b+52)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != -1 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	aR = Fn11843(m, l5, 4096, 8840385, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	j = 0
	goto c
r:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if av != 46 {
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aw != 46 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 8870195
	i = 3
	goto e
q:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if au != 46 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 8870167
	i = 4
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8601491
	i = 7
	goto e
b:
	goto x
l:
	ad = ac + c
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ad)+1)))
	if -64 <= aI {
		goto b
	}
	c = ad + 2
	goto d
i:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if -64 <= aH {
		goto b
	}
	ac = 2
	goto l
j:
	ac = 1
	goto l
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	i = k
	goto e
y:
	X = 4
	Y = 8870167
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if t == 0 {
		k = X
		l = Y
		goto f
	}
	if uint32(t) < 46 {
		c = p
		goto d
	}
	if t != 46 {
		goto z
	}
	Z = 3
	aa = 8870195
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if ab == 47 {
		k = Z
		l = aa
		goto f
	}
	if ab != 0 {
		c = p
		goto d
	}
	k = Z
	l = aa
	goto f
A:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= aG {
		goto b
	}
	goto i
B:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 48 <= uint32((aF+112)&255) {
		goto b
	}
	goto i
C:
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -96 <= aE {
		goto b
	}
	goto j
m:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= aD {
		goto b
	}
	goto j
D:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -64 <= aC {
		goto b
	}
	c = c + 2
	goto d
E:
	p = c + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(D) < 46 {
		c = p
		goto d
	}
	if D == 46 {
		goto y
	}
	if 48 <= uint32(D) {
		c = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 8739445
	i = 2
	goto e
F:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aA == 47 {
		goto G
	}
	r = f
	s = C
H:
	aB = base.B2i32(r^-1+(c+1) == s)
	if r^-1+(c+1) == s {
		goto I
	}
	V = 8601491
J:
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if r^-1+(c+1) == s {
		goto K
	}
	W = 7
L:
	i = W
	goto e
t:
	if uint32(e) <= 240 {
		goto M
	}
	if uint32(e) < 244 {
		goto A
	}
	Q = 7
	R = 8601491
	if e != 244 {
		k = Q
		l = R
		goto f
	}
	az = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if -112 <= az {
		k = Q
		l = R
		goto f
	}
	goto i
u:
	if uint32(e) < 224 {
		goto D
	}
	if e != 224 {
		goto m
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ay&224 != 160 {
		goto b
	}
	goto j
s:
	if uint32(e) <= 41 {
		goto N
	}
	if uint32(e) <= 47 {
		goto O
	}
	if e != 63 {
		goto h
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ax == 47 {
		goto P
	}
	O = f
Q:
	*(*int32)(unsafe.Add(a, uint32(B))) = O ^ -1 + (c + 1)
	P = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	i = P
	goto e
N:
	if uint32(e) <= 12 {
		goto R
	}
	if uint32(e) < 26 {
		goto b
	}
	goto h
R:
	if e == 0 {
		goto F
	}
	goto b
O:
	switch e - 42 {
	case 0:
		k = 6
		l = 8619935
		goto f
	default:
		goto h
	case 5:
		goto E
	}
P:
	N = f + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = N
	O = N
	goto Q
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8739434
	i = 5
	goto e
M:
	switch e - 237 {
	case 0:
		goto C
	default:
		goto m
	case 3:
		goto B
	}
G:
	S = 1
	T = C - S
	*(*int32)(unsafe.Add(a, uint32(B))) = T
	U = f + S
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	r = U
	s = T
	goto H
I:
	V = 0
	goto J
K:
	W = 1
	goto L
z:
	if 48 <= uint32(t) {
		c = p
		goto d
	}
	k = X
	l = Y
	goto f
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	ae = 0
	aL = Fn11843(m, l5, ae, 8563898, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	j = ae
	goto c
k:
	n = Fn9459(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(af)
	u = Fn9183(m, af)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if u == 0 {
		goto S
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if base.B2i32(E != 0)&I != 0 {
		goto T
	}
	ah = E
U:
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4887(m, g, aY, ah)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = Fn9485(m, q&-8+24)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	F = o + 16
	if q != 0 {
		goto V
	}
W:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(q+F))) = uint8(ai)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(g)+228)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = Fn11283(m, g+36, o, b+112)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if aj != 0 {
		goto X
	}
	a9 = Fn9230(m, u, 3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	am = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + am
	bc = Fn11843(m, l5, 0, 9275246, b+am)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn9438(m, n)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn9438(m, o)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	j = 0
	goto c
S:
	aV = Fn9494(m, 8831182)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aV
	Fn9438(m, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	j = 0
	goto c
T:
	ag = E - 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = ag
	goto U
V:
	base.MemoryCopy(m, F, a0, q)
	goto W
n:
	*(*int32)(unsafe.Add(a, uint32(aj))) = d
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = v
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l6
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	bk = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bm
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = x
	an = 1
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = an
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = v
	*(*uint16)(unsafe.Add(a, uint32(d)+106)) = uint16(a5)
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	*(*uint8)(unsafe.Add(a, uint32(d)+105)) = uint8(bi)
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+97)) = bn
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = x
	bj = *(*int32)(unsafe.Add(a, uint32(g)+176))
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = bj + an
	j = n
	goto c
Y:
	bg = Fn9467(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	d = bg
	goto n
X:
	if l4 == 2 {
		goto Z
	}
	H = 438
aa:
	a3 = base.B2i32(l4 == 2)
	if l4 == 2 {
		goto ab
	}
	ak = 48
ac:
	a4 = G << 25 >> 31 & ak
	if l4 == 2 {
		goto ad
	}
	al = 3
ae:
	a5 = G&64 | (G<<2&128 | al)
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	if a6&128 == 0 {
		goto Y
	}
	a7 = Fn9436(m, 112)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	d = a7
	goto n
Z:
	H = 511
	goto aa
ab:
	ak = 53
	goto ac
ad:
	al = 11
	goto ae
}
func Fn5570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, b, h, o, t, Q, e, u, v, p, w, r, i, R, S, T int32
	var U, V, q, W, x, d, y, X, f, z, Y, A, Z, s, aa, B int32
	var j, C, k, ab, D, ac, ad, E, F, ae, G, af, H, ag, ah, ai int32
	var aj, I, ak, al, am, an, J, ao, ap, aq, ar, K, as, at, au, av int32
	var aw, l, ax, c, L, ay, az, aA, n, aB, N, aC, aD, O, aE, aF int32
	var aG, g int32
	P = m.G0
	b = P - 48
	m.G0 = b
	h = -1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o == 0 {
		g = h
		goto b
	}
	t = l1 + 16
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = base.I32_rem_u_s(Q, u)
	p = 0
	w = e
	r = u
f:
	i = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(v) < uint32(p) {
		q = r
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(R+p) <= uint32(v) {
		q = r
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	T = Fn5545(m, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	q = V
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = W + p
	if uint32(x) < uint32(q) {
		p = x
		w = i
		r = q
		goto f
	}
h:
	y = 0
	Fn8924(m, y, 2, 8838658, y)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = h
b:
	m.G0 = b + 48
	return g
i:
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z&64 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	A = Y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto c
	}
	if z&128 != 0 {
		goto j
	}
	Fn9438(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if s == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)+12))
	B = s + 16
	j = aa
l:
	C = j + o
	k = Fn9485(m, C&-8+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	D = k + 16
	if j != 0 {
		goto m
	}
n:
	if o != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	ac = Fn11410(m, 8739309, 27)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ac != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	ai = Fn5471(m, d, 0, b+44, 9028331, 9051863, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = ai
r:
	ak = Fn5571(m, d, e+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto s
	}
t:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = Fn5446(m, d, ap, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = Fn5458(m, d, b+36)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l != 0 {
		goto e
	}
	if c == -1 {
		goto e
	}
	L = 0
	Fn8924(m, L, 2, 8596023, L)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = h
	goto b
g:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d != 0 {
		goto i
	}
	goto h
a:
	return 0
j:
	Fn27978(m, f)
	a = m.M
	goto c
k:
	B = 22812912
	j = 17
	goto l
m:
	base.MemoryCopy(m, D, B, j)
	goto n
o:
	base.MemoryCopy(m, j+D, t, o)
	goto p
q:
	F = Fn11410(m, 8819475, 22)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if F <= 0 {
		goto v
	}
	H = F
w:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9013672
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	ag = Fn5471(m, d, 0, b+44, 9013271, 8876246, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	I = ag
	goto r
v:
	G = 0
	Fn8924(m, G, 8, 8553716, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	H = 1440
	goto w
x:
	O = 0
	Fn8924(m, O, 2, 8722956, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = h
	goto b
s:
	am = Fn11410(m, 8401493, 35)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto x
	}
	J = 0
	Fn8924(m, J, 2, 8402747, J)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto t
u:
	K = 0
	Fn8924(m, K, 2, 8596023, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	g = h
	goto b
e:
	if c < 0 {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if aA != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+32))) = c
		*(*int32)(unsafe.Add(a, uint32(b+40))) = l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	n = Fn9485(m, c&-8+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	N = n + 16
	if c != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(c+N))) = uint8(aC)
B:
	Fn9438(m, l)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = 0
	goto b
y:
	az = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = az
	goto B
z:
	base.MemoryCopy(m, N, l, c)
	goto A
}
func Fn6529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bu, c, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, p, bG, bH int32
	var bI, e, bJ, w, D, bK, q, f, E, bL, b, W, bM, X, bN, Y int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, Z, F, aa, ab, ac, ad int32
	var ae, G, H, I, af, ag, ah, ai, aj, ak, al, am, g, an, ao, h int32
	var ap, aq, i, ar, as, j, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, J, K, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, L, N, aY, aZ, a0, a1, a2, a3, a4 int32
	var O, P, a5, a6, a7, a8, a9, ba, Q, R, bb, bc, bd, bY, bZ, b0 int32
	var r, k, b1, x, b2, b3, b4, be, b5, b6, b7, b8, b9, ca, cb, cc int32
	var s, l, cd, y, ce, cf, cg, bf, bg, ch, d, z, ci, cj, bh, ck int32
	var cl, bi, cm, cn, co, bj, cp, cq, cr, bk, cs, ct, bl, cu, cv, cw int32
	var cx, cy, bm, cz, t, n, cA, A, cB, cC, cD, bn, bo, cE, S, bp int32
	var cF, u, o, cG, B, cH, cI, cJ, bq, T, br, cK, cL, cM, cN, cO int32
	var bs, cP int32
	var U, C, v, cQ, bt, V int64
	_, _ = bH, cN
	bu = m.G0
	c = bu - 80
	m.G0 = c
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c+24))) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+16))) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 72
	bw = Fn9560(m, bv, 8509542, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == -1 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bA != 24 {
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bD != 32 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(p) <= 15 {
		goto g
	}
	if 4294967287 <= uint32(p) {
		goto h
	}
	e = Fn9485(m, p&-8+24)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = e + 16
	D = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	U = int64(*(*uint32)(unsafe.Add(a, uint32(c)+52)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	f = *(*int32)(unsafe.Add(a, uint32(c)+64))
	C = int64(*(*uint32)(unsafe.Add(a, uint32(c)+48)))
	if 16 <= uint64(C) {
		goto i
	}
	T = -1
j:
	br = c + 56
	if br != 0 {
		goto k
	}
l:
	if T != 0 {
		goto m
	}
	V = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if base.B2i32(uint64(V) <= 4294967270)&base.B2i32(uint64(V) <= uint64(base.I64_extend_i32_u(p))) == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	bs = base.I32_wrap_i64(V)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bs
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(bs+w))) = uint8(cP)
b:
	m.G0 = c + 80
	return
a:
	return
d:
	by = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn6476(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	goto b
e:
	bB = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn9536(m, bB, 3, 8749408, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
f:
	bE = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn9536(m, bE, 4, 8746971, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	bG = *(*int32)(unsafe.Add(a, _consts[25]))
	bH = Fn9980(m, bG, 8424405, 0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
i:
	v = C - 16
	E = 16
	bL = m.G0
	b = bL - 400
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	W = 12
	bM = *(*int32)(unsafe.Add(a, uint32(q+W)))
	X = 8
	bN = *(*int32)(unsafe.Add(a, uint32(q+X)))
	Y = 4
	bO = *(*int32)(unsafe.Add(a, uint32(q+Y)))
	bP = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f+24)))
	bR = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bS = *(*int32)(unsafe.Add(a, uint32(f+E)))
	bT = *(*int32)(unsafe.Add(a, uint32(f+W)))
	bU = *(*int32)(unsafe.Add(a, uint32(f+X)))
	bV = *(*int32)(unsafe.Add(a, uint32(f+Y)))
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = bW
	F = bX
	aa = 857760878
	ab = 1634760805
	ac = 2036477234
	ad = bM
	ae = bO
	G = bT
	H = bU
	I = bV
	af = bP
	ag = bQ
	ah = bS
	ai = 1797285236
	aj = bN
	ak = bR
	al = 10
o:
	am = F + ab
	g = 16
	an = base.I32_rotl(Z^am, g)
	ao = an + ah
	h = 12
	ap = base.I32_rotl(ao^F, h)
	aq = ap + am
	i = 8
	ar = base.I32_rotl(aq^an, i)
	as = ar + ao
	j = 7
	at = base.I32_rotl(as^ap, j)
	au = G + ai
	av = base.I32_rotl(ad^au, g)
	aw = av + af
	ax = base.I32_rotl(aw^G, h)
	ay = ax + au
	az = at + ay
	aA = ac + H
	aB = base.I32_rotl(aj^aA, g)
	aC = aB + ag
	aD = base.I32_rotl(aC^H, h)
	aE = aD + aA
	aF = base.I32_rotl(aE^aB, i)
	aG = base.I32_rotl(az^aF, g)
	aH = aa + I
	aI = base.I32_rotl(ae^aH, g)
	aJ = aI + ak
	aK = base.I32_rotl(aJ^I, h)
	aL = aK + aH
	aM = base.I32_rotl(aL^aI, i)
	aN = aM + aJ
	aO = aG + aN
	aP = base.I32_rotl(aO^at, h)
	J = aP + az
	K = base.I32_rotl(J^aG, i)
	aQ = K + aO
	aR = base.I32_rotl(av^ay, i)
	aS = aR + aw
	aT = base.I32_rotl(aS^ax, j)
	aU = aT + aE
	aV = base.I32_rotl(aU^aM, g)
	aW = aV + as
	aX = base.I32_rotl(aW^aT, h)
	L = aX + aU
	N = base.I32_rotl(L^aV, i)
	aY = N + aW
	aZ = aC + aF
	a0 = base.I32_rotl(aZ^aD, j)
	a1 = a0 + aL
	a2 = base.I32_rotl(a1^ar, g)
	a3 = a2 + aS
	a4 = base.I32_rotl(a3^a0, h)
	O = a4 + a1
	P = base.I32_rotl(O^a2, i)
	a5 = P + a3
	a6 = base.I32_rotl(aK^aN, j)
	a7 = a6 + aq
	a8 = base.I32_rotl(a7^aR, g)
	a9 = a8 + aZ
	ba = base.I32_rotl(a9^a6, h)
	Q = ba + a7
	R = base.I32_rotl(Q^a8, i)
	bb = R + a9
	bc = al - 1
	if bc != 0 {
		Z = P
		F = base.I32_rotl(aQ^aP, j)
		aa = O
		ab = Q
		ac = L
		ad = R
		ae = N
		G = base.I32_rotl(aY^aX, j)
		H = base.I32_rotl(a5^a4, j)
		I = base.I32_rotl(bb^ba, j)
		af = a5
		ag = bb
		ah = aY
		ai = J
		aj = K
		ak = aQ
		al = bc
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+E))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+44))) = R
	*(*int32)(unsafe.Add(a, uint32(b+40))) = K
	*(*int32)(unsafe.Add(a, uint32(b+36))) = N
	*(*int32)(unsafe.Add(a, uint32(b+32))) = P
	*(*int32)(unsafe.Add(a, uint32(b+28))) = J
	*(*int32)(unsafe.Add(a, uint32(b+24))) = L
	*(*int32)(unsafe.Add(a, uint32(b+20))) = O
	bd = 16
	cQ = *(*int64)(unsafe.Add(a, uint32(q+bd)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cQ
	Fn27450(m, b+80, b+4, b+bd)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn27387(m, b+144, b+80)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = m.G0
	r = b0 - 16
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b + 80
	k = 0
p:
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b1+k))) = uint8(x)
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(b2+k+1))) = uint8(x)
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(b3+k+2))) = uint8(x)
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*uint8)(unsafe.Add(a, uint32(b4+k+3))) = uint8(x)
	be = k + 4
	if 64 != be {
		k = be
		goto p
	}
	Fn27388(m, b+144, bK, U)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	Fn27388(m, b+144, 24417088, (0-U)&15)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn27388(m, b+144, D, v)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn27388(m, b+144, 24417088, (0-v)&15)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn27388(m, b+144, b+72, 8)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn27388(m, b+144, b+72, 8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn27389(m, b+144, b+48)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = m.G0
	s = cc - 16
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b + 144
	l = 0
q:
	cd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(cd+l))) = uint8(y)
	ce = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(ce+l+1))) = uint8(y)
	cf = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cf+l+2))) = uint8(y)
	cg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*uint8)(unsafe.Add(a, uint32(cg+l+3))) = uint8(y)
	bf = l + 4
	if 256 != bf {
		l = bf
		goto q
	}
	bg = 0
	ch = m.G0
	d = ch - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D + base.I32_wrap_i64(C) - E
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(bg)
	z = bg
r:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = cj + z
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = cl + z
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	cn = ci | (ck ^ cm)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cn)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	bj = 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bh+bj))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(bi+bj))))
	cr = co | (cp ^ cq)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cr)
	bk = z + 2
	if bk != 16 {
		z = bk
		goto r
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cs)
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	bl = 1
	cu = ct - bl
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cu)
	cv = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	cx = int32(uint32(cv)>>2) ^ int32(uint32(cw)>>15)
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(cx)
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	bm = cy - bl
	cz = m.G0
	t = cz - 16
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = b + 48
	n = 0
s:
	cA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(cA+n))) = uint8(A)
	cB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(cB+n+1))) = uint8(A)
	cC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(cC+n+2))) = uint8(A)
	cD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*uint8)(unsafe.Add(a, uint32(cD+n+3))) = uint8(A)
	bn = n + 4
	if 16 != bn {
		n = bn
		goto s
	}
	if w == 0 {
		S = bm
		goto c
	}
	if bm != 0 {
		goto t
	}
	Fn27451(m, w, D, v, b+4, b+16)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	S = 0
c:
	bp = 16
	cF = m.G0
	u = cF - bp
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = b + bp
	o = 0
u:
	cG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(cG+o))) = uint8(B)
	cH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(cH+o+1))) = uint8(B)
	cI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(cI+o+2))) = uint8(B)
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*uint8)(unsafe.Add(a, uint32(cJ+o+3))) = uint8(B)
	bq = o + 4
	if 32 != bq {
		o = bq
		goto u
	}
	m.G0 = b + 400
	T = S
	goto j
t:
	bo = base.I32_wrap_i64(v)
	if bo != 0 {
		goto v
	}
w:
	S = -1
	goto c
v:
	base.MemoryFill(m, w, int32(0), bo)
	goto w
k:
	if T != 0 {
		goto x
	}
	bt = C - 16
y:
	*(*int64)(unsafe.Add(a, uint32(br))) = bt
	goto l
x:
	bt = 0
	goto y
m:
	Fn9438(m, e)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	Fn9438(m, e)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, _consts[25]))
	cN = Fn9980(m, cM, 8424405, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, c, N, ar, O, P, d, as, at, e, Q, au, t, R, av, S int32
	var u, T, p, q, aw, U, ax, ay, V, v, W, w, b, az, aA, h int32
	var r, aB, X, aC, Y, Z, aa, ab, x, aD, i, y, aE, aF, z, aG int32
	var aH, aI, aJ, ac, n, aK, aL, ad, aM, aN, A, aO, aP, aQ, ae, aR int32
	var j, aS, aT, k, B, aU, C, aV, af, aW, D, E, g, aX, aY, l int32
	var F, aZ, G, a0, ag, a1, H, I, J, o, a2, a3, a4, a5, a6, ah int32
	var K, a7, ai, a8, a9, ba, f, aj, ak, bb, bc, al, bd, am, be, an int32
	var bf, bg, bh, bi, bj, ao, bk, bl, bm, bn, bo, bp, L, bq, br, ap int32
	var s int32
	var bs int64
	aq = m.G0
	c = aq - 16
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if N != 0 {
		goto s
	}
t:
	s = 1
d:
	m.G0 = c + 16
	return s
s:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = 0
	P = N
	d = ar
u:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if as&4 != 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = at
	Q = d + 24
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if au == 0 {
		goto c
	}
	if e != 0 {
		goto x
	}
	g = Fn11300(m, l0, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aY == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aZ != 10 {
		goto y
	}
	if F != 1 {
		goto z
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if ag&65280 == 0 {
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)))
	H = a1
	I = G
i:
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
c:
	ap = P - 1
	if ap != 0 {
		O = e
		P = ap
		d = Q
		goto u
	}
	goto t
v:
	e = O
	Q = d + 16
	goto w
j:
	Fn11796(m, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto c
f:
	if L != 0 {
		goto j
	}
	Fn11796(m, c)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	s = 0
	goto d
A:
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = Fn7198(m, bm, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	L = bo
	goto f
e:
	Fn10086(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	s = 0
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if ah == 8 {
		goto B
	}
	f = h
	aj = ah
C:
	if aj&255 == 7 {
		goto D
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if be != 0 {
		goto E
	}
F:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	bh = Fn11300(m, bg, f)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto j
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if bj == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bk - 1
	goto e
g:
	if J&255 != 7 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(a2) < 2 {
		goto b
	}
	a3 = Fn11278(m, o)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if a5&64 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a6 - 1
	goto b
x:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(t+(R|av)<<2)))
	if S == -1 {
		goto G
	}
	u = S + t
	T = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if T == e {
		w = u
		goto k
	}
	p = u
	q = T
H:
	aw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aw != R {
		goto h
	}
	if q == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if U != ax {
		goto h
	}
	ay = Fn27942(m, q+16, e+16, U)
	a = m.M
	if ay == 0 {
		w = p
		goto k
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if V == -1 {
		goto I
	}
	v = V + t
	W = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if W != e {
		p = v
		q = W
		goto H
	}
	w = v
k:
	b = w
l:
	if b != 0 {
		goto J
	}
	j = Fn11284(m, l0, e, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if aT == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aU != 10 {
		goto K
	}
	if B != 1 {
		goto L
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	af = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if af&65280 == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aW
	E = C
n:
	*(*int32)(unsafe.Add(a, uint32(E))) = D + 1
m:
	goto c
G:
	b = 0
	goto l
I:
	b = 0
	goto l
J:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if az == 10 {
		goto M
	}
	h = d
N:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	aB = base.B2i32(r != 10)
	if aB == 0 {
		goto O
	}
	Y = r
	Z = b
P:
	aa = 0
	ab = 1
	if Y&255 != 7 {
		i = aa
		y = ab
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(Z)))
	if x == 0 {
		i = aa
		y = ab
		goto o
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if aD&32 != 0 {
		goto Q
	}
	i = x
	y = 0
o:
	if d != b {
		goto p
	}
	if r != 10 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF&1 == 0 {
		goto q
	}
Q:
	z = 0
	Fn11869(m, z, 8905902, z)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	s = z
	goto d
M:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	h = aA + 8
	goto N
O:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	Y = aC
	Z = X + 8
	goto P
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ac != 10 {
		J = ac
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bs = *(*int64)(unsafe.Add(a, uint32(n)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = aL - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad == 0 {
		goto R
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A&255 == 7 {
		goto S
	}
	if A&65280 == 0 {
		J = A
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aR + 1
	goto b
q:
	Fn11642(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto r
p:
	if r != 1 {
		goto q
	}
	Fn11642(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn9587(m, b)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto r
	}
a:
	return 0
R:
	Fn9481(m, n)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	J = aN
	goto g
S:
	aO = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = Fn11278(m, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	goto b
K:
	D = B
	E = k
	goto n
L:
	D = B
	E = k
	goto n
y:
	H = F
	I = l
	goto i
z:
	H = F
	I = l
	goto i
B:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if ai&65280 != 0 {
		goto T
	}
U:
	Fn11642(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	f = c
	aj = ba
	goto C
T:
	a8 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a8 + 1
	goto U
D:
	if y != 0 {
		goto A
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ak&64 == 0 {
		goto V
	}
W:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	al = Fn7198(m, bb, bc)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if am&64 != 0 {
		L = al
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am & -97
	L = al
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak | 32
	goto W
E:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bf + 1
	goto F
}
func Fn7390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, I, ah, ai, h, aj, d, ak, J, al, am, K, an, L, ao int32
	var ap, N, aq, i, k, c, x, O, y, z, A, ar, as, at, au, P int32
	var Q, B, R, av, aw, q, l, S, ax, ay, az, T, aA, f, aB, aC int32
	var aD, aE, U, aF, r, V, W, s, aG, C, aH, t, aI, aJ, e, D int32
	var g, aK, aL, aM, aN, X, aO, E, F, Y, u, aP, n, aQ, aR, o int32
	var v, Z, aa, ab, w, G, aS, j, p, aT, ac, aU, ad, ae, H, aV int32
	var aW, aX, af int32
	_, _, _ = ao, aB, aK
	ag = m.G0
	b = ag - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	I = Fn12048(m, l1, 8622652)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	h = Fn9185(m, I, 8990680)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = Fn9477(m, 4096)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l0 != 3 {
		goto l
	}
	K = Fn9235(m, h, d, 4096)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if K <= 0 {
		H = d
		goto e
	}
	L = K
m:
	ao = Fn8985(m, d, L)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = Fn9235(m, h, d, 4096)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 < N {
		L = N
		goto m
	}
	H = d
e:
	aV = Fn9230(m, h, 3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9438(m, H)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	af = aV
n:
	m.G0 = b + 16
	return af
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn8924(m, 0, 2, 9005364, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	af = -1
	goto n
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = aR
	ae = 6
p:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l3))) = ad
	H = e
	goto e
q:
	k = d
	x = d
	y = d - 1
	A = 4096
	i = k
	c = x
	O = y
	z = A
f:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i+ar-1))))
	if as == 10 {
		goto g
	}
	at = Fn9237(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = P + (i - c)
	B = Q + 4096
	if uint32(z) < uint32(B) {
		goto r
	}
	q = i + P
	l = c
	S = z
s:
	ax = Fn9244(m, h, q, 4096, b+12)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto t
	}
	k = q
	x = l
	y = l - 1
	A = S
	i = k
	c = x
	O = y
	z = A
	goto f
l:
	J = 1
	al = Fn9244(m, h, d, 4096, b+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = d
		D = J
		goto b
	}
	goto q
t:
	e = l
	D = base.B2i32(q == l)
	goto b
g:
	if i != c {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = aA
v:
	switch l0 - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
		t = f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	aI = Fn9244(m, h, c, 4096, b+12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		k = c
		i = k
		goto f
	}
	e = c
	D = J
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	R = Fn9486(m, c, B)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = R + aw
	l = R
	S = B
	goto s
u:
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = az + (i - c)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	f = T
	goto v
x:
	if f != 0 {
		goto y
	}
z:
	s = 0
A:
	if s != f {
		goto B
	}
	C = f
C:
	Fn9593(m, l2, c, C)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	t = C
	goto c
w:
	aB = Fn8985(m, c, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[27]))
	if aD == 0 {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, _consts[28]))
	U = aE
E:
	if 0 < U {
		t = f
		goto c
	}
	Fn9101(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	t = f
	goto c
D:
	U = 0
	goto E
y:
	r = f
F:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r+O))))
	if base.B2i32(5 <= uint32(V-9))&base.B2i32(V != 32) != 0 {
		s = r
		goto A
	}
	W = r - 1
	if W != 0 {
		r = W
		goto F
	}
	goto z
B:
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(s+c))) = uint8(aG)
	C = s
	goto C
h:
	if w != G {
		goto G
	}
	j = G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	p = Fn9485(m, j&-8+24)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	ac = p + 16
	if j != 0 {
		goto I
	}
J:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(j+ac))) = uint8(aU)
	ad = p
	ae = 262
	goto p
i:
	w = 0
	G = ab
	goto h
d:
	v = o
K:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v+(e-1)))))
	if base.B2i32(5 <= uint32(Z-9))&base.B2i32(Z != 32) != 0 {
		w = v
		G = o
		goto h
	}
	aa = v - 1
	if aa != 0 {
		v = aa
		goto K
	}
	ab = o
	goto i
o:
	if D != 0 {
		o = g
		goto d
	}
	switch l0 - 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	o = g
	goto d
M:
	E = g
N:
	F = E - 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F+e))))
	if base.B2i32(5 <= uint32(Y-9))&base.B2i32(Y != 32) != 0 {
		u = E
		goto O
	}
	if F != 0 {
		E = F
		goto N
	}
	u = 0
O:
	if g != u {
		goto P
	}
	n = g
Q:
	Fn9593(m, l2, e, n)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if n != 0 {
		o = n
		goto d
	}
	ab = 0
	goto i
L:
	aK = Fn8985(m, e, g)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[27]))
	if aM == 0 {
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, _consts[28]))
	X = aN
S:
	if 0 < X {
		goto j
	}
	Fn9101(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto j
R:
	X = 0
	goto S
P:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(aP)
	n = u
	goto Q
G:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(w+e))) = uint8(aS)
	j = w
	goto H
I:
	base.MemoryCopy(m, ac, e, j)
	goto J
}
func Fn7810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, aO, h, X, aP, Y, aQ, aR, C, aS, aT, aU, aV, Z, aa, ab int32
	var ac, D, b, aW, aX, ad, aY, aZ, ae, E, a0, a1, af, ag, a2, ah int32
	var ai, aj, F, G, H, I, a3, J, a4, e, c, ak, a5, a6, al, d int32
	var f, a7, am, an, n, a8, ao, v, a9, ba, ap, aq, K, L, bb, ar int32
	var bc, N, o, bd, be, as, bf, k, O, w, bg, bh, at, i, au, av int32
	var aw, bi, bj, bk, ax, ay, x, az, p, q, bl, aA, aB, r, bm, aC int32
	var y, bn, bo, aD, aE, P, Q, bp, aF, bq, R, s, br, bs, aG, bt int32
	var l, z, t, aH, aI, S, bu, bv, T, U, V, A, bw, bx, aJ, by int32
	var bz, u, W, j, bA, aK, aL, bB, bC, bD, bE, g, bF, aM, aN, bG int32
	B = 0
	aO = m.G0
	h = aO - 16
	m.G0 = h
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X&-2 != 2 {
		goto v
	}
	Y = l0 + 48
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aQ == 9 {
		goto w
	}
x:
	Z = 1
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	if aa != 0 {
		goto y
	}
	ab = 9
z:
	if aa != 0 {
		goto A
	}
	ac = 14
B:
	F = ab
	G = ac
	H = Z
	I = Y
h:
	Fn9525(m, F, H, 0, G, I)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
i:
	m.G0 = h + 16
	return
j:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ak < 0 {
		goto C
	}
	if ak == 0 {
		goto D
	}
E:
	Fn9208(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	al = 0
	d = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if d == al {
		g = al
		goto b
	}
	if c != 0 {
		goto F
	}
	w = 0
G:
	if w != 0 {
		t = w
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	at = bg - bh
	if uint32(d) <= uint32(at) {
		t = w
		goto e
	}
	i = at
H:
	au = d - i
	av = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if uint32(au) < uint32(av) {
		goto I
	}
	aw = av
J:
	bi = Fn9233(m, b, aw+i)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != -1 {
		goto k
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if bk&2 == 0 {
		goto k
	}
	g = 0
b:
	if g != 0 {
		goto K
	}
	aN = 2
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aN
	Fn9211(m, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto i
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	e = J + 16
	c = a4
	goto j
v:
	Fn9524(m, 2, 3)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		F = 1
		G = B
		H = B
		I = B
		goto h
	}
a:
	return
m:
	D = l0 - -64
	b = *(*int32)(unsafe.Add(a, uint32(C)+16))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aW == 4 {
		goto M
	}
	ad = 2
	aY = Fn9548(m, D, h+12, ad)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto n
	}
	ah = ad
	ai = D
	aj = 0
N:
	F = 9
	G = aj
	H = ah
	I = ai
	goto h
w:
	aR = *(*int32)(unsafe.Add(a, _consts[29]))
	C = *(*int32)(unsafe.Add(a, uint32(Y)))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aR == aS {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, _consts[30]))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aT == aU {
		goto m
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto x
y:
	ab = Z
	goto z
A:
	ac = 0
	goto B
n:
	if X == 2 {
		goto O
	}
	E = l0 + 80
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a0 == 6 {
		goto P
	}
	af = 3
	ag = Fn9542(m, E, af)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if ag != 0 {
		J = ag
		goto l
	}
	ah = af
	ai = E
	aj = 4
	goto N
M:
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aX
	goto n
O:
	ae = 0
	e = ae
	c = ae
	goto j
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	J = a1
	goto l
C:
	Fn9533(m, 2, 9211118, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 8192
	goto E
f:
	j = Fn9497(m, u&-8+24)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if j == 0 {
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	aK = j + 16
	aL = Fn9235(m, b, aK, u)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aL
	if W != 0 {
		goto Q
	}
R:
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(aL+aK))) = uint8(bE)
	g = j
	goto b
S:
	by = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	u = t - (by + bz)
	W = 1
	goto f
o:
	A = U - V
	if base.B2i32(c == 0)&base.B2i32(uint32(d) <= uint32(A)) != 0 {
		u = d
		W = T
		goto f
	}
	if uint32(d) <= uint32(A) {
		goto p
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if bw&8 != 0 {
		goto p
	}
	g = 0
	goto b
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+120))
	T = S
	U = bv
	V = bu
	goto o
e:
	aH = 0
	aI = base.B2i32(t != aH)
	if c == aH {
		S = aI
		goto g
	}
	if t != 0 {
		goto S
	}
	S = aI
	goto g
F:
	f = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	an = a7 - am
	if uint32(an) < uint32(d) {
		goto T
	}
	n = d
U:
	if uint32(n) <= uint32(f) {
		k = f
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ao = a8 + am
	v = ao + f
	if c == 1 {
		goto V
	}
	ap = n - f
	if uint32(ap) < uint32(c) {
		k = f
		goto c
	}
	aq = n + ao
	if base.B2i32(1023 < uint32(ap))&base.B2i32(9 <= uint32(c)) == 0 {
		goto W
	}
	bf = Fn11712(m, v, e, c, aq)
	a = m.M
	k = bf
c:
	O = k
q:
	w = O
	goto G
T:
	n = an
	goto U
V:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ba = Fn27941(m, v, a9, n-f)
	a = m.M
	O = ba
	goto q
W:
	K = aq - c
	if uint32(K) < uint32(v) {
		k = f
		goto c
	}
	L = 1
	bb = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	ar = c - L
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+ar))))
	N = v
X:
	o = Fn27941(m, N, bb, K+L-N)
	a = m.M
	if o == 0 {
		k = f
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o+ar))))
	if bc != bd {
		goto r
	}
	be = Fn27942(m, e+L, o+1, c-2)
	a = m.M
	if be != 0 {
		goto r
	}
	O = o
	goto q
Y:
	k = f
	goto c
r:
	as = o + 1
	if uint32(as) <= uint32(K) {
		N = as
		goto X
	}
	goto Y
Z:
	S = 0
	goto g
k:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	x = ax - ay
	if c == 0 {
		goto s
	}
	if i == x {
		goto s
	}
	az = i - (c - 1)
	if uint32(az) <= uint32(i) {
		goto aa
	}
	p = 0
ab:
	q = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aB = bl - aA
	if uint32(aB) < uint32(d) {
		goto ac
	}
	r = d
ad:
	if uint32(r) <= uint32(p) {
		l = q
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aC = bm + aA
	y = aC + p
	if c == 1 {
		goto ae
	}
	aD = r - p
	if uint32(aD) < uint32(c) {
		l = q
		goto d
	}
	aE = r + aC
	if base.B2i32(1023 < uint32(aD))&base.B2i32(9 <= uint32(c)) == 0 {
		goto af
	}
	bt = Fn11712(m, y, e, c, aE)
	a = m.M
	l = bt
d:
	z = l
t:
	if z != 0 {
		t = z
		goto e
	}
ag:
	if uint32(x) < uint32(d) {
		i = x
		goto H
	}
	goto Z
I:
	aw = au
	goto J
s:
	if i != x {
		goto ag
	}
	T = 0
	U = ax
	V = ay
	goto o
aa:
	p = az
	goto ab
ac:
	r = aB
	goto ad
ae:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	bo = Fn27941(m, y, bn, r-p)
	a = m.M
	z = bo
	goto t
af:
	P = aE - c
	if uint32(P) < uint32(y) {
		l = q
		goto d
	}
	Q = 1
	bp = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	aF = c - Q
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(e+aF))))
	R = y
ah:
	s = Fn27941(m, R, bp, P+Q-R)
	a = m.M
	if s == 0 {
		l = q
		goto d
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s+aF))))
	if bq != br {
		goto u
	}
	bs = Fn27942(m, e+Q, s+1, c-2)
	a = m.M
	if bs != 0 {
		goto u
	}
	z = s
	goto t
ai:
	l = q
	goto d
u:
	aG = s + 1
	if uint32(aG) <= uint32(P) {
		R = aG
		goto ah
	}
	goto ai
p:
	if U != V {
		goto aj
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if bx&8 != 0 {
		g = 0
		goto b
	}
aj:
	if uint32(A) < uint32(d) {
		goto ak
	}
	aJ = d
al:
	u = aJ
	W = T
	goto f
ak:
	aJ = A
	goto al
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC + c
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD + c
	goto R
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bF&64 != 0 {
		goto am
	}
	aM = 262
an:
	aN = aM
	goto L
am:
	aM = 6
	goto an
}
func Fn8798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, aa, b, v, c, ab, ac, ad, ae, af, ag, ah, ai, aj, h, ak int32
	var k, l, w, x, n, al, y, z, A, B, am, an, ao, ap, aq, ar int32
	var C, as, at, au, av, o, D, E, aw, F, ax, ay, G, az, H, I int32
	var J, p, f, i, q, g, K, r, aA, L, s, aB, N, O, aC, aD int32
	var aE, P, aF, aG, Q, aH, R, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, S, aS, aT, aU, T, aV, aW, aX, aY, aZ, a0, e, a1, U, a2 int32
	var j int32
	var d, t, V, W, X, Y, a3, a4, a5, a6, a7, a8, a9, Z int64
	u = l4
	aa = m.G0
	b = aa - 608
	m.G0 = b
	v = 1
	if l3 == 0 {
		j = v
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c == 0 {
		j = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	m.T0[ac].(func(*base.Module, int32))(m, b+4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(u)
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	h = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l0, b+4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	l = 1
	w = base.B2i32(h == l)
	if h == l {
		p = k
		f = h
		i = w
		q = l
		goto f
	}
	x = 1
	if k&x != 0 {
		p = k
		f = h
		i = w
		q = x
		goto f
	}
	n = 0
	d = 0
g:
	if n != 0 {
		goto h
	}
	if uint64(d) <= 1023 {
		goto i
	}
	t = d + 1024
	y = 1024
j:
	V = t << 3
	if 4294967295 < uint64(V) {
		goto k
	}
	z = y
	W = V
	X = t
l:
	A = base.I32_wrap_i64(W)
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if B != 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, _consts[31]))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	o = aq
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	D = z
	E = o
	Y = X
o:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(E+aw<<3))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	F = D - 1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	G = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, l0, b+4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	H = 1
	I = base.B2i32(G == H)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if I|J&H == 0 {
		n = F
		d = Y
		goto g
	}
	p = J
	f = G
	i = I
	q = base.B2i32(F == 0)
f:
	if u != 0 {
		goto p
	}
	g = 36
q:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if K != 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[33]))
	if r == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if g == aA {
		goto d
	}
	L = r + g<<3
	a5 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = a5 + a6
d:
	if K == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if s == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if g == aB {
		goto e
	}
	N = s + g<<3
	a7 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = a7 + a8
e:
	if p&1 != 0 {
		goto r
	}
s:
	if i != 0 {
		goto t
	}
u:
	if q == 0 {
		goto v
	}
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if aR&8 != 0 {
		goto x
	}
	S = 1
y:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	m.T0[aT].(func(*base.Module, int32, int32))(m, l0+692, S)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if i == 0 {
		e = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if T != 0 {
		goto z
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+608))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.T0[aZ].(func(*base.Module, int32))(m, c+52)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	e = f
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if U == 0 {
		j = e
		goto c
	}
	m.T0[U].(func(*base.Module, int32))(m, b+4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	j = e
c:
	m.G0 = b + 608
	return j
a:
	return 0
h:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = n
	E = al
	Y = d
	goto o
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	as = *(*int32)(unsafe.Add(a, _consts[34]))
	at = *(*int32)(unsafe.Add(a, uint32(C)+556))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.T0[au].(func(*base.Module, int32, int32, int32, int32))(m, C, 2008, 9209277, as)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = 1
	goto b
i:
	if d != 0 {
		t = d << 1
		y = base.I32_wrap_i64(d)
		goto j
	}
	z = 1
	W = 8
	X = 1
	goto l
m:
	am = *(*int32)(unsafe.Add(a, _consts[35]))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, B, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	o = an
	goto n
p:
	g = 37
	goto q
r:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aC = *(*int32)(unsafe.Add(a, uint32(O)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.T0[aD].(func(*base.Module, int32))(m, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aF
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aG
	goto s
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aH & -9
	goto u
v:
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	Z = a9 << 3
	if 4294967296 <= uint64(Z) {
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	aN = *(*int32)(unsafe.Add(a, _consts[35]))
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, aM, base.I32_wrap_i64(Z))
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aO
	goto w
A:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	aI = *(*int32)(unsafe.Add(a, _consts[34]))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+556))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m.T0[aK].(func(*base.Module, int32, int32, int32, int32))(m, R, 2008, 9209277, aI)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = 1
	goto b
x:
	S = 5
	goto y
z:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+608))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	m.T0[aW].(func(*base.Module, int32, int32, int32, int32))(m, c+52, T, b+561, b+48)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = f
	goto b
}
func Fn9332(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, l, R, n, S, w, T, x, U, V, W, o, X, Y, p, Z int32
	var q, aa, y, ab, z, ac, ad, ae, r, af, j, s, k, ag, ah, A int32
	var f, B, b, ai, aj, g, ak, al, C, am, an, ao, ap, c, D, aq int32
	var t, h, E, F, ar, i, as, G, at, au, av, aw, H, I, ax, ay int32
	var az, aA, aB, J, u, aC, aD, aE, aF, v, K, L, aG, aH, aI, N int32
	var aJ, O, aK, aL, e, d, P, aM, aN, aO int32
	_ = aN
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if Q == 1 {
		goto m
	}
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if Y == 1 {
		goto o
	}
p:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = 28
	f = ag + ah*A
	B = l1 + A
	if uint32(f) <= uint32(B) {
		e = k
		goto c
	}
	b = B
q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+25))))
	if ai != j {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aj != s {
		goto g
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b+24))))
	if uint32(g) <= 186 {
		goto r
	}
	C = g - 187
	if 11 < uint32(C) {
		goto s
	}
	if int32(1)<<(uint(C)%32)&3843 != 0 {
		goto e
	}
	ao = Fn9402(m, l0, b, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = ao
b:
	if d != 0 {
		goto t
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+26)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = P
	aM = 31
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	aN = Fn9402(m, l0, l1, l2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return
m:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l + R<<4
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if S == 0 {
		o = l
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	x = T - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		o = l
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	o = W
h:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(o+X<<4)+8)) = 1
	goto n
a:
	return
o:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = p + Z<<4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aa == 0 {
		r = p
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ab - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		r = p
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	r = ae
i:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(r+af<<4)+8)) = 1
	goto p
c:
	d = e
	goto b
f:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if aI == 0 {
		e = k
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		e = k
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn11795(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = 1
	goto b
u:
	u = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(aC-12)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if int32(uint32(aD)>>(uint(aE)%32))&1 == u {
		e = u
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if aF&16 != 0 {
		e = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+8))) = -1
	v = b
v:
	K = v + 28
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v+52))))
	if L == 111 {
		goto w
	}
	if L != 62 {
		v = K
		goto v
	}
w:
	aG = Fn9402(m, l0, K, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = aG
	goto b
g:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b+26))))
	if ay != j {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if az != s {
		goto j
	}
	aA = Fn9405(m, l0, b, l2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	d = aA
	goto b
e:
	if uint32(f) <= uint32(b) {
		goto f
	}
	c = b
	D = j
x:
	if D&255 != j {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq != s {
		goto k
	}
	t = 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if uint32(h) <= 186 {
		goto y
	}
	E = h - 187
	if 11 < uint32(E) {
		goto l
	}
	if int32(1)<<(uint(E)%32)&3843 != 0 {
		i = t
		goto d
	}
l:
	i = 0
d:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if as != 0 {
		goto z
	}
A:
	au = Fn9402(m, l0, c, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto B
	}
	H = c + 28
	if i&base.B2i32(uint32(H) < uint32(f)) == 0 {
		goto f
	}
	I = H
C:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	c = I
	D = ax
	goto x
r:
	if g == 48 {
		goto e
	}
	if g == 98 {
		goto e
	}
	if g == 124 {
		goto u
	}
	ak = Fn9402(m, l0, b, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = ak
	goto b
s:
	am = Fn9402(m, l0, b, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = am
	goto b
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = base.B2i32(ar == 1)
	goto d
k:
	F = c + 28
	if uint32(f) <= uint32(F) {
		goto f
	}
	I = F
	goto C
y:
	if h == 48 {
		i = t
		goto d
	}
	if h == 70 {
		goto D
	}
	if h != 98 {
		goto l
	}
	i = t
	goto d
z:
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
	goto A
B:
	Fn11796(m, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = 0
	goto b
j:
	J = b + 28
	if uint32(J) < uint32(f) {
		b = J
		goto q
	}
	e = k
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -1
	return
}
func Fn9798(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, ac, b, ad, ae, af, ag, ah, i, ai, aj, y, ak, al, c, am int32
	var z, A, j, B, C, d, D, q, an, E, ao, ap, r, aq, F, ar int32
	var as, k, G, H, s, t, at, I, au, av, e, J, K, aw, l, L int32
	var ax, f, ay, az, u, v, g, aA, aB, aC, N, aD, aE, n, aF, O int32
	var P, Q, aG, aH, aI, aJ, aK, aL, R, S, aM, aN, T, U, aO, o int32
	var V, aP, h, w, p, aQ, W, X, Y, aR, aS, aT, x, aU, aV, aW int32
	var Z, aa int32
	_, _ = aK, aV
	ab = 0
	ac = m.G0
	b = ac - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ab)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 31
	ae = Fn9560(m, ad, 8989366, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		goto b
	}
	ag = Fn11253(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	i = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if ai == i {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, _consts[36]))
	U = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if U == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(T)+16))
	o = aO
	V = U * 24
i:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	if aP == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if w == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if W&65280 == 0 {
		x = w
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if X&15 != 8 {
		goto j
	}
	Y = 0
k:
	if Y == 0 {
		goto l
	}
	Fn11800(m, b+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = aT
f:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = Fn11284(m, aU, x, b+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
e:
	Z = 24
	aa = V - Z
	if aa != 0 {
		o = o + Z
		V = aa
		goto i
	}
b:
	m.G0 = b + 32
	return
a:
	return
h:
	aj = *(*int32)(unsafe.Add(a, _consts[37]))
	y = Fn9493(m, aj+2, 16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[37]))
	c = Fn9485(m, al<<2+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8716829
	z = *(*int32)(unsafe.Add(a, _consts[38]))
	if z == 0 {
		e = i
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[39]))
	j = 24
	B = z*j - j
	C = base.I32_div_u_s(B, j)
	if uint32(j) <= uint32(B) {
		goto m
	}
	s = A
	t = i
n:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if at == 0 {
		e = t
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(I)+84))
	av = *(*int32)(unsafe.Add(a, uint32(I)+20))
	*(*int32)(unsafe.Add(a, uint32(c+au<<2))) = av
	e = t + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c+e<<2))) = 8602183
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if K != 0 {
		goto o
	}
p:
	Fn9438(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn9438(m, y)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
m:
	d = A
	D = (C + 1) & 536870910
	q = i
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if an != 0 {
		goto r
	}
	r = q
s:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+32))))
	if aq != 0 {
		goto t
	}
	k = r
u:
	G = d + 48
	H = D - 2
	if H != 0 {
		d = G
		D = H
		q = k
		goto q
	}
	if C&1 != 0 {
		e = k
		goto c
	}
	s = G
	t = k
	goto n
r:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(E)+84))
	ap = *(*int32)(unsafe.Add(a, uint32(E)+20))
	*(*int32)(unsafe.Add(a, uint32(c+ao<<2))) = ap
	r = q + 1
	goto s
t:
	F = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ar = *(*int32)(unsafe.Add(a, uint32(F)+84))
	as = *(*int32)(unsafe.Add(a, uint32(F)+20))
	*(*int32)(unsafe.Add(a, uint32(c+ar<<2))) = as
	k = r + 1
	goto u
o:
	aw = *(*int32)(unsafe.Add(a, uint32(J)+16))
	l = aw
	L = K * 24
v:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if ax == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ay == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = int32(uint32(az) >> 8)
	if u != 8388607 {
		goto w
	}
	v = e
x:
	g = y + v<<4
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aA == 0 {
		goto y
	}
z:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if O&65280 == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if P&15 != 8 {
		goto A
	}
	Q = 0
B:
	if Q == 0 {
		goto C
	}
	Fn11800(m, b+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = Fn11284(m, aI, aJ, b+8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	R = 24
	S = L - R
	if S != 0 {
		l = l + R
		L = S
		goto v
	}
	goto p
w:
	if uint32(e) < uint32(u) {
		goto d
	}
	v = u
	goto x
y:
	aB = Fn11253(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	N = *(*int32)(unsafe.Add(a, uint32(c+v<<2)))
	aD = Fn27955(m, N)
	a = m.M
	Fn9579(m, l1, N, aD, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto z
A:
	Q = P & 128
	goto B
C:
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aG + 1
	goto g
j:
	Y = X & 128
	goto k
l:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aR + 1
	x = w
	goto f
}
func Fn10464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, h, R, i, S, T, d, e, t, U, n, V, W, u, X, o int32
	var Y, Z, aa, ab, v, f, ac, w, p, ad, x, ae, y, q, z, af int32
	var ag, ah, j, ai, aj, b, A, ak, al, am, k, an, ao, c, B, ap int32
	var C, aq, D, ar, as, E, F, at, G, au, H, av, aw, I, J, g int32
	var ax, K, r, ay, L, az, aA, aB, N, aC, aD, O, aE, aF, aG, P int32
	var s, aH, aI, l int32
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if S != 6 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if T != 6 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if t == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if u == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = t + u
	f = Fn9485(m, v&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	w = f + 16
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p != 0 {
		goto l
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = ad + 1
	if x != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aa&ab&512 | 22
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + ae
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	q = y
e:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 262
	l = l1
c:
	return l + 28
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if z != 6 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ai&64 != 0 {
		b = j
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
	b = j
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if A != 6 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if an&64 != 0 {
		c = k
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
	c = k
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F == 0 {
		goto s
	}
	J = B + F
	g = Fn9485(m, J&-8+24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	K = g + 16
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != 0 {
		goto t
	}
u:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = ay + 1
	if L != 0 {
		goto v
	}
w:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = l0 + aB
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az&aA&512 | 22
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aC&64 != 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	O = aD - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
h:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aF&64 != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aG - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto b
	}
	s = c
i:
	Fn9438(m, s)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = aI
	goto c
j:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + U
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V&64 == 0 {
		W = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
		q = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 6
	l = l1
	goto c
k:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + X
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if Y&64 == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
		q = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 6
	l = l1
	goto c
a:
	return 0
l:
	base.MemoryCopy(m, w, e+16, p)
	goto m
n:
	base.MemoryCopy(m, w+p, d+16, x)
	goto o
p:
	if z == 0 {
		goto x
	}
y:
	ag = Fn11646(m, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	b = ag
	goto f
x:
	Fn10091(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto y
q:
	if A == 0 {
		goto z
	}
A:
	al = Fn11646(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = al
	goto g
z:
	Fn10093(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto A
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + ap
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq&64 != 0 {
		goto B
	}
	D = 262
C:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = D
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ar&64 != 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	E = as - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E == 0 {
		s = b
		goto i
	}
	goto b
B:
	D = 6
	goto C
s:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = l0 + at
	*(*int32)(unsafe.Add(a, uint32(G))) = b
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if au&64 != 0 {
		goto D
	}
	H = 262
E:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = H
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I == 0 {
		s = c
		goto i
	}
	goto b
D:
	H = 6
	goto E
t:
	base.MemoryCopy(m, K, b+16, r)
	goto u
v:
	base.MemoryCopy(m, K+r, c+16, L)
	goto w
}
func Fn10553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, d, an, e, ao, r, F, G, ap, o, s, H, I, J, K, j int32
	var h, aq, L, ar, as, at, au, c, N, f, t, p, av, u, v, i int32
	var O, w, P, x, Q, y, R, S, T, z, aw, U, A, V, W, q int32
	var ax, g, ay, az, aA, aB, aC, aD, aE, aF, k, aG, aH, aI, X, aJ int32
	var aK, aL, l, aM, aN, aO, Y, aP, aQ, aR, aS, Z, B, aa, ab, aT int32
	var ac, ad, aU, aV, ae, aW, aX, aY, n, af, aZ, a0, a1, C, a2, ag int32
	var a3, ah, a4, a5, a6, D, a7, ai, a8, aj, a9, ba, bb int32
	var b, ak, E, al float64
	_, _, _ = az, aM, aZ
	am = m.G0
	d = am - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + ao
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if F == 12 {
		goto n
	}
	o = r
	s = F
o:
	H = s & 255
	if H != 7 {
		goto p
	}
	j = o
q:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aq) < 2 {
		goto r
	}
	L = Fn11278(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if as&64 != 0 {
		c = L
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = at - 1
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	c = au
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N != 6 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	t = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < t {
		l = f
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t <= 47 {
		goto t
	}
u:
	u = f + 16
	v = d + 12
	i = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	w = base.B2i32(O == 45)
	P = u + w
	x = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(x == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = i
		goto c
	}
	Q = p - w
	if 10 < Q {
		g = i
		goto c
	}
	if base.B2i32(Q == 10)&base.B2i32(51 <= x) != 0 {
		g = i
		goto c
	}
	y = x - 48
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	if O == 45 {
		goto v
	}
	R = 1
w:
	if p != R {
		goto x
	}
	q = y
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ax == 45 {
		goto z
	}
	if q < 0 {
		g = i
		goto c
	}
A:
	g = 1
c:
	if g == 0 {
		l = f
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = Fn11311(m, c, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	if a2 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if ah != 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	Fn11795(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if a7 == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn11795(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
i:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	return bb + 28
n:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	o = G
	s = ap
	goto o
j:
	aZ = Fn11311(m, c, af)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	af = n
	goto j
k:
	aa = B & 255
	if aa != 8 {
		goto B
	}
	ae = *(*int32)(unsafe.Add(a, uint32(Z)))
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+52))
	m.T0[aX].(func(*base.Module, int32, int32))(m, ae, e)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
p:
	if H != 10 {
		Z = o
		B = s
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	J = I + 8
	K = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if K != 7 {
		Z = J
		B = K
		goto k
	}
	j = J
	goto q
r:
	c = h
	goto g
a:
	return 0
C:
	Fn10552(m, e)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
D:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	Fn11863(m, 2, 9241943, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	n = aR
	goto e
E:
	n = 1
	goto e
F:
	n = 0
	goto e
d:
	aM = Fn11308(m, c, l)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
G:
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	l = aL
	goto d
H:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC&64 == 0 {
		goto I
	}
J:
	b = *(*float64)(unsafe.Add(a, uint32(e)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto K
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto L
	}
	k = base.I32_trunc_sat_f64_s(b)
l:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto f
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto f
	}
	if base.F64_eq(b, base.F64_convert_i32_s(k)) != 0 {
		goto f
	}
	Fn11643(m, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aH&64 != 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	X = aI - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	Fn11314(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
M:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	n = aB
	goto e
s:
	switch N - 1 {
	case 0:
		goto G
	case 1:
		goto F
	case 2:
		goto E
	case 3:
		goto M
	case 4:
		goto H
	default:
		goto C
	case 8:
		goto D
	}
t:
	if t != 45 {
		l = f
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((av-58)&255) < 246 {
		l = f
		goto d
	}
	goto u
v:
	R = 2
	goto w
x:
	S = w ^ -1 + p
	T = y
	z = P + 1
N:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	U = (aw - 48) & 255
	if 9 < uint32(U) {
		g = i
		goto c
	}
	A = T*10 + U
	*(*int32)(unsafe.Add(a, uint32(v))) = A
	V = 1
	W = S - V
	if W != 0 {
		S = W
		T = A
		z = z + V
		goto N
	}
	q = A
	goto y
z:
	if q-1 < 0 {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0 - q
	goto A
I:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
	goto J
K:
	Fn11644(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	k = 0
	goto l
L:
	Fn11644(m, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ak = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), ak)), b)
	if base.F64_lt(E, float64(0)) != 0 {
		goto O
	}
	al = E
P:
	k = base.I32_trunc_sat_f64_u(al)
	goto l
O:
	al = base.F64_add(base.F64_ceil(E), ak)
	goto P
m:
	aK = *(*int32)(unsafe.Add(a, _consts[3]))
	if aK == 0 {
		af = k
		goto j
	}
	goto b
B:
	if aa == 6 {
		goto Q
	}
	ac = B & 255
	if 3 <= uint32(ac) {
		goto R
	}
	if ac != 2 {
		goto b
	}
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
Q:
	ab = 0
	Fn11869(m, ab, 8508018, ab)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
R:
	ad = 0
	Fn11869(m, ad, 8839765, ad)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, d, aj, s, ak, t, F, G, al, o, H, I, J, K, am, j int32
	var h, an, L, ao, ap, aq, ar, b, e, N, f, u, p, as, v, w int32
	var i, O, x, P, y, Q, z, R, S, T, A, at, U, B, V, W int32
	var q, au, g, av, aw, ax, ay, az, aA, aB, aC, aD, k, aE, aF, aG int32
	var X, aH, aI, aJ, aK, aL, aM, Y, aN, aO, aP, aQ, aR, l, aS, aT int32
	var aU, C, aV, aW, Z, r, aa, aX, ab, aY, aZ, ac, a0, a1, a2, n int32
	var ad, a3, a4, a5, D, a6, ae, a7, af, a8, a9, ba int32
	var c, ag, E, ah float64
	_, _, _, _ = aw, aK, aS, a3
	ai = m.G0
	d = ai - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + ak
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if F == 12 {
		goto m
	}
	o = t
	H = F
n:
	I = H & 255
	if I != 7 {
		goto o
	}
	j = o
p:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(an) < 2 {
		goto q
	}
	L = Fn11278(m, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 != 0 {
		b = L
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aq - 1
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	b = ar
g:
	e = s
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N != 6 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < u {
		l = f
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if u <= 47 {
		goto t
	}
u:
	v = f + 16
	w = d + 12
	i = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	x = base.B2i32(O == 45)
	P = v + x
	y = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(p)) != 0 {
		g = i
		goto c
	}
	Q = p - x
	if 10 < Q {
		g = i
		goto c
	}
	if base.B2i32(Q == 10)&base.B2i32(51 <= y) != 0 {
		g = i
		goto c
	}
	z = y - 48
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	if O == 45 {
		goto v
	}
	R = 1
w:
	if p != R {
		goto x
	}
	q = z
y:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if au == 45 {
		goto z
	}
	if q < 0 {
		g = i
		goto c
	}
A:
	g = 1
c:
	if g == 0 {
		l = f
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = Fn11311(m, b, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = l0 + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+9)))
	if a6 == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn11795(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
h:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = d + 16
	return ba + 28
i:
	a3 = Fn11311(m, b, ad)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	ad = n
	goto i
j:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aV == 0 {
		goto B
	}
	Z = s
C:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if r != 8 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	m.T0[a1].(func(*base.Module, int32, int32))(m, ac, Z)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
m:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	o = G
	H = al
	goto n
o:
	if I != 10 {
		C = o
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	K = J + 8
	am = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if am != 7 {
		C = K
		goto j
	}
	j = K
	goto p
q:
	b = h
	goto g
a:
	return 0
E:
	Fn10552(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
d:
	aS = Fn11308(m, b, l)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
F:
	Fn10093(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	l = aR
	goto d
G:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	Fn11863(m, 2, 9241943, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	n = aP
	goto e
H:
	n = 1
	goto e
I:
	n = 0
	goto e
J:
	aJ = *(*int32)(unsafe.Add(a, _consts[4]))
	aK = Fn11308(m, b, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
K:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aA&64 == 0 {
		goto L
	}
M:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto N
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto O
	}
	k = base.I32_trunc_sat_f64_s(c)
k:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto f
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto f
	}
	if base.F64_eq(c, base.F64_convert_i32_s(k)) != 0 {
		goto f
	}
	Fn11643(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aF&64 != 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	X = aG - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto l
	}
	Fn11314(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
P:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	e = az + 8
	goto r
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	n = ay
	goto e
s:
	switch N {
	case 0:
		goto F
	case 1:
		goto J
	case 2:
		goto I
	case 3:
		goto H
	case 4:
		goto Q
	case 5:
		goto K
	default:
		goto E
	case 9:
		goto G
	case 10:
		goto P
	}
t:
	if u != 45 {
		l = f
		goto d
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((as-58)&255) < 246 {
		l = f
		goto d
	}
	goto u
v:
	R = 2
	goto w
x:
	S = x ^ -1 + p
	T = z
	A = P + 1
R:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	U = (at - 48) & 255
	if 9 < uint32(U) {
		g = i
		goto c
	}
	B = T*10 + U
	*(*int32)(unsafe.Add(a, uint32(w))) = B
	V = 1
	W = S - V
	if W != 0 {
		S = W
		T = B
		A = A + V
		goto R
	}
	q = B
	goto y
z:
	if q-1 < 0 {
		g = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0 - q
	goto A
L:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB + 1
	goto M
N:
	Fn11644(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	k = 0
	goto k
O:
	Fn11644(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ag = float64(4.294967296e+09)
	E = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), ag)), c)
	if base.F64_lt(E, float64(0)) != 0 {
		goto S
	}
	ah = E
T:
	k = base.I32_trunc_sat_f64_u(ah)
	goto k
S:
	ah = base.F64_add(base.F64_ceil(E), ag)
	goto T
l:
	aI = *(*int32)(unsafe.Add(a, _consts[3]))
	if aI == 0 {
		ad = k
		goto i
	}
	goto b
B:
	Fn10093(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Z = 25636024
	goto C
D:
	if r == 6 {
		goto U
	}
	if 3 <= uint32(r) {
		goto V
	}
	if r != 2 {
		goto b
	}
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
U:
	aa = 0
	Fn11869(m, aa, 8508018, aa)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
V:
	ab = 0
	Fn11869(m, ab, 8839765, ab)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, e, as, i, L, at, au, o, av, aw, ax, ay, b, d, az, aA int32
	var aB, aC, aD, h, N, aE, aF, p, q, aG, O, r, P, j, k, aH int32
	var Q, aI, aJ, R, s, S, t, f, aK, u, v, aL, T, w, x, y int32
	var U, V, W, z, X, A, aM, aN, aO, aP, aQ, Y, aR, Z, aS, aT int32
	var aU, g, aa, aV, ab, aW, aX, l, aY, aZ, B, C, a0, ac, D, E int32
	var F, ad, ae, af, G, ag, H, I, a1, ah, a2, a3, c, a4, a5, ai int32
	var a6, aj, ak, al, a7, J, am, a8, n, a9, an, ba, bb, ao, ap, bc int32
	var bd, be, bf, aq, bg, bh, K int32
	var bi int64
	_, _ = aB, aE
	ar = m.G0
	e = ar - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + as
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if L == 6 {
		goto g
	}
	if L == 0 {
		goto q
	}
r:
	o = Fn11641(m, i)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if o != 0 {
		b = o
		d = o
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = ax
i:
	m.G0 = e + 32
	return K
h:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if az&10 != 0 {
		goto s
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aA&16 == 0 {
		goto t
	}
u:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = aD
v:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N == 0 {
		goto w
	}
	p = N
x:
	q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	O = *(*int32)(unsafe.Add(a, uint32(q+(aG|p)<<2)))
	if O == -1 {
		goto y
	}
	r = O + q
	P = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if P == b {
		t = r
		goto j
	}
	j = r
	k = P
z:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aH != p {
		goto d
	}
	if k == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q != aI {
		goto d
	}
	aJ = Fn27942(m, k+16, b+16, Q)
	a = m.M
	if aJ == 0 {
		t = j
		goto j
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if R == -1 {
		goto A
	}
	s = R + q
	S = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if S != b {
		j = s
		k = S
		goto z
	}
	t = s
j:
	f = t
k:
	if f == 0 {
		goto B
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aX != 12 {
		c = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aY != 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[40]))
	B = *(*int32)(unsafe.Add(a, uint32(aZ)+88))
	if b == B {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C == a0 {
		goto C
	}
D:
	I = 25636024
	switch l2 - 1 {
	case 0:
		goto E
	default:
	case 2, 4:
		c = I
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	if a1&2 != 0 {
		goto F
	}
	ah = 9355702
G:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	Fn11863(m, 2, 9032320, e+16)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if l2 != 2 {
		c = I
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a3 != 0 {
		c = I
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
l:
	c = l
b:
	if d == 0 {
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a4&64 != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto e
	}
	Fn9438(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
e:
	switch l2 {
	case 0, 3:
		goto H
	default:
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ba))) = c
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = bb
	ap = 12
I:
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = ap
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = bc + 28
	goto i
g:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	b = ay
	d = 0
	goto h
q:
	Fn10091(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if au == 6 {
		goto g
	}
	goto r
a:
	return 0
c:
	Fn11177(m, l2, l1, l0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if be&64 != 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = bf - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto f
	}
	Fn9438(m, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
f:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = bh + 28
	goto i
s:
	h = 25636192
	goto v
t:
	aB = Fn10050(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto u
w:
	aE = Fn11765(m, b)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = aF
	goto x
y:
	f = 0
	goto k
A:
	f = 0
	goto k
B:
	aK = *(*int32)(unsafe.Add(a, _consts[40]))
	u = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	if b == u {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == aL {
		goto J
	}
K:
	switch l2 - 1 {
	case 0:
		goto L
	default:
	case 2, 4:
		c = 25636024
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aO&64 == 0 {
		goto M
	}
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	if aQ&2 != 0 {
		goto O
	}
	Y = 9355702
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	Fn11863(m, 2, 9032320, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Z = 25636024
	if l2 != 2 {
		g = Z
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	if aS != 0 {
		g = Z
		goto m
	}
	aT = Fn11285(m, h, b, 25636024)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	g = aT
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa&64 != 0 {
		c = g
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = aV - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		c = g
		goto b
	}
	if aa&128 != 0 {
		goto Q
	}
	Fn9438(m, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = g
	goto b
J:
	T = 16
	w = 0
	if v == w {
		A = w
		goto n
	}
	x = b + T
	y = u + T
	U = v
R:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if V == W {
		goto S
	}
	A = V - W
n:
	if A == 0 {
		goto c
	}
	goto K
S:
	z = 1
	X = U - z
	if X != 0 {
		x = x + z
		y = y + z
		U = X
		goto R
	}
	A = w
	goto n
L:
	aM = Fn11284(m, h, b, 25636024)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = aM
	goto b
M:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 1
	goto N
O:
	Y = 9292112
	goto P
Q:
	Fn27978(m, b)
	a = m.M
	c = g
	goto b
C:
	ac = 16
	D = 0
	if C == D {
		H = D
		goto o
	}
	E = b + ac
	F = B + ac
	ad = C
T:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ae == af {
		goto U
	}
	H = ae - af
o:
	if H == 0 {
		goto c
	}
	goto D
U:
	G = 1
	ag = ad - G
	if ag != 0 {
		E = E + G
		F = F + G
		ad = ag
		goto T
	}
	H = D
	goto o
E:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	goto l
F:
	ah = 9292112
	goto G
H:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj&65280 == 0 {
		n = c
		goto p
	}
	if aj&255 == 10 {
		goto V
	}
	J = c
W:
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a8 + 1
	n = J
p:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bi = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l0+an))) = bi
	ao = an
	ap = a9
	goto I
V:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = ak + 8
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+17)))
	if a7 == 0 {
		n = al
		goto p
	}
	J = al
	goto W
}
func Fn10613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ag, ah, ai, b, q, aj, r, ak, s, I, J, al, k, K, L, N int32
	var am, O, d, an, e, ao, t, f, ap, c, P, Q, aq, u, ar, as int32
	var at, au, av, v, aw, w, ax, R, ay, az, aA, aB, S, aC, g, T int32
	var aD, U, aE, x, i, y, V, aF, W, z, X, l, n, aG, Y, aH int32
	var aI, Z, A, aa, B, o, ab, aJ, aK, C, aL, aM, aN, h, aO, aP int32
	var p, aQ, aR, aS, aT, aU, D, ac, E, aV, aW, aX, aY, ad, aZ, F int32
	var a0, ae, a1, j, a2, G, H, a3, af, a4, a5, a6, a7 int32
	var a8 int64
	ag = m.G0
	m.G0 = ag - 32
	ah = m.G0
	if ah < 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + ai
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + ak
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if I == 12 {
		goto n
	}
	k = s
	K = I
o:
	L = K & 255
	if L != 8 {
		goto p
	}
	O = k
q:
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = aj + q&-4
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == ao {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
c:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+36))
	C = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, ab, 1, e)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if C == 0 {
		goto s
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aU != 15 {
		D = C
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
a:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = l0 + aY
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+9)))
	if aZ == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(ad)))
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	ae = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
	if ae != 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + a1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if a2 != 12 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	af = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if af&65280 == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
g:
	Fn11795(m, F)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = m.G0
	m.G0 = a7 + 32
	return a6 + 28
m:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn10314(m, k, r, l1, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
n:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	k = J
	K = al
	goto o
p:
	if L != 10 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if am != 8 {
		goto h
	}
	O = N + 8
	goto q
r:
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 16 <= t {
		goto t
	}
	if 0 < t {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if g == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(T) {
		goto u
	}
	x = g
v:
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	W = *(*int32)(unsafe.Add(a, uint32(y+(V|aF)<<2)))
	if W == -1 {
		goto w
	}
	z = W + y
	X = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if X == i {
		B = z
		goto i
	}
	l = z
	n = X
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aG != V {
		goto d
	}
	if n == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Y != aH {
		goto d
	}
	aI = Fn27942(m, n+16, i+16, Y)
	a = m.M
	if aI == 0 {
		B = l
		goto i
	}
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Z == -1 {
		goto y
	}
	A = Z + y
	aa = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if aa != i {
		l = A
		n = aa
		goto x
	}
	B = A
i:
	o = B
j:
	if o == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	goto a
t:
	f = t + d
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ap == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P&7296 == 0 {
		goto k
	}
	if P&128 == 0 {
		goto z
	}
A:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aw == 8 {
		goto B
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if az&128 != 0 {
		goto C
	}
	Fn10064(m, c, 8405026)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
k:
	S = q & 3
	if S == 0 {
		goto a
	}
	Fn10096(m, b, f, c, S)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto a
z:
	Q = *(*int32)(unsafe.Add(a, _consts[41]))
	if Q == 0 {
		goto E
	}
	u = Q
F:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == ar {
		goto G
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if as&8 == 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	av = Fn11543(m, au, u)
	a = m.M
	v = av
l:
	if v != 0 {
		goto k
	}
	goto A
E:
	aq = Fn10026(m)
	a = m.M
	u = aq
	goto F
G:
	v = 1
	goto l
H:
	v = 0
	goto l
B:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if R&65280 == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
	goto a
C:
	Fn10062(m, c)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		goto D
	}
b:
	return 0
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aD&64 == 0 {
		goto I
	}
J:
	U = Fn11278(m, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = U
	x = U
	goto v
I:
	*(*int32)(unsafe.Add(a, uint32(g))) = T - 1
	goto J
w:
	o = 0
	goto j
y:
	o = 0
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	ac = q & 3
	if ac == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if E == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if aV&33554431 == 0 {
		goto a
	}
	Fn10096(m, b, D, E, ac)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto a
s:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	h = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, ab, 1, e, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if b == h {
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, _consts[3]))
	if aT == 0 {
		D = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
K:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aP != 10 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if aQ != 1 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(h))) = a8
	Fn9481(m, p)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, d, X, g, Y, w, Z, aa, j, ab, x, ac, y, ad, ae, af int32
	var k, ag, z, ah, A, ai, aj, ak, al, l, am, b, B, an, ao, ap int32
	var c, aq, ar, as, at, au, av, n, aw, C, ax, D, ay, az, aA, E int32
	var aB, aC, aD, aE, o, aF, F, aG, G, aH, aI, aJ, p, aK, H, aL int32
	var I, aM, aN, aO, q, aP, J, aQ, K, aR, aS, r, aT, aU, L, aV int32
	var aW, s, aX, N, aY, O, aZ, a0, h, a1, a2, P, a3, a4, a5, t int32
	var Q, i, a6, R, a7, a8, S, T, U, u, a9, v, ba, bb, e, V int32
	var bc, f int32
	W = m.G0
	d = W - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Y != 6 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if am == 8 {
		goto n
	}
	Fn10761(m, l, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aF == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	G = aG - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11795(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if aK == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	aL = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aL - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
d:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aO
b:
	m.G0 = d + 16
	return f
m:
	w = 0
	Fn11869(m, w, 8757181, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if ab == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ac - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
e:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ag == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ah - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11795(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = ak
	goto b
a:
	return 0
o:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == b {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP + J
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	K = aQ - J
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto g
	}
	Fn11591(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
g:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aS != 2 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if r&1 != 0 {
		goto p
	}
	L = r
q:
	if L != 0 {
		goto h
	}
	Fn10109(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aX == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	aY = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aY - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	if O != 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a1&16 == 0 {
		goto r
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	P = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto j
	}
	Fn11591(m, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a4 == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a5
	goto b
n:
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	c = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d+12, an, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if c != 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	if ar == 0 {
		goto s
	}
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if aw == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ax - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	if D != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
k:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	E = aA - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E == 0 {
		goto u
	}
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aC
	goto b
s:
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn10083(m, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto t
u:
	Fn11591(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto v
p:
	aT = *(*int32)(unsafe.Add(a, _consts[42]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+r)))
	L = aU
	goto q
l:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	R = i + a6 + 3
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a7 != 1 {
		goto w
	}
	U = R
x:
	u = U << 4
	a9 = *(*int32)(unsafe.Add(a, _consts[43]))
	v = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(a9-v) < uint32(u) {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = v + u
	e = v
	V = t
z:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bc
	f = l1 + 28
	goto b
r:
	t = 2097928
	Q = h
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	t = 0
	Q = B
	goto l
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(S) < uint32(i) {
		goto A
	}
	T = i
B:
	U = a8 + R - T
	goto x
A:
	T = S
	goto B
y:
	ba = Fn10053(m, u)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	e = ba
	V = t | 262144
	goto z
}
func Fn11629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var g, ao, e, ap, b, A, t, I, J, l, B, u, aq, K, L, N int32
	var ar, O, P, Q, R, S, C, i, p, T, q, v, r, as, at, U int32
	var V, au, W, c, d, h, s, X, Y, Z, aa, av, ab, D, j, n int32
	var k, ac, aw, ad, o, E, F, G, ae, af, ag, ax, ah, ay, az, ai int32
	var aA, aj, ak, al, am, w, x, y, z, f int32
	var an, aB, H, aC float64
	g = 0
	an = float64(0)
	ao = m.G0
	e = ao - 16
	m.G0 = e
	if l1 == g {
		f = g
		goto a
	}
	if l5 != 0 {
		goto j
	}
k:
	if l6 != 0 {
		goto l
	}
m:
	b = l0
	A = l1
n:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if base.B2i32(5 <= uint32(t-9))&base.B2i32(t != 32) == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	switch t - 43 {
	case 0, 2:
		goto p
	default:
	}
	l = b
q:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((B-48)&255) <= 9 {
		goto r
	}
	if B&255 != 46 {
		f = g
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 9 < uint32((ar-48)&255) {
		f = g
		goto a
	}
	O = l
	P = l4
	Q = g
	R = g
	S = 1
s:
	C = S
	i = O
	p = g
	T = P
	q = Q
	v = g
	r = R
g:
	if C == 0 {
		goto t
	}
	if l3 != 0 {
		goto u
	}
	if T&1 != 0 {
		goto v
	}
	U = 1
	V = i + U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if au == 46 {
		goto w
	}
	W = 2
x:
	c = V
	d = W
	h = 5
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((s-48)&255) <= 9 {
		goto y
	}
	if s != 46 {
		goto i
	}
	if d != 0 {
		goto i
	}
	w = c
	x = l4
	y = d
	z = h
c:
	C = 1
	i = w
	T = x
	q = y
	r = z
	goto g
a:
	m.G0 = e + 16
	return f
j:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto k
l:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(ap)
	goto m
o:
	I = 1
	b = b + I
	A = A - I
	goto n
p:
	J = b + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	l = J
	goto q
r:
	if B&255 == 48 {
		goto z
	}
	L = l
A:
	N = 0
	O = L
	P = g
	Q = N
	R = 4
	S = N
	goto s
z:
	u = l + 1
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = u + 1
	if aq == 48 {
		u = K
		goto B
	}
	L = K - 1
	goto A
C:
	C = 0
	i = Y
	p = p + X
	q = d
	v = v*10 + s - 48
	r = h
	goto g
d:
	if o == b+A {
		goto e
	}
	F = l0 + l1
	G = o
D:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(5 <= uint32(ae-9))&base.B2i32(ae != 32) == 0 {
		goto E
	}
	if F == o {
		goto e
	}
	ag = 0
	if l4 == ag {
		f = ag
		goto a
	}
	if l6 == 0 {
		goto e
	}
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(ax)
e:
	if E == 4 {
		goto F
	}
	am = 5
	if l3 == 0 {
		f = am
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = H
	f = am
	goto a
b:
	if p < 11 {
		goto G
	}
	ac = 1
	if l5 == 0 {
		w = j
		x = ac
		y = n
		z = k
		goto c
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aw == 45 {
		goto H
	}
	ad = 1
I:
	*(*int32)(unsafe.Add(a, uint32(l5))) = ad
	w = j
	x = ac
	y = n
	z = k
	goto c
t:
	if base.B2i32(l3 == 0)&(l4^1) != 0 {
		c = i
		d = q
		h = r
		goto h
	}
	if 10 < p {
		j = i
		n = q
		k = r
		goto b
	}
	c = i
	d = q
	h = r
	goto h
u:
	aB = Fn11780(m, b, e+12)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(e)+12))
		o = at
		E = 5
		H = aB
		goto d
	}
J:
	return 0
v:
	o = i
	E = 5
	H = an
	goto d
w:
	W = U
	goto x
y:
	X = 1
	Y = c + X
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	goto C
i:
	if s != 101 {
		goto K
	}
	if 1 < uint32(d) {
		j = c
		n = d
		k = h
		goto b
	}
L:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch Z - 43 {
	case 0, 2:
		goto M
	default:
		ab = Z
		D = c
	}
N:
	if uint32((ab-48)&255) < 10 {
		w = D
		x = l4
		y = d
		z = h
		goto c
	}
	j = D
	n = d
	k = h
	goto b
K:
	if s != 69 {
		j = c
		n = d
		k = h
		goto b
	}
	if uint32(d) < 2 {
		goto L
	}
	j = c
	n = d
	k = h
	goto b
M:
	aa = c + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ab = av
	D = aa
	goto N
G:
	o = j
	E = k
	H = an
	goto d
H:
	ad = -1
	goto I
E:
	af = 1
	F = F - af
	G = G + af
	goto D
F:
	if p != 10 {
		goto f
	}
	ah = Fn27948(m, o-10, 23222928)
	a = m.M
	if ah < 0 {
		goto f
	}
	if ah == 0 {
		goto O
	}
P:
	if l3 != 0 {
		goto Q
	}
R:
	ai = 5
	if l5 == 0 {
		f = ai
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aA == 45 {
		goto S
	}
	aj = 1
T:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aj
	f = ai
	goto a
f:
	ak = 4
	if l2 == 0 {
		f = ak
		goto a
	}
	if t == 45 {
		goto U
	}
	al = v
V:
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	f = ak
	goto a
O:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ay == 45 {
		goto f
	}
	goto P
Q:
	aC = Fn11780(m, b, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = aC
	goto R
S:
	aj = -1
	goto T
U:
	al = 0 - v
	goto V
}
func Fn12355(m *base.Module, l0 int32) {
	a := m.M
	var c, d, n, o, p, ag, q, r, ah, e, b, s, ai, aj, t, ak int32
	var al, u, v, am, w, an, ao, ap, f, g, x, y, z, aq, A, B int32
	var ar, h, C, as, at, D, au, av, E, aw, ax, F, ay, az, G, aA int32
	var aB, H, aC, aD, I, aE, aF, J, aG, aH, K, aI, aJ, j, aK, aL int32
	var L, aM, aN, N, aO, aP, O, aQ, aR, P, aS, Q, aT, aU, i, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, R, a3, a4, S, a5, a6, T, a7, a8 int32
	var U, a9, V, ba, W, k, X, bb, bc, Y, l, Z, bd, be, aa, bf int32
	var bg, ab, bh, bi, ac, bj, bk, ad, bl, bm, ae, bn, bo, af, bp, bq int32
	var br int32
	if l0 != 0 {
		goto g
	}
h:
	return
g:
	c = 0
	if l0 == c {
		e = c
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d <= 0 {
		e = c
		goto b
	}
	n = 1
	o = d - n
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if d != n {
		goto i
	}
	q = c
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	r = p + o<<2
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	e = ah
b:
	if e != 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if C != 0 {
		goto m
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if D != 0 {
		goto o
	}
p:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if E != 0 {
		goto q
	}
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	if F != 0 {
		goto s
	}
t:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if G != 0 {
		goto u
	}
v:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if H != 0 {
		goto w
	}
x:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I != 0 {
		goto y
	}
z:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if J != 0 {
		goto A
	}
B:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if K != 0 {
		goto C
	}
D:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto c
	}
	if j == 23245656 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aK].(func(*base.Module, int32))(m, j)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if L != 0 {
		goto E
	}
F:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if N != 0 {
		goto G
	}
H:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if O != 0 {
		goto I
	}
J:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if P != 0 {
		goto K
	}
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if Q != 0 {
		goto M
	}
N:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	if i != 0 {
		goto O
	}
P:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+492))
	if R != 0 {
		goto Q
	}
R:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if S != 0 {
		goto S
	}
T:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if T != 0 {
		goto U
	}
V:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if U != 0 {
		goto W
	}
X:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if V != 0 {
		goto Y
	}
Z:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if W != 0 {
		goto aa
	}
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+380))
	if Y != 0 {
		goto ac
	}
ad:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if aa != 0 {
		goto ae
	}
af:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if ab != 0 {
		goto ag
	}
ah:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if ac != 0 {
		goto ai
	}
aj:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if ad != 0 {
		goto ak
	}
al:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if ae != 0 {
		goto am
	}
an:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if af != 0 {
		goto ao
	}
d:
	bq = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[bq].(func(*base.Module, int32))(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto h
i:
	ag = *(*int32)(unsafe.Add(a, uint32(p+d<<2-8)))
	q = ag
	goto j
k:
	b = e
ap:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 0 {
		goto aq
	}
ar:
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if t != 0 {
		goto as
	}
at:
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if u == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto e
	}
	m.T0[u].(func(*base.Module, int32))(m, v)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 0 {
		goto au
	}
av:
	ao = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[ao].(func(*base.Module, int32))(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = 0
	if l0 == f {
		h = f
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g <= 0 {
		h = f
		goto f
	}
	x = 1
	y = g - x
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != x {
		goto aw
	}
	A = f
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	B = z + y<<2
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	h = ar
f:
	if h != 0 {
		b = h
		goto ap
	}
	goto l
aq:
	ai = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[ai].(func(*base.Module, int32))(m, s)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		goto ar
	}
a:
	return
as:
	ak = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[ak].(func(*base.Module, int32))(m, t)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto at
au:
	Fn12594(m, w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto av
aw:
	aq = *(*int32)(unsafe.Add(a, uint32(z+g<<2-8)))
	A = aq
	goto ax
m:
	as = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[as].(func(*base.Module, int32))(m, C)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto n
o:
	au = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[au].(func(*base.Module, int32))(m, D)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto p
q:
	aw = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aw].(func(*base.Module, int32))(m, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto r
s:
	ay = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[ay].(func(*base.Module, int32))(m, F)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto t
u:
	aA = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aA].(func(*base.Module, int32))(m, G)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto v
w:
	aC = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aC].(func(*base.Module, int32))(m, H)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto x
y:
	aE = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aE].(func(*base.Module, int32))(m, I)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto z
A:
	aG = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aG].(func(*base.Module, int32))(m, J)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto B
C:
	aI = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aI].(func(*base.Module, int32))(m, K)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto D
E:
	aM = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aM].(func(*base.Module, int32))(m, L)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto F
G:
	aO = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aO].(func(*base.Module, int32))(m, N)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto H
I:
	aQ = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aQ].(func(*base.Module, int32))(m, O)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto J
K:
	Fn12153(m, P)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto L
M:
	aT = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aT].(func(*base.Module, int32))(m, Q)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto N
O:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aW].(func(*base.Module, int32))(m, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aZ].(func(*base.Module, int32))(m, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[a1].(func(*base.Module, int32))(m, i)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto P
Q:
	a3 = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[a3].(func(*base.Module, int32))(m, R)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto R
S:
	a5 = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[a5].(func(*base.Module, int32))(m, S)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto T
U:
	a7 = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[a7].(func(*base.Module, int32))(m, T)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto V
W:
	Fn12220(m, U, 8810)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto X
Y:
	Fn12220(m, V, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto Z
aa:
	k = W
ay:
	X = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bb = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[bb].(func(*base.Module, int32))(m, k)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if X != 0 {
		k = X
		goto ay
	}
	goto ab
ac:
	l = Y
az:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bd = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[bd].(func(*base.Module, int32))(m, l)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if Z != 0 {
		l = Z
		goto az
	}
	goto ad
ae:
	bf = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[bf].(func(*base.Module, int32))(m, aa)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto af
ag:
	bh = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[bh].(func(*base.Module, int32))(m, ab)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto ah
ai:
	bj = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[bj].(func(*base.Module, int32))(m, ac)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto aj
ak:
	bl = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[bl].(func(*base.Module, int32))(m, ad)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto al
am:
	bn = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[bn].(func(*base.Module, int32))(m, ae)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto an
ao:
	Fn12668(m, af)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn12683(m *base.Module, l0 int32) {
	a := m.M
	var b, l, aI, V, aJ, aK, aL, n, o, aM, aN, W, X, p, aO, aP int32
	var Y, z, A, aQ, Z, aa, aR, ab, aS, c, f, q, B, ac, C, ad int32
	var D, ae, E, af, F, ag, G, ah, ai, aT, aU, aj, aV, H, ak, I int32
	var al, J, am, K, an, L, ao, ap, aW, aq, aX, aY, aZ, d, e, i int32
	var N, ar, as, a0, a1, a2, r, j, O, k, s, a3, a4, a5, at, a6 int32
	var au, av, g, t, P, aw, ax, ay, Q, R, u, a7, az, a8, a9, h int32
	var S, ba, bb, v, bc, T, aA, aB, aC, aD, bd, aE, aF, be, w, x int32
	var y, U, aG, aH, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	_ = a4
	b = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	V = 9
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aI + V
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aJ + V
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	Fn12679(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if uint32(aM) <= uint32(o) {
		goto j
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aN == 62 {
		c = o
		f = n
		q = b
		goto g
	}
	W = 0
	if aK&524288 != 0 {
		goto k
	}
	X = 50000
l:
	p = Fn12682(m, l0, 23258072, W, W, X)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+363)))
	if aP&4 == 0 {
		goto d
	}
	if p == 0 {
		goto d
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Y == 0 {
		goto d
	}
	z = Y
	A = p
m:
	if uint32((z-65)&255) <= 25 {
		goto n
	}
o:
	Z = A + 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aa != 0 {
		z = aa
		A = Z
		goto m
	}
d:
	Fn12679(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	c = aS
	f = ab
	q = p
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(B-97) < 26 {
		goto p
	}
	ac = B
q:
	switch ac - 80 {
	case 0:
		goto r
	default:
		d = b
		e = b
	case 3:
		goto s
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	N = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+32))
	as = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < a0 {
		w = N
		x = ar
		y = as
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+52))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	r = N
	j = a2 - N
	O = ar
	k = as
	s = a1 & 64
t:
	if s != 0 {
		goto u
	}
	if 64 < uint32(j) {
		goto v
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = r
	a4 = Fn12331(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = a6 - au
	g = au
	t = av
	P = base.B2i32(j == av)
h:
	if t == 0 {
		w = g
		x = O
		y = k
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aw != 10 {
		goto w
	}
	ay = 1
	Q = k + ay
	R = ay
x:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+52)))
	if a7&64 != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if az-a8 < 501 {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if 499 < a9-az {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if S == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	v = ba - bb
	if uint32(v) < 81 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)+16))
	T = Fn12136(m, bc, v-80)
	a = m.M
	if T != 0 {
		goto y
	}
	aD = v
z:
	bd = *(*int32)(unsafe.Add(a, uint32(S)+16))
	Fn12148(m, bd, h, aD)
	a = m.M
c:
	aE = 1
	aF = g + aE
	be = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if be < 2 {
		r = aF
		j = t - aE
		O = R
		k = Q
		s = P
		goto t
	}
	w = aF
	x = R
	y = Q
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = w
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aG == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if bf != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[aH].(func(*base.Module, int32, int32, int32, int32))(m, bg, q, e, d)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
f:
	bi = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[bi].(func(*base.Module, int32))(m, q)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[bk].(func(*base.Module, int32))(m, d)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[bm].(func(*base.Module, int32))(m, e)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		return
	}
b:
	return
j:
	c = o
	f = n
	q = b
	goto g
k:
	X = 10000000
	goto l
n:
	aQ = z | 32
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aQ)
	goto o
i:
	Fn12679(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = Fn12685(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	d = aY
	e = aq
	goto a
s:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(H-97) < 26 {
		goto A
	}
	ak = H
B:
	if ak != 89 {
		goto C
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(I-97) < 26 {
		goto D
	}
	al = I
E:
	if al != 83 {
		goto F
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(J-97) < 26 {
		goto G
	}
	am = J
H:
	if am != 84 {
		goto I
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32(K-97) < 26 {
		goto J
	}
	an = K
K:
	if an != 69 {
		goto L
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if uint32(L-97) < 26 {
		goto M
	}
	ao = L
N:
	if ao != 77 {
		d = b
		e = b
		goto a
	}
	ap = 6
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c + ap
	aW = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aW + ap
	aq = 0
	goto i
r:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(C-97) < 26 {
		goto O
	}
	ad = C
P:
	if ad != 85 {
		goto Q
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32(D-97) < 26 {
		goto R
	}
	ae = D
S:
	if ae != 66 {
		goto T
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32(E-97) < 26 {
		goto U
	}
	af = E
V:
	if af != 76 {
		goto W
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if uint32(F-97) < 26 {
		goto X
	}
	ag = F
Y:
	if ag != 73 {
		goto Z
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if uint32(G-97) < 26 {
		goto aa
	}
	ah = G
ab:
	if ah != 67 {
		goto ac
	}
	ai = 6
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c + ai
	aT = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aT + ai
	Fn12679(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aj = Fn12685(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aj != 0 {
		aq = aj
		goto i
	}
	d = b
	e = b
	goto a
p:
	ac = B & 95
	goto q
O:
	ad = C & 95
	goto P
Q:
	d = b
	e = b
	goto a
R:
	ae = D & 95
	goto S
T:
	d = b
	e = b
	goto a
U:
	af = E & 95
	goto V
W:
	d = b
	e = b
	goto a
X:
	ag = F & 95
	goto Y
Z:
	d = b
	e = b
	goto a
aa:
	ah = G & 95
	goto ab
ac:
	d = b
	e = b
	goto a
A:
	ak = H & 95
	goto B
C:
	d = b
	e = b
	goto a
D:
	al = I & 95
	goto E
F:
	d = b
	e = b
	goto a
G:
	am = J & 95
	goto H
I:
	d = b
	e = b
	goto a
J:
	an = K & 95
	goto K
L:
	d = b
	e = b
	goto a
M:
	ao = L & 95
	goto N
u:
	g = r
	t = j
	P = s
	goto h
v:
	g = r
	t = j
	P = s
	goto h
w:
	ax = O + 1
	if aw != 62 {
		Q = k
		R = ax
		goto x
	}
	w = g + 1
	x = ax
	y = k
	goto e
y:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+36))
	aB = aA + T
	if uint32(aB) < uint32(aA) {
		goto ad
	}
	aC = aB
ae:
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = aC
	aD = v - T
	goto z
ad:
	aC = -1
	goto ae
}
func Fn12939(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, ac, ad, n, w, ae, x, b, y, z, af, ag, ah, ai, A, aj int32
	var ak, al, B, am, an, ao, ap, aq, ar, as, at, au, C, o, av, c int32
	var D, E, aw, ax, ay, az, aA, F, aB, aC, aD, aE, aF, aG, aH, G int32
	var aI, aJ, d, H, aK, aL, aM, aN, p, I, aO, aP, aQ, e, J, f int32
	var K, L, aR, aS, aT, aU, aV, N, aW, aX, aY, O, aZ, a0, g, P int32
	var a1, a2, a3, a4, q, a5, a6, Q, a7, a8, h, r, i, R, a9, ba int32
	var bb, bc, S, T, bd, be, bf, s, U, j, V, W, bg, bh, bi, bj int32
	var X, bk, bl, bm, Y, bn, bo, Z, bp, bq, k, t, l, aa, br, bs int32
	var bt, bu, ab, bv, bw, u, bx, by int32
	_ = bx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if l2 != 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch aq - 1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
s:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	bx = Fn12642(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto s
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	U = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if U != 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y != 0 {
		t = Y
		l = 0
		goto g
	}
	bn = Fn12636(m, 0, 9245950)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	k = bn
h:
	t = k
	l = k
g:
	aa = Fn12636(m, s, t)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa
	if l != 0 {
		goto u
	}
	ab = aa
v:
	bv = Fn12636(m, ab, 9297501)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	u = bv
	goto b
c:
	R = Fn12636(m, w, r)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	if i != 0 {
		goto w
	}
	S = R
x:
	T = Fn12636(m, S, 9298032)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	be = Fn12636(m, T, 9271330)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	s = be
	goto f
d:
	r = h
	i = h
	goto c
i:
	a7 = Fn12636(m, Q, 9245950)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	h = a7
	goto d
p:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if 2 <= uint32(v-1) {
		goto y
	}
	if v == 2 {
		goto z
	}
	ao = Fn12622(m, 9271242)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	s = ao
	goto f
y:
	ac = Fn12622(m, 9355702)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = ac
		return
	}
a:
	return
z:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	w = Fn12622(m, 9271242)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	x = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if x != 0 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if B != 0 {
		r = B
		i = 0
		goto c
	}
	am = Fn12636(m, 0, 9245950)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = am
	goto d
A:
	b = *(*int32)(unsafe.Add(a, uint32(n)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y == 0 {
		goto B
	}
	af = Fn12622(m, 8389264)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn12636(m, af, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = Fn12636(m, ah, 8389010)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b == 0 {
		Q = A
		goto i
	}
	ak = Fn12636(m, A, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = ak
	goto d
B:
	z = 0
	if b != 0 {
		r = b
		i = z
		goto c
	}
	Q = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	J = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	f = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if K == 0 {
		goto C
	}
	aS = Fn12622(m, 8389264)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn12636(m, aS, K)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	N = Fn12636(m, aU, 8389010)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if f == 0 {
		O = N
		goto k
	}
	aX = Fn12636(m, N, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	g = aX
D:
	P = Fn12636(m, e, g)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = P
	if g == 0 {
		q = P
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[a2].(func(*base.Module, int32))(m, g)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = a4
l:
	a5 = Fn12636(m, q, 9297501)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	u = a5
	goto b
e:
	I = Fn12636(m, p, 9298032)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	aP = Fn12636(m, I, 9271330)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = aP
	goto j
m:
	H = Fn12636(m, o, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	if d == 0 {
		p = H
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[aL].(func(*base.Module, int32))(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = aN
	goto e
n:
	aI = Fn12636(m, G, 9245950)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = aI
	goto m
q:
	aG = Fn12622(m, 9355702)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	u = aG
	goto b
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as == 2 {
		goto E
	}
	aE = Fn12622(m, 9271242)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	e = aE
	goto j
E:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	C = *(*int32)(unsafe.Add(a, uint32(at+au<<2)))
	o = Fn12622(m, 9271242)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	c = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if D == 0 {
		goto F
	}
	ax = Fn12622(m, 8389264)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn12636(m, ax, D)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = Fn12636(m, az, 8389010)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if c == 0 {
		G = F
		goto n
	}
	aC = Fn12636(m, F, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	d = aC
	goto m
F:
	if c == 0 {
		goto G
	}
	E = Fn12636(m, o, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	p = E
	goto e
G:
	G = 0
	goto n
k:
	aZ = Fn12636(m, O, 9245950)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	g = aZ
	goto D
C:
	if f == 0 {
		goto H
	}
	L = Fn12636(m, e, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = L
	q = L
	goto l
H:
	O = 0
	goto k
w:
	ba = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[ba].(func(*base.Module, int32))(m, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = bc
	goto x
o:
	bp = Fn12636(m, Z, 9245950)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	k = bp
	goto h
t:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if V == 0 {
		goto I
	}
	bg = Fn12622(m, 8389264)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn12636(m, bg, V)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	X = Fn12636(m, bi, 8389010)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if j == 0 {
		Z = X
		goto o
	}
	bl = Fn12636(m, X, j)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	k = bl
	goto h
I:
	W = 0
	if j != 0 {
		t = j
		l = W
		goto g
	}
	Z = W
	goto o
u:
	bs = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[bs].(func(*base.Module, int32))(m, l)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = bu
	goto v
}
func Fn13000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var B, aj, C, D, ak, al, am, b, E, q, F, an, r, ao, ap, aq int32
	var c, G, j, s, ar, H, k, as, at, t, au, u, av, aw, ax, ay int32
	var I, J, K, az, v, aA, aB, aC, aD, L, N, O, aE, aF, P, Q int32
	var w, R, aG, S, T, aH, U, V, W, x, X, g, aI, aJ, l, aK int32
	var n, aL, y, aM, aN, aO, aP, Y, Z, aa, aQ, ab, z, o, aR, h int32
	var A, i, p, aS, aT, aU, aV, ac, d, e, ad, ae, af, ag, aW, aX int32
	var aY, aZ, a0, a1, ah, a2, a3, a4, f, a5, ai int32
	B = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	C = aj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if base.B2i32(D != -1)&base.B2i32(D <= C) != 0 {
		goto d
	}
	ak = Fn12992(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = 0
	if E == q {
		r = q
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if F == 0 {
		r = q
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)+28))
	r = an
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	ao = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao | 32
	if 0 < l4 {
		goto i
	}
j:
	if 0 < l6 {
		goto k
	}
l:
	a2 = Fn12994(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != -1 {
		goto d
	}
	Fn12927(m, l0, 8556663, 9254004)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+212)) = 2
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if a5 != 0 {
		goto d
	}
	ai = 111
	*(*int32)(unsafe.Add(a, uint32(f)+388)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
d:
	return
a:
	return
h:
	Fn12927(m, l0, 8556663, 9253967)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = aq
	G = l4
	j = l5
	s = ap
m:
	if s < c {
		goto n
	}
	if c <= 0 {
		goto o
	}
	if 268435455 < uint32(c) {
		goto p
	}
	H = 1
	k = int32(uint32(c+H)>>(uint(H)%32)) + c
q:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	at = *(*int32)(unsafe.Add(a, _consts[46]))
	t = m.T0[at].(func(*base.Module, int32, int32) int32)(m, as, k<<3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if t != 0 {
		goto r
	}
	u = 0
	if l0 != 0 {
		goto s
	}
	I = u
	J = u
	K = u
t:
	Fn12202(m, J, K, I, 17, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
f:
	R = Q + w<<3
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aG
	S = 4
	T = *(*int32)(unsafe.Add(a, uint32(j+S)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	if aH != 0 {
		goto u
	}
	V = 0
v:
	*(*int32)(unsafe.Add(a, uint32(R+S))) = V
	W = G - 1
	if W != 0 {
		c = P
		G = W
		j = j + 8
		s = U
		goto m
	}
	goto j
n:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = c
	Q = ar
	w = s
	goto f
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	P = k
	Q = t
	w = aF
	goto f
p:
	v = 0
	if l0 != 0 {
		goto w
	}
	L = v
	N = v
	O = v
x:
	Fn12202(m, N, O, L, 17, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
o:
	k = 5
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = av + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = ay
	J = aw
	K = ax
	goto t
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = aD
	N = aB
	O = aC
	goto x
u:
	V = T
	goto v
k:
	x = B
	X = B
y:
	g = l8 + x<<2
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = aI - aJ
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	n = m.T0[aK].(func(*base.Module, int32) int32)(m, l+1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if n != 0 {
		goto z
	}
	y = 0
	if l0 != 0 {
		goto A
	}
	Y = y
	Z = y
	aa = y
B:
	Fn12202(m, Z, aa, Y, 17, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
g:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(af+n))) = uint8(ag)
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = Fn12993(m, l0, ag, aW, aX, aY, n)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto C
	}
	ah = X + 1
	if ah != l6 {
		x = x + 5
		X = ah
		goto y
	}
	goto l
D:
	ab = 0
	z = ab
	o = ab
E:
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = aR + o
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = 1
	if l-4 <= o {
		d = i
		e = A
		goto c
	}
	if A&255 != 38 {
		d = i
		e = A
		goto c
	}
	p = 38
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if aS != 35 {
		d = i
		e = p
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if aT != 51 {
		d = i
		e = p
		goto c
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	if aU != 56 {
		d = i
		e = p
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if aV == 59 {
		goto F
	}
	ac = 1
G:
	d = ac
	e = p
c:
	*(*uint8)(unsafe.Add(a, uint32(z+n))) = uint8(e)
	ad = z + 1
	ae = d + o
	if ae < l {
		z = ad
		o = ae
		goto E
	}
	af = ad
	goto g
z:
	if 0 < l {
		goto D
	}
	af = 0
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aM + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = aP
	Z = aN
	aa = aO
	goto B
F:
	ac = 5
	goto G
C:
	Fn12927(m, l0, 8556663, 9255019)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, Y, r, n, Z, aa, s, ab, l, b, u, B, v, j, w, f int32
	var h, i, C, D, E, F, x, c, d, e, g, G, ac, H, t, ad int32
	var ae, af, ag, I, ah, ai, J, K, L, y, aj, k, ak, al, N, O int32
	var P, am, p, an, Q, R, S, T, z, q, A int32
	var ao, U, V, W, X int64
	_, _, _, _ = Z, ad, ah, ao
	o = 0
	Y = m.G0
	r = Y - 16
	m.G0 = r
	if l0 == -1 {
		A = o
		goto g
	}
	n = Fn27977(m, 19)
	a = m.M
	if n == 0 {
		A = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = l0
	Z = Fn27917(m, n, 19, 9139909, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	s = 0
	ab = m.G0
	l = ab - 48
	m.G0 = l
	if n == s {
		q = s
		goto d
	}
	if l1 == 0 {
		q = s
		goto d
	}
	b = Fn27977(m, 168)
	a = m.M
	if b == 0 {
		q = s
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 35184372088832
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4294967295
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if B == u {
		goto b
	}
	v = l1 + 1
	j = o
	w = B
	f = o
	h = o
	i = o
l:
	C = (w - 48) & 255
	if uint32(C) <= 9 {
		goto m
	}
	switch w&255 - 43 {
	case 0:
		goto b
	default:
		c = j
		d = f
		e = h
		g = i
	case 27:
		goto n
	case 28:
		goto o
	case 35:
		goto p
	case 39:
		goto q
	case 41:
		goto r
	case 54:
		goto s
	case 59:
		goto t
	case 61:
		goto u
	case 71:
		goto v
	case 76:
		goto w
	case 77:
		goto x
	}
a:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if G != 0 {
		v = v + 1
		j = c
		w = G
		f = d
		h = e
		i = g
		goto l
	}
	if c != 7247 {
		goto y
	}
	switch e {
	case 0:
		goto z
	case 1:
		goto b
	default:
	}
h:
	ac = Fn27955(m, n)
	a = m.M
	H = ac + 1
	t = Fn27977(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = n
	ad = Fn27917(m, t, H, 8580213, l+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if l0 != -1 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 438
	if c == 31153 {
		goto B
	}
	J = 1
C:
	if g != 0 {
		goto D
	}
	K = 268439552
E:
	if c == 7247 {
		goto F
	}
	L = J | K
G:
	y = Fn12033(m, n, L|d, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	if y != -1 {
		k = y
		goto i
	}
	Fn27978(m, t)
	a = m.M
b:
	Fn27978(m, b)
	a = m.M
	q = 0
d:
	m.G0 = l + 48
	Fn27978(m, n)
	a = m.M
	A = q
g:
	m.G0 = r + 16
	return A
c:
	return 0
i:
	if c == 1 {
		goto H
	}
	if c == 7247 {
		goto I
	}
J:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	S = 88
	T = Q
K:
	*(*int32)(unsafe.Add(a, uint32(b+S))) = T
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	q = b
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	c = j
	d = f
	e = h
	g = i
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	c = j
	d = f
	e = x
	g = i
	goto a
r:
	x = 1
	goto j
p:
	c = j
	d = f | 4
	e = h
	g = i
	goto a
o:
	x = -1
	goto j
n:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 4
	c = j
	d = f
	e = h
	g = i
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 3
	c = j
	d = f
	e = h
	g = i
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 2
	c = j
	d = f
	e = h
	g = i
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1
	c = j
	d = f
	e = h
	g = i
	goto a
x:
	c = j
	d = f
	e = h
	g = 1
	goto a
s:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	c = F
	d = f
	e = h
	g = i
	goto a
w:
	E = 31153
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	c = E
	d = f
	e = h
	g = i
	goto a
v:
	D = 7247
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	c = D
	d = f
	e = h
	g = i
	goto a
y:
	if c == 0 {
		goto b
	}
	if e != -1 {
		goto h
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	goto h
A:
	if d&4 != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	k = l0
	goto i
L:
	af = Fn12022(m, l0, 3, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	I = 4
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = af | I
	ah = Fn12022(m, l0, I, l+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	goto M
B:
	J = 32768
	goto C
D:
	K = 268455936
	goto E
F:
	L = 67108864
	goto G
I:
	U = Fn27723(m, k)
	a = m.M
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	if U != -1 {
		goto N
	}
	W = V
O:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	S = 48
	T = -1
	goto K
H:
	ak = base.B2i32(k < 0)
	if k < 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, _consts[47]))
	if al <= k {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, _consts[48]))
	if N == 0 {
		goto P
	}
	O = N + k*20
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 0 <= P {
		p = P
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if am != 1 {
		p = k
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 8
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31153
	goto J
e:
	an = Fn12000(m, p)
	a = m.M
	if an != 0 {
		goto Q
	}
	ao = Fn27710(m, p, 0, 2)
	a = m.M
	goto f
k:
	if ak == 0 {
		p = k
		goto e
	}
	goto f
P:
	p = k
	goto e
Q:
	*(*int32)(unsafe.Add(a, _consts[49])) = 70
	goto f
N:
	W = U
	goto O
}
func Fn14500(m *base.Module, l0 int32) int32 {
	a := m.M
	var au, bL, g, b, bM, I, av, bN, bO, aw, ax, bP, ay, az, W, X int32
	var aA, aB, aC, Y, J, Z, u, K, aa, ab, aD, aE, v, ac, aF, bQ int32
	var bR, bS, p, ad, aG, aH, aI, A, aJ, bT, aK, aL, ae, aM, aN, bU int32
	var L, aO, aP, aQ, aR, aS, aT, aU, h, c, af, N, d, e, f, o int32
	var aV, aW, w, ag, aX, bV, bW, bX, q, ah, aY, aZ, a0, B, a1, bY int32
	var a2, a3, ai, a4, a5, bZ, O, a6, P, b0, b1, b2, a7, a8, x, aj int32
	var a9, b3, b4, b5, r, ak, ba, bb, bc, C, bd, b6, be, bf, al, bg int32
	var bh, b7, Q, bi, b8, bj, bk, bl, y, am, bm, b9, ca, cb, s, an int32
	var bn, bo, bp, D, bq, cc, br, bs, ao, bt, bu, cd, R, bv, S, ce int32
	var cf, cg, E, ch, ci, cj, ck, T, cl, cm, cn, z, ap, bw, co, cp int32
	var cq, t, aq, bx, by, bz, F, bA, cr, bB, bC, ar, bD, bE, cs, U int32
	var bF, ct, as, i, j, k, l, n, bG, cu, cv, bH, G, V, cw, cx int32
	var cy, H, bI, cz, bJ, cA, bK, at int32
	au = 0
	bL = m.G0
	g = bL - 1024
	m.G0 = g
	b = Fn16447(m, 9539)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if b != 0 {
		goto y
	}
z:
	if b != 0 {
		goto A
	}
B:
	if b == 0 {
		goto p
	}
	I = au
	av = au
C:
	bN = Fn14246(m, l0, g, 1024)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN <= 0 {
		goto c
	}
	aw = 0
	if I != 0 {
		goto D
	}
	az = aw
E:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(W) <= 13 {
		goto F
	}
G:
	aA = W
	aB = az
	aC = 0
H:
	Y = aC
	J = aA
	Z = aB
	u = g
	K = g
	aa = aw
	ab = av
q:
	if Y == 0 {
		goto I
	}
	if J != 61 {
		aQ = 3
		goto r
	}
	aD = 4
J:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(aE)
	v = K
K:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ac == 0 {
		goto d
	}
	if ac == 34 {
		goto L
	}
	bR = Fn15798(m, base.I32_extend8_s(ac), 8)
	a = m.M
	if bR != 0 {
		goto M
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bS == 0 {
		goto d
	}
	p = v
N:
	ad = Fn27955(m, p)
	a = m.M
	if ad <= 0 {
		L = aE
		goto e
	}
	aG = p + ad
	aH = aG - 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if aI != 34 {
		goto O
	}
	aM = aG
	aN = aH
P:
	if aM-2 == p {
		L = 0
		goto e
	}
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(bU)
Q:
	L = p
e:
	aO = L
R:
	aP = u + 1
	aR = aD
	aS = aP
	aT = aO
	aU = aP
S:
	h = aU
	c = Z
	af = u
	N = aR
	d = aS
	e = aT
	f = ab
T:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if int32(1)<<(uint(o)%32)&9217 != 0 {
		goto U
	}
	aV = 0
V:
	if aV == 0 {
		goto W
	}
	switch N - 2 {
	case 0:
		goto X
	default:
		as = c
	case 2:
		goto Y
	}
s:
	if h != g {
		I = as
		av = f
		goto C
	}
c:
	Fn16464(m, b)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if b == 0 {
		goto Z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)))
	bH = cv
aa:
	if bH <= 0 {
		at = b
		goto t
	}
	G = 0
ab:
	V = 0
	if b == V {
		H = V
		goto f
	}
	if G < 0 {
		H = V
		goto f
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)))
	if cw <= G {
		H = V
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+G<<2)))
	H = cy
f:
	if H == 0 {
		goto u
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if bI == 0 {
		goto u
	}
	Fn16464(m, bI)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
u:
	bJ = G + 1
	if b == 0 {
		goto ac
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	bK = cA
ad:
	if bJ < bK {
		G = bJ
		goto ab
	}
	at = b
t:
	m.G0 = g + 1024
	return at
a:
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9540
	goto z
p:
	at = 0
	goto t
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9535
	goto B
v:
	aA = X
	aB = I
	aC = 1
	goto H
F:
	if int32(1)<<(uint(W)%32)&9217 != 0 {
		goto c
	}
	goto G
ae:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 13 < uint32(X) {
		goto v
	}
	if int32(1)<<(uint(X)%32)&9217 == 0 {
		goto v
	}
	goto c
D:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if uint32(ax) <= 127 {
		goto af
	}
	ay = 0
ag:
	if ay != 0 {
		goto ae
	}
	az = I
	goto E
af:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[50]))))
	ay = base.B2i32(8&bP != 0)
	goto ag
r:
	aR = aQ
	aS = K
	aT = aa
	aU = u + 1
	goto S
I:
	if J&255 != 58 {
		aQ = 1
		goto r
	}
	aD = 2
	goto J
d:
	aO = 0
	goto R
L:
	aF = v + 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bQ != 0 {
		p = aF
		goto N
	}
	goto d
M:
	v = v + 1
	goto K
O:
	A = p + ad - 2
	aJ = aI
ah:
	bT = Fn15798(m, base.I32_extend8_s(aJ), 8)
	a = m.M
	if bT == 0 {
		goto Q
	}
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(aK)
	if uint32(A) < uint32(p) {
		L = aK
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ae = A - 1
	if aL != 34 {
		A = ae
		aJ = aL
		goto ah
	}
	aM = ae + 2
	aN = ae + 1
	goto P
b:
	bG = 1
	h = h + bG
	c = i
	af = af + bG
	N = j
	d = k
	e = l
	f = n
	goto T
ai:
	i = c
	j = 4
	k = d
	l = e
	n = f
	goto b
Y:
	z = d
aj:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ap == 0 {
		goto g
	}
	if ap == 34 {
		goto ak
	}
	cp = Fn15798(m, base.I32_extend8_s(ap), 8)
	a = m.M
	if cp != 0 {
		goto al
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cq == 0 {
		goto g
	}
	t = z
am:
	aq = Fn27955(m, t)
	a = m.M
	if aq <= 0 {
		U = 0
		goto h
	}
	bx = t + aq
	by = bx - 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if bz != 34 {
		goto an
	}
	bD = bx
	bE = by
ao:
	if bD-2 == t {
		U = 0
		goto h
	}
	cs = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(cs)
ap:
	U = t
h:
	bF = U
aq:
	Fn14506(m, c, e, bF)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	as = c
	goto s
i:
	if b != 0 {
		goto ar
	}
as:
	Fn16460(m, b, 9536)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto p
w:
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	Fn15841(m, ch, 8985010, 1000)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	Fn15841(m, cj, 8985010, 1001)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if T != 0 {
		goto at
	}
au:
	Fn15841(m, E, 8985010, 1004)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto i
U:
	aV = base.B2i32(uint32(o) <= 13)
	goto V
W:
	switch N - 1 {
	case 0:
		goto av
	case 1:
		goto aw
	case 2:
		goto ax
	case 3:
		goto ay
	case 4:
	case 5:
		goto az
	default:
		i = c
		j = N
		k = d
		l = e
		n = f
		goto b
	}
	if o == 34 {
		goto aA
	}
	bl = 5
aB:
	i = c
	j = bl
	k = d
	l = e
	n = f
	goto b
aC:
	i = c
	j = 6
	k = d
	l = e
	n = 4
	goto b
x:
	i = bj
	j = 3
	k = bk
	l = 0
	n = f
	goto b
ay:
	switch o - 34 {
	case 0:
		i = c
		j = 5
		k = d
		l = e
		n = f
		goto b
	default:
		goto ai
	case 6:
		goto aC
	case 25:
		goto aD
	}
ax:
	Y = 1
	J = o
	Z = c
	u = h
	K = d
	aa = e
	ab = f
	goto q
az:
	if o != 41 {
		goto aE
	}
	a7 = f
aF:
	i = c
	j = a7
	k = d
	l = e
	n = f
	goto b
aw:
	switch o - 40 {
	case 0:
		goto aG
	default:
		i = c
		j = 2
		k = d
		l = e
		n = f
		goto b
	case 19:
		goto aH
	}
av:
	Y = 0
	J = o
	Z = c
	u = h
	K = d
	aa = e
	ab = f
	goto q
aG:
	i = c
	j = 6
	k = d
	l = e
	n = 2
	goto b
aH:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aW)
	w = d
aI:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ag == 0 {
		goto j
	}
	if ag == 34 {
		goto aJ
	}
	bW = Fn15798(m, base.I32_extend8_s(ag), 8)
	a = m.M
	if bW != 0 {
		goto aK
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bX == 0 {
		goto j
	}
	q = w
aL:
	ah = Fn27955(m, q)
	a = m.M
	if ah <= 0 {
		O = aW
		goto k
	}
	aY = q + ah
	aZ = aY - 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if a0 != 34 {
		goto aM
	}
	a4 = aY
	a5 = aZ
aN:
	if a4-2 == q {
		O = 0
		goto k
	}
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(bZ)
aO:
	O = q
k:
	a6 = O
aP:
	P = Fn14505(m, e, a6)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if P == 0 {
		goto i
	}
	b1 = Fn16457(m, b, P)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	if b1 == 0 {
		E = P
		goto w
	}
	bj = P
	bk = h + 1
	goto x
j:
	a6 = 0
	goto aP
aJ:
	aX = w + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if bV != 0 {
		q = aX
		goto aL
	}
	goto j
aK:
	w = w + 1
	goto aI
aM:
	B = q + ah - 2
	a1 = a0
aQ:
	bY = Fn15798(m, base.I32_extend8_s(a1), 8)
	a = m.M
	if bY == 0 {
		goto aO
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(B+1))) = uint8(a2)
	if uint32(B) < uint32(q) {
		O = a2
		goto k
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ai = B - 1
	if a3 != 34 {
		B = ai
		a1 = a3
		goto aQ
	}
	a4 = ai + 2
	a5 = ai + 1
	goto aN
aE:
	a7 = 6
	goto aF
aD:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(a8)
	x = d
aR:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aj == 0 {
		goto l
	}
	if aj == 34 {
		goto aS
	}
	b4 = Fn15798(m, base.I32_extend8_s(aj), 8)
	a = m.M
	if b4 != 0 {
		goto aT
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b5 == 0 {
		goto l
	}
	r = x
aU:
	ak = Fn27955(m, r)
	a = m.M
	if ak <= 0 {
		Q = a8
		goto m
	}
	ba = r + ak
	bb = ba - 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if bc != 34 {
		goto aV
	}
	bg = ba
	bh = bb
aW:
	if bg-2 == r {
		Q = 0
		goto m
	}
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(b7)
aX:
	Q = r
m:
	bi = Q
aY:
	Fn14506(m, c, e, bi)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	bj = c
	bk = af + 2
	goto x
l:
	bi = 0
	goto aY
aS:
	a9 = x + 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if b3 != 0 {
		r = a9
		goto aU
	}
	goto l
aT:
	x = x + 1
	goto aR
aV:
	C = r + ak - 2
	bd = bc
aZ:
	b6 = Fn15798(m, base.I32_extend8_s(bd), 8)
	a = m.M
	if b6 == 0 {
		goto aX
	}
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(C+1))) = uint8(be)
	if uint32(C) < uint32(r) {
		Q = be
		goto m
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	al = C - 1
	if bf != 34 {
		C = al
		bd = bf
		goto aZ
	}
	bg = al + 2
	bh = al + 1
	goto aW
aA:
	bl = 4
	goto aB
X:
	y = d
a0:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if am == 0 {
		goto n
	}
	if am == 34 {
		goto a1
	}
	ca = Fn15798(m, base.I32_extend8_s(am), 8)
	a = m.M
	if ca != 0 {
		goto a2
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cb == 0 {
		goto n
	}
	s = y
a3:
	an = Fn27955(m, s)
	a = m.M
	if an <= 0 {
		R = 0
		goto o
	}
	bn = s + an
	bo = bn - 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if bp != 34 {
		goto a4
	}
	bt = bn
	bu = bo
a5:
	if bt-2 == s {
		R = 0
		goto o
	}
	cd = 0
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(cd)
a6:
	R = s
o:
	bv = R
a7:
	S = Fn14505(m, e, bv)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if S == 0 {
		goto i
	}
	cf = Fn16457(m, b, S)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	if cf != 0 {
		as = S
		goto s
	}
	E = S
	goto w
n:
	bv = 0
	goto a7
a1:
	bm = y + 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if b9 != 0 {
		s = bm
		goto a3
	}
	goto n
a2:
	y = y + 1
	goto a0
a4:
	D = s + an - 2
	bq = bp
a8:
	cc = Fn15798(m, base.I32_extend8_s(bq), 8)
	a = m.M
	if cc == 0 {
		goto a6
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(D+1))) = uint8(br)
	if uint32(D) < uint32(s) {
		R = br
		goto o
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ao = D - 1
	if bs != 34 {
		D = ao
		bq = bs
		goto a8
	}
	bt = ao + 2
	bu = ao + 1
	goto a5
at:
	if T != 0 {
		goto a9
	}
ba:
	Fn16460(m, T, 9542)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto au
a9:
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = 9541
	goto ba
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9535
	goto as
g:
	bF = 0
	goto aq
ak:
	bw = z + 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if co != 0 {
		t = bw
		goto am
	}
	goto g
al:
	z = z + 1
	goto aj
an:
	F = t + aq - 2
	bA = bz
bb:
	cr = Fn15798(m, base.I32_extend8_s(bA), 8)
	a = m.M
	if cr == 0 {
		goto ap
	}
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(F+1))) = uint8(bB)
	if uint32(F) < uint32(t) {
		U = bB
		goto h
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ar = F - 1
	if bC != 34 {
		F = ar
		bA = bC
		goto bb
	}
	bD = ar + 2
	bE = ar + 1
	goto ao
Z:
	bH = -1
	goto aa
ac:
	bK = -1
	goto ad
}
func Fn14950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, b, ak, B, C, n, o, p, i, D, q, j, k, l, E, F int32
	var c, G, al, H, I, am, J, an, r, K, s, L, ao, ap, N, aq int32
	var ar, O, P, t, h, Q, d, R, as, S, T, at, U, au, u, V int32
	var v, W, av, aw, X, ax, ay, az, aA, Y, aB, Z, aa, f, e, ab int32
	var ac, ad, aC, ae, af, aD, w, ag, x, aE, ah, aF, y, ai, z, aj int32
	var g int32
	A = 0
	b = Fn14947(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if b == 0 {
		g = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+580))
	C = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if B == C {
		g = A
		goto a
	}
	n = b + 512
	o = b + 384
	p = b + 448
	i = b + 128
	D = b - -64
	q = b + 256
	j = b + 192
	k = b + 320
	l = C
	E = B
d:
	F = 2
	c = l << (uint(F) % 32)
	G = b + c
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if al&F != 0 {
		goto e
	}
	h = base.I32_rem_s(E+1, int32(16))
	Q = 2
	d = h << (uint(Q) % 32)
	R = b + d
	as = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if as&Q != 0 {
		goto f
	}
	if l0 == 2 {
		goto g
	}
	Y = i + h<<2
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = 0
	if l0 == Z {
		goto h
	}
	aa = Z
i:
	f = h
	e = aB
	ab = aa
j:
	if l1 != 0 {
		goto k
	}
l:
	if l2 != 0 {
		goto m
	}
n:
	if l3 != 0 {
		goto o
	}
p:
	if l5 != 0 {
		goto q
	}
r:
	if l4 == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j+f<<2)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ai
	if ai != 0 {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9355702
	if l5 == 0 {
		g = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	g = e
a:
	return g
b:
	return 0
t:
	return 0
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if aj != z {
		l = z
		E = aj
		goto d
	}
	goto t
e:
	H = c + j
	I = c + k
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am&1 != 0 {
		goto u
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	*(*int32)(unsafe.Add(a, uint32(c+q))) = r
	K = r
v:
	*(*int32)(unsafe.Add(a, uint32(I))) = K
w:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = s
	*(*int32)(unsafe.Add(a, uint32(c+D))) = s
	*(*int32)(unsafe.Add(a, uint32(c+i))) = s
	*(*int32)(unsafe.Add(a, uint32(c+p))) = -1
	L = c + o
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn15841(m, ao, 8744670, 109)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = c + n
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn15841(m, aq, 8744670, 111)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	O = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if P <= O {
		goto x
	}
	t = P - 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = t
	z = t
	goto c
u:
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	if J == 0 {
		goto w
	}
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(an)
	K = 1
	goto v
x:
	t = 15
	goto y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = h
	S = d + j
	T = d + k
	at = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if at&1 != 0 {
		goto z
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = u
	*(*int32)(unsafe.Add(a, uint32(d+q))) = u
	V = u
A:
	*(*int32)(unsafe.Add(a, uint32(T))) = V
B:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	*(*int32)(unsafe.Add(a, uint32(d+D))) = v
	*(*int32)(unsafe.Add(a, uint32(d+i))) = v
	*(*int32)(unsafe.Add(a, uint32(d+p))) = -1
	W = d + o
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	Fn15841(m, av, 8744670, 109)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = d + n
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	Fn15841(m, ax, 8744670, 111)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+576))
	z = az
	goto c
z:
	U = *(*int32)(unsafe.Add(a, uint32(S)))
	if U == 0 {
		goto B
	}
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(au)
	V = 1
	goto A
g:
	aA = *(*int32)(unsafe.Add(a, uint32(i+l<<2)))
	f = l
	e = aA
	ab = 0
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = h
	aa = 1
	goto i
k:
	ac = *(*int32)(unsafe.Add(a, uint32(o+f<<2)))
	if ac != 0 {
		goto C
	}
	ad = 9355702
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	goto l
C:
	ad = ac
	goto D
m:
	aC = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aC
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(n+f<<2)))
	if ae != 0 {
		goto E
	}
	af = 9355702
F:
	*(*int32)(unsafe.Add(a, uint32(l3))) = af
	goto p
E:
	af = ae
	goto F
q:
	aD = *(*int32)(unsafe.Add(a, uint32(k+f<<2)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aD
	goto r
s:
	if ab == 0 {
		g = e
		goto a
	}
	w = f << 2
	ag = j + w
	x = w + k
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aE&1 == 0 {
		y = 0
		*(*int32)(unsafe.Add(a, uint32(ag))) = y
		*(*int32)(unsafe.Add(a, uint32(w+q))) = y
		*(*int32)(unsafe.Add(a, uint32(x))) = y
		return e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah == 0 {
		g = e
		goto a
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	return e
}
func Fn15336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, e, G, H, w, I, x, J, K, L, N, y, z int32
	var f, A, g, l, n, b, h, c, i, u, d, B, v, o, p, C int64
	var O, j, P, k, Q, q, R, r, S, T, s, aq, U, D, E, V int64
	var W, X, Y, Z, aa, ab, ar, ac, ad, t, as, ae, af, at, ag, ah int64
	var ai, au, aj, ak, al, av, aw, am, an, ax, ao, ap, ay, az int64
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = 1
	f = base.I64_extend_i32_s(F << (uint(e) % 32))
	A = base.I64_extend_i32_s(F)
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g = base.I64_extend_i32_s(G)
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = base.I64_extend_i32_s(H << (uint(e) % 32))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = base.I64_extend_i32_s(w << (uint(e) % 32))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = base.I64_extend_i32_s(I << (uint(e) % 32))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = base.I64_extend_i32_s(x)
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = base.I64_extend_i32_s(J << (uint(e) % 32))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	L = 19
	i = base.I64_extend_i32_s(K * L)
	u = base.I64_extend_i32_s(K)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = 38
	d = base.I64_extend_i32_s(N * y)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	B = base.I64_extend_i32_s(z << (uint(e) % 32))
	v = base.I64_extend_i32_s(w)
	o = base.I64_extend_i32_s(H)
	p = base.I64_extend_i32_s(z * y)
	C = base.I64_extend_i32_s(z)
	O = b*f + o*o + c*g + p*C + i*base.I64_extend_i32_s(x<<(uint(e)%32)) + d*n
	j = 33554432
	P = O + j
	k = 26
	Q = b*g + l*A + v*c + i*B + d*h + P>>(uint(k)%64)
	q = 16777216
	R = Q + q
	r = 25
	S = f*A + g*l + n*b + h*c + i*u + d*B + R>>(uint(r)%64)
	T = S + j
	s = 4227858432
	aq = S - T&s
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(aq)
	U = base.I64_extend_i32_s(I)
	D = base.I64_extend_i32_s(x * L)
	E = base.I64_extend_i32_s(G << (uint(e) % 32))
	V = base.I64_extend_i32_s(J)
	W = base.I64_extend_i32_s(w*y)*v + V*V + D*E + f*p + i*l + b*d
	X = W + j
	Y = n*D + c*U + g*p + i*f + d*o + X>>(uint(k)%64)
	Z = Y + q
	aa = c*o + b*U + D*h + n*p + i*E + d*f + Z>>(uint(r)%64)
	ab = aa + j
	ar = aa - ab&s
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(ar)
	ac = l*v + g*f + b*h + c*C + d*u + T>>(uint(k)%64)
	ad = ac + q
	t = 4261412864
	as = ac - ad&t
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(as)
	ae = c*A + b*o + h*p + i*n + d*g + ab>>(uint(k)%64)
	af = ae + q
	at = ae - af&t
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(at)
	ag = base.I64_extend_i32_s(N)
	ah = h*l + g*g + f*n + b*B + c*u + d*ag + ad>>(uint(r)%64)
	ai = ah + j
	au = ah - ai&s
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(au)
	aj = -67108864
	ak = O - P&aj + af>>(uint(r)%64)
	al = ak + j
	av = Q - R&t + int64(uint64(al)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(av)
	aw = ak - al&s
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(aw)
	am = f*h + v*E + l*C + b*u + c*ag + ai>>(uint(k)%64)
	an = am + q
	ax = am - an&t
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(ax)
	ao = W - X&aj + an>>(uint(r)%64)*19
	ap = ao + j
	ay = Y - Z&t + int64(uint64(ap)>>(uint(k)%64))
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(ay)
	az = ao - ap&s
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(az)
	return
}
func Fn16405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var as, e, j, b, at, au, av, I, aw, J, v, K, L, ax, ay, w int32
	var az, aA, aB, x, aC, i, y, k, aD, aE, N, O, P, Q, aF, aG int32
	var c, d, aH, z, aI, aJ, R, S, T, l, n, U, V, aK, o, aL int32
	var aM, W, X, aN, aO, aP, Y, Z, aQ, aR, aS, aa, ab, aT, aU, aV int32
	var A, B, ac, p, C, aW, aX, aY, D, ad, aZ, a0, ae, af, q, r int32
	var ag, ah, a1, s, a2, a3, ai, aj, a4, a5, a6, ak, al, a7, a8, a9 int32
	var am, an, ba, bb, bc, E, F, ao, ap, t, G, bd, be, bf, H, aq int32
	var ar, f, g, h, bg, bh, u int32
	as = m.G0
	e = as + -64
	m.G0 = e
	if l7 != 0 {
		goto g
	}
	j = 23438188
h:
	b = Fn15111(m, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if b <= 0 {
		goto i
	}
	J = 1
	v = l2 - J
	K = b << (uint(J) % 32)
	L = K ^ -1
	if v+L < l4 {
		goto j
	}
	if l2 <= K|1 {
		goto k
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i)
	y = l1 + b
	k = y + 1
	aD = Fn15032(m, l5, l6, k, i, j)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto d
	}
	N = v - l4
	O = N + L
	if O != 0 {
		goto l
	}
m:
	P = 1
	Q = l1 + P
	*(*uint8)(unsafe.Add(a, uint32(N+k+(b^-1)))) = uint8(P)
	if l4 != 0 {
		goto n
	}
o:
	aF = Fn16293(m, l0, Q, b, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF <= 0 {
		goto d
	}
	c = v - b
	d = Fn15838(m, c, 8978767, 126)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	if l8 != 0 {
		goto q
	}
	z = j
r:
	aI = Fn16406(m, d, c, Q, b, z)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI < 0 {
		f = c
		g = d
		h = i
		goto b
	}
	if c <= 0 {
		goto e
	}
	R = 3
	S = c & R
	T = 0
	if uint32(R) <= uint32(l2-b-2) {
		goto s
	}
	B = T
t:
	ac = S
	p = B + b + l1 + 1
	C = d + B
u:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aY = aW ^ aX
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aY)
	D = 1
	ad = ac - D
	if ad != 0 {
		ac = ad
		p = p + D
		C = C + D
		goto u
	}
e:
	aZ = Fn16406(m, e, b, k, c, z)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ < 0 {
		f = c
		g = d
		h = 0
		goto b
	}
	ae = b & 3
	af = 0
	if uint32(b) < 4 {
		F = af
		goto f
	}
	q = af
v:
	r = l1 + q
	ag = 1
	ah = r + ag
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	s = q + e
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	a3 = a1 ^ a2
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(a3)
	ai = 2
	aj = r + ai
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+ag))))
	a6 = a4 ^ a5
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(a6)
	ak = 3
	al = r + ak
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s+ai))))
	a9 = a7 ^ a8
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(a9)
	am = 4
	an = r + am
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(s+ak))))
	bc = ba ^ bb
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(bc)
	E = q + am
	if b&2147483644 != E {
		q = E
		goto v
	}
	if ae != 0 {
		F = E
		goto f
	}
	f = c
	g = d
	h = 1
b:
	Fn15844(m, e, 64)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15843(m, g, f, 8978767, 147)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	u = h
c:
	m.G0 = e - -64
	return u
g:
	j = l7
	goto h
a:
	return 0
i:
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8978767, 93, 8420578)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 4, 181, I, I)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = 0
	goto c
j:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8978767, 99, 8420578)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 4, 110, w, w)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	u = w
	goto c
k:
	Fn14959(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn14960(m, 8978767, 104, 8420578)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 4, 120, x, x)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	u = x
	goto c
d:
	ar = 0
	f = ar
	g = ar
	h = i
	goto b
l:
	base.MemoryFill(m, b+k, int32(0), O)
	goto m
n:
	base.MemoryCopy(m, l2+y-l4-b, l3, l4)
	goto o
p:
	f = c
	g = 0
	h = i
	goto b
q:
	z = l8
	goto r
s:
	l = T
w:
	n = l + y
	U = 1
	V = n + U
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	o = d + l
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aM)
	W = 2
	X = n + W
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o+U))))
	aP = aN ^ aO
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aP)
	Y = 3
	Z = n + Y
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o+W))))
	aS = aQ ^ aR
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aS)
	aa = 4
	ab = n + aa
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o+Y))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aV)
	A = l + aa
	if c&2147483644 != A {
		l = A
		goto w
	}
	if S == 0 {
		goto e
	}
	B = A
	goto t
f:
	ao = 1
	ap = ae
	t = l1 + F + ao
	G = F + e
x:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bf = bd ^ be
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bf)
	H = 1
	aq = ap - H
	if aq != 0 {
		ap = aq
		t = t + H
		G = G + H
		goto x
	}
	f = c
	g = d
	h = ao
	goto b
}
func Fn16931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, x, y, V, z, A, e, j, k, W, X, Y, d, Z, aa int32
	var ab, B, ac, ad, ae, C, s, l, af, ag, ah, g, f, ai, aj, ak int32
	var D, al, am, an, E, F, ao, ap, aq, ar, G, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, H, h, i, aI, I int32
	var t, n, aJ, aK, aL, o, aM, J, u, p, aN, aO, aP, q, aQ, aR int32
	var K, L, aS, aT, N, aU, aV, aW, aX, aY, aZ, a0, O, a1, a2, a3 int32
	var a4, P, a5, a6, a7, a8, a9, ba, v, bb, bc, bd, be, bf, Q, bg int32
	var r, bh, bi, bj, bk, bl, w, R, bm, bn, bo, bp, S, bq, br, T int32
	var bs, bt, bu, c int32
	_ = aS
	U = m.G0
	b = U - 160
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if y == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	z = V
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if A != 0 {
		f = A
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j = z - 1
	if j <= x {
		goto p
	}
	C = 1
	s = x + C
	l = 0
	if e == l {
		g = l
		goto d
	}
	if s < 0 {
		g = l
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if af <= s {
		g = l
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+s<<2)))
	g = ah
d:
	if g == 0 {
		c = C
		goto b
	}
	f = g
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if ai != 0 {
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+132)))
	if aj&2 == 0 {
		goto i
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f)+136)))
	if ak&2 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 35
	D = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	am = m.T0[al].(func(*base.Module, int32, int32) int32)(m, D, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		c = D
		goto b
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if E&128 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 44
	F = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, F, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		c = F
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	G = ar
r:
	if G&8 != 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	base.MemoryFill(m, b+4, int32(0), int32(156))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if at != 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = Fn16926(m, b+4, au, as, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn16941(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aD != 0 {
		goto s
	}
	aG = Fn16907(m, b+4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	H = aG
t:
	if 0 < H {
		goto u
	}
	K = 1
v:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L != 0 {
		goto w
	}
x:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N != 0 {
		goto y
	}
z:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn16900(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn16528(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn15812(m, 5, b+4, b+132)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if K == 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 54
	O = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, O, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		c = O
		goto b
	}
j:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if a4&2 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 41
	P = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a6 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, P, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		c = P
		goto b
	}
h:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if a8&64 != 0 {
		goto l
	}
	a9 = Fn16916(m, l0, l1, 1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto l
	}
	c = 0
b:
	m.G0 = b + 160
	return c
n:
	z = -1
	goto o
p:
	k = 0
	if e == k {
		d = k
		goto e
	}
	if j < 0 {
		d = k
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W <= j {
		d = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X+j<<2)))
	d = Y
e:
	if d == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 33
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, B, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		f = d
		goto c
	}
	c = B
	goto b
A:
	c = 0
	goto b
a:
	return 0
q:
	G = E
	goto r
s:
	aE = Fn16906(m, b+4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	H = aE
	goto t
u:
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if i == 0 {
		goto B
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	I = aI
C:
	t = I - 1
	n = 0
	if i == n {
		o = n
		goto f
	}
	if t < 0 {
		o = n
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if aJ <= t {
		o = n
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+t<<2)))
	o = aL
f:
	if h == 0 {
		goto D
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	J = aM
E:
	u = J - 1
	p = 0
	if h == p {
		q = p
		goto g
	}
	if u < 0 {
		q = p
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if aN <= u {
		q = p
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+u<<2)))
	q = aP
g:
	aQ = Fn16828(m, o, q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	K = base.B2i32(aQ != 0)
	goto v
B:
	I = -1
	goto C
D:
	J = -1
	goto E
w:
	aS = m.T0[L].(func(*base.Module, int32) int32)(m, b+4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto x
y:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto z
F:
	Fn16941(m, N)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto G
l:
	v = Fn16834(m, f)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if v == 0 {
		goto H
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	bg = m.G0
	r = bg - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	if Q&196608 != 0 {
		goto I
	}
	w = 0
J:
	m.G0 = r + 16
	if w != 0 {
		goto K
	}
L:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	S = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if S != 0 {
		goto M
	}
	T = 0
N:
	if T <= 0 {
		goto O
	}
m:
	c = 1
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 6
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c = base.B2i32(bd != 0)
	goto b
I:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bi = Fn16077(m, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn16838(m, v, bi, r+12)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	w = bk
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = w
	R = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, R, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		c = R
		goto b
	}
	goto L
M:
	bq = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l1, v)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	T = bq
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 8
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bt = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		c = 0
		goto b
	}
	goto m
	goto m
}
func Fn17088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, X, J, L, c, d, u, l, n, o, p, q, r, s, v, w int32
	var x, y, z, A, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var I, ak, al, am, e, B, C, D, E, F, G, H, f, g, h, i int32
	var j, k, N, O, P, an, ao, ap, K, aq, ar, as, at, au, Q, av int32
	var R, aw, ax, S, ay, az, T, U, V, aA, aB, W, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, t int32
	b = 0
	X = m.G0
	J = X - 16
	m.G0 = J
	if l0 == b {
		t = b
		goto b
	}
	if l1 == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L == 0 {
		goto f
	}
	c = l1
	d = L
	u = b
	l = b
	n = b
	o = b
	p = b
	q = b
	r = b
	s = b
	v = b
	w = b
	x = b
	y = b
	z = b
	A = b
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch Y - 100 {
	case 0:
		goto n
	default:
		e = u
		B = l
		C = n
		D = o
		E = p
		F = q
		G = r
		H = s
		f = v
		g = w
		h = x
		i = y
		j = z
		k = A
	case 5:
		goto o
	case 9:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 16:
		goto s
	}
d:
	N = c + 20
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O != 0 {
		c = N
		d = O
		u = e
		l = B
		n = C
		o = D
		p = E
		q = F
		r = G
		s = H
		v = f
		w = g
		x = h
		y = i
		z = j
		A = k
		goto m
	}
	if e == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if an == 4 {
		goto t
	}
	ao = Fn15909(m, e, P)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto g
	}
	t = 0
b:
	m.G0 = J + 16
	return t
f:
	t = 1
	goto b
c:
	e = u
	B = l
	C = n
	D = o
	E = p
	F = q
	G = r
	H = s
	f = v
	g = w
	h = x
	i = y
	j = z
	k = A
	goto d
e:
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8966988, I, 8613700)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	Fn14961(m, 57, 252, 8908320, J)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	t = 0
	goto b
s:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ae != 108 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if af != 115 {
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if ag != 45 {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch ah - 99 {
	case 0:
		goto u
	default:
		e = u
		B = l
		C = n
		D = o
		E = p
		F = q
		G = r
		H = s
		f = v
		g = w
		h = x
		i = y
		j = z
		k = A
		goto d
	case 11:
		goto v
	}
r:
	ad = Fn27948(m, 8852562, d+1)
	a = m.M
	if ad != 0 {
		goto c
	}
	if l == 0 {
		e = c
		B = c
		C = n
		D = o
		E = p
		F = q
		G = r
		H = s
		f = v
		g = w
		h = x
		i = y
		j = z
		k = A
		goto d
	}
	I = 118
	goto e
q:
	ac = Fn27948(m, 8714665, d+1)
	a = m.M
	if ac != 0 {
		goto c
	}
	if n == 0 {
		e = u
		B = l
		C = c
		D = o
		E = p
		F = q
		G = r
		H = s
		f = v
		g = w
		h = x
		i = c
		j = z
		k = A
		goto d
	}
	I = 107
	goto e
p:
	ab = Fn27948(m, 8445218, d+1)
	a = m.M
	if ab != 0 {
		goto c
	}
	if o == 0 {
		e = u
		B = l
		C = n
		D = c
		E = p
		F = q
		G = r
		H = s
		f = v
		g = w
		h = c
		i = y
		j = z
		k = A
		goto d
	}
	I = 96
	goto e
o:
	aa = Fn27948(m, 8654698, d+1)
	a = m.M
	if aa != 0 {
		goto c
	}
	if p == 0 {
		e = u
		B = l
		C = n
		D = o
		E = c
		F = q
		G = r
		H = s
		f = v
		g = c
		h = x
		i = y
		j = z
		k = A
		goto d
	}
	I = 85
	goto e
n:
	Z = Fn27948(m, 8445567, d+1)
	a = m.M
	if Z != 0 {
		goto c
	}
	if s == 0 {
		e = u
		B = l
		C = n
		D = o
		E = p
		F = q
		G = r
		H = c
		f = c
		g = w
		h = x
		i = y
		j = z
		k = A
		goto d
	}
	I = 61
	goto e
v:
	aj = Fn27948(m, 8668735, d+5)
	a = m.M
	if aj != 0 {
		goto c
	}
	if q == 0 {
		e = u
		B = l
		C = n
		D = o
		E = p
		F = c
		G = r
		H = s
		f = v
		g = w
		h = x
		i = y
		j = z
		k = c
		goto d
	}
	I = 156
	goto e
u:
	ai = Fn27948(m, 8668675, d+5)
	a = m.M
	if ai != 0 {
		goto c
	}
	if r == 0 {
		e = u
		B = l
		C = n
		D = o
		E = p
		F = q
		G = c
		H = s
		f = v
		g = w
		h = x
		i = y
		j = c
		k = A
		goto d
	}
	I = 145
	goto e
a:
	return 0
g:
	if f == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R != 0 {
		goto w
	}
	S = 9355702
x:
	ay = Fn15927(m, f, S)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto i
	}
	t = 0
	goto b
y:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8986340, 409, 8530475)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 57, 786691, Q, Q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto g
h:
	aq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ar = Fn15927(m, e, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto g
	}
	t = 0
	goto b
z:
	K = 23592064
	goto h
A:
	K = 23592056
	goto h
t:
	switch P - 1 {
	case 0:
		K = 23592048
		goto h
	default:
		goto y
	case 2:
		goto A
	case 3:
		goto z
	}
i:
	if h == 0 {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if T != 0 {
		V = T
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U != 0 {
		V = U
		goto k
	}
	W = 9355702
B:
	aC = Fn15927(m, h, W)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto j
	}
	t = 0
	goto b
w:
	aw = Fn15109(m, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	S = aw
	goto x
j:
	if i == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aG = Fn15936(m, i, aE, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto l
	}
	t = 0
	goto b
k:
	aA = Fn15109(m, V)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	W = aA
	goto B
l:
	if j == 0 {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aJ = Fn15914(m, j, aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		t = 0
		goto b
	}
C:
	if k == 0 {
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aM = Fn15914(m, k, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		t = 0
		goto b
	}
D:
	if g == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aP = Fn15914(m, g, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto f
	}
	t = 0
	goto b
}
func Fn17204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, ad, b, I, ae, g, d, af, c, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, J, aw, u, h, K, L, N int32
	var v, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, O, ba, bb, bc, i, w, x, y int32
	var P, Q, bd, be, bf, bg, R, z, A, j, S, T, bh, U, bi, bj int32
	var B, bk, bl, bm, C, D, V, bn, bo, bp, k, W, X, Y, E, bq int32
	var Z, br, aa int32
	var ab, ac, bs, e, l, n, o, p, q, r, s, f, bt, bu, F, G int64
	var H, bv, bw int64
	t = 0
	ad = m.G0
	b = ad - 112
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	ae = I & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(ae)
	if I&40 != 8 {
		goto b
	}
	aa = t
c:
	m.G0 = b + 112
	return aa
b:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = 3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(l3) << (uint(ac) % 64)
	bs = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+20)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bs << (uint(ac) % 64)
	g = l0 + 152
	d = l0 + 92
	af = m.G0
	c = af - 16
	m.G0 = c
	if d&7 != 0 {
		goto d
	}
	bt = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int64)(unsafe.Add(a, uint32(d)))
	F = bt
	G = bu
e:
	H = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F<<63 | int64(uint64(G)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = (0-G&H)&-2233785415175766016 ^ int64(uint64(F)>>(uint(H)%64))
	Fn17176(m, g, c)
	a = m.M
	m.G0 = c + 16
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J != 0 {
		goto f
	}
g:
	u = l3 & -16
	if u != 0 {
		goto h
	}
i:
	h = l3 & 15
	if h != 0 {
		goto j
	}
k:
	N = b + 32
	v = 16
	Fn17209(m, g, N, b+48, v)
	a = m.M
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	az = ax ^ ay
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+141)))
	aC = aA ^ aB
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+142)))
	aF = aD ^ aE
	*(*uint8)(unsafe.Add(a, uint32(b)+34)) = uint8(aF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	aI = aG ^ aH
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+144)))
	aL = aJ ^ aK
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(aL)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+145)))
	aO = aM ^ aN
	*(*uint8)(unsafe.Add(a, uint32(b)+37)) = uint8(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+146)))
	aR = aP ^ aQ
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+147)))
	aU = aS ^ aT
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+148)))
	aX = aV ^ aW
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+149)))
	a0 = aY ^ aZ
	*(*uint8)(unsafe.Add(a, uint32(b)+41)) = uint8(a0)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+150)))
	a3 = a1 ^ a2
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(a3)
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	a6 = a4 ^ a5
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(a6)
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	a8 = a7 & 127
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = Fn15065(m, a9, l0+108, b+12, N, v)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+115))
	*(*int64)(unsafe.Add(a, uint32(b)+71)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+123)))
	bc = bb | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(bc)
	if l3 != 0 {
		goto l
	}
	E = base.B2i32(O == 0)
m:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	if E != 0 {
		goto n
	}
	Z = 12
o:
	br = bq&243 | Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(br)
	aa = E ^ 1
	goto c
d:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(an)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(ap)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(at)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(av)
	e = *(*int64)(unsafe.Add(a, uint32(c)))
	l = 56
	n = 65280
	o = 40
	p = 16711680
	q = 24
	r = 4278190080
	s = 8
	f = *(*int64)(unsafe.Add(a, uint32(c)+8))
	F = e<<(uint(l)%64) | e&n<<(uint(o)%64) | (e&p<<(uint(q)%64) | e&r<<(uint(s)%64)) | (int64(uint64(e)>>(uint(s)%64))&r | int64(uint64(e)>>(uint(q)%64))&p | (int64(uint64(e)>>(uint(o)%64))&n | int64(uint64(e)>>(uint(l)%64))))
	G = f<<(uint(l)%64) | f&n<<(uint(o)%64) | (f&p<<(uint(q)%64) | f&r<<(uint(s)%64)) | (int64(uint64(f)>>(uint(s)%64))&r | int64(uint64(f)>>(uint(q)%64))&p | (int64(uint64(f)>>(uint(o)%64))&n | int64(uint64(f)>>(uint(l)%64))))
	goto e
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn17209(m, g, b+32, J, (aw+15)&-16)
	a = m.M
	goto g
h:
	Fn17209(m, g, b+32, l1, u)
	a = m.M
	goto i
j:
	K = 16 - h
	if K != 0 {
		goto p
	}
q:
	if h != 0 {
		goto r
	}
s:
	L = 16
	Fn17209(m, g, b+32, b+L, L)
	a = m.M
	goto k
p:
	base.MemoryFill(m, b+16|h, int32(0), K)
	goto q
r:
	base.MemoryCopy(m, b+16, l1+u, h)
	goto s
a:
	return 0
l:
	i = l3
	w = t
	x = l1
	y = l2
	P = t
t:
	Q = 16
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	be = Fn15065(m, bd, b+96, b+92, b - -64, Q)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg + 1
	if 2 <= uint32(i) {
		goto u
	}
	D = 0
v:
	V = D + w
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+96+D))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1+V))))
	bp = bn ^ bo
	*(*uint8)(unsafe.Add(a, uint32(l2+V))) = uint8(bp)
w:
	k = 16
	W = P | base.B2i32(be == 0)
	X = w + k
	if uint32(X) < uint32(l3) {
		i = i - k
		w = X
		x = x + k
		y = y + k
		P = W
		goto t
	}
	Y = 0
	E = base.B2i32(O == Y) | base.B2i32(W != Y)
	goto m
u:
	R = 1
	if uint32(i) <= uint32(R) {
		goto x
	}
	z = i
y:
	if 16 <= uint32(z) {
		goto z
	}
	A = z
A:
	j = 0
B:
	S = j + y
	T = b + 96 + j
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = j + x
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bj = bh ^ bi
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bj)
	B = 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(T+B))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(U+B))))
	bm = bk ^ bl
	*(*uint8)(unsafe.Add(a, uint32(S+B))) = uint8(bm)
	C = j + 2
	if A&30 != C {
		j = C
		goto B
	}
	if A&1 == 0 {
		goto w
	}
	D = C
	goto v
x:
	z = R
	goto y
z:
	A = 16
	goto A
n:
	Z = 8
	goto o
}
func Fn18590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, ab, f, ac, ad, ae, af, ag, C, ah, ai, aj, ak, D, al, E int32
	var am, F, an, G, ao, j, ap, aq, ar, H, as, s, I, k, l, at int32
	var au, J, av, n, aw, ax, ay, b, az, o, p, q, K, i, aA, aB int32
	var aC, aD, aE, aF, aG, aH, g, L, x, N, aI, aJ, aK, aL, aM, aN int32
	var O, t, r, aO, u, aP, aQ, P, Q, aR, aS, aT, R, S, aU, aV int32
	var aW, T, U, aX, aY, aZ, y, z, v, A, V, a0, a1, a2, B, W int32
	var X, Y, c, d, a3, a4, h int32
	var w, Z, aa int64
	e = 0
	ab = m.G0
	f = ab - 80
	m.G0 = f
	ac = Fn18591(m, l0, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == 0 {
		h = e
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ae == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ai == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Fn15111(m, E)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if j <= 0 {
		h = e
		goto c
	}
	if l2 != -1 {
		goto e
	}
	if j != 1 {
		goto e
	}
	Fn14959(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn14960(m, 8988538, 469, 8778099)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	H = 0
	Fn14961(m, 57, 105, H, H)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	h = e
c:
	m.G0 = f + 80
	return h
a:
	return 0
h:
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8988538, 316, 8778095)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 57, 130, C, C)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = e
	goto c
i:
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8988538, 321, 8778095)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = 0
	Fn14961(m, 57, 131, D, D)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = e
	goto c
e:
	if am != 0 {
		goto j
	}
	if w != 0 {
		goto f
	}
	k = 123
	l = 298
d:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8988538, l, 8914036)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 57, k, J, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	h = e
	goto c
f:
	n = Fn15715(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if n == 0 {
		h = e
		goto c
	}
	ax = Fn15711(m, n, ao, G, E)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		c = e
		d = e
		goto b
	}
	b = Fn15715(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	o = l1
	p = l2
	q = 1
m:
	K = 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(K)%32)) ^ base.I32_rotr(q, K)
	i = 0
	aA = Fn15717(m, b, n)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		c = b
		d = i
		goto b
	}
	aC = Fn15712(m, b, an, F)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		c = b
		d = i
		goto b
	}
	aE = Fn15712(m, b, f+12, 4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		c = b
		d = i
		goto b
	}
	aG = Fn15713(m, b, f+16, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		c = b
		d = i
		goto b
	}
	if p < j {
		goto n
	}
	g = j
o:
	if g != 0 {
		goto p
	}
q:
	if 2 <= uint64(w) {
		goto r
	}
s:
	X = 1
	Y = p - g
	if Y != 0 {
		o = o + g
		p = Y
		q = q + X
		goto m
	}
	c = b
	d = X
b:
	Fn15716(m, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15716(m, n)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	h = d
	goto c
j:
	s = 294
	if G == 0 {
		goto t
	}
	I = 112
	if uint32(l2<<3) < uint32(I) {
		goto u
	}
	if F < 16 {
		k = I
		l = s
		goto d
	}
	if 1000 <= uint64(w) {
		goto f
	}
	k = 123
	l = s
	goto d
t:
	k = 254
	l = s
	goto d
u:
	k = 171
	l = s
	goto d
k:
	c = 0
	d = e
	goto b
l:
	c = b
	d = 1
	goto b
n:
	g = p
	goto o
p:
	base.MemoryCopy(m, o, f+16, g)
	goto q
r:
	L = 1
	if g <= L {
		goto v
	}
	x = g
w:
	N = x & 3
	Z = 1
x:
	aI = Fn15717(m, b, n)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		c = b
		d = i
		goto b
	}
	aK = Fn15712(m, b, f+16, j)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		c = b
		d = i
		goto b
	}
	aM = Fn15713(m, b, f+16, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		c = b
		d = i
		goto b
	}
	if p <= 0 {
		goto g
	}
	O = 0
	if 4 <= g {
		goto y
	}
	z = O
z:
	v = o + z
	A = f + 16 + z
	V = N
A:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a2 = a0 ^ a1
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(a2)
	B = 1
	W = V - B
	if W != 0 {
		v = v + B
		A = A + B
		V = W
		goto A
	}
g:
	aa = Z + 1
	if aa != w {
		Z = aa
		goto x
	}
	goto s
v:
	x = L
	goto w
y:
	t = O
B:
	r = o + t
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	u = f + 16 + t
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aQ = aO ^ aP
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aQ)
	P = 1
	Q = r + P
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u+P))))
	aT = aR ^ aS
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(aT)
	R = 2
	S = r + R
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(u+R))))
	aW = aU ^ aV
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aW)
	T = 3
	U = r + T
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(u+T))))
	aZ = aX ^ aY
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aZ)
	y = t + 4
	if x&2147483644 != y {
		t = y
		goto B
	}
	if N == 0 {
		goto g
	}
	z = y
	goto z
}
func Fn19931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, p, g, q, e, h, r, i, j, k, s, t, y, z, A int32
	var B, C, D, E, F, c, G, H, I, J, K, u, f, l, v, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var d, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, n, o, ax, w int32
	_, _, _, _ = W, Y, ao, aq
	x = m.G0
	b = x - 304
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if p <= 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = p - 1
	e = q
	h = g + q<<4
n:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto f
	}
	i = r
	j = l2
o:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == s {
		goto p
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[51]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[51]))))
	if J != K {
		goto f
	}
q:
	u = 1
	i = i + u
	j = j + u
	goto o
g:
	m.G0 = b + 304
	return w
e:
	ax = *(*int32)(unsafe.Add(a, uint32(o+n<<4)+4))
	w = ax
	goto g
h:
	w = 0
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn19930(m, l0, 1, 8567374, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto h
r:
	if 0 <= e {
		n = e
		o = g
		goto e
	}
	goto c
s:
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		goto d
	}
	if l0 == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ad) <= uint32(d) {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(ae) <= uint32(d) {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(d) < uint32(ag) {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = d
d:
	Fn19936(m, b+20)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = 1
	o = av
	goto e
b:
	Fn19936(m, b+20)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto h
k:
	S = *(*int32)(unsafe.Add(a, _consts[52]))
	if S != 0 {
		goto u
	}
v:
	aa = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[aa].(func(*base.Module, int32))(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if Q == 0 {
		goto k
	}
	Fn19856(m, l0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
w:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(O) {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	goto b
f:
	if e != 0 {
		goto m
	}
	f = 0
x:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f))))
	if l == v {
		goto y
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[51]))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[51]))))
	if L != N {
		goto m
	}
z:
	f = f + 1
	goto x
p:
	if k != 0 {
		goto q
	}
	if e != 1 {
		goto r
	}
	t = 0
	base.MemoryFill(m, b+24, t, int32(132))
	base.MemoryFill(m, b+228, t, int32(76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = b + 20
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if z != 0 {
		goto A
	}
B:
	B = Fn19935(m, b+20)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn19930(m, l0, E, 8580213, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c == 0 {
		goto b
	}
	if l0 == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(G) <= uint32(c) {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(c) < uint32(H) {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto b
A:
	Fn19917(m, b+20, 8397341, 0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto B
	}
a:
	return 0
m:
	if 0 < e {
		e = e - 1
		h = h - 16
		goto n
	}
	goto c
y:
	if l != 0 {
		goto z
	}
	n = 0
	o = g
	goto e
u:
	T = *(*int32)(unsafe.Add(a, _consts[55]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25702016
	X = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = X - U
	Y = 25702052
	Z = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = Z - 1
	goto v
i:
	ak = *(*int32)(unsafe.Add(a, _consts[52]))
	if ak != 0 {
		goto C
	}
D:
	as = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[as].(func(*base.Module, int32))(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto d
j:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ai == 0 {
		goto i
	}
	Fn19856(m, l0, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
t:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	goto d
C:
	al = *(*int32)(unsafe.Add(a, _consts[55]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25702016
	ap = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = ap - am
	aq = 25702052
	ar = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = ar - 1
	goto D
}
func Fn20110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, I, q, J, K, r, L, N, O, i, P, Q, R, S, T, l int32
	var U, V, W, n, X, Y, Z, s, aa, ab, ac, j, ad, ae, af, ag int32
	var ah, o, ai, aj, ak, p, al, am, t, an, k, ao, u, ap, f, b int32
	var aq, ar, g, as, at, au, av, v, aw, w, ax, x, y, h, ay, z int32
	var d int32
	var A, B, C, D, E, F, G, H, c int64
	_, _ = V, aj
	if l1 != 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, _consts[52]))
	if Y != 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, _consts[58]))
	t = m.T0[am].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	k = t
h:
	base.MemoryFill(m, k, int32(0), int32(84))
	b = k
i:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if aq != 0 {
		d = b
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(ar)
	d = b
b:
	return d
c:
	g = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if as != 0 {
		d = g
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if at != 0 {
		d = g
		goto b
	}
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < av {
		goto l
	}
m:
	v = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(v)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = aw + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if w == v {
		d = g
		goto b
	}
	Fn19917(m, w, 8397341, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 7
	y = *(*int32)(unsafe.Add(a, uint32(x)+168))
	if y == 0 {
		d = g
		goto b
	}
	h = y
n:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 7
	ay = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ay + 1
	z = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if z != 0 {
		h = z
		goto n
	}
	d = g
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 14051
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 0
	goto c
e:
	base.MemoryFill(m, f, int32(0), int32(84))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 14051
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = f
	b = f
	goto i
o:
	ao = *(*int32)(unsafe.Add(a, _consts[58]))
	u = m.T0[ao].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	f = u
	goto e
j:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	q = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if q != 0 {
		b = q
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[52]))
	if J == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, _consts[59]))
	r = m.T0[K].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(N) <= 83 {
		goto p
	}
q:
	A = *(*int64)(unsafe.Add(a, _consts[61]))
	if A <= 0 {
		goto f
	}
	B = base.I64_extend_i32_s(r)
	C = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if A-B <= C {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
f:
	O = *(*int32)(unsafe.Add(a, _consts[58]))
	i = m.T0[O].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, _consts[55]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[56]))
	l = R + T
	*(*int32)(unsafe.Add(a, _consts[56])) = l
	U = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(U) < uint32(l) {
		goto s
	}
t:
	V = 25702052
	W = *(*int32)(unsafe.Add(a, _consts[57]))
	n = W + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = n
	X = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(n) <= uint32(X) {
		f = i
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = n
	f = i
	goto e
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, _consts[60])) = 84
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[62])) = 1
	D = *(*int64)(unsafe.Add(a, _consts[65]))
	if D == 0 {
		goto f
	}
	if C < D-B {
		goto f
	}
	goto d
s:
	*(*int32)(unsafe.Add(a, _consts[63])) = l
	goto t
k:
	Z = *(*int32)(unsafe.Add(a, _consts[59]))
	s = m.T0[Z].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(ab) <= 83 {
		goto u
	}
v:
	E = *(*int64)(unsafe.Add(a, _consts[61]))
	if E <= 0 {
		goto g
	}
	F = base.I64_extend_i32_s(s)
	G = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if E-F <= G {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
g:
	ac = *(*int32)(unsafe.Add(a, _consts[58]))
	j = m.T0[ac].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[55]))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, _consts[56]))
	o = af + ah
	*(*int32)(unsafe.Add(a, _consts[56])) = o
	ai = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(ai) < uint32(o) {
		goto x
	}
y:
	aj = 25702052
	ak = *(*int32)(unsafe.Add(a, _consts[57]))
	p = ak + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = p
	al = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(p) <= uint32(al) {
		k = j
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = p
	k = j
	goto h
u:
	*(*int32)(unsafe.Add(a, _consts[60])) = 84
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[62])) = 1
	H = *(*int64)(unsafe.Add(a, _consts[65]))
	if H == 0 {
		goto g
	}
	if H-F <= G {
		goto c
	}
	goto g
x:
	*(*int32)(unsafe.Add(a, _consts[63])) = o
	goto y
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto m
}
func Fn20379(m *base.Module, l0 int32) int32 {
	a := m.M
	var Z, b0, g, b1, Q, aa, i, j, t, au, H, b, av, aw, ax, ay int32
	var b2, az, aA, b3, b4, aB, aC, b5, b6, b7, b8, aD, aE, b9, aF, ca int32
	var aG, cb, aH, cc, aI, cd, ce, cf, cg, y, z, ch, aJ, aK, k, ci int32
	var aL, cj, aM, aN, R, c, ck, cl, S, l, u, aO, I, d, aP, aQ int32
	var aR, aS, cm, aT, aU, cn, co, aV, aW, cp, cq, cr, cs, aX, aY, ct int32
	var aZ, cu, a0, cv, a1, cw, a2, cx, cy, cz, cA, A, B, cB, a3, a4 int32
	var h, a5, T, a6, cC, ab, C, v, cD, cE, cF, cG, cH, cI, cJ, ac int32
	var cK, cL, cM, U, ad, ae, af, a7, a8, J, a9, K, cN, ag, ah, ba int32
	var cO, cP, cQ, bb, ai, V, aj, ak, bc, al, r, n, w, bd, L, e int32
	var be, bf, bg, bh, cR, bi, bj, cS, cT, bk, bl, cU, cV, cW, cX, bm int32
	var bn, cY, bo, cZ, bp, c0, bq, c1, br, c2, c3, c4, c5, D, E, c6 int32
	var bs, bt, o, c7, bu, c8, bv, c9, s, p, x, bw, N, f, bx, by int32
	var bz, bA, da, bB, bC, db, dc, bD, bE, dd, de, df, dg, bF, bG, dh int32
	var bH, di, bI, dj, bJ, dk, bK, dl, dm, dn, do, F, G, dp, bL, bM int32
	var q, dq, dr, bN, bO, O, am, P, an, bP, ds, ao, ap, W, aq, dt int32
	var ar, bQ, du, dv, dw, X, Y, as, dx, bR, bS, bT, dy, bU, dz, bV int32
	var bW, bX, at, dA, dB, bY, bZ, dC, dD, dE int64
	Z = 0
	b0 = m.G0
	g = b0 - 16
	m.G0 = g
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if b1 != 0 {
		goto q
	}
	ak = l0 + 168
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if bc == 12 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = c9
s:
	p = g + 12
	x = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if uint32(x) <= uint32(s) {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(ak)))
	f = N + s
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	by = int32(uint32(bx) >> 4)
	if uint32(bx) <= 191 {
		F = by
		G = 1
		goto e
	}
	switch by - 12 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	bF = s + 8
	if uint32(x) <= uint32(bF) {
		goto x
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	if dh != 0 {
		goto y
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if di != 0 {
		goto z
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	if dj != 0 {
		goto A
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if dk != 0 {
		goto B
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bF+N))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	F = dl | (dm<<16 | dn<<24 | do<<8)
	G = 9
e:
	bZ = base.I64_extend_i32_u(G) + (base.I64_extend_i32_u(F) + base.I64_extend_i32_u(s))
	if uint64(base.I64_extend_i32_u(x)) < uint64(bZ) {
		goto C
	}
D:
	bL = F
	bM = G
E:
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	q = bM
a:
	dq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q + s + dq
	bR = bc
	bS = Z
F:
	if bR&255 != 11 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bT == 0 {
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bU = dy + bT*24 - 8
	dE = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(bU))) = dE + 1
l:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dz + 1
	bV = bS
G:
	m.G0 = g + 16
	return bV
j:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	bR = dx
	bS = as
	goto F
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(Y)
	as = X
	goto j
m:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bP = an + O*24
	ds = *(*int32)(unsafe.Add(a, uint32(bP-16)))
	if uint32(ds) <= uint32(am) {
		goto H
	}
	if uint32(a5) < 4294967294 {
		as = P
		goto j
	}
	bQ = O
I:
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	dv = *(*int32)(unsafe.Add(a, uint32(an+bQ*24-20)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(du+dv))))
	X = P
	Y = dw & 15
	goto f
J:
	dr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bN = dr + (c + h)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bO == 0 {
		as = Z
		goto j
	}
	O = bO
	am = bN
	P = Z
	goto m
K:
	bV = 7
	goto G
q:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if Q == 12 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = aN
	c = aN
M:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c+ck))))
	S = l0 + 168
	l = g + 8
	u = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(u) <= uint32(c) {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(S)))
	d = I + c
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aQ = int32(uint32(aP) >> 4)
	if uint32(aP) <= 191 {
		A = aQ
		B = 1
		goto g
	}
	switch aQ - 12 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	aX = c + 8
	if uint32(u) <= uint32(aX) {
		goto R
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if ct != 0 {
		goto S
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if cu != 0 {
		goto T
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if cv != 0 {
		goto U
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if cw != 0 {
		goto V
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aX+I))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	A = cx | (cy<<16 | cz<<24 | cA<<8)
	B = 9
g:
	bX = base.I64_extend_i32_u(B) + (base.I64_extend_i32_u(A) + base.I64_extend_i32_u(c))
	if uint64(base.I64_extend_i32_u(u)) < uint64(bX) {
		goto W
	}
X:
	a3 = A
	a4 = B
Y:
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	h = a4
b:
	a5 = cl&15 - 13
	if uint32(a5) < 4294967294 {
		goto J
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(T) < uint32(a6) {
		goto Z
	}
	ab = a6<<1 + 3
	at = base.I64_extend_i32_u(ab) * 24
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if v == 0 {
		goto aa
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C)+356))
	if uint32(cF) <= uint32(v) {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(C)+348))
	if uint32(cG) <= uint32(v) {
		goto ab
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C)+352))
	if uint32(v) < uint32(cH) {
		goto k
	}
	dA = int64(*(*uint16)(unsafe.Add(a, uint32(C)+310)))
	if uint64(at) <= uint64(dA) {
		U = v
		ad = R
		ae = T
		af = Q
		goto n
	}
k:
	cI = Fn19877(m, C, v, at)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto o
	}
	ac = cI
ac:
	if ac == 0 {
		goto K
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	U = ac
	ad = cL
	ae = cM
	af = cK
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ab
	a7 = U
	a8 = ad
	J = ae
	a9 = af
ad:
	K = a7 + J*24
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(K))) = a8
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = -1
	cN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dB = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*uint32)(unsafe.Add(a, uint32(K)+12)) = uint32(dB)
	ag = c + h
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cN + ag
	ah = 0
	if J == ah {
		ai = J
		V = ah
		goto p
	}
	ba = 0
	if a9 == ba {
		ai = J
		V = ba
		goto p
	}
	Fn20380(m, l0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if cQ != 0 {
		goto ae
	}
	bb = 0
af:
	ai = cP
	V = bb
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aj
	if aj == 0 {
		X = V
		Y = ah
		goto f
	}
	O = aj
	am = ag
	P = V
	goto m
L:
	aa = l0 + 168
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = g + 12
	t = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uint32(t) <= uint32(i) {
		goto ag
	}
	H = *(*int32)(unsafe.Add(a, uint32(aa)))
	b = H + i
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aw = int32(uint32(av) >> 4)
	if uint32(av) <= 191 {
		y = aw
		z = 1
		goto h
	}
	switch aw - 12 {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
	aD = i + 8
	if uint32(t) <= uint32(aD) {
		goto ak
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if b9 != 0 {
		goto al
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if ca != 0 {
		goto am
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if cb != 0 {
		goto an
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if cc != 0 {
		goto ao
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aD+H))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	y = cd | (ce<<16 | cf<<24 | cg<<8)
	z = 9
h:
	bW = base.I64_extend_i32_u(z) + (base.I64_extend_i32_u(y) + base.I64_extend_i32_u(i))
	if uint64(base.I64_extend_i32_u(t)) < uint64(bW) {
		goto ap
	}
aq:
	aJ = y
	aK = z
ar:
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	k = aK
c:
	ci = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = k + i + ci
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if uint32(aL) < uint32(cj) {
		goto as
	}
	aM = i
at:
	R = i
	c = aM
	goto M
ag:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	k = au
	goto c
aj:
	aB = i + 4
	if uint32(t) <= uint32(aB) {
		goto au
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(aB+H))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	y = b5 | (b6<<16 | b7<<24 | b8<<8)
	z = 5
	goto h
ai:
	az = i + 2
	if uint32(t) <= uint32(az) {
		goto av
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(az+H))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	y = b3 | b4<<8
	z = 3
	goto h
ah:
	ax = i + 1
	if !(uint32(t) <= uint32(ax)) {
		b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+H))))
		y = b2
		z = 2
		goto h
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	k = ay
	goto c
av:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	k = aA
	goto c
au:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	k = aC
	goto c
ak:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	k = aE
	goto c
al:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	k = aF
	goto c
am:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	k = aG
	goto c
an:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	k = aH
	goto c
ao:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	k = aI
	goto c
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if uint64(base.I64_extend_i32_u(t-ch)) < uint64(bW) {
		aJ = 0
		aK = 0
		goto ar
	}
	goto aq
as:
	aM = aL
	goto at
N:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	h = aO
	goto b
Q:
	aV = c + 4
	if uint32(u) <= uint32(aV) {
		goto aw
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aV+I))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	A = cp | (cq<<16 | cr<<24 | cs<<8)
	B = 5
	goto g
P:
	aT = c + 2
	if uint32(u) <= uint32(aT) {
		goto ax
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aT+I))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	A = cn | co<<8
	B = 3
	goto g
O:
	aR = c + 1
	if !(uint32(u) <= uint32(aR)) {
		cm = int32(*(*uint8)(unsafe.Add(a, uint32(aR+I))))
		A = cm
		B = 2
		goto g
	}
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	h = aS
	goto b
ax:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = aU
	h = aU
	goto b
aw:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	h = aW
	goto b
R:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	h = aY
	goto b
S:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	h = aZ
	goto b
T:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	h = a0
	goto b
U:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	h = a1
	goto b
V:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	h = a2
	goto b
W:
	cB = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if uint64(base.I64_extend_i32_u(u-cB)) < uint64(bX) {
		a3 = 0
		a4 = 0
		goto Y
	}
	goto X
Z:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a7 = cC
	a8 = R
	J = T
	a9 = Q
	goto ad
aa:
	cD = Fn19876(m, C, at)
	a = m.M
	cE = m.ExcPending
	if cE == 0 {
		ac = cD
		goto ac
	}
o:
	return 0
ab:
	if 6 <= uint32(ab) {
		goto k
	}
	U = v
	ad = R
	ae = T
	af = Q
	goto n
ae:
	bb = 7
	goto af
r:
	al = l0 + 168
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = g + 12
	w = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if uint32(w) <= uint32(r) {
		goto ay
	}
	L = *(*int32)(unsafe.Add(a, uint32(al)))
	e = L + r
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	bf = int32(uint32(be) >> 4)
	if uint32(be) <= 191 {
		D = bf
		E = 1
		goto i
	}
	switch bf - 12 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	default:
	}
	bm = r + 8
	if uint32(w) <= uint32(bm) {
		goto aC
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if cY != 0 {
		goto aD
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if cZ != 0 {
		goto aE
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	if c0 != 0 {
		goto aF
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	if c1 != 0 {
		goto aG
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+L))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	D = c2 | (c3<<16 | c4<<24 | c5<<8)
	E = 9
i:
	bY = base.I64_extend_i32_u(E) + (base.I64_extend_i32_u(D) + base.I64_extend_i32_u(r))
	if uint64(base.I64_extend_i32_u(w)) < uint64(bY) {
		goto aH
	}
aI:
	bs = D
	bt = E
aJ:
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	o = bt
d:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = o + r + c7
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if uint32(bu) < uint32(c8) {
		goto aK
	}
	bv = r
aL:
	s = bv
	goto s
ay:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	o = bd
	goto d
aB:
	bk = r + 4
	if uint32(w) <= uint32(bk) {
		goto aM
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bk+L))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	D = cU | (cV<<16 | cW<<24 | cX<<8)
	E = 5
	goto i
aA:
	bi = r + 2
	if uint32(w) <= uint32(bi) {
		goto aN
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(bi+L))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	D = cS | cT<<8
	E = 3
	goto i
az:
	bg = r + 1
	if !(uint32(w) <= uint32(bg)) {
		cR = int32(*(*uint8)(unsafe.Add(a, uint32(bg+L))))
		D = cR
		E = 2
		goto i
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	o = bh
	goto d
aN:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	o = bj
	goto d
aM:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	o = bl
	goto d
aC:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	o = bn
	goto d
aD:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	o = bo
	goto d
aE:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	o = bp
	goto d
aF:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	o = bq
	goto d
aG:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	o = br
	goto d
aH:
	c6 = *(*int32)(unsafe.Add(a, uint32(al)+40))
	if uint64(base.I64_extend_i32_u(w-c6)) < uint64(bY) {
		bs = 0
		bt = 0
		goto aJ
	}
	goto aI
aK:
	bv = bu
	goto aL
t:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	q = bw
	goto a
w:
	bD = s + 4
	if uint32(x) <= uint32(bD) {
		goto aO
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bD+N))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	F = dd | (de<<16 | df<<24 | dg<<8)
	G = 5
	goto e
v:
	bB = s + 2
	if uint32(x) <= uint32(bB) {
		goto aP
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bB+N))))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	F = db | dc<<8
	G = 3
	goto e
u:
	bz = s + 1
	if !(uint32(x) <= uint32(bz)) {
		da = int32(*(*uint8)(unsafe.Add(a, uint32(bz+N))))
		F = da
		G = 2
		goto e
	}
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bA
	q = bA
	goto a
aP:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bC
	q = bC
	goto a
aO:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bE
	q = bE
	goto a
x:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bG
	q = bG
	goto a
y:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	q = bH
	goto a
z:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	q = bI
	goto a
A:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	q = bJ
	goto a
B:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	q = bK
	goto a
C:
	dp = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if uint64(base.I64_extend_i32_u(x-dp)) < uint64(bZ) {
		bL = 0
		bM = 0
		goto E
	}
	goto D
H:
	ao = O - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao
	dC = int64(*(*uint32)(unsafe.Add(a, uint32(bP-12))))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dC
	ap = 0
	if ao == ap {
		X = P
		Y = ap
		goto f
	}
	W = O*24 + an - 40
	aq = ao
aQ:
	dt = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(am) < uint32(dt) {
		goto aR
	}
	ar = aq - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(W+4))))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = dD
	if ar != 0 {
		W = W - 24
		aq = ar
		goto aQ
	}
	X = P
	Y = ap
	goto f
aR:
	bQ = aq
	goto I
}
func Fn20470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, A, b, g, B, C, D, E, F, G, H, I, s, J, K, L int32
	var N, O, o, t, P, j, f, Q, u, p, R, k, l, n, v, w int32
	var S, x, y, z, T, c, U, i, V, d, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, h, an, ao, ap, q int32
	var aq, ar, as, at, au, av, aw int32
	var e int64
	_, _ = ah, aj
	r = 0
	A = m.G0
	b = A - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	g = Fn20632(m, l0, l1, b+76, b+72, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+28))
	I = *(*int32)(unsafe.Add(a, uint32(g)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l0
	if H == I {
		goto h
	}
	s = 327684
i:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b + 80
	J = Fn20489(m, b+140, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l6 != 0 {
		goto j
	}
k:
	if J != 0 {
		goto c
	}
	if l3 == 0 {
		goto l
	}
	o = 0
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t == o {
		c = o
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	f = Fn19876(m, P, base.I64_extend_i32_u(j)+1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if f == 0 {
		c = o
		goto d
	}
	if j != 0 {
		goto m
	}
n:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(j+f))) = uint8(u)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	R = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[66]))))
	if R < u {
		goto o
	}
p:
	c = f
d:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	Fn20495(m, l0, 9245462, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		h = i
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(W) <= uint32(c) {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(X) <= uint32(c) {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(c) < uint32(Z) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = c
	h = i
b:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19
	Fn20495(m, l0, 9102832, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	ar = Fn20634(m, ap, q, aq-q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn20495(m, l0, 8800610, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn20629(m, l0, av, 4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	m.G0 = b + 176
	return
a:
	return
g:
	if l6 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19857(m, C, l6)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
h:
	s = 65540
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19857(m, L, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = O
	goto b
m:
	base.MemoryCopy(m, f, t, j)
	goto n
o:
	if p == 91 {
		goto r
	}
	k = p
s:
	l = f
	n = 1
t:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n+f))))
	if k == v {
		goto u
	}
	x = v
	y = n
v:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(x)
	z = 1
	l = l + z
	n = y + z
	goto t
r:
	k = 93
	goto s
w:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(T)
	goto p
u:
	w = n + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	if k != S {
		goto w
	}
	x = k
	y = w
	goto v
e:
	ad = *(*int32)(unsafe.Add(a, _consts[52]))
	if ad != 0 {
		goto x
	}
y:
	al = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[al].(func(*base.Module, int32))(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = i
	goto b
f:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if ab == 0 {
		goto e
	}
	Fn19856(m, d, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	h = i
	goto b
q:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
	h = i
	goto b
x:
	ae = *(*int32)(unsafe.Add(a, _consts[55]))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 25702016
	ai = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, _consts[56])) = ai - af
	aj = 25702052
	ak = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = ak - 1
	goto y
}
func Fn20619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, u, U, v, w, V, k, x, l, W, X, Y, Z, y, f, aa int32
	var z, b, A, ab, B, C, ac, D, E, F, c, ad, n, G, h, e int32
	var o, H, ae, p, af, I, i, q, ag, J, K, ah, ai, j, aj, ak int32
	var al, am, an, ao, ap, aq, L, ar, N, r, O, as, P, at, Q, au int32
	var R, av, aw, S, ax, T, s, ay, az, aA, aB, g, t, aC, aD int32
	_ = az
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l5 == 0 {
		f = l6
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if u != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	f = l6
e:
	if l4 != 0 {
		goto j
	}
k:
	z = 52
l:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(z+l1))))
	if b == 1 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b <= D {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = F + b
	c = F + 1
c:
	if f == 0 {
		goto f
	}
	if l7 != c {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if ad == 0 {
		n = f
		goto o
	}
f:
	n = 0
o:
	if b != 0 {
		goto p
	}
q:
	if l3 == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ay <= s {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = s + 1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+104))
	g = aB + s*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = 99
g:
	if b == 1 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b <= aD {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
d:
	return c
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	v = 1
	w = U - v
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(l5))) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l2 + v
	V = *(*int32)(unsafe.Add(a, uint32(l5)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 0
	l = Fn20498(m, k, u, x, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if X == 0 {
		goto t
	}
u:
	if l != 0 {
		goto v
	}
w:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = y
	f = y
	goto e
a:
	return 0
t:
	Fn20554(m, l0, l, V, 16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto u
v:
	Fn19857(m, k, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto w
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	if aa&8 != 0 {
		z = 50
		goto l
	}
	goto k
m:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if A != 0 {
		C = A - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(C)
		ac = *(*int32)(unsafe.Add(a, uint32(l0+C&255<<2)+136))
		c = ac
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	B = ab + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = B
	c = B
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D - b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E + b
	c = E
	goto c
p:
	G = 1
	h = c
	e = 0
	o = 8
x:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		goto y
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e+H))))
	af = *(*int32)(unsafe.Add(a, uint32(n)+4))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(af+e))))
	if I == 65534 {
		i = p
		goto h
	}
	if I == p&65535 {
		goto b
	}
	i = p
h:
	if i&65535 == 65534 {
		goto z
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn20578(m, am, an, l2, base.I32_extend16_s(i), h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(ap+e))))
	if aq < 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if L <= 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+104))
	N = 20
	r = ar + L*N
	O = r - N
	as = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if as != 89 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if at != 0 {
		goto b
	}
	Q = r - 19
	au = int32(*(*int8)(unsafe.Add(a, uint32(Q))))
	R = r - 4
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	Fn20064(m, P, au, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(S)
	ax = 189
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ax)
b:
	T = e + 2
	if b<<(uint(G)%32) != T {
		h = h + 1
		e = T
		o = o + 16
		goto x
	}
	goto q
y:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(e+H))))
	i = ae
	goto h
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l2 + G
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	J = *(*int32)(unsafe.Add(a, uint32(ag+o)))
	if J != 0 {
		goto B
	}
	j = 0
C:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if aj == 0 {
		goto D
	}
E:
	if j != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto A
B:
	K = 0
	ah = Fn20498(m, q, J, K, K)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = ah
	goto C
D:
	Fn20479(m, l0, j, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto E
F:
	Fn19857(m, q, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto G
r:
	az = Fn20060(m, d, 99, c, b, l3)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto g
s:
	if c == 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(t) {
		goto d
	}
	aC = t + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(l0+t<<2)+136)) = c
	return c
}
func Fn20699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, K, b, r, L, N, O, s, n, o, P, Q, R, h, t, u int32
	var S, T, U, V, i, p, W, e, j, k, v, w, x, X, Y, Z int32
	var aa, c, f, y, ab, ac, ad, z, ae, g, A, af, ag, ah, ai, B int32
	var aj, C, ak, al, am, D, an, E, ao, ap, aq, ar, as, F, at, G int32
	var au, av, aw, ax, ay, az, aA, l, H, I, q, aB, aC, aD, aE, J int32
	var aF, aG int32
	_ = aD
	d = 0
	K = m.G0
	b = K - 32
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	L = *(*int32)(unsafe.Add(a, uint32(r)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if N == d {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	Fn19872(m, b+8, 9265293, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(D+an))) = uint8(E)
	ao = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ao == E {
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if ap&4 != 0 {
		goto d
	}
	aq = Fn19879(m, b+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	F = aq
i:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+55)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if G == 0 {
		goto j
	}
	l = G
k:
	if at&3 == 2 {
		goto l
	}
	H = 2067
m:
	if l1 == 2 {
		goto n
	}
o:
	aD = Fn20477(m, l, 72, H, l1, 0, F, -7)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+108))
	if 0 < J {
		goto p
	}
q:
	m.G0 = b + 32
	return
h:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+50)))
	if O == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	n = d
	o = d
r:
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = int32(*(*int16)(unsafe.Add(a, uint32(Q+n))))
	h = *(*int32)(unsafe.Add(a, uint32(P+R*12)))
	if o == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = t + 2
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(S) <= uint32(u) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = 8236
	*(*uint16)(unsafe.Add(a, uint32(U+t))) = uint16(V)
f:
	i = *(*int32)(unsafe.Add(a, uint32(s)))
	if i != 0 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(v) < uint32(w) {
		c = v
		f = w
		goto b
	}
	x = 0
u:
	Fn19867(m, b+8, i, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = Z
	f = Y
b:
	y = c + 1
	if uint32(f) <= uint32(y) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = 46
	*(*uint8)(unsafe.Add(a, uint32(ac+c))) = uint8(ad)
w:
	if h != 0 {
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(ah) < uint32(ai) {
		goto c
	}
	B = 0
y:
	Fn19867(m, b+8, h, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	C = o + 1
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+50)))
	if uint32(C) < uint32(ak) {
		n = n + 2
		o = C
		goto r
	}
	goto e
s:
	Fn19867(m, b+8, 9298037, 2)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto f
	}
a:
	return
z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if e == 0 {
		c = j
		f = k
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, aa+p, i, e)
	c = j
	f = k
	goto b
t:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	W = Fn27955(m, i)
	a = m.M
	e = W & 1073741823
	j = p + e
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(k) <= uint32(j) {
		x = e
		goto u
	}
	if e != 0 {
		goto z
	}
	c = p
	f = k
	goto b
v:
	Fn19867(m, b+8, 9225378, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto w
x:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = Fn27955(m, h)
	a = m.M
	g = ae & 1073741823
	A = z + g
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(af) <= uint32(A) {
		B = g
		goto y
	}
	if g == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	if g == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, ag+z, h, g)
	goto c
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = as
	goto i
j:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if au != 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+80)))
	if aw&8 != 0 {
		goto g
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	ay = ax | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(ay)
g:
	az = Fn20048(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	l = az
	goto k
l:
	H = 1555
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if I != 0 {
		goto A
	}
	q = l0
B:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(q)+27)))
	aC = aB | 2
	*(*uint16)(unsafe.Add(a, uint32(q)+27)) = uint16(aC)
	goto o
A:
	q = I
	goto B
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+104))
	aG = 2
	*(*uint16)(unsafe.Add(a, uint32(aF+J*20-18))) = uint16(aG)
	goto q
}
func Fn20718(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, N, O, P, Q, R, S, T, b, t, U, u, v, V, c, l int32
	var W, w, X, Y, Z, g, x, y, aa, z, A, ab, h, B, ac, ad int32
	var i, C, ae, af, ag, ah, e, D, ai, aj, j, E, ak, al, am, an int32
	var f, F, k, G, H, I, ao, ap, aq, ar, d, n, J, as, at, K int32
	var o, au, av, p, aw, ax, ay, az, q, aA, aB, aC, aD, L, aE, aF int32
	var r, aG int32
	_, _, _, _, _, _ = X, ac, af, al, ap, ax
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == 0 {
		goto e
	}
	b = s
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if t == 0 {
		goto g
	}
	v = t - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(v)
	V = *(*int32)(unsafe.Add(a, uint32(l0+v&255<<2)+136))
	c = V
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if W <= l {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = Z + l*20
	x = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(g))) = 73
j:
	if 3 <= uint32(l2) {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	E = j + 2
	ak = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ak <= j {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j + 1
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = an + j*20
	F = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = 13
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+108))
	G = 2
	H = k + G
	I = *(*int32)(unsafe.Add(a, uint32(l2<<(uint(G)%32))+uint32(_consts[67])))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao <= k {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k + 1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = ar + k*20
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(n)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(n)
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < J {
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if K != 0 {
		goto q
	}
	o = l0
r:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(o)+27)))
	av = au | 2
	*(*uint16)(unsafe.Add(a, uint32(o)+27)) = uint16(av)
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw <= p {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = az + p*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(q))) = 4294967368
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if aB == 0 {
		goto u
	}
v:
	if c == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(r) {
		goto c
	}
	aG = r + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0+r<<2)+136)) = c
c:
	return
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if N != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+80)))
	if P&8 != 0 {
		goto d
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	R = Q | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(R)
d:
	S = Fn20048(m, l0)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		b = S
		goto f
	}
a:
	return
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	u = U + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = u
	c = u
	goto h
i:
	w = 0
	X = Fn20060(m, b, 73, w, c, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto j
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if y == 0 {
		goto w
	}
	A = y - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(A)
	ab = *(*int32)(unsafe.Add(a, uint32(l0+A&255<<2)+136))
	h = ab
x:
	B = 0
	ac = Fn20477(m, b, 118, B, h, B, 9355702, -1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	C = i + 2
	ae = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ae <= i {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e = ah + i*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
z:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D <= 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aj = 83
	*(*uint16)(unsafe.Add(a, uint32(ai+D*20-18))) = uint16(aj)
	goto b
w:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	z = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = z
	h = z
	goto x
y:
	af = Fn20060(m, b, 58, h, C, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto z
l:
	al = Fn20060(m, b, 13, l1, E, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
m:
	ap = Fn20060(m, b, I, c, H, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto n
o:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	at = 67
	*(*uint16)(unsafe.Add(a, uint32(as+J*20-18))) = uint16(at)
	goto p
q:
	o = K
	goto r
s:
	ax = Fn20060(m, b, 72, 1, 2, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto t
u:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	L = aC + aD*20
	aE = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(L-4))) = aE
	aF = 255
	*(*uint8)(unsafe.Add(a, uint32(L-19))) = uint8(aF)
	goto v
}
func Fn21404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, S, f, T, s, t, u, g, U, V, c, v, W, w, X, Y int32
	var Z, aa, x, y, z, ab, A, ac, i, ad, ae, af, B, ag, ah, ai int32
	var aj, ak, j, C, D, E, F, b, al, G, am, an, ao, h, H, d int32
	var o, ap, aq, I, ar, as, at, au, p, av, aw, ax, ay, az, J, aA int32
	var k, aB, aC, aD, aE, l, K, L, aF, N, aG, aH, aI, aJ, aK, e int32
	var O, n, q, P, aL, Q, aM, aN, R, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0 int64
	r = 0
	S = m.G0
	f = S - 32
	m.G0 = f
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(r)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if T == r {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if s != 0 {
		u = s
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if t != 0 {
		u = t
		goto j
	}
	c = l1
k:
	if l3 != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+444))
	if v == 0 {
		goto l
	}
	if c == 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1032)))
	if W&8 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+2024))
	if w != 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, _consts[69]))
	if Z <= 0 {
		goto b
	}
r:
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(f))) = aY
	Fn21455(m, c, 8520222, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = f + 32
	return
p:
	c = l1
	goto k
j:
	g = *(*int32)(unsafe.Add(a, uint32(u)+144))
	if l1 != g {
		goto s
	}
t:
	c = g
	goto k
s:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+432))
	*(*int64)(unsafe.Add(a, uint32(g)+432)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+440))
	*(*int64)(unsafe.Add(a, uint32(g)+440)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+968))
	*(*int64)(unsafe.Add(a, uint32(g)+968)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+920))
	*(*int64)(unsafe.Add(a, uint32(g)+920)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+944))
	*(*int64)(unsafe.Add(a, uint32(g)+944)) = aX
	U = *(*int32)(unsafe.Add(a, uint32(g)+1029))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+1029))
	*(*int32)(unsafe.Add(a, uint32(g)+1029)) = U&-1073741825 | V&1073741824
	goto t
l:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	y = (l3 | x) & 1
	if y != 0 {
		goto u
	}
	z = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l2)+440)) = z | x&-524289
	if y != 0 {
		goto w
	}
	A = f + 31
	ac = m.G0
	i = ac - 16
	m.G0 = i
	Fn21644(m, c, l2, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn21393(m, c, l2, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1032)))
	if af&8 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+2024))
	if B != 0 {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, _consts[69]))
	if ai <= 0 {
		goto d
	}
y:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	Fn21455(m, c, 8950803, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+444))
	if C == 0 {
		goto g
	}
	D = C - 1
	*(*int32)(unsafe.Add(a, uint32(j)+444)) = D
	if D != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	m.G0 = i + 16
z:
	if l1 == 0 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if E != 0 {
		goto B
	}
	F = 0
C:
	b = F
D:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	if b != 0 {
		goto E
	}
	G = 1
F:
	if G != 0 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = m.G0
	h = ao - 48
	m.G0 = h
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(H)+144))
	o = *(*int32)(unsafe.Add(a, uint32(H)+452))
	if o == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(an+ap) < uint32(o) {
		goto h
	}
	if d == 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1032)))
	if aq&8 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	if I != 0 {
		goto H
	}
	at = *(*int32)(unsafe.Add(a, _consts[69]))
	if at <= 0 {
		goto e
	}
I:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = o
	Fn21455(m, d, 8427854, h+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn21569(m, p)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+144))
	Fn21394(m, ay, av, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(J)+148))
	if aA == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(J)+144))
	Fn21644(m, k, l2, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = Fn21666(m, aC, k, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if l == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+444))
	if K == 0 {
		goto i
	}
	L = K - 1
	*(*int32)(unsafe.Add(a, uint32(l)+444)) = L
	if L != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	if aD == 0 {
		goto m
	}
	if d == 0 {
		goto f
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1032)))
	if aF&8 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	if N != 0 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, _consts[69]))
	if aI <= 0 {
		goto f
	}
K:
	aZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aZ
	Fn21455(m, d, 8885604, h+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	Fn21394(m, d, l2, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	m.G0 = h + 48
	goto b
q:
	X = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if X <= 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < Y {
		goto r
	}
	goto b
a:
	return
u:
	z = 524288
	goto v
w:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+31)) = uint8(ab)
	goto z
x:
	ag = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if ag <= 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < ah {
		goto y
	}
	goto d
A:
	b = 0
	goto D
B:
	F = E + 340
	goto C
E:
	G = al
	goto F
G:
	Fn21394(m, c, l2, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
H:
	ar = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ar <= 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < as {
		goto I
	}
	goto e
m:
	e = l2 + 84
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O == 0 {
		goto L
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = n + 12
	if n != 0 {
		goto M
	}
	P = b
N:
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aL
	if n != 0 {
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = e
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 1
	if d == 0 {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1032)))
	if aN&8 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+2024))
	if R != 0 {
		goto P
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[69]))
	if aQ <= 0 {
		goto c
	}
Q:
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aR
	*(*int64)(unsafe.Add(a, uint32(h))) = a0
	Fn21455(m, d, 8640893, h)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto c
J:
	aG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aG <= 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < aH {
		goto K
	}
	goto f
L:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	goto n
M:
	P = q
	goto N
o:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	goto n
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	goto o
O:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if Q == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = e
	goto o
P:
	aO = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aO <= 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < aP {
		goto Q
	}
	goto c
	goto c
}
func Fn21506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, d, c, t, H, I, u, v, i, J, K, w, L, p, x, N int32
	var y, q, O, P, Q, R, r, S, T, U, V, e, W, g, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, z, ag, ah, ai, aj, ak, A, al, am int32
	var an, ao, ap, s, j, f, k, l, aq, B, ar, as, C, at, au, n int32
	var o, b, av, D, aw, ax, E, F, h int32
	var ay int64
	_, _, _, _, _, _ = O, U, ab, aj, ao, aw
	G = m.G0
	d = G - 48
	m.G0 = d
	c = l1 + 16408
	t = 23
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	switch H {
	case 0:
		h = t
		goto c
	case 1, 2, 4:
		goto l
	default:
		D = t
	}
m:
	aw = Fn13293(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = 0
	F = D
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = E
	h = F
c:
	m.G0 = d + 48
	return h
l:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[70])))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[71])))
	v = l1 + 20
	i = 0
h:
	if i < 64 {
		goto o
	}
	J = Fn21693(m, l0)
	a = m.M
	ay = Fn21381(m, l0, J)
	a = m.M
	if 0 <= ay {
		p = 0
		goto i
	}
	Fn21447(m, l0, 8936761, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = 28
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if L == 0 {
		h = w
		goto c
	}
	D = w
	goto m
b:
	if u == 0 {
		h = b
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if av != 1 {
		h = b
		goto c
	}
	E = l3
	F = b
	goto n
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = o
	b = n
	goto b
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[72])))
	if uint32(e) < uint32(f) {
		goto p
	}
	k = f
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[71]))) = e - k
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[72]))) = f - k
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[70]))) = j + k
	if uint32(e) < uint32(f) {
		n = 0
		o = 3
		goto d
	}
	if uint32(f) < uint32(e) {
		goto r
	}
	l = 0
s:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aq == 0 {
		b = l
		goto b
	}
	B = 0
	ar = Fn13293(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if uint32(f) < uint32(e) {
		n = l
		o = B
		goto d
	}
	if ar == 0 {
		n = l
		o = B
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[73])))
	if C != 0 {
		goto t
	}
	Fn21447(m, l0, 9221605, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	b = 61
	goto b
u:
	b = 0
	goto b
f:
	n = s
	o = 0
	goto d
j:
	s = 61
	goto f
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[73])))
	if A != 0 {
		goto w
	}
	Fn21447(m, l0, 9221605, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
x:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if an == 0 {
		goto y
	}
	ao = Fn13293(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[73])))
	if z != 0 {
		goto z
	}
	Fn21447(m, l0, 9221605, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ai == 0 {
		goto B
	}
	aj = Fn13293(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[74]))) = 16384
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[75]))) = v
	x = Fn13291(m, c, 5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[74])))
	if y == 16384 {
		goto g
	}
	if 1 < uint32(x) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l3
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	r = m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, q, l2, v, 16384-y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if T == 0 {
		b = r
		goto b
	}
	U = Fn13293(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = r
	goto f
o:
	p = i + 1
	goto i
a:
	return 0
g:
	switch x + 5 {
	case 0:
		goto u
	default:
		goto v
	case 2:
		goto E
	case 5:
		i = p
		goto h
	case 6:
		goto F
	}
D:
	O = Fn13293(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 23
	goto f
E:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if ad != 1 {
		goto k
	}
	ae = Fn13288(m, c, -15)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto G
	}
	goto C
F:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[71])))
	if l3 != 4 {
		goto H
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[70])))
	if uint32(e) < 2 {
		j = g
		goto e
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if X != 31 {
		j = g
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if Y != 139 {
		j = g
		goto e
	}
	Fn21447(m, l0, 8901045, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aa == 0 {
		goto I
	}
	ab = Fn13293(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	b = 23
	goto b
H:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[70])))
	j = W
	goto e
I:
	b = 23
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[70]))) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[72]))) = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	i = p
	goto h
z:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
	Fn21447(m, l0, 8573175, d+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto A
B:
	b = 61
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	Fn21447(m, l0, 8573175, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto x
y:
	b = 61
	goto b
p:
	k = e
	goto q
r:
	l = 23
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = C
	Fn21447(m, l0, 8573175, d+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	b = 61
	goto b
}
func Fn21978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, b, U, r, V, s, W, X, Y, t, Z, u, l, aa, ab int32
	var ac, v, ad, w, ae, af, x, ag, ah, y, n, ai, z, A, B, k int32
	var f, C, aj, ak, al, g, D, am, E, F, an, G, H, I, o, J int32
	var ao, d, ap, K, p, L, h, aq, ar, N, as, O, at, P, au, av int32
	var aw, ax, e, ay, az, aA, aB, aC, aD, aE, Q, R, aF, i int32
	var q, S, aG, aH, aI, T int64
	j = m.G0
	c = j + -64
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = Fn21693(m, l1)
	a = m.M
	q = Fn21381(m, l1, U)
	a = m.M
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	if l1 == r {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if V&8 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if s != 0 {
		goto i
	}
j:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y <= 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if uint32(t) <= 7 {
		goto k
	}
	u = 9137611
l:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l)+22)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l)+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	if aa&1 != 0 {
		goto m
	}
	v = 8439047
n:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	Fn21452(m, l1, l0, 8430679, j+-16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w)+22)))
	if ae&1 != 0 {
		goto o
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if x&3 == 0 {
		goto p
	}
q:
	ag = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ah = m.G0
	y = 16
	n = ah - y
	m.G0 = n
	ai = Fn22109(m, 1, ag, n+12)
	a = m.M
	m.G0 = n + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if 0 < ai {
		goto r
	}
	B = z
s:
	k = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = B & 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	al = m.G0
	g = al - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	D = b + 24
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	if q < 0 {
		goto t
	}
	if C&3 == 0 {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	if am&1 == 0 {
		goto f
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	G = 1
	H = int32(uint32(an&2) >> (uint(G) % 32))
	I = g + 12
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	o = Fn27955(m, F)
	a = m.M
	J = o + G
	if 108 < uint32(J) {
		h = 100
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, _consts[76]))
	d = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, 1, 144)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if d == 0 {
		h = 27
		goto g
	}
	K = 3
	*(*uint16)(unsafe.Add(a, uint32(d)+32)) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 25769803779
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o + K
	if H != 0 {
		goto u
	}
	p = J
v:
	if p != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	h = 0
g:
	if h != 0 {
		goto y
	}
	N = Fn21987(m, l1, 0, g+12, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	if N != 0 {
		goto z
	}
	O = 27
A:
	e = O
c:
	m.G0 = g + 16
	if e == 0 {
		i = k
		goto d
	}
	if e == 28 {
		goto B
	}
	if e == 81 {
		i = k
		goto d
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if ay&3 != 0 {
		goto C
	}
D:
	i = e
d:
	m.G0 = c - -64
	return i
i:
	W = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if W <= 0 {
		goto b
	}
	goto j
k:
	Z = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[77])))
	u = Z
	goto l
m:
	v = 8484025
	goto n
a:
	return 0
B:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	Q = l1 + 1056
	Fn22133(m, Q)
	a = m.M
	switch int32(1) {
	case 0:
		R = 1320
		goto h
	case 1:
		goto E
	default:
		T = 0
	}
F:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aE
	Fn21447(m, l1, 8531874, j+-32)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	i = 28
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	Fn21447(m, l1, 8422242, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = 2
	goto d
o:
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(af)
	goto q
r:
	A = z | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(A)
	B = A
	goto s
t:
	e = 28
	goto c
f:
	if q == 0 {
		goto G
	}
	S = q
H:
	if l1 == 0 {
		goto e
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if at&8 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if P != 0 {
		goto I
	}
J:
	Fn21450(m, l1, 8899665, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
e:
	aw = Fn22008(m, l1, C, f, aj, int32(uint32(ak&4)>>2), S, 1, D, l2)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = aw
	goto c
u:
	p = o
	goto v
w:
	if H != 0 {
		goto K
	}
	L = 34
L:
	base.MemoryCopy(m, d+L, F, p)
	goto x
K:
	L = 35
	goto L
y:
	if h != 100 {
		e = h
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	Fn21447(m, l1, 9264857, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = 6
	goto c
z:
	O = 0
	goto A
G:
	S = 300000
	goto H
I:
	au = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if au <= 0 {
		goto e
	}
	goto J
C:
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA
	Fn21447(m, l1, 8573390, j+-48)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto D
h:
	aG = Fn22135(m, Q, l1+1072)
	a = m.M
	aH = *(*int64)(unsafe.Add(a, uint32(l1+R)))
	aI = base.I64_div_s(aG-aH, int64(1000))
	T = aI
	goto F
E:
	R = 1328
	goto h
}
func Fn22506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, j, k, l, n, o, ax, ay, az, aA, aB, aC, y, z, A, g int32
	var B, C, D, E, F, p, aD, e, G, aE, h, S, aF, aG, T, aH int32
	var aI, U, aJ, V, aK, aL, aM, aN, H, I, J, K, q, W, r, s int32
	var f, t, L, X, aO, c, N, aP, d, Y, aQ, aR, Z, aS, u, aa int32
	var aT, v, ab, aU, ac, ad, aV, w, ae, aW, aX, aY, O, aZ, af, a0 int32
	var a1, ag, a2, a3, a4, ah, a5, a6, a7, P, ai, aj, ak, al, am, an int32
	var ao, ap, x, aq, ar, a8, as, at, a9, ba, au, bb, i, bc, Q, bd int32
	var av, aw, be, bf, bg, bh, bi, R int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		j = *(*int32)(unsafe.Add(a, uint32(l0)+456))
		k = *(*int32)(unsafe.Add(a, uint32(j)+32))
		l = *(*int32)(unsafe.Add(a, uint32(j)+28))
		n = *(*int32)(unsafe.Add(a, uint32(j)+24))
		o = *(*int32)(unsafe.Add(a, uint32(j)+20))
		ax = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		ay = *(*int32)(unsafe.Add(a, uint32(ax&3<<2)+uint32(_consts[78])))
		az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		aB = *(*int32)(unsafe.Add(a, uint32(l1)))
		aC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		y = l2
		z = l3
		A = l4
		g = ay
		B = aC
		for {
			C = y << 2
			D = *(*int32)(unsafe.Add(a, uint32(az+C)))
			E = *(*int32)(unsafe.Add(a, uint32(C+aA)))
			F = *(*int32)(unsafe.Add(a, uint32(C+aB)))
			p = *(*int32)(unsafe.Add(a, uint32(z)))
			if p&3 != 0 {
				aD = int32(*(*int16)(unsafe.Add(a, uint32(F))))
				e = 1
				G = aD << (uint(e) % 32)
				aE = int32(*(*int16)(unsafe.Add(a, uint32(D))))
				h = 2
				S = aE << (uint(h) % 32)
				aF = *(*int32)(unsafe.Add(a, uint32(l+S)))
				aG = int32(*(*int16)(unsafe.Add(a, uint32(E))))
				T = aG << (uint(h) % 32)
				aH = *(*int32)(unsafe.Add(a, uint32(k+T)))
				aI = int32(*(*uint16)(unsafe.Add(a, uint32(G+(b+(aF+aH)>>16<<(uint(e)%32))+g&254))))
				U = 3
				aJ = *(*int32)(unsafe.Add(a, uint32(S+o)))
				V = g << (uint(e) % 32) & 510
				aK = int32(*(*uint16)(unsafe.Add(a, uint32(b+aJ<<(uint(e)%32)+G+V))))
				aL = *(*int32)(unsafe.Add(a, uint32(T+n)))
				aM = int32(*(*int16)(unsafe.Add(a, uint32(b+aL<<(uint(e)%32)+G+V))))
				aN = aI<<(uint(U)%32)&2016 | aK<<8&63488 | int32(uint32(aM)>>(uint(U)%32))
				*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aN)
				H = D + h
				I = E + h
				J = F + h
				K = p + 4
				q = B - e
			} else {
				H = D
				I = E
				J = F
				K = p
				q = B
			}
			W = int32(uint32(q) >> 1)
			if W != 0 {
				r = H
				s = I
				f = g
				t = J
				L = K
				X = W
				for {
					aO = int32(*(*int16)(unsafe.Add(a, uint32(t))))
					c = 1
					N = aO << (uint(c) % 32)
					aP = int32(*(*int16)(unsafe.Add(a, uint32(r))))
					d = 2
					Y = aP << (uint(d) % 32)
					aQ = *(*int32)(unsafe.Add(a, uint32(l+Y)))
					aR = int32(*(*int16)(unsafe.Add(a, uint32(s))))
					Z = aR << (uint(d) % 32)
					aS = *(*int32)(unsafe.Add(a, uint32(k+Z)))
					u = 16
					aa = 254
					aT = int32(*(*uint16)(unsafe.Add(a, uint32(N+(b+(aQ+aS)>>(uint(u)%32)<<(uint(c)%32))+f&aa))))
					v = 3
					ab = 2016
					aU = *(*int32)(unsafe.Add(a, uint32(Y+o)))
					ac = 510
					ad = f << (uint(c) % 32) & ac
					aV = int32(*(*uint16)(unsafe.Add(a, uint32(b+aU<<(uint(c)%32)+N+ad))))
					w = 8
					ae = 63488
					aW = *(*int32)(unsafe.Add(a, uint32(n+Z)))
					aX = int32(*(*int16)(unsafe.Add(a, uint32(b+aW<<(uint(c)%32)+N+ad))))
					aY = int32(*(*int16)(unsafe.Add(a, uint32(t+d))))
					O = aY << (uint(c) % 32)
					aZ = int32(*(*int16)(unsafe.Add(a, uint32(r+d))))
					af = aZ << (uint(d) % 32)
					a0 = *(*int32)(unsafe.Add(a, uint32(l+af)))
					a1 = int32(*(*int16)(unsafe.Add(a, uint32(s+d))))
					ag = a1 << (uint(d) % 32)
					a2 = *(*int32)(unsafe.Add(a, uint32(k+ag)))
					a3 = int32(*(*uint16)(unsafe.Add(a, uint32(O+(b+(a0+a2)>>(uint(u)%32)<<(uint(c)%32))+int32(uint32(f)>>(uint(w)%32))&aa))))
					a4 = *(*int32)(unsafe.Add(a, uint32(af+o)))
					ah = int32(uint32(f)>>7) & ac
					a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b+a4<<(uint(c)%32)+O+ah))))
					a6 = *(*int32)(unsafe.Add(a, uint32(n+ag)))
					a7 = int32(*(*int16)(unsafe.Add(a, uint32(b+a6<<(uint(c)%32)+O+ah))))
					*(*int32)(unsafe.Add(a, uint32(L))) = aT<<(uint(v)%32)&ab | aV<<(uint(w)%32)&ae | int32(uint32(aX)>>(uint(v)%32)) | (a3<<(uint(v)%32)&ab|a5<<(uint(w)%32)&ae|int32(uint32(a7)>>(uint(v)%32)))<<(uint(u)%32)
					P = 4
					ai = r + P
					aj = s + P
					ak = t + P
					al = L + w
					am = base.I32_rotl(f, u)
					an = X - c
					if an != 0 {
						r = ai
						s = aj
						f = am
						t = ak
						L = al
						X = an
						continue
					}
					break
					break
				}
				ao = ai
				ap = aj
				x = am
				aq = ak
				ar = al
			} else {
				ao = H
				ap = I
				x = g
				aq = J
				ar = K
			}
			if q&1 != 0 {
				a8 = int32(*(*int16)(unsafe.Add(a, uint32(ao))))
				as = 2
				at = a8 << (uint(as) % 32)
				a9 = *(*int32)(unsafe.Add(a, uint32(l+at)))
				ba = int32(*(*int16)(unsafe.Add(a, uint32(ap))))
				au = ba << (uint(as) % 32)
				bb = *(*int32)(unsafe.Add(a, uint32(k+au)))
				i = 1
				bc = int32(*(*int16)(unsafe.Add(a, uint32(aq))))
				Q = bc << (uint(i) % 32)
				bd = int32(*(*uint16)(unsafe.Add(a, uint32(b+(a9+bb)>>16<<(uint(i)%32)+Q+x&254))))
				av = 3
				aw = x << (uint(i) % 32) & 510
				be = *(*int32)(unsafe.Add(a, uint32(at+o)))
				bf = int32(*(*uint16)(unsafe.Add(a, uint32(aw+(b+be<<(uint(i)%32)+Q)))))
				bg = *(*int32)(unsafe.Add(a, uint32(au+n)))
				bh = int32(*(*int16)(unsafe.Add(a, uint32(b+bg<<(uint(i)%32)+Q+aw))))
				bi = bd<<(uint(av)%32)&2016 | bf<<8&63488 | int32(uint32(bh)>>(uint(av)%32))
				*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(bi)
			} else {
			}
			R = 1
			if uint32(R) < uint32(A) {
				y = y + R
				z = z + 4
				A = A - R
				g = x
				B = q
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var an, k, ao, ap, b, l, d, e, aq, C, ar, n, as, D, at, p int32
	var E, au, F, av, q, G, aw, ax, r, H, I, ay, az, s, aA, aB int32
	var t, J, aC, aD, u, K, L, N, f, O, P, Q, R, S, T, U int32
	var V, g, c, v, aE, h, w, W, x, X, Y, y, Z, aa, o, z int32
	var ab, A, ac, aF, B, ad, ae, i, j, aG, aH, af, ag, ah, ai, aI int32
	var aJ, aj, ak, aK, aL, aM, al, am int32
	an = m.G0
	k = an - 208
	m.G0 = k
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	l = 0
	for {
		d = l + k
		e = l + ap
		aq = *(*int32)(unsafe.Add(a, uint32(e+128)))
		C = -64
		ar = int32(*(*int16)(unsafe.Add(a, uint32(b-C))))
		n = aq * ar
		as = *(*int32)(unsafe.Add(a, uint32(e+192)))
		D = 96
		at = int32(*(*int16)(unsafe.Add(a, uint32(b+D))))
		p = as * at
		E = (n - p) * 7223
		au = *(*int32)(unsafe.Add(a, uint32(e-C)))
		F = 32
		av = int32(*(*int16)(unsafe.Add(a, uint32(b+F))))
		q = au * av
		G = p + q
		aw = int32(*(*int16)(unsafe.Add(a, uint32(b))))
		ax = *(*int32)(unsafe.Add(a, uint32(e)))
		r = aw*ax<<13 | 1024
		H = G*10438 + r
		I = E + p*-637 + H
		ay = *(*int32)(unsafe.Add(a, uint32(e+160)))
		az = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
		s = ay * az
		aA = *(*int32)(unsafe.Add(a, uint32(e+F)))
		aB = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
		t = aA * aB
		J = (s + t) * 5027
		aC = *(*int32)(unsafe.Add(a, uint32(e+D)))
		aD = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
		u = aC * aD
		K = (u + t) * 7663
		L = (t - u) * 1395
		N = J + (K - L)
		f = 11
		*(*int32)(unsafe.Add(a, uint32(d+168))) = (I - N) >> (uint(f) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (I + N) >> (uint(f) % 32)
		O = (q - n) * 2578
		P = O + (n*-15083 + r) + E
		Q = (u + s) * -11295
		R = Q + (L + K)
		*(*int32)(unsafe.Add(a, uint32(d+140))) = (P - R) >> (uint(f) % 32)
		S = 28
		*(*int32)(unsafe.Add(a, uint32(d+S))) = (R + P) >> (uint(f) % 32)
		T = O + q*-20239 + H
		U = J + s*15326 + Q
		*(*int32)(unsafe.Add(a, uint32(d+112))) = (T - U) >> (uint(f) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+56))) = (U + T) >> (uint(f) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+84))) = ((n-G)*11585 + r) >> (uint(f) % 32)
		V = l + 4
		if V != S {
			b = b + 2
			l = V
			continue
		}
		break
		break
	}
	g = ao + 128
	c = k
	v = 0
	for {
		aE = *(*int32)(unsafe.Add(a, uint32(l3+v)))
		h = aE + l4
		w = *(*int32)(unsafe.Add(a, uint32(c+12)))
		W = 4
		x = *(*int32)(unsafe.Add(a, uint32(c+W)))
		X = (w + x) * 7663
		Y = (x - w) * 1395
		y = *(*int32)(unsafe.Add(a, uint32(c+20)))
		Z = (y + x) * 5027
		aa = X - Y + Z
		o = *(*int32)(unsafe.Add(a, uint32(c+16)))
		z = *(*int32)(unsafe.Add(a, uint32(c+24)))
		ab = (o - z) * 7223
		A = *(*int32)(unsafe.Add(a, uint32(c+8)))
		ac = z + A
		aF = *(*int32)(unsafe.Add(a, uint32(c)))
		B = aF<<13 + 131072
		ad = ac*10438 + B
		ae = ab + z*-637 + ad
		i = 18
		j = 1023
		aG = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aa+ae)>>(uint(i)%32))&j))))
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aG)
		aH = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ae-aa)>>(uint(i)%32))&j))))
		*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(aH)
		af = (w + y) * -11295
		ag = af + (X + Y)
		ah = (A - o) * 2578
		ai = ah + (o*-15083 + B) + ab
		aI = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ag+ai)>>(uint(i)%32))&j))))
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aI)
		aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ai-ag)>>(uint(i)%32))&j))))
		*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(aJ)
		aj = Z + y*15326 + af
		ak = ah + A*-20239 + ad
		aK = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aj+ak)>>(uint(i)%32))&j))))
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aK)
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(ak-aj)>>(uint(i)%32))&j))))
		*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(aL)
		aM = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32((o-ac)*11585+B)>>(uint(i)%32))&j))))
		*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(aM)
		al = 28
		am = v + W
		if am != al {
			c = c + al
			v = am
			continue
		}
		break
		break
	}
	m.G0 = k + 208
	return
}
func Fn22705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var af, s, ag, ah, f, b, x, d, g, y, z, k, ai, aj, ak, al int32
	var am, an, l, h, t, ao, ap, aq, A, ar, as, B, C, D, at, au int32
	var E, av, aw, F, ax, ay, G, H, az, I, J, n, K, L, N, O int32
	var P, Q, i, u, v, aA, e, c, w, R, o, aB, aC, aD, aE, aF int32
	var p, j, aG, S, aH, T, U, V, W, X, Y, Z, q, r, aI, aJ int32
	var aa, ab, aK, aL, ac, ad, ae int32
	af = m.G0
	s = af - 128
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	f = 0
	b = l2
	x = 9
c:
	if f != 16 {
		goto d
	}
e:
	P = 1
	Q = x - P
	if uint32(P) < uint32(Q) {
		f = f + 4
		b = b + 2
		x = Q
		goto c
	}
	i = ag + 128
	u = l3
	v = 0
f:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	e = aA + l4
	c = v + s
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	R = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if w|R != 0 {
		j = R
		goto a
	}
	o = 0
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB != 0 {
		j = o
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aC != 0 {
		j = o
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aD != 0 {
		j = o
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aE != 0 {
		j = o
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i+int32(uint32(aF+16)>>5)&1023))))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	ac = p
	ad = 3
g:
	*(*uint8)(unsafe.Add(a, uint32(e+ad))) = uint8(ac)
	ae = v + 32
	if ae != 128 {
		u = u + 4
		v = ae
		goto f
	}
	return
d:
	d = f + ah
	g = f + s
	y = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	if (y|z)&65535 != 0 {
		h = z
		goto b
	}
	k = 0
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(b+48))))
	if ai != 0 {
		h = k
		goto b
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b+80))))
	if aj != 0 {
		h = k
		goto b
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b+96))))
	if ak != 0 {
		h = k
		goto b
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(b+112))))
	if al != 0 {
		h = k
		goto b
	}
	am = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	l = am * an << 2
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g - -64))) = l
	*(*int32)(unsafe.Add(a, uint32(g+32))) = l
	N = l
	O = 96
h:
	*(*int32)(unsafe.Add(a, uint32(s+(O+f)))) = N
	goto e
b:
	t = 96
	ao = int32(*(*int16)(unsafe.Add(a, uint32(b+t))))
	ap = *(*int32)(unsafe.Add(a, uint32(d+192)))
	aq = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	A = ao*ap*-6270 + aq*base.I32_extend16_s(h)*15137
	ar = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	B = ar * as << 14
	C = 2048
	D = A + B + C
	at = *(*int32)(unsafe.Add(a, uint32(d+160)))
	au = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
	E = at * au
	av = *(*int32)(unsafe.Add(a, uint32(d+224)))
	aw = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
	F = av * aw
	ax = *(*int32)(unsafe.Add(a, uint32(d+t)))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
	G = ax * ay
	H = 32
	az = *(*int32)(unsafe.Add(a, uint32(d+H)))
	I = az * y
	J = E*-4926 + F*-4176 + G*7373 + I*20995
	n = 12
	*(*int32)(unsafe.Add(a, uint32(g))) = (D + J) >> (uint(n) % 32)
	*(*int32)(unsafe.Add(a, uint32(g+t))) = (D - J) >> (uint(n) % 32)
	K = B - A + C
	L = E*11893 + F*-1730 + G*-17799 + I*8697
	*(*int32)(unsafe.Add(a, uint32(g+H))) = (K + L) >> (uint(n) % 32)
	N = (K - L) >> (uint(n) % 32)
	O = 64
	goto h
a:
	aG = *(*int32)(unsafe.Add(a, uint32(c+24)))
	S = aG*-6270 + j*15137
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aH << 14
	U = 262144
	V = S + T + U
	W = *(*int32)(unsafe.Add(a, uint32(c+28)))
	X = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Z = W*-4176 + w*20995 + X*-4926 + Y*7373
	q = 19
	r = 1023
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i+int32(uint32(V+Z)>>(uint(q)%32))&r))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i+int32(uint32(V-Z)>>(uint(q)%32))&r))))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aJ)
	aa = T - S + U
	ab = W*-1730 + w*8697 + X*11893 + Y*-17799
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i+int32(uint32(aa+ab)>>(uint(q)%32))&r))))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i+int32(uint32(aa-ab)>>(uint(q)%32))&r))))
	ac = aL
	ad = 2
	goto g
}
func Fn22732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, c, b, d, p, C, as, at, D, au, E, F, q, G, H, av int32
	var e, aw, I, J, ax, K, ay, az, L, N, O, r, P, Q, aA, aB int32
	var aC, aD, s, h, t, u, R, S, T, U, aE, v, aF, V, W, aG int32
	var aH, aI, i, aJ, X, Y, Z, aK, aa, ab, ac, j, ad, ae, af, ag int32
	var w, f, ah, aL, k, l, aM, ai, aN, aO, x, aj, y, ak, aP, aQ int32
	var al, z, g, am, aR, n, aS, an, aT, aU, A, ao, B, ap, aV, aW int32
	var aq, ar int32
	o = 0
	if l3 <= o {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if d <= 0 {
		goto c
	}
	if c != 0 {
		goto d
	}
	ab = b + 72
	ac = b + 84
	j = d & 3
	ad = d & 2147483644
	ae = base.B2i32(uint32(d) < 4)
	af = o
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag != 0 {
		goto f
	}
	z = 0
	if ae == z {
		goto g
	}
	ao = z
h:
	B = ab + ao<<2
	ap = j
i:
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	aW = 0
	*(*uint16)(unsafe.Add(a, uint32(aV))) = uint16(aW)
	aq = ap - 1
	if aq != 0 {
		B = B + 4
		ap = aq
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = base.B2i32(ag == 0)
	ar = af + 1
	if ar != l3 {
		af = ar
		goto e
	}
a:
	return
c:
	p = l2
	C = l3
j:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if c != 0 {
		goto k
	}
l:
	at = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = base.B2i32(at == 0)
	D = C - 1
	if D != 0 {
		p = p + 4
		C = D
		goto j
	}
	goto a
k:
	base.MemoryFill(m, as, int32(0), c)
	goto l
d:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	E = b + 72
	F = c - 1
	q = o
m:
	G = q << 2
	H = l2 + G
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if c != 0 {
		goto n
	}
o:
	e = 0
p:
	aw = *(*int32)(unsafe.Add(a, uint32(G+l1)))
	I = aw + e
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ax != 0 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(E+e<<2)))
	L = J
	N = az
	O = I
	r = 1
	P = d
r:
	Q = e << 2
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(Q+aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+Q)))
	s = 0
	h = L
	t = N
	u = O
	R = s
	S = s
	T = c
	U = s
s:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = t + r<<1
	aF = int32(*(*int16)(unsafe.Add(a, uint32(v))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aE+(au+(S+aF+8)>>4)))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aD+V))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aH = W + aG
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aH)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(W+aB))))
	i = V - aI
	aJ = i*3 + U
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(aJ)
	X = i*5 + R
	Y = T - 1
	if Y != 0 {
		h = h + r
		t = v
		u = u + P
		R = i
		S = i * 7
		T = Y
		U = X
		goto s
	}
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(X)
	Z = e + 1
	if Z != d {
		e = Z
		goto p
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = base.B2i32(aK == 0)
	aa = q + 1
	if aa != l3 {
		q = aa
		goto m
	}
	goto a
n:
	base.MemoryFill(m, av, int32(0), c)
	goto o
q:
	K = 2
	ay = *(*int32)(unsafe.Add(a, uint32(E+e<<(uint(K)%32))))
	L = J + F
	N = ay + c<<1 + K
	O = I + F*d
	r = -1
	P = 0 - d
	goto r
f:
	w = 0
	if ae == w {
		goto t
	}
	aj = w
u:
	y = ab + aj<<2
	ak = j
v:
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	aQ = 0
	*(*uint16)(unsafe.Add(a, uint32(aP+2))) = uint16(aQ)
	al = ak - 1
	if al != 0 {
		y = y + 4
		ak = al
		goto v
	}
	goto b
t:
	f = ac
	ah = w
w:
	aL = *(*int32)(unsafe.Add(a, uint32(f-12)))
	k = 2
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(aL+k))) = uint16(l)
	aM = *(*int32)(unsafe.Add(a, uint32(f-8)))
	*(*uint16)(unsafe.Add(a, uint32(aM+k))) = uint16(l)
	ai = 4
	aN = *(*int32)(unsafe.Add(a, uint32(f-ai)))
	*(*uint16)(unsafe.Add(a, uint32(aN+k))) = uint16(l)
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint16)(unsafe.Add(a, uint32(aO+k))) = uint16(l)
	x = ah + ai
	if ad != x {
		f = f + 16
		ah = x
		goto w
	}
	if j == 0 {
		goto b
	}
	aj = x
	goto u
g:
	g = ac
	am = z
x:
	aR = *(*int32)(unsafe.Add(a, uint32(g-12)))
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(n)
	aS = *(*int32)(unsafe.Add(a, uint32(g-8)))
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(n)
	an = 4
	aT = *(*int32)(unsafe.Add(a, uint32(g-an)))
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(n)
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(n)
	A = am + an
	if ad != A {
		g = g + 16
		am = A
		goto x
	}
	if j == 0 {
		goto b
	}
	ao = A
	goto h
}
func Fn22744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, h, q, r, s, aD, aE, aF, t, aG, I, u, J, K, L int32
	var aH, aI, N, aJ, O, P, Q, v, R, S, c, e, f, T, U, w int32
	var V, W, X, Y, Z, aa, ab, ac, aK, g, aL, x, i, d, aM, ad int32
	var ae, af, aN, ag, aO, ah, aP, aQ, ai, aj, aR, ak, aS, aT, al, am int32
	var an, ao, aU, ap, aq, j, aV, aW, aX, k, y, aY, l, aZ, n, a0 int32
	var z, A, ar, as, at, au, av, o, B, aw, C, D, ax, p, ay, az int32
	var aA, E, aB, F, G, aC int32
	H = 0
	if H < l3 {
		goto a
	}
b:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l3 != 1 {
		goto d
	}
	E = o
e:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if E != 0 {
		goto f
	}
	F = aB
g:
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	aC = base.B2i32(E == G)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	return
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	q = h * 6
	if h == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	I = h - 1
	u = H
i:
	J = u << 2
	K = *(*int32)(unsafe.Add(a, uint32(l2+J)))
	L = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aH != 0 {
		goto j
	}
	N = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = L
	P = N
	Q = K
	v = 3
	R = N
	S = aJ
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	c = 0
	e = O
	f = S
	T = c
	U = c
	w = Q
	V = c
	W = c
	X = c
	Y = c
	Z = c
	aa = c
	ab = c
	ac = h
l:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	g = f + v<<1
	aL = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	x = 8
	i = 4
	d = 2
	aM = *(*int32)(unsafe.Add(a, uint32(t+(V+aL+x)>>(uint(i)%32)<<(uint(d)%32))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aK+(r+aM)))))
	ae = 3
	af = int32(uint32(ad) >> (uint(ae) % 32))
	aN = *(*int32)(unsafe.Add(a, uint32(aG+af<<(uint(d)%32))))
	ag = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e+ag))))
	ah = g + d
	aP = int32(*(*int16)(unsafe.Add(a, uint32(ah))))
	aQ = *(*int32)(unsafe.Add(a, uint32(t+(T+aP+x)>>(uint(i)%32)<<(uint(d)%32))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(aO+(r+aQ)))))
	aj = int32(uint32(ai) >> (uint(d) % 32))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e+d))))
	ak = g + i
	aS = int32(*(*int16)(unsafe.Add(a, uint32(ak))))
	aT = *(*int32)(unsafe.Add(a, uint32(t+(U+aS+x)>>(uint(i)%32)<<(uint(d)%32))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aR+(r+aT)))))
	am = int32(uint32(al) >> (uint(ae) % 32))
	an = aN + aj<<6 + am<<(uint(ag)%32)
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if ao != 0 {
		goto m
	}
	Fn22748(m, l0, af, aj, am)
	a = m.M
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	ap = aU
n:
	aq = 1
	j = ap&65535 - aq
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(j)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(j+aF))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(j+aE))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(j+aD))))
	k = al - aX
	y = 3
	aY = k*y + Y
	*(*uint16)(unsafe.Add(a, uint32(f+4))) = uint16(aY)
	l = ai - aW
	aZ = l*y + X
	*(*uint16)(unsafe.Add(a, uint32(f+2))) = uint16(aZ)
	n = ad - aV
	a0 = n*y + W
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(a0)
	z = 7
	A = 5
	ar = k*A + ab
	as = l*A + aa
	at = n*A + Z
	au = ac - aq
	if au != 0 {
		e = e + v
		f = g
		T = l * z
		U = k * z
		w = w + R
		V = n * z
		W = at
		X = as
		Y = ar
		Z = n
		aa = l
		ab = k
		ac = au
		goto l
	}
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(at)
	*(*uint16)(unsafe.Add(a, uint32(ak))) = uint16(ar)
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(as)
	av = u + 1
	if av != l3 {
		u = av
		goto i
	}
	goto b
j:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = L + I*3
	P = 0
	Q = K + I
	v = -3
	R = -1
	S = aI + q + 6
	goto k
m:
	ap = ao
	goto n
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aw = B + q + 6
	if o != 0 {
		goto o
	}
	C = aw
p:
	if o != 0 {
		goto q
	}
	D = B
r:
	ax = l3 & 2147483646
s:
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	ay = ax - 2
	if ay != 0 {
		ax = ay
		goto s
	}
	az = 0
	aA = base.B2i32(o != az)
	if l3&1 == az {
		aC = aA
		goto h
	}
	E = aA
	goto e
o:
	C = B
	goto p
q:
	D = aw
	goto r
f:
	F = aB + q + 6
	goto g
}
func Fn22826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, h, aG, aH, aI, aJ, L, aK, N, e, b, l, O, n, o, p int32
	var q, P, r, Q, s, R, S, T, U, i, V, W, X, Y, aL, Z int32
	var t, aM, aa, ab, ac, aN, ad, f, c, u, ae, v, w, x, y, af int32
	var z, ag, A, ah, ai, aj, ak, j, al, am, an, ao, aO, ap, aP, B int32
	var C, aq, aQ, ar, g, d, D, as, E, F, G, H, at, I, au, J int32
	var av, aw, ax, ay, k, az, aA, aB, aC, aR, aD, aS, aE, K, aT, aU int32
	aF = m.G0
	h = aF - 16
	m.G0 = h
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if aG&8 != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	if L == 127 {
		goto c
	}
	t = L
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+101)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aa = aM & -12
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aa)
	ab = l0 + 100
	ac = t + 1
	if ac&255 == 127 {
		goto e
	}
	B = aa
	C = ac
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(l0)+102)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l3
	aq = C + 1
	if aq&255 == 127 {
		goto g
	}
	aE = B
	K = aq
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+105)) = uint8(K)
	aT = aE & 244
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(aT)
	aU = K + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aU)
	m.G0 = h + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+128))
	m.T0[aI].(func(*base.Module, int32, int32))(m, l0, h+12)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		goto b
	}
	return
c:
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aK)
	N = 0
i:
	e = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	b = 0
	l = 127
	O = -1
j:
	n = l0 + b
	o = int32(*(*int8)(unsafe.Add(a, uint32(n+102))))
	p = int32(*(*int8)(unsafe.Add(a, uint32(n+101))))
	q = int32(*(*int8)(unsafe.Add(a, uint32(n+100))))
	P = base.B2i32(e < q) & base.B2i32(q < l)
	if P != 0 {
		goto k
	}
	r = l
l:
	Q = base.B2i32(e < p) & base.B2i32(p < r)
	if Q != 0 {
		goto m
	}
	s = r
n:
	R = base.B2i32(e < o) & base.B2i32(o < s)
	if R != 0 {
		goto o
	}
	S = s
p:
	if P != 0 {
		goto q
	}
	T = O
r:
	if Q != 0 {
		goto s
	}
	U = T
t:
	if R != 0 {
		goto u
	}
	i = U
v:
	V = b + 3
	if V != 24 {
		b = V
		l = S
		O = i
		goto j
	}
	if i < 0 {
		Z = e
		goto w
	}
	W = 1
	X = e + W
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(i+(l0+100)))) = uint8(X)
	Y = N + W
	if Y != 24 {
		N = Y
		goto i
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	Z = aL
w:
	t = Z + 1
	goto d
k:
	r = q
	goto l
m:
	s = p
	goto n
o:
	S = o
	goto p
q:
	T = b
	goto r
s:
	U = b + 1
	goto t
u:
	i = b + 2
	goto v
e:
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aN)
	ad = 0
x:
	f = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	c = 0
	u = 127
	ae = -1
y:
	v = l0 + c
	w = int32(*(*int8)(unsafe.Add(a, uint32(v+102))))
	x = int32(*(*int8)(unsafe.Add(a, uint32(v+101))))
	y = int32(*(*int8)(unsafe.Add(a, uint32(v+100))))
	af = base.B2i32(f < y) & base.B2i32(y < u)
	if af != 0 {
		goto z
	}
	z = u
A:
	ag = base.B2i32(f < x) & base.B2i32(x < z)
	if ag != 0 {
		goto B
	}
	A = z
C:
	ah = base.B2i32(f < w) & base.B2i32(w < A)
	if ah != 0 {
		goto D
	}
	ai = A
E:
	if af != 0 {
		goto F
	}
	aj = ae
G:
	if ag != 0 {
		goto H
	}
	ak = aj
I:
	if ah != 0 {
		goto J
	}
	j = ak
K:
	al = c + 3
	if al != 24 {
		c = al
		u = ai
		ae = j
		goto y
	}
	if j < 0 {
		ap = f
		goto L
	}
	am = 1
	an = f + am
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(j+ab))) = uint8(an)
	ao = ad + am
	if ao != 24 {
		ad = ao
		goto x
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	ap = aO
L:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	B = aP & -12
	C = ap + 1
	goto f
z:
	z = y
	goto A
B:
	A = x
	goto C
D:
	ai = w
	goto E
F:
	aj = c
	goto G
H:
	ak = c + 1
	goto I
J:
	j = c + 2
	goto K
g:
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aQ)
	ar = 0
M:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+124)))
	d = 0
	D = 127
	as = -1
N:
	E = l0 + d
	F = int32(*(*int8)(unsafe.Add(a, uint32(E+102))))
	G = int32(*(*int8)(unsafe.Add(a, uint32(E+101))))
	H = int32(*(*int8)(unsafe.Add(a, uint32(E+100))))
	at = base.B2i32(g < H) & base.B2i32(H < D)
	if at != 0 {
		goto O
	}
	I = D
P:
	au = base.B2i32(g < G) & base.B2i32(G < I)
	if au != 0 {
		goto Q
	}
	J = I
R:
	av = base.B2i32(g < F) & base.B2i32(F < J)
	if av != 0 {
		goto S
	}
	aw = J
T:
	if at != 0 {
		goto U
	}
	ax = as
V:
	if au != 0 {
		goto W
	}
	ay = ax
X:
	if av != 0 {
		goto Y
	}
	k = ay
Z:
	az = d + 3
	if az != 24 {
		d = az
		D = aw
		as = k
		goto N
	}
	if k < 0 {
		aD = g
		goto aa
	}
	aA = 1
	aB = g + aA
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(k+ab))) = uint8(aB)
	aC = ar + aA
	if aC != 24 {
		ar = aC
		goto M
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+124)))
	aD = aR
aa:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	aE = aS
	K = aD + 1
	goto h
O:
	I = H
	goto P
Q:
	J = G
	goto R
S:
	aw = F
	goto T
U:
	ax = d
	goto V
W:
	ay = d + 1
	goto X
Y:
	k = d + 2
	goto Z
}
func Fn23153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a3, d, aj, a4, b, A, ak, al, B, am, C, an, ao, D, ap, E int32
	var aq, F, G, ar, H, as, at, f, g, i, o, a5, I, r, s, J int32
	var au, K, av, aw, L, t, u, N, ax, ay, az, O, v, P, aA, Q int32
	var aB, aC, R, h, j, S, aD, aE, a6, p, a7, a8, aF, a9, ba, bb int32
	var bc, aG, bd, aH, be, bf, bg, aI, bh, bi, bj, bk, aJ, bl, bm, bn int32
	var bo, bp, bq, aK, c, br, bs, bt, bu, l, aL, aM, aN, aO, w, aP int32
	var T, U, aQ, V, bv, bw, aR, W, aS, X, Y, aT, bx, Z, aa, ab int32
	var x, ac, by, bz, aU, aV, ad, ae, af, ag, aW, ah, aX, bA, aY, bB int32
	var bC, aZ, q, bD, bE, bF, bG, e, k, bH, y, bI, bJ, bK, bL, bM int32
	var n, z, a0, bN, bO, bP, a1, ai, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var a2, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int64
	_, _, _, _, _ = bS, bV, bY, b0, b2
	a3 = m.G0
	d = a3 - 176
	m.G0 = d
	aj = d + 168
	a4 = m.G0
	b = a4 - 32
	m.G0 = b
	A = 24
	if (b^l1)&3 != 0 {
		goto n
	}
	if l1&3 == 0 {
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ak)
	if ak == 0 {
		goto p
	}
	al = 1
	B = b + al
	am = 23
	C = l1 + al
	if C&3 == 0 {
		goto q
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(an)
	if an == 0 {
		h = am
		j = B
		goto c
	}
	ao = 2
	D = b + ao
	ap = 22
	E = l1 + ao
	if E&3 == 0 {
		goto r
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aq)
	if aq == 0 {
		h = ap
		j = D
		goto c
	}
	F = 3
	G = b + F
	ar = 21
	H = l1 + F
	if H&F == 0 {
		goto s
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(as)
	if as == 0 {
		h = ar
		j = G
		goto c
	}
	at = 4
	f = 20
	g = b + at
	i = l1 + at
	o = 1
d:
	if o == 0 {
		R = g
		goto i
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a5 == 0 {
		goto t
	}
	if uint32(f) < 4 {
		t = f
		u = g
		N = i
		goto j
	}
	I = f
	r = g
	s = i
u:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	au = -2139062144
	if (16843008-J|J)&au != au {
		ax = I
		ay = r
		az = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	K = 4
	av = r + K
	aw = s + K
	L = I - K
	if 3 < uint32(L) {
		I = L
		r = av
		s = aw
		goto u
	}
	t = L
	u = av
	N = aw
j:
	if t == 0 {
		R = u
		goto i
	}
	ax = t
	ay = u
	az = N
v:
	O = ax
	v = ay
	P = az
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aA)
	if aA == 0 {
		goto x
	}
	Q = 1
	aB = v + Q
	aC = O - Q
	if aC != 0 {
		O = aC
		v = aB
		P = P + Q
		goto w
	}
	R = aB
i:
	h = 0
	j = R
c:
	if h != 0 {
		goto y
	}
z:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = S
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(S)
	aD = 45
	aE = Fn27947(m, b, aD)
	a = m.M
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if a6 == aD {
		goto A
	}
	p = S
B:
	if p != 0 {
		goto C
	}
D:
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	if ba == 6386277 {
		c = 0
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	if bb|(bc^1918985593) == 0 {
		goto E
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)))
	if b4 == 32199698154616177 {
		goto F
	}
	aG = 4
	bd = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = b + aG
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if bd^1953394541|(be^104) == 0 {
		goto G
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if bf|(bg^1801807223) == 0 {
		c = aG
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)))
	b6 = int64(*(*uint32)(unsafe.Add(a, uint32(b+8))))
	if b5^8020179002706978167|(b6^6845550) == 0 {
		goto H
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)))
	if b7 == 34165556108420471 {
		goto I
	}
	aI = 8
	b8 = *(*int64)(unsafe.Add(a, uint32(b)))
	b9 = int64(*(*uint16)(unsafe.Add(a, uint32(b+aI))))
	if b8^7018113890281677156|(b9^114) == 0 {
		goto J
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)))
	cb = *(*int64)(unsafe.Add(a, uint32(b+7)))
	if ca^5726715485104727415|(cb^29401415240476239) == 0 {
		c = aI
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)))
	if bh == 7954788 {
		goto K
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)))
	cd = int64(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	if cc^8028073590768886116|(cd^100) == 0 {
		goto L
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	if bi|(bj^1920298856) == 0 {
		goto M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	aJ = b + 3
	bl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bk^1970170221|(bl^6648949) == 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bm^1868785011|(bn^6581871) == 0 {
		goto O
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if bo == 42 {
		goto P
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	if bp|(bq^1701736314) != 0 {
		goto Q
	}
	aK = 15
R:
	c = aK
a:
	m.G0 = b + 32
	if c == 16 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(l2)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+44))
	m.T0[bs].(func(*base.Module, int32, int32, int32))(m, d+144, l2, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bu {
		goto g
	}
	l = d + 144
	aL = 8687644
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if aN != 0 {
		goto S
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aT <= 0 {
		goto T
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aa = aT
	ab = aM
U:
	x = int32(uint32(aa+ab) >> 1)
	ac = *(*int32)(unsafe.Add(a, uint32(bx+x<<2)))
	if 0 <= ac {
		goto V
	}
	bz = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aU = bz + ac&2147483647
W:
	aV = Fn27948(m, aL, aU)
	a = m.M
	if aV < 0 {
		goto X
	}
	if aV == 0 {
		af = x
		ag = Z
		goto k
	}
	ad = aa
	ae = x + 1
Y:
	if ae < ad {
		aa = ad
		ab = ae
		goto U
	}
	q = 0
e:
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l2)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, l2, d+16, l4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = bF
	e = d + 80
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = 8
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bH)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24307284
	y = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if y == 0 {
		goto Z
	}
	if k < -1 {
		goto h
	}
	if 0&base.B2i32(k == -1) != 0 {
		goto h
	}
	if k == -1 {
		goto aa
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(y+k<<1))))
	if bJ != 0 {
		goto h
	}
	n = k
	z = 8
l:
	if n <= 1023 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	a0 = z | -32
ac:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n + 1
m:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bO {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+168))
	ai = Fn26640(m, d+16, bP+c*192+a1<<6+1080)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(ai)+4)))
	if 32 <= uint32(bR) {
		goto ad
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	bV = Fn26647(m, ai)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	if uint32(bU) < 32 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = bX + c*192 + a1<<6 + 1080
	bY = Fn26653(m, a2, e)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto b
	}
	b0 = Fn26680(m, a2)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
f:
	b2 = Fn26647(m, e)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto b
	}
g:
	m.G0 = d + 176
	return
n:
	t = A
	u = b
	N = l1
	goto j
o:
	f = A
	g = b
	i = l1
	o = 1
	goto d
p:
	h = A
	j = b
	goto c
q:
	f = am
	g = B
	i = C
	o = 1
	goto d
r:
	f = ap
	g = D
	i = E
	o = 1
	goto d
s:
	f = ar
	g = G
	i = H
	o = 1
	goto d
t:
	h = f
	j = g
	goto c
x:
	h = O
	j = v
	goto c
y:
	base.MemoryFill(m, j, int32(0), h)
	goto z
A:
	p = aE
	goto B
C:
	a7 = Fn27948(m, 8422982, p)
	a = m.M
	if a7 != 0 {
		goto ae
	}
	aF = 2
af:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF
ag:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(a9)
	goto D
ae:
	a8 = Fn27948(m, 8448281, p)
	a = m.M
	if a8 != 0 {
		goto ag
	}
	aF = 1
	goto af
E:
	c = 1
	goto a
F:
	c = 2
	goto a
G:
	c = 3
	goto a
H:
	c = 5
	goto a
I:
	c = 6
	goto a
J:
	c = 7
	goto a
K:
	c = 9
	goto a
L:
	c = 10
	goto a
M:
	c = 11
	goto a
N:
	c = 12
	goto a
O:
	c = 13
	goto a
P:
	c = 14
	goto a
Q:
	aK = 16
	goto R
b:
	return
k:
	aW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if aW != 0 {
		goto ah
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+af<<2)))
	aZ = bC
ai:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aZ
	q = 1
	goto e
S:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aO <= 0 {
		goto aj
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+20))
	T = aO
	U = aM
ak:
	aQ = T + U
	V = int32(*(*uint16)(unsafe.Add(a, uint32(aN+aQ&-2))))
	if V < aP {
		goto al
	}
	bw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aR = bw + V + (0 - aP)
am:
	W = int32(uint32(aQ) >> 1)
	aS = Fn27948(m, aL, aR)
	a = m.M
	if aS < 0 {
		goto an
	}
	if aS == 0 {
		af = W
		ag = w
		goto k
	}
	X = T
	Y = W + 1
ao:
	if Y < X {
		T = X
		U = Y
		goto ak
	}
	q = 0
	goto e
aj:
	q = 0
	goto e
al:
	bv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aR = bv + V
	goto am
an:
	X = W
	Y = U
	goto ao
T:
	q = 0
	goto e
V:
	by = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aU = by + ac
	goto W
X:
	ad = x
	ae = ab
	goto Y
ah:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(aW+af<<1))))
	aX = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if aX <= ah {
		goto ap
	}
	aY = ah
aq:
	aZ = aY | 1610612736
	goto ai
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	aY = bA + (ah - aX)
	goto aq
Z:
	bI = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bI)
	goto m
aa:
	if k != -1 {
		n = k
		z = 8
		goto l
	}
	bL = Fn26892(m, y)
	a = m.M
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	n = bL
	z = bM
	goto l
h:
	bK = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(bK)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto m
ab:
	a0 = z&31 | n<<5
	goto ac
ad:
	bS = Fn26647(m, ai)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn24229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32) int32 {
	a := m.M
	var C, ce, b, cf, cg, ch, D, ci, cj, ck, cl, cm, aP, cn, aQ, c int32
	var co, aR, cp, cq, cr, i, O, cs, E, P, e, Q, o, ct, d, F int32
	var cu, aS, cv, cw, cx, cy, aT, aU, cz, R, S, cA, T, U, cB, p int32
	var aV, V, aW, cC, W, G, aX, aY, X, aZ, a0, a1, j, cD, a2, Y int32
	var cE, q, cF, Z, aa, a3, a4, ab, a5, ac, a6, a7, a8, a9, ba, r int32
	var bb, bc, ad, bd, ae, af, cG, H, cH, ag, ah, cI, s, be, ai, bf int32
	var cJ, aj, I, ak, bg, bh, bi, k, cK, bj, al, cL, t, cM, am, an int32
	var bk, bl, ao, bm, ap, bn, bo, bp, bq, br, u, bs, bt, cN, cO, cP int32
	var cQ, cR, cS, cT, J, bu, aq, ar, cU, K, cV, as, at, cW, v, bv int32
	var au, bw, cX, av, L, aw, bx, by, bz, l, cY, bA, ax, cZ, w, c0 int32
	var ay, az, bB, bC, aA, bD, aB, bE, bF, bG, bH, bI, x, bJ, bK, c1 int32
	var y, c2, aC, aD, c3, aE, c4, bL, z, bM, aF, bN, c5, aG, N, bO int32
	var bP, aH, bQ, bR, bS, n, c6, bT, aI, c7, A, c8, aJ, aK, bU, bV int32
	var aL, bW, aM, bX, bY, bZ, b0, b1, B, b2, aN, b3, f, g, h, b4 int32
	var b5, b6, b7, aO, c9, da, db, dc, b8 int32
	var dd, b9, ca, cb, de, cc, cd float64
	_, _, _, _ = cQ, cS, c9, db
	C = 0
	ce = m.G0
	b = ce - 208
	m.G0 = b
	cf = *(*int32)(unsafe.Add(a, uint32(l5)))
	if cf <= C {
		goto i
	}
	b8 = C
j:
	m.G0 = b + 208
	return b8
i:
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	D = ch + l1<<4
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	if ci&-2 == 12 {
		goto k
	}
	aP = l1
	cb = float64(0)
l:
	cn = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(cn)
	aQ = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 23927408
	c = b + 80
	co = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(co)
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if aR == 0 {
		goto m
	}
	cq = 168
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aR
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cq)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 5
n:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	i = l0 + 8
	O = b + 86
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = aP
	P = cs
	e = C
	Q = C
o:
	o = P + E<<4
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if ct == 6 {
		goto p
	}
	d = E + 1
	F = P + d<<4
	cu = *(*int32)(unsafe.Add(a, uint32(F)))
	if cu&-2 == 12 {
		goto q
	}
	aT = 1
	if Q != 0 {
		f = d
		g = e
		h = aT
		goto a
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if aU&1 != 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = base.I32_extend16_s(aU)
	if T&2 != 0 {
		goto s
	}
	U = cA
t:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if T < 0 {
		goto u
	}
	p = T >> 5
v:
	aV = 0
	if aV < p {
		goto w
	}
	V = aV
x:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if aW&1 != 0 {
		r = 255
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = base.I32_extend16_s(aW)
	if W < 0 {
		goto y
	}
	G = W >> 5
z:
	if R < G {
		goto A
	}
	aX = G
B:
	aY = 0
	if aY <= R {
		goto C
	}
	X = aY
D:
	aZ = G - X
	if S < aZ {
		goto E
	}
	a0 = aZ
F:
	a1 = 0
	if a1 <= S {
		goto G
	}
	j = a1
H:
	if U == 0 {
		goto I
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a2 = p & (p >> 31) << 1
	Y = U + a2
	if V < 0 {
		goto J
	}
	q = V
K:
	cF = base.B2i32(j < q)
	Z = base.B2i32(q < j) - cF
	if j < q {
		goto L
	}
	aa = q
M:
	if aa <= 0 {
		r = Z
		goto c
	}
	if W&2 != 0 {
		goto N
	}
	a3 = cD
O:
	a4 = X<<1 + a3
	if a4 == Y {
		r = Z
		goto c
	}
	ab = a4
	a5 = aa + 1
	ac = Y
P:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if a6 == a7 {
		goto Q
	}
	r = int32(uint32(a6-a7)>>15) | 1
c:
	bb = base.I32_extend8_s(r)
R:
	bc = bb
S:
	if bc == 0 {
		goto T
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+148)))
	if 31 < uint32(bt) {
		y = bt
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	m.T0[cO].(func(*base.Module, int32, int32, int32, float64, int32))(m, b+12, l2, l3, base.F64_sub(l4, cb), l5)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto b
	}
	cQ = Fn26655(m, b+144, b+12)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto b
	}
	cS = Fn26647(m, b+12)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(b)+148)))
	if e == 0 {
		y = J
		goto g
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bu&1 != 0 {
		goto U
	}
	aq = b + 144
	ar = 0
	cU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if J < ar {
		goto V
	}
	K = J >> 5
W:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = base.I32_extend16_s(bu)
	if as&2 != 0 {
		goto X
	}
	at = cV
Y:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if as < 0 {
		goto Z
	}
	v = as >> 5
aa:
	bv = 0
	if bv < v {
		goto ab
	}
	au = bv
ac:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+4)))
	if bw&1 != 0 {
		x = 255
		goto d
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	av = base.I32_extend16_s(bw)
	if av < 0 {
		goto ad
	}
	L = av >> 5
ae:
	if ar < L {
		goto af
	}
	aw = L
ag:
	bx = L - aw
	if K < bx {
		goto ah
	}
	by = bx
ai:
	bz = 0
	if bz <= K {
		goto aj
	}
	l = bz
ak:
	if at == 0 {
		goto al
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	bA = v & (v >> 31) << 1
	ax = at + bA
	if au < 0 {
		goto am
	}
	w = au
an:
	c0 = base.B2i32(l < w)
	ay = base.B2i32(w < l) - c0
	if l < w {
		goto ao
	}
	az = w
ap:
	if az <= 0 {
		x = ay
		goto d
	}
	if av&2 != 0 {
		goto aq
	}
	bB = cY
ar:
	bC = aw<<1 + bB
	if bC == ax {
		x = ay
		goto d
	}
	aA = bC
	bD = az + 1
	aB = ax
as:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if bE == bF {
		goto at
	}
	x = int32(uint32(bE-bF)>>15) | 1
d:
	bJ = base.I32_extend8_s(x)
au:
	bK = bJ
av:
	if bK == 0 {
		f = d
		g = e
		h = aT
		goto a
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+148)))
	y = c1
g:
	if y&1 != 0 {
		goto aw
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if y&2 != 0 {
		goto ax
	}
	aE = c3
ay:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bL = base.I32_extend16_s(y)
	if bL < 0 {
		goto az
	}
	z = bL >> 5
aA:
	bM = 0
	if bM < z {
		goto aB
	}
	aF = bM
aC:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if bN&1 != 0 {
		B = 255
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = base.I32_extend16_s(bN)
	if aG < 0 {
		goto aD
	}
	N = aG >> 5
aE:
	if aC < N {
		goto aF
	}
	bO = N
aG:
	bP = 0
	if bP <= aC {
		goto aH
	}
	aH = bP
aI:
	bQ = N - aH
	if aD < bQ {
		goto aJ
	}
	bR = bQ
aK:
	bS = 0
	if bS <= aD {
		goto aL
	}
	n = bS
aM:
	if aE == 0 {
		goto aN
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bT = z & (z >> 31) << 1
	aI = aE + bT
	if aF < 0 {
		goto aO
	}
	A = aF
aP:
	c8 = base.B2i32(n < A)
	aJ = base.B2i32(A < n) - c8
	if n < A {
		goto aQ
	}
	aK = A
aR:
	if aK <= 0 {
		B = aJ
		goto e
	}
	if aG&2 != 0 {
		goto aS
	}
	bU = c6
aT:
	bV = aH<<1 + bU
	if bV == aI {
		B = aJ
		goto e
	}
	aL = bV
	bW = aK + 1
	aM = aI
aU:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if bX == bY {
		goto aV
	}
	B = int32(uint32(bX-bY)>>15) | 1
e:
	b2 = base.I32_extend8_s(B)
aW:
	aN = b2
aX:
	if aN != 0 {
		goto aY
	}
	b3 = d
aZ:
	f = d
	g = b3
	h = base.B2i32(aN == 0)
a:
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+f<<4)+12))
	if f < b5 {
		goto a0
	}
	b6 = f
a1:
	b7 = b6 + 1
	if b7 < cg {
		E = b7
		P = b4
		e = g
		Q = h
		goto o
	}
	aO = g
h:
	c9 = Fn26647(m, c)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto b
	}
	db = Fn26647(m, b+144)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto b
	}
	b8 = aO
	goto j
k:
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	switch cj - 12 {
	case 0:
		goto a2
	case 1:
		goto a3
	default:
		b9 = float64(-1.23456789e+08)
	}
a4:
	ca = b9
a5:
	aP = l1 + 1
	cb = ca
	goto l
a3:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cm = int32(*(*int16)(unsafe.Add(a, uint32(D)+10)))
	dd = *(*float64)(unsafe.Add(a, uint32(cl+cm<<3)))
	b9 = dd
	goto a4
a2:
	ck = int32(*(*int16)(unsafe.Add(a, uint32(D)+10)))
	ca = base.F64_convert_i32_s(ck)
	goto a5
m:
	cp = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cp)
	goto n
p:
	aO = e
	goto h
q:
	aS = E + 2
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	switch cv - 12 {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
		cc = float64(-1.23456789e+08)
	}
a8:
	cd = cc
a9:
	if base.F64_ne(cd, l4) != 0 {
		f = aS
		g = e
		h = Q
		goto a
	}
	aO = aS
	goto h
a7:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cy = int32(*(*int16)(unsafe.Add(a, uint32(F)+10)))
	de = *(*float64)(unsafe.Add(a, uint32(cx+cy<<3)))
	cc = de
	goto a8
a6:
	cw = int32(*(*int16)(unsafe.Add(a, uint32(F)+10)))
	cd = base.F64_convert_i32_s(cw)
	goto a9
r:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	bc = (cz ^ -1) & 1
	goto S
s:
	U = O
	goto t
u:
	p = cB
	goto v
w:
	V = p
	goto x
y:
	G = cC
	goto z
A:
	aX = R
	goto B
C:
	X = aX
	goto D
E:
	a0 = S
	goto F
G:
	j = a0
	goto H
I:
	bb = base.I32_extend8_s(base.B2i32(j != 0))
	goto R
J:
	cE = Fn26892(m, Y+a2)
	a = m.M
	q = cE
	goto K
L:
	aa = j
	goto M
N:
	a3 = l0 + 14
	goto O
Q:
	a8 = 2
	a9 = 1
	ba = a5 - a9
	if a9 < ba {
		ab = ab + a8
		a5 = ba
		ac = ac + a8
		goto P
	}
	r = Z
	goto c
T:
	if e != 0 {
		f = d
		g = e
		h = 0
		goto a
	}
	ad = int32(*(*int16)(unsafe.Add(a, uint32(b)+148)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if bd&1 != 0 {
		goto ba
	}
	ae = b + 144
	af = 0
	cG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ad < af {
		goto bb
	}
	H = ad >> 5
bc:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = base.I32_extend16_s(bd)
	if ag&2 != 0 {
		goto bd
	}
	ah = cH
be:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag < 0 {
		goto bf
	}
	s = ag >> 5
bg:
	be = 0
	if be < s {
		goto bh
	}
	ai = be
bi:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(ae)+4)))
	if bf&1 != 0 {
		u = 255
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	aj = base.I32_extend16_s(bf)
	if aj < 0 {
		goto bj
	}
	I = aj >> 5
bk:
	if af < I {
		goto bl
	}
	ak = I
bm:
	bg = I - ak
	if H < bg {
		goto bn
	}
	bh = bg
bo:
	bi = 0
	if bi <= H {
		goto bp
	}
	k = bi
bq:
	if ah == 0 {
		goto br
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	bj = s & (s >> 31) << 1
	al = ah + bj
	if ai < 0 {
		goto bs
	}
	t = ai
bt:
	cM = base.B2i32(k < t)
	am = base.B2i32(t < k) - cM
	if k < t {
		goto bu
	}
	an = t
bv:
	if an <= 0 {
		u = am
		goto f
	}
	if aj&2 != 0 {
		goto bw
	}
	bk = cK
bx:
	bl = ak<<1 + bk
	if bl == al {
		u = am
		goto f
	}
	ao = bl
	bm = an + 1
	ap = al
by:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if bn == bo {
		goto bz
	}
	u = int32(uint32(bn-bo)>>15) | 1
f:
	bs = base.I32_extend8_s(u)
bA:
	f = d
	g = d
	h = base.B2i32(bs == 0)
	goto a
ba:
	f = d
	g = d
	h = base.B2i32((ad^-1)&1 == 0)
	goto a
bb:
	H = cG
	goto bc
bd:
	ah = O
	goto be
bf:
	s = cI
	goto bg
bh:
	ai = s
	goto bi
bj:
	I = cJ
	goto bk
bl:
	ak = af
	goto bm
bn:
	bh = H
	goto bo
bp:
	k = bh
	goto bq
br:
	bs = base.I32_extend8_s(base.B2i32(k != 0))
	goto bA
bs:
	cL = Fn26892(m, al+bj)
	a = m.M
	t = cL
	goto bt
bu:
	an = k
	goto bv
bw:
	bk = b + 150
	goto bx
bz:
	bp = 2
	bq = 1
	br = bm - bq
	if bq < br {
		ao = ao + bp
		bm = br
		ap = ap + bp
		goto by
	}
	u = am
	goto f
b:
	return 0
U:
	bK = (J ^ -1) & 1
	goto av
V:
	K = cU
	goto W
X:
	at = O
	goto Y
Z:
	v = cW
	goto aa
ab:
	au = v
	goto ac
ad:
	L = cX
	goto ae
af:
	aw = ar
	goto ag
ah:
	by = K
	goto ai
aj:
	l = by
	goto ak
al:
	bJ = base.I32_extend8_s(base.B2i32(l != 0))
	goto au
am:
	cZ = Fn26892(m, ax+bA)
	a = m.M
	w = cZ
	goto an
ao:
	az = l
	goto ap
aq:
	bB = b + 150
	goto ar
at:
	bG = 2
	bH = 1
	bI = bD - bH
	if bH < bI {
		aA = aA + bG
		bD = bI
		aB = aB + bG
		goto as
	}
	x = ay
	goto d
aw:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	aN = (c2 ^ -1) & 1
	goto aX
ax:
	aE = b + 150
	goto ay
az:
	z = c4
	goto aA
aB:
	aF = z
	goto aC
aD:
	N = c5
	goto aE
aF:
	bO = aC
	goto aG
aH:
	aH = bO
	goto aI
aJ:
	bR = aD
	goto aK
aL:
	n = bR
	goto aM
aN:
	b2 = base.I32_extend8_s(base.B2i32(n != 0))
	goto aW
aO:
	c7 = Fn26892(m, aI+bT)
	a = m.M
	A = c7
	goto aP
aQ:
	aK = n
	goto aR
aS:
	bU = l0 + 14
	goto aT
aV:
	bZ = 2
	b0 = 1
	b1 = bW - b0
	if b0 < b1 {
		aL = aL + bZ
		bW = b1
		aM = aM + bZ
		goto aU
	}
	B = aJ
	goto e
aY:
	b3 = e
	goto aZ
a0:
	b6 = b5
	goto a1
}
func Fn24630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, S, b, T, U, l, c, V, e, p, n, W, u, X, d, v int32
	var Y, Z, w, aa, x, y, ab, ac, z, ad, A, ae, B, C, af, ag int32
	var ah, D, q, E, o, g, F, r, G, H, I, J, K, L, N, O int32
	var s, P, ai, aj, ak, al, am, an, ao, Q, ap, R, h, i, aq, ar int32
	var as, at, au, av, aw, ax, ay, t, az, aA, aB, aC, aD, aE, aF, f int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var j, aU int64
	_, _, _, _, _, _, _ = V, am, as, au, ax, aC, aP
	k = 0
	S = m.G0
	b = S - 416
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if l1 != T {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if U == 0 {
		goto e
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = l
	c = b + 40
	*(*int32)(unsafe.Add(a, uint32(c))) = 23895680
	V = Fn23205(m, b+44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = l
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b + 192
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23911364
	e = b + 328
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(p)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = j
	*(*uint16)(unsafe.Add(a, uint32(e)+56)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(e))) = 23908372
	n = b + 392
	W = 17
	*(*uint8)(unsafe.Add(a, uint32(n)+10)) = uint8(W)
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 9355702
	Fn23546(m, e, base.I64_extend_i32_s(l3))
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = b + 32
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	v = b + 412
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if Y <= 0 {
		goto g
	}
d:
	w = b + 412
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if aa <= 0 {
		goto h
	}
i:
	A = b + 412
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if ae <= 0 {
		goto j
	}
k:
	aU = *(*int64)(unsafe.Add(a, uint32(d)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aU
	q = b + 20
	E = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	o = b + 12
	g = b + 412
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if D < F {
		h = F
		i = k
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if r == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if H != 0 {
		goto m
	}
n:
	J = 27
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	h = J
	i = k
b:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q))) = 23911332
	Fn24606(m, b+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+412))
	if 0 < ar {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307336
	as = Fn23394(m, b+20, b+4, b+412)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
p:
	au = Fn23758(m, b+20)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn24606(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn23760(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	m.G0 = b + 416
	return
e:
	if l1 == 0 {
		goto c
	}
	t = Fn12103(m, l1, 23915624, 23933360, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if t != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 23895588
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	f = m.T0[aF].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	m.T0[aI].(func(*base.Module, int32, int32))(m, f, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+108))
	m.T0[aL].(func(*base.Module, int32, int32))(m, f, l5)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, l3, l2, b+40)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.T0[aS].(func(*base.Module, int32))(m, f)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		goto c
	}
a:
	return
g:
	if c == 0 {
		goto r
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b+328)+16)))
	if Z&1 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	goto d
h:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x == 0 {
		goto t
	}
	y = x + 288
	ab = *(*int32)(unsafe.Add(a, uint32(y)+36))
	if l4 < ab {
		goto u
	}
v:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ac + 288
	ad = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if ad < l4 {
		goto w
	}
f:
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(w))) = 27
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = l4
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = l4
	goto f
j:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B == 0 {
		goto x
	}
	C = B + 288
	af = *(*int32)(unsafe.Add(a, uint32(C)+36))
	if l5 < af {
		goto y
	}
z:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn23538(m, ag+288, l5)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
A:
	goto k
x:
	*(*int32)(unsafe.Add(a, uint32(A))) = 27
	goto A
y:
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = l5
	goto z
l:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	h = G
	i = k
	goto b
B:
	K = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if K != 0 {
		goto C
	}
	L = 3
D:
	if K != 2 {
		goto E
	}
	N = 0
F:
	O = *(*int32)(unsafe.Add(a, uint32(H+N<<2)+4))
	s = r + 4
	P = 0
	ai = Fn23631(m, I, r+288, s, P, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, O, s, P, ai, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn23218(m, s, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < Q {
		h = Q
		i = k
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	h = R
	i = ap
	goto b
m:
	I = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if I != 0 {
		goto B
	}
	goto n
C:
	L = 2
	goto D
E:
	N = L
	goto F
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 23895588
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967295
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+44))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, l3, l2, b+40)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, aP, b, aQ, aR, c, h, aS, U, aT, V, i, W, X, B, j int32
	var C, o, Y, D, Z, aa, p, q, ab, ac, aU, aV, k, aW, ad, ae int32
	var E, af, ag, F, ah, ai, G, aj, g, l, r, ak, al, am, H, an int32
	var ao, I, s, ap, J, t, u, K, aq, ar, as, at, aX, L, au, aY int32
	var v, aZ, av, a0, aw, a1, a2, a3, a4, a5, a6, a7, ax, a8, a9, ba int32
	var bb, bc, d, bd, w, be, ay, az, aA, aB, N, bf, aC, O, aD, P int32
	var x, bg, Q, y, bh, aE, bi, bj, aF, aG, R, bk, bl, aH, aI, S int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, aJ, bz, bA int32
	var bB, bC, aK, aL, T, aM, bD, bE, bF, bG, bH, bI, z, e, aN, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, aO, bU, bV, bW, bX, A int32
	var bY, f int32
	var bZ, b0, b1 int64
	_, _, _, _, _, _ = a6, bn, bp, bE, bG, bO
	n = 0
	aP = m.G0
	b = aP - 112
	m.G0 = b
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < aQ {
		f = n
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	c = l0 + 80
	h = Fn26786(m, aR, c, 0, l1)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	if U == 2 {
		goto p
	}
	if 0 < U {
		A = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = h
	ax = 0
	if l1 == ax {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a8 <= 0 {
		goto r
	}
s:
	d = 0
d:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bd {
		f = n
		goto b
	}
	w = l0 + 8
	be = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	switch be {
	case 0:
		O = 9355702
		goto g
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 112
	return f
a:
	return 0
f:
	if h == 0 {
		f = A
		goto b
	}
	Fn26767(m, h)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	f = A
	goto b
v:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bU + 1
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bW = Fn24937(m, l0+8, bV, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	A = bW
	goto f
p:
	aT = Fn27955(m, c)
	a = m.M
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l1))) = -127
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if i&V != 0 {
		goto h
	}
	if aT < 7 {
		goto h
	}
	W = 8742749
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X == 0 {
		goto w
	}
	B = l0 + 81
	j = W
	C = 5
	o = X
x:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if o != Y {
		p = j
		q = o
		goto i
	}
	if Y == 0 {
		p = j
		q = o
		goto i
	}
	if C == 0 {
		p = j
		q = o
		goto i
	}
	D = 1
	Z = j + D
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aa != 0 {
		B = B + D
		j = Z
		C = C - D
		o = aa
		goto x
	}
	p = Z
	q = 0
i:
	ab = p
	ac = q
y:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac-aU != 0 {
		goto h
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+86)) = uint8(aV)
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = i | 1
l:
	L = b - -64
	au = 8661969
	*(*int32)(unsafe.Add(a, uint32(L))) = au
	aY = Fn27955(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aY
	v = b + 28
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	if c == 0 {
		goto z
	}
	aZ = Fn27955(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aZ
A:
	b0 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	av = l0 + 44
	Fn25548(m, av, b+16, b+8, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23941404
	a1 = Fn25528(m, b+76, av)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn22808(m, a3, b - -64, l0, b+28, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23941404
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a6 = Fn25523(m, a1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	A = a5
	goto f
h:
	if i&2 == 0 {
		goto B
	}
	if i&4 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = i | 4
	bZ = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(c))) = bZ
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(aX)
	goto l
w:
	ab = W
	ac = 0
	goto y
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = i | 2
	k = l0 + 96
	if (k^c)&3 != 0 {
		goto C
	}
	if k&3 == 0 {
		g = k
		l = c
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ad)
	if ad == 0 {
		goto c
	}
	ae = l0 + 81
	E = l0 + 97
	if E&3 == 0 {
		goto D
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(af)
	if af == 0 {
		goto c
	}
	ag = l0 + 82
	F = l0 + 98
	if F&3 == 0 {
		goto E
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ah)
	if ah == 0 {
		goto c
	}
	ai = l0 + 83
	G = l0 + 99
	if G&3 == 0 {
		goto F
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aj)
	if aj == 0 {
		goto c
	}
	g = l0 + 100
	l = l0 + 84
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = -2139062144
	if (16843008-r|r)&ak != ak {
		J = g
		t = r
		u = l
		goto m
	}
	al = g
	am = r
	H = l
G:
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	an = 4
	ao = H + an
	I = al + an
	s = *(*int32)(unsafe.Add(a, uint32(I)))
	ap = -2139062144
	if (16843008-s|s)&ap == ap {
		al = I
		am = s
		H = ao
		goto G
	}
	J = I
	t = s
	u = ao
m:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(t)
	if t&255 == 0 {
		goto c
	}
	K = J + 1
	aq = u
H:
	ar = 1
	as = aq + ar
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(at)
	if at != 0 {
		K = K + ar
		aq = as
		goto H
	}
c:
	goto l
C:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	J = k
	t = aW
	u = c
	goto m
D:
	g = E
	l = ae
	goto e
E:
	g = F
	l = ag
	goto e
F:
	g = G
	l = ai
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	goto A
q:
	d = 0
	goto d
r:
	if h == 0 {
		goto I
	}
	switch ax {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto s
I:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	d = 0
	goto d
K:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	d = bc
	goto d
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	d = ba
	goto d
n:
	P = 0
	x = Fn25527(m, b - -64, d, P, P, P)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Q = 0
	y = Fn25527(m, b+28, aD, Q, Q, Q)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aE = 9355702
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	switch bi {
	case 0:
		R = aE
		goto j
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = O
	goto n
t:
	O = l0 + 27
	goto g
u:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+28))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if az != 0 {
		O = az
		goto g
	}
	aA = 9355702
	aB = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if aB != 0 {
		goto O
	}
	N = aA
P:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bf == 64 {
		goto Q
	}
	aC = N
R:
	aD = aC
	goto n
O:
	N = aB
	goto P
Q:
	aC = aA
	goto R
S:
	bn = Fn25523(m, y)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = Fn25523(m, x)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn27948(m, c, l0+96)
	a = m.M
	if br != 0 {
		goto T
	}
U:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bu != 0 {
		goto V
	}
W:
	bw = Fn27948(m, c, 8877907)
	a = m.M
	if bw != 0 {
		goto o
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if bx != 0 {
		goto X
	}
Y:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	if by <= 0 {
		goto Z
	}
	aK = 0
aa:
	f = aK
	goto b
k:
	bm = Fn27948(m, R, S)
	a = m.M
	goto S
ab:
	S = x + 19
	goto k
j:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	switch bk {
	case 0:
		S = aE
		goto k
	case 1:
		goto ab
	case 2:
		goto ac
	default:
		goto N
	}
L:
	R = y + 19
	goto j
M:
	bj = *(*int32)(unsafe.Add(a, uint32(y)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if aF != 0 {
		goto ad
	}
	aG = 9355702
ae:
	R = aG
	goto j
ad:
	aG = aF
	goto ae
ac:
	bl = *(*int32)(unsafe.Add(a, uint32(x)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if aH != 0 {
		goto af
	}
	aI = 9355702
ag:
	S = aI
	goto k
af:
	aI = aH
	goto ag
T:
	Fn24936(m, w, 8661969, c, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bt {
		f = n
		goto b
	}
	goto U
o:
	aL = l0 + 44
	T = 0
	aM = Fn25527(m, b - -64, d, T, T, T)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn25531(m, aL, aM)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = Fn25523(m, aM)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if base.B2i32(bm == 0) == 0 {
		goto ah
	}
	bS = Fn24934(m, l0, l1)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	f = bS
	goto b
V:
	bv = Fn27948(m, d, 8454269)
	a = m.M
	if bv != 0 {
		goto o
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = -127
	goto Y
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bz + 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bB = Fn24937(m, l0+8, bA, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aK = bB
	goto aa
ah:
	Fn24936(m, aL, 8661969, c, l1)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	z = m.G0
	e = z + -64
	m.G0 = e
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 23941404
	bJ = Fn25528(m, z+-36, l0+44)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn22808(m, bL, z+-48, l0, z+-52, l1)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 23941404
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bO = Fn25523(m, bJ)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.G0 = e - -64
	bQ = Fn24937(m, w, bN, l1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	f = bQ
	goto b
}
func Fn25105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aK, b, Q, aL, aM, aN, r, R, aO, aP, aQ, S, aR, aS, T, aT int32
	var aU, s, aV, U, aW, V, W, aX, aY, aZ, a0, a1, a2, a3, a4, X int32
	var d, Y, a5, a6, Z, a7, a8, f, a9, aa, t, ab, ba, u, g, v int32
	var ac, h, bb, ad, ae, af, ag, bc, w, x, bd, y, ah, be, bf, bg int32
	var bh, bi, ai, bj, bk, i, bl, aj, z, ak, bm, A, j, B, al, k int32
	var bn, am, an, ao, ap, bo, C, D, c, bp, E, bq, l, aq, ar, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, e, bA, as, F, bB, at, n, bC int32
	var au, G, bD, av, o, H, aw, bE, I, ax, ay, az, J, aA, p, bF int32
	var aB, aC, q, aD, bG, K, bH, bI, bJ, bK, bL, bM, bN, L, N, bO int32
	var aE, bP, bQ, bR, bS, aF, bT, aG, aH, bU, bV, bW, O, P, bX, aI int32
	var bY, bZ, b0, b1, b2, b3, aJ, b4 int32
	_, _, _, _, _, _, _, _, _, _, _, _ = a0, a2, bf, bs, bu, bw, bJ, bL, bR, bU, b0, b2
	aK = m.G0
	b = aK - 224
	m.G0 = b
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if Q&1 != 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = base.I32_extend16_s(Q)
	if r < 0 {
		goto m
	}
	R = r >> 5
n:
	if R == 0 {
		goto c
	}
	aO = r & 30
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(aO)
c:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if aP <= 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aQ == 0 {
		goto d
	}
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+164)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 24307284
	aR = Fn26628(m, l1, 23943388, 0, S)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	s = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, T+4, b+160, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	U = 0
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	V = int32(*(*int16)(unsafe.Add(a, uint32(s)+4)))
	if V < U {
		goto o
	}
	W = V >> 5
p:
	aX = Fn26686(m, aR, s, U, W)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(aZ)
	a0 = Fn26628(m, aX, b+96, 0, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23943388
	a2 = Fn26647(m, b+160)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 0 < a4 {
		goto q
	}
r:
	m.G0 = b + 224
	return l1
l:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aL&1 != 0 {
		goto s
	}
t:
	goto c
s:
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(aM)
	goto t
m:
	R = aN
	goto n
a:
	return 0
o:
	W = aW
	goto p
q:
	X = l1 + 6
	d = 0
	Y = 0
u:
	a5 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+164)) = uint16(a5)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 24307284
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Z = *(*int32)(unsafe.Add(a, uint32(a6+d)))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+52))
	f = m.T0[a8].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aa = 0
	t = 5
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if ab&1 != 0 {
		goto v
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = base.I32_extend16_s(ab)
	if u < 0 {
		goto w
	}
	g = u >> 5
x:
	if aa < g {
		goto y
	}
	v = g
z:
	ac = g - v
	if t < ac {
		goto A
	}
	h = ac
B:
	bb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = 23943290
	if t != h {
		goto C
	}
	ae = 1
	if h == 0 {
		w = ae
		goto e
	}
	if u&2 != 0 {
		goto D
	}
	af = bb
E:
	ag = v<<1 + af
	if ag == ad {
		w = ae
		goto e
	}
	bc = Fn26903(m, ag, ad, h)
	a = m.M
	w = base.B2i32(bc == 0)
e:
	x = w
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23943290
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	y = *(*int32)(unsafe.Add(a, uint32(bd+d)))
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	if x != 0 {
		goto F
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	e = m.T0[bz].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	as = 59
	F = 0
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if at < F {
		goto G
	}
	n = at >> 5
H:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if au&2 != 0 {
		goto I
	}
	G = bC
J:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = base.I32_extend16_s(au)
	if av < 0 {
		goto K
	}
	o = av >> 5
L:
	if F < o {
		goto M
	}
	H = o
N:
	aw = 0
	bE = m.G0
	I = bE - 16
	m.G0 = I
	*(*uint16)(unsafe.Add(a, uint32(I)+14)) = uint16(as)
	ax = o - H
	if n < ax {
		goto O
	}
	ay = ax
P:
	az = 0
	if az <= n {
		goto Q
	}
	J = az
R:
	if J <= 0 {
		q = aw
		goto g
	}
	aA = J << 1
	p = G + H<<1
S:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if as == bF {
		goto T
	}
	aB = 2
	aC = aA - aB
	if aC != 0 {
		aA = aC
		p = p + aB
		goto S
	}
	q = aw
g:
	m.G0 = I + 16
	if q != 0 {
		goto U
	}
	aD = -1
V:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	K = *(*int32)(unsafe.Add(a, uint32(bG+d)))
	if 0 <= aD {
		goto W
	}
	bL = Fn25311(m, K, b+160, l2)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
b:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if L < 0 {
		goto X
	}
	N = L >> 5
Y:
	if N == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if L&2 != 0 {
		goto Z
	}
	aE = bO
aa:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1+aE-2))))
	if bP == 10 {
		goto h
	}
	bQ = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(bQ)
	bR = Fn26628(m, l1, b+96, 0, 1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
h:
	aF = 0
	bT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(b)+164)))
	if aG < aF {
		goto ab
	}
	aH = aG >> 5
ac:
	bU = Fn26686(m, l1, b+160, aF, aH)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if O < 0 {
		goto ad
	}
	P = O >> 5
ae:
	if P == 0 {
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if O&2 != 0 {
		goto af
	}
	aI = bX
ag:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(P<<1+aI-2))))
	if bY == 59 {
		goto i
	}
	bZ = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(bZ)
	b0 = Fn26628(m, l1, b+96, 0, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
i:
	b2 = Fn26647(m, b+160)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aJ = Y + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aJ < b4 {
		d = d + 4
		Y = aJ
		goto u
	}
	goto r
v:
	x = 0
	goto f
w:
	g = ba
	goto x
y:
	v = aa
	goto z
A:
	h = t
	goto B
C:
	x = 0
	goto f
D:
	af = f + 6
	goto E
F:
	be = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	bf = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, y, b+160, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bh < 2 {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ai = *(*int32)(unsafe.Add(a, uint32(bi+d-4)))
	bj = *(*int32)(unsafe.Add(a, uint32(ai)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+52))
	i = m.T0[bk].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	aj = 0
	z = 5
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if ak&1 != 0 {
		goto ah
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	A = base.I32_extend16_s(ak)
	if A < 0 {
		goto ai
	}
	j = A >> 5
aj:
	if aj < j {
		goto ak
	}
	B = j
al:
	al = j - B
	if z < al {
		goto am
	}
	k = al
an:
	bn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	am = 23943290
	if z != k {
		goto ao
	}
	an = 1
	if k == 0 {
		C = an
		goto j
	}
	if A&2 != 0 {
		goto ap
	}
	ao = bn
aq:
	ap = B<<1 + ao
	if ap == am {
		C = an
		goto j
	}
	bo = Fn26903(m, ap, am, k)
	a = m.M
	C = base.B2i32(bo == 0)
j:
	D = C
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23943290
	if D == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23943394
	c = b + 32
	bp = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	E = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if E == 0 {
		goto ar
	}
	l = Fn26892(m, E)
	a = m.M
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if l <= 1023 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	ar = aq | -32
at:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
au:
	Fn26627(m, b+96, c, b+160)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn26655(m, b+160, b+96)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn26647(m, b+96)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn26647(m, c)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	goto b
ah:
	D = 0
	goto k
ai:
	j = bm
	goto aj
ak:
	B = aj
	goto al
am:
	k = z
	goto an
ao:
	D = 0
	goto k
ap:
	ao = i + 6
	goto aq
ar:
	bq = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bq)
	goto au
as:
	ar = aq&31 | l<<5
	goto at
G:
	n = bB
	goto H
I:
	G = e + 6
	goto J
K:
	o = bD
	goto L
M:
	H = F
	goto N
O:
	ay = n
	goto P
Q:
	J = ay
	goto R
T:
	q = p
	goto g
U:
	aD = (q - G) >> 1
	goto V
W:
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+56))
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, K, b+160, l2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
X:
	N = bN
	goto Y
Z:
	aE = X
	goto aa
ab:
	aH = bT
	goto ac
ad:
	P = bW
	goto ae
af:
	aI = X
	goto ag
}
func Fn25820(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, ai, j, d, t, b, aj, ak, k, l, u, al, H, v, am int32
	var I, an, J, K, w, L, N, x, y, O, z, ao, n, ap, o, P int32
	var aq, ar, as, Q, c, at, au, p, q, A, av, R, B, aw, S, ax int32
	var T, U, C, V, W, D, E, X, Y, F, ay, Z, aa, f, az, ab int32
	var ac, ad, aA, G, aB, aC, ae, r, aD, af, ag, e, s, g, ah int32
	h = l0 + 536
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(h+i<<1))))
	j = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(j+i<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(t)+244))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aj <= d {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d < ak {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l < 0 {
		goto e
	}
	if k <= l {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = *(*int32)(unsafe.Add(a, uint32(u+l<<2)))
	if d != al {
		goto k
	}
	v = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	if uint32(k) <= uint32(v) {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(u+v<<2)))
	y = am
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = (i + 1) & 127
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z != ao {
		e = z
		s = O
		g = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (i + 7) & 127
	e = z
	s = O
	g = y
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(h+e<<(uint(ah)%32)))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(j+e<<2))) = g
	return ah
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(t)+232)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	n = Fn25804(m, t)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	if n == -1 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(o)+236))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+256))
	if aq != 0 {
		goto n
	}
	Z = o
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = (aa + 1) & 127
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == az {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*uint16)(unsafe.Add(a, uint32(h+f<<1))) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(j+f<<2))) = n
	ab = 6
	ac = Z
r:
	ad = Fn25804(m, ac)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if ad == -1 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(G)+256))
	if aB != 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)+236))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = (ae + 1) & 127
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == aD {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(h+r<<(uint(af)%32)))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(j+r<<2))) = ad
	ag = ab - af
	if ag != 0 {
		ab = ag
		ac = G
		goto r
	}
g:
	return 1
h:
	w = J
	L = K
u:
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if d < N {
		y = N
		goto l
	}
	x = L + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	if x != k {
		w = w + 4
		L = x
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	if k <= I {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = an
	K = 0
	goto h
k:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	J = u
	K = H
	goto h
c:
	return 0
m:
	return 0
n:
	ar = *(*int32)(unsafe.Add(a, uint32(o)+244))
	Fn25814(m, ar, d, n, ai, P)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(Q)+244))
	at = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if at <= d {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if d < au {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q < 0 {
		goto i
	}
	if p <= q {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	av = *(*int32)(unsafe.Add(a, uint32(A+q<<2)))
	if d != av {
		goto v
	}
	B = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = B
	if uint32(p) <= uint32(B) {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A+B<<2)))
	E = aw
w:
	X = *(*int32)(unsafe.Add(a, uint32(c)+40))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = (Y + 1) & 127
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if F != ay {
		e = F
		s = X
		g = E
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (Y + 7) & 127
	e = F
	s = X
	g = E
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -1
	Z = Q
	goto o
j:
	C = T
	V = U
x:
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if d < W {
		E = W
		goto w
	}
	D = V + 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	if D != p {
		C = C + 4
		V = D
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	if p <= S {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	T = ax
	U = 0
	goto j
v:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	T = A
	U = R
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (aa + 7) & 127
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (ae + 7) & 127
	goto t
}
func Fn26248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, aa, ab, n, c, ac, C, h, D, E, F, b, x, o, f, i int32
	var d, ad, G, H, ae, I, e, p, t, u, af, g, ag, J, ah, y int32
	var q, K, L, N, O, ai, aj, z, P, Q, ak, R, S, A, T, r int32
	var v, U, V, al, s, W, X, am, B, Y, Z, j, k, l int32
	_ = af
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ab = m.G0
	n = ab - 16
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(D) < uint32(h) {
		goto i
	}
	E = 0
j:
	if E != 0 {
		goto k
	}
	F = 0
l:
	b = D
	x = F
	o = C
	f = aa
d:
	if x == 0 {
		goto m
	}
	if uint32(w) <= uint32(f) {
		goto e
	}
	if o&1024 != 0 {
		goto f
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if I&64512 != 56320 {
		goto f
	}
	e = o<<10 + I - 56613888
	p = f + 2
g:
	t = 3
	u = h - b
	af = base.B2i32(t < u)
	if t < u {
		goto n
	}
	g = n + 12
o:
	if 65535 < e {
		goto p
	}
	y = 2
	q = n + 14
	K = int32(uint32(e)>>12) | -32
q:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(K)
	L = y + g
	N = 63
	O = 128
	ai = e&N | O
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ai)
	aj = int32(uint32(e)>>6)&N | O
	*(*uint8)(unsafe.Add(a, uint32(L-1))) = uint8(aj)
	if b != g {
		goto r
	}
	j = b + y + 1
	k = e
	l = p
a:
	b = j
	x = 0
	o = k
	f = l
	goto d
i:
	E = C
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	F = 1
	goto l
p:
	if t < u {
		goto s
	}
	J = n + 12
t:
	ah = int32(uint32(e)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(ah)
	y = t
	q = n + 15
	K = int32(uint32(e)>>18) | -16
	goto q
b:
	if uint32(w) <= uint32(f) {
		goto c
	}
	if uint32(b) < uint32(h) {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ag {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	goto e
m:
	if uint32(w) <= uint32(f) {
		goto b
	}
	if uint32(h) <= uint32(b) {
		goto b
	}
	i = f + 2
	d = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(d) <= 127 {
		goto u
	}
	if uint32(d) <= 2047 {
		goto v
	}
	if ac == 24292556 {
		e = d
		p = i
		goto g
	}
	if d&63488 != 55296 {
		e = d
		p = i
		goto g
	}
	x = 1
	o = d
	f = i
	goto d
u:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	j = b + 1
	k = d
	l = i
	goto a
v:
	ad = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ad)
	G = d&63 | -128
	H = b + 1
	if !(uint32(H) < uint32(h)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(G)
		ae = 1
		*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(ae)
		*(*int32)(unsafe.Add(a, uint32(l1))) = 15
		j = H
		k = d
		l = i
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(G)
	j = b + 2
	k = d
	l = i
	goto a
n:
	g = b
	goto o
s:
	J = b
	goto t
h:
	j = Z
	k = e
	l = p
	goto a
w:
	r = A
	v = T
x:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if uint32(r) < uint32(h) {
		goto y
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(c)+63)))
	al = V + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(V+z))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	s = r
z:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	if uint32(h) <= uint32(s) {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(W)
	B = s + 1
B:
	Y = v + 2
	if uint32(Y) <= uint32(q) {
		r = B
		v = Y
		goto x
	}
	Z = B
	goto h
r:
	if uint32(q) < uint32(g) {
		j = b
		k = e
		l = p
		goto a
	}
	z = c + 76
	if (g+q)&1 != 0 {
		goto C
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(h) <= uint32(b) {
		goto D
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
	R = b + 1
E:
	if 3 < u {
		goto F
	}
	S = n + 12
G:
	A = R
	T = S + 1
H:
	if g != q {
		goto w
	}
	Z = A
	goto h
C:
	A = b
	T = g
	goto H
D:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(c)+63)))
	ak = Q + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(Q+z))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	R = b
	goto E
F:
	S = b
	goto G
y:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(U)
	s = r + 1
	goto z
A:
	X = int32(*(*int8)(unsafe.Add(a, uint32(c)+63)))
	am = X + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(X+z))) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	B = s
	goto B
}
func Fn26280(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, P, C, Q, R, h, S, j, T, u, D, b, g, U, V, W int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, v, w, E, aj int32
	var F, x, ak, c, d, al, am, an, G, ao, ap, aq, k, i, l, n int32
	var o, p, y, z, ar, H, I, as, at, au, q, r, av, aw, ax, ay int32
	var az, s, J, A, aA, K, L, aB, aC, aD, aE, aF, aG, N, aH, e int32
	var f, aI, aJ, O, aK, aL, B int32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = P - C
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = (R - h) >> 1
	if Q < S {
		goto d
	}
	j = S
e:
	if j < 8 {
		goto f
	}
	T = int32(uint32(j) >> 3)
	u = T
	D = 0
	b = C
g:
	g = D + h
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(U)
	V = 2
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+V))) = uint16(W)
	X = 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+V))))
	*(*uint16)(unsafe.Add(a, uint32(g+X))) = uint16(Y)
	Z = 6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+Z))) = uint16(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+X))))
	*(*uint16)(unsafe.Add(a, uint32(g+8))) = uint16(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b+Z))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(ae)
	if base.I32_extend8_s(ae|(ad|(ac|(ab|(aa|(Y|(U|W))))))) < 0 {
		ai = u
		v = g
		w = b
		goto h
	}
	af = D + 16
	ag = b + 8
	ah = 1
	if ah < u {
		u = u - ah
		D = af
		b = ag
		goto g
	}
	ai = 0
	v = af + h
	w = ag
h:
	E = T - ai
	aj = E << 3
	F = j - aj
	x = 0
	if t == x {
		goto i
	}
	ak = h + aj<<1
	if E <= 0 {
		k = x
		i = t
		l = v
		n = w
		o = ak
		p = F
		goto a
	}
	c = x
	d = t
	al = E + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d+28))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(d+24))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c + 5
	am = 4
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c + am
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c + 3
	an = 8
	*(*int32)(unsafe.Add(a, uint32(d+an))) = c + 2
	G = 1
	*(*int32)(unsafe.Add(a, uint32(d+am))) = c + G
	ao = c + an
	ap = d + 32
	aq = al - G
	if uint32(G) < uint32(aq) {
		c = ao
		d = ap
		al = aq
		goto j
	}
	k = ao
	i = ap
	l = v
	n = w
	o = ak
	p = F
a:
	if 0 < p {
		goto k
	}
	q = l
	r = n
l:
	if uint32(P) <= uint32(r) {
		s = q
		J = r
		goto c
	}
	if uint32(q) < uint32(R) {
		s = q
		J = r
		goto c
	}
	ax = 15
	ay = q
	az = r
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	s = ay
	J = az
c:
	if i == 0 {
		goto n
	}
	if s == o {
		B = i
		goto b
	}
	A = (s - o) >> 1
	aA = A & 7
	if aA == 0 {
		goto o
	}
	K = k
	L = i
	aB = aA
p:
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	aC = L + 4
	aD = 1
	aE = K + aD
	aF = aB - aD
	if aF != 0 {
		K = aE
		L = aC
		aB = aF
		goto p
	}
	aG = aE
	N = aC
	aH = A & -8
q:
	if uint32(A) < 8 {
		B = N
		goto b
	}
	e = aG
	f = N
	aI = aH
r:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f+28))) = e + 7
	*(*int32)(unsafe.Add(a, uint32(f+24))) = e + 6
	*(*int32)(unsafe.Add(a, uint32(f+20))) = e + 5
	aJ = 4
	*(*int32)(unsafe.Add(a, uint32(f+16))) = e + aJ
	*(*int32)(unsafe.Add(a, uint32(f+12))) = e + 3
	O = 8
	*(*int32)(unsafe.Add(a, uint32(f+O))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(f+aJ))) = e + 1
	aK = f + 32
	aL = aI - O
	if aL != 0 {
		e = e + O
		f = aK
		aI = aL
		goto r
	}
	B = aK
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	return
d:
	j = Q
	goto e
f:
	k = 0
	i = t
	l = h
	n = C
	o = h
	p = j
	goto a
i:
	k = x
	i = 0
	l = v
	n = w
	o = h
	p = F
	goto a
s:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(av)+36)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(av)+37)) = uint8(H)
	ax = 12
	ay = y
	az = z + aw
	goto m
k:
	y = l
	z = n
	ar = p + 1
t:
	H = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if H < 0 {
		goto s
	}
	I = 1
	as = z + I
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(H)
	at = y + 2
	au = ar - I
	if I < au {
		y = at
		z = as
		ar = au
		goto t
	}
	q = at
	r = as
	goto l
n:
	B = 0
	goto b
o:
	aG = k
	N = i
	aH = A
	goto q
}
func Fn26423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, aj, g, ak, al, am, b, d, h, L, c, l, o, p, an, y int32
	var N, O, n, q, P, z, Q, e, R, S, T, i, A, r, U, s int32
	var V, t, W, X, ao, Y, u, ap, Z, aa, f, aq, v, B, ab, w int32
	var ar, ac, ad, ae, C, D, E, af, as, ag, F, G, H, j, I, at int32
	var k, J, au, av, aw, ax, ay, ah, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, ai, x int32
	_ = aq
	K = 0
	aj = m.G0
	g = aj - 1008
	m.G0 = g
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K < ak {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = al
	d = K
	h = am
i:
	if h == 0 {
		H = b
		j = d
		goto f
	}
	L = 0
	c = L
	l = L - b
	o = b
j:
	p = c + b
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if an == 32 {
		goto k
	}
	O = 5
	if d == 25 {
		x = O
		goto b
	}
	n = h - c
	q = Fn27941(m, p, 61, n)
	a = m.M
	P = Fn27941(m, p, 59, n)
	a = m.M
	if q == 0 {
		goto c
	}
	z = q - b
	if z+1 == c {
		goto c
	}
	Q = P - b - c
	if P != 0 {
		goto l
	}
	e = -1
m:
	R = c ^ -1
	if uint32(e) <= uint32(R+z) {
		goto c
	}
	S = z - c
	if 24 < uint32(S) {
		x = O
		goto b
	}
	T = 0
	i = g + d*40
	A = o
	r = T
	U = l + q
n:
	s = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if s != 32 {
		goto o
	}
	t = r
p:
	W = 1
	X = U - W
	if X != 0 {
		A = A + W
		r = t
		U = X
		goto n
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(t+i))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	Y = S + 1
	if uint32(n) <= uint32(Y) {
		f = Y
		goto g
	}
	u = q + 1
q:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(u+(b+(T-b))))))
	if ap == 32 {
		goto r
	}
	f = u + l
g:
	if h-f == c {
		goto c
	}
	if f == e {
		x = 3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = f + b + c
	aq = base.B2i32(e == -1)
	if e == -1 {
		goto s
	}
	v = Q
t:
	B = v - f
	if v == f {
		C = B
		goto h
	}
	ab = 0 - f
	w = v
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(w+o-1))))
	if ar == 32 {
		goto v
	}
	ad = w + ab
	if ad != 0 {
		goto w
	}
	ae = B
x:
	C = ae
h:
	if e == -1 {
		goto y
	}
	D = R + (h - e)
z:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = C
	if 0 < d {
		goto A
	}
B:
	F = d + 1
C:
	if e == -1 {
		goto D
	}
	G = b + e + c + 1
E:
	if D != 0 {
		b = G
		d = F
		h = D
		goto i
	}
	H = G
	j = F
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	I = 0
	Fn25994(m, g, j, 40, 18033, I, I, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if j <= 0 {
		goto d
	}
	k = g
	J = I
F:
	au = *(*int32)(unsafe.Add(a, uint32(k+28)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	m.T0[aw].(func(*base.Module, int32, int32, int32))(m, l1, k, au)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if l2 != 0 {
		goto G
	}
	m.T0[ah].(func(*base.Module, int32, int32, int32))(m, l1, 24297985, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
e:
	ai = J + 1
	if j != ai {
		k = k + 40
		J = ai
		goto F
	}
d:
	m.G0 = g + 1008
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto d
c:
	x = 3
	goto b
k:
	y = 1
	N = c + y
	if h != N {
		c = N
		l = l - y
		o = o + y
		goto j
	}
	H = b
	j = d
	goto f
l:
	e = Q
	goto m
o:
	if uint32((s-65)&255) < 26 {
		goto H
	}
	V = s
I:
	*(*uint8)(unsafe.Add(a, uint32(r+i))) = uint8(V)
	t = r + 1
	goto p
H:
	V = s | 32
	goto I
r:
	Z = u + 1
	aa = l + Z
	if uint32(aa) < uint32(n) {
		u = Z
		goto q
	}
	f = aa
	goto g
s:
	v = n
	goto t
v:
	ac = w - 1
	if ab+ac != 0 {
		w = ac
		goto u
	}
	C = B
	goto h
w:
	ae = ad
	goto x
y:
	D = 0
	goto z
A:
	E = g
	af = d
J:
	as = Fn27948(m, E, i)
	a = m.M
	if as == 0 {
		F = d
		goto C
	}
	ag = af - 1
	if ag != 0 {
		E = E + 40
		af = ag
		goto J
	}
	goto B
D:
	G = 0
	goto E
a:
	return
G:
	m.T0[ah].(func(*base.Module, int32, int32, int32))(m, l1, 9155399, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k+32)))
	aB = *(*int32)(unsafe.Add(a, uint32(k+36)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	m.T0[aD].(func(*base.Module, int32, int32, int32))(m, l1, aA, aB)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if j-1 <= J {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	m.T0[aG].(func(*base.Module, int32, int32, int32))(m, l1, 9156674, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn26578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, am, b, an, ao, ap, k, o, aq, ar, I, as, at, J, au, av int32
	var g, e, h, K, s, L, t, N, u, p, v, w, O, P, aw, x int32
	var y, ax, Q, l, R, ay, S, az, aA, aB, aC, z, q, aD, T, aE int32
	var aF, aG, aH, A, B, U, aI, V, W, r, aJ, X, aK, aL, aM, aN int32
	var Y, C, Z, aO, n, aP, aQ, aR, aa, D, aS, aT, aU, c, aV, ab int32
	var ac, i, aW, E, F, aX, G, ad, d, ae, af, ag, f, H, aY, ah int32
	var ai, aZ, aj, ak, a0, a1, a2, al, a3, a4, a5, a6, a7 int32
	_, _, _, _, _, _, _ = ao, au, aA, aF, aL, aQ, a1
	j = 0
	am = m.G0
	b = am - 16
	m.G0 = b
	an = 91
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(an)
	ao = Fn26628(m, l1, b+14, j, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = k & -2
	if k < 4 {
		g = j
		e = o
		goto c
	}
	if k != o {
		g = j
		e = o
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 0 {
		g = j
		e = o
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if I == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if as == 0 {
		goto e
	}
	g = j
	e = k
c:
	if g < e {
		goto h
	}
i:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Z == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aO <= 0 {
		goto f
	}
	n = 0
j:
	aP = 123
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aP)
	aQ = Fn26628(m, l1, b+14, 0, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = 0
	if n < D {
		c = D
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aS <= n {
		c = D
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+n<<2)))
	c = aU
g:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if ab < 0 {
		goto k
	}
	ac = ab >> 5
l:
	if 0 < ac {
		goto m
	}
n:
	a0 = 125
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(a0)
	a1 = Fn26628(m, l1, b+14, 0, 1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	al = n + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if al < a4 {
		n = al
		goto j
	}
f:
	a5 = 93
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(a5)
	a6 = Fn26628(m, l1, b+14, 0, 1)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		m.G0 = b + 16
		return a6
	}
a:
	return 0
e:
	at = 94
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(at)
	J = 1
	au = Fn26628(m, l1, b+14, 0, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = J
	e = k - 1
	goto c
h:
	h = g
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = h << 2
	L = K + s
	t = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if uint32(t-55297) <= 1023 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn26576(m, l1, q, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	T = t - 1
	if T != q {
		goto q
	}
r:
	C = h + 2
s:
	if C < e {
		h = C
		goto o
	}
	goto i
d:
	if h < w {
		goto t
	}
u:
	C = A
	goto s
v:
	A = w
	goto d
p:
	N = s + 8
	u = N + K
	p = h
	v = N
w:
	w = p + 2
	if e <= w {
		goto v
	}
	O = 8
	P = p + 2
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if aw < 56320 {
		u = u + O
		p = P
		v = v + O
		goto w
	}
	x = v
	y = P
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = ax + x
	l = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 57343 < l {
		A = y
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	Fn26576(m, l1, l, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	S = R - 1
	if S != l {
		goto y
	}
z:
	z = y + 2
	if z < e {
		x = x + 8
		y = z
		goto x
	}
	A = z
	goto d
y:
	if base.B2i32(l == R-2)&base.B2i32(l != 56319) == 0 {
		goto A
	}
B:
	Fn26576(m, l1, S, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto z
A:
	az = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(az)
	aA = Fn26628(m, l1, b+14, 0, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto B
q:
	if base.B2i32(q == t-2)&base.B2i32(q != 56319) == 0 {
		goto C
	}
D:
	Fn26576(m, l1, T, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto r
C:
	aE = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aE)
	aF = Fn26628(m, l1, b+14, 0, 1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto D
t:
	B = s
	U = h - 2
E:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = aI + B
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn26576(m, l1, r, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	X = W - 1
	if X != r {
		goto F
	}
G:
	Y = U + 2
	if Y < p {
		B = B + 8
		U = Y
		goto E
	}
	goto u
F:
	if base.B2i32(r == W-2)&base.B2i32(r != 56319) == 0 {
		goto H
	}
I:
	Fn26576(m, l1, X, l2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto G
H:
	aK = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(aK)
	aL = Fn26628(m, l1, b+14, 0, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto I
k:
	ac = aV
	goto l
m:
	i = 0
J:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if E < 0 {
		goto K
	}
	F = E >> 5
L:
	if uint32(F) <= uint32(i) {
		f = 65535
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if E&2 != 0 {
		goto M
	}
	G = aX
N:
	ad = G + i<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if d&63488 != 55296 {
		f = d
		goto b
	}
	if d&1024 == 0 {
		goto O
	}
	if i <= 0 {
		f = d
		goto b
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(ad-2))))
	if ag&64512 != 55296 {
		f = d
		goto b
	}
	f = d + ag<<10 - 56613888
b:
	H = f
P:
	Fn26576(m, l1, H, l2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if uint32(H) < 65536 {
		goto Q
	}
	ah = 2
R:
	ai = ah + i
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if aj < 0 {
		goto S
	}
	ak = aj >> 5
T:
	if ai < ak {
		i = ai
		goto J
	}
	goto n
K:
	F = aW
	goto L
M:
	G = c + 6
	goto N
O:
	ae = i + 1
	if ae == F {
		f = d
		goto b
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(G+ae<<1))))
	if af&64512 != 56320 {
		f = d
		goto b
	}
	H = d<<10 + af - 56613888
	goto P
Q:
	ah = 1
	goto R
S:
	ak = aZ
	goto T
}
func Fn26811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ao, b, ap, aq, ar, as, d, I, at, J, e, K, s, au, av, k int32
	var aw, L, t, ax, ay, f, l, N, u, O, az, P, aA, aB, Q, R int32
	var S, aC, aD, aE, aF, aG, aH, v, aI, g, aJ, aK, aL, aM, aN, aO int32
	var aP, T, aQ, aR, aS, aT, w, n, x, aU, aV, aW, aX, aY, U, V int32
	var aZ, a0, a1, W, a2, X, Y, a3, a4, o, Z, aa, a5, ab, a6, a7 int32
	var ac, a8, a9, y, ba, z, bb, A, bc, p, B, bd, be, bf, bg, bh int32
	var bi, ad, bj, bk, ae, af, ag, bl, bm, bn, C, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, ah, bC, bD, bE, bF, bG, bH int32
	var h, c, D, bI, ai, i, aj, E, bJ, bK, q, bL, F, bM, bN, j int32
	var r, ak, G, al, bO, am, bP, bQ, an, H int32
	_, _ = aX, bg
	ao = m.G0
	b = ao - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l1
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+44))
	m.T0[aq].(func(*base.Module, int32, int32, int32))(m, b+276, l2, l4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < as {
		goto b
	}
	d = b + 276
	I = 0
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if at <= I {
		R = I
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = 0
	t = *(*int32)(unsafe.Add(a, uint32(aw+L)))
	if L <= t {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = k
	l = ay + t&2147483647
d:
	*(*int32)(unsafe.Add(a, uint32(b+300))) = l
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N != 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+0)))
	Q = aB
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = Q
	R = 1
g:
	if R == 0 {
		goto b
	}
	S = 0
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 3 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+300))
	bD = *(*int32)(unsafe.Add(a, uint32(ah)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	m.T0[bE].(func(*base.Module, int32, int32, int32, int32, int32))(m, ah, bC, l2, l3, l4)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
n:
	bH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < bH {
		goto b
	}
	h = b + 276
	c = S + 1
	D = 0
	if c < D {
		H = D
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bI <= c {
		H = D
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if ai != 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(bL+c<<2)))
	if 0 <= F {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	j = q
	r = bN + F&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+300))) = r
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ak != 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+c<<2)))
	an = bQ
r:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = an
	H = 1
f:
	if H != 0 {
		S = c
		goto l
	}
b:
	m.G0 = b + 304
	return
a:
	return
h:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(J+0))))
	if !(s < K) {
		av = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = e
		l = av + s - K
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = e
	l = au + s
	goto d
i:
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = k
	l = ax + t
	goto d
j:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(N+0))))
	O = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if O <= u {
		goto s
	}
	P = u
t:
	Q = P | 1610612736
	goto k
s:
	az = *(*int32)(unsafe.Add(a, uint32(f)+28))
	P = az + (u - O)
	goto t
c:
	Fn26767(m, b+164)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto n
m:
	base.MemoryFill(m, b+164, int32(0), int32(112))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	v = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	g = Fn26810(m, aG, aH, v, -1, aI, v, v, b+164, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aK {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 24325672
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN + 20
	aO = *(*int32)(unsafe.Add(a, uint32(b+144)+12))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aO)>>28))+uint32(_consts[81]))))
	if aP != 2 {
		goto u
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 97
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(w)
	n = b + 80
	x = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	if x == w {
		goto v
	}
	aU = Fn27955(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aU
w:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aX = Fn25397(m, b+88, aV, aW, l4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(b)+300))
	aZ = *(*int32)(unsafe.Add(a, uint32(U)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	m.T0[a0].(func(*base.Module, int32, int32, int32, int32, int32))(m, U, V, b+144, l3, l4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if a2 != 0 {
		goto x
	}
y:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if bs == 0 {
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn25407(m, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto c
u:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+300))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	m.T0[aS].(func(*base.Module, int32, int32, int32, int32, int32))(m, T, aQ, b+144, l3, l4)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if bv != 0 {
		goto A
	}
B:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if by != 0 {
		goto C
	}
D:
	Fn26767(m, b+164)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto b
x:
	X = W + 8
E:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 33
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(Y)
	Fn25395(m, b+24, b+88, l4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4
	o = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = 20
	aa = o + Z
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	ab = Fn26843(m, aa, a5, b+Z, b+16)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if ab != -1 {
		goto F
	}
	C = o
G:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if bo != 0 {
		goto H
	}
I:
	br = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if br != 0 {
		X = C + 8
		goto E
	}
	goto y
F:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	a7 = *(*int32)(unsafe.Add(a, uint32(b+144)+12))
	ac = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(a7)>>28))+uint32(_consts[81]))))
	if ac == 3 {
		goto J
	}
	ae = o
	af = ac
K:
	if af != 2 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(ag)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	m.T0[bm].(func(*base.Module, int32, int32, int32, int32, int32))(m, ag, V, b+144, l3, l4)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	C = ae
	goto G
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	y = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b)+152))
	z = Fn26810(m, a8, a9, y, -1, ba, y, y, b+164, l4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(A)
	p = b + 8
	B = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	if B == A {
		goto L
	}
	bd = Fn27955(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bd
M:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bg = Fn25397(m, b+88, be, bf, l4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bi
	ad = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ad + 20
	bj = *(*int32)(unsafe.Add(a, uint32(b+144)+12))
	bk = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bj)>>28))+uint32(_consts[81]))))
	ae = ad
	af = bk
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	goto M
H:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25407(m, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto I
A:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25407(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto B
C:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn25407(m, bz)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto D
o:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(ai+c<<1))))
	if !(E < aj) {
		bK = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		r = bK + E - aj
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	r = bJ + E
	goto e
p:
	bM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j = q
	r = bM + F
	goto e
q:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(ak+c<<1))))
	al = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if al <= G {
		goto N
	}
	am = G
O:
	an = am | 1610612736
	goto r
N:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+28))
	am = bO + (G - al)
	goto O
}
func Fn27136(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, O, c, g, s, t, u, n, P, v, w, Q, b, R, f, S int32
	var T, U, x, k, e, V, W, X, l, j, o, y, z, A, Y, B int32
	var C, D, E, F, p, G, H, I, J, Z, K, q, d, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, L, an, N, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var h int32
	var i int64
	r = 0
	O = m.G0
	c = O - 128
	m.G0 = c
	if l0 == r {
		h = -1
		goto d
	}
	g = l0 + 724
	if g != 0 {
		goto h
	}
e:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = w
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if Q != 0 {
		h = w
		goto d
	}
	b = Fn27977(m, 52)
	a = m.M
	if b == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	f = Fn27097(m, l0, 9257098)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if T == 2 {
		goto j
	}
	Fn27978(m, b)
	a = m.M
	Fn27076(m, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn27161(m, l0, 8996517, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	h = -1
d:
	m.G0 = c + 128
	return h
h:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 24330144 {
		goto k
	}
	u = 256
	n = Fn27977(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if n == 0 {
		goto l
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(P)
	v = u
m:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	goto e
k:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(t)
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(g))) = 24330144
	v = 0
	goto m
i:
	Fn27161(m, l0, 8397341, 0)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		h = -1
		goto d
	}
a:
	return 0
c:
	Fn27978(m, b)
	a = m.M
	h = -1
	goto d
j:
	if f == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	x = U
o:
	if 0 < x {
		goto p
	}
q:
	Fn27076(m, f)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap == 0 {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ar == 0 {
		goto s
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if at == 0 {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if av == 0 {
		goto u
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ax == 0 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if az == 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aB == 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aD == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = b
	h = 0
	goto d
n:
	x = 0
	goto o
p:
	k = r
z:
	e = Fn27121(m, f, k, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn27121(m, f, k, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = W
f:
	j = l + 1
	o = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	y = o & 255
	if y == 32 {
		l = j
		goto f
	}
	if 4294967290 < uint32(o-14) {
		l = j
		goto f
	}
	z = 1
	switch y - 43 {
	case 0:
		A = z
		goto g
	default:
	case 2:
		goto A
	}
	B = j - 1
	C = o
	D = z
B:
	E = 0
	F = C - 48
	if uint32(F) <= 9 {
		goto C
	}
	q = E
D:
	if D != 0 {
		goto E
	}
	d = q
F:
	aa = Fn27948(m, e, 8684745)
	a = m.M
	if aa == 0 {
		goto G
	}
	ab = Fn27948(m, e, 8797826)
	a = m.M
	if ab == 0 {
		goto H
	}
	ac = Fn27948(m, e, 8495590)
	a = m.M
	if ac == 0 {
		goto I
	}
	ad = Fn27948(m, e, 8791517)
	a = m.M
	if ad == 0 {
		goto J
	}
	ae = Fn27948(m, e, 8721203)
	a = m.M
	if ae == 0 {
		goto K
	}
	af = Fn27948(m, e, 8722223)
	a = m.M
	if af == 0 {
		goto L
	}
	ag = Fn27948(m, e, 9180664)
	a = m.M
	if ag == 0 {
		goto M
	}
	ah = Fn27948(m, e, 8710669)
	a = m.M
	if ah == 0 {
		goto N
	}
	ai = Fn27948(m, e, 9180654)
	a = m.M
	if ai == 0 {
		goto O
	}
	aj = Fn27948(m, e, 8793167)
	a = m.M
	if aj == 0 {
		goto P
	}
	ak = Fn27948(m, e, 9180690)
	a = m.M
	if ak == 0 {
		goto Q
	}
	al = Fn27948(m, e, 8947582)
	a = m.M
	if al == 0 {
		goto R
	}
	am = Fn27948(m, e, 8786923)
	a = m.M
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
b:
	L = k + 1
	if f == 0 {
		goto S
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	N = an
T:
	if L < N {
		k = L
		goto z
	}
	goto q
g:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = j
	C = Y
	D = A
	goto B
A:
	A = 0
	goto g
C:
	p = B + 1
	G = F
	H = E
U:
	I = 10
	J = H*I - G
	Z = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	K = Z - 48
	if uint32(K) < uint32(I) {
		p = p + 1
		G = K
		H = J
		goto U
	}
	q = J
	goto D
E:
	d = 0 - q
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	goto b
S:
	N = 0
	goto T
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8684745
	Fn27161(m, l0, 8565907, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8797826
	Fn27161(m, l0, 8565907, c+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8495590
	Fn27161(m, l0, 8565907, c+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8721203
	Fn27161(m, l0, 8565907, c+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8722223
	Fn27161(m, l0, 8565907, c - -64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8710669
	Fn27161(m, l0, 8565907, c+80)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8947582
	Fn27161(m, l0, 8565907, c+96)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8786923
	Fn27161(m, l0, 8565907, c+112)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn27426(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, mK, b, p, Z, r, aa, s, ab, t, ac, u, ad, v, ae, w int32
	var af, x, ag, y, ah, z, A, B, mL, mM, ai, C, mN, aj, D, ak int32
	var n, mO, al, am, mP, an, ao, mQ, ap, aq, mR, ar, as, mS, at, au int32
	var mT, av, aw, mU, ax, ay, mV, az, aA, mW, aB, c, aC, mX, aD, aE int32
	var aF, mY, aG, mZ, aH, aI, aJ, m0, aK, m1, aL, aM, aN, m2, aO, m3 int32
	var aP, aQ, aR, m4, aS, m5, aT, aU, aV, m6, aW, m7, aX, aY, aZ, m8 int32
	var a0, m9, a1, a2, a3, na, a4, a5, a6, nb, a7, a8, a9, nc, ba, bb int32
	var bc, nd, bd, be, bf, ne, bg, bh, bi, nf, bj, bk, bl, ng, bm, bn int32
	var bo, nh, bp, bq, br, ni, bs, bt, bu, nj, bv, bw, nk, bx, by, bz int32
	var nl, bA, bB, bC, nm, bD, bE, bF, nn, bG, bH, bI, no, bJ, bK, bL int32
	var np, bM, bN, bO, nq, bP, bQ, bR, nr, bS, ns, bT, nt, bU, bV, nu int32
	var bW, bX, nv, bY, bZ, nw, b0, b1, nx, b2, b3, ny, b4, b5, nz, b6 int32
	var b7, nA, b8, b9, nB, ca, cb, d, cc, nC, cd, ce, nD, cf, cg, nE int32
	var ch, ci, nF, cj, ck, nG, cl, cm, nH, cn, co, nI, cp, cq, cr, nJ int32
	var cs, ct, nK, cu, cv, nL, cw, cx, nM, cy, cz, nN, cA, cB, nO, cC int32
	var cD, nP, cE, cF, nQ, cG, cH, nR, cI, cJ, nS, cK, cL, nT, cM, cN int32
	var nU, cO, cP, nV, cQ, cR, nW, cS, cT, nX, cU, cV, nY, cW, cX, nZ int32
	var cY, cZ, n0, c0, c1, n1, c2, c3, n2, c4, c5, n3, c6, c7, n4, c8 int32
	var c9, n5, da, db, n6, dc, n7, n8, dd, de, n9, df, dg, oa, dh, di int32
	var ob, dj, dk, oc, dl, dm, od, dn, do, oe, dp, dq, of, dr, ds, og int32
	var dt, du, e, dv, oh, dw, dx, oi, dy, dz, oj, dA, dB, ok, dC, dD int32
	var ol, dE, dF, om, dG, dH, on, dI, dJ, dK, oo, dL, dM, op, dN, dO int32
	var oq, dP, dQ, or, dR, dS, os, dT, dU, ot, dV, dW, ou, dX, dY, ov int32
	var dZ, d0, ow, d1, d2, ox, d3, d4, oy, d5, d6, oz, d7, d8, oA, d9 int32
	var ea, oB, eb, ec, oC, ed, ee, oD, ef, eg, oE, eh, ei, oF, ej, ek int32
	var oG, el, em, oH, en, eo, oI, ep, eq, oJ, er, es, oK, et, eu, oL int32
	var ev, oM, ew, oN, ex, ey, oO, ez, eA, oP, eB, eC, oQ, eD, eE, oR int32
	var eF, eG, oS, eH, eI, oT, eJ, eK, oU, eL, eM, oV, eN, eO, f, eP int32
	var oW, eQ, eR, oX, eS, eT, oY, eU, eV, oZ, eW, eX, o0, eY, eZ, o1 int32
	var e0, e1, o2, e2, e3, e4, o3, e5, e6, o4, e7, e8, o5, e9, fa, o6 int32
	var fb, fc, o7, fd, fe, o8, ff, fg, o9, fh, fi, pa, fj, fk, pb, fl int32
	var fm, pc, fn, fo, pd, fp, fq, pe, fr, fs, pf, ft, fu, pg, fv, fw int32
	var ph, fx, fy, pi, fz, fA, pj, fB, fC, pk, fD, fE, pl, fF, fG, pm int32
	var fH, fI, pn, fJ, fK, po, fL, fM, pp, fN, fO, pq, fP, pr, ps, fQ int32
	var fR, pt, fS, fT, pu, fU, fV, pv, fW, fX, pw, fY, fZ, px, f0, f1 int32
	var py, f2, f3, pz, f4, f5, pA, f6, f7, g, f8, pB, f9, ga, pC, gb int32
	var gc, pD, gd, ge, pE, gf, gg, pF, gh, gi, pG, gj, gk, pH, gl, gm int32
	var gn, pI, gp, gq, pJ, gr, gs, pK, gt, gu, pL, gv, gw, pM, gx, gy int32
	var pN, gz, gA, pO, gB, gC, pP, gD, gE, pQ, gF, gG, pR, gH, gI, pS int32
	var gJ, gK, pT, gL, gM, pU, gN, gO, pV, gP, gQ, pW, gR, gS, pX, gT int32
	var gU, pY, gV, gW, pZ, gX, gY, p0, gZ, g0, p1, g1, g2, p2, g3, g4 int32
	var p3, g5, g6, p4, g7, g8, p5, g9, p6, p7, ha, hb, p8, hc, hd, p9 int32
	var he, hf, qa, hg, hh, qb, hi, hj, qc, hk, hl, qd, hm, hn, qe, ho int32
	var hp, qf, hq, hr, h, hs, qg, ht, hu, qh, hv, hw, qi, hx, hy, qj int32
	var hz, hA, qk, hB, hC, ql, hD, hE, qm, hF, hG, hH, qn, hI, hJ, qo int32
	var hK, hL, qp, hM, hN, qq, hO, hP, qr, hQ, hR, qs, hS, hT, qt, hU int32
	var hV, qu, hW, hX, qv, hY, hZ, qw, h0, h1, qx, h2, h3, qy, h4, h5 int32
	var qz, h6, h7, qA, h8, h9, qB, ia, ib, qC, ic, id, qD, ie, ig, qE int32
	var ih, ii, qF, ij, ik, qG, il, im, qH, in, io, qI, ip, iq, qJ, ir int32
	var is, qK, it, qL, qM, iu, iv, qN, iw, ix, qO, iy, iz, qP, iA, iB int32
	var qQ, iC, iD, qR, iE, iF, qS, iG, iH, qT, iI, iJ, qU, iK, iL, i int32
	var iM, qV, iN, iO, qW, iP, iQ, qX, iR, iS, qY, iT, iU, qZ, iV, iW int32
	var q0, iX, iY, q1, iZ, i0, i1, q2, i2, i3, q3, i4, i5, q4, i6, i7 int32
	var q5, i8, i9, q6, ja, jb, q7, jc, jd, q8, je, jf, q9, jg, jh, ra int32
	var ji, jj, rb, jk, jl, rc, jm, jn, rd, jo, jp, re, jq, jr, rf, js int32
	var jt, rg, ju, jv, rh, jw, jx, ri, jy, jz, rj, jA, jB, rk, jC, jD int32
	var rl, jE, jF, rm, jG, jH, rn, jI, jJ, ro, jK, jL, rp, jM, rq, jN int32
	var rr, jO, jP, rs, jQ, jR, rt, jS, jT, ru, jU, jV, rv, jW, jX, rw int32
	var jY, jZ, rx, j0, j1, ry, j2, j3, rz, j4, j5, j, j6, rA, j7, j8 int32
	var rB, j9, ka, rC, kb, kc, rD, kd, ke, rE, kf, kg, rF, kh, ki, rG int32
	var kj, kk, kl, rH, km, kn, rI, ko, kp, rJ, kq, kr, rK, ks, kt, rL int32
	var ku, kv, rM, kw, kx, rN, ky, kz, rO, kA, kB, rP, kC, kD, rQ, kE int32
	var kF, rR, kG, kH, rS, kI, kJ, rT, kK, kL, rU, kM, kN, rV, kO, kP int32
	var rW, kQ, kR, rX, kS, kT, rY, kU, kV, rZ, kW, kX, r0, kY, kZ, r1 int32
	var k0, k1, r2, k2, k3, r3, k4, k5, r4, k6, E, k7, F, k8, G, k9 int32
	var H, la, I, lb, J, lc, K, ld, L, le, N, lf, O, lg, P, r5 int32
	var lh, Q, r6, li, R, r7, lj, S, r8, lk, T, r9, ll, U, sa, lm int32
	var V, sb, ln, W, sc, lo, X, sd, l, lp, Y, se, lq, sf, lr, ls int32
	var lt, sg, lu, lv, lw, sh, lx, ly, lz, si, lA, lB, lC, sj, lD, lE int32
	var lF, sk, lG, lH, lI, sl, lJ, lK, lL, sm, lM, lN, lO, sn, lP, lQ int32
	var k, lR, so, lS, sp, lT, lU, lV, sq, lW, sr, lX, lY, lZ, ss, l3 int32
	var st, l4, l5, l6, su, l7, sv, l8, l9, ma, sw, mb, sx, mc, md, me int32
	var sy, mf, sz, mg, mh, mi, sA, mj, sB, mk, ml, mm, sC, mn, sD, mo int32
	var mp, mq, sE, mr, sF, ms, mt, mu, sG, mv, sH, mw, mx, my, sI, mz int32
	var sJ, mA, sK, mB, sL, mC, sM, mD, sN, mE, sO, mF, sP, mG, sQ, mH int32
	var sR, mI, sS int32
	var o, mJ, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5, s6 int64
	var s7 int64
	_ = mL
	q = 0
	mK = m.G0
	b = mK - 160
	m.G0 = b
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	Z = 4
	r = l0 + Z
	o = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = o
	aa = 12
	s = l0 + aa
	*(*int64)(unsafe.Add(a, uint32(s))) = o
	ab = 20
	t = l0 + ab
	*(*int64)(unsafe.Add(a, uint32(t))) = o
	ac = 28
	u = l0 + ac
	*(*int64)(unsafe.Add(a, uint32(u))) = o
	ad = 44
	v = l0 + ad
	*(*int64)(unsafe.Add(a, uint32(v))) = o
	ae = 36
	w = l0 + ae
	mJ = 4294967296
	*(*int64)(unsafe.Add(a, uint32(w))) = mJ
	af = 52
	x = l0 + af
	*(*int64)(unsafe.Add(a, uint32(x))) = o
	ag = 60
	y = l0 + ag
	*(*int64)(unsafe.Add(a, uint32(y))) = o
	ah = 68
	z = l0 + ah
	*(*int64)(unsafe.Add(a, uint32(z))) = o
	A = 76
	B = l0 + A
	*(*int64)(unsafe.Add(a, uint32(B))) = mJ
	mL = 25709076
	mM = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	ai = 84
	C = l0 + ai
	base.MemoryFill(m, C, q, A)
	mN = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	aj = 2
	D = 128
	ak = int32(uint32(mM)>>(uint(aj)%32)) ^ int32(uint32(l2&D)>>7)
	n = l2 - l2&(q-ak)<<(uint(p)%32)
	mO = *(*int32)(unsafe.Add(a, uint32(l1+Z)))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	am = 8
	mP = *(*int32)(unsafe.Add(a, uint32(l1+am)))
	an = l0 + am
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	mQ = *(*int32)(unsafe.Add(a, uint32(l1+aa)))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	aq = 16
	mR = *(*int32)(unsafe.Add(a, uint32(l1+aq)))
	ar = l0 + aq
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	mS = *(*int32)(unsafe.Add(a, uint32(l1+ab)))
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	au = 24
	mT = *(*int32)(unsafe.Add(a, uint32(l1+au)))
	av = l0 + au
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	mU = *(*int32)(unsafe.Add(a, uint32(l1+ac)))
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	ay = 32
	mV = *(*int32)(unsafe.Add(a, uint32(l1+ay)))
	az = l0 + ay
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	mW = *(*int32)(unsafe.Add(a, uint32(l1+ae)))
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	c = q - (int32(uint32(mN)>>(uint(aj)%32)) ^ int32(uint32((n^p)&255-p)>>31))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	mX = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c&(aC^mX) ^ aC
	*(*int32)(unsafe.Add(a, uint32(w))) = aB ^ (aB^mW)&c
	*(*int32)(unsafe.Add(a, uint32(az))) = aA ^ (aA^mV)&c
	*(*int32)(unsafe.Add(a, uint32(u))) = ax ^ (ax^mU)&c
	*(*int32)(unsafe.Add(a, uint32(av))) = aw ^ (aw^mT)&c
	*(*int32)(unsafe.Add(a, uint32(t))) = at ^ (at^mS)&c
	*(*int32)(unsafe.Add(a, uint32(ar))) = as ^ (as^mR)&c
	*(*int32)(unsafe.Add(a, uint32(s))) = ap ^ (ap^mQ)&c
	*(*int32)(unsafe.Add(a, uint32(an))) = ao ^ (ao^mP)&c
	*(*int32)(unsafe.Add(a, uint32(r))) = al ^ (al^mO)&c
	aD = 40
	aE = l0 + aD
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	mY = *(*int32)(unsafe.Add(a, uint32(l1+aD)))
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	mZ = *(*int32)(unsafe.Add(a, uint32(l1+ad)))
	aH = 48
	aI = l0 + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m0 = *(*int32)(unsafe.Add(a, uint32(l1+aH)))
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	m1 = *(*int32)(unsafe.Add(a, uint32(l1+af)))
	aL = 56
	aM = l0 + aL
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m2 = *(*int32)(unsafe.Add(a, uint32(l1+aL)))
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	m3 = *(*int32)(unsafe.Add(a, uint32(l1+ag)))
	aP = -64
	aQ = l0 - aP
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m4 = *(*int32)(unsafe.Add(a, uint32(l1-aP)))
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	m5 = *(*int32)(unsafe.Add(a, uint32(l1+ah)))
	aT = 72
	aU = l0 + aT
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m6 = *(*int32)(unsafe.Add(a, uint32(l1+aT)))
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	m7 = *(*int32)(unsafe.Add(a, uint32(l1+A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = (aW^m7)&c ^ aW
	*(*int32)(unsafe.Add(a, uint32(aU))) = aV ^ (aV^m6)&c
	*(*int32)(unsafe.Add(a, uint32(z))) = aS ^ (aS^m5)&c
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR ^ (aR^m4)&c
	*(*int32)(unsafe.Add(a, uint32(y))) = aO ^ (aO^m3)&c
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN ^ (aN^m2)&c
	*(*int32)(unsafe.Add(a, uint32(x))) = aK ^ (aK^m1)&c
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ ^ (aJ^m0)&c
	*(*int32)(unsafe.Add(a, uint32(v))) = aG ^ (aG^mZ)&c
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF ^ (aF^mY)&c
	aX = 80
	aY = l0 + aX
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m8 = *(*int32)(unsafe.Add(a, uint32(l1+aX)))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	m9 = *(*int32)(unsafe.Add(a, uint32(l1+ai)))
	a1 = 88
	a2 = l0 + a1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	na = *(*int32)(unsafe.Add(a, uint32(l1+a1)))
	a4 = 92
	a5 = l0 + a4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	nb = *(*int32)(unsafe.Add(a, uint32(l1+a4)))
	a7 = 96
	a8 = l0 + a7
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	nc = *(*int32)(unsafe.Add(a, uint32(l1+a7)))
	ba = 100
	bb = l0 + ba
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	nd = *(*int32)(unsafe.Add(a, uint32(l1+ba)))
	bd = 104
	be = l0 + bd
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ne = *(*int32)(unsafe.Add(a, uint32(l1+bd)))
	bg = 108
	bh = l0 + bg
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	nf = *(*int32)(unsafe.Add(a, uint32(l1+bg)))
	bj = 112
	bk = l0 + bj
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ng = *(*int32)(unsafe.Add(a, uint32(l1+bj)))
	bm = 116
	bn = l0 + bm
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	nh = *(*int32)(unsafe.Add(a, uint32(l1+bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = (bo^nh)&c ^ bo
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl ^ (bl^ng)&c
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi ^ (bi^nf)&c
	*(*int32)(unsafe.Add(a, uint32(be))) = bf ^ (bf^ne)&c
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc ^ (bc^nd)&c
	*(*int32)(unsafe.Add(a, uint32(a8))) = a9 ^ (a9^nc)&c
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6 ^ (a6^nb)&c
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3 ^ (a3^na)&c
	*(*int32)(unsafe.Add(a, uint32(C))) = a0 ^ (a0^m9)&c
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ ^ (aZ^m8)&c
	bp = 120
	bq = l0 + bp
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ni = *(*int32)(unsafe.Add(a, uint32(l1+bp)))
	bs = 124
	bt = l0 + bs
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	nj = *(*int32)(unsafe.Add(a, uint32(l1+bs)))
	bv = l0 + D
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	nk = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	bx = 132
	by = l0 + bx
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	nl = *(*int32)(unsafe.Add(a, uint32(l1+bx)))
	bA = 136
	bB = l0 + bA
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	nm = *(*int32)(unsafe.Add(a, uint32(l1+bA)))
	bD = 140
	bE = l0 + bD
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	nn = *(*int32)(unsafe.Add(a, uint32(l1+bD)))
	bG = 144
	bH = l0 + bG
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	no = *(*int32)(unsafe.Add(a, uint32(l1+bG)))
	bJ = 148
	bK = l0 + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	np = *(*int32)(unsafe.Add(a, uint32(l1+bJ)))
	bM = 152
	bN = l0 + bM
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	nq = *(*int32)(unsafe.Add(a, uint32(l1+bM)))
	bP = 156
	bQ = l0 + bP
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	nr = *(*int32)(unsafe.Add(a, uint32(l1+bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = (bR^nr)&c ^ bR
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO ^ (bO^nq)&c
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL ^ (bL^np)&c
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI ^ (bI^no)&c
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF ^ (bF^nn)&c
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC ^ (bC^nm)&c
	*(*int32)(unsafe.Add(a, uint32(by))) = bz ^ (bz^nl)&c
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw ^ (bw^nk)&c
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu ^ (bu^nj)&c
	*(*int32)(unsafe.Add(a, uint32(bq))) = br ^ (br^ni)&c
	bS = l1 + 160
	ns = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	bT = 2
	nt = *(*int32)(unsafe.Add(a, uint32(l1+164)))
	bU = l0 + 4
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	nu = *(*int32)(unsafe.Add(a, uint32(l1+168)))
	bW = l0 + 8
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	nv = *(*int32)(unsafe.Add(a, uint32(l1+172)))
	bY = l0 + 12
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	nw = *(*int32)(unsafe.Add(a, uint32(l1+176)))
	b0 = l0 + 16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	nx = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	b2 = l0 + 20
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ny = *(*int32)(unsafe.Add(a, uint32(l1+184)))
	b4 = l0 + 24
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	nz = *(*int32)(unsafe.Add(a, uint32(l1+188)))
	b6 = l0 + 28
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	nA = *(*int32)(unsafe.Add(a, uint32(l1+192)))
	b8 = l0 + 32
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	nB = *(*int32)(unsafe.Add(a, uint32(l1+196)))
	ca = l0 + 36
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	d = 0 - (int32(uint32(ns)>>(uint(bT)%32)) ^ int32(uint32((n^bT)&255-1)>>31))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	nC = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d&(cc^nC) ^ cc
	*(*int32)(unsafe.Add(a, uint32(ca))) = cb ^ (cb^nB)&d
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9 ^ (b9^nA)&d
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7 ^ (b7^nz)&d
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5 ^ (b5^ny)&d
	*(*int32)(unsafe.Add(a, uint32(b2))) = b3 ^ (b3^nx)&d
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1 ^ (b1^nw)&d
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ ^ (bZ^nv)&d
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX ^ (bX^nu)&d
	*(*int32)(unsafe.Add(a, uint32(bU))) = bV ^ (bV^nt)&d
	cd = l0 + 40
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	nD = *(*int32)(unsafe.Add(a, uint32(l1+200)))
	cf = l0 + 44
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	nE = *(*int32)(unsafe.Add(a, uint32(l1+204)))
	ch = l0 + 48
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	nF = *(*int32)(unsafe.Add(a, uint32(l1+208)))
	cj = l0 + 52
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	nG = *(*int32)(unsafe.Add(a, uint32(l1+212)))
	cl = l0 + 56
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	nH = *(*int32)(unsafe.Add(a, uint32(l1+216)))
	cn = l0 + 60
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	nI = *(*int32)(unsafe.Add(a, uint32(l1+220)))
	cp = -64
	cq = l0 - cp
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	nJ = *(*int32)(unsafe.Add(a, uint32(bS-cp)))
	cs = l0 + 68
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	nK = *(*int32)(unsafe.Add(a, uint32(l1+228)))
	cu = l0 + 72
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	nL = *(*int32)(unsafe.Add(a, uint32(l1+232)))
	cw = l0 + 76
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	nM = *(*int32)(unsafe.Add(a, uint32(l1+236)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = (cx^nM)&d ^ cx
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv ^ (cv^nL)&d
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct ^ (ct^nK)&d
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr ^ (cr^nJ)&d
	*(*int32)(unsafe.Add(a, uint32(cn))) = co ^ (co^nI)&d
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm ^ (cm^nH)&d
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck ^ (ck^nG)&d
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci ^ (ci^nF)&d
	*(*int32)(unsafe.Add(a, uint32(cf))) = cg ^ (cg^nE)&d
	*(*int32)(unsafe.Add(a, uint32(cd))) = ce ^ (ce^nD)&d
	cy = l0 + 80
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	nN = *(*int32)(unsafe.Add(a, uint32(l1+240)))
	cA = l0 + 84
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	nO = *(*int32)(unsafe.Add(a, uint32(l1+244)))
	cC = l0 + 88
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	nP = *(*int32)(unsafe.Add(a, uint32(l1+248)))
	cE = l0 + 92
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	nQ = *(*int32)(unsafe.Add(a, uint32(l1+252)))
	cG = l0 + 96
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	nR = *(*int32)(unsafe.Add(a, uint32(l1+256)))
	cI = l0 + 100
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	nS = *(*int32)(unsafe.Add(a, uint32(l1+260)))
	cK = l0 + 104
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	nT = *(*int32)(unsafe.Add(a, uint32(l1+264)))
	cM = l0 + 108
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	nU = *(*int32)(unsafe.Add(a, uint32(l1+268)))
	cO = l0 + 112
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	nV = *(*int32)(unsafe.Add(a, uint32(l1+272)))
	cQ = l0 + 116
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	nW = *(*int32)(unsafe.Add(a, uint32(l1+276)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = (cR^nW)&d ^ cR
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP ^ (cP^nV)&d
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN ^ (cN^nU)&d
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL ^ (cL^nT)&d
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ ^ (cJ^nS)&d
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH ^ (cH^nR)&d
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF ^ (cF^nQ)&d
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD ^ (cD^nP)&d
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB ^ (cB^nO)&d
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz ^ (cz^nN)&d
	cS = l0 + 120
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	nX = *(*int32)(unsafe.Add(a, uint32(l1+280)))
	cU = l0 + 124
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	nY = *(*int32)(unsafe.Add(a, uint32(l1+284)))
	cW = l0 + 128
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	nZ = *(*int32)(unsafe.Add(a, uint32(l1+288)))
	cY = l0 + 132
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	n0 = *(*int32)(unsafe.Add(a, uint32(l1+292)))
	c0 = l0 + 136
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	n1 = *(*int32)(unsafe.Add(a, uint32(l1+296)))
	c2 = l0 + 140
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	n2 = *(*int32)(unsafe.Add(a, uint32(l1+300)))
	c4 = l0 + 144
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	n3 = *(*int32)(unsafe.Add(a, uint32(l1+304)))
	c6 = l0 + 148
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	n4 = *(*int32)(unsafe.Add(a, uint32(l1+308)))
	c8 = l0 + 152
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	n5 = *(*int32)(unsafe.Add(a, uint32(l1+312)))
	da = l0 + 156
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	n6 = *(*int32)(unsafe.Add(a, uint32(l1+316)))
	*(*int32)(unsafe.Add(a, uint32(da))) = (db^n6)&d ^ db
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9 ^ (c9^n5)&d
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7 ^ (c7^n4)&d
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5 ^ (c5^n3)&d
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3 ^ (c3^n2)&d
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1 ^ (c1^n1)&d
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ ^ (cZ^n0)&d
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX ^ (cX^nZ)&d
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV ^ (cV^nY)&d
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT ^ (cT^nX)&d
	dc = l1 + 320
	n7 = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	n8 = *(*int32)(unsafe.Add(a, uint32(l1+324)))
	dd = l0 + 4
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	n9 = *(*int32)(unsafe.Add(a, uint32(l1+328)))
	df = l0 + 8
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	oa = *(*int32)(unsafe.Add(a, uint32(l1+332)))
	dh = l0 + 12
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	ob = *(*int32)(unsafe.Add(a, uint32(l1+336)))
	dj = l0 + 16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	oc = *(*int32)(unsafe.Add(a, uint32(l1+340)))
	dl = l0 + 20
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	od = *(*int32)(unsafe.Add(a, uint32(l1+344)))
	dn = l0 + 24
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	oe = *(*int32)(unsafe.Add(a, uint32(l1+348)))
	dp = l0 + 28
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	of = *(*int32)(unsafe.Add(a, uint32(l1+352)))
	dr = l0 + 32
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	og = *(*int32)(unsafe.Add(a, uint32(l1+356)))
	dt = l0 + 36
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	e = 0 - (int32(uint32(n7)>>2) ^ int32(uint32((n^3)&255-1)>>31))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	oh = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e&(dv^oh) ^ dv
	*(*int32)(unsafe.Add(a, uint32(dt))) = du ^ (du^og)&e
	*(*int32)(unsafe.Add(a, uint32(dr))) = ds ^ (ds^of)&e
	*(*int32)(unsafe.Add(a, uint32(dp))) = dq ^ (dq^oe)&e
	*(*int32)(unsafe.Add(a, uint32(dn))) = do ^ (do^od)&e
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm ^ (dm^oc)&e
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk ^ (dk^ob)&e
	*(*int32)(unsafe.Add(a, uint32(dh))) = di ^ (di^oa)&e
	*(*int32)(unsafe.Add(a, uint32(df))) = dg ^ (dg^n9)&e
	*(*int32)(unsafe.Add(a, uint32(dd))) = de ^ (de^n8)&e
	dw = l0 + 40
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	oi = *(*int32)(unsafe.Add(a, uint32(l1+360)))
	dy = l0 + 44
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	oj = *(*int32)(unsafe.Add(a, uint32(l1+364)))
	dA = l0 + 48
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	ok = *(*int32)(unsafe.Add(a, uint32(l1+368)))
	dC = l0 + 52
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	ol = *(*int32)(unsafe.Add(a, uint32(l1+372)))
	dE = l0 + 56
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	om = *(*int32)(unsafe.Add(a, uint32(l1+376)))
	dG = l0 + 60
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	on = *(*int32)(unsafe.Add(a, uint32(l1+380)))
	dI = -64
	dJ = l0 - dI
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	oo = *(*int32)(unsafe.Add(a, uint32(dc-dI)))
	dL = l0 + 68
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	op = *(*int32)(unsafe.Add(a, uint32(l1+388)))
	dN = l0 + 72
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	oq = *(*int32)(unsafe.Add(a, uint32(l1+392)))
	dP = l0 + 76
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	or = *(*int32)(unsafe.Add(a, uint32(l1+396)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = (dQ^or)&e ^ dQ
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO ^ (dO^oq)&e
	*(*int32)(unsafe.Add(a, uint32(dL))) = dM ^ (dM^op)&e
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK ^ (dK^oo)&e
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH ^ (dH^on)&e
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF ^ (dF^om)&e
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD ^ (dD^ol)&e
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB ^ (dB^ok)&e
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz ^ (dz^oj)&e
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx ^ (dx^oi)&e
	dR = l0 + 80
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	os = *(*int32)(unsafe.Add(a, uint32(l1+400)))
	dT = l0 + 84
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	ot = *(*int32)(unsafe.Add(a, uint32(l1+404)))
	dV = l0 + 88
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	ou = *(*int32)(unsafe.Add(a, uint32(l1+408)))
	dX = l0 + 92
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	ov = *(*int32)(unsafe.Add(a, uint32(l1+412)))
	dZ = l0 + 96
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	ow = *(*int32)(unsafe.Add(a, uint32(l1+416)))
	d1 = l0 + 100
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	ox = *(*int32)(unsafe.Add(a, uint32(l1+420)))
	d3 = l0 + 104
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	oy = *(*int32)(unsafe.Add(a, uint32(l1+424)))
	d5 = l0 + 108
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	oz = *(*int32)(unsafe.Add(a, uint32(l1+428)))
	d7 = l0 + 112
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	oA = *(*int32)(unsafe.Add(a, uint32(l1+432)))
	d9 = l0 + 116
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	oB = *(*int32)(unsafe.Add(a, uint32(l1+436)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = (ea^oB)&e ^ ea
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8 ^ (d8^oA)&e
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6 ^ (d6^oz)&e
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4 ^ (d4^oy)&e
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2 ^ (d2^ox)&e
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0 ^ (d0^ow)&e
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY ^ (dY^ov)&e
	*(*int32)(unsafe.Add(a, uint32(dV))) = dW ^ (dW^ou)&e
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU ^ (dU^ot)&e
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS ^ (dS^os)&e
	eb = l0 + 120
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	oC = *(*int32)(unsafe.Add(a, uint32(l1+440)))
	ed = l0 + 124
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	oD = *(*int32)(unsafe.Add(a, uint32(l1+444)))
	ef = l0 + 128
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	oE = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	eh = l0 + 132
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	oF = *(*int32)(unsafe.Add(a, uint32(l1+452)))
	ej = l0 + 136
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	oG = *(*int32)(unsafe.Add(a, uint32(l1+456)))
	el = l0 + 140
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	oH = *(*int32)(unsafe.Add(a, uint32(l1+460)))
	en = l0 + 144
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	oI = *(*int32)(unsafe.Add(a, uint32(l1+464)))
	ep = l0 + 148
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	oJ = *(*int32)(unsafe.Add(a, uint32(l1+468)))
	er = l0 + 152
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	oK = *(*int32)(unsafe.Add(a, uint32(l1+472)))
	et = l0 + 156
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	oL = *(*int32)(unsafe.Add(a, uint32(l1+476)))
	*(*int32)(unsafe.Add(a, uint32(et))) = (eu^oL)&e ^ eu
	*(*int32)(unsafe.Add(a, uint32(er))) = es ^ (es^oK)&e
	*(*int32)(unsafe.Add(a, uint32(ep))) = eq ^ (eq^oJ)&e
	*(*int32)(unsafe.Add(a, uint32(en))) = eo ^ (eo^oI)&e
	*(*int32)(unsafe.Add(a, uint32(el))) = em ^ (em^oH)&e
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek ^ (ek^oG)&e
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei ^ (ei^oF)&e
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg ^ (eg^oE)&e
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee ^ (ee^oD)&e
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec ^ (ec^oC)&e
	ev = l1 + 480
	oM = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	ew = 4
	oN = *(*int32)(unsafe.Add(a, uint32(l1+484)))
	ex = l0 + ew
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	oO = *(*int32)(unsafe.Add(a, uint32(l1+488)))
	ez = l0 + 8
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	oP = *(*int32)(unsafe.Add(a, uint32(l1+492)))
	eB = l0 + 12
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	oQ = *(*int32)(unsafe.Add(a, uint32(l1+496)))
	eD = l0 + 16
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	oR = *(*int32)(unsafe.Add(a, uint32(l1+500)))
	eF = l0 + 20
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	oS = *(*int32)(unsafe.Add(a, uint32(l1+504)))
	eH = l0 + 24
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	oT = *(*int32)(unsafe.Add(a, uint32(l1+508)))
	eJ = l0 + 28
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	oU = *(*int32)(unsafe.Add(a, uint32(l1+512)))
	eL = l0 + 32
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	oV = *(*int32)(unsafe.Add(a, uint32(l1+516)))
	eN = l0 + 36
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	f = 0 - (int32(uint32(oM)>>2) ^ int32(uint32((n^ew)&255-1)>>31))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	oW = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f&(eP^oW) ^ eP
	*(*int32)(unsafe.Add(a, uint32(eN))) = eO ^ (eO^oV)&f
	*(*int32)(unsafe.Add(a, uint32(eL))) = eM ^ (eM^oU)&f
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK ^ (eK^oT)&f
	*(*int32)(unsafe.Add(a, uint32(eH))) = eI ^ (eI^oS)&f
	*(*int32)(unsafe.Add(a, uint32(eF))) = eG ^ (eG^oR)&f
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE ^ (eE^oQ)&f
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC ^ (eC^oP)&f
	*(*int32)(unsafe.Add(a, uint32(ez))) = eA ^ (eA^oO)&f
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey ^ (ey^oN)&f
	eQ = l0 + 40
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	oX = *(*int32)(unsafe.Add(a, uint32(l1+520)))
	eS = l0 + 44
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	oY = *(*int32)(unsafe.Add(a, uint32(l1+524)))
	eU = l0 + 48
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	oZ = *(*int32)(unsafe.Add(a, uint32(l1+528)))
	eW = l0 + 52
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	o0 = *(*int32)(unsafe.Add(a, uint32(l1+532)))
	eY = l0 + 56
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	o1 = *(*int32)(unsafe.Add(a, uint32(l1+536)))
	e0 = l0 + 60
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	o2 = *(*int32)(unsafe.Add(a, uint32(l1+540)))
	e2 = -64
	e3 = l0 - e2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	o3 = *(*int32)(unsafe.Add(a, uint32(ev-e2)))
	e5 = l0 + 68
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	o4 = *(*int32)(unsafe.Add(a, uint32(l1+548)))
	e7 = l0 + 72
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	o5 = *(*int32)(unsafe.Add(a, uint32(l1+552)))
	e9 = l0 + 76
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	o6 = *(*int32)(unsafe.Add(a, uint32(l1+556)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = (fa^o6)&f ^ fa
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8 ^ (e8^o5)&f
	*(*int32)(unsafe.Add(a, uint32(e5))) = e6 ^ (e6^o4)&f
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4 ^ (e4^o3)&f
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1 ^ (e1^o2)&f
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ ^ (eZ^o1)&f
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX ^ (eX^o0)&f
	*(*int32)(unsafe.Add(a, uint32(eU))) = eV ^ (eV^oZ)&f
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT ^ (eT^oY)&f
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR ^ (eR^oX)&f
	fb = l0 + 80
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	o7 = *(*int32)(unsafe.Add(a, uint32(l1+560)))
	fd = l0 + 84
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	o8 = *(*int32)(unsafe.Add(a, uint32(l1+564)))
	ff = l0 + 88
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	o9 = *(*int32)(unsafe.Add(a, uint32(l1+568)))
	fh = l0 + 92
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	pa = *(*int32)(unsafe.Add(a, uint32(l1+572)))
	fj = l0 + 96
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	pb = *(*int32)(unsafe.Add(a, uint32(l1+576)))
	fl = l0 + 100
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	pc = *(*int32)(unsafe.Add(a, uint32(l1+580)))
	fn = l0 + 104
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	pd = *(*int32)(unsafe.Add(a, uint32(l1+584)))
	fp = l0 + 108
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	pe = *(*int32)(unsafe.Add(a, uint32(l1+588)))
	fr = l0 + 112
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	pf = *(*int32)(unsafe.Add(a, uint32(l1+592)))
	ft = l0 + 116
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	pg = *(*int32)(unsafe.Add(a, uint32(l1+596)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = (fu^pg)&f ^ fu
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs ^ (fs^pf)&f
	*(*int32)(unsafe.Add(a, uint32(fp))) = fq ^ (fq^pe)&f
	*(*int32)(unsafe.Add(a, uint32(fn))) = fo ^ (fo^pd)&f
	*(*int32)(unsafe.Add(a, uint32(fl))) = fm ^ (fm^pc)&f
	*(*int32)(unsafe.Add(a, uint32(fj))) = fk ^ (fk^pb)&f
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi ^ (fi^pa)&f
	*(*int32)(unsafe.Add(a, uint32(ff))) = fg ^ (fg^o9)&f
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe ^ (fe^o8)&f
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc ^ (fc^o7)&f
	fv = l0 + 120
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	ph = *(*int32)(unsafe.Add(a, uint32(l1+600)))
	fx = l0 + 124
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	pi = *(*int32)(unsafe.Add(a, uint32(l1+604)))
	fz = l0 + 128
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	pj = *(*int32)(unsafe.Add(a, uint32(l1+608)))
	fB = l0 + 132
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	pk = *(*int32)(unsafe.Add(a, uint32(l1+612)))
	fD = l0 + 136
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	pl = *(*int32)(unsafe.Add(a, uint32(l1+616)))
	fF = l0 + 140
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	pm = *(*int32)(unsafe.Add(a, uint32(l1+620)))
	fH = l0 + 144
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	pn = *(*int32)(unsafe.Add(a, uint32(l1+624)))
	fJ = l0 + 148
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	po = *(*int32)(unsafe.Add(a, uint32(l1+628)))
	fL = l0 + 152
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	pp = *(*int32)(unsafe.Add(a, uint32(l1+632)))
	fN = l0 + 156
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	pq = *(*int32)(unsafe.Add(a, uint32(l1+636)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = (fO^pq)&f ^ fO
	*(*int32)(unsafe.Add(a, uint32(fL))) = fM ^ (fM^pp)&f
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK ^ (fK^po)&f
	*(*int32)(unsafe.Add(a, uint32(fH))) = fI ^ (fI^pn)&f
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG ^ (fG^pm)&f
	*(*int32)(unsafe.Add(a, uint32(fD))) = fE ^ (fE^pl)&f
	*(*int32)(unsafe.Add(a, uint32(fB))) = fC ^ (fC^pk)&f
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA ^ (fA^pj)&f
	*(*int32)(unsafe.Add(a, uint32(fx))) = fy ^ (fy^pi)&f
	*(*int32)(unsafe.Add(a, uint32(fv))) = fw ^ (fw^ph)&f
	fP = l1 + 640
	pr = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	ps = *(*int32)(unsafe.Add(a, uint32(l1+644)))
	fQ = l0 + 4
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	pt = *(*int32)(unsafe.Add(a, uint32(l1+648)))
	fS = l0 + 8
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	pu = *(*int32)(unsafe.Add(a, uint32(l1+652)))
	fU = l0 + 12
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	pv = *(*int32)(unsafe.Add(a, uint32(l1+656)))
	fW = l0 + 16
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	pw = *(*int32)(unsafe.Add(a, uint32(l1+660)))
	fY = l0 + 20
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	px = *(*int32)(unsafe.Add(a, uint32(l1+664)))
	f0 = l0 + 24
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	py = *(*int32)(unsafe.Add(a, uint32(l1+668)))
	f2 = l0 + 28
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	pz = *(*int32)(unsafe.Add(a, uint32(l1+672)))
	f4 = l0 + 32
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	pA = *(*int32)(unsafe.Add(a, uint32(l1+676)))
	f6 = l0 + 36
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	g = 0 - (int32(uint32(pr)>>2) ^ int32(uint32((n^5)&255-1)>>31))
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	pB = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g&(f8^pB) ^ f8
	*(*int32)(unsafe.Add(a, uint32(f6))) = f7 ^ (f7^pA)&g
	*(*int32)(unsafe.Add(a, uint32(f4))) = f5 ^ (f5^pz)&g
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3 ^ (f3^py)&g
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1 ^ (f1^px)&g
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ ^ (fZ^pw)&g
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX ^ (fX^pv)&g
	*(*int32)(unsafe.Add(a, uint32(fU))) = fV ^ (fV^pu)&g
	*(*int32)(unsafe.Add(a, uint32(fS))) = fT ^ (fT^pt)&g
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fR ^ (fR^ps)&g
	f9 = l0 + 40
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	pC = *(*int32)(unsafe.Add(a, uint32(l1+680)))
	gb = l0 + 44
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	pD = *(*int32)(unsafe.Add(a, uint32(l1+684)))
	gd = l0 + 48
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	pE = *(*int32)(unsafe.Add(a, uint32(l1+688)))
	gf = l0 + 52
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	pF = *(*int32)(unsafe.Add(a, uint32(l1+692)))
	gh = l0 + 56
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	pG = *(*int32)(unsafe.Add(a, uint32(l1+696)))
	gj = l0 + 60
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	pH = *(*int32)(unsafe.Add(a, uint32(l1+700)))
	gl = -64
	gm = l0 - gl
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	pI = *(*int32)(unsafe.Add(a, uint32(fP-gl)))
	gp = l0 + 68
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	pJ = *(*int32)(unsafe.Add(a, uint32(l1+708)))
	gr = l0 + 72
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	pK = *(*int32)(unsafe.Add(a, uint32(l1+712)))
	gt = l0 + 76
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	pL = *(*int32)(unsafe.Add(a, uint32(l1+716)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = (gu^pL)&g ^ gu
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs ^ (gs^pK)&g
	*(*int32)(unsafe.Add(a, uint32(gp))) = gq ^ (gq^pJ)&g
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn ^ (gn^pI)&g
	*(*int32)(unsafe.Add(a, uint32(gj))) = gk ^ (gk^pH)&g
	*(*int32)(unsafe.Add(a, uint32(gh))) = gi ^ (gi^pG)&g
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg ^ (gg^pF)&g
	*(*int32)(unsafe.Add(a, uint32(gd))) = ge ^ (ge^pE)&g
	*(*int32)(unsafe.Add(a, uint32(gb))) = gc ^ (gc^pD)&g
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga ^ (ga^pC)&g
	gv = l0 + 80
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	pM = *(*int32)(unsafe.Add(a, uint32(l1+720)))
	gx = l0 + 84
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	pN = *(*int32)(unsafe.Add(a, uint32(l1+724)))
	gz = l0 + 88
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	pO = *(*int32)(unsafe.Add(a, uint32(l1+728)))
	gB = l0 + 92
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	pP = *(*int32)(unsafe.Add(a, uint32(l1+732)))
	gD = l0 + 96
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	pQ = *(*int32)(unsafe.Add(a, uint32(l1+736)))
	gF = l0 + 100
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	pR = *(*int32)(unsafe.Add(a, uint32(l1+740)))
	gH = l0 + 104
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	pS = *(*int32)(unsafe.Add(a, uint32(l1+744)))
	gJ = l0 + 108
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	pT = *(*int32)(unsafe.Add(a, uint32(l1+748)))
	gL = l0 + 112
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	pU = *(*int32)(unsafe.Add(a, uint32(l1+752)))
	gN = l0 + 116
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	pV = *(*int32)(unsafe.Add(a, uint32(l1+756)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = (gO^pV)&g ^ gO
	*(*int32)(unsafe.Add(a, uint32(gL))) = gM ^ (gM^pU)&g
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gK ^ (gK^pT)&g
	*(*int32)(unsafe.Add(a, uint32(gH))) = gI ^ (gI^pS)&g
	*(*int32)(unsafe.Add(a, uint32(gF))) = gG ^ (gG^pR)&g
	*(*int32)(unsafe.Add(a, uint32(gD))) = gE ^ (gE^pQ)&g
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC ^ (gC^pP)&g
	*(*int32)(unsafe.Add(a, uint32(gz))) = gA ^ (gA^pO)&g
	*(*int32)(unsafe.Add(a, uint32(gx))) = gy ^ (gy^pN)&g
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw ^ (gw^pM)&g
	gP = l0 + 120
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	pW = *(*int32)(unsafe.Add(a, uint32(l1+760)))
	gR = l0 + 124
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	pX = *(*int32)(unsafe.Add(a, uint32(l1+764)))
	gT = l0 + 128
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	pY = *(*int32)(unsafe.Add(a, uint32(l1+768)))
	gV = l0 + 132
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	pZ = *(*int32)(unsafe.Add(a, uint32(l1+772)))
	gX = l0 + 136
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	p0 = *(*int32)(unsafe.Add(a, uint32(l1+776)))
	gZ = l0 + 140
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	p1 = *(*int32)(unsafe.Add(a, uint32(l1+780)))
	g1 = l0 + 144
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	p2 = *(*int32)(unsafe.Add(a, uint32(l1+784)))
	g3 = l0 + 148
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	p3 = *(*int32)(unsafe.Add(a, uint32(l1+788)))
	g5 = l0 + 152
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	p4 = *(*int32)(unsafe.Add(a, uint32(l1+792)))
	g7 = l0 + 156
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	p5 = *(*int32)(unsafe.Add(a, uint32(l1+796)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = (g8^p5)&g ^ g8
	*(*int32)(unsafe.Add(a, uint32(g5))) = g6 ^ (g6^p4)&g
	*(*int32)(unsafe.Add(a, uint32(g3))) = g4 ^ (g4^p3)&g
	*(*int32)(unsafe.Add(a, uint32(g1))) = g2 ^ (g2^p2)&g
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g0 ^ (g0^p1)&g
	*(*int32)(unsafe.Add(a, uint32(gX))) = gY ^ (gY^p0)&g
	*(*int32)(unsafe.Add(a, uint32(gV))) = gW ^ (gW^pZ)&g
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU ^ (gU^pY)&g
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS ^ (gS^pX)&g
	*(*int32)(unsafe.Add(a, uint32(gP))) = gQ ^ (gQ^pW)&g
	g9 = l1 + 800
	p6 = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	p7 = *(*int32)(unsafe.Add(a, uint32(l1+804)))
	ha = l0 + 4
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	p8 = *(*int32)(unsafe.Add(a, uint32(l1+808)))
	hc = l0 + 8
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	p9 = *(*int32)(unsafe.Add(a, uint32(l1+812)))
	he = l0 + 12
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	qa = *(*int32)(unsafe.Add(a, uint32(l1+816)))
	hg = l0 + 16
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	qb = *(*int32)(unsafe.Add(a, uint32(l1+820)))
	hi = l0 + 20
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	qc = *(*int32)(unsafe.Add(a, uint32(l1+824)))
	hk = l0 + 24
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	qd = *(*int32)(unsafe.Add(a, uint32(l1+828)))
	hm = l0 + 28
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	qe = *(*int32)(unsafe.Add(a, uint32(l1+832)))
	ho = l0 + 32
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	qf = *(*int32)(unsafe.Add(a, uint32(l1+836)))
	hq = l0 + 36
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	h = 0 - (int32(uint32(p6)>>2) ^ int32(uint32((n^6)&255-1)>>31))
	hs = *(*int32)(unsafe.Add(a, uint32(l0)))
	qg = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h&(hs^qg) ^ hs
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr ^ (hr^qf)&h
	*(*int32)(unsafe.Add(a, uint32(ho))) = hp ^ (hp^qe)&h
	*(*int32)(unsafe.Add(a, uint32(hm))) = hn ^ (hn^qd)&h
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl ^ (hl^qc)&h
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj ^ (hj^qb)&h
	*(*int32)(unsafe.Add(a, uint32(hg))) = hh ^ (hh^qa)&h
	*(*int32)(unsafe.Add(a, uint32(he))) = hf ^ (hf^p9)&h
	*(*int32)(unsafe.Add(a, uint32(hc))) = hd ^ (hd^p8)&h
	*(*int32)(unsafe.Add(a, uint32(ha))) = hb ^ (hb^p7)&h
	ht = l0 + 40
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	qh = *(*int32)(unsafe.Add(a, uint32(l1+840)))
	hv = l0 + 44
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	qi = *(*int32)(unsafe.Add(a, uint32(l1+844)))
	hx = l0 + 48
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	qj = *(*int32)(unsafe.Add(a, uint32(l1+848)))
	hz = l0 + 52
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	qk = *(*int32)(unsafe.Add(a, uint32(l1+852)))
	hB = l0 + 56
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	ql = *(*int32)(unsafe.Add(a, uint32(l1+856)))
	hD = l0 + 60
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	qm = *(*int32)(unsafe.Add(a, uint32(l1+860)))
	hF = -64
	hG = l0 - hF
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	qn = *(*int32)(unsafe.Add(a, uint32(g9-hF)))
	hI = l0 + 68
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	qo = *(*int32)(unsafe.Add(a, uint32(l1+868)))
	hK = l0 + 72
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	qp = *(*int32)(unsafe.Add(a, uint32(l1+872)))
	hM = l0 + 76
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	qq = *(*int32)(unsafe.Add(a, uint32(l1+876)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = (hN^qq)&h ^ hN
	*(*int32)(unsafe.Add(a, uint32(hK))) = hL ^ (hL^qp)&h
	*(*int32)(unsafe.Add(a, uint32(hI))) = hJ ^ (hJ^qo)&h
	*(*int32)(unsafe.Add(a, uint32(hG))) = hH ^ (hH^qn)&h
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE ^ (hE^qm)&h
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC ^ (hC^ql)&h
	*(*int32)(unsafe.Add(a, uint32(hz))) = hA ^ (hA^qk)&h
	*(*int32)(unsafe.Add(a, uint32(hx))) = hy ^ (hy^qj)&h
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw ^ (hw^qi)&h
	*(*int32)(unsafe.Add(a, uint32(ht))) = hu ^ (hu^qh)&h
	hO = l0 + 80
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	qr = *(*int32)(unsafe.Add(a, uint32(l1+880)))
	hQ = l0 + 84
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	qs = *(*int32)(unsafe.Add(a, uint32(l1+884)))
	hS = l0 + 88
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	qt = *(*int32)(unsafe.Add(a, uint32(l1+888)))
	hU = l0 + 92
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	qu = *(*int32)(unsafe.Add(a, uint32(l1+892)))
	hW = l0 + 96
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	qv = *(*int32)(unsafe.Add(a, uint32(l1+896)))
	hY = l0 + 100
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	qw = *(*int32)(unsafe.Add(a, uint32(l1+900)))
	h0 = l0 + 104
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	qx = *(*int32)(unsafe.Add(a, uint32(l1+904)))
	h2 = l0 + 108
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	qy = *(*int32)(unsafe.Add(a, uint32(l1+908)))
	h4 = l0 + 112
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	qz = *(*int32)(unsafe.Add(a, uint32(l1+912)))
	h6 = l0 + 116
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	qA = *(*int32)(unsafe.Add(a, uint32(l1+916)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = (h7^qA)&h ^ h7
	*(*int32)(unsafe.Add(a, uint32(h4))) = h5 ^ (h5^qz)&h
	*(*int32)(unsafe.Add(a, uint32(h2))) = h3 ^ (h3^qy)&h
	*(*int32)(unsafe.Add(a, uint32(h0))) = h1 ^ (h1^qx)&h
	*(*int32)(unsafe.Add(a, uint32(hY))) = hZ ^ (hZ^qw)&h
	*(*int32)(unsafe.Add(a, uint32(hW))) = hX ^ (hX^qv)&h
	*(*int32)(unsafe.Add(a, uint32(hU))) = hV ^ (hV^qu)&h
	*(*int32)(unsafe.Add(a, uint32(hS))) = hT ^ (hT^qt)&h
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hR ^ (hR^qs)&h
	*(*int32)(unsafe.Add(a, uint32(hO))) = hP ^ (hP^qr)&h
	h8 = l0 + 120
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	qB = *(*int32)(unsafe.Add(a, uint32(l1+920)))
	ia = l0 + 124
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	qC = *(*int32)(unsafe.Add(a, uint32(l1+924)))
	ic = l0 + 128
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	qD = *(*int32)(unsafe.Add(a, uint32(l1+928)))
	ie = l0 + 132
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	qE = *(*int32)(unsafe.Add(a, uint32(l1+932)))
	ih = l0 + 136
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	qF = *(*int32)(unsafe.Add(a, uint32(l1+936)))
	ij = l0 + 140
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	qG = *(*int32)(unsafe.Add(a, uint32(l1+940)))
	il = l0 + 144
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	qH = *(*int32)(unsafe.Add(a, uint32(l1+944)))
	in = l0 + 148
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	qI = *(*int32)(unsafe.Add(a, uint32(l1+948)))
	ip = l0 + 152
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	qJ = *(*int32)(unsafe.Add(a, uint32(l1+952)))
	ir = l0 + 156
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	qK = *(*int32)(unsafe.Add(a, uint32(l1+956)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = (is^qK)&h ^ is
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq ^ (iq^qJ)&h
	*(*int32)(unsafe.Add(a, uint32(in))) = io ^ (io^qI)&h
	*(*int32)(unsafe.Add(a, uint32(il))) = im ^ (im^qH)&h
	*(*int32)(unsafe.Add(a, uint32(ij))) = ik ^ (ik^qG)&h
	*(*int32)(unsafe.Add(a, uint32(ih))) = ii ^ (ii^qF)&h
	*(*int32)(unsafe.Add(a, uint32(ie))) = ig ^ (ig^qE)&h
	*(*int32)(unsafe.Add(a, uint32(ic))) = id ^ (id^qD)&h
	*(*int32)(unsafe.Add(a, uint32(ia))) = ib ^ (ib^qC)&h
	*(*int32)(unsafe.Add(a, uint32(h8))) = h9 ^ (h9^qB)&h
	it = l1 + 960
	qL = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	qM = *(*int32)(unsafe.Add(a, uint32(l1+964)))
	iu = l0 + 4
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	qN = *(*int32)(unsafe.Add(a, uint32(l1+968)))
	iw = l0 + 8
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	qO = *(*int32)(unsafe.Add(a, uint32(l1+972)))
	iy = l0 + 12
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	qP = *(*int32)(unsafe.Add(a, uint32(l1+976)))
	iA = l0 + 16
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	qQ = *(*int32)(unsafe.Add(a, uint32(l1+980)))
	iC = l0 + 20
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	qR = *(*int32)(unsafe.Add(a, uint32(l1+984)))
	iE = l0 + 24
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	qS = *(*int32)(unsafe.Add(a, uint32(l1+988)))
	iG = l0 + 28
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	qT = *(*int32)(unsafe.Add(a, uint32(l1+992)))
	iI = l0 + 32
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	qU = *(*int32)(unsafe.Add(a, uint32(l1+996)))
	iK = l0 + 36
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	i = 0 - (int32(uint32(qL)>>2) ^ int32(uint32((n^7)&255-1)>>31))
	iM = *(*int32)(unsafe.Add(a, uint32(l0)))
	qV = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i&(iM^qV) ^ iM
	*(*int32)(unsafe.Add(a, uint32(iK))) = iL ^ (iL^qU)&i
	*(*int32)(unsafe.Add(a, uint32(iI))) = iJ ^ (iJ^qT)&i
	*(*int32)(unsafe.Add(a, uint32(iG))) = iH ^ (iH^qS)&i
	*(*int32)(unsafe.Add(a, uint32(iE))) = iF ^ (iF^qR)&i
	*(*int32)(unsafe.Add(a, uint32(iC))) = iD ^ (iD^qQ)&i
	*(*int32)(unsafe.Add(a, uint32(iA))) = iB ^ (iB^qP)&i
	*(*int32)(unsafe.Add(a, uint32(iy))) = iz ^ (iz^qO)&i
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix ^ (ix^qN)&i
	*(*int32)(unsafe.Add(a, uint32(iu))) = iv ^ (iv^qM)&i
	iN = l0 + 40
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	qW = *(*int32)(unsafe.Add(a, uint32(l1+1000)))
	iP = l0 + 44
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	qX = *(*int32)(unsafe.Add(a, uint32(l1+1004)))
	iR = l0 + 48
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	qY = *(*int32)(unsafe.Add(a, uint32(l1+1008)))
	iT = l0 + 52
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	qZ = *(*int32)(unsafe.Add(a, uint32(l1+1012)))
	iV = l0 + 56
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	q0 = *(*int32)(unsafe.Add(a, uint32(l1+1016)))
	iX = l0 + 60
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	q1 = *(*int32)(unsafe.Add(a, uint32(l1+1020)))
	iZ = -64
	i0 = l0 - iZ
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	q2 = *(*int32)(unsafe.Add(a, uint32(it-iZ)))
	i2 = l0 + 68
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	q3 = *(*int32)(unsafe.Add(a, uint32(l1+1028)))
	i4 = l0 + 72
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	q4 = *(*int32)(unsafe.Add(a, uint32(l1+1032)))
	i6 = l0 + 76
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	q5 = *(*int32)(unsafe.Add(a, uint32(l1+1036)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = (i7^q5)&i ^ i7
	*(*int32)(unsafe.Add(a, uint32(i4))) = i5 ^ (i5^q4)&i
	*(*int32)(unsafe.Add(a, uint32(i2))) = i3 ^ (i3^q3)&i
	*(*int32)(unsafe.Add(a, uint32(i0))) = i1 ^ (i1^q2)&i
	*(*int32)(unsafe.Add(a, uint32(iX))) = iY ^ (iY^q1)&i
	*(*int32)(unsafe.Add(a, uint32(iV))) = iW ^ (iW^q0)&i
	*(*int32)(unsafe.Add(a, uint32(iT))) = iU ^ (iU^qZ)&i
	*(*int32)(unsafe.Add(a, uint32(iR))) = iS ^ (iS^qY)&i
	*(*int32)(unsafe.Add(a, uint32(iP))) = iQ ^ (iQ^qX)&i
	*(*int32)(unsafe.Add(a, uint32(iN))) = iO ^ (iO^qW)&i
	i8 = l0 + 80
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	q6 = *(*int32)(unsafe.Add(a, uint32(l1+1040)))
	ja = l0 + 84
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	q7 = *(*int32)(unsafe.Add(a, uint32(l1+1044)))
	jc = l0 + 88
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	q8 = *(*int32)(unsafe.Add(a, uint32(l1+1048)))
	je = l0 + 92
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	q9 = *(*int32)(unsafe.Add(a, uint32(l1+1052)))
	jg = l0 + 96
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ra = *(*int32)(unsafe.Add(a, uint32(l1+1056)))
	ji = l0 + 100
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	rb = *(*int32)(unsafe.Add(a, uint32(l1+1060)))
	jk = l0 + 104
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	rc = *(*int32)(unsafe.Add(a, uint32(l1+1064)))
	jm = l0 + 108
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	rd = *(*int32)(unsafe.Add(a, uint32(l1+1068)))
	jo = l0 + 112
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	re = *(*int32)(unsafe.Add(a, uint32(l1+1072)))
	jq = l0 + 116
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	rf = *(*int32)(unsafe.Add(a, uint32(l1+1076)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = (jr^rf)&i ^ jr
	*(*int32)(unsafe.Add(a, uint32(jo))) = jp ^ (jp^re)&i
	*(*int32)(unsafe.Add(a, uint32(jm))) = jn ^ (jn^rd)&i
	*(*int32)(unsafe.Add(a, uint32(jk))) = jl ^ (jl^rc)&i
	*(*int32)(unsafe.Add(a, uint32(ji))) = jj ^ (jj^rb)&i
	*(*int32)(unsafe.Add(a, uint32(jg))) = jh ^ (jh^ra)&i
	*(*int32)(unsafe.Add(a, uint32(je))) = jf ^ (jf^q9)&i
	*(*int32)(unsafe.Add(a, uint32(jc))) = jd ^ (jd^q8)&i
	*(*int32)(unsafe.Add(a, uint32(ja))) = jb ^ (jb^q7)&i
	*(*int32)(unsafe.Add(a, uint32(i8))) = i9 ^ (i9^q6)&i
	js = l0 + 120
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	rg = *(*int32)(unsafe.Add(a, uint32(l1+1080)))
	ju = l0 + 124
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	rh = *(*int32)(unsafe.Add(a, uint32(l1+1084)))
	jw = l0 + 128
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	ri = *(*int32)(unsafe.Add(a, uint32(l1+1088)))
	jy = l0 + 132
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	rj = *(*int32)(unsafe.Add(a, uint32(l1+1092)))
	jA = l0 + 136
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	rk = *(*int32)(unsafe.Add(a, uint32(l1+1096)))
	jC = l0 + 140
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	rl = *(*int32)(unsafe.Add(a, uint32(l1+1100)))
	jE = l0 + 144
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	rm = *(*int32)(unsafe.Add(a, uint32(l1+1104)))
	jG = l0 + 148
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	rn = *(*int32)(unsafe.Add(a, uint32(l1+1108)))
	jI = l0 + 152
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	ro = *(*int32)(unsafe.Add(a, uint32(l1+1112)))
	jK = l0 + 156
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	rp = *(*int32)(unsafe.Add(a, uint32(l1+1116)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = (jL^rp)&i ^ jL
	*(*int32)(unsafe.Add(a, uint32(jI))) = jJ ^ (jJ^ro)&i
	*(*int32)(unsafe.Add(a, uint32(jG))) = jH ^ (jH^rn)&i
	*(*int32)(unsafe.Add(a, uint32(jE))) = jF ^ (jF^rm)&i
	*(*int32)(unsafe.Add(a, uint32(jC))) = jD ^ (jD^rl)&i
	*(*int32)(unsafe.Add(a, uint32(jA))) = jB ^ (jB^rk)&i
	*(*int32)(unsafe.Add(a, uint32(jy))) = jz ^ (jz^rj)&i
	*(*int32)(unsafe.Add(a, uint32(jw))) = jx ^ (jx^ri)&i
	*(*int32)(unsafe.Add(a, uint32(ju))) = jv ^ (jv^rh)&i
	*(*int32)(unsafe.Add(a, uint32(js))) = jt ^ (jt^rg)&i
	jM = l1 + 1120
	rq = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	jN = 8
	rr = *(*int32)(unsafe.Add(a, uint32(l1+1124)))
	jO = l0 + 4
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	rs = *(*int32)(unsafe.Add(a, uint32(l1+1128)))
	jQ = l0 + jN
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	rt = *(*int32)(unsafe.Add(a, uint32(l1+1132)))
	jS = l0 + 12
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	ru = *(*int32)(unsafe.Add(a, uint32(l1+1136)))
	jU = l0 + 16
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	rv = *(*int32)(unsafe.Add(a, uint32(l1+1140)))
	jW = l0 + 20
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	rw = *(*int32)(unsafe.Add(a, uint32(l1+1144)))
	jY = l0 + 24
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	rx = *(*int32)(unsafe.Add(a, uint32(l1+1148)))
	j0 = l0 + 28
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	ry = *(*int32)(unsafe.Add(a, uint32(l1+1152)))
	j2 = l0 + 32
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	rz = *(*int32)(unsafe.Add(a, uint32(l1+1156)))
	j4 = l0 + 36
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	j = 0 - (int32(uint32(rq)>>2) ^ int32(uint32((n^jN)&255-1)>>31))
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	rA = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j&(j6^rA) ^ j6
	*(*int32)(unsafe.Add(a, uint32(j4))) = j5 ^ (j5^rz)&j
	*(*int32)(unsafe.Add(a, uint32(j2))) = j3 ^ (j3^ry)&j
	*(*int32)(unsafe.Add(a, uint32(j0))) = j1 ^ (j1^rx)&j
	*(*int32)(unsafe.Add(a, uint32(jY))) = jZ ^ (jZ^rw)&j
	*(*int32)(unsafe.Add(a, uint32(jW))) = jX ^ (jX^rv)&j
	*(*int32)(unsafe.Add(a, uint32(jU))) = jV ^ (jV^ru)&j
	*(*int32)(unsafe.Add(a, uint32(jS))) = jT ^ (jT^rt)&j
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jR ^ (jR^rs)&j
	*(*int32)(unsafe.Add(a, uint32(jO))) = jP ^ (jP^rr)&j
	j7 = l0 + 40
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	rB = *(*int32)(unsafe.Add(a, uint32(l1+1160)))
	j9 = l0 + 44
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	rC = *(*int32)(unsafe.Add(a, uint32(l1+1164)))
	kb = l0 + 48
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	rD = *(*int32)(unsafe.Add(a, uint32(l1+1168)))
	kd = l0 + 52
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	rE = *(*int32)(unsafe.Add(a, uint32(l1+1172)))
	kf = l0 + 56
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	rF = *(*int32)(unsafe.Add(a, uint32(l1+1176)))
	kh = l0 + 60
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	rG = *(*int32)(unsafe.Add(a, uint32(l1+1180)))
	kj = -64
	kk = l0 - kj
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	rH = *(*int32)(unsafe.Add(a, uint32(jM-kj)))
	km = l0 + 68
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	rI = *(*int32)(unsafe.Add(a, uint32(l1+1188)))
	ko = l0 + 72
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	rJ = *(*int32)(unsafe.Add(a, uint32(l1+1192)))
	kq = l0 + 76
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	rK = *(*int32)(unsafe.Add(a, uint32(l1+1196)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = (kr^rK)&j ^ kr
	*(*int32)(unsafe.Add(a, uint32(ko))) = kp ^ (kp^rJ)&j
	*(*int32)(unsafe.Add(a, uint32(km))) = kn ^ (kn^rI)&j
	*(*int32)(unsafe.Add(a, uint32(kk))) = kl ^ (kl^rH)&j
	*(*int32)(unsafe.Add(a, uint32(kh))) = ki ^ (ki^rG)&j
	*(*int32)(unsafe.Add(a, uint32(kf))) = kg ^ (kg^rF)&j
	*(*int32)(unsafe.Add(a, uint32(kd))) = ke ^ (ke^rE)&j
	*(*int32)(unsafe.Add(a, uint32(kb))) = kc ^ (kc^rD)&j
	*(*int32)(unsafe.Add(a, uint32(j9))) = ka ^ (ka^rC)&j
	*(*int32)(unsafe.Add(a, uint32(j7))) = j8 ^ (j8^rB)&j
	ks = l0 + 80
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	rL = *(*int32)(unsafe.Add(a, uint32(l1+1200)))
	ku = l0 + 84
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	rM = *(*int32)(unsafe.Add(a, uint32(l1+1204)))
	kw = l0 + 88
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	rN = *(*int32)(unsafe.Add(a, uint32(l1+1208)))
	ky = l0 + 92
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	rO = *(*int32)(unsafe.Add(a, uint32(l1+1212)))
	kA = l0 + 96
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	rP = *(*int32)(unsafe.Add(a, uint32(l1+1216)))
	kC = l0 + 100
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	rQ = *(*int32)(unsafe.Add(a, uint32(l1+1220)))
	kE = l0 + 104
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	rR = *(*int32)(unsafe.Add(a, uint32(l1+1224)))
	kG = l0 + 108
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	rS = *(*int32)(unsafe.Add(a, uint32(l1+1228)))
	kI = l0 + 112
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	rT = *(*int32)(unsafe.Add(a, uint32(l1+1232)))
	kK = l0 + 116
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	rU = *(*int32)(unsafe.Add(a, uint32(l1+1236)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = (kL^rU)&j ^ kL
	*(*int32)(unsafe.Add(a, uint32(kI))) = kJ ^ (kJ^rT)&j
	*(*int32)(unsafe.Add(a, uint32(kG))) = kH ^ (kH^rS)&j
	*(*int32)(unsafe.Add(a, uint32(kE))) = kF ^ (kF^rR)&j
	*(*int32)(unsafe.Add(a, uint32(kC))) = kD ^ (kD^rQ)&j
	*(*int32)(unsafe.Add(a, uint32(kA))) = kB ^ (kB^rP)&j
	*(*int32)(unsafe.Add(a, uint32(ky))) = kz ^ (kz^rO)&j
	*(*int32)(unsafe.Add(a, uint32(kw))) = kx ^ (kx^rN)&j
	*(*int32)(unsafe.Add(a, uint32(ku))) = kv ^ (kv^rM)&j
	*(*int32)(unsafe.Add(a, uint32(ks))) = kt ^ (kt^rL)&j
	kM = l0 + 120
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	rV = *(*int32)(unsafe.Add(a, uint32(l1+1240)))
	kO = l0 + 124
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	rW = *(*int32)(unsafe.Add(a, uint32(l1+1244)))
	kQ = l0 + 128
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	rX = *(*int32)(unsafe.Add(a, uint32(l1+1248)))
	kS = l0 + 132
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	rY = *(*int32)(unsafe.Add(a, uint32(l1+1252)))
	kU = l0 + 136
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	rZ = *(*int32)(unsafe.Add(a, uint32(l1+1256)))
	kW = l0 + 140
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	r0 = *(*int32)(unsafe.Add(a, uint32(l1+1260)))
	kY = l0 + 144
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	r1 = *(*int32)(unsafe.Add(a, uint32(l1+1264)))
	k0 = l0 + 148
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	r2 = *(*int32)(unsafe.Add(a, uint32(l1+1268)))
	k2 = l0 + 152
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	r3 = *(*int32)(unsafe.Add(a, uint32(l1+1272)))
	k4 = l0 + 156
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	r4 = *(*int32)(unsafe.Add(a, uint32(l1+1276)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = (k5^r4)&j ^ k5
	*(*int32)(unsafe.Add(a, uint32(k2))) = k3 ^ (k3^r3)&j
	*(*int32)(unsafe.Add(a, uint32(k0))) = k1 ^ (k1^r2)&j
	*(*int32)(unsafe.Add(a, uint32(kY))) = kZ ^ (kZ^r1)&j
	*(*int32)(unsafe.Add(a, uint32(kW))) = kX ^ (kX^r0)&j
	*(*int32)(unsafe.Add(a, uint32(kU))) = kV ^ (kV^rZ)&j
	*(*int32)(unsafe.Add(a, uint32(kS))) = kT ^ (kT^rY)&j
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kR ^ (kR^rX)&j
	*(*int32)(unsafe.Add(a, uint32(kO))) = kP ^ (kP^rW)&j
	*(*int32)(unsafe.Add(a, uint32(kM))) = kN ^ (kN^rV)&j
	k6 = 72
	E = l0 + k6
	sT = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = sT
	k7 = -64
	F = l0 - k7
	sU = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = sU
	k8 = 56
	G = l0 + k8
	sV = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = sV
	k9 = 48
	H = l0 + k9
	sW = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = sW
	la = 40
	I = l0 + la
	sX = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(b))) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s0
	s1 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s2
	lb = 112
	J = l0 + lb
	s3 = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s3
	lc = 104
	K = l0 + lc
	s4 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s4
	ld = 96
	L = l0 + ld
	s5 = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s5
	le = 88
	N = l0 + le
	s6 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s6
	lf = 80
	O = l0 + lf
	s7 = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s7
	lg = 120
	P = l0 + lg
	r5 = *(*int32)(unsafe.Add(a, uint32(P)))
	lh = 124
	Q = l0 + lh
	r6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	li = 128
	R = l0 + li
	r7 = *(*int32)(unsafe.Add(a, uint32(R)))
	lj = 132
	S = l0 + lj
	r8 = *(*int32)(unsafe.Add(a, uint32(S)))
	lk = 136
	T = l0 + lk
	r9 = *(*int32)(unsafe.Add(a, uint32(T)))
	ll = 140
	U = l0 + ll
	sa = *(*int32)(unsafe.Add(a, uint32(U)))
	lm = 144
	V = l0 + lm
	sb = *(*int32)(unsafe.Add(a, uint32(V)))
	ln = 148
	W = l0 + ln
	sc = *(*int32)(unsafe.Add(a, uint32(W)))
	lo = 152
	X = l0 + lo
	sd = *(*int32)(unsafe.Add(a, uint32(X)))
	l = 0
	lp = 156
	Y = l0 + lp
	se = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l - se
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l - sd
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l - sc
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l - sb
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l - sa
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l - r9
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l - r8
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l - r7
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l - r6
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l - r5
	lq = 4
	sf = *(*int32)(unsafe.Add(a, uint32(b+lq)))
	lr = l0 + lq
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = 8
	sg = *(*int32)(unsafe.Add(a, uint32(b+lt)))
	lu = l0 + lt
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = 12
	sh = *(*int32)(unsafe.Add(a, uint32(b+lw)))
	lx = l0 + lw
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = 16
	si = *(*int32)(unsafe.Add(a, uint32(b+lz)))
	lA = l0 + lz
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = 20
	sj = *(*int32)(unsafe.Add(a, uint32(b+lC)))
	lD = l0 + lC
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = 24
	sk = *(*int32)(unsafe.Add(a, uint32(b+lF)))
	lG = l0 + lF
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = 28
	sl = *(*int32)(unsafe.Add(a, uint32(b+lI)))
	lJ = l0 + lI
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = 32
	sm = *(*int32)(unsafe.Add(a, uint32(b+lL)))
	lM = l0 + lL
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = 36
	sn = *(*int32)(unsafe.Add(a, uint32(b+lO)))
	lP = l0 + lO
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	k = l - ak
	lR = *(*int32)(unsafe.Add(a, uint32(l0)))
	so = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k&(lR^so) ^ lR
	*(*int32)(unsafe.Add(a, uint32(lP))) = lQ ^ (lQ^sn)&k
	*(*int32)(unsafe.Add(a, uint32(lM))) = lN ^ (lN^sm)&k
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lK ^ (lK^sl)&k
	*(*int32)(unsafe.Add(a, uint32(lG))) = lH ^ (lH^sk)&k
	*(*int32)(unsafe.Add(a, uint32(lD))) = lE ^ (lE^sj)&k
	*(*int32)(unsafe.Add(a, uint32(lA))) = lB ^ (lB^si)&k
	*(*int32)(unsafe.Add(a, uint32(lx))) = ly ^ (ly^sh)&k
	*(*int32)(unsafe.Add(a, uint32(lu))) = lv ^ (lv^sg)&k
	*(*int32)(unsafe.Add(a, uint32(lr))) = ls ^ (ls^sf)&k
	lS = *(*int32)(unsafe.Add(a, uint32(I)))
	sp = *(*int32)(unsafe.Add(a, uint32(b+la)))
	lT = 44
	lU = l0 + lT
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	sq = *(*int32)(unsafe.Add(a, uint32(b+lT)))
	lW = *(*int32)(unsafe.Add(a, uint32(H)))
	sr = *(*int32)(unsafe.Add(a, uint32(b+k9)))
	lX = 52
	lY = l0 + lX
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	ss = *(*int32)(unsafe.Add(a, uint32(b+lX)))
	l3 = *(*int32)(unsafe.Add(a, uint32(G)))
	st = *(*int32)(unsafe.Add(a, uint32(b+k8)))
	l4 = 60
	l5 = l0 + l4
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	su = *(*int32)(unsafe.Add(a, uint32(b+l4)))
	l7 = *(*int32)(unsafe.Add(a, uint32(F)))
	sv = *(*int32)(unsafe.Add(a, uint32(b-k7)))
	l8 = 68
	l9 = l0 + l8
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	sw = *(*int32)(unsafe.Add(a, uint32(b+l8)))
	mb = *(*int32)(unsafe.Add(a, uint32(E)))
	sx = *(*int32)(unsafe.Add(a, uint32(b+k6)))
	mc = 76
	md = l0 + mc
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	sy = *(*int32)(unsafe.Add(a, uint32(b+mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = (me^sy)&k ^ me
	*(*int32)(unsafe.Add(a, uint32(E))) = mb ^ (mb^sx)&k
	*(*int32)(unsafe.Add(a, uint32(l9))) = ma ^ (ma^sw)&k
	*(*int32)(unsafe.Add(a, uint32(F))) = l7 ^ (l7^sv)&k
	*(*int32)(unsafe.Add(a, uint32(l5))) = l6 ^ (l6^su)&k
	*(*int32)(unsafe.Add(a, uint32(G))) = l3 ^ (l3^st)&k
	*(*int32)(unsafe.Add(a, uint32(lY))) = lZ ^ (lZ^ss)&k
	*(*int32)(unsafe.Add(a, uint32(H))) = lW ^ (lW^sr)&k
	*(*int32)(unsafe.Add(a, uint32(lU))) = lV ^ (lV^sq)&k
	*(*int32)(unsafe.Add(a, uint32(I))) = lS ^ (lS^sp)&k
	mf = *(*int32)(unsafe.Add(a, uint32(O)))
	sz = *(*int32)(unsafe.Add(a, uint32(b+lf)))
	mg = 84
	mh = l0 + mg
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	sA = *(*int32)(unsafe.Add(a, uint32(b+mg)))
	mj = *(*int32)(unsafe.Add(a, uint32(N)))
	sB = *(*int32)(unsafe.Add(a, uint32(b+le)))
	mk = 92
	ml = l0 + mk
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	sC = *(*int32)(unsafe.Add(a, uint32(b+mk)))
	mn = *(*int32)(unsafe.Add(a, uint32(L)))
	sD = *(*int32)(unsafe.Add(a, uint32(b+ld)))
	mo = 100
	mp = l0 + mo
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	sE = *(*int32)(unsafe.Add(a, uint32(b+mo)))
	mr = *(*int32)(unsafe.Add(a, uint32(K)))
	sF = *(*int32)(unsafe.Add(a, uint32(b+lc)))
	ms = 108
	mt = l0 + ms
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	sG = *(*int32)(unsafe.Add(a, uint32(b+ms)))
	mv = *(*int32)(unsafe.Add(a, uint32(J)))
	sH = *(*int32)(unsafe.Add(a, uint32(b+lb)))
	mw = 116
	mx = l0 + mw
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	sI = *(*int32)(unsafe.Add(a, uint32(b+mw)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = (my^sI)&k ^ my
	*(*int32)(unsafe.Add(a, uint32(J))) = mv ^ (mv^sH)&k
	*(*int32)(unsafe.Add(a, uint32(mt))) = mu ^ (mu^sG)&k
	*(*int32)(unsafe.Add(a, uint32(K))) = mr ^ (mr^sF)&k
	*(*int32)(unsafe.Add(a, uint32(mp))) = mq ^ (mq^sE)&k
	*(*int32)(unsafe.Add(a, uint32(L))) = mn ^ (mn^sD)&k
	*(*int32)(unsafe.Add(a, uint32(ml))) = mm ^ (mm^sC)&k
	*(*int32)(unsafe.Add(a, uint32(N))) = mj ^ (mj^sB)&k
	*(*int32)(unsafe.Add(a, uint32(mh))) = mi ^ (mi^sA)&k
	*(*int32)(unsafe.Add(a, uint32(O))) = mf ^ (mf^sz)&k
	mz = *(*int32)(unsafe.Add(a, uint32(P)))
	sJ = *(*int32)(unsafe.Add(a, uint32(b+lg)))
	mA = *(*int32)(unsafe.Add(a, uint32(Q)))
	sK = *(*int32)(unsafe.Add(a, uint32(b+lh)))
	mB = *(*int32)(unsafe.Add(a, uint32(R)))
	sL = *(*int32)(unsafe.Add(a, uint32(b+li)))
	mC = *(*int32)(unsafe.Add(a, uint32(S)))
	sM = *(*int32)(unsafe.Add(a, uint32(b+lj)))
	mD = *(*int32)(unsafe.Add(a, uint32(T)))
	sN = *(*int32)(unsafe.Add(a, uint32(b+lk)))
	mE = *(*int32)(unsafe.Add(a, uint32(U)))
	sO = *(*int32)(unsafe.Add(a, uint32(b+ll)))
	mF = *(*int32)(unsafe.Add(a, uint32(V)))
	sP = *(*int32)(unsafe.Add(a, uint32(b+lm)))
	mG = *(*int32)(unsafe.Add(a, uint32(W)))
	sQ = *(*int32)(unsafe.Add(a, uint32(b+ln)))
	mH = *(*int32)(unsafe.Add(a, uint32(X)))
	sR = *(*int32)(unsafe.Add(a, uint32(b+lo)))
	mI = *(*int32)(unsafe.Add(a, uint32(Y)))
	sS = *(*int32)(unsafe.Add(a, uint32(b+lp)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = (mI^sS)&k ^ mI
	*(*int32)(unsafe.Add(a, uint32(X))) = mH ^ (mH^sR)&k
	*(*int32)(unsafe.Add(a, uint32(W))) = mG ^ (mG^sQ)&k
	*(*int32)(unsafe.Add(a, uint32(V))) = mF ^ (mF^sP)&k
	*(*int32)(unsafe.Add(a, uint32(U))) = mE ^ (mE^sO)&k
	*(*int32)(unsafe.Add(a, uint32(T))) = mD ^ (mD^sN)&k
	*(*int32)(unsafe.Add(a, uint32(S))) = mC ^ (mC^sM)&k
	*(*int32)(unsafe.Add(a, uint32(R))) = mB ^ (mB^sL)&k
	*(*int32)(unsafe.Add(a, uint32(Q))) = mA ^ (mA^sK)&k
	*(*int32)(unsafe.Add(a, uint32(P))) = mz ^ (mz^sJ)&k
	m.G0 = b + 160
	return
}
