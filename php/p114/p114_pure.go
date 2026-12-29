//go:build !arm64 && !amd64

package p114

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p113"
	"unsafe"
)

func Fn749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	U = Fn11546(m, l0, l1, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return U
b:
	c = 25639280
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
	Fn11225(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	e = aa
	goto r
k:
	Fn11225(m, c)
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
	Fn11225(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	g = aj
	goto G
v:
	Fn11225(m, c)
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
	Fn11225(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	i = as
	goto I
z:
	Fn11225(m, c)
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
	Fn11225(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	k = aB
	goto K
D:
	Fn11225(m, c)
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
	Fn11225(m, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	n = aK
	goto R
O:
	Fn11225(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	o = aO
	goto P
d:
	aU = Fn11544(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	return aU
}
func Fn1334(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = Fn12771(m, 725, c+8, 9165880, 32)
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
	Fn1205(m, 12, 8923489, 1)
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
	P = Fn11333(m, O, base.I32_rotl(l1, int32(29)))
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
	aO = Fn1330(m, F, Q, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto f
r:
	ak = *(*int32)(unsafe.Add(a, _consts[5]))
	al = Fn1357(m, l1, ak)
	a = m.M
	if al == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = Fn28022(m, b)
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
	aK = Fn28009(m, b, 8688116, l+1)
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
	aF = Fn28009(m, b, 8724938, l+1)
	a = m.M
	if aF == 0 {
		d = n
		goto a
	}
	aG = Fn28009(m, b, 8823176, l+1)
	a = m.M
	if aG == 0 {
		d = n
		goto a
	}
	aH = Fn28009(m, b, 8700619, l+1)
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
	o = Fn9495(m, f, 1, h, 24)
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
	j = Fn9490(m, h&-8+24)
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
	V = Fn12247(m, 9165880)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	t = Fn12673(m, 725, 0, c+8, V)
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
	ba = Fn12786(m, y)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	Fn12251(m, V)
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
	A = Fn1621(m, y, t, z, 0, 1, a4)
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
	a6 = Fn12664(m, t)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = Fn12663(m, t)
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
	Fn9443(m, p)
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
	q = Fn9495(m, g, 1, i, 24)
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
	k = Fn9490(m, i&-8+24)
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
func Fn1364(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn11312(m, l0, l1)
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
	aQ = Fn12689(m, aP)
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
	p = Fn11312(m, l0, l1)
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
	T = Fn403(m, c, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aw != 0 {
		goto M
	}
	ax = Fn12689(m, T)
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
	aC = Fn12689(m, aB)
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
	aF = Fn11307(m, l0, l1|1, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn12546(m, l1, 0)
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
	aS = Fn12689(m, Y)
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
	u = Fn11312(m, l0, l1)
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
	a5 = Fn12689(m, a4)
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
	a7 = Fn12689(m, ai)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	aj = a7
	goto V
}
func Fn1862(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, 3, 1, ay+16, 0, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	return
j:
	K = 2
	Fn9529(m, K, K)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = 0
	Fn9530(m, 1, j, j, j, j)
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
	t = Fn9502(m, 5120)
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
	Fn9443(m, t)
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
	Fn9530(m, ac, 2, ab, aa, A)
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
	Fn9530(m, 9, 2, 0, 18, Z)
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
	Fn9530(m, 9, 1, 0, 18, k)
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
	Fn9538(m, 2, 8594065, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	return
s:
	Fn9538(m, 2, 9249462, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	return
t:
	Fn9538(m, 2, 8787330, 0)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	return
u:
	Fn9538(m, 1, 8594116, 0)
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
func Fn2106(m *base.Module, l0 int32) int32 {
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
	Fn27973(m, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a3 & -33
g:
	a4 = Fn27960(m, b+368, 255, l0)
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
	a7 = Fn28022(m, b+368)
	a = m.M
	if a7 == 254 {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 112
	a8 = Fn27986(m, b+368, 8956006, b+80)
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
	bd = Fn27986(m, b+368, 8389216, b - -64)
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
	bf = Fn27986(m, b+368, 8389244, b+48)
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
	bh = Fn27986(m, b+368, 8389167, b+32)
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
	bj = Fn27986(m, b+368, 8389196, b+16)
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
	bn = Fn27960(m, b+368, 255, l0)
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
	c = Fn2111(m, as, ar)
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
	i = 8788279
	if E <= S {
		g = i
		goto c
	}
	aA = 0
	aB = aA
	F = aA
	aC = e
i:
	aD = Fn27959(m, l0)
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
	aE = Fn27959(m, l0)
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
	aF = Fn27959(m, l0)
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
	bz = Fn27986(m, b+100, 8422386, b)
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
	Fn2120(m, c, U, F, base.B2i32(bB&T != 0))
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
	Fn2108(m, g, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn2113(m, c)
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
	aQ = 25711912
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	if aR != aQ {
		goto x
	}
y:
	G = *(*int32)(unsafe.Add(a, _consts[12]))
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
	aY = Fn28033(m, d, f, 0)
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
	Fn27973(m, l0)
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
	Fn27835(m)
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
	ba = Fn28022(m, ai)
	a = m.M
	aj = Fn28010(m, ai, 95, ba+1)
	a = m.M
	if aj != 0 {
		goto Q
	}
	K = b + 112
R:
	bb = Fn28015(m, 8738386, K)
	a = m.M
	if bb != 0 {
		goto S
	}
	ak = ah
T:
	bc = Fn28015(m, 8478836, K)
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
	bl = Fn28022(m, ao)
	a = m.M
	ap = Fn28010(m, ao, 95, bl+1)
	a = m.M
	if ap != 0 {
		goto W
	}
	aq = b + 112
X:
	bm = Fn28015(m, 9007574, aq)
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
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[13]))) = aw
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
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13]))) = az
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
	aG = Fn27959(m, l0)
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
	aH = Fn27959(m, l0)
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
	g = 9079305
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
func Fn3385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, L, b, N, O, P, s, Q, R, S, t, T, U, c, V, W int32
	var X, Y, Z, aa, ab, i, ac, u, ad, ae, v, af, w, x, ag, ah int32
	var y, ai, aj, d, ak, al, am, an, ao, ap, aq, z, ar, as, A, at int32
	var h, au, j, k, l, av, B, aw, C, n, ax, ay, az, aA, o, p int32
	var q, aB, D, aC, E, r, F, aD, aE, aF, G, aG, aH, aI, aJ, H int32
	var aK, I, J, e, aL int32
	var f, g int64
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto e
	}
	if l1 != l2 {
		goto f
	}
	J = l1
g:
	e = J
c:
	aL = m.G0
	m.G0 = aL + 32
	return e
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = l1
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch N {
	case 0:
		goto i
	default:
	case 9, 10, 12, 13, 32:
		goto j
	case 62:
		goto k
	}
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if an&16 == 0 {
		goto m
	}
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	z = Fn3357(m, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if z == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = as
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	at = *(*int32)(unsafe.Add(a, uint32(A)+28))
	*(*int32)(unsafe.Add(a, uint32(at))) = b
	h = b + 6
	if uint32(l2) < uint32(h) {
		goto p
	}
	j = 9128671
	k = b
	l = 5
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[14]))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+uint32(_consts[14]))))
	if B != C {
		goto r
	}
	n = 1
	if l != 0 {
		j = j + n
		k = k + n
		l = l - n
		goto q
	}
r:
	if B == C {
		goto s
	}
	o = 9078335
	p = b
	q = 5
t:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[14]))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[14]))))
	if D != E {
		goto u
	}
	r = 1
	if q != 0 {
		o = o + r
		p = p + r
		q = q - r
		goto t
	}
u:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if base.B2i32(D == E) == 0 {
		G = F
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)+28))
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2532
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 20863560
	e = h
	goto c
v:
	J = l2
	goto g
b:
	goto v
j:
	I = b + 1
	if I != l2 {
		b = I
		goto h
	}
	goto b
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if Y != 1 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, Z, aa, 14)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+44))
	u = ac | 4
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = u
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ad&16 != 0 {
		goto w
	}
	Fn3370(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	af = *(*int32)(unsafe.Add(a, uint32(v)+44))
	w = v
	x = af
x:
	if x&1 != 0 {
		goto y
	}
	y = w
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, l0, y, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto A
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	am = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = am
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if O&16 == 0 {
		goto B
	}
C:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(s)+44)))
	if Q&1 != 0 {
		goto D
	}
	t = s
E:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, l0, t, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto F
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	X = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = X
	e = b + 1
	goto c
B:
	Fn3370(m, l0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto C
	}
a:
	return 0
D:
	Fn3371(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = S
	goto E
F:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
w:
	w = i
	x = u
	goto x
y:
	Fn3371(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	y = ah
	goto z
A:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if al != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	goto b
m:
	Fn3370(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	goto b
d:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn3358(m, G, z, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, aI, b, 19)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2533
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(H)+44))
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = aK | 4
	e = b
	goto c
p:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch au - 80 {
	case 0, 32:
		goto G
	default:
		G = A
		goto d
	case 3, 35:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2530
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 9078335
	e = b
	goto c
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2529
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 9128671
	e = b
	goto c
s:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2531
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+28))
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 20863200
	e = h
	goto c
}
func Fn3503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, j, N, O, P, t, Q, R, S, T, u, U, V, W, X int32
	var Y, Z, aa, ab, v, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al int32
	var r, am, an, ao, ap, x, aq, ar, as, at, au, av, aw, ax, ay, az int32
	var y, o, z, k, A, aA, B, C, D, E, aB, aC, e, l, n, p int32
	var aD, F, G, H, d, q, aE, I, aF, s, aG, aH, J, aI, aJ, aK int32
	var aL, aM, aN, K, aO, aP, aQ, aR, c int32
	var f, g, aS, aT, aU, aV, aW, aX, h, i int64
	_ = au
	L = m.G0
	b = L - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if N&1 != 0 {
		goto i
	}
	switch j - 89 {
	case 0:
		goto j
	case 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 27, 28, 29, 30, 31, 32, 33, 34, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 85, 86, 87, 88, 89, 90, 91, 93, 94, 95, 96, 97, 98:
		goto d
	case 8:
		goto k
	case 12:
		goto l
	case 26, 35, 49, 72, 84, 92, 99:
		goto e
	default:
	}
	switch j - 2 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	case 3:
		goto o
	case 21, 22, 25:
		goto e
	case 29:
		goto p
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 31
	K = Fn3475(m, l0, b, 2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if K == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aR)+132)) = K
	c = 0
a:
	m.G0 = b + 48
	return c
i:
	if uint32(j-31) < 2 {
		goto f
	}
	if j == 101 {
		goto f
	}
	if j != 181 {
		goto r
	}
	O = Fn3518(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = O
	goto a
r:
	u = 1
	Fn3472(m, l0, l1, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	c = u
	goto a
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 31
	t = Fn3475(m, l0, b, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(T)+132)) = t
	c = 0
	goto a
b:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+144)) = 3
	c = 1
	goto a
m:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(l) <= uint32(e) {
		d = e
		q = e
		goto c
	}
	n = e
	p = e
t:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = aD - 9
	if 23 < uint32(F) {
		d = n
		q = p
		goto c
	}
	if int32(1)<<(uint(F)%32)&8388627 == 0 {
		d = n
		q = p
		goto c
	}
	G = 1
	H = n + G
	if H != l {
		n = H
		p = p + G
		goto t
	}
	d = l
	q = l
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = d
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = aE + (q - e)
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	if d != l {
		goto u
	}
v:
	s = 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = s
	if s == 0 {
		goto x
	}
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aJ == 0 {
		goto z
	}
A:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+144)) = 3
	c = 1
	goto a
k:
	Fn3472(m, l0, l1, 18)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	c = 1
	goto a
e:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(al)+128))
	if r == 0 {
		goto B
	}
	Fn3472(m, l0, l1, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = Fn2956(m, ap, r)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	if x != 0 {
		goto C
	}
	au = Fn3518(m, l0, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aw != 0 {
		goto D
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if o == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	k = 0
	A = o
E:
	aA = *(*int32)(unsafe.Add(a, uint32(k+(z+o<<2)-4)))
	if r != aA {
		goto F
	}
	C = 0 - k
	if C != 0 {
		goto G
	}
H:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aB - 1
g:
	c = 1
	goto a
j:
	ah = Fn3475(m, l0, l1, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2616
	c = 1
	goto a
p:
	v = Fn3475(m, l0, l1, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if v == 0 {
		goto J
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+45)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ag)+132)) = v
	c = w
	goto a
l:
	aa = Fn3510(m, l0, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	c = aa
	goto a
o:
	Fn3472(m, l0, l1, 17)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	c = 1
	goto a
n:
	V = Fn3481(m, l0, l1, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
		X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
		Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(Y)+144)) = 3
		c = 1
		goto a
	}
	c = 1
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+144)) = 3
	c = 1
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ak)+144)) = 3
	c = 1
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+144)) = 3
	c = 1
	goto a
C:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ar == 0 {
		goto K
	}
L:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(at)+144)) = 3
	c = 1
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto L
D:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ax == 0 {
		goto M
	}
N:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+144)) = 3
	c = 1
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto N
F:
	B = A - 1
	if B != 0 {
		k = k - 4
		A = B
		goto E
	}
	goto g
G:
	D = z + o<<2 + k
	base.MemoryCopy(m, D-4, D, C)
	goto H
u:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aF != d {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
		goto v
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	s = 0
	goto w
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if aM != aN {
		goto d
	}
	c = 1
	goto a
x:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aG == aH {
		goto h
	}
	J = Fn3479(m, l0, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = J
	if J == 0 {
		goto h
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto A
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aQ)+144)) = 3
	c = 1
	goto a
}
func Fn3781(m *base.Module, l0 int32, l1 int32) int32 {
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
		e = l0<<1 + 22086816
		goto e
	}
	if l0 == 8254 {
		k = 126
		goto l
	}
	if uint32(l0+-8192) <= 4351 {
		e = l0<<1 + 22072672
		goto e
	}
	if uint32(l0-19968) <= 20991 {
		e = l0<<1 + 22057824
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[15]))
	if l0 < j {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	if s <= l0 {
		goto f
	}
	e = (l0-j)<<1 + 22139744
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
	aB = Fn3932(m, l0, l1)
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
func Fn3873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn4244(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var g, N, b, v, c, d, e, w, x, y, O, P, o, Q, R, f int32
	var S, T, U, z, h, A, V, W, X, Y, Z, p, i, q, j, B int32
	var C, aa, ab, ac, ad, ae, af, ag, ah, ai, r, D, aj, ak, al, E int32
	var am, an, F, G, k, l, n, H, ao, ap, aq, ar, as, I, J, s int32
	var K, L, at, t, au, av, aw, ax int32
	var ay, az, aA, aB, aC, u int64
	_, _ = ak, am
	g = 0
	N = m.G0
	b = N - 496
	m.G0 = b
	v = -1
	c = g
	d = g
	e = g
	w = g
k:
	if v != 1 {
		goto l
	}
	k = c
	l = d
	n = e
	H = w
m:
	if H != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = k
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, k, b+192)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = n
	*(*int32)(unsafe.Add(a, _consts[18])) = l
	if aq != 0 {
		goto a
	}
	base.MemoryCopy(m, b+336, b+192, int32(144))
c:
	if l1 != 0 {
		goto o
	}
p:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+424))
	u = aC
f:
	m.G0 = b + 496
	return u
a:
	u = 0
	goto f
n:
	*(*int32)(unsafe.Add(a, _consts[17])) = n
	*(*int32)(unsafe.Add(a, _consts[18])) = l
	goto a
b:
	as = int32(m.ExcTag)
	aA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if as == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return 0
l:
	x = 0
	base.MemoryFill(m, b+336, x, int32(144))
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	if y == x {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[20]))
	if O != 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if P != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c
	o = m.T0[y].(func(*base.Module) int32)(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if o == 0 {
		goto d
	}
	if l1 != 0 {
		goto s
	}
t:
	az = *(*int64)(unsafe.Add(a, uint32(o)+88))
	u = az
	goto f
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	switch R {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
		goto a
	}
s:
	ay = *(*int64)(unsafe.Add(a, uint32(o)+48))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(ay)
	goto t
w:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if D == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if aj == 0 {
		goto a
	}
	ak = 25638316
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	E = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = E
	am = 25638312
	an = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = b + 16
	F = b + 16
	G = b + 12
	if G == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	k = r
	l = al
	n = an
	H = E
	goto m
u:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = Fn4245(m, ag+16, b+336)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != 0 {
		goto a
	}
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if S < 0 {
		goto A
	}
	U = Fn27949(m, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if U == 0 {
		h = z
		goto g
	}
	Fn27950(m, f)
	a = m.M
	h = z
g:
	if h < 0 {
		goto B
	}
	A = h
C:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c
	V = Fn12044(m, A, b+336)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != -1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = Fn4245(m, X+16, b+336)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if Y == 0 {
		goto c
	}
	goto a
A:
	T = *(*int32)(unsafe.Add(a, uint32(f)+56))
	h = T
	goto g
B:
	*(*int32)(unsafe.Add(a, _consts[21])) = 8
	A = -1
	goto C
y:
	i = 0
D:
	q = i + p
	j = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if uint32((j-48)&255) < 10 {
		goto h
	}
	if uint32((j&223-65)&255) < 26 {
		goto h
	}
	B = j - 43
	if 3 < uint32(B) {
		goto i
	}
	if B == 1 {
		goto i
	}
h:
	i = i + 1
	goto D
E:
	C = p + 16
	if i == 0 {
		goto e
	}
	if j != 58 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q+17))))
	if aa != 47 {
		goto e
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q+18))))
	if ab != 47 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c
	ac = Fn4245(m, C, b+336)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c
	ae = Fn12073(m, C, b+336)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae != -1 {
		goto c
	}
	goto z
i:
	goto E
x:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = int32(aA)
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(I+4)))
	s = *(*int32)(unsafe.Add(a, uint32(I)))
	K = b + 12
	L = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if L == 0 {
		goto j
	}
	if K == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if at == K {
		goto F
	}
	t = 0
G:
	if t != 0 {
		goto H
	}
	Fn12165(m, s, J)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	t = L
	goto G
H:
	au = *(*int32)(unsafe.Add(a, uint32(b)+492))
	av = *(*int32)(unsafe.Add(a, uint32(b)+488))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+484))
	v = t
	c = au
	d = av
	e = aw
	w = J
	goto k
o:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(aB)
	goto p
}
func Fn4463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, I, b, J, K, L, n, c, N, O, P, Q, R, S, T, o int32
	var g, U, p, V, W, X, d, Y, q, Z, r, aa, ab, s, ac, t int32
	var u, v, ad, ae, w, af, ag, x, ah, ai, aj, ak, y, al, am, z int32
	var an, ao, A, ap, aq, e, ar, as, at, au, av, B, aw, ax, ay, az int32
	var C, aA, j, aB, aC, aD, aE, D, aF, aG, E, aH, F, aI, aJ, G int32
	var aK, k, aL, aM, aN, h, H, i, aO, l, aP, aQ, aR, aS int32
	_, _ = ah, an
	f = 0
	I = m.G0
	b = I - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+76))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b+72))) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b+68))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 124
	K = Fn9565(m, J, 9288609, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(n-8)))
	N = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if N == 0 {
		goto g
	}
	R = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if T != 0 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	q = Fn27163(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if q != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	u = *(*int32)(unsafe.Add(a, uint32(b)+124))
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v != 0 {
		goto l
	}
	if t != 0 {
		goto m
	}
	y = 9
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	al = *(*int32)(unsafe.Add(a, uint32(b)+116))
	am = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if am != 0 {
		goto o
	}
	z = 9069404
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	an = Fn11852(m, b+92, 0, 9262294, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
q:
	A = c + 32
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = Fn27164(m, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9443(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if e == 0 {
		goto r
	}
	if e == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+28))
	B = av
t:
	if B != 3 {
		goto c
	}
	Fn27143(m, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn11261(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	C = Fn27175(m, az, b+88)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if C != -1 {
		goto u
	}
v:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	E = Fn27163(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	F = E
w:
	Fn27143(m, F)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	G = Fn27163(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if G != 0 {
		F = G
		goto w
	}
b:
	m.G0 = b + 128
	return
a:
	return
g:
	O = *(*int32)(unsafe.Add(a, uint32(n)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
h:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = o
	g = *(*int32)(unsafe.Add(a, uint32(c)+92))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	p = U - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p == o {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if W&-1008 != 0 {
		goto d
	}
	Fn11215(m, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto i
x:
	Fn11600(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
j:
	r = q
y:
	Fn27143(m, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	s = Fn27163(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if s != 0 {
		r = s
		goto y
	}
	goto k
l:
	if t != 0 {
		goto z
	}
	w = 9
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	af = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ag != 0 {
		goto B
	}
	x = 9069404
C:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	ah = Fn11852(m, b+92, 0, 9262346, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto q
z:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ae = int32(*(*int8)(unsafe.Add(a, uint32(ad))))
	w = ae
	goto A
B:
	x = af
	goto C
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	y = ak
	goto n
o:
	z = al
	goto p
c:
	h = 0
	if e == h {
		l = h
		goto e
	}
	H = e + 132
D:
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	if i == 0 {
		l = h
		goto e
	}
	aO = int32(*(*int8)(unsafe.Add(a, uint32(i)+4)))
	if 67 != aO {
		H = i
		goto D
	}
	l = i + 5
e:
	Fn4470(m, c, h, 7, l, 0, 8979600, 1109)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn27143(m, e)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = Fn28015(m, A, 9211274)
	a = m.M
	if aR != 0 {
		goto E
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if au != 0 {
	}
	goto c
s:
	B = 7
	goto t
F:
	k = 0
	Fn4470(m, c, k, 7, k, k, 8979600, 1099)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn28015(m, A, 9211274)
	a = m.M
	if aM != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	j = C
I:
	if j <= 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9598(m, l1, aB, j)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn28045(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	D = Fn27175(m, aE, b+88)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if D != -1 {
		j = D
		goto I
	}
	goto v
G:
	Fn4332(m, c, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto H
E:
	Fn4332(m, c, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn28008(m, b, 46, I)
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
	ar = Fn11745(m, l0, t, 0)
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
	aJ = Fn11745(m, l0, A, 0)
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
	k = Fn27198(m, l1, b, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if k == 0 {
		goto A
	}
	l = Fn28022(m, k)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		goto B
	}
	w = l
C:
	ay = Fn11745(m, l0, w, 0)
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
	Fn28045(m, k)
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
	Fn8929(m, 0, 8, 9269956, e)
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
	o = Fn27198(m, l1, g, d)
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
	aW = Fn11745(m, l0, E, 0)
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
	F = Fn28022(m, o)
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
	Fn28045(m, o)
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
	aO = Fn11745(m, l0, B, 0)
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
	Fn8929(m, 0, 8, 9269956, e+16)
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
	a1 = Fn11745(m, l0, G, 0)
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
func Fn4891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	z = Fn4882(m, J, aq, K, K, l5)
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
	as = Fn4883(m, b+60, l0, l1, l2, l3, l4, l5, 1)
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
	aO = Fn4885(m, b+52)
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
	aR = Fn11852(m, l5, 4096, 8841528, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8871361
	i = 3
	goto e
q:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if au != 46 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 8871333
	i = 4
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(h))) = 8602078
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
	Y = 8871333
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
	aa = 8871361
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8740366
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
	V = 8602078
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
	R = 8602078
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
		l = 8620522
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8740355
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
	aL = Fn11852(m, l5, ae, 8564120, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	j = ae
	goto c
k:
	n = Fn9464(m)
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
	u = Fn9188(m, af)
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
	Fn4892(m, g, aY, ah)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	o = Fn9490(m, q&-8+24)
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
	aj = Fn11291(m, g+36, o, b+112)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if aj != 0 {
		goto X
	}
	a9 = Fn9235(m, u, 3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	am = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + am
	bc = Fn11852(m, l5, 0, 9276864, b+am)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn9443(m, n)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn9443(m, o)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	j = 0
	goto c
S:
	aV = Fn9499(m, 8832312)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aV
	Fn9443(m, n)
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
	bg = Fn9472(m)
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
	a7 = Fn9441(m, 112)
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
func Fn5575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	T = Fn5550(m, S)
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
	Fn8929(m, y, 2, 8839801, y)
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
	Fn9443(m, f)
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
	k = Fn9490(m, C&-8+24)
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
	ac = Fn11418(m, 8740230, 27)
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
	ai = Fn5476(m, d, 0, b+44, 9029883, 9053415, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	I = ai
r:
	ak = Fn5576(m, d, e+12)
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
	aq = Fn5451(m, d, ap, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq < 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = Fn5463(m, d, b+36)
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
	Fn8929(m, L, 2, 8596610, L)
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
	Fn28045(m, f)
	a = m.M
	goto c
k:
	B = 22814576
	j = 17
	goto l
m:
	base.MemoryCopy(m, D, B, j)
	goto n
o:
	base.MemoryCopy(m, j+D, t, o)
	goto p
q:
	F = Fn11418(m, 8820396, 22)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9015224
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	ag = Fn5476(m, d, 0, b+44, 9014823, 8877412, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	I = ag
	goto r
v:
	G = 0
	Fn8929(m, G, 8, 8553912, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	H = 1440
	goto w
x:
	O = 0
	Fn8929(m, O, 2, 8723877, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = h
	goto b
s:
	am = Fn11418(m, 8401503, 35)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto x
	}
	J = 0
	Fn8929(m, J, 2, 8402757, J)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto t
u:
	K = 0
	Fn8929(m, K, 2, 8596610, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, at)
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
	n = Fn9490(m, c&-8+24)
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
	Fn9443(m, l)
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
func Fn7203(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn11308(m, l0, d)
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
	Fn11805(m, c)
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
	Fn11805(m, c)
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
	bo = Fn7203(m, bm, bn)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	L = bo
	goto f
e:
	Fn10094(m)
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
	bh = Fn11308(m, bg, f)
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
	a3 = Fn11286(m, o)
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
	ay = Fn28009(m, q+16, e+16, U)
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
	j = Fn11292(m, l0, e, d)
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
	Fn11878(m, z, 8907198, z)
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
	Fn11651(m, b)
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
	Fn11651(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn9592(m, b)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto r
	}
a:
	return 0
R:
	Fn9486(m, n)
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
	aP = Fn11286(m, aO)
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
	Fn11651(m, c)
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
	al = Fn7203(m, bb, bc)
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
func Fn7395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = Fn12057(m, l1, 8623239)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if I == 0 {
		goto k
	}
	h = Fn9190(m, I, 8992232)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = Fn9482(m, 4096)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l0 != 3 {
		goto l
	}
	K = Fn9240(m, h, d, 4096)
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
	ao = Fn8990(m, d, L)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = Fn9240(m, h, d, 4096)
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
	aV = Fn9235(m, h, 3)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9443(m, H)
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
	Fn8929(m, 0, 2, 9006916, b)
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
	at = Fn9242(m, h)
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
	ax = Fn9249(m, h, q, 4096, b+12)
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
	al = Fn9249(m, h, d, 4096, b+12)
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
	aI = Fn9249(m, h, c, 4096, b+12)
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
	R = Fn9491(m, c, B)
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
	Fn9598(m, l2, c, C)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	t = C
	goto c
w:
	aB = Fn8990(m, c, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, _consts[24]))
	if aD == 0 {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, _consts[25]))
	U = aE
E:
	if 0 < U {
		t = f
		goto c
	}
	Fn9106(m)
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
	p = Fn9490(m, j&-8+24)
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
	Fn9598(m, l2, e, n)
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
	aK = Fn8990(m, e, g)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, _consts[24]))
	if aM == 0 {
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, _consts[25]))
	X = aN
S:
	if 0 < X {
		goto j
	}
	Fn9106(m)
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
func Fn8803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ap = *(*int32)(unsafe.Add(a, _consts[26]))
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
	K = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if K != 1 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[28]))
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
	as = *(*int32)(unsafe.Add(a, _consts[29]))
	at = *(*int32)(unsafe.Add(a, uint32(C)+556))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.T0[au].(func(*base.Module, int32, int32, int32, int32))(m, C, 2008, 9210829, as)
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
	am = *(*int32)(unsafe.Add(a, _consts[30]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[30]))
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
	aI = *(*int32)(unsafe.Add(a, _consts[29]))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+556))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m.T0[aK].(func(*base.Module, int32, int32, int32, int32))(m, R, 2008, 9210829, aI)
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
func Fn9337(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ao = Fn9407(m, l0, b, l2)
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
	aN = Fn9407(m, l0, l1, l2)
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
	Fn11804(m, U)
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
	Fn11804(m, ac)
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
	Fn11804(m, aK)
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
	aG = Fn9407(m, l0, K, l2)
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
	aA = Fn9410(m, l0, b, l2)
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
	au = Fn9407(m, l0, c, l2)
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
	ak = Fn9407(m, l0, b, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = ak
	goto b
s:
	am = Fn9407(m, l0, b, l2)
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
	Fn11805(m, l2)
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
func Fn9804(m *base.Module, l0 int32, l1 int32) {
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
	ae = Fn9565(m, ad, 8990918, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == -1 {
		goto b
	}
	ag = Fn11261(m)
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
	T = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn11809(m, b+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	x = aT
f:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = Fn11292(m, aU, x, b+8)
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
	aj = *(*int32)(unsafe.Add(a, _consts[32]))
	y = Fn9498(m, aj+2, 16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[32]))
	c = Fn9490(m, al<<2+8)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 8717750
	z = *(*int32)(unsafe.Add(a, _consts[33]))
	if z == 0 {
		e = i
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[34]))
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
	*(*int32)(unsafe.Add(a, uint32(c+e<<2))) = 8602770
	J = *(*int32)(unsafe.Add(a, _consts[31]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if K != 0 {
		goto o
	}
p:
	Fn9443(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn9443(m, y)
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
	Fn11809(m, b+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aK = Fn11292(m, aI, aJ, b+8)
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
	aB = Fn11261(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	N = *(*int32)(unsafe.Add(a, uint32(c+v<<2)))
	aD = Fn28022(m, N)
	a = m.M
	Fn9584(m, l1, N, aD, g)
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
func Fn9898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, d, e, I, h, J, K, i, L, j, k, N, v, l, n int32
	var o, w, x, y, p, z, q, O, r, A, P, Q, R, s, S, T int32
	var t, U, V, W, X, B, Y, Z, aa, ab, C, ac, ad, ae, af, ag int32
	var ah, ai, aj, D, ak, al, c, am, f, an, ao, u, g, E, ap, aq int32
	var ar, F, as, at, au, av, aw, G, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO int64
	_, _, _, _, _, _ = Y, ac, ak, as, ax, aB
	H = m.G0
	b = H - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if I != 256 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if J != 64 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if K != 6 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	L = *(*int32)(unsafe.Add(a, _consts[35]))
	j = *(*int32)(unsafe.Add(a, uint32(L)+88))
	if i == j {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+12))
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != N {
		goto b
	}
	v = 16
	l = 0
	if k == l {
		q = l
		goto h
	}
	n = i + v
	o = j + v
	w = k
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if x == y {
		goto o
	}
	q = x - y
h:
	if q == 0 {
		goto g
	}
b:
	Fn9913(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = d
p:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	switch A - 512 {
	case 0, 1, 3:
		goto i
	case 2:
		goto j
	default:
	}
	switch A - 768 {
	case 0, 2:
		goto i
	case 1:
		goto j
	default:
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if R != 256 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if S != 64 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if T != 6 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	U = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if U != 7 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(t)+16))
	W = *(*int32)(unsafe.Add(a, uint32(t+19)))
	if V^1112493127|(W^1397506370) == 0 {
		goto q
	}
c:
	X = *(*int32)(unsafe.Add(a, _consts[36]))
	B = 1
	Y = Fn9925(m, b+56, e, B, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(b) <= uint32(aa) {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, _consts[38]))
	C = 1
	ac = Fn9919(m, b+32, d, C, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn9911(m, ab, b+32, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if af == 256 {
		goto s
	}
t:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if ai == 67 {
		goto d
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aj == 8 {
		goto d
	}
	D = b + 32
	ak = Fn9866(m, D, 140, D, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
d:
	c = Fn9916(m, X)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if an != 4 {
		goto u
	}
	u = 1
	if uint32(f-768) < 3 {
		g = u
		goto e
	}
	if f == 516 {
		g = u
		goto e
	}
	if f == 550 {
		g = u
		goto e
	}
v:
	g = 0
e:
	if c == 0 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if E != 174 {
		goto w
	}
	au = 33
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av&-2 | g
	if l0 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(aw)
y:
	G = 0
	ax = Fn9866(m, G, 137, b+32, G)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
l:
	if l0 == 0 {
		goto f
	}
	switch l2 {
	case 0, 3:
		goto z
	default:
	}
f:
	m.G0 = b + 80
	return
r:
	Fn9882(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn11874(m, 64, 9045565, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11874(m, 64, 8534826, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	p = 1
	z = w - p
	if z != 0 {
		n = n + p
		o = o + p
		w = z
		goto n
	}
	q = l
	goto h
a:
	return
A:
	Fn11874(m, 64, 8676652, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto A
i:
	P = *(*int32)(unsafe.Add(a, uint32(r)+8))
	r = P
	goto p
s:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if ah == 64 {
		goto d
	}
	goto t
u:
	if uint32(f-768) < 3 {
		goto m
	}
	if f == 550 {
		goto m
	}
	if f != 516 {
		goto v
	}
m:
	Fn11874(m, 64, 8434760, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	az = Fn9866(m, l0, 30, b+56, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = g
	goto l
w:
	if E != 85 {
		goto k
	}
	ap = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq&-2 | g
	if l0 != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(ar)
C:
	F = 0
	as = Fn9866(m, F, 137, b+32, F)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto l
B:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aI
	goto C
x:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aL
	goto y
z:
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	aB = Fn9906(m, l0, 31, b+8, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn9963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, aY, aZ, U, a0, V, W, X, Y, h, Z, aa, ab, p, q int32
	var ac, a1, ad, a2, ae, r, af, s, a3, a4, e, t, ag, a5, ah, ai int32
	var aj, u, v, ak, a6, al, a7, am, w, an, x, a8, a9, g, ao, ap int32
	var ba, aq, ar, as, y, z, at, bb, au, bc, av, A, aw, B, ax, i int32
	var C, bd, be, D, bf, bg, ay, az, E, F, bh, G, bi, H, bj, aA int32
	var I, bk, aB, bl, f, bm, aC, bn, aD, aE, bo, bp, k, aF, bq, br int32
	var J, K, bs, aG, L, aH, l, n, bt, aI, bu, bv, aJ, N, aK, O int32
	var o, aL, bw, b, aM, P, Q, aN, R, aO, aP, S, bx, aQ, aR, aS int32
	var aT, by, bz, aU, bA, T, bB, bC, bD, bE, bF, bG, bH, bI, aV, aW int32
	var bJ, bK, bL, bM, bN, aX, c int32
	_ = bq
	j = m.G0
	d = j + -64
	m.G0 = d
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aY&32 != 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = *(*int32)(unsafe.Add(a, _consts[35]))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+260))
	h = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if W == h {
		goto u
	}
	e = W
	t = X
v:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+264))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if a5 == e {
		goto w
	}
	g = e
	ao = t
x:
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+84))
	ba = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if ba != g {
		goto d
	}
	aq = 16
	ar = l0 + aq
	as = ap + aq
	if ar == as {
		goto y
	}
	if g == 0 {
		goto i
	}
	y = ar
	z = as
	at = g
z:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[39]))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[39]))))
	if au == av {
		goto A
	}
	B = au - av
j:
	if B != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, _consts[20]))
	if ax == 0 {
		goto e
	}
	i = ax
B:
	C = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	if bd == 8 {
		goto C
	}
	if C != 0 {
		az = C
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if D != 0 {
		goto E
	}
F:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if ay != 0 {
		i = ay
		goto B
	}
e:
	az = 0
D:
	E = az
G:
	if E != 0 {
		f = E
		goto c
	}
	F = 0
	Fn11878(m, F, 8777673, F)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	c = F
a:
	m.G0 = d - -64
	return c
c:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	if bm&1 == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+176))
	if aC == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, _consts[40]))
	aD = *(*int32)(unsafe.Add(a, uint32(bn+aC)))
	if aD != 0 {
		goto H
	}
I:
	bo = Fn9568(m, f)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	k = bo
l:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aF == 0 {
		goto J
	}
	J = aF
K:
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(K+(bs|J)<<2)))
	if aG == -1 {
		goto L
	}
	L = aG + K
	aH = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aH == l1 {
		O = L
		goto m
	}
	l = L
	n = aH
M:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bt != J {
		goto f
	}
	if n == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aI != bu {
		goto f
	}
	bv = Fn28009(m, n+16, l1+16, aI)
	a = m.M
	if bv == 0 {
		O = l
		goto m
	}
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aJ == -1 {
		goto N
	}
	N = aJ + K
	aK = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aK != l1 {
		l = N
		n = aK
		goto M
	}
	O = N
m:
	o = O
n:
	if o == 0 {
		goto O
	}
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aM&1 != 0 {
		goto g
	}
	if aM&4 == 0 {
		goto P
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bx == l2 {
		goto g
	}
Q:
	if l3&256 != 0 {
		goto R
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aQ&4 != 0 {
		goto S
	}
	aR = 8907126
T:
	if aQ&1 != 0 {
		goto U
	}
	aS = aR
V:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aS
	aT = 0
	Fn11878(m, aT, 9031979, j+-16)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	c = aT
	goto a
d:
	aB = Fn10051(m, l0, l3)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if aB != 0 {
		f = aB
		goto c
	}
	c = 0
	goto a
t:
	aZ = *(*int32)(unsafe.Add(a, _consts[41]))
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(aZ) <= uint32(int32(uint32(U-1)>>2)) {
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[40]))
	V = *(*int32)(unsafe.Add(a, uint32(a0+U)))
	if V != 0 {
		f = V
		goto c
	}
	goto d
W:
	if l2 == 0 {
		goto X
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA != 0 {
		f = aA
		goto c
	}
	I = 0
	Fn11878(m, I, 8462893, I)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	c = I
	goto a
Y:
	if l2 != 0 {
		f = l2
		goto c
	}
	G = 0
	Fn11878(m, G, 8777521, G)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	c = G
	goto a
u:
	Z = 16
	aa = l0 + Z
	ab = Y + Z
	if aa == ab {
		goto Z
	}
	if h == 0 {
		goto o
	}
	p = aa
	q = ab
	ac = h
aa:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[39]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[39]))))
	if ad == ae {
		goto ab
	}
	s = ad - ae
p:
	if s == 0 {
		goto Y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, _consts[35]))
	e = a3
	t = a4
	goto v
Z:
	s = 0
	goto p
o:
	s = base.B2i32(uint32(h) < uint32(h)) - base.B2i32(uint32(h) < uint32(h))
	goto p
ab:
	r = 1
	af = ac - r
	if af != 0 {
		p = p + r
		q = q + r
		ac = af
		goto aa
	}
	goto o
w:
	ah = 16
	ai = l0 + ah
	aj = ag + ah
	if ai == aj {
		goto ac
	}
	if e == 0 {
		goto q
	}
	u = ai
	v = aj
	ak = e
ad:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[39]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[39]))))
	if al == am {
		goto ae
	}
	x = al - am
r:
	if x == 0 {
		goto W
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, _consts[35]))
	g = a8
	ao = a9
	goto x
ac:
	x = 0
	goto r
q:
	x = base.B2i32(uint32(e) < uint32(e)) - base.B2i32(uint32(e) < uint32(e))
	goto r
ae:
	w = 1
	an = ak - w
	if an != 0 {
		u = u + w
		v = v + w
		ak = an
		goto ad
	}
	goto q
y:
	B = 0
	goto j
i:
	B = base.B2i32(uint32(g) < uint32(g)) - base.B2i32(uint32(g) < uint32(g))
	goto j
A:
	A = 1
	aw = at - A
	if aw != 0 {
		y = y + A
		z = z + A
		at = aw
		goto z
	}
	goto i
C:
	be = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = be
	goto G
E:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bf != 1 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if bg != 0 {
		goto e
	}
	goto F
b:
	return 0
X:
	H = 0
	Fn11878(m, H, 8777321, H)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	c = H
	goto a
k:
	k = f + 132
	goto l
H:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aE != 0 {
		k = aE
		goto l
	}
	goto I
J:
	bq = Fn11774(m, l1)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = br
	goto K
L:
	o = 0
	goto n
N:
	o = 0
	goto n
O:
	if l3&256 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	aL = 0
	Fn11878(m, aL, 9032113, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	c = aL
	goto a
af:
	c = 0
	goto a
g:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bz&2 != 0 {
		goto ag
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T&2048 == 0 {
		goto h
	}
	if T&16|l3&256 != 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if bC == 2 {
		goto ah
	}
ai:
	Fn10085(m, b, l1)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if bF == 2 {
		goto aj
	}
ak:
	bH = *(*int32)(unsafe.Add(a, _consts[3]))
	if bH == 0 {
		goto h
	}
	c = 0
	goto a
P:
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P != 0 {
		goto al
	}
am:
	if l2 == 0 {
		goto an
	}
	R = l2
ao:
	aO = base.B2i32(P == R)
	if aO == 0 {
		goto ap
	}
aq:
	S = aO
s:
	if S == 0 {
		goto Q
	}
	goto g
al:
	Q = P
ar:
	if l2 == Q {
		goto as
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aN != 0 {
		Q = aN
		goto ar
	}
	goto am
as:
	S = 1
	goto s
an:
	S = 0
	goto s
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aP != 0 {
		R = aP
		goto ao
	}
	goto aq
R:
	c = 0
	goto a
S:
	aR = 8789122
	goto T
U:
	aS = 8970458
	goto V
ag:
	if l3&256 != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l0
	aU = 0
	Fn11878(m, aU, 8401122, j+-32)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
	c = aU
	goto a
at:
	c = 0
	goto a
h:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bI != 11 {
		c = b
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aV&128 != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV | 128
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bL = Fn9569(m, b, l1, bK)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bN & -129
	if bL != 0 {
		goto av
	}
	aX = b
aw:
	c = aX
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T | 16
	goto ai
aj:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bG & -17
	goto ak
au:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	aW = 0
	Fn11878(m, aW, 9032063, j+-48)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	c = aW
	goto a
av:
	aX = 0
	goto aw
}
func Fn10291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, f, U, p, y, z, V, k, n, A, B, C, D, b, q, E int32
	var W, X, Y, g, Z, F, G, aa, H, ab, ac, ad, I, ae, J, af int32
	var ag, ah, ai, aj, h, ak, al, am, an, ao, K, ap, aq, c, i, ar int32
	var L, as, at, au, av, r, aw, d, ax, o, ay, az, s, aA, aB, aC int32
	var aD, aE, N, aF, t, aG, e, u, aH, O, aI, l, aJ, v, aK, aL int32
	var w, P, aM, j, aN, Q, aO, aP, aQ, aR, aS, aT, x, aU, R, aV int32
	var S, aW, aX, aY int32
	T = m.G0
	f = T - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + U
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if y == 12 {
		goto k
	}
	k = p
	n = y
l:
	A = n & 255
	if A == 7 {
		goto m
	}
	if A == 10 {
		goto n
	}
	b = k
	q = n
o:
	E = q & 255
	if E != 8 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aa == F {
		goto q
	}
	H = 0
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, g, G+H, ab, l1, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	I = ad - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto b
	}
	Fn11600(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if aU == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aV - 1
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if S != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn11804(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
f:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return aY + 56
k:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	k = z
	n = V
	goto l
d:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aR == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aS)+8)) = 1
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ar) < 2 {
		goto s
	}
	L = Fn11286(m, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if at&64 != 0 {
		r = L
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = au - 1
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	r = av
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10295(m, r, aw, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ay == 0 {
		e = d
		goto h
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if az == 10 {
		goto t
	}
	t = d
u:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aG
	e = t
h:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if O&65280 == 0 {
		l = e
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aI + 1
	l = e
i:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aJ == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aL
	P = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if P&65280 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = aN - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q == 0 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aP&-1008 != 0 {
		goto b
	}
	Fn11215(m, j)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
m:
	c = k
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		c = C
		goto c
	}
	b = C
	q = D
	goto o
w:
	if uint32(q&255) <= 2 {
		goto x
	}
	Fn10294(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
p:
	if E != 6 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, W, X, l1, l0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto b
	}
a:
	return 0
q:
	H = 16
	goto r
x:
	if n&255 != 10 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	af = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if af == 0 {
		goto e
	}
	ag = Fn10102(m, J)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai&6 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aj)+8)) = 0
	goto b
e:
	h = Fn11261(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if al != 2 {
		c = b
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = am + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	K = ao - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		c = b
		goto c
	}
	Fn11322(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
s:
	r = i
	goto g
t:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aA != 0 {
		goto y
	}
	N = s + 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aF == 0 {
		e = N
		goto h
	}
	t = N
	goto u
y:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aD = Fn10107(m, d, o, 1, int32(uint32(aC)>>31), f+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	l = aD
	goto i
v:
	Fn11804(m, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, S, j, T, d, b, l, U, r, V, W, s, X, Y, t, Z int32
	var u, aa, v, ab, ac, w, g, ad, ae, x, af, y, z, ag, A, ah int32
	var B, h, ai, C, o, aj, D, ak, E, al, am, F, an, ao, k, ap int32
	var aq, ar, as, c, e, G, at, au, av, H, aw, I, ax, ay, J, az int32
	var K, i, aA, L, p, aB, N, aC, aD, aE, O, aF, aG, P, aH, aI int32
	var q, aJ, Q, aK, R, aL, aM, aN, f int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if T == 6 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ao == 6 {
		goto h
	}
	ar = Fn11655(m, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = ar
d:
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if G == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = az + G
	i = Fn9490(m, K&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	L = i + 16
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto j
	}
k:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = aB + 1
	if N != 0 {
		goto l
	}
m:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = l0 + aE
	*(*int32)(unsafe.Add(a, uint32(O))) = i
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aC&aD&512 | 22
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aF&64 != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aG - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto c
	}
n:
	Fn9443(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
c:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if aJ == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aK - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
e:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aN
b:
	return f + 28
g:
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = u & aa & 512
	if u&64 != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab != 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = ac + l
	g = Fn9495(m, b, 1, w, 24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = w
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	x = ae & -513
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = af + 1
	if y != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x | v
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ag
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	f = l1
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + U
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V&64 != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
	s = 262
s:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = s
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if X&64 != 0 {
		f = l1
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	t = Y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		f = l1
		goto b
	}
	Fn9443(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = l1
	goto b
r:
	s = 6
	goto s
a:
	return 0
f:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = ah + l
	h = Fn9490(m, B&-8+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	C = h + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 0 {
		goto t
	}
u:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = aj + 1
	if D != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v | 22
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = l0 + ak
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 262
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if al&64 != 0 {
		f = l1
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	F = am - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		f = l1
		goto b
	}
	Fn9443(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = l1
	goto b
p:
	z = 16
	base.MemoryCopy(m, g+l+z, d+z, y)
	goto q
t:
	base.MemoryCopy(m, C, b+16, o)
	goto u
v:
	base.MemoryCopy(m, C+o, d+16, D)
	goto w
h:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ap&64 != 0 {
		c = k
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aq + 1
	c = k
	goto d
i:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if at != 0 {
		goto x
	}
y:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + av
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw&64 != 0 {
		goto z
	}
	I = 262
A:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = I
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ax&64 != 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	J = ay - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J == 0 {
		goto n
	}
	goto c
x:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
	goto y
z:
	I = 6
	goto A
j:
	base.MemoryCopy(m, L, c+16, p)
	goto k
l:
	base.MemoryCopy(m, L+p, e+16, N)
	goto m
}
func Fn10547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ab, g, E, d, s, ac, F, ad, n, ae, af, ag, ah, t, G, ai int32
	var o, aj, H, ak, b, al, e, I, h, u, q, am, v, w, k, J int32
	var x, K, y, L, z, N, O, P, A, an, Q, B, R, S, r, ao int32
	var i, ap, aq, ar, as, p, C, at, au, av, aw, ax, T, ay, az, aA int32
	var aB, aC, aD, j, aE, aF, U, aG, aH, aI, aJ, aK, l, aL, aM, aN int32
	var aO, aP, aQ, V, aR, W, aS, aT, f, X, aU, aV, aW, aX, aY, Y int32
	var aZ int64
	var c, Z, D, aa float64
	_, _ = aN, aW
	ab = m.G0
	g = ab - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + E
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ac&1 != 0 {
		goto i
	}
	if s != 0 {
		goto j
	}
	Fn10105(m, E, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	t = 25638056
	G = ah
k:
	if G&255 == 10 {
		goto l
	}
	o = t
m:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aj == 0 {
		b = o
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
	b = o
f:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + al
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if I != 6 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	u = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < u {
		l = h
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if u <= 47 {
		goto p
	}
q:
	v = h + 16
	w = g + 12
	k = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	x = base.B2i32(J == 45)
	K = v + x
	y = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(y == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		i = k
		goto d
	}
	L = q - x
	if 10 < L {
		i = k
		goto d
	}
	if base.B2i32(L == 10)&base.B2i32(51 <= y) != 0 {
		i = k
		goto d
	}
	z = y - 48
	*(*int32)(unsafe.Add(a, uint32(w))) = z
	if J == 45 {
		goto r
	}
	N = 1
s:
	if q != N {
		goto t
	}
	r = z
u:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ao == 45 {
		goto v
	}
	if r < 0 {
		i = k
		goto d
	}
w:
	i = 1
d:
	if i == 0 {
		l = h
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	X = ap
x:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+aU)))
	aW = Fn11310(m, aV, X, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
e:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = aY + 28
y:
	m.G0 = g + 16
	return Y
i:
	switch s {
	case 0:
		goto z
	default:
	case 10:
		goto A
	}
B:
	n = Fn9465(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	aZ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aZ
	b = d
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto B
A:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
	b = d
	goto f
a:
	return 0
j:
	t = d
	G = s
	goto k
l:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	o = ai + 8
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	X = f
	goto x
C:
	Fn10548(m, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aQ == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aR - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto e
c:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+aL)))
	aN = Fn11293(m, aM, l, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto e
D:
	Fn10101(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[4]))
	l = aK
	goto c
E:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	Fn11872(m, 2, 9243495, g)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	f = aI
	goto b
F:
	f = 1
	goto b
G:
	f = 0
	goto b
H:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto I
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto J
	}
	j = base.I32_trunc_sat_f64_s(c)
g:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		f = j
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		f = j
		goto b
	}
	if base.F64_eq(c, base.F64_convert_i32_s(j)) != 0 {
		f = j
		goto b
	}
	Fn11652(m, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = j
	goto b
K:
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C&65280 != 0 {
		goto L
	}
M:
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	if aw != 0 {
		goto N
	}
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	l = aB
	goto c
O:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	e = ar + 8
	goto n
P:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	f = aq
	goto b
o:
	switch I {
	case 0:
		goto D
	case 1:
		goto K
	case 2:
		goto G
	case 3:
		goto F
	case 4:
		goto P
	case 5:
		goto H
	default:
		goto C
	case 9:
		goto E
	case 10:
		goto O
	}
p:
	if u != 45 {
		l = h
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((am-58)&255) < 246 {
		l = h
		goto c
	}
	goto q
r:
	N = 2
	goto s
t:
	O = x ^ -1 + q
	P = z
	A = K + 1
Q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Q = (an - 48) & 255
	if 9 < uint32(Q) {
		i = k
		goto d
	}
	B = P*10 + Q
	*(*int32)(unsafe.Add(a, uint32(w))) = B
	R = 1
	S = O - R
	if S != 0 {
		O = S
		P = B
		A = A + R
		goto Q
	}
	r = B
	goto u
v:
	if r-1 < 0 {
		i = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0 - r
	goto w
L:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
	goto M
N:
	if C&65280 == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	T = ax - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	if T != 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = aA
	goto y
I:
	Fn11653(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = 0
	goto g
J:
	Fn11653(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Z = float64(4.294967296e+09)
	D = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Z)), c)
	if base.F64_lt(D, float64(0)) != 0 {
		goto R
	}
	aa = D
S:
	j = base.I32_trunc_sat_f64_u(aa)
	goto g
R:
	aa = base.F64_add(base.F64_ceil(D), Z)
	goto S
}
func Fn10561(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn11286(m, h)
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
	az = Fn11319(m, c, ay)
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
	Fn11804(m, a4)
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
	Fn11804(m, a9)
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
	aZ = Fn11319(m, c, af)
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
	Fn10560(m, e)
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
	Fn11872(m, 2, 9243495, d)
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
	aM = Fn11316(m, c, l)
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
	Fn11652(m, b)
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
	Fn11322(m, c)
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
	Fn11653(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	k = 0
	goto l
L:
	Fn11653(m, b)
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
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
Q:
	ab = 0
	Fn11878(m, ab, 8508176, ab)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
R:
	ad = 0
	Fn11878(m, ad, 8840908, ad)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10562(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = Fn11286(m, h)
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
	aw = Fn11319(m, b, av)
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
	Fn11804(m, a8)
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
	a3 = Fn11319(m, b, ad)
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
	Fn10560(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
d:
	aS = Fn11316(m, b, l)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
F:
	Fn10101(m, l0)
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
	Fn11872(m, 2, 9243495, d)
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
	aK = Fn11316(m, b, aJ)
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
	Fn11652(m, c)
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
	Fn11322(m, b)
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
	Fn11653(m, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	k = 0
	goto k
O:
	Fn11653(m, c)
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
	Fn10101(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Z = 25638056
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
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
U:
	aa = 0
	Fn11878(m, aa, 8508176, aa)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
V:
	ab = 0
	Fn11878(m, ab, 8840908, ab)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, e, au, l, av, aw, n, ax, ay, az, o, aA, O, aB, P, aC int32
	var aD, aE, aF, b, d, aG, aH, aI, aJ, aK, g, Q, aL, aM, p, q int32
	var aN, R, r, S, h, i, aO, T, aP, aQ, U, s, V, t, f, aR int32
	var u, v, aS, W, w, x, y, X, Y, Z, z, aa, A, B, aT, aU int32
	var aV, ab, aW, aX, aY, aZ, a0, j, a1, a2, C, D, a3, ac, E, F int32
	var G, ad, ae, af, H, ag, I, J, a4, ah, a5, a6, c, a7, a8, K int32
	var a9, ai, ba, aj, bb, bc, bd, be, ak, bf, al, am, an, bg, L, ao int32
	var bh, k, bi, ap, bj, bk, aq, ar, bl, bm, bn, bo, as, bp, bq, N int32
	var br int64
	_, _ = aI, aL
	at = m.G0
	e = at - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if av == 6 {
		goto q
	}
	n = Fn11650(m, l)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if n != 0 {
		b = n
		d = n
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ay&8 != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if aA == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	P = aB - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aE)+8)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = aF
j:
	m.G0 = e + 32
	return N
i:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aG&10 != 0 {
		goto r
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if aH&16 == 0 {
		goto s
	}
t:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = aK
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == 0 {
		goto v
	}
	p = Q
w:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(q+(aN|p)<<2)))
	if R == -1 {
		goto x
	}
	r = R + q
	S = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if S == b {
		t = r
		goto k
	}
	h = r
	i = S
y:
	aO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aO != p {
		goto e
	}
	if i == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T != aP {
		goto e
	}
	aQ = Fn28009(m, i+16, b+16, T)
	a = m.M
	if aQ == 0 {
		t = h
		goto k
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if U == -1 {
		goto z
	}
	s = U + q
	V = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if V != b {
		h = s
		i = V
		goto y
	}
	t = s
k:
	f = t
l:
	if f == 0 {
		goto A
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a0 != 12 {
		c = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if a1 != 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[35]))
	C = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	if b == C {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if D == a3 {
		goto B
	}
C:
	J = 25638056
	switch l2 - 1 {
	case 0:
		goto D
	default:
	case 2, 4:
		c = J
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = b
	if a4&2 != 0 {
		goto E
	}
	ah = 9357320
F:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	Fn11872(m, 2, 9033872, e+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if l2 != 2 {
		c = J
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	if a6 != 0 {
		c = J
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
m:
	c = j
b:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if a7&8 != 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = l0 + a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+9)))
	if a9 == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	ba = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = ba - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	if aj != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	Fn11804(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
f:
	if d == 0 {
		goto g
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bd&64 != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = be - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto g
	}
	Fn9443(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
g:
	switch l2 {
	case 0, 3:
		goto G
	default:
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bj))) = c
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = bk
	ar = 12
H:
	*(*int32)(unsafe.Add(a, uint32(l0+aq)+8)) = ar
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = bl + 28
	goto j
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	b = aw
	d = 0
	goto i
a:
	return 0
c:
	Fn11185(m, l2, l1, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if bn&64 != 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	as = bo - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto h
	}
	Fn9443(m, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
h:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = bq + 28
	goto j
r:
	g = 25638224
	goto u
s:
	aI = Fn10057(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto t
v:
	aL = Fn11774(m, b)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = aM
	goto w
x:
	f = 0
	goto l
z:
	f = 0
	goto l
A:
	aR = *(*int32)(unsafe.Add(a, _consts[35]))
	u = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	if b == u {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == aS {
		goto I
	}
J:
	B = 25638056
	switch l2 - 1 {
	case 0:
		goto K
	default:
	case 2, 4:
		c = B
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	if aV&2 != 0 {
		goto L
	}
	ab = 9357320
M:
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	Fn11872(m, 2, 9033872, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if l2 != 2 {
		c = B
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[3]))
	if aX != 0 {
		c = B
		goto b
	}
	aY = Fn11293(m, g, b, 25638056)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = aY
	goto b
I:
	W = 16
	w = 0
	if v == w {
		A = w
		goto n
	}
	x = b + W
	y = u + W
	X = v
N:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if Y == Z {
		goto O
	}
	A = Y - Z
n:
	if A == 0 {
		goto c
	}
	goto J
O:
	z = 1
	aa = X - z
	if aa != 0 {
		x = x + z
		y = y + z
		X = aa
		goto N
	}
	A = w
	goto n
K:
	aT = Fn11292(m, g, b, 25638056)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = aT
	goto b
L:
	ab = 9293730
	goto M
B:
	ac = 16
	E = 0
	if D == E {
		I = E
		goto o
	}
	F = b + ac
	G = C + ac
	ad = D
P:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ae == af {
		goto Q
	}
	I = ae - af
o:
	if I == 0 {
		goto c
	}
	goto C
Q:
	H = 1
	ag = ad - H
	if ag != 0 {
		F = F + H
		G = G + H
		ad = ag
		goto P
	}
	I = E
	goto o
D:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	goto m
E:
	ah = 9293730
	goto F
G:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al&65280 == 0 {
		k = c
		goto p
	}
	if al&255 == 10 {
		goto R
	}
	L = c
S:
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bh + 1
	k = L
p:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0+ap))) = br
	aq = ap
	ar = bi
	goto H
R:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = am + 8
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(am)+17)))
	if bg == 0 {
		k = an
		goto p
	}
	L = an
	goto S
}
func Fn10585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn11650(m, i)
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
	aJ = Fn28009(m, k+16, b+16, Q)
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
	aZ = *(*int32)(unsafe.Add(a, _consts[35]))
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
	I = 25638056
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
	ah = 9357320
G:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	Fn11872(m, 2, 9033872, e+16)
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
	Fn9443(m, d)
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
	Fn10099(m, l0)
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
	Fn11185(m, l2, l1, l0)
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
	Fn9443(m, d)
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
	h = 25638224
	goto v
t:
	aB = Fn10057(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto u
w:
	aE = Fn11774(m, b)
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
	aK = *(*int32)(unsafe.Add(a, _consts[35]))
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
		c = 25638056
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
	Y = 9357320
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	Fn11872(m, 2, 9033872, e)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Z = 25638056
	if l2 != 2 {
		g = Z
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	if aS != 0 {
		g = Z
		goto m
	}
	aT = Fn11293(m, h, b, 25638056)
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
	Fn9443(m, b)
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
	aM = Fn11292(m, h, b, 25638056)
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
	Y = 9293730
	goto P
Q:
	Fn28045(m, b)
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
	ah = 9293730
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
func Fn10621(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11804(m, F)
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
	Fn10322(m, k, r, l1, l0)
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
	aI = Fn28009(m, n+16, i+16, Y)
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
	Fn10071(m, c, 8405036)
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
	Fn10104(m, b, f, c, S)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	goto a
z:
	Q = *(*int32)(unsafe.Add(a, _consts[43]))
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
	av = Fn11551(m, au, u)
	a = m.M
	v = av
l:
	if v != 0 {
		goto k
	}
	goto A
E:
	aq = Fn10033(m)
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
	Fn10069(m, c)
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
	U = Fn11286(m, g)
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
	Fn10104(m, b, D, E, ac)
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
	Fn9486(m, p)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, Q, aH, b, R, aI, d, l, S, aJ, aK, aL, aM, T, h, aN int32
	var U, aO, aP, z, aQ, V, A, aR, B, C, W, X, aS, Y, Z, c int32
	var n, D, aT, aa, E, ab, ac, i, aU, aV, aW, aX, aY, aZ, o, a0 int32
	var a1, ad, a2, ae, af, a3, ag, a4, e, a5, p, a6, ah, a7, F, G int32
	var ai, aj, ak, q, al, r, am, an, s, a8, a9, ao, ba, ap, aq, bb int32
	var ar, bc, f, bd, t, be, as, bf, H, I, at, au, av, u, aw, v int32
	var ax, J, j, bg, bh, bi, ay, k, K, bj, bk, L, bl, bm, az, aA int32
	var g, bn, w, bo, aB, bp, N, O, aC, aD, aE, x, aF, y, aG, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD int64
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + aH
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if R == 10 {
		goto q
	}
	d = b
r:
	l = Q - 12
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if int32(uint32(S)>>(uint(R)%32))&1 != 0 {
		goto s
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aJ == 0 {
		goto t
	}
	if b == d {
		Y = d
		Z = S
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(P)+5)))
	if aN&16 == 0 {
		goto u
	}
	C = d
	W = h
v:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if int32(uint32(X)>>(uint(aS)%32))&1 == 0 {
		c = C
		n = X
		D = W
		goto k
	}
	return l1 + 28
q:
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	d = aI + 8
	goto r
s:
	return l1 + 28
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if n&29360128 == 0 {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aT != 8 {
		goto c
	}
	aa = Q - 16
	if n&4194304 != 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(aa)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if a8&32 != 0 {
		goto x
	}
	ar = Fn10051(m, s, 388)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if ar == 0 {
		goto c
	}
	f = ar
l:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if t == f {
		goto b
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if be&1 != 0 {
		goto y
	}
	av = t
z:
	u = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aw = base.B2i32(u == f)
	if u == f {
		v = aw
		goto d
	}
	if u != 0 {
		av = u
		goto z
	}
	v = aw
d:
	ax = v
A:
	if ax != 0 {
		goto b
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if J&4096 != 0 {
		goto B
	}
C:
	if J&32768 == 0 {
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bi != 8 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, _consts[20]))
	if ay == 0 {
		goto f
	}
	k = ay
D:
	K = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+24)))
	if bj == 8 {
		goto E
	}
	if K != 0 {
		aA = K
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if L != 0 {
		goto G
	}
H:
	az = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if az != 0 {
		k = az
		goto D
	}
f:
	aA = 0
F:
	g = aA
I:
	if g == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if w == g {
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bo&1 != 0 {
		goto J
	}
	aE = w
K:
	x = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = base.B2i32(x == g)
	if x == g {
		y = aF
		goto g
	}
	if x != 0 {
		aE = x
		goto K
	}
	y = aF
g:
	aG = y
L:
	if aG != 0 {
		goto b
	}
e:
	if D != 0 {
		goto M
	}
m:
	br = *(*int32)(unsafe.Add(a, _consts[20]))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bu = Fn10064(m, J, c, int32(uint32(bt)>>31), 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto b
	}
n:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn10078(m, bA, c)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	return bC
j:
	c = Y
	n = Z
	D = 0
	goto k
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, _consts[3]))
	if aL != 0 {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T&2 == 0 {
		goto O
	}
	return l1 + 28
a:
	return 0
N:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aM
O:
	Y = 25638056
	Z = T
	goto j
u:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if U == 1 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = U - 1
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = 0
	if V&65280 == A {
		B = A
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aR + 1
	B = A
o:
	C = b
	W = B
	goto v
P:
	bD = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	Fn9486(m, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	B = 0
	goto o
b:
	return l1 + 28
Q:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	by = Fn10076(m, E, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto n
	}
	goto b
w:
	E = *(*int32)(unsafe.Add(a, uint32(aa)))
	if n&524288 != 0 {
		goto Q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if ab == 0 {
		goto c
	}
	ac = E + 4
	i = ac
R:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	if aU&8 != 0 {
		goto S
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if a0&32 != 0 {
		goto T
	}
	ag = Fn10051(m, o, 388)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if ag == 0 {
		goto h
	}
	e = ag
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if p == e {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a6&1 != 0 {
		goto U
	}
	ak = p
V:
	q = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = base.B2i32(q == e)
	if q == e {
		r = al
		goto i
	}
	if q != 0 {
		ak = q
		goto V
	}
	r = al
i:
	am = r
W:
	if am != 0 {
		goto b
	}
h:
	an = i + 8
	if uint32(an) < uint32(ac+ab<<3) {
		i = an
		goto R
	}
	goto c
S:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aY = Fn10076(m, aV, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto h
	}
	goto b
T:
	a1 = *(*int32)(unsafe.Add(a, _consts[41]))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(int32(uint32(ad-1)>>2)) < uint32(a1) {
		goto X
	}
Y:
	af = Fn10043(m, o, 0, 128)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if af != 0 {
		e = af
		goto p
	}
	goto h
X:
	a2 = *(*int32)(unsafe.Add(a, _consts[40]))
	ae = *(*int32)(unsafe.Add(a, uint32(a2+ad)))
	if ae != 0 {
		e = ae
		goto p
	}
	goto Y
U:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if ah == 0 {
		goto Z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+288))
	F = a7
	G = ah - 1
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = base.B2i32(ai == e)
	if ai == e {
		r = aj
		goto i
	}
	if G != 0 {
		F = F + 4
		G = G - 1
		goto aa
	}
	r = aj
	goto i
Z:
	am = 0
	goto W
x:
	a9 = *(*int32)(unsafe.Add(a, _consts[41]))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(int32(uint32(ao-1)>>2)) < uint32(a9) {
		goto ab
	}
ac:
	aq = Fn10043(m, s, 0, 128)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if aq != 0 {
		f = aq
		goto l
	}
	goto c
ab:
	ba = *(*int32)(unsafe.Add(a, _consts[40]))
	ap = *(*int32)(unsafe.Add(a, uint32(ba+ao)))
	if ap != 0 {
		f = ap
		goto l
	}
	goto ac
y:
	as = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if as == 0 {
		goto ad
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)+288))
	H = bf
	I = as - 1
ae:
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	au = base.B2i32(at == f)
	if at == f {
		v = au
		goto d
	}
	if I != 0 {
		H = H + 4
		I = I - 1
		goto ae
	}
	v = au
	goto d
ad:
	ax = 0
	goto A
B:
	j = 0
	bg = Fn9632(m, c, j, j, j, j, j)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto b
	}
	goto C
E:
	bk = *(*int32)(unsafe.Add(a, uint32(K)+16))
	g = bk
	goto I
G:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bl != 1 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bm != 0 {
		goto f
	}
	goto H
J:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+272))
	if aB == 0 {
		goto af
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)+288))
	N = bp
	O = aB - 1
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = base.B2i32(aC == g)
	if aC == g {
		y = aD
		goto g
	}
	if O != 0 {
		N = N + 4
		O = O - 1
		goto ag
	}
	y = aD
	goto g
af:
	aG = 0
	goto L
M:
	bq = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if bq != 0 {
		goto n
	}
	goto m
	goto m
}
func Fn11354(m *base.Module) {
	a := m.M
	var l, b, d, f, n, g, h, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, i, D, E, F, e, G, H, I, J, K int32
	var L, N, j, O, k, P, Q, R, c int32
	_, _, _, _, _ = p, u, B, E, J
	l = m.G0
	b = l - 16
	m.G0 = b
	d = 0
c:
	f = Fn11489(m, b, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = f - 392
	switch g {
	case 0, 1:
		c = d
		goto b
	case 2, 3, 4, 6:
		goto e
	case 5:
		goto f
	case 7:
		goto g
	default:
	}
	if f == 0 {
		goto h
	}
e:
	e = 0
	G = *(*int32)(unsafe.Add(a, _consts[44]))
	H = *(*int32)(unsafe.Add(a, _consts[45]))
	I = *(*int32)(unsafe.Add(a, _consts[46]))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if uint32(g) < 6 {
		c = e
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if L != 6 {
		c = e
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if N == 0 {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	k = O - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		c = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = e
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = c
	goto c
h:
	Fn9985(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = b + 16
	return
g:
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	s = *(*int32)(unsafe.Add(a, _consts[45]))
	t = *(*int32)(unsafe.Add(a, _consts[46]))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, r, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn11489(m, b, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 397 {
		goto i
	}
d:
	i = 1
	D = *(*int32)(unsafe.Add(a, _consts[46]))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, 9356698, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = i
	goto c
f:
	h = 1
	if d != 0 {
		c = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[46]))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 9300121, 1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = h
		goto b
	}
a:
	return
i:
	y = *(*int32)(unsafe.Add(a, _consts[44]))
	z = *(*int32)(unsafe.Add(a, _consts[45]))
	A = *(*int32)(unsafe.Add(a, _consts[46]))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, B, b, e, r, C, D, j, E, F, G, h, o, H, I, p int32
	var J, K, L, k, N, O, f, P, Q, R, S, T, s, U, g, t int32
	var l, V, u, W, X, Y, Z, aa, v, ab, ac, w, ad, ae, af, ag int32
	var ah, ai, aj, ak, x, y, al, am, c int32
	var d, z, q, A, i float64
	n = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	e = l0
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if r != 10 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = x + 8
	al = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if al != 4 {
		e = y
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	c = am
a:
	m.G0 = b + 80
	return c
m:
	c = 1
	goto a
n:
	c = 0
	goto a
o:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	switch r - 3 {
	case 0:
		goto m
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4, 6:
	case 5:
		goto r
	default:
		goto n
	}
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ak)
	c = 0
	goto a
r:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	af = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, w, b+56, 4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != -1 {
		goto s
	}
e:
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ai)
	c = 0
	goto a
q:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(h)
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	H = int32(*(*int8)(unsafe.Add(a, uint32(o)+16)))
	if H <= 57 {
		goto t
	}
u:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(K)
	c = h
	goto a
p:
	d = *(*float64)(unsafe.Add(a, uint32(e)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(d)<<1) {
		goto v
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto w
	}
	j = base.I32_trunc_sat_f64_s(d)
f:
	if base.F64_lt(d, float64(-2.147483648e+09)) != 0 {
		goto d
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto d
	}
	if base.F64_eq(d, base.F64_convert_i32_s(j)) != 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Fn11872(m, 8192, 8673193, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
d:
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if F == 0 {
		c = j
		goto a
	}
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(G)
	c = j
	goto a
v:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	Fn11872(m, 2, 8917299, b+16)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		j = 0
		goto f
	}
b:
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = d
	Fn11872(m, 2, 8917299, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	z = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(q, float64(0)) != 0 {
		goto x
	}
	A = q
y:
	j = base.I32_trunc_sat_f64_u(A)
	goto f
x:
	A = base.F64_add(base.F64_ceil(q), z)
	goto y
z:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	if L != 1 {
		g = n
		goto g
	}
	if p == 4 {
		f = n
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if N&64 != 0 {
		f = k
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
	f = k
h:
	Fn11872(m, 2, 8919432, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	if Q == 0 {
		g = f
		goto g
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(R)
	if f == 0 {
		c = h
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if S&64 != 0 {
		c = h
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	s = T - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		c = h
		goto a
	}
	Fn9443(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	c = h
	goto a
t:
	I = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = Fn11638(m, o+16, I, b+76, b+56, 1, 0, b+75)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if p != 0 {
		goto z
	}
	goto u
g:
	if p == 4 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+56))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		l = 0
		goto i
	}
	if base.F64_gt(i, float64(0)) != 0 {
		goto A
	}
	t = -2147483648
B:
	if base.F64_lt(i, float64(-2.147483648e+09))|base.F64_gt(i, float64(2.147483647e+09)) != 0 {
		l = t
		goto i
	}
	l = base.I32_trunc_sat_f64_s(i)
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	if base.F64_eq(i, base.F64_convert_i32_s(l)) != 0 {
		goto j
	}
	if g != 0 {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	u = V
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	Fn11872(m, 8192, 8673252, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	if X == 0 {
		goto j
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(Y)
j:
	if g == 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if Z&64 != 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto c
	}
	Fn9443(m, g)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = ac
	goto a
A:
	t = 2147483647
	goto B
C:
	u = g
	goto D
E:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = aj
	goto a
s:
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	if ah == 0 {
		goto E
	}
	goto e
	goto e
}
func Fn11987(m *base.Module) int32 {
	a := m.M
	var ar, bq, p, br, bs, bt, bu, bv, as, at, i, bw, bx, by, bz, bA int32
	var au, av, x, y, aw, P, bB, Q, ax, R, S, bC, ay, bD, az, q int32
	var aA, z, r, s, bE, A, bF, bG, aB, bH, aC, bI, aD, bJ, bK, bL int32
	var T, aE, bM, U, d, bN, c, bO, aF, bP, aG, B, V, aH, aI, bQ int32
	var W, aJ, bR, aK, bS, C, bT, aL, bU, aM, aN, bV, bW, j, bX, e int32
	var bY, aO, D, X, aP, aQ, bZ, Y, aR, b0, aS, b1, E, b2, aT, b3 int32
	var aU, aV, b4, b5, t, b, f, aW, b6, aX, aY, b7, Z, F, b8, b9 int32
	var aZ, ca, a0, cb, aa, a1, cc, ab, a2, cd, ce, cf, cg, a3, a4, k int32
	var ch, ci, cj, ck, cl, a5, a6, G, H, a7, ac, cm, ad, a8, ae, af int32
	var cn, a9, co, ba, u, bb, l, ag, cp, g, cq, bc, cr, ah, cs, bd int32
	var ct, cu, cv, cw, cx, h, cy, cz, cA, I, cB, cC, n, v, ai, cD int32
	var aj, J, ak, be, bf, al, o, am, w, bg, an, bh, bi, K, L, bj int32
	var bk, cE, bl, bm, bn, cF, ao, N, cG, cH, cI, cJ, ap, bo, cK, aq int32
	var cL, cM, cN, cO, cP, cQ, cR, O int32
	var cS float64
	var bp, cT, cU int64
	_ = cD
	ar = 0
	bq = m.G0
	p = bq - 16
	m.G0 = p
	br = *(*int32)(unsafe.Add(a, _consts[47]))
	if br == ar {
		goto p
	}
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bs == 0 {
		goto k
	}
	bt = Fn11959(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt != 0 {
		goto q
	}
	x = 9112113
	y = 0
	Fn27800(m)
	a = m.M
	aw = Fn28014(m, x, 61)
	a = m.M
	if x == aw {
		goto r
	}
	P = aw - x
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[49]))))
	if bB != 0 {
		q = y
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[50]))
	if Q == 0 {
		q = y
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ax == 0 {
		q = y
		goto c
	}
	R = ax
	S = Q + 4
s:
	bC = Fn28025(m, x, R, P)
	a = m.M
	if bC == 0 {
		goto t
	}
u:
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if az != 0 {
		R = az
		S = S + 4
		goto s
	}
	q = y
c:
	aA = q
v:
	z = aA
w:
	if z == 0 {
		goto k
	}
	r = Fn28022(m, z)
	a = m.M
	s = Fn9500(m, z, r)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if r != 0 {
		goto x
	}
y:
	if r == 0 {
		goto d
	}
	if s == 0 {
		goto d
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if bH&1 == 0 {
		goto d
	}
	aC = Fn11258(m, 25636068, s, r)
	a = m.M
	if aC == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = 4
	Fn9040(m, bI, aD, aD)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
d:
	Fn9443(m, s)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
k:
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if bL == 0 {
		goto z
	}
A:
	U = *(*int32)(unsafe.Add(a, _consts[47]))
	d = Fn28022(m, U)
	a = m.M
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+U))))
	if bN != 47 {
		goto B
	}
	e = Fn9500(m, U, d)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aO = 0
	if d == aO {
		goto C
	}
	D = e + d
	X = aO
D:
	aP = X + (D - 1)
	if uint32(aP) < uint32(e) {
		goto E
	}
	aQ = X - 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bZ == 47 {
		X = aQ
		goto D
	}
	Y = aQ
F:
	aR = Y + (D - 1)
	if uint32(aR) < uint32(e) {
		goto G
	}
	aS = Y - 1
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if b1 != 47 {
		Y = aS
		goto F
	}
	E = aS
H:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(E+D))))
	if b2 != 47 {
		goto I
	}
	aT = E - 1
	if uint32(e) <= uint32(D+aT) {
		E = aT
		goto H
	}
	b3 = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(b3)
	t = 1
e:
	b = e
	f = t
J:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(aW)
	if 4096 < uint32(f) {
		goto b
	}
	if f == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if b6&1 == 0 {
		goto b
	}
	aX = 47
	aY = Fn28014(m, b+1, aX)
	a = m.M
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if b7 == aX {
		goto K
	}
	Z = 0
L:
	if Z == 0 {
		goto b
	}
	F = Z
M:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(b8)
	b9 = Fn28022(m, b)
	a = m.M
	aZ = Fn11258(m, 25636068, b, b9)
	a = m.M
	if aZ != 0 {
		goto N
	}
O:
	aa = 47
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aa)
	a1 = Fn28014(m, F+1, aa)
	a = m.M
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cc == aa {
		goto P
	}
	ab = 0
Q:
	if ab != 0 {
		F = ab
		goto M
	}
b:
	a2 = *(*int32)(unsafe.Add(a, _consts[52]))
	if a2 == 0 {
		goto f
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cd == 0 {
		goto f
	}
	ce = Fn11959(m)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto R
	}
	G = 9023602
	H = 0
	Fn27800(m)
	a = m.M
	a7 = Fn28014(m, G, 61)
	a = m.M
	if G == a7 {
		goto S
	}
	ac = a7 - G
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[53]))))
	if cm != 0 {
		u = H
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[50]))
	if ad == 0 {
		u = H
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if a8 == 0 {
		u = H
		goto g
	}
	ae = a8
	af = ad + 4
T:
	cn = Fn28025(m, G, ae, ac)
	a = m.M
	if cn == 0 {
		goto U
	}
V:
	ba = *(*int32)(unsafe.Add(a, uint32(af)))
	if ba != 0 {
		ae = ba
		af = af + 4
		goto T
	}
	u = H
g:
	bb = u
W:
	l = bb
X:
	if l == 0 {
		goto f
	}
	ag = Fn28022(m, l)
	a = m.M
	if ag != 0 {
		goto Y
	}
	g = 0
Z:
	cS = Fn9109(m)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bp = base.I64_trunc_sat_f64_s(cS)
	bc = Fn11258(m, 25665748, b, f)
	a = m.M
	if bc != 0 {
		goto aa
	}
	ah = Fn9441(m, 16)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(ah))) = 0
	bd = Fn9441(m, 44)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bd
	Fn11260(m, bd, 8, 7154, 1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	cv = Fn11300(m, 25665748, b, f, p)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cv)))
	h = cx
ab:
	cT = *(*int64)(unsafe.Add(a, uint32(h)))
	if cT < bp {
		goto ac
	}
ad:
	cP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn9040(m, cP, 2, 32)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
f:
	Fn9443(m, b)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	O = aW
i:
	m.G0 = p + 16
	return O
p:
	O = -1
	goto i
a:
	return 0
q:
	bv = *(*int32)(unsafe.Add(a, _consts[54]))
	as = 11
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[55])))
	if at != 0 {
		goto ae
	}
af:
	av = 0
ag:
	z = av
	goto w
ae:
	i = at
ah:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if bw != 1863 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bx != as {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bz = Fn28009(m, by, 9112113, as)
	a = m.M
	if bz == 0 {
		bA = *(*int32)(unsafe.Add(a, uint32(i)+16))
		av = bA
		goto ag
	}
l:
	au = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if au != 0 {
		i = au
		goto ah
	}
	goto af
r:
	aA = 0
	goto v
ai:
	q = ay + 1
	goto c
t:
	ay = R + P
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bD == 61 {
		goto ai
	}
	goto u
x:
	A = s
aj:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[39]))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bG)
	aB = A + 1
	if uint32(aB) < uint32(s+r) {
		A = aB
		goto aj
	}
	goto y
z:
	T = 0
	aE = *(*int32)(unsafe.Add(a, _consts[52]))
	if aE == T {
		O = T
		goto i
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bM == 0 {
		O = T
		goto i
	}
	goto A
B:
	c = Fn9490(m, d+2)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aF = d + 1
	if aF != 0 {
		goto ak
	}
al:
	aG = 0
	if d == aG {
		goto am
	}
	B = c + d
	V = aG
an:
	aH = V + (B - 1)
	if uint32(aH) < uint32(c) {
		goto ao
	}
	aI = V - 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bQ == 47 {
		V = aI
		goto an
	}
	W = aI
ap:
	aJ = W + (B - 1)
	if uint32(aJ) < uint32(c) {
		goto aq
	}
	aK = W - 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if bS != 47 {
		W = aK
		goto ap
	}
	C = aK
ar:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(C+B))))
	if bT != 47 {
		goto as
	}
	aL = C - 1
	if uint32(c) <= uint32(B+aL) {
		C = aL
		goto ar
	}
	bU = 47
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bU)
	j = 1
h:
	bX = 47
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(bX)
	b = c
	f = j + 1
	goto J
ak:
	bP = *(*int32)(unsafe.Add(a, _consts[47]))
	base.MemoryCopy(m, c, bP, aF)
	goto al
am:
	j = 0
	goto h
ao:
	bW = 47
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bW)
	j = 1
	goto h
aq:
	bR = 46
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bR)
	j = 1
	goto h
as:
	aM = d + C
	aN = 1
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(aM+c+aN))) = uint8(bV)
	j = aM + aN
	goto h
C:
	t = 0
	goto e
E:
	b5 = 47
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(b5)
	t = 1
	goto e
G:
	b0 = 46
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(b0)
	t = 1
	goto e
I:
	aU = d + E
	aV = 1
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(aU+e+aV))) = uint8(b4)
	t = aU + aV
	goto e
K:
	Z = aY
	goto L
N:
	ca = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = 4
	Fn9040(m, ca, a0, a0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto O
P:
	ab = a1
	goto Q
R:
	cg = *(*int32)(unsafe.Add(a, _consts[54]))
	a3 = 13
	a4 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[56])))
	if a4 != 0 {
		goto at
	}
au:
	a6 = 0
av:
	l = a6
	goto X
at:
	k = a4
aw:
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if ch != 1953 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ci != a3 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ck = Fn28009(m, cj, 9023602, a3)
	a = m.M
	if ck == 0 {
		cl = *(*int32)(unsafe.Add(a, uint32(k)+16))
		a6 = cl
		goto av
	}
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if a5 != 0 {
		k = a5
		goto aw
	}
	goto au
S:
	bb = 0
	goto W
ax:
	u = a9 + 1
	goto g
U:
	a9 = ae + ac
	co = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if co == 61 {
		goto ax
	}
	goto V
Y:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ag+l-1))))
	g = ag - base.B2i32(cp == 47)
	goto Z
aa:
	cr = *(*int32)(unsafe.Add(a, uint32(bc)))
	h = cr
	goto ab
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn11323(m, cy)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cA != 47 {
		goto ay
	}
	n = f
	v = b
	ai = ar
az:
	cD = base.B2i32(uint32(g) < uint32(n))
	if uint32(g) < uint32(n) {
		goto aA
	}
	aj = v
aB:
	if uint32(g) < uint32(n) {
		goto aC
	}
	J = l
aD:
	if uint32(n) < uint32(g) {
		goto aE
	}
	ak = g
aF:
	if ak == 0 {
		goto aG
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if be == 0 {
		goto aH
	}
	bf = 1
	al = aj + bf
	o = J
	am = ak - bf
	w = be
aI:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if w != bg {
		K = o
		L = w
		goto j
	}
	if bg == 0 {
		K = o
		L = w
		goto j
	}
	if am == 0 {
		K = o
		L = w
		goto j
	}
	an = 1
	bh = o + an
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bi != 0 {
		al = al + an
		o = bh
		am = am - an
		w = bi
		goto aI
	}
	K = bh
	L = 0
j:
	bj = K
	bk = L
aJ:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	bl = bk - cE
aK:
	if bl == 0 {
		goto aL
	}
	cL = *(*int32)(unsafe.Add(a, _consts[52]))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn9039(m, v, cL, cM)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
n:
	if ai != 0 {
		goto aM
	}
o:
	cU = int64(*(*int32)(unsafe.Add(a, _consts[57])))
	*(*int64)(unsafe.Add(a, uint32(h))) = cU + bp
	goto ad
ay:
	I = Fn11816(m, b, 0)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if I == 0 {
		goto f
	}
	cC = Fn28022(m, I)
	a = m.M
	n = cC
	v = I
	ai = I
	goto az
aA:
	aj = l
	goto aB
aC:
	J = v
	goto aD
aE:
	ak = n
	goto aF
aG:
	bl = 0
	goto aK
aH:
	bj = J
	bk = 0
	goto aJ
aL:
	bm = 47
	bn = Fn28014(m, J+g, bm)
	a = m.M
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if cF == bm {
		goto aN
	}
	ao = 0
aO:
	if ao == 0 {
		goto n
	}
	N = ao
aP:
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, _consts[52]))
	cI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn9039(m, v, cH, cI)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	ap = 47
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ap)
	bo = Fn28014(m, N+1, ap)
	a = m.M
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cK == ap {
		goto aQ
	}
	aq = 0
aR:
	if aq != 0 {
		N = aq
		goto aP
	}
	goto n
aN:
	ao = bn
	goto aO
aQ:
	aq = bo
	goto aR
aM:
	Fn9443(m, ai)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto o
	goto o
}
func Fn12750(m *base.Module, l0 int32) {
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
	Fn12746(m, l0)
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
	p = Fn12749(m, l0, 23260104, W, W, X)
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
	Fn12746(m, l0)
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
	a4 = Fn12398(m, l0)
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
	T = Fn12203(m, bc, v-80)
	a = m.M
	if T != 0 {
		goto y
	}
	aD = v
z:
	bd = *(*int32)(unsafe.Add(a, uint32(S)+16))
	Fn12215(m, bd, h, aD)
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
	bi = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[bi].(func(*base.Module, int32))(m, q)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[bk].(func(*base.Module, int32))(m, d)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, _consts[58]))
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
	Fn12746(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	aY = Fn12752(m, l0)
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
	Fn12746(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aj = Fn12752(m, l0)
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
func Fn13006(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bx = Fn12709(m, l0)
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
	bn = Fn12703(m, 0, 9247502)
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
	aa = Fn12703(m, s, t)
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
	bv = Fn12703(m, ab, 9299119)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	u = bv
	goto b
c:
	R = Fn12703(m, w, r)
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
	T = Fn12703(m, S, 9299650)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T
	be = Fn12703(m, T, 9272948)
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
	a7 = Fn12703(m, Q, 9247502)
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
	ao = Fn12689(m, 9272860)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	s = ao
	goto f
y:
	ac = Fn12689(m, 9357320)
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
	w = Fn12689(m, 9272860)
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
	am = Fn12703(m, 0, 9247502)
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
	af = Fn12689(m, 8389274)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn12703(m, af, y)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	A = Fn12703(m, ah, 8389020)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b == 0 {
		Q = A
		goto i
	}
	ak = Fn12703(m, A, b)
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
	aS = Fn12689(m, 8389274)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn12703(m, aS, K)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	N = Fn12703(m, aU, 8389020)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if f == 0 {
		O = N
		goto k
	}
	aX = Fn12703(m, N, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	g = aX
D:
	P = Fn12703(m, e, g)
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
	a2 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[a2].(func(*base.Module, int32))(m, g)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = a4
l:
	a5 = Fn12703(m, q, 9299119)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	u = a5
	goto b
e:
	I = Fn12703(m, p, 9299650)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
	aP = Fn12703(m, I, 9272948)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	e = aP
	goto j
m:
	H = Fn12703(m, o, d)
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
	aL = *(*int32)(unsafe.Add(a, _consts[58]))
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
	aI = Fn12703(m, G, 9247502)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = aI
	goto m
q:
	aG = Fn12689(m, 9357320)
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
	aE = Fn12689(m, 9272860)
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
	o = Fn12689(m, 9272860)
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
	ax = Fn12689(m, 8389274)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn12703(m, ax, D)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = Fn12703(m, az, 8389020)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if c == 0 {
		G = F
		goto n
	}
	aC = Fn12703(m, F, c)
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
	E = Fn12703(m, o, c)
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
	aZ = Fn12703(m, O, 9247502)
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
	L = Fn12703(m, e, f)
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
	ba = *(*int32)(unsafe.Add(a, _consts[58]))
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
	bp = Fn12703(m, Z, 9247502)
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
	bg = Fn12689(m, 8389274)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = Fn12703(m, bg, V)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	X = Fn12703(m, bi, 8389020)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if j == 0 {
		Z = X
		goto o
	}
	bl = Fn12703(m, X, j)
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
	bs = *(*int32)(unsafe.Add(a, _consts[58]))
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
func Fn13118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, D, aY, aZ, c, a0, a1, a2, ae, E, F, af, a3, ag, p int32
	var ah, G, H, ai, a4, aj, q, ak, I, J, al, a5, am, r, an, ao int32
	var a6, h, e, ap, l, a7, K, aq, L, N, ar, a8, as, s, at, i int32
	var au, a9, ba, bb, O, bc, f, bd, be, bf, bg, bh, bi, bj, bk, av int32
	var P, Q, aw, bl, ax, t, ay, R, S, az, bm, aA, u, T, g, v int32
	var n, aB, aC, aD, aE, j, aF, bn, b, bo, aG, U, V, aH, bp, aI int32
	var w, aJ, W, X, aK, bq, aL, x, aM, aN, br, aO, Y, Z, aP, bs int32
	var aQ, y, bt, aR, aa, ab, aS, bu, aT, z, bv, bw, bx, by, bz, bA int32
	var bB, A, aU, ac, bC, bD, k, bE, bF, bG, bH, bI, bJ, bK, bL, aV int32
	var bM, B, ad, bN, bO, aW, bP, aX, bQ, C, bR, bS, bT, bU, bV, bW int32
	var bX int32
	_ = bx
	d = 0
	o = 3
	D = Fn12552(m, l2, 8503096)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if D == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	c = Fn12225(m, aZ, D, -1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[a1].(func(*base.Module, int32))(m, D)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if c == 0 {
		h = o
		e = d
		goto b
	}
	ae = 8488342
	if c == ae {
		goto t
	}
	if c == 0 {
		goto u
	}
	E = c
	F = ae
v:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if af != a3 {
		goto w
	}
	ag = 1
	if af != 0 {
		E = E + ag
		F = F + ag
		goto v
	}
	p = 1
c:
	if p != 0 {
		h = o
		e = d
		goto b
	}
	ah = 8629703
	if c == ah {
		goto x
	}
	if c == 0 {
		goto y
	}
	G = c
	H = ah
z:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ai != a4 {
		goto A
	}
	aj = 1
	if ai != 0 {
		G = G + aj
		H = H + aj
		goto z
	}
	q = 1
d:
	if q != 0 {
		goto B
	}
	ak = 8421350
	if c == ak {
		goto C
	}
	if c == 0 {
		goto D
	}
	I = c
	J = ak
E:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if al != a5 {
		goto F
	}
	am = 1
	if al != 0 {
		I = I + am
		J = J + am
		goto E
	}
	r = 1
e:
	if r != 0 {
		goto G
	}
	an = 3037
	ao = 0
	Fn13017(m, l0, an, l2, ao, 9229231, c, ao)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	h = o
	e = an
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = h
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ap == 0 {
		i = d
		goto m
	}
	l = ap
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if a7 != 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aq = 8875131
	if K == aq {
		goto I
	}
	if K == 0 {
		goto J
	}
	L = K
	N = aq
K:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ar != a8 {
		goto L
	}
	as = 1
	if ar != 0 {
		L = L + as
		N = N + as
		goto K
	}
	s = 1
f:
	if s == 0 {
		goto n
	}
	i = l
m:
	au = Fn12523(m, i)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if au == 0 {
		goto M
	}
	O = au
N:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f = Fn12225(m, bc, O, -1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[be].(func(*base.Module, int32))(m, O)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if f == 0 {
		goto O
	}
	if i != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	return e
a:
	return 0
s:
	h = o
	e = d
	goto b
t:
	p = 1
	goto c
u:
	p = 0
	goto c
w:
	p = 0
	goto c
x:
	q = 1
	goto d
y:
	q = 0
	goto d
A:
	q = 0
	goto d
B:
	h = 1
	e = d
	goto b
C:
	r = 1
	goto e
D:
	r = 0
	goto e
F:
	r = 0
	goto e
G:
	h = 2
	e = d
	goto b
R:
	i = d
	goto m
n:
	at = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if at != 0 {
		l = at
		goto H
	}
	goto R
I:
	s = 1
	goto f
J:
	s = 0
	goto f
L:
	s = 0
	goto f
M:
	ba = Fn12689(m, 9357320)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	O = ba
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bg + 1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, bh, bi, bj, 16, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	return -1
S:
	ay = 8607457
	if f == ay {
		goto T
	}
	if f == 0 {
		goto U
	}
	R = f
	S = ay
V:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if az != bm {
		goto W
	}
	aA = 1
	if az != 0 {
		R = R + aA
		S = S + aA
		goto V
	}
	u = 1
g:
	if u == 0 {
		goto X
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[6]))
	C = m.T0[bQ].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	if C == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bX
	return e
P:
	av = 8400853
	if f == av {
		goto Z
	}
	if f == 0 {
		goto aa
	}
	P = f
	Q = av
ab:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aw != bl {
		goto ac
	}
	ax = 1
	if aw != 0 {
		P = P + ax
		Q = Q + ax
		goto ab
	}
	t = 1
h:
	if t == 0 {
		goto S
	}
	goto Q
Z:
	t = 1
	goto h
aa:
	t = 0
	goto h
ac:
	t = 0
	goto h
T:
	u = 1
	goto g
U:
	u = 0
	goto g
W:
	u = 0
	goto g
X:
	T = l1 + 32
	g = f
	v = e
	n = d
o:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aC = aB - 9
	if int32(1)<<(uint(aC)%32)&8388627 != 0 {
		goto ad
	}
	aD = 0
ae:
	if aD != 0 {
		goto af
	}
	aE = aB
	j = 0
ag:
	switch aE & 255 {
	case 0, 9, 10, 13, 32:
		goto ah
	default:
	}
	aF = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g+j+aF))))
	aE = bn
	j = j + aF
	goto ag
ad:
	aD = base.B2i32(uint32(aC) <= 23)
	goto ae
af:
	g = g + 1
	goto o
ah:
	if j != 0 {
		goto ai
	}
	aX = v
aj:
	return aX
ai:
	b = Fn12688(m, g, j)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aG = 8607457
	if b == aG {
		goto ak
	}
	if b == 0 {
		goto al
	}
	U = b
	V = aG
am:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aH != bp {
		goto an
	}
	aI = 1
	if aH != 0 {
		U = U + aI
		V = V + aI
		goto am
	}
	w = 1
i:
	if w == 0 {
		goto ao
	}
ap:
	aM = 1792
	aN = 0
	Fn13017(m, l0, aM, i, aN, 9251972, b, aN)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	B = aM
	ad = n
p:
	bN = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[bN].(func(*base.Module, int32))(m, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aW = g + j
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if bP != 0 {
		g = aW
		v = B
		n = ad
		goto o
	}
	aX = B
	goto aj
aq:
	aO = 8875160
	if b == aO {
		goto ar
	}
	if b == 0 {
		goto as
	}
	Y = b
	Z = aO
at:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aP != bs {
		goto au
	}
	aQ = 1
	if aP != 0 {
		Y = Y + aQ
		Z = Z + aQ
		goto at
	}
	y = 1
j:
	if y != 0 {
		goto av
	}
	aR = 8719552
	if b == aR {
		goto aw
	}
	if b == 0 {
		goto ax
	}
	aa = b
	ab = aR
ay:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aS != bu {
		goto az
	}
	aT = 1
	if aS != 0 {
		aa = aa + aT
		ab = ab + aT
		goto ay
	}
	z = 1
k:
	if z != 0 {
		A = 0
		goto q
	}
	bv = Fn13157(m, 29)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn13098(m, l0, i, b, bv)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bA = Fn12225(m, bz, b, -1)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	A = bA
q:
	aU = T
aA:
	ac = *(*int32)(unsafe.Add(a, uint32(aU)))
	if ac != 0 {
		goto aB
	}
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	k = m.T0[bD].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if k == 0 {
		goto aC
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if bM == aV {
		goto aD
	}
	if n == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = k
r:
	B = v
	ad = k
	goto p
ak:
	w = 1
	goto i
al:
	w = 0
	goto i
an:
	w = 0
	goto i
ao:
	aJ = 8400853
	if b == aJ {
		goto aE
	}
	if b == 0 {
		goto aF
	}
	W = b
	X = aJ
aG:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aK != bq {
		goto aH
	}
	aL = 1
	if aK != 0 {
		W = W + aL
		X = X + aL
		goto aG
	}
	x = 1
l:
	if x == 0 {
		goto aq
	}
	goto ap
aE:
	x = 1
	goto l
aF:
	x = 0
	goto l
aH:
	x = 0
	goto l
ar:
	y = 1
	goto j
as:
	y = 0
	goto j
au:
	y = 0
	goto j
av:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	A = bt
	goto q
aw:
	z = 1
	goto k
ax:
	z = 0
	goto k
az:
	z = 0
	goto k
aB:
	bC = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if A != bC {
		aU = ac
		goto aA
	}
	B = v
	ad = n
	goto p
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bF + 1
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, bG, bH, bI, 16, 0)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, _consts[58]))
	m.T0[bK].(func(*base.Module, int32))(m, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	return -1
aD:
	*(*int32)(unsafe.Add(a, uint32(T))) = k
	goto r
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bS + 1
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, bT, bU, bV, 16, 0)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	return -1
}
func Fn13374(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn28044(m, 19)
	a = m.M
	if n == 0 {
		A = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = l0
	Z = Fn27984(m, n, 19, 9141461, r)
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
	b = Fn28044(m, 168)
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
	ac = Fn28022(m, n)
	a = m.M
	H = ac + 1
	t = Fn28044(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = n
	ad = Fn27984(m, t, H, 8580673, l+32)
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
	y = Fn12042(m, n, L|d, l)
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
	Fn28045(m, t)
	a = m.M
b:
	Fn28045(m, b)
	a = m.M
	q = 0
d:
	m.G0 = l + 48
	Fn28045(m, n)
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
	af = Fn12031(m, l0, 3, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	I = 4
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = af | I
	ah = Fn12031(m, l0, I, l+16)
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
	U = Fn27790(m, k)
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
	al = *(*int32)(unsafe.Add(a, _consts[59]))
	if al <= k {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, _consts[60]))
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
	*(*int32)(unsafe.Add(a, _consts[21])) = 8
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 31153
	goto J
e:
	an = Fn12009(m, p)
	a = m.M
	if an != 0 {
		goto Q
	}
	ao = Fn27777(m, p, 0, 2)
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
	*(*int32)(unsafe.Add(a, _consts[21])) = 70
	goto f
N:
	W = U
	goto O
}
func Fn14739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, e, h, A, d4, d5, bC, d6, c, Q, R, d7, d8, t, u, f int32
	var aB, bD, aC, bE, B, C, bF, bG, aD, bH, bI, aE, bJ, bK, bL, bM int32
	var bN, S, d9, bO, aF, bP, aG, bQ, aH, bR, bS, bT, bU, bV, T, bW int32
	var ea, U, bX, bY, aI, aJ, V, bZ, b0, eb, W, b1, b2, ec, X, b3 int32
	var b4, b5, b6, D, b7, ed, Y, b8, aK, aL, Z, b9, ca, ee, aa, cb int32
	var cc, ef, ab, cd, ce, cf, l, cg, eg, eh, ei, aM, ej, d, ch, ac int32
	var ad, ek, el, v, w, g, aN, ci, aO, cj, E, F, ck, cl, aP, cm int32
	var cn, aQ, co, cp, cq, cr, cs, ae, em, ct, aR, cu, aS, cv, aT, cw int32
	var cx, cy, cz, cA, af, cB, en, ag, cC, cD, aU, aV, ah, cE, cF, eo int32
	var ai, cG, cH, ep, aj, cI, cJ, cK, cL, G, cM, eq, ak, cN, aW, aX int32
	var al, cO, cP, er, am, cQ, cR, es, an, cS, cT, cU, n, aY, cV, et int32
	var eu, ev, ew, i, ex, ey, ez, eA, eB, eC, eD, eE, b, cW, cX, cY int32
	var cZ, c0, aZ, o, p, q, c1, a0, c2, c3, c4, c5, ao, c6, a1, c7 int32
	var a2, c8, a3, c9, a4, da, a5, db, H, a6, a7, a8, a9, r, dc, dd int32
	var de, df, dg, dh, ba, di, ap, aq, ar, bb, dj, dk, dl, dm, bc, dn int32
	var do, dp, dq, dr, bd, ds, be, x, y, z, dt, I, bf, bg, bh, bi int32
	var bj, bk, J, K, du, as, bl, dv, dw, L, at, au, av, aw, bm, bn int32
	var dx, dy, dz, bo, bp, dA, eF, eG, j, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, dB, eP, ax, bq, eQ, dC, br, N, bs int32
	var dD, dE, bt, eR, O, dF, dG, dH, ay, dI, eS, dJ, dK, bu, k, s int64
	var dL, eT, bv, bw, dM, eU, P, dN, eV, dO, eW, dP, eX, dQ, eY, bx int64
	var dR, eZ, e0, dS, e1, e2, az, dT, e3, e4, dU, e5, e6, dV, by, dW int64
	var e7, e8, dX, bz, dY, e9, fa, dZ, fb, fc, aA, d0, fd, fe, d1, ff int64
	var fg, d2, d3, bA int64
	_ = d5
	bB = m.G0
	e = bB + -64
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(d4 != 0) == 0 {
		goto l
	}
m:
	eg = Fn14451(m, l0, l1, 23369688, l3)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto c
	}
	N = eg
d:
	m.G0 = e - -64
	return N
n:
	ei = 23369688
	aM = 0
	ej = m.G0
	d = ej - 16
	if l1 != 0 {
		goto o
	}
	ch = aM
p:
	if ch == 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, _consts[61]))
	ek = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if ek&4 == 0 {
		goto r
	}
s:
	v = *(*int32)(unsafe.Add(a, _consts[63]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v < w {
		goto t
	}
	g = w
u:
	if g <= 0 {
		af = aM
		goto v
	}
	aN = ad
	ci = aM
	aO = ac
	cj = g
w:
	E = *(*int32)(unsafe.Add(a, uint32(aN)))
	F = *(*int32)(unsafe.Add(a, uint32(aO)))
	ck = E ^ F
	cl = 31
	aP = (E - F ^ F | ck ^ E) >> (uint(cl) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP
	cm = -1
	cn = aP ^ cm
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cn
	aQ = (F ^ (E ^ (F - E) | ck)) >> (uint(cl) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aQ
	co = aQ ^ cm
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = co
	cp = 1
	cq = co&(aP|ci&cn) | aQ&cp
	cr = 4
	cs = cj - cp
	if cs != 0 {
		aN = aN + cr
		ci = cq
		aO = aO + cr
		cj = cs
		goto w
	}
	af = cq
v:
	if v <= w {
		G = af
		goto e
	}
	cB = v - g
	if cB&1 != 0 {
		goto x
	}
	aU = af
	aV = g
y:
	if cB == 1 {
		G = aU
		goto e
	}
	ah = ad + aV<<2
	cE = v - aV
	cF = aU
z:
	eo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if eo != 0 {
		goto A
	}
	ai = -1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ai
	cG = -1
	cH = ai ^ cG
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cH
	ep = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if ep != 0 {
		goto C
	}
	aj = cG
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	cI = aj ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cI
	cJ = 1
	cK = cI&cJ | aj&(cH&cJ|cF&ai)
	cL = cE - 2
	if cL != 0 {
		ah = ah + 8
		cE = cL
		cF = cK
		goto z
	}
	G = cK
e:
	if w <= v {
		n = G
		goto a
	}
	cM = w - g
	if cM&1 != 0 {
		goto E
	}
	aW = G
	aX = g
F:
	if cM == 1 {
		n = aW
		goto a
	}
	al = ac + aX<<2
	cO = w - aX
	cP = aW
G:
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	if er != 0 {
		goto H
	}
	am = -1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	cQ = -1
	cR = am ^ cQ
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cR
	es = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if es != 0 {
		goto J
	}
	an = cQ
K:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = an
	cS = an ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cS
	cT = cS | an&(cR|cP&am)
	cU = cO - 2
	if cU != 0 {
		al = al + 8
		cO = cU
		cP = cT
		goto G
	}
	n = cT
a:
	aY = n
L:
	if aY == 0 {
		goto M
	}
	if 0 < aY {
		goto N
	}
	if l0 != l1 {
		goto O
	}
	b = h
P:
	if 9 <= A {
		goto Q
	}
R:
	cX = 8
	if A <= cX {
		goto S
	}
	cY = A
T:
	cZ = cY << 2
	c0 = 64 - cZ
	if c0 == 0 {
		goto f
	}
	base.MemoryFill(m, cZ+e, int32(0), c0)
f:
	dD = int64(*(*uint32)(unsafe.Add(a, uint32(e)+36)))
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(e)+32)))
	bt = dD + dE
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	O = int64(*(*uint32)(unsafe.Add(a, uint32(e)+56)))
	dF = int64(*(*uint32)(unsafe.Add(a, uint32(e)+48)))
	dG = int64(*(*uint32)(unsafe.Add(a, uint32(e)+44)))
	dH = dF + dG
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(e)+52)))
	dI = bt + eR - (O + (dH + ay))
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(dI)
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	dJ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+40)))
	dK = dD + dJ
	bu = ay + dF
	k = 32
	s = int64(*(*uint32)(unsafe.Add(a, uint32(e)+60)))
	dL = eS + (dK - (O + bu)) + dI>>(uint(k)%64) - s
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(dL)
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	bv = dG + dJ
	bw = ay + O
	dM = eT + (bv - (s + bw)) + dL>>(uint(k)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(dM)
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	P = 1
	dN = eU + (ay + dH<<(uint(P)%64) - (s + bt)) + dM>>(uint(k)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(dN)
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	dO = eV + (O + bu<<(uint(P)%64) - dK) + dN>>(uint(k)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(dO)
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dP = eW + (s + bw<<(uint(P)%64) - bv) + dO>>(uint(k)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(dP)
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dQ = eX + (bw - bt + (s+O)<<(uint(P)%64)) + dP>>(uint(k)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(dQ)
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	bx = eY + (s + dE - (bu + bv) + s<<(uint(P)%64)) + dQ>>(uint(k)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(bx)
	aZ = base.I32_wrap_i64(int64(uint64(bx) >> (uint(k) % 64)))
	if 0 < aZ {
		goto U
	}
	if 0 <= bx {
		bo = 1
		bp = 9623
		goto g
	}
	x = b
	y = b
	z = (aZ^-1)<<5 + 23370128
	dt = 8
	dR = 0
V:
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	dS = eZ + (dR + e0)
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(dS)
	I = 4
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(z+I))))
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(y+I))))
	az = 32
	dT = e1 + e2 + int64(uint64(dS)>>(uint(az)%64))
	*(*uint32)(unsafe.Add(a, uint32(x+I))) = uint32(dT)
	bf = 8
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(z+bf))))
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(y+bf))))
	dU = e3 + e4 + int64(uint64(dT)>>(uint(az)%64))
	*(*uint32)(unsafe.Add(a, uint32(x+bf))) = uint32(dU)
	bg = 12
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(z+bg))))
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(y+bg))))
	dV = e5 + e6 + int64(uint64(dU)>>(uint(az)%64))
	*(*uint32)(unsafe.Add(a, uint32(x+bg))) = uint32(dV)
	by = int64(uint64(dV) >> (uint(az) % 64))
	bh = 16
	bi = x + bh
	bj = z + bh
	bk = y + bh
	J = dt - I
	if uint32(I) <= uint32(J) {
		x = bi
		y = bk
		z = bj
		dt = J
		dR = by
		goto V
	}
	if J == 0 {
		bA = by
		goto h
	}
	dW = by
	K = 0
	du = J
W:
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(bj+K))))
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(bk+K))))
	dX = e7 + (dW + e8)
	*(*uint32)(unsafe.Add(a, uint32(bi+K))) = uint32(dX)
	bz = int64(uint64(dX) >> 32)
	as = K + 4
	bl = du - 1
	if bl != 0 {
		dW = bz
		K = as
		du = bl
		goto W
	}
	if uint32(J) < 4 {
		bA = bz
		goto h
	}
	dv = 0
	dw = dv
	dY = bz
	L = dv
X:
	at = L + (bi + as)
	au = L + (bj + as)
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	av = L + (bk + as)
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	dZ = e9 + (dY + fa)
	*(*uint32)(unsafe.Add(a, uint32(at))) = uint32(dZ)
	aw = 4
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(au+aw))))
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(av+aw))))
	aA = 32
	d0 = fb + (fc + int64(uint64(dZ)>>(uint(aA)%64)))
	*(*uint32)(unsafe.Add(a, uint32(at+aw))) = uint32(d0)
	bm = 8
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(au+bm))))
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(av+bm))))
	d1 = fd + (fe + int64(uint64(d0)>>(uint(aA)%64)))
	*(*uint32)(unsafe.Add(a, uint32(at+bm))) = uint32(d1)
	bn = 12
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(au+bn))))
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(av+bn))))
	d2 = ff + (fg + int64(uint64(d1)>>(uint(aA)%64)))
	*(*uint32)(unsafe.Add(a, uint32(at+bn))) = uint32(d2)
	d3 = int64(uint64(d2) >> (uint(aA) % 64))
	dx = dw + aw
	if bl != dx {
		dw = dx
		dY = d3
		L = L + 16
		goto X
	}
	bA = d3
h:
	dy = base.I32_wrap_i64(bA)
	if dy != 0 {
		goto Y
	}
	dz = 9624
Z:
	bo = dy
	bp = dz
g:
	if bo != 0 {
		goto aa
	}
	dA = e
ab:
	eF = m.T0[bp].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, b, 23370128, 8)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto c
	}
	if eF != 0 {
		goto ac
	}
	j = e
ad:
	eH = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eO
	dB = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dB
	eP = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = dB
	bq = eP + 32 - 4
ae:
	eQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if eQ != 0 {
		br = ax
		goto af
	}
	dC = 1
	if dC < ax {
		ax = ax - dC
		bq = bq - 4
		goto ae
	}
	br = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = br
	if br == 0 {
		goto ag
	}
i:
	N = 1
	goto d
l:
	d5 = 23370040
	bC = 0
	d6 = m.G0
	c = d6 - 16
	if l1 == 0 {
		goto ah
	}
	Q = *(*int32)(unsafe.Add(a, _consts[64]))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if d7&4 == 0 {
		goto ai
	}
aj:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, _consts[65]))
	if t < u {
		goto ak
	}
	f = u
al:
	if f <= 0 {
		T = bC
		goto am
	}
	aB = R
	bD = bC
	aC = Q
	bE = f
an:
	B = *(*int32)(unsafe.Add(a, uint32(aB)))
	C = *(*int32)(unsafe.Add(a, uint32(aC)))
	bF = B ^ C
	bG = 31
	aD = (B - C ^ C | bF ^ B) >> (uint(bG) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aD
	bH = -1
	bI = aD ^ bH
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bI
	aE = (C ^ (B ^ (C - B) | bF)) >> (uint(bG) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aE
	bJ = aE ^ bH
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	bK = 1
	bL = bJ&(aD|bD&bI) | aE&bK
	bM = 4
	bN = bE - bK
	if bN != 0 {
		aB = aB + bM
		bD = bL
		aC = aC + bM
		bE = bN
		goto an
	}
	T = bL
am:
	if t <= u {
		D = T
		goto j
	}
	bW = t - f
	if bW&1 != 0 {
		goto ao
	}
	aI = T
	aJ = f
ap:
	if bW == 1 {
		D = aI
		goto j
	}
	V = R + aJ<<2
	bZ = t - aJ
	b0 = aI
aq:
	eb = *(*int32)(unsafe.Add(a, uint32(V)))
	if eb != 0 {
		goto ar
	}
	W = -1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	b1 = -1
	b2 = W ^ b1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b2
	ec = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ec != 0 {
		goto at
	}
	X = b1
au:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	b3 = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b3
	b4 = 1
	b5 = b3&b4 | X&(b2&b4|b0&W)
	b6 = bZ - 2
	if b6 != 0 {
		V = V + 8
		bZ = b6
		b0 = b5
		goto aq
	}
	D = b5
j:
	if u <= t {
		l = D
		goto b
	}
	b7 = u - f
	if b7&1 != 0 {
		goto av
	}
	aK = D
	aL = f
aw:
	if b7 == 1 {
		l = aK
		goto b
	}
	Z = Q + aL<<2
	b9 = u - aL
	ca = aK
ax:
	ee = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ee != 0 {
		goto ay
	}
	aa = -1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	cb = -1
	cc = aa ^ cb
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cc
	ef = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if ef != 0 {
		goto aA
	}
	ab = cb
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	cd = ab ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cd
	ce = cd | ab&(cc|ca&aa)
	cf = b9 - 2
	if cf != 0 {
		Z = Z + 8
		b9 = cf
		ca = ce
		goto ax
	}
	l = ce
b:
	cg = l
aC:
	if cg < 0 {
		goto n
	}
	goto m
ah:
	cg = 0 - base.B2i32(l1 == 0)
	goto aC
aD:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d9 = *(*int32)(unsafe.Add(a, _consts[65]))
	bO = S - d9
	if bO != 0 {
		l = bO
		goto b
	}
	aF = 0
	if S <= aF {
		l = aF
		goto b
	}
	bP = S<<2 - 4
	aG = bP + Q
	bQ = S + 1
	aH = R + bP
aE:
	bR = *(*int32)(unsafe.Add(a, uint32(aH)))
	bS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bR == bS {
		goto aF
	}
	if uint32(bS) < uint32(bR) {
		goto aG
	}
	bV = -1
aH:
	l = bV
	goto b
ai:
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if d8&4 == 0 {
		goto aD
	}
	goto aj
ak:
	f = t
	goto al
aF:
	bT = 4
	bU = bQ - 1
	if 2 <= bU {
		aG = aG - bT
		bQ = bU
		aH = aH - bT
		goto aE
	}
	l = aF
	goto b
aG:
	bV = 1
	goto aH
ao:
	ea = *(*int32)(unsafe.Add(a, uint32(R+f<<2)))
	if ea != 0 {
		goto aI
	}
	U = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	bX = U ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bX
	bY = 1
	aI = bX&bY | U&T
	aJ = f + bY
	goto ap
aI:
	U = 0
	goto aJ
ar:
	W = 0
	goto as
at:
	X = 0
	goto au
av:
	ed = *(*int32)(unsafe.Add(a, uint32(Q+f<<2)))
	if ed != 0 {
		goto aK
	}
	Y = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	b8 = Y ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b8
	aK = b8 | Y&D
	aL = f + 1
	goto aw
aK:
	Y = 0
	goto aL
ay:
	aa = 0
	goto az
aA:
	ab = 0
	goto aB
c:
	return 0
o:
	ch = ei
	goto p
q:
	aY = base.B2i32(l1 == 0) - 0
	goto L
aM:
	ae = *(*int32)(unsafe.Add(a, _consts[63]))
	em = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ct = ae - em
	if ct != 0 {
		n = ct
		goto a
	}
	aR = 0
	if ae <= aR {
		n = aR
		goto a
	}
	cu = ae<<2 - 4
	aS = cu + ac
	cv = ae + 1
	aT = ad + cu
aN:
	cw = *(*int32)(unsafe.Add(a, uint32(aT)))
	cx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cw == cx {
		goto aO
	}
	if uint32(cx) < uint32(cw) {
		goto aP
	}
	cA = -1
aQ:
	n = cA
	goto a
r:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if el&4 == 0 {
		goto aM
	}
	goto s
t:
	g = v
	goto u
aO:
	cy = 4
	cz = cv - 1
	if 2 <= cz {
		aS = aS - cy
		cv = cz
		aT = aT - cy
		goto aN
	}
	n = aR
	goto a
aP:
	cA = 1
	goto aQ
x:
	en = *(*int32)(unsafe.Add(a, uint32(ad+g<<2)))
	if en != 0 {
		goto aR
	}
	ag = -1
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	cC = ag ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cC
	cD = 1
	aU = cC&cD | ag&af
	aV = g + cD
	goto y
aR:
	ag = 0
	goto aS
A:
	ai = 0
	goto B
C:
	aj = 0
	goto D
E:
	eq = *(*int32)(unsafe.Add(a, uint32(ac+g<<2)))
	if eq != 0 {
		goto aT
	}
	ak = -1
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	cN = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cN
	aW = cN | ak&G
	aX = g + 1
	goto F
aT:
	ak = 0
	goto aU
H:
	am = 0
	goto I
J:
	an = 0
	goto K
M:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cV
	goto i
N:
	if l0 == l1 {
		N = 1
		goto d
	}
	et = Fn14411(m, l0, l1)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto c
	}
	N = base.B2i32(et != 0)
	goto d
O:
	ev = Fn14412(m, l0, 8)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto c
	}
	if ev != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		ex = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(i))) = ex
		ey = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = ey
		ez = *(*int32)(unsafe.Add(a, uint32(h)+8))
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = ez
		eA = *(*int32)(unsafe.Add(a, uint32(h)+12))
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = eA
		eB = *(*int32)(unsafe.Add(a, uint32(h)+16))
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = eB
		eC = *(*int32)(unsafe.Add(a, uint32(h)+20))
		*(*int32)(unsafe.Add(a, uint32(i)+20)) = eC
		eD = *(*int32)(unsafe.Add(a, uint32(h)+24))
		*(*int32)(unsafe.Add(a, uint32(i)+24)) = eD
		eE = *(*int32)(unsafe.Add(a, uint32(h)+28))
		*(*int32)(unsafe.Add(a, uint32(i)+28)) = eE
		b = i
		goto P
	}
	N = 0
	goto d
Q:
	cW = A<<2 - 32
	if cW != 0 {
		goto aV
	}
aW:
	if A&2147483640 != 8 {
		goto f
	}
	goto R
aV:
	base.MemoryCopy(m, bB+-32, h+32, cW)
	goto aW
S:
	cY = cX
	goto T
U:
	o = b
	p = b
	q = aZ<<5 + 23370096
	c1 = 8
	a0 = 0
aX:
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	c3 = c2 - a0
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c3 - c4
	if uint32(c2) < uint32(a0) {
		goto aY
	}
	c5 = 0
aZ:
	ao = 4
	c6 = *(*int32)(unsafe.Add(a, uint32(p+ao)))
	a1 = c5 - base.B2i32(uint32(c3) < uint32(c4)) + c6
	c7 = *(*int32)(unsafe.Add(a, uint32(q+ao)))
	*(*int32)(unsafe.Add(a, uint32(o+4))) = a1 - c7
	a2 = 8
	c8 = *(*int32)(unsafe.Add(a, uint32(p+a2)))
	a3 = c8 - base.B2i32(uint32(a1) < uint32(c7)) - base.B2i32(uint32(c6) < uint32(a1))
	c9 = *(*int32)(unsafe.Add(a, uint32(q+a2)))
	*(*int32)(unsafe.Add(a, uint32(o+a2))) = a3 - c9
	a4 = 12
	da = *(*int32)(unsafe.Add(a, uint32(p+a4)))
	a5 = da - base.B2i32(uint32(a3) < uint32(c9)) - base.B2i32(uint32(c8) < uint32(a3))
	db = *(*int32)(unsafe.Add(a, uint32(q+a4)))
	*(*int32)(unsafe.Add(a, uint32(o+a4))) = a5 - db
	H = base.B2i32(uint32(a5) < uint32(db)) + base.B2i32(uint32(da) < uint32(a5))
	a6 = 16
	a7 = o + a6
	a8 = q + a6
	a9 = p + a6
	r = c1 - ao
	if uint32(ao) <= uint32(r) {
		o = a7
		p = a9
		q = a8
		c1 = r
		a0 = H
		goto aX
	}
	if r == 0 {
		be = H
		goto k
	}
	if r&1 != 0 {
		goto a0
	}
	df = a7
	dg = a9
	dh = a8
	ba = H
	di = r
a1:
	if r == 1 {
		be = ba
		goto k
	}
	ap = df
	aq = dg
	ar = dh
	bb = ba
	dj = di
a2:
	dk = *(*int32)(unsafe.Add(a, uint32(aq)))
	dl = dk - bb
	dm = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = dl - dm
	bc = 4
	dn = *(*int32)(unsafe.Add(a, uint32(aq+bc)))
	do = base.B2i32(uint32(dl) < uint32(dm)) + base.B2i32(uint32(dk) < uint32(bb))
	dp = dn - do
	dq = *(*int32)(unsafe.Add(a, uint32(ar+bc)))
	*(*int32)(unsafe.Add(a, uint32(ap+bc))) = dp - dq
	dr = base.B2i32(uint32(dp) < uint32(dq)) + base.B2i32(uint32(dn) < uint32(do))
	bd = 8
	ds = dj - 2
	if ds != 0 {
		ap = ap + bd
		aq = aq + bd
		ar = ar + bd
		bb = dr
		dj = ds
		goto a2
	}
	be = dr
k:
	bo = be
	bp = 9623
	goto g
aY:
	c5 = -1
	goto aZ
a0:
	dc = *(*int32)(unsafe.Add(a, uint32(a9)))
	dd = dc - H
	de = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = dd - de
	bs = 20
	df = o + bs
	dg = p + bs
	dh = q + bs
	ba = base.B2i32(uint32(dd) < uint32(de)) + base.B2i32(uint32(dc) < uint32(H))
	di = r - 1
	goto a1
Y:
	dz = 9623
	goto Z
aa:
	dA = b
	goto ab
ac:
	j = dA
	goto ad
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto i
}
func Fn14943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, C, D, E, d, F, e, G, j, H, h, I, f, J, g, K int32
	var i, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, c, u, cj, v, n, ck, k, w, l, o, p, x int32
	var y, cl, cm, q, r, s, z, cn, co, t, cp, cq, A, B, cr int32
	b = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < b {
		goto f
	}
	Fn14384(m, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = Fn14386(m, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = Fn14386(m, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = Fn14386(m, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = Fn14386(m, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = Fn14386(m, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = Fn14386(m, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = Fn14386(m, l4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i == 0 {
		c = b
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+128))
	R = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, N, O, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		c = b
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+128))
	X = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, T, U, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		c = b
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+128))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, Z, aa, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		c = b
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, af, ag, l4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		c = b
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+128))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, g, al, d, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		c = b
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ar = Fn14454(m, g, i, g, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		c = b
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	au = Fn14454(m, i, h, f, at)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		c = b
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+128))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, g, i, g, l4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		c = b
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+132))
	aC = m.T0[aB].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, d, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		c = b
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aG = Fn14461(m, j, aE, 2, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		c = b
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+128))
	aK = m.T0[aJ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, j, d, l4)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		c = b
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aN = Fn14460(m, g, g, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		c = b
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aQ = Fn14457(m, h, f, h, aP)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		c = b
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+132))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, aS, h, l4)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		c = b
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+128))
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, aX, aY, l4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		c = b
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a4 = Fn14454(m, d, d, g, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		c = b
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a8 = Fn14457(m, a6, d, f, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		c = b
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+132))
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, ba, l4)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		c = b
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+132))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, bf, l4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi == 0 {
		c = b
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+128))
	bn = m.T0[bm].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, g, bk, l4)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		c = b
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bs = Fn14454(m, e, bp, bq, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		c = b
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+132))
	bw = m.T0[bv].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, l4)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		c = b
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bz = Fn14457(m, e, e, f, by)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		c = b
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bC = Fn14457(m, e, e, g, bB)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		c = b
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bF = Fn14457(m, h, f, i, bE)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		c = b
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+132))
	bJ = m.T0[bI].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, h, h, l4)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		c = b
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	bN = m.T0[bM].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, g, e, l4)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN == 0 {
		c = b
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+128))
	bR = m.T0[bQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d, j, d, l4)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == 0 {
		c = b
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bV = Fn14457(m, bT, h, d, bU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV == 0 {
		c = b
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bY = Fn14454(m, h, f, i, bX)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if bY == 0 {
		c = b
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+132))
	b2 = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, f, g, l4)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	if b2 == 0 {
		c = b
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+128))
	b6 = m.T0[b5].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, f, f, j, l4)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 == 0 {
		c = b
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+128))
	ca = m.T0[b9].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, e, h, l4)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		c = b
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cd = Fn14460(m, e, e, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		c = b
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ch = Fn14454(m, cf, f, e, cg)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	c = base.B2i32(ch != 0)
b:
	if l4 != 0 {
		goto g
	}
c:
	cr = m.G0
	m.G0 = cr + 32
	return c
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if u != 0 {
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	v = cj - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = v
	n = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	k = *(*int32)(unsafe.Add(a, uint32(ck+v<<2)))
	if uint32(n) <= uint32(k) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	l = n - k
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = w - l
	o = 1
	p = (w - o) & 15
	if l&o == 0 {
		q = l
		r = p
		goto e
	}
	x = 1
	y = l - x
	if p != 0 {
		q = y
		r = p - x
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cm
	q = y
	r = 15
e:
	if n == k+o {
		goto d
	}
	s = r
	z = q
i:
	if s == 0 {
		goto j
	}
	t = s - 1
k:
	if t != 0 {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cq
	A = 15
m:
	B = z - 2
	if B != 0 {
		s = A
		z = B
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = k
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = u - 1
	goto c
j:
	cn = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = co
	t = 15
	goto k
l:
	A = t - 1
	goto m
}
func Fn15017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var A, b, ak, B, C, n, o, p, i, D, q, j, k, l, E, F int32
	var c, G, al, H, I, am, J, an, r, K, s, L, ao, ap, N, aq int32
	var ar, O, P, t, h, Q, d, R, as, S, T, at, U, au, u, V int32
	var v, W, av, aw, X, ax, ay, az, aA, Y, aB, Z, aa, f, e, ab int32
	var ac, ad, aC, ae, af, aD, w, ag, x, aE, ah, aF, y, ai, z, aj int32
	var g int32
	A = 0
	b = Fn15014(m)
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
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9357320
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
	Fn15908(m, ao, 8745591, 109)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = c + n
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	Fn15908(m, aq, 8745591, 111)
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
	Fn15908(m, av, 8745591, 109)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = d + n
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	Fn15908(m, ax, 8745591, 111)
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
	ad = 9357320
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
	af = 9357320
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
func Fn15403(m *base.Module, l0 int32, l1 int32) {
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
func Fn16472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	j = 23440220
h:
	b = Fn15178(m, j)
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
	aD = Fn15099(m, l5, l6, k, i, j)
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
	aF = Fn16360(m, l0, Q, b, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF <= 0 {
		goto d
	}
	c = v - b
	d = Fn15905(m, c, 8980293, 126)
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
	aI = Fn16473(m, d, c, Q, b, z)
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
	aZ = Fn16473(m, e, b, k, c, z)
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
	Fn15911(m, e, 64)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15910(m, g, f, 8980293, 147)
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
	Fn15026(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn15027(m, 8980293, 93, 8420639)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 4, 181, I, I)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	u = 0
	goto c
j:
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8980293, 99, 8420639)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 4, 110, w, w)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	u = w
	goto c
k:
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8980293, 104, 8420639)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 4, 120, x, x)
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
func Fn16998(m *base.Module, l0 int32, l1 int32) int32 {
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
	aw = Fn16993(m, b+4, au, as, av)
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
	Fn17008(m, aA)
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
	aG = Fn16974(m, b+4)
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
	Fn16967(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn16595(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn15879(m, 5, b+4, b+132)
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
	a9 = Fn16983(m, l0, l1, 1)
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
	aE = Fn16973(m, b+4)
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
	aQ = Fn16895(m, o, q)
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
	Fn17008(m, N)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto G
l:
	v = Fn16901(m, f)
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
	bi = Fn16144(m, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn16905(m, v, bi, r+12)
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
func Fn17155(m *base.Module, l0 int32, l1 int32) int32 {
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
	ao = Fn15976(m, e, P)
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
	Fn15026(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15027(m, 8968514, I, 8614287)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	Fn15028(m, 57, 252, 8909657, J)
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
	ad = Fn28015(m, 8853728, d+1)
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
	ac = Fn28015(m, 8715586, d+1)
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
	ab = Fn28015(m, 8445376, d+1)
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
	aa = Fn28015(m, 8655453, d+1)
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
	Z = Fn28015(m, 8445725, d+1)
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
	aj = Fn28015(m, 8669516, d+5)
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
	ai = Fn28015(m, 8669456, d+5)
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
	S = 9357320
x:
	ay = Fn15994(m, f, S)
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
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8987892, 409, 8530671)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 57, 786691, Q, Q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto g
h:
	aq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ar = Fn15994(m, e, aq)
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
	K = 23594096
	goto h
A:
	K = 23594088
	goto h
t:
	switch P - 1 {
	case 0:
		K = 23594080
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
	W = 9357320
B:
	aC = Fn15994(m, h, W)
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
	aw = Fn15176(m, R)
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
	aG = Fn16003(m, i, aE, aF)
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
	aA = Fn15176(m, V)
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
	aJ = Fn15981(m, j, aI)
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
	aM = Fn15981(m, k, aL)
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
	aP = Fn15981(m, g, aO)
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
func Fn17480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, U, B, N, O, c, k, d, q, l, n, o, p, r, s, t int32
	var u, V, W, X, Y, Z, P, Q, R, aa, C, ab, A, ac, ad, ae int32
	var v, e, w, x, y, z, g, h, i, j, S, T, af, ag, ah, ai int32
	var D, aj, ak, al, am, an, E, ao, ap, aq, ar, as, at, F, au, av int32
	var aw, ax, ay, az, G, aA, H, aB, aC, aD, I, aE, aF, aG, aH, J int32
	var aI, K, aJ, aK, L, aL, aM, b int32
	f = 0
	U = m.G0
	B = U - 16
	m.G0 = B
	if l0 == f {
		b = f
		goto b
	}
	N = 1
	if l1 == 0 {
		b = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	if O == 0 {
		b = N
		goto b
	}
	c = l1
	k = 0
	d = O
	q = f
	l = f
	n = f
	o = f
	p = f
	r = f
	s = f
	t = f
	u = f
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch V - 105 {
	case 0:
		goto l
	default:
		v = k
		e = q
		w = l
		x = n
		y = o
		z = p
		g = r
		h = s
		i = t
		j = u
	case 2:
		goto m
	case 11:
		goto n
	}
c:
	S = c + 20
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		c = S
		k = v
		d = T
		q = e
		l = w
		n = x
		o = y
		p = z
		r = g
		s = h
		t = i
		u = j
		goto k
	}
	if g == 0 {
		goto f
	}
	af = Fn15981(m, g, 12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15027(m, 8989628, 110, 8530718)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 57, 104, D, D)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	b = D
b:
	m.G0 = B + 16
	return b
e:
	Fn15026(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15027(m, 8968818, A, 8614469)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	Fn15028(m, 57, 252, 8909657, B)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	b = 0
	goto b
o:
	if l == 0 {
		v = k
		e = q
		w = c
		x = n
		y = o
		z = p
		g = r
		h = s
		i = t
		j = c
		goto c
	}
	A = 105
	goto e
d:
	v = k
	e = q
	w = l
	x = n
	y = o
	z = p
	g = r
	h = s
	i = t
	j = u
	goto c
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch Y - 97 {
	case 0:
		goto p
	default:
		v = k
		e = q
		w = l
		x = n
		y = o
		z = p
		g = r
		h = s
		i = t
		j = u
		goto c
	case 11:
		goto q
	}
m:
	X = Fn28015(m, 8686215, d+1)
	a = m.M
	if X != 0 {
		goto d
	}
	if o == 0 {
		v = k
		e = q
		w = l
		x = n
		y = c
		z = p
		g = r
		h = c
		i = t
		j = u
		goto c
	}
	A = 61
	goto e
l:
	W = Fn28015(m, 8686229, d+1)
	a = m.M
	if W != 0 {
		goto d
	}
	if k == 0 {
		v = c
		e = q
		w = l
		x = n
		y = o
		z = p
		g = c
		h = s
		i = t
		j = u
		goto c
	}
	A = 50
	goto e
q:
	ab = Fn28015(m, 8938070, d+2)
	a = m.M
	if ab == 0 {
		goto o
	}
	goto d
p:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if Z != 103 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if P != 0 {
		goto r
	}
	if n == 0 {
		v = k
		e = c
		w = l
		x = c
		y = o
		z = p
		g = r
		h = s
		i = t
		j = u
		goto c
	}
	A = 93
	goto e
r:
	if P != 108 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Q != 101 {
		goto s
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if R != 110 {
		goto t
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	C = aa
g:
	if C != 0 {
		goto d
	}
	if p == 0 {
		v = k
		e = q
		w = l
		x = n
		y = o
		z = c
		g = r
		h = s
		i = c
		j = u
		goto c
	}
	A = 84
	goto e
s:
	C = 101 - Q
	goto g
t:
	C = 110 - R
	goto g
a:
	return 0
f:
	if h == 0 {
		goto h
	}
	ak = Fn15981(m, h, 32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15027(m, 8989628, 116, 8530718)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 57, 104, E, E)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	b = E
	goto b
h:
	if i == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+684))
	aq = Fn15981(m, i, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15027(m, 8989628, 122, 8530718)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 57, 104, F, F)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	b = F
	goto b
i:
	if j == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	aw = Fn15981(m, j, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15027(m, 8989628, 128, 8530718)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	G = 0
	Fn15028(m, 57, 104, G, G)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b = G
	goto b
j:
	H = 1
	if e == 0 {
		b = H
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aB != 5 {
		goto u
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if aF&2 == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(K-17) <= 4294967279 {
		goto w
	}
	if K == 0 {
		b = H
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	base.MemoryCopy(m, aM, l0+628, K)
	b = H
	goto b
u:
	Fn15026(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15027(m, 8989628, 134, 8530718)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	I = 0
	Fn15028(m, 57, 104, I, I)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	b = I
	goto b
v:
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15027(m, 8989628, 138, 8530718)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	J = 0
	Fn15028(m, 57, 119, J, J)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	b = J
	goto b
w:
	Fn15026(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn15027(m, 8989628, 142, 8530718)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	L = 0
	Fn15028(m, 57, 118, L, L)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	b = L
	goto b
}
func Fn20446(m *base.Module, l0 int32) int32 {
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
	cI = Fn19944(m, C, v, at)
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
	Fn20447(m, l0)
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
	cD = Fn19943(m, C, at)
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
func Fn20537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	g = Fn20699(m, l0, l1, b+76, b+72, 1)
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
	J = Fn20556(m, b+140, l6)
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
	f = Fn19943(m, P, base.I64_extend_i32_u(j)+1)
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
	R = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[67]))))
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
	Fn20562(m, l0, 9247014, b+48)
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
	Fn20562(m, l0, 9104384, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	ar = Fn20701(m, ap, q, aq-q)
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
	Fn20562(m, l0, 8801531, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn20696(m, l0, av, 4)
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
	Fn19924(m, C, l6)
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
	Fn19924(m, L, l6)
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
	ad = *(*int32)(unsafe.Add(a, _consts[68]))
	if ad != 0 {
		goto x
	}
y:
	al = *(*int32)(unsafe.Add(a, _consts[69]))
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
	Fn19923(m, d, c)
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
	ae = *(*int32)(unsafe.Add(a, _consts[70]))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 25704416
	ai = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, _consts[71])) = ai - af
	aj = 25704452
	ak = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = ak - 1
	goto y
}
func Fn20629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, j, h, u, ab, ac, i, ad, ae, af, n, ag, ah, k, o, d int32
	var f, p, v, e, w, g, x, q, y, b, z, c, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, ai int32
	var U, V, r, W, X, l int32
	var Y, Z, s, t, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int64
	var aL, aM, aN int64
	aa = m.G0
	j = aa - 16
	m.G0 = j
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = h + l2
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(ab) < uint32(u) {
		goto d
	}
	d = l1
	f = h
e:
	if l3 < f {
		goto f
	}
	U = f
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = U + l2
	V = l2 * 48
	if V != 0 {
		goto h
	}
i:
	if l2 <= 0 {
		l = d
		goto a
	}
	r = l3*48 + d + 24
	W = l3
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = -1
	X = W + 1
	if X < l2+l3 {
		r = r + 48
		W = X
		goto j
	}
	l = d
a:
	m.G0 = j + 16
	return l
d:
	if 200 <= u {
		goto k
	}
	Y = 200
	Z = base.I64_extend_i32_s(l2) + base.I64_extend_i32_s(h)<<1
	if Y <= Z {
		goto l
	}
	s = Z
m:
	t = s*48 | 8
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+356))
	if uint32(ad) <= uint32(l1) {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+348))
	if uint32(ae) <= uint32(l1) {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+352))
	if uint32(l1) < uint32(af) {
		goto b
	}
	aj = int64(*(*uint16)(unsafe.Add(a, uint32(i)+310)))
	if uint64(t) <= uint64(aj) {
		k = l1
		o = h
		goto c
	}
b:
	n = Fn19944(m, i, l1, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto o
	}
	if n == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	k = n
	o = ah
c:
	*(*uint32)(unsafe.Add(a, uint32(k)+4)) = uint32(s)
	d = k
	f = o
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = 200
	Fn19984(m, l0, 8961848, j)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		l = 0
		goto a
	}
o:
	return 0
l:
	s = Y
	goto m
n:
	if 129 <= uint64(t) {
		goto b
	}
	k = l1
	o = h
	goto c
p:
	l = 0
	goto a
f:
	p = (f - l3) & 3
	if p != 0 {
		goto q
	}
	q = f
r:
	if uint32(l3-f) <= 4294967292 {
		goto s
	}
t:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	U = ai
	goto g
q:
	v = 48
	e = f*v + d - 40
	w = p
u:
	g = e + l2*v
	ak = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ap
	x = w - 1
	if x != 0 {
		e = e - 48
		w = x
		goto u
	}
	q = f - p
	goto r
s:
	y = 48
	b = q*y + d - 184
	z = q
v:
	c = b + l2*y
	A = 184
	aq = *(*int64)(unsafe.Add(a, uint32(b+A)))
	*(*int64)(unsafe.Add(a, uint32(c+A))) = aq
	B = 176
	ar = *(*int64)(unsafe.Add(a, uint32(b+B)))
	*(*int64)(unsafe.Add(a, uint32(c+B))) = ar
	C = 168
	as = *(*int64)(unsafe.Add(a, uint32(b+C)))
	*(*int64)(unsafe.Add(a, uint32(c+C))) = as
	D = 160
	at = *(*int64)(unsafe.Add(a, uint32(b+D)))
	*(*int64)(unsafe.Add(a, uint32(c+D))) = at
	E = 152
	au = *(*int64)(unsafe.Add(a, uint32(b+E)))
	*(*int64)(unsafe.Add(a, uint32(c+E))) = au
	F = 144
	av = *(*int64)(unsafe.Add(a, uint32(b+F)))
	*(*int64)(unsafe.Add(a, uint32(c+F))) = av
	G = 96
	aw = *(*int64)(unsafe.Add(a, uint32(b+G)))
	*(*int64)(unsafe.Add(a, uint32(c+G))) = aw
	H = 104
	ax = *(*int64)(unsafe.Add(a, uint32(b+H)))
	*(*int64)(unsafe.Add(a, uint32(c+H))) = ax
	I = 112
	ay = *(*int64)(unsafe.Add(a, uint32(b+I)))
	*(*int64)(unsafe.Add(a, uint32(c+I))) = ay
	J = 120
	az = *(*int64)(unsafe.Add(a, uint32(b+J)))
	*(*int64)(unsafe.Add(a, uint32(c+J))) = az
	K = 128
	aA = *(*int64)(unsafe.Add(a, uint32(b+K)))
	*(*int64)(unsafe.Add(a, uint32(c+K))) = aA
	L = 136
	aB = *(*int64)(unsafe.Add(a, uint32(b+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aB
	N = 88
	aC = *(*int64)(unsafe.Add(a, uint32(b+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = aC
	O = 80
	aD = *(*int64)(unsafe.Add(a, uint32(b+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = aD
	P = 72
	aE = *(*int64)(unsafe.Add(a, uint32(b+P)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = aE
	Q = -64
	aF = *(*int64)(unsafe.Add(a, uint32(b-Q)))
	*(*int64)(unsafe.Add(a, uint32(c-Q))) = aF
	R = 56
	aG = *(*int64)(unsafe.Add(a, uint32(b+R)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = aG
	S = 48
	aH = *(*int64)(unsafe.Add(a, uint32(b+S)))
	*(*int64)(unsafe.Add(a, uint32(c+S))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aN
	T = z - 4
	if l3 < T {
		b = b - 192
		z = T
		goto v
	}
	goto t
h:
	base.MemoryFill(m, d+l3*48+8, int32(0), V)
	goto i
}
func Fn20686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	l = Fn20565(m, k, u, x, x)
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
	Fn20621(m, l0, l, V, 16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto u
v:
	Fn19924(m, k, l)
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
	Fn20645(m, am, an, l2, base.I32_extend16_s(i), h)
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
	Fn20131(m, P, au, av)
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
	ah = Fn20565(m, q, J, K, K)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = ah
	goto C
D:
	Fn20546(m, l0, j, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto E
F:
	Fn19924(m, q, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto G
r:
	az = Fn20127(m, d, 99, c, b, l3)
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
func Fn20785(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	I = *(*int32)(unsafe.Add(a, uint32(l2<<(uint(G)%32))+uint32(_consts[73])))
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
	S = Fn20115(m, l0)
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
	X = Fn20127(m, b, 73, w, c, w)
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
	ac = Fn20544(m, b, 118, B, h, B, 9357320, -1)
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
	af = Fn20127(m, b, 58, h, C, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto z
l:
	al = Fn20127(m, b, 13, l1, E, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
m:
	ap = Fn20127(m, b, I, c, H, l1)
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
	ax = Fn20127(m, b, 72, 1, 2, 0)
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
	aE = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(L-4))) = aE
	aF = 255
	*(*uint8)(unsafe.Add(a, uint32(L-19))) = uint8(aF)
	goto v
}
func Fn21300(m *base.Module, l0 int32) {
	a := m.M
	var ah, c, d, w, x, y, ai, aj, ak, al, z, am, an, A, ao, k int32
	var B, o, l, ap, C, aq, t, D, ar, E, F, b, g, h, i, G int32
	var H, j, I, as, at, e, au, av, aw, u, J, ax, K, ay, az, aA int32
	var L, N, aB, O, aC, P, Q, p, f, aD, aE, aF, v, R, aG, S int32
	var aH, aI, aJ, T, U, aK, V, aL, n, W, X, Y int32
	var aM, aN, aO, Z, aP, aa, aQ, ab, aR, ac, aS, ad, aT, ae, aU int64
	var aV, q, r, af, s, ag float64
	_, _, _ = aj, az, aI
	ah = m.G0
	c = ah - 32
	m.G0 = c
	d = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	x = d + (1-w)<<2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto f
	}
	z = w
g:
	if z&255 != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto a
	}
	B = 1
	o = k - B
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	C = l0 + ap<<2
	aq = *(*int32)(unsafe.Add(a, uint32(C)+84))
	*(*int32)(unsafe.Add(a, uint32(C)+84)) = aq - B
	t = l + o*24
	aM = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l))) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aO
	if k <= 4 {
		goto i
	}
j:
	E = 0
	F = E
	b = E
	g = 1
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = F + 2
	if o <= i {
		goto l
	}
	G = 24
	H = i * G
	j = h + H
	q = *(*float64)(unsafe.Add(a, uint32(j)))
	I = h + g*G
	r = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.F64_lt(q, r) == 0 {
		goto m
	}
n:
	e = h + b*24
	af = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(q, af) == 0 {
		goto o
	}
p:
	Z = *(*int64)(unsafe.Add(a, uint32(e)))
	aP = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aP
	aa = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aQ
	ab = *(*int64)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aR
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = aw + H
	*(*int64)(unsafe.Add(a, uint32(u))) = Z
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	if 3 < b {
		n = i
		goto b
	}
	J = b + 1
	if 0 < b {
		goto q
	}
	L = 2
	N = d + J<<(uint(L)%32)
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	O = d + i<<(uint(L)%32) + 4
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aC
	*(*int32)(unsafe.Add(a, uint32(O))) = aB
	n = i
b:
	W = 1
	X = n << (uint(W) % 32)
	Y = X | W
	if Y < o {
		F = X
		b = n
		g = Y
		goto k
	}
a:
	m.G0 = c + 32
	return
f:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = Fn21298(m, ai, y)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		z = al
		goto g
	}
d:
	return
h:
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	A = l0 + an<<2
	ao = *(*int32)(unsafe.Add(a, uint32(A)+84))
	*(*int32)(unsafe.Add(a, uint32(A)+84)) = ao - 1
	goto a
i:
	D = d + k<<2
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	if k < 3 {
		goto a
	}
	goto j
c:
	P = 24
	Q = g * P
	p = h + Q
	f = h + b*P
	ag = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(s, ag) == 0 {
		goto r
	}
s:
	ac = *(*int64)(unsafe.Add(a, uint32(f)))
	aS = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(f))) = aS
	ad = *(*int64)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aT
	ae = *(*int64)(unsafe.Add(a, uint32(f)+16))
	aU = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aU
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = aF + Q
	*(*int64)(unsafe.Add(a, uint32(v))) = ac
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	if 3 < b {
		goto e
	}
	R = b + 1
	if 2 <= b {
		goto t
	}
	T = 2
	U = d + R<<(uint(T)%32)
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	V = d + g<<(uint(T)%32) + 4
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aL
	*(*int32)(unsafe.Add(a, uint32(V))) = aK
e:
	n = g
	goto b
l:
	aV = *(*float64)(unsafe.Add(a, uint32(h+g*24)))
	s = aV
	goto c
m:
	if base.F64_lt(r, q) != 0 {
		s = r
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if uint32(at) <= uint32(as) {
		s = r
		goto c
	}
	goto n
o:
	if base.F64_lt(af, q) != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if uint32(av) <= uint32(au) {
		goto a
	}
	goto p
q:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = d + J<<2
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	az = Fn21298(m, ax, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	n = i
	goto b
r:
	if base.F64_gt(s, ag) != 0 {
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if uint32(aE) <= uint32(aD) {
		goto a
	}
	goto s
t:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = d + R<<2
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	aI = Fn21298(m, aG, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	goto e
}
func Fn21573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = Fn13360(m, c)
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
	I = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[75])))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76])))
	v = l1 + 20
	i = 0
h:
	if i < 64 {
		goto o
	}
	J = Fn21760(m, l0)
	a = m.M
	ay = Fn21448(m, l0, J)
	a = m.M
	if 0 <= ay {
		p = 0
		goto i
	}
	Fn21514(m, l0, 8938246, 0)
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
	f = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[77])))
	if uint32(e) < uint32(f) {
		goto p
	}
	k = f
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76]))) = e - k
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[77]))) = f - k
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[75]))) = j + k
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
	ar = Fn13360(m, c)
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
	C = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[78])))
	if C != 0 {
		goto t
	}
	Fn21514(m, l0, 9223157, 0)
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
	A = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[78])))
	if A != 0 {
		goto w
	}
	Fn21514(m, l0, 9223157, 0)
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
	ao = Fn13360(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[78])))
	if z != 0 {
		goto z
	}
	Fn21514(m, l0, 9223157, 0)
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
	aj = Fn13360(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[79]))) = 16384
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[80]))) = v
	x = Fn13358(m, c, 5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[79])))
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
	U = Fn13360(m, c)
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
	O = Fn13360(m, c)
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
	ae = Fn13355(m, c, -15)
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
	e = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76])))
	if l3 != 4 {
		goto H
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[75])))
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
	Fn21514(m, l0, 8902279, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aa == 0 {
		goto I
	}
	ab = Fn13360(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	b = 23
	goto b
H:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[75])))
	j = W
	goto e
I:
	b = 23
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[76]))) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[75]))) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[77]))) = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 2
	i = p
	goto h
z:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = z
	Fn21514(m, l0, 8573592, d+32)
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
	Fn21514(m, l0, 8573592, d)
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
	Fn21514(m, l0, 8573592, d+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	b = 61
	goto b
}
func Fn22258(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, C, b, o, p, D, j, e, E, F, G, q, au, H, I, av int32
	var J, K, L, r, l, N, aw, O, P, g, f, Q, ax, s, t, ay int32
	var R, az, aA, aB, aC, S, u, T, v, U, h, c, V, aD, w, W int32
	var X, Y, Z, aE, aa, aF, ab, ac, aG, ad, ae, af, x, k, aH, ag int32
	var ah, ai, aI, aj, ak, i, d, al, aJ, y, aK, am, z, aL, an, A int32
	var aM, ao, aN, aO, aP, aQ, ap, aR, aq, ar, aS, aT, aU, as, B, at int32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if uint32(n) < 8 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if C&2 != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch C {
	case 0:
		goto c
	default:
	case 4:
		goto d
	}
a:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	aq = 2
	ar = aR + aq
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(ar)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aT = aS | aq
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	as = aU * ar
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(as)
	B = as & 255
	if 8 <= uint32(B) {
		goto e
	}
	at = int32(uint32(B*b+7) >> 3)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = at
b:
	return
d:
	if n == 8 {
		goto g
	}
	if b == 0 {
		goto a
	}
	aj = b << 2
	ak = l1 + aj - 1
	i = ak
	d = ak + aj
	al = b
h:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aJ)
	y = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(i-y))))
	*(*uint8)(unsafe.Add(a, uint32(d-y))) = uint8(aK)
	am = 2
	z = i - am
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(d-am))) = uint8(aL)
	an = 3
	A = i - an
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(d-an))) = uint8(aM)
	ao = 4
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(d-ao))) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(d-5))) = uint8(aO)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(d-6))) = uint8(aP)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(d-7))) = uint8(aQ)
	ap = al - y
	if ap != 0 {
		i = i - ao
		d = d - 8
		al = ap
		goto h
	}
	goto a
c:
	if n == 8 {
		goto i
	}
	if b == 0 {
		goto a
	}
	O = 1
	P = l1 + b<<(uint(O)%32) - O
	g = P
	f = P + b<<2
	Q = b
j:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ax)
	s = 1
	t = g - s
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(f-s))) = uint8(ay)
	R = 2
	az = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f-R))) = uint8(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(f-3))) = uint8(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f-4))) = uint8(aB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(f-5))) = uint8(aC)
	S = Q - s
	if S != 0 {
		g = g - R
		f = f - 6
		Q = S
		goto j
	}
	goto a
i:
	if b == 0 {
		goto a
	}
	o = 1
	p = l1 + b - o
	D = p + b<<(uint(o)%32)
	if b != o {
		goto k
	}
	r = p
	l = D
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(l-1))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(N)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(l-2))) = uint8(aw)
	goto a
k:
	j = p
	e = D
	E = b & -2
m:
	F = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(e-F))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(G)
	q = 2
	au = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(e-q))) = uint8(au)
	H = j - F
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(e-4))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(e-3))) = uint8(I)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(e-5))) = uint8(av)
	J = e - 6
	K = j - q
	L = E - q
	if L != 0 {
		j = K
		e = J
		E = L
		goto m
	}
	if b&1 == 0 {
		goto a
	}
	r = K
	l = J
	goto l
g:
	if b == 0 {
		goto a
	}
	u = 1
	T = b << (uint(u) % 32)
	v = l1 + T - u
	U = v + T
	if b != u {
		goto n
	}
	x = v
	k = U
o:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aH)
	ag = 1
	ah = x - ag
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(k-2))) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(k-ag))) = uint8(ai)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	*(*uint8)(unsafe.Add(a, uint32(k-3))) = uint8(aI)
	goto a
n:
	h = v
	c = U
	V = b & -2
p:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aD)
	w = 2
	W = 1
	X = h - W
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(c-w))) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c-W))) = uint8(Y)
	Z = 3
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(c-Z))) = uint8(aE)
	aa = 4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(h-w))))
	*(*uint8)(unsafe.Add(a, uint32(c-aa))) = uint8(aF)
	ab = h - Z
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(c-6))) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(c-5))) = uint8(ac)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(c-7))) = uint8(aG)
	ad = c - 8
	ae = h - aa
	af = V - w
	if af != 0 {
		h = ae
		c = ad
		V = af
		goto p
	}
	if b&1 == 0 {
		goto a
	}
	x = ae
	k = ad
	goto o
e:
	at = int32(uint32(B)>>3) * b
	goto f
}
func Fn22503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, av, aw, ax, K, L, x, e, c, N, O, P, f, Q, R, n int32
	var ay, S, az, aA, T, aB, aC, U, aD, aE, V, aF, y, W, z, X int32
	var aG, Y, aH, Z, aI, aa, A, B, ab, C, D, d, ac, E, o, aJ int32
	var p, aK, ad, aL, aM, ae, q, af, r, ag, aN, aO, aP, aQ, aR, aS int32
	var ah, aT, ai, aj, ak, al, am, h, i, j, k, F, an, b, aU, aV int32
	var aW, aX, aY, s, G, aZ, a0, a1, a2, a3, a4, a5, a6, H, a7, I int32
	var a8, J, a9, ba, ao, ap, t, u, v, w, aq, bb, bc, bd, ar, be int32
	var g, bf, bg, as, at, bh, bi, bj, bk, bl, au, bm int32
	l = 0
	av = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if ax != 0 {
		goto b
	}
	K = 3
c:
	L = av << (uint(K) % 32)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if x < -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = L<<1 - e
	if c <= 0 {
		goto a
	}
	N = x + 2
	O = 3
	P = N & O
	if uint32(O) <= uint32(x+1) {
		goto d
	}
	W = l
e:
	z = W<<2 + l2 - 4
	X = P
f:
	if c != 0 {
		goto g
	}
h:
	Z = X - 1
	if Z != 0 {
		z = z + 4
		X = Z
		goto f
	}
a:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < aI {
		goto i
	}
j:
	return
b:
	K = l
	goto c
d:
	f = l2 - 4
	Q = l
k:
	R = 0
	n = base.B2i32(c == R)
	if n == R {
		goto l
	}
m:
	if n == 0 {
		goto n
	}
o:
	if n == 0 {
		goto p
	}
q:
	if n == 0 {
		goto r
	}
s:
	y = Q + 4
	if N&-4 != y {
		f = f + 16
		Q = y
		goto k
	}
	if P == 0 {
		goto a
	}
	W = y
	goto e
l:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	S = ay + e
	az = int32(*(*uint8)(unsafe.Add(a, uint32(S-1))))
	base.MemoryFill(m, S, az, c)
	goto m
n:
	aA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	T = aA + e
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(T-1))))
	base.MemoryFill(m, T, aB, c)
	goto o
p:
	aC = *(*int32)(unsafe.Add(a, uint32(f+8)))
	U = aC + e
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U-1))))
	base.MemoryFill(m, U, aD, c)
	goto q
r:
	aE = *(*int32)(unsafe.Add(a, uint32(f+12)))
	V = aE + e
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(V-1))))
	base.MemoryFill(m, V, aF, c)
	goto s
g:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = aG + e
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Y-1))))
	base.MemoryFill(m, Y, aH, c)
	goto h
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	A = aa << 4
	B = aa*-80 + 16384
	ab = L - 2
	C = 0
	D = l
t:
	d = 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+D<<(uint(d)%32))))
	E = l2 + C<<(uint(d)%32)
	o = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = aJ + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	ae = C + d
	q = *(*int32)(unsafe.Add(a, uint32(l2+ae<<(uint(d)%32))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = *(*int32)(unsafe.Add(a, uint32(E-4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	ah = 1
	aT = int32(uint32((ad+aL+aM)*B+(af+ag+aN+aO+(aP+(aQ+(aR+(aS+(ag+ad)+af))))<<(uint(ah)%32))*A+32768) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aT)
	ai = ac + ah
	aj = o + d
	ak = p + d
	al = q + d
	am = r + d
	if ab != 0 {
		goto u
	}
	t = ak
	u = aj
	v = al
	w = am
	aq = ai
v:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	ar = bc + bd
	be = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	g = 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(v-g))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(w-g))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(u-g))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(t-g))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bl = int32(uint32((bb+(ar+be))*B+(bf+(bg+(as+at))+(bh+(bi+(bj+(ar+bk+at)+as)))<<(uint(g)%32))*A+32768) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(bl)
	au = D + g
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if au < bm {
		C = ae
		D = au
		goto t
	}
	goto j
u:
	h = ak
	i = aj
	j = al
	k = am
	F = ai
	an = ab
w:
	b = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(i+b))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h+b))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(j-b))))
	s = 2
	G = k + s
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(k-b))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(i-b))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h-b))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(j+b))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k+b))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	H = h + s
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = i + s
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = j + s
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ba = int32(uint32((aU+(aV+(aW+aX)))*B+(aY+(aZ+a0+(a1+(a2+(a3+(a4+(a5+a6)))+a7)+a8)<<(uint(b)%32))+a9)*A+32768) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ba)
	ao = F + b
	ap = an - b
	if ap != 0 {
		h = H
		i = I
		j = J
		k = G
		F = ao
		an = ap
		goto w
	}
	t = H
	u = I
	v = J
	w = G
	aq = ao
	goto v
}
func Fn22573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		ay = *(*int32)(unsafe.Add(a, uint32(ax&3<<2)+uint32(_consts[81])))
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
func Fn22640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, aN, T, f, U, V, W, aO, aP, u, v, X, w, x, y, j int32
	var z, A, B, C, c, Y, e, k, l, D, n, Z, aa, ab, aQ, aR int32
	var ac, ad, aS, aT, aU, aV, aW, aX, ae, aY, aZ, af, ag, o, g, E int32
	var b, a0, a1, F, ah, p, a2, a3, a4, ai, a5, aj, ak, a6, G, a7 int32
	var al, am, h, H, an, I, a8, a9, ao, ap, J, q, aq, ba, bb, bc int32
	var bd, ar, be, as, at, K, au, av, bf, bg, bh, aw, bi, L, N, bj int32
	var ax, ay, bk, bl, i, r, az, aA, bm, s, aB, O, P, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, bn, d, Q, bo, aK, bp, R, t, bq, aL, br int32
	var bs, bt, bu, bv, S, bw int32
	aM = m.G0
	m.G0 = aM - 32
	aN = m.G0
	if aN < 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	U = *(*int32)(unsafe.Add(a, uint32(f)+44))
	V = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if U < V {
		goto g
	}
	d = l0
	Q = T
h:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+156))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = bo + aK
	bp = *(*int32)(unsafe.Add(a, uint32(d)+148))
	R = bp + aK
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = R
	if uint32(R) < uint32(Q) {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+436))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	m.T0[bu].(func(*base.Module, int32))(m, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	S = 4
d:
	bw = m.G0
	m.G0 = bw + 32
	return S
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+40))
	u = l0
	v = l1
	X = V
	w = aP
	x = f
	y = U
	j = aO - W
	z = f + 52
	A = T - W
	B = f + 56
	C = l0 + 332
j:
	if uint32(w) <= uint32(j) {
		goto k
	}
	s = u
	aB = v
	O = X
	P = x
	aC = y
	aD = j
	aE = z
	aF = A
	aG = B
	aH = C
l:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = aI
	aJ = aC + 1
	if aJ < O {
		u = s
		v = aB
		X = O
		w = aI
		x = P
		y = aJ
		j = aD
		z = aE
		A = aF
		B = aG
		C = aH
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)+320))
	d = s
	Q = bn
	goto h
k:
	c = u
	Y = v
	e = w
	k = x
	l = y
	D = j
	n = z
	Z = A
	aa = B
	ab = C
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+356))
	ac = aR << 7
	if ac != 0 {
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+444))
	aS = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if aS == 0 {
		goto p
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+420))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if uint32(e) < uint32(aY) {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if uint32(aZ) < uint32(e) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if af <= 0 {
		goto b
	}
	ag = 0
	o = af
	g = ag
	E = ag
s:
	b = *(*int32)(unsafe.Add(a, uint32(ab+E<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a0 == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F <= 0 {
		i = o
		r = g
		goto c
	}
	if uint32(e) < uint32(D) {
		goto u
	}
	ah = 68
v:
	p = *(*int32)(unsafe.Add(a, uint32(b+ah)))
	if 0 < p {
		goto w
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i = o
	r = g + bl*F
c:
	az = E + 1
	if az < i {
		o = i
		g = r
		E = az
		goto s
	}
b:
	aA = e + 1
	if uint32(aA) <= uint32(D) {
		e = aA
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)+48))
	s = c
	aB = Y
	O = bm
	P = k
	aC = l
	aD = D
	aE = n
	aF = Z
	aG = aa
	aH = ab
	goto l
n:
	base.MemoryFill(m, aQ, int32(0), ac)
	goto o
p:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+420))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(aT)+108)) = aU
	goto q
a:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = l
	S = 0
	goto d
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = o
	r = a1 + g
	goto c
u:
	ah = 52
	goto v
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+420))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	ai = a2 * (e - a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = 2
	ak = a5 << (uint(aj) % 32)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+448))
	G = *(*int32)(unsafe.Add(a, uint32(ak+a6+44)))
	a7 = *(*int32)(unsafe.Add(a, uint32(Y+ak)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	am = F
	h = a7 + al*l<<(uint(aj)%32)
	H = g
	an = al
	I = 0
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if uint32(Z) <= uint32(a8) {
		goto y
	}
z:
	ao = H << 2
	ap = 0
	if p != 1 {
		goto A
	}
	au = ai
	av = ap
B:
	bf = *(*int32)(unsafe.Add(a, uint32(n+ao+av<<2)))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32))(m, c, b, bf, h, au)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aw = bh
C:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = bi
	N = aw
D:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ax = bj + H
	ay = I + 1
	if ay < L {
		am = L
		h = h + N<<2
		H = ax
		an = N
		I = ay
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+328))
	i = bk
	r = ax
	goto c
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 <= l+I {
		L = am
		N = an
		goto D
	}
	goto z
A:
	J = ai
	q = ao + aa
	aq = ap
E:
	ba = *(*int32)(unsafe.Add(a, uint32(q-4)))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32))(m, c, b, ba, h, J)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ar = bd + J
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32))(m, c, b, bc, h, ar)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	at = as + ar
	K = aq + 2
	if p&2147483646 != K {
		J = at
		q = q + 8
		aq = K
		goto E
	}
	if p&1 == 0 {
		aw = as
		goto C
	}
	au = at
	av = K
	goto B
i:
	t = *(*int32)(unsafe.Add(a, uint32(d)+428))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+328))
	if 2 <= bq {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+332))
	if uint32(R) < uint32(Q-1) {
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = bs
e:
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = 0
	S = 3
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = 1
	goto e
G:
	br = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = br
	goto e
}
func Fn22644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, aN, T, f, U, V, W, aO, aP, u, v, X, w, x, y, j int32
	var z, A, B, C, c, Y, e, k, l, D, n, Z, aa, ab, aQ, aR int32
	var ac, ad, aS, aT, aU, aV, aW, aX, ae, aY, aZ, af, ag, o, g, E int32
	var b, a0, a1, F, ah, p, a2, a3, a4, ai, a5, aj, ak, a6, G, a7 int32
	var al, am, h, H, an, I, a8, a9, ao, ap, J, q, aq, ba, bb, bc int32
	var bd, ar, be, as, at, K, au, av, bf, bg, bh, aw, bi, L, N, bj int32
	var ax, ay, bk, bl, i, r, az, aA, bm, s, aB, O, P, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, bn, d, Q, bo, aK, bp, R, t, bq, aL, br int32
	var bs, bt, bu, bv, S, bw int32
	aM = m.G0
	m.G0 = aM - 32
	aN = m.G0
	if aN < 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	U = *(*int32)(unsafe.Add(a, uint32(f)+44))
	V = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if U < V {
		goto g
	}
	d = l0
	Q = T
h:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+156))
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = bo + aK
	bp = *(*int32)(unsafe.Add(a, uint32(d)+148))
	R = bp + aK
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = R
	if uint32(R) < uint32(Q) {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)+436))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	m.T0[bu].(func(*base.Module, int32))(m, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	S = 4
d:
	bw = m.G0
	m.G0 = bw + 32
	return S
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	W = 1
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+40))
	u = l0
	v = l1
	X = V
	w = aP
	x = f
	y = U
	j = aO - W
	z = f + 52
	A = T - W
	B = f + 56
	C = l0 + 332
j:
	if uint32(w) <= uint32(j) {
		goto k
	}
	s = u
	aB = v
	O = X
	P = x
	aC = y
	aD = j
	aE = z
	aF = A
	aG = B
	aH = C
l:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = aI
	aJ = aC + 1
	if aJ < O {
		u = s
		v = aB
		X = O
		w = aI
		x = P
		y = aJ
		j = aD
		z = aE
		A = aF
		B = aG
		C = aH
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(s)+320))
	d = s
	Q = bn
	goto h
k:
	c = u
	Y = v
	e = w
	k = x
	l = y
	D = j
	n = z
	Z = A
	aa = B
	ab = C
m:
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+356))
	ac = aR << 7
	if ac != 0 {
		goto n
	}
o:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+444))
	aS = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if aS == 0 {
		goto p
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+420))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if uint32(e) < uint32(aY) {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if uint32(aZ) < uint32(e) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if af <= 0 {
		goto b
	}
	ag = 0
	o = af
	g = ag
	E = ag
s:
	b = *(*int32)(unsafe.Add(a, uint32(ab+E<<2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a0 == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F <= 0 {
		i = o
		r = g
		goto c
	}
	if uint32(e) < uint32(D) {
		goto u
	}
	ah = 68
v:
	p = *(*int32)(unsafe.Add(a, uint32(b+ah)))
	if 0 < p {
		goto w
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i = o
	r = g + bl*F
c:
	az = E + 1
	if az < i {
		o = i
		g = r
		E = az
		goto s
	}
b:
	aA = e + 1
	if uint32(aA) <= uint32(D) {
		e = aA
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k)+48))
	s = c
	aB = Y
	O = bm
	P = k
	aC = l
	aD = D
	aE = n
	aF = Z
	aG = aa
	aH = ab
	goto l
n:
	base.MemoryFill(m, aQ, int32(0), ac)
	goto o
p:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+420))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(aT)+108)) = aU
	goto q
a:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = l
	S = 0
	goto d
t:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = o
	r = a1 + g
	goto c
u:
	ah = 52
	goto v
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+420))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	ai = a2 * (e - a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aj = 2
	ak = a5 << (uint(aj) % 32)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+448))
	G = *(*int32)(unsafe.Add(a, uint32(ak+a6+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(Y+ak)))
	al = *(*int32)(unsafe.Add(a, uint32(b)+36))
	am = F
	h = a7 + al*l<<(uint(aj)%32)
	H = g
	an = al
	I = 0
x:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if uint32(Z) <= uint32(a8) {
		goto y
	}
z:
	ao = H << 2
	ap = 0
	if p != 1 {
		goto A
	}
	au = ai
	av = ap
B:
	bf = *(*int32)(unsafe.Add(a, uint32(n+ao+av<<2)))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32))(m, c, b, bf, h, au)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aw = bh
C:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = bi
	N = aw
D:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ax = bj + H
	ay = I + 1
	if ay < L {
		am = L
		h = h + N<<2
		H = ax
		an = N
		I = ay
		goto x
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+328))
	i = bk
	r = ax
	goto c
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9 <= l+I {
		L = am
		N = an
		goto D
	}
	goto z
A:
	J = ai
	q = ao + aa
	aq = ap
E:
	ba = *(*int32)(unsafe.Add(a, uint32(q-4)))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32))(m, c, b, ba, h, J)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ar = bd + J
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32))(m, c, b, bc, h, ar)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	at = as + ar
	K = aq + 2
	if p&2147483646 != K {
		J = at
		q = q + 8
		aq = K
		goto E
	}
	if p&1 == 0 {
		aw = as
		goto C
	}
	au = at
	av = K
	goto B
i:
	t = *(*int32)(unsafe.Add(a, uint32(d)+428))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+328))
	if 2 <= bq {
		goto F
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+332))
	if uint32(R) < uint32(Q-1) {
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = bs
e:
	*(*int64)(unsafe.Add(a, uint32(t)+40)) = 0
	S = 3
	goto d
F:
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = 1
	goto e
G:
	br = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+48)) = br
	goto e
}
func Fn22747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn22815(m, l0, af, aj, am)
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
func Fn22893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn23210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var N, b, O, P, s, t, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, u, ad, ae, af, ag, ah, i, e, v, ai, aj, ak, al int32
	var am, j, an, k, f, l, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, w, aB, aC, x, y, z, A, n, B, C, D, o, p int32
	var aD, E, F, aE, aF, q, aG, aH, r, G, aI, H, I, aJ, aK, aL int32
	var aM, aN, J, aO, aP, aQ, aR, aS, aT, c, g, K, aU, aV, aW, aX int32
	var d, h, L, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = R, T, ab, ae, ag, aj, al, at, ax, az, aG, aJ, aM, aQ, aS, a2
	_ = a4
	N = m.G0
	b = N - 288
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < O {
		goto f
	}
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(s)
	t = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = t
	*(*uint16)(unsafe.Add(a, uint32(b)+164)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = t
	if l2 == 0 {
		goto c
	}
	Q = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	R = Fn26722(m, b+224, b+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn26714(m, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	X = Fn23208(m, l1, V, l2, W, l4, b+156)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Z {
		goto g
	}
	ab = Fn26720(m, b+160, X)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn23209(m, b+12, l1, b+160, u, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn26722(m, b+224, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn26714(m, b+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e == 0 {
		goto h
	}
	v = 24576
	if l2&v != v {
		f = e
		l = i
		goto e
	}
	if e&24576 != 16384 {
		f = e
		l = i
		goto e
	}
	Fn23209(m, b+12, l1, b+224, u, l3|1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn26722(m, b+224, b+12)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn26714(m, b+12)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = an & -16385
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	if k == 0 {
		goto c
	}
	f = k
	l = j
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ap = Fn23208(m, l1, ao, f, l, l4, b+156)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ar {
		goto i
	}
	at = Fn26720(m, b+160, ap)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn23209(m, b+12, l1, b+160, av, l3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26722(m, b+160, b+12)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn26714(m, b+12)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	w = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	x = f & (aC ^ -1)
	if x != 0 {
		goto j
	}
	o = w
k:
	p = l1 + 56 + o<<6
	aD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if E < 0 {
		goto l
	}
	F = E >> 5
m:
	if F == 0 {
		goto c
	}
	aE = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 24309316
	aF = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aF)
	q = 0
	aG = Fn26711(m, b+92, q, q, b+12, q, 1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	r = l1 + 1080 + o*192
	G = 0
	aI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	H = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if H < G {
		goto n
	}
	I = H >> 5
o:
	aJ = Fn26753(m, b+92, r, G, I)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aL)
	aM = Fn26695(m, b+92, b+12, 0, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 160
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 224
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
	Fn26021(m, b+12, p, J, 3, l4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn26025(m, b+12, b+80, 3, b+224, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn26020(m, b+12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = Fn26714(m, b+92)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
c:
	c = b + 224
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	g = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(g)
	if g&2 != 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aV
	if g < 0 {
		goto q
	}
r:
	aX = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aX)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
b:
	a2 = Fn26714(m, b+160)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn26714(m, b+224)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
s:
	m.G0 = b + 288
	return
f:
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	goto s
h:
	d = b + 224
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	h = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(h)
	if h&2 != 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aZ
	if h < 0 {
		goto u
	}
v:
	a1 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(a1)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
d:
	goto b
a:
	return
g:
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	goto b
i:
	as = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	goto b
j:
	y = w
	z = x
w:
	A = 1
	n = y + A
	B = z >> (uint(A) % 32)
	if B != 0 {
		y = n
		z = B
		goto w
	}
	C = 16
	if uint32(C) <= uint32(n) {
		goto x
	}
	D = n
y:
	o = D - 1
	goto k
x:
	D = C
	goto y
l:
	F = aD
	goto m
n:
	I = aI
	goto o
p:
	if l0 == c {
		goto b
	}
	K = g >> 5 << 1
	if K == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+6, b+230, K)
	goto b
q:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aW
	goto r
t:
	if l0 == d {
		goto d
	}
	L = h >> 5 << 1
	if L == 0 {
		goto d
	}
	base.MemoryCopy(m, l0+6, b+230, L)
	goto d
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	goto v
}
func Fn24697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23897712
	V = Fn23272(m, b+44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = l
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b + 192
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23913396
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 23910404
	n = b + 392
	W = 17
	*(*uint8)(unsafe.Add(a, uint32(n)+10)) = uint8(W)
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 9357320
	Fn23613(m, e, base.I64_extend_i32_s(l3))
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
	*(*int32)(unsafe.Add(a, uint32(q))) = 23913364
	Fn24673(m, b+12)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309368
	as = Fn23461(m, b+20, b+4, b+412)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
p:
	au = Fn23825(m, b+20)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn24673(m, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn23827(m, c)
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
	t = Fn12170(m, l1, 23917656, 23935392, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 23897620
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
	Fn23605(m, ag+288, l5)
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
	ai = Fn23698(m, I, r+288, s, P, g)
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
	Fn23285(m, s, g)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 23897620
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
func Fn25172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 24309316
	aR = Fn26695(m, l1, 23945420, 0, S)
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
	aX = Fn26753(m, aR, s, U, W)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 59
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(aZ)
	a0 = Fn26695(m, aX, b+96, 0, 1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23945420
	a2 = Fn26714(m, b+160)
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
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 24309316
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
	ad = 23945322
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
	bc = Fn26970(m, ag, ad, h)
	a = m.M
	w = base.B2i32(bc == 0)
e:
	x = w
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23945322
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
	bL = Fn25378(m, K, b+160, l2)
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
	bR = Fn26695(m, l1, b+96, 0, 1)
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
	bU = Fn26753(m, l1, b+160, aF, aH)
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
	b0 = Fn26695(m, l1, b+96, 0, 1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
i:
	b2 = Fn26714(m, b+160)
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
	am = 23945322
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
	bo = Fn26970(m, ap, am, k)
	a = m.M
	C = base.B2i32(bo == 0)
j:
	D = C
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23945322
	if D == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23945426
	c = b + 32
	bp = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bp)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	E = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if E == 0 {
		goto ar
	}
	l = Fn26959(m, E)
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
	Fn26694(m, b+96, c, b+160)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = Fn26722(m, b+160, b+96)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn26714(m, b+96)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn26714(m, c)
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
func Fn25887(m *base.Module, l0 int32) int32 {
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
	n = Fn25871(m, t)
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
	ad = Fn25871(m, ac)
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
	Fn25881(m, ar, d, n, ai, P)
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
func Fn26315(m *base.Module, l0 int32, l1 int32) {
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
	if ac == 24294588 {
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
func Fn26361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var P, f, j, Q, k, B, o, C, p, D, E, q, g, r, d, F int32
	var R, S, G, H, I, h, J, T, U, c, l, s, b, V, e, t int32
	var K, u, v, n, i, W, w, x, X, L, y, Y, z, Z, aa, ab int32
	var N, A, O int32
	P = m.G0
	f = P - 128
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1+l2))))
	B = k << 2 & 224
	if B == 0 {
		goto e
	}
	o = B
f:
	C = k&7<<5 + 32
	if uint32(C) <= uint32(o) {
		goto g
	}
	p = o
	D = C
h:
	E = l4 << 8
	q = -1
	g = p
	r = Q + (l2<<10 | p<<2)
i:
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 <= d {
		goto j
	}
	switch int32(uint32(d)>>20) & 15 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		c = -1
	case 4:
		goto m
	case 5:
		goto n
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f+g&31<<2))) = c
	l = q & c
o:
	s = g + 1
	if s&31 != 0 {
		A = l
		goto c
	}
	if l < 0 {
		A = l
		goto c
	}
	b = g - 31 | E
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+172)))
	switch V - 8 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		e = b
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l5)+160))
	K = *(*int32)(unsafe.Add(a, uint32(l5)+24))
	u = f
	v = 0
r:
	n = *(*int32)(unsafe.Add(a, uint32(u)))
	if 0 <= n {
		goto s
	}
t:
	N = v + 1
	if N != 32 {
		u = u + 4
		v = N
		goto r
	}
	A = -1
c:
	if uint32(s) < uint32(D) {
		q = A
		g = s
		r = r + 4
		goto i
	}
g:
	O = 1
u:
	m.G0 = f + 128
	return O
e:
	if !(k <= 63) {
		*(*int32)(unsafe.Add(a, uint32(f))) = -1
		o = 1
		goto f
	}
	p = 0
	D = k&7<<5 + 32
	goto h
j:
	F = int32(uint32(d) >> 24)
	R = int32(*(*int8)(unsafe.Add(a, uint32(l1+F))))
	if R < 0 {
		goto v
	}
	S = Fn26361(m, l0, l1, F, d&16777215+l3, g|E, l5)
	a = m.M
	if S == 0 {
		O = 0
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(f+g&31<<2))) = -1
	l = q
	goto o
l:
	c = d&1048575 + 65536
	goto a
n:
	I = d&65535 + l3
	h = int32(*(*uint16)(unsafe.Add(a, uint32(j+I<<1))))
	if uint32(h) < 55296 {
		c = h
		goto a
	}
	J = I + 1
	if uint32(h) <= 56319 {
		goto w
	}
	if h != 57344 {
		c = -1
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(j+J<<1))))
	c = U
	goto a
m:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(j+l3<<1+d&65535<<1))))
	if 65534 <= uint32(G) {
		goto x
	}
	H = G
y:
	c = H
	goto a
k:
	c = d & 65535
	goto a
x:
	H = -1
	goto y
w:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(j+J<<1))))
	c = T + h<<10&1047552 + 9216
	goto a
q:
	if uint32(b) < 16777216 {
		e = b
		goto b
	}
	if uint32(b) <= 2399141887 {
		goto z
	}
	e = b & 16744447
	goto b
p:
	if uint32(b) < 65536 {
		e = b
		goto b
	}
	if !(uint32(b) <= 9371647) {
		e = b & 65407
		goto b
	}
	e = b & 32767
	goto b
z:
	e = b & 8388607
	goto b
s:
	i = e + v
	W = int32(*(*uint16)(unsafe.Add(a, uint32(K+int32(uint32(n)>>9)&8388606))))
	w = 2
	x = K + W<<(uint(w)%32) + int32(uint32(n)>>(uint(w)%32))&252
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	L = n & 15
	y = X<<4&1048560 | L
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+172)))
	switch Y - w {
	case 0, 7:
		goto A
	case 1:
		goto B
	default:
	}
	*(*uint16)(unsafe.Add(a, uint32(t+y<<1))) = uint16(i)
d:
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = int32(int64(ab) | int64(int32(65536)<<(uint(L)%32)))
	goto t
B:
	*(*int32)(unsafe.Add(a, uint32(t+y<<2))) = i
	goto d
A:
	z = t + y*3
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(i)
	Z = int32(uint32(i) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(Z)
	aa = int32(uint32(i) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aa)
	goto d
}
func Fn26878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn26834(m, b+164)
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
	g = Fn26877(m, aG, aH, v, -1, aI, v, v, b+164, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aK {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 24327704
	aL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aN + 20
	aO = *(*int32)(unsafe.Add(a, uint32(b+144)+12))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aO)>>28))+uint32(_consts[82]))))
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
	aU = Fn28022(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aU
w:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aX = Fn25464(m, b+88, aV, aW, l4)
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
	Fn25474(m, bt)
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
	Fn26834(m, b+164)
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
	Fn25462(m, b+24, b+88, l4)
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
	ab = Fn26910(m, aa, a5, b+Z, b+16)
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
	ac = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(a7)>>28))+uint32(_consts[82]))))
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
	z = Fn26877(m, a8, a9, y, -1, ba, y, y, b+164, l4)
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
	bd = Fn28022(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bd
M:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bg = Fn25464(m, b+88, be, bf, l4)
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
	bk = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(bj)>>28))+uint32(_consts[82]))))
	ae = ad
	af = bk
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	goto M
H:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25474(m, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto I
A:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25474(m, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto B
C:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn25474(m, bz)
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
func Fn26935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var aG, n, O, D, P, v, E, F, k, c, g, d, Q, ab, ac, aH int32
	var R, S, ad, G, ae, o, aI, T, af, ag, l, ah, U, ai, aJ, H int32
	var p, w, x, I, J, K, L, i, e, q, r, y, aj, j, b, ak int32
	var aK, aL, V, al, aM, am, aN, aO, aP, z, A, an, s, ao, f, ap int32
	var aq, W, ar, as, at, au, aQ, av, aR, aS, X, aw, ax, ay, aT, az int32
	var aU, aV, B, aA, h, Y, t, aW, Z, aB, aC, N, aX, aD, aY, u int32
	var aZ, aa, aE, aF, C int32
	aG = m.G0
	n = aG - 16
	m.G0 = n
	O = 24075584
	if l0 == 1 {
		D = O
		goto i
	}
	if 0 <= l0 {
		goto t
	}
	if l1&7 == 0 {
		D = O
		goto i
	}
u:
	D = 24075968
i:
	P = l1 & 16384
	v = l6
	E = 0
	F = l6
m:
	if l7 <= v {
		goto v
	}
	k = v
	c = E
	g = F
w:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l4+k<<1))))
	if uint32(d) <= 382 {
		goto x
	}
	if 55295 < uint32(d) {
		I = d
		J = k
		K = c
		L = g
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[83]))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ac+int32(uint32(d)>>4)&4094))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(ac+aH<<3+d&31<<1))))
	if R&8 != 0 {
		I = d
		J = k
		K = c
		L = g
		goto c
	}
	S = k + 1
	if R&2 == 0 {
		H = d
		p = S
		w = c
		x = g
		goto d
	}
	ad = base.I32_extend16_s(R) >> 7
	if ad == 0 {
		H = d
		p = S
		w = c
		x = g
		goto d
	}
	G = S
	ae = ad
y:
	o = G + (g ^ -1)
	if o <= 0 {
		goto z
	}
	if l8 != 0 {
		goto A
	}
B:
	if P != 0 {
		goto C
	}
	if uint32(c^2147483647) < uint32(o) {
		goto D
	}
	T = c + o
	if l3 < T {
		l = T
		goto j
	}
	af = 1
	if o <= 0 {
		goto n
	}
	ag = o << 1
	if ag == 0 {
		goto n
	}
	base.MemoryCopy(m, l2+c<<(uint(af)%32), l4+g<<(uint(af)%32), ag)
n:
	l = T
j:
	ah = d + ae
	if l < l3 {
		goto E
	}
	if l == 2147483647 {
		U = -1
		goto F
	}
G:
	U = l + 1
F:
	if l8 != 0 {
		goto H
	}
I:
	if 0 <= U {
		H = ah
		p = G
		w = U
		x = G
		goto d
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l9))) = 8
o:
	C = 0
e:
	m.G0 = n + 16
	return C
t:
	if l0&2147483646 == 2 {
		goto u
	}
	D = O
	goto i
J:
	u = i - q
	if u <= 0 {
		goto K
	}
	if l8 != 0 {
		goto L
	}
M:
	if P != 0 {
		goto N
	}
	if uint32(u) <= uint32(e^2147483647) {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = 8
	goto o
P:
	*(*int32)(unsafe.Add(a, uint32(l9))) = 8
	goto o
p:
	if l7 <= i {
		goto J
	}
	y = i + 1
	if r&64512 != 55296 {
		j = y
		b = r
		goto k
	}
	if l7 <= y {
		j = y
		b = r
		goto k
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l4+y<<1))))
	if aj&64512 != 56320 {
		j = y
		b = r
		goto k
	}
	j = i + 2
	b = r<<10 + aj - 56613888
k:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ak
	if ak <= l0 {
		goto Q
	}
	V = n + 12
	al = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = al
	if uint32(b) <= 55295 {
		goto R
	}
	if uint32(b) <= 65535 {
		goto S
	}
	if 1114111 < uint32(b) {
		z = 3596
		goto f
	}
	if 919551 < uint32(b) {
		z = 13540
		goto f
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[84]))))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aO<<1)+uint32(_consts[85]))))
	z = b&31 + aP<<2
f:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[85]))))
	if A&8 == 0 {
		goto T
	}
	an = int32(uint32(A)>>3) & 8190
	s = an + 24077218
	ao = int32(*(*int16)(unsafe.Add(a, uint32(an)+uint32(_consts[86]))))
	f = ao & 65535
	if ao < 0 {
		goto U
	}
	if f&128 == 0 {
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f&127)+uint32(_consts[87]))))
	aq = 2
	if f&256 != 0 {
		goto V
	}
	W = s + ap<<1
W:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	as = int32(uint32(ar)>>4) & 15
	if as == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + ar&15<<1 + 2
	h = as
a:
	Y = h
X:
	if Y < 0 {
		v = j
		E = e
		F = q
		goto m
	}
	t = i - q
	if t <= 0 {
		goto Y
	}
	if l8 != 0 {
		goto Z
	}
aa:
	if P != 0 {
		goto ab
	}
	if uint32(e^2147483647) < uint32(t) {
		goto ac
	}
	Z = e + t
	if l3 < Z {
		N = Z
		goto l
	}
	aB = 1
	if t <= 0 {
		goto q
	}
	aC = t << 1
	if aC == 0 {
		goto q
	}
	base.MemoryCopy(m, l2+e<<(uint(aB)%32), l4+q<<(uint(aB)%32), aC)
q:
	N = Z
l:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = Fn26934(m, l2, N, l3, Y, aX, j-i, l1, l8)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	if 0 <= aD {
		v = j
		E = aD
		F = j
		goto m
	}
ac:
	goto P
v:
	i = v
	e = E
	q = F
	r = 0
	goto p
ad:
	i = J
	e = K
	q = L
	r = I & 65535
	goto p
c:
	goto ad
d:
	if p < l7 {
		k = p
		c = w
		g = x
		goto w
	}
	I = H
	J = p
	K = w
	L = x
	goto c
x:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+D))))
	if Q == 128 {
		I = d
		J = k
		K = c
		L = g
		goto c
	}
	ab = k + 1
	if Q == 0 {
		H = d
		p = ab
		w = c
		x = g
		goto d
	}
	G = ab
	ae = base.I32_extend8_s(Q)
	goto y
z:
	l = c
	goto j
A:
	Fn25486(m, l8, o)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto B
	}
b:
	return 0
C:
	l = c
	goto j
E:
	*(*uint16)(unsafe.Add(a, uint32(l2+l<<1))) = uint16(ah)
	goto G
H:
	ai = 1
	Fn25487(m, l8, ai, ai)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	goto I
Q:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = i
	aK = Fn26101(m, b, 18233, l5, n+12, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	Y = aK
	goto X
ae:
	h = b ^ -1
	goto a
h:
	if B == b {
		goto af
	}
	aA = al
ag:
	h = aA ^ B
	goto a
R:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[85]))))
	z = b&31 + aM<<2
	goto f
S:
	if uint32(b) < 56320 {
		goto ah
	}
	am = 0
ai:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+am)+uint32(_consts[85]))))
	z = b&31 + aN<<2
	goto f
ah:
	am = 640
	goto ai
T:
	if A&2 == 0 {
		B = b
		goto h
	}
	B = b + base.I32_extend16_s(A)>>7
	goto h
g:
	if f&512 != 0 {
		goto aj
	}
	if A&2 == 0 {
		goto r
	}
	if f&16 == 0 {
		goto r
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f&15)+uint32(_consts[87]))))
	au = 0
	if f&256 == au {
		goto ak
	}
	av = s + at<<2
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(av)+2)))
	X = aR<<16 | aS
al:
	if f&1024 != 0 {
		goto am
	}
	aw = X
an:
	h = aw + b
	goto a
U:
	if l1&7 == 0 {
		goto ao
	}
	if b == 73 {
		goto ap
	}
	if b != 304 {
		goto g
	}
	h = 105
	goto a
ao:
	if b == 73 {
		goto aq
	}
	if b != 304 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = 24075568
	h = 2
	goto a
aq:
	h = 105
	goto a
ap:
	h = 305
	goto a
V:
	W = s + ap<<(uint(aq)%32) + aq
	goto W
aj:
	h = b ^ -1
	goto a
r:
	if f&2 != 0 {
		goto ar
	}
	if f&1 == 0 {
		goto ae
	}
	ax = 0
as:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(ax)%32))^int64(int32(-1)))&f)+uint32(_consts[87]))))
	if f&256 == 0 {
		goto at
	}
	az = s + ay<<2
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(az)+2)))
	B = aU<<16 | aV
	goto h
ak:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(s+at<<1))))
	X = aQ
	goto al
am:
	aw = au - X
	goto an
ar:
	ax = 1
	goto as
at:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(s+ay<<1))))
	B = aT
	goto h
af:
	aA = -1
	goto ag
Y:
	N = e
	goto l
Z:
	Fn25486(m, l8, t)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto aa
ab:
	N = e
	goto l
K:
	C = e
	goto e
L:
	Fn25486(m, l8, u)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto M
N:
	C = e
	goto e
O:
	aa = u + e
	if l3 < aa {
		C = aa
		goto e
	}
	aE = 1
	if u <= 0 {
		goto s
	}
	aF = u << 1
	if aF == 0 {
		goto s
	}
	base.MemoryCopy(m, l2+e<<(uint(aE)%32), l4+q<<(uint(aE)%32), aF)
s:
	C = aa
	goto e
}
func Fn27197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, aL, u, Z, b, aM, i, aa, ab, ac, K, aN, ad, k, e, d int32
	var l, n, o, ae, af, aO, ag, aP, ah, aQ, aR, aS, aT, ai, aU, aj int32
	var ak, v, w, x, p, q, al, am, L, y, N, z, O, an, A, aV int32
	var aW, P, Q, ao, ap, B, aq, c, f, r, R, S, ar, aX, aY, C int32
	var aZ, a0, as, T, U, V, at, au, W, X, Y, a1, av, aw, D, E int32
	var ax, F, g, h, ay, a2, az, a3, aA, a4, aB, a5, aC, a6, aD, a7 int32
	var aE, a8, aF, a9, G, aG, aH, H, s, I, aI, aJ, J, ba, aK, bb int32
	var t int32
	j = 0
	aL = m.G0
	u = aL - 16
	m.G0 = u
	Z = Fn28008(m, l1, j, l2)
	a = m.M
	if Z != 0 {
		goto l
	}
	b = l2
m:
	if l0 != 0 {
		goto n
	}
o:
	t = 0
b:
	m.G0 = u + 16
	return t
l:
	b = Z - l1
	goto m
f:
	aK = 0
	Fn27228(m, l0, 8397351, aK)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	t = aK
	goto b
g:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(k)
	ap = 1
	B = Q + ap
	if l3|base.B2i32(y == 0) != 0 {
		goto p
	}
	aq = ap
q:
	if aq != 0 {
		goto r
	}
	if b != 0 {
		goto s
	}
t:
	J = B + b
h:
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(k)
	t = ao
	goto b
i:
	P = Fn28044(m, z)
	a = m.M
	if P == 0 {
		goto f
	}
	Q = P
	ao = P
	goto g
n:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if aM == 0 {
		goto u
	}
v:
	if l3 != 0 {
		goto w
	}
	k = 39
x:
	if b != 0 {
		goto y
	}
	L = j
	y = j
z:
	N = b + L
	if uint32(N) < uint32(b) {
		goto c
	}
	z = N + 3
	if uint32(z) < uint32(N) {
		goto c
	}
	if l3 != 0 {
		goto i
	}
	if y == 0 {
		goto i
	}
	O = z + y
	if uint32(O) < uint32(z) {
		goto c
	}
	an = O + 2
	if uint32(an) < uint32(O) {
		goto c
	}
	A = Fn28044(m, an)
	a = m.M
	if A == 0 {
		goto f
	}
	aV = 17696
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(aV)
	Q = A + 2
	ao = A
	goto g
u:
	i = l0 + 724
	if i != 0 {
		goto A
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+736)) = 0
	goto v
A:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if aa != 24332176 {
		goto B
	}
	ac = 256
	K = Fn28044(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K == 0 {
		goto C
	}
	aN = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aN)
	ad = ac
D:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	goto j
B:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(ab)
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(i))) = 24332176
	ad = 0
	goto D
w:
	k = 34
	goto x
y:
	e = l1
	d = b
	l = j
	n = j
	o = j
E:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k == ae {
		goto F
	}
	af = base.I32_extend8_s(ae)
	if af == 92 {
		goto G
	}
	if 0 <= af {
		v = e
		w = d
		x = l
		p = n
		q = o
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	ag = Fn27355(m, aO, e, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if uint32(d) < uint32(ag) {
		goto H
	}
	if l&1 != 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	aS = Fn27357(m, aR, e, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == d {
		goto k
	}
	ai = 0
	Fn27228(m, l0, 8602176, ai)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	t = ai
	goto b
I:
	L = p
	y = q
	goto z
d:
	al = 1
	am = w - al
	if am != 0 {
		e = v + al
		d = am
		l = x
		n = p
		o = q
		goto E
	}
	goto I
F:
	v = e
	w = d
	x = l
	p = n + 1
	q = o
	goto d
G:
	v = e
	w = d
	x = l
	p = n
	q = o + 1
	goto d
a:
	return 0
H:
	ah = 0
	Fn27228(m, l0, 8602145, ah)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	t = ah
	goto b
k:
	aj = 1
	ak = ag - aj
	v = e + ak
	w = d - ak
	x = aj
	p = n
	q = o
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(u))) = -1
	Fn27228(m, l0, 9229539, u)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto o
p:
	aq = L
	goto q
r:
	if b == 0 {
		J = B
		goto h
	}
	c = l1
	f = B
	r = b
J:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	S = base.I32_extend8_s(R)
	if l3|base.B2i32(R != 92) != 0 {
		goto K
	}
	ar = 0
L:
	if ar == 0 {
		goto M
	}
	if 0 <= S {
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	C = Fn27354(m, aY, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(a0)
	as = 1
	T = f + as
	U = C - as
	if U == 0 {
		H = c
		s = T
		I = r
		goto e
	}
	V = U & 7
	if V != 0 {
		goto O
	}
	D = c
	E = T
	ax = U
P:
	if 7 <= uint32(C-2) {
		goto Q
	}
	aG = D
	aH = E
R:
	H = aG
	s = aH
	I = r - C + 1
e:
	aI = 1
	aJ = I - aI
	if aJ != 0 {
		c = H + aI
		f = s
		r = aJ
		goto J
	}
	J = s
	goto h
K:
	ar = base.B2i32(R != k)
	goto L
M:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(S)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(aX)
	H = c
	s = f + 2
	I = r
	goto e
N:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(S)
	H = c
	s = f + 1
	I = r
	goto e
O:
	at = c
	au = V
	W = T
S:
	X = 1
	Y = at + X
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(a1)
	av = W + X
	aw = au - X
	if aw != 0 {
		at = Y
		au = aw
		W = av
		goto S
	}
	D = Y
	E = av
	ax = V ^ -1 + C
	goto P
Q:
	F = 0
T:
	g = E + F
	h = D + F
	ay = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h+ay))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a2)
	az = 2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(h+az))))
	*(*uint8)(unsafe.Add(a, uint32(g+ay))) = uint8(a3)
	aA = 3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+aA))))
	*(*uint8)(unsafe.Add(a, uint32(g+az))) = uint8(a4)
	aB = 4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(h+aB))))
	*(*uint8)(unsafe.Add(a, uint32(g+aA))) = uint8(a5)
	aC = 5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(h+aC))))
	*(*uint8)(unsafe.Add(a, uint32(g+aB))) = uint8(a6)
	aD = 6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(h+aD))))
	*(*uint8)(unsafe.Add(a, uint32(g+aC))) = uint8(a7)
	aE = 7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h+aE))))
	*(*uint8)(unsafe.Add(a, uint32(g+aD))) = uint8(a8)
	aF = 8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+aF))))
	*(*uint8)(unsafe.Add(a, uint32(g+aE))) = uint8(a9)
	G = F + aF
	if ax != G {
		F = G
		goto T
	}
	aG = D + G
	aH = E + G
	goto R
s:
	base.MemoryCopy(m, B, l1, b)
	goto t
}
func Fn27203(m *base.Module, l0 int32) int32 {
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
	b = Fn28044(m, 52)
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
	f = Fn27164(m, l0, 9258716)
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
	Fn28045(m, b)
	a = m.M
	Fn27143(m, f)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn27228(m, l0, 8998069, 0)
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
	if s != 24332176 {
		goto k
	}
	u = 256
	n = Fn28044(m, u)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 24332176
	v = 0
	goto m
i:
	Fn27228(m, l0, 8397351, 0)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		h = -1
		goto d
	}
a:
	return 0
c:
	Fn28045(m, b)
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
	Fn27143(m, f)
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
	e = Fn27188(m, f, k, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn27188(m, f, k, 1)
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
	aa = Fn28015(m, e, 8685526)
	a = m.M
	if aa == 0 {
		goto G
	}
	ab = Fn28015(m, e, 8798747)
	a = m.M
	if ab == 0 {
		goto H
	}
	ac = Fn28015(m, e, 8495748)
	a = m.M
	if ac == 0 {
		goto I
	}
	ad = Fn28015(m, e, 8792438)
	a = m.M
	if ad == 0 {
		goto J
	}
	ae = Fn28015(m, e, 8722124)
	a = m.M
	if ae == 0 {
		goto K
	}
	af = Fn28015(m, e, 8723144)
	a = m.M
	if af == 0 {
		goto L
	}
	ag = Fn28015(m, e, 9182216)
	a = m.M
	if ag == 0 {
		goto M
	}
	ah = Fn28015(m, e, 8711590)
	a = m.M
	if ah == 0 {
		goto N
	}
	ai = Fn28015(m, e, 9182206)
	a = m.M
	if ai == 0 {
		goto O
	}
	aj = Fn28015(m, e, 8794088)
	a = m.M
	if aj == 0 {
		goto P
	}
	ak = Fn28015(m, e, 9182242)
	a = m.M
	if ak == 0 {
		goto Q
	}
	al = Fn28015(m, e, 8949067)
	a = m.M
	if al == 0 {
		goto R
	}
	am = Fn28015(m, e, 8787844)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8685526
	Fn27228(m, l0, 8566178, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8798747
	Fn27228(m, l0, 8566178, c+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8495748
	Fn27228(m, l0, 8566178, c+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8722124
	Fn27228(m, l0, 8566178, c+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 8723144
	Fn27228(m, l0, 8566178, c - -64)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 8711590
	Fn27228(m, l0, 8566178, c+80)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 8949067
	Fn27228(m, l0, 8566178, c+96)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 8787844
	Fn27228(m, l0, 8566178, c+112)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn27493(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	mL = 25711476
	mM = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	ai = 84
	C = l0 + ai
	base.MemoryFill(m, C, q, A)
	mN = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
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
	ns = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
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
	n7 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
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
	oM = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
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
	pr = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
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
	p6 = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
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
	qL = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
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
	rq = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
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
